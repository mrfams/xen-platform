package payroll

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
	"xeem/api/internal/outbox"
)

// ---------- Payroll calendar (P4.2) ----------
// One calendar row controls input cut-off and the approval deadline
// for a pay group (or the whole tenant when pay_group_id is empty).
// Dates are computed with the same PeriodForDateDays rules as cycles.

type CalendarInput struct {
	PayGroupID    string `json:"pay_group_id,omitempty"`
	CutoffDays    int    `json:"cutoff_days_before_period_end"`
	ApprovalDays  int    `json:"approval_days_before_pay"`
	ReminderEmail string `json:"reminder_email,omitempty"`
	Active        *bool  `json:"active,omitempty"`
}

type CalendarView struct {
	ID            string `json:"id"`
	PayGroupID    string `json:"pay_group_id,omitempty"`
	GroupCode     string `json:"group_code,omitempty"`
	Frequency     string `json:"frequency,omitempty"`
	CutoffDays    int    `json:"cutoff_days_before_period_end"`
	ApprovalDays  int    `json:"approval_days_before_pay"`
	ReminderEmail string `json:"reminder_email,omitempty"`
	Active        bool   `json:"active"`
	NextCutoff    string `json:"next_cutoff,omitempty"`
	NextApproval  string `json:"next_approval_deadline,omitempty"`
	NextPayDate   string `json:"next_pay_date,omitempty"`
}

// calendarDates computes cut-off, approval deadline and pay date for
// the period that contains `on`. Pure; unit-tested without a database.
func calendarDates(freq, anchor string, customDays int, cutoffBeforeEnd, approvalBeforePay int, on string) (cutoff, approval, payDate string) {
	ps, pe := PeriodForDateDays(freq, anchor, on, customDays)
	if pe == "" {
		return "", "", ""
	}
	cutoff = addDays(pe, -cutoffBeforeEnd)
	payDate = pe
	approval = addDays(payDate, -approvalBeforePay)
	_ = ps
	return cutoff, approval, payDate
}

// validateCalendarInput is the pure guard used by UpsertCalendar.
func validateCalendarInput(in CalendarInput) error {
	if in.CutoffDays < 0 || in.CutoffDays > 28 {
		return httpx.BadRequest("cutoff_days_before_period_end must be between 0 and 28")
	}
	if in.ApprovalDays < 0 || in.ApprovalDays > 28 {
		return httpx.BadRequest("approval_days_before_pay must be between 0 and 28")
	}
	return nil
}

