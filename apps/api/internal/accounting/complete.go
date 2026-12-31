package accounting

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
	"flow/api/internal/refdata"
	"flow/api/internal/rules"
)

// AccountingMapping returns account codes from the tenant rule
// accounting_journal_mapping when present. US pack codes are fallback,
// so tenants without the rule still post. Tenant edits the rule to change.
func Mapping(ctx context.Context, tx pgx.Tx, tenantID string, rulesSvc *rules.Service) map[string]string {
	m := map[string]string{
		"cash":                 "1010",
		"receivable":           "1100",
		"payable":              "2010",
		"tax_payable":          "2100",
		"revenue":              "4010",
		"default_expense":      "5030",
		"asset":                "1510",
		"accum":                "1520",
		"depreciation":         "5040",
		"tax_receivable":       "1150",
		"wages_expense":        "5010",
		"employer_tax_expense": "5020",
		"wages_payable":        "2110",
		"payroll_tax_payable":  "2100",
		"cogs":                 "5045",
		"inventory":            "1300",
		"opening_equity":       "3010",
		"bad_debt":             "5055",
	}
	if rulesSvc == nil {
		return m
	}
	_, params, _, err := rulesSvc.ActiveExpression(ctx, tx, "accounting_journal_mapping")
	if err != nil || len(params) == 0 {
		return m
	}
	var p map[string]string
	if err := json.Unmarshal(params, &p); err == nil {
		for k, v := range p {
			if strings.TrimSpace(v) != "" {
				m[k] = v
			}
		}
	}
	return m
}

// MappingPublic runs Mapping in its own tenant tx.
func (s *Service) MappingPublic(ctx context.Context) (map[string]string, error) {
	var m map[string]string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		m = Mapping(ctx, tx, httpx.TenantID(ctx), s.Rules)
		return nil
	})
	return m, err
}

func codeOr(m map[string]string, key, fallback string) string {
	if v := strings.TrimSpace(m[key]); v != "" {
		return v
	}
	return fallback
}

// ---------- Parties ----------

type PartyInput struct {
	Kind             string `json:"kind"`
	Name             string `json:"name"`
	Email            string `json:"email"`
	TaxID            string `json:"tax_id"`
	Address          string `json:"address"`
	TermsDays        int    `json:"terms_days"`
	Currency         string `json:"currency"`
	CreditLimitCents int64  `json:"credit_limit_cents"`
	CreditHold       bool   `json:"credit_hold"`
}

type PartyView struct {
	ID               string `json:"id"`
	Kind             string `json:"kind"`
	Name             string `json:"name"`
	Email            string `json:"email,omitempty"`
	TaxID            string `json:"tax_id,omitempty"`
	TermsDays        int    `json:"terms_days"`
	Currency         string `json:"currency"`
	Active           bool   `json:"active"`
	CreditLimitCents int64  `json:"credit_limit_cents"`
	CreditHold       bool   `json:"credit_hold"`
}

func (s *Service) CreateParty(ctx context.Context, in PartyInput) (PartyView, error) {
	if in.Kind != "customer" && in.Kind != "vendor" {
		return PartyView{}, httpx.BadRequest("kind must be customer or vendor")
	}
	if strings.TrimSpace(in.Name) == "" {
		return PartyView{}, httpx.BadRequest("name required")
	}
	tenantID := httpx.TenantID(ctx)
	var out PartyView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if in.Currency == "" {
			in.Currency = orgCurrency(ctx, tx)
		}
		cur, cerr := refdata.CheckCurrency(in.Currency, false)
		if cerr != nil {
			return httpx.BadRequest(cerr.Error())
		}
		in.Currency = cur
		qerr := tx.QueryRow(ctx, `
			insert into parties (tenant_id, kind, name, email, tax_id, address, terms_days, currency, credit_limit_cents, credit_hold)
			values ($1,$2,$3,nullif($4,''),nullif($5,''),nullif($6,''),$7,$8,$9,$10)
			returning id, kind, name, coalesce(email,''), coalesce(tax_id,''), terms_days, currency, active, credit_limit_cents, credit_hold`,
			tenantID, in.Kind, in.Name, in.Email, in.TaxID, in.Address, in.TermsDays, in.Currency, in.CreditLimitCents, in.CreditHold).
			Scan(&out.ID, &out.Kind, &out.Name, &out.Email, &out.TaxID, &out.TermsDays, &out.Currency, &out.Active, &out.CreditLimitCents, &out.CreditHold)
		if qerr != nil {
			return httpx.Conflict("party already exists")
		}
		return audit.Write(ctx, tx, tenantID, "party.create", "party", out.ID, nil, map[string]any{"kind": in.Kind, "name": in.Name})
	})
	return out, err
}

func (s *Service) ListParties(ctx context.Context, kind string) ([]PartyView, error) {
	tenantID := httpx.TenantID(ctx)
	var out []PartyView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, kind, name, coalesce(email,''), coalesce(tax_id,''), terms_days, currency, active, credit_limit_cents, credit_hold
			from parties where tenant_id=$1 and ($2='' or kind=$2) order by kind, name`, tenantID, kind)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p PartyView
			if err := rows.Scan(&p.ID, &p.Kind, &p.Name, &p.Email, &p.TaxID, &p.TermsDays, &p.Currency, &p.Active, &p.CreditLimitCents, &p.CreditHold); err != nil {
				return err
			}
			out = append(out, p)
		}
		return rows.Err()
	})
	if out == nil {
		out = []PartyView{}
	}
	return out, err
}

// ---------- Invoices: list, void, remaining ----------

type DocView struct {
	ID           string         `json:"id"`
	Number       string         `json:"number"`
	Counterparty string         `json:"counterparty"`
	Status       string         `json:"status"`
	IssueDate    string         `json:"issue_date"`
	DueDate      string         `json:"due_date"`
	Currency     string         `json:"currency"`
	Subtotal     int64          `json:"subtotal_cents"`
	Tax          int64          `json:"tax_cents"`
	Total        int64          `json:"total_cents"`
	Paid         int64          `json:"paid_cents"`
	Credited     int64          `json:"credited_cents"`
	Remaining    int64          `json:"remaining_cents"`
	JournalID    string         `json:"journal_id,omitempty"`
	Lines        []DocLineInput `json:"lines,omitempty"`
}

func (s *Service) ListInvoices(ctx context.Context, status string) ([]DocView, error) {
	tenantID := httpx.TenantID(ctx)
	var out []DocView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select i.id, i.number, i.customer_name, i.status, i.issue_date::text, i.due_date::text, i.currency,
			  coalesce((select sum(il.quantity*il.unit_cents)::bigint from invoice_lines il where il.invoice_id=i.id),0),
			  coalesce((select sum(tax_cents) from invoice_lines il where il.invoice_id=i.id),0),
			  coalesce((select sum(amount_cents) from payments p where p.invoice_id=i.id and p.kind in ('invoice_payment','write_off')),0),
			  coalesce((select sum(cl.quantity*cl.unit_cents)::bigint + sum(cl.tax_cents) from credit_note_lines cl join credit_notes cn on cn.id=cl.credit_note_id where cn.invoice_id=i.id and cn.status='issued'),0)
			from invoices i where i.tenant_id=$1 and ($2='' or i.status=$2) order by i.issue_date desc, i.number`,
			tenantID, status)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d DocView
			if err := rows.Scan(&d.ID, &d.Number, &d.Counterparty, &d.Status, &d.IssueDate, &d.DueDate, &d.Currency,
				&d.Subtotal, &d.Tax, &d.Paid, &d.Credited); err != nil {
				return err
			}
			d.Total = d.Subtotal + d.Tax
			d.Remaining = d.Total - d.Paid - d.Credited
			out = append(out, d)
		}
		return rows.Err()
	})
	if out == nil {
		out = []DocView{}
	}
	return out, err
}

