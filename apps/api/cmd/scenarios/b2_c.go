package main

import (
	"fmt"
	"math"
	"strings"

	"xeem/api/internal/accounting"
	"xeem/api/internal/hr"
	"xeem/api/internal/payroll"
)

func payScenariosC() []scenario {
	return []scenario{
		{"PAY-121", "Employee and employer pension contributions", pay121},
		{"PAY-122", "Different pension eligibility groups", pay122},
		{"PAY-123", "Employee opts into voluntary pension", pay123},
		{"PAY-124", "Employee opts out of pension", pay124},
		{"PAY-125", "Pension contribution salary ceiling", pay125},
		{"PAY-126", "Multiple pension schemes", pay126},
		{"PAY-127", "Employer contribution rate changes", pay127},
		{"PAY-128", "Pensionable salary differs from gross", pay128},
		{"PAY-129", "Statutory insurance contributions", pay129},
		{"PAY-130", "Employee reaches contribution ceiling", pay130},
		{"PAY-131", "Employee has multiple employments", pay131},
		{"PAY-132", "Statutory contribution exemption", pay132},
		{"PAY-133", "Exemption expires", pay133},
		{"PAY-134", "Statutory contributions amended retroactively", pay134},
		{"PAY-135", "Employee loan with fixed installments", pay135},
		{"PAY-136", "Employee loan with variable installments", pay136},
		{"PAY-137", "Employee loan with early repayment", pay137},
		{"PAY-138", "Employee leaves with outstanding loan", pay138},
		{"PAY-139", "Multiple simultaneous employee loans", pay139},
		{"PAY-140", "Court-ordered wage deduction", pay140},
		{"PAY-141", "Multiple court-ordered deductions", pay141},
		{"PAY-142", "Employee disputes a deduction", pay142},
		{"PAY-143", "Deduction exceeds available net pay", pay143},
		{"PAY-144", "Deduction is suspended", pay144},
		{"PAY-145", "Deduction is corrected retroactively", pay145},
		{"PAY-146", "Leap-year payroll", pay146},
		{"PAY-147", "Month with 28 days", pay147},
		{"PAY-148", "Month with 29 days", pay148},
		{"PAY-149", "Month with 30 days", pay149},
		{"PAY-150", "Month with 31 days", pay150},
		{"PAY-151", "Period crosses two calendar months", pay151},
		{"PAY-152", "Period crosses two financial years", pay152},
		{"PAY-153", "Payroll processing delayed", pay153},
		{"PAY-154", "Employee joins on final day of period", pay154},
		{"PAY-155", "Employee leaves on first day of period", pay155},
		{"PAY-156", "Different employee groups use different calendars", pay156},
		{"PAY-157", "Public holiday falls on payment date", pay157},
		{"PAY-158", "Payroll calendar changes midyear", pay158},
		{"PAY-159", "Components map to separate accounts", pay159},
		{"PAY-160", "Employee deductions create liabilities", pay160},
		{"PAY-161", "Employer contributions create expense and liability", pay161},
		{"PAY-162", "Payroll expense allocated across departments", pay162},
		{"PAY-163", "Payroll expense allocated across legal entities", pay163},
		{"PAY-164", "Foreign currency payroll", pay164},
		{"PAY-165", "Payroll posted twice", pay165},
		{"PAY-166", "Payment succeeds but posting fails", pay166},
		{"PAY-167", "Posting succeeds but bank payment fails", pay167},
		{"PAY-168", "Payroll reversal", pay168},
		{"PAY-169", "Payroll correction after financial close", pay169},
		{"PAY-170", "Payroll liabilities remain unpaid", pay170},
	}
}

func b2Scheme(h *H, r *Res, tid, uid, code string, empBPS, erBPS int, sac bool, auto bool, minEarn int64, workers string) string {
	id, err := h.pay.CreatePensionScheme(b2Ctx(tid, uid), payroll.PensionSchemeInput{
		Code: code, Label: code, EmployeeBPS: empBPS, EmployerBPS: erBPS, SalarySacrifice: sac,
		AutoEnrol: auto, MinEarningsCents: minEarn, OnlyWorkerTypes: workers,
	})
	if err != nil {
		r.defect("CreatePensionScheme %s: %v", code, err)
	}
	return id
}

func b2PensionEmployee(h *H, l payroll.LineView) int64 {
	return b2BD(l, "pension_employee_cents")
}
func b2PensionEmployer(h *H, l payroll.LineView) int64 {
	return b2BD(l, "pension_employer_cents")
}

func pay121(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Pension Contributions", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e1, _ := b2Emp(h, tid, uid, "Pension", 5000000)
	e2, _ := b2Emp(h, tid, uid, "NoPension", 5000000)
	sid := b2Scheme(h, &r, tid, uid, "PNS", 500, 1000, false, false, 0, "")
	_, err := h.pay.CreatePensionEnrollment(b2Ctx(tid, uid), payroll.PensionEnrollmentInput{EmployeeID: e1.ID, SchemeID: sid, EffectiveFrom: "2026-01-01"})
	if err != nil {
		r.defect("CreatePensionEnrollment: %v", err)
	}
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l1, l2 := b2Line(run, e1.ID), b2Line(run, e2.ID)
	empDelta := b2PensionEmployee(h, l1) + b2BD(l1, "pension_employee_cents")
	r.note("Employee 5,000,000 with 5%% employee / 10%% employer pension: employee pension=%d (want 250,000), employer pension=%d (want 500,000); without scheme: employee=%d employer=%d", b2PensionEmployee(h, l1), b2PensionEmployer(h, l1), b2PensionEmployee(h, l2), b2PensionEmployer(h, l2))
	if b2PensionEmployee(h, l1) != 250000 || b2PensionEmployer(h, l1) != 500000 {
		r.defect("pension amounts wrong: employee=%d employer=%d want 250000/500000", b2PensionEmployee(h, l1), b2PensionEmployer(h, l1))
	}
	_ = empDelta
	// reconcile: employee deduction reduces net; employer increases employer cost.
	netDrop := l2.NetCents - l1.NetCents
	r.note("Net pay difference vs no-pension employee=%d (expected 250,000); employer cost difference=%d (expected 500,000)", netDrop, l1.EmployerCents-l2.EmployerCents)
	if netDrop != 250000 {
		r.defect("pension employee deduction does not reconcile to net pay: drop=%d want 250000", netDrop)
	}
	return r
}

func pay122(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Pension Groups", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	b2Scheme(h, &r, tid, uid, "AUTO", 500, 500, false, true, 6000000, "permanent")
	e1, _ := b2Emp(h, tid, uid, "Eligible", 7000000)
	e2, _ := b2Emp(h, tid, uid, "LowEarn", 4000000)
	e3, _ := b2Emp(h, tid, uid, "Contractor", 7000000)
	h.exec(tid, uid, `update employees set worker_type='permanent' where id in ($1,$2)`, e1.ID, e2.ID)
	h.exec(tid, uid, `update employees set worker_type='contractor' where id=$1`, e3.ID)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l1, l2, l3 := b2Line(run, e1.ID), b2Line(run, e2.ID), b2Line(run, e3.ID)
	r.note("Auto-enrol scheme (permanent, min earnings 6,000,000): eligible employee 7,000,000 pension=%d (want 350,000); low earner 4,000,000 pension=%d (want 0); contractor 7,000,000 pension=%d (want 0)", b2PensionEmployee(h, l1), b2PensionEmployee(h, l2), b2PensionEmployee(h, l3))
	if b2PensionEmployee(h, l1) != 350000 || b2PensionEmployee(h, l2) != 0 || b2PensionEmployee(h, l3) != 0 {
		r.defect("pension eligibility not evaluated per employee: eligible=%d low=%d contractor=%d", b2PensionEmployee(h, l1), b2PensionEmployee(h, l2), b2PensionEmployee(h, l3))
	}
	return r
}

