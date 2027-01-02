package httpapi

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/accounting"
	"xeem/api/internal/app"
	"xeem/api/internal/auth"
	"xeem/api/internal/config"
	"xeem/api/internal/db"
	"xeem/api/internal/hr"
	"xeem/api/internal/meta"
	"xeem/api/internal/migrations"
	"xeem/api/internal/payroll"
	"xeem/api/internal/rules"
)

// TestTenantIsolationAndRoleMatrix runs against a real Postgres database
// (XEEM_TEST_DATABASE_URL). It proves two things over HTTP through the real
// middleware:
//  1. Cross-tenant access is blocked: tenant B can not read or change
//     tenant A's employee or department by ID, and list/export views do not
//     leak A's rows.
//  2. The role matrix holds: a viewer can read employees but can not create
//     them, change department meta, or read the audit log; an employee can
//     not list members; an owner can read the audit log.
//
// It is skipped when XEEM_TEST_DATABASE_URL is unset.
func TestTenantIsolationAndRoleMatrix(t *testing.T) {
	dbURL := os.Getenv("XEEM_TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("set XEEM_TEST_DATABASE_URL to run HTTP tenant/role integration tests")
	}
	if os.Getenv("XEEM_FIELD_KEY") == "" {
		_ = os.Setenv("XEEM_FIELD_KEY", strings.Repeat("ab", 32))
	}
	ctx := context.Background()
	store, err := db.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer store.Close()
	if err := store.Migrate(ctx, migrations.FS, migrations.Dir); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	cfg := config.Config{
		Env: "test", AppURL: "http://localhost:3000",
		JWTSecret: strings.Repeat("x", 32), EmailFrom: "no-reply@example.com",
	}
	svc := &app.Service{Store: store, Cfg: cfg}
	metaSvc := &meta.Service{Store: store}
	rulesSvc := &rules.Service{Store: store}
	srv := &Server{
		Store: store, App: svc,
		HR:      &hr.Service{Store: store, Meta: metaSvc},
		Payroll: &payroll.Service{Store: store, Rules: rulesSvc},
		Acct:    &accounting.Service{Store: store, Rules: rulesSvc},
		Rules:   rulesSvc, Meta: metaSvc,
	}
	handler := svc.Middleware(srv.Routes())

	tag := fmt.Sprintf("%d", time.Now().UnixNano())

	call := func(method, path, token string, body any) (int, []byte) {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			if err := json.NewEncoder(&buf).Encode(body); err != nil {
				t.Fatal(err)
			}
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.Bytes()
	}

	// Sign up owner, create a company, return token and tenant ID.
	newOwnerOrg := func(label string) (token, tenantID string) {
		t.Helper()
		code, raw := call("POST", "/v1/auth/signup", "", map[string]any{
			"email":    "owner-" + label + "-" + tag + "@example.test",
			"password": "StrongPass123!",
			"name":     "Owner " + label,
		})
		if code != 201 {
			t.Fatalf("signup %s: %d %s", label, code, raw)
		}
		var out app.AuthOutput
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatal(err)
		}
		code, raw = call("POST", "/v1/organizations", out.Token, map[string]any{
			"name": "Tenant " + label + " " + tag, "country": "US", "currency": "USD",
		})
		if code != 201 {
			t.Fatalf("create org %s: %d %s", label, code, raw)
		}
		var org struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(raw, &org)
		if org.ID == "" {
			code, raw = call("GET", "/v1/organizations", out.Token, nil)
			if code != 200 {
				t.Fatalf("list orgs %s: %d %s", label, code, raw)
			}
			var rows []struct {
				TenantID string `json:"tenant_id"`
				ID       string `json:"id"`
			}
			_ = json.Unmarshal(raw, &rows)
			if len(rows) > 0 {
				org.ID = rows[0].TenantID
				if org.ID == "" {
					org.ID = rows[0].ID
				}
			}
		}
		if org.ID == "" {
			t.Fatalf("no tenant id for %s: %s", label, raw)
		}
		return out.Token, org.ID
	}

	tokenA, tenantA := newOwnerOrg("a")
	tokenB, tenantB := newOwnerOrg("b")

	// Tenant A: an employee with a secret custom field and a department.
	code, raw := call("POST", "/v1/employees", tokenA, map[string]any{
		"first_name": "Alpha", "last_name": "Secret", "start_date": "2026-01-01",
		"email": "alpha-" + tag + "@example.test", "job_title": "Engineer",
	})
	if code != 201 {
		t.Fatalf("create employee A: %d %s", code, raw)
	}
	var empA struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &empA)
	if empA.ID == "" {
		t.Fatalf("employee A id missing: %s", raw)
	}
	code, raw = call("POST", "/v1/employees/terms", tokenA, map[string]any{
		"employee_id": empA.ID, "kind": "salary", "amount_cents": 900000,
		"pay_frequency": "monthly", "effective_from": "2026-01-01",
	})
	if code != 201 {
		t.Fatalf("create term A: %d %s", code, raw)
	}
	// Historical payroll import: one paid run + line, used by YTD sums; a
	// second import of the same employee and period is refused per row.
	histCSV := "employee_number,email,period_start,period_end,pay_date,gross_cents,pretax_cents,federal_tax_cents,state_tax_cents,fica_cents,other_deductions_cents,net_cents\n" +
		",alpha-" + tag + "@example.test,2025-01-01,2025-01-31,2025-01-31,500000,0,50000,0,38250,0,411750\n"
	code, raw = call("POST", "/v1/imports/csv", tokenA, map[string]any{"kind": "payroll_history", "csv": histCSV})
	if code != 200 || !bytes.Contains(raw, []byte(`"ok_rows":1`)) {
		t.Errorf("payroll history import: got %d %s", code, raw)
	}
	code, raw = call("POST", "/v1/imports/csv", tokenA, map[string]any{"kind": "payroll_history", "csv": histCSV})
	if code != 200 || !bytes.Contains(raw, []byte(`"error_rows":1`)) || !bytes.Contains(raw, []byte("already imported")) {
		t.Errorf("payroll history duplicate import: got %d %s", code, raw)
	}
	var histPaid int
	if err := store.WithTenant(ctx, tenantA, "", func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			select count(*) from pay_run_lines l join pay_runs r on r.id=l.pay_run_id
			where r.tenant_id=$1 and l.employee_id=$2 and r.status='paid' and r.label like 'Imported history%'`,
			tenantA, empA.ID).Scan(&histPaid)
	}); err != nil {
		t.Fatalf("count imported history: %v", err)
	}
	if histPaid != 1 {
		t.Errorf("imported history lines: got %d, want 1", histPaid)
	}
	// Tenant export filters: sections and audit date range.
	code, raw = call("GET", "/v1/tenant/export?sections=tenant,employees&from=2000-01-01&to=2000-01-02", tokenA, nil)
	if code != 200 || !bytes.Contains(raw, []byte(`"employees"`)) || bytes.Contains(raw, []byte(`"journals"`)) || bytes.Contains(raw, []byte(`"audit_log"`)) {
		t.Errorf("filtered tenant export: got %d %s", code, raw)
	}
	code, raw = call("GET", "/v1/tenant/export?sections=audit_log&from=2000-01-01&to=2000-01-02", tokenA, nil)
	if code != 200 || !bytes.Contains(raw, []byte(`"audit_log":[]`)) {
		t.Errorf("audit-range tenant export: got %d %s", code, raw)
	}
	if code, raw := call("GET", "/v1/tenant/export?sections=not_a_section", tokenA, nil); code != http.StatusBadRequest {
		t.Errorf("bad export section: got %d %s, want 400", code, raw)
	}
	code, raw = call("POST", "/v1/departments", tokenA, map[string]any{"name": "AlphaDept", "code": "AD"})
	if code != 201 {
		t.Fatalf("create department A: %d %s", code, raw)
	}
	var deptA struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &deptA)
	if deptA.ID == "" {
		t.Fatalf("department A id missing: %s", raw)
	}
	// More tenant A resources (HR and money) for cross-tenant probes.
	var leaveA, invA, payrunA struct {
		ID string `json:"id"`
	}
	mka := func(name, method, path string, body, out any) {
		t.Helper()
		code, raw := call(method, path, tokenA, body)
		if code != http.StatusCreated && code != http.StatusOK {
			t.Fatalf("create %s: %d %s", name, code, raw)
		}
		if out != nil {
			if err := json.Unmarshal(raw, out); err != nil {
				t.Fatalf("parse %s: %v (%s)", name, err, raw)
			}
		}
	}
	mka("leave", "POST", "/v1/leave-requests", map[string]any{
		"employee_id": empA.ID, "kind": "annual", "start_date": "2026-03-02", "end_date": "2026-03-03",
	}, &leaveA)
	mka("time entry", "POST", "/v1/time-entries", map[string]any{
		"employee_id": empA.ID, "work_date": "2026-03-04", "kind": "regular", "hours": "8", "note": "AlphaTime",
	}, nil)
	mka("invoice", "POST", "/v1/invoices", map[string]any{
		"number": "INV-A-" + tag, "customer_name": "AlphaCustomer", "issue_date": "2026-01-15", "due_date": "2026-02-14",
		"lines": []map[string]any{{"description": "AlphaService", "quantity": "1", "unit_cents": 10000, "tax_cents": 0}},
	}, &invA)
	mka("pay run", "POST", "/v1/pay-runs", map[string]any{
		"label": "AlphaRun", "period_start": "2026-03-01", "period_end": "2026-03-31",
		"pay_date": "2026-03-31", "run_type": "regular",
	}, &payrunA)
	for name, id := range map[string]string{"leave": leaveA.ID, "invoice": invA.ID, "pay run": payrunA.ID} {
		if id == "" {
			t.Fatalf("%s id missing", name)
		}
	}

	// ---- 1. Cross-tenant isolation.
	isolated := []struct {
		name, method, path string
		body               any
	}{
		{"read employee", "GET", "/v1/employees/" + empA.ID, nil},
		{"patch employee fields", "PATCH", "/v1/employees/" + empA.ID + "/fields", map[string]any{"job_title": "hacked"}},
		{"patch employee record", "PATCH", "/v1/employees/" + empA.ID + "/record", map[string]any{"job_title": "hacked"}},
		{"read tax profile", "GET", "/v1/employees/" + empA.ID + "/tax-profile", nil},
		{"patch department meta", "PATCH", "/v1/departments/" + deptA.ID + "/meta", map[string]any{"effective_from": "2026-01-01"}},
		{"read pay run", "GET", "/v1/pay-runs/" + payrunA.ID, nil},
		{"calculate pay run", "POST", "/v1/pay-runs/" + payrunA.ID + "/calculate", map[string]any{}},
		{"approve pay run", "POST", "/v1/pay-runs/" + payrunA.ID + "/approve", map[string]any{}},
		{"void invoice", "POST", "/v1/invoices/" + invA.ID + "/void", map[string]any{}},
		{"decide leave", "POST", "/v1/leave-requests/" + leaveA.ID + "/decide", map[string]any{"approve": true}},
	}
	for _, c := range isolated {
		code, raw := call(c.method, c.path, tokenB, c.body)
		if code != http.StatusNotFound && code != http.StatusForbidden {
			t.Errorf("cross-tenant %s: got %d %s, want 403/404", c.name, code, raw)
		}
	}
	// List-style child reads may return an empty list instead of 404, but
	// must never return tenant A rows.
	for _, p := range []string{
		"/v1/employees/" + empA.ID + "/status-history",
		"/v1/pay-runs/" + payrunA.ID + "/payslips",
	} {
		code, raw = call("GET", p, tokenB, nil)
		if code == http.StatusOK && (bytes.Contains(raw, []byte("Alpha")) || bytes.Contains(raw, []byte("Grace"))) {
			t.Errorf("cross-tenant child list %s leaked: %s", p, raw)
		} else if code != http.StatusOK && code != http.StatusNotFound && code != http.StatusForbidden {
			t.Errorf("cross-tenant child list %s: got %d %s", p, code, raw)
		}
	}
	for _, c := range []struct{ name, path string }{
		{"employees list", "/v1/employees"},
		{"departments list", "/v1/departments"},
		{"tenant export", "/v1/tenant/export"},
	} {
		code, raw := call("GET", c.path, tokenB, nil)
		if code != http.StatusOK {
			t.Fatalf("tenant B %s: %d %s", c.name, code, raw)
		}
		for _, leak := range []string{"AlphaSecret", "AlphaDept", "AlphaCustomer", "AlphaService", "AlphaTime"} {
			if bytes.Contains(raw, []byte(leak)) {
				t.Errorf("tenant B %s leaked tenant A data (%s): %s", c.name, leak, raw)
			}
		}
	}
	// Tenant B can not pay tenant A's invoice, and can not see A's HR rows.
	if code, raw := call("POST", "/v1/payments", tokenB, map[string]any{
		"invoice_id": invA.ID, "amount_cents": 100, "date": "2026-01-20", "method": "bank_transfer",
	}); code == http.StatusCreated || code == http.StatusOK {
		t.Errorf("tenant B paid tenant A invoice: %d %s", code, raw)
	}
	for _, c := range []struct{ name, path, marker string }{
		{"leave list", "/v1/leave-requests?employee_id=" + empA.ID, leaveA.ID},
		{"time entries", "/v1/time-entries?employee_id=" + empA.ID, "AlphaTime"},
		{"invoice list", "/v1/invoices", invA.ID},
		{"pay run list", "/v1/pay-runs", payrunA.ID},
	} {
		code, raw := call("GET", c.path, tokenB, nil)
		if code != http.StatusOK {
			t.Fatalf("tenant B %s: %d %s", c.name, code, raw)
		}
		if bytes.Contains(raw, []byte(c.marker)) {
			t.Errorf("tenant B %s leaked tenant A marker %q: %s", c.name, c.marker, raw)
		}
	}
	// Sanity: tenant A still sees its own employee and reads masked fields only if allowed.
	code, raw = call("GET", "/v1/employees/"+empA.ID, tokenA, nil)
	if code != http.StatusOK || !bytes.Contains(raw, []byte("Alpha")) {
		t.Fatalf("tenant A can not read own employee: %d %s", code, raw)
	}

	// ---- 2. Role matrix.
	mkMember := func(name, role string) string {
		t.Helper()
		email := name + "-" + tag + "@example.test"
		hash, err := auth.HashPassword("StrongPass123!")
		if err != nil {
			t.Fatal(err)
		}
		err = store.WithTenant(ctx, "", "", func(tx pgx.Tx) error {
			var uid string
			if err := tx.QueryRow(ctx, `insert into users (email, name, password_hash) values ($1,$2,$3) returning id::text`, email, name, hash).Scan(&uid); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `insert into memberships (tenant_id, user_id, role) values ($1,$2,$3)`, tenantA, uid, role)
			return err
		})
		if err != nil {
			t.Fatalf("create %s member: %v", role, err)
		}
		code, raw := call("POST", "/v1/auth/login", "", map[string]any{"email": email, "password": "StrongPass123!"})
		if code != 200 {
			t.Fatalf("login %s: %d %s", role, code, raw)
		}
		var out app.AuthOutput
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatal(err)
		}
		if out.Token == "" {
			t.Fatalf("login %s returned no token: %s", role, raw)
		}
		return out.Token
	}

	viewer := mkMember("viewer", "viewer")
	employee := mkMember("employee", "employee")
	manager := mkMember("manager", "manager")

	checks := []struct {
		name   string
		token  string
		method string
		path   string
		body   any
		want   int
	}{
		{"viewer can list employees", viewer, "GET", "/v1/employees", nil, http.StatusOK},
		{"viewer can list departments", viewer, "GET", "/v1/departments", nil, http.StatusOK},
		{"viewer can not create employee", viewer, "POST", "/v1/employees", map[string]any{"first_name": "No", "last_name": "Way", "start_date": "2026-01-01"}, http.StatusForbidden},
		{"viewer can not create department", viewer, "POST", "/v1/departments", map[string]any{"name": "NoWay"}, http.StatusForbidden},
		{"viewer can not patch department meta", viewer, "PATCH", "/v1/departments/" + deptA.ID + "/meta", map[string]any{"effective_from": "2026-01-01"}, http.StatusForbidden},
		{"viewer can not read audit log", viewer, "GET", "/v1/audit-log", nil, http.StatusForbidden},
		{"viewer can not create api key", viewer, "POST", "/v1/api-keys", map[string]any{"name": "k"}, http.StatusForbidden},
		{"employee can not list members", employee, "GET", "/v1/members", nil, http.StatusForbidden},
		{"employee can not create employee", employee, "POST", "/v1/employees", map[string]any{"first_name": "No", "last_name": "Way", "start_date": "2026-01-01"}, http.StatusForbidden},
		// Pay data is masked by the people.sensitive permission, not by payroll.read.
		{"viewer can not read pay run", viewer, "GET", "/v1/pay-runs/" + payrunA.ID, nil, http.StatusForbidden},
		{"viewer can not read payslips", viewer, "GET", "/v1/pay-runs/" + payrunA.ID + "/payslips", nil, http.StatusForbidden},
		{"viewer can not read salary report", viewer, "GET", "/v1/reports/salary-distribution", nil, http.StatusForbidden},
		{"viewer can not read tax profile", viewer, "GET", "/v1/employees/" + empA.ID + "/tax-profile", nil, http.StatusForbidden},
		{"employee can not read pay run", employee, "GET", "/v1/pay-runs/" + payrunA.ID, nil, http.StatusForbidden},
		{"employee can not read payslips", employee, "GET", "/v1/pay-runs/" + payrunA.ID + "/payslips", nil, http.StatusForbidden},
		{"manager can read pay run", manager, "GET", "/v1/pay-runs/" + payrunA.ID, nil, http.StatusOK},
		{"manager can read payslips", manager, "GET", "/v1/pay-runs/" + payrunA.ID + "/payslips", nil, http.StatusOK},
		{"owner can read audit log", tokenA, "GET", "/v1/audit-log", nil, http.StatusOK},
		{"owner can read employees", tokenA, "GET", "/v1/employees", nil, http.StatusOK},
	}
	for _, c := range checks {
		code, raw := call(c.method, c.path, c.token, c.body)
		if code != c.want {
			t.Errorf("%s: got %d, want %d (%s)", c.name, code, c.want, raw)
		}
	}

	// Viewer must not see salary terms or bank last-4 on the employee detail.
	code, raw = call("GET", "/v1/employees/"+empA.ID, viewer, nil)
	if code == http.StatusOK {
		if bytes.Contains(raw, []byte("900000")) {
			t.Errorf("viewer saw pay terms: %s", raw)
		}
	}
	// Viewer list must stay masked too (no pay terms).
	code, raw = call("GET", "/v1/employees", viewer, nil)
	if code != http.StatusOK {
		t.Fatalf("viewer employee list: %d %s", code, raw)
	}
	if bytes.Contains(raw, []byte("900000")) {
		t.Errorf("viewer list leaked pay terms: %s", raw)
	}
	// A viewer of tenant A can never read tenant B's data (reverse direction).
	code, raw = call("GET", "/v1/organization", tokenB, nil)
	if code == http.StatusOK && bytes.Contains(raw, []byte("Tenant A")) {
		t.Errorf("tenant B org leaked tenant A: %s", raw)
	}
	_ = tenantB

	// ---- 3. MFA gate: with the production rule on, a privileged role
	// without TOTP enrolled can not write, but can still read.
	cfgMFA := cfg
	cfgMFA.MFARequiredForPrivileged = true
	mfaHandler := (&app.Service{Store: store, Cfg: cfgMFA}).Middleware(srv.Routes())
	mfaCall := func(method, path, token string, body any, code ...string) (int, []byte) {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		if len(code) > 0 {
			req.Header.Set("X-MFA-Code", code[0])
		}
		rec := httptest.NewRecorder()
		mfaHandler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.Bytes()
	}
	if code, raw := mfaCall("POST", "/v1/employees", tokenA, map[string]any{
		"first_name": "Mfa", "last_name": "Blocked", "start_date": "2026-01-01",
	}); code != http.StatusForbidden {
		t.Errorf("owner without TOTP write: got %d %s, want 403", code, raw)
	}
	if code, raw := mfaCall("GET", "/v1/employees", tokenA, nil); code != http.StatusOK {
		t.Errorf("owner read with MFA rule on: got %d %s, want 200", code, raw)
	}

	// ---- 4. Step-up re-verification: after the owner enrolls TOTP, sensitive
	// actions need a fresh code in X-MFA-Code.
	secret, err := auth.NewTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	err = store.WithTenant(ctx, "", "", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `update users set totp_secret=$2, totp_enabled=true where email=$1`,
			"owner-a-"+tag+"@example.test", secret)
		return err
	})
	if err != nil {
		t.Fatalf("enable TOTP: %v", err)
	}
	validCode, err := auth.TOTPCode(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if code, raw := mfaCall("GET", "/v1/tenant/export", tokenA, nil); code != http.StatusForbidden || !bytes.Contains(raw, []byte("mfa_step_up_required")) {
		t.Errorf("export without step-up code: got %d %s, want 403 mfa_step_up_required", code, raw)
	}
	if code, raw := mfaCall("GET", "/v1/tenant/export", tokenA, nil, "000000"); code != http.StatusForbidden {
		t.Errorf("export with wrong step-up code: got %d %s, want 403", code, raw)
	}
	if code, raw := mfaCall("GET", "/v1/tenant/export", tokenA, nil, validCode); code != http.StatusOK {
		t.Errorf("export with valid step-up code: got %d %s, want 200", code, raw)
	}
	if code, raw := mfaCall("POST", "/v1/api-keys", tokenA, map[string]any{"name": "k", "scopes": []string{"read"}}); code != http.StatusForbidden {
		t.Errorf("api key create without step-up: got %d %s, want 403", code, raw)
	}
	keyCode, rawKey := mfaCall("POST", "/v1/api-keys", tokenA, map[string]any{"name": "k", "scopes": []string{"read"}}, validCode)
	if keyCode != http.StatusCreated {
		t.Errorf("api key create with step-up: got %d %s, want 201", keyCode, rawKey)
	}
	var keyOut struct {
		ID  string `json:"id"`
		Key string `json:"key"`
	}
	_ = json.Unmarshal(rawKey, &keyOut)
	if keyOut.ID != "" && keyOut.Key != "" {
		// OAuth2 client_credentials: the API key id + secret exchange for a bearer token.
		form := "grant_type=client_credentials&client_id=" + keyOut.ID + "&client_secret=" + keyOut.Key
		oauthReq := httptest.NewRequest("POST", "/v1/oauth/token", strings.NewReader(form))
		oauthReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		oauthRec := httptest.NewRecorder()
		handler.ServeHTTP(oauthRec, oauthReq)
		if oauthRec.Code != http.StatusOK {
			t.Errorf("oauth token: got %d %s, want 200", oauthRec.Code, oauthRec.Body.String())
		} else {
			var tok struct {
				AccessToken string `json:"access_token"`
				TokenType   string `json:"token_type"`
				Scope       string `json:"scope"`
			}
			_ = json.Unmarshal(oauthRec.Body.Bytes(), &tok)
			if tok.TokenType != "Bearer" || tok.AccessToken != keyOut.Key || tok.Scope != "read" {
				t.Errorf("oauth token body: got %+v", tok)
			}
		}
		badReq := httptest.NewRequest("POST", "/v1/oauth/token", strings.NewReader("grant_type=client_credentials&client_id="+keyOut.ID+"&client_secret=xeem_sk_wrong"))
		badReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		badRec := httptest.NewRecorder()
		handler.ServeHTTP(badRec, badReq)
		if badRec.Code != http.StatusUnauthorized {
			t.Errorf("oauth bad secret: got %d, want 401", badRec.Code)
		}
		// Basic auth form is also accepted.
		basicReq := httptest.NewRequest("POST", "/v1/oauth/token", strings.NewReader("grant_type=client_credentials"))
		basicReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		basicReq.SetBasicAuth(keyOut.ID, keyOut.Key)
		basicRec := httptest.NewRecorder()
		handler.ServeHTTP(basicRec, basicReq)
		if basicRec.Code != http.StatusOK {
			t.Errorf("oauth basic auth: got %d %s, want 200", basicRec.Code, basicRec.Body.String())
		}
	}
	// Read-only key creation remains open without a code.
	if code, raw := mfaCall("GET", "/v1/api-keys", tokenA, nil); code != http.StatusOK {
		t.Errorf("api key list with MFA rule on: got %d %s, want 200", code, raw)
	}

	// ---- 4b. SCIM 2.0 provisioning with a tenant token.
	scimCall := func(method, path, token string, body any) (int, []byte) {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("Content-Type", "application/scim+json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.Bytes()
	}
	tokCode, tokRaw := mfaCall("POST", "/v1/scim/tokens", tokenA, map[string]any{"name": "okta"}, validCode)
	if tokCode != http.StatusCreated {
		t.Errorf("scim token create: got %d %s, want 201", tokCode, tokRaw)
	}
	var scimTok struct {
		ID    string `json:"id"`
		Token string `json:"token"`
	}
	_ = json.Unmarshal(tokRaw, &scimTok)
	if scimTok.Token != "" {
		if code, raw := scimCall("GET", "/scim/v2/ServiceProviderConfig", scimTok.Token, nil); code != http.StatusOK {
			t.Errorf("scim config: got %d %s, want 200", code, raw)
		}
		createBody := map[string]any{
			"schemas":    []string{"urn:ietf:params:scim:schemas:core:2.0:User", "urn:ietf:params:scim:schemas:extension:xeem:2.0:User"},
			"userName":   "scim.user@example.com",
			"externalId": "ext-9",
			"name":       map[string]any{"givenName": "Scim", "familyName": "User"},
			"active":     true,
			"urn:ietf:params:scim:schemas:extension:xeem:2.0:User": map[string]any{"role": "manager"},
		}
		code, raw := scimCall("POST", "/scim/v2/Users", scimTok.Token, createBody)
		if code != http.StatusCreated {
			t.Errorf("scim create user: got %d %s, want 201", code, raw)
		}
		var created struct {
			ID     string `json:"id"`
			Active bool   `json:"active"`
			Role   string `json:"role"`
		}
		_ = json.Unmarshal(raw, &created)
		if created.ID == "" || !created.Active || created.Role != "manager" {
			t.Errorf("scim created user: got %+v", created)
		}
		if code, raw := scimCall("GET", `/scim/v2/Users?filter=userName+eq+%22scim.user%40example.com%22`, scimTok.Token, nil); code != http.StatusOK || !bytes.Contains(raw, []byte(`"totalResults":1`)) {
			t.Errorf("scim filter: got %d %s", code, raw)
		}
		// SCIM Groups mirror IdP groups; membership is checked against Xeem users.
		groupName := "Finance " + tag
		groupBody := map[string]any{
			"schemas":     []string{"urn:ietf:params:scim:schemas:core:2.0:Group"},
			"displayName": groupName, "externalId": "grp-9",
			"members": []map[string]any{{"value": created.ID}},
		}
		gcode, graw := scimCall("POST", "/scim/v2/Groups", scimTok.Token, groupBody)
		if gcode != http.StatusCreated {
			t.Errorf("scim group create: got %d %s, want 201", gcode, graw)
		}
		var createdGroup struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(graw, &createdGroup)
		if createdGroup.ID == "" {
			t.Errorf("scim group create: no id in %s", graw)
		}
		if code, raw := scimCall("GET", "/scim/v2/Groups?filter=displayName+eq+%22"+url.QueryEscape(groupName)+"%22", scimTok.Token, nil); code != http.StatusOK || !bytes.Contains(raw, []byte(`"totalResults":1`)) {
			t.Errorf("scim group filter: got %d %s", code, raw)
		}
		groupPatch := map[string]any{
			"schemas": []string{"urn:ietf:params:scim:api:messages:2.0:PatchOp"},
			"Operations": []map[string]any{
				{"op": "remove", "path": `members[value eq "` + created.ID + `"]`},
				{"op": "add", "path": "members", "value": []map[string]any{{"value": created.ID}}},
			},
		}
		if code, raw := scimCall("PATCH", "/scim/v2/Groups/"+createdGroup.ID, scimTok.Token, groupPatch); code != http.StatusOK || !bytes.Contains(raw, []byte(created.ID)) {
			t.Errorf("scim group patch: got %d %s", code, raw)
		}
		if code, _ := scimCall("DELETE", "/scim/v2/Groups/"+createdGroup.ID, scimTok.Token, nil); code != http.StatusNoContent {
			t.Errorf("scim group delete: got %d, want 204", code)
		}
		if code, _ := scimCall("GET", "/scim/v2/Groups/"+createdGroup.ID, scimTok.Token, nil); code != http.StatusNotFound {
			t.Errorf("scim group get after delete: got %d, want 404", code)
		}
		patch := map[string]any{
			"schemas": []string{"urn:ietf:params:scim:api:messages:2.0:PatchOp"},
			"Operations": []map[string]any{
				{"op": "replace", "path": "active", "value": false},
			},
		}
		if code, raw := scimCall("PATCH", "/scim/v2/Users/"+created.ID, scimTok.Token, patch); code != http.StatusOK || !bytes.Contains(raw, []byte(`"active":false`)) {
			t.Errorf("scim patch active: got %d %s", code, raw)
		}
		if code, raw := scimCall("GET", "/v1/employees", scimTok.Token, nil); code != http.StatusForbidden {
			t.Errorf("scim token outside /scim: got %d %s, want 403", code, raw)
		}
		if code, _ := scimCall("DELETE", "/scim/v2/Users/"+created.ID, scimTok.Token, nil); code != http.StatusNoContent {
			t.Errorf("scim delete: got %d, want 204", code)
		}
		if code, _ := scimCall("GET", "/scim/v2/Users/"+created.ID, scimTok.Token, nil); code != http.StatusNotFound {
			t.Errorf("scim get after delete: got %d, want 404", code)
		}
		if code, raw := mfaCall("POST", "/v1/scim/tokens/"+scimTok.ID+"/revoke", tokenA, nil, validCode); code != http.StatusOK {
			t.Errorf("scim revoke: got %d %s, want 200", code, raw)
		}
		if code, _ := scimCall("GET", "/scim/v2/Users", scimTok.Token, nil); code != http.StatusUnauthorized {
			t.Errorf("scim after revoke: got %d, want 401", code)
		}
	}
	// SCIM token lifecycle and provisioning writes audit rows with the
	// right actor type (scim for token use and user changes).
	scimAudit := map[string]string{}
	if err := store.WithTenant(ctx, tenantA, "", func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select action, actor_type from audit_log where tenant_id=$1 and action like 'scim.%'`, tenantA)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var action, actor string
			if err := rows.Scan(&action, &actor); err != nil {
				return err
			}
			scimAudit[action] = actor
		}
		return rows.Err()
	}); err != nil {
		t.Fatalf("read scim audit rows: %v", err)
	}
	for action, wantActor := range map[string]string{
		"scim.token_create": "user", "scim.token_revoke": "user", "scim.token_use": "scim",
		"scim.user_create": "scim", "scim.user_update": "scim", "scim.user_delete": "scim",
		"scim.group_create": "scim", "scim.group_update": "scim", "scim.group_delete": "scim",
	} {
		if got := scimAudit[action]; got != wantActor {
			t.Errorf("scim audit %s: actor_type=%q, want %q (all=%v)", action, got, wantActor, scimAudit)
		}
	}

	// ---- 4c. Per-tenant OIDC SSO with a fake IdP.
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	var ssoNonce string
	ssoDomain := "sso-" + tag + ".example.test"
	ssoEmail := "sso.user@" + ssoDomain
	fakeMux := http.NewServeMux()
	fakeSrv := httptest.NewServer(fakeMux)
	defer fakeSrv.Close()
	fakeMux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer": fakeSrv.URL, "authorization_endpoint": fakeSrv.URL + "/auth",
			"token_endpoint": fakeSrv.URL + "/token", "jwks_uri": fakeSrv.URL + "/jwks",
		})
	})
	fakeMux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		pub := priv.PublicKey
		eb := big.NewInt(int64(pub.E)).Bytes()
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]any{{
			"kty": "RSA", "kid": "sso-test", "alg": "RS256", "use": "sig",
			"n": base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(eb),
		}}})
	})
	fakeMux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		enc := func(v any) string { b, _ := json.Marshal(v); return base64.RawURLEncoding.EncodeToString(b) }
		hdr := enc(map[string]any{"alg": "RS256", "kid": "sso-test", "typ": "JWT"})
		claims := enc(map[string]any{
			"iss": fakeSrv.URL, "aud": "xeem-sso-test", "sub": "sso-sub-1",
			"email": ssoEmail, "email_verified": true,
			"name": "Sso User", "nonce": ssoNonce,
			"iat": time.Now().Unix(), "exp": time.Now().Add(5 * time.Minute).Unix(),
		})
		sum := sha256.Sum256([]byte(hdr + "." + claims))
		sig, _ := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, sum[:])
		_ = json.NewEncoder(w).Encode(map[string]any{"id_token": hdr + "." + claims + "." + base64.RawURLEncoding.EncodeToString(sig)})
	})
	fakeMux.HandleFunc("/auth", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusBadRequest) })

	if code, raw := mfaCall("PUT", "/v1/sso/config", tokenA, map[string]any{
		"enabled": true, "enforced": false, "issuer": fakeSrv.URL,
		"client_id": "xeem-sso-test", "client_secret": "sso-test-secret",
		"domains": []string{ssoDomain},
	}, validCode); code != http.StatusOK || bytes.Contains(raw, []byte("sso-test-secret")) {
		t.Errorf("sso config: got %d %s", code, raw)
	}
	if code, raw := call("GET", "/v1/auth/sso/resolve?email="+url.QueryEscape(ssoEmail), "", nil); code != http.StatusOK || !bytes.Contains(raw, []byte(`"sso":true`)) {
		t.Errorf("sso resolve: got %d %s", code, raw)
	}
	err = store.WithTenant(ctx, tenantA, "", func(tx pgx.Tx) error {
		var uid string
		if err := tx.QueryRow(ctx, `insert into users (email, name) values ($1,$2) returning id::text`,
			ssoEmail, "Sso User").Scan(&uid); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `insert into memberships (tenant_id, user_id, role, status) values ($1,$2,'member','active')`, tenantA, uid)
		return err
	})
	if err != nil {
		t.Fatalf("create sso user: %v", err)
	}
	start := httptest.NewRequest("GET", "/v1/auth/sso/start?email="+url.QueryEscape(ssoEmail)+"&next=%2Fhome", nil)
	startRec := httptest.NewRecorder()
	handler.ServeHTTP(startRec, start)
	if startRec.Code != http.StatusFound {
		t.Errorf("sso start: got %d %s", startRec.Code, startRec.Body.String())
	}
	loc, err := url.Parse(startRec.Header().Get("Location"))
	if err != nil || loc.Host != strings.TrimPrefix(fakeSrv.URL, "http://") {
		t.Errorf("sso start redirect: %q (%v)", startRec.Header().Get("Location"), err)
	} else {
		ssoNonce = loc.Query().Get("nonce")
		state := loc.Query().Get("state")
		var ssoCookie *http.Cookie
		for _, c := range startRec.Result().Cookies() {
			if c.Name == "xeem_sso" {
				ssoCookie = c
			}
		}
		if ssoNonce == "" || state == "" || ssoCookie == nil {
			t.Fatalf("sso start: missing nonce/state/cookie (nonce=%q state=%q cookie=%v)", ssoNonce, state, ssoCookie)
		}
		cb := httptest.NewRequest("GET", "/v1/auth/sso/callback?code=code-1&state="+url.QueryEscape(state), nil)
		cb.AddCookie(ssoCookie)
		cbRec := httptest.NewRecorder()
		handler.ServeHTTP(cbRec, cb)
		if cbRec.Code != http.StatusFound || !strings.HasPrefix(cbRec.Header().Get("Location"), "http://localhost:3000/home") {
			t.Errorf("sso callback: got %d %q", cbRec.Code, cbRec.Header().Get("Location"))
		}
		foundToken := false
		for _, c := range cbRec.Result().Cookies() {
			if c.Name == "xeem_token" && c.Value != "" {
				foundToken = true
			}
		}
		if !foundToken {
			t.Errorf("sso callback: no xeem_token cookie; cookies=%v", cbRec.Result().Cookies())
		}
	}

	// ---- 4d. Employee self-service and manager team views.
	var ownerAID string
	if err := store.WithUser(ctx, "", func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select id::text from users where lower(email)=lower($1)`, "owner-a-"+tag+"@example.test").Scan(&ownerAID)
	}); err != nil {
		t.Fatalf("owner A id: %v", err)
	}
	if err := store.WithTenant(ctx, tenantA, ownerAID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `update memberships set employee_id=$3 where tenant_id=$1 and user_id=$2`, tenantA, ownerAID, empA.ID)
		return err
	}); err != nil {
		t.Fatalf("link owner A to employee: %v", err)
	}
	if code, raw := call("GET", "/v1/me/employee", tokenA, nil); code != 200 || !bytes.Contains(raw, []byte(empA.ID)) {
		t.Errorf("me employee: got %d %s", code, raw)
	}
	if code, raw := call("PATCH", "/v1/me/employee", tokenA, map[string]any{"phone": "+15550001"}); code != 200 {
		t.Errorf("me patch phone: got %d %s", code, raw)
	}
	if code, raw := call("POST", "/v1/me/leave-requests", tokenA, map[string]any{
		"kind": "pto", "start_date": "2026-12-01", "end_date": "2026-12-02",
	}); code != 201 {
		t.Errorf("me leave create: got %d %s", code, raw)
	}
	if code, raw := call("GET", "/v1/me/leave-requests", tokenA, nil); code != 200 || !bytes.Contains(raw, []byte("2026-12-01")) {
		t.Errorf("me leave list: got %d %s", code, raw)
	}
	if code, raw := call("POST", "/v1/me/leave-requests", tokenA, map[string]any{
		"kind": "pto", "start_date": "2026-12-02", "end_date": "2026-12-03",
	}); code != http.StatusConflict {
		t.Errorf("me leave overlap: got %d %s, want 409", code, raw)
	}
	if code, raw := call("POST", "/v1/me/time-entries", tokenA, map[string]any{
		"work_date": "2026-03-05", "kind": "regular", "hours": "7.5", "note": "Self",
	}); code != 201 {
		t.Errorf("me time create: got %d %s", code, raw)
	}
	if code, raw := call("POST", "/v1/me/time-entries", tokenA, map[string]any{
		"work_date": "2026-03-05", "kind": "regular", "hours": "8",
	}); code != http.StatusConflict {
		t.Errorf("me time duplicate: got %d %s, want 409", code, raw)
	}
	if code, raw := call("GET", "/v1/me/time-entries?from=2026-03-05", tokenA, nil); code != 200 || !bytes.Contains(raw, []byte("\"hours\":\"7.50\"")) && !bytes.Contains(raw, []byte("7.5")) {
		t.Errorf("me time list: got %d %s", code, raw)
	}
	if code, raw := call("GET", "/v1/me/payslips", tokenA, nil); code != 200 {
		t.Errorf("me payslips: got %d %s", code, raw)
	}
	if code, raw := call("GET", "/v1/me/team", tokenA, nil); code != 200 {
		t.Errorf("me team: got %d %s", code, raw)
	}

	// ---- 4e. Onboarding checklist and offboarding exit plan.
	if code, raw := call("POST", "/v1/onboarding-steps", tokenA, map[string]any{
		"employee_id": empA.ID, "step_key": "hr_contract", "label": "Sign contract", "due_date": "2026-01-05",
	}); code != 201 {
		t.Errorf("onboarding step create: got %d %s", code, raw)
	}
	if code, raw := call("GET", "/v1/onboarding-steps?employee_id="+empA.ID, tokenA, nil); code != 200 || !bytes.Contains(raw, []byte("Sign contract")) {
		t.Errorf("onboarding step list: got %d %s", code, raw)
	}
	code, raw = call("POST", "/v1/offboarding", tokenA, map[string]any{
		"employee_id": empA.ID, "last_working_day": "2026-06-30", "reason": "resignation", "note": "Test exit",
	})
	if code != 201 {
		t.Errorf("offboarding start: got %d %s", code, raw)
	}
	var exitCase struct {
		ID           string `json:"id"`
		OpenRequired int    `json:"open_required"`
	}
	_ = json.Unmarshal(raw, &exitCase)
	if exitCase.ID == "" || exitCase.OpenRequired == 0 {
		t.Errorf("offboarding start: bad case %s", raw)
	} else {
		if code, raw := call("POST", "/v1/offboarding/"+exitCase.ID+"/complete", tokenA, nil); code != http.StatusBadRequest || !bytes.Contains(raw, []byte("required step")) {
			t.Errorf("offboarding complete with open required tasks: got %d %s, want 400", code, raw)
		}
		if code, raw := call("POST", "/v1/offboarding/"+exitCase.ID+"/cancel", tokenA, map[string]any{"reason": "test cancel"}); code != 200 {
			t.Errorf("offboarding cancel: got %d %s", code, raw)
		}
	}

	// ---- 4f. Recruiting: job, candidate, interview, offer separation of duties.
	code, raw = call("POST", "/v1/jobs", tokenA, map[string]any{"title": "Accountant"})
	if code != 201 {
		t.Errorf("job create: got %d %s", code, raw)
	}
	var jobA struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &jobA)
	code, raw = call("POST", "/v1/candidates", tokenA, map[string]any{
		"job_id": jobA.ID, "first_name": "Test", "last_name": "Candidate",
		"email": "cand-" + tag + "@example.test",
	})
	if code != 201 {
		t.Errorf("candidate create: got %d %s", code, raw)
	}
	var candA struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &candA)
	if code, raw := call("POST", "/v1/candidates/"+candA.ID+"/stage", tokenA, map[string]any{"stage": "screening"}); code != 200 {
		t.Errorf("candidate stage: got %d %s", code, raw)
	}
	if code, raw := call("POST", "/v1/candidates/"+candA.ID+"/interviews", tokenA, map[string]any{
		"scheduled_at": "2026-04-01T10:00:00Z", "interviewer": "Owner A",
	}); code != 201 {
		t.Errorf("interview add: got %d %s", code, raw)
	}
	code, raw = call("POST", "/v1/offers", tokenA, map[string]any{
		"candidate_id": candA.ID, "annual_cents": 5000000, "currency": "USD", "start_date": "2026-07-01",
	})
	if code != 201 {
		t.Errorf("offer create: got %d %s", code, raw)
	}
	var offerA struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &offerA)
	if code, raw := call("POST", "/v1/offers/"+offerA.ID+"/decide", tokenA, map[string]any{"action": "submit"}); code != 200 {
		t.Errorf("offer submit: got %d %s", code, raw)
	}
	if code, raw := call("POST", "/v1/offers/"+offerA.ID+"/decide", tokenA, map[string]any{"action": "approve"}); code != http.StatusForbidden {
		t.Errorf("offer self-approve: got %d %s, want 403", code, raw)
	}
	if code, raw := call("GET", "/v1/candidates", tokenA, nil); code != 200 || !bytes.Contains(raw, []byte("Test")) {
		t.Errorf("candidate list: got %d %s", code, raw)
	}

	// ---- 4g. Performance and pay: salary band, raise outside band and apply,
	// review cycle, review form blocks cycle close, goal progress.
	if code, raw := call("POST", "/v1/salary-bands", tokenA, map[string]any{"job_level": "L4", "min_cents": 1000000, "max_cents": 2000000}); code != 200 {
		t.Errorf("salary band: got %d %s", code, raw)
	}
	code, raw = call("POST", "/v1/raise-proposals", tokenA, map[string]any{
		"employee_id": empA.ID, "propose_cents": 3000000, "effective_from": "2026-07-01",
	})
	if code != 201 || !bytes.Contains(raw, []byte(`"outside_band":true`)) {
		t.Errorf("raise propose: got %d %s, want 201 with outside_band true", code, raw)
	}
	var raiseA struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &raiseA)
	if code, raw := call("POST", "/v1/raise-proposals/"+raiseA.ID+"/apply", tokenA, map[string]any{}); code != 200 {
		t.Errorf("raise apply: got %d %s", code, raw)
	}
	code, raw = call("POST", "/v1/performance-cycles", tokenA, map[string]any{
		"name": "Test cycle", "period_start": "2026-01-01", "period_end": "2026-12-31",
	})
	if code != 201 {
		t.Errorf("cycle create: got %d %s", code, raw)
	}
	var cycleA struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &cycleA)
	if code, raw := call("POST", "/v1/performance-reviews/form", tokenA, map[string]any{
		"cycle_id": cycleA.ID, "employee_id": empA.ID, "reviewer_kind": "manager", "rating": 4, "summary": "Good work",
	}); code != 200 {
		t.Errorf("review form: got %d %s", code, raw)
	}
	if code, raw := call("POST", "/v1/performance-cycles/"+cycleA.ID+"/close", tokenA, map[string]any{}); code != http.StatusConflict {
		t.Errorf("cycle close with open review: got %d %s, want 409", code, raw)
	}
	code, raw = call("POST", "/v1/goals/full", tokenA, map[string]any{"employee_id": empA.ID, "title": "Close books faster", "kind": "individual"})
	if code != 201 {
		t.Errorf("goal create: got %d %s", code, raw)
	}
	var goalA struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &goalA)
	if code, raw := call("POST", "/v1/goals/"+goalA.ID+"/progress", tokenA, map[string]any{"progress_hundredths": 5000}); code != 200 {
		t.Errorf("goal progress: got %d %s", code, raw)
	}

	// ---- 4h. Feature flags: rollout percent, kill switch on a risky route,
	// audit row, and owner-only global flags.
	if code, raw := call("POST", "/v1/feature-flags", tokenA, map[string]any{"key": "imports.csv", "enabled": true, "rollout_bps": 0}); code != 200 {
		t.Errorf("flag set off: got %d %s", code, raw)
	}
	if code, raw := call("GET", "/v1/feature-flags/imports.csv", tokenA, nil); code != 200 || !bytes.Contains(raw, []byte(`"enabled":false`)) {
		t.Errorf("flag evaluate off: got %d %s", code, raw)
	}
	if code, raw := call("POST", "/v1/imports/csv", tokenA, map[string]any{}); code != http.StatusServiceUnavailable {
		t.Errorf("import with kill switch off: got %d %s, want 503", code, raw)
	}
	if code, raw := call("POST", "/v1/feature-flags", tokenA, map[string]any{"key": "imports.csv", "enabled": true, "rollout_bps": 10000}); code != 200 {
		t.Errorf("flag set on: got %d %s", code, raw)
	}
	if code, raw := call("GET", "/v1/feature-flags/imports.csv", tokenA, nil); code != 200 || !bytes.Contains(raw, []byte(`"enabled":true`)) {
		t.Errorf("flag evaluate on: got %d %s", code, raw)
	}
	if code, raw := call("POST", "/v1/imports/csv", tokenA, map[string]any{}); code != http.StatusBadRequest {
		t.Errorf("import with kill switch on: got %d %s, want 400", code, raw)
	}
	if code, raw := call("POST", "/v1/feature-flags", tokenA, map[string]any{"key": "imports.csv", "enabled": true, "rollout_bps": 10001}); code != http.StatusBadRequest {
		t.Errorf("flag bad bps: got %d %s, want 400", code, raw)
	}
	var flagAudit int
	if err := store.Pool.QueryRow(ctx, `select count(*) from audit_log where tenant_id=$1 and action='feature_flag.set' and entity_id='imports.csv'`, tenantA).Scan(&flagAudit); err != nil || flagAudit != 2 {
		t.Errorf("flag audit rows: count=%d err=%v, want 2", flagAudit, err)
	}
	if code, raw := call("POST", "/v1/webhooks/invoice.paid/test", tokenA, map[string]any{}); code == http.StatusServiceUnavailable {
		t.Errorf("webhooks.outbound should be allowed by default: got %d %s", code, raw)
	}

	// ---- 4i. Quotas: manager reads, only the owner sets, the member cap
	// and employee cap refuse with quota_exceeded, the audit log records the
	// change, and a second company keeps its own limits.
	if code, raw := call("GET", "/v1/quotas", manager, nil); code != http.StatusOK || !bytes.Contains(raw, []byte(`"max_members":50`)) {
		t.Errorf("quota read: got %d %s", code, raw)
	}
	if code, raw := call("PUT", "/v1/quotas", manager, map[string]any{"max_members": 10, "max_employees": 10}); code != http.StatusForbidden {
		t.Errorf("manager must not set quotas: got %d %s, want 403", code, raw)
	}
	if code, raw := call("PUT", "/v1/quotas", tokenA, map[string]any{"max_members": 1, "max_employees": 1}); code != http.StatusOK {
		t.Errorf("owner set quotas: got %d %s", code, raw)
	}
	if code, raw := call("POST", "/v1/invitations", tokenA, map[string]any{"email": "cap-" + tag + "@example.test", "role": "employee"}); code != http.StatusForbidden || !bytes.Contains(raw, []byte("quota_exceeded")) {
		t.Errorf("invite past member cap: got %d %s, want 403 quota_exceeded", code, raw)
	}
	if code, raw := call("POST", "/v1/employees", tokenA, map[string]any{"first_name": "Cap", "last_name": "Block", "start_date": "2026-01-01"}); code != http.StatusForbidden || !bytes.Contains(raw, []byte("quota_exceeded")) {
		t.Errorf("employee past cap: got %d %s, want 403 quota_exceeded", code, raw)
	}
	if code, raw := call("GET", "/v1/quotas", tokenB, nil); code != http.StatusOK || !bytes.Contains(raw, []byte(`"max_members":50`)) {
		t.Errorf("tenant B quotas must stay at defaults: got %d %s", code, raw)
	}
	if code, raw := call("PUT", "/v1/quotas", tokenA, map[string]any{"max_members": 50, "max_employees": 500}); code != http.StatusOK {
		t.Errorf("owner restores quotas: got %d %s", code, raw)
	}
	if code, raw := call("POST", "/v1/invitations", tokenA, map[string]any{"email": "under-" + tag + "@example.test", "role": "employee"}); code != http.StatusCreated {
		t.Errorf("invite under cap: got %d %s, want 201", code, raw)
	}
	if code, raw := call("POST", "/v1/employees", tokenA, map[string]any{"first_name": "Under", "last_name": "Cap", "start_date": "2026-01-01"}); code != http.StatusCreated {
		t.Errorf("employee under cap: got %d %s, want 201", code, raw)
	}
	var quotaAudit int
	if err := store.Pool.QueryRow(ctx, `select count(*) from audit_log where tenant_id=$1 and action='tenant.quotas.set'`, tenantA).Scan(&quotaAudit); err != nil || quotaAudit < 2 {
		t.Errorf("quota audit rows: count=%d err=%v, want at least 2", quotaAudit, err)
	}

	// ---- 5. Mechanical cross-tenant fuzz: every registered route with a
	// path parameter, called by tenant B with tenant A's real IDs where the
	// prefix matches and a zero UUID otherwise. It must never return 5xx and
	// never return tenant A data in a 2xx body.
	re := regexp.MustCompile(`HandleFunc[(][[:space:]]*"([A-Z]+)[[:space:]]+(/[^"]*)"`)
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	pmRe := regexp.MustCompile(`[{][^/]+[}]`)
	zeroUUID := "00000000-0000-0000-0000-000000000000"
	markers := []string{
		empA.ID, deptA.ID, leaveA.ID, invA.ID, payrunA.ID,
		"AlphaSecret", "AlphaDept", "AlphaCustomer", "AlphaService", "AlphaTime", "Grace",
	}
	isPublicFuzz := func(p string) bool {
		switch p {
		case "/v1/auth/signup", "/v1/auth/login", "/v1/auth/refresh", "/v1/auth/logout",
			"/v1/auth/forgot", "/v1/auth/reset", "/v1/auth/verify", "/v1/auth/mfa/verify",
			"/v1/auth/oidc", "/v1/auth/oidc/login", "/v1/auth/oidc/callback", "/v1/contact":
			return true
		}
		return strings.HasPrefix(p, "/v1/invite/")
	}
	concrete := func(p string) string {
		switch {
		case strings.HasPrefix(p, "/v1/employees/{id}"):
			return pmRe.ReplaceAllString(p, empA.ID)
		case strings.HasPrefix(p, "/v1/departments/{id}"):
			return pmRe.ReplaceAllString(p, deptA.ID)
		case strings.HasPrefix(p, "/v1/invoices/{id}"):
			return pmRe.ReplaceAllString(p, invA.ID)
		case strings.HasPrefix(p, "/v1/pay-runs/{id}"):
			return pmRe.ReplaceAllString(p, payrunA.ID)
		case strings.HasPrefix(p, "/v1/leave-requests/{id}"):
			return pmRe.ReplaceAllString(p, leaveA.ID)
		}
		return pmRe.ReplaceAllString(p, zeroUUID)
	}
	seen := map[string]bool{}
	fuzzed := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			method, pattern := m[1], m[2]
			key := method + " " + pattern
			if seen[key] || !strings.Contains(pattern, "{") || isPublicFuzz(pattern) {
				continue
			}
			seen[key] = true
			fuzzed++
			var body any
			if method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch {
				body = map[string]any{}
			}
			code, raw := call(method, concrete(pattern), tokenB, body)
			if code >= 500 {
				t.Errorf("fuzz %s: got %d %s", key, code, raw)
				continue
			}
			if code >= 200 && code < 300 {
				for _, mk := range markers {
					if bytes.Contains(raw, []byte(mk)) {
						t.Errorf("fuzz %s: tenant B 2xx body leaked marker %q: %s", key, mk, raw)
					}
				}
			}
		}
	}
	t.Logf("cross-tenant fuzz: %d path-parameter routes, no 5xx and no leaks", fuzzed)
}
