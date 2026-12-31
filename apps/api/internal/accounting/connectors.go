package accounting

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/gservice"
	"flow/api/internal/httpx"
	"flow/api/internal/payroll"
)

// Connectors are tenant integrations that bring outside data into Flow or
// send Flow notices out. Each kind has its own small, auditable path:
//   - bank_feed: pull a CSV from a feed URL and import it as bank lines.
//   - stripe: receive signed billing webhooks and keep tenant_billing.
//   - slack: send a message to an incoming webhook.
//   - google_workspace: pull the Workspace directory and add missing employees.
// External calls use the same SSRF-guarded HTTP client as webhooks.

var connectorKinds = map[string]bool{
	"bank_feed": true, "stripe": true, "slack": true, "google_workspace": true,
}

// ConnectorView is the admin view of one connector. The secret is never
// returned; HasSecret only says whether one is stored.
type ConnectorView struct {
	Kind       string            `json:"kind"`
	Enabled    bool              `json:"enabled"`
	Config     map[string]string `json:"config"`
	HasSecret  bool              `json:"has_secret"`
	LastRunAt  string            `json:"last_run_at,omitempty"`
	LastStatus string            `json:"last_status,omitempty"`
	LastError  string            `json:"last_error,omitempty"`
	UpdatedAt  string            `json:"updated_at,omitempty"`
}

// ConnectorInput is the save payload. An empty Secret keeps the current one.
type ConnectorInput struct {
	Enabled bool              `json:"enabled"`
	Config  map[string]string `json:"config"`
	Secret  string            `json:"secret"`
}

// BillingView is the tenant's Stripe billing state, as last seen in webhooks.
type BillingView struct {
	StripeCustomerID string `json:"stripe_customer_id"`
	Plan             string `json:"plan"`
	Status           string `json:"status"`
	CurrentPeriodEnd string `json:"current_period_end,omitempty"`
	UpdatedAt        string `json:"updated_at,omitempty"`
}

func (s *Service) requireConnectorManager(ctx context.Context) error {
	if httpx.ActorType(ctx) == "agent" {
		return httpx.Forbidden("the agent cannot change connectors. A person must do it.")
	}
	return httpx.RequireRole(ctx, "manager")
}

// validateConnectorURL accepts public https URLs. In tests only
// (FLOW_WEBHOOK_ALLOW_PRIVATE=1) http and local hosts are allowed.
func validateConnectorURL(raw string) error {
	raw = strings.TrimSpace(raw)
	if os.Getenv("FLOW_WEBHOOK_ALLOW_PRIVATE") == "1" {
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
			return httpx.BadRequest("url must be http or https")
		}
		return nil
	}
	return ValidateWebhookURL(raw)
}

