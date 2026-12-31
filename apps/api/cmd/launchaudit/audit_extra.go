package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/app"
	"flow/api/internal/hr"
	"flow/api/internal/payroll"
	"flow/api/internal/rules"
)

// ---------------------------------------------------------------------------
// Shared helpers for the extra launch audits.
// ---------------------------------------------------------------------------

func trunc(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

func decodeAny(body string) map[string]any {
	var m map[string]any
	dec := json.NewDecoder(strings.NewReader(body))
	dec.UseNumber()
	_ = dec.Decode(&m)
	return m
}

func (e *env) api(token, method, path string, payload any) (int, map[string]any, string) {
	body := ""
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return 0, nil, err.Error()
		}
		body = string(raw)
	}
	code, resp := e.doHTTP(token, method, path, body)
	return code, decodeAny(resp), resp
}

func jnum(m map[string]any, key string) int64 {
	if m == nil {
		return 0
	}
	switch v := m[key].(type) {
	case json.Number:
		n, _ := v.Int64()
		return n
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	}
	return 0
}

func jstr(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	if s, ok := m[key].(string); ok {
		return s
	}
	return ""
}

func (e *env) dbInt(tid, uid, q string, args ...any) (int64, error) {
	var n int64
	err := e.queryRowAs(tid, uid, q, args, &n)
	return n, err
}

func (e *env) dbStr(tid, uid, q string, args ...any) (string, error) {
	var s string
	err := e.queryRowAs(tid, uid, q, args, &s)
	return s, err
}

func (e *env) addTermDB(tid, uid, empID, kind string, cents int64, fte, from, to string) error {
	if kind == "salary" {
		cents = cents * 12 // DB stores annual salary; helper takes monthly
	}
	if fte == "" {
		fte = "1"
	}
	return e.execAs(tid, uid, `insert into employment_terms
		(tenant_id, employee_id, kind, amount_cents, pay_frequency, fte, effective_from, effective_to)
		values ($1,$2,$3,$4,'monthly',$5::numeric,$6::date,nullif($7,'')::date)`,
		tid, empID, kind, cents, fte, from, to)
}

