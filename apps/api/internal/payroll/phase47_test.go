package payroll

import (
	"strings"
	"testing"
)

// ---------- Phase 4: frequencies, run types, calendar ----------

func TestFrequencyValidation(t *testing.T) {
	for _, f := range []string{"daily", "weekly", "biweekly", "semimonthly", "monthly"} {
		if err := validFrequency(f, 0); err != nil {
			t.Errorf("%s must be valid: %v", f, err)
		}
	}
	if err := validFrequency("custom", 0); err == nil {
		t.Error("custom without days must fail")
	}
	if err := validFrequency("custom", 32); err == nil {
		t.Error("custom 32 days must fail")
	}
	if err := validFrequency("custom", 10); err != nil {
		t.Errorf("custom 10 must pass: %v", err)
	}
	if err := validFrequency("yearly", 0); err == nil {
		t.Error("yearly must fail")
	}
}

func TestDailyAndCustomPeriods(t *testing.T) {
	s, e := PeriodForDateDays("daily", "2024-01-01", "2024-03-15", 0)
	if s != "2024-03-15" || e != "2024-03-15" {
		t.Errorf("daily: got %s..%s", s, e)
	}
	// 10-day blocks anchored 2024-01-01: 2024-03-15 is day 74 after anchor;
	// block start = anchor + 70 days = 2024-03-11, end 2024-03-20.
	s, e = PeriodForDateDays("custom", "2024-01-01", "2024-03-15", 10)
	if s != "2024-03-11" || e != "2024-03-20" {
		t.Errorf("custom10: got %s..%s, want 2024-03-11..2024-03-20", s, e)
	}
	// Before the anchor also works (negative offsets use mod).
	s, e = PeriodForDateDays("custom", "2024-01-11", "2024-01-05", 10)
	if s != "2024-01-01" || e != "2024-01-10" {
		t.Errorf("custom before anchor: got %s..%s", s, e)
	}
}

func TestRunTypeSet(t *testing.T) {
	for _, rt := range []string{"regular", "off_cycle", "bonus", "retro", "advance", "supplement", "correction", "final_settlement"} {
		if !validRunType(rt) {
			t.Errorf("%s must be a valid run type", rt)
		}
	}
	for _, rt := range []string{"", "weekly", "payroll", "final"} {
		if validRunType(rt) {
			t.Errorf("%q must not be a valid run type", rt)
		}
	}
}

func TestCalendarDates(t *testing.T) {
	// Monthly anchored on the 1st; period containing 2024-03-15 ends
	// 2024-03-31. Cut-off 3 days before period end = 2024-03-28.
	// Approval 2 days before pay date (2024-03-31) = 2024-03-29.
	cutoff, approval, pay := calendarDates("monthly", "2024-01-01", 0, 3, 2, "2024-03-15")
	if cutoff != "2024-03-28" || approval != "2024-03-29" || pay != "2024-03-31" {
		t.Errorf("calendar: got cutoff=%s approval=%s pay=%s", cutoff, approval, pay)
	}
	// Weekly anchored Monday 2024-01-01; 2024-03-15 (Fri) period ends
	// Sunday 2024-03-17. Cut-off 0 = period end itself.
	cutoff, _, pay = calendarDates("weekly", "2024-01-01", 0, 0, 1, "2024-03-15")
	if pay != "2024-03-17" || cutoff != "2024-03-17" {
		t.Errorf("weekly calendar: got cutoff=%s pay=%s", cutoff, pay)
	}
	if err := validateCalendarInput(CalendarInput{CutoffDays: -1}); err == nil {
		t.Error("negative cut-off must fail")
	}
	if err := validateCalendarInput(CalendarInput{ApprovalDays: 29}); err == nil {
		t.Error("approval days over 28 must fail")
	}
}

// ---------- Phase 5: payment file, failures, reconciliation ----------

func TestMobilePaymentFileReconciles(t *testing.T) {
	lines := []fileLine{
		{employeeID: "e1", name: "Ada Lovelace", phone: "+2207000001", netCents: 418283, ref: "E100"},
		{employeeID: "e2", name: "Alan Turing", phone: "+2207000002", netCents: 207364, ref: "E101"},
	}
	total := int64(418283 + 207364)
	content, err := renderPaymentFile("mobile", "run-1", lines, total)
	if err != nil {
		t.Fatalf("mobile render: %v", err)
	}
	if !strings.Contains(content, "MOBILE-PAYROLL run-1 LINES=2 TOTAL=625647") {
		t.Errorf("mobile header wrong:\n%s", content)
	}
	if !strings.Contains(content, "MOBILE|+2207000001|418283|E100|Ada Lovelace") {
		t.Errorf("mobile line 1 wrong:\n%s", content)
	}
	if !strings.Contains(content, "END\n") {
		t.Error("mobile missing END trailer")
	}
	if !VerifyPaymentFileChecksum(content) {
		t.Error("mobile checksum must verify")
	}
}

