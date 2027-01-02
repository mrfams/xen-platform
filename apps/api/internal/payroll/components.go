package payroll

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
	"xeem/api/internal/refdata"
	"xeem/api/internal/rulcalc"
)

// ---------- Component definitions (the library) ----------

var componentKinds = map[string]bool{
	"earning": true, "pretax": true, "deduction": true, "employer_cost": true,
}

var componentCalcTypes = map[string]bool{
	"fixed": true, "pct_gross": true, "pct_base": true, "formula": true,
}

// LibraryDefinition is one seeded component in the initial library.
type LibraryDefinition struct {
	Code     string
	Name     string
	Kind     string // earning|pretax|deduction|employer_cost
	Category string
	CalcType string // fixed|pct_gross|pct_base|formula
	Order    int
}

// DefaultLibrary is the initial component library (spec). All rows are
// data a tenant can edit; none are columns in payroll code.
func DefaultLibrary() []LibraryDefinition {
	lib := []LibraryDefinition{}
	for _, d := range []struct{ code, name, kind string }{
		{"basic_pay", "Basic Salary", "earning"},
		{"housing_allowance", "Housing Allowance", "earning"},
		{"transport_allowance", "Transport Allowance", "earning"},
		{"meal_allowance", "Meal Allowance", "earning"},
		{"communication_allowance", "Communication Allowance", "earning"},
		{"medical_allowance", "Medical Allowance", "earning"},
		{"education_allowance", "Education Allowance", "earning"},
		{"utility_allowance", "Utility Allowance", "earning"},
		{"hardship_allowance", "Hardship Allowance", "earning"},
		{"shift_allowance", "Shift Allowance", "earning"},
		{"night_allowance", "Night Allowance", "earning"},
		{"overtime", "Overtime", "earning"},
		{"weekend_pay", "Weekend Pay", "earning"},
		{"public_holiday_pay", "Public Holiday Pay", "earning"},
		{"commission", "Commission", "earning"},
		{"performance_bonus", "Performance Bonus", "earning"},
		{"annual_bonus", "Annual Bonus", "earning"},
		{"thirteenth_month_pay", "Thirteenth-Month Pay", "earning"},
		{"gratuity", "Gratuity", "earning"},
		{"tips_service_charges", "Tips and Service Charges", "earning"},
		{"benefits_in_kind", "Benefits in Kind", "earning"},
		{"reimbursements", "Reimbursements", "reimbursement"},
		{"other_earning", "Other Earning", "earning"},
		{"income_tax", "Income Tax", "deduction"},
		{"employee_social_security", "Employee Social Security", "deduction"},
		{"employee_pension", "Employee Pension", "deduction"},
		{"health_insurance", "Health Insurance", "deduction"},
		{"insurance_premium", "Insurance Premium", "deduction"},
		{"union_dues", "Union Dues", "deduction"},
		{"loan_repayment", "Loan Repayment", "deduction"},
		{"salary_advance_recovery", "Salary Advance Recovery", "deduction"},
		{"court_ordered_deduction", "Court-Ordered Deduction", "deduction"},
		{"voluntary_savings", "Voluntary Savings", "deduction"},
		{"other_deduction", "Other Deduction", "deduction"},
		{"employer_social_security", "Employer Social Security", "employer_cost"},
		{"employer_pension", "Employer Pension", "employer_cost"},
		{"employer_health_insurance", "Employer Health Insurance", "employer_cost"},
		{"workers_compensation", "Workers' Compensation", "employer_cost"},
		{"employer_insurance", "Employer Insurance", "employer_cost"},
		{"retirement_benefit", "Retirement Benefit", "employer_cost"},
		{"statutory_levy", "Statutory Levy", "employer_cost"},
		{"other_employer_cost", "Other Employer-Funded Benefit", "employer_cost"},
	} {
		lib = append(lib, LibraryDefinition{Code: d.code, Name: d.name, Kind: d.kind, Category: d.kind, CalcType: "fixed", Order: 100})
	}
	return lib
}

// ComponentDef is one tenant component definition row.
type ComponentDef struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Category    string `json:"category"`
	CalcType    string `json:"calc_type"`
	Expression  string `json:"expression,omitempty"`
	BaseCode    string `json:"base_code,omitempty"`
	AmountCents int64  `json:"amount_cents"`
	PctBPS      int64  `json:"pct_bps"`
	MinCents    int64  `json:"min_cents"`
	MaxCents    int64  `json:"max_cents"`
	Recurring   bool   `json:"recurring"`
	AccountCode string `json:"account_code,omitempty"`
	CalcOrder   int    `json:"calc_order"`
	Currency    string `json:"currency,omitempty"`
	IsLibrary   bool   `json:"is_library"`
	Active      bool   `json:"active"`
}

