package app

import (
	"context"
	"fmt"
	"time"

	"flow/api/internal/httpx"
)

// AgentFinding is one item surfaced by the always-running checks.
type AgentFinding struct {
	Kind     string `json:"kind"`
	Title    string `json:"title"`
	Detail   string `json:"detail"`
	Severity string `json:"severity"` // info | warn | urgent
	Link     string `json:"link,omitempty"`
}

// AgentToday computes the current set of findings for the caller's tenant.
// It is read-only and runs on demand as well as from the background ticker.
func (s *Service) AgentToday(ctx context.Context) ([]AgentFinding, error) {
	tid := httpx.TenantID(ctx)
	if tid == "" {
		return nil, httpx.Forbidden("no active organization")
	}
	out := []AgentFinding{}

	// Missing bank details for active employees.
	rows, qerr := s.Store.Pool.Query(ctx, `
		select e.id::text, coalesce(e.full_name,'')
		from employees e
		where e.tenant_id=$1 and coalesce(e.status,'active')='active'
		  and not exists (select 1 from employee_bank_details b where b.employee_id=e.id and b.tenant_id=e.tenant_id)
		limit 50`, tid)
	if qerr == nil {
		defer rows.Close()
		for rows.Next() {
			var id, name string
			if err := rows.Scan(&id, &name); err == nil {
				out = append(out, AgentFinding{
					Kind: "missing_bank_details", Severity: "warn",
					Title: "Missing bank details", Detail: fmt.Sprintf("%s has no bank details on file.", name),
					Link: "/employees/" + id,
				})
			}
		}
	}

	// Expiring documents within 30 days.
	drows, derr := s.Store.Pool.Query(ctx, `
		select d.id::text, coalesce(d.title,''), coalesce(d.expires_at::text,'')
		from documents d
		where d.tenant_id=$1 and d.expires_at is not null
		  and d.expires_at <= now() + interval '30 days' and d.expires_at >= now()
		limit 50`, tid)
	if derr == nil {
		defer drows.Close()
		for drows.Next() {
			var id, title, exp string
			if err := drows.Scan(&id, &title, &exp); err == nil {
				out = append(out, AgentFinding{
					Kind: "expiring_document", Severity: "warn",
					Title: "Document expiring soon", Detail: fmt.Sprintf("%s expires %s.", title, exp),
					Link: "/documents/" + id,
				})
			}
		}
	}

	// Overdue invoices.
	irows, ierr := s.Store.Pool.Query(ctx, `
		select i.id::text, coalesce(i.number,''), coalesce(i.due_date::text,'')
		from invoices i
		where i.tenant_id=$1 and i.status in ('sent','partial')
		  and i.due_date < now()::date
		limit 50`, tid)
	if ierr == nil {
		defer irows.Close()
		for irows.Next() {
			var id, num, due string
			if err := irows.Scan(&id, &num, &due); err == nil {
				out = append(out, AgentFinding{
					Kind: "overdue_invoice", Severity: "urgent",
					Title: "Overdue invoice", Detail: fmt.Sprintf("Invoice %s was due %s.", num, due),
					Link: "/invoices/" + id,
				})
			}
		}
	}

	// Old draft journals (older than 7 days).
	jrows, jerr := s.Store.Pool.Query(ctx, `
		select j.id::text, coalesce(j.number,''), coalesce(j.created_at::text,'')
		from journals j
		where j.tenant_id=$1 and j.status='draft' and j.created_at < now() - interval '7 days'
		limit 50`, tid)
	if jerr == nil {
		defer jrows.Close()
		for jrows.Next() {
			var id, num, created string
			if err := jrows.Scan(&id, &num, &created); err == nil {
				out = append(out, AgentFinding{
					Kind: "stale_draft_journal", Severity: "info",
					Title: "Draft journal waiting", Detail: fmt.Sprintf("Journal %s has been a draft since %s.", num, created),
					Link: "/journals/" + id,
				})
			}
		}
	}

	// Leave requests waiting approval.
	lrows, lerr := s.Store.Pool.Query(ctx, `
		select lr.id::text, coalesce(e.full_name,'')
		from leave_requests lr left join employees e on e.id=lr.employee_id
		where lr.tenant_id=$1 and lr.status='pending'
		limit 50`, tid)
	if lerr == nil {
		defer lrows.Close()
		for lrows.Next() {
			var id, name string
			if err := lrows.Scan(&id, &name); err == nil {
				out = append(out, AgentFinding{
					Kind: "pending_leave", Severity: "info",
					Title: "Leave request waiting", Detail: fmt.Sprintf("%s has a leave request waiting for approval.", name),
					Link: "/leave/" + id,
				})
			}
		}
	}

	// Timesheets submitted but not approved.
	trows, terr := s.Store.Pool.Query(ctx, `
		select t.id::text, coalesce(e.full_name,'')
		from timesheets t left join employees e on e.id=t.employee_id
		where t.tenant_id=$1 and t.status='submitted'
		limit 50`, tid)
	if terr == nil {
		defer trows.Close()
		for trows.Next() {
			var id, name string
			if err := trows.Scan(&id, &name); err == nil {
				out = append(out, AgentFinding{
					Kind: "pending_timesheet", Severity: "info",
					Title: "Timesheet waiting", Detail: fmt.Sprintf("%s submitted a timesheet for approval.", name),
					Link: "/timesheets/" + id,
				})
			}
		}
	}

	return out, nil
}

