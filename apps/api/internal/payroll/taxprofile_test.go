package payroll

import "testing"

// Per-person tax profile: FICA exempt worker pays zero FICA and zero
// employer FICA share, federal unchanged. Base $60k monthly full Feb:
// gross 500000, federal 43467, FICA 38250, FUTA 3000, employer 41250,
// net 418283 (golden numbers). Exempt: FICA 0, employer = FUTA only.
func TestTaxProfileFicaExempt(t *testing.T) {
	in := baseInput()
	in.FicaExempt = true
	l := mustLine(t, in)
	if l.FICACents != 0 || l.FederalCents != 43467 {
		t.Errorf("fica exempt: got fica=%d fed=%d, want fica=0 fed=43467", l.FICACents, l.FederalCents)
	}
	if l.EmployerCents != 3000 {
		t.Errorf("fica exempt employer: got %d, want 3000 (FUTA only)", l.EmployerCents)
	}
	if l.NetCents != 500000-43467 {
		t.Errorf("fica exempt net: got %d, want %d", l.NetCents, 500000-43467)
	}
}

// Per-person federal exemption: federal zero, FICA unchanged.
func TestTaxProfileFedExempt(t *testing.T) {
	in := baseInput()
	in.FedExempt = true
	l := mustLine(t, in)
	if l.FederalCents != 0 || l.FICACents != 38250 {
		t.Errorf("fed exempt: got fed=%d fica=%d, want fed=0 fica=38250", l.FederalCents, l.FICACents)
	}
	if l.NetCents != 500000-38250 {
		t.Errorf("fed exempt net: got %d, want %d", l.NetCents, 500000-38250)
	}
}
