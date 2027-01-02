package hr

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
	"xeem/api/internal/refdata"
)

// Phase 6: policy versions, HR reports, proactive monitors, agent
// HR actions and country rule packs.
//
// Rules kept here:
//   - A policy version is a draft until a person publishes it. The
//     agent never publishes, never signs a country rule, never
//     approves a custom record and never changes an employment.
//   - A country rule needs a source and a signature before it can be
//     published. Parameters are tenant data; nothing is invented.
//   - Reports respect the caller's rights: manager+ for workforce
//     reports, and never HR case data.
//   - Monitors write ops_alerts rows, deduped by kind and reference
//     for one day, the same rule the accounting monitor uses.
//
// Agent actions (used by the agent catalog, which generates from the
// routes): AgentContractsExpiring, AgentHeadcount, AgentPipeline,
// AgentPoliciesDue. They are read-only and inherit the user's rights.

// ---------- policies ----------

type PolicyVersionInput struct {
	Title         string          `json:"title"`
	Body          string          `json:"body"`
	EffectiveFrom string          `json:"effective_from"`
	ReviewOn      string          `json:"review_on"`
	Scope         json.RawMessage `json:"scope"`
}

var scopeKeys = map[string]bool{
	"country": true, "classification_code": true,
	"worker_type": true, "location": true, "department_id": true,
}

func parseScope(raw json.RawMessage) (map[string]string, error) {
	out := map[string]string{}
	if len(raw) == 0 || string(raw) == "null" {
		return out, nil
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, httpx.BadRequest("scope must be a JSON object")
	}
	for k, v := range m {
		if !scopeKeys[k] {
			return nil, httpx.BadRequest("scope key not allowed: " + k)
		}
		s, ok := v.(string)
		if !ok {
			return nil, httpx.BadRequest("scope values must be text: " + k)
		}
		out[k] = s
	}
	return out, nil
}

// CreatePolicyVersion makes the next draft version of a policy.
func (s *Service) CreatePolicyVersion(ctx context.Context, policyID string, in PolicyVersionInput) (string, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return "", err
	}
	if err := noAgent(ctx); err != nil {
		return "", err
	}
	if policyID == "" || strings.TrimSpace(in.Title) == "" {
		return "", httpx.BadRequest("policy_id and title required")
	}
	if !validDate(in.EffectiveFrom) || !validDate(in.ReviewOn) {
		return "", httpx.BadRequest("effective_from and review_on must be YYYY-MM-DD")
	}
	scope, err := parseScope(in.Scope)
	if err != nil {
		return "", err
	}
	scopeJSON, _ := json.Marshal(scope)
	var id string
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `insert into hr_policy_versions
			(tenant_id, policy_id, version, title, body, effective_from, review_on, scope, created_by)
			select $1,$2, coalesce(max(version),0)+1, $3,$4,nullif($5,'')::date,nullif($6,'')::date,$7::jsonb,nullif($8,'')::uuid
			from hr_policy_versions where tenant_id=$1 and policy_id=$2
			returning id::text`,
			httpx.TenantID(ctx), policyID, in.Title, in.Body, in.EffectiveFrom, in.ReviewOn, string(scopeJSON), httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			// Policy row missing (FK), or duplicate version race.
			var one int
			_ = tx.QueryRow(ctx, `select count(*) from hr_policies where tenant_id=$1 and id=$2`,
				httpx.TenantID(ctx), policyID).Scan(&one)
			if one == 0 {
				return httpx.NotFound("policy not found")
			}
			return httpx.Conflict("could not create the version, try again")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "policy.version.create", "hr_policy", policyID, nil,
			map[string]any{"title": in.Title})
	})
	return id, err
}

