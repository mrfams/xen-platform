package pack

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
)

// DefaultGambia2026 returns the Gambia seed pack. All numbers are data
// with source and effective date; a tenant can edit every value.
//
// Sources (checked during build):
//   - GRA monthly PAYE table: D0-3,000 nil; 3,001-3,833 5%;
//     3,834-4,667 10%; 4,668-5,500 15%; 5,501-6,333 20%; above 6,333 25%
//     (non-cumulative monthly method). Annual bands are the same rates
//     on D36,000 / 46,000 / 56,000 / 66,000 / 76,000.
//   - SSHFC NPF: 15% of basic salary = employee 5% + employer 10%,
//     no ceiling. (FPS 15% employer-only and the IICF 1% capped at
//     D15/month are scheme-dependent; tenants add them as their own
//     rules -- the engine base here is basic pay, proxied by taxable
//     gross, since Flow has no separate "basic" component yet.)
//
// Money unit: the engine works in integer minor units. 1 dalasi =
// 100 bututs, so every dalasi figure below is stored x100. Currency
// GMD is set on the tenant, not in Go code.
func DefaultGambia2026() USPack {
	payElems := []PayElement{
		{Code: "base_pay", Name: "Basic Salary", Kind: "earning"},
		{Code: "overtime", Name: "Overtime Pay", Kind: "earning"},
		{Code: "bonus", Name: "Bonus", Kind: "earning"},
		{Code: "paye", Name: "PAYE (GRA)", Kind: "deduction"},
		{Code: "employee_npf", Name: "NPF (employee 5%)", Kind: "deduction"},
		{Code: "employer_npf", Name: "NPF (employer 10%)", Kind: "employer_cost"},
	}
	return USPack{
		Key: "gm-2026", Name: "Gambia (2026)", Year: 2026,
		Accounts: []Account{
			{Code: "1010", Name: "Checking", Type: "asset", Normal: "debit"},
			{Code: "1100", Name: "Accounts Receivable", Type: "asset", Normal: "debit"},
			{Code: "2010", Name: "Accounts Payable", Type: "liability", Normal: "credit"},
			{Code: "2100", Name: "Payroll Tax Payable", Type: "liability", Normal: "credit"},
			{Code: "2110", Name: "Wages Payable", Type: "liability", Normal: "credit"},
			{Code: "3010", Name: "Owner Capital", Type: "equity", Normal: "credit"},
			{Code: "4010", Name: "Revenue", Type: "income", Normal: "credit"},
			{Code: "5010", Name: "Wages Expense", Type: "expense", Normal: "debit"},
			{Code: "5020", Name: "Payroll Tax Expense", Type: "expense", Normal: "debit"},
			{Code: "5030", Name: "Office Expense", Type: "expense", Normal: "debit"},
			{Code: "1510", Name: "Fixed Assets", Type: "asset", Normal: "debit"},
			{Code: "1520", Name: "Accumulated Depreciation", Type: "asset", Normal: "credit"},
			{Code: "2105", Name: "VAT Payable", Type: "liability", Normal: "credit"},
			{Code: "4090", Name: "FX Gain", Type: "income", Normal: "credit"},
			{Code: "5040", Name: "Depreciation Expense", Type: "expense", Normal: "debit"},
			{Code: "5050", Name: "FX Loss", Type: "expense", Normal: "debit"},
		},
		PayElements: payElems,
		Federal: TaxRule{
			StandardDeductionCents: 0,
			Bands: []struct {
				UpToCents int64 `json:"up_to_cents"`
				RateBPS   int64 `json:"rate_bps"`
			}{
				{UpToCents: 3600000, RateBPS: 0},
				{UpToCents: 4600000, RateBPS: 500},
				{UpToCents: 5600000, RateBPS: 1000},
				{UpToCents: 6600000, RateBPS: 1500},
				{UpToCents: 7600000, RateBPS: 2000},
				{UpToCents: -1, RateBPS: 2500},
			},
			PayPeriodsPerYear: 12,
			// Monthly non-cumulative PAYE on gross_cents (taxable pay).
			// Monthly thresholds in bututs: 300000 nil to; then 5% on the
			// slice to 383300, 10% to 466700, 15% to 550000, 20% to 633300,
						// 25% above. Bases: 4165, 12485, 24935, 41595.
			Expression: "if(gross_cents<=300000,0,if(gross_cents<=383300,(gross_cents-300000)*0.05,if(gross_cents<=466700,4165+(gross_cents-383300)*0.10,if(gross_cents<=550000,12485+(gross_cents-466700)*0.15,if(gross_cents<=633300,24935+(gross_cents-550000)*0.20,41595+(gross_cents-633300)*0.25)))))",
		},
		FICA: FICARule{
			SSRateBPS: 500, MedicareRateBPS: 0,
			SSWageBaseCents: 0, // NPF has no ceiling
			Expression:      "gross_cents*0.05",
		},
		FUTA: FUTARule{
			RateBPS:       1000,
			WageBaseCents: 0,
			Expression:    "gross_cents*0.10",
		},
		PayslipTemplate: "default_payslip",
	}
}

// InstallGM copies the Gambia pack into a tenant. PAYE is monthly and
// non-cumulative, so cumFed stays off and no tax-year rule is needed
// (Jan 1 year start is the tenant calendar default). NPF uses basic
// pay; the engine base is taxable gross.
func InstallGM(ctx context.Context, tx pgx.Tx, tenantID string, p USPack) error {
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
	if err := installRuleFor(ctx, tx, tenantID, "GM", "2026-01-01", "GRA/SSHFC 2026", "gm_paye", "income_tax", p.Federal.Expression, p.Federal, []map[string]any{
		{"input": map[string]any{"gross_cents": 300000}, "expected": 0},
		{"input": map[string]any{"gross_cents": 383300}, "expected": 4165},
		{"input": map[string]any{"gross_cents": 500000}, "expected": 17480},
		{"input": map[string]any{"gross_cents": 1000000}, "expected": 133270},
	}); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, "GM", "2026-01-01", "SSHFC", "gm_employee_npf", "npf", p.FICA.Expression, p.FICA, []map[string]any{
		{"input": map[string]any{"gross_cents": 500000}, "expected": 25000},
		{"input": map[string]any{"gross_cents": 333333}, "expected": 16667},
	}); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, "GM", "2026-01-01", "SSHFC", "gm_employer_npf", "npf", p.FUTA.Expression, p.FUTA, []map[string]any{
		{"input": map[string]any{"gross_cents": 500000}, "expected": 50000},
		{"input": map[string]any{"gross_cents": 333333}, "expected": 33333},
	}); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, "GM", "2026-01-01", "GRA/SSHFC 2026", "overtime_multiplier", "overtime", "150", map[string]any{"multiplier_x100": 150}, []map[string]any{}); err != nil {
		return err
	}
	journalParams := map[string]any{
		"wages_expense": "5010", "employer_tax_expense": "5020",
		"wages_payable": "2110", "payroll_tax_payable": "2100",
	}
	if err := installRuleFor(ctx, tx, tenantID, "GM", "2026-01-01", "GRA/SSHFC 2026", "payroll_journal_mapping", "payroll_journal", "0", journalParams, []map[string]any{}); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, "GM", "2026-01-01", "GRA/SSHFC 2026", "accounting_journal_mapping", "accounting_journal", "0", acctMappingParams(), []map[string]any{}); err != nil {
		return err
	}
	if err := completeBatchRules(ctx, tx, tenantID, "GM", "2026-01-01", "GRA/SSHFC 2026", "eft", 0); err != nil {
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
