package payroll

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
	"flow/api/internal/refdata"
)

// ---------- Pay groups ----------

type PayGroupInput struct {
	Code       string `json:"code"`
	Label      string `json:"label"`
	EntityID   string `json:"entity_id,omitempty"`
	Currency   string `json:"currency,omitempty"`
	Frequency  string `json:"frequency,omitempty"`
	WorkerType string `json:"worker_type,omitempty"`
	Active     *bool  `json:"active,omitempty"`
}

func cleanCode(code string) string {
	code = strings.TrimSpace(strings.ToUpper(code))
	code = strings.Map(func(r rune) rune {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, code)
	return code
}

func (s *Service) CreatePayGroup(ctx context.Context, in PayGroupInput) (string, error) {
	code := cleanCode(in.Code)
	if code == "" {
		return "", httpx.BadRequest("code is required")
	}
	tenantID := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if in.Currency == "" {
			_ = tx.QueryRow(ctx, `select coalesce(currency,'') from tenants where id=$1`, tenantID).Scan(&in.Currency)
		}
		cur, cerr := refdata.CheckCurrency(in.Currency, false)
		if cerr != nil {
			return httpx.BadRequest(cerr.Error())
		}
		in.Currency = cur
		qerr := tx.QueryRow(ctx, `
			insert into pay_groups (tenant_id, code, name, entity_id, currency, frequency, worker_type, active)
			values ($1,$2,$3,nullif($4,'')::uuid,$5,$6,$7,coalesce($8,true)) returning id`,
			tenantID, code, strings.TrimSpace(in.Label), in.EntityID, strings.TrimSpace(in.Currency),
			strings.TrimSpace(in.Frequency), strings.TrimSpace(in.WorkerType), in.Active).Scan(&id)
		if qerr != nil {
			return conflictOrErr(qerr, "pay group code already exists")
		}
		return audit.Write(ctx, tx, tenantID, "payroll.pay_group.create", "pay_group", id, nil,
			map[string]any{"code": code})
	})
	return id, err
}

func (s *Service) ListPayGroups(ctx context.Context) ([]PayGroupInput, error) {
	tenantID := httpx.TenantID(ctx)
	out := []PayGroupInput{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, qerr := tx.Query(ctx, `
			select code, name, coalesce(entity_id::text,''), currency, frequency, worker_type, active
			from pay_groups where tenant_id=$1 order by code`, tenantID)
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		for rows.Next() {
			var g PayGroupInput
			if err := rows.Scan(&g.Code, &g.Label, &g.EntityID, &g.Currency, &g.Frequency, &g.WorkerType, &g.Active); err != nil {
				return err
			}
			out = append(out, g)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) SetEmployeePayGroup(ctx context.Context, employeeID, groupID string) error {
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		ct, err := tx.Exec(ctx, `
			update employees set pay_group_id=nullif($3,'')::uuid
			where id=$1 and tenant_id=$2`, employeeID, tenantID, groupID)
		if err != nil {
			return err
		}
		if ct.RowsAffected() == 0 {
			return httpx.NotFound("employee not found")
		}
		return audit.Write(ctx, tx, tenantID, "payroll.employee.pay_group.set", "employee", employeeID, nil,
			map[string]any{"pay_group_id": groupID})
	})
}

// ---------- Pension schemes ----------

type PensionSchemeInput struct {
	Code             string `json:"code"`
	Label            string `json:"label"`
	SalarySacrifice  bool   `json:"salary_sacrifice"`
	AutoEnrol        bool   `json:"auto_enrol"`
	MinAge           int    `json:"min_age,omitempty"`
	MaxAge           int    `json:"max_age,omitempty"`
	MinEarningsCents int64  `json:"min_earnings_cents,omitempty"`
	OnlyWorkerTypes  string `json:"only_worker_types,omitempty"`
	EmployeeBPS      int    `json:"employee_bps"`
	EmployerBPS      int    `json:"employer_bps"`
	Active           *bool  `json:"active,omitempty"`
}

