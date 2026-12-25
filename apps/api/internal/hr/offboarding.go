package hr

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// Offboarding.
//
// A planned exit has a last working day and a checklist. The exit cannot
// complete while a required step is open. Completing the exit does three
// things in one transaction: it ends the person's active contracts, it
// closes their employments, and it sets the end date on the person.
// Nothing is deleted, so history stays readable.

type OffboardTask struct {
	ID          string `json:"id"`
	CaseID      string `json:"case_id"`
	EmployeeID  string `json:"employee_id"`
	TaskKey     string `json:"task_key"`
	Label       string `json:"label"`
	DueDate     string `json:"due_date"`
	Status      string `json:"status"`
	Required    bool   `json:"required"`
	OwnerRole   string `json:"owner_role"`
	CompletedAt string `json:"completed_at"`
	Note        string `json:"note"`
}

type OffboardCase struct {
	ID             string          `json:"id"`
	EmployeeID     string          `json:"employee_id"`
	EmployeeName   string          `json:"employee_name"`
	LastWorkingDay string          `json:"last_working_day"`
	Reason         string          `json:"reason"`
	Status         string          `json:"status"`
	Note           string          `json:"note"`
	OpenRequired   int             `json:"open_required"`
	OpenOptional   int             `json:"open_optional"`
	Tasks          []OffboardTask  `json:"tasks"`
	CreatedAt      string          `json:"created_at"`
	CompletedAt    string          `json:"completed_at"`
}

// defaultOffboardTasks is the starting checklist. Days are counted back
// from the last working day, so a short notice period still gets a plan.
var defaultOffboardTasks = []struct {
	Key      string
	Label    string
	Days     int
	Required bool
	Owner    string
}{
	{"handover_notes", "Handover notes written and accepted", 5, true, "manager"},
	{"return_assets", "Laptop, keys, card and phone returned", 1, true, "admin"},
	{"remove_access", "System access removed", 0, true, "admin"},
	{"final_pay", "Final pay run prepared and approved", 0, true, "payroll"},
	{"leave_payout", "Unused leave paid or forfeited", 0, true, "payroll"},
	{"certificate_of_service", "Certificate of service issued", -3, true, "hr"},
	{"exit_interview", "Exit interview held", 2, false, "hr"},
	{"permit_cancellation", "Work permit cancelled with the authority", -7, false, "hr"},
	{"pension_notice", "Pension scheme told of the exit", 0, false, "payroll"},
	{"tax_clearance", "Tax clearance requested", -7, false, "payroll"},
}

var offboardReasons = map[string]bool{
	"resignation": true, "dismissal": true, "redundancy": true, "retirement": true,
	"end_of_contract": true, "death": true, "mutual": true, "other": true,
}

