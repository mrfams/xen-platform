package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/accounting"
	"xeem/api/internal/auth"
	"xeem/api/internal/db"
	"xeem/api/internal/hr"
	"xeem/api/internal/httpx"
	"xeem/api/internal/meta"
	"xeem/api/internal/pack"
	"xeem/api/internal/payroll"
	"xeem/api/internal/rules"
)

// Seed creates a demo company:
// demo@xeem.test / DemoPass123! with 2 employees and one calculated pay run.
func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		logger.Error("DATABASE_URL required")
		os.Exit(1)
	}
	ctx := context.Background()
	store, err := db.New(ctx, url)
	if err != nil {
		logger.Error("connect", "error", err)
		os.Exit(1)
	}
	defer store.Close()

	// Create tenant + owner directly (seed runs outside HTTP).
	seedPassword := os.Getenv("SEED_PASSWORD")
	if seedPassword == "" {
		seedPassword = "DemoPass123!"
	}
	hash, _ := auth.HashPassword(seedPassword)
	email := os.Getenv("SEED_EMAIL")
	if email == "" {
		email = "demo@xeem.test"
	}
	var userID, tenantID string
	err = store.WithUser(ctx, "", func(tx pgx.Tx) error {
		var e error
		e = tx.QueryRow(ctx, `insert into users (email, name, password_hash) values ($1,'Demo Owner',$2) on conflict (lower(email)) do update set password_hash=excluded.password_hash returning id`, email, hash).Scan(&userID)
		if e != nil {
			return e
		}
		var existingTenant string
		qerr := tx.QueryRow(ctx, `select tenant_id::text from memberships where user_id=$1 order by created_at asc limit 1`, userID).Scan(&existingTenant)
		if qerr == nil {
			tenantID = existingTenant
			return nil
		}
		e = tx.QueryRow(ctx, `select id from tenants where slug='demo-co'`).Scan(&tenantID)
		if e != nil {
			e = tx.QueryRow(ctx, `insert into tenants (name, slug) values ('Demo Co','demo-co') returning id`).Scan(&tenantID)
			if e != nil {
				return e
			}
		}
		if _, e = tx.Exec(ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tenantID, userID); e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `insert into memberships (tenant_id, user_id, role) values ($1,$2,'owner')`, tenantID, userID)
		return e
	})
	if err != nil {
		logger.Error("seed user", "error", err)
		os.Exit(1)
	}

	// Authenticated context for service calls.
	authCtx := httpx.WithAuth(httpx.WithRequestID(ctx, "req-seed"), tenantID, userID, "owner", "user")

	// Install US pack.
	if err := store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		pk, _ := pack.LoadPack("us/2024")
		return pack.InstallPack(ctx, tx, tenantID, pk)
	}); err != nil {
		logger.Error("pack", "error", err)
		os.Exit(1)
	}
	metaSvc := &meta.Service{Store: store}
	_ = metaSvc.EnsureCore(authCtx)
	rulesSvc := &rules.Service{Store: store}
	hrSvc := &hr.Service{Store: store, Meta: metaSvc}
	paySvc := &payroll.Service{Store: store, Rules: rulesSvc}
	acctSvc := &accounting.Service{Store: store}

	// Employees. Idempotent: reuse by email so a rerun never duplicates.
	existing, _, listErr := hrSvc.ListEmployees(authCtx, "", 100, 0)
	if listErr != nil {
		logger.Error("list employees", "error", listErr)
		os.Exit(1)
	}
	byEmail := map[string]hr.EmployeeView{}
	for _, e := range existing {
		byEmail[strings.ToLower(e.Email)] = e
	}
	ids := map[string]string{}
	for _, e := range []hr.CreateEmployeeInput{
		{FirstName: "Ada", LastName: "Lovelace", Email: "ada@demo.test", StartDate: "2024-01-01"},
		{FirstName: "Alan", LastName: "Turing", Email: "alan@demo.test", StartDate: "2024-01-01"},
	} {
		emp, already := byEmail[strings.ToLower(e.Email)]
		if !already {
			var cerr error
			emp, cerr = hrSvc.CreateEmployee(authCtx, e)
			if cerr != nil {
				logger.Error("employee", "error", cerr)
				os.Exit(1)
			}
		}
		ids[e.FirstName] = emp.ID
		if len(emp.Terms) == 0 {
			_ = hrSvc.CreateTerm(authCtx, hr.CreateTermInput{
				EmployeeID: emp.ID, Kind: "salary", AmountCents: 6000000, // $60,000
				PayFrequency: "monthly", EffectiveFrom: "2024-01-01",
			})
		}
		_ = hrSvc.SetBank(authCtx, emp.ID, e.FirstName+" "+e.LastName, "0210", "1234")
	}

	// Period + pay run.
	_ = acctSvc.CreatePeriod(authCtx, "2024-01", "2024-01-01", "2024-01-31")
	runID, err := paySvc.CreateRun(authCtx, "January 2024", "2024-01-01", "2024-01-31", "2024-01-31")
	if err != nil {
		logger.Error("run", "error", err)
		os.Exit(1)
	}
	run, err := paySvc.Calculate(authCtx, runID)
	if err != nil {
		logger.Error("calculate", "error", err)
		os.Exit(1)
	}
	fmt.Printf("seed ok tenant=%s user=%s run=%s lines=%d totals=%v\n", tenantID, userID, runID, len(run.Lines), run.Totals)
}
