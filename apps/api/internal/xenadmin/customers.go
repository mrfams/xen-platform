package xenadmin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *Server) handleOrgList(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "customers.read") {
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	status := r.URL.Query().Get("status")
	plan := r.URL.Query().Get("plan_id")
	limit := parseInt(r.URL.Query().Get("limit"), 50, 1, 200)
	offset := parseInt(r.URL.Query().Get("offset"), 0, 0, 1000000)
	args := []any{}
	where := []string{}
	arg := func(v any) string { args = append(args, v); return fmt.Sprintf("$%d", len(args)) }
	if q != "" {
		where = append(where, "(t.name ilike "+arg("%"+q+"%")+" or t.slug ilike "+arg("%"+q+"%")+" or coalesce(p.primary_contact,'') ilike "+arg("%"+q+"%")+" or coalesce(p.billing_email,'') ilike "+arg("%"+q+"%")+")")
	}
	if status != "" {
		where = append(where, "t.status = "+arg(status))
	}
	if plan != "" {
		where = append(where, "s.plan_id = "+arg(plan))
	}
	clause := ""
	if len(where) > 0 {
		clause = " where " + strings.Join(where, " and ")
	}
	base := `from public.tenants t
		left join organization_profiles p on p.tenant_id = t.id
		left join lateral (select * from subscriptions where tenant_id=t.id order by created_at desc limit 1) s on true
		left join plans pl on pl.id = s.plan_id
		left join lateral (select count(*) from public.memberships m where m.tenant_id=t.id and m.status='active') mc on true
		left join lateral (select count(*) from public.users u join public.memberships m on m.user_id=u.id where m.tenant_id=t.id and m.role='owner' and m.status='active') oc on true`
	var total int
	if err := s.db.QueryRow(r.Context(), "select count(*) "+base+clause, args...).Scan(&total); err != nil {
		writeErr(w, 500, "could not load organizations")
		return
	}
	sql := `select t.id::text as id, t.name, t.slug, t.org_type, t.country, t.currency, t.timezone, coalesce(t.status,'active') as status,
		t.created_at, t.updated_at, coalesce(p.health,'unknown') as health, coalesce(p.onboarding_stage,'signed_up') as onboarding_stage,
		coalesce(p.primary_contact,'') as primary_contact, coalesce(p.billing_email,'') as billing_email, p.success_manager_id::text as success_manager_id,
		coalesce(mc.count,0)::int as member_count, coalesce(oc.count,0)::int as owner_count,
		s.id::text as subscription_id, s.status as subscription_status, s.plan_id::text as plan_id, pl.name as plan_name, pl.price_cents as plan_price_cents, pl.billing_interval as plan_interval
		` + base + clause + fmt.Sprintf(" order by t.created_at desc limit %s offset %s", arg(limit), arg(offset))
	items, err := s.queryMaps(r.Context(), sql, args...)
	if err != nil {
		writeErr(w, 500, "could not load organizations")
		return
	}
	writeJSON(w, 200, map[string]any{"items": items, "total": total, "limit": limit, "offset": offset})
}

