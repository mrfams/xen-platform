package hr

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// Timesheets.
//
// The timesheet is the control in front of pay. It shows what payroll
// will use, it can be corrected, and it must be approved by a second
// person before approved time entries are written. Payroll then reads
// those entries through its existing query. There is one path to pay.

type TimeRule struct {
	Code                 string `json:"code"`
	Name                 string `json:"name"`
	OvertimeDaily        int    `json:"overtime_after_daily_hundredths"`
	OvertimeWeekly       int    `json:"overtime_after_weekly_hundredths"`
	RoundToMinutes       int    `json:"round_to_minutes"`
	Active               bool   `json:"active"`
	Note                 string `json:"note"`
}

type TimesheetLine struct {
	ID              string `json:"id"`
	WorkDate        string `json:"work_date"`
	Kind            string `json:"kind"`
	HoursHundredths int    `json:"hours_hundredths"`
	Source          string `json:"source"`
	Note            string `json:"note"`
}

type TimesheetView struct {
	ID                 string          `json:"id"`
	EmployeeID         string          `json:"employee_id"`
	EmployeeName       string          `json:"employee_name"`
	PeriodStart        string          `json:"period_start"`
	PeriodEnd          string          `json:"period_end"`
	Status             string          `json:"status"`
	RegularHundredths  int             `json:"regular_hundredths"`
	OvertimeHundredths int             `json:"overtime_hundredths"`
	OtherHundredths    int             `json:"other_hundredths"`
	AbsenceDays        int             `json:"absence_days"`
	WorkedMinutes      int             `json:"worked_minutes"`
	SourceHash         string          `json:"source_hash"`
	RejectedReason     string          `json:"rejected_reason"`
	PayRunID           string          `json:"pay_run_id"`
	SubmittedBy        string          `json:"submitted_by"`
	Lines              []TimesheetLine `json:"lines"`
}

func (s *Service) UpsertTimeRule(ctx context.Context, r TimeRule) error {
	if r.Code == "" || r.Name == "" {
		return httpx.BadRequest("code and name are required")
	}
	if r.OvertimeDaily < 0 || r.OvertimeWeekly < 0 {
		return httpx.BadRequest("overtime thresholds cannot be negative")
	}
	if r.RoundToMinutes < 1 {
		r.RoundToMinutes = 1
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `insert into hr_time_rules
			(tenant_id, code, name, overtime_after_daily_hundredths, overtime_after_weekly_hundredths, round_to_minutes, active, note)
			values ($1,$2,$3,$4,$5,$6,$7,nullif($8,''))
			on conflict (tenant_id, code) do update set
			  name=excluded.name,
			  overtime_after_daily_hundredths=excluded.overtime_after_daily_hundredths,
			  overtime_after_weekly_hundredths=excluded.overtime_after_weekly_hundredths,
			  round_to_minutes=excluded.round_to_minutes,
			  active=excluded.active, note=excluded.note`,
			httpx.TenantID(ctx), r.Code, r.Name, r.OvertimeDaily, r.OvertimeWeekly, r.RoundToMinutes, r.Active, r.Note)
		return err
	})
}

