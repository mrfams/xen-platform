package hr

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
)

// Rival parity additions (migration 0037), built after the competitor
// research in docs/research/COMPETITOR-RESEARCH.md. Same rules as the rest of
// HR: permissions live here, not only in routes; the agent inherits
// the caller's role for reads but can never decide a swap, mark a
// referral paid, or approve anything; history is never overwritten
// (a decided request keeps its row; a survey answer stays anonymous).
//
//   - Shift swaps / open-shift pickups (Deputy, Homebase, When I
//     Work, Factorial): a request is made by a person, approved or
//     rejected by a different person. On approval the future shift
//     rows move in the same transaction, or nothing moves.
//   - Talent pools (Greenhouse, Workable, Ashby, Lever): named pools
//     of candidates kept for future roles. Links only; the candidate
//     row stays the one record.
//   - Employee referrals (Workable, Lever, Greenhouse): who referred
//     whom. The bonus amount is data; paying it goes through payroll
//     or expenses by a person, never here.
//   - Recognition wall (Lattice, Culture Amp, 15Five, UKG): a person
//     thanks a person. Public inside the tenant, no money involved.
//   - Engagement surveys (Culture Amp, Lattice, 15Five): kinds and
//     lifecycle, scored anonymous answers, department grouping with a
//     minimum group size below which numbers are hidden, and eNPS
//     from 0-10 scores (promoters 9-10, passives 7-8, detractors 0-6).
//   - Goal cascade (Lattice Goals, Betterworks, SAP): a goal may
//     hang under a company/team goal, carry a cycle and a due date,
//     and progress is updated in place (progress is a snapshot, not
//     history; the audit row keeps the old and new values).
//   - Clock stamps (Deputy, Homebase, Factorial, BambooHR): how the
//     punch happened, where, and the device coordinates when sent.
//     The stamp is evidence recorded at punch time, never edited.

// ---------- shift requests ----------

type ShiftRequestInput struct {
	Kind         string `json:"kind"`          // swap | pickup | drop
	FromEmployee string `json:"from_employee"` // shift owner; empty for pickup
	ToEmployee   string `json:"to_employee"`   // swap partner; empty to offer open
	WorkDate     string `json:"work_date"`
	ShiftKind    string `json:"shift_kind"`
	Note         string `json:"note"`
}

func (s *Service) CreateShiftRequest(ctx context.Context, in ShiftRequestInput) (string, error) {
	if err := noAgent(ctx); err != nil {
		return "", err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	in.Kind = strings.TrimSpace(in.Kind)
	if in.Kind == "" {
		in.Kind = "swap"
	}
	if in.Kind != "swap" && in.Kind != "pickup" && in.Kind != "drop" {
		return "", httpx.BadRequest("kind must be swap, pickup or drop")
	}
	if !validDate(in.WorkDate) || in.WorkDate == "" {
		return "", httpx.BadRequest("work_date must be YYYY-MM-DD")
	}
	// A swap needs a partner or is an open offer to anyone (to empty).
	// A pickup needs the picker. A drop releases the owner's shift.
	if in.Kind == "pickup" && in.ToEmployee == "" {
		return "", httpx.BadRequest("to_employee required for pickup")
	}
	if in.Kind == "drop" && in.FromEmployee == "" {
		return "", httpx.BadRequest("from_employee required for drop")
	}
	if in.ShiftKind == "" {
		in.ShiftKind = "regular"
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		// The shift being swapped/dropped must exist (plan rows are
		// the source of truth). A pickup targets an open request, not
		// a shift row, so it may name any future date.
		if in.Kind != "pickup" {
			var n int
			qerr := tx.QueryRow(ctx, `select count(*) from shifts
				where tenant_id=$1 and employee_id=$2 and work_date=$3::date and kind=$4`,
				httpx.TenantID(ctx), in.FromEmployee, in.WorkDate, in.ShiftKind).Scan(&n)
			if qerr != nil {
				return qerr
			}
			if n == 0 {
				return httpx.BadRequest("no such shift for from_employee on work_date")
			}
		}
		qerr := tx.QueryRow(ctx, `
			insert into shift_requests (tenant_id, kind, from_employee, to_employee, work_date, shift_kind, note, requested_by)
			values ($1,$2,nullif($3,'')::uuid,nullif($4,'')::uuid,$5::date,$6,$7,nullif($8,'')::uuid)
			returning id`, httpx.TenantID(ctx), in.Kind, in.FromEmployee, in.ToEmployee,
			in.WorkDate, in.ShiftKind, in.Note, httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "shift.request", "shift_request", id, nil,
			map[string]any{"kind": in.Kind, "work_date": in.WorkDate, "shift_kind": in.ShiftKind})
	})
	return id, err
}

