package payroll

import "testing"

func TestFinalSettlementProratesToLastDay(t *testing.T) {
	// Full January, leaver works 20 of 31 days, 3.5 days of leave unused.
	out, err := ComputeFinalSettlement(FinalSettlementInput{
		MonthlyBaseCents: 310000,
		PeriodStart:      "2026-01-01",
		PeriodEnd:        "2026-01-31",
		LastDay:          "2026-01-20",
		UnusedLeaveDays:  350,
		DailyRateCents:   10000,
	})
	if err != nil {
		t.Fatalf("compute: %v", err)
	}
	if out.DaysInPeriod != 31 || out.DaysWorked != 20 {
		t.Fatalf("days: got %d in period, %d worked", out.DaysInPeriod, out.DaysWorked)
	}
	if out.ProratedPay != 200000 {
		t.Fatalf("prorated: want 200000, got %d", out.ProratedPay)
	}
	if out.LeavePayout != 35000 {
		t.Fatalf("leave: want 35000, got %d", out.LeavePayout)
	}
	if out.GrossTotal != 235000 {
		t.Fatalf("total: want 235000, got %d", out.GrossTotal)
	}
}

func TestFinalSettlementFullPeriodKeepsBasePay(t *testing.T) {
	out, err := ComputeFinalSettlement(FinalSettlementInput{
		MonthlyBaseCents: 250000,
		PeriodStart:      "2026-02-01",
		PeriodEnd:        "2026-02-28",
		LastDay:          "2026-02-28",
	})
	if err != nil {
		t.Fatalf("compute: %v", err)
	}
	if out.ProratedPay != 250000 {
		t.Fatalf("full period: want 250000, got %d", out.ProratedPay)
	}
	if out.LeavePayout != 0 || out.GrossTotal != 250000 {
		t.Fatalf("full period total: got leave %d, total %d", out.LeavePayout, out.GrossTotal)
	}
}

func TestFinalSettlementLastDayAfterPeriodIsCapped(t *testing.T) {
	out, err := ComputeFinalSettlement(FinalSettlementInput{
		MonthlyBaseCents: 100000,
		PeriodStart:      "2026-03-01",
		PeriodEnd:        "2026-03-31",
		LastDay:          "2026-04-15",
	})
	if err != nil {
		t.Fatalf("compute: %v", err)
	}
	if out.DaysWorked != 31 || out.ProratedPay != 100000 {
		t.Fatalf("cap: got %d days, %d pay", out.DaysWorked, out.ProratedPay)
	}
}

func TestFinalSettlementRoundsHalfUp(t *testing.T) {
	// 100 cents over 3 days, 1 day worked: 33.33 rounds to 33; 200 over 3: 66.67 → 67.
	out, err := ComputeFinalSettlement(FinalSettlementInput{
		MonthlyBaseCents: 200,
		PeriodStart:      "2026-04-01",
		PeriodEnd:        "2026-04-03",
		LastDay:          "2026-04-01",
	})
	if err != nil {
		t.Fatalf("compute: %v", err)
	}
	if out.ProratedPay != 67 {
		t.Fatalf("rounding: want 67, got %d", out.ProratedPay)
	}
}

func TestMonthlyBaseConversion(t *testing.T) {
	cases := []struct {
		amount int64
		freq   string
		want   int64
	}{
		{310000, "monthly", 310000},
		{155000, "semimonthly", 310000},
		{120000, "biweekly", 260000},
		{60000, "weekly", 260000},
		{100, "biweekly", 217},
	}
	for _, c := range cases {
		got, err := MonthlyBaseCents(c.amount, c.freq)
		if err != nil || got != c.want {
			t.Fatalf("%d %s: got %d %v, want %d", c.amount, c.freq, got, err, c.want)
		}
	}
	if _, err := MonthlyBaseCents(100, "yearly"); err == nil {
		t.Fatal("bad frequency must fail")
	}
	if _, err := MonthlyBaseCents(-1, "monthly"); err == nil {
		t.Fatal("negative amount must fail")
	}
	if got := DailyRateCents(310000); got != 10333 {
		t.Fatalf("daily rate: want 10333, got %d", got)
	}
}

func TestArrearsSplitsPaidPeriodAtChange(t *testing.T) {
	// Paid January at 310000; a raise to 372000 takes effect on 16 January.
	// 15 days were paid too low (Jan 1..15), 16 days at the new rate.
	out, err := ComputeArrears(ArrearsInput{
		OldPeriodCents: 310000, NewPeriodCents: 372000,
		PeriodStart: "2026-01-01", PeriodEnd: "2026-01-31", EffectiveFrom: "2026-01-16",
	})
	if err != nil {
		t.Fatalf("compute: %v", err)
	}
	if out.DaysInPeriod != 31 || out.DaysAtOld != 15 || out.DaysAtNew != 16 {
		t.Fatalf("days: %d/%d/%d, want 31/15/16", out.DaysInPeriod, out.DaysAtOld, out.DaysAtNew)
	}
	// 62000 * 15 / 31 = 30000 exactly.
	if out.ArrearsCents != 30000 {
		t.Fatalf("arrears: want 30000, got %d", out.ArrearsCents)
	}
}

func TestArrearsEdgeCases(t *testing.T) {
	zero, err := ComputeArrears(ArrearsInput{
		OldPeriodCents: 310000, NewPeriodCents: 372000,
		PeriodStart: "2026-01-01", PeriodEnd: "2026-01-31", EffectiveFrom: "2026-01-01",
	})
	if err != nil || zero.ArrearsCents != 0 || zero.DaysAtOld != 0 {
		t.Fatalf("start-date change: %+v %v", zero, err)
	}
	full, err := ComputeArrears(ArrearsInput{
		OldPeriodCents: 310000, NewPeriodCents: 372000,
		PeriodStart: "2026-01-01", PeriodEnd: "2026-01-31", EffectiveFrom: "2026-02-10",
	})
	if err != nil || full.ArrearsCents != 62000 || full.DaysAtOld != 31 {
		t.Fatalf("after period: %+v %v", full, err)
	}
	decrease, err := ComputeArrears(ArrearsInput{
		OldPeriodCents: 372000, NewPeriodCents: 310000,
		PeriodStart: "2026-01-01", PeriodEnd: "2026-01-31", EffectiveFrom: "2026-02-10",
	})
	if err != nil || decrease.ArrearsCents != -62000 {
		t.Fatalf("decrease must be a negative arrears: %+v %v", decrease, err)
	}
	if _, err := ComputeArrears(ArrearsInput{PeriodStart: "2026-01-01", PeriodEnd: "2026-01-31", EffectiveFrom: "bad"}); err == nil {
		t.Fatal("bad date must fail")
	}
}

func TestFinalSettlementRejectsBadInput(t *testing.T) {
	cases := []FinalSettlementInput{
		{MonthlyBaseCents: 100, PeriodStart: "2026-01-01", PeriodEnd: "2025-12-31", LastDay: "2026-01-01"},
		{MonthlyBaseCents: -1, PeriodStart: "2026-01-01", PeriodEnd: "2026-01-31", LastDay: "2026-01-01"},
		{MonthlyBaseCents: 100, PeriodStart: "nope", PeriodEnd: "2026-01-31", LastDay: "2026-01-01"},
		{MonthlyBaseCents: 100, PeriodStart: "2026-01-01", PeriodEnd: "2026-01-31", LastDay: "2026-01-01", UnusedLeaveDays: -5},
	}
	for i, c := range cases {
		if _, err := ComputeFinalSettlement(c); err == nil {
			t.Fatalf("case %d: want error, got none", i)
		}
	}
}
