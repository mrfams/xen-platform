package payroll

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/db"
	"flow/api/internal/httpx"
	"flow/api/internal/money"
	"flow/api/internal/outbox"
	"flow/api/internal/rulcalc"
	"flow/api/internal/rules"
)

// Service operates on pay runs.
type Service struct {
	Store *db.Store
	Rules *rules.Service
}

func (s *Service) tenant(ctx context.Context, fn func(pgx.Tx) error) error {
	return s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), fn)
}

// LineView is one calculated employee line.
type LineView struct {
	ID            string `json:"line_id,omitempty"`
	EmployeeID    string `json:"employee_id"`
	Name          string `json:"name"`
	DepartmentID  string `json:"department_id,omitempty"`
	EntityID      string `json:"entity_id,omitempty"`
	CostCenterID  string `json:"cost_center_id,omitempty"`
	ProjectID     string `json:"project_id,omitempty"`
	PositionID    string `json:"position_id,omitempty"`
	GrossCents    int64  `json:"gross_cents"`
	PretaxCents   int64  `json:"pretax_cents"`
	FederalCents  int64  `json:"federal_tax_cents"`
	StateCents    int64  `json:"state_tax_cents"`
	FICACents     int64  `json:"fica_cents"`
	OtherCents    int64  `json:"other_deductions_cents"`
	GarnishmentCents int64 `json:"garnishment_cents"`
	EmployerCents int64  `json:"employer_cost_cents"`
	NetCents      int64  `json:"net_cents"`
	Breakdown     any    `json:"breakdown,omitempty"`
}

type RunView struct {
	ID          string     `json:"id"`
	Label       string     `json:"label"`
	PeriodStart string     `json:"period_start"`
	PeriodEnd   string     `json:"period_end"`
	PayDate     string     `json:"pay_date"`
	Status      string     `json:"status"`
	RunType     string     `json:"run_type,omitempty"`
	Lines       []LineView `json:"lines,omitempty"`
	Totals      any        `json:"totals,omitempty"`
	JournalID   string     `json:"journal_id,omitempty"`
	PayGroupID  string     `json:"pay_group_id,omitempty"`
	Currency    string     `json:"currency,omitempty"`
	ReversalOf  string     `json:"reversal_of,omitempty"`
}

// CreateRun drafts a pay run shell. runType is data: regular,
// off_cycle, bonus or retro. Empty means regular.
func (s *Service) CreateRun(ctx context.Context, label, periodStart, periodEnd, payDate string, runTypes ...string) (string, error) {
	return s.CreateRunForGroup(ctx, label, periodStart, periodEnd, payDate, "", runTypes...)
}

