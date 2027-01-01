package hr

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
	"flow/api/internal/refdata"
)

// Phase 2 HR lifecycle. Rules for who may act come from the membership
// employee link and the manager chain, never from client input. All
// workflow, band, policy and course content is tenant data.

// LinkUserEmployee ties a tenant login to one employee row. The user
// must already be a member of the tenant. One login, one employee.
func (s *Service) LinkUserEmployee(ctx context.Context, userID, employeeID string) error {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	if userID == "" || employeeID == "" {
		return httpx.BadRequest("user_id and employee_id required")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var one int
		qerr := tx.QueryRow(ctx, `select count(*) from employees where id=$1 and tenant_id=$2`, employeeID, httpx.TenantID(ctx)).Scan(&one)
		if qerr != nil || one == 0 {
			return httpx.NotFound("employee not found")
		}
		tag, err := tx.Exec(ctx, `update memberships set employee_id=$1 where tenant_id=$2 and user_id=$3`, employeeID, httpx.TenantID(ctx), userID)
		if err != nil {
			// Unique index: this employee is already linked to a login.
			return httpx.Conflict("employee already linked to a login")
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("membership not found")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "employee.link_user", "employee", employeeID, nil,
			map[string]any{"user_id": userID})
	})
}

// MyEmployeeID returns the employee row linked to the caller login.
func (s *Service) MyEmployeeID(ctx context.Context) (string, error) {
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select coalesce(employee_id::text,'') from memberships where tenant_id=$1 and user_id=$2`,
			httpx.TenantID(ctx), httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return httpx.NotFound("no employee linked to this login")
		}
		if id == "" {
			return httpx.NotFound("no employee linked to this login")
		}
		return nil
	})
	return id, err
}

// EnsureEmployeeLink makes sure the signed-in login has a staff (employee)
// record. If the membership already points at one, it returns it. Otherwise
// it links to an existing employee with the same email, or creates a new
// employee record for the user and links it. This keeps self-service tabs
// (Today, Time, Leave, Pay) working for every login, including the company
// owner and newly invited members.
func (s *Service) EnsureEmployeeLink(ctx context.Context) (string, error) {
	tid := httpx.TenantID(ctx)
	uid := httpx.UserID(ctx)
	if tid == "" || uid == "" {
		return "", nil
	}
	var mine string
	err := s.Store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select coalesce(employee_id::text,'') from memberships where tenant_id=$1 and user_id=$2`, tid, uid).Scan(&mine)
		if qerr != nil {
			return qerr
		}
		if mine != "" {
			return nil
		}
		var name, email string
		if err := tx.QueryRow(ctx, `select coalesce(name,''), coalesce(email,'') from users where id=$1`, uid).Scan(&name, &email); err != nil {
			return err
		}
		// Reuse an existing employee with the same email when present.
		if email != "" {
			_ = tx.QueryRow(ctx, `select id::text from employees where tenant_id=$1 and lower(coalesce(email,''))=lower($2) order by created_at asc limit 1`, tid, email).Scan(&mine)
		}
		if mine == "" {
			first, last := splitPersonName(name)
			if first == "" {
				first = "User"
			}
			var leID string
			_ = tx.QueryRow(ctx, `select id::text from legal_entities where tenant_id=$1 and code='MAIN' limit 1`, tid).Scan(&leID)
			var newID string
			qerr := tx.QueryRow(ctx, `
				insert into employees (tenant_id, first_name, last_name, email, status, start_date, legal_entity_id, custom_fields)
				values ($1,$2,$3,nullif($4,''),'active',current_date,nullif($5,'')::uuid,'{}'::jsonb)
				returning id`, tid, first, last, email, leID).Scan(&newID)
			if qerr != nil {
				return qerr
			}
			mine = newID
		}
		if _, err := tx.Exec(ctx, `update memberships set employee_id=$1::uuid where tenant_id=$2 and user_id=$3`, mine, tid, uid); err != nil {
			return err
		}
		return nil
	})
	return mine, err
}

// splitPersonName splits a full name into first and last.
func splitPersonName(full string) (string, string) {
	parts := strings.Fields(strings.TrimSpace(full))
	if len(parts) == 0 {
		return "", ""
	}
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], strings.Join(parts[1:], " ")
}

// Profile fields an employee may edit on themself without approval.
var selfFields = map[string]bool{"phone": true, "emergency_contact": true}

// EmployeeFields are the editable core fields on the employee record.
var employeeFields = map[string]bool{
	"phone": true, "emergency_contact": true, "nationality": true, "second_nationality": true, "location": true,
	"work_permit_ref": true, "work_permit_expiry": true, "date_of_birth": true,
	"first_name": true, "last_name": true,
	"email": true, "job_title": true, "employee_number": true,
}

// UpdateEmployeeRecord sets core fields, with role history and audit.
func (s *Service) UpdateEmployeeRecord(ctx context.Context, employeeID string, fields map[string]any) error {
	if employeeID == "" {
		return httpx.BadRequest("employee_id required")
	}
	keys := make([]string, 0, len(fields))
	for k := range fields {
		if !employeeFields[k] {
			return httpx.BadRequest("field not editable: " + k)
		}
		keys = append(keys, k)
	}
	if len(keys) == 0 {
		return httpx.BadRequest("no fields given")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var rowEntity string
		if qerr := tx.QueryRow(ctx, `select coalesce(legal_entity_id::text,'') from employees where id=$1 and tenant_id=$2`, employeeID, httpx.TenantID(ctx)).Scan(&rowEntity); qerr != nil {
			return httpx.NotFound("employee not found")
		}
		if err := checkEntityScope(ctx, tx, rowEntity); err != nil {
			return err
		}
		for _, k := range keys {
			var oldVal string
			if err := tx.QueryRow(ctx, `select coalesce(`+k+`::text,'') from employees where id=$1 and tenant_id=$2`, employeeID, httpx.TenantID(ctx)).Scan(&oldVal); err != nil {
				return httpx.NotFound("employee not found")
			}
			v, _ := fields[k].(string)
			if (k == "work_permit_expiry" || k == "date_of_birth") && v != "" {
				// Date field: validate, then store as date.
				if _, err := time.Parse("2006-01-02", v); err != nil {
					return httpx.BadRequest(k + " must be YYYY-MM-DD")
				}
				if _, err := tx.Exec(ctx, `update employees set `+k+`=$2::date where id=$1 and tenant_id=$3`, employeeID, v, httpx.TenantID(ctx)); err != nil {
					return err
				}
			} else {
				if _, err := tx.Exec(ctx, `update employees set `+k+`=$2 where id=$1 and tenant_id=$3`, employeeID, v, httpx.TenantID(ctx)); err != nil {
					return err
				}
			}
			_, _ = tx.Exec(ctx, `
				insert into employee_role_history (tenant_id, employee_id, field, old_value, new_value, changed_by)
				values ($1,$2,$3,nullif($4,''),nullif($5,''),nullif($6,'')::uuid)`,
				httpx.TenantID(ctx), employeeID, k, oldVal, v, httpx.UserID(ctx))
		}
		if _, ok := fields["work_permit_ref"]; ok {
			if _, ok2 := fields["work_permit_expiry"]; ok2 {
				var ref, exp string
				_ = tx.QueryRow(ctx, `select coalesce(work_permit_ref,''), coalesce(work_permit_expiry::text,'') from employees where id=$1 and tenant_id=$2`, employeeID, httpx.TenantID(ctx)).Scan(&ref, &exp)
				if ref != "" || exp != "" {
					status := "unknown"
					if exp != "" {
						_ = tx.QueryRow(ctx, `select case when $1::date < current_date then 'expired' when $1::date <= current_date + 30 then 'expiring' else 'valid' end`, exp).Scan(&status)
					}
					_, _ = tx.Exec(ctx, `insert into employee_permit_documents (tenant_id, employee_id, doc_type, doc_number, status, expires_on) values ($1,$2,'work_permit',$3,$4,nullif($5,'')::date) on conflict (tenant_id,employee_id,doc_type,doc_number) do update set status=excluded.status, expires_on=excluded.expires_on`, httpx.TenantID(ctx), employeeID, ref, status, exp)
				}
			}
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "employee.update", "employee", employeeID, nil, map[string]any{"fields": keys})
	})
}

