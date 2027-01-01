package hr

import (
	"context"
	"fmt"
	"strings"
	"time"

	"flow/api/internal/httpx"
)

// ListShiftRotations returns the published rotation plans.
func (s *Service) ListShiftRotations(ctx context.Context) ([]map[string]any, error) {
	return s.rows(ctx, `
		select r.id::text, r.employee_id::text,
		  coalesce(e.first_name || ' ' || e.last_name, '') as employee_name,
		  r.template_id::text, coalesce(st.code, '') as template_code,
		  coalesce(st.name, '') as template_name, r.start_date::text,
		  r.repeat_days, r.created_at::text
		from shift_rotations r
		left join employees e on e.id = r.employee_id and e.tenant_id = r.tenant_id
		left join shift_templates st on st.id = r.template_id and st.tenant_id = r.tenant_id
		where r.tenant_id=$1
		order by r.start_date desc, employee_name limit 500`, httpx.TenantID(ctx))
}

// RosterCoverage reports scheduled vs total staff per day and the people with
// no shift in the range. from/to are ISO dates; defaults to the last 14 days
// through the next 14 days.
func (s *Service) RosterCoverage(ctx context.Context, from, to string) (map[string]any, error) {
	now := time.Now().UTC()
	if strings.TrimSpace(from) == "" {
		from = now.AddDate(0, 0, -14).Format("2006-01-02")
	}
	if strings.TrimSpace(to) == "" {
		to = now.AddDate(0, 0, 14).Format("2006-01-02")
	}
	start, err := time.Parse("2006-01-02", from)
	if err != nil {
		return nil, httpx.BadRequest("from must look like 2026-01-01")
	}
	end, err := time.Parse("2006-01-02", to)
	if err != nil {
		return nil, httpx.BadRequest("to must look like 2026-01-01")
	}
	if end.Before(start) {
		return nil, httpx.BadRequest("to must be on or after from")
	}
	if end.Sub(start) > 90*24*time.Hour {
		return nil, httpx.BadRequest("date range must be 90 days or less")
	}
	days, err := s.rows(ctx, `
		select d::date::text as work_date,
		  (select count(distinct employee_id) from shifts where tenant_id=$1 and work_date=d::date) as scheduled,
		  (select count(*) from employees where tenant_id=$1 and status='active') as total,
		  (select count(*) from employees where tenant_id=$1 and status='active') -
		    (select count(distinct employee_id) from shifts where tenant_id=$1 and work_date=d::date) as gap
		from generate_series($2::date,$3::date,interval '1 day') d
		order by d`, httpx.TenantID(ctx), from, to)
	if err != nil {
		return nil, err
	}
	missing, err := s.rows(ctx, `
		select e.id::text, coalesce(e.first_name || ' ' || e.last_name, '') as name
		from employees e
		where e.tenant_id=$1 and e.status='active'
		  and not exists (
		    select 1 from shifts s where s.tenant_id=e.tenant_id and s.employee_id=e.id
		      and s.work_date >= $2::date and s.work_date <= $3::date
		  )
		order by name limit 500`, httpx.TenantID(ctx), from, to)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"from":                     from,
		"to":                       to,
		"days":                     days,
		"employees_without_shifts": missing,
		"summary":                  fmt.Sprintf("%d days, %d people with no shift in range", len(days), len(missing)),
	}, nil
}
