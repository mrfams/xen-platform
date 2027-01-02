package httpapi

import (
	"crypto/subtle"
	"net/http"
	"net/url"
	"strings"
	"time"

	"xeem/api/internal/app"
	"xeem/api/internal/httpx"
	"xeem/api/internal/oidc"
)

// Per-tenant OIDC single sign-on. Login starts from an email address:
// /v1/auth/sso/resolve says whether the email domain belongs to a tenant with
// SSO, /v1/auth/sso/start sends the browser to that tenant's IdP, and
// /v1/auth/sso/callback proves the ID token, checks active membership in that
// tenant, and issues the normal Xeem cookies.

const ssoCookieName = "xeem_sso"

type ssoState struct {
	State     string `json:"s"`
	Nonce     string `json:"n,omitempty"`
	Verifier  string `json:"v,omitempty"`
	Next      string `json:"x"`
	Tenant    string `json:"tid"`
	RequestID string `json:"rq,omitempty"`
	Exp       int64  `json:"e"`
}

func (s *Server) ssoCookie(r *http.Request) *http.Cookie {
	return &http.Cookie{
		Name: ssoCookieName, Path: "/v1/auth/sso",
		HttpOnly: true, Secure: s.cookieSecure(r), SameSite: http.SameSiteNoneMode, MaxAge: 600,
	}
}

func (s *Server) ssoCallbackURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if p := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); p == "https" || p == "http" {
		scheme = p
	}
	host := r.Host
	if h := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); h != "" {
		host = h
	}
	return scheme + "://" + host + "/v1/auth/sso/callback"
}

func (s *Server) ssoFail(w http.ResponseWriter, r *http.Request, code string) {
	http.SetCookie(w, &http.Cookie{
		Name: ssoCookieName, Value: "", Path: "/v1/auth/sso", MaxAge: -1,
		HttpOnly: true, Secure: s.cookieSecure(r), SameSite: http.SameSiteNoneMode,
	})
	http.Redirect(w, r, s.appURL()+"/login?error="+url.QueryEscape(code), http.StatusFound)
}

