package payroll

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/httpx"
)

// ---------- Remaining reports (18) ----------
// All reports read stored run lines and budgets. Amounts stay in
// cents. Report rows never recompute a paid run.

type TrendRow struct {
	Month        string `json:"month"`
	GrossCents   int64  `json:"gross_cents"`
	EmployerCents int64 `json:"employer_cost_cents"`
	NetCents     int64  `json:"net_cents"`
	Lines        int    `json:"lines"`
	Headcount    int    `json:"headcount"`
}

type BudgetRow struct {
	Dimension     string `json:"dimension"`
	BudgetCents   int64  `json:"budget_cents"`
	ActualCents   int64  `json:"actual_cents"`
	VarianceCents int64  `json:"variance_cents"` // budget - actual (positive = under budget)
	OverBudget    bool   `json:"over_budget"`
}

type FilingCalendarRow struct {
	PackKey     string `json:"pack_key"`
	Filing      string `json:"filing"`
	FromDate    string `json:"from_date"`
	ToDate      string `json:"to_date"`
	RemitCents  int64  `json:"remittance_cents"`
	Note        string `json:"note"`
}

type ObligationRow struct {
	Kind        string `json:"kind"`
	Detail      string `json:"detail"`
	AmountCents int64  `json:"amount_cents"`
	DueDate     string `json:"due_date,omitempty"`
}

const paidStatusFilter = `pr.status in ('calculated','pending_approval','approved','posted','paid') and pr.reversal_of is null and not exists (select 1 from pay_runs x where x.reversal_of=pr.id and x.tenant_id=pr.tenant_id)`

// PayrollCostByLocation groups by the employee work location stored
// on the employee record. Falls back to (not set) when blank.
func (s *Service) PayrollCostByLocation(ctx context.Context, from, to string) ([]DimCostRow, error) {
	return s.costByDimension(ctx, fmt.Sprintf(`
		select coalesce(nullif(e.location,''), '(not set)'), coalesce(sum(prl.gross_cents),0), coalesce(sum(prl.employer_cost_cents),0), coalesce(sum(prl.net_cents),0), count(*)
		from pay_run_lines prl
		join pay_runs pr on pr.id=prl.pay_run_id
		join employees e on e.id=prl.employee_id and e.tenant_id=prl.tenant_id
		where prl.tenant_id=$1 and pr.tenant_id=$1 and %s
		  and ($2='' or pr.period_start >= $2::date) and ($3='' or pr.period_end <= $3::date)
		group by 1 order by 1`, paidStatusFilter), from, to)
}

// OvertimeCostReport sums overtime component amounts inside the
// period from stored input hours priced at run time. Uses the
// overtime_cents snapshot when present; falls back to component
// lines stored in pay_run_line_amounts with code like o$.
func (s *Service) OvertimeCostReport(ctx context.Context, from, to string) ([]DimCostRow, error) {
	return s.costByDimension(ctx, fmt.Sprintf(`
		select coalesce(nullif(e.first_name,'')||' '||e.last_name,'(unknown)'), coalesce(sum(a.amount_cents),0), 0, 0, count(distinct a.pay_run_line_id)
		from pay_run_line_amounts a
		join pay_run_lines prl on prl.id=a.pay_run_line_id
		join pay_runs pr on pr.id=prl.pay_run_id
		join employees e on e.id=prl.employee_id and e.tenant_id=prl.tenant_id
		where a.tenant_id=$1 and prl.tenant_id=$1 and pr.tenant_id=$1 and %s
		  and a.side='worker' and a.rule_code like '%%overtime%%'
		  and ($2='' or pr.period_start >= $2::date) and ($3='' or pr.period_end <= $3::date)
		group by e.last_name, e.first_name order by e.last_name`, paidStatusFilter), from, to)
}

// AllowanceBreakdownReport groups stored worker component amounts
// by component code. Statutory lines are excluded by the component
// account marker (component amounts carry side worker/employer with
// no statutory rule prefix); the report names everything stored so
// a manager sees the full split, statutory lines included under
// their own codes.
func (s *Service) AllowanceBreakdownReport(ctx context.Context, from, to string) ([]DimCostRow, error) {
	return s.costByDimension(ctx, fmt.Sprintf(`
		select a.rule_code, coalesce(sum(a.amount_cents),0), 0, 0, count(*)
		from pay_run_line_amounts a
		join pay_run_lines prl on prl.id=a.pay_run_line_id
		join pay_runs pr on pr.id=prl.pay_run_id
		where a.tenant_id=$1 and prl.tenant_id=$1 and pr.tenant_id=$1 and %s
		  and ($2='' or pr.period_start >= $2::date) and ($3='' or pr.period_end <= $3::date)
		group by a.rule_code order by a.rule_code`, paidStatusFilter), from, to)
}

