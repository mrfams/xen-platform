package accounting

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

// TestVATFilingDB proves the filing path on real Postgres: a draft takes the
// numbers from the range, filing needs a reference, a filed range cannot be
// drafted again, and the audit trail has both steps.
func TestVATFilingDB(t *testing.T) {
	dbURL := os.Getenv("XEEM_TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("set XEEM_TEST_DATABASE_URL to run VAT filing DB test")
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
	var tenantID, userID, invoiceID string
	err = store.WithTenant(ctx, "", "", func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `insert into tenants (name, slug, country, currency) values ($1,$2,'GB','GBP') returning id::text`,
			"VAT Test", "vat-"+tag).Scan(&tenantID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `insert into users (email, name, password_hash) values ($1,$2,$3) returning id::text`,
			"vat-"+tag+"@example.com", "VAT Tester", "x").Scan(&userID)
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	tctx := httpx.WithAuth(ctx, tenantID, userID, "owner", "user")
	svc := &Service{Store: store}
	err = store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `insert into invoices (tenant_id, number, customer_name, issue_date, due_date, status)
			values ($1,$2,'Acme','2026-01-10','2026-02-10','sent') returning id::text`, tenantID, "INV-VAT-"+tag).Scan(&invoiceID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `insert into invoice_lines (tenant_id, invoice_id, description, quantity, unit_cents, tax_cents, tax_code_code)
			values ($1,$2,'Work',1,100000,20000,'STD')`, tenantID, invoiceID)
		return err
	})
	if err != nil {
		t.Fatalf("seed invoice: %v", err)
	}
	// Bad range.
	if _, err := svc.CreateDraftVATFiling(tctx, "2026-02-01", "2026-01-01", ""); err == nil {
		t.Fatal("reversed range must fail")
	}
	draft, err := svc.CreateDraftVATFiling(tctx, "2026-01-01", "2026-01-31", "Q1")
	if err != nil {
		t.Fatalf("draft: %v", err)
	}
	if draft.Status != "draft" || draft.OutputCents != 20000 || draft.NetCents != 20000 {
		t.Fatalf("draft: %+v", draft)
	}
	// Filing needs a reference.
	if _, err := svc.FileVATFiling(tctx, draft.ID, " "); err == nil {
		t.Fatal("file without a reference must fail")
	}
	filed, err := svc.FileVATFiling(tctx, draft.ID, "HMRC-2026-01-XYZ")
	if err != nil {
		t.Fatalf("file: %v", err)
	}
	if filed.Status != "filed" || filed.Reference != "HMRC-2026-01-XYZ" || filed.FiledAt == "" {
		t.Fatalf("filed: %+v", filed)
	}
	// Filed again is refused.
	if _, err := svc.FileVATFiling(tctx, draft.ID, "again"); err == nil {
		t.Fatal("second file must fail")
	}
	// The same filed range cannot get a second draft.
	if _, err := svc.CreateDraftVATFiling(tctx, "2026-01-01", "2026-01-31", ""); err == nil {
		t.Fatal("draft over a filed range must fail")
	}
	list, err := svc.ListVATFilings(tctx)
	if err != nil || len(list) != 1 || list[0].Status != "filed" {
		t.Fatalf("list: %+v %v", list, err)
	}
	_ = store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(ctx, `select count(*) from audit_log where tenant_id=$1 and action in ('vat_filing.draft','vat_filing.file')`, tenantID).Scan(&n); err != nil {
			return err
		}
		if n != 2 {
			t.Fatalf("audit rows = %d, want 2", n)
		}
		return nil
	})
}