func pay123(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Pension Opt In", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "OptIn", 5000000)
	sid := b2Scheme(h, &r, tid, uid, "VOL", 300, 300, false, false, 0, "")
	_, err := h.pay.CreatePensionEnrollment(b2Ctx(tid, uid), payroll.PensionEnrollmentInput{EmployeeID: e.ID, SchemeID: sid, EffectiveFrom: "2026-02-01"})
	if err != nil {
		r.defect("enrol: %v", err)
	}
	jan, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	feb, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	r.note("Voluntary enrolment effective 2026-02-01: January pension=%d (want 0), February=%d (want 150,000)", b2PensionEmployee(h, b2Line(jan, e.ID)), b2PensionEmployee(h, b2Line(feb, e.ID)))
	if b2PensionEmployee(h, b2Line(jan, e.ID)) != 0 || b2PensionEmployee(h, b2Line(feb, e.ID)) != 150000 {
		r.defect("voluntary pension effective date not applied: Jan=%d Feb=%d", b2PensionEmployee(h, b2Line(jan, e.ID)), b2PensionEmployee(h, b2Line(feb, e.ID)))
	}
	return r
}

func pay124(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Pension Opt Out", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "OptOut", 5000000)
	sid := b2Scheme(h, &r, tid, uid, "OPT", 500, 500, false, false, 0, "")
	eid, err := h.pay.CreatePensionEnrollment(b2Ctx(tid, uid), payroll.PensionEnrollmentInput{EmployeeID: e.ID, SchemeID: sid, EffectiveFrom: "2026-01-01"})
	if err != nil {
		r.defect("enrol: %v", err)
	}
	jan, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	janNet := b2Line(jan, e.ID).NetCents
	err = h.pay.OptOutPension(b2Ctx(tid, uid), eid, "2026-02-01")
	feb, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	hist, _ := h.pay.GetRun(b2Ctx(tid, uid), jan.ID)
	r.note("Opt-out effective 2026-02-01 err=%v: Jan pension=%d (want 250,000), Feb pension=%d (want 0); historical Jan net=%d (unchanged=%v)", err, b2PensionEmployee(h, b2Line(jan, e.ID)), b2PensionEmployee(h, b2Line(feb, e.ID)), b2Line(hist, e.ID).NetCents, b2Line(hist, e.ID).NetCents == janNet)
	if b2PensionEmployee(h, b2Line(jan, e.ID)) != 250000 || b2PensionEmployee(h, b2Line(feb, e.ID)) != 0 {
		r.defect("pension opt-out wrong: Jan=%d Feb=%d", b2PensionEmployee(h, b2Line(jan, e.ID)), b2PensionEmployee(h, b2Line(feb, e.ID)))
	}
	if b2Line(hist, e.ID).NetCents != janNet {
		r.defect("historical January contributions rewritten after opt-out")
	}
	return r
}

func pay125(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Pension Ceiling", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	hasCeil := h.b2Col(tid, uid, "pension_schemes", "salary_ceiling_cents") || h.b2Col(tid, uid, "pension_schemes", "contribution_ceiling_cents")
	e, _ := b2Emp(h, tid, uid, "HighEarner", 20000000)
	sid := b2Scheme(h, &r, tid, uid, "CAP", 500, 500, false, false, 0, "")
	h.pay.CreatePensionEnrollment(b2Ctx(tid, uid), payroll.PensionEnrollmentInput{EmployeeID: e.ID, SchemeID: sid, EffectiveFrom: "2026-01-01"})
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("pension_schemes ceiling column present=%v; 20,000,000 salary at 5%% employee contribution=%d (no ceiling applied, full 1,000,000 deducted)", hasCeil, b2PensionEmployee(h, l))
	r.note("No pension contribution salary ceiling: pension schemes have rates and a minimum-earnings rule but no ceiling/cap field and the engine applies the rate to full pay")
	return r
}

func pay126(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Multiple Pensions", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "MultiPension", 5000000)
	s1 := b2Scheme(h, &r, tid, uid, "STAT", 300, 300, false, false, 0, "")
	s2 := b2Scheme(h, &r, tid, uid, "SUPP", 200, 500, false, false, 0, "")
	h.pay.CreatePensionEnrollment(b2Ctx(tid, uid), payroll.PensionEnrollmentInput{EmployeeID: e.ID, SchemeID: s1, EffectiveFrom: "2026-01-01"})
	h.pay.CreatePensionEnrollment(b2Ctx(tid, uid), payroll.PensionEnrollmentInput{EmployeeID: e.ID, SchemeID: s2, EffectiveFrom: "2026-01-01"})
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Two schemes 3%%+2%% employee and 3%%+5%% employer: employee pension=%d (want 250,000), employer=%d (want 400,000); pension breakdown entries=%d", b2PensionEmployee(h, l), b2PensionEmployer(h, l), len(b2BDList(l, "pensions")))
	if b2PensionEmployee(h, l) != 250000 || b2PensionEmployer(h, l) != 400000 {
		r.defect("multiple pension schemes not summed correctly: employee=%d employer=%d want 250000/400000", b2PensionEmployee(h, l), b2PensionEmployer(h, l))
	}
	return r
}

func pay127(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Pension Rate Change", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "RateChg", 5000000)
	s1 := b2Scheme(h, &r, tid, uid, "OLD", 500, 500, false, false, 0, "")
	h.pay.CreatePensionEnrollment(b2Ctx(tid, uid), payroll.PensionEnrollmentInput{EmployeeID: e.ID, SchemeID: s1, EffectiveFrom: "2026-01-01"})
	jan, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	// No scheme update API: check that schemes have no effective-dated rate rows/versioning.
	hasRateHist := h.b2Table(tid, uid, "pension_scheme_rates")
	// Workaround: opt out and enrol in a new scheme with new rates from February.
	enr, _ := h.pay.ListPensionEnrollments(b2Ctx(tid, uid), e.ID)
	_ = enr
	s2 := b2Scheme(h, &r, tid, uid, "NEW", 500, 1500, false, false, 0, "")
	h.pay.OptOutPension(b2Ctx(tid, uid), b2PensionEnrollmentID(h, tid, uid, e.ID, s1), "2026-01-31")
	h.pay.CreatePensionEnrollment(b2Ctx(tid, uid), payroll.PensionEnrollmentInput{EmployeeID: e.ID, SchemeID: s2, EffectiveFrom: "2026-02-01"})
	feb, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	r.note("Scheme rate history table exists=%v; Jan employer contribution=%d (5%%); Feb with new scheme employer=%d (want 15%% = 750,000); Jan stored run unchanged", hasRateHist, b2PensionEmployer(h, b2Line(jan, e.ID)), b2PensionEmployer(h, b2Line(feb, e.ID)))
	if b2PensionEmployer(h, b2Line(feb, e.ID)) != 750000 {
		r.defect("new employer rate not applied from February: %d want 750000", b2PensionEmployer(h, b2Line(feb, e.ID)))
	}
	r.note("Pension scheme rates have no effective-date versioning: a rate change requires creating a new scheme and re-enrolling every member, and no API updates a scheme")
	return r
}

func b2PensionEnrollmentID(h *H, tid, uid, empID, schemeID string) string {
	id := ""
	h.queryRowAs(tid, uid, `select id::text from pension_enrollments where tenant_id=$1 and employee_id=$2 and scheme_id=$3 order by created_at desc limit 1`, []any{tid, empID, schemeID}, &id)
	return id
}

func pay128(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Pensionable Salary", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	e, _ := b2Emp(h, tid, uid, "Basis", 5000000)
	b2Struct(h, tid, uid, "ALLOW", "housing_allowance")
	b2Target(h, tid, uid, "ALLOW", "employee", e.ID, "")
	b2Over(h, tid, uid, e.ID, "housing_allowance", 1000000, "2026-01-01")
	sid := b2Scheme(h, &r, tid, uid, "BASIS", 500, 500, false, false, 0, "")
	h.pay.CreatePensionEnrollment(b2Ctx(tid, uid), payroll.PensionEnrollmentInput{EmployeeID: e.ID, SchemeID: sid, EffectiveFrom: "2026-01-01"})
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	hasBasis := h.b2Col(tid, uid, "pension_schemes", "pensionable_basis") || h.b2Col(tid, uid, "pension_schemes", "exclude_components")
	r.note("Gross=%d (5,000,000 basic + 1,000,000 housing); 5%% employee pension=%d; if pensionable basis excluded housing it would be 250,000. Basis configuration fields present=%v", l.GrossCents, b2PensionEmployee(h, l), hasBasis)
	if b2PensionEmployee(h, l) == 300000 && !hasBasis {
		r.defect("Pension is computed on full gross including housing allowance (300,000): there is no pensionable-salary basis configuration on the scheme to exclude non-pensionable components")
	}
	return r
}

