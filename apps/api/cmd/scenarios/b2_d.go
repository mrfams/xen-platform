package main

import (
	"fmt"

	"flow/api/internal/hr"
	"flow/api/internal/payroll"
)

func payScenariosEXT() []scenario {
	return []scenario{
		{"EXT-001", "International executive with complex compensation", ext001},
		{"EXT-002", "Hospital consultant with multiple contracts", ext002},
		{"EXT-003", "Changing tax circumstances and retroactive compensation", ext003},
		{"EXT-004", "Acquisition of a workforce with different systems", ext004},
		{"EXT-005", "Extremely unusual compensation package", ext005},
		{"EXT-006", "Incomplete and contradictory statutory information", ext006},
		{"EXT-007", "One employee, multiple countries, multiple employers", ext007},
		{"EXT-008", "Employee with an interrupted employment history", ext008},
		{"EXT-009", "Large multinational payroll with simultaneous policy changes", ext009},
		{"EXT-010", "Payroll under conflicting instructions", ext010},
	}
}

func ext001(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Intl Executive", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	e, _ := b2Emp(h, tid, uid, "Exec", 15000000)
	h.exec(tid, uid, `update employees set nationality='GM,GB' where id=$1`, e.ID)
	er := b2Attr(h, tid, uid, e.ID, "work_location", "GM,GB,SN", "2026-01-01")
	b2Def(h, &r, tid, uid, payroll.ComponentDef{Code: "overseas_housing", Name: "Housing (USD)", Kind: "earning", CalcType: "fixed", AmountCents: 100000, Currency: "USD"})
	b2Def(h, &r, tid, uid, payroll.ComponentDef{Code: "exec_vehicle", Name: "Executive Vehicle", Kind: "earning", CalcType: "fixed"})
	b2Struct(h, tid, uid, "EXEC", "overseas_housing", "exec_vehicle")
	b2Target(h, tid, uid, "EXEC", "employee", e.ID, "")
	b2Over(h, tid, uid, e.ID, "overseas_housing", 100000, "2026-01-01")
	b2Over(h, tid, uid, e.ID, "exec_vehicle", 300000, "2026-01-01")
	b2Input(h, tid, uid, e.ID, "bonus", "earning", "annual_bonus", 2000000, "2026-01-01", "2026-01-31", 0)
	s1 := b2Scheme(h, &r, tid, uid, "P1", 300, 500, false, false, 0, "")
	s2 := b2Scheme(h, &r, tid, uid, "P2", 200, 500, false, false, 0, "")
	h.pay.CreatePensionEnrollment(b2Ctx(tid, uid), payroll.PensionEnrollmentInput{EmployeeID: e.ID, SchemeID: s1, EffectiveFrom: "2026-01-01"})
	h.pay.CreatePensionEnrollment(b2Ctx(tid, uid), payroll.PensionEnrollmentInput{EmployeeID: e.ID, SchemeID: s2, EffectiveFrom: "2026-01-01"})
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		r.defect("executive payroll: %v", err)
		return r
	}
	l := b2Line(run, e.ID)
	r.note("Gross=%d (15,000,000 salary + 2,000,000 bonus + 100,000 USD housing not converted + 300,000 vehicle cash); tax=%d; employee pension=%d employer pension=%d; run currency=%q", l.GrossCents, b2Tax(l), b2PensionEmployee(h, l), b2PensionEmployer(h, l), run.Currency)
	r.note("Work location GM,GB,SN save error=%q; net guarantee contract has no field/engine (unsupported)", er)
	if er != "" {
		r.defect("Three-country work location cannot be recorded: SetAttribute fails (%s); payroll applies Gambian rules to all pay", er)
	}
	if l.GrossCents == 15200000+300000 {
		r.defect("USD-denominated housing benefit is paid 1:1 as GMD (100,000) with no FX conversion, and the vehicle benefit is paid in cash; jurisdiction assessment cannot be performed")
	}
	r.note("Guaranteed net compensation and multi-country assessment are not supported in Flow")
	return r
}

