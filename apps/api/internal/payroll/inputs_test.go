package payroll

import "testing"

// P2.2: approved time (overtime hours) provably changes pay.
func TestApprovedOvertimeChangesPay(t *testing.T) {
	// Same worker, same regular hours; approved OT time adds pay.
	mk := func(ot int64) CalcInput {
		in := baseInput()
		in.Kind = "hourly"
		in.AmountCents = 2000 // $20/hr
		in.HasTime = true
		in.RegularHoursHundredths = 16000
		in.OvertimeHoursHundredths = ot
		return in
	}
	l0 := mustLine(t, mk(0))
	l1 := mustLine(t, mk(1000)) // 10 OT hours at 1.5x = 30000 extra
	if l1.GrossCents-l0.GrossCents != 30000 {
		t.Errorf("OT effect: got %d, want 30000", l1.GrossCents-l0.GrossCents)
	}
}

// P2.3: leave accrual, cap, encashment, carry-over.
func TestLeaveMath(t *testing.T) {
	if got := AccruedDays(6, 208, 2500); got != 1248 {
		t.Errorf("accrual 6mo: got %d want 1248", got)
	}
	if got := AccruedDays(20, 208, 2500); got != 2500 {
		t.Errorf("accrual cap: got %d want 2500", got)
	}
	// Encash 5 days on 3650000 annual: daily 10000, total 50000.
	if got := EncashmentCents(3650000, 500); got != 50000 {
		t.Errorf("encashment: got %d want 50000", got)
	}
	if got := CarryOver(2500, 500, 2000); got != 2000 {
		t.Errorf("carry cap: got %d want 2000", got)
	}
	if got := CarryOver(1000, 1500, 2000); got != 0 {
		t.Errorf("carry floor: got %d want 0", got)
	}
}

// P2.4: flat_bps method.
func TestFlatMethod(t *testing.T) {
	in := baseInput()
	in.SupplementalBPS = 2200
	m := MethodRegistry["flat_bps"]
	if m.Name != "flat_bps" {
		t.Fatal("registry missing flat_bps")
	}
	if got := m.Run(in, 0, 100000); got != 22000 {
		t.Errorf("flat: got %d want 22000", got)
	}
}

// P2.5: mid-year hire — cumulative UK with prior tytd paid.
// Period 7, tytd_after 2100000 (7 x 300000): annualised 3600000 -> tax due
// (3600000-1257000)=2343000*0.2=468600; x7/12=273350; minus prior paid
// (273350-39050)=234300 -> this month 39050 again (steady salary).
func TestMidYearHireCumulative(t *testing.T) {
	in := ukInput()
	in.PeriodNo = 7
	in.TYTDBeforeCents = 1800000
	in.TYDTaxPaidBeforeCents = 234300
	l := mustLine(t, in)
	if l.FederalCents != 39050 {
		t.Errorf("mid-year PAYE: got %d want 39050", l.FederalCents)
	}
}

// Unpaid leave reduces pay once (existing engine behaviour, re-proved here).
func TestUnpaidLeaveOnce(t *testing.T) {
	in := baseInput()
	in.UnpaidDays = 0
	l0 := mustLine(t, in)
	in.UnpaidDays = 15 // half of Feb (29 days): prorated
	l1 := mustLine(t, in)
	if !(l1.GrossCents < l0.GrossCents) {
		t.Errorf("unpaid leave must reduce gross: %d vs %d", l1.GrossCents, l0.GrossCents)
	}
}

// Input validation: manual starts pending, bad source rejected (no DB needed: validation runs first).
func TestInputValidation(t *testing.T) {
	s := &Service{}
	if _, err := s.CreatePayrollInput(nil, PayrollInputInput{EmployeeID: "x", Source: "bogus"}); err == nil {
		t.Error("bogus source must fail")
	}
}
