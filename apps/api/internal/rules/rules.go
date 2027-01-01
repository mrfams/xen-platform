package rules

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/db"
	"flow/api/internal/httpx"
	"flow/api/internal/refdata"
	"flow/api/internal/rulcalc"
)

// Service operates on the rules engine tables.
type Service struct{ Store *db.Store }

// RuleView is the API representation.
type RuleView struct {
	ID            string `json:"id"`
	Code          string `json:"code"`
	Scope         string `json:"scope"`
	Country       string `json:"country,omitempty"`
	Region        string `json:"region,omitempty"`
	Module        string `json:"module"`
	Status        string `json:"status"`
	Version       int    `json:"version,omitempty"`
	Expression    string `json:"expression,omitempty"`
	Params        any    `json:"params,omitempty"`
	TestCases     any    `json:"test_cases,omitempty"`
	EffectiveFrom string `json:"effective_from,omitempty"`
	Source        string `json:"source,omitempty"`
}

type CreateInput struct {
	Code          string          `json:"code"`
	Scope         string          `json:"scope"`
	Country       string          `json:"country"`
	Region        string          `json:"region"`
	DepartmentID  string          `json:"department_id"`
	CostCenterID  string          `json:"cost_center_id"`
	ProjectID     string          `json:"project_id"`
	LegalEntityID string          `json:"legal_entity_id"`
	PersonID      string          `json:"person_id"`
	WorkerType    string          `json:"worker_type"`
	Module        string          `json:"module"`
	Expression    string          `json:"expression"`
	Params        json.RawMessage `json:"params"`
	TestCases     json.RawMessage `json:"test_cases"`
	Source        string          `json:"source"`
}

// Create drafts a rule with version 1. Status starts as draft.
func (s *Service) Create(ctx context.Context, in CreateInput) (RuleView, error) {
	if in.Code == "" || in.Expression == "" {
		return RuleView{}, httpx.BadRequest("code and expression required")
	}
	if in.Scope == "" {
		in.Scope = "tenant"
	}
	if in.Module == "" {
		in.Module = "payroll"
	}
	if len(in.Params) == 0 {
		in.Params = json.RawMessage("{}")
	}
	if len(in.TestCases) == 0 {
		in.TestCases = json.RawMessage("[]")
	}
	var cerr error
	if in.Country, cerr = refdata.CheckCountry(in.Country, true); cerr != nil {
		return RuleView{}, httpx.BadRequest(cerr.Error())
	}
	tenantID := httpx.TenantID(ctx)
	userID := httpx.UserID(ctx)
	var out RuleView
	err := s.Store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		var ruleID string
		qerr := tx.QueryRow(ctx, `
			insert into rules (code, scope, tenant_id, country, region, module, status,
			                   department_id, cost_center_id, project_id, legal_entity_id, person_id, worker_type)
			values ($1,$2,$3,nullif($4,''),nullif($5,''),$6,'draft',
			        nullif($7,'')::uuid,nullif($8,'')::uuid,nullif($9,'')::uuid,nullif($10,'')::uuid,
			        nullif($11,'')::uuid,nullif($12,''))
			returning id`, in.Code, in.Scope, tenantID, in.Country, in.Region, in.Module,
			in.DepartmentID, in.CostCenterID, in.ProjectID, in.LegalEntityID, in.PersonID, in.WorkerType).Scan(&ruleID)
		if qerr != nil {
			return httpx.Conflict("rule code already exists for this scope")
		}
		var versionID string
		qerr = tx.QueryRow(ctx, `
			insert into rule_versions (tenant_id, rule_id, version, expression, params, test_cases, source)
			values ($1,$2,1,$3,$4,$5,$6) returning id`,
			tenantID, ruleID, in.Expression, in.Params, in.TestCases, in.Source).Scan(&versionID)
		if qerr != nil {
			return qerr
		}
		_, _ = tx.Exec(ctx, `update rules set active_version_id=$2 where id=$1`, ruleID, versionID)
		out = RuleView{ID: ruleID, Code: in.Code, Scope: in.Scope, Country: in.Country, Region: in.Region,
			Module: in.Module, Status: "draft", Version: 1, Expression: in.Expression,
			Params: in.Params, TestCases: in.TestCases, Source: in.Source}
		return audit.Write(ctx, tx, tenantID, "rule.create", "rule", ruleID, nil,
			map[string]any{"code": in.Code})
	})
	return out, err
}

