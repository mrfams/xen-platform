package app

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"xeem/api/internal/audit"
	"xeem/api/internal/auth"
	"xeem/api/internal/config"
	"xeem/api/internal/db"
	"xeem/api/internal/httpx"
	"xeem/api/internal/outbox"
	"xeem/api/internal/sessioncache"
)

// Service holds shared dependencies.
type Service struct {
	Store *db.Store
	Cfg   config.Config
	// Sessions is the shared Redis session cache. Nil means DB only.
	Sessions *sessioncache.Cache
}

// Authenticate resolves a session token or API key to (tenant, user, role, actor).
// The organization comes from the session's active organization when the
// membership is active, else the user's oldest active membership. For API
// keys it also returns the key scopes (nil for sessions).
func (s *Service) Authenticate(ctx context.Context, r *http.Request) (tenantID, userID, role, actor string, scopes []string, err error) {
	raw := bearer(r)
	if raw == "" {
		return "", "", "", "", nil, httpx.Unauthorized("missing token")
	}
	// SCIM bearer token path. Tokens are tenant-scoped and only work on
	// /scim/v2 routes; the middleware enforces that below.
	if strings.HasPrefix(raw, "xeem_scim_") {
		hash := auth.HashToken(raw)
		err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
			var tid, createdBy, tokenID string
			if _, err := tx.Exec(ctx, `select set_config('app.scim_token_hash', $1, true)`, hash); err != nil {
				return err
			}
			qerr := tx.QueryRow(ctx, `
				select k.id::text, k.tenant_id, coalesce(k.created_by::text,'') from scim_tokens k
				join tenants t on t.id=k.tenant_id
				where k.token_hash=$1 and k.revoked_at is null
				  and coalesce(t.status,'active')='active'`, hash).Scan(&tokenID, &tid, &createdBy)
			if qerr != nil {
				return httpx.Unauthorized("invalid scim token")
			}
			tenantID, userID, role, actor = tid, createdBy, "admin", "scim"
			if _, err := tx.Exec(ctx, `update scim_tokens set last_used_at=now() where token_hash=$1`, hash); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)`, tid, createdBy); err != nil {
				return err
			}
			auditCtx := httpx.WithAuth(ctx, tid, createdBy, "admin", "scim")
			return audit.Write(auditCtx, tx, tid, "scim.token_use", "scim_token", tokenID, nil,
				map[string]any{"method": r.Method, "path": r.URL.Path})
		})
		return tenantID, userID, role, actor, nil, err
	}
	// API key path (accept legacy flow_sk_ keys too)
	if strings.HasPrefix(raw, "xeem_sk_") || strings.HasPrefix(raw, "flow_sk_") {
		hash := auth.HashToken(raw)
		err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
			var tid, createdBy string
			var keyScopes []string
			qerr := tx.QueryRow(ctx, `
				select k.tenant_id, coalesce(k.created_by::text,''), k.scopes from api_keys k
				join tenants t on t.id=k.tenant_id
				where k.key_hash=$1 and k.revoked_at is null and coalesce(t.status,'active')='active'`, hash).Scan(&tid, &createdBy, &keyScopes)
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
	// A logout on another replica marks the token revoked in Redis before
	// the DB update is visible here. Check that first.
	if s.Sessions != nil {
		if revoked, rerr := s.Sessions.IsRevoked(ctx, hash); rerr == nil && revoked {
			return "", "", "", "", nil, httpx.Unauthorized("invalid or expired session")
		}
		if e, ok := s.Sessions.Get(ctx, hash); ok {
			return e.TenantID, e.UserID, e.Role, "user", nil, nil
		}
	}
	err = s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		var uid, tid string
		qerr := tx.QueryRow(ctx, `
			select s.user_id::text, coalesce(s.tenant_id::text,'')
			from sessions s
			where s.token_hash=$1 and s.revoked_at is null and s.expires_at > now() and s.kind='session'`, hash).Scan(&uid, &tid)
		if qerr != nil {
			return httpx.Unauthorized("invalid or expired session")
		}
		var ustatus string
		if qerr := tx.QueryRow(ctx, `select coalesce(status,'active') from users where id=$1`, uid).Scan(&ustatus); qerr != nil || ustatus != "active" {
			return httpx.Unauthorized("account is not active")
		}
		want, r2, mErr := activeMembership(ctx, tx, uid, tid)
		if mErr != nil {
			return mErr
		}
		if want != tid {
			if _, uerr := tx.Exec(ctx, `update sessions set tenant_id=nullif($2,'')::uuid where token_hash=$1`, hash, want); uerr != nil {
				return uerr
			}
			tid = want
		}
		userID, tenantID, role, actor = uid, tid, r2, "user"
		return nil
	})
	if err == nil && s.Sessions != nil && userID != "" {
		_ = s.Sessions.Put(ctx, hash, sessioncache.Entry{UserID: userID, TenantID: tenantID, Role: role})
	}
	return tenantID, userID, role, actor, nil, err
}

// Cookie names for browser sessions. xeem_token and xeem_refresh are
// httpOnly; xeem_csrf is readable by the page for the double-submit check.
const (
	CookieSession = "xeem_token"
	CookieRefresh = "xeem_refresh"
	CookieCSRF    = "xeem_csrf"
	CSRFHeader    = "X-CSRF-Token"
)

func hasCookie(r *http.Request, name string) bool {
	c, err := r.Cookie(name)
	return err == nil && c.Value != ""
}

// csrfCheck blocks cookie-authenticated state-changing requests that do not
// carry the double-submit CSRF header. Bearer-token clients (mobile, API,
// launch audit) are exempt because a browser cannot attach a bearer header
// cross-site.
func csrfCheck(r *http.Request) error {
	switch r.Method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
	default:
		return nil
	}
	if strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
		return nil
	}
	if !hasCookie(r, CookieSession) && !hasCookie(r, CookieRefresh) {
		return nil
	}
	want, err := r.Cookie(CookieCSRF)
	if err != nil || want.Value == "" {
		return httpx.Forbidden("missing csrf token")
	}
	got := r.Header.Get(CSRFHeader)
	if got == "" || subtle.ConstantTimeCompare([]byte(got), []byte(want.Value)) != 1 {
		return httpx.Forbidden("invalid csrf token")
	}
	return nil
}

// LogoutToken revokes the session and refresh token(s) presented by a
// cookie or bearer client. Knowing the raw token is proof of possession, so
// this also works after the access token has expired.
func (s *Service) LogoutToken(ctx context.Context, rawTokens ...string) error {
	hashes := make([]string, 0, len(rawTokens))
	for _, raw := range rawTokens {
		if raw = strings.TrimSpace(raw); raw != "" {
			hashes = append(hashes, auth.HashToken(raw))
		}
	}
	if len(hashes) == 0 {
		return nil
	}
	err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		for _, h := range hashes {
			if _, err := tx.Exec(ctx, `update sessions set revoked_at=now() where token_hash=$1 and revoked_at is null`, h); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil && s.Sessions != nil {
		s.Sessions.Revoke(ctx, hashes...)
	}
	return err
}

func bearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}
	if c, err := r.Cookie("xeem_token"); err == nil {
		return c.Value
	}
	return ""
}

// allowedWithoutOrg lists the endpoints a signed-in account may use while
// it has no active organization membership (for example after removal or
// before accepting an invitation).
func allowedWithoutOrg(method, path string) bool {
	if path == "/v1/me" || path == "/v1/tenants" || path == "/v1/me/profile" || path == "/v1/reference" {
		return true
	}
	// Listing companies and restoring a paused one work without an active
	// company, because a paused company gives the caller no active tenant.
	if path == "/v1/organizations" || strings.HasPrefix(path, "/v1/organizations/") {
		return true
	}
	if strings.HasPrefix(path, "/v1/auth/") && path != "/v1/auth/switch-org" {
		return true
	}
	return false
}

// Middleware wraps handlers with auth, request ID, permissions, and error handling.
func (s *Service) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if httpx.RequestID(ctx) == "" {
			ctx = httpx.WithRequestID(ctx, httpx.NewRequestID())
		}
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		if !limitRequestBody(w, r) {
			return
		}
		if err := csrfCheck(r); err != nil {
			httpx.WriteError(w, err)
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
		// SCIM tokens are narrow: only /scim/v2, no cookies, no MFA prompt.
		if actor == "scim" {
			if !strings.HasPrefix(r.URL.Path, "/scim/") {
				httpx.WriteError(w, httpx.Forbidden("scim tokens are only valid for /scim/v2 routes"))
				return
			}
			ctx = httpx.WithAuthScopes(ctx, ctid, cuid, "admin", "scim", nil)
			httpx.SetLogIdentity(ctx, ctid, cuid, "scim")
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		if ctid == "" {
			if !allowedWithoutOrg(r.Method, r.URL.Path) {
				httpx.WriteError(w, httpx.Forbidden("no active organization membership"))
				return
			}
			ctx = httpx.WithAuthScopes(ctx, "", cuid, "", actor, scopes)
			httpx.SetLogIdentity(ctx, "", cuid, actor)
			if raw := bearer(r); raw != "" && !strings.HasPrefix(raw, "xeem_sk_") && !strings.HasPrefix(raw, "flow_sk_") {
				ctx = httpx.WithSessionHash(ctx, auth.HashToken(raw))
			}
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		// API-key scopes gate the HTTP method: read keys may only read.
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
		perms, rank, perr := s.EffectivePermissions(ctx, ctid, cuid, role)
		if perr != nil {
			httpx.WriteError(w, httpx.Internal("could not load permissions"))
			return
		}
		ctx = httpx.WithAuthScopes(ctx, ctid, cuid, role, actor, scopes)
		httpx.SetLogIdentity(ctx, ctid, cuid, actor)
		routePerm := requiredPermission(r.Method, r.URL.Path)
		granular := routePerm != ""
		ctx = httpx.WithPermissions(ctx, perms, rank, granular)
		if routePerm != "" {
			if perr := httpx.RequirePermission(ctx, routePerm); perr != nil {
				httpx.WriteError(w, perr)
				return
			}
		}
		if raw := bearer(r); raw != "" && !strings.HasPrefix(raw, "xeem_sk_") && !strings.HasPrefix(raw, "flow_sk_") {
			ctx = httpx.WithSessionHash(ctx, auth.HashToken(raw))
		}
		// MFA enforcement for privileged roles on write actions (production default).
		if mfaEnforced(s.Cfg.MFARequiredForPrivileged, role, r.Method, r.URL.Path) {
			var enabled bool
			_ = s.Store.WithUser(ctx, cuid, func(tx pgx.Tx) error {
				return tx.QueryRow(ctx, `select totp_enabled from users where id=$1`, cuid).Scan(&enabled)
			})
			if !enabled {
				httpx.WriteError(w, httpx.Forbidden("multi-factor authentication is required for this role; enroll via /v1/auth/mfa/enroll"))
				return
			}
		}
		// Step-up re-verification for destructive or data-exporting actions.
		// The caller must send a current TOTP code in X-MFA-Code when the
		// production MFA rule is on.
		if s.Cfg.MFARequiredForPrivileged && stepUpRequired(r.Method, r.URL.Path) {
			if !s.validStepUp(ctx, cuid, r.Header.Get("X-MFA-Code")) {
				httpx.WriteError(w, &httpx.Error{
					Code: "mfa_step_up_required", Status: http.StatusForbidden,
					Message: "enter a current authenticator code to continue; send it in X-MFA-Code",
				})
				return
			}
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// mfaEnforced reports whether this request needs the caller to have TOTP
// enabled. Only privileged roles on write methods are gated, and only when
// the deployment turns the rule on (production default).
func mfaEnforced(cfgMFA bool, role, method, path string) bool {
	// Self-service actions (clocking in, leave requests, own profile) never
	// require MFA, even for privileged roles acting on their own record.
	if strings.HasPrefix(path, "/v1/me/") || path == "/v1/time-entries" || strings.HasPrefix(path, "/v1/time-entries/") {
		return false
	}
	return cfgMFA && isPrivilegedRole(role) && isWriteMethod(method)
}

// stepUpRequired reports routes that need a fresh TOTP code even in an
// already signed-in session: exports, key management, org/tenant deletion,
// ownership transfer, member removal, and period locks.
func stepUpRequired(method, path string) bool {
	switch {
	case path == "/v1/tenant/export", path == "/v1/audit-report.csv":
		return true
	case path == "/v1/tenant" || path == "/v1/tenant/suspend":
		return method == http.MethodDelete || method == http.MethodPost
	case strings.HasPrefix(path, "/v1/api-keys"):
		return method != http.MethodGet && method != http.MethodHead
	case strings.HasPrefix(path, "/v1/scim/tokens"):
		return method != http.MethodGet && method != http.MethodHead
	case path == "/v1/sso/config":
		return method != http.MethodGet && method != http.MethodHead
	case path == "/v1/organization":
		return method == http.MethodDelete
	case strings.HasPrefix(path, "/v1/ownership/transfers"):
		return method != http.MethodGet
	case strings.HasPrefix(path, "/v1/members/"):
		return method == http.MethodDelete || strings.HasSuffix(path, "/suspend")
	case strings.HasPrefix(path, "/v1/periods/") && (strings.HasSuffix(path, "/lock") || strings.HasSuffix(path, "/reopen")):
		return true
	}
	return false
}

// validStepUp checks a TOTP code for the caller without creating a session.
func (s *Service) validStepUp(ctx context.Context, userID, code string) bool {
	code = strings.TrimSpace(code)
	if userID == "" || code == "" {
		return false
	}
	var secret string
	var enabled bool
	err := s.Store.WithUser(ctx, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select coalesce(totp_secret,''), totp_enabled from users where id=$1`, userID).Scan(&secret, &enabled)
	})
	return err == nil && enabled && secret != "" && auth.VerifyTOTP(secret, code)
}

