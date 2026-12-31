package hr

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// ---------- Leave types as data ----------

type LeaveTypeView struct {
	ID              string `json:"id"`
	Code            string `json:"code"`
	Name            string `json:"name"`
	PaidBPS         int64  `json:"paid_bps"`
	CountsWorked    bool   `json:"counts_worked"`
	EntHund         int64  `json:"default_ent_hundredths"`
	AccrualPerMonth int64  `json:"accrual_per_month_hundredths"`
	CarryoverCap    int64  `json:"carryover_cap_hundredths"`
}

func (s *Service) UpsertLeaveType(ctx context.Context, code, name string, paidBPS int64, countsWorked bool, entHund, accrualM, carryCap int64) (LeaveTypeView, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	if code == "" || paidBPS < 0 || paidBPS > 10000 {
		return LeaveTypeView{}, httpx.BadRequest("code required and paid_bps must be 0 to 10000")
	}
	cw := 0
	if countsWorked {
		cw = 1
	}
	var v LeaveTypeView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into leave_types (tenant_id, code, name, paid_bps, counts_worked, default_ent_hundredths, accrual_per_month_hundredths, carryover_cap_hundredths)
			values ($1,$2,$3,$4,$5,$6,$7,$8)
			on conflict (tenant_id, code) do update set name=excluded.name, paid_bps=excluded.paid_bps,
			  counts_worked=excluded.counts_worked, default_ent_hundredths=excluded.default_ent_hundredths,
			  accrual_per_month_hundredths=excluded.accrual_per_month_hundredths,
			  carryover_cap_hundredths=excluded.carryover_cap_hundredths
			returning id, code, name, paid_bps, counts_worked=1, default_ent_hundredths, accrual_per_month_hundredths, carryover_cap_hundredths`,
			httpx.TenantID(ctx), code, name, paidBPS, cw, entHund, accrualM, carryCap).
			Scan(&v.ID, &v.Code, &v.Name, &v.PaidBPS, &v.CountsWorked, &v.EntHund, &v.AccrualPerMonth, &v.CarryoverCap)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "leave_type.upsert", "leave_type", v.ID, nil, map[string]any{"code": code, "paid_bps": paidBPS})
	})
	return v, err
}

func (s *Service) ListLeaveTypes(ctx context.Context) ([]LeaveTypeView, error) {
	out := []LeaveTypeView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, code, name, paid_bps, counts_worked=1, default_ent_hundredths, accrual_per_month_hundredths, carryover_cap_hundredths
			from leave_types where tenant_id=$1 order by code`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v LeaveTypeView
			if err := rows.Scan(&v.ID, &v.Code, &v.Name, &v.PaidBPS, &v.CountsWorked, &v.EntHund, &v.AccrualPerMonth, &v.CarryoverCap); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// ---------- Clock punches and late rules ----------

type PunchView struct {
	ID         string `json:"id"`
	EmployeeID string `json:"employee_id"`
	PunchIn    string `json:"punch_in"`
	PunchOut   string `json:"punch_out,omitempty"`
	BreakMin   int64  `json:"break_minutes"`
	WorkMin    int64  `json:"work_minutes"`
	LateMin    int64  `json:"late_minutes"`
}

func parseLocalTime(s string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, httpx.BadRequest("bad time format, use RFC3339")
}

func (s *Service) ClockIn(ctx context.Context, employeeID, at, note string) (PunchView, error) {
	return s.clockIn(ctx, employeeID, at, note, "")
}

// clockIn inserts one punch. A non-empty clientRef makes the call safe to
// retry: the unique index returns the original punch instead of a second
// one, so an offline sync never double-punches.
func (s *Service) clockIn(ctx context.Context, employeeID, at, note, clientRef string) (PunchView, error) {
	clientRef = strings.TrimSpace(clientRef)
	if len(clientRef) > 100 {
		return PunchView{}, httpx.BadRequest("client_ref is too long")
	}
	when, err := parseLocalTime(at)
	if err != nil {
		return PunchView{}, err
	}
	var v PunchView
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		var shiftStart *time.Time
		// Scheduled start from the day shift note hour if present: we
		// accept an explicit shift_start in the note via the punch
		// call itself later; the standard rule uses the first shift
		// template start hour (stored as note hour). Fallback: late
		// minutes are computed against the attendance rule by the
		// caller supplying shift_start_at; here we accept note
		// "shift:HH:MM" as data, else 0 late.
		_ = shiftStart
		late := int64(0)
		if strings.HasPrefix(note, "shift:") {
			parts := strings.SplitN(strings.TrimPrefix(note, "shift:"), ":", 2)
			if len(parts) == 2 {
				var hh, mm int
				if _, serr := fmt.Sscanf(parts[0]+":"+parts[1], "%d:%d", &hh, &mm); serr == nil {
					start := time.Date(when.Year(), when.Month(), when.Day(), hh, mm, 0, 0, time.UTC)
					if when.After(start) {
						late = int64(when.Sub(start).Minutes())
					}
				}
			}
		}
		if clientRef == "" {
			var dup bool
			if derr := tx.QueryRow(ctx, `select exists(select 1 from clock_punches where tenant_id=$1 and employee_id=$2 and punch_in=$3::timestamptz)`, httpx.TenantID(ctx), employeeID, when.Format(time.RFC3339)).Scan(&dup); derr == nil && dup {
				return httpx.Conflict("duplicate punch at the same time")
			}
			var openSameDay bool
			if derr := tx.QueryRow(ctx, `select exists(select 1 from clock_punches where tenant_id=$1 and employee_id=$2 and punch_out is null and punch_in::date=$3::date)`, httpx.TenantID(ctx), employeeID, when.Format("2006-01-02")).Scan(&openSameDay); derr == nil && openSameDay {
				return httpx.Conflict("an open clock-in already exists for this day. Clock out first.")
			}
		}
		var inserted bool
		qerr := tx.QueryRow(ctx, `
			insert into clock_punches (tenant_id, employee_id, punch_in, late_minutes, note, client_ref)
			values ($1,$2,$3::timestamptz,$4,nullif($5,''),nullif($6,''))
			on conflict (tenant_id, employee_id, client_ref) where client_ref is not null
			  do update set client_ref = excluded.client_ref
			returning id, employee_id::text, punch_in::text, coalesce(punch_out::text,''), break_minutes, work_minutes, late_minutes, xmax = 0`,
			httpx.TenantID(ctx), employeeID, when.Format(time.RFC3339), late, note, clientRef).
			Scan(&v.ID, &v.EmployeeID, &v.PunchIn, &v.PunchOut, &v.BreakMin, &v.WorkMin, &v.LateMin, &inserted)
		if qerr != nil {
			return qerr
		}
		if !inserted {
			return nil
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "clock.in", "employee", employeeID, nil, map[string]any{"punch_id": v.ID, "late_minutes": late})
	})
	return v, err
}

