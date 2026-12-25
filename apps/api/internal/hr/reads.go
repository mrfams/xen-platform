package hr

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/httpx"
)

// Read layer for HR.
//
// Many HR records could be created but never listed. This file adds the
// missing reads. Rows come back as plain maps with the database column
// names, so the screen shows exactly what is stored. Money stays in
// integer cents. Numeric columns are cast to text so no float appears.

func (s *Service) rows(ctx context.Context, sql string, args ...any) ([]map[string]any, error) {
	out := []map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, sql, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		fds := rows.FieldDescriptions()
		for rows.Next() {
			vals, err := rows.Values()
			if err != nil {
				return err
			}
			m := make(map[string]any, len(fds))
			for i, fd := range fds {
				m[string(fd.Name)] = jsonSafeValue(vals[i])
			}
			out = append(out, m)
		}
		return rows.Err()
	})
	return out, err
}

// jsonSafeValue turns database values that JSON cannot show correctly into
// plain values. A UUID from pgx arrives as [16]byte and would encode as a
// list of numbers, so show the normal UUID text instead.
func jsonSafeValue(v any) any {
	if b, ok := v.([16]byte); ok {
		return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
	}
	return v
}

// ---------- employments ----------

func (s *Service) ListEmployments(ctx context.Context, employeeID string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select m.id, m.employee_id, m.code, m.kind, m.label, m.effective_from::text, coalesce(m.effective_to::text,'') as effective_to,
		       m.status, coalesce(m.job_title,'') as job_title, coalesce(m.location,'') as location,
		       coalesce(m.worker_type,'') as worker_type, coalesce(m.grade,'') as grade, coalesce(m.level,'') as level,
		       coalesce(m.classification_code,'') as classification_code, coalesce(m.arrangement_code,'') as arrangement_code,
		       m.fte_hundredths, m.notice_days, coalesce(m.probation_end_date::text,'') as probation_end_date,
		       coalesce(m.department_id::text,'') as department_id, coalesce(d.name,'') as department_name,
		       coalesce(m.position_id::text,'') as position_id, coalesce(p.title,'') as position_title,
		       coalesce(m.manager_id::text,'') as manager_id,
		       coalesce(mgr.first_name || ' ' || mgr.last_name,'') as manager_name,
		       coalesce(m.legal_entity_id::text,'') as legal_entity_id, coalesce(le.name,'') as legal_entity_name,
		       coalesce(m.cost_center_id::text,'') as cost_center_id, coalesce(cc.name,'') as cost_center_name,
		       coalesce(m.project_id::text,'') as project_id, coalesce(pr.name,'') as project_name,
		       coalesce(m.pay_group_id::text,'') as pay_group_id
		from employments m
		left join departments d on d.id = m.department_id and d.tenant_id = m.tenant_id
		left join positions p on p.id = m.position_id and p.tenant_id = m.tenant_id
		left join employees mgr on mgr.id = m.manager_id and mgr.tenant_id = m.tenant_id
		left join legal_entities le on le.id = m.legal_entity_id and le.tenant_id = m.tenant_id
		left join cost_centers cc on cc.id = m.cost_center_id and cc.tenant_id = m.tenant_id
		left join projects pr on pr.id = m.project_id and pr.tenant_id = m.tenant_id
		where m.tenant_id=$1 and ($2='' or m.employee_id=$2::uuid)
		order by m.effective_from, m.created_at`, httpx.TenantID(ctx), employeeID)
}

// ---------- profile ----------

type Profile struct {
	Person       EmployeeView     `json:"person"`
	Employments  []map[string]any `json:"employments"`
	Contracts    []ContractView   `json:"contracts"`
	Documents    []DocumentView   `json:"documents"`
	Leave        []map[string]any `json:"leave_balances"`
	Onboarding   []OnboardView    `json:"onboarding"`
	Changes      []ChangeView     `json:"changes"`
	Status       []map[string]any `json:"status_history"`
	Permits      []map[string]any `json:"permits"`
	Assignments  []map[string]any `json:"assignments"`
	Goals        []map[string]any `json:"goals"`
	Enrolments   []map[string]any `json:"enrolments"`
	Loans        []map[string]any `json:"loans"`
	Benefits     []map[string]any `json:"benefits"`
	Pension      []map[string]any `json:"pension"`
	Reviews      []map[string]any `json:"reviews"`
	Skills       []map[string]any `json:"skills"`
	OpenContract int              `json:"open_contracts"`
}

// Profile returns one person with everything a person screen needs, in
// one call. Each part is read with the same tenant guard, so nothing
// from another company can appear.
func (s *Service) Profile(ctx context.Context, employeeID string) (Profile, error) {
	person, err := s.GetEmployee(ctx, employeeID)
	if err != nil {
		return Profile{}, err
	}
	p := Profile{Person: person}

	if p.Employments, err = s.ListEmployments(ctx, employeeID); err != nil {
		return Profile{}, err
	}
	if p.Contracts, err = s.ListContracts(ctx, employeeID, "", 0); err != nil {
		return Profile{}, err
	}
	for _, c := range p.Contracts {
		if c.Status == "active" {
			p.OpenContract++
		}
	}
	if p.Documents, err = s.ListDocuments(ctx, employeeID, 0); err != nil {
		return Profile{}, err
	}
	if p.Leave, err = s.rows(ctx, `
		select kind, year, ent_hundredths, carryover_hundredths
		from leave_balances where tenant_id=$1 and employee_id=$2::uuid
		order by year desc, kind`, httpx.TenantID(ctx), employeeID); err != nil {
		return Profile{}, err
	}
	if p.Onboarding, err = s.ListOnboarding(ctx, employeeID); err != nil {
		return Profile{}, err
	}
	if p.Changes, err = s.ListChanges(ctx, employeeID, ""); err != nil {
		return Profile{}, err
	}
	if p.Status, err = s.rows(ctx, `
		select old_status, new_status, reason, created_at::text
		from employee_status_history where tenant_id=$1 and employee_id=$2::uuid
		order by created_at desc limit 50`, httpx.TenantID(ctx), employeeID); err != nil {
		return Profile{}, err
	}
	if p.Permits, err = s.rows(ctx, `
		select doc_type, doc_number, issuing_country, status, issued_on::text, expires_on::text,
		       case when expires_on is null then 0 else (expires_on - current_date) end as days_to_expiry
		from employee_permit_documents where tenant_id=$1 and employee_id=$2::uuid
		order by expires_on nulls last`, httpx.TenantID(ctx), employeeID); err != nil {
		return Profile{}, err
	}
	if p.Assignments, err = s.rows(ctx, `
		select a.id, a.effective_from::text, coalesce(a.effective_to::text,'') as effective_to,
		       coalesce(d.name,'') as department, coalesce(le.name,'') as entity,
		       coalesce(cc.name,'') as cost_center, coalesce(pr.name,'') as project,
		       coalesce(po.title,'') as position
		from employee_assignments a
		left join departments d on d.id=a.department_id and d.tenant_id=a.tenant_id
		left join legal_entities le on le.id=a.entity_id and le.tenant_id=a.tenant_id
		left join cost_centers cc on cc.id=a.cost_center_id and cc.tenant_id=a.tenant_id
		left join projects pr on pr.id=a.project_id and pr.tenant_id=a.tenant_id
		left join positions po on po.id=a.position_id and po.tenant_id=a.tenant_id
		where a.tenant_id=$1 and a.employee_id=$2::uuid
		order by a.effective_from desc`, httpx.TenantID(ctx), employeeID); err != nil {
		return Profile{}, err
	}
	if p.Goals, err = s.rows(ctx, `
		select id, title, progress_hundredths, created_at::text from employee_goals
		where tenant_id=$1 and employee_id=$2::uuid order by created_at desc limit 50`,
		httpx.TenantID(ctx), employeeID); err != nil {
		return Profile{}, err
	}
	if p.Enrolments, err = s.rows(ctx, `
		select e.id, e.course_id, c.title, e.status, e.required,
		       coalesce(e.due_on::text,'') as due_on,
		       case when e.due_on is null then null else (e.due_on - current_date) end as days_to_due,
		       coalesce(e.completed_at::text,'') as completed_at
		from course_enrolments e join courses c on c.id=e.course_id and c.tenant_id=e.tenant_id
		where e.tenant_id=$1 and e.employee_id=$2::uuid order by e.due_on nulls last, e.completed_at desc nulls last, c.title`,
		httpx.TenantID(ctx), employeeID); err != nil {
		return Profile{}, err
	}
	if p.Reviews, err = s.rows(ctx, `
		select r.id, r.cycle_id, c.name as cycle_name, r.reviewer_kind, r.rating,
		       r.summary, r.self_summary, r.manager_summary, r.strengths, r.improvements,
		       r.pip, r.pip_summary, r.status, coalesce(r.reviewer_id::text,'') as reviewer_id,
		       coalesce(rv.first_name || ' ' || rv.last_name,'') as reviewer_name,
		       coalesce(r.acknowledged_at::text,'') as acknowledged_at,
		       coalesce(r.closed_at::text,'') as closed_at, r.created_at::text,
		       (select coalesce(json_agg(json_build_object(
		          'label', ps.label, 'rating', ps.rating, 'note', ps.note,
		          'criterion_id', coalesce(ps.criterion_id::text,'')) order by ps.label), '[]'::json)
		        from performance_scores ps where ps.tenant_id=r.tenant_id and ps.review_id=r.id) as scores
		from performance_reviews r
		join performance_cycles c on c.id=r.cycle_id and c.tenant_id=r.tenant_id
		left join employees rv on rv.id=r.reviewer_id and rv.tenant_id=r.tenant_id
		where r.tenant_id=$1 and r.employee_id=$2::uuid
		order by r.created_at desc limit 100`, httpx.TenantID(ctx), employeeID); err != nil {
		return Profile{}, err
	}
	if p.Skills, err = s.ListSkills(ctx, employeeID, ""); err != nil {
		return Profile{}, err
	}
	if p.Loans, err = s.rows(ctx, `
		select id, code, principal_cents, per_period_cents, fixed_cents, pct_bps, status,
		       effective_from::text, coalesce(effective_to::text,'') as effective_to
		from employee_loans where tenant_id=$1 and employee_id=$2::uuid order by created_at desc`,
		httpx.TenantID(ctx), employeeID); err != nil {
		return Profile{}, err
	}
	if p.Benefits, err = s.rows(ctx, `
		select e.id, b.code, b.name, b.kind, e.calc_type, e.employee_cents, e.employee_bps,
		       e.employer_cents, e.employer_bps, e.annual_cap_cents, e.status,
		       e.effective_from::text, coalesce(e.effective_to::text,'') as effective_to
		from benefit_enrollments e join benefit_plans b on b.id=e.plan_id and b.tenant_id=e.tenant_id
		where e.tenant_id=$1 and e.employee_id=$2::uuid order by e.created_at desc`,
		httpx.TenantID(ctx), employeeID); err != nil {
		return Profile{}, err
	}
	if p.Pension, err = s.rows(ctx, `
		select e.id, s.code, s.name, e.employee_bps, e.employer_bps, e.salary_sacrifice, e.status,
		       coalesce(e.opt_out_date::text,'') as opt_out_date, e.effective_from::text
		from pension_enrollments e join pension_schemes s on s.id=e.scheme_id and s.tenant_id=e.tenant_id
		where e.tenant_id=$1 and e.employee_id=$2::uuid order by e.created_at desc`,
		httpx.TenantID(ctx), employeeID); err != nil {
		return Profile{}, err
	}
	return p, nil
}

// ---------- recruitment ----------

func (s *Service) ListJobs(ctx context.Context, status string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select j.id, j.title, j.status, coalesce(d.name,'') as department, j.created_at::text,
		       (select count(*) from candidates c where c.tenant_id=j.tenant_id and c.job_id=j.id) as candidate_count
		from jobs j left join departments d on d.id=j.department_id and d.tenant_id=j.tenant_id
		where j.tenant_id=$1 and ($2='' or j.status=$2)
		order by j.created_at desc limit 200`, httpx.TenantID(ctx), status)
}

