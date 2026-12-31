package app

import "testing"

// TestStepUpRequired locks which routes need a fresh TOTP code.
func TestStepUpRequired(t *testing.T) {
	cases := []struct {
		method, path string
		want         bool
	}{
		{"GET", "/v1/tenant/export", true},
		{"DELETE", "/v1/tenant", true},
		{"POST", "/v1/tenant/suspend", true},
		{"POST", "/v1/api-keys", true},
		{"POST", "/v1/api-keys/abc/revoke", true},
		{"GET", "/v1/api-keys", false},
		{"DELETE", "/v1/organization", true},
		{"PATCH", "/v1/organization", false},
		{"POST", "/v1/ownership/transfers", true},
		{"POST", "/v1/ownership/transfers/1/accept", true},
		{"DELETE", "/v1/members/u1", true},
		{"POST", "/v1/members/u1/suspend", true},
		{"POST", "/v1/members/u1/restore", false},
		{"POST", "/v1/periods/p1/lock", true},
		{"POST", "/v1/pay-runs", false},
		{"GET", "/v1/employees", false},
		{"POST", "/v1/employees", false},
	}
	for _, c := range cases {
		if got := stepUpRequired(c.method, c.path); got != c.want {
			t.Errorf("stepUpRequired(%s %s) = %v, want %v", c.method, c.path, got, c.want)
		}
	}
}