// PublishPolicyVersion publishes a draft version. The published
// version supersedes the previous one. Acknowledgement rows are
// pre-filled for everyone in scope who is still with the company.
func (s *Service) PublishPolicyVersion(ctx context.Context, versionID string) error {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	if err := noAgent(ctx); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var policyID, status, eff string
		var scopeRaw []byte
		qerr := tx.QueryRow(ctx, `select policy_id::text, status, coalesce(effective_from::text,''), scope
			from hr_policy_versions where tenant_id=$1 and id=$2 for update`,
			httpx.TenantID(ctx), versionID).Scan(&policyID, &status, &eff, &scopeRaw)
		if qerr != nil {
			return httpx.NotFound("policy version not found")
		}
		if status != "draft" {
			return httpx.Conflict("only a draft version can be published")
		}
		if eff == "" {
			return httpx.BadRequest("effective_from is required before publish")
		}
		scope, _ := parseScope(scopeRaw)
		// Supersede the previous published version.
		if _, err := tx.Exec(ctx, `update hr_policy_versions set status='superseded', effective_to=nullif($3,'')::date
			where tenant_id=$1 and policy_id=$2 and status='published' and effective_to is null`,
			httpx.TenantID(ctx), policyID, eff); err != nil {
			return err
		}
		uid := httpx.UserID(ctx)
		if _, err := tx.Exec(ctx, `update hr_policy_versions
			set status='published', published_by=nullif($3,'')::uuid, published_at=now()
			where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), versionID, uid); err != nil {
			return err
		}
		// Pre-fill acknowledgements for employees in scope.
		where, sargs := scopeWhere(scope, "$4")
		args := append([]any{httpx.TenantID(ctx), policyID, versionID}, sargs...)
		if _, err := tx.Exec(ctx, `
			insert into hr_policy_acknowledgements (tenant_id, policy_id, employee_id, version_id)
			select $1, $2::uuid, e.id, $3::uuid
			from employees e
			left join employments m on m.tenant_id=e.tenant_id and m.employee_id=e.id and m.status='active'
			left join legal_entities le on le.id=m.legal_entity_id
			where e.tenant_id=$1 and e.status not in ('terminated','exited')`+where+`
			on conflict (tenant_id, policy_id, employee_id) do update
			  set version_id=excluded.version_id, acknowledged_at=null`,
			args...); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "policy.version.publish", "hr_policy", policyID, nil,
			map[string]any{"version_id": versionID})
	})
}

// scopeWhere builds the scope filter for an employee row (alias e,
// primary employment alias m, legal entity alias le). Placeholders
// start at nextArg. Empty scope means everyone.
func scopeWhere(scope map[string]string, nextArg string) (string, []any) {
	conds := []string{"true"}
	args := []any{}
	start := 4
	var n int
	if _, err := fmt.Sscanf(nextArg, "$%d", &n); err == nil && n > 0 {
		start = n
	}
	add := func(expr string, val string) {
		conds = append(conds, fmt.Sprintf(expr, start))
		args = append(args, val)
		start++
	}
	if v := scope["country"]; v != "" {
		add("coalesce(le.country,'') = upper($%d)", v)
	}
	if v := scope["classification_code"]; v != "" {
		add("coalesce(m.classification_code,'') = $%d", v)
	}
	if v := scope["worker_type"]; v != "" {
		add("coalesce(m.worker_type,'') = $%d", v)
	}
	if v := scope["location"]; v != "" {
		add("coalesce(m.location,'') = $%d", v)
	}
	if v := scope["department_id"]; v != "" {
		add("coalesce(m.department_id::text,'') = $%d", v)
	}
	return " and (" + strings.Join(conds, " and ") + ")", args
}

// ListPolicyVersions lists versions of one policy, newest first.
func (s *Service) ListPolicyVersions(ctx context.Context, policyID string) ([]map[string]any, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return nil, err
	}
	return s.rows(ctx, `
		select v.id::text, v.policy_id::text, v.version, v.title, v.body, v.status,
		       coalesce(v.effective_from::text,'') as effective_from,
		       coalesce(v.effective_to::text,'') as effective_to,
		       coalesce(v.review_on::text,'') as review_on, v.scope,
		       coalesce(v.published_at::text,'') as published_at,
		       (select count(*) from hr_policy_acknowledgements a
		         where a.tenant_id=v.tenant_id and a.version_id=v.id) as expected,
		       (select count(*) from hr_policy_acknowledgements a
		         where a.tenant_id=v.tenant_id and a.version_id=v.id and a.acknowledged_at is not null) as acknowledged
		from hr_policy_versions v
		where v.tenant_id=$1 and ($2='' or v.policy_id=$2::uuid)
		order by v.created_at desc limit 500`, httpx.TenantID(ctx), policyID)
}

// ApplicablePolicy returns the published version that applies to one
// employee now. The agent uses this to answer with the right text.
func (s *Service) ApplicablePolicy(ctx context.Context, policyID, employeeID string) (map[string]any, error) {
	if err := httpx.RequireRole(ctx, "viewer"); err != nil {
		return nil, err
	}
	var out map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		// Employee scope facts.
		var country, cls, wt, loc, dept string
		qerr := tx.QueryRow(ctx, `
			select coalesce(le.country,''), coalesce(m.classification_code,''),
			       coalesce(m.worker_type,''), coalesce(m.location,''),
			       coalesce(m.department_id::text,'')
			from employees e
			left join employments m on m.tenant_id=e.tenant_id and m.employee_id=e.id and m.status='active'
			left join legal_entities le on le.id=m.legal_entity_id
			where e.tenant_id=$1 and e.id=$2`, httpx.TenantID(ctx), employeeID).
			Scan(&country, &cls, &wt, &loc, &dept)
		if qerr != nil {
			return httpx.NotFound("employee not found")
		}
		rows, err := tx.Query(ctx, `
			select v.id::text, v.version, v.title, v.body, v.scope,
			       coalesce(v.effective_from::text,'') as effective_from,
			       coalesce(v.review_on::text,'') as review_on
			from hr_policy_versions v
			where v.tenant_id=$1 and v.policy_id=$2 and v.status='published'
			  and v.effective_from <= current_date
			  and (v.effective_to is null or v.effective_to > current_date)
			order by v.version desc`, httpx.TenantID(ctx), policyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, title, body, eff, rev string
			var ver int
			var scopeRaw []byte
			if err := rows.Scan(&id, &ver, &title, &body, &scopeRaw, &eff, &rev); err != nil {
				return err
			}
			scope, _ := parseScope(scopeRaw)
			if !scopeMatches(scope, country, cls, wt, loc, dept) {
				continue
			}
			rows.Close()
			out = map[string]any{
				"version_id": id, "version": ver, "title": title, "body": body,
				"effective_from": eff, "review_on": rev, "scope": scope,
			}
			return nil
		}
		if err := rows.Err(); err != nil {
			return err
		}
		return httpx.NotFound("no published version applies to this employee")
	})
	return out, err
}

func scopeMatches(scope map[string]string, country, cls, wt, loc, dept string) bool {
	if v := scope["country"]; v != "" && !strings.EqualFold(v, country) {
		return false
	}
	if v := scope["classification_code"]; v != "" && v != cls {
		return false
	}
	if v := scope["worker_type"]; v != "" && v != wt {
		return false
	}
	if v := scope["location"]; v != "" && v != loc {
		return false
	}
	if v := scope["department_id"]; v != "" && v != dept {
		return false
	}
	return true
}

// AcknowledgePolicyVersion records acknowledgement of one version by
// the linked employee.
func (s *Service) AcknowledgePolicyVersion(ctx context.Context, versionID string) error {
	if err := noAgent(ctx); err != nil {
		return err
	}
	mine, err := s.MyEmployeeID(ctx)
	if err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var policyID string
		qerr := tx.QueryRow(ctx, `select policy_id::text from hr_policy_versions
			where tenant_id=$1 and id::text=$2 and status='published'`,
			httpx.TenantID(ctx), versionID).Scan(&policyID)
		if qerr != nil {
			return httpx.NotFound("published policy version not found")
		}
		if _, err := tx.Exec(ctx, `
			insert into hr_policy_acknowledgements (tenant_id, policy_id, employee_id, version_id, acknowledged_at)
			values ($1,$2,$3,$4,now())
			on conflict (tenant_id, policy_id, employee_id) do update
			  set version_id=excluded.version_id, acknowledged_at=excluded.acknowledged_at`,
			httpx.TenantID(ctx), policyID, mine, versionID); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "policy.version.acknowledge", "hr_policy", policyID, nil,
			map[string]any{"version_id": versionID, "employee_id": mine})
	})
}

// AgentPoliciesDue lists published versions whose review date is due
// or within 30 days. Used by the agent and the reports screen.
func (s *Service) AgentPoliciesDue(ctx context.Context) ([]map[string]any, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return nil, err
	}
	return s.rows(ctx, `
		select v.id::text, v.policy_id::text, p.title as policy_title, v.version, v.title,
		       coalesce(v.review_on::text,'') as review_on,
		       (v.review_on - current_date) as days_until_review
		from hr_policy_versions v join hr_policies p on p.id=v.policy_id and p.tenant_id=v.tenant_id
		where v.tenant_id=$1 and v.status='published' and v.review_on is not null
		  and v.review_on <= current_date + interval '30 days'
		order by v.review_on limit 200`, httpx.TenantID(ctx))
}

// ---------- country rules ----------

type CountryRuleInput struct {
	CountryCode   string          `json:"country_code"`
	Jurisdiction  string          `json:"jurisdiction"`
	Topic         string          `json:"topic"`
	Title         string          `json:"title"`
	Summary       string          `json:"summary"`
	Parameters    json.RawMessage `json:"parameters"`
	EffectiveFrom string          `json:"effective_from"`
	ReviewOn      string          `json:"review_on"`
	Source        string          `json:"source"`
}

var countryTopics = map[string]bool{
	"minimum_wage": true, "working_hours": true, "overtime": true,
	"leave": true, "notice": true, "probation": true,
	"termination": true, "social_security": true, "tax": true,
	"pension": true, "other": true,
}

func validParams(raw json.RawMessage) (map[string]any, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return map[string]any{}, nil
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, httpx.BadRequest("parameters must be a JSON object")
	}
	return m, nil
}

// CreateCountryRule stores a draft rule. A draft never applies.
func (s *Service) CreateCountryRule(ctx context.Context, in CountryRuleInput) (string, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return "", err
	}
	if err := noAgent(ctx); err != nil {
		return "", err
	}
	countryCode, cerr := refdata.CheckCountry(in.CountryCode, false)
	if cerr != nil {
		return "", httpx.BadRequest(cerr.Error())
	}
	in.CountryCode = countryCode
	if strings.TrimSpace(in.Topic) == "" || strings.TrimSpace(in.Title) == "" {
		return "", httpx.BadRequest("country_code, topic and title required")
	}
	if !countryTopics[in.Topic] {
		return "", httpx.BadRequest("topic must be one of the known topics")
	}
	if !validDate(in.EffectiveFrom) || !validDate(in.ReviewOn) {
		return "", httpx.BadRequest("effective_from and review_on must be YYYY-MM-DD")
	}
	params, err := validParams(in.Parameters)
	if err != nil {
		return "", err
	}
	paramsJSON, _ := json.Marshal(params)
	jurisdiction := in.Jurisdiction
	if jurisdiction == "" {
		jurisdiction = "national"
	}
	var id string
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `insert into hr_country_rules
			(tenant_id, country_code, jurisdiction, topic, title, summary, parameters,
			 effective_from, review_on, source, created_by)
			values ($1,upper($2),$3,$4,$5,$6,$7::jsonb,nullif($8,'')::date,nullif($9,'')::date,$10,nullif($11,'')::uuid)
			returning id::text`,
			httpx.TenantID(ctx), in.CountryCode, jurisdiction, in.Topic, in.Title,
			in.Summary, string(paramsJSON), in.EffectiveFrom, in.ReviewOn, in.Source,
			httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "country_rule.create", "hr_country_rule", id, nil,
			map[string]any{"country": strings.ToUpper(in.CountryCode), "topic": in.Topic, "draft": true})
	})
	return id, err
}

// SignCountryRule signs a draft. The signer must be a person; the
// signature is the record that the rule was checked.
func (s *Service) SignCountryRule(ctx context.Context, ruleID string) error {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	if err := noAgent(ctx); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var status, source string
		qerr := tx.QueryRow(ctx, `select status, source from hr_country_rules
			where tenant_id=$1 and id=$2 for update`, httpx.TenantID(ctx), ruleID).Scan(&status, &source)
		if qerr != nil {
			return httpx.NotFound("country rule not found")
		}
		if status != "draft" {
			return httpx.Conflict("only a draft rule can be signed")
		}
		if strings.TrimSpace(source) == "" {
			return httpx.BadRequest("a source is required before signing")
		}
		uid := httpx.UserID(ctx)
		if _, err := tx.Exec(ctx, `update hr_country_rules set signed_by=nullif($3,'')::uuid, signed_at=now()
			where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), ruleID, uid); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "country_rule.sign", "hr_country_rule", ruleID, nil, nil)
	})
}