func isPrivilegedRole(role string) bool {
	switch role {
	case "owner", "admin", "payroll_admin", "security_admin":
		return true
	}
	return false
}

func isWriteMethod(m string) bool {
	switch m {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}

func isPublic(r *http.Request) bool {
	p := r.URL.Path
	switch {
	case p == "/v1/auth/signup", p == "/v1/auth/login",
		p == "/v1/auth/refresh", p == "/v1/auth/logout",
		p == "/v1/auth/forgot", p == "/v1/auth/reset",
		p == "/v1/auth/verify", p == "/v1/auth/mfa/verify", p == "/v1/auth/oidc",
		p == "/v1/auth/oidc/login", p == "/v1/auth/oidc/callback",
		p == "/v1/auth/sso/resolve", p == "/v1/auth/sso/start", p == "/v1/auth/sso/callback",
		p == "/v1/oauth/token",
		p == "/v1/contact":
		return true
	case strings.HasPrefix(p, "/v1/invite/"):
		return true
	}
	return false
}

// ---------- Identity ----------

type SignupInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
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

// activeMembership returns the user's chosen active membership when valid,
// else their oldest active membership. Empty tenant means no active org.
func activeMembership(ctx context.Context, tx pgx.Tx, userID, wantedTenant string) (tenantID, role string, err error) {
	if wantedTenant != "" {
		qerr := tx.QueryRow(ctx, `select m.role from memberships m join tenants t on t.id=m.tenant_id where m.user_id=$1 and m.tenant_id=$2 and m.status='active' and coalesce(t.status,'active')='active'`, userID, wantedTenant).Scan(&role)
		if qerr == nil {
			return wantedTenant, role, nil
		}
	}
	qerr := tx.QueryRow(ctx, `select m.tenant_id::text, m.role from memberships m join tenants t on t.id=m.tenant_id where m.user_id=$1 and m.status='active' and coalesce(t.status,'active')='active' order by m.created_at asc limit 1`, userID).Scan(&tenantID, &role)
	if qerr != nil {
		return "", "", nil
	}
	return tenantID, role, nil
}

// Signup creates a user account only. The user creates their first
// organization afterwards via CreateOrganization (post-login).
func (s *Service) Signup(ctx context.Context, in SignupInput) (AuthOutput, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if email == "" || !strings.Contains(email, "@") {
		return AuthOutput{}, httpx.BadRequest("valid email required")
	}
	if len(in.Password) < 10 {
		return AuthOutput{}, httpx.BadRequest("password must be at least 10 characters")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return AuthOutput{}, httpx.BadRequest("name required")
	}
	if len(name) > 120 {
		return AuthOutput{}, httpx.BadRequest("name is too long")
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return AuthOutput{}, httpx.Internal("hash failed")
	}
	var out AuthOutput
	err = s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		var userID string
		qerr := tx.QueryRow(ctx, `
			insert into users (email, name, password_hash) values ($1,$2,$3)
			returning id`, email, name, hash).Scan(&userID)
		if qerr != nil {
			var pgErr *pgconn.PgError
			if errors.As(qerr, &pgErr) && pgErr.Code == "23505" {
				return httpx.Conflict("email already registered. Sign in, then create a new organization.")
			}
			return qerr
		}
		rawTok, rawRef, ierr := issueSession(ctx, tx, userID, "", "")
		if ierr != nil {
			return ierr
		}
		// Queue an email-verification token (best effort; never blocks signup).
		if vraw, vhash, verr := auth.NewToken(); verr == nil {
			_, _ = tx.Exec(ctx, `insert into auth_tokens (user_id, kind, token_hash, expires_at) values ($1,'verify_email',$2,now()+interval '24 hours')`, userID, vhash)
			_ = outbox.Enqueue(ctx, tx, "", "email", map[string]any{
				"to": email, "subject": "Verify your Xeem email",
				"body": verifyEmailBody(s.Cfg.AppURL, vraw),
			}, "verify:"+vhash)
		}
		out = AuthOutput{Token: rawTok, Refresh: rawRef, UserID: userID, Email: email, TenantID: "", Role: ""}
		return nil
	})
	if err != nil {
		return AuthOutput{}, err
	}
	out.ExpiresAt = time.Now().Add(15 * time.Minute).Format(time.RFC3339)
	return out, nil
}

