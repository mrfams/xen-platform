package hr

import (
	"context"
	"encoding/json"
	"maps"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/db"
	"flow/api/internal/httpx"
	"flow/api/internal/meta"
)

// Service operates on HR tables.
type Service struct {
	Store *db.Store
	Meta  *meta.Service
}

func (s *Service) tenant(ctx context.Context, fn func(pgx.Tx) error) error {
	return s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), fn)
}

// EmployeeView is the API shape. Bank numbers are masked to last 4 only.
type EmployeeView struct {
	ID           string         `json:"id"`
	FirstName    string         `json:"first_name"`
	LastName     string         `json:"last_name"`
	Email        string         `json:"email,omitempty"`
	Status       string         `json:"status"`
	StartDate    string         `json:"start_date"`
	EndDate      string         `json:"end_date,omitempty"`
	CustomFields map[string]any `json:"custom_fields,omitempty"`
	BankLast4    string         `json:"bank_last4,omitempty"`
	Terms        []TermView     `json:"terms,omitempty"`
}

type TermView struct {
	ID             string `json:"id"`
	Kind           string `json:"kind"`
	AmountCents    int64  `json:"amount_cents"`
	HoursPerPeriod string `json:"hours_per_period,omitempty"`
	FTE            string `json:"fte,omitempty"`
	PayFrequency   string `json:"pay_frequency"`
	EffectiveFrom  string `json:"effective_from"`
	EffectiveTo    string `json:"effective_to,omitempty"`
}

type CreateEmployeeInput struct {
	FirstName    string         `json:"first_name"`
	LastName     string         `json:"last_name"`
	Email        string         `json:"email"`
	Status       string         `json:"status"`
	StartDate    string         `json:"start_date"` // YYYY-MM-DD
	CustomFields map[string]any `json:"custom_fields"`
}

type CreateTermInput struct {
	EmployeeID     string `json:"employee_id"`
	Kind           string `json:"kind"` // salary|hourly
	AmountCents    int64  `json:"amount_cents"`
	HoursPerPeriod string `json:"hours_per_period"`
	FTE            string `json:"fte"`
	PayFrequency   string `json:"pay_frequency"`
	EffectiveFrom  string `json:"effective_from"`
}

// CreateEmployee inserts an employee after validating custom fields.
func (s *Service) CreateEmployee(ctx context.Context, in CreateEmployeeInput) (EmployeeView, error) {
	if strings.TrimSpace(in.FirstName) == "" || strings.TrimSpace(in.LastName) == "" {
		return EmployeeView{}, httpx.BadRequest("first and last name required")
	}
	if in.StartDate == "" {
		in.StartDate = time.Now().UTC().Format("2006-01-02")
	}
	if in.Status == "" {
		in.Status = "active"
	}
	if in.CustomFields == nil {
		in.CustomFields = map[string]any{}
	}
	in.CustomFields = maps.Clone(in.CustomFields)
	in.CustomFields["first_name"] = in.FirstName
	in.CustomFields["last_name"] = in.LastName
	customJSON, _ := json.Marshal(in.CustomFields)
	var out EmployeeView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if err := meta.EnsureCoreTx(ctx, tx, httpx.TenantID(ctx)); err != nil {
			return err
		}
		if err := meta.ValidateCustom(ctx, tx, httpx.TenantID(ctx), "employee", in.CustomFields); err != nil {
			return err
		}
		qerr := tx.QueryRow(ctx, `
			insert into employees (tenant_id, first_name, last_name, email, status, start_date, custom_fields)
			values ($1,$2,$3,nullif($4,''),$5,$6,$7)
			returning id`, httpx.TenantID(ctx), in.FirstName, in.LastName, in.Email, in.Status, in.StartDate, customJSON).Scan(&out.ID)
		if qerr != nil {
			return qerr
		}
		out.FirstName, out.LastName, out.Email, out.Status, out.StartDate = in.FirstName, in.LastName, in.Email, in.Status, in.StartDate
		out.CustomFields = in.CustomFields
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "employee.create", "employee", out.ID, nil,
			map[string]any{"name": in.FirstName + " " + in.LastName})
	})
	return out, err
}