// PublishCountryRule publishes a signed rule with a source and an
// effective date. The previous published rule on the same topic is
// superseded from the new effective date.
func (s *Service) PublishCountryRule(ctx context.Context, ruleID string) error {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	if err := noAgent(ctx); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var status, source, eff, country, topic string
		var signed bool
		qerr := tx.QueryRow(ctx, `select status, source, coalesce(effective_from::text,''), country_code, topic,
			signed_by is not null from hr_country_rules where tenant_id=$1 and id=$2 for update`,
			httpx.TenantID(ctx), ruleID).Scan(&status, &source, &eff, &country, &topic, &signed)
		if qerr != nil {
			return httpx.NotFound("country rule not found")
		}
		if status != "draft" {
			return httpx.Conflict("only a draft rule can be published")
		}
		if strings.TrimSpace(source) == "" {
			return httpx.BadRequest("a source is required before publish")
		}
		if !signed {
			return httpx.BadRequest("a person must sign the rule before publish")
		}
		if eff == "" {
			return httpx.BadRequest("effective_from is required before publish")
		}
		// Supersede the rule that was live just before this one starts.
		if _, err := tx.Exec(ctx, `update hr_country_rules set status='superseded', effective_to=$4::date
			where tenant_id=$1 and country_code=$2 and topic=$3 and status='published'
			  and effective_to is null and effective_from < $4::date`,
			httpx.TenantID(ctx), country, topic, eff); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update hr_country_rules set status='published'
			where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), ruleID); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "country_rule.publish", "hr_country_rule", ruleID, nil,
			map[string]any{"country": country, "topic": topic})
	})
}

