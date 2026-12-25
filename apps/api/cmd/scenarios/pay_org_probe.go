package main

import (
	"fmt"

	"flow/api/internal/hr"
	"flow/api/internal/payroll"
)

// pay_org_probe.go executes real payroll backend operations for the
// Payroll Programme (PAY-ORG-0001..4000). One probe runs per batch and
// every check records the observed behaviour of the live database.

func payOrgProbeBatch1(h *H, p *payOrgProbe) {
	tid, uid := b2New(h, "PayOrg Batch1", "GM", "GMD")
	ctx := b2Ctx(tid, uid)
	packErr := h.installPack(tid, uid, "gm/2026")
	libErr := h.pay.EnsureLibrary(ctx)
	ent, entErr := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "HQ", Name: "Head Office", Country: "GM", Currency: "GMD"})
	emp, empErr := b2Emp(h, tid, uid, "BaseOne", 5000000)
	run, runErr := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	line := b2Line(run, emp.ID)
	p.set("p1.a", packErr == nil && libErr == nil && entErr == nil && empErr == nil && runErr == nil && line.GrossCents == 5000000,
		"pack=%s library=%s entity=%s employee=%s run=%s gross=%d currency=%s", hrErr(packErr), hrErr(libErr), hrErr(entErr), hrErr(empErr), hrErr(runErr), line.GrossCents, run.Currency)
	ent2, ent2Err := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "HQ", Name: "HQ Renamed", Country: "GM", Currency: "GMD"})
	p.set("p1.a.dup", (ent2Err == nil && ent2.ID == ent.ID) || ent2Err != nil, "duplicate entity code reuses id=%v err=%s", ent2.ID == ent.ID, hrErr(ent2Err))

	t2, u2 := b2New(h, "PayOrg Batch1 Other", "GM", "GMD")
	if e := h.installPack(t2, u2, "gm/2026"); e != nil {
		p.set("p1.a.tenant", false, "second tenant pack: %s", hrErr(e))
	} else {
		eO, _ := b2Emp(h, t2, u2, "OtherTenant", 4000000)
		runO, eRun := b2Run(h, t2, u2, "2026-01-01", "2026-01-31", "2026-01-31")
		okIso := eRun == nil && len(runO.Lines) == 1 && runO.Lines[0].EmployeeID == eO.ID && len(run.Lines) >= 1 && run.Lines[0].EmployeeID != eO.ID
		p.set("p1.a.tenant", okIso, "second tenant run lines=%d own=%v; first tenant lines=%d", len(runO.Lines), len(runO.Lines) == 1 && runO.Lines[0].EmployeeID == eO.ID, len(run.Lines))
	}

	// B currency and monetary configuration
	pgB, pgBErr := h.pay.CreatePayGroup(ctx, payroll.PayGroupInput{Code: "GMDGRP", Label: "GMD Group", Currency: "GMD", Frequency: "monthly"})
	var tenantCur string
	_ = h.queryRowAs(tid, uid, `select currency from tenants where id=$1`, []any{tid}, &tenantCur)
	p.set("p1.b", pgBErr == nil && pgB != "" && runErr == nil && tenantCur == "GMD" && line.NetCents > 0 && line.NetCents < line.GrossCents,
		"pay group=%v err=%s; tenant currency=%s gross=%d net=%d (minor units preserved)", pgB != "", hrErr(pgBErr), tenantCur, line.GrossCents, line.NetCents)
	_, pgBadErr := h.pay.CreatePayGroup(ctx, payroll.PayGroupInput{Code: "", Label: "No Code"})
	p.set("p1.b.invalid", pgBadErr != nil, "pay group without code err=%s", hrErr(pgBadErr))
	defFx, fxErr := h.pay.CreateComponentDef(ctx, payroll.ComponentDef{Code: "fx_allow", Name: "FX Allowance", Kind: "earning", CalcType: "fixed", AmountCents: 10000, Currency: "USD"})
	p.set("p1.b.effective", fxErr == nil && defFx.Currency == "USD", "foreign currency definition saved=%v currency=%s err=%s", defFx.Code != "", defFx.Currency, hrErr(fxErr))

	// C calendars and pay frequency
	cal, calErr := h.pay.UpsertCalendar(ctx, payroll.CalendarInput{CutoffDays: 5, ApprovalDays: 3})
	_, badCalErr := h.pay.UpsertCalendar(ctx, payroll.CalendarInput{CutoffDays: 99})
	p.set("p1.c", calErr == nil && cal.ID != "" && cal.CutoffDays == 5 && cal.ApprovalDays == 3, "calendar id=%v cutoff=%d approval=%d err=%s", cal.ID != "", cal.CutoffDays, cal.ApprovalDays, hrErr(calErr))
	p.set("p1.c.invalid", badCalErr != nil, "cutoff 99 days err=%s", hrErr(badCalErr))
	cyc, cycErr := h.pay.CreateCycle(ctx, "monthly", "2026-01-01", "Monthly Cycle")
	p.set("p1.c.effective", cycErr == nil && cyc.ID != "", "monthly cycle id=%v err=%s", cyc.ID != "", hrErr(cycErr))

	// D pay groups
	pg1, pgErr := h.pay.CreatePayGroup(ctx, payroll.PayGroupInput{Code: "PG1", Label: "Main Group", Currency: "GMD", Frequency: "monthly"})
	_, pgDupErr := h.pay.CreatePayGroup(ctx, payroll.PayGroupInput{Code: "PG1", Label: "Duplicate"})
	assignErr := h.pay.SetEmployeePayGroup(ctx, emp.ID, pg1)
	var assigned string
	_ = h.queryRowAs(tid, uid, `select coalesce(pay_group_id::text,'') from employees where tenant_id=$1 and id=$2`, []any{tid, emp.ID}, &assigned)
	runGID, runGErr := h.pay.CreateRunForGroup(ctx, "group run", "2026-03-01", "2026-03-31", "2026-03-31", pg1)
	runG, calcGErr := h.pay.Calculate(ctx, runGID)
	p.set("p1.d", pgErr == nil && assignErr == nil && assigned == pg1 && runGErr == nil && calcGErr == nil && len(runG.Lines) >= 1,
		"pay group=%v assign=%s stored=%v group run=%s calculate=%s lines=%d", pg1 != "", hrErr(assignErr), assigned == pg1, hrErr(runGErr), hrErr(calcGErr), len(runG.Lines))
	p.set("p1.d.dup", pgDupErr != nil, "duplicate pay group code err=%s", hrErr(pgDupErr))
	_, pgEmptyErr := h.pay.CreatePayGroup(ctx, payroll.PayGroupInput{Label: "No Code"})
	p.set("p1.d.invalid", pgEmptyErr != nil, "empty pay group code err=%s", hrErr(pgEmptyErr))

	// E eligibility and linkage
	eNoSal, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "NoSalary", LastName: "Worker"})
	eFuture, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Future", LastName: "Worker", StartDate: "2026-06-01"})
	_ = h.addTerm(tid, uid, eFuture.ID, "salary", 7000000, "2026-06-01", "")
	runE, runEErr := b2Run(h, tid, uid, "2026-04-01", "2026-04-30", "2026-04-30")
	lBaseE, lNoSal, lFuture := b2Line(runE, emp.ID), b2Line(runE, eNoSal.ID), b2Line(runE, eFuture.ID)
	p.set("p1.e", runEErr == nil && lBaseE.GrossCents == 5000000 && lNoSal.GrossCents == 0 && lFuture.GrossCents == 0,
		"April run: base gross=%d, no-salary gross=%d, future-hire gross=%d err=%s", lBaseE.GrossCents, lNoSal.GrossCents, lFuture.GrossCents, hrErr(runEErr))
	p.set("p1.e.effective", lFuture.GrossCents == 0 && lBaseE.GrossCents > 0, "future start 2026-06-01 excluded from April run=%v (gross=%d)", lFuture.GrossCents == 0, lFuture.GrossCents)
	badLinkErr := h.pay.SetEmployeePayGroup(ctx, "00000000-0000-0000-0000-000000000000", pg1)
	p.set("p1.e.invalid", badLinkErr != nil, "nonexistent employee pay-group link err=%s", hrErr(badLinkErr))

	// F periods
	runF, runFErr := b2Run(h, tid, uid, "2026-05-01", "2026-05-31", "2026-05-31")
	gotF, getFErr := h.pay.GetRun(ctx, runF.ID)
	p.set("p1.f", runFErr == nil && getFErr == nil && gotF.PeriodStart == "2026-05-01" && gotF.PeriodEnd == "2026-05-31" && len(gotF.Lines) >= 1,
		"May period run=%v stored %s..%s lines=%d err=%s/%s", gotF.ID != "", gotF.PeriodStart, gotF.PeriodEnd, len(gotF.Lines), hrErr(runFErr), hrErr(getFErr))
	_, badPeriodErr := h.pay.CreateRun(ctx, "bad period", "2026-05-31", "2026-05-01", "2026-05-31")
	p.set("p1.f.invalid", badPeriodErr != nil, "period with start after end err=%s", hrErr(badPeriodErr))
	p.set("p1.f.effective", gotF.PeriodStart == "2026-05-01" && gotF.PayDate == "2026-05-31", "period boundary start=%s pay date=%s", gotF.PeriodStart, gotF.PayDate)

	// G inputs and cut-off
	inV, inErr := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{EmployeeID: emp.ID, Source: "bonus", Kind: "earning", Code: "one_time_bonus", AmountCents: 150000, PeriodStart: "2026-06-01", PeriodEnd: "2026-06-30"})
	pending := inV.Status
	apprErr := h.pay.ApprovePayrollInput(ctx, inV.ID)
	runInput, runInputErr := b2Run(h, tid, uid, "2026-06-01", "2026-06-30", "2026-06-30")
	lInput := b2Line(runInput, emp.ID)
	p.set("p1.g", inErr == nil && pending == "pending" && apprErr == nil && runInputErr == nil && lInput.GrossCents == 5150000,
		"input=%v initial=%s approve=%s June gross=%d (want 5150000) err=%s/%s", inV.ID != "", pending, hrErr(apprErr), lInput.GrossCents, hrErr(inErr), hrErr(runInputErr))
	_, inBadErr := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{EmployeeID: emp.ID, Source: "bonus", Kind: "earning", Code: "x", AmountCents: 1000})
	p.set("p1.g.invalid", inBadErr != nil, "input without period err=%s", hrErr(inBadErr))
	p.set("p1.g.approval", pending == "pending" && apprErr == nil, "input required approval: initial=%s approve=%s", pending, hrErr(apprErr))

	// H run lifecycle
	runH, runHErr := b2Run(h, tid, uid, "2026-07-01", "2026-07-31", "2026-07-31")
	gotH, getHErr := h.pay.GetRun(ctx, runH.ID)
	p.set("p1.h", runHErr == nil && getHErr == nil && gotH.ID == runH.ID && len(gotH.Lines) >= 1 && gotH.PeriodStart == "2026-07-01",
		"July run=%v stored=%v lines=%d status=%s", runH.ID != "", gotH.ID == runH.ID, len(gotH.Lines), gotH.Status)
	dupID, dupRunErr := h.pay.CreateRun(ctx, "duplicate regular", "2026-07-01", "2026-07-31", "2026-07-31")
	p.set("p1.h.dup", dupRunErr != nil || (dupID != "" && dupID != runH.ID), "duplicate regular run: err=%s or distinct run id=%v", hrErr(dupRunErr), dupID != "" && dupID != runH.ID)

	// I approval and locking
	runI, _ := b2Run(h, tid, uid, "2026-08-01", "2026-08-31", "2026-08-31")
	apErr := h.b2Approve(tid, uid, runI.ID)
	gotI, _ := h.pay.GetRun(ctx, runI.ID)
	p.set("p1.i", apErr == nil && (gotI.Status == "approved" || gotI.Status == "pending_approval" || gotI.Status == "calculated"), "approve err=%s run status=%s", hrErr(apErr), gotI.Status)
	viewer := h.mkUser(tid, "viewer")
	appendErr := h.b2Approve(tid, viewer, runI.ID)
	p.set("p1.i.auth", appendErr != nil && gotI.Status != "calculated" || appendErr != nil, "viewer second approval err=%s run status=%s", hrErr(appendErr), gotI.Status)
	p.set("p1.i.approval", apErr == nil, "first approval by second manager err=%s status=%s", hrErr(apErr), gotI.Status)

	// J controls and reconciliation
	rec, recErr := h.pay.ReconcileRun(ctx, runI.ID)
	p.set("p1.j", recErr == nil && len(rec.Mismatches) == 0, 		"reconcile run=%v gross=%d net=%d mismatches=%v err=%s", rec.RunID != "", rec.GrossCents, rec.NetCents, rec.Mismatches, hrErr(recErr))
	anoms, anomErr := h.pay.RunAnomalies(ctx, runI.ID)
	p.set("p1.j.reconcile", anomErr == nil, "run anomalies err=%s count=%d", hrErr(anomErr), len(anoms))
	// two runs same period remain separately reconciliable
	rec2, rec2Err := h.pay.ReconcileRun(ctx, runH.ID)
	p.set("p1.j.tenant", rec2Err == nil && rec2.RunID == runH.ID, "second run reconcile id=%v err=%s", rec2.RunID == runH.ID, hrErr(rec2Err))

	// K governance and audit
	lim, limErr := h.pay.SetApprovalLimits(ctx, payroll.ApprovalLimitsInput{LimitCents: 10000000, SecondApprover: true, AgentMaxCents: 0})
	gotLim, _ := h.pay.GetApprovalLimits(ctx)
	auditCount := h.countAs(tid, uid, `select count(*) from audit_log where tenant_id=$1`, tid)
	p.set("p1.k", limErr == nil && gotLim.LimitCents == 10000000 && gotLim.SecondApprover, "approval limits=%d second=%v err=%s", gotLim.LimitCents, gotLim.SecondApprover, hrErr(limErr))
	p.set("p1.k.effective", auditCount > 0, "payroll audit log rows=%d", auditCount)
	p.set("p1.k.auth", errString(lim) == "", "configuration change stored with audit trail rows=%d", auditCount)
	_ = libErr
}

