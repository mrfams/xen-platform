package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"xeem/api/internal/accounting"
	"xeem/api/internal/app"
	"xeem/api/internal/config"
	"xeem/api/internal/db"
	"xeem/api/internal/hr"
	"xeem/api/internal/meta"
	"xeem/api/internal/migrations"
	"xeem/api/internal/payroll"
	"xeem/api/internal/rules"
)

// TestHTTPFoundationFlow proves Phase 1 over HTTP with the real middleware
// and a real Postgres database:
//
//	signup -> create organization -> structure (entity, department, team,
//	position, cost centre, project, location, headcount plan) -> invite a
//	colleague -> accept -> both see the same organization -> role change,
//	suspend, restore -> second organization + switch -> member removal ->
//	custom role lifecycle.
//
// It is skipped when XEEM_TEST_DATABASE_URL is unset.
func TestHTTPFoundationFlow(t *testing.T) {
	dbURL := os.Getenv("XEEM_TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("set XEEM_TEST_DATABASE_URL to run HTTP foundation flow test")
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
	mustCode := func(want int, method, path, token string, body any) []byte {
		t.Helper()
		code, raw := call(method, path, token, body)
		if code != want {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, code, want, raw)
		}
		return raw
	}
	type idOnly struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	create := func(path, token string, body any) idOnly {
		t.Helper()
		raw := mustCode(201, "POST", path, token, body)
		var out idOnly
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("%s response: %v", path, err)
		}
		if out.ID == "" {
			t.Fatalf("%s returned no id: %s", path, raw)
		}
		return out
	}

	// 1. Owner signs up.
	ownerEmail := "founder-" + tag + "@example.test"
	raw := mustCode(201, "POST", "/v1/auth/signup", "", map[string]any{
		"email": ownerEmail, "password": "StrongPass123!", "name": "Awa Founder",
	})
	var ownerAuth app.AuthOutput
	if err := json.Unmarshal(raw, &ownerAuth); err != nil {
		t.Fatal(err)
	}
	ownerToken := ownerAuth.Token
	if ownerToken == "" || ownerAuth.UserID == "" {
		t.Fatalf("signup did not return a token and user id: %s", raw)
	}

	// 2. Owner creates the organization (Gambia, GMD, Africa/Banjul).
	orgName := "Banjul Works " + tag
	org := create("/v1/organizations", ownerToken, map[string]any{
		"name": orgName, "org_type": "company", "country": "GM", "currency": "GMD",
		"timezone": "Africa/Banjul",
	})
	raw = mustCode(200, "GET", "/v1/organization", ownerToken, nil)
	var orgView app.OrgView
	if err := json.Unmarshal(raw, &orgView); err != nil {
		t.Fatal(err)
	}
	if orgView.ID != org.ID || orgView.Name != orgName || orgView.Country != "GM" || orgView.Currency != "GMD" {
		t.Fatalf("active organization wrong after create: %s", raw)
	}
	// The organization list has exactly this one membership.
	raw = mustCode(200, "GET", "/v1/organizations", ownerToken, nil)
	if !strings.Contains(string(raw), org.ID) {
		t.Fatalf("organization list missing new org: %s", raw)
	}

	// 3. Owner builds the organization structure.
	entity := create("/v1/entities", ownerToken, map[string]any{
		"code": "HO", "name": "Head Office", "legal_name": orgName,
		"country": "GM", "currency": "GMD", "timezone": "Africa/Banjul",
	})
	dept := create("/v1/departments", ownerToken, map[string]any{
		"name": "Operations", "code": "OPS",
	})
	team := create("/v1/teams", ownerToken, map[string]any{
		"name": "Payroll Team", "code": "PAY", "department_id": dept.ID,
	})
	pos := create("/v1/positions", ownerToken, map[string]any{
		"code": "POS-ACC", "title": "Accountant", "department_id": dept.ID,
		"entity_id": entity.ID, "capacity": 1,
	})
	cc := create("/v1/cost-centers", ownerToken, map[string]any{
		"code": "CC-FIN", "name": "Finance",
	})
	proj := create("/v1/projects", ownerToken, map[string]any{
		"code": "PRJ-KICKOFF", "name": "Kickoff",
	})
	loc := create("/v1/locations", ownerToken, map[string]any{
		"name": "Banjul HQ", "kind": "office", "country": "GM", "city": "Banjul",
	})
	mustCode(201, "POST", "/v1/headcount-plans", ownerToken, map[string]any{
		"department_id": dept.ID, "entity_id": entity.ID, "period_month": "2027-01",
		"planned": 3, "planned_cost_cents": 300000,
	})
	// Each list returns the item just created.
	for _, check := range []struct {
		path, marker string
	}{
		{"/v1/entities", entity.ID},
		{"/v1/departments", dept.ID},
		{"/v1/teams", team.ID},
		{"/v1/positions", pos.ID},
		{"/v1/cost-centers", cc.ID},
		{"/v1/projects", proj.ID},
		{"/v1/locations", loc.ID},
	} {
		raw = mustCode(200, "GET", check.path, ownerToken, nil)
		if !strings.Contains(string(raw), check.marker) {
			t.Fatalf("%s missing created item %s: %s", check.path, check.marker, raw)
		}
	}

	// 4. Owner invites a colleague as manager.
	colleagueEmail := "colleague-" + tag + "@example.test"
	raw = mustCode(201, "POST", "/v1/invitations", ownerToken, map[string]any{
		"email": colleagueEmail, "role": "manager", "kind": "email",
	})
	var invite app.InvitationView
	if err := json.Unmarshal(raw, &invite); err != nil {
		t.Fatal(err)
	}
	token := invite.InviteURL
	if i := strings.LastIndex(token, "/invite/"); i >= 0 {
		token = token[i+len("/invite/"):]
	}
	if token == "" {
		t.Fatalf("invitation has no token/url: %s", raw)
	}
	// Public preview works before sign-in.
	raw = mustCode(200, "GET", "/v1/invite/"+token, "", nil)
	if !strings.Contains(string(raw), orgName) {
		t.Fatalf("invite preview missing organization name: %s", raw)
	}
	// The colleague accepts by creating an account.
	raw = mustCode(200, "POST", "/v1/invite/"+token+"/accept", "", map[string]any{
		"name": "Modou Colleague", "email": colleagueEmail, "password": "StrongPass456!",
	})
	var accepted app.InviteAcceptResult
	if err := json.Unmarshal(raw, &accepted); err != nil {
		t.Fatal(err)
	}
	if !accepted.Joined || !accepted.NewAccount || accepted.Token == "" || accepted.UserID == "" {
		t.Fatalf("invite accept result wrong: %s", raw)
	}
	colleagueToken := accepted.Token
	// Both users see the same organization.
	raw = mustCode(200, "GET", "/v1/organization", colleagueToken, nil)
	if !strings.Contains(string(raw), orgName) {
		t.Fatalf("colleague not in invited organization: %s", raw)
	}
	raw = mustCode(200, "GET", "/v1/members", ownerToken, nil)
	if !strings.Contains(string(raw), ownerAuth.UserID) || !strings.Contains(string(raw), accepted.UserID) {
		t.Fatalf("member list missing owner or colleague: %s", raw)
	}

	// 5. Role change, suspend, restore.
	mustCode(200, "PATCH", "/v1/members/"+accepted.UserID, ownerToken, map[string]any{"role": "admin"})
	raw = mustCode(200, "GET", "/v1/members", ownerToken, nil)
	if !strings.Contains(string(raw), `"role":"admin"`) {
		t.Fatalf("role change not applied: %s", raw)
	}
	mustCode(200, "POST", "/v1/members/"+accepted.UserID+"/suspend", ownerToken, map[string]any{})
	code, _ := call("GET", "/v1/organization", colleagueToken, nil)
	if code == 200 {
		t.Fatalf("suspended member still reads the organization")
	}
	mustCode(200, "POST", "/v1/members/"+accepted.UserID+"/restore", ownerToken, map[string]any{})
	mustCode(200, "GET", "/v1/organization", colleagueToken, nil)

	// 6. A second organization and the switcher.
	secondName := "Banjul Branch " + tag
	second := create("/v1/organizations", ownerToken, map[string]any{
		"name": secondName, "org_type": "company", "country": "GM", "currency": "GMD",
		"timezone": "Africa/Banjul",
	})
	raw = mustCode(200, "POST", "/v1/auth/switch-org", ownerToken, map[string]any{"tenant_id": second.ID})
	if !strings.Contains(string(raw), second.ID) {
		t.Fatalf("switch-org response missing tenant: %s", raw)
	}
	raw = mustCode(200, "GET", "/v1/organization", ownerToken, nil)
	if !strings.Contains(string(raw), secondName) {
		t.Fatalf("organization did not switch: %s", raw)
	}
	// Switch back to the first organization.
	mustCode(200, "POST", "/v1/auth/switch-org", ownerToken, map[string]any{"tenant_id": org.ID})
	raw = mustCode(200, "GET", "/v1/organization", ownerToken, nil)
	if !strings.Contains(string(raw), orgName) {
		t.Fatalf("organization did not switch back: %s", raw)
	}

	// 7. Custom role lifecycle.
	raw = mustCode(201, "POST", "/v1/org/roles", ownerToken, map[string]any{
		"name": "Recruiter " + tag, "base_role": "employee", "permissions": []string{"people.read"},
	})
	var role struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(raw, &role); err != nil {
		t.Fatal(err)
	}
	if role.Key == "" {
		t.Fatalf("custom role returned no key: %s", raw)
	}
	raw = mustCode(200, "GET", "/v1/org/roles", ownerToken, nil)
	if !strings.Contains(string(raw), role.Key) {
		t.Fatalf("role list missing custom role: %s", raw)
	}
	mustCode(200, "PATCH", "/v1/org/roles/"+role.Key, ownerToken, map[string]any{
		"permissions": []string{"people.read", "people.manage"},
	})
	mustCode(200, "DELETE", "/v1/org/roles/"+role.Key, ownerToken, map[string]any{})

	// 8. Remove the colleague from the first organization.
	mustCode(200, "DELETE", "/v1/members/"+accepted.UserID, ownerToken, map[string]any{})
	code, _ = call("GET", "/v1/organization", colleagueToken, nil)
	if code == 200 {
		t.Fatalf("removed member still reads the organization")
	}
	raw = mustCode(200, "GET", "/v1/members", ownerToken, nil)
	if !strings.Contains(string(raw), accepted.UserID) {
		t.Fatalf("member list should keep the removed row for audit: %s", raw)
	}
}