func (s *Service) ClockOut(ctx context.Context, punchID, at string, breakMin int64) (PunchView, error) {
	when, err := parseLocalTime(at)
	if err != nil {
		return PunchView{}, err
	}
	var v PunchView
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		var inT time.Time
		qerr := tx.QueryRow(ctx, `select punch_in from clock_punches where id=$1 and tenant_id=$2 for update`,
			punchID, httpx.TenantID(ctx)).Scan(&inT)
		if qerr != nil {
			return httpx.NotFound("punch not found")
		}
		workMin := int64(when.Sub(inT).Minutes()) - breakMin
		if workMin < 0 {
			workMin = 0
		}
		qerr = tx.QueryRow(ctx, `
			update clock_punches set punch_out=$2::timestamptz, break_minutes=$3, work_minutes=$4
			where id=$1 returning id, employee_id::text, punch_in::text, punch_out::text, break_minutes, work_minutes, late_minutes`,
			punchID, when.Format(time.RFC3339), breakMin, workMin).
			Scan(&v.ID, &v.EmployeeID, &v.PunchIn, &v.PunchOut, &v.BreakMin, &v.WorkMin, &v.LateMin)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "clock.out", "employee", v.EmployeeID, nil, map[string]any{"punch_id": punchID, "work_minutes": workMin})
	})
	return v, err
}