func (e *env) addSelfServeRules(tid, uid, country string, workerPct, employerPct float64) error {
	ctx := ctxAs(tid, uid, "owner")
	if workerPct > 0 {
		worker, err := e.rules.Create(ctx, rules.CreateInput{
			Code: "audit_" + strings.ToLower(country) + "_worker", Scope: "tenant", Country: country, Module: "payroll",
			Expression: fmt.Sprintf("gross_cents*%.4f", workerPct/100), Source: "launch audit self-serve",
			Params: json.RawMessage(fmt.Sprintf(`{"statutory":true,"name":"%s worker income tax","side":"worker","base":"gross","order":1,"slot":"federal","account_code":"2100","tax_group":"resident"}`, country)),
		})
		if err != nil {
			return fmt.Errorf("create worker rule: %w", err)
		}
		if err := e.rules.Approve(ctx, worker.ID); err != nil {
			return fmt.Errorf("approve worker rule: %w", err)
		}
	}
	if employerPct > 0 {
		employer, err := e.rules.Create(ctx, rules.CreateInput{
			Code: "audit_" + strings.ToLower(country) + "_employer", Scope: "tenant", Country: country, Module: "payroll",
			Expression: fmt.Sprintf("gross_cents*%.4f", employerPct/100), Source: "launch audit self-serve",
			Params: json.RawMessage(fmt.Sprintf(`{"statutory":true,"name":"%s employer contribution","side":"employer","base":"gross","order":2,"slot":"futa","account_code":"5020","tax_group":"resident"}`, country)),
		})
		if err != nil {
			return fmt.Errorf("create employer rule: %w", err)
		}
		if err := e.rules.Approve(ctx, employer.ID); err != nil {
			return fmt.Errorf("approve employer rule: %w", err)
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// C01 — Organization currency is used by payroll and accounting records.
// ---------------------------------------------------------------------------

func (e *env) auditCurrency() error {
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}
	cases := []struct{ country, currency string }{
		{"CA", "CAD"}, {"SN", "XOF"},
	}
	for _, tc := range cases {
		tid, uid, token, err := e.newOrgLogin("Audit Currency "+tc.country, tc.country, tc.currency)
		if err != nil {
			return fmt.Errorf("%s org: %w", tc.country, err)
		}
		org, err := e.app.GetOrganization(ctxAs(tid, uid, "owner"))
		if err != nil {
			return fmt.Errorf("%s get org: %w", tc.country, err)
		}
		if org.Currency != tc.currency {
			fail("%s organization currency=%q; want %q", tc.country, org.Currency, tc.currency)
		}
		tenCur, _ := e.dbStr(tid, uid, `select currency from tenants where id=$1`, tid)
		entCur, _ := e.dbStr(tid, uid, `select currency from legal_entities where tenant_id=$1 and code='MAIN'`, tid)
		if tenCur != tc.currency {
			fail("%s tenant row currency=%q; want %q", tc.country, tenCur, tc.currency)
		}
		if entCur != tc.currency {
			fail("%s legal entity currency=%q; want %q", tc.country, entCur, tc.currency)
		}

		// Party created without currency must inherit the org currency.
		code, party, raw := e.api(token, "POST", "/v1/parties", map[string]any{"kind": "customer", "name": "Currency Customer " + e.uniq()})
		if code != http.StatusCreated {
			fail("%s create party status=%d body=%s", tc.country, code, raw)
		} else if got := jstr(party, "currency"); got != tc.currency {
			fail("%s party default currency=%q; want org currency %q (body=%s)", tc.country, got, tc.currency, raw)
		}

		// Invoice created without currency must carry the org currency.
		invNo := "CUR-" + e.uniq()
		code, inv, raw := e.api(token, "POST", "/v1/invoices", map[string]any{
			"number": invNo, "customer_name": "Currency Customer", "issue_date": "2026-02-01", "due_date": "2026-03-01", "send": false,
			"lines": []map[string]any{{"description": "Service", "quantity": "1", "unit_cents": 100000, "tax_cents": 0}},
		})
		if code != http.StatusCreated {
			fail("%s create invoice status=%d body=%s", tc.country, code, raw)
		} else {
			invID := jstr(inv, "id")
			cur, _ := e.dbStr(tid, uid, `select currency from invoices where tenant_id=$1 and id=$2`, tid, invID)
			if cur != tc.currency {
				fail("%s invoice currency=%q; want org currency %q", tc.country, cur, tc.currency)
			}
			// List view must expose the same currency.
			code, _, listRaw := e.api(token, "GET", "/v1/invoices", nil)
			if code != http.StatusOK || !strings.Contains(listRaw, invNo) {
				fail("%s invoice list status=%d missing invoice %s", tc.country, code, invNo)
			}
		}

		// Purchase order currency default.
		poNo := "PO-" + e.uniq()
		code, po, raw := e.api(token, "POST", "/v1/purchase-orders", map[string]any{
			"number": poNo, "vendor_name": "Currency Vendor", "issue_date": "2026-02-01",
			"lines": []map[string]any{{"description": "Goods", "quantity": "1", "unit_cents": 50000}},
		})
		if code != http.StatusCreated {
			fail("%s create purchase order status=%d body=%s", tc.country, code, raw)
		} else {
			cur, _ := e.dbStr(tid, uid, `select currency from purchase_orders where tenant_id=$1 and id=$2`, tid, jstr(po, "id"))
			if cur != tc.currency {
				fail("%s purchase order currency=%q; want org currency %q", tc.country, cur, tc.currency)
			}
		}

		// Bank account currency default.
		code, bank, raw := e.api(token, "POST", "/v1/bank-accounts", map[string]any{
			"code": "BANK1", "name": "Main Bank", "account_code": "1010",
		})
		if code != http.StatusCreated {
			fail("%s create bank account status=%d body=%s", tc.country, code, raw)
		} else {
			cur, _ := e.dbStr(tid, uid, `select currency from bank_accounts where tenant_id=$1 and id=$2`, tid, jstr(bank, "id"))
			if cur != tc.currency {
				fail("%s bank account currency=%q; want org currency %q", tc.country, cur, tc.currency)
			}
		}

		fmt.Printf("  evidence: %s org currency=%s entity=%s\n", tc.country, org.Currency, entCur)
	}
	if len(failures) > 0 {
		return fmt.Errorf("%d currency checks failed", len(failures))
	}
	return nil
}

// ---------------------------------------------------------------------------
// C02 — Countries without a pack (self-serve): no invented tax, own rules
// drive pay, currency preserved.
// ---------------------------------------------------------------------------

func (e *env) auditGlobalCountries() error {
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}
	countries := []struct{ name, code, currency string }{
		{"Senegal", "SN", "XOF"},
		{"Canada", "CA", "CAD"},
		{"Brazil", "BR", "BRL"},
		{"India", "IN", "INR"},
		{"Germany", "DE", "EUR"},
		{"Japan", "JP", "JPY"},
	}
	for _, tc := range countries {
		tid, uid, err := e.newOrg("Audit Global "+tc.name, tc.code, tc.currency)
		if err != nil {
			return fmt.Errorf("%s org: %w", tc.name, err)
		}
		emp, err := e.createEmployee(tid, uid, 1000000)
		if err != nil {
			return fmt.Errorf("%s employee: %w", tc.name, err)
		}
		// Without any tax setup the run must fail; never invent tax.
		if _, err := e.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-01-31"); err == nil {
			fail("%s payroll calculated with no statutory rules; want an error", tc.name)
		} else if !strings.Contains(err.Error(), "no statutory tax rules installed") {
			fail("%s no-rule error=%q; want 'no statutory tax rules installed'", tc.name, err.Error())
		}
		if err := e.addSelfServeRules(tid, uid, tc.code, 5, 10); err != nil {
			return fmt.Errorf("%s self-serve rules: %w", tc.name, err)
		}
		run, err := e.calcRun(tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
		if err != nil {
			return fmt.Errorf("%s calculate with own rules: %w", tc.name, err)
		}
		line := lineFor(run, emp.ID)
		if line.GrossCents != 1000000 || line.FederalCents != 50000 || line.EmployerCents != 100000 || line.NetCents != 950000 {
			fail("%s self-serve gross/worker/employer/net=%d/%d/%d/%d; want 1000000/50000/100000/950000",
				tc.name, line.GrossCents, line.FederalCents, line.EmployerCents, line.NetCents)
		}
		if run.Currency != tc.currency {
			fail("%s pay run currency=%q; want %q", tc.name, run.Currency, tc.currency)
		}
		fmt.Printf("  evidence: %s (%s %s) no-pack error, own rules gross=%d worker=%d employer=%d net=%d currency=%q\n",
			tc.name, tc.code, tc.currency, line.GrossCents, line.FederalCents, line.EmployerCents, line.NetCents, run.Currency)
	}
	if len(failures) > 0 {
		return fmt.Errorf("%d global-country checks failed", len(failures))
	}
	return nil
}

// ---------------------------------------------------------------------------
// C03 — Non-resident gate in a country with no pack (Canada + own rules).
// ---------------------------------------------------------------------------

func (e *env) auditNoPackNonresident() error {
	tid, uid, err := e.newOrg("Audit CA Residency", "CA", "CAD")
	if err != nil {
		return err
	}
	local, err := e.createEmployee(tid, uid, 1000000)
	if err != nil {
		return err
	}
	foreign, err := e.createEmployee(tid, uid, 1000000)
	if err != nil {
		return err
	}
	noDoc, err := e.createEmployee(tid, uid, 1000000)
	if err != nil {
		return err
	}
	for _, u := range []struct{ id, nat string }{{local.ID, "CA"}, {foreign.ID, "NG"}, {noDoc.ID, "NG"}} {
		if err := e.execAs(tid, uid, `update employees set nationality=$2 where id=$1`, u.id, u.nat); err != nil {
			return err
		}
	}
	ctx := ctxAs(tid, uid, "owner")
	if _, err := e.pay.CreatePermit(ctx, payroll.PermitInput{
		EmployeeID: foreign.ID, DocType: "work_permit", DocNumber: "CA-WP-1",
		IssuingCountry: "CA", Status: "valid", IssuedOn: "2026-01-01", ExpiresOn: "2026-12-31",
	}); err != nil {
		return fmt.Errorf("permit: %w", err)
	}
	// Only resident rules installed first: the permitted foreign worker must
	// fall back to the resident rate with a warning.
	if err := e.addSelfServeRules(tid, uid, "CA", 10, 5); err != nil {
		return err
	}
	runJan, err := e.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		return err
	}
	fJan := lineFor(runJan, foreign.ID)
	if fJan.FederalCents != 100000 || fJan.NetCents != 900000 {
		return fmt.Errorf("CA permitted foreign without nonresident rule tax/net=%d/%d; want resident 100000/900000", fJan.FederalCents, fJan.NetCents)
	}
	if w := bdStr(fJan, "tax_group_warning"); !strings.Contains(w, "nonresident rate not installed") {
		return fmt.Errorf("CA permitted foreign warning=%q; want nonresident-rate-not-installed warning", w)
	}
	// Add the org's own non-resident rule.
	nr, err := e.rules.Create(ctx, rules.CreateInput{
		Code: "ca_nonresident_tax", Scope: "tenant", Country: "CA", Module: "payroll",
		Expression: "gross_cents*0.20", Source: "launch audit self-serve",
		Params: json.RawMessage(`{"statutory":true,"name":"Canada non-resident tax","side":"worker","base":"gross","order":1,"slot":"federal","account_code":"2100","tax_group":"nonresident"}`),
	})
	if err != nil {
		return fmt.Errorf("create nonresident rule: %w", err)
	}
	if err := e.rules.Approve(ctx, nr.ID); err != nil {
		return err
	}
	runFeb, err := e.calcRun(tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	if err != nil {
		return err
	}
	lLine, fLine, nLine := lineFor(runFeb, local.ID), lineFor(runFeb, foreign.ID), lineFor(runFeb, noDoc.ID)
	if fLine.FederalCents != 200000 || fLine.NetCents != 800000 || fLine.EmployerCents != 50000 {
		return fmt.Errorf("CA permitted foreign with nonresident rule tax/employer/net=%d/%d/%d; want 200000/50000/800000", fLine.FederalCents, fLine.EmployerCents, fLine.NetCents)
	}
	if lLine.FederalCents != 100000 || lLine.NetCents != 900000 {
		return fmt.Errorf("CA local tax/net=%d/%d; want resident 100000/900000", lLine.FederalCents, lLine.NetCents)
	}
	if nLine.FederalCents != 100000 || nLine.NetCents != 900000 {
		return fmt.Errorf("CA foreign without permit tax/net=%d/%d; want resident 100000/900000", nLine.FederalCents, nLine.NetCents)
	}
	fmt.Printf("  evidence: CA no-pack gate: permitted foreign fallback PAYE=%d (+warning), with own nonresident rule=%d net=%d; local=%d; no-permit=%d\n",
		fJan.FederalCents, fLine.FederalCents, fLine.NetCents, lLine.FederalCents, nLine.FederalCents)
	return nil
}

// ---------------------------------------------------------------------------
// C04 — Payroll run lifecycle: create, calculate, self-approve block,
// second manager approve, post, double-post block, DB state.
// ---------------------------------------------------------------------------

func (e *env) auditPayrollLifecycle() error {
	tid, owner, token, err := e.newOrgLogin("Audit Run Lifecycle", "GM", "GMD")
	if err != nil {
		return err
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return err
	}
	if _, err := e.createEmployee(tid, owner, 5000000); err != nil {
		return err
	}
	return e.runPayrollLifecycleBody(tid, owner, token)
}

func (e *env) runPayrollLifecycleBody(tid, owner, token string) error {
	code, created, raw := e.api(token, "POST", "/v1/pay-runs", map[string]any{
		"label": "lifecycle", "period_start": "2026-01-01", "period_end": "2026-01-31", "pay_date": "2026-02-01",
	})
	if code != http.StatusCreated {
		return fmt.Errorf("create run status=%d body=%s; want 201", code, raw)
	}
	runID := jstr(created, "id")
	if runID == "" {
		return fmt.Errorf("create run returned no id: %s", raw)
	}
	code, calc, raw := e.api(token, "POST", "/v1/pay-runs/"+runID+"/calculate", map[string]any{})
	if code != http.StatusOK {
		return fmt.Errorf("calculate status=%d body=%s; want 200", code, raw)
	}
	if lines, ok := calc["lines"].([]any); !ok || len(lines) != 1 {
		return fmt.Errorf("calculate lines=%v; want 1 line", calc["lines"])
	}
	status, _ := e.dbStr(tid, owner, `select status from pay_runs where tenant_id=$1 and id=$2`, tid, runID)
	if status != "calculated" {
		return fmt.Errorf("run status after calculate=%q; want calculated", status)
	}
	// Preparer cannot approve their own run.
	code, _, raw = e.api(token, "POST", "/v1/pay-runs/"+runID+"/approve", map[string]any{})
	if code < 400 || code >= 500 {
		return fmt.Errorf("self approval status=%d body=%s; want 4xx", code, raw)
	}
	// A different manager approves.
	_, _, adminToken, err := e.addMember(tid, "admin", "Lifecycle Approver")
	if err != nil {
		return err
	}
	code, _, raw = e.api(adminToken, "POST", "/v1/pay-runs/"+runID+"/approve", map[string]any{})
	if code != http.StatusOK {
		return fmt.Errorf("second manager approve status=%d body=%s; want 200", code, raw)
	}
	status, _ = e.dbStr(tid, owner, `select status from pay_runs where tenant_id=$1 and id=$2`, tid, runID)
	if status != "approved" {
		return fmt.Errorf("run status after approve=%q; want approved", status)
	}
	code, posted, raw := e.api(token, "POST", "/v1/pay-runs/"+runID+"/post", map[string]any{})
	if code != http.StatusOK {
		return fmt.Errorf("post status=%d body=%s; want 200", code, raw)
	}
	jid := jstr(posted, "journal_id")
	if jid == "" {
		return fmt.Errorf("post returned no journal_id: %s", raw)
	}
	var status2, jid2 string
	if err := e.queryRowAs(tid, owner, `select status, coalesce(journal_id::text,'') from pay_runs where tenant_id=$1 and id=$2`, []any{tid, runID}, &status2, &jid2); err != nil {
		return fmt.Errorf("read run after post: %w", err)
	}
	if status2 != "posted" || jid2 != jid {
		return fmt.Errorf("run after post status=%q journal=%q; want posted/%q", status2, jid2, jid)
	}
	code, _, raw = e.api(token, "POST", "/v1/pay-runs/"+runID+"/post", map[string]any{})
	if code < 400 {
		return fmt.Errorf("double post status=%d body=%s; want 4xx", code, raw)
	}
	fmt.Printf("  evidence: lifecycle self-approve blocked, second manager approved, posted journal=%s, double-post blocked (%d)\n", jid, code)
	return nil
}

// ---------------------------------------------------------------------------
// C05 — Accounting postings from a posted payroll run are balanced and match
// gross, net, worker liabilities, and employer cost.
// ---------------------------------------------------------------------------

func (e *env) auditPayrollPosting() error {
	type postCase struct {
		name, country, currency, pack string
		gross                         int64
		employer                      int64 // expected total employer cost
	}
	cases := []postCase{
		{"Gambia", "GM", "GMD", "gm/2026", 5000000, 750000},
		{"United States", "US", "USD", "us/2024", 5000000, 386700},
		{"United Kingdom", "GB", "GBP", "gb/2024", 5000000, 802738},
		{"Kenya", "KE", "KES", "ke/2026", 5000000, 380000},
		{"Nigeria", "NG", "NGN", "ng/2026", 5000000, 550000},
		{"Tanzania", "TZ", "TZS", "tz/2026", 5000000, 675000},
	}
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}
	for _, tc := range cases {
		tid, owner, token, err := e.newOrgLogin("Audit Posting "+tc.name, tc.country, tc.currency)
		if err != nil {
			return err
		}
		if err := e.installPack(tid, owner, tc.pack); err != nil {
			return err
		}
		if _, err := e.createEmployee(tid, owner, tc.gross); err != nil {
			return err
		}
		_, _, adminToken, err := e.addMember(tid, "admin", "Posting Approver")
		if err != nil {
			return err
		}
		run, err := e.calcRun(tid, owner, "2026-01-01", "2026-01-31", "2026-01-31")
		if err != nil {
			return fmt.Errorf("%s calculate: %w", tc.name, err)
		}
		line := payroll.LineView{}
		for _, l := range run.Lines {
			line = l
		}
		code, _, raw := e.api(adminToken, "POST", "/v1/pay-runs/"+run.ID+"/approve", map[string]any{})
		if code != http.StatusOK {
			fail("%s approve status=%d body=%s", tc.name, code, raw)
			continue
		}
		code, posted, raw := e.api(token, "POST", "/v1/pay-runs/"+run.ID+"/post", map[string]any{})
		if code != http.StatusOK {
			fail("%s post status=%d body=%s", tc.name, code, raw)
			continue
		}
		jid := jstr(posted, "journal_id")
		if jid == "" {
			fail("%s post returned no journal id: %s", tc.name, raw)
			continue
		}
		type jrow struct {
			code string
			dr   int64
			cr   int64
		}
		var rows []jrow
		// Query through the store helper.
		var totalDR, totalCR, wagesDR, employerDR, netCR, taxCR int64
		qerr := e.store.WithTenant(ctxAs(tid, owner, "owner"), tid, owner, func(tx pgx.Tx) error {
			rws, qerr := tx.Query(e.ctx, `select a.code, jl.debit_cents, jl.credit_cents
				from journal_lines jl join accounts a on a.id=jl.account_id
				where jl.tenant_id=$1 and jl.journal_id=$2`, tid, jid)
			if qerr != nil {
				return qerr
			}
			defer rws.Close()
			for rws.Next() {
				var r jrow
				if err := rws.Scan(&r.code, &r.dr, &r.cr); err != nil {
					return err
				}
				rows = append(rows, r)
				totalDR += r.dr
				totalCR += r.cr
				switch r.code {
				case "5010":
					wagesDR += r.dr - r.cr
				case "5020":
					employerDR += r.dr - r.cr
				case "2110":
					netCR += r.cr - r.dr
				case "2100":
					taxCR += r.cr - r.dr
				}
			}
			return rws.Err()
		})
		if qerr != nil {
			fail("%s read journal: %v", tc.name, qerr)
			continue
		}
		if totalDR != totalCR {
			fail("%s journal unbalanced debit=%d credit=%d", tc.name, totalDR, totalCR)
		}
		if wagesDR != line.GrossCents {
			fail("%s wages expense debit=%d; want gross %d", tc.name, wagesDR, line.GrossCents)
		}
		if employerDR != tc.employer || employerDR != line.EmployerCents {
			fail("%s employer expense debit=%d line employer=%d; want %d", tc.name, employerDR, line.EmployerCents, tc.employer)
		}
		if line.GrossCents+tc.employer != totalDR {
			fail("%s total debit=%d; want gross+employer=%d", tc.name, totalDR, line.GrossCents+tc.employer)
		}
		if netCR != line.NetCents {
			fail("%s wages payable credit=%d; want net %d", tc.name, netCR, line.NetCents)
		}
		if taxCR != totalDR-netCR {
			fail("%s payroll tax liability credit=%d; want residual %d", tc.name, taxCR, totalDR-netCR)
		}
		fmt.Printf("  evidence: %-14s journal dr=%d cr=%d wages=%d employer=%d netPayable=%d taxPayable=%d\n",
			tc.name, totalDR, totalCR, wagesDR, employerDR, netCR, taxCR)
	}
	if len(failures) > 0 {
		return fmt.Errorf("%d payroll posting checks failed", len(failures))
	}
	return nil
}

