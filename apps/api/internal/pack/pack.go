package pack

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
	"flow/api/internal/money"
)

// This file is the US pack seed. All tax numbers live here as data with an
// effective year. No tax constant exists in payroll code. A tenant installs
// this pack; the rows become tenant rules/accounts/templates it can edit.

// USPack is the full starter pack.
type USPack struct {
	Key             string       `json:"key"`
	Name            string       `json:"name"`
	Year            int          `json:"year"`
	Accounts        []Account    `json:"accounts"`
	PayElements     []PayElement `json:"pay_elements"`
	Federal         TaxRule      `json:"federal"`
	FICA            FICARule     `json:"fica"`
	FUTA            FUTARule     `json:"futa"`
	PayslipTemplate string       `json:"payslip_template"`
}

type Account struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Type   string `json:"type"`
	Normal string `json:"normal"`
}

type PayElement struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Kind string `json:"kind"` // earning|pretax|deduction|employer_cost
}

// TaxRule is the federal income tax rule, stored as bands + parameters.
type TaxRule struct {
	StandardDeductionCents money.Cents `json:"standard_deduction_cents"`
	Bands                  []struct {
		UpToCents int64 `json:"up_to_cents"` // -1 = no limit; annual taxable cents
		RateBPS   int64 `json:"rate_bps"`
	} `json:"bands"`
	PayPeriodsPerYear int    `json:"pay_periods_per_year"`
	Expression        string `json:"expression"`
}

// FICARule holds Social Security + Medicare. SS has a wage-base cap.
type FICARule struct {
	SSRateBPS       int64       `json:"ss_rate_bps"`
	SSWageBaseCents money.Cents `json:"ss_wage_base_cents"`
	MedicareRateBPS int64       `json:"medicare_rate_bps"`
	Expression      string      `json:"expression"`
}

// FUTARule is the federal unemployment seed (net of typical credit).
type FUTARule struct {
	RateBPS       int64       `json:"rate_bps"`
	WageBaseCents money.Cents `json:"wage_base_cents"`
	Expression    string      `json:"expression"`
}

