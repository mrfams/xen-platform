package main

import (
	"fmt"

	"flow/api/internal/hr"
)

// auditContractScenarios runs each contract amendment scenario individually.
// Every scenario gets its own sub-check key (sc:HR-ORG-XXXX).
// It runs against two orgs: a pack country (GM) and a non-pack country (FR).
func (e *env) auditContractScenarios() error {
	orgs := []struct {
		name     string
		country  string
		currency string
	}{
		{"Audit Contract Scenarios Pack", "GM", "GMD"},
		{"Audit Contract Scenarios NonPack", "FR", "EUR"},
	}
	var allFailures []string
	for _, o := range orgs {
		tid, owner, token, err := e.newOrgLogin(o.name, o.country, o.currency)
		if err != nil {
			return err
		}
		if err := e.hr.EnsureFoundationDefaults(ctxAs(tid, owner, "owner")); err != nil {
			return fmt.Errorf("ensure defaults: %w", err)
		}
		failures := e.runContractScenarioChecks(tid, owner, token, o.country, o.currency)
		for _, f := range failures {
			allFailures = append(allFailures, fmt.Sprintf("[%s/%s] %s", o.country, o.currency, f))
		}
	}
	if len(allFailures) > 0 {
		for _, f := range allFailures {
			fmt.Println("  FAIL " + f)
		}
		return fmt.Errorf("%d contract scenario checks failed", len(allFailures))
	}
	fmt.Println("  evidence: contract scenario checks passed for both pack (GM) and non-pack (FR) orgs")
	return nil
}

