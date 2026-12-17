package xenadmin

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strings"
	"time"
)

func (s *Server) parseRange(r *http.Request) (time.Time, time.Time, error) {
	to := time.Now().UTC().Truncate(24 * time.Hour)
	from := to.AddDate(0, 0, -29)
	if v := r.URL.Query().Get("to"); v != "" {
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			return from, to, fmt.Errorf("to must be YYYY-MM-DD")
		}
		to = t.UTC()
	}
	if v := r.URL.Query().Get("from"); v != "" {
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			return from, to, fmt.Errorf("from must be YYYY-MM-DD")
		}
		from = t.UTC()
	}
	if from.After(to) {
		return from, to, fmt.Errorf("from must not be after to")
	}
	if to.Sub(from) > 366*24*time.Hour {
		return from, to, fmt.Errorf("range cannot be longer than 366 days")
	}
	return from, to, nil
}

func (s *Server) tableExists(r *http.Request, name string) bool {
	var reg *string
	_ = s.db.QueryRow(r.Context(), `select to_regclass('public.'||$1)::text`, name).Scan(&reg)
	return reg != nil
}

func (s *Server) handleAnalytics(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "analytics.read") {
		return
	}
	from, to, err := s.parseRange(r)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	toExcl := to.AddDate(0, 0, 1)
	ctx := r.Context()
	out := map[string]any{"from": from.Format("2006-01-02"), "to": to.Format("2006-01-02")}

	biz, _ := s.queryMaps(ctx, `select
		(select coalesce(sum(amount_cents),0)::bigint from payments where status in ('succeeded','partially_refunded') and paid_at >= $1 and paid_at < $2) as payments_cents,
		(select coalesce(sum(amount_cents),0)::bigint from refunds where status='completed' and decided_at >= $1 and decided_at < $2) as refunds_cents,
		(select coalesce(sum(amount_cents),0)::bigint from expenses where status in ('approved','paid') and expense_date >= $1::date and expense_date < $2::date) as expenses_cents,
		(select coalesce(sum(round(pl.price_cents * s.quantity / case when pl.billing_interval='year' then 12 else 1 end)),0)::bigint from subscriptions s join plans pl on pl.id=s.plan_id where s.status='active') as mrr_cents,
		(select count(*) from subscriptions where status in ('active','trialing'))::int as active_subscriptions,
		(select count(*) from subscriptions where cancelled_at >= $1 and cancelled_at < $2)::int as churned_subscriptions,
		(select count(*) from public.tenants where created_at >= $1 and created_at < $2)::int as new_organizations,
		(select count(*) from public.users where created_at >= $1 and created_at < $2)::int as new_users,
		(select count(*) from tickets where created_at >= $1 and created_at < $2)::int as tickets_created,
		(select count(*) from tickets where resolved_at >= $1 and resolved_at < $2)::int as tickets_resolved,
		(select count(*) from incidents where created_at >= $1 and created_at < $2)::int as incidents_created,
		(select count(*) from incidents where resolved_at >= $1 and resolved_at < $2)::int as incidents_resolved,
		(select coalesce(sum(cost_cents),0)::bigint from ai_usage where recorded_at >= $1 and recorded_at < $2) as ai_cost_cents,
		(select coalesce(sum(input_tokens + output_tokens),0)::bigint from ai_usage where recorded_at >= $1 and recorded_at < $2) as ai_tokens
	`, from, toExcl)
	if len(biz) > 0 {
		m := biz[0]
		pay := toFloat(m["payments_cents"])
		ref := toFloat(m["refunds_cents"])
		exp := toFloat(m["expenses_cents"])
		m["revenue_cents"] = int64(pay - ref)
		m["profit_cents"] = int64(pay - ref - exp)
		out["business"] = m
	}

	daily, _ := s.queryMaps(ctx, `select to_char(d, 'YYYY-MM-DD') as day,
		coalesce((select sum(amount_cents) from payments where status in ('succeeded','partially_refunded') and paid_at::date = d::date),0)::bigint as payments_cents,
		coalesce((select sum(amount_cents) from refunds where status='completed' and decided_at::date = d::date),0)::bigint as refunds_cents,
		coalesce((select sum(amount_cents) from expenses where status in ('approved','paid') and expense_date = d::date),0)::bigint as expenses_cents,
		(select count(*) from public.tenants where created_at::date = d::date)::int as new_organizations,
		(select count(*) from public.users where created_at::date = d::date)::int as new_users
		from generate_series($1::date, $2::date, interval '1 day') d order by d`, from, to)
	out["daily"] = daily

	subsByStatus, _ := s.queryMaps(ctx, `select status, count(*)::int as count from subscriptions group by status order by count desc`)
	out["subscriptions_by_status"] = subsByStatus
	plans, _ := s.queryMaps(ctx, `select pl.name, pl.code, count(s.id) filter (where s.status in ('active','trialing'))::int as subscriptions,
		coalesce(sum(case when s.status='active' then round(pl.price_cents * s.quantity / case when pl.billing_interval='year' then 12 else 1 end) else 0 end),0)::bigint as mrr_cents
		from plans pl left join subscriptions s on s.plan_id=pl.id group by pl.id order by mrr_cents desc`)
	out["plans"] = plans

	support, _ := s.queryMaps(ctx, `select
		(select count(*) from tickets where status in ('open','pending','in_progress'))::int as open_now,
		(select count(*) from tickets where escalated and status not in ('resolved','closed'))::int as escalated_now,
		(select count(*) from tickets where sla_due_at < now() and status in ('open','pending','in_progress'))::int as sla_breached,
		(select round(coalesce(avg(extract(epoch from (first_response_at - created_at))/60),0))::int from tickets where first_response_at >= $1 and first_response_at < $2) as avg_first_response_minutes,
		(select round(coalesce(avg(extract(epoch from (resolved_at - created_at))/3600),0)::numeric, 2)::float8 from tickets where resolved_at >= $1 and resolved_at < $2) as avg_resolution_hours
	`, from, toExcl)
	if len(support) > 0 {
		out["support"] = support[0]
	}
	ticketsByStatus, _ := s.queryMaps(ctx, `select status, count(*)::int as count from tickets where created_at >= $1 and created_at < $2 group by status order by count desc`, from, toExcl)
	out["tickets_by_status"] = ticketsByStatus
	ticketsByPriority, _ := s.queryMaps(ctx, `select priority, count(*)::int as count from tickets where created_at >= $1 and created_at < $2 group by priority order by count desc`, from, toExcl)
	out["tickets_by_priority"] = ticketsByPriority

	inc, _ := s.queryMaps(ctx, `select
		(select count(*) from incidents where status <> 'resolved')::int as open_now,
		(select round(coalesce(avg(extract(epoch from (resolved_at - started_at))/3600),0)::numeric, 2)::float8 from incidents where resolved_at >= $1 and resolved_at < $2) as avg_resolution_hours
	`, from, toExcl)
	if len(inc) > 0 {
		out["incidents"] = inc[0]
	}
	incBySev, _ := s.queryMaps(ctx, `select severity, count(*)::int as count from incidents where created_at >= $1 and created_at < $2 group by severity order by severity`, from, toExcl)
	out["incidents_by_severity"] = incBySev

	aiProv, _ := s.queryMaps(ctx, `select coalesce(p.name,'Unassigned') as provider, coalesce(sum(u.input_tokens),0)::bigint as input_tokens, coalesce(sum(u.output_tokens),0)::bigint as output_tokens, coalesce(sum(u.cost_cents),0)::bigint as cost_cents
		from ai_usage u left join ai_providers p on p.id=u.provider_id where u.recorded_at >= $1 and u.recorded_at < $2 group by p.name order by cost_cents desc`, from, toExcl)
	out["ai_by_provider"] = aiProv
	aiAgent, _ := s.queryMaps(ctx, `select coalesce(nullif(agent_key,''),'unknown') as agent_key, coalesce(sum(input_tokens+output_tokens),0)::bigint as tokens, coalesce(sum(cost_cents),0)::bigint as cost_cents
		from ai_usage where recorded_at >= $1 and recorded_at < $2 group by agent_key order by cost_cents desc`, from, toExcl)
	out["ai_by_agent"] = aiAgent
	execPerf, _ := s.queryMaps(ctx, `select coalesce(nullif(agent_key,''),'unknown') as agent_key, count(*)::int as executions,
		count(*) filter (where status='success')::int as success, count(*) filter (where status='failed')::int as failed,
		round(coalesce(avg(duration_ms),0))::int as avg_duration_ms
		from agent_executions where created_at >= $1 and created_at < $2 group by agent_key order by executions desc`, from, toExcl)
	out["agent_performance"] = execPerf

	platform, _ := s.queryMaps(ctx, `select
		(select count(*) from public.tenants where coalesce(status,'active')='active')::int as active_organizations,
		(select count(*) from public.tenants where status='suspended')::int as suspended_organizations,
		(select count(*) from public.users where coalesce(status,'active')='active')::int as active_users,
		(select count(*) from public.sessions where revoked_at is null and expires_at > now())::int as active_customer_sessions,
		(select count(*) from public.memberships where status='active')::int as active_memberships
	`)
	if len(platform) > 0 {
		out["platform"] = platform[0]
	}
	adoption := []map[string]any{}
	modules := []struct{ Key, Label, Table string }{
		{"core", "Core organizations", ""},
		{"people", "People and HR", "employees"},
		{"payroll", "Payroll", "pay_runs"},
		{"accounting", "Accounting", "journal_entries"},
		{"agents", "AI agents (customer)", "agent_chats"},
		{"api", "API keys", "api_keys"},
	}
	for _, m := range modules {
		orgs := 0
		if m.Key == "core" {
			_ = s.db.QueryRow(ctx, `select count(distinct tenant_id) from public.memberships where status='active'`).Scan(&orgs)
		} else if s.tableExists(r, m.Table) {
			var hasCol bool
			_ = s.db.QueryRow(ctx, `select exists(select 1 from information_schema.columns where table_schema='public' and table_name=$1 and column_name='tenant_id')`, m.Table).Scan(&hasCol)
			if hasCol {
				_ = s.db.QueryRow(ctx, `select count(distinct tenant_id) from public.`+m.Table).Scan(&orgs)
			}
		}
		adoption = append(adoption, map[string]any{"module": m.Key, "label": m.Label, "organizations": orgs})
	}
	out["module_adoption"] = adoption

	growth, _ := s.queryMaps(ctx, `select
		(select count(*) from leads where created_at >= $1 and created_at < $2)::int as leads_created,
		(select count(*) from leads where status='converted' and updated_at >= $1 and updated_at < $2)::int as leads_converted,
		(select count(*) from campaigns where status='active')::int as active_campaigns,
		(select coalesce(sum(budget_cents),0)::bigint from campaigns where status in ('active','completed')) as campaign_budget_cents,
		(select coalesce(sum(spent_cents),0)::bigint from campaigns where status in ('active','completed')) as campaign_spent_cents
	`, from, toExcl)
	if len(growth) > 0 {
		out["growth"] = growth[0]
	}
	leadsByStatus, _ := s.queryMaps(ctx, `select status, count(*)::int as count from leads group by status order by count desc`)
	out["leads_by_status"] = leadsByStatus

	team, _ := s.queryMaps(ctx, `select st.name as staff_name,
		(select count(*) from tasks t where t.assignee_id=st.id and t.status='done' and t.completed_at >= $1 and t.completed_at < $2)::int as tasks_completed,
		(select count(*) from tasks t where t.assignee_id=st.id and t.status not in ('done','cancelled'))::int as tasks_open,
		(select count(*) from tickets t where t.assignee_id=st.id and t.resolved_at >= $1 and t.resolved_at < $2)::int as tickets_resolved
		from staff st where st.status='active' order by tasks_completed desc, tickets_resolved desc limit 10`, from, toExcl)
	out["team_performance"] = team

	writeJSON(w, 200, out)
}