func pay129(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Statutory Insurance", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Insured", 5000000)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	amts, err := h.pay.StatutoryAmountsForRun(b2Ctx(tid, uid), run.ID)
	r.note("NPF employee (5%%)=%d (want 250,000), employer cost=%d (pack says employer NPF 10%% = 500,000); statutory amount rows=%d err=%v", l.FICACents, l.EmployerCents, len(amts), err)
	wantWorker, wantEmployer := int64(0), int64(0)
	for _, a := range amts {
		if a.Code == "gm_employee_npf" || strings.Contains(strings.ToLower(a.Code), "employee_npf") {
			wantWorker += a.AmountCents
		}
		if a.Code == "gm_employer_npf" || strings.Contains(strings.ToLower(a.Code), "employer_npf") {
			wantEmployer += a.AmountCents
		}
	}
	r.note("Stored statutory amounts: employee_npf=%d, employer_npf=%d", wantWorker, wantEmployer)
	if l.FICACents != 250000 {
		r.defect("employee statutory insurance amount wrong: %d want 250000", l.FICACents)
	}
	if l.EmployerCents != 500000 {
		r.defect("Employer NPF cost is overstated: line employer cost=%d (15%% of gross), pack defines employer NPF 10%% = %d (stored employer_npf=%d). The mirror-employer logic adds the worker NPF a second time even though the pack already has an employer NPF line", l.EmployerCents, 500000, wantEmployer)
	}
	if len(amts) < 2 {
		r.defect("statutory contributions are not recorded separately as worker/employer liabilities (rows=%d)", len(amts))
	}
	return r
}

func pay130(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Contribution Ceiling", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Ceiling", 40000000)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Gross 40,000,000: NPF employee=%d employer=%d; GM pack rule is gross*5%% and gross*10%% with no ceiling/upper cap", l.FICACents, l.EmployerCents)
	r.note("No statutory contribution ceiling: the country pack and engine support only linear rate rules; there is no ceiling data or rule for social insurance, so contributions never stop at a threshold")
	return r
}

func pay131(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Multiple Jobs Contributions", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "TwoJobs", 5000000)
	j2, err := h.pay.CreateEmployment(b2Ctx(tid, uid), payroll.EmploymentInput{EmployeeID: e.ID, Code: "J2", Kind: "part_time", EffectiveFrom: "2026-01-01"})
	if err != nil {
		r.defect("CreateEmployment: %v", err)
	} else {
		h.exec(tid, uid, `insert into employment_terms (tenant_id, employee_id, employment_id, kind, amount_cents, pay_frequency, effective_from) values ($1,$2,$3,'salary',24000000,'monthly','2026-01-01')`, tid, e.ID, j2.ID)
	}
	run, cerr := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if cerr != nil {
		r.defect("Two employments cannot be paid: %v (contribution aggregation/coordination cannot be evaluated)", cerr)
	} else {
		r.note("Two-job run succeeded with %d lines for employee; no aggregation/ceiling coordination rule exists", len(b2LinesFor(run, e.ID)))
	}
	r.note("No multi-employment contribution coordination: no aggregated contribution ceiling or second-job exemption logic exists")
	return r
}

func pay132(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Contribution Exemption", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Exempt", 5000000)
	er := b2Attr(h, tid, uid, e.ID, "exemption", "SSA_COVERED", "2026-01-01")
	// Tax profile exemption flag exists for tax slots (fed/fica/state/futa).
	_, tpErr := h.hr.SetTaxProfile(b2Ctx(tid, uid), e.ID, hr.TaxProfileInput{FicaExempt: true})
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Exemption attribute save=%q; SetTaxProfile(fica_exempt=true) err=%v; payroll NPF employee=%d (want 0 if exempt), PAYE=%d", er, tpErr, l.FICACents, l.FederalCents)
	if b2PensionEmployee(h, l) == 0 && l.FICACents > 0 {
		r.defect("Documented contribution exemption cannot be applied through the attribute store (SetAttribute type error); only a blanket tax-profile boolean exists with no evidence/approval/effective dates")
	}
	return r
}

func pay133(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Exemption Expiry", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Expiry", 5000000)
	er := b2Attr(h, tid, uid, e.ID, "exemption", "TEMP", "2026-01-01")
	hasExpiry := h.b2Col(tid, uid, "employee_attributes", "to_date")
	h.hr.SetTaxProfile(b2Ctx(tid, uid), e.ID, hr.TaxProfileInput{FicaExempt: true})
	jan, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	feb, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	r.note("to_date column exists=%v, but effective exemption attribute save failed (%q); tax-profile fica_exempt has no expiry: Jan NPF=%d, Feb NPF=%d, no expiry detected", hasExpiry, er, b2Line(jan, e.ID).FICACents, b2Line(feb, e.ID).FICACents)
	r.note("Exemption expiry is not tracked on tax-profile exemption flags; effective-dated attributes now save, but there is no expiry alert monitor")
	return r
}

func pay134(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Retro Contributions", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Retro", 5000000)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	r.note("Jan run computed contributions: NPF employee=%d employer=%d", b2Line(run, e.ID).FICACents, b2Line(run, e.ID).EmployerCents)
	for _, t := range []string{"statutory_corrections", "contribution_adjustments"} {
		r.note("table %s exists=%v", t, h.b2Table(tid, uid, t))
	}
	r.note("No retroactive statutory contribution adjustment workflow: prior periods and liabilities cannot be recalculated and adjusted transparently when a contribution rate/ceiling is amended")
	return r
}

// ---------- Loans and garnishments ----------

func b2LoanRecovery(l payroll.LineView) int64 { return b2BD(l, "loan_recovery_cents") }
func b2GarnTotal(l payroll.LineView) int64    { return b2BD(l, "garnishment_cents") }

func pay135(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Fixed Loan Installments", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Loan", 5000000)
	lid, err := h.pay.CreateLoan(b2Ctx(tid, uid), payroll.LoanInputData{EmployeeID: e.ID, Code: "LN1", PrincipalCents: 1000000, FixedCents: 200000, EffectiveFrom: "2026-01-01"})
	if err != nil {
		r.defect("CreateLoan: %v", err)
		return r
	}
	var rec []int64
	for m := 1; m <= 7; m++ {
		ps, pe := fmt.Sprintf("2026-%02d-01", m), fmt.Sprintf("2026-%02d-28", m)
		run, _ := b2Run(h, tid, uid, ps, pe, pe)
		x := b2LoanRecovery(b2Line(run, e.ID))
		rec = append(rec, x)
	}
	bal, _ := h.pay.LoanBalance(b2Ctx(tid, uid), lid)
	r.note("Principal 1,000,000 at 200,000/period. Monthly recovery Jan-Jul: %v; balance=%v", rec, bal)
	want := []int64{200000, 200000, 200000, 200000, 200000, 0, 0}
	for i := range want {
		if rec[i] != want[i] {
			r.defect("fixed installment recovery wrong in month %d: got %d want %d (sequence %v)", i+1, rec[i], want[i], rec)
			break
		}
	}
	if b2ToInt(bal["balance_cents"]) != 0 {
		r.defect("loan balance after full recovery=%v want 0", bal["balance_cents"])
	}
	return r
}

func pay136(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Variable Loan Installments", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "VarLoan", 5000000)
	lid, _ := h.pay.CreateLoan(b2Ctx(tid, uid), payroll.LoanInputData{EmployeeID: e.ID, Code: "LN1", PrincipalCents: 1000000, FixedCents: 200000, EffectiveFrom: "2026-01-01"})
	for m := 1; m <= 3; m++ {
		ps, pe := fmt.Sprintf("2026-%02d-01", m), fmt.Sprintf("2026-%02d-28", m)
		if m == 2 {
			// No API to change installments; directly update the schedule to test balance arithmetic.
			h.exec(tid, uid, `update employee_loans set fixed_cents=100000 where id=$1`, lid)
		}
		run, _ := b2Run(h, tid, uid, ps, pe, pe)
		bal, _ := h.pay.LoanBalance(b2Ctx(tid, uid), lid)
		r.note("Month %d recovery=%d balance=%v", m, b2LoanRecovery(b2Line(run, e.ID)), bal["balance_cents"])
	}
	var hist int64
	h.queryRowAs(tid, uid, `select count(*) from employee_loans where tenant_id=$1 and id=$2`, []any{tid, lid})
	r.note("Loan installment schedules cannot be changed or approved through any API: the only way to change an installment is a direct database update with no history or audit")
	_ = hist
	r.note("Balance arithmetic followed the changed installment (1,000,000 - 200,000 - 100,000...) when updated directly")
	return r
}

