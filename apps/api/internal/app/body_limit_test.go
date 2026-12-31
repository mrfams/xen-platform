package app

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBodyLimitForRoutes(t *testing.T) {
	cases := []struct {
		method, path string
		want         int64
	}{
		{"GET", "/healthz", 0},
		{"POST", "/v1/auth/login", 32 << 10},
		{"POST", "/v1/auth/sso/saml/acs", 3 << 20},
		{"POST", "/v1/contact", 32 << 10},
		{"POST", "/v1/oauth/token", 64 << 10},
		{"PATCH", "/scim/v2/Users/1", 64 << 10},
		{"POST", "/v1/connectors/stripe/webhook/abc", 1 << 20},
		{"POST", "/v1/mcp", 1 << 20},
		{"POST", "/v1/imports", 2 << 20},
		{"POST", "/v1/invoices", 1 << 20},
	}
	for _, c := range cases {
		if got := BodyLimitFor(c.method, c.path); got != c.want {
			t.Errorf("%s %s: got %d, want %d", c.method, c.path, got, c.want)
		}
	}
}

func TestLimitRequestBodyRefusesLargeContentLength(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(strings.Repeat("x", 40<<10)))
	rec := httptest.NewRecorder()
	if limitRequestBody(rec, req) {
		t.Fatal("oversized auth body must be refused")
	}
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rec.Code)
	}
	// Small body passes and stays readable.
	req = httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(`{"email":"a@b.c"}`))
	rec = httptest.NewRecorder()
	if !limitRequestBody(rec, req) {
		t.Fatal("small body must pass")
	}
	b, _ := io.ReadAll(req.Body)
	if string(b) != `{"email":"a@b.c"}` {
		t.Fatalf("body = %s", b)
	}
	// A lying Content-Length (-1) is capped while reading.
	req = httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(strings.Repeat("x", 64<<10)))
	req.ContentLength = -1
	rec = httptest.NewRecorder()
	if !limitRequestBody(rec, req) {
		t.Fatal("unknown length must pass the pre-check")
	}
	if _, err := io.ReadAll(req.Body); err == nil {
		t.Fatal("reading past the cap must fail")
	}
}