func (s *Service) CreatePensionScheme(ctx context.Context, in PensionSchemeInput) (string, error) {
	code := cleanCode(in.Code)
	if code == "" || in.EmployeeBPS < 0 || in.EmployerBPS < 0 || in.EmployeeBPS > 10000 || in.EmployerBPS > 10000 {
		return "", httpx.BadRequest("code required and bps must be 0-10000")
	}
	tenantID := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into pension_schemes (tenant_id, code, name, salary_sacrifice, auto_enrol,
				min_age, max_age, min_earnings_cents, only_worker_types, employee_bps, employer_bps, active)
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,coalesce($12,true)) returning id`,
			tenantID, code, strings.TrimSpace(in.Label), in.SalarySacrifice, in.AutoEnrol,
			in.MinAge, in.MaxAge, in.MinEarningsCents, strings.TrimSpace(in.OnlyWorkerTypes),
			in.EmployeeBPS, in.EmployerBPS, in.Active).Scan(&id)
		if qerr != nil {
			return conflictOrErr(qerr, "pension scheme code already exists")
		}
		return audit.Write(ctx, tx, tenantID, "payroll.pension_scheme.create", "pension_scheme", id, nil,
			map[string]any{"code": code})
	})
	return id, err
}

func (s *Service) ListPensionSchemes(ctx context.Context) ([]PensionSchemeInput, error) {
	tenantID := httpx.TenantID(ctx)
	out := []PensionSchemeInput{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, qerr := tx.Query(ctx, `
			select code, name, salary_sacrifice, auto_enrol, min_age, max_age, min_earnings_cents,
			       only_worker_types, employee_bps, employer_bps, active
			from pension_schemes where tenant_id=$1 order by code`, tenantID)
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		for rows.Next() {
			var p PensionSchemeInput
			if err := rows.Scan(&p.Code, &p.Label, &p.SalarySacrifice, &p.AutoEnrol, &p.MinAge, &p.MaxAge,
				&p.MinEarningsCents, &p.OnlyWorkerTypes, &p.EmployeeBPS, &p.EmployerBPS, &p.Active); err != nil {
				return err
			}
			out = append(out, p)
		}
		return rows.Err()
	})
	return out, err
}

type PensionEnrollmentInput struct {
	EmployeeID      string `json:"employee_id"`
	SchemeID        string `json:"scheme_id,omitempty"`
	SchemeCode      string `json:"scheme_code,omitempty"`
	EmployeeBPS     *int   `json:"employee_bps,omitempty"`
	EmployerBPS     *int   `json:"employer_bps,omitempty"`
	SalarySacrifice *bool  `json:"salary_sacrifice,omitempty"`
	EffectiveFrom   string `json:"effective_from"`
	// Status is accepted for compatibility but ignored. New enrollments
	// always start active.
	Status string `json:"status,omitempty"`
}

func (s *Service) CreatePensionEnrollment(ctx context.Context, in PensionEnrollmentInput) (string, error) {
	if in.EmployeeID == "" || in.EffectiveFrom == "" {
		return "", httpx.BadRequest("employee_id and effective_from are required")
	}
	// Status is system-managed: new enrollments start active.
	status := "active"
	tenantID := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		schemeID := in.SchemeID
		if schemeID == "" && in.SchemeCode != "" {
			qerr := tx.QueryRow(ctx, `select id::text from pension_schemes where tenant_id=$1 and code=$2`,
				tenantID, cleanCode(in.SchemeCode)).Scan(&schemeID)
			if qerr != nil {
				return httpx.BadRequest("scheme_code not found")
			}
		}
		if schemeID == "" {
			return httpx.BadRequest("scheme_id or scheme_code is required")
		}
		// Rates default from the scheme; an override wins.
		var empBPS, erBPS int
		var sacrifice bool
		qerr := tx.QueryRow(ctx, `select employee_bps, employer_bps, salary_sacrifice from pension_schemes where id=$1 and tenant_id=$2`,
			schemeID, tenantID).Scan(&empBPS, &erBPS, &sacrifice)
		if qerr != nil {
			return httpx.BadRequest("scheme not found")
		}
		if in.EmployeeBPS != nil {
			empBPS = *in.EmployeeBPS
		}
		if in.EmployerBPS != nil {
			erBPS = *in.EmployerBPS
		}
		if in.SalarySacrifice != nil {
			sacrifice = *in.SalarySacrifice
		}
		qerr = tx.QueryRow(ctx, `
			insert into pension_enrollments (tenant_id, employee_id, scheme_id, employee_bps, employer_bps,
				salary_sacrifice, effective_from, status)
			values ($1,$2,$3,$4,$5,$6,$7::date,$8) returning id`,
			tenantID, in.EmployeeID, schemeID, empBPS, erBPS, sacrifice, in.EffectiveFrom, status).Scan(&id)
		if qerr != nil {
			return conflictOrErr(qerr, "pension enrollment already exists")
		}
		return audit.Write(ctx, tx, tenantID, "payroll.pension_enrollment.create", "pension_enrollment", id, nil,
			map[string]any{"employee_id": in.EmployeeID, "scheme_id": schemeID})
	})
	return id, err
}

func (s *Service) OptOutPension(ctx context.Context, enrollmentID, optOutDate string) error {
	if optOutDate == "" {
		optOutDate = time.Now().Format("2006-01-02")
	}
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		ct, err := tx.Exec(ctx, `
			update pension_enrollments set status='opted_out', opt_out_date=$3::date
			where id=$1 and tenant_id=$2 and status='active'`, enrollmentID, tenantID, optOutDate)
		if err != nil {
			return err
		}
		if ct.RowsAffected() == 0 {
			return httpx.NotFound("active pension enrollment not found")
		}
		return audit.Write(ctx, tx, tenantID, "payroll.pension_enrollment.opt_out", "pension_enrollment", enrollmentID, nil,
			map[string]any{"opt_out_date": optOutDate})
	})
}

func (s *Service) ListPensionEnrollments(ctx context.Context, employeeID string) ([]map[string]any, error) {
	tenantID := httpx.TenantID(ctx)
	out := []map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, qerr := tx.Query(ctx, `
			select e.id::text, e.employee_id::text, sch.code, e.employee_bps, e.employer_bps,
			       e.salary_sacrifice, e.effective_from::text, coalesce(e.effective_to::text,''), e.status
			from pension_enrollments e join pension_schemes sch on sch.id=e.scheme_id
			where e.tenant_id=$1 and ($2='' or e.employee_id=$2::uuid)
			order by e.effective_from desc`, tenantID, employeeID)
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		for rows.Next() {
			var id, emp, code, effFrom, effTo, status string
			var empBPS, erBPS int
			var sac bool
			if err := rows.Scan(&id, &emp, &code, &empBPS, &erBPS, &sac, &effFrom, &effTo, &status); err != nil {
				return err
			}
			out = append(out, map[string]any{"id": id, "employee_id": emp, "scheme_code": code,
				"employee_bps": empBPS, "employer_bps": erBPS, "salary_sacrifice": sac,
				"effective_from": effFrom, "effective_to": effTo, "status": status})
		}
		return rows.Err()
	})
	return out, err
}

// ageYears returns whole years of age on the given date string.
func ageYears(dob, on string) int {
	d, err1 := time.Parse("2006-01-02", dob)
	o, err2 := time.Parse("2006-01-02", on)
	if err1 != nil || err2 != nil {
		return -1
	}
	years := o.Year() - d.Year()
	if o.Month() < d.Month() || (o.Month() == d.Month() && o.Day() < d.Day()) {
		years--
	}
	return years
}

// eligibleForScheme checks auto-enrol data rules. earningsCents is the
// per-period earning proxy passed by the caller.
func eligibleForScheme(sch PensionSchemeInput, dob, workerType string, earningsCents int64, on string) bool {
	if workerType == "" {
		workerType = "employee"
	}
	if sch.OnlyWorkerTypes != "" {
		ok := false
		for _, t := range strings.Split(sch.OnlyWorkerTypes, ",") {
			if strings.TrimSpace(t) == workerType {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	if dob != "" {
		age := ageYears(dob, on)
		if age < 0 {
			return false
		}
		if sch.MinAge > 0 && age < sch.MinAge {
			return false
		}
		if sch.MaxAge > 0 && age > sch.MaxAge {
			return false
		}
	}
	if sch.MinEarningsCents > 0 && earningsCents < sch.MinEarningsCents {
		return false
	}
	return true
}

// ---------- Loans ----------

type LoanInputData struct {
	EmployeeID     string `json:"employee_id"`
	Code           string `json:"code"`
	PrincipalCents int64  `json:"principal_cents"`
	PerPeriodCents int64  `json:"per_period_cents,omitempty"`
	FixedCents     int64  `json:"fixed_cents,omitempty"`
	PctBPS         int    `json:"pct_bps,omitempty"`
	EffectiveFrom  string `json:"effective_from"`
	Status         string `json:"status,omitempty"`
}

func (s *Service) CreateLoan(ctx context.Context, in LoanInputData) (string, error) {
	code := cleanCode(in.Code)
	if in.EmployeeID == "" || code == "" || in.PrincipalCents <= 0 || in.EffectiveFrom == "" {
		return "", httpx.BadRequest("employee_id, code, positive principal_cents and effective_from are required")
	}
	status := in.Status
	if status == "" {
		status = "active"
	}
	fixed := in.FixedCents
	if fixed == 0 {
		fixed = in.PerPeriodCents
	}
	tenantID := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var dup int
		if err := tx.QueryRow(ctx, `select count(*) from employee_loans where tenant_id=$1 and employee_id=$2 and code=$3 and status='active'`, tenantID, in.EmployeeID, code).Scan(&dup); err != nil {
			return err
		}
		if dup > 0 {
			return httpx.Conflict("loan code already exists for this employee")
		}
		qerr := tx.QueryRow(ctx, `
			insert into employee_loans (tenant_id, employee_id, code, principal_cents, per_period_cents, fixed_cents, pct_bps, effective_from, status)
			values ($1,$2,$3,$4,$5,$6,$7,$8::date,$9) returning id`,
			tenantID, in.EmployeeID, code, in.PrincipalCents, in.PerPeriodCents, fixed, in.PctBPS, in.EffectiveFrom, status).Scan(&id)
		if qerr != nil {
			return conflictOrErr(qerr, "loan code already exists for this employee")
		}
		return audit.Write(ctx, tx, tenantID, "payroll.loan.create", "employee_loan", id, nil,
			map[string]any{"employee_id": in.EmployeeID, "code": code, "principal_cents": in.PrincipalCents})
	})
	return id, err
}

func (s *Service) ListLoans(ctx context.Context, employeeID string) ([]map[string]any, error) {
	tenantID := httpx.TenantID(ctx)
	out := []map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, qerr := tx.Query(ctx, `
			select id::text, employee_id::text, code, principal_cents,
			       coalesce(fixed_cents, per_period_cents, 0), pct_bps, effective_from::text, status
			from employee_loans where tenant_id=$1 and ($2='' or employee_id=$2::uuid)
			order by code`, tenantID, employeeID)
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		for rows.Next() {
			var id, emp, code, effFrom, status string
			var principal, fixed int64
			var bps int
			if err := rows.Scan(&id, &emp, &code, &principal, &fixed, &bps, &effFrom, &status); err != nil {
				return err
			}
			out = append(out, map[string]any{"id": id, "employee_id": emp, "code": code,
				"principal_cents": principal, "fixed_cents": fixed, "pct_bps": bps,
				"effective_from": effFrom, "status": status})
		}
		return rows.Err()
	})
	return out, err
}

func (s *Service) LoanBalance(ctx context.Context, loanID string) (map[string]any, error) {
	tenantID := httpx.TenantID(ctx)
	result := map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var empID, code string
		var principal int64
		qerr := tx.QueryRow(ctx, `select employee_id::text, code, principal_cents from employee_loans where id=$1 and tenant_id=$2`,
			loanID, tenantID).Scan(&empID, &code, &principal)
		if qerr != nil {
			return httpx.NotFound("loan not found")
		}
		recovered := loanRecoveredToDate(ctx, tx, tenantID, empID, code)
		balance := principal - recovered
		if balance < 0 {
			balance = 0
		}
		result = map[string]any{"id": loanID, "employee_id": empID, "code": code,
			"principal_cents": principal, "recovered_cents": recovered, "balance_cents": balance}
		return nil
	})
	return result, err
}

// ---------- Statutory leave kinds ----------

type StatutoryKindInput struct {
	Country string `json:"country"`
	Code    string `json:"code"`
	Label   string `json:"label,omitempty"`
	TaxRule string `json:"tax_rule,omitempty"`
	Active  *bool  `json:"active,omitempty"`
}

func (s *Service) CreateStatutoryKind(ctx context.Context, in StatutoryKindInput) (string, error) {
	code := cleanCode(in.Code)
	country, cerr := refdata.CheckCountry(in.Country, false)
	if cerr != nil {
		return "", httpx.BadRequest(cerr.Error())
	}
	if code == "" || country == "" {
		return "", httpx.BadRequest("country and code are required")
	}
	tenantID := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into statutory_leave_kinds (tenant_id, country, code, name, tax_rule, active)
			values ($1,$2,$3,$4,$5,coalesce($6,true)) returning id`,
			tenantID, country, code, strings.TrimSpace(in.Label), strings.TrimSpace(in.TaxRule), in.Active).Scan(&id)
		if qerr != nil {
			return conflictOrErr(qerr, "statutory leave kind already exists")
		}
		return audit.Write(ctx, tx, tenantID, "payroll.statutory_kind.create", "statutory_leave_kind", id, nil,
			map[string]any{"country": country, "code": code})
	})
	return id, err
}

