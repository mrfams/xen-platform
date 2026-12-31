package samlsp

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"html"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/crewjam/saml"
	"github.com/crewjam/saml/logger"
	crewjamsamlsp "github.com/crewjam/saml/samlsp"
)

type testIdP struct {
	key  *rsa.PrivateKey
	cert *x509.Certificate
	pem  string
}

func newTestIdP(t *testing.T) testIdP {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test-idp"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pemStr := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	return testIdP{key: key, cert: cert, pem: pemStr}
}

type staticProvider struct{ meta *saml.EntityDescriptor }

func (p staticProvider) GetServiceProvider(_ *http.Request, _ string) (*saml.EntityDescriptor, error) {
	return p.meta, nil
}

type staticSession struct{ email string }

func (s staticSession) GetSession(_ http.ResponseWriter, _ *http.Request, _ *saml.IdpAuthnRequest) *saml.Session {
	now := time.Now()
	return &saml.Session{
		ID: "session-1", CreateTime: now, ExpireTime: now.Add(time.Hour),
		NameID: s.email, NameIDFormat: string(saml.EmailAddressNameIDFormat),
		UserEmail: s.email, UserName: s.email,
	}
}

func testConfig(t *testing.T, idp testIdP) Config {
	t.Helper()
	return Config{
		EntityID:    "https://api.example.test/saml/tenant-1",
		ACSURL:      "https://api.example.test/v1/auth/sso/saml/acs",
		MetadataURL: "https://api.example.test/v1/auth/saml/metadata",
		IdPEntityID: "https://idp.example.test/metadata",
		IdPSSOURL:   "https://idp.example.test/sso",
		IdPCertPEM:  idp.pem,
	}
}

// signedResponse runs a real SAML login against a crewjam/saml IdentityProvider
// with our test certificate: our redirect goes in, the IdP signs a response,
// we parse the posted form and verify it with our package.
func signedResponse(t *testing.T, cfg Config, idp testIdP, email, requestID, relay string) string {
	t.Helper()
	spMeta, err := MetadataXML(cfg)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := crewjamsamlsp.ParseMetadata(spMeta)
	if err != nil {
		t.Fatal(err)
	}
	metaURL, _ := url.Parse("https://idp.example.test/metadata")
	ssoURL, _ := url.Parse("https://idp.example.test/sso")
	idpEntity := &saml.IdentityProvider{
		Key:                     idp.key,
		Certificate:             idp.cert,
		Logger:                  logger.DefaultLogger,
		MetadataURL:             *metaURL,
		SSOURL:                  *ssoURL,
		ServiceProviderProvider: staticProvider{meta: parsed},
		SessionProvider:         staticSession{email: email},
	}
	redirect, err := RedirectURL(cfg, requestID, relay)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, redirect, nil)
	rec := httptest.NewRecorder()
	idpEntity.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("idp response: %d %s", rec.Code, rec.Body.String())
	}
	return extractForm(t, rec.Body.String(), "SAMLResponse")
}

var inputRe = regexp.MustCompile(`name="([^"]+)"\s+value="([^"]*)"`)

func extractForm(t *testing.T, body, want string) string {
	t.Helper()
	for _, m := range inputRe.FindAllStringSubmatch(body, -1) {
		if m[1] == want {
			return html.UnescapeString(m[2])
		}
	}
	t.Fatalf("form field %s not found in %s", want, body)
	return ""
}

func TestEmailFromSignedResponseAndRejections(t *testing.T) {
	idp := newTestIdP(t)
	cfg := testConfig(t, idp)
	resp := signedResponse(t, cfg, idp, "Ada.Lovelace@Example.test", "req-abc", "relay-state-1")
	got, err := EmailFromResponse(cfg, resp, "req-abc")
	if err != nil {
		t.Fatalf("valid response: %v", err)
	}
	if got != "ada.lovelace@example.test" {
		t.Fatalf("email = %q", got)
	}
	// Wrong request id (replay or unsolicited response) is refused.
	if _, err := EmailFromResponse(cfg, resp, "req-other"); err == nil {
		t.Fatal("wrong request id must fail")
	}
	// Tampered response must fail (signature check).
	raw, _ := base64.StdEncoding.DecodeString(resp)
	tampered := strings.Replace(string(raw), "Ada.Lovelace@Example.test", "eve@example.test", 1)
	if _, err := EmailFromResponse(cfg, base64.StdEncoding.EncodeToString([]byte(tampered)), "req-abc"); err == nil {
		t.Fatal("tampered response must fail")
	}
	// A different IdP certificate must fail.
	other := newTestIdP(t)
	badCfg := cfg
	badCfg.IdPCertPEM = other.pem
	if _, err := EmailFromResponse(badCfg, resp, "req-abc"); err == nil {
		t.Fatal("wrong IdP certificate must fail")
	}
}

func TestMetadataXMLHasEntityAndAcs(t *testing.T) {
	idp := newTestIdP(t)
	cfg := testConfig(t, idp)
	raw, err := MetadataXML(cfg)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if !strings.Contains(s, cfg.EntityID) || !strings.Contains(s, cfg.ACSURL) {
		t.Fatalf("metadata lacks entity or ACS: %s", s)
	}
	if _, err := crewjamsamlsp.ParseMetadata(raw); err != nil {
		t.Fatalf("metadata does not parse: %v", err)
	}
}

func TestRedirectURLContainsRequestAndRelay(t *testing.T) {
	idp := newTestIdP(t)
	cfg := testConfig(t, idp)
	u, err := RedirectURL(cfg, "req-xyz", "relay-1")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(u)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(u, cfg.IdPSSOURL) || parsed.Query().Get("RelayState") != "relay-1" || parsed.Query().Get("SAMLRequest") == "" {
		t.Fatalf("bad redirect: %s", u)
	}
}

func TestParseCertificateRejectsGarbage(t *testing.T) {
	if _, err := ParseCertificate("not a cert"); err == nil {
		t.Fatal("garbage cert must fail")
	}
	cert := newTestIdP(t)
	if _, err := ParseCertificate(cert.pem); err != nil {
		t.Fatalf("valid cert: %v", err)
	}
}