func (s *Service) ListPunches(ctx context.Context, employeeID, from, to string) ([]PunchView, error) {
	out := []PunchView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, employee_id::text, punch_in::text, coalesce(punch_out::text,''), break_minutes, work_minutes, late_minutes
			from clock_punches where tenant_id=$1
			  and ($2='' or employee_id=$3::uuid)
			  and ($4='' or punch_in::date >= $4::date) and ($5='' or punch_in::date <= $5::date)
			order by punch_in limit 500`, httpx.TenantID(ctx), employeeID, employeeID, from, to)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v PunchView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.PunchIn, &v.PunchOut, &v.BreakMin, &v.WorkMin, &v.LateMin); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// ---------- Attendance rules as data ----------

type AttendanceRuleView struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	GraceMin  int64  `json:"grace_minutes"`
	DeductBPS int64  `json:"deduct_bps"`
}

func (s *Service) UpsertAttendanceRule(ctx context.Context, code string, graceMin, deductBPS int64) (AttendanceRuleView, error) {
	if code == "" {
		code = "default"
	}
	var v AttendanceRuleView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into attendance_rules (tenant_id, code, grace_minutes, deduct_bps)
			values ($1,$2,$3,$4)
			on conflict (tenant_id, code) do update set grace_minutes=excluded.grace_minutes, deduct_bps=excluded.deduct_bps
			returning id, code, grace_minutes, deduct_bps`,
			httpx.TenantID(ctx), code, graceMin, deductBPS).
			Scan(&v.ID, &v.Code, &v.GraceMin, &v.DeductBPS)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "attendance_rule.upsert", "attendance_rule", v.ID, nil, map[string]any{"code": code})
	})
	return v, err
}

// ---------- Flex balances ----------

type FlexView struct {
	ID         string `json:"id"`
	EmployeeID string `json:"employee_id"`
	EntryDate  string `json:"entry_date"`
	Minutes    int64  `json:"minutes"`
	Source     string `json:"source"`
}

type FlexBalanceView struct {
	EmployeeID string `json:"employee_id"`
	BalanceMin int64  `json:"balance_minutes"`
	Entries    int64  `json:"entries"`
}

func (s *Service) AddFlexEntry(ctx context.Context, employeeID, entryDate string, minutes int64, source string) (FlexView, error) {
	if source == "" {
		source = "time_entry"
	}
	var v FlexView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into flex_entries (tenant_id, employee_id, entry_date, minutes, source)
			values ($1,$2,$3::date,$4,$5)
			returning id, employee_id::text, entry_date::text, minutes, source`,
			httpx.TenantID(ctx), employeeID, entryDate, minutes, source).
			Scan(&v.ID, &v.EmployeeID, &v.EntryDate, &v.Minutes, &v.Source)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "flex.add", "employee", employeeID, nil, map[string]any{"minutes": minutes})
	})
	return v, err
}

func (s *Service) FlexBalance(ctx context.Context, employeeID string) (FlexBalanceView, error) {
	var v FlexBalanceView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		v.EmployeeID = employeeID
		return tx.QueryRow(ctx, `
			select coalesce(sum(minutes),0), count(*) from flex_entries
			where tenant_id=$1 and employee_id=$2`, httpx.TenantID(ctx), employeeID).
			Scan(&v.BalanceMin, &v.Entries)
	})
	return v, err
}

// ---------- Shift templates and rotations ----------

type ShiftTemplateView struct {
	ID    string `json:"id"`
	Code  string `json:"code"`
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Hours string `json:"hours"`
}

func (s *Service) UpsertShiftTemplate(ctx context.Context, code, name, kind, hours string) (ShiftTemplateView, error) {
	if kind == "" {
		kind = "regular"
	}
	var v ShiftTemplateView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into shift_templates (tenant_id, code, name, kind, hours)
			values ($1,$2,$3,$4,$5::numeric)
			on conflict (tenant_id, code) do update set name=excluded.name, kind=excluded.kind, hours=excluded.hours
			returning id, code, name, kind, hours::text`,
			httpx.TenantID(ctx), code, name, kind, hours).
			Scan(&v.ID, &v.Code, &v.Name, &v.Kind, &v.Hours)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "shift_template.upsert", "shift_template", v.ID, nil, map[string]any{"code": code})
	})
	return v, err
}

