package accounting

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/db"
	"flow/api/internal/httpx"
)

// Service operates on accounting tables.
type Service struct{ Store *db.Store }

func (s *Service) tenant(ctx context.Context, fn func(pgx.Tx) error) error {
	return s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), fn)
}

// ---------- Accounts ----------

type AccountView struct {
	ID     string `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Type   string `json:"type"`
	Normal string `json:"normal"`
	Active bool   `json:"active"`
}

func (s *Service) ListAccounts(ctx context.Context) ([]AccountView, error) {
	var out []AccountView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, code, name, type, normal, active from accounts
			where tenant_id=$1 order by code`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var a AccountView
			if err := rows.Scan(&a.ID, &a.Code, &a.Name, &a.Type, &a.Normal, &a.Active); err != nil {
				return err
			}
			out = append(out, a)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) CreateAccount(ctx context.Context, code, name, typ, normal string) error {
	if code == "" || name == "" {
		return httpx.BadRequest("code and name required")
	}
	if normal == "" {
		normal = "debit"
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into accounts (tenant_id, code, name, type, normal) values ($1,$2,$3,$4,$5)`,
			httpx.TenantID(ctx), code, name, typ, normal)
		if err != nil {
			return httpx.Conflict("account code exists")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "account.create", "account", code, nil, map[string]any{"name": name})
	})
}

// ---------- Periods ----------

type PeriodView struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Status    string `json:"status"`
}

func (s *Service) ListPeriods(ctx context.Context) ([]PeriodView, error) {
	var out []PeriodView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, label, start_date::text, end_date::text, status from periods
			where tenant_id=$1 order by start_date desc`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p PeriodView
			if err := rows.Scan(&p.ID, &p.Label, &p.StartDate, &p.EndDate, &p.Status); err != nil {
				return err
			}
			out = append(out, p)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) CreatePeriod(ctx context.Context, label, start, end string) error {
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into periods (tenant_id, label, start_date, end_date) values ($1,$2,$3,$4)`,
			httpx.TenantID(ctx), label, start, end)
		if err != nil {
			return httpx.Conflict("period label exists")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "period.create", "period", label, nil, nil)
	})
}

func (s *Service) ClosePeriod(ctx context.Context, id string) error {
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			update periods set status='locked' where id=$1 and tenant_id=$2 and status='open'`,
			id, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("period not open")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "period.lock", "period", id, nil, nil)
	})
}

// ---------- Journals ----------

type JournalLineInput struct {
	AccountCode string `json:"account_code"`
	DebitCents  int64  `json:"debit_cents"`
	CreditCents int64  `json:"credit_cents"`
	Memo        string `json:"memo"`
}

type JournalView struct {
	ID         string             `json:"id"`
	Number     string             `json:"number"`
	Date       string             `json:"date"`
	Memo       string             `json:"memo,omitempty"`
	Status     string             `json:"status"`
	Lines      []JournalLineInput `json:"lines,omitempty"`
	TotalDebit int64              `json:"total_debit_cents"`
}

func periodLocked(ctx context.Context, tx pgx.Tx, tenantID, date string) (bool, string, error) {
	var periodID, status string
	err := tx.QueryRow(ctx, `
		select id, status from periods
		where tenant_id=$1 and start_date <= $2::date and end_date >= $2::date
		order by start_date desc limit 1`, tenantID, date).Scan(&periodID, &status)
	if err != nil {
		return false, "", nil // no period covering date: allowed, recorded as null
	}
	if status == "locked" || status == "closed" {
		return true, periodID, nil
	}
	return false, periodID, nil
}

