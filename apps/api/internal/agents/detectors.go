package agents

import (
	"context"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/httpx"
)

// RunDetectorsExtra runs the proactive checks that need no prompt.
// Each finding is read-only. The worker may turn a finding into a draft action.
func (s *Service) RunDetectorsExtra(ctx context.Context) ([]Finding, error) {
	tenantID := httpx.TenantID(ctx)
	var findings []Finding
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		// No run for a pay date in the next 7 days.
		rows, err := tx.Query(ctx, `
			select e.id, e.first_name||' '||e.last_name from employees e
			left join employment_terms t on t.employee_id=e.id and t.tenant_id=e.tenant_id
			where e.tenant_id=$1 and e.status='active' and t.id is null limit 50`, tenantID)
		if err == nil {
			for rows.Next() {
				var id, name string
				_ = rows.Scan(&id, &name)
				findings = append(findings, Finding{Kind: "missing_terms", Detail: "Active employee has no pay terms: " + name, Entity: id})
			}
			rows.Close()
		}
		// Documents expiring within 30 days.
		rows2, err := tx.Query(ctx, `
			select id, title from employee_documents
			where tenant_id=$1 and expiry_date is not null
			  and expiry_date between current_date and current_date + 30 limit 50`, tenantID)
		if err == nil {
			for rows2.Next() {
				var id, title string
				_ = rows2.Scan(&id, &title)
				findings = append(findings, Finding{Kind: "document_expiring", Detail: "Document expires soon: " + title, Entity: id})
			}
			rows2.Close()
		}
		// Leave pending more than 3 days.
		rows3, err := tx.Query(ctx, `
			select id, kind from leave_requests
			where tenant_id=$1 and status='pending' and created_at < now() - interval '3 days' limit 50`, tenantID)
		if err == nil {
			for rows3.Next() {
				var id, kind string
				_ = rows3.Scan(&id, &kind)
				findings = append(findings, Finding{Kind: "leave_waiting", Detail: "Leave request waits over 3 days: " + kind, Entity: id})
			}
			rows3.Close()
		}
		// Time entries pending more than 3 days.
		rows4, err := tx.Query(ctx, `
			select id from time_entries
			where tenant_id=$1 and status='pending' and created_at < now() - interval '3 days' limit 50`, tenantID)
		if err == nil {
			for rows4.Next() {
				var id string
				_ = rows4.Scan(&id)
				findings = append(findings, Finding{Kind: "timesheet_waiting", Detail: "Timesheet entry waits over 3 days", Entity: id})
			}
			rows4.Close()
		}
		// Draft journals older than a day.
		rows5, err := tx.Query(ctx, `
			select id, number from journals
			where tenant_id=$1 and status='draft' and created_at < now() - interval '1 day' limit 50`, tenantID)
		if err == nil {
			for rows5.Next() {
				var id, num string
				_ = rows5.Scan(&id, &num)
				findings = append(findings, Finding{Kind: "draft_journal_old", Detail: "Draft journal older than a day: " + num, Entity: id})
			}
			rows5.Close()
		}
		// Pay date within 7 days and no run covers it.
		rows6, err := tx.Query(ctx, `
			select c.id, c.frequency from pay_cycles c
			where c.tenant_id=$1 and not exists (
			  select 1 from pay_runs r where r.tenant_id=$1 and r.pay_date between current_date and current_date + 7
			) limit 50`, tenantID)
		if err == nil {
			for rows6.Next() {
				var id, freq string
				_ = rows6.Scan(&id, &freq)
				findings = append(findings, Finding{Kind: "no_pay_run_soon", Detail: "Pay date soon but no pay run exists: " + freq, Entity: id})
			}
			rows6.Close()
		}
		// Profile changes waiting.
		rows7, err := tx.Query(ctx, `
			select id, field from profile_change_requests
			where tenant_id=$1 and status='pending' limit 50`, tenantID)
		if err == nil {
			for rows7.Next() {
				var id, field string
				_ = rows7.Scan(&id, &field)
				findings = append(findings, Finding{Kind: "profile_change_waiting", Detail: "Profile change waits for a decision: " + field, Entity: id})
			}
			rows7.Close()
		}
		return nil
	})
	if findings == nil {
		findings = []Finding{}
	}
	return findings, err
}

// Provenance returns the source of a finding for display.
func Provenance(kind string) string {
	switch kind {
	case "missing_bank", "missing_terms", "document_expiring", "leave_waiting",
		"timesheet_waiting", "draft_journal_old", "no_pay_run_soon",
		"profile_change_waiting", "overdue_invoice", "pay_run_due":
		return "detector"
	default:
		return "agent"
	}
}
