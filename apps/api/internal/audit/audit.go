package audit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/httpx"
)

func Write(ctx context.Context, tx pgx.Tx, tenantID, action, entityType, entityID string, before, after any) error {
	actorType := httpx.ActorType(ctx)
	actorID := httpx.UserID(ctx)
	beforeJSON := toJSON(before)
	afterJSON := toJSON(after)

	if _, err := tx.Exec(ctx, `select pg_advisory_xact_lock(hashtext('audit:' || $1))`, tenantID); err != nil {
		return err
	}
	var prev string
	if err := tx.QueryRow(ctx, `select coalesce(entry_hash,'') from audit_log where tenant_id=$1 order by id desc limit 1`, tenantID).Scan(&prev); err != nil {
		prev = ""
	}

	parts := []string{prev, actorType, actorID, action, entityType, entityID, string(orNil(beforeJSON)), string(orNil(afterJSON)), httpx.RequestID(ctx)}
	sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
	entry := hex.EncodeToString(sum[:])

	_, err := tx.Exec(ctx, `
		insert into audit_log (tenant_id, actor_type, actor_id, action, entity_type, entity_id, before, after, request_id, prev_hash, entry_hash)
		values ($1, $2, nullif($3,'')::uuid, $4, $5, $6, $7, $8, $9, $10, $11)`,
		tenantID, actorType, actorID, action, entityType, entityID, beforeJSON, afterJSON, httpx.RequestID(ctx), prev, entry)
	return err
}

func orNil(b []byte) []byte {
	if b == nil {
		return []byte("")
	}
	return b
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