// ---------------------------------------------------------------------------
// C06 — Permission matrix: viewer and restricted manager denials.
// ---------------------------------------------------------------------------

func (e *env) auditPermissionMatrix() error {
	tid, owner, _, err := e.newOrgLogin("Audit Permission Matrix", "GM", "GMD")
	if err != nil {
		return err
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return err
	}
	emp, err := e.createEmployee(tid, owner, 5000000)
	if err != nil {
		return err
	}
	run, err := e.calcRun(tid, owner, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		return err
	}
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}
	expect := func(label, roleToken, method, path string, payload any, wantLow, wantHigh int) {
		code, _, raw := e.api(roleToken, method, path, payload)
		if code < wantLow || code > wantHigh {
			fail("%s %s %s status=%d body=%s; want %d-%d", label, method, path, code, trunc(raw, 160), wantLow, wantHigh)
		}
	}
	_, viewerID, viewerToken, err := e.addMember(tid, "viewer", "Matrix Viewer")
	if err != nil {
		return err
	}
	// Viewer reads are allowed.
	expect("viewer", viewerToken, "GET", "/v1/employees", nil, 200, 200)
	expect("viewer", viewerToken, "GET", "/v1/journals", nil, 200, 200)
	expect("viewer", viewerToken, "GET", "/v1/invoices", nil, 200, 200)
	// Viewer writes are refused at the HTTP boundary.
	expect("viewer", viewerToken, "POST", "/v1/employees", map[string]any{"first_name": "V", "last_name": "W", "start_date": "2026-01-01"}, 403, 403)
	expect("viewer", viewerToken, "POST", "/v1/employees/"+emp.ID+"/terminate", map[string]any{"end_date": "2026-12-31"}, 403, 403)
	expect("viewer", viewerToken, "POST", "/v1/journals", map[string]any{
		"date": "2026-02-20", "memo": "viewer", "lines": []map[string]any{
			{"account_code": "1010", "debit_cents": 1000, "credit_cents": 0},
			{"account_code": "4010", "debit_cents": 0, "credit_cents": 1000},
		},
	}, 403, 403)
	expect("viewer", viewerToken, "POST", "/v1/invoices", map[string]any{
		"number": "V-" + e.uniq(), "customer_name": "X", "issue_date": "2026-02-01", "due_date": "2026-03-01",
		"lines": []map[string]any{{"description": "X", "quantity": "1", "unit_cents": 1000, "tax_cents": 0}},
	}, 403, 403)
	expect("viewer", viewerToken, "POST", "/v1/payments", map[string]any{"invoice_id": "00000000-0000-0000-0000-000000000000", "amount_cents": 100, "date": "2026-02-01", "method": "bank"}, 403, 403)
	expect("viewer", viewerToken, "POST", "/v1/org/roles", map[string]any{"name": "Viewer Role", "base_role": "viewer", "permissions": []string{"org.read"}}, 403, 403)
	expect("viewer", viewerToken, "POST", "/v1/invitations", map[string]any{"email": "v-" + e.uniq() + "@example.test", "role": "viewer"}, 403, 403)
	expect("viewer", viewerToken, "POST", "/v1/pay-runs/"+run.ID+"/approve", map[string]any{}, 403, 403)
	expect("viewer", viewerToken, "POST", "/v1/pay-runs/"+run.ID+"/post", map[string]any{}, 403, 403)

	// Restricted manager without post/pay/roles/members management rights.
	ownerCtx := ctxAs(tid, owner, "owner")
	role, err := e.app.CreateRole(ownerCtx, app.RoleInput{Name: "Restricted Matrix Manager", BaseRole: "manager", Permissions: []string{
		"org.read", "members.read", "finance.read", "payroll.read", "people.read", "approvals.decide",
	}})
	if err != nil {
		return fmt.Errorf("create restricted role: %w", err)
	}
	_, mgrID, mgrToken, err := e.addMember(tid, role.Key, "Matrix Manager")
	if err != nil {
		return err
	}
	expect("restricted manager", mgrToken, "POST", "/v1/org/roles", map[string]any{"name": "No", "base_role": "viewer", "permissions": []string{"org.read"}}, 403, 403)
	expect("restricted manager", mgrToken, "POST", "/v1/invitations", map[string]any{"email": "m-" + e.uniq() + "@example.test", "role": "viewer"}, 403, 403)
	expect("restricted manager", mgrToken, "PATCH", "/v1/members/"+viewerID, map[string]any{"role": "viewer"}, 403, 403)
	expect("restricted manager", mgrToken, "POST", "/v1/bills/00000000-0000-0000-0000-000000000000/post", map[string]any{}, 403, 403)
	expect("restricted manager", mgrToken, "POST", "/v1/pay-runs/"+run.ID+"/post", map[string]any{}, 403, 403)
	expect("restricted manager", mgrToken, "POST", "/v1/payments", map[string]any{"invoice_id": "00000000-0000-0000-0000-000000000000", "amount_cents": 100, "date": "2026-02-01", "method": "bank"}, 403, 403)
	expect("restricted manager", mgrToken, "POST", "/v1/pay-runs/"+run.ID+"/approve", map[string]any{}, 403, 403)

	// Grant finance.post + payroll.pay to the role: protected routes must no
	// longer return 403 (handler may return 404 for the fake bill).
	grant := []string{
		"org.read", "members.read", "finance.read", "finance.post", "payroll.read", "payroll.pay", "people.read", "approvals.decide",
	}
	if err := e.app.UpdateRole(ownerCtx, role.Key, app.RoleUpdateInput{Permissions: &grant}); err != nil {
		return fmt.Errorf("grant post/pay: %w", err)
	}
	code, _, raw := e.api(mgrToken, "POST", "/v1/bills/00000000-0000-0000-0000-000000000000/post", map[string]any{})
	if code == http.StatusForbidden {
		fail("granted manager bill post still 403 body=%s; want non-403", raw)
	}
	code, _, raw = e.api(mgrToken, "POST", "/v1/pay-runs/"+run.ID+"/post", map[string]any{})
	if code == http.StatusForbidden {
		fail("granted manager pay-run post still 403 body=%s; want non-403", raw)
	}
	_ = mgrID
	fmt.Println("  evidence: viewer 403 on employee/journal/invoice/payment/role/invite/approve/post; restricted manager 403 on roles/invite/member/bill-post/pay-post/payment/approve; grant removes 403")
	if len(failures) > 0 {
		return fmt.Errorf("%d permission matrix checks failed", len(failures))
	}
	return nil
}

