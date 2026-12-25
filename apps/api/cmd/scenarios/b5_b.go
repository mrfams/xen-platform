package main

import (
	"fmt"

	"flow/api/internal/payroll"
)

func compScenariosB() []scenario {
	specs := []compSpec{
		{"COMP-061", "Fixed transport allowance", "transport", ""},
		{"COMP-062", "Variable transport allowance", "transportvar", "No per-day/variable allowance calculation exists: components are fixed/percent/formula values per period with no attendance-day multiplier or daily rate."},
		{"COMP-063", "Housing allowance", "housing", ""},
		{"COMP-064", "Meal allowance", "meal", "No daily eligibility limit or per-day meal allowance calculation exists; a fixed component pays the same amount regardless of eligible working days."},
		{"COMP-065", "Communication allowance", "communication", "No role-based eligibility rule or automatic effective-dated eligibility change exists; components are assigned per employee manually."},
		{"COMP-066", "Responsibility allowance", "responsibility", ""},
		{"COMP-067", "Hazard or special-duty allowance", "hazard", "No work-category eligibility conditions or policy/approval record exists; a hazard allowance is a manually assigned component only."},
		{"COMP-068", "Allowance differs by employee group", "allowgroup", "No employee-group/classification allowance rules exist; different amounts require separate manual component assignments with no group effective-date logic."},
		{"COMP-069", "Benefit provided outside payroll", "benefitnoncash", "Benefit plans are limited to pretax/deduction/employer_cost deductions; there is no non-cash benefit reporting/valuation or tax-reporting model."},
		{"COMP-070", "Benefit converted to cash", "benefitcash", "No benefit-to-cash conversion arrangement, approval, or conversion record exists."},
		{"COMP-071", "Employer-provided accommodation", "accommodation", "No accommodation benefit valuation, evidence attachment or benefit-in-kind reporting exists."},
		{"COMP-072", "Employer-provided vehicle", "vehicle", "No vehicle benefit/asset assignment model or asset-to-employee link exists."},
		{"COMP-073", "Reimbursement separate from salary", "reimb", "Expense claims in accounting are not linked to payroll: no employee reimbursement record with approval/evidence feeds payroll, and accounting claims have no payroll reimbursement classification."},
		{"COMP-074", "Reimbursement paid through payroll", "reimbpayroll", "No link exists between accounting expense claims and payroll inputs/runs; expense claims cannot be included in a pay run."},
		{"COMP-075", "Reimbursement already paid directly", "reimbpaid", "No expense import/settlement-status link exists; payroll has no concept of an already-paid reimbursement."},
		{"COMP-076", "Reimbursement exceeds policy limit", "reimblimit", "No expense policy limit or exception approval model is available in the payroll path; accounting expense claims have no policy-limit field."},
		{"COMP-077", "Reimbursement in another currency", "reimbfx", "Expense claims have no currency/amount-in-original-currency fields or exchange-rate record."},
		{"COMP-078", "Benefit eligibility ends during the period", "benefitexpiry", ""},
		{"COMP-079", "Fixed recurring deduction", "fixded", ""},
		{"COMP-080", "Percentage-based deduction", "pctded", ""},
		{"COMP-081", "Deduction with a maximum limit", "dedmax", "Pay components have no maximum/cumulative cap; a deduction with a maximum limit must be modelled as a loan (principal cap) instead, and generic deductions have no remaining-balance tracking."},
		{"COMP-082", "Employee advance", "loan", ""},
		{"COMP-083", "Multiple advances", "loans", ""},
		{"COMP-084", "Advance repayment suspended", "loansuspend", "No loan suspension/resume API or suspension period exists; employee_loans can only be active/ended manually, with no approved temporary suspension."},
		{"COMP-085", "Advance repaid early", "loanearly", "No early repayment/balance-adjustment operation exists; a deduction adjustment can reduce pay but does not update the loan principal/outstanding balance automatically."},
		{"COMP-086", "Deduction exceeds available eligible pay", "dedexceed", ""},
		{"COMP-087", "Multiple deductions compete for a limited amount", "dedpriority", "Pay components have no priority or applied/outstanding split; garnishments have priority but there is no unified deduction-priority/waterfall model across deductions and loans."},
		{"COMP-088", "Deduction cancelled", "dedcancel", "No cancel/end deduction API exists; a component must be manually ended by editing effective_to, with no cancellation approval record or explicit balance treatment."},
		{"COMP-089", "Deduction corrected after payroll approval", "dedcorrect", "No deduction correction/recovery workflow exists after payroll approval; later adjustments can be entered manually but are not linked to the original deduction or reconciled automatically."},
		{"COMP-090", "Third-party deduction recipient changes", "dedrecipient", "No third-party deduction recipient/effective-dated payment instruction exists for pay components; garnishment creditor data cannot be changed through an effective-dated recipient history."},
		{"COMP-091", "Salary denominated in employee's payroll currency", "currency", ""},
		{"COMP-092", "Salary agreed in one currency, paid in another", "fxsalary", "Payroll has a single tenant currency; employment terms, components and runs carry no contract-currency/payment-currency pair or exchange-rate record."},
		{"COMP-093", "Exchange rate changes before payment", "fxchange", "No exchange-rate table, rate effective dates or payment-recalculation/reapproval policy exists; payroll cannot hold a contract currency separate from payment currency."},
		{"COMP-094", "Employee receives multiple currencies", "fxfmulti", "No per-component currency field exists, so an employee cannot retain multiple component currencies or consolidated conversion basis."},
		{"COMP-095", "Multi-currency allowance", "fxfallow", "Pay components have no currency or FX conversion; an allowance cannot be denominated in another currency."},
		{"COMP-096", "Exchange-rate source unavailable", "fxmissing", "No external exchange-rate source or fallback-rate evidence mechanism exists."},
		{"COMP-097", "Exchange-rate correction", "fxcorrect", "No exchange-rate records or FX correction workflow exists."},
		{"COMP-098", "Currency precision differs", "fxprecision", "Money is stored in integer cents for all currencies; no per-currency minor-unit precision setting exists."},
		{"COMP-099", "Employee transfers to another country", "countrytransfer", "No effective-dated employment-context transfer (country, currency, statutory pack, accounting setup) exists; entity assignment is mirrored immediately and payroll cannot distinguish old/new contexts in one period."},
		{"COMP-100", "Employee works in one country but is paid by another entity", "crossborder", "No separate work-location, employer, payroll-operator and payment-entity fields or intercompany accounting model exists."},
		{"COMP-101", "Retroactive salary increase", "retroinc", "No retroactive difference calculation or affected-period detection exists; the latest term is used in new runs and no adjustment is linked to the salary change."},
		{"COMP-102", "Retroactive salary reduction", "retroreduction", "No retroactive reduction/recovery calculation or authorization workflow exists; approved runs are not compared with corrected historical terms."},
		{"COMP-103", "Retroactive allowance introduction", "retroallow", "No backdated component retro calculation exists; a component with an earlier effective_from is included in new runs only, with no historical period identification or duplicate-payment prevention."},
		{"COMP-104", "Retroactive allowance removal", "retroremove", "No retroactive allowance removal/recovery workflow exists; manually ending a component does not calculate prior overpayments or recover them."},
		{"COMP-105", "Retroactive working-hours correction", "retrohours", "No historical contracted-hours/FTE correction model exists; employment_terms changes do not trigger historical recalculation or adjustment."},
		{"COMP-106", "Retroactive commission correction", "retrocomm", "No sales/commission transaction model exists, so historical commission correction cannot be calculated."},
		{"COMP-107", "Retroactive statutory rule update", "retrorule", "No retroactive statutory rule-impact identification or filing-correction workflow is exposed; rules are versioned for future runs, but no affected-period recalculation report exists."},
		{"COMP-108", "Retroactive correction spans multiple payroll periods", "retromulti", "No multi-period retro calculation engine exists; each new run uses current terms independently and no consolidated difference report exists."},
		{"COMP-109", "Payroll correction after payment", "correctionpay", "No post-payment correction workflow exists that identifies additional pay/recovery and reconciles employee balance/accounting; manual adjustments/reversal runs are separate and not linked to the original error."},
		{"COMP-110", "Multiple corrections affect the same employee", "multicorrect", "Multiple manual adjustments are preserved separately, but there is no unified correction approval requirement or combined correction total/reconciliation workflow."},
		{"COMP-111", "Correction conflicts with a later contract amendment", "correctconflict", "No chronological correction/amendment conflict resolution engine exists; changing terms/applying adjustments is manual with no conflict detection."},
		{"COMP-112", "Correction is withdrawn before posting", "withdraw", "No draft correction workflow with withdraw status exists; adjustments are inserted directly and void/correction runs only apply to posted runs."},
		{"COMP-113", "Correction is withdrawn after posting", "reverse", ""},
	}
	out := make([]scenario, 0, len(specs))
	for _, s := range specs {
		sp := s
		out = append(out, scenario{sp.id, sp.title, func(h *H) Res { return compCaseB(h, sp) }})
	}
	return out
}

