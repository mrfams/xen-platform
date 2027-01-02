package payroll

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
)

// ---------- Approval limits and separation of duties (14) ----------
// One settings row per tenant. Money limit 0 = no limit. A second
// approver is required over the limit. The assistant may prepare up
// to agent_max_cents only; approval and posting always need a person
// (service enforced). The person who prepared a run cannot approve
// the same run (separation of duties, always on).

type ApprovalLimitsInput struct {
	LimitCents     int64 `json:"limit_cents"`
	SecondApprover bool  `json:"second_approver"`
	AgentMaxCents  int64 `json:"agent_max_cents"`
}

type ApprovalLimitsView struct {
	LimitCents     int64 `json:"limit_cents"`
	SecondApprover bool  `json:"second_approver"`
	AgentMaxCents  int64 `json:"agent_max_cents"`
	HasRow         bool  `json:"has_row"`
}

// approvalDecision is pure: given run gross total, limits, actor
// type, preparer and approver ids, decide whether approval may
// proceed and whether a second approver is needed.
func approvalDecision(totalGross int64, lim ApprovalLimitsView, actorType, preparerID, approverID string, secondApproverID string) (needSecond bool, err error) {
	if actorType == "agent" {
		return false, fmt.Errorf("the assistant cannot approve pay. A person in your company must approve it.")
	}
	if preparerID != "" && approverID != "" && preparerID == approverID {
		return false, fmt.Errorf("the person who prepared this run cannot approve it. Another manager must approve.")
	}
	if lim.LimitCents > 0 && totalGross > lim.LimitCents && lim.SecondApprover {
		if secondApproverID == "" {
			return true, fmt.Errorf("this run is over the approval limit. A second manager must also approve it.")
		}
		if secondApproverID == approverID || secondApproverID == preparerID {
			return true, fmt.Errorf("the second approver must be a different person from the preparer and the first approver.")
		}
	}
	return lim.LimitCents > 0 && totalGross > lim.LimitCents && lim.SecondApprover, nil
}

// agentPrepareAllowed is pure: the assistant may prepare runs up to
// the tenant bound. 0 bound = prepare always allowed (approval and
// posting still need a person). Never allows approval.
func agentPrepareAllowed(totalGross int64, lim ApprovalLimitsView) bool {
	if lim.AgentMaxCents <= 0 {
		return true
	}
	return totalGross <= lim.AgentMaxCents
}

func (s *Service) GetApprovalLimits(ctx context.Context) (ApprovalLimitsView, error) {
	tenantID := httpx.TenantID(ctx)
	var v ApprovalLimitsView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			select limit_cents, second_approver, agent_max_cents
			from payroll_approval_limits where tenant_id=$1`, tenantID).
			Scan(&v.LimitCents, &v.SecondApprover, &v.AgentMaxCents)
		if err != nil {
			return nil // no row = defaults, all zero/false
		}
		v.HasRow = true
		return nil
	})
	return v, err
}

func (s *Service) SetApprovalLimits(ctx context.Context, in ApprovalLimitsInput) (ApprovalLimitsView, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return ApprovalLimitsView{}, err
	}
	if httpx.ActorType(ctx) == "agent" {
		return ApprovalLimitsView{}, httpx.Forbidden("the assistant cannot change pay settings. A person must do it.")
	}
	if in.LimitCents < 0 || in.AgentMaxCents < 0 {
		return ApprovalLimitsView{}, httpx.BadRequest("limits cannot be negative")
	}
	tenantID := httpx.TenantID(ctx)
	userID := httpx.UserID(ctx)
	var v ApprovalLimitsView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into payroll_approval_limits (tenant_id, limit_cents, second_approver, agent_max_cents, updated_by)
			values ($1,$2,$3,$4,nullif($5,'')::uuid)
			on conflict (tenant_id) do update set
			  limit_cents=excluded.limit_cents, second_approver=excluded.second_approver,
			  agent_max_cents=excluded.agent_max_cents, updated_by=excluded.updated_by, updated_at=now()`,
			tenantID, in.LimitCents, in.SecondApprover, in.AgentMaxCents, userID)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, tenantID, "payroll.approval_limits.set", "tenant", tenantID, nil,
			map[string]any{"limit_cents": in.LimitCents, "second_approver": in.SecondApprover, "agent_max_cents": in.AgentMaxCents})
	})
	if err == nil {
		v = ApprovalLimitsView{LimitCents: in.LimitCents, SecondApprover: in.SecondApprover, AgentMaxCents: in.AgentMaxCents, HasRow: true}
	}
	return v, err
}

// ---------- Field encryption for bank details (21) ----------
// Bank account/routing details are sealed with AES-GCM using the
// XEEM_FIELD_KEY environment variable (32 bytes hex or 44 chars
// base64). When the key is absent, values stay masked-only: the
// service still refuses to show full details. Key versions are
// recorded in payroll_field_keys; key bytes never touch the database.

func fieldKey() ([]byte, int, error) {
	raw := strings.TrimSpace(os.Getenv("XEEM_FIELD_KEY"))
	if raw == "" {
		return nil, 0, fmt.Errorf("not configured")
	}
	if len(raw) == 64 {
		if b, err := hex.DecodeString(raw); err == nil && len(b) == 32 {
			return b, 1, nil
		}
	}
	if b, err := base64.StdEncoding.DecodeString(raw); err == nil && len(b) == 32 {
		return b, 1, nil
	}
	if len(raw) == 32 {
		return []byte(raw), 1, nil
	}
	return nil, 0, fmt.Errorf("XEEM_FIELD_KEY must be 32 bytes (64 hex chars, 44 base64 chars, or 32 chars)")
}

