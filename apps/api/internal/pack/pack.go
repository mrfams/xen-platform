package pack

import (
	"context"
	"encoding/json"
	"fmt"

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

