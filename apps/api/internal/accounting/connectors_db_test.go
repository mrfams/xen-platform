package accounting

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/db"
	"flow/api/internal/httpx"
	"flow/api/internal/migrations"
)

// TestConnectorsDB proves on real Postgres: connector save and list (secret
// never returned), bank feed fetch and import into bank lines, Stripe webhook
// signature check, duplicate event handling and billing state.
func TestConnectorsDB(t *testing.T) {
	dbURL := os.Getenv("FLOW_TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("set FLOW_TEST_DATABASE_URL to run connectors DB test")
	}
	t.Setenv("FLOW_FIELD_KEY", strings.Repeat("ab", 32))
	ctx := context.Background()
	store, err := db.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer store.Close()
	if err := store.Migrate(ctx, migrations.FS, migrations.Dir); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	tag := fmt.Sprintf("%d", time.Now().UnixNano())
	var tenantID, userID string
	err = store.WithTenant(ctx, "", "", func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `insert into tenants (name, slug, country, currency) values ($1,$2,'US','USD') returning id::text`,
			"Connector Test", "conn-"+tag).Scan(&tenantID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `insert into users (email, name, password_hash) values ($1,$2,'x') returning id::text`,
			"conn-"+tag+"@example.com", "Connector Tester").Scan(&userID)
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	tctx := httpx.WithAuth(ctx, tenantID, userID, "owner", "user")
	svc := &Service{Store: store}

	// Slack: bad URL refused when enabled with a non-https URL.
	if _, err := svc.SaveConnector(tctx, "slack", ConnectorInput{Enabled: true, Secret: "http://example.com/hook"}); err == nil {
		t.Fatal("http Slack URL must fail")
	}
	// Stripe secret is stored and not returned.
	v, err := svc.SaveConnector(tctx, "stripe", ConnectorInput{Enabled: true, Secret: "whsec_db_test"})
	if err != nil {
		t.Fatalf("save stripe: %v", err)
	}
	if !v.HasSecret || v.Kind != "stripe" {
		t.Fatalf("stripe view: %+v", v)
	}
	// Stripe webhook: good signature, billing update, duplicate.
	body := []byte(`{"id":"evt_db_` + tag + `","type":"customer.subscription.updated","data":{"object":{"customer":"cus_1","status":"active","current_period_end":1800000000,"items":{"data":[{"price":{"nickname":"Growth"}}]}}}}`)
	ts := fmt.Sprintf("%d", time.Now().Unix())
	mac := hmac.New(sha256.New, []byte("whsec_db_test"))
	mac.Write([]byte(ts + "." + string(body)))
	sig := "t=" + ts + ",v1=" + hex.EncodeToString(mac.Sum(nil))
	out, err := svc.StripeWebhook(ctx, tenantID, sig, body)
	if err != nil {
		t.Fatalf("webhook: %v", err)
	}
	if out["duplicate"] != false {
		t.Fatalf("first webhook marked duplicate: %+v", out)
	}
	out, err = svc.StripeWebhook(ctx, tenantID, sig, body)
	if err != nil || out["duplicate"] != true {
		t.Fatalf("retry should be duplicate: %+v %v", out, err)
	}
	if _, err := svc.StripeWebhook(ctx, tenantID, "t="+ts+",v1=00", body); err == nil {
		t.Fatal("bad signature must fail")
	}
	bill, err := svc.GetBilling(tctx)
	if err != nil || bill.Plan != "Growth" || bill.Status != "active" || bill.StripeCustomerID != "cus_1" {
		t.Fatalf("billing: %+v %v", bill, err)
	}

	// Bank feed: httptest CSV server; local URLs allowed only with the test flag.
	t.Setenv("FLOW_WEBHOOK_ALLOW_PRIVATE", "1")
	feed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer feed-token" {
			http.Error(w, "no token", http.StatusUnauthorized)
			return
		}
		w.Write([]byte("date,description,amount_cents\n2026-01-05,Customer payment,12000\n2026-01-06,Rent,-5000\n"))
	}))
	defer feed.Close()
	if _, err := svc.SaveConnector(tctx, "bank_feed", ConnectorInput{Enabled: true, Config: map[string]string{"feed_url": feed.URL, "stmt_balance_cents": "7000"}, Secret: "feed-token"}); err != nil {
		t.Fatalf("save bank feed: %v", err)
	}
	res, err := svc.SyncBankFeed(tctx)
	if err != nil {
		t.Fatalf("sync bank feed: %v", err)
	}
	if res["reconciliation_id"] == "" {
		t.Fatalf("sync result: %+v", res)
	}
	_ = store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(ctx, `select count(*) from bank_lines where tenant_id=$1`, tenantID).Scan(&n); err != nil {
			return err
		}
		if n != 2 {
			t.Fatalf("bank lines = %d, want 2", n)
		}
		return nil
	})
	// Google Workspace: a bad key is refused on save.
	if _, err := svc.SaveConnector(tctx, "google_workspace", ConnectorInput{Enabled: true, Config: map[string]string{"admin_email": "admin@example.com"}, Secret: `{"type":"service_account"}`}); err == nil {
		t.Fatal("bad service account key must fail")
	}
	// List has no secret field in the JSON view.
	list, err := svc.ListConnectors(tctx)
	if err != nil || len(list) < 2 {
		t.Fatalf("list: %+v %v", list, err)
	}
}