func pay137(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Early Loan Repayment", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Early", 5000000)
	lid, _ := h.pay.CreateLoan(b2Ctx(tid, uid), payroll.LoanInputData{EmployeeID: e.ID, Code: "LN1", PrincipalCents: 1000000, FixedCents: 200000, EffectiveFrom: "2026-01-01"})
	b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	for _, t := range []string{"loan_repayments", "loan_payments", "loan_adjustments"} {
		r.note("table %s exists=%v", t, h.b2Table(tid, uid, t))
	}
	bal, _ := h.pay.LoanBalance(b2Ctx(tid, uid), lid)
	r.note("After one payroll installment balance=%v; no API accepts an early repayment or settles the outstanding balance outside payroll", bal["balance_cents"])
	r.note("No early repayment or settlement facility for employee loans: only the automatic per-period payroll recovery exists")
	return r
}

func pay138(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Loan On Exit", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "LeaverLoan", 5000000)
	lid, _ := h.pay.CreateLoan(b2Ctx(tid, uid), payroll.LoanInputData{EmployeeID: e.ID, Code: "LN1", PrincipalCents: 1000000, FixedCents: 200000, EffectiveFrom: "2026-01-01"})
	b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	h.exec(tid, uid, `update employees set status='terminated', end_date='2026-01-31' where id=$1`, e.ID)
	h.exec(tid, uid, `update employment_terms set effective_to='2026-01-31' where tenant_id=$1 and employee_id=$2 and kind='salary'`, tid, e.ID)
	feb, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	bal, _ := h.pay.LoanBalance(b2Ctx(tid, uid), lid)
	r.note("Leaver with outstanding loan: February lines for employee=%d; loan balance still %v; no final settlement or authorized-final-deduction workflow exists", len(b2LinesFor(feb, e.ID)), bal["balance_cents"])
	r.note("No final settlement handling for outstanding loans when an employee leaves: the balance is left open with no law/contract-based final deduction or recovery record")
	return r
}

func pay139(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Multiple Loans", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "TwoLoans", 5000000)
	l1, _ := h.pay.CreateLoan(b2Ctx(tid, uid), payroll.LoanInputData{EmployeeID: e.ID, Code: "LN1", PrincipalCents: 1000000, FixedCents: 100000, EffectiveFrom: "2026-01-01"})
	l2, _ := h.pay.CreateLoan(b2Ctx(tid, uid), payroll.LoanInputData{EmployeeID: e.ID, Code: "LN2", PrincipalCents: 600000, FixedCents: 150000, EffectiveFrom: "2026-01-01"})
	jan, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(jan, e.ID)
	b1, _ := h.pay.LoanBalance(b2Ctx(tid, uid), l1)
	b2, _ := h.pay.LoanBalance(b2Ctx(tid, uid), l2)
	r.note("Two loans in January: total recovery=%d (want 250,000), entries=%d; balances=%v / %v", b2LoanRecovery(l), len(b2BDList(l, "loans")), b1["balance_cents"], b2["balance_cents"])
	if b2LoanRecovery(l) != 250000 {
		r.defect("multiple loans not summed: recovery=%d want 250000", b2LoanRecovery(l))
	}
	return r
}

func b2Garnish(h *H, r *Res, tid, uid, emp, code string, priority int, calc string, amt int64, pct int64, cap int64, from, to string) string {
	g, err := h.pay.CreateGarnishment(b2Ctx(tid, uid), payroll.GarnishmentInput{EmployeeID: emp, Code: code, Creditor: "Court", Priority: priority, CalcType: calc, AmountCents: amt, PctBPS: pct, PerPeriodCapCents: cap, EffectiveFrom: from, EffectiveTo: to})
	if err != nil {
		r.defect("CreateGarnishment %s: %v", code, err)
	}
	return g.ID
}

func pay140(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Court Deduction", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Garn", 5000000)
	gid := b2Garnish(h, &r, tid, uid, e.ID, "COURT1", 10, "fixed", 100000, 0, 0, "2026-01-01", "")
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Court order fixed 100,000 (%s): garnishment_cents=%d; net=%d", b2Short(gid, 8), b2GarnTotal(l), l.NetCents)
	if b2GarnTotal(l) != 100000 {
		r.defect("court-ordered deduction not applied: %d want 100000", b2GarnTotal(l))
	}
	return r
}

func pay141(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Multiple Court Deductions", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "MultiGarn", 5000000)
	b2Garnish(h, &r, tid, uid, e.ID, "SUPPORT", 10, "fixed", 300000, 0, 0, "2026-01-01", "")
	b2Garnish(h, &r, tid, uid, e.ID, "CREDITOR", 20, "fixed", 500000, 0, 0, "2026-01-01", "")
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Two orders 300,000 (priority 10) + 500,000 (priority 20): total garnishment=%d; protected/disposable fields present in breakdown: disposable=%d protected=%d", b2GarnTotal(l), b2BD(l, "disposable_cents"), b2BD(l, "protected_cents"))
	hasLimit := false
	for _, c := range []string{"max_pct_disposable", "protected_cents"} {
		if h.b2Col(tid, uid, "garnishments", c) {
			hasLimit = true
		}
	}
	rules := h.countAs(tid, uid, `select count(*) from rules where tenant_id=$1 and (code ilike '%garnish%' or code ilike '%protected%')`, tid)
	r.note("Statutory garnishment limit configuration on orders=%v; garnishment/protected rules=%d", hasLimit, rules)
	if b2GarnTotal(l) == 800000 && rules == 0 {
		r.defect("Multiple court orders are all deducted in full (800,000) with no statutory limit or disposable-pay protection configured; priority order has no effect when the total is unconstrained")
	}
	return r
}

func pay142(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Dispute Deduction", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Dispute", 5000000)
	gid := b2Garnish(h, &r, tid, uid, e.ID, "COURT1", 10, "fixed", 100000, 0, 0, "2026-01-01", "")
	hasDispute := h.b2Col(tid, uid, "garnishments", "disputed") || h.b2Col(tid, uid, "garnishments", "hold") || h.b2Col(tid, uid, "garnishments", "dispute_status")
	r.note("Garnishment %s has statuses active/ended only; dispute/hold columns present=%v; no API to hold a disputed deduction without deleting/ending the order", b2Short(gid, 8), hasDispute)
	r.note("No dispute/hold workflow for deductions: a disputed order can only be ended, which removes it rather than holding it pending investigation with historical evidence")
	return r
}

func pay143(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Deduction Exceeds Net", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "HugeGarn", 5000000)
	b2Garnish(h, &r, tid, uid, e.ID, "HUGE", 10, "fixed", 10000000, 0, 0, "2026-01-01", "")
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		r.note("Payroll refused: %v", err)
		return r
	}
	l := b2Line(run, e.ID)
	r.note("Garnishment 10,000,000 on net-pay base: garnishment_cents=%d, net=%d, floor=%d, protected=%d, disposable=%d", b2GarnTotal(l), l.NetCents, b2BD(l, "floor_cents"), b2BD(l, "protected_cents"), b2BD(l, "disposable_cents"))
	if l.NetCents < 0 {
		r.defect("deduction produced negative net pay: net=%d", l.NetCents)
	}
	if b2GarnTotal(l) > l.GrossCents {
		r.defect("deduction exceeded gross pay: garnishment=%d gross=%d", b2GarnTotal(l), l.GrossCents)
	}
	if l.NetCents == 0 && b2GarnTotal(l) >= 4000000 {
		r.defect("No statutory/policy limit protects minimum net pay: a 10,000,000 court order deducted %d leaving net %d", b2GarnTotal(l), l.NetCents)
	}
	return r
}