// ListCountryRules lists rules, optionally one country and topic.
func (s *Service) ListCountryRules(ctx context.Context, country, topic string) ([]map[string]any, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return nil, err
	}
	return s.rows(ctx, `
		select r.id::text, r.country_code, r.jurisdiction, r.topic, r.title, r.summary,
		       r.parameters, r.status, coalesce(r.effective_from::text,'') as effective_from,
		       coalesce(r.effective_to::text,'') as effective_to,
		       coalesce(r.review_on::text,'') as review_on, r.source,
		       r.signed_by is not null as signed, coalesce(r.signed_at::text,'') as signed_at
		from hr_country_rules r
		where r.tenant_id=$1 and ($2='' or r.country_code=upper($2)) and ($3='' or r.topic=$3)
		order by r.country_code, r.topic, r.effective_from desc nulls last limit 500`,
		httpx.TenantID(ctx), country, topic)
}

// ApplicableCountryRule returns the published, in-date rule for a
// country and topic. Draft rules never apply.
func (s *Service) ApplicableCountryRule(ctx context.Context, country, topic string) (map[string]any, error) {
	if err := httpx.RequireRole(ctx, "viewer"); err != nil {
		return nil, err
	}
	if len(country) != 2 || topic == "" {
		return nil, httpx.BadRequest("country_code and topic required")
	}
	var out map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var id, title, summary, eff, rev, source string
		var params []byte
		qerr := tx.QueryRow(ctx, `
			select id::text, title, summary, parameters, coalesce(effective_from::text,''),
			       coalesce(review_on::text,''), source
			from hr_country_rules
			where tenant_id=$1 and country_code=upper($2) and topic=$3 and status='published'
			  and effective_from <= current_date
			  and (effective_to is null or effective_to > current_date)
			order by effective_from desc limit 1`, httpx.TenantID(ctx), country, topic).
			Scan(&id, &title, &summary, &params, &eff, &rev, &source)
		if qerr != nil {
			return httpx.NotFound("no published rule for this country and topic")
		}
		var pm map[string]any
		_ = json.Unmarshal(params, &pm)
		out = map[string]any{
			"id": id, "country_code": strings.ToUpper(country), "topic": topic,
			"title": title, "summary": summary, "parameters": pm,
			"effective_from": eff, "review_on": rev, "source": source,
		}
		return nil
	})
	return out, err
}

// ---------- custom record types and records ----------

type CustomTypeInput struct {
	Code          string          `json:"code"`
	Name          string          `json:"name"`
	Fields        json.RawMessage `json:"fields"`
	ApprovalChain json.RawMessage `json:"approval_chain"`
}

var roleRanks = map[string]int{"viewer": 1, "member": 2, "manager": 3, "admin": 4, "owner": 5}

func parseFields(raw json.RawMessage) ([]map[string]any, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return []map[string]any{}, nil
	}
	var arr []map[string]any
	if err := json.Unmarshal(raw, &arr); err != nil {
		return nil, httpx.BadRequest("fields must be a JSON array")
	}
	seen := map[string]bool{}
	for _, f := range arr {
		key, _ := f["key"].(string)
		if strings.TrimSpace(key) == "" {
			return nil, httpx.BadRequest("each field needs a key")
		}
		if seen[key] {
			return nil, httpx.BadRequest("duplicate field key: " + key)
		}
		seen[key] = true
	}
	return arr, nil
}

func parseChain(raw json.RawMessage) ([]string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return []string{}, nil
	}
	var arr []string
	if err := json.Unmarshal(raw, &arr); err != nil {
		return nil, httpx.BadRequest("approval_chain must be an array of role names")
	}
	for _, r := range arr {
		if roleRanks[r] == 0 {
			return nil, httpx.BadRequest("approval_chain role not known: " + r)
		}
	}
	return arr, nil
}

// CreateCustomType defines a custom record type. Admin role, person
// only. The type is data; the guard rules live in this service.
func (s *Service) CreateCustomType(ctx context.Context, in CustomTypeInput) (string, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return "", err
	}
	if err := noAgent(ctx); err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Code) == "" || strings.TrimSpace(in.Name) == "" {
		return "", httpx.BadRequest("code and name required")
	}
	fields, err := parseFields(in.Fields)
	if err != nil {
		return "", err
	}
	chain, err := parseChain(in.ApprovalChain)
	if err != nil {
		return "", err
	}
	fieldsJSON, _ := json.Marshal(fields)
	chainJSON, _ := json.Marshal(chain)
	var id string
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `insert into hr_custom_record_types
			(tenant_id, code, name, fields, approval_chain, created_by)
			values ($1,$2,$3,$4::jsonb,$5::jsonb,nullif($6,'')::uuid) returning id::text`,
			httpx.TenantID(ctx), in.Code, in.Name, string(fieldsJSON), string(chainJSON),
			httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return httpx.Conflict("a record type with this code already exists")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "custom_type.create", "hr_custom_record_type", id, nil,
			map[string]any{"code": in.Code})
	})
	return id, err
}

func (s *Service) ListCustomTypes(ctx context.Context) ([]map[string]any, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return nil, err
	}
	return s.rows(ctx, `
		select id::text, code, name, fields, approval_chain, active, created_at::text
		from hr_custom_record_types where tenant_id=$1 order by code`, httpx.TenantID(ctx))
}

type CustomRecordInput struct {
	TypeCode   string          `json:"type_code"`
	EmployeeID string          `json:"employee_id"`
	Title      string          `json:"title"`
	Data       json.RawMessage `json:"data"`
}