func (s *Server) sso(mux *http.ServeMux) {
	s.ssoSAML(mux)
	mux.HandleFunc("GET /v1/auth/sso/resolve", func(w http.ResponseWriter, r *http.Request) {
		email := strings.TrimSpace(r.URL.Query().Get("email"))
		tenantID, slug, enabled, err := s.App.ResolveSSODomain(r.Context(), email)
		if err != nil {
			httpx.WriteJSON(w, 200, map[string]any{"sso": false})
			return
		}
		if tenantID == "" || !enabled {
			httpx.WriteJSON(w, 200, map[string]any{"sso": false})
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"sso": true, "tenant_slug": slug})
	})

	mux.HandleFunc("GET /v1/auth/sso/start", func(w http.ResponseWriter, r *http.Request) {
		email := strings.TrimSpace(r.URL.Query().Get("email"))
		tenantID, _, enabled, err := s.App.ResolveSSODomain(r.Context(), email)
		if err != nil || tenantID == "" || !enabled {
			s.ssoFail(w, r, "sso_not_configured")
			return
		}
		protocol, _, perr := s.App.SSOSettings(r.Context(), tenantID)
		if perr != nil {
			s.ssoFail(w, r, "sso_not_configured")
			return
		}
		if protocol == "saml" {
			s.ssoStartSAML(w, r, tenantID)
			return
		}
		issuer, clientID, secret, on, err := s.App.SSOProviderConfig(r.Context(), tenantID)
		if err != nil || !on {
			s.ssoFail(w, r, "sso_not_configured")
			return
		}
		provider := oidc.New(issuer, clientID, secret, s.ssoCallbackURL(r))
		if provider == nil {
			s.ssoFail(w, r, "sso_not_configured")
			return
		}
		state, e1 := oidc.RandomToken(32)
		nonce, e2 := oidc.RandomToken(32)
		verifier, e3 := oidc.RandomToken(48)
		if e1 != nil || e2 != nil || e3 != nil {
			s.ssoFail(w, r, "sso_unavailable")
			return
		}
		st := ssoState{
			State: state, Nonce: nonce, Verifier: verifier, Tenant: tenantID,
			Next: safeNext(r.URL.Query().Get("next")), Exp: time.Now().Add(10 * time.Minute).Unix(),
		}
		val, err := signSSOState(s.oidcStateKey(), st)
		if err != nil {
			s.ssoFail(w, r, "sso_unavailable")
			return
		}
		c := s.ssoCookie(r)
		c.Value = val
		http.SetCookie(w, c)
		authURL, err := provider.AuthCodeURL(r.Context(), state, nonce, verifier)
		if err != nil {
			s.ssoFail(w, r, "sso_unavailable")
			return
		}
		http.Redirect(w, r, authURL, http.StatusFound)
	})

	mux.HandleFunc("GET /v1/auth/sso/callback", func(w http.ResponseWriter, r *http.Request) {
		if e := r.URL.Query().Get("error"); e != "" {
			s.ssoFail(w, r, "sso_denied")
			return
		}
		c, err := r.Cookie(ssoCookieName)
		if err != nil || c.Value == "" {
			s.ssoFail(w, r, "sso_state_missing")
			return
		}
		st, ok := verifySSOState(s.oidcStateKey(), c.Value)
		if !ok || st.Tenant == "" || st.Nonce == "" || st.Verifier == "" {
			s.ssoFail(w, r, "sso_state_invalid")
			return
		}
		got := r.URL.Query().Get("state")
		if got == "" || subtle.ConstantTimeCompare([]byte(got), []byte(st.State)) != 1 {
			s.ssoFail(w, r, "sso_state_mismatch")
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			s.ssoFail(w, r, "sso_no_code")
			return
		}
		issuer, clientID, secret, on, err := s.App.SSOProviderConfig(r.Context(), st.Tenant)
		if err != nil || !on {
			s.ssoFail(w, r, "sso_not_configured")
			return
		}
		provider := oidc.New(issuer, clientID, secret, s.ssoCallbackURL(r))
		if provider == nil {
			s.ssoFail(w, r, "sso_not_configured")
			return
		}
		idToken, err := provider.Exchange(r.Context(), code, st.Verifier)
		if err != nil {
			s.ssoFail(w, r, "sso_exchange_failed")
			return
		}
		claims, err := provider.VerifyIDToken(r.Context(), idToken, st.Nonce)
		if err != nil {
			s.ssoFail(w, r, "sso_token_invalid")
			return
		}
		out, err := s.App.LoginWithVerifiedOIDCForTenant(r.Context(), st.Tenant, claims.Email, claims.Sub)
		if err != nil {
			s.ssoFail(w, r, "sso_no_account")
			return
		}
		s.setAuthCookies(w, r, out)
		http.SetCookie(w, &http.Cookie{
			Name: ssoCookieName, Value: "", Path: "/v1/auth/sso", MaxAge: -1,
			HttpOnly: true, Secure: s.cookieSecure(r), SameSite: http.SameSiteNoneMode,
		})
		http.Redirect(w, r, s.appURL()+st.Next, http.StatusFound)
	})

	mux.HandleFunc("GET /v1/sso/config", func(w http.ResponseWriter, r *http.Request) {
		cfg, err := s.App.GetSSOConfig(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, cfg)
	})
	mux.HandleFunc("PUT /v1/sso/config", func(w http.ResponseWriter, r *http.Request) {
		var in app.SSOConfigInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		cfg, err := s.App.SaveSSOConfig(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, cfg)
	})
}

func signSSOState(key []byte, st ssoState) (string, error) {
	return signOIDCState(key, oidcState{State: st.State, Nonce: st.Nonce, Verifier: st.Verifier, Next: st.Next, Exp: st.Exp, Tenant: st.Tenant, RequestID: st.RequestID})
}

func verifySSOState(key []byte, value string) (ssoState, bool) {
	st, ok := verifyOIDCState(key, value)
	if !ok {
		return ssoState{}, false
	}
	return ssoState{State: st.State, Nonce: st.Nonce, Verifier: st.Verifier, Next: st.Next, Tenant: st.Tenant, RequestID: st.RequestID, Exp: st.Exp}, true
}
