package accounting

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
)

// writeOffRemaining is the part of an invoice still owed after payments,
// credit notes and earlier write-offs. It is pure so it can be tested:
// nothing negative ever comes back.
func writeOffRemaining(total, paid, credited int64) int64 {
	rem := total - paid - credited
	if rem < 0 {
		return 0
	}
	return rem
}

// WriteOffInvoice removes the remaining balance of an invoice from receivables
// and books it as bad debt expense. The whole remaining balance is written off:
// a partial write-off needs a credit note. The journal is Dr bad debt expense /
// Cr receivable, never cash. The invoice becomes 'written_off', which leaves
// dunning and aging at once. Refused for the agent and for a held invoice.
func (s *Service) WriteOffInvoice(ctx context.Context, invoiceID, reason, date string) (map[string]any, error) {
	if httpx.ActorType(ctx) == "agent" {
		return nil, httpx.Forbidden("the agent cannot write off money. A person must do it.")
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return nil, err
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, httpx.BadRequest("a reason is required to write off an invoice")
	}
	if len(reason) > 500 {
		return nil, httpx.BadRequest("reason is too long (max 500 characters)")
	}
	if date == "" {
		date = time.Now().UTC().Format("2006-01-02")
	} else if _, err := time.Parse("2006-01-02", date); err != nil {
		return nil, httpx.BadRequest("date must be a date like 2026-01-31")
	}
	tid := httpx.TenantID(ctx)
	var paymentID string
	var amount int64
	var status string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var total, paid, credited int64
		var held *string
		qerr := tx.QueryRow(ctx, `
			select i.status, i.held_at::text,
			  coalesce((select sum(il.quantity*il.unit_cents)::bigint + sum(il.tax_cents) from invoice_lines il where il.invoice_id=i.id and il.tenant_id=$2),0)
			from invoices i where i.id=$1 and i.tenant_id=$2`, invoiceID, tid).Scan(&status, &held, &total)
		if qerr != nil {
			return httpx.NotFound("invoice not found")
		}
		if status == "draft" {
			return httpx.Conflict("a draft invoice has nothing to write off")
		}
		if status == "void" || status == "written_off" {
			return httpx.Conflict("invoice is already " + status)
		}
		if status == "paid" {
			return httpx.Conflict("invoice is already paid")
		}
		if held != nil {
			return httpx.Conflict("invoice is on hold; release the hold before writing it off")
		}
		_ = tx.QueryRow(ctx, `select coalesce(sum(amount_cents),0) from payments where invoice_id=$1 and tenant_id=$2 and kind in ('invoice_payment','write_off')`, invoiceID, tid).Scan(&paid)
		_ = tx.QueryRow(ctx, `select coalesce(sum(cl.quantity*cl.unit_cents)::bigint + sum(cl.tax_cents),0) from credit_note_lines cl join credit_notes cn on cn.id=cl.credit_note_id where cn.invoice_id=$1 and cn.status='issued'`, invoiceID).Scan(&credited)
		amount = writeOffRemaining(total, paid, credited)
		if amount <= 0 {
			return httpx.Conflict("invoice has no balance remaining")
		}
		if qerr := tx.QueryRow(ctx, `
			insert into payments (tenant_id, kind, invoice_id, amount_cents, paid_date, method, created_by)
			values ($1,'write_off',$2,$3,$4,'write-off',nullif($5,'')::uuid) returning id`,
			tid, invoiceID, amount, date, httpx.UserID(ctx)).Scan(&paymentID); qerr != nil {
			return qerr
		}
		if _, err := tx.Exec(ctx, `update invoices set status='written_off' where id=$1 and tenant_id=$2`, invoiceID, tid); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "invoice.write_off", "invoice", invoiceID,
			map[string]any{"status": status},
			map[string]any{"status": "written_off", "amount_cents": amount, "reason": reason, "date": date})
	})
	if err != nil {
		return nil, err
	}

	m, _ := s.MappingPublic(ctx)
	// Make sure the bad debt account exists for older tenants.
	if s.Store != nil {
		_ = s.tenant(ctx, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `
				insert into accounts (tenant_id, code, name, type, normal) values ($1,$2,'Bad Debt Expense','expense','debit')
				on conflict (tenant_id, code) do nothing`, tid, codeOr(m, "bad_debt", "5055"))
			return err
		})
	}
	journalID, _, err := s.PostJournal(ctx, date, "Invoice write-off: "+reason, "invoice", invoiceID,
		fmt.Sprintf("writeoff:%s", paymentID), []JournalLineInput{
			{AccountCode: codeOr(m, "bad_debt", "5055"), DebitCents: amount},
			{AccountCode: codeOr(m, "receivable", "1100"), CreditCents: amount},
		})
	if err != nil {
		return nil, err
	}
	if s.Store != nil && journalID != "" {
		_ = s.tenant(ctx, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `update payments set journal_id=nullif($3,'')::uuid where id=$1 and tenant_id=$2`, paymentID, tid, journalID)
			return err
		})
	}
	return map[string]any{
		"invoice_id": invoiceID, "amount_cents": amount, "status": "written_off",
		"journal_id": journalID, "payment_id": paymentID, "reason": reason, "date": date,
	}, nil
}