// CreateCustomRecord makes a draft record. Required fields come from
// the type definition and are checked here.
func (s *Service) CreateCustomRecord(ctx context.Context, in CustomRecordInput) (string, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	if err := noAgent(ctx); err != nil {
		return "", err
	}
	if in.TypeCode == "" || strings.TrimSpace(in.Title) == "" {
		return "", httpx.BadRequest("type_code and title required")
	}
	data, err := validParams(in.Data)
	if err != nil {
		return "", err
	}
	var id string
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		var typeID string
		var fieldsRaw []byte
		var active bool
		qerr := tx.QueryRow(ctx, `select id::text, fields, active from hr_custom_record_types
			where tenant_id=$1 and code=$2`, httpx.TenantID(ctx), in.TypeCode).Scan(&typeID, &fieldsRaw, &active)
		if qerr != nil {
			return httpx.NotFound("record type not found")
		}
		if !active {
			return httpx.Conflict("record type is not active")
		}
		fields, _ := parseFields(fieldsRaw)
		for _, f := range fields {
			if req, _ := f["required"].(bool); req {
				key, _ := f["key"].(string)
				if v, ok := data[key]; !ok || v == nil || v == "" {
					return httpx.BadRequest("required field missing: " + key)
				}
			}
		}
		dataJSON, _ := json.Marshal(data)
		qerr = tx.QueryRow(ctx, `insert into hr_custom_records
			(tenant_id, type_id, type_code, employee_id, title, data, created_by)
			values ($1,$2,$3,nullif($4,'')::uuid,$5,$6::jsonb,nullif($7,'')::uuid) returning id::text`,
			httpx.TenantID(ctx), typeID, in.TypeCode, in.EmployeeID, in.Title, string(dataJSON),
			httpx.UserID(ctx)).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "custom_record.create", "hr_custom_record", id, nil,
			map[string]any{"type_code": in.TypeCode})
	})
	return id, err
}

func (s *Service) ListCustomRecords(ctx context.Context, typeCode, status string) ([]map[string]any, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return nil, err
	}
	return s.rows(ctx, `
		select r.id::text, r.type_code, coalesce(r.employee_id::text,'') as employee_id,
		       coalesce(e.first_name || ' ' || e.last_name,'') as employee_name,
		       r.title, r.status, r.step, r.data,
		       coalesce(r.created_at::text,'') as created_at,
		       coalesce(r.decided_at::text,'') as decided_at, r.decision_note
		from hr_custom_records r
		left join employees e on e.id=r.employee_id and e.tenant_id=r.tenant_id
		where r.tenant_id=$1 and ($2='' or r.type_code=$2) and ($3='' or r.status=$3)
		order by r.created_at desc limit 500`, httpx.TenantID(ctx), typeCode, status)
}

// SubmitCustomRecord moves a draft to submitted at step 0. A record
// with an empty approval chain is approved immediately; otherwise
// the chain decides, one step at a time.
func (s *Service) SubmitCustomRecord(ctx context.Context, recordID string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if err := noAgent(ctx); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var status string
		var chainRaw []byte
		qerr := tx.QueryRow(ctx, `
			select r.status, t.approval_chain from hr_custom_records r
			join hr_custom_record_types t on t.id=r.type_id and t.tenant_id=r.tenant_id
			where r.tenant_id=$1 and r.id=$2 for update of r`,
			httpx.TenantID(ctx), recordID).Scan(&status, &chainRaw)
		if qerr != nil {
			return httpx.NotFound("record not found")
		}
		if status != "draft" {
			return httpx.Conflict("only a draft record can be submitted")
		}
		chain, _ := parseChain(chainRaw)
		uid := httpx.UserID(ctx)
		if len(chain) == 0 {
			if _, err := tx.Exec(ctx, `update hr_custom_records
				set status='approved', submitted_by=nullif($3,'')::uuid, submitted_at=now(),
				    decided_by=nullif($3,'')::uuid, decided_at=now()
				where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), recordID, uid); err != nil {
				return err
			}
		} else {
			if _, err := tx.Exec(ctx, `update hr_custom_records
				set status='submitted', step=0, submitted_by=nullif($3,'')::uuid, submitted_at=now()
				where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), recordID, uid); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "custom_record.submit", "hr_custom_record", recordID, nil,
			map[string]any{"steps": len(chain)})
	})
}

// DecideCustomRecord approves or rejects the current step. The
// decider needs at least the role the chain names for this step and
// cannot be the person who submitted the record.
func (s *Service) DecideCustomRecord(ctx context.Context, recordID string, approve bool, note string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if err := noAgent(ctx); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var status, submittedBy string
		var step int
		var chainRaw []byte
		qerr := tx.QueryRow(ctx, `
			select r.status, r.step, coalesce(r.submitted_by::text,''), t.approval_chain
			from hr_custom_records r
			join hr_custom_record_types t on t.id=r.type_id and t.tenant_id=r.tenant_id
			where r.tenant_id=$1 and r.id=$2 for update of r`,
			httpx.TenantID(ctx), recordID).Scan(&status, &step, &submittedBy, &chainRaw)
		if qerr != nil {
			return httpx.NotFound("record not found")
		}
		if status != "submitted" {
			return httpx.Conflict("record is not waiting for a decision")
		}
		chain, _ := parseChain(chainRaw)
		if step < 0 || step >= len(chain) {
			return httpx.Conflict("no approval step is open")
		}
		need := chain[step]
		if roleRanks[httpx.Role(ctx)] < roleRanks[need] {
			return httpx.Forbidden("this step needs role " + need + " or above")
		}
		if submittedBy != "" && submittedBy == httpx.UserID(ctx) {
			return httpx.Forbidden("the person who submitted cannot decide")
		}
		uid := httpx.UserID(ctx)
		if !approve {
			if _, err := tx.Exec(ctx, `update hr_custom_records
				set status='rejected', decided_by=nullif($3,'')::uuid, decided_at=now(), decision_note=$4
				where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), recordID, uid, note); err != nil {
				return err
			}
		} else if step+1 < len(chain) {
			if _, err := tx.Exec(ctx, `update hr_custom_records set step=$3, decision_note=$4
				where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), recordID, step+1, note); err != nil {
				return err
			}
		} else {
			if _, err := tx.Exec(ctx, `update hr_custom_records
				set status='approved', decided_by=nullif($3,'')::uuid, decided_at=now(), decision_note=$4
				where tenant_id=$1 and id=$2`, httpx.TenantID(ctx), recordID, uid, note); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "custom_record.decide", "hr_custom_record", recordID, nil,
			map[string]any{"approve": approve, "step": step})
	})
}

