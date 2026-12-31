package accounting

import (
	"strings"
	"testing"
)

func TestVATTotals(t *testing.T) {
	rows := []VATRow{
		{TaxCodeCode: "STD", OutputCents: 50000, InputCents: 20000},
		{TaxCodeCode: "ZERO", OutputCents: 0, InputCents: 5000},
	}
	output, input, net := VATTotals(rows)
	if output != 50000 || input != 25000 || net != 25000 {
		t.Fatalf("totals = %d %d %d, want 50000 25000 25000", output, input, net)
	}
	// A refund month: input tax is larger, so net is negative.
	refund := []VATRow{{TaxCodeCode: "STD", OutputCents: 10000, InputCents: 40000}}
	output, input, net = VATTotals(refund)
	if output != 10000 || input != 40000 || net != -30000 {
		t.Fatalf("refund totals = %d %d %d", output, input, net)
	}
	if o, i, n := VATTotals(nil); o != 0 || i != 0 || n != 0 {
		t.Fatal("empty rows must be zero")
	}
}

func TestVATFilingCSVQuotesAndNetLine(t *testing.T) {
	v := VATFilingView{
		From: "2026-01-01", To: "2026-01-31", Status: "filed", Reference: "VAT-2026-01, receipt 7",
		Rows:        []VATRow{{TaxCodeCode: "STD", OutputCents: 50000, InputCents: 20000, NetCents: 30000}},
		OutputCents: 50000, InputCents: 20000, NetCents: 30000,
	}
	csv := VATFilingCSV(v)
	if !strings.Contains(csv, `"VAT-2026-01, receipt 7"`) {
		t.Fatalf("reference with a comma must be quoted: %q", csv)
	}
	if !strings.Contains(csv, "STD,50000,20000,30000") {
		t.Fatalf("row missing: %q", csv)
	}
	if !strings.HasSuffix(csv, "net,50000,20000,30000\n") {
		t.Fatalf("net line missing: %q", csv)
	}
}
