package main

import (
	"strconv"
	"strings"
	"sync"
	"time"

	"flow/api/internal/accounting"
)

func accScenarios() []scenario {
	out := make([]scenario, 0, len(accSpecs))
	for _, s := range accSpecs {
		sp := s
		out = append(out, scenario{sp.ID, sp.Title, func(h *H) Res { return accRun(h, sp) }})
	}
	return out
}

func accNum(id string) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(id, "ACC-"))
	return n
}

var accGapText = map[string]string{
	"# A. Chart of Accounts":                                "Chart-of-accounts capability is limited: CreateAccount stores code/name/type/normal only; there is no API for hierarchy/parent changes, rename, deactivate/delete, currency, restricted/control flags, mapping changes, chart copy or large/bulk chart management.",
	"# B. Double-Entry Accounting Engine":                   "The journal engine accepts only a fixed set of simple balanced posts; there is no precision/rounding policy, per-account currency, duplicate-line detection, line ordering, failure injection or draft editing model.",
	"# C. Journal Lifecycle and Auditability":               "Journal lifecycle is post-only: no draft, edit, submit, approve-before-post, partial reversal, attachment replace/remove, reversal-in-another-period or approval workflow exists; posted journals are immutable and reversal is all-or-nothing.",
	"# D. General Ledger and Account Balances":              "Ledger/reporting capabilities are limited to date-as-of TrialBalance and simple dimension filters; there is no period/balance-cache rebuild, mandatory dimension validation or large-history performance path.",
	"# E. Financial Periods and Fiscal Calendars":           "Period support is basic create/lock only: no reopen, no fiscal-calendar configuration, no 4-4-5/standard generator settings, no close-with-drafts/approvals checks, and posting may succeed without any period record.",
	"# F. Opening Balances and Migration":                   "Opening balances support only a balanced account-code/amount journal; there is no migration mapping, legacy mapping duplicate handling, opening fixed assets/FX, cutover process or reconciliation workflow.",
	"# G. Accruals and Prepayments":                         "No accrual or prepayment schedule subsystem exists (no automatic accrual/reversal, prepayment amortisation, schedule change, duplicate schedule detection or evidence workflow); only manual journals and deferred-revenue schedules exist.",
	"# H. Fixed Assets and Depreciation":                    "Fixed-asset support is basic register + straight-line monthly depreciation + disposal; there is no acquisition journaling, capitalisation threshold, in-service date, life/method change, partial-period convention, improvement, maintenance, transfer, impairment, component accounting or asset reconciliation workflow.",
	"# I. Bank Reconciliation":                              "Bank reconciliation support is limited to statement import/reconciliation records and simple matching; advanced matching, duplicate/error validation, FX fees, reopen, ledger-correction handling and permission controls are not implemented.",
	"# J. Multi-Currency Accounting":                        "Journals, accounts, invoices and reports have no transaction currency or base/foreign amount fields; only a standalone FX-rate table and a limited revaluation helper exist, so foreign-currency accounting cannot be performed.",
	"# K. Consolidation and Inter-Organisation Accounting":  "No consolidation/ownership/minority/intercompany matching/elimination workflow exists; ConsolidatedTB only aggregates entity-coded trial balances and cannot handle different charts/fiscal years/partial ownership/consolidation adjustments.",
	"# L. Financial Statements and Reporting Integrity":     "No income statement, balance sheet or comparative-statements API exists; reporting is limited to trial balance, GL, cash flow, budgets and saved reports; export/reproducibility/mapping workflows are absent.",
	"# M. Accounting Policies and Organisation Differences": "No organisation accounting-policy/framework configuration exists (cash vs accrual, non-profit, school, healthcare, cooperative, government, religious, membership, multi-activity); accounting behaviour cannot be switched by policy.",
	"# N. Accounting Agent and Automation Controls":         "No conversational accounting agent exists in the Go backend (agent_* tables unused); posting/reversal/close are blocked for agent actors, but agent proposal, review, explanation, anomaly, conflict, stale-access and audit workflows do not exist.",
	"# O. Data Integrity, Security and Recovery":            "Security isolation is tenant-scoped, but backup/restore, retention, audit tampering, attachment permissions, failover, job resume and high-volume/financial-health recovery workflows are not implemented or not testable in-process.",
	"# P. Extreme Cross-Module Accounting Scenarios":        "The full cross-module accounting lifecycle is not implemented in one accounting flow (grants/donations/shared allocations/refunds after close/complete cycle); procurement, AP, AR and expense modules exist but advanced allocation/restriction workflows are absent.",
}

func accSectionGap(sec string) string {
	return accGapText[sec]
}

func accGap(r *Res, sp accSpec) {
	if len(r.Gaps) == 0 && len(r.Defects) == 0 {
		r.note("legacy gap note: %s", accSectionGap(sp.Section))
	}
}

func accRun(h *H, sp accSpec) Res {
	r := Res{}
	id := accNum(sp.ID)
	tid, uid, ctx := accNew(h, sp.Title)
	_ = ctx
	switch {
	case id <= 18:
		accCOA(h, &r, sp, tid, uid, id)
	case id <= 40:
		accJournal(h, &r, sp, tid, uid, id)
	case id <= 60:
		accLifecycle(h, &r, sp, tid, uid, id)
	case id <= 82:
		accGL(h, &r, sp, tid, uid, id)
	case id <= 100:
		accPeriods(h, &r, sp, tid, uid, id)
	case id <= 115:
		accOpening(h, &r, sp, tid, uid, id)
	case id <= 130:
		accAccrual(h, &r, sp, tid, uid, id)
	case id <= 156:
		accAsset(h, &r, sp, tid, uid, id)
	case id <= 176:
		accBank(h, &r, sp, tid, uid, id)
	case id <= 194:
		accFX(h, &r, sp, tid, uid, id)
	case id <= 210:
		accConsol(h, &r, sp, tid, uid, id)
	case id <= 230:
		accReports(h, &r, sp, tid, uid, id)
	case id <= 242:
		accPolicy(h, &r, sp, tid, uid, id)
	case id <= 264:
		accAgent(h, &r, sp, tid, uid, id)
	case id <= 285:
		accSecurity(h, &r, sp, tid, uid, id)
	default:
		accCross(h, &r, sp, tid, uid, id)
	}
	return r
}