type RotationResult struct {
	EmployeeID  string `json:"employee_id"`
	ShiftsAdded int64  `json:"shifts_added"`
	FromDate    string `json:"from_date"`
	RepeatDays  int64  `json:"repeat_days"`
}

// PublishRotation writes shifts for one employee from a template,
// repeating every repeat_days from start_date through end_date.
func (s *Service) PublishRotation(ctx context.Context, employeeID, templateCode, startDate, endDate string, repeatDays int64) (RotationResult, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return RotationResult{}, err
	}
	if err := noAgent(ctx); err != nil {
		return RotationResult{}, err
	}
	if repeatDays <= 0 {
		repeatDays = 7
	}
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return RotationResult{}, httpx.BadRequest("bad start_date")
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return RotationResult{}, httpx.BadRequest("bad end_date")
	}
	var res RotationResult
	res.EmployeeID = employeeID
	res.FromDate = startDate
	res.RepeatDays = repeatDays
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		var kind, hours string
		qerr := tx.QueryRow(ctx, `select kind, hours::text from shift_templates where tenant_id=$1 and code=$2`,
			httpx.TenantID(ctx), templateCode).Scan(&kind, &hours)
		if qerr != nil {
			return httpx.NotFound("shift template not found")
		}
		count := int64(0)
		for d := start; !d.After(end); d = d.AddDate(0, 0, int(repeatDays)) {
			ds := d.Format("2006-01-02")
			if _, ierr := tx.Exec(ctx, `
				insert into shifts (tenant_id, employee_id, work_date, hours, kind, note)
				values ($1,$2,$3::date,$4::numeric,$5,'rotation')
				on conflict (tenant_id, employee_id, work_date, kind) do update set hours=excluded.hours`,
				httpx.TenantID(ctx), employeeID, ds, hours, kind); ierr != nil {
				return ierr
			}
			count++
		}
		res.ShiftsAdded = count
		if _, ierr := tx.Exec(ctx, `
			insert into shift_rotations (tenant_id, employee_id, template_id, start_date, repeat_days)
			select $1,$2,t.id,$3::date,$4 from shift_templates t where t.tenant_id=$1 and t.code=$5`,
			httpx.TenantID(ctx), employeeID, startDate, repeatDays, templateCode); ierr != nil {
			return ierr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "rotation.publish", "employee", employeeID, nil, map[string]any{
			"template": templateCode, "shifts_added": count, "from": startDate, "to": endDate, "repeat_days": repeatDays,
		})
	})
	return res, err
}

