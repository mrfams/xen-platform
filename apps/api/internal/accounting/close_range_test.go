package accounting

import "testing"

// The comparison window must end the day before the current one starts and be
// the same number of days. A month-on-month view that overlaps or drops a day
// is wrong even when both totals look plausible.
func TestPreviousRange(t *testing.T) {
	cases := [][4]string{
		{"2026-02-01", "2026-02-28", "2026-01-04", "2026-01-31"},
		{"2026-03-01", "2026-03-31", "2026-01-29", "2026-02-28"},
		{"2026-01-01", "2026-01-31", "2025-12-01", "2025-12-31"},
		{"2026-01-15", "2026-01-15", "2026-01-14", "2026-01-14"},
	}
	for _, c := range cases {
		gotFrom, gotTo, err := PreviousRange(c[0], c[1])
		if err != nil {
			t.Fatalf("%s..%s: %v", c[0], c[1], err)
		}
		if gotFrom != c[2] || gotTo != c[3] {
			t.Fatalf("%s..%s: got %s..%s, want %s..%s", c[0], c[1], gotFrom, gotTo, c[2], c[3])
		}
	}
}

func TestPreviousRangeRejectsBadInput(t *testing.T) {
	if _, _, err := PreviousRange("2026-03-01", "2026-02-01"); err == nil {
		t.Fatal("a backwards range must be refused")
	}
	if _, _, err := PreviousRange("", "2026-02-01"); err == nil {
		t.Fatal("an empty date must be refused")
	}
}
