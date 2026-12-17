package payroll

import "testing"

// Eligibility proofs (P3.2/P3.3): permit facts decide the group;
// nationality is never an input. Resident is the default. A named
// group replaces default lines with the same slot+side. Missing
// group lines fall back to resident with a warning. Filtering never
// mutates the installed set (paid amounts cannot change).

func testLines() []StatutoryLine {
	return []StatutoryLine{
		{Code: "res_paye", Side: "worker", Slot: "federal", TaxGroup: "resident"},
		{Code: "nonres_paye", Side: "worker", Slot: "federal", TaxGroup: "nonresident"},
		{Code: "res_nssf", Side: "worker", Slot: "fica", TaxGroup: "resident"},
		{Code: "plain", Side: "employer", Slot: "futa", TaxGroup: ""},
	}
}

func codes(lines []StatutoryLine) map[string]bool {
	m := map[string]bool{}
	for _, l := range lines {
		m[l.Code] = true
	}
	return m
}

func TestResidentDefaultExcludesNonresident(t *testing.T) {
	lines := testLines()
	out, warn := FilterLinesByGroup(lines, "resident")
	if warn != "" {
		t.Errorf("resident warn: got %q want empty", warn)
	}
	c := codes(out)
	if c["nonres_paye"] || !c["res_paye"] || !c["res_nssf"] || !c["plain"] {
		t.Errorf("resident codes wrong: %v", c)
	}
	// original untouched
	if len(lines) != 4 {
		t.Errorf("input mutated: len %d want 4", len(lines))
	}
	// missing group arg also resident
	out2, _ := FilterLinesByGroup(lines, "")
	if len(out2) != 3 {
		t.Errorf("empty group: got %d lines want 3", len(out2))
	}
}

func TestNonresidentReplacesResidentCounterpart(t *testing.T) {
	out, warn := FilterLinesByGroup(testLines(), "nonresident")
	if warn != "" {
		t.Errorf("nonresident warn: got %q want empty", warn)
	}
	c := codes(out)
	if !c["nonres_paye"] || c["res_paye"] {
		t.Errorf("nonresident must replace resident federal: %v", c)
	}
	if !c["res_nssf"] || !c["plain"] {
		t.Errorf("lines without nonresident counterpart stay: %v", c)
	}
}

func TestNonresidentNotInstalledFallsBackWithWarning(t *testing.T) {
	lines := []StatutoryLine{
		{Code: "res_paye", Side: "worker", Slot: "federal", TaxGroup: "resident"},
	}
	out, warn := FilterLinesByGroup(lines, "nonresident")
	if warn == "" {
		t.Error("missing nonresident lines must warn")
	}
	if len(out) != 1 || out[0].Code != "res_paye" {
		t.Errorf("fallback must keep resident: %v", out)
	}
}

func TestTaxGroupForPermitFacts(t *testing.T) {
	if g, w := TaxGroupFor(true, false); g != "nonresident" || w != "" {
		t.Errorf("valid doc: got %q/%q want nonresident/empty", g, w)
	}
	if g, w := TaxGroupFor(false, true); g != "resident" || w == "" {
		t.Errorf("expired doc: got %q/%q want resident+warning", g, w)
	}
	if g, w := TaxGroupFor(false, false); g != "resident" || w != "" {
		t.Errorf("no doc: got %q/%q want resident/empty", g, w)
	}
	// valid beats expired (renewed document on file)
	if g, _ := TaxGroupFor(true, true); g != "nonresident" {
		t.Errorf("valid+expired: got %q want nonresident", g)
	}
}
