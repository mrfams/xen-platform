package payroll

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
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
	GrossCents    int64  `json:"gross_cents"`
	PretaxCents   int64  `json:"pretax_cents"`
	FederalCents  int64  `json:"federal_tax_cents"`
	StateCents    int64  `json:"state_tax_cents"`
	FICACents     int64  `json:"fica_cents"`
	OtherCents    int64  `json:"other_deductions_cents"`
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
	Lines       []LineView `json:"lines,omitempty"`
	Totals      any        `json:"totals,omitempty"`
	JournalID   string     `json:"journal_id,omitempty"`
	ReversalOf  string     `json:"reversal_of,omitempty"`
}

// CreateRun drafts a pay run shell.
func (s *Service) CreateRun(ctx context.Context, label, periodStart, periodEnd, payDate string) (string, error) {
	if label == "" {
		label = "Pay run " + periodStart + " to " + periodEnd
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into pay_runs (tenant_id, label, period_start, period_end, pay_date, created_by)
			values ($1,$2,$3,$4,$5,nullif($6,'')::uuid) returning id`,
			httpx.TenantID(ctx), label, periodStart, periodEnd, payDate, httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "payroll.run.create", "pay_run", id, nil, map[string]any{"label": label})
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
	// CumFed makes the federal rule return tax due since the tax year
	// start (UK PAYE); calcLine subtracts prior paid tax. CumFica is the
	// same for the FICA slot; UK NIC is per-period, so it stays false.
	CumFed  bool
	CumFica bool
	// PeriodNo is the count of periods in this tax year including this
	// one (UK PAYE month number). 0 = not set; rule may ignore it.
	PeriodNo int
}

// Calculate computes every employee line using tenant rules (packs).
// Tax math: deterministic integer cents. Rules supply rates/bands as data.
func (s *Service) Calculate(ctx context.Context, runID string) (RunView, error) {
	tenantID := httpx.TenantID(ctx)
	var ps, pe, payDate, status, label string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select label, period_start::text, period_end::text, pay_date::text, status
			from pay_runs where id=$1 and tenant_id=$2`, runID, tenantID).Scan(&label, &ps, &pe, &payDate, &status)
		if qerr != nil {
			return httpx.NotFound("pay run not found")
		}
		if status != "draft" && status != "calculated" {
			return httpx.Conflict("run in status " + status + " cannot be recalculated")
		}
		fedExpr, fedVer, _ := loadRule(ctx, tx, s, "us_federal_tax")
		cumFed := false
		if fedExpr == "" {
			fedExpr, fedVer, _ = loadRule(ctx, tx, s, "uk_paye")
			cumFed = fedExpr != ""
		}
		ficaExpr, _, _ := loadRule(ctx, tx, s, "us_fica")
		if ficaExpr == "" {
			// UK employee NIC is per-period, never cumulative.
			ficaExpr, _, _ = loadRule(ctx, tx, s, "uk_employee_nic")
		}
		futaExpr, _, _ := loadRule(ctx, tx, s, "us_futa")
		if futaExpr == "" {
			futaExpr, _, _ = loadRule(ctx, tx, s, "uk_employer_nic")
		}
		stateExpr, _, _ := loadRule(ctx, tx, s, "us_state_tax") // optional; missing = 0
		_ = fedVer
		otMult := s.overtimeMultiplier(ctx, tx)

		rows, err := tx.Query(ctx, `
			select e.id, e.first_name, e.last_name, e.start_date::text, coalesce(e.end_date::text,''),
			       t.kind, t.amount_cents, coalesce(t.hours_per_period::text,''), coalesce(t.fte::text,'1'), t.pay_frequency
			from employees e
			left join lateral (
			  select * from employment_terms
			  where tenant_id=e.tenant_id and employee_id=e.id and effective_from <= $2::date
			  order by effective_from desc limit 1
			) t on true
			where e.tenant_id=$1 and e.start_date <= $2::date
			  and (e.end_date is null or e.end_date >= $3::date)`, tenantID, pe, ps)
		if err != nil {
			return err
		}
		type empRow struct {
			id, first, last, start, end, kind, hours, fte, freq string
			amount                                             int64
		}
		var emps []empRow
		for rows.Next() {
			var e empRow
			var kind, hours, fte, freq *string
			var amt *int64
			if err := rows.Scan(&e.id, &e.first, &e.last, &e.start, &e.end, &kind, &amt, &hours, &fte, &freq); err != nil {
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
			}
			// Time entries in the period.
			var regH, otH string
			var tcount int
			qerr := tx.QueryRow(ctx, `
				select count(*),
				       coalesce(sum(hours) filter (where kind <> 'overtime'),0)::text,
				       coalesce(sum(hours) filter (where kind = 'overtime'),0)::text
				from time_entries where tenant_id=$1 and employee_id=$2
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
			qerr = tx.QueryRow(ctx, `
				select count(*),
				       coalesce(sum(hours) filter (where kind <> 'overtime'),0)::text,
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
			qerr = tx.QueryRow(ctx, `
				select coalesce(sum(prl.gross_cents - prl.pretax_cents),0)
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
				select id, kind, amount_cents from pay_adjustments
				where tenant_id=$1 and employee_id=$2
				  and effective_date between $3::date and $4::date
				  and (consumed_run_id is null or consumed_run_id=$5::uuid)
				order by effective_date, created_at`, tenantID, e.id, ps, pe, runID)
			if err != nil {
				return err
			}
			var adjIDs []string
			for adjRows.Next() {
				var id, kind string
				var amt int64
				if err := adjRows.Scan(&id, &kind, &amt); err != nil {
					adjRows.Close()
					return err
				}
				adjIDs = append(adjIDs, id)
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
			breakdown, _ := json.Marshal(line.Breakdown)
			_, err = tx.Exec(ctx, `
				insert into pay_run_lines (tenant_id, pay_run_id, employee_id, gross_cents, pretax_cents,
				  federal_tax_cents, state_tax_cents, fica_cents, other_deductions_cents, employer_cost_cents, net_cents, breakdown)
				values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
				tenantID, runID, e.id, line.GrossCents, line.PretaxCents, line.FederalCents, line.StateCents,
				line.FICACents, line.OtherCents, line.EmployerCents, line.NetCents, breakdown)
			if err != nil {
				return err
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
			totals["employer_cost_cents"] += line.EmployerCents
			totals["net_cents"] += line.NetCents
		}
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
	if worked < 0 {
		worked = 0
	}
	if worked > periodDays {
		worked = periodDays
	}

	periods := payPeriodsPerYear(in.Freq)
	var base int64
	var regH, otH int64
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

	// Adjustments. Pretax amounts reduce the taxable base for every tax rule.
	gross := base + in.AdjEarning
	if gross < 0 {
		gross = 0
	}
	pretax := in.AdjPretax
	if pretax > gross {
		pretax = gross
	}
	taxable := gross - pretax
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
	if in.FicaExpr == "" {
		return LineView{}, fmt.Errorf("FICA rule is not installed; install a tax pack first")
	}
	fica, err := rulcalc.EvalCents(in.FicaExpr, taxInput)
	if err != nil {
		return LineView{}, fmt.Errorf("FICA rule failed: %w", err)
	}
	if in.CumFica {
		fica -= in.TYDFicaPaidBeforeCents
		if fica < 0 {
			fica = 0
		}
	}
	futa := int64(0)
	if in.FutaExpr != "" {
		v, ferr := rulcalc.EvalCents(in.FutaExpr, taxInput)
		if ferr != nil {
			return LineView{}, fmt.Errorf("FUTA rule failed: %w", ferr)
		}
		futa = v
	}
	state := int64(0)
	if in.StateExpr != "" {
		v, serr := rulcalc.EvalCents(in.StateExpr, taxInput)
		if serr != nil {
			return LineView{}, fmt.Errorf("state tax rule failed: %w", serr)
		}
		state = v
	}
	employer := fica + futa + in.AdjEmployer
	other := in.AdjDeduction
	net := gross - pretax - federal - state - fica - other
	if net < 0 {
		net = 0
	}
	line := LineView{
		GrossCents: gross, PretaxCents: pretax, FederalCents: federal,
		StateCents: state, FICACents: fica, OtherCents: other,
		EmployerCents: employer, NetCents: net,
	}
	line.Breakdown = map[string]any{
		"kind":                    in.Kind,
		"fte_hundredths":          in.FTEHundredths,
		"period_days":             periodDays,
		"worked_days":             worked,
		"unpaid_leave_days":       in.UnpaidDays,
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
	}
	return line, nil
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
			select id, label, period_start::text, period_end::text, pay_date::text, status, totals, journal_id::text, reversal_of::text
			from pay_runs where id=$1 and tenant_id=$2`, runID, tenantID).Scan(
			&v.ID, &v.Label, &v.PeriodStart, &v.PeriodEnd, &v.PayDate, &v.Status, &totals, &journalID, &reversalOf)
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
			       prl.employer_cost_cents, prl.net_cents, prl.breakdown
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
				&l.StateCents, &l.FICACents, &l.OtherCents, &l.EmployerCents, &l.NetCents, &bd); err != nil {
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
			select id, label, period_start::text, period_end::text, pay_date::text, status, totals
			from pay_runs where tenant_id=$1 order by created_at desc limit $2 offset $3`,
			tenantID, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v RunView
			var totals []byte
			if err := rows.Scan(&v.ID, &v.Label, &v.PeriodStart, &v.PeriodEnd, &v.PayDate, &v.Status, &totals); err != nil {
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
				  federal_tax_cents, state_tax_cents, fica_cents, other_deductions_cents, employer_cost_cents, net_cents, breakdown)
				values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
				tenantID, id, l.EmployeeID, -l.GrossCents, -l.PretaxCents, -l.FederalCents, -l.StateCents,
				-l.FICACents, -l.OtherCents, -l.EmployerCents, -l.NetCents, bd); err != nil {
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
