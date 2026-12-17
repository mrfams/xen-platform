package xenadmin

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "company.read") {
		return
	}
	ctx := r.Context()
	a := staffFrom(ctx)
	out := map[string]any{"generated_at": time.Now().UTC()}
	count := func(q string, args ...any) int {
		var n int
		_ = s.db.QueryRow(ctx, q, args...).Scan(&n)
		return n
	}
	sum := func(q string, args ...any) int64 {
		var n int64
		_ = s.db.QueryRow(ctx, q, args...).Scan(&n)
		return n
	}
	if can(ctx, "approvals.read") {
		out["pending_approvals"] = count(`select count(*) from approvals where status='pending'`)
		items, _ := s.queryMaps(ctx, `select a.id::text, a.operation_type, a.title, a.summary, a.status, a.created_at, coalesce(st.name,'') as requested_by_name
			from approvals a left join staff st on st.id=a.requested_by where a.status='pending' order by a.created_at desc limit 5`)
		out["pending_approval_items"] = items
	}
	if can(ctx, "customers.read") {
		out["organizations_total"] = count(`select count(*) from public.tenants`)
		out["organizations_active"] = count(`select count(*) from public.tenants where coalesce(status,'active')='active'`)
		out["organizations_suspended"] = count(`select count(*) from public.tenants where status='suspended'`)
		out["new_organizations_30d"] = count(`select count(*) from public.tenants where created_at >= now() - interval '30 days'`)
		if can(ctx, "success.read") {
			risky, _ := s.queryMaps(ctx, `select t.id::text as id, t.name, coalesce(p.health,'unknown') as health, coalesce(s2.status,'') as subscription_status, coalesce(pl.name,'') as plan_name
				from public.tenants t left join organization_profiles p on p.tenant_id=t.id
				left join lateral (select * from subscriptions where tenant_id=t.id order by created_at desc limit 1) s2 on true
				left join plans pl on pl.id=s2.plan_id
				where coalesce(t.status,'active')='active' and (p.health in ('at_risk','churn_risk') or s2.status='past_due') order by t.created_at desc limit 8`)
			out["at_risk_organizations"] = risky
			out["at_risk_count"] = len(risky)
		}
	}
	if can(ctx, "users.read") {
		out["users_total"] = count(`select count(*) from public.users`)
		out["users_active"] = count(`select count(*) from public.users where coalesce(status,'active')='active'`)
		out["users_suspended"] = count(`select count(*) from public.users where status='suspended'`)
		out["new_users_30d"] = count(`select count(*) from public.users where created_at >= now() - interval '30 days'`)
	}
	if can(ctx, "billing.read") {
		out["active_subscriptions"] = count(`select count(*) from subscriptions where status in ('active','trialing')`)
		out["past_due_subscriptions"] = count(`select count(*) from subscriptions where status='past_due'`)
		out["mrr_cents"] = sum(`select coalesce(sum(round(pl.price_cents * s.quantity / case when pl.billing_interval='year' then 12 else 1 end)),0)::bigint
			from subscriptions s join plans pl on pl.id=s.plan_id where s.status='active'`)
		out["failed_payments_30d"] = count(`select count(*) from payments where status='failed' and created_at >= now() - interval '30 days'`)
		fp, _ := s.queryMaps(ctx, `select p.id::text, p.reference, p.amount_cents, p.failure_reason, p.created_at, t.name as organization_name
			from payments p join public.tenants t on t.id=p.tenant_id where p.status='failed' order by p.created_at desc limit 5`)
		out["failed_payment_items"] = fp
		inv, _ := s.queryMaps(ctx, `select i.id::text, i.number, i.total_cents, i.amount_paid_cents, i.due_date, t.name as organization_name
			from invoices i join public.tenants t on t.id=i.tenant_id where i.status='open' and i.due_date < current_date order by i.due_date asc limit 5`)
		out["overdue_invoices"] = inv
		out["overdue_invoice_count"] = count(`select count(*) from invoices where status='open' and due_date < current_date`)
	}
	if can(ctx, "finance.read") {
		out["month_revenue_cents"] = sum(`select coalesce(sum(p.amount_cents),0)::bigint from payments p where p.status in ('succeeded','partially_refunded') and p.paid_at >= date_trunc('month', now())`)
		out["month_refunds_cents"] = sum(`select coalesce(sum(r.amount_cents),0)::bigint from refunds r where r.status='completed' and r.decided_at >= date_trunc('month', now())`)
		out["month_expenses_cents"] = sum(`select coalesce(sum(e.amount_cents),0)::bigint from expenses e where e.status in ('approved','paid') and e.expense_date >= date_trunc('month', current_date)::date`)
		out["pending_expenses"] = count(`select count(*) from expenses where status='pending'`)
	}
	if can(ctx, "support.read") {
		scope := ""
		scopeArgs := []any{}
		if !can(ctx, "support.read.all") {
			parts := []string{"assignee_id = $1"}
			scopeArgs = append(scopeArgs, a.Staff.ID)
			if a.Staff.DepartmentID != nil {
				scopeArgs = append(scopeArgs, *a.Staff.DepartmentID)
				parts = append(parts, fmt.Sprintf("department_id = $%d", len(scopeArgs)))
			}
			if a.Staff.TeamID != nil {
				scopeArgs = append(scopeArgs, *a.Staff.TeamID)
				parts = append(parts, fmt.Sprintf("team_id = $%d", len(scopeArgs)))
			}
			scope = " and (" + strings.Join(parts, " or ") + ")"
		}
		out["open_tickets"] = count(`select count(*) from tickets where status in ('open','pending','in_progress')`+scope, scopeArgs...)
		out["overdue_tickets"] = count(`select count(*) from tickets where status in ('open','pending','in_progress') and sla_due_at < now()`+scope, scopeArgs...)
		out["escalated_tickets"] = count(`select count(*) from tickets where escalated and status not in ('resolved','closed')`+scope, scopeArgs...)
		items, _ := s.queryMaps(ctx, `select id::text, number, subject, priority, status, sla_due_at, created_at from tickets where status in ('open','pending','in_progress') and escalated`+scope+` order by created_at desc limit 5`, scopeArgs...)
		out["escalated_ticket_items"] = items
	}
	if can(ctx, "ops.read") {
		out["services_down"] = count(`select count(*) from services where status in ('down','degraded')`)
		out["open_incidents"] = count(`select count(*) from incidents where status <> 'resolved'`)
		svc, _ := s.queryMaps(ctx, `select id::text, name, status, version, last_checked_at, last_error from services order by name`)
		out["services"] = svc
		inc, _ := s.queryMaps(ctx, `select id::text, number, title, severity, status, created_at from incidents where status <> 'resolved' order by case severity when 'sev1' then 1 when 'sev2' then 2 when 'sev3' then 3 else 4 end, created_at desc limit 5`)
		out["incident_items"] = inc
		out["failed_jobs"] = count(`select count(*) from public.outbox where status in ('failed','dead')`)
	}
	if can(ctx, "ai.read") {
		out["ai_month_cost_cents"] = sum(`select coalesce(sum(cost_cents),0)::bigint from ai_usage where recorded_at >= date_trunc('month', now())`)
		out["ai_failed_executions"] = count(`select count(*) from agent_executions where status='failed' and created_at >= now() - interval '7 days'`)
		out["ai_active_agents"] = count(`select count(*) from agents where status='active'`)
	}
	if can(ctx, "work.read") {
		out["my_open_tasks"] = count(`select count(*) from tasks where assignee_id=$1 and status not in ('done','cancelled')`, a.Staff.ID)
		out["overdue_tasks"] = count(`select count(*) from tasks where status not in ('done','cancelled') and due_date < current_date`)
		items, _ := s.queryMaps(ctx, `select t.id::text, t.title, t.priority, t.status, t.due_date, coalesce(st.name,'') as assignee_name
			from tasks t left join staff st on st.id=t.assignee_id where t.status not in ('done','cancelled') and t.due_date < current_date order by t.due_date asc limit 6`)
		out["overdue_task_items"] = items
	}
	if can(ctx, "audit.read") {
		recent, _ := s.queryMaps(ctx, `select id, actor_name, actor_email, action, resource_type, resource_id, outcome, created_at from audit_log order by id desc limit 8`)
		out["recent_activity"] = recent
	}
	if can(ctx, "comms.read") {
		ann, _ := s.queryMaps(ctx, `select id::text, title, audience, status, published_at, created_at from announcements order by created_at desc limit 4`)
		out["announcements"] = ann
	}
	if can(ctx, "growth.read") {
		out["open_leads"] = count(`select count(*) from leads where status in ('new','contacted','qualified')`)
		out["active_campaigns"] = count(`select count(*) from campaigns where status='active'`)
	}
	unread := 0
	_ = s.db.QueryRow(ctx, `select count(*) from notifications where staff_id=$1 and read_at is null`, a.Staff.ID).Scan(&unread)
	out["unread_notifications"] = unread
	writeJSON(w, 200, out)
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) < 1 {
		writeJSON(w, 200, map[string]any{"q": q, "groups": []any{}})
		return
	}
	if len(q) > 100 {
		q = q[:100]
	}
	ctx := r.Context()
	like := "%" + q + "%"
	groups := []map[string]any{}
	add := func(group string, rows []map[string]any, key, subtitleKey, hrefPrefix string, hrefSuffix func(map[string]any) string) {
		if len(rows) == 0 {
			return
		}
		items := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			id := fmt.Sprint(row[key])
			href := hrefPrefix + id
			if hrefSuffix != nil {
				href = hrefSuffix(row)
			}
			sub := ""
			if subtitleKey != "" {
				sub = fmt.Sprint(row[subtitleKey])
				if sub == "<nil>" {
					sub = ""
				}
			}
			items = append(items, map[string]any{"id": id, "title": fmt.Sprint(row["title"]), "subtitle": sub, "href": href, "raw": row})
		}
		groups = append(groups, map[string]any{"group": group, "items": items})
	}
	if can(ctx, "customers.read") {
		rows, _ := s.queryMaps(ctx, `select id::text as id, name as title, coalesce(slug,'') as sub, coalesce(status,'active') as status from public.tenants where name ilike $1 or slug ilike $1 limit 6`, like)
		add("Organizations", rows, "id", "sub", "/customers?org=", nil)
	}
	if can(ctx, "users.read") {
		rows, _ := s.queryMaps(ctx, `select id::text as id, email as title, coalesce(name,'') as sub from public.users where email ilike $1 or name ilike $1 limit 6`, like)
		add("Users", rows, "id", "sub", "/users?user=", nil)
	}
	if can(ctx, "staff.read") {
		rows, _ := s.queryMaps(ctx, `select id::text as id, name as title, email as sub from staff where name ilike $1 or email ilike $1 limit 6`, like)
		add("Staff", rows, "id", "sub", "/staff?staff=", nil)
		tms, _ := s.queryMaps(ctx, `select id::text as id, name as title, coalesce(code,'') as sub from teams where name ilike $1 or code ilike $1 limit 5`, like)
		add("Teams", tms, "id", "sub", "/staff?tab=teams&id=", nil)
	}
	if can(ctx, "support.read") {
		a := staffFrom(ctx)
		args := []any{like}
		scope := ""
		if !can(ctx, "support.read.all") {
			parts := []string{"assignee_id = $2"}
			args = append(args, a.Staff.ID)
			if a.Staff.DepartmentID != nil {
				args = append(args, *a.Staff.DepartmentID)
				parts = append(parts, fmt.Sprintf("department_id = $%d", len(args)))
			}
			if a.Staff.TeamID != nil {
				args = append(args, *a.Staff.TeamID)
				parts = append(parts, fmt.Sprintf("team_id = $%d", len(args)))
			}
			scope = " and (" + strings.Join(parts, " or ") + ")"
		}
		rows, _ := s.queryMaps(ctx, `select id::text as id, number || ' — ' || subject as title, coalesce(requester_email,'') as sub from tickets where (number ilike $1 or subject ilike $1 or requester_email ilike $1)`+scope+` limit 6`, args...)
		add("Support tickets", rows, "id", "sub", "/support?ticket=", nil)
	}
	if can(ctx, "billing.read") {
		subs, _ := s.queryMaps(ctx, `select s.id::text as id, t.name || ' — ' || pl.name as title, s.status as sub from subscriptions s join public.tenants t on t.id=s.tenant_id join plans pl on pl.id=s.plan_id where t.name ilike $1 or pl.name ilike $1 or pl.code ilike $1 limit 5`, like)
		add("Subscriptions", subs, "id", "sub", "/billing?tab=subscriptions&id=", nil)
		pays, _ := s.queryMaps(ctx, `select p.id::text as id, p.reference || ' — ' || p.status as title, t.name as sub from payments p join public.tenants t on t.id=p.tenant_id where p.reference ilike $1 or p.provider_ref ilike $1 or t.name ilike $1 limit 5`, like)
		add("Payments", pays, "id", "sub", "/billing?tab=payments&id=", nil)
		invs, _ := s.queryMaps(ctx, `select i.id::text as id, i.number || ' — ' || i.status as title, t.name as sub from invoices i join public.tenants t on t.id=i.tenant_id where i.number ilike $1 or t.name ilike $1 limit 5`, like)
		add("Invoices", invs, "id", "sub", "/billing?tab=invoices&id=", nil)
	}
	if can(ctx, "ops.read") {
		incs, _ := s.queryMaps(ctx, `select id::text as id, number || ' — ' || title as title, severity || ' · ' || status as sub from incidents where title ilike $1 or number ilike $1 limit 5`, like)
		add("Incidents", incs, "id", "sub", "/engineering?tab=incidents&id=", nil)
	}
	if can(ctx, "work.read") {
		projs, _ := s.queryMaps(ctx, `select id::text as id, name as title, status as sub from projects where name ilike $1 or code ilike $1 limit 5`, like)
		add("Projects", projs, "id", "sub", "/work?tab=projects&id=", nil)
	}
	if can(ctx, "ai.read") {
		ags, _ := s.queryMaps(ctx, `select id::text as id, name as title, key as sub from agents where name ilike $1 or key ilike $1 limit 5`, like)
		add("AI agents", ags, "id", "sub", "/ai?tab=agents&id=", nil)
	}
	if can(ctx, "growth.read") {
		lrows, _ := s.queryMaps(ctx, `select id::text as id, name as title, coalesce(email,'') as sub from leads where name ilike $1 or email ilike $1 or organization ilike $1 limit 5`, like)
		add("Leads", lrows, "id", "sub", "/growth?tab=leads&id=", nil)
	}
	if can(ctx, "analytics.read") {
		groups = append(groups, map[string]any{"group": "Analytics", "items": []map[string]any{{"id": "analytics", "title": "Open analytics for " + q, "subtitle": "Reports and exports", "href": "/analytics"}}})
	}
	writeJSON(w, 200, map[string]any{"q": q, "groups": groups})
}

