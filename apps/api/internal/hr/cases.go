package hr

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// Phase 5: sensitive HR cases.
//
// Rules kept here:
//   - A case needs the hr_case module permission. No row means only
//     owner and admin may use cases. An explicit row wins.
//   - The agent never reads, lists or writes case data.
//   - Every list, read, create, event and close writes one row to
//     hr_case_access_log, in the same transaction.
//   - Case data never appears in Profile or normal HR reads.
//   - A closed case never changes. Closing needs a manager+ person
//     with the permission, never the agent.

// requireCaseAccess is the hr_case guard. write=true needs can_write.
func (s *Service) requireCaseAccess(ctx context.Context, write bool) error {
	if err := noAgent(ctx); err != nil {
		return err
	}
	role := httpx.Role(ctx)
	tid := httpx.TenantID(ctx)
	var allowed bool
	var found bool
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var r, w bool
		qerr := tx.QueryRow(ctx, `select can_read, can_write from module_permissions where tenant_id=$1 and role=$2 and module='hr_case'`, tid, role).Scan(&r, &w)
		if qerr != nil {
			found = false
			return nil
		}
		found = true
		if write {
			allowed = w
		} else {
			allowed = r
		}
		return nil
	})
	if err != nil {
		return err
	}
	logDenied := func() {
		_ = s.tenant(ctx, func(tx pgx.Tx) error { return s.logCaseAccess(ctx, tx, "", "denied") })
	}
	if found {
		if !allowed {
			logDenied()
			return httpx.Forbidden("you do not have access to HR cases")
		}
		return nil
	}
	// No row: owner and admin only. Everyone else gets nothing.
	if role == "owner" || role == "admin" {
		return nil
	}
	logDenied()
	return httpx.Forbidden("you do not have access to HR cases")
}

func (s *Service) logCaseAccess(ctx context.Context, tx pgx.Tx, caseID, action string) error {
	var cid any
	if caseID != "" {
		cid = caseID
	}
	uid := httpx.UserID(ctx)
	_, err := tx.Exec(ctx, `insert into hr_case_access_log (tenant_id, case_id, user_id, action, role)
		values ($1,$2,case when $2::uuid is not null and exists(select 1 from hr_cases where id=$2 and (anonymous or withheld_identity)) then null else nullif($3,'')::uuid end,$4,$5)`,
		httpx.TenantID(ctx), cid, uid, action, httpx.Role(ctx))
	return err
}

type CaseInput struct {
	Kind       string `json:"kind"`
	Title      string `json:"title"`
	Detail           string `json:"detail"`
	EmployeeID       string `json:"employee_id"`
	DueOn            string `json:"due_on"`
	Anonymous        bool   `json:"anonymous"`
	WithheldIdentity bool   `json:"withheld_identity"`
	ReporterID       string `json:"reporter_id"`
	SubmissionKey    string `json:"submission_key"`
	Priority         string `json:"priority"`
}

type CaseEventInput struct {
	Kind string `json:"kind"`
	Body string `json:"body"`
}

// CreateCase opens a case. The opener needs write access.
func (s *Service) CreateCase(ctx context.Context, in CaseInput) (string, error) {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return "", err
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return "", httpx.BadRequest("title required")
	}
	kind := in.Kind
	if kind == "" {
		kind = "grievance"
	}
	switch kind {
	case "grievance", "disciplinary", "investigation", "incident", "appeal", "absence":
	default:
		return "", httpx.BadRequest("kind must be grievance, disciplinary, investigation, incident, appeal or absence")
	}
	if !validDate(in.DueOn) {
		return "", httpx.BadRequest("due_on must be YYYY-MM-DD")
	}
	priority := strings.TrimSpace(in.Priority)
	if priority == "" {
		priority = "normal"
	}
	switch priority {
	case "low", "normal", "high", "urgent":
	default:
		return "", httpx.BadRequest("priority must be low, normal, high or urgent")
	}
	fp := caseFingerprint(kind, in.Title, in.Detail, in.EmployeeID)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		// Duplicate protection: a repeated submission key or an identical
		// open submission returns the existing case instead of a second row.
		if in.SubmissionKey != "" {
			if err := tx.QueryRow(ctx, `select id::text from hr_cases where tenant_id=$1 and submission_key=$2`, tid, in.SubmissionKey).Scan(&id); err == nil && id != "" {
				return nil
			}
		}
		if in.Detail != "" {
			if err := tx.QueryRow(ctx, `select id::text from hr_cases where tenant_id=$1 and fingerprint=$2 and status <> 'closed' and merged_into is null order by opened_at limit 1`, tid, fp).Scan(&id); err == nil && id != "" {
				return nil
			}
		}
		anon := in.Anonymous || in.WithheldIdentity
		var openedBy, reporter any
		if !anon {
			if httpx.UserID(ctx) != "" {
				openedBy = httpx.UserID(ctx)
			}
			if in.ReporterID != "" {
				reporter = in.ReporterID
			}
		}
		if err := tx.QueryRow(ctx, `insert into hr_cases (tenant_id, kind, title, detail, employee_id, due_on, opened_by, anonymous, withheld_identity, reporter_id, submission_key, fingerprint, priority)
			values ($1,$2,$3,$4,nullif($5,'')::uuid,nullif($6,'')::date,$7,$8,$9,$10,$11,$12,$13) returning id::text`,
			tid, kind, in.Title, in.Detail, in.EmployeeID, in.DueOn, openedBy, in.Anonymous, in.WithheldIdentity, reporter, in.SubmissionKey, fp, priority).Scan(&id); err != nil {
			if strings.Contains(err.Error(), "duplicate key") && in.SubmissionKey != "" {
				return tx.QueryRow(ctx, `select id::text from hr_cases where tenant_id=$1 and submission_key=$2`, tid, in.SubmissionKey).Scan(&id)
			}
			return err
		}
		if err := s.logCaseAccess(ctx, tx, id, "create"); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.case.create", "hr_case", id, nil,
			map[string]any{"kind": kind, "title": in.Title})
	})
	return id, err
}