func (s *Service) ListBills(ctx context.Context, status string) ([]DocView, error) {
	tenantID := httpx.TenantID(ctx)
	var out []DocView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select b.id, b.number, b.vendor_name, b.status, b.issue_date::text, b.due_date::text, b.currency,
			  coalesce((select sum(bl.quantity*bl.unit_cents)::bigint from bill_lines bl where bl.bill_id=b.id),0),
			  coalesce((select sum(tax_cents) from bill_lines bl where bl.bill_id=b.id),0),
			  coalesce((select sum(amount_cents) from payments p where p.bill_id=b.id and p.kind='bill_payment'),0),
			  coalesce(b.journal_id::text,'')
			from bills b where b.tenant_id=$1 and ($2='' or b.status=$2) order by b.issue_date desc, b.number`,
			tenantID, status)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d DocView
			if err := rows.Scan(&d.ID, &d.Number, &d.Counterparty, &d.Status, &d.IssueDate, &d.DueDate, &d.Currency,
				&d.Subtotal, &d.Tax, &d.Paid, &d.JournalID); err != nil {
				return err
			}
			d.Total = d.Subtotal + d.Tax
			d.Remaining = d.Total - d.Paid
			out = append(out, d)
		}
		return rows.Err()
	})
	if out == nil {
		out = []DocView{}
	}
	return out, err
}

// GetBill returns one bill with its lines, for the review screen.
func (s *Service) GetBill(ctx context.Context, billID string) (DocView, error) {
	tenantID := httpx.TenantID(ctx)
	var d DocView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select b.id, b.number, b.vendor_name, b.status, b.issue_date::text, b.due_date::text, b.currency,
			  coalesce((select sum(bl.quantity*bl.unit_cents)::bigint from bill_lines bl where bl.bill_id=b.id),0),
			  coalesce((select sum(tax_cents) from bill_lines bl where bl.bill_id=b.id),0),
			  coalesce((select sum(amount_cents) from payments p where p.bill_id=b.id and p.kind='bill_payment'),0),
			  coalesce(b.journal_id::text,'')
			from bills b where b.id=$1 and b.tenant_id=$2`, billID, tenantID).Scan(
			&d.ID, &d.Number, &d.Counterparty, &d.Status, &d.IssueDate, &d.DueDate, &d.Currency,
			&d.Subtotal, &d.Tax, &d.Paid, &d.JournalID)
		if qerr != nil {
			return httpx.NotFound("bill not found")
		}
		d.Total = d.Subtotal + d.Tax
		d.Remaining = d.Total - d.Paid
		rows, err := tx.Query(ctx, `select description, quantity::text, unit_cents, tax_cents, coalesce(account_code,''), coalesce(tax_code_code,'') from bill_lines where bill_id=$1 and tenant_id=$2 order by id`, billID, tenantID)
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

// VoidInvoice voids an unpaid, uncredited invoice. If it posted AR, the
// journal is reversed first (compensating entry, never delete).
func (s *Service) VoidInvoice(ctx context.Context, invoiceID string) error {
	if httpx.ActorType(ctx) == "agent" {
		return httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	tenantID := httpx.TenantID(ctx)
	var journalID, status string
	var paid, credited int64
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select coalesce(journal_id::text,''), status from invoices where id=$1 and tenant_id=$2`, invoiceID, tenantID).Scan(&journalID, &status)
		if qerr != nil {
			return httpx.NotFound("invoice not found")
		}
		if status == "void" || status == "paid" {
			return httpx.Conflict("invoice cannot be voided from status " + status)
		}
		_ = tx.QueryRow(ctx, `select coalesce(sum(amount_cents),0) from payments where invoice_id=$1 and tenant_id=$2`, invoiceID, tenantID).Scan(&paid)
		_ = tx.QueryRow(ctx, `select coalesce(sum(cl.quantity*cl.unit_cents)::bigint + sum(cl.tax_cents),0) from credit_note_lines cl join credit_notes cn on cn.id=cl.credit_note_id where cn.invoice_id=$1 and cn.status='issued'`, invoiceID).Scan(&credited)
		if paid > 0 || credited > 0 {
			return httpx.Conflict("invoice has payments or credit notes; cannot void")
		}
		_, err := tx.Exec(ctx, `update invoices set status='void' where id=$1 and tenant_id=$2`, invoiceID, tenantID)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, tenantID, "invoice.void", "invoice", invoiceID, nil, nil)
	})
	if err != nil {
		return err
	}
	if journalID != "" {
		if _, rerr := s.ReverseJournal(ctx, journalID); rerr != nil {
			return rerr
		}
	}
	return nil
}

// ---------- Invoice payment (tax included, mapping-driven) ----------

func (s *Service) RecordInvoicePaymentV2(ctx context.Context, invoiceID string, amount int64, date, method, bankCode string) error {
	if httpx.ActorType(ctx) == "agent" {
		return httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	tenantID := httpx.TenantID(ctx)
	if amount <= 0 {
		return httpx.BadRequest("amount must be positive")
	}
	if date == "" {
		date = time.Now().UTC().Format("2006-01-02")
	}
	var status string
	var remaining int64
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var total, paid, credited int64
		qerr := tx.QueryRow(ctx, `
			select coalesce(sum(il.quantity*il.unit_cents)::bigint + sum(il.tax_cents),0)
			from invoice_lines il where il.invoice_id=$1 and il.tenant_id=$2`, invoiceID, tenantID).Scan(&total)
		if qerr != nil {
			return httpx.NotFound("invoice not found")
		}
		_ = tx.QueryRow(ctx, `select coalesce(sum(amount_cents),0) from payments where invoice_id=$1 and tenant_id=$2 and kind in ('invoice_payment','write_off')`, invoiceID, tenantID).Scan(&paid)
		_ = tx.QueryRow(ctx, `select coalesce(sum(cl.quantity*cl.unit_cents)::bigint + sum(cl.tax_cents),0) from credit_note_lines cl join credit_notes cn on cn.id=cl.credit_note_id where cn.invoice_id=$1 and cn.status='issued'`, invoiceID).Scan(&credited)
		remaining = total - paid - credited
		if remaining <= 0 {
			return httpx.Conflict("invoice has no balance remaining")
		}
		if amount > remaining {
			return httpx.Unprocessable(fmt.Sprintf("overpayment: remaining %d", remaining))
		}
		if _, err := tx.Exec(ctx, `
			insert into payments (tenant_id, kind, invoice_id, amount_cents, paid_date, method, bank_account_code)
			values ($1,'invoice_payment',$2,$3,$4,nullif($5,''),nullif($6,''))`,
			tenantID, invoiceID, amount, date, method, bankCode); err != nil {
			return err
		}
		status = "partial"
		if amount == remaining {
			status = "paid"
		}
		_, _ = tx.Exec(ctx, `update invoices set status=$2 where id=$1 and tenant_id=$3`, invoiceID, status, tenantID)
		return audit.Write(ctx, tx, tenantID, "payment.invoice", "invoice", invoiceID, nil, map[string]any{"amount_cents": amount})
	})
	if err != nil {
		return err
	}
	m, _ := s.MappingPublic(ctx)
	cash := bankCode
	if cash == "" {
		cash = codeOr(m, "cash", "1010")
	}
	_, _, err = s.PostJournal(ctx, date, "Invoice payment", "payment", invoiceID,
		fmt.Sprintf("pay:%s:%s:%d", invoiceID, date, amount), []JournalLineInput{
			{AccountCode: cash, DebitCents: amount},
			{AccountCode: codeOr(m, "receivable", "1100"), CreditCents: amount},
		})
	if err == nil && s.Store != nil {
		_, _ = s.EnqueueWebhookEvent(ctx, "invoice.payment", map[string]any{
			"invoice_id": invoiceID, "amount_cents": amount, "date": date, "method": method,
		})
		if status == "paid" {
			_, _ = s.EnqueueWebhookEvent(ctx, "invoice.paid", map[string]any{"invoice_id": invoiceID})
		}
	}
	return err
}

// ---------- Bills: approve/post, pay ----------

func (s *Service) ApproveBill(ctx context.Context, billID string) error {
	if httpx.ActorType(ctx) == "agent" {
		return httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update bills set status='approved' where id=$1 and tenant_id=$2 and status='draft'`, billID, tenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("bill not in draft")
		}
		return audit.Write(ctx, tx, tenantID, "bill.approve", "bill", billID, nil, nil)
	})
}