// CreateRunForGroup is CreateRun with an optional pay group id. Empty
// group keeps the legacy behavior (every worker in the tenant).
func (s *Service) CreateRunForGroup(ctx context.Context, label, periodStart, periodEnd, payDate, groupID string, runTypes ...string) (string, error) {
	runType := "regular"
	if len(runTypes) > 0 && runTypes[0] != "" {
		runType = strings.ToLower(runTypes[0])
	}
	switch runType {
	case "regular", "off_cycle", "bonus", "retro":
	default:
		return "", httpx.BadRequest("run_type must be regular, off_cycle, bonus or retro")
	}
	if label == "" {
		label = "Pay run " + periodStart + " to " + periodEnd
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into pay_runs (tenant_id, label, period_start, period_end, pay_date, run_type, pay_group_id, created_by)
			values ($1,$2,$3,$4,$5,$6,nullif($7,'')::uuid,nullif($8,'')::uuid) returning id`,
			httpx.TenantID(ctx), label, periodStart, periodEnd, payDate, runType, groupID, httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "payroll.run.create", "pay_run", id, nil, map[string]any{"label": label, "run_type": runType})
	})
	return id, err
}

// CalcInput is everything calcLine needs for one employee. All tax numbers
// stay in rules; this struct carries only facts and rule expressions.
type CalcInput struct {
	Kind       string // salary | hourly
	AmountCents int64 // annual salary cents, or hourly rate cents
	HoursScheduledHundredths int64 // terms hours_per_period, 0 = unset
	FTEHundredths int64 // 100 = full time
	Freq       string
	StartDate  string
	EndDate    string // "" = still employed
	PeriodStart string
	PeriodEnd   string

	HasTime             bool
	RegularHoursHundredths int64
	OvertimeHoursHundredths int64
	OvertimeMultiplierX100  int64 // 150 = 1.5x

	// Planned shift hours in the period (from the roster). Used for
	// hourly staff when no clocked time entries exist. Kinds split the
	// same way as time entries: overtime at the overtime rate, every
	// other kind at the regular rate.
	HasShifts              bool
	ShiftRegularHundredths int64
	ShiftOvertimeHundredths int64

	AdjEarning   int64
	AdjPretax    int64
	AdjDeduction int64
	AdjEmployer  int64
	UnpaidDays   int // approved unpaid leave days inside the worked window
	PaidLeaves   []PaidLeaveInput
	KindOTHours  []KindOTEarn // night/weekend/on-call etc at own multipliers (rule data)
	LateMinutes  int64        // clock late minutes past grace, this period
	LateDeductBPS int64       // attendance rule bps of the hourly rate
	ClockWorkedHundredths int64 // clocked work minutes in hundredths of hours, 0 = none
	ClockOnCallCallouts int64 // clocked call-outs (kind on_call) in the period

	// YTDTaxableBeforeCents is taxable pay already paid this calendar year,
	// before this period. Rules use it for year caps (e.g. Social Security
	// wage base, FUTA wage base). Zero for the first run of the year. Old
	// rules that ignore it keep working unchanged.
	YTDTaxableBeforeCents int64

	// TYTDBeforeCents is taxable pay already paid since the tax year start
	// that is set in the tenant rule `tax_year_start` (month/day as data).
	// It is 0 for the US calendar year. UK rules use it for PAYE:
	// tax due year-to-date minus tax already paid. Runs before the tax
	// year start still count from that start date.
	TYTDBeforeCents int64

	// Tax already paid since the tax year start (federal column and FICA
	// column). Cumulative rules return tax due to date; calcLine subtracts
	// what was already paid and floors at zero.
	TYDTaxPaidBeforeCents  int64
	TYDFicaPaidBeforeCents int64

	FedExpr   string
	FicaExpr  string
	FutaExpr  string
	StateExpr string // "" = no state tax rule for this tenant
	// Per-person tax profile flags (employee_tax_profiles, data not code).
	// When set, that tax is zero for this person only; employer FICA
	// follows the employee FICA exemption. Other workers are unchanged.
	FedExempt   bool
	FicaExempt  bool
	StateExempt bool
	FutaExempt  bool
	// CumFed makes the federal rule return tax due since the tax year
	// start (UK PAYE); calcLine subtracts prior paid tax. CumFica is the
	// same for the FICA slot; UK NIC is per-period, so it stays false.
	CumFed  bool
	CumFica bool
	// PeriodNo is the count of periods in this tax year including this
	// one (UK PAYE month number). 0 = not set; rule may ignore it.
	PeriodNo int

	// Complete-batch inputs. All amounts are facts; rates stay in rules.
	RunType         string // regular|off_cycle|bonus|retro ("" = regular)
	SupplementalBPS int64  // flat federal bps for off-cycle/bonus/retro, 0 = normal rules
	NetFloorCents   int64  // rule net_pay_floor: garnishments never drive net below this
	GarnFloorCents  int64  // rule garnishment_floor: protected disposable pay per period
	RetroCents      int64  // retroactive earning adjustments (taxable this period)
	Benefits        []BenefitInput
	Components      []ComponentInput
	Garnishments    []GarnInput
	Pensions        []PensionInput
	Loans           []LoanInput
	// WorkerKind is data from employees.worker_type ("" = employee).
	// ChangeDate/SettleDateCentsFloorCents: money floor for this line
	// (minimum wage rule data, cents per worked hour worked-hundredths
	// is in FloorCentsPerHour). 0 = no floor rule for this person.
	WorkerKind              string
	LoanFloorCents          int64
	FloorCentsPerHour       int64  // minimum-wage floor, cents per hour (rule data), 0 = none
	FloorMode               string // topup|block|warn, "" = none
	ContractorExpr          string // contractor withholding rule expression, "" = normal rules
	EquityTaxCents          int64  // tax on equity vest events this period (sell-to-cover)
	EquityVestCents         int64  // vest value this period
	EquityCode              string
}

// PaidLeaveInput is one approved paid-leave type with its days inside
// the period (leave_types as data). CountsWorked means the days also
// shrink the worked window, so pay is built as worked pay plus paid
// leave pay at PaidBPS.
type PaidLeaveInput struct {
	Code         string
	Days         int
	PaidBPS      int64
	CountsWorked bool
}

// KindOTEarn is hours in one named kind at its own multiplier.
type KindOTEarn struct {
	Kind          string
	HoursHundredths int64
	MultX100      int64
}

// BenefitInput is one active benefit enrollment for the period.
type BenefitInput struct {
	Code            string
	Kind            string // pretax|deduction|employer_cost (employee side)
	CalcType        string // fixed|pct_gross|pct_taxable
	EmployeeCents   int64
	EmployeeBPS     int64
	EmployerCents   int64
	EmployerBPS     int64
	AnnualCapCents  int64 // 0 = no cap
	PaidToDateCents int64 // employee amount already taken this calendar year
	WaitingDays     int   // days from effective_from before charges start
}

// ComponentInput is one recurring pay component for the period.
type ComponentInput struct {
	Code        string
	Kind        string // earning|pretax|deduction|employer_cost
	CalcType    string // fixed|pct_gross|pct_base
	AmountCents int64
	PctBPS      int64
	TaxFree     bool // earning paid but excluded from taxable pay (data flag)
}

// PensionInput is one active pension enrollment, priced in calcLine.
// SalarySacrifice means the employee share reduces taxable pay.
type PensionInput struct {
	Code            string
	EmployeeBPS     int64
	EmployerBPS     int64
	SalarySacrifice bool
}

// LoanInput is one active salary loan or advance for the period.
type LoanInput struct {
	Code           string
	PrincipalCents int64
	FixedCents     int64 // fixed recovery per period (0 = use PctBPS of disposable)
	PctBPS         int64 // recovery as bps of disposable pay (fallback when FixedCents is 0)
	RecoveredCents int64 // already recovered from prior runs
}

// GarnInput is one active garnishment order for the period.
type GarnInput struct {
	Code              string
	Creditor          string
	Priority          int
	CalcType          string // fixed|pct_disposable
	AmountCents       int64
	PctBPS            int64
	PerPeriodCapCents int64 // 0 = no per-period cap
	TotalCapCents     int64 // 0 = no total cap
	PaidToDateCents   int64
}

// Calculate computes every employee line using tenant rules (packs).
// Tax math: deterministic integer cents. Rules supply rates/bands as data.
func (s *Service) Calculate(ctx context.Context, runID string) (RunView, error) {
	tenantID := httpx.TenantID(ctx)
	var ps, pe, payDate, status, label, runType, groupID string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select label, period_start::text, period_end::text, pay_date::text, status, coalesce(run_type,'regular'), coalesce(pay_group_id::text,'')
			from pay_runs where id=$1 and tenant_id=$2`, runID, tenantID).Scan(&label, &ps, &pe, &payDate, &status, &runType, &groupID)
		if qerr != nil {
			return httpx.NotFound("pay run not found")
		}
		if status != "draft" && status != "calculated" {
			return httpx.Conflict("run in status " + status + " cannot be recalculated")
		}
		tCountry := tenantCountry(ctx, tx, tenantID)
		fedExpr, fedVer, _ := loadRuleFor(ctx, tx, s, "us_federal_tax", tCountry)
		cumFed := false
		if fedExpr == "" {
			fedExpr, fedVer, _ = loadRuleFor(ctx, tx, s, "uk_paye", tCountry)
			cumFed = fedExpr != ""
		}
		if fedExpr == "" {
			// Gambia PAYE is a monthly non-cumulative table (GRA).
			fedExpr, fedVer, _ = loadRuleFor(ctx, tx, s, "gm_paye", tCountry)
		}
		ficaExpr, _, _ := loadRuleFor(ctx, tx, s, "us_fica", tCountry)
		if ficaExpr == "" {
			// UK employee NIC is per-period, never cumulative.
			ficaExpr, _, _ = loadRuleFor(ctx, tx, s, "uk_employee_nic", tCountry)
		}
		if ficaExpr == "" {
			// Gambia employee NPF: 5% of basic (SSHFC).
			ficaExpr, _, _ = loadRuleFor(ctx, tx, s, "gm_employee_npf", tCountry)
		}
		futaExpr, _, _ := loadRuleFor(ctx, tx, s, "us_futa", tCountry)
		if futaExpr == "" {
			futaExpr, _, _ = loadRuleFor(ctx, tx, s, "uk_employer_nic", tCountry)
		}
		if futaExpr == "" {
			// Gambia employer NPF: 10% of basic (SSHFC).
			futaExpr, _, _ = loadRuleFor(ctx, tx, s, "gm_employer_npf", tCountry)
		}
		stateExpr, _, _ := loadRuleFor(ctx, tx, s, "us_state_tax", tCountry) // optional; missing = 0
		_ = fedVer
		otMult := s.overtimeMultiplier(ctx, tx)
		kindMults := s.kindMults(ctx, tx)
		suppBPS := s.supplementalBPS(ctx, tx)
		netFloor := s.paramFloor(ctx, tx, "net_pay_floor")
		garnFloor := s.paramFloor(ctx, tx, "garnishment_floor")
		// Phase 4 data rules. Contractor withholding expr, minimum wage
		// floor {cents_per_hour, mode}, loan floor {amount_cents}.
		contractorExpr, _, _ := loadRuleFor(ctx, tx, s, "contractor_withholding", tCountry)
		floorHour, floorMode := s.minimumWageParams(ctx, tx)
		loanFloor := s.paramFloor(ctx, tx, "loan_floor")
		// Pay group facts. Empty group = legacy behavior for everyone.
		var gEntity, gFreq, gWorkerType string
		if groupID != "" {
			_ = tx.QueryRow(ctx, `select coalesce(entity_id::text,''), frequency, worker_type from pay_groups where id=$1 and tenant_id=$2`, groupID, tenantID).Scan(&gEntity, &gFreq, &gWorkerType)
		}

		rows, err := tx.Query(ctx, `
			select e.id, e.first_name, e.last_name, e.start_date::text, coalesce(e.end_date::text,''),
			       t.kind, t.amount_cents, coalesce(t.hours_per_period::text,''), coalesce(t.fte::text,'1'), t.pay_frequency,
			       coalesce(e.worker_type,''), coalesce(e.legal_entity_id::text,''), coalesce(e.pay_group_id::text,''), coalesce(e.date_of_birth::text,'')
			from employees e
			left join lateral (
			  select * from employment_terms
			  where tenant_id=e.tenant_id and employee_id=e.id and effective_from <= $2::date
			  order by effective_from desc limit 1
			) t on true
			where e.tenant_id=$1 and e.start_date <= $2::date
			  and (e.end_date is null or e.end_date >= $3::date)
			  and ($4='' or e.pay_group_id::text=$4
			       or (e.pay_group_id is null
			           and ($5='' or e.legal_entity_id::text=$5)
			           and ($6='' or t.pay_frequency=$6)
			           and ($7='' or e.worker_type=$7)))`, tenantID, pe, ps, groupID, gEntity, gFreq, gWorkerType)
		if err != nil {
			return err
		}
		type empRow struct {
			id, first, last, start, end, kind, hours, fte, freq string
			workerKind, entityID, groupID, dob string
			amount                                               int64
		}
		var emps []empRow
		for rows.Next() {
			var e empRow
			var kind, hours, fte, freq *string
			var amt *int64
			if err := rows.Scan(&e.id, &e.first, &e.last, &e.start, &e.end, &kind, &amt, &hours, &fte, &freq, &e.workerKind, &e.entityID, &e.groupID, &e.dob); err != nil {
				rows.Close()
				return err
			}
			if kind != nil {
				e.kind = *kind
				e.amount = *amt
				if hours != nil {
					e.hours = *hours
				}
				if fte != nil {
					e.fte = *fte
				}
				if freq != nil {
					e.freq = *freq
				}
			}
			emps = append(emps, e)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}

		// Clear previous draft lines. Adjustments consumed by this run stay
		// attached to it, so a recalculation includes them again below.
		if _, err := tx.Exec(ctx, `delete from pay_run_lines where pay_run_id=$1 and tenant_id=$2`, runID, tenantID); err != nil {
			return err
		}

		var totals = map[string]int64{}
		for _, e := range emps {
			in := CalcInput{
				Kind: e.kind, AmountCents: e.amount,
				HoursScheduledHundredths: parseHundredths(e.hours, 0),
				FTEHundredths:            fteHundredths(e.fte),
				Freq: e.freq, StartDate: e.start, EndDate: e.end,
				PeriodStart: ps, PeriodEnd: pe,
				OvertimeMultiplierX100: otMult,
				FedExpr: fedExpr, FicaExpr: ficaExpr, FutaExpr: futaExpr, StateExpr: stateExpr, CumFed: cumFed,
				RunType: runType, SupplementalBPS: suppBPS, NetFloorCents: netFloor, GarnFloorCents: garnFloor,
				WorkerKind: e.workerKind, FloorCentsPerHour: floorHour, FloorMode: floorMode, ContractorExpr: contractorExpr, LoanFloorCents: loanFloor,
			}
			// Per-person tax profile flags for this employee (missing row = none).
			_ = tx.QueryRow(ctx, `
				select fed_exempt, fica_exempt, state_exempt, futa_exempt
				from employee_tax_profiles where tenant_id=$1 and employee_id=$2`, tenantID, e.id).Scan(
				&in.FedExempt, &in.FicaExempt, &in.StateExempt, &in.FutaExempt)
			// Time entries in the period.
			var regH, otH string
			var tcount int
			// Base hours are regular only. Named kinds (night, weekend,
			// on-call) pay through loadKindOT at their own multipliers,
			// so they must not also sit in regular hours here.
			qerr := tx.QueryRow(ctx, `
				select count(*),
				       coalesce(sum(hours) filter (where kind = 'regular'),0)::text,
				       coalesce(sum(hours) filter (where kind = 'overtime'),0)::text
				from time_entries where tenant_id=$1 and employee_id=$2
				  and status = 'approved'
				  and work_date between $3::date and $4::date`, tenantID, e.id, ps, pe).Scan(&tcount, &regH, &otH)
			if qerr != nil {
				return qerr
			}
			if tcount > 0 {
				in.HasTime = true
				in.RegularHoursHundredths = parseHundredths(regH, 0)
				in.OvertimeHoursHundredths = parseHundredths(otH, 0)
			}
			// Planned shift hours in the period. Used when the employee
			// has no clocked time entries (see calcLine priority order).
			var sRegH, sOtH string
			var scount int
							// Base shift hours are regular only; named kinds pay
				// through loadKindOT. Overtime kind stays here.
				qerr = tx.QueryRow(ctx, `
					select count(*),
				       coalesce(sum(hours) filter (where kind = 'regular'),0)::text,
				       coalesce(sum(hours) filter (where kind = 'overtime'),0)::text
				from shifts where tenant_id=$1 and employee_id=$2
				  and work_date between $3::date and $4::date`, tenantID, e.id, ps, pe).Scan(&scount, &sRegH, &sOtH)
			if qerr != nil {
				return qerr
			}
			if scount > 0 {
				in.HasShifts = true
				in.ShiftRegularHundredths = parseHundredths(sRegH, 0)
				in.ShiftOvertimeHundredths = parseHundredths(sOtH, 0)
			}
			// Year-to-date taxable pay before this period, for rules with
			// year caps. Voided and reversed originals are excluded;
			// correction runs carry negated lines and count negative.
			// Taxable pay means gross minus pretax minus tax-free
			// earnings. The stored breakdown carries the exact taxable
			// amount per line; fall back to gross-pretax for old lines.
			qerr = tx.QueryRow(ctx, `
				select coalesce(sum(coalesce(
				  nullif(prl.breakdown->>'taxable_cents','')::bigint,
				  prl.gross_cents - prl.pretax_cents)),0)
				from pay_run_lines prl join pay_runs pr on pr.id=prl.pay_run_id
				where prl.tenant_id=$1 and prl.employee_id=$2
				  and pr.tenant_id=$1 and pr.id <> $4::uuid
				  and pr.period_start >= date_trunc('year', $3::date)::date
				  and pr.period_start < $3::date
				  and pr.status in ('calculated','pending_approval','approved','posted','paid')`,
				tenantID, e.id, ps, runID).Scan(&in.YTDTaxableBeforeCents)
			if qerr != nil {
				return qerr
			}
			if in.YTDTaxableBeforeCents < 0 {
				in.YTDTaxableBeforeCents = 0
			}
			// Tax-year-to-date before this period. The start month/day come
			// from rule `tax_year_start` params ({start_month,start_day});
			// no start rule means the calendar year (same as YTD above).
			sm, sd := s.taxYearStartMD(ctx, tx)
			tyStart := taxYearStart(ps, sm, sd)
			// Tax period number: pay periods since the tax year start,
			// including this one (UK PAYE month 1..12). Counted from
			// prior runs since the tax year start, so a mid-year joiner
			// gets the right allowance slice for the months that pass.
			var priorPeriods int
			_ = tx.QueryRow(ctx, `
				select count(*) from pay_runs pr
				join pay_run_lines prl on prl.pay_run_id=pr.id and prl.employee_id=$2
				where pr.tenant_id=$1 and pr.id <> $5::uuid
				  and pr.period_start >= $3::date and pr.period_start < $4::date
				  and pr.status in ('calculated','pending_approval','approved','posted','paid')`,
				tenantID, e.id, tyStart, ps, runID).Scan(&priorPeriods)
			in.PeriodNo = priorPeriods + 1
			qerr = tx.QueryRow(ctx, `
				select coalesce(sum(prl.gross_cents - prl.pretax_cents),0),
				       coalesce(sum(prl.federal_tax_cents),0),
				       coalesce(sum(prl.fica_cents),0)
				from pay_run_lines prl join pay_runs pr on pr.id=prl.pay_run_id
				where prl.tenant_id=$1 and prl.employee_id=$2
				  and pr.tenant_id=$1 and pr.id <> $5::uuid
				  and pr.period_start >= $3::date and pr.period_start < $4::date
				  and pr.status in ('calculated','pending_approval','approved','posted','paid')`,
				tenantID, e.id, tyStart, ps, runID).Scan(&in.TYTDBeforeCents, &in.TYDTaxPaidBeforeCents, &in.TYDFicaPaidBeforeCents)
			if qerr != nil {
				return qerr
			}
			if in.TYTDBeforeCents < 0 {
				in.TYTDBeforeCents = 0
			}
			if in.TYDTaxPaidBeforeCents < 0 {
				in.TYDTaxPaidBeforeCents = 0
			}
			if in.TYDFicaPaidBeforeCents < 0 {
				in.TYDFicaPaidBeforeCents = 0
			}
			// Benefits, components and garnishments active in the period.
			// Paid-to-date sums prior lines this calendar year (benefit caps
			// and garnishment totals). Values come from breakdown JSON.
			// Recurring benefits, components and garnishments belong to
			// regular runs. Off-cycle, bonus and retro runs pay only the
			// amounts named for them (adjustments), taxed at the
			// supplemental flat rate when a rule sets one.
			if runType == "regular" {
				in.Benefits = s.loadBenefits(ctx, tx, tenantID, e.id, ps, pe)
				in.Components = s.loadComponents(ctx, tx, tenantID, e.id, ps, pe)
				in.Garnishments = s.loadGarnishments(ctx, tx, tenantID, e.id, ps, pe)
				in.Pensions = s.loadPensions(ctx, tx, tenantID, e.id, ps, pe)
				if len(in.Pensions) == 0 {
					in.Pensions = s.autoEnrol(ctx, tx, tenantID, autoEmp{id: e.id, kind: e.kind, workerKind: e.workerKind, dob: e.dob, freq: e.freq, amount: e.amount}, ps, pe)
				}
				in.Loans = s.loadLoans(ctx, tx, tenantID, e.id, ps, pe, loanFloor)
				in.EquityTaxCents, in.EquityVestCents, in.EquityCode = s.loadEquity(ctx, tx, tenantID, e.id, ps, pe)
				if runType == "regular" {
					in.PaidLeaves = s.loadPaidLeaves(ctx, tx, tenantID, e.id, ps, pe, ps, pe)
					in.KindOTHours = s.loadKindOT(ctx, tx, tenantID, e.id, ps, pe, kindMults, otMult)
				}
				// Clock punches: worked minutes and late minutes past grace.
				if runType == "regular" {
					var workMin, lateMin, calloutMin int64
					qerr = tx.QueryRow(ctx, `
						select coalesce(sum(work_minutes),0),
						       coalesce(sum(greatest(late_minutes - coalesce((select grace_minutes from attendance_rules where tenant_id=$1 and code='default'),0),0)),0)
						from clock_punches where tenant_id=$1 and employee_id=$2
						  and punch_in::date between $3::date and $4::date`, tenantID, e.id, ps, pe).Scan(&workMin, &lateMin)
					if qerr == nil {
						in.ClockWorkedHundredths = workMin * 100 / 60
						in.LateMinutes = lateMin
						// Deduction rate from the default attendance rule.
						var db int64
						_ = tx.QueryRow(ctx, `select deduct_bps from attendance_rules where tenant_id=$1 and code='default'`, tenantID).Scan(&db)
						in.LateDeductBPS = db
						_ = calloutMin
					}
				}
			}
			// Approved unpaid leave days inside the worked window.
			qerr = tx.QueryRow(ctx, `
				select coalesce(sum(
				  least(l.end_date, $4::date, coalesce($6::date, $4::date))
				  - greatest(l.start_date, $3::date, $5::date) + 1),0)
				from leave_requests l
				where l.tenant_id=$1 and l.employee_id=$2 and l.kind='unpaid' and l.status='approved'
				  and l.start_date <= $4::date and l.end_date >= $3::date
				  and least(l.end_date, $4::date, coalesce($6::date, $4::date))
				    >= greatest(l.start_date, $3::date, $5::date)`,
				tenantID, e.id, ps, pe, e.start, nullIfEmpty(e.end)).Scan(&in.UnpaidDays)
			if qerr != nil {
				return qerr
			}
			// Adjustments effective in the period, not yet consumed, plus
			// adjustments this same run already consumed (recalculation).
			adjRows, err := tx.Query(ctx, `
				select id, kind, amount_cents, coalesce(code,'') from pay_adjustments
				where tenant_id=$1 and employee_id=$2
				  and effective_date between $3::date and $4::date
				  and (consumed_run_id is null or consumed_run_id=$5::uuid)
				order by effective_date, created_at`, tenantID, e.id, ps, pe, runID)
			if err != nil {
				return err
			}
			var adjIDs []string
			for adjRows.Next() {
				var id, kind, code string
				var amt int64
				if err := adjRows.Scan(&id, &kind, &amt, &code); err != nil {
					adjRows.Close()
					return err
				}
				adjIDs = append(adjIDs, id)
				if code == "retro" && kind == "earning" {
					in.RetroCents += amt
					continue
				}
				switch kind {
				case "earning":
					in.AdjEarning += amt
				case "pretax":
					in.AdjPretax += amt
				case "deduction":
					in.AdjDeduction += amt
				case "employer_cost":
					in.AdjEmployer += amt
				}
			}
			adjRows.Close()
			if err := adjRows.Err(); err != nil {
				return err
			}

			line, err := calcLine(in)
			if err != nil {
				return err
			}
			line.EmployeeID = e.id
			line.Name = e.first + " " + e.last
			// Assignment snapshot at period start (latest effective_from <= ps,
			// else the employee current columns). Drives cost splits and the
			// payroll journal dimensions at posting time.
			var snapDept, snapEnt, snapCC, snapProj, snapPos string
			_ = tx.QueryRow(ctx, `
				select coalesce(a.department_id::text, coalesce(e.department_id::text,'')),
				  coalesce(a.entity_id::text, coalesce(e.legal_entity_id::text,'')),
				  coalesce(a.cost_center_id::text, coalesce(e.cost_center_id::text,'')),
				  coalesce(a.project_id::text, coalesce(e.project_id::text,'')),
				  coalesce(a.position_id::text, coalesce(e.position_id::text,''))
				from employees e
				left join lateral (
				  select * from employee_assignments
				  where tenant_id=$1 and employee_id=e.id and effective_from <= $4::date
				    and (effective_to is null or effective_to >= $4::date)
				  order by effective_from desc limit 1
				) a on true
				where e.id=$2 and e.tenant_id=$3`, tenantID, e.id, tenantID, ps).Scan(
				&snapDept, &snapEnt, &snapCC, &snapProj, &snapPos)
			line.DepartmentID, line.EntityID, line.CostCenterID, line.ProjectID, line.PositionID = snapDept, snapEnt, snapCC, snapProj, snapPos
			breakdown, _ := json.Marshal(line.Breakdown)
			var newLineID string
			err = tx.QueryRow(ctx, `
				insert into pay_run_lines (tenant_id, pay_run_id, employee_id, gross_cents, pretax_cents,
				  federal_tax_cents, state_tax_cents, fica_cents, other_deductions_cents, garnishment_cents, employer_cost_cents, net_cents, breakdown,
				  department_id, entity_id, cost_center_id, project_id, position_id)
				values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,nullif($14,'')::uuid,nullif($15,'')::uuid,nullif($16,'')::uuid,nullif($17,'')::uuid,nullif($18,'')::uuid) returning id`,
				tenantID, runID, e.id, line.GrossCents, line.PretaxCents, line.FederalCents, line.StateCents,
				line.FICACents, line.OtherCents, line.GarnishmentCents, line.EmployerCents, line.NetCents, breakdown,
				line.DepartmentID, line.EntityID, line.CostCenterID, line.ProjectID, line.PositionID).Scan(&newLineID)
			if err != nil {
				return err
			}
			// Mid-period assignment changes: cost segments for posting.
			if err := s.writeSplits(ctx, tx, tenantID, newLineID, e.id, ps, pe); err != nil {
				return err
			}
			// Consume equity vest events priced into this line.
			if in.EquityVestCents > 0 {
				if _, err := tx.Exec(ctx, `update equity_events set consumed_run_id=$2 where tenant_id=$1 and employee_id=$3 and consumed_run_id is null and effective_date between $4::date and $5::date`, tenantID, runID, e.id, ps, pe); err != nil {
					return err
				}
			}
			// Consume adjustments with this run (once, ever).
			for _, id := range adjIDs {
				if _, err := tx.Exec(ctx, `
					update pay_adjustments set consumed_run_id=$2
					where id=$1 and tenant_id=$3 and (consumed_run_id is null or consumed_run_id=$2)`,
					id, runID, tenantID); err != nil {
					return err
				}
			}
			totals["gross_cents"] += line.GrossCents
			totals["pretax_cents"] += line.PretaxCents
			totals["federal_tax_cents"] += line.FederalCents
			totals["state_tax_cents"] += line.StateCents
			totals["fica_cents"] += line.FICACents
			totals["other_deductions_cents"] += line.OtherCents
			totals["garnishment_cents"] += line.GarnishmentCents
			totals["employer_cost_cents"] += line.EmployerCents
			totals["net_cents"] += line.NetCents
		}
		_ = payDate
		totalsJSON, _ := json.Marshal(totals)
		_, err = tx.Exec(ctx, `update pay_runs set status='calculated', totals=$2 where id=$1`, runID, totalsJSON)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, tenantID, "payroll.run.calculate", "pay_run", runID, nil, totals)
	})
	if err != nil {
		return RunView{}, err
	}
	return s.GetRun(ctx, runID)
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// taxYearStartMD reads rule tax_year_start params ({start_month,start_day}).
// Missing rule or bad params mean the calendar year (1 January).
func (s *Service) taxYearStartMD(ctx context.Context, tx pgx.Tx) (int, int) {
	_, params, _, err := s.Rules.ActiveExpression(ctx, tx, "tax_year_start")
	if err != nil || len(params) == 0 {
		return 1, 1
	}
	var p struct {
		StartMonth int `json:"start_month"`
		StartDay   int `json:"start_day"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.StartMonth < 1 || p.StartMonth > 12 || p.StartDay < 1 || p.StartDay > 31 {
		return 1, 1
	}
	return p.StartMonth, p.StartDay
}

// taxYearStart returns the most recent tax year start (month/day) on or
// before date. Pure date math, like PeriodForDate.
func taxYearStart(date string, month int, day int) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	start := time.Date(t.Year(), time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if t.Before(start) {
		start = time.Date(t.Year()-1, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	}
	return start.Format("2006-01-02")
}

// cumulativeRules reports whether the federal or FICA rule is a cumulative
// tax-year rule (UK PAYE / NIC). Kept for tests and future rule kinds.
func cumulativeRules(fedUK, ficaUK bool) bool { return fedUK || ficaUK }

func fteHundredths(s string) int64 {
	v := parseHundredths(s, 100)
	if v <= 0 {
		return 100
	}
	if v > 100 {
		return 100
	}
	return v
}

// overtimeMultiplier reads rule overtime_multiplier params (multiplier_x100).
// Missing rule or missing param means the common 1.5x default (150).
func (s *Service) overtimeMultiplier(ctx context.Context, tx pgx.Tx) int64 {
	_, params, _, err := s.Rules.ActiveExpression(ctx, tx, "overtime_multiplier")
	if err != nil || len(params) == 0 {
		return 150
	}
	var p struct {
		MultiplierX100 int64 `json:"multiplier_x100"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.MultiplierX100 <= 0 {
		return 150
	}
	return p.MultiplierX100
}

// supplementalBPS reads rule supplemental_tax_bps params (bps).
// Missing rule or bad params mean 0 (normal income tax rules apply).
func (s *Service) supplementalBPS(ctx context.Context, tx pgx.Tx) int64 {
	_, params, _, err := s.Rules.ActiveExpression(ctx, tx, "supplemental_tax_bps")
	if err != nil || len(params) == 0 {
		return 0
	}
	var p struct {
		BPS int64 `json:"bps"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.BPS < 0 {
		return 0
	}
	return p.BPS
}

// paramFloor reads a cents floor from a rule params {amount_cents}.
// Missing rule means 0. Used for net_pay_floor and garnishment_floor.
func (s *Service) paramFloor(ctx context.Context, tx pgx.Tx, code string) int64 {
	_, params, _, err := s.Rules.ActiveExpression(ctx, tx, code)
	if err != nil || len(params) == 0 {
		return 0
	}
	var p struct {
		AmountCents int64 `json:"amount_cents"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.AmountCents < 0 {
		return 0
	}
	return p.AmountCents
}

// loadBenefits returns active enrollments overlapping the period, with
// employee amounts already taken this calendar year (from breakdown).
func (s *Service) loadBenefits(ctx context.Context, tx pgx.Tx, tenantID, employeeID, ps, pe string) []BenefitInput {
	rows, err := tx.Query(ctx, `
		select p.code, p.kind, e.calc_type, e.employee_cents, e.employee_bps,
		       e.employer_cents, e.employer_bps, e.annual_cap_cents, e.waiting_days, e.effective_from::text
		from benefit_enrollments e join benefit_plans p on p.id=e.plan_id
		where e.tenant_id=$1 and e.employee_id=$2 and e.status='active' and p.active=true
		  and e.effective_from <= $4::date and (e.effective_to is null or e.effective_to >= $3::date)
		order by p.code`, tenantID, employeeID, ps, pe)
	if err != nil {
		return nil
	}
	var out []BenefitInput
	for rows.Next() {
		var b BenefitInput
		var effFrom string
		if err := rows.Scan(&b.Code, &b.Kind, &b.CalcType, &b.EmployeeCents, &b.EmployeeBPS, &b.EmployerCents, &b.EmployerBPS, &b.AnnualCapCents, &b.WaitingDays, &effFrom); err != nil {
			rows.Close()
			return nil
		}
		// Waiting period: charges start only after effective_from +
		// waiting_days. Periods ending before that date pay zero.
		if b.WaitingDays > 0 && addDays(effFrom, b.WaitingDays) > pe {
			b.EmployeeCents, b.EmployeeBPS, b.EmployerCents, b.EmployerBPS = 0, 0, 0, 0
		}
		out = append(out, b)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil
	}
	// paidToDate runs new queries on this connection, so it must run only
	// after the enrollment rows above are closed.
	for i := range out {
		out[i].PaidToDateCents = paidToDate(ctx, tx, tenantID, employeeID, ps, "benefits", out[i].Code, "employee_cents")
	}
	return out
}

func (s *Service) loadComponents(ctx context.Context, tx pgx.Tx, tenantID, employeeID, ps, pe string) []ComponentInput {
	rows, err := tx.Query(ctx, `
		select code, kind, calc_type, amount_cents, pct_bps, tax_free from pay_components
		where tenant_id=$1 and employee_id=$2 and status='active'
		  and effective_from <= $4::date and (effective_to is null or effective_to >= $3::date)
		order by code`, tenantID, employeeID, ps, pe)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []ComponentInput
	for rows.Next() {
		var c ComponentInput
		if err := rows.Scan(&c.Code, &c.Kind, &c.CalcType, &c.AmountCents, &c.PctBPS, &c.TaxFree); err != nil {
			return nil
		}
		out = append(out, c)
	}
	return out
}

// loadPensions returns active pension enrollments overlapping the
// period. Rates come from the enrollment row (scheme rate copied at
// enrolment, then editable per person), never from code.
func (s *Service) loadPensions(ctx context.Context, tx pgx.Tx, tenantID, employeeID, ps, pe string) []PensionInput {
	rows, err := tx.Query(ctx, `
		select s.code, e.employee_bps, e.employer_bps, e.salary_sacrifice
		from pension_enrollments e join pension_schemes s on s.id=e.scheme_id
		where e.tenant_id=$1 and e.employee_id=$2 and e.status='active' and s.active=true
		  and e.effective_from <= $4::date and (e.effective_to is null or e.effective_to >= $3::date)
		order by s.code`, tenantID, employeeID, ps, pe)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []PensionInput
	for rows.Next() {
		var p PensionInput
		if err := rows.Scan(&p.Code, &p.EmployeeBPS, &p.EmployerBPS, &p.SalarySacrifice); err != nil {
			return nil
		}
		out = append(out, p)
	}
	return out
}

// loadLoans returns active loans overlapping the period with recovered
// amounts summed from prior payslip breakdowns (ALL history, not just
// this calendar year: a loan balance survives year end).
func (s *Service) loadLoans(ctx context.Context, tx pgx.Tx, tenantID, employeeID, ps, pe string, floor int64) []LoanInput {
	_ = floor
	rows, err := tx.Query(ctx, `
		select code, principal_cents, coalesce(fixed_cents, per_period_cents, 0), pct_bps from employee_loans
		where tenant_id=$1 and employee_id=$2 and status='active'
		  and effective_from <= $4::date and (effective_to is null or effective_to >= $3::date)
		order by code`, tenantID, employeeID, ps, pe)
	if err != nil {
		return nil
	}
	var out []LoanInput
	for rows.Next() {
		var ln LoanInput
		if err := rows.Scan(&ln.Code, &ln.PrincipalCents, &ln.FixedCents, &ln.PctBPS); err != nil {
			rows.Close()
			return nil
		}
		out = append(out, ln)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil
	}
	for i := range out {
		out[i].RecoveredCents = loanRecoveredToDate(ctx, tx, tenantID, employeeID, out[i].Code)
	}
	return out
}

// loanRecoveredToDate sums recovered_cents for one loan code across all
// prior runs (any year). Runs after loan rows are closed.
func loanRecoveredToDate(ctx context.Context, tx pgx.Tx, tenantID, employeeID, code string) int64 {
	var total int64
	qerr := tx.QueryRow(ctx, `
		select coalesce(sum((elem->>'recovered_cents')::bigint),0)
		from pay_run_lines prl
		join pay_runs pr on pr.id=prl.pay_run_id
		join lateral jsonb_array_elements(prl.breakdown->'loans') elem on true
		where prl.tenant_id=$1 and prl.employee_id=$2 and pr.tenant_id=$1
		  and elem->>'code'=$3
		  and pr.status in ('calculated','pending_approval','approved','posted','paid')
		  and jsonb_typeof(prl.breakdown->'loans')='array'`, tenantID, employeeID, code).Scan(&total)
	if qerr != nil || total < 0 {
		return 0
	}
	return total
}

// loadEquity prices vest events effective in the period with their
// tax rule (sell-to-cover): returns tax cents to deduct, total vest
// value, and the first event code. Rule expressions are data.
func (s *Service) loadEquity(ctx context.Context, tx pgx.Tx, tenantID, employeeID, ps, pe string) (int64, int64, string) {
	rows, err := tx.Query(ctx, `
		select code, vest_value_cents, tax_rule from equity_events
		where tenant_id=$1 and employee_id=$2 and consumed_run_id is null
		  and effective_date between $3::date and $4::date
		order by effective_date, code`, tenantID, employeeID, ps, pe)
	if err != nil {
		return 0, 0, ""
	}
	type ev struct {
		code, rule string
		vest       int64
	}
	var evs []ev
	for rows.Next() {
		var e ev
		if err := rows.Scan(&e.code, &e.vest, &e.rule); err != nil {
			rows.Close()
			return 0, 0, ""
		}
		evs = append(evs, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, 0, ""
	}
	var tax, vest int64
	code := ""
	for _, e := range evs {
		vest += e.vest
		if code == "" {
			code = e.code
		}
		if e.rule == "" {
			continue
		}
		expr, _, _, rerr := s.Rules.ActiveExpression(ctx, tx, e.rule)
		if rerr != nil || expr == "" {
			continue
		}
		v, verr := rulcalc.EvalCents(expr, rulcalc.Input{
			"gross_cents": float64(e.vest), "taxable_cents": float64(e.vest),
			"vest_cents": float64(e.vest), "annual_gross_cents": float64(e.vest),
		})
		if verr == nil && v > 0 {
			tax += v
		}
	}
	return tax, vest, code
}

// minimumWageParams reads rule `minimum_wage` params {cents_per_hour,
// mode}. Missing rule = no floor.
func (s *Service) minimumWageParams(ctx context.Context, tx pgx.Tx) (int64, string) {
	_, params, _, err := s.Rules.ActiveExpression(ctx, tx, "minimum_wage")
	if err != nil || len(params) == 0 {
		return 0, ""
	}
	var p struct {
		CentsPerHour int64  `json:"cents_per_hour"`
		Mode         string `json:"mode"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.CentsPerHour <= 0 {
		return 0, ""
	}
	mode := p.Mode
	switch mode {
	case "topup", "block", "warn":
	default:
		mode = "warn"
	}
	return p.CentsPerHour, mode
}

// loadPaidLeaves sums approved leave days per kind inside the period,
// joined to leave_types for the paid percent. Kinds with no type row
// keep old behavior: 100 percent and days count as worked (except the
// legacy unpaid kind, which Calculate still handles separately).
func paidLeaveOverlap(ps, pe, effStart, effEnd string) string {
	_ = ps
	_ = pe
	_ = effStart
	_ = effEnd
	return `
		select l.kind,
		       sum(least(l.end_date, $4::date, coalesce($6::date, $4::date))
		           - greatest(l.start_date, $3::date, $5::date) + 1)::int,
		       coalesce(lt.paid_bps, 10000), coalesce(lt.counts_worked, 0) = 1
		from leave_requests l
		left join leave_types lt on lt.tenant_id=l.tenant_id and lt.code=l.kind
		where l.tenant_id=$1 and l.employee_id=$2 and l.status='approved'
		  and l.kind <> 'unpaid'
		  and l.start_date <= $4::date and l.end_date >= $3::date
		  and least(l.end_date, $4::date, coalesce($6::date, $4::date))
		      >= greatest(l.start_date, $3::date, $5::date)
		group by l.kind, lt.paid_bps, lt.counts_worked`
}

func (s *Service) loadPaidLeaves(ctx context.Context, tx pgx.Tx, tenantID, employeeID, ps, pe, effStart, effEnd string) []PaidLeaveInput {
	// Missing leave_types table (old DB) returns nil: old behavior kept.
	rows, err := tx.Query(ctx, paidLeaveOverlap(ps, pe, effStart, effEnd), tenantID, employeeID, effStart, pe, effStart, nullIfEmpty(effEnd))
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []PaidLeaveInput
	plByKind := map[string]*PaidLeaveInput{}
	_ = plByKind
	for rows.Next() {
		var p PaidLeaveInput
		var days int
		var counts bool
		if err := rows.Scan(&p.Code, &days, &p.PaidBPS, &counts); err != nil {
			return nil
		}
		p.Days = days
		p.CountsWorked = counts
		out = append(out, p)
	}
	if rows.Err() != nil {
		return nil
	}
	return out
}

// loadKindOT reads shift and time-entry hours in named kinds (kind not
// regular/overtime) and multiplies each by its rule multiplier.
// Multipliers come from rule `kind_overtime_multiplier` params as
// {multipliers: {kind: multiplier_x100}}; the default overtime
// multiplier applies when a kind has no entry. Returns nil for staff
// with no named kinds, so old ledgers stay byte-identical.
func (s *Service) loadKindOT(ctx context.Context, tx pgx.Tx, tenantID, employeeID, ps, pe string, mults map[string]int64, defMult int64) []KindOTEarn {
	// Same priority as base pay: approved time entries win; shifts are
	// used only when no approved time entry exists in the period.
	rows, err := tx.Query(ctx, `
		select kind, sum(hours)::text from (
		  select kind, hours from time_entries where tenant_id=$1 and employee_id=$2
		    and status='approved' and work_date between $3::date and $4::date
		) x where kind not in ('regular','overtime') group by kind
		union all
		select kind, sum(hours)::text from (
		  select kind, hours from shifts where tenant_id=$1 and employee_id=$2
		    and work_date between $3::date and $4::date
		    and not exists (select 1 from time_entries te where te.tenant_id=$1 and te.employee_id=$2
		      and te.status='approved' and te.work_date between $3::date and $4::date)
		) y where kind not in ('regular','overtime') group by kind`, tenantID, employeeID, ps, pe)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []KindOTEarn
	for rows.Next() {
		var kind, hStr string
		if err := rows.Scan(&kind, &hStr); err != nil {
			return nil
		}
		m := defMult
		if v, ok := mults[kind]; ok && v > 0 {
			m = v
		}
		out = append(out, KindOTEarn{Kind: kind, HoursHundredths: parseHundredths(hStr, 0), MultX100: m})
	}
	if rows.Err() != nil {
		return nil
	}
	return out
}

// kindMults reads rule `kind_overtime_multiplier` params
// {multipliers:{kind:mult_x100}}. Missing rule = empty map.
func (s *Service) kindMults(ctx context.Context, tx pgx.Tx) map[string]int64 {
	_, params, _, err := s.Rules.ActiveExpression(ctx, tx, "kind_overtime_multiplier")
	if err != nil || len(params) == 0 {
		return map[string]int64{}
	}
	var p struct {
		Multipliers map[string]int64 `json:"multipliers"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return map[string]int64{}
	}
	if p.Multipliers == nil {
		return map[string]int64{}
	}
	return p.Multipliers
}

func (s *Service) loadGarnishments(ctx context.Context, tx pgx.Tx, tenantID, employeeID, ps, pe string) []GarnInput {
	rows, err := tx.Query(ctx, `
		select code, coalesce(creditor,''), priority, calc_type, amount_cents, pct_bps,
		       per_period_cap_cents, total_cap_cents from garnishments
		where tenant_id=$1 and employee_id=$2 and status='active'
		  and effective_from <= $4::date and (effective_to is null or effective_to >= $3::date)
		order by priority, code`, tenantID, employeeID, ps, pe)
	if err != nil {
		return nil
	}
	var out []GarnInput
	for rows.Next() {
		var g GarnInput
		if err := rows.Scan(&g.Code, &g.Creditor, &g.Priority, &g.CalcType, &g.AmountCents, &g.PctBPS, &g.PerPeriodCapCents, &g.TotalCapCents); err != nil {
			rows.Close()
			return nil
		}
		out = append(out, g)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil
	}
	// paidToDate runs new queries on this connection, so it must run only
	// after the garnishment rows above are closed.
	for i := range out {
		out[i].PaidToDateCents = paidToDate(ctx, tx, tenantID, employeeID, ps, "garnishments", out[i].Code, "taken_cents")
	}
	return out
}

// paidToDate sums a breakdown array field for prior runs this calendar year.
// It reads JSON with SQL so old lines without the field count as zero.
func paidToDate(ctx context.Context, tx pgx.Tx, tenantID, employeeID, periodStart, arrayKey, code, amountKey string) int64 {
	var total int64
	qerr := tx.QueryRow(ctx, fmt.Sprintf(`
		select coalesce(sum((elem->>'%s')::bigint),0)
		from pay_run_lines prl
		join pay_runs pr on pr.id=prl.pay_run_id
		join lateral jsonb_array_elements(prl.breakdown->'%s') elem on true
		where prl.tenant_id=$1 and prl.employee_id=$2 and pr.tenant_id=$1
		  and elem->>'code'=$4
		  and pr.period_start >= date_trunc('year', $3::date)::date and pr.period_start < $3::date
		  and pr.status in ('calculated','pending_approval','approved','posted','paid')
		  and jsonb_typeof(prl.breakdown->'%s')='array'`, amountKey, arrayKey, arrayKey),
		tenantID, employeeID, periodStart, code).Scan(&total)
	if qerr != nil {
		return 0
	}
	if total < 0 {
		return 0
	}
	return total
}

// JournalMapping returns payroll journal account codes. Codes come from the
// tenant rule payroll_journal_mapping params when present; the US pack codes
// are the fallback so a tenant with no mapping rule still posts.
func (s *Service) JournalMapping(ctx context.Context) (map[string]string, error) {
	m := map[string]string{
		"wages_expense":         "5010",
		"employer_tax_expense":  "5020",
		"wages_payable":         "2110",
		"payroll_tax_payable":   "2100",
	}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		_, params, _, err := s.Rules.ActiveExpression(ctx, tx, "payroll_journal_mapping")
		if err != nil || len(params) == 0 {
			return nil
		}
		var p map[string]string
		if err := json.Unmarshal(params, &p); err == nil {
			for k, v := range p {
				if v != "" {
					m[k] = v
				}
			}
		}
		return nil
	})
	return m, err
}

func loadRule(ctx context.Context, tx pgx.Tx, s *Service, code string) (string, string, error) {
	expr, _, ver, err := s.Rules.ActiveExpression(ctx, tx, code)
	if err != nil {
		return "", "", err
	}
	return expr, ver, nil
}

// loadRuleFor is loadRule scoped to the tenant country when known, so
// same-code rules for other countries never cross-apply.
func loadRuleFor(ctx context.Context, tx pgx.Tx, s *Service, code, country string) (string, string, error) {
	expr, _, ver, err := s.Rules.ActiveExpressionFor(ctx, tx, code, country)
	if err != nil {
		return "", "", err
	}
	return expr, ver, nil
}

// tenantCountry reads the tenant home country for scoped rule lookup.
// Missing row or lookup failure falls back to "" (legacy lookup).
func tenantCountry(ctx context.Context, tx pgx.Tx, tenantID string) string {
	var c string
	if err := tx.QueryRow(ctx, `select country from tenants where id=$1`, tenantID).Scan(&c); err != nil {
		return ""
	}
	return c
}

// calcLine is the pure calculation. Inputs are cents and rule expressions.
func calcLine(in CalcInput) (LineView, error) {
	periodDays := daysBetween(in.PeriodStart, in.PeriodEnd) + 1
	if periodDays <= 0 {
		periodDays = 1
	}
	// Worked window: employment dates clipped to the period, minus unpaid leave.
	effStart := in.PeriodStart
	if in.StartDate > effStart {
		effStart = in.StartDate
	}
	effEnd := in.PeriodEnd
	if in.EndDate != "" && in.EndDate < effEnd {
		effEnd = in.EndDate
	}
	worked := 0
	if effEnd >= effStart {
		worked = daysBetween(effStart, effEnd) + 1
	}
	worked -= in.UnpaidDays
	for _, pl := range in.PaidLeaves {
		if pl.CountsWorked {
			worked -= pl.Days
		}
	}
	if worked < 0 {
		worked = 0
	}
	if worked > periodDays {
		worked = periodDays
	}

	periods := payPeriodsPerYear(in.Freq)
	var base int64
	var regH, otH int64
	if in.RunType != "" && in.RunType != "regular" {
		base = 0 // off-cycle, bonus and retro runs pay only the amounts below
	} else {
		switch in.Kind {
	case "hourly":
		if in.HasTime {
			regH = in.RegularHoursHundredths
			otH = in.OvertimeHoursHundredths
			base = int64(money.HourlyToPeriod(money.Cents(in.AmountCents), regH)) + overtimeCents(in.AmountCents, otH, in.OvertimeMultiplierX100)
		} else if in.HasShifts {
			// Planned hours from the roster. Prorated by worked days like
			// the terms fallback, so a mid-period starter is not overpaid.
			regH = in.ShiftRegularHundredths
			otH = in.ShiftOvertimeHundredths
			base = int64(money.HourlyToPeriod(money.Cents(in.AmountCents), regH)) + overtimeCents(in.AmountCents, otH, in.OvertimeMultiplierX100)
			base = int64(money.Prorate(money.Cents(base), worked, periodDays))
		} else {
			regH = in.HoursScheduledHundredths
			if regH <= 0 {
				regH = 8000 // default 80h scheduled period
			}
			base = int64(money.HourlyToPeriod(money.Cents(in.AmountCents), regH))
			base = int64(money.Prorate(money.Cents(base), worked, periodDays))
		}
	default: // salary: annual amount scaled by frequency, FTE, then dates
		perPeriod := in.AmountCents / int64(periods)
		// FTE scale with half-up rounding, integer cents only.
		perPeriod = (perPeriod*in.FTEHundredths + 50) / 100
		base = int64(money.Prorate(money.Cents(perPeriod), worked, periodDays))
		}
	}

	// Paid leave pay: days at the leave type percent (data). For a
	// counts-worked type the worked window already lost those days,
	// so this slice pays them back at the percent. For a salary
	// worker the slice is percent of the full per-period amount
	// prorated by days and percent, rounded once. Rule reads are data.
	paidLeaveCents := int64(0)
	if len(in.PaidLeaves) > 0 && (in.RunType == "" || in.RunType == "regular") {
		var fullPerPeriod int64
		if in.Kind == "hourly" {
			fb := in.HoursScheduledHundredths
			if fb <= 0 {
				fb = 8000
			}
			fullPerPeriod = int64(money.HourlyToPeriod(money.Cents(in.AmountCents), fb))
		} else {
			pp := in.AmountCents / int64(periods)
			pp = (pp*in.FTEHundredths + 50) / 100
			fullPerPeriod = pp
		}
		for _, pl := range in.PaidLeaves {
			if pl.Days <= 0 || pl.PaidBPS <= 0 {
				continue
			}
			slice := int64(money.Prorate(money.Cents(fullPerPeriod), pl.Days, periodDays))
			paidLeaveCents += pctOf(slice, pl.PaidBPS)
		}
		base += paidLeaveCents
	} else {
		_ = paidLeaveCents
	}

	// Kind overtime (night, weekend, on-call...): hours in each named
	// kind at its own rule multiplier. Salary staff get the same pay:
	// their per-period amount stands in for one period of hours only
	// when HoursScheduledHundredths is set; otherwise the kind hours
	// use the scheduled base rate derived from the per-period amount.
	kindOTCents := int64(0)
	if len(in.KindOTHours) > 0 && (in.RunType == "" || in.RunType == "regular") {
		rate := in.AmountCents
		if in.Kind != "hourly" {
			// Salary: derive an hourly-equivalent rate from the
			// per-period amount over scheduled hours (default 80h).
			h := in.HoursScheduledHundredths
			if h <= 0 {
				h = 8000
			}
			pp := in.AmountCents / int64(periods)
			pp = (pp*in.FTEHundredths + 50) / 100
			// cents per hour = pp * 100 / h, integer math, rounded down
			// to the nearest cent per hour before hours multiply so the
			// result is stable and hand-checkable.
			rate = (pp * 100) / h
		}
		for _, k := range in.KindOTHours {
			kindOTCents += overtimeCents(rate, k.HoursHundredths, k.MultX100)
		}
		base += kindOTCents
	}

	// Clocked work replaces roster hours for hourly staff when no
	// approved time entries exist. Work minutes are hundredths of an
	// hour. Call-out punches are clocked in minutes already counted in
	// ClockWorkedHundredths by the caller.
	if in.ClockWorkedHundredths > 0 && !in.HasTime && in.Kind == "hourly" && (in.RunType == "" || in.RunType == "regular") {
		base = int64(money.HourlyToPeriod(money.Cents(in.AmountCents), in.ClockWorkedHundredths))
		regH = in.ClockWorkedHundredths
	}

	// Late deduction: minutes past grace at the attendance rule bps of
	// the hourly rate, taken as a deduction from gross (earning side).
	lateCents := int64(0)
	if in.Kind == "hourly" && in.LateMinutes > 0 && in.LateDeductBPS > 0 {
		// late hours hundredths = minutes * 100 / 60, rounded half-up.
		lateH := (in.LateMinutes*100 + 30) / 60
		lateCents = pctOf(int64(money.HourlyToPeriod(money.Cents(in.AmountCents), lateH)), in.LateDeductBPS)
		if lateCents > base {
			lateCents = base
		}
		base -= lateCents
	}

	// Recurring components (fixed, % of base, or % of provisional gross).
	compEarn, compPretax, compDed, compEmployer, compTaxFree := int64(0), int64(0), int64(0), int64(0), int64(0)
	for _, c := range in.Components {
		amt := c.AmountCents
		if c.CalcType == "pct_base" {
			amt = pctOf(base, c.PctBPS)
		} else if c.CalcType == "pct_gross" {
			amt = pctOf(base+in.AdjEarning+in.RetroCents, c.PctBPS)
		}
		switch c.Kind {
		case "earning":
			compEarn += amt
			if c.TaxFree {
				compTaxFree += amt
			}
		case "pretax":
			compPretax += amt
		case "deduction":
			compDed += amt
		case "employer_cost":
			compEmployer += amt
		}
	}
	provGross := base + in.AdjEarning + in.RetroCents + compEarn
	if provGross < 0 {
		provGross = 0
	}
	fixedPretaxAll := in.AdjPretax + compPretax
	// Statutory minimum wage floor (rule data). The basis rate is the
	// worker's own hourly rate, or the derived salary rate. Floor cents
	// = floorCentsPerHour * workedHundredths / 10000 in one integer op:
	// floor_hour (cents/hour) x hundredths-of-hours = cents x 100, so
	// divide by 100. Mode topup lifts base to the floor; block errors;
	// warn only records it in the breakdown.
	floorShortfall := int64(0)
	floor := int64(0)
	if in.FloorCentsPerHour > 0 && in.FloorMode != "" {
		workedHundredths := int64(0)
		if (in.RunType == "" || in.RunType == "regular") && in.Kind == "hourly" {
			switch {
			case in.ClockWorkedHundredths > 0 && !in.HasTime:
				workedHundredths = in.ClockWorkedHundredths
			case in.HasTime:
				workedHundredths = in.RegularHoursHundredths + in.OvertimeHoursHundredths
			case in.HasShifts:
				workedHundredths = in.ShiftRegularHundredths + in.ShiftOvertimeHundredths
			default:
				workedHundredths = in.HoursScheduledHundredths
				if workedHundredths <= 0 {
					workedHundredths = 8000
				}
			}
		} else if in.RunType == "" || in.RunType == "regular" {
			// Salary basis: full period hours from worked days. prorate
			// of the full scheduled hours by worked days, rounded the
			// money way, matching factory.
			h := in.HoursScheduledHundredths
			if h <= 0 {
				h = 8000
			}
			workedHundredths = int64(money.Prorate(money.Cents(h), worked, periodDays))
		}
		floor = (in.FloorCentsPerHour * workedHundredths + 50) / 100
		if floor > 0 && provGross < floor {
			floorShortfall = floor - provGross
			if in.FloorMode == "block" {
				return LineView{}, fmt.Errorf("pay %d is below the minimum wage floor %d for the hours worked", provGross, floor)
			}
			if in.FloorMode == "topup" {
				provGross = floor
			}
		}
	}
	// Benefits. % of gross uses provisional gross; % of taxable uses gross
	// minus fixed pretax. Annual caps limit employee amount this calendar year.
	benPretax, benDeduction, benEmployer := int64(0), int64(0), int64(0)
	type benOut struct {
		Code          string `json:"code"`
		Kind          string `json:"kind"`
		EmployeeCents int64  `json:"employee_cents"`
		EmployerCents int64  `json:"employer_cents"`
	}
	benBreak := []benOut{}
	for _, b := range in.Benefits {
		basePct := provGross
		if b.CalcType == "pct_taxable" {
			basePct = provGross - fixedPretaxAll
			if basePct < 0 {
				basePct = 0
			}
		}
		emp := b.EmployeeCents
		if b.CalcType == "pct_gross" || b.CalcType == "pct_taxable" {
			emp = pctOf(basePct, b.EmployeeBPS)
		}
		employerAmt := b.EmployerCents
		if b.CalcType == "pct_gross" || b.CalcType == "pct_taxable" {
			employerAmt = pctOf(basePct, b.EmployerBPS)
		}
		if b.AnnualCapCents > 0 {
			left := b.AnnualCapCents - b.PaidToDateCents
			if left < 0 {
				left = 0
			}
			if emp > left {
				emp = left
			}
		}
		if emp < 0 {
			emp = 0
		}
		if employerAmt < 0 {
			employerAmt = 0
		}
		benEmployer += employerAmt
		switch b.Kind {
		case "pretax":
			benPretax += emp
		case "employer_cost":
			benEmployer += emp
		default:
			benDeduction += emp
		}
		benBreak = append(benBreak, benOut{b.Code, b.Kind, emp, employerAmt})
	}
	gross := provGross
	pretax := in.AdjPretax + compPretax + benPretax
	// Pensions (schemes as data). % of gross uses provisional gross.
	// Salary sacrifice employee share is pre-tax; a plain pension is a
	// post-tax deduction. Employer share is employer cost.
	penSacrifice, penDeduction, penEmployer := int64(0), int64(0), int64(0)
	type penOut struct {
		Code            string `json:"code"`
		EmployeeCents   int64  `json:"employee_cents"`
		EmployerCents   int64  `json:"employer_cents"`
		SalarySacrifice bool   `json:"salary_sacrifice"`
	}
	penBreak := []penOut{}
	for _, p := range in.Pensions {
		emp := pctOf(provGross, p.EmployeeBPS)
		er := pctOf(provGross, p.EmployerBPS)
		if p.SalarySacrifice {
			penSacrifice += emp
		} else {
			penDeduction += emp
		}
		penEmployer += er
		penBreak = append(penBreak, penOut{p.Code, emp, er, p.SalarySacrifice})
	}
	pretax += penSacrifice
	if pretax > gross {
		pretax = gross
	}
	taxable := gross - pretax - compTaxFree
	if taxable < 0 {
		taxable = 0
	}
	annualTaxable := taxable * int64(periods)

	taxInput := rulcalc.Input{
		"annual_gross_cents": float64(annualTaxable),
		"gross_cents":        float64(taxable),
		"taxable_cents":      float64(taxable),
		"pay_periods":        float64(periods),
		// Year-to-date taxable pay before this period (and after it).
		// Year-cap rules: max(min(ytd_before+gross,cap)-ytd_before,0)*rate.
		"ytd_gross_cents":    float64(in.YTDTaxableBeforeCents),
		"ytd_taxable_cents":  float64(in.YTDTaxableBeforeCents),
		"ytd_before_cents":   float64(in.YTDTaxableBeforeCents),
		"ytd_after_cents":    float64(in.YTDTaxableBeforeCents + taxable),
		// Tax-year-to-date. Cumulative rules (UK PAYE) compute tax due
		// since the tax year start from these; calcLine subtracts the
		// tax already paid (tytd_tax_paid_cents) and floors at zero.
		"tytd_before_cents":  float64(in.TYTDBeforeCents),
		"tytd_after_cents":   float64(in.TYTDBeforeCents + taxable),
		"tytd_gross_cents":   float64(in.TYTDBeforeCents + taxable),
		"tytd_tax_cents":     float64(in.TYDTaxPaidBeforeCents),
		"tytd_tax_paid_cents": float64(in.TYDTaxPaidBeforeCents),
		"tytd_fica_paid_cents": float64(in.TYDFicaPaidBeforeCents),
		"period_number":        float64(in.PeriodNo),
		"periods":              float64(in.PeriodNo),
	}
	if in.FedExpr == "" {
		return LineView{}, fmt.Errorf("federal tax rule is not installed; install a tax pack first")
	}
	federal, err := rulcalc.EvalCents(in.FedExpr, taxInput)
	if err != nil {
		return LineView{}, fmt.Errorf("federal tax rule failed: %w", err)
	}
	if in.CumFed {
		federal -= in.TYDTaxPaidBeforeCents
		if federal < 0 {
			federal = 0
		}
	}
	// Supplemental flat rate for bonus/off-cycle/retro runs (rule data).
	if in.RunType != "" && in.RunType != "regular" && in.SupplementalBPS > 0 {
		federal = int64(money.Percent(money.Cents(taxable), in.SupplementalBPS))
	}
	// Per-person federal exemption wins over every path above.
	if in.FedExempt {
		federal = 0
	}
	fica := int64(0)
	if !in.FicaExempt {
		if in.FicaExpr == "" {
			return LineView{}, fmt.Errorf("FICA rule is not installed; install a tax pack first")
		}
		v, err := rulcalc.EvalCents(in.FicaExpr, taxInput)
		if err != nil {
			return LineView{}, fmt.Errorf("FICA rule failed: %w", err)
		}
		fica = v
		if in.CumFica {
			fica -= in.TYDFicaPaidBeforeCents
			if fica < 0 {
				fica = 0
			}
		}
	}
	futa := int64(0)
	if in.FutaExpr != "" && !in.FutaExempt {
		v, ferr := rulcalc.EvalCents(in.FutaExpr, taxInput)
		if ferr != nil {
			return LineView{}, fmt.Errorf("FUTA rule failed: %w", ferr)
		}
		futa = v
	}
	state := int64(0)
	if in.StateExpr != "" && !in.StateExempt {
		v, serr := rulcalc.EvalCents(in.StateExpr, taxInput)
		if serr != nil {
			return LineView{}, fmt.Errorf("state tax rule failed: %w", serr)
		}
		state = v
	}
	// Contractor withholding (rule data). When a contractor expression
	// is present and this worker is a contractor, federal/state/fica
	// come from that expression alone; futa (employer FICA/NIC) is zero
	// unless the expression says otherwise via the employer slot.
	if in.WorkerKind == "contractor" && in.ContractorExpr != "" {
		v, cerr := rulcalc.EvalCents(in.ContractorExpr, taxInput)
		if cerr != nil {
			return LineView{}, fmt.Errorf("contractor withholding rule failed: %w", cerr)
		}
		federal = v
		if in.FedExempt {
			federal = 0
		}
		fica = 0
		state = 0
		futa = 0
	}
	employer := fica + futa + in.AdjEmployer + compEmployer + benEmployer + penEmployer
	if compTaxFree > 0 {
		// Employer FICA follows the taxable wage base: tax-free pay
		// carries no employer FICA, so remove its 765bps share. The
		// rate mirrors the US FICA expression; non-US packs define
		// their own employer expressions and report their own base.
		employer -= int64(money.Percent(money.Cents(compTaxFree), 765))
	}
	other := in.AdjDeduction + compDed + benDeduction + penDeduction + in.EquityTaxCents
	// Disposable pay after mandatory deductions protects the floor.
	disposable := gross - pretax - federal - state - fica - other
	if disposable < 0 {
		disposable = 0
	}
	protectedAmt := in.NetFloorCents
	if in.GarnFloorCents > protectedAmt {
		protectedAmt = in.GarnFloorCents
	}
	garns := append([]GarnInput(nil), in.Garnishments...)
	sortGarn(garns)
	type garnOut struct {
		Code       string `json:"code"`
		Creditor   string `json:"creditor,omitempty"`
		Priority   int    `json:"priority"`
		TakenCents int64  `json:"taken_cents"`
	}
	garnBreak := []garnOut{}
	garnTotal := int64(0)
	remaining := disposable
	for _, g := range garns {
		want := g.AmountCents
		if g.CalcType == "pct_disposable" {
			want = pctOf(disposable, g.PctBPS)
		}
		if g.PerPeriodCapCents > 0 && want > g.PerPeriodCapCents {
			want = g.PerPeriodCapCents
		}
		if g.TotalCapCents > 0 {
			left := g.TotalCapCents - g.PaidToDateCents
			if left < 0 {
				left = 0
			}
			if want > left {
				want = left
			}
		}
		room := remaining - protectedAmt
		if room < 0 {
			room = 0
		}
		if want > room {
			want = room
		}
		if want < 0 {
			want = 0
		}
		garnBreak = append(garnBreak, garnOut{g.Code, g.Creditor, g.Priority, want})
		garnTotal += want
		remaining -= want
	}
	net := disposable - garnTotal
	if net < 0 {
		net = 0
	}
	// Loans and advances (data). Priority after garnishments: recovery
	// is the lesser of the outstanding balance, the configured fixed
	// amount (or % of disposable when no fixed amount), and the room
	// above the protected floor. Balance never goes negative.
	type loanOut struct {
		Code           string `json:"code"`
		RecoveredCents int64  `json:"recovered_cents"`
		BalanceCents   int64  `json:"balance_cents"`
	}
	loanBreak := []loanOut{}
	loanTotal := int64(0)
	loanRoom := disposable - garnTotal - protectedAmt
	if in.LoanFloorCents > protectedAmt {
		loanRoom = disposable - garnTotal - in.LoanFloorCents
	}
	if loanRoom < 0 {
		loanRoom = 0
	}
	for _, ln := range in.Loans {
		balance := ln.PrincipalCents - ln.RecoveredCents
		if balance < 0 {
			balance = 0
		}
		want := ln.FixedCents
		if want == 0 {
			want = pctOf(disposable, ln.PctBPS)
		}
		if want > balance {
			want = balance
		}
		if want > loanRoom {
			want = loanRoom
		}
		if want < 0 {
			want = 0
		}
		loanBreak = append(loanBreak, loanOut{ln.Code, want, balance - want})
		loanTotal += want
		loanRoom -= want
	}
	net -= loanTotal
	if net < 0 {
		net = 0
	}
	line := LineView{
		GrossCents: gross, PretaxCents: pretax, FederalCents: federal,
		StateCents: state, FICACents: fica, OtherCents: other,
		GarnishmentCents: garnTotal,
		EmployerCents: employer, NetCents: net,
	}
	line.Breakdown = map[string]any{
		"kind":                    in.Kind,
		"fte_hundredths":          in.FTEHundredths,
		"period_days":             periodDays,
		"worked_days":             worked,
		"unpaid_leave_days":       in.UnpaidDays,
		"paid_leave_cents":        paidLeaveCents,
		"kind_ot_cents":           kindOTCents,
		"late_deduction_cents":    lateCents,
		"clock_worked_hundredths": in.ClockWorkedHundredths,
		"has_time_entries":        in.HasTime,
		"has_shifts":              in.HasShifts,
		"regular_hours_hundredths":  regH,
		"overtime_hours_hundredths": otH,
		"overtime_multiplier_x100":  in.OvertimeMultiplierX100,
		"adj_earning_cents":       in.AdjEarning,
		"adj_pretax_cents":        in.AdjPretax,
		"adj_deduction_cents":     in.AdjDeduction,
		"adj_employer_cents":      in.AdjEmployer,
		"taxable_cents":           taxable,
		"ytd_before_cents":        in.YTDTaxableBeforeCents,
		"ytd_after_cents":         in.YTDTaxableBeforeCents + taxable,
		"tytd_before_cents":       in.TYTDBeforeCents,
		"tytd_after_cents":        in.TYTDBeforeCents + taxable,
		"tytd_tax_paid_before_cents": in.TYDTaxPaidBeforeCents,
		"tytd_fica_paid_before_cents": in.TYDFicaPaidBeforeCents,
		"period_number":               in.PeriodNo,
		"cumulative":              in.CumFed,
		"base_pay_cents":          base,
		"run_type":                  runTypeOf(in),
		"retro_cents":               in.RetroCents,
		"component_earning_cents":   compEarn,
		"component_pretax_cents":    compPretax,
		"component_deduction_cents": compDed,
		"component_employer_cents":  compEmployer,
		"benefits":                  benBreak,
		"benefit_pretax_cents":      benPretax,
		"benefit_deduction_cents":   benDeduction,
		"benefit_employer_cents":    benEmployer,
		"garnishments":              garnBreak,
		"garnishment_cents":         garnTotal,
		"pensions":                  penBreak,
		"pension_employee_cents":    penSacrifice + penDeduction,
		"pension_employer_cents":    penEmployer,
		"loans":                     loanBreak,
		"loan_recovery_cents":       loanTotal,
		"floor_cents":               floor,
		"floor_shortfall_cents":     floorShortfall,
		"floor_mode":                in.FloorMode,
		"contractor_tax_cents":      federal,
		"equity_vest_cents":         in.EquityVestCents,
		"equity_tax_cents":          in.EquityTaxCents,
		"worker_type":               in.WorkerKind,		"disposable_cents":          disposable,
		"protected_cents":           protectedAmt,
		"net_floor_cents":           in.NetFloorCents,
	}
	return line, nil
}

// pctOf returns amount * bps / 10000 rounded half-up. All integer math.
func pctOf(amount, bps int64) int64 {
	if amount <= 0 || bps <= 0 {
		return 0
	}
	return (amount*bps + 5000) / 10000
}

func runTypeOf(in CalcInput) string {
	if in.RunType == "" {
		return "regular"
	}
	return in.RunType
}

func sortGarn(g []GarnInput) {
	sort.SliceStable(g, func(i, j int) bool { return g[i].Priority < g[j].Priority })
}

// overtimeCents: rateCents * overtimeHoursHundredths * multiplierX100 / 10000,
// half-up to the nearest cent. All integer math.
func overtimeCents(rateCents, otHundredths, multX100 int64) int64 {
	if rateCents <= 0 || otHundredths <= 0 {
		return 0
	}
	if multX100 <= 0 {
		multX100 = 150
	}
	n := rateCents * otHundredths * multX100
	return (n + 5000) / 10000
}

func payPeriodsPerYear(freq string) int {
	switch strings.ToLower(freq) {
	case "weekly":
		return 52
	case "biweekly":
		return 26
	case "semimonthly":
		return 24
	default:
		return 12
	}
}

func parseHundredths(s string, def int64) int64 {
	if s == "" {
		return def
	}
	f, err := parseFloat(s)
	if err != nil {
		return def
	}
	return int64(math.Round(f * 100))
}

func parseFloat(s string) (float64, error) {
	var out float64
	_, err := fmt.Sscanf(s, "%g", &out)
	return out, err
}

func daysBetween(a, b string) int {
	ta, err1 := time.Parse("2006-01-02", a)
	tb, err2 := time.Parse("2006-01-02", b)
	if err1 != nil || err2 != nil {
		return 0
	}
	return int(tb.Sub(ta).Hours() / 24)
}

func addDays(date string, n int) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	return t.AddDate(0, 0, n).Format("2006-01-02")
}

