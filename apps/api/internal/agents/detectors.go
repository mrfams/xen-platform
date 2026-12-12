package agents

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/httpx"
)

func itoa64(n int64) string { return strconv.FormatInt(n, 10) }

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
		// Overdue approved bills waiting to be paid.
		rows8, err := tx.Query(ctx, `
			select id, number from bills
			where tenant_id=$1 and status in ('approved','partial') and due_date < current_date limit 50`, tenantID)
		if err == nil {
			for rows8.Next() {
				var id, num string
				_ = rows8.Scan(&id, &num)
				findings = append(findings, Finding{Kind: "overdue_bill", Detail: "Bill overdue: " + num, Entity: id})
			}
			rows8.Close()
		}
		// Bank lines not matched for over 7 days.
		rows9, err := tx.Query(ctx, `
			select id, description from bank_lines
			where tenant_id=$1 and not matched and txn_date < current_date - 7 limit 50`, tenantID)
		if err == nil {
			for rows9.Next() {
				var id, desc string
				_ = rows9.Scan(&id, &desc)
				findings = append(findings, Finding{Kind: "unreconciled_bank_line", Detail: "Unreconciled bank line old: " + desc, Entity: id})
			}
			rows9.Close()
		}
		// Active asset with no depreciation this month.
		rows10, err := tx.Query(ctx, `
			select fa.id, fa.name from fixed_assets fa
			where fa.tenant_id=$1 and fa.status='active'
			  and not exists (select 1 from depreciation_entries de where de.asset_id=fa.id and de.period_month=to_char(current_date,'YYYY-MM'))
			  and fa.acquired_date < current_date limit 50`, tenantID)
		if err == nil {
			for rows10.Next() {
				var id, name string
				_ = rows10.Scan(&id, &name)
				findings = append(findings, Finding{Kind: "depreciation_due", Detail: "Depreciation due this month: " + name, Entity: id})
			}
			rows10.Close()
		}
		// Draft bills waiting for approval.
		rows11, err := tx.Query(ctx, `
			select id, number from bills
			where tenant_id=$1 and status='draft' and created_at < now() - interval '2 days' limit 50`, tenantID)
		if err == nil {
			for rows11.Next() {
				var id, num string
				_ = rows11.Scan(&id, &num)
				findings = append(findings, Finding{Kind: "bill_draft_old", Detail: "Draft bill waits: " + num, Entity: id})
			}
			rows11.Close()
		}
		// Phase 3: long sick or frequent short absence (90 days).
		rows12, err := tx.Query(ctx, `
			select e.id::text, e.first_name||' '||e.last_name, count(*), coalesce(sum(l.end_date - l.start_date + 1),0)
			from leave_requests l join employees e on e.id=l.employee_id
			where l.tenant_id=$1 and l.kind='sick' and l.status='approved'
			  and l.start_date >= current_date - 90
			group by e.id, e.first_name, e.last_name
			having count(*) >= 3 or coalesce(sum(l.end_date - l.start_date + 1),0) >= 14 limit 50`, tenantID)
		if err == nil {
			for rows12.Next() {
				var id, name string
				var reqs, days int64
				_ = rows12.Scan(&id, &name, &reqs, &days)
				findings = append(findings, Finding{Kind: "absence_pattern", Detail: "Sick absence pattern: " + name + " requests=" + itoa64(reqs) + " days=" + itoa64(days), Entity: id})
			}
			rows12.Close()
		}
		// Phase 3: repeated lateness (late punches this month).
		rows13, err := tx.Query(ctx, `
			select employee_id::text, count(*) from clock_punches
			where tenant_id=$1 and late_minutes > 0 and punch_in >= date_trunc('month', current_date)
			group by employee_id having count(*) >= 3 limit 50`, tenantID)
		if err == nil {
			for rows13.Next() {
				var id string
				var n int64
				_ = rows13.Scan(&id, &n)
				findings = append(findings, Finding{Kind: "late_pattern", Detail: "Repeated lateness this month: " + itoa64(n) + " times", Entity: id})
			}
			rows13.Close()
		}
		// Phase 5/6 detectors: overdue bills, held credit invoices,
		// pending expenses, low stock, stale bank lines.
		rowsB, err := tx.Query(ctx, `
			select id, number from bills
			where tenant_id=$1 and status='approved' and due_date < current_date limit 50`, tenantID)
		if err == nil {
			for rowsB.Next() {
				var id, num string
				_ = rowsB.Scan(&id, &num)
				findings = append(findings, Finding{Kind: "overdue_bill", Detail: "Approved bill overdue: " + num, Entity: id})
			}
			rowsB.Close()
		}
		rowsC, err := tx.Query(ctx, `
			select id, number from invoices
			where tenant_id=$1 and status='draft' and coalesce(memo,'') like '%credit_hold%' limit 50`, tenantID)
		if err == nil {
			for rowsC.Next() {
				var id, num string
				_ = rowsC.Scan(&id, &num)
				findings = append(findings, Finding{Kind: "credit_hold_invoice", Detail: "Invoice blocked by credit hold: " + num, Entity: id})
			}
			rowsC.Close()
		}
		rowsD, err := tx.Query(ctx, `
			select id, number from expense_claims
			where tenant_id=$1 and status='draft' and created_at < now() - interval '3 days' limit 50`, tenantID)
		if err == nil {
			for rowsD.Next() {
				var id, num string
				_ = rowsD.Scan(&id, &num)
				findings = append(findings, Finding{Kind: "expense_waiting", Detail: "Expense claim waits over 3 days: " + num, Entity: id})
			}
			rowsD.Close()
		}
		rowsE, err := tx.Query(ctx, `
			select id, number from purchase_orders
			where tenant_id=$1 and status='ordered' and issue_date < current_date - 30 limit 50`, tenantID)
		if err == nil {
			for rowsE.Next() {
				var id, num string
				_ = rowsE.Scan(&id, &num)
				findings = append(findings, Finding{Kind: "po_stale", Detail: "Open purchase order over 30 days: " + num, Entity: id})
			}
			rowsE.Close()
		}
		rowsF, err := tx.Query(ctx, `
			select id, coalesce(routing_last4,''), coalesce(account_last4,'') from employee_bank
			where tenant_id=$1 and coalesce(created_at,now()) < now() - interval '90 days' limit 50`, tenantID)
		if err == nil {
			for rowsF.Next() {
				var id string
				_ = rowsF.Scan(&id, new(string), new(string))
				findings = append(findings, Finding{Kind: "stale_bank", Detail: "Bank details not reviewed in 90 days", Entity: id})
			}
			rowsF.Close()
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
		"profile_change_waiting", "overdue_invoice", "pay_run_due",
		"overdue_bill", "unreconciled_bank_line", "depreciation_due", "bill_draft_old",
		"absence_pattern", "late_pattern":
		return "detector"
	default:
		return "agent"
	}
}
