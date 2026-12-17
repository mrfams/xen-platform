package pack

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/money"
	"flow/api/internal/rulcalc"
)

//go:embed packs/*/*.json
var packFS embed.FS

// PackJSON is one country pack file (packs/<country>/<year>.json). Lines
// are data: rates, order, side, base, cumulative flag, account code,
// tax group, legacy slot and exemption flag. The engine loops lines.
type PackJSON struct {
	Key             string         `json:"key"`
	Name            string         `json:"name"`
	Year            int            `json:"year"`
	Country         string         `json:"country"`
	Currency        string         `json:"currency"`
	EffectiveFrom   string         `json:"effective_from"`
	EffectiveTo     *string        `json:"effective_to"`
	Source          string         `json:"source"`
	Status          string         `json:"status"` // draft|verified|published; draft installs as approved rules for testing but is labelled draft; published requires tests (already gated)
	TaxYearStartMD  *TaxYearStart  `json:"tax_year_start"`
	SupplementalBPS int64          `json:"supplemental_bps"`
	Accounts        []Account      `json:"accounts"`
	PayElements     []PayElement   `json:"pay_elements"`
	Lines           []PackLine     `json:"lines"`
	JournalMapping  map[string]string `json:"journal_mapping"`
	PaymentScheme   string         `json:"payment_scheme"`
}

// TaxYearStart is {start_month,start_day} as data.
type TaxYearStart struct {
	StartMonth int `json:"start_month"`
	StartDay   int `json:"start_day"`
}

// PackLine is one statutory line in a pack file.
type PackLine struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Module   string `json:"module"`
	Expression string `json:"expression"`
	Side     string `json:"side"`      // worker|employer|both
	Base     string `json:"base"`      // taxable|gross
	Order    int    `json:"order"`
	Cumulative bool `json:"cumulative"`
	AccountCode string `json:"account_code"`
	TaxGroup string `json:"tax_group"`
	Slot     string `json:"slot"`      // legacy column: federal|state|fica|futa|"" (parity only)
	ExemptFlag string `json:"exempt_flag"`
	TrailingEmployerShareBPS int64 `json:"trailing_employer_share_bps"`
	BeforeTax bool `json:"before_tax"`
	MirrorEmployer bool `json:"mirror_employer"`
	// Condition is an optional eligibility rule over employee
	// attributes (spec section 10). Raw JSON here to avoid an import
	// cycle: the engine parses it into payroll.Condition when it
	// loads statutory lines. Nil = always applies.
	Condition json.RawMessage `json:"condition,omitempty"`
	Tests    []rulcalc.TestCase `json:"tests"`
}

// LineVersion is "gm-2026" style pack key + version marker stored on payslips.
func (p PackJSON) VersionLabel() string { return p.Key }

// LoadPack reads an embedded pack file by key path, e.g. "gm/2026".
func LoadPack(path string) (PackJSON, error) {
	b, err := packFS.ReadFile("packs/" + path + ".json")
	if err != nil {
		return PackJSON{}, fmt.Errorf("pack %s: %w", path, err)
	}
	var p PackJSON
	if err := json.Unmarshal(b, &p); err != nil {
		return PackJSON{}, fmt.Errorf("pack %s parse: %w", path, err)
	}
	if err := p.Validate(); err != nil {
		return PackJSON{}, err
	}
	return p, nil
}

// ListPacks returns embedded pack paths.
func ListPacks() []string {
	entries, _ := packFS.ReadDir("packs")
	var out []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		sub, _ := packFS.ReadDir("packs/" + e.Name())
		for _, f := range sub {
			name := f.Name()
			if strings.HasSuffix(name, ".json") {
				out = append(out, e.Name()+"/"+strings.TrimSuffix(name, ".json"))
			}
		}
	}
	return out
}

// Validate checks pack shape before any test or write.
func (p PackJSON) Validate() error {
	if p.Key == "" || p.Country == "" {
		return fmt.Errorf("pack key/country required")
	}
	if len(p.Lines) == 0 {
		return fmt.Errorf("pack %s: no statutory lines", p.Key)
	}
	seen := map[string]bool{}
	for _, l := range p.Lines {
		if l.Code == "" || l.Expression == "" {
			return fmt.Errorf("pack %s: line code/expression required", p.Key)
		}
		if seen[l.Code] {
			return fmt.Errorf("pack %s: duplicate line %s", p.Key, l.Code)
		}
		seen[l.Code] = true
		switch l.Side {
		case "worker", "employer", "both":
		default:
			return fmt.Errorf("pack %s line %s: side must be worker/employer/both", p.Key, l.Code)
		}
	}
	return nil
}

// Test runs every line expression against its pack tests. A failing pack
// installs nothing (the caller checks this before any DB write).
func (p PackJSON) Test() error {
	for _, l := range p.Lines {
		if err := rulcalc.RunTests(l.Expression, l.Tests); err != nil {
			return fmt.Errorf("pack %s line %s: %w", p.Key, l.Code, err)
		}
	}
	return nil
}

// ParamsJSON is the rule_versions.params shape the engine reads back:
// statutory metadata travels with the expression as data.
func (l PackLine) ParamsJSON(p PackJSON) map[string]any {
	m := map[string]any{
		"statutory":      true,
		"name":           l.Name,
		"side":           l.Side,
		"base":           l.Base,
		"order":          l.Order,
		"cumulative":     l.Cumulative,
		"account_code":   l.AccountCode,
		"tax_group":      l.TaxGroup,
		"slot":           l.Slot,
		"exempt_flag":    l.ExemptFlag,
		"pack_key":       p.Key,
		"pack_version":   p.Key,
		"pack_status":    p.Status,
		"currency":       p.Currency,
		"trailing_employer_share_bps": l.TrailingEmployerShareBPS,
		"before_tax": l.BeforeTax,
		"mirror_employer": l.MirrorEmployer,
		"condition": l.Condition,
	}
	return m
}