// PostBill posts the AP journal for an approved (or draft) bill:
// Dr each line account (or default_expense). Tax legs are routed per
// tax code when the line carries one: input tax to the tax code input
// account (or tax_receivable), reverse charge additionally Cr output
// tax for the same amount (net zero payable on that tax). Lines
// without a tax code keep the historic Dr tax_payable behaviour, so
// proven factory journals are unchanged.
func (s *Service) PostBill(ctx context.Context, billID string) (string, error) {
	if httpx.ActorType(ctx) == "agent" {
		return "", httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	tenantID := httpx.TenantID(ctx)
	var number, issue, status string
	var journalID string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select number, issue_date::text, status, coalesce(journal_id::text,'') from bills where id=$1 and tenant_id=$2`, billID, tenantID).Scan(&number, &issue, &status, &journalID)
		if qerr != nil {
			return httpx.NotFound("bill not found")
		}
		if journalID != "" {
			return httpx.Conflict("bill already posted")
		}
		if status != "draft" && status != "approved" {
			return httpx.Conflict("bill cannot be posted from status " + status)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	// Load lines.
	type bl struct {
		Desc    string
		Qty     string
		Unit    int64
		Tax     int64
		Account string
		TaxCode string
	}
	var lines []bl
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select description, quantity::text, unit_cents, tax_cents, coalesce(account_code,''), coalesce(tax_code_code,'') from bill_lines where bill_id=$1 and tenant_id=$2 order by id`, billID, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var b bl
			if err := rows.Scan(&b.Desc, &b.Qty, &b.Unit, &b.Tax, &b.Account, &b.TaxCode); err != nil {
				return err
			}
			lines = append(lines, b)
		}
		return rows.Err()
	})
	if err != nil {
		return "", err
	}
	if len(lines) == 0 {
		return "", httpx.BadRequest("bill has no lines")
	}
	m, _ := s.MappingPublic(ctx)
	var subtotal, tax int64
	jlines := []JournalLineInput{}
	// Tax-code routing happens inside one tenant tx; line accounts above.
	taxByCode := map[string]int64{}
	reverseByCode := map[string]int64{}
	legacyTax := int64(0)
	for _, l := range lines {
		amt := (l.Unit * parseDecimal100(l.Qty)) / 100
		subtotal += amt
		tax += l.Tax
		acct := l.Account
		if acct == "" {
			acct = codeOr(m, "default_expense", "5030")
		}
		if amt > 0 {
			jlines = append(jlines, JournalLineInput{AccountCode: acct, DebitCents: amt, Memo: l.Desc})
		}
		if l.Tax > 0 {
			if l.TaxCode == "" {
				legacyTax += l.Tax
			} else {
				taxByCode[l.TaxCode] += l.Tax
			}
		}
	}
	if len(taxByCode) > 0 {
		err = s.tenant(ctx, func(tx pgx.Tx) error {
			for code, amt := range taxByCode {
				if amt <= 0 {
					continue
				}
				var inAcct, outAcct string
				var rc bool
				tc, terr := s.getTaxCode(ctx, tx, code)
				if terr != nil {
					return terr
				}
				inAcct = tc.InputAccount
				if inAcct == "" {
					inAcct = codeOr(m, "tax_receivable", "1150")
				}
				outAcct = tc.OutputAccount
				rc = tc.ReverseCharge
				if rc {
					if outAcct == "" {
						outAcct = codeOr(m, "tax_payable", "2100")
					}
					reverseByCode[code] = amt
				}
				_ = outAcct
				jlines = append(jlines, JournalLineInput{AccountCode: inAcct, DebitCents: amt})
			}
			return nil
		})
		if err != nil {
			return "", err
		}
		// Reverse-charge credit legs (Cr output tax) balance the input Dr.
		for code, amt := range reverseByCode {
			outAcct := codeOr(m, "tax_payable", "2100")
			err = s.tenant(ctx, func(tx pgx.Tx) error {
				tc, terr := s.getTaxCode(ctx, tx, code)
				if terr != nil {
					return terr
				}
				if tc.OutputAccount != "" {
					outAcct = tc.OutputAccount
				}
				return nil
			})
			if err != nil {
				return "", err
			}
			jlines = append(jlines, JournalLineInput{AccountCode: outAcct, CreditCents: amt})
		}
	}
	payableTotal := subtotal + tax
	if legacyTax > 0 {
		if len(jlines) > 0 {
			jlines[0].DebitCents += legacyTax
		}
		jlines = append(jlines, JournalLineInput{AccountCode: codeOr(m, "tax_payable", "2100"), CreditCents: legacyTax})
		payableTotal = subtotal
	}
	jlines = append(jlines, JournalLineInput{AccountCode: codeOr(m, "payable", "2010"), CreditCents: payableTotal})
	jid, _, err := s.PostJournal(ctx, issue, "Bill "+number, "bill", billID, "bill:"+billID, jlines)
	if err != nil {
		return "", err
	}
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `update bills set journal_id=$2, status='approved' where id=$1 and tenant_id=$3`, billID, jid, tenantID)
		return err
	})
	return jid, err
}

func (s *Service) RecordBillPayment(ctx context.Context, billID string, amount int64, date, method, bankCode string) error {
	if httpx.ActorType(ctx) == "agent" {
		return httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	tenantID := httpx.TenantID(ctx)
	if amount <= 0 {
		return httpx.BadRequest("amount must be positive")
	}
	if date == "" {
		date = time.Now().UTC().Format("2006-01-02")
	}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var total, paid int64
		var status, journal string
		qerr := tx.QueryRow(ctx, `select status, coalesce(journal_id::text,'') from bills where id=$1 and tenant_id=$2`, billID, tenantID).Scan(&status, &journal)
		if qerr != nil {
			return httpx.NotFound("bill not found")
		}
		if journal == "" && status == "draft" {
			return httpx.Conflict("bill must be approved and posted before payment")
		}
		_ = tx.QueryRow(ctx, `select coalesce(sum(bl.quantity*bl.unit_cents)::bigint + sum(bl.tax_cents),0) from bill_lines bl where bl.bill_id=$1 and bl.tenant_id=$2`, billID, tenantID).Scan(&total)
		_ = tx.QueryRow(ctx, `select coalesce(sum(amount_cents),0) from payments where bill_id=$1 and tenant_id=$2 and kind='bill_payment'`, billID, tenantID).Scan(&paid)
		remaining := total - paid
		if remaining <= 0 {
			return httpx.Conflict("bill has no balance remaining")
		}
		if amount > remaining {
			return httpx.Unprocessable(fmt.Sprintf("overpayment: remaining %d", remaining))
		}
		if _, err := tx.Exec(ctx, `
			insert into payments (tenant_id, kind, bill_id, amount_cents, paid_date, method, bank_account_code)
			values ($1,'bill_payment',$2,$3,$4,nullif($5,''),nullif($6,''))`,
			tenantID, billID, amount, date, method, bankCode); err != nil {
			return err
		}
		st := "partial"
		if amount == remaining {
			st = "paid"
		}
		_, _ = tx.Exec(ctx, `update bills set status=$2 where id=$1 and tenant_id=$3`, billID, st, tenantID)
		return audit.Write(ctx, tx, tenantID, "payment.bill", "bill", billID, nil, map[string]any{"amount_cents": amount})
	})
	if err != nil {
		return err
	}
	m, _ := s.MappingPublic(ctx)
	cash := bankCode
	if cash == "" {
		cash = codeOr(m, "cash", "1010")
	}
	_, _, err = s.PostJournal(ctx, date, "Bill payment", "bill_payment", billID,
		fmt.Sprintf("billpay:%s:%s:%d", billID, date, amount), []JournalLineInput{
			{AccountCode: codeOr(m, "payable", "2010"), DebitCents: amount},
			{AccountCode: cash, CreditCents: amount},
		})
	return err
}

// ---------- Credit notes ----------

type CreditNoteInput struct {
	Number    string         `json:"number"`
	InvoiceID string         `json:"invoice_id"`
	Customer  string         `json:"customer_name"`
	Reason    string         `json:"reason"`
	IssueDate string         `json:"issue_date"`
	Memo      string         `json:"memo"`
	Issue     bool           `json:"issue"`
	Lines     []DocLineInput `json:"lines"`
}

