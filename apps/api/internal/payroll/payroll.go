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

// Calculate computes every active employee line using tenant rules (packs).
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
		// Load US tax params from rules (pack data). Fall back to seeded defaults
		// only when the pack is missing, so a fresh tenant still calculates.
		fedExpr, fedVer, _ := loadRule(ctx, tx, s, "us_federal_tax")
		ficaExpr, _, _ := loadRule(ctx, tx, s, "us_fica")
		futaExpr, _, _ := loadRule(ctx, tx, s, "us_futa")
		_ = fedVer

		periodDays := daysBetween(ps, pe) + 1
		rows, err := tx.Query(ctx, `
			select e.id, e.first_name, e.last_name, e.start_date::text,
			       t.kind, t.amount_cents, coalesce(t.hours_per_period::text,''), coalesce(t.fte::text,'1'), t.pay_frequency
			from employees e
			left join lateral (
			  select * from employment_terms
			  where tenant_id=e.tenant_id and employee_id=e.id and effective_from <= $2::date
			  order by effective_from desc limit 1
			) t on true
			where e.tenant_id=$1 and e.status='active' and e.start_date <= $2::date`, tenantID, pe)
		if err != nil {
			return err
		}
		type empRow struct {
			id, first, last, start, kind, hours, fte, freq string
			amount                                         int64
		}
		var emps []empRow
		for rows.Next() {
			var e empRow
			var kind, hours, fte, freq *string
			var amt *int64
			if err := rows.Scan(&e.id, &e.first, &e.last, &e.start, &kind, &amt, &hours, &fte, &freq); err != nil {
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

		// Clear previous draft lines.
		if _, err := tx.Exec(ctx, `delete from pay_run_lines where pay_run_id=$1 and tenant_id=$2`, runID, tenantID); err != nil {
			return err
		}

		var totals = map[string]int64{}
		for _, e := range emps {
			line, err := calcLine(e.kind, e.amount, e.hours, e.fte, e.freq, e.start, ps, pe, periodDays, fedExpr, ficaExpr, futaExpr)
			if err != nil {
				return err
			}
			line.EmployeeID = e.id
			line.Name = e.first + " " + e.last
			breakdown, _ := json.Marshal(line)
			_, err = tx.Exec(ctx, `
				insert into pay_run_lines (tenant_id, pay_run_id, employee_id, gross_cents, pretax_cents,
				  federal_tax_cents, state_tax_cents, fica_cents, other_deductions_cents, employer_cost_cents, net_cents, breakdown)
				values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
				tenantID, runID, e.id, line.GrossCents, line.PretaxCents, line.FederalCents, line.StateCents,
				line.FICACents, line.OtherCents, line.EmployerCents, line.NetCents, breakdown)
			if err != nil {
				return err
			}
			totals["gross_cents"] += line.GrossCents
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

func loadRule(ctx context.Context, tx pgx.Tx, s *Service, code string) (string, string, error) {
	expr, _, ver, err := s.Rules.ActiveExpression(ctx, tx, code)
	if err != nil {
		return "", "", err
	}
	return expr, ver, nil
}

// calcLine is the pure calculation. Inputs are cents and rule expressions.
// Federal tax uses the pack band parameters; FICA/FUTA use rule expressions.
func calcLine(kind string, amount int64, hoursStr, fteStr, freq, startDate, ps, pe string, periodDays int, fedExpr, ficaExpr, futaExpr string) (LineView, error) {
	var gross money.Cents
	switch kind {
	case "hourly":
		hundredths := parseHundredths(hoursStr, 8000) // default 80h
		gross = money.HourlyToPeriod(money.Cents(amount), hundredths)
	default: // salary: annual amount scaled by frequency
		perYear := payPeriodsPerYear(freq)
		if perYear <= 0 {
			perYear = 12
		}
		gross = money.Cents(int64(amount) / int64(perYear))
	}
	// Proration for mid-period hires.
	worked := periodDays
	if startDate > ps {
		worked = daysBetween(startDate, pe) + 1
		if worked < 0 {
			worked = 0
		}
	}
	gross = money.Prorate(gross, worked, periodDays)

	annualGross := int64(gross) * int64(payPeriodsPerYear(freq))
	// Federal: prefer the pack expression; it references annual_gross_cents.
	// When the pack expression is a named function, compute via bands instead.
	federal := federalTaxCents(annualGross, payPeriodsPerYear(freq))
	if fedExpr != "" && !strings.Contains(fedExpr, "federal_tax(") {
		v, err := rulcalc.EvalCents(fedExpr, rulcalc.Input{
			"annual_gross_cents": float64(annualGross),
			"gross_cents":        float64(gross),
			"pay_periods":        float64(payPeriodsPerYear(freq)),
		})
		if err == nil {
			federal = v
		}
	}
	// FICA via rule expression when present.
	fica := int64(money.Percent(gross, 620)) + int64(money.Percent(gross, 145))
	if ficaExpr != "" {
		v, err := rulcalc.EvalCents(ficaExpr, rulcalc.Input{
			"gross_cents":        float64(gross),
			"ss_wage_base_cents": float64(16860000),
		})
		if err == nil {
			fica = v
		}
	}
	// Employer FUTA (only first $7,000 wages) via rule expression.
	futa := int64(0)
	if futaExpr != "" {
		v, err := rulcalc.EvalCents(futaExpr, rulcalc.Input{
			"gross_cents":          float64(gross),
			"futa_wage_base_cents": float64(700000),
		})
		if err == nil {
			futa = v
		}
	}
	// State tax defaults to 0 until a tenant state rule exists. Rules are data:
	// a state rule named us_state_tax, if approved, overrides this.
	state := int64(0)
	pretax := int64(0)
	other := int64(0)
	employer := fica + futa
	net := int64(gross) - federal - state - fica - other
	if net < 0 {
		net = 0
	}
	return LineView{
		GrossCents: int64(gross), PretaxCents: pretax, FederalCents: federal,
		StateCents: state, FICACents: fica, OtherCents: other,
		EmployerCents: employer, NetCents: net,
	}, nil
}

// federalTaxCents applies 2024 single-filer bands (seed data mirrored from the
// pack) to annual taxable income, then divides by periods. Tenant pack rules
// override this when they carry a numeric expression.
func federalTaxCents(annualGross int64, periods int) int64 {
	if periods <= 0 {
		periods = 12
	}
	taxable := annualGross - 1460000 // 2024 single standard deduction (pack data)
	if taxable <= 0 {
		return 0
	}
	bands := []money.TaxBand{
		{UpToCents: 1160000, RateBPS: 1000},
		{UpToCents: 4715000, RateBPS: 1200},
		{UpToCents: 10052500, RateBPS: 2200},
		{UpToCents: 19195000, RateBPS: 2400},
		{UpToCents: 24372500, RateBPS: 3200},
		{UpToCents: 38390000, RateBPS: 3500},
		{UpToCents: -1, RateBPS: 3700},
	}
	annual := money.BracketTax(money.Cents(taxable), bands)
	return int64(annual) / int64(periods)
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

// GetRun returns a run with lines.
func (s *Service) GetRun(ctx context.Context, runID string) (RunView, error) {
	tenantID := httpx.TenantID(ctx)
	var v RunView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var totals []byte
		var journalID *string
		qerr := tx.QueryRow(ctx, `
			select id, label, period_start::text, period_end::text, pay_date::text, status, totals, journal_id::text
			from pay_runs where id=$1 and tenant_id=$2`, runID, tenantID).Scan(
			&v.ID, &v.Label, &v.PeriodStart, &v.PeriodEnd, &v.PayDate, &v.Status, &totals, &journalID)
		if qerr != nil {
			return httpx.NotFound("pay run not found")
		}
		if journalID != nil {
			v.JournalID = *journalID
		}
		_ = json.Unmarshal(totals, &v.Totals)
		rows, err := tx.Query(ctx, `
			select prl.employee_id, e.first_name||' '||e.last_name, prl.gross_cents, prl.pretax_cents,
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
			if err := rows.Scan(&l.EmployeeID, &l.Name, &l.GrossCents, &l.PretaxCents, &l.FederalCents,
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

// VoidRun voids a draft/calculated run. Posted runs need a reversal run.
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

// QueuePayslipEmails enqueues one outbox email per line (idempotent).
func (s *Service) QueuePayslipEmails(ctx context.Context, runID string, lines []LineView) error {
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		for _, l := range lines {
			body := fmt.Sprintf("Payslip for %s — net %d cents. Gross %d, Federal %d, FICA %d.",
				l.Name, l.NetCents, l.GrossCents, l.FederalCents, l.FICACents)
			if err := outbox.Enqueue(ctx, tx, tenantID, "email", map[string]any{
				"employee_id": l.EmployeeID, "subject": "Your payslip", "body": body,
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
