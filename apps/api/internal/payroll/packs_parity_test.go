package payroll

import (
	"encoding/json"
	"testing"

	"xeem/api/internal/pack"
)

func linesOf(t *testing.T, path string) []StatutoryLine {
	t.Helper()
	p, err := pack.LoadPack(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []StatutoryLine
	for _, l := range p.Lines {
		var cond *Condition
		if len(l.Condition) > 0 {
			_ = json.Unmarshal(l.Condition, &cond)
		}
		out = append(out, StatutoryLine{
			Code: l.Code, Expression: l.Expression, Side: l.Side, Base: l.Base,
			Order: l.Order, Cumulative: l.Cumulative, Slot: l.Slot,
			ExemptFlag: l.ExemptFlag, AccountCode: l.AccountCode, PackKey: p.Key,
			TaxGroup: l.TaxGroup, TrailingEmployerShareBPS: l.TrailingEmployerShareBPS,
			BeforeTax: l.BeforeTax, MirrorEmployer: l.MirrorEmployer, Condition: cond,
		})
	}
	return out
}

func monthlySalary(amount int64) CalcInput {
	return CalcInput{
		Kind: "salary", AmountCents: amount * 12, FTEHundredths: 100,
		Freq: "monthly", StartDate: "2024-01-01",
		PeriodStart: "2026-02-01", PeriodEnd: "2026-02-28",
		OvertimeMultiplierX100: 150,
	}
}

// Gambia proof (locked live numbers): gross 500000 -> PAYE 17480, NPF 25000, employer total 75000 (worker NPF 25000 + employer NPF 50000, as the old engine counted), net 457520.
func TestGMPackParity(t *testing.T) {
	in := monthlySalary(500000)
	resLinesGM, _ := FilterLinesByGroup(linesOf(t, "gm/2026"), "resident")
	in.Lines = resLinesGM
	in.FedExpr = "x" // lines path; guard passes
	l := mustLine(t, in)
	if l.FederalCents != 17480 || l.FICACents != 25000 || l.EmployerCents != 75000 || l.NetCents != 457520 {
		t.Errorf("GM 500000: got fed=%d fica=%d emp=%d net=%d, want 17480/25000/75000/457520",
			l.FederalCents, l.FICACents, l.EmployerCents, l.NetCents)
	}
	in2 := monthlySalary(300000)
	in2.Lines = in.Lines
	in2.FedExpr = "x"
	l2 := mustLine(t, in2)
	if l2.FederalCents != 0 || l2.NetCents != 285000 {
		t.Errorf("GM 300000: got fed=%d net=%d, want 0/285000", l2.FederalCents, l2.NetCents)
	}
}

// US locked: $60k monthly gross 500000, federal 43467, FICA 38250, net 418283.
func TestUSPackParity(t *testing.T) {
	in := monthlySalary(500000)
	in.AmountCents = 6000000
	resLinesUS, _ := FilterLinesByGroup(linesOf(t, "us/2024"), "resident")
	in.Lines = resLinesUS
	in.FedExpr = "x"
	l := mustLine(t, in)
	if l.FederalCents != 43467 || l.FICACents != 38250 || l.NetCents != 418283 {
		t.Errorf("US base: got fed=%d fica=%d net=%d, want 43467/38250/418283",
			l.FederalCents, l.FICACents, l.NetCents)
	}
}

// UK locked: period 1, gross 300000 -> fed 39050, fica 22064, net 238886, employer 53004.
func TestUKPackParity(t *testing.T) {
	in := monthlySalary(300000)
	in.AmountCents = 3600000
	in.PeriodStart, in.PeriodEnd = "2024-04-06", "2024-05-05"
	resLinesUK, _ := FilterLinesByGroup(linesOf(t, "gb/2024"), "resident")
	in.Lines = resLinesUK
	in.FedExpr = "x"
	in.CumFed, in.PeriodNo = true, 1
	l := mustLine(t, in)
	if l.FederalCents != 39050 || l.FICACents != 22064 || l.NetCents != 238886 || l.EmployerCents != 53004 {
		t.Errorf("UK: got fed=%d fica=%d net=%d emp=%d, want 39050/22064/238886/53004",
			l.FederalCents, l.FICACents, l.NetCents, l.EmployerCents)
	}
}

// Kenya proof (plan vector): gross KES 100,000 -> NSSF 6,000, SHIF 2,750,
// Housing 1,500 (all before PAYE), taxable 89,750, PAYE 19,308.35 after
// 2,400 relief, net 70,441.65, employer cost 107,550.
func TestKEPackParity(t *testing.T) {
	in := monthlySalary(10000000)
	in.AmountCents = 120000000 // 100,000 x 12 months, annual salary cents = 1,200,000 KES in cents
	in.PeriodStart, in.PeriodEnd = "2026-02-01", "2026-02-28"
	resLinesKE, _ := FilterLinesByGroup(linesOf(t, "ke/2026"), "resident")
	in.Lines = resLinesKE
	in.FedExpr = "x"
	l := mustLine(t, in)
	if l.GrossCents != 10000000 {
		t.Errorf("KE gross: got %d want 10000000", l.GrossCents)
	}
	if l.FederalCents != 1930835 {
		t.Errorf("KE PAYE: got %d want 1930835", l.FederalCents)
	}
	if l.NetCents != 7044165 {
		t.Errorf("KE net: got %d want 7044165", l.NetCents)
	}
	if l.EmployerCents != 755000 {
		t.Errorf("KE employer lines: got %d want 755000 (NSSF 600000 + Housing 150000 + NITA 5000)", l.EmployerCents)
	}
	// taxable check via breakdown
	if bd, ok := l.Breakdown.(map[string]any); ok {
		if tv, ok := bd["taxable_cents"]; ok {
			if tv != int64(8975000) {
				t.Errorf("KE taxable: got %v want 8975000", tv)
			}
		}
	}
}

// Tanzania proof (TRA 2025/2026): gross TZS 2,000,000/mo -> NSSF employee
// 10% before PAYE (200,000), taxable 1,800,000, PAYE 128,000+30%*800,000
// = 368,000, NHIF 3% = 60,000, net 1,372,000, employer NSSF 200,000 +
// WCF 0.5% 10,000. Amounts in cents below (x100).
func TestTZPackParity(t *testing.T) {
	p, err := pack.LoadPack("tz/2026")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Test(); err != nil {
		t.Fatal(err)
	}
	in := monthlySalary(200000000)
	resLines, _ := FilterLinesByGroup(linesOf(t, "tz/2026"), "resident")
	in.Lines = resLines
	in.FedExpr = "x"
	l := mustLine(t, in)
	if l.GrossCents != 200000000 || l.FederalCents != 36800000 || l.StateCents != 6000000 || l.FICACents != 0 || l.EmployerCents != 27000000 || l.NetCents != 137200000 {
		t.Errorf("TZ 2000000: got gross=%d fed=%d state=%d fica=%d emp=%d net=%d, want 200000000/36800000/6000000/0/27000000/137200000",
			l.GrossCents, l.FederalCents, l.StateCents, l.FICACents, l.EmployerCents, l.NetCents)
	}
	if bd, ok := l.Breakdown.(map[string]any); ok {
		if tv, ok := bd["taxable_cents"]; ok && tv != int64(180000000) {
			t.Errorf("TZ taxable: got %v want 180000000", tv)
		}
		if bv, ok := bd["before_tax_cents"]; ok && bv != int64(20000000) {
			t.Errorf("TZ before_tax (NSSF): got %v want 20000000", bv)
		}
	}
	// Nil-band edge: gross TZS 300,000 -> NSSF 30,000 -> taxable exactly
	// 270,000 -> PAYE 0.
	in2 := monthlySalary(30000000)
	in2.Lines = in.Lines
	in2.FedExpr = "x"
	l2 := mustLine(t, in2)
	if l2.FederalCents != 0 || l2.NetCents != 26100000 {
		t.Errorf("TZ 300000: got fed=%d net=%d, want 0/26100000", l2.FederalCents, l2.NetCents)
	}
	inSDL := monthlySalary(200000000)
	inSDL.Lines = in.Lines
	inSDL.FedExpr = "x"
	inSDL.TenantHeadcount = 10
	lSDL := mustLine(t, inSDL)
	if lSDL.EmployerCents != 34000000 {
		t.Errorf("TZ SDL at 10 staff: employer got %d want 34000000", lSDL.EmployerCents)
	}
	// Non-resident: 15% of gross replaces resident PAYE. The filter
	// drops resident lines with the same slot+side (federal|worker).
	// The non-resident line is gross-based, so the before-tax NSSF
	// relief only touches the (removed) resident PAYE base: tax is
	// still exactly 15% of gross. Gross 2,000,000 -> 300,000 tax.
	in3 := monthlySalary(200000000)
	fi3, _ := FilterLinesByGroup(linesOf(t, "tz/2026"), "nonresident")
	in3.Lines = fi3
	in3.FedExpr = "x"
	l3 := mustLine(t, in3)
	if l3.FederalCents != 30000000 {
		t.Errorf("TZ nonresident fed: got %d want 30000000", l3.FederalCents)
	}
}

// Nigeria proof (Tax Act 2025): gross NGN 1,000,000/mo -> pension 8%
// before tax (80,000), annual taxable 11,040,000, annual PAYE
// 330,000+18%*8,040,000 = 1,777,200 -> monthly 148,100, NHF 2.5% = 25,000,
// net 746,900, employer pension 100,000 + NSITF 1% 10,000. Cents (x100).
func TestNGPackParity(t *testing.T) {
	p, err := pack.LoadPack("ng/2026")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Test(); err != nil {
		t.Fatal(err)
	}
	in := monthlySalary(100000000)
	resLinesNG, _ := FilterLinesByGroup(linesOf(t, "ng/2026"), "resident")
	in.Lines = resLinesNG
	in.FedExpr = "x"
	l := mustLine(t, in)
	if l.GrossCents != 100000000 || l.FederalCents != 14810000 || l.StateCents != 2500000 || l.FICACents != 0 || l.EmployerCents != 11000000 || l.NetCents != 74690000 {
		t.Errorf("NG 1000000: got gross=%d fed=%d state=%d fica=%d emp=%d net=%d, want 100000000/14810000/2500000/0/11000000/74690000",
			l.GrossCents, l.FederalCents, l.StateCents, l.FICACents, l.EmployerCents, l.NetCents)
	}
	if bd, ok := l.Breakdown.(map[string]any); ok {
		if tv, ok := bd["taxable_cents"]; ok && tv != int64(92000000) {
			t.Errorf("NG taxable: got %v want 92000000", tv)
		}
		if bv, ok := bd["before_tax_cents"]; ok && bv != int64(8000000) {
			t.Errorf("NG before_tax (pension): got %v want 8000000", bv)
		}
	}
	// Minimum-wage edge: gross NGN 70,000/mo -> pension 5,600 -> annual
	// taxable 772,800 <= 800,000 nil band -> PAYE 0.
	in2 := monthlySalary(7000000)
	in2.Lines = in.Lines
	in2.FedExpr = "x"
	l2 := mustLine(t, in2)
	if l2.FederalCents != 0 || l2.NetCents != 6265000 {
		t.Errorf("NG 70000: got fed=%d net=%d, want 0/6265000", l2.FederalCents, l2.NetCents)
	}
	inITF := monthlySalary(100000000)
	inITF.Lines = in.Lines
	inITF.FedExpr = "x"
	inITF.TenantHeadcount = 25
	lITF := mustLine(t, inITF)
	if lITF.EmployerCents != 12000000 {
		t.Errorf("NG ITF at 25 staff: employer got %d want 12000000", lITF.EmployerCents)
	}
}
