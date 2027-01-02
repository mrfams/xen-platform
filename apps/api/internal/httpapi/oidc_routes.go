package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"flow/api/internal/httpx"
	"flow/api/internal/oidc"
)

// Real OIDC sign-in (Authorization Code + PKCE).
//
// GET /v1/auth/oidc/login?next=/home
//   Creates state, nonce, and PKCE verifier. Stores them in a signed,
//   short-lived httpOnly cookie and redirects to the provider.
// GET /v1/auth/oidc/callback?code=...&state=...
//   Checks the signed cookie, exchanges the code with the verifier, verifies
//   the RS256 ID token (iss, aud, nonce, exp, email_verified), then issues a
//   normal Flow session cookie and redirects back to the web app.

const oidcCookieName = "flow_oidc"

type oidcState struct {
	State     string `json:"s"`
	Nonce     string `json:"n,omitempty"`
	Verifier  string `json:"v,omitempty"`
	Next      string `json:"x"`
	Tenant    string `json:"tid,omitempty"`
	RequestID string `json:"rq,omitempty"`
	Exp       int64  `json:"e"`
}

func (s *Server) oidcProvider() *oidc.Provider {
	issuer := strings.TrimRight(strings.TrimSpace(os.Getenv("FLOW_OIDC_ISSUER")), "/")
	clientID := strings.TrimSpace(os.Getenv("FLOW_OIDC_CLIENT_ID"))
	secret := strings.TrimSpace(os.Getenv("FLOW_OIDC_CLIENT_SECRET"))
	redirect := strings.TrimSpace(os.Getenv("FLOW_OIDC_REDIRECT_URL"))
	if s.App != nil {
		cfg := s.App.Cfg
		if cfg.OIDCIssuer != "" {
			issuer = cfg.OIDCIssuer
		}
		if cfg.OIDCClientID != "" {
			clientID = cfg.OIDCClientID
		}
		if cfg.OIDCClientSecret != "" {
			secret = cfg.OIDCClientSecret
		}
		if cfg.OIDCRedirectURL != "" {
			redirect = cfg.OIDCRedirectURL
		}
	}
	return oidc.New(issuer, clientID, secret, redirect)
}

func (s *Server) oidcStateKey() []byte {
	for _, k := range []string{
		strings.TrimSpace(os.Getenv("FLOW_OIDC_STATE_SECRET")),
		func() string {
			if s.App != nil {
				return s.App.Cfg.JWTSecret
			}
			return ""
		}(),
		strings.TrimSpace(os.Getenv("JWT_SECRET")),
	} {
		if k != "" {
			return []byte(k)
		}
	}
	return []byte("flow-dev-oidc-state-key")
}

func (s *Server) appURL() string {
	if s.App != nil && strings.TrimSpace(s.App.Cfg.AppURL) != "" {
		return strings.TrimRight(strings.TrimSpace(s.App.Cfg.AppURL), "/")
	}
	if v := strings.TrimRight(strings.TrimSpace(os.Getenv("APP_URL")), "/"); v != "" {
		return v
	}
	return "http://localhost:3000"
}

func signOIDCState(key []byte, st oidcState) (string, error) {
	b, err := json.Marshal(st)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding.EncodeToString(b)
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(enc))
	return enc + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func verifyOIDCState(key []byte, value string) (oidcState, bool) {
	parts := strings.Split(value, ".")
	if len(parts) != 2 {
		return oidcState{}, false
	}
	rawMac, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return oidcState{}, false
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(parts[0]))
	if !hmac.Equal(mac.Sum(nil), rawMac) {
		return oidcState{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return oidcState{}, false
	}
	var st oidcState
	if err := json.Unmarshal(raw, &st); err != nil {
		return oidcState{}, false
	}
	if st.Exp < time.Now().Unix() || st.State == "" {
		return oidcState{}, false
	}
	return st, true
}

func safeNext(next string) string {
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.Contains(next, "\\") {
		return "/home"
	}
	return next
}

func (s *Server) oidc(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/auth/oidc/login", func(w http.ResponseWriter, r *http.Request) {
		p := s.oidcProvider()
		if p == nil {
			http.Redirect(w, r, s.appURL()+"/login?error=oidc_not_configured", http.StatusFound)
			return
		}
		state, err1 := oidc.RandomToken(32)
		nonce, err2 := oidc.RandomToken(32)
		verifier, err3 := oidc.RandomToken(48)
		if err1 != nil || err2 != nil || err3 != nil {
			httpx.WriteError(w, httpx.Internal("could not start sign-in"))
			return
		}
		st := oidcState{State: state, Nonce: nonce, Verifier: verifier,
			Next: safeNext(r.URL.Query().Get("next")), Exp: time.Now().Add(10 * time.Minute).Unix()}
		cookieVal, err := signOIDCState(s.oidcStateKey(), st)
		if err != nil {
			httpx.WriteError(w, httpx.Internal("could not start sign-in"))
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name: oidcCookieName, Value: cookieVal, Path: "/v1/auth/oidc",
			HttpOnly: true, Secure: s.cookieSecure(r), SameSite: http.SameSiteNoneMode, MaxAge: 600,
		})
		authURL, err := p.AuthCodeURL(r.Context(), state, nonce, verifier)
		if err != nil {
			http.Redirect(w, r, s.appURL()+"/login?error=oidc_unavailable", http.StatusFound)
			return
		}
		http.Redirect(w, r, authURL, http.StatusFound)
	})

	mux.HandleFunc("GET /v1/auth/oidc/callback", func(w http.ResponseWriter, r *http.Request) {
		fail := func(code string) {
			http.SetCookie(w, &http.Cookie{Name: oidcCookieName, Value: "", Path: "/v1/auth/oidc", MaxAge: -1, HttpOnly: true, Secure: s.cookieSecure(r), SameSite: http.SameSiteNoneMode})
			http.Redirect(w, r, s.appURL()+"/login?error="+url.QueryEscape(code), http.StatusFound)
		}
		p := s.oidcProvider()
		if p == nil {
			fail("oidc_not_configured")
			return
		}
		if e := r.URL.Query().Get("error"); e != "" {
			fail("oidc_denied")
			return
		}
		c, err := r.Cookie(oidcCookieName)
		if err != nil || c.Value == "" {
			fail("oidc_state_missing")
			return
		}
		st, ok := verifyOIDCState(s.oidcStateKey(), c.Value)
		if !ok || st.Nonce == "" || st.Verifier == "" {
			fail("oidc_state_invalid")
			return
		}
		gotState := r.URL.Query().Get("state")
		if gotState == "" || subtle.ConstantTimeCompare([]byte(gotState), []byte(st.State)) != 1 {
			fail("oidc_state_mismatch")
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			fail("oidc_no_code")
			return
		}
		idToken, err := p.Exchange(r.Context(), code, st.Verifier)
		if err != nil {
			fail("oidc_exchange_failed")
			return
		}
		claims, err := p.VerifyIDToken(r.Context(), idToken, st.Nonce)
		if err != nil {
			fail("oidc_token_invalid")
			return
		}
		out, err := s.App.LoginWithVerifiedOIDC(r.Context(), claims.Email, claims.Sub, claims.Name)
		if err != nil {
			fail("oidc_no_account")
			return
		}
		s.setAuthCookies(w, r, out)
		http.SetCookie(w, &http.Cookie{Name: oidcCookieName, Value: "", Path: "/v1/auth/oidc", MaxAge: -1, HttpOnly: true, Secure: s.cookieSecure(r), SameSite: http.SameSiteNoneMode})
		http.Redirect(w, r, s.appURL()+st.Next, http.StatusFound)
	})
}
