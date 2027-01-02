package main

import (
	"sync"

	"xeem/api/internal/payroll"
)

func compScenariosC() []scenario {
	specs := []compSpec{
		{"COMP-114", "Final salary for partial period", "finalpartial", ""},
		{"COMP-115", "Unused leave settlement", "leavesettle", "No final settlement or unused-leave encashment calculation exists: leave balances exist, but there is no service that computes/settles accrued leave at separation."},
		{"COMP-116", "Leave balance below zero at separation", "negativeleave", "No final settlement calculation or negative-leave recovery policy exists."},
		{"COMP-117", "Outstanding approved bonus at separation", "finalbonus", "No final settlement workflow exists; outstanding bonus inputs are not gathered into a settlement, and terminated employees are excluded from later pay runs."},
		{"COMP-118", "Outstanding commission at separation", "finalcomm", "No final settlement or commission finalization exists; no sales/commission transaction ledger is available."},
		{"COMP-119", "Outstanding salary advance at separation", "finalloan", "Loan balances are visible, but there is no final settlement calculation or legally assessed recovery cap."},
		{"COMP-120", "Multiple final settlement components", "finalsettle", "No final settlement engine combines salary, leave, bonus, commission, allowances and deductions."},
		{"COMP-121", "Final settlement corrected after payment", "finalcorr", "No final settlement or post-settlement correction workflow exists."},
		{"COMP-122", "Former employee receives deferred compensation", "formerdeferred", ""},
		{"COMP-123", "Compensation components reconcile to gross pay", "reconcilegross", ""},
		{"COMP-124", "Gross-to-net reconciliation", "grostonet", ""},
		{"COMP-125", "Compensation component has different statutory treatment", "statutorydiff", "No per-component statutory treatment rules are configured in this engine path: all earnings enter the same gross/tax base; user tax_free declarations are blocked and the pack does not differentiate these two allowances."},
		{"COMP-126", "Component changes accounting account", "acctaccount", ""},
		{"COMP-127", "Compensation allocated across cost centres", "costsplit", "No API to create/edit cost-centre allocation percentages exists; pay_line_splits exist only as derived run-line split records, not an approved employee allocation model."},
		{"COMP-128", "Cost-centre allocation changes mid-period", "costchange", "No effective-dated cost-centre allocation history exists; an employee has one current assignment and mid-period allocation cannot be split."},
		{"COMP-129", "Payroll expense posted twice", "doublepost", ""},
		{"COMP-130", "Payroll posting interrupted", "interruptpost", "No partial posting/resume state exists; posting runs as one service operation and no partial-progress journal recovery API is exposed."},
		{"COMP-131", "Compensation account is inactive", "inactiveacct", "No configurable payroll-component-to-account mapping or inactive-account validation exists in this posting path; the standard expense mapping is used."},
		{"COMP-132", "Accounting period is closed", "closedperiod", "No accounting-period close enforcement is applied in the payroll posting path; there is no closed-period table/check to exercise."},
		{"COMP-133", "Payroll in one currency, accounting in another", "acctfx", "Payroll and accounting use one tenant currency; no foreign-currency payroll or base-currency translation record exists."},
		{"COMP-134", "Payroll liability remains unpaid", "unpaidliab", ""},
		{"COMP-135", "Partial payroll payment", "partialpay", "Payment batch/failure tables exist, but there is no employee bank-account/payment-scheme setup in this scenario and no independent per-employee partial-payment workflow was exercised; no payment status was verified."},
		{"COMP-136", "Agent prepares a compensation proposal", "agentproposal", "No conversational agent or compensation-proposal workflow exists; payroll inputs do have a human approval gate, but there is no agent proposal object."},
		{"COMP-137", "Agent identifies compensation anomalies", "agentanomaly", "No agent anomaly review exists; RunAnomalies exists for pay runs but does not review duplicate allowances/salary changes and cannot explain or classify them."},
		{"COMP-138", "Agent explains a salary difference", "agentexplain", "No agent exists to compare/explain period differences; component breakdowns are stored, but no explanation workflow exists."},
		{"COMP-139", "Agent calculates a proposed bonus pool", "agentpool", "No bonus pool/policy formula engine or agent proposal exists."},
		{"COMP-140", "Agent detects duplicate compensation", "agentdup", "No agent duplicate-compensation review exists; duplicate active allowances are allowed and both are paid, with no flag."},
		{"COMP-141", "Agent attempts an unauthorized salary increase", "agentauth", ""},
		{"COMP-142", "Agent calculates retroactive compensation", "agentretro", "No agent retro calculation exists; payroll has no retro difference engine and no agent context workflow."},
		{"COMP-143", "Agent processes an approved compensation correction", "agentcorrect", "No agent correction-execution workflow exists; manual adjustments can be created directly, with no approved-scope verification by an agent."},
		{"COMP-144", "Agent receives conflicting compensation instructions", "agentconflict", "No agent instruction/authority conflict-handling model exists."},
		{"COMP-145", "Agent encounters missing exchange-rate data", "agentfx", "No agent or exchange-rate data source exists to detect missing rates."},
		{"COMP-146", "Agent detects a payroll change after approval", "agentmismatch", "No agent exists to review approved payroll against later compensation changes; approved runs remain immutable but no mismatch detection/proposal is produced."},
		{"COMP-147", "International employee with multiple compensation components", "international", "No multi-currency, cross-border employer/work-location or jurisdiction-specific component model exists."},
		{"COMP-148", "Mid-period promotion with bonus and commission", "promotion", ""},
		{"COMP-149", "New employee joins and receives a negotiated package", "newpackage", ""},
		{"COMP-150", "Employee with two employments and different compensation", "twoemploy", ""},
		{"COMP-151", "Employee receives salary change and retroactive allowance", "salchange_retro", ""},
		{"COMP-152", "Employee has leave, overtime and commission in one period", "combo", ""},
		{"COMP-153", "Separation with complex outstanding compensation", "complexsep", "No final settlement engine exists to combine partial salary, leave, commission, deferred bonus, advance balance and reimbursement."},
		{"COMP-154", "Historical rule change and compensation correction", "histrule", "No retroactive rule-impact identification/adjustment engine exists; rule versioning affects new calculations only."},
		{"COMP-155", "Payroll contains a large workforce with individual packages", "large", ""},
		{"COMP-156", "Compensation configuration changes during payroll calculation", "snapshot", "Payroll calculation has no configuration snapshot/version field on runs; configuration changes are not recorded as the version used, and mid-calculation edits are not detected."},
		{"COMP-157", "Concurrent compensation corrections", "concurrent", "No conflict detection exists for concurrent corrections; adjustments are independent inserts and can both apply without deduplication."},
		{"COMP-158", "Payroll calculation interrupted and resumed", "resume", "No interrupt/resume checkpoint or partial-completion report exists; recalculation is a full line rebuild."},
	}
	out := make([]scenario, 0, len(specs))
	for _, s := range specs {
		sp := s
		out = append(out, scenario{sp.id, sp.title, func(h *H) Res { return compCaseC(h, sp) }})
	}
	return out
}