func (s *Server) handleOrgDetail(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "customers.read") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid organization id")
		return
	}
	a := staffFrom(r.Context())
	rows, err := s.queryMaps(r.Context(), `select t.id::text as id, t.name, t.slug, t.org_type, t.country, t.currency, t.timezone, t.location,
		coalesce(t.status,'active') as status, t.created_at, t.updated_at,
		coalesce(p.health,'unknown') as health, coalesce(p.onboarding_stage,'signed_up') as onboarding_stage,
		coalesce(p.success_manager_id::text,'') as success_manager_id, coalesce(sm.name,'') as success_manager_name,
		coalesce(p.billing_email,'') as billing_email, coalesce(p.primary_contact,'') as primary_contact, coalesce(p.internal_notes,'') as internal_notes
		from public.tenants t left join organization_profiles p on p.tenant_id=t.id left join staff sm on sm.id=p.success_manager_id where t.id=$1`, id)
	if err != nil || len(rows) == 0 {
		writeErr(w, 404, "organization not found")
		return
	}
	org := rows[0]
	members, _ := s.queryMaps(r.Context(), `select m.id::text, u.id::text as user_id, u.name, u.email, coalesce(u.status,'active') as user_status, m.role, m.status, m.created_at
		from public.memberships m join public.users u on u.id=m.user_id where m.tenant_id=$1 order by m.created_at`, id)
	subs, _ := s.queryMaps(r.Context(), `select s.*, pl.name as plan_name, pl.code as plan_code, pl.price_cents as plan_price_cents, pl.billing_interval as plan_interval
		from subscriptions s join plans pl on pl.id=s.plan_id where s.tenant_id=$1 order by s.created_at desc`, id)
	invoices, _ := s.queryMaps(r.Context(), `select * from invoices where tenant_id=$1 order by created_at desc limit 50`, id)
	tickets, _ := s.queryMaps(r.Context(), `select id, number, subject, status, priority, created_at from tickets where tenant_id=$1 order by created_at desc limit 50`, id)
	notes, _ := s.queryMaps(r.Context(), `select n.id, n.kind, n.body, n.created_at, st.name as author_name from org_notes n left join staff st on st.id=n.author_id where n.tenant_id=$1 order by n.created_at desc limit 100`, id)
	onboarding, _ := s.queryMaps(r.Context(), `select o.id, o.stage, o.status, o.note, o.created_at, st.name as author_name from onboarding_events o left join staff st on st.id=o.created_by where o.tenant_id=$1 order by o.created_at desc limit 100`, id)
	entitlements, _ := s.queryMaps(r.Context(), `select * from org_entitlements where tenant_id=$1 order by feature_key`, id)
	successTasks, _ := s.queryMaps(r.Context(), `select * from success_tasks where tenant_id=$1 order by created_at desc limit 50`, id)
	audit, _ := s.queryMaps(r.Context(), `select id, actor_name, action, resource_type, resource_id, outcome, context, created_at from audit_log
		where (resource_type='organizations' and resource_id=$1) or context::text like $2 order by id desc limit 50`, id, "%"+id+"%")
	s.logDataAccess(r.Context(), a, "organization", id, "view", "Organization administration detail view")
	writeJSON(w, 200, map[string]any{
		"organization": org, "members": members, "subscriptions": subs, "invoices": invoices, "tickets": tickets,
		"notes": notes, "onboarding": onboarding, "entitlements": entitlements, "success_tasks": successTasks, "activity": audit,
	})
}

