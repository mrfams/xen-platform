package hr

import (
	"context"

	"xeem/api/internal/httpx"
)

// ListLeaveAdjustments returns manual leave balance adjustments, newest first.
func (s *Service) ListLeaveAdjustments(ctx context.Context, employeeID string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select a.id, a.employee_id, coalesce(e.first_name || ' ' || e.last_name, '') as employee_name,
		       a.kind, a.year, a.delta_hundredths, coalesce(a.reason, '') as reason, a.created_at::text as created_at
		from leave_adjustments a
		left join employees e on e.id = a.employee_id and e.tenant_id = a.tenant_id
		where a.tenant_id=$1 and ($2='' or a.employee_id=$2::uuid)
		order by a.created_at desc limit 200`, httpx.TenantID(ctx), employeeID)
}

// ListAttendanceRules returns attendance rules as data.
func (s *Service) ListAttendanceRules(ctx context.Context) ([]map[string]any, error) {
	return s.rows(ctx, `
		select id, code, grace_minutes, deduct_bps
		from attendance_rules where tenant_id=$1 order by code limit 100`, httpx.TenantID(ctx))
}

// ListShiftTemplates returns roster shift templates.
func (s *Service) ListShiftTemplates(ctx context.Context) ([]map[string]any, error) {
	return s.rows(ctx, `
		select id, code, name, kind, hours::text as hours
		from shift_templates where tenant_id=$1 order by code limit 100`, httpx.TenantID(ctx))
}

// ListFlexEntries returns flexitime debit/credit entries for one person (or all).
func (s *Service) ListFlexEntries(ctx context.Context, employeeID string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select f.id, f.employee_id, coalesce(e.first_name || ' ' || e.last_name, '') as employee_name,
		       f.entry_date::text as entry_date, f.minutes, f.source, coalesce(f.note, '') as note
		from flex_entries f
		left join employees e on e.id = f.employee_id and e.tenant_id = f.tenant_id
		where f.tenant_id=$1 and ($2='' or f.employee_id=$2::uuid)
		order by f.entry_date desc limit 200`, httpx.TenantID(ctx), employeeID)
}

// ListWorkflowTemplates returns onboarding and offboarding workflow templates.
func (s *Service) ListWorkflowTemplates(ctx context.Context) ([]map[string]any, error) {
	return s.rows(ctx, `
		select t.id, t.kind, t.name, t.country, t.worker_type, t.active,
		       (select count(*) from workflow_template_tasks x where x.template_id=t.id and x.tenant_id=t.tenant_id) as tasks
		from workflow_templates t where t.tenant_id=$1 order by t.kind, t.name limit 100`, httpx.TenantID(ctx))
}

// ListEngagementSurveys returns surveys that measure engagement.
func (s *Service) ListEngagementSurveys(ctx context.Context) ([]map[string]any, error) {
	return s.rows(ctx, `
		select s.id, s.title, s.question, s.kind, s.status, s.created_at::text as created_at,
		       (select count(*) from survey_responses r where r.tenant_id=s.tenant_id and r.survey_id=s.id) as responses
		from surveys s where s.tenant_id=$1 and s.kind='engagement' order by s.created_at desc limit 200`, httpx.TenantID(ctx))
}
