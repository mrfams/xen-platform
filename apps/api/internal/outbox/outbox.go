package outbox

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
)

// Enqueue inserts a pending email or job row. Same transaction as the change.
func Enqueue(ctx context.Context, tx pgx.Tx, tenantID, kind string, payload any, idempotencyKey string) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		insert into outbox (tenant_id, kind, payload, idempotency_key)
		values ($1, $2, $3, nullif($4,''))
		on conflict (tenant_id, idempotency_key) where idempotency_key is not null do nothing`,
		tenantID, kind, b, idempotencyKey)
	return err
}

// Claimed is one due row.
type Claimed struct {
	ID       string
	TenantID string
	Kind     string
	Payload  []byte
	Attempts int
}

// ClaimDue locks due rows for this worker. Rows are claimed with FOR UPDATE
// SKIP LOCKED so many workers can run at once without duplicates.
func ClaimDue(ctx context.Context, tx pgx.Tx, limit int) ([]Claimed, error) {
	rows, err := tx.Query(ctx, `
		select id, coalesce(tenant_id::text,''), kind, payload, attempts
		from outbox
		where status = 'pending' and available_at <= now() and attempts < 5
		order by available_at
		for update skip locked
		limit $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Claimed
	for rows.Next() {
		var c Claimed
		if err := rows.Scan(&c.ID, &c.TenantID, &c.Kind, &c.Payload, &c.Attempts); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// MarkSent marks a row done.
func MarkSent(ctx context.Context, tx pgx.Tx, id string) error {
	_, err := tx.Exec(ctx, `update outbox set status='sent', sent_at=now(), attempts=attempts+1 where id=$1`, id)
	return err
}

// MarkRetry backs the row off. After 5 tries it goes dead.
func MarkRetry(ctx context.Context, tx pgx.Tx, id, errText string) error {
	delay := time.Minute
	_, err := tx.Exec(ctx, `
		update outbox
		set attempts = attempts + 1,
		    status = case when attempts + 1 >= 5 then 'dead' else 'pending' end,
		    available_at = now() + ($2::interval),
		    last_error = $3
		where id = $1`, id, delay, errText)
	return err
}