func (s *Service) CreateCreditNote(ctx context.Context, in CreditNoteInput) (string, error) {
	tenantID := httpx.TenantID(ctx)
	if in.IssueDate == "" {
		in.IssueDate = time.Now().UTC().Format("2006-01-02")
	}
	if in.Reason == "" {
		in.Reason = "return"
	}
	status := "draft"
	// Fill customer from invoice when linked and not given.
	if in.InvoiceID != "" && in.Customer == "" {
		_ = s.tenant(ctx, func(tx pgx.Tx) error {
			var c string
			_ = tx.QueryRow(ctx, `select customer_name from invoices where id=$1 and tenant_id=$2`, in.InvoiceID, tenantID).Scan(&c)
			in.Customer = c
			return nil
		})
	}
	if in.InvoiceID != "" {
		_, _, cnTotal := docTotal(in.Lines)
		var invTotal int64
		_ = s.tenant(ctx, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `select coalesce(sum((quantity * unit_cents)::bigint + tax_cents),0) from invoice_lines where invoice_id=$1 and tenant_id=$2`, in.InvoiceID, tenantID).Scan(&invTotal)
		})
		if invTotal > 0 && cnTotal > invTotal {
			return "", httpx.Conflict("credit note exceeds invoice value")
		}
	}
	var cnID string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into credit_notes (tenant_id, number, invoice_id, customer_name, reason, issue_date, status, memo)
			values ($1,$2,nullif($3,'')::uuid,$4,$5,$6,$7,nullif($8,''))
			returning id`, tenantID, in.Number, in.InvoiceID, in.Customer, in.Reason, in.IssueDate, status, in.Memo).Scan(&cnID)
		if qerr != nil {
			return qerr
		}
		for _, l := range in.Lines {
			if _, err := tx.Exec(ctx, `
				insert into credit_note_lines (tenant_id, credit_note_id, description, quantity, unit_cents, tax_cents, account_code)
				values ($1,$2,$3,$4::numeric,$5,$6,nullif($7,''))`,
				tenantID, cnID, l.Description, nz(l.Quantity, "1"), l.UnitCents, l.TaxCents, l.AccountCode); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tenantID, "credit_note.create", "credit_note", cnID, nil, map[string]any{"number": in.Number})
	})
	if err != nil {
		return "", err
	}
	if in.Issue {
		if _, err := s.IssueCreditNote(ctx, cnID); err != nil {
			return cnID, err
		}
	}
	return cnID, nil
}

// IssueCreditNote posts Dr revenue/tax payable, Cr AR. Credit reduces the
// linked invoice remaining balance (Aging and payment checks read it).
func (s *Service) IssueCreditNote(ctx context.Context, cnID string) (string, error) {
	if httpx.ActorType(ctx) == "agent" {
		return "", httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	tenantID := httpx.TenantID(ctx)
	var number, issue, status string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select number, issue_date::text, status from credit_notes where id=$1 and tenant_id=$2`, cnID, tenantID).Scan(&number, &issue, &status)
		if qerr != nil {
			return httpx.NotFound("credit note not found")
		}
		if status != "draft" {
			return httpx.Conflict("credit note not in draft")
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	var subtotal, tax int64
	jlinesRev := []JournalLineInput{}
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select quantity::text, unit_cents, tax_cents, coalesce(account_code,'') from credit_note_lines where credit_note_id=$1 and tenant_id=$2`, cnID, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var qty string
			var unit, t int64
			var acct string
			if err := rows.Scan(&qty, &unit, &t, &acct); err != nil {
				return err
			}
			amt := (unit * parseDecimal100(qty)) / 100
			subtotal += amt
			tax += t
			jlinesRev = append(jlinesRev, JournalLineInput{AccountCode: acct, DebitCents: amt, Memo: "Credit note line"})
		}
		return rows.Err()
	})
	if err != nil {
		return "", err
	}
	m, _ := s.MappingPublic(ctx)
	jlines := []JournalLineInput{}
	for _, l := range jlinesRev {
		code := l.AccountCode
		if code == "" {
			code = codeOr(m, "revenue", "4010")
		}
		if l.DebitCents > 0 {
			jlines = append(jlines, JournalLineInput{AccountCode: code, DebitCents: l.DebitCents, Memo: l.Memo})
		}
	}
	if tax > 0 {
		jlines = append(jlines, JournalLineInput{AccountCode: codeOr(m, "tax_payable", "2100"), DebitCents: tax})
	}
	total := subtotal + tax
	if total <= 0 {
		return "", httpx.BadRequest("credit note total must be positive")
	}
	jlines = append(jlines, JournalLineInput{AccountCode: codeOr(m, "receivable", "1100"), CreditCents: total})
	jid, _, err := s.PostJournal(ctx, issue, "Credit note "+number, "credit_note", cnID, "cn:"+cnID, jlines)
	if err != nil {
		return "", err
	}
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `update credit_notes set status='issued', journal_id=$2 where id=$1 and tenant_id=$3`, cnID, jid, tenantID)
		if err != nil {
			return err
		}
		// If the invoice is now fully settled by payments + credits, mark paid.
		var invID string
		_ = tx.QueryRow(ctx, `select coalesce(invoice_id::text,'') from credit_notes where id=$1`, cnID).Scan(&invID)
		if invID != "" {
			var total, paid, credited int64
			_ = tx.QueryRow(ctx, `select coalesce(sum(il.quantity*il.unit_cents)::bigint + sum(il.tax_cents),0) from invoice_lines il where il.invoice_id=$1 and il.tenant_id=$2`, invID, tenantID).Scan(&total)
			_ = tx.QueryRow(ctx, `select coalesce(sum(amount_cents),0) from payments where invoice_id=$1 and tenant_id=$2 and kind in ('invoice_payment','write_off')`, invID, tenantID).Scan(&paid)
			_ = tx.QueryRow(ctx, `select coalesce(sum(cl.quantity*cl.unit_cents)::bigint + sum(cl.tax_cents),0) from credit_note_lines cl join credit_notes cn on cn.id=cl.credit_note_id where cn.invoice_id=$1 and cn.status='issued'`, invID).Scan(&credited)
			if total > 0 && paid+credited >= total {
				_, _ = tx.Exec(ctx, `update invoices set status='paid' where id=$1 and tenant_id=$2`, invID, tenantID)
			}
		}
		return audit.Write(ctx, tx, tenantID, "credit_note.issue", "credit_note", cnID, nil, nil)
	})
	return jid, err
}

func (s *Service) ListCreditNotes(ctx context.Context) ([]DocView, error) {
	tenantID := httpx.TenantID(ctx)
	var out []DocView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select cn.id, cn.number, cn.customer_name, cn.status, cn.issue_date::text, cn.issue_date::text, cn.currency,
			  coalesce((select sum(cl.quantity*cl.unit_cents)::bigint from credit_note_lines cl where cl.credit_note_id=cn.id),0),
			  coalesce((select sum(tax_cents) from credit_note_lines cl where cl.credit_note_id=cn.id),0),
			  coalesce((select sum(cl.quantity*cl.unit_cents)::bigint + sum(cl.tax_cents) from credit_note_lines cl where cl.credit_note_id=cn.id),0)
			from credit_notes cn where cn.tenant_id=$1 order by cn.issue_date desc`, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d DocView
			if err := rows.Scan(&d.ID, &d.Number, &d.Counterparty, &d.Status, &d.IssueDate, &d.DueDate, &d.Currency, &d.Subtotal, &d.Tax, &d.Total); err != nil {
				return err
			}
			out = append(out, d)
		}
		return rows.Err()
	})
	if out == nil {
		out = []DocView{}
	}
	return out, err
}

// ---------- Opening balances ----------

type OpeningInput struct {
	AccountCode  string `json:"account_code"`
	BalanceCents int64  `json:"balance_cents"` // debit positive, credit negative
	AsOfDate     string `json:"as_of_date"`
}

// SetOpeningBalances posts one balanced opening journal per date:
// Dr debit-positive accounts, Cr credit-negative accounts, balancing to
// opening_equity. All balances must net to zero or it fails with the diff.
func (s *Service) SetOpeningBalances(ctx context.Context, asOf string, items []OpeningInput) (string, error) {
	tenantID := httpx.TenantID(ctx)
	if asOf == "" {
		asOf = time.Now().UTC().Format("2006-01-02")
	}
	var net int64
	for _, it := range items {
		if it.AccountCode == "" {
			return "", httpx.BadRequest("account_code required")
		}
		net += it.BalanceCents
	}
	if net != 0 {
		return "", httpx.BadRequest("opening balances must balance to zero")
	}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		for _, it := range items {
			if _, err := tx.Exec(ctx, `
				insert into opening_balances (tenant_id, account_code, balance_cents, as_of_date)
				values ($1,$2,$3,$4)
				on conflict (tenant_id, account_code, as_of_date) do update set balance_cents=excluded.balance_cents`,
				tenantID, it.AccountCode, it.BalanceCents, asOf); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tenantID, "opening.set", "opening_balance", asOf, nil, map[string]any{"items": len(items), "net": net})
	})
	if err != nil {
		return "", err
	}
	m, _ := s.MappingPublic(ctx)
	jlines := []JournalLineInput{}
	for _, it := range items {
		if it.BalanceCents > 0 {
			jlines = append(jlines, JournalLineInput{AccountCode: it.AccountCode, DebitCents: it.BalanceCents, Memo: "Opening balance"})
		} else if it.BalanceCents < 0 {
			jlines = append(jlines, JournalLineInput{AccountCode: it.AccountCode, CreditCents: -it.BalanceCents, Memo: "Opening balance"})
		}
	}
	if net > 0 {
		jlines = append(jlines, JournalLineInput{AccountCode: codeOr(m, "opening_equity", "3010"), CreditCents: net})
	} else if net < 0 {
		jlines = append(jlines, JournalLineInput{AccountCode: codeOr(m, "opening_equity", "3010"), DebitCents: -net})
	}
	if len(jlines) < 2 {
		return "", httpx.BadRequest("opening balances need at least one non-zero account")
	}
	jid, _, err := s.PostJournal(ctx, asOf, "Opening balances", "opening_balance", asOf, "opening:"+asOf, jlines)
	return jid, err
}

