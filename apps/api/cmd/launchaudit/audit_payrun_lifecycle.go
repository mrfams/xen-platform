package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// auditPayRunLifecycle covers the pay-run controls over the real HTTP router:
// accrual, void, payment batch get/approve/void, bank confirmations, and
// correction of a posted run (journal reversal plus compensation run).

func (e *env) auditPayRunLifecycle() error {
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

	tid, owner, token, err := e.newOrgLogin("Run Lifecycle", "GM", "GMD")
	if err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return fmt.Errorf("install pack: %w", err)
	}
	code, empID, raw := e.journeyCreateEmployee(token, "Run", "Worker", "2026-01-01")
	if code != http.StatusCreated || empID == "" {
		return fmt.Errorf("employee create status=%d body=%s", code, trunc(raw, 200))
	}
	if code, raw = e.journeySetSalary(token, empID, 5000000); code != http.StatusCreated {
		return fmt.Errorf("salary status=%d body=%s", code, trunc(raw, 200))
	}
	_, _, adminToken, err := e.addMember(tid, "admin", "Run Approver")
	if err != nil {
		return fmt.Errorf("approver: %w", err)
	}

	// Accrue a calculated February run, then void it.
	code, calc, raw, febRun := e.journeyCreateAndCalc(token, "2026-02-01", "2026-02-28", "2026-02-28")
	if code != http.StatusOK || firstCalcLine(calc) == nil {
		return fmt.Errorf("feb calc status=%d body=%s", code, trunc(raw, 200))
	}
	code, raw = call("run accrue", token, "POST", "/v1/pay-runs/"+febRun+"/accrue",
		`{"accrual_date":"2026-02-28"}`, http.StatusOK)
	if code == 200 && (!strings.Contains(raw, `"status":"accrued"`) || !strings.Contains(raw, `"journal_id"`)) {
		fail("accrual wrong: %s", trunc(raw, 200))
	}
	call("run void", token, "POST", "/v1/pay-runs/"+febRun+"/void", "{}", http.StatusOK)
	code, raw = call("run get voided", token, "GET", "/v1/pay-runs/"+febRun, "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"status":"voided"`) {
		fail("run not voided: %s", trunc(raw, 200))
	}

	// Posted January run: payment batch approve, confirmations, void.
	code, calc, raw, runID := e.journeyCreateAndCalc(token, "2026-01-01", "2026-01-31", "2026-01-31")
	if code != http.StatusOK || firstCalcLine(calc) == nil {
		return fmt.Errorf("jan calc status=%d body=%s", code, trunc(raw, 200))
	}
	call("jan approve", adminToken, "POST", "/v1/pay-runs/"+runID+"/approve", "{}", http.StatusOK)
	call("jan post", token, "POST", "/v1/pay-runs/"+runID+"/post", "{}", http.StatusOK)
	call("jan bank details", token, "POST", "/v1/employees/"+empID+"/bank",
		`{"holder":"Run Worker","routing_last4":"1234","account_last4":"5678"}`, http.StatusOK)
	code, raw = call("jan bank file", token, "GET", "/v1/pay-runs/"+runID+"/bank-file", "", http.StatusOK)
	batchID := jstr(decodeAny(raw), "batch_id")
	if code == 200 && (batchID == "" || !strings.Contains(raw, `"total_cents":3616730`)) {
		fail("bank file wrong batch/total: %s", trunc(raw, 200))
	}
	code, raw = call("payment batch get", token, "GET", "/v1/pay-runs/"+runID+"/payment-batch", "", http.StatusOK)
	if code == 200 && (!strings.Contains(raw, `"status":"generated"`) || !strings.Contains(raw, `"total_cents":3616730`)) {
		fail("payment batch get wrong: %s", trunc(raw, 200))
	}
	code, raw = call("payment batch approve", adminToken, "POST", "/v1/pay-runs/"+runID+"/payment-batch/approve",
		fmt.Sprintf(`{"batch_id":%q}`, batchID), http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"status":"approved"`) {
		fail("payment batch not approved: %s", trunc(raw, 200))
	}
	code, raw = call("payment confirmations", adminToken, "POST", "/v1/pay-runs/"+runID+"/payment-confirmations",
		fmt.Sprintf(`{"scheme":"ach","confirmations":[{"employee_id":%q,"status":"paid","paid_cents":3616730,"reference":"BANK-REF-1"}]}`, empID), http.StatusOK)
	if code == 200 && (!strings.Contains(raw, `"status":"paid"`) || !strings.Contains(raw, `"paid_cents":3616730`)) {
		fail("confirmation wrong: %s", trunc(raw, 240))
	}
	code, raw = call("payment confirmations list", token, "GET", "/v1/pay-runs/"+runID+"/payment-confirmations", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, "BANK-REF-1") {
		fail("confirmations list missing BANK-REF-1: %s", trunc(raw, 240))
	}
	call("payment batch void", adminToken, "POST", "/v1/pay-runs/"+runID+"/payment-batch/void",
		fmt.Sprintf(`{"batch_id":%q,"reason":"audit void"}`, batchID), http.StatusOK)
	code, raw = call("payment batch get after void", token, "GET", "/v1/pay-runs/"+runID+"/payment-batch", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"found":false`) {
		fail("void batch still live: %s", trunc(raw, 200))
	}

	// Correct the posted run: reversal journal plus compensation run.
	code, raw = call("run correct", token, "POST", "/v1/pay-runs/"+runID+"/correct", "{}", http.StatusCreated)
	corr := decodeAny(raw)
	if code == 201 && (jstr(corr, "correction_run_id") == "" || jstr(corr, "reversal_journal_id") == "") {
		fail("correction missing ids: %s", trunc(raw, 200))
	}
	code, raw = call("run get reversed", token, "GET", "/v1/pay-runs/"+runID, "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"status":"reversed"`) {
		fail("original run not reversed: %s", trunc(raw, 200))
	}
	if corrID := jstr(corr, "correction_run_id"); corrID != "" {
		code, raw = call("correction run get", token, "GET", "/v1/pay-runs/"+corrID, "", http.StatusOK)
		if code == 200 && !strings.Contains(raw, `"status":"posted"`) {
			fail("correction run not posted: %s", trunc(raw, 200))
		}
	}

	if len(failures) > 0 {
		return fmt.Errorf("%d pay-run lifecycle checks failed", len(failures))
	}
	return nil
}