func TestPaymentFailureReasons(t *testing.T) {
	ok := fileLine{account: "1234", phone: "+2201", ref: "E1", netCents: 100}
	if r := paymentFailureReason("ach", ok); r != "" {
		t.Errorf("payable ach line flagged: %s", r)
	}
	if r := paymentFailureReason("mobile", ok); r != "" {
		t.Errorf("payable mobile line flagged: %s", r)
	}
	cases := []struct {
		scheme string
		line   fileLine
		want   string
	}{
		{"ach", fileLine{account: "", netCents: 100}, "no bank account"},
		{"ach", fileLine{account: "12", netCents: 0}, "zero"},
		{"ach", fileLine{account: "12", netCents: -50}, "negative"},
		{"mobile", fileLine{phone: "", ref: "E1", netCents: 100}, "no phone"},
		{"mobile", fileLine{phone: "+2201", ref: "", netCents: 100}, "no employee number"},
	}
	for _, c := range cases {
		got := paymentFailureReason(c.scheme, c.line)
		if !strings.Contains(got, c.want) {
			t.Errorf("%s %v: got %q, want substring %q", c.scheme, c.line, got, c.want)
		}
	}
}

func TestReconciliationChecks(t *testing.T) {
	good := recalcInput{gross: 100000, net: 80000, employer: 10000,
		journalDebit: 110000, journalCredit: 110000,
		payment: 79000, failed: 1000, hasJournal: true, hasPayment: true}
	if mm := checkReconciliation(good); len(mm) != 0 {
		t.Errorf("balanced run flagged: %v", mm)
	}
	bad := good
	bad.journalCredit = 109000
	if mm := checkReconciliation(bad); len(mm) == 0 {
		t.Error("unbalanced journal must be flagged")
	}
	bad2 := good
	bad2.payment = 70000
	if mm := checkReconciliation(bad2); len(mm) == 0 {
		t.Error("payment file not covering net must be flagged")
	}
	bad3 := good
	bad3.journalDebit, bad3.journalCredit = 100000, 100000
	if mm := checkReconciliation(bad3); len(mm) == 0 {
		t.Error("journal debits not matching gross+employer must be flagged")
	}
}

func TestJournalBuilderPerLineAccounts(t *testing.T) {
	mapping := map[string]string{
		"wages_expense": "5010", "employer_tax_expense": "5020",
		"wages_payable": "2110", "payroll_tax_payable": "2100",
	}
	// Kenya-style run: gross 10000000 (KES 100,000 in cents), worker
	// lines NSSF 600000, SHIF 275000, Housing 150000, PAYE 1930835;
	// employer NSSF 600000, Housing 150000, NITA 5000. Net pay from the
	// pack vector is 7044165. Employer total = 755000.
	amounts := []StatutoryAmount{
		{Code: "ke_nssf", Side: "worker", AmountCents: 600000, AccountCode: "2130"},
		{Code: "ke_shif", Side: "worker", AmountCents: 275000, AccountCode: "2140"},
		{Code: "ke_housing", Side: "both", AmountCents: 150000, AccountCode: "2150"},
		{Code: "ke_paye", Side: "worker", AmountCents: 1930835, AccountCode: "2100"},
		{Code: "ke_nssf_er", Side: "employer", AmountCents: 600000, AccountCode: "2130"},
		{Code: "ke_nita", Side: "employer", AmountCents: 5000, AccountCode: "2160"},
	}
	lines, err := buildPayrollJournalLines(10000000, 7044165, 755000, amounts, mapping)
	if err != nil {
		t.Fatalf("builder: %v", err)
	}
	var td, tc int64
	byAccount := map[string]int64{}
	for _, l := range lines {
		td += l.DebitCents
		tc += l.CreditCents
		byAccount[l.AccountCode] += l.CreditCents - l.DebitCents
	}
	if td != tc {
		t.Fatalf("journal unbalanced: debits %d credits %d (%v)", td, tc, lines)
	}
	if td != 10000000+755000 {
		t.Errorf("debits = %d, want gross+employer = %d", td, 10000000+755000)
	}
	// NSSF liability carries worker 600000 + employer 600000.
	if byAccount["2130"] != 1200000 {
		t.Errorf("NSSF payable credit: got %d, want 1200000", byAccount["2130"])
	}
	if byAccount["2140"] != 275000 {
		t.Errorf("SHIF payable credit: got %d, want 275000", byAccount["2140"])
	}
	// Housing both-side: worker 150000 + employer 150000.
	if byAccount["2150"] != 300000 {
		t.Errorf("housing payable credit: got %d, want 300000", byAccount["2150"])
	}
	if byAccount["2110"] != 7044165 {
		t.Errorf("wages payable credit: got %d, want net 7044165", byAccount["2110"])
	}
}

