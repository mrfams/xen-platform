package pack

import (
	"testing"

	"flow/api/internal/rulcalc"
)

// TestUS2024RuleExpressions proves the pack expressions run in the
// allow-list evaluator and return the expected cents.
func TestUS2024RuleExpressions(t *testing.T) {
	p := DefaultUS2024()
	cases := []struct {
		name string
		expr string
		test []rulcalc.TestCase
	}{
		{"federal", p.Federal.Expression, []rulcalc.TestCase{
			{Input: rulcalc.Input{"annual_gross_cents": 5000000, "pay_periods": 12}, Expected: 33467},
			{Input: rulcalc.Input{"annual_gross_cents": 600000, "pay_periods": 12}, Expected: 0},
			{Input: rulcalc.Input{"annual_gross_cents": 50000000, "pay_periods": 12}, Expected: 1185790},
			{Input: rulcalc.Input{"annual_gross_cents": 6000000, "pay_periods": 12}, Expected: 43467},
		}},
		{"fica", p.FICA.Expression, []rulcalc.TestCase{
			{Input: rulcalc.Input{"gross_cents": 1000000, "ytd_before_cents": 0}, Expected: 76500},
			{Input: rulcalc.Input{"gross_cents": 100000, "ytd_before_cents": 16800000}, Expected: 5170},
			{Input: rulcalc.Input{"gross_cents": 100000, "ytd_before_cents": 17000000}, Expected: 1450},
		}},
		{"futa", p.FUTA.Expression, []rulcalc.TestCase{
			{Input: rulcalc.Input{"gross_cents": 1000000, "ytd_before_cents": 0}, Expected: 4200},
			{Input: rulcalc.Input{"gross_cents": 100000, "ytd_before_cents": 690000}, Expected: 60},
			{Input: rulcalc.Input{"gross_cents": 100000, "ytd_before_cents": 700000}, Expected: 0},
		}},
	}
	for _, c := range cases {
		if err := rulcalc.RunTests(c.expr, c.test); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
	}
}