// Login verifies password and returns a fresh session pair. When the
// user has TOTP enabled it returns an MFA challenge instead; the client
// finishes with VerifyMFA. No session is created until MFA passes.
func (s *Service) Login(ctx context.Context, email, password string) (AuthOutput, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var out AuthOutput
	err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		var userID, stored, name, ustatus string
		qerr := tx.QueryRow(ctx, `select id, coalesce(password_hash,''), name, coalesce(status,'active') from users where lower(email)=$1`, email).Scan(&userID, &stored, &name, &ustatus)
		if qerr != nil {
			return httpx.Unauthorized("invalid email or password")
		}
		if auth.VerifyPassword(stored, password) != nil {
			return httpx.Unauthorized("invalid email or password")
		}
		if ustatus != "active" {
			return httpx.Forbidden("account is suspended")
		}
		tenantID, role, merr := activeMembership(ctx, tx, userID, "")
		if merr != nil {
			return merr
		}
		if tenantID == "" {
			var suspendedOrgs int
			_ = tx.QueryRow(ctx, `select count(*) from memberships m join tenants t on t.id=m.tenant_id where m.user_id=$1 and m.status='active' and coalesce(t.status,'active')<>'active'`, userID).Scan(&suspendedOrgs)
			if suspendedOrgs > 0 {
				return httpx.Forbidden("this company is paused or closed. An owner can restore it from Settings, or on the restore page.")
			}
		}
		// Enforced SSO: members (not the owner) of a tenant that requires SSO
		// can not sign in with a password.
		if tenantID != "" && role != "owner" {
			if _, qerr := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tenantID, userID); qerr != nil {
				return qerr
			}
			var enforced bool
			_ = tx.QueryRow(ctx, `select coalesce((select enforced from tenant_sso where tenant_id=$1), false)`, tenantID).Scan(&enforced)
			if enforced {
				return httpx.Conflict("this organization requires single sign-on. Use the SSO sign-in with your work email.")
			}
		}
		// MFA gate: TOTP enabled means no session tokens yet.
		var totpOn bool
		_ = tx.QueryRow(ctx, `select totp_enabled from users where id=$1`, userID).Scan(&totpOn)
		if totpOn {
			rawCh, chHash, _ := auth.NewToken()
			if _, qerr := tx.Exec(ctx, `
				insert into sessions (user_id, token_hash, expires_at, kind, tenant_id)
				values ($1,$2, now()+interval '10 minutes', 'mfa_challenge', nullif($3,'')::uuid)`, userID, chHash, tenantID); qerr != nil {
				return qerr
			}
			out = AuthOutput{UserID: userID, Email: email, TenantID: tenantID, Role: role,
				MFARequired: true, MFAChallenge: rawCh}
			if tenantID != "" {
				_, _ = tx.Exec(ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tenantID, userID)
				return audit.Write(ctx, tx, tenantID, "auth.login_mfa", "user", userID, nil, map[string]any{"email": email})
			}
			return nil
		}
		if tenantID != "" {
			if _, qerr := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tenantID, userID); qerr != nil {
				return qerr
			}
		}
		rawTok, rawRef, ierr := issueSession(ctx, tx, userID, tenantID, "")
		if ierr != nil {
			return ierr
		}
		out = AuthOutput{Token: rawTok, Refresh: rawRef, UserID: userID, Email: email, TenantID: tenantID, Role: role}
		if tenantID != "" {
			return audit.Write(ctx, tx, tenantID, "auth.login", "user", userID, nil, map[string]any{"email": email})
		}
		return nil
	})
	if err != nil {
		return AuthOutput{}, err
	}
	out.ExpiresAt = time.Now().Add(15 * time.Minute).Format(time.RFC3339)
	return out, nil
}