func (s *Service) ListCandidates(ctx context.Context, jobID, stage string) ([]map[string]any, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return nil, err
	}
	return s.rows(ctx, `
		select c.id, c.job_id, coalesce(j.title,'') as job_title, c.first_name, c.last_name, c.email,
		       c.stage, coalesce(c.employee_id::text,'') as employee_id, c.created_at::text,
		       (select count(*) from candidate_interviews i where i.tenant_id=c.tenant_id and i.candidate_id=c.id) as interview_count
		from candidates c left join jobs j on j.id=c.job_id and j.tenant_id=c.tenant_id
		where c.tenant_id=$1 and ($2='' or c.job_id=$2::uuid) and ($3='' or c.stage=$3)
		order by c.created_at desc limit 500`, httpx.TenantID(ctx), jobID, stage)
}

func (s *Service) ListInterviews(ctx context.Context, candidateID string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select id, candidate_id, scheduled_at::text, interviewer, outcome
		from candidate_interviews where tenant_id=$1 and ($2='' or candidate_id=$2::uuid)
		order by scheduled_at desc limit 200`, httpx.TenantID(ctx), candidateID)
}

// ---------- performance ----------

func (s *Service) ListPerformanceCycles(ctx context.Context) ([]map[string]any, error) {
	return s.rows(ctx, `
		select c.id, c.name, c.period_start::text, c.period_end::text, c.status, c.kind
		       ,(select count(*) from performance_reviews r where r.tenant_id=c.tenant_id and r.cycle_id=c.id) as review_count
		from performance_cycles c where c.tenant_id=$1 order by c.period_end desc limit 100`, httpx.TenantID(ctx))
}

func (s *Service) ListReviews(ctx context.Context, cycleID, employeeID string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select r.id, r.cycle_id, r.employee_id, coalesce(e.first_name || ' ' || e.last_name,'') as employee_name,
		       coalesce(rv.first_name || ' ' || rv.last_name,'') as reviewer_name,
		       r.reviewer_kind, r.pip, r.self_summary, r.manager_summary,
		       r.rating, r.summary, r.status, r.created_at::text
		from performance_reviews r
		left join employees e on e.id=r.employee_id and e.tenant_id=r.tenant_id
		left join employees rv on rv.id=r.reviewer_id and rv.tenant_id=r.tenant_id
		where r.tenant_id=$1 and ($2='' or r.cycle_id=$2::uuid) and ($3='' or r.employee_id=$3::uuid)
		order by r.created_at desc limit 500`, httpx.TenantID(ctx), cycleID, employeeID)
}