// ValidateComponentDef checks a definition before save. A formula must
// run against a sample input (test-before-save), and a component can
// never mark pay legally tax-exempt (TaxFree is not part of a definition).
func ValidateComponentDef(d ComponentDef) error {
	if d.Code == "" {
		return httpx.BadRequest("component code required")
	}
	if !componentKinds[d.Kind] {
		return httpx.BadRequest("kind must be earning, pretax, deduction or employer_cost")
	}
	ct := d.CalcType
	if ct == "" {
		ct = "fixed"
	}
	if !componentCalcTypes[ct] {
		return httpx.BadRequest("calc_type must be fixed, pct_gross, pct_base or formula")
	}
	if ct == "formula" {
		if d.Expression == "" {
			return httpx.BadRequest("formula expression required")
		}
		sample := rulcalc.Input{
			"gross_cents": 100000, "base_cents": 80000, "taxable_cents": 80000,
			"hours_cents": 10000, "quantity": 1}
		if _, err := rulcalc.EvalCents(d.Expression, sample); err != nil {
			return httpx.BadRequest("formula does not run: " + err.Error())
		}
	}
	if d.MinCents > 0 && d.MaxCents > 0 && d.MinCents > d.MaxCents {
		return httpx.BadRequest("min_cents must not exceed max_cents")
	}
	return nil
}

// EnsureLibrary seeds the initial library for a tenant (idempotent).
func (s *Service) EnsureLibrary(ctx context.Context) error {
	return s.tenant(ctx, func(tx pgx.Tx) error {
		for _, d := range DefaultLibrary() {
			_, _ = tx.Exec(ctx, `
				insert into component_definitions (tenant_id, code, name, kind, category, calc_type, calc_order, is_library)
				values ($1,$2,$3,$4,$5,$6,$7,true)
				on conflict (tenant_id, code) do nothing`,
				httpx.TenantID(ctx), d.Code, d.Name, d.Kind, d.Category, d.CalcType, d.Order)
		}
		return nil
	})
}

// CreateComponentDef saves a tenant definition (staff can create new
// components; formula tested first). No schema change needed for new ones.
func (s *Service) CreateComponentDef(ctx context.Context, in ComponentDef) (ComponentDef, error) {
	if err := ValidateComponentDef(in); err != nil {
		return ComponentDef{}, err
	}
	if in.CalcType == "" {
		in.CalcType = "fixed"
	}
	if in.Category == "" {
		in.Category = in.Kind
	}
	if in.Currency != "" {
		cur, cerr := refdata.CheckCurrency(in.Currency, false)
		if cerr != nil {
			return ComponentDef{}, httpx.BadRequest(cerr.Error())
		}
		in.Currency = cur
	}
	if err := s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			insert into component_definitions (tenant_id, code, name, kind, category, calc_type, expression, base_code,
				amount_cents, pct_bps, min_cents, max_cents, recurring, account_code, calc_order, currency)
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
			on conflict (tenant_id, code) do update set name=excluded.name, kind=excluded.kind,
				category=excluded.category, calc_type=excluded.calc_type, expression=excluded.expression,
				base_code=excluded.base_code, amount_cents=excluded.amount_cents, pct_bps=excluded.pct_bps,
				min_cents=excluded.min_cents, max_cents=excluded.max_cents, recurring=excluded.recurring,
				account_code=excluded.account_code, calc_order=excluded.calc_order, currency=excluded.currency,
				updated_at=now()`,
			httpx.TenantID(ctx), in.Code, in.Name, in.Kind, in.Category, in.CalcType, in.Expression, in.BaseCode,
			in.AmountCents, in.PctBPS, in.MinCents, in.MaxCents, in.Recurring, in.AccountCode, in.CalcOrder, in.Currency); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "compensation.component.create", "component_definition", in.Code, nil,
			map[string]any{"code": in.Code, "kind": in.Kind, "calc_type": in.CalcType})
	}); err != nil {
		return ComponentDef{}, err
	}
	in.Active = true
	return in, nil
}

// ListComponentDefs returns the tenant library plus custom components.
func (s *Service) ListComponentDefs(ctx context.Context) ([]ComponentDef, error) {
	_ = s.EnsureLibrary(ctx)
	out := []ComponentDef{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select code, name, kind, category, calc_type, expression, base_code, amount_cents, pct_bps,
			       min_cents, max_cents, recurring, account_code, calc_order, currency, is_library, active
			from component_definitions where tenant_id=$1 order by calc_order, code`,
			httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d ComponentDef
			if err := rows.Scan(&d.Code, &d.Name, &d.Kind, &d.Category, &d.CalcType, &d.Expression, &d.BaseCode,
				&d.AmountCents, &d.PctBPS, &d.MinCents, &d.MaxCents, &d.Recurring, &d.AccountCode, &d.CalcOrder,
				&d.Currency, &d.IsLibrary, &d.Active); err != nil {
				return err
			}
			out = append(out, d)
		}
		return rows.Err()
	})
	return out, err
}