// PeriodForDate returns the pay period containing date for a frequency
// anchored at anchorDate. Pure date math; used by cycle preview.
func PeriodForDate(freq, anchorDate, date string) (string, string) {
	if date == "" {
		date = time.Now().UTC().Format("2006-01-02")
	}
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date, date
	}
	switch strings.ToLower(freq) {
	case "weekly", "biweekly":
		block := 7
		if strings.ToLower(freq) == "biweekly" {
			block = 14
		}
		anchor, aerr := time.Parse("2006-01-02", anchorDate)
		if aerr != nil {
			anchor = t
		}
		diff := int(t.Sub(anchor).Hours() / 24)
		startOffset := diff - mod(diff, block)
		start := anchor.AddDate(0, 0, startOffset)
		return start.Format("2006-01-02"), start.AddDate(0, 0, block-1).Format("2006-01-02")
	case "semimonthly":
		if t.Day() <= 15 {
			start := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
			return start.Format("2006-01-02"), time.Date(t.Year(), t.Month(), 15, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
		}
		start := time.Date(t.Year(), t.Month(), 16, 0, 0, 0, 0, time.UTC)
		end := time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)
		return start.Format("2006-01-02"), end.Format("2006-01-02")
	default: // monthly anchored on anchor day-of-month
		anchor, aerr := time.Parse("2006-01-02", anchorDate)
		day := 1
		if aerr == nil {
			day = anchor.Day()
		}
		start := monthAnchor(t.Year(), t.Month(), day)
		if t.Before(start) {
			prev := t.AddDate(0, -1, 0)
			start = monthAnchor(prev.Year(), prev.Month(), day)
		}
		end := start.AddDate(0, 1, 0).AddDate(0, 0, -1)
		return start.Format("2006-01-02"), end.Format("2006-01-02")
	}
}

