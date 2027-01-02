package main

import (
	"context"
	"fmt"

	"xeem/api/internal/accounting"
)

// ---------- Batch 6 (ACC) shared helpers ----------

func accNew(h *H, name string) (string, string, context.Context) {
	tid := h.newTenant("ACC "+name, "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	return tid, uid, b3Ctx(tid, uid, "admin")
}

func accChart(h *H, tid, uid string) {
	accts := [][4]string{
		{"1010", "Cash", "asset", "debit"},
		{"1020", "Bank", "asset", "debit"},
		{"1100", "Accounts Receivable", "asset", "debit"},
		{"1200", "Prepaid Expenses", "asset", "debit"},
		{"1300", "Inventory", "asset", "debit"},
		{"1510", "Fixed Assets", "asset", "debit"},
		{"1590", "Accumulated Depreciation", "asset", "credit"},
		{"2010", "Accounts Payable", "liability", "credit"},
		{"2100", "Tax Payable", "liability", "credit"},
		{"2200", "Deferred Revenue", "liability", "credit"},
		{"3010", "Opening Equity", "equity", "credit"},
		{"3100", "Retained Earnings", "equity", "credit"},
		{"4010", "Income", "income", "credit"},
		{"5010", "Expense", "expense", "debit"},
		{"5020", "Depreciation Expense", "expense", "debit"},
		{"5030", "Bank Fees", "expense", "debit"},
		{"5040", "Interest Expense", "expense", "debit"},
		{"5050", "Cost of Goods Sold", "expense", "debit"},
		{"5048", "Loss on Disposal", "expense", "debit"},
		{"4070", "Gain on Disposal", "income", "credit"},
	}
	for _, a := range accts {
		_ = h.acct.CreateAccount(b3Ctx(tid, uid, "admin"), a[0], a[1], a[2], a[3])
	}
}

func accPost(h *H, tid, uid, date, memo string, lines []accounting.JournalLineInput) (string, error) {
	id, _, err := h.acct.PostJournal(b3Ctx(tid, uid, "admin"), date, memo, "manual", "", "", lines)
	return id, err
}

func accSimplePost(h *H, tid, uid, date, debit, credit string, cents int64) (string, error) {
	return accPost(h, tid, uid, date, "simple journal", []accounting.JournalLineInput{
		{AccountCode: debit, DebitCents: cents},
		{AccountCode: credit, CreditCents: cents},
	})
}

func accTB(h *H, tid, uid, asOf string) ([]accounting.ReportRow, int64, int64) {
	rows, td, tc, _ := h.acct.TrialBalance(b3Ctx(tid, uid, "admin"), asOf)
	return rows, td, tc
}

func accPeriodID(h *H, tid, uid, label string) string {
	return b3Str(h, tid, uid, `select id::text from periods where tenant_id=$1 and label=$2`, []any{tid, label})
}

func accJournalStatus(h *H, tid, uid, id string) string {
	return b3Str(h, tid, uid, `select status from journals where tenant_id=$1 and id=$2`, []any{tid, id})
}

func accCount(h *H, tid, uid, table string) int64 {
	return b3Num(h, tid, uid, fmt.Sprintf(`select count(*) from %s where tenant_id=$1`, table), tid)
}

func accNewPeriod(h *H, tid, uid, label, start, end string) (string, error) {
	err := h.acct.CreatePeriod(b3Ctx(tid, uid, "admin"), label, start, end)
	if err != nil {
		return "", err
	}
	return accPeriodID(h, tid, uid, label), nil
}