// RunAgentDetectors runs the always-running checks across every active tenant
// and stores new findings as notifications. It is idempotent-ish: it only
// inserts a notification when one with the same (tenant, kind, detail) is
// not already unread.
func (s *Service) RunAgentDetectors(ctx context.Context, urgentOnly bool) {
	rows, err := s.Store.Pool.Query(ctx, `select id::text from tenants where coalesce(status,'active')='active'`)
	if err != nil {
		return
	}
	defer rows.Close()
	var tenants []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err == nil {
			tenants = append(tenants, t)
		}
	}
	for _, tid := range tenants {
		findings, err := s.agentTodayForTenant(ctx, tid)
		if err != nil {
			continue
		}
		for _, f := range findings {
			if urgentOnly && f.Severity != "urgent" {
				continue
			}
			// Insert notification if not already present unread.
			_, _ = s.Store.Pool.Exec(ctx, `
				insert into notifications (tenant_id, kind, title, body, link)
				select $1,$2,$3,$4,$5
				where not exists (
					select 1 from notifications
					where tenant_id=$1 and kind=$2 and body=$4 and read_at is null
				)`, tid, f.Kind, f.Title, f.Detail, f.Link)
		}
	}
}

// agentTodayForTenant is the tenant-scoped variant used by the background
// runner (no HTTP context).
func (s *Service) agentTodayForTenant(ctx context.Context, tid string) ([]AgentFinding, error) {
	// Reuse AgentToday logic by running queries directly.
	out := []AgentFinding{}
	q := func(sql string, args ...any) (func() (string, string, string, error), func()) {
		rows, err := s.Store.Pool.Query(ctx, sql, args...)
		if err != nil {
			return func() (string, string, string, error) { return "", "", "", err }, func() {}
		}
		next := func() (string, string, string, error) {
			if !rows.Next() {
				return "", "", "", fmt.Errorf("done")
			}
			var a, b, c string
			if err := rows.Scan(&a, &b, &c); err != nil {
				return "", "", "", err
			}
			return a, b, c, nil
		}
		return next, func() { rows.Close() }
	}
	_ = q

	rows, _ := s.Store.Pool.Query(ctx, `
		select e.id::text, coalesce(e.full_name,'') from employees e
		where e.tenant_id=$1 and coalesce(e.status,'active')='active'
		  and not exists (select 1 from employee_bank_details b where b.employee_id=e.id and b.tenant_id=e.tenant_id)
		limit 50`, tid)
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var id, name string
			if err := rows.Scan(&id, &name); err == nil {
				out = append(out, AgentFinding{Kind: "missing_bank_details", Severity: "warn", Title: "Missing bank details", Detail: fmt.Sprintf("%s has no bank details on file.", name), Link: "/employees/" + id})
			}
		}
	}
	drows, _ := s.Store.Pool.Query(ctx, `
		select d.id::text, coalesce(d.title,''), coalesce(d.expires_at::text,'') from documents d
		where d.tenant_id=$1 and d.expires_at is not null and d.expires_at <= now() + interval '30 days' and d.expires_at >= now()
		limit 50`, tid)
	if drows != nil {
		defer drows.Close()
		for drows.Next() {
			var id, title, exp string
			if err := drows.Scan(&id, &title, &exp); err == nil {
				out = append(out, AgentFinding{Kind: "expiring_document", Severity: "warn", Title: "Document expiring soon", Detail: fmt.Sprintf("%s expires %s.", title, exp), Link: "/documents/" + id})
			}
		}
	}
	irows, _ := s.Store.Pool.Query(ctx, `
		select i.id::text, coalesce(i.number,''), coalesce(i.due_date::text,'') from invoices i
		where i.tenant_id=$1 and i.status in ('sent','partial') and i.due_date < now()::date
		limit 50`, tid)
	if irows != nil {
		defer irows.Close()
		for irows.Next() {
			var id, num, due string
			if err := irows.Scan(&id, &num, &due); err == nil {
				out = append(out, AgentFinding{Kind: "overdue_invoice", Severity: "urgent", Title: "Overdue invoice", Detail: fmt.Sprintf("Invoice %s was due %s.", num, due), Link: "/invoices/" + id})
			}
		}
	}
	return out, nil
}

