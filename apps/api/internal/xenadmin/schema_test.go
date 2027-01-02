package xenadmin

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestAdminSchemaEvidence applies the Xen Admin schema to a real PostgreSQL
// database and proves every admin table exists. The result is written as a
// machine-readable report for the capability gate.
func TestAdminSchemaEvidence(t *testing.T) {
	url := os.Getenv("XEEM_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set XEEM_TEST_DATABASE_URL to run the admin schema evidence test")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	sqlBytes, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(sqlBytes)); err != nil {
		t.Fatalf("apply admin schema: %v", err)
	}
	re := regexp.MustCompile(`(?i)create\s+table\s+(?:if\s+not\s+exists\s+)?([a-z_][a-z0-9_]*)`)
	dropRe := regexp.MustCompile(`(?i)drop\s+table\s+(?:if\s+exists\s+)?([a-z_][a-z0-9_]*)`)
	want := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(string(sqlBytes), -1) {
		want[strings.ToLower(m[1])] = true
	}
	for _, m := range dropRe.FindAllStringSubmatch(string(sqlBytes), -1) {
		delete(want, strings.ToLower(m[1]))
	}
	rows, err := pool.Query(ctx, `select table_name from information_schema.tables where table_schema='xen_admin'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	got := map[string]bool{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		got[n] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(want))
	for n := range want {
		names = append(names, n)
	}
	sort.Strings(names)
	type tbl struct {
		Name string `json:"name"`
		OK   bool   `json:"ok"`
	}
	var out []tbl
	for _, n := range names {
		ok := got[n]
		if !ok {
			t.Errorf("admin table %s missing after schema apply", n)
		}
		out = append(out, tbl{Name: n, OK: ok})
	}
	report := map[string]any{
		"generatedAt": time.Now().UTC().Format(time.RFC3339),
		"test":        "xenadmin.TestAdminSchemaEvidence",
		"tables":      out,
	}
	b, err := json.MarshalIndent(report, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join("..", "..", "..", "..", "artifacts", "admin-table-gate-evidence.json")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatalf("create tools dir: %v", err)
	}
	if err := os.WriteFile(target, b, 0o644); err != nil {
		t.Fatalf("write evidence report: %v", err)
	}
}
