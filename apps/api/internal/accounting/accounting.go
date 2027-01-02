package accounting

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"flow/api/internal/audit"
	"flow/api/internal/db"
	"flow/api/internal/httpx"
	"flow/api/internal/rules"
)

// Service operates on accounting tables.
type Service struct {
	Store *db.Store
	Rules *rules.Service
}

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
		var overlap int
		if err := tx.QueryRow(ctx, `select count(*) from periods where tenant_id=$1 and start_date <= $3::date and end_date >= $2::date`,
			httpx.TenantID(ctx), start, end).Scan(&overlap); err != nil {
			return err
		}
		if overlap > 0 {
			return httpx.Conflict("period dates overlap an existing period")
		}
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
	if httpx.ActorType(ctx) == "agent" {
		return httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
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

// ReopenPeriod returns a locked period to open so a correction can be posted.
// It needs a written reason and writes it to the audit log, because reports
// that were already sent may change. A person still makes the correction.
func (s *Service) ReopenPeriod(ctx context.Context, id, reason string) error {
	if httpx.ActorType(ctx) == "agent" {
		return httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	reason = strings.TrimSpace(reason)
	if len(reason) < 5 {
		return httpx.BadRequest("write a reason of at least 5 characters to reopen a locked period")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var status string
		qerr := tx.QueryRow(ctx, `select status from periods where id=$1 and tenant_id=$2`, id, httpx.TenantID(ctx)).Scan(&status)
		if qerr != nil {
			return httpx.NotFound("period not found")
		}
		if status == "open" {
			return httpx.Conflict("period is already open")
		}
		tag, err := tx.Exec(ctx, `
			update periods set status='open' where id=$1 and tenant_id=$2 and status in ('locked','closed')`,
			id, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("period not locked")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "period.reopen", "period", id,
			map[string]any{"status": status}, map[string]any{"status": "open", "reason": reason})
	})
}

// ---------- Journals ----------

type JournalLineInput struct {
	AccountCode    string `json:"account_code"`
	DebitCents     int64  `json:"debit_cents"`
	CreditCents    int64  `json:"credit_cents"`
	Memo           string `json:"memo"`
	EntityCode     string `json:"entity_code,omitempty"`
	CostCenterCode string `json:"cost_center_code,omitempty"`
	ProjectCode    string `json:"project_code,omitempty"`
	DepartmentCode string `json:"department_code,omitempty"`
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
		var any int
		_ = tx.QueryRow(ctx, `select count(*) from periods where tenant_id=$1`, tenantID).Scan(&any)
		if any > 0 {
			return false, "", httpx.Conflict("no accounting period covers the posting date")
		}
		return false, "", nil // no periods exist: legacy posting allowed
	}
	if status == "locked" || status == "closed" {
		return true, periodID, nil
	}
	return false, periodID, nil
}

// validateJournalLines is the one rule set every posting path uses. It runs
// before any write, so an unbalanced or malformed journal never reaches the
// database. It is pure, so the rule breaks are easy to test.
func validateJournalLines(lines []JournalLineInput) (int64, int64, error) {
	if len(lines) < 2 {
		return 0, 0, httpx.BadRequest("journal needs at least 2 lines")
	}
	var td, tc int64
	for _, l := range lines {
		td += l.DebitCents
		tc += l.CreditCents
		if (l.DebitCents == 0) == (l.CreditCents == 0) {
			return 0, 0, httpx.BadRequest("each line needs exactly one of debit or credit, non-zero")
		}
	}
	if td != tc {
		return 0, 0, httpx.Unprocessable(fmt.Sprintf("journal unbalanced: debits %d credits %d", td, tc))
	}
	return td, tc, nil
}