// ListCases lists cases. The list itself is logged.
func (s *Service) ListCases(ctx context.Context, employeeID, status string) ([]map[string]any, error) {
	if err := s.requireCaseAccess(ctx, false); err != nil {
		return nil, err
	}
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if err := s.logCaseAccess(ctx, tx, "", "list"); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			select c.id::text, c.kind, c.title, c.status, coalesce(c.employee_id::text,'') as employee_id,
			       coalesce(e.first_name || ' ' || e.last_name,'') as employee_name,
			       coalesce(c.due_on::text,'') as due_on, c.opened_at::text,
			       coalesce(c.outcome,'') as outcome
			from hr_cases c
			left join employees e on e.id=c.employee_id and e.tenant_id=c.tenant_id
			where c.tenant_id=$1 and ($2='' or c.employee_id=$2::uuid) and ($3='' or c.status=$3)
			order by c.opened_at desc limit 500`, httpx.TenantID(ctx), employeeID, status)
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
				m[string(fd.Name)] = vals[i]
			}
			out = append(out, m)
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}

// GetCase reads one case with its events. The read is logged.
func (s *Service) caseManagerConflict(ctx context.Context, id string) bool {
	if httpx.Role(ctx) != "manager" {
		return false
	}
	conflict := false
	_ = s.tenant(ctx, func(tx pgx.Tx) error {
		var kind string
		if err := tx.QueryRow(ctx, `select kind from hr_cases where tenant_id=$1 and id=$2::uuid`, httpx.TenantID(ctx), id).Scan(&kind); err == nil && kind == "grievance" {
			conflict = true
		}
		return nil
	})
	return conflict
}

func (s *Service) GetCase(ctx context.Context, id string) (map[string]any, error) {
	if err := s.requireCaseAccess(ctx, false); err != nil {
		_ = s.tenant(ctx, func(tx pgx.Tx) error { return s.logCaseAccess(ctx, tx, id, "denied") })
		return nil, err
	}
	if s.caseManagerConflict(ctx, id) {
		_ = s.tenant(ctx, func(tx pgx.Tx) error { return s.logCaseAccess(ctx, tx, id, "denied") })
		return nil, httpx.Forbidden("manager has a conflict of interest on this grievance")
	}
	var out map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from hr_cases where tenant_id=$1 and id=$2)`,
			httpx.TenantID(ctx), id).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return httpx.NotFound("case not found")
		}
		if err := s.logCaseAccess(ctx, tx, id, "read"); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			select c.id::text, c.kind, c.title, c.detail, c.status, c.outcome, c.outcome_note,
			       coalesce(c.employee_id::text,'') as employee_id,
			       coalesce(e.first_name || ' ' || e.last_name,'') as employee_name,
			       coalesce(c.due_on::text,'') as due_on, c.opened_at::text,
			       coalesce(c.closed_at::text,'') as closed_at,
			       case when c.anonymous or c.withheld_identity then '' else coalesce(c.opened_by::text,'') end as opened_by
			from hr_cases c
			left join employees e on e.id=c.employee_id and e.tenant_id=c.tenant_id
			where c.tenant_id=$1 and c.id=$2`, httpx.TenantID(ctx), id)
		if err != nil {
			return err
		}
		defer rows.Close()
		fds := rows.FieldDescriptions()
		m := make(map[string]any, len(fds))
		if rows.Next() {
			vals, err := rows.Values()
			if err != nil {
				return err
			}
			for i, fd := range fds {
				m[string(fd.Name)] = vals[i]
			}
		}
		rows.Close()
		evs, err := tx.Query(ctx, `select id::text, kind, body, coalesce(actor_id::text,'') as actor_id, created_at::text
			from hr_case_events where tenant_id=$1 and case_id=$2 order by created_at`, httpx.TenantID(ctx), id)
		if err != nil {
			return err
		}
		defer evs.Close()
		efds := evs.FieldDescriptions()
		events := []map[string]any{}
		for evs.Next() {
			vals, err := evs.Values()
			if err != nil {
				return err
			}
			em := make(map[string]any, len(efds))
			for i, fd := range efds {
				em[string(fd.Name)] = vals[i]
			}
			events = append(events, em)
		}
		if err := evs.Err(); err != nil {
			return err
		}
		m["events"] = events
		out = m
		return nil
	})
	return out, err
}

// AddCaseEvent adds a note, meeting, evidence, decision, appeal or
// letter. A closed case takes no events.
func (s *Service) AddCaseEvent(ctx context.Context, caseID string, in CaseEventInput) error {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return err
	}
	kind := in.Kind
	if kind == "" {
		kind = "note"
	}
	switch kind {
	case "note", "meeting", "evidence", "decision", "appeal", "letter":
	default:
		return httpx.BadRequest("kind must be note, meeting, evidence, decision, appeal or letter")
	}
	if in.Body == "" {
		return httpx.BadRequest("body required")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var status string
		err := tx.QueryRow(ctx, `select status from hr_cases where tenant_id=$1 and id=$2 for update`,
			httpx.TenantID(ctx), caseID).Scan(&status)
		if err != nil {
			return httpx.NotFound("case not found")
		}
		if status == "closed" {
			return httpx.Conflict("case is closed and cannot change")
		}
		uid := httpx.UserID(ctx)
		if _, err := tx.Exec(ctx, `insert into hr_case_events (tenant_id, case_id, kind, body, actor_id)
			values ($1,$2,$3,$4,nullif($5,'')::uuid)`, httpx.TenantID(ctx), caseID, kind, in.Body, uid); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update hr_cases set status='in_progress' where tenant_id=$1 and id=$2 and status='open'`,
			httpx.TenantID(ctx), caseID); err != nil {
			return err
		}
		if err := s.logCaseAccess(ctx, tx, caseID, "event"); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.case.event", "hr_case", caseID, nil,
			map[string]any{"kind": kind})
	})
}

