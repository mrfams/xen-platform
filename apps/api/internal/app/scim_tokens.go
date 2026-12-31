package app

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/auth"
	"flow/api/internal/httpx"
)

// CreateSCIMToken mints a tenant SCIM bearer token. The raw value is shown
// once; only its hash is stored. IdPs use it at /scim/v2/*.
func (s *Service) CreateSCIMToken(ctx context.Context, name string) (string, string, error) {
	if err := httpx.RequirePermission(ctx, "api_keys.manage"); err != nil {
		return "", "", err
	}
	name = strings.TrimSpace(name)
	if len(name) > 120 {
		return "", "", httpx.BadRequest("name is too long")
	}
	raw, hash, err := auth.NewSCIMToken()
	if err != nil {
		return "", "", err
	}
	var id string
	err = s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			insert into scim_tokens (tenant_id, name, token_hash, created_by)
			values ($1,$2,$3,nullif($4,'')::uuid) returning id::text`,
			httpx.TenantID(ctx), name, hash, httpx.UserID(ctx)).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "scim.token_create", "scim_token", id, nil,
			map[string]any{"name": name})
	})
	if err != nil {
		return "", "", err
	}
	return id, raw, nil
}

// ListSCIMTokens returns token metadata. It never returns token hashes.
func (s *Service) ListSCIMTokens(ctx context.Context) ([]map[string]any, error) {
	if err := httpx.RequirePermission(ctx, "api_keys.manage"); err != nil {
		return nil, err
	}
	out := []map[string]any{}
	err := s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select id::text, name, created_at::text, coalesce(last_used_at::text,''), revoked_at is not null
			from scim_tokens where tenant_id=$1 order by created_at desc`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, name, created, lastUsed string
			var revoked bool
			if err := rows.Scan(&id, &name, &created, &lastUsed, &revoked); err != nil {
				return err
			}
			out = append(out, map[string]any{
				"id": id, "name": name, "created_at": created,
				"last_used_at": lastUsed, "revoked": revoked,
			})
		}
		return rows.Err()
	})
	return out, err
}

// RevokeSCIMToken stops a token immediately.
func (s *Service) RevokeSCIMToken(ctx context.Context, id string) error {
	if err := httpx.RequirePermission(ctx, "api_keys.manage"); err != nil {
		return err
	}
	return s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		ct, err := tx.Exec(ctx, `update scim_tokens set revoked_at=now() where id=$1 and tenant_id=$2 and revoked_at is null`,
			id, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if ct.RowsAffected() == 0 {
			return httpx.NotFound("scim token not found")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "scim.token_revoke", "scim_token", id, nil, nil)
	})
}
