package main

import (
	"fmt"
	"net/http"
)

// auditHRAdmin covers the HR administration routes: foundation defaults,
// contract types, arrangements, classifications, effective-dated changes,
// onboarding, profile changes, documents, offboarding, HR cases and custom
// records, time rules, attendance rules and flex balances.

func (e *env) auditHRAdmin() error {
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}

	tid, owner, token, err := e.newOrgLogin("HR Admin", "GM", "GMD")
	if err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return fmt.Errorf("install pack: %w", err)
	}
	_, _, adminToken, err := e.addMember(tid, "admin", "HR Boss")
	if err != nil {
		return fmt.Errorf("admin: %w", err)
	}
	_, _, memberToken, err := e.addMember(tid, "member", "HR Member")
	if err != nil {
		return fmt.Errorf("member: %w", err)
	}
	code, empID, raw := e.journeyCreateEmployee(token, "Hr", "Admin", "2026-01-01")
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

	// Foundation defaults and three small reference tables.
	do("foundation defaults", token, "POST", "/v1/foundation/defaults", map[string]any{}, http.StatusOK)
	do("create contract type", token, "POST", "/v1/contract-types", map[string]any{
		"code": "AUD", "name": "Audit Contract", "kind": "permanent", "is_custom": true, "active": true,
	}, http.StatusOK)
	list("contract types", "/v1/contract-types", "code", "AUD")
	do("create arrangement", token, "POST", "/v1/arrangements", map[string]any{
		"code": "HYB", "name": "Hybrid", "kind": "hybrid", "hours_per_week_hundredths": 3750, "days_per_week": 4, "active": true,
	}, http.StatusOK)
	list("arrangements", "/v1/arrangements", "code", "HYB")
	do("create classification", token, "POST", "/v1/classifications", map[string]any{
		"code": "AUDC", "name": "Audit Worker", "is_employee": true, "active": true,
	}, http.StatusOK)
	list("classifications", "/v1/classifications", "code", "AUDC")

	// Effective-dated change: propose, list, decide, apply due.
	code, chg, raw := do("propose change", token, "POST", "/v1/changes", map[string]any{
		"employee_id": empID, "kind": "job_title", "effective_from": "2026-06-01",
		"value": "Senior Auditor", "reason": "promotion",
	}, http.StatusCreated)
	chgID := jstr(chg, "id")
	if code == 201 && chgID == "" {
		fail("change id missing: %s", trunc(raw, 160))
	}
	list("changes", "/v1/changes?employee_id="+empID, "id", chgID)
	if chgID != "" {
		do("decide change", adminToken, "POST", "/v1/changes/"+chgID+"/decide", map[string]any{
			"approve": true, "reason": "approved",
		}, http.StatusOK)
	}
	do("apply due changes", token, "POST", "/v1/changes/apply-due", map[string]any{"as_of": "2026-12-31"}, http.StatusOK)

	// Onboarding step.
	do("onboarding step", token, "POST", "/v1/onboarding-steps", map[string]any{
		"employee_id": empID, "step_key": "laptop", "label": "Laptop issued",
		"due_date": "2026-01-05", "status": "done", "note": "issued",
	}, http.StatusCreated)
	list("onboarding", "/v1/onboarding-steps?employee_id="+empID, "employee_id", empID)

	// Give the member the people.manage permission so a request stays pending.
	_ = e.execAs(tid, owner, `
		insert into role_permissions (tenant_id, role_key, permission)
		select $1,'member','people.manage'
		where not exists (select 1 from role_permissions where tenant_id=$1 and role_key='member' and permission='people.manage')`, tid)

	// Profile change: create, list, decide.
	code, pc, raw := do("profile change", memberToken, "POST", "/v1/profile-changes", map[string]any{
		"employee_id": empID, "field": "job_title", "new_value": "Lead Auditor",
	}, http.StatusCreated)
	pcID := jstr(pc, "id")
	if code == 201 && pcID == "" {
		fail("profile change id missing: %s", trunc(raw, 160))
	}
	list("profile changes", "/v1/profile-changes?employee_id="+empID, "id", pcID)
	if pcID != "" {
		do("decide profile change", adminToken, "POST", "/v1/profile-changes/"+pcID+"/decide", map[string]any{"approve": true}, http.StatusOK)
	}

	// Document: create, list, version, esign.
	code, doc, raw := do("create document", token, "POST", "/v1/employees/"+empID+"/documents", map[string]any{
		"doc_type": "passport", "title": "Passport", "issuer": "Gambia",
		"issue_date": "2025-01-01", "expiry_date": "2030-01-01", "reference": "P123",
	}, http.StatusCreated)
	docID := jstr(doc, "id")
	if code == 201 && docID == "" {
		fail("document id missing: %s", trunc(raw, 160))
	}
	list("documents", "/v1/documents?employee_id="+empID, "id", docID)
	if docID != "" {
		do("document version", token, "POST", "/v1/documents/"+docID+"/versions", map[string]any{
			"expiry_date": "2031-01-01",
		}, http.StatusCreated)
		do("document esign", token, "PATCH", "/v1/documents/"+docID+"/esign", map[string]any{
			"esign_status": "signed",
		}, http.StatusOK)
	}

	// Offboarding: start, list, get, task done/waive, complete.
	code, off, raw := do("start offboarding", token, "POST", "/v1/offboarding", map[string]any{
		"employee_id": empID, "last_working_day": "2026-12-31", "reason": "resignation", "note": "audit",
	}, http.StatusCreated)
	offID := jstr(off, "id")
	if code == 201 && offID == "" {
		fail("offboarding id missing: %s", trunc(raw, 160))
	}
	list("offboarding", "/v1/offboarding?employee_id="+empID, "id", offID)
	if offID != "" {
		code, got, raw := do("get offboarding", token, "GET", "/v1/offboarding/"+offID, nil, http.StatusOK)
		if code == 200 {
			tasks := decodeArrFrom(got["tasks"])
			if len(tasks) == 0 {
				fail("offboarding tasks empty: %s", trunc(raw, 200))
			}
			for i, t := range tasks {
				if i == 0 {
					do("offboarding task done", adminToken, "POST", "/v1/offboarding-tasks/"+jstr(t, "id")+"/done", map[string]any{"note": "done"}, http.StatusOK)
				} else {
					do("offboarding task waive", adminToken, "POST", "/v1/offboarding-tasks/"+jstr(t, "id")+"/waive", map[string]any{"reason": "not needed"}, http.StatusOK)
				}
			}
			do("complete offboarding", adminToken, "POST", "/v1/offboarding/"+offID+"/complete", map[string]any{}, http.StatusOK)
			// Cancel path on a second employee.
			_, emp2, _ := e.journeyCreateEmployee(token, "Leave", "Later", "2026-01-01")
			code, off2, _ := do("start offboarding to cancel", token, "POST", "/v1/offboarding", map[string]any{
				"employee_id": emp2, "last_working_day": "2027-01-31", "reason": "other",
			}, http.StatusCreated)
			if id := jstr(off2, "id"); code == 201 && id != "" {
				do("cancel offboarding", token, "POST", "/v1/offboarding/"+id+"/cancel", map[string]any{"reason": "changed plan"}, http.StatusOK)
			}
		}
	}

	// HR case: create, list, get, event, close, access log.
	code, cs, raw := do("create hr case", token, "POST", "/v1/hr-cases", map[string]any{
		"kind": "grievance", "title": "Audit grievance", "detail": "test", "employee_id": empID,
		"priority": "normal",
	}, http.StatusCreated)
	caseID := jstr(cs, "id")
	if code == 201 && caseID == "" {
		fail("case id missing: %s", trunc(raw, 160))
	}
	list("hr cases", "/v1/hr-cases?status=open", "id", caseID)
	if caseID != "" {
		do("get hr case", token, "GET", "/v1/hr-cases/"+caseID, nil, http.StatusOK)
		do("hr case event", token, "POST", "/v1/hr-cases/"+caseID+"/events", map[string]any{
			"kind": "note", "body": "first review",
		}, http.StatusOK)
		do("close hr case", token, "POST", "/v1/hr-cases/"+caseID+"/close", map[string]any{
			"outcome": "resolved", "note": "closed",
		}, http.StatusOK)
		do("case access log", token, "GET", "/v1/hr-case-access-log?case_id="+caseID, nil, http.StatusOK)
	}

	// Custom record type and record: create, list, submit, decide.
	code, typ, raw := do("custom type", adminToken, "POST", "/v1/hr-custom-record-types", map[string]any{
		"code": "AUDDOC", "name": "Audit Doc",
		"fields":         []map[string]any{{"key": "amount", "label": "Amount", "type": "number", "required": true}},
		"approval_chain": []string{"manager"},
	}, http.StatusCreated)
	typeID := jstr(typ, "id")
	if code == 201 && typeID == "" {
		fail("custom type id missing: %s", trunc(raw, 160))
	}
	list("custom types", "/v1/hr-custom-record-types", "code", "AUDDOC")
	code, rec, raw := do("custom record", adminToken, "POST", "/v1/hr-custom-records", map[string]any{
		"type_code": "AUDDOC", "employee_id": empID, "title": "Audit record",
		"data": map[string]any{"amount": 100},
	}, http.StatusCreated)
	recID := jstr(rec, "id")
	if code == 201 && recID == "" {
		fail("custom record id missing: %s", trunc(raw, 160))
	}
	list("custom records", "/v1/hr-custom-records?type_code=AUDDOC", "id", recID)
	if recID != "" {
		do("submit custom record", adminToken, "POST", "/v1/hr-custom-records/"+recID+"/submit", map[string]any{}, http.StatusOK)
		do("decide custom record", token, "POST", "/v1/hr-custom-records/"+recID+"/decide", map[string]any{
			"approve": true, "note": "ok",
		}, http.StatusOK)
	}

	// Time rules, attendance rules and flex balance.
	do("create time rule", adminToken, "POST", "/v1/time-rules", map[string]any{
		"code": "STD8", "name": "Standard 8h", "overtime_after_daily_hundredths": 800,
		"round_to_minutes": 15, "active": true,
	}, http.StatusOK)
	list("time rules", "/v1/time-rules", "code", "STD8")
	do("attendance rule", token, "POST", "/v1/attendance-rules", map[string]any{
		"code": "LATE", "grace_minutes": 10, "deduct_bps": 0,
	}, http.StatusOK)
	do("flex entry", token, "POST", "/v1/flex-entries", map[string]any{
		"employee_id": empID, "entry_date": "2026-02-02", "minutes": 120, "source": "overtime",
	}, http.StatusCreated)
	code, bal, raw := do("flex balance", token, "GET", "/v1/flex-balance?employee_id="+empID, nil, http.StatusOK)
	if code == 200 && jnum(bal, "balance_minutes") != 120 {
		fail("flex balance wrong: %s", trunc(raw, 200))
	}

	if len(failures) > 0 {
		return fmt.Errorf("%d HR admin checks failed", len(failures))
	}
	return nil
}