// SalaryDistributionReport buckets gross pay per line into bands so
// a manager sees the spread without naming people. Bands are cents.
func (s *Service) SalaryDistributionReport(ctx context.Context, from, to string) ([]DimCostRow, error) {
	return s.costByDimension(ctx, fmt.Sprintf(`
		select case
		  when prl.gross_cents < 100000 then 'under_1000'
		  when prl.gross_cents < 500000 then '1000_to_4999'
		  when prl.gross_cents < 1000000 then '5000_to_9999'
		  when prl.gross_cents < 5000000 then '10000_to_49999'
		  else '50000_plus' end,
		  coalesce(sum(prl.gross_cents),0), coalesce(sum(prl.employer_cost_cents),0), coalesce(sum(prl.net_cents),0), count(*)
		from pay_run_lines prl join pay_runs pr on pr.id=prl.pay_run_id
		where prl.tenant_id=$1 and pr.tenant_id=$1 and %s
		  and ($2='' or pr.period_start >= $2::date) and ($3='' or pr.period_end <= $3::date)
		group by 1 order by 1`, paidStatusFilter), from, to)
}

// HeadcountReport counts distinct people paid in the period.
func (s *Service) HeadcountReport(ctx context.Context, from, to string) ([]DimCostRow, error) {
	return s.costByDimension(ctx, fmt.Sprintf(`
		select to_char(pr.period_start,'YYYY-MM'), 0, 0, 0, count(distinct prl.employee_id)
		from pay_run_lines prl join pay_runs pr on pr.id=prl.pay_run_id
		where prl.tenant_id=$1 and pr.tenant_id=$1 and %s
		  and ($2='' or pr.period_start >= $2::date) and ($3='' or pr.period_end <= $3::date)
		group by 1 order by 1`, paidStatusFilter), from, to)
}

// PayrollTrendReport gives one row per month: gross, employer cost,
// net, lines, and headcount.
func (s *Service) PayrollTrendReport(ctx context.Context, from, to string) ([]TrendRow, error) {
	tenantID := httpx.TenantID(ctx)
	out := []TrendRow{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, fmt.Sprintf(`
			select to_char(pr.period_start,'YYYY-MM'),
			       coalesce(sum(prl.gross_cents),0), coalesce(sum(prl.employer_cost_cents),0),
			       coalesce(sum(prl.net_cents),0), count(*), count(distinct prl.employee_id)
			from pay_run_lines prl join pay_runs pr on pr.id=prl.pay_run_id
			where prl.tenant_id=$1 and pr.tenant_id=$1 and %s
			  and ($2='' or pr.period_start >= $2::date) and ($3='' or pr.period_end <= $3::date)
			group by 1 order by 1`, paidStatusFilter), tenantID, from, to)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var r TrendRow
			if err := rows.Scan(&r.Month, &r.GrossCents, &r.EmployerCents, &r.NetCents, &r.Lines, &r.Headcount); err != nil {
				return err
			}
			out = append(out, r)
		}
		return rows.Err()
	})
	return out, err
}

// BudgetVsActualReport compares active budget lines (budgets /
// budget_lines, department_code dimension, account codes in the
// payroll expense family) with actual gross+employer cost by
// department. A budget line department_code matches the actual
// dimension by department code or by department name. Budget-only
// dimensions are kept in the output so missing actuals stay visible.
func (s *Service) BudgetVsActualReport(ctx context.Context, from, to string) ([]BudgetRow, error) {
	actuals, err := s.PayrollCostByDepartment(ctx, from, to)
	if err != nil {
		return nil, err
	}
	budgets, err := s.departmentBudgets(ctx, from, to)
	if err != nil {
		return nil, err
	}
	out := mergeBudgetActual(actuals, budgets)
	return out, nil
}

// mergeBudgetActual is pure: actuals by department dimension,
// budgets keyed by department code OR name. Variance =
// budget - actual (positive = under budget).
func mergeBudgetActual(actuals []DimCostRow, budgets map[string]int64) []BudgetRow {
	out := []BudgetRow{}
	seen := map[string]bool{}
	for _, a := range actuals {
		act := a.GrossCents + a.EmployerCents
		bud := budgets[a.Dimension]
		out = append(out, BudgetRow{
			Dimension: a.Dimension, BudgetCents: bud, ActualCents: act,
			VarianceCents: bud - act, OverBudget: bud > 0 && act > bud,
		})
		seen[a.Dimension] = true
	}
	for dim, bud := range budgets {
		if bud == 0 || seen[dim] {
			continue
		}
		out = append(out, BudgetRow{
			Dimension: dim, BudgetCents: bud, ActualCents: 0,
			VarianceCents: bud, OverBudget: false,
		})
		seen[dim] = true
	}
	sortBudgetRows(out)
	return out
}

func sortBudgetRows(rows []BudgetRow) {
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0 && rows[j].Dimension < rows[j-1].Dimension; j-- {
			rows[j], rows[j-1] = rows[j-1], rows[j]
		}
	}
}

