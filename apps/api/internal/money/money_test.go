package money

import "testing"

func TestPercentRoundHalfUp(t *testing.T) {
	if got := Percent(10000, 1000); got != 1000 {
		t.Fatalf("10%% of $100: got %d want 1000", got)
	}
	if got := Percent(999, 622); got != 62 { // 6.22% of 9.99 = 62.13 -> 62
		t.Fatalf("got %d want 62", got)
	}
	if got := Percent(-5, 1000); got != 0 {
		t.Fatalf("negative amount: got %d want 0", got)
	}
}

func TestProrate(t *testing.T) {
	if got := Prorate(100000, 15, 30); got != 50000 {
		t.Fatalf("half month: got %d want 50000", got)
	}
	if got := Prorate(100000, 0, 30); got != 0 {
		t.Fatalf("zero days: got %d want 0", got)
	}
	if got := Prorate(100000, 31, 30); got != 100000 {
		t.Fatalf("over period: got %d want 100000", got)
	}
	if got := Prorate(100001, 1, 3); got != 33334 { // 33333.66 rounds up
		t.Fatalf("third: got %d want 33334", got)
	}
}

func TestBracketTax2024Single(t *testing.T) {
	// 2024 US single filer standard deduction is a rule input, not code here.
	// Bands on taxable income (annual cents): 10% to $11,600; 12% to $47,150.
	bands := []TaxBand{
		{UpToCents: 1160000, RateBPS: 1000},
		{UpToCents: 4715000, RateBPS: 1200},
		{UpToCents: 10052500, RateBPS: 2200},
		{UpToCents: -1, RateBPS: 2400},
	}
	// $50,000 gross - $14,600 std deduction = $35,400 taxable.
	// 10%*11,600=1,160 ; 12%*(35,400-11,600=23,800)=2,856 ; total 4,016.00
	if got := BracketTax(3540000, bands); got != 401600 {
		t.Fatalf("got %d want 401600", got)
	}
	if got := BracketTax(0, bands); got != 0 {
		t.Fatalf("zero income: got %d want 0", got)
	}
}

func TestCapAt(t *testing.T) {
	if got := CapAt(20000000, 16800000); got != 16800000 {
		t.Fatalf("got %d want cap", got)
	}
	if got := CapAt(100, 0); got != 100 {
		t.Fatalf("no cap: got %d want 100", got)
	}
}
