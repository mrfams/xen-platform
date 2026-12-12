package agents

import (
	"context"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// PolicyView is one tenant tool policy row.
type PolicyView struct {
	ID           string `json:"id"`
	ToolKey      string `json:"tool_key"`
	Risk         string `json:"risk"`
	AmountCap    *int64 `json:"amount_cap_cents,omitempty"`
	Enabled      bool   `json:"enabled"`
	AgentID      string `json:"agent_id,omitempty"`
	CreatedAt    string `json:"created_at"`
}

// ListPolicies returns policies for the tenant, latest first.
func (s *Service) ListPolicies(ctx context.Context) ([]PolicyView, error) {
	tenantID := httpx.TenantID(ctx)
	out := []PolicyView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, tool_key, risk, amount_cap_cents, enabled, coalesce(agent_id::text,''), created_at::text
			from policies where tenant_id=$1 order by tool_key, created_at desc`, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v PolicyView
			if err := rows.Scan(&v.ID, &v.ToolKey, &v.Risk, &v.AmountCap, &v.Enabled, &v.AgentID, &v.CreatedAt); err != nil {
				return err
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// SetPolicy creates or updates one tool policy for the tenant. Admin only.
// The write gate reads the latest row per tool key.
func (s *Service) SetPolicy(ctx context.Context, toolKey, risk string, amountCap *int64, enabled bool) error {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	if _, ok := ToolRisk(toolKey); !ok {
		return httpx.BadRequest("unknown tool " + toolKey)
	}
	if risk != "read" && risk != "write_draft" && risk != "write_direct" {
		return httpx.BadRequest("risk must be read, write_draft or write_direct")
	}
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var id string
		qerr := tx.QueryRow(ctx, `
			insert into policies (tenant_id, tool_key, risk, amount_cap_cents, enabled)
			values ($1,$2,$3,$4,$5)
			returning id`, tenantID, toolKey, risk, amountCap, enabled).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tenantID, "agent.policy.set", "policy", id, nil,
			map[string]any{"tool": toolKey, "risk": risk, "enabled": enabled})
	})
}

// ListIdentities returns agent identities for the tenant.
func (s *Service) ListIdentities(ctx context.Context) ([]map[string]any, error) {
	tenantID := httpx.TenantID(ctx)
	out := []map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, name, role, enabled, created_at::text
			from agent_identities where tenant_id=$1 order by created_at desc`, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, name, role, created string
			var enabled bool
			if err := rows.Scan(&id, &name, &role, &enabled, &created); err != nil {
				return err
			}
			out = append(out, map[string]any{
				"id": id, "name": name, "role": role, "enabled": enabled, "created_at": created,
			})
		}
		return rows.Err()
	})
	return out, err
}

// ListRuns returns recent agent runs for the tenant.
func (s *Service) ListRuns(ctx context.Context, limit int) ([]map[string]any, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	tenantID := httpx.TenantID(ctx)
	out := []map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id, coalesce(agent_id::text,''), goal, status,
			       coalesce(cost_usd::text,''), coalesce(latency_ms::text,''), created_at::text
			from agent_runs where tenant_id=$1 order by created_at desc limit $2`, tenantID, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, agentID, goal, status, cost, latency, created string
			if err := rows.Scan(&id, &agentID, &goal, &status, &cost, &latency, &created); err != nil {
				return err
			}
			out = append(out, map[string]any{
				"id": id, "agent_id": agentID, "goal": goal, "status": status,
				"cost_usd": cost, "latency_ms": latency, "created_at": created,
			})
		}
		return rows.Err()
	})
	return out, err
}

// FinishRun closes a run with status, cost and latency.
func (s *Service) FinishRun(ctx context.Context, runID, status string, costUSD float64, latencyMS int64) error {
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			update agent_runs set status=$2, cost_usd=$3, latency_ms=$4, updated_at=now()
			where id=$1 and tenant_id=$5`, runID, status, costUSD, latencyMS, tenantID)
		return err
	})
}
