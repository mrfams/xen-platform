package pack

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/money"
)

// Country packs are JSON data now (packs/<country>/<year>.json) installed
// by InstallPack in packjson.go. This file keeps only shared helpers and
// the US-shaped types still referenced by tests. Country builders and
// per-country installers were deleted after GM/US/UK parity proved.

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

// TaxRule is the shared income-tax rule shape (tests + legacy types).
type TaxRule struct {
	Expression string `json:"expression"`
}

// FederalRule is an alias kept for test compatibility.
type FederalRule = TaxRule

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
func completeBatchRules(ctx context.Context, tx pgx.Tx, tenantID, country, effFrom, source, scheme string, suppBPS int64, packVersionID string) error {
	if err := installRuleFor(ctx, tx, tenantID, country, effFrom, source, "supplemental_tax_bps", "supplemental_tax", "0", map[string]any{"bps": suppBPS}, []map[string]any{}, packVersionID); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, country, effFrom, source, "net_pay_floor", "net_pay_guard", "0", map[string]any{"amount_cents": 0}, []map[string]any{}, packVersionID); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, country, effFrom, source, "garnishment_floor", "net_pay_guard", "0", map[string]any{"amount_cents": 0}, []map[string]any{}, packVersionID); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, country, effFrom, source, "payment_file_format", "bank_file", "0", map[string]any{"scheme": scheme}, []map[string]any{}, packVersionID); err != nil {
		return err
	}
	return nil
}

func installRule(ctx context.Context, tx pgx.Tx, tenantID, code, module, expr string, params any, tests []map[string]any) error {
	return installRuleFor(ctx, tx, tenantID, "US", "2024-01-01", "IRS 2024", code, module, expr, params, tests, "")
}

// installRuleFor is installRule with the country, effective date and source
// as data, so other packs (UK) reuse it without code changes.
func installRuleFor(ctx context.Context, tx pgx.Tx, tenantID, country, effFrom, source, code, module, expr string, params any, tests []map[string]any, packVersionID string) error {
	paramsJSON, _ := json.Marshal(params)
	testsJSON, _ := json.Marshal(tests)
	_, err := upsertCountryRuleVersion(ctx, tx, tenantID, country, effFrom, source, code, module, expr, paramsJSON, testsJSON, packVersionID)
	return err
}


// PayslipBody is the default payslip template ({{variable}} substitution by the document engine).
const PayslipBody = `PAYSLIP
Employee: {{employee_name}}
Period: {{period_start}} to {{period_end}}
Pay date: {{pay_date}}
---
Gross: {{gross}}
Before-tax deductions: {{pretax}}
Federal tax: {{federal_tax}}
State tax: {{state_tax}}
Social Security: {{social_security}}
Medicare: {{medicare}}
Other deductions: {{other_deductions}}
---
Net pay: {{net}}
Employer costs: {{employer_costs}}
`