// ---------------------------------------------------------------------------
// C07 — Tenant isolation across organizations.
// ---------------------------------------------------------------------------

func (e *env) auditTenantIsolation() error {
	tidA, ownerA, tokenA, err := e.newOrgLogin("Audit Isolation A", "GM", "GMD")
	if err != nil {
		return err
	}
	tidB, _, tokenB, err := e.newOrgLogin("Audit Isolation B", "GM", "GMD")
	if err != nil {
		return err
	}
	if err := e.installPack(tidA, ownerA, "gm/2026"); err != nil {
		return err
	}
	emp, err := e.createEmployee(tidA, ownerA, 5000000)
	if err != nil {
		return err
	}
	run, err := e.calcRun(tidA, ownerA, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		return err
	}
	invNo := "ISO-" + e.uniq()
	code, inv, raw := e.api(tokenA, "POST", "/v1/invoices", map[string]any{
		"number": invNo, "customer_name": "Isolation Customer", "issue_date": "2026-02-01", "due_date": "2026-03-01", "send": false,
		"lines": []map[string]any{{"description": "Service", "quantity": "1", "unit_cents": 100000, "tax_cents": 0}},
	})
	if code != http.StatusCreated {
		return fmt.Errorf("org A invoice status=%d body=%s", code, raw)
	}
	invID := jstr(inv, "id")
	checks := []struct{ label, method, path string }{
		{"employee read", "GET", "/v1/employees/" + emp.ID},
		{"pay run read", "GET", "/v1/pay-runs/" + run.ID},
	}
	for _, c := range checks {
		code, _, raw := e.api(tokenB, c.method, c.path, nil)
		if code != http.StatusNotFound && code != http.StatusForbidden {
			return fmt.Errorf("cross-org %s status=%d body=%s; want 403/404", c.label, code, trunc(raw, 160))
		}
	}
	code, _, list := e.api(tokenB, "GET", "/v1/invoices", nil)
	if code != http.StatusOK || strings.Contains(list, invNo) {
		return fmt.Errorf("org B invoice list status=%d leaks org A invoice=%t; want 200 without A invoice", code, strings.Contains(list, invNo))
	}
	code, _, raw = e.api(tokenB, "POST", "/v1/payments", map[string]any{"invoice_id": invID, "amount_cents": 100000, "date": "2026-02-10", "method": "bank"})
	if code < 400 {
		return fmt.Errorf("org B paid org A invoice status=%d body=%s; want 4xx", code, raw)
	}
	n, err := e.dbInt(tidB, ownerA, `select count(*) from employees where tenant_id=$1 and id=$2`, tidB, emp.ID)
	if err != nil {
		return err
	}
	if n != 0 {
		return fmt.Errorf("org B sees org A employee row through tenant context")
	}
	fmt.Println("  evidence: org B cross-read employee/pay-run blocked (403/404), invoice list clean, cross-org payment refused")
	return nil
}

