package main

import (
	"fmt"
	"os"

	"flow/api/internal/accounting"
	"flow/api/internal/db"
	"flow/api/internal/hr"
	"flow/api/internal/payroll"
	"flow/api/internal/rules"
)

// runAgentMoney proves the agent (actor type "agent"), even with
// owner/admin role in its context, cannot approve, post or pay
// money in accounting, payroll, HR or rules. Each call must return
// an error before any state changes.
func runAgentMoney(store *db.Store, tenantID, userID string) {
	prefix := "AGENT MONEY: "
	fail := func(format string, a ...any) {
		fmt.Fprintf(os.Stderr, "FAIL "+prefix+format+"\n", a...)
		os.Exit(1)
	}
	blocked := func(name string, err error) {
		if err == nil {
			fail("%s accepted for agent", name)
		}
		fmt.Printf("ok %sagent blocked from %s: %v\n", prefix, name, err)
	}

	agentCtx := ctxFor(tenantID, userID, "owner", "agent")
	nilID := "00000000-0000-0000-0000-000000000000"

	acct := &accounting.Service{Store: store}
	pay := &payroll.Service{Store: store}
	hrSvc := &hr.Service{Store: store}
	rulesSvc := &rules.Service{Store: store}

	// ---- Accounting: post / approve / pay must refuse ----
	_, _, err := acct.PostJournal(agentCtx, "2026-01-01", "agent test", "", "", "agent-money-test",
		[]accounting.JournalLineInput{
			{AccountCode: "1010", DebitCents: 100},
			{AccountCode: "4010", CreditCents: 100},
		})
	blocked("PostJournal", err)

	_, err = acct.ReverseJournal(agentCtx, nilID)
	blocked("ReverseJournal", err)

	err = acct.ClosePeriod(agentCtx, nilID)
	blocked("ClosePeriod", err)

	_, err = acct.ApproveBillP5(agentCtx, nilID)
	blocked("ApproveBillP5", err)

	err = acct.ApproveBill(agentCtx, nilID)
	blocked("ApproveBill", err)

	_, err = acct.PostBill(agentCtx, nilID)
	blocked("PostBill", err)

	err = acct.ApproveExpense(agentCtx, nilID)
	blocked("ApproveExpense", err)

	err = acct.PayExpense(agentCtx, nilID, "", "", "")
	blocked("PayExpense", err)

	err = acct.RecordInvoicePaymentV2(agentCtx, nilID, 100, "", "", "")
	blocked("RecordInvoicePaymentV2", err)

	err = acct.RecordBillPayment(agentCtx, nilID, 100, "", "", "")
	blocked("RecordBillPayment", err)

	_, _, err = acct.CreatePaymentRun(agentCtx, accounting.PayRunInput{
		Number: "AGENT-RUN-1",
		Lines:  []accounting.PayRunLineInput{{BillID: nilID, AmountCents: 100}},
	})
	blocked("CreatePaymentRun", err)

	_, err = acct.ExecutePaymentRun(agentCtx, nilID)
	blocked("ExecutePaymentRun", err)

	_, _, _, err = acct.PostCOGS(agentCtx, nilID, "")
	blocked("PostCOGS", err)

	_, _, err = acct.PostDepreciation(agentCtx, nilID, "2026-01")
	blocked("PostDepreciation", err)

	_, err = acct.PostDueRevenueRecognition(agentCtx, "")
	blocked("PostDueRevenueRecognition", err)

	err = acct.VoidInvoice(agentCtx, nilID)
	blocked("VoidInvoice", err)

	_, err = acct.IssueCreditNote(agentCtx, nilID)
	blocked("IssueCreditNote", err)

	_, err = acct.RunDueRecurringInvoices(agentCtx, "2026-01-01")
	blocked("RunDueRecurringInvoices", err)

	_, err = acct.RunDueRecurring(agentCtx, "2026-01-01")
	blocked("RunDueRecurring", err)

	_, _, err = acct.IntercompanyElimination(agentCtx, "2026-01-01", "E1", "1900", "test")
	blocked("IntercompanyElimination", err)

	_, err = acct.CreateInvoiceParty(agentCtx, "AGENT-INV-1", "Agent Test", "", "", "2026-01-01", "2026-01-31", "", []accounting.DocLineInput{
		{Description: "x", Quantity: "1", UnitCents: 100},
	}, true)
	blocked("CreateInvoiceParty(send=true)", err)

	_, err = acct.SendInvoiceWithLimit(agentCtx, "AGENT-INV-2", "Agent Test", "", "2026-01-01", "2026-01-31", "", []accounting.DocLineInput{
		{Description: "x", Quantity: "1", UnitCents: 100},
	})
	blocked("SendInvoiceWithLimit", err)

	_, err = acct.RecordMove(agentCtx, accounting.MoveInput{ItemCode: "X", Kind: "receipt", QuantityHundredths: 100, UnitCents: 100})
	blocked("RecordMove", err)

	// ---- Payroll: approve / inputs / payment file must refuse ----
	err = pay.Approve(agentCtx, nilID, "")
	blocked("payroll Approve", err)

	err = pay.ApprovePayrollInput(agentCtx, nilID)
	blocked("ApprovePayrollInput", err)

	_, err = pay.ApprovePaymentBatch(agentCtx, nilID, nilID)
	blocked("ApprovePaymentBatch", err)

	err = pay.VoidPaymentBatch(agentCtx, nilID, nilID, "test")
	blocked("VoidPaymentBatch", err)

	_, err = pay.PaymentFileForRun(agentCtx, nilID)
	blocked("PaymentFileForRun", err)

	_, err = pay.RecordConfirmations(agentCtx, nilID, "test", nil)
	blocked("RecordConfirmations", err)

	_, err = pay.PrepareFiling(agentCtx, "test", 2026)
	blocked("PrepareFiling", err)

	_, err = pay.SubmitPreparedFiling(agentCtx, nilID)
	blocked("SubmitPreparedFiling", err)

	// ---- HR: approve timesheet / decide leave must refuse ----
	_, err = hrSvc.ApproveTimesheet(agentCtx, nilID)
	blocked("ApproveTimesheet", err)

	err = hrSvc.DecideLeave(agentCtx, nilID, true)
	blocked("DecideLeave(approve)", err)

	err = hrSvc.DecideLeave(agentCtx, nilID, false)
	blocked("DecideLeave(reject)", err)

	// ---- Rules: approve must refuse ----
	err = rulesSvc.Approve(agentCtx, nilID)
	blocked("rules Approve", err)

	fmt.Printf("ok %sall agent money blocks hold\n", prefix)
}
