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

	"github.com/jackc/pgx/v5"

	"flow/api/internal/accounting"
	"flow/api/internal/app"
	"flow/api/internal/config"
	"flow/api/internal/db"
	"flow/api/internal/hr"
	"flow/api/internal/meta"
	"flow/api/internal/migrations"
	"flow/api/internal/payroll"
	"flow/api/internal/rules"
)

// TestTenantLifecycleHTTP proves company pause, close, and restore through the
// real middleware on a real database:
//   - a new company reads active;
//   - pause stops the company routes at once, and the company list shows the
//     paused state;
//   - an owner can restore it without an active company;
//   - close keeps the rows, keeps the company in the list for 30 days, and
//     can be restored;
//   - each change writes its audit row.
//
// Skipped when FLOW_TEST_DATABASE_URL is unset.
func TestTenantLifecycleHTTP(t *testing.T) {
	dbURL := os.Getenv("FLOW_TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("set FLOW_TEST_DATABASE_URL to run company lifecycle HTTP test")
	}
	if os.Getenv("FLOW_FIELD_KEY") == "" {
		_ = os.Setenv("FLOW_FIELD_KEY", strings.Repeat("ab", 32))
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
	handler := svc.Middleware((&Server{
		Store: store, App: svc,
		HR:      &hr.Service{Store: store, Meta: metaSvc},
		Payroll: &payroll.Service{Store: store, Rules: rulesSvc},
		Acct:    &accounting.Service{Store: store, Rules: rulesSvc},
		Rules:   rulesSvc, Meta: metaSvc,
	}).Routes())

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

	tag := fmt.Sprintf("%d", time.Now().UnixNano())
	code, raw := call("POST", "/v1/auth/signup", "", map[string]any{
		"email": "lifecycle-" + tag + "@example.test", "password": "StrongPass123!", "name": "Owner Lifecycle",
	})
	if code != 201 {
		t.Fatalf("signup: %d %s", code, raw)
	}
	var signed app.AuthOutput
	if err := json.Unmarshal(raw, &signed); err != nil {
		t.Fatal(err)
	}
	code, raw = call("POST", "/v1/organizations", signed.Token, map[string]any{
		"name": "Lifecycle Co " + tag, "country": "US", "currency": "USD",
	})
	if code != 201 {
		t.Fatalf("create org: %d %s", code, raw)
	}
	var org struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &org)
	if org.ID == "" {
		t.Fatalf("no tenant id: %s", raw)
	}

	statusOf := func() string {
		t.Helper()
		code, raw := call("GET", "/v1/tenant/lifecycle", signed.Token, nil)
		if code != 200 {
			t.Fatalf("lifecycle: %d %s", code, raw)
		}
		var out struct {
			Status string `json:"status"`
		}
		_ = json.Unmarshal(raw, &out)
		return out.Status
	}

	if got := statusOf(); got != "active" {
		t.Fatalf("new company status = %q, want active", got)
	}

	// Pause: the company routes stop at once.
	code, raw = call("POST", "/v1/tenant/suspend", signed.Token, nil)
	if code != 200 {
		t.Fatalf("suspend: %d %s", code, raw)
	}
	if code, raw := call("GET", "/v1/tenant/lifecycle", signed.Token, nil); code != 403 {
		t.Fatalf("lifecycle while paused = %d %s, want 403", code, raw)
	}
	// The company stays in the list, with its state, so people can see it.
	code, raw = call("GET", "/v1/organizations", signed.Token, nil)
	if code != 200 {
		t.Fatalf("list orgs: %d %s", code, raw)
	}
	var list []struct {
		TenantID string `json:"tenant_id"`
		Status   string `json:"status"`
	}
	_ = json.Unmarshal(raw, &list)
	found, paused := false, false
	for _, o := range list {
		if o.TenantID == org.ID {
			found = true
			paused = o.Status == "suspended"
		}
	}
	if !found || !paused {
		t.Fatalf("paused company not listed with its state: %s", raw)
	}

	// Restore works with no active company.
	code, raw = call("POST", "/v1/organizations/"+org.ID+"/restore", signed.Token, nil)
	if code != 200 {
		t.Fatalf("restore: %d %s", code, raw)
	}
	if got := statusOf(); got != "active" {
		t.Fatalf("status after restore = %q, want active", got)
	}

	// Close keeps the rows and starts the 30-day window.
	code, raw = call("DELETE", "/v1/tenant", signed.Token, map[string]any{"confirm": "DELETE"})
	if code != 200 {
		t.Fatalf("delete: %d %s", code, raw)
	}
	code, raw = call("GET", "/v1/organizations", signed.Token, nil)
	if code != 200 {
		t.Fatalf("list orgs after close: %d %s", code, raw)
	}
	list = nil
	_ = json.Unmarshal(raw, &list)
	listed := false
	for _, o := range list {
		if o.TenantID == org.ID && o.Status == "deleted" {
			listed = true
		}
	}
	if !listed {
		t.Fatalf("closed company must stay listable for 30 days: %s", raw)
	}
	// A second delete is refused: a closed company gives no active membership.
	// The caller restores it first, then closes it again if they still mean to.
	if code, raw := call("DELETE", "/v1/tenant", signed.Token, map[string]any{"confirm": "DELETE"}); code != 403 {
		t.Fatalf("second delete: want 403, got %d %s", code, raw)
	}
	// Restore the closed company.
	if code, raw := call("POST", "/v1/organizations/"+org.ID+"/restore", signed.Token, nil); code != 200 {
		t.Fatalf("restore closed: %d %s", code, raw)
	}
	if got := statusOf(); got != "active" {
		t.Fatalf("status after restore = %q, want active", got)
	}

	// Each change left an audit row with the old and new state.
	var audits int
	err = store.WithTenant(ctx, org.ID, signed.UserID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			select count(*) from audit_log
			where tenant_id=$1 and action in ('tenant.suspend','tenant.delete','tenant.restore')`,
			org.ID).Scan(&audits)
	})
	if err != nil {
		t.Fatalf("audit read: %v", err)
	}
	// suspend, restore, delete, refused second delete (no row), restore closed = 4 rows.
	if audits != 4 {
		t.Fatalf("lifecycle audit rows = %d, want 4", audits)
	}
}