// ListEmployees returns employees with latest term and masked bank.
func (s *Service) ListEmployees(ctx context.Context, search string, limit, offset int) ([]EmployeeView, int, error) {
	var out []EmployeeView
	var total int
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		like := "%" + strings.ToLower(search) + "%"
		if err := tx.QueryRow(ctx, `
			select count(*) from employees where tenant_id=$1 and ($2='%%' or lower(first_name||' '||last_name) like $2)`,
			httpx.TenantID(ctx), like).Scan(&total); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			select e.id, e.first_name, e.last_name, coalesce(e.email,''), e.status,
			       e.start_date::text, coalesce(e.end_date::text,''), e.custom_fields,
			       coalesce(b.account_last4,'')
			from employees e
			left join employee_bank b on b.employee_id=e.id and b.tenant_id=e.tenant_id
			where e.tenant_id=$1 and ($2='%%' or lower(e.first_name||' '||e.last_name) like $2)
			order by e.last_name, e.first_name
			limit $3 offset $4`, httpx.TenantID(ctx), like, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v EmployeeView
			var custom []byte
			if err := rows.Scan(&v.ID, &v.FirstName, &v.LastName, &v.Email, &v.Status, &v.StartDate, &v.EndDate, &custom, &v.BankLast4); err != nil {
				return err
			}
			_ = json.Unmarshal(custom, &v.CustomFields)
			out = append(out, v)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		// Attach latest term per employee.
		for i := range out {
			var t TermView
			qerr := tx.QueryRow(ctx, `
				select id, kind, amount_cents, coalesce(hours_per_period::text,''), coalesce(fte::text,'1'), pay_frequency, effective_from::text, coalesce(effective_to::text,'')
				from employment_terms where tenant_id=$1 and employee_id=$2
				order by effective_from desc limit 1`, httpx.TenantID(ctx), out[i].ID).Scan(
				&t.ID, &t.Kind, &t.AmountCents, &t.HoursPerPeriod, &t.FTE, &t.PayFrequency, &t.EffectiveFrom, &t.EffectiveTo)
			if qerr == nil {
				out[i].Terms = []TermView{t}
			}
		}
		return nil
	})
	return out, total, err
}

// GetEmployee returns one employee with all terms.
func (s *Service) GetEmployee(ctx context.Context, id string) (EmployeeView, error) {
	var out EmployeeView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var custom []byte
		qerr := tx.QueryRow(ctx, `
			select e.id, e.first_name, e.last_name, coalesce(e.email,''), e.status, e.start_date::text, coalesce(e.end_date::text,''), e.custom_fields, coalesce(b.account_last4,'')
			from employees e left join employee_bank b on b.employee_id=e.id and b.tenant_id=e.tenant_id
			where e.id=$1 and e.tenant_id=$2`, id, httpx.TenantID(ctx)).Scan(
			&out.ID, &out.FirstName, &out.LastName, &out.Email, &out.Status, &out.StartDate, &out.EndDate, &custom, &out.BankLast4)
		if qerr != nil {
			return httpx.NotFound("employee not found")
		}
		_ = json.Unmarshal(custom, &out.CustomFields)
		rows, err := tx.Query(ctx, `
			select id, kind, amount_cents, coalesce(hours_per_period::text,''), coalesce(fte::text,'1'), pay_frequency, effective_from::text, coalesce(effective_to::text,'')
			from employment_terms where tenant_id=$1 and employee_id=$2 order by effective_from desc`,
			httpx.TenantID(ctx), id)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var t TermView
			if err := rows.Scan(&t.ID, &t.Kind, &t.AmountCents, &t.HoursPerPeriod, &t.FTE, &t.PayFrequency, &t.EffectiveFrom, &t.EffectiveTo); err != nil {
				return err
			}
			out.Terms = append(out.Terms, t)
		}
		return rows.Err()
	})
	return out, err
}

// CreateTerm adds employment terms.
func (s *Service) CreateTerm(ctx context.Context, in CreateTermInput) error {
	if in.EmployeeID == "" || in.AmountCents < 0 {
		return httpx.BadRequest("employee and amount required")
	}
	if in.Kind != "salary" && in.Kind != "hourly" {
		return httpx.BadRequest("kind must be salary or hourly")
	}
	if in.PayFrequency == "" {
		in.PayFrequency = "monthly"
	}
	if in.EffectiveFrom == "" {
		in.EffectiveFrom = time.Now().UTC().Format("2006-01-02")
	}
	if in.FTE == "" {
		in.FTE = "1"
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into employment_terms (tenant_id, employee_id, kind, amount_cents, hours_per_period, fte, pay_frequency, effective_from)
			values ($1,$2,$3,$4,nullif($5,'')::numeric,nullif($6,'')::numeric,$7,$8)`,
			httpx.TenantID(ctx), in.EmployeeID, in.Kind, in.AmountCents, in.HoursPerPeriod, in.FTE, in.PayFrequency, in.EffectiveFrom)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "employee.term.create", "employee", in.EmployeeID, nil, map[string]any{"kind": in.Kind})
	})
}

