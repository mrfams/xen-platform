package httpapi

import (
	"context"
	"errors"
	"hash/fnv"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// rolloutHit gives a stable answer per tenant and key. A flag in the
// 0 basis-point bucket is always off; 10000 is always on.
func rolloutHit(tenantID, key string, bps int) bool {
	if bps >= 10000 {
		return true
	}
	if bps <= 0 {
		return false
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(tenantID + "|" + key))
	return int(h.Sum32()%10000) < bps
}

func featureOff(key string) error {
	return &httpx.Error{Code: "feature_disabled", Message: "feature " + key + " is turned off", Status: http.StatusServiceUnavailable}
}

// featureAllowed is the internal kill-switch check for risky features.
// A missing flag allows the feature, so shipping a gate changes nothing
// until an operator sets the flag to false or lowers the rollout.
func (s *Server) featureAllowed(ctx context.Context, key string) bool {
	allowed := true
	_ = s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		var enabled bool
		var bps int
		err := tx.QueryRow(ctx, `
			select enabled, rollout_bps from app_feature_flags
			where key=$1 and (tenant_id is null or tenant_id=$2)
			order by tenant_id nulls last limit 1`, key, httpx.TenantID(ctx)).Scan(&enabled, &bps)
		if err != nil {
			return nil
		}
		allowed = enabled && rolloutHit(httpx.TenantID(ctx), key, bps)
		return nil
	})
	return allowed
}

func (s *Server) featureFlags(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/feature-flags", func(w http.ResponseWriter, r *http.Request) {
		tid := httpx.TenantID(r.Context())
		out := []map[string]any{}
		err := s.Store.WithTenant(r.Context(), tid, httpx.UserID(r.Context()), func(tx pgx.Tx) error {
			rows, err := tx.Query(r.Context(), `
				select key, coalesce(tenant_id::text,''), enabled, rollout_bps, description, updated_at::text
				from app_feature_flags
				where tenant_id is null or tenant_id=$1
				order by key`, tid)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var key, t, desc, updated string
				var enabled bool
				var bps int
				if err := rows.Scan(&key, &t, &enabled, &bps, &desc, &updated); err != nil {
					continue
				}
				out = append(out, map[string]any{
					"key": key, "tenant_id": t, "enabled": enabled,
					"rollout_bps": bps, "in_rollout": enabled && rolloutHit(tid, key, bps),
					"description": desc, "updated_at": updated,
				})
			}
			return rows.Err()
		})
		if err != nil {
			httpx.WriteError(w, httpx.Internal("query failed"))
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"items": out})
	})

	mux.HandleFunc("GET /v1/feature-flags/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		tid := httpx.TenantID(r.Context())
		enabled := false
		bps := 0
		_ = s.Store.WithTenant(r.Context(), tid, httpx.UserID(r.Context()), func(tx pgx.Tx) error {
			var raw bool
			if err := tx.QueryRow(r.Context(), `
				select enabled, rollout_bps from app_feature_flags
				where key=$1 and (tenant_id is null or tenant_id=$2)
				order by tenant_id nulls last limit 1`, key, tid).Scan(&raw, &bps); err != nil {
				return nil
			}
			enabled = raw && rolloutHit(tid, key, bps)
			return nil
		})
		httpx.WriteJSON(w, 200, map[string]any{"key": key, "enabled": enabled, "rollout_bps": bps})
	})

	mux.HandleFunc("POST /v1/feature-flags", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Key         string `json:"key"`
			Enabled     bool   `json:"enabled"`
			RolloutBPS  *int   `json:"rollout_bps"`
			Description string `json:"description"`
			Global      bool   `json:"global"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		in.Key = strings.TrimSpace(in.Key)
		if in.Key == "" || len(in.Key) > 100 {
			httpx.WriteError(w, httpx.BadRequest("key required, max 100 characters"))
			return
		}
		if in.RolloutBPS == nil {
			bps := 10000
			in.RolloutBPS = &bps
		}
		if *in.RolloutBPS < 0 || *in.RolloutBPS > 10000 {
			httpx.WriteError(w, httpx.BadRequest("rollout_bps must be 0 to 10000"))
			return
		}
		if in.Global && httpx.Role(r.Context()) != "owner" {
			httpx.WriteError(w, httpx.Forbidden("only the owner can set a global flag"))
			return
		}
		tid := httpx.TenantID(r.Context())
		var tenantArg any
		if !in.Global {
			tenantArg = tid
		} else {
			tenantArg = nil
		}
		err := s.Store.WithTenant(r.Context(), tid, httpx.UserID(r.Context()), func(tx pgx.Tx) error {
			if _, err := tx.Exec(r.Context(), `select pg_advisory_xact_lock(hashtext('feature_flag:' || $1))`, in.Key); err != nil {
				return err
			}
			var beforeKey string
			var beforeEnabled bool
			var beforeBPS int
			var beforeDesc string
			before := map[string]any(nil)
			qerr := tx.QueryRow(r.Context(), `
				select key, enabled, rollout_bps, description from app_feature_flags
				where key=$1 and tenant_id is not distinct from $2::uuid for update`,
				in.Key, tenantArg).Scan(&beforeKey, &beforeEnabled, &beforeBPS, &beforeDesc)
			if qerr == nil {
				before = map[string]any{"key": beforeKey, "enabled": beforeEnabled, "rollout_bps": beforeBPS, "description": beforeDesc}
			} else if !errors.Is(qerr, pgx.ErrNoRows) {
				return qerr
			}
			if before != nil {
				if _, err := tx.Exec(r.Context(), `
					update app_feature_flags set enabled=$3, rollout_bps=$4, description=$5, updated_at=now()
					where key=$1 and tenant_id is not distinct from $2::uuid`,
					in.Key, tenantArg, in.Enabled, *in.RolloutBPS, in.Description); err != nil {
					return err
				}
			} else if _, err := tx.Exec(r.Context(), `
				insert into app_feature_flags (key, tenant_id, enabled, rollout_bps, description, updated_at)
				values ($1, $2, $3, $4, $5, now())`,
				in.Key, tenantArg, in.Enabled, *in.RolloutBPS, in.Description); err != nil {
				return err
			}
			after := map[string]any{"key": in.Key, "enabled": in.Enabled, "rollout_bps": *in.RolloutBPS, "description": in.Description, "global": in.Global}
			return audit.Write(r.Context(), tx, tid, "feature_flag.set", "feature_flag", in.Key, before, after)
		})
		if err != nil {
			httpx.WriteError(w, httpx.Internal("upsert failed"))
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"status": "ok", "key": in.Key, "enabled": in.Enabled, "rollout_bps": *in.RolloutBPS})
	})
}