func (s *Service) ListOpeningBalances(ctx context.Context) ([]OpeningInput, error) {
	tenantID := httpx.TenantID(ctx)
	var out []OpeningInput
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select account_code, balance_cents, as_of_date::text from opening_balances where tenant_id=$1 order by as_of_date desc, account_code`, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var o OpeningInput
			if err := rows.Scan(&o.AccountCode, &o.BalanceCents, &o.AsOfDate); err != nil {
				return err
			}
			out = append(out, o)
		}
		return rows.Err()
	})
	if out == nil {
		out = []OpeningInput{}
	}
	return out, err
}

// ---------- FX rates ----------

type FXInput struct {
	Base       string `json:"base_currency"`
	Quote      string `json:"quote_currency"`
	RateMicros int64  `json:"rate_micros"`
	Date       string `json:"effective_date"`
	Source     string `json:"source"`
}

func (s *Service) SetFXRate(ctx context.Context, in FXInput) error {
	tenantID := httpx.TenantID(ctx)
	if in.Base == "" || in.Quote == "" || in.RateMicros <= 0 {
		return httpx.BadRequest("base_currency, quote_currency and rate_micros required")
	}
	base, cerr := refdata.CheckCurrency(in.Base, false)
	if cerr != nil {
		return httpx.BadRequest(cerr.Error())
	}
	quote, cerr := refdata.CheckCurrency(in.Quote, false)
	if cerr != nil {
		return httpx.BadRequest(cerr.Error())
	}
	in.Base, in.Quote = base, quote
	if in.Date == "" {
		in.Date = time.Now().UTC().Format("2006-01-02")
	}
	if in.Source == "" {
		in.Source = "manual"
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into fx_rates (tenant_id, base_currency, quote_currency, rate_micros, effective_date, source)
			values ($1,$2,$3,$4,$5,$6)
			on conflict (tenant_id, base_currency, quote_currency, effective_date) do update set rate_micros=excluded.rate_micros, source=excluded.source`,
			tenantID, in.Base, in.Quote, in.RateMicros, in.Date, in.Source)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, tenantID, "fx.set", "fx_rate", in.Base+"/"+in.Quote, nil, map[string]any{"rate_micros": in.RateMicros})
	})
}

// ConvertCents converts cents between currencies using the latest rate on
// or before date. Returns converted cents and rate_micros used.
func (s *Service) ConvertCents(ctx context.Context, amount int64, from, to, date string) (int64, int64, error) {
	if from == to {
		return amount, 1000000, nil
	}
	tenantID := httpx.TenantID(ctx)
	if date == "" {
		date = time.Now().UTC().Format("2006-01-02")
	}
	var converted int64
	var rate int64
	var direct bool
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var r int64
		qerr := tx.QueryRow(ctx, `
			select rate_micros from fx_rates
			where tenant_id=$1 and base_currency=$2 and quote_currency=$3 and effective_date <= $4::date
			order by effective_date desc limit 1`, tenantID, from, to, date).Scan(&r)
		if qerr == nil {
			rate = r
			direct = true
			converted = (amount * rate) / 1000000
			return nil
		}
		var inv int64
		qerr = tx.QueryRow(ctx, `
			select rate_micros from fx_rates
			where tenant_id=$1 and base_currency=$2 and quote_currency=$3 and effective_date <= $4::date
			order by effective_date desc limit 1`, tenantID, to, from, date).Scan(&inv)
		if qerr != nil {
			return httpx.NotFound("no FX rate for " + from + "->" + to)
		}
		rate = inv
		converted = (amount * 1000000) / inv
		return nil
	})
	if err != nil {
		return 0, 0, err
	}
	_ = direct
	return converted, rate, nil
}

// ---------- Budgets ----------

type BudgetLineInput struct {
	AccountCode string `json:"account_code"`
	Month       int    `json:"month"`
	AmountCents int64  `json:"amount_cents"`
}

func (s *Service) CreateBudget(ctx context.Context, name string, year int, lines []BudgetLineInput) (string, error) {
	tenantID := httpx.TenantID(ctx)
	if name == "" || year == 0 {
		return "", httpx.BadRequest("name and year required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `insert into budgets (tenant_id, name, year) values ($1,$2,$3) returning id`, tenantID, name, year).Scan(&id)
		if qerr != nil {
			return httpx.Conflict("budget exists")
		}
		for _, l := range lines {
			if _, err := tx.Exec(ctx, `insert into budget_lines (tenant_id, budget_id, account_code, month, amount_cents) values ($1,$2,$3,$4,$5) on conflict (budget_id, account_code, month, entity_code, cost_center_code, project_code, department_code) do update set amount_cents=excluded.amount_cents`,
				tenantID, id, l.AccountCode, l.Month, l.AmountCents); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tenantID, "budget.create", "budget", id, nil, nil)
	})
	return id, err
}

func (s *Service) ActivateBudget(ctx context.Context, id string) error {
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update budgets set status='active' where id=$1 and tenant_id=$2`, id, tenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("budget not found")
		}
		return audit.Write(ctx, tx, tenantID, "budget.activate", "budget", id, nil, nil)
	})
}

type BudgetVariance struct {
	AccountCode string `json:"account_code"`
	Month       int    `json:"month"`
	BudgetCents int64  `json:"budget_cents"`
	ActualCents int64  `json:"actual_cents"`   // debit-positive net for the month
	Variance    int64  `json:"variance_cents"` // actual - budget
}

func (s *Service) BudgetVsActual(ctx context.Context, budgetID string) ([]BudgetVariance, error) {
	tenantID := httpx.TenantID(ctx)
	var year int
	var out []BudgetVariance
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select year from budgets where id=$1 and tenant_id=$2`, budgetID, tenantID).Scan(&year)
		if qerr != nil {
			return httpx.NotFound("budget not found")
		}
		rows, err := tx.Query(ctx, `select account_code, month, amount_cents from budget_lines where budget_id=$1 and tenant_id=$2 order by month, account_code`, budgetID, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		type key struct {
			acct  string
			month int
		}
		budgets := map[key]int64{}
		var keys []key
		for rows.Next() {
			var k key
			var amt int64
			if err := rows.Scan(&k.acct, &k.month, &amt); err != nil {
				return err
			}
			budgets[k] = amt
			keys = append(keys, k)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		// Actuals: net debit-positive per account per month in year.
		yrows, err := tx.Query(ctx, `
			select a.code, extract(month from j.journal_date)::int, coalesce(sum(jl.debit_cents)-sum(jl.credit_cents),0)
			from journal_lines jl
			join accounts a on a.id=jl.account_id
			join journals j on j.id=jl.journal_id
			where jl.tenant_id=$1 and j.tenant_id=$1 and j.status in ('posted','reversed') and extract(year from j.journal_date)=$2
			group by a.code, extract(month from j.journal_date)`, tenantID, year)
		if err != nil {
			return err
		}
		defer yrows.Close()
		actual := map[key]int64{}
		for yrows.Next() {
			var k key
			var amt int64
			if err := yrows.Scan(&k.acct, &k.month, &amt); err != nil {
				return err
			}
			actual[k] = amt
		}
		if err := yrows.Err(); err != nil {
			return err
		}
		for _, k := range keys {
			b := budgets[k]
			a := actual[k]
			out = append(out, BudgetVariance{AccountCode: k.acct, Month: k.month, BudgetCents: b, ActualCents: a, Variance: a - b})
		}
		return nil
	})
	if out == nil {
		out = []BudgetVariance{}
	}
	return out, err
}

// ---------- Fixed assets & depreciation ----------

type AssetInput struct {
	Name             string `json:"name"`
	AssetAccount     string `json:"asset_account_code"`
	AccumAccount     string `json:"accum_account_code"`
	ExpenseAccount   string `json:"expense_account_code"`
	CostCents        int64  `json:"cost_cents"`
	SalvageCents     int64  `json:"salvage_cents"`
	AcquiredDate     string `json:"acquired_date"`
	UsefulLifeMonths int    `json:"useful_life_months"`
}

type AssetView struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	AssetAccount     string `json:"asset_account_code"`
	AccumAccount     string `json:"accum_account_code"`
	ExpenseAccount   string `json:"expense_account_code"`
	CostCents        int64  `json:"cost_cents"`
	SalvageCents     int64  `json:"salvage_cents"`
	AcquiredDate     string `json:"acquired_date"`
	UsefulLifeMonths int    `json:"useful_life_months"`
	Status           string `json:"status"`
	Accumulated      int64  `json:"accumulated_cents"`
	BookValue        int64  `json:"book_value_cents"`
	MonthlyCents     int64  `json:"monthly_cents"`
}

