package accounting

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// ---------- Webhook HTTP delivery (called from the outbox tick) ----------

// PendingDelivery is one claimed webhook delivery row.
type PendingDelivery struct {
	ID        string
	TenantID  string
	WebhookID string
	Event     string
	Payload   []byte
	URL       string
	Secret    string
	Attempts  int
}

// ClaimDueDeliveries claims pending deliveries across tenants. The caller
// must run it inside a transaction with no tenant context (RLS bypassed
// only because webhook_deliveries policies need a tenant; the claim runs
// as the pool owner via WithUser with empty tenant, same as outbox).
func (s *Service) ClaimDueDeliveries(ctx context.Context, limit int) ([]PendingDelivery, error) {
	var out []PendingDelivery
	err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select d.id, d.tenant_id::text, d.webhook_id::text, d.event, d.payload, d.attempts,
			       w.url, w.secret
			from webhook_deliveries d join webhooks w on w.id = d.webhook_id
			where d.status='pending' and d.attempts < 5
			order by d.created_at
			for update of d skip locked
			limit $1`, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p PendingDelivery
			if err := rows.Scan(&p.ID, &p.TenantID, &p.WebhookID, &p.Event, &p.Payload, &p.Attempts, &p.URL, &p.Secret); err != nil {
				return err
			}
			out = append(out, p)
		}
		return rows.Err()
	})
	return out, err
}

// MarkDeliverySent marks one delivery sent.
func (s *Service) MarkDeliverySent(ctx context.Context, id string) error {
	return s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `update webhook_deliveries set status='sent', attempts=attempts+1, last_error='' where id=$1`, id)
		return err
	})
}

// MarkDeliveryRetry backs one delivery off; after 5 tries it is failed.
func (s *Service) MarkDeliveryRetry(ctx context.Context, id, errText string) error {
	return s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			update webhook_deliveries
			set attempts = attempts+1,
			    status = case when attempts+1 >= 5 then 'failed' else 'pending' end,
			    last_error = $2
			where id=$1`, id, errText)
		return err
	})
}

// DeliverWebhooks claims and sends due webhook deliveries over HTTP.
// Each request carries X-Flow-Signature: hex HMAC-SHA256 of the body
// under the webhook secret (empty when no secret), so receivers can
// verify. Returns how many were claimed.
func (s *Service) DeliverWebhooks(ctx context.Context, limit int) (int, error) {
	pending, err := s.ClaimDueDeliveries(ctx, limit)
	if err != nil {
		return 0, err
	}
	client := &http.Client{Timeout: 10 * time.Second}
	for _, p := range pending {
		if err := sendWebhook(ctx, client, p); err != nil {
			_ = s.MarkDeliveryRetry(ctx, p.ID, err.Error())
			continue
		}
		_ = s.MarkDeliverySent(ctx, p.ID)
	}
	return len(pending), nil
}