// StartOffboarding opens a case and writes the checklist.
func (s *Service) StartOffboarding(ctx context.Context, employeeID, lastWorkingDay, reason, note string) (OffboardCase, error) {
	if employeeID == "" {
		return OffboardCase{}, httpx.BadRequest("employee_id is required")
	}
	if reason == "" {
		reason = "resignation"
	}
	if !offboardReasons[reason] {
		return OffboardCase{}, httpx.BadRequest("reason must be resignation, dismissal, redundancy, retirement, end_of_contract, death, mutual or other")
	}
	if reason == "death" && !httpx.HasRole(httpx.Role(ctx), "manager") {
		return OffboardCase{}, httpx.Forbidden("only HR or a manager can start a death notification")
	}
	if lastWorkingDay == "" {
		return OffboardCase{}, httpx.BadRequest("last_working_day is required")
	}
	if _, err := time.Parse("2006-01-02", lastWorkingDay); err != nil {
		return OffboardCase{}, httpx.BadRequest("last_working_day must be a date like 2026-06-30")
	}

	var caseID string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var status string
		var startDate string
		if err := tx.QueryRow(ctx, `select status, coalesce(start_date::text,'') from employees
			where id=$1 and tenant_id=$2`, employeeID, httpx.TenantID(ctx)).Scan(&status, &startDate); err != nil {
			if err == pgx.ErrNoRows {
				return httpx.NotFound("employee not found")
			}
			return err
		}
		if status == "terminated" {
			return httpx.BadRequest("this person has already left")
		}
		if startDate != "" && lastWorkingDay < startDate {
			return httpx.BadRequest("last working day is before the start date")
		}
		var open int
		if err := tx.QueryRow(ctx, `select count(*) from offboarding_cases
			where tenant_id=$1 and employee_id=$2 and status in ('planned','in_progress')`,
			httpx.TenantID(ctx), employeeID).Scan(&open); err != nil {
			return err
		}
		if open > 0 {
			return httpx.BadRequest("this person already has an open exit plan")
		}
		if err := tx.QueryRow(ctx, `insert into offboarding_cases
			(tenant_id, employee_id, last_working_day, reason, status, note, started_by, payroll_review, benefits_review, restricted)
			values ($1,$2,$3::date,$4,'planned',nullif($5,''),nullif($6,'')::uuid,$7,$7,$7) returning id::text`,
			httpx.TenantID(ctx), employeeID, lastWorkingDay, reason, note, httpx.UserID(ctx), reason == "death").Scan(&caseID); err != nil {
			return err
		}
		if reason == "death" {
			if _, err := tx.Exec(ctx, `insert into hr_cases (tenant_id, kind, title, detail, employee_id, opened_by)
				values ($1,'investigation','Death notification','Restricted death notification case',$2,nullif($3,'')::uuid)`,
				httpx.TenantID(ctx), employeeID, httpx.UserID(ctx)); err != nil {
				return err
			}
		}
		for _, t := range defaultOffboardTasks {
			if _, err := tx.Exec(ctx, `insert into offboarding_tasks
				(tenant_id, case_id, employee_id, task_key, label, due_date, required, owner_role)
				values ($1,$2,$3,$4,$5, ($6::date - $7::int), $8, $9)`,
				httpx.TenantID(ctx), caseID, employeeID, t.Key, t.Label, lastWorkingDay, t.Days, t.Required, t.Owner); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "offboarding.start", "employee", employeeID, nil,
			map[string]any{"case_id": caseID, "last_working_day": lastWorkingDay, "reason": reason})
	})
	if err != nil {
		return OffboardCase{}, err
	}
	return s.GetOffboardingCase(ctx, caseID)
}

func (s *Service) GetOffboardingCase(ctx context.Context, caseID string) (OffboardCase, error) {
	list, err := s.ListOffboarding(ctx, "")
	if err != nil {
		return OffboardCase{}, err
	}
	for _, c := range list {
		if c.ID == caseID {
			return c, nil
		}
	}
	return OffboardCase{}, httpx.NotFound("exit plan not found")
}

