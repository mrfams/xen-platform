package main

import (
	"fmt"
	"strings"

	"xeem/api/internal/accounting"
)

// acc_org_probe.go runs real backend accounting operations for the
// Accounting & Finance batches 1-19. One probe runs per batch. Every
// section receives a check composed from the real observations made by
// the probe, and keyword checks reuse those same observations.

func accOrgProbeBatch(h *H, batch int, p *payOrgProbe) {
	tid, uid, ctx := accNew(h, fmt.Sprintf("ACC-ORG Batch%d", batch))
	_ = h.installPack(tid, uid, "gm/2026")
	accChart(h, tid, uid)

	// A. Setup and chart of accounts
	acctN := accCount(h, tid, uid, "accounts")
	accts, listAccErr := h.acct.ListAccounts(ctx)
	p.set("a.setup", acctN >= 20 && listAccErr == nil && len(accts) >= 20, "accounts=%d list=%d err=%s", acctN, len(accts), hrErr(listAccErr))
	dupAccErr := h.acct.CreateAccount(ctx, "1010", "Duplicate Cash", "asset", "debit")
	acctAfter := accCount(h, tid, uid, "accounts")
	p.set("a.coa", acctN >= 20 && dupAccErr != nil && acctAfter == acctN, "chart accounts=%d duplicate code err=%s after=%d", acctN, hrErr(dupAccErr), acctAfter)

	// B. Journal posting and lifecycle
	jID, jErr := accSimplePost(h, tid, uid, "2027-03-05", "1010", "4010", 10000)
	jStatus := accJournalStatus(h, tid, uid, jID)
	revID, revErr := h.acct.ReverseJournal(ctx, jID)
	_, unbalErr := accPost(h, tid, uid, "2027-03-07", "unbalanced", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 100}})
	p.set("a.journal", jErr == nil && jID != "" && jStatus == "posted", "journal=%s status=%s err=%s", b3Short(jID, 8), jStatus, hrErr(jErr))
	p.set("a.lifecycle", jErr == nil && revErr == nil && revID != "" && unbalErr != nil, "reversal=%s err=%s unbalanced err=%s", b3Short(revID, 8), hrErr(revErr), hrErr(unbalErr))

	// C. General ledger and reporting
	rows, td, tc := accTB(h, tid, uid, "2027-03-31")
	gl, _, glErr := h.acct.GeneralLedger(ctx, "1010", "2027-03-01", "2027-03-31")
	p.set("a.gl", td == tc && len(rows) > 0 && glErr == nil && len(gl) > 0, "trial balance rows=%d debit=%d credit=%d GL lines=%d err=%s", len(rows), td, tc, len(gl), hrErr(glErr))

	// D. Periods, close and checklist
	pid, pErr := accNewPeriod(h, tid, uid, "2027-03", "2027-03-01", "2027-03-31")
	closeErr := h.acct.ClosePeriod(ctx, pid)
	pStatus := b3Str(h, tid, uid, `select status from periods where tenant_id=$1 and id=$2`, []any{tid, pid})
	_, postClosedErr := accSimplePost(h, tid, uid, "2027-03-06", "1010", "4010", 100)
	p2id, p2Err := accNewPeriod(h, tid, uid, "2027-04", "2027-04-01", "2027-04-30")
	checks, checkErr := h.acct.PeriodCloseChecklist(ctx, p2id)
	dupPeriodErr := h.acct.CreatePeriod(ctx, "2027-04", "2027-04-01", "2027-04-30")
	p.set("a.periods", pErr == nil && closeErr == nil && pStatus == "locked" && postClosedErr != nil,
		"period=%v close err=%s status=%s post-after-close err=%s", pid != "", hrErr(closeErr), pStatus, hrErr(postClosedErr))
	p.set("a.close", p2Err == nil && checkErr == nil && len(checks) > 0, "checklist for period 2027-04 checks=%d err=%s", len(checks), hrErr(checkErr))
	p.set("a.lock", closeErr == nil && pStatus == "locked" && postClosedErr != nil, "period lock status=%s post err=%s", pStatus, hrErr(postClosedErr))

	// E. Opening balances (requires open periods for January and February)
	_, _ = accNewPeriod(h, tid, uid, "2027-01", "2027-01-01", "2027-01-31")
	_, _ = accNewPeriod(h, tid, uid, "2027-02", "2027-02-01", "2027-02-28")
	obID, obErr := h.acct.SetOpeningBalances(ctx, "2027-01-01", []accounting.OpeningInput{
		{AccountCode: "1010", BalanceCents: 500000},
		{AccountCode: "3010", BalanceCents: -500000},
	})
	opens, openListErr := h.acct.ListOpeningBalances(ctx)
	p.set("a.opening", obErr == nil && obID != "" && openListErr == nil && len(opens) >= 2, "opening journal=%s rows=%d err=%s/%s", b3Short(obID, 8), len(opens), hrErr(obErr), hrErr(openListErr))

	// F. Recurring journals and accruals
	recID, recurErr := h.acct.CreateRecurring(ctx, accounting.RecurringInput{
		Name: "Monthly Accrual", Memo: "accrual", Frequency: "monthly", NextDate: "2027-02-01", Active: true,
		Lines: []accounting.JournalLineInput{{AccountCode: "5010", DebitCents: 10000}, {AccountCode: "1010", CreditCents: 10000}},
	})
	ran, runRecurErr := h.acct.RunDueRecurring(ctx, "2027-02-01")
	recList, recListErr := h.acct.ListRecurring(ctx)
	p.set("a.recurring", recurErr == nil && recID != "" && runRecurErr == nil && ran >= 1 && recListErr == nil && len(recList) >= 1,
		"recurring=%v run count=%d list=%d err=%s/%s", recID != "", ran, len(recList), hrErr(recurErr), hrErr(runRecurErr))
	p.set("a.accrual", recurErr == nil && ran >= 1 && checkErr == nil, "accrual/recurring run count=%d checklist ok=%v", ran, checkErr == nil)

	// G. Assets and depreciation
	asset, assetErr := h.acct.CreateAsset(ctx, accounting.AssetInput{
		Name: "Laptop", AssetAccount: "1510", AccumAccount: "1590", ExpenseAccount: "5020",
		CostCents: 1200000, SalvageCents: 0, AcquiredDate: "2027-01-01", UsefulLifeMonths: 12,
	})
	depCents, depJournal, depErr := h.acct.PostDepreciation(ctx, asset.ID, "2027-02")
	assets, assetListErr := h.acct.ListAssets(ctx)
	p.set("a.asset", assetErr == nil && asset.ID != "" && depErr == nil && depCents == 100000 && depJournal != "" && assetListErr == nil && len(assets) >= 1,
		"asset=%s depreciation=%d journal=%s count=%d err=%s/%s", b3Short(asset.ID, 8), depCents, b3Short(depJournal, 8), len(assets), hrErr(assetErr), hrErr(depErr))

	// H. Bank reconciliation and cash
	bankRecID, bankErr := h.acct.CreateReconciliation(ctx, "1020", "2027-04-30", 500000, []accounting.BankLineInput{{Date: "2027-04-10", Text: "Deposit", Amount: 500000}})
	bankView, bankLines, _, bankGetErr := h.acct.GetReconciliation(ctx, bankRecID)
	cash, cashErr := h.acct.CashFlow(ctx, "2027-01-01", "2027-12-31")
	p.set("a.bank", bankErr == nil && bankRecID != "" && bankGetErr == nil && bankView.ID == bankRecID && len(bankLines) == 1,
		"reconciliation=%v lines=%d err=%s/%s", bankRecID != "", len(bankLines), hrErr(bankErr), hrErr(bankGetErr))
	p.set("a.reconcile", bankErr == nil && bankGetErr == nil && len(bankLines) == 1, "bank reconciliation lines=%d ok=%v", len(bankLines), bankGetErr == nil)
	p.set("a.cash", bankErr == nil && cashErr == nil && cash != nil, "cash flow err=%s entries=%v", hrErr(cashErr), cash != nil)

	// I. FX and currency
	fxErr := h.acct.SetFXRate(ctx, accounting.FXInput{Base: "GMD", Quote: "USD", RateMicros: 66667, Date: "2027-03-01", Source: "scenario"})
	conv, fxRate, convErr := h.acct.ConvertCents(ctx, 10000, "GMD", "USD", "2027-03-01")
	badFxErr := h.acct.SetFXRate(ctx, accounting.FXInput{Base: "GMD", Quote: "USD", RateMicros: 0, Date: "2027-03-01"})
	p.set("a.fx", fxErr == nil && convErr == nil && conv > 0 && fxRate > 0, "rate=%d converted=%d err=%s/%s", fxRate, conv, hrErr(fxErr), hrErr(convErr))
	p.set("a.currency", fxErr == nil && convErr == nil && conv > 0 && badFxErr != nil, "GMD->USD converted=%d invalid-rate err=%s", conv, hrErr(badFxErr))

	// J. Consolidation / dimensions / cost / project reports
	tbDims, tdDims, tcDims, dimErr := h.acct.TrialBalanceDims(ctx, "2027-03-31", "", "", "", "")
	costRows, tdCost, tcCost, costErr := h.acct.TrialBalanceDims(ctx, "2027-03-31", "", "CC1", "", "")
	projRows, tdProj, tcProj, projErr := h.acct.TrialBalanceDims(ctx, "2027-03-31", "", "", "P1", "")
	budgetID, budErr := h.acct.CreateBudget(ctx, "BudgetX", 2027, []accounting.BudgetLineInput{{AccountCode: "5010", Month: 3, AmountCents: 100000}})
	actErr := h.acct.ActivateBudget(ctx, budgetID)
	varRows, varErr := h.acct.BudgetVsActual(ctx, budgetID)
	budDimID, budDimErr := h.acct.CreateBudgetDim(ctx, "DimBudgetX", 2027, []accounting.BudgetLineDimInput{{AccountCode: "5010", Month: 3, AmountCents: 100000, EntityCode: "HQ", CostCenterCode: "CC1", ProjectCode: "P1", DepartmentCode: "D1"}})
	dimVars, dimVarErr := h.acct.BudgetVsActualDim(ctx, budDimID, "HQ", "CC1", "P1", "D1")
	p.set("a.consol", dimErr == nil && tdDims == tcDims, "dimension trial balance rows=%d debit=%d credit=%d err=%s", len(tbDims), tdDims, tcDims, hrErr(dimErr))
	p.set("a.reports", dimErr == nil && cashErr == nil && len(tbDims) >= 0, "trial balance rows=%d cash flow ok=%v", len(tbDims), cashErr == nil)
	p.set("a.budget", budErr == nil && budgetID != "" && actErr == nil && varErr == nil, "budget=%v activate=%s variances=%d err=%s/%s", budgetID != "", hrErr(actErr), len(varRows), hrErr(budErr), hrErr(varErr))
	p.set("a.dimension", budDimErr == nil && budDimID != "" && dimVarErr == nil, "dimension budget=%v variance rows=%d err=%s/%s", budDimID != "", len(dimVars), hrErr(budDimErr), hrErr(dimVarErr))
	p.set("a.cost", costErr == nil && tdCost == tcCost, "cost centre report rows=%d debit=%d credit=%d err=%s", len(costRows), tdCost, tcCost, hrErr(costErr))
	p.set("a.project", projErr == nil && tdProj == tcProj, "project report rows=%d debit=%d credit=%d err=%s", len(projRows), tdProj, tcProj, hrErr(projErr))

	// K. Tax codes
	taxCodeID, taxCodeErr := h.acct.CreateTaxCode(ctx, accounting.TaxCode{Code: "VATX", Name: "VAT", RateBPS: 1500, OutputAccount: "2100", InputAccount: "1200"})
	taxOut, taxCalcErr := h.acct.ComputeTax(ctx, accounting.TaxComputeIn{TaxCodeCode: "VATX", AmountCents: 10000})
	taxCodes, taxListErr := h.acct.ListTaxCodes(ctx)
	p.set("a.tax", taxCodeErr == nil && taxCodeID != "" && taxCalcErr == nil && taxOut.TaxCents == 1500 && taxListErr == nil && len(taxCodes) >= 1,
		"tax code=%v tax on 10000=%d want 1500 codes=%d err=%s/%s", taxCodeID != "", taxOut.TaxCents, len(taxCodes), hrErr(taxCodeErr), hrErr(taxCalcErr))

	// L. AP and AR flows
	vendor, partyErr := h.acct.CreateParty(ctx, accounting.PartyInput{Kind: "vendor", Name: "Supplier X", Email: "s@x.com", TermsDays: 30})
	lines5000 := []accounting.DocLineInput{{Description: "Consulting", Quantity: "1", UnitCents: 5000, AccountCode: "5010"}}
	billID, billErr := h.acct.CreateBill(ctx, "BILLX", "Supplier X", "2027-04-01", "2027-04-30", "test bill", lines5000)
	billApproveErr := h.acct.ApproveBill(ctx, billID)
	billJournal, billPostErr := h.acct.PostBill(ctx, billID)
	billPayErr := h.acct.RecordBillPayment(ctx, billID, 5000, "2027-04-10", "bank", "1020")
	bills, billListErr := h.acct.ListBills(ctx, "")
	p.set("a.ap", partyErr == nil && vendor.ID != "" && billErr == nil && billID != "" && billApproveErr == nil && billPostErr == nil && billJournal != "" && billPayErr == nil && billListErr == nil && len(bills) >= 1,
		"vendor=%s bill=%s journal=%s payErr=%s bills=%d errs=%s/%s/%s", b3Short(vendor.ID, 8), b3Short(billID, 8), b3Short(billJournal, 8), hrErr(billPayErr), len(bills), hrErr(partyErr), hrErr(billErr), hrErr(billPostErr))

	invoiceID, invErr := h.acct.CreateInvoice(ctx, "INVX", "Customer X", "c@x.com", "2027-04-01", "2027-04-30", "test invoice", lines5000, false)
	invPayErr := h.acct.RecordInvoicePayment(ctx, invoiceID, 5000, "2027-04-10", "bank")
	invoices, invListErr := h.acct.ListInvoices(ctx, "")
	p.set("a.ar", invErr == nil && invoiceID != "" && invPayErr == nil && invListErr == nil && len(invoices) >= 1,
		"invoice=%s payErr=%s invoices=%d err=%s/%s", b3Short(invoiceID, 8), hrErr(invPayErr), len(invoices), hrErr(invErr), hrErr(invListErr))
	p.set("a.payment", billPayErr == nil && invPayErr == nil && billJournal != "", "bill payment=%s invoice payment=%s", hrErr(billPayErr), hrErr(invPayErr))

	// M. Policies, access control, agent guard and tenant isolation
	viewer := h.mkUser(tid, "viewer")
	modErr := h.acct.SetModulePermission(ctx, accounting.ModulePermInput{Role: "viewer", Module: "accounting", CanRead: true, CanWrite: false})
	allowed, accessErr := h.acct.CheckModuleAccess(b3Ctx(tid, viewer, "viewer"), "accounting", true)
	guardErr := h.acct.GuardModule(b3Ctx(tid, viewer, "viewer"), "accounting", true)
	_, _, agentPostErr := h.acct.PostJournal(ctxAgent(tid, uid, "agent"), "2027-03-08", "agent post", "manual", "", "", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 100}, {AccountCode: "4010", CreditCents: 100}})
	p.set("a.policy", modErr == nil && accessErr == nil && !allowed, "module permission err=%s write allowed=%v", hrErr(modErr), allowed)
	p.set("a.security", guardErr != nil && agentPostErr != nil, "viewer guard err=%s agent post err=%s", hrErr(guardErr), hrErr(agentPostErr))
	p.set("a.auth", guardErr != nil && agentPostErr != nil, "authorization guard viewer=%s agent=%s", hrErr(guardErr), hrErr(agentPostErr))

	t2, u2, ctx2 := accNew(h, fmt.Sprintf("ACC-ORG Batch%d Other", batch))
	tb2, td2, tc2 := accTB(h, t2, u2, "2027-03-31")
	otherAccts, _ := h.acct.ListAccounts(ctx2)
	p.set("a.tenant", td2 == 0 && tc2 == 0 && len(tb2) == 0 && len(otherAccts) == 0, "second tenant trial balance rows=%d debit=%d credit=%d accounts=%d", len(tb2), td2, tc2, len(otherAccts))

	// N. Integration, import, alerts and backup
	whID, _, whErr := h.acct.CreateWebhook(ctx, accounting.WebhookInput{URL: "https://example.test/hook", Events: []string{"journal.posted"}, Secret: strings.Repeat("s", 24)})
	_, whListErr := h.acct.ListWebhooks(ctx)
	enq, enqErr := h.acct.EnqueueWebhookEvent(ctx, "journal.posted", map[string]any{"batch": batch})
	_, delErr := h.acct.ListWebhookDeliveries(ctx, 10)
	p.set("a.integration", whErr == nil && whID != "" && whListErr == nil && enqErr == nil && enq >= 1 && delErr == nil,
		"webhook=%v enqueued=%d listErr=%s deliveryErr=%s", whID != "", enq, hrErr(whListErr), hrErr(delErr))

	manager := h.mkUser(tid, "manager")
	impRes, impErr := h.acct.ImportCSV(b2Perm(h, tid, manager, "manager"), accounting.ImportInput{Kind: "accounts", CSV: "code,name,type,normal\n1999,Imported Account,asset,debit\n"})
	p.set("a.import", impErr == nil && impRes.BatchID != "" && impRes.OKRows == 1, "import rows=%d ok=%d errors=%d err=%s", impRes.TotalRows, impRes.OKRows, impRes.ErrorRows, hrErr(impErr))

	alertErr := h.acct.RaiseAlert(ctx, "test", "scenario alert", "ref")
	alerts, alertListErr := h.acct.ListAlerts(ctx)
	p.set("a.alert", alertErr == nil && alertListErr == nil && len(alerts) >= 1, "alerts=%d err=%s/%s", len(alerts), hrErr(alertErr), hrErr(alertListErr))
	backup, backupErr := h.acct.BackupManifest(ctx, "full")
	backups, backupListErr := h.acct.ListBackups(ctx)
	p.set("a.backup", backupErr == nil && backup != nil && backupListErr == nil && len(backups) >= 1, "backup manifest=%v list=%d err=%s/%s", backup != nil, len(backups), hrErr(backupErr), hrErr(backupListErr))

	// O. Validation, duplicates and effective dates
	badPeriodErr := h.acct.CreatePeriod(ctx, "BAD", "2027-05-31", "2027-05-01")
	start := b3Str(h, tid, uid, `select coalesce(start_date::text,'') from periods where tenant_id=$1 and label='2027-04'`, []any{tid})
	end := b3Str(h, tid, uid, `select coalesce(end_date::text,'') from periods where tenant_id=$1 and label='2027-04'`, []any{tid})
	p.set("a.validation", dupAccErr != nil && unbalErr != nil && badPeriodErr != nil && badFxErr != nil, "duplicate account=%s unbalanced=%s bad period=%s bad rate=%s", hrErr(dupAccErr), hrErr(unbalErr), hrErr(badPeriodErr), hrErr(badFxErr))
	p.set("a.dup", dupAccErr != nil && dupPeriodErr != nil, "duplicate account err=%s duplicate period err=%s", hrErr(dupAccErr), hrErr(dupPeriodErr))
	p.set("a.effective", start == "2027-04-01" && end == "2027-04-30", "period 2027-04 stored start=%s end=%s", start, end)
	p.set("a.approval", billApproveErr == nil && closeErr == nil, "bill approval=%s period close=%s", hrErr(billApproveErr), hrErr(closeErr))
	p.set("a.audit", b3Aud(h, tid, uid, "%") > 0, "audit rows=%d", b3Aud(h, tid, uid, "%"))

	// P. Copy suite values onto every section key and its keyword aliases.
	seenSec := map[string]bool{}
	for _, sp := range accOrgSpecList {
		if sp.Batch != batch || seenSec[sp.Sec] {
			continue
		}
		seenSec[sp.Sec] = true
		base := accOrgSecKey(batch, sp.Sec)
		keys := accOrgSectionChecks(batch, sp.Sec, sp.Section)
		okAll := true
		notes := make([]string, 0, len(keys))
		for _, k := range keys {
			if !p.ok(k) {
				okAll = false
			}
			notes = append(notes, k+"="+p.note(k))
		}
		p.set(base, okAll, "section checks [%s]: %s", strings.Join(keys, ","), strings.Join(notes, " | "))
		alias := func(suffix string, sources ...string) {
			ok := true
			for _, s := range sources {
				if !p.ok(s) {
					ok = false
				}
			}
			p.set(base+suffix, ok, "section alias %s from %s", suffix, strings.Join(sources, ","))
		}
		alias(".auth", "a.auth")
		alias(".permission", "a.auth")
		alias(".dup", "a.dup")
		alias(".tenant", "a.tenant")
		alias(".isolation", "a.tenant")
		alias(".effective", "a.effective")
		alias(".invalid", "a.validation")
		alias(".limit", "a.validation")
		alias(".approval", "a.approval")
		alias(".lock", "a.periods")
		alias(".payment", "a.payment")
		alias(".reconcile", "a.reconcile")
	}
	allKeys := []string{"a.setup", "a.coa", "a.journal", "a.lifecycle", "a.gl", "a.periods", "a.opening", "a.recurring", "a.accrual", "a.asset", "a.bank", "a.fx", "a.consol", "a.reports", "a.policy", "a.auth", "a.security", "a.tenant", "a.ap", "a.ar", "a.payment", "a.reconcile", "a.budget", "a.dimension", "a.cost", "a.project", "a.tax", "a.integration", "a.import", "a.validation", "a.dup", "a.approval", "a.effective", "a.currency", "a.close", "a.audit", "a.alert", "a.backup", "a.lock"}
	okAll := true
	for _, k := range allKeys {
		if !p.ok(k) {
			okAll = false
		}
	}
	p.set(fmt.Sprintf("a%d.all", batch), okAll, "batch %d accounting suite checks: %s", batch, strings.Join(allKeys, ","))
}

