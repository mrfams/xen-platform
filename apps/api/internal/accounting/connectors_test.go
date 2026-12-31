package accounting

import (
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"strings"
	"testing"
	"time"
)

func TestVerifyStripeSignature(t *testing.T) {
	now := time.Unix(1800000000, 0)
	secret := "whsec_test_secret"
	body := []byte(`{"id":"evt_1","type":"invoice.paid"}`)
	sign := func(ts string, b []byte) string {
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(ts + "." + string(b)))
		return hex.EncodeToString(mac.Sum(nil))
	}
	ts := "1800000000"
	header := "t=" + ts + ",v1=" + sign(ts, body)
	if err := VerifyStripeSignature(secret, header, body, now); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	// One of several v1 values matching is enough (secret rotation).
	if err := VerifyStripeSignature(secret, "t="+ts+",v1=deadbeef,v1="+sign(ts, body), body, now); err != nil {
		t.Fatalf("second v1 should pass: %v", err)
	}
	if err := VerifyStripeSignature("whsec_wrong", header, body, now); err == nil {
		t.Fatal("wrong secret must fail")
	}
	if err := VerifyStripeSignature(secret, header, []byte(`{"id":"evt_2"}`), now); err == nil {
		t.Fatal("changed body must fail")
	}
	old := "1799999000"
	if err := VerifyStripeSignature(secret, "t="+old+",v1="+sign(old, body), body, now); err == nil {
		t.Fatal("old timestamp must fail")
	}
	if err := VerifyStripeSignature(secret, "v1=abc", body, now); err == nil {
		t.Fatal("missing timestamp must fail")
	}
	if err := VerifyStripeSignature(secret, "t=abc,v1=abc", body, now); err == nil {
		t.Fatal("bad timestamp must fail")
	}
	if err := VerifyStripeSignature("", header, body, now); err == nil {
		t.Fatal("empty secret must fail")
	}
}

func testServiceAccountKey(t *testing.T) (string, *rsa.PrivateKey) {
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
		"type": "service_account", "client_email": "flow-sync@proj.iam.gserviceaccount.com",
		"private_key": pemStr, "token_uri": "https://oauth2.googleapis.com/token",
	})
	return string(raw), key
}

func TestGoogleServiceAccountAndJWT(t *testing.T) {
	raw, key := testServiceAccountKey(t)
	sa, err := ParseGoogleServiceAccount(raw)
	if err != nil {
		t.Fatalf("valid key rejected: %v", err)
	}
	if _, err := ParseGoogleServiceAccount(`{"type":"authorized_user"}`); err == nil {
		t.Fatal("non service account JSON must fail")
	}
	if _, err := ParseGoogleServiceAccount(`not json`); err == nil {
		t.Fatal("garbage must fail")
	}
	now := time.Unix(1800000000, 0)
	jwt, err := BuildGoogleJWT(sa, "admin@example.com", "scope-x", "https://oauth2.googleapis.com/token", now)
	if err != nil {
		t.Fatalf("jwt: %v", err)
	}
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		t.Fatalf("jwt parts = %d", len(parts))
	}
	headRaw, _ := base64.RawURLEncoding.DecodeString(parts[0])
	claimRaw, _ := base64.RawURLEncoding.DecodeString(parts[1])
	var head map[string]string
	var claims map[string]any
	_ = json.Unmarshal(headRaw, &head)
	_ = json.Unmarshal(claimRaw, &claims)
	if head["alg"] != "RS256" || claims["iss"] != sa.ClientEmail || claims["sub"] != "admin@example.com" || claims["scope"] != "scope-x" {
		t.Fatalf("bad jwt head/claims: %v %v", head, claims)
	}
	if int64(claims["exp"].(float64)) != now.Add(time.Hour).Unix() {
		t.Fatalf("exp = %v", claims["exp"])
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, sum[:], sig); err != nil {
		t.Fatalf("signature does not verify: %v", err)
	}
}
