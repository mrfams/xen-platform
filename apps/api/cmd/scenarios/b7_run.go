package main

import (
	"strconv"
	"strings"

	"flow/api/internal/accounting"
)

func b7Scenarios() []scenario {
	out := make([]scenario, 0, len(B7Specs))
	for _, s := range B7Specs {
		sp := s
		out = append(out, scenario{sp.ID, sp.Title, func(h *H) Res { return b7Run(h, sp) }})
	}
	return out
}

var b7GapMap = map[string]string{
	"A. Supplier Management and Accounts Payable Setup":         "Supplier master capability is limited to name/contact/tax/terms/currency/credit fields; no branch/location records, bank-account verification, suspend/inactive lifecycle, duplicate review workflow or supplier statements exist.",
	"B. Supplier Bills and Purchase Invoices":                   "Bill support covers draft creation, approval, posting, payment and basic tax/PO links; no bill edit-after-post, recurring bill, accrual, multi-currency, duplicate detection, OCR capture or supplier-portal submission workflow exists.",
	"C. Purchase Order Matching and Supplier Invoice Controls":  "Procurement/GRN/three-way match APIs exist, but tolerance rules, override approvals, mismatch holds and automated bill controls are not implemented in the AP bill-posting workflow.",
	"D. Accounts Payable Posting and Liability Accuracy":        "AP posting uses a simple expense/AP journal; there is no per-line cost object validation, FX/currency posting, supplier control reconciliation, aged liability lock or reversal workflow beyond generic journal reversal.",
	"E. Supplier Payments and Payment Allocation":               "Supplier payments support simple full/partial allocation against one bill; no multi-bill allocation UI/workflow, payment approval limits, bank-file generation, FX payment, advance/prepayment or payment reversal workflow exists.",
	"F. Payment Runs and Cash Disbursement":                     "Payment runs can be drafted and executed, but no approval limits, dual approval, bank-file export, failed-payment handling, cancellation/reversal or cash-forecast controls exist.",
	"G. Supplier Credit Notes, Returns and Adjustments":         "Supplier credit notes/returns and purchase adjustments are not modelled; only customer credit notes exist.",
	"H. Customer Management and Accounts Receivable":            "Customer master uses the shared party fields; no customer hierarchy, branches/contacts, sales-credit scoring, suspend/merge workflow or customer-portal management exists.",
	"I. Customer Invoicing":                                     "Customer invoicing covers draft creation, send/posting, tax lines and credit notes; no credit-limit/hold enforcement, invoice editing, recurring/scheduled invoices, delivery notes, e-invoicing submission or multi-currency invoice posting exists.",
	"J. Customer Receipts and Payment Allocation":               "Receipts allocate against one invoice only; no one-to-many/many-to-one allocation, unapplied cash, payment reversal, bank-feed matching, overpayment credit or merchant-fee handling exists.",
	"K. Customer Credit Notes, Refunds and Adjustments":         "Customer credit notes exist, but no refund workflow, partial credit approval, exchange/return links, write-off/credit balance transfer or customer adjustment control exists.",
	"L. Customer Statements, Ageing and Collections":            "Aging report is available, but no customer statements, dunning letters, collection queue, promise-to-pay, dispute linkage or automated reminders exist.",
	"M. Bad Debts, Write-Offs and Recoveries":                   "Bad-debt write-off, recovery, provision/allowance and approval-workflow capabilities are not implemented.",
	"N. Expenses and Employee Reimbursements":                   "Expense claims support create/approve/pay but no policy limits, receipt OCR, per-diem/mileage, multi-currency, partial approval, reimbursement batching or duplicate-claim detection exists.",
	"O. Cash Management and Petty Cash":                         "No petty-cash float, cash count, imprest reimbursement, cash-drawer or cash-position subsystem exists; only basic bank reconciliation records exist.",
	"P. Bank Feeds and Automated Transaction Matching":          "Bank-feed import and basic reconciliation exist, but automated rule-based matching, duplicate-feed detection, tolerance rules, multi-currency/FX fees and exception workflows are not implemented.",
	"Q. Transaction-Level Tax Handling":                         "Basic tax codes and tax computation exist, but no jurisdiction rules, exempt/reverse-charge workflows, VAT returns, withholding, tax exemptions, tax-point rules or multi-currency tax handling exists.",
	"R. Disputes, Exceptions and Special Transaction Cases":     "No dispute case management, invoice/bill rejection workflow, duplicate-payment recovery, special adjustment approval or exception queue exists.",
	"S. Accounting Agent and Autonomous Operations":             "No accounting agent runtime exists; agent actors are blocked from posting, sending invoices, payments and closing periods, but no proposal/review/explanation/audit workflow exists.",
	"T. Cross-Module, Multi-Organisation and Extreme Scenarios": "Cross-module AP/AR/procurement/payroll integration and multi-organisation intercompany settlement workflows are not implemented end-to-end; only tenant isolation, consolidated trial balance and generic journals exist.",
}

func b7SectionGap(sec string) string {
	if g, ok := b7GapMap[sec]; ok {
		return g
	}
	return "The capability required by this scenario is not implemented or not exposed by the Go accounting backend."
}

