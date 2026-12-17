package payroll

import (
	"testing"

	"flow/api/internal/rulcalc"
)

// P1.2: a brand-new component (location allowance = 10% of base) works
// with zero code change via formula. Base monthly 500000.
func TestNewFormulaComponentWorks(t *testing.T) {
	in := baseInput()
	def := ComponentDef{Code: "location_allowance", Kind: "earning", CalcType: "formula",
		Expression: "base_cents*0.10"}
	if err := ValidateComponentDef(def); err != nil {
		t.Fatal(err)
	}
	c := ComponentInput{Code: "location_allowance", Kind: "earning", CalcType: "formula",
		Expression: def.Expression, Def: &def}
	in.Components = []ComponentInput{c}
	l := mustLine(t, in)
	// gross = 500000 base + 50000 location; taxable = gross
	if l.GrossCents != 550000 {
		t.Errorf("gross: got %d, want 550000", l.GrossCents)
	}
}

// P1.2: a formula that cannot run is rejected before save.
func TestBadFormulaRejected(t *testing.T) {
	def := ComponentDef{Code: "bad", Kind: "earning", CalcType: "formula", Expression: "nosuchvar*2"}
	if err := ValidateComponentDef(def); err == nil {
		t.Error("bad formula must be rejected")
	}
}

// P1.3: dated override wins over package amount.
func TestOverrideWins(t *testing.T) {
	in := baseInput()
	in.Components = []ComponentInput{{Code: "housing_allowance", Kind: "earning", CalcType: "fixed", AmountCents: 10000}}
	in.ComponentOverrides = map[string]int64{"housing_allowance": 25000}
	l := mustLine(t, in)
	if l.GrossCents != 525000 {
		t.Errorf("override gross: got %d, want 525000", l.GrossCents)
	}
}

// Repeatable: two commissions sum (usage-based, same code twice).
func TestRepeatableComponent(t *testing.T) {
	in := baseInput()
	in.Components = []ComponentInput{
		{Code: "commission", Kind: "earning", CalcType: "fixed", AmountCents: 7000},
		{Code: "commission", Kind: "earning", CalcType: "fixed", AmountCents: 3000},
	}
	l := mustLine(t, in)
	if l.GrossCents != 510000 {
		t.Errorf("repeat gross: got %d, want 510000", l.GrossCents)
	}
}

// P1.1 library has the full spec list.
func TestLibraryComplete(t *testing.T) {
	lib := DefaultLibrary()
	want := []string{"basic_pay", "housing_allowance", "transport_allowance", "overtime",
		"commission", "thirteenth_month_pay", "income_tax", "employee_pension",
		"employer_pension", "workers_compensation", "statutory_levy"}
	have := map[string]bool{}
	for _, d := range lib {
		have[d.Code] = true
	}
	for _, w := range want {
		if !have[w] {
			t.Errorf("library missing %s", w)
		}
	}
	if len(lib) < 40 {
		t.Errorf("library too small: %d", len(lib))
	}
}

// Formula with min/max clamp (definition limits).
func TestComponentClamp(t *testing.T) {
	in := baseInput()
	def := ComponentDef{Code: "transport_allowance", Kind: "earning", CalcType: "formula",
		Expression: "base_cents*0.5", MaxCents: 20000}
	c := ComponentInput{Code: "transport_allowance", Kind: "earning", CalcType: "formula",
		Expression: def.Expression, Def: &def}
	in.Components = []ComponentInput{c}
	l := mustLine(t, in)
	if l.GrossCents != 520000 { // clamped to 20000
		t.Errorf("clamped gross: got %d, want 520000", l.GrossCents)
	}
	_ = rulcalc.Input{}
}