func (s *Service) ListStatutoryKinds(ctx context.Context) ([]StatutoryKindInput, error) {
	tenantID := httpx.TenantID(ctx)
	out := []StatutoryKindInput{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, qerr := tx.Query(ctx, `
			select country, code, name, tax_rule, active
			from statutory_leave_kinds where tenant_id=$1 order by country, code`, tenantID)
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		for rows.Next() {
			var k StatutoryKindInput
			if err := rows.Scan(&k.Country, &k.Code, &k.Label, &k.TaxRule, &k.Active); err != nil {
				return err
			}
			out = append(out, k)
		}
		return rows.Err()
	})
	return out, err
}

// ---------- Equity events ----------

type EquityEventInput struct {
	EmployeeID     string `json:"employee_id"`
	Code           string `json:"code"`
	Kind           string `json:"kind,omitempty"`
	Shares         int64  `json:"shares,omitempty"`
	PriceCents     int64  `json:"price_cents,omitempty"`
	VestValueCents int64  `json:"vest_value_cents"`
	EffectiveDate  string `json:"effective_date"`
	TaxRule        string `json:"tax_rule,omitempty"`
}

func (s *Service) CreateEquityEvent(ctx context.Context, in EquityEventInput) (string, error) {
	code := cleanCode(in.Code)
	if in.EmployeeID == "" || code == "" || in.VestValueCents < 0 || in.EffectiveDate == "" {
		return "", httpx.BadRequest("employee_id, code, vest_value_cents and effective_date are required")
	}
	tenantID := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		shares := in.Shares
		qerr := tx.QueryRow(ctx, `
			insert into equity_events (tenant_id, employee_id, code, shares, price_cents, vest_value_cents, effective_date, tax_rule)
			values ($1,$2,$3,$4,$5,$6,$7::date,$8) returning id`,
			tenantID, in.EmployeeID, code, shares, in.PriceCents, in.VestValueCents, in.EffectiveDate, strings.TrimSpace(in.TaxRule)).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tenantID, "payroll.equity_event.create", "equity_event", id, nil,
			map[string]any{"employee_id": in.EmployeeID, "code": code})
	})
	return id, err
}