// ListConnectors returns the four connector slots with their state.
func (s *Service) ListConnectors(ctx context.Context) ([]ConnectorView, error) {
	if err := s.requireConnectorManager(ctx); err != nil {
		return nil, err
	}
	out := []ConnectorView{}
	tid := httpx.TenantID(ctx)
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select kind, enabled, config, secret_sealed <> '', coalesce(last_run_at::text,''), last_status, last_error, updated_at::text
			from connectors where tenant_id=$1`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v ConnectorView
			var raw []byte
			if err := rows.Scan(&v.Kind, &v.Enabled, &raw, &v.HasSecret, &v.LastRunAt, &v.LastStatus, &v.LastError, &v.UpdatedAt); err != nil {
				return err
			}
			v.Config = map[string]string{}
			_ = json.Unmarshal(raw, &v.Config)
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// SaveConnector validates and stores one connector. An empty secret keeps the
// stored one. Every change writes a connector.save audit row (no secrets).
func (s *Service) SaveConnector(ctx context.Context, kind string, in ConnectorInput) (ConnectorView, error) {
	if err := s.requireConnectorManager(ctx); err != nil {
		return ConnectorView{}, err
	}
	kind = strings.ToLower(strings.TrimSpace(kind))
	if !connectorKinds[kind] {
		return ConnectorView{}, httpx.BadRequest("kind must be bank_feed, stripe, slack or google_workspace")
	}
	cfg := map[string]string{}
	for k, v := range in.Config {
		cfg[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	secret := strings.TrimSpace(in.Secret)
	switch kind {
	case "bank_feed":
		if cfg["feed_url"] == "" && in.Enabled {
			return ConnectorView{}, httpx.BadRequest("feed_url is required when the bank feed is enabled")
		}
		if cfg["feed_url"] != "" {
			if err := validateConnectorURL(cfg["feed_url"]); err != nil {
				return ConnectorView{}, err
			}
		}
		if v := cfg["stmt_balance_cents"]; v != "" {
			if _, err := strconv.ParseInt(v, 10, 64); err != nil {
				return ConnectorView{}, httpx.BadRequest("stmt_balance_cents must be a whole number of cents")
			}
		}
		if v := cfg["bank_account_id"]; v != "" && len(v) != 36 {
			return ConnectorView{}, httpx.BadRequest("bank_account_id must be a bank account id")
		}
	case "slack":
		if in.Enabled && secret == "" {
			// A stored secret is allowed on later saves.
			var has int
			_ = s.tenant(ctx, func(tx pgx.Tx) error {
				return tx.QueryRow(ctx, `select count(*) from connectors where tenant_id=$1 and kind='slack' and secret_sealed <> ''`, httpx.TenantID(ctx)).Scan(&has)
			})
			if has == 0 {
				return ConnectorView{}, httpx.BadRequest("Slack incoming webhook URL is required when Slack is enabled")
			}
		}
	case "stripe":
		if in.Enabled && secret == "" {
			var has int
			_ = s.tenant(ctx, func(tx pgx.Tx) error {
				return tx.QueryRow(ctx, `select count(*) from connectors where tenant_id=$1 and kind='stripe' and secret_sealed <> ''`, httpx.TenantID(ctx)).Scan(&has)
			})
			if has == 0 {
				return ConnectorView{}, httpx.BadRequest("Stripe webhook signing secret is required when Stripe is enabled")
			}
		}
	case "google_workspace":
		if in.Enabled && (cfg["admin_email"] == "" || !strings.Contains(cfg["admin_email"], "@")) {
			return ConnectorView{}, httpx.BadRequest("admin_email is required when Google Workspace is enabled")
		}
		if in.Enabled && secret == "" {
			var has int
			_ = s.tenant(ctx, func(tx pgx.Tx) error {
				return tx.QueryRow(ctx, `select count(*) from connectors where tenant_id=$1 and kind='google_workspace' and secret_sealed <> ''`, httpx.TenantID(ctx)).Scan(&has)
			})
			if has == 0 {
				return ConnectorView{}, httpx.BadRequest("the Google service account key (JSON) is required when Google Workspace is enabled")
			}
		}
		if secret != "" {
			if _, err := ParseGoogleServiceAccount(secret); err != nil {
				return ConnectorView{}, httpx.BadRequest("service account key is not valid: " + err.Error())
			}
		}
	}
	sealed := ""
	if secret != "" {
		var err error
		sealed, err = payroll.SealFieldValue(secret)
		if err != nil {
			return ConnectorView{}, httpx.BadRequest("secret could not be stored securely (FLOW_FIELD_KEY is not configured)")
		}
		if kind == "slack" {
			if err := validateConnectorURL(secret); err != nil {
				return ConnectorView{}, httpx.BadRequest("Slack webhook URL must be a public https URL")
			}
		}
	}
	rawCfg, _ := json.Marshal(cfg)
	tid := httpx.TenantID(ctx)
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if sealed == "" {
			_ = tx.QueryRow(ctx, `select secret_sealed from connectors where tenant_id=$1 and kind=$2`, tid, kind).Scan(&sealed)
		}
		if _, err := tx.Exec(ctx, `
			insert into connectors (tenant_id, kind, enabled, config, secret_sealed, updated_by, updated_at)
			values ($1,$2,$3,$4,$5,nullif($6,'')::uuid,now())
			on conflict (tenant_id, kind) do update set
			  enabled=excluded.enabled, config=excluded.config, secret_sealed=excluded.secret_sealed,
			  updated_by=excluded.updated_by, updated_at=now()`,
			tid, kind, in.Enabled, rawCfg, sealed, httpx.UserID(ctx)); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "connector.save", "connector", kind, nil,
			map[string]any{"kind": kind, "enabled": in.Enabled, "has_secret": sealed != ""})
	})
	if err != nil {
		return ConnectorView{}, err
	}
	list, err := s.ListConnectors(ctx)
	if err != nil {
		return ConnectorView{}, err
	}
	for _, v := range list {
		if v.Kind == kind {
			return v, nil
		}
	}
	return ConnectorView{Kind: kind, Enabled: in.Enabled, Config: cfg, HasSecret: sealed != ""}, nil
}

func (s *Service) connectorRow(ctx context.Context, kind string) (enabled bool, cfg map[string]string, secret string, err error) {
	cfg = map[string]string{}
	var raw []byte
	var sealed string
	err = s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select enabled, config, secret_sealed from connectors where tenant_id=$1 and kind=$2`, httpx.TenantID(ctx), kind).
			Scan(&enabled, &raw, &sealed)
		if qerr != nil {
			return httpx.BadRequest(kind + " connector is not configured")
		}
		_ = json.Unmarshal(raw, &cfg)
		if sealed != "" {
			plain, derr := payroll.OpenFieldValue(sealed)
			if derr != nil {
				return derr
			}
			secret = plain
		}
		return nil
	})
	return enabled, cfg, secret, err
}