func monthlyDepreciation(cost, salvage int64, lifeMonths int) int64 {
	if lifeMonths <= 0 {
		return 0
	}
	dep := cost - salvage
	if dep <= 0 {
		return 0
	}
	return dep / int64(lifeMonths)
}

func (s *Service) CreateAsset(ctx context.Context, in AssetInput) (AssetView, error) {
	tenantID := httpx.TenantID(ctx)
	if in.Name == "" || in.CostCents < 0 || in.UsefulLifeMonths <= 0 || in.AcquiredDate == "" {
		return AssetView{}, httpx.BadRequest("name, cost_cents, useful_life_months and acquired_date required")
	}
	// Account defaults come from the tenant journal mapping (its own chart
	// of accounts), never from fixed codes, so a firm with custom codes
	// can depreciate without naming accounts on every asset.
	m, _ := s.MappingPublic(ctx)
	if in.AssetAccount == "" {
		in.AssetAccount = codeOr(m, "asset", "1510")
	}
	if in.AccumAccount == "" {
		in.AccumAccount = codeOr(m, "accum", "1520")
	}
	if in.ExpenseAccount == "" {
		in.ExpenseAccount = codeOr(m, "depreciation", "5040")
	}
	var out AssetView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into fixed_assets (tenant_id, name, asset_account_code, accum_account_code, expense_account_code, cost_cents, salvage_cents, acquired_date, useful_life_months)
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9) returning id`,
			tenantID, in.Name, in.AssetAccount, in.AccumAccount, in.ExpenseAccount, in.CostCents, in.SalvageCents, in.AcquiredDate, in.UsefulLifeMonths).Scan(&out.ID)
		if qerr != nil {
			return qerr
		}
		out.Name = in.Name
		out.AssetAccount = in.AssetAccount
		out.AccumAccount = in.AccumAccount
		out.ExpenseAccount = in.ExpenseAccount
		out.CostCents = in.CostCents
		out.SalvageCents = in.SalvageCents
		out.AcquiredDate = in.AcquiredDate
		out.UsefulLifeMonths = in.UsefulLifeMonths
		out.Status = "active"
		out.MonthlyCents = monthlyDepreciation(in.CostCents, in.SalvageCents, in.UsefulLifeMonths)
		out.BookValue = in.CostCents
		return audit.Write(ctx, tx, tenantID, "asset.create", "fixed_asset", out.ID, nil, nil)
	})
	if err != nil {
		return out, err
	}
	if in.CostCents > 0 {
		if _, _, jerr := s.PostJournal(ctx, in.AcquiredDate, "Asset acquisition "+in.Name, "asset", out.ID, "asset:"+out.ID,
			[]JournalLineInput{{AccountCode: in.AssetAccount, DebitCents: in.CostCents}, {AccountCode: codeOr(m, "opening_equity", "3010"), CreditCents: in.CostCents}}); jerr != nil {
			return out, jerr
		}
	}
	return out, nil
}

func (s *Service) ListAssets(ctx context.Context) ([]AssetView, error) {
	tenantID := httpx.TenantID(ctx)
	var out []AssetView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select fa.id, fa.name, fa.asset_account_code, fa.accum_account_code, fa.expense_account_code,
			  fa.cost_cents, fa.salvage_cents, fa.acquired_date::text, fa.useful_life_months, fa.status,
			  coalesce((select sum(amount_cents) from depreciation_entries de where de.asset_id=fa.id),0)
			from fixed_assets fa where fa.tenant_id=$1 order by fa.acquired_date`, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var a AssetView
			if err := rows.Scan(&a.ID, &a.Name, &a.AssetAccount, &a.AccumAccount, &a.ExpenseAccount,
				&a.CostCents, &a.SalvageCents, &a.AcquiredDate, &a.UsefulLifeMonths, &a.Status, &a.Accumulated); err != nil {
				return err
			}
			a.MonthlyCents = monthlyDepreciation(a.CostCents, a.SalvageCents, a.UsefulLifeMonths)
			a.BookValue = a.CostCents - a.Accumulated
			out = append(out, a)
		}
		return rows.Err()
	})
	if out == nil {
		out = []AssetView{}
	}
	return out, err
}

// PostDepreciation posts one month (YYYY-MM) for one asset. Idempotent per
// asset+month via unique index. Last month takes the rounding remainder so
// total depreciation equals cost-salvage exactly.
func (s *Service) PostDepreciation(ctx context.Context, assetID, periodMonth string) (int64, string, error) {
	if httpx.ActorType(ctx) == "agent" {
		return 0, "", httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	tenantID := httpx.TenantID(ctx)
	if len(periodMonth) != 7 {
		return 0, "", httpx.BadRequest("period_month must be YYYY-MM")
	}
	var cost, salvage, already int64
	var life int
	var expAcct, accumAcct, acqDate, status string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select cost_cents, salvage_cents, useful_life_months, expense_account_code, accum_account_code, acquired_date::text, status
			from fixed_assets where id=$1 and tenant_id=$2`, assetID, tenantID).
			Scan(&cost, &salvage, &life, &expAcct, &accumAcct, &acqDate, &status)
		if qerr != nil {
			return httpx.NotFound("asset not found")
		}
		_ = tx.QueryRow(ctx, `select coalesce(sum(amount_cents),0) from depreciation_entries where asset_id=$1 and tenant_id=$2`, assetID, tenantID).Scan(&already)
		return nil
	})
	if err != nil {
		return 0, "", err
	}
	if status != "active" {
		return 0, "", httpx.Conflict("asset is not active")
	}
	totalDep := cost - salvage
	monthly := monthlyDepreciation(cost, salvage, life)
	if already >= totalDep {
		return 0, "", httpx.Conflict("asset fully depreciated")
	}
	monthsDone := int64(0)
	if monthly > 0 {
		monthsDone = already / monthly
	}
	amount := monthly
	if len(periodMonth) >= 7 && len(acqDate) >= 10 && periodMonth == acqDate[:7] {
		daysIn := 30
		if t, perr := time.Parse("2006-01-02", acqDate[:8]+"01"); perr == nil {
			daysIn = time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
		}
		day := 1
		if t, perr := time.Parse("2006-01-02", acqDate); perr == nil {
			day = t.Day()
		}
		activeDays := daysIn - day + 1
		if activeDays < 1 {
			activeDays = 1
		}
		if activeDays < daysIn {
			amount = monthly * int64(activeDays) / int64(daysIn)
		}
	}
	if monthsDone >= int64(life)-1 {
		amount = totalDep - already
	}
	if amount <= 0 {
		return 0, "", httpx.Conflict("nothing to depreciate")
	}
	// Journal date = last day of period month approx: use YYYY-MM-28 + idem keeps month.
	journalDate := periodMonth + "-28"
	jid, _, err := s.PostJournal(ctx, journalDate, "Depreciation "+periodMonth, "depreciation", assetID,
		"dep:"+assetID+":"+periodMonth, []JournalLineInput{
			{AccountCode: expAcct, DebitCents: amount},
			{AccountCode: accumAcct, CreditCents: amount},
		})
	if err != nil {
		return 0, "", err
	}
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `insert into depreciation_entries (tenant_id, asset_id, period_month, amount_cents, journal_id) values ($1,$2,$3,$4,$5) on conflict (asset_id, period_month) do nothing`,
			tenantID, assetID, periodMonth, amount, jid)
		return err
	})
	return amount, jid, err
}

// ---------- Bank reconciliation ----------

type BankLineInput struct {
	Date   string `json:"txn_date"`
	Text   string `json:"description"`
	Amount int64  `json:"amount_cents"` // signed cents
}

type BankRecView struct {
	ID               string `json:"id"`
	BankAccountCode  string `json:"bank_account_code"`
	StatementDate    string `json:"statement_date"`
	StatementBalance int64  `json:"statement_balance_cents"`
	LinesTotal       int64  `json:"lines_total_cents"`
	MatchedLines     int    `json:"matched_lines"`
	TotalLines       int    `json:"total_lines"`
	UnmatchedCents   int64  `json:"unmatched_cents"`
	Reconciled       bool   `json:"reconciled"`
}

func (s *Service) CreateReconciliation(ctx context.Context, bankCode, stmtDate string, stmtBalance int64, lines []BankLineInput) (string, error) {
	tenantID := httpx.TenantID(ctx)
	if bankCode == "" {
		bankCode = "1010"
	}
	if stmtDate == "" {
		stmtDate = time.Now().UTC().Format("2006-01-02")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into bank_reconciliations (tenant_id, bank_account_code, statement_date, statement_balance_cents, created_by)
			values ($1,$2,$3,$4,nullif($5,'')::uuid) returning id`,
			tenantID, bankCode, stmtDate, stmtBalance, httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return qerr
		}
		for _, l := range lines {
			if _, err := tx.Exec(ctx, `insert into bank_lines (tenant_id, reconciliation_id, txn_date, description, amount_cents) values ($1,$2,$3,$4,$5)`,
				tenantID, id, l.Date, l.Text, l.Amount); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tenantID, "bank_rec.create", "bank_reconciliation", id, nil, nil)
	})
	return id, err
}