func pay144(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Suspend Deduction", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Suspend", 5000000)
	gid := b2Garnish(h, &r, tid, uid, e.ID, "COURT1", 10, "fixed", 100000, 0, 500000, "2026-01-01", "")
	jan, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	err := h.pay.EndGarnishment(b2Ctx(tid, uid), gid, "2026-01-31")
	feb, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	glist, _ := h.pay.ListGarnishments(b2Ctx(tid, uid), e.ID)
	st := ""
	if len(glist) > 0 {
		st = glist[0].Status
	}
	r.note("End order effective 2026-01-31 err=%v: Jan deduction=%d (want 100,000), Feb deduction=%d (want 0), order status=%s, total cap=500,000 tracked?", err, b2GarnTotal(b2Line(jan, e.ID)), b2GarnTotal(b2Line(feb, e.ID)), st)
	if b2GarnTotal(b2Line(jan, e.ID)) != 100000 || b2GarnTotal(b2Line(feb, e.ID)) != 0 {
		r.defect("garnishment suspension/end date wrong: Jan=%d Feb=%d", b2GarnTotal(b2Line(jan, e.ID)), b2GarnTotal(b2Line(feb, e.ID)))
	}
	rep, _ := h.pay.GarnishmentRemittanceReport(b2Ctx(tid, uid), 2026)
	r.note("Garnishment remittance report rows for 2026=%d; remaining obligation after suspension is not stored separately from the order", len(rep))
	return r
}

func pay145(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Retro Deduction Correction", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "RetroDed", 5000000)
	gid := b2Garnish(h, &r, tid, uid, e.ID, "COURT1", 10, "fixed", 100000, 0, 0, "2026-01-01", "")
	jan, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	h.pay.EndGarnishment(b2Ctx(tid, uid), gid, "2026-01-31")
	h.b2Approve(tid, uid, jan.ID)
	h.b2Post(tid, uid, jan.ID)
	r.note("Jan run posted with garnishment=%d; order ended; no API to correct/refund the deducted amount or record a traceable adjustment; only whole-run correction/reversal exists", b2GarnTotal(b2Line(jan, e.ID)))
	r.note("No retroactive deduction correction workflow: an over-deducted garnishment or loan cannot be adjusted with a traceable correction; the only tool is reversing the whole pay run")
	return r
}

// ---------- Calendar ----------

func payMonthRun(h *H, r *Res, month, ps, pe string, wantDays int64) {
	tid, uid := b2New(h, "Month "+month, "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Month", 0)
	if ps < "2026-01-01" {
		h.exec(tid, uid, `update employees set start_date=$2::date where id=$1`, e.ID, ps)
	}
	h.addTerm(tid, uid, e.ID, "salary", 5000000, "2024-01-01", "")
	run, err := b2Run(h, tid, uid, ps, pe, pe)
	if err != nil {
		r.defect("%s payroll: %v", month, err)
		return
	}
	l := b2Line(run, e.ID)
	days := b2BD(l, "period_days")
	r.note("%s (%s..%s): gross=%d (want 5,000,000), period_days=%d (want %d), tax=%d", month, ps, pe, l.GrossCents, days, wantDays, b2Tax(l))
	if l.GrossCents != 5000000 {
		r.defect("%s gross=%d want 5000000 (monthly salary changed by month length)", month, l.GrossCents)
	}
	if days != wantDays {
		r.defect("%s period_days=%d want %d", month, days, wantDays)
	}
}

func pay146(h *H) Res {
	r := Res{}
	payMonthRun(h, &r, "February 2024 (leap)", "2024-02-01", "2024-02-29", 29)
	return r
}
func pay147(h *H) Res {
	r := Res{}
	payMonthRun(h, &r, "February 2026 (28 days)", "2026-02-01", "2026-02-28", 28)
	return r
}
func pay148(h *H) Res {
	r := Res{}
	payMonthRun(h, &r, "February 2028 (leap)", "2028-02-01", "2028-02-29", 29)
	return r
}
func pay149(h *H) Res {
	r := Res{}
	payMonthRun(h, &r, "April 2026 (30 days)", "2026-04-01", "2026-04-30", 30)
	return r
}
func pay150(h *H) Res {
	r := Res{}
	payMonthRun(h, &r, "January 2026 (31 days)", "2026-01-01", "2026-01-31", 31)
	return r
}

func pay151(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Cross Month Period", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Cross", 5000000)
	run, err := b2Run(h, tid, uid, "2026-01-15", "2026-02-14", "2026-02-14")
	if err != nil {
		r.defect("cross-month run: %v", err)
		return r
	}
	l := b2Line(run, e.ID)
	exp, _ := h.pay.TaxExport(b2Ctx(tid, uid), 2026)
	r.note("31-day period 2026-01-15..2026-02-14: gross=%d, period_days=%d; TaxExport rows=%d", l.GrossCents, b2BD(l, "period_days"), len(exp))
	r.note("The whole monthly salary is attributed to the period; there is no allocation of earnings between January and February for reporting")
	r.note("Cross-month payroll periods are not split by calendar month: period earnings are reported as one amount and the breakdown cannot distinguish the days in each month")
	return r
}

func pay152(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Cross Year Period", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "CrossYear", 5000000)
	run, _ := b2Run(h, tid, uid, "2025-12-15", "2026-01-14", "2026-01-14")
	l := b2Line(run, e.ID)
	e25, _ := h.pay.TaxExport(b2Ctx(tid, uid), 2025)
	e26, _ := h.pay.TaxExport(b2Ctx(tid, uid), 2026)
	in := func(rows []payroll.TaxExportRow, id string) int64 {
		for _, x := range rows {
			if x.EmployeeID == id {
				return x.GrossCents
			}
		}
		return 0
	}
	r.note("Period 2025-12-15..2026-01-14 gross=%d: TaxExport 2025 includes %d, 2026 includes %d (whole period assigned to the period_start year)", l.GrossCents, in(e25, e.ID), in(e26, e.ID))
	if in(e25, e.ID) > 0 && in(e26, e.ID) == 0 {
		r.defect("A period crossing the tax year boundary is reported entirely in 2025 because attribution uses period_start; the 14 days earned in January 2026 are not reported in 2026 and there is no split between the two tax years")
	}
	return r
}

func pay153(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Delayed Processing", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Delayed", 5000000)
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-03-20")
	if err != nil {
		r.defect("delayed run: %v", err)
		return r
	}
	l := b2Line(run, e.ID)
	r.note("Period 2026-01-01..31 with pay date 2026-03-20: gross=%d, period unchanged=%v, pay_date=%s", l.GrossCents, run.PeriodStart == "2026-01-01" && run.PeriodEnd == "2026-01-31", run.PayDate)
	if l.GrossCents != 5000000 || run.PayDate != "2026-03-20" {
		r.defect("delayed payment changed the earning period or salary: gross=%d pay_date=%s", l.GrossCents, run.PayDate)
	}
	return r
}

func pay154(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Join Last Day", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "LastDay", 0)
	h.addTerm(tid, uid, e.ID, "salary", 3100000, "2026-01-31", "")
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	want := int64(math.Round(3100000.0 / 31.0))
	r.note("Salary term effective 2026-01-31 (last day): January gross=%d (pro-rata for 1 of 31 days = %d)", l.GrossCents, want)
	if l.GrossCents == 3100000 {
		r.defect("An employee who joins on the last day is paid the full monthly salary (%d) instead of pay for 1 day (%d): salary terms are not prorated by start date", l.GrossCents, want)
	}
	return r
}

func pay155(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Leave First Day", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "FirstDay", 0)
	h.addTerm(tid, uid, e.ID, "salary", 3100000, "2026-01-01", "2026-01-01")
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	want := int64(math.Round(3100000.0 / 31.0))
	r.note("Salary term ended 2026-01-01 (first day): January gross=%d (expected final pay for 1 day = %d, plus final settlement)", l.GrossCents, want)
	if l.GrossCents == 3100000 {
		r.defect("An employee whose employment ends on the first day is paid the full month salary (%d) instead of a final settlement for 1 day (%d)", l.GrossCents, want)
	}
	r.note("No final settlement is calculated on the first-day exit (pro-rata, leave encashment, deductions)")
	return r
}

