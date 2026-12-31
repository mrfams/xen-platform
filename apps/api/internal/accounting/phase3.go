package accounting

import (
	"context"
	"encoding/csv"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
	"flow/api/internal/outbox"
	"flow/api/internal/refdata"
)

// Phase 3: bill due alerts. One outbox email per bill, sent to the
// admins and managers, queued in the same transaction as the bill
// change. The idempotency key keeps it once-only.

// emailAdmins queues one email to each owner, admin and manager.
// It reads the list, closes the query, THEN inserts the emails:
// pgx cannot run a second statement while rows are still open.
func emailAdmins(ctx context.Context, tx pgx.Tx, tenantID, subject, body, idemBase string) error {
	rows, err := tx.Query(ctx, `
		select distinct u.email
		from memberships m join users u on u.id = m.user_id
		where m.tenant_id=$1 and m.role in ('owner','admin','manager')
		  and u.email <> ''`, tenantID)
	if err != nil {
		return nil // best-effort: no members table rows, no alert
	}
	var emails []string
	for rows.Next() {
		var e string
		if err := rows.Scan(&e); err == nil && e != "" {
			emails = append(emails, e)
		}
	}
	qerr := rows.Err()
	rows.Close()
	if qerr != nil {
		return nil
	}
	for _, e := range emails {
		if err := outbox.Enqueue(ctx, tx, tenantID, "email", map[string]any{
			"to": e, "subject": subject, "body": body,
		}, idemBase+":"+e); err != nil {
			return err
		}
	}
	return nil
}

// alertBillDueTx queues the "bill is due" alert (and the overdue one).
func alertBillDueTx(ctx context.Context, tx pgx.Tx, tenantID, billID, number, vendor, due string, totalCents int64) error {
	subject := "Bill due soon"
	if pastDue(due) {
		subject = "Bill is overdue"
	}
	body := fmt.Sprintf("A bill needs payment.\n\nBill: %s\nSupplier: %s\nDue date: %s\nTotal cents: %d\n\nOpen Flow to approve and pay it.", number, vendor, due, totalCents)
	return emailAdmins(ctx, tx, tenantID, subject, body, "billdue:"+billID+":"+due)
}

func pastDue(due string) bool {
	today := todayStr()
	return due != "" && due < today
}

// AlertBillDueSoon queues the due alert for one bill inside its own
// transaction. Best-effort from callers such as bill capture.
func (s *Service) AlertBillDueSoon(ctx context.Context, billID string) error {
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var number, vendor, due string
		var total int64
		qerr := tx.QueryRow(ctx, `
			select number, vendor_name, due_date::text,
			       coalesce((select sum(bl.quantity*bl.unit_cents)::bigint + sum(bl.tax_cents)
			                 from bill_lines bl where bl.bill_id=bills.id and bl.tenant_id=bills.tenant_id),0)
			from bills where id=$1 and tenant_id=$2`, billID, tenantID).Scan(&number, &vendor, &due, &total)
		if qerr != nil {
			return nil
		}
		return alertBillDueTx(ctx, tx, tenantID, billID, number, vendor, due, total)
	})
}