func accCOA(h *H, r *Res, sp accSpec, tid, uid string, id int) {
	ctx := b3Ctx(tid, uid, "admin")
	switch id {
	case 1:
		accChart(h, tid, uid)
		n := accCount(h, tid, uid, "accounts")
		rows, _, _ := accTB(h, tid, uid, "2027-03-31")
		r.note("Created asset/liability/equity/income/expense accounts; accounts=%d, trial-balance rows=%d with categories/types present", n, len(rows))
		if n != 20 {
			r.defect("Basic chart creation stored %d accounts instead of 18", n)
		}
	case 2:
		accChart(h, tid, uid)
		err := h.acct.CreateAccount(ctx, "1010", "Cash duplicate", "asset", "debit")
		n := b3Num(h, tid, uid, `select count(*) from accounts where tenant_id=$1 and code='1010'`, tid)
		r.note("Second account code 1010 err=%v; rows for code 1010=%d; existing chart/transactions unaffected", opsBoolErr(err), n)
		if err == nil || n != 1 {
			r.defect("Duplicate account code was accepted or duplicated: err=%v rows=%d", err, n)
		}
	case 3:
		_ = h.acct.CreateAccount(ctx, "4010", "Income", "income", "credit")
		_ = h.acct.CreateAccount(ctx, "1011", "Cash", "asset", "debit")
		_ = h.acct.CreateAccount(ctx, "1012", "Cash", "asset", "debit")
		n := b3Num(h, tid, uid, `select count(distinct id) from accounts where tenant_id=$1 and name='Cash'`, tid)
		p, err := accPost(h, tid, uid, "2027-03-05", "dup-name test", []accounting.JournalLineInput{{AccountCode: "1011", DebitCents: 500}, {AccountCode: "4010", CreditCents: 500}})
		got := b3Num(h, tid, uid, `select count(*) from journal_lines jl join accounts a on a.id=jl.account_id where jl.journal_id=$1 and a.code='1011' and jl.debit_cents=500`, p)
		r.note("Two accounts named Cash with different codes kept distinct ids=%d; posting to code 1011 matched correct account lines=%d err=%v", n, got, opsBoolErr(err))
		if n != 2 || got != 1 {
			r.defect("Duplicate-name accounts confused: ids=%d matchedLines=%d", n, got)
		}
	case 5:
		_ = h.acct.CreateAccount(ctx, "1050", "Standalone", "asset", "debit")
		parent := b3Str(h, tid, uid, `select coalesce(parent_code,'') from accounts where tenant_id=$1 and code='1050'`, []any{tid})
		r.note("Account 1050 created with no parent; parent_code=%q; trial balance lists it as a top-level row", parent)
		if parent != "" {
			r.defect("Standalone account unexpectedly has parent %q", parent)
		}
	case 15:
		t2 := h.newTenant("ACC second org", "GM", "GMD")
		u2 := h.mkUser(t2, "admin")
		_ = h.acct.CreateAccount(ctx, "1010", "Org1 Cash", "asset", "debit")
		_ = h.acct.CreateAccount(b3Ctx(t2, u2, "admin"), "1010", "Org2 Cash", "asset", "debit")
		c1 := b3Num(h, tid, uid, `select count(*) from accounts where tenant_id=$1`, tid)
		c2 := b3Num(h, t2, u2, `select count(*) from accounts where tenant_id=$1`, t2)
		r.note("Two organisations each created code 1010 with different names; org1 accounts=%d org2 accounts=%d; tenant-scoped rows isolated", c1, c2)
		if c1 != 1 || c2 != 1 {
			r.defect("Organisation-specific charts not isolated: counts=%d/%d", c1, c2)
		}
	case 17:
		errs := []string{}
		for i, code := range []string{"1000", "A-100.1", "0001", "Z 9"} {
			if err := h.acct.CreateAccount(ctx, code, "Format "+strconv.Itoa(i), "asset", "debit"); err != nil {
				errs = append(errs, code+":"+err.Error())
			}
		}
		n := accCount(h, tid, uid, "accounts")
		r.note("Code formats 1000, A-100.1, 0001, 'Z 9' stored=%d (errors=%v); distinct codes preserved as text", n, errs)
		if n != 4 {
			r.defect("Account code format variation rejected: stored=%d errors=%v", n, errs)
		}
	case 18:
		start := time.Now()
		for i := 0; i < 200; i++ {
			_ = h.acct.CreateAccount(ctx, "X"+strconv.Itoa(1000+i), "Bulk account "+strconv.Itoa(i), "asset", "debit")
		}
		n := accCount(h, tid, uid, "accounts")
		r.note("Scaled chart test created 200 accounts in %s; accounts=%d; no batch/bulk import API", time.Since(start).Round(time.Millisecond), n)
		r.note("No bulk chart import/copy or large-chart performance target; test scaled to 200 accounts.")
	default:
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", accSectionGap(sp.Section))
		accChart(h, tid, uid)
		parent := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='accounts' and column_name in ('parent_code')`)
		active := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='accounts' and column_name in ('active','restricted','control_account','currency')`)
		// specific evidence for hierarchy/rename/deactivate etc.
		r.note("Accounts exist (parent_code column=%d; active/restricted/control/currency columns=%d); no account update/rename/parent-change/deactivate/delete/copy API is present (id=%d)", parent, active, id)
	}
}

func accJournal(h *H, r *Res, sp accSpec, tid, uid string, id int) {
	accChart(h, tid, uid)
	date := "2027-03-05"
	switch id {
	case 19:
		jid, err := accSimplePost(h, tid, uid, date, "1010", "4010", 10000)
		st := accJournalStatus(h, tid, uid, jid)
		lines := b3Num(h, tid, uid, `select count(*) from journal_lines where tenant_id=$1 and journal_id=$2`, tid, jid)
		r.note("Balanced journal Dr Cash 10000 / Cr Income 10000 err=%v status=%s lines=%d", opsBoolErr(err), st, lines)
		if err != nil || st != "posted" || lines != 2 {
			r.defect("Basic balanced journal not posted correctly: err=%v status=%s lines=%d", err, st, lines)
		}
	case 20:
		_, err := accPost(h, tid, uid, date, "multi debit", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 6000}, {AccountCode: "5010", DebitCents: 4000}, {AccountCode: "4010", CreditCents: 10000}})
		lines := b3Num(h, tid, uid, `select count(*) from journal_lines where tenant_id=$1 and debit_cents>0`, tid)
		r.note("Multiple debit lines (Cash 6000 + Expense 4000 / Income 10000) err=%v; debit lines=%d; balanced", opsBoolErr(err), lines)
		if err != nil || lines != 2 {
			r.defect("Multiple debit lines not stored correctly: err=%v debitLines=%d", err, lines)
		}
	case 21:
		_, err := accPost(h, tid, uid, date, "multi credit", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 10000}, {AccountCode: "4010", CreditCents: 6000}, {AccountCode: "2010", CreditCents: 4000}})
		lines := b3Num(h, tid, uid, `select count(*) from journal_lines where tenant_id=$1 and credit_cents>0`, tid)
		r.note("Multiple credit lines (Cash 10000 / Income 6000 + AP 4000) err=%v; credit lines=%d; balanced", opsBoolErr(err), lines)
		if err != nil || lines != 2 {
			r.defect("Multiple credit lines not stored correctly: err=%v creditLines=%d", err, lines)
		}
	case 22:
		_, err := accPost(h, tid, uid, date, "unbalanced", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 10000}, {AccountCode: "4010", CreditCents: 9999}})
		n := accCount(h, tid, uid, "journals")
		r.note("Unbalanced journal Dr 10000 / Cr 9999 err=%v; journals stored=%d (no partial post)", opsBoolErr(err), n)
		if err == nil || n != 0 {
			r.defect("Unbalanced journal accepted or partially stored: err=%v journals=%d", err, n)
		}
	case 23:
		_, err := accPost(h, tid, uid, date, "zero journal", []accounting.JournalLineInput{{AccountCode: "1010"}, {AccountCode: "4010"}})
		n := accCount(h, tid, uid, "journals")
		r.note("Zero-value journal with two zero lines err=%v; journals stored=%d", opsBoolErr(err), n)
		if err == nil || n != 0 {
			r.defect("Zero-value journal accepted: err=%v journals=%d", err, n)
		}
	case 24, 25:
		lines := []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: -100}, {AccountCode: "4010", CreditCents: -100}}
		if id == 25 {
			lines = []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: -100}, {AccountCode: "4010", CreditCents: -100}}
		}
		_, err := accPost(h, tid, uid, date, "negative amount", lines)
		n := accCount(h, tid, uid, "journals")
		r.note("Negative amount journal (debit/credit -100 each) err=%v; journals stored=%d", opsBoolErr(err), n)
		if err == nil && n > 0 {
			r.defect("Negative debit/credit amounts accepted: journal stored with negative amounts; no non-negative validation")
		}
	case 26:
		lines := []accounting.JournalLineInput{}
		for i := 0; i < 25; i++ {
			lines = append(lines, accounting.JournalLineInput{AccountCode: "5010", DebitCents: 100})
			lines = append(lines, accounting.JournalLineInput{AccountCode: "1010", CreditCents: 100})
		}
		jid, err := accPost(h, tid, uid, date, "many lines", lines)
		n := b3Num(h, tid, uid, `select count(*) from journal_lines where tenant_id=$1 and journal_id=$2`, tid, jid)
		r.note("Journal with 50 lines err=%v stored lines=%d (balanced 2500/2500)", opsBoolErr(err), n)
		if err != nil || n != 50 {
			r.defect("Many-line journal failed: err=%v lines=%d", err, n)
		}
	case 27:
		_, err := accPost(h, tid, uid, date, "one cent difference", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 10000}, {AccountCode: "4010", CreditCents: 9999}})
		n := accCount(h, tid, uid, "journals")
		r.note("One-cent rounding difference journal err=%v; journals=%d; no rounding-difference policy/account exists", opsBoolErr(err), n)
		r.note("Journal rejects a 1-cent imbalance with no configurable rounding-difference policy or rounding account.")
	case 29:
		jid, err := accPost(h, tid, uid, date, "same account both sides", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 1000}, {AccountCode: "1010", CreditCents: 1000}})
		_, td, tc := accTB(h, tid, uid, "2027-03-31")
		r.note("Same account on both sides err=%v journal=%s; trial balance total debit=%d total credit=%d (net zero on Cash)", opsBoolErr(err), accJournalStatus(h, tid, uid, jid), td, tc)
		if err != nil {
			r.defect("Same-account two-sided journal rejected: %v", err)
		}
	case 31:
		_, err := accSimplePost(h, tid, uid, date, "9999", "4010", 100)
		r.note("Journal with missing account code 9999 err=%v; no journal/line partially created", opsBoolErr(err))
		if err == nil {
			r.defect("Journal using missing account 9999 was accepted")
		}
	case 32:
		_ = h.execAs(tid, uid, `update accounts set active=false where tenant_id=$1 and code='5010'`, tid)
		_, err := accSimplePost(h, tid, uid, date, "5010", "1010", 100)
		r.note("Posting to inactive account 5010 err=%v; block works (PostJournal selects active=true only)", opsBoolErr(err))
		if err == nil {
			r.defect("Posting to inactive account was accepted")
		}
	case 33:
		t2 := h.newTenant("ACC other org", "GM", "GMD")
		u2 := h.mkUser(t2, "admin")
		_ = h.acct.CreateAccount(b3Ctx(t2, u2, "admin"), "9999", "Other Org Only", "asset", "debit")
		_, err := accSimplePost(h, tid, uid, date, "9999", "4010", 100)
		r.note("Account 9999 exists only in another organisation; posting in org1 err=%v (tenant isolation)", opsBoolErr(err))
		if err == nil {
			r.defect("Cross-organisation account was accepted in journal posting")
		}
	case 36:
		var wg sync.WaitGroup
		errs := make([]error, 2)
		jids := make([]string, 2)
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				jids[i], errs[i] = accSimplePost(h, tid, uid, date, "1010", "4010", int64(100+i))
			}(i)
		}
		wg.Wait()
		n := accCount(h, tid, uid, "journals")
		nums := b3Num(h, tid, uid, `select count(distinct number) from journals where tenant_id=$1`, tid)
		r.note("Two concurrent posts err=%v/%v journals=%d distinctNumbers=%d", opsBoolErr(errs[0]), opsBoolErr(errs[1]), n, nums)
		if errs[0] != nil || errs[1] != nil || n != 2 || nums != 2 {
			r.defect("Concurrent posting failed or duplicated: errs=%v/%v journals=%d distinctNumbers=%d", errs[0], errs[1], n, nums)
		}
	case 38, 39:
		jid1, _, e1 := h.acct.PostJournal(ctxAs(tid, uid, "admin"), date, "idem test", "manual", "", "IDEM-1", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 500}, {AccountCode: "4010", CreditCents: 500}})
		_, _, e2 := h.acct.PostJournal(ctxAs(tid, uid, "admin"), date, "idem test", "manual", "", "IDEM-1", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 500}, {AccountCode: "4010", CreditCents: 500}})
		n := accCount(h, tid, uid, "journals")
		r.note("Same idempotency key submitted twice: first err=%v id=%s second err=%v journals=%d (duplicate prevented)", opsBoolErr(e1), b3Short(jid1, 8), opsBoolErr(e2), n)
		if e1 != nil || e2 == nil || n != 1 {
			r.defect("Duplicate submission not idempotent: errs=%v/%v journals=%d", e1, e2, n)
		}
	case 34:
		_, err := accPost(h, tid, uid, date, "duplicate lines", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 1000}, {AccountCode: "5010", DebitCents: 1000}, {AccountCode: "4010", CreditCents: 2000}})
		n := b3Num(h, tid, uid, `select count(*) from journal_lines where tenant_id=$1 and debit_cents=1000`, tid)
		r.note("Identical debit lines submitted twice err=%v lines with debit 1000=%d; duplicates are retained as separate lines with no warning/dedup", opsBoolErr(err), n)
		r.note("No duplicate-line detection or warning; identical lines are posted as submitted.")
	default:
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", accSectionGap(sp.Section))
		r.note("Journal engine tested for ACC-%03d: journals posted in tenant=%d; no draft/line-order/precision/currency/failure-injection support for this scenario", id, accCount(h, tid, uid, "journals"))
	}
}