func (s *Service) ListGoals(ctx context.Context, employeeID string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select g.id, g.employee_id, coalesce(e.first_name || ' ' || e.last_name,'') as employee_name,
		       g.title, g.progress_hundredths, g.created_at::text
		from employee_goals g left join employees e on e.id=g.employee_id and e.tenant_id=g.tenant_id
		where g.tenant_id=$1 and ($2='' or g.employee_id=$2::uuid)
		order by g.created_at desc limit 500`, httpx.TenantID(ctx), employeeID)
}

// ---------- pay fairness ----------

func (s *Service) ListSalaryBands(ctx context.Context) ([]map[string]any, error) {
	return s.rows(ctx, `
		select b.id, b.job_level, coalesce(d.name,'') as department, b.min_cents, b.max_cents, b.created_at::text
		from salary_bands b left join departments d on d.id=b.department_id and d.tenant_id=b.tenant_id
		where b.tenant_id=$1 order by b.job_level limit 200`, httpx.TenantID(ctx))
}

func (s *Service) ListRaiseProposals(ctx context.Context, status string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select r.id, r.employee_id, coalesce(e.first_name || ' ' || e.last_name,'') as employee_name,
		       r.propose_cents, r.effective_from::text, r.outside_band, r.status, r.created_at::text
		from raise_proposals r left join employees e on e.id=r.employee_id and e.tenant_id=r.tenant_id
		where r.tenant_id=$1 and ($2='' or r.status=$2)
		order by r.created_at desc limit 200`, httpx.TenantID(ctx), status)
}