// DefaultUS2024 returns the 2024 US single-filer seed pack.
// Source: IRS Rev. Proc. 2023-34. Tenant rules can override every value.
func DefaultUS2024() USPack {
	return USPack{
		Key: "us-2024", Name: "United States (2024)", Year: 2024,
		Accounts: []Account{
			{Code: "1010", Name: "Checking", Type: "asset", Normal: "debit"},
			{Code: "1100", Name: "Accounts Receivable", Type: "asset", Normal: "debit"},
			{Code: "2010", Name: "Accounts Payable", Type: "liability", Normal: "credit"},
			{Code: "2100", Name: "Payroll Tax Payable", Type: "liability", Normal: "credit"},
			{Code: "2110", Name: "Wages Payable", Type: "liability", Normal: "credit"},
			{Code: "3010", Name: "Owner Capital", Type: "equity", Normal: "credit"},
			{Code: "4010", Name: "Service Revenue", Type: "income", Normal: "credit"},
			{Code: "5010", Name: "Wages Expense", Type: "expense", Normal: "debit"},
			{Code: "5020", Name: "Payroll Tax Expense", Type: "expense", Normal: "debit"},
			{Code: "5030", Name: "Office Expense", Type: "expense", Normal: "debit"},
			{Code: "1510", Name: "Fixed Assets", Type: "asset", Normal: "debit"},
			{Code: "1520", Name: "Accumulated Depreciation", Type: "asset", Normal: "credit"},
			{Code: "2105", Name: "Sales Tax Payable", Type: "liability", Normal: "credit"},
			{Code: "4090", Name: "FX Gain", Type: "income", Normal: "credit"},
			{Code: "5040", Name: "Depreciation Expense", Type: "expense", Normal: "debit"},
			{Code: "5050", Name: "FX Loss", Type: "expense", Normal: "debit"},
		},
		PayElements: []PayElement{
			{Code: "base_pay", Name: "Base Pay", Kind: "earning"},
			{Code: "overtime", Name: "Overtime Pay", Kind: "earning"},
			{Code: "bonus", Name: "Bonus", Kind: "earning"},
			{Code: "federal_tax", Name: "Federal Income Tax", Kind: "deduction"},
			{Code: "state_tax", Name: "State Income Tax", Kind: "deduction"},
			{Code: "social_security", Name: "Social Security", Kind: "deduction"},
			{Code: "medicare", Name: "Medicare", Kind: "deduction"},
			{Code: "futa", Name: "FUTA (employer)", Kind: "employer_cost"},
			{Code: "fica_employer", Name: "FICA (employer)", Kind: "employer_cost"},
		},
		Federal: TaxRule{
			StandardDeductionCents: 1460000, // $14,600 (2024 single)
			Bands: []struct {
				UpToCents int64 `json:"up_to_cents"`
				RateBPS   int64 `json:"rate_bps"`
			}{
				{UpToCents: 1160000, RateBPS: 1000},
				{UpToCents: 4715000, RateBPS: 1200},
				{UpToCents: 10052500, RateBPS: 2200},
				{UpToCents: 19195000, RateBPS: 2400},
				{UpToCents: 24372500, RateBPS: 3200},
				{UpToCents: 38390000, RateBPS: 3500},
				{UpToCents: -1, RateBPS: 3700},
			},
			PayPeriodsPerYear: 12,
			// Nested-band expression in the allow-list evaluator (if/max only).
			// Returns the per-period amount: annual bracket tax / pay_periods.
			// Cumulative bases: 116000, 542600, 1716850, 3911050, 5567850, 10473975.
			Expression: "if(max(annual_gross_cents-1460000,0)<=1160000,max(annual_gross_cents-1460000,0)*0.1,if(max(annual_gross_cents-1460000,0)<=4715000,116000+(max(annual_gross_cents-1460000,0)-1160000)*0.12,if(max(annual_gross_cents-1460000,0)<=10052500,542600+(max(annual_gross_cents-1460000,0)-4715000)*0.22,if(max(annual_gross_cents-1460000,0)<=19195000,1716850+(max(annual_gross_cents-1460000,0)-10052500)*0.24,if(max(annual_gross_cents-1460000,0)<=24372500,3911050+(max(annual_gross_cents-1460000,0)-19195000)*0.32,if(max(annual_gross_cents-1460000,0)<=38390000,5567850+(max(annual_gross_cents-1460000,0)-24372500)*0.35,10473975+(max(annual_gross_cents-1460000,0)-38390000)*0.37))))))/pay_periods",
		},
		FICA: FICARule{
			SSRateBPS: 620, MedicareRateBPS: 145,
			SSWageBaseCents: 16860000, // $168,600 (2024)
						// Year-capped: Social Security applies only to taxable pay up to
			// the wage base for the whole year. ytd_before_cents is taxable
			// pay already paid this year. Medicare has no cap.
			Expression: "max(min(ytd_before_cents+gross_cents,16860000)-ytd_before_cents,0)*0.062+gross_cents*0.0145",
		},
		FUTA: FUTARule{
			RateBPS: 60, WageBaseCents: 700000, // 0.6% net on first $7,000 (2024)
						// Year-capped the same way: only pay up to the $7,000 base,
			// counting pay already made this year.
			Expression: "max(min(ytd_before_cents+gross_cents,700000)-ytd_before_cents,0)*0.006",
		},
		PayslipTemplate: "default_payslip",
	}
}