// InstallPack is the ONE generic installer. It tests every line first;
// if any line fails its tests, nothing is written. On success it writes
// accounts, pay elements, statutory lines as approved dated rules,
// tax_year_start, supplemental, journal mapping, workflow and payslip
// template — same rows the old country installers wrote.
func InstallPack(ctx context.Context, tx pgx.Tx, tenantID string, p PackJSON) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if err := p.Test(); err != nil {
		return err
	}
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
	effFrom := p.EffectiveFrom
	if effFrom == "" {
		effFrom = "2024-01-01"
	}
	source := p.Source
	if source == "" {
		source = p.Key
	}
	for _, l := range p.Lines {
		tests := make([]map[string]any, 0, len(l.Tests))
		for _, tc := range l.Tests {
			input := map[string]any{}
			for k, v := range tc.Input {
				input[k] = v
			}
			tests = append(tests, map[string]any{"input": input, "expected": tc.Expected})
		}
		if err := installLine(ctx, tx, tenantID, p.Country, effFrom, source, l, l.ParamsJSON(p), tests); err != nil {
			return err
		}
	}
	if p.TaxYearStartMD != nil {
		if err := installRuleFor(ctx, tx, tenantID, p.Country, effFrom, source, "tax_year_start", "payroll_calendar", "0",
			map[string]any{"start_month": p.TaxYearStartMD.StartMonth, "start_day": p.TaxYearStartMD.StartDay}, []map[string]any{}); err != nil {
			return err
		}
	}
	if err := completeBatchRules(ctx, tx, tenantID, p.Country, effFrom, source, schemeOrDefault(p), p.SupplementalBPS); err != nil {
		return err
	}
	journalParams := map[string]any{}
	for k, v := range p.JournalMapping {
		journalParams[k] = v
	}
	if len(journalParams) == 0 {
		journalParams = map[string]any{
			"wages_expense": "5010", "employer_tax_expense": "5020",
			"wages_payable": "2110", "payroll_tax_payable": "2100",
		}
	}
	if err := installRuleFor(ctx, tx, tenantID, p.Country, effFrom, source, "payroll_journal_mapping", "payroll_journal", "0", journalParams, []map[string]any{}); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, p.Country, effFrom, source, "accounting_journal_mapping", "accounting_journal", "0", acctMappingParams(), []map[string]any{}); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, p.Country, effFrom, source, "overtime_multiplier", "overtime", "150",
		map[string]any{"multiplier_x100": 150}, []map[string]any{}); err != nil {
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
		// (Tool policies were dropped in migration 0019 with the old agent;
	// the current agent is gated server-side by role and actor type.)
	return audit.Write(ctx, tx, tenantID, "pack.install", "pack", p.Key, nil,
		map[string]any{"key": p.Key, "year": p.Year})
}

func schemeOrDefault(p PackJSON) string {
	if p.PaymentScheme != "" {
		return p.PaymentScheme
	}
	switch strings.ToUpper(p.Country) {
	case "GB":
		return "bacs"
	case "GM":
		return "eft"
	default:
		return "ach"
	}
}

// installLine writes one statutory line as an approved dated rule version.
func installLine(ctx context.Context, tx pgx.Tx, tenantID, country, effFrom, source string, l PackLine, params map[string]any, tests []map[string]any) error {
	paramsJSON, _ := json.Marshal(params)
	testsJSON, _ := json.Marshal(tests)
	var ruleID string
	err := tx.QueryRow(ctx, `
		select id from rules
		where coalesce(tenant_id::text,'')=coalesce($2::text,'') and code=$1 and scope='country'
		  and coalesce(country,'')=$3 and coalesce(region,'')=''`, l.Code, tenantID, country).Scan(&ruleID)
	if err == pgx.ErrNoRows {
		err = tx.QueryRow(ctx, `
			insert into rules (code, scope, tenant_id, country, module, status)
			values ($1,'country',$2,$3,$4,'approved')
			returning id`, l.Code, tenantID, country, moduleOf(l)).Scan(&ruleID)
	}
	if err != nil {
		return fmt.Errorf("rule %s: %w", l.Code, err)
	}
	if _, err := tx.Exec(ctx, `update rules set status='approved', module=$2 where id=$1`, ruleID, moduleOf(l)); err != nil {
		return fmt.Errorf("rule %s: %w", l.Code, err)
	}
	var versionID string
	err = tx.QueryRow(ctx, `
		insert into rule_versions (tenant_id, rule_id, version, expression, params, test_cases, effective_from, source)
		values ($1,$2,1,$3,$4,$5,$6::date,$7)
		on conflict (rule_id, version) do update set expression=excluded.expression, params=excluded.params, test_cases=excluded.test_cases
		returning id`, tenantID, ruleID, l.Expression, paramsJSON, testsJSON, effFrom, source).Scan(&versionID)
	if err != nil {
		return fmt.Errorf("rule version %s: %w", l.Code, err)
	}
	_, err = tx.Exec(ctx, `update rules set active_version_id=$2 where id=$1`, ruleID, versionID)
	return err
}

func moduleOf(l PackLine) string {
	if l.Module != "" {
		return l.Module
	}
	return "income_tax"
}

// _ keeps money referenced for pack params in JSON currency conversion.
var _ = money.Cents(0)