// CloseCase closes a case with an outcome. A closed case is final.
func (s *Service) CloseCase(ctx context.Context, caseID, outcome, note string) error {
	if err := s.requireCaseAccess(ctx, true); err != nil {
		return err
	}
	if s.caseManagerConflict(ctx, caseID) {
		_ = s.tenant(ctx, func(tx pgx.Tx) error { return s.logCaseAccess(ctx, tx, caseID, "denied") })
		return httpx.Forbidden("manager has a conflict of interest on this grievance")
	}
	switch outcome {
	case "upheld", "not_upheld", "resolved", "withdrawn":
	default:
		return httpx.BadRequest("outcome must be upheld, not_upheld, resolved or withdrawn")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var status string
		err := tx.QueryRow(ctx, `select status from hr_cases where tenant_id=$1 and id=$2 for update`,
			httpx.TenantID(ctx), caseID).Scan(&status)
		if err != nil {
			return httpx.NotFound("case not found")
		}
		if status == "closed" {
			return httpx.Conflict("case is already closed")
		}
		uid := httpx.UserID(ctx)
		if _, err := tx.Exec(ctx, `update hr_cases set status='closed', outcome=$3, outcome_note=$4,
			closed_by=nullif($5,'')::uuid, closed_at=now()
			where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), caseID, outcome, note, uid); err != nil {
			return err
		}
		if err := s.logCaseAccess(ctx, tx, caseID, "close"); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.case.close", "hr_case", caseID, nil,
			map[string]any{"outcome": outcome})
	})
}

// CaseAccessLog reads who saw cases. Reading the log is logged too.
func (s *Service) CaseAccessLog(ctx context.Context, caseID string) ([]map[string]any, error) {
	if err := s.requireCaseAccess(ctx, false); err != nil {
		return nil, err
	}
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if err := s.logCaseAccess(ctx, tx, caseID, "access_log"); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			select l.id::text, coalesce(l.case_id::text,'') as case_id, coalesce(l.user_id::text,'') as user_id,
			       coalesce(u.name, u.email,'') as user_name, l.action, l.role, l.created_at::text
			from hr_case_access_log l
			left join users u on u.id=l.user_id
			where l.tenant_id=$1 and ($2='' or l.case_id=$2::uuid)
			order by l.created_at desc limit 500`, httpx.TenantID(ctx), caseID)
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
				m[string(fd.Name)] = vals[i]
			}
			out = append(out, m)
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}
