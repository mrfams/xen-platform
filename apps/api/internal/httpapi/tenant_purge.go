package httpapi

import (
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/httpx"
)

// Manual purge of a closed company. It is never automatic:
//  1. After the 30-day restore window, an owner asks for the purge with a
//     reason. GET/POST /v1/organizations/{id}/purge
//  2. A different owner approves. POST /v1/organizations/{id}/purge/{req}/approve
//  3. The company row is deleted (child rows cascade) and a row stays in
//     tenant_purge_log for the record.
// Both steps work without an active organization, like restore.

const purgeConfirm = "PURGE"

func (s *Server) tenantPurge(mux *http.ServeMux) {
	// Status: is the company closed and past its restore window, and which
	// purge requests exist?
	mux.HandleFunc("GET /v1/organizations/{id}/purge", func(w http.ResponseWriter, r *http.Request) {
		tid := r.PathValue("id")
		uid := httpx.UserID(r.Context())
		if tid == "" || uid == "" {
			httpx.WriteError(w, httpx.Unauthorized("please sign in again"))
			return
		}
		ctx := r.Context()
		out := map[string]any{"eligible": false, "requests": []map[string]any{}}
		var role string
		if err := s.Store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
			if err := tx.QueryRow(ctx, `select m.role from memberships m where m.tenant_id=$1 and m.user_id=$2 and m.status='active'`, tid, uid).Scan(&role); err != nil {
				return httpx.NotFound("company not found for your account")
			}
			var status string
			var deletedAt *time.Time
			if err := tx.QueryRow(ctx, `select status, deleted_at from tenants where id=$1`, tid).Scan(&status, &deletedAt); err != nil {
				return httpx.NotFound("company not found")
			}
			eligible := status == "deleted" && deletedAt != nil && time.Now().After(deletedAt.Add(tenantRestoreWindow))
			out["eligible"] = eligible
			out["status"] = status
			if deletedAt != nil {
				out["purge_due_at"] = deletedAt.Add(tenantRestoreWindow).UTC().Format(time.RFC3339)
			}
			rows, err := tx.Query(ctx, `select id::text, status, reason, coalesce(requested_by::text,''), created_at::text from tenant_purge_requests where tenant_id=$1 order by created_at desc`, tid)
			if err != nil {
				return err
			}
			defer rows.Close()
			reqs := []map[string]any{}
			for rows.Next() {
				var id, st, reason, by, created string
				if err := rows.Scan(&id, &st, &reason, &by, &created); err != nil {
					return err
				}
				reqs = append(reqs, map[string]any{"id": id, "status": st, "reason": reason, "requested_by": by, "created_at": created, "requested_by_me": by == uid})
			}
			out["requests"] = reqs
			return rows.Err()
		}); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out["is_owner"] = role == "owner"
		httpx.WriteJSON(w, 200, out)
	})

	// Step 1: ask for the purge.
	mux.HandleFunc("POST /v1/organizations/{id}/purge", func(w http.ResponseWriter, r *http.Request) {
		tid := r.PathValue("id")
		uid := httpx.UserID(r.Context())
		if tid == "" || uid == "" {
			httpx.WriteError(w, httpx.Unauthorized("please sign in again"))
			return
		}
		var in struct {
			Confirm string `json:"confirm"`
			Reason  string `json:"reason"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if in.Confirm != purgeConfirm {
			httpx.WriteError(w, httpx.BadRequest(fmt.Sprintf("send {\"confirm\":\"%s\"} to ask for the purge", purgeConfirm)))
			return
		}
		reason := in.Reason
		if len(reason) > 500 {
			reason = reason[:500]
		}
		ctx := r.Context()
		var reqID string
		err := s.Store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
			var role string
			if err := tx.QueryRow(ctx, `select m.role from memberships m where m.tenant_id=$1 and m.user_id=$2 and m.status='active'`, tid, uid).Scan(&role); err != nil {
				return httpx.NotFound("company not found for your account")
			}
			if role != "owner" {
				return httpx.Forbidden("only an owner can ask for the purge")
			}
			var status string
			var deletedAt *time.Time
			if err := tx.QueryRow(ctx, `select status, deleted_at from tenants where id=$1`, tid).Scan(&status, &deletedAt); err != nil {
				return httpx.NotFound("company not found")
			}
			if status != "deleted" || deletedAt == nil {
				return httpx.Conflict("close the company first. Open companies cannot be purged.")
			}
			if time.Now().Before(deletedAt.Add(tenantRestoreWindow)) {
				return httpx.Conflict("the 30-day restore window has not ended yet")
			}
			var pending int
			if err := tx.QueryRow(ctx, `select count(*) from tenant_purge_requests where tenant_id=$1 and status='pending'`, tid).Scan(&pending); err != nil {
				return err
			}
			if pending > 0 {
				return httpx.Conflict("a purge request is already waiting for another owner")
			}
			return tx.QueryRow(ctx, `insert into tenant_purge_requests (tenant_id, requested_by, reason) values ($1,$2,$3) returning id::text`, tid, uid, reason).Scan(&reqID)
		})
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]any{"request_id": reqID, "status": "pending", "note": "A different owner of this company must approve the purge."})
	})

	// Step 2: a different owner approves and the purge runs.
	mux.HandleFunc("POST /v1/organizations/{id}/purge/{req}/approve", func(w http.ResponseWriter, r *http.Request) {
		tid := r.PathValue("id")
		reqID := r.PathValue("req")
		uid := httpx.UserID(r.Context())
		if tid == "" || uid == "" {
			httpx.WriteError(w, httpx.Unauthorized("please sign in again"))
			return
		}
		ctx := r.Context()
		var slug, name, reason, requestedBy string
		var requestedAt time.Time
		err := s.Store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
			var role string
			if err := tx.QueryRow(ctx, `select m.role from memberships m where m.tenant_id=$1 and m.user_id=$2 and m.status='active'`, tid, uid).Scan(&role); err != nil {
				return httpx.NotFound("company not found for your account")
			}
			if role != "owner" {
				return httpx.Forbidden("only an owner can approve the purge")
			}
			var status string
			var deletedAt *time.Time
			if err := tx.QueryRow(ctx, `select status, slug, name, deleted_at from tenants where id=$1`, tid).Scan(&status, &slug, &name, &deletedAt); err != nil {
				return httpx.NotFound("company not found")
			}
			if status != "deleted" || deletedAt == nil || time.Now().Before(deletedAt.Add(tenantRestoreWindow)) {
				return httpx.Conflict("the company is not eligible for purge")
			}
			var st, by string
			if err := tx.QueryRow(ctx, `select status, coalesce(requested_by::text,''), reason, created_at from tenant_purge_requests where id=$1 and tenant_id=$2`, reqID, tid).
				Scan(&st, &by, &reason, &requestedAt); err != nil {
				if err == pgx.ErrNoRows {
					return httpx.NotFound("purge request not found")
				}
				return err
			}
			if st != "pending" {
				return httpx.Conflict("this purge request is not pending")
			}
			if by == uid {
				return httpx.Forbidden("a second owner must approve the purge. The person who asked cannot approve.")
			}
			requestedBy = by
			return nil
		})
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		// Record the log row before the hard delete removes the company.
		if _, err := s.Store.Pool.Exec(ctx, `
			insert into tenant_purge_log (tenant_id, slug, name, reason, requested_by, approved_by, requested_at)
			values ($1,$2,$3,$4,nullif($5,'')::uuid,$6,$7)`,
			tid, slug, name, reason, requestedBy, uid, requestedAt); err != nil {
			httpx.WriteError(w, httpx.Internal("purge log could not be written"))
			return
		}
		// Hard delete: child rows go by foreign-key cascade. Runs on the pool
		// because the company no longer has request context.
		tag, err := s.Store.Pool.Exec(ctx, `delete from tenants where id=$1 and status='deleted'`, tid)
		if err != nil {
			httpx.WriteError(w, httpx.Internal("purge failed"))
			return
		}
		if tag.RowsAffected() == 0 {
			httpx.WriteError(w, httpx.NotFound("company not found"))
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"purged": true, "tenant_id": tid})
	})
}
