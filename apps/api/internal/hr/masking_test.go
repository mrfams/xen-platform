package hr

import (
	"context"
	"reflect"
	"testing"

	"xeem/api/internal/httpx"
)

// TestSensitiveAllowed proves the masking rule for every caller class:
// agents never see sensitive data, linked employees see their own record,
// granular permissions decide for others, and direct calls fall back to rank.
func TestSensitiveAllowed(t *testing.T) {
	base := func(role, actor string) context.Context {
		return httpx.WithAuth(context.Background(), "t1", "u1", role, actor)
	}
	withPerms := func(role string, perms ...string) context.Context {
		ctx := httpx.WithAuth(context.Background(), "t1", "u1", role, "user")
		return httpx.WithPermissions(ctx, perms, 1, true)
	}
	cases := []struct {
		name   string
		ctx    context.Context
		linked string
		emp    string
		want   bool
	}{
		{"agent manager blocked", base("manager", "agent"), "e1", "e1", false},
		{"agent admin blocked", base("admin", "agent"), "e1", "e2", false},
		{"self via linked login", withPerms("employee", "people.read", "payroll.read"), "e1", "e1", true},
		{"other employee blocked", withPerms("employee", "people.read"), "e1", "e2", false},
		{"viewer without sensitive blocked", withPerms("viewer", "people.read", "payroll.read"), "", "e1", false},
		{"custom role with sensitive allowed", withPerms("custom_hr", "people.sensitive"), "", "e1", true},
		{"custom role without sensitive blocked", withPerms("custom_ops", "people.read"), "", "e1", false},
		{"owner always allowed", withPerms("owner"), "", "e1", true},
		{"legacy manager fallback allowed", base("manager", "user"), "", "e1", true},
		{"legacy viewer fallback blocked", base("viewer", "user"), "", "e1", false},
	}
	for _, c := range cases {
		if got := sensitiveAllowed(c.ctx, c.linked, c.emp); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// TestMaskView removes every sensitive field and sensitive custom keys,
// while leaving safe fields and safe custom keys in place.
func TestMaskView(t *testing.T) {
	v := EmployeeView{
		ID: "e1", FirstName: "Ada", LastName: "Lovelace",
		BankLast4: "4242", DateOfBirth: "1990-01-01", EmergencyContact: "Bob",
		Nationality: "GM", WorkPermitRef: "WP-1", WorkPermitExpiry: "2027-01-01",
		Terms:        []TermView{{ID: "t1", AmountCents: 500000}},
		CustomFields: map[string]any{"salary": 999, "SSN": "123", "shirt_size": "M"},
	}
	maskView(&v)
	if v.Terms != nil || v.BankLast4 != "" || v.DateOfBirth != "" || v.EmergencyContact != "" ||
		v.Nationality != "" || v.WorkPermitRef != "" || v.WorkPermitExpiry != "" {
		t.Fatalf("sensitive fields not cleared: %+v", v)
	}
	if _, ok := v.CustomFields["salary"]; ok {
		t.Error("salary custom field was not masked")
	}
	if _, ok := v.CustomFields["SSN"]; ok {
		t.Error("SSN custom field was not masked (case-insensitive)")
	}
	if v.CustomFields["shirt_size"] != "M" {
		t.Error("safe custom field was removed")
	}
	if v.FirstName != "Ada" || v.ID != "e1" {
		t.Error("safe identity fields must stay")
	}
}

// TestExposedFields proves the sensitivity log lists exactly what the view
// carries, and that a masked view exposes nothing.
func TestExposedFields(t *testing.T) {
	full := EmployeeView{
		BankLast4: "1234", DateOfBirth: "1990-01-01", EmergencyContact: "X",
		Nationality: "US", WorkPermitRef: "W", WorkPermitExpiry: "2030-01-01",
		Terms: []TermView{{ID: "t"}},
	}
	got := map[string]bool{}
	for _, f := range exposedFields(full) {
		got[f] = true
	}
	for _, f := range sensitiveFields {
		if !got[f] {
			t.Errorf("exposedFields missing %q", f)
		}
	}
	maskView(&full)
	if fields := exposedFields(full); len(fields) != 0 {
		t.Errorf("masked view still exposes fields: %v", fields)
	}
	if !reflect.DeepEqual(exposedFields(EmployeeView{}), []string{}) {
		t.Error("empty view must expose an empty list")
	}
}