type reportDef struct {
	Columns []string
	SQL     string
	Perm    string
	Arg     bool
}

var reportDefs = map[string]reportDef{
	"organizations": {Perm: "customers.read", Columns: []string{"id", "name", "slug", "status", "health", "country", "currency", "created_at"},
		SQL: `select t.id::text as id, t.name, t.slug, coalesce(t.status,'active') as status, coalesce(p.health,'unknown') as health, t.country, t.currency, t.created_at from public.tenants t left join organization_profiles p on p.tenant_id=t.id order by t.created_at desc limit 10000`},
	"users": {Perm: "users.read", Columns: []string{"id", "name", "email", "status", "email_verified_at", "created_at"},
		SQL: `select id::text as id, name, email, coalesce(status,'active') as status, email_verified_at, created_at from public.users order by created_at desc limit 10000`},
	"subscriptions": {Perm: "billing.read", Columns: []string{"id", "organization", "plan", "status", "quantity", "price_cents", "billing_interval", "created_at"},
		SQL: `select s.id::text as id, t.name as organization, pl.name as plan, s.status, s.quantity, pl.price_cents, pl.billing_interval, s.created_at from subscriptions s join public.tenants t on t.id=s.tenant_id join plans pl on pl.id=s.plan_id order by s.created_at desc limit 10000`},
	"payments": {Perm: "billing.read", Arg: true, Columns: []string{"reference", "organization", "amount_cents", "currency", "method", "status", "paid_at", "created_at"},
		SQL: `select p.reference, t.name as organization, p.amount_cents, p.currency, p.method, p.status, p.paid_at, p.created_at from payments p join public.tenants t on t.id=p.tenant_id where p.created_at >= $1 and p.created_at < $2 order by p.created_at desc limit 10000`},
	"refunds": {Perm: "billing.read", Arg: true, Columns: []string{"payment_reference", "organization", "amount_cents", "status", "reason", "decided_at", "created_at"},
		SQL: `select p.reference as payment_reference, t.name as organization, r.amount_cents, r.status, r.reason, r.decided_at, r.created_at from refunds r join payments p on p.id=r.payment_id join public.tenants t on t.id=r.tenant_id where r.created_at >= $1 and r.created_at < $2 order by r.created_at desc limit 10000`},
	"expenses": {Perm: "finance.read", Arg: true, Columns: []string{"title", "category", "vendor", "amount_cents", "currency", "status", "expense_date", "created_at"},
		SQL: `select title, category, vendor, amount_cents, currency, status, expense_date, created_at from expenses where expense_date >= $1::date and expense_date < $2::date order by expense_date desc limit 10000`},
	"tickets": {Perm: "support.read.all", Arg: true, Columns: []string{"number", "subject", "priority", "status", "category", "escalated", "requester_email", "sla_due_at", "created_at", "resolved_at"},
		SQL: `select number, subject, priority, status, category, escalated, requester_email, sla_due_at, created_at, resolved_at from tickets where created_at >= $1 and created_at < $2 order by created_at desc limit 10000`},
	"incidents": {Perm: "ops.read", Arg: true, Columns: []string{"number", "title", "severity", "status", "impact", "root_cause", "started_at", "resolved_at"},
		SQL: `select number, title, severity, status, impact, root_cause, started_at, resolved_at from incidents where started_at >= $1 and started_at < $2 order by started_at desc limit 10000`},
	"ai_usage": {Perm: "ai.read", Arg: true, Columns: []string{"recorded_at", "provider", "model", "organization", "agent_key", "feature", "input_tokens", "output_tokens", "cost_cents"},
		SQL: `select u.recorded_at, coalesce(pr.name,'') as provider, coalesce(m.name,'') as model, coalesce(t.name,'') as organization, u.agent_key, u.feature, u.input_tokens, u.output_tokens, u.cost_cents
			from ai_usage u left join ai_providers pr on pr.id=u.provider_id left join ai_models m on m.id=u.model_id left join public.tenants t on t.id=u.tenant_id where u.recorded_at >= $1 and u.recorded_at < $2 order by u.recorded_at desc limit 10000`},
	"staff": {Perm: "staff.read", Columns: []string{"id", "name", "email", "role_key", "status", "title", "employment_type", "start_date", "last_login_at", "created_at"},
		SQL: `select id::text as id, name, email, role_key, status, title, employment_type, start_date, last_login_at, created_at from staff order by name limit 10000`},
}