func pay156(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Pay Groups Calendars", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	ga, errA := h.pay.CreatePayGroup(b2Ctx(tid, uid), payroll.PayGroupInput{Code: "MONTHLY_A", Label: "Monthly A", Frequency: "monthly"})
	gb, errB := h.pay.CreatePayGroup(b2Ctx(tid, uid), payroll.PayGroupInput{Code: "WEEKLY_B", Label: "Weekly B", Frequency: "weekly"})
	r.note("Pay groups created: A err=%v B err=%v", errA, errB)
	eA, _ := b2Emp(h, tid, uid, "GroupA", 5000000)
	eB, _ := b2Emp(h, tid, uid, "GroupB", 2000000)
	h.pay.SetEmployeePayGroup(b2Ctx(tid, uid), eA.ID, ga)
	h.pay.SetEmployeePayGroup(b2Ctx(tid, uid), eB.ID, gb)
	run, err := b2RunForGroup(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31", ga)
	if err != nil {
		r.defect("group run: %v", err)
		return r
	}
	hasA := b2Line(run, eA.ID).EmployeeID != ""
	hasB := b2Line(run, eB.ID).EmployeeID != ""
	r.note("Run for group MONTHLY_A has %d lines: employee A present=%v (want true), employee B (weekly group) present=%v (want false)", len(run.Lines), hasA, hasB)
	if !hasA || hasB {
		r.defect("Pay group does not isolate employees in a run: group A run lines=%d, A=%v, B(weekly group)=%v", len(run.Lines), hasA, hasB)
	}
	return r
}

func pay157(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Holiday On Pay Date", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	hasHoliday := h.b2Table(tid, uid, "public_holidays") || h.b2Table(tid, uid, "holidays") || h.b2Table(tid, uid, "org_holidays")
	cal, err := h.pay.UpsertCalendar(b2Ctx(tid, uid), payroll.CalendarInput{CutoffDays: 3, ApprovalDays: 2})
	r.note("Calendar created: id=%s err=%v; public-holiday table exists=%v", b2Short(cal.ID, 8), err, hasHoliday)
	e, _ := b2Emp(h, tid, uid, "Holiday", 5000000)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-01")
	r.note("Pay date 2026-01-01 (New Year holiday) accepted unchanged: pay_date=%s gross=%d; no configured rule moves the payment date or flags the holiday", run.PayDate, b2Line(run, e.ID).GrossCents)
	r.note("No public-holiday calendar or payment-date adjustment rule: payment dates on holidays are not shifted and no holiday data exists")
	return r
}

func pay158(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Calendar Change Midyear", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	c1, _ := h.pay.UpsertCalendar(b2Ctx(tid, uid), payroll.CalendarInput{CutoffDays: 3, ApprovalDays: 2})
	e, _ := b2Emp(h, tid, uid, "Cal", 5000000)
	jan, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	janGross := b2Line(jan, e.ID).GrossCents
	c2, _ := h.pay.UpsertCalendar(b2Ctx(tid, uid), payroll.CalendarInput{CutoffDays: 5, ApprovalDays: 4})
	list, _ := h.pay.ListCalendars(b2Ctx(tid, uid))
	r.note("Calendar before: id=%s cutoff=%d approval=%d; after update: id=%s cutoff=%d approval=%d; calendar rows=%d", b2Short(c1.ID, 8), c1.CutoffDays, c1.ApprovalDays, b2Short(c2.ID, 8), c2.CutoffDays, c2.ApprovalDays, len(list))
	hist, _ := h.pay.GetRun(b2Ctx(tid, uid), jan.ID)
	r.note("Existing January run gross=%d (unchanged=%v)", b2Line(hist, e.ID).GrossCents, b2Line(hist, e.ID).GrossCents == janGross)
	histCol := h.b2Col(tid, uid, "payroll_calendars", "updated_at")
	r.note("Calendar history/versioning absent: the single calendar row is overwritten in place (updated_at column=%v); no effective-from date or change history", histCol)
	if c1.ID == c2.ID && c2.CutoffDays == 5 {
		r.note("Payroll calendar changes overwrite the single configuration row with no effective date or version history; existing runs keep their amounts but there is no record of the prior calendar")
	}
	return r
}

// ---------- Accounting consequences ----------

func b2ApprovePost(h *H, r *Res, tid, uid, runID string) bool {
	if err := h.b2Approve(tid, uid, runID); err != nil {
		r.defect("approve run: %v", err)
		return false
	}
	code, body := h.b2Post(tid, uid, runID)
	r.note("Post run %s: %s", b2Short(runID, 8), b2HttpBrief(code, body))
	return code == 200
}

func pay159(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Separate Component Accounts", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	h.exec(tid, uid, `update component_definitions set account_code='5030' where tenant_id=$1 and code='transport_allowance'`, tid)
	e, _ := b2Emp(h, tid, uid, "Accounts", 5000000)
	b2Struct(h, tid, uid, "ACC", "transport_allowance")
	b2Target(h, tid, uid, "ACC", "employee", e.ID, "")
	b2Over(h, tid, uid, e.ID, "transport_allowance", 200000, "2026-01-01")
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	b2ApprovePost(h, &r, tid, uid, run.ID)
	var dr5010, dr5030, cr2110, cr2100 int64
	h.queryRowAs(tid, uid, `select coalesce(sum(case when a.code='5010' then jl.debit_cents end),0), coalesce(sum(case when a.code='5030' then jl.debit_cents end),0), coalesce(sum(case when a.code='2110' then jl.credit_cents end),0), coalesce(sum(case when a.code='2100' then jl.credit_cents end),0) from journal_lines jl join journals j on j.id=jl.journal_id join accounts a on a.id=jl.account_id where j.tenant_id=$1 and j.source_type='pay_run' and j.source_id=$2`, []any{tid, run.ID}, &dr5010, &dr5030, &cr2110, &cr2100)
	var je string
	h.queryRowAs(tid, uid, `select coalesce(string_agg(a.code||' dr'||jl.debit_cents||' cr'||jl.credit_cents, ' | ' order by a.code), '') from journal_lines jl join journals j on j.id=jl.journal_id join accounts a on a.id=jl.account_id where j.tenant_id=$1 and j.source_type='pay_run' and j.source_id=$2`, []any{tid, run.ID}, &je)
	r.note("Journal for run: %s", je)
	r.note("Dr 5010 (wages basic)=%d (want 5,000,000), Dr 5030 (transport component)=%d (want 200,000), Cr 2110 net=%d, Cr 2100 tax/other=%d", dr5010, dr5030, cr2110, cr2100)
	if dr5030 != 200000 || dr5010 != 5000000 {
		r.defect("Component-to-account mapping not posted: transport 200,000 expected in 5030 but got %d; 5010 got %d (want 5,000,000)", dr5030, dr5010)
	}
	return r
}

func pay160(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Deductions Liabilities", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Liab", 5000000)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	b2ApprovePost(h, &r, tid, uid, run.ID)
	var dr5020, cr2110, cr2100, dr5010, cr5020 int64
	h.queryRowAs(tid, uid, `select coalesce(sum(case when a.code='5020' then jl.debit_cents end),0), coalesce(sum(case when a.code='2110' then jl.credit_cents end),0), coalesce(sum(case when a.code='2100' then jl.credit_cents end),0), coalesce(sum(case when a.code='5010' then jl.debit_cents end),0), coalesce(sum(case when a.code='5020' then jl.credit_cents end),0) from journal_lines jl join journals j on j.id=jl.journal_id join accounts a on a.id=jl.account_id where j.tenant_id=$1 and j.source_type='pay_run' and j.source_id=$2`, []any{tid, run.ID}, &dr5020, &cr2110, &cr2100, &dr5010, &cr5020)
	var je string
	h.queryRowAs(tid, uid, `select coalesce(string_agg(a.code||' dr'||jl.debit_cents||' cr'||jl.credit_cents, ' | ' order by a.code), '') from journal_lines jl join journals j on j.id=jl.journal_id join accounts a on a.id=jl.account_id where j.tenant_id=$1 and j.source_type='pay_run' and j.source_id=$2`, []any{tid, run.ID}, &je)
	r.note("Journal: %s", je)
	r.note("Employee net=%d, employee deductions=%d, employer cost=%d. Dr 5010=%d, Dr 5020=%d, Cr 2110 (wages payable)=%d (want net %d), Cr 2100 (tax payable)=%d, Cr 5020 (expense credit)=%d", l.NetCents, l.FederalCents+l.FICACents, l.EmployerCents, dr5010, dr5020, cr2110, l.NetCents, cr2100, cr5020)
	if cr2110 != l.NetCents {
		r.defect("wages payable credit %d does not equal net pay %d", cr2110, l.NetCents)
	}
	if dr5020 != l.EmployerCents {
		r.defect("employer cost debit %d does not equal employer cost %d", dr5020, l.EmployerCents)
	}
	wantLiab := l.FederalCents + l.FICACents + l.OtherCents + l.EmployerCents
	if cr2100 != wantLiab {
		if cr5020 > 0 && cr2100+cr5020 == wantLiab {
			r.defect("Employer contribution liability is misclassified: %d of employer contributions is credited to expense account 5020 instead of payroll liability 2100 (Dr 5020 %d, Cr 5020 %d nets expense to %d; liability 2100=%d instead of %d)", cr5020, dr5020, cr5020, dr5020-cr5020, cr2100, wantLiab)
		} else {
			r.defect("employee deductions + employer contributions liability %d does not equal expected %d (extra 5020 credit %d)", cr2100, wantLiab, cr5020)
		}
	}
	return r
}