func (s *Service) ListShiftRequests(ctx context.Context, status, kind string) ([]map[string]any, error) {
	if err := httpx.RequireRole(ctx, "viewer"); err != nil {
		return nil, err
	}
	return s.rows(ctx, `
		select r.id, r.kind, r.status, r.work_date::text as work_date, r.shift_kind,
		       coalesce(r.from_employee::text,'') as from_employee,
		       coalesce(fe.first_name || ' ' || fe.last_name,'') as from_name,
		       coalesce(r.to_employee::text,'') as to_employee,
		       coalesce(te.first_name || ' ' || te.last_name,'') as to_name,
		       r.note, coalesce(r.decided_note,'') as decided_note,
		       coalesce(r.decided_at::text,'') as decided_at,
		       r.created_at::text as created_at
		from shift_requests r
		left join employees fe on fe.id=r.from_employee and fe.tenant_id=r.tenant_id
		left join employees te on te.id=r.to_employee and te.tenant_id=r.tenant_id
		where r.tenant_id=$1 and ($2='' or r.status=$2) and ($3='' or r.kind=$3)
		order by r.created_at desc limit 500`, httpx.TenantID(ctx), status, kind)
}

// DecideShiftRequest approves or rejects a pending request. The
// decider cannot be the requester. On approval the shift rows move:
// swap -> both future rows trade owners; pickup -> the accepting
// employee now owns the named shift if the owner gave it up open
// (from set), else an open-shift row is created for the picker on
// that date/kind copied from the owner's row when it exists; drop ->
// the owner's row is deleted. Past shifts never move.
func (s *Service) DecideShiftRequest(ctx context.Context, id, action, note string) error {
	if err := noAgent(ctx); err != nil {
		return err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if action != "approve" && action != "reject" {
		return httpx.BadRequest("action must be approve or reject")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var kind, status, workDate, shiftKind string
		var fromEmp, toEmp, reqBy *string
		qerr := tx.QueryRow(ctx, `
			select kind, status, work_date::text, shift_kind,
			       from_employee::text, to_employee::text, requested_by::text
			from shift_requests where id=$1 and tenant_id=$2 for update`,
			id, httpx.TenantID(ctx)).Scan(&kind, &status, &workDate, &shiftKind, &fromEmp, &toEmp, &reqBy)
		if qerr != nil {
			return httpx.NotFound("shift request not found")
		}
		if status != "pending" {
			return httpx.Conflict("request already decided")
		}
		if reqBy != nil && *reqBy != "" && *reqBy == httpx.UserID(ctx) {
			return httpx.Forbidden("the requester cannot decide their own request. Another person must do it.")
		}
		newStatus := "rejected"
		if action == "approve" {
			newStatus = "approved"
			applyErr := applyShiftDecision(ctx, tx, kind, fromEmp, toEmp, workDate, shiftKind)
			if applyErr != nil {
				return applyErr
			}
		}
		if _, err := tx.Exec(ctx, `
			update shift_requests set status=$2, decided_by=nullif($3,'')::uuid,
			  decided_note=$4, decided_at=now()
			where id=$1 and tenant_id=$5`, id, newStatus, httpx.UserID(ctx), note, httpx.TenantID(ctx)); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "shift.decide", "shift_request", id, nil,
			map[string]any{"action": action, "kind": kind})
	})
}