func (s *Server) handleOrgUpdate(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "customers.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid organization id")
		return
	}
	a := staffFrom(r.Context())
	var in map[string]any
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request body")
		return
	}
	allowed := map[string]string{"health": "text", "onboarding_stage": "text", "success_manager_id": "uuid", "billing_email": "text", "primary_contact": "text", "internal_notes": "text", "name": "text", "country": "text", "currency": "text", "timezone": "text", "location": "text"}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var exists bool
	if err := tx.QueryRow(r.Context(), `select exists(select 1 from public.tenants where id=$1)`, id).Scan(&exists); err != nil || !exists {
		writeErr(w, 404, "organization not found")
		return
	}
	// Tenant columns and overlay profile columns are updated separately.
	tenCols, tenVals := []string{}, []any{}
	profCols, profVals := []string{}, []any{}
	for k, v := range in {
		typ, ok := allowed[k]
		if !ok {
			writeErr(w, 400, "field cannot be edited: "+k)
			return
		}
		if typ == "text" {
			str, ok := v.(string)
			if !ok {
				writeErr(w, 400, k+" must be text")
				return
			}
			str = strings.TrimSpace(str)
			if k == "health" && !oneOf(str, "unknown", "healthy", "watch", "at_risk", "churn_risk") {
				writeErr(w, 400, "invalid health value")
				return
			}
			v = str
		}
		if typ == "uuid" && (v == nil || v == "") {
			v = nil
		}
		switch k {
		case "name", "country", "currency", "timezone", "location":
			tenVals = append(tenVals, v)
			tenCols = append(tenCols, fmt.Sprintf("%s=$%d", k, len(tenVals)))
		default:
			profVals = append(profVals, v)
			profCols = append(profCols, fmt.Sprintf("%s=$%d", k, len(profVals)))
		}
	}
	if len(tenCols) == 0 && len(profCols) == 0 {
		writeErr(w, 400, "no changes sent")
		return
	}
	_, _ = tx.Exec(r.Context(), `insert into organization_profiles (tenant_id) values ($1) on conflict (tenant_id) do nothing`, id)
	if len(tenCols) > 0 {
		tenVals = append(tenVals, id)
		if _, err := tx.Exec(r.Context(), fmt.Sprintf("update public.tenants set %s, updated_at=now() where id=$%d", strings.Join(tenCols, ", "), len(tenVals)), tenVals...); err != nil {
			writeErr(w, 400, "could not update organization: "+err.Error())
			return
		}
	}
	if len(profCols) > 0 {
		profVals = append(profVals, a.Staff.ID, id)
		if _, err := tx.Exec(r.Context(), fmt.Sprintf("update organization_profiles set %s, updated_by=$%d, updated_at=now() where tenant_id=$%d", strings.Join(profCols, ", "), len(profVals)-1, len(profVals)), profVals...); err != nil {
			writeErr(w, 400, "could not update organization profile: "+err.Error())
			return
		}
	}
	if err := s.logAudit(r.Context(), tx, a, "organization.update", "organizations", id, "success", map[string]any{"changes": in}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save organization")
		return
	}
	s.handleOrgDetail(w, r)
}

func oneOf(v string, opts ...string) bool {
	for _, o := range opts {
		if v == o {
			return true
		}
	}
	return false
}

