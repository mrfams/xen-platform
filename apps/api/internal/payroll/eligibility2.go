package payroll

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// ---------- Eligibility attributes (7) ----------
// Effective-dated person attributes that can decide tax treatment:
// tax residency, work location, age band, industry, exemption codes,
// and organisation-defined attributes. Values are data; the pack
// rules decide what each value means. Nationality alone never
// decides treatment here: the pack must name the attribute it reads.

type AttributeInput struct {
	EmployeeID string `json:"employee_id"`
	Key        string `json:"key"` // tax_residency, work_location, age_band, industry, exemption, ...
	Value      string `json:"value"`
	FromDate   string `json:"from_date"` // YYYY-MM-DD; empty = today handled by caller period
	ToDate     string `json:"to_date,omitempty"`
	Source     string `json:"source,omitempty"`
}

type AttributeView struct {
	ID         string `json:"id"`
	EmployeeID string `json:"employee_id"`
	Key        string `json:"key"`
	Value      string `json:"value"`
	FromDate   string `json:"from_date"`
	ToDate     string `json:"to_date,omitempty"`
	Source     string `json:"source,omitempty"`
}

var allowedAttributeKeys = map[string]bool{
	"tax_residency": true, "work_location": true, "employment_location": true,
	"age_band": true, "disability_band": true, "industry": true,
	"exemption": true, "tax_classification": true, "jurisdiction": true,
}

func validateAttribute(in AttributeInput) (AttributeInput, error) {
	in.Key = strings.ToLower(strings.TrimSpace(in.Key))
	in.Value = strings.TrimSpace(in.Value)
	if in.EmployeeID == "" {
		return in, httpx.BadRequest("employee_id required")
	}
	if !allowedAttributeKeys[in.Key] && !strings.HasPrefix(in.Key, "custom_") {
		return in, httpx.BadRequest("unknown attribute key. Allowed: tax_residency, work_location, employment_location, age_band, disability_band, industry, exemption, tax_classification, jurisdiction, or a key starting with custom_")
	}
	if in.Value == "" {
		return in, httpx.BadRequest("value required")
	}
	if in.FromDate == "" {
		return in, httpx.BadRequest("from_date required (YYYY-MM-DD)")
	}
	if _, err := parseDate(in.FromDate); err != nil {
		return in, httpx.BadRequest("from_date must be YYYY-MM-DD")
	}
	if in.ToDate != "" {
		if _, err := parseDate(in.ToDate); err != nil {
			return in, httpx.BadRequest("to_date must be YYYY-MM-DD")
		}
		if in.ToDate < in.FromDate {
			return in, httpx.BadRequest("to_date is before from_date")
		}
	}
	return in, nil
}

func parseDate(s string) (string, error) {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return "", fmt.Errorf("bad date")
	}
	return s, nil
}

// SetAttribute records one effective-dated attribute. A new value
// for the same key closes the open row at the day before from_date,
// so history stays readable for past runs.
func (s *Service) SetAttribute(ctx context.Context, in AttributeInput) (AttributeView, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return AttributeView{}, err
	}
	if httpx.ActorType(ctx) == "agent" {
		return AttributeView{}, httpx.Forbidden("the assistant cannot change pay settings. A person must do it.")
	}
	in2, err := validateAttribute(in)
	if err != nil {
		return AttributeView{}, err
	}
	tenantID := httpx.TenantID(ctx)
	var v AttributeView
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			update employee_attributes set to_date = $3::date - 1, updated_at=now()
			where tenant_id=$1 and employee_id=$2 and key=$4 and to_date is null and from_date < $3::date`,
			tenantID, in2.EmployeeID, in2.FromDate, in2.Key); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `
			insert into employee_attributes (tenant_id, employee_id, key, value, from_date, to_date, source)
			values ($1,$2,$3,$4,$5::date,nullif($6::text,'')::date,$7)
			returning id::text`, tenantID, in2.EmployeeID, in2.Key, in2.Value, in2.FromDate, nullIfEmpty2(in2.ToDate), in2.Source).
			Scan(&v.ID)
		if err != nil {
			return err
		}
		v = AttributeView{ID: v.ID, EmployeeID: in2.EmployeeID, Key: in2.Key, Value: in2.Value, FromDate: in2.FromDate, ToDate: in2.ToDate, Source: in2.Source}
		return audit.Write(ctx, tx, tenantID, "payroll.attribute.set", "employee", in2.EmployeeID, nil,
			map[string]any{"key": in2.Key, "value": in2.Value, "from_date": in2.FromDate})
	})
	return v, err
}

func nullIfEmpty2(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// AttributesForPeriod returns the effective attributes of one person
// for a period start date. Later rows win on the same key.
func (s *Service) AttributesForPeriod(ctx context.Context, employeeID, onDate string) (map[string]string, error) {
	tenantID := httpx.TenantID(ctx)
	out := map[string]string{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select key, value from employee_attributes
			where tenant_id=$1 and employee_id=$2 and from_date <= $3::date
			  and (to_date is null or to_date >= $3::date)
			order by from_date asc`, tenantID, employeeID, onDate)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var k, val string
			if err := rows.Scan(&k, &val); err != nil {
				return err
			}
			out[k] = val
		}
		return rows.Err()
	})
	return out, err
}

