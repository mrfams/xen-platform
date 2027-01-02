// Package samlsp is the Service Provider side of per-tenant SAML 2.0 SSO.
// It builds a login redirect for an identity provider, publishes this
// service's metadata, and verifies a signed SAML Response. Signature, issuer,
// audience, destination, conditions and the request id are all checked by the
// SAML library; this package adds the Xeem rules (email from the assertion and
// a small size guard).
package samlsp

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"net/url"
	"strings"

	"github.com/crewjam/saml"
	"github.com/crewjam/saml/samlsp"
)

// Config holds the Service Provider values for one tenant and its IdP.
type Config struct {
	EntityID    string // this service's entity id for the tenant
	ACSURL      string // where the IdP posts the SAML Response
	MetadataURL string // where this service publishes its metadata
	IdPEntityID string
	IdPSSOURL   string
	IdPCertPEM  string
}

// ParseCertificate reads one PEM certificate (the IdP signing certificate).
func ParseCertificate(pemStr string) (*x509.Certificate, error) {
	block, _ := pem.Decode([]byte(strings.TrimSpace(pemStr)))
	if block == nil {
		return nil, errors.New("certificate must be PEM encoded (BEGIN CERTIFICATE)")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, errors.New("certificate could not be read: " + err.Error())
	}
	return cert, nil
}

func esc(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func provider(cfg Config) (*saml.ServiceProvider, error) {
	if strings.TrimSpace(cfg.EntityID) == "" || strings.TrimSpace(cfg.IdPEntityID) == "" || strings.TrimSpace(cfg.IdPSSOURL) == "" {
		return nil, errors.New("SAML config is incomplete")
	}
	cert, err := ParseCertificate(cfg.IdPCertPEM)
	if err != nil {
		return nil, err
	}
	acs, err := url.Parse(cfg.ACSURL)
	if err != nil || acs.Host == "" {
		return nil, errors.New("ACS URL is not valid")
	}
	meta, err := url.Parse(cfg.MetadataURL)
	if err != nil || meta.Host == "" {
		return nil, errors.New("metadata URL is not valid")
	}
	idpXML := `<EntityDescriptor xmlns="urn:oasis:names:tc:SAML:2.0:metadata" entityID="` + esc(cfg.IdPEntityID) + `">` +
		`<IDPSSODescriptor protocolSupportEnumeration="urn:oasis:names:tc:SAML:2.0:protocol">` +
		`<KeyDescriptor use="signing"><KeyInfo xmlns="http://www.w3.org/2000/09/xmldsig#"><X509Data><X509Certificate>` +
		base64.StdEncoding.EncodeToString(cert.Raw) +
		`</X509Certificate></X509Data></KeyInfo></KeyDescriptor>` +
		`<SingleSignOnService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect" Location="` + esc(cfg.IdPSSOURL) + `"/>` +
		`<SingleSignOnService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST" Location="` + esc(cfg.IdPSSOURL) + `"/>` +
		`</IDPSSODescriptor></EntityDescriptor>`
	idpMeta, err := samlsp.ParseMetadata([]byte(idpXML))
	if err != nil {
		return nil, fmt.Errorf("IdP metadata could not be built: %w", err)
	}
	return &saml.ServiceProvider{
		EntityID:          cfg.EntityID,
		MetadataURL:       *meta,
		AcsURL:            *acs,
		IDPMetadata:       idpMeta,
		AuthnNameIDFormat: saml.EmailAddressNameIDFormat,
		AllowIDPInitiated: false,
		SignatureMethod:   "",
	}, nil
}

// MetadataXML returns this service's SPSSODescriptor metadata XML. The tenant
// admin gives this file or URL to their identity provider.
func MetadataXML(cfg Config) ([]byte, error) {
	sp, err := provider(cfg)
	if err != nil {
		return nil, err
	}
	raw, err := xml.MarshalIndent(sp.Metadata(), "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), raw...), nil
}

// RedirectURL builds the AuthnRequest redirect to the IdP for one login
// attempt. requestID goes into the request and is later required back in
// InResponseTo; relayState is signed state that returns with the response.
func RedirectURL(cfg Config, requestID, relayState string) (string, error) {
	if strings.TrimSpace(requestID) == "" {
		return "", errors.New("request id required")
	}
	sp, err := provider(cfg)
	if err != nil {
		return "", err
	}
	req, err := sp.MakeAuthenticationRequest(cfg.IdPSSOURL, saml.HTTPRedirectBinding, saml.HTTPPostBinding)
	if err != nil {
		return "", err
	}
	req.ID = requestID
	u, err := req.Redirect(relayState, sp)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

// EmailFromResponse verifies a base64 SAML Response and returns the signed-in
// email address. The response must be signed by the IdP certificate, must be
// for this service (audience and destination), must be in time, and must
// answer the request id from the login start.
func EmailFromResponse(cfg Config, samlResponseB64, expectedRequestID string) (string, error) {
	if strings.TrimSpace(expectedRequestID) == "" {
		return "", errors.New("request id required")
	}
	if len(samlResponseB64) == 0 || len(samlResponseB64) > 2<<20 {
		return "", errors.New("SAML Response is empty or too large")
	}
	sp, err := provider(cfg)
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(samlResponseB64))
	if err != nil {
		return "", errors.New("SAML Response is not valid base64")
	}
	assertion, err := sp.ParseXMLResponse(raw, []string{expectedRequestID}, sp.AcsURL)
	if err != nil {
		return "", err
	}
	email := emailFromAssertion(assertion)
	if email == "" {
		return "", errors.New("SAML assertion has no email address")
	}
	addr, perr := mail.ParseAddress(email)
	if perr != nil || !strings.EqualFold(addr.Address, email) {
		return "", errors.New("SAML assertion email is not valid")
	}
	return strings.ToLower(email), nil
}

func emailFromAssertion(a *saml.Assertion) string {
	if a == nil {
		return ""
	}
	// Attributes first: many IdPs set a NameID that is not an email.
	for _, st := range a.AttributeStatements {
		for _, attr := range st.Attributes {
			name := strings.ToLower(attr.Name)
			friendly := strings.ToLower(attr.FriendlyName)
			if name == "email" || name == "mail" || friendly == "email" || friendly == "mail" ||
				name == "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress" ||
				name == "urn:oid:0.9.2342.19200300.100.1.3" {
				for _, v := range attr.Values {
					if s := strings.TrimSpace(v.Value); s != "" {
						return s
					}
				}
			}
		}
	}
	if a.Subject != nil && a.Subject.NameID != nil {
		if s := strings.TrimSpace(a.Subject.NameID.Value); strings.Contains(s, "@") {
			return s
		}
	}
	return ""
}

var _ = http.StatusFound