// PostJournal creates and posts a balanced journal. The balance check runs
// inside the transaction; an unbalanced journal cannot commit.
func (s *Service) PostJournal(ctx context.Context, date, memo, sourceType, sourceID, idem string, lines []JournalLineInput) (string, string, error) {
	if httpx.ActorType(ctx) == "agent" {
		return "", "", httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	td, _, err := validateJournalLines(lines)
	if err != nil {
		return "", "", err
	}
	tenantID := httpx.TenantID(ctx)
	var journalID, number string
	retryNumber := errors.New("journal number collision")
	for attempt := 0; attempt < 25; attempt++ {
		journalID, number = "", ""
		err = s.tenant(ctx, func(tx pgx.Tx) error {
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
				var pgErr *pgconn.PgError
				if errors.As(qerr, &pgErr) && pgErr.Code == "23505" {
					if pgErr.ConstraintName == "journals_tenant_id_number_key" || strings.Contains(pgErr.ConstraintName, "number") {
						return retryNumber
					}
					return httpx.Conflict("idempotency key already posted")
				}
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
				insert into journal_lines (tenant_id, journal_id, account_id, debit_cents, credit_cents, memo, entity_code, cost_center_code, project_code, department_code)
				values ($1,$2,$3,$4,$5,nullif($6,''),$7,$8,$9,$10)`,
					tenantID, journalID, accountID, l.DebitCents, l.CreditCents, l.Memo, l.EntityCode, l.CostCenterCode, l.ProjectCode, l.DepartmentCode); err != nil {
					return err
				}
			}
			return audit.Write(ctx, tx, tenantID, "journal.post", "journal", journalID, nil,
				map[string]any{"number": number, "total_debit_cents": td})
		})
		if !errors.Is(err, retryNumber) {
			break
		}
	}
	if err == nil && s.Store != nil {
		_, _ = s.EnqueueWebhookEvent(ctx, "journal.posted", map[string]any{"journal_id": journalID, "number": number})
	}
	return journalID, number, err
}

// ReverseJournal posts the mirror journal and marks both reversed.
func (s *Service) ReverseJournal(ctx context.Context, journalID string) (string, error) {
	if httpx.ActorType(ctx) == "agent" {
		return "", httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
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
			mirror[i] = JournalLineInput{AccountCode: l.AccountCode, DebitCents: l.CreditCents, CreditCents: l.DebitCents, Memo: "Reversal", EntityCode: l.EntityCode, CostCenterCode: l.CostCenterCode, ProjectCode: l.ProjectCode, DepartmentCode: l.DepartmentCode}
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
				insert into journal_lines (tenant_id, journal_id, account_id, debit_cents, credit_cents, memo, entity_code, cost_center_code, project_code, department_code)
				values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, tenantID, revID, accountID, l.DebitCents, l.CreditCents, l.Memo, l.EntityCode, l.CostCenterCode, l.ProjectCode, l.DepartmentCode); err != nil {
				return err
			}
		}
		_, _ = tx.Exec(ctx, `update journals set status='reversed' where id=$1`, journalID)
		_, _ = tx.Exec(ctx, `update journals set status='reversed' where id=$1`, revID)
		return audit.Write(ctx, tx, tenantID, "journal.reverse", "journal", journalID, nil, map[string]any{"reversal_id": revID})
	})
	return revID, err
}

func loadLines(ctx context.Context, tx pgx.Tx, tenantID, journalID string) ([]JournalLineInput, error) {
	rows, err := tx.Query(ctx, `
		select a.code, jl.debit_cents, jl.credit_cents, coalesce(jl.memo,''), jl.entity_code, jl.cost_center_code, jl.project_code, coalesce(jl.department_code,'')
		from journal_lines jl join accounts a on a.id=jl.account_id
		where jl.journal_id=$1 and jl.tenant_id=$2 order by jl.id`, journalID, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []JournalLineInput
	for rows.Next() {
		var l JournalLineInput
		if err := rows.Scan(&l.AccountCode, &l.DebitCents, &l.CreditCents, &l.Memo, &l.EntityCode, &l.CostCenterCode, &l.ProjectCode, &l.DepartmentCode); err != nil {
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
	AccountCode string `json:"account_code,omitempty"`
	TaxCodeCode string `json:"tax_code_code,omitempty"`
	POLineID    string `json:"po_line_id,omitempty"`
	PartyID     string `json:"party_id,omitempty"` // doc-level link carried on first line by callers that only set it there; prefer CreateInvoiceWithParty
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

// CreateInvoice creates an invoice. send=false stays a true draft:
// status 'draft', no journal. send=true posts AR and marks 'sent'.
// Existing proven factory flows all pass send=true.
func (s *Service) CreateInvoice(ctx context.Context, number, customer, email, issue, due, memo string, lines []DocLineInput, send bool) (string, error) {
	return s.CreateInvoiceParty(ctx, number, customer, email, "", issue, due, memo, lines, send)
}

func (s *Service) CreateInvoiceParty(ctx context.Context, number, customer, email, partyID, issue, due, memo string, lines []DocLineInput, send bool) (string, error) {
	if send && httpx.ActorType(ctx) == "agent" {
		return "", httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	for _, l := range lines {
		if l.UnitCents < 0 {
			return "", httpx.BadRequest("line unit_cents must not be negative")
		}
		if l.TaxCents < 0 {
			return "", httpx.BadRequest("line tax_cents must not be negative")
		}
	}
	tenantID := httpx.TenantID(ctx)
	status := "draft"
	if send {
		status = "sent"
	}
	var invID string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if send && partyID != "" {
			var limit int64
			var hold bool
			if err := tx.QueryRow(ctx, `select credit_limit_cents, credit_hold from parties where id=$1 and tenant_id=$2`, partyID, tenantID).Scan(&limit, &hold); err == nil {
				_, _, total := docTotal(lines)
				if hold {
					return httpx.Forbidden("customer is on credit hold")
				}
				if limit > 0 && total > limit {
					return httpx.Conflict("invoice exceeds customer credit limit")
				}
			}
		}
		invCur := orgCurrency(ctx, tx)
		if number == "" {
			var gen string
			_ = tx.QueryRow(ctx, `select 'INV-' || lpad((count(*)+1)::text, 6, '0') from invoices where tenant_id=$1`, tenantID).Scan(&gen)
			if gen != "" {
				number = gen
			}
		}
		qerr := tx.QueryRow(ctx, `
			insert into invoices (tenant_id, number, customer_name, customer_email, party_id, issue_date, due_date, memo, status, currency)
			values ($1,$2,$3,nullif($4,''),nullif($5,'')::uuid,$6,$7,nullif($8,''),$9,$10) returning id`,
			tenantID, number, customer, email, partyID, issue, due, memo, status, invCur).Scan(&invID)
		if qerr != nil {
			return httpx.Conflict("invoice number exists")
		}
		for _, l := range lines {
			if _, err := tx.Exec(ctx, `
				insert into invoice_lines (tenant_id, invoice_id, description, quantity, unit_cents, tax_cents, account_code, tax_code_code)
				values ($1,$2,$3,$4::numeric,$5,$6,nullif($7,''),$8)`,
				tenantID, invID, l.Description, nz(l.Quantity, "1"), l.UnitCents, l.TaxCents, l.AccountCode, l.TaxCodeCode); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tenantID, "invoice.create", "invoice", invID, nil, map[string]any{"number": number, "status": status})
	})
	if err != nil {
		return "", err
	}
	if send {
		jlines := []JournalLineInput{
			{AccountCode: "1000", DebitCents: 0},
		}
		jlines = jlines[:0]
		sub, tax, total := docTotal(lines)
		m, _ := s.MappingPublic(ctx)
		ar := codeOr(m, "receivable", "1100")
		rev := codeOr(m, "revenue", "4010")
		taxp := codeOr(m, "tax_payable", "2100")
		jlines = append(jlines, JournalLineInput{AccountCode: ar, DebitCents: total})
		for _, l := range lines {
			amt := (l.UnitCents * parseDecimal100(l.Quantity)) / 100
			acct := l.AccountCode
			if acct == "" {
				acct = rev
			}
			if amt > 0 {
				jlines = append(jlines, JournalLineInput{AccountCode: acct, CreditCents: amt})
			}
		}
		if tax > 0 {
			jlines = append(jlines, JournalLineInput{AccountCode: taxp, CreditCents: tax})
		}
		_ = sub
		jid, _, err := s.PostJournal(ctx, issue, "Invoice "+number, "invoice", invID, "inv:"+invID, jlines)
		if err != nil {
			return invID, err
		}
		_ = s.tenant(ctx, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `update invoices set journal_id=$2 where id=$1 and tenant_id=$3`, invID, jid, tenantID)
			return err
		})
	}
	if s.Store != nil {
		_, _, total := docTotal(lines)
		_, _ = s.EnqueueWebhookEvent(ctx, "invoice.created", map[string]any{
			"invoice_id": invID, "number": number, "customer_name": customer, "total_cents": total,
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

// orgCurrency returns the tenant's configured currency, or USD when unset.
func orgCurrency(ctx context.Context, tx pgx.Tx) string {
	var c string
	_ = tx.QueryRow(ctx, `select coalesce(nullif(currency,''),'USD') from tenants where id=$1`, httpx.TenantID(ctx)).Scan(&c)
	if c == "" {
		return "USD"
	}
	return c
}

// CreateBill creates a draft bill. Approve+post is a separate step.
func (s *Service) CreateBill(ctx context.Context, number, vendor, issue, due, memo string, lines []DocLineInput) (string, error) {
	return s.CreateBillPO(ctx, number, vendor, "", issue, due, memo, lines)
}

// CreateBillPO is CreateBill with an optional purchase_order_id link
// (0018). The link drives the three-way match; bill lines may carry
// po_line_id individually.
func (s *Service) CreateBillPO(ctx context.Context, number, vendor, purchaseOrderID, issue, due, memo string, lines []DocLineInput) (string, error) {
	tenantID := httpx.TenantID(ctx)
	var billID string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		cur := orgCurrency(ctx, tx)
		if number == "" {
			var gen string
			_ = tx.QueryRow(ctx, `select 'BILL-' || lpad((count(*)+1)::text, 6, '0') from bills where tenant_id=$1`, tenantID).Scan(&gen)
			if gen != "" {
				number = gen
			}
		}
		qerr := tx.QueryRow(ctx, `
			insert into bills (tenant_id, number, vendor_name, issue_date, due_date, memo, created_by, purchase_order_id, currency)
			values ($1,$2,$3,$4,$5,nullif($6,''),nullif($7,'')::uuid,nullif($8,'')::uuid,$9) returning id`,
			tenantID, number, vendor, issue, due, memo, httpx.UserID(ctx), purchaseOrderID, cur).Scan(&billID)
		if qerr != nil {
			return httpx.Conflict("bill number exists")
		}
		for _, l := range lines {
			if _, err := tx.Exec(ctx, `
				insert into bill_lines (tenant_id, bill_id, description, quantity, unit_cents, tax_cents, account_code, tax_code_code, po_line_id)
				values ($1,$2,$3,$4::numeric,$5,$6,nullif($7,''),$8,nullif($9,'')::uuid)`,
				tenantID, billID, l.Description, nz(l.Quantity, "1"), l.UnitCents, l.TaxCents, l.AccountCode, l.TaxCodeCode, l.POLineID); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tenantID, "bill.create", "bill", billID, nil, map[string]any{"number": number})
	})
	return billID, err
}

// RecordInvoicePayment is kept for compatibility; new code pays via
// RecordInvoicePaymentV2 (tax-inclusive remaining, credit-note aware).
// RecordInvoicePayment allocates a payment and posts Dr Cash / Cr AR.
func (s *Service) RecordInvoicePayment(ctx context.Context, invoiceID string, amount int64, date, method string) error {
	return s.RecordInvoicePaymentV2(ctx, invoiceID, amount, date, method, "")
}

// RecordInvoicePayment allocates a payment and posts Dr Cash / Cr AR.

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
				and jl.journal_id in (select id from journals where tenant_id=a.tenant_id and status in ('posted','reversed') and journal_date <= $2::date)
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

// TrialBalanceFiltered is TrialBalance with an optional dimension filter.
// Empty filter value means no filter on that dimension. Filtered sums
// still tie: debit minus credit over any slice of a balanced journal set
// nets to the same residual as the full trial balance slice.
func (s *Service) TrialBalanceFiltered(ctx context.Context, asOf, entityCode, costCenterCode, projectCode string) ([]ReportRow, int64, int64, error) {
	return s.TrialBalanceFilteredDept(ctx, asOf, entityCode, costCenterCode, projectCode, "")
}

func (s *Service) TrialBalanceFilteredDept(ctx context.Context, asOf, entityCode, costCenterCode, projectCode, deptCode string) ([]ReportRow, int64, int64, error) {
	tenantID := httpx.TenantID(ctx)
	var rows []ReportRow
	var td, tc int64
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		q, err := tx.Query(ctx, `
			select a.code, a.name, a.type, coalesce(sum(jl.debit_cents),0), coalesce(sum(jl.credit_cents),0)
			from accounts a
			left join journal_lines jl on jl.account_id=a.id and jl.tenant_id=a.tenant_id
				and jl.journal_id in (select id from journals where tenant_id=a.tenant_id and status in ('posted','reversed') and journal_date <= $2::date)
				and ($3='' or jl.entity_code=$3) and ($4='' or jl.cost_center_code=$4) and ($5='' or jl.project_code=$5) and ($6='' or jl.department_code=$6)
			where a.tenant_id=$1
			group by a.code, a.name, a.type order by a.code`, tenantID, asOf, entityCode, costCenterCode, projectCode, deptCode)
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

// IntercompanyElimination posts, for one elimination account, the mirror
// of all posted lines tagged with the given entity pair marker in memo.
// Used only for lines whose account code is an intercompany account:
// debit and credit legs between entities cancel exactly to the cent
// because amounts are copied, never recomputed.
func (s *Service) IntercompanyElimination(ctx context.Context, date, entityCode, accountCode, memo string) (string, string, error) {
	if httpx.ActorType(ctx) == "agent" {
		return "", "", httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	tenantID := httpx.TenantID(ctx)
	var lines []JournalLineInput
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		// Mirror every line of each posted journal that carries an
		// intercompany leg on this account for this entity. Amounts are
		// copied, never recomputed, so the mirror cancels the original
		// to the cent and the elimination journal balances by construction.
		rows, err := tx.Query(ctx, `
			select a2.code, jl2.debit_cents, jl2.credit_cents, coalesce(jl2.memo,''), jl2.entity_code, jl2.cost_center_code, jl2.project_code, coalesce(jl2.department_code,'')
			from journals j
			join journal_lines jl on jl.journal_id=j.id and jl.tenant_id=j.tenant_id
			join accounts a on a.id=jl.account_id
			join journal_lines jl2 on jl2.journal_id=j.id and jl2.tenant_id=j.tenant_id
			join accounts a2 on a2.id=jl2.account_id
			where j.tenant_id=$1 and j.status in ('posted','reversed') and a.code=$2
			  and jl.entity_code=$3 and jl.memo like '%intercompany%'
			order by j.id, jl2.id`, tenantID, accountCode, entityCode)
		if err != nil {
			return err
		}
		for rows.Next() {
			var l JournalLineInput
			if err := rows.Scan(&l.AccountCode, &l.DebitCents, &l.CreditCents, &l.Memo, &l.EntityCode, &l.CostCenterCode, &l.ProjectCode, &l.DepartmentCode); err != nil {
				rows.Close()
				return err
			}
			l.DebitCents, l.CreditCents = l.CreditCents, l.DebitCents
			l.Memo = "elimination " + l.Memo
			lines = append(lines, l)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		if len(lines) == 0 {
			return httpx.BadRequest("no intercompany lines to eliminate")
		}
		return nil
	})
	if err != nil {
		return "", "", err
	}
	return s.PostJournal(ctx, date, memo, "elimination", entityCode, "elim:"+entityCode+":"+date, lines)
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
				  coalesce(sum(total),0) - coalesce(sum(paid),0) - coalesce(sum(credited),0) as open_cents
				from (
				  select i2.id, i2.due_date,
				    (select coalesce(sum(il.quantity*il.unit_cents),0)::bigint + coalesce(sum(il.tax_cents),0) from invoice_lines il where il.invoice_id=i2.id) as total,
				    (select coalesce(sum(amount_cents),0) from payments p where p.invoice_id=i2.id and p.kind in ('invoice_payment','write_off')) as paid,
				    (select coalesce(sum(cl.quantity*cl.unit_cents)::bigint + sum(cl.tax_cents),0) from credit_note_lines cl join credit_notes cn on cn.id=cl.credit_note_id where cn.invoice_id=i2.id and cn.status='issued') as credited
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
				    (select coalesce(sum(bl.quantity*bl.unit_cents),0)::bigint + coalesce(sum(bl.tax_cents),0) from bill_lines bl where bl.bill_id=b2.id) as total,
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