// ---------------------------------------------------------------------------
// C08 — HR validation and payroll eligibility/ proration / FTE.
// ---------------------------------------------------------------------------

func (e *env) auditHRValidationLifecycle() error {
	tid, owner, token, err := e.newOrgLogin("Audit HR Lifecycle", "GM", "GMD")
	if err != nil {
		return err
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return err
	}
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}
	mark := func(key string, start int) { e.markSub(key, failures[start:]) }
	// Input validation.
	start := len(failures)
	code, _, raw := e.api(token, "POST", "/v1/employees", map[string]any{"first_name": "", "last_name": "", "start_date": "2026-01-01"})
	if code < 400 || code >= 500 {
		fail("employee with empty names status=%d body=%s; want 4xx", code, raw)
	}
	code, _, raw = e.api(token, "POST", "/v1/employees", map[string]any{"first_name": "Bad", "last_name": "Date", "start_date": "not-a-date"})
	if code < 400 || code >= 500 {
		fail("employee with invalid start_date status=%d body=%s; want 4xx", code, raw)
	}
	mark("hr/invalid-date", start)
	// Duplicate email must be rejected or flagged.
	start = len(failures)
	email := "dupe-" + e.uniq() + "@example.test"
	code, first, raw := e.api(token, "POST", "/v1/employees", map[string]any{"first_name": "Dup", "last_name": "One", "email": email, "start_date": "2026-01-01"})
	if code != http.StatusCreated {
		fail("first duplicate-email employee status=%d body=%s; want 201", code, raw)
	}
	code, second, raw := e.api(token, "POST", "/v1/employees", map[string]any{"first_name": "Dup", "last_name": "Two", "email": email, "start_date": "2026-01-01"})
	flagged := second != nil && (second["possible_duplicate"] == true)
	if code < 400 && !flagged {
		fail("duplicate employee email accepted with no flag status=%d body=%s; want rejection or possible_duplicate=true", code, raw)
	}
	code, _, raw = e.api(token, "POST", "/v1/employees", map[string]any{"first_name": "Dup", "last_name": "Three", "email": email, "start_date": "2026-01-01", "strict_unique": true})
	if code < 400 || code >= 500 {
		fail("strict_unique duplicate email status=%d body=%s; want 4xx", code, raw)
	}
	mark("hr/duplicate-email", start)
	// Negative salary term refused.
	start = len(failures)
	empID := jstr(first, "id")
	if empID != "" {
		code, _, raw = e.api(token, "POST", "/v1/employees/terms", map[string]any{
			"employee_id": empID, "kind": "salary", "amount_cents": -100, "pay_frequency": "monthly", "effective_from": "2026-04-01",
		})
		if code < 400 || code >= 500 {
			fail("negative salary status=%d body=%s; want 4xx", code, raw)
		}
	}
	mark("hr/negative-salary", start)

	// Eligibility and proration in one January run.
	start = len(failures)
	base, err := e.createEmployee(tid, owner, 5000000)
	if err != nil {
		return err
	}
	part, err := e.hr.CreateEmployee(ctxAs(tid, owner, "owner"), hr.CreateEmployeeInput{FirstName: "Part", LastName: "Time", StartDate: "2026-01-01"})
	if err != nil {
		return err
	}
	if err := e.addTermDB(tid, owner, part.ID, "salary", 5000000, "0.5", "2026-01-01", ""); err != nil {
		return err
	}
	midStart, err := e.hr.CreateEmployee(ctxAs(tid, owner, "owner"), hr.CreateEmployeeInput{FirstName: "Mid", LastName: "Start", StartDate: "2026-01-15"})
	if err != nil {
		return err
	}
	if err := e.addTermDB(tid, owner, midStart.ID, "salary", 5000000, "1", "2026-01-15", ""); err != nil {
		return err
	}
	midExit, err := e.hr.CreateEmployee(ctxAs(tid, owner, "owner"), hr.CreateEmployeeInput{FirstName: "Mid", LastName: "Exit", StartDate: "2025-01-01"})
	if err != nil {
		return err
	}
	if err := e.addTermDB(tid, owner, midExit.ID, "salary", 5000000, "1", "2025-01-01", ""); err != nil {
		return err
	}
	if err := e.execAs(tid, owner, `update employees set end_date='2026-01-10', status='terminated' where id=$1`, midExit.ID); err != nil {
		return err
	}
	future, err := e.hr.CreateEmployee(ctxAs(tid, owner, "owner"), hr.CreateEmployeeInput{FirstName: "Future", LastName: "Hire", StartDate: "2026-03-01"})
	if err != nil {
		return err
	}
	if err := e.addTermDB(tid, owner, future.ID, "salary", 5000000, "1", "2026-03-01", ""); err != nil {
		return err
	}
	before, err := e.hr.CreateEmployee(ctxAs(tid, owner, "owner"), hr.CreateEmployeeInput{FirstName: "Old", LastName: "Worker", StartDate: "2025-01-01"})
	if err != nil {
		return err
	}
	if err := e.addTermDB(tid, owner, before.ID, "salary", 5000000, "1", "2025-01-01", "2025-12-31"); err != nil {
		return err
	}
	if err := e.execAs(tid, owner, `update employees set end_date='2025-12-31', status='terminated' where id=$1`, before.ID); err != nil {
		return err
	}
	run, err := e.calcRun(tid, owner, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		return err
	}
	byID := map[string]payroll.LineView{}
	for _, l := range run.Lines {
		byID[l.EmployeeID] = l
	}
	b := byID[base.ID]
	if b.GrossCents != 5000000 {
		fail("base gross=%d; want 5000000", b.GrossCents)
	}
	if p := byID[part.ID]; p.GrossCents != 2500000 {
		fail("0.5 FTE gross=%d; want 2500000", p.GrossCents)
	}
	ms := byID[midStart.ID]
	if ms.GrossCents <= 0 || ms.GrossCents >= 5000000 {
		fail("mid-month starter gross=%d; want between 0 and 5000000", ms.GrossCents)
	}
	me := byID[midExit.ID]
	if me.GrossCents <= 0 || me.GrossCents >= 5000000 {
		fail("mid-month leaver gross=%d; want between 0 and 5000000", me.GrossCents)
	}
	if _, ok := byID[future.ID]; ok {
		fail("future hire (2026-03-01) received January pay")
	}
	if _, ok := byID[before.ID]; ok {
		fail("worker terminated 2025-12-31 received January pay")
	}
	mark("hr/lifecycle-pay", start)
	fmt.Printf("  evidence: validation 4xx; duplicate email flagged/rejected; base=%d fte0.5=%d midStart=%d midExit=%d; future and prior leaver excluded\n",
		b.GrossCents, byID[part.ID].GrossCents, ms.GrossCents, me.GrossCents)
	if len(failures) > 0 {
		return fmt.Errorf("%d HR lifecycle checks failed", len(failures))
	}
	return nil
}

