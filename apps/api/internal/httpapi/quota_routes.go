package httpapi

import (
	"net/http"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
	"xeem/api/internal/quota"
)

// quotas exposes the per-company caps for members and employee records.
// A company without a row gets the defaults; an owner can raise or lower the
// caps. One company reaching a cap never affects another company.
func (s *Server) quotas(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/quotas", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		tid := httpx.TenantID(r.Context())
		var limits quota.Limits
		var usage quota.Usage
		if err := s.tenant(r.Context(), func(tx pgx.Tx) error {
			var err error
			if limits, err = quota.Get(r.Context(), tx, tid); err != nil {
				return err
			}
			usage, err = quota.Count(r.Context(), tx, tid)
			return err
		}); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"limits": limits, "usage": usage})
	})

	mux.HandleFunc("PUT /v1/quotas", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "owner"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in quota.Limits
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		tid := httpx.TenantID(r.Context())
		uid := httpx.UserID(r.Context())
		var before quota.Limits
		var after quota.Limits
		var usage quota.Usage
		if err := s.tenant(r.Context(), func(tx pgx.Tx) error {
			var err error
			if before, err = quota.Get(r.Context(), tx, tid); err != nil {
				return err
			}
			if err := quota.Set(r.Context(), tx, tid, uid, in); err != nil {
				return err
			}
			if after, err = quota.Get(r.Context(), tx, tid); err != nil {
				return err
			}
			if usage, err = quota.Count(r.Context(), tx, tid); err != nil {
				return err
			}
			return audit.Write(r.Context(), tx, tid, "tenant.quotas.set", "tenant", tid,
				map[string]any{"max_members": before.MaxMembers, "max_employees": before.MaxEmployees, "max_agent_runs_month": before.MaxAgentRunsMonth},
				map[string]any{"max_members": after.MaxMembers, "max_employees": after.MaxEmployees, "max_agent_runs_month": after.MaxAgentRunsMonth})
		}); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"limits": after, "usage": usage})
	})
}