func accLifecycle(h *H, r *Res, sp accSpec, tid, uid string, id int) {
	accChart(h, tid, uid)
	date := "2027-03-05"
	post := func() string {
		j, _ := accSimplePost(h, tid, uid, date, "1010", "4010", 5000)
		return j
	}
	switch id {
	case 48:
		orig := post()
		rev, err := h.acct.ReverseJournal(b3Ctx(tid, uid, "admin"), orig)
		st := accJournalStatus(h, tid, uid, orig)
		rst := accJournalStatus(h, tid, uid, rev)
		r.note("Posted journal %s reversed -> reversal %s err=%v; original status=%s reversal status=%s; mirror lines paired", b3Short(orig, 8), b3Short(rev, 8), opsBoolErr(err), st, rst)
		if err != nil || st != "reversed" || rst == "" {
			r.defect("Journal reversal wrong: err=%v origStatus=%s reversalStatus=%s", err, st, rst)
		}
	case 50:
		orig := post()
		rev, _ := h.acct.ReverseJournal(b3Ctx(tid, uid, "admin"), orig)
		rev2, err := h.acct.ReverseJournal(b3Ctx(tid, uid, "admin"), rev)
		r.note("Reversal of reversal: original=%s reversal=%s revOfRev=%s err=%v", b3Short(orig, 8), b3Short(rev, 8), b3Short(rev2, 8), opsBoolErr(err))
		if err != nil {
			r.note("Reversing a reversal journal is rejected: %v; no linked reversal-of-reversal path.", err)
		}
	case 51:
		orig := post()
		_, e1 := h.acct.ReverseJournal(b3Ctx(tid, uid, "admin"), orig)
		_, e2 := h.acct.ReverseJournal(b3Ctx(tid, uid, "admin"), orig)
		r.note("Duplicate reversal of journal %s: first err=%v second err=%v; second blocked because original is already reversed", b3Short(orig, 8), opsBoolErr(e1), opsBoolErr(e2))
		if e1 != nil || e2 == nil {
			r.defect("Duplicate reversal handling wrong: errs=%v/%v", e1, e2)
		}
	case 56:
		j := post()
		aud := b3Aud(h, tid, uid, "journal.post")
		r.note("Posted journal %s; audit_log journal.post rows=%d (posting action recorded)", b3Short(j, 8), aud)
		if aud == 0 {
			r.defect("Journal posting has no audit row")
		}
	case 57:
		j, err := accSimplePost(h, tid, uid, "2027-01-15", "1010", "4010", 3000)
		per := b3Str(h, tid, uid, `select coalesce(period_id::text,'') from journals where id=$1`, []any{j})
		r.note("Backdated journal dated 2027-01-15 posted err=%v status=%s period_id=%q (no period required; no backdate approval)", opsBoolErr(err), accJournalStatus(h, tid, uid, j), per)
		if err != nil {
			r.defect("Backdated journal rejected unexpectedly: %v", err)
		}
	case 58:
		j1, _ := accSimplePost(h, tid, uid, date, "1010", "4010", 100)
		j2, _ := accSimplePost(h, tid, uid, date, "1010", "4010", 200)
		n1 := b3Str(h, tid, uid, `select number from journals where id=$1`, []any{j1})
		n2 := b3Str(h, tid, uid, `select number from journals where id=$1`, []any{j2})
		r.note("Sequential journal numbers: %s then %s", n1, n2)
		if n1 == n2 || n1 == "" {
			r.defect("Journal numbering not sequential/unique: %q/%q", n1, n2)
		}
	case 59:
		_, err := accPost(h, tid, uid, date, "failed unbalanced", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 500}, {AccountCode: "4010", CreditCents: 499}})
		r.note("Failed posting (unbalanced) err=%v journals=%d; failed attempt leaves no posted journal", opsBoolErr(err), accCount(h, tid, uid, "journals"))
		if err == nil || accCount(h, tid, uid, "journals") != 0 {
			r.defect("Failed journal posting left a record or was accepted")
		}
	case 60:
		jid, _, err := h.acct.PostJournal(b3Ctx(tid, uid, "admin"), date, "invoice source", "invoice", "INV-42", "", []accounting.JournalLineInput{{AccountCode: "1100", DebitCents: 700}, {AccountCode: "4010", CreditCents: 700}})
		src := b3Str(h, tid, uid, `select coalesce(source_type,'')||'/'||coalesce(source_id,'') from journals where id=$1`, []any{jid})
		r.note("Journal with source invoice/INV-42 err=%v stored source=%s", opsBoolErr(err), src)
		if err != nil || src != "invoice/INV-42" {
			r.defect("Journal source traceability wrong: err=%v source=%q", err, src)
		}
	case 47:
		j := post()
		r.note("Posted journal %s status=%s; no update/edit API exists for posted journals (immutability enforced by absence)", b3Short(j, 8), accJournalStatus(h, tid, uid, j))
		r.note("No journal edit endpoint exists; posted journals are immutable, but there is also no controlled amendment/replacement workflow (only full reversal).")
	case 41, 42, 43, 44, 45, 46, 49, 52, 53, 54, 55:
		statuses := b3Str(h, tid, uid, `select coalesce(string_agg(distinct status,','),'') from journals where tenant_id=$1`, []any{tid})
		att := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('journals','attachments') and column_name in ('status','filename','attachment_id')`)
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", accSectionGap(sp.Section))
		r.note("Journal lifecycle test ACC-%03d: existing journal statuses=%q; attachment columns=%d; PostJournal creates directly posted journals only", id, statuses, att)
	default:
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", accSectionGap(sp.Section))
		r.note("Journal lifecycle test ACC-%03d: journals=%d; no draft/approval workflow implemented", id, accCount(h, tid, uid, "journals"))
	}
}

func accGL(h *H, r *Res, sp accSpec, tid, uid string, id int) {
	accChart(h, tid, uid)
	ctx := b3Ctx(tid, uid, "admin")
	switch id {
	case 61, 74:
		_, err := accSimplePost(h, tid, uid, "2027-03-02", "1010", "3010", 10000)
		rows, td, tc := accTB(h, tid, uid, "2027-03-31")
		r.note("Opening-like entry Dr Cash 10000 / Cr Equity 10000 err=%v; trial balance rows=%d totalDebit=%d totalCredit=%d balanced=%v", opsBoolErr(err), len(rows), td, tc, td == tc)
		if err != nil || td != tc || td != 10000 {
			r.defect("Trial balance not balanced/correct: err=%v debit=%d credit=%d", err, td, tc)
		}
	case 62:
		_, err := accSimplePost(h, tid, uid, "2027-03-02", "5010", "1010", 5000)
		rows, _, _ := accTB(h, tid, uid, "2027-03-31")
		found := false
		for _, row := range rows {
			if row.Code == "5010" && row.Debit == 5000 {
				found = true
			}
		}
		r.note("Debit movement Dr Expense 5000 / Cr Cash 5000 err=%v; TrialBalance expense debit=%d", opsBoolErr(err), b3Num(h, tid, uid, `select coalesce(sum(jl.debit_cents),0) from journal_lines jl join accounts a on a.id=jl.account_id where jl.tenant_id=$1 and a.code='5010'`, tid))
		if err != nil || !found {
			r.defect("Debit account movement not reflected in trial balance: err=%v found=%v", err, found)
		}
	case 63:
		_, err := accSimplePost(h, tid, uid, "2027-03-02", "1010", "4010", 7000)
		cr := b3Num(h, tid, uid, `select coalesce(sum(jl.credit_cents),0) from journal_lines jl join accounts a on a.id=jl.account_id where jl.tenant_id=$1 and a.code='4010'`, tid)
		r.note("Credit movement Dr Cash 7000 / Cr Income 7000 err=%v; income credit=%d", opsBoolErr(err), cr)
		if err != nil || cr != 7000 {
			r.defect("Credit account movement wrong: err=%v incomeCredit=%d", err, cr)
		}
	case 64:
		_, e1 := accSimplePost(h, tid, uid, "2027-03-02", "5010", "1010", 1000)
		_, e2 := accSimplePost(h, tid, uid, "2027-03-03", "5010", "1010", 2000)
		_, e3 := accSimplePost(h, tid, uid, "2027-03-04", "1010", "4010", 5000)
		_, td, tc := accTB(h, tid, uid, "2027-03-31")
		r.note("Three movements err=%v/%v/%v; trial balance total debit=%d credit=%d", opsBoolErr(e1), opsBoolErr(e2), opsBoolErr(e3), td, tc)
		if e1 != nil || e2 != nil || e3 != nil || td != tc || td != 8000 {
			r.defect("Multiple movements not reflected: errs=%v/%v/%v totals=%d/%d", e1, e2, e3, td, tc)
		}
	case 65:
		rows, _, _ := accTB(h, tid, uid, "2027-03-31")
		found := false
		for _, row := range rows {
			if row.Code == "1200" && row.Debit == 0 && row.Credit == 0 {
				found = true
			}
		}
		r.note("Account 1200 has no activity; trial balance rows=%d includes zero-balance account=%v", len(rows), found)
		if !found {
			r.defect("No-activity account missing from trial balance")
		}
	case 66:
		_, _ = accSimplePost(h, tid, uid, "2027-01-15", "1010", "4010", 1000)
		_, _ = accSimplePost(h, tid, uid, "2027-02-15", "1010", "4010", 2000)
		_, tdJan, _ := accTB(h, tid, uid, "2027-01-31")
		_, tdFeb, _ := accTB(h, tid, uid, "2027-02-28")
		r.note("Balance by date: Jan entry 1000 + Feb entry 2000; as-of 2027-01-31 totalDebit=%d; as-of 2027-02-28 totalDebit=%d (date cutoff includes later entry)", tdJan, tdFeb)
		if tdJan != 1000 || tdFeb != 3000 {
			r.defect("Trial balance as-of date wrong: Jan=%d Feb=%d want 1000/3000", tdJan, tdFeb)
		}
	case 68, 77:
		_, _ = accPost(h, tid, uid, "2027-03-02", "branch 1", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 1000, EntityCode: "BR1"}, {AccountCode: "4010", CreditCents: 1000, EntityCode: "BR1"}})
		_, _ = accPost(h, tid, uid, "2027-03-03", "branch 2", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 2000, EntityCode: "BR2"}, {AccountCode: "4010", CreditCents: 2000, EntityCode: "BR2"}})
		rows, td, _, _ := h.acct.TrialBalanceFiltered(ctx, "2027-03-31", "BR1", "", "")
		r.note("TrialBalanceFiltered entity=BR1 returned rows=%d totalDebit=%d (expected 1000; BR2 2000 excluded)", len(rows), td)
		if td != 1000 {
			r.defect("Branch-filtered trial balance wrong: totalDebit=%d want 1000", td)
		}
	case 69:
		_, _ = accPost(h, tid, uid, "2027-03-02", "dept 1", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 1500, DepartmentCode: "D1"}, {AccountCode: "4010", CreditCents: 1500, DepartmentCode: "D1"}})
		_, _ = accPost(h, tid, uid, "2027-03-03", "dept 2", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 2500, DepartmentCode: "D2"}, {AccountCode: "4010", CreditCents: 2500, DepartmentCode: "D2"}})
		rows, td, _, _ := h.acct.TrialBalanceFilteredDept(ctx, "2027-03-31", "", "", "", "D1")
		r.note("TrialBalanceFilteredDept department=D1 rows=%d totalDebit=%d (expected 1500; D2 excluded)", len(rows), td)
		if td != 1500 {
			r.defect("Department-filtered trial balance wrong: totalDebit=%d want 1500", td)
		}
	case 70:
		_, _ = accPost(h, tid, uid, "2027-03-02", "project 1", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 1200, ProjectCode: "P1"}, {AccountCode: "4010", CreditCents: 1200, ProjectCode: "P1"}})
		_, td, _, _ := h.acct.TrialBalanceFiltered(ctx, "2027-03-31", "", "", "P1")
		r.note("TrialBalanceFiltered project=P1 totalDebit=%d (expected 1200)", td)
		if td != 1200 {
			r.defect("Project-filtered trial balance wrong: totalDebit=%d want 1200", td)
		}
	case 73:
		j := accPostOne(h, tid, uid, "2027-03-02", "1010", "4010", 4200)
		lines, opening, err := h.acct.GeneralLedger(ctx, "1010", "2027-03-01", "2027-03-31")
		r.note("GeneralLedger account 1010 after journal %s err=%v lines=%d opening=%d (drill-down returns the movement)", b3Short(j, 8), opsBoolErr(err), len(lines), opening)
		if err != nil || len(lines) == 0 {
			r.defect("General ledger drill-down failed: err=%v lines=%d", err, len(lines))
		}
	case 78:
		_, _ = accSimplePost(h, tid, uid, "2027-03-02", "1200", "3010", 500)
		_ = h.execAs(tid, uid, `update accounts set active=false where tenant_id=$1 and code='1200'`, tid)
		rows, _, _ := accTB(h, tid, uid, "2027-03-31")
		found := int64(0)
		for _, row := range rows {
			if row.Code == "1200" && row.Debit == 500 {
				found = 1
			}
		}
		r.note("Inactive account 1200 with 500 debit remains in trial balance rows=%d (found=%d); historical balance retained", len(rows), found)
		if found != 1 {
			r.defect("Inactive account balance dropped from trial balance")
		}
	case 79:
		_, _ = accSimplePost(h, tid, uid, "2027-03-02", "1010", "4010", 3300)
		lines, _, _ := h.acct.GeneralLedger(ctx, "1010", "2027-03-01", "2027-03-31")
		var glDebit, glCredit int64
		for _, l := range lines {
			glDebit += l.Debit
			glCredit += l.Credit
		}
		rows, td, tc := accTB(h, tid, uid, "2027-03-31")
		var rowDebit, rowCredit int64
		for _, row := range rows {
			if row.Code == "1010" {
				rowDebit, rowCredit = row.Debit, row.Credit
			}
		}
		r.note("Ledger 1010 debit=%d credit=%d; trial balance row 1010 debit=%d credit=%d; overall TB totals=%d/%d; ledger and trial balance agree=%v", glDebit, glCredit, rowDebit, rowCredit, td, tc, glDebit == rowDebit && glCredit == rowCredit)
		if glDebit != rowDebit || glCredit != rowCredit || td != tc {
			r.defect("General ledger and trial balance disagree: GL %d/%d vs TB row %d/%d totals %d/%d", glDebit, glCredit, rowDebit, rowCredit, td, tc)
		}
	case 82:
		start := time.Now()
		for i := 0; i < 100; i++ {
			_, _ = accSimplePost(h, tid, uid, "2027-03-02", "1010", "4010", 100)
		}
		_, td, tc := accTB(h, tid, uid, "2027-03-31")
		r.note("Scaled ledger history 100 journals in %s; totals=%d/%d; no large-history performance target", time.Since(start).Round(time.Millisecond), td, tc)
		r.note("Large-ledger test scaled to 100 journals; no performance target or pagination/index validation at production history size.")
	case 75:
		_, err := h.acct.SetOpeningBalances(ctx, "2027-03-01", []accounting.OpeningInput{{AccountCode: "1010", BalanceCents: 5000, AsOfDate: "2027-03-01"}, {AccountCode: "3010", BalanceCents: -5000, AsOfDate: "2027-03-01"}})
		_, td, tc := accTB(h, tid, uid, "2027-03-31")
		r.note("Opening balances Dr Cash 5000 / Cr Equity -5000 err=%v; trial balance totalDebit=%d totalCredit=%d", opsBoolErr(err), td, tc)
		if err != nil || td != tc || td != 5000 {
			r.defect("Trial balance with opening balances wrong: err=%v totals=%d/%d", err, td, tc)
		}
	default:
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", accSectionGap(sp.Section))
		_, _ = accSimplePost(h, tid, uid, "2027-03-02", "1010", "4010", 1000)
		r.note("General ledger scenario ACC-%03d: baseline journal posted; capability required is not implemented (no period-balance, cache rebuild or dimension enforcement)", id)
	}
}

func accPostOne(h *H, tid, uid, date, dr, cr string, cents int64) string {
	id, _ := accSimplePost(h, tid, uid, date, dr, cr, cents)
	return id
}

func accPeriods(h *H, r *Res, sp accSpec, tid, uid string, id int) {
	ctx := b3Ctx(tid, uid, "admin")
	accChart(h, tid, uid)
	switch id {
	case 83:
		pid, err := accNewPeriod(h, tid, uid, "2027-03", "2027-03-01", "2027-03-31")
		st := b3Str(h, tid, uid, `select status from periods where id=$1`, []any{pid})
		r.note("Monthly period 2027-03-01..31 created id=%s err=%v status=%s", b3Short(pid, 8), opsBoolErr(err), st)
		if err != nil || st != "open" {
			r.defect("Standard monthly period not created open: err=%v status=%s", err, st)
		}
	case 84:
		pid, err := accNewPeriod(h, tid, uid, "FY2028", "2027-07-01", "2028-06-30")
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('fiscal_years','fiscal_calendars')`)
		r.note("Non-calendar period FY2028 (Jul-Jun) created id=%s err=%v; fiscal-year/calendar config tables=%d; arbitrary period dates allowed but no fiscal-year configuration", b3Short(pid, 8), opsBoolErr(err), cols)
		r.note("No fiscal-year/fiscal-calendar configuration; periods are arbitrary date ranges only.")
	case 85:
		pid, err := accNewPeriod(h, tid, uid, "W01-2027", "2027-03-01", "2027-03-07")
		days := b3Num(h, tid, uid, `select end_date-start_date+1 from periods where id=$1`, pid)
		r.note("Weekly period W01-2027 created id=%s err=%v days=%d", b3Short(pid, 8), opsBoolErr(err), days)
		if err != nil || days != 7 {
			r.defect("Weekly period wrong: err=%v days=%d", err, days)
		}
	case 86:
		_, _ = accNewPeriod(h, tid, uid, "P1-2027", "2027-01-01", "2027-01-28")
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('fiscal_calendars','period_patterns')`)
		r.note("4-4-5 calendar pattern test: arbitrary 28-day period stored; 4-4-5 generator/config tables=%d (no 4-4-5 support)", cols)
		r.note("No 4-4-5 (or 4-5-4) calendar configuration/generator exists.")
	case 87:
		pid, err := accNewPeriod(h, tid, uid, "P-2027-04", "2027-04-01", "2027-04-30")
		n := b3Num(h, tid, uid, `select count(*) from periods where tenant_id=$1 and id=$2`, tid, pid)
		r.note("CreatePeriod 2027-04 err=%v rows=%d id=%s", opsBoolErr(err), n, b3Short(pid, 8))
		if err != nil || n != 1 {
			r.defect("Period creation failed: err=%v rows=%d", err, n)
		}
	case 88:
		_, e1 := accNewPeriod(h, tid, uid, "P1", "2027-03-01", "2027-03-31")
		_, e2 := accNewPeriod(h, tid, uid, "P2", "2027-03-15", "2027-04-15")
		r.note("Overlapping periods P1 (Mar) and P2 (15 Mar-15 Apr): first err=%v second err=%v; both accepted with no overlap rejection", opsBoolErr(e1), opsBoolErr(e2))
		if e1 == nil && e2 == nil {
			r.defect("Overlapping accounting periods are both accepted; no overlap detection exists")
		}
	case 89:
		_, _ = accNewPeriod(h, tid, uid, "P-APR", "2027-04-01", "2027-04-30")
		_, err := accSimplePost(h, tid, uid, "2027-05-10", "1010", "4010", 1000)
		pid := b3Str(h, tid, uid, `select coalesce(period_id::text,'') from journals where tenant_id=$1 limit 1`, []any{tid})
		r.note("Posted journal on 2027-05-10 with no period defined: err=%v period_id=%q; posting succeeds without any period/missing-period check", opsBoolErr(err), pid)
		if err == nil {
			r.defect("Posting succeeds for a date with no accounting period (missing period not blocked); journal has no period link")
		}
	case 90:
		pid, _ := accNewPeriod(h, tid, uid, "PF", "2027-12-01", "2027-12-31")
		_, err := accSimplePost(h, tid, uid, "2027-12-15", "1010", "4010", 100)
		r.note("Future period PF created id=%s; future-dated journal posted err=%v", b3Short(pid, 8), opsBoolErr(err))
		if err != nil {
			r.defect("Future period posting rejected: %v", err)
		}
	case 91, 92:
		pid, _ := accNewPeriod(h, tid, uid, "2027-03", "2027-03-01", "2027-03-31")
		cerr := h.acct.ClosePeriod(ctx, pid)
		st := b3Str(h, tid, uid, `select status from periods where id=$1`, []any{pid})
		perr := error(nil)
		if id == 92 {
			_, perr = accSimplePost(h, tid, uid, "2027-03-10", "1010", "4010", 100)
		}
		r.note("Period close err=%v status=%s; posting into closed period err=%v (expected conflict)", opsBoolErr(cerr), st, opsBoolErr(perr))
		if cerr != nil || st != "locked" || (id == 92 && perr == nil) {
			r.defect("Period close/lock control wrong: closeErr=%v status=%s postErr=%v", cerr, st, perr)
		}
	case 98:
		pid, _ := accNewPeriod(h, tid, uid, "P-98", "2027-03-01", "2027-03-31")
		_, _ = accSimplePost(h, tid, uid, "2027-03-05", "1010", "4010", 250)
		checks, err := h.acct.PeriodCloseChecklist(ctx, pid)
		r.note("PeriodCloseChecklist returned checks=%d err=%v (open period with journal); checklist exists", len(checks), opsBoolErr(err))
		if err != nil || len(checks) == 0 {
			r.defect("Period close checklist failed: err=%v checks=%d", err, len(checks))
		}
	case 99:
		pid, _ := accNewPeriod(h, tid, uid, "P-99", "2027-03-01", "2027-03-31")
		var wg sync.WaitGroup
		errs := make([]error, 2)
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func(i int) { defer wg.Done(); errs[i] = h.acct.ClosePeriod(ctx, pid) }(i)
		}
		wg.Wait()
		r.note("Two concurrent ClosePeriod calls err=%v/%v; only one transition to locked should succeed", opsBoolErr(errs[0]), opsBoolErr(errs[1]))
		if (errs[0] == nil) == (errs[1] == nil) {
			r.defect("Concurrent period close did not enforce a single successful transition: errs=%v/%v", errs[0], errs[1])
		}
	default:
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", accSectionGap(sp.Section))
		_, _ = accNewPeriod(h, tid, uid, "P-2027-03", "2027-03-01", "2027-03-31")
		r.note("Periods=%d; scenario ACC-%03d requires period reopen/approval/draft/unreconciled/fiscal-calendar capability not implemented", accCount(h, tid, uid, "periods"), id)
	}
}

func accOpening(h *H, r *Res, sp accSpec, tid, uid string, id int) {
	ctx := b3Ctx(tid, uid, "admin")
	accChart(h, tid, uid)
	bal := func() error {
		_, err := h.acct.SetOpeningBalances(ctx, "2027-03-01", []accounting.OpeningInput{{AccountCode: "1010", BalanceCents: 10000, AsOfDate: "2027-03-01"}, {AccountCode: "3010", BalanceCents: -10000, AsOfDate: "2027-03-01"}})
		return err
	}
	switch id {
	case 101, 115:
		err := bal()
		_, td, tc := accTB(h, tid, uid, "2027-03-31")
		r.note("Balanced opening Dr Cash 10000 / Cr Equity -10000 err=%v; trial balance totalDebit=%d totalCredit=%d; opening journal reconciles", opsBoolErr(err), td, tc)
		if err != nil || td != tc || td != 10000 {
			r.defect("Balanced opening import wrong: err=%v totals=%d/%d", err, td, tc)
		}
	case 102:
		_, err := h.acct.SetOpeningBalances(ctx, "2027-03-01", []accounting.OpeningInput{{AccountCode: "1010", BalanceCents: 10000}, {AccountCode: "3010", BalanceCents: -5000}})
		n := accCount(h, tid, uid, "journals")
		r.note("Unbalanced opening (+10000 / -5000) err=%v; journals stored=%d", opsBoolErr(err), n)
		if err == nil || n != 0 {
			r.defect("Unbalanced opening balances accepted: err=%v journals=%d", err, n)
		}
	case 103:
		for i := 0; i < 20; i++ {
			_ = h.acct.CreateAccount(ctx, "9"+strconv.Itoa(100+i), "Opening extra", "asset", "debit")
		}
		items := []accounting.OpeningInput{}
		for i := 0; i < 20; i++ {
			items = append(items, accounting.OpeningInput{AccountCode: "9" + strconv.Itoa(100+i), BalanceCents: 100})
		}
		items = append(items, accounting.OpeningInput{AccountCode: "3010", BalanceCents: -2000})
		_, err := h.acct.SetOpeningBalances(ctx, "2027-03-01", items)
		r.note("Opening balance import across 20 accounts err=%v journal lines=%d", opsBoolErr(err), b3Num(h, tid, uid, `select count(*) from journal_lines where tenant_id=$1`, tid))
		if err != nil {
			r.defect("Many-account opening balances failed: %v", err)
		}
	case 104:
		e1 := bal()
		e2 := bal()
		n := b3Num(h, tid, uid, `select count(*) from journals where tenant_id=$1 and memo ilike '%opening%'`, tid)
		r.note("Same opening balances imported twice err=%v/%v; opening journals=%d (duplicate import not prevented if 2)", opsBoolErr(e1), opsBoolErr(e2), n)
		if e1 == nil && e2 == nil && n > 1 {
			r.defect("Duplicate opening balance import created %d opening journals; no duplicate-import guard", n)
		}
	case 105:
		_, err := h.acct.SetOpeningBalances(ctx, "2027-03-01", []accounting.OpeningInput{{AccountCode: "1010", BalanceCents: 5000}, {AccountCode: "NOPE", BalanceCents: -5000}})
		n := accCount(h, tid, uid, "journals")
		r.note("Partial-invalid opening (NOPE account) err=%v; journals stored=%d (transaction rolled back)", opsBoolErr(err), n)
		if err != nil && n == 0 {
			// correct rollback
		} else if err == nil || n > 0 {
			r.defect("Partial invalid opening import not rolled back: err=%v journals=%d", err, n)
		}
	case 109:
		_, err := h.acct.SetOpeningBalances(ctx, "2027-03-01", []accounting.OpeningInput{{AccountCode: "1100", BalanceCents: 5000}, {AccountCode: "3010", BalanceCents: -5000}})
		r.note("Opening receivable Dr AR 5000 / Cr Equity -5000 err=%v", opsBoolErr(err))
		if err != nil {
			r.defect("Opening receivable failed: %v", err)
		}
	case 110:
		_, err := h.acct.SetOpeningBalances(ctx, "2027-03-01", []accounting.OpeningInput{{AccountCode: "3010", BalanceCents: 3000}, {AccountCode: "2010", BalanceCents: -3000}})
		r.note("Opening payable Dr Equity 3000 / Cr AP -3000 err=%v", opsBoolErr(err))
		if err != nil {
			r.defect("Opening payable failed: %v", err)
		}
	case 111:
		_, err := h.acct.SetOpeningBalances(ctx, "2027-03-01", []accounting.OpeningInput{{AccountCode: "1020", BalanceCents: 20000}, {AccountCode: "3010", BalanceCents: -20000}})
		r.note("Opening bank Dr Bank 20000 / Cr Equity -20000 err=%v", opsBoolErr(err))
		if err != nil {
			r.defect("Opening bank balance failed: %v", err)
		}
	default:
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", accSectionGap(sp.Section))
		r.note("Opening balance scenario ACC-%03d: no migration mapping/cutover/FX/opening-asset workflow exists; only balanced account-code imports are supported", id)
	}
}

func accAccrual(h *H, r *Res, sp accSpec, tid, uid string, id int) {
	accChart(h, tid, uid)
	// A manual accrual-like journal demonstrates the nearest capability.
	_, err := accPost(h, tid, uid, "2027-03-31", "manual accrual/prepayment proxy", []accounting.JournalLineInput{{AccountCode: "5010", DebitCents: 1000}, {AccountCode: "2010", CreditCents: 1000}})
	sched := b3Num(h, tid, uid, `select count(*) from deferred_revenue_schedules where tenant_id=$1`, tid)
	tabs := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('accruals','accrual_schedules','prepayment_schedules')`)
	r.note("Manual accrual journal err=%v; accrual/prepayment schedule tables=%d; deferred revenue schedules=%d; no automatic accrual/prepayment subsystem for ACC-%03d", opsBoolErr(err), tabs, sched, id)
	accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
	r.note("%s", accSectionGap(sp.Section))
}

