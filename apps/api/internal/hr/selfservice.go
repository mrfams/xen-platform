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

// Self-service endpoints always act on the employee linked to the signed-in
// login. The request body can not pick another employee.

func (s *Service) SelfLeave(ctx context.Context) ([]LeaveView, error) {
	mine, err := s.MyEmployeeID(ctx)
	if err != nil {
		return nil, err
	}
	return s.ListLeave(ctx, mine, "")
}

func (s *Service) SelfRequestLeave(ctx context.Context, kind, start, end string) (string, error) {
	mine, err := s.MyEmployeeID(ctx)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(kind) == "" {
		kind = "pto"
	}
	return s.CreateLeave(ctx, mine, strings.ToLower(strings.TrimSpace(kind)), start, end)
}

func (s *Service) SelfTimeEntries(ctx context.Context, from, to string) ([]TimeEntryView, error) {
	mine, err := s.MyEmployeeID(ctx)
	if err != nil {
		return nil, err
	}
	return s.ListTimeEntries(ctx, mine, from, to)
}

// SelfAddTimeEntry records the signed-in employee's own hours as pending.
// A manager approves it later. Locked timesheets and duplicate date+kind
// are refused.
func (s *Service) SelfAddTimeEntry(ctx context.Context, workDate, kind, hours, note string) error {
	mine, err := s.MyEmployeeID(ctx)
	if err != nil {
		return err
	}
	if hours == "" {
		return httpx.BadRequest("hours required")
	}
	h, perr := strconv.ParseFloat(strings.TrimSpace(hours), 64)
	if perr != nil || h <= 0 || h > 24 {
		return httpx.BadRequest("hours must be a number above 0 and at most 24")
	}
	if _, derr := time.Parse("2006-01-02", workDate); derr != nil {
		return httpx.BadRequest("work_date must look like 2026-01-01")
	}
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind == "" {
		kind = "regular"
	}
	switch kind {
	case "regular", "overtime", "leave", "training", "other":
	default:
		return httpx.BadRequest("kind must be regular, overtime, leave, training or other")
	}
	note = strings.TrimSpace(note)
	if len(note) > 500 {
		return httpx.BadRequest("note is too long")
	}
	tid := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var locked int
		if err := tx.QueryRow(ctx, `select count(*) from timesheets
			where tenant_id=$1 and employee_id=$2 and status='locked'
			  and period_start <= $3::date and period_end >= $3::date`, tid, mine, workDate).Scan(&locked); err != nil {
			return err
		}
		if locked > 0 {
			return httpx.Conflict("this date is locked by an approved timesheet")
		}
		var exists bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from time_entries where tenant_id=$1 and employee_id=$2 and work_date=$3::date and kind=$4)`,
			tid, mine, workDate, kind).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return httpx.Conflict("a time entry already exists for this date and kind")
		}
		if _, err := tx.Exec(ctx, `insert into time_entries (tenant_id, employee_id, work_date, hours, kind, note, status)
			values ($1,$2,$3::date,$4::numeric,$5,nullif($6,''),'pending')`, tid, mine, workDate, hours, kind, note); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "time_entry.self_create", "employee", mine, nil,
			map[string]any{"work_date": workDate, "kind": kind, "hours": hours})
	})
}