// Test runs test cases against an expression without saving.
func (s *Service) Test(expr string, cases []rulcalc.TestCase) error {
	if expr == "" {
		return httpx.BadRequest("expression required")
	}
	if err := rulcalc.RunTests(expr, cases); err != nil {
		return httpx.Unprocessable(err.Error())
	}
	return nil
}

// Approve promotes a rule to approved after its tests pass.
func (s *Service) Approve(ctx context.Context, id string) error {
	if httpx.ActorType(ctx) == "agent" {
		return httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	tenantID := httpx.TenantID(ctx)
	userID := httpx.UserID(ctx)
	return s.Store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		var expr string
		var testsJSON []byte
		qerr := tx.QueryRow(ctx, `
			select rv.expression, rv.test_cases from rules r
			join rule_versions rv on rv.id = r.active_version_id
			where r.id=$1 and (r.tenant_id=$2 or r.tenant_id is null)`,
			id, tenantID).Scan(&expr, &testsJSON)
		if qerr != nil {
			return httpx.NotFound("rule not found")
		}
		var cases []rulcalc.TestCase
		_ = json.Unmarshal(testsJSON, &cases)
		if len(cases) > 0 {
			if err := rulcalc.RunTests(expr, cases); err != nil {
				return httpx.Unprocessable(fmt.Sprintf("rule tests fail: %v", err))
			}
		}
		_, err := tx.Exec(ctx, `update rules set status='approved' where id=$1`, id)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, tenantID, "rule.approve", "rule", id, nil, map[string]any{"ok": true})
	})
}

// Deactivate archives a rule: status becomes archived and the open
// version is closed with effective_to = yesterday. Archived rules are
// never deleted, so old payslips stay pinned. A person must do this;
// the agent cannot. Reactivation means creating a new rule (never
// reusing the archived version).
func (s *Service) Deactivate(ctx context.Context, id string) error {
	if httpx.ActorType(ctx) == "agent" {
		return httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it.")
	}
	tenantID := httpx.TenantID(ctx)
	userID := httpx.UserID(ctx)
	return s.Store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		var verID string
		var effTo *string
		qerr := tx.QueryRow(ctx, `
			select r.active_version_id::text, rv.effective_to::text
			from rules r left join rule_versions rv on rv.id = r.active_version_id
			where r.id=$1 and (r.tenant_id=$2 or r.tenant_id is null)`,
			id, tenantID).Scan(&verID, &effTo)
		if qerr != nil {
			return httpx.NotFound("rule not found")
		}
		if verID != "" && (effTo == nil || *effTo == "") {
			if _, err := tx.Exec(ctx, `
				update rule_versions set effective_to = (current_date - interval '1 day')::date
				where id=$1::uuid`, verID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `update rules set status='archived' where id=$1`, id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tenantID, "rule.deactivate", "rule", id, nil, map[string]any{"ok": true})
	})
}