// issueSession creates a fresh access+refresh pair for userID in a session
// family, bound to the active organization. Caller holds the tx; tenant and
// user config should already be set when tenantID is not empty.
func issueSession(ctx context.Context, tx pgx.Tx, userID, tenantID, familyID string) (string, string, error) {
	rawTok, tokHash, err := auth.NewToken()
	if err != nil {
		return "", "", err
	}
	rawRef, refHash, err := auth.NewToken()
	if err != nil {
		return "", "", err
	}
	if familyID == "" {
		if err := tx.QueryRow(ctx, `select gen_random_uuid()::text`).Scan(&familyID); err != nil {
			return "", "", err
		}
	}
	if _, err := tx.Exec(ctx, `insert into sessions (user_id, token_hash, expires_at, tenant_id, family_id) values ($1,$2,now()+interval '15 minutes', nullif($3,'')::uuid, $4::uuid)`, userID, tokHash, tenantID, familyID); err != nil {
		return "", "", err
	}
	if _, err := tx.Exec(ctx, `insert into sessions (user_id, token_hash, expires_at, tenant_id, family_id) values ($1,$2,now()+interval '7 days', nullif($3,'')::uuid, $4::uuid)`, userID, refHash, tenantID, familyID); err != nil {
		return "", "", err
	}
	return rawTok, rawRef, nil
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
		var wantedTenant string
		_ = tx.QueryRow(ctx, `select coalesce(tenant_id::text,'') from sessions where token_hash=$1`, hash).Scan(&wantedTenant)
		_, _ = tx.Exec(ctx, `update sessions set revoked_at=now() where token_hash=$1`, hash)
		var email string
		_ = tx.QueryRow(ctx, `select email from users where id=$1`, userID).Scan(&email)
		tenantID, role, merr := activeMembership(ctx, tx, userID, wantedTenant)
		if merr != nil {
			return merr
		}
		if tenantID != "" {
			if _, qerr := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tenantID, userID); qerr != nil {
				return qerr
			}
		}
		rawTok, rawRef, ierr := issueSession(ctx, tx, userID, tenantID, "")
		if ierr != nil {
			return ierr
		}
		out = AuthOutput{Token: rawTok, Refresh: rawRef, UserID: userID, Email: email, TenantID: tenantID, Role: role}
		if tenantID == "" {
			return nil
		}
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
	var hashes []string
	err := s.Store.WithUser(ctx, userID, func(tx pgx.Tx) error {
		if s.Sessions != nil {
			if rows, rerr := tx.Query(ctx, `select token_hash from sessions where user_id=$1 and revoked_at is null limit 200`, userID); rerr == nil {
				for rows.Next() {
					var h string
					if err := rows.Scan(&h); err == nil {
						hashes = append(hashes, h)
					}
				}
				rows.Close()
			}
		}
		_, qerr := tx.Exec(ctx, `update sessions set revoked_at=now() where user_id=$1 and revoked_at is null`, userID)
		if qerr != nil {
			return qerr
		}
		if httpx.TenantID(ctx) == "" {
			return nil
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "auth.revoke_all", "user", userID, nil, nil)
	})
	if err == nil && s.Sessions != nil && len(hashes) > 0 {
		s.Sessions.Revoke(ctx, hashes...)
	}
	return err
}

