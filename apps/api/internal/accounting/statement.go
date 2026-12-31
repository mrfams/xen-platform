package accounting

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/httpx"
)

// StatementLine is one row on a customer statement. Invoices add to the
// balance; payments and issued credit notes reduce it.
type StatementLine struct {
	Date    string `json:"date"`
	Kind    string `json:"kind"`
	Number  string `json:"number"`
	DueDate string `json:"due_date,omitempty"`
	Debit   int64  `json:"debit_cents"`
	Credit  int64  `json:"credit_cents"`
	Balance int64  `json:"balance_cents"`
}

// PartyStatement is what you send a customer: opening balance, every movement
// in the range, and the closing balance. Amounts are in the party currency.
type PartyStatement struct {
	PartyID       string          `json:"party_id"`
	PartyName     string          `json:"party_name"`
	Email         string          `json:"email,omitempty"`
	Currency      string          `json:"currency"`
	From          string          `json:"from"`
	To            string          `json:"to"`
	OpeningCents  int64           `json:"opening_cents"`
	Lines         []StatementLine `json:"lines"`
	TotalsDebit   int64           `json:"total_debit_cents"`
	TotalsCredit  int64           `json:"total_credit_cents"`
	ClosingCents  int64           `json:"closing_cents"`
	GeneratedDate string          `json:"generated_at"`
}