func (s *Server) handleOrgStatus(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "customers.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid organization id")
		return
	}
	var in struct {
		Action string `json:"action"`
		Reason string `json:"reason"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	op := "org." + strings.ToLower(strings.TrimSpace(in.Action))
	if op != "org.suspend" && op != "org.reactivate" && op != "org.delete" {
		writeErr(w, 400, "action must be suspend, reactivate or delete")
		return
	}
	if op == "org.delete" && strings.TrimSpace(in.Reason) == "" {
		writeErr(w, 400, "a reason is required for organization deletion")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var name, status string
	if err := tx.QueryRow(r.Context(), `select name, coalesce(status,'active') from public.tenants where id=$1 for update`, id).Scan(&name, &status); err != nil {
		writeErr(w, 404, "organization not found")
		return
	}
	if op == "org.suspend" && status == "suspended" {
		writeErr(w, 409, "organization is already suspended")
		return
	}
	if op == "org.reactivate" && status == "active" {
		writeErr(w, 409, "organization is already active")
		return
	}
	payload := map[string]any{"tenant_id": id, "tenant_name": name, "reason": strings.TrimSpace(in.Reason)}
	needs := s.policyRequires(r.Context(), tx, op)
	if !needs {
		payload["actor_id"] = a.Staff.ID
		if err := s.executeOperation(r.Context(), tx, op, payload, a); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		if err := s.logAudit(r.Context(), tx, a, op, "organizations", id, "success", payload); err != nil {
			writeErr(w, 500, "could not write audit log")
			return
		}
		if err := tx.Commit(r.Context()); err != nil {
			writeErr(w, 500, "could not update organization")
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "executed": true})
		return
	}
	title := "Suspend organization: " + name
	if op == "org.reactivate" {
		title = "Reactivate organization: " + name
	} else if op == "org.delete" {
		title = "Delete organization: " + name
	}
	appr, err := s.createApprovalTx(r.Context(), tx, a, op, title, in.Reason, payload)
	if err != nil {
		writeErr(w, 500, "could not create approval request")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, op+".requested", "organizations", id, "pending", map[string]any{"approval_id": appr["id"], "reason": in.Reason}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save approval request")
		return
	}
	writeJSON(w, 202, map[string]any{"approval": appr, "executed": false})
}

func (s *Server) policyRequires(ctx context.Context, tx pgx.Tx, op string) bool {
	var req bool
	err := tx.QueryRow(ctx, `select requires_approval from approval_policies where operation_type=$1`, op).Scan(&req)
	if err != nil {
		return true
	}
	return req
}

func (s *Server) createApprovalTx(ctx context.Context, tx pgx.Tx, a *authCtx, op, title, summary string, payload map[string]any) (map[string]any, error) {
	raw, _ := json.Marshal(payload)
	items, err := queryMapsTx(ctx, tx, `with t as (insert into approvals (operation_type, title, summary, payload, requested_by) values ($1,$2,$3,$4::jsonb,$5) returning *) select to_jsonb(t) from t`, op, title, summary, string(raw), a.Staff.ID)
	if err != nil || len(items) == 0 {
		return nil, fmt.Errorf("approval insert failed: %v", err)
	}
	appr := items[0]
	s.notifyApproversTx(ctx, tx, "approval", "Approval needed: "+title, summary, "/approvals")
	return appr, nil
}

func (s *Server) executeOperation(ctx context.Context, tx pgx.Tx, op string, p map[string]any, a *authCtx) error {
	str := func(k string) string {
		if v, ok := p[k]; ok && v != nil {
			return fmt.Sprint(v)
		}
		return ""
	}
	switch op {
	case "org.suspend":
		id := str("tenant_id")
		if !isUUID(id) {
			return fmt.Errorf("invalid organization")
		}
		if _, err := tx.Exec(ctx, `update public.tenants set status='suspended', updated_at=now() where id=$1`, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update public.sessions set revoked_at=now() where revoked_at is null and tenant_id=$1`, id); err != nil {
			return err
		}
		s.securityEvent(ctx, tx, "organization_suspended", "high", a.Staff.Email, "Organization "+id+" suspended: "+str("reason"), "organization", id, "", "", a.Staff.ID)
	case "org.reactivate":
		id := str("tenant_id")
		if !isUUID(id) {
			return fmt.Errorf("invalid organization")
		}
		if _, err := tx.Exec(ctx, `update public.tenants set status='active', updated_at=now() where id=$1`, id); err != nil {
			return err
		}
		s.securityEvent(ctx, tx, "organization_reactivated", "medium", a.Staff.Email, "Organization "+id+" reactivated: "+str("reason"), "organization", id, "", "", a.Staff.ID)
	case "org.delete":
		id := str("tenant_id")
		if !isUUID(id) {
			return fmt.Errorf("invalid organization")
		}
		if _, err := tx.Exec(ctx, `delete from public.tenants where id=$1`, id); err != nil {
			return err
		}
		s.securityEvent(ctx, tx, "organization_deleted", "critical", a.Staff.Email, "Organization "+id+" deleted: "+str("reason"), "organization", id, "", "", a.Staff.ID)
	case "user.suspend":
		id := str("user_id")
		if !isUUID(id) {
			return fmt.Errorf("invalid user")
		}
		if _, err := tx.Exec(ctx, `update public.users set status='suspended', updated_at=now() where id=$1`, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update public.sessions set revoked_at=now() where user_id=$1 and revoked_at is null`, id); err != nil {
			return err
		}
		s.securityEvent(ctx, tx, "user_suspended", "high", a.Staff.Email, "User "+id+" suspended: "+str("reason"), "user", id, "", "", a.Staff.ID)
	case "user.restore":
		id := str("user_id")
		if !isUUID(id) {
			return fmt.Errorf("invalid user")
		}
		if _, err := tx.Exec(ctx, `update public.users set status='active', updated_at=now() where id=$1`, id); err != nil {
			return err
		}
	case "user.delete":
		id := str("user_id")
		if !isUUID(id) {
			return fmt.Errorf("invalid user")
		}
		if _, err := tx.Exec(ctx, `delete from public.users where id=$1`, id); err != nil {
			return err
		}
		s.securityEvent(ctx, tx, "user_deleted", "critical", a.Staff.Email, "User "+id+" deleted: "+str("reason"), "user", id, "", "", a.Staff.ID)
	case "billing.refund":
		paymentID := str("payment_id")
		amount := int64(toFloat(p["amount_cents"]))
		reason := str("reason")
		if !isUUID(paymentID) || amount <= 0 {
			return fmt.Errorf("invalid refund")
		}
		var tenantID, status string
		var paid int64
		if err := tx.QueryRow(ctx, `select tenant_id::text, status, amount_cents from payments where id=$1 for update`, paymentID).Scan(&tenantID, &status, &paid); err != nil {
			return fmt.Errorf("payment not found")
		}
		var refunded int64
		_ = tx.QueryRow(ctx, `select coalesce(sum(amount_cents),0) from refunds where payment_id=$1 and status='completed'`, paymentID).Scan(&refunded)
		if status != "succeeded" && status != "partially_refunded" {
			return fmt.Errorf("payment cannot be refunded in status %s", status)
		}
		if refunded+amount > paid {
			return fmt.Errorf("refund exceeds remaining refundable amount")
		}
		reqBy := str("requested_by")
		if reqBy == "" && a != nil {
			reqBy = a.Staff.ID
		}
		var rid string
		if err := tx.QueryRow(ctx, `insert into refunds (payment_id, tenant_id, amount_cents, reason, status, requested_by, approved_by, decided_at)
			values ($1,$2,$3,$4,'completed',nullif($5,'')::uuid,nullif($6,'')::uuid,now()) returning id::text`, paymentID, tenantID, amount, reason, reqBy, a.Staff.ID).Scan(&rid); err != nil {
			return err
		}
		newStatus := "partially_refunded"
		if refunded+amount == paid {
			newStatus = "refunded"
		}
		if _, err := tx.Exec(ctx, `update payments set status=$1, updated_at=now() where id=$2`, newStatus, paymentID); err != nil {
			return err
		}
		p["refund_id"] = rid
		p["payment_status"] = newStatus
		s.securityEvent(ctx, tx, "payment_refunded", "medium", a.Staff.Email, fmt.Sprintf("Refund %d cents on payment %s", amount, paymentID), "payment", paymentID, "", "", a.Staff.ID)
	case "invoice.void":
		id := str("invoice_id")
		if _, err := tx.Exec(ctx, `update invoices set status='void', updated_at=now() where id=$1`, id); err != nil {
			return err
		}
	case "config.restore":
		if err := s.restoreConfigTx(ctx, tx, str("version_id"), a); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported approval operation")
	}
	return nil
}

func toFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int64:
		return float64(n)
	case int:
		return float64(n)
	case json.Number:
		f, _ := n.Float64()
		return f
	}
	return 0
}

func (s *Server) handleApprovalsList(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "approvals.read") {
		return
	}
	status := r.URL.Query().Get("status")
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	args := []any{}
	where := []string{}
	arg := func(v any) string { args = append(args, v); return fmt.Sprintf("$%d", len(args)) }
	if status != "" {
		where = append(where, "a.status = "+arg(status))
	}
	if q != "" {
		where = append(where, "(a.title ilike "+arg("%"+q+"%")+" or a.operation_type ilike "+arg("%"+q+"%")+")")
	}
	clause := ""
	if len(where) > 0 {
		clause = " where " + strings.Join(where, " and ")
	}
	items, err := s.queryMaps(r.Context(), `select a.id::text as id, a.operation_type, a.title, a.summary, a.payload, a.status,
		a.requested_by::text as requested_by, coalesce(rs.name,'') as requested_by_name, coalesce(rs.email,'') as requested_by_email,
		a.decided_by::text as decided_by, coalesce(ds.name,'') as decided_by_name, a.decision_note, a.decided_at, a.executed_at, a.result, a.created_at, a.updated_at
		from approvals a left join staff rs on rs.id=a.requested_by left join staff ds on ds.id=a.decided_by`+clause+` order by a.created_at desc limit 200`, args...)
	if err != nil {
		writeErr(w, 500, "could not load approvals")
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func (s *Server) handleApprovalDecide(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "approvals.decide") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid approval id")
		return
	}
	var in struct {
		Decision string `json:"decision"`
		Note     string `json:"note"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	if in.Decision != "approve" && in.Decision != "reject" {
		writeErr(w, 400, "decision must be approve or reject")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	rows, err := queryMapsTx(r.Context(), tx, `select to_jsonb(t) from approvals t where t.id=$1 for update`, id)
	if err != nil || len(rows) == 0 {
		writeErr(w, 404, "approval request not found")
		return
	}
	appr := rows[0]
	if appr["status"] != "pending" {
		writeErr(w, 409, "approval request is already "+fmt.Sprint(appr["status"]))
		return
	}
	reqBy := ""
	if v, ok := appr["requested_by"].(string); ok {
		reqBy = v
	}
	if reqBy == a.Staff.ID {
		writeErr(w, 403, "you cannot approve or reject your own request")
		return
	}
	op, _ := appr["operation_type"].(string)
	title, _ := appr["title"].(string)
	payload := map[string]any{}
	if m, ok := appr["payload"].(map[string]any); ok {
		for k, v := range m {
			payload[k] = v
		}
	}
	if in.Decision == "reject" {
		if _, err := tx.Exec(r.Context(), `update approvals set status='rejected', decided_by=$1, decision_note=$2, decided_at=now(), updated_at=now() where id=$3`, a.Staff.ID, strings.TrimSpace(in.Note), id); err != nil {
			writeErr(w, 500, "could not reject request")
			return
		}
		if err := s.logAudit(r.Context(), tx, a, "approval.rejected", "approval", id, "success", map[string]any{"operation": op, "note": in.Note}); err != nil {
			writeErr(w, 500, "could not write audit log")
			return
		}
		if reqBy != "" {
			s.notifyStaffTx(r.Context(), tx, reqBy, "approval", "Request rejected: "+title, strings.TrimSpace(in.Note), "/approvals")
		}
		if err := tx.Commit(r.Context()); err != nil {
			writeErr(w, 500, "could not save decision")
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "status": "rejected"})
		return
	}
	payload["requested_by"] = reqBy
	if err := s.executeOperation(r.Context(), tx, op, payload, a); err != nil {
		writeErr(w, 400, "could not execute operation: "+err.Error())
		return
	}
	rawResult, _ := json.Marshal(payload)
	if _, err := tx.Exec(r.Context(), `update approvals set status='executed', decided_by=$1, decision_note=$2, decided_at=now(), executed_at=now(), result=$3::jsonb, updated_at=now() where id=$4`, a.Staff.ID, strings.TrimSpace(in.Note), string(rawResult), id); err != nil {
		writeErr(w, 500, "could not complete approval")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, "approval.approved", "approval", id, "success", map[string]any{"operation": op, "note": in.Note, "result": payload}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if reqBy != "" {
		s.notifyStaffTx(r.Context(), tx, reqBy, "approval", "Request completed: "+title, strings.TrimSpace(in.Note), "/approvals")
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not complete approval")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "status": "executed", "result": payload})
}

func (s *Server) handleUserList(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "users.read") {
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	status := r.URL.Query().Get("status")
	limit := parseInt(r.URL.Query().Get("limit"), 50, 1, 200)
	offset := parseInt(r.URL.Query().Get("offset"), 0, 0, 1000000)
	args := []any{}
	where := []string{}
	arg := func(v any) string { args = append(args, v); return fmt.Sprintf("$%d", len(args)) }
	if q != "" {
		where = append(where, "(u.name ilike "+arg("%"+q+"%")+" or u.email ilike "+arg("%"+q+"%")+")")
	}
	if status != "" {
		where = append(where, "coalesce(u.status,'active') = "+arg(status))
	}
	clause := ""
	if len(where) > 0 {
		clause = " where " + strings.Join(where, " and ")
	}
	var total int
	if err := s.db.QueryRow(r.Context(), `select count(*) from public.users u`+clause, args...).Scan(&total); err != nil {
		writeErr(w, 500, "could not load users")
		return
	}
	items, err := s.queryMaps(r.Context(), `select u.id::text as id, u.name, u.email, coalesce(u.status,'active') as status, u.email_verified_at,
		u.created_at, u.updated_at,
		(select count(*) from public.memberships m where m.user_id=u.id)::int as membership_count,
		(select count(*) from public.sessions s where s.user_id=u.id and s.revoked_at is null and s.expires_at > now())::int as active_sessions
		from public.users u`+clause+fmt.Sprintf(" order by u.created_at desc limit %s offset %s", arg(limit), arg(offset)), args...)
	if err != nil {
		writeErr(w, 500, "could not load users")
		return
	}
	writeJSON(w, 200, map[string]any{"items": items, "total": total, "limit": limit, "offset": offset})
}

func (s *Server) handleUserDetail(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "users.read") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid user id")
		return
	}
	a := staffFrom(r.Context())
	rows, err := s.queryMaps(r.Context(), `select u.id::text as id, u.name, u.email, coalesce(u.status,'active') as status, u.email_verified_at, u.created_at, u.updated_at from public.users u where u.id=$1`, id)
	if err != nil || len(rows) == 0 {
		writeErr(w, 404, "user not found")
		return
	}
	memberships, _ := s.queryMaps(r.Context(), `select m.id::text, m.tenant_id::text, t.name as organization_name, t.slug as organization_slug, coalesce(t.status,'active') as organization_status, m.role, m.status, m.created_at
		from public.memberships m join public.tenants t on t.id=m.tenant_id where m.user_id=$1 order by m.created_at`, id)
	sessions, _ := s.queryMaps(r.Context(), `select id, expires_at, revoked_at, created_at, last_seen_at from public.sessions where user_id=$1 order by created_at desc limit 30`, id)
	// Redacted auth tokens are not returned. Security events are matched by email.
	email, _ := rows[0]["email"].(string)
	events, _ := s.queryMaps(r.Context(), `select id, kind, severity, actor_email, detail, ip, created_at from security_events where actor_email=$1 order by created_at desc limit 50`, email)
	tickets, _ := s.queryMaps(r.Context(), `select id, number, subject, status, priority, created_at from tickets where lower(requester_email)=lower($1) order by created_at desc limit 50`, email)
	s.logDataAccess(r.Context(), a, "user", id, "view", "Customer user administration detail view")
	writeJSON(w, 200, map[string]any{"user": rows[0], "memberships": memberships, "sessions": sessions, "security_events": events, "tickets": tickets})
}