// SelfUpdate lets a linked employee change own phone/emergency contact.
func (s *Service) SelfUpdate(ctx context.Context, fields map[string]any) error {
	mine, err := s.MyEmployeeID(ctx)
	if err != nil {
		return err
	}
	for k := range fields {
		if !selfFields[k] {
			return httpx.BadRequest("field not self-editable: " + k)
		}
	}
	return s.UpdateEmployeeRecord(ctx, mine, fields)
}

// Legal status moves. exited is an employee action (resignation etc.);
// terminated is set only by TerminateEmployee with an end date.
var statusMoves = map[string][]string{
	"probation":  {"active", "exited", "terminated"},
	"active":     {"on_leave", "suspended", "exited", "terminated"},
	"on_leave":   {"active", "suspended", "exited", "terminated"},
	"suspended":  {"active", "exited", "terminated"},
	"exited":     {},
	"terminated": {"active"},
}

// TransitionStatus moves an employee along the lifecycle with history.
func (s *Service) TransitionStatus(ctx context.Context, employeeID, to string, reason string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if employeeID == "" || to == "" {
		return httpx.BadRequest("employee_id and status required")
	}
	if to == "terminated" {
		return httpx.BadRequest("use terminate endpoint for terminated status")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var cur string
		if err := tx.QueryRow(ctx, `select status from employees where id=$1 and tenant_id=$2`, employeeID, httpx.TenantID(ctx)).Scan(&cur); err != nil {
			return httpx.NotFound("employee not found")
		}
		if !canMove(cur, to) {
			return httpx.BadRequest(fmt.Sprintf("status move %s to %s not allowed", cur, to))
		}
		if to == "active" {
			var pending int
			if err := tx.QueryRow(ctx, `select count(*) from onboarding_steps where tenant_id=$1 and employee_id=$2 and status='pending'`, httpx.TenantID(ctx), employeeID).Scan(&pending); err != nil {
				return err
			}
			if pending > 0 {
				return httpx.Conflict("onboarding has pending required steps")
			}
			var permitExpiry string
			_ = tx.QueryRow(ctx, `select coalesce(work_permit_expiry::text,'') from employees where id=$1 and tenant_id=$2`, employeeID, httpx.TenantID(ctx)).Scan(&permitExpiry)
			if permitExpiry != "" && permitExpiry < time.Now().UTC().Format("2006-01-02") {
				return httpx.Conflict("work authorization has expired")
			}
		}
		if _, err := tx.Exec(ctx, `update employees set status=$2 where id=$1 and tenant_id=$3`, employeeID, to, httpx.TenantID(ctx)); err != nil {
			return err
		}
		if cur == "terminated" && to == "active" {
			if _, err := tx.Exec(ctx, `update employees set end_date=null where id=$1 and tenant_id=$2`, employeeID, httpx.TenantID(ctx)); err != nil {
				return err
			}
			_, _ = tx.Exec(ctx, `update employments set status='active', effective_to=null where tenant_id=$1 and employee_id=$2::uuid and status='ended'`, httpx.TenantID(ctx), employeeID)
			_, _ = tx.Exec(ctx, `update contracts set status='active', end_date=null, ended_reason='' where tenant_id=$1 and employee_id=$2::uuid and status='terminated'`, httpx.TenantID(ctx), employeeID)
		}
		if _, err := tx.Exec(ctx, `
			insert into employee_status_history (tenant_id, employee_id, old_status, new_status, reason, changed_by)
			values ($1,$2,$3,$4,nullif($5,''),nullif($6,'')::uuid)`,
			httpx.TenantID(ctx), employeeID, cur, to, reason, httpx.UserID(ctx)); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "employee.status", "employee", employeeID, nil,
			map[string]any{"from": cur, "to": to})
	})
}