// ---------------------------------------------------------------------------
// C09 — Leave request and time entry basic flow.
// ---------------------------------------------------------------------------

func (e *env) auditLeaveTime() error {
	tid, owner, token, err := e.newOrgLogin("Audit Leave Time", "GM", "GMD")
	if err != nil {
		return err
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return err
	}
	emp, err := e.createEmployee(tid, owner, 5000000)
	if err != nil {
		return err
	}
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}
	code, _, raw := e.api(token, "POST", "/v1/leave-requests", map[string]any{
		"employee_id": emp.ID, "kind": "annual", "start_date": "2026-02-10", "end_date": "2026-02-01",
	})
	if code < 400 || code >= 500 {
		fail("leave end-before-start status=%d body=%s; want 4xx", code, trunc(raw, 160))
	}
	code, leave, raw := e.api(token, "POST", "/v1/leave-requests", map[string]any{
		"employee_id": emp.ID, "kind": "annual", "start_date": "2026-02-02", "end_date": "2026-02-04",
	})
	if code != http.StatusCreated && code != http.StatusOK {
		fail("create leave request status=%d body=%s; want 201", code, trunc(raw, 160))
	} else if id := jstr(leave, "id"); id != "" {
		code, _, raw = e.api(token, "POST", "/v1/leave-requests/"+id+"/decide", map[string]any{"approve": true})
		if code != http.StatusOK {
			fail("approve leave status=%d body=%s; want 200", code, trunc(raw, 160))
		}
	}
	code, _, raw = e.api(token, "POST", "/v1/time-entries", map[string]any{
		"employee_id": emp.ID, "work_date": "2026-02-03", "kind": "work", "hours": "8", "note": "audit",
	})
	if code != http.StatusCreated && code != http.StatusOK {
		fail("create time entry status=%d body=%s; want 201", code, trunc(raw, 160))
	}
	fmt.Println("  evidence: invalid leave range rejected, leave created and approved, time entry created")
	if len(failures) > 0 {
		return fmt.Errorf("%d leave/time checks failed", len(failures))
	}
	return nil
}

// ---------------------------------------------------------------------------
// C10 — US tax profile exemptions.
// ---------------------------------------------------------------------------

func (e *env) auditTaxProfileExemptions() error {
	tid, owner, err := e.newOrg("Audit Tax Profile", "US", "USD")
	if err != nil {
		return err
	}
	if err := e.installPack(tid, owner, "us/2024"); err != nil {
		return err
	}
	mk := func(flags map[string]any) (string, error) {
		emp, err := e.createEmployee(tid, owner, 5000000)
		if err != nil {
			return "", err
		}
		ctx := ctxAs(tid, owner, "owner")
		if _, err := e.hr.SetTaxProfile(ctx, emp.ID, hr.TaxProfileInput{
			FedExempt: flags["fed_exempt"] == true, FicaExempt: flags["fica_exempt"] == true,
			StateExempt: flags["state_exempt"] == true, FutaExempt: flags["futa_exempt"] == true,
		}); err != nil {
			return "", err
		}
		return emp.ID, nil
	}
	baseID, err := mk(map[string]any{})
	if err != nil {
		return err
	}
	fedID, err := mk(map[string]any{"fed_exempt": true})
	if err != nil {
		return err
	}
	ficaID, err := mk(map[string]any{"fica_exempt": true})
	if err != nil {
		return err
	}
	futaID, err := mk(map[string]any{"futa_exempt": true})
	if err != nil {
		return err
	}
	allID, err := mk(map[string]any{"fed_exempt": true, "fica_exempt": true, "state_exempt": true, "futa_exempt": true})
	if err != nil {
		return err
	}
	run, err := e.calcRun(tid, owner, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		return err
	}
	byID := map[string]payroll.LineView{}
	for _, l := range run.Lines {
		byID[l.EmployeeID] = l
	}
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}
	b, fed, fica, futa, all := byID[baseID], byID[fedID], byID[ficaID], byID[futaID], byID[allID]
	if b.FederalCents != 1494123 || b.FICACents != 382500 || b.EmployerCents != 386700 {
		fail("US baseline fed/fica/employer=%d/%d/%d; want 1494123/382500/386700", b.FederalCents, b.FICACents, b.EmployerCents)
	}
	if fed.FederalCents != 0 || fed.FICACents != 382500 || fed.EmployerCents != 386700 {
		fail("fed_exempt fed/fica/employer=%d/%d/%d; want 0/382500/386700", fed.FederalCents, fed.FICACents, fed.EmployerCents)
	}
	if fica.FICACents != 0 || fica.EmployerCents != 4200 || fica.FederalCents != 1494123 {
		fail("fica_exempt fica/employer/fed=%d/%d/%d; want 0/4200/1494123", fica.FICACents, fica.EmployerCents, fica.FederalCents)
	}
	if futa.EmployerCents != 382500 || futa.FICACents != 382500 {
		fail("futa_exempt employer/fica=%d/%d; want 382500/382500 (FICA mirror only)", futa.EmployerCents, futa.FICACents)
	}
	if all.FederalCents != 0 || all.FICACents != 0 || all.EmployerCents != 0 {
		fail("all-exempt fed/fica/employer=%d/%d/%d; want 0/0/0", all.FederalCents, all.FICACents, all.EmployerCents)
	}
	fmt.Printf("  evidence: US baseline fed=%d fica=%d employer=%d; fed_exempt=%d/%d/%d; fica_exempt=%d/%d/%d; futa_exempt employer=%d; all_exempt=%d/%d/%d\n",
		b.FederalCents, b.FICACents, b.EmployerCents,
		fed.FederalCents, fed.FICACents, fed.EmployerCents,
		fica.FederalCents, fica.FICACents, fica.EmployerCents,
		futa.EmployerCents, all.FederalCents, all.FICACents, all.EmployerCents)
	if len(failures) > 0 {
		return fmt.Errorf("%d tax profile checks failed", len(failures))
	}
	return nil
}

// ---------------------------------------------------------------------------
// C12 — Headcount thresholds and wage caps.
// ---------------------------------------------------------------------------

