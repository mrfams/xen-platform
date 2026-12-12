package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"strings"
	"time"
)

// TOTP is RFC 6238 with HMAC-SHA1, 30-second steps, 6 digits. Hand-rolled
// on the standard library so no new dependency is needed. One-time codes
// are accepted within one step either side of the current step.

// NewTOTPSecret makes a fresh base32 secret (20 random bytes).
func NewTOTPSecret() (string, error) {
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b), nil
}

// TOTPCode returns the 6-digit code for a secret at time t.
func TOTPCode(secret string, t time.Time) (string, error) {
	key, err := decodeSecret(secret)
	if err != nil {
		return "", err
	}
	counter := uint64(t.Unix() / 30)
	return hotp(key, counter), nil
}

// VerifyTOTP accepts the current step and one step either side.
func VerifyTOTP(secret, code string) bool {
	code = strings.TrimSpace(strings.ReplaceAll(code, " ", ""))
	if len(code) != 6 {
		return false
	}
	key, err := decodeSecret(secret)
	if err != nil {
		return false
	}
	now := uint64(time.Now().Unix() / 30)
	for _, d := range []int64{-1, 0, 1} {
		c := int64(now) + int64(d)
		if c < 0 {
			continue
		}
		if subtleEqual([]byte(hotp(key, uint64(c))), []byte(code)) {
			return true
		}
	}
	return false
}

func decodeSecret(secret string) ([]byte, error) {
	s := strings.ToUpper(strings.TrimSpace(strings.ReplaceAll(secret, " ", "")))
	if pad := len(s) % 8; pad != 0 {
		s += strings.Repeat("=", 8-pad)
	}
	return base32.StdEncoding.DecodeString(s)
}

func hotp(key []byte, counter uint64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	v := (uint32(sum[off]&0x7f) << 24) | (uint32(sum[off+1]) << 16) |
		(uint32(sum[off+2]) << 8) | uint32(sum[off+3])
	return fmt.Sprintf("%06d", v%1000000)
}

// NewRecoveryCodes makes 8 one-time recovery codes. Plaintext is shown
// once; only hashes are stored.
func NewRecoveryCodes() ([]string, error) {
	out := make([]string, 0, 8)
	for i := 0; i < 8; i++ {
		b := make([]byte, 6)
		if _, err := rand.Read(b); err != nil {
			return nil, err
		}
		out = append(out, base64.RawURLEncoding.EncodeToString(b))
	}
	return out, nil
}

// HashRecoveryCode hashes a recovery code for storage.
func HashRecoveryCode(code string) string {
	h := sha256.Sum256([]byte(normalizeRecovery(code)))
	return fmt.Sprintf("%x", h)
}

func normalizeRecovery(code string) string {
	return strings.ToLower(strings.TrimSpace(strings.ReplaceAll(code, "-", "")))
}

// RecoveryMatches reports whether code matches a stored hash.
func RecoveryMatches(code, storedHash string) bool {
	if code == "" || storedHash == "" {
		return false
	}
	return subtleEqual([]byte(HashRecoveryCode(code)), []byte(storedHash))
}