func (s *Server) handleUserUpdate(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "users.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid user id")
		return
	}
	var in map[string]any
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	cols, vals := []string{}, []any{}
	for _, k := range []string{"name", "email"} {
		if v, ok := in[k]; ok {
			str, ok := v.(string)
			if !ok || strings.TrimSpace(str) == "" {
				writeErr(w, 400, k+" must be non-empty text")
				return
			}
			vals = append(vals, strings.TrimSpace(str))
			cols = append(cols, fmt.Sprintf("%s=$%d", k, len(vals)))
		}
	}
	if v, ok := in["email_verified"]; ok {
		if b, ok := v.(bool); ok {
			vals = append(vals, b)
			cols = append(cols, fmt.Sprintf("email_verified_at = case when $%d then now() else null end", len(vals)))
		}
	}
	if len(cols) == 0 {
		writeErr(w, 400, "no changes sent")
		return
	}
	vals = append(vals, id)
	res, err := tx.Exec(r.Context(), fmt.Sprintf("update public.users set %s, updated_at=now() where id=$%d", strings.Join(cols, ", "), len(vals)), vals...)
	if err != nil {
		if isUniqueErr(err) {
			writeErr(w, 409, "email is already used by another user")
			return
		}
		writeErr(w, 400, "could not update user")
		return
	}
	if res.RowsAffected() == 0 {
		writeErr(w, 404, "user not found")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, "user.update", "user", id, "success", map[string]any{"changes": in}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save user")
		return
	}
	s.handleUserDetail(w, r)
}