// ListOffboarding returns cases with their tasks. An empty employee id
// returns every case in the company.
func (s *Service) ListOffboarding(ctx context.Context, employeeID string) ([]OffboardCase, error) {
	out := []OffboardCase{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select c.id, c.employee_id, coalesce(e.first_name || ' ' || e.last_name,'') as employee_name,
			       c.last_working_day::text, c.reason, c.status, coalesce(c.note,''),
			       c.created_at::text, coalesce(c.completed_at::text,'')
			from offboarding_cases c
			left join employees e on e.id=c.employee_id and e.tenant_id=c.tenant_id
			where c.tenant_id=$1 and ($2='' or c.employee_id=$2::uuid)
			order by c.last_working_day desc limit 200`, httpx.TenantID(ctx), employeeID)
		if err != nil {
			return err
		}
		index := map[string]int{}
		for rows.Next() {
			var c OffboardCase
			if err := rows.Scan(&c.ID, &c.EmployeeID, &c.EmployeeName, &c.LastWorkingDay, &c.Reason,
				&c.Status, &c.Note, &c.CreatedAt, &c.CompletedAt); err != nil {
				return err
			}
			c.Tasks = []OffboardTask{}
			index[c.ID] = len(out)
			out = append(out, c)
		}
		rows.Close()
		if len(out) == 0 {
			return nil
		}
		trows, err := tx.Query(ctx, `
			select id, case_id, employee_id, task_key, label, coalesce(due_date::text,''), status,
			       required, coalesce(owner_role,''), coalesce(completed_at::text,''), coalesce(note,'')
			from offboarding_tasks where tenant_id=$1
			order by due_date nulls last, task_key`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer trows.Close()
		for trows.Next() {
			var t OffboardTask
			if err := trows.Scan(&t.ID, &t.CaseID, &t.EmployeeID, &t.TaskKey, &t.Label, &t.DueDate,
				&t.Status, &t.Required, &t.OwnerRole, &t.CompletedAt, &t.Note); err != nil {
				return err
			}
			i, ok := index[t.CaseID]
			if !ok {
				continue
			}
			out[i].Tasks = append(out[i].Tasks, t)
			if t.Status == "pending" {
				if t.Required {
					out[i].OpenRequired++
				} else {
					out[i].OpenOptional++
				}
			}
		}
		return trows.Err()
	})
	return out, err
}

// CompleteOffboardTask marks one step done.
func (s *Service) CompleteOffboardTask(ctx context.Context, taskID, note string) error {
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update offboarding_tasks
			set status='done', completed_at=now(), completed_by=nullif($2,'')::uuid, note=nullif($3,'')
			where id=$1 and tenant_id=$4 and status='pending'`,
			taskID, httpx.UserID(ctx), note, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("task not found or already closed")
		}
		// A case with any progress moves to in_progress.
		_, err = tx.Exec(ctx, `update offboarding_cases c set status='in_progress'
			where c.tenant_id=$1 and c.status='planned'
			  and exists (select 1 from offboarding_tasks t where t.case_id=c.id and t.status<>'pending')`,
			httpx.TenantID(ctx))
		return err
	})
}