func (s *Service) markConnectorRun(ctx context.Context, kind, status, errMsg string) {
	_ = s.tenant(ctx, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `update connectors set last_run_at=now(), last_status=$3, last_error=$4, updated_at=now() where tenant_id=$1 and kind=$2`,
			httpx.TenantID(ctx), kind, status, truncate(errMsg, 500))
		return e
	})
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// ---------- Bank feed ----------

// SyncBankFeed pulls the CSV from the configured feed URL and imports it as a
// bank statement for the configured bank account. The feed URL must be public
// https; the optional secret is sent as a Bearer token.
func (s *Service) SyncBankFeed(ctx context.Context) (map[string]any, error) {
	if err := s.requireConnectorManager(ctx); err != nil {
		return nil, err
	}
	enabled, cfg, secret, err := s.connectorRow(ctx, "bank_feed")
	if err != nil {
		return nil, err
	}
	if !enabled {
		return nil, httpx.BadRequest("bank feed is disabled")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cfg["feed_url"], nil)
	if err != nil {
		return nil, httpx.BadRequest("bank feed url is not valid")
	}
	if secret != "" {
		req.Header.Set("Authorization", "Bearer "+secret)
	}
	resp, err := webhookClient().Do(req)
	if err != nil {
		s.markConnectorRun(ctx, "bank_feed", "error", err.Error())
		return nil, httpx.BadRequest("bank feed fetch failed: " + err.Error())
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		s.markConnectorRun(ctx, "bank_feed", "error", err.Error())
		return nil, httpx.BadRequest("bank feed read failed")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := fmt.Sprintf("bank feed returned HTTP %d", resp.StatusCode)
		s.markConnectorRun(ctx, "bank_feed", "error", msg)
		return nil, httpx.BadRequest(msg)
	}
	balance, _ := strconv.ParseInt(cfg["stmt_balance_cents"], 10, 64)
	recID, imported, err := s.ImportBankCSV(ctx, cfg["bank_account_id"], todayStr(), balance, string(body))
	if err != nil {
		s.markConnectorRun(ctx, "bank_feed", "error", err.Error())
		return nil, err
	}
	s.markConnectorRun(ctx, "bank_feed", "ok", "")
	_ = s.tenant(ctx, func(tx pgx.Tx) error {
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "connector.sync", "connector", "bank_feed", nil,
			map[string]any{"reconciliation_id": recID, "rows": imported})
	})
	return map[string]any{"kind": "bank_feed", "reconciliation_id": recID, "imported": imported}, nil
}

// ---------- Slack ----------

// SendSlackMessage posts one text message to an incoming webhook URL. Pure
// HTTP helper: no DB, used by the test route and by future event fan-out.
func SendSlackMessage(ctx context.Context, webhookURL, text string) error {
	body, _ := json.Marshal(map[string]string{"text": text})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, strings.NewReader(string(body)))
	if err != nil {
		return errors.New("Slack webhook URL is not valid")
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := webhookClient().Do(req)
	if err != nil {
		return fmt.Errorf("Slack request failed: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Slack returned HTTP %d", resp.StatusCode)
	}
	return nil
}

// TestSlack sends a test message through the saved Slack connector.
func (s *Service) TestSlack(ctx context.Context, text string) error {
	if err := s.requireConnectorManager(ctx); err != nil {
		return err
	}
	enabled, _, secret, err := s.connectorRow(ctx, "slack")
	if err != nil {
		return err
	}
	if !enabled || secret == "" {
		return httpx.BadRequest("Slack connector is disabled or has no webhook URL")
	}
	if strings.TrimSpace(text) == "" {
		text = "Flow test message: the Slack connector works."
	}
	if err := SendSlackMessage(ctx, secret, text); err != nil {
		s.markConnectorRun(ctx, "slack", "error", err.Error())
		return httpx.BadRequest(err.Error())
	}
	s.markConnectorRun(ctx, "slack", "ok", "")
	_ = s.tenant(ctx, func(tx pgx.Tx) error {
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "connector.test", "connector", "slack", nil, map[string]any{"ok": true})
	})
	return nil
}

