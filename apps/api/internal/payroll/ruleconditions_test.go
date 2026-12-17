package payroll

import (
	"strings"
	"testing"
)

func TestConditionGroups(t *testing.T) {
	attrs := map[string]string{"tax_residency": "nonresident", "age_band": "adult", "work_location": "Banjul"}
	// AND group: both must hold.
	and := Condition{All: []Condition{
		{Attr: "tax_residency", Op: "eq", Value: "nonresident"},
		{Attr: "age_band", Op: "eq", Value: "adult"},
	}}
	if r := EvalCondition(and, attrs); !r.Matched {
		t.Errorf("AND must match: %s", r.Reason)
	}
	andFail := Condition{All: []Condition{
		{Attr: "tax_residency", Op: "eq", Value: "nonresident"},
		{Attr: "age_band", Op: "eq", Value: "minor"},
	}}
	if r := EvalCondition(andFail, attrs); r.Matched {
		t.Error("AND with a false leg must not match")
	}
	// OR group: one leg enough.
	or := Condition{Any: []Condition{
		{Attr: "work_location", Op: "eq", Value: "Serrekunda"},
		{Attr: "age_band", Op: "eq", Value: "adult"},
	}}
	if r := EvalCondition(or, attrs); !r.Matched {
		t.Errorf("OR must match on one leg: %s", r.Reason)
	}
	// NOT.
	not := Condition{Not: &Condition{Attr: "tax_residency", Op: "eq", Value: "resident"}}
	if r := EvalCondition(not, attrs); !r.Matched {
		t.Errorf("NOT resident must match for nonresident: %s", r.Reason)
	}
	// Missing attribute never matches silently.
	miss := Condition{Attr: "disability_band", Op: "eq", Value: "yes"}
	r := EvalCondition(miss, attrs)
	if r.Matched || !strings.Contains(r.Reason, "missing") {
		t.Errorf("missing attribute: got %+v", r)
	}
	// Nested: (nonresident OR exempt) AND adult.
	nested := Condition{All: []Condition{
		{Any: []Condition{
			{Attr: "tax_residency", Op: "eq", Value: "nonresident"},
			{Attr: "exemption", Op: "exists"},
		}},
		{Attr: "age_band", Op: "eq", Value: "adult"},
	}}
	if r := EvalCondition(nested, attrs); !r.Matched {
		t.Errorf("nested must match: %s", r.Reason)
	}
	// Numeric compare.
	num := Condition{Attr: "age_band", Op: "in", Value: "adult,senior,minor"}
	if r := EvalCondition(num, attrs); !r.Matched {
		t.Errorf("in-list must match: %s", r.Reason)
	}
}

func TestLineExplanation(t *testing.T) {
	attrs := map[string]string{"tax_residency": "resident"}
	cond := &Condition{Attr: "tax_residency", Op: "eq", Value: "nonresident"}
	e := explainLine("ke_paye", "ke/2026", "worker", 8975000, 1930835, "2100", cond, attrs)
	if e.Included {
		t.Error("line with failed condition must be excluded with reason")
	}
	if e.AmountCents != 0 || !strings.Contains(e.Reason, "resident") {
		t.Errorf("excluded line is wrong: %+v", e)
	}
	e2 := explainLine("ke_paye", "ke/2026", "worker", 8975000, 1930835, "2100", nil, nil)
	if !e2.Included || e2.RateBps == 0 {
		t.Errorf("plain line must be included with rate: %+v", e2)
	}
	if e2.PackKey != "ke/2026" || e2.AccountCode != "2100" {
		t.Errorf("explainable fields missing: %+v", e2)
	}
}

func TestPermissionDecisions(t *testing.T) {
	if canApprovePay("manager", "user") != true {
		t.Error("manager user must approve")
	}
	if canApprovePay("manager", "agent") != false {
		t.Error("agent actor must never approve")
	}
	if canApprovePay("member", "user") != false {
		t.Error("member must not approve pay")
	}
	if canPostOrVoidPay("admin", "user") != true {
		t.Error("admin must post")
	}
	if canPostOrVoidPay("admin", "agent") != false {
		t.Error("agent must never post")
	}
	if canPreparePay("member", "user") != true {
		t.Error("member may prepare")
	}
	if canPreparePay("", "agent") != true {
		t.Error("assistant may prepare (approval still blocked)")
	}
	if canSetPayrollSettings("manager") != false {
		t.Error("manager must not set admin payroll settings")
	}
	if canSetPayrollSettings("admin") != true {
		t.Error("admin must set settings")
	}
}

func TestHierarchyGuard(t *testing.T) {
	if err := guardHierarchy(true, true); err == nil {
		t.Error("org policy must not switch off mandatory national law")
	}
	if err := guardHierarchy(true, false); err != nil {
		t.Errorf("keeping mandatory line blocked: %v", err)
	}
	if err := guardHierarchy(false, true); err != nil {
		t.Errorf("switching off a non-mandatory line blocked: %v", err)
	}
}