func sendWebhook(ctx context.Context, client *http.Client, p PendingDelivery) error {
	body := p.Payload
	wrapped, _ := json.Marshal(map[string]any{
		"event": p.Event, "delivery_id": p.ID, "tenant_id": p.TenantID, "data": json.RawMessage(body),
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.URL, bytes.NewReader(wrapped))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Flow-Event", p.Event)
	req.Header.Set("X-Flow-Delivery-Id", p.ID)
	if p.Secret != "" {
		mac := hmac.New(sha256.New, []byte(p.Secret))
		mac.Write(wrapped)
		req.Header.Set("X-Flow-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("webhook %s: %d", p.URL, resp.StatusCode)
	}
	return nil
}

// ---------- Import wizard (CSV with per-row errors) ----------

// ImportInput is one CSV import job. Kinds: employees, accounts.
type ImportInput struct {
	Kind string `json:"kind"`
	CSV  string `json:"csv"`
}

// ImportResult is the batch summary (also stored in import_batches).
type ImportResult struct {
	BatchID   string `json:"batch_id"`
	Kind      string `json:"kind"`
	TotalRows int    `json:"total_rows"`
	OKRows    int    `json:"ok_rows"`
	ErrorRows int    `json:"error_rows"`
	Errors    []map[string]any `json:"errors,omitempty"`
	Succeeded []map[string]any `json:"succeeded"`
}

// ImportCSV imports small CSV text. Rows that fail still let the batch
// complete; every failure lands in import_errors with its row number so
// the user can fix and re-import only the bad rows.
func (s *Service) ImportCSV(ctx context.Context, in ImportInput) (ImportResult, error) {
	if httpx.ActorType(ctx) == "agent" {
		return ImportResult{}, httpx.Forbidden("the agent cannot import data. A person must do it.")
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return ImportResult{}, err
	}
	kind := strings.ToLower(strings.TrimSpace(in.Kind))
	if kind != "employees" && kind != "accounts" && kind != "parties" && kind != "bank" {
		return ImportResult{}, httpx.BadRequest("kind must be employees, accounts, parties or bank")
	}
	r := csv.NewReader(strings.NewReader(in.CSV))
	r.FieldsPerRecord = -1
	recs, err := r.ReadAll()
	if err != nil {
		return ImportResult{}, httpx.BadRequest("csv parse failed: " + err.Error())
	}
	if len(recs) == 0 {
		return ImportResult{}, httpx.BadRequest("csv is empty")
	}
	head := map[string]int{}
	for i, h := range recs[0] {
		head[strings.ToLower(strings.TrimSpace(h))] = i
	}
	get := func(row []string, name string) string {
		i, ok := head[name]
		if !ok || i >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[i])
	}
	tid := httpx.TenantID(ctx)
	res := ImportResult{Kind: kind}
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into import_batches (tenant_id, kind, status, created_by)
			values ($1,$2,'done',nullif($3,'')::uuid) returning id`, tid, kind, httpx.UserID(ctx)).Scan(&res.BatchID)
		if qerr != nil {
			return qerr
		}
		for i, row := range recs[1:] {
			rowNo := i + 2 // header is row 1
			res.TotalRows++
			raw, _ := json.Marshal(row)
			msg := ""
			succeededID := ""
			switch kind {
			case "employees":
				msg, succeededID = importEmployeeRow(ctx, tx, tid, get(row, "first_name"), get(row, "last_name"),
					get(row, "email"), get(row, "phone"), get(row, "job_title"), get(row, "start_date"),
					get(row, "employee_number"), get(row, "pay_frequency"), get(row, "amount_cents"), get(row, "kind"))
			case "accounts":
				msg = importAccountRow(ctx, tx, tid, get(row, "code"), get(row, "name"), get(row, "type"), get(row, "normal"))
			case "parties":
				terms, _ := strconv.Atoi(get(row, "terms_days"))
				msg = importPartyRow(ctx, tx, tid, strings.ToLower(get(row, "kind")), get(row, "name"),
					get(row, "email"), get(row, "tax_id"), get(row, "address"), get(row, "currency"), terms)
			case "bank":
				msg = importBankRow(ctx, tx, tid, get(row, "date"), get(row, "description"), get(row, "amount_cents"), get(row, "bank_account_id"), get(row, "statement_balance_cents"), get(row, "statement_date"))
			}
			if msg != "" {
				res.ErrorRows++
				res.Errors = append(res.Errors, map[string]any{"row": rowNo, "message": msg})
				_, _ = tx.Exec(ctx, `
					insert into import_errors (tenant_id, batch_id, row_number, message, raw)
					values ($1,$2,$3,$4,$5)`, tid, res.BatchID, rowNo, msg, raw)
				continue
			}
			res.OKRows++
			res.Succeeded = append(res.Succeeded, map[string]any{"row": rowNo, "id": succeededID})
		}
		_, _ = tx.Exec(ctx, `
			update import_batches set total_rows=$2, ok_rows=$3, error_rows=$4 where id=$1`,
			res.BatchID, res.TotalRows, res.OKRows, res.ErrorRows)
		return audit.Write(ctx, tx, tid, "import.csv", "import_batch", res.BatchID, nil,
			map[string]any{"kind": kind, "ok": res.OKRows, "errors": res.ErrorRows})
	})
	if err != nil {
		return ImportResult{}, err
	}
	return res, nil
}

func parseAmt(s string) int64 {
	v, _ := strconv.ParseInt(s, 10, 64)
	return v
}

func importEmployeeRow(ctx context.Context, tx pgx.Tx, tid, first, last, email, phone, job, start, empNo, freq, amountStr, termKind string) (string, string) {
	if first == "" || last == "" {
		return "first_name and last_name required", ""
	}
	if start == "" {
		start = time.Now().UTC().Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", start); err != nil {
		return "start_date must be a valid YYYY-MM-DD date", ""
	}
	if freq != "" && freq != "weekly" && freq != "biweekly" && freq != "semimonthly" && freq != "monthly" {
		return "pay_frequency must be weekly, biweekly, semimonthly or monthly", ""
	}
	if amountStr != "" {
		if amt, perr := strconv.ParseInt(amountStr, 10, 64); perr != nil || amt < 0 {
			return "amount_cents must be a non-negative integer", ""
		}
	}
	if email != "" {
		var dup bool
		_ = tx.QueryRow(ctx, `select exists(select 1 from employees where tenant_id=$1 and lower(email)=lower($2))`, tid, email).Scan(&dup)
		if dup {
			return "duplicate employee email", ""
		}
	}
	if empNo != "" {
		var dup bool
		_ = tx.QueryRow(ctx, `select exists(select 1 from employees where tenant_id=$1 and employee_number=$2)`, tid, empNo).Scan(&dup)
		if dup {
			return "duplicate employee_number", ""
		}
	}
	var empID string
	qerr := tx.QueryRow(ctx, `
		insert into employees (tenant_id, first_name, last_name, email, phone, job_title, employee_number, status, start_date)
		values ($1,$2,$3,nullif($4,''),nullif($5,''),nullif($6,''),nullif($7,''),'active',$8)
		returning id`, tid, first, last, email, phone, job, empNo, start).Scan(&empID)
	if qerr != nil {
		return "employee insert failed: " + qerr.Error(), ""
	}
	if amountStr != "" {
		amt := parseAmt(amountStr)
		if termKind == "" {
			termKind = "salary"
		}
		if termKind != "salary" && termKind != "hourly" {
			termKind = "salary"
		}
		if freq == "" {
			freq = "monthly"
		}
		// amount/freq were already validated above, before any insert.
		if _, ierr := tx.Exec(ctx, `
			insert into employment_terms (tenant_id, employee_id, kind, amount_cents, pay_frequency, effective_from, fte)
			values ($1,$2,$3,$4,$5,$6,1)`, tid, empID, termKind, amt, freq, start); ierr != nil {
			return "term insert failed: " + ierr.Error(), ""
		}
	}
	return "", empID
}

func importAccountRow(ctx context.Context, tx pgx.Tx, tid, code, name, typ, normal string) string {
	if code == "" || name == "" {
		return "code and name required"
	}
	if typ == "" {
		typ = "expense"
	}
	if normal != "debit" && normal != "credit" {
		if typ == "asset" || typ == "expense" {
			normal = "debit"
		} else {
			normal = "credit"
		}
	}
	if _, err := tx.Exec(ctx, `
		insert into accounts (tenant_id, code, name, type, normal) values ($1,$2,$3,$4,$5)
		on conflict (tenant_id, code) do update set name=excluded.name, type=excluded.type, normal=excluded.normal`,
		tid, code, name, typ, normal); err != nil {
		return "account insert failed: " + err.Error()
	}
	return ""
}

// ListImportErrors returns one batch's errors (for the wizard screen).
func (s *Service) ListImportErrors(ctx context.Context, batchID string, limit int) ([]map[string]any, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	tid := httpx.TenantID(ctx)
	var out []map[string]any
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select row_number, message, raw from import_errors
			where tenant_id=$1 and batch_id=$2 order by row_number limit $3`, tid, batchID, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var rowNo int
			var msg string
			var raw []byte
			if err := rows.Scan(&rowNo, &msg, &raw); err != nil {
				return err
			}
			out = append(out, map[string]any{"row": rowNo, "message": msg, "raw": json.RawMessage(raw)})
		}
		return rows.Err()
	})
	if out == nil {
		out = []map[string]any{}
	}
	return out, err
}
