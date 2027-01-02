package payroll

import (
	"os"
	"strings"
	"testing"
)

func TestApprovalDecisionRules(t *testing.T) {
	lim := ApprovalLimitsView{LimitCents: 1000000, SecondApprover: true, AgentMaxCents: 500000}
	// Agent can never approve.
	if _, err := approvalDecision(100, lim, "agent", "p1", "a1", ""); err == nil {
		t.Error("agent approval must fail")
	}
	// Preparer cannot approve own run.
	if _, err := approvalDecision(100, lim, "user", "same", "same", ""); err == nil {
		t.Error("preparer self-approval must fail")
	}
	// Under limit: one person is enough.
	need, err := approvalDecision(999999, lim, "user", "prep", "mgr", "")
	if err != nil || need {
		t.Errorf("under limit: need=%v err=%v", need, err)
	}
	// Over limit needs second approver.
	need, err = approvalDecision(1000001, lim, "user", "prep", "mgr", "")
	if err == nil || !need {
		t.Errorf("over limit without second: need=%v err=%v", need, err)
	}
	// Second approver must differ from first and preparer.
	if _, err := approvalDecision(1000001, lim, "user", "prep", "mgr", "mgr"); err == nil {
		t.Error("same second approver must fail")
	}
	if _, err := approvalDecision(1000001, lim, "user", "prep", "mgr", "other"); err != nil {
		t.Errorf("valid second approver rejected: %v", err)
	}
	// Agent prepare bound.
	if !agentPrepareAllowed(500000, lim) {
		t.Error("prepare at bound must pass")
	}
	if agentPrepareAllowed(500001, lim) {
		t.Error("prepare over bound must fail")
	}
	noBound := ApprovalLimitsView{}
	if !agentPrepareAllowed(999999999, noBound) {
		t.Error("no bound = prepare always allowed")
	}
}

func TestFieldEncryptionRoundTrip(t *testing.T) {
	os.Setenv("XEEM_FIELD_KEY", strings.Repeat("ab", 32)) // 64 hex chars = 32 bytes
	defer os.Unsetenv("XEEM_FIELD_KEY")
	sealed, err := sealField("1234567890123456")
	if err != nil {
		t.Fatalf("seal: %v", err)
	}
	if !strings.HasPrefix(sealed, "v1:") {
		t.Errorf("sealed value must carry version prefix, got %q", sealed)
	}
	if strings.Contains(sealed, "1234567890") {
		t.Error("sealed value leaks plaintext")
	}
	open, err := openField(sealed)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if open != "1234567890123456" {
		t.Errorf("round trip mismatch: %q", open)
	}
	// Two seals of same value differ (random nonce) but both open.
	sealed2, _ := sealField("1234567890123456")
	if sealed == sealed2 {
		t.Error("nonce must make seals differ")
	}
	// Tampered value fails, never returns partial plaintext.
	if _, err := openField(sealed[:len(sealed)-2] + "AA"); err == nil {
		t.Error("tampered sealed value must fail")
	}
	// Masking shows last 4 only.
	if m := maskAccount("1234567890"); m != "******7890" {
		t.Errorf("mask wrong: %q", m)
	}
}

func TestTaxExemptGuard(t *testing.T) {
	if err := guardTaxTreatment("transport", false, nil); err != nil {
		t.Errorf("non-exempt component blocked: %v", err)
	}
	if err := guardTaxTreatment("transport", true, nil); err == nil {
		t.Error("self-declared tax-exempt must fail")
	}
	pack := map[string]bool{"gratuity": true}
	if err := guardTaxTreatment("gratuity", true, pack); err != nil {
		t.Errorf("pack-exempt component blocked: %v", err)
	}
	if err := guardTaxTreatment("transport", true, pack); err == nil {
		t.Error("component not in pack exempt list must fail")
	}
}

