package payroll

import (
	"fmt"
	"strings"
)

// ---------- Rule condition groups (10) ----------
// Statutory lines may carry eligibility conditions: AND/OR groups of
// comparisons, nestable. The pack decides treatment; organisations
// cannot override them (hierarchy: national law first). Evaluation
// is pure and total: unknown attribute = condition false, with the
// reason recorded so nothing fails silently.

type Condition struct {
	Attr  string      `json:"attr,omitempty"` // employee attribute key
	Op    string      `json:"op,omitempty"`   // eq|ne|gt|gte|lt|lte|in|exists
	Value string      `json:"value,omitempty"`
	All   []Condition `json:"all,omitempty"` // AND group
	Any   []Condition `json:"any,omitempty"` // OR group
	Not   *Condition  `json:"not,omitempty"`
}

type ConditionResult struct {
	Matched bool
	Reason  string
}

// compareValue is pure. Numbers compare numerically when both sides
// parse; otherwise string compare for eq/ne/in.
func compareValue(op, left, right string) bool {
	lf, lerr := parseCondFloat(left)
	rf, rerr := parseCondFloat(right)
	num := lerr == nil && rerr == nil
	switch op {
	case "eq":
		if num {
			return lf == rf
		}
		return left == right
	case "ne":
		if num {
			return lf != rf
		}
		return left != right
	case "gt":
		return num && lf > rf
	case "gte":
		return num && lf >= rf
	case "lt":
		return num && lf < rf
	case "lte":
		return num && lf <= rf
	case "in":
		for _, p := range strings.Split(right, ",") {
			if strings.TrimSpace(p) == left {
				return true
			}
		}
		return false
	case "exists":
		return left != ""
	}
	return false
}

func parseCondFloat(s string) (float64, error) {
	var f float64
	_, err := fmt.Sscan(s, &f)
	if err != nil {
		return 0, err
	}
	// Reject partial parses like "12abc".
	if strings.TrimSpace(fmt.Sprintf("%v", f)) != strings.TrimSpace(s) && !strings.Contains(s, ".") {
		return 0, fmt.Errorf("not a clean number")
	}
	return f, nil
}

// EvalCondition is pure and depth-limited (DoS guard like rulcalc).
func EvalCondition(c Condition, attrs map[string]string) ConditionResult {
	return evalConditionDepth(c, attrs, 0)
}

func evalConditionDepth(c Condition, attrs map[string]string, depth int) ConditionResult {
	if depth > 8 {
		return ConditionResult{false, "condition nested too deep; treated as not matched"}
	}
	if len(c.All) > 0 {
		for _, sub := range c.All {
			r := evalConditionDepth(sub, attrs, depth+1)
			if !r.Matched {
				return ConditionResult{false, "AND group failed: " + r.Reason}
			}
		}
		return ConditionResult{true, "all AND conditions matched"}
	}
	if len(c.Any) > 0 {
		var last string
		for _, sub := range c.Any {
			r := evalConditionDepth(sub, attrs, depth+1)
			if r.Matched {
				return ConditionResult{true, "OR group matched: " + r.Reason}
			}
			last = r.Reason
		}
		return ConditionResult{false, "OR group failed: " + last}
	}
	if c.Not != nil {
		r := evalConditionDepth(*c.Not, attrs, depth+1)
		return ConditionResult{!r.Matched, "NOT: " + r.Reason}
	}
	if c.Attr == "" {
		return ConditionResult{false, "empty condition; treated as not matched"}
	}
	val, ok := attrs[c.Attr]
	if !ok {
		if c.Op == "exists" {
			return ConditionResult{false, fmt.Sprintf("attribute %s missing", c.Attr)}
		}
		return ConditionResult{false, fmt.Sprintf("attribute %s missing; condition not matched", c.Attr)}
	}
	matched := compareValue(c.Op, val, c.Value)
	return ConditionResult{matched, fmt.Sprintf("%s %s %q is %v", c.Attr, c.Op, val, matched)}
}

// ---------- Explainable calculation detail (20) ----------
// Every statutory line on a payslip breakdown carries: code, pack
// version, base amount, rate or band, threshold, computed amount,
// account, and excluded reason when a condition skipped the line.
// Pure builder, unit-tested. Stored in the breakdown JSON, never
// recomputed for paid runs.

type LineExplanation struct {
	Code           string `json:"code"`
	PackKey        string `json:"pack_key"`
	Side           string `json:"side"`
	BaseCents      int64  `json:"base_cents"`
	RateBps        int64  `json:"rate_bps,omitempty"`
	ThresholdCents int64  `json:"threshold_cents,omitempty"`
	AmountCents    int64  `json:"amount_cents"`
	AccountCode    string `json:"account_code,omitempty"`
	Included       bool   `json:"included"`
	Reason         string `json:"reason,omitempty"`
}

func explainLine(code, packKey, side string, base, amount int64, account string, cond *Condition, attrs map[string]string) LineExplanation {
	e := LineExplanation{Code: code, PackKey: packKey, Side: side, BaseCents: base, AmountCents: amount, AccountCode: account, Included: true}
	if cond != nil {
		r := EvalCondition(*cond, attrs)
		e.Reason = r.Reason
		if !r.Matched {
			e.Included = false
			e.AmountCents = 0
		}
	}
	if base > 0 && amount > 0 {
		e.RateBps = amount * 10000 / base
	}
	return e
}

// ---------- Permission decisions (14, 22) ----------
// Pure role checks mirroring the route guards, so approval tests
// run without HTTP. Rules: admin > manager > member. Approve,
// post, void, correct need manager+. The assistant (agent actor)
// may prepare and calculate, never approve, post, or void.

func roleRank(role string) int {
	switch strings.ToLower(role) {
	case "admin":
		return 3
	case "manager":
		return 2
	case "member", "employee", "user":
		return 1
	}
	return 0
}

func canApprovePay(role, actorType string) bool {
	if actorType == "agent" {
		return false
	}
	return roleRank(role) >= 2
}

func canPostOrVoidPay(role, actorType string) bool {
	if actorType == "agent" {
		return false
	}
	return roleRank(role) >= 2
}

func canPreparePay(role, actorType string) bool {
	// Preparing is open to any signed-in member and to the assistant
	// (the judge card shows totals before consequential actions).
	if actorType == "agent" {
		return true
	}
	return roleRank(role) >= 1
}

func canSetPayrollSettings(role string) bool {
	return roleRank(role) >= 3
}

// ---------- Hierarchy guard (10) ----------
// Organisation policy and individual agreements sit below national
// law. A lower layer may never switch off a mandatory national
// line. Pure check used when merging pack lines with tenant policy.

func guardHierarchy(packMandatory bool, orgWantsOff bool) error {
	if packMandatory && orgWantsOff {
		return fmt.Errorf("national law is mandatory here. Organisation policy cannot switch it off.")
	}
	return nil
}