func (e *env) auditThresholdsAndCaps() error {
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}
	// TZ SDL (10+ staff) and NG ITF (25+ staff).
	type headCase struct {
		name, country, currency, pack string
		staff                         int
		wantEmployer                  int64
	}
	hcases := []headCase{
		{"TZ 9 staff", "TZ", "TZS", "tz/2026", 9, 675000},
		{"TZ 10 staff", "TZ", "TZS", "tz/2026", 10, 850000},
		{"NG 24 staff", "NG", "NGN", "ng/2026", 24, 550000},
		{"NG 25 staff", "NG", "NGN", "ng/2026", 25, 600000},
	}
	for _, hc := range hcases {
		tid, owner, err := e.newOrg("Audit "+hc.name, hc.country, hc.currency)
		if err != nil {
			return err
		}
		if err := e.installPack(tid, owner, hc.pack); err != nil {
			return err
		}
		for i := 0; i < hc.staff; i++ {
			if _, err := e.createEmployee(tid, owner, 5000000); err != nil {
				return err
			}
		}
		run, err := e.calcRun(tid, owner, "2026-01-01", "2026-01-31", "2026-01-31")
		if err != nil {
			return err
		}
		if len(run.Lines) != hc.staff {
			fail("%s lines=%d; want %d", hc.name, len(run.Lines), hc.staff)
			continue
		}
		bad := 0
		for _, l := range run.Lines {
			if l.EmployerCents != hc.wantEmployer {
				bad++
			}
		}
		if bad > 0 {
			fail("%s employer=%d (%d lines differ); want %d", hc.name, run.Lines[0].EmployerCents, bad, hc.wantEmployer)
		} else {
			fmt.Printf("  evidence: %-11s per-line employer=%d\n", hc.name, run.Lines[0].EmployerCents)
		}
	}
	// US Social Security wage base cap across months: annual cap 16,860,000
	// in the pack; monthly gross 5,000,000. Jan-Mar full 382,500 FICA; April
	// = min(20,000,000,16,860,000)-15,000,000 = 1,860,000 * 6.2% + 72,500
	// medicare = 187,820.
	tid, owner, err := e.newOrg("Audit US Wage Base", "US", "USD")
	if err != nil {
		return err
	}
	if err := e.installPack(tid, owner, "us/2024"); err != nil {
		return err
	}
	emp, err := e.createEmployee(tid, owner, 5000000)
	if err != nil {
		return err
	}
	months := []struct {
		label, ps, pe, pd string
		want              int64
	}{
		{"Jan", "2026-01-01", "2026-01-31", "2026-01-31", 382500},
		{"Feb", "2026-02-01", "2026-02-28", "2026-02-28", 382500},
		{"Mar", "2026-03-01", "2026-03-31", "2026-03-31", 382500},
		{"Apr", "2026-04-01", "2026-04-30", "2026-04-30", 187820},
	}
	for _, m := range months {
		run, err := e.calcRun(tid, owner, m.ps, m.pe, m.pd)
		if err != nil {
			return fmt.Errorf("US cap %s: %w", m.label, err)
		}
		line := lineFor(run, emp.ID)
		if line.FICACents != m.want {
			fail("US FICA %s=%d; want %d", m.label, line.FICACents, m.want)
		} else {
			fmt.Printf("  evidence: US FICA %s=%d\n", m.label, line.FICACents)
		}
	}
	if len(failures) > 0 {
		return fmt.Errorf("%d threshold/cap checks failed", len(failures))
	}
	return nil
}

// ---------------------------------------------------------------------------
// C11 — Accounting core flows through HTTP.
// ---------------------------------------------------------------------------