// ---------- policy, learning, surveys ----------

func (s *Service) ListPolicies(ctx context.Context) ([]map[string]any, error) {
	return s.rows(ctx, `
		select p.id, p.title, p.body, p.created_at::text,
		       (select count(*) from hr_policy_acknowledgements a where a.tenant_id=p.tenant_id and a.policy_id=p.id) as acknowledged
		from hr_policies p where p.tenant_id=$1 order by p.created_at desc limit 200`, httpx.TenantID(ctx))
}

func (s *Service) ListCourses(ctx context.Context) ([]map[string]any, error) {
	return s.rows(ctx, `
		select c.id, c.title, c.created_at::text,
		       (select count(*) from course_enrolments e where e.tenant_id=c.tenant_id and e.course_id=c.id) as enrolled,
		       (select count(*) from course_enrolments e where e.tenant_id=c.tenant_id and e.course_id=c.id and e.status='completed') as completed
		from courses c where c.tenant_id=$1 order by c.created_at desc limit 200`, httpx.TenantID(ctx))
}

func (s *Service) ListEnrolments(ctx context.Context, courseID, employeeID string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select e.id, e.course_id, coalesce(c.title,'') as course_title, e.employee_id,
		       coalesce(emp.first_name || ' ' || emp.last_name,'') as employee_name,
		       e.status, coalesce(e.completed_at::text,'') as completed_at
		from course_enrolments e
		left join courses c on c.id=e.course_id and c.tenant_id=e.tenant_id
		left join employees emp on emp.id=e.employee_id and emp.tenant_id=e.tenant_id
		where e.tenant_id=$1 and ($2='' or e.course_id=$2::uuid) and ($3='' or e.employee_id=$3::uuid)
		order by e.completed_at desc nulls last limit 500`, httpx.TenantID(ctx), courseID, employeeID)
}

func (s *Service) ListSurveys(ctx context.Context) ([]map[string]any, error) {
	return s.rows(ctx, `
		select s.id, s.title, s.question, s.created_at::text,
		       (select count(*) from survey_responses r where r.tenant_id=s.tenant_id and r.survey_id=s.id) as responses
		from surveys s where s.tenant_id=$1 order by s.created_at desc limit 200`, httpx.TenantID(ctx))
}

// ---------- benefits, pension, loans ----------

func (s *Service) ListBenefitPlans(ctx context.Context) ([]map[string]any, error) {
	return s.rows(ctx, `
		select id, code, name, kind, active, note from benefit_plans
		where tenant_id=$1 order by active desc, name limit 200`, httpx.TenantID(ctx))
}

func (s *Service) ListBenefitEnrolments(ctx context.Context, employeeID string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select e.id, e.employee_id, coalesce(emp.first_name || ' ' || emp.last_name,'') as employee_name,
		       b.code, b.name, e.employee_cents, e.employee_bps, e.employer_cents, e.employer_bps,
		       e.annual_cap_cents, e.status, e.effective_from::text, coalesce(e.effective_to::text,'') as effective_to
		from benefit_enrollments e
		join benefit_plans b on b.id=e.plan_id and b.tenant_id=e.tenant_id
		left join employees emp on emp.id=e.employee_id and emp.tenant_id=e.tenant_id
		where e.tenant_id=$1 and ($2='' or e.employee_id=$2::uuid)
		order by e.created_at desc limit 500`, httpx.TenantID(ctx), employeeID)
}

