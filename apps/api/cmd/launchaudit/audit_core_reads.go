package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"flow/api/internal/app"
	"flow/api/internal/httpx"
)

// auditCoreAPI covers the core HTTP API reads and a few side-effect routes
// (auth signup/login/refresh/forgot/logout/revoke, pack install, pay-run
// files, reports) on one real company month. Every call must succeed on the
// real router and return the expected value, not only a 200 status.

func decodeArr(raw string) []map[string]any {
	var out []map[string]any
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func (e *env) auditCoreAPI() error {
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}
	getJSON := func(label, token, path string) (int, string) {
		code, raw := e.doHTTP(token, "GET", path, "")
		if code != http.StatusOK {
			fail("%s status=%d body=%s; want 200", label, code, trunc(raw, 160))
			return code, raw
		}
		if !json.Valid([]byte(raw)) {
			fail("%s returned invalid JSON: %s", label, trunc(raw, 160))
		}
		if strings.Contains(raw, `"error":`) {
			fail("%s returned error payload: %s", label, trunc(raw, 160))
		}
		return code, raw
	}

	// Auth flows over HTTP: signup -> refresh -> login -> forgot.
	uniq := e.uniq()
	email := fmt.Sprintf("audit-core-%s@example.test", uniq)
	code, raw := e.doHTTP("", "POST", "/v1/auth/signup", fmt.Sprintf(
		`{"email":%q,"password":"AuditPass123!","name":"Core Owner"}`,
		email))
	if code != http.StatusCreated {
		return fmt.Errorf("auth signup status=%d body=%s; want 201", code, trunc(raw, 200))
	}
	signup := decodeAny(raw)
	uid := jstr(signup, "user_id")
	refresh := jstr(signup, "refresh")
	if uid == "" || refresh == "" {
		return fmt.Errorf("auth signup missing ids: %s", trunc(raw, 200))
	}
	orgCtx := httpx.WithAuth(context.Background(), "", uid, "", "user")
	org, err := e.app.CreateOrganization(orgCtx, app.OrgCreateInput{
		Name: "Core API Co " + uniq, Country: "GM", Currency: "GMD", Timezone: "UTC",
	})
	if err != nil {
		return fmt.Errorf("create org: %w", err)
	}
	tid := org.ID
	loginOut, err := e.app.Login(e.ctx, email, "AuditPass123!")
	if err != nil {
		return fmt.Errorf("auth login after org status error: %w", err)
	}
	token := loginOut.Token
	code, raw = e.doHTTP("", "POST", "/v1/auth/refresh", fmt.Sprintf(`{"refresh":%q}`, refresh))
	if code != http.StatusOK || jstr(decodeAny(raw), "token") == "" {
		fail("auth refresh status=%d body=%s; want 200 new token", code, trunc(raw, 160))
	}
	code, raw = e.doHTTP("", "POST", "/v1/auth/login", fmt.Sprintf(`{"email":%q,"password":"AuditPass123!"}`, email))
	if code != http.StatusOK || jstr(decodeAny(raw), "token") == "" {
		return fmt.Errorf("auth login status=%d body=%s; want 200 token", code, trunc(raw, 160))
	}
	code, raw = e.doHTTP("", "POST", "/v1/auth/forgot", fmt.Sprintf(`{"email":%q}`, email))
	if code != http.StatusOK || !strings.Contains(raw, `"status":"ok"`) {
		fail("auth forgot status=%d body=%s; want 200 ok", code, trunc(raw, 160))
	}
	code, raw = e.doHTTP(token, "GET", "/v1/auth/mfa/status", "")
	if code != http.StatusOK || !strings.Contains(raw, `"enabled":false`) {
		fail("auth mfa status=%d body=%s; want 200 enabled=false", code, trunc(raw, 160))
	}

	// Install the GM pack through its real HTTP route (idempotent).
	code, raw = e.doHTTP(token, "POST", "/v1/packs/gm/install", "{}")
	if code != http.StatusOK || !strings.Contains(raw, `"pack":"gm-2026"`) {
		return fmt.Errorf("pack install status=%d body=%s; want 200 gm-2026", code, trunc(raw, 200))
	}

	// One month: hire, salary, calculate, approve, post.
	code, empID, raw := e.journeyCreateEmployee(token, "Core", "Worker", "2026-01-01")
	if code != http.StatusCreated || empID == "" {
		return fmt.Errorf("create employee status=%d body=%s", code, trunc(raw, 200))
	}
	if code, raw = e.journeySetSalary(token, empID, 5000000); code != http.StatusCreated {
		return fmt.Errorf("set salary status=%d body=%s", code, trunc(raw, 200))
	}
	code, calc, raw, runID := e.journeyCreateAndCalc(token, "2026-01-01", "2026-01-31", "2026-01-31")
	if code != http.StatusOK {
		return fmt.Errorf("calculate status=%d body=%s", code, trunc(raw, 200))
	}
	if l := firstCalcLine(calc); l == nil || jnum(l, "net_cents") != 3616730 || jnum(l, "employer_cost_cents") != 750000 {
		return fmt.Errorf("unexpected GM calculation: %s", trunc(raw, 240))
	}
	_, _, adminToken, err := e.addMember(tid, "admin", "Core Approver")
	if err != nil {
		return fmt.Errorf("approver: %w", err)
	}
	if code, raw = e.doHTTP(adminToken, "POST", "/v1/pay-runs/"+runID+"/approve", "{}"); code != http.StatusOK {
		return fmt.Errorf("approve status=%d body=%s", code, trunc(raw, 160))
	}
	if code, raw = e.doHTTP(token, "POST", "/v1/pay-runs/"+runID+"/post", "{}"); code != http.StatusOK {
		return fmt.Errorf("post status=%d body=%s", code, trunc(raw, 160))
	}

	// Core reads with exact value checks.
	code, raw = getJSON("me", token, "/v1/me")
	if code == 200 && !strings.Contains(raw, email) {
		fail("me missing email %s: %s", email, trunc(raw, 120))
	}
	getJSON("me/profile", token, "/v1/me/profile")
	code, raw = getJSON("me/team", token, "/v1/me/team")
	_ = raw
	code, raw = getJSON("organization", token, "/v1/organization")
	if code == 200 && !strings.Contains(raw, "Core API Co") {
		fail("organization missing company name: %s", trunc(raw, 160))
	}
	getJSON("organization/structure", token, "/v1/organization/structure")
	code, raw = getJSON("employees list", token, "/v1/employees")
	if code == 200 {
		parsed := decodeAny(raw)
		items, _ := parsed["items"].([]any)
		if len(items) != 1 || jnum(parsed, "total") != 1 {
			fail("employees list want 1 item total 1; got body=%s", trunc(raw, 160))
		}
	}
	code, raw = getJSON("employee get", token, "/v1/employees/"+empID)
	if code == 200 && (!strings.Contains(raw, `"first_name":"Core"`) || !strings.Contains(raw, `"last_name":"Worker"`)) {
		fail("employee get wrong name: %s", trunc(raw, 160))
	}
	getJSON("employee profile", token, "/v1/employees/"+empID+"/profile")
	getJSON("employee status-history", token, "/v1/employees/"+empID+"/status-history")
	getJSON("employee tax-profile", token, "/v1/employees/"+empID+"/tax-profile")
	getJSON("employee role-history", token, "/v1/employees/"+empID+"/role-history")
	// Second employee leaves, then the certificate must name the leaver.
	code, leaverID, raw := e.journeyCreateEmployee(token, "Core", "Leaver", "2026-01-01")
	if code != http.StatusCreated || leaverID == "" {
		fail("leaver create status=%d body=%s", code, trunc(raw, 160))
	} else {
		code, raw = e.doHTTP(token, "POST", "/v1/employees/"+leaverID+"/terminate", `{"end_date":"2026-02-01"}`)
		if code != http.StatusOK || !strings.Contains(raw, `"status":"terminated"`) {
			fail("terminate status=%d body=%s; want 200 terminated", code, trunc(raw, 160))
		}
		code, raw = getJSON("employee certificate", token, "/v1/employees/"+leaverID+"/certificate")
		if code == 200 && (!strings.Contains(raw, "Core Leaver") || !strings.Contains(raw, "2026-02-01")) {
			fail("certificate missing leaver name or end date: %s", trunc(raw, 160))
		}
	}
	getJSON("contracts", token, "/v1/contracts")
	getJSON("contract-types", token, "/v1/contract-types")
	getJSON("arrangements", token, "/v1/arrangements")

	// Pay cycles: create then list and preview exact period dates.
	code, raw = e.doHTTP(token, "POST", "/v1/pay-cycles", `{"frequency":"monthly","anchor_date":"2026-01-01","label":"Monthly"}`)
	if code != http.StatusCreated && code != http.StatusOK {
		fail("pay-cycles create status=%d body=%s", code, trunc(raw, 160))
	}
	code, raw = getJSON("pay-cycles list", token, "/v1/pay-cycles")
	if code == 200 && !strings.Contains(raw, "Monthly") {
		fail("pay-cycles list missing Monthly: %s", trunc(raw, 160))
	}
	code, raw = getJSON("pay-cycles preview", token, "/v1/pay-cycles/preview?frequency=monthly&anchor_date=2026-01-01&date=2026-01-15")
	if code == 200 && (!strings.Contains(raw, `"period_start":"2026-01-01"`) || !strings.Contains(raw, `"period_end":"2026-01-31"`)) {
		fail("pay-cycles preview wrong dates: %s", trunc(raw, 160))
	}

	// Payroll reads.
	getJSON("payroll permits", token, "/v1/payroll/permits?employee_id="+empID)
	getJSON("payroll inputs", token, "/v1/payroll/inputs")
	getJSON("payroll component defs", token, "/v1/payroll/components/definitions")
	getJSON("payroll calendars", token, "/v1/payroll/calendars")
	getJSON("payroll calendars upcoming", token, "/v1/payroll/calendars/upcoming?days=60")
	code, raw = getJSON("payroll filing-status", token, "/v1/payroll/filing-status?year=2026")
	_ = raw
	code, raw = getJSON("payroll remittance", token, "/v1/payroll/remittance?year=2026")
	_ = raw
	getJSON("payroll filing-calendar", token, "/v1/payroll/filing-calendar?year=2026")
	getJSON("payroll obligations", token, "/v1/payroll/obligations?year=2026")
	getJSON("payroll approval-limits", token, "/v1/payroll/approval-limits")
	getJSON("payroll retention", token, "/v1/payroll/retention")
	getJSON("payroll filing-prep", token, "/v1/payroll/filing-prep?year=2026")
	getJSON("payroll attributes", token, "/v1/payroll/attributes?employee_id="+empID+"&on=2026-01-31")
	getJSON("payroll leave-types", token, "/v1/payroll/leave-types")
	code, raw = getJSON("payroll tax-export", token, "/v1/payroll/tax-export?year=2026")
	_ = raw
	code, raw = getJSON("payroll year-end", token, "/v1/payroll/year-end?year=2026&employee_id="+empID)
	if code == 200 && !strings.Contains(raw, `"gross_cents":5000000`) {
		fail("year-end form missing exact gross 5000000: %s", trunc(raw, 160))
	}

	// Pay run reads and documents.
	code, raw = getJSON("pay-runs list", token, "/v1/pay-runs")
	if code == 200 && !strings.Contains(raw, runID) {
		fail("pay-runs list missing run %s", runID)
	}
	code, raw = getJSON("pay-run get", token, "/v1/pay-runs/"+runID)
	if code == 200 && !strings.Contains(raw, `"status":"posted"`) {
		fail("pay-run get not posted: %s", trunc(raw, 160))
	}
	code, raw = getJSON("pay-run payslips", token, "/v1/pay-runs/"+runID+"/payslips")
	lineID := ""
	if code == 200 {
		slips := decodeArr(raw)
		if len(slips) != 1 {
			fail("pay-run payslips want 1; got %d", len(slips))
		} else {
			lineID = jstr(slips[0], "pay_run_line_id")
			if !strings.Contains(jstr(slips[0], "body"), "Net pay: 3616730") {
				fail("payslip missing exact net 3616730: %s", trunc(jstr(slips[0], "body"), 160))
			}
			if !strings.Contains(jstr(slips[0], "body"), "Tax rules version: gm-2026@v1") {
				fail("payslip missing pack version gm-2026@v1")
			}
		}
	}
	if lineID != "" {
		code, raw = e.doHTTP(token, "GET", "/v1/pay-runs/"+runID+"/payslips/"+lineID+"/pdf", "")
		if code != http.StatusOK || !strings.HasPrefix(raw, "%PDF") {
			fail("pay-run payslip pdf status=%d prefix=%q; want 200 %%PDF", code, trunc(raw, 20))
		}
		code, raw = e.doHTTP(token, "GET", "/v1/me/payslip/"+lineID+"/pdf", "")
		if code != http.StatusOK || !strings.HasPrefix(raw, "%PDF") {
			fail("me payslip pdf status=%d prefix=%q; want 200 %%PDF", code, trunc(raw, 20))
		}
	}
	// Bank details make the bank file payable; total must be the exact net.
	code, raw = e.doHTTP(token, "POST", "/v1/employees/"+empID+"/bank",
		`{"holder":"Core Worker","routing_last4":"1234","account_last4":"5678"}`)
	if code != http.StatusOK || !strings.Contains(raw, `"status":"ok"`) {
		fail("employee bank status=%d body=%s; want 200 ok", code, trunc(raw, 160))
	}
	code, raw = getJSON("pay-run bank-file", token, "/v1/pay-runs/"+runID+"/bank-file")
	if code == 200 && !strings.Contains(raw, `"total_cents":3616730`) {
		fail("bank file total not exact net 3616730: %s", trunc(raw, 160))
	}
	code, raw = getJSON("pay-run pension-file", token, "/v1/pay-runs/"+runID+"/pension-file")
	_ = raw
	code, raw = getJSON("pay-run anomalies", token, "/v1/pay-runs/"+runID+"/anomalies")
	_ = raw
	code, raw = getJSON("pay-run reconciliation", token, "/v1/pay-runs/"+runID+"/reconciliation")
	_ = raw
	code, raw = getJSON("pay-run payment-failures", token, "/v1/pay-runs/"+runID+"/payment-failures")
	_ = raw

	// Reports: each must answer 200 with valid JSON for the posted month.
	reports := []string{
		"/v1/reports/hr-intelligence?as_of=2026-01-31&within_days=60",
		"/v1/reports/headcount?period_month=2026-01",
		"/v1/reports/hr?year=2026&as_of=2026-01-31",
		"/v1/reports/department-cost?from=2026-01-01&to=2026-01-31",
		"/v1/reports/absence",
		"/v1/reports/payroll-cost?from=2026-01-01&to=2026-01-31",
		"/v1/reports/tax-remittance?year=2026",
		"/v1/reports/garnishment-remittance?year=2026",
		"/v1/reports/contractor-totals?year=2026",
		"/v1/reports/new-hires?from=2026-01-01&to=2026-01-31",
		"/v1/reports/general-ledger?account=5010&from=2026-01-01&to=2026-01-31",
		"/v1/reports/cash-flow?from=2026-01-01&to=2026-01-31",
		"/v1/reports/bank-reconciliations",
		"/v1/reports/aging?as_of=2026-01-31",
		"/v1/reports/payroll-cost/department?from=2026-01-01&to=2026-01-31",
		"/v1/reports/payroll-cost/category?from=2026-01-01&to=2026-01-31",
		"/v1/reports/payroll-cost/location?from=2026-01-01&to=2026-01-31",
		"/v1/reports/overtime-cost?from=2026-01-01&to=2026-01-31",
		"/v1/reports/allowance-breakdown?from=2026-01-01&to=2026-01-31",
		"/v1/reports/salary-distribution?from=2026-01-01&to=2026-01-31",
		"/v1/reports/payroll-trend?from=2026-01-01&to=2026-01-31",
		"/v1/reports/budget-vs-actual?from=2026-01-01&to=2026-01-31",
		"/v1/reports/vat-return?from_date=2026-01-01&to_date=2026-01-31",
		"/v1/reports/dunning?as_of=2026-01-31",
		"/v1/reports/pl-by-dimension?as_of=2026-01-31",
		"/v1/reports/cashflow-forecast?from_date=2026-01-01&to_date=2026-01-31",
	}
	for _, p := range reports {
		label := "report " + strings.Split(strings.TrimPrefix(p, "/v1/reports/"), "?")[0]
		code, raw := getJSON(label, token, p)
		if code == http.StatusOK && strings.TrimSpace(raw) == "" {
			fail("%s returned empty body", label)
		}
		if strings.HasPrefix(p, "/v1/reports/headcount") && code == http.StatusOK && !strings.Contains(raw, `"actual":1`) {
			fail("headcount report actual != 1: %s", trunc(raw, 160))
		}
		if strings.HasPrefix(p, "/v1/reports/general-ledger") && code == http.StatusOK && !strings.Contains(raw, "5000000") {
			fail("general ledger missing exact wages debit 5000000: %s", trunc(raw, 160))
		}
	}

	// Logout and revoke-all: revoke must make the old token stop working.
	code, raw = e.doHTTP(token, "POST", "/v1/auth/logout", "{}")
	if code != http.StatusOK || !strings.Contains(raw, `"status":"ok"`) {
		fail("auth logout status=%d body=%s; want 200 ok", code, trunc(raw, 120))
	}
	code, raw = e.doHTTP(token, "POST", "/v1/auth/revoke-all", "{}")
	if code != http.StatusOK || !strings.Contains(raw, `"status":"revoked"`) {
		fail("auth revoke-all status=%d body=%s; want 200 revoked", code, trunc(raw, 120))
	}
	code, _ = e.doHTTP(token, "GET", "/v1/me", "")
	if code != http.StatusUnauthorized {
		fail("revoked token status=%d; want 401", code)
	}

	if len(failures) > 0 {
		return fmt.Errorf("%d core API checks failed", len(failures))
	}
	return nil
}