// sealField encrypts one sensitive value. Returns version-prefixed
// ciphertext "v1:<base64 nonce+ciphertext>". Pure except randomness.
func sealField(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	key, ver, err := fieldKey()
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	ct := gcm.Seal(nil, nonce, []byte(plain), nil)
	out := append(nonce, ct...)
	return fmt.Sprintf("v%d:%s", ver, base64.StdEncoding.EncodeToString(out)), nil
}

// openField decrypts a sealed value. Wrong key = error, never
// partial plaintext.
func openField(sealed string) (string, error) {
	if sealed == "" {
		return "", nil
	}
	parts := strings.SplitN(sealed, ":", 2)
	if len(parts) != 2 || !strings.HasPrefix(parts[0], "v") {
		return "", fmt.Errorf("bad sealed value format")
	}
	key, _, err := fieldKey()
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	ns := gcm.NonceSize()
	if len(raw) < ns {
		return "", fmt.Errorf("sealed value too short")
	}
	pt, err := gcm.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		return "", err
	}
	return string(pt), nil
}

// maskAccount returns the display-safe form: last 4 visible, rest
// hidden. Full details are never returned to screens or the agent.
func maskAccount(account string) string {
	a := strings.TrimSpace(account)
	if len(a) <= 4 {
		return a
	}
	return strings.Repeat("*", len(a)-4) + a[len(a)-4:]
}

// ---------- Tax treatment guard (4) ----------
// A component may never declare itself tax-exempt to bypass the
// pack. The service rejects tax-exempt flags on user components
// unless the pack names that component code as exempt.

func guardTaxTreatment(componentCode string, wantsExempt bool, packExempt map[string]bool) error {
	if !wantsExempt {
		return nil
	}
	if packExempt != nil && packExempt[componentCode] {
		return nil
	}
	return fmt.Errorf("a component cannot mark itself tax-exempt. Only the country tax pack can exempt a component: %s", componentCode)
}

// ---------- Retention policy (21) ----------

type RetentionInput struct {
	RetentionMonths int    `json:"retention_months"`
	LegalHold       bool   `json:"legal_hold"`
	Note            string `json:"note"`
}

type RetentionView struct {
	RetentionMonths int    `json:"retention_months"`
	LegalHold       bool   `json:"legal_hold"`
	Note            string `json:"note"`
	HasRow          bool   `json:"has_row"`
}

// retentionAllowsPurge is pure: purge is allowed only with a policy
// row, no legal hold, and the record older than the window.
func retentionAllowsPurge(p RetentionView, recordAgeMonths int) bool {
	if !p.HasRow || p.LegalHold {
		return false
	}
	if p.RetentionMonths < 1 {
		return false
	}
	return recordAgeMonths > p.RetentionMonths
}

func (s *Service) GetRetention(ctx context.Context) (RetentionView, error) {
	tenantID := httpx.TenantID(ctx)
	var v RetentionView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			select retention_months, legal_hold, note from payroll_retention_policies where tenant_id=$1`, tenantID).
			Scan(&v.RetentionMonths, &v.LegalHold, &v.Note)
		if err != nil {
			return nil
		}
		v.HasRow = true
		return nil
	})
	return v, err
}

func (s *Service) SetRetention(ctx context.Context, in RetentionInput) (RetentionView, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return RetentionView{}, err
	}
	if httpx.ActorType(ctx) == "agent" {
		return RetentionView{}, httpx.Forbidden("the assistant cannot change pay settings. A person must do it.")
	}
	if in.RetentionMonths < 1 {
		return RetentionView{}, httpx.BadRequest("retention_months must be at least 1")
	}
	tenantID := httpx.TenantID(ctx)
	userID := httpx.UserID(ctx)
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into payroll_retention_policies (tenant_id, retention_months, legal_hold, note, updated_by)
			values ($1,$2,$3,$4,nullif($5,'')::uuid)
			on conflict (tenant_id) do update set
			  retention_months=excluded.retention_months, legal_hold=excluded.legal_hold,
			  note=excluded.note, updated_by=excluded.updated_by, updated_at=now()`,
			tenantID, in.RetentionMonths, in.LegalHold, in.Note, userID)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, tenantID, "payroll.retention.set", "tenant", tenantID, nil,
			map[string]any{"retention_months": in.RetentionMonths, "legal_hold": in.LegalHold})
	})
	if err != nil {
		return RetentionView{}, err
	}
	return RetentionView{RetentionMonths: in.RetentionMonths, LegalHold: in.LegalHold, Note: in.Note, HasRow: true}, nil
}

// RecordFieldKeyVersion stores which key version protects a field.
// Called when the server seals bank details for a tenant.
func (s *Service) RecordFieldKeyVersion(ctx context.Context, fieldName string, version int) error {
	if version < 1 {
		version = 1
	}
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into payroll_field_keys (tenant_id, field_name, key_version)
			values ($1,$2,$3) on conflict do nothing`, tenantID, fieldName, version)
		return err
	})
}

// SealFieldValue encrypts one sensitive value with the server field
// key (AES-GCM). Used for bank account/routing numbers. Key bytes
// never leave the server environment.
func SealFieldValue(plain string) (string, error) { return sealField(plain) }

// OpenFieldValue decrypts a sealed value server-side (payment file
// building only). Never used to return full values to screens.
func OpenFieldValue(sealed string) (string, error) { return openField(sealed) }

// FieldKeyVersion returns the configured key version (1).
func FieldKeyVersion() int {
	_, ver, err := fieldKey()
	if err != nil {
		return 1
	}
	return ver
}