// SetBank stores only masked bank data. Full numbers never enter the DB here.
func (s *Service) SetBank(ctx context.Context, employeeID, holder, routingLast4, accountLast4 string) error {
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into employee_bank (tenant_id, employee_id, account_holder, routing_last4, account_last4)
			values ($1,$2,nullif($3,''),nullif($4,''),nullif($5,''))
			on conflict (tenant_id, employee_id) do update set
			  account_holder=excluded.account_holder, routing_last4=excluded.routing_last4, account_last4=excluded.account_last4`,
			httpx.TenantID(ctx), employeeID, holder, routingLast4, accountLast4)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "employee.bank.set", "employee", employeeID, nil, nil)
	})
}

// AddTimeEntry records hours. Uniqueness is (employee, date, kind).
func (s *Service) AddTimeEntry(ctx context.Context, employeeID, workDate, kind string, hours string, note string) error {
	if hours == "" {
		return httpx.BadRequest("hours required")
	}
	if kind == "" {
		kind = "regular"
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into time_entries (tenant_id, employee_id, work_date, hours, kind, note)
			values ($1,$2,$3,$4::numeric,$5,nullif($6,''))
			on conflict (tenant_id, employee_id, work_date, kind) do update set hours=excluded.hours, note=excluded.note`,
			httpx.TenantID(ctx), employeeID, workDate, hours, kind, note)
		return err
	})
}

// CreateLeave requests leave. Approval is a separate step.
func (s *Service) CreateLeave(ctx context.Context, employeeID, kind, start, end string) error {
	if kind == "" {
		kind = "pto"
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into leave_requests (tenant_id, employee_id, kind, start_date, end_date)
			values ($1,$2,$3,$4,$5)`, httpx.TenantID(ctx), employeeID, kind, start, end)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "leave.create", "employee", employeeID, nil, map[string]any{"kind": kind})
	})
}

// LeaveView is the API shape for a leave request.
type LeaveView struct {
	ID         string `json:"id"`
	EmployeeID string `json:"employee_id"`
	Kind       string `json:"kind"`
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
	Status     string `json:"status"`
}

// ListLeave returns leave requests, optionally filtered by employee or status.
func (s *Service) ListLeave(ctx context.Context, employeeID, status string) ([]LeaveView, error) {
	out := []LeaveView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, employee_id, kind, start_date::text, end_date::text, status
			from leave_requests where tenant_id=$1
			  and ($2='' or employee_id=$2::uuid) and ($3='' or status=$3)
			order by start_date desc limit 200`, httpx.TenantID(ctx), employeeID, status)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v LeaveView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.Kind, &v.StartDate, &v.EndDate, &v.Status); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// DecideLeave approves or rejects a pending leave request.
// Approved unpaid leave reduces pay in the payroll calculation.
func (s *Service) DecideLeave(ctx context.Context, leaveID string, approve bool) error {
	status := "rejected"
	if approve {
		status = "approved"
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var empID string
		tag, err := tx.Exec(ctx, `
			update leave_requests set status=$2 where id=$1 and tenant_id=$3 and status='pending'`,
			leaveID, status, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("leave request not pending")
		}
		_ = tx.QueryRow(ctx, `select employee_id from leave_requests where id=$1`, leaveID).Scan(&empID)
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "leave.decide", "employee", empID, nil,
			map[string]any{"leave_id": leaveID, "status": status})
	})
}

// LeaveBalanceView is the computed balance for one employee, kind and year.
// Days are in hundredths (2500 = 25 days). Used days come from approved
// leave in that year; pending days are shown apart and not deducted.
type LeaveBalanceView struct {
	EmployeeID        string `json:"employee_id"`
	Kind              string `json:"kind"`
	Year              int    `json:"year"`
	EntitledHundredths int64  `json:"entitled_hundredths"`
	CarryoverHundredths int64 `json:"carryover_hundredths"`
	AdjustmentsHundredths int64 `json:"adjustments_hundredths"`
	UsedHundredths    int64  `json:"used_hundredths"`
	PendingHundredths int64  `json:"pending_hundredths"`
	AvailableHundredths int64 `json:"available_hundredths"`
}