// ---------- Stripe billing webhooks ----------

// VerifyStripeSignature checks a Stripe-Signature header ("t=...,v1=...").
// signed_payload = timestamp + "." + body, HMAC-SHA256 with the webhook
// signing secret, hex. The timestamp must be within 5 minutes of now to stop
// replays. Pure, tested.
func VerifyStripeSignature(secret, header string, body []byte, now time.Time) error {
	if secret == "" {
		return errors.New("no signing secret")
	}
	var ts string
	var sigs []string
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "t=") {
			ts = strings.TrimPrefix(part, "t=")
		}
		if strings.HasPrefix(part, "v1=") {
			sigs = append(sigs, strings.TrimPrefix(part, "v1="))
		}
	}
	if ts == "" || len(sigs) == 0 {
		return errors.New("Stripe-Signature header is missing t or v1")
	}
	sec, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return errors.New("Stripe-Signature timestamp is not a number")
	}
	diff := now.Unix() - sec
	if diff < 0 {
		diff = -diff
	}
	if diff > 300 {
		return errors.New("Stripe-Signature timestamp is too old")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts + "." + string(body)))
	want := mac.Sum(nil)
	for _, s := range sigs {
		got, derr := hex.DecodeString(s)
		if derr == nil && hmac.Equal(got, want) {
			return nil
		}
	}
	return errors.New("Stripe-Signature does not match")
}

type stripeEvent struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Data struct {
		Object json.RawMessage `json:"object"`
	} `json:"data"`
}

// StripeWebhook verifies and records one Stripe event for a tenant. The
// event id is stored once: a retry returns duplicate=true and changes
// nothing. Subscription events update tenant_billing. The tenant comes from
// the webhook path (/v1/connectors/stripe/webhook/{tenant_id}), so a valid
// signature with another tenant's secret cannot touch this tenant.
func (s *Service) StripeWebhook(ctx context.Context, tenantID, sigHeader string, body []byte) (map[string]any, error) {
	var sealed string
	var enabled bool
	err := s.Store.WithTenant(ctx, tenantID, "", func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select secret_sealed, enabled from connectors where tenant_id=$1 and kind='stripe'`, tenantID).Scan(&sealed, &enabled)
		if qerr == pgx.ErrNoRows {
			return httpx.NotFound("Stripe is not configured for this organization")
		}
		return qerr
	})
	if err != nil {
		return nil, err
	}
	if !enabled || sealed == "" {
		return nil, httpx.NotFound("Stripe is not configured for this organization")
	}
	secret, err := payroll.OpenFieldValue(sealed)
	if err != nil {
		return nil, httpx.Internal("Stripe secret could not be read")
	}
	if err := VerifyStripeSignature(secret, sigHeader, body, time.Now()); err != nil {
		return nil, httpx.BadRequest(err.Error())
	}
	var ev stripeEvent
	if err := json.Unmarshal(body, &ev); err != nil || ev.ID == "" || ev.Type == "" {
		return nil, httpx.BadRequest("Stripe event body is not valid")
	}
	var dup bool
	err = s.Store.WithTenant(ctx, tenantID, "", func(tx pgx.Tx) error {
		tag, ierr := tx.Exec(ctx, `insert into billing_events (tenant_id, event_id, type, payload) values ($1,$2,$3,$4) on conflict (tenant_id, event_id) do nothing`,
			tenantID, ev.ID, ev.Type, body)
		if ierr != nil {
			return ierr
		}
		if tag.RowsAffected() == 0 {
			dup = true
			return nil
		}
		if ev.Type == "customer.subscription.created" || ev.Type == "customer.subscription.updated" || ev.Type == "customer.subscription.deleted" {
			if err := applyStripeSubscription(ctx, tx, tenantID, ev); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tenantID, "connector.stripe_webhook", "billing_event", ev.ID, nil,
			map[string]any{"type": ev.Type, "duplicate": false})
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"received": true, "duplicate": dup, "type": ev.Type}, nil
}

func applyStripeSubscription(ctx context.Context, tx pgx.Tx, tenantID string, ev stripeEvent) error {
	var sub struct {
		Customer         string `json:"customer"`
		Status           string `json:"status"`
		CurrentPeriodEnd int64  `json:"current_period_end"`
		Items            struct {
			Data []struct {
				Price struct {
					Nickname string            `json:"nickname"`
					Metadata map[string]string `json:"metadata"`
				} `json:"price"`
			} `json:"data"`
		} `json:"items"`
		Metadata map[string]string `json:"metadata"`
	}
	if err := json.Unmarshal(ev.Data.Object, &sub); err != nil {
		return nil // unknown shape: keep the event, do not fail the webhook
	}
	plan := ""
	if len(sub.Items.Data) > 0 {
		plan = sub.Items.Data[0].Price.Nickname
	}
	if plan == "" {
		plan = sub.Metadata["plan"]
	}
	status := sub.Status
	if ev.Type == "customer.subscription.deleted" {
		status = "canceled"
	}
	var periodEnd any
	if sub.CurrentPeriodEnd > 0 {
		periodEnd = time.Unix(sub.CurrentPeriodEnd, 0).UTC()
	}
	_, err := tx.Exec(ctx, `
		insert into tenant_billing (tenant_id, stripe_customer_id, plan, status, current_period_end, updated_at)
		values ($1,$2,$3,$4,$5,now())
		on conflict (tenant_id) do update set
		  stripe_customer_id = coalesce(nullif(excluded.stripe_customer_id,''), tenant_billing.stripe_customer_id),
		  plan = coalesce(nullif(excluded.plan,''), tenant_billing.plan),
		  status = excluded.status,
		  current_period_end = coalesce(excluded.current_period_end, tenant_billing.current_period_end),
		  updated_at = now()`,
		tenantID, sub.Customer, plan, status, periodEnd)
	return err
}

// GetBilling returns the tenant's billing state (empty when no Stripe event
// has arrived yet).
func (s *Service) GetBilling(ctx context.Context) (BillingView, error) {
	if err := s.requireConnectorManager(ctx); err != nil {
		return BillingView{}, err
	}
	out := BillingView{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select stripe_customer_id, plan, status, coalesce(current_period_end::text,''), updated_at::text
			from tenant_billing where tenant_id=$1`, httpx.TenantID(ctx)).
			Scan(&out.StripeCustomerID, &out.Plan, &out.Status, &out.CurrentPeriodEnd, &out.UpdatedAt)
		if qerr == pgx.ErrNoRows {
			return nil
		}
		return qerr
	})
	return out, err
}

