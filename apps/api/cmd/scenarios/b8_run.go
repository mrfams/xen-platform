package main

import (
	"strconv"
	"strings"
	"sync"

	"xeem/api/internal/accounting"
)

func b8Scenarios() []scenario {
	out := make([]scenario, 0, len(B8Specs))
	for _, s := range B8Specs {
		sp := s
		out = append(out, scenario{sp.ID, sp.Title, func(h *H) Res { return b8Run(h, sp) }})
	}
	return out
}

func b8Gap(sec string) string {
	return "Close-control capability for " + sec + " is not implemented beyond basic period create/lock, period close checklist, trial balance, fixed-asset depreciation and audit logging. Governance, approvals, sign-off, statutory/tax compliance, fraud review, auditor access, multi-entity consolidation, policy frameworks, agent close automation, recovery and performance workflows are missing."
}

func b8Run(h *H, sp B8Spec) Res {
	r := Res{}
	tid, uid, _ := accNew(h, sp.Title)
	accChart(h, tid, uid)
	ctx := b3Ctx(tid, uid, "admin")
	n, _ := strconv.Atoi(strings.TrimPrefix(sp.ID, "CLOSE-"))
	switch n {
	case 1:
		for m := 1; m <= 12; m++ {
			label := "2027-" + pad2(m)
			start := "2027-" + pad2(m) + "-01"
			end := "2027-" + pad2(m) + "-" + pad2(daysInMonth(2027, m))
			_ = h.acct.CreatePeriod(ctx, label, start, end)
		}
		cnt := b3Num(h, tid, uid, `select count(*) from periods where tenant_id=$1 and label like '2027-%'`, tid)
		r.note("Generated 12 monthly periods for 2027: rows=%d; start/end/status=%s", cnt, b3Str(h, tid, uid, `select coalesce(min(start_date)::text,'')||'..'||coalesce(max(end_date)::text,'')||' '||coalesce(min(status),'') from periods where tenant_id=$1 and label like '2027-%'`, []any{tid}))
		if cnt != 12 {
			r.defect("Monthly period generation stored %d periods instead of 12", cnt)
		}
	case 21:
		_ = h.acct.CreatePeriod(ctx, "2027-03", "2027-03-01", "2027-03-31")
		st := b3Str(h, tid, uid, `select status from periods where tenant_id=$1 and label='2027-03'`, []any{tid})
		r.note("Open period 2027-03 created; status=%s", st)
		if st != "open" {
			r.defect("Open period status wrong: %q", st)
		}
	case 24:
		pid, _ := accNewPeriod(h, tid, uid, "2027-03", "2027-03-01", "2027-03-31")
		_, _ = accSimplePost(h, tid, uid, "2027-03-05", "1010", "4010", 1000)
		err := h.acct.ClosePeriod(ctx, pid)
		st := b3Str(h, tid, uid, `select status from periods where id=$1`, []any{pid})
		_, perr := accSimplePost(h, tid, uid, "2027-03-06", "1010", "4010", 100)
		r.note("Hard close 2027-03 err=%v status=%s; post after close err=%v", opsBoolErr(err), st, opsBoolErr(perr))
		if err != nil || st != "locked" || perr == nil {
			r.defect("Hard close wrong: closeErr=%v status=%s postErr=%v", err, st, perr)
		}
	case 25, 26:
		pid, _ := accNewPeriod(h, tid, uid, "2027-03", "2027-03-01", "2027-03-31")
		e1 := h.acct.ClosePeriod(ctx, pid)
		e2 := h.acct.ClosePeriod(ctx, pid)
		r.note("Close transition validation: first ClosePeriod err=%v second ClosePeriod err=%v (second invalid transition must fail)", opsBoolErr(e1), opsBoolErr(e2))
		if e1 != nil || e2 == nil {
			r.defect("Invalid close transition not enforced: errs=%v/%v", e1, e2)
		}
	case 27:
		pid, _ := accNewPeriod(h, tid, uid, "2027-03", "2027-03-01", "2027-03-31")
		var wg sync.WaitGroup
		errs := make([]error, 2)
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func(i int) { defer wg.Done(); errs[i] = h.acct.ClosePeriod(ctx, pid) }(i)
		}
		wg.Wait()
		r.note("Concurrent close attempts err=%v/%v; exactly one succeeds in normal case", opsBoolErr(errs[0]), opsBoolErr(errs[1]))
		if (errs[0] == nil) == (errs[1] == nil) {
			r.defect("Concurrent close did not enforce one transition: errs=%v/%v", errs[0], errs[1])
		}
	case 30:
		pid, _ := accNewPeriod(h, tid, uid, "2027-03", "2027-03-01", "2027-03-31")
		viewer := h.mkUser(tid, "viewer")
		err := h.acct.ClosePeriod(b3Ctx(tid, viewer, "viewer"), pid)
		st := b3Str(h, tid, uid, `select status from periods where id=$1`, []any{pid})
		r.note("Unauthorized close by viewer role err=%v; period status=%s (expected block)", opsBoolErr(err), st)
		if err == nil {
			r.defect("Unauthorized role closed the period: ClosePeriod has no role check for the close action (only agent actor is blocked)")
		}
	case 31:
		pid, _ := accNewPeriod(h, tid, uid, "2027-03", "2027-03-01", "2027-03-31")
		err := h.acct.ClosePeriod(ctx, pid)
		st := b3Str(h, tid, uid, `select status from periods where id=$1`, []any{pid})
		r.note("Authorized admin close err=%v status=%s", opsBoolErr(err), st)
		if err != nil || st != "locked" {
			r.defect("Authorized close failed: err=%v status=%s", err, st)
		}
	case 32:
		pid, _ := accNewPeriod(h, tid, uid, "2027-12", "2027-12-01", "2027-12-31")
		err := h.acct.ClosePeriod(ctx, pid)
		st := b3Str(h, tid, uid, `select status from periods where id=$1`, []any{pid})
		r.note("Close future period 2027-12 err=%v status=%s; no future-period guard exists", opsBoolErr(err), st)
		r.note("No guard against closing a future period; ClosePeriod allows closing any open period.")
	case 33:
		pid, _ := accNewPeriod(h, tid, uid, "2027-03", "2027-03-01", "2027-03-31")
		err := h.acct.ClosePeriod(ctx, pid)
		r.note("Close period with zero activity err=%v status=%s", opsBoolErr(err), b3Str(h, tid, uid, `select status from periods where id=$1`, []any{pid}))
		if err != nil {
			r.defect("Zero-activity period close failed: %v", err)
		}
	case 46:
		pid, _ := accNewPeriod(h, tid, uid, "2027-03", "2027-03-01", "2027-03-31")
		_, _ = accSimplePost(h, tid, uid, "2027-03-05", "1010", "4010", 1000)
		checks, err := h.acct.PeriodCloseChecklist(ctx, pid)
		r.note("Standard close checklist returned checks=%d err=%v", len(checks), opsBoolErr(err))
		if err != nil || len(checks) == 0 {
			r.defect("Close checklist failed: err=%v checks=%d", err, len(checks))
		}
	case 91:
		_, _ = accSimplePost(h, tid, uid, "2027-03-05", "1010", "4010", 10000)
		_, td, tc := accTB(h, tid, uid, "2027-03-31")
		r.note("Trial balance agreement after posting: totalDebit=%d totalCredit=%d balanced=%v", td, tc, td == tc)
		if td != tc || td != 10000 {
			r.defect("Trial balance does not agree: totals=%d/%d", td, tc)
		}
	case 141:
		a, err := h.acct.CreateAsset(ctx, accounting.AssetInput{Name: "Close Asset", AssetAccount: "1510", AccumAccount: "1590", ExpenseAccount: "5020", CostCents: 120000, AcquiredDate: "2027-01-01", UsefulLifeMonths: 12})
		var amt int64
		jid := ""
		var perr error
		if err == nil {
			amt, jid, perr = h.acct.PostDepreciation(ctx, a.ID, "2027-03")
		}
		r.note("Monthly depreciation run for close: asset create err=%v depreciation amount=%d journal=%s err=%v", opsBoolErr(err), amt, b3Short(jid, 8), opsBoolErr(perr))
		if err != nil || perr != nil || amt != 10000 || jid == "" {
			r.defect("Monthly depreciation run failed: createErr=%v amount=%d postErr=%v", err, amt, perr)
		}
	case 226:
		j, _ := accSimplePost(h, tid, uid, "2027-03-05", "1010", "4010", 500)
		aud := b3Aud(h, tid, uid, "journal.post")
		r.note("Journal %s posted; audit_log journal.post rows=%d", b3Short(j, 8), aud)
		if aud == 0 {
			r.defect("Journal posting has no audit row")
		}
	case 227:
		j, _ := accSimplePost(h, tid, uid, "2027-03-05", "1010", "4010", 500)
		_, err := h.acct.ReverseJournal(ctx, j)
		st := b3Str(h, tid, uid, `select status from journals where id=$1`, []any{j})
		lines := b3Num(h, tid, uid, `select count(*) from journal_lines where tenant_id=$1 and journal_id=$2`, tid, j)
		r.note("Posted journal %s immutable: reversal created mirror err=%v; original status=%s original lines=%d remain stored", b3Short(j, 8), opsBoolErr(err), st, lines)
		if err != nil || lines != 2 {
			r.defect("Posted journal immutability/reversal preservation wrong: err=%v lines=%d", err, lines)
		}
	case 228:
		j, _ := accSimplePost(h, tid, uid, "2027-03-05", "1010", "4010", 500)
		rev, err := h.acct.ReverseJournal(ctx, j)
		st := accJournalStatus(h, tid, uid, j)
		r.note("Correction through reversal: original %s status=%s reversal=%s err=%v", b3Short(j, 8), st, b3Short(rev, 8), opsBoolErr(err))
		if err != nil || st != "reversed" {
			r.defect("Correction reversal failed: err=%v originalStatus=%s", err, st)
		}
	case 367:
		agentUID := h.mkUser(tid, "manager")
		_, _, err := h.acct.PostJournal(ctxAgent(tid, agentUID, "manager"), "2027-03-31", "agent accrual", "manual", "", "", []accounting.JournalLineInput{{AccountCode: "5010", DebitCents: 100}, {AccountCode: "2010", CreditCents: 100}})
		r.note("Agent-actor accrual posting without approval err=%v; blocked by agent guard", opsBoolErr(err))
		if err == nil {
			r.defect("Agent posted an accrual journal without human approval")
		}
	case 421:
		_, err := accSimplePost(h, tid, uid, "2027-03-05", "9999", "4010", 100)
		r.note("Missing account mapping test: posting to unmapped account 9999 err=%v", opsBoolErr(err))
		if err == nil {
			r.defect("Posting with missing account mapping was accepted")
		}
	default:
		_, _ = accSimplePost(h, tid, uid, "2027-03-05", "1010", "4010", 1000)
		r.note("Close scenario %s (%s): baseline journal posted and period/close tables present; required governance/close workflow is not implemented", sp.ID, sp.Section)
		accLegacyApply(h, &r, sp.ID, sp.Title, sp.Section)
		r.note("%s", b8Gap(sp.Section))
	}
	return r
}

func daysInMonth(y, m int) int {
	switch m {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if y%4 == 0 && (y%100 != 0 || y%400 == 0) {
			return 29
		}
		return 28
	}
	return 30
}
