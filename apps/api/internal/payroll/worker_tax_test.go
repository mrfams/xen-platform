package payroll

import "testing"

// Worker tax profile: extra withholding adds to federal tax for one worker.
func TestExtraWithholding(t *testing.T) {
	base, err := calcLine(baseInput())
	if err != nil {
		t.Fatal(err)
	}
	in := baseInput()
	in.ExtraWithholdingCents = 10000
	line, err := calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	if line.FederalCents != base.FederalCents+10000 {
		t.Fatalf("federal = %d, want %d", line.FederalCents, base.FederalCents+10000)
	}
	if line.NetCents != base.NetCents-10000 {
		t.Fatalf("net = %d, want %d", line.NetCents, base.NetCents-10000)
	}
	// An exempt worker keeps zero federal tax even with extra withholding set.
	ex := baseInput()
	ex.FedExempt = true
	ex.ExtraWithholdingCents = 10000
	line, err = calcLine(ex)
	if err != nil {
		t.Fatal(err)
	}
	if line.FederalCents != 0 {
		t.Fatalf("exempt federal = %d, want 0", line.FederalCents)
	}
}

// Guaranteed net tops up take-home as non-taxable pay; tax does not change.
func TestGuaranteedNetTopUp(t *testing.T) {
	base, err := calcLine(baseInput())
	if err != nil {
		t.Fatal(err)
	}
	if base.NetCents >= 450000 {
		t.Fatalf("test needs base net under the floor, got %d", base.NetCents)
	}
	in := baseInput()
	in.GuaranteedNetCents = 450000
	line, err := calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	if line.NetCents != 450000 {
		t.Fatalf("net = %d, want 450000", line.NetCents)
	}
	topup := int64(450000) - base.NetCents
	if line.GrossCents != base.GrossCents+topup {
		t.Fatalf("gross = %d, want %d", line.GrossCents, base.GrossCents+topup)
	}
	if line.FederalCents != base.FederalCents || line.FICACents != base.FICACents {
		t.Fatalf("tax changed by top-up: fed %d/%d fica %d/%d", line.FederalCents, base.FederalCents, line.FICACents, base.FICACents)
	}
	if bd := breakdownMap(t, line); bd["guaranteed_net_topup_cents"] != float64(topup) {
		t.Fatalf("breakdown topup = %v, want %d", bd["guaranteed_net_topup_cents"], topup)
	}
	// A floor below the current net changes nothing.
	low := baseInput()
	low.GuaranteedNetCents = 1000
	line, err = calcLine(low)
	if err != nil {
		t.Fatal(err)
	}
	if line.NetCents != base.NetCents || line.GrossCents != base.GrossCents {
		t.Fatalf("low floor changed pay: net %d/%d gross %d/%d", line.NetCents, base.NetCents, line.GrossCents, base.GrossCents)
	}
}

// Filing status and allowances are available to rule expressions.
func TestTaxProfileRuleVariables(t *testing.T) {
	in := baseInput()
	in.Allowances = 3
	in.FilingStatus = "married_joint"
	in.FedExpr = "federal_allowances * 1000 + filing_status_married * 500"
	line, err := calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	if line.FederalCents != 3500 {
		t.Fatalf("federal = %d, want 3500", line.FederalCents)
	}
	in.FilingStatus = "head"
	line, err = calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	if line.FederalCents != 3000 {
		t.Fatalf("head filing federal = %d, want 3000", line.FederalCents)
	}
}
