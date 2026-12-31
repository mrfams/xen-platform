package main

import (
	"fmt"
	"net/http"

	"flow/api/internal/hr"
)

func (e *env) auditContracts() error {
	tid, owner, token, err := e.newOrgLogin("Audit Contracts", "GM", "GMD")
	if err != nil {
		return err
	}
	if err := e.hr.EnsureFoundationDefaults(ctxAs(tid, owner, "owner")); err != nil {
		return fmt.Errorf("ensure defaults: %w", err)
	}
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}
	mark := func(key string, start int) { e.markSub(key, failures[start:]) }

	// employee
	emp, err := e.hr.CreateEmployee(ctxAs(tid, owner, "owner"), hr.CreateEmployeeInput{FirstName: "Contract", LastName: "Worker", StartDate: "2026-01-01"})
	if err != nil {
		return fmt.Errorf("create employee: %w", err)
	}

	// --- validation ---
	start := len(failures)
	code, _, raw := e.api(token, "POST", "/v1/contracts", map[string]any{})
	if code < 400 || code >= 500 {
		fail("contract create empty status=%d body=%s; want 4xx", code, raw)
	}
	code, _, raw = e.api(token, "POST", "/v1/contracts", map[string]any{"employee_id": emp.ID, "contract_type_code": "permanent", "start_date": "2026-01-01", "end_date": "2025-12-31"})
	if code < 400 || code >= 500 {
		fail("contract end before start status=%d body=%s; want 4xx", code, raw)
	}
	code, _, raw = e.api(token, "POST", "/v1/contracts", map[string]any{"employee_id": emp.ID, "contract_type_code": "permanent", "start_date": "2026-01-01", "notice_days": -5})
	if code < 400 || code >= 500 {
		fail("contract negative notice status=%d body=%s; want 4xx", code, raw)
	}
	mark("hr/contract-validate", start)

	// --- create ---
	start = len(failures)
	code, c, raw := e.api(token, "POST", "/v1/contracts", map[string]any{"employee_id": emp.ID, "contract_type_code": "permanent", "title": "Initial", "start_date": "2026-01-01", "end_date": "2026-12-31", "notice_days": 30, "activate": true, "reference": "REF-1"})
	if code != http.StatusCreated {
		fail("contract create status=%d body=%s; want 201", code, raw)
	}
	cid := jstr(c, "id")
	if jstr(c, "status") != "active" {
		fail("contract status=%q; want active", jstr(c, "status"))
	}
	// duplicate reference rejected
	code, _, raw = e.api(token, "POST", "/v1/contracts", map[string]any{"employee_id": emp.ID, "contract_type_code": "permanent", "start_date": "2027-01-01", "reference": "REF-1"})
	if code < 400 || code >= 500 {
		fail("duplicate reference status=%d body=%s; want 4xx", code, raw)
	}
	// overlapping active rejected
	code, _, raw = e.api(token, "POST", "/v1/contracts", map[string]any{"employee_id": emp.ID, "contract_type_code": "permanent", "start_date": "2026-06-01", "activate": true})
	if code < 400 || code >= 500 {
		fail("overlapping active status=%d body=%s; want 4xx", code, raw)
	}
	// stored row
	n, _ := e.dbInt(tid, owner, `select count(*) from contracts where tenant_id=$1 and employee_id=$2::uuid`, tid, emp.ID)
	if n < 1 {
		fail("contracts count=%d; want >=1", n)
	}
	mark("hr/contract-create", start)

	// --- amend + decide (reject) ---
	start = len(failures)
	code, amd, raw := e.api(token, "POST", "/v1/contracts/"+cid+"/amend", map[string]any{"effective_from": "2026-06-01", "summary": "title change", "changes": map[string]any{"title": "Amended"}})
	if code != http.StatusCreated {
		fail("amend status=%d body=%s; want 201", code, raw)
	}
	aid := jstr(amd, "id")
	if jstr(amd, "status") != "pending" {
		fail("amendment status=%q; want pending", jstr(amd, "status"))
	}
	// empty changes rejected
	code, _, raw = e.api(token, "POST", "/v1/contracts/"+cid+"/amend", map[string]any{"effective_from": "2026-06-01", "changes": map[string]any{}})
	if code < 400 || code >= 500 {
		fail("amend empty changes status=%d body=%s; want 4xx", code, raw)
	}
	// reject amendment
	code, _, raw = e.api(token, "POST", "/v1/contract-amendments/"+aid+"/decide", map[string]any{"approve": false, "reason": "no"})
	if code != http.StatusOK {
		fail("decide reject status=%d body=%s; want 200", code, raw)
	}
	// double decide rejected
	code, _, raw = e.api(token, "POST", "/v1/contract-amendments/"+aid+"/decide", map[string]any{"approve": true})
	if code < 400 || code >= 500 {
		fail("double decide status=%d body=%s; want 4xx", code, raw)
	}
	// contract title unchanged after reject
	got, _ := e.hr.GetContract(ctxAs(tid, owner, "owner"), cid)
	if got.Title != "Initial" {
		fail("contract title after reject=%q; want Initial", got.Title)
	}
	mark("hr/contract-amend-reject", start)

	// --- amend + approve (immediate apply) ---
	start = len(failures)
	code, amd, raw = e.api(token, "POST", "/v1/contracts/"+cid+"/amend", map[string]any{"effective_from": "2026-01-01", "changes": map[string]any{"title": "Amended"}})
	if code != http.StatusCreated {
		fail("amend2 status=%d body=%s; want 201", code, raw)
	}
	aid2 := jstr(amd, "id")
	code, _, raw = e.api(token, "POST", "/v1/contract-amendments/"+aid2+"/decide", map[string]any{"approve": true})
	if code != http.StatusOK {
		fail("decide approve status=%d body=%s; want 200", code, raw)
	}
	got, _ = e.hr.GetContract(ctxAs(tid, owner, "owner"), cid)
	if got.Title != "Amended" {
		fail("contract title after approve=%q; want Amended", got.Title)
	}
	mark("hr/contract-amend-approve", start)

	// --- amend future-dated (scheduled, not applied) ---
	start = len(failures)
	code, amd, raw = e.api(token, "POST", "/v1/contracts/"+cid+"/amend", map[string]any{"effective_from": "2027-01-01", "changes": map[string]any{"title": "Future"}})
	if code != http.StatusCreated {
		fail("amend future status=%d body=%s; want 201", code, raw)
	}
	aid3 := jstr(amd, "id")
	code, _, raw = e.api(token, "POST", "/v1/contract-amendments/"+aid3+"/decide", map[string]any{"approve": true})
	if code != http.StatusOK {
		fail("decide future status=%d body=%s; want 200", code, raw)
	}
	got, _ = e.hr.GetContract(ctxAs(tid, owner, "owner"), cid)
	if got.Title != "Amended" {
		fail("contract title after future approve=%q; want Amended (unchanged)", got.Title)
	}
	// amendment status approved (via db)
	st, _ := e.dbStr(tid, owner, `select status from contract_amendments where tenant_id=$1 and id=$2::uuid`, tid, aid3)
	if st != "approved" {
		fail("future amendment status=%q; want approved", st)
	}
	mark("hr/contract-amend-schedule", start)

	// --- renew ---
	start = len(failures)
	var ren map[string]any
	code, ren, raw = e.api(token, "POST", "/v1/contracts/"+cid+"/renew", map[string]any{"start_date": "2027-01-01", "end_date": "2027-12-31", "activate": true})
	if code != http.StatusCreated {
		fail("renew status=%d body=%s; want 201", code, raw)
	}
	if jstr(ren, "supersedes_id") != cid {
		fail("renew supersedes=%q; want %q", jstr(ren, "supersedes_id"), cid)
	}
	// old contract marked renewed
	old, _ := e.hr.GetContract(ctxAs(tid, owner, "owner"), cid)
	if old.Status != "renewed" {
		fail("old contract status=%q; want renewed", old.Status)
	}
	// renew without start_date rejected
	code, _, raw = e.api(token, "POST", "/v1/contracts/"+cid+"/renew", map[string]any{})
	if code < 400 || code >= 500 {
		fail("renew no start status=%d body=%s; want 4xx", code, raw)
	}
	mark("hr/contract-renew", start)

	// --- end ---
	start = len(failures)
	// end the renewed contract (ren id)
	rid := jstr(ren, "id")
	code, _, raw = e.api(token, "POST", "/v1/contracts/"+rid+"/end", map[string]any{"end_date": "2027-06-30", "reason": "done"})
	if code != http.StatusOK {
		fail("end status=%d body=%s; want 200", code, raw)
	}
	ended, _ := e.hr.GetContract(ctxAs(tid, owner, "owner"), rid)
	if ended.Status != "terminated" {
		fail("ended contract status=%q; want terminated", ended.Status)
	}
	// end with missing end_date rejected
	code, _, raw = e.api(token, "POST", "/v1/contracts/"+rid+"/end", map[string]any{"reason": "x"})
	if code < 400 || code >= 500 {
		fail("end missing date status=%d body=%s; want 4xx", code, raw)
	}
	mark("hr/contract-end", start)

	fmt.Printf("  evidence: contracts lifecycle create/amend/decide/renew/end checks done\n")
	if len(failures) > 0 {
		return fmt.Errorf("%d contract checks failed", len(failures))
	}
	return nil
}
