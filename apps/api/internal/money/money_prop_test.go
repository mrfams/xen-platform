package money

import (
	"testing"
	"testing/quick"
)

func TestPropertyPercentFullRate(t *testing.T) {
	f := func(amount int64) bool {
		if amount <= 0 || amount > 1<<40 {
			return true
		}
		return Percent(Cents(amount), 10000) == Cents(amount)
	}
	if err := quick.Check(f, nil); err != nil {
		t.Fatal(err)
	}
}

func TestPropertyPercentZeroRate(t *testing.T) {
	f := func(amount int64, bps int64) bool {
		if bps != 0 {
			return true
		}
		return Percent(Cents(amount), bps) == 0
	}
	if err := quick.Check(f, nil); err != nil {
		t.Fatal(err)
	}
}

func TestPropertyProrateFullPeriod(t *testing.T) {
	f := func(amount int64, days int) bool {
		if amount <= 0 || days <= 0 || amount > 1<<40 {
			return true
		}
		return Prorate(Cents(amount), days, days) == Cents(amount)
	}
	if err := quick.Check(f, nil); err != nil {
		t.Fatal(err)
	}
}

func TestPropertyProrateZeroDays(t *testing.T) {
	f := func(amount int64, period int) bool {
		if period <= 0 {
			return true
		}
		return Prorate(Cents(amount), 0, period) == 0
	}
	if err := quick.Check(f, nil); err != nil {
		t.Fatal(err)
	}
}

func TestPropertyCapAt(t *testing.T) {
	f := func(amount, cap int64) bool {
		if cap <= 0 {
			return CapAt(Cents(amount), Cents(cap)) == Cents(amount)
		}
		got := CapAt(Cents(amount), Cents(cap))
		if got > Cents(cap) {
			return false
		}
		if amount <= cap && got != Cents(amount) {
			return false
		}
		return true
	}
	if err := quick.Check(f, nil); err != nil {
		t.Fatal(err)
	}
}

func TestPropertyHourlyToPeriodIdentity(t *testing.T) {
	f := func(hourly int64) bool {
		if hourly <= 0 || hourly > 1<<40 {
			return true
		}
		return HourlyToPeriod(Cents(hourly), 100) == Cents(hourly)
	}
	if err := quick.Check(f, nil); err != nil {
		t.Fatal(err)
	}
}

func TestPropertyBracketTaxMonotonic(t *testing.T) {
	bands := []TaxBand{
		{UpToCents: 100000, RateBPS: 1000},
		{UpToCents: 300000, RateBPS: 2000},
		{UpToCents: -1, RateBPS: 3000},
	}
	f := func(a, b int64) bool {
		if a < 0 || b < 0 || a > 1<<40 || b > 1<<40 {
			return true
		}
		if a > b {
			a, b = b, a
		}
		return BracketTax(Cents(a), bands) <= BracketTax(Cents(b), bands)
	}
	if err := quick.Check(f, nil); err != nil {
		t.Fatal(err)
	}
}