// Install copies the pack into a tenant: accounts, pay elements, rules,
// payroll workflow, and the payslip template. Runs inside the tenant tx.
func Install(ctx context.Context, tx pgx.Tx, tenantID string, p USPack) error {
	// Accounts
	for _, a := range p.Accounts {
		if _, err := tx.Exec(ctx, `
			insert into accounts (tenant_id, code, name, type, normal) values ($1,$2,$3,$4,$5)
			on conflict (tenant_id, code) do nothing`,
			tenantID, a.Code, a.Name, a.Type, a.Normal); err != nil {
			return fmt.Errorf("account %s: %w", a.Code, err)
		}
	}
	// Pay elements
	for _, pe := range p.PayElements {
		taxable := pe.Kind == "earning"
		if _, err := tx.Exec(ctx, `
			insert into pay_elements (tenant_id, code, name, kind, taxable) values ($1,$2,$3,$4,$5)
			on conflict (tenant_id, code) do nothing`,
			tenantID, pe.Code, pe.Name, pe.Kind, taxable); err != nil {
			return fmt.Errorf("pay element %s: %w", pe.Code, err)
		}
	}
	// Rules: federal, fica, futa — each with a test case.
	if err := installRule(ctx, tx, tenantID, "us_federal_tax", "federal_income_tax", p.Federal.Expression, p.Federal, []map[string]any{
		{"input": map[string]any{"annual_gross_cents": 5000000, "pay_periods": 12}, "expected": 33467},
		{"input": map[string]any{"annual_gross_cents": 600000, "pay_periods": 12}, "expected": 0},
		{"input": map[string]any{"annual_gross_cents": 50000000, "pay_periods": 12}, "expected": 1185790},
	}); err != nil {
		return err
	}
	if err := installRule(ctx, tx, tenantID, "us_fica", "fica", p.FICA.Expression, p.FICA, []map[string]any{
		{"input": map[string]any{"gross_cents": 1000000, "ytd_before_cents": 0}, "expected": 76500},
		// Straddles the $168,600 cap: only $600 of this $1,000 is SS-taxable.
		{"input": map[string]any{"gross_cents": 100000, "ytd_before_cents": 16800000}, "expected": 5170},
		// Past the cap: Social Security 0, Medicare still applies.
		{"input": map[string]any{"gross_cents": 100000, "ytd_before_cents": 17000000}, "expected": 1450},
	}); err != nil {
		return err
	}
	if err := installRule(ctx, tx, tenantID, "us_futa", "futa", p.FUTA.Expression, p.FUTA, []map[string]any{
		{"input": map[string]any{"gross_cents": 1000000, "ytd_before_cents": 0}, "expected": 4200},
		// Only $100 of wage base left this year.
		{"input": map[string]any{"gross_cents": 100000, "ytd_before_cents": 690000}, "expected": 60},
		// Base used up: no FUTA on later pay.
		{"input": map[string]any{"gross_cents": 100000, "ytd_before_cents": 700000}, "expected": 0},
	}); err != nil {
		return err
	}
	// Overtime: 1.5x the hourly rate. Tenants edit multiplier_x100 in params.
	if err := installRule(ctx, tx, tenantID, "overtime_multiplier", "overtime", "150", map[string]any{"multiplier_x100": 150}, []map[string]any{}); err != nil {
		return err
	}
	// Payroll journal mapping: account codes as data, tenant-editable.
	journalParams := map[string]any{
		"wages_expense": "5010", "employer_tax_expense": "5020",
		"wages_payable": "2110", "payroll_tax_payable": "2100",
	}
	if err := installRule(ctx, tx, tenantID, "payroll_journal_mapping", "payroll_journal", "0", journalParams, []map[string]any{}); err != nil {
		return err
	}
	if err := installRule(ctx, tx, tenantID, "accounting_journal_mapping", "accounting_journal", "0", acctMappingParams(), []map[string]any{}); err != nil {
		return err
	}
	// State tax placeholder: 0% until a tenant adds their own state rule.
	// A tenant approves a rule named us_state_tax to turn this on.
	if err := installRule(ctx, tx, tenantID, "us_state_tax", "state_income_tax", "gross_cents * 0", map[string]any{}, []map[string]any{
		{"input": map[string]any{"gross_cents": 1000000}, "expected": 0},
	}); err != nil {
		return err
	}
	if err := completeBatchRules(ctx, tx, tenantID, "US", "2024-01-01", "IRS 2024", "ach", 2200); err != nil {
		return err
	}
	// Payroll workflow: draft -> pending_approval -> approved -> posted.
	steps, _ := json.Marshal([]map[string]any{
		{"state": "draft", "next": "pending_approval"},
		{"state": "pending_approval", "next": "approved", "guard": "role:manager"},
		{"state": "approved", "next": "posted"},
		{"state": "posted", "next": "paid"},
	})
	if _, err := tx.Exec(ctx, `
		insert into workflow_defs (tenant_id, key, label, steps, version) values ($1,'payroll','Payroll approval',$2,1)
		on conflict (tenant_id, key, version) do nothing`, tenantID, steps); err != nil {
		return fmt.Errorf("workflow: %w", err)
	}
	// Payslip template
	if _, err := tx.Exec(ctx, `
		insert into document_templates (tenant_id, key, kind, body, version, active)
		values ($1,'default_payslip','payslip',$2,1,true)
		on conflict (tenant_id, key, version) do nothing`,
		tenantID, PayslipBody); err != nil {
		return fmt.Errorf("template: %w", err)
	}
	// Default agent policy: draft pay runs and journals, direct reads only.
	if _, err := tx.Exec(ctx, `
		insert into policies (tenant_id, tool_key, risk, enabled)
		values ($1,'payroll.draft_run','write_draft',true),
		       ($1,'journal.draft','write_draft',true),
		       ($1,'employee.read','read',true)
		on conflict do nothing`, tenantID); err != nil {
		return fmt.Errorf("policies: %w", err)
	}
	return audit.Write(ctx, tx, tenantID, "pack.install", "pack", p.Key, nil,
		map[string]any{"key": p.Key, "year": p.Year})
}