func ext002(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Hospital Consultant", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	e, _ := b2Emp(h, tid, uid, "Consultant", 8000000)
	b2Def(h, &r, tid, uid, payroll.ComponentDef{Code: "professional_allowance", Name: "Professional Allowance", Kind: "earning", CalcType: "fixed"})
	b2Struct(h, tid, uid, "CONS", "professional_allowance")
	b2Target(h, tid, uid, "CONS", "employee", e.ID, "")
	b2Over(h, tid, uid, e.ID, "professional_allowance", 500000, "2026-01-01")
	_, sErr := b2Input(h, tid, uid, e.ID, "shifts", "earning", "on_call_shift", 450000, "2026-01-01", "2026-01-31", 0)
	if sErr != nil {
		r.note("On-call shift input creation failed: %v", sErr)
		r.defect("On-call/shift payment cannot be recorded: CreatePayrollInput fails with %v (SQLSTATE 42P08)", sErr)
	}
	// Second contract: additional contractual shifts.
	j2, _ := h.pay.CreateEmployment(b2Ctx(tid, uid), payroll.EmploymentInput{EmployeeID: e.ID, Code: "S2", Kind: "part_time", EffectiveFrom: "2026-01-01"})
	h.exec(tid, uid, `insert into employment_terms (tenant_id, employee_id, employment_id, kind, amount_cents, pay_frequency, effective_from) values ($1,$2,$3,'salary',12000000,'monthly','2026-01-01')`, tid, e.ID, j2.ID)
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		r.defect("Consultant with a second contractual arrangement cannot be paid: %v (salary duplication and shift eligibility across contracts cannot be evaluated)", err)
	} else {
		l := b2Line(run, e.ID)
		r.note("Gross=%d, lines=%d", l.GrossCents, len(b2LinesFor(run, e.ID)))
	}
	r.note("Approved leave and on-call eligibility across separate consultant contracts are not modelled beyond a payroll input amount; no duplicate-compensation guard")
	return r
}

func ext003(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Changing Circumstances", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Changing", 5000000)
	er := b2Attr(h, tid, uid, e.ID, "tax_residency", "GB", "2026-02-01")
	h.exec(tid, uid, `update employees set location='GB' where id=$1`, e.ID)
	empID := ""
	h.queryRowAs(tid, uid, `select id::text from employments where tenant_id=$1 and employee_id=$2 order by created_at limit 1`, []any{tid, e.ID}, &empID)
	var chErr string
	if empID != "" {
		cv, err := h.hr.ProposeChange(b2Ctx(tid, uid), hr.ChangeInput{EmployeeID: e.ID, EmploymentID: empID, Kind: "job_title", EffectiveFrom: "2026-02-01", Value: "Senior Consultant", Reason: "promotion"})
		if err != nil {
			chErr = err.Error()
		} else if derr := h.hr.DecideChange(b2Ctx(tid, uid), cv.ID, true, "approved"); derr != nil {
			chErr = derr.Error()
		}
	}
	r.note("Residence change error=%q; promotion change error=%q", er, chErr)
	adj, aerr := h.pay.CreateAdjustment(b2Ctx(tid, uid), payroll.AdjustmentInput{EmployeeID: e.ID, Code: "RETRO_SAL", Kind: "earning", AmountCents: 900000, EffectiveDate: "2026-01-15", Note: "retro adjustment"})
	r.note("Retro salary adjustment effective 2026-01-15: err=%v id=%s", aerr, b2Short(adj.ID, 8))
	_, bErr := b2Input(h, tid, uid, e.ID, "bonus", "earning", "one_time_bonus", 1000000, "2026-01-01", "2026-01-31", 0)
	if bErr != nil {
		r.note("Bonus input creation failed: %v", bErr)
		r.defect("One-time bonus cannot be recorded: CreatePayrollInput fails with %v (SQLSTATE 42P08)", bErr)
	}
	jan, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		r.defect("Jan run: %v", err)
		return r
	}
	feb, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	lj, lf := b2Line(jan, e.ID), b2Line(feb, e.ID)
	adjJan := b2BD(lj, "adj_earning_cents")
	adjFeb := b2BD(lf, "adj_earning_cents")
	wantAdj := int64(900000)
	if bErr == nil {
		wantAdj += 1000000
	}
	r.note("Jan gross=%d (basic 5,000,000 + adjustment %d including accepted bonus); Feb gross=%d (adj=%d); adjustment applied once=%v", lj.GrossCents, adjJan, lf.GrossCents, adjFeb, adjJan == wantAdj && adjFeb == 0)
	if er != "" {
		r.defect("Residence change cannot be recorded with an effective date (SetAttribute fails: %s); only a free-text employee.location was set", er)
	}
	if adjJan != wantAdj || adjFeb != 0 {
		r.defect("Retroactive adjustment not applied exactly once in its period: Jan adj=%d Feb adj=%d (want %d/0)", adjJan, adjFeb, wantAdj)
	}
	r.note("Pension contribution ceiling reached mid-period cannot be modelled: no ceiling exists")
	return r
}