// SetLeaveBalance sets the entitlement and carryover for one employee,
// kind and year. It creates the row when missing.
func (s *Service) SetLeaveBalance(ctx context.Context, employeeID, kind string, year int, entitled, carryover int64) error {
	if employeeID == "" || year < 2000 || year > 2100 || entitled < 0 || carryover < 0 {
		return httpx.BadRequest("employee, year, entitled and carryover required")
	}
	if kind == "" {
		kind = "pto"
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into leave_balances (tenant_id, employee_id, kind, year, ent_hundredths, carryover_hundredths)
			values ($1,$2,$3,$4,$5,$6)
			on conflict (tenant_id, employee_id, kind, year) do update set
			  ent_hundredths=excluded.ent_hundredths, carryover_hundredths=excluded.carryover_hundredths`,
			httpx.TenantID(ctx), employeeID, kind, year, entitled, carryover)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "leave.balance.set", "employee", employeeID, nil,
			map[string]any{"kind": kind, "year": year, "entitled_hundredths": entitled, "carryover_hundredths": carryover})
	})
}

// AdjustLeave adds or removes hundredths of a day (positive grants more,
// negative reduces). The balance row is created when missing.
func (s *Service) AdjustLeave(ctx context.Context, employeeID, kind string, year int, delta int64, reason string) error {
	if employeeID == "" || delta == 0 || year < 2000 || year > 2100 {
		return httpx.BadRequest("employee, year and non-zero delta required")
	}
	if kind == "" {
		kind = "pto"
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			insert into leave_balances (tenant_id, employee_id, kind, year) values ($1,$2,$3,$4)
			on conflict (tenant_id, employee_id, kind, year) do nothing`,
			httpx.TenantID(ctx), employeeID, kind, year); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			insert into leave_adjustments (tenant_id, employee_id, kind, year, delta_hundredths, reason)
			values ($1,$2,$3,$4,$5,nullif($6,''))`,
			httpx.TenantID(ctx), employeeID, kind, year, delta, reason); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "leave.adjust", "employee", employeeID, nil,
			map[string]any{"kind": kind, "year": year, "delta_hundredths": delta, "reason": reason})
	})
}

// ListLeaveBalances returns computed balances for one employee in a year.
// Kinds come from balance rows and from leave requests in that year.
func (s *Service) ListLeaveBalances(ctx context.Context, employeeID string, year int) ([]LeaveBalanceView, error) {
	if year == 0 {
		year = time.Now().UTC().Year()
	}
	out := []LeaveBalanceView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select kind from (
			  select kind from leave_balances where tenant_id=$1 and employee_id=$2 and year=$3
			  union
			  select kind from leave_requests where tenant_id=$1 and employee_id=$2
			    and start_date < make_date($3+1,1,1) and end_date >= make_date($3,1,1)
			) k order by kind`, httpx.TenantID(ctx), employeeID, year)
		if err != nil {
			return err
		}
		var kinds []string
		for rows.Next() {
			var k string
			if err := rows.Scan(&k); err != nil {
				rows.Close()
				return err
			}
			kinds = append(kinds, k)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, kind := range kinds {
			v := LeaveBalanceView{EmployeeID: employeeID, Kind: kind, Year: year}
			_ = tx.QueryRow(ctx, `
				select ent_hundredths, carryover_hundredths from leave_balances
				where tenant_id=$1 and employee_id=$2 and kind=$3 and year=$4`,
				httpx.TenantID(ctx), employeeID, kind, year).Scan(&v.EntitledHundredths, &v.CarryoverHundredths)
			_ = tx.QueryRow(ctx, `
				select coalesce(sum(delta_hundredths),0) from leave_adjustments
				where tenant_id=$1 and employee_id=$2 and kind=$3 and year=$4`,
				httpx.TenantID(ctx), employeeID, kind, year).Scan(&v.AdjustmentsHundredths)
			_ = tx.QueryRow(ctx, `
				select coalesce(sum((least(end_date, make_date($4,12,31)) - greatest(start_date, make_date($4,1,1)) + 1)*100),0)
				from leave_requests where tenant_id=$1 and employee_id=$2 and kind=$3
				  and status='approved'
				  and start_date <= make_date($4,12,31) and end_date >= make_date($4,1,1)`,
				httpx.TenantID(ctx), employeeID, kind, year).Scan(&v.UsedHundredths)
			_ = tx.QueryRow(ctx, `
				select coalesce(sum((least(end_date, make_date($4,12,31)) - greatest(start_date, make_date($4,1,1)) + 1)*100),0)
				from leave_requests where tenant_id=$1 and employee_id=$2 and kind=$3
				  and status='pending'
				  and start_date <= make_date($4,12,31) and end_date >= make_date($4,1,1)`,
				httpx.TenantID(ctx), employeeID, kind, year).Scan(&v.PendingHundredths)
			v.AvailableHundredths = v.EntitledHundredths + v.CarryoverHundredths + v.AdjustmentsHundredths - v.UsedHundredths
			out = append(out, v)
		}
		return nil
	})
	return out, err
}