// ---------- Structures (packages) ----------

// StructureInput creates a package: a named bundle of components.
type StructureInput struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Lines []struct {
		ComponentCode string `json:"component_code"`
		Mandatory     bool   `json:"mandatory"`
	} `json:"lines"`
}

// CreateStructure saves a package. Mandatory lines always apply;
// optional lines apply only when assigned to the person.
func (s *Service) CreateStructure(ctx context.Context, in StructureInput) error {
	if in.Code == "" {
		return httpx.BadRequest("structure code required")
	}
	_ = s.EnsureLibrary(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			insert into compensation_structures (tenant_id, code, name) values ($1,$2,$3)
			on conflict (tenant_id, code) do update set name=excluded.name, updated_at=now()`,
			httpx.TenantID(ctx), in.Code, in.Name); err != nil {
			return err
		}
		for _, l := range in.Lines {
			if l.ComponentCode == "" {
				continue
			}
			if _, err := tx.Exec(ctx, `
				insert into compensation_structure_lines (tenant_id, structure_code, component_code, mandatory, effective_from)
				values ($1,$2,$3,$4,current_date)
				on conflict (tenant_id, structure_code, component_code, effective_from) do update set mandatory=excluded.mandatory`,
				httpx.TenantID(ctx), in.Code, l.ComponentCode, l.Mandatory); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "compensation.structure.create", "compensation_structure", in.Code, nil, map[string]any{"lines": len(in.Lines)})
	})
}

// AssignStructure applies a package to one employment. Mandatory lines
// become components; optional lines become components only when the
// employment opts in (listed in optIn). Returns the component count.
func (s *Service) AssignStructure(ctx context.Context, employmentID, structureCode string, optIn []string) (int, error) {
	opt := map[string]bool{}
	for _, c := range optIn {
		opt[c] = true
	}
	count := 0
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select l.component_code, l.mandatory, d.kind, d.calc_type, d.expression, d.base_code, d.amount_cents, d.pct_bps, d.min_cents, d.max_cents
			from compensation_structure_lines l
			join component_definitions d on d.tenant_id=l.tenant_id and d.code=l.component_code
			where l.tenant_id=$1 and l.structure_code=$2 and d.active`,
			httpx.TenantID(ctx), structureCode)
		if err != nil {
			return err
		}
		type line struct {
			code, kind, ct, expr, base string
			amt, bps, mn, mx           int64
			mand                       bool
		}
		var lines []line
		for rows.Next() {
			var l line
			if err := rows.Scan(&l.code, &l.mand, &l.kind, &l.ct, &l.expr, &l.base, &l.amt, &l.bps, &l.mn, &l.mx); err != nil {
				rows.Close()
				return err
			}
			lines = append(lines, l)
		}
		rows.Close()
		for _, l := range lines {
			if !l.mand && !opt[l.code] {
				continue
			}
			var empID any
			if employmentID != "" {
				empID = employmentID
			}
			// employee_id resolved from employment
			var employeeID string
			if employmentID != "" {
				_ = tx.QueryRow(ctx, `select employee_id::text from employments where tenant_id=$1 and id=$2`,
					httpx.TenantID(ctx), employmentID).Scan(&employeeID)
			}
			calc := l.ct
			if calc == "" {
				calc = "fixed"
			}
			if _, err := tx.Exec(ctx, `
				insert into pay_components (tenant_id, employee_id, employment_id, structure_code, code, kind, calc_type, amount_cents, pct_bps, effective_from, status)
				values ($1,$2,nullif($3,'')::uuid,$4,$5,$6,$7,$8,$9,current_date,'active')`,
				httpx.TenantID(ctx), employeeID, employmentID, structureCode, l.code, l.kind, calc, l.amt, l.bps); err != nil {
				return err
			}
			_ = empID
			count++
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "compensation.structure.assign", "compensation_structure", structureCode, nil,
			map[string]any{"employment_id": employmentID, "components": count})
	})
	return count, err
}