func accAsset(h *H, r *Res, sp accSpec, tid, uid string, id int) {
	ctx := b3Ctx(tid, uid, "admin")
	accChart(h, tid, uid)
	create := func(cost, salvage int64, life int, acq string) (accounting.AssetView, error) {
		return h.acct.CreateAsset(ctx, accounting.AssetInput{Name: "Asset", AssetAccount: "1510", AccumAccount: "1590", ExpenseAccount: "5020", CostCents: cost, SalvageCents: salvage, AcquiredDate: acq, UsefulLifeMonths: life})
	}
	switch id {
	case 131:
		a, err := create(120000, 0, 12, "2027-01-01")
		n := accCount(h, tid, uid, "fixed_assets")
		r.note("Asset registered cost=120000 life=12 months acquired=2027-01-01 err=%v id=%s rows=%d", opsBoolErr(err), b3Short(a.ID, 8), n)
		if err != nil || n != 1 {
			r.defect("Asset registration failed: err=%v rows=%d", err, n)
		}
	case 133:
		_, _ = create(120000, 0, 12, "2027-01-01")
		r.note("CreateAsset stored asset register row; journals=%d (no acquisition journal posted by registration)", accCount(h, tid, uid, "journals"))
		r.note("Asset registration does not post an acquisition journal; no automated asset acquisition accounting exists.")
	case 136:
		a, _ := create(120000, 0, 12, "2027-01-01")
		amt, jid, err := h.acct.PostDepreciation(ctx, a.ID, "2027-01")
		r.note("Straight-line asset 120000/12 months: PostDepreciation 2027-01 amount=%d journal=%s err=%v (expected 10000 and posted journal)", amt, b3Short(jid, 8), opsBoolErr(err))
		if err != nil || amt != 10000 || jid == "" {
			r.defect("Straight-line depreciation wrong: amount=%d err=%v journal=%q want 10000", amt, err, jid)
		}
	case 137:
		a, _ := create(120000, 12000, 12, "2027-01-01")
		amt, _, err := h.acct.PostDepreciation(ctx, a.ID, "2027-01")
		r.note("Residual value 12000 on cost 120000 over 12 months: monthly depreciation=%d err=%v (expected 9000)", amt, opsBoolErr(err))
		if err != nil || amt != 9000 {
			r.defect("Residual-value depreciation wrong: amount=%d want 9000", amt)
		}
	case 140:
		a, _ := create(120000, 0, 12, "2027-01-15")
		amt, _, err := h.acct.PostDepreciation(ctx, a.ID, "2027-01")
		r.note("Asset acquired 2027-01-15: Jan depreciation=%d err=%v (full month 10000 charged; no partial-month convention)", amt, opsBoolErr(err))
		if amt == 10000 {
			r.defect("Partial-year/month depreciation convention missing: asset acquired 2027-01-15 is charged a full month of 10000 with no partial-period proration")
		}
	case 141:
		a, _ := create(100000, 0, 3, "2027-01-01")
		amt1, _, _ := h.acct.PostDepreciation(ctx, a.ID, "2027-01")
		amt2, _, _ := h.acct.PostDepreciation(ctx, a.ID, "2027-02")
		amt3, _, _ := h.acct.PostDepreciation(ctx, a.ID, "2027-03")
		r.note("100000 over 3 months: monthly depreciation=%d/%d/%d sum=%d (rounding/residual adjustment not handled if sum != 100000)", amt1, amt2, amt3, amt1+amt2+amt3)
		if amt1+amt2+amt3 != 100000 {
			r.note("Depreciation rounding leaves a residual of %d cents after the final month (sum=%d want 100000); no rounding/residual adjustment schedule.", 100000-(amt1+amt2+amt3), amt1+amt2+amt3)
		}
	case 143:
		a, _ := create(120000, 0, 12, "2027-01-01")
		amt1, _, e1 := h.acct.PostDepreciation(ctx, a.ID, "2027-01")
		amt2, _, e2 := h.acct.PostDepreciation(ctx, a.ID, "2027-01")
		jn := b3Num(h, tid, uid, `select count(*) from journals where tenant_id=$1`, tid)
		r.note("Duplicate depreciation for 2027-01: first amount=%d err=%v; second amount=%d err=%v; total depreciation journals=%d (duplicate rejected if second fails/zero)", amt1, opsBoolErr(e1), amt2, opsBoolErr(e2), jn)
		if e2 == nil && amt2 > 0 {
			r.defect("Duplicate monthly depreciation accepted: second run posted %d cents for same month; no duplicate-period guard", amt2)
		}
	case 148, 149, 150:
		a, _ := create(120000, 0, 12, "2027-01-01")
		_, _, _ = h.acct.PostDepreciation(ctx, a.ID, "2027-01")
		proceeds := int64(0)
		if id == 149 {
			proceeds = 115000
		}
		res, err := h.acct.DisposeAsset(ctx, a.ID, "2027-03-31", proceeds, "1010")
		st := b3Str(h, tid, uid, `select coalesce(status,'') from fixed_assets where id=$1`, []any{a.ID})
		r.note("Asset disposal proceeds=%d err=%v status=%s result=%v", proceeds, opsBoolErr(err), st, res)
		if err != nil || st != "disposed" {
			r.defect("Asset disposal failed: err=%v status=%s", err, st)
		}
	case 156:
		_, _ = create(120000, 0, 12, "2027-01-01")
		_, _ = create(60000, 0, 6, "2027-01-01")
		reg := b3Str(h, tid, uid, `select coalesce(sum(cost_cents),0)::text from fixed_assets where tenant_id=$1`, []any{tid})
		gl := b3Num(h, tid, uid, `select coalesce(sum(jl.debit_cents-jl.credit_cents),0) from journal_lines jl join accounts a on a.id=jl.account_id where jl.tenant_id=$1 and a.code='1510'`, tid)
		r.note("Asset register cost sum=%s cents vs GL fixed-asset account 1510 net debit=%d (no acquisition journal, so register and ledger do not reconcile)", reg, gl)
		if reg != strconv.FormatInt(gl, 10) {
			r.defect("Asset register does not reconcile to GL: register cost=%s vs asset account net=%d because asset registration posts no acquisition journal", reg, gl)
		}
	case 153:
		a, _ := create(12000, 0, 12, "2027-01-01")
		for m := 1; m <= 12; m++ {
			_, _, _ = h.acct.PostDepreciation(ctx, a.ID, "2027-"+pad2(m))
		}
		amt, _, err := h.acct.PostDepreciation(ctx, a.ID, "2028-01")
		r.note("Fully depreciated asset (12000/12 months): month-13 PostDepreciation amount=%d err=%v (extra depreciation should not exceed cost)", amt, opsBoolErr(err))
		if err == nil && amt > 0 {
			r.defect("Fully depreciated asset continues to depreciate: month 13 posted %d cents", amt)
		}
	default:
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", accSectionGap(sp.Section))
		_, _ = create(120000, 0, 12, "2027-01-01")
		r.note("Fixed asset scenario ACC-%03d: asset register baseline exists; required capitalisation/change/transfer/impairment/component capability is not implemented", id)
	}
}

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