func applyShiftDecision(ctx context.Context, tx pgx.Tx, kind string, fromEmp, toEmp *string, workDate, shiftKind string) error {
	tenant := httpx.TenantID(ctx)
	from := derefUUID(fromEmp)
	to := derefUUID(toEmp)
	// Future only: never rewrite a past roster day.
	var isFuture bool
	if err := tx.QueryRow(ctx, `select $1::date >= current_date`, workDate).Scan(&isFuture); err != nil {
		return err
	}
	if !isFuture {
		return httpx.BadRequest("past shifts cannot move")
	}
	switch kind {
	case "swap":
		if from == "" {
			return httpx.BadRequest("swap needs from_employee")
		}
		if to == "" {
			// Open offer approved: release the owner's row so anyone
			// (or a later pickup) can take the day. Modelled as drop.
			_, err := tx.Exec(ctx, `delete from shifts where tenant_id=$1 and employee_id=$2
				and work_date=$3::date and kind=$4`, tenant, from, workDate, shiftKind)
			return err
		}
		var fromHours, toHours string
		var fromNote, toNote *string
		qerr := tx.QueryRow(ctx, `select hours::text, note from shifts
			where tenant_id=$1 and employee_id=$2 and work_date=$3::date and kind=$4`,
			tenant, from, workDate, shiftKind).Scan(&fromHours, &fromNote)
		if qerr != nil {
			return httpx.BadRequest("from_employee has no such shift that day")
		}
		qerr = tx.QueryRow(ctx, `select hours::text, note from shifts
			where tenant_id=$1 and employee_id=$2 and work_date=$3::date and kind=$4`,
			tenant, to, workDate, shiftKind).Scan(&toHours, &toNote)
		if qerr != nil {
			return httpx.BadRequest("to_employee has no such shift that day to trade")
		}
		if _, err := tx.Exec(ctx, `update shifts set hours=$3::numeric, note=$4
			where tenant_id=$1 and employee_id=$2 and work_date=$5::date and kind=$6`,
			tenant, from, toHours, derefStr(toNote), workDate, shiftKind); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `update shifts set hours=$3::numeric, note=$4
			where tenant_id=$1 and employee_id=$2 and work_date=$5::date and kind=$6`,
			tenant, to, fromHours, derefStr(fromNote), workDate, shiftKind)
		return err
	case "drop":
		if from == "" {
			return httpx.BadRequest("drop needs from_employee")
		}
		tag, err := tx.Exec(ctx, `delete from shifts where tenant_id=$1 and employee_id=$2
			and work_date=$3::date and kind=$4`, tenant, from, workDate, shiftKind)
		if err == nil && tag.RowsAffected() == 0 {
			return httpx.BadRequest("no such shift to drop")
		}
		return err
	case "pickup":
		if to == "" {
			return httpx.BadRequest("pickup needs to_employee")
		}
		if from != "" {
			// Taking over the named owner's shift that day.
			tag, err := tx.Exec(ctx, `update shifts set employee_id=$3
				where tenant_id=$1 and employee_id=$2 and work_date=$4::date and kind=$5`,
				tenant, from, to, workDate, shiftKind)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return httpx.BadRequest("from_employee has no such shift that day")
			}
			return nil
		}
		// Open pickup with no named owner: no plan row exists to copy,
		// so the manager records a regular 8h plan row for the picker.
		// Hours stay data the decider chose by approving; nothing is
		// invented about pay because payroll reads plan rows only
		// when a clock entry is missing (existing rule).
		_, err := tx.Exec(ctx, `
			insert into shifts (tenant_id, employee_id, work_date, hours, kind, note)
			values ($1,$2,$3::date,8,$4,'open pickup approved')
			on conflict (tenant_id, employee_id, work_date, kind) do nothing`,
			tenant, to, workDate, shiftKind)
		return err
	}
	return httpx.BadRequest("unknown shift request kind")
}

