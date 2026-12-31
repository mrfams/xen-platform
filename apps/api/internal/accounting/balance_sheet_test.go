package accounting

import "testing"

// The balance sheet must always satisfy assets = liabilities + equity +
// retained earnings for a balanced ledger. These cases fail if a sign flips,
// if retained earnings is dropped, or if the equation check is removed.
func TestBuildBalanceSheetBalanced(t *testing.T) {
	rows := []ReportRow{
		{Code: "1010", Name: "Checking", Type: "asset", Debit: 100000, Credit: 0},
		{Code: "1100", Name: "AR", Type: "asset", Debit: 50000, Credit: 0},
		{Code: "2010", Name: "AP", Type: "liability", Debit: 0, Credit: 30000},
		{Code: "3010", Name: "Capital", Type: "equity", Debit: 0, Credit: 70000},
		{Code: "4010", Name: "Revenue", Type: "income", Debit: 0, Credit: 80000},
		{Code: "5010", Name: "Wages", Type: "expense", Debit: 30000, Credit: 0},
		{Code: "9999", Name: "Unused", Type: "asset", Debit: 0, Credit: 0},
	}
	assets, liab, equity, retained, lines, balanced := BuildBalanceSheet(rows)
	if assets != 150000 {
		t.Fatalf("assets = %d, want 150000", assets)
	}
	if liab != 30000 || equity != 70000 {
		t.Fatalf("liabilities/equity = %d/%d, want 30000/70000", liab, equity)
	}
	if retained != 50000 {
		t.Fatalf("retained = %d, want 50000 (income minus expense)", retained)
	}
	if !balanced {
		t.Fatal("a balanced ledger must give balanced = true")
	}
	if got := liab + equity + retained; got != assets {
		t.Fatalf("equation broken: %d != %d", got, assets)
	}
	if len(lines) != 6 {
		t.Fatalf("want 6 non-zero rows, got %d (zero rows must be left out)", len(lines))
	}
}

// One cent out of place must show up as unbalanced, not be rounded away.
func TestBuildBalanceSheetDetectsImbalance(t *testing.T) {
	rows := []ReportRow{
		{Code: "1010", Name: "Checking", Type: "asset", Debit: 100001},
		{Code: "3010", Name: "Capital", Type: "equity", Credit: 100000},
	}
	_, _, _, _, _, balanced := BuildBalanceSheet(rows)
	if balanced {
		t.Fatal("one cent out of place must give balanced = false")
	}
}

// A debit balance on a liability account is allowed (a supplier credit), and
// it must reduce the liability total instead of growing it.
func TestBuildBalanceSheetDebitLiability(t *testing.T) {
	rows := []ReportRow{
		{Code: "1010", Name: "Checking", Type: "asset", Debit: 40000},
		{Code: "2010", Name: "AP", Type: "liability", Credit: 50000},
		{Code: "2011", Name: "AP supplier credit", Type: "liability", Debit: 10000},
		{Code: "3010", Name: "Capital", Type: "equity", Credit: 0},
	}
	assets, liab, _, retained, _, balanced := BuildBalanceSheet(rows)
	if assets != 40000 || liab != 40000 || retained != 0 {
		t.Fatalf("got assets %d liab %d retained %d, want 40000/40000/0", assets, liab, retained)
	}
	if !balanced {
		t.Fatal("debit on a liability must reduce the total, keeping the books balanced")
	}
}