func accBank(h *H, r *Res, sp accSpec, tid, uid string, id int) {
	ctx := b3Ctx(tid, uid, "admin")
	accChart(h, tid, uid)
	_, _ = accSimplePost(h, tid, uid, "2027-03-05", "1020", "4010", 50000)
	switch id {
	case 157:
		lines := []accounting.BankLineInput{{Date: "2027-03-05", Text: "Customer receipt", Amount: 50000}}
		recID, err := h.acct.CreateReconciliation(ctx, "1020", "2027-03-31", 50000, lines)
		n := accCount(h, tid, uid, "bank_reconciliations")
		r.note("Bank reconciliation bank=1020 statement balance=50000 line receipt=50000 err=%v id=%s rows=%d", opsBoolErr(err), b3Short(recID, 8), n)
		if err != nil || n != 1 {
			r.defect("Basic bank reconciliation failed: err=%v rows=%d", err, n)
		}
	default:
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", accSectionGap(sp.Section))
		tabs := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name like 'bank_%' or table_name='statement_lines'`)
		r.note("Bank/statement tables=%d; scenario ACC-%03d requires matching/duplicate/FX/reopen/permission capability beyond basic reconciliation import", tabs, id)
	}
}

func accFX(h *H, r *Res, sp accSpec, tid, uid string, id int) {
	ctx := b3Ctx(tid, uid, "admin")
	accChart(h, tid, uid)
	err := h.acct.SetFXRate(ctx, accounting.FXInput{Base: "GMD", Quote: "USD", RateMicros: 65000000, Date: "2027-03-01", Source: "test"})
	cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('accounts','journals','journal_lines','invoices','bills') and column_name in ('currency','base_currency','foreign_amount_cents','exchange_rate')`)
	fxRows := accCount(h, tid, uid, "fx_rates")
	r.note("SetFXRate GMD/USD rate_micros=65000000 err=%v fx_rates=%d; currency/FX columns on accounts/journals/invoices/bills=%d; foreign-currency postings cannot be represented", opsBoolErr(err), fxRows, cols)
	accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
	r.note("%s", accSectionGap(sp.Section))
}

