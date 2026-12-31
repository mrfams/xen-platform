package httpapi

import (
	"net/http"
	"strings"
	"time"

	"flow/api/internal/httpx"
	"flow/api/internal/oidc"
	"flow/api/internal/samlsp"
)

// Per-tenant SAML 2.0 single sign-on. Login starts from an email address like
// OIDC: /v1/auth/sso/start sends the browser to the tenant's IdP with a signed
// RelayState that carries the request id. The IdP posts the signed SAML
// Response to /v1/auth/sso/saml/acs. The ACS verifies the signature and the
// request id, then issues the normal Flow cookies. The tenant admin copies the
// metadata from /v1/auth/saml/metadata?domain=<email domain> into the IdP.

func (s *Server) samlBaseURL(r *http.Request) string {
	return strings.TrimSuffix(s.ssoCallbackURL(r), "/v1/auth/sso/callback")
}

func (s *Server) samlConfig(r *http.Request, tenantID string) (samlsp.Config, error) {
	idpEntity, idpSSO, cert, on, err := s.App.SSOSamlConfig(r.Context(), tenantID)
	if err != nil {
		return samlsp.Config{}, err
	}
	if !on || idpEntity == "" || idpSSO == "" || cert == "" {
		return samlsp.Config{}, httpx.BadRequest("SAML single sign-on is not configured for this organization")
	}
	base := s.samlBaseURL(r)
	return samlsp.Config{
		EntityID:    base + "/saml/" + tenantID,
		ACSURL:      base + "/v1/auth/sso/saml/acs",
		MetadataURL: base + "/v1/auth/saml/metadata",
		IdPEntityID: idpEntity,
		IdPSSOURL:   idpSSO,
		IdPCertPEM:  cert,
	}, nil
}

// ssoStartSAML makes the AuthnRequest and redirects to the tenant's IdP.
func (s *Server) ssoStartSAML(w http.ResponseWriter, r *http.Request, tenantID string) {
	cfg, err := s.samlConfig(r, tenantID)
	if err != nil {
		s.ssoFail(w, r, "sso_not_configured")
		return
	}
	state, e1 := oidc.RandomToken(32)
	rawID, e2 := oidc.RandomToken(24)
	if e1 != nil || e2 != nil {
		s.ssoFail(w, r, "sso_unavailable")
		return
	}
	// SAML ids must start with a letter; the prefix keeps them valid XML names.
	requestID := "req-" + rawID
	st := ssoState{
		State: state, Tenant: tenantID, RequestID: requestID,
		Next: safeNext(r.URL.Query().Get("next")), Exp: time.Now().Add(10 * time.Minute).Unix(),
	}
	relay, err := signSSOState(s.oidcStateKey(), st)
	if err != nil {
		s.ssoFail(w, r, "sso_unavailable")
		return
	}
	authURL, err := samlsp.RedirectURL(cfg, requestID, relay)
	if err != nil {
		s.ssoFail(w, r, "sso_unavailable")
		return
	}
	http.Redirect(w, r, authURL, http.StatusFound)
}

func (s *Server) ssoSAML(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/auth/saml/metadata", func(w http.ResponseWriter, r *http.Request) {
		domain := strings.TrimSpace(r.URL.Query().Get("domain"))
		if domain == "" {
			httpx.WriteError(w, httpx.BadRequest("domain required"))
			return
		}
		tenantID, _, enabled, err := s.App.ResolveSSODomainName(r.Context(), domain)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		if tenantID == "" || !enabled {
			httpx.WriteError(w, httpx.NotFound("no SAML single sign-on for this domain"))
			return
		}
		protocol, _, err := s.App.SSOSettings(r.Context(), tenantID)
		if err != nil || protocol != "saml" {
			httpx.WriteError(w, httpx.NotFound("no SAML single sign-on for this domain"))
			return
		}
		cfg, err := s.samlConfig(r, tenantID)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		raw, err := samlsp.MetadataXML(cfg)
		if err != nil {
			httpx.WriteError(w, httpx.BadRequest("SAML metadata could not be built: "+err.Error()))
			return
		}
		w.Header().Set("Content-Type", "application/samlmetadata+xml; charset=utf-8")
		_, _ = w.Write(raw)
	})

	mux.HandleFunc("POST /v1/auth/sso/saml/acs", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			s.ssoFail(w, r, "sso_denied")
			return
		}
		relay := r.PostFormValue("RelayState")
		st, ok := verifySSOState(s.oidcStateKey(), relay)
		if !ok || st.Tenant == "" || st.RequestID == "" {
			s.ssoFail(w, r, "sso_state_invalid")
			return
		}
		if st.Next == "" {
			st.Next = "/"
		}
		cfg, err := s.samlConfig(r, st.Tenant)
		if err != nil {
			s.ssoFail(w, r, "sso_not_configured")
			return
		}
		email, err := samlsp.EmailFromResponse(cfg, r.PostFormValue("SAMLResponse"), st.RequestID)
		if err != nil {
			s.ssoFail(w, r, "sso_token_invalid")
			return
		}
		out, err := s.App.LoginWithVerifiedOIDCForTenant(r.Context(), st.Tenant, email, "")
		if err != nil {
			s.ssoFail(w, r, "sso_no_account")
			return
		}
		s.setAuthCookies(w, r, out)
		http.Redirect(w, r, s.appURL()+st.Next, http.StatusFound)
	})
}
