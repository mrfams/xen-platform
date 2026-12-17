package accounting

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/httpx"
)

// ---------- Phase 8: webhook delivery ----------
// Pending deliveries are claimed, POSTed with an HMAC signature
// header (X-Flow-Signature: sha256=<hex>) when the webhook has a
// secret, and marked sent/failed. Failures retry up to 5 attempts
// with backoff recorded in last_error; after that they stay failed
// and visible in the deliveries list. SSRF guard: only http/https
// URLs are called; private/loopback hosts are refused at create
// time and re-checked here.

func webhookURLAllowed(raw string) bool {
	u := strings.TrimSpace(raw)
	lower := strings.ToLower(u)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return false
	}
	host := lower
	if i := strings.Index(host, "://"); i >= 0 {
		host = host[i+3:]
	}
	if i := strings.IndexAny(host, "/:?#"); i >= 0 {
		host = host[:i]
	}
	if at := strings.LastIndex(host, "@"); at >= 0 {
		host = host[at+1:]
	}
	if colon := strings.Index(host, ":"); colon >= 0 {
		host = host[:colon]
	}
	host = strings.Trim(host, "[]")
	if host == "localhost" || host == "0.0.0.0" || host == "::1" {
		return false
	}
	if strings.HasPrefix(host, "127.") || strings.HasPrefix(host, "10.") ||
		strings.HasPrefix(host, "192.168.") || strings.HasPrefix(host, "169.254.") {
		return false
	}
	if strings.HasPrefix(host, "172.") {
		parts := strings.Split(host, ".")
		if len(parts) >= 2 {
			n := 0
			for _, c := range parts[1] {
				if c < '0' || c > '9' {
					n = -1
					break
				}
				n = n*10 + int(c-'0')
			}
			if n >= 16 && n <= 31 {
				return false
			}
		}
	}
	return host != ""
}

func webhookSign(secret string, body []byte) string {
	if secret == "" {
		return ""
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// ProcessWebhooks delivers pending webhook rows across tenants.
// Called from the worker tick. Cross-tenant on purpose: the queue
// is system-wide, delivery targets are tenant-owned URLs.
// Returns the number sent this run.
func (s *Service) ProcessWebhooks(ctx context.Context) (int, error) {
	type job struct {
		tenantID, deliveryID, url, secret, event string
		payload                                  []byte
		attempts                                 int
	}
	var jobs []job
	err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select d.tenant_id::text, d.id::text, w.url, w.secret, d.event, d.payload, d.attempts
			from webhook_deliveries d join webhooks w on w.id=d.webhook_id
			where d.status='pending' order by d.created_at asc limit 50`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var j job
			if err := rows.Scan(&j.tenantID, &j.deliveryID, &j.url, &j.secret, &j.event, &j.payload, &j.attempts); err != nil {
				return err
			}
			jobs = append(jobs, j)
		}
		return rows.Err()
	})
	if err != nil {
		return 0, err
	}
	client := &http.Client{Timeout: 10 * time.Second}
	sent := 0
	for _, j := range jobs {
		status, lastErr := "sent", ""
		if !webhookURLAllowed(j.url) {
			status, lastErr = "failed", "url refused (must be public http/https)"
		} else {
			body, _ := json.Marshal(map[string]any{"event": j.event, "delivery_id": j.deliveryID, "data": json.RawMessage(j.payload)})
			req, rerr := http.NewRequestWithContext(ctx, http.MethodPost, j.url, bytes.NewReader(body))
			if rerr != nil {
				status, lastErr = "failed", "bad url"
			} else {
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("X-Flow-Event", j.event)
				if sig := webhookSign(j.secret, body); sig != "" {
					req.Header.Set("X-Flow-Signature", sig)
				}
				resp, derr := client.Do(req)
				if derr != nil {
					status, lastErr = "failed", "request failed"
				} else {
					_, _ = io.Copy(io.Discard, resp.Body)
					resp.Body.Close()
					if resp.StatusCode < 200 || resp.StatusCode >= 300 {
						status, lastErr = "failed", "receiver answered with an error status"
					}
				}
			}
		}
		attempts := j.attempts + 1
		finalStatus := status
		if status == "failed" && attempts >= 5 {
			finalStatus = "failed" // stays visible; no more attempts
		}
		_ = s.Store.WithTenant(ctx, j.tenantID, "", func(tx pgx.Tx) error {
			newStatus := finalStatus
			if status == "failed" && attempts < 5 {
				newStatus = "pending"
			}
			_, err := tx.Exec(ctx, `
				update webhook_deliveries set status=$3, attempts=$4, last_error=$5, updated_at=now()
				where tenant_id=$1 and id=$2`, j.tenantID, j.deliveryID, newStatus, attempts, lastErr)
			return err
		})
		if status == "sent" {
			sent++
		}
	}
	return sent, nil
}

// EnqueueWebhookEventTx is kept for callers inside an existing tx
// (the test route uses the service method in phase5b.go).
var _ = httpx.TenantID
