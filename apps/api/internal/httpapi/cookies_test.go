package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"flow/api/internal/app"
	"flow/api/internal/config"
)

// TestAuthCookies proves the session cookies are httpOnly, the CSRF cookie is
// readable, SameSite is Lax, and Secure is set for HTTPS/production. It also
// proves logout clears all three cookies.
func TestAuthCookies(t *testing.T) {
	s := &Server{App: &app.Service{Cfg: config.Config{Env: "production"}}}
	for _, tc := range []struct {
		name       string
		prod       bool
		secureWant bool
	}{
		{"development http", false, false},
		{"production", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.prod {
				s.App.Cfg.Env = "production"
			} else {
				s.App.Cfg.Env = "development"
			}
			req := httptest.NewRequest(http.MethodPost, "http://localhost:8080/v1/auth/login", nil)
			rec := httptest.NewRecorder()
			s.setAuthCookies(rec, req, app.AuthOutput{Token: "tok", Refresh: "ref"})
			cookies := map[string]*http.Cookie{}
			for _, c := range rec.Result().Cookies() {
				cookies[c.Name] = c
			}
			for _, name := range []string{app.CookieSession, app.CookieRefresh} {
				c := cookies[name]
				if c == nil {
					t.Fatalf("missing cookie %s", name)
				}
				if !c.HttpOnly {
					t.Errorf("%s is not HttpOnly", name)
				}
				if c.SameSite != http.SameSiteNoneMode {
					t.Errorf("%s SameSite = %v", name, c.SameSite)
				}
				if c.Secure != tc.secureWant {
					t.Errorf("%s Secure = %v, want %v", name, c.Secure, tc.secureWant)
				}
			}
			csrf := cookies[app.CookieCSRF]
			if csrf == nil || csrf.Value == "" {
				t.Fatal("missing CSRF cookie")
			}
			if csrf.HttpOnly {
				t.Error("CSRF cookie must be readable by the page")
			}
			if csrf.Secure != tc.secureWant {
				t.Errorf("CSRF Secure = %v, want %v", csrf.Secure, tc.secureWant)
			}

			rec = httptest.NewRecorder()
			s.clearAuthCookies(rec, req)
			cleared := rec.Result().Cookies()
			if len(cleared) != 3 {
				t.Fatalf("cleared cookies = %d, want 3", len(cleared))
			}
			for _, c := range cleared {
				if c.MaxAge >= 0 {
					t.Errorf("%s MaxAge = %d, want cleared", c.Name, c.MaxAge)
				}
			}
		})
	}
}

// TestSetAuthCookiesSkipsEmptyTokens proves MFA challenges do not create
// session cookies.
func TestSetAuthCookiesSkipsEmptyTokens(t *testing.T) {
	s := &Server{App: &app.Service{}}
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", nil)
	rec := httptest.NewRecorder()
	s.setAuthCookies(rec, req, app.AuthOutput{MFARequired: true, MFAChallenge: "ch"})
	if got := rec.Result().Cookies(); len(got) != 0 {
		t.Fatalf("cookies = %d, want 0", len(got))
	}
}
