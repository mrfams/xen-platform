// Package retention deletes data that has passed its keep time: expired or
// revoked sessions, used password and verification tokens, and old outbox
// rows. It never touches payroll, accounting, HR records, or the audit log.
package retention

import (
	"context"
	"fmt"

	"flow/api/internal/db"
)

// Result counts the rows removed in one run, plus the companies that are
// past their restore window and ready for a person to decide on.
type Result struct {
	Sessions   int64 `json:"sessions"`
	AuthToken  int64 `json:"auth_tokens"`
	Outbox     int64 `json:"outbox"`
	TenantsDue int64 `json:"tenants_due_for_purge"`
}

// Run deletes passed-retention rows. It is safe to run often: each delete is
// bounded by dates, and a second run finds nothing.
func Run(ctx context.Context, store *db.Store) (Result, error) {
	var out Result
	steps := []struct {
		sql  string
		into *int64
	}{
		{
			// Access and refresh rows stop mattering after they expire.
			`delete from sessions where expires_at < now() - interval '7 days'
			   or (revoked_at is not null and revoked_at < now() - interval '7 days')`,
			&out.Sessions,
		},
		{
			// Used or expired one-time tokens: password reset, verify email.
			`delete from auth_tokens where expires_at < now() - interval '7 days'
			   or (used_at is not null and used_at < now() - interval '30 days')`,
			&out.AuthToken,
		},
		{
			// Sent and dead emails/jobs stop being useful after 90 days.
			`delete from outbox where status in ('sent','dead') and created_at < now() - interval '90 days'`,
			&out.Outbox,
		},
	}
	for _, step := range steps {
		tag, err := store.Pool.Exec(ctx, step.sql)
		if err != nil {
			return out, fmt.Errorf("retention: %w", err)
		}
		*step.into = tag.RowsAffected()
	}
	// A closed company stays for 30 days so an owner can restore it. After
	// that it waits for a person: this run only counts it, so no customer data
	// is removed without a check that the export was done.
	if err := store.Pool.QueryRow(ctx,
		`select count(*) from public.tenants
		 where status='deleted' and deleted_at is not null
		   and deleted_at < now() - interval '30 days'`).Scan(&out.TenantsDue); err != nil {
		return out, fmt.Errorf("retention: %w", err)
	}
	return out, nil
}
