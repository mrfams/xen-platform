package oidc

import (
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
	"strings"
	"testing"
	"time"
)

type testIdP struct {
	srv      *httptest.Server
	key      *rsa.PrivateKey
	issuer   string
	clientID string
	nonce    string
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func (idp *testIdP) sign(t *testing.T, alg, kid string, claims map[string]any) string {
	t.Helper()
	hb, _ := json.Marshal(map[string]any{"alg": alg, "typ": "JWT", "kid": kid})
	pb, _ := json.Marshal(claims)
	signingInput := b64(hb) + "." + b64(pb)
	if alg != "RS256" {
		return signingInput + ".AAAA"
	}
	sum := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, idp.key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return signingInput + "." + b64(sig)
}

func newTestIdP(t *testing.T) *testIdP {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	idp := &testIdP{key: key, clientID: "flow-client", nonce: "nonce-123"}
	mux := http.NewServeMux()
	idp.srv = httptest.NewServer(mux)
	idp.issuer = idp.srv.URL
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"issuer":                 idp.issuer,
			"authorization_endpoint": idp.issuer + "/authorize",
			"token_endpoint":         idp.issuer + "/token",
			"jwks_uri":               idp.issuer + "/jwks",
		})
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		n := base64.RawURLEncoding.EncodeToString(key.N.Bytes())
		e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes())
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]string{{"kty": "RSA", "kid": "k1", "alg": "RS256", "use": "sig", "n": n, "e": e}},
		})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("grant_type") != "authorization_code" || r.Form.Get("code") != "good-code" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if r.Form.Get("code_verifier") != "verifier-abc" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		claims := map[string]any{
			"iss": idp.issuer, "aud": idp.clientID, "sub": "user-1",
			"email": "User@Example.com", "email_verified": true,
			"nonce": idp.nonce, "exp": time.Now().Add(10 * time.Minute).Unix(),
			"iat": time.Now().Unix(),
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"id_token": idp.sign(t, "RS256", "k1", claims)})
	})
	t.Cleanup(idp.srv.Close)
	return idp
}

func goodClaims(idp *testIdP) map[string]any {
	return map[string]any{
		"iss": idp.issuer, "aud": idp.clientID, "sub": "user-1",
		"email": "User@Example.com", "email_verified": true,
		"nonce": idp.nonce, "exp": time.Now().Add(10 * time.Minute).Unix(),
		"iat": time.Now().Unix(),
	}
}

func TestAuthCodeURLHasPKCE(t *testing.T) {
	idp := newTestIdP(t)
	p := New(idp.issuer, idp.clientID, "secret", "https://app.example/v1/auth/oidc/callback")
	u, err := p.AuthCodeURL(context.Background(), "state-1", "nonce-123", "verifier-abc")
	if err != nil {
		t.Fatal(err)
	}
	parsed, _ := url.Parse(u)
	q := parsed.Query()
	if q.Get("code_challenge_method") != "S256" {
		t.Fatalf("challenge method = %q", q.Get("code_challenge_method"))
	}
	if q.Get("code_challenge") != PKCEChallenge("verifier-abc") {
		t.Fatalf("challenge mismatch: %q", q.Get("code_challenge"))
	}
	if q.Get("state") != "state-1" || q.Get("nonce") != "nonce-123" || q.Get("client_id") != idp.clientID {
		t.Fatalf("bad query: %v", q)
	}
}

func TestExchangeAndVerify(t *testing.T) {
	idp := newTestIdP(t)
	p := New(idp.issuer, idp.clientID, "secret", "https://app.example/cb")
	tok, err := p.Exchange(context.Background(), "good-code", "verifier-abc")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := p.VerifyIDToken(context.Background(), tok, "nonce-123")
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if claims.Email != "user@example.com" || claims.Sub != "user-1" || !claims.EmailVerified {
		t.Fatalf("claims = %+v", claims)
	}
	if _, err := p.Exchange(context.Background(), "bad-code", "verifier-abc"); err == nil {
		t.Fatal("bad code accepted")
	}
}

func TestVerifyRejectsBadTokens(t *testing.T) {
	idp := newTestIdP(t)
	p := New(idp.issuer, idp.clientID, "secret", "https://app.example/cb")
	ctx := context.Background()
	cases := []struct {
		name   string
		mutate func(c map[string]any)
		alg    string
		nonce  string
	}{
		{"wrong audience", func(c map[string]any) { c["aud"] = "other-app" }, "RS256", "nonce-123"},
		{"wrong nonce", func(c map[string]any) {}, "RS256", "other-nonce"},
		{"missing nonce check", func(c map[string]any) { c["nonce"] = "x" }, "RS256", "nonce-123"},
		{"expired", func(c map[string]any) { c["exp"] = time.Now().Add(-time.Hour).Unix() }, "RS256", "nonce-123"},
		{"wrong issuer", func(c map[string]any) { c["iss"] = "https://evil.example" }, "RS256", "nonce-123"},
		{"email not verified", func(c map[string]any) { c["email_verified"] = false }, "RS256", "nonce-123"},
		{"email_verified missing", func(c map[string]any) { delete(c, "email_verified") }, "RS256", "nonce-123"},
		{"no email", func(c map[string]any) { c["email"] = "" }, "RS256", "nonce-123"},
		{"alg none", func(c map[string]any) {}, "none", "nonce-123"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := goodClaims(idp)
			tc.mutate(c)
			tok := idp.sign(t, tc.alg, "k1", c)
			if _, err := p.VerifyIDToken(ctx, tok, tc.nonce); err == nil {
				t.Fatal("token accepted")
			}
		})
	}
	// Tampered signature.
	tok := idp.sign(t, "RS256", "k1", goodClaims(idp))
	parts := strings.Split(tok, ".")
	if _, err := p.VerifyIDToken(ctx, parts[0]+"."+parts[1]+".AAAA", "nonce-123"); err == nil {
		t.Fatal("tampered signature accepted")
	}
	// Audience as array containing the client id is valid.
	arr := goodClaims(idp)
	arr["aud"] = []string{"other", idp.clientID}
	if _, err := p.VerifyIDToken(ctx, idp.sign(t, "RS256", "k1", arr), "nonce-123"); err != nil {
		t.Fatalf("array audience rejected: %v", err)
	}
	_ = fmt.Sprint()
}
