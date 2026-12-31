package accounting

import "testing"

// A statement must read like a bank statement: opening, then each movement,
// then a closing balance that equals opening + debits - credits. These cases
// fail if the sign flips, the opening is dropped, or the rows are out of order.
func TestApplyRunningBalance(t *testing.T) {
	lines := []StatementLine{
		{Date: "2026-02-03", Kind: "payment", Number: "PAY-1", Credit: 40000},
		{Date: "2026-02-01", Kind: "invoice", Number: "INV-2", Debit: 30000},
		{Date: "2026-02-01", Kind: "credit_note", Number: "CN-1", Credit: 10000},
		{Date: "2026-02-01", Kind: "invoice", Number: "INV-1", Debit: 50000},
	}
	debit, credit, closing := ApplyRunningBalance(lines, 20000)

	if debit != 80000 || credit != 50000 {
		t.Fatalf("totals = %d/%d, want 80000/50000", debit, credit)
	}
	if want := int64(20000 + 80000 - 50000); closing != want {
		t.Fatalf("closing = %d, want %d", closing, want)
	}
	// Order: oldest first; on the same day invoice before credit note.
	wantOrder := []string{"INV-1", "INV-2", "CN-1", "PAY-1"}
	for i, want := range wantOrder {
		if lines[i].Number != want {
			t.Fatalf("row %d = %s, want %s (order %+v)", i, lines[i].Number, want, lines)
		}
	}
	// Each running balance is the previous one plus this row.
	wantBalances := []int64{70000, 100000, 90000, 50000}
	for i, want := range wantBalances {
		if lines[i].Balance != want {
			t.Fatalf("balance %d = %d, want %d", i, lines[i].Balance, want)
		}
	}
}

// A customer who owes nothing and made no movement gets zeros, not an error.
func TestApplyRunningBalanceEmpty(t *testing.T) {
	debit, credit, closing := ApplyRunningBalance(nil, 0)
	if debit != 0 || credit != 0 || closing != 0 {
		t.Fatalf("empty statement = %d/%d/%d, want zeros", debit, credit, closing)
	}
}
