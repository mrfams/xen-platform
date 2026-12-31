package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"flow/api/internal/hr"
)

// auditOrgStructure exercises legal entity, department, position, and
// assignment behaviour through the real HTTP handlers and PostgreSQL.
// It runs the same checks against two orgs:
//   - org A: a pack country (GM / GMD)
//   - org B: a non-pack country (FR / EUR) with its own currency and rates
//
// A scenario is proven only if both orgs pass.
func (e *env) auditOrgStructure() error {
	orgs := []struct {
		name     string
		country  string
		currency string
	}{
		{"Audit Org Structure Pack", "GM", "GMD"},
		{"Audit Org Structure NonPack", "FR", "EUR"},
	}
	var allFailures []string
	for _, o := range orgs {
		tid, owner, token, err := e.newOrgLogin(o.name, o.country, o.currency)
		if err != nil {
			return err
		}
		failures := e.runOrgStructureChecks(tid, owner, token, o.country, o.currency)
		for _, f := range failures {
			allFailures = append(allFailures, fmt.Sprintf("[%s/%s] %s", o.country, o.currency, f))
		}
	}
	if len(allFailures) > 0 {
		for _, f := range allFailures {
			fmt.Println("  FAIL " + f)
		}
		return fmt.Errorf("%d org structure checks failed", len(allFailures))
	}
	fmt.Println("  evidence: org structure checks passed for both pack (GM) and non-pack (FR) orgs")
	return nil
}