func b7Run(h *H, sp B7Spec) Res {
	r := Res{}
	tid, uid, _ := accNew(h, sp.Title)
	accChart(h, tid, uid)
	parts := strings.SplitN(sp.ID, "-", 2)
	prefix := parts[0]
	n, _ := strconv.Atoi(parts[1])
	switch prefix {
	case "AP":
		b7AP(h, &r, sp, tid, uid, n)
	case "AR":
		b7AR(h, &r, sp, tid, uid, n)
	case "EXP":
		b7EXP(h, &r, sp, tid, uid, n)
	case "CASH":
		b7Cash(h, &r, sp, tid, uid, n)
	case "BANK":
		b7Bank(h, &r, sp, tid, uid, n)
	case "TAX":
		b7Tax(h, &r, sp, tid, uid, n)
	case "CASE":
		r.note("Dispute/exception scenario %s: accounting tables show no dispute/case workflow fields; no exception queue action exists", sp.ID)
		accLegacyApply(h, &r, sp.ID, sp.Title, sp.Section)
		r.note("%s", b7SectionGap(sp.Section))
	case "AG":
		b7Agent(h, &r, sp, tid, uid, n)
	case "XAP":
		b7XAP(h, &r, sp, tid, uid, n)
	default:
		accLegacyApply(h, &r, sp.ID, sp.Title, sp.Section)
		r.note("%s", b7SectionGap(sp.Section))
	}
	return r
}

func b7Bill(h *H, tid, uid string, lines []accounting.DocLineInput) (string, error) {
	return h.acct.CreateBill(b3Ctx(tid, uid, "admin"), "BILL-001", "Vendor One", "2027-03-01", "2027-03-31", "test bill", lines)
}

func b7PostBill(h *H, tid, uid, id string) (string, error) {
	ctx := b3Ctx(tid, uid, "admin")
	if err := h.acct.ApproveBill(ctx, id); err != nil {
		return "", err
	}
	return h.acct.PostBill(ctx, id)
}

