// Package oidc implements OpenID Connect Authorization Code + PKCE against
// any compliant provider (Google, Microsoft Entra, Okta, and others).
// It uses only the standard library: discovery, JWKS fetch, RS256 signature
// verification, and the token exchange.
package oidc

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Claims are the verified identity facts Flow uses.
type Claims struct {
	Email         string
	EmailVerified bool
	Sub           string
	Name          string
	Issuer        string
}

type discovery struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	JWKSURI               string `json:"jwks_uri"`
}

type jwk struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	N   string `json:"n"`
	E   string `json:"e"`
}

type jwksDoc struct {
	Keys []jwk `json:"keys"`
}

// Provider is one OIDC issuer/client pair. Safe for concurrent use.
type Provider struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURL  string
	HTTP         *http.Client

	mu      sync.Mutex
	disc    *discovery
	discAt  time.Time
	keys    map[string]*rsa.PublicKey
	keysURI string
	keysAt  time.Time
}

// New builds a provider. It returns nil when issuer or client id is empty.
func New(issuer, clientID, clientSecret, redirectURL string) *Provider {
	issuer = strings.TrimRight(strings.TrimSpace(issuer), "/")
	clientID = strings.TrimSpace(clientID)
	if issuer == "" || clientID == "" {
		return nil
	}
	return &Provider{
		Issuer: issuer, ClientID: clientID, ClientSecret: strings.TrimSpace(clientSecret),
		RedirectURL: strings.TrimSpace(redirectURL),
		HTTP:        &http.Client{Timeout: 10 * time.Second},
	}
}

// RandomToken returns n random bytes as base64url (no padding).
func RandomToken(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// PKCEChallenge returns the S256 code challenge for a verifier.
func PKCEChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (p *Provider) discover(ctx context.Context) (discovery, error) {
	p.mu.Lock()
	if p.disc != nil && time.Since(p.discAt) < time.Hour {
		d := *p.disc
		p.mu.Unlock()
		return d, nil
	}
	p.mu.Unlock()

	u := p.Issuer + "/.well-known/openid-configuration"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return discovery{}, err
	}
	res, err := p.HTTP.Do(req)
	if err != nil {
		return discovery{}, fmt.Errorf("oidc discovery failed: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return discovery{}, fmt.Errorf("oidc discovery status %d", res.StatusCode)
	}
	var d discovery
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&d); err != nil {
		return discovery{}, fmt.Errorf("oidc discovery decode: %w", err)
	}
	if strings.TrimRight(d.Issuer, "/") != p.Issuer {
		return discovery{}, errors.New("oidc discovery issuer mismatch")
	}
	if d.AuthorizationEndpoint == "" || d.TokenEndpoint == "" || d.JWKSURI == "" {
		return discovery{}, errors.New("oidc discovery is missing endpoints")
	}
	p.mu.Lock()
	p.disc = &d
	p.discAt = time.Now()
	p.mu.Unlock()
	return d, nil
}

// AuthCodeURL builds the provider authorization URL with S256 PKCE, state,
// and nonce.
func (p *Provider) AuthCodeURL(ctx context.Context, state, nonce, verifier string) (string, error) {
	d, err := p.discover(ctx)
	if err != nil {
		return "", err
	}
	q := url.Values{}
	q.Set("client_id", p.ClientID)
	q.Set("redirect_uri", p.RedirectURL)
	q.Set("response_type", "code")
	q.Set("scope", "openid email profile")
	q.Set("state", state)
	q.Set("nonce", nonce)
	q.Set("code_challenge", PKCEChallenge(verifier))
	q.Set("code_challenge_method", "S256")
	q.Set("access_type", "online")
	q.Set("prompt", "select_account")
	sep := "?"
	if strings.Contains(d.AuthorizationEndpoint, "?") {
		sep = "&"
	}
	return d.AuthorizationEndpoint + sep + q.Encode(), nil
}

// Exchange sends the authorization code and PKCE verifier to the token
// endpoint and returns the raw ID token.
func (p *Provider) Exchange(ctx context.Context, code, verifier string) (string, error) {
	d, err := p.discover(ctx)
	if err != nil {
		return "", err
	}
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", p.RedirectURL)
	form.Set("client_id", p.ClientID)
	form.Set("client_secret", p.ClientSecret)
	form.Set("code_verifier", verifier)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	res, err := p.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("oidc token exchange failed: %w", err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("oidc token endpoint status %d", res.StatusCode)
	}
	var tok struct {
		IDToken string `json:"id_token"`
	}
	if err := json.Unmarshal(raw, &tok); err != nil || tok.IDToken == "" {
		return "", errors.New("oidc token response has no id_token")
	}
	return tok.IDToken, nil
}