func (s *Service) ListTimeRules(ctx context.Context) ([]TimeRule, error) {
	out := []TimeRule{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select code, name, overtime_after_daily_hundredths,
			overtime_after_weekly_hundredths, round_to_minutes, active, coalesce(note,'')
			from hr_time_rules where tenant_id=$1 order by code`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var r TimeRule
			if err := rows.Scan(&r.Code, &r.Name, &r.OvertimeDaily, &r.OvertimeWeekly,
				&r.RoundToMinutes, &r.Active, &r.Note); err != nil {
				return err
			}
			out = append(out, r)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) defaultTimeRule(ctx context.Context, tx pgx.Tx) (TimeRule, error) {
	var r TimeRule
	err := tx.QueryRow(ctx, `select code, name, overtime_after_daily_hundredths,
		overtime_after_weekly_hundredths, round_to_minutes, active, coalesce(note,'')
		from hr_time_rules where tenant_id=$1 and active order by code limit 1`, httpx.TenantID(ctx)).
		Scan(&r.Code, &r.Name, &r.OvertimeDaily, &r.OvertimeWeekly, &r.RoundToMinutes, &r.Active, &r.Note)
	if err == pgx.ErrNoRows {
		// No employer rule set: no automatic overtime split. The
		// employer decides, not the code.
		return TimeRule{RoundToMinutes: 1}, nil
	}
	return r, err
}

func parseHoursHundredths(s string) int {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return int(f*100 + 0.5)
}

// BuildTimesheet creates or rebuilds a draft timesheet from the data in
// the period. Priority matches payroll: approved time entries win, then
// clock punches, then the roster.
func (s *Service) BuildTimesheet(ctx context.Context, employeeID, periodStart, periodEnd string) (TimesheetView, error) {
	if employeeID == "" {
		return TimesheetView{}, httpx.BadRequest("employee_id is required")
	}
	ps, err1 := time.Parse("2006-01-02", periodStart)
	pe, err2 := time.Parse("2006-01-02", periodEnd)
	if err1 != nil || err2 != nil {
		return TimesheetView{}, httpx.BadRequest("period dates must look like 2026-01-01")
	}
	if pe.Before(ps) {
		return TimesheetView{}, httpx.BadRequest("period end is before period start")
	}
	if pe.Sub(ps) > 366*24*time.Hour {
		return TimesheetView{}, httpx.BadRequest("a timesheet period cannot be longer than a year")
	}

	var sheetID string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var status string
		if err := tx.QueryRow(ctx, `select status from employees where id=$1 and tenant_id=$2`,
			employeeID, httpx.TenantID(ctx)).Scan(&status); err != nil {
			if err == pgx.ErrNoRows {
				return httpx.NotFound("employee not found")
			}
			return err
		}
		var existing, existingStatus string
		_ = tx.QueryRow(ctx, `select id::text, status from timesheets
			where tenant_id=$1 and employee_id=$2 and period_start=$3::date and period_end=$4::date`,
			httpx.TenantID(ctx), employeeID, periodStart, periodEnd).Scan(&existing, &existingStatus)
		if existing != "" {
			switch existingStatus {
			case "approved", "locked":
				return httpx.BadRequest("this timesheet is already approved. Reopen it before a rebuild.")
			case "submitted":
				return httpx.BadRequest("this timesheet is waiting for approval. Reject it before a rebuild.")
			}
			sheetID = existing
			if _, err := tx.Exec(ctx, `delete from timesheet_lines where timesheet_id=$1 and tenant_id=$2`,
				sheetID, httpx.TenantID(ctx)); err != nil {
				return err
			}
		} else {
			if err := tx.QueryRow(ctx, `insert into timesheets (tenant_id, employee_id, period_start, period_end, status)
				values ($1,$2,$3::date,$4::date,'draft') returning id::text`,
				httpx.TenantID(ctx), employeeID, periodStart, periodEnd).Scan(&sheetID); err != nil {
				return err
			}
		}

		rule, err := s.defaultTimeRule(ctx, tx)
		if err != nil {
			return err
		}
		var snapDaily, snapWeekly *int
		_ = tx.QueryRow(ctx, `select rule_daily_snapshot, rule_weekly_snapshot from timesheets where id=$1 and tenant_id=$2`,
			sheetID, httpx.TenantID(ctx)).Scan(&snapDaily, &snapWeekly)
		if existing != "" && snapDaily != nil {
			rule.OvertimeDaily = *snapDaily
			if snapWeekly != nil {
				rule.OvertimeWeekly = *snapWeekly
			}
		} else {
			if _, err := tx.Exec(ctx, `update timesheets set rule_daily_snapshot=$2, rule_weekly_snapshot=$3
				where id=$1 and tenant_id=$4`, sheetID, rule.OvertimeDaily, rule.OvertimeWeekly, httpx.TenantID(ctx)); err != nil {
				return err
			}
		}

		// Approved time entries by day and kind.
		type key struct{ day, kind string }
		te := map[key]int{}
		sh := map[key]int{}
		punches := map[string]int64{}
		leaveDates := map[string]bool{}

		rows, err := tx.Query(ctx, `select work_date::text, kind, sum(hours)::text from time_entries
			where tenant_id=$1 and employee_id=$2 and status='approved'
			  and work_date between $3::date and $4::date
			group by 1,2`, httpx.TenantID(ctx), employeeID, periodStart, periodEnd)
		if err != nil {
			return err
		}
		for rows.Next() {
			var d, k, h string
			if err := rows.Scan(&d, &k, &h); err != nil {
				rows.Close()
				return err
			}
			te[key{d, k}] += parseHoursHundredths(h)
		}
		rows.Close()

		rows, err = tx.Query(ctx, `select work_date::text, kind, sum(hours)::text from shifts
			where tenant_id=$1 and employee_id=$2 and work_date between $3::date and $4::date
			group by 1,2`, httpx.TenantID(ctx), employeeID, periodStart, periodEnd)
		if err != nil {
			return err
		}
		for rows.Next() {
			var d, k, h string
			if err := rows.Scan(&d, &k, &h); err != nil {
				rows.Close()
				return err
			}
			sh[key{d, k}] += parseHoursHundredths(h)
		}
		rows.Close()

		rows, err = tx.Query(ctx, `select punch_in::date::text, coalesce(sum(work_minutes),0)
			from clock_punches where tenant_id=$1 and employee_id=$2
			  and punch_in::date between $3::date and $4::date
			group by 1`, httpx.TenantID(ctx), employeeID, periodStart, periodEnd)
		if err != nil {
			return err
		}
		for rows.Next() {
			var d string
			var m int64
			if err := rows.Scan(&d, &m); err != nil {
				rows.Close()
				return err
			}
			punches[d] += m
		}
		rows.Close()

		rows, err = tx.Query(ctx, `select start_date::text, end_date::text from leave_requests
			where tenant_id=$1 and employee_id=$2 and status='approved'
			  and start_date <= $4::date and end_date >= $3::date`,
			httpx.TenantID(ctx), employeeID, periodStart, periodEnd)
		if err != nil {
			return err
		}
		for rows.Next() {
			var a, b string
			if err := rows.Scan(&a, &b); err != nil {
				rows.Close()
				return err
			}
			d1, e1 := time.Parse("2006-01-02", a)
			d2, e2 := time.Parse("2006-01-02", b)
			if e1 != nil || e2 != nil {
				continue
			}
			for d := d1; !d.After(d2); d = d.AddDate(0, 0, 1) {
				if d.Before(ps) || d.After(pe) {
					continue
				}
				leaveDates[d.Format("2006-01-02")] = true
			}
		}
		rows.Close()

		// One row per day, in payroll's order of precedence.
		var regular, overtime, other, absence, worked int
		days := int(pe.Sub(ps).Hours()/24) + 1
		for i := 0; i < days; i++ {
			day := ps.AddDate(0, 0, i).Format("2006-01-02")
			dayRegular := 0
			wrote := false
			var kinds []string
			for k := range te {
				if k.day == day {
					kinds = append(kinds, k.kind)
				}
			}
			sort.Strings(kinds)
			for _, k := range kinds {
				h := te[key{day, k}]
				if h <= 0 {
					continue
				}
				if err := insertLine(ctx, tx, sheetID, day, k, h, "time_entry", ""); err != nil {
					return err
				}
				switch k {
				case "regular":
					regular += h
					dayRegular += h
				case "overtime":
					overtime += h
				default:
					other += h
				}
				wrote = true
			}
			if !wrote {
				if m := punches[day]; m > 0 {
					// Minutes to hundredths of an hour, rounded to the nearest.
					h := int((m*100 + 30) / 60)
					if h > 0 {
						worked += int(m)
						reg, ot := splitOvertime(h, dayRegular, rule)
						if reg > 0 {
							if err := insertLine(ctx, tx, sheetID, day, "regular", reg, "clock", ""); err != nil {
								return err
							}
							regular += reg
						}
						if ot > 0 {
							if err := insertLine(ctx, tx, sheetID, day, "overtime", ot, "clock", ""); err != nil {
								return err
							}
							overtime += ot
						}
						wrote = true
					}
				}
			}
			if !wrote {
				var skeys []string
				for k := range sh {
					if k.day == day {
						skeys = append(skeys, k.kind)
					}
				}
				sort.Strings(skeys)
				for _, k := range skeys {
					h := sh[key{day, k}]
					if h <= 0 {
						continue
					}
					if err := insertLine(ctx, tx, sheetID, day, k, h, "shift", ""); err != nil {
						return err
					}
					switch k {
					case "regular":
						regular += h
					case "overtime":
						overtime += h
					default:
						other += h
					}
				}
			}
			if leaveDates[day] {
				if err := insertLine(ctx, tx, sheetID, day, "absence", 0, "leave", "approved leave"); err != nil {
					return err
				}
				absence++
			}
		}

		if rule.OvertimeWeekly > 0 {
			workedTotal := regular + overtime
			extra := workedTotal - rule.OvertimeWeekly - overtime
			if extra > 0 {
				rows, rerr := tx.Query(ctx, `select id::text, hours_hundredths from timesheet_lines
					where timesheet_id=$1 and tenant_id=$2 and kind='regular'
					order by work_date desc for update`, sheetID, httpx.TenantID(ctx))
				if rerr != nil {
					return rerr
				}
				type lineRow struct {
					id string
					h  int
				}
				var lines []lineRow
				for rows.Next() {
					var l lineRow
					if err := rows.Scan(&l.id, &l.h); err != nil {
						rows.Close()
						return err
					}
					lines = append(lines, l)
				}
				rows.Close()
				for _, l := range lines {
					if extra <= 0 {
						break
					}
					if l.h <= extra {
						if _, err := tx.Exec(ctx, `update timesheet_lines set kind='overtime' where id=$1 and tenant_id=$2`, l.id, httpx.TenantID(ctx)); err != nil {
							return err
						}
						extra -= l.h
						regular -= l.h
						overtime += l.h
					} else {
						if _, err := tx.Exec(ctx, `update timesheet_lines set hours_hundredths=hours_hundredths-$2 where id=$1 and tenant_id=$3`, l.id, extra, httpx.TenantID(ctx)); err != nil {
							return err
						}
						if _, err := tx.Exec(ctx, `insert into timesheet_lines (tenant_id, timesheet_id, work_date, kind, hours_hundredths, source, note)
							select tenant_id, timesheet_id, work_date, 'overtime', $2, source, 'weekly overtime' from timesheet_lines where id=$1 and tenant_id=$3`,
							l.id, extra, httpx.TenantID(ctx)); err != nil {
							return err
						}
						regular -= extra
						overtime += extra
						extra = 0
					}
				}
			}
		}

		_, _ = tx.Exec(ctx, `update timesheet_lines tl set unscheduled=true
			where tl.timesheet_id=$1 and tl.tenant_id=$2 and tl.source='time_entry'
			  and not exists (select 1 from shifts s where s.tenant_id=tl.tenant_id and s.employee_id=$3 and s.work_date=tl.work_date)`,
			sheetID, httpx.TenantID(ctx), employeeID)
		hash := sheetHash(ctx, tx, sheetID)
		_, err = tx.Exec(ctx, `update timesheets set regular_hundredths=$2, overtime_hundredths=$3,
			other_hundredths=$4, absence_days=$5, worked_minutes=$6, source_hash=$7
			where id=$1 and tenant_id=$8`,
			sheetID, regular, overtime, other, absence, worked, hash, httpx.TenantID(ctx))
		return err
	})
	if err != nil {
		return TimesheetView{}, err
	}
	return s.GetTimesheet(ctx, sheetID)
}

// splitOvertime uses the employer's daily threshold. A threshold of 0
// means the employer has not asked for an automatic split.
func splitOvertime(hours, alreadyToday int, rule TimeRule) (int, int) {
	if rule.OvertimeDaily <= 0 {
		return hours, 0
	}
	if alreadyToday >= rule.OvertimeDaily {
		return 0, hours
	}
	room := rule.OvertimeDaily - alreadyToday
	if hours <= room {
		return hours, 0
	}
	return room, hours - room
}

func insertLine(ctx context.Context, tx pgx.Tx, sheetID, day, kind string, hours int, source, note string) error {
	_, err := tx.Exec(ctx, `insert into timesheet_lines
		(tenant_id, timesheet_id, work_date, kind, hours_hundredths, source, note)
		values ($1,$2,$3::date,$4,$5,$6,nullif($7,''))
		on conflict (timesheet_id, work_date, kind, source) do update set hours_hundredths=excluded.hours_hundredths`,
		httpx.TenantID(ctx), sheetID, day, kind, hours, source, note)
	return err
}

func sheetHash(ctx context.Context, tx pgx.Tx, sheetID string) string {
	rows, err := tx.Query(ctx, `select work_date::text, kind, hours_hundredths, source from timesheet_lines
		where timesheet_id=$1 order by work_date, kind, source`, sheetID)
	if err != nil {
		return ""
	}
	defer rows.Close()
	h := sha256.New()
	for rows.Next() {
		var d, k, src string
		var hrs int
		if err := rows.Scan(&d, &k, &hrs, &src); err != nil {
			return ""
		}
		fmt.Fprintf(h, "%s|%s|%d|%s\n", d, k, hrs, src)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (s *Service) ListTimesheets(ctx context.Context, employeeID, status string) ([]TimesheetView, error) {
	out := []TimesheetView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select t.id, t.employee_id,
			coalesce(e.first_name || ' ' || e.last_name,''), t.period_start::text, t.period_end::text, t.status,
			t.regular_hundredths, t.overtime_hundredths, t.other_hundredths, t.absence_days, t.worked_minutes,
			t.source_hash, coalesce(t.rejected_reason,''), coalesce(t.pay_run_id::text,''), coalesce(t.submitted_by::text,'')
			from timesheets t left join employees e on e.id=t.employee_id and e.tenant_id=t.tenant_id
			where t.tenant_id=$1 and ($2='' or t.employee_id=$2::uuid) and ($3='' or t.status=$3)
			order by t.period_start desc, e.last_name limit 500`, httpx.TenantID(ctx), employeeID, status)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v TimesheetView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.EmployeeName, &v.PeriodStart, &v.PeriodEnd, &v.Status,
				&v.RegularHundredths, &v.OvertimeHundredths, &v.OtherHundredths, &v.AbsenceDays, &v.WorkedMinutes,
				&v.SourceHash, &v.RejectedReason, &v.PayRunID, &v.SubmittedBy); err != nil {
				return err
			}
			v.Lines = []TimesheetLine{}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) GetTimesheet(ctx context.Context, id string) (TimesheetView, error) {
	list, err := s.ListTimesheets(ctx, "", "")
	if err != nil {
		return TimesheetView{}, err
	}
	var found *TimesheetView
	for i := range list {
		if list[i].ID == id {
			found = &list[i]
			break
		}
	}
	if found == nil {
		return TimesheetView{}, httpx.NotFound("timesheet not found")
	}
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id, work_date::text, kind, hours_hundredths, source, coalesce(note,'')
			from timesheet_lines where tenant_id=$1 and timesheet_id=$2
			order by work_date, kind`, httpx.TenantID(ctx), id)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var l TimesheetLine
			if err := rows.Scan(&l.ID, &l.WorkDate, &l.Kind, &l.HoursHundredths, &l.Source, &l.Note); err != nil {
				return err
			}
			found.Lines = append(found.Lines, l)
		}
		return rows.Err()
	})
	if err != nil {
		return TimesheetView{}, err
	}
	return *found, nil
}

func (s *Service) editableTimesheet(ctx context.Context, tx pgx.Tx, id string) (string, error) {
	var status, employeeID string
	if err := tx.QueryRow(ctx, `select status, employee_id::text from timesheets
		where id=$1 and tenant_id=$2`, id, httpx.TenantID(ctx)).Scan(&status, &employeeID); err != nil {
		if err == pgx.ErrNoRows {
			return "", httpx.NotFound("timesheet not found")
		}
		return "", err
	}
	if status != "draft" && status != "rejected" {
		return "", httpx.BadRequest("only a draft or rejected timesheet can be changed. Reopen an approved one.")
	}
	return employeeID, nil
}

// SetLine adds or replaces a manual correction on one day.
func (s *Service) SetLine(ctx context.Context, timesheetID, workDate, kind string, hoursHundredths int, note string) error {
	if hoursHundredths < 0 {
		return httpx.BadRequest("hours cannot be negative")
	}
	if kind == "" {
		kind = "regular"
	}
	if _, err := time.Parse("2006-01-02", workDate); err != nil {
		return httpx.BadRequest("work_date must look like 2026-01-01")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := s.editableTimesheet(ctx, tx, timesheetID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `insert into timesheet_lines
			(tenant_id, timesheet_id, work_date, kind, hours_hundredths, source, note)
			values ($1,$2,$3::date,$4,$5,'manual',nullif($6,''))
			on conflict (timesheet_id, work_date, kind, source) do update
			  set hours_hundredths=excluded.hours_hundredths, note=excluded.note`,
			httpx.TenantID(ctx), timesheetID, workDate, kind, hoursHundredths, note); err != nil {
			return err
		}
		return s.recalcTx(ctx, tx, timesheetID)
	})
}

func (s *Service) DeleteLine(ctx context.Context, lineID string) error {
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var sheetID string
		if err := tx.QueryRow(ctx, `select timesheet_id::text from timesheet_lines
			where id=$1 and tenant_id=$2`, lineID, httpx.TenantID(ctx)).Scan(&sheetID); err != nil {
			return httpx.NotFound("line not found")
		}
		if _, err := s.editableTimesheet(ctx, tx, sheetID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `delete from timesheet_lines where id=$1 and tenant_id=$2`,
			lineID, httpx.TenantID(ctx)); err != nil {
			return err
		}
		return s.recalcTx(ctx, tx, sheetID)
	})
}

func (s *Service) recalcTx(ctx context.Context, tx pgx.Tx, sheetID string) error {
	hash := sheetHash(ctx, tx, sheetID)
	_, err := tx.Exec(ctx, `update timesheets t set
		regular_hundredths = coalesce((select sum(hours_hundredths) from timesheet_lines where timesheet_id=t.id and kind='regular'),0),
		overtime_hundredths = coalesce((select sum(hours_hundredths) from timesheet_lines where timesheet_id=t.id and kind='overtime'),0),
		other_hundredths = coalesce((select sum(hours_hundredths) from timesheet_lines where timesheet_id=t.id and kind not in ('regular','overtime','absence')),0),
		absence_days = coalesce((select count(*) from timesheet_lines where timesheet_id=t.id and kind='absence'),0),
		source_hash=$2
		where t.id=$1 and t.tenant_id=$3`, sheetID, hash, httpx.TenantID(ctx))
	return err
}

// Submit moves a draft to the approval queue.
func (s *Service) SubmitTimesheet(ctx context.Context, id string) error {
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var status string
		var total int
		if err := tx.QueryRow(ctx, `select status, regular_hundredths+overtime_hundredths+other_hundredths
			from timesheets where id=$1 and tenant_id=$2`, id, httpx.TenantID(ctx)).Scan(&status, &total); err != nil {
			return httpx.NotFound("timesheet not found")
		}
		if status != "draft" && status != "rejected" {
			return httpx.BadRequest("only a draft or rejected timesheet can be submitted")
		}
		if total == 0 {
			return httpx.BadRequest("this timesheet has no hours. Add a correction or rebuild it.")
		}
		_, err := tx.Exec(ctx, `update timesheets set status='submitted', submitted_by=nullif($2,'')::uuid,
			submitted_at=now(), rejected_reason=null where id=$1 and tenant_id=$3`,
			id, httpx.UserID(ctx), httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "timesheet.submit", "timesheet", id, nil, map[string]any{"hours_hundredths": total})
	})
}

// ApproveTimesheet approves and writes the approved time entries that
// payroll reads. The person who submitted cannot approve.
func (s *Service) ApproveTimesheet(ctx context.Context, id string) (TimesheetView, error) {
	if httpx.ActorType(ctx) == "agent" {
		return TimesheetView{}, httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var status, employeeID, submittedBy, periodStart, periodEnd string
		if err := tx.QueryRow(ctx, `select status, employee_id::text, coalesce(submitted_by::text,''),
			period_start::text, period_end::text from timesheets where id=$1 and tenant_id=$2`,
			id, httpx.TenantID(ctx)).Scan(&status, &employeeID, &submittedBy, &periodStart, &periodEnd); err != nil {
			if err == pgx.ErrNoRows {
				return httpx.NotFound("timesheet not found")
			}
			return err
		}
		if status == "approved" || status == "locked" {
			return httpx.BadRequest("this timesheet is already approved")
		}
		if status != "submitted" {
			return httpx.BadRequest("submit the timesheet before approving it")
		}
		if submittedBy != "" && submittedBy == httpx.UserID(ctx) {
			return httpx.BadRequest("the person who submitted this timesheet cannot approve it. Another manager must approve.")
		}

		// Replace the entries this timesheet wrote before. Idempotent.
		marker := "ts:" + id
		if _, err := tx.Exec(ctx, `delete from time_entries where tenant_id=$1 and note=$2`,
			httpx.TenantID(ctx), marker); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `select work_date::text, kind, hours_hundredths from timesheet_lines
			where tenant_id=$1 and timesheet_id=$2 and source in ('clock','manual') and hours_hundredths > 0
			order by work_date, kind`, httpx.TenantID(ctx), id)
		if err != nil {
			return err
		}
		// One time entry per day and kind is enforced by the database, so
		// the lines for a day are added together first.
		type dayKind struct{ day, kind string }
		totals := map[dayKind]int{}
		order := []dayKind{}
		for rows.Next() {
			var day, kind string
			var hours int
			if err := rows.Scan(&day, &kind, &hours); err != nil {
				rows.Close()
				return err
			}
			k := dayKind{day, kind}
			if _, seen := totals[k]; !seen {
				order = append(order, k)
			}
			totals[k] += hours
		}
		rows.Close()
		sort.Slice(order, func(i, j int) bool {
			if order[i].day != order[j].day {
				return order[i].day < order[j].day
			}
			return order[i].kind < order[j].kind
		})
		written := 0
		for _, k := range order {
			hours := totals[k]
			if hours <= 0 {
				continue
			}
			tag, err := tx.Exec(ctx, `insert into time_entries
				(tenant_id, employee_id, work_date, hours, kind, note, status, approved_by, approved_at)
				values ($1,$2,$3::date,$4,$5,$6,'approved',nullif($7,'')::uuid,now())
				on conflict (tenant_id, employee_id, work_date, kind) do nothing`,
				httpx.TenantID(ctx), employeeID, k.day, float64(hours)/100.0, k.kind, marker, httpx.UserID(ctx))
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return httpx.BadRequest("a time entry already exists for " + k.day + " (" + k.kind + "). Remove it, or correct it, then approve again.")
			}
			written++
		}
		toWrite := written
		if _, err := tx.Exec(ctx, `update timesheets set status='approved', approved_by=nullif($2,'')::uuid,
			approved_at=now() where id=$1 and tenant_id=$3`, id, httpx.UserID(ctx), httpx.TenantID(ctx)); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "timesheet.approve", "timesheet", id, nil,
			map[string]any{"employee_id": employeeID, "period_start": periodStart, "period_end": periodEnd,
				"time_entries_written": toWrite})
	})
	if err != nil {
		return TimesheetView{}, err
	}
	return s.GetTimesheet(ctx, id)
}

func (s *Service) RejectTimesheet(ctx context.Context, id, reason string) error {
	if len(reason) < 3 {
		return httpx.BadRequest("write a short reason for the rejection")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update timesheets set status='rejected', rejected_reason=$2
			where id=$1 and tenant_id=$3 and status='submitted'`, id, reason, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.BadRequest("only a submitted timesheet can be rejected")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "timesheet.reject", "timesheet", id, nil, map[string]any{"reason": reason})
	})
}