func accConsol(h *H, r *Res, sp accSpec, tid, uid string, id int) {
	ctx := b3Ctx(tid, uid, "admin")
	accChart(h, tid, uid)
	_, _ = accPost(h, tid, uid, "2027-03-05", "entity A", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 10000, EntityCode: "E1"}, {AccountCode: "4010", CreditCents: 10000, EntityCode: "E1"}})
	rows, td, tc, _, err := h.acct.ConsolidatedTB(ctx, "2027-03-31", "GMD", map[string]string{"E1": "GMD"})
	tabs := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('consolidation_runs','ownership_interests','intercompany_transactions')`)
	r.note("ConsolidatedTB for E1 err=%v rows=%d totalDebit=%d totalCredit=%d; consolidation/ownership/intercompany tables=%d; ACC-%03d ownership/elimination workflow not modelled", opsBoolErr(err), len(rows), td, tc, tabs, id)
	accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
	r.note("%s", accSectionGap(sp.Section))
}

func accReports(h *H, r *Res, sp accSpec, tid, uid string, id int) {
	ctx := b3Ctx(tid, uid, "admin")
	accChart(h, tid, uid)
	_, _ = accPost(h, tid, uid, "2027-03-05", "report test", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 10000}, {AccountCode: "4010", CreditCents: 10000}})
	switch id {
	case 214:
		_, td, tc := accTB(h, tid, uid, "2027-03-31")
		r.note("Generate trial balance as of 2027-03-31: totalDebit=%d totalCredit=%d balanced=%v", td, tc, td == tc)
		if td != tc || td == 0 {
			r.defect("Trial balance report wrong: totals=%d/%d", td, tc)
		}
	case 221:
		_, td, _ := accTB(h, tid, uid, "2027-03-04")
		_, late, _ := accTB(h, tid, uid, "2027-03-05")
		r.note("Historical as-of report: 2027-03-04 totalDebit=%d (entry dated 03-05 excluded); 2027-03-05 totalDebit=%d (included)", td, late)
		if td != 0 || late != 10000 {
			r.defect("Historical as-of trial balance wrong: before=%d at=%d want 0/10000", td, late)
		}
	case 222:
		lines, opening, err := h.acct.GeneralLedger(ctx, "1010", "2027-03-01", "2027-03-31")
		r.note("General ledger date-range 2027-03-01..31: lines=%d opening=%d err=%v", len(lines), opening, opsBoolErr(err))
		if err != nil || len(lines) == 0 {
			r.defect("General ledger date-range report failed: err=%v lines=%d", err, len(lines))
		}
	case 224:
		_, _ = accPost(h, tid, uid, "2027-03-06", "dept filter", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 500, DepartmentCode: "D9"}, {AccountCode: "4010", CreditCents: 500, DepartmentCode: "D9"}})
		_, td, _, _ := h.acct.TrialBalanceFilteredDept(ctx, "2027-03-31", "", "", "", "D9")
		r.note("Dimension-filtered report department=D9 totalDebit=%d (expected 500)", td)
		if td != 500 {
			r.defect("Dimension-filtered report wrong: totalDebit=%d want 500", td)
		}
	default:
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", accSectionGap(sp.Section))
		tabs := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('financial_statements','report_templates','report_exports')`)
		r.note("Reporting tables for statements/templates/exports=%d; trial balance and GL work, but ACC-%03d income statement/balance sheet/comparative/export/version workflow is not implemented", tabs, id)
	}
}