// ---------- HR reports ----------

type HRIntelligence struct {
	AsOf              string           `json:"as_of"`
	Headcount         int              `json:"headcount"`
	ByStatus          map[string]int   `json:"by_status"`
	ByDepartment      map[string]int   `json:"by_department"`
	ByClassification  map[string]int   `json:"by_classification"`
	Vacancies         int              `json:"vacancies"`
	Pipeline          map[string]int   `json:"pipeline"`
	ContractsExpiring []map[string]any `json:"contracts_expiring"`
	SkillsExpiring    []map[string]any `json:"skills_expiring"`
	Training          map[string]int   `json:"training"`
	ReviewCompletion  map[string]any   `json:"review_completion"`
	Turnover          int              `json:"turnover"`
	LeaveUtilisation  map[string]int   `json:"leave_utilisation"`
}

// HRIntelligenceReport is the Phase 6 report set. One query pack, one
// transaction. Manager+ only, and it never includes HR case data.
func (s *Service) HRIntelligenceReport(ctx context.Context, asOf string, withinDays int) (HRIntelligence, error) {
	rep := HRIntelligence{
		ByStatus: map[string]int{}, ByDepartment: map[string]int{},
		ByClassification: map[string]int{}, Pipeline: map[string]int{},
		ContractsExpiring: []map[string]any{}, SkillsExpiring: []map[string]any{},
		Training: map[string]int{}, ReviewCompletion: map[string]any{},
		LeaveUtilisation: map[string]int{},
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return rep, err
	}
	if asOf == "" {
		asOf = time.Now().UTC().Format("2006-01-02")
	}
	if !validDate(asOf) {
		return rep, httpx.BadRequest("as_of must be YYYY-MM-DD")
	}
	if withinDays <= 0 {
		withinDays = 30
	}
	rep.AsOf = asOf
	tid := httpx.TenantID(ctx)
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		count := func(label string, query string, args ...any) error {
			rows, err := tx.Query(ctx, query, args...)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var k string
				var n int
				if err := rows.Scan(&k, &n); err != nil {
					return err
				}
				switch label {
				case "status":
					rep.ByStatus[k] = n
					rep.Headcount += n
				case "dept":
					rep.ByDepartment[k] = n
				case "cls":
					rep.ByClassification[k] = n
				case "pipeline":
					rep.Pipeline[k] = n
				case "training":
					rep.Training[k] = n
				case "leave":
					rep.LeaveUtilisation[k] = n
				}
			}
			return rows.Err()
		}
		active := "status not in ('terminated','exited')"
		if err := count("status", `select status, count(*)::int from employees
			where tenant_id=$1 and start_date <= $2::date and `+active+` group by status`, tid, asOf); err != nil {
			return err
		}
		if err := count("dept", `select coalesce(d.name,'(none)'), count(*)::int
			from employments m join employees e on e.id=m.employee_id and e.tenant_id=m.tenant_id
			left join departments d on d.id=m.department_id and d.tenant_id=m.tenant_id
			where m.tenant_id=$1 and m.status='active' and e.`+active+` group by coalesce(d.name,'(none)')`, tid); err != nil {
			return err
		}
		if err := count("cls", `select coalesce(nullif(m.classification_code,''),'(none)'), count(*)::int
			from employments m join employees e on e.id=m.employee_id and e.tenant_id=m.tenant_id
			where m.tenant_id=$1 and m.status='active' and e.`+active+`
			group by coalesce(nullif(m.classification_code,''),'(none)')`, tid); err != nil {
			return err
		}
		qerr := tx.QueryRow(ctx, `select coalesce(sum(planned),0)::int from headcount_plans
			where tenant_id=$1 and period_month >= to_char($2::date,'YYYY-MM')`, tid, asOf).Scan(&rep.Vacancies)
		if qerr != nil {
			// headcount_plans may not exist in every tenant shape; 0 is honest.
			rep.Vacancies = 0
		}
		if err := count("pipeline", `select stage, count(*)::int from candidates
			where tenant_id=$1 group by stage`, tid); err != nil {
			return err
		}
		// Contracts expiring within N days of as_of.
		rows, err := tx.Query(ctx, `
			select c.id::text, coalesce(e.first_name||' '||e.last_name,'') as employee_name,
			       c.reference, c.end_date::text, (c.end_date - $2::date) as days_left, c.contract_type_code
			from contracts c join employees e on e.id=c.employee_id and e.tenant_id=c.tenant_id
			where c.tenant_id=$1 and c.status='active' and c.end_date is not null
			  and c.end_date >= $2::date and c.end_date <= $2::date + $3::int
			order by c.end_date limit 200`, tid, asOf, withinDays)
		if err != nil {
			return err
		}
		rep.ContractsExpiring = append(rep.ContractsExpiring, rowsToMaps(rows)...)
		rows.Close()
		// Skills, qualifications, licences expiring.
		srows, err := tx.Query(ctx, `
			select s.id::text, coalesce(e.first_name||' '||e.last_name,'') as employee_name,
			       s.kind, s.name, s.expires_on::text, (s.expires_on - $2::date) as days_left
			from employee_skills s join employees e on e.id=s.employee_id and e.tenant_id=s.tenant_id
			where s.tenant_id=$1 and s.expires_on is not null
			  and s.expires_on >= $2::date and s.expires_on <= $2::date + $3::int
			order by s.expires_on limit 200`, tid, asOf, withinDays)
		if err != nil {
			return err
		}
		rep.SkillsExpiring = append(rep.SkillsExpiring, rowsToMaps(srows)...)
		srows.Close()
		if err := count("training", `select status, count(*)::int from course_enrolments
			where tenant_id=$1 group by status`, tid); err != nil {
			return err
		}
		// Review completion for the open cycle, if any.
		var reviewed, total int
		qerr = tx.QueryRow(ctx, `
			select count(*) filter (where status in ('submitted','calibrated','acknowledged'))::int,
			       count(*)::int
			from performance_reviews
			where tenant_id=$1 and cycle_id = (select id from performance_cycles
				where tenant_id=$1 and status='open' order by period_end desc limit 1)`, tid).
			Scan(&reviewed, &total)
		if qerr == nil {
			rep.ReviewCompletion = map[string]any{"submitted": reviewed, "total": total}
		} else {
			rep.ReviewCompletion = map[string]any{"submitted": 0, "total": 0}
		}
		qerr = tx.QueryRow(ctx, `select count(*)::int from employees
			where tenant_id=$1 and end_date is not null and status in ('terminated','exited')
			  and extract(year from end_date) = extract(year from $2::date)`, tid, asOf).Scan(&rep.Turnover)
		if qerr != nil {
			return qerr
		}
		if err := count("leave", `select lr.kind, count(*)::int
			from leave_requests lr
			where lr.tenant_id=$1 and lr.status='approved' and lr.start_date <= $2::date and lr.end_date >= $2::date
			group by lr.kind`, tid, asOf); err != nil {
			return err
		}
		return nil
	})
	return rep, err
}

