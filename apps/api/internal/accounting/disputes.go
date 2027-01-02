package accounting

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
)

// Dispute holds stop chasing a document while it is looked at. The money stays
// on the books; the document is just left out of dunning, payment runs and
// payment promises. A hold needs a reason, and releasing keeps the history.

// HoldInvoice puts an invoice on hold (customer says it is wrong).
func (s *Service) HoldInvoice(ctx context.Context, invoiceID, reason string) error {
	return s.setHold(ctx, "invoices", invoiceID, reason, true)
}

// ReleaseInvoiceHold lets an invoice be chased again.
func (s *Service) ReleaseInvoiceHold(ctx context.Context, invoiceID string) error {
	return s.setHold(ctx, "invoices", invoiceID, "", false)
}

// HoldBill stops a bill from being paid.
func (s *Service) HoldBill(ctx context.Context, billID, reason string) error {
	return s.setHold(ctx, "bills", billID, reason, true)
}

// ReleaseBillHold lets a bill be paid again.
func (s *Service) ReleaseBillHold(ctx context.Context, billID string) error {
	return s.setHold(ctx, "bills", billID, "", false)
}

// ListHeld returns the documents that are on hold, newest first.
func (s *Service) ListHeld(ctx context.Context) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	out := []map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select 'invoice', id, number, customer_name, held_at::text, coalesce(hold_reason,'')
			from invoices where tenant_id=$1 and held_at is not null
			union all
			select 'bill', id, number, vendor_name, held_at::text, coalesce(hold_reason,'')
			from bills where tenant_id=$1 and held_at is not null
			order by 5 desc`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var kind, id, number, party, heldAt, reason string
			if err := rows.Scan(&kind, &id, &number, &party, &heldAt, &reason); err != nil {
				return err
			}
			out = append(out, map[string]any{
				"kind": kind, "id": id, "number": number, "party": party,
				"held_at": heldAt, "reason": reason,
			})
		}
		return rows.Err()
	})
	return out, err
}

// setHold is the one code path for hold and release, so the two cannot drift.
func (s *Service) setHold(ctx context.Context, table, id, reason string, hold bool) error {
	if httpx.ActorType(ctx) == "agent" {
		return httpx.Forbidden("the agent cannot hold or release documents. A person must do it.")
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if table != "invoices" && table != "bills" {
		return httpx.BadRequest("unknown document type")
	}
	reason = strings.TrimSpace(reason)
	if hold && reason == "" {
		return httpx.BadRequest("a reason is required to put a document on hold")
	}
	if len(reason) > 500 {
		return httpx.BadRequest("reason is too long (max 500 characters)")
	}
	tid := httpx.TenantID(ctx)
	uid := httpx.UserID(ctx)
	action := "invoice.hold"
	if table == "bills" {
		action = "bill.hold"
	}
	if !hold {
		action = "invoice.release"
		if table == "bills" {
			action = "bill.release"
		}
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var before any
		if err := tx.QueryRow(ctx, `
			select jsonb_build_object('held_at', held_at, 'hold_reason', hold_reason)
			from `+table+` where id=$1 and tenant_id=$2`, id, tid).Scan(&before); err != nil {
			return httpx.NotFound("document not found")
		}
		var after any
		var qerr error
		if hold {
			qerr = tx.QueryRow(ctx, `
				update `+table+` set held_at=now(), held_by=nullif($3,'')::uuid, hold_reason=$4
				where id=$1 and tenant_id=$2
				returning jsonb_build_object('held_at', held_at, 'hold_reason', hold_reason)`,
				id, tid, uid, reason).Scan(&after)
		} else {
			qerr = tx.QueryRow(ctx, `
				update `+table+` set held_at=null, held_by=null, hold_reason=null
				where id=$1 and tenant_id=$2
				returning jsonb_build_object('held_at', held_at, 'hold_reason', hold_reason)`,
				id, tid).Scan(&after)
		}
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tid, action, strings.TrimSuffix(table, "s"), id, before, after)
	})
}