func (s *Service) UpsertCalendar(ctx context.Context, in CalendarInput) (CalendarView, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return CalendarView{}, err
	}
	if httpx.ActorType(ctx) == "agent" {
		return CalendarView{}, httpx.Forbidden("the assistant cannot change pay settings. A person must do it.")
	}
	if err := validateCalendarInput(in); err != nil {
		return CalendarView{}, err
	}
	tenantID := httpx.TenantID(ctx)
	active := true
	if in.Active != nil {
		active = *in.Active
	}
	var out CalendarView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		// Frequency facts from the pay group (empty group = monthly).
		freq, anchor := "monthly", time.Now().UTC().Format("2006-01-02")
		customDays := 0
		groupCode := ""
		if in.PayGroupID != "" {
			qerr := tx.QueryRow(ctx, `select coalesce(frequency,''), coalesce(code,'') from pay_groups where id=$1 and tenant_id=$2`, in.PayGroupID, tenantID).Scan(&freq, &groupCode)
			if qerr != nil {
				return httpx.BadRequest("pay group not found")
			}
			if freq == "" {
				freq = "monthly"
			}
		}
		var id string
		qerr := tx.QueryRow(ctx, `
			insert into payroll_calendars (tenant_id, pay_group_id, cutoff_days_before_period_end, approval_days_before_pay, reminder_email, active)
			values ($1,nullif($2,'')::uuid,$3,$4,$5,$6)
			on conflict do nothing
			returning id`, tenantID, in.PayGroupID, in.CutoffDays, in.ApprovalDays, in.ReminderEmail, active).Scan(&id)
		if qerr != nil {
			// No unique constraint to conflict on: update the tenant/group row instead.
			id = ""
			uerr := tx.QueryRow(ctx, `
				update payroll_calendars set cutoff_days_before_period_end=$3, approval_days_before_pay=$4, reminder_email=$5, active=$6, updated_at=now()
				where tenant_id=$1 and pay_group_id is not distinct from nullif($2,'')::uuid
				returning id`, tenantID, in.PayGroupID, in.CutoffDays, in.ApprovalDays, in.ReminderEmail, active).Scan(&id)
			if uerr != nil {
				return uerr
			}
		}
		out = CalendarView{ID: id, PayGroupID: in.PayGroupID, GroupCode: groupCode, Frequency: freq,
			CutoffDays: in.CutoffDays, ApprovalDays: in.ApprovalDays, ReminderEmail: in.ReminderEmail, Active: active}
		today := time.Now().UTC().Format("2006-01-02")
		out.NextCutoff, out.NextApproval, out.NextPayDate = calendarDates(freq, anchor, customDays, in.CutoffDays, in.ApprovalDays, today)
		if in.ReminderEmail != "" && active {
			// One reminder email per calendar per pay date (outbox idempotency).
			_ = outbox.Enqueue(ctx, tx, tenantID, "email", map[string]any{
				"to":      in.ReminderEmail,
				"subject": "Payroll cut-off coming up",
				"body": "Payroll inputs for the next run close on " + out.NextCutoff +
					". Approval is due by " + out.NextApproval + ". Pay date is " + out.NextPayDate + ".",
			}, "payroll-calendar:"+id+":"+out.NextPayDate)
		}
		return audit.Write(ctx, tx, tenantID, "payroll.calendar.upsert", "payroll_calendar", id, nil,
			map[string]any{"pay_group_id": in.PayGroupID, "cutoff_days": in.CutoffDays, "approval_days": in.ApprovalDays})
	})
	return out, err
}

func (s *Service) ListCalendars(ctx context.Context) ([]CalendarView, error) {
	tenantID := httpx.TenantID(ctx)
	out := []CalendarView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select c.id::text, coalesce(c.pay_group_id::text,''), coalesce(g.code,''), coalesce(g.frequency,'monthly'),
			       c.cutoff_days_before_period_end, c.approval_days_before_pay, c.reminder_email, c.active
			from payroll_calendars c
			left join pay_groups g on g.id=c.pay_group_id and g.tenant_id=c.tenant_id
			where c.tenant_id=$1 order by g.code`, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		today := time.Now().UTC().Format("2006-01-02")
		for rows.Next() {
			var v CalendarView
			if err := rows.Scan(&v.ID, &v.PayGroupID, &v.GroupCode, &v.Frequency, &v.CutoffDays, &v.ApprovalDays, &v.ReminderEmail, &v.Active); err != nil {
				return err
			}
			v.NextCutoff, v.NextApproval, v.NextPayDate = calendarDates(v.Frequency, today, 0, v.CutoffDays, v.ApprovalDays, today)
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// UpcomingDeadlines returns active calendars whose cut-off or approval
// deadline falls within the next `days` days (0 = today only; default 7).
func (s *Service) UpcomingDeadlines(ctx context.Context, days int) ([]CalendarView, error) {
	if days <= 0 {
		days = 7
	}
	all, err := s.ListCalendars(ctx)
	if err != nil {
		return nil, err
	}
	today := time.Now().UTC().Format("2006-01-02")
	until := addDays(today, days)
	var out []CalendarView
	for _, v := range all {
		if !v.Active {
			continue
		}
		if (v.NextCutoff != "" && v.NextCutoff >= today && v.NextCutoff <= until) ||
			(v.NextApproval != "" && v.NextApproval >= today && v.NextApproval <= until) {
			out = append(out, v)
		}
	}
	if out == nil {
		out = []CalendarView{}
	}
	return out, nil
}
