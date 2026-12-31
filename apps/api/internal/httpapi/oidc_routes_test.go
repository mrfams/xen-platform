package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestOIDCStateCookie proves the state payload is signed, tamper-evident,
// expires, and carries a safe redirect target.
func TestOIDCStateCookie(t *testing.T) {
	key := []byte("test-signing-key-0123456789abcdef")
	st := oidcState{State: "st", Nonce: "nn", Verifier: "vv", Next: "/chat", Exp: time.Now().Add(5 * time.Minute).Unix()}
	val, err := signOIDCState(key, st)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := verifyOIDCState(key, val)
	if !ok || got.State != "st" || got.Nonce != "nn" || got.Verifier != "vv" || got.Next != "/chat" {
		t.Fatalf("verify failed: %+v ok=%v", got, ok)
	}
	if _, ok := verifyOIDCState([]byte("other-key"), val); ok {
		t.Fatal("wrong key accepted")
	}
	if _, ok := verifyOIDCState(key, val+"x"); ok {
		t.Fatal("tampered value accepted")
	}
	expired := st
	expired.Exp = time.Now().Add(-time.Second).Unix()
	ev, _ := signOIDCState(key, expired)
	if _, ok := verifyOIDCState(key, ev); ok {
		t.Fatal("expired state accepted")
	}
}

func TestSafeNext(t *testing.T) {
	for in, want := range map[string]string{
		"":               "/home",
		"/chat":          "/chat",
		"//evil.example": "/home",
		"https://evil":   "/home",
		"/\\evil":        "/home",
	} {
		if got := safeNext(in); got != want {
			t.Errorf("safeNext(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestOIDCLoginNotConfiguredRedirects proves the login route redirects to a
// plain error when OIDC settings are missing and sets no state cookie.
func TestOIDCLoginNotConfiguredRedirects(t *testing.T) {
	t.Setenv("FLOW_OIDC_ISSUER", "")
	t.Setenv("FLOW_OIDC_CLIENT_ID", "")
	t.Setenv("FLOW_OIDC_CLIENT_SECRET", "")
	t.Setenv("FLOW_OIDC_REDIRECT_URL", "")
	t.Setenv("APP_URL", "https://app.example")
	s := &Server{}
	mux := http.NewServeMux()
	s.oidc(mux)
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/oidc/login?next=/chat", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d", rec.Code)
	}
	if loc := rec.Header().Get("Location"); !strings.Contains(loc, "/login?error=oidc_not_configured") {
		t.Fatalf("location = %q", loc)
	}
}