// ---------- Google Workspace directory ----------

// GoogleServiceAccount is kept as the accounting-facing alias of the shared
// service account key shape (see internal/gservice).
type GoogleServiceAccount = gservice.ServiceAccount

// ParseGoogleServiceAccount checks the service account JSON key shape.
func ParseGoogleServiceAccount(raw string) (GoogleServiceAccount, error) {
	return gservice.ParseServiceAccount(raw)
}

// BuildGoogleJWT makes the signed JWT assertion for a service account with
// domain-wide delegation (scope user list readonly). Pure and tested.
func BuildGoogleJWT(sa GoogleServiceAccount, adminEmail, scope, aud string, now time.Time) (string, error) {
	return gservice.BuildJWT(sa, adminEmail, scope, aud, now)
}

type googleWorkspaceUser struct {
	PrimaryEmail string `json:"primaryEmail"`
	Name         struct {
		GivenName  string `json:"givenName"`
		FamilyName string `json:"familyName"`
		FullName   string `json:"fullName"`
	} `json:"name"`
	Suspended bool `json:"suspended"`
}

// SyncGoogleWorkspace pulls the Workspace directory and adds missing active
// users as employees (matched by lower(email)). It never deletes or changes
// an existing employee. Needs a service account with domain-wide delegation
// for https://www.googleapis.com/auth/admin.directory.user.readonly.
func (s *Service) SyncGoogleWorkspace(ctx context.Context) (map[string]any, error) {
	if err := s.requireConnectorManager(ctx); err != nil {
		return nil, err
	}
	enabled, cfg, secret, err := s.connectorRow(ctx, "google_workspace")
	if err != nil {
		return nil, err
	}
	if !enabled || secret == "" {
		return nil, httpx.BadRequest("Google Workspace connector is disabled or has no key")
	}
	sa, err := ParseGoogleServiceAccount(secret)
	if err != nil {
		return nil, httpx.BadRequest(err.Error())
	}
	const scope = "https://www.googleapis.com/auth/admin.directory.user.readonly"
	tokenURI := sa.TokenURI
	if tokenURI == "" {
		tokenURI = "https://oauth2.googleapis.com/token"
	}
	jwt, err := BuildGoogleJWT(sa, cfg["admin_email"], scope, tokenURI, time.Now())
	if err != nil {
		return nil, httpx.BadRequest("service account key signing failed")
	}
	form := url.Values{}
	form.Set("grant_type", "urn:ietf:params:oauth:grant-type:jwt-bearer")
	form.Set("assertion", jwt)
	client := webhookClient()
	resp, err := client.PostForm(tokenURI, form)
	if err != nil {
		s.markConnectorRun(ctx, "google_workspace", "error", err.Error())
		return nil, httpx.BadRequest("Google token request failed: " + err.Error())
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	resp.Body.Close()
	if resp.StatusCode != 200 {
		msg := fmt.Sprintf("Google token endpoint returned HTTP %d", resp.StatusCode)
		s.markConnectorRun(ctx, "google_workspace", "error", msg)
		return nil, httpx.BadRequest(msg)
	}
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal(body, &tok)
	if tok.AccessToken == "" {
		s.markConnectorRun(ctx, "google_workspace", "error", "no access token")
		return nil, httpx.BadRequest("Google token response has no access token")
	}
	added, skipped, total := 0, 0, 0
	pageToken := ""
	domain := cfg["domain"]
	for page := 0; page < 20; page++ {
		q := url.Values{}
		q.Set("customer", "my_customer")
		q.Set("maxResults", "200")
		if domain != "" {
			q.Set("domain", domain)
		}
		if pageToken != "" {
			q.Set("pageToken", pageToken)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://admin.googleapis.com/admin/directory/v1/users?"+q.Encode(), nil)
		if err != nil {
			return nil, httpx.BadRequest("directory request could not be built")
		}
		req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
		dresp, err := client.Do(req)
		if err != nil {
			s.markConnectorRun(ctx, "google_workspace", "error", err.Error())
			return nil, httpx.BadRequest("Google directory request failed: " + err.Error())
		}
		dbody, _ := io.ReadAll(io.LimitReader(dresp.Body, 4<<20))
		dresp.Body.Close()
		if dresp.StatusCode != 200 {
			msg := fmt.Sprintf("Google directory returned HTTP %d", dresp.StatusCode)
			s.markConnectorRun(ctx, "google_workspace", "error", msg)
			return nil, httpx.BadRequest(msg)
		}
		var list struct {
			Users         []googleWorkspaceUser `json:"users"`
			NextPageToken string                `json:"nextPageToken"`
		}
		if err := json.Unmarshal(dbody, &list); err != nil {
			s.markConnectorRun(ctx, "google_workspace", "error", "directory response not valid JSON")
			return nil, httpx.BadRequest("Google directory response could not be read")
		}
		total += len(list.Users)
		for _, u := range list.Users {
			email := strings.ToLower(strings.TrimSpace(u.PrimaryEmail))
			if u.Suspended || email == "" {
				skipped++
				continue
			}
			first := strings.TrimSpace(u.Name.GivenName)
			last := strings.TrimSpace(u.Name.FamilyName)
			if first == "" {
				first = strings.SplitN(email, "@", 2)[0]
			}
			if last == "" {
				last = "-"
			}
			var exists int
			if err := s.tenant(ctx, func(tx pgx.Tx) error {
				if qerr := tx.QueryRow(ctx, `select count(*) from employees where tenant_id=$1 and lower(email)=$2`, httpx.TenantID(ctx), email).Scan(&exists); qerr != nil {
					return qerr
				}
				if exists > 0 {
					return nil
				}
				_, ierr := tx.Exec(ctx, `insert into employees (tenant_id, first_name, last_name, email, start_date) values ($1,$2,$3,$4,$5::date)`,
					httpx.TenantID(ctx), first, last, email, todayStr())
				return ierr
			}); err != nil {
				return nil, err
			}
			if exists > 0 {
				skipped++
			} else {
				added++
			}
		}
		pageToken = list.NextPageToken
		if pageToken == "" {
			break
		}
	}
	s.markConnectorRun(ctx, "google_workspace", "ok", "")
	_ = s.tenant(ctx, func(tx pgx.Tx) error {
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "connector.sync", "connector", "google_workspace", nil,
			map[string]any{"users": total, "added": added, "skipped": skipped})
	})
	return map[string]any{"kind": "google_workspace", "users": total, "added": added, "skipped": skipped}, nil
}
