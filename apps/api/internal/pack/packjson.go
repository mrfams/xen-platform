package pack

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
	"xeem/api/internal/money"
	"xeem/api/internal/rulcalc"
)

//go:embed packs/*/*.json
var packFS embed.FS

// PackJSON is one country pack file (packs/<country>/<year>.json). Lines
// are data: rates, order, side, base, cumulative flag, account code,
// tax group, legacy slot and exemption flag. The engine loops lines.
type PackJSON struct {
	Key             string            `json:"key"`
	Name            string            `json:"name"`
	Year            int               `json:"year"`
	Country         string            `json:"country"`
	Currency        string            `json:"currency"`
	EffectiveFrom   string            `json:"effective_from"`
	EffectiveTo     *string           `json:"effective_to"`
	Source          string            `json:"source"`
	Status          string            `json:"status"` // draft|verified|published; draft installs as approved rules for testing but is labelled draft; published requires tests (already gated)
	TaxYearStartMD  *TaxYearStart     `json:"tax_year_start"`
	SupplementalBPS int64             `json:"supplemental_bps"`
	Accounts        []Account         `json:"accounts"`
	PayElements     []PayElement      `json:"pay_elements"`
	Lines           []PackLine        `json:"lines"`
	JournalMapping  map[string]string `json:"journal_mapping"`
	PaymentScheme   string            `json:"payment_scheme"`
}

// TaxYearStart is {start_month,start_day} as data.
type TaxYearStart struct {
	StartMonth int `json:"start_month"`
	StartDay   int `json:"start_day"`
}

// PackLine is one statutory line in a pack file.
type PackLine struct {
	Code                     string `json:"code"`
	Name                     string `json:"name"`
	Module                   string `json:"module"`
	Expression               string `json:"expression"`
	Side                     string `json:"side"` // worker|employer|both
	Base                     string `json:"base"` // taxable|gross
	Order                    int    `json:"order"`
	Cumulative               bool   `json:"cumulative"`
	AccountCode              string `json:"account_code"`
	TaxGroup                 string `json:"tax_group"`
	Slot                     string `json:"slot"` // legacy column: federal|state|fica|futa|"" (parity only)
	ExemptFlag               string `json:"exempt_flag"`
	TrailingEmployerShareBPS int64  `json:"trailing_employer_share_bps"`
	BeforeTax                bool   `json:"before_tax"`
	MirrorEmployer           bool   `json:"mirror_employer"`
	// Condition is an optional eligibility rule over employee
	// attributes (spec section 10). Raw JSON here to avoid an import
	// cycle: the engine parses it into payroll.Condition when it
	// loads statutory lines. Nil = always applies.
	Condition json.RawMessage    `json:"condition,omitempty"`
	Tests     []rulcalc.TestCase `json:"tests"`
}

// LineVersion is "gm-2026" style pack key + version marker stored on payslips.
func (p PackJSON) VersionLabel() string { return p.Key }

// PackVersionRef identifies one row in the platform pack catalog.
type PackVersionRef struct {
	ID       string
	Key      string
	Version  int
	Status   string
	Checksum string
}