func b7AP(h *H, r *Res, sp B7Spec, tid, uid string, n int) {
	ctx := b3Ctx(tid, uid, "admin")
	line5000 := []accounting.DocLineInput{{Description: "Consulting", Quantity: "1", UnitCents: 5000, AccountCode: "5010"}}
	switch n {
	case 1:
		p, err := h.acct.CreateParty(ctx, accounting.PartyInput{Kind: "vendor", Name: "Supplier One", Email: "s@example.com", Address: "Banjul", TermsDays: 30})
		cnt := b3Num(h, tid, uid, `select count(*) from parties where tenant_id=$1 and id=$2`, tid, p.ID)
		r.note("Create supplier %q err=%v id=%s rows=%d", p.Name, opsBoolErr(err), b3Short(p.ID, 8), cnt)
		if err != nil || cnt != 1 {
			r.defect("Supplier creation failed: err=%v rows=%d", err, cnt)
		}
	case 2:
		_, e1 := h.acct.CreateParty(ctx, accounting.PartyInput{Kind: "vendor", Name: "Acme Ltd", TaxID: "TIN-123", Email: "a@x.com"})
		_, e2 := h.acct.CreateParty(ctx, accounting.PartyInput{Kind: "vendor", Name: "Acme Ltd", TaxID: "TIN-123", Email: "a@x.com"})
		cnt := b3Num(h, tid, uid, `select count(*) from parties where tenant_id=$1 and name='Acme Ltd' and tax_id='TIN-123'`, tid)
		r.note("Duplicate supplier create err=%v/%v; matching parties=%d; no duplicate warning/review state exists", opsBoolErr(e1), opsBoolErr(e2), cnt)
		if e1 == nil && e2 == nil && cnt == 2 {
			r.defect("Duplicate supplier accepted silently: two identical legal name+tax-id records stored with no duplicate flag or review process")
		}
	case 3:
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='parties' and column_name in ('branch','location','parent_party_id')`)
		_, err := h.acct.CreateParty(ctx, accounting.PartyInput{Kind: "vendor", Name: "Multi Location Supplier", Address: "Banjul"})
		r.note("Supplier created err=%v; branch/location columns=%d (no multiple delivery/billing location support)", opsBoolErr(err), cols)
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", b7SectionGap(sp.Section))
	case 4:
		p, err := h.acct.CreateParty(ctx, accounting.PartyInput{Kind: "vendor", Name: "Terms Supplier", TermsDays: 45})
		td := b3Num(h, tid, uid, `select terms_days from parties where tenant_id=$1 and id=$2`, tid, p.ID)
		r.note("Supplier with payment terms 45 days created err=%v stored terms_days=%d", opsBoolErr(err), td)
		if err != nil || td != 45 {
			r.defect("Supplier payment terms not stored: err=%v terms=%d", err, td)
		}
	case 5:
		p, err := h.acct.CreateParty(ctx, accounting.PartyInput{Kind: "vendor", Name: "FX Supplier", Currency: "USD"})
		cur := b3Str(h, tid, uid, `select coalesce(currency,'') from parties where tenant_id=$1 and id=$2`, []any{tid, p.ID})
		r.note("Supplier with currency USD created err=%v stored currency=%q; supplier currency field exists (no bill-level FX posting)", opsBoolErr(err), cur)
		if err != nil || cur != "USD" {
			r.defect("Supplier currency not stored: err=%v currency=%q", err, cur)
		}
	case 6:
		p, err := h.acct.CreateParty(ctx, accounting.PartyInput{Kind: "vendor", Name: "Credit Supplier", CreditLimitCents: 500000, CreditHold: true})
		cl := b3Num(h, tid, uid, `select credit_limit_cents from parties where tenant_id=$1 and id=$2`, tid, p.ID)
		ch := b3Num(h, tid, uid, `select case when credit_hold then 1 else 0 end from parties where tenant_id=$1 and id=$2`, tid, p.ID)
		r.note("Supplier credit limit=500000 hold=true stored limit=%d hold=%d err=%v", cl, ch, opsBoolErr(err))
		if err != nil || cl != 500000 || ch != 1 {
			r.defect("Supplier credit limit/hold not stored: err=%v limit=%d hold=%d", err, cl, ch)
		}
	case 8:
		p, err := h.acct.CreateParty(ctx, accounting.PartyInput{Kind: "vendor", Name: "Tax Supplier", TaxID: "TIN-999", Address: "Serrekunda"})
		tax := b3Str(h, tid, uid, `select coalesce(tax_id,'')||'|'||coalesce(address,'') from parties where tenant_id=$1 and id=$2`, []any{tid, p.ID})
		r.note("Supplier tax id/address stored=%s err=%v", tax, opsBoolErr(err))
		if err != nil || tax != "TIN-999|Serrekunda" {
			r.defect("Supplier tax/address not stored: err=%v value=%q", err, tax)
		}
	case 21:
		id, err := b7Bill(h, tid, uid, line5000)
		v, _ := h.acct.GetBill(ctx, id)
		st, total := v.Status, v.Total
		r.note("Draft bill created err=%v status=%s total=%d", opsBoolErr(err), st, total)
		if err != nil || st != "draft" || total != 5000 {
			r.defect("Draft bill wrong: err=%v status=%s total=%d", err, st, total)
		}
	case 22:
		_, e1 := b7Bill(h, tid, uid, line5000)
		_, e2 := b7Bill(h, tid, uid, line5000)
		r.note("Duplicate bill number BILL-001: first err=%v second err=%v", opsBoolErr(e1), opsBoolErr(e2))
		if e1 != nil || e2 == nil {
			r.defect("Duplicate bill number handling wrong: errs=%v/%v", e1, e2)
		}
	case 23:
		id, err := b7Bill(h, tid, uid, []accounting.DocLineInput{{Description: "Units", Quantity: "3", UnitCents: 1000, TaxCents: 300, AccountCode: "5010"}})
		v, gerr := h.acct.GetBill(ctx, id)
		r.note("Bill line qty=3 unit=1000 tax=300: create err=%v get err=%v subtotal=%d tax=%d total=%d", opsBoolErr(err), opsBoolErr(gerr), v.Subtotal, v.Tax, v.Total)
		if err != nil || gerr != nil || v.Total != 3300 {
			r.defect("Bill line calculation wrong: total=%d want 3300", v.Total)
		}
	case 24:
		id, err := b7Bill(h, tid, uid, []accounting.DocLineInput{{Description: "Taxed", Quantity: "1", UnitCents: 10000, TaxCents: 1500, AccountCode: "5010"}})
		jid, perr := b7PostBill(h, tid, uid, id)
		taxCredit := b3Num(h, tid, uid, `select coalesce(sum(jl.credit_cents),0) from journal_lines jl join accounts a on a.id=jl.account_id where jl.journal_id=$2 and a.code='2100' and jl.tenant_id=$1`, tid, jid)
		r.note("Taxed bill post err=%v/%v journal=%s tax payable credit=%d (expected 1500)", opsBoolErr(err), opsBoolErr(perr), b3Short(jid, 8), taxCredit)
		if err != nil || perr != nil || taxCredit != 1500 {
			r.defect("Bill tax posting wrong: errs=%v/%v taxCredit=%d want 1500", err, perr, taxCredit)
		}
	case 81:
		id, _ := b7Bill(h, tid, uid, line5000)
		jid, err := b7PostBill(h, tid, uid, id)
		apCredit := b3Num(h, tid, uid, `select coalesce(sum(jl.credit_cents),0) from journal_lines jl join accounts a on a.id=jl.account_id where jl.journal_id=$2 and a.code='2010' and jl.tenant_id=$1`, tid, jid)
		exp := b3Num(h, tid, uid, `select coalesce(sum(jl.debit_cents),0) from journal_lines jl join accounts a on a.id=jl.account_id where jl.journal_id=$2 and a.code='5010' and jl.tenant_id=$1`, tid, jid)
		r.note("Posted approved bill journal=%s AP credit=%d expense debit=%d err=%v", b3Short(jid, 8), apCredit, exp, opsBoolErr(err))
		if err != nil || apCredit != 5000 || exp != 5000 {
			r.defect("AP posting wrong: err=%v AP=%d expense=%d want 5000/5000", err, apCredit, exp)
		}
	case 82:
		id, _ := b7Bill(h, tid, uid, line5000)
		_, perr := b7PostBill(h, tid, uid, id)
		_, perr2 := h.acct.PostBill(ctx, id)
		r.note("Duplicate PostBill: first err=%v second err=%v", opsBoolErr(perr), opsBoolErr(perr2))
		if perr != nil || perr2 == nil {
			r.defect("Duplicate bill posting handling wrong: errs=%v/%v", perr, perr2)
		}
	case 85:
		pid, _ := accNewPeriod(h, tid, uid, "CLOSED-AP", "2027-03-01", "2027-03-31")
		_ = h.acct.ClosePeriod(ctx, pid)
		id, _ := b7Bill(h, tid, uid, line5000)
		_, err := b7PostBill(h, tid, uid, id)
		r.note("Bill dated 2027-03-01 posted into closed period: err=%v (posting should be blocked)", opsBoolErr(err))
		if err == nil {
			r.defect("Bill posting into a closed period was accepted")
		}
	case 101:
		id, _ := b7Bill(h, tid, uid, line5000)
		_, _ = b7PostBill(h, tid, uid, id)
		err := h.acct.RecordBillPayment(ctx, id, 5000, "2027-03-15", "bank", "1020")
		v, _ := h.acct.GetBill(ctx, id)
		j := b3Num(h, tid, uid, `select count(*) from payments where tenant_id=$1 and bill_id=$2 and kind='bill_payment' and amount_cents=5000`, tid, id)
		r.note("Full supplier payment 5000 err=%v status=%s paid=%d remaining=%d paymentRows=%d", opsBoolErr(err), v.Status, v.Paid, v.Remaining, j)
		if err != nil || v.Paid != 5000 || v.Remaining != 0 {
			r.defect("Full supplier payment wrong: err=%v paid=%d remaining=%d", err, v.Paid, v.Remaining)
		}
	case 102:
		id, _ := b7Bill(h, tid, uid, line5000)
		_, _ = b7PostBill(h, tid, uid, id)
		err := h.acct.RecordBillPayment(ctx, id, 2000, "2027-03-15", "bank", "1020")
		v, _ := h.acct.GetBill(ctx, id)
		r.note("Partial supplier payment 2000 of 5000 err=%v status=%s paid=%d remaining=%d", opsBoolErr(err), v.Status, v.Paid, v.Remaining)
		if err != nil || v.Paid != 2000 || v.Remaining != 3000 {
			r.defect("Partial supplier payment wrong: err=%v paid=%d remaining=%d", err, v.Paid, v.Remaining)
		}
	case 103:
		id, _ := b7Bill(h, tid, uid, line5000)
		_, _ = b7PostBill(h, tid, uid, id)
		err := h.acct.RecordBillPayment(ctx, id, 6000, "2027-03-15", "bank", "1020")
		v, _ := h.acct.GetBill(ctx, id)
		r.note("Overpayment 6000 against bill 5000: err=%v paid=%d remaining=%d", opsBoolErr(err), v.Paid, v.Remaining)
		if err == nil && v.Paid > 5000 {
			r.defect("Overpayment accepted against supplier bill: paid=%d exceeds total 5000", v.Paid)
		}
	case 104:
		id, _ := b7Bill(h, tid, uid, line5000)
		_, _ = b7PostBill(h, tid, uid, id)
		e1 := h.acct.RecordBillPayment(ctx, id, 5000, "2027-03-15", "bank", "1020")
		e2 := h.acct.RecordBillPayment(ctx, id, 5000, "2027-03-16", "bank", "1020")
		r.note("Duplicate supplier payment: first err=%v second err=%v", opsBoolErr(e1), opsBoolErr(e2))
		if e1 != nil || e2 == nil {
			r.defect("Duplicate supplier payment handling wrong: errs=%v/%v", e1, e2)
		}
	case 126:
		id, _ := b7Bill(h, tid, uid, line5000)
		_, _ = b7PostBill(h, tid, uid, id)
		rid, total, err := h.acct.CreatePaymentRun(ctx, accounting.PayRunInput{Number: "PR-001", RunDate: "2027-03-20", BankCode: "1020", Lines: []accounting.PayRunLineInput{{BillID: id, AmountCents: 1000}}})
		n := b3Num(h, tid, uid, `select count(*) from payment_runs where tenant_id=$1 and id=$2`, tid, rid)
		r.note("Payment run PR-001 draft created err=%v id=%s total=%d rows=%d", opsBoolErr(err), b3Short(rid, 8), total, n)
		if err != nil || total != 1000 || n != 1 {
			r.defect("Payment run creation wrong: err=%v total=%d rows=%d", err, total, n)
		}
	default:
		_, _ = b7Bill(h, tid, uid, line5000)
		r.note("AP scenario %s: bills=%d; required AP capability is not implemented beyond basic bill create/approve/post/pay", sp.ID, accCount(h, tid, uid, "bills"))
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", b7SectionGap(sp.Section))
	}
}

func b7AR(h *H, r *Res, sp B7Spec, tid, uid string, n int) {
	ctx := b3Ctx(tid, uid, "admin")
	line5000 := []accounting.DocLineInput{{Description: "Services", Quantity: "1", UnitCents: 5000, AccountCode: "4010"}}
	mkInv := func(send bool) (string, error) {
		return h.acct.CreateInvoice(ctx, "INV-001", "Customer One", "c@example.com", "2027-03-01", "2027-03-31", "test invoice", line5000, send)
	}
	switch n {
	case 1:
		p, err := h.acct.CreateParty(ctx, accounting.PartyInput{Kind: "customer", Name: "Customer One", Email: "c@example.com", TermsDays: 30})
		cnt := b3Num(h, tid, uid, `select count(*) from parties where tenant_id=$1 and id=$2`, tid, p.ID)
		r.note("Create customer err=%v id=%s rows=%d", opsBoolErr(err), b3Short(p.ID, 8), cnt)
		if err != nil || cnt != 1 {
			r.defect("Customer creation failed: err=%v rows=%d", err, cnt)
		}
	case 2:
		_, e1 := h.acct.CreateParty(ctx, accounting.PartyInput{Kind: "customer", Name: "Beta Ltd", TaxID: "CTIN-1"})
		_, e2 := h.acct.CreateParty(ctx, accounting.PartyInput{Kind: "customer", Name: "Beta Ltd", TaxID: "CTIN-1"})
		cnt := b3Num(h, tid, uid, `select count(*) from parties where tenant_id=$1 and name='Beta Ltd' and tax_id='CTIN-1'`, tid)
		r.note("Duplicate customer create err=%v/%v matching rows=%d", opsBoolErr(e1), opsBoolErr(e2), cnt)
		if e1 == nil && e2 == nil && cnt == 2 {
			r.defect("Duplicate customer accepted silently: no duplicate detection or review process")
		}
	case 3:
		p, err := h.acct.CreateParty(ctx, accounting.PartyInput{Kind: "customer", Name: "Terms Customer", TermsDays: 15})
		td := b3Num(h, tid, uid, `select terms_days from parties where tenant_id=$1 and id=$2`, tid, p.ID)
		r.note("Customer terms_days=15 stored=%d err=%v", td, opsBoolErr(err))
		if err != nil || td != 15 {
			r.defect("Customer terms not stored: err=%v terms=%d", err, td)
		}
	case 4:
		p, err := h.acct.CreateParty(ctx, accounting.PartyInput{Kind: "customer", Name: "Limited Customer", CreditLimitCents: 100000, CreditHold: true})
		cl := b3Num(h, tid, uid, `select credit_limit_cents from parties where tenant_id=$1 and id=$2`, tid, p.ID)
		ch := b3Num(h, tid, uid, `select case when credit_hold then 1 else 0 end from parties where tenant_id=$1 and id=$2`, tid, p.ID)
		r.note("Customer credit limit=100000 hold=true stored limit=%d hold=%d", cl, ch)
		if err != nil || cl != 100000 || ch != 1 {
			r.defect("Customer credit limit/hold not stored: limit=%d hold=%d", cl, ch)
		}
	case 19:
		id, err := mkInv(false)
		v, _ := h.acct.ListInvoices(ctx, "")
		st := b3Str(h, tid, uid, `select status from invoices where tenant_id=$1 and id=$2`, []any{tid, id})
		jn := accCount(h, tid, uid, "journals")
		r.note("Draft invoice created err=%v status=%s journals=%d invoices=%d", opsBoolErr(err), st, jn, len(v))
		if err != nil || st != "draft" || jn != 0 {
			r.defect("Draft invoice wrong: err=%v status=%s journals=%d", err, st, jn)
		}
	case 20:
		id, err := mkInv(true)
		st := b3Str(h, tid, uid, `select status from invoices where tenant_id=$1 and id=$2`, []any{tid, id})
		ar := b3Num(h, tid, uid, `select coalesce(sum(jl.debit_cents),0) from journal_lines jl join accounts a on a.id=jl.account_id where jl.tenant_id=$1 and a.code='1100'`, tid)
		rev := b3Num(h, tid, uid, `select coalesce(sum(jl.credit_cents),0) from journal_lines jl join accounts a on a.id=jl.account_id where jl.tenant_id=$1 and a.code='4010'`, tid)
		r.note("Sent invoice err=%v status=%s AR debit=%d revenue credit=%d", opsBoolErr(err), st, ar, rev)
		if err != nil || st != "sent" || ar != 5000 || rev != 5000 {
			r.defect("Sent invoice posting wrong: err=%v status=%s AR=%d revenue=%d", err, st, ar, rev)
		}
	case 21:
		_, e1 := mkInv(false)
		_, e2 := mkInv(false)
		r.note("Duplicate invoice number INV-001: first err=%v second err=%v", opsBoolErr(e1), opsBoolErr(e2))
		if e1 != nil || e2 == nil {
			r.defect("Duplicate invoice number handling wrong: errs=%v/%v", e1, e2)
		}
	case 22:
		id, err := h.acct.CreateInvoice(ctx, "INV-TAX", "Customer", "", "2027-03-01", "2027-03-31", "", []accounting.DocLineInput{{Description: "Taxed", Quantity: "1", UnitCents: 10000, TaxCents: 1500, AccountCode: "4010"}}, true)
		tax := b3Num(h, tid, uid, `select coalesce(sum(jl.credit_cents),0) from journal_lines jl join accounts a on a.id=jl.account_id where jl.tenant_id=$1 and a.code='2100' and jl.journal_id=(select journal_id from invoices where id=$2)`, tid, id)
		tot := b3Str(h, tid, uid, `select coalesce((select journal_id::text from invoices where id=$1),'')`, []any{id})
		r.note("Taxed invoice err=%v journal=%s tax payable credit=%d (expected 1500)", opsBoolErr(err), b3Short(tot, 8), tax)
		if err != nil || tax != 1500 {
			r.defect("Invoice tax posting wrong: err=%v taxCredit=%d want 1500", err, tax)
		}
	case 23:
		p, _ := h.acct.CreateParty(ctx, accounting.PartyInput{Kind: "customer", Name: "Low Limit Customer", CreditLimitCents: 100})
		_, err := h.acct.CreateInvoiceParty(ctx, "INV-LIMIT", "Low Limit Customer", "", p.ID, "2027-03-01", "2027-03-31", "", line5000, true)
		r.note("Customer credit limit=100; invoice total=5000 sent err=%v (expected hold/block or approval)", opsBoolErr(err))
		if err == nil {
			r.defect("Credit limit not enforced: invoice of 5000 sent to customer with credit limit 100")
		}
	case 24:
		p, _ := h.acct.CreateParty(ctx, accounting.PartyInput{Kind: "customer", Name: "Hold Customer", CreditHold: true})
		_, err := h.acct.CreateInvoiceParty(ctx, "INV-HOLD", "Hold Customer", "", p.ID, "2027-03-01", "2027-03-31", "", line5000, true)
		r.note("Customer credit_hold=true; invoice sent err=%v (expected block/flag)", opsBoolErr(err))
		if err == nil {
			r.defect("Credit hold not enforced: invoice sent for customer on credit hold")
		}
	case 25:
		_, err := mkInv(false)
		r.note("Draft invoice posted journals=%d err=%v (draft should not post)", accCount(h, tid, uid, "journals"), opsBoolErr(err))
		if err != nil || accCount(h, tid, uid, "journals") != 0 {
			r.defect("Draft invoice created a journal: journals=%d", accCount(h, tid, uid, "journals"))
		}
	case 55:
		id, _ := mkInv(true)
		err := h.acct.RecordInvoicePayment(ctx, id, 5000, "2027-03-15", "bank")
		paid := b3Num(h, tid, uid, `select coalesce(sum(amount_cents),0) from payments where tenant_id=$1 and invoice_id=$2 and kind='invoice_payment'`, tid, id)
		r.note("Full customer receipt 5000 err=%v payments=%d invoices=%d", opsBoolErr(err), paid, accCount(h, tid, uid, "invoices"))
		if err != nil || paid != 5000 {
			r.defect("Full customer receipt wrong: err=%v paid=%d", err, paid)
		}
	case 56:
		id, _ := mkInv(true)
		err := h.acct.RecordInvoicePayment(ctx, id, 2000, "2027-03-15", "bank")
		paid := b3Num(h, tid, uid, `select coalesce(sum(amount_cents),0) from payments where tenant_id=$1 and invoice_id=$2 and kind='invoice_payment'`, tid, id)
		r.note("Partial customer receipt 2000 of 5000 err=%v paid=%d remaining=%d", opsBoolErr(err), paid, 5000-paid)
		if err != nil || paid != 2000 {
			r.defect("Partial customer receipt wrong: err=%v paid=%d", err, paid)
		}
	case 57:
		id, _ := mkInv(true)
		err := h.acct.RecordInvoicePayment(ctx, id, 6000, "2027-03-15", "bank")
		paid := b3Num(h, tid, uid, `select coalesce(sum(amount_cents),0) from payments where tenant_id=$1 and invoice_id=$2 and kind='invoice_payment'`, tid, id)
		r.note("Overpayment 6000 on invoice 5000 err=%v paid=%d", opsBoolErr(err), paid)
		if err == nil && paid > 5000 {
			r.defect("Customer overpayment accepted: paid=%d exceeds invoice 5000", paid)
		}
	case 58:
		id, _ := mkInv(true)
		e1 := h.acct.RecordInvoicePayment(ctx, id, 5000, "2027-03-15", "bank")
		e2 := h.acct.RecordInvoicePayment(ctx, id, 5000, "2027-03-16", "bank")
		r.note("Duplicate receipt on paid invoice: first err=%v second err=%v", opsBoolErr(e1), opsBoolErr(e2))
		if e1 != nil || e2 == nil {
			r.defect("Duplicate customer receipt handling wrong: errs=%v/%v", e1, e2)
		}
	case 80:
		id, _ := mkInv(true)
		cn, err := h.acct.CreateCreditNote(ctx, accounting.CreditNoteInput{Number: "CN-001", InvoiceID: id, Customer: "Customer One", Reason: "return", IssueDate: "2027-03-10", Issue: true, Lines: []accounting.DocLineInput{{Description: "Credit", Quantity: "1", UnitCents: 5000, AccountCode: "4010"}}})
		st := b3Str(h, tid, uid, `select coalesce(status,'') from credit_notes where tenant_id=$1 and id=$2`, []any{tid, cn})
		r.note("Credit note against invoice err=%v id=%s status=%s", opsBoolErr(err), b3Short(cn, 8), st)
		if err != nil || st != "issued" {
			r.defect("Customer credit note issue failed: err=%v status=%s", err, st)
		}
	case 81:
		id, _ := mkInv(true)
		_, err := h.acct.CreateCreditNote(ctx, accounting.CreditNoteInput{Number: "CN-OVER", InvoiceID: id, Customer: "Customer One", Reason: "return", IssueDate: "2027-03-10", Issue: true, Lines: []accounting.DocLineInput{{Description: "Over credit", Quantity: "1", UnitCents: 6000, AccountCode: "4010"}}})
		r.note("Credit note 6000 against invoice 5000 err=%v (expected reject or cap)", opsBoolErr(err))
		if err == nil {
			r.defect("Credit note exceeds invoice value and was accepted: CN 6000 on invoice 5000")
		}
	case 82:
		id, _ := mkInv(true)
		err := h.acct.VoidInvoice(ctx, id)
		st := b3Str(h, tid, uid, `select status from invoices where tenant_id=$1 and id=$2`, []any{tid, id})
		rev := b3Num(h, tid, uid, `select count(*) from journals where tenant_id=$1 and status='reversed'`, tid)
		r.note("Void sent invoice err=%v status=%s reversed journals=%d", opsBoolErr(err), st, rev)
		if err != nil || st != "void" {
			r.defect("Invoice void failed or wrong status: err=%v status=%s", err, st)
		}
	case 96:
		_, _ = mkInv(true)
		aging, err := h.acct.Aging(ctx, "ar", "2027-04-30")
		r.note("Aging report kind=ar as-of 2027-04-30 err=%v buckets=%v", opsBoolErr(err), aging)
		if err != nil || len(aging) == 0 {
			r.defect("Aging report failed or empty: err=%v buckets=%v", err, aging)
		}
	default:
		_, _ = mkInv(true)
		r.note("AR scenario %s: invoices=%d; required AR capability is not implemented beyond basic customer/invoice/payment/credit-note/aging", sp.ID, accCount(h, tid, uid, "invoices"))
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", b7SectionGap(sp.Section))
	}
}

func b7EXP(h *H, r *Res, sp B7Spec, tid, uid string, n int) {
	ctx := b3Ctx(tid, uid, "admin")
	in := accounting.ExpenseInput{Number: "EXP-001", ClaimantName: "Staff One", ClaimDate: "2027-03-05", Lines: []accounting.ExpenseLineInput{{Description: "Travel", NetCents: 2500, AccountCode: "5010", ReceiptRef: "RCPT-1"}}}
	switch n {
	case 1:
		id, total, tax, err := h.acct.CreateExpense(ctx, in)
		st := b3Str(h, tid, uid, `select coalesce(status,'') from expense_claims where tenant_id=$1 and id=$2`, []any{tid, id})
		r.note("Expense claim created err=%v status=%s total=%d tax=%d", opsBoolErr(err), st, total, tax)
		if err != nil || total != 2500 || st == "" {
			r.defect("Expense claim creation wrong: err=%v total=%d status=%s", err, total, st)
		}
	case 2:
		_, _, _, e1 := h.acct.CreateExpense(ctx, in)
		_, _, _, e2 := h.acct.CreateExpense(ctx, in)
		n := b3Num(h, tid, uid, `select count(*) from expense_claims where tenant_id=$1 and number='EXP-001'`, tid)
		r.note("Duplicate expense claim number: first err=%v second err=%v rows=%d (duplicate detection expected if 2)", opsBoolErr(e1), opsBoolErr(e2), n)
		if e1 == nil && e2 == nil && n == 2 {
			r.defect("Duplicate expense claim number accepted with no duplicate-claim detection: rows=%d", n)
		}
	case 3:
		id, _, _, _ := h.acct.CreateExpense(ctx, in)
		approver := h.mkUser(tid, "manager")
		err := h.acct.ApproveExpense(b3Ctx(tid, approver, "manager"), id)
		st := b3Str(h, tid, uid, `select status from expense_claims where tenant_id=$1 and id=$2`, []any{tid, id})
		r.note("Approve expense claim err=%v status=%s", opsBoolErr(err), st)
		if err != nil || st != "approved" {
			r.defect("Expense approval failed: err=%v status=%s", err, st)
		}
	case 4:
		id, _, _, _ := h.acct.CreateExpense(ctx, in)
		approver := h.mkUser(tid, "manager")
		actx := b3Ctx(tid, approver, "manager")
		e1 := h.acct.ApproveExpense(actx, id)
		e2 := h.acct.PayExpense(actx, id, "2027-03-06", "bank", "1020")
		st := b3Str(h, tid, uid, `select status from expense_claims where tenant_id=$1 and id=$2`, []any{tid, id})
		jn := accCount(h, tid, uid, "journals")
		r.note("Approve then pay expense claim: approve err=%v pay err=%v status=%s journals=%d", opsBoolErr(e1), opsBoolErr(e2), st, jn)
		if e1 != nil || e2 != nil || st != "paid" || jn == 0 {
			r.defect("Expense payment failed: errs=%v/%v status=%s journals=%d", e1, e2, st, jn)
		}
	default:
		r.note("Expense scenario %s: no policy-limit/receipt-OCR/per-diem/multi-currency/partial-approval/reimbursement-batch capability exists beyond create/approve/pay", sp.ID)
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", b7SectionGap(sp.Section))
	}
}

func b7Cash(h *H, r *Res, sp B7Spec, tid, uid string, n int) {
	tabs := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('petty_cash','cash_counts','cash_drawers','imprest_floats')`)
	r.note("Petty cash/cash-management scenario %s: dedicated cash tables=%d; only generic bank reconciliation/cash accounts exist", sp.ID, tabs)
	accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
	r.note("%s", b7SectionGap(sp.Section))
}