// ---------- Employments (multiple jobs) ----------

var employmentKinds = map[string]bool{
	"permanent": true, "temporary": true, "fixed_term": true, "part_time": true,
	"casual": true, "hourly": true, "daily": true, "weekly": true,
	"seasonal": true, "contract": true, "custom": true,
}

// EmploymentInput creates one job for a person.
type EmploymentInput struct {
	EmployeeID    string `json:"employee_id"`
	Code          string `json:"code"`
	Kind          string `json:"kind"`
	Label         string `json:"label"`
	EffectiveFrom string `json:"effective_from"`
	EffectiveTo   string `json:"effective_to"`
}

// EmploymentView is one job row.
type EmploymentView struct {
	ID            string `json:"id"`
	EmployeeID    string `json:"employee_id"`
	Code          string `json:"code"`
	Kind          string `json:"kind"`
	Label         string `json:"label"`
	EffectiveFrom string `json:"effective_from"`
	Status        string `json:"status"`
}

// CreateEmployment adds a job for a person. Kind is extensible data;
// unknown kinds are rejected so payroll never guesses a treatment.
func (s *Service) CreateEmployment(ctx context.Context, in EmploymentInput) (EmploymentView, error) {
	if in.EmployeeID == "" {
		return EmploymentView{}, httpx.BadRequest("employee_id required")
	}
	kind := in.Kind
	if kind == "" {
		kind = "permanent"
	}
	if !employmentKinds[kind] {
		return EmploymentView{}, httpx.BadRequest("kind must be permanent, temporary, fixed_term, part_time, casual, hourly, daily, weekly, seasonal, contract or custom")
	}
	if in.EffectiveFrom == "" {
		in.EffectiveFrom = time.Now().UTC().Format("2006-01-02")
	}
	var out EmploymentView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			insert into employments (tenant_id, employee_id, code, kind, label, effective_from, effective_to, status)
			values ($1,$2,$3,$4,$5,$6::date,nullif($7,'')::date,'active')
			returning id::text, employee_id::text, code, kind, label, effective_from::text, status`,
			httpx.TenantID(ctx), in.EmployeeID, in.Code, kind, in.Label, in.EffectiveFrom, in.EffectiveTo).Scan(
			&out.ID, &out.EmployeeID, &out.Code, &out.Kind, &out.Label, &out.EffectiveFrom, &out.Status); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "compensation.employment.create", "employment", out.ID, nil,
			map[string]any{"employee_id": in.EmployeeID, "kind": kind})
	})
	return out, err
}

// ListEmployments returns all jobs for a person (empty = primary only).
func (s *Service) ListEmployments(ctx context.Context, employeeID string) ([]EmploymentView, error) {
	out := []EmploymentView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id::text, employee_id::text, code, kind, label, effective_from::text, status
			from employments where tenant_id=$1 and ($2='' or employee_id=$3::uuid)
			order by effective_from, created_at`,
			httpx.TenantID(ctx), employeeID, employeeID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v EmploymentView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.Code, &v.Kind, &v.Label, &v.EffectiveFrom, &v.Status); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// ---------- Overrides (dated, audited) ----------

// OverrideInput sets one component amount for one person/employment.
type OverrideInput struct {
	EmployeeID    string `json:"employee_id"`
	EmploymentID  string `json:"employment_id"`
	ComponentCode string `json:"component_code"`
	AmountCents   int64  `json:"amount_cents"`
	Note          string `json:"note"`
	EffectiveFrom string `json:"effective_from"`
	EffectiveTo   string `json:"effective_to"`
}

