package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// Tenant lifecycle: pause (suspend), close (soft delete), restore within 30
// days, and a small view the app shows to its people.
//
// A paused or closed company keeps its rows. Sign-in and every tenant route
// stop working because the active membership query only matches active
// companies. Sessions are not revoked, so an owner can still reach
// POST /v1/organizations/{id}/restore with the session they already have.
const tenantRestoreWindow = 30 * 24 * time.Hour

// tenantAs runs a transaction as one company, even when the request has no
// active organization (a paused or closed company).
func (s *Server) tenantAs(ctx context.Context, tid string, fn func(pgx.Tx) error) error {
	return s.Store.WithTenant(ctx, tid, httpx.UserID(ctx), fn)
}

func (s *Server) offboard(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/tenant/lifecycle", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.tenantLifecycle(r.Context(), httpx.TenantID(r.Context()))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("POST /v1/tenant/suspend", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "owner"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		tid := httpx.TenantID(r.Context())
		if err := s.setTenantStatus(r.Context(), tid, "suspended"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.tenantLifecycle(r.Context(), tid)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	mux.HandleFunc("DELETE /v1/tenant", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "owner"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Confirm string `json:"confirm"`
		}
		_ = httpx.DecodeJSON(r, &in)
		if in.Confirm != "DELETE" {
			httpx.WriteError(w, httpx.BadRequest("send {\"confirm\":\"DELETE\"} to confirm"))
			return
		}
		tid := httpx.TenantID(r.Context())
		if err := s.setTenantStatus(r.Context(), tid, "deleted"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.tenantLifecycle(r.Context(), tid)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// Restore works without an active organization, because a paused or
	// closed company gives the caller no active tenant. The caller must be an
	// active owner of that exact company.
	mux.HandleFunc("POST /v1/organizations/{id}/restore", func(w http.ResponseWriter, r *http.Request) {
		tid := r.PathValue("id")
		uid := httpx.UserID(r.Context())
		if uid == "" || tid == "" {
			httpx.WriteError(w, httpx.Unauthorized("please sign in again"))
			return
		}
		var status string
		err := s.tenantAs(r.Context(), tid, func(tx pgx.Tx) error {
			var role string
			if err := tx.QueryRow(r.Context(),
				`select m.role from memberships m where m.tenant_id=$1 and m.user_id=$2 and m.status='active'`,
				tid, uid).Scan(&role); err != nil {
				return httpx.NotFound("company not found for your account")
			}
			if role != "owner" {
				return httpx.Forbidden("only an owner can restore this company")
			}
			return tx.QueryRow(r.Context(), `select status from tenants where id=$1`, tid).Scan(&status)
		})
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		if status == "active" {
			httpx.WriteJSON(w, 200, map[string]any{"status": "active", "changed": false})
			return
		}
		if err := s.setTenantStatus(r.Context(), tid, "active"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"status": "active", "changed": true})
	})
}

// tenantLifecycle reports the company state and, after deletion, the last day
// an owner can restore it.
func (s *Server) tenantLifecycle(ctx context.Context, tid string) (map[string]any, error) {
	out := map[string]any{
		"status":         "active",
		"changed_at":     "",
		"deleted_at":     nil,
		"restore_until":  nil,
		"can_restore":    false,
		"purge_due_at":   nil,
		"restore_window": "30 days",
	}
	if tid == "" {
		return out, nil
	}
	err := s.tenantAs(ctx, tid, func(tx pgx.Tx) error {
		var status string
		var changedAt time.Time
		var deletedAt *time.Time
		if err := tx.QueryRow(ctx,
			`select status, status_changed_at, deleted_at from tenants where id=$1`, tid).
			Scan(&status, &changedAt, &deletedAt); err != nil {
			return err
		}
		out["status"] = status
		out["changed_at"] = changedAt.UTC().Format(time.RFC3339)
		if deletedAt != nil {
			until := deletedAt.Add(tenantRestoreWindow)
			out["deleted_at"] = deletedAt.UTC().Format(time.RFC3339)
			out["restore_until"] = until.UTC().Format(time.RFC3339)
			out["purge_due_at"] = until.UTC().Format(time.RFC3339)
			out["can_restore"] = time.Now().Before(until)
		}
		return nil
	})
	return out, err
}

// setTenantStatus writes the new state, who changed it, and an audit row. A
// delete also records the time, which starts the restore window.
func (s *Server) setTenantStatus(ctx context.Context, tid, status string) error {
	// Run through the tenant transaction so RLS applies.
	return s.tenantAs(ctx, tid, func(tx pgx.Tx) error {
		var before string
		var beforeDeleted *time.Time
		if err := tx.QueryRow(ctx, `select status, deleted_at from tenants where id=$1`, tid).Scan(&before, &beforeDeleted); err != nil {
			return httpx.NotFound("company not found")
		}
		if before == status {
			return nil
		}
		uid := httpx.UserID(ctx)
		_, err := tx.Exec(ctx, `
			update tenants
			set status=$2,
			    status_changed_at=now(),
			    status_changed_by=nullif($3,'')::uuid,
			    deleted_at=case when $2='deleted' then coalesce(deleted_at, now()) else null end
			where id=$1`, tid, status, uid)
		if err != nil {
			return err
		}
		action := "tenant.status"
		switch status {
		case "suspended":
			action = "tenant.suspend"
		case "deleted":
			action = "tenant.delete"
		case "active":
			action = "tenant.restore"
		}
		return audit.Write(ctx, tx, tid, action, "tenant", tid,
			map[string]any{"status": before},
			map[string]any{"status": status})
	})
}
