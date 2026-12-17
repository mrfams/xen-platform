package payroll

import (
	"testing"

	"flow/api/internal/pack"
)

func baseInput() CalcInput {
	pk, _ := pack.LoadPack("us/2024")
	p := pack.USPack{Federal: pack.FederalRule{Expression: pk.Lines[0].Expression}, FICA: pack.FICARule{Expression: pk.Lines[1].Expression}, FUTA: pack.FUTARule{Expression: pk.Lines[2].Expression}}
	return CalcInput{
		Kind:                     "salary",
		AmountCents:              6000000, // $60,000 a year
		FTEHundredths:            100,
		Freq:                     "monthly",
		StartDate:                "2024-01-01",
		PeriodStart:              "2024-02-01",
		PeriodEnd:                "2024-02-29",
		OvertimeMultiplierX100:   150,
		FedExpr:                  p.Federal.Expression,
		FicaExpr:                 p.FICA.Expression,
		FutaExpr:                 p.FUTA.Expression,
	}
}

func checkLine(t *testing.T, name string, in CalcInput, gross, federal, fica, net int64) {
	t.Helper()
	line, err := calcLine(in)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if line.GrossCents != gross || line.FederalCents != federal || line.FICACents != fica || line.NetCents != net {
		t.Errorf("%s: got gross=%d federal=%d fica=%d net=%d, want gross=%d federal=%d fica=%d net=%d",
			name, line.GrossCents, line.FederalCents, line.FICACents, line.NetCents, gross, federal, fica, net)
	}
}

func TestFullMonthRegression(t *testing.T) {
	// Same numbers as the live Feb 2024 run: $60k salary, monthly, full time.
	checkLine(t, "full month", baseInput(), 500000, 43467, 38250, 418283)
}

func TestMidPeriodStart(t *testing.T) {
	in := baseInput()
	in.StartDate = "2024-02-15" // 15 of 29 days worked
	checkLine(t, "mid-period start", in, 258621, 14501, 19785, 224335)
}

func TestMidPeriodExit(t *testing.T) {
	in := baseInput()
	in.EndDate = "2024-02-10" // 10 of 29 days worked
	checkLine(t, "mid-period exit", in, 172414, 5075, 13190, 154149)
}

func TestUnpaidLeave(t *testing.T) {
	in := baseInput()
	in.UnpaidDays = 5 // worked 24 of 29 days
	checkLine(t, "unpaid leave", in, 413793, 33122, 31655, 349016)
}

func TestPartTimeFTE(t *testing.T) {
	in := baseInput()
	in.FTEHundredths = 50 // half time, full month
	line, err := calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	if line.GrossCents != 250000 {
		t.Errorf("half-time gross: got %d, want 250000", line.GrossCents)
	}
}

func TestHourlyOvertime(t *testing.T) {
	in := baseInput()
	in.Kind = "hourly"
	in.AmountCents = 2500 // $25.00 an hour
	in.HasTime = true
	in.RegularHoursHundredths = 8000   // 80 hours
	in.OvertimeHoursHundredths = 1000  // 10 hours at 1.5x
	in.OvertimeMultiplierX100 = 150
	checkLine(t, "hourly overtime", in, 237500, 11967, 18169, 207364)
	line, err := calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	if line.EmployerCents != 19594 { // FICA 18169 + FUTA 1425
		t.Errorf("employer cost: got %d, want 19594", line.EmployerCents)
	}
}

func TestPretaxAndBonus(t *testing.T) {
	in := baseInput()
	in.AdjEarning = 100000   // $1,000 bonus in this period
	in.AdjPretax = 20000     // $200 pretax, lowers taxable pay
	in.AdjDeduction = 5000   // $50 after-tax deduction
	checkLine(t, "pretax and bonus", in, 600000, 59608, 44370, 471022)
	line, err := calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	if line.PretaxCents != 20000 {
		t.Errorf("pretax: got %d, want 20000", line.PretaxCents)
	}
}

