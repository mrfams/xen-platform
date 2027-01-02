package payroll

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/db"
	"xeem/api/internal/httpx"
	"xeem/api/internal/migrations"
)

// TestPostArrearsInputDB proves on real Postgres that arrears become one
// approved input in the next period: an earning for a raise, a deduction for
// a cut, refused when posted twice, and refused for the agent.
func TestPostArrearsInputDB(t *testing.T) {
	dbURL := os.Getenv("XEEM_TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("set XEEM_TEST_DATABASE_URL to run arrears DB test")
	}
	ctx := context.Background()
	store, err := db.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer store.Close()
	if err := store.Migrate(ctx, migrations.FS, migrations.Dir); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	tag := time.Now().Format("150405.000000")
	var tenantID, userID, empID string
	err = store.WithTenant(ctx, "", "", func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `insert into tenants (name, slug, country, currency) values ($1,$2,'US','USD') returning id::text`,
			"Arrears Test", "arrears-"+tag).Scan(&tenantID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `insert into users (email, name, password_hash) values ($1,$2,$3) returning id::text`,
			"arrears-"+tag+"@example.com", "Arrears Tester", "x").Scan(&userID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `insert into employees (tenant_id, first_name, last_name, start_date) values ($1,'Ada','Lovelace','2025-01-01') returning id::text`,
			tenantID).Scan(&empID)
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	tctx := httpx.WithAuth(ctx, tenantID, userID, "owner", "user")
	svc := &Service{Store: store}

	in := ArrearsPostInput{
		EmployeeID: empID, OldPeriodCents: 310000, NewPeriodCents: 372000,
		PeriodStart: "2026-01-01", PeriodEnd: "2026-01-31", EffectiveFrom: "2026-01-16",
		NextPeriodStart: "2026-02-01", NextPeriodEnd: "2026-02-28",
	}
	out, err := svc.PostArrearsInput(tctx, in)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	if out["kind"] != "earning" || out["amount_cents"] != int64(30000) {
		t.Fatalf("unexpected result: %+v", out)
	}
	id, _ := out["input_id"].(string)
	err = store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		var kind, code, status string
		var amount int64
		if err := tx.QueryRow(ctx, `select kind, code, status, amount_cents from payroll_inputs where id=$1`, id).Scan(&kind, &code, &status, &amount); err != nil {
			return err
		}
		if kind != "earning" || code != "arrears" || status != "approved" || amount != 30000 {
			t.Fatalf("row: %s %s %s %d", kind, code, status, amount)
		}
		var audits int
		if err := tx.QueryRow(ctx, `select count(*) from audit_log where tenant_id=$1 and action='payroll.arrears.post' and entity_id=$2`, tenantID, id).Scan(&audits); err != nil {
			return err
		}
		if audits != 1 {
			t.Fatalf("audit rows = %d, want 1", audits)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	// Same employee and next period cannot be posted twice.
	if _, err := svc.PostArrearsInput(tctx, in); err == nil {
		t.Fatal("duplicate arrears must fail")
	}
	// A pay cut posts a deduction for the same next period (new window).
	cut := in
	cut.OldPeriodCents, cut.NewPeriodCents = 372000, 310000
	cut.NextPeriodStart, cut.NextPeriodEnd = "2026-03-01", "2026-03-31"
	out2, err := svc.PostArrearsInput(tctx, cut)
	if err != nil {
		t.Fatalf("cut: %v", err)
	}
	if out2["kind"] != "deduction" || out2["amount_cents"] != int64(30000) {
		t.Fatalf("cut result: %+v", out2)
	}
	// The agent is refused.
	actx := httpx.WithAuth(ctx, tenantID, userID, "owner", "agent")
	if _, err := svc.PostArrearsInput(actx, in); err == nil {
		t.Fatal("agent must be refused")
	}
}