// CloseLeaveYear closes one leave year. It computes the unused balance,
// limits it by the leave type carryover cap, and writes the next year.
func (s *Service) CloseLeaveYear(ctx context.Context, year int) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if err := noAgent(ctx); err != nil {
		return err
	}
	if year < 2000 || year > 2100 {
		return httpx.BadRequest("year must be between 2000 and 2100")
	}
	tid := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select employee_id::text, kind, ent_hundredths, carryover_hundredths
			from leave_balances where tenant_id=$1 and year=$2`, tid, year)
		if err != nil {
			return err
		}
		type bal struct {
			emp, kind  string
			ent, carry int64
		}
		var list []bal
		for rows.Next() {
			var b bal
			if err := rows.Scan(&b.emp, &b.kind, &b.ent, &b.carry); err != nil {
				rows.Close()
				return err
			}
			list = append(list, b)
		}
		rows.Close()
		for _, b := range list {
			var adj int64
			_ = tx.QueryRow(ctx, `select coalesce(sum(delta_hundredths),0) from leave_adjustments
				where tenant_id=$1 and employee_id=$2 and kind=$3 and year=$4`, tid, b.emp, b.kind, year).Scan(&adj)
			used, _ := leaveUsedInYear(ctx, tx, tid, b.emp, b.kind, year)
			remaining := b.ent + b.carry + adj - used
			if remaining < 0 {
				remaining = 0
			}
			var capH, defaultEnt int64
			_ = tx.QueryRow(ctx, `select coalesce(carryover_cap_hundredths,0), coalesce(default_ent_hundredths,0)
				from leave_types where tenant_id=$1 and code=$2`, tid, b.kind).Scan(&capH, &defaultEnt)
			carried := remaining
			if capH >= 0 && carried > capH {
				carried = capH
			}
			if _, err := tx.Exec(ctx, `insert into leave_balances (tenant_id, employee_id, kind, year, ent_hundredths, carryover_hundredths)
				values ($1,$2,$3,$4,$5,$6)
				on conflict (tenant_id, employee_id, kind, year) do update set
				  ent_hundredths=excluded.ent_hundredths, carryover_hundredths=excluded.carryover_hundredths`,
				tid, b.emp, b.kind, year+1, defaultEnt, carried); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `insert into leave_year_close
				(tenant_id, employee_id, kind, from_year, to_year, remaining_hundredths, carried_hundredths, closed_by)
				values ($1,$2,$3,$4,$5,$6,$7,nullif($8,'')::uuid)`,
				tid, b.emp, b.kind, year, year+1, remaining, carried, httpx.UserID(ctx)); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tid, "leave.year.close", "leave_year", fmt.Sprint(year), nil,
			map[string]any{"year": year, "rows": len(list)})
	})
}

// HolidaysForEntity returns holidays for the country of one legal
// entity (data), so a Gambia entity gets Gambian days and a US entity
// gets US days in the same tenant.
func (s *Service) HolidaysForEntity(ctx context.Context, entityID string, year int) ([]HolidayView, string, error) {
	var country, region string
	out := []HolidayView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select coalesce(country,''), coalesce(region,'') from legal_entities where id=$1 and tenant_id=$2`,
			entityID, httpx.TenantID(ctx)).Scan(&country, &region)
		if qerr != nil {
			return httpx.NotFound("entity not found")
		}
		if year == 0 {
			year = time.Now().UTC().Year()
		}
		rows, rerr := tx.Query(ctx, `
			select id, country, region, name, holiday_date::text, recurring
			from public_holidays
			where tenant_id=$1 and upper(country)=upper($2)
			  and (lower(trim(coalesce(region,'')))='' or upper(trim(region))=upper(trim($4)))
			  and (extract(year from holiday_date)=$3 or recurring)
			order by holiday_date, name limit 500`, httpx.TenantID(ctx), country, year, region)
		if rerr != nil {
			return rerr
		}
		defer rows.Close()
		for rows.Next() {
			var v HolidayView
			if err := rows.Scan(&v.ID, &v.Country, &v.Region, &v.Name, &v.HolidayDate, &v.Recurring); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, country, err
}

// AbsenceReport names long sick cases and frequent short absences.
// Thresholds are query data here (long = 14+ approved sick days in the
// last 90 days; frequent = 3+ separate sick requests in 90 days).
func (s *Service) AbsenceReport(ctx context.Context) ([]map[string]any, error) {
	out := []map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select e.id::text, e.first_name||' '||e.last_name,
			       count(*) as reqs,
			       coalesce(sum(l.end_date - l.start_date + 1),0) as days
			from leave_requests l join employees e on e.id=l.employee_id
			where l.tenant_id=$1 and l.kind='sick' and l.status='approved'
			  and l.start_date >= current_date - 90
			group by e.id, e.first_name, e.last_name
			having count(*) >= 3 or coalesce(sum(l.end_date - l.start_date + 1),0) >= 14
			order by days desc limit 100`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, name string
			var reqs, days int64
			if err := rows.Scan(&id, &name, &reqs, &days); err != nil {
				return err
			}
			out = append(out, map[string]any{
				"employee_id": id, "name": name, "sick_requests_90d": reqs, "sick_days_90d": days,
			})
		}
		return rows.Err()
	})
	return out, err
}