func monthAnchor(year int, month time.Month, day int) time.Time {
	// Last day of month for clamping (day 31 in a 30-day month -> 30th).
	firstNext := time.Date(year, month+1, 1, 0, 0, 0, 0, time.UTC)
	lastDay := firstNext.AddDate(0, 0, -1).Day()
	if day > lastDay {
		day = lastDay
	}
	if day < 1 {
		day = 1
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

// ---------- Pay cycles ----------

type CycleView struct {
	ID        string `json:"id"`
	Frequency string `json:"frequency"`
	AnchorDate string `json:"anchor_date"`
	Label     string `json:"label,omitempty"`
	PeriodStart string `json:"period_start,omitempty"`
	PeriodEnd   string `json:"period_end,omitempty"`
	PayDate     string `json:"pay_date,omitempty"`
}

var validFreq = map[string]bool{"weekly": true, "biweekly": true, "semimonthly": true, "monthly": true}

func (s *Service) CreateCycle(ctx context.Context, freq, anchorDate, label string) (CycleView, error) {
	freq = strings.ToLower(freq)
	if !validFreq[freq] {
		return CycleView{}, httpx.BadRequest("frequency must be weekly, biweekly, semimonthly or monthly")
	}
	if anchorDate == "" {
		anchorDate = time.Now().UTC().Format("2006-01-02")
	}
	var out CycleView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into pay_cycles (tenant_id, frequency, anchor_date, label)
			values ($1,$2,$3,nullif($4,''))
			on conflict (tenant_id, frequency, anchor_date) do update set label=excluded.label
			returning id`, httpx.TenantID(ctx), freq, anchorDate, label).Scan(&out.ID)
		if qerr != nil {
			return qerr
		}
		out.Frequency, out.AnchorDate, out.Label = freq, anchorDate, label
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "payroll.cycle.create", "pay_cycle", out.ID, nil,
			map[string]any{"frequency": freq, "anchor_date": anchorDate})
	})
	return out, err
}

func (s *Service) ListCycles(ctx context.Context) ([]CycleView, error) {
	out := []CycleView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, frequency, anchor_date::text, coalesce(label,'')
			from pay_cycles where tenant_id=$1 order by frequency, anchor_date`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v CycleView
			if err := rows.Scan(&v.ID, &v.Frequency, &v.AnchorDate, &v.Label); err != nil {
				return err
			}
			v.PeriodStart, v.PeriodEnd = PeriodForDate(v.Frequency, v.AnchorDate, "")
			v.PayDate = v.PeriodEnd
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// ---------- Pay adjustments ----------

type AdjustmentView struct {
	ID            string `json:"id"`
	EmployeeID    string `json:"employee_id"`
	Code          string `json:"code"`
	Kind          string `json:"kind"`
	AmountCents   int64  `json:"amount_cents"`
	EffectiveDate string `json:"effective_date"`
	Note          string `json:"note,omitempty"`
	ConsumedRunID string `json:"consumed_run_id,omitempty"`
}

type AdjustmentInput struct {
	EmployeeID    string `json:"employee_id"`
	Code          string `json:"code"`
	Kind          string `json:"kind"` // earning|pretax|deduction|employer_cost
	AmountCents   int64  `json:"amount_cents"`
	EffectiveDate string `json:"effective_date"`
	Note          string `json:"note"`
}

var validAdjKind = map[string]bool{"earning": true, "pretax": true, "deduction": true, "employer_cost": true}

func (s *Service) CreateAdjustment(ctx context.Context, in AdjustmentInput) (AdjustmentView, error) {
	if in.EmployeeID == "" {
		return AdjustmentView{}, httpx.BadRequest("employee_id required")
	}
	if !validAdjKind[in.Kind] {
		return AdjustmentView{}, httpx.BadRequest("kind must be earning, pretax, deduction or employer_cost")
	}
	if in.AmountCents <= 0 {
		return AdjustmentView{}, httpx.BadRequest("amount_cents must be positive")
	}
	if in.Code == "" {
		in.Code = "adjustment"
	}
	if in.EffectiveDate == "" {
		in.EffectiveDate = time.Now().UTC().Format("2006-01-02")
	}
	var out AdjustmentView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into pay_adjustments (tenant_id, employee_id, code, kind, amount_cents, effective_date, note)
			values ($1,$2,$3,$4,$5,$6,nullif($7,''))
			returning id`, httpx.TenantID(ctx), in.EmployeeID, in.Code, in.Kind, in.AmountCents, in.EffectiveDate, in.Note).Scan(&out.ID)
		if qerr != nil {
			return qerr
		}
		out = AdjustmentView{ID: out.ID, EmployeeID: in.EmployeeID, Code: in.Code, Kind: in.Kind,
			AmountCents: in.AmountCents, EffectiveDate: in.EffectiveDate, Note: in.Note}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "payroll.adjustment.create", "pay_adjustment", out.ID, nil,
			map[string]any{"employee_id": in.EmployeeID, "kind": in.Kind, "amount_cents": in.AmountCents})
	})
	return out, err
}

func (s *Service) ListAdjustments(ctx context.Context, employeeID string) ([]AdjustmentView, error) {
	out := []AdjustmentView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, employee_id, code, kind, amount_cents, effective_date::text,
			       coalesce(note,''), coalesce(consumed_run_id::text,'')
			from pay_adjustments
			where tenant_id=$1 and ($2='' or employee_id=$2::uuid)
			order by effective_date desc, created_at desc limit 200`, httpx.TenantID(ctx), employeeID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v AdjustmentView
			if err := rows.Scan(&v.ID, &v.EmployeeID, &v.Code, &v.Kind, &v.AmountCents, &v.EffectiveDate, &v.Note, &v.ConsumedRunID); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// GetRun returns a run with lines.
func (s *Service) GetRun(ctx context.Context, runID string) (RunView, error) {
	tenantID := httpx.TenantID(ctx)
	var v RunView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var totals []byte
		var journalID, reversalOf *string
		qerr := tx.QueryRow(ctx, `
			select id, label, period_start::text, period_end::text, pay_date::text, status, coalesce(run_type,'regular'), totals, journal_id::text, reversal_of::text
			from pay_runs where id=$1 and tenant_id=$2`, runID, tenantID).Scan(
			&v.ID, &v.Label, &v.PeriodStart, &v.PeriodEnd, &v.PayDate, &v.Status, &v.RunType, &totals, &journalID, &reversalOf)
		if qerr != nil {
			return httpx.NotFound("pay run not found")
		}
		if journalID != nil {
			v.JournalID = *journalID
		}
		if reversalOf != nil {
			v.ReversalOf = *reversalOf
		}
		_ = json.Unmarshal(totals, &v.Totals)
		rows, err := tx.Query(ctx, `
			select prl.id, prl.employee_id, e.first_name||' '||e.last_name, prl.gross_cents, prl.pretax_cents,
			       prl.federal_tax_cents, prl.state_tax_cents, prl.fica_cents, prl.other_deductions_cents,
			       prl.garnishment_cents, prl.employer_cost_cents, prl.net_cents, prl.breakdown,
			       coalesce(prl.department_id::text, coalesce(e.department_id::text,'')),
			       coalesce(prl.entity_id::text, coalesce(e.legal_entity_id::text,'')),
			       coalesce(prl.cost_center_id::text, coalesce(e.cost_center_id::text,'')),
			       coalesce(prl.project_id::text, coalesce(e.project_id::text,'')),
			       coalesce(prl.position_id::text, coalesce(e.position_id::text,''))
			from pay_run_lines prl join employees e on e.id=prl.employee_id
			where prl.pay_run_id=$1 and prl.tenant_id=$2 order by e.last_name`, runID, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var l LineView
			var bd []byte
			if err := rows.Scan(&l.ID, &l.EmployeeID, &l.Name, &l.GrossCents, &l.PretaxCents, &l.FederalCents,
				&l.StateCents, &l.FICACents, &l.OtherCents, &l.GarnishmentCents, &l.EmployerCents, &l.NetCents, &bd,
				&l.DepartmentID, &l.EntityID, &l.CostCenterID, &l.ProjectID, &l.PositionID); err != nil {
				return err
			}
			_ = json.Unmarshal(bd, &l.Breakdown)
			v.Lines = append(v.Lines, l)
		}
		return rows.Err()
	})
	return v, err
}

// ListRuns returns recent runs.
func (s *Service) ListRuns(ctx context.Context, limit, offset int) ([]RunView, error) {
	tenantID := httpx.TenantID(ctx)
	var out []RunView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, label, period_start::text, period_end::text, pay_date::text, status, coalesce(run_type,'regular'), totals
			from pay_runs where tenant_id=$1 order by created_at desc limit $2 offset $3`,
			tenantID, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v RunView
			var totals []byte
			if err := rows.Scan(&v.ID, &v.Label, &v.PeriodStart, &v.PeriodEnd, &v.PayDate, &v.Status, &v.RunType, &totals); err != nil {
				return err
			}
			_ = json.Unmarshal(totals, &v.Totals)
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// Approve moves calculated -> approved. Requires manager role or agent policy.
func (s *Service) Approve(ctx context.Context, runID string) error {
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			update pay_runs set status='approved', approved_by=nullif($2,'')::uuid
			where id=$1 and tenant_id=$3 and status in ('calculated','pending_approval')`,
			runID, httpx.UserID(ctx), tenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("run not in approvable state")
		}
		return audit.Write(ctx, tx, tenantID, "payroll.run.approve", "pay_run", runID, nil, nil)
	})
}

