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
// Tenant always comes from the verified membership row.
func (s *Service) Authenticate(ctx context.Context, r *http.Request) (tenantID, userID, role, actor string, err error) {
	raw := bearer(r)
	if raw == "" {
		return "", "", "", "", httpx.Unauthorized("missing token")
	}
	// API key path
	if strings.HasPrefix(raw, "flow_sk_") {
		hash := auth.HashToken(raw)
		err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
			var tid, createdBy string
			var scopes []string
			qerr := tx.QueryRow(ctx, `
				select tenant_id, coalesce(created_by::text,''), scopes from api_keys
				where key_hash=$1 and revoked_at is null`, hash).Scan(&tid, &createdBy, &scopes)
			if qerr != nil {
				return httpx.Unauthorized("invalid api key")
			}
			tenantID, userID, role, actor = tid, createdBy, "admin", "agent"
			_, _ = tx.Exec(ctx, `update api_keys set last_used_at=now() where key_hash=$1`, hash)
			return nil
		})
		return tenantID, userID, role, actor, err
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
	return tenantID, userID, role, actor, err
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
		ctid, cuid, role, actor, err := s.Authenticate(ctx, r)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		ctx = httpx.WithAuth(ctx, ctid, cuid, role, actor)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func isPublic(r *http.Request) bool {
	p := r.URL.Path
	switch {
	case p == "/v1/auth/signup", p == "/v1/auth/login",
		p == "/v1/auth/refresh", p == "/v1/auth/logout",
		p == "/v1/auth/forgot", p == "/v1/auth/reset",
		p == "/v1/auth/verify":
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

type AuthOutput struct {
	Token     string `json:"token"`
	Refresh   string `json:"refresh"`
	UserID    string `json:"user_id"`
	Email     string `json:"email"`
	TenantID  string `json:"tenant_id"`
	Role      string `json:"role"`
	ExpiresAt string `json:"expires_at"`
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
			insert into sessions (user_id, token_hash, expires_at) values ($1,$2, now()+interval '7 days')`,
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

// Login verifies password and returns a fresh session pair.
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
		if _, qerr := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tenantID, userID); qerr != nil {
			return qerr
		}
		rawTok, tokHash, _ := auth.NewToken()
		rawRef, refHash, _ := auth.NewToken()
		if _, qerr := tx.Exec(ctx, `insert into sessions (user_id, token_hash, expires_at) values ($1,$2,now()+interval '15 minutes')`, userID, tokHash); qerr != nil {
			return qerr
		}
		if _, qerr := tx.Exec(ctx, `insert into sessions (user_id, token_hash, expires_at) values ($1,$2,now()+interval '7 days')`, userID, refHash); qerr != nil {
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

// Refresh rotates a refresh token. Reuse of a revoked token fails closed.
func (s *Service) Refresh(ctx context.Context, refresh string) (AuthOutput, error) {
	hash := auth.HashToken(refresh)
	var out AuthOutput
	err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		var userID string
		var revoked bool
		qerr := tx.QueryRow(ctx, `select user_id, revoked_at is not null from sessions where token_hash=$1`, hash).Scan(&userID, &revoked)
		if qerr != nil {
			return httpx.Unauthorized("invalid refresh token")
		}
		if revoked {
			// Reuse detected: revoke everything for this user.
			_, _ = tx.Exec(ctx, `update sessions set revoked_at=now() where user_id=$1 and revoked_at is null`, userID)
			return httpx.Unauthorized("refresh token reuse detected")
		}
		if _, qerr := tx.Exec(ctx, `update sessions set revoked_at=now() where token_hash=$1`, hash); qerr != nil {
			return qerr
		}
		var tenantID, role, email string
		_ = tx.QueryRow(ctx, `select tenant_id, role from memberships where user_id=$1 order by created_at asc limit 1`, userID).Scan(&tenantID, &role)
		_ = tx.QueryRow(ctx, `select email from users where id=$1`, userID).Scan(&email)
		rawTok, tokHash, _ := auth.NewToken()
		rawRef, refHash, _ := auth.NewToken()
		_, _ = tx.Exec(ctx, `insert into sessions (user_id, token_hash, expires_at) values ($1,$2,now()+interval '15 minutes')`, userID, tokHash)
		_, _ = tx.Exec(ctx, `insert into sessions (user_id, token_hash, expires_at) values ($1,$2,now()+interval '7 days')`, userID, refHash)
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
