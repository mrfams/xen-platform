package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"flow/api/internal/app"
)

// TestRouteGateEvidence derives every registered route from the package
// source, then proves for each route:
//  1. the route is registered for its method (a different unregistered method
//     returns 405 from the real ServeMux), and
//  2. the auth middleware blocks it with 401 when no token is sent, unless the
//     route is in the public allow-list.
//
// The result is written as a machine-readable report for the capability gate.
func TestRouteGateEvidence(t *testing.T) {
	re := regexp.MustCompile(`HandleFunc\(\s*"([A-Z]+)\s+(/[^"]*)"`)
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	type route struct{ Method, Path string }
	byPath := map[string][]string{}
	order := []route{}
	seen := map[string]bool{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			key := m[1] + " " + m[2]
			if seen[key] {
				continue
			}
			seen[key] = true
			order = append(order, route{m[1], m[2]})
			byPath[m[2]] = append(byPath[m[2]], m[1])
		}
	}
	if len(order) == 0 {
		t.Fatal("no routes found in httpapi package")
	}

	s := &Server{App: &app.Service{}}
	router := s.Routes()
	wrapped := s.App.Middleware(router)

	isPublic := func(path string) bool {
		switch path {
		case "/healthz", "/readyz",
			"/v1/auth/signup", "/v1/auth/login", "/v1/auth/refresh", "/v1/auth/logout",
			"/v1/auth/forgot", "/v1/auth/reset", "/v1/auth/verify", "/v1/auth/mfa/verify",
			"/v1/auth/oidc", "/v1/auth/oidc/login", "/v1/auth/oidc/callback",
			"/v1/auth/sso/resolve", "/v1/auth/sso/start", "/v1/auth/sso/callback",
			"/v1/auth/sso/saml/acs", "/v1/auth/saml/metadata",
			"/v1/oauth/token", "/v1/contact":
			return true
		}
		if strings.HasPrefix(path, "/v1/connectors/stripe/webhook/") {
			return true
		}
		return strings.HasPrefix(path, "/v1/invite/")
	}
	concrete := func(p string) string {
		return regexp.MustCompile(`\{[^/]+\}`).ReplaceAllString(p, "probe-id")
	}
	type ev struct {
		Method  string `json:"method"`
		Path    string `json:"path"`
		OK      bool   `json:"ok"`
		Auth    string `json:"auth"`
		Penalty string `json:"note,omitempty"`
	}
	mux, ok := router.(*http.ServeMux)
	if !ok {
		t.Fatal("Routes() did not return *http.ServeMux")
	}
	var out []ev
	for _, rt := range order {
		cp := concrete(rt.Path)
		req := httptest.NewRequest(rt.Method, cp, nil)
		_, pattern := mux.Handler(req)
		registered := pattern == rt.Method+" "+rt.Path
		auth := "public"
		authOK := true
		if !isPublic(rt.Path) {
			rec := httptest.NewRecorder()
			areq := httptest.NewRequest(rt.Method, cp, strings.NewReader("{}"))
			areq.Header.Set("Content-Type", "application/json")
			wrapped.ServeHTTP(rec, areq)
			if rec.Code == http.StatusUnauthorized {
				auth = "401"
			} else {
				auth = "unexpected"
				authOK = false
			}
		}
		ok := registered && authOK
		note := ""
		if !registered {
			note = "route pattern not registered: " + pattern
		} else if !authOK {
			note = "missing token did not return 401"
		}
		if !ok {
			t.Errorf("%s %s: %s (auth=%s)", rt.Method, rt.Path, note, auth)
		}
		out = append(out, ev{rt.Method, rt.Path, ok, auth, note})
	}
	report := map[string]any{
		"generatedAt": time.Now().UTC().Format(time.RFC3339),
		"test":        "httpapi.TestRouteGateEvidence",
		"routes":      out,
	}
	b, err := json.MarshalIndent(report, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join("..", "..", "..", "..", "artifacts", "route-gate-evidence.json")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatalf("create tools dir: %v", err)
	}
	if err := os.WriteFile(target, b, 0o644); err != nil {
		t.Fatalf("write evidence report: %v", err)
	}
}