// LockTimesheet freezes an approved timesheet to a pay run. After this,
// no correction can change what that run paid.
func (s *Service) LockTimesheet(ctx context.Context, id, payRunID string) error {
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update timesheets set status='locked', pay_run_id=nullif($2,'')::uuid
			where id=$1 and tenant_id=$3 and status='approved'`, id, payRunID, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.BadRequest("only an approved timesheet can be locked")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "timesheet.lock", "timesheet", id, nil, map[string]any{"pay_run_id": payRunID})
	})
}

// ReopenTimesheet returns a locked or approved sheet to draft and removes
// the time entries it wrote, so pay is not silently changed.
func (s *Service) ReopenTimesheet(ctx context.Context, id, reason string) error {
	if len(reason) < 5 {
		return httpx.BadRequest("write a reason of at least 5 characters to reopen an approved timesheet")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var status, payRun string
		if err := tx.QueryRow(ctx, `select status, coalesce(pay_run_id::text,'') from timesheets where id=$1 and tenant_id=$2`,
			id, httpx.TenantID(ctx)).Scan(&status, &payRun); err != nil {
			return httpx.NotFound("timesheet not found")
		}
		if status != "approved" && status != "locked" {
			return httpx.BadRequest("only an approved or locked timesheet can be reopened")
		}
		if payRun == "" {
			return httpx.Conflict("timesheet is not linked to a pay run; it cannot be reopened without a payroll adjustment")
		}
		marker := "ts:" + id
		if _, err := tx.Exec(ctx, `delete from time_entries where tenant_id=$1 and note=$2`,
			httpx.TenantID(ctx), marker); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `update timesheets set status='draft', approved_by=null, approved_at=null,
			pay_run_id=null, note=nullif($2,'') where id=$1 and tenant_id=$3`, id, reason, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "timesheet.reopen", "timesheet", id, nil, map[string]any{"reason": reason})
	})
}