func (e *env) auditAccountingCore() error {
	tid, owner, token, err := e.newOrgLogin("Audit Accounting Core", "GM", "GMD")
	if err != nil {
		return err
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return err
	}
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}
	expectStatus := func(label string, code int, raw string, ok func(int) bool) {
		if !ok(code) {
			fail("%s status=%d body=%s", label, code, trunc(raw, 200))
		}
	}
	mark := func(key string, start int) { e.markSub(key, failures[start:]) }

	// Invoice with tax, full payment, overpayment block.
	start := len(failures)
	invNo := "ACC-" + e.uniq()
	code, inv, raw := e.api(token, "POST", "/v1/invoices", map[string]any{
		"number": invNo, "customer_name": "Core Customer", "issue_date": "2026-02-01", "due_date": "2026-03-01", "send": true,
		"lines": []map[string]any{{"description": "Service", "quantity": "1", "unit_cents": 100000, "tax_cents": 8000}},
	})
	expectStatus("create invoice", code, raw, func(c int) bool { return c == http.StatusCreated })
	invID := jstr(inv, "id")
	if invID == "" {
		return fmt.Errorf("invoice id missing: %s", raw)
	}
	code, _, raw = e.api(token, "POST", "/v1/payments", map[string]any{"invoice_id": invID, "amount_cents": 108000, "date": "2026-02-10", "method": "bank"})
	expectStatus("pay invoice", code, raw, func(c int) bool { return c == http.StatusCreated })
	code, _, raw = e.api(token, "POST", "/v1/payments", map[string]any{"invoice_id": invID, "amount_cents": 1, "date": "2026-02-11", "method": "bank"})
	expectStatus("overpay invoice", code, raw, func(c int) bool { return c >= 400 && c < 500 })
	// Find invoice row in the list.
	var remaining int64 = -1
	if invList, ok := decodeArray(e, token, "/v1/invoices"); ok {
		for _, r := range invList {
			if jstr(r, "number") == invNo {
				remaining = jnum(r, "remaining_cents")
			}
		}
	}
	if remaining != 0 {
		fail("paid invoice remaining=%d; want 0", remaining)
	}
	mark("accounting-core/invoice-payment", start)
	start = len(failures)
	code, _, raw = e.api(token, "POST", "/v1/invoices", map[string]any{
		"number": invNo, "customer_name": "Core Customer", "issue_date": "2026-02-01", "due_date": "2026-03-01",
		"lines": []map[string]any{{"description": "Dup", "quantity": "1", "unit_cents": 1000, "tax_cents": 0}},
	})
	expectStatus("duplicate invoice number", code, raw, func(c int) bool { return c >= 400 && c < 500 })
	mark("accounting-core/duplicate-invoice", start)
	start = len(failures)
	code, _, raw = e.api(token, "POST", "/v1/invoices", map[string]any{
		"number": "NEG-" + e.uniq(), "customer_name": "Core Customer", "issue_date": "2026-02-01", "due_date": "2026-03-01",
		"lines": []map[string]any{{"description": "Negative", "quantity": "1", "unit_cents": -5000, "tax_cents": 0}},
	})
	expectStatus("negative invoice line", code, raw, func(c int) bool { return c >= 400 && c < 500 })
	mark("accounting-core/negative-invoice", start)

	// Credit note reduces remaining.
	start = len(failures)
	code, inv2, raw := e.api(token, "POST", "/v1/invoices", map[string]any{
		"number": "CNI-" + e.uniq(), "customer_name": "Core Customer", "issue_date": "2026-02-01", "due_date": "2026-03-01", "send": true,
		"lines": []map[string]any{{"description": "Service", "quantity": "1", "unit_cents": 50000, "tax_cents": 0}},
	})
	expectStatus("create invoice 2", code, raw, func(c int) bool { return c == http.StatusCreated })
	inv2ID := jstr(inv2, "id")
	code, _, raw = e.api(token, "POST", "/v1/credit-notes", map[string]any{
		"number": "CN-" + e.uniq(), "invoice_id": inv2ID, "issue": true,
		"lines": []map[string]any{{"description": "Discount", "quantity": "1", "unit_cents": 10000, "tax_cents": 0}},
	})
	expectStatus("issue credit note", code, raw, func(c int) bool { return c == http.StatusCreated })
	code, _, raw = e.api(token, "POST", "/v1/payments", map[string]any{"invoice_id": inv2ID, "amount_cents": 999999, "date": "2026-02-16", "method": "bank"})
	expectStatus("overpay after credit note", code, raw, func(c int) bool { return c >= 400 && c < 500 })
	if rows, ok := decodeArray(e, token, "/v1/invoices"); ok {
		for _, r := range rows {
			if jstr(r, "id") == inv2ID && jnum(r, "remaining_cents") != 40000 {
				fail("invoice after credit note remaining=%d; want 40000", jnum(r, "remaining_cents"))
			}
		}
	}
	mark("accounting-core/credit-note", start)

	// Bill create -> approve -> post -> pay.
	start = len(failures)
	code, bill, raw := e.api(token, "POST", "/v1/bills", map[string]any{
		"number": "BILL-" + e.uniq(), "vendor_name": "Core Vendor", "issue_date": "2026-02-05", "due_date": "2026-03-05",
		"lines": []map[string]any{{"description": "Rent", "quantity": "1", "unit_cents": 40000, "tax_cents": 0, "account_code": "5030"}},
	})
	expectStatus("create bill", code, raw, func(c int) bool { return c == http.StatusCreated })
	billID := jstr(bill, "id")
	code, _, raw = e.api(token, "POST", "/v1/bills/"+billID+"/approve", map[string]any{})
	expectStatus("approve bill", code, raw, func(c int) bool { return c >= 200 && c < 300 })
	code, _, raw = e.api(token, "POST", "/v1/bills/"+billID+"/post", map[string]any{})
	expectStatus("post bill", code, raw, func(c int) bool { return c >= 200 && c < 300 })
	code, _, raw = e.api(token, "POST", "/v1/payments", map[string]any{"bill_id": billID, "amount_cents": 40000, "date": "2026-02-15", "method": "bank"})
	expectStatus("pay bill", code, raw, func(c int) bool { return c == http.StatusCreated })
	mark("accounting-core/bill-payment", start)

	// Journals.
	start = len(failures)
	code, _, raw = e.api(token, "POST", "/v1/journals", map[string]any{
		"date": "2026-02-20", "memo": "Unbalanced", "lines": []map[string]any{
			{"account_code": "1010", "debit_cents": 1000, "credit_cents": 0},
			{"account_code": "4010", "debit_cents": 0, "credit_cents": 500},
		},
	})
	expectStatus("unbalanced journal", code, raw, func(c int) bool { return c >= 400 && c < 500 })
	code, goodJ, raw := e.api(token, "POST", "/v1/journals", map[string]any{
		"date": "2026-02-20", "memo": "Balanced", "lines": []map[string]any{
			{"account_code": "1010", "debit_cents": 1000, "credit_cents": 0},
			{"account_code": "4010", "debit_cents": 0, "credit_cents": 1000},
		},
	})
	expectStatus("balanced journal", code, raw, func(c int) bool { return c == http.StatusCreated })
	if jid := jstr(goodJ, "id"); jid != "" {
		code, _, raw = e.api(token, "POST", "/v1/journals/"+jid+"/reverse", map[string]any{})
		expectStatus("reverse journal", code, raw, func(c int) bool { return c >= 200 && c < 300 })
	}
	mark("accounting-core/journal-unbalanced", start)

	// Trial balance balanced.
	start = len(failures)
	code, tb, raw := e.api(token, "GET", "/v1/reports/trial-balance?as_of=2026-12-31", nil)
	if code != http.StatusOK || tb["balanced"] != true {
		fail("trial balance status=%d balanced=%v body=%s", code, tb["balanced"], trunc(raw, 160))
	}
	code, _, raw = e.api(token, "GET", "/v1/reports/pl?from=2026-01-01&to=2026-12-31", nil)
	expectStatus("profit and loss", code, raw, func(c int) bool { return c == http.StatusOK })
	code, _, raw = e.api(token, "GET", "/v1/reports/balance-sheet?as_of=2026-12-31", nil)
	expectStatus("balance sheet", code, raw, func(c int) bool { return c == http.StatusOK })
	mark("accounting-core/trial-balance", start)

	// Period lock blocks journals in the locked period.
	start = len(failures)
	code, _, raw = e.api(token, "POST", "/v1/periods", map[string]any{"label": "2026-02", "start_date": "2026-02-01", "end_date": "2026-02-28"})
	expectStatus("create period", code, raw, func(c int) bool { return c == http.StatusCreated || c == http.StatusOK })
	periodID := ""
	if rows, ok := decodeArray(e, token, "/v1/periods"); ok {
		for _, r := range rows {
			if jstr(r, "label") == "2026-02" {
				periodID = jstr(r, "id")
			}
		}
	}
	if periodID == "" {
		fail("created period 2026-02 not found in list")
	} else {
		code, _, raw = e.api(token, "POST", "/v1/periods/"+periodID+"/checklist", map[string]any{"lock": true, "force": true})
		expectStatus("lock period", code, raw, func(c int) bool { return c >= 200 && c < 300 })
		code, _, raw = e.api(token, "POST", "/v1/journals", map[string]any{
			"date": "2026-02-21", "memo": "After lock", "lines": []map[string]any{
				{"account_code": "1010", "debit_cents": 500, "credit_cents": 0},
				{"account_code": "4010", "debit_cents": 0, "credit_cents": 500},
			},
		})
		expectStatus("journal in locked period", code, raw, func(c int) bool { return c >= 400 && c < 500 })
	}
	mark("accounting-core/period-lock", start)

	// FX rate and conversion.
	start = len(failures)
	code, _, raw = e.api(token, "POST", "/v1/fx-rates", map[string]any{
		"base_currency": "GMD", "quote_currency": "EUR", "rate_micros": 920000, "effective_date": "2026-02-01",
	})
	expectStatus("set fx rate", code, raw, func(c int) bool { return c == http.StatusCreated || c == http.StatusOK })
	code, conv, raw := e.api(token, "GET", "/v1/fx-rates/convert?amount_cents=10000&from=GMD&to=EUR&date=2026-02-01", nil)
	if code != http.StatusOK || jnum(conv, "converted_cents") != 9200 {
		fail("fx convert status=%d converted=%d body=%s; want 9200", code, jnum(conv, "converted_cents"), trunc(raw, 160))
	}
	mark("accounting-core/fx", start)

	// Fixed asset depreciation and duplicate block. Create an open March
	start = len(failures)
	// period first: once any period exists, a posting needs a covering period.
	code, _, raw = e.api(token, "POST", "/v1/periods", map[string]any{"label": "2026-03", "start_date": "2026-03-01", "end_date": "2026-03-31"})
	expectStatus("create march period", code, raw, func(c int) bool { return c == http.StatusCreated || c == http.StatusOK })
	code, asset, raw := e.api(token, "POST", "/v1/fixed-assets", map[string]any{
		"name": "Laptop", "cost_cents": 600000, "salvage_cents": 0, "useful_life_months": 36, "acquired_date": "2026-03-01",
	})
	expectStatus("create fixed asset", code, raw, func(c int) bool { return c == http.StatusCreated })
	assetID := jstr(asset, "id")
	if jnum(asset, "monthly_cents") != 16666 {
		fail("asset monthly depreciation=%d; want 16666", jnum(asset, "monthly_cents"))
	}
	code, dep, raw := e.api(token, "POST", "/v1/fixed-assets/"+assetID+"/depreciate", map[string]any{"period_month": "2026-03"})
	expectStatus("post depreciation", code, raw, func(c int) bool { return c >= 200 && c < 300 })
	if jnum(dep, "amount_cents") != 16666 {
		fail("depreciation posted=%d; want 16666", jnum(dep, "amount_cents"))
	}
	code, _, raw = e.api(token, "POST", "/v1/fixed-assets/"+assetID+"/depreciate", map[string]any{"period_month": "2026-03"})
	expectStatus("duplicate depreciation", code, raw, func(c int) bool { return c == http.StatusConflict })
	mark("accounting-core/asset-dep", start)

	// Budget vs actual.
	start = len(failures)
	code, budget, raw := e.api(token, "POST", "/v1/budgets", map[string]any{
		"name": "Budget " + e.uniq(), "year": 2026,
		"lines": []map[string]any{{"account_code": "5030", "month": 2, "amount_cents": 50000}},
	})
	expectStatus("create budget", code, raw, func(c int) bool { return c == http.StatusCreated })
	if bid := jstr(budget, "id"); bid != "" {
		code, rows, raw := e.api(token, "GET", "/v1/budgets/"+bid+"/vs-actual", nil)
		_ = rows
		if code != http.StatusOK {
			fail("budget vs actual status=%d body=%s; want 200", code, trunc(raw, 160))
		}
	}
	mark("accounting-core/budget-vs", start)
	fmt.Printf("  evidence: invoice/payment/overpay/credit-note/bill/journal/trial-balance/period-lock/fx/asset/budget checks done\n")
	if len(failures) > 0 {
		return fmt.Errorf("%d accounting core checks failed", len(failures))
	}
	return nil
}

func decodeArray(e *env, token, path string) ([]map[string]any, bool) {
	code, raw := e.doHTTP(token, "GET", path, "")
	if code != http.StatusOK {
		return nil, false
	}
	var rows []map[string]any
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&rows); err != nil {
		return nil, false
	}
	return rows, true
}

// Keep hr import used for the lifecycle audit.
var _ = hr.CreateEmployeeInput{}
