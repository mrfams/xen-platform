package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// auditPayrollAdmin covers payroll write routes and employee profile routes
// on a real GM company month: earnings input and approval, permit, attribute,
// leave type, component definition, compensation structure, employment,
// override, target, calendar, approval limits, retention, filing prep, and
// the employee self-service link (/v1/me/employee, payslips, profile patch).

func (e *env) auditPayrollAdmin() error {
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}
	call := func(label, token, method, path, body string, wantCode int) (int, string) {
		code, raw := e.doHTTP(token, method, path, body)
		if code != wantCode {
			fail("%s status=%d body=%s; want %d", label, code, trunc(raw, 160), wantCode)
		}
		if len(raw) > 0 && !json.Valid([]byte(raw)) {
			fail("%s returned invalid JSON: %s", label, trunc(raw, 160))
		}
		return code, raw
	}

	tid, owner, token, err := e.newOrgLogin("Payroll Admin", "GM", "GMD")
	if err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return fmt.Errorf("install pack: %w", err)
	}
	code, empID, raw := e.journeyCreateEmployee(token, "Payroll", "Worker", "2026-01-01")
	if code != http.StatusCreated || empID == "" {
		return fmt.Errorf("employee create status=%d body=%s", code, trunc(raw, 200))
	}
	if code, raw = e.journeySetSalary(token, empID, 5000000); code != http.StatusCreated {
		return fmt.Errorf("salary status=%d body=%s", code, trunc(raw, 200))
	}
	code, calc, raw, runID := e.journeyCreateAndCalc(token, "2026-01-01", "2026-01-31", "2026-01-31")
	if code != http.StatusOK {
		return fmt.Errorf("calc status=%d body=%s", code, trunc(raw, 200))
	}
	if l := firstCalcLine(calc); l == nil || jnum(l, "net_cents") != 3616730 {
		return fmt.Errorf("unexpected net: %s", trunc(raw, 200))
	}
	_, _, adminToken, err := e.addMember(tid, "admin", "Payroll Approver")
	if err != nil {
		return fmt.Errorf("approver: %w", err)
	}
	if code, raw = e.doHTTP(adminToken, "POST", "/v1/pay-runs/"+runID+"/approve", "{}"); code != http.StatusOK {
		return fmt.Errorf("approve status=%d body=%s", code, trunc(raw, 160))
	}
	if code, raw = e.doHTTP(token, "POST", "/v1/pay-runs/"+runID+"/post", "{}"); code != http.StatusOK {
		return fmt.Errorf("post status=%d body=%s", code, trunc(raw, 160))
	}

	// Payroll inputs: create then approve, list shows exact amount.
	code, raw = call("input create", token, "POST", "/v1/payroll/inputs",
		fmt.Sprintf(`{"employee_id":%q,"source":"manual","kind":"earning","code":"BONUS","amount_cents":100000,"period_start":"2026-02-01","period_end":"2026-02-28","note":"audit bonus"}`, empID), http.StatusCreated)
	inputID := jstr(decodeAny(raw), "id")
	if code == 201 && inputID == "" {
		fail("input create returned no id: %s", trunc(raw, 160))
	}
	if inputID != "" {
		call("input approve", token, "POST", "/v1/payroll/inputs/"+inputID+"/approve", "{}", http.StatusOK)
		code, raw = call("inputs list", token, "GET", "/v1/payroll/inputs?employee_id="+empID, "", http.StatusOK)
		if code == 200 && (!strings.Contains(raw, "BONUS") || !strings.Contains(raw, `"amount_cents":100000`) || !strings.Contains(raw, `"status":"approved"`)) {
			fail("inputs list missing approved BONUS 100000: %s", trunc(raw, 240))
		}
	}

	// Permit, attribute, leave type.
	call("permit create", token, "POST", "/v1/payroll/permits",
		fmt.Sprintf(`{"employee_id":%q,"doc_type":"work_permit","doc_number":"WP-1","issuing_country":"GM","status":"valid","issued_on":"2025-01-01","expires_on":"2027-01-01"}`, empID), http.StatusCreated)
	code, raw = call("permits list", token, "GET", "/v1/payroll/permits?employee_id="+empID, "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, "WP-1") {
		fail("permits list missing WP-1: %s", trunc(raw, 160))
	}
	call("attribute set", token, "POST", "/v1/payroll/attributes",
		fmt.Sprintf(`{"employee_id":%q,"key":"tax_residency","value":"resident","from_date":"2026-01-01"}`, empID), http.StatusOK)
	code, raw = call("attributes list", token, "GET", "/v1/payroll/attributes?employee_id="+empID+"&on=2026-01-31", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"tax_residency":"resident"`) {
		fail("attributes list missing tax_residency resident: %s", trunc(raw, 160))
	}
	call("payroll leave type", token, "POST", "/v1/payroll/leave-types",
		`{"code":"ANNUAL","name":"Annual Leave","paid":true,"accrues":true,"carry_over_max_days":10,"encashable":false,"active":true}`, http.StatusOK)
	code, raw = call("payroll leave types list", token, "GET", "/v1/payroll/leave-types", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"code":"annual"`) {
		fail("payroll leave types missing annual: %s", trunc(raw, 160))
	}

	// Component definition, structure, employment, override, target.
	code, raw = call("component def create", token, "POST", "/v1/payroll/components/definitions",
		`{"code":"AUDIT_BONUS","name":"Audit Bonus","kind":"earning","category":"bonus","calc_type":"fixed","amount_cents":50000,"account_code":"5050"}`, http.StatusCreated)
	code, raw = call("component defs list", token, "GET", "/v1/payroll/components/definitions", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"code":"AUDIT_BONUS"`) {
		fail("component defs missing AUDIT_BONUS: %s", trunc(raw, 200))
	}
	call("structure create", token, "POST", "/v1/payroll/compensation/structures",
		`{"code":"AUDIT_STRUCT","name":"Audit Structure","lines":[{"component_code":"AUDIT_BONUS","mandatory":true}]}`, http.StatusCreated)
	code, raw = call("employment create", token, "POST", "/v1/payroll/employments",
		fmt.Sprintf(`{"employee_id":%q,"code":"SECOND","kind":"part_time","label":"Second job","effective_from":"2026-02-01"}`, empID), http.StatusCreated)
	employmentID := jstr(decodeAny(raw), "id")
	if code == 201 && employmentID == "" {
		fail("employment create returned no id: %s", trunc(raw, 160))
	}
	code, raw = call("employments list", token, "GET", "/v1/payroll/employees/"+empID+"/employments", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, "SECOND") {
		fail("employments list missing SECOND: %s", trunc(raw, 160))
	}
	call("override set", token, "POST", "/v1/payroll/component-overrides",
		fmt.Sprintf(`{"employee_id":%q,"component_code":"AUDIT_BONUS","amount_cents":75000,"effective_from":"2026-02-01","note":"audit override"}`, empID), http.StatusCreated)
	call("structure target", token, "POST", "/v1/payroll/structure-targets",
		fmt.Sprintf(`{"structure_code":"AUDIT_STRUCT","target_type":"employee","target_id":%q}`, empID), http.StatusOK)

	// Calendar, approval limits, retention.
	code, raw = call("calendar upsert", token, "POST", "/v1/payroll/calendars",
		`{"cutoff_days_before_period_end":2,"approval_days_before_pay":1,"reminder_email":"payroll@example.test"}`, http.StatusOK)
	code, raw = call("calendars list", token, "GET", "/v1/payroll/calendars", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, "payroll@example.test") {
		fail("calendars list missing reminder email: %s", trunc(raw, 200))
	}
	call("approval limits set", token, "POST", "/v1/payroll/approval-limits",
		`{"limit_cents":10000000,"second_approver":true,"agent_max_cents":500000}`, http.StatusOK)
	code, raw = call("approval limits get", token, "GET", "/v1/payroll/approval-limits", "", http.StatusOK)
	if code == 200 && (!strings.Contains(raw, `"limit_cents":10000000`) || !strings.Contains(raw, `"second_approver":true`)) {
		fail("approval limits wrong: %s", trunc(raw, 160))
	}
	call("retention set", token, "POST", "/v1/payroll/retention",
		`{"retention_months":84,"legal_hold":false,"note":"audit policy"}`, http.StatusOK)
	code, raw = call("retention get", token, "GET", "/v1/payroll/retention", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"retention_months":84`) {
		fail("retention wrong: %s", trunc(raw, 160))
	}

	// Filing preparation: exact totals for the posted GM month.
	code, raw = call("filing prep create", token, "POST", "/v1/payroll/filing-prep",
		`{"pack_key":"gm/2026","tax_year":2026}`, http.StatusOK)
	prep := decodeAny(raw)
	prepID := jstr(prep, "id")
	if code == 200 && (prepID == "" || !strings.Contains(raw, `"ready":true`) || !strings.Contains(raw, `"gross_cents":5000000`) || !strings.Contains(raw, `"net_cents":3616730`)) {
		fail("filing prep wrong: %s", trunc(raw, 240))
	}
	oldFiling := os.Getenv("FLOW_FILING_ENABLED")
	_ = os.Setenv("FLOW_FILING_ENABLED", "true")
	if prepID != "" {
		code, raw = call("filing prep submit-local", token, "POST", "/v1/payroll/filing-prep/"+prepID+"/submit-local", "{}", http.StatusOK)
		if code == 200 && (!strings.Contains(raw, `"status":"submitted_local"`) || !strings.Contains(raw, `"receipt":"LOCAL-`)) {
			fail("filing submit-local wrong: %s", trunc(raw, 200))
		}
	}
	if oldFiling == "" {
		_ = os.Unsetenv("FLOW_FILING_ENABLED")
	} else {
		_ = os.Setenv("FLOW_FILING_ENABLED", oldFiling)
	}
	code, raw = call("filing prep list", token, "GET", "/v1/payroll/filing-prep?year=2026", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"submitted_local"`) {
		fail("filing prep list missing submitted_local: %s", trunc(raw, 200))
	}

	// Employee profile edits.
	call("employee record patch", token, "PATCH", "/v1/employees/"+empID+"/record",
		`{"job_title":"Senior Worker","nationality":"Gambian"}`, http.StatusOK)
	code, raw = call("employee get after record", token, "GET", "/v1/employees/"+empID, "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"job_title":"Senior Worker"`) {
		fail("employee job_title not updated: %s", trunc(raw, 200))
	}
	call("employee fields patch", token, "PATCH", "/v1/employees/"+empID+"/fields",
		`{"location":"Banjul"}`, http.StatusOK)
	code, raw = call("employee get after fields", token, "GET", "/v1/employees/"+empID, "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, "Banjul") {
		fail("employee location not updated: %s", trunc(raw, 200))
	}
	code, raw = call("meta objects", token, "GET", "/v1/meta/objects", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"key":"employee"`) {
		fail("meta objects missing employee: %s", trunc(raw, 160))
	}
	call("meta field create", token, "POST", "/v1/meta/fields",
		`{"object_key":"employee","key":"badge","label":"Badge","type":"text","required":false}`, http.StatusCreated)
	call("employee custom fields patch", token, "PATCH", "/v1/employees/"+empID+"/custom-fields",
		`{"badge":"A1"}`, http.StatusOK)
	code, raw = call("employee get after custom", token, "GET", "/v1/employees/"+empID, "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"badge":"A1"`) {
		fail("employee custom field badge not updated: %s", trunc(raw, 200))
	}
	call("tax profile set", token, "POST", "/v1/employees/"+empID+"/tax-profile",
		`{"fed_exempt":true,"fica_exempt":false,"state_exempt":false,"futa_exempt":false}`, http.StatusOK)
	code, raw = call("tax profile get", token, "GET", "/v1/employees/"+empID+"/tax-profile", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"fed_exempt":true`) {
		fail("tax profile fed_exempt not saved: %s", trunc(raw, 160))
	}
	call("document create", token, "POST", "/v1/employees/"+empID+"/documents",
		`{"doc_type":"passport","title":"Passport","issuer":"Gambia","issue_date":"2025-01-01","expiry_date":"2030-01-01","reference":"P123"}`, http.StatusCreated)
	code, raw = call("pay group create", token, "POST", "/v1/pay-groups",
		`{"code":"MONTHLY","label":"Monthly Pay","currency":"GMD","frequency":"monthly"}`, http.StatusCreated)
	pgID := jstr(decodeAny(raw), "id")
	if pgID != "" {
		call("employee pay group", token, "POST", "/v1/employees/"+empID+"/pay-group",
			fmt.Sprintf(`{"pay_group_id":%q}`, pgID), http.StatusOK)
	}

	// Link login to employee, then self-service reads and patch.
	call("link employee", token, "POST", "/v1/memberships/"+owner+"/link-employee",
		fmt.Sprintf(`{"employee_id":%q}`, empID), http.StatusOK)
	code, raw = call("me employee", token, "GET", "/v1/me/employee", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, "Payroll") {
		fail("me employee wrong employee: %s", trunc(raw, 200))
	}
	code, raw = call("me payslips", token, "GET", "/v1/me/payslips", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, "Net pay: 3616730") {
		fail("me payslips missing exact net 3616730: %s", trunc(raw, 240))
	}
	call("me employee patch", token, "PATCH", "/v1/me/employee",
		`{"phone":"+220 555 0100"}`, http.StatusOK)
	code, raw = call("me employee after patch", token, "GET", "/v1/me/employee", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, "555 0100") {
		fail("me employee phone not updated: %s", trunc(raw, 200))
	}

	// Status move: active -> on_leave must be recorded in history.
	call("employee status", token, "POST", "/v1/employees/"+empID+"/status",
		`{"status":"on_leave","reason":"audit move"}`, http.StatusOK)
	code, raw = call("status history", token, "GET", "/v1/employees/"+empID+"/status-history", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"on_leave"`) {
		fail("status history missing on_leave: %s", trunc(raw, 200))
	}

	if len(failures) > 0 {
		return fmt.Errorf("%d payroll admin checks failed", len(failures))
	}
	return nil
}