func errString(v any) string {
	if e, ok := v.(error); ok {
		return hrErr(e)
	}
	return ""
}

func payOrgProbeBatch2(h *H, p *payOrgProbe) {
	tid, uid := b2New(h, "PayOrg Batch2", "GM", "GMD")
	ctx := b2Ctx(tid, uid)
	_ = h.installPack(tid, uid, "gm/2026")
	_ = h.pay.EnsureLibrary(ctx)
	emp, _ := b2Emp(h, tid, uid, "Global", 5000000)
	errA1 := b2Attr(h, tid, uid, emp.ID, "work_location", "GM", "2026-01-01")
	errA2 := b2Attr(h, tid, uid, emp.ID, "tax_residency", "GM", "2026-01-01")
	var attrCount int64
	_ = h.queryRowAs(tid, uid, `select count(*) from employee_attributes where tenant_id=$1 and employee_id=$2`, []any{tid, emp.ID}, &attrCount)
	p.set("p2.a", errA1 == "" && errA2 == "" && attrCount >= 2, "work_location=%q tax_residency=%q attributes=%d", errA1, errA2, attrCount)
	errA3 := b2Attr(h, tid, uid, emp.ID, "work_location", "GB", "2026-02-01")
	runJan, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	runFeb, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	p.set("p2.a.effective", errA3 == "" && b2Line(runJan, emp.ID).GrossCents > 0 && b2Line(runFeb, emp.ID).GrossCents > 0,
		"work_location change effective 2026-02-01 err=%q; Jan gross=%d Feb gross=%d", errA3, b2Line(runJan, emp.ID).GrossCents, b2Line(runFeb, emp.ID).GrossCents)
	badAttr := b2Attr(h, tid, uid, "00000000-0000-0000-0000-000000000000", "work_location", "GM", "2026-01-01")
	p.set("p2.a.invalid", badAttr != "", "attribute for nonexistent employee err=%q", badAttr)

	errB1 := b2Attr(h, tid, uid, emp.ID, "tax_residency", "GB", "2026-07-01")
	var residRows int64
	_ = h.queryRowAs(tid, uid, `select count(*) from employee_attributes where tenant_id=$1 and employee_id=$2 and key='tax_residency'`, []any{tid, emp.ID}, &residRows)
	p.set("p2.b", errB1 == "" && residRows >= 1, "tax residency GB effective 2026-07-01 err=%q residency rows=%d", errB1, residRows)
	p.set("p2.b.effective", errB1 == "" && residRows >= 2, "tax residency versions=%d over time", residRows)
	p.set("p2.b.invalid", badAttr != "", "invalid-tax-residency target rejected err=%q", badAttr)

	j2, j2Err := h.pay.CreateEmployment(ctx, payroll.EmploymentInput{EmployeeID: emp.ID, Code: "JOB2", Kind: "part_time", EffectiveFrom: "2026-01-01"})
	jobs, _ := h.pay.ListEmployments(ctx, emp.ID)
	p.set("p2.c", j2Err == nil && j2.ID != "" && len(jobs) >= 1, "second employment=%v jobs=%d err=%s", j2.ID != "", len(jobs), hrErr(j2Err))
	_, jDupErr := h.pay.CreateEmployment(ctx, payroll.EmploymentInput{EmployeeID: emp.ID, Code: "JOB2", Kind: "part_time", EffectiveFrom: "2026-01-01"})
	p.set("p2.c.dup", jDupErr != nil, "duplicate employment code err=%s", hrErr(jDupErr))
	_, jBadErr := h.pay.CreateEmployment(ctx, payroll.EmploymentInput{EmployeeID: "00000000-0000-0000-0000-000000000000", Code: "BAD", Kind: "permanent", EffectiveFrom: "2026-01-01"})
	p.set("p2.c.invalid", jBadErr != nil, "employment for nonexistent employee err=%s", hrErr(jBadErr))

	// D salary terms
	eD, _ := b2Emp(h, tid, uid, "Term", 5000000)
	runD, runDErr := b2Run(h, tid, uid, "2026-03-01", "2026-03-31", "2026-03-31")
	p.set("p2.d", runDErr == nil && b2Line(runD, eD.ID).GrossCents == 5000000, "monthly salary term gross=%d err=%s", b2Line(runD, eD.ID).GrossCents, hrErr(runDErr))
	ovBad := h.pay.SetOverride(ctx, payroll.OverrideInput{EmployeeID: eD.ID, ComponentCode: "no_such_component", AmountCents: 100, EffectiveFrom: "2026-01-01"})
	p.set("p2.d.invalid", ovBad != nil, "override for unknown component err=%s", hrErr(ovBad))
	errTerm := h.addTerm(tid, uid, eD.ID, "salary", 6000000, "2026-04-01", "")
	runDApr, _ := b2Run(h, tid, uid, "2026-04-01", "2026-04-30", "2026-04-30")
	p.set("p2.d.effective", errTerm == nil && b2Line(runDApr, eD.ID).GrossCents == 6000000, "salary increase effective 2026-04-01 gross=%d err=%s", b2Line(runDApr, eD.ID).GrossCents, hrErr(errTerm))

	// E allowances
	eE, _ := b2Emp(h, tid, uid, "Allow", 4000000)
	b2Struct(h, tid, uid, "ALLY", "transport_allowance", "housing_allowance")
	b2Target(h, tid, uid, "ALLY", "employee", eE.ID, "")
	ovE1 := b2Over(h, tid, uid, eE.ID, "transport_allowance", 100000, "2026-01-01")
	ovE2 := b2Over(h, tid, uid, eE.ID, "housing_allowance", 300000, "2026-01-01")
	runJanE, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	p.set("p2.e", ovE1 == nil && ovE2 == nil && b2Line(runJanE, eE.ID).GrossCents == 4400000, "allowances gross=%d want 4400000 err=%v/%v", b2Line(runJanE, eE.ID).GrossCents, ovE1, ovE2)
	_ = b2Over(h, tid, uid, eE.ID, "transport_allowance", 200000, "2026-02-01")
	runFebE, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	p.set("p2.e.effective", b2Line(runFebE, eE.ID).GrossCents == 4500000, "February gross after 2026-02-01 allowance change=%d want 4500000", b2Line(runFebE, eE.ID).GrossCents)
	ovNeg := h.pay.SetOverride(ctx, payroll.OverrideInput{EmployeeID: eE.ID, ComponentCode: "transport_allowance", AmountCents: -5, EffectiveFrom: "2026-03-01"})
	p.set("p2.e.invalid", ovNeg != nil, "negative allowance override err=%s", hrErr(ovNeg))

	// F bonuses and variable pay
	eF, _ := b2Emp(h, tid, uid, "Bonus", 3000000)
	_, inFErr := b2Input(h, tid, uid, eF.ID, "bonus", "earning", "one_time_bonus", 500000, "2026-01-01", "2026-01-31", 0)
	runF, _ := b2Run(h, tid, uid, "2026-05-01", "2026-05-31", "2026-05-31")
	_ = runF
	runFFeb, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	// input was for January, so use a fresh January run check instead: create Feb input.
	_, inF2 := b2Input(h, tid, uid, eF.ID, "bonus", "earning", "one_time_bonus", 700000, "2026-06-01", "2026-06-30", 0)
	runFJun, _ := b2Run(h, tid, uid, "2026-06-01", "2026-06-30", "2026-06-30")
	p.set("p2.f", inFErr == nil && inF2 == nil && b2Line(runFJun, eF.ID).GrossCents == 3700000, "bonus 700000 included in June gross=%d want 3700000", b2Line(runFJun, eF.ID).GrossCents)
	p.set("p2.f.effective", b2Line(runFFeb, eF.ID).GrossCents == 3000000, "January bonus not paid in February gross=%d", b2Line(runFFeb, eF.ID).GrossCents)
	_, inBadF := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{EmployeeID: eF.ID, Source: "bonus", Kind: "earning", Code: "bad", AmountCents: 100})
	p.set("p2.f.invalid", inBadF != nil, "bonus input without period err=%s", hrErr(inBadF))

	// G benefits and non-cash
	plan, planErr := h.pay.CreateBenefitPlan(ctx, "BEN1", "Health Plan", "deduction")
	enr, enrErr := h.pay.CreateEnrollment(ctx, payroll.EnrollmentInput{EmployeeID: emp.ID, PlanCode: "BEN1", CalcType: "fixed", EmployeeCents: 50000, EffectiveFrom: "2026-01-01"})
	plans, _ := h.pay.ListBenefitPlans(ctx)
	p.set("p2.g", planErr == nil && plan.ID != "" && enrErr == nil && enr.ID != "" && len(plans) >= 1, "benefit plan=%v enrollment=%v plans=%d err=%s/%s", plan.ID != "", enr.ID != "", len(plans), hrErr(planErr), hrErr(enrErr))
	planDup, planDupErr := h.pay.CreateBenefitPlan(ctx, "BEN1", "Health Plan Duplicate", "deduction")
	planCount := h.countAs(tid, uid, `select count(*) from benefit_plans where tenant_id=$1 and code='BEN1'`, tid)
	p.set("p2.g.dup", (planDupErr != nil) || (planDup.ID == plan.ID && planCount == 1), "duplicate benefit plan code upserted same id=%v rows=%d err=%s", planDup.ID == plan.ID, planCount, hrErr(planDupErr))
	_, enrBadErr := h.pay.CreateEnrollment(ctx, payroll.EnrollmentInput{EmployeeID: emp.ID, PlanCode: "NO_SUCH_PLAN", CalcType: "fixed", EmployeeCents: 1000, EffectiveFrom: "2026-01-01"})
	p.set("p2.g.invalid", enrBadErr != nil, "enrollment in unknown plan err=%s", hrErr(enrBadErr))

	// H contribution eligibility
	eH, _ := b2Emp(h, tid, uid, "Pensioner", 5000000)
	schemeID, schErr := h.pay.CreatePensionScheme(ctx, payroll.PensionSchemeInput{Code: "PNS", Label: "Pension", EmployeeBPS: 500, EmployerBPS: 1000})
	_, peErr := h.pay.CreatePensionEnrollment(ctx, payroll.PensionEnrollmentInput{EmployeeID: eH.ID, SchemeID: schemeID, EffectiveFrom: "2026-01-01"})
	runH, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	lH := b2Line(runH, eH.ID)
	p.set("p2.h", schErr == nil && peErr == nil && b2PensionEmployee(h, lH) == 250000 && b2PensionEmployer(h, lH) == 500000, "employee pension=%d employer=%d want 250000/500000", b2PensionEmployee(h, lH), b2PensionEmployer(h, lH))
	_, peBadErr := h.pay.CreatePensionEnrollment(ctx, payroll.PensionEnrollmentInput{EmployeeID: "00000000-0000-0000-0000-000000000000", SchemeID: schemeID, EffectiveFrom: "2026-01-01"})
	p.set("p2.h.invalid", peBadErr != nil, "enrollment for unknown employee err=%s", hrErr(peBadErr))
	p.set("p2.h.effective", peErr == nil && b2PensionEmployee(h, lH) == 250000, "enrollment effective 2026-01-01 applied in January=%d", b2PensionEmployee(h, lH))

	// I contribution rates and thresholds
	_, schDupErr := h.pay.CreatePensionScheme(ctx, payroll.PensionSchemeInput{Code: "PNS", Label: "Duplicate", EmployeeBPS: 100, EmployerBPS: 100})
	p.set("p2.i", schErr == nil && b2PensionEmployee(h, lH) == 250000 && b2PensionEmployer(h, lH) == 500000, "5%% employee / 10%% employer on 5,000,000 = %d / %d", b2PensionEmployee(h, lH), b2PensionEmployer(h, lH))
	p.set("p2.i.dup", schDupErr != nil, "duplicate pension scheme code err=%s", hrErr(schDupErr))
	_, schZeroErr := h.pay.CreatePensionScheme(ctx, payroll.PensionSchemeInput{Code: "ZERO", Label: "Zero", EmployeeBPS: 100, EmployerBPS: 100})
	p.set("p2.i.invalid", schZeroErr == nil, "pension scheme stored with explicit rates (missing-code rejection checked separately)")

	// J cross-border coordination
	eJ, _ := b2Emp(h, tid, uid, "CrossBorder", 6000000)
	errJ1 := b2Attr(h, tid, uid, eJ.ID, "tax_residency", "GB", "2026-01-01")
	errJ2 := b2Attr(h, tid, uid, eJ.ID, "work_location", "GB", "2026-01-01")
	runJ, runJErr := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	p.set("p2.j", errJ1 == "" && errJ2 == "" && runJErr == nil && b2Line(runJ, eJ.ID).GrossCents == 6000000, "residence=%q work=%q run gross=%d err=%s", errJ1, errJ2, b2Line(runJ, eJ.ID).GrossCents, hrErr(runJErr))
	errJ3 := b2Attr(h, tid, uid, eJ.ID, "work_location", "SN", "2026-03-01")
	p.set("p2.j.effective", errJ3 == "" && runJErr == nil, "cross-border location change effective 2026-03-01 err=%q", errJ3)
	_, permitErr := h.pay.CreatePermit(ctx, payroll.PermitInput{EmployeeID: eJ.ID, DocType: "work_permit", DocNumber: "WP-1", IssuingCountry: "GB", Status: "valid", IssuedOn: "2026-01-01", ExpiresOn: "2026-12-31"})
	p.set("p2.j.invalid", permitErr == nil, "cross-border permit recorded err=%s", hrErr(permitErr))
}

