package payroll

import "testing"

func TestPermitDocStateUsesPeriodDates(t *testing.T) {
	// A permit valid through 2026 is valid for a 2026-01 payroll even though
	// it has expired by the time payroll is recalculated in 2027.
	v, e := permitDocState("expired", "2026-12-31", "2026-01-01", "2026-01-01", "2026-01-31")
	if !v || e {
		t.Fatalf("2026 permit in 2026 period: valid=%v expired=%v, want true/false", v, e)
	}
	// A permit that expired before the period is expired.
	v, e = permitDocState("valid", "2025-12-31", "2025-01-01", "2026-01-01", "2026-01-31")
	if v || !e {
		t.Fatalf("expired before period: valid=%v expired=%v, want false/true", v, e)
	}
	// A permit issued after the period does not count.
	v, e = permitDocState("valid", "2026-12-31", "2026-03-01", "2026-01-01", "2026-01-31")
	if v || e {
		t.Fatalf("issued after period: valid=%v expired=%v, want false/false", v, e)
	}
	// No expiry date falls back to the recorded status.
	v, e = permitDocState("valid", "", "2026-01-01", "2026-01-01", "2026-01-31")
	if !v || e {
		t.Fatalf("status fallback valid: valid=%v expired=%v, want true/false", v, e)
	}
	v, e = permitDocState("expired", "", "", "2026-01-01", "2026-01-31")
	if v || !e {
		t.Fatalf("status fallback expired: valid=%v expired=%v, want false/true", v, e)
	}
}