func (s *Server) handleAnalyticsExport(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "analytics.export") {
		return
	}
	report := r.URL.Query().Get("report")
	def, ok := reportDefs[report]
	if !ok {
		writeErr(w, 400, "unknown report")
		return
	}
	if !can(r.Context(), def.Perm) {
		writeErr(w, 403, "permission denied: "+def.Perm)
		return
	}
	from, to, err := s.parseRange(r)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	var rows []map[string]any
	if def.Arg {
		rows, err = s.queryMaps(r.Context(), def.SQL, from, to.AddDate(0, 0, 1))
	} else {
		rows, err = s.queryMaps(r.Context(), def.SQL)
	}
	if err != nil {
		writeErr(w, 500, "could not build export")
		return
	}
	a := staffFrom(r.Context())
	s.audit(a, r, "analytics.export", "report", report, "success", map[string]any{"from": from.Format("2006-01-02"), "to": to.Format("2006-01-02"), "rows": len(rows)})
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="xen-%s-%s.csv"`, report, time.Now().UTC().Format("20060102")))
	cw := csv.NewWriter(w)
	_ = cw.Write(def.Columns)
	for _, row := range rows {
		rec := make([]string, len(def.Columns))
		for i, c := range def.Columns {
			v := row[c]
			if v == nil {
				rec[i] = ""
			} else {
				rec[i] = fmt.Sprint(v)
			}
		}
		_ = cw.Write(rec)
	}
	cw.Flush()
}

func csvEscape(v string) string {
	if strings.ContainsAny(v, ",\"\n") {
		return `"` + strings.ReplaceAll(v, `"`, `""`) + `"`
	}
	return v
}
