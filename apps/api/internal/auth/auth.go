package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argonTime    = 3
	argonMemory  = 64 * 1024 // KiB
	argonThreads = 4
	argonKeyLen  = 32
	saltLen      = 16
)

var ErrBadPassword = errors.New("bad password")

// HashPassword hashes a password with Argon2id. Output: phc-style string.
func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	h := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	enc := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		argonMemory, argonTime, argonThreads,
		enc.EncodeToString(salt), enc.EncodeToString(h)), nil
}

// VerifyPassword checks a password against a stored hash. Constant-time compare
// via subtle equality on the derived key.
func VerifyPassword(stored, password string) error {
	if stored == "" || password == "" {
		return ErrBadPassword
	}
	parts := strings.Split(stored, "$")
	if len(parts) != 6 {
		return ErrBadPassword
	}
	// $argon2id$v=19$m=...,t=...,p=...$salt$hash
	params := parts[3]
	var mem, timeCost, threads int
	if _, err := fmt.Sscanf(params, "m=%d,t=%d,p=%d", &mem, &timeCost, &threads); err != nil {
		return ErrBadPassword
	}
	enc := base64.RawStdEncoding
	salt, err := enc.DecodeString(parts[4])
	if err != nil {
		return ErrBadPassword
	}
	want, err := enc.DecodeString(parts[5])
	if err != nil {
		return ErrBadPassword
	}
	got := argon2.IDKey([]byte(password), salt, uint32(timeCost), uint32(mem), uint8(threads), uint32(len(want)))
	if subtleEqual(got, want) {
		return nil
	}
	return ErrBadPassword
}

func subtleEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var v byte
	for i := range a {
		v |= a[i] ^ b[i]
	}
	return v == 0
}

// NewToken returns a random opaque token and its hash. Store only the hash.
func NewToken() (raw, hash string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	raw = hex.EncodeToString(b)
	h := sha256.Sum256([]byte(raw))
	return raw, hex.EncodeToString(h[:]), nil
}

// HashToken hashes a raw token for storage/comparison.
func HashToken(raw string) string {
	h := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(h[:])
}

// NewSCIMToken returns a raw SCIM bearer token (shown once) and its hash.
func NewSCIMToken() (raw, hash string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	raw = "flow_scim_" + hex.EncodeToString(b)
	return raw, HashToken(raw), nil
}

// NewAPIKey returns a raw API key (shown once) and its hash.
func NewAPIKey() (raw, hash string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	raw = "flow_sk_" + hex.EncodeToString(b)
	h := sha256.Sum256([]byte(raw))
	return raw, hex.EncodeToString(h[:]), nil
}

// Slugify makes a URL-safe slug. Falls back to "company".
func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	out := make([]byte, 0, len(s))
	prevDash := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			out = append(out, byte(r))
			prevDash = false
		case r == ' ' || r == '-' || r == '_':
			if !prevDash && len(out) > 0 {
				out = append(out, '-')
				prevDash = true
			}
		}
	}
	res := strings.Trim(string(out), "-")
	if len(res) > 60 {
		res = strings.Trim(res[:60], "-")
	}
	if res == "" {
		return "company"
	}
	return res
}