func (s *Server) handleUserStatus(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "users.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid user id")
		return
	}
	var in struct {
		Action string `json:"action"`
		Reason string `json:"reason"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	op := "user." + strings.ToLower(strings.TrimSpace(in.Action))
	if op != "user.suspend" && op != "user.restore" && op != "user.delete" {
		writeErr(w, 400, "action must be suspend, restore or delete")
		return
	}
	if op == "user.delete" && strings.TrimSpace(in.Reason) == "" {
		writeErr(w, 400, "a reason is required for account deletion")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var name, email, status string
	if err := tx.QueryRow(r.Context(), `select name, email, coalesce(status,'active') from public.users where id=$1 for update`, id).Scan(&name, &email, &status); err != nil {
		writeErr(w, 404, "user not found")
		return
	}
	payload := map[string]any{"user_id": id, "user_email": email, "reason": strings.TrimSpace(in.Reason)}
	if !s.policyRequires(r.Context(), tx, op) {
		if err := s.executeOperation(r.Context(), tx, op, payload, a); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		if err := s.logAudit(r.Context(), tx, a, op, "user", id, "success", payload); err != nil {
			writeErr(w, 500, "could not write audit log")
			return
		}
		if err := tx.Commit(r.Context()); err != nil {
			writeErr(w, 500, "could not update user")
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "executed": true})
		return
	}
	title := "Suspend user: " + email
	if op == "user.restore" {
		title = "Restore user: " + email
	} else if op == "user.delete" {
		title = "Delete user: " + email
	}
	appr, err := s.createApprovalTx(r.Context(), tx, a, op, title, in.Reason, payload)
	if err != nil {
		writeErr(w, 500, "could not create approval request")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, op+".requested", "user", id, "pending", map[string]any{"approval_id": appr["id"], "reason": in.Reason}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save approval request")
		return
	}
	writeJSON(w, 202, map[string]any{"approval": appr, "executed": false})
}

func (s *Server) handleUserRevokeSessions(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "users.sessions.revoke") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid user id")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var email string
	if err := tx.QueryRow(r.Context(), `select email from public.users where id=$1`, id).Scan(&email); err != nil {
		writeErr(w, 404, "user not found")
		return
	}
	res, err := tx.Exec(r.Context(), `update public.sessions set revoked_at=now() where user_id=$1 and revoked_at is null`, id)
	if err != nil {
		writeErr(w, 500, "could not revoke sessions")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, "user.sessions.revoke", "user", id, "success", map[string]any{"email": email, "revoked": res.RowsAffected()}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	s.securityEvent(r.Context(), tx, "user_sessions_revoked", "medium", a.Staff.Email, fmt.Sprintf("Revoked %d sessions for %s", res.RowsAffected(), email), "user", id, ipOf(r), r.UserAgent(), a.Staff.ID)
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not revoke sessions")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "revoked": res.RowsAffected()})
}

func formatTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }
