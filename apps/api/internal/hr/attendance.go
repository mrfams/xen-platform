package hr

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
)

// AttendanceCorrectionView is a request to fix one day of time.
type AttendanceCorrectionView struct {
	ID           string `json:"id"`
	EmployeeID   string `json:"employee_id"`
	EmployeeName string `json:"employee_name,omitempty"`
	WorkDate     string `json:"work_date"`
	Kind         string `json:"kind"`
	Hours        string `json:"hours"`
	Reason       string `json:"reason,omitempty"`
	Status       string `json:"status"`
	RequestedBy  string `json:"requested_by,omitempty"`
	DecidedBy    string `json:"decided_by,omitempty"`
	DecidedAt    string `json:"decided_at,omitempty"`
	CreatedAt    string `json:"created_at,omitempty"`
}

// CreateAttendanceCorrection files a correction request. A manager approves
// or rejects it; approval writes the corrected time entry.
func (s *Service) CreateAttendanceCorrection(ctx context.Context, employeeID, workDate, kind, hours, reason string) (AttendanceCorrectionView, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return AttendanceCorrectionView{}, err
	}
	if err := noAgent(ctx); err != nil {
		return AttendanceCorrectionView{}, err
	}
	employeeID = strings.TrimSpace(employeeID)
	workDate = strings.TrimSpace(workDate)
	kind = strings.TrimSpace(kind)
	if kind == "" {
		kind = "regular"
	}
	if employeeID == "" {
		return AttendanceCorrectionView{}, httpx.BadRequest("employee_id required")
	}
	if _, err := time.Parse("2006-01-02", workDate); err != nil {
		return AttendanceCorrectionView{}, httpx.BadRequest("work_date must look like 2026-01-01")
	}
	h, err := strconv.ParseFloat(strings.TrimSpace(hours), 64)
	if err != nil || h <= 0 || h > 24 {
		return AttendanceCorrectionView{}, httpx.BadRequest("hours must be between 0 and 24")
	}
	reason = strings.TrimSpace(reason)
	if len(reason) < 3 {
		return AttendanceCorrectionView{}, httpx.BadRequest("write a short reason for the correction")
	}
	var uid any
	if u := httpx.UserID(ctx); u != "" {
		uid = u
	}
	v := AttendanceCorrectionView{EmployeeID: employeeID, WorkDate: workDate, Kind: kind, Hours: hours, Reason: reason, Status: "pending"}
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		if qerr := tx.QueryRow(ctx, `
			insert into attendance_corrections (tenant_id, employee_id, work_date, kind, hours, reason, requested_by)
			values ($1,$2::uuid,$3::date,$4,$5::numeric,$6,$7::uuid)
			returning id::text, status, created_at::text`,
			httpx.TenantID(ctx), employeeID, workDate, kind, hours, reason, uid).Scan(&v.ID, &v.Status, &v.CreatedAt); qerr != nil {
			if strings.Contains(qerr.Error(), "violates foreign key") || strings.Contains(qerr.Error(), "invalid input syntax") {
				return httpx.NotFound("employee not found")
			}
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "attendance_correction.create", "attendance_correction", v.ID, nil,
			map[string]any{"employee_id": employeeID, "work_date": workDate, "kind": kind, "hours": hours})
	})
	return v, err
}

// ListAttendanceCorrections returns correction requests, newest first.
func (s *Service) ListAttendanceCorrections(ctx context.Context, employeeID, status string) ([]AttendanceCorrectionView, error) {
	out := []AttendanceCorrectionView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select c.id::text, c.employee_id::text, coalesce(e.first_name || ' ' || e.last_name, ''),
			  c.work_date::text, c.kind, c.hours::text, coalesce(c.reason, ''), c.status,
			  coalesce(c.requested_by::text, ''), coalesce(c.decided_by::text, ''), coalesce(c.decided_at::text, ''), c.created_at::text
			from attendance_corrections c
			left join employees e on e.id = c.employee_id and e.tenant_id = c.tenant_id
			where c.tenant_id=$1 and ($2='' or c.employee_id=$2::uuid) and ($3='' or c.status=$3)
			order by c.created_at desc limit 200`, httpx.TenantID(ctx), employeeID, status)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v AttendanceCorrectionView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.EmployeeName, &v.WorkDate, &v.Kind, &v.Hours,
				&v.Reason, &v.Status, &v.RequestedBy, &v.DecidedBy, &v.DecidedAt, &v.CreatedAt); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// DecideAttendanceCorrection approves or rejects a pending correction.
// Approval upserts the affected time entry so payroll reads the corrected
// hours. The person who requested it cannot decide it.
func (s *Service) DecideAttendanceCorrection(ctx context.Context, id string, approve bool) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if err := noAgent(ctx); err != nil {
		return err
	}
	status := "rejected"
	if approve {
		status = "approved"
	}
	var uid any
	if u := httpx.UserID(ctx); u != "" {
		uid = u
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var cur, employeeID, workDate, kind, hours, requestedBy string
		qerr := tx.QueryRow(ctx, `
			select status, employee_id::text, work_date::text, kind, hours::text, coalesce(requested_by::text, '')
			from attendance_corrections where id=$1::uuid and tenant_id=$2`, id, httpx.TenantID(ctx)).
			Scan(&cur, &employeeID, &workDate, &kind, &hours, &requestedBy)
		if qerr != nil {
			if qerr == pgx.ErrNoRows || strings.Contains(qerr.Error(), "invalid input syntax") {
				return httpx.NotFound("attendance correction not found")
			}
			return qerr
		}
		if cur != "pending" {
			return httpx.Conflict("attendance correction is already " + cur)
		}
		if requestedBy != "" && requestedBy == httpx.UserID(ctx) {
			return httpx.BadRequest("the person who asked for this correction cannot approve it. Another manager must decide.")
		}
		if approve {
			if _, err := tx.Exec(ctx, `
				insert into time_entries (tenant_id, employee_id, work_date, hours, kind, note, status, approved_by, approved_at)
				values ($1,$2::uuid,$3::date,$4::numeric,$5,$6,'approved',$7::uuid,now())
				on conflict (tenant_id, employee_id, work_date, kind)
				do update set hours=excluded.hours, status='approved', approved_by=excluded.approved_by,
				  approved_at=now(), note=excluded.note`,
				httpx.TenantID(ctx), employeeID, workDate, hours, kind, "corr:"+id, uid); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `
			update attendance_corrections set status=$2, decided_by=$3::uuid, decided_at=now()
			where id=$1::uuid and tenant_id=$4`,
			id, status, uid, httpx.TenantID(ctx)); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "attendance_correction.decide", "attendance_correction", id, nil,
			map[string]any{"status": status, "employee_id": employeeID, "work_date": workDate})
	})
}