// PackChecksum returns a stable SHA-256 over the pack data.
func PackChecksum(p PackJSON) string {
	b, _ := json.Marshal(p)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// EnsureCatalogVersion is the exported wrapper around ensureCatalogVersion.
func EnsureCatalogVersionExport(ctx context.Context, tx pgx.Tx, p PackJSON) (PackVersionRef, error) {
	return ensureCatalogVersion(ctx, tx, p)
}

// ensureCatalogVersion stores the pack in the platform catalog. When the data
// is unchanged the current row is reused; when the data changed a new version
// row is added and the old version stays for history.
func ensureCatalogVersion(ctx context.Context, tx pgx.Tx, p PackJSON) (PackVersionRef, error) {
	checksum := PackChecksum(p)
	var cur PackVersionRef
	err := tx.QueryRow(ctx, `
		select id::text, pack_key, version, status, checksum
		from pack_versions where pack_key=$1 order by version desc limit 1`, p.Key).
		Scan(&cur.ID, &cur.Key, &cur.Version, &cur.Status, &cur.Checksum)
	if err == nil && cur.Checksum == checksum {
		return cur, nil
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return PackVersionRef{}, err
	}
	next := 1
	if err == nil {
		next = cur.Version + 1
	}
	status := p.Status
	if status == "" {
		status = "draft"
	}
	effFrom := p.EffectiveFrom
	if effFrom == "" {
		effFrom = "2024-01-01"
	}
	var effTo any
	if p.EffectiveTo != nil && *p.EffectiveTo != "" {
		effTo = *p.EffectiveTo
	}
	data, _ := json.Marshal(p)
	ref := PackVersionRef{Key: p.Key, Version: next, Status: status, Checksum: checksum}
	if err := tx.QueryRow(ctx, `
		insert into pack_versions
		  (pack_key, country, year, version, status, effective_from, effective_to, currency, checksum, data, published_at)
		values ($1,$2,$3,$4,$5,$6::date,$7::date,$8,$9,$10::jsonb,
		        case when $5 in ('published','verified') then now() else null end)
		returning id::text`, p.Key, p.Country, p.Year, next, status, effFrom, effTo,
		p.Currency, checksum, data).Scan(&ref.ID); err != nil {
		return PackVersionRef{}, fmt.Errorf("pack catalog %s: %w", p.Key, err)
	}
	return ref, nil
}

// SyncCatalog writes every embedded pack into the platform catalog. It is
// safe to run on every deploy: unchanged packs keep their version, changed
// packs get a new version row.
func SyncCatalog(ctx context.Context, tx pgx.Tx) ([]PackVersionRef, error) {
	var out []PackVersionRef
	for _, path := range ListPacks() {
		p, err := LoadPack(path)
		if err != nil {
			return nil, err
		}
		ref, err := ensureCatalogVersion(ctx, tx, p)
		if err != nil {
			return nil, err
		}
		out = append(out, ref)
	}
	return out, nil
}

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
		"statutory":                   true,
		"name":                        l.Name,
		"side":                        l.Side,
		"base":                        l.Base,
		"order":                       l.Order,
		"cumulative":                  l.Cumulative,
		"account_code":                l.AccountCode,
		"tax_group":                   l.TaxGroup,
		"slot":                        l.Slot,
		"exempt_flag":                 l.ExemptFlag,
		"pack_key":                    p.Key,
		"pack_version":                p.Key,
		"pack_status":                 p.Status,
		"currency":                    p.Currency,
		"trailing_employer_share_bps": l.TrailingEmployerShareBPS,
		"before_tax":                  l.BeforeTax,
		"mirror_employer":             l.MirrorEmployer,
		"condition":                   l.Condition,
	}
	return m
}

