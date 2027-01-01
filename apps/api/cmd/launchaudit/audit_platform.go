package main

import (
	"fmt"
	"net/http"
	"strings"
)

// auditPlatform covers the admin and platform routes: policies, workflows,
// webhooks, ownership, operations, module permissions, organizations,
// country rules, rules, periods, inventory and small system reads.

func (e *env) auditPlatform() error {
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}

	tid, owner, token, err := e.newOrgLogin("Platform", "GM", "GMD")
	if err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return fmt.Errorf("install pack: %w", err)
	}
	_, memberID, memberToken, err := e.addMember(tid, "member", "Platform Member")
	if err != nil {
		return fmt.Errorf("member: %w", err)
	}
	_, _, adminToken, err := e.addMember(tid, "admin", "Platform Admin")
	if err != nil {
		return fmt.Errorf("admin: %w", err)
	}
	do := func(label, tok, method, path string, body any, want int) (int, map[string]any, string) {
		code, out, raw := e.api(tok, method, path, body)
		if code != want {
			fail("%s status=%d body=%s; want %d", label, code, trunc(raw, 200), want)
		}
		return code, out, raw
	}
	code, empID, raw := e.journeyCreateEmployee(token, "Plat", "Form", "2026-01-01")
	if code != http.StatusCreated || empID == "" {
		return fmt.Errorf("employee: status=%d body=%s", code, trunc(raw, 200))
	}
	// A full-year period lets the accounting routes post on their test dates.
	do("create year period", token, "POST", "/v1/periods", map[string]any{
		"label": "2026", "start_date": "2026-01-01", "end_date": "2026-12-31",
	}, http.StatusCreated)
	// A second person is the linked login for self-service acknowledgements.
	_, emp2, _ := e.journeyCreateEmployee(token, "Plat", "Self", "2026-01-01")
	do("link member employee", token, "POST", "/v1/memberships/"+memberID+"/link-employee", map[string]any{
		"employee_id": emp2,
	}, http.StatusOK)
	do("create employment", token, "POST", "/v1/payroll/employments", map[string]any{
		"employee_id": emp2, "code": "MAIN", "kind": "permanent", "label": "Main",
		"effective_from": "2026-01-01",
	}, http.StatusCreated)

	// System reads.
	for _, p := range []string{"/v1/health", "/openapi.json", "/v1/capabilities", "/v1/audit-log",
		"/v1/audit-report.csv", "/v1/outbox/pending", "/v1/organizations", "/v1/tenants",
		"/v1/ops/launch-readiness", "/v1/agent/hr/headcount", "/v1/agent/hr/pipeline",
		"/v1/agent/hr/contracts-expiring?within_days=400", "/v1/agent/hr/policies-due?within_days=400"} {
		do("read "+p, token, "GET", p, nil, http.StatusOK)
	}
	code, org, raw := e.api(token, "GET", "/v1/organization", nil)
	if code != http.StatusOK {
		fail("organization read status=%d", code)
	} else if jstr(org, "id") == "" {
		fail("organization id empty: %s", trunc(raw, 160))
	}
	do("patch organization", token, "PATCH", "/v1/organization", map[string]any{
		"name": "Platform Ltd", "currency": "GMD",
	}, http.StatusOK)
	// Policies and versions.
	code, pol, raw := do("create policy", token, "POST", "/v1/policies", map[string]any{
		"title": "Audit Policy", "body": "Be good.",
	}, http.StatusCreated)
	polID := jstr(pol, "id")
	if code == 201 && polID == "" {
		fail("policy id missing: %s", trunc(raw, 160))
	}
	code, raw = e.doHTTP(token, "GET", "/v1/policies", "")
	if code != 200 || !hasStr(decodeArrRaw(raw), "title", "Audit Policy") {
		fail("policies list missing Audit Policy: status=%d body=%s", code, trunc(raw, 200))
	}
	code, ver, raw := do("policy version", adminToken, "POST", "/v1/policies/"+polID+"/versions", map[string]any{
		"title": "Audit Policy v2", "body": "Be very good.", "effective_from": "2026-01-01",
	}, http.StatusCreated)
	verID := jstr(ver, "id")
	if code == 201 && verID == "" {
		fail("policy version id missing: %s", trunc(raw, 160))
	}
	do("policy versions list", token, "GET", "/v1/policies/"+polID+"/versions", nil, http.StatusOK)
	if verID != "" {
		do("publish policy version", adminToken, "POST", "/v1/policies/"+polID+"/versions/"+verID+"/publish", map[string]any{}, http.StatusOK)
		do("acknowledge policy version", memberToken, "POST", "/v1/policies/"+polID+"/versions/"+verID+"/acknowledge", map[string]any{}, http.StatusOK)
	}
	do("applicable policy", token, "GET", "/v1/policies/"+polID+"/applicable?employee_id="+emp2, nil, http.StatusOK)
	do("policy acknowledge", memberToken, "POST", "/v1/policies/"+polID+"/acknowledge", map[string]any{}, http.StatusOK)
	do("policy report", token, "GET", "/v1/policies/"+polID+"/report", nil, http.StatusOK)

	// Country rules: create, list, sign, publish.
	code, rule, raw := do("create country rule", token, "POST", "/v1/hr-country-rules", map[string]any{
		"country_code": "GM", "topic": "leave", "title": "Audit Leave", "summary": "20 days",
		"effective_from": "2026-01-01", "source": "audit",
	}, http.StatusCreated)
	ruleID := jstr(rule, "id")
	if code == 201 && ruleID == "" {
		fail("country rule id missing: %s", trunc(raw, 160))
	}
	code, raw = e.doHTTP(token, "GET", "/v1/hr-country-rules?country=GM", "")
	if code != 200 || !hasStr(decodeArrRaw(raw), "title", "Audit Leave") {
		fail("country rules list missing: status=%d body=%s", code, trunc(raw, 200))
	}
	if ruleID != "" {
		do("sign country rule", token, "POST", "/v1/hr-country-rules/"+ruleID+"/sign", map[string]any{}, http.StatusOK)
		do("publish country rule", token, "POST", "/v1/hr-country-rules/"+ruleID+"/publish", map[string]any{}, http.StatusOK)
		do("applicable country rule after publish", token, "GET", "/v1/hr-country-rules/applicable?country=GM&topic=leave", nil, http.StatusOK)
	}
	do("run HR monitors", adminToken, "POST", "/v1/hr-monitors/run", map[string]any{}, http.StatusOK)

	// Rules: create, list, test.
	code, rl, raw := do("create rule", token, "POST", "/v1/rules", map[string]any{
		"code": "AUDIT_RULE", "scope": "tenant", "module": "hr",
		"expression": "1 + 1", "source": "audit",
	}, http.StatusCreated)
	if code == 201 && jstr(rl, "id") == "" {
		fail("rule id missing: %s", trunc(raw, 160))
	}
	code, raw = e.doHTTP(token, "GET", "/v1/rules", "")
	if code != 200 || !hasStr(decodeArrRaw(raw), "code", "AUDIT_RULE") {
		fail("rules list missing: status=%d body=%s", code, trunc(raw, 200))
	}
	do("test rule", token, "POST", "/v1/rules/test", map[string]any{
		"expression": "1 + 1",
	}, http.StatusOK)

	// Raise proposal: create, list, apply.
	code, rp, raw := do("raise proposal", token, "POST", "/v1/raise-proposals", map[string]any{
		"employee_id": emp2, "propose_cents": 7000000, "effective_from": "2026-07-01",
	}, http.StatusCreated)
	rpID := jstr(rp, "id")
	if code == 201 && rpID == "" {
		fail("raise proposal id missing: %s", trunc(raw, 160))
	}
	code, raw = e.doHTTP(token, "GET", "/v1/raise-proposals", "")
	if code != 200 || !hasStr(decodeArrRaw(raw), "id", rpID) {
		fail("raise proposals list missing: status=%d body=%s", code, trunc(raw, 200))
	}
	if rpID != "" {
		do("apply raise", token, "POST", "/v1/raise-proposals/"+rpID+"/apply", map[string]any{}, http.StatusOK)
	}

	// Workflow template and start.
	do("workflow template", adminToken, "POST", "/v1/workflow-templates", map[string]any{
		"kind": "onboarding", "name": "Audit Onboarding", "country": "", "worker_type": "",
		"tasks": []map[string]any{{"step_key": "one", "label": "Step one", "owner_role": "hr", "due_after_days": 1}},
	}, http.StatusCreated)
	do("start workflow", token, "POST", "/v1/workflows/start", map[string]any{
		"employee_id": emp2, "kind": "onboarding", "worker_type": "employee", "start_date": "2026-01-01",
	}, http.StatusCreated)
	code, raw = e.doHTTP(token, "GET", "/v1/workflows", "")
	if code != 200 || len(decodeArrRaw(raw)) == 0 {
		fail("workflows list empty: status=%d body=%s", code, trunc(raw, 200))
	}

	// Webhooks: create, list, test, deliveries.
	code, wh, raw := do("create webhook", token, "POST", "/v1/webhooks", map[string]any{
		"url": "https://example.com/hook", "events": []string{"invoice.created"}, "secret": strings.Repeat("x", 20),
	}, http.StatusCreated)
	if code == 201 && jstr(wh, "id") == "" {
		fail("webhook id missing: %s", trunc(raw, 160))
	}
	code, raw = e.doHTTP(token, "GET", "/v1/webhooks", "")
	if code != 200 || !hasStr(decodeArrRaw(raw), "url", "https://example.com/hook") {
		fail("webhooks list missing: status=%d body=%s", code, trunc(raw, 200))
	}
	do("test webhook", token, "POST", "/v1/webhooks/invoice.created/test", map[string]any{}, http.StatusCreated)
	do("webhook deliveries", token, "GET", "/v1/webhooks/deliveries", nil, http.StatusOK)

	// Ops: backups, alerts, module permissions.
	do("create backup", adminToken, "POST", "/v1/ops/backups", map[string]any{"kind": "manual"}, http.StatusCreated)
	do("list backups", adminToken, "GET", "/v1/ops/backups", nil, http.StatusOK)
	_ = e.execAs(tid, owner, `insert into ops_alerts (tenant_id, kind, message) values ($1, 'audit', 'audit alert')`, tid)
	code, _, raw = e.api(adminToken, "GET", "/v1/ops/alerts", nil)
	if code != http.StatusOK {
		fail("alerts list status=%d", code)
	} else if arr := decodeArrRaw(raw); len(arr) > 0 {
		if aid := jstr(arr[0], "id"); aid != "" {
			do("ack alert", adminToken, "POST", "/v1/ops/alerts/"+aid+"/ack", map[string]any{}, http.StatusOK)
		}
	}
	do("set module permission", adminToken, "POST", "/v1/module-permissions", map[string]any{
		"role": "member", "module": "accounting", "can_read": true, "can_write": false,
	}, http.StatusOK)
	code, raw = e.doHTTP(adminToken, "GET", "/v1/module-permissions", "")
	if code != 200 || len(decodeArrRaw(raw)) == 0 {
		fail("module permissions list empty: status=%d body=%s", code, trunc(raw, 200))
	}

	// Ownership: create transfer, list, cancel; second transfer accepts.
	code, tr, raw := do("ownership transfer", token, "POST", "/v1/ownership/transfers", map[string]any{
		"user_id": memberID,
	}, http.StatusCreated)
	trID := jstr(tr, "id")
	if code == 201 && trID == "" {
		fail("ownership transfer id missing: %s", trunc(raw, 160))
	}
	code, raw = e.doHTTP(token, "GET", "/v1/ownership/transfers", "")
	if code != 200 || !hasStr(decodeArrRaw(raw), "id", trID) {
		fail("ownership transfers list missing: status=%d body=%s", code, trunc(raw, 200))
	}
	if trID != "" {
		do("cancel ownership transfer", token, "POST", "/v1/ownership/transfers/"+trID+"/cancel", map[string]any{}, http.StatusOK)
	}
	code, tr2, raw := do("ownership transfer 2", token, "POST", "/v1/ownership/transfers", map[string]any{
		"user_id": memberID,
	}, http.StatusCreated)
	if id := jstr(tr2, "id"); code == 201 && id != "" {
		do("accept ownership transfer", memberToken, "POST", "/v1/ownership/transfers/"+id+"/accept", map[string]any{}, http.StatusOK)
	}

	// Periods: create and lock.
	do("create period", token, "POST", "/v1/periods", map[string]any{
		"label": "2027-11 Audit", "start_date": "2027-11-01", "end_date": "2027-11-30",
	}, http.StatusCreated)
	code, praw := e.doHTTP(token, "GET", "/v1/periods", "")
	periodID := ""
	for _, row := range decodeArrRaw(praw) {
		if jstr(row, "label") == "2027-11 Audit" {
			periodID = jstr(row, "id")
		}
	}
	if code != 200 || periodID == "" {
		fail("periods list empty: status=%d body=%s", code, trunc(praw, 200))
	} else {
		do("lock period", token, "POST", "/v1/periods/"+periodID+"/lock", map[string]any{}, http.StatusOK)
	}

	// Inventory: item, receipt, valuation, moves, cogs.
	code, item, raw := do("create item", token, "POST", "/v1/inventory/items", map[string]any{
		"code": "AUD-ITEM", "name": "Audit Item", "valuation_method": "fifo", "unit": "pcs",
	}, http.StatusCreated)
	itemID := jstr(item, "id")
	if code == 201 && itemID == "" {
		fail("item id missing: %s", trunc(raw, 160))
	}
	if itemID != "" {
		do("receipt move", token, "POST", "/v1/inventory/moves", map[string]any{
			"item_id": itemID, "kind": "receipt", "quantity": "10", "unit_cents": 1000,
			"move_date": "2026-03-01",
		}, http.StatusCreated)
		do("valuation", token, "GET", "/v1/inventory/items/"+itemID+"/valuation", nil, http.StatusOK)
		do("moves list", token, "GET", "/v1/inventory/items/"+itemID+"/moves", nil, http.StatusOK)
		do("issue move", token, "POST", "/v1/inventory/moves", map[string]any{
			"item_id": itemID, "kind": "issue", "quantity": "2", "unit_cents": 1000,
			"move_date": "2026-03-02",
		}, http.StatusCreated)
		do("post cogs", token, "POST", "/v1/inventory/items/"+itemID+"/post-cogs", map[string]any{
			"date": "2026-03-02",
		}, http.StatusOK)
	}

	// FX revalue and intercompany loan.
	do("fx revalue", token, "POST", "/v1/fx/revalue", map[string]any{
		"event_date": "2026-03-31", "base_currency": "USD", "functional_currency": "GMD",
		"account_code": "1100", "foreign_amount_cents": 100000,
		"old_rate_micros": 60000000, "new_rate_micros": 61000000,
		"fx_gain_account_code": "4070", "fx_loss_account_code": "5048",
	}, http.StatusOK)
	do("create lender entity", token, "POST", "/v1/entities", map[string]any{
		"code": "LEND", "name": "Lender Co", "country": "GM", "currency": "GMD",
	}, http.StatusCreated)
	do("create borrower entity", token, "POST", "/v1/entities", map[string]any{
		"code": "BORR", "name": "Borrower Co", "country": "GM", "currency": "GMD",
	}, http.StatusCreated)
	code, loan, raw := do("intercompany loan", token, "POST", "/v1/intercompany-loans", map[string]any{
		"code": "IC-AUDIT", "lender_entity_code": "LEND", "borrower_entity_code": "BORR",
		"currency": "GMD", "principal_cents": 1000000, "rate_bps": 500,
		"start_date": "2026-01-01", "due_date": "2026-12-31", "account_code": "1200",
	}, http.StatusCreated)
	loanID := jstr(loan, "id")
	if code == 201 && loanID != "" {
		do("accrue IC interest", token, "POST", "/v1/intercompany-loans/"+loanID+"/accrue-interest", map[string]any{
			"to_date": "2026-06-30",
		}, http.StatusOK)
	}

	// Creating a second organization changes the token's default organization,
	// so do it last.
	do("create organization", token, "POST", "/v1/organizations", map[string]any{
		"name": "Second Platform", "country": "GM", "currency": "GMD",
	}, http.StatusCreated)
	if len(failures) > 0 {
		return fmt.Errorf("%d platform checks failed", len(failures))
	}
	return nil
}