// List returns tenant rules plus global pack rules.
func (s *Service) List(ctx context.Context) ([]RuleView, error) {
	tenantID := httpx.TenantID(ctx)
	userID := httpx.UserID(ctx)
	var out []RuleView
	err := s.Store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select r.id, r.code, r.scope, coalesce(r.country,''), coalesce(r.region,''), r.module, r.status,
			       coalesce(rv.version,0), coalesce(rv.expression,''), rv.params, rv.test_cases,
			       coalesce(rv.effective_from::text,''), coalesce(rv.source,'')
			from rules r left join rule_versions rv on rv.id = r.active_version_id
			where r.tenant_id=$1 or r.tenant_id is null
			order by r.module, r.code`, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v RuleView
			var params, tests []byte
			if err := rows.Scan(&v.ID, &v.Code, &v.Scope, &v.Country, &v.Region, &v.Module, &v.Status,
				&v.Version, &v.Expression, &params, &tests, &v.EffectiveFrom, &v.Source); err != nil {
				return err
			}
			v.Params = json.RawMessage(params)
			v.TestCases = json.RawMessage(tests)
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// ActiveExpression returns the approved expression for a code, preferring tenant.
// It is the country-blind legacy lookup; payroll uses ActiveExpressionFor
// with the tenant country so same-code rules for other countries never
// cross-apply inside one company group.
func (s *Service) ActiveExpression(ctx context.Context, tx pgx.Tx, code string) (string, json.RawMessage, string, error) {
	return s.ActiveExpressionFor(ctx, tx, code, "")
}

// ActiveExpressionFor returns the approved expression for a code scoped to
// a country. When country is non-empty, rules tagged for a different
// country are excluded and order is: tenant+country, tenant (no country),
// global+country, global (no country). When country is empty it behaves
// exactly like the legacy lookup (tenant first, any country tag).
func (s *Service) ActiveExpressionFor(ctx context.Context, tx pgx.Tx, code, country string) (string, json.RawMessage, string, error) {
	return s.ActiveExpressionOn(ctx, tx, code, country, "")
}

// ActiveExpressionOn returns the approved version of a rule that applies on
// date (YYYY-MM-DD). An empty date means the current active version. The
// lookup excludes versions that start after the date or expired before it, so
// a pay run for an older period uses the rule text that applied then.
// Scope carries the optional dimensions for rule lookup. Empty values mean
// "applies to all". Specificity is scored by how many dimensions are set.
type Scope struct {
	DepartmentID  string
	CostCenterID  string
	ProjectID     string
	LegalEntityID string
	PersonID      string
	WorkerType    string
}

// ActiveExpressionOn keeps its signature and delegates to the scoped lookup
// with an empty scope (legacy behaviour).
func (s *Service) ActiveExpressionOn(ctx context.Context, tx pgx.Tx, code, country, on string) (string, json.RawMessage, string, error) {
	return s.ActiveExpressionScoped(ctx, tx, code, country, on, Scope{})
}

// ActiveExpressionScoped resolves the best approved rule for a code, honoring
// the full scope chain: person > worker type > department > cost center >
// project > legal entity > company (tenant) > country > region > global.
// A rule applies when every dimension it sets matches the request (or is
// empty, meaning "all"). Among matching rules, the most specific wins.
func (s *Service) ActiveExpressionScoped(ctx context.Context, tx pgx.Tx, code, country, on string, sc Scope) (string, json.RawMessage, string, error) {
	if on == "" {
		return s.activeExpressionCurrentScoped(ctx, tx, code, country, sc)
	}
	tenantID := httpx.TenantID(ctx)
	rows, err := tx.Query(ctx, `
		select rv.id::text, rv.expression, rv.params, rv.effective_from, rv.version, rv.created_at,
		       r.tenant_id is null as is_global, r.country, r.region,
		       r.department_id::text, r.cost_center_id::text, r.project_id::text,
		       r.legal_entity_id::text, r.person_id::text, r.worker_type
		from rules r
		join rule_versions rv on rv.rule_id = r.id
		where r.code=$1 and r.status='approved'
		  and (r.tenant_id=$2 or r.tenant_id is null)
		  and (r.country is null or r.country='' or r.country=$3)
		  and (rv.effective_from is null or rv.effective_from <= $4::date)
		  and (rv.effective_to is null or rv.effective_to >= $4::date)`,
		code, tenantID, country, on)
	if err != nil {
		return "", nil, "", err
	}
	defer rows.Close()
	type cand struct {
		verID, expr                    string
		params                         []byte
		effFrom                        *string
		version                        int
		createdAt                      string
		isGlobal                       bool
		country                        string
		region                         string
		dept, cc, proj, le, person, wt string
		score                          int
	}
	var cands []cand
	for rows.Next() {
		var c cand
		var effFrom *string
		var ruleCountry, region, dept, cc, proj, le, person, wt *string
		if err := rows.Scan(&c.verID, &c.expr, &c.params, &effFrom, &c.version, &c.createdAt,
			&c.isGlobal, &ruleCountry, &region, &dept, &cc, &proj, &le, &person, &wt); err != nil {
			return "", nil, "", err
		}
		c.effFrom = effFrom
		if ruleCountry != nil {
			c.country = *ruleCountry
		}
		if region != nil {
			c.region = *region
		}
		if dept != nil {
			c.dept = *dept
		}
		if cc != nil {
			c.cc = *cc
		}
		if proj != nil {
			c.proj = *proj
		}
		if le != nil {
			c.le = *le
		}
		if person != nil {
			c.person = *person
		}
		if wt != nil {
			c.wt = *wt
		}
		// applicability: every set dimension must match
		if c.dept != "" && c.dept != sc.DepartmentID {
			continue
		}
		if c.cc != "" && c.cc != sc.CostCenterID {
			continue
		}
		if c.proj != "" && c.proj != sc.ProjectID {
			continue
		}
		if c.le != "" && c.le != sc.LegalEntityID {
			continue
		}
		if c.person != "" && c.person != sc.PersonID {
			continue
		}
		if c.wt != "" && c.wt != sc.WorkerType {
			continue
		}
		if c.country != "" && country != "" && c.country != country {
			continue
		}
		// score specificity
		score := 0
		if c.person != "" {
			score += 100
		}
		if c.wt != "" {
			score += 50
		}
		if c.dept != "" {
			score += 40
		}
		if c.cc != "" {
			score += 30
		}
		if c.proj != "" {
			score += 25
		}
		if c.le != "" {
			score += 20
		}
		if !c.isGlobal {
			score += 10
		}
		if c.country != "" {
			score += 5
		}
		c.score = score
		cands = append(cands, c)
	}
	if err := rows.Err(); err != nil {
		return "", nil, "", err
	}
	if len(cands) == 0 {
		return "", nil, "", fmt.Errorf("rule %s not found", code)
	}
	// pick best: score desc, then effective_from desc, version desc, created_at desc
	best := cands[0]
	for _, c := range cands[1:] {
		if c.score > best.score {
			best = c
			continue
		}
		if c.score < best.score {
			continue
		}
		// tie-break effective_from
		efC, efB := "", ""
		if c.effFrom != nil {
			efC = *c.effFrom
		}
		if best.effFrom != nil {
			efB = *best.effFrom
		}
		if efC > efB {
			best = c
			continue
		}
		if efC < efB {
			continue
		}
		if c.version > best.version {
			best = c
			continue
		}
		if c.version < best.version {
			continue
		}
		if c.createdAt > best.createdAt {
			best = c
		}
	}
	return best.expr, best.params, best.verID, nil
}

// activeExpressionCurrentScoped is the active_version_id based lookup with scope.
func (s *Service) activeExpressionCurrentScoped(ctx context.Context, tx pgx.Tx, code, country string, sc Scope) (string, json.RawMessage, string, error) {
	tenantID := httpx.TenantID(ctx)
	rows, err := tx.Query(ctx, `
		select rv.id::text, rv.expression, rv.params,
		       r.tenant_id is null as is_global, r.country,
		       r.department_id::text, r.cost_center_id::text, r.project_id::text,
		       r.legal_entity_id::text, r.person_id::text, r.worker_type
		from rules r
		left join rule_versions rv on rv.id = r.active_version_id
		where r.code=$1 and r.status='approved'
		  and (r.tenant_id=$2 or r.tenant_id is null)
		  and (r.country is null or r.country='' or r.country=$3)`, code, tenantID, country)
	if err != nil {
		return "", nil, "", err
	}
	defer rows.Close()
	type cand struct {
		verID, expr                    string
		params                         []byte
		isGlobal                       bool
		country                        string
		dept, cc, proj, le, person, wt string
		score                          int
	}
	var cands []cand
	for rows.Next() {
		var c cand
		var verID, expr *string
		var params []byte
		var isGlobal bool
		var ruleCountry, dept, cc, proj, le, person, wt *string
		if err := rows.Scan(&verID, &expr, &params, &isGlobal, &ruleCountry,
			&dept, &cc, &proj, &le, &person, &wt); err != nil {
			return "", nil, "", err
		}
		if verID != nil {
			c.verID = *verID
		}
		if expr != nil {
			c.expr = *expr
		}
		c.params = params
		c.isGlobal = isGlobal
		if ruleCountry != nil {
			c.country = *ruleCountry
		}
		if dept != nil {
			c.dept = *dept
		}
		if cc != nil {
			c.cc = *cc
		}
		if proj != nil {
			c.proj = *proj
		}
		if le != nil {
			c.le = *le
		}
		if person != nil {
			c.person = *person
		}
		if wt != nil {
			c.wt = *wt
		}
		if c.dept != "" && c.dept != sc.DepartmentID {
			continue
		}
		if c.cc != "" && c.cc != sc.CostCenterID {
			continue
		}
		if c.proj != "" && c.proj != sc.ProjectID {
			continue
		}
		if c.le != "" && c.le != sc.LegalEntityID {
			continue
		}
		if c.person != "" && c.person != sc.PersonID {
			continue
		}
		if c.wt != "" && c.wt != sc.WorkerType {
			continue
		}
		score := 0
		if c.person != "" {
			score += 100
		}
		if c.wt != "" {
			score += 50
		}
		if c.dept != "" {
			score += 40
		}
		if c.cc != "" {
			score += 30
		}
		if c.proj != "" {
			score += 25
		}
		if c.le != "" {
			score += 20
		}
		if !c.isGlobal {
			score += 10
		}
		if c.country != "" {
			score += 5
		}
		c.score = score
		cands = append(cands, c)
	}
	if err := rows.Err(); err != nil {
		return "", nil, "", err
	}
	if len(cands) == 0 {
		return "", nil, "", fmt.Errorf("rule %s not found", code)
	}
	best := cands[0]
	for _, c := range cands[1:] {
		if c.score > best.score {
			best = c
		}
	}
	return best.expr, best.params, best.verID, nil
}

// activeExpressionCurrent keeps the legacy lookup by active_version_id for
// callers that do not have a period date (current settings, exports).
func (s *Service) activeExpressionCurrent(ctx context.Context, tx pgx.Tx, code, country string) (string, json.RawMessage, string, error) {
	tenantID := httpx.TenantID(ctx)
	var expr string
	var params []byte
	var verID string
	if country == "" {
		row := tx.QueryRow(ctx, `
			select rv.id, rv.expression, rv.params from rules r
			join rule_versions rv on rv.id = r.active_version_id
			where r.code=$1 and r.status='approved' and (r.tenant_id=$2 or r.tenant_id is null)
			order by (r.tenant_id is null) asc, rv.version desc, rv.created_at desc limit 1`, code, tenantID)
		if err := row.Scan(&verID, &expr, &params); err != nil {
			return "", nil, "", fmt.Errorf("rule %s not found", code)
		}
		return expr, params, verID, nil
	}
	row := tx.QueryRow(ctx, `
		select rv.id, rv.expression, rv.params from rules r
		join rule_versions rv on rv.id = r.active_version_id
		where r.code=$1 and r.status='approved' and (r.tenant_id=$2 or r.tenant_id is null)
		  and (r.country is null or r.country='' or r.country=$3)
		order by case
		  when r.tenant_id=$2 and r.country=$3 then 0
		  when r.tenant_id=$2 then 1
		  when r.country=$3 then 2
		  else 3 end asc, rv.version desc, rv.created_at desc limit 1`, code, tenantID, country)
	if err := row.Scan(&verID, &expr, &params); err != nil {
		return "", nil, "", fmt.Errorf("rule %s not found", code)
	}
	return expr, params, verID, nil
}