// InstallPack is the ONE generic installer. It tests every line first;
// if any line fails its tests, nothing is written. On success it stores the
// pack in the platform catalog, records the install for this company, and
// writes accounts, pay elements, statutory lines as approved dated rule
// versions, tax_year_start, supplemental, journal mapping, workflow and
// payslip template. Re-installing the same data is idempotent. Installing
// changed data adds a new rule version and never overwrites the old one.
func InstallPack(ctx context.Context, tx pgx.Tx, tenantID string, p PackJSON) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if err := p.Test(); err != nil {
		return err
	}
	catalog, err := ensureCatalogVersion(ctx, tx, p)
	if err != nil {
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
		params := l.ParamsJSON(p)
		params["pack_version_id"] = catalog.ID
		params["pack_version"] = fmt.Sprintf("%s@v%d", p.Key, catalog.Version)
		if err := installLine(ctx, tx, tenantID, p.Country, effFrom, source, l, params, tests, catalog.ID); err != nil {
			return err
		}
	}
	if p.TaxYearStartMD != nil {
		if err := installRuleFor(ctx, tx, tenantID, p.Country, effFrom, source, "tax_year_start", "payroll_calendar", "0",
			map[string]any{"start_month": p.TaxYearStartMD.StartMonth, "start_day": p.TaxYearStartMD.StartDay}, []map[string]any{}, catalog.ID); err != nil {
			return err
		}
	}
	if err := completeBatchRules(ctx, tx, tenantID, p.Country, effFrom, source, schemeOrDefault(p), p.SupplementalBPS, catalog.ID); err != nil {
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
	if err := installRuleFor(ctx, tx, tenantID, p.Country, effFrom, source, "payroll_journal_mapping", "payroll_journal", "0", journalParams, []map[string]any{}, catalog.ID); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, p.Country, effFrom, source, "accounting_journal_mapping", "accounting_journal", "0", acctMappingParams(), []map[string]any{}, catalog.ID); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, p.Country, effFrom, source, "overtime_multiplier", "overtime", "150",
		map[string]any{"multiplier_x100": 150}, []map[string]any{}, catalog.ID); err != nil {
		return err
	}
	if err := installRuleFor(ctx, tx, tenantID, p.Country, effFrom, source, "minimum_wage", "payroll_minimum_wage", "100",
		map[string]any{"cents_per_hour": 100, "mode": "warn"}, []map[string]any{}, catalog.ID); err != nil {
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
		insert into pack_installs (tenant_id, pack_version_id, installed_by)
		values ($1,$2,nullif($3,'')::uuid)
		on conflict (tenant_id, pack_version_id) do nothing`,
		tenantID, catalog.ID, httpx.UserID(ctx)); err != nil {
		return fmt.Errorf("pack install record: %w", err)
	}
	return audit.Write(ctx, tx, tenantID, "pack.install", "pack", p.Key, nil,
		map[string]any{"key": p.Key, "year": p.Year, "pack_version_id": catalog.ID, "version": catalog.Version})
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
func installLine(ctx context.Context, tx pgx.Tx, tenantID, country, effFrom, source string, l PackLine, params map[string]any, tests []map[string]any, packVersionID string) error {
	paramsJSON, _ := json.Marshal(params)
	testsJSON, _ := json.Marshal(tests)
	_, err := upsertCountryRuleVersion(ctx, tx, tenantID, country, effFrom, source, l.Code, moduleOf(l), l.Expression, paramsJSON, testsJSON, packVersionID)
	return err
}

// upsertCountryRuleVersion writes one country rule version. Re-installing the
// same expression/params/effective date reuses the version (idempotent). A
// changed rule adds the next version and closes the open previous version one
// day before the new effective date. Old versions are never overwritten, so a
// pay run can always be matched to the rule text that applied on its date.
func upsertCountryRuleVersion(ctx context.Context, tx pgx.Tx, tenantID, country, effFrom, source, code, module, expr string, paramsJSON, testsJSON []byte, packVersionID string) (string, error) {
	if effFrom == "" {
		effFrom = "2024-01-01"
	}
	var ruleID string
	err := tx.QueryRow(ctx, `
		select id from rules
		where coalesce(tenant_id::text,'')=coalesce($2::text,'') and code=$1 and scope='country'
		  and coalesce(country,'')=$3 and coalesce(region,'')=''`, code, tenantID, country).Scan(&ruleID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `
			insert into rules (code, scope, tenant_id, country, module, status)
			values ($1,'country',$2,$3,$4,'approved')
			returning id`, code, tenantID, country, module).Scan(&ruleID)
	}
	if err != nil {
		return "", fmt.Errorf("rule %s: %w", code, err)
	}
	if _, err := tx.Exec(ctx, `update rules set status='approved', module=$2 where id=$1`, ruleID, module); err != nil {
		return "", fmt.Errorf("rule %s: %w", code, err)
	}
	var versionID string
	err = tx.QueryRow(ctx, `
		select id::text from rule_versions
		where rule_id=$1 and expression=$2 and params=$3::jsonb and effective_from=$4::date
		order by version desc limit 1`, ruleID, expr, string(paramsJSON), effFrom).Scan(&versionID)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		var next int
		if err := tx.QueryRow(ctx, `select coalesce(max(version),0)+1 from rule_versions where rule_id=$1`, ruleID).Scan(&next); err != nil {
			return "", fmt.Errorf("rule version %s: %w", code, err)
		}
		if _, err := tx.Exec(ctx, `
			update rule_versions set effective_to = ($2::date - interval '1 day')::date
			where rule_id=$1 and effective_from <= $2::date
			  and (effective_to is null or effective_to >= $2::date)`, ruleID, effFrom); err != nil {
			return "", fmt.Errorf("rule close %s: %w", code, err)
		}
		err = tx.QueryRow(ctx, `
			insert into rule_versions
			  (tenant_id, rule_id, version, expression, params, test_cases, effective_from, source, pack_version_id)
			values ($1,$2,$3,$4,$5::jsonb,$6::jsonb,$7::date,$8,nullif($9,'')::uuid)
			returning id::text`, tenantID, ruleID, next, expr, string(paramsJSON), string(testsJSON), effFrom, source, packVersionID).Scan(&versionID)
		if err != nil {
			return "", fmt.Errorf("rule version %s: %w", code, err)
		}
	case err != nil:
		return "", fmt.Errorf("rule version %s: %w", code, err)
	case packVersionID != "":
		if _, err := tx.Exec(ctx, `update rule_versions set pack_version_id=coalesce(pack_version_id,$2::uuid) where id=$1`, versionID, packVersionID); err != nil {
			return "", fmt.Errorf("rule version %s: %w", code, err)
		}
	}
	if _, err := tx.Exec(ctx, `update rules set active_version_id=$2 where id=$1`, ruleID, versionID); err != nil {
		return "", fmt.Errorf("rule active %s: %w", code, err)
	}
	return versionID, nil
}

func moduleOf(l PackLine) string {
	if l.Module != "" {
		return l.Module
	}
	return "income_tax"
}

// LoadCatalogPack reads the latest version of a pack from the platform
// catalog. When requirePublished is true, only published/verified
// versions are returned. The returned pack is validated.
func LoadCatalogPack(ctx context.Context, tx pgx.Tx, key string, requirePublished bool) (PackJSON, PackVersionRef, error) {
	q := `
		select id::text, pack_key, version, status, checksum, data
		from pack_versions where pack_key=$1`
	if requirePublished {
		q += ` and status in ('published','verified')`
	}
	q += ` order by version desc limit 1`
	var ref PackVersionRef
	var data []byte
	err := tx.QueryRow(ctx, q, key).Scan(&ref.ID, &ref.Key, &ref.Version, &ref.Status, &ref.Checksum, &data)
	if err != nil {
		return PackJSON{}, PackVersionRef{}, fmt.Errorf("pack %s not found: %w", key, err)
	}
	var p PackJSON
	if err := json.Unmarshal(data, &p); err != nil {
		return PackJSON{}, PackVersionRef{}, fmt.Errorf("pack %s parse: %w", key, err)
	}
	if err := p.Validate(); err != nil {
		return PackJSON{}, PackVersionRef{}, err
	}
	return p, ref, nil
}

// ApproveCatalogVersion promotes a catalog version to published. Only a
// human may call this (the agent is blocked at the HTTP layer).
func ApproveCatalogVersion(ctx context.Context, tx pgx.Tx, key string, version int) error {
	tag, err := tx.Exec(ctx, `
		update pack_versions set status='published', published_at=coalesce(published_at, now())
		where pack_key=$1 and version=$2 and status in ('draft','verified')`, key, version)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return httpx.NotFound(fmt.Sprintf("pack version %s@v%d not found or not approvable", key, version))
	}
	return nil
}

// InstallCatalogPack installs the latest published version of a pack for
// a tenant, using the generic installer.
func InstallCatalogPack(ctx context.Context, tx pgx.Tx, tenantID, key string) error {
	p, _, err := LoadCatalogPack(ctx, tx, key, true)
	if err != nil {
		return err
	}
	return InstallPack(ctx, tx, tenantID, p)
}

// _ keeps money referenced for pack params in JSON currency conversion.
var _ = money.Cents(0)