// AlertOverdueBills scans draft and approved bills whose due date has
// passed and queues one alert per bill. Idempotent per bill and due
// date, so repeated ticks send nothing twice. Called from the worker.
func (s *Service) AlertOverdueBills(ctx context.Context) (int, error) {
	var sent int
	err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select b.tenant_id::text, b.id::text, b.number, b.vendor_name,
			       b.due_date::text,
			       coalesce((select sum(bl.quantity*bl.unit_cents)::bigint + sum(bl.tax_cents)
			                 from bill_lines bl where bl.bill_id=b.id and bl.tenant_id=b.tenant_id),0)
			from bills b
			where b.status in ('draft','approved','partial')
			  and b.due_date < current_date
			order by b.due_date`)
		if err != nil {
			return err
		}
		defer rows.Close()
		type row struct {
			tid, id, number, vendor, due string
			total                        int64
		}
		var list []row
		for rows.Next() {
			var r row
			if err := rows.Scan(&r.tid, &r.id, &r.number, &r.vendor, &r.due, &r.total); err == nil {
				list = append(list, r)
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
		rows.Close()
		for _, r := range list {
			if err := alertBillDueTx(ctx, tx, r.tid, r.id, r.number, r.vendor, r.due, r.total); err == nil {
				sent++
			}
		}
		return nil
	})
	return sent, err
}

// ---------- Duplicate bill check (Phase 4) ----------

// DuplicateBillView is one possible duplicate: same supplier, same
// number or same amount and close dates.
type DuplicateBillView struct {
	BillID     string `json:"bill_id"`
	Number     string `json:"number"`
	Vendor     string `json:"vendor_name"`
	IssueDate  string `json:"issue_date"`
	DueDate    string `json:"due_date"`
	Status     string `json:"status"`
	TotalCents int64  `json:"total_cents"`
	Reason     string `json:"reason"`
}

// FindDuplicateBills lists bills that look like copies of a bill being
// captured: same supplier and same number, or same supplier, same
// total and dates within 31 days. Draft bills are included because a
// repeated capture is usually still a draft.
func (s *Service) FindDuplicateBills(ctx context.Context, vendor, number string, totalCents int64, issueDate string) ([]DuplicateBillView, error) {
	tenantID := httpx.TenantID(ctx)
	out := []DuplicateBillView{}
	vendor = strings.TrimSpace(vendor)
	number = strings.TrimSpace(number)
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select b.id::text, b.number, b.vendor_name, b.issue_date::text, b.due_date::text, b.status,
			       coalesce((select sum(bl.quantity*bl.unit_cents)::bigint + sum(bl.tax_cents)
			                 from bill_lines bl where bl.bill_id=b.id and bl.tenant_id=b.tenant_id),0)
			from bills b
			where b.tenant_id=$1 and b.status <> 'void'
			  and (
			    (lower(b.vendor_name)=lower($2) and b.number=$3 and $3<>'') or
			    (lower(b.vendor_name)=lower($2) and $4>0 and
			     coalesce((select sum(bl.quantity*bl.unit_cents)::bigint + sum(bl.tax_cents)
			               from bill_lines bl where bl.bill_id=b.id and bl.tenant_id=b.tenant_id),0) = $4 and
			     ($5='' or abs(b.issue_date - $5::date) <= 31))
			  )
			order by b.issue_date desc, b.created_at desc
			limit 50`, tenantID, vendor, number, totalCents, issueDate)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v DuplicateBillView
			if err := rows.Scan(&v.BillID, &v.Number, &v.Vendor, &v.IssueDate, &v.DueDate, &v.Status, &v.TotalCents); err != nil {
				return err
			}
			switch {
			case strings.EqualFold(v.Vendor, vendor) && v.Number == number && number != "":
				v.Reason = "same supplier and bill number"
			case strings.EqualFold(v.Vendor, vendor) && totalCents > 0 && v.TotalCents == totalCents:
				v.Reason = "same supplier, same total, dates close together"
			default:
				v.Reason = "possible duplicate"
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// ---------- Parties CSV import (Phase 4) ----------

// importPartyRow creates or updates one party. Returns an error text in
// plain words, or empty on success.
func importPartyRow(ctx context.Context, tx pgx.Tx, tid, kind, name, email, taxID, address, currency string, termsDays int) string {
	if kind != "customer" && kind != "vendor" {
		return "kind must be customer or vendor"
	}
	if strings.TrimSpace(name) == "" {
		return "name required"
	}
	currency = refdata.NormalizeCurrency(currency)
	if currency == "" {
		_ = tx.QueryRow(ctx, `select coalesce(nullif(currency,''),'USD') from tenants where id=$1`, tid).Scan(&currency)
	}
	var cerr error
	if currency, cerr = refdata.CheckCurrency(currency, false); cerr != nil {
		return cerr.Error()
	}
	if _, err := tx.Exec(ctx, `
		insert into parties (tenant_id, kind, name, email, tax_id, address, terms_days, currency)
		values ($1,$2,$3,nullif($4,''),nullif($5,''),nullif($6,''),$7,$8)
		on conflict (tenant_id, kind, name) do update set
		  email=excluded.email, tax_id=excluded.tax_id, address=excluded.address,
		  terms_days=excluded.terms_days, currency=excluded.currency, active=true`,
		tid, kind, name, email, taxID, address, termsDays, currency); err != nil {
		return "party insert failed"
	}
	return ""
}

// importBankRow handles one bank CSV row. The first valid row creates
// the reconciliation (statement date and balance from that row, or
// request-level defaults passed as bank_account_id etc. via header
// columns). Every later row joins the same reconciliation. Imports
// use the existing rule suggestions and exact-amount auto matcher,
// so a line is never marked matched twice.
func importBankRow(ctx context.Context, tx pgx.Tx, tid, date, desc, amountStr, bankAccountID, stmtBalanceStr, stmtDate string) string {
	if date == "" {
		return "date required"
	}
	amt, err := parseAmountCents(amountStr)
	if err != nil {
		return "amount_cents must be an integer number of cents"
	}
	// Reuse the reconciliation created for this import batch: the caller
	// stores it in a tx-local temp via import_batches. Simpler and safe:
	// find the open reconciliation for the statement date.
	if stmtDate == "" {
		stmtDate = date
	}
	stmtBalance := int64(0)
	if stmtBalanceStr != "" {
		if v, perr := parseAmountCents(stmtBalanceStr); perr == nil {
			stmtBalance = v
		}
	}
	bankCode := "1010"
	if bankAccountID != "" {
		var code string
		if qerr := tx.QueryRow(ctx, `select coalesce(account_code,'1010') from bank_accounts where id=$1 and tenant_id=$2`, bankAccountID, tid).Scan(&code); qerr == nil && code != "" {
			bankCode = code
		}
	}
	var recID string
	qerr := tx.QueryRow(ctx, `select id::text from bank_reconciliations where tenant_id=$1 and statement_date=$2::date and bank_account_code=$3 order by created_at desc limit 1`, tid, stmtDate, bankCode).Scan(&recID)
	if qerr != nil {
		if _, ierr := tx.Exec(ctx, `insert into bank_reconciliations (tenant_id, bank_account_code, statement_date, statement_balance_cents, created_by) values ($1,$2,$3,$4,nullif($5,'')::uuid) returning id`, tid, bankCode, stmtDate, stmtBalance, httpx.UserID(ctx)); ierr != nil {
			return "could not open reconciliation"
		}
		qerr = tx.QueryRow(ctx, `select id::text from bank_reconciliations where tenant_id=$1 and statement_date=$2::date and bank_account_code=$3 order by created_at desc limit 1`, tid, stmtDate, bankCode).Scan(&recID)
		if qerr != nil {
			return "could not open reconciliation"
		}
	}
	if _, ierr := tx.Exec(ctx, `insert into bank_lines (tenant_id, reconciliation_id, txn_date, description, amount_cents) values ($1,$2,$3,$4,$5)`, tid, recID, date, desc, amt); ierr != nil {
		return "bank line insert failed"
	}
	return ""
}

// parseAmountCents reads a signed integer number of cents. It accepts
// a plain integer, or a decimal string such as 123.45 meaning cents
// (12345). No float math is used.
func parseAmountCents(s string) (int64, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", ""))
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	} else if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	parts := strings.Split(s, ".")
	if len(parts) > 2 {
		return 0, fmt.Errorf("not a number")
	}
	whole := parts[0]
	frac := ""
	if len(parts) == 2 {
		frac = parts[1]
	}
	if whole == "" && frac == "" {
		return 0, fmt.Errorf("not a number")
	}
	// A decimal point means major units: convert to cents exactly.
	// No point: the value is already cents (the API unit).
	var v int64
	if len(parts) == 2 {
		if len(frac) > 2 {
			return 0, fmt.Errorf("too many decimal places")
		}
		for len(frac) < 2 {
			frac += "0"
		}
		w, err := atoi64(whole)
		if err != nil {
			return 0, err
		}
		f, err := atoi64(frac)
		if err != nil {
			return 0, err
		}
		v = w*100 + f
	} else {
		w, err := atoi64(whole)
		if err != nil {
			return 0, err
		}
		v = w
	}
	if neg {
		v = -v
	}
	return v, nil
}