func rowsToMaps(rows pgx.Rows) []map[string]any {
	out := []map[string]any{}
	fds := rows.FieldDescriptions()
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			continue
		}
		m := make(map[string]any, len(fds))
		for i, fd := range fds {
			m[fd.Name] = vals[i]
		}
		out = append(out, m)
	}
	return out
}

// ---------- agent read actions ----------

// AgentContractsExpiring answers "which contracts expire next month".
// Read-only; inherits the user's rights (manager+).
func (s *Service) AgentContractsExpiring(ctx context.Context, withinDays int) ([]map[string]any, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return nil, err
	}
	if withinDays <= 0 {
		withinDays = 30
	}
	return s.rows(ctx, `
		select c.id::text, coalesce(e.first_name||' '||e.last_name,'') as employee_name,
		       c.reference, c.end_date::text, (c.end_date - current_date) as days_left,
		       c.contract_type_code, c.notice_days
		from contracts c join employees e on e.id=c.employee_id and e.tenant_id=c.tenant_id
		where c.tenant_id=$1 and c.status='active' and c.end_date is not null
		  and c.end_date >= current_date and c.end_date <= current_date + $2::int
		order by c.end_date limit 200`, httpx.TenantID(ctx), withinDays)
}

// AgentHeadcount gives headcount by status and department.
func (s *Service) AgentHeadcount(ctx context.Context) (map[string]any, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return nil, err
	}
	rep, err := s.HRIntelligenceReport(ctx, "", 30)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"headcount": rep.Headcount, "by_status": rep.ByStatus,
		"by_department": rep.ByDepartment, "by_classification": rep.ByClassification,
		"vacancies": rep.Vacancies, "turnover": rep.Turnover,
	}, nil
}