// WaiveOffboardTask closes a step without doing it. A required step can
// only be waived with a written reason, and the reason is kept.
func (s *Service) WaiveOffboardTask(ctx context.Context, taskID, reason string) error {
	if len(reason) < 5 {
		return httpx.BadRequest("a reason of at least 5 characters is required to waive a step")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update offboarding_tasks
			set status='waived', completed_at=now(), completed_by=nullif($2,'')::uuid, note=$3
			where id=$1 and tenant_id=$4 and status='pending'`,
			taskID, httpx.UserID(ctx), reason, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("task not found or already closed")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "offboarding.waive", "offboarding_task", taskID, nil,
			map[string]any{"reason": reason})
	})
}

// CompleteOffboarding closes the exit. It refuses while a required step
// is open, then ends contracts, closes employments and sets the end date.
func (s *Service) CompleteOffboarding(ctx context.Context, caseID string) (OffboardCase, error) {
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var employeeID, lastDay, status, reason string
		if err := tx.QueryRow(ctx, `select employee_id::text, last_working_day::text, status, coalesce(reason,'')
			from offboarding_cases where id=$1 and tenant_id=$2`,
			caseID, httpx.TenantID(ctx)).Scan(&employeeID, &lastDay, &status, &reason); err != nil {
			if err == pgx.ErrNoRows {
				return httpx.NotFound("exit plan not found")
			}
			return err
		}
		if status == "completed" {
			return httpx.BadRequest("this exit is already complete")
		}
		if status == "cancelled" {
			return httpx.BadRequest("this exit was cancelled")
		}
		var open int
		if err := tx.QueryRow(ctx, `select count(*) from offboarding_tasks
			where tenant_id=$1 and case_id=$2 and status='pending' and required`,
			httpx.TenantID(ctx), caseID).Scan(&open); err != nil {
			return err
		}
		if open > 0 {
			return httpx.BadRequest(fmt.Sprintf("%d required step(s) are still open. Finish or waive them first.", open))
		}
		// End active contracts on the last working day.
		endedReason := reason
		if endedReason == "" {
			endedReason = "offboarding"
		}
		if _, err := tx.Exec(ctx, `update contracts set status='terminated', end_date=$2::date, ended_reason=$4
			where tenant_id=$1 and employee_id=$3 and status='active'`,
			httpx.TenantID(ctx), lastDay, employeeID, endedReason); err != nil {
			return err
		}
		_, _ = tx.Exec(ctx, `update employees set separation_reason=$2, termination_reason=$2 where tenant_id=$1 and id=$3::uuid`, httpx.TenantID(ctx), endedReason, employeeID)
		_, _ = tx.Exec(ctx, `update employments set separation_reason=$2, termination_reason=$2 where tenant_id=$1 and employee_id=$3::uuid`, httpx.TenantID(ctx), endedReason, employeeID)
		// Close employments that are still open.
		if _, err := tx.Exec(ctx, `update employments set effective_to=$2::date, status='ended'
			where tenant_id=$1 and employee_id=$3 and (effective_to is null or effective_to > $2::date)`,
			httpx.TenantID(ctx), lastDay, employeeID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update employees set end_date=$2::date, status='terminated'
			where tenant_id=$1 and id=$3`, httpx.TenantID(ctx), lastDay, employeeID); err != nil {
			return err
		}
		// Revoke login access for linked users on separation.
		if _, err := tx.Exec(ctx, `delete from memberships where tenant_id=$1 and employee_id=$2::uuid`,
			httpx.TenantID(ctx), employeeID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update offboarding_cases
			set status='completed', completed_at=now(), completed_by=nullif($2,'')::uuid
			where id=$1 and tenant_id=$3`,
			caseID, httpx.UserID(ctx), httpx.TenantID(ctx)); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "offboarding.complete", "employee", employeeID, nil,
			map[string]any{"case_id": caseID, "last_working_day": lastDay})
	})
	if err != nil {
		return OffboardCase{}, err
	}
	return s.GetOffboardingCase(ctx, caseID)
}

// CancelOffboarding stops a plan. The person stays employed.
func (s *Service) CancelOffboarding(ctx context.Context, caseID, reason string) error {
	if len(reason) < 5 {
		return httpx.BadRequest("a reason of at least 5 characters is required to cancel an exit plan")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update offboarding_cases set status='cancelled', cancel_reason=$2
			where id=$1 and tenant_id=$3 and status in ('planned','in_progress')`,
			caseID, reason, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("exit plan not found or already closed")
		}
		if _, err := tx.Exec(ctx, `update offboarding_tasks set status='waived', note='case cancelled', completed_at=now()
			where tenant_id=$1 and case_id=$2::uuid and status='pending'`, httpx.TenantID(ctx), caseID); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "offboarding.cancel", "offboarding_case", caseID, nil,
			map[string]any{"reason": reason})
	})
}

// CertificateOfService returns a plain text certificate built from stored
// data only. It refuses when the person has not left yet.
func (s *Service) CertificateOfService(ctx context.Context, employeeID string) (string, error) {
	var name, company, jobTitle, start, end, status string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			select e.first_name || ' ' || e.last_name,
			       coalesce(t.name,''),
			       coalesce(nullif(e.job_title,''), 'employee'),
			       coalesce(e.start_date::text,''),
			       coalesce(e.end_date::text,''),
			       e.status
			from employees e
			left join tenants t on t.id=e.tenant_id
			where e.id=$1 and e.tenant_id=$2`,
			employeeID, httpx.TenantID(ctx)).Scan(&name, &company, &jobTitle, &start, &end, &status)
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", httpx.NotFound("employee not found")
		}
		return "", err
	}
	if status != "terminated" || end == "" {
		return "", httpx.BadRequest("the certificate is issued after the person leaves. Complete the exit first.")
	}
	return fmt.Sprintf(`CERTIFICATE OF SERVICE

This is to certify that %s was employed by %s as %s
from %s to %s.

During this period the person served in the role stated above.
This certificate is issued at the request of the person, on %s.

Signed: ______________________
Position: ____________________
%s`, name, company, jobTitle, start, end, time.Now().UTC().Format("2 January 2006"), company), nil
}