// ---------- Structure assignment to groups (5) ----------
// AssignStructureToTarget records a structure for a department,
// position, grade, location, or category. At calculation time the
// service expands matching targets to employments. Employment-level
// assignment (AssignStructure) still works and wins on conflict.

// StructureTargetInput names the structure by code (structures are
// keyed by (tenant_id, code) in 0023, never by id).
type StructureTargetInput struct {
	StructureCode string `json:"structure_code"`
	StructureID   string `json:"structure_id,omitempty"` // legacy alias; treated as code
	TargetType    string `json:"target_type"`            // department|position|grade|location|category|employee|employment
	TargetID      string `json:"target_id,omitempty"`
	TargetCode    string `json:"target_code,omitempty"`
}

var allowedTargetTypes = map[string]bool{
	"department": true, "position": true, "grade": true,
	"location": true, "category": true, "employee": true, "employment": true,
}

func (s *Service) AssignStructureToTarget(ctx context.Context, in StructureTargetInput) error {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	if httpx.ActorType(ctx) == "agent" {
		return httpx.Forbidden("the assistant cannot change pay settings. A person must do it.")
	}
	in.TargetType = strings.ToLower(strings.TrimSpace(in.TargetType))
	if in.StructureCode == "" {
		in.StructureCode = in.StructureID
	}
	in.StructureCode = strings.TrimSpace(in.StructureCode)
	if in.StructureCode == "" {
		return httpx.BadRequest("structure_code required")
	}
	if !allowedTargetTypes[in.TargetType] {
		return httpx.BadRequest("target_type must be department, position, grade, location, category, employee, or employment")
	}
	if strings.TrimSpace(in.TargetID) == "" && strings.TrimSpace(in.TargetCode) == "" {
		return httpx.BadRequest("target_id or target_code required")
	}
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			insert into compensation_structure_targets (tenant_id, structure_code, target_type, target_id, target_code)
			values ($1,$2,$3,$4,$5) on conflict do nothing`,
			tenantID, in.StructureCode, in.TargetType, in.TargetID, in.TargetCode); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tenantID, "payroll.structure.assign_target", "compensation_structure", in.StructureCode, nil,
			map[string]any{"target_type": in.TargetType, "target_id": in.TargetID, "target_code": in.TargetCode})
	})
}

// ---------- Leave types with accrual, carry-over, encashment (9) ----------
// The HR module owns leave requests. Payroll owns the money side:
// which leave days are paid, unpaid, carried over, or cashed out.
// Catalog rows are organisation-defined; statutory minimums come
// from the pack, never from this catalog alone.

type LeaveTypeInput struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	Paid         bool   `json:"paid"`
	Accrues      bool   `json:"accrues"`
	CarryOverMax int    `json:"carry_over_max_days"`
	Encashable   bool   `json:"encashable"`
	Active       bool   `json:"active"`
}

type LeaveMathResult struct {
	AccruedDays float64 `json:"accrued_days"`
	CarriedDays float64 `json:"carried_days"`
	EncashDays  float64 `json:"encash_days"`
	EncashCents int64   `json:"encash_cents"`
	BalanceDays float64 `json:"balance_days"`
}

// leaveMath is pure: accrual per month, carry-over capped, excess
// encashed at the daily rate when the type allows it.
func leaveMath(monthsWorked, accruedPerMonth, balanceBefore, takenDays, carryCap float64, encashable bool, dailyRateCents int64) LeaveMathResult {
	accrued := monthsWorked * accruedPerMonth
	if accrued < 0 {
		accrued = 0
	}
	avail := balanceBefore + accrued - takenDays
	if avail < 0 {
		avail = 0
	}
	carried := avail
	if carryCap >= 0 && carried > carryCap {
		carried = carryCap
	}
	excess := avail - carried
	var encashDays float64
	var encashCents int64
	if encashable && excess > 0 {
		encashDays = excess
		encashCents = int64(excess*float64(dailyRateCents) + 0.5)
	}
	return LeaveMathResult{
		AccruedDays: accrued, CarriedDays: carried,
		EncashDays: encashDays, EncashCents: encashCents,
		BalanceDays: carried,
	}
}

// DefaultLeaveCatalog is the starting set organisations edit. Codes
// are stable; names can change. No country defaults are invented.
func DefaultLeaveCatalog() []LeaveTypeInput {
	return []LeaveTypeInput{
		{Code: "annual", Name: "Annual leave", Paid: true, Accrues: true, CarryOverMax: 5, Encashable: true, Active: true},
		{Code: "sick", Name: "Sick leave", Paid: true, Accrues: false, CarryOverMax: 0, Encashable: false, Active: true},
		{Code: "maternity", Name: "Maternity leave", Paid: true, Accrues: false, CarryOverMax: 0, Encashable: false, Active: true},
		{Code: "paternity", Name: "Paternity leave", Paid: true, Accrues: false, CarryOverMax: 0, Encashable: false, Active: true},
		{Code: "parental", Name: "Parental leave", Paid: true, Accrues: false, CarryOverMax: 0, Encashable: false, Active: true},
		{Code: "unpaid", Name: "Unpaid leave", Paid: false, Accrues: false, CarryOverMax: 0, Encashable: false, Active: true},
		{Code: "compassionate", Name: "Compassionate leave", Paid: true, Accrues: false, CarryOverMax: 0, Encashable: false, Active: true},
		{Code: "study", Name: "Study leave", Paid: false, Accrues: false, CarryOverMax: 0, Encashable: false, Active: true},
		{Code: "special", Name: "Special leave", Paid: true, Accrues: false, CarryOverMax: 0, Encashable: false, Active: true},
	}
}

// UpsertLeaveType stores one catalog row for the tenant.
func (s *Service) UpsertLeaveType(ctx context.Context, in LeaveTypeInput) error {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	if httpx.ActorType(ctx) == "agent" {
		return httpx.Forbidden("the assistant cannot change pay settings. A person must do it.")
	}
	in.Code = strings.ToLower(strings.TrimSpace(in.Code))
	if in.Code == "" || strings.TrimSpace(in.Name) == "" {
		return httpx.BadRequest("code and name required")
	}
	if in.CarryOverMax < 0 {
		return httpx.BadRequest("carry_over_max_days cannot be negative")
	}
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into payroll_leave_types (tenant_id, code, name, paid, accrues, carry_over_max_days, encashable, active)
			values ($1,$2,$3,$4,$5,$6,$7,$8)
			on conflict (tenant_id, code) do update set
			  name=excluded.name, paid=excluded.paid, accrues=excluded.accrues,
			  carry_over_max_days=excluded.carry_over_max_days, encashable=excluded.encashable,
			  active=excluded.active, updated_at=now()`,
			tenantID, in.Code, in.Name, in.Paid, in.Accrues, in.CarryOverMax, in.Encashable, in.Active)
		return err
	})
}

