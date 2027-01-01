package app

import "testing"

// TestMFAEnforced proves the MFA gate matrix: privileged roles need TOTP on
// writes when the rule is on; reads and other roles are not gated.
func TestMFAEnforced(t *testing.T) {
	cases := []struct {
		cfg  bool
		role string
		meth string
		want bool
	}{
		{true, "owner", "POST", true},
		{true, "admin", "PATCH", true},
		{true, "payroll_admin", "DELETE", true},
		{true, "security_admin", "PUT", true},
		{true, "admin", "GET", false},
		{true, "admin", "HEAD", false},
		{true, "manager", "POST", false},
		{true, "viewer", "POST", false},
		{true, "employee", "PATCH", false},
		{false, "owner", "POST", false},
		{false, "admin", "DELETE", false},
	}
	for _, c := range cases {
		if got := mfaEnforced(c.cfg, c.role, c.meth, ""); got != c.want {
			t.Errorf("mfaEnforced(%v, %q, %q) = %v, want %v", c.cfg, c.role, c.meth, got, c.want)
		}
	}
}

// TestPrivilegedRoleList locks the privileged role set.
func TestPrivilegedRoleList(t *testing.T) {
	priv := []string{"owner", "admin", "payroll_admin", "security_admin"}
	notPriv := []string{"manager", "employee", "viewer", "external", "custom_hr", ""}
	for _, r := range priv {
		if !isPrivilegedRole(r) {
			t.Errorf("%q must be privileged", r)
		}
	}
	for _, r := range notPriv {
		if isPrivilegedRole(r) {
			t.Errorf("%q must not be privileged", r)
		}
	}
}