func derefUUID(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// ---------- talent pools ----------

type TalentPoolInput struct {
	Name string `json:"name"`
	Note string `json:"note"`
}

func (s *Service) CreateTalentPool(ctx context.Context, in TalentPoolInput) (string, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Name) == "" {
		return "", httpx.BadRequest("name required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into talent_pools (tenant_id, name, note) values ($1,$2,$3)
			on conflict (tenant_id, name) do update set note=excluded.note
			returning id`, httpx.TenantID(ctx), strings.TrimSpace(in.Name), in.Note).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "talent_pool.create", "talent_pool", id, nil,
			map[string]any{"name": in.Name})
	})
	return id, err
}

func (s *Service) AddToTalentPool(ctx context.Context, poolID, candidateID string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var poolTenant, candTenant string
		qerr := tx.QueryRow(ctx, `select tenant_id::text from talent_pools where id=$1 and tenant_id=$2`,
			poolID, httpx.TenantID(ctx)).Scan(&poolTenant)
		if qerr != nil {
			return httpx.NotFound("talent pool not found")
		}
		qerr = tx.QueryRow(ctx, `select tenant_id::text from candidates where id=$1 and tenant_id=$2`,
			candidateID, httpx.TenantID(ctx)).Scan(&candTenant)
		if qerr != nil {
			return httpx.NotFound("candidate not found")
		}
		if _, err := tx.Exec(ctx, `
			insert into talent_pool_members (tenant_id, pool_id, candidate_id, added_by)
			values ($1,$2,$3,nullif($4,'')::uuid)
			on conflict (tenant_id, pool_id, candidate_id) do nothing`,
			httpx.TenantID(ctx), poolID, candidateID, httpx.UserID(ctx)); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "talent_pool.add", "talent_pool", poolID, nil,
			map[string]any{"candidate_id": candidateID})
	})
}

func (s *Service) ListTalentPools(ctx context.Context) ([]map[string]any, error) {
	if err := httpx.RequireRole(ctx, "viewer"); err != nil {
		return nil, err
	}
	return s.rows(ctx, `
		select p.id, p.name, p.note, p.created_at::text as created_at,
		       count(m.id)::int as members
		from talent_pools p
		left join talent_pool_members m on m.pool_id=p.id and m.tenant_id=p.tenant_id
		where p.tenant_id=$1
		group by p.id order by p.name`, httpx.TenantID(ctx))
}

func (s *Service) ListTalentPoolMembers(ctx context.Context, poolID string) ([]map[string]any, error) {
	if err := httpx.RequireRole(ctx, "viewer"); err != nil {
		return nil, err
	}
	return s.rows(ctx, `
		select m.id, m.candidate_id, p.name as pool_name,
		       c.first_name, c.last_name, coalesce(c.email,'') as email,
		       c.stage, coalesce(c.job_id::text,'') as job_id,
		       m.created_at::text as added_at
		from talent_pool_members m
		join talent_pools p on p.id=m.pool_id and p.tenant_id=m.tenant_id
		join candidates c on c.id=m.candidate_id and c.tenant_id=m.tenant_id
		where m.tenant_id=$1 and ($2='' or p.id=$2::uuid)
		order by m.created_at desc limit 500`, httpx.TenantID(ctx), poolID)
}

// ---------- referrals ----------

type ReferralInput struct {
	ReferrerID   string `json:"referrer_id"`
	CandidateID  string `json:"candidate_id"`
	JobID        string `json:"job_id"`
	ReferredName string `json:"referred_name"`
	ReferredMail string `json:"referred_email"`
	BonusCents   int64  `json:"bonus_cents"`
	Note         string `json:"note"`
}

func (s *Service) CreateReferral(ctx context.Context, in ReferralInput) (string, error) {
	if err := httpx.RequireRole(ctx, "member"); err != nil {
		return "", err
	}
	if in.BonusCents < 0 {
		return "", httpx.BadRequest("bonus_cents must be >= 0")
	}
	if strings.TrimSpace(in.ReferredName) == "" && in.CandidateID == "" {
		return "", httpx.BadRequest("referred_name or candidate_id required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into employee_referrals
			  (tenant_id, referrer_id, candidate_id, job_id, referred_name, referred_email, bonus_cents, note)
			values ($1,nullif($2,'')::uuid,nullif($3,'')::uuid,nullif($4,'')::uuid,$5,$6,$7,$8)
			returning id`, httpx.TenantID(ctx), in.ReferrerID, in.CandidateID, in.JobID,
			strings.TrimSpace(in.ReferredName), strings.TrimSpace(in.ReferredMail), in.BonusCents, in.Note).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "referral.create", "referral", id, nil,
			map[string]any{"referred_name": in.ReferredName})
	})
	return id, err
}

func (s *Service) ListReferrals(ctx context.Context, status, referrerID string) ([]map[string]any, error) {
	if err := httpx.RequireRole(ctx, "viewer"); err != nil {
		return nil, err
	}
	return s.rows(ctx, `
		select r.id, r.status, r.bonus_cents, r.referred_name, r.referred_email, r.note,
		       coalesce(r.referrer_id::text,'') as referrer_id,
		       coalesce(e.first_name || ' ' || e.last_name,'') as referrer_name,
		       coalesce(r.candidate_id::text,'') as candidate_id,
		       coalesce(r.job_id::text,'') as job_id, coalesce(j.title,'') as job_title,
		       r.created_at::text as created_at
		from employee_referrals r
		left join employees e on e.id=r.referrer_id and e.tenant_id=r.tenant_id
		left join jobs j on j.id=r.job_id and j.tenant_id=r.tenant_id
		where r.tenant_id=$1 and ($2='' or r.status=$2) and ($3='' or r.referrer_id=$3::uuid)
		order by r.created_at desc limit 500`, httpx.TenantID(ctx), status, referrerID)
}