func canMove(from, to string) bool {
	for _, allowed := range statusMoves[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

type StatusHistoryView struct {
	OldStatus string `json:"old_status"`
	NewStatus string `json:"new_status"`
	Reason    string `json:"reason,omitempty"`
	CreatedAt string `json:"created_at"`
}

func (s *Service) ListStatusHistory(ctx context.Context, employeeID string) ([]StatusHistoryView, error) {
	out := []StatusHistoryView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select old_status, new_status, coalesce(reason,''), created_at::text
			from employee_status_history where tenant_id=$1 and employee_id=$2
			order by created_at desc limit 200`, httpx.TenantID(ctx), employeeID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v StatusHistoryView
			if err := rows.Scan(&v.OldStatus, &v.NewStatus, &v.Reason, &v.CreatedAt); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// ---------------------------------------------------------------- manager scope

// isManagerOf reports whether the caller login's employee manages the
// target, directly or through the chain. Admins and owners pass.
func (s *Service) isManagerOf(ctx context.Context, tx pgx.Tx, targetEmployeeID string) (bool, error) {
	if httpx.HasRole(httpx.Role(ctx), "admin") {
		return true, nil
	}
	// Walk up the manager chain from the target.
	var managed int
	qerr := tx.QueryRow(ctx, `
		with recursive chain as (
		  select e.manager_id mid, 1 depth from employees e where e.id=$1 and e.tenant_id=$2
		  union all
		  select e.manager_id, c.depth+1 from chain c join employees e on e.id=c.mid
		  where e.tenant_id=$2 and c.depth < 20
		)
		select count(*) from chain c
		join memberships m on m.tenant_id=$2 and m.employee_id=c.mid
		where m.user_id=$3`, targetEmployeeID, httpx.TenantID(ctx), httpx.UserID(ctx)).Scan(&managed)
	if qerr != nil {
		return false, qerr
	}
	return managed > 0, nil
}

// requireManageable blocks a manager-role caller outside own team.
func (s *Service) requireManageable(ctx context.Context, tx pgx.Tx, targetEmployeeID string) error {
	ok, err := s.isManagerOf(ctx, tx, targetEmployeeID)
	if err != nil {
		return err
	}
	if !ok {
		return httpx.Forbidden("employee is not in your team")
	}
	return nil
}

type TeamMemberView struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	JobTitle   string `json:"job_title,omitempty"`
	Status     string `json:"status"`
	GrossCents int64  `json:"gross_cents,omitempty"`
}

func (s *Service) TeamList(ctx context.Context, fromStr, toStr string) ([]TeamMemberView, error) {
	out := []TeamMemberView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var rows pgx.Rows
		var err error
		if httpx.HasRole(httpx.Role(ctx), "admin") {
			rows, err = tx.Query(ctx, `
				select e.id, e.first_name||' '||e.last_name, coalesce(e.job_title,''), e.status
				from employees e where e.tenant_id=$1 order by e.last_name limit 500`, httpx.TenantID(ctx))
		} else {
			rows, err = tx.Query(ctx, `
				with recursive under as (
				  select e.id from employees e
				  join memberships m on m.tenant_id=e.tenant_id and m.employee_id=e.id
				  where e.tenant_id=$1 and m.user_id=$2
				  union all
				  select e.id from employees e join under u on e.manager_id=u.id where e.tenant_id=$1
				), members as (
				  select e.* from employees e join under u on u.id=e.id where e.id not in (
				    select e2.id from employees e2 join memberships m2 on m2.employee_id=e2.id
				    where m2.tenant_id=$1 and m2.user_id=$2)
				)
				select id, first_name||' '||last_name, coalesce(job_title,''), status
				from members order by last_name limit 500`, httpx.TenantID(ctx), httpx.UserID(ctx))
		}
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v TeamMemberView
			if err := rows.Scan(&v.ID, &v.Name, &v.JobTitle, &v.Status); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	if err != nil {
		return out, err
	}
	if fromStr != "" && toStr != "" {
		// Team cost for the window, from posted/calculated run lines.
		costs := map[string]int64{}
		_ = s.tenant(ctx, func(tx pgx.Tx) error {
			rows, err := tx.Query(ctx, `
				select prl.employee_id::text, coalesce(sum(prl.gross_cents),0)
				from pay_run_lines prl join pay_runs pr on pr.id=prl.pay_run_id
				where prl.tenant_id=$1 and pr.status in ('posted','approved','calculated')
				  and pr.period_start>=$2::date and pr.period_end<=$3::date
				group by prl.employee_id`, httpx.TenantID(ctx), fromStr, toStr)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var id string
				var g int64
				if err := rows.Scan(&id, &g); err != nil {
					return err
				}
				costs[id] = g
			}
			return rows.Err()
		})
		for i := range out {
			out[i].GrossCents = costs[out[i].ID]
		}
	}
	return out, nil
}

// ---------------------------------------------------------------- self-service

type SelfView struct {
	Employee  EmployeeView       `json:"employee"`
	Documents []DocumentView     `json:"documents"`
	Balances  []LeaveBalanceView `json:"leave_balances,omitempty"`
}

func (s *Service) SelfMe(ctx context.Context) (SelfView, error) {
	// Make sure this login has a staff record; create one on demand so
	// self-service tabs (Today, Time, Leave, Pay) always work.
	if _, err := s.EnsureEmployeeLink(ctx); err != nil {
		// Best effort; fall through to the existing link check.
		_ = err
	}
	mine, err := s.MyEmployeeID(ctx)
	if err != nil {
		return SelfView{}, err
	}
	emp, err := s.GetEmployee(ctx, mine)
	if err != nil {
		return SelfView{}, err
	}
	docs, _ := s.ListDocuments(ctx, mine, 0)
	bal, _ := s.ListLeaveBalances(ctx, mine, time.Now().UTC().Year())
	return SelfView{Employee: emp, Documents: docs, Balances: bal}, nil
}

// SelfPayslipView is one payslip in the signed-in employee's own history.
// Pay runs and payslips for other people are never included.
type SelfPayslipView struct {
	ID          string `json:"id"`
	LineID      string `json:"line_id"`
	PayRunID    string `json:"pay_run_id"`
	Label       string `json:"label"`
	PeriodStart string `json:"period_start"`
	PeriodEnd   string `json:"period_end"`
	PayDate     string `json:"pay_date"`
	Status      string `json:"status"`
	Body        string `json:"body"`
	CreatedAt   string `json:"created_at"`
}

// SelfPayslips lists the signed-in employee's own payslips, newest first.
func (s *Service) SelfPayslips(ctx context.Context) ([]SelfPayslipView, error) {
	mine, err := s.MyEmployeeID(ctx)
	if err != nil {
		return nil, err
	}
	out := []SelfPayslipView{}
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select p.id, p.pay_run_line_id, pr.id, coalesce(pr.label,''),
			       pr.period_start::text, pr.period_end::text, pr.pay_date::text, pr.status,
			       p.body, p.created_at::text
			from payslips p
			join pay_run_lines prl on prl.id = p.pay_run_line_id
			join pay_runs pr on pr.id = prl.pay_run_id
			where p.tenant_id=$1 and p.employee_id=$2 and pr.tenant_id=$1
			order by pr.pay_date desc, p.created_at desc limit 100`, httpx.TenantID(ctx), mine)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v SelfPayslipView
			if err := rows.Scan(&v.ID, &v.LineID, &v.PayRunID, &v.Label, &v.PeriodStart, &v.PeriodEnd, &v.PayDate, &v.Status, &v.Body, &v.CreatedAt); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// SelfPayslip returns a payslip PDF for own line only.
func (s *Service) SelfPayslip(ctx context.Context, lineID string) ([]byte, error) {
	if _, err := s.MyEmployeeID(ctx); err != nil {
		return nil, err
	}
	return s.PayslipPDF(ctx, lineID)
}

// PayslipPDF renders the stored payslip body as a one-page text PDF.
// Exact content: the same lines the payslip stores, nothing rounded.
// Access: the employee themself (linked login) or a managing manager.
func (s *Service) PayslipPDF(ctx context.Context, lineID string) ([]byte, error) {
	var body, name, ownerID string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select p.body, e.first_name||' '||e.last_name, p.employee_id::text
			from payslips p join employees e on e.id=p.employee_id
			where p.tenant_id=$1 and p.pay_run_line_id=$2`,
			httpx.TenantID(ctx), lineID).Scan(&body, &name, &ownerID)
		if qerr != nil {
			return httpx.NotFound("payslip not found")
		}
		mine, merr := s.MyEmployeeID(ctx)
		if merr != nil || mine != ownerID {
			if err := s.requireManageable(ctx, tx, ownerID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return textPDF("Payslip - "+name, strings.Split(body, "\n")), nil
}

// textPDF builds a minimal valid PDF with Helvetica text lines.
func textPDF(title string, lines []string) []byte {
	esc := func(t string) string {
		r := strings.NewReplacer("\\", "\\\\", "(", "\\(", ")", "\\)")
		return r.Replace(t)
	}
	var content strings.Builder
	content.WriteString("BT /F1 16 Tf 56 770 Td (" + esc(title) + ") Tj ET\n")
	y := 740
	content.WriteString("BT /F1 11 Tf\n")
	for _, l := range lines {
		content.WriteString(fmt.Sprintf("56 %d Td (%s) Tj ET\nBT /F1 11 Tf -56 0 Td\n", y, esc(l)))
		y -= 16
	}
	content.WriteString("")
	stream := content.String()
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		"<< /Length " + fmt.Sprintf("%d", len(stream)) + " >>\nstream\n" + stream + "\nendstream",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	offsets := []int{}
	for i, o := range objs {
		offsets = append(offsets, b.Len())
		b.WriteString(fmt.Sprintf("%d 0 obj\n%s\nendobj\n", i+1, o))
	}
	xref := b.Len()
	b.WriteString("xref\n0 6\n0000000000 65535 f \n")
	for _, off := range offsets {
		b.WriteString(fmt.Sprintf("%010d 00000 n \n", off))
	}
	b.WriteString(fmt.Sprintf("trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF", xref))
	return []byte(b.String())
}

// ---------------------------------------------------------------- workflows as data

type WorkflowTemplateInput struct {
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	Country    string `json:"country"`
	WorkerType string `json:"worker_type"`
	Tasks      []struct {
		StepKey      string `json:"step_key"`
		Label        string `json:"label"`
		OwnerRole    string `json:"owner_role"`
		DueAfterDays int    `json:"due_after_days"`
	} `json:"tasks"`
}

func (s *Service) CreateWorkflowTemplate(ctx context.Context, in WorkflowTemplateInput) (string, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return "", err
	}
	if in.Kind != "onboarding" && in.Kind != "offboarding" {
		return "", httpx.BadRequest("kind must be onboarding or offboarding")
	}
	if strings.TrimSpace(in.Name) == "" {
		return "", httpx.BadRequest("name required")
	}
	var cerr error
	if in.Country, cerr = refdata.CheckCountry(in.Country, true); cerr != nil {
		return "", httpx.BadRequest(cerr.Error())
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into workflow_templates (tenant_id, kind, name, country, worker_type)
			values ($1,$2,$3,upper($4),$5)
			returning id`, httpx.TenantID(ctx), in.Kind, in.Name, in.Country, in.WorkerType).Scan(&id)
		if qerr != nil {
			return qerr
		}
		for i, t := range in.Tasks {
			owner := t.OwnerRole
			if owner == "" {
				owner = "hr"
			}
			if _, err := tx.Exec(ctx, `
				insert into workflow_template_tasks (tenant_id, template_id, step_key, label, owner_role, due_after_days, sort_order)
				values ($1,$2,$3,$4,$5,$6,$7)`,
				httpx.TenantID(ctx), id, t.StepKey, t.Label, owner, t.DueAfterDays, i); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "workflow_template.create", "workflow_template", id, nil,
			map[string]any{"kind": in.Kind, "country": in.Country, "tasks": len(in.Tasks)})
	})
	return id, err
}