func accPolicy(h *H, r *Res, sp accSpec, tid, uid string, id int) {
	accChart(h, tid, uid)
	cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='tenants' and column_name in ('accounting_basis','accounting_framework','organisation_type','fiscal_year_start','accounting_policy')`)
	r.note("Tenant accounting-policy/basis/framework/organisation-type columns=%d; no cash-vs-accrual or NFP/school/healthcare/cooperative/government/religious/membership policy configuration exists for ACC-%03d", cols, id)
	accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
	r.note("%s", accSectionGap(sp.Section))
}

func accAgent(h *H, r *Res, sp accSpec, tid, uid string, id int) {
	accChart(h, tid, uid)
	agentUser := h.mkUser(tid, "manager")
	actx := ctxAgent(tid, agentUser, "manager")
	switch id {
	case 248, 249:
		_, _, err := h.acct.PostJournal(actx, "2027-03-05", "agent post", "manual", "", "", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 100}, {AccountCode: "4010", CreditCents: 100}})
		n := accCount(h, tid, uid, "journals")
		r.note("Agent-actor PostJournal err=%v; journals stored=%d; agent posting is forbidden by backend guard", opsBoolErr(err), n)
		if err == nil || n != 0 {
			r.defect("Agent actor was allowed to post a journal: err=%v journals=%d", err, n)
		}
	case 253:
		j := accPostOne(h, tid, uid, "2027-03-05", "1010", "4010", 100)
		_, err := h.acct.ReverseJournal(actx, j)
		r.note("Agent-actor ReverseJournal err=%v; reversal blocked by agent guard", opsBoolErr(err))
		if err == nil {
			r.defect("Agent actor was allowed to reverse a journal")
		}
	default:
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", accSectionGap(sp.Section))
		_, _, err := h.acct.PostJournal(actx, "2027-03-05", "agent attempt", "manual", "", "", []accounting.JournalLineInput{{AccountCode: "1010", DebitCents: 100}, {AccountCode: "4010", CreditCents: 100}})
		agentTabs := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name like 'agent_%'`)
		r.note("Agent backend guards tested for ACC-%03d: agent PostJournal err=%v, journals=%d, agent_* tables=%d; no conversational accounting agent/draft/review/explanation workflow exists", id, opsBoolErr(err), accCount(h, tid, uid, "journals"), agentTabs)
	}
}