// ListLeaveTypes returns the tenant catalog, seeded with defaults
// when empty so a fresh tenant sees the standard set.
func (s *Service) ListLeaveTypes(ctx context.Context) ([]LeaveTypeInput, error) {
	tenantID := httpx.TenantID(ctx)
	out := []LeaveTypeInput{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select code, name, paid, accrues, carry_over_max_days, encashable, active
			from payroll_leave_types where tenant_id=$1 order by code`, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var r LeaveTypeInput
			if err := rows.Scan(&r.Code, &r.Name, &r.Paid, &r.Accrues, &r.CarryOverMax, &r.Encashable, &r.Active); err != nil {
				return err
			}
			out = append(out, r)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return DefaultLeaveCatalog(), nil
	}
	return out, nil
}

// loadAttributesTx reads effective attributes inside an existing
// transaction (Calculate). Errors degrade to an empty map, like
// loadComponents: a missing attributes table must never stop pay.
func (s *Service) loadAttributesTx(ctx context.Context, tx pgx.Tx, tenantID, employeeID, onDate string) map[string]string {
	out := map[string]string{}
	rows, err := tx.Query(ctx, `
		select key, value from employee_attributes
		where tenant_id=$1 and employee_id=$2 and from_date <= $3::date
		  and (to_date is null or to_date >= $3::date)
		order by from_date asc`, tenantID, employeeID, onDate)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var k, val string
		if err := rows.Scan(&k, &val); err != nil {
			return out
		}
		out[k] = val
	}
	return out
}

// expandStructureTargets (section 5) adds mandatory component lines
// of structures assigned to groups this person matches. Existing
// employment/person component rows win by code and are never
// duplicated. Grade matches positions.job_level.
func (s *Service) expandStructureTargets(ctx context.Context, tx pgx.Tx, tenantID, employeeID, employmentID, deptID, posID, location, workerKind string, existing []ComponentInput) []ComponentInput {
	// A job's own department drives department-targeted structures when
	// the person holds more than one employment.
	if employmentID != "" {
		var empDept string
		_ = tx.QueryRow(ctx, `select coalesce(department_id::text,'') from employments where tenant_id=$1 and id=$2`, tenantID, employmentID).Scan(&empDept)
		if empDept != "" {
			deptID = empDept
		}
	}
	grade := ""
	if posID != "" {
		_ = tx.QueryRow(ctx, `select coalesce(job_level,'') from positions where tenant_id=$1 and id=$2`, tenantID, posID).Scan(&grade)
	}
	rows, err := tx.Query(ctx, `
		select distinct t.structure_code from compensation_structure_targets t
		where t.tenant_id=$1 and t.structure_code <> '' and (
		  (t.target_type='employee' and t.target_id=$2)
		  or (t.target_type='employment' and t.target_id=$3)
		  or (t.target_type='department' and $4 <> '' and (t.target_id=$4 or t.target_code=$4))
		  or (t.target_type='position' and $5 <> '' and (t.target_id=$5 or t.target_code=$5))
		  or (t.target_type='location' and $6 <> '' and t.target_code=$6)
		  or (t.target_type='category' and $7 <> '' and t.target_code=$7)
		  or (t.target_type='grade' and $8 <> '' and t.target_code=$8))`,
		tenantID, employeeID, employmentID, deptID, posID, location, workerKind, grade)
	if err != nil {
		return existing
	}
	var codes []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err == nil && c != "" {
			codes = append(codes, c)
		}
	}
	rows.Close()
	if len(codes) == 0 {
		return existing
	}
	have := map[string]bool{}
	for _, c := range existing {
		have[c.Code] = true
	}
	out := append([]ComponentInput(nil), existing...)
	for _, sc := range codes {
		lrows, err := tx.Query(ctx, `
			select l.component_code, d.kind, d.calc_type, d.expression, d.amount_cents, d.pct_bps, coalesce(d.account_code,'')
			from compensation_structure_lines l
			join component_definitions d on d.tenant_id=l.tenant_id and d.code=l.component_code
			where l.tenant_id=$1 and l.structure_code=$2 and l.mandatory and d.active
			order by l.component_code`, tenantID, sc)
		if err != nil {
			continue
		}
		for lrows.Next() {
			var ci ComponentInput
			var expr string
			if err := lrows.Scan(&ci.Code, &ci.Kind, &ci.CalcType, &expr, &ci.AmountCents, &ci.PctBPS, &ci.AccountCode); err != nil {
				continue
			}
			if have[ci.Code] {
				continue
			}
			if ci.CalcType == "" {
				ci.CalcType = "fixed"
			}
			ci.Expression = expr
			ci.EmploymentID = employmentID
			have[ci.Code] = true
			out = append(out, ci)
		}
		lrows.Close()
	}
	return out
}