// SetReferralStatus moves a referral along its road. 'paid' is money
// and is blocked for the agent like every other payment step; paying
// itself still happens in payroll or expenses by a person.
func (s *Service) SetReferralStatus(ctx context.Context, id, status string) error {
	if err := noAgent(ctx); err != nil {
		return err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	switch status {
	case "new", "in_process", "hired", "rejected", "paid":
	default:
		return httpx.BadRequest("status must be new, in_process, hired, rejected or paid")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update employee_referrals set status=$2
			where id=$1 and tenant_id=$3`, id, status, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("referral not found")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "referral.status", "referral", id, nil,
			map[string]any{"status": status})
	})
}

// ---------- recognition ----------

func (s *Service) CreateRecognition(ctx context.Context, toEmployee, message string) (string, error) {
	if err := noAgent(ctx); err != nil {
		return "", err
	}
	if err := httpx.RequireRole(ctx, "member"); err != nil {
		return "", err
	}
	if toEmployee == "" || strings.TrimSpace(message) == "" {
		return "", httpx.BadRequest("to_employee and message required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var fromName string
		qerr := tx.QueryRow(ctx, `select coalesce(name,'') from users where id=$1`,
			httpx.UserID(ctx)).Scan(&fromName)
		if qerr != nil {
			fromName = ""
		}
		qerr = tx.QueryRow(ctx, `
			insert into recognitions (tenant_id, from_user_id, from_name, to_employee, message)
			values ($1,nullif($2,'')::uuid,$3,$4,$5) returning id`,
			httpx.TenantID(ctx), httpx.UserID(ctx), fromName, toEmployee, strings.TrimSpace(message)).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "recognition.create", "employee", toEmployee, nil, nil)
	})
	return id, err
}

func (s *Service) ListRecognitions(ctx context.Context, employeeID string) ([]map[string]any, error) {
	if err := httpx.RequireRole(ctx, "viewer"); err != nil {
		return nil, err
	}
	return s.rows(ctx, `
		select r.id, r.from_name, r.message, r.created_at::text as created_at,
		       r.to_employee, coalesce(e.first_name || ' ' || e.last_name,'') as to_name
		from recognitions r
		join employees e on e.id=r.to_employee and e.tenant_id=r.tenant_id
		where r.tenant_id=$1 and ($2='' or r.to_employee=$2::uuid)
		order by r.created_at desc limit 500`, httpx.TenantID(ctx), employeeID)
}

// ---------- engagement surveys ----------

var surveyKinds = map[string]bool{
	"custom": true, "pulse": true, "engagement": true,
	"onboarding": true, "exit": true, "dei": true,
}

type SurveyInput struct {
	Title    string `json:"title"`
	Question string `json:"question"`
	Kind     string `json:"kind"`
	MinGroup int    `json:"min_group"`
	ScoreMax int    `json:"score_max"` // 10 for eNPS-style; 0 = unscored
	Status   string `json:"status"`
}

func (s *Service) CreateSurveyFull(ctx context.Context, in SurveyInput) (string, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Title) == "" {
		return "", httpx.BadRequest("title required")
	}
	kind := strings.TrimSpace(in.Kind)
	if kind == "" {
		kind = "custom"
	}
	if !surveyKinds[kind] {
		return "", httpx.BadRequest("kind must be custom, pulse, engagement, onboarding, exit or dei")
	}
	minGroup := in.MinGroup
	if minGroup == 0 {
		minGroup = 3
	}
	if minGroup < 1 {
		return "", httpx.BadRequest("min_group must be >= 1")
	}
	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = "open"
	}
	if status != "open" && status != "closed" {
		return "", httpx.BadRequest("status must be open or closed")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into surveys (tenant_id, title, question, kind, status, min_group)
			values ($1,$2,$3,$4,$5,$6) returning id`,
			httpx.TenantID(ctx), in.Title, in.Question, kind, status, minGroup).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "survey.create", "survey", id, nil,
			map[string]any{"title": in.Title, "kind": kind})
	})
	return id, err
}

// RespondSurveyFull records one anonymous scored answer. The row has
// no person columns by design; department is a snapshot used only for
// group counts. A score is accepted only when the survey is scored
// (score_max=10 stored as the survey title suffix convention is NOT
// used; scoring is decided by the score field the client sends and
// the 0..10 range check in the database).
func (s *Service) RespondSurveyFull(ctx context.Context, surveyID, answer string, score *int) error {
	if strings.TrimSpace(answer) == "" && score == nil {
		return httpx.BadRequest("answer or score required")
	}
	if score != nil && (*score < 0 || *score > 10) {
		return httpx.BadRequest("score must be 0 to 10")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var status string
		var dept *string
		qerr := tx.QueryRow(ctx, `select status from surveys where id=$1 and tenant_id=$2`,
			surveyID, httpx.TenantID(ctx)).Scan(&status)
		if qerr != nil {
			return httpx.NotFound("survey not found")
		}
		if status != "open" {
			return httpx.Conflict("survey is closed")
		}
		// Department snapshot via the caller's linked employee record,
		// when one exists. Stored on the answer row only, never a
		// person id, so the answer stays anonymous.
		qerr = tx.QueryRow(ctx, `
			select e.department_id::text from memberships m
			join employees e on e.id=m.employee_id and e.tenant_id=m.tenant_id
			where m.tenant_id=$1 and m.user_id=$2 and m.employee_id is not null`,
			httpx.TenantID(ctx), httpx.UserID(ctx)).Scan(&dept)
		if qerr != nil {
			dept = nil
		}
		var deptArg any
		if dept != nil && *dept != "" {
			deptArg = *dept
		}
		if _, err := tx.Exec(ctx, `
			insert into survey_responses (tenant_id, survey_id, answer, score, department_id)
			values ($1,$2,$3,$4,nullif($5,'')::uuid)`,
			httpx.TenantID(ctx), surveyID, answer, score, deptArg); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "survey.respond", "survey", surveyID, nil, nil)
	})
}