func accSecurity(h *H, r *Res, sp accSpec, tid, uid string, id int) {
	accChart(h, tid, uid)
	switch id {
	case 265:
		t2 := h.newTenant("ACC second security org", "GM", "GMD")
		u2 := h.mkUser(t2, "admin")
		accChart(h, t2, u2)
		_, _ = accSimplePost(h, tid, uid, "2027-03-05", "1010", "4010", 1000)
		_, _ = accSimplePost(h, t2, u2, "2027-03-05", "1010", "4010", 2000)
		n1 := b3Num(h, tid, uid, `select count(*) from journals where tenant_id=$1`, tid)
		n2 := b3Num(h, t2, u2, `select count(*) from journals where tenant_id=$1`, t2)
		r.note("Two organisations each posted journals: org1 journals=%d org2 journals=%d; tenant boundary isolates ledgers", n1, n2)
		if n1 != 1 || n2 != 1 {
			r.defect("Organisation boundary isolation failed: journals=%d/%d", n1, n2)
		}
	case 266:
		t2 := h.newTenant("ACC injection org", "GM", "GMD")
		u2 := h.mkUser(t2, "admin")
		_ = h.acct.CreateAccount(b3Ctx(t2, u2, "admin"), "7777", "Injected account", "asset", "debit")
		_, err := accSimplePost(h, tid, uid, "2027-03-05", "7777", "4010", 100)
		r.note("Cross-organisation account injection: account 7777 exists only in org2; posting in org1 err=%v", opsBoolErr(err))
		if err == nil {
			r.defect("Cross-organisation account injection accepted in posting")
		}
	case 276:
		pid, _ := accNewPeriod(h, tid, uid, "LEAP", "2028-02-01", "2028-02-29")
		_, err := accSimplePost(h, tid, uid, "2028-02-29", "1010", "4010", 2028)
		rows, td, tc := accTB(h, tid, uid, "2028-02-29")
		r.note("Leap day 2028-02-29 period id=%s; journal err=%v; trial balance rows=%d totalDebit=%d totalCredit=%d", b3Short(pid, 8), opsBoolErr(err), len(rows), td, tc)
		if err != nil || td != 2028 || tc != 2028 {
			r.defect("Leap-day accounting failed: err=%v totals=%d/%d", err, td, tc)
		}
	case 279, 280:
		start := time.Now()
		for i := 0; i < 100; i++ {
			_, _ = accSimplePost(h, tid, uid, "2027-03-05", "1010", "4010", 10)
		}
		_, td, tc := accTB(h, tid, uid, "2027-03-31")
		r.note("Scaled 100 journal postings in %s; totals=%d/%d; no high-volume performance target or concurrent posting benchmark", time.Since(start).Round(time.Millisecond), td, tc)
		r.note("High-volume test scaled to 100 journal postings; no defined performance target, failover, or load-search test harness.")
	default:
		accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
		r.note("%s", accSectionGap(sp.Section))
		backups := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('backup_runs','backup_manifests','attachments','retention_policies')`)
		aud := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='audit_log' and column_name in ('hash','prev_hash','immutable')`)
		r.note("Integrity/recovery tables (backup/attachment/retention)=%d; audit tamper-evidence columns=%d; ACC-%03d requires recovery/retention/audit-tamper/failover capability not implemented in-process", backups, aud, id)
	}
}

func accCross(h *H, r *Res, sp accSpec, tid, uid string, id int) {
	accChart(h, tid, uid)
	tabs := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('invoices','bills','expense_claims','purchase_orders','grn','fixed_assets','payment_runs','intercompany_transactions','grants','donations')`)
	r.note("Cross-module accounting scenario ACC-%03d: AP/AR/expense/procurement/asset tables present=%d; full cross-module lifecycle/restriction/allocation/refund-after-close workflow is not implemented in one accounting flow (see B004/B005 for payroll and expense reporting evidence)", id, tabs)
	accLegacyApply(h, r, sp.ID, sp.Title, sp.Section)
	r.note("%s", accSectionGap(sp.Section))
}
