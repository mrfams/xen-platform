package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"xeem/api/internal/httpx"
)

// TestCSRFCheck proves cookie-authenticated writes need the double-submit
// header, while Bearer clients and safe reads are exempt.
func TestCSRFCheck(t *testing.T) {
	cases := []struct {
		name    string
		method  string
		auth    string
		cookies []*http.Cookie
		header  string
		wantErr bool
	}{
		{"bearer post exempt", http.MethodPost, "Bearer tok", nil, "", false},
		{"get with cookie exempt", http.MethodGet, "", []*http.Cookie{{Name: CookieSession, Value: "t"}}, "", false},
		{"post no cookies exempt", http.MethodPost, "", nil, "", false},
		{"cookie post missing header", http.MethodPost, "", []*http.Cookie{{Name: CookieSession, Value: "t"}, {Name: CookieCSRF, Value: "c"}}, "", true},
		{"cookie post wrong header", http.MethodPost, "", []*http.Cookie{{Name: CookieSession, Value: "t"}, {Name: CookieCSRF, Value: "c"}}, "wrong", true},
		{"cookie post matching header", http.MethodPost, "", []*http.Cookie{{Name: CookieSession, Value: "t"}, {Name: CookieCSRF, Value: "c"}}, "c", false},
		{"refresh cookie delete missing header", http.MethodDelete, "", []*http.Cookie{{Name: CookieRefresh, Value: "r"}}, "", true},
		{"cookie without csrf cookie", http.MethodPatch, "", []*http.Cookie{{Name: CookieSession, Value: "t"}}, "c", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/v1/employees", nil)
			if tc.auth != "" {
				req.Header.Set("Authorization", tc.auth)
			}
			for _, c := range tc.cookies {
				req.AddCookie(c)
			}
			if tc.header != "" {
				req.Header.Set(CSRFHeader, tc.header)
			}
			err := csrfCheck(req)
			if tc.wantErr && err == nil {
				t.Fatal("expected an error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if err != nil {
				if e, ok := err.(*httpx.Error); !ok || e.Status != http.StatusForbidden {
					t.Fatalf("error = %v, want 403 *httpx.Error", err)
				}
			}
		})
	}
}