// acctMappingParams are the default accounting codes as data.
// A tenant edits the accounting_journal_mapping rule to change any code.
func acctMappingParams() map[string]any {
	return map[string]any{
		"cash": "1010", "receivable": "1100", "payable": "2010",
		"tax_payable": "2100", "revenue": "4010",
		"default_expense": "5030", "asset": "1510", "accum": "1520",
		"depreciation": "5040", "opening_equity": "3010",
	}
}

// completeBatchRules installs the data-driven pay-completeness rules:
// net-pay and garnishment floors (0 = no floor set here), and the bank-file
// scheme (ACH for US, BACS for UK). Missing rules are safe in the engine
// (0 / fallback), so these are seeds a tenant can edit, not code constants.
func completeBatchRules(ctx context.Context, tx pgx.Tx, tenantID, country, effFrom, source, scheme string, suppBPS int64) error {
	if err := installRuleFor(ctx, tx, tenantID, country, effFrom, source, "supplemental_tax_bps", "supplemental_tax", "0", map[string]any{"bps": suppBPS}, []map[string]any{}); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, country, effFrom, source, "net_pay_floor", "net_pay_guard", "0", map[string]any{"amount_cents": 0}, []map[string]any{}); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, country, effFrom, source, "garnishment_floor", "net_pay_guard", "0", map[string]any{"amount_cents": 0}, []map[string]any{}); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, country, effFrom, source, "payment_file_format", "bank_file", "0", map[string]any{"scheme": scheme}, []map[string]any{}); err != nil {
		return err
	}
	return nil
}

func installRule(ctx context.Context, tx pgx.Tx, tenantID, code, module, expr string, params any, tests []map[string]any) error {
	return installRuleFor(ctx, tx, tenantID, "US", "2024-01-01", "IRS 2024", code, module, expr, params, tests)
}