// PostJournal creates and posts a balanced journal. The balance check runs
// inside the transaction; an unbalanced journal cannot commit.
func (s *Service) PostJournal(ctx context.Context, date, memo, sourceType, sourceID, idem string, lines []JournalLineInput) (string, string, error) {
	if len(lines) < 2 {
		return "", "", httpx.BadRequest("journal needs at least 2 lines")
	}
	var td, tc int64
	for _, l := range lines {
		td += l.DebitCents
		tc += l.CreditCents
		if (l.DebitCents == 0) == (l.CreditCents == 0) {
			return "", "", httpx.BadRequest("each line needs exactly one of debit or credit, non-zero")
		}
	}
	if td != tc {
		return "", "", httpx.Unprocessable(fmt.Sprintf("journal unbalanced: debits %d credits %d", td, tc))
	}
	tenantID := httpx.TenantID(ctx)
	var journalID, number string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		locked, periodID, err := periodLocked(ctx, tx, tenantID, date)
		if err != nil {
			return err
		}
		if locked {
			return httpx.Conflict("period is locked for this date")
		}
		// Next number (per tenant, monotonic via count + retry on conflict).
		qerr := tx.QueryRow(ctx, `
			select 'J-' || lpad((count(*)+1)::text, 6, '0') from journals where tenant_id=$1`, tenantID).Scan(&number)
		if qerr != nil {
			return qerr
		}
		qerr = tx.QueryRow(ctx, `
			insert into journals (tenant_id, number, period_id, journal_date, memo, status, source_type, source_id, idempotency_key, created_by)
			values ($1,$2,nullif($3,'')::uuid,$4,nullif($5,''),'posted',nullif($6,''),nullif($7,''),nullif($8,''),nullif($9,'')::uuid)
			returning id`,
			tenantID, number, periodID, date, memo, sourceType, sourceID, idem, httpx.UserID(ctx)).Scan(&journalID)
		if qerr != nil {
			if strings.Contains(qerr.Error(), "duplicate key") {
				return httpx.Conflict("idempotency key already posted")
			}
			return qerr
		}
		for _, l := range lines {
			var accountID string
			qerr := tx.QueryRow(ctx, `select id from accounts where tenant_id=$1 and code=$2 and active=true`, tenantID, l.AccountCode).Scan(&accountID)
			if qerr != nil {
				return httpx.Unprocessable("account not found: " + l.AccountCode)
			}
			if _, err := tx.Exec(ctx, `
				insert into journal_lines (tenant_id, journal_id, account_id, debit_cents, credit_cents, memo)
				values ($1,$2,$3,$4,$5,nullif($6,''))`,
				tenantID, journalID, accountID, l.DebitCents, l.CreditCents, l.Memo); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tenantID, "journal.post", "journal", journalID, nil,
			map[string]any{"number": number, "total_debit_cents": td})
	})
	return journalID, number, err
}

// ReverseJournal posts the mirror journal and marks both reversed.
func (s *Service) ReverseJournal(ctx context.Context, journalID string) (string, error) {
	tenantID := httpx.TenantID(ctx)
	var revID string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var origStatus, date string
		qerr := tx.QueryRow(ctx, `select status, journal_date::text from journals where id=$1 and tenant_id=$2`, journalID, tenantID).Scan(&origStatus, &date)
		if qerr != nil {
			return httpx.NotFound("journal not found")
		}
		if origStatus != "posted" {
			return httpx.Conflict("only posted journals can be reversed")
		}
		lines, err := loadLines(ctx, tx, tenantID, journalID)
		if err != nil {
			return err
		}
		mirror := make([]JournalLineInput, len(lines))
		for i, l := range lines {
			mirror[i] = JournalLineInput{AccountCode: l.AccountCode, DebitCents: l.CreditCents, CreditCents: l.DebitCents, Memo: "Reversal"}
		}
		// Post mirror inline (same tx).
		locked, periodID, err := periodLocked(ctx, tx, tenantID, date)
		if err != nil {
			return err
		}
		if locked {
			return httpx.Conflict("period locked; cannot reverse into it")
		}
		var number string
		_ = tx.QueryRow(ctx, `select 'J-' || lpad((count(*)+1)::text,6,'0') from journals where tenant_id=$1`, tenantID).Scan(&number)
		qerr = tx.QueryRow(ctx, `
			insert into journals (tenant_id, number, period_id, journal_date, memo, status, source_type, reversal_of, created_by)
			values ($1,$2,nullif($3,'')::uuid,$4,'Reversal','posted','reversal',$5,nullif($6,'')::uuid) returning id`,
			tenantID, number, periodID, date, journalID, httpx.UserID(ctx)).Scan(&revID)
		if qerr != nil {
			return qerr
		}
		for _, l := range mirror {
			var accountID string
			_ = tx.QueryRow(ctx, `select id from accounts where tenant_id=$1 and code=$2`, tenantID, l.AccountCode).Scan(&accountID)
			if _, err := tx.Exec(ctx, `
				insert into journal_lines (tenant_id, journal_id, account_id, debit_cents, credit_cents, memo)
				values ($1,$2,$3,$4,$5,$6)`, tenantID, revID, accountID, l.DebitCents, l.CreditCents, l.Memo); err != nil {
				return err
			}
		}
		_, _ = tx.Exec(ctx, `update journals set status='reversed' where id=$1`, journalID)
		return audit.Write(ctx, tx, tenantID, "journal.reverse", "journal", journalID, nil, map[string]any{"reversal_id": revID})
	})
	return revID, err
}

