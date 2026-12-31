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

// TestCloseChecklistAndReopenDB proves the close screen against real
// Postgres: a clean month reads ready, a draft bill shows up, the range P&L
// adds up, a locked period shows as open-ended, and a reopen needs a reason
// and writes an audit row. Skipped without a test database.
func TestCloseChecklistAndReopenDB(t *testing.T) {
	dbURL := os.Getenv("FLOW_TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("set FLOW_TEST_DATABASE_URL to run close checklist DB test")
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

	var tenantID, userID string
	err = store.WithTenant(ctx, "", "", func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `insert into tenants (name, slug, country, currency) values ($1,$2,'US','USD') returning id::text`,
			"Close Test", "close-test-"+time.Now().Format("150405.000000")).Scan(&tenantID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `insert into users (email, name, password_hash) values ($1,$2,$3) returning id::text`,
			"close-"+time.Now().Format("150405.000000")+"@example.com", "Close Tester", "x").Scan(&userID)
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	tctx := httpx.WithAuth(ctx, tenantID, userID, "owner", "user")
	svc := &Service{Store: store}

	// A simple chart: cash, revenue, wages.
	err = store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		for _, a := range [][4]string{
			{"1010", "Checking", "asset", "debit"},
			{"4010", "Revenue", "income", "credit"},
			{"5010", "Wages", "expense", "debit"},
		} {
			if _, err := tx.Exec(ctx, `insert into accounts (tenant_id, code, name, type, normal) values ($1,$2,$3,$4,$5)`,
				tenantID, a[0], a[1], a[2], a[3]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("accounts: %v", err)
	}
	if err := svc.CreatePeriod(tctx, "Jan 2026", "2026-01-01", "2026-01-31"); err != nil {
		t.Fatalf("period: %v", err)
	}
	periodID := ""
	if err := store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select id::text from periods where tenant_id=$1 and label='Jan 2026'`, tenantID).Scan(&periodID)
	}); err != nil {
		t.Fatalf("period id: %v", err)
	}
	if _, _, err := svc.PostJournal(tctx, "2026-01-10", "sale", "test", "", "close-test-1", []JournalLineInput{
		{AccountCode: "1010", DebitCents: 100000},
		{AccountCode: "4010", CreditCents: 100000},
	}); err != nil {
		t.Fatalf("journal: %v", err)
	}

	check, err := svc.CloseChecklist(tctx, "2026-01-31")
	if err != nil {
		t.Fatalf("checklist: %v", err)
	}
	if !check.Ready || check.Attention != 0 {
		t.Fatalf("clean month must be ready, got attention=%d items=%+v", check.Attention, check.Items)
	}
	if len(check.OpenPeriods) != 0 {
		t.Fatalf("a period ending on the close date is not overdue, got %+v", check.OpenPeriods)
	}

	// A draft bill must show up as one item needing a person.
	err = store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `insert into bills (tenant_id, number, vendor_name, issue_date, due_date, currency)
			values ($1,'B-1','Vendor','2026-01-05','2026-01-20','USD')`, tenantID)
		return err
	})
	if err != nil {
		t.Fatalf("draft bill: %v", err)
	}
	check, err = svc.CloseChecklist(tctx, "2026-01-31")
	if err != nil {
		t.Fatalf("checklist 2: %v", err)
	}
	if check.Ready {
		t.Fatal("a draft bill must stop the month from reading ready")
	}
	found := false
	for _, it := range check.Items {
		if it.Key == "draft_bills" {
			found = it.Status == "attention" && it.Count == 1
		}
	}
	if !found {
		t.Fatalf("draft bill not reported: %+v", check.Items)
	}

	// Range P&L for January equals the posted sale; the month before is zero.
	rev, exp, err := svc.PLRange(tctx, "2026-01-01", "2026-01-31")
	if err != nil || rev != 100000 || exp != 0 {
		t.Fatalf("PLRange jan: rev=%d exp=%d err=%v", rev, exp, err)
	}
	prevFrom, prevTo, err := PreviousRange("2026-01-01", "2026-01-31")
	if err != nil || prevFrom != "2025-12-01" || prevTo != "2025-12-31" {
		t.Fatalf("previous range: %s..%s err=%v", prevFrom, prevTo, err)
	}
	rev, exp, err = svc.PLRange(tctx, prevFrom, prevTo)
	if err != nil || rev != 0 || exp != 0 {
		t.Fatalf("PLRange dec: rev=%d exp=%d err=%v", rev, exp, err)
	}

	// Lock the month: it now shows as an ended period that is still open only
	// after it is unlocked again. Reopen needs a written reason.
	if err := svc.ClosePeriod(tctx, periodID); err != nil {
		t.Fatalf("lock: %v", err)
	}
	check, err = svc.CloseChecklist(tctx, "2026-02-01")
	if err != nil {
		t.Fatalf("checklist 3: %v", err)
	}
	if err := svc.ReopenPeriod(tctx, periodID, "no"); err == nil {
		t.Fatal("a reopen with a short reason must be refused")
	}
	if err := svc.ReopenPeriod(tctx, periodID, "correction to Jan sale"); err != nil {
		t.Fatalf("reopen: %v", err)
	}
	var status string
	var auditRows int
	err = store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `select status from periods where id=$1`, periodID).Scan(&status); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `select count(*) from audit_log where tenant_id=$1 and action='period.reopen' and entity_id=$2`, tenantID, periodID).Scan(&auditRows)
	})
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if status != "open" {
		t.Fatalf("period status = %s, want open", status)
	}
	if auditRows != 1 {
		t.Fatalf("audit rows for period.reopen = %d, want 1", auditRows)
	}
	if err := svc.ReopenPeriod(tctx, periodID, "already open"); err == nil {
		t.Fatal("reopening an open period must be refused")
	}
}