// PartyStatement builds a statement for one customer for a date range. Rows
// come from invoices, invoice payments, and issued credit notes. It only
// reads; nothing is posted by looking at a statement.
func (s *Service) PartyStatement(ctx context.Context, partyID, from, to string) (PartyStatement, error) {
	out := PartyStatement{PartyID: partyID, Lines: []StatementLine{}}
	if partyID == "" {
		return out, httpx.BadRequest("party id required")
	}
	if from == "" || to == "" {
		now := time.Now().UTC()
		if to == "" {
			to = now.Format("2006-01-02")
		}
		if from == "" {
			from = now.AddDate(0, -1, 0).Format("2006-01-02")
		}
	}
	if _, err := time.Parse("2006-01-02", from); err != nil {
		return out, httpx.BadRequest("from must be a date like 2026-01-31")
	}
	if _, err := time.Parse("2006-01-02", to); err != nil {
		return out, httpx.BadRequest("to must be a date like 2026-01-31")
	}
	out.From, out.To = from, to
	out.GeneratedDate = time.Now().UTC().Format(time.RFC3339)

	tid := httpx.TenantID(ctx)
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`select name, coalesce(email,''), coalesce(nullif(currency,''),'USD') from parties where id=$1 and tenant_id=$2`,
			partyID, tid).Scan(&out.PartyName, &out.Email, &out.Currency); err != nil {
			return httpx.NotFound("customer not found")
		}

		// Opening: what was still owed on the day before the range starts.
		openSQL := `
			select coalesce(sum(total - paid - credited),0) from (
			  select i.id,
			    coalesce((select sum(il.quantity*il.unit_cents)::bigint + sum(il.tax_cents) from invoice_lines il where il.invoice_id=i.id),0) as total,
			    coalesce((select sum(amount_cents) from payments p where p.invoice_id=i.id and p.kind in ('invoice_payment','write_off')),0) as paid,
			    coalesce((select sum(cl.quantity*cl.unit_cents)::bigint + sum(cl.tax_cents) from credit_note_lines cl join credit_notes cn on cn.id=cl.credit_note_id where cn.invoice_id=i.id and cn.status='issued'),0) as credited
			  from invoices i
			  where i.tenant_id=$1 and i.party_id=$2 and i.status not in ('draft','void')
			    and i.issue_date < $3::date
			) x`
		if err := tx.QueryRow(ctx, openSQL, tid, partyID, from).Scan(&out.OpeningCents); err != nil {
			return err
		}

		// Invoices issued in the range.
		rows, err := tx.Query(ctx, `
			select i.issue_date::text, i.number, i.due_date::text,
			  coalesce((select sum(il.quantity*il.unit_cents)::bigint + sum(il.tax_cents) from invoice_lines il where il.invoice_id=i.id),0) as total
			from invoices i
			where i.tenant_id=$1 and i.party_id=$2 and i.status not in ('draft','void')
			  and i.issue_date between $3::date and $4::date
			order by i.issue_date, i.number`, tid, partyID, from, to)
		if err != nil {
			return err
		}
		for rows.Next() {
			var l StatementLine
			if err := rows.Scan(&l.Date, &l.Number, &l.DueDate, &l.Debit); err != nil {
				rows.Close()
				return err
			}
			l.Kind = "invoice"
			out.Lines = append(out.Lines, l)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}

		// Payments and write-offs in the range, against this customer's invoices.
		rows, err = tx.Query(ctx, `
			select p.paid_date::text, i.number, p.amount_cents, p.kind
			from payments p join invoices i on i.id=p.invoice_id
			where p.tenant_id=$1 and i.party_id=$2 and p.kind in ('invoice_payment','write_off')
			  and p.paid_date between $3::date and $4::date
			order by p.paid_date`, tid, partyID, from, to)
		if err != nil {
			return err
		}
		for rows.Next() {
			var l StatementLine
			var kind string
			if err := rows.Scan(&l.Date, &l.Number, &l.Credit, &kind); err != nil {
				rows.Close()
				return err
			}
			if kind == "write_off" {
				l.Kind = "write_off"
			} else {
				l.Kind = "payment"
			}
			out.Lines = append(out.Lines, l)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}

		// Issued credit notes in the range.
		rows, err = tx.Query(ctx, `
			select cn.issue_date::text, cn.number,
			  coalesce((select sum(cl.quantity*cl.unit_cents)::bigint + sum(cl.tax_cents) from credit_note_lines cl where cl.credit_note_id=cn.id),0) as total
			from credit_notes cn join invoices i on i.id=cn.invoice_id
			where cn.tenant_id=$1 and i.party_id=$2 and cn.status='issued'
			  and cn.issue_date between $3::date and $4::date
			order by cn.issue_date`, tid, partyID, from, to)
		if err != nil {
			return err
		}
		for rows.Next() {
			var l StatementLine
			if err := rows.Scan(&l.Date, &l.Number, &l.Credit); err != nil {
				rows.Close()
				return err
			}
			l.Kind = "credit_note"
			out.Lines = append(out.Lines, l)
		}
		rows.Close()
		return rows.Err()
	})
	if err != nil {
		return out, err
	}

	out.TotalsDebit, out.TotalsCredit, out.ClosingCents = ApplyRunningBalance(out.Lines, out.OpeningCents)
	return out, nil
}

// ApplyRunningBalance puts the rows in reading order (oldest first, then
// invoice, payment, write-off, credit note on the same day), sets each running
// balance, and returns the totals and the closing balance. It is pure, so the
// maths is easy to test: closing = opening + debits - credits, always.
func ApplyRunningBalance(lines []StatementLine, opening int64) (debit, credit, closing int64) {
	rank := map[string]int{"invoice": 0, "payment": 1, "write_off": 2, "credit_note": 3}
	sort.SliceStable(lines, func(i, j int) bool {
		if lines[i].Date != lines[j].Date {
			return lines[i].Date < lines[j].Date
		}
		if rank[lines[i].Kind] != rank[lines[j].Kind] {
			return rank[lines[i].Kind] < rank[lines[j].Kind]
		}
		return strings.ToLower(lines[i].Number) < strings.ToLower(lines[j].Number)
	})
	running := opening
	for i := range lines {
		running += lines[i].Debit - lines[i].Credit
		lines[i].Balance = running
		debit += lines[i].Debit
		credit += lines[i].Credit
	}
	return debit, credit, running
}