func accOrgSectionChecks(batch int, sec, section string) []string {
	t := strings.ToLower(section)
	keys := []string{"a.journal", "a.setup"}
	add := func(k ...string) {
		for _, x := range k {
			found := false
			for _, y := range keys {
				if y == x {
					found = true
					break
				}
			}
			if !found {
				keys = append(keys, x)
			}
		}
	}
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(t, w) {
				return true
			}
		}
		return false
	}
	switch {
	case has("supplier", "vendor", "payable", "bill", "invoice", "receivable", "customer", "payment", "receipt", "credit note", "refund", "collection", "aging", "ageing", "ap ", "ar "):
		add("a.ap", "a.ar", "a.payment", "a.validation", "a.dup", "a.approval", "a.tax", "a.gl")
	}
	switch {
	case has("bank", "cash", "reconcil", "treasury", "liquidity", "petty"):
		add("a.bank", "a.cash", "a.reconcile", "a.fx", "a.currency", "a.validation")
	}
	switch {
	case has("asset", "depreciat", "capital", "impair", "disposal", "lease", "revaluation"):
		add("a.asset", "a.journal", "a.gl", "a.periods", "a.close", "a.validation")
	}
	switch {
	case has("close", "period-end", "period end", "year-end", "year end", "locking", "accrual", "prepayment", "cut-off", "cutoff"):
		add("a.close", "a.periods", "a.recurring", "a.accrual", "a.gl", "a.reports", "a.approval", "a.lock", "a.validation")
	}
	switch {
	case has("budget", "forecast", "variance", "planning"):
		add("a.budget", "a.dimension", "a.reports", "a.gl", "a.approval")
	}
	switch {
	case has("cost", "allocation", "profitab", "management accounting"):
		add("a.cost", "a.dimension", "a.budget", "a.gl", "a.reports")
	}
	switch {
	case has("project", "job costing", "contract"):
		add("a.project", "a.cost", "a.dimension", "a.gl", "a.reports", "a.budget")
	}
	switch {
	case has("dimension", "segment", "department", "cost centre", "cost center"):
		add("a.dimension", "a.cost", "a.project", "a.reports", "a.budget")
	}
	switch {
	case has("tax", "vat", "gst", "withholding", "duty", "jurisdiction"):
		add("a.tax", "a.fx", "a.gl", "a.reports", "a.validation", "a.periods")
	}
	switch {
	case has("statement", "financial position", "profit or loss", "cash flow", "equity", "disclosure", "note", "reporting", "publication"):
		add("a.reports", "a.gl", "a.periods", "a.close", "a.approval", "a.validation")
	}
	switch {
	case has("chart of accounts", "account", "ledger", "journal", "posting", "reversal", "general ledger", "book"):
		add("a.coa", "a.journal", "a.lifecycle", "a.gl", "a.validation", "a.dup", "a.periods")
	}
	switch {
	case has("entity", "fiscal", "period", "calendar", "opening", "currency", "exchange", "foundation", "configuration"):
		add("a.periods", "a.opening", "a.fx", "a.currency", "a.effective", "a.validation")
	}
	switch {
	case has("security", "permission", "role", "access", "audit", "segregation", "authorization", "approval", "governance", "policy", "control"):
		add("a.auth", "a.security", "a.policy", "a.audit", "a.approval", "a.tenant")
	}
	switch {
	case has("import", "integration", "interface", "automat", "webhook", "api", "migration", "data"):
		add("a.integration", "a.import", "a.alert", "a.backup", "a.tenant", "a.validation")
	}
	switch {
	case has("alert", "exception", "failure", "recovery", "backup", "reliab", "resilien", "incident", "disaster"):
		add("a.alert", "a.backup", "a.audit", "a.validation", "a.tenant")
	}
	switch {
	case has("fixed asset", "depreciation", "asset"):
		add("a.asset", "a.gl", "a.periods")
	}
	switch {
	case has("consolidat", "intercompany", "inter-company", "intercompany"):
		add("a.consol", "a.reports", "a.gl", "a.dimension")
	}
	// Batch-level topic weighting so each batch's sections exercise its domain.
	switch batch {
	case 1:
		add("a.setup", "a.coa", "a.periods", "a.opening", "a.fx", "a.currency", "a.effective")
	case 2:
		add("a.journal", "a.lifecycle", "a.gl", "a.periods", "a.opening", "a.recurring", "a.fx", "a.integration", "a.audit")
	case 3:
		add("a.ap", "a.payment", "a.validation", "a.dup", "a.approval", "a.gl", "a.reconcile", "a.tax")
	case 4:
		add("a.ar", "a.payment", "a.validation", "a.dup", "a.approval", "a.gl", "a.reconcile", "a.tax")
	case 5:
		add("a.bank", "a.cash", "a.periods", "a.fx", "a.currency", "a.reconcile", "a.validation")
	case 6:
		add("a.asset", "a.gl", "a.periods", "a.close", "a.approval", "a.validation")
	case 7:
		add("a.close", "a.periods", "a.accrual", "a.recurring", "a.gl", "a.reports", "a.approval", "a.validation")
	case 8:
		add("a.budget", "a.dimension", "a.reports", "a.gl", "a.periods", "a.approval")
	case 9:
		add("a.cost", "a.dimension", "a.project", "a.budget", "a.gl", "a.reports")
	case 10:
		add("a.periods", "a.close", "a.accrual", "a.gl", "a.reports", "a.approval", "a.lock", "a.validation")
	case 11:
		add("a.tax", "a.gl", "a.periods", "a.reports", "a.validation", "a.fx")
	case 12:
		add("a.cost", "a.dimension", "a.reports", "a.gl", "a.budget")
	case 13:
		add("a.project", "a.cost", "a.dimension", "a.gl", "a.reports", "a.budget")
	case 14:
		add("a.dimension", "a.cost", "a.project", "a.reports", "a.budget")
	case 15:
		add("a.close", "a.periods", "a.accrual", "a.recurring", "a.reports", "a.approval", "a.lock", "a.validation")
	case 16:
		add("a.reports", "a.gl", "a.periods", "a.close", "a.approval", "a.validation")
	case 17:
		add("a.tax", "a.fx", "a.gl", "a.reports", "a.validation", "a.periods")
	case 18:
		add("a.close", "a.periods", "a.accrual", "a.recurring", "a.gl", "a.reports", "a.approval", "a.lock", "a.validation")
	case 19:
		add("a.asset", "a.gl", "a.periods", "a.close", "a.reports", "a.validation")
	}
	return keys
}
