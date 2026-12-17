package payroll

import (
	"encoding/json"
	"strings"
	"testing"
)

// breakdownMap round-trips a line breakdown through JSON, the same
// shape reads from stored pay_run_lines.breakdown.
func breakdownMap(t *testing.T, line LineView) map[string]any {
	t.Helper()
	b, err := json.Marshal(line.Breakdown)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestCalcLineComponentLinesAndYTD(t *testing.T) {
	in := baseInput()
	in.YTDGrossBeforeCents = 1000000
	in.YTDTaxBeforeCents = 100000
	in.YTDNetBeforeCents = 800000
	in.Components = []ComponentInput{
		{Code: "housing_allowance", Kind: "earning", CalcType: "fixed", AmountCents: 100000},
	}
	line, err := calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	if line.GrossCents != 600000 {
		t.Errorf("gross with component: got %d, want 600000", line.GrossCents)
	}
	bd := breakdownMap(t, line)
	cl, ok := bd["component_lines"].([]any)
	if !ok || len(cl) != 1 {
		t.Fatalf("component_lines missing or wrong shape: %v", bd["component_lines"])
	}
	entry, ok := cl[0].(map[string]any)
	if !ok {
		t.Fatalf("component_lines entry shape: %T", cl[0])
	}
	if entry["code"] != "housing_allowance" || entry["amount_cents"] != float64(100000) || entry["side"] != "worker" {
		t.Errorf("component entry: got %v, want housing_allowance/100000/worker", entry)
	}
	if got := bd["ytd_gross_cents"]; got != float64(1600000) {
		t.Errorf("ytd_gross_cents: got %v, want 1600000", got)
	}
	wantTax := float64(100000 + line.FederalCents + line.StateCents + line.FICACents)
	if got := bd["ytd_tax_cents"]; got != wantTax {
		t.Errorf("ytd_tax_cents: got %v, want %v", got, wantTax)
	}
	wantNet := float64(800000 + line.NetCents)
	if got := bd["ytd_net_cents"]; got != wantNet {
		t.Errorf("ytd_net_cents: got %v, want %v", got, wantNet)
	}
}

func TestCalcLineConditionGate(t *testing.T) {
	in := baseInput()
	fed := in.FedExpr
	in.Lines = []StatutoryLine{{
		Code: "federal", Expression: fed, Side: "worker", Slot: "federal",
		Condition: &Condition{Attr: "resident", Op: "eq", Value: "yes"},
	}}
	// Condition not matched: the line is zero and the explanation
	// says why. Nothing is charged silently.
	in.Attributes = map[string]string{"resident": "no"}
	line, err := calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	if line.FederalCents != 0 {
		t.Errorf("condition not matched must charge 0 federal, got %d", line.FederalCents)
	}
	bd := breakdownMap(t, line)
	expls, _ := bd["line_explanations"].([]any)
	found := false
	for _, e := range expls {
		em, _ := e.(map[string]any)
		if em["code"] == "federal" {
			found = true
			if em["included"] != false {
				t.Errorf("explanation must mark skipped line included=false: %v", em)
			}
		}
	}
	if !found {
		t.Error("line_explanations must contain the skipped federal line")
	}
	// Condition matched: same numbers as the unconditional input.
	in.Attributes = map[string]string{"resident": "yes"}
	line2, err := calcLine(in)
	if err != nil {
		t.Fatal(err)
	}
	if line2.FederalCents != 43467 {
		t.Errorf("condition matched federal: got %d, want 43467", line2.FederalCents)
	}
}

func TestJournalBuilderCompBuckets(t *testing.T) {
	mapping := map[string]string{
		"wages_expense": "5010", "allowance_expense": "5015", "bonus_expense": "5016",
		"employer_tax_expense": "5020", "wages_payable": "2110", "payroll_tax_payable": "2100",
	}
	amounts := []StatutoryAmount{
		{Code: "comp:housing_allowance", Side: "worker", AmountCents: 100000},
		{Code: "comp:performance_bonus", Side: "worker", AmountCents: 50000},
		{Code: "us_federal", Side: "worker", AmountCents: 43467, AccountCode: "2100"},
		{Code: "fica", Side: "both", AmountCents: 38250, AccountCode: "2120"},
	}
	lines, err := buildPayrollJournalLines(500000, 418283, 41250, amounts, mapping)
	if err != nil {
		t.Fatalf("builder: %v", err)
	}
	var td, tc int64
	debitBy := map[string]int64{}
	for _, l := range lines {
		td += l.DebitCents
		tc += l.CreditCents
		debitBy[l.AccountCode] += l.DebitCents
	}
	if td != tc {
		t.Fatalf("journal unbalanced: debits %d credits %d", td, tc)
	}
	if debitBy["5015"] != 100000 {
		t.Errorf("allowance bucket debit 5015: got %d, want 100000", debitBy["5015"])
	}
	if debitBy["5016"] != 50000 {
		t.Errorf("bonus bucket debit 5016: got %d, want 50000", debitBy["5016"])
	}
	if debitBy["5010"] != 350000 {
		t.Errorf("wages bucket debit 5010: got %d, want 350000", debitBy["5010"])
	}
}

func TestMergeBudgetActual(t *testing.T) {
	actuals := []DimCostRow{
		{Dimension: "Sales", GrossCents: 100000, EmployerCents: 20000, NetCents: 90000, Lines: 1},
	}
	budgets := map[string]int64{"Sales": 100000, "Ops": 50000}
	rows := mergeBudgetActual(actuals, budgets)
	if len(rows) != 2 {
		t.Fatalf("rows: got %d, want 2 (%v)", len(rows), rows)
	}
	// Sorted by dimension: Ops first (budget only, kept visible).
	if rows[0].Dimension != "Ops" || rows[0].BudgetCents != 50000 || rows[0].ActualCents != 0 ||
		rows[0].VarianceCents != 50000 || rows[0].OverBudget {
		t.Errorf("budget-only row wrong: %+v", rows[0])
	}
	if rows[1].Dimension != "Sales" || rows[1].BudgetCents != 100000 || rows[1].ActualCents != 120000 ||
		rows[1].VarianceCents != -20000 || !rows[1].OverBudget {
		t.Errorf("over-budget row wrong: %+v", rows[1])
	}
}

func TestPayslipBodyTextYTD(t *testing.T) {
	run := RunView{PeriodStart: "2024-02-01", PeriodEnd: "2024-02-29", PayDate: "2024-03-01"}
	l := LineView{Name: "Ada Lovelace", GrossCents: 500000, NetCents: 418283}
	bd := map[string]any{
		"ytd_gross_cents": int64(1600000),
		"ytd_tax_cents":   int64(200000),
		"ytd_net_cents":   int64(1200000),
	}
	body := payslipBodyText(run, l, bd)
	for _, want := range []string{
		"Year-to-date gross: 1600000",
		"Year-to-date tax: 200000",
		"Year-to-date net: 1200000",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q:\n%s", want, body)
		}
	}
}
