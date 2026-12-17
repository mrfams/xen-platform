package payroll

import "testing"

func TestPaymentChecksumRoundTrip(t *testing.T) {
	body := "ACH-PAYROLL r1 LINES=1 TOTAL=100\n22x\nEND\n"
	content := body + paymentChecksumTrailer(body)
	if !VerifyPaymentFileChecksum(content) {
		t.Fatal("checksum must verify")
	}
	tampered := "ACH-PAYROLL r1 LINES=1 TOTAL=999\n22x\nEND\n" + paymentChecksumTrailer(body)
	if VerifyPaymentFileChecksum(tampered) {
		t.Fatal("tampered file must not verify")
	}
	if VerifyPaymentFileChecksum("no checksum here") {
		t.Fatal("missing checksum must not verify")
	}
}

func TestBatchTransitions(t *testing.T) {
	if err := batchTransition("generated", "approved"); err != nil {
		t.Fatal(err)
	}
	if err := batchTransition("generated", "void"); err != nil {
		t.Fatal(err)
	}
	if err := batchTransition("approved", "void"); err != nil {
		t.Fatal(err)
	}
	if err := batchTransition("approved", "generated"); err == nil {
		t.Fatal("approved -> generated must fail")
	}
	if err := batchTransition("void", "approved"); err == nil {
		t.Fatal("void -> approved must fail")
	}
}

func TestFilingReadyReasons(t *testing.T) {
	published := []TaxExportRow{{GrossCents: 500000, FederalCents: 17480, NetCents: 457520}}
	if rs := filingReadyReasons("published", published); len(rs) != 0 {
		t.Fatalf("published gm must be ready: %v", rs)
	}
	draft := filingReadyReasons("draft", published)
	if len(draft) == 0 {
		t.Fatal("draft pack must not be ready")
	}
	empty := filingReadyReasons("published", nil)
	if len(empty) == 0 {
		t.Fatal("empty export must not be ready")
	}
	bad := filingReadyReasons("published", []TaxExportRow{{GrossCents: 100, FederalCents: 500, NetCents: 50}})
	if len(bad) == 0 {
		t.Fatal("tax over gross must not be ready")
	}
	neg := filingReadyReasons("published", []TaxExportRow{{GrossCents: 100, NetCents: -5}})
	found := false
	for _, r := range neg {
		if r == "a pay record has a negative amount; fix the run before filing" {
			found = true
		}
	}
	if !found {
		t.Fatalf("negative reason missing: %v", neg)
	}
}

func TestRenderDocTemplateStrict(t *testing.T) {
	out, err := renderDocTemplate("Dear {{.name}}, welcome.", map[string]string{"name": "Awa"})
	if err != nil || out != "Dear Awa, welcome." {
		t.Fatalf("got %q err %v", out, err)
	}
	if _, err := renderDocTemplate("Dear {{.name}}.", map[string]string{}); err == nil {
		t.Fatal("missing field must fail (strict)")
	}
	if err := validateDocTemplateBody("{{.name"); err == nil {
		t.Fatal("bad syntax must fail at save")
	}
	if err := validateDocTemplateBody("Hello {{.name}}"); err != nil {
		t.Fatal(err)
	}
	if !ValidPackKey("gm/2026") || ValidPackKey("xx/2000") {
		t.Fatal("pack key check broken")
	}
}
