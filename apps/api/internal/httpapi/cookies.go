package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"

	"xeem/api/internal/app"
)

// setAuthCookies stores the session in httpOnly cookies and refreshes the
// readable double-submit CSRF cookie. Web clients never store tokens in
// localStorage, so an XSS bug cannot read or exfiltrate the session token.
func (s *Server) setAuthCookies(w http.ResponseWriter, r *http.Request, out app.AuthOutput) {
	if out.Token == "" && out.Refresh == "" {
		return
	}
	secure := s.cookieSecure(r)
	if out.Token != "" {
		http.SetCookie(w, &http.Cookie{
			Name: app.CookieSession, Value: out.Token, Path: "/",
			HttpOnly: true, Secure: secure, SameSite: http.SameSiteNoneMode, MaxAge: 15 * 60,
		})
	}
	if out.Refresh != "" {
		http.SetCookie(w, &http.Cookie{
			Name: app.CookieRefresh, Value: out.Refresh, Path: "/v1/auth",
			HttpOnly: true, Secure: secure, SameSite: http.SameSiteNoneMode, MaxAge: 7 * 24 * 3600,
		})
	}
	csrf := ""
	if c, err := r.Cookie(app.CookieCSRF); err == nil {
		csrf = c.Value
	}
	if csrf == "" {
		csrf = randomHex(32)
	}
	http.SetCookie(w, &http.Cookie{
		Name: app.CookieCSRF, Value: csrf, Path: "/",
		HttpOnly: false, Secure: secure, SameSite: http.SameSiteNoneMode, MaxAge: 7 * 24 * 3600,
	})
}

// clearAuthCookies removes the three session cookies.
func (s *Server) clearAuthCookies(w http.ResponseWriter, r *http.Request) {
	secure := s.cookieSecure(r)
	for _, c := range []struct {
		name string
		path string
	}{
		{app.CookieSession, "/"},
		{app.CookieRefresh, "/v1/auth"},
		{app.CookieCSRF, "/"},
	} {
		http.SetCookie(w, &http.Cookie{
			Name: c.name, Value: "", Path: c.path, MaxAge: -1,
			HttpOnly: c.name != app.CookieCSRF, Secure: secure, SameSite: http.SameSiteNoneMode,
		})
	}
}

func (s *Server) cookieSecure(r *http.Request) bool {
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		return true
	}
	return s.App != nil && s.App.Cfg.Env == "production"
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}
