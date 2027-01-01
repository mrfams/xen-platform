package app

import (
	"testing"
	"time"
)

func TestNextRunAt(t *testing.T) {
	base := time.Date(2027, 1, 15, 10, 30, 0, 0, time.UTC)
	cases := []struct {
		schedule string
		want     time.Time
	}{
		{"daily", base.Add(24 * time.Hour)},
		{"weekly", base.Add(7 * 24 * time.Hour)},
		{"monthly", base.Add(30 * 24 * time.Hour)},
	}
	for _, tc := range cases {
		got, err := nextRunAt(tc.schedule, base)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", tc.schedule, err)
		}
		if !got.Equal(tc.want) {
			t.Fatalf("%s: got %v, want %v", tc.schedule, got, tc.want)
		}
	}
	if _, err := nextRunAt("hourly", base); err == nil {
		t.Fatal("unknown schedule accepted")
	}
	if _, err := nextRunAt("", base); err == nil {
		t.Fatal("empty schedule accepted by nextRunAt")
	}
}