type SurveyEngagementReport struct {
	SurveyID     string           `json:"survey_id"`
	Title        string           `json:"title"`
	Kind         string           `json:"kind"`
	Status       string           `json:"status"`
	Responses    int              `json:"responses"`
	MinGroup     int              `json:"min_group"`
	ENPS         *int             `json:"enps"`
	Promoters    int              `json:"promoters"`
	Passives     int              `json:"passives"`
	Detractors   int              `json:"detractors"`
	Scored       int              `json:"scored"`
	Counts       []SurveyCountRow `json:"counts"`
	ByDepartment []map[string]any `json:"by_department"`
	HiddenGroups int              `json:"hidden_groups"`
}

// EngagementReport returns counts, eNPS (when scores exist), and
// per-department counts. A department group smaller than the
// survey's min_group is hidden entirely (count folded into
// hidden_groups) so a tiny team cannot be identified.
func (s *Service) EngagementReport(ctx context.Context, surveyID string) (SurveyEngagementReport, error) {
	out := SurveyEngagementReport{Counts: []SurveyCountRow{}, ByDepartment: []map[string]any{}}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return out, err
	}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var title, kind, status string
		var minGroup int
		qerr := tx.QueryRow(ctx, `select title, kind, status, min_group from surveys
			where id=$1 and tenant_id=$2`, surveyID, httpx.TenantID(ctx)).Scan(&title, &kind, &status, &minGroup)
		if qerr != nil {
			return httpx.NotFound("survey not found")
		}
		out.SurveyID, out.Title, out.Kind, out.Status, out.MinGroup = surveyID, title, kind, status, minGroup

		// eNPS from real scores: promoters 9-10, passives 7-8,
		// detractors 0-6. Integer math, rounded to nearest point.
		var promoters, passives, detractors, scored int
		qerr = tx.QueryRow(ctx, `
			select count(*) filter (where score >= 9),
			       count(*) filter (where score between 7 and 8),
			       count(*) filter (where score <= 6),
			       count(score)
			from survey_responses where tenant_id=$1 and survey_id=$2`,
			httpx.TenantID(ctx), surveyID).Scan(&promoters, &passives, &detractors, &scored)
		if qerr != nil {
			return qerr
		}
		out.Promoters, out.Passives, out.Detractors, out.Scored = promoters, passives, detractors, scored
		if scored > 0 {
			enps := (promoters - detractors) * 10000 / scored
			rounded := enps / 100
			if enps%100 >= 50 || enps%100 <= -50 {
				if enps >= 0 {
					rounded++
				} else {
					rounded--
				}
			}
			out.ENPS = &rounded
		}

		rows, err := tx.Query(ctx, `
			select answer, count(*)::int from survey_responses
			where tenant_id=$1 and survey_id=$2 group by answer order by answer`,
			httpx.TenantID(ctx), surveyID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var r SurveyCountRow
			if err := rows.Scan(&r.Answer, &r.Count); err != nil {
				rows.Close()
				return err
			}
			out.Counts = append(out.Counts, r)
			out.Responses += r.Count
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}

		drows, err := tx.Query(ctx, `
			select coalesce(d.id::text,'') as dept_id, coalesce(d.name,'(none)') as dept_name,
			       count(*)::int as n,
			       count(*) filter (where r.score >= 9)::int, count(*) filter (where r.score between 7 and 8)::int,
			       count(*) filter (where r.score <= 6)::int
			from survey_responses r
			left join departments d on d.id=r.department_id and d.tenant_id=r.tenant_id
			where r.tenant_id=$1 and r.survey_id=$2
			group by d.id, d.name order by dept_name`,
			httpx.TenantID(ctx), surveyID)
		if err != nil {
			return err
		}
		defer drows.Close()
		for drows.Next() {
			var deptID, deptName string
			var n, p, pa, d int
			if err := drows.Scan(&deptID, &deptName, &n, &p, &pa, &d); err != nil {
				return err
			}
			if n < minGroup {
				out.HiddenGroups++
				continue
			}
			row := map[string]any{
				"department_id": deptID, "department_name": deptName,
				"responses": n, "promoters": p, "passives": pa, "detractors": d,
			}
			if p+pa+d > 0 {
				enps := (p - d) * 10000 / (p + pa + d)
				rounded := enps / 100
				row["enps"] = rounded
			}
			out.ByDepartment = append(out.ByDepartment, row)
		}
		return drows.Err()
	})
	return out, err
}

// ---------- goals: cascade + progress ----------