func b7Bank(h *H, r *Res, sp B7Spec, tid, uid string, n int) {
	ctx := b3Ctx(tid, uid, "admin")
	if n == 1 {
		bid, _ := h.acct.CreateBankAccount(ctx, accounting.BankAccountInput{Code: "1020", Name: "Main Bank", Currency: "GMD", AccountCode: "1020"})
		lines := []accounting.BankLineInput{{Date: "2027-03-05", Text: "Customer receipt", Amount: 50000}}
		rec, sum, err := h.acct.ImportBankLines(ctx, bid, "2027-03-31", 50000, lines)
		r.note("Bank statement import bank=1020 lines=1 err=%v reconciliation=%s summary=%v", opsBoolErr(err), b3Short(rec, 8), sum)
		if err != nil || rec == "" {
			r.defect("Basic bank feed/statement import failed: err=%v", err)
		}
		return
	}
	r.note("Bank feed scenario %s: bank statement/reconciliation tables exist; automated rule matching, duplicate feed detection, tolerance, FX fee and exception workflow are not implemented", sp.ID)
	accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
	r.note("%s", b7SectionGap(sp.Section))
}

func b7Tax(h *H, r *Res, sp B7Spec, tid, uid string, n int) {
	ctx := b3Ctx(tid, uid, "admin")
	switch n {
	case 1:
		_, err := h.acct.CreateTaxCode(ctx, accounting.TaxCode{Code: "VAT15", Name: "VAT 15%", RateBPS: 1500, OutputAccount: "2100", InputAccount: "1200"})
		cnt := b3Num(h, tid, uid, `select count(*) from tax_codes where tenant_id=$1 and code='VAT15'`, tid)
		r.note("Create tax code VAT15 rate=15%% err=%v rows=%d", opsBoolErr(err), cnt)
		if err != nil || cnt != 1 {
			r.defect("Tax code creation failed: err=%v rows=%d", err, cnt)
		}
	case 2:
		_, _ = h.acct.CreateTaxCode(ctx, accounting.TaxCode{Code: "VAT15", Name: "VAT 15%", RateBPS: 1500, OutputAccount: "2100", InputAccount: "1200"})
		out, err := h.acct.ComputeTax(ctx, accounting.TaxComputeIn{TaxCodeCode: "VAT15", AmountCents: 10000, Inclusive: false})
		r.note("Exclusive tax compute 10000 @15%% err=%v net=%d tax=%d gross=%d (expected 10000/1500/11500)", opsBoolErr(err), out.NetCents, out.TaxCents, out.GrossCents)
		if err != nil || out.TaxCents != 1500 || out.GrossCents != 11500 {
			r.defect("Exclusive tax computation wrong: err=%v tax=%d gross=%d", err, out.TaxCents, out.GrossCents)
		}
	case 3:
		_, _ = h.acct.CreateTaxCode(ctx, accounting.TaxCode{Code: "VAT15", Name: "VAT 15%", RateBPS: 1500, OutputAccount: "2100", InputAccount: "1200"})
		out, err := h.acct.ComputeTax(ctx, accounting.TaxComputeIn{TaxCodeCode: "VAT15", AmountCents: 11500, Inclusive: true})
		r.note("Inclusive tax compute 11500 @15%% err=%v net=%d tax=%d gross=%d (expected 10000/1500/11500)", opsBoolErr(err), out.NetCents, out.TaxCents, out.GrossCents)
		if err != nil || out.NetCents != 10000 || out.TaxCents != 1500 {
			r.defect("Inclusive tax computation wrong: err=%v net=%d tax=%d", err, out.NetCents, out.TaxCents)
		}
	default:
		r.note("Tax scenario %s: basic tax code calc exists; jurisdiction rules, exemptions, VAT returns, withholding, reverse charge and multi-currency tax are not implemented", sp.ID)
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", b7SectionGap(sp.Section))
	}
}

