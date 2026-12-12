package money

import "fmt"

// Cents is an amount in minor units. Money is never a float.
type Cents int64

// String formats cents as dollars for display. Display only; never stored.
func (c Cents) String() string {
	sign := ""
	v := int64(c)
	if v < 0 {
		sign = "-"
		v = -v
	}
	return fmt.Sprintf("%s%d.%02d", sign, v/100, v%100)
}

// Percent applies a rate in basis points (1/100 of a percent), rounding
// half-up to the nearest cent. basisPoints: 10000 = 100%.
func Percent(amount Cents, basisPoints int64) Cents {
	if amount <= 0 || basisPoints <= 0 {
		return 0
	}
	n := int64(amount) * basisPoints
	// round half-up: add half the divisor before integer division
	return Cents((n + 5000) / 10000)
}

// TaxBand is one federal band: up to thresholdCents at rateBPS, else next band.
// Amounts above the top band use the top band rate on the excess.
type TaxBand struct {
	UpToCents Cents // exclusive upper bound; -1 means no limit
	RateBPS   int64
}

// BracketTax computes tax on annualCents using marginal bands.
// bands must be sorted ascending by UpToCents, last UpToCents = -1.
func BracketTax(annual Cents, bands []TaxBand) Cents {
	if annual <= 0 || len(bands) == 0 {
		return 0
	}
	var tax Cents
	prev := Cents(0)
	for _, band := range bands {
		if annual <= prev {
			break
		}
		top := annual
		if band.UpToCents >= 0 && band.UpToCents < top {
			top = band.UpToCents
		}
		if top > prev {
			tax += Percent(top-prev, band.RateBPS)
		}
		if band.UpToCents >= 0 {
			prev = band.UpToCents
		}
		if annual <= top {
			break
		}
	}
	return tax
}

// Prorate returns amount * daysWorked / daysInPeriod, rounding half-up.
// Guards: period <= 0 or worked <= 0 => 0. Worked > period => full amount.
func Prorate(amount Cents, daysWorked, daysInPeriod int) Cents {
	if daysInPeriod <= 0 || daysWorked <= 0 || amount <= 0 {
		return 0
	}
	if daysWorked >= daysInPeriod {
		return amount
	}
	n := int64(amount) * int64(daysWorked)
	q := n / int64(daysInPeriod)
	r := n % int64(daysInPeriod)
	if 2*r >= int64(daysInPeriod) {
		q++
	}
	return Cents(q)
}

// HourlyToPeriod converts an hourly rate to a period amount.
// hoursPerPeriod may be fractional; it is given in hundredths to stay exact.
func HourlyToPeriod(hourlyCents Cents, hoursHundredths int64) Cents {
	if hourlyCents <= 0 || hoursHundredths <= 0 {
		return 0
	}
	n := int64(hourlyCents) * hoursHundredths
	q := n / 100
	r := n % 100
	if r >= 50 {
		q++
	}
	return Cents(q)
}

// CapAt returns the smaller of amount and cap. cap <= 0 means no cap.
func CapAt(amount, cap Cents) Cents {
	if cap > 0 && amount > cap {
		return cap
	}
	return amount
}