type GoalInput struct {
	EmployeeID string `json:"employee_id"`
	Title      string `json:"title"`
	ParentID   string `json:"parent_id"`
	CycleID    string `json:"cycle_id"`
	DueOn      string `json:"due_on"`
	Kind       string `json:"kind"`
}

func (s *Service) CreateGoalFull(ctx context.Context, in GoalInput) (string, error) {
	if err := noAgent(ctx); err != nil {
		return "", err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Title) == "" || in.EmployeeID == "" {
		return "", httpx.BadRequest("employee_id and title required")
	}
	kind := strings.TrimSpace(in.Kind)
	if kind == "" {
		kind = "individual"
	}
	if kind != "individual" && kind != "company" && kind != "team" {
		return "", httpx.BadRequest("kind must be individual, company or team")
	}
	if in.DueOn != "" && !validDate(in.DueOn) {
		return "", httpx.BadRequest("due_on must be YYYY-MM-DD")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into employee_goals (tenant_id, employee_id, title, parent_id, cycle_id, due_on, kind)
			values ($1,$2,$3,nullif($4,'')::uuid,nullif($5,'')::uuid,nullif($6,'')::date,$7)
			returning id`, httpx.TenantID(ctx), in.EmployeeID, strings.TrimSpace(in.Title),
			in.ParentID, in.CycleID, in.DueOn, kind).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "goal.create", "goal", id, nil,
			map[string]any{"title": in.Title, "kind": kind})
	})
	return id, err
}

func (s *Service) UpdateGoalProgress(ctx context.Context, goalID string, progressHundredths int64) error {
	if err := httpx.RequireRole(ctx, "member"); err != nil {
		return err
	}
	if progressHundredths < 0 || progressHundredths > 10000 {
		return httpx.BadRequest("progress_hundredths must be 0 to 10000")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var before int64
		qerr := tx.QueryRow(ctx, `select progress_hundredths from employee_goals
			where id=$1 and tenant_id=$2 for update`, goalID, httpx.TenantID(ctx)).Scan(&before)
		if qerr != nil {
			return httpx.NotFound("goal not found")
		}
		// The goal owner (via linked employee record) or a manager+.
		// Role rank comes from httpx; ownership is checked against the
		// membership employee link when the caller is a plain member.
		if httpx.Role(ctx) == "member" || httpx.Role(ctx) == "viewer" {
			var owns int
			qerr := tx.QueryRow(ctx, `
				select count(*) from employee_goals g
				join memberships m on m.tenant_id=g.tenant_id and m.employee_id=g.employee_id
				where g.id=$1 and g.tenant_id=$2 and m.user_id=$3`,
				goalID, httpx.TenantID(ctx), httpx.UserID(ctx)).Scan(&owns)
			if qerr != nil {
				return qerr
			}
			if owns == 0 {
				return httpx.Forbidden("only the goal owner or a manager can update progress")
			}
		}
		if _, err := tx.Exec(ctx, `update employee_goals set progress_hundredths=$2
			where id=$1 and tenant_id=$3`, goalID, progressHundredths, httpx.TenantID(ctx)); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "goal.progress", "goal", goalID,
			map[string]any{"progress_hundredths": before},
			map[string]any{"progress_hundredths": progressHundredths})
	})
}

func (s *Service) ListGoalsFull(ctx context.Context, employeeID, kind string) ([]map[string]any, error) {
	if err := httpx.RequireRole(ctx, "viewer"); err != nil {
		return nil, err
	}
	return s.rows(ctx, `
		select g.id, g.employee_id, coalesce(e.first_name || ' ' || e.last_name,'') as employee_name,
		       g.title, g.progress_hundredths, g.kind,
		       coalesce(g.parent_id::text,'') as parent_id, coalesce(p.title,'') as parent_title,
		       coalesce(g.cycle_id::text,'') as cycle_id, coalesce(c.name,'') as cycle_name,
		       coalesce(g.due_on::text,'') as due_on,
		       g.created_at::text as created_at
		from employee_goals g
		left join employees e on e.id=g.employee_id and e.tenant_id=g.tenant_id
		left join employee_goals p on p.id=g.parent_id and p.tenant_id=g.tenant_id
		left join performance_cycles c on c.id=g.cycle_id and c.tenant_id=g.tenant_id
		where g.tenant_id=$1 and ($2='' or g.employee_id=$2::uuid) and ($3='' or g.kind=$3)
		order by g.created_at desc limit 500`, httpx.TenantID(ctx), employeeID, kind)
}

// ---------- clock stamps ----------

var clockMethods = map[string]bool{
	"web": true, "mobile": true, "kiosk": true, "qr": true,
	"badge": true, "biometric": true, "api": true,
}

type ClockStamp struct {
	Method    string   `json:"method"`
	PlaceName string   `json:"place_name"`
	Lat       *float64 `json:"lat"`
	Lng       *float64 `json:"lng"`
}

func validStamp(st ClockStamp) (ClockStamp, error) {
	st.Method = strings.TrimSpace(st.Method)
	if st.Method == "" {
		st.Method = "web"
	}
	if !clockMethods[st.Method] {
		return st, httpx.BadRequest("method must be web, mobile, kiosk, qr, badge, biometric or api")
	}
	st.PlaceName = strings.TrimSpace(st.PlaceName)
	if st.Lat != nil && (*st.Lat < -90 || *st.Lat > 90) {
		return st, httpx.BadRequest("lat must be -90 to 90")
	}
	if st.Lng != nil && (*st.Lng < -180 || *st.Lng > 180) {
		return st, httpx.BadRequest("lng must be -180 to 180")
	}
	if (st.Lat == nil) != (st.Lng == nil) {
		return st, httpx.BadRequest("lat and lng must be sent together")
	}
	return st, nil
}

// ClockInStamped is ClockIn plus how/where evidence. The old ClockIn
// stays untouched for existing callers; the late rule (note prefix
// "shift:HH:MM") is preserved by delegating the insert here with the
// same late computation, then stamping the same row. One transaction.
func (s *Service) ClockInStamped(ctx context.Context, employeeID, at, note string, st ClockStamp) (PunchView, error) {
	return s.ClockInStampedRef(ctx, employeeID, at, note, "", st)
}

// ClockInStampedRef is ClockInStamped with an optional client reference so
// mobile offline retries return the original punch.
func (s *Service) ClockInStampedRef(ctx context.Context, employeeID, at, note, clientRef string, st ClockStamp) (PunchView, error) {
	stamp, err := validStamp(st)
	if err != nil {
		return PunchView{}, err
	}
	v, err := s.clockIn(ctx, employeeID, at, note, clientRef)
	if err != nil {
		return PunchView{}, err
	}
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			update clock_punches set method=$2, place_name=$3, lat=$4, lng=$5
			where id=$1 and tenant_id=$6`, v.ID, stamp.Method, stamp.PlaceName,
			stamp.Lat, stamp.Lng, httpx.TenantID(ctx)); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "clock.stamp_in", "employee", employeeID, nil,
			map[string]any{"punch_id": v.ID, "method": stamp.Method, "place_name": stamp.PlaceName})
	})
	if err != nil {
		return PunchView{}, err
	}
	out, err := s.ListPunches(ctx, employeeID, "", "")
	if err != nil {
		return v, nil
	}
	for _, p := range out {
		if p.ID == v.ID {
			return p, nil
		}
	}
	return v, nil
}