// StartWorkflow picks the best matching template for the employee
// (exact country+type, then country, then type, then any) and copies
// its tasks into onboarding_steps with due dates from the start date.
func (s *Service) StartWorkflow(ctx context.Context, employeeID, kind, workerType, startDate string) (int, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return 0, err
	}
	if employeeID == "" || (kind != "onboarding" && kind != "offboarding") {
		return 0, httpx.BadRequest("employee_id and valid kind required")
	}
	if startDate == "" {
		startDate = time.Now().UTC().Format("2006-01-02")
	}
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return 0, httpx.BadRequest("start date must be YYYY-MM-DD")
	}
	n := 0
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		var country string
		var entID string
		qerr := tx.QueryRow(ctx, `
			select coalesce(le.country,''), coalesce(e.legal_entity_id::text,'')
			from employees e left join legal_entities le on le.id=e.legal_entity_id
			where e.id=$1 and e.tenant_id=$2`, employeeID, httpx.TenantID(ctx)).Scan(&country, &entID)
		if qerr != nil {
			return httpx.NotFound("employee not found")
		}
		_ = entID
		var tmplID string
		qerr = tx.QueryRow(ctx, `
			select id from workflow_templates
			where tenant_id=$1 and kind=$2 and active
			  and (country='' or country=upper($3)) and (worker_type='' or worker_type=$4)
			order by (country<>'') desc, (worker_type<>'') desc, created_at asc
			limit 1`, httpx.TenantID(ctx), kind, country, workerType).Scan(&tmplID)
		if qerr != nil {
			return httpx.NotFound("no matching workflow template")
		}
		rows, err := tx.Query(ctx, `
			select step_key, label, owner_role, due_after_days from workflow_template_tasks
			where tenant_id=$1 and template_id=$2 order by sort_order`, httpx.TenantID(ctx), tmplID)
		if err != nil {
			return err
		}
		type task struct {
			key, label, owner string
			due               int
		}
		var tasks []task
		for rows.Next() {
			var t task
			if err := rows.Scan(&t.key, &t.label, &t.owner, &t.due); err != nil {
				rows.Close()
				return err
			}
			tasks = append(tasks, t)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, t := range tasks {
			due := start.AddDate(0, 0, t.due).Format("2006-01-02")
			prefix := kind + ":"
			if _, err := tx.Exec(ctx, `
				insert into onboarding_steps (tenant_id, employee_id, step_key, label, due_date, status, owner_role, kind, note)
				values ($1,$2,$3,$4,$5::date,'pending',$6,$7,$8)
				on conflict (tenant_id, employee_id, step_key) do update set
				  label=excluded.label, due_date=excluded.due_date, owner_role=excluded.owner_role`,
				httpx.TenantID(ctx), employeeID, prefix+t.key, t.label, due, t.owner, kind, "from template "+tmplID); err != nil {
				return err
			}
			n++
		}
		// Record the run so the workflow list shows the start. The tasks
		// above are the visible checklist; this row is the run record.
		var defID string
		if err := tx.QueryRow(ctx, `
			insert into workflow_defs (tenant_id, key, label, steps, version)
			values ($1,$2,$3,'[]'::jsonb,1)
			on conflict (tenant_id, key, version) do update set label=excluded.label
			returning id`, httpx.TenantID(ctx), kind, kind).Scan(&defID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			insert into workflow_instances (tenant_id, def_id, entity_type, entity_id, state, current_step)
			values ($1,$2,'employee',$3,'open',$4)`, httpx.TenantID(ctx), defID, employeeID, tmplID); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "workflow.start", "employee", employeeID, nil,
			map[string]any{"kind": kind, "template_id": tmplID, "tasks": n})
	})
	return n, err
}

// ---------------------------------------------------------------- documents

type DocumentInput2 struct {
	EmployeeID string `json:"employee_id"`
	DocType    string `json:"doc_type"`
	Title      string `json:"title"`
	Issuer     string `json:"issuer"`
	IssueDate  string `json:"issue_date"`
	ExpiryDate string `json:"expiry_date"`
	Reference  string `json:"reference"`
	Note       string `json:"note"`
}

func (s *Service) SetDocumentEsign(ctx context.Context, docID, status string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	switch status {
	case "sent", "signed", "declined", "expired":
	default:
		return httpx.BadRequest("esign_status must be sent, signed, declined or expired")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update employee_documents set esign_status=$2 where id=$1 and tenant_id=$3`, docID, status, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("document not found")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "document.esign", "document", docID, nil, map[string]any{"esign_status": status})
	})
}