func (p *Provider) keyset(ctx context.Context, jwksURI string, force bool) (map[string]*rsa.PublicKey, error) {
	p.mu.Lock()
	if !force && p.keys != nil && p.keysURI == jwksURI && time.Since(p.keysAt) < time.Hour {
		k := p.keys
		p.mu.Unlock()
		return k, nil
	}
	p.mu.Unlock()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, jwksURI, nil)
	if err != nil {
		return nil, err
	}
	res, err := p.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("oidc jwks fetch failed: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("oidc jwks status %d", res.StatusCode)
	}
	var doc jwksDoc
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&doc); err != nil {
		return nil, fmt.Errorf("oidc jwks decode: %w", err)
	}
	keys := map[string]*rsa.PublicKey{}
	for _, k := range doc.Keys {
		if k.Kty != "RSA" || (k.Use != "" && k.Use != "sig") {
			continue
		}
		if k.Alg != "" && k.Alg != "RS256" {
			continue
		}
		nb, err1 := base64.RawURLEncoding.DecodeString(strings.TrimRight(k.N, "="))
		eb, err2 := base64.RawURLEncoding.DecodeString(strings.TrimRight(k.E, "="))
		if err1 != nil || err2 != nil || len(nb) == 0 || len(eb) == 0 {
			continue
		}
		e := 0
		for _, b := range eb {
			e = e<<8 | int(b)
		}
		if e < 3 {
			continue
		}
		keys[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(nb), E: e}
	}
	if len(keys) == 0 {
		return nil, errors.New("oidc jwks has no RS256 keys")
	}
	p.mu.Lock()
	p.keys = keys
	p.keysURI = jwksURI
	p.keysAt = time.Now()
	p.mu.Unlock()
	return keys, nil
}

// VerifyIDToken checks the RS256 signature against the provider JWKS and
// validates iss, aud, exp, nonce, and email_verified. Errors are safe to
// show as a generic "sign-in failed" message.
func (p *Provider) VerifyIDToken(ctx context.Context, token, expectedNonce string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, errors.New("id token is not a JWT")
	}
	hb, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[0], "="))
	if err != nil {
		return Claims{}, errors.New("id token header is invalid")
	}
	var hdr struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(hb, &hdr); err != nil {
		return Claims{}, errors.New("id token header is invalid")
	}
	if hdr.Alg != "RS256" {
		return Claims{}, errors.New("id token alg is not RS256")
	}
	sig, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[2], "="))
	if err != nil {
		return Claims{}, errors.New("id token signature is invalid")
	}
	d, err := p.discover(ctx)
	if err != nil {
		return Claims{}, err
	}
	keys, err := p.keyset(ctx, d.JWKSURI, false)
	if err != nil {
		return Claims{}, err
	}
	key := keys[hdr.Kid]
	if key == nil && hdr.Kid == "" && len(keys) == 1 {
		for _, k := range keys {
			key = k
		}
	}
	if key == nil {
		// Unknown key id: key rotation may have happened. Refresh once.
		keys, err = p.keyset(ctx, d.JWKSURI, true)
		if err != nil {
			return Claims{}, err
		}
		key = keys[hdr.Kid]
	}
	if key == nil {
		return Claims{}, errors.New("id token key is unknown")
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, sum[:], sig); err != nil {
		return Claims{}, errors.New("id token signature is not valid")
	}

	pb, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return Claims{}, errors.New("id token payload is invalid")
	}
	var raw struct {
		Iss           string          `json:"iss"`
		Aud           json.RawMessage `json:"aud"`
		Exp           int64           `json:"exp"`
		Iat           int64           `json:"iat"`
		Nonce         string          `json:"nonce"`
		Sub           string          `json:"sub"`
		Email         string          `json:"email"`
		EmailVerified json.RawMessage `json:"email_verified"`
		Name          string          `json:"name"`
	}
	if err := json.Unmarshal(pb, &raw); err != nil {
		return Claims{}, errors.New("id token payload is invalid")
	}
	if strings.TrimRight(raw.Iss, "/") != p.Issuer {
		return Claims{}, errors.New("id token issuer is not trusted")
	}
	if !audienceContains(raw.Aud, p.ClientID) {
		return Claims{}, errors.New("id token audience is not this app")
	}
	now := time.Now().Unix()
	if raw.Exp == 0 || now > raw.Exp+60 {
		return Claims{}, errors.New("id token has expired")
	}
	if raw.Iat > now+300 {
		return Claims{}, errors.New("id token was issued in the future")
	}
	if expectedNonce == "" || subtle.ConstantTimeCompare([]byte(raw.Nonce), []byte(expectedNonce)) != 1 {
		return Claims{}, errors.New("id token nonce does not match")
	}
	if !emailVerified(raw.EmailVerified) {
		return Claims{}, errors.New("email is not verified by the provider")
	}
	email := strings.ToLower(strings.TrimSpace(raw.Email))
	if email == "" || !strings.Contains(email, "@") || strings.TrimSpace(raw.Sub) == "" {
		return Claims{}, errors.New("id token has no verified email")
	}
	return Claims{Email: email, EmailVerified: true, Sub: strings.TrimSpace(raw.Sub), Name: strings.TrimSpace(raw.Name), Issuer: raw.Iss}, nil
}

func audienceContains(raw json.RawMessage, clientID string) bool {
	if len(raw) == 0 {
		return false
	}
	var one string
	if err := json.Unmarshal(raw, &one); err == nil {
		return one == clientID
	}
	var many []string
	if err := json.Unmarshal(raw, &many); err == nil {
		for _, a := range many {
			if a == clientID {
				return true
			}
		}
	}
	return false
}

func emailVerified(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return false
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err == nil {
		return b
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return strings.EqualFold(s, "true")
	}
	return false
}