func TestJournalBuilderWithoutAmounts(t *testing.T) {
	mapping := map[string]string{
		"wages_expense": "5010", "employer_tax_expense": "5020",
		"wages_payable": "2110", "payroll_tax_payable": "2100",
	}
	lines, err := buildPayrollJournalLines(500000, 418283, 41250, nil, mapping)
	if err != nil {
		t.Fatalf("builder no amounts: %v", err)
	}
	var td, tc int64
	for _, l := range lines {
		td += l.DebitCents
		tc += l.CreditCents
	}
	if td != tc || td != 541250 {
		t.Errorf("legacy journal: debits %d credits %d, want both 541250", td, tc)
	}
}

// ---------- Phase 6: payslip body + PDF ----------

func TestPayslipBodyText(t *testing.T) {
	run := RunView{PeriodStart: "2024-02-01", PeriodEnd: "2024-02-29", PayDate: "2024-03-01"}
	l := LineView{Name: "Ada Lovelace", GrossCents: 500000, PretaxCents: 20000,
		FederalCents: 43467, FICACents: 38250, NetCents: 418283, EmployerCents: 41250}
	bd := map[string]any{
		"tax_group_warning": "residence document expired; resident rate used",
		"statutory_lines": []any{map[string]any{"pack_key": "us/2024", "code": "us_federal"}},
	}
	body := payslipBodyText(run, l, bd)
	for _, want := range []string{"Payslip for Ada Lovelace", "Gross pay: 500000",
		"Income tax: 43467", "Social security and health: 38250", "Net pay: 418283",
		"Employer contributions", "residence document expired; resident rate used",
		"Tax rules version: us/2024"} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q:\n%s", want, body)
		}
	}
	// Deterministic: same inputs, same text.
	if again := payslipBodyText(run, l, bd); again != body {
		t.Error("payslip body must be deterministic")
	}
}

func TestTextPDFWellFormed(t *testing.T) {
	pdf := textPDF("Payslip - Ada (Test)", []string{"Gross pay: 500000", "Net pay: 418283"})
	s := string(pdf)
	if !strings.HasPrefix(s, "%PDF-1.4") {
		t.Error("pdf header missing")
	}
	if !strings.Contains(s, "Gross pay: 500000") || !strings.Contains(s, "Ada \\(Test\\)") {
		t.Error("pdf content or escaping wrong")
	}
	if !strings.HasSuffix(strings.TrimSpace(s), "%%EOF") {
		t.Error("pdf EOF marker missing")
	}
	if !strings.Contains(s, "startxref") || !strings.Contains(s, "trailer") {
		t.Error("pdf xref/trailer missing")
	}
}

// ---------- Phase 4/7: anomaly checks ----------

func TestAnomalyChecks(t *testing.T) {
	lines := []LineView{
		{EmployeeID: "e1", Name: "Ada", GrossCents: 500000, NetCents: 418283},
		{EmployeeID: "e2", Name: "Bob", GrossCents: 500000, NetCents: 200000},  // -52% vs prior
		{EmployeeID: "e3", Name: "Cid", GrossCents: 100000, NetCents: -1000},   // negative
		{EmployeeID: "e1", Name: "Ada", GrossCents: 500000, NetCents: 418283},  // duplicate
		{EmployeeID: "e4", Name: "Dee", GrossCents: 0, NetCents: 0},            // no pay
	}
	prior := map[string]int64{"e1": 418283, "e2": 418283}
	warnings := map[string]string{"e1": "residence document expired; resident rate used"}
	out := checkAnomalies(lines, prior, warnings)
	kinds := map[string]int{}
	for _, a := range out {
		kinds[a.Kind]++
		if a.Detail == "" {
			t.Errorf("anomaly %s has empty detail", a.Kind)
		}
	}
	for _, want := range []string{"pay_change", "negative_net", "duplicate_line", "no_pay", "expired_permit"} {
		if kinds[want] == 0 {
			t.Errorf("missing anomaly kind %s in %v", want, out)
		}
	}
	// e1 unchanged vs prior: no pay_change for e1 lines (only duplicate + warning).
	for _, a := range out {
		if a.Kind == "pay_change" && a.EmployeeID == "e1" {
			t.Errorf("unchanged pay flagged for e1: %v", a)
		}
	}
}

func TestAnomalyCleanRun(t *testing.T) {
	lines := []LineView{{EmployeeID: "e1", Name: "Ada", GrossCents: 500000, NetCents: 418283}}
	prior := map[string]int64{"e1": 418283}
	if out := checkAnomalies(lines, prior, nil); len(out) != 0 {
		t.Errorf("clean run flagged: %v", out)
	}
	// 30% boundary: exactly +30% is not flagged; +31% is.
	lines[0].NetCents = 418283 + 418283*30/100
	if out := checkAnomalies(lines, prior, nil); len(out) != 0 {
		t.Errorf("+30%% must not flag: %v", out)
	}
	lines[0].NetCents = 418283 + 418283*31/100
	if out := checkAnomalies(lines, prior, nil); len(out) == 0 {
		t.Error("+31% must flag")
	}
}
