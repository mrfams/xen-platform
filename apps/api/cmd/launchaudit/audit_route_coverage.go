package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"

	"flow/api/internal/auth"
)

func (e *env) auditRouteCoverage() error {
	os.Setenv("FLOW_WEBHOOK_ALLOW_PRIVATE", "1")
	os.Setenv("FLOW_FIELD_KEY", strings.Repeat("ab", 32))
	tid, owner, token, err := e.newOrgLogin("RouteCoverage", "GM", "GMD")
	if err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return fmt.Errorf("install pack: %w", err)
	}
	code, empID, _ := e.journeyCreateEmployee(token, "Route", "Coverage", "2026-01-01")
	if code != http.StatusCreated || empID == "" {
	}
	if empID != "" {
		e.journeySetSalary(token, empID, 5000000)
	}

	// Parties, invoice, bill.
	code, party, _ := e.api(token, "POST", "/v1/parties", map[string]any{"kind": "customer", "name": "RC Customer " + e.uniq()})
	partyID := jstr(party, "id")
	code, inv, _ := e.api(token, "POST", "/v1/invoices", map[string]any{"number": "RC-" + e.uniq(), "customer_name": "RC Customer", "issue_date": "2026-02-01",
		"due_date": "2026-03-01", "send": true,
		"lines": []map[string]any{{"description": "Service", "quantity": "1", "unit_cents": 100000, "tax_cents": 0}},
	})
	invID := jstr(inv, "id")
	fmt.Println("DEBUG invID", invID)
	code, bill, _ := e.api(token, "POST", "/v1/bills", map[string]any{
		"number": "RCB-" + e.uniq(), "vendor_name": "RC Vendor", "issue_date": "2026-02-01", "due_date": "2026-03-01",
		"lines": []map[string]any{{"description": "Goods", "quantity": "1", "unit_cents": 50000}},
	})
	billID := jstr(bill, "id")
	fmt.Println("DEBUG billID", billID)
	prCode, prResp, _ := e.api(token, "POST", "/v1/payment-runs", map[string]any{
		"number": "RC-PR-" + e.uniq(), "run_date": "2026-02-01", "bank_account_code": "1010",
		"lines": []map[string]any{{"bill_id": billID, "amount_cents": 50000}},
	})
	prID := jstr(prResp, "id")
	if prID != "" {
		e.api(token, "GET", "/v1/payment-runs/"+prID+"/file.csv", nil)
	}
	_ = prCode

	// Recurring job.
	code, job, _ := e.api(token, "POST", "/v1/agents/recurring-jobs", map[string]any{"name": "RC job", "goal": "prepare", "schedule": "daily"})
	jobID := jstr(job, "id")

	// Feature flag (no unknown fields).
	e.api(token, "POST", "/v1/feature-flags", map[string]any{"key": "rc.flag", "enabled": true})

	// Worker type.
	e.api(token, "POST", "/v1/worker-types", map[string]any{"code": "rc_worker", "name": "RC worker"})

	// Workflow and document templates.
	e.api(token, "POST", "/v1/workflow-definitions", map[string]any{"name": "RC workflow", "steps": []map[string]any{{"name": "step1"}}})
	e.api(token, "POST", "/v1/document-templates", map[string]any{"key": "rc.doc", "name": "RC doc", "body": "hello"})

	// Rule: create then deactivate.
	code, rule, _ := e.api(token, "POST", "/v1/rules", map[string]any{"code": "rc_rule", "expression": "true", "scope": "tenant"})
	ruleID := jstr(rule, "id")
	if ruleID == "" {
		code, list, _ := e.api(token, "GET", "/v1/rules", nil)
		if arr, ok := any(list).([]any); ok && len(arr) > 0 {
			if m, ok := arr[0].(map[string]any); ok {
				ruleID = jstr(m, "id")
			}
		}
		_ = code
	}

	// Fiscal calendar.
	code, fc, _ := e.api(token, "POST", "/v1/fiscal-calendars", map[string]any{"name": "RC cal", "year_start_month": 1, "year_start_day": 1})
	fcID := jstr(fc, "id")

	// SCIM token.
	code, scimTokResp, _ := e.api(token, "POST", "/v1/scim/tokens", map[string]any{"name": "rc"})
	scimToken := jstr(scimTokResp, "token")
	if scimToken == "" {
		scimToken = jstr(scimTokResp, "value")
	}
	scimTokenID := jstr(scimTokResp, "id")

	// Quotas.
	e.api(token, "PUT", "/v1/quotas", map[string]any{"max_employees": 10})

	// Device token.
	e.api(token, "POST", "/v1/me/device-tokens", map[string]any{"token": "rc-device", "platform": "android"})

	// Period id.
	e.api(token, "POST", "/v1/periods", map[string]any{"label": "RC period", "start_date": "2026-01-01", "end_date": "2026-01-31"})
	periodID := ""
	code, _, periodsRaw := e.api(token, "GET", "/v1/periods", nil)
	var periodsArr []any
	if err := json.Unmarshal([]byte(periodsRaw), &periodsArr); err == nil && len(periodsArr) > 0 {
		if m, ok := periodsArr[0].(map[string]any); ok {
			periodID = jstr(m, "id")
		}
		fmt.Println("DEBUG periodID", periodID)
	}
	_ = code

	// Slack connector via local echo server.
	slackServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer slackServer.Close()
	csvServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("date,description,amount_cents\n2026-02-01,RC,1000\n"))
	}))
	defer csvServer.Close()
	e.api(token, "PUT", "/v1/connectors/slack", map[string]any{"enabled": true, "secret": slackServer.URL})
	e.api(token, "PUT", "/v1/connectors/bank_feed", map[string]any{"enabled": true, "config": map[string]string{"feed_url": csvServer.URL}})
	e.api(token, "POST", "/v1/connectors/bank_feed/sync", map[string]any{})

	// Stripe connector with secret.
	stripeSecret := "whsec_test_secret"
	e.api(token, "PUT", "/v1/connectors/stripe", map[string]any{"enabled": true, "secret": stripeSecret})

	// OAuth client credentials.
	code, apiKeyResp, _ := e.api(token, "POST", "/v1/api-keys", map[string]any{"name": "RC key", "scopes": []string{"people.read"}})
	apiKeyID := jstr(apiKeyResp, "id")
	apiKeySecret := jstr(apiKeyResp, "key")
	if apiKeyID != "" && apiKeySecret != "" {
		e.api("", "POST", "/v1/oauth/token", map[string]any{"grant_type": "client_credentials", "client_id": apiKeyID, "client_secret": apiKeySecret})
	}

	// Calls list.
	calls := []struct {
		method string
		path   string
		body   any
		tok    string
	}{
		{"GET", "/v1/agents/today", nil, token},
		{"GET", "/v1/agents/recurring-jobs", nil, token},
		{"POST", "/v1/agents/recurring-jobs", map[string]any{"name": "RC job2", "goal": "prepare", "schedule": "daily"}, token},
		{"PATCH", "/v1/agents/recurring-jobs/" + jobID, map[string]any{"enabled": true}, token},
		{"POST", "/v1/agents/recurring-jobs/" + jobID + "/run", map[string]any{}, token},
		{"DELETE", "/v1/agents/recurring-jobs/" + jobID, nil, token},
		{"GET", "/v1/connectors", nil, token},
		{"PUT", "/v1/connectors/slack", map[string]any{"enabled": true}, token},
		{"POST", "/v1/connectors/bank_feed/sync", map[string]any{}, token},
		{"POST", "/v1/connectors/slack/test", map[string]any{"text": "hi"}, token},
		{"GET", "/v1/billing", nil, token},
		{"GET", "/v1/feature-flags", nil, token},
		{"GET", "/v1/feature-flags/rc.flag", nil, token},
		{"POST", "/v1/feature-flags", map[string]any{"key": "rc.flag2", "enabled": true}, token},
		{"GET", "/v1/engagement-surveys", nil, token},
		{"POST", "/v1/auth/verify-email", map[string]any{}, token},
		{"GET", "/v1/tenant/export", nil, token},
		{"POST", "/v1/packs/upload", map[string]any{"key": "rcpack", "name": "RC Pack", "country": "GM", "currency": "GMD", "year": 2026, "lines": []map[string]any{{"code": "rc_line", "name": "RC line", "expression": "0", "side": "worker"}}}, token},
		{"POST", "/v1/packs/rcpack/versions/1/approve", map[string]any{}, token},
		{"POST", "/v1/packs/install", map[string]any{"key": "rcpack"}, token},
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
		{"GET", "/v1/payroll/final-settlement?employee_id=" + empID + "&last_day=2026-03-31", nil, token},
		{"POST", "/v1/payroll/final-settlement/preview", map[string]any{"monthly_base_cents": 5000000, "period_start": "2026-03-01", "period_end": "2026-03-31", "last_day": "2026-03-15"}, token},
		{"POST", "/v1/payroll/arrears/preview", map[string]any{"old_period_cents": 100000, "new_period_cents": 120000, "period_start": "2026-01-01", "period_end": "2026-01-31", "effective_from": "2026-01-15"}, token},
		{"POST", "/v1/payroll/arrears", map[string]any{"employee_id": empID, "old_period_cents": 100000, "new_period_cents": 120000, "period_start": "2026-01-01", "period_end": "2026-01-31", "effective_from": "2026-01-15", "next_period_start": "2026-02-01", "next_period_end": "2026-02-28"}, token},
		{"GET", "/v1/invoices/" + invID, nil, token},
		{"GET", "/v1/payments", nil, token},
		{"GET", "/v1/holds", nil, token},
		{"POST", "/v1/invoices/" + invID + "/hold", map[string]any{"reason": "audit"}, token},
		{"POST", "/v1/invoices/" + invID + "/release", map[string]any{}, token},
		{"POST", "/v1/invoices/" + invID + "/write-off", map[string]any{"reason": "audit"}, token},
		{"POST", "/v1/bills/" + billID + "/hold", map[string]any{"reason": "audit"}, token},
		{"POST", "/v1/bills/" + billID + "/release", map[string]any{}, token},
		{"GET", "/v1/vat-filings", nil, token},
		{"POST", "/v1/vat-filings", map[string]any{"from": "2026-01-01", "to": "2026-01-31"}, token},
		{"GET", "/v1/budgets", nil, token},
		{"GET", "/v1/workflow-definitions", nil, token},
		{"POST", "/v1/workflow-definitions", map[string]any{"key": "rcwf", "label": "RC wf", "steps": []map[string]any{{"key": "s1", "label": "Step 1"}}}, token},
		{"GET", "/v1/document-templates", nil, token},
		{"POST", "/v1/document-templates", map[string]any{"key": "rc.doc2", "kind": "note", "body": "hi"}, token},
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
		{"POST", "/v1/me/device-tokens", map[string]any{"token": "rc-device-token-1234567890", "platform": "android"}, token},
		{"GET", "/v1/quotas", nil, token},
		{"PUT", "/v1/quotas", map[string]any{"max_employees": 20}, token},
		{"GET", "/v1/exports/trial-balance-monthly.csv?year=2026", nil, token},
		{"GET", "/v1/reports/pl-prior-year?from=2026-01-01&to=2026-12-31", nil, token},
		{"GET", "/v1/reports/balance-sheet-prior-year?as_of=2026-12-31", nil, token},
		{"GET", "/v1/fiscal-calendars", nil, token},
		{"PATCH", "/v1/fiscal-calendars/" + fcID, map[string]any{"name": "RC cal2", "year_start_month": 1, "year_start_day": 1}, token},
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
		{"GET", "/scim/v2/ServiceProviderConfig", nil, scimToken},
		{"GET", "/scim/v2/ResourceTypes", nil, scimToken},
		{"GET", "/scim/v2/Users", nil, scimToken},
		{"POST", "/scim/v2/Users", map[string]any{"userName": "rcuser@example.com", "active": true}, scimToken},
		{"GET", "/scim/v2/Groups", nil, scimToken},
		{"POST", "/scim/v2/Groups", map[string]any{"displayName": "rcgroup"}, scimToken},
		{"GET", "/v1/payment-runs/00000000-0000-0000-0000-000000000000/file.csv", nil, token},
		{"GET", "/v1/exports/trial-balance-monthly.csv?year=2026", nil, token},
		{"GET", "/v1/reports/pl-prior-year?from=2026-01-01&to=2026-12-31", nil, token},
		{"GET", "/v1/reports/balance-sheet-prior-year?as_of=2026-12-31", nil, token},
	}

	var createdUserID, createdGroupID, vatFilingID, purgeReqID string
	for _, c := range calls {
		code, resp, raw := e.api(c.tok, c.method, c.path, c.body)
		if code < 200 || code >= 300 {
			fmt.Printf("  rc non2xx: %s %s -> %d %s\n", c.method, c.path, code, trunc(raw, 120))
		}
		if c.path == "/scim/v2/Users" && c.method == "POST" && code >= 200 && code < 300 {
			createdUserID = jstr(resp, "id")
		}
		if c.path == "/scim/v2/Groups" && c.method == "POST" && code >= 200 && code < 300 {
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
		_ = resp
	}

	// SCIM follow-ups.
	if createdUserID != "" {
		e.api(scimToken, "GET", "/scim/v2/Users/"+createdUserID, nil)
		e.api(scimToken, "PUT", "/scim/v2/Users/"+createdUserID, map[string]any{"userName": "rcuser2@example.com", "active": true})
		e.api(scimToken, "PATCH", "/scim/v2/Users/"+createdUserID, map[string]any{"Operations": []map[string]any{{"op": "replace", "path": "active", "value": false}}})
		e.api(scimToken, "DELETE", "/scim/v2/Users/"+createdUserID, nil)
	}
	if createdGroupID != "" {
		e.api(scimToken, "GET", "/scim/v2/Groups/"+createdGroupID, nil)
		e.api(scimToken, "PUT", "/scim/v2/Groups/"+createdGroupID, map[string]any{"displayName": "rcgroup2"})
		e.api(scimToken, "PATCH", "/scim/v2/Groups/"+createdGroupID, map[string]any{"Operations": []map[string]any{{"op": "replace", "path": "displayName", "value": "rcgroup3"}}})
		e.api(scimToken, "DELETE", "/scim/v2/Groups/"+createdGroupID, nil)
	}
	if vatFilingID == "" {
		code, vfResp, raw := e.api(token, "POST", "/v1/vat-filings", map[string]any{"from": "2026-01-01", "to": "2026-01-31"})
		_ = code
		_ = vfResp
		_ = raw
		vatFilingID = jstr(vfResp, "id")
		fmt.Println("DEBUG vatFilingID", vatFilingID, "code", code, "raw", raw)
	}
	if vatFilingID != "" {
		e.api(token, "POST", "/v1/vat-filings/"+vatFilingID+"/file", map[string]any{"reference": "RC-REF"})
		e.api(token, "GET", "/v1/exports/vat-filing.csv?id="+vatFilingID, nil)
	}
	if purgeReqID != "" {
		e.api(token, "POST", "/v1/organizations/"+tid+"/purge/"+purgeReqID+"/approve", map[string]any{})
	}
	if periodID != "" {
		e.api(token, "POST", "/v1/periods/"+periodID+"/lock", map[string]any{})
		e.api(token, "POST", "/v1/periods/"+periodID+"/reopen", map[string]any{"reason": "audit reopen"})
	}
	if fcID != "" {
		e.api(token, "POST", "/v1/fiscal-calendars/"+fcID+"/generate-periods", map[string]any{})
		e.api(token, "POST", "/v1/fiscal-calendars/"+fcID+"/year-end-close", map[string]any{})
	}
	if ruleID != "" {
		// already deactivated
	}
	if invID != "" {
		e.api(token, "GET", "/v1/invoices/"+invID, nil)
	}
	if partyID != "" {
		e.api(token, "GET", "/v1/parties/"+partyID+"/statement?from=2026-01-01&to=2026-03-31", nil)
	}
	// attendance correction decide
	code, corr, _ := e.api(token, "POST", "/v1/attendance-corrections", map[string]any{"employee_id": empID, "work_date": "2026-03-05", "kind": "regular", "hours": "8", "reason": "audit correction"})
	if code >= 200 && code < 300 {
		corrID := jstr(corr, "id")
		if corrID != "" {
			e.api(token, "POST", "/v1/attendance-corrections/"+corrID+"/decide", map[string]any{"approve": true})
		}
	}
	// notifications read
	code, notifList, _ := e.api(token, "GET", "/v1/notifications", nil)
	notifID := ""
	if arr, ok := any(notifList).([]any); ok && len(arr) > 0 {
		if m, ok := arr[0].(map[string]any); ok {
			notifID = jstr(m, "id")
		}
	} else if m, ok := any(notifList).(map[string]any); ok {
		if arr, ok := m["items"].([]any); ok && len(arr) > 0 {
			if mm, ok := arr[0].(map[string]any); ok {
				notifID = jstr(mm, "id")
			}
		}
	}
	if notifID == "" {
		notifID = "00000000-0000-0000-0000-000000000000"
	}
	e.api(token, "POST", "/v1/notifications/"+notifID+"/read", map[string]any{})
	// device token delete
	e.api(token, "DELETE", "/v1/me/device-tokens/rc-device-token-1234567890", nil)
	// scim token revoke
	if scimTokenID != "" {
		e.api(token, "POST", "/v1/scim/tokens/"+scimTokenID+"/revoke", map[string]any{})
	}
	// vat filing file
	// already handled vatFilingID

	// Stripe webhook direct signed call.
	ts := time.Now().Unix()
	bodyMap := map[string]any{"id": "evt_audit_" + e.uniq(), "type": "customer.subscription.created"}
	bodyBytes, _ := json.Marshal(bodyMap)
	mac := hmac.New(sha256.New, []byte(stripeSecret))
	mac.Write([]byte(fmt.Sprintf("%d.%s", ts, string(bodyBytes))))
	sig := hex.EncodeToString(mac.Sum(nil))
	header := fmt.Sprintf("t=%d,v1=%s", ts, sig)
	req := httptest.NewRequest("POST", "/v1/connectors/stripe/webhook/"+tid, strings.NewReader(string(bodyBytes)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Stripe-Signature", header)
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	e.recordRoute("POST", "/v1/connectors/stripe/webhook/{tenant_id}", rec.Code)

	// auth verify with inserted token.
	rawToken := "audit-verify-token-" + e.uniq()
	hash := auth.HashToken(rawToken)
	if e.store.Pool != nil {
		_, _ = e.store.Pool.Exec(e.ctx, `insert into auth_tokens (user_id, kind, token_hash, expires_at) values ($1, 'verify_email', $2, now() + interval '1 day')`, owner, hash)
	}
	e.api(token, "POST", "/v1/auth/verify", map[string]any{"token": rawToken})

	// Tenant lifecycle routes.
	e.api(token, "POST", "/v1/tenant/suspend", nil)
	e.api(token, "POST", "/v1/organizations/"+tid+"/restore", nil)
	e.api(token, "DELETE", "/v1/tenant", map[string]any{"confirm": "DELETE"})
	e.api(token, "GET", "/v1/organizations/"+tid+"/purge", nil)
	e.api(token, "POST", "/v1/organizations/"+tid+"/restore", nil)

	// auth password at end (revokes sessions, so keep last).
	e.api(token, "POST", "/v1/auth/password", map[string]any{"current_password": "AuditPass123!", "new_password": "AuditPass1234!"})
	// logout (public route).
	e.api("", "POST", "/v1/auth/logout", nil)

	return nil
}