// AddDocumentVersion stores a new version of the same titled document.
func (s *Service) AddDocumentVersion(ctx context.Context, docID string, expiryDate string) (int, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return 0, err
	}
	version := 0
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var empID, docType, title, issuer, ref, note string
		var issue string
		qerr := tx.QueryRow(ctx, `
			select employee_id::text, doc_type, title, coalesce(issuer,''), coalesce(issue_date::text,''),
			  coalesce(reference,''), coalesce(note,''), version
			from employee_documents where id=$1 and tenant_id=$2`, docID, httpx.TenantID(ctx)).
			Scan(&empID, &docType, &title, &issuer, &issue, &ref, &note, &version)
		if qerr != nil {
			return httpx.NotFound("document not found")
		}
		version++
		exp := expiryDate
		if _, err := tx.Exec(ctx, `
			insert into employee_documents (tenant_id, employee_id, doc_type, title, issuer, issue_date, expiry_date, reference, note, version)
			values ($1,$2,$3,$4,nullif($5,''),nullif($6,'')::date,nullif($7,'')::date,nullif($8,''),nullif($9,''),$10)`,
			httpx.TenantID(ctx), empID, docType, title, issuer, issue, exp, ref, note, version); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "document.version", "document", docID, nil, map[string]any{"version": version})
	})
	return version, err
}

// ---------------------------------------------------------------- ATS

type JobInput struct {
	Title        string `json:"title"`
	DepartmentID string `json:"department_id"`
}

func (s *Service) CreateJob(ctx context.Context, in JobInput) (string, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Title) == "" {
		return "", httpx.BadRequest("title required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `insert into jobs (tenant_id, title, department_id) values ($1,$2,nullif($3,'')::uuid) returning id`,
			httpx.TenantID(ctx), in.Title, in.DepartmentID).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "job.create", "job", id, nil, map[string]any{"title": in.Title})
	})
	return id, err
}

