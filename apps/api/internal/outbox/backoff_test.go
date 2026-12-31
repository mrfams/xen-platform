package outbox

import (
	"testing"
	"time"
)

// TestBackoff proves retry waits grow and are capped by the dead-letter rule.
func TestBackoff(t *testing.T) {
	cases := map[int]time.Duration{
		0: time.Minute, 1: time.Minute, 2: 5 * time.Minute,
		3: 30 * time.Minute, 4: 2 * time.Hour, 9: 2 * time.Hour,
	}
	for in, want := range cases {
		if got := Backoff(in); got != want {
			t.Errorf("Backoff(%d) = %v, want %v", in, got, want)
		}
	}
}