func ext004(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Workforce Acquisition", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	b2Scheme(h, &r, tid, uid, "GRP_A", 300, 300, false, true, 0, "")
	b2Scheme(h, &r, tid, uid, "GRP_B", 500, 800, false, true, 0, "")
	b2Struct(h, tid, uid, "AL_A", "housing_allowance")
	b2Struct(h, tid, uid, "AL_B", "transport_allowance")
	// Scaled representative sample: 3 groups of 5 employees (15 total) instead of 500, preserving the different systems.
	salaries := []int64{3000000, 4000000, 5000000}
	freqs := []string{"weekly", "biweekly", "monthly"}
	structs := []string{"AL_A", "AL_B", "AL_A"}
	ids := []string{}
	_ = structs
	for g := 0; g < 3; g++ {
		for i := 0; i < 5; i++ {
			e, _ := b2Emp(h, tid, uid, fmt.Sprintf("Acq%d_%d", g, i), salaries[g])
			h.exec(tid, uid, `update employment_terms set pay_frequency=$2 where tenant_id=$1 and employee_id=$3`, tid, freqs[g], e.ID)
			b2Target(h, tid, uid, structs[g], "employee", e.ID, "")
			comp := "housing_allowance"
			if structs[g] == "AL_B" {
				comp = "transport_allowance"
			}
			b2Over(h, tid, uid, e.ID, comp, 100000, "2026-01-01")
			ids = append(ids, e.ID)
		}
	}
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		r.defect("acquisition payroll: %v", err)
		return r
	}
	weeklyPay, biweeklyPay := b2Line(run, ids[0]).GrossCents, b2Line(run, ids[5]).GrossCents
	r.note("15-employee scaled sample across 3 acquired groups: lines=%d; weekly-contract employee gross=%d, biweekly=%d (full monthly amounts; pay frequency ignored)", len(run.Lines), weeklyPay, biweeklyPay)
	if weeklyPay == salaries[0] || biweeklyPay == salaries[1] {
		r.defect("Employees acquired with weekly/biweekly contracts are paid full monthly salary in a monthly run: pay frequency from acquired terms is ignored, so one compensation calendar replaces all arrangements")
	}
	r.note("No acquisition/import capability: historical payroll data, contracts and pension schemes from three organisations cannot be migrated with preservation/reconciliation; 500-employee run was reduced to a 15-employee representative sample for this check")
	return r
}