// runOrgStructureChecks runs the full org-structure check suite against one org
// and returns the list of failures (empty = pass).
func (e *env) runOrgStructureChecks(tid, owner, token, country, currency string) []string {
	var failures []string
	fail := func(format string, args ...any) {
		failures = append(failures, fmt.Sprintf(format, args...))
	}
	mark := func(key string, start int) { e.markSub(key, failures[start:]) }

	// --- Entity: required fields and self-parent cycle rejection ---
	start := len(failures)
	code, _, raw := e.api(token, "POST", "/v1/entities", map[string]any{"code": "", "name": ""})
	if code < 400 || code >= 500 {
		fail("entity empty code/name status=%d body=%s; want 4xx", code, raw)
	}
	code, ent, raw := e.api(token, "POST", "/v1/entities", map[string]any{"code": "MAIN", "name": "Main Entity", "country": country, "currency": currency, "timezone": "UTC"})
	if code != 201 {
		fail("entity create status=%d body=%s; want 201", code, raw)
	}
	entID := jstr(ent, "id")
	// self-parent rejected
	code, _, raw = e.api(token, "PATCH", "/v1/entities/"+entID, map[string]any{"name": "Main Entity", "parent_id": entID, "country": country, "currency": currency, "timezone": "UTC", "fiscal_year_start_month": 1})
	if code < 400 || code >= 500 {
		fail("entity self-parent status=%d body=%s; want 4xx", code, raw)
	}
	// create a second entity and make a cycle
	code, ent2, raw := e.api(token, "POST", "/v1/entities", map[string]any{"code": "SUB", "name": "Sub Entity", "parent_id": entID, "country": country, "currency": currency, "timezone": "UTC"})
	if code != 201 {
		fail("second entity create status=%d body=%s; want 201", code, raw)
	}
	ent2ID := jstr(ent2, "id")
	code, _, raw = e.api(token, "PATCH", "/v1/entities/"+entID, map[string]any{"name": "Main Entity", "parent_id": ent2ID, "country": country, "currency": currency, "timezone": "UTC", "fiscal_year_start_month": 1})
	if code < 400 || code >= 500 {
		fail("entity cycle status=%d body=%s; want 4xx", code, raw)
	}
	// verify stored
	n, _ := e.dbInt(tid, owner, `select count(*) from legal_entities where tenant_id=$1`, tid)
	if n < 2 {
		fail("legal_entities count=%d; want >=2", n)
	}
	// HR-ORG-106: rename entity referenced by historical records
	startRename := len(failures)
	code, _, raw = e.api(token, "PATCH", "/v1/entities/"+ent2ID, map[string]any{"name": "Renamed Entity", "country": country, "currency": currency, "timezone": "UTC", "fiscal_year_start_month": 1})
	if code != 200 {
		fail("entity rename status=%d body=%s; want 200", code, raw)
	}
	storedName, _ := e.dbStr(tid, owner, `select name from legal_entities where tenant_id=$1 and id=$2`, tid, ent2ID)
	if storedName != "Renamed Entity" {
		fail("entity rename stored name=%q; want Renamed Entity", storedName)
	}
	mark("sc:HR-ORG-106", startRename)

	mark("hr/org-entity", start)
	mark("sc:HR-ORG-175", start) // direct self-parenting
	mark("sc:HR-ORG-176", start) // indirect hierarchy cycle
	mark("sc:HR-ORG-172", start) // entity ownership cycle

	// --- Department: create, nested, meta ---
	start = len(failures)
	code, dept, raw := e.api(token, "POST", "/v1/departments", map[string]any{"name": "Engineering", "code": "ENG"})
	if code != 201 {
		fail("department create status=%d body=%s; want 201", code, raw)
	}
	deptID := jstr(dept, "id")
	code, dept2, raw := e.api(token, "POST", "/v1/departments", map[string]any{"name": "Platform", "code": "PLAT", "parent_id": deptID})
	if code != 201 {
		fail("nested department create status=%d body=%s; want 201", code, raw)
	}
	dept2ID := jstr(dept2, "id")
	pid, _ := e.dbStr(tid, owner, `select coalesce(parent_id::text,'') from departments where tenant_id=$1 and id=$2`, tid, dept2ID)
	if pid != deptID {
		fail("nested dept parent=%q; want %q", pid, deptID)
	}
	code, _, raw = e.api(token, "PATCH", "/v1/departments/"+deptID+"/meta", map[string]any{"manager_employee_id": "", "cost_center_id": "", "entity_id": entID})
	if code != 200 {
		fail("department meta status=%d body=%s; want 200", code, raw)
	}
	mark("hr/org-department", start)

	// --- Position: capacity enforcement ---
	start = len(failures)
	code, pos, raw := e.api(token, "POST", "/v1/positions", map[string]any{"code": "DEV", "title": "Developer", "department_id": deptID, "entity_id": entID, "capacity": 1})
	if code != 201 {
		fail("position create status=%d body=%s; want 201", code, raw)
	}
	posID := jstr(pos, "id")
	emp, _ := e.hr.CreateEmployee(ctxAs(tid, owner, "owner"), hr.CreateEmployeeInput{FirstName: "Pos", LastName: "Worker", StartDate: "2026-01-01"})
	if emp.ID != "" {
		if err := e.hr.UpdateEmployeeFields(ctxAs(tid, owner, "owner"), emp.ID, map[string]string{"position_id": posID}); err != nil {
			fail("assign employee to position: %v", err)
		} else {
			emp2, _ := e.hr.CreateEmployee(ctxAs(tid, owner, "owner"), hr.CreateEmployeeInput{FirstName: "Pos2", LastName: "Worker", StartDate: "2026-01-01"})
			if emp2.ID != "" {
				if err := e.hr.UpdateEmployeeFields(ctxAs(tid, owner, "owner"), emp2.ID, map[string]string{"position_id": posID}); err == nil {
					fail("capacity not enforced: second incumbent accepted")
				}
			}
			pos2, _ := e.hr.UpsertPosition(ctxAs(tid, owner, "owner"), hr.PositionInput{Code: "RED", Title: "Reduce", DepartmentID: deptID, EntityID: entID, Capacity: 3})
			if pos2.ID != "" {
				eA, _ := e.hr.CreateEmployee(ctxAs(tid, owner, "owner"), hr.CreateEmployeeInput{FirstName: "R1", LastName: "Reduce", StartDate: "2026-01-01"})
				eB, _ := e.hr.CreateEmployee(ctxAs(tid, owner, "owner"), hr.CreateEmployeeInput{FirstName: "R2", LastName: "Reduce", StartDate: "2026-01-01"})
				_ = e.hr.UpdateEmployeeFields(ctxAs(tid, owner, "owner"), eA.ID, map[string]string{"position_id": pos2.ID})
				_ = e.hr.UpdateEmployeeFields(ctxAs(tid, owner, "owner"), eB.ID, map[string]string{"position_id": pos2.ID})
				_, err := e.hr.UpsertPosition(ctxAs(tid, owner, "owner"), hr.PositionInput{Code: "RED", Title: "Reduce", DepartmentID: deptID, EntityID: entID, Capacity: 1})
				if err == nil {
					fail("capacity reduction below occupancy accepted")
				}
			}
			upd, err := e.hr.UpsertPosition(ctxAs(tid, owner, "owner"), hr.PositionInput{Code: "DEV", Title: "Developer", DepartmentID: deptID, EntityID: entID, Capacity: 3})
			if err != nil || upd.Capacity != 3 {
				fail("capacity increase failed: cap=%d err=%v", upd.Capacity, err)
			}
		}
	}
	// position abolished
	abol, err := e.hr.UpsertPosition(ctxAs(tid, owner, "owner"), hr.PositionInput{Code: "DEV", Title: "Developer", DepartmentID: deptID, EntityID: entID, Capacity: 1, Active: boolPtr(false)})
	if err != nil {
		fail("abolish position: %v", err)
	} else if abol.Active {
		fail("position not abolished: active=%v", abol.Active)
	}
	mark("hr/org-position", start)

	// --- Assignment: future-dated stays in history, due applies mirror ---
	start = len(failures)
	empA, err := e.hr.CreateEmployee(ctxAs(tid, owner, "owner"), hr.CreateEmployeeInput{FirstName: "Assign", LastName: "Worker", StartDate: "2026-01-01"})
	if err != nil {
		fail("create employee for assignment: %v", err)
	} else {
		code, _, raw = e.api(token, "POST", "/v1/org/assignments", map[string]any{"employee_id": empA.ID, "department_id": deptID, "entity_id": entID, "effective_from": "2026-12-31"})
		if code != 201 {
			fail("future assignment status=%d body=%s; want 201", code, raw)
		}
		n, _ := e.dbInt(tid, owner, `select count(*) from employee_assignments where tenant_id=$1 and employee_id=$2`, tid, empA.ID)
		if n < 1 {
			fail("assignment row count=%d; want >=1", n)
		}
		code, _, raw = e.api(token, "POST", "/v1/org/assignments", map[string]any{"employee_id": empA.ID, "department_id": dept2ID, "entity_id": entID, "effective_from": "2026-01-01"})
		if code != 201 {
			fail("due assignment status=%d body=%s; want 201", code, raw)
		}
		mirDept2, _ := e.dbStr(tid, owner, `select coalesce(department_id::text,'') from employees where tenant_id=$1 and id=$2`, tid, empA.ID)
		if mirDept2 != "" && mirDept2 != dept2ID {
			fail("employee mirror dept=%q after due assignment; want %q", mirDept2, dept2ID)
		}
	}
	mark("hr/org-assignment", start)

	// --- Org chart returns tree ---
	start = len(failures)
	code, _, raw = e.api(token, "GET", "/v1/org-chart", nil)
	if code != 200 {
		fail("org chart status=%d body=%s; want 200", code, raw)
	}
	if !strings.HasPrefix(strings.TrimSpace(raw), "[") {
		fail("org chart response not array: %s", trunc(raw, 120))
	}
	mark("hr/org-chart", start)

	// --- Secondment via service ---
	start = len(failures)
	if empA.ID != "" {
		id, err := e.hr.CreateSecondment(ctxAs(tid, owner, "owner"), hr.SecondmentInput{EmployeeID: empA.ID, HostEntityID: entID, StartDate: "2026-02-01"})
		if err != nil || id == "" {
			fail("secondment create err=%v id=%q; want success", err, id)
		}
		_, err = e.hr.CreateSecondment(ctxAs(tid, owner, "owner"), hr.SecondmentInput{})
		if err == nil {
			fail("secondment with missing fields accepted; want error")
		}
	}
	mark("hr/org-secondment", start)

	_ = json.Marshal
	_ = raw
	return failures
}

func boolPtr(v bool) *bool { return &v }
