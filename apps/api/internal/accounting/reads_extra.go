package accounting

import (
	"context"

	"xeem/api/internal/httpx"
	"github.com/jackc/pgx/v5"
)

// PaymentView is one money movement recorded against an invoice or bill.
type PaymentView struct {
	ID              string `json:"id"`
	Kind            string `json:"kind"`
	InvoiceID       string `json:"invoice_id,omitempty"`
	BillID          string `json:"bill_id,omitempty"`
	DocumentNumber  string `json:"document_number,omitempty"`
	Counterparty    string `json:"counterparty,omitempty"`
	AmountCents     int64  `json:"amount_cents"`
	PaidDate        string `json:"paid_date"`
	Method          string `json:"method,omitempty"`
	BankAccountCode string `json:"bank_account_code,omitempty"`
	JournalID       string `json:"journal_id,omitempty"`
	CreatedAt       string `json:"created_at,omitempty"`
}

// ListPayments returns recorded invoice and bill payments, newest first.
func (s *Service) ListPayments(ctx context.Context, kind string) ([]PaymentView, error) {
	tenantID := httpx.TenantID(ctx)
	out := []PaymentView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select p.id, p.kind, coalesce(p.invoice_id::text,''), coalesce(p.bill_id::text,''),
			  coalesce(i.number,b.number,''), coalesce(i.customer_name,b.vendor_name,''),
			  p.amount_cents, p.paid_date::text, coalesce(p.method,''),
			  coalesce(p.bank_account_code,''), coalesce(p.journal_id::text,''), p.created_at::text
			from payments p
			left join invoices i on i.id = p.invoice_id and i.tenant_id = p.tenant_id
			left join bills b on b.id = p.bill_id and b.tenant_id = p.tenant_id
			where p.tenant_id=$1 and ($2='' or p.kind=$2)
			order by p.paid_date desc, p.created_at desc
			limit 500`, tenantID, kind)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v PaymentView
			if err := rows.Scan(&v.ID, &v.Kind, &v.InvoiceID, &v.BillID, &v.DocumentNumber,
				&v.Counterparty, &v.AmountCents, &v.PaidDate, &v.Method, &v.BankAccountCode,
				&v.JournalID, &v.CreatedAt); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// GetInvoice returns one invoice with its lines, for the detail screen.
func (s *Service) GetInvoice(ctx context.Context, invoiceID string) (DocView, error) {
	tenantID := httpx.TenantID(ctx)
	var d DocView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select i.id, i.number, i.customer_name, i.status, i.issue_date::text, i.due_date::text, i.currency,
			  coalesce((select sum(il.quantity*il.unit_cents)::bigint from invoice_lines il where il.invoice_id=i.id),0),
			  coalesce((select sum(tax_cents) from invoice_lines il where il.invoice_id=i.id),0),
			  coalesce((select sum(amount_cents) from payments p where p.invoice_id=i.id and p.kind in ('invoice_payment','write_off')),0),
			  coalesce((select sum(cl.quantity*cl.unit_cents)::bigint + sum(cl.tax_cents) from credit_note_lines cl join credit_notes cn on cn.id=cl.credit_note_id where cn.invoice_id=i.id and cn.status='issued'),0),
			  coalesce(i.journal_id::text,'')
			from invoices i where i.id=$1 and i.tenant_id=$2`, invoiceID, tenantID).Scan(
			&d.ID, &d.Number, &d.Counterparty, &d.Status, &d.IssueDate, &d.DueDate, &d.Currency,
			&d.Subtotal, &d.Tax, &d.Paid, &d.Credited, &d.JournalID)
		if qerr != nil {
			return httpx.NotFound("invoice not found")
		}
		d.Total = d.Subtotal + d.Tax
		d.Remaining = d.Total - d.Paid - d.Credited
		rows, err := tx.Query(ctx, `select description, quantity::text, unit_cents, tax_cents, coalesce(account_code,''), coalesce(tax_code_code,'') from invoice_lines where invoice_id=$1 and tenant_id=$2 order by id`, invoiceID, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var l DocLineInput
			if err := rows.Scan(&l.Description, &l.Quantity, &l.UnitCents, &l.TaxCents, &l.AccountCode, &l.TaxCodeCode); err != nil {
				return err
			}
			d.Lines = append(d.Lines, l)
		}
		return rows.Err()
	})
	return d, err
}