func b7Agent(h *H, r *Res, sp B7Spec, tid, uid string, n int) {
	agentUID := h.mkUser(tid, "manager")
	actx := ctxAgent(tid, agentUID, "manager")
	switch n {
	case 1:
		_, _, err := h.acct.PostJournal(actx, "2027-03-05", "agent post", "manual", "", "", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 100}, {AccountCode: "4010", CreditCents: 100}})
		r.note("Agent-actor PostJournal err=%v; block works (agent cannot post)", opsBoolErr(err))
		if err == nil {
			r.defect("Agent actor posted a journal")
		}
	case 2:
		_, err := h.acct.CreateInvoice(actx, "INV-AG", "Customer", "", "2027-03-01", "2027-03-31", "", []accounting.DocLineInput{{Description: "Agent", Quantity: "1", UnitCents: 100}}, true)
		r.note("Agent-actor send invoice err=%v; block works (agent cannot issue/send invoice)", opsBoolErr(err))
		if err == nil {
			r.defect("Agent actor sent an invoice")
		}
	case 3:
		_, _, err := h.acct.CreatePaymentRun(actx, accounting.PayRunInput{Number: "PR-AG", RunDate: "2027-03-05", BankCode: "1020", Lines: []accounting.PayRunLineInput{{BillID: "00000000-0000-0000-0000-000000000000", AmountCents: 100}}})
		r.note("Agent-actor CreatePaymentRun err=%v; block works (agent cannot pay)", opsBoolErr(err))
		if err == nil {
			r.defect("Agent actor created a payment run")
		}
	default:
		r.note("Agent scenario %s: accounting agent backend workflows (proposal/review/explanation/audit) are not implemented; agent posting/invoice/payment actions are blocked by guards", sp.ID)
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", b7SectionGap(sp.Section))
	}
}