// Refresh rotates a refresh token inside its session family. Reuse of a
// revoked token revokes the whole family (token-theft signal). The new pair
// keeps the family's active organization when the membership is active.
func (s *Service) Refresh(ctx context.Context, refresh string) (AuthOutput, error) {
	hash := auth.HashToken(refresh)
	var out AuthOutput
	err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		var userID, familyID, wantedTenant string
		var revoked bool
		qerr := tx.QueryRow(ctx, `select user_id::text, coalesce(family_id::text,''), coalesce(tenant_id::text,''), revoked_at is not null from sessions where token_hash=$1 and kind='session'`, hash).Scan(&userID, &familyID, &wantedTenant, &revoked)
		if qerr != nil {
			return httpx.Unauthorized("invalid refresh token")
		}
		if revoked {
			// Reuse detected: revoke the whole family when known.
			var kill []string
			if familyID != "" {
				if rows, rerr := tx.Query(ctx, `select token_hash from sessions where family_id=$1 and revoked_at is null`, familyID); rerr == nil {
					for rows.Next() {
						var h string
						if err := rows.Scan(&h); err == nil {
							kill = append(kill, h)
						}
					}
					rows.Close()
				}
				_, _ = tx.Exec(ctx, `update sessions set revoked_at=now() where family_id=$1 and revoked_at is null`, familyID)
			} else {
				if rows, rerr := tx.Query(ctx, `select token_hash from sessions where user_id=$1 and revoked_at is null`, userID); rerr == nil {
					for rows.Next() {
						var h string
						if err := rows.Scan(&h); err == nil {
							kill = append(kill, h)
						}
					}
					rows.Close()
				}
				_, _ = tx.Exec(ctx, `update sessions set revoked_at=now() where user_id=$1 and revoked_at is null`, userID)
			}
			if s.Sessions != nil && len(kill) > 0 {
				s.Sessions.Revoke(ctx, kill...)
			}
			return httpx.Unauthorized("refresh token reuse detected")
		}
		var email string
		_ = tx.QueryRow(ctx, `select email from users where id=$1`, userID).Scan(&email)
		tenantID, role, merr := activeMembership(ctx, tx, userID, wantedTenant)
		if merr != nil {
			return merr
		}
		if tenantID != "" {
			if _, qerr := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tenantID, userID); qerr != nil {
				return qerr
			}
		}
		// Mark the chain: old refresh row points at its replacement, same family.
		if _, qerr := tx.Exec(ctx, `update sessions set revoked_at=now() where token_hash=$1`, hash); qerr != nil {
			return qerr
		}
		rawTok, rawRef, ierr := issueSession(ctx, tx, userID, tenantID, familyID)
		if ierr != nil {
			return ierr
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

// ListMemberships returns the caller's active organizations for the switcher.
func (s *Service) ListMemberships(ctx context.Context) ([]map[string]any, error) {
	userID := httpx.UserID(ctx)
	active := httpx.TenantID(ctx)
	rows := []map[string]any{}
	err := s.Store.WithUser(ctx, userID, func(tx pgx.Tx) error {
		// Paused and closed companies stay in the list so their people see
		// the state instead of a company that vanished.
		r, err := tx.Query(ctx, `
			select m.tenant_id::text, t.name, t.slug, t.org_type, t.country, t.currency, t.timezone, m.role,
			       coalesce(t.status,'active'), t.deleted_at
			from memberships m join tenants t on t.id=m.tenant_id
			where m.user_id=$1 and m.status='active'
			  and (coalesce(t.status,'active') <> 'deleted' or t.deleted_at > now() - interval '30 days')
			order by m.created_at`, userID)
		if err != nil {
			return err
		}
		defer r.Close()
		for r.Next() {
			var tid, name, slug, orgType, country, cur, tz, role, status string
			var deletedAt *time.Time
			if err := r.Scan(&tid, &name, &slug, &orgType, &country, &cur, &tz, &role, &status, &deletedAt); err != nil {
				return err
			}
			rows = append(rows, map[string]any{
				"tenant_id": tid, "name": name, "slug": slug, "org_type": orgType,
				"country": country, "currency": cur, "timezone": tz, "role": role,
				"active": tid == active, "status": status, "deleted_at": deletedAt,
			})
		}
		return r.Err()
	})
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
			select id::text, name, scopes, created_at::text, coalesce(last_used_at::text,''), revoked_at is not null
			from api_keys where tenant_id = $1 order by created_at desc`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		defer r.Close()
		for r.Next() {
			var id, name string
			var scopes []string
			var createdAt string
			var lastUsed string
			var revoked bool
			if err := r.Scan(&id, &name, &scopes, &createdAt, &lastUsed, &revoked); err != nil {
				return err
			}
			if scopes == nil {
				scopes = []string{}
			}
			m := map[string]any{"id": id, "name": name, "scopes": scopes, "created_at": createdAt, "revoked": revoked}
			if lastUsed != "" {
				m["last_used_at"] = lastUsed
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
// email_verified tells the web to show a verify notice and a resend button.
func (s *Service) MeProfile(ctx context.Context) (map[string]any, error) {
	userID := httpx.UserID(ctx)
	var email, name string
	var verified bool
	err := s.Store.WithUser(ctx, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select coalesce(email,''), coalesce(name,''), email_verified_at is not null from users where id = $1`, userID).Scan(&email, &name, &verified)
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"user_id": userID, "email": email, "name": name, "email_verified": verified, "tenant_id": httpx.TenantID(ctx), "role": httpx.Role(ctx)}, nil
}