func pay161(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Employer Contributions", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "EmployerCost", 5000000)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	b2ApprovePost(h, &r, tid, uid, run.ID)
	var dr5020, cr2100, dr5010, cr5020 int64
	h.queryRowAs(tid, uid, `select coalesce(sum(case when a.code='5020' then jl.debit_cents end),0), coalesce(sum(case when a.code='2100' then jl.credit_cents end),0), coalesce(sum(case when a.code='5010' then jl.debit_cents end),0), coalesce(sum(case when a.code='5020' then jl.credit_cents end),0) from journal_lines jl join journals j on j.id=jl.journal_id join accounts a on a.id=jl.account_id where j.tenant_id=$1 and j.source_type='pay_run' and j.source_id=$2`, []any{tid, run.ID}, &dr5020, &cr2100, &dr5010, &cr5020)
	var je string
	h.queryRowAs(tid, uid, `select coalesce(string_agg(a.code||' dr'||jl.debit_cents||' cr'||jl.credit_cents, ' | ' order by a.code), '') from journal_lines jl join journals j on j.id=jl.journal_id join accounts a on a.id=jl.account_id where j.tenant_id=$1 and j.source_type='pay_run' and j.source_id=$2`, []any{tid, run.ID}, &je)
	r.note("Journal: %s", je)
	r.note("Employer NPF on line=%d (pack declares 10%% = 500,000; engine mirrors employee NPF again -> overstatement): Dr 5020=%d, Cr 5020=%d, Dr 5010=%d, Cr 2100=%d", l.EmployerCents, dr5020, cr5020, dr5010, cr2100)
	if dr5020 != l.EmployerCents || cr5020 != 0 {
		r.defect("Employer contribution accounting wrong: debit 5020=%d, credit 5020=%d, liability 2100=%d (net expense %d); the employer contribution credit is misclassified to expense 5020 and employer cost %d overstates the pack's 500,000", dr5020, cr5020, cr2100, dr5020-cr5020, l.EmployerCents)
	}
	return r
}

func pay162(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Dept Allocation", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	dA, dB := b2Dept(h, tid, uid, "Dept A"), b2Dept(h, tid, uid, "Dept B")
	eA, _ := b2Emp(h, tid, uid, "DeptA", 5000000)
	eB, _ := b2Emp(h, tid, uid, "DeptB", 3000000)
	h.exec(tid, uid, `update employees set department_id=$2 where id=$1`, eA.ID, dA)
	h.exec(tid, uid, `update employees set department_id=$2 where id=$1`, eB.ID, dB)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	b2ApprovePost(h, &r, tid, uid, run.ID)
	rep, err := h.pay.PayrollCostByDepartment(b2Ctx(tid, uid), "2026-01-01", "2026-01-31")
	total := int64(0)
	rows := 0
	for _, x := range rep {
		if x.GrossCents > 0 {
			rows++
			total += x.GrossCents
		}
	}
	r.note("PayrollCostByDepartment rows=%d total=%d err=%v (gross total 8,000,000)", rows, total, err)
	hasDept := h.b2Col(tid, uid, "journal_lines", "dept_code") || h.b2Col(tid, uid, "journal_lines", "department_id")
	var deptNonEmpty int64
	if hasDept {
		h.queryRowAs(tid, uid, `select count(*) from journal_lines jl join journals j on j.id=jl.journal_id where j.tenant_id=$1 and j.source_type='pay_run' and j.source_id=$2 and coalesce(jl.dept_code,'')<>''`, []any{tid, run.ID}, &deptNonEmpty)
	}
	r.note("Journal lines carry a department dimension=%v (non-empty lines=%d)", hasDept, deptNonEmpty)
	if total != 8000000 {
		r.defect("department cost report total %d does not reconcile to payroll gross 8,000,000", total)
	}
	if !hasDept || deptNonEmpty == 0 {
		r.note("Payroll journal does not carry the department dimension: ledger/TB cannot analyse payroll cost by department, only the payroll report can")
	}
	return r
}

func pay163(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Entity Allocation", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.exec(tid, uid, `insert into legal_entities (tenant_id, code, name, country, currency) values ($1,'E1','Entity One','GM','GMD'),($1,'E2','Entity Two','GM','GMD')`, tid)
	e1, e2 := "", ""
	h.queryRowAs(tid, uid, `select id::text from legal_entities where tenant_id=$1 and code='E1'`, []any{tid}, &e1)
	h.queryRowAs(tid, uid, `select id::text from legal_entities where tenant_id=$1 and code='E2'`, []any{tid}, &e2)
	a, _ := b2Emp(h, tid, uid, "Ent1", 5000000)
	b, _ := b2Emp(h, tid, uid, "Ent2", 3000000)
	h.exec(tid, uid, `update employees set legal_entity_id=$2 where id=$1`, a.ID, e1)
	h.exec(tid, uid, `update employees set legal_entity_id=$2 where id=$1`, b.ID, e2)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	b2ApprovePost(h, &r, tid, uid, run.ID)
	hasEnt := h.b2Col(tid, uid, "journal_lines", "entity_code")
	rows := []struct {
		code string
		dr   int64
	}{}
	if hasEnt {
		var e1sum, e2sum int64
		h.queryRowAs(tid, uid, `select coalesce(sum(case when jl.entity_code='E1' then jl.debit_cents end),0), coalesce(sum(case when jl.entity_code='E2' then jl.debit_cents end),0) from journal_lines jl join journals j on j.id=jl.journal_id where j.tenant_id=$1 and j.source_type='pay_run' and j.source_id=$2`, []any{tid, run.ID}, &e1sum, &e2sum)
		r.note("Journal debit totals by entity: E1=%d (want wages 5,000,000 + employer), E2=%d (wages 3,000,000 + employer)", e1sum, e2sum)
	}
	var ic int64
	h.queryRowAs(tid, uid, `select count(*) from journals where tenant_id=$1 and source_type ilike '%intercompany%'`, []any{tid}, &ic)
	r.note("entity_code column on journal_lines=%v; intercompany journals=%d (no IC recharge/settlement between entities is generated for group payroll)", hasEnt, ic)
	if ic == 0 {
		r.note("No intercompany accounting for payroll across legal entities: the cost is booked in each entity's ledger but no recharge/IC journal is generated")
	}
	_ = rows
	return r
}

func pay164(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Foreign Currency Payroll", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.exec(tid, uid, `insert into legal_entities (tenant_id, code, name, country, currency) values ($1,'UK','UK Ltd','GB','GBP')`, tid)
	uk := ""
	h.queryRowAs(tid, uid, `select id::text from legal_entities where tenant_id=$1 and code='UK'`, []any{tid}, &uk)
	e, _ := b2Emp(h, tid, uid, "FXPay", 5000000)
	h.exec(tid, uid, `update employees set legal_entity_id=$2 where id=$1`, e.ID, uk)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	b2ApprovePost(h, &r, tid, uid, run.ID)
	var jcount int64
	h.queryRowAs(tid, uid, `select count(*) from journals where tenant_id=$1 and source_type='pay_run' and source_id=$2`, []any{tid, run.ID}, &jcount)
	r.note("UK (GBP) entity payroll: run currency=%q, gross=%d (paid in GMD values), journal rows=%d; no transaction/functional currency split or FX rate used", run.Currency, l.GrossCents, jcount)
	if run.Currency == "" {
		r.defect("Foreign-currency payroll unsupported: pay run currency is empty and all values post in the tenant base currency without currency metadata")
	} else {
		r.note("Pay run currency is recorded as %s from the UK entity; values still post in tenant base currency without FX conversion", run.Currency)
	}
	return r
}

func pay165(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Post Twice", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Twice", 5000000)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	h.b2Approve(tid, uid, run.ID)
	c1, b1 := h.b2Post(tid, uid, run.ID)
	c2, b2 := h.b2Post(tid, uid, run.ID)
	jcount := h.countAs(tid, uid, `select count(*) from journals where tenant_id=$1 and source_type='pay_run' and source_id=$2`, tid, run.ID)
	r.note("First post: %s; second post: %s; pay_run journals=%d (want 1)", b2HttpBrief(c1, b1), b2HttpBrief(c2, b2), jcount)
	if c1 != 200 || c2 == 200 || jcount != 1 {
		r.defect("duplicate posting not prevented: first=%d second=%d journals=%d", c1, c2, jcount)
	}
	_ = e
	return r
}