// VoidRun voids a draft/calculated run. Posted runs need a correction run.
func (s *Service) VoidRun(ctx context.Context, runID string) error {
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			update pay_runs set status='voided' where id=$1 and tenant_id=$2 and status in ('draft','calculated')`,
			runID, tenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("only draft or calculated runs can be voided")
		}
		return audit.Write(ctx, tx, tenantID, "payroll.run.void", "pay_run", runID, nil, nil)
	})
}

// CreateCorrectionRun inserts a posted compensating run with negated lines
// linked to the original, and marks the original reversed. The caller posts
// the journal reversal first (accounting.ReverseJournal).
func (s *Service) CreateCorrectionRun(ctx context.Context, orig RunView, journalID string) (string, error) {
	tenantID := httpx.TenantID(ctx)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			update pay_runs set status='reversed' where id=$1 and tenant_id=$2 and status='posted'`,
			orig.ID, tenantID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("original run is not posted (already corrected or not posted)")
		}
		totals := map[string]int64{}
		neg := func(k string, v int64) { totals[k] -= v }
		for _, l := range orig.Lines {
			neg("gross_cents", l.GrossCents)
			neg("pretax_cents", l.PretaxCents)
			neg("federal_tax_cents", l.FederalCents)
			neg("state_tax_cents", l.StateCents)
			neg("fica_cents", l.FICACents)
			neg("other_deductions_cents", l.OtherCents)
		neg("garnishment_cents", l.GarnishmentCents)
			neg("employer_cost_cents", l.EmployerCents)
			neg("net_cents", l.NetCents)
		}
		totalsJSON, _ := json.Marshal(totals)
		qerr := tx.QueryRow(ctx, `
			insert into pay_runs (tenant_id, label, period_start, period_end, pay_date, status, totals, journal_id, reversal_of, created_by)
			values ($1,$2,$3,$4,$5,'posted',$6,nullif($7,'')::uuid,$8,nullif($9,'')::uuid) returning id`,
			tenantID, "Correction of "+orig.Label, orig.PeriodStart, orig.PeriodEnd, orig.PayDate,
			totalsJSON, journalID, orig.ID, httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return qerr
		}
		for _, l := range orig.Lines {
			bd, _ := json.Marshal(map[string]any{"correction_of_run": orig.ID, "original_line_id": l.ID})
			if _, err := tx.Exec(ctx, `
				insert into pay_run_lines (tenant_id, pay_run_id, employee_id, gross_cents, pretax_cents,
				  federal_tax_cents, state_tax_cents, fica_cents, other_deductions_cents, garnishment_cents, employer_cost_cents, net_cents, breakdown,
				  department_id, entity_id, cost_center_id, project_id, position_id)
				values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,nullif($14,'')::uuid,nullif($15,'')::uuid,nullif($16,'')::uuid,nullif($17,'')::uuid,nullif($18,'')::uuid)`,
				tenantID, id, l.EmployeeID, -l.GrossCents, -l.PretaxCents, -l.FederalCents, -l.StateCents,
				-l.FICACents, -l.OtherCents, -l.GarnishmentCents, -l.EmployerCents, -l.NetCents, bd,
				l.DepartmentID, l.EntityID, l.CostCenterID, l.ProjectID, l.PositionID); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tenantID, "payroll.run.correct", "pay_run", orig.ID, nil,
			map[string]any{"correction_run_id": id, "reversal_journal_id": journalID})
	})
	return id, err
}