// verifyEmailBody builds the verification email. The link opens the web page
// that posts the token to /v1/auth/verify.
func verifyEmailBody(appURL, token string) string {
	link := strings.TrimRight(strings.TrimSpace(appURL), "/") + "/verify-email?token=" + token
	return fmt.Sprintf("Open this link to verify your email: %s\n\nThe link works once and expires in 24 hours. If you did not sign up, ignore this email.", link)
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
			"to": email, "subject": "Reset your Xeem password",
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

// RequestEmailVerification queues a fresh verification link for the signed-in
// user. Old unused links stop working, so only one link is live at a time.
// sent is false when the email is already verified.
func (s *Service) RequestEmailVerification(ctx context.Context) (sent bool, err error) {
	userID := httpx.UserID(ctx)
	var email string
	err = s.Store.WithUser(ctx, userID, func(tx pgx.Tx) error {
		var verified bool
		if qerr := tx.QueryRow(ctx, `select coalesce(email,''), email_verified_at is not null from users where id=$1`, userID).Scan(&email, &verified); qerr != nil || email == "" {
			return httpx.BadRequest("no email on file")
		}
		if verified {
			return nil
		}
		raw, hash, terr := auth.NewToken()
		if terr != nil {
			return httpx.Internal("token failed")
		}
		if _, qerr := tx.Exec(ctx, `delete from auth_tokens where user_id=$1 and kind='verify_email' and used_at is null`, userID); qerr != nil {
			return qerr
		}
		if _, qerr := tx.Exec(ctx, `insert into auth_tokens (user_id, kind, token_hash, expires_at) values ($1,'verify_email',$2,now()+interval '24 hours')`, userID, hash); qerr != nil {
			return qerr
		}
		if qerr := outbox.Enqueue(ctx, tx, httpx.TenantID(ctx), "email", map[string]any{
			"to": email, "subject": "Verify your Xeem email",
			"body": verifyEmailBody(s.Cfg.AppURL, raw),
		}, "verify:"+hash); qerr != nil {
			return qerr
		}
		sent = true
		return nil
	})
	return sent, err
}

// VerifyEmail consumes a verification token and marks the user's email
// verified. The token is single-use and expires after 24 hours.
func (s *Service) VerifyEmail(ctx context.Context, token string) error {
	if strings.TrimSpace(token) == "" {
		return httpx.BadRequest("token required")
	}
	hash := auth.HashToken(token)
	return s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		var userID string
		qerr := tx.QueryRow(ctx, `
			select user_id::text from auth_tokens
			where token_hash=$1 and kind='verify_email' and used_at is null and expires_at > now()`, hash).Scan(&userID)
		if qerr != nil {
			return httpx.BadRequest("invalid or expired token")
		}
		if _, err := tx.Exec(ctx, `update users set email_verified_at=now() where id=$1`, userID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update auth_tokens set used_at=now() where token_hash=$1`, hash); err != nil {
			return err
		}
		return nil
	})
}

// ChangePassword sets a new password after verifying the current one and
// revokes every active session for the user (revoke-all on password change).
func (s *Service) ChangePassword(ctx context.Context, current, newPassword string) error {
	if len(newPassword) < 10 {
		return httpx.BadRequest("password must be at least 10 characters")
	}
	userID := httpx.UserID(ctx)
	var hashes []string
	err := s.Store.WithUser(ctx, userID, func(tx pgx.Tx) error {
		var stored string
		if qerr := tx.QueryRow(ctx, `select coalesce(password_hash,'') from users where id=$1`, userID).Scan(&stored); qerr != nil {
			return httpx.Unauthorized("invalid account")
		}
		if auth.VerifyPassword(stored, current) != nil {
			return httpx.Unauthorized("current password is incorrect")
		}
		newHash, herr := auth.HashPassword(newPassword)
		if herr != nil {
			return httpx.Internal("hash failed")
		}
		if _, err := tx.Exec(ctx, `update users set password_hash=$2 where id=$1`, userID, newHash); err != nil {
			return err
		}
		if s.Sessions != nil {
			if rows, rerr := tx.Query(ctx, `select token_hash from sessions where user_id=$1 and revoked_at is null limit 200`, userID); rerr == nil {
				for rows.Next() {
					var h string
					if err := rows.Scan(&h); err == nil {
						hashes = append(hashes, h)
					}
				}
				rows.Close()
			}
		}
		if _, err := tx.Exec(ctx, `update sessions set revoked_at=now() where user_id=$1 and revoked_at is null`, userID); err != nil {
			return err
		}
		if httpx.TenantID(ctx) != "" {
			return audit.Write(ctx, tx, httpx.TenantID(ctx), "auth.password_change", "user", userID, nil, nil)
		}
		return nil
	})
	if err == nil && s.Sessions != nil {
		s.Sessions.Revoke(ctx, hashes...)
	}
	return err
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