// installRuleFor is installRule with the country, effective date and source
// as data, so other packs (UK) reuse it without code changes.
func installRuleFor(ctx context.Context, tx pgx.Tx, tenantID, country, effFrom, source, code, module, expr string, params any, tests []map[string]any) error {
	paramsJSON, _ := json.Marshal(params)
	testsJSON, _ := json.Marshal(tests)
	var ruleID string
	err := tx.QueryRow(ctx, `
		select id from rules
		where coalesce(tenant_id::text,'')=coalesce($2::text,'') and code=$1 and scope='country'
		  and coalesce(country,'')=$3 and coalesce(region,'')=''`, code, tenantID, country).Scan(&ruleID)
	if err == pgx.ErrNoRows {
		err = tx.QueryRow(ctx, `
			insert into rules (code, scope, tenant_id, country, module, status)
			values ($1,'country',$2,$3,$4,'approved')
			returning id`, code, tenantID, country, module).Scan(&ruleID)
	}
	if err != nil {
		return fmt.Errorf("rule %s: %w", code, err)
	}
	if _, err := tx.Exec(ctx, `update rules set status='approved', module=$2 where id=$1`, ruleID, module); err != nil {
		return fmt.Errorf("rule %s: %w", code, err)
	}
	var versionID string
	err = tx.QueryRow(ctx, `
		insert into rule_versions (tenant_id, rule_id, version, expression, params, test_cases, effective_from, source)
		values ($1,$2,1,$3,$4,$5,$6::date,$7)
		on conflict (rule_id, version) do update set expression=excluded.expression, params=excluded.params, test_cases=excluded.test_cases
		returning id`, tenantID, ruleID, expr, paramsJSON, testsJSON, effFrom, source).Scan(&versionID)
	if err != nil {
		return fmt.Errorf("rule version %s: %w", code, err)
	}
	_, err = tx.Exec(ctx, `update rules set active_version_id=$2 where id=$1`, ruleID, versionID)
	return err
}

// DefaultUK2024 returns the 2024/25 UK seed pack (England, student 1257L).
// Source: HMRC 2024/25 rates. Tax year starts 6 April. PAYE is cumulative:
// the uk_paye expression returns tax due since 6 April on tytd_after_cents;
// payroll subtracts tax already paid. NIC is per-period (not cumulative):
// employee 8% over the primary threshold, 2% above the upper limit;
// employer 13.8% over the secondary threshold.
func DefaultUK2024() USPack {
	payElems := []PayElement{
		{Code: "base_pay", Name: "Base Pay", Kind: "earning"},
		{Code: "overtime", Name: "Overtime Pay", Kind: "earning"},
		{Code: "bonus", Name: "Bonus", Kind: "earning"},
		{Code: "income_tax", Name: "Income Tax (PAYE)", Kind: "deduction"},
		{Code: "employee_nic", Name: "Employee NIC", Kind: "deduction"},
		{Code: "employer_nic", Name: "Employer NIC", Kind: "employer_cost"},
	}
	return USPack{
		Key: "uk-2024", Name: "United Kingdom (2024/25)", Year: 2024,
		Accounts: []Account{
			{Code: "1010", Name: "Checking", Type: "asset", Normal: "debit"},
			{Code: "1100", Name: "Accounts Receivable", Type: "asset", Normal: "debit"},
			{Code: "2010", Name: "Accounts Payable", Type: "liability", Normal: "credit"},
			{Code: "2100", Name: "Payroll Tax Payable", Type: "liability", Normal: "credit"},
			{Code: "2110", Name: "Wages Payable", Type: "liability", Normal: "credit"},
			{Code: "3010", Name: "Owner Capital", Type: "equity", Normal: "credit"},
			{Code: "4010", Name: "Service Revenue", Type: "income", Normal: "credit"},
			{Code: "5010", Name: "Wages Expense", Type: "expense", Normal: "debit"},
			{Code: "5020", Name: "Payroll Tax Expense", Type: "expense", Normal: "debit"},
			{Code: "5030", Name: "Office Expense", Type: "expense", Normal: "debit"},
			{Code: "1510", Name: "Fixed Assets", Type: "asset", Normal: "debit"},
			{Code: "1520", Name: "Accumulated Depreciation", Type: "asset", Normal: "credit"},
			{Code: "2105", Name: "Sales Tax Payable", Type: "liability", Normal: "credit"},
			{Code: "4090", Name: "FX Gain", Type: "income", Normal: "credit"},
			{Code: "5040", Name: "Depreciation Expense", Type: "expense", Normal: "debit"},
			{Code: "5050", Name: "FX Loss", Type: "expense", Normal: "debit"},
		},
		PayElements: payElems,
		Federal: TaxRule{
			StandardDeductionCents: 1257000, // personal allowance (1257L)
			Bands: []struct {
				UpToCents int64 `json:"up_to_cents"`
				RateBPS   int64 `json:"rate_bps"`
			}{
				{UpToCents: 3770000, RateBPS: 2000},
				{UpToCents: 12514000, RateBPS: 4000},
				{UpToCents: -1, RateBPS: 4500},
			},
			PayPeriodsPerYear: 12,
									// Cumulative PAYE due since 6 April. HMRC annualises: cum pay
			// x 12/period_number, apply annual allowance+bands, x period/12.
			// period_number is the tax-period count incl. this period (1..12).
			// Taxable bands above allowance: 20% to 3770000, 40% to 11257000
			// (=125140 gross - 12570 allowance), 45% above.
			// Bases: 754000 (3770000*0.2), 3748800 (754000+7486000*0.4).
			Expression: "(if(max(tytd_after_cents*12/max(period_number,1)-1257000,0)<=3770000,max(tytd_after_cents*12/max(period_number,1)-1257000,0)*0.2,if(max(tytd_after_cents*12/max(period_number,1)-1257000,0)<=11257000,754000+(max(tytd_after_cents*12/max(period_number,1)-1257000,0)-3770000)*0.4,3748800+(max(tytd_after_cents*12/max(period_number,1)-1257000,0)-11257000)*0.45)))*max(period_number,1)/12",
		},
		FICA: FICARule{
			SSRateBPS: 800, MedicareRateBPS: 200,
			SSWageBaseCents: 5027000, // upper earnings limit \u00a350,270/yr (monthly 418900)
			// Employee NIC per period is computed in pounds-free cents from the
			// monthly thresholds: 242\u00a3/mo primary, 4189\u00a3/mo upper.
			// 8% between PT and UEL, 2% above. Written on monthly gross.
			Expression: "max(min(gross_cents,418900)-24200,0)*0.08+max(gross_cents-418900,0)*0.02",
		},
		FUTA: FUTARule{
			RateBPS: 1380, WageBaseCents: 75800, // employer NIC: 13.8% over secondary threshold 758\u00a3/mo
			Expression: "max(gross_cents-75800,0)*0.138",
		},
		PayslipTemplate: "default_payslip",
	}
}