func (s *Server) handleNotifications(w http.ResponseWriter, r *http.Request) {
	a := staffFrom(r.Context())
	items, err := s.queryMaps(r.Context(), `select id::text as id, kind, title, body, link, read_at, created_at from notifications where staff_id=$1 order by created_at desc limit 100`, a.Staff.ID)
	if err != nil {
		writeErr(w, 500, "could not load notifications")
		return
	}
	var unread int
	_ = s.db.QueryRow(r.Context(), `select count(*) from notifications where staff_id=$1 and read_at is null`, a.Staff.ID).Scan(&unread)
	writeJSON(w, 200, map[string]any{"items": items, "unread": unread})
}

func (s *Server) handleNotificationsReadAll(w http.ResponseWriter, r *http.Request) {
	a := staffFrom(r.Context())
	res, err := s.db.Exec(r.Context(), `update notifications set read_at=now() where staff_id=$1 and read_at is null`, a.Staff.ID)
	if err != nil {
		writeErr(w, 500, "could not mark notifications read")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "updated": res.RowsAffected()})
}

func (s *Server) handleNotificationRead(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid notification id")
		return
	}
	a := staffFrom(r.Context())
	res, err := s.db.Exec(r.Context(), `update notifications set read_at=now() where id=$1 and staff_id=$2 and read_at is null`, id, a.Staff.ID)
	if err != nil {
		writeErr(w, 500, "could not mark notification read")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "updated": res.RowsAffected()})
}