// ---------- Payslips ----------

type PayslipView struct {
	ID          string `json:"id"`
	LineID      string `json:"pay_run_line_id"`
	EmployeeID  string `json:"employee_id"`
	Name        string `json:"name,omitempty"`
	Body        string `json:"body"`
	CreatedAt   string `json:"created_at,omitempty"`
}

func payslipTemplate(ctx context.Context, tx pgx.Tx) string {
	var body string
	err := tx.QueryRow(ctx, `
		select body from document_templates
		where tenant_id=$1 and key='default_payslip' and kind='payslip' and active=true
		order by version desc limit 1`, httpx.TenantID(ctx)).Scan(&body)
	if err != nil || body == "" {
		return ""
	}
	return body
}

func payslipBody(ctx context.Context, tx pgx.Tx, run RunView, l LineView) string {
	if tmpl := payslipTemplate(ctx, tx); tmpl != "" {
		return RenderPayslip(tmpl, run, l)
	}
	return fmt.Sprintf("Payslip for %s\nPeriod: %s to %s\nPay date: %s\nGross %d, Federal %d, State %d, FICA %d, Other %d, Net %d (cents).",
		l.Name, run.PeriodStart, run.PeriodEnd, run.PayDate, l.GrossCents, l.FederalCents, l.StateCents, l.FICACents, l.OtherCents, l.NetCents)
}

