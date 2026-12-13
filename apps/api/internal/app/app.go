package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"flow/api/internal/audit"
	"flow/api/internal/auth"
	"flow/api/internal/config"
	"flow/api/internal/db"
	"flow/api/internal/httpx"
	"flow/api/internal/outbox"
)

// Service holds shared dependencies.
type Service struct {
	Store *db.Store
	Cfg   config.Config
}

// Authenticate resolves a session token or API key to (tenant, user, role, actor).
// Tenant always comes from the verified membership row. For API keys it
// also returns the key scopes (nil for sessions).
func (s *Service) Authenticate(ctx context.Context, r *http.Request) (tenantID, userID, role, actor string, scopes []string, err error) {
	raw := bearer(r)
	if raw == "" {
		return "", "", "", "", nil, httpx.Unauthorized("missing token")
	}
	// API key path
	if strings.HasPrefix(raw, "flow_sk_") {
		hash := auth.HashToken(raw)
		err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
			var tid, createdBy string
			var keyScopes []string
			qerr := tx.QueryRow(ctx, `
				select tenant_id, coalesce(created_by::text,''), scopes from api_keys
				where key_hash=$1 and revoked_at is null`, hash).Scan(&tid, &createdBy, &keyScopes)
			if qerr != nil {
				return httpx.Unauthorized("invalid api key")
			}
			tenantID, userID, role, actor = tid, createdBy, "admin", "agent"
			scopes = keyScopes
			_, _ = tx.Exec(ctx, `update api_keys set last_used_at=now() where key_hash=$1`, hash)
			return nil
		})
		return tenantID, userID, role, actor, scopes, err
	}
	// Session path
	hash := auth.HashToken(raw)
	err = s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		var uid, tid, r2 string
		qerr := tx.QueryRow(ctx, `
			select s.user_id, m.tenant_id, m.role
			from sessions s
			join memberships m on m.user_id = s.user_id
			where s.token_hash=$1 and s.revoked_at is null and s.expires_at > now()
			order by m.created_at asc limit 1`, hash).Scan(&uid, &tid, &r2)
		if qerr != nil {
			return httpx.Unauthorized("invalid or expired session")
		}
		userID, tenantID, role, actor = uid, tid, r2, "user"
		return nil
	})
	return tenantID, userID, role, actor, nil, err
}

func bearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}
	if c, err := r.Cookie("flow_token"); err == nil {
		return c.Value
	}
	return ""
}

// Middleware wraps handlers with auth, request ID, and error handling.
func (s *Service) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := httpx.WithRequestID(r.Context(), httpx.NewRequestID())
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		if isPublic(r) {
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		ctid, cuid, role, actor, scopes, err := s.Authenticate(ctx, r)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		// API-key scopes gate the HTTP method: read keys may only read.
		// Session callers (nil scopes) are unaffected.
		need := "read"
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			need = "write"
		}
		if scopes != nil && len(scopes) > 0 {
			probe := httpx.WithAuthScopes(ctx, ctid, cuid, role, actor, scopes)
			if serr := httpx.RequireScope(probe, need); serr != nil {
				httpx.WriteError(w, serr)
				return
			}
		}
		ctx = httpx.WithAuthScopes(ctx, ctid, cuid, role, actor, scopes)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func isPublic(r *http.Request) bool {
	p := r.URL.Path
	switch {
	case p == "/v1/auth/signup", p == "/v1/auth/login",
		p == "/v1/auth/refresh", p == "/v1/auth/logout",
		p == "/v1/auth/forgot", p == "/v1/auth/reset",
		p == "/v1/auth/verify", p == "/v1/auth/mfa/verify":
		return true
	}
	return false
}

// ---------- Identity ----------