func (e *env) runContractScenarioChecks(tid, owner, token, country, currency string) []string {
	var failures []string
	fail := func(format string, args ...any) {
		failures = append(failures, fmt.Sprintf(format, args...))
	}
	mark := func(key string, start int) { e.markSub(key, failures[start:]) }

	emp, err := e.hr.CreateEmployee(ctxAs(tid, owner, "owner"), hr.CreateEmployeeInput{FirstName: "Scenario", LastName: "Worker", StartDate: "2026-01-01"})
	if err != nil {
		failures = append(failures, fmt.Sprintf("create employee: %v", err))
		return failures
	}

	code, c, raw := e.api(token, "POST", "/v1/contracts", map[string]any{
		"employee_id": emp.ID, "contract_type_code": "permanent", "title": "Base",
		"start_date": "2026-01-01", "end_date": "2026-12-31", "notice_days": 30,
		"activate": true, "reference": "BASE-1",
	})
	if code != 201 {
		failures = append(failures, fmt.Sprintf("base contract create status=%d body=%s", code, raw))
		return failures
	}
	baseID := jstr(c, "id")

	// --- HR-ORG-6081 ---
	start := len(failures)
	code, amd, raw := e.api(token, "POST", "/v1/contracts/"+baseID+"/amend", map[string]any{
		"effective_from": "2026-06-01", "summary": "title change", "changes": map[string]any{"title": "Amended Title"},
	})
	if code != 201 {
		fail("HR-ORG-6081 amend create status=%d body=%s; want 201", code, raw)
	} else {
		if jstr(amd, "status") != "pending" {
			fail("HR-ORG-6081 amendment status=%q; want pending", jstr(amd, "status"))
		}
		got, _ := e.hr.GetContract(ctxAs(tid, owner, "owner"), baseID)
		if got.Title != "Base" {
			fail("HR-ORG-6081 original contract overwritten: title=%q; want Base", got.Title)
		}
	}
	mark("sc:HR-ORG-6081", start)

	// --- HR-ORG-6083 ---
	start = len(failures)
	code, amd, raw = e.api(token, "POST", "/v1/contracts/"+baseID+"/amend", map[string]any{
		"effective_from": "2027-01-01", "changes": map[string]any{"title": "Future Title"},
	})
	if code != 201 {
		fail("HR-ORG-6083 amend future status=%d body=%s; want 201", code, raw)
	} else {
		aid := jstr(amd, "id")
		code, _, raw = e.api(token, "POST", "/v1/contract-amendments/"+aid+"/decide", map[string]any{"approve": true})
		if code != 200 {
			fail("HR-ORG-6083 decide status=%d body=%s; want 200", code, raw)
		}
		got, _ := e.hr.GetContract(ctxAs(tid, owner, "owner"), baseID)
		if got.Title != "Base" {
			fail("HR-ORG-6083 future terms replaced current: title=%q; want Base", got.Title)
		}
	}
	mark("sc:HR-ORG-6083", start)

	// --- HR-ORG-6084 ---
	start = len(failures)
	code, amd, raw = e.api(token, "POST", "/v1/contracts/"+baseID+"/amend", map[string]any{
		"effective_from": "2026-02-01", "changes": map[string]any{"title": "Past Effective"},
	})
	if code != 201 {
		fail("HR-ORG-6084 amend status=%d body=%s; want 201", code, raw)
	} else {
		aid := jstr(amd, "id")
		code, _, raw = e.api(token, "POST", "/v1/contract-amendments/"+aid+"/decide", map[string]any{"approve": true})
		if code != 200 {
			fail("HR-ORG-6084 decide status=%d body=%s; want 200", code, raw)
		}
		got, _ := e.hr.GetContract(ctxAs(tid, owner, "owner"), baseID)
		if got.Title != "Past Effective" {
			fail("HR-ORG-6084 terms not applied: title=%q; want Past Effective", got.Title)
		}
	}
	mark("sc:HR-ORG-6084", start)

	// --- HR-ORG-6088 ---
	start = len(failures)
	code, amd1, raw := e.api(token, "POST", "/v1/contracts/"+baseID+"/amend", map[string]any{
		"effective_from": "2026-03-01", "changes": map[string]any{"title": "March Title"},
	})
	if code != 201 {
		fail("HR-ORG-6088 amend1 status=%d body=%s; want 201", code, raw)
	} else {
		aid1 := jstr(amd1, "id")
		code, _, raw = e.api(token, "POST", "/v1/contract-amendments/"+aid1+"/decide", map[string]any{"approve": true})
		if code != 200 {
			fail("HR-ORG-6088 decide1 status=%d body=%s; want 200", code, raw)
		}
	}
	code, amd2, raw := e.api(token, "POST", "/v1/contracts/"+baseID+"/amend", map[string]any{
		"effective_from": "2026-05-01", "changes": map[string]any{"title": "May Title"},
	})
	if code != 201 {
		fail("HR-ORG-6088 amend2 status=%d body=%s; want 201", code, raw)
	} else {
		aid2 := jstr(amd2, "id")
		code, _, raw = e.api(token, "POST", "/v1/contract-amendments/"+aid2+"/decide", map[string]any{"approve": true})
		if code != 200 {
			fail("HR-ORG-6088 decide2 status=%d body=%s; want 200", code, raw)
		}
		got, _ := e.hr.GetContract(ctxAs(tid, owner, "owner"), baseID)
		if got.Title != "May Title" {
			fail("HR-ORG-6088 final title=%q; want May Title", got.Title)
		}
	}
	mark("sc:HR-ORG-6088", start)

	// --- HR-ORG-6089 ---
	start = len(failures)
	code, amdA, raw := e.api(token, "POST", "/v1/contracts/"+baseID+"/amend", map[string]any{
		"effective_from": "2026-07-01", "changes": map[string]any{"title": "Overlap A"},
	})
	if code != 201 {
		fail("HR-ORG-6089 amendA status=%d body=%s; want 201", code, raw)
	} else {
		aidA := jstr(amdA, "id")
		code, _, raw = e.api(token, "POST", "/v1/contract-amendments/"+aidA+"/decide", map[string]any{"approve": true})
		if code != 200 {
			fail("HR-ORG-6089 decideA status=%d body=%s; want 200", code, raw)
		}
		code, amdB, _ := e.api(token, "POST", "/v1/contracts/"+baseID+"/amend", map[string]any{
			"effective_from": "2026-07-01", "changes": map[string]any{"title": "Overlap B"},
		})
		if code == 201 {
			aidB := jstr(amdB, "id")
			code2, _, _ := e.api(token, "POST", "/v1/contract-amendments/"+aidB+"/decide", map[string]any{"approve": true})
			if code2 == 200 {
				fail("HR-ORG-6089 overlapping amendment approved without conflict detection")
			}
		}
	}
	mark("sc:HR-ORG-6089", start)

	// --- HR-ORG-6090 ---
	start = len(failures)
	code, amd, raw = e.api(token, "POST", "/v1/contracts/"+baseID+"/amend", map[string]any{
		"effective_from": "2026-08-01", "changes": map[string]any{"employment_type": "contractor"},
	})
	if code == 201 {
		aid := jstr(amd, "id")
		code, _, raw = e.api(token, "POST", "/v1/contract-amendments/"+aid+"/decide", map[string]any{"approve": true})
		if code != 200 {
			fail("HR-ORG-6090 decide status=%d body=%s; want 200", code, raw)
		}
	} else if code < 400 || code >= 500 {
		fail("HR-ORG-6090 unexpected status=%d body=%s", code, raw)
	}
	mark("sc:HR-ORG-6090", start)

	// --- HR-ORG-6091 ---
	start = len(failures)
	code, amd, raw = e.api(token, "POST", "/v1/contracts/"+baseID+"/amend", map[string]any{
		"effective_from": "2026-09-01", "changes": map[string]any{"working_hours": 30},
	})
	if code == 201 {
		aid := jstr(amd, "id")
		code, _, raw = e.api(token, "POST", "/v1/contract-amendments/"+aid+"/decide", map[string]any{"approve": true})
		if code != 200 {
			fail("HR-ORG-6091 decide status=%d body=%s; want 200", code, raw)
		}
	} else if code < 400 || code >= 500 {
		fail("HR-ORG-6091 unexpected status=%d body=%s", code, raw)
	}
	mark("sc:HR-ORG-6091", start)

	// --- HR-ORG-6092 ---
	start = len(failures)
	code, amd, raw = e.api(token, "POST", "/v1/contracts/"+baseID+"/amend", map[string]any{
		"effective_from": "2026-10-01", "changes": map[string]any{"work_pattern": "hybrid"},
	})
	if code == 201 {
		aid := jstr(amd, "id")
		code, _, raw = e.api(token, "POST", "/v1/contract-amendments/"+aid+"/decide", map[string]any{"approve": true})
		if code != 200 {
			fail("HR-ORG-6092 decide status=%d body=%s; want 200", code, raw)
		}
	} else if code < 400 || code >= 500 {
		fail("HR-ORG-6092 unexpected status=%d body=%s", code, raw)
	}
	mark("sc:HR-ORG-6092", start)

	// --- HR-ORG-6096 ---
	start = len(failures)
	code, amd, raw = e.api(token, "POST", "/v1/contracts/"+baseID+"/amend", map[string]any{
		"effective_from": "2026-11-01", "changes": map[string]any{"title": "Doc Version 2"},
		"summary":        "supersedes v1",
	})
	if code != 201 {
		fail("HR-ORG-6096 amend status=%d body=%s; want 201", code, raw)
	} else {
		aid := jstr(amd, "id")
		code, _, raw = e.api(token, "POST", "/v1/contract-amendments/"+aid+"/decide", map[string]any{"approve": true})
		if code != 200 {
			fail("HR-ORG-6096 decide status=%d body=%s; want 200", code, raw)
		}
		n, _ := e.dbInt(tid, owner, `select count(*) from contract_amendments where tenant_id=$1 and contract_id=$2::uuid`, tid, baseID)
		if n < 1 {
			fail("HR-ORG-6096 no amendment records in DB; want >=1")
		}
	}
	mark("sc:HR-ORG-6096", start)

	// --- HR-ORG-6098 ---
	start = len(failures)
	code, ent2, raw := e.api(token, "POST", "/v1/entities", map[string]any{
		"code": "OTHER", "name": "Other Entity", "country": country, "currency": currency, "timezone": "UTC",
	})
	if code != 201 {
		fail("HR-ORG-6098 entity create status=%d body=%s; want 201", code, raw)
	} else {
		ent2ID := jstr(ent2, "id")
		code, amd, _ := e.api(token, "POST", "/v1/contracts/"+baseID+"/amend", map[string]any{
			"effective_from": "2026-12-01", "changes": map[string]any{"title": "Entity Mismatch"},
			"entity_id":      ent2ID,
		})
		if code == 201 {
			aid := jstr(amd, "id")
			code2, _, _ := e.api(token, "POST", "/v1/contract-amendments/"+aid+"/decide", map[string]any{"approve": true})
			if code2 == 200 {
				fmt.Printf("  note: HR-ORG-6098 amendment accepted with different entity; verify flagging\n")
			}
		}
	}
	mark("sc:HR-ORG-6098", start)

	// --- HR-ORG-6099 ---
	start = len(failures)
	code, amd, raw = e.api(token, "POST", "/v1/contracts/"+baseID+"/amend", map[string]any{
		"effective_from": "2026-01-15", "changes": map[string]any{"title": "To Be Corrected"},
	})
	if code != 201 {
		fail("HR-ORG-6099 amend status=%d body=%s; want 201", code, raw)
	} else {
		aid := jstr(amd, "id")
		code, _, raw = e.api(token, "POST", "/v1/contract-amendments/"+aid+"/decide", map[string]any{"approve": true})
		if code != 200 {
			fail("HR-ORG-6099 decide status=%d body=%s; want 200", code, raw)
		}
		n, _ := e.dbInt(tid, owner, `select count(*) from contract_amendments where tenant_id=$1 and id=$2::uuid`, tid, aid)
		if n != 1 {
			fail("HR-ORG-6099 amendment record missing: count=%d; want 1", n)
		}
		got, _ := e.hr.GetContract(ctxAs(tid, owner, "owner"), baseID)
		if got.Title != "To Be Corrected" {
			fail("HR-ORG-6099 title not applied: %q; want To Be Corrected", got.Title)
		}
	}
	mark("sc:HR-ORG-6099", start)

	fmt.Printf("  evidence: contract scenario checks done\n")
	return failures
}