func (s *Service) ListPensionSchemes(ctx context.Context) ([]map[string]any, error) {
	return s.rows(ctx, `
		select id, code, name, salary_sacrifice, auto_enrol, min_age, max_age, min_earnings_cents,
		       employee_bps, employer_bps, active from pension_schemes
		where tenant_id=$1 order by active desc, name limit 200`, httpx.TenantID(ctx))
}

func (s *Service) ListPensionEnrolments(ctx context.Context, employeeID string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select e.id, e.employee_id, coalesce(emp.first_name || ' ' || emp.last_name,'') as employee_name,
		       s.code, s.name, e.employee_bps, e.employer_bps, e.salary_sacrifice, e.status,
		       coalesce(e.opt_out_date::text,'') as opt_out_date, e.effective_from::text
		from pension_enrollments e
		join pension_schemes s on s.id=e.scheme_id and s.tenant_id=e.tenant_id
		left join employees emp on emp.id=e.employee_id and emp.tenant_id=e.tenant_id
		where e.tenant_id=$1 and ($2='' or e.employee_id=$2::uuid)
		order by e.created_at desc limit 500`, httpx.TenantID(ctx), employeeID)
}

func (s *Service) ListLoans(ctx context.Context, employeeID string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select l.id, l.employee_id, coalesce(e.first_name || ' ' || e.last_name,'') as employee_name,
		       l.code, l.principal_cents, l.per_period_cents, l.fixed_cents, l.pct_bps, l.status,
		       l.effective_from::text, coalesce(l.effective_to::text,'') as effective_to
		from employee_loans l left join employees e on e.id=l.employee_id and e.tenant_id=l.tenant_id
		where l.tenant_id=$1 and ($2='' or l.employee_id=$2::uuid)
		order by l.created_at desc limit 500`, httpx.TenantID(ctx), employeeID)
}

