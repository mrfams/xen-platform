package main

import (
	"fmt"
	"net/http"
	"strings"
)

// auditPayrollExtras covers the worker pay records that sit beside a run:
// pension schemes and enrolments, loans, benefit plans and enrolments,
// garnishments, pay adjustments, employee pay components, statutory leave
// kinds, permits, employments, pay groups and single payslip reads.

func (e *env) auditPayrollExtras() error {
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}

	tid, owner, token, err := e.newOrgLogin("Payroll Extras", "GM", "GMD")
	if err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return fmt.Errorf("install pack: %w", err)
	}
	code, empID, raw := e.journeyCreateEmployee(token, "Pay", "Extra", "2026-01-01")
	if code != http.StatusCreated || empID == "" {
		return fmt.Errorf("employee: status=%d body=%s", code, trunc(raw, 200))
	}
	if code, raw = e.journeySetSalary(token, empID, 5000000); code != http.StatusCreated {
		return fmt.Errorf("salary: status=%d body=%s", code, trunc(raw, 200))
	}
	do := func(label, method, path string, body any, want int) (int, map[string]any, string) {
		code, out, raw := e.api(token, method, path, body)
		if code != want {
			fail("%s status=%d body=%s; want %d", label, code, trunc(raw, 200), want)
		}
		return code, out, raw
	}
	list := func(label, path, key, want string) {
		rows, ok := decodeArray(e, token, path)
		if !ok {
			fail("%s list failed", label)
			return
		}
		if want != "" && !hasStr(rows, key, want) {
			fail("%s list missing %q", label, want)
		}
	}

	// Pension scheme, enrolment, opt-out.
	do("create pension scheme", "POST", "/v1/pension-schemes", map[string]any{
		"code": "PENS", "label": "Audit Pension", "employee_bps": 500, "employer_bps": 500,
		"salary_sacrifice": true, "auto_enrol": true,
	}, http.StatusCreated)
	list("pension schemes", "/v1/pension-schemes", "code", "PENS")
	code, pen, raw := do("create pension enrolment", "POST", "/v1/pension-enrollments", map[string]any{
		"employee_id": empID, "scheme_code": "PENS", "effective_from": "2026-01-01",
	}, http.StatusCreated)
	penID := jstr(pen, "id")
	if code == 201 && penID == "" {
		fail("pension enrolment id missing: %s", trunc(raw, 160))
	}
	list("pension enrolments", "/v1/pension-enrollments?employee_id="+empID, "employee_id", empID)
	if penID != "" {
		do("opt out pension", "POST", "/v1/pension-enrollments/"+penID+"/opt-out", map[string]any{
			"opt_out_date": "2026-02-01",
		}, http.StatusOK)
	}

	// Loan and its balance.
	code, loan, raw := do("create loan", "POST", "/v1/employee-loans", map[string]any{
		"employee_id": empID, "code": "LOAN1", "principal_cents": 120000,
		"per_period_cents": 10000, "effective_from": "2026-01-01",
	}, http.StatusCreated)
	loanID := jstr(loan, "id")
	if code == 201 && loanID == "" {
		fail("loan id missing: %s", trunc(raw, 160))
	}
	list("loans", "/v1/employee-loans?employee_id="+empID, "employee_id", empID)
	if loanID != "" {
		code, bal, raw := do("loan balance", "GET", "/v1/employee-loans/"+loanID+"/balance", nil, http.StatusOK)
		if code == 200 && jnum(bal, "balance_cents") != 120000 {
			fail("loan balance=%d; want 120000 body=%s", jnum(bal, "balance_cents"), trunc(raw, 200))
		}
	}

	// Benefit plan and enrolment.
	code, plan, raw := do("create benefit plan", "POST", "/v1/benefit-plans", map[string]any{
		"code": "BENS", "name": "Audit Health", "kind": "pretax",
	}, http.StatusCreated)
	_ = plan
	if code != 201 {
		fail("benefit plan body: %s", trunc(raw, 160))
	}
	list("benefit plans", "/v1/benefit-plans", "code", "BENS")
	code, enr, raw := do("create benefit enrolment", "POST", "/v1/benefit-enrollments", map[string]any{
		"employee_id": empID, "plan_code": "BENS", "calc_type": "fixed",
		"employee_cents": 1000, "effective_from": "2026-01-01",
	}, http.StatusCreated)
	enrID := jstr(enr, "id")
	if code == 201 && enrID == "" {
		fail("benefit enrolment id missing: %s", trunc(raw, 160))
	}
	list("benefit enrolments", "/v1/benefit-enrollments?employee_id="+empID, "employee_id", empID)
	if enrID != "" {
		do("end benefit enrolment", "POST", "/v1/benefit-enrollments/"+enrID+"/end", map[string]any{
			"effective_to": "2026-06-30",
		}, http.StatusOK)
	}

	// Garnishment.
	code, gar, raw := do("create garnishment", "POST", "/v1/garnishments", map[string]any{
		"employee_id": empID, "code": "G1", "creditor": "Audit Court", "priority": 1,
		"calc_type": "fixed", "amount_cents": 5000, "effective_from": "2026-01-01",
	}, http.StatusCreated)
	garID := jstr(gar, "id")
	if code == 201 && garID == "" {
		fail("garnishment id missing: %s", trunc(raw, 160))
	}
	list("garnishments", "/v1/garnishments?employee_id="+empID, "employee_id", empID)
	if garID != "" {
		do("end garnishment", "POST", "/v1/garnishments/"+garID+"/end", map[string]any{
			"effective_to": "2026-06-30",
		}, http.StatusOK)
	}

	// Pay adjustment and employee pay component.
	do("create pay adjustment", "POST", "/v1/pay-adjustments", map[string]any{
		"employee_id": empID, "code": "ADJ1", "kind": "earning",
		"amount_cents": 10000, "effective_date": "2026-01-15", "note": "Audit bonus",
	}, http.StatusCreated)
	list("pay adjustments", "/v1/pay-adjustments?employee_id="+empID, "employee_id", empID)
	do("create pay component", "POST", "/v1/pay-components", map[string]any{
		"employee_id": empID, "code": "CAR1", "kind": "deduction", "calc_type": "fixed",
		"amount_cents": 2000, "effective_from": "2026-01-01",
	}, http.StatusCreated)
	list("pay components", "/v1/pay-components?employee_id="+empID, "employee_id", empID)

	// Statutory leave kind, permits, employments, pay groups.
	do("create statutory leave kind", "POST", "/v1/statutory-leave-kinds", map[string]any{
		"country": "GM", "code": "MAT" + e.uniq(), "label": "Maternity",
	}, http.StatusCreated)
	if rows, ok := decodeArray(e, token, "/v1/statutory-leave-kinds"); !ok || len(rows) == 0 {
		fail("statutory leave kinds list empty or failed")
	}
	if rows, ok := decodeArray(e, token, "/v1/permits"); !ok {
		fail("permits list failed")
	} else {
		_ = rows
	}
	do("create employment", "POST", "/v1/payroll/employments", map[string]any{
		"employee_id": empID, "code": "EXTRA", "kind": "part_time", "label": "Second job",
		"effective_from": "2026-02-01",
	}, http.StatusCreated)
	if rows, ok := decodeArray(e, token, "/v1/employments"); !ok || len(rows) == 0 {
		fail("employments list empty or failed")
	}
	if _, ok := decodeArray(e, token, "/v1/pay-groups"); !ok {
		fail("pay groups list failed")
	}

	// A posted run gives one payslip to read by id.
	_, _, adminToken, err := e.addMember(tid, "admin", "Pay Approver")
	if err != nil {
		return fmt.Errorf("approver: %w", err)
	}
	code, calc, raw, runID := e.journeyCreateAndCalc(token, "2026-03-01", "2026-03-31", "2026-03-31")
	if code != http.StatusOK || firstCalcLine(calc) == nil {
		fail("run calc status=%d body=%s", code, trunc(raw, 200))
	} else {
		if c, _, b := e.api(adminToken, "POST", "/v1/pay-runs/"+runID+"/approve", map[string]any{}); c != http.StatusOK {
			fail("approve run status=%d body=%s", c, trunc(b, 160))
		}
		do("post run", "POST", "/v1/pay-runs/"+runID+"/post", map[string]any{}, http.StatusOK)
		_, listRaw := e.doHTTP(token, "GET", "/v1/pay-runs/"+runID+"/payslips", "")
		slips := decodeArrRaw(listRaw)
		if len(slips) == 0 {
			fail("payslips for run empty: %s", trunc(listRaw, 200))
		} else if sid := jstr(slips[0], "pay_run_line_id"); sid != "" {
			code, slip, raw := do("get payslip", "GET", "/v1/payslips/"+sid, nil, http.StatusOK)
			if code == 200 && (!strings.Contains(jstr(slip, "body"), "Net pay:") || jstr(slip, "employee_id") != empID) {
				fail("payslip wrong: %s", trunc(raw, 240))
			}
		}
	}

	if len(failures) > 0 {
		return fmt.Errorf("%d payroll extras checks failed", len(failures))
	}
	return nil
}
