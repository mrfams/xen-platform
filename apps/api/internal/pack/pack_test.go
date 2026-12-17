package pack

import (
	"testing"

	"flow/api/internal/rulcalc"
)

func lineExpr(t *testing.T, path, code string) string {
	t.Helper()
	p, err := LoadPack(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range p.Lines {
		if l.Code == code {
			return l.Expression
		}
	}
	t.Fatalf("line %s not in %s", code, path)
	return ""
}

// TestUS2024RuleExpressions proves the JSON pack expressions run in the
// allow-list evaluator and return the expected cents.
func TestUS2024RuleExpressions(t *testing.T) {
	cases := []struct {
		name string
		expr string
		test []rulcalc.TestCase
	}{
		{"federal", lineExpr(t, "us/2024", "us_federal_tax"), []rulcalc.TestCase{
			{Input: rulcalc.Input{"annual_gross_cents": 5000000, "pay_periods": 12}, Expected: 33467},
			{Input: rulcalc.Input{"annual_gross_cents": 600000, "pay_periods": 12}, Expected: 0},
			{Input: rulcalc.Input{"annual_gross_cents": 50000000, "pay_periods": 12}, Expected: 1185790},
			{Input: rulcalc.Input{"annual_gross_cents": 6000000, "pay_periods": 12}, Expected: 43467},
		}},
		{"fica", lineExpr(t, "us/2024", "us_fica"), []rulcalc.TestCase{
			{Input: rulcalc.Input{"gross_cents": 1000000, "ytd_before_cents": 0}, Expected: 76500},
			{Input: rulcalc.Input{"gross_cents": 100000, "ytd_before_cents": 16800000}, Expected: 5170},
			{Input: rulcalc.Input{"gross_cents": 100000, "ytd_before_cents": 17000000}, Expected: 1450},
		}},
		{"futa", lineExpr(t, "us/2024", "us_futa"), []rulcalc.TestCase{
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

// TestUK2024RuleExpressions proves the JSON UK pack expressions run in
// the allow-list evaluator: cumulative PAYE, per-period NIC.
func TestUK2024RuleExpressions(t *testing.T) {
	cases := []struct {
		name string
		expr string
		test []rulcalc.TestCase
	}{
		{"uk_paye", lineExpr(t, "gb/2024", "uk_paye"), []rulcalc.TestCase{
			{Input: rulcalc.Input{"tytd_after_cents": 300000, "period_number": 1}, Expected: 39050},
			{Input: rulcalc.Input{"tytd_after_cents": 1000000, "period_number": 12}, Expected: 0},
			{Input: rulcalc.Input{"tytd_after_cents": 1500000, "period_number": 6}, Expected: 174300},
			{Input: rulcalc.Input{"tytd_after_cents": 12000000, "period_number": 12}, Expected: 3543200},
		}},
		{"uk_employee_nic", lineExpr(t, "gb/2024", "uk_employee_nic"), []rulcalc.TestCase{
			{Input: rulcalc.Input{"gross_cents": 300000}, Expected: 22064},
			{Input: rulcalc.Input{"gross_cents": 500000}, Expected: 33198},
			{Input: rulcalc.Input{"gross_cents": 20000}, Expected: 0},
		}},
		{"uk_employer_nic", lineExpr(t, "gb/2024", "uk_employer_nic"), []rulcalc.TestCase{
			{Input: rulcalc.Input{"gross_cents": 300000}, Expected: 30940},
			{Input: rulcalc.Input{"gross_cents": 75000}, Expected: 0},
			{Input: rulcalc.Input{"gross_cents": 500000}, Expected: 58540},
		}},
	}
	for _, c := range cases {
		if err := rulcalc.RunTests(c.expr, c.test); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
	}
}