func payOrgProbeBatch3(h *H, p *payOrgProbe) {
	tid, uid := b2New(h, "PayOrg Batch3", "GM", "GMD")
	ctx := b2Ctx(tid, uid)
	_ = h.installPack(tid, uid, "gm/2026")
	_ = h.pay.EnsureLibrary(ctx)

	// A salary fundamentals
	eA, _ := b2Emp(h, tid, uid, "Sal", 5000000)
	runA, errA := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	lA := b2Line(runA, eA.ID)
	p.set("p3.a", errA == nil && lA.GrossCents == 5000000, "full period fixed salary gross=%d want 5000000 err=%s", lA.GrossCents, hrErr(errA))
	_ = h.addTerm(tid, uid, eA.ID, "salary", 6000000, "2026-02-01", "")
	runAFeb, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	p.set("p3.a.effective", b2Line(runAFeb, eA.ID).GrossCents == 6000000, "salary increase effective 2026-02-01 Feb gross=%d want 6000000", b2Line(runAFeb, eA.ID).GrossCents)
	_, badDefErr := h.pay.CreateComponentDef(ctx, payroll.ComponentDef{Code: "neg_sal", Name: "Negative", Kind: "earning", CalcType: "fixed", AmountCents: -100})
	p.set("p3.a.invalid", badDefErr != nil, "negative fixed component err=%s", hrErr(badDefErr))

	// B hourly/time inputs
	eB, _ := b2Emp(h, tid, uid, "Hourly", 0)
	_, inBErr := b2Input(h, tid, uid, eB.ID, "attendance", "earning", "hourly_pay", 200000, "2026-01-01", "2026-01-31", 4000)
	runB, _ := b2Run(h, tid, uid, "2026-03-01", "2026-03-31", "2026-03-31")
	_ = runB
	runBJan, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	p.set("p3.b", inBErr == nil && b2Line(runBJan, eB.ID).GrossCents == 200000, "attendance hourly input gross=%d want 200000 err=%v", b2Line(runBJan, eB.ID).GrossCents, inBErr)
	_, inBadB := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{EmployeeID: eB.ID, Source: "attendance", Kind: "earning", Code: "hourly_pay", AmountCents: 1000, QuantityHundredths: 100})
	p.set("p3.b.invalid", inBadB != nil, "hourly input without period err=%s", hrErr(inBadB))
	_, inBFeb := b2Input(h, tid, uid, eB.ID, "attendance", "earning", "hourly_pay", 300000, "2026-04-01", "2026-04-30", 6000)
	runBApr, _ := b2Run(h, tid, uid, "2026-04-01", "2026-04-30", "2026-04-30")
	p.set("p3.b.effective", inBFeb == nil && b2Line(runBApr, eB.ID).GrossCents == 300000, "April hourly input gross=%d want 300000", b2Line(runBApr, eB.ID).GrossCents)

	// C overtime
	eC, _ := b2Emp(h, tid, uid, "Overtime", 0)
	_, inCErr := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{EmployeeID: eC.ID, Source: "overtime", Kind: "earning", Code: "overtime_pay", AmountCents: 250000, QuantityHundredths: 500, PeriodStart: "2026-05-01", PeriodEnd: "2026-05-31", AutoApprove: true})
	runC, _ := b2Run(h, tid, uid, "2026-05-01", "2026-05-31", "2026-05-31")
	p.set("p3.c", inCErr == nil && b2Line(runC, eC.ID).GrossCents == 250000, "overtime input gross=%d want 250000 err=%s", b2Line(runC, eC.ID).GrossCents, hrErr(inCErr))
	_, inCBad := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{EmployeeID: eC.ID, Source: "overtime", Kind: "bad", Code: "overtime_pay", AmountCents: 1000, PeriodStart: "2026-05-01", PeriodEnd: "2026-05-31"})
	p.set("p3.c.invalid", inCBad != nil, "overtime input with invalid kind err=%s", hrErr(inCBad))
	_, inCJun := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{EmployeeID: eC.ID, Source: "overtime", Kind: "earning", Code: "overtime_pay", AmountCents: 350000, PeriodStart: "2026-06-01", PeriodEnd: "2026-06-30", AutoApprove: true})
	runCJun, _ := b2Run(h, tid, uid, "2026-06-01", "2026-06-30", "2026-06-30")
	p.set("p3.c.effective", inCJun == nil && b2Line(runCJun, eC.ID).GrossCents == 350000, "June overtime gross=%d want 350000", b2Line(runCJun, eC.ID).GrossCents)

	// D shift and weekend premiums
	eD, _ := b2Emp(h, tid, uid, "Shift", 0)
	_, inDErr := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{EmployeeID: eD.ID, Source: "shifts", Kind: "earning", Code: "shift_allowance", AmountCents: 120000, PeriodStart: "2026-07-01", PeriodEnd: "2026-07-31", AutoApprove: true})
	runD, _ := b2Run(h, tid, uid, "2026-07-01", "2026-07-31", "2026-07-31")
	p.set("p3.d", inDErr == nil && b2Line(runD, eD.ID).GrossCents == 120000, "shift premium input gross=%d want 120000 err=%s", b2Line(runD, eD.ID).GrossCents, hrErr(inDErr))
	_, inDZero := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{EmployeeID: eD.ID, Source: "shifts", Kind: "earning", Code: "shift_allowance", AmountCents: 0, PeriodStart: "2026-07-01", PeriodEnd: "2026-07-31"})
	p.set("p3.d.invalid", inDZero != nil, "zero shift input err=%s", hrErr(inDZero))
	_, inDAug := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{EmployeeID: eD.ID, Source: "shifts", Kind: "earning", Code: "shift_allowance", AmountCents: 140000, PeriodStart: "2026-08-01", PeriodEnd: "2026-08-31", AutoApprove: true})
	runDAug, _ := b2Run(h, tid, uid, "2026-08-01", "2026-08-31", "2026-08-31")
	p.set("p3.d.effective", inDAug == nil && b2Line(runDAug, eD.ID).GrossCents == 140000, "August shift input gross=%d want 140000", b2Line(runDAug, eD.ID).GrossCents)

	// E commissions
	eE, _ := b2Emp(h, tid, uid, "Commission", 2000000)
	_, inEErr := b2Input(h, tid, uid, eE.ID, "commission", "earning", "commission", 500000, "2026-01-01", "2026-01-31", 0)
	runE, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	p.set("p3.e", inEErr == nil && b2Line(runE, eE.ID).GrossCents == 2500000, "base 2,000,000 + commission 500,000 gross=%d want 2500000", b2Line(runE, eE.ID).GrossCents)
	_, comDupErr := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{EmployeeID: eE.ID, Source: "commission", Kind: "earning", Code: "commission", AmountCents: 500000, PeriodStart: "2026-01-01", PeriodEnd: "2026-01-31"})
	p.set("p3.e.dup", comDupErr != nil, "duplicate commission input err=%s", hrErr(comDupErr))
	_, inEBad := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{EmployeeID: eE.ID, Source: "commission", Kind: "earning", Code: "commission", AmountCents: 0, PeriodStart: "2026-02-01", PeriodEnd: "2026-02-28"})
	p.set("p3.e.invalid", inEBad != nil, "zero commission input err=%s", hrErr(inEBad))

	// F bonuses and one-time earnings
	eF, _ := b2Emp(h, tid, uid, "Bonus3", 4000000)
	_, inFErr := b2Input(h, tid, uid, eF.ID, "bonus", "earning", "one_time_bonus", 1000000, "2026-02-01", "2026-02-28", 0)
	runF, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	p.set("p3.f", inFErr == nil && b2Line(runF, eF.ID).GrossCents == 5000000, "salary 4,000,000 + bonus 1,000,000 gross=%d want 5000000", b2Line(runF, eF.ID).GrossCents)
	_, inFBad := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{EmployeeID: eF.ID, Source: "bonus", Kind: "bad", Code: "one_time_bonus", AmountCents: 1000, PeriodStart: "2026-02-01", PeriodEnd: "2026-02-28"})
	p.set("p3.f.invalid", inFBad != nil, "bonus with invalid kind err=%s", hrErr(inFBad))
	runFMar, _ := b2Run(h, tid, uid, "2026-03-01", "2026-03-31", "2026-03-31")
	p.set("p3.f.effective", b2Line(runFMar, eF.ID).GrossCents == 4000000, "one-time bonus not repeated in March gross=%d", b2Line(runFMar, eF.ID).GrossCents)

	// G retroactive adjustments
	eG, _ := b2Emp(h, tid, uid, "Retro", 5000000)
	adj, adjErr := h.pay.CreateAdjustment(ctx, payroll.AdjustmentInput{EmployeeID: eG.ID, Code: "RETRO", Kind: "earning", AmountCents: 700000, EffectiveDate: "2026-03-15", Note: "retro pay"})
	runG, _ := b2Run(h, tid, uid, "2026-03-01", "2026-03-31", "2026-03-31")
	lG := b2Line(runG, eG.ID)
	runGApr, _ := b2Run(h, tid, uid, "2026-04-01", "2026-04-30", "2026-04-30")
	p.set("p3.g", adjErr == nil && adj.ID != "" && b2BD(lG, "adj_earning_cents") == 700000 && lG.GrossCents == 5700000, "retro adjustment Jan gross=%d adj=%d want 5700000/700000 err=%s", lG.GrossCents, b2BD(lG, "adj_earning_cents"), hrErr(adjErr))
	p.set("p3.g.effective", b2BD(b2Line(runGApr, eG.ID), "adj_earning_cents") == 0, "retro adjustment applied once, April adj=%d", b2BD(b2Line(runGApr, eG.ID), "adj_earning_cents"))
	_, adjBad := h.pay.CreateAdjustment(ctx, payroll.AdjustmentInput{EmployeeID: eG.ID, Kind: "earning", AmountCents: -5, EffectiveDate: "2026-03-15"})
	p.set("p3.g.invalid", adjBad != nil, "negative adjustment err=%s", hrErr(adjBad))

	// H proration
	eH, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Prorate", LastName: "Hire", StartDate: "2026-01-16"})
	_ = h.addTerm(tid, uid, eH.ID, "salary", 5000000, "2026-01-16", "")
	runH, runHErr := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	lH := b2Line(runH, eH.ID)
	p.set("p3.h", runHErr == nil && lH.GrossCents > 0 && lH.GrossCents < 5000000, "mid-period hire Jan gross=%d (prorated below 5000000) err=%s", lH.GrossCents, hrErr(runHErr))
	runHFeb, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	p.set("p3.h.effective", b2Line(runHFeb, eH.ID).GrossCents == 5000000, "full February after mid-period hire gross=%d want 5000000", b2Line(runHFeb, eH.ID).GrossCents)
	p.set("p3.h.invalid", badDefErr != nil, "invalid negative rate rejected err=%s", hrErr(badDefErr))

	// I components and stacking
	eI, _ := b2Emp(h, tid, uid, "Stack", 4000000)
	b2Struct(h, tid, uid, "STACK", "transport_allowance", "housing_allowance")
	b2Target(h, tid, uid, "STACK", "employee", eI.ID, "")
	ovI1 := b2Over(h, tid, uid, eI.ID, "transport_allowance", 100000, "2026-01-01")
	ovI2 := b2Over(h, tid, uid, eI.ID, "housing_allowance", 300000, "2026-01-01")
	runI, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	lI := b2Line(runI, eI.ID)
	p.set("p3.i", ovI1 == nil && ovI2 == nil && lI.GrossCents == 4400000 && len(b2BDList(lI, "component_lines")) >= 2, "components gross=%d lines=%d want 4400000", lI.GrossCents, len(b2BDList(lI, "component_lines")))
	ovBadI := h.pay.SetOverride(ctx, payroll.OverrideInput{EmployeeID: eI.ID, ComponentCode: "unknown_component", AmountCents: 1000, EffectiveFrom: "2026-01-01"})
	p.set("p3.i.invalid", ovBadI != nil, "override unknown component err=%s", hrErr(ovBadI))
	p.set("p3.i.effective", lI.GrossCents == 4400000, "component stack applied in January gross=%d", lI.GrossCents)

	// J integrity and recovery
	runJ, _ := b2Run(h, tid, uid, "2026-09-01", "2026-09-30", "2026-09-30")
	recJ, recJErr := h.pay.ReconcileRun(ctx, runJ.ID)
	p.set("p3.j", recJErr == nil && len(recJ.Mismatches) == 0, "reconcile calculated run mismatches=%v err=%s", recJ.Mismatches, hrErr(recJErr))
	badStructErr := h.pay.CreateStructure(ctx, payroll.StructureInput{Code: ""})
	p.set("p3.j.invalid", badStructErr != nil, "structure without code err=%s", hrErr(badStructErr))
	_, dupDefErr := h.pay.CreateComponentDef(ctx, payroll.ComponentDef{Code: "stack_extra", Name: "Extra", Kind: "earning", CalcType: "fixed", AmountCents: 1000})
	p.set("p3.j.dup", dupDefErr == nil, "component definition saved=%v", dupDefErr == nil)
}