type CandidateInput struct {
	JobID     string `json:"job_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
}

func (s *Service) CreateCandidate(ctx context.Context, in CandidateInput) (string, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	if in.FirstName == "" || in.LastName == "" {
		return "", httpx.BadRequest("first_name and last_name required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var dupOf string
		if strings.TrimSpace(in.Email) != "" {
			_ = tx.QueryRow(ctx, `select id::text from candidates where tenant_id=$1 and lower(email)=lower($2) order by created_at limit 1`,
				httpx.TenantID(ctx), strings.TrimSpace(in.Email)).Scan(&dupOf)
		}
		qerr := tx.QueryRow(ctx, `insert into candidates (tenant_id, job_id, first_name, last_name, email, possible_duplicate, duplicate_of)
			values ($1,nullif($2,'')::uuid,$3,$4,nullif($5,''),$6,nullif($7,'')::uuid) returning id`,
			httpx.TenantID(ctx), in.JobID, in.FirstName, in.LastName, in.Email, dupOf != "", dupOf).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "candidate.create", "candidate", id, nil, map[string]any{"name": in.FirstName + " " + in.LastName})
	})
	return id, err
}

var stageMoves = map[string][]string{
	"applied":   {"screening", "rejected", "withdrawn"},
	"screening": {"interview", "rejected", "withdrawn"},
	"interview": {"offer", "rejected", "withdrawn"},
	"offer":     {"hired", "rejected", "withdrawn"},
	"hired":     {},
	"rejected":  {},
	"withdrawn": {},
}

func (s *Service) SetCandidateStage(ctx context.Context, candidateID, stage string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var cur string
		if err := tx.QueryRow(ctx, `select stage from candidates where id=$1 and tenant_id=$2`, candidateID, httpx.TenantID(ctx)).Scan(&cur); err != nil {
			return httpx.NotFound("candidate not found")
		}
		ok := false
		for _, a := range stageMoves[cur] {
			if a == stage {
				ok = true
			}
		}
		if !ok {
			return httpx.BadRequest(fmt.Sprintf("stage move %s to %s not allowed", cur, stage))
		}
		if stage == "hired" {
			return httpx.BadRequest("use hire endpoint to convert a candidate")
		}
		if _, err := tx.Exec(ctx, `update candidates set stage=$2 where id=$1 and tenant_id=$3`, candidateID, stage, httpx.TenantID(ctx)); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "candidate.stage", "candidate", candidateID, nil, map[string]any{"from": cur, "to": stage})
	})
}

func (s *Service) AddInterview(ctx context.Context, candidateID, scheduledAt, interviewer, outcome string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if scheduledAt == "" {
		return httpx.BadRequest("scheduled_at required")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `insert into candidate_interviews (tenant_id, candidate_id, scheduled_at, interviewer, outcome) values ($1,$2,$3::timestamptz,$4,$5)`,
			httpx.TenantID(ctx), candidateID, scheduledAt, interviewer, outcome); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "candidate.interview", "candidate", candidateID, nil, map[string]any{"at": scheduledAt})
	})
}

type HireInput struct {
	JobTitle      string `json:"job_title"`
	StartDate     string `json:"start_date"`
	TermKind      string `json:"term_kind"`
	AnnualCents   int64  `json:"annual_cents"`
	DepartmentID  string `json:"department_id"`
	ManagerID     string `json:"manager_id"`
	LegalEntityID string `json:"legal_entity_id"`
}

// HireCandidate converts a candidate at offer stage into one employee
// row. Conversion is idempotent-safe: an already-hired candidate is
// rejected, so no duplicate row can be made.
func (s *Service) HireCandidate(ctx context.Context, candidateID string, in HireInput) (string, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	var empID string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var first, last, email, stage, existing string
		qerr := tx.QueryRow(ctx, `select first_name, last_name, coalesce(email,''), stage, coalesce(employee_id::text,'') from candidates where id=$1 and tenant_id=$2 for update`,
			candidateID, httpx.TenantID(ctx)).Scan(&first, &last, &email, &stage, &existing)
		if qerr != nil {
			return httpx.NotFound("candidate not found")
		}
		if existing != "" {
			return httpx.Conflict("candidate already hired as employee " + existing)
		}
		if stage != "offer" {
			return httpx.BadRequest("candidate must be at offer stage to hire, now " + stage)
		}
		start := in.StartDate
		if start == "" {
			start = time.Now().UTC().Format("2006-01-02")
		}
		previousID := ""
		if email != "" {
			_ = tx.QueryRow(ctx, `select id::text from employees where tenant_id=$1 and lower(email)=lower($2) and status='terminated' order by created_at desc limit 1`, httpx.TenantID(ctx), email).Scan(&previousID)
		}
		qerr = tx.QueryRow(ctx, `
			insert into employees (tenant_id, first_name, last_name, email, job_title, department_id, manager_id, status, start_date, custom_fields, legal_entity_id, candidate_id, previous_employee_id, person_id, rehire_of)
			values ($1,$2,$3,nullif($4,''),nullif($5,''),nullif($6,'')::uuid,nullif($7,'')::uuid,'probation',$8::date,'{}'::jsonb,nullif($9,'')::uuid,$10,nullif($11,'')::uuid,nullif($11,'')::uuid,nullif($11,'')::uuid)
			returning id`, httpx.TenantID(ctx), first, last, email, in.JobTitle, in.DepartmentID, in.ManagerID, start, in.LegalEntityID, candidateID, previousID).Scan(&empID)
		if qerr != nil {
			return qerr
		}
		if in.TermKind == "salary" && in.AnnualCents > 0 {
			var hoursPerPeriod, fte string
			fte = "1"
			if _, err := tx.Exec(ctx, `
				insert into employment_terms (tenant_id, employee_id, kind, amount_cents, hours_per_period, fte, pay_frequency, effective_from)
				values ($1,$2,'salary',$3,nullif($4,'')::numeric,$5::numeric,'monthly',$6::date)`,
				httpx.TenantID(ctx), empID, in.AnnualCents, hoursPerPeriod, fte, start); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `update candidates set stage='hired', employee_id=$2 where id=$1 and tenant_id=$3`, candidateID, empID, httpx.TenantID(ctx)); err != nil {
			return err
		}
		var jobID string
		_ = tx.QueryRow(ctx, `select coalesce(job_id::text,'') from candidates where id=$1`, candidateID).Scan(&jobID)
		if jobID != "" {
			_, _ = tx.Exec(ctx, `update jobs set status='filled' where id=$1 and tenant_id=$2 and status='open'`, jobID, httpx.TenantID(ctx))
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "candidate.hire", "employee", empID, nil,
			map[string]any{"candidate_id": candidateID, "name": first + " " + last})
	})
	return empID, err
}

// ---------------------------------------------------------------- performance

type PerformanceCycleInput struct {
	Name        string `json:"name"`
	PeriodStart string `json:"period_start"`
	PeriodEnd   string `json:"period_end"`
}

func (s *Service) CreatePerformanceCycle(ctx context.Context, in PerformanceCycleInput) (string, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	if in.Name == "" || in.PeriodStart == "" || in.PeriodEnd == "" {
		return "", httpx.BadRequest("name, period_start and period_end required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `insert into performance_cycles (tenant_id, name, period_start, period_end) values ($1,$2,$3::date,$4::date) returning id`,
			httpx.TenantID(ctx), in.Name, in.PeriodStart, in.PeriodEnd).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "performance_cycle.create", "performance_cycle", id, nil, map[string]any{"name": in.Name})
	})
	return id, err
}

func (s *Service) SubmitReview(ctx context.Context, cycleID, employeeID, reviewerID string, rating int, summary string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if rating < 1 || rating > 5 {
		return httpx.BadRequest("rating must be 1 to 5")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if err := s.requireManageable(ctx, tx, employeeID); err != nil {
			return err
		}
		var status string
		qerr := tx.QueryRow(ctx, `select status from performance_cycles where id=$1 and tenant_id=$2`, cycleID, httpx.TenantID(ctx)).Scan(&status)
		if qerr != nil {
			return httpx.NotFound("cycle not found")
		}
		if status != "open" {
			return httpx.BadRequest("performance cycle is closed")
		}
		// reviewer_id must reference an employee; a value that is not a
		// valid employee (e.g. a user id) is stored as null rather than
		// failing the request.
		rid := reviewerID
		if rid != "" {
			var ok bool
			if err := tx.QueryRow(ctx, `select exists (select 1 from employees where id=$1::uuid and tenant_id=$2)`, rid, httpx.TenantID(ctx)).Scan(&ok); err != nil || !ok {
				rid = ""
			}
		}
		if _, err := tx.Exec(ctx, `
			insert into performance_reviews (tenant_id, cycle_id, employee_id, reviewer_id, reviewer_kind, rating, summary, status)
			values ($1,$2,$3,nullif($4,'')::uuid,'manager',$5,nullif($6,''),'submitted')
			on conflict (tenant_id, cycle_id, employee_id, reviewer_kind, coalesce(reviewer_id, '00000000-0000-0000-0000-000000000000'::uuid)) do update set
			  reviewer_id=excluded.reviewer_id, rating=excluded.rating, summary=excluded.summary, status='submitted', updated_at=now()`,
			httpx.TenantID(ctx), cycleID, employeeID, rid, rating, summary); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "performance.submit", "employee", employeeID, nil, map[string]any{"rating": rating})
	})
}

type CalibrationRow struct {
	EmployeeID string `json:"employee_id"`
	Rating     int    `json:"rating"`
}

func (s *Service) CalibrationReport(ctx context.Context, cycleID string) ([]CalibrationRow, int64, error) {
	out := []CalibrationRow{}
	var total int64
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select employee_id::text, coalesce(rating,0) from performance_reviews
			where tenant_id=$1 and cycle_id=$2 and status in ('submitted','calibrated')
			order by employee_id`, httpx.TenantID(ctx), cycleID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var r CalibrationRow
			if err := rows.Scan(&r.EmployeeID, &r.Rating); err != nil {
				return err
			}
			out = append(out, r)
			total += int64(r.Rating)
		}
		return rows.Err()
	})
	return out, total, err
}

