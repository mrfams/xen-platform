package push

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFCMMessageShape(t *testing.T) {
	raw, err := FCMMessage("tok-123", "Hello", "World", map[string]string{"kind": "test"})
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	msg := out["message"]
	if msg["token"] != "tok-123" {
		t.Fatalf("token: %v", msg["token"])
	}
	notif := msg["notification"].(map[string]any)
	if notif["title"] != "Hello" || notif["body"] != "World" {
		t.Fatalf("notification: %v", notif)
	}
	data := msg["data"].(map[string]any)
	if data["kind"] != "test" {
		t.Fatalf("data: %v", data)
	}
	raw, _ = FCMMessage("tok", "t", "b", nil)
	if strings.Contains(string(raw), `"data"`) {
		t.Fatalf("empty data must be omitted: %s", raw)
	}
}

func testFCMKey(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	pemStr := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	raw, _ := json.Marshal(map[string]string{
		"type": "service_account", "project_id": "flow-test", "client_email": "push@flow-test.iam.gserviceaccount.com",
		"private_key": pemStr, "token_uri": "https://oauth2.googleapis.com/token",
	})
	return string(raw)
}

// TestSendUsesFCMV1 swaps the HTTP transport so Send reaches a local fake
// Google token endpoint and fake FCM endpoint, without real network.
func TestSendWithFakeTransport(t *testing.T) {
	sa := testFCMKey(t)
	t.Setenv("FLOW_FCM_SERVICE_ACCOUNT", sa)
	sent := 0
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		rec := httptest.NewRecorder()
		switch {
		case strings.HasSuffix(r.URL.Path, "/token"):
			rec.WriteHeader(200)
			_, _ = rec.WriteString(`{"access_token":"abc","expires_in":3600}`)
		case strings.Contains(r.URL.Path, "/messages:send"):
			if r.Header.Get("Authorization") != "Bearer abc" {
				t.Errorf("bad auth header %q", r.Header.Get("Authorization"))
			}
			sent++
			rec.WriteHeader(200)
			_, _ = rec.WriteString(`{"name":"projects/flow-test/messages/1"}`)
		default:
			t.Errorf("unexpected request %s", r.URL.String())
			rec.WriteHeader(404)
		}
		return rec.Result(), nil
	})}
	svc := &Service{HTTPClient: client, Now: func() time.Time { return time.Unix(1800000000, 0) }}
	if err := svc.Send(context.Background(), "tok-123", "Hi", "There", nil); err != nil {
		t.Fatalf("send: %v", err)
	}
	if sent != 1 {
		t.Fatalf("sent = %d", sent)
	}
	// Failing FCM must return an error.
	badClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		rec := httptest.NewRecorder()
		if strings.HasSuffix(r.URL.Path, "/token") {
			_, _ = rec.WriteString(`{"access_token":"abc"}`)
		} else {
			rec.WriteHeader(500)
		}
		return rec.Result(), nil
	})}
	bad := &Service{HTTPClient: badClient}
	if err := bad.Send(context.Background(), "tok", "t", "b", nil); err == nil {
		t.Fatal("HTTP 500 from FCM must fail")
	}
	t.Setenv("FLOW_FCM_SERVICE_ACCOUNT", "")
	if err := svc.Send(context.Background(), "tok", "t", "b", nil); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("want ErrNotConfigured, got %v", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRegisterValidationWithoutDB(t *testing.T) {
	svc := &Service{}
	ctx := context.Background()
	if err := svc.Register(ctx, "t", "u", "short", "android"); err == nil {
		t.Fatal("short token must fail")
	}
	if err := svc.Register(ctx, "t", "u", strings.Repeat("a", 30), "windows"); err == nil {
		t.Fatal("bad platform must fail")
	}
}