// AgentPipeline gives candidate counts by stage.
func (s *Service) AgentPipeline(ctx context.Context) (map[string]int, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return nil, err
	}
	out := map[string]int{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select stage, count(*)::int from candidates
			where tenant_id=$1 group by stage`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var st string
			var n int
			if err := rows.Scan(&st, &n); err != nil {
				return err
			}
			out[st] = n
		}
		return rows.Err()
	})
	return out, err
}

// ---------- proactive monitors ----------

type MonitorResult struct {
	Kind   string `json:"kind"`
	Raised int    `json:"raised"`
}

// RunHRMonitors looks for things that need a person and writes them
// to ops_alerts ("Needs you"). A person triggers the run; the agent
// triggers the same check but only reads what was found. One row per
// kind+reference per day, the same dedupe rule as accounting.
func (s *Service) RunHRMonitors(ctx context.Context) (MonitorResult, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return MonitorResult{}, err
	}
	if err := noAgent(ctx); err != nil {
		return MonitorResult{}, err
	}
	res := MonitorResult{Kind: "hr_monitor"}
	tid := httpx.TenantID(ctx)
	raise := func(tx pgx.Tx, kind, message, ref string) error {
		tag, err := tx.Exec(ctx, `
			insert into ops_alerts (tenant_id, kind, message, ref_id)
			select $1,$2,$3,$4 where not exists (
			  select 1 from ops_alerts where tenant_id=$1 and kind=$2 and ref_id=$4
			    and created_at > now() - interval '1 day')`, tid, kind, message, ref)
		if err != nil {
			return err
		}
		res.Raised += int(tag.RowsAffected())
		return nil
	}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		// Contracts expiring within 30 days, and already expired while active.
		rows, err := tx.Query(ctx, `
			select c.id::text, coalesce(e.first_name||' '||e.last_name,'employee'), c.end_date::text
			from contracts c join employees e on e.id=c.employee_id and e.tenant_id=c.tenant_id
			where c.tenant_id=$1 and c.status='active' and c.end_date is not null
			  and c.end_date <= current_date + interval '30 days'
			order by c.end_date limit 200`, tid)
		if err != nil {
			return err
		}
		type hit struct{ id, name, end string }
		var hits []hit
		for rows.Next() {
			var h hit
			if err := rows.Scan(&h.id, &h.name, &h.end); err != nil {
				rows.Close()
				return err
			}
			hits = append(hits, h)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, h := range hits {
			msg := fmt.Sprintf("Contract for %s ends on %s (within 30 days). Renew or close it.", h.name, h.end)
			if err := raise(tx, "hr.contract_expiring", msg, h.id); err != nil {
				return err
			}
			_, _ = tx.Exec(ctx, `insert into offboarding_cases (tenant_id, employee_id, last_working_day, reason, status, note)
				select $1, c.employee_id, $2::date, 'end_of_contract', 'planned', 'Contract expiry'
				from contracts c where c.id=$3 and not exists (
				  select 1 from offboarding_cases o where o.tenant_id=$1 and o.employee_id=c.employee_id and o.status in ('planned','in_progress'))`, tid, h.end, h.id)
		}
		// Expire contracts that are past their end date and open an offboarding case.
		expRows, eerr := tx.Query(ctx, `update contracts set status='expired' where tenant_id=$1 and status='active'
			and end_date is not null and end_date < current_date returning employee_id::text, end_date::text`, tid)
		if eerr != nil {
			return eerr
		}
		type expired struct{ emp, end string }
		var exps []expired
		for expRows.Next() {
			var ex expired
			if err := expRows.Scan(&ex.emp, &ex.end); err != nil {
				expRows.Close()
				return err
			}
			exps = append(exps, ex)
		}
		expRows.Close()
		for _, ex := range exps {
			_, err := tx.Exec(ctx, `insert into offboarding_cases (tenant_id, employee_id, last_working_day, reason, status, note)
				select $1,$2,$3::date,'contract_expiry','planned','Contract expired'
				where not exists (select 1 from offboarding_cases where tenant_id=$1 and employee_id=$2 and status in ('planned','in_progress'))`,
				tid, ex.emp, ex.end)
			if err != nil {
				return err
			}
		}
		// Skills, qualifications and licences expiring within 30 days.
		srows, err := tx.Query(ctx, `
			select s.id::text, coalesce(e.first_name||' '||e.last_name,'employee'), s.kind, s.name, s.expires_on::text
			from employee_skills s join employees e on e.id=s.employee_id and e.tenant_id=s.tenant_id
			where s.tenant_id=$1 and s.expires_on is not null
			  and s.expires_on <= current_date + interval '30 days'
			order by s.expires_on limit 200`, tid)
		if err != nil {
			return err
		}
		var shits []hit
		type shit struct{ id, name, kind, sname, exp string }
		var sh []shit
		for srows.Next() {
			var x shit
			if err := srows.Scan(&x.id, &x.name, &x.kind, &x.sname, &x.exp); err != nil {
				srows.Close()
				return err
			}
			sh = append(sh, x)
		}
		srows.Close()
		_ = shits
		for _, x := range sh {
			msg := fmt.Sprintf("%s for %s expires on %s (%s).", x.kind, x.name, x.exp, x.sname)
			if err := raise(tx, "hr.skill_expiring", msg, x.id); err != nil {
				return err
			}
		}
		// Probation reviews due within 14 days.
		prows, err := tx.Query(ctx, `
			select e.id::text, e.first_name||' '||e.last_name, m.probation_end_date::text
			from employments m join employees e on e.id=m.employee_id and e.tenant_id=m.tenant_id
			where m.tenant_id=$1 and m.status='active' and e.status='probation'
			  and m.probation_end_date is not null
			  and m.probation_end_date <= current_date + interval '14 days'
			order by m.probation_end_date limit 200`, tid)
		if err != nil {
			return err
		}
		var phits []hit
		for prows.Next() {
			var h hit
			if err := prows.Scan(&h.id, &h.name, &h.end); err != nil {
				prows.Close()
				return err
			}
			phits = append(phits, h)
		}
		prows.Close()
		if err := prows.Err(); err != nil {
			return err
		}
		for _, h := range phits {
			msg := fmt.Sprintf("Probation for %s ends on %s. Review it.", h.name, h.end)
			if err := raise(tx, "hr.probation_due", msg, h.id); err != nil {
				return err
			}
		}
		// Policies due for review within 30 days.
		prows2, err := tx.Query(ctx, `
			select v.id::text, p.title, v.review_on::text
			from hr_policy_versions v join hr_policies p on p.id=v.policy_id and p.tenant_id=v.tenant_id
			where v.tenant_id=$1 and v.status='published' and v.review_on is not null
			  and v.review_on <= current_date + interval '30 days'
			order by v.review_on limit 200`, tid)
		if err != nil {
			return err
		}
		var polhits []hit
		for prows2.Next() {
			var h hit
			if err := prows2.Scan(&h.id, &h.name, &h.end); err != nil {
				prows2.Close()
				return err
			}
			polhits = append(polhits, h)
		}
		prows2.Close()
		if err := prows2.Err(); err != nil {
			return err
		}
		for _, h := range polhits {
			msg := fmt.Sprintf("Policy \"%s\" is due for review on %s.", h.name, h.end)
			if err := raise(tx, "hr.policy_review", msg, h.id); err != nil {
				return err
			}
		}
		// Employee documents expiring or expired within 30 days.
		drows, derr := tx.Query(ctx, `
			select d.id::text, coalesce(e.first_name||' '||e.last_name,'employee'), d.title, coalesce(d.expiry_date::text,'')
			from employee_documents d join employees e on e.id=d.employee_id and e.tenant_id=d.tenant_id
			where d.tenant_id=$1 and d.expiry_date is not null
			  and d.expiry_date <= current_date + interval '30 days'
			order by d.expiry_date limit 200`, tid)
		if derr == nil {
			var dh []hit
			for drows.Next() {
				var id, name, title, exp string
				if err := drows.Scan(&id, &name, &title, &exp); err != nil {
					break
				}
				dh = append(dh, hit{id: id, name: title + " for " + name, end: exp})
			}
			drows.Close()
			for _, h := range dh {
				msg := fmt.Sprintf("Document %s expires on %s.", h.name, h.end)
				if err := raise(tx, "hr.document_expiring", msg, h.id); err != nil {
					return err
				}
			}
		}
		// Work permits expiring or expired (stored on the employee record).
		wrows, err := tx.Query(ctx, `
			select e.id::text, e.first_name||' '||e.last_name, e.work_permit_expiry::text
			from employees e where e.tenant_id=$1 and e.work_permit_expiry is not null
			  and e.work_permit_expiry <= current_date + interval '30 days'
			order by e.work_permit_expiry limit 200`, tid)
		if err == nil {
			var whits []hit
			for wrows.Next() {
				var h hit
				if err := wrows.Scan(&h.id, &h.name, &h.end); err != nil {
					break
				}
				whits = append(whits, h)
			}
			wrows.Close()
			for _, h := range whits {
				msg := fmt.Sprintf("Work permit for %s is expired or expires on %s. Check permit validity.", h.name, h.end)
				if err := raise(tx, "hr.permit_expiring", msg, h.id); err != nil {
					return err
				}
			}
		}
		return audit.Write(ctx, tx, tid, "hr.monitor.run", "ops_alert", "", nil,
			map[string]any{"raised": res.Raised})
	})
	return res, err
}
