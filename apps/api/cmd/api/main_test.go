package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestRequireInternalSecret proves the internal worker endpoint fails closed
// and accepts only the configured shared secret.
func TestRequireInternalSecret(t *testing.T) {
	secret := "test-internal-secret-0123456789abcdef"
	reached := false

	cases := []struct {
		name       string
		configured string
		header     string
		want       int
		wantReach  bool
	}{
		{"no secret configured", "", secret, http.StatusServiceUnavailable, false},
		{"missing header", secret, "", http.StatusUnauthorized, false},
		{"wrong header", secret, "not-the-secret", http.StatusUnauthorized, false},
		{"prefix header", secret, secret[:10], http.StatusUnauthorized, false},
		{"correct header", secret, secret, http.StatusOK, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reached = false
			h := requireInternalSecret(tc.configured, func(w http.ResponseWriter, r *http.Request) {
				reached = true
				w.WriteHeader(http.StatusOK)
			})
			req := httptest.NewRequest(http.MethodPost, "/internal/outbox/process", nil)
			if tc.header != "" {
				req.Header.Set(internalSecretHeader, tc.header)
			}
			rec := httptest.NewRecorder()
			h(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
			if reached != tc.wantReach {
				t.Fatalf("handler reached = %v, want %v", reached, tc.wantReach)
			}
		})
	}
}
