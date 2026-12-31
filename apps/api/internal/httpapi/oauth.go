package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/auth"
	"flow/api/internal/httpx"
)

// oauthToken implements OAuth2 client_credentials for public API clients.
// A tenant API key is the client: client_id is the key id from
// POST /v1/api-keys and client_secret is the raw flow_sk_... key shown once.
// The issued access_token is that same bearer key, so its scopes and
// revocation behave the same as direct API key use.
//
// Accepts form-urlencoded (standard), JSON, or HTTP Basic auth
// (client_id:client_secret). Public route: no session or CSRF required.
func (s *Server) oauthToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)

	oauthErr := func(status int, code, desc string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": code, "error_description": desc})
	}

	var grantType, clientID, clientSecret string
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.HasPrefix(ct, "application/x-www-form-urlencoded") {
		if err := r.ParseForm(); err != nil {
			oauthErr(http.StatusBadRequest, "invalid_request", "bad form body")
			return
		}
		grantType = r.PostForm.Get("grant_type")
		clientID = r.PostForm.Get("client_id")
		clientSecret = r.PostForm.Get("client_secret")
	} else {
		var in struct {
			GrantType    string `json:"grant_type"`
			ClientID     string `json:"client_id"`
			ClientSecret string `json:"client_secret"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			oauthErr(http.StatusBadRequest, "invalid_request", "bad json body")
			return
		}
		grantType, clientID, clientSecret = in.GrantType, in.ClientID, in.ClientSecret
	}
	if user, pass, ok := r.BasicAuth(); ok {
		clientID, clientSecret = user, pass
	}
	if grantType != "client_credentials" {
		oauthErr(http.StatusBadRequest, "unsupported_grant_type", "only client_credentials is supported")
		return
	}
	clientID = strings.TrimSpace(clientID)
	clientSecret = strings.TrimSpace(clientSecret)
	if clientID == "" || clientSecret == "" || !strings.HasPrefix(clientSecret, "flow_sk_") {
		oauthErr(http.StatusUnauthorized, "invalid_client", "missing or bad client credentials")
		return
	}
	hash := auth.HashToken(clientSecret)
	var scopes []string
	err := s.Store.WithUser(r.Context(), "", func(tx pgx.Tx) error {
		qerr := tx.QueryRow(r.Context(), `
			select k.scopes from api_keys k
			join tenants t on t.id = k.tenant_id
			where k.id::text = $1 and k.key_hash = $2
			  and k.revoked_at is null and coalesce(t.status,'active') = 'active'`,
			clientID, hash).Scan(&scopes)
		if qerr != nil {
			return httpx.Unauthorized("invalid_client")
		}
		_, _ = tx.Exec(r.Context(), `update api_keys set last_used_at=now() where key_hash=$1`, hash)
		return nil
	})
	if err != nil {
		oauthErr(http.StatusUnauthorized, "invalid_client", "client authentication failed")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"access_token": clientSecret,
		"token_type":   "Bearer",
		"scope":        strings.Join(scopes, " "),
	})
}