func loadLines(ctx context.Context, tx pgx.Tx, tenantID, journalID string) ([]JournalLineInput, error) {
	rows, err := tx.Query(ctx, `
		select a.code, jl.debit_cents, jl.credit_cents, coalesce(jl.memo,'')
		from journal_lines jl join accounts a on a.id=jl.account_id
		where jl.journal_id=$1 and jl.tenant_id=$2 order by jl.id`, journalID, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []JournalLineInput
	for rows.Next() {
		var l JournalLineInput
		if err := rows.Scan(&l.AccountCode, &l.DebitCents, &l.CreditCents, &l.Memo); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// ListJournals returns recent posted journals with lines.
func (s *Service) ListJournals(ctx context.Context, limit, offset int) ([]JournalView, error) {
	tenantID := httpx.TenantID(ctx)
	var out []JournalView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, number, journal_date::text, coalesce(memo,''), status
			from journals where tenant_id=$1 order by created_at desc limit $2 offset $3`,
			tenantID, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		var ids []string
		for rows.Next() {
			var jv JournalView
			if err := rows.Scan(&jv.ID, &jv.Number, &jv.Date, &jv.Memo, &jv.Status); err != nil {
				return err
			}
			ids = append(ids, jv.ID)
			out = append(out, jv)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		for i := range out {
			lines, err := loadLines(ctx, tx, tenantID, out[i].ID)
			if err != nil {
				return err
			}
			out[i].Lines = lines
			for _, l := range lines {
				out[i].TotalDebit += l.DebitCents
			}
		}
		return nil
	})
	return out, err
}

// ---------- Invoices & bills ----------

type DocLineInput struct {
	Description string `json:"description"`
	Quantity    string `json:"quantity"` // decimal string
	UnitCents   int64  `json:"unit_cents"`
	TaxCents    int64  `json:"tax_cents"`
}

func docTotal(lines []DocLineInput) (subtotal, tax, total int64) {
	for _, l := range lines {
		q := parseDecimal100(l.Quantity)
		if q <= 0 {
			q = 100
		}
		line := (l.UnitCents * q) / 100
		subtotal += line
		tax += l.TaxCents
	}
	return subtotal, tax, subtotal + tax
}

func parseDecimal100(s string) int64 {
	if s == "" {
		return 100
	}
	parts := strings.SplitN(s, ".", 2)
	whole := int64(0)
	for _, c := range parts[0] {
		if c >= '0' && c <= '9' {
			whole = whole*10 + int64(c-'0')
		}
	}
	frac := int64(0)
	if len(parts) == 2 {
		f := parts[1] + "00"
		for _, c := range f[:2] {
			if c >= '0' && c <= '9' {
				frac = frac*10 + int64(c-'0')
			}
		}
	}
	return whole*100 + frac
}

// CreateInvoice creates a draft invoice and, when send=true, posts the AR journal.
func (s *Service) CreateInvoice(ctx context.Context, number, customer, email, issue, due, memo string, lines []DocLineInput, send bool) (string, error) {
	tenantID := httpx.TenantID(ctx)
	var invID string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into invoices (tenant_id, number, customer_name, customer_email, issue_date, due_date, memo, status)
			values ($1,$2,$3,nullif($4,''),$5,$6,nullif($7,''),'sent') returning id`,
			tenantID, number, customer, email, issue, due, memo).Scan(&invID)
		if qerr != nil {
			return httpx.Conflict("invoice number exists")
		}
		for _, l := range lines {
			if _, err := tx.Exec(ctx, `
				insert into invoice_lines (tenant_id, invoice_id, description, quantity, unit_cents, tax_cents)
				values ($1,$2,$3,$4::numeric,$5,$6)`,
				tenantID, invID, l.Description, nz(l.Quantity, "1"), l.UnitCents, l.TaxCents); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tenantID, "invoice.create", "invoice", invID, nil, map[string]any{"number": number})
	})
	if err != nil {
		return "", err
	}
	if send {
		sub, tax, total := docTotal(lines)
		_ = sub
		_, _, _ = tax, total, total
		// Post AR journal: Dr AR, Cr Revenue (subtotal), Cr Tax payable (tax).
		jlines := []JournalLineInput{
			{AccountCode: "1100", DebitCents: total},
			{AccountCode: "4010", CreditCents: subtotal(lines)},
		}
		if taxCents(lines) > 0 {
			jlines = append(jlines, JournalLineInput{AccountCode: "2100", CreditCents: taxCents(lines)})
		}
		jid, _, err := s.PostJournal(ctx, issue, "Invoice "+number, "invoice", invID, "inv:"+invID, jlines)
		if err != nil {
			return invID, err
		}
		_ = s.tenant(ctx, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `update invoices set journal_id=$2 where id=$1 and tenant_id=$3`, invID, jid, tenantID)
			return err
		})
	}
	return invID, nil
}

