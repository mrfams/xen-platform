// Package gservice holds the small Google service account helpers shared by
// the Google Workspace directory connector and FCM push: parse a service
// account JSON key and sign an RS256 JWT assertion.
package gservice

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"strings"
	"time"
)

// ServiceAccount is the subset of a service account JSON key we use.
type ServiceAccount struct {
	Type        string `json:"type"`
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
	TokenURI    string `json:"token_uri"`
}

// ParseServiceAccount checks the service account JSON key shape.
func ParseServiceAccount(raw string) (ServiceAccount, error) {
	var sa ServiceAccount
	if err := json.Unmarshal([]byte(raw), &sa); err != nil {
		return sa, errors.New("key must be JSON")
	}
	if sa.Type != "service_account" || sa.ClientEmail == "" || sa.PrivateKey == "" {
		return sa, errors.New("JSON must be a service account key with client_email and private_key")
	}
	if _, err := parseRSAPrivateKey(sa.PrivateKey); err != nil {
		return sa, errors.New("private_key is not a valid RSA PEM key")
	}
	return sa, nil
}

func parseRSAPrivateKey(pemStr string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(strings.TrimSpace(pemStr)))
	if block == nil {
		return nil, errors.New("private key must be PEM")
	}
	if k, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		if rk, ok := k.(*rsa.PrivateKey); ok {
			return rk, nil
		}
		return nil, errors.New("private key must be RSA")
	}
	return x509.ParsePKCS1PrivateKey(block.Bytes)
}

// BuildJWT makes a signed JWT assertion for a service account. sub is set
// only when adminEmail is not empty (domain-wide delegation).
func BuildJWT(sa ServiceAccount, adminEmail, scope, aud string, now time.Time) (string, error) {
	key, err := parseRSAPrivateKey(sa.PrivateKey)
	if err != nil {
		return "", err
	}
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	claims := map[string]any{
		"iss": sa.ClientEmail, "scope": scope, "aud": aud,
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(),
	}
	if adminEmail != "" {
		claims["sub"] = adminEmail
	}
	claimJSON, _ := json.Marshal(claims)
	enc := base64.RawURLEncoding.EncodeToString
	unsigned := enc(header) + "." + enc(claimJSON)
	sum := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return unsigned + "." + enc(sig), nil
}