type SignupInput struct {
	CompanyName string `json:"company_name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	Name        string `json:"name"`
	// Country and Currency are optional self-serve choices at signup.
	// Empty keeps the defaults (US / USD). No country is forced.
	Country  string `json:"country"`
	Currency string `json:"currency"`
}

// AuthOutput is a session pair. When MFARequired is true, Token and
// Refresh are empty and MFAChallenge must be sent to /v1/auth/mfa/verify
// with the one-time code.
type AuthOutput struct {
	Token        string `json:"token"`
	Refresh      string `json:"refresh"`
	UserID       string `json:"user_id"`
	Email        string `json:"email"`
	TenantID     string `json:"tenant_id"`
	Role         string `json:"role"`
	ExpiresAt    string `json:"expires_at"`
	MFARequired  bool   `json:"mfa_required,omitempty"`
	MFAChallenge string `json:"mfa_challenge,omitempty"`
}

// Signup creates user + tenant + owner membership in one transaction.
func (s *Service) Signup(ctx context.Context, in SignupInput) (AuthOutput, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if email == "" || !strings.Contains(email, "@") {
		return AuthOutput{}, httpx.BadRequest("valid email required")
	}
	if len(in.Password) < 10 {
		return AuthOutput{}, httpx.BadRequest("password must be at least 10 characters")
	}
	if strings.TrimSpace(in.CompanyName) == "" {
		return AuthOutput{}, httpx.BadRequest("company name required")
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return AuthOutput{}, httpx.Internal("hash failed")
	}
	rawTok, tokHash, err := auth.NewToken()
	if err != nil {
		return AuthOutput{}, httpx.Internal("token failed")
	}
	rawRef, refHash, err := auth.NewToken()
	if err != nil {
		return AuthOutput{}, httpx.Internal("token failed")
	}
	var out AuthOutput
	err = s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		var userID, tenantID string
		qerr := tx.QueryRow(ctx, `
			insert into users (email, name, password_hash) values ($1,$2,$3)
			returning id`, email, in.Name, hash).Scan(&userID)
		if qerr != nil {
			var pgErr *pgconn.PgError
			if errors.As(qerr, &pgErr) && pgErr.Code == "23505" {
				return httpx.Conflict("email already registered")
			}
			return qerr
		}
		country := strings.ToUpper(strings.TrimSpace(in.Country))
		if country == "" {
			country = "US"
		}
		currency := strings.ToUpper(strings.TrimSpace(in.Currency))
		if currency == "" {
			currency = "USD"
		}
		slug := auth.Slugify(in.CompanyName)
	// Signup must ALWAYS create a new tenant. On slug conflict, retry
	// with a suffixed slug in a savepoint - never return an existing
	// tenant id (that would give the new user access to another
	// company's data).
		for attempt := 0; ; attempt++ {
			trySlug := slug
			if attempt > 0 {
				trySlug = fmt.Sprintf("%s-%d-%s", slug, attempt, randomSuffix())
			}
			if _, serr := tx.Exec(ctx, "savepoint signup_tenant"); serr != nil {
				return serr
			}
			qerr = tx.QueryRow(ctx, `
				insert into tenants (name, slug, country, currency) values ($1,$2,$3,$4)
				returning id`, in.CompanyName, trySlug, country, currency).Scan(&tenantID)
			if qerr == nil {
				if _, rerr := tx.Exec(ctx, "release savepoint signup_tenant"); rerr != nil {
					return rerr
				}
				break
			}
			var pgErr *pgconn.PgError
			if !errors.As(qerr, &pgErr) || pgErr.Code != "23505" {
				return qerr
			}
			if _, rerr := tx.Exec(ctx, "rollback to savepoint signup_tenant"); rerr != nil {
				return rerr
			}
			if _, rerr := tx.Exec(ctx, "release savepoint signup_tenant"); rerr != nil {
				return rerr
			}
			if attempt >= 5 {
				return httpx.Internal("could not create tenant")
			}
		}
		if _, qerr := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tenantID, userID); qerr != nil {
			return qerr
		}
		if _, qerr := tx.Exec(ctx, `
			insert into memberships (tenant_id, user_id, role) values ($1,$2,'owner')`,
			tenantID, userID); qerr != nil {
			return qerr
		}
		if _, qerr := tx.Exec(ctx, `
			insert into sessions (user_id, token_hash, expires_at, family_id) values ($1,$2, now()+interval '7 days', gen_random_uuid())`,
			userID, refHash); qerr != nil {
			return qerr
		}
		out = AuthOutput{Token: rawTok, Refresh: rawRef, UserID: userID, Email: email, TenantID: tenantID, Role: "owner"}
		// Store access token hash as a session too (short-lived bearer row).
		_, _ = tx.Exec(ctx, `
			insert into sessions (user_id, token_hash, expires_at) values ($1,$2, now()+interval '15 minutes')`,
			userID, tokHash)
		return audit.Write(ctx, tx, tenantID, "auth.signup", "tenant", tenantID, nil,
			map[string]any{"email": email})
	})
	if err != nil {
		return AuthOutput{}, err
	}
	out.ExpiresAt = time.Now().Add(15 * time.Minute).Format(time.RFC3339)
	return out, nil
}

// CreateMember adds a login to the caller's tenant. Admins and owners
// only. The HR owner then links the login to an employee row, which is
// what powers self-service and manager scope checks.
func (s *Service) CreateMember(ctx context.Context, email, name, password, role string) (string, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return "", err
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || !strings.Contains(email, "@") {
		return "", httpx.BadRequest("valid email required")
	}
	if len(password) < 10 {
		return "", httpx.BadRequest("password must be at least 10 characters")
	}
	switch role {
	case "owner", "admin", "manager", "member", "viewer":
	default:
		return "", httpx.BadRequest("role must be owner, admin, manager, member or viewer")
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return "", httpx.Internal("hash failed")
	}
	var userID string
	err = s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `insert into users (email, name, password_hash) values ($1,$2,$3) returning id`, email, name, hash).Scan(&userID)
		if qerr != nil {
			var pgErr *pgconn.PgError
			if errors.As(qerr, &pgErr) && pgErr.Code == "23505" {
				return httpx.Conflict("email already registered")
			}
			return qerr
		}
		if _, qerr := tx.Exec(ctx, `insert into memberships (tenant_id, user_id, role) values ($1,$2,$3)`, httpx.TenantID(ctx), userID, role); qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "member.create", "user", userID, nil, map[string]any{"role": role})
	})
	if err != nil {
		return "", err
	}
	return userID, nil
}

// Login verifies password and returns a fresh session pair. When the
// user has TOTP enabled it returns an MFA challenge instead; the client
// finishes with VerifyMFA. No session is created until MFA passes.
func (s *Service) Login(ctx context.Context, email, password string) (AuthOutput, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var out AuthOutput
	err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		var userID, stored, name string
		qerr := tx.QueryRow(ctx, `select id, coalesce(password_hash,''), name from users where lower(email)=$1`, email).Scan(&userID, &stored, &name)
		if qerr != nil {
			return httpx.Unauthorized("invalid email or password")
		}
		if auth.VerifyPassword(stored, password) != nil {
			return httpx.Unauthorized("invalid email or password")
		}
		var tenantID, role string
		qerr = tx.QueryRow(ctx, `select tenant_id, role from memberships where user_id=$1 order by created_at asc limit 1`, userID).Scan(&tenantID, &role)
		if qerr != nil {
			return httpx.Unauthorized("no membership")
		}
		// MFA gate: TOTP enabled means no session tokens yet.
		var totpOn bool
		_ = tx.QueryRow(ctx, `select totp_enabled from users where id=$1`, userID).Scan(&totpOn)
		if totpOn {
			rawCh, chHash, _ := auth.NewToken()
			if _, qerr := tx.Exec(ctx, `
				insert into sessions (user_id, token_hash, expires_at, kind)
				values ($1,$2, now()+interval '10 minutes', 'mfa_challenge')`, userID, chHash); qerr != nil {
				return qerr
			}
			out = AuthOutput{UserID: userID, Email: email, TenantID: tenantID, Role: role,
				MFARequired: true, MFAChallenge: rawCh}
			return audit.Write(ctx, tx, tenantID, "auth.login_mfa", "user", userID, nil, map[string]any{"email": email})
		}
		if _, qerr := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tenantID, userID); qerr != nil {
			return qerr
		}
		rawTok, tokHash, _ := auth.NewToken()
		rawRef, refHash, _ := auth.NewToken()
		if _, qerr := tx.Exec(ctx, `insert into sessions (user_id, token_hash, expires_at) values ($1,$2,now()+interval '15 minutes')`, userID, tokHash); qerr != nil {
			return qerr
		}
		if _, qerr := tx.Exec(ctx, `insert into sessions (user_id, token_hash, expires_at, family_id) values ($1,$2,now()+interval '7 days', gen_random_uuid())`, userID, refHash); qerr != nil {
			return qerr
		}
		out = AuthOutput{Token: rawTok, Refresh: rawRef, UserID: userID, Email: email, TenantID: tenantID, Role: role}
		return audit.Write(ctx, tx, tenantID, "auth.login", "user", userID, nil, map[string]any{"email": email})
	})
	if err != nil {
		return AuthOutput{}, err
	}
	out.ExpiresAt = time.Now().Add(15 * time.Minute).Format(time.RFC3339)
	return out, nil
}

// issueSession creates a fresh access+refresh pair for userID in family.
// Caller holds the tx and has set tenant/user config.
func issueSession(ctx context.Context, tx pgx.Tx, userID, familyID string) (string, string, error) {
	rawTok, tokHash, err := auth.NewToken()
	if err != nil {
		return "", "", err
	}
	rawRef, refHash, err := auth.NewToken()
	if err != nil {
		return "", "", err
	}
	if _, err := tx.Exec(ctx, `insert into sessions (user_id, token_hash, expires_at) values ($1,$2,now()+interval '15 minutes')`, userID, tokHash); err != nil {
		return "", "", err
	}
	if familyID == "" {
		_, err = tx.Exec(ctx, `insert into sessions (user_id, token_hash, expires_at, family_id) values ($1,$2,now()+interval '7 days', gen_random_uuid())`, userID, refHash)
	} else {
		_, err = tx.Exec(ctx, `insert into sessions (user_id, token_hash, expires_at, family_id) values ($1,$2,now()+interval '7 days', $3)`, userID, refHash, familyID)
	}
	return rawTok, rawRef, err
}

// loadIdentity returns tenant, role, email for a user (earliest membership).
func loadIdentity(ctx context.Context, tx pgx.Tx, userID string) (string, string, string, error) {
	var tenantID, role, email string
	if err := tx.QueryRow(ctx, `select tenant_id::text, role from memberships where user_id=$1 order by created_at asc limit 1`, userID).Scan(&tenantID, &role); err != nil {
		return "", "", "", err
	}
	_ = tx.QueryRow(ctx, `select email from users where id=$1`, userID).Scan(&email)
	return tenantID, role, email, nil
}

// VerifyMFA completes a login challenged for TOTP. Code may be a TOTP
// code or a one-time recovery code. The challenge is single-use.
func (s *Service) VerifyMFA(ctx context.Context, challenge, code string) (AuthOutput, error) {
	hash := auth.HashToken(challenge)
	var out AuthOutput
	err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		var userID string
		qerr := tx.QueryRow(ctx, `
			select user_id::text from sessions
			where token_hash=$1 and kind='mfa_challenge' and revoked_at is null and expires_at > now()`, hash).Scan(&userID)
		if qerr != nil {
			return httpx.Unauthorized("invalid or expired MFA challenge")
		}
		var secret string
		var enabled bool
		_ = tx.QueryRow(ctx, `select totp_secret, totp_enabled from users where id=$1`, userID).Scan(&secret, &enabled)
		ok := enabled && secret != "" && auth.VerifyTOTP(secret, code)
		if !ok {
			// Try a recovery code.
			rows, rerr := tx.Query(ctx, `select id, code_hash from totp_recovery_codes where user_id=$1 and used_at is null`, userID)
			if rerr == nil {
				defer rows.Close()
				var hit string
				for rows.Next() {
					var id, ch string
					if err := rows.Scan(&id, &ch); err == nil && auth.RecoveryMatches(code, ch) {
						hit = id
					}
				}
				rows.Close()
				if hit != "" {
					_, _ = tx.Exec(ctx, `update totp_recovery_codes set used_at=now() where id=$1`, hit)
					ok = true
				}
			}
		}
		if !ok {
			return httpx.Unauthorized("invalid MFA code")
		}
		_, _ = tx.Exec(ctx, `update sessions set revoked_at=now() where token_hash=$1`, hash)
		tenantID, role, email, lerr := loadIdentity(ctx, tx, userID)
		if lerr != nil {
			return httpx.Unauthorized("no membership")
		}
		if _, qerr := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tenantID, userID); qerr != nil {
			return qerr
		}
		rawTok, rawRef, ierr := issueSession(ctx, tx, userID, "")
		if ierr != nil {
			return ierr
		}
		out = AuthOutput{Token: rawTok, Refresh: rawRef, UserID: userID, Email: email, TenantID: tenantID, Role: role}
		return audit.Write(ctx, tx, tenantID, "auth.mfa_verified", "user", userID, nil, nil)
	})
	if err != nil {
		return AuthOutput{}, err
	}
	out.ExpiresAt = time.Now().Add(15 * time.Minute).Format(time.RFC3339)
	return out, nil
}

// EnrollMFA starts TOTP enrollment for the caller. The secret is stored
// but not enabled until ConfirmMFA proves the user can generate codes.
func (s *Service) EnrollMFA(ctx context.Context) (string, error) {
	userID := httpx.UserID(ctx)
	secret, err := auth.NewTOTPSecret()
	if err != nil {
		return "", httpx.Internal("secret failed")
	}
	err = s.Store.WithUser(ctx, userID, func(tx pgx.Tx) error {
		_, qerr := tx.Exec(ctx, `update users set totp_secret=$2, totp_enabled=false where id=$1`, userID, secret)
		return qerr
	})
	if err != nil {
		return "", err
	}
	return secret, nil
}

// ConfirmMFA enables TOTP after a valid code and returns one-time
// recovery codes (shown once; only hashes are stored).
func (s *Service) ConfirmMFA(ctx context.Context, code string) ([]string, error) {
	userID := httpx.UserID(ctx)
	codes, err := auth.NewRecoveryCodes()
	if err != nil {
		return nil, httpx.Internal("recovery codes failed")
	}
	err = s.Store.WithUser(ctx, userID, func(tx pgx.Tx) error {
		var secret string
		var enabled bool
		qerr := tx.QueryRow(ctx, `select totp_secret, totp_enabled from users where id=$1`, userID).Scan(&secret, &enabled)
		if qerr != nil || secret == "" {
			return httpx.BadRequest("start enrollment first")
		}
		if !auth.VerifyTOTP(secret, code) {
			return httpx.Unauthorized("invalid TOTP code")
		}
		if _, qerr := tx.Exec(ctx, `update users set totp_enabled=true where id=$1`, userID); qerr != nil {
			return qerr
		}
		_, _ = tx.Exec(ctx, `delete from totp_recovery_codes where user_id=$1`, userID)
		for _, c := range codes {
			if _, qerr := tx.Exec(ctx, `insert into totp_recovery_codes (user_id, code_hash) values ($1,$2)`, userID, auth.HashRecoveryCode(c)); qerr != nil {
				return qerr
			}
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "auth.mfa_enrolled", "user", userID, nil, nil)
	})
	if err != nil {
		return nil, err
	}
	return codes, nil
}

// DisableMFA turns TOTP off for the caller after a valid code.
func (s *Service) DisableMFA(ctx context.Context, code string) error {
	userID := httpx.UserID(ctx)
	return s.Store.WithUser(ctx, userID, func(tx pgx.Tx) error {
		var secret string
		var enabled bool
		qerr := tx.QueryRow(ctx, `select totp_secret, totp_enabled from users where id=$1`, userID).Scan(&secret, &enabled)
		if qerr != nil || !enabled || secret == "" || !auth.VerifyTOTP(secret, code) {
			return httpx.Unauthorized("invalid TOTP code")
		}
		if _, qerr := tx.Exec(ctx, `update users set totp_secret='', totp_enabled=false where id=$1`, userID); qerr != nil {
			return qerr
		}
		_, _ = tx.Exec(ctx, `update sessions set revoked_at=now() where user_id=$1 and kind='mfa_challenge' and revoked_at is null`, userID)
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "auth.mfa_disabled", "user", userID, nil, nil)
	})
}

// RevokeAllSessions signs the caller out everywhere (all devices).
func (s *Service) RevokeAllSessions(ctx context.Context) error {
	userID := httpx.UserID(ctx)
	return s.Store.WithUser(ctx, userID, func(tx pgx.Tx) error {
		_, qerr := tx.Exec(ctx, `update sessions set revoked_at=now() where user_id=$1 and revoked_at is null`, userID)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "auth.revoke_all", "user", userID, nil, nil)
	})
}

// Refresh rotates a refresh token inside its session family. Reuse of a
// revoked token revokes the whole family (token-theft signal).
func (s *Service) Refresh(ctx context.Context, refresh string) (AuthOutput, error) {
	hash := auth.HashToken(refresh)
	var out AuthOutput
	err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		var userID, familyID string
		var revoked bool
		qerr := tx.QueryRow(ctx, `select user_id::text, coalesce(family_id::text,''), revoked_at is not null from sessions where token_hash=$1`, hash).Scan(&userID, &familyID, &revoked)
		if qerr != nil {
			return httpx.Unauthorized("invalid refresh token")
		}
		if revoked {
			// Reuse detected: revoke the whole family when known.
			if familyID != "" {
				_, _ = tx.Exec(ctx, `update sessions set revoked_at=now() where family_id=$1 and revoked_at is null`, familyID)
			} else {
				_, _ = tx.Exec(ctx, `update sessions set revoked_at=now() where user_id=$1 and revoked_at is null`, userID)
			}
			return httpx.Unauthorized("refresh token reuse detected")
		}
		tenantID, role, email, lerr := loadIdentity(ctx, tx, userID)
		if lerr != nil {
			return httpx.Unauthorized("no membership")
		}
		if _, qerr := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tenantID, userID); qerr != nil {
			return qerr
		}
		rawTok, tokHash, _ := auth.NewToken()
		rawRef, refHash, _ := auth.NewToken()
		// Mark the chain: old row points at its replacement, same family.
		if _, qerr := tx.Exec(ctx, `update sessions set revoked_at=now(), replaced_by_hash=$2 where token_hash=$1`, hash, refHash); qerr != nil {
			return qerr
		}
		_, _ = tx.Exec(ctx, `insert into sessions (user_id, token_hash, expires_at) values ($1,$2,now()+interval '15 minutes')`, userID, tokHash)
		if familyID == "" {
			_, _ = tx.Exec(ctx, `insert into sessions (user_id, token_hash, expires_at, family_id) values ($1,$2,now()+interval '7 days', gen_random_uuid())`, userID, refHash)
		} else {
			_, _ = tx.Exec(ctx, `insert into sessions (user_id, token_hash, expires_at, family_id) values ($1,$2,now()+interval '7 days', $3)`, userID, refHash, familyID)
		}
		out = AuthOutput{Token: rawTok, Refresh: rawRef, UserID: userID, Email: email, TenantID: tenantID, Role: role}
		return nil
	})
	if err != nil {
		return AuthOutput{}, err
	}
	out.ExpiresAt = time.Now().Add(15 * time.Minute).Format(time.RFC3339)
	return out, nil
}

// ListMemberships returns tenants for the current user (for the switcher).
func (s *Service) ListMemberships(ctx context.Context) ([]map[string]any, error) {
	userID := httpx.UserID(ctx)
	var rows []map[string]any
	err := s.Store.WithUser(ctx, userID, func(tx pgx.Tx) error {
		r, err := tx.Query(ctx, `
			select m.tenant_id, t.name, t.slug, t.country, t.currency, m.role
			from memberships m join tenants t on t.id=m.tenant_id
			where m.user_id=$1 order by m.created_at`, userID)
		if err != nil {
			return err
		}
		defer r.Close()
		for r.Next() {
			var tid, name, slug, country, cur, role string
			if err := r.Scan(&tid, &name, &slug, &country, &cur, &role); err != nil {
				return err
			}
			rows = append(rows, map[string]any{"tenant_id": tid, "name": name, "slug": slug, "country": country, "currency": cur, "role": role})
		}
		return r.Err()
	})
	return rows, err
}

// ListMembers returns the tenant member list for Settings. Admin and
// owner only, tenant-scoped by RLS + explicit tenant filter.
func (s *Service) ListMembers(ctx context.Context) ([]map[string]any, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return nil, err
	}
	var rows []map[string]any
	err := s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		r, err := tx.Query(ctx, `
			select m.user_id::text, coalesce(u.email,''), coalesce(u.name,''), m.role, coalesce(m.employee_id::text,'')
			from memberships m join users u on u.id = m.user_id
			where m.tenant_id = $1 order by m.created_at`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer r.Close()
		for r.Next() {
			var uid, email, name, role, empID string
			if err := r.Scan(&uid, &email, &name, &role, &empID); err != nil {
				return err
			}
			rows = append(rows, map[string]any{"user_id": uid, "email": email, "name": name, "role": role, "employee_id": empID})
		}
		return r.Err()
	})
	if rows == nil {
		rows = []map[string]any{}
	}
	return rows, err
}

// ListAPIKeys returns tenant keys without hashes for Settings.
func (s *Service) ListAPIKeys(ctx context.Context) ([]map[string]any, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return nil, err
	}
	var rows []map[string]any
	err := s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		r, err := tx.Query(ctx, `
			select id::text, name, scopes, created_at, last_used_at, revoked_at is not null
			from api_keys where tenant_id = $1 order by created_at desc`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer r.Close()
		for r.Next() {
			var id, name string
			var scopes []string
			var createdAt string
			var lastUsed *string
			var revoked bool
			if err := r.Scan(&id, &name, &scopes, &createdAt, &lastUsed, &revoked); err != nil {
				return err
			}
			if scopes == nil {
				scopes = []string{}
			}
			m := map[string]any{"id": id, "name": name, "scopes": scopes, "created_at": createdAt, "revoked": revoked}
			if lastUsed != nil {
				m["last_used_at"] = *lastUsed
			}
			rows = append(rows, m)
		}
		return r.Err()
	})
	if rows == nil {
		rows = []map[string]any{}
	}
	return rows, err
}

// RevokeAPIKey revokes one tenant key. Admin and owner only.
func (s *Service) RevokeAPIKey(ctx context.Context, id string) error {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	return s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), func(tx pgx.Tx) error {
		ct, err := tx.Exec(ctx, `update api_keys set revoked_at = now() where id = $1 and tenant_id = $2 and revoked_at is null`, id, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		if ct.RowsAffected() == 0 {
			return httpx.BadRequest("key not found")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "api_key.revoke", "api_key", id, nil, nil)
	})
}

// MFAStatus reports whether TOTP is enabled for the caller.
func (s *Service) MFAStatus(ctx context.Context) (bool, error) {
	userID := httpx.UserID(ctx)
	var enabled bool
	err := s.Store.WithUser(ctx, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select totp_enabled from users where id = $1`, userID).Scan(&enabled)
	})
	return enabled, err
}