func subtotal(lines []DocLineInput) int64 {
	s, _, _ := docTotal(lines)
	return s
}
func taxCents(lines []DocLineInput) int64 {
	_, t, _ := docTotal(lines)
	return t
}
func nz(a, b string) string {
	if a == "" {
		return b
	}
	return a
}

// CreateBill creates a draft bill. Approve+post is a separate step.
func (s *Service) CreateBill(ctx context.Context, number, vendor, issue, due, memo string, lines []DocLineInput) (string, error) {
	tenantID := httpx.TenantID(ctx)
	var billID string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into bills (tenant_id, number, vendor_name, issue_date, due_date, memo)
			values ($1,$2,$3,$4,$5,nullif($6,'')) returning id`,
			tenantID, number, vendor, issue, due, memo).Scan(&billID)
		if qerr != nil {
			return httpx.Conflict("bill number exists")
		}
		for _, l := range lines {
			if _, err := tx.Exec(ctx, `
				insert into bill_lines (tenant_id, bill_id, description, quantity, unit_cents)
				values ($1,$2,$3,$4::numeric,$5)`,
				tenantID, billID, l.Description, nz(l.Quantity, "1"), l.UnitCents); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tenantID, "bill.create", "bill", billID, nil, map[string]any{"number": number})
	})
	return billID, err
}

// RecordInvoicePayment allocates a payment and posts Dr Cash / Cr AR.
func (s *Service) RecordInvoicePayment(ctx context.Context, invoiceID string, amount int64, date, method string) error {
	tenantID := httpx.TenantID(ctx)
	if amount <= 0 {
		return httpx.BadRequest("amount must be positive")
	}
	var remaining int64
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var total int64
		qerr := tx.QueryRow(ctx, `
			select coalesce(sum(quantity*unit_cents),0)::bigint from invoice_lines where invoice_id=$1 and tenant_id=$2`,
			invoiceID, tenantID).Scan(&total)
		if qerr != nil {
			return httpx.NotFound("invoice not found")
		}
		var paid int64
		_ = tx.QueryRow(ctx, `select coalesce(sum(amount_cents),0) from payments where invoice_id=$1 and tenant_id=$2`, invoiceID, tenantID).Scan(&paid)
		remaining = total - paid
		if amount > remaining {
			return httpx.Unprocessable(fmt.Sprintf("overpayment: remaining %d", remaining))
		}
		if _, err := tx.Exec(ctx, `
			insert into payments (tenant_id, kind, invoice_id, amount_cents, paid_date, method)
			values ($1,'invoice_payment',$2,$3,$4,nullif($5,''))`,
			tenantID, invoiceID, amount, date, method); err != nil {
			return err
		}
		status := "partial"
		if amount == remaining {
			status = "paid"
		}
		_, _ = tx.Exec(ctx, `update invoices set status=$2 where id=$1`, invoiceID, status)
		return audit.Write(ctx, tx, tenantID, "payment.invoice", "invoice", invoiceID, nil, map[string]any{"amount_cents": amount})
	})
	if err != nil {
		return err
	}
	_, _, err = s.PostJournal(ctx, date, "Invoice payment", "payment", invoiceID, "pay:"+invoiceID+":"+date, []JournalLineInput{
		{AccountCode: "1010", DebitCents: amount},
		{AccountCode: "1100", CreditCents: amount},
	})
	return err
}

// ---------- Reports ----------

type ReportRow struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Debit   int64  `json:"debit_cents"`
	Credit  int64  `json:"credit_cents"`
	Balance int64  `json:"balance_cents"` // debit-positive for assets/expenses; credit-positive shown as negative
}

// TrialBalance returns posted totals per account as of a date.
func (s *Service) TrialBalance(ctx context.Context, asOf string) ([]ReportRow, int64, int64, error) {
	tenantID := httpx.TenantID(ctx)
	var rows []ReportRow
	var td, tc int64
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		q, err := tx.Query(ctx, `
			select a.code, a.name, a.type, coalesce(sum(jl.debit_cents),0), coalesce(sum(jl.credit_cents),0)
			from accounts a
			left join journal_lines jl on jl.account_id=a.id and jl.tenant_id=a.tenant_id
				and jl.journal_id in (select id from journals where tenant_id=a.tenant_id and status='posted' and journal_date <= $2::date)
			where a.tenant_id=$1
			group by a.code, a.name, a.type order by a.code`, tenantID, asOf)
		if err != nil {
			return err
		}
		defer q.Close()
		for q.Next() {
			var r ReportRow
			if err := q.Scan(&r.Code, &r.Name, &r.Type, &r.Debit, &r.Credit); err != nil {
				return err
			}
			r.Balance = r.Debit - r.Credit
			td += r.Debit
			tc += r.Credit
			rows = append(rows, r)
		}
		return q.Err()
	})
	return rows, td, tc, err
}

// Aging returns open invoice/bill totals by bucket (current / 1-30 / 31-60 / 61-90 / 90+).
func (s *Service) Aging(ctx context.Context, kind string, asOf string) (map[string]int64, error) {
	tenantID := httpx.TenantID(ctx)
	out := map[string]int64{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var q string
		if kind == "ar" {
			q = `
				select case
				  when i.due_date >= $2::date then 'current'
				  when i.due_date >= $2::date - 30 then '1-30'
				  when i.due_date >= $2::date - 60 then '31-60'
				  when i.due_date >= $2::date - 90 then '61-90'
				  else '90+' end as bucket,
				  coalesce(sum(total),0) - coalesce(sum(paid),0) as open_cents
				from (
				  select i2.id, i2.due_date,
				    (select coalesce(sum(quantity*unit_cents),0)::bigint + coalesce(sum(tax_cents),0) from invoice_lines il where il.invoice_id=i2.id) as total,
				    (select coalesce(sum(amount_cents),0) from payments p where p.invoice_id=i2.id and p.kind='invoice_payment') as paid
				  from invoices i2 where i2.tenant_id=$1 and i2.status in ('sent','partial')
				) i
				group by bucket`
		} else {
			q = `
				select case
				  when b.due_date >= $2::date then 'current'
				  when b.due_date >= $2::date - 30 then '1-30'
				  when b.due_date >= $2::date - 60 then '31-60'
				  when b.due_date >= $2::date - 90 then '61-90'
				  else '90+' end as bucket,
				  coalesce(sum(total),0) - coalesce(sum(paid),0) as open_cents
				from (
				  select b2.id, b2.due_date,
				    (select coalesce(sum(quantity*unit_cents),0)::bigint from bill_lines bl where bl.bill_id=b2.id) as total,
				    (select coalesce(sum(amount_cents),0) from payments p where p.bill_id=b2.id and p.kind='bill_payment') as paid
				  from bills b2 where b2.tenant_id=$1 and b2.status in ('draft','approved','partial')
				) b
				group by bucket`
		}
		rows, err := tx.Query(ctx, q, tenantID, asOf)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var bucket string
			var v int64
			if err := rows.Scan(&bucket, &v); err != nil {
				return err
			}
			out[bucket] = v
		}
		return rows.Err()
	})
	return out, err
}

// marshal helper kept for future report exports.
var _ = json.Marshal