// SetOverride records a dated override with audit. It wins over the
// structure/package amount for that component in its date window.
func (s *Service) SetOverride(ctx context.Context, in OverrideInput) error {
	if in.EmployeeID == "" || in.ComponentCode == "" {
		return httpx.BadRequest("employee_id and component_code required")
	}
	if in.AmountCents < 0 {
		return httpx.BadRequest("override amount cannot be negative")
	}
	if in.EffectiveFrom == "" {
		in.EffectiveFrom = time.Now().UTC().Format("2006-01-02")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var defCount int
		if err := tx.QueryRow(ctx, `select count(*) from component_definitions where tenant_id=$1 and code=$2`, httpx.TenantID(ctx), in.ComponentCode).Scan(&defCount); err != nil {
			return err
		}
		if defCount == 0 {
			return httpx.BadRequest("unknown component: " + in.ComponentCode)
		}
		var uid any
		if u := httpx.UserID(ctx); u != "" {
			uid = u
		}
		if _, err := tx.Exec(ctx, `
			delete from component_overrides
			where tenant_id=$1 and employee_id=$2 and component_code=$3 and effective_from=$4::date`,
			httpx.TenantID(ctx), in.EmployeeID, in.ComponentCode, in.EffectiveFrom); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			insert into component_overrides (tenant_id, employee_id, employment_id, component_code, amount_cents, note, effective_from, effective_to, created_by)
			values ($1,$2,nullif($3,'')::uuid,$4,$5,$6,$7::date,nullif($8::text,'')::date,$9)`,
			httpx.TenantID(ctx), in.EmployeeID, in.EmploymentID, in.ComponentCode, in.AmountCents, in.Note,
			in.EffectiveFrom, in.EffectiveTo, uid); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "compensation.override.set", "component_override", in.ComponentCode, nil,
			map[string]any{"employee_id": in.EmployeeID, "amount_cents": in.AmountCents, "note": in.Note})
	})
}

// ---------- Formula pricing (engine side) ----------

// priceComponent computes one component amount. Formula components run
// through rulcalc with named inputs; fixed/pct keep old behaviour.
// Dependency: a formula may read other components via base_cents =
// the running component total at its order (caller passes bases).
func priceComponent(c ComponentInput, def *ComponentDef, base, grossHint, runningTotal int64, extra rulcalc.Input) int64 {
	amt := c.AmountCents
	switch c.CalcType {
	case "pct_base":
		amt = pctOf(base, c.PctBPS)
	case "pct_gross":
		amt = pctOf(grossHint, c.PctBPS)
	case "formula":
		input := rulcalc.Input{
			"gross_cents": float64(grossHint), "base_cents": float64(base),
			"taxable_cents": float64(base), "running_cents": float64(runningTotal),
			"amount_cents": float64(c.AmountCents), "pct_bps": float64(c.PctBPS),
		}
		for k, v := range extra {
			input[k] = v
		}
		if def != nil && def.Expression != "" {
			v, err := rulcalc.EvalCents(def.Expression, input)
			if err == nil {
				amt = v
			} else {
				amt = 0
			}
		} else if c.Expression != "" {
			v, err := rulcalc.EvalCents(c.Expression, input)
			if err == nil {
				amt = v
			} else {
				amt = 0
			}
		}
	}
	if def != nil {
		if def.MinCents > 0 && amt < def.MinCents {
			amt = def.MinCents
		}
		if def.MaxCents > 0 && amt > def.MaxCents {
			amt = def.MaxCents
		}
	}
	if amt < 0 {
		amt = 0
	}
	return amt
}

// loadComponentDefs returns definitions for a tenant (code -> def).
func (s *Service) loadComponentDefs(ctx context.Context, tx pgx.Tx, tenantID string) map[string]ComponentDef {
	rows, err := tx.Query(ctx, `
		select code, kind, calc_type, expression, amount_cents, pct_bps, min_cents, max_cents, calc_order
		from component_definitions where tenant_id=$1 and active`,
		tenantID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := map[string]ComponentDef{}
	for rows.Next() {
		var d ComponentDef
		if err := rows.Scan(&d.Code, &d.Kind, &d.CalcType, &d.Expression, &d.AmountCents, &d.PctBPS, &d.MinCents, &d.MaxCents, &d.CalcOrder); err != nil {
			return out
		}
		out[d.Code] = d
	}
	return out
}

// loadOverrides returns dated overrides for one employee in a period.
func (s *Service) loadOverrides(ctx context.Context, tx pgx.Tx, tenantID, employeeID, ps, pe string) map[string]int64 {
	rows, err := tx.Query(ctx, `
		select component_code, amount_cents from component_overrides
		where tenant_id=$1 and employee_id=$2
		  and effective_from <= $4::date and (effective_to is null or effective_to >= $3::date)
		order by created_at desc`,
		tenantID, employeeID, ps, pe)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var code string
		var amt int64
		if err := rows.Scan(&code, &amt); err != nil {
			return out
		}
		if _, ok := out[code]; !ok {
			out[code] = amt
		}
	}
	return out
}

var _ = fmt.Sprint
var _ = strings.TrimSpace
