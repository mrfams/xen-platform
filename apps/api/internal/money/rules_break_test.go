package money

import "testing"

// These tests are written to fail when a rule is broken on purpose (a
// "mutation"): floor instead of half-up rounding, a dropped tax band, an
// ignored cap, or a swapped prorate ratio. Each case is chosen so the broken
// rule gives a different cent amount.

func TestPercentHalfUpNotFloor(t *testing.T) {
	cases := []struct {
		amount Cents
		bps    int64
		want   Cents
	}{
		{Cents(1), 5000, 1},    // 0.5 cent rounds up; floor gives 0
		{Cents(3), 5000, 2},    // 1.5 cents rounds up; floor gives 1
		{Cents(1), 4999, 0},    // 0.4999 rounds down
		{Cents(100), 1250, 13}, // 12.5 rounds up
	}
	for _, c := range cases {
		if got := Percent(c.amount, c.bps); got != c.want {
			t.Errorf("Percent(%d, %d) = %d, want %d", c.amount, c.bps, got, c.want)
		}
	}
}

func TestPercentNoTaxOnZeroOrNegative(t *testing.T) {
	if got := Percent(0, 2000); got != 0 {
		t.Errorf("zero amount taxed: %d", got)
	}
	if got := Percent(-100, 2000); got != 0 {
		t.Errorf("negative amount taxed: %d", got)
	}
	if got := Percent(100, 0); got != 0 {
		t.Errorf("zero rate produced tax: %d", got)
	}
}

func TestBracketTaxEachBandApplies(t *testing.T) {
	bands := []TaxBand{
		{UpToCents: 100000, RateBPS: 1000},
		{UpToCents: 300000, RateBPS: 2000},
		{UpToCents: -1, RateBPS: 3000},
	}
	cases := []struct {
		annual Cents
		want   Cents
	}{
		{Cents(100000), 10000}, // first band only
		{Cents(300000), 50000}, // 10k + 40k
		{Cents(400000), 80000}, // 10k + 40k + 30k top band
		{Cents(0), 0},
		{Cents(-5), 0},
	}
	for _, c := range cases {
		if got := BracketTax(c.annual, bands); got != c.want {
			t.Errorf("BracketTax(%d) = %d, want %d", c.annual, got, c.want)
		}
	}
	// A dropped band must be visible: with the middle band removed the same
	// annual amount pays less tax.
	broken := []TaxBand{bands[0], bands[2]}
	if BracketTax(Cents(300000), broken) == BracketTax(Cents(300000), bands) {
		t.Error("removing a tax band did not change the tax; the test can not catch a broken table")
	}
}

func TestBracketTaxMonotonicAndCapped(t *testing.T) {
	bands := []TaxBand{
		{UpToCents: 100000, RateBPS: 1000},
		{UpToCents: -1, RateBPS: 3000},
	}
	prev := Cents(-1)
	for a := Cents(0); a <= 2000000; a += 5000 {
		tax := BracketTax(a, bands)
		if tax < prev {
			t.Fatalf("tax fell when income rose: %d -> %d at %d", prev, tax, a)
		}
		if tax > a {
			t.Fatalf("tax %d exceeds income %d", tax, a)
		}
		prev = tax
	}
}

func TestProrateHalfUpAndGuards(t *testing.T) {
	cases := []struct {
		amount Cents
		worked int
		period int
		want   Cents
	}{
		{Cents(1000), 1, 3, 333},  // 333.33 down
		{Cents(1000), 2, 3, 667},  // 666.67 up
		{Cents(1), 1, 3, 0},       // 0.33 down
		{Cents(1), 2, 3, 1},       // 0.67 up
		{Cents(1000), 3, 3, 1000}, // full period
		{Cents(1000), 4, 3, 1000}, // over full period stays full
		{Cents(1000), 0, 3, 0},    // no days, no pay
		{Cents(1000), 1, 0, 0},    // bad period, no pay
	}
	for _, c := range cases {
		if got := Prorate(c.amount, c.worked, c.period); got != c.want {
			t.Errorf("Prorate(%d, %d, %d) = %d, want %d", c.amount, c.worked, c.period, got, c.want)
		}
	}
}

func TestCapAtNeverPaysAboveCap(t *testing.T) {
	cases := []struct {
		amount Cents
		cap    Cents
		want   Cents
	}{
		{Cents(500), 0, 500},   // no cap set
		{Cents(500), 800, 500}, // under cap
		{Cents(900), 800, 800}, // over cap
		{Cents(800), 800, 800}, // at cap
		{Cents(0), 800, 0},
	}
	for _, c := range cases {
		if got := CapAt(c.amount, c.cap); got != c.want {
			t.Errorf("CapAt(%d, %d) = %d, want %d", c.amount, c.cap, got, c.want)
		}
	}
}

func TestHourlyToPeriodRounding(t *testing.T) {
	cases := []struct {
		hourly Cents
		hours  int64
		want   Cents
	}{
		{Cents(1234), 100, 1234}, // 1.00 hour
		{Cents(1234), 50, 617},   // half hour: exactly 617
		{Cents(1234), 25, 309},   // quarter hour; 308.5 rounds up
		{Cents(1234), 0, 0},
	}
	for _, c := range cases {
		if got := HourlyToPeriod(c.hourly, c.hours); got != c.want {
			t.Errorf("HourlyToPeriod(%d, %d) = %d, want %d", c.hourly, c.hours, got, c.want)
		}
	}
}