// MeProfile returns the caller's email and display name for Account settings.
func (s *Service) MeProfile(ctx context.Context) (map[string]any, error) {
	userID := httpx.UserID(ctx)
	var email, name string
	err := s.Store.WithUser(ctx, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select coalesce(email,''), coalesce(name,'') from users where id = $1`, userID).Scan(&email, &name)
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"user_id": userID, "email": email, "name": name, "tenant_id": httpx.TenantID(ctx), "role": httpx.Role(ctx)}, nil
}

// ForgotPassword queues a reset email via the outbox (no account leak).
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	return s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		var userID string
		err := tx.QueryRow(ctx, `select id::text from users where lower(email)=$1`, email).Scan(&userID)
		if err != nil {
			return nil // do not leak existence
		}
		raw, hash, _ := auth.NewToken()
		_, _ = tx.Exec(ctx, `insert into auth_tokens (user_id, kind, token_hash, expires_at) values ($1,'password_reset',$2,now()+interval '1 hour')`, userID, hash)
		return outbox.Enqueue(ctx, tx, "", "email", map[string]any{
			"to": email, "subject": "Reset your Flow password",
			"body": fmt.Sprintf("Reset link token: %s (expires in 1 hour)", raw),
		}, "reset:"+hash)
	})
}

// ResetPassword sets a new password from a reset token.
func (s *Service) ResetPassword(ctx context.Context, token, password string) error {
	if len(password) < 10 {
		return httpx.BadRequest("password must be at least 10 characters")
	}
	hash := auth.HashToken(token)
	newHash, err := auth.HashPassword(password)
	if err != nil {
		return httpx.Internal("hash failed")
	}
	return s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		var userID string
		qerr := tx.QueryRow(ctx, `
			select user_id from auth_tokens
			where token_hash=$1 and kind='password_reset' and used_at is null and expires_at > now()`,
			hash).Scan(&userID)
		if qerr != nil {
			return httpx.BadRequest("invalid or expired token")
		}
		_, _ = tx.Exec(ctx, `update users set password_hash=$2 where id=$1`, userID, newHash)
		_, _ = tx.Exec(ctx, `update auth_tokens set used_at=now() where token_hash=$1`, hash)
		_, _ = tx.Exec(ctx, `update sessions set revoked_at=now() where user_id=$1 and revoked_at is null`, userID)
		return nil
	})
}

// CreateAPIKey creates a scoped key. Raw key is returned once.
func (s *Service) CreateAPIKey(ctx context.Context, name string, scopes []string) (string, string, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return "", "", err
	}
	raw, hash, err := auth.NewAPIKey()
	if err != nil {
		return "", "", httpx.Internal("key failed")
	}
	tenantID := httpx.TenantID(ctx)
	userID := httpx.UserID(ctx)
	var id string
	err = s.Store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			insert into api_keys (tenant_id, name, key_hash, scopes, created_by)
			values ($1,$2,$3,$4,nullif($5,'')::uuid) returning id`,
			tenantID, name, hash, scopes, userID).Scan(&id)
		if qerr != nil {
			return qerr
		}
		return audit.Write(ctx, tx, tenantID, "api_key.create", "api_key", id, nil, map[string]any{"name": name})
	})
	return id, raw, err
}

// randomSuffix returns 8 hex chars for slug disambiguation.
func randomSuffix() string {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "x"
	}
	return hex.EncodeToString(b)
}