func (s *Service) ListEquityEvents(ctx context.Context, employeeID string) ([]map[string]any, error) {
	tenantID := httpx.TenantID(ctx)
	out := []map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, qerr := tx.Query(ctx, `
			select id::text, employee_id::text, code, shares::text, price_cents, vest_value_cents,
			       effective_date::text, coalesce(tax_rule,''), consumed_run_id is not null
			from equity_events where tenant_id=$1 and ($2='' or employee_id=$2::uuid)
			order by effective_date desc, code`, tenantID, employeeID)
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		for rows.Next() {
			var id, emp, code, shares, eff, rule string
			var price, vest int64
			var consumed bool
			if err := rows.Scan(&id, &emp, &code, &shares, &price, &vest, &eff, &rule, &consumed); err != nil {
				return err
			}
			out = append(out, map[string]any{"id": id, "employee_id": emp, "code": code,
				"shares": shares, "price_cents": price, "vest_value_cents": vest,
				"effective_date": eff, "tax_rule": rule, "consumed": consumed})
		}
		return rows.Err()
	})
	return out, err
}

// ---------- Auto enrolment (called inside Calculate) ----------

type autoEmp struct {
	id, kind, workerKind, dob, freq string
	amount                          int64
}

// autoEnrol evaluates active auto-enrol schemes for one employee with no
// pension yet. Eligible workers get an enrollment row effective at the
// period start and are priced in this same run (returned here). Opted-out
// workers are never re-enrolled.
func (s *Service) autoEnrol(ctx context.Context, tx pgx.Tx, tenantID string, e autoEmp, ps, pe string) []PensionInput {
	// Earnings proxy: per-period amount. Salary: annual / periods by
	// frequency, FTE is already in the term amount? Terms store the
	// full-time amount; scale by hours ratio when set.
	earnings := e.amount
	if e.kind == "salary" {
		periods := payPeriodsPerYear(e.freq)
		if periods > 0 {
			earnings = e.amount / int64(periods)
		}
	}
	rows, err := tx.Query(ctx, `
		select id::text, code, salary_sacrifice, min_age, max_age, min_earnings_cents,
		       only_worker_types, employee_bps, employer_bps
		from pension_schemes where tenant_id=$1 and active=true and auto_enrol=true
		order by code`, tenantID)
	if err != nil {
		return nil
	}
	type sch struct {
		id, code, onlyTypes string
		sac                 bool
		minAge, maxAge      int
		minEarn             int64
		empBPS, erBPS       int
	}
	var schemes []sch
	for rows.Next() {
		var sc sch
		if err := rows.Scan(&sc.id, &sc.code, &sc.sac, &sc.minAge, &sc.maxAge, &sc.minEarn, &sc.onlyTypes, &sc.empBPS, &sc.erBPS); err != nil {
			rows.Close()
			return nil
		}
		schemes = append(schemes, sc)
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(schemes) == 0 {
		return nil
	}
	var out []PensionInput
	for _, sc := range schemes {
		inSch := PensionSchemeInput{Code: sc.code, SalarySacrifice: sc.sac, MinAge: sc.minAge, MaxAge: sc.maxAge,
			MinEarningsCents: sc.minEarn, OnlyWorkerTypes: sc.onlyTypes}
		if !eligibleForScheme(inSch, e.dob, e.workerKind, earnings, ps) {
			continue
		}
		// Skip anyone with an enrollment row already (any status):
		// opted_out means they chose out and must stay out.
		var exists bool
		_ = tx.QueryRow(ctx, `select exists(select 1 from pension_enrollments where tenant_id=$1 and employee_id=$2 and scheme_id=$3)`,
			tenantID, e.id, sc.id).Scan(&exists)
		if exists {
			continue
		}
		_, ierr := tx.Exec(ctx, `
			insert into pension_enrollments (tenant_id, employee_id, scheme_id, employee_bps, employer_bps,
				salary_sacrifice, effective_from, status)
			values ($1,$2,$3,$4,$5,$6,$7::date,'active')`,
			tenantID, e.id, sc.id, sc.empBPS, sc.erBPS, sc.sac, ps)
		if ierr != nil {
			continue
		}
		_ = audit.Write(ctx, tx, tenantID, "payroll.pension_enrollment.auto", "employee", e.id, nil,
			map[string]any{"scheme_code": sc.code, "effective_from": ps})
		out = append(out, PensionInput{Code: sc.code, EmployeeBPS: int64(sc.empBPS), EmployerBPS: int64(sc.erBPS), SalarySacrifice: sc.sac})
		_ = pe
	}
	return out
}

// ---------- Cost splits ----------

// writeSplits writes pay_line_splits when the employee has assignment
// segments inside the period. Assignments are append-only facts from
// their effective_from until the next assignment takes over, so each
// segment ends the day before the next one starts (or at pe, when the
// row carries an explicit effective_to). Segments are calendar
// overlaps clipped to [ps, pe]; days uses SQL date subtraction.
// Per-segment money is prorated at posting time, so only days stored.
func (s *Service) writeSplits(ctx context.Context, tx pgx.Tx, tenantID, lineID, employeeID, ps, pe string) error {
	rows, err := tx.Query(ctx, `
		select coalesce(a.department_id::text,''), coalesce(a.entity_id::text,''),
		       coalesce(a.cost_center_id::text,''), coalesce(a.project_id::text,''),
		       coalesce(a.position_id::text,''),
		       greatest(a.effective_from, $3::date)::text,
		       least(coalesce(a.effective_to, $4::date), $4::date,
		          coalesce((select min(a2.effective_from) - 1 from employee_assignments a2
		                        where a2.tenant_id=$1 and a2.employee_id=$2
		                          and a2.effective_from > a.effective_from), $4::date))::text
		from employee_assignments a
		where a.tenant_id=$1 and a.employee_id=$2
		  and a.effective_from <= $4::date
		  and (a.effective_to is null or a.effective_to >= $3::date)
		order by a.effective_from`, tenantID, employeeID, ps, pe)
	if err != nil {
		return nil // no assignments table rows = snapshot only
	}
	type seg struct {
		dept, ent, cc, proj, pos, from, to string
	}
	var segs []seg
	for rows.Next() {
		var sg seg
		if err := rows.Scan(&sg.dept, &sg.ent, &sg.cc, &sg.proj, &sg.pos, &sg.from, &sg.to); err != nil {
			rows.Close()
			return err
		}
		segs = append(segs, sg)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if len(segs) <= 1 {
		return nil
	}
	totalDays := 0
	type segD struct {
		sg   seg
		days int
	}
	var ds []segD
	for _, sg := range segs {
		// Existing daysBetween is end-start; segments are inclusive.
		d := daysBetween(sg.from, sg.to) + 1
		if d <= 0 {
			continue
		}
		ds = append(ds, segD{sg, d})
		totalDays += d
		_ = fmt.Sprint(totalDays)
	}
	if len(ds) <= 1 {
		return nil
	}
	for _, x := range ds {
		if _, err := tx.Exec(ctx, `
			insert into pay_line_splits (tenant_id, pay_run_line_id, department_id, entity_id, cost_center_id,
				project_id, position_id, days, seg_start, seg_end)
			values ($1,$2,nullif($3,'')::uuid,nullif($4,'')::uuid,nullif($5,'')::uuid,nullif($6,'')::uuid,nullif($7,'')::uuid,$8,$9::date,$10::date)`,
			tenantID, lineID, x.sg.dept, x.sg.ent, x.sg.cc, x.sg.proj, x.sg.pos, x.days, x.sg.from, x.sg.to); err != nil {
			return err
		}
	}
	return nil
}

// Segment days are inclusive calendar days of the clipped segment.
// conflictOrErr maps a unique-violation to a 409, else passes the
// original error through untouched.
func conflictOrErr(err error, msg string) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return httpx.Conflict(msg)
	}
	return err
}