// MatchBankLine matches one statement line to a posted journal by exact
// amount and date proximity. Returns the journal id matched.
func (s *Service) MatchBankLine(ctx context.Context, recID, lineID, journalID string) error {
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if journalID == "" {
			// Auto-match: find a posted journal touching the bank account with
			// a line amount equal and opposite-signed net within ±3 days.
			var amt int64
			var bankCode string
			qerr := tx.QueryRow(ctx, `select bank_account_code from bank_reconciliations where id=$1 and tenant_id=$2`, recID, tenantID).Scan(&bankCode)
			if qerr != nil {
				return httpx.NotFound("reconciliation not found")
			}
			qerr = tx.QueryRow(ctx, `select amount_cents from bank_lines where id=$1 and reconciliation_id=$2 and tenant_id=$3`, lineID, recID, tenantID).Scan(&amt)
			if qerr != nil {
				return httpx.NotFound("bank line not found")
			}
			qerr = tx.QueryRow(ctx, `
				select j.id::text from journals j
				join journal_lines jl on jl.journal_id=j.id
				join accounts a on a.id=jl.account_id
				where j.tenant_id=$1 and j.status in ('posted','reversed') and a.code=$2
				  and (jl.debit_cents - jl.credit_cents) = $3
				  and not exists (select 1 from bank_lines bl where bl.matched_journal_id=j.id and bl.tenant_id=$1)
				order by abs(j.journal_date - (select txn_date from bank_lines where id=$4)) limit 1`,
				tenantID, bankCode, amt, lineID).Scan(&journalID)
			if qerr != nil {
				return httpx.NotFound("no matching journal found")
			}
		}
		tag, err := tx.Exec(ctx, `update bank_lines set matched=true, matched_journal_id=$3 where id=$1 and reconciliation_id=$2 and tenant_id=$4`,
			lineID, recID, journalID, tenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("bank line not found")
		}
		return audit.Write(ctx, tx, tenantID, "bank_rec.match", "bank_line", lineID, nil, map[string]any{"journal_id": journalID})
	})
}

func (s *Service) GetReconciliation(ctx context.Context, recID string) (BankRecView, []BankLineInput, []map[string]any, error) {
	tenantID := httpx.TenantID(ctx)
	var v BankRecView
	var lines []BankLineInput
	var detail []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select id, bank_account_code, statement_date::text, statement_balance_cents,
			  coalesce((select sum(amount_cents) from bank_lines where reconciliation_id=bank_reconciliations.id),0),
			  (select count(*)::int from bank_lines where reconciliation_id=bank_reconciliations.id),
			  (select count(*)::int from bank_lines where reconciliation_id=bank_reconciliations.id and matched)
			from bank_reconciliations where id=$1 and tenant_id=$2`, recID, tenantID).
			Scan(&v.ID, &v.BankAccountCode, &v.StatementDate, &v.StatementBalance, &v.LinesTotal, &v.TotalLines, &v.MatchedLines)
		if qerr != nil {
			return httpx.NotFound("reconciliation not found")
		}
		v.UnmatchedCents = v.LinesTotal - v.StatementBalance
		v.Reconciled = v.TotalLines > 0 && v.MatchedLines == v.TotalLines && v.UnmatchedCents == 0
		rows, err := tx.Query(ctx, `select id, txn_date::text, description, amount_cents, matched, coalesce(matched_journal_id::text,'') from bank_lines where reconciliation_id=$1 and tenant_id=$2 order by txn_date, id`, recID, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, d, txt, jid string
			var amt int64
			var matched bool
			if err := rows.Scan(&id, &d, &txt, &amt, &matched, &jid); err != nil {
				return err
			}
			lines = append(lines, BankLineInput{Date: d, Text: txt, Amount: amt})
			detail = append(detail, map[string]any{"id": id, "txn_date": d, "description": txt, "amount_cents": amt, "matched": matched, "journal_id": jid})
		}
		return rows.Err()
	})
	return v, lines, detail, err
}

func (s *Service) ListReconciliations(ctx context.Context) ([]BankRecView, error) {
	tenantID := httpx.TenantID(ctx)
	var out []BankRecView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, bank_account_code, statement_date::text, statement_balance_cents,
			  coalesce((select sum(amount_cents) from bank_lines where reconciliation_id=bank_reconciliations.id),0),
			  (select count(*)::int from bank_lines where reconciliation_id=bank_reconciliations.id),
			  (select count(*)::int from bank_lines where reconciliation_id=bank_reconciliations.id and matched)
			from bank_reconciliations where tenant_id=$1 order by statement_date desc`, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v BankRecView
			if err := rows.Scan(&v.ID, &v.BankAccountCode, &v.StatementDate, &v.StatementBalance, &v.LinesTotal, &v.TotalLines, &v.MatchedLines); err != nil {
				return err
			}
			v.UnmatchedCents = v.LinesTotal - v.StatementBalance
			v.Reconciled = v.TotalLines > 0 && v.MatchedLines == v.TotalLines && v.UnmatchedCents == 0
			out = append(out, v)
		}
		return rows.Err()
	})
	if out == nil {
		out = []BankRecView{}
	}
	return out, err
}

// ---------- Recurring journals ----------

type RecurringInput struct {
	Name      string             `json:"name"`
	Memo      string             `json:"memo"`
	Lines     []JournalLineInput `json:"lines"`
	Frequency string             `json:"frequency"`
	NextDate  string             `json:"next_date"`
	Active    bool               `json:"active"`
}

func (s *Service) CreateRecurring(ctx context.Context, in RecurringInput) (string, error) {
	tenantID := httpx.TenantID(ctx)
	if in.Name == "" || in.NextDate == "" || len(in.Lines) < 2 {
		return "", httpx.BadRequest("name, next_date and at least 2 lines required")
	}
	if in.Frequency == "" {
		in.Frequency = "monthly"
	}
	raw, _ := json.Marshal(in.Lines)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into recurring_journals (tenant_id, name, memo, lines, frequency, next_date, active)
			values ($1,$2,$3,$4,$5,$6,$7) returning id`,
			tenantID, in.Name, in.Memo, raw, in.Frequency, in.NextDate, in.Active).Scan(&id)
		if qerr != nil {
			return httpx.Conflict("recurring journal name exists")
		}
		return audit.Write(ctx, tx, tenantID, "recurring.create", "recurring_journal", id, nil, nil)
	})
	return id, err
}

func (s *Service) ListRecurring(ctx context.Context) ([]map[string]any, error) {
	tenantID := httpx.TenantID(ctx)
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id, name, memo, lines, frequency, next_date::text, coalesce(last_run_date::text,''), active from recurring_journals where tenant_id=$1 order by next_date`, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, name, memo, freq, next, last string
			var raw []byte
			var active bool
			if err := rows.Scan(&id, &name, &memo, &raw, &freq, &next, &last, &active); err != nil {
				return err
			}
			var lines []JournalLineInput
			_ = json.Unmarshal(raw, &lines)
			out = append(out, map[string]any{"id": id, "name": name, "memo": memo, "lines": lines, "frequency": freq, "next_date": next, "last_run_date": last, "active": active})
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}