func (s *Service) SetGoal(ctx context.Context, employeeID, title string, progressHundredths int64) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if title == "" || progressHundredths < 0 || progressHundredths > 10000 {
		return httpx.BadRequest("title and progress 0..10000 required")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `insert into employee_goals (tenant_id, employee_id, title, progress_hundredths) values ($1,$2,$3,$4)`,
			httpx.TenantID(ctx), employeeID, title, progressHundredths); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "goal.set", "employee", employeeID, nil, map[string]any{"title": title})
	})
}

// ---------------------------------------------------------------- comp planning

type SalaryBandInput struct {
	JobLevel     string `json:"job_level"`
	DepartmentID string `json:"department_id"`
	MinCents     int64  `json:"min_cents"`
	MaxCents     int64  `json:"max_cents"`
}

func (s *Service) UpsertSalaryBand(ctx context.Context, in SalaryBandInput) error {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	if in.JobLevel == "" || in.MinCents < 0 || in.MaxCents < in.MinCents {
		return httpx.BadRequest("job_level and valid min/max required")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			insert into salary_bands (tenant_id, job_level, department_id, min_cents, max_cents)
			values ($1,$2,nullif($3,'')::uuid,$4,$5)
			on conflict (tenant_id, job_level, department_id) do update set min_cents=excluded.min_cents, max_cents=excluded.max_cents`,
			httpx.TenantID(ctx), in.JobLevel, in.DepartmentID, in.MinCents, in.MaxCents); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "salary_band.upsert", "salary_band", in.JobLevel, nil, map[string]any{"min_cents": in.MinCents, "max_cents": in.MaxCents})
	})
}

func (s *Service) ProposeRaise(ctx context.Context, employeeID string, proposeCents int64, effectiveFrom string) (string, bool, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", false, err
	}
	if employeeID == "" || proposeCents < 0 || effectiveFrom == "" {
		return "", false, httpx.BadRequest("employee_id, propose_cents and effective_from required")
	}
	outside := false
	var propID string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if err := s.requireManageable(ctx, tx, employeeID); err != nil {
			return err
		}
		// Band match: employee department band wins, then any-department band.
		var mn, mx int64
		var found bool
		qerr := tx.QueryRow(ctx, `
			select min_cents, max_cents from salary_bands b
			where b.tenant_id=$1 and (
			  (b.department_id is not null and b.department_id = (select department_id from employees where id=$2 and tenant_id=$1))
			  or b.department_id is null)
			order by (b.department_id is not null) desc limit 1`,
			httpx.TenantID(ctx), employeeID).Scan(&mn, &mx)
		if qerr == nil {
			found = true
			outside = proposeCents < mn || proposeCents > mx
		}
		_ = found
		if qerr := tx.QueryRow(ctx, `insert into raise_proposals (tenant_id, employee_id, propose_cents, effective_from, outside_band) values ($1,$2,$3,$4::date,$5) returning id`,
			httpx.TenantID(ctx), employeeID, proposeCents, effectiveFrom, outside).Scan(&propID); qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "raise.propose", "employee", employeeID, nil,
			map[string]any{"propose_cents": proposeCents, "outside_band": outside})
	})
	return propID, outside, err
}

func (s *Service) ApplyRaise(ctx context.Context, proposalID string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var empID, eff string
		var cents int64
		qerr := tx.QueryRow(ctx, `select employee_id::text, propose_cents, effective_from::text from raise_proposals where id=$1 and tenant_id=$2 for update`,
			proposalID, httpx.TenantID(ctx)).Scan(&empID, &cents, &eff)
		if qerr != nil {
			return httpx.NotFound("proposal not found")
		}
		if err := s.requireManageable(ctx, tx, empID); err != nil {
			return err
		}
		// Close the open term, then open the new salary term.
		if _, err := tx.Exec(ctx, `update employment_terms set effective_to=$3::date where tenant_id=$1 and employee_id=$2 and effective_to is null`,
			httpx.TenantID(ctx), empID, eff); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			insert into employment_terms (tenant_id, employee_id, kind, amount_cents, fte, pay_frequency, effective_from)
			values ($1,$2,'salary',$3,1,'monthly',$4::date)`,
			httpx.TenantID(ctx), empID, cents, eff); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update raise_proposals set status='applied' where id=$1 and tenant_id=$2`, proposalID, httpx.TenantID(ctx)); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "raise.apply", "employee", empID, nil, map[string]any{"amount_cents": cents})
	})
}

// ---------------------------------------------------------------- policies

func (s *Service) CreatePolicy(ctx context.Context, title, body string) (string, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return "", err
	}
	if strings.TrimSpace(title) == "" {
		return "", httpx.BadRequest("title required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `insert into hr_policies (tenant_id, title, body) values ($1,$2,$3) returning id`,
			httpx.TenantID(ctx), title, body).Scan(&id)
		if qerr != nil {
			return qerr
		}
		// Pre-fill acknowledgement rows for everyone current, for exact reporting.
		if _, err := tx.Exec(ctx, `
			insert into hr_policy_acknowledgements (tenant_id, policy_id, employee_id)
			select tenant_id, $2, id from employees
			where tenant_id=$1 and status not in ('terminated','exited')
			on conflict do nothing`, httpx.TenantID(ctx), id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "policy.create", "policy", id, nil, map[string]any{"title": title})
	})
	return id, err
}

func (s *Service) AcknowledgePolicy(ctx context.Context, policyID string) error {
	mine, err := s.MyEmployeeID(ctx)
	if err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from hr_policies where tenant_id=$1 and id::text=$2)`,
			httpx.TenantID(ctx), policyID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return httpx.NotFound("policy not found")
		}
		tag, err := tx.Exec(ctx, `
			insert into hr_policy_acknowledgements (tenant_id, policy_id, employee_id, acknowledged_at)
			values ($1,$2,$3,now())
			on conflict (tenant_id, policy_id, employee_id) do update set acknowledged_at=excluded.acknowledged_at`,
			httpx.TenantID(ctx), policyID, mine)
		if err != nil {
			return err
		}
		_ = tag
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "policy.acknowledge", "policy", policyID, nil, map[string]any{"employee_id": mine})
	})
}

type PolicyReportRow struct {
	EmployeeID string `json:"employee_id"`
	Acked      bool   `json:"acknowledged"`
}