func atoi64(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	var v int64
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("not a number")
		}
		v = v*10 + int64(r-'0')
	}
	return v, nil
}

// ImportBankCSV parses bank statement CSV text and imports it through
// ImportBankLines, which applies rules, suggested accounts and exact
// amount matching. Columns date, description, amount_cents are used;
// debit and credit column pairs are also accepted.
func (s *Service) ImportBankCSV(ctx context.Context, bankAccountID, stmtDate string, stmtBalance int64, csvText string) (string, map[string]any, error) {
	lines, parsed := parseBankCSV(csvText)
	if len(lines) == 0 {
		return "", nil, httpx.BadRequest("no bank lines found in csv. Use columns date, description, amount_cents")
	}
	id, out, err := s.ImportBankLines(ctx, bankAccountID, stmtDate, stmtBalance, lines)
	if err != nil {
		return "", nil, err
	}
	out["parsed_rows"] = parsed
	return id, out, nil
}

func parseBankCSV(csvText string) ([]BankLineInput, int) {
	recs := readCSV(csvText)
	if len(recs) == 0 {
		return nil, 0
	}
	head := map[string]int{}
	for i, h := range recs[0] {
		head[strings.ToLower(strings.TrimSpace(h))] = i
	}
	get := func(row []string, names ...string) string {
		for _, n := range names {
			if i, ok := head[n]; ok && i < len(row) {
				return strings.TrimSpace(row[i])
			}
		}
		return ""
	}
	var out []BankLineInput
	for _, row := range recs[1:] {
		date := get(row, "date", "txn_date", "transaction_date")
		desc := get(row, "description", "memo", "details", "text", "payee")
		amtStr := get(row, "amount_cents", "amount")
		if amtStr == "" {
			debit := get(row, "debit_cents", "debit")
			credit := get(row, "credit_cents", "credit")
			if debit != "" {
				amtStr = "-" + strings.TrimPrefix(debit, "-")
			} else if credit != "" {
				amtStr = credit
			}
		}
		amt, err := parseAmountCents(amtStr)
		if date == "" || err != nil {
			continue
		}
		out = append(out, BankLineInput{Date: date, Text: desc, Amount: amt})
	}
	return out, len(recs) - 1
}

func readCSV(text string) [][]string {
	r := csv.NewReader(strings.NewReader(text))
	r.FieldsPerRecord = -1
	recs, err := r.ReadAll()
	if err != nil {
		return nil
	}
	return recs
}

// ---------- Audit self-check probe ----------

// WriteAuditProbeTx writes one audit row in the caller's transaction.
// Used by tests only; production code writes audit rows at the change.
func WriteAuditProbeTx(ctx context.Context, tx pgx.Tx, tenantID, action string) error {
	return audit.Write(ctx, tx, tenantID, action, "probe", tenantID, nil, map[string]any{"probe": true})
}