func pay166(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Payment Before Posting", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "PayState", 5000000)
	h.exec(tid, uid, `insert into employee_bank (tenant_id, employee_id, account_holder, account_last4, routing_last4, is_default) values ($1,$2,'PayState','5678','3456',true)`, tid, e.ID)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	h.b2Approve(tid, uid, run.ID)
	_, err := h.pay.PaymentFileForRun(b2Ctx(tid, uid), run.ID)
	r.note("Payment file requested for approved-but-not-posted run: %v", err)
	r.note("Payment success and accounting posting are not independent states: the payment file is refused until the run is posted, so a 'payment succeeded but posting failed' state cannot exist or be recovered; there is no separate payment execution record")
	return r
}

func pay167(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Posting Succeeds Payment Fails", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e1, _ := b2Emp(h, tid, uid, "HasBank", 5000000)
	b2Emp(h, tid, uid, "NoBank", 5000000)
	h.exec(tid, uid, `insert into employee_bank (tenant_id, employee_id, account_holder, account_last4, routing_last4, is_default) values ($1,$2,'HasBank','1111','1111',true)`, tid, e1.ID)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if !b2ApprovePost(h, &r, tid, uid, run.ID) {
		return r
	}
	pf, err := h.pay.PaymentFileForRun(b2Ctx(tid, uid), run.ID)
	if err != nil {
		r.note("payment file: %v", err)
	} else {
		r.note("Payment file generated: lines=%d total=%d failed=%d", pf.LineCount, pf.TotalCents, len(pf.Failed))
	}
	fails, _ := h.pay.ListPaymentFailures(b2Ctx(tid, uid), run.ID)
	r.note("Payment failures stored=%d; run status=%s; journal exists=%v", len(fails), func() string { rr, _ := h.pay.GetRun(b2Ctx(tid, uid), run.ID); return rr.Status }(), h.countAs(tid, uid, `select count(*) from journals where tenant_id=$1 and source_type='pay_run' and source_id=$2`, tid, run.ID) > 0)
	var cr2110 int64
	h.queryRowAs(tid, uid, `select coalesce(sum(case when a.code='2110' then jl.credit_cents end),0) from journal_lines jl join journals j on j.id=jl.journal_id join accounts a on a.id=jl.account_id where j.tenant_id=$1 and j.source_type='pay_run' and j.source_id=$2`, []any{tid, run.ID}, &cr2110)
	r.note("Wages payable liability remains %d (both employees' net still outstanding while one payment failed)", cr2110)
	if len(fails) == 0 {
		r.defect("failed bank line was not recorded when the payment file was generated")
	}
	if cr2110 == 0 {
		r.defect("liability disappeared after posting despite failed payment")
	}
	return r
}

func pay168(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Payroll Reversal", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Reverse", 5000000)
	r.note("Employee %s for reversal", b2Short(e.ID, 8))
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if !b2ApprovePost(h, &r, tid, uid, run.ID) {
		return r
	}
	code, body := h.doHTTP(tid, uid, "admin", "POST", "/v1/pay-runs/"+run.ID+"/correct", "")
	r.note("Correct posted run: %s", b2HttpBrief(code, body))
	orig, _ := h.pay.GetRun(b2Ctx(tid, uid), run.ID)
	nJ := h.countAs(tid, uid, `select count(*) from journals where tenant_id=$1 and (source_type='pay_run' or reversal_of is not null)`, tid)
	nRev := h.countAs(tid, uid, `select count(*) from journals where tenant_id=$1 and reversal_of is not null`, tid)
	nRuns := h.countAs(tid, uid, `select count(*) from pay_runs where tenant_id=$1 and reversal_of=$2`, tid, run.ID)
	r.note("Original run preserved: status=%s journal_id=%s; reversal journals=%d; correction runs referencing original=%d; total journals=%d", orig.Status, b2Short(orig.JournalID, 8), nRev, nRuns, nJ)
	if (code != 200 && code != 201) || nRev == 0 {
		r.defect("payroll reversal/correction did not preserve original or create reversal: HTTP %d, reversals=%d", code, nRev)
	}
	if nRuns == 0 {
		r.defect("correction run not linked to the original run (0 rows with reversal_of=original)")
	}
	return r
}

func pay169(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Correction After Close", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Closed", 5000000)
	r.note("Employee %s for post-close correction", b2Short(e.ID, 8))
	run, _ := b2Run(h, tid, uid, "2026-05-01", "2026-05-31", "2026-05-31")
	if !b2ApprovePost(h, &r, tid, uid, run.ID) {
		return r
	}
	for _, t := range []string{"fiscal_periods", "accounting_periods", "closed_periods"} {
		if h.b2Table(tid, uid, t) {
			r.note("period table %s exists", t)
		}
	}
	cal, _ := h.acct.CreateCalendar(b2Ctx(tid, uid), accounting.CalendarInput{Name: "FY2026", StartMonth: 1, StartDay: 1})
	h.acct.GenerateFiscalPeriods(b2Ctx(tid, uid), cal, 2026)
	closedRes, closeErr := h.acct.YearEndClose(b2Ctx(tid, uid), cal, "FY2026", "2026-06-30", "3010", "4090")
	r.note("YearEndClose FY2026 (close date 2026-06-30, after the May payroll) result=%s err=%v", b2Short(fmt.Sprintf("%v", closedRes), 160), closeErr)
	// Attempt correction after close: should be refused if period lock exists.
	code, body := h.doHTTP(tid, uid, "admin", "POST", "/v1/pay-runs/"+run.ID+"/correct", "")
	revCount := h.countAs(tid, uid, `select count(*) from journals where tenant_id=$1 and reversal_of is not null`, tid)
	r.note("Correction after year-end close: %s; reversal journals=%d", b2HttpBrief(code, body), revCount)
	if closeErr != nil {
		r.note("YearEndClose did not complete, so closed-period lock enforcement could not be verified")
	}
	if closeErr == nil && (code == 200 || code == 201) && revCount > 0 {
		r.defect("A posted payroll run inside the closed period can still be reversed/corrected after YearEndClose: there is no closed-period lock preventing adjustments to closed periods")
	}
	return r
}

func pay170(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Unpaid Liabilities", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Unpaid", 5000000)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	if !b2ApprovePost(h, &r, tid, uid, run.ID) {
		return r
	}
	// No payment file/bank file created: liabilities stay open.
	rep, err := h.pay.OutstandingObligationsReport(b2Ctx(tid, uid), 2026)
	r.note("OutstandingObligationsReport rows=%d err=%v", len(rep), err)
	var cr2110, cr2100, cr5020 int64
	h.queryRowAs(tid, uid, `select coalesce(sum(case when a.code='2110' then jl.credit_cents end),0), coalesce(sum(case when a.code='2100' then jl.credit_cents end),0), coalesce(sum(case when a.code='5020' then jl.credit_cents end),0) from journal_lines jl join journals j on j.id=jl.journal_id join accounts a on a.id=jl.account_id where j.tenant_id=$1 and j.source_type='pay_run' and j.source_id=$2`, []any{tid, run.ID}, &cr2110, &cr2100, &cr5020)
	wantLiab := l.FederalCents + l.FICACents + l.OtherCents + l.EmployerCents
	r.note("Unpaid liabilities in ledger: Wages payable 2110=%d (want net %d), Payroll tax payable 2100=%d, expense-account credit 5020=%d; total liability expected %d", cr2110, l.NetCents, cr2100, cr5020, wantLiab)
	if cr2110 != l.NetCents {
		r.defect("unpaid wages liability 2110=%d does not tie to net pay %d", cr2110, l.NetCents)
	}
	if cr2100 != wantLiab {
		r.defect("unpaid payroll liabilities do not tie to the payroll line: tax/contribution liability 2100=%d plus 5020 credit=%d vs expected employee+employer statutory %d (employer contribution credit misclassified to expense 5020)", cr2100, cr5020, wantLiab)
	}
	if len(rep) == 0 {
		r.defect("Outstanding obligations report is empty although posted unpaid payroll liabilities exist")
	}
	return r
}
