package payroll

import (
	"strings"
	"testing"
)

func TestCashAndChequeFiles(t *testing.T) {
	lines := []fileLine{
		{employeeID: "e1", name: "Ada Lovelace", account: "1234", netCents: 418283, ref: "E100"},
		{employeeID: "e2", name: "Alan Turing", account: "5678", netCents: 207364, ref: "E101"},
	}
	total := int64(418283 + 207364)
	cash, err := renderPaymentFile("cash", "run-1", lines, total)
	if err != nil {
		t.Fatalf("cash render: %v", err)
	}
	if !strings.Contains(cash, "CASH-PAYROLL run-1 LINES=2 TOTAL=625647") {
		t.Errorf("cash header wrong:\n%s", cash)
	}
	if !strings.Contains(cash, "CASH|E100|Ada Lovelace|418283") {
		t.Errorf("cash line wrong:\n%s", cash)
	}
	if !strings.Contains(cash, "END\n") {
		t.Error("cash missing END")
	}
	if !VerifyPaymentFileChecksum(cash) {
		t.Error("cash checksum must verify")
	}
	chq, err := renderPaymentFile("cheque", "run-1", lines, total)
	if err != nil {
		t.Fatalf("cheque render: %v", err)
	}
	if !strings.Contains(chq, "CHEQUE|1234|418283|E100|Ada Lovelace") {
		t.Errorf("cheque line wrong:\n%s", chq)
	}
	// Cash needs no account: a line with no account still pays by cash.
	noBank := fileLine{employeeID: "e3", name: "Cid", ref: "E102", netCents: 1000}
	if r := paymentFailureReason("cash", noBank); r != "" {
		t.Errorf("cash line without bank account flagged: %s", r)
	}
	// Cash with no employee number cannot be signed for.
	if r := paymentFailureReason("cash", fileLine{netCents: 1000}); !strings.Contains(r, "no employee number") {
		t.Errorf("cash without employee number: got %q", r)
	}
	if r := paymentFailureReason("cheque", fileLine{netCents: 1000}); !strings.Contains(r, "no bank account") {
		t.Errorf("cheque without account: got %q", r)
	}
	if r := paymentFailureReason("cheque", fileLine{account: "1234", netCents: 0}); !strings.Contains(r, "zero") {
		t.Errorf("cheque zero pay: got %q", r)
	}
}

func TestConfirmationStatusMath(t *testing.T) {
	if st, unpaid, err := confirmationStatus(100000, 100000); err != nil || st != "paid" || unpaid != 0 {
		t.Errorf("full paid: got %s unpaid %d err %v", st, unpaid, err)
	}
	if st, unpaid, err := confirmationStatus(100000, 40000); err != nil || st != "partial" || unpaid != 60000 {
		t.Errorf("partial: got %s unpaid %d err %v", st, unpaid, err)
	}
	if st, unpaid, err := confirmationStatus(100000, 0); err != nil || st != "failed" || unpaid != 100000 {
		t.Errorf("failed: got %s unpaid %d err %v", st, unpaid, err)
	}
	if _, _, err := confirmationStatus(100000, 100001); err == nil {
		t.Error("paid more than due must fail")
	}
	if _, _, err := confirmationStatus(-1, 0); err == nil {
		t.Error("negative due must fail")
	}
}

func TestBatchHashStable(t *testing.T) {
	a := batchHash("CASH-PAYROLL r LINES=1 TOTAL=100\nEND\n")
	b := batchHash("CASH-PAYROLL r LINES=1 TOTAL=100\nEND\n")
	c := batchHash("CASH-PAYROLL r LINES=1 TOTAL=101\nEND\n")
	if a != b {
		t.Error("same content must give same hash")
	}
	if a == c {
		t.Error("different content must give different hash")
	}
	if len(a) != 64 {
		t.Errorf("sha256 hex must be 64 chars, got %d", len(a))
	}
}
