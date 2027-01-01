package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestPermissionCatalogEvidence proves every permission in the catalog is
// well formed, grantable to a custom role, and present in the owner bundle.
func TestPermissionCatalogEvidence(t *testing.T) {
	seen := map[string]bool{}
	keys := []string{}
	for _, p := range PermissionCatalog {
		if p.Key == "" || p.Group == "" || p.Label == "" || p.Description == "" {
			t.Fatalf("incomplete permission definition: %+v", p)
		}
		if seen[p.Key] {
			t.Fatalf("duplicate permission key %s", p.Key)
		}
		if !IsValidPermission(p.Key) {
			t.Fatalf("catalog key %s rejected by IsValidPermission", p.Key)
		}
		if IsValidPermission(p.Key + ".bogus") {
			t.Fatalf("unknown permission accepted: %s.bogus", p.Key)
		}
		seen[p.Key] = true
		keys = append(keys, p.Key)
	}
	if len(keys) == 0 {
		t.Fatal("permission catalog is empty")
	}
	owner, ok := DefaultRoleMap["owner"]
	if !ok {
		t.Fatal("owner default role missing")
	}
	ownerSet := map[string]bool{}
	for _, k := range owner.Permissions {
		ownerSet[k] = true
	}
	for _, k := range keys {
		if !ownerSet[k] {
			t.Fatalf("owner role is missing permission %s", k)
		}
	}
	admin := DefaultRoleMap["admin"]
	for _, k := range admin.Permissions {
		if k == "org.delete" || k == "ownership.transfer" {
			t.Fatalf("admin role must not include owner-only permission %s", k)
		}
	}
	viewer := DefaultRoleMap["viewer"]
	for _, k := range viewer.Permissions {
		if !strings.HasSuffix(k, ".read") {
			t.Fatalf("viewer role has write permission %s", k)
		}
	}
	report := map[string]any{
		"generatedAt": time.Now().UTC().Format(time.RFC3339),
		"test":        "app.TestPermissionCatalogEvidence",
		"permissions": keys,
	}
	b, err := json.MarshalIndent(report, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join("..", "..", "..", "..", "artifacts", "permission-gate-evidence.json")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatalf("create tools dir: %v", err)
	}
	if err := os.WriteFile(target, b, 0o644); err != nil {
		t.Fatalf("write evidence report: %v", err)
	}
}
