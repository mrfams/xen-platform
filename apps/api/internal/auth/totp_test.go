package auth

import "testing"

// TestRecoveryCodes proves recovery codes are unique, hash differently from
// plaintext, match only their own hash, and ignore case/dashes on input.
func TestRecoveryCodes(t *testing.T) {
	codes, err := NewRecoveryCodes()
	if err != nil {
		t.Fatal(err)
	}
	if len(codes) != 8 {
		t.Fatalf("codes = %d, want 8", len(codes))
	}
	seen := map[string]bool{}
	for _, c := range codes {
		if c == "" || seen[c] {
			t.Fatalf("empty or duplicate recovery code")
		}
		seen[c] = true
		h := HashRecoveryCode(c)
		if h == c || len(h) != 64 {
			t.Fatalf("hash looks wrong: %q", h)
		}
		if !RecoveryMatches(c, h) {
			t.Fatal("recovery code did not match its own hash")
		}
		if RecoveryMatches(codes[0], HashRecoveryCode(codes[1])) && codes[0] != codes[1] {
			t.Fatal("code matched another code's hash")
		}
	}
	if !RecoveryMatches("ABC-DEF", HashRecoveryCode("abcdef")) {
		t.Fatal("case/dash normalization failed")
	}
	if RecoveryMatches("", HashRecoveryCode("x")) || RecoveryMatches("x", "") {
		t.Fatal("empty input matched")
	}
}