// ---------- Recurring jobs ----------

type RecurringJob struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenant_id"`
	Name      string `json:"name"`
	Goal      string `json:"goal"`
	Schedule  string `json:"schedule"`
	Enabled   bool   `json:"enabled"`
	LastRunAt string `json:"last_run_at,omitempty"`
	NextRunAt string `json:"next_run_at,omitempty"`
	CreatedBy string `json:"created_by,omitempty"`
	CreatedAt string `json:"created_at"`
}

// nextRunAt returns the next scheduled run time for a job schedule.
// Supported schedules are daily, weekly and monthly.
func nextRunAt(schedule string, from time.Time) (time.Time, error) {
	from = from.UTC()
	switch schedule {
	case "daily":
		return from.Add(24 * time.Hour), nil
	case "weekly":
		return from.Add(7 * 24 * time.Hour), nil
	case "monthly":
		return from.Add(30 * 24 * time.Hour), nil
	default:
		return time.Time{}, httpx.BadRequest("schedule must be daily, weekly or monthly")
	}
}

func (s *Service) ListRecurringJobs(ctx context.Context) ([]RecurringJob, error) {
	tid := httpx.TenantID(ctx)
	rows, err := s.Store.Pool.Query(ctx, `
		select id::text, tenant_id::text, name, goal, schedule, enabled,
		       coalesce(last_run_at::text,''), coalesce(next_run_at::text,''),
		       coalesce(created_by::text,''), created_at::text
		from agent_recurring_jobs where tenant_id=$1 order by created_at desc`, tid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RecurringJob{}
	for rows.Next() {
		var j RecurringJob
		if err := rows.Scan(&j.ID, &j.TenantID, &j.Name, &j.Goal, &j.Schedule, &j.Enabled, &j.LastRunAt, &j.NextRunAt, &j.CreatedBy, &j.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Service) CreateRecurringJob(ctx context.Context, name, goal, schedule string) (RecurringJob, error) {
	tid := httpx.TenantID(ctx)
	uid := httpx.UserID(ctx)
	if name == "" || goal == "" {
		return RecurringJob{}, httpx.BadRequest("name and goal required")
	}
	if schedule == "" {
		schedule = "weekly"
	}
	nextTime, err := nextRunAt(schedule, time.Now().UTC())
	if err != nil {
		return RecurringJob{}, err
	}
	next := &nextTime
	var j RecurringJob
	row := s.Store.Pool.QueryRow(ctx, `
		insert into agent_recurring_jobs (tenant_id, name, goal, schedule, enabled, next_run_at, created_by)
		values ($1,$2,$3,$4,true,$5,nullif($6,'')::uuid)
		returning id::text, tenant_id::text, name, goal, schedule, enabled,
		          coalesce(last_run_at::text,''), coalesce(next_run_at::text,''),
		          coalesce(created_by::text,''), created_at::text`,
		tid, name, goal, schedule, next, uid)
	if err := row.Scan(&j.ID, &j.TenantID, &j.Name, &j.Goal, &j.Schedule, &j.Enabled, &j.LastRunAt, &j.NextRunAt, &j.CreatedBy, &j.CreatedAt); err != nil {
		return RecurringJob{}, err
	}
	return j, nil
}

func (s *Service) DeleteRecurringJob(ctx context.Context, id string) error {
	tid := httpx.TenantID(ctx)
	ct, err := s.Store.Pool.Exec(ctx, `delete from agent_recurring_jobs where id=$1 and tenant_id=$2`, id, tid)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return httpx.BadRequest("job not found")
	}
	return nil
}

func (s *Service) SetRecurringJobEnabled(ctx context.Context, id string, enabled bool) error {
	tid := httpx.TenantID(ctx)
	ct, err := s.Store.Pool.Exec(ctx, `update agent_recurring_jobs set enabled=$3, updated_at=now() where id=$1 and tenant_id=$2`, id, tid, enabled)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return httpx.NotFound("job not found")
	}
	return nil
}

// MarkRecurringJobDue makes a job due now so the background runner picks it up.
func (s *Service) MarkRecurringJobDue(ctx context.Context, id string) error {
	tid := httpx.TenantID(ctx)
	ct, err := s.Store.Pool.Exec(ctx, `update agent_recurring_jobs set next_run_at=now(), updated_at=now() where id=$1 and tenant_id=$2`, id, tid)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return httpx.NotFound("job not found")
	}
	return nil
}