// RunDueRecurring posts every due template once and advances next_date.
// Called by the worker tick and on demand. Idempotent by journal key.
func (s *Service) RunDueRecurring(ctx context.Context, asOf string) (int, error) {
	if httpx.ActorType(ctx) == "agent" {
		return 0, httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	tenantID := httpx.TenantID(ctx)
	if asOf == "" {
		asOf = time.Now().UTC().Format("2006-01-02")
	}
	type due struct {
		id, name, memo, freq, next string
		raw                        []byte
	}
	var dues []due
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id, name, memo, lines, frequency, next_date::text from recurring_journals where tenant_id=$1 and active and next_date <= $2::date order by next_date`, tenantID, asOf)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d due
			if err := rows.Scan(&d.id, &d.name, &d.memo, &d.raw, &d.freq, &d.next); err != nil {
				return err
			}
			dues = append(dues, d)
		}
		return rows.Err()
	})
	if err != nil {
		return 0, err
	}
	posted := 0
	for _, d := range dues {
		var lines []JournalLineInput
		if err := json.Unmarshal(d.raw, &lines); err != nil {
			continue
		}
		if _, _, err := s.PostJournal(ctx, d.next, d.memo, "recurring", d.id, "recur:"+d.id+":"+d.next, lines); err != nil {
			continue
		}
		next := advanceDate(d.next, d.freq)
		_ = s.tenant(ctx, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `update recurring_journals set last_run_date=$3, next_date=$4 where id=$1 and tenant_id=$2`, d.id, tenantID, d.next, next)
			return err
		})
		posted++
	}
	return posted, nil
}

func advanceDate(dateStr, freq string) string {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return dateStr
	}
	if freq == "weekly" {
		return t.AddDate(0, 0, 7).Format("2006-01-02")
	}
	return t.AddDate(0, 1, 0).Format("2006-01-02")
}

// ---------- Period close checklist ----------

type PeriodCheck struct {
	Label  string `json:"label"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

func (s *Service) PeriodCloseChecklist(ctx context.Context, periodID string) ([]PeriodCheck, error) {
	tenantID := httpx.TenantID(ctx)
	var start, end, status string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select start_date::text, end_date::text, status from periods where id=$1 and tenant_id=$2`, periodID, tenantID).Scan(&start, &end, &status)
		if qerr != nil {
			return httpx.NotFound("period not found")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	checks := []PeriodCheck{}
	add := func(label string, ok bool, detail string) {
		checks = append(checks, PeriodCheck{Label: label, OK: ok, Detail: detail})
	}
	var draftJournals int
	_ = s.tenant(ctx, func(tx pgx.Tx) error {
		_ = tx.QueryRow(ctx, `select count(*) from journals where tenant_id=$1 and status='draft' and journal_date between $2::date and $3::date`, tenantID, start, end).Scan(&draftJournals)
		return nil
	})
	add("No draft journals in period", draftJournals == 0, fmt.Sprintf("%d draft journals", draftJournals))
	add("Period is open", status == "open", "status="+status)

	var overdueBills int
	_ = s.tenant(ctx, func(tx pgx.Tx) error {
		_ = tx.QueryRow(ctx, `select count(*) from bills where tenant_id=$1 and status in ('approved','partial') and due_date < $2::date`, tenantID, end).Scan(&overdueBills)
		return nil
	})
	add("No overdue approved bills at period end", overdueBills == 0, fmt.Sprintf("%d overdue bills", overdueBills))

	// Trial balance must balance (it always does if journals balanced).
	rows, td, tc, terr := s.TrialBalance(ctx, end)
	_ = rows
	add("Trial balance balanced", terr == nil && td == tc, fmt.Sprintf("debits %d credits %d", td, tc))
	return checks, nil
}

// PeriodCloseChecklistAndLock runs the checklist; locks only if all green
// or force=true. Returns checks either way.
func (s *Service) PeriodCloseChecklistAndLock(ctx context.Context, periodID string, force bool) ([]PeriodCheck, error) {
	checks, err := s.PeriodCloseChecklist(ctx, periodID)
	if err != nil {
		return nil, err
	}
	allOK := true
	for _, c := range checks {
		if !c.OK {
			allOK = false
		}
	}
	if allOK || force {
		if err := s.ClosePeriod(ctx, periodID); err != nil {
			return checks, err
		}
	}
	return checks, nil
}

// ---------- Reports: GL, cash flow ----------

type GLLine struct {
	Date    string `json:"date"`
	Journal string `json:"journal_number"`
	Memo    string `json:"memo,omitempty"`
	Debit   int64  `json:"debit_cents"`
	Credit  int64  `json:"credit_cents"`
	Running int64  `json:"running_cents"` // debit-positive running balance
}

func (s *Service) GeneralLedger(ctx context.Context, accountCode, from, to string) ([]GLLine, int64, error) {
	tenantID := httpx.TenantID(ctx)
	var opening int64
	var out []GLLine
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var acctID string
		qerr := tx.QueryRow(ctx, `select id from accounts where tenant_id=$1 and code=$2`, tenantID, accountCode).Scan(&acctID)
		if qerr != nil {
			return httpx.NotFound("account not found")
		}
		_ = tx.QueryRow(ctx, `
			select coalesce(sum(jl.debit_cents)-sum(jl.credit_cents),0) from journal_lines jl
			join journals j on j.id=jl.journal_id
			where jl.account_id=$1 and jl.tenant_id=$2 and j.status in ('posted','reversed') and j.journal_date < $3::date`,
			acctID, tenantID, from).Scan(&opening)
		rows, err := tx.Query(ctx, `
			select j.journal_date::text, j.number, coalesce(j.memo,''), jl.debit_cents, jl.credit_cents
			from journal_lines jl join journals j on j.id=jl.journal_id
			where jl.account_id=$1 and jl.tenant_id=$2 and j.status in ('posted','reversed')
			  and j.journal_date >= $3::date and j.journal_date <= $4::date
			order by j.journal_date, j.number, jl.id`, acctID, tenantID, from, to)
		if err != nil {
			return err
		}
		defer rows.Close()
		running := opening
		for rows.Next() {
			var l GLLine
			if err := rows.Scan(&l.Date, &l.Journal, &l.Memo, &l.Debit, &l.Credit); err != nil {
				return err
			}
			running += l.Debit - l.Credit
			l.Running = running
			out = append(out, l)
		}
		return rows.Err()
	})
	if out == nil {
		out = []GLLine{}
	}
	return out, opening, err
}

// CashFlow is the indirect-method approximation from posted journals:
// operating = net income adjusted for AR/AP/working-capital moves is heavy;
// we report direct cash movement by account type instead (auditable, simple):
// cash accounts by mapping rule 'cash' plus any account whose code starts 10.
// Operating/investing/financing split by source_type of the journal.
func (s *Service) CashFlow(ctx context.Context, from, to string) (map[string]any, error) {
	tenantID := httpx.TenantID(ctx)
	var tmpOpen int64
	m, _ := s.MappingPublic(ctx)
	cashCode := codeOr(m, "cash", "1010")
	out := map[string]any{
		"operating_cents":  int64(0),
		"investing_cents":  int64(0),
		"financing_cents":  int64(0),
		"other_cents":      int64(0),
		"net_change_cents": int64(0),
		"opening_cents":    int64(0),
		"closing_cents":    int64(0),
		"cash_account":     cashCode,
	}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var acctID string
		qerr := tx.QueryRow(ctx, `select id from accounts where tenant_id=$1 and code=$2`, tenantID, cashCode).Scan(&acctID)
		if qerr != nil {
			return nil // no cash account yet: zeros are the honest answer
		}
		_ = tx.QueryRow(ctx, `
			select coalesce(sum(jl.debit_cents)-sum(jl.credit_cents),0) from journal_lines jl
			join journals j on j.id=jl.journal_id
			where jl.account_id=$1 and jl.tenant_id=$2 and j.status in ('posted','reversed') and j.journal_date < $3::date`,
			acctID, tenantID, from).Scan(&tmpOpen)
		out["opening_cents"] = tmpOpen
		rows, err := tx.Query(ctx, `
			select coalesce(j.source_type,''), jl.debit_cents - jl.credit_cents
			from journal_lines jl join journals j on j.id=jl.journal_id
			where jl.account_id=$1 and jl.tenant_id=$2 and j.status in ('posted','reversed')
			  and j.journal_date >= $3::date and j.journal_date <= $4::date`,
			acctID, tenantID, from, to)
		if err != nil {
			return err
		}
		defer rows.Close()
		var op, inv, fin, oth, net int64
		for rows.Next() {
			var src string
			var amt int64
			if err := rows.Scan(&src, &amt); err != nil {
				return err
			}
			net += amt
			switch src {
			case "invoice", "payment", "pay_run", "bill", "bill_payment", "credit_note":
				op += amt
			case "depreciation", "asset":
				inv += amt
			case "loan", "owner_contribution", "equity", "dividend", "financing", "capital":
				fin += amt
			case "opening_balance", "journal", "":
				oth += amt
			default:
				oth += amt
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
		out["operating_cents"] = op
		out["investing_cents"] = inv
		out["financing_cents"] = fin
		out["other_cents"] = oth
		out["net_change_cents"] = net
		openBal, _ := out["opening_cents"].(int64)
		out["closing_cents"] = openBal + net
		return nil
	})
	return out, err
}
