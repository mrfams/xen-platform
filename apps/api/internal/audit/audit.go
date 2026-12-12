package audit

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/httpx"
)

// Write inserts one audit row. Call it inside the same transaction as the
// mutation, so the audit row commits or rolls back with the change.
func Write(ctx context.Context, tx pgx.Tx, tenantID, action, entityType, entityID string, before, after any) error {
	actorType := httpx.ActorType(ctx)
	actorID := httpx.UserID(ctx)
	beforeJSON := toJSON(before)
	afterJSON := toJSON(after)
	_, err := tx.Exec(ctx, `
		insert into audit_log (tenant_id, actor_type, actor_id, action, entity_type, entity_id, before, after, request_id)
		values ($1, $2, nullif($3,'')::uuid, $4, $5, $6, $7, $8, $9)`,
		tenantID, actorType, actorID, action, entityType, entityID, beforeJSON, afterJSON, httpx.RequestID(ctx))
	return err
}

func toJSON(v any) []byte {
	if v == nil {
		return nil
	}
	if b, ok := v.([]byte); ok {
		return b
	}
	b, _ := json.Marshal(v)
	return b
}