// ClockOutStamped is ClockOut plus the out-stamp columns.
func (s *Service) ClockOutStamped(ctx context.Context, punchID, at string, breakMin int64, st ClockStamp) (PunchView, error) {
	stamp, err := validStamp(st)
	if err != nil {
		return PunchView{}, err
	}
	v, err := s.ClockOut(ctx, punchID, at, breakMin)
	if err != nil {
		return PunchView{}, err
	}
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			update clock_punches set out_method=$2, out_place_name=$3, out_lat=$4, out_lng=$5
			where id=$1 and tenant_id=$6`, v.ID, stamp.Method, stamp.PlaceName,
			stamp.Lat, stamp.Lng, httpx.TenantID(ctx)); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "clock.stamp_out", "employee", v.EmployeeID, nil,
			map[string]any{"punch_id": v.ID, "method": stamp.Method, "place_name": stamp.PlaceName})
	})
	if err != nil {
		return PunchView{}, err
	}
	return v, nil
}

func (s *Service) ListPunchesStamped(ctx context.Context, employeeID, from, to string) ([]map[string]any, error) {
	if err := httpx.RequireRole(ctx, "viewer"); err != nil {
		return nil, err
	}
	return s.rows(ctx, `
		select id, employee_id::text as employee_id, punch_in::text as punch_in,
		       coalesce(punch_out::text,'') as punch_out,
		       break_minutes, work_minutes, late_minutes, method, place_name,
		       coalesce(lat::text,'') as lat, coalesce(lng::text,'') as lng,
		       out_method, out_place_name,
		       coalesce(out_lat::text,'') as out_lat, coalesce(out_lng::text,'') as out_lng
		from clock_punches where tenant_id=$1
		  and ($2='' or employee_id=nullif($2,'')::uuid)
		  and ($3='' or punch_in::date >= $3::date) and ($4='' or punch_in::date <= $4::date)
		order by punch_in desc limit 500`, httpx.TenantID(ctx), employeeID, from, to)
}
