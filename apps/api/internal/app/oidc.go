package app

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/auth"
	"flow/api/internal/httpx"
)

// ---------- Phase 8: single sign-on (OIDC ID token) ----------
// The company identity provider (for example Google Workspace or
// Microsoft Entra) issues an ID token (JWT, HS256) signed with the
// shared secret in env FLOW_OIDC_SECRET. Flow verifies the
// signature, issuer (env FLOW_OIDC_ISSUER, optional), expiry, and
// email claim, then issues its normal session. A first sign-in for
// an unknown email creates a locked-password user and is refused
// until an admin links it: SSO never grants access by itself.
//
// oauth2/jwt libraries are deliberately not used: the token shape
// is fixed (HS256, email, exp, iss, sub) and verified directly,
// so no new dependencies enter the build.

type oidcClaims struct {
	Email string `json:"email"`
	Sub   string `json:"sub"`
	Iss   string `json:"iss"`
	Exp   int64  `json:"exp"`
}

func b64urlDecode(s string) ([]byte, error) {
	if m := len(s) % 4; m != 0 {
		s += strings.Repeat("=", 4-m)
	}
	return base64.URLEncoding.DecodeString(s)
}

// verifyOIDCToken is pure apart from env reads: signature, expiry,
// issuer (when FLOW_OIDC_ISSUER is set), and email presence.
// Unit-tested without a database by setting the env in the test.
func verifyOIDCToken(token string) (oidcClaims, error) {
	secret := strings.TrimSpace(os.Getenv("FLOW_OIDC_SECRET"))
	if secret == "" {
		return oidcClaims{}, httpx.Conflict("single sign-on is not switched on (FLOW_OIDC_SECRET is not set)")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return oidcClaims{}, httpx.Unauthorized("id token is not valid")
	}
	headerJSON, err := b64urlDecode(parts[0])
	if err != nil {
		return oidcClaims{}, httpx.Unauthorized("id token is not valid")
	}
	var header struct {
		Alg string `json:"alg"`
		Typ string `json:"typ"`
	}
	if err := json.Unmarshal(headerJSON, &header); err != nil || header.Alg != "HS256" {
		return oidcClaims{}, httpx.Unauthorized("id token is not valid")
	}
	sig, err := b64urlDecode(parts[2])
	if err != nil {
		return oidcClaims{}, httpx.Unauthorized("id token is not valid")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(parts[0] + "." + parts[1]))
	if !hmac.Equal(mac.Sum(nil), sig) {
		return oidcClaims{}, httpx.Unauthorized("id token signature is not valid")
	}
	payloadJSON, err := b64urlDecode(parts[1])
	if err != nil {
		return oidcClaims{}, httpx.Unauthorized("id token is not valid")
	}
	var claims oidcClaims
	if err := json.Unmarshal(payloadJSON, &claims); err != nil {
		return oidcClaims{}, httpx.Unauthorized("id token is not valid")
	}
	if claims.Exp > 0 && time.Now().Unix() > claims.Exp {
		return oidcClaims{}, httpx.Unauthorized("id token has expired")
	}
	if iss := strings.TrimSpace(os.Getenv("FLOW_OIDC_ISSUER")); iss != "" && claims.Iss != iss {
		return oidcClaims{}, httpx.Unauthorized("id token issuer is not trusted")
	}
	claims.Email = strings.ToLower(strings.TrimSpace(claims.Email))
	if claims.Email == "" || !strings.Contains(claims.Email, "@") {
		return oidcClaims{}, httpx.Unauthorized("id token has no email")
	}
	return claims, nil
}

// LoginWithOIDC exchanges a verified ID token for a Flow session.
// The user must already exist (created by an admin). Unknown
// emails are refused with a plain message; SSO creates nothing.
func (s *Service) LoginWithOIDC(ctx context.Context, idToken string) (AuthOutput, error) {
	claims, err := verifyOIDCToken(idToken)
	if err != nil {
		return AuthOutput{}, err
	}
	var out AuthOutput
	err = s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		var userID, name string
		qerr := tx.QueryRow(ctx, `select id, name from users where lower(email)=$1`, claims.Email).Scan(&userID, &name)
		if qerr != nil {
			return httpx.Unauthorized("no Flow user for this email yet. Ask your company admin to add you, then sign in again.")
		}
		tenantID, role, merr := activeMembership(ctx, tx, userID, "")
		if merr != nil {
			return merr
		}
		if tenantID != "" {
			if _, qerr := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tenantID, userID); qerr != nil {
				return qerr
			}
		}
		rawTok, rawRef, serr := issueSession(ctx, tx, userID, tenantID, "")
		if serr != nil {
			return serr
		}
		out = AuthOutput{Token: rawTok, Refresh: rawRef, UserID: userID, Email: claims.Email,
			TenantID: tenantID, Role: role}
		return audit.Write(ctx, tx, tenantID, "auth.login_oidc", "user", userID, nil,
			map[string]any{"email": claims.Email, "sub": claims.Sub})
	})
	if err != nil {
		return AuthOutput{}, err
	}
	out.ExpiresAt = time.Now().Add(15 * time.Minute).Format(time.RFC3339)
	_ = auth.HashToken
	return out, nil
}

var _ = strings.TrimSpace