// WritePayslips stores one payslip row per line (idempotent on the line).
func (s *Service) WritePayslips(ctx context.Context, run RunView) error {
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		for _, l := range run.Lines {
			if l.ID == "" {
				continue
			}
			body := payslipBody(ctx, tx, run, l)
			if _, err := tx.Exec(ctx, `
				insert into payslips (tenant_id, pay_run_line_id, employee_id, body)
				values ($1,$2,$3,$4)
				on conflict (tenant_id, pay_run_line_id) do nothing`,
				tenantID, l.ID, l.EmployeeID, body); err != nil {
				return err
			}
		}
		return nil
	})
}

// ListPayslips returns payslips for one run.
func (s *Service) ListPayslips(ctx context.Context, runID string) ([]PayslipView, error) {
	out := []PayslipView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select p.id, p.pay_run_line_id, p.employee_id, e.first_name||' '||e.last_name, p.body, p.created_at::text
			from payslips p
			join pay_run_lines prl on prl.id=p.pay_run_line_id
			join employees e on e.id=p.employee_id
			where p.tenant_id=$1 and prl.pay_run_id=$2 order by e.last_name`, httpx.TenantID(ctx), runID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v PayslipView
			if err := rows.Scan(&v.ID, &v.LineID, &v.EmployeeID, &v.Name, &v.Body, &v.CreatedAt); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// GetPayslip returns the stored payslip for one run line.
func (s *Service) GetPayslip(ctx context.Context, lineID string) (PayslipView, error) {
	var v PayslipView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select p.id, p.pay_run_line_id, p.employee_id, p.body, p.created_at::text
			from payslips p where p.tenant_id=$1 and p.pay_run_line_id=$2`,
			httpx.TenantID(ctx), lineID).Scan(&v.ID, &v.LineID, &v.EmployeeID, &v.Body, &v.CreatedAt)
		if qerr != nil {
			return httpx.NotFound("payslip not found")
		}
		return nil
	})
	return v, err
}