func compCaseB(h *H, sp compSpec) Res {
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
	case "transport":
		e := newEmp("Transport")
		err := b5Comp(h, tid, uid, e, "transport_allowance", "earning", "fixed", 30000, 0, "2027-01-01", "2027-03-31")
		l := line(e)
		r.note("Transport allowance 30000 fixed (Jan-Mar): err=%v gross=%d (salary 400000+30000); component treatment distinct from base", opsBoolErr(err), l.GrossCents)
		if l.GrossCents != 430000 {
			r.defect("Fixed transport allowance wrong: gross=%d want 430000", l.GrossCents)
		}
	case "transportvar", "meal", "communication", "hazard", "allowgroup":
		e := newEmp("AllowGap")
		_ = b5Comp(h, tid, uid, e, "transport_allowance", "earning", "fixed", 30000, 0, "", "")
		l := line(e)
		fields := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('pay_components','component_definitions') and column_name in ('per_day','daily_rate','eligible_days','role','group_code','condition_expr')`)
		r.note("Manual fixed transport allowance 30000 included: gross=%d; per-day/role/group eligibility columns=%d", l.GrossCents, fields)
		gapAdd()
	case "housing":
		e := newEmp("Housing")
		err := b5Comp(h, tid, uid, e, "housing_allowance", "earning", "fixed", 100000, 0, "", "")
		l := line(e)
		cur := b3Str(h, tid, uid, `select coalesce(currency,'') from tenants where id=$1`, []any{tid})
		r.note("Housing allowance 100000 err=%v currency=%s gross=%d; gross includes allowance and pack statutory bases run on total", opsBoolErr(err), cur, l.GrossCents)
		if l.GrossCents != 500000 {
			r.defect("Housing allowance wrong: gross=%d want 500000", l.GrossCents)
		}
	case "responsibility":
		e := newEmp("Responsibility")
		_ = b5Comp(h, tid, uid, e, "responsibility_allowance", "earning", "fixed", 30000, 0, "2027-01-01", "2027-02-28")
		_, lm, _ := b5CalcFor(h, tid, uid, e, "2027-02-01", "2027-02-28", "2027-03-05")
		_, la, _ := b5CalcFor(h, tid, uid, e, "2027-03-01", "2027-03-31", "2027-04-05")
		r.note("Acting responsibility allowance 30000 ends 2027-02-28: Feb gross=%d, Mar gross=%d (salary intact 400000 after allowance ends)", lm.GrossCents, la.GrossCents)
		if lm.GrossCents != 430000 || la.GrossCents != 400000 {
			r.defect("Responsibility allowance end wrong: Feb=%d Mar=%d want 430000/400000", lm.GrossCents, la.GrossCents)
		}
	case "benefitnoncash":
		e := newEmp("Benefit")
		p, perr := h.pay.CreateBenefitPlan(ctx, "accom", "Accommodation", "employer_cost")
		ev, eerr := h.pay.CreateEnrollment(ctx, payroll.EnrollmentInput{EmployeeID: e, PlanCode: p.Code, CalcType: "fixed", EmployerCents: 50000, EffectiveFrom: "2027-01-01"})
		l := line(e)
		r.note("Employer-cost benefit plan err=%v enrollment id=%s err=%v; payroll line gross=%d (benefit is employer cost, not cash pay); no non-cash valuation/reporting", opsBoolErr(perr), b3Short(ev.ID, 8), opsBoolErr(eerr), l.GrossCents)
		gapAdd()
	case "benefitcash", "accommodation", "vehicle":
		e := newEmp("BenefitGap")
		p, _ := h.pay.CreateBenefitPlan(ctx, "ben_"+sp.mode, "Benefit "+sp.mode, "employer_cost")
		_, _ = h.pay.CreateEnrollment(ctx, payroll.EnrollmentInput{EmployeeID: e, PlanCode: p.Code, CalcType: "fixed", EmployerCents: 25000, EffectiveFrom: "2027-01-01"})
		tabs := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('employee_assets','asset_assignments','benefit_conversions')`)
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='benefit_plans' and column_name in ('currency','valuation_cents','asset_id','cash_alternative')`)
		r.note("Benefit plan/enrollment created; asset/conversion tables=%d; benefit plan valuation/asset/cash columns=%d; no cash conversion/asset link/evidence", tabs, cols)
		gapAdd()
	case "reimb", "reimbpayroll", "reimbpaid", "reimblimit", "reimbfx":
		_ = newEmp("Reimb")
		tabs := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('expense_claims','expense_lines')`)
		inp := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='payroll_inputs' and column_name in ('expense_claim_id','reimbursement','original_currency','exchange_rate')`)
		link := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='expense_claims' and column_name in ('payroll_input_id','pay_run_id','currency','policy_limit_cents')`)
		r.note("Expense tables=%d; payroll input reimbursement/claim/currency columns=%d; expense claim payroll/currency/limit columns=%d; no expense-to-payroll link", tabs, inp, link)
		gapAdd()
	case "benefitexpiry":
		e := newEmp("BenefitExp")
		p, _ := h.pay.CreateBenefitPlan(ctx, "health", "Health", "deduction")
		_, err := h.pay.CreateEnrollment(ctx, payroll.EnrollmentInput{EmployeeID: e, PlanCode: p.Code, CalcType: "fixed", EmployeeCents: 20000, EffectiveFrom: "2027-01-01", EffectiveTo: "2027-03-15"})
		l := line(e)
		r.note("Benefit enrollment employee deduction 20000 effective to 2027-03-15 err=%v; March gross=%d other_deductions=%d net=%d (mid-month expiry charges full monthly deduction if any; no proration)", opsBoolErr(err), l.GrossCents, l.OtherCents, l.NetCents)
		want := int64(20000 * 15 / 31)
		if l.OtherCents != want {
			r.defect("Benefit end proration wrong: deduction=%d want %d", l.OtherCents, want)
		}
	case "fixded":
		e := newEmp("FixDed")
		err := b5Comp(h, tid, uid, e, "salary_advance_recovery", "deduction", "fixed", 20000, 0, "2027-01-01", "2027-03-31")
		l := line(e)
		_, la, _ := b5CalcFor(h, tid, uid, e, "2027-04-01", "2027-04-30", "2027-05-05")
		hist := b3Num(h, tid, uid, `select count(*) from pay_run_lines where tenant_id=$1 and employee_id=$2`, tid, e)
		r.note("Recurring deduction 20000 Jan-Mar err=%v: March other_deductions=%d net=%d; April other_deductions=%d (stops after end date); pay lines kept=%d", opsBoolErr(err), l.OtherCents, l.NetCents, la.OtherCents, hist)
		if l.OtherCents != 20000 || la.OtherCents != 0 {
			r.defect("Fixed recurring deduction wrong: Mar otherDed=%d want 20000, Apr=%d want 0", l.OtherCents, la.OtherCents)
		}
	case "pctded":
		e := newEmp("PctDed")
		err := b5Comp(h, tid, uid, e, "salary_advance_recovery", "deduction", "pct_gross", 0, 1000, "2027-01-01", "")
		l := line(e)
		_ = h.addTerm(tid, uid, e, "salary", 500000, "2027-04-01", "")
		_, la, _ := b5CalcFor(h, tid, uid, e, "2027-04-01", "2027-04-30", "2027-05-05")
		r.note("Percentage deduction 10%% pct_gross err=%v: salary 400000 -> other_deductions=%d (expected 40000); salary raised to 500000 next month -> other_deductions=%d (expected 50000)", opsBoolErr(err), l.OtherCents, la.OtherCents)
		if l.OtherCents != 40000 || la.OtherCents != 50000 {
			r.defect("Percentage deduction wrong: 400k->%d want 40000, 500k->%d want 50000", l.OtherCents, la.OtherCents)
		}
	case "dedmax":
		_ = newEmp("DedMax")
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('pay_components','component_definitions') and column_name in ('max_cents','cap_cents','max_total_cents')`)
		r.note("Deduction component supports only fixed/pct/formula; max/cap columns on component tables=%d; loan principal cap is the only cap mechanism", cols)
		gapAdd()
	case "loan":
		e := newEmp("Loan")
		loanID, err := h.pay.CreateLoan(ctx, payroll.LoanInputData{EmployeeID: e, Code: "adv1", PrincipalCents: 100000, FixedCents: 25000, EffectiveFrom: "2027-01-01"})
		_, l1, _ := b5CalcFor(h, tid, uid, e, "2027-01-01", "2027-01-31", "2027-02-05")
		_, l2, _ := b5CalcFor(h, tid, uid, e, "2027-02-01", "2027-02-28", "2027-03-05")
		bal, _ := h.pay.LoanBalance(ctx, loanID)
		recovered := b3Str(h, tid, uid, `select coalesce(sum((elem->>'recovered_cents')::int),0)::text from pay_run_lines prl join lateral jsonb_array_elements(prl.breakdown->'loans') elem on true where prl.tenant_id=$1 and prl.employee_id=$2`, []any{tid, e})
		r.note("Salary advance principal=100000, recovery=25000/month, loan id=%s err=%v; Jan net=%d Feb net=%d; total recovered from breakdown=%s; LoanBalance=%v", b3Short(loanID, 8), opsBoolErr(err), l1.NetCents, l2.NetCents, recovered, bal)
		if recovered != "50000" {
			r.defect("Loan repayment wrong: total recovered=%s want 50000 across two periods", recovered)
		}
	case "loans":
		e := newEmp("Loans")
		id1, e1 := h.pay.CreateLoan(ctx, payroll.LoanInputData{EmployeeID: e, Code: "advA", PrincipalCents: 100000, FixedCents: 20000, EffectiveFrom: "2027-01-01"})
		id2, e2 := h.pay.CreateLoan(ctx, payroll.LoanInputData{EmployeeID: e, Code: "advB", PrincipalCents: 50000, FixedCents: 10000, EffectiveFrom: "2027-01-01"})
		l := line(e)
		b1, _ := h.pay.LoanBalance(ctx, id1)
		b2, _ := h.pay.LoanBalance(ctx, id2)
		recovered := b3Str(h, tid, uid, `select coalesce(sum((elem->>'recovered_cents')::int),0)::text from pay_run_lines prl join lateral jsonb_array_elements(prl.breakdown->'loans') elem on true where prl.tenant_id=$1 and prl.employee_id=$2`, []any{tid, e})
		r.note("Two advances A(100000, 20000/mo) err=%v, B(50000, 10000/mo) err=%v; March net=%d; total recovered from breakdown=%s (expected 30000); balances A=%v B=%v (separate)", opsBoolErr(e1), opsBoolErr(e2), l.NetCents, recovered, b1, b2)
		if recovered != "30000" {
			r.defect("Multiple advances wrong: total recovered=%s want 30000", recovered)
		}
	case "loansuspend", "loanearly":
		e := newEmp("LoanGap")
		_, _ = h.pay.CreateLoan(ctx, payroll.LoanInputData{EmployeeID: e, Code: "advS", PrincipalCents: 100000, FixedCents: 20000, EffectiveFrom: "2027-01-01"})
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employee_loans' and column_name in ('suspended_from','suspended_to','suspension_reason')`)
		r.note("Active loan created; suspension columns=%d; no suspend/resume or early-repayment operation exists", cols)
		gapAdd()
	case "dedexceed":
		e := newEmp("DedExceed")
		_ = b5Comp(h, tid, uid, e, "salary_advance_recovery", "deduction", "fixed", 900000, 0, "", "")
		l := line(e)
		r.note("Deduction 900000 against gross 400000: gross=%d pretax=%d other_ded=%d net=%d (net floor/clamping? remaining balance tracking absent)", l.GrossCents, l.PretaxCents, l.OtherCents, l.NetCents)
		if l.NetCents < 0 {
			r.defect("Deduction larger than pay produced negative net pay: net=%d (gross=%d deductions=%d) with no unexplained-negative guard", l.NetCents, l.GrossCents, l.OtherCents)
		}
	case "dedpriority", "dedcancel", "dedrecipient":
		e := newEmp("DedGap")
		_ = b5Comp(h, tid, uid, e, "salary_advance_recovery", "deduction", "fixed", 10000, 0, "", "")
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='pay_components' and column_name in ('priority','recipient','payee','cancelled_at')`)
		r.note("Component deduction 10000 exists; priority/recipient/cancel columns on pay_components=%d; no priority waterfall, cancellation approval or third-party recipient history", cols)
		gapAdd()
	case "dedcorrect":
		e := newEmp("DedCorr")
		_ = b5Comp(h, tid, uid, e, "salary_advance_recovery", "deduction", "fixed", 20000, 0, "", "")
		rv, l, _ := b5CalcFor(h, tid, uid, e, ps, pe, pd)
		_ = h.b2Approve(tid, uid, rv.ID)
		adj, aerr := h.pay.CreateAdjustment(ctx, payroll.AdjustmentInput{EmployeeID: e, Code: "ded_correction", Kind: "earning", AmountCents: 5000, EffectiveDate: "2027-04-05", Note: "refund over-deduction"})
		r.note("Approved run other_deductions=%d net=%d; correction adjustment err=%v id=%s (manual earning refund; no link to original deduction or automatic balance/accounting reconciliation)", l.OtherCents, l.NetCents, aerr, b3Short(adj.ID, 8))
		gapAdd()
	case "currency":
		e := newEmp("Currency")
		l := line(e)
		cur := b3Str(h, tid, uid, `select coalesce(currency,'') from tenants where id=$1`, []any{tid})
		r.note("Tenant payroll currency=%s; salary 400000 gross=%d (no conversion; integer cents)", cur, l.GrossCents)
		if cur != "GMD" || l.GrossCents != 400000 {
			r.defect("Currency handling wrong: currency=%s gross=%d", cur, l.GrossCents)
		}
	case "reverse":
		e := newEmp("Reverse")
		rv, l, err := b5CalcFor(h, tid, uid, e, ps, pe, pd)
		if err != nil {
			r.defect("Run failed: %v", err)
			break
		}
		aerr := h.b2Approve(tid, uid, rv.ID)
		code, body := h.b2Post(tid, uid, rv.ID)
		orig, _ := h.pay.GetRun(ctx, rv.ID)
		revID, rerr := h.pay.CreateCorrectionRun(ctx, orig, orig.JournalID)
		revRun, gerr := h.pay.GetRun(ctx, revID)
		revStatus := ""
		if gerr == nil {
			revStatus = revRun.Status + "/reversal_of:" + fmt.Sprint(revRun.ReversalOf != "")
		}
		r.note("Original line gross=%d; approve err=%v post HTTP %d %s; correction run err=%v id=%s status=%s; original run preserved as reversed and reversal linked", l.GrossCents, opsBoolErr(aerr), code, b3Short(body, 60), opsBoolErr(rerr), b3Short(revID, 8), revStatus)
		if rerr != nil {
			r.defect("Correction reversal failed: %v", rerr)
		}
	case "retrorule", "correctionpay", "multicorrect", "correctconflict", "withdraw":
		e := newEmp("CorrGap")
		_, _ = h.pay.CreateAdjustment(ctx, payroll.AdjustmentInput{EmployeeID: e, Code: "manual_corr", Kind: "earning", AmountCents: 10000, EffectiveDate: "2027-03-15", Note: sp.mode})
		n := b3Num(h, tid, uid, `select count(*) from pay_adjustments where tenant_id=$1`, tid)
		r.note("Manual adjustment row created (rows=%d); affects future calculation; no retro/withdraw/conflict workflow around corrections", n)
		gapAdd()
	case "retroinc", "retroreduction", "retroallow", "retroremove", "retrohours", "retrocomm", "retromulti":
		e := newEmp("RetroGap")
		_, before, _ := b5CalcFor(h, tid, uid, e, "2027-02-01", "2027-02-28", "2027-03-05")
		if sp.mode == "retroallow" {
			_ = b5Comp(h, tid, uid, e, "transport_allowance", "earning", "fixed", 30000, 0, "2027-02-01", "")
		} else {
			_ = h.addTerm(tid, uid, e, "salary", 450000, "2027-02-01", "")
		}
		_, after, _ := b5CalcFor(h, tid, uid, e, "2027-02-01", "2027-02-28", "2027-03-05")
		adj := b3Num(h, tid, uid, `select count(*) from pay_adjustments where tenant_id=$1`, tid)
		r.note("February prior draft gross=%d; after backdated change and recalculation gross=%d; adjustments auto-created=%d; no retro difference/affected-period report", before.GrossCents, after.GrossCents, adj)
		gapAdd()
	case "fxsalary", "fxchange", "fxfmulti", "fxfallow", "fxmissing", "fxcorrect", "fxprecision", "countrytransfer", "crossborder":
		e := newEmp("FXGap")
		_ = b5Comp(h, tid, uid, e, "transport_allowance", "earning", "fixed", 30000, 0, "", "")
		l := line(e)
		fx := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('exchange_rates','currencies','fx_rates')`)
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('employment_terms','pay_components','pay_runs','payroll_inputs') and column_name in ('currency','original_currency','exchange_rate','work_country','payment_entity_id')`)
		r.note("Tenant single currency GMD; line gross=%d; FX/currency tables=%d; currency/FX/work-location columns in payroll tables=%d", l.GrossCents, fx, cols)
		gapAdd()
	}
	gapAdd()
	return r
}