func TestYearToDateCaps(t *testing.T) {
	in := baseInput()
	in.AmountCents = 20000000 // $200,000 a year, monthly period $16,666.67
	// 10 prior months: $166,666.70 already paid this year.
	in.YTDTaxableBeforeCents = 16666670
	line, err := calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	// Gross: 20000000/12 = 1666666 (integer division) prorated full month.
	// FICA: only 193330c of SS wage base left (16860000-16666670)
	// = 111990c... compute: 193330*0.062=11986.46->11986; Medicare 1666666*0.0145=24166.66->24167.
	if line.GrossCents != 1666666 {
		t.Errorf("gross: got %d, want 1666666", line.GrossCents)
	}
	if line.FICACents != 36153 {
		t.Errorf("fica at cap straddle: got %d, want 36153", line.FICACents)
	}
	// FUTA: base used up months ago, so employer cost = FICA only.
	if line.EmployerCents != 36153 {
		t.Errorf("employer (FUTA 0 past base): got %d, want 36153", line.EmployerCents)
	}
	// Fully past the SS cap: FICA is Medicare only.
	in.YTDTaxableBeforeCents = 20000000
	line, err = calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	if line.FICACents != 24167 {
		t.Errorf("fica past cap (Medicare only): got %d, want 24167", line.FICACents)
	}
	if line.EmployerCents != 24167 {
		t.Errorf("employer past caps: got %d, want 24167", line.EmployerCents)
	}
}

func ukInput() CalcInput {
	pk, _ := pack.LoadPack("gb/2024")
	p := pack.USPack{Federal: pack.FederalRule{Expression: pk.Lines[0].Expression}, FICA: pack.FICARule{Expression: pk.Lines[1].Expression}, FUTA: pack.FUTARule{Expression: pk.Lines[2].Expression}}
	return CalcInput{
		Kind:                   "salary",
		AmountCents:            3600000,
		FTEHundredths:          100,
		Freq:                   "monthly",
		StartDate:              "2024-04-06",
		PeriodStart:            "2024-04-06",
		PeriodEnd:              "2024-05-05",
		OvertimeMultiplierX100: 150,
		FedExpr:                p.Federal.Expression,
		FicaExpr:               p.FICA.Expression,
		FutaExpr:               p.FUTA.Expression,
		CumFed:                 true,
		PeriodNo:               1,
	}
}

func TestUKFirstMonthPAYE(t *testing.T) {
	in := ukInput()
	checkLine(t, "UK month 1", in, 300000, 39050, 22064, 238886)
	line, err := calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	if line.EmployerCents != 53004 { // employee NIC 22064 + employer NIC 30940
		t.Errorf("UK employer cost: got %d, want 53004", line.EmployerCents)
	}
}

func TestUKLaterMonthPAYE(t *testing.T) {
	// Month 6 at GBP 3,000/mo: annualised taxable 2343000*... due since
	// 6 April = 234300 (period 6 of 12). Paid months 1-5 = 195250.
	// This month PAYE = 234300-195250 = 39050. NIC is per period: 22064.
	in := ukInput()
	in.PeriodNo = 6
	in.TYTDBeforeCents = 1500000
	in.TYDTaxPaidBeforeCents = 195250
	checkLine(t, "UK month 6", in, 300000, 39050, 22064, 238886)
	line, err := calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	if line.EmployerCents != 53004 {
		t.Errorf("UK employer cost month 6: got %d, want 53004", line.EmployerCents)
	}
}

func TestUKHighEarnerNICRates(t *testing.T) {
	in := ukInput()
	in.AmountCents = 6000000
	line, err := calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	if line.FICACents != 33198 {
		t.Errorf("UK employee NIC high: got %d, want 33198", line.FICACents)
	}
	if line.EmployerCents != 91738 { // 33198 + 58540
		t.Errorf("UK employer cost high: got %d, want 91738", line.EmployerCents)
	}
}

