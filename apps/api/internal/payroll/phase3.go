package payroll

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
	"flow/api/internal/outbox"
)

// Phase 3 trust alerts. Every alert is one outbox email row, queued in the
// same transaction as the change that caused it. Nothing is sent here;
// the outbox worker sends it when a mail key is set, and delivery stays
// once-only through the idempotency key (tenant_id, idempotency_key).

// emailApprovers queues one alert email to each person who may approve pay
// (owner, admin, manager). The preparer is skipped, so a person never gets
// an alert for their own run. It reads the approver list and queues the
// emails in a SEPARATE transaction (post-commit helper): piggybacking an
// insert on the caller's transaction while rows are open breaks pgx
// ("commit unexpectedly resulted in rollback").
func (s *Service) emailApprovers(ctx context.Context, tenantID, subject, body, idemBase string) {
	best := func() {
		_ = s.tenant(ctx, func(tx pgx.Tx) error {
			rows, err := tx.Query(ctx, `
				select distinct u.email
				from memberships m join users u on u.id = m.user_id
				where m.tenant_id=$1 and m.role in ('owner','admin','manager')
				  and u.email <> '' and u.id::text <> $2`, tenantID, httpx.UserID(ctx))
			if err != nil {
				return err
			}
			defer rows.Close()
			var emails []string
			for rows.Next() {
				var e string
				if err := rows.Scan(&e); err == nil && e != "" {
					emails = append(emails, e)
				}
			}
			qerr := rows.Err()
			rows.Close()
			if qerr != nil {
				return qerr
			}
			for _, e := range emails {
				if err := outbox.Enqueue(ctx, tx, tenantID, "email", map[string]any{
					"to": e, "subject": subject, "body": body,
				}, idemBase+":"+e); err != nil {
					return err
				}
			}
			return nil
		})
	}
	best()
}

// alertApprovalNeeded queues the "pay run waiting for approval" alert.
// Call AFTER Calculate's transaction has committed.
func (s *Service) alertApprovalNeeded(ctx context.Context, tenantID, runID, label string) {
	subject := "Pay run waiting for approval"
	body := fmt.Sprintf("A pay run is calculated and waiting for approval.\n\nRun: %s (%s)\n\nOpen Flow to review and approve it. The assistant cannot approve pay; a person must.", label, runID)
	s.emailApprovers(ctx, tenantID, subject, body, "payrun-approval:"+runID)
}

// alertPaymentFailures queues one alert per failed payment line, sent to
// the approvers. Best-effort: a failed alert must never break the file.
func (s *Service) alertPaymentFailures(ctx context.Context, runID string, failed []PaymentFailure) {
	if len(failed) == 0 {
		return
	}
	tenantID := httpx.TenantID(ctx)
	for _, f := range failed {
		body := fmt.Sprintf("One pay line could not be paid.\n\nRun: %s\nEmployee: %s\nAmount cents: %d\nReason: %s\n\nFix the record, then rebuild the payment file.", runID, f.Name, f.AmountCents, f.Reason)
		s.emailApprovers(ctx, tenantID, "A pay line could not be paid", body, "payfail:"+runID+":"+f.EmployeeID)
	}
}

// AuditLogView is one customer-visible audit row: who did what, when, and
// the old and new values. Tenant scoped by SQL and by row-level security.
type AuditLogView struct {
	ID         int64           `json:"id"`
	ActorType  string          `json:"actor_type"`
	ActorID    string          `json:"actor_id"`
	ActorEmail string          `json:"actor_email"`
	Action     string          `json:"action"`
	EntityType string          `json:"entity_type"`
	EntityID   string          `json:"entity_id"`
	Before     any             `json:"before"`
	After      any             `json:"after"`
	RequestID  string          `json:"request_id"`
	CreatedAt  string          `json:"created_at"`
}

// ListAuditLog returns paginated audit rows for this tenant, newest first.
// Any tenant member may read it; other tenants' rows never appear.
func (s *Service) ListAuditLog(ctx context.Context, limit, offset int) ([]AuditLogView, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	tenantID := httpx.TenantID(ctx)
	out := []AuditLogView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select a.id, a.actor_type, coalesce(a.actor_id::text,''),
			       coalesce(u.email,''), a.action, a.entity_type,
			       coalesce(a.entity_id,''), a.before, a.after,
			       coalesce(a.request_id,''), a.created_at::text
			from audit_log a
			left join users u on u.id = a.actor_id
			where a.tenant_id=$1
			order by a.created_at desc, a.id desc
			limit $2 offset $3`, tenantID, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v AuditLogView
			var before, after []byte
			if err := rows.Scan(&v.ID, &v.ActorType, &v.ActorID, &v.ActorEmail, &v.Action,
				&v.EntityType, &v.EntityID, &before, &after, &v.RequestID, &v.CreatedAt); err != nil {
				return err
			}
			if len(before) > 0 {
				v.Before = rawJSON(before)
			}
			if len(after) > 0 {
				v.After = rawJSON(after)
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

func rawJSON(b []byte) any {
	s := strings.TrimSpace(string(b))
	if s == "" {
		return nil
	}
	return jsonRaw(s)
}

// jsonRaw keeps the stored JSON as-is in the response.
type jsonRaw string

func (j jsonRaw) MarshalJSON() ([]byte, error) { return []byte(string(j)), nil }

// WriteAuditProbe is used by tests to confirm audit writes land in the
// same transaction. Production code calls audit.Write directly.
func WriteAuditProbe(ctx context.Context, tx pgx.Tx, tenantID, action string) error {
	return audit.Write(ctx, tx, tenantID, action, "probe", tenantID, nil, map[string]any{"probe": true})
}