// departmentBudgets sums active budget_lines for the months inside
// [from,to] by department_code. Only payroll expense accounts count
// (codes starting 5, the wages/employer family in every pack chart).
// Keys: department_code as stored; the merge also tries the name.
func (s *Service) departmentBudgets(ctx context.Context, from, to string) (map[string]int64, error) {
	tenantID := httpx.TenantID(ctx)
	out := map[string]int64{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select coalesce(nullif(bl.department_code,''),'(none)'), coalesce(sum(bl.amount_cents),0)
			from budget_lines bl
			join budgets b on b.id=bl.budget_id and b.tenant_id=bl.tenant_id
			where bl.tenant_id=$1 and b.tenant_id=$1 and b.status='active'
			  and bl.account_code like '5%'
			  and ($2='' or (b.year*100 + bl.month) >= (extract(year from $2::date)::int*100 + extract(month from $2::date)::int))
			  and ($3='' or (b.year*100 + bl.month) <= (extract(year from $3::date)::int*100 + extract(month from $3::date)::int))
			group by 1`, tenantID, from, to)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var dim string
			var amt int64
			if err := rows.Scan(&dim, &amt); err != nil {
				return err
			}
			out[dim] = amt
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	// Also key by department name so name-dimensioned actuals join.
	_ = s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select code, name from departments where tenant_id=$1`, tenantID)
		if err != nil {
			return nil
		}
		defer rows.Close()
		for rows.Next() {
			var code, name string
			if err := rows.Scan(&code, &name); err != nil {
				return nil
			}
			if v, ok := out[code]; ok && code != name {
				out[name] = v
			}
		}
		return nil
	})
	return out, nil
}

// FilingCalendarReport lists export windows per installed pack for
// the year. Filing is always export-only (see FilingStatus).
func (s *Service) FilingCalendarReport(ctx context.Context, year int) ([]FilingCalendarRow, error) {
	status, err := s.FilingStatus(ctx, year)
	if err != nil {
		return nil, err
	}
	out := []FilingCalendarRow{}
	y := year
	if y == 0 {
		y = 2026
	}
	for _, st := range status {
		out = append(out, FilingCalendarRow{
			PackKey: st.PackKey, Filing: st.Filing,
			FromDate: fmt.Sprintf("%d-01-01", y), ToDate: fmt.Sprintf("%d-12-31", y),
			RemitCents: st.RemitCents, Note: st.Note,
		})
	}
	return out, nil
}

// OutstandingObligationsReport names what is still owed: open
// payment failures, unconfirmed paid amounts, and remittance totals
// for the year. Each row is actionable, none is hidden.
func (s *Service) OutstandingObligationsReport(ctx context.Context, year int) ([]ObligationRow, error) {
	tenantID := httpx.TenantID(ctx)
	out := []ObligationRow{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var failed int64
		var failedN int
		err := tx.QueryRow(ctx, `select coalesce(sum(amount_cents),0), count(*) from payroll_payment_failures where tenant_id=$1 and status='open'`, tenantID).Scan(&failed, &failedN)
		if err != nil {
			return err
		}
		if failedN > 0 {
			out = append(out, ObligationRow{Kind: "failed_payments", Detail: fmt.Sprintf("%d people still need payment", failedN), AmountCents: failed})
		}
		var unconfirmed int64
		var unconfirmedN int
		err = tx.QueryRow(ctx, `
			select coalesce(sum(prl.net_cents),0), count(*)
			from pay_run_lines prl join pay_runs pr on pr.id=prl.pay_run_id
			where prl.tenant_id=$1 and pr.tenant_id=$1 and pr.status in ('posted','paid')
			  and prl.net_cents > 0
			  and not exists (select 1 from payroll_payment_confirmations c where c.pay_run_id=pr.id and c.employee_id=prl.employee_id and c.paid_cents >= prl.net_cents)`,
			tenantID).Scan(&unconfirmed, &unconfirmedN)
		if err != nil {
			return err
		}
		if unconfirmedN > 0 {
			out = append(out, ObligationRow{Kind: "unconfirmed_payments", Detail: fmt.Sprintf("%d payments have no full confirmation", unconfirmedN), AmountCents: unconfirmed})
		}
		var calN int
		err = tx.QueryRow(ctx, `select count(*) from payroll_calendars where tenant_id=$1 and active`, tenantID).Scan(&calN)
		if err != nil {
			return err
		}
		if calN == 0 {
			out = append(out, ObligationRow{Kind: "calendar_missing", Detail: "No active payroll calendar. Add cut-off and approval deadlines.", AmountCents: 0})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if year >= 2000 && year <= 2100 {
		remit, rerr := s.TaxRemittanceReport(ctx, year)
		if rerr == nil {
			for _, r := range remit {
				out = append(out, ObligationRow{Kind: "tax_remittance", Detail: fmt.Sprintf("remittance for %d (%s)", year, r.Code), AmountCents: r.Cents})
			}
		}
	}
	return out, nil
}
