package payroll

import (
	"encoding/json"
	"strings"
	"testing"

	"flow/api/internal/hr"
)

func mustLine(t *testing.T, in CalcInput) LineView {
	t.Helper()
	l, err := calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// Benefit pretax lowers taxable pay: $200 401(k)-style pretax.
// Taxable = 500000-20000=480000. Annual 5760000. Annual tax:
// (5760000-1460000)=4300000 <=4715000 band2: 116000+(4300000-1160000)*0.12
// =116000+376800=492800 /12 = 41066.67 -> 41067. FICA on 480000:
// SS 480000*0.062=29760, Med 480000*0.0145=6960, total 36720.
// Net = gross - pretax - fed - fica = 500000-20000-41067-36720=402213.
func TestBenefitPretaxLowersTax(t *testing.T) {
	in := baseInput()
	in.Benefits = []BenefitInput{{Code: "401k", Kind: "pretax", CalcType: "fixed", EmployeeCents: 20000}}
	l := mustLine(t, in)
	if l.PretaxCents != 20000 || l.FederalCents != 41067 || l.FICACents != 36720 || l.NetCents != 402213 {
		t.Errorf("pretax benefit: got pretax=%d fed=%d fica=%d net=%d, want 20000/41067/36720/402213", l.PretaxCents, l.FederalCents, l.FICACents, l.NetCents)
	}
}

// Benefit as percent of gross, with employer share added to employer cost.
// 10% of 500000 = 50000 deduction (after-tax). Federal/FICA unchanged from
// base (43467/38250) because taxable is unchanged. Employer = FICA 38250 +
// FUTA 3000 + employer 5% of gross 25000 = 66250.
func TestBenefitPctGrossAndEmployerShare(t *testing.T) {
	in := baseInput()
	in.Benefits = []BenefitInput{{Code: "dental", Kind: "deduction", CalcType: "pct_gross", EmployeeBPS: 1000, EmployerBPS: 500}}
	l := mustLine(t, in)
	if l.NetCents != 500000-43467-38250-50000 {
		t.Errorf("pct_gross benefit net: got %d, want %d", l.NetCents, 500000-43467-38250-50000)
	}
	if l.EmployerCents != 66250 {
		t.Errorf("employer share: got %d, want 66250", l.EmployerCents)
	}
}

// Annual cap: 401(k) elective deferral capped at $23,000 for 2024.
// Already paid 2290000c this year; fixed 20000 wants 20000 but only
// 10000 remains under the cap, so only 10000 is taken.
func TestBenefitAnnualCap(t *testing.T) {
	in := baseInput()
	in.Benefits = []BenefitInput{{Code: "401k", Kind: "pretax", CalcType: "fixed", EmployeeCents: 20000, AnnualCapCents: 2300000, PaidToDateCents: 2290000}}
	l := mustLine(t, in)
	if l.PretaxCents != 10000 {
		t.Errorf("capped pretax: got %d, want 10000", l.PretaxCents)
	}
}

// Garnishment priority + protected floor. Disposable = 418283 (base net
// before garnishments). Floor protects 300000. Two orders: priority 1
// wants 100000, priority 2 wants 100000. Room above floor = 118283, so
// order 1 takes 100000, order 2 takes the remaining 18283.
func TestGarnishmentPriorityAndFloor(t *testing.T) {
	in := baseInput()
	in.NetFloorCents = 300000
	in.Garnishments = []GarnInput{
		{Code: "second", Priority: 2, CalcType: "fixed", AmountCents: 100000},
		{Code: "first", Priority: 1, CalcType: "fixed", AmountCents: 100000},
	}
	l := mustLine(t, in)
	if l.GarnishmentCents != 118283 || l.NetCents != 300000 {
		t.Errorf("floor: got garn=%d net=%d, want 118283/300000", l.GarnishmentCents, l.NetCents)
	}
	bd, _ := l.Breakdown.(map[string]any)
	raw, _ := json.Marshal(bd["garnishments"])
	var gs []struct {
		Code       string `json:"code"`
		TakenCents int64  `json:"taken_cents"`
	}
	_ = json.Unmarshal(raw, &gs)
	if len(gs) != 2 || gs[0].Code != "first" || gs[0].TakenCents != 100000 || gs[1].TakenCents != 18283 {
		t.Errorf("priority order: got %s", string(raw))
	}
}

// Garnishment never drives net below zero even with no floor rule:
// fixed 999999 wants more than disposable 418283, so it takes all of it.
func TestGarnishmentNeverNegativeNet(t *testing.T) {
	in := baseInput()
	in.Garnishments = []GarnInput{{Code: "big", Priority: 1, CalcType: "fixed", AmountCents: 999999}}
	l := mustLine(t, in)
	if l.GarnishmentCents != 418283 || l.NetCents != 0 {
		t.Errorf("cap at disposable: got garn=%d net=%d, want 418283/0", l.GarnishmentCents, l.NetCents)
	}
}

// Total cap left: order total cap 150000, already paid 140000, wants
// 50000 per period -> takes only 10000.
func TestGarnishmentTotalCapLeft(t *testing.T) {
	in := baseInput()
	in.Garnishments = []GarnInput{{Code: "irs", Priority: 1, CalcType: "fixed", AmountCents: 50000, TotalCapCents: 150000, PaidToDateCents: 140000}}
	l := mustLine(t, in)
	if l.GarnishmentCents != 10000 {
		t.Errorf("total cap left: got %d, want 10000", l.GarnishmentCents)
	}
}

// Bonus run: base pay zero, only the $5,000 bonus amount. Supplemental
// flat 22% on taxable 500000 = 110000 federal (overrides normal bands).
// FICA on 500000 = 38250. Net = 500000-110000-38250 = 351750.
func TestBonusRunSupplementalTax(t *testing.T) {
	in := baseInput()
	in.RunType = "bonus"
	in.SupplementalBPS = 2200
	in.AdjEarning = 500000
	l := mustLine(t, in)
	if l.GrossCents != 500000 || l.FederalCents != 110000 || l.NetCents != 351750 {
		t.Errorf("bonus: got gross=%d fed=%d net=%d, want 500000/110000/351750", l.GrossCents, l.FederalCents, l.NetCents)
	}
}

// Retro run: $1,000 retro earning adjustment, supplemental 22%.
// Federal = 100000*0.22=22000. FICA=7650. Net=100000-22000-7650=70350.
func TestRetroRunSupplementalTax(t *testing.T) {
	in := baseInput()
	in.RunType = "retro"
	in.SupplementalBPS = 2200
	in.RetroCents = 100000
	l := mustLine(t, in)
	if l.GrossCents != 100000 || l.FederalCents != 22000 || l.NetCents != 70350 {
		t.Errorf("retro: got gross=%d fed=%d net=%d, want 100000/22000/70350", l.GrossCents, l.FederalCents, l.NetCents)
	}
}

// Component % of base: 5% of base 500000 = 25000 earning (overtime stipend
// style). Gross = 525000. Annual taxable 6300000. Band2: 116000+
// (6300000-1460000-1160000)*0.12 = 116000+441600=557600/12=46466.67->46467.
// Wait exact: annual=525000*12=6300000; taxable=6300000-1460000=4840000;
// band2 upper 4715000 exceeded -> band3: 542600+(4840000-4715000)*0.22
// =542600+27500=570100/12=47508.33->47508. FICA: 525000*0.0765=40162.5
// split: SS 525000*0.062=32550, Med 525000*0.0145=7612.5 -> EvalCents
// rounds half-up: 32550+7613=40163? The expression computes
// gross*0.062+gross*0.0145 in float then rounds once: 32550+7612.5=40162.5
// ->40163. Net=525000-47508-40163=437329.
func TestComponentPctBase(t *testing.T) {
	in := baseInput()
	in.Components = []ComponentInput{{Code: "stipend", Kind: "earning", CalcType: "pct_base", PctBPS: 500}}
	l := mustLine(t, in)
	if l.GrossCents != 525000 || l.FederalCents != 47508 || l.FICACents != 40163 || l.NetCents != 437329 {
		t.Errorf("pct_base component: got gross=%d fed=%d fica=%d net=%d, want 525000/47508/40163/437329", l.GrossCents, l.FederalCents, l.FICACents, l.NetCents)
	}
}

// Bank payment files reconcile: totals in the header equal the sum of
// detail lines, for every supported scheme.
func TestPaymentFilesReconcile(t *testing.T) {
	lines := []fileLine{
		{employeeID: "e1", name: "Ada Lovelace", account: "1234", routing: "021", netCents: 418283, ref: "E100"},
		{employeeID: "e2", name: "Alan Turing", account: "9876", routing: "021", netCents: 207364, ref: "E101"},
	}
	total := int64(418283 + 207364)
	for _, scheme := range []string{"ach", "bacs", "sepa"} {
		content, err := renderPaymentFile(scheme, "run-1", lines, total)
		if err != nil {
			t.Fatalf("%s: %v", scheme, err)
		}
		if !strings.Contains(content, "TOTAL=625647") {
			t.Errorf("%s header total wrong:\n%s", scheme, content)
		}
		if !strings.Contains(content, "418283") || !strings.Contains(content, "207364") {
			t.Errorf("%s lines missing:\n%s", scheme, content)
		}
		if !strings.Contains(content, "END\n") {
			t.Errorf("%s missing END trailer", scheme)
		}
		if !VerifyPaymentFileChecksum(content) {
			t.Errorf("%s checksum must verify:\n%s", scheme, content)
		}
	}
	if _, err := renderPaymentFile("wire", "run-1", lines, total); err == nil {
		t.Error("unknown scheme must fail")
	}
}

// Leave accrual: monthly 208 hundredths (2.08 days/month ~ 25 days/year),
// started 2024-01-15, as of 2024-07-20 -> 6 full months = 1248.
// As of 2024-07-10 -> 5 months (day 10 < 15) = 1040.
func TestEarnedThrough(t *testing.T) {
	if got := hr.EarnedThrough("2024-01-15", "2024-07-20", 208, 2500); got != 1248 {
		t.Errorf("accrual 6mo: got %d, want 1248", got)
	}
	if got := hr.EarnedThrough("2024-01-15", "2024-07-10", 208, 2500); got != 1040 {
		t.Errorf("accrual 5mo: got %d, want 1040", got)
	}
	// Cap at max.
	if got := hr.EarnedThrough("2020-01-01", "2024-07-20", 208, 2500); got != 2500 {
		t.Errorf("accrual cap: got %d, want 2500", got)
	}
	// Before start or bad input = 0.
	if got := hr.EarnedThrough("2024-08-01", "2024-07-20", 208, 2500); got != 0 {
		t.Errorf("accrual before start: got %d, want 0", got)
	}
}