// RunDueRecurringJobs marks due jobs as run and records a notification so a
// human can act. Actual execution of the goal is performed by the agent
// service; this keeps the schedule and audit trail in the API.
func (s *Service) RunDueRecurringJobs(ctx context.Context) {
	rows, err := s.Store.Pool.Query(ctx, `
		select id::text, tenant_id::text, name, goal, schedule from agent_recurring_jobs
		where enabled=true and (next_run_at is null or next_run_at <= now())`)
	if err != nil {
		return
	}
	type job struct {
		id, tid, name, goal, schedule string
	}
	var due []job
	for rows.Next() {
		var j job
		if err := rows.Scan(&j.id, &j.tid, &j.name, &j.goal, &j.schedule); err != nil {
			rows.Close()
			return
		}
		due = append(due, j)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return
	}
	rows.Close()
	for _, j := range due {
		_, _ = s.Store.Pool.Exec(ctx, `
			insert into notifications (tenant_id, kind, title, body, link)
			values ($1,'agent_recurring_job',$2,$3,'/agents')`, j.tid, "Recurring job due: "+j.name, j.goal)
		next, err := nextRunAt(j.schedule, time.Now().UTC())
		if err != nil {
			next = time.Now().UTC().Add(7 * 24 * time.Hour)
		}
		_, _ = s.Store.Pool.Exec(ctx, `
			update agent_recurring_jobs set last_run_at=now(), next_run_at=$3, updated_at=now()
			where id=$1 and tenant_id=$2`, j.id, j.tid, next)
	}
}