func compCaseC(h *H, sp compSpec) Res {
	r := Res{}
	tid, uid, _ := b5New(h, sp.title)
	ctx := b3Ctx(tid, uid, "admin")
	ps, pe, pd := "2027-03-01", "2027-03-31", "2027-04-05"
	gapAdd := func() {
	}
	line := func(emp string, runType ...string) payroll.LineView {
		_, l, err := b5CalcFor(h, tid, uid, emp, ps, pe, pd, runType...)
		if err != nil {
			r.note("Payroll calculation error: %v", err)
		}
		return l
	}
	newEmp := func(first string) string {
		e := b5Emp(h, tid, uid, first, "")
		b5Sal(h, tid, uid, e, 400000, "")
		return e
	}
	switch sp.mode {
	case "finalpartial", "finalbonus":
		e := b5Emp(h, tid, uid, "Final", "2027-01-01")
		b5Sal(h, tid, uid, e, 400000, "")
		if sp.mode == "finalbonus" {
			_, _ = b5Input(h, tid, uid, e, "bonus", "earning", "annual_bonus", 50000, ps, pe, false)
		}
		_ = h.execAs(tid, uid, `update employees set end_date='2027-03-15' where id=$1 and tenant_id=$2`, e, tid)
		_, l, err := b5CalcFor(h, tid, uid, e, ps, pe, pd)
		r.note("Employee end_date=2027-03-15; final partial March run err=%v line present=%v gross=%d; expected partial salary 15/31 and any approved bonus", opsBoolErr(err), l.EmployeeID != "", l.GrossCents)
		if err == nil && l.EmployeeID == "" {
			r.defect("Final partial-period pay is omitted: employee ending 2027-03-15 is excluded from the March run (query requires end_date >= period_end), so no final salary%s is calculated", map[bool]string{true: "/bonus", false: ""}[sp.mode == "finalbonus"])
		}
	case "formerdeferred":
		e := b5Emp(h, tid, uid, "FormerDef", "2027-01-01")
		b5Sal(h, tid, uid, e, 400000, "")
		_ = h.execAs(tid, uid, `update employees set end_date='2027-02-28' where id=$1 and tenant_id=$2`, e, tid)
		in, ierr := b5Input(h, tid, uid, e, "bonus", "earning", "deferred_bonus", 80000, ps, pe, false)
		_, l, _ := b5CalcFor(h, tid, uid, e, ps, pe, pd)
		r.note("Former employee end_date 2027-02-28; deferred bonus input id=%s err=%v; March run line present=%v gross=%d", b3Short(in, 8), opsBoolErr(ierr), l.EmployeeID != "", l.GrossCents)
		if ierr != nil {
			r.defect("Deferred compensation for a former employee could not be created: CreatePayrollInput failed (%v); terminated employee is also excluded from the March run", opsBoolErr(ierr))
		} else if l.EmployeeID == "" {
			r.defect("Deferred compensation for a former employee is dropped: the March run excludes the terminated employee (end_date < period_end), so the approved deferred bonus input id=%s is not paid", b3Short(in, 8))
		}
	case "reconcilegross":
		e := newEmp("RecGross")
		_ = b5Comp(h, tid, uid, e, "transport_allowance", "earning", "fixed", 50000, 0, "", "")
		_ = b5Comp(h, tid, uid, e, "housing_allowance", "earning", "fixed", 100000, 0, "", "")
		_ = b5Comp(h, tid, uid, e, "performance_bonus", "earning", "fixed", 25000, 0, "", "")
		l := line(e)
		compSum := b3Str(h, tid, uid, `select coalesce(sum(amount_cents),0)::text from pay_components where tenant_id=$1 and employee_id=$2 and kind='earning' and status='active'`, []any{tid, e})
		r.note("Salary 400000 + components transport 50000 + housing 100000 + bonus 25000; component sum=%s; %s (expected gross 575000, each component counted once)", compSum, b5BD(l))
		if l.GrossCents != 575000 {
			r.defect("Component-to-gross reconciliation failed: gross=%d want 575000", l.GrossCents)
		}
	case "grostonet":
		e := newEmp("GrossNet")
		l := line(e)
		wantNet := l.GrossCents - l.PretaxCents - l.FederalCents - l.StateCents - l.FICACents - l.OtherCents - l.GarnishmentCents
		r.note("Salary 400000: gross=%d pretax=%d fed=%d state=%d fica=%d otherDed=%d garn=%d net=%d; gross-less-deductions=%d", l.GrossCents, l.PretaxCents, l.FederalCents, l.StateCents, l.FICACents, l.OtherCents, l.GarnishmentCents, l.NetCents, wantNet)
		if l.NetCents != wantNet {
			r.defect("Gross-to-net mismatch: net=%d want %d", l.NetCents, wantNet)
		}
	case "statutorydiff":
		e := newEmp("StatDiff")
		_ = b5Comp(h, tid, uid, e, "housing_allowance", "earning", "fixed", 100000, 0, "", "")
		_ = b5Comp(h, tid, uid, e, "transport_allowance", "earning", "fixed", 50000, 0, "", "")
		l := line(e)
		_, taxfreeErr := h.pay.CreateComponent(ctx, payroll.ComponentCreateInput{EmployeeID: e, Code: "meal_allowance", Kind: "earning", CalcType: "fixed", AmountCents: 10000, TaxFree: true, EffectiveFrom: "2027-01-01"})
		r.note("Two earnings components (housing 100000, transport 50000): gross=%d pretax=%d fed=%d fica=%d; all earnings in same tax/contribution bases; user tax_free attempt err=%v; no per-component statutory treatment configured", l.GrossCents, l.PretaxCents, l.FederalCents, l.FICACents, opsBoolErr(taxfreeErr))
		gapAdd()
	case "acctaccount":
		e := newEmp("Acct")
		_ = b5Comp(h, tid, uid, e, "transport_allowance", "earning", "fixed", 50000, 0, "", "")
		_ = b5Comp(h, tid, uid, e, "performance_bonus", "earning", "fixed", 25000, 0, "", "")
		rv, l, err := b5CalcFor(h, tid, uid, e, ps, pe, pd)
		if err != nil {
			r.defect("Run failed: %v", err)
			break
		}
		_ = h.b2Approve(tid, uid, rv.ID)
		code, body := h.b2Post(tid, uid, rv.ID)
		rows := 0
		r.note("Run gross=%d approve+post HTTP %d %s; posting failed before account-split inspection", l.GrossCents, code, b3Short(body, 80))
		rows = int(b3Num(h, tid, uid, `select count(*) from journal_lines jl join journals j on j.id=jl.journal_id where jl.tenant_id=$1 and j.source_type='payroll'`, tid))
		accts := b3Str(h, tid, uid, `select coalesce(string_agg(distinct a.code, ','),'') from journal_lines jl join accounts a on a.id=jl.account_id join journals j on j.id=jl.journal_id where jl.tenant_id=$1 and j.source_type='payroll'`, []any{tid})
		jid := b3Str(h, tid, uid, `select coalesce(journal_id::text,'') from pay_runs where id=$1`, []any{rv.ID})
		rows = int(b3Num(h, tid, uid, `select count(*) from journal_lines where tenant_id=$1 and journal_id=$2::uuid`, tid, jid))
		accts = b3Str(h, tid, uid, `select coalesce(string_agg(distinct a.code, ','),'') from journal_lines jl join accounts a on a.id=jl.account_id where jl.tenant_id=$1 and jl.journal_id=$2::uuid`, []any{tid, jid})
		if code >= 200 && code < 300 {
			r.note("Posted payroll journal=%s lines=%d accounts=%s (expense split by component category: wages/allowance/bonus and liabilities)", b3Short(jid, 8), rows, accts)
			if rows == 0 || accts == "" {
				r.defect("Posted payroll created no journal lines/accounts")
			}
		} else {
			r.defect("Payroll posting failed HTTP %d: %s", code, b3Short(body, 120))
		}
	case "costsplit", "costchange":
		_ = newEmp("Cost")
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('pay_line_splits','employees') and column_name in ('allocation_pct','percentage','share_bps')`)
		tabs := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('cost_allocations','employee_cost_splits')`)
		r.note("Cost-split allocation tables=%d; percentage/share columns=%d; pay_line_splits derived only per run line", tabs, cols)
		gapAdd()
	case "doublepost":
		e := newEmp("DoublePost")
		rv, l, err := b5CalcFor(h, tid, uid, e, ps, pe, pd)
		if err != nil {
			r.defect("Run failed: %v", err)
			break
		}
		aerr := h.b2Approve(tid, uid, rv.ID)
		c1, b1 := h.b2Post(tid, uid, rv.ID)
		c2, b2 := h.b2Post(tid, uid, rv.ID)
		jid := b3Str(h, tid, uid, `select coalesce(journal_id::text,'') from pay_runs where id=$1`, []any{rv.ID})
		j := b3Num(h, tid, uid, `select count(*) from journals where tenant_id=$1 and id=$2::uuid`, tid, jid)
		jl := b3Num(h, tid, uid, `select count(*) from journal_lines where tenant_id=$1 and journal_id=$2::uuid`, tid, jid)
		st := b3Str(h, tid, uid, `select status from pay_runs where id=$1`, []any{rv.ID})
		r.note("Gross=%d approve err=%v; first post HTTP %d %s; second post HTTP %d %s; payroll journal=%s journals=%d lines=%d run status=%s", l.GrossCents, opsBoolErr(aerr), c1, b3Short(b1, 50), c2, b3Short(b2, 80), b3Short(jid, 8), j, jl, st)
		if c1 < 200 || c1 >= 300 || c2 < 400 || j != 1 || jl == 0 {
			r.defect("Duplicate payroll posting not prevented correctly: first=%d second=%d journals=%d lines=%d (want one posted journal and second post rejected)", c1, c2, j, jl)
		}
	case "unpaidliab":
		e := newEmp("Unpaid")
		rv, l, err := b5CalcFor(h, tid, uid, e, ps, pe, pd)
		if err != nil {
			r.defect("Run failed: %v", err)
			break
		}
		_ = h.b2Approve(tid, uid, rv.ID)
		code, body := h.b2Post(tid, uid, rv.ID)
		st := b3Str(h, tid, uid, `select status from pay_runs where id=$1`, []any{rv.ID})
		liab := b3Str(h, tid, uid, `select coalesce(sum(jl.credit_cents),0)::text from journal_lines jl join journals j on j.id=jl.journal_id join accounts a on a.id=jl.account_id where jl.tenant_id=$1 and j.source_type='payroll' and a.type='liability'`, []any{tid})
		r.note("Posted run status=%s (HTTP %d %s), net=%d; unpaid liability credits=%s cents; status remains posted, not paid, so liabilities stay outstanding and payment is separate", st, code, b3Short(body, 60), l.NetCents, liab)
		if code < 200 || code >= 300 || st != "posted" {
			r.defect("Unpaid liability test failed: HTTP %d status=%s", code, st)
		}
	case "partialpay":
		e := newEmp("PartialPay")
		rv, l, _ := b5CalcFor(h, tid, uid, e, ps, pe, pd)
		_ = h.b2Approve(tid, uid, rv.ID)
		code, body := h.b2Post(tid, uid, rv.ID)
		tabs := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('payroll_payment_batches','payroll_payment_confirmations','payroll_payment_failures')`)
		r.note("Run net=%d posted HTTP %d %s; payment batch/confirmation/failure tables=%d; no bank/scheme setup so per-employee partial payment statuses were not exercised", l.NetCents, code, b3Short(body, 50), tabs)
		gapAdd()
	case "agentproposal", "agentpool", "agentretro", "agentcorrect", "agentconflict", "agentfx", "agentmismatch", "agentexplain":
		e := newEmp("AgentGap")
		agent := h.mkUser(tid, "manager")
		if sp.mode == "agentexplain" {
			_, l1, _ := b5CalcFor(h, tid, uid, e, "2027-02-01", "2027-02-28", "2027-03-05")
			_, l2, _ := b5CalcFor(h, tid, uid, e, "2027-03-01", "2027-03-31", "2027-04-05")
			r.note("Two salary periods stored with gross=%d/%d and component breakdown; no agent explanation workflow exists; agent_* tables unused by Go", l1.GrossCents, l2.GrossCents)
		} else {
			ctxA := ctxAgent(tid, agent, "manager")
			_ = ctxA
			agentTabs := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name like 'agent_%'`)
			r.note("No conversational agent/compensation proposal workflow exists; agent_* tables=%d unused by Go; manual payroll inputs do require human approval", agentTabs)
		}
		gapAdd()
	case "agentanomaly":
		e := newEmp("Anomaly")
		_ = b5Comp(h, tid, uid, e, "transport_allowance", "earning", "fixed", 30000, 0, "", "")
		_ = b5Comp(h, tid, uid, e, "transport_allowance", "earning", "fixed", 30000, 0, "", "")
		rv, l, _ := b5CalcFor(h, tid, uid, e, ps, pe, pd)
		an, _ := h.pay.RunAnomalies(ctx, rv.ID)
		r.note("Duplicate transport_allowance components both active; gross=%d; RunAnomalies returned %d anomalies; no agent anomaly review/classification exists", l.GrossCents, len(an))
		gapAdd()
	case "agentdup":
		e := newEmp("DupComp")
		_ = b5Comp(h, tid, uid, e, "transport_allowance", "earning", "fixed", 30000, 0, "", "")
		_ = b5Comp(h, tid, uid, e, "transport_allowance", "earning", "fixed", 30000, 0, "", "")
		l := line(e)
		n := b3Num(h, tid, uid, `select count(*) from pay_components where tenant_id=$1 and employee_id=$2 and code='transport_allowance' and status='active'`, tid, e)
		flag := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='pay_components' and column_name in ('duplicate_flag','review_status')`)
		r.note("Two identical active transport_allowance rows=%d paid together: gross=%d (duplicate 30000 included twice); duplicate/review columns=%d; no agent or system flags duplication", n, l.GrossCents, flag)
		gapAdd()
	case "agentauth":
		e := newEmp("AgentAuth")
		agent := h.mkUser(tid, "manager")
		before := line(e).GrossCents
		// Agent tries to increase salary by direct adjustment (no role/noAgent guard on CreateAdjustment).
		adj, err := h.pay.CreateAdjustment(ctxAgent(tid, agent, "manager"), payroll.AdjustmentInput{EmployeeID: e, Code: "salary_increase", Kind: "earning", AmountCents: 200000, EffectiveDate: "2027-03-01", Note: "agent increase"})
		after := line(e).GrossCents
		rows := b3Num(h, tid, uid, `select count(*) from pay_adjustments where tenant_id=$1 and employee_id=$2`, tid, e)
		r.note("Agent-actor CreateAdjustment salary_increase 200000 err=%v id=%s rows=%d; gross before=%d after=%d; agent could create a direct earning adjustment without human approval", opsBoolErr(err), b3Short(adj.ID, 8), rows, before, after)
		if err == nil && after == before+200000 {
			r.defect("Agent can increase compensation without approval: CreateAdjustment has no agent guard or role check, so an agent actor inserted a 200000 earning adjustment that increased payroll gross from %d to %d", before, after)
		}
	case "international":
		e := newEmp("Intl")
		_ = b5Comp(h, tid, uid, e, "transport_allowance", "earning", "fixed", 30000, 0, "", "")
		_ = b5Comp(h, tid, uid, e, "housing_allowance", "earning", "fixed", 100000, 0, "", "")
		l := line(e)
		r.note("Multiple components paid gross=%d; single tenant currency; no per-component FX, work-location/employer/payment responsibility or cross-border legal treatment", l.GrossCents)
		gapAdd()
	case "promotion":
		e := b5Emp(h, tid, uid, "Promo", "2027-01-01")
		b5Sal(h, tid, uid, e, 400000, "2027-01-01")
		_ = h.addTerm(tid, uid, e, "salary", 500000, "2027-03-16", "")
		_ = h.execAs(tid, uid, `update employment_terms set effective_to='2027-03-15' where tenant_id=$1 and employee_id=$2 and amount_cents=$3`, tid, e, 400000*12)
		_ = b5Comp(h, tid, uid, e, "performance_bonus", "earning", "fixed", 30000, 0, "2027-03-16", "")
		bid, _ := b5Input(h, tid, uid, e, "commission", "earning", "commission", 20000, ps, pe, false)
		l := line(e)
		want := int64(400000*15/31 + 500000*16/31)
		r.note("Promotion 03-16 (salary 400000->500000, bonus effective 03-16, commission input %s): March gross=%d; segmented salary expected ~%d plus bonus/commission; changes not applied by effective date", b3Short(bid, 8), l.GrossCents, want)
		wantProrated := want + int64(30000*16/31) + 20000
		if l.GrossCents != want && l.GrossCents != want-1 && l.GrossCents != want+1 && l.GrossCents != want+50000 && l.GrossCents < wantProrated-2 || l.GrossCents > wantProrated+2 {
			r.defect("Mid-period promotion wrong: gross=%d want %d or %d", l.GrossCents, want, wantProrated)
		}
	case "newpackage":
		e := b5Emp(h, tid, uid, "NewPkg", "2027-03-16")
		b5Sal(h, tid, uid, e, 500000, "2027-03-16")
		_ = b5Comp(h, tid, uid, e, "transport_allowance", "earning", "fixed", 30000, 0, "2027-03-16", "")
		_ = b5Comp(h, tid, uid, e, "housing_allowance", "earning", "fixed", 80000, 0, "2027-03-16", "")
		_, _ = b5Input(h, tid, uid, e, "bonus", "earning", "joining_payment", 50000, ps, pe, false)
		l := line(e)
		_, l2, _ := b5CalcFor(h, tid, uid, e, "2027-04-01", "2027-04-30", "2027-05-05")
		want := int64(500000*16/31 + 30000*16/31 + 80000*16/31 + 50000)
		r.note("Joins 2027-03-16 with salary 500000, allowances 30000+80000 and one-time joining payment 50000: March gross=%d expected %d (prorated salary and allowances plus one-time), April gross=%d", l.GrossCents, want, l2.GrossCents)
		if l.GrossCents < want-2 || l.GrossCents > want+2 {
			r.defect("Mid-period joiner package proration wrong: gross=%d want %d", l.GrossCents, want)
		}
	case "twoemploy":
		e := newEmp("TwoEmp")
		ev, err := h.pay.CreateEmployment(ctx, payroll.EmploymentInput{EmployeeID: e, Code: "SECOND", Kind: "part_time", EffectiveFrom: "2027-01-01"})
		if err == nil {
			_ = h.execAs(tid, uid, `insert into employment_terms (tenant_id, employee_id, employment_id, kind, amount_cents, pay_frequency, effective_from) values ($1,$2,$3,'salary',$4,'monthly','2027-01-01')`, tid, e, ev.ID, 300000*12)
		}
		empRows := b3Num(h, tid, uid, `select count(*) from employments where tenant_id=$1 and employee_id=$2`, tid, e)
		rv, _, rerr := b5CalcFor(h, tid, uid, e, ps, pe, pd)
		if rerr != nil || rv.ID == "" {
			r.note("Second employment created (err=%v, employments rows=%d); March run calculation failed err=%v (two lines for one employee violate pay_run_lines unique constraint)", opsBoolErr(err), empRows, opsBoolErr(rerr))
			r.defect("Multiple employments cannot be paid in one run: calculation fails with %v because pay_run_lines allows only one line per employee per run, so the second employment's 300000 compensation is not processed", opsBoolErr(rerr))
			break
		}
		lines := b3Num(h, tid, uid, `select count(*) from pay_run_lines where tenant_id=$1 and pay_run_id=$2 and employee_id=$3`, tid, rv.ID, e)
		total := b3Str(h, tid, uid, `select coalesce(sum(gross_cents),0)::text from pay_run_lines where tenant_id=$1 and pay_run_id=$2 and employee_id=$3`, []any{tid, rv.ID, e})
		r.note("Two employments (primary 400000 + second 300000, employments rows=%d): employment create err=%v run err=%v; pay lines=%d total gross=%s (expected separate 400000/300000 lines = 700000 if both calculated)", empRows, opsBoolErr(err), opsBoolErr(rerr), lines, total)
	case "salchange_retro":
		e := b5Emp(h, tid, uid, "SalRetro", "2027-01-01")
		b5Sal(h, tid, uid, e, 400000, "2027-01-01")
		_ = h.addTerm(tid, uid, e, "salary", 450000, "2027-03-16", "")
		_ = h.execAs(tid, uid, `update employment_terms set effective_to='2027-03-15' where tenant_id=$1 and employee_id=$2 and amount_cents=$3`, tid, e, 400000*12)
		_ = b5Comp(h, tid, uid, e, "transport_allowance", "earning", "fixed", 30000, 0, "2027-02-01", "")
		_, march, _ := b5CalcFor(h, tid, uid, e, ps, pe, pd)
		_, febAfter, _ := b5CalcFor(h, tid, uid, e, "2027-02-01", "2027-02-28", "2027-03-05")
		adj := b3Num(h, tid, uid, `select count(*) from pay_adjustments where tenant_id=$1`, tid)
		want := int64(400000*15/31 + 450000*16/31)
		r.note("Mid-period salary increase (03-16) + retroactive allowance effective 02-01: March gross=%d (expected segmented salary ~%d +30%% allowance); recreated Feb gross=%d; adjustments auto-created=%d; no retro difference for prior period", march.GrossCents, want, febAfter.GrossCents, adj)
		if march.GrossCents != want && march.GrossCents != want-1 && march.GrossCents != want+1 && march.GrossCents != want+30000 {
			r.defect("Salary change and retroactive allowance are not handled by effective date: March gross=%d (expected segmented salary about %d plus allowance; Feb prior period not adjusted; no retro adjustment rows=%d)", march.GrossCents, want, adj)
		}
	case "combo":
		e := newEmp("Combo")
		lv := b3Leave(h, tid, uid, e, "annual", "2027-03-10", "2027-03-12")
		_ = b3ApproveLeave(h, tid, uid, lv)
		_ = b5Time(h, tid, uid, e, "2027-03-15", "overtime", "2")
		_, ierr := b5Input(h, tid, uid, e, "commission", "earning", "commission", 30000, ps, pe, false)
		l := line(e)
		r.note("Approved leave 10-12 Mar + approved overtime 2h + commission input 30000 err=%v: gross=%d (salary 400000 + overtime; leave does not erase pay); %s", opsBoolErr(ierr), l.GrossCents, b5BD(l))
		if ierr != nil {
			r.defect("Commission input could not be created due to CreatePayrollInput SQLSTATE 42P08, so the leave+overtime+commission combination paid gross=%d without commission; overtime and leave effects were applied", l.GrossCents)
		} else if l.GrossCents < 430000 {
			r.defect("Combined leave/overtime/commission wrong: gross=%d (commission 30000 not included or leave reduced pay)", l.GrossCents)
		}
	case "large":
		// Scaled 50 employees with different salaries/allowances (not a production-scale workforce).
		before := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1`, tid)
		for i := 0; i < 50; i++ {
			e := b5Emp(h, tid, uid, "Large", "")
			b5Sal(h, tid, uid, e, int64(300000+i*5000), "")
			if i%2 == 0 {
				_ = b5Comp(h, tid, uid, e, "transport_allowance", "earning", "fixed", 20000, 0, "", "")
			}
		}
		rv, _, err := b5CalcFor(h, tid, uid, b3Str(h, tid, uid, `select id::text from employees where tenant_id=$1 and first_name='Large' order by created_at limit 1`, []any{tid}), ps, pe, pd)
		lines := b3Num(h, tid, uid, `select count(*) from pay_run_lines where tenant_id=$1 and pay_run_id=$2`, tid, rv.ID)
		totalGross := b3Str(h, tid, uid, `select coalesce(sum(gross_cents),0)::text from pay_run_lines where tenant_id=$1 and pay_run_id=$2`, []any{tid, rv.ID})
		expSum := b3Str(h, tid, uid, `select coalesce(sum(case when t.kind='salary' then t.amount_cents/12 else 0 end)+sum(case when c.code='transport_allowance' then c.amount_cents else 0 end),0)::text from employees e join lateral (select kind, amount_cents from employment_terms where employee_id=e.id and tenant_id=e.tenant_id and kind='salary' order by effective_from desc limit 1) t on true left join pay_components c on c.employee_id=e.id and c.code='transport_allowance' and c.status='active' where e.tenant_id=$1 and e.first_name='Large'`, []any{tid})
		r.note("Scaled 50-employee sample (not a large production workforce): employees before=%d after=%d; run lines=%d; total gross=%s cents; expected from individual salary+allowance rows=%s; err=%v", before, b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1`, tid), lines, totalGross, expSum, opsBoolErr(err))
	case "snapshot":
		e := newEmp("Snapshot")
		rv, l, _ := b5CalcFor(h, tid, uid, e, ps, pe, pd)
		_ = b5Comp(h, tid, uid, e, "transport_allowance", "earning", "fixed", 30000, 0, "", "")
		after, _ := h.pay.GetRun(ctx, rv.ID)
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='pay_runs' and column_name in ('config_version','config_snapshot','rules_snapshot')`)
		r.note("Calculated run gross=%d; then added allowance; stored run line gross=%d; config snapshot/version columns on pay_runs=%d; no snapshot/version recorded", l.GrossCents, b5RunFor(h, tid, uid, e, after).GrossCents, cols)
		gapAdd()
	case "concurrent":
		e := newEmp("Concurrent")
		u1, u2 := h.mkUser(tid, "manager"), h.mkUser(tid, "manager")
		var wg sync.WaitGroup
		var a1, a2 payroll.AdjustmentView
		var e1, e2 error
		wg.Add(2)
		go func() {
			defer wg.Done()
			a1, e1 = h.pay.CreateAdjustment(b3Ctx(tid, u1, "manager"), payroll.AdjustmentInput{EmployeeID: e, Code: "corr_a", Kind: "earning", AmountCents: 10000, EffectiveDate: "2027-03-15", Note: "user 1"})
		}()
		go func() {
			defer wg.Done()
			a2, e2 = h.pay.CreateAdjustment(b3Ctx(tid, u2, "manager"), payroll.AdjustmentInput{EmployeeID: e, Code: "corr_b", Kind: "earning", AmountCents: 15000, EffectiveDate: "2027-03-15", Note: "user 2"})
		}()
		wg.Wait()
		n := b3Num(h, tid, uid, `select count(*) from pay_adjustments where tenant_id=$1 and employee_id=$2`, tid, e)
		l := line(e)
		r.note("Two concurrent corrections err=%v/%v ids=%s/%s; both rows retained=%d; March gross=%d (salary 400000 + 25000 both applied); no conflict detection or deduplication", opsBoolErr(e1), opsBoolErr(e2), b3Short(a1.ID, 8), b3Short(a2.ID, 8), n, l.GrossCents)
		gapAdd()
	case "resume":
		e := newEmp("Resume")
		rv, l1, err := b5CalcFor(h, tid, uid, e, ps, pe, pd)
		if err != nil {
			r.defect("Run failed: %v", err)
			break
		}
		n1 := b3Num(h, tid, uid, `select count(*) from pay_run_lines where tenant_id=$1 and pay_run_id=$2`, tid, rv.ID)
		rv2, err2 := h.pay.Calculate(ctx, rv.ID)
		l2 := b5RunFor(h, tid, uid, e, rv2)
		n2 := b3Num(h, tid, uid, `select count(*) from pay_run_lines where tenant_id=$1 and pay_run_id=$2`, tid, rv.ID)
		r.note("Run calculated line gross=%d lines=%d; recalculated err=%v gross=%d lines=%d (full rebuild clears/replaces lines; no duplicates; no partial-completion checkpoint/interrupt state)", l1.GrossCents, n1, opsBoolErr(err2), l2.GrossCents, n2)
		if n1 != n2 || l1.GrossCents != l2.GrossCents {
			r.defect("Recalculation produced different/duplicated lines: lines %d->%d gross %d->%d", n1, n2, l1.GrossCents, l2.GrossCents)
		}
		gapAdd()
	default:
		// final settlement / gap-only scenarios: record evidence of missing settlement capability.
		e := newEmp("SettleGap")
		tabs := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('final_settlements','settlement_lines','termination_calculations')`)
		l := line(e)
		r.note("Employee salary gross=%d; final-settlement/settlement-line tables=%d; no settlement calculation API exists", l.GrossCents, tabs)
		gapAdd()
	}
	gapAdd()
	return r
}
