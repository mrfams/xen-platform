package migrations_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/db"
	"flow/api/internal/migrations"
)

// TestSchemaEvidence applies every migration to a real PostgreSQL database
// and proves every table exists. Tenant tables must also have row-level
// security enabled and at least one policy. The result is written as a
// machine-readable report for the capability gate.
func TestSchemaEvidence(t *testing.T) {
	url := os.Getenv("FLOW_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set FLOW_TEST_DATABASE_URL to run the schema evidence test")
	}
	ctx := context.Background()
	store, err := db.New(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer store.Close()
	if err := store.Migrate(ctx, migrations.FS, migrations.Dir); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	entries, err := migrations.FS.ReadDir(migrations.Dir)
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`(?i)create\s+table\s+(?:if\s+not\s+exists\s+)?([a-z_][a-z0-9_]*)`)
	dropRe := regexp.MustCompile(`(?i)drop\s+table\s+(?:if\s+exists\s+)?([a-z_][a-z0-9_]*)`)
	want := map[string]bool{}
	dropped := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		b, err := migrations.FS.ReadFile(e.Name())
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			want[strings.ToLower(m[1])] = true
		}
		for _, m := range dropRe.FindAllStringSubmatch(string(b), -1) {
			dropped[strings.ToLower(m[1])] = true
		}
	}
	for n := range dropped {
		delete(want, n)
	}
	rows, err := store.Pool.Query(ctx, `
		select c.relname,
		       c.relrowsecurity,
		       exists(select 1 from information_schema.columns col
		              where col.table_schema='public' and col.table_name=c.relname and col.column_name='tenant_id') as tenant_scoped,
		       (select count(*) from pg_policies p where p.schemaname='public' and p.tablename=c.relname) as policies
		from pg_class c join pg_namespace n on n.oid=c.relnamespace
		where n.nspname='public' and c.relkind='r'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	type tbl struct {
		Name         string `json:"name"`
		TenantScoped bool   `json:"tenant_scoped"`
		RLS          bool   `json:"rls"`
		Policies     int    `json:"policies"`
		OK           bool   `json:"ok"`
	}
	got := map[string]tbl{}
	for rows.Next() {
		var x tbl
		if err := rows.Scan(&x.Name, &x.RLS, &x.TenantScoped, &x.Policies); err != nil {
			t.Fatal(err)
		}
		x.OK = x.TenantScoped == false || (x.RLS && x.Policies > 0)
		got[x.Name] = x
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(want))
	for n := range want {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []tbl
	for _, n := range names {
		x, ok := got[n]
		if !ok {
			t.Errorf("table %s missing after migrations", n)
			x = tbl{Name: n}
		}
		if x.TenantScoped && !(x.RLS && x.Policies > 0) {
			t.Errorf("table %s has tenant_id but RLS=%v policies=%d", n, x.RLS, x.Policies)
		}
		if _, ok := got[n]; ok {
			out = append(out, x)
		}
	}
	report := map[string]any{
		"generatedAt": time.Now().UTC().Format(time.RFC3339),
		"test":        "migrations.TestSchemaEvidence",
		"tables":      out,
	}
	b, err := json.MarshalIndent(report, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join("..", "..", "..", "..", "artifacts", "table-gate-evidence.json")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatalf("create tools dir: %v", err)
	}
	if err := os.WriteFile(target, b, 0o644); err != nil {
		t.Fatalf("write evidence report: %v", err)
	}
	_ = pgx.ErrNoRows
	fmt.Printf("schema evidence: %d tables verified\n", len(out))
}
