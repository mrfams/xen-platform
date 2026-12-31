package refdata

import "testing"

func TestCodes(t *testing.T) {
	if !ValidCountry("US") || !ValidCountry("gm") || ValidCountry("ZZ") || ValidCountry("USA") {
		t.Fatal("country validation is wrong")
	}
	if !ValidCurrency("USD") || !ValidCurrency("gmd") || ValidCurrency("ZZD") || ValidCurrency("US") {
		t.Fatal("currency validation is wrong")
	}
	if !ValidTimezone("UTC") || !ValidTimezone("Africa/Banjul") || ValidTimezone("Mars/Olympus") {
		t.Fatal("time zone validation is wrong")
	}
	if DefaultCurrency("GB") != "GBP" || DefaultCurrency("GM") != "GMD" {
		t.Fatal("default currency is wrong")
	}
	if len(Countries) < 200 || len(Currencies) < 150 || len(Timezones) < 300 {
		t.Fatalf("reference lists are too small: %d %d %d", len(Countries), len(Currencies), len(Timezones))
	}
	for _, c := range Countries {
		if !ValidCountry(c.Code) {
			t.Fatalf("country list has invalid code %s", c.Code)
		}
	}
	for _, c := range Currencies {
		if !ValidCurrency(c.Code) || c.Name == "" {
			t.Fatalf("currency list has invalid entry %+v", c)
		}
	}
	for _, z := range Timezones {
		if !ValidTimezone(z) {
			t.Fatalf("time zone list has invalid entry %s", z)
		}
	}
}