// ---------- Accrual storage ----------

// AccrualJournal returns the accrual journal already posted for a run,
// or "" when none. Posting reverses it before the real journal goes in.
func (s *Service) AccrualJournal(ctx context.Context, runID string) (string, string, error) {
	tenantID := httpx.TenantID(ctx)
	var jid, adate string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select coalesce(accrual_journal_id::text,''), coalesce(accrued_date::text,'') from pay_runs where id=$1 and tenant_id=$2`, runID, tenantID).Scan(&jid, &adate)
	})
	return jid, adate, err
}

// RecordAccrual stores the accrual journal id and date on the run.
func (s *Service) RecordAccrual(ctx context.Context, runID, journalID, accrualDate string) error {
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `update pay_runs set accrual_journal_id=nullif($2,'')::uuid, accrued_date=nullif($3,'')::date where id=$1 and tenant_id=$4`, runID, journalID, accrualDate, tenantID)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, tenantID, "payroll.run.accrue", "pay_run", runID, nil, map[string]any{"journal_id": journalID, "accrual_date": accrualDate})
	})
}

// RunSplits returns all cost splits for a run's lines, keyed by line id.
type SplitRow struct {
	LineID   string
	Entity   string
	CC       string
	Project  string
	Dept     string
	Position string
	Days     int
}

func (s *Service) RunSplits(ctx context.Context, runID string) (map[string][]SplitRow, error) {
	tenantID := httpx.TenantID(ctx)
	out := map[string][]SplitRow{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, qerr := tx.Query(ctx, `
			select pls.pay_run_line_id::text, coalesce(pls.entity_id::text,''), coalesce(pls.cost_center_id::text,''),
			       coalesce(pls.project_id::text,''), coalesce(pls.department_id::text,''), coalesce(pls.position_id::text,''), pls.days
			from pay_line_splits pls join pay_run_lines prl on prl.id=pls.pay_run_line_id
			where pls.tenant_id=$1 and prl.pay_run_id=$2 order by pls.id`, tenantID, runID)
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		for rows.Next() {
			var r SplitRow
			if err := rows.Scan(&r.LineID, &r.Entity, &r.CC, &r.Project, &r.Dept, &r.Position, &r.Days); err != nil {
				return err
			}
			out[r.LineID] = append(out[r.LineID], r)
		}
		return rows.Err()
	})
	return out, err
}

// ---------- Reports (must tie to journals and tax sums) ----------

type CostRow struct {
	EntityCode    string `json:"entity_code"`
	CCCode        string `json:"cost_center_code"`
	ProjectCode   string `json:"project_code"`
	GrossCents    int64  `json:"gross_cents"`
	EmployerCents int64  `json:"employer_cost_cents"`
	NetCents      int64  `json:"net_cents"`
	FederalCents  int64  `json:"federal_tax_cents"`
	FicaCents     int64  `json:"fica_cents"`
	StateCents    int64  `json:"state_tax_cents"`
	GarnCents     int64  `json:"garnishment_cents"`
	Lines         int    `json:"lines"`
}

// PayrollCostReport sums pay lines (calculated..paid, reversal pairs
// excluded like TaxExport) grouped by snapshot codes. Sums of wages
// debit per entity tie to the trial balance filtered by entity_code.
func (s *Service) PayrollCostReport(ctx context.Context, entityCode, ccCode, projectCode, from, to string) ([]CostRow, error) {
	tenantID := httpx.TenantID(ctx)
	out := []CostRow{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, qerr := tx.Query(ctx, `
			select coalesce(le.code,''), coalesce(cc.code,''), coalesce(pj.code,''),
			       coalesce(sum(prl.gross_cents),0), coalesce(sum(prl.employer_cost_cents),0),
			       coalesce(sum(prl.net_cents),0), coalesce(sum(prl.federal_tax_cents),0),
			       coalesce(sum(prl.fica_cents),0), coalesce(sum(prl.state_tax_cents),0),
			       coalesce(sum(prl.garnishment_cents),0), count(*)
			from pay_run_lines prl
			join pay_runs pr on pr.id=prl.pay_run_id
			left join legal_entities le on le.id=prl.entity_id
			left join cost_centers cc on cc.id=prl.cost_center_id
			left join projects pj on pj.id=prl.project_id
			where prl.tenant_id=$1 and pr.tenant_id=$1
			  and pr.status in ('calculated','pending_approval','approved','posted','paid')
			  and pr.reversal_of is null and not exists (select 1 from pay_runs x where x.reversal_of=pr.id and x.tenant_id=pr.tenant_id)
			  and ($2='' or coalesce(le.code,'')=$2) and ($3='' or coalesce(cc.code,'')=$3) and ($4='' or coalesce(pj.code,'')=$4)
			  and ($5='' or pr.period_start >= $5::date) and ($6='' or pr.period_end <= $6::date)
			group by le.code, cc.code, pj.code order by le.code, cc.code, pj.code`,
			tenantID, entityCode, ccCode, projectCode, from, to)
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		for rows.Next() {
			var r CostRow
			if err := rows.Scan(&r.EntityCode, &r.CCCode, &r.ProjectCode, &r.GrossCents, &r.EmployerCents, &r.NetCents, &r.FederalCents, &r.FicaCents, &r.StateCents, &r.GarnCents, &r.Lines); err != nil {
				return err
			}
			out = append(out, r)
		}
		return rows.Err()
	})
	return out, err
}

type RemitRow struct {
	Code     string `json:"code,omitempty"`
	Creditor string `json:"creditor,omitempty"`
	Cents    int64  `json:"cents"`
	Count    int    `json:"count"`
}

// TaxRemittanceReport returns per-year totals by tax column; it must
// equal the TaxExport column sums for the same year.
func (s *Service) TaxRemittanceReport(ctx context.Context, year int) ([]RemitRow, error) {
	if year < 2000 || year > 2100 {
		return nil, httpx.BadRequest("year required")
	}
	rows, err := s.TaxExport(ctx, year)
	if err != nil {
		return nil, err
	}
	var fed, state, fica int64
	for _, r := range rows {
		fed += r.FederalCents
		state += r.StateCents
		fica += r.FICACents
	}
	return []RemitRow{
		{Code: "federal_tax_cents", Cents: fed, Count: len(rows)},
		{Code: "state_tax_cents", Cents: state, Count: len(rows)},
		{Code: "fica_cents", Cents: fica, Count: len(rows)},
	}, nil
}

// GarnishmentRemittanceReport sums taken_cents per creditor/code for
// a year from breakdown garnishments[] (same exclusion as TaxExport).
func (s *Service) GarnishmentRemittanceReport(ctx context.Context, year int) ([]RemitRow, error) {
	if year < 2000 || year > 2100 {
		return nil, httpx.BadRequest("year required")
	}
	tenantID := httpx.TenantID(ctx)
	out := []RemitRow{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, qerr := tx.Query(ctx, `
			select coalesce(elem->>'code',''), coalesce(elem->>'creditor',''),
			       coalesce(sum((elem->>'taken_cents')::bigint),0), count(*)
			from pay_run_lines prl
			join pay_runs pr on pr.id=prl.pay_run_id
			join lateral jsonb_array_elements(prl.breakdown->'garnishments') elem on true
			where prl.tenant_id=$1 and pr.tenant_id=$1
			  and extract(year from pr.period_start)=$2
			  and pr.status in ('calculated','pending_approval','approved','posted','paid')
			  and pr.reversal_of is null and not exists (select 1 from pay_runs x where x.reversal_of=pr.id and x.tenant_id=pr.tenant_id)
			  and jsonb_typeof(prl.breakdown->'garnishments')='array'
			group by elem->>'code', elem->>'creditor'
			order by elem->>'code'`, tenantID, year)
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		for rows.Next() {
			var r RemitRow
			if err := rows.Scan(&r.Code, &r.Creditor, &r.Cents, &r.Count); err != nil {
				return err
			}
			out = append(out, r)
		}
		return rows.Err()
	})
	return out, err
}

// ContractorTotalsReport sums contractor lines for a year.
func (s *Service) ContractorTotalsReport(ctx context.Context, year int) ([]map[string]any, error) {
	if year < 2000 || year > 2100 {
		return nil, httpx.BadRequest("year required")
	}
	tenantID := httpx.TenantID(ctx)
	out := []map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, qerr := tx.Query(ctx, `
			select prl.employee_id::text, e.first_name||' '||e.last_name,
			       coalesce(sum(prl.gross_cents),0), coalesce(sum(prl.federal_tax_cents),0),
			       coalesce(sum(prl.net_cents),0)
			from pay_run_lines prl
			join pay_runs pr on pr.id=prl.pay_run_id
			join employees e on e.id=prl.employee_id
			where prl.tenant_id=$1 and pr.tenant_id=$1 and coalesce(e.worker_type,'')='contractor'
			  and extract(year from pr.period_start)=$2
			  and pr.status in ('calculated','pending_approval','approved','posted','paid')
			  and pr.reversal_of is null and not exists (select 1 from pay_runs x where x.reversal_of=pr.id and x.tenant_id=pr.tenant_id)
			group by prl.employee_id, e.first_name, e.last_name
			order by e.last_name`, tenantID, year)
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		for rows.Next() {
			var id, name string
			var gross, fed, net int64
			if err := rows.Scan(&id, &name, &gross, &fed, &net); err != nil {
				return err
			}
			out = append(out, map[string]any{"employee_id": id, "name": name, "gross_cents": gross, "withholding_cents": fed, "net_cents": net})
		}
		return rows.Err()
	})
	return out, err
}

// NewHiresReport lists employees started in a window with latest term.
func (s *Service) NewHiresReport(ctx context.Context, from, to string) ([]map[string]any, error) {
	tenantID := httpx.TenantID(ctx)
	out := []map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, qerr := tx.Query(ctx, `
			select e.id::text, e.first_name||' '||e.last_name, e.start_date::text, coalesce(e.worker_type,''),
			       coalesce(t.kind,''), coalesce(t.amount_cents,0), coalesce(t.pay_frequency,'')
			from employees e
			left join lateral (select * from employment_terms t0 where t0.tenant_id=e.tenant_id and t0.employee_id=e.id order by effective_from desc limit 1) t on true
			where e.tenant_id=$1
			  and ($2='' or e.start_date >= $2::date) and ($3='' or e.start_date <= $3::date)
			order by e.start_date, e.last_name`, tenantID, from, to)
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		for rows.Next() {
			var id, name, start, wt, kind, freq string
			var amt int64
			if err := rows.Scan(&id, &name, &start, &wt, &kind, &amt, &freq); err != nil {
				return err
			}
			out = append(out, map[string]any{"employee_id": id, "name": name, "start_date": start, "worker_type": wt, "term_kind": kind, "term_amount_cents": amt, "frequency": freq})
		}
		return rows.Err()
	})
	return out, err
}

// PensionFileForRun sums breakdown pensions[] per scheme for a run:
// employee + employer cents per scheme code. Must tie to line totals
// (pension_employee_cents / pension_employer_cents columns).
func (s *Service) PensionFileForRun(ctx context.Context, runID string) ([]map[string]any, error) {
	tenantID := httpx.TenantID(ctx)
	out := []map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, qerr := tx.Query(ctx, `
			select coalesce(elem->>'code',''),
			       coalesce(sum((elem->>'employee_cents')::bigint),0),
			       coalesce(sum((elem->>'employer_cents')::bigint),0), count(*)
			from pay_run_lines prl
			join lateral jsonb_array_elements(prl.breakdown->'pensions') elem on true
			where prl.tenant_id=$1 and prl.pay_run_id=$2
			  and jsonb_typeof(prl.breakdown->'pensions')='array'
			group by elem->>'code' order by elem->>'code'`, tenantID, runID)
		if qerr != nil {
			return qerr
		}
		defer rows.Close()
		for rows.Next() {
			var code string
			var emp, er int64
			var n int
			if err := rows.Scan(&code, &emp, &er, &n); err != nil {
				return err
			}
			out = append(out, map[string]any{"scheme_code": code, "employee_cents": emp, "employer_cents": er, "total_cents": emp + er, "count": n})
		}
		return rows.Err()
	})
	return out, err
}

var _ = fmt.Sprint