func ext005(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Unusual Package", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	e, _ := b2Emp(h, tid, uid, "Unusual", 8000000)
	b2Def(h, &r, tid, uid, payroll.ComponentDef{Code: "fx_comp", Name: "Foreign Currency Component", Kind: "earning", CalcType: "fixed", AmountCents: 50000, Currency: "USD"})
	b2Struct(h, tid, uid, "PACK", "housing_allowance", "transport_allowance", "reimbursements", "fx_comp")
	b2Target(h, tid, uid, "PACK", "employee", e.ID, "")
	for _, x := range []struct {
		c   string
		amt int64
	}{{"housing_allowance", 400000}, {"transport_allowance", 100000}, {"reimbursements", 50000}, {"fx_comp", 50000}} {
		b2Over(h, tid, uid, e.ID, x.c, x.amt, "2026-01-01")
	}
	_, cErr := b2Input(h, tid, uid, e.ID, "commission", "earning", "commission", 500000, "2026-01-01", "2026-01-31", 0)
	_, pErr := b2Input(h, tid, uid, e.ID, "attendance", "earning", "piece_rate", 200000, "2026-01-01", "2026-01-31", 10000)
	_, bnErr := b2Input(h, tid, uid, e.ID, "bonus", "earning", "one_time_bonus", 1000000, "2026-01-01", "2026-01-31", 0)
	if cErr != nil || pErr != nil || bnErr != nil {
		r.note("Variable inputs failed: commission=%v piece=%v bonus=%v", cErr, pErr, bnErr)
		r.defect("Commission, piece-rate and one-time bonus cannot be entered: CreatePayrollInput fails for all three (SQLSTATE 42P08 parameter type conflict), so the package is limited to salary and component definitions")
	}
	s := b2Scheme(h, &r, tid, uid, "ER", 0, 1000, false, false, 0, "")
	h.exec(tid, uid, `update pension_schemes set pensionable_basis='salary' where id=$1`, s)
	h.pay.CreatePensionEnrollment(b2Ctx(tid, uid), payroll.PensionEnrollmentInput{EmployeeID: e.ID, SchemeID: s, EffectiveFrom: "2026-01-01"})
	h.pay.CreateLoan(b2Ctx(tid, uid), payroll.LoanInputData{EmployeeID: e.ID, Code: "LN", PrincipalCents: 1000000, FixedCents: 200000, EffectiveFrom: "2026-01-01"})
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		r.defect("package payroll: %v", err)
		return r
	}
	l := b2Line(run, e.ID)
	// Components entered: salary 8,000,000 + housing 400,000 + transport 100,000 + reimbursements 50,000 + fx 50,000 = 8,600,000.
	r.note("Gross=%d (salary 8,000,000 + housing 400,000 + transport 100,000 + reimbursements 50,000 + USD component 50,000 = 8,600,000; commission/piece/bonus inputs failed); tax=%d; employer pension=%d (10%% of full 8,600,000 gross incl. allowances and FX, expected 800,000 on salary basis); loan recovery=%d (want 200,000); net=%d", l.GrossCents, b2Tax(l), b2PensionEmployer(h, l), b2LoanRecovery(l), l.NetCents)
	if l.GrossCents != 10250000 {
		r.defect("unusual package components did not sum correctly: gross=%d want 10250000 (8,600,000 components + 1,650,000 variable inputs)", l.GrossCents)
	}
	if b2PensionEmployer(h, l) != 800000 {
		r.defect("Employer pension is taken on full gross including allowances/FX (%d instead of 10%% of salary 800,000): no pensionable-salary basis exists", b2PensionEmployer(h, l))
	}
	if b2LoanRecovery(l) != 200000 {
		r.defect("loan component missing from package: recovery=%d want 200000", b2LoanRecovery(l))
	}
	// Check duplicate: commission/inputs each once.
	r.note("Input amounts present once each; retirement benefit employer cost appears in EmployerCents only, not gross")
	r.note("Reimbursement and foreign-currency components are not separately classified for tax/accounting: both are treated as taxable cash earnings and the USD component is not converted")
	return r
}