// AddShift plans hours for one day. Kind is free text data
// (regular, overtime, night, weekend, on_call). Upsert on
// (employee, date, kind), same shape as time entries.
func (s *Service) AddShift(ctx context.Context, employeeID, workDate, kind string, hours string, note string) error {
	if hours == "" {
		return httpx.BadRequest("hours required")
	}
	if kind == "" {
		kind = "regular"
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into shifts (tenant_id, employee_id, work_date, hours, kind, note)
			values ($1,$2,$3,$4::numeric,$5,nullif($6,''))
			on conflict (tenant_id, employee_id, work_date, kind) do update set hours=excluded.hours, note=excluded.note`,
			httpx.TenantID(ctx), employeeID, workDate, hours, kind, note)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "shift.create", "employee", employeeID, nil,
			map[string]any{"work_date": workDate, "kind": kind, "hours": hours})
	})
}

// ShiftView is the API shape for a planned shift.
type ShiftView struct {
	ID         string `json:"id"`
	EmployeeID string `json:"employee_id"`
	WorkDate   string `json:"work_date"`
	Hours      string `json:"hours"`
	Kind       string `json:"kind"`
	Note       string `json:"note,omitempty"`
}

// ListShifts returns planned shifts in a date range, optionally for one employee.
func (s *Service) ListShifts(ctx context.Context, employeeID, from, to string) ([]ShiftView, error) {
	out := []ShiftView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, employee_id, work_date::text, hours::text, kind, coalesce(note,'')
			from shifts where tenant_id=$1
			  and ($2='' or employee_id=$2::uuid)
			  and ($3='' or work_date >= $3::date) and ($4='' or work_date <= $4::date)
			order by work_date, employee_id limit 500`, httpx.TenantID(ctx), employeeID, from, to)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v ShiftView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.WorkDate, &v.Hours, &v.Kind, &v.Note); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// TimeEntryView is the API shape for a time entry.
type TimeEntryView struct {
	ID         string `json:"id"`
	EmployeeID string `json:"employee_id"`
	WorkDate   string `json:"work_date"`
	Hours      string `json:"hours"`
	Kind       string `json:"kind"`
	Note       string `json:"note,omitempty"`
}

// ListTimeEntries returns time entries in a date range, optionally for one employee.
func (s *Service) ListTimeEntries(ctx context.Context, employeeID, from, to string) ([]TimeEntryView, error) {
	out := []TimeEntryView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, employee_id, work_date::text, hours::text, kind, coalesce(note,'')
			from time_entries where tenant_id=$1
			  and ($2='' or employee_id=$2::uuid)
			  and ($3='' or work_date >= $3::date) and ($4='' or work_date <= $4::date)
			order by work_date, employee_id limit 500`, httpx.TenantID(ctx), employeeID, from, to)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v TimeEntryView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.WorkDate, &v.Hours, &v.Kind, &v.Note); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// TerminateEmployee sets end_date and status=terminated. A terminated
// employee still appears in pay runs for periods they worked.
func (s *Service) TerminateEmployee(ctx context.Context, employeeID, endDate string) error {
	if endDate == "" {
		endDate = time.Now().UTC().Format("2006-01-02")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			update employees set end_date=$2::date, status='terminated'
			where id=$1 and tenant_id=$3 and status <> 'terminated'`,
			employeeID, endDate, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("employee not found or already terminated")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "employee.terminate", "employee", employeeID, nil,
			map[string]any{"end_date": endDate})
	})
}
