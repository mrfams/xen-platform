package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// auditHRFinance covers timesheets, expenses and bills over the real HTTP
// router: timesheet build/lines/submit/approve/lock/reopen/reject, expense
// create/approve/pay, and bills list/get/duplicates/capture/approve-policy.

func (e *env) auditHRFinance() error {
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

	tid, owner, token, err := e.newOrgLogin("HR Finance", "GM", "GMD")
	if err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return fmt.Errorf("install pack: %w", err)
	}
	code, empID, raw := e.journeyCreateEmployee(token, "Time", "Worker", "2026-01-01")
	if code != http.StatusCreated || empID == "" {
		return fmt.Errorf("employee create status=%d body=%s", code, trunc(raw, 200))
	}
	if code, raw = e.journeySetSalary(token, empID, 5000000); code != http.StatusCreated {
		return fmt.Errorf("salary status=%d body=%s", code, trunc(raw, 200))
	}
	code, calc, raw, runID := e.journeyCreateAndCalc(token, "2026-01-01", "2026-01-31", "2026-01-31")
	if code != http.StatusOK || firstCalcLine(calc) == nil {
		return fmt.Errorf("calc status=%d body=%s", code, trunc(raw, 200))
	}
	_, _, adminToken, err := e.addMember(tid, "admin", "HR Finance Approver")
	if err != nil {
		return fmt.Errorf("approver: %w", err)
	}
	if code, raw = e.doHTTP(adminToken, "POST", "/v1/pay-runs/"+runID+"/approve", "{}"); code != http.StatusOK {
		return fmt.Errorf("approve run status=%d body=%s", code, trunc(raw, 160))
	}
	if code, raw = e.doHTTP(token, "POST", "/v1/pay-runs/"+runID+"/post", "{}"); code != http.StatusOK {
		return fmt.Errorf("post run status=%d body=%s", code, trunc(raw, 160))
	}

	// Timesheet: build -> line -> submit -> approve -> lock -> reopen.
	code, raw = call("timesheet build", token, "POST", "/v1/timesheets/build",
		fmt.Sprintf(`{"employee_id":%q,"period_start":"2026-02-01","period_end":"2026-02-28"}`, empID), http.StatusOK)
	ts := decodeAny(raw)
	sheetID := jstr(ts, "id")
	if code == 200 && (sheetID == "" || !strings.Contains(raw, `"status":"draft"`)) {
		fail("timesheet build wrong: %s", trunc(raw, 200))
	}
	if sheetID != "" {
		call("timesheet line", token, "POST", "/v1/timesheets/"+sheetID+"/lines",
			`{"work_date":"2026-02-02","kind":"regular","hours_hundredths":800,"note":"audit hours"}`, http.StatusOK)
		code, raw = call("timesheet get", token, "GET", "/v1/timesheets/"+sheetID, "", http.StatusOK)
		if code == 200 && !strings.Contains(raw, `"regular_hundredths":800`) {
			fail("timesheet get missing 800 regular hundredths: %s", trunc(raw, 240))
		}
		code, raw = call("timesheets list", token, "GET", "/v1/timesheets?employee_id="+empID, "", http.StatusOK)
		if code == 200 && !strings.Contains(raw, sheetID) {
			fail("timesheets list missing sheet %s", sheetID)
		}
		call("timesheet submit", token, "POST", "/v1/timesheets/"+sheetID+"/submit", "{}", http.StatusOK)
		code, raw = call("timesheet approve", adminToken, "POST", "/v1/timesheets/"+sheetID+"/approve", "{}", http.StatusOK)
		if code == 200 && !strings.Contains(raw, `"status":"approved"`) {
			fail("timesheet approve not approved: %s", trunc(raw, 200))
		}
		call("timesheet lock", token, "POST", "/v1/timesheets/"+sheetID+"/lock",
			fmt.Sprintf(`{"pay_run_id":%q}`, runID), http.StatusOK)
		code, raw = call("timesheet get locked", token, "GET", "/v1/timesheets/"+sheetID, "", http.StatusOK)
		if code == 200 && !strings.Contains(raw, `"status":"locked"`) {
			fail("timesheet not locked: %s", trunc(raw, 200))
		}
		call("timesheet reopen", token, "POST", "/v1/timesheets/"+sheetID+"/reopen",
			`{"reason":"audit reopen"}`, http.StatusOK)
		code, raw = call("timesheet get reopened", token, "GET", "/v1/timesheets/"+sheetID, "", http.StatusOK)
		if code == 200 && !strings.Contains(raw, `"status":"draft"`) {
			fail("timesheet reopen not draft: %s", trunc(raw, 200))
		}
		call("timesheet resubmit", token, "POST", "/v1/timesheets/"+sheetID+"/submit", "{}", http.StatusOK)
		call("timesheet reject", adminToken, "POST", "/v1/timesheets/"+sheetID+"/reject",
			`{"reason":"audit reject"}`, http.StatusOK)
		code, raw = call("timesheet get rejected", token, "GET", "/v1/timesheets/"+sheetID, "", http.StatusOK)
		if code == 200 && (!strings.Contains(raw, `"status":"rejected"`) || !strings.Contains(raw, "audit reject")) {
			fail("timesheet not rejected: %s", trunc(raw, 200))
		}
	}

	// Bills: create -> list -> get -> duplicates -> capture -> approve policy.
	code, raw = call("bill create", token, "POST", "/v1/bills",
		`{"number":"BILL-1","vendor_name":"Vendor A","issue_date":"2026-01-05","due_date":"2026-02-05","memo":"audit bill","lines":[{"description":"Service","quantity":"1","unit_cents":100000,"tax_cents":0,"account_code":"5010"}]}`, http.StatusCreated)
	billID := jstr(decodeAny(raw), "id")
	code, raw = call("bills list", token, "GET", "/v1/bills", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, "BILL-1") {
		fail("bills list missing BILL-1: %s", trunc(raw, 200))
	}
	code, raw = call("bill get", token, "GET", "/v1/bills/"+billID, "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"number":"BILL-1"`) {
		fail("bill get missing BILL-1: %s", trunc(raw, 200))
	}
	code, raw = call("bills duplicates", token, "GET",
		"/v1/bills/duplicates?vendor_name=Vendor%20A&number=BILL-1&total_cents=100000&issue_date=2026-01-05", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, "BILL-1") {
		fail("duplicates check missed BILL-1: %s", trunc(raw, 200))
	}
	code, raw = call("bill capture duplicate", token, "POST", "/v1/bills/capture",
		`{"number":"BILL-1","vendor_name":"Vendor A","issue_date":"2026-01-05","due_date":"2026-02-05","total_cents":100000}`, http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"created":false`) {
		fail("duplicate capture should not create: %s", trunc(raw, 200))
	}
	code, raw = call("bill capture forced", token, "POST", "/v1/bills/capture",
		`{"number":"BILL-2","vendor_name":"Vendor B","issue_date":"2026-01-06","due_date":"2026-02-06","total_cents":50000,"account_code":"5010","force":true}`, http.StatusCreated)
	if code == 201 && !strings.Contains(raw, `"created":true`) {
		fail("forced capture should create: %s", trunc(raw, 200))
	}
	code, raw = call("bill approve-policy", adminToken, "POST", "/v1/bills/"+billID+"/approve-policy", "{}", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"status":"approved"`) {
		fail("bill approve-policy not approved: %s", trunc(raw, 240))
	}

	// Expenses: create -> list -> approve (another person) -> pay.
	code, raw = call("expense create", token, "POST", "/v1/expenses",
		fmt.Sprintf(`{"number":"EXP-1","employee_id":%q,"claimant_name":"Time Worker","claim_date":"2026-01-20","lines":[{"description":"Taxi","net_cents":50000,"account_code":"5030","receipt_ref":"RCPT-1"}]}`, empID), http.StatusCreated)
	expID := jstr(decodeAny(raw), "id")
	if code == 201 && (!strings.Contains(raw, `"total_cents":50000`) || expID == "") {
		fail("expense create wrong totals/id: %s", trunc(raw, 200))
	}
	code, raw = call("expenses list", token, "GET", "/v1/expenses", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, "EXP-1") {
		fail("expenses list missing EXP-1: %s", trunc(raw, 200))
	}
	call("expense approve", adminToken, "POST", "/v1/expenses/"+expID+"/approve", "{}", http.StatusOK)
	call("expense pay", token, "POST", "/v1/expenses/"+expID+"/pay",
		`{"date":"2026-01-25","method":"bank","bank_account_code":"1010"}`, http.StatusOK)
	code, raw = call("expenses list after pay", token, "GET", "/v1/expenses", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"status":"paid"`) {
		fail("expense not paid: %s", trunc(raw, 240))
	}

	if len(failures) > 0 {
		return fmt.Errorf("%d HR/finance checks failed", len(failures))
	}
	return nil
}
