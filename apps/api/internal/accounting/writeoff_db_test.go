package accounting

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/db"
	"flow/api/internal/httpx"
	"flow/api/internal/migrations"
)

// TestWriteOffRemainingIsPure guards the arithmetic alone.
func TestWriteOffRemainingIsPure(t *testing.T) {
	if got := writeOffRemaining(100000, 40000, 10000); got != 50000 {
		t.Fatalf("remaining: want 50000, got %d", got)
	}
	if got := writeOffRemaining(100000, 120000, 0); got != 0 {
		t.Fatalf("overpaid must clamp to 0, got %d", got)
	}
}

// TestWriteOffInvoiceDB proves the whole path on real Postgres: reason needed,
// bad debt journal posted, invoice status written_off, remaining is zero in
// the invoice list, a second write-off is refused, and the audit row exists.
func TestWriteOffInvoiceDB(t *testing.T) {
	dbURL := os.Getenv("FLOW_TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("set FLOW_TEST_DATABASE_URL to run write-off DB test")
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
	var tenantID, userID string
	err = store.WithTenant(ctx, "", "", func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `insert into tenants (name, slug, country, currency) values ($1,$2,'US','USD') returning id::text`,
			"WriteOff Test", "writeoff-"+tag).Scan(&tenantID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `insert into users (email, name, password_hash) values ($1,$2,$3) returning id::text`,
			"writeoff-"+tag+"@example.com", "WO Tester", "x").Scan(&userID)
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	tctx := httpx.WithAuth(ctx, tenantID, userID, "owner", "user")
	svc := &Service{Store: store}

	var invoiceID string
	err = store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		for _, a := range [][4]string{
			{"1100", "Accounts Receivable", "asset", "debit"},
			{"4010", "Revenue", "income", "credit"},
			{"5055", "Bad Debt Expense", "expense", "debit"},
		} {
			if _, err := tx.Exec(ctx, `insert into accounts (tenant_id, code, name, type, normal) values ($1,$2,$3,$4,$5)`,
				tenantID, a[0], a[1], a[2], a[3]); err != nil {
				return err
			}
		}
		if err := tx.QueryRow(ctx, `insert into invoices (tenant_id, number, customer_name, issue_date, due_date, status)
			values ($1,$2,'Acme','2026-01-05','2026-02-05','sent') returning id::text`, tenantID, "INV-WO-"+tag).Scan(&invoiceID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `insert into invoice_lines (tenant_id, invoice_id, description, quantity, unit_cents, tax_cents)
			values ($1,$2,'Work',1,100000,0)`, tenantID, invoiceID)
		return err
	})
	if err != nil {
		t.Fatalf("seed invoice: %v", err)
	}

	// A reason is required.
	if _, err := svc.WriteOffInvoice(tctx, invoiceID, "  ", "2026-01-20"); err == nil {
		t.Fatal("write-off without a reason must fail")
	}
	out, err := svc.WriteOffInvoice(tctx, invoiceID, "Customer went bankrupt", "2026-01-20")
	if err != nil {
		t.Fatalf("write-off: %v", err)
	}
	if out["amount_cents"].(int64) != 100000 || out["status"].(string) != "written_off" {
		t.Fatalf("unexpected result: %+v", out)
	}
	// Journal posted: Dr bad debt 100000, Cr receivable 100000, balanced.
	err = store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		var status string
		if err := tx.QueryRow(ctx, `select status from invoices where id=$1`, invoiceID).Scan(&status); err != nil {
			return err
		}
		if status != "written_off" {
			t.Fatalf("invoice status = %q, want written_off", status)
		}
		var debits, credits int64
		if err := tx.QueryRow(ctx, `
			select coalesce(sum(case when a.code='5055' then jl.debit_cents else 0 end),0),
			       coalesce(sum(case when a.code='1100' then jl.credit_cents else 0 end),0)
			from journal_lines jl join accounts a on a.id=jl.account_id where jl.tenant_id=$1`, tenantID).Scan(&debits, &credits); err != nil {
			return err
		}
		if debits != 100000 || credits != 100000 {
			t.Fatalf("journal: bad debt debit %d, receivable credit %d", debits, credits)
		}
		var audits int
		if err := tx.QueryRow(ctx, `select count(*) from audit_log where tenant_id=$1 and action='invoice.write_off' and entity_id=$2`, tenantID, invoiceID).Scan(&audits); err != nil {
			return err
		}
		if audits != 1 {
			t.Fatalf("write-off audit rows = %d, want 1", audits)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	// The invoice list now shows nothing remaining.
	list, err := svc.ListInvoices(tctx, "")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	found := false
	for _, d := range list {
		if d.ID == invoiceID {
			found = true
			if d.Remaining != 0 {
				t.Fatalf("remaining after write-off = %d, want 0", d.Remaining)
			}
			if d.Status != "written_off" {
				t.Fatalf("listed status = %q, want written_off", d.Status)
			}
		}
	}
	if !found {
		t.Fatal("written-off invoice missing from the list")
	}
	// A second write-off is refused.
	if _, err := svc.WriteOffInvoice(tctx, invoiceID, "again", "2026-01-21"); err == nil {
		t.Fatal("second write-off must fail")
	}
}
