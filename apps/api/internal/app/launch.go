package app

import (
	"context"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/httpx"
)

// ---------- Phase 11: launch readiness ----------
// One honest checklist for the operator. Each item reports
// pass/fail with a plain reason. Nothing here changes data.
// auth_remove.go deletion stays a SEPARATE launch gate: this
// endpoint only reports whether the file exists in the build
// tree at runtime path check time (the file is absent today).

type LaunchCheck struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

type LaunchReadiness struct {
	Ready  bool          `json:"ready"`
	Checks []LaunchCheck `json:"checks"`
}

func (s *Service) LaunchReadiness(ctx context.Context) (LaunchReadiness, error) {
	var checks []LaunchCheck
	add := func(name string, ok bool, detail string) {
		checks = append(checks, LaunchCheck{Name: name, OK: ok, Detail: detail})
	}
	// Database reachable.
	dbOK := s.Store.Ping(ctx) == nil
	add("database", dbOK, map[bool]string{true: "database answers", false: "database does not answer"}[dbOK])
	// JWT secret strength in production.
	env := strings.ToLower(strings.TrimSpace(os.Getenv("ENV")))
	jwtOK := env != "production" || len(os.Getenv("JWT_SECRET")) >= 32
	add("jwt_secret", jwtOK, "JWT_SECRET present and long enough (production)")
	// Field encryption key configured (bank numbers stay sealed).
	_, fieldKeyErr := fieldKeyPresent()
	add("field_key", fieldKeyErr == nil, "FLOW_FIELD_KEY set; bank numbers are stored sealed")
	// Email sending key (absence is safe: mail queues in outbox).
	mailOK := strings.TrimSpace(os.Getenv("RESEND_API_KEY")) != ""
	add("email_key", mailOK, "RESEND_API_KEY set; without it, mail only queues in the outbox")
	// Filings stay local-only unless explicitly switched on.
	filingOn := strings.EqualFold(strings.TrimSpace(os.Getenv("FLOW_FILING_ENABLED")), "true")
	add("filing_switch", true, map[bool]string{
		true:  "FLOW_FILING_ENABLED is on: local submission records allowed (no live send in this build)",
		false: "FLOW_FILING_ENABLED is off: filings prepare locally only",
	}[filingOn])
	// SSO secret (optional feature).
	ssoOn := strings.TrimSpace(os.Getenv("FLOW_OIDC_SECRET")) != ""
	add("sso_secret", true, map[bool]string{
		true:  "FLOW_OIDC_SECRET set: single sign-on on",
		false: "FLOW_OIDC_SECRET not set: single sign-on off (password login works)",
	}[ssoOn])
	// Migrations: count tables a fresh install must have.
	migOK, migDetail := s.migrationSanity(ctx)
	add("migrations", migOK, migDetail)
	// auth_remove gate: report only, never delete here.
	_, statErr := os.Stat("internal/auth/auth_remove.go")
	removeGone := os.IsNotExist(statErr)
	add("auth_remove_gate", removeGone, map[bool]string{
		true:  "test login shortcut file is absent",
		false: "test login shortcut file exists; delete it with separate approval before launch",
	}[removeGone])
	ready := true
	for _, c := range checks {
		if !c.OK {
			ready = false
		}
	}
	// Email key absence does not block launch by itself (queues).
	// Recompute ready excluding that informational check.
	ready = true
	for _, c := range checks {
		if c.Name == "email_key" || c.Name == "sso_secret" || c.Name == "filing_switch" {
			continue
		}
		if !c.OK {
			ready = false
		}
	}
	return LaunchReadiness{Ready: ready, Checks: checks}, nil
}

func fieldKeyPresent() (bool, error) {
	v := strings.TrimSpace(os.Getenv("FLOW_FIELD_KEY"))
	if v == "" {
		return false, errNoFieldKey
	}
	return true, nil
}

var errNoFieldKey = &simpleError{msg: "FLOW_FIELD_KEY not set"}

type simpleError struct{ msg string }

func (e *simpleError) Error() string { return e.msg }

func (s *Service) migrationSanity(ctx context.Context) (bool, string) {
	var ok bool
	detail := "core tables present"
	err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		var n int
		qerr := tx.QueryRow(ctx, `
			select count(*) from information_schema.tables
			where table_schema='public' and table_name in
			('tenants','users','memberships','sessions','pay_runs','pay_run_lines',
			 'journals','journal_lines','invoices','payroll_payment_batches',
			 'filing_preparations','doc_templates','deferred_revenue_schedules')`).Scan(&n)
		if qerr != nil {
			return qerr
		}
		ok = n >= 13
		if !ok {
			detail = "some core tables are missing; run migrations"
		}
		return nil
	})
	if err != nil {
		return false, "could not check tables"
	}
	return ok, detail
}

var _ = httpx.TenantID