// QueuePayslipEmails enqueues one outbox email per line (idempotent).
// The payload carries the employee email as "to" so the Resend sender fires.
func (s *Service) QueuePayslipEmails(ctx context.Context, runID string, lines []LineView) error {
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		run := RunView{ID: runID}
		_ = tx.QueryRow(ctx, `select period_start::text, period_end::text, pay_date::text from pay_runs where id=$1 and tenant_id=$2`,
			runID, tenantID).Scan(&run.PeriodStart, &run.PeriodEnd, &run.PayDate)
		for _, l := range lines {
			var email string
			_ = tx.QueryRow(ctx, `select coalesce(email,'') from employees where id=$1 and tenant_id=$2`,
				l.EmployeeID, tenantID).Scan(&email)
			body := payslipBody(ctx, tx, run, l)
			if err := outbox.Enqueue(ctx, tx, tenantID, "email", map[string]any{
				"to": email, "employee_id": l.EmployeeID, "subject": "Your payslip", "body": body,
			}, fmt.Sprintf("payslip:%s:%s", runID, l.EmployeeID)); err != nil {
				return err
			}
		}
		return nil
	})
}

// RenderPayslip fills the tenant template for one line.
func RenderPayslip(template string, v RunView, l LineView) string {
	repl := strings.NewReplacer(
		"{{employee_name}}", l.Name,
		"{{period_start}}", v.PeriodStart,
		"{{period_end}}", v.PeriodEnd,
		"{{pay_date}}", v.PayDate,
		"{{gross}}", fmt.Sprintf("%d", l.GrossCents),
		"{{pretax}}", fmt.Sprintf("%d", l.PretaxCents),
		"{{federal_tax}}", fmt.Sprintf("%d", l.FederalCents),
		"{{state_tax}}", fmt.Sprintf("%d", l.StateCents),
		"{{social_security}}", fmt.Sprintf("%d", l.FICACents),
		"{{medicare}}", fmt.Sprintf("%d", l.FICACents),
		"{{other_deductions}}", fmt.Sprintf("%d", l.OtherCents),
		"{{net}}", fmt.Sprintf("%d", l.NetCents),
		"{{employer_costs}}", fmt.Sprintf("%d", l.EmployerCents),
	)
	return repl.Replace(template)
}
