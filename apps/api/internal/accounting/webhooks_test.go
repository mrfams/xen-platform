package accounting

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/db"
	"xeem/api/internal/httpx"
	"xeem/api/internal/migrations"
)

func TestValidateWebhookURL(t *testing.T) {
	good := []string{
		"https://hooks.example.com/xeem",
		"https://8.8.8.8/hook",
	}
	for _, u := range good {
		if err := ValidateWebhookURL(u); err != nil {
			t.Errorf("ValidateWebhookURL(%q) rejected: %v", u, err)
		}
	}
	bad := []string{
		"http://hooks.example.com/xeem",
		"https://localhost/hook",
		"https://app.localhost/hook",
		"https://db.internal/hook",
		"https://printer.local/hook",
		"https://127.0.0.1/hook",
		"https://10.0.0.5/hook",
		"https://172.16.4.2/hook",
		"https://192.168.1.10/hook",
		"https://169.254.169.254/latest/meta-data",
		"https://[::1]/hook",
		"https://[fc00::1]/hook",
		"https://user:pass@hooks.example.com/hook",
		"https:///nohost",
		"not-a-url",
		"",
	}
	for _, u := range bad {
		if err := ValidateWebhookURL(u); err == nil {
			t.Errorf("ValidateWebhookURL(%q) accepted, want error", u)
		}
	}
}

func TestValidWebhookEvent(t *testing.T) {
	for _, ok := range []string{"*", "invoice.created", "payroll.run.posted"} {
		if !validWebhookEvent(ok) {
			t.Errorf("validWebhookEvent(%q) = false", ok)
		}
	}
	for _, bad := range []string{"", "Invoice Created", "../x", "a/b", strings.Repeat("a", 81)} {
		if validWebhookEvent(bad) {
			t.Errorf("validWebhookEvent(%q) = true", bad)
		}
	}
}

// TestSignWebhook checks the signature against an independently computed
// HMAC-SHA256 over timestamp + "." + body.
func TestSignWebhook(t *testing.T) {
	body := []byte(`{"event":"invoice.created"}`)
	got := signWebhook("test-secret-123456", "1700000000", body)
	want := "sha256=1b58b4bb387efa2876e42b3dbbc6ded7e02d513c84493401925b1e7565baee0f"
	if got != want {
		t.Fatalf("signWebhook = %s, want %s", got, want)
	}
	mac := hmac.New(sha256.New, []byte("test-secret-123456"))
	mac.Write([]byte("1700000000."))
	mac.Write(body)
	if got != "sha256="+hex.EncodeToString(mac.Sum(nil)) {
		t.Fatal("signWebhook does not match direct HMAC")
	}
}

func TestWebhookBackoff(t *testing.T) {
	cases := map[int]time.Duration{0: time.Minute, 1: time.Minute, 2: 5 * time.Minute, 3: 30 * time.Minute, 4: 2 * time.Hour, 9: 2 * time.Hour}
	for in, want := range cases {
		if got := webhookBackoff(in); got != want {
			t.Errorf("webhookBackoff(%d) = %v, want %v", in, got, want)
		}
	}
}