func TestTaxYearStart(t *testing.T) {
	cases := []struct {
		date string
		m, d int
		want string
	}{
		{"2024-05-01", 4, 6, "2024-04-06"},
		{"2024-04-06", 4, 6, "2024-04-06"},
		{"2024-04-05", 4, 6, "2023-04-06"},
		{"2024-02-10", 4, 6, "2023-04-06"},
		{"2024-02-10", 1, 1, "2024-01-01"},
	}
	for _, c := range cases {
		got := taxYearStart(c.date, c.m, c.d)
		if got != c.want {
			t.Errorf("taxYearStart(%s,%d,%d): got %s, want %s", c.date, c.m, c.d, got, c.want)
		}
	}
}

func TestPlannedShiftsHourly(t *testing.T) {
	// No clocked hours. Planned roster: 80 regular + 10 overtime hours
	// at $25.00. Same gross as clocked hours (237500), prorated full month.
	in := baseInput()
	in.Kind = "hourly"
	in.AmountCents = 2500
	in.HasShifts = true
	in.ShiftRegularHundredths = 8000
	in.ShiftOvertimeHundredths = 1000
	in.OvertimeMultiplierX100 = 150
	checkLine(t, "planned shifts", in, 237500, 11967, 18169, 207364)
	line, err := calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	if line.EmployerCents != 19594 {
		t.Errorf("employer cost planned: got %d, want 19594", line.EmployerCents)
	}
}

func TestClockedHoursBeatShifts(t *testing.T) {
	// Clocked hours exist, so the roster is ignored even when larger.
	in := baseInput()
	in.Kind = "hourly"
	in.AmountCents = 2500
	in.HasTime = true
	in.RegularHoursHundredths = 8000
	in.OvertimeHoursHundredths = 1000
	in.OvertimeMultiplierX100 = 150
	in.HasShifts = true
	in.ShiftRegularHundredths = 16000
	in.ShiftOvertimeHundredths = 2000
	checkLine(t, "clocked beats shifts", in, 237500, 11967, 18169, 207364)
}

func TestPlannedShiftsProrated(t *testing.T) {
	// Mid-period start (15 of 29 days). Planned hours scale down with
	// the worked window, same proration as the terms fallback.
	in := baseInput()
	in.Kind = "hourly"
	in.AmountCents = 2500
	in.StartDate = "2024-02-15"
	in.HasShifts = true
	in.ShiftRegularHundredths = 8000
	in.ShiftOvertimeHundredths = 1000
	in.OvertimeMultiplierX100 = 150
	line, err := calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	// 237500 * 15/29 = 122845 (half-up).
	if line.GrossCents != 122845 {
		t.Errorf("planned prorated gross: got %d, want 122845", line.GrossCents)
	}
}

func TestMissingTaxRuleFails(t *testing.T) {
	in := baseInput()
	in.FedExpr = ""
	if _, err := calcLine(in); err == nil {
		t.Error("missing federal rule must fail, not fall back to hidden bands")
	}
}

func TestPeriodForDate(t *testing.T) {
	cases := []struct{ freq, anchor, date, start, end string }{
		{"monthly", "2024-01-01", "2024-02-15", "2024-02-01", "2024-02-29"},
		{"biweekly", "2024-01-01", "2024-01-20", "2024-01-15", "2024-01-28"},
		{"weekly", "2024-01-01", "2024-01-03", "2024-01-01", "2024-01-07"},
		{"semimonthly", "2024-01-01", "2024-02-20", "2024-02-16", "2024-02-29"},
		{"semimonthly", "2024-01-01", "2024-02-05", "2024-02-01", "2024-02-15"},
	}
	for _, c := range cases {
		start, end := PeriodForDate(c.freq, c.anchor, c.date)
		if start != c.start || end != c.end {
			t.Errorf("%s %s: got %s to %s, want %s to %s", c.freq, c.date, start, end, c.start, c.end)
		}
	}
}