// ---------- workflows and planning ----------

func (s *Service) ListWorkflows(ctx context.Context, entityType, state string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select id, entity_type, entity_id, state, current_step, created_at::text, updated_at::text
		from workflow_instances
		where tenant_id=$1 and ($2='' or entity_type=$2) and ($3='' or state=$3)
		order by created_at desc limit 200`, httpx.TenantID(ctx), entityType, state)
}

func (s *Service) ListHeadcountPlans(ctx context.Context, periodMonth string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select h.id, h.period_month, coalesce(d.name,'') as department, coalesce(le.name,'') as entity,
		       h.planned, h.planned_cost_cents
		from headcount_plans h
		left join departments d on d.id=h.department_id and d.tenant_id=h.tenant_id
		left join legal_entities le on le.id=h.entity_id and le.tenant_id=h.tenant_id
		where h.tenant_id=$1 and ($2='' or h.period_month=$2)
		order by h.period_month desc limit 200`, httpx.TenantID(ctx), periodMonth)
}

// ---------- org lists ----------

func (s *Service) ListAssignments(ctx context.Context, employeeID string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select a.id, a.employee_id, coalesce(e.first_name || ' ' || e.last_name,'') as employee_name,
		       coalesce(d.name,'') as department, coalesce(le.name,'') as entity,
		       coalesce(cc.name,'') as cost_center, coalesce(pr.name,'') as project,
		       coalesce(po.title,'') as position, a.effective_from::text, coalesce(a.effective_to::text,'') as effective_to
		from employee_assignments a
		left join employees e on e.id=a.employee_id and e.tenant_id=a.tenant_id
		left join departments d on d.id=a.department_id and d.tenant_id=a.tenant_id
		left join legal_entities le on le.id=a.entity_id and le.tenant_id=a.tenant_id
		left join cost_centers cc on cc.id=a.cost_center_id and cc.tenant_id=a.tenant_id
		left join projects pr on pr.id=a.project_id and pr.tenant_id=a.tenant_id
		left join positions po on po.id=a.position_id and po.tenant_id=a.tenant_id
		where a.tenant_id=$1 and ($2='' or a.employee_id=$2::uuid)
		order by a.effective_from desc limit 500`, httpx.TenantID(ctx), employeeID)
}

func (s *Service) ListPermits(ctx context.Context, employeeID string) ([]map[string]any, error) {
	return s.rows(ctx, `
		select p.employee_id, coalesce(e.first_name || ' ' || e.last_name,'') as employee_name,
		       p.doc_type, p.doc_number, p.issuing_country, p.status, p.issued_on::text, p.expires_on::text,
		       case when p.expires_on is null then 0 else (p.expires_on - current_date) end as days_to_expiry
		from employee_permit_documents p left join employees e on e.id=p.employee_id and e.tenant_id=p.tenant_id
		where p.tenant_id=$1 and ($2='' or p.employee_id=$2::uuid)
		order by p.expires_on nulls last limit 500`, httpx.TenantID(ctx), employeeID)
}
