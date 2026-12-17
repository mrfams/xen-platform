package xenadmin

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

func planPeriodEnd(start time.Time, interval string) time.Time {
	if interval == "year" {
		return start.AddDate(1, 0, 0)
	}
	return start.AddDate(0, 1, 0)
}

func (s *Server) handleSubscriptionCreate(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "billing.manage") {
		return
	}
	var in struct {
		TenantID string `json:"tenant_id"`
		PlanID   string `json:"plan_id"`
		Status   string `json:"status"`
		Quantity int    `json:"quantity"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	if !isUUID(in.TenantID) || !isUUID(in.PlanID) {
		writeErr(w, 400, "organization and plan are required")
		return
	}
	if in.Quantity <= 0 {
		in.Quantity = 1
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var planName, interval string
	var price int64
	var trialDays int
	if err := tx.QueryRow(r.Context(), `select name, billing_interval, price_cents, trial_days from plans where id=$1`, in.PlanID).Scan(&planName, &interval, &price, &trialDays); err != nil {
		writeErr(w, 404, "plan not found")
		return
	}
	var tenantName string
	if err := tx.QueryRow(r.Context(), `select name from public.tenants where id=$1`, in.TenantID).Scan(&tenantName); err != nil {
		writeErr(w, 404, "organization not found")
		return
	}
	now := time.Now().UTC()
	status := strings.ToLower(strings.TrimSpace(in.Status))
	if status == "" {
		if trialDays > 0 {
			status = "trialing"
		} else {
			status = "active"
		}
	}
	if !oneOf(status, "trialing", "active", "past_due", "paused") {
		writeErr(w, 400, "invalid subscription status")
		return
	}
	var trialEnds any
	periodStart := now
	if status == "trialing" {
		te := now.AddDate(0, 0, trialDays)
		if trialDays <= 0 {
			te = now.AddDate(0, 0, 14)
		}
		trialEnds = te
		periodStart = te
	}
	periodEnd := planPeriodEnd(periodStart, interval)
	items, err := queryMapsTx(r.Context(), tx, `with t as (
		insert into subscriptions (tenant_id, plan_id, status, quantity, trial_ends_at, current_period_start, current_period_end, created_by)
		values ($1,$2,$3,$4,$5,$6,$7,$8) returning *) select to_jsonb(t) from t`, in.TenantID, in.PlanID, status, in.Quantity, trialEnds, periodStart, periodEnd, a.Staff.ID)
	if err != nil || len(items) == 0 {
		writeErr(w, 500, "could not create subscription")
		return
	}
	sub := items[0]
	subID := fmt.Sprint(sub["id"])
	amount := price * int64(in.Quantity)
	if status == "trialing" {
		amount = 0
	}
	_, _ = tx.Exec(r.Context(), `insert into subscription_events (subscription_id, kind, to_plan_id, amount_cents, note, actor_id) values ($1,'created',$2,$3,$4,$5)`, subID, in.PlanID, amount, "Subscription created for "+tenantName, a.Staff.ID)
	if status == "trialing" {
		// Create an open invoice when the trial ends only; no fake charge now.
	}
	if err := s.logAudit(r.Context(), tx, a, "subscription.create", "subscription", subID, "success", map[string]any{"tenant_id": in.TenantID, "plan_id": in.PlanID, "status": status}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save subscription")
		return
	}
	writeJSON(w, 201, sub)
}

func (s *Server) loadSubscription(w http.ResponseWriter, r *http.Request, id string) (tenantID, planID, status, interval string, ok bool) {
	if !isUUID(id) {
		writeErr(w, 400, "invalid subscription id")
		return
	}
	err := s.db.QueryRow(r.Context(), `select s.tenant_id::text, s.plan_id::text, s.status, p.billing_interval from subscriptions s join plans p on p.id=s.plan_id where s.id=$1`, id).Scan(&tenantID, &planID, &status, &interval)
	if err != nil {
		writeErr(w, 404, "subscription not found")
		return "", "", "", "", false
	}
	return tenantID, planID, status, interval, true
}

func (s *Server) handleSubscriptionChangePlan(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "billing.manage") {
		return
	}
	id := r.PathValue("id")
	var in struct {
		PlanID string `json:"plan_id"`
		Note   string `json:"note"`
	}
	if err := decode(r, &in); err != nil || !isUUID(in.PlanID) {
		writeErr(w, 400, "valid plan_id is required")
		return
	}
	_, oldPlan, status, _, ok := s.loadSubscription(w, r, id)
	if !ok {
		return
	}
	if status == "cancelled" {
		writeErr(w, 409, "cancelled subscriptions cannot change plan")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var amount int64
	var interval string
	if err := tx.QueryRow(r.Context(), `select price_cents, billing_interval from plans where id=$1`, in.PlanID).Scan(&amount, &interval); err != nil {
		writeErr(w, 404, "plan not found")
		return
	}
	if _, err := tx.Exec(r.Context(), `update subscriptions set plan_id=$1, updated_at=now() where id=$2`, in.PlanID, id); err != nil {
		writeErr(w, 500, "could not change plan")
		return
	}
	_, _ = tx.Exec(r.Context(), `insert into subscription_events (subscription_id, kind, from_plan_id, to_plan_id, amount_cents, note, actor_id) values ($1,'plan_changed',$2,$3,$4,$5,$6)`, id, oldPlan, in.PlanID, amount, in.Note, a.Staff.ID)
	if err := s.logAudit(r.Context(), tx, a, "subscription.change_plan", "subscription", id, "success", map[string]any{"from": oldPlan, "to": in.PlanID, "note": in.Note}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save subscription")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleSubscriptionCancel(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "billing.manage") {
		return
	}
	id := r.PathValue("id")
	var in struct {
		Reason string `json:"reason"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	_, _, status, _, ok := s.loadSubscription(w, r, id)
	if !ok {
		return
	}
	if status == "cancelled" {
		writeErr(w, 409, "subscription is already cancelled")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	if _, err := tx.Exec(r.Context(), `update subscriptions set status='cancelled', cancelled_at=now(), cancel_reason=$1, updated_at=now() where id=$2`, strings.TrimSpace(in.Reason), id); err != nil {
		writeErr(w, 500, "could not cancel subscription")
		return
	}
	_, _ = tx.Exec(r.Context(), `insert into subscription_events (subscription_id, kind, note, actor_id) values ($1,'cancelled',$2,$3)`, id, in.Reason, a.Staff.ID)
	if err := s.logAudit(r.Context(), tx, a, "subscription.cancel", "subscription", id, "success", map[string]any{"reason": in.Reason}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not cancel subscription")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleSubscriptionRenew(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "billing.manage") {
		return
	}
	id := r.PathValue("id")
	_, planID, status, interval, ok := s.loadSubscription(w, r, id)
	if !ok {
		return
	}
	if status == "cancelled" {
		writeErr(w, 409, "cancelled subscriptions cannot be renewed")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var curEnd *time.Time
	if err := tx.QueryRow(r.Context(), `select current_period_end from subscriptions where id=$1`, id).Scan(&curEnd); err != nil {
		writeErr(w, 404, "subscription not found")
		return
	}
	base := time.Now().UTC()
	if curEnd != nil && curEnd.After(base) {
		base = *curEnd
	}
	next := planPeriodEnd(base, interval)
	var amount int64
	_ = tx.QueryRow(r.Context(), `select price_cents from plans where id=$1`, planID).Scan(&amount)
	if _, err := tx.Exec(r.Context(), `update subscriptions set status='active', current_period_start=$1, current_period_end=$2, updated_at=now() where id=$3`, base, next, id); err != nil {
		writeErr(w, 500, "could not renew subscription")
		return
	}
	_, _ = tx.Exec(r.Context(), `insert into subscription_events (subscription_id, kind, amount_cents, note, actor_id) values ($1,'renewed',$2,$3,$4)`, id, amount, "Period renewed", a.Staff.ID)
	if err := s.logAudit(r.Context(), tx, a, "subscription.renew", "subscription", id, "success", map[string]any{"period_end": next}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not renew subscription")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "current_period_end": next})
}

func (s *Server) handleInvoicePayment(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "billing.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid invoice id")
		return
	}
	var in struct {
		AmountCents int64  `json:"amount_cents"`
		Method      string `json:"method"`
		Reference   string `json:"reference"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	if in.AmountCents <= 0 {
		writeErr(w, 400, "amount_cents must be greater than zero")
		return
	}
	if in.Method == "" {
		in.Method = "bank"
	}
	if !oneOf(in.Method, "card", "bank", "cash", "credit") {
		writeErr(w, 400, "invalid payment method")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var tenantID, status, currency string
	var total, paid int64
	if err := tx.QueryRow(r.Context(), `select tenant_id::text, status, currency, total_cents, amount_paid_cents from invoices where id=$1 for update`, id).Scan(&tenantID, &status, &currency, &total, &paid); err != nil {
		writeErr(w, 404, "invoice not found")
		return
	}
	if status == "void" || status == "paid" {
		writeErr(w, 409, "invoice is "+status)
		return
	}
	if paid+in.AmountCents > total {
		writeErr(w, 400, "payment would exceed the invoice total")
		return
	}
	items, err := queryMapsTx(r.Context(), tx, `with t as (
		insert into payments (invoice_id, tenant_id, amount_cents, currency, method, provider_ref, status, paid_at, created_by)
		values ($1,$2,$3,$4,$5,$6,'succeeded',now(),$7) returning *) select to_jsonb(t) from t`, id, tenantID, in.AmountCents, currency, in.Method, in.Reference, a.Staff.ID)
	if err != nil || len(items) == 0 {
		writeErr(w, 500, "could not record payment")
		return
	}
	newPaid := paid + in.AmountCents
	newStatus := "open"
	if newPaid >= total {
		newStatus = "paid"
	}
	if _, err := tx.Exec(r.Context(), `update invoices set amount_paid_cents=$1, status=$2, updated_at=now() where id=$3`, newPaid, newStatus, id); err != nil {
		writeErr(w, 500, "could not update invoice")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, "invoice.payment", "invoice", id, "success", map[string]any{"payment": items[0], "invoice_status": newStatus}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save payment")
		return
	}
	writeJSON(w, 201, map[string]any{"payment": items[0], "invoice_status": newStatus, "amount_paid_cents": newPaid})
}

func (s *Server) handleRefundRequest(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "billing.refund") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid payment id")
		return
	}
	var in struct {
		AmountCents int64  `json:"amount_cents"`
		Reason      string `json:"reason"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	if in.AmountCents <= 0 {
		writeErr(w, 400, "amount_cents must be greater than zero")
		return
	}
	if strings.TrimSpace(in.Reason) == "" {
		writeErr(w, 400, "reason is required")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var status, ref string
	var paid int64
	if err := tx.QueryRow(r.Context(), `select status, reference, amount_cents from payments where id=$1 for update`, id).Scan(&status, &ref, &paid); err != nil {
		writeErr(w, 404, "payment not found")
		return
	}
	var refunded int64
	_ = tx.QueryRow(r.Context(), `select coalesce(sum(amount_cents),0) from refunds where payment_id=$1 and status='completed'`, id).Scan(&refunded)
	if status != "succeeded" && status != "partially_refunded" {
		writeErr(w, 409, "payment cannot be refunded in status "+status)
		return
	}
	if in.AmountCents > paid-refunded {
		writeErr(w, 400, "refund exceeds remaining refundable amount")
		return
	}
	payload := map[string]any{"payment_id": id, "payment_reference": ref, "amount_cents": in.AmountCents, "reason": strings.TrimSpace(in.Reason), "requested_by": a.Staff.ID}
	title := fmt.Sprintf("Refund %s on payment %s", money(in.AmountCents), ref)
	appr, err := s.createApprovalTx(r.Context(), tx, a, "billing.refund", title, in.Reason, payload)
	if err != nil {
		writeErr(w, 500, "could not create approval request")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, "billing.refund.requested", "payment", id, "pending", map[string]any{"approval_id": appr["id"], "amount_cents": in.AmountCents, "reason": in.Reason}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save approval request")
		return
	}
	writeJSON(w, 202, map[string]any{"approval": appr})
}

func money(cents int64) string { return fmt.Sprintf("%.2f", float64(cents)/100) }

func (s *Server) handleExpenseDecide(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "finance.approve") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid expense id")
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
	if !oneOf(in.Decision, "approve", "reject", "paid") {
		writeErr(w, 400, "decision must be approve, reject or paid")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var status, createdBy, title string
	if err := tx.QueryRow(r.Context(), `select status, coalesce(created_by::text,''), title from expenses where id=$1 for update`, id).Scan(&status, &createdBy, &title); err != nil {
		writeErr(w, 404, "expense not found")
		return
	}
	if createdBy == a.Staff.ID {
		writeErr(w, 403, "you cannot approve your own expense")
		return
	}
	switch in.Decision {
	case "approve":
		if status != "pending" {
			writeErr(w, 409, "only pending expenses can be approved")
			return
		}
		_, err = tx.Exec(r.Context(), `update expenses set status='approved', approved_by=$1, approved_at=now(), updated_at=now() where id=$2`, a.Staff.ID, id)
	case "reject":
		if status != "pending" {
			writeErr(w, 409, "only pending expenses can be rejected")
			return
		}
		_, err = tx.Exec(r.Context(), `update expenses set status='rejected', approved_by=$1, approved_at=now(), updated_at=now() where id=$2`, a.Staff.ID, id)
	case "paid":
		if status != "approved" {
			writeErr(w, 409, "only approved expenses can be marked paid")
			return
		}
		_, err = tx.Exec(r.Context(), `update expenses set status='paid', paid_at=now(), updated_at=now() where id=$1`, id)
	}
	if err != nil {
		writeErr(w, 500, "could not update expense")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, "expense."+in.Decision, "expense", id, "success", map[string]any{"title": title, "note": in.Note}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if createdBy != "" {
		s.notifyStaffTx(r.Context(), tx, createdBy, "finance", "Expense "+in.Decision+": "+title, in.Note, "/finance")
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save expense")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "status": in.Decision})
}