func TestRetentionPurgeRules(t *testing.T) {
	p := RetentionView{RetentionMonths: 84, LegalHold: false, HasRow: true}
	if retentionAllowsPurge(p, 85) != true {
		t.Error("older than window must allow purge")
	}
	if retentionAllowsPurge(p, 84) != false {
		t.Error("at window edge must not purge yet")
	}
	p.LegalHold = true
	if retentionAllowsPurge(p, 999) != false {
		t.Error("legal hold must block purge")
	}
	if retentionAllowsPurge(RetentionView{}, 999) != false {
		t.Error("no policy row must block purge")
	}
}

func TestAttributeValidation(t *testing.T) {
	ok := AttributeInput{EmployeeID: "e1", Key: "tax_residency", Value: "nonresident", FromDate: "2024-01-01"}
	if _, err := validateAttribute(ok); err != nil {
		t.Errorf("valid attribute rejected: %v", err)
	}
	bad := ok
	bad.Key = "password"
	if _, err := validateAttribute(bad); err == nil {
		t.Error("unknown key must fail")
	}
	custom := ok
	custom.Key = "custom_shift_pattern"
	if _, err := validateAttribute(custom); err != nil {
		t.Errorf("custom_ key must pass: %v", err)
	}
	badTo := ok
	badTo.ToDate = "2023-01-01"
	if _, err := validateAttribute(badTo); err == nil {
		t.Error("to_date before from_date must fail")
	}
}

func TestLeaveMathRules(t *testing.T) {
	// 6 months at 2 days/mo = 12 accrued, balance 0, took 3, cap 5, encashable.
	r := leaveMath(6, 2, 0, 3, 5, true, 10000)
	if r.AccruedDays != 12 || r.CarriedDays != 5 || r.EncashDays != 4 || r.EncashCents != 40000 {
		t.Errorf("leave math wrong: %+v", r)
	}
	// Not encashable: excess just lapses, no money.
	r2 := leaveMath(6, 2, 0, 3, 5, false, 10000)
	if r2.EncashCents != 0 || r2.EncashDays != 0 {
		t.Errorf("non-encashable must pay nothing: %+v", r2)
	}
	// Negative balance floors at zero.
	r3 := leaveMath(1, 1, 0, 10, 5, true, 10000)
	if r3.BalanceDays != 0 {
		t.Errorf("balance must floor at zero: %+v", r3)
	}
	// Default catalog has the standard leave types.
	codes := map[string]bool{}
	for _, lt := range DefaultLeaveCatalog() {
		codes[lt.Code] = true
	}
	for _, want := range []string{"annual", "sick", "maternity", "paternity", "parental", "unpaid", "compassionate", "study", "special"} {
		if !codes[want] {
			t.Errorf("default catalog missing %s", want)
		}
	}
}

func TestExpenseSplitTiesToGross(t *testing.T) {
	amts := []StatutoryAmount{
		{Code: "basic_pay", Side: "worker", AmountCents: 300000},
		{Code: "housing_allowance", Side: "worker", AmountCents: 100000},
		{Code: "performance_bonus", Side: "worker", AmountCents: 50000},
		{Code: "commission", Side: "worker", AmountCents: 25000},
		{Code: "custom_benefit_x", Side: "worker", AmountCents: 25000},
	}
	buckets := splitGrossByExpense(500000, amts)
	var sum int64
	byKey := map[string]int64{}
	for _, b := range buckets {
		sum += b.AmountCents
		byKey[b.AccountKey] = b.AmountCents
	}
	if sum != 500000 {
		t.Errorf("buckets sum %d, want gross 500000 (%v)", sum, buckets)
	}
	if byKey["wages_expense"] != 300000 {
		t.Errorf("salary bucket: got %d", byKey["wages_expense"])
	}
	if byKey["allowance_expense"] != 100000 {
		t.Errorf("allowance bucket: got %d", byKey["allowance_expense"])
	}
	if byKey["bonus_expense"] != 75000 {
		t.Errorf("bonus bucket: got %d", byKey["bonus_expense"])
	}
	// Uncoded gross remainder lands in salary.
	b2 := splitGrossByExpense(600000, amts)
	var s2 int64
	for _, b := range b2 {
		s2 += b.AmountCents
	}
	if s2 != 600000 {
		t.Errorf("remainder split sum %d, want 600000", s2)
	}
}