// InstallUK copies the UK pack into a tenant. PAYE is cumulative, so the
// tax_year_start rule sets 6 April; NIC rules are per-period. Overtime and
// journal mapping are shared with the US pack and installed the same way.
func InstallUK(ctx context.Context, tx pgx.Tx, tenantID string, p USPack) error {
	for _, a := range p.Accounts {
		if _, err := tx.Exec(ctx, `
			insert into accounts (tenant_id, code, name, type, normal) values ($1,$2,$3,$4,$5)
			on conflict (tenant_id, code) do nothing`,
			tenantID, a.Code, a.Name, a.Type, a.Normal); err != nil {
			return fmt.Errorf("account %s: %w", a.Code, err)
		}
	}
	for _, pe := range p.PayElements {
		taxable := pe.Kind == "earning"
		if _, err := tx.Exec(ctx, `
			insert into pay_elements (tenant_id, code, name, kind, taxable) values ($1,$2,$3,$4,$5)
			on conflict (tenant_id, code) do nothing`,
			tenantID, pe.Code, pe.Name, pe.Kind, taxable); err != nil {
			return fmt.Errorf("pay element %s: %w", pe.Code, err)
		}
	}
	// Tax year start: 6 April (month/day as data).
	if err := installRuleFor(ctx, tx, tenantID, "GB", "2024-04-06", "HMRC 2024/25", "tax_year_start", "payroll_calendar", "0", map[string]any{"start_month": 4, "start_day": 6}, []map[string]any{}); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, "GB", "2024-04-06", "HMRC 2024/25", "uk_paye", "income_tax", p.Federal.Expression, p.Federal, []map[string]any{
		{"input": map[string]any{"tytd_after_cents": 300000, "period_number": 1}, "expected": 39050},
		{"input": map[string]any{"tytd_after_cents": 1000000, "period_number": 12}, "expected": 0},
		{"input": map[string]any{"tytd_after_cents": 1500000, "period_number": 6}, "expected": 174300},
		{"input": map[string]any{"tytd_after_cents": 6000000, "period_number": 12}, "expected": 1143200},
	}); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, "GB", "2024-04-06", "HMRC 2024/25", "uk_employee_nic", "nic", p.FICA.Expression, p.FICA, []map[string]any{
		{"input": map[string]any{"gross_cents": 300000}, "expected": 22064},
		{"input": map[string]any{"gross_cents": 500000}, "expected": 33198},
		{"input": map[string]any{"gross_cents": 20000}, "expected": 0},
	}); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, "GB", "2024-04-06", "HMRC 2024/25", "uk_employer_nic", "nic", p.FUTA.Expression, p.FUTA, []map[string]any{
		{"input": map[string]any{"gross_cents": 300000}, "expected": 30940},
		{"input": map[string]any{"gross_cents": 75000}, "expected": 0},
		{"input": map[string]any{"gross_cents": 500000}, "expected": 58540},
	}); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, "GB", "2024-04-06", "HMRC 2024/25", "overtime_multiplier", "overtime", "150", map[string]any{"multiplier_x100": 150}, []map[string]any{}); err != nil {
		return err
	}
	journalParams := map[string]any{
		"wages_expense": "5010", "employer_tax_expense": "5020",
		"wages_payable": "2110", "payroll_tax_payable": "2100",
	}
	if err := installRuleFor(ctx, tx, tenantID, "GB", "2024-04-06", "HMRC 2024/25", "payroll_journal_mapping", "payroll_journal", "0", journalParams, []map[string]any{}); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, "GB", "2024-04-06", "HMRC 2024/25", "accounting_journal_mapping", "accounting_journal", "0", acctMappingParams(), []map[string]any{}); err != nil {
		return err
	}
	if err := completeBatchRules(ctx, tx, tenantID, "GB", "2024-04-06", "HMRC 2024/25", "bacs", 0); err != nil {
		return err
	}
	steps, _ := json.Marshal([]map[string]any{
		{"state": "draft", "next": "pending_approval"},
		{"state": "pending_approval", "next": "approved", "guard": "role:manager"},
		{"state": "approved", "next": "posted"},
		{"state": "posted", "next": "paid"},
	})
	if _, err := tx.Exec(ctx, `
		insert into workflow_defs (tenant_id, key, label, steps, version) values ($1,'payroll','Payroll approval',$2,1)
		on conflict (tenant_id, key, version) do nothing`, tenantID, steps); err != nil {
		return fmt.Errorf("workflow: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		insert into document_templates (tenant_id, key, kind, body, version, active)
		values ($1,'default_payslip','payslip',$2,1,true)
		on conflict (tenant_id, key, version) do nothing`,
		tenantID, PayslipBody); err != nil {
		return fmt.Errorf("template: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		insert into policies (tenant_id, tool_key, risk, enabled)
		values ($1,'payroll.draft_run','write_draft',true),
		       ($1,'journal.draft','write_draft',true),
		       ($1,'employee.read','read',true)
		on conflict do nothing`, tenantID); err != nil {
		return fmt.Errorf("policies: %w", err)
	}
	return audit.Write(ctx, tx, tenantID, "pack.install", "pack", p.Key, nil,
		map[string]any{"key": p.Key, "year": p.Year})
}

// PayslipBody is the default payslip template ({{variable}} substitution by the document engine).
const PayslipBody = `PAYSLIP
Employee: {{employee_name}}
Period: {{period_start}} to {{period_end}}
Pay date: {{pay_date}}
---
Gross: {{gross}}
Federal tax: {{federal_tax}}
State tax: {{state_tax}}
Social Security: {{social_security}}
Medicare: {{medicare}}
Other deductions: {{other_deductions}}
---
Net pay: {{net}}
Employer costs: {{employer_costs}}
`

// _ keeps httpx referenced if helpers move packages.
var _ = httpx.TenantID
