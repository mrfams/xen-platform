package accounting

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// ---------- Webhook URL guards kept for older callers/tests ----------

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

// ProcessWebhooks delivers due webhook rows across tenants. It shares the
// single hardened delivery path (SSRF dial guard, timestamped HMAC signature,
// exponential backoff, dead-letter after 5 tries). Called from the worker tick.
func (s *Service) ProcessWebhooks(ctx context.Context) (int, error) {
	return s.DeliverWebhooks(ctx, 50)
}