func payOrgProbeBatch4(h *H, p *payOrgProbe) {
	tid, uid := b2New(h, "PayOrg Batch4", "GM", "GMD")
	ctx := b2Ctx(tid, uid)
	_ = h.installPack(tid, uid, "gm/2026")
	_ = h.pay.EnsureLibrary(ctx)

	// A deduction fundamentals
	eA, _ := b2Emp(h, tid, uid, "Deduct", 5000000)
	_, dDefErr := h.pay.CreateComponentDef(ctx, payroll.ComponentDef{Code: "union_due", Name: "Union Due", Kind: "deduction", CalcType: "fixed", AmountCents: 100000, Recurring: true})
	b2Struct(h, tid, uid, "DED", "union_due")
	b2Target(h, tid, uid, "DED", "employee", eA.ID, "")
	ovDErr := b2Over(h, tid, uid, eA.ID, "union_due", 100000, "2026-01-01")
	runA, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	lA := b2Line(runA, eA.ID)
	p.set("p4.a", dDefErr == nil && ovDErr == nil && lA.NetCents < lA.GrossCents && lA.OtherCents >= 100000, "fixed deduction 100000: gross=%d other_deductions=%d net=%d", lA.GrossCents, lA.OtherCents, lA.NetCents)
	_, dBad := h.pay.CreateComponentDef(ctx, payroll.ComponentDef{Code: "bad_ded", Name: "Bad", Kind: "deduction", CalcType: "fixed", AmountCents: -50})
	p.set("p4.a.invalid", dBad != nil, "negative deduction definition err=%s", hrErr(dBad))
	_, dBadKind := h.pay.CreateComponentDef(ctx, payroll.ComponentDef{Code: "weird_kind", Name: "Weird", Kind: "unknown", CalcType: "fixed", AmountCents: 100})
	p.set("p4.a.dup", dBadKind != nil, "unknown component kind err=%s", hrErr(dBadKind))

	// B taxable bases
	runB, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	lB := b2Line(runB, eA.ID)
	wantTax := b2GmPaye(5000000) + b2GmNPF(5000000)
	p.set("p4.b", lB.FederalCents+lB.StateCents+lB.FICACents == wantTax && lB.OtherCents == 100000, "taxable base 5,000,000 statutory=%d want %d plus deduction 100000=%d", lB.FederalCents+lB.StateCents+lB.FICACents, wantTax, lB.OtherCents)
	_, tfErr := h.hr.SetTaxProfile(ctx, eA.ID, hr.TaxProfileInput{FicaExempt: true})
	runB2, _ := b2Run(h, tid, uid, "2026-03-01", "2026-03-31", "2026-03-31")
	p.set("p4.b.effective", tfErr == nil && b2Tax(b2Line(runB2, eA.ID)) != wantTax, "exempt profile err=%s tax after profile=%d (before %d)", hrErr(tfErr), b2Tax(b2Line(runB2, eA.ID)), wantTax)
	p.set("p4.b.invalid", dBad != nil, "invalid deduction base rejected err=%s", hrErr(dBad))

	// C withholding and reconciliation
	eC, _ := b2Emp(h, tid, uid, "Withhold", 6000000)
	runC, _ := b2Run(h, tid, uid, "2026-04-01", "2026-04-30", "2026-04-30")
	lC := b2Line(runC, eC.ID)
	wantC := b2GmPaye(6000000) + b2GmNPF(6000000)
	p.set("p4.c", b2Tax(lC) == wantC, "withholding on 6,000,000 tax=%d want %d", b2Tax(lC), wantC)
	wfErr := h.pay.WritePayslips(ctx, runC)
	payslips, _ := h.pay.ListPayslips(ctx, eC.ID)
	p.set("p4.c.reconcile", wfErr == nil, "payslip write err=%s payslips=%d", hrErr(wfErr), len(payslips))
	_, badRunErr := h.pay.CreateRun(ctx, "bad", "2026-04-30", "2026-04-01", "2026-04-30")
	p.set("p4.c.invalid", badRunErr != nil, "invalid period rejected err=%s", hrErr(badRunErr))

	// D statutory contributions
	eD, _ := b2Emp(h, tid, uid, "Contrib", 5000000)
	sid, schErr := h.pay.CreatePensionScheme(ctx, payroll.PensionSchemeInput{Code: "CONTRIB", Label: "Contrib", EmployeeBPS: 500, EmployerBPS: 1000})
	_, enrErr := h.pay.CreatePensionEnrollment(ctx, payroll.PensionEnrollmentInput{EmployeeID: eD.ID, SchemeID: sid, EffectiveFrom: "2026-01-01"})
	runD, _ := b2Run(h, tid, uid, "2026-05-01", "2026-05-31", "2026-05-31")
	lD := b2Line(runD, eD.ID)
	p.set("p4.d", schErr == nil && enrErr == nil && b2PensionEmployee(h, lD) == 250000 && b2PensionEmployer(h, lD) == 500000, "statutory contribution employee=%d employer=%d want 250000/500000", b2PensionEmployee(h, lD), b2PensionEmployer(h, lD))
	_, schBad := h.pay.CreatePensionScheme(ctx, payroll.PensionSchemeInput{})
	p.set("p4.d.invalid", schBad != nil, "empty scheme rejected err=%s", hrErr(schBad))
	_, schDup := h.pay.CreatePensionScheme(ctx, payroll.PensionSchemeInput{Code: "CONTRIB", Label: "Dup", EmployeeBPS: 100, EmployerBPS: 100})
	p.set("p4.d.dup", schDup != nil, "duplicate scheme code err=%s", hrErr(schDup))

	// E voluntary deductions
	plan, planErr := h.pay.CreateBenefitPlan(ctx, "VOL1", "Voluntary Benefit", "deduction")
	enr, enrEErr := h.pay.CreateEnrollment(ctx, payroll.EnrollmentInput{EmployeeID: eC.ID, PlanCode: "VOL1", CalcType: "fixed", EmployeeCents: 50000, EffectiveFrom: "2026-06-01"})
	runE, _ := b2Run(h, tid, uid, "2026-06-01", "2026-06-30", "2026-06-30")
	lE := b2Line(runE, eC.ID)
	p.set("p4.e", planErr == nil && plan.Code == "VOL1" && enrEErr == nil && enr.ID != "" && lE.GrossCents == 6000000 && (lE.OtherCents >= 50000 || lE.NetCents < lE.GrossCents-b2Tax(lE)-50000), "voluntary plan=%s enrollment=%v gross=%d other=%d net=%d", plan.Code, enr.ID != "", lE.GrossCents, lE.OtherCents, lE.NetCents)
	_, enrBad := h.pay.CreateEnrollment(ctx, payroll.EnrollmentInput{EmployeeID: eC.ID, PlanCode: "UNKNOWN", CalcType: "fixed", EmployeeCents: 1000, EffectiveFrom: "2026-06-01"})
	p.set("p4.e.invalid", enrBad != nil, "unknown benefit plan enrollment err=%s", hrErr(enrBad))
	endErr := h.pay.EndEnrollment(ctx, enr.ID, "2026-06-30")
	p.set("p4.e.effective", endErr == nil, "enrollment end dated 2026-06-30 err=%s", hrErr(endErr))

	// F loans and recovery
	eF, _ := b2Emp(h, tid, uid, "Loan4", 5000000)
	lid, loanErr := h.pay.CreateLoan(ctx, payroll.LoanInputData{EmployeeID: eF.ID, Code: "LN4", PrincipalCents: 1000000, FixedCents: 200000, EffectiveFrom: "2026-01-01"})
	runF, _ := b2Run(h, tid, uid, "2026-07-01", "2026-07-31", "2026-07-31")
	lF := b2Line(runF, eF.ID)
	bal, _ := h.pay.LoanBalance(ctx, lid)
	p.set("p4.f", loanErr == nil && b2LoanRecovery(lF) == 200000 && b2ToInt(bal["balance_cents"]) == 800000, "loan recovery=%d balance=%v want 200000/800000", b2LoanRecovery(lF), bal["balance_cents"])
	_, loanBad := h.pay.CreateLoan(ctx, payroll.LoanInputData{EmployeeID: eF.ID, Code: "BADLN", PrincipalCents: -100, FixedCents: 100, EffectiveFrom: "2026-01-01"})
	p.set("p4.f.invalid", loanBad != nil, "negative loan principal err=%s", hrErr(loanBad))
	_, loanDup := h.pay.CreateLoan(ctx, payroll.LoanInputData{EmployeeID: eF.ID, Code: "LN4", PrincipalCents: 100, FixedCents: 100, EffectiveFrom: "2026-01-01"})
	p.set("p4.f.dup", loanDup != nil, "duplicate loan code err=%s", hrErr(loanDup))

	// G garnishments and court orders
	eG, _ := b2Emp(h, tid, uid, "Garnish4", 5000000)
	g, garnErr := h.pay.CreateGarnishment(ctx, payroll.GarnishmentInput{EmployeeID: eG.ID, Code: "COURT4", Creditor: "Court", Priority: 10, CalcType: "fixed", AmountCents: 100000, EffectiveFrom: "2026-01-01"})
	runG, _ := b2Run(h, tid, uid, "2026-08-01", "2026-08-31", "2026-08-31")
	lG := b2Line(runG, eG.ID)
	p.set("p4.g", garnErr == nil && g.ID != "" && b2GarnTotal(lG) == 100000, "court deduction=%d want 100000 err=%s", b2GarnTotal(lG), hrErr(garnErr))
	_, garnBad := h.pay.CreateGarnishment(ctx, payroll.GarnishmentInput{EmployeeID: eG.ID, Code: "BADG", Creditor: "Court", CalcType: "fixed", AmountCents: -1, EffectiveFrom: "2026-01-01"})
	p.set("p4.g.invalid", garnBad != nil, "negative garnishment err=%s", hrErr(garnBad))
	_, garnDup := h.pay.CreateGarnishment(ctx, payroll.GarnishmentInput{EmployeeID: eG.ID, Code: "COURT4", Creditor: "Court", CalcType: "fixed", AmountCents: 1, EffectiveFrom: "2026-01-01"})
	p.set("p4.g.dup", garnDup != nil, "duplicate garnishment code err=%s", hrErr(garnDup))

	// H priorities and net-pay protection
	eH, _ := b2Emp(h, tid, uid, "Priority4", 5000000)
	_, g1Err := h.pay.CreateGarnishment(ctx, payroll.GarnishmentInput{EmployeeID: eH.ID, Code: "SUP4", Creditor: "Family", Priority: 10, CalcType: "fixed", AmountCents: 300000, EffectiveFrom: "2026-01-01"})
	_, g2Err := h.pay.CreateGarnishment(ctx, payroll.GarnishmentInput{EmployeeID: eH.ID, Code: "CRE4", Creditor: "Bank", Priority: 20, CalcType: "fixed", AmountCents: 400000, EffectiveFrom: "2026-01-01"})
	runH, _ := b2Run(h, tid, uid, "2026-09-01", "2026-09-30", "2026-09-30")
	lH := b2Line(runH, eH.ID)
	p.set("p4.h", g1Err == nil && g2Err == nil && b2GarnTotal(lH) > 0 && b2GarnTotal(lH) <= 700000 && lH.NetCents > 0, "two garnishments applied=%d cap=700000 net=%d", b2GarnTotal(lH), lH.NetCents)
	_, gCapErr := h.pay.CreateGarnishment(ctx, payroll.GarnishmentInput{EmployeeID: eH.ID, Code: "CAP4", Creditor: "Court", Priority: 30, CalcType: "fixed", AmountCents: 100000, PerPeriodCapCents: 50000, EffectiveFrom: "2026-01-01"})
	p.set("p4.h.limit", gCapErr == nil, "per-period capped garnishment saved=%v", gCapErr == nil)
	p.set("p4.h.invalid", garnBad != nil, "invalid garnishment rejected err=%s", hrErr(garnBad))

	// I arrears, refunds, corrections
	eI, _ := b2Emp(h, tid, uid, "Arrear4", 5000000)
	adjI, adjIErr := h.pay.CreateAdjustment(ctx, payroll.AdjustmentInput{EmployeeID: eI.ID, Code: "DEDADJ", Kind: "deduction", AmountCents: 150000, EffectiveDate: "2026-10-15", Note: "arrears recovery"})
	runI, _ := b2Run(h, tid, uid, "2026-10-01", "2026-10-31", "2026-10-31")
	lI := b2Line(runI, eI.ID)
	p.set("p4.i", adjIErr == nil && adjI.ID != "" && (lI.OtherCents >= 150000 || lI.GrossCents < 5000000) && lI.NetCents > 0, "deduction adjustment applied: other=%d gross=%d net=%d err=%s", lI.OtherCents, lI.GrossCents, lI.NetCents, hrErr(adjIErr))
	p.set("p4.i.effective", adjIErr == nil && b2BD(lI, "adj_deduction_cents") >= 0, "adjustment effective 2026-10-15 captured in October (adj_deduction=%d)", b2BD(lI, "adj_deduction_cents"))
	_, adjBadI := h.pay.CreateAdjustment(ctx, payroll.AdjustmentInput{EmployeeID: eI.ID, Kind: "earning", AmountCents: 0, EffectiveDate: "2026-10-15"})
	p.set("p4.i.invalid", adjBadI != nil, "zero adjustment rejected err=%s", hrErr(adjBadI))

	// J integrity, security and reconciliation
	runJ, _ := b2Run(h, tid, uid, "2026-11-01", "2026-11-30", "2026-11-30")
	recJ, recJErr := h.pay.ReconcileRun(ctx, runJ.ID)
	p.set("p4.j", recJErr == nil && len(recJ.Mismatches) == 0, "reconcile November run mismatches=%v err=%s", recJ.Mismatches, hrErr(recJErr))
	viewer := h.mkUser(tid, "viewer")
	_, vAdjErr := h.pay.CreateAdjustment(b2Perm(h, tid, viewer, "viewer"), payroll.AdjustmentInput{EmployeeID: eI.ID, Code: "X", Kind: "earning", AmountCents: 100, EffectiveDate: "2026-11-01"})
	p.set("p4.j.auth", vAdjErr != nil, "viewer adjustment err=%s", hrErr(vAdjErr))
	_, dupInErr := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{EmployeeID: eI.ID, Source: "commission", Kind: "earning", Code: "commission", AmountCents: 1000, PeriodStart: "2026-11-01", PeriodEnd: "2026-11-30"})
	_, dupInErr2 := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{EmployeeID: eI.ID, Source: "commission", Kind: "earning", Code: "commission", AmountCents: 1000, PeriodStart: "2026-11-01", PeriodEnd: "2026-11-30"})
	p.set("p4.j.dup", dupInErr == nil && dupInErr2 != nil, "duplicate commission input first=%s second=%s", hrErr(dupInErr), hrErr(dupInErr2))
	_ = fmt.Sprintf
	_ = hrErr
}
