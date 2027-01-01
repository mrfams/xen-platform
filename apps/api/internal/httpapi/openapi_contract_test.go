package httpapi

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

// TestOpenAPIContract proves the OpenAPI document is the real route surface:
// every route registered in the package source appears in OpenAPI() with the
// same method and path, and the spec contains no route that is not registered.
// It writes tools/openapi-contract-evidence.json.
func TestOpenAPIContract(t *testing.T) {
	re := regexp.MustCompile(`HandleFunc\(\s*"([A-Z]+)\s+(/[^"]*)"`)
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	source := map[string]bool{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			source[m[1]+" "+m[2]] = true
		}
	}
	if len(source) == 0 {
		t.Fatal("no routes found in httpapi source")
	}
	generated := map[string]bool{}
	for _, r := range openAPIRoutes {
		generated[r] = true
	}
	for r := range source {
		if !generated[r] {
			t.Errorf("route missing from openapi_routes.go (run node tools/gen-openapi-routes.mjs): %s", r)
		}
	}
	for r := range generated {
		if !source[r] {
			t.Errorf("openapi_routes.go has a route not registered in source (run node tools/gen-openapi-routes.mjs): %s", r)
		}
	}

	spec := OpenAPI()
	paths, ok := spec["paths"].(map[string]any)
	if !ok {
		t.Fatal("OpenAPI has no paths map")
	}
	if spec["openapi"] != "3.1.0" || spec["info"] == nil {
		t.Errorf("OpenAPI header invalid: %v %v", spec["openapi"], spec["info"])
	}
	for r := range source {
		parts := strings.SplitN(r, " ", 2)
		item, ok := paths[parts[1]].(map[string]any)
		if !ok {
			t.Errorf("spec missing path %s", parts[1])
			continue
		}
		op, ok := item[strings.ToLower(parts[0])].(map[string]any)
		if !ok {
			t.Errorf("spec missing operation %s", r)
			continue
		}
		if op["responses"] == nil {
			t.Errorf("spec operation has no responses: %s", r)
		}
	}
	// Paths in the spec must come from a real route.
	for p := range paths {
		found := false
		for r := range source {
			if strings.HasSuffix(r, " "+p) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("spec path not registered in source: %s", p)
		}
	}

	keys := make([]string, 0, len(source))
	for r := range source {
		keys = append(keys, r)
	}
	sort.Strings(keys)
	report := map[string]any{
		"generatedAt": time.Now().UTC().Format(time.RFC3339),
		"test":        "httpapi.TestOpenAPIContract",
		"routes":      len(keys),
		"paths":       len(paths),
		"routeList":   keys,
	}
	b, err := json.MarshalIndent(report, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join("..", "..", "..", "..", "artifacts", "openapi-contract-evidence.json")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, b, 0o644); err != nil {
		t.Fatal(err)
	}
}
