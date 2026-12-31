package accounting

import "testing"

func TestShiftYears(t *testing.T) {
	f, tt, err := ShiftYears("2026-01-01", "2026-03-31", -1)
	if err != nil || f != "2025-01-01" || tt != "2025-03-31" {
		t.Fatalf("got %s..%s %v", f, tt, err)
	}
	// Leap day clamps to Feb 28 in a non-leap year.
	f, tt, err = ShiftYears("2024-02-29", "2024-02-29", -1)
	if err != nil || f != "2023-02-28" || tt != "2023-02-28" {
		t.Fatalf("leap day: got %s..%s %v", f, tt, err)
	}
	if _, _, err := ShiftYears("bad", "2026-01-01", -1); err == nil {
		t.Fatal("bad date must fail")
	}
}

func TestMonthEnds(t *testing.T) {
	m := MonthEnds(2024) // leap year
	if len(m) != 12 || m[0] != "2024-01-31" || m[1] != "2024-02-29" || m[11] != "2024-12-31" {
		t.Fatalf("month ends: %v", m)
	}
	m = MonthEnds(2026)
	if m[1] != "2026-02-28" || m[3] != "2026-04-30" {
		t.Fatalf("2026 month ends: %v", m)
	}
}

func TestCSVCellEscapesFormulaAndNewlines(t *testing.T) {
	if got := csvCell("=cmd()"); got != "'=cmd()" {
		t.Fatalf("formula cell: %q", got)
	}
	if got := csvCell("a\nb"); got != "a b" {
		t.Fatalf("newline cell: %q", got)
	}
	if got := csvCell("Rent"); got != "Rent" {
		t.Fatalf("plain cell: %q", got)
	}
}