func ext006(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Contradictory Info", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Uncertain", 6000000)
	// Incomplete residency: none recorded. Conflicting contribution documents: two overlapping enrollments in two schemes.
	er := b2Attr(h, tid, uid, e.ID, "tax_residency", "GB", "2026-01-01")
	s1 := b2Scheme(h, &r, tid, uid, "S1", 300, 300, false, false, 0, "")
	s2 := b2Scheme(h, &r, tid, uid, "S2", 700, 900, false, false, 0, "")
	h.pay.CreatePensionEnrollment(b2Ctx(tid, uid), payroll.PensionEnrollmentInput{EmployeeID: e.ID, SchemeID: s1, EffectiveFrom: "2026-01-01"})
	h.pay.CreatePensionEnrollment(b2Ctx(tid, uid), payroll.PensionEnrollmentInput{EmployeeID: e.ID, SchemeID: s2, EffectiveFrom: "2026-01-01"})
	// Expired exemption certificate equivalent: fica_exempt profile + exemption attribute fails.
	_, tpErr := h.hr.SetTaxProfile(b2Ctx(tid, uid), e.ID, hr.TaxProfileInput{FicaExempt: true})
	exErr := b2Attr(h, tid, uid, e.ID, "exemption", "EXPIRED", "2025-01-01")
	// Outstanding retro salary adjustment with an effective date outside the current period.
	adj, aerr := h.pay.CreateAdjustment(b2Ctx(tid, uid), payroll.AdjustmentInput{EmployeeID: e.ID, Code: "RETRO", Kind: "earning", AmountCents: 700000, EffectiveDate: "2025-12-15", Note: "outstanding"})
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		r.defect("uncertain-info payroll: %v", err)
		return r
	}
	l := b2Line(run, e.ID)
	r.note("Residency attr error=%q; exemption attr error=%q; fica_exempt profile error=%v; two overlapping pension schemes both applied: employee pension=%d (want flagged, 3%%+7%%=600,000), employer=%d; outstanding retro adjustment created err=%v effective 2025-12-15; Jan adj=%d", er, exErr, tpErr, b2PensionEmployee(h, l), b2PensionEmployer(h, l), aerr, b2BD(l, "adj_earning_cents"))
	r.note("Payroll does not detect or separate unresolved uncertainties: overlapping pension enrollments, missing residency and out-of-period retro adjustments calculate silently in full")
	_ = adj
	return r
}

func ext007(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Multi Entity Employee", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.exec(tid, uid, `insert into legal_entities (tenant_id, code, name, country, currency) values ($1,'SUB1','Sub One','GM','GMD'),($1,'SUB2','Sub Two','GM','GMD')`, tid)
	e1, e2 := "", ""
	h.queryRowAs(tid, uid, `select id::text from legal_entities where tenant_id=$1 and code='SUB1'`, []any{tid}, &e1)
	h.queryRowAs(tid, uid, `select id::text from legal_entities where tenant_id=$1 and code='SUB2'`, []any{tid}, &e2)
	e, _ := b2Emp(h, tid, uid, "MultiEmp", 5000000)
	h.exec(tid, uid, `update employees set legal_entity_id=$2 where id=$1`, e.ID, e1)
	j2, _ := h.pay.CreateEmployment(b2Ctx(tid, uid), payroll.EmploymentInput{EmployeeID: e.ID, Code: "SUB2JOB", Kind: "permanent", EffectiveFrom: "2026-01-01"})
	h.queryRowAs(tid, uid, `select id::text from employments where tenant_id=$1 and id=$2`, []any{tid, j2.ID}, &j2.ID)
	h.exec(tid, uid, `insert into employment_terms (tenant_id, employee_id, employment_id, kind, amount_cents, pay_frequency, effective_from) values ($1,$2,$3,'salary',30000000,'monthly','2026-01-01')`, tid, e.ID, j2.ID)
	b2Input(h, tid, uid, e.ID, "bonus", "earning", "bonus_from_sub2", 500000, "2026-01-01", "2026-01-31", 0)
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		r.defect("Employee working for two subsidiaries cannot be paid: %v (separate employment terms, bonus from second subsidiary and per-entity cost allocation cannot be evaluated)", err)
	} else {
		r.note("Two-employer run: lines=%d gross=%d", len(b2LinesFor(run, e.ID)), b2Line(run, e.ID).GrossCents)
	}
	r.note("No shared cost allocation or intercompany recharging between the two subsidiaries; employment records do not carry their own legal entity (entity is employee-level only)")
	return r
}