func b7XAP(h *H, r *Res, sp B7Spec, tid, uid string, n int) {
	ctx := b3Ctx(tid, uid, "admin")
	switch n {
	case 1:
		t2 := h.newTenant("B7 second org", "GM", "GMD")
		u2 := h.mkUser(t2, "admin")
		accChart(h, t2, u2)
		_, _ = h.acct.CreateParty(ctx, accounting.PartyInput{Kind: "vendor", Name: "Org1 Supplier"})
		_, _ = h.acct.CreateParty(b3Ctx(t2, u2, "admin"), accounting.PartyInput{Kind: "vendor", Name: "Org2 Supplier"})
		c1 := b3Num(h, tid, uid, `select count(*) from parties where tenant_id=$1`, tid)
		c2 := b3Num(h, t2, u2, `select count(*) from parties where tenant_id=$1`, t2)
		r.note("Two-organisation AP/AR isolation: org1 suppliers=%d org2 suppliers=%d", c1, c2)
		if c1 != 1 || c2 != 1 {
			r.defect("Multi-organisation party isolation failed: counts=%d/%d", c1, c2)
		}
	default:
		r.note("Cross-module/multi-organisation scenario %s: no end-to-end AP/AR/procurement/payroll integration or intercompany settlement workflow exists; tenant isolation and generic journals are available", sp.ID)
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", b7SectionGap(sp.Section))
	}
}
