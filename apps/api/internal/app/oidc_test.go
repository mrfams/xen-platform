package app

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func b64url(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func makeToken(secret, email string, exp int64) string {
	header, _ := json.Marshal(map[string]any{"alg": "HS256", "typ": "JWT"})
	payload, _ := json.Marshal(map[string]any{
		"email": email, "sub": "sub-1", "iss": "https://issuer.example.com", "exp": exp,
	})
	signing := b64url(header) + "." + b64url(payload)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signing))
	return signing + "." + b64url(mac.Sum(nil))
}

func TestVerifyOIDCToken(t *testing.T) {
	t.Setenv("FLOW_OIDC_SECRET", "test-secret-for-oidc-signing")
	t.Setenv("FLOW_OIDC_ISSUER", "https://issuer.example.com")
	good := makeToken("test-secret-for-oidc-signing", "User@Example.com", time.Now().Add(time.Hour).Unix())
	claims, err := verifyOIDCToken(good)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Email != "user@example.com" {
		t.Fatalf("email %q", claims.Email)
	}
	expired := makeToken("test-secret-for-oidc-signing", "u@example.com", time.Now().Add(-time.Hour).Unix())
	if _, err := verifyOIDCToken(expired); err == nil {
		t.Fatal("expired token must fail")
	}
	wrongSecret := makeToken("other-secret", "u@example.com", time.Now().Add(time.Hour).Unix())
	if _, err := verifyOIDCToken(wrongSecret); err == nil {
		t.Fatal("wrong signature must fail")
	}
	if _, err := verifyOIDCToken("not-a-jwt"); err == nil {
		t.Fatal("garbage must fail")
	}
	algNone := b64url([]byte(`{"alg":"none"}`)) + "." + b64url([]byte(`{"email":"u@example.com","exp":9999999999}`)) + ".sig"
	if _, err := verifyOIDCToken(algNone); err == nil {
		t.Fatal("alg none must fail")
	}
	fmt.Println("oidc ok")
}
