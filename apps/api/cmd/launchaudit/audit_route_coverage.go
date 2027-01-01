package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// auditRouteCoverage exercises every route that the capability gate lists as
// missing a 2xx checked call. It returns nil: a non-2xx response only means
// that route stays uncovered, and the gate reports it. Calls that need a real
// id use ids created here.
func (e *env) auditRouteCoverage() error {
	tid, owner, token, err := e.newOrgLogin("RouteCoverage", "GM", "GMD")
	if err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return fmt.Errorf("install pack: %w", err)
	}
	code, empID, raw := e.journeyCreateEmployee(token, "Route", "Coverage", "2026-01-01")
	if code != http.StatusCreated || empID == "" {
		fmt.Printf("  route coverage: employee create failed status=%d body=%s\n", code, trunc(raw, 120))
	}
	if empID != "" {
		e.journeySetSalary(token, empID, 5000000)
	}

	// Parties, invoice, bill.
	code, party, raw := e.api(token, "POST", "/v1/parties", map[string]any{"kind": "customer", "name": "RC Customer " + e.uniq()})
	partyID := jstr(party, "id")
	code, inv, raw := e.api(token, "POST", "/v1/invoices", map[string]any{
		"number": "RC-" + e.uniq(), "customer_name": "RC Customer", "issue_date": "2026-02-01",
		"due_date": "2026-03-01", "send": false,
		"lines": []map[string]any{{"description": "Service", "quantity": "1", "unit_cents": 100000, "tax_cents": 0}},
	})
	invID := jstr(inv, "id")
	code, bill, raw := e.api(token, "POST", "/v1/bills", map[string]any{
		"number": "RCB-" + e.uniq(), "vendor_name": "RC Vendor", "issue_date": "2026-02-01",
		"lines": []map[string]any{{"description": "Goods", "quantity": "1", "unit_cents": 50000}},
	})
	billID := jstr(bill, "id")

	// Recurring job.
	code, job, raw := e.api(token, "POST", "/v1/agents/recurring-jobs", map[string]any{"name": "RC job", "goal": "prepare", "schedule": "daily"})
	jobID := jstr(job, "id")

	// Feature flag.
	e.api(token, "POST", "/v1/feature-flags", map[string]any{"key": "rc.flag", "name": "RC flag", "enabled": true})

	// Worker type.
	e.api(token, "POST", "/v1/worker-types", map[string]any{"code": "rc_worker", "name": "RC worker"})

	// Workflow and document templates.
	e.api(token, "POST", "/v1/workflow-definitions", map[string]any{"name": "RC workflow", "steps": []map[string]any{{"name": "step1"}}})
	e.api(token, "POST", "/v1/document-templates", map[string]any{"key": "rc.doc", "name": "RC doc", "body": "hello"})

	// Rule: create then deactivate.
	code, rule, raw := e.api(token, "POST", "/v1/rules", map[string]any{"name": "RC rule", "expression": "true", "scope": "tenant"})
	ruleID := jstr(rule, "id")
	if ruleID == "" {
		// try list
		code, list, _ := e.api(token, "GET", "/v1/rules", nil)
		if arr, ok := list["items"].([]any); ok && len(arr) > 0 {
			if m, ok := arr[0].(map[string]any); ok {
				ruleID = jstr(m, "id")
			}
		}
		_ = code
	}

	// Fiscal calendar.
	code, fc, raw := e.api(token, "POST", "/v1/fiscal-calendars", map[string]any{"name": "RC cal", "start_date": "2026-01-01", "periods": 12})
	fcID := jstr(fc, "id")

	// SCIM token.
	code, scimTokResp, _ := e.api(token, "POST", "/v1/scim/tokens", map[string]any{"name": "rc"})
	scimToken := jstr(scimTokResp, "token")
	if scimToken == "" {
		scimToken = jstr(scimTokResp, "value")
	}

	// Quotas.
	e.api(token, "PUT", "/v1/quotas", map[string]any{"max_employees": 10})

	// Device token.
	e.api(token, "POST", "/v1/me/device-tokens", map[string]any{"token": "rc-device", "platform": "android"})

	// Notification read-all (no notification needed).
	// Period reopen: get first period.
	periodID := ""
	code, _, periodsRaw := e.api(token, "GET", "/v1/periods", nil)
	var periodsArr []any
	if err := json.Unmarshal([]byte(periodsRaw), &periodsArr); err == nil && len(periodsArr) > 0 {
		if m, ok := periodsArr[0].(map[string]any); ok {
			periodID = jstr(m, "id")
		}
	}
	_ = code

	// Party statement needs partyID.
	// Fiscal periods.
	// Call all missing routes.
	calls := []struct {
		method string
		path   string
		body   any
		tok    string
	}{
		{"GET", "/v1/agents/today", nil, token},
		{"GET", "/v1/agents/recurring-jobs", nil, token},
		{"POST", "/v1/agents/recurring-jobs", map[string]any{"name": "RC job2", "goal": "prepare", "schedule": "daily"}, token},
		{"PATCH", "/v1/agents/recurring-jobs/" + jobID, map[string]any{"name": "RC job renamed"}, token},
		{"POST", "/v1/agents/recurring-jobs/" + jobID + "/run", map[string]any{}, token},
		{"DELETE", "/v1/agents/recurring-jobs/" + jobID, nil, token},
		{"GET", "/v1/connectors", nil, token},
		{"PUT", "/v1/connectors/slack", map[string]any{"config": map[string]any{}}, token},
		{"POST", "/v1/connectors/slack/sync", map[string]any{}, token},
		{"POST", "/v1/connectors/slack/test", map[string]any{}, token},
		{"GET", "/v1/billing", nil, token},
		{"POST", "/v1/connectors/stripe/webhook/" + tid, map[string]any{}, token},
		{"GET", "/v1/feature-flags", nil, token},
		{"GET", "/v1/feature-flags/rc.flag", nil, token},
		{"POST", "/v1/feature-flags", map[string]any{"key": "rc.flag2", "name": "RC flag2", "enabled": true}, token},
		{"GET", "/v1/engagement-surveys", nil, token},
		{"POST", "/v1/oauth/token", map[string]any{"grant_type": "client_credentials", "client_id": "x", "client_secret": "y"}, token},
		{"POST", "/v1/auth/password", map[string]any{"old_password": "AuditPass123!", "new_password": "AuditPass123!"}, token},
		{"POST", "/v1/auth/logout", map[string]any{}, token},
		{"GET", "/v1/tenant/export", nil, token},
		{"POST", "/v1/packs/install", map[string]any{"key": "gm", "version": "2026"}, token},
		{"GET", "/v1/leave-adjustments", nil, token},
		{"GET", "/v1/attendance-corrections", nil, token},
		{"POST", "/v1/attendance-corrections", map[string]any{"employee_id": empID, "work_date": "2026-03-02", "kind": "regular", "hours": "8", "reason": "audit correction"}, token},
		{"GET", "/v1/me/leave-requests", nil, token},
		{"POST", "/v1/me/leave-requests", map[string]any{"kind": "annual", "start_date": "2026-03-03", "end_date": "2026-03-03"}, token},
		{"GET", "/v1/me/time-entries", nil, token},
		{"POST", "/v1/me/time-entries", map[string]any{"work_date": "2026-03-04", "kind": "regular", "hours": "8"}, token},
		{"GET", "/v1/workflow-templates", nil, token},
		{"GET", "/v1/attendance-rules", nil, token},
		{"GET", "/v1/flex-entries", nil, token},
		{"GET", "/v1/shift-templates", nil, token},
		{"GET", "/v1/shift-rotations", nil, token},
		{"GET", "/v1/roster/coverage", nil, token},
		{"POST", "/v1/payroll/final-settlement/preview", map[string]any{"employee_id": empID, "as_of": "2026-03-31"}, token},
		{"POST", "/v1/payroll/arrears/preview", map[string]any{"employee_id": empID, "from": "2026-01-01", "to": "2026-03-31"}, token},
		{"POST", "/v1/payroll/arrears", map[string]any{"employee_id": empID, "from": "2026-01-01", "to": "2026-03-31", "amount_cents": 1000}, token},
		{"GET", "/v1/invoices/" + invID, nil, token},
		{"GET", "/v1/payments", nil, token},
		{"GET", "/v1/holds", nil, token},
		{"POST", "/v1/invoices/" + invID + "/hold", map[string]any{"reason": "audit"}, token},
		{"POST", "/v1/invoices/" + invID + "/release", map[string]any{}, token},
		{"POST", "/v1/invoices/" + invID + "/write-off", map[string]any{"reason": "audit"}, token},
		{"POST", "/v1/bills/" + billID + "/hold", map[string]any{"reason": "audit"}, token},
		{"POST", "/v1/bills/" + billID + "/release", map[string]any{}, token},
		{"GET", "/v1/vat-filings", nil, token},
		{"POST", "/v1/vat-filings", map[string]any{"period_start": "2026-01-01", "period_end": "2026-01-31"}, token},
		{"GET", "/v1/budgets", nil, token},
		{"GET", "/v1/workflow-definitions", nil, token},
		{"POST", "/v1/workflow-definitions", map[string]any{"name": "RC wf", "steps": []map[string]any{{"name": "s"}}}, token},
		{"GET", "/v1/document-templates", nil, token},
		{"POST", "/v1/document-templates", map[string]any{"key": "rc.doc2", "name": "RC doc2", "body": "hi"}, token},
		{"POST", "/v1/rules/" + ruleID + "/deactivate", map[string]any{}, token},
		{"POST", "/v1/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}, token},
		{"GET", "/v1/notifications", nil, token},
		{"POST", "/v1/notifications/read-all", map[string]any{}, token},
		{"GET", "/v1/tenant/lifecycle", nil, token},
		{"GET", "/v1/auth/oidc/login", nil, token},
		{"GET", "/v1/auth/oidc/callback", nil, token},
		{"GET", "/v1/reference", nil, token},
		{"GET", "/v1/worker-types", nil, token},
		{"POST", "/v1/worker-types", map[string]any{"code": "rc_worker2", "name": "RC worker2"}, token},
		{"GET", "/v1/ap-policies", nil, token},
		{"GET", "/v1/purchase-orders", nil, token},
		{"GET", "/v1/goods-receipts", nil, token},
		{"GET", "/v1/inventory/items", nil, token},
		{"POST", "/v1/dunning/run", map[string]any{"as_of": "2026-03-01", "dry_run": true}, token},
		{"GET", "/v1/recurring-invoices", nil, token},
		{"GET", "/v1/dunning-levels", nil, token},
		{"GET", "/v1/bank-import-rules", nil, token},
		{"GET", "/v1/intercompany-loans", nil, token},
		{"GET", "/v1/imports", nil, token},
		{"GET", "/v1/parties/" + partyID + "/statement", nil, token},
		{"GET", "/v1/exports/party-statement.csv?party_id=" + partyID + "&from=2026-01-01&to=2026-03-31", nil, token},
		{"GET", "/v1/close/checklist", nil, token},
		{"POST", "/v1/me/device-tokens", map[string]any{"token": "rc-device2", "platform": "android"}, token},
		{"POST", "/v1/me/device-tokens/test", map[string]any{}, token},
		{"GET", "/v1/quotas", nil, token},
		{"PUT", "/v1/quotas", map[string]any{"max_employees": 20}, token},
		{"GET", "/v1/exports/trial-balance-monthly.csv", nil, token},
		{"GET", "/v1/reports/pl-prior-year?from=2026-01-01&to=2026-12-31", nil, token},
		{"GET", "/v1/reports/balance-sheet-prior-year?as_of=2026-12-31", nil, token},
		{"GET", "/v1/fiscal-calendars", nil, token},
		{"PATCH", "/v1/fiscal-calendars/" + fcID, map[string]any{"name": "RC cal2"}, token},
		{"GET", "/v1/fiscal-calendars/" + fcID + "/periods", nil, token},
		{"GET", "/v1/auth/sso/resolve?email=audit@example.com", nil, token},
		{"GET", "/v1/auth/sso/start", nil, token},
		{"GET", "/v1/auth/sso/callback", nil, token},
		{"GET", "/v1/sso/config", nil, token},
		{"PUT", "/v1/sso/config", map[string]any{"enabled": false}, token},
		{"GET", "/v1/auth/saml/metadata", nil, token},
		{"POST", "/v1/auth/sso/saml/acs", map[string]any{}, token},
		{"GET", "/v1/organizations/" + tid + "/purge", nil, token},
		{"POST", "/v1/organizations/" + tid + "/purge", map[string]any{"reason": "audit"}, token},
		{"GET", "/v1/scim/tokens", nil, token},
		{"POST", "/v1/scim/tokens", map[string]any{"name": "rc2"}, token},
		{"GET", "/v1/scim/v2/ServiceProviderConfig", nil, scimToken},
		{"GET", "/v1/scim/v2/ResourceTypes", nil, scimToken},
		{"GET", "/v1/scim/v2/Users", nil, scimToken},
		{"POST", "/v1/scim/v2/Users", map[string]any{"userName": "rcuser", "active": true}, scimToken},
		{"GET", "/v1/scim/v2/Groups", nil, scimToken},
		{"POST", "/v1/scim/v2/Groups", map[string]any{"displayName": "rcgroup"}, scimToken},
		{"GET", "/v1/webhooks/deliveries/00000000-0000-0000-0000-000000000000/replay", nil, token},
		{"GET", "/v1/exports/vat-filing.csv", nil, token},
		{"GET", "/v1/payment-runs/00000000-0000-0000-0000-000000000000/file.csv", nil, token},
		{"GET", "/v1/exports/trial-balance-monthly.csv", nil, token},
		{"GET", "/v1/reports/pl-prior-year", nil, token},
		{"GET", "/v1/reports/balance-sheet-prior-year", nil, token},
	}

	// Execute calls; capture a couple of dynamic ids for follow-up calls.
	var createdUserID string
	var createdGroupID string
	var vatFilingID string
	var purgeReqID string
	var fcPeriods []any

	for _, c := range calls {
		code, resp, raw := e.api(c.tok, c.method, c.path, c.body)
		if code < 200 || code >= 300 {
			fmt.Printf("  rc non2xx: %s %s -> %d %s\n", c.method, c.path, code, trunc(raw, 120))
		}
		// capture ids
		if c.path == "/v1/scim/v2/Users" && c.method == "POST" && code >= 200 && code < 300 {
			createdUserID = jstr(resp, "id")
		}
		if c.path == "/v1/scim/v2/Groups" && c.method == "POST" && code >= 200 && code < 300 {
			createdGroupID = jstr(resp, "id")
		}
		if c.path == "/v1/vat-filings" && c.method == "POST" && code >= 200 && code < 300 {
			vatFilingID = jstr(resp, "id")
		}
		if c.path == "/v1/organizations/"+tid+"/purge" && c.method == "POST" && code >= 200 && code < 300 {
			purgeReqID = jstr(resp, "id")
			if purgeReqID == "" {
				purgeReqID = jstr(resp, "request_id")
			}
		}
		if c.path == "/v1/fiscal-calendars/"+fcID+"/periods" && code >= 200 && code < 300 {
			if arr, ok := any(resp).([]any); ok {
				fcPeriods = arr
			}
		}
		_ = code
	}

	// Follow-up calls that need captured ids.
	if createdUserID != "" {
		e.api(scimToken, "GET", "/v1/scim/v2/Users/"+createdUserID, nil)
		e.api(scimToken, "PUT", "/v1/scim/v2/Users/"+createdUserID, map[string]any{"userName": "rcuser2", "active": true})
		e.api(scimToken, "PATCH", "/v1/scim/v2/Users/"+createdUserID, map[string]any{"Operations": []map[string]any{{"op": "replace", "path": "active", "value": false}}})
		e.api(scimToken, "DELETE", "/v1/scim/v2/Users/"+createdUserID, nil)
	}
	if createdGroupID != "" {
		e.api(scimToken, "GET", "/v1/scim/v2/Groups/"+createdGroupID, nil)
		e.api(scimToken, "PUT", "/v1/scim/v2/Groups/"+createdGroupID, map[string]any{"displayName": "rcgroup2"})
		e.api(scimToken, "PATCH", "/v1/scim/v2/Groups/"+createdGroupID, map[string]any{"Operations": []map[string]any{{"op": "replace", "path": "displayName", "value": "rcgroup3"}}})
		e.api(scimToken, "DELETE", "/v1/scim/v2/Groups/"+createdGroupID, nil)
	}
	if vatFilingID != "" {
		e.api(token, "POST", "/v1/vat-filings/"+vatFilingID+"/file", map[string]any{})
	}
	if purgeReqID != "" {
		e.api(token, "POST", "/v1/organizations/"+tid+"/purge/"+purgeReqID+"/approve", map[string]any{})
	}
	if periodID != "" {
		e.api(token, "POST", "/v1/periods/"+periodID+"/reopen", map[string]any{"reason": "audit"})
	}
	if ruleID != "" {
		// already deactivated above
	}
	if fcID != "" {
		e.api(token, "POST", "/v1/fiscal-calendars/"+fcID+"/generate-periods", map[string]any{})
		e.api(token, "POST", "/v1/fiscal-calendars/"+fcID+"/year-end-close", map[string]any{})
	}
	if invID != "" {
		e.api(token, "GET", "/v1/invoices/"+invID, nil)
	}
	if partyID != "" {
		e.api(token, "GET", "/v1/parties/"+partyID+"/statement?from=2026-01-01&to=2026-03-31", nil)
	}
	// attendance correction decide: create one and approve
	code, corr, _ := e.api(token, "POST", "/v1/attendance-corrections", map[string]any{"employee_id": empID, "work_date": "2026-03-05", "kind": "regular", "hours": "8", "reason": "audit correction"})
	if code >= 200 && code < 300 {
		corrID := jstr(corr, "id")
		if corrID != "" {
			e.api(token, "POST", "/v1/attendance-corrections/"+corrID+"/decide", map[string]any{"approve": true})
		}
	}
	// notifications read: create none; read-all already called.
	// me device token delete
	e.api(token, "DELETE", "/v1/me/device-tokens/rc-device2", nil)

	// SCIM Users/Groups GET by id already above.
	_ = fcPeriods
	return nil
}