// TestWebhookDeliveryDB proves the real delivery path against Postgres:
// create (auto secret), enqueue, signed HTTP send, failure backoff, failed
// state after 5 tries, replay, and success. Skipped without a test database.
func TestWebhookDeliveryDB(t *testing.T) {
	dbURL := os.Getenv("XEEM_TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("set XEEM_TEST_DATABASE_URL to run webhook delivery DB test")
	}
	t.Setenv("XEEM_WEBHOOK_ALLOW_PRIVATE", "1")
	ctx := context.Background()
	store, err := db.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer store.Close()
	if err := store.Migrate(ctx, migrations.FS, migrations.Dir); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	var tenantID string
	err = store.WithTenant(ctx, "", "", func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `insert into tenants (name, slug, country, currency) values ($1,$2,'US','USD') returning id::text`,
			"Webhook Test", "webhook-test-"+time.Now().Format("150405.000000")).Scan(&tenantID)
	})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	tctx := httpx.WithAuth(ctx, tenantID, "", "owner", "user")
	svc := &Service{Store: store}

	var fail atomic.Bool
	var gotSig, gotTS, gotEvent, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		gotSig = r.Header.Get("X-Xeem-Signature")
		gotTS = r.Header.Get("X-Xeem-Timestamp")
		gotEvent = r.Header.Get("X-Xeem-Event")
		if fail.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	// Reject bad input and accept a good webhook with a generated secret.
	if _, _, err := svc.CreateWebhook(tctx, WebhookInput{URL: "http://127.0.0.1/hook", Events: []string{"*"}}); err == nil {
		t.Fatal("http webhook URL was accepted")
	}
	secret := "local-test-secret-123456"
	whID, retSecret, err := svc.CreateWebhook(tctx, WebhookInput{URL: "https://hooks.example.com/xeem", Events: []string{"other.event"}})
	if err != nil || whID == "" || len(retSecret) != 64 {
		t.Fatalf("create webhook: id=%q secretLen=%d err=%v", whID, len(retSecret), err)
	}
	// Insert a local webhook row (http allowed only with the test env) so the
	// real HTTP delivery can run against httptest.
	var localID string
	err = store.WithTenant(ctx, tenantID, "", func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `insert into webhooks (tenant_id, url, events, secret, active) values ($1,$2,$3,$4,true) returning id::text`,
			tenantID, srv.URL, []string{"test.event"}, secret).Scan(&localID)
	})
	if err != nil {
		t.Fatalf("insert local webhook: %v", err)
	}
	if n, err := svc.EnqueueWebhookEvent(tctx, "test.event", map[string]any{"invoice": "INV-1", "amount_cents": 105000}); err != nil || n != 1 {
		t.Fatalf("enqueue: n=%d err=%v", n, err)
	}
	if _, err := svc.DeliverWebhooks(ctx, 10); err != nil {
		t.Fatalf("deliver: %v", err)
	}
	if gotEvent != "test.event" || gotTS == "" {
		t.Fatalf("missing headers: event=%q ts=%q", gotEvent, gotTS)
	}
	if gotSig != signWebhook(secret, gotTS, []byte(gotBody)) {
		t.Fatalf("signature mismatch: got %s body=%s", gotSig, gotBody)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(gotBody), &parsed); err != nil || parsed["event"] != "test.event" {
		t.Fatalf("bad body: %s (%v)", gotBody, err)
	}
	dels, err := svc.ListWebhookDeliveries(tctx, 10)
	if err != nil || len(dels) == 0 || dels[0]["status"] != "sent" {
		t.Fatalf("delivery not marked sent: %v %v", dels, err)
	}

	// Failure path: 500, pending with backoff; then force the 5th failure to
	// reach failed, replay, and succeed.
	if n, err := svc.EnqueueWebhookEvent(tctx, "test.event", map[string]any{"invoice": "INV-2"}); err != nil || n != 1 {
		t.Fatalf("enqueue 2: n=%d err=%v", n, err)
	}
	fail.Store(true)
	if _, err := svc.DeliverWebhooks(ctx, 10); err != nil {
		t.Fatalf("deliver fail: %v", err)
	}
	var delID, status string
	var attempts int
	var dueFuture bool
	err = store.WithTenant(ctx, tenantID, "", func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `select id::text, status, attempts, next_attempt_at > now() from webhook_deliveries order by created_at desc limit 1`).
			Scan(&delID, &status, &attempts, &dueFuture); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatalf("read delivery: %v", err)
	}
	if status != "pending" || attempts != 1 || !dueFuture {
		t.Fatalf("after failure: status=%s attempts=%d future=%v", status, attempts, dueFuture)
	}
	// The retry is not due yet, so a second tick claims nothing.
	if n, _ := svc.DeliverWebhooks(ctx, 10); n != 0 {
		t.Fatalf("backoff ignored: claimed %d", n)
	}
	// Simulate attempts 4 and due now; the next failure moves it to failed.
	err = store.WithTenant(ctx, tenantID, "", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `update webhook_deliveries set attempts=4, next_attempt_at=now() where id=$1`, delID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.DeliverWebhooks(ctx, 10); err != nil {
		t.Fatal(err)
	}
	err = store.WithTenant(ctx, tenantID, "", func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select status, attempts from webhook_deliveries where id=$1`, delID).Scan(&status, &attempts)
	})
	if err != nil || status != "failed" || attempts != 5 {
		t.Fatalf("after 5th failure: status=%s attempts=%d err=%v", status, attempts, err)
	}
	if err := svc.ReplayDelivery(tctx, delID); err != nil {
		t.Fatalf("replay: %v", err)
	}
	fail.Store(false)
	if _, err := svc.DeliverWebhooks(ctx, 10); err != nil {
		t.Fatal(err)
	}
	err = store.WithTenant(ctx, tenantID, "", func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select status, attempts from webhook_deliveries where id=$1`, delID).Scan(&status, &attempts)
	})
	if err != nil || status != "sent" || attempts != 1 {
		t.Fatalf("after replay: status=%s attempts=%d err=%v", status, attempts, err)
	}
}