func (s *Service) PolicyReport(ctx context.Context, policyID string) (rows []PolicyReportRow, acked int, total int, err error) {
	rows = []PolicyReportRow{}
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		r, err := tx.Query(ctx, `
			select e.id::text, a.acknowledged_at is not null
			from employees e
			left join hr_policy_acknowledgements a on a.tenant_id=e.tenant_id and a.policy_id=$2 and a.employee_id=e.id
			where e.tenant_id=$1 and e.status not in ('terminated','exited')
			order by e.last_name`, httpx.TenantID(ctx), policyID)
		if err != nil {
			return err
		}
		defer r.Close()
		for r.Next() {
			var row PolicyReportRow
			if err := r.Scan(&row.EmployeeID, &row.Acked); err != nil {
				return err
			}
			rows = append(rows, row)
			total++
			if row.Acked {
				acked++
			}
		}
		return r.Err()
	})
	return rows, acked, total, err
}

// ---------------------------------------------------------------- learning + surveys

func (s *Service) CreateCourse(ctx context.Context, title string) (string, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return "", err
	}
	if strings.TrimSpace(title) == "" {
		return "", httpx.BadRequest("title required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `insert into courses (tenant_id, title) values ($1,$2) returning id`, httpx.TenantID(ctx), title).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "course.create", "course", id, nil, map[string]any{"title": title})
	})
	return id, err
}

func (s *Service) EnrolCourse(ctx context.Context, courseID, employeeID string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `insert into course_enrolments (tenant_id, course_id, employee_id) values ($1,$2,$3) on conflict do nothing`,
			httpx.TenantID(ctx), courseID, employeeID); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "course.enrol", "employee", employeeID, nil, map[string]any{"course_id": courseID})
	})
}

func (s *Service) CompleteCourse(ctx context.Context, enrolmentID string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var status string
		if err := tx.QueryRow(ctx, `select status from course_enrolments where id=$1 and tenant_id=$2`, enrolmentID, httpx.TenantID(ctx)).Scan(&status); err != nil {
			return httpx.NotFound("enrolment not found")
		}
		if status == "completed" {
			return httpx.Conflict("course already completed")
		}
		tag, err := tx.Exec(ctx, `update course_enrolments set status='completed', completed_at=now() where id=$1 and tenant_id=$2 and status <> 'completed'`,
			enrolmentID, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("course already completed")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "course.complete", "course_enrolment", enrolmentID, nil, nil)
	})
}

func (s *Service) CreateSurvey(ctx context.Context, title, question string) (string, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return "", err
	}
	if strings.TrimSpace(title) == "" {
		return "", httpx.BadRequest("title required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `insert into surveys (tenant_id, title, question) values ($1,$2,$3) returning id`,
			httpx.TenantID(ctx), title, question).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "survey.create", "survey", id, nil, map[string]any{"title": title})
	})
	return id, err
}

func (s *Service) RespondSurvey(ctx context.Context, surveyID, answer string) error {
	if strings.TrimSpace(answer) == "" {
		return httpx.BadRequest("answer required")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `insert into survey_responses (tenant_id, survey_id, answer) values ($1,$2,$3)`,
			httpx.TenantID(ctx), surveyID, answer); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "survey.respond", "survey", surveyID, nil, nil)
	})
}

type SurveyCountRow struct {
	Answer string `json:"answer"`
	Count  int    `json:"count"`
}

func (s *Service) SurveyReport(ctx context.Context, surveyID string) ([]SurveyCountRow, error) {
	out := []SurveyCountRow{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select answer, count(*)::int from survey_responses
			where tenant_id=$1 and survey_id=$2 group by answer order by answer`,
			httpx.TenantID(ctx), surveyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var r SurveyCountRow
			if err := rows.Scan(&r.Answer, &r.Count); err != nil {
				return err
			}
			out = append(out, r)
		}
		return rows.Err()
	})
	return out, err
}

// ---------------------------------------------------------------- HR reports

type HRReport struct {
	Headcount   int              `json:"headcount"`
	ByStatus    map[string]int   `json:"by_status"`
	Turnover    int              `json:"leavers_in_year"`
	TenureDays  map[string]int64 `json:"tenure_days_by_employee"`
	AbsentCount int              `json:"employees_on_leave"`
}

func (s *Service) HRReports(ctx context.Context, year int, asOf string) (HRReport, error) {
	rep := HRReport{ByStatus: map[string]int{}, TenureDays: map[string]int64{}}
	if asOf == "" {
		asOf = time.Now().UTC().Format("2006-01-02")
	}
	// asOf and year validated by casting in SQL.
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select status, count(*)::int,
			  coalesce(sum(($2::date - start_date)::int),0)
			from employees where tenant_id=$1
			  and start_date <= $2::date
			  and (end_date is null or end_date >= $2::date or status in ('terminated','exited'))
			group by status`, httpx.TenantID(ctx), asOf)
		if err != nil {
			return err
		}
		for rows.Next() {
			var st string
			var n int
			var sum int64
			if err := rows.Scan(&st, &n, &sum); err != nil {
				rows.Close()
				return err
			}
			rep.ByStatus[st] = n
			rep.Headcount += n
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		// Per-employee tenure for the live workforce.
		trows, err := tx.Query(ctx, `
			select id::text, ($2::date - start_date)::int from employees
			where tenant_id=$1 and start_date <= $2::date
			  and status in ('probation','active','on_leave','suspended')
			order by id`, httpx.TenantID(ctx), asOf)
		if err != nil {
			return err
		}
		defer trows.Close()
		for trows.Next() {
			var id string
			var days int64
			if err := trows.Scan(&id, &days); err != nil {
				return err
			}
			rep.TenureDays[id] = days
		}
		if err := trows.Err(); err != nil {
			return err
		}
		// Leavers whose end date falls in the year.
		var leavers int
		qerr := tx.QueryRow(ctx, `
			select count(*)::int from employees
			where tenant_id=$1 and end_date is not null
			  and extract(year from end_date)=$2 and status in ('terminated','exited')`,
			httpx.TenantID(ctx), year).Scan(&leavers)
		if qerr != nil {
			return qerr
		}
		rep.Turnover = leavers
		// Absence: approved leave covering asOf.
		var absent int
		qerr = tx.QueryRow(ctx, `
			select count(distinct employee_id)::int from leave_requests
			where tenant_id=$1 and status='approved' and start_date<=$2::date and end_date>=$2::date`,
			httpx.TenantID(ctx), asOf).Scan(&absent)
		if qerr != nil {
			return qerr
		}
		rep.AbsentCount = absent
		return nil
	})
	return rep, err
}

// ---------------------------------------------------------------- wiring helpers

// RequireSelf returns the linked employee id or a clear error. Exported
// for handlers that need the id before calling a service method.
func (s *Service) RequireSelf(ctx context.Context) (string, error) {
	return s.MyEmployeeID(ctx)
}
