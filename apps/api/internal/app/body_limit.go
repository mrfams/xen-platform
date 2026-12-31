package app

import (
	"net/http"
	"strings"
)

// BodyLimitFor returns the request body cap in bytes for a route. Small
// public and protocol routes get small caps; bulk imports get more room;
// everything else is capped at 1 MiB. 0 means the body is not read.
func BodyLimitFor(method, path string) int64 {
	switch {
	case path == "/healthz" || path == "/readyz":
		return 0
	case strings.HasPrefix(path, "/v1/auth/"), path == "/v1/contact", path == "/v1/signup":
		// SAML Responses are larger than a password login.
		if path == "/v1/auth/sso/saml/acs" {
			return 3 << 20
		}
		return 32 << 10
	case path == "/v1/oauth/token", strings.HasPrefix(path, "/scim/"):
		return 64 << 10
	case strings.HasPrefix(path, "/v1/connectors/stripe/webhook/"):
		return 1 << 20
	case strings.HasPrefix(path, "/v1/mcp"):
		return 1 << 20
	case strings.HasPrefix(path, "/v1/imports"):
		return 2 << 20
	default:
		return 1 << 20
	}
}

// limitRequestBody enforces the per-route body cap in the middleware so a
// handler never reads an unbounded body. A declared Content-Length over the
// cap is refused before any handler runs.
func limitRequestBody(w http.ResponseWriter, r *http.Request) bool {
	limit := BodyLimitFor(r.Method, r.URL.Path)
	if limit == 0 {
		return true
	}
	if r.ContentLength > limit {
		writeTooLarge(w)
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	return true
}

func writeTooLarge(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusRequestEntityTooLarge)
	_, _ = w.Write([]byte(`{"error":{"code":"payload_too_large","message":"request body is too large"}}`))
}