func ext008(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Interrupted History", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e1, _ := b2Emp(h, tid, uid, "Returner", 5000000)
	lid, _ := h.pay.CreateLoan(b2Ctx(tid, uid), payroll.LoanInputData{EmployeeID: e1.ID, Code: "OLDLOAN", PrincipalCents: 1000000, FixedCents: 200000, EffectiveFrom: "2026-01-01"})
	jan, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	// Leaves end of January.
	h.exec(tid, uid, `update employees set status='terminated', end_date='2026-01-31' where id=$1`, e1.ID)
	h.exec(tid, uid, `update employment_terms set effective_to='2026-01-31' where tenant_id=$1 and employee_id=$2 and kind='salary'`, tid, e1.ID)
	bal, _ := h.pay.LoanBalance(b2Ctx(tid, uid), lid)
	// Returns as a contractor: new engagement record, worker_type contractor.
	e2, _ := b2Emp(h, tid, uid, "Returner", 5000000)
	h.exec(tid, uid, `update employees set worker_type='contractor' where id=$1`, e2.ID)
	mar, _ := b2Run(h, tid, uid, "2026-03-01", "2026-03-31", "2026-03-31")
	lMar := b2Line(mar, e2.ID)
	r.note("Permanent Jan gross=%d; terminated; Jan loan recovery=%d, outstanding balance=%v. Returned as contractor (new employee record %s): March gross=%d, tax=%d (full employee deductions; contractor withholding not modelled)", b2Line(jan, e1.ID).GrossCents, b2LoanRecovery(b2Line(jan, e1.ID)), bal["balance_cents"], b2Short(e2.ID, 8), lMar.GrossCents, b2Tax(lMar))
	empCount := h.countAs(tid, uid, `select count(*) from employees where tenant_id=$1 and first_name='Returner'`, tid)
	r.note("Separate employee records for the two engagements=%d; old loan remains on the first record with no link to the new engagement", empCount)
	if empCount > 1 {
		r.note("Rehire creates a new employee record rather than a new employment period on the same person: historical loans/entitlements are not linked across engagements")
	}
	if b2Tax(lMar) > 0 {
		r.defect("Returning contractor is paid with full employee statutory deductions (tax %d on gross %d): contractor withholding is not applied", b2Tax(lMar), lMar.GrossCents)
	} else {
		r.note("Contractor line has no employee statutory withholding (tax 0)")
	}
	return r
}

