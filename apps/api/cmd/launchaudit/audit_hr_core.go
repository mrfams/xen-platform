package main

import (
	"fmt"
	"net/http"
)

// auditHRCore covers the HR reads and small writes that sit beside the main
// employee flows: locations, departments, positions, cost centers, projects,
// jobs, salary bands, headcount plans, contracts, employments, permits, time
// entries, shifts, shift requests, templates and rotations.

func (e *env) auditHRCore() error {
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}

	tid, owner, token, err := e.newOrgLogin("HR Core", "GM", "GMD")
	if err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return fmt.Errorf("install pack: %w", err)
	}
	_, _, adminToken, err := e.addMember(tid, "admin", "HR Admin")
	if err != nil {
		return fmt.Errorf("admin: %w", err)
	}
	code, empID, raw := e.journeyCreateEmployee(token, "Hr", "Core", "2026-01-01")
	if code != http.StatusCreated || empID == "" {
		return fmt.Errorf("employee: status=%d body=%s", code, trunc(raw, 200))
	}
	if code, raw = e.journeySetSalary(token, empID, 5000000); code != http.StatusCreated {
		return fmt.Errorf("salary: status=%d body=%s", code, trunc(raw, 200))
	}
	do := func(label, tok, method, path string, body any, want int) (int, map[string]any, string) {
		code, out, raw := e.api(tok, method, path, body)
		if code != want {
			fail("%s status=%d body=%s; want %d", label, code, trunc(raw, 200), want)
		}
		return code, out, raw
	}
	list := func(label, path, key, want string) {
		code, raw := e.doHTTP(token, "GET", path, "")
		if code != http.StatusOK {
			fail("%s list status=%d body=%s", label, code, trunc(raw, 200))
			return
		}
		rows := decodeArrRaw(raw)
		if want != "" && !hasStr(rows, key, want) {
			fail("%s list missing %q body=%s", label, want, trunc(raw, 240))
		}
	}

	// Location: create, list, delete.
	code, loc, raw := do("create location", token, "POST", "/v1/locations", map[string]any{
		"name": "Audit Office", "kind": "office", "country": "GM", "city": "Banjul", "timezone": "Africa/Banjul",
	}, http.StatusCreated)
	locID := jstr(loc, "id")
	if code == 201 && locID == "" {
		fail("location id missing: %s", trunc(raw, 160))
	}
	list("locations", "/v1/locations", "name", "Audit Office")
	if locID != "" {
		do("delete location", token, "DELETE", "/v1/locations/"+locID, nil, http.StatusOK)
	}

	// Department and position.
	code, dept, raw := do("create department", token, "POST", "/v1/departments", map[string]any{
		"name": "Audit Dept", "code": "AUD",
	}, http.StatusCreated)
	deptID := jstr(dept, "id")
	if code == 201 && deptID == "" {
		fail("department id missing: %s", trunc(raw, 160))
	}
	list("departments", "/v1/departments", "name", "Audit Dept")
	do("create position", token, "POST", "/v1/positions", map[string]any{
		"code": "AUD-P1", "title": "Auditor", "department_id": deptID, "capacity": 1,
	}, http.StatusCreated)
	list("positions", "/v1/positions", "title", "Auditor")

	// Cost center and project.
	do("create cost center", token, "POST", "/v1/cost-centers", map[string]any{
		"code": "CC-AUD", "name": "Audit Cost", "department_id": deptID,
	}, http.StatusCreated)
	list("cost centers", "/v1/cost-centers", "code", "CC-AUD")
	do("create project", token, "POST", "/v1/projects", map[string]any{
		"code": "PRJ-AUD", "name": "Audit Project",
	}, http.StatusCreated)
	list("projects", "/v1/projects", "code", "PRJ-AUD")

	// Job, salary band, headcount plan.
	do("create job", token, "POST", "/v1/jobs", map[string]any{
		"title": "Auditor", "department_id": deptID,
	}, http.StatusCreated)
	list("jobs", "/v1/jobs", "title", "Auditor")
	do("create salary band", adminToken, "POST", "/v1/salary-bands", map[string]any{
		"job_level": "L2", "department_id": deptID, "min_cents": 4000000, "max_cents": 8000000,
	}, http.StatusOK)
	list("salary bands", "/v1/salary-bands", "job_level", "L2")
	do("create headcount plan", token, "POST", "/v1/headcount-plans", map[string]any{
		"department_id": deptID, "period_month": "2026-06", "planned": 2, "planned_cost_cents": 10000000,
	}, http.StatusCreated)
	list("headcount plans", "/v1/headcount-plans", "period_month", "2026-06")

	// Contract and single contract read.
	code, contract, raw := do("create contract", token, "POST", "/v1/contracts", map[string]any{
		"employee_id": empID, "contract_type_code": "permanent", "title": "Auditor",
		"start_date": "2026-01-01", "notice_days": 30, "activate": true,
	}, http.StatusCreated)
	contractID := jstr(contract, "id")
	if code == 201 && contractID == "" {
		fail("contract id missing: %s", trunc(raw, 160))
	}
	if contractID != "" {
		code, got, raw := do("get contract", token, "GET", "/v1/contracts/"+contractID, nil, http.StatusOK)
		if code == 200 && jstr(got, "status") != "active" {
			fail("contract status wrong: %s", trunc(raw, 200))
		}
	}

	// Payroll employment, then the top-level employment list.
	do("create employment", token, "POST", "/v1/payroll/employments", map[string]any{
		"employee_id": empID, "code": "MAIN", "kind": "permanent", "label": "Main role",
		"effective_from": "2026-01-01",
	}, http.StatusCreated)
	list("employments", "/v1/employments", "employee_id", empID)

	// Permit create and list.
	do("create permit", token, "POST", "/v1/payroll/permits", map[string]any{
		"employee_id": empID, "doc_type": "work_permit", "doc_number": "PERMIT-1",
		"issuing_country": "GM", "status": "valid", "issued_on": "2026-01-01", "expires_on": "2027-01-01",
	}, http.StatusCreated)
	list("permits", "/v1/permits", "employee_id", empID)

	// Time entry: add, list, decide.
	do("add time entry", token, "POST", "/v1/time-entries", map[string]any{
		"employee_id": empID, "work_date": "2026-02-02", "kind": "regular", "hours": "8", "status": "pending",
	}, http.StatusCreated)
	code, _, raw = do("time entries list", token, "GET", "/v1/time-entries?employee_id="+empID, nil, http.StatusOK)
	timeID := ""
	if arr := decodeArrRaw(raw); len(arr) > 0 {
		timeID = jstr(arr[0], "id")
	}
	if code == 200 && timeID == "" {
		fail("time entry id missing: %s", trunc(raw, 200))
	}
	if timeID != "" {
		do("decide time entry", token, "POST", "/v1/time-entries/"+timeID+"/decide", map[string]any{"approve": true}, http.StatusOK)
	}

	// Shift and shift list.
	do("add shift", token, "POST", "/v1/shifts", map[string]any{
		"employee_id": empID, "work_date": "2026-12-28", "kind": "day", "hours": "8",
	}, http.StatusCreated)
	list("shifts", "/v1/shifts?employee_id="+empID, "employee_id", empID)

	// Shift request, list, decide.
	code, req, raw := do("create shift request", token, "POST", "/v1/shift-requests", map[string]any{
		"kind": "drop", "from_employee": empID, "work_date": "2026-12-28", "shift_kind": "day",
	}, http.StatusCreated)
	reqID := jstr(req, "id")
	if code == 201 && reqID == "" {
		fail("shift request id missing: %s", trunc(raw, 160))
	}
	list("shift requests", "/v1/shift-requests", "id", reqID)
	if reqID != "" {
		do("decide shift request", adminToken, "POST", "/v1/shift-requests/"+reqID+"/decide", map[string]any{
			"action": "approve", "note": "approved by audit",
		}, http.StatusOK)
	}

	// Shift template and rotation publish.
	do("create shift template", token, "POST", "/v1/shift-templates", map[string]any{
		"code": "DAY8", "name": "Day 8h", "kind": "day", "hours": "8",
	}, http.StatusOK)
	code, rot, raw := do("publish rotation", token, "POST", "/v1/shift-rotations/publish", map[string]any{
		"employee_id": empID, "template_code": "DAY8", "start_date": "2026-02-10",
		"end_date": "2026-02-14", "repeat_days": 1,
	}, http.StatusOK)
			if code == 200 && jnum(rot, "shifts_added") == 0 {
		fail("rotation created no shifts: %s", trunc(raw, 200))
	}

	if len(failures) > 0 {
		return fmt.Errorf("%d HR core checks failed", len(failures))
	}
	return nil
}