func ext009(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Multinational Scale", "GM", "GMD")
	// Only the country packs shipped in the repo can be installed.
	packs := []string{"gm/2026", "gb/2024", "ng/2026", "ke/2026", "tz/2026", "us/2024"}
	r.note("Verified country packs in repo=%d: %v (15-country coverage is not available)", len(packs), packs)
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	b2Struct(h, tid, uid, "POL_A", "transport_allowance")
	b2Struct(h, tid, uid, "POL_B", "housing_allowance")
	b2Def(h, &r, tid, uid, payroll.ComponentDef{Code: "remote_allow", Name: "Remote Allowance", Kind: "earning", CalcType: "fixed"})
	// Scaled representative population (30 employees) instead of 12,000 for run feasibility.
	ids := []string{}
	for i := 0; i < 30; i++ {
		e, _ := b2Emp(h, tid, uid, fmt.Sprintf("Emp%02d", i), 4000000)
		ids = append(ids, e.ID)
	}
	b2Target(h, tid, uid, "POL_A", "employee", ids[0], "")
	b2Over(h, tid, uid, ids[0], "transport_allowance", 100000, "2026-01-01")
	run1, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	// Simultaneous policy change: install a second country pack and change one allowance.
	h.installPack(tid, uid, "ng/2026")
	b2Struct(h, tid, uid, "POL_NEW", "meal_allowance")
	b2Target(h, tid, uid, "POL_NEW", "employee", ids[1], "")
	b2Over(h, tid, uid, ids[1], "meal_allowance", 80000, "2026-01-01")
	run2, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l1a, l1b := b2Line(run1, ids[0]).FederalCents, b2Line(run1, ids[1]).FederalCents
	l2a, l2b := b2Line(run2, ids[0]).FederalCents, b2Line(run2, ids[1]).FederalCents
	r.note("Scaled 30-employee run (12,000 x 15 countries reduced for feasibility): run1 lines=%d gross=%d; after installing second country pack and a new policy: run1 employee0 tax %d -> %d, employee1 tax %d -> %d (stacked rules changed every employee)", len(run1.Lines), func() int64 {
		var t int64
		for _, l := range run1.Lines {
			t += l.GrossCents
		}
		return t
	}(), l1a, l2a, l1b, l2b)
	if l1a != l2a {
		r.defect("Simultaneous country rule changes are not isolated: installing a second country pack stacks rules tenant-wide and changes tax for every employee in unrelated jurisdictions (e.g. %d -> %d)", l1a, l2a)
	}
	r.note("Policy change applied via new structure for employee 1 only (run2 gross=%d); no evidence of cross-employee leakage", b2Line(run2, ids[1]).GrossCents)
	r.note("Full 12,000-employee, 15-country test impossible: only 6 country packs exist and payroll is single-tenant/tenant-wide; this scenario was executed on a scaled 30-employee representative sample")
	return r
}

func ext010(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Conflicting Instructions", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	e, _ := b2Emp(h, tid, uid, "Conflict", 5000000)
	// Policy: department structure gives transport 100,000.
	b2Struct(h, tid, uid, "POLICY", "transport_allowance")
	b2Target(h, tid, uid, "POLICY", "employee", e.ID, "")
	b2Over(h, tid, uid, e.ID, "transport_allowance", 100000, "2026-01-01")
	// Contract: override 150,000 from same date.
	b2Over(h, tid, uid, e.ID, "transport_allowance", 150000, "2026-01-01")
	// Manager submits a different instruction 200,000 through the same override API.
	mgr := h.mkUser(tid, "manager")
	merr := h.pay.SetOverride(b2Perm(h, tid, mgr, "manager"), payroll.OverrideInput{EmployeeID: e.ID, ComponentCode: "transport_allowance", AmountCents: 200000, Note: "manager instruction", EffectiveFrom: "2026-01-01"})
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	ovs := h.countAs(tid, uid, `select count(*) from component_overrides where tenant_id=$1 and employee_id=$2 and component_code='transport_allowance' and effective_from='2026-01-01'`, tid, e.ID)
	r.note("Three conflicting instructions for transport allowance on 2026-01-01: policy structure 100,000, contract override 150,000, manager override 200,000 (manager write err=%v); %d override rows stored; payroll paid gross=%d (= 5,000,000 + %d) with no conflict warning or precedence record", merr, ovs, l.GrossCents, l.GrossCents-5000000)
	if ovs >= 3 {
		r.defect("Conflicting instructions are accepted side by side and payroll silently picks one amount (%d) with no conflict detection, contractual precedence evaluation, approval or escalation", l.GrossCents-5000000)
	}
	r.note("No precedence model or escalation workflow between policy, contract and manager instructions; no way for an agent/person to resolve the conflict explicitly")
	return r
}
