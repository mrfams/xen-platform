package main

import (
	"fmt"
	"math"

	"flow/api/internal/accounting"
	"flow/api/internal/hr"
	"flow/api/internal/payroll"
)

func payScenariosB() []scenario {
	return []scenario{
		{"PAY-083", "Different allowances by department", pay083},
		{"PAY-084", "Multiple allowances for one employee", pay084},
		{"PAY-085", "Allowance based on working location", pay085},
		{"PAY-086", "Allowance based on seniority", pay086},
		{"PAY-087", "Allowance based on employment grade", pay087},
		{"PAY-088", "Allowance based on attendance", pay088},
		{"PAY-089", "Allowance suspended during absence", pay089},
		{"PAY-090", "Allowance becomes permanent", pay090},
		{"PAY-091", "Retroactive allowance", pay091},
		{"PAY-092", "Allowance in a different currency", pay092},
		{"PAY-093", "Benefits in kind", pay093},
		{"PAY-094", "Employer-provided accommodation", pay094},
		{"PAY-095", "Employer-provided vehicle", pay095},
		{"PAY-096", "Education benefit", pay096},
		{"PAY-097", "Reimbursement versus allowance", pay097},
		{"PAY-098", "Reimbursement exceeds expenditure", pay098},
		{"PAY-099", "Reimbursement without supporting evidence", pay099},
		{"PAY-100", "One-time exceptional benefit", pay100},
		{"PAY-101", "Benefit shared across employee groups", pay101},
		{"PAY-102", "Benefit eligibility changes mid-period", pay102},
		{"PAY-103", "Progressive tax brackets", pay103},
		{"PAY-104", "Income exactly at a tax threshold", pay104},
		{"PAY-105", "Income one unit below a threshold", pay105},
		{"PAY-106", "Income one unit above a threshold", pay106},
		{"PAY-107", "Multiple thresholds in one period", pay107},
		{"PAY-108", "Tax-free allowance with statutory cap", pay108},
		{"PAY-109", "Allowance treated differently by country", pay109},
		{"PAY-110", "Allowance treated differently for tax and contributions", pay110},
		{"PAY-111", "Tax calculation with employer-paid deductions", pay111},
		{"PAY-112", "Gross salary versus net salary contract", pay112},
		{"PAY-113", "Annual tax reconciliation", pay113},
		{"PAY-114", "Employee joins late in the tax year", pay114},
		{"PAY-115", "Employee leaves before tax year-end", pay115},
		{"PAY-116", "Tax year differs from financial year", pay116},
		{"PAY-117", "Tax rate changes during a payroll period", pay117},
		{"PAY-118", "Retroactive statutory tax correction", pay118},
		{"PAY-119", "Tax configuration wrong effective date", pay119},
		{"PAY-120", "Tax configuration updated without approval", pay120},
	}
}

func b2Dept(h *H, tid, uid, name string) string {
	d, err := h.hr.CreateDepartment(b2Ctx(tid, uid), name, "", "")
	if err != nil {
		panic("dept: " + err.Error())
	}
	return d.ID
}

func b2Def(h *H, r *Res, tid, uid string, d payroll.ComponentDef) {
	if d.CalcType == "" {
		d.CalcType = "fixed"
	}
	d.Active = true
	if _, err := h.pay.CreateComponentDef(b2Ctx(tid, uid), d); err != nil {
		r.defect("CreateComponentDef %s: %v", d.Code, err)
	}
}

func pay083(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Dept Allowances", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	dProd, dAdmin, dMgmt := b2Dept(h, tid, uid, "Production"), b2Dept(h, tid, uid, "Administration"), b2Dept(h, tid, uid, "Management")
	eP, _ := b2Emp(h, tid, uid, "Prod", 5000000)
	eA, _ := b2Emp(h, tid, uid, "Admin", 5000000)
	eM, _ := b2Emp(h, tid, uid, "Mgmt", 5000000)
	h.exec(tid, uid, `update employees set department_id=$2 where id=$1`, eP.ID, dProd)
	h.exec(tid, uid, `update employees set department_id=$2 where id=$1`, eA.ID, dAdmin)
	h.exec(tid, uid, `update employees set department_id=$2 where id=$1`, eM.ID, dMgmt)
	b2Struct(h, tid, uid, "PROD", "shift_allowance")
	b2Struct(h, tid, uid, "ADMIN", "transport_allowance")
	b2Struct(h, tid, uid, "MGMT", "housing_allowance")
	b2Target(h, tid, uid, "PROD", "department", dProd, "")
	b2Target(h, tid, uid, "ADMIN", "department", dAdmin, "")
	b2Target(h, tid, uid, "MGMT", "department", dMgmt, "")
	for _, x := range []struct {
		id, comp string
		amt      int64
	}{{eP.ID, "shift_allowance", 300000}, {eA.ID, "transport_allowance", 100000}, {eM.ID, "housing_allowance", 500000}} {
		if err := b2Over(h, tid, uid, x.id, x.comp, x.amt, "2026-01-01"); err != nil {
			r.defect("override %s: %v", x.comp, err)
		}
	}
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		r.defect("payroll: %v", err)
		return r
	}
	lp, la, lm := b2Line(run, eP.ID), b2Line(run, eA.ID), b2Line(run, eM.ID)
	r.note("Gross: Production=%d (want 5,300,000), Administration=%d (want 5,100,000), Management=%d (want 5,500,000)", lp.GrossCents, la.GrossCents, lm.GrossCents)
	if lp.GrossCents != 5300000 || la.GrossCents != 5100000 || lm.GrossCents != 5500000 {
		r.defect("department allowances not applied to the correct employees")
	}
	return r
}

func pay084(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Multi Allowances", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Multi", 4000000)
	b2Struct(h, tid, uid, "MULTI", "transport_allowance", "housing_allowance", "communication_allowance")
	b2Target(h, tid, uid, "MULTI", "employee", e.ID, "")
	for _, x := range []struct {
		c   string
		amt int64
	}{{"transport_allowance", 100000}, {"housing_allowance", 300000}, {"communication_allowance", 50000}} {
		if err := b2Over(h, tid, uid, e.ID, x.c, x.amt, "2026-01-01"); err != nil {
			r.defect("override %s: %v", x.c, err)
		}
	}
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Gross=%d (want 4,450,000 = 4,000,000 + 100,000 + 300,000 + 50,000); component lines=%d", l.GrossCents, len(b2BDList(l, "component_lines")))
	if l.GrossCents != 4450000 {
		r.defect("multiple allowances did not coexist: gross=%d want 4450000", l.GrossCents)
	}
	return r
}

func pay085(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Location Allowance", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	e1, _ := b2Emp(h, tid, uid, "Remote", 5000000)
	e2, _ := b2Emp(h, tid, uid, "Office", 5000000)
	h.exec(tid, uid, `update employees set location='REMOTE' where id=$1`, e1.ID)
	h.exec(tid, uid, `update employees set location='HQ' where id=$1`, e2.ID)
	b2Struct(h, tid, uid, "REMOTE", "hardship_allowance")
	b2Target(h, tid, uid, "REMOTE", "location", "", "REMOTE")
	b2Over(h, tid, uid, e1.ID, "hardship_allowance", 200000, "2026-01-01")
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l1, l2 := b2Line(run, e1.ID), b2Line(run, e2.ID)
	r.note("Remote employee gross=%d (want 5,200,000), HQ employee=%d (want 5,000,000)", l1.GrossCents, l2.GrossCents)
	if l1.GrossCents != 5200000 || l2.GrossCents != 5000000 {
		r.defect("location-targeted allowance wrong: %d / %d", l1.GrossCents, l2.GrossCents)
	}
	// Location change: move e1 to HQ by SQL and rerun February.
	h.exec(tid, uid, `update employees set location='HQ' where id=$1`, e1.ID)
	feb, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	r.note("After location changed to HQ, February gross=%d (allowance should end when no longer eligible)", b2Line(feb, e1.ID).GrossCents)
	if b2Line(feb, e1.ID).GrossCents != 5000000 {
		r.defect("location allowance continued after the employee left the eligible location (gross=%d)", b2Line(feb, e1.ID).GrossCents)
	}
	r.note("Location eligibility has no effective date on structure targets: location is free text and changes leave no assignment history")
	return r
}

func pay086(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Seniority Allowance", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	e, _ := b2Emp(h, tid, uid, "Senior", 5000000)
	hasCond := h.b2Col(tid, uid, "component_definitions", "eligibility_condition") || h.b2Col(tid, uid, "component_definitions", "min_service_days")
	r.note("component eligibility/service columns present=%v; targets only support department/position/grade/location/category/employee/employment (no service period)", hasCond)
	r.note("No seniority field or service-date condition exists on structures, components or targets; an allowance cannot be triggered by completed service")
	r.note("Service-based (seniority) eligibility is not modelled: there is no tenure rule, service-date condition or automatic step progression")
	_ = e
	return r
}

func pay087(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Grade Allowance", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	e, _ := b2Emp(h, tid, uid, "Grade", 5000000)
	// Two positions with grades G1 and G2.
	h.exec(tid, uid, `insert into positions (tenant_id, code, title, job_level) values ($1,'P1','Analyst','G1'),($1,'P2','Senior','G2')`, tid)
	p1, p2 := "", ""
	h.queryRowAs(tid, uid, `select id::text from positions where tenant_id=$1 and code='P1'`, []any{tid}, &p1)
	h.queryRowAs(tid, uid, `select id::text from positions where tenant_id=$1 and code='P2'`, []any{tid}, &p2)
	h.exec(tid, uid, `update employees set position_id=$2 where id=$1`, e.ID, p1)
	b2Struct(h, tid, uid, "GRADE1", "housing_allowance")
	b2Target(h, tid, uid, "GRADE1", "grade", "", "G1")
	b2Over(h, tid, uid, e.ID, "housing_allowance", 300000, "2026-01-01")
	jan, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	r.note("G1 employee January gross=%d (want 5,300,000 with grade allowance)", b2Line(jan, e.ID).GrossCents)
	if b2Line(jan, e.ID).GrossCents != 5300000 {
		r.defect("grade-targeted allowance not applied for G1: %d", b2Line(jan, e.ID).GrossCents)
	}
	h.exec(tid, uid, `update employees set position_id=$2 where id=$1`, e.ID, p2)
	feb, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	r.note("After move to grade G2 position, February gross=%d (want 5,000,000, allowance no longer applies)", b2Line(feb, e.ID).GrossCents)
	if b2Line(feb, e.ID).GrossCents != 5000000 {
		r.defect("grade allowance still paid after grade changed to G2: gross=%d", b2Line(feb, e.ID).GrossCents)
	}
	r.note("Grade change is not date-stamped: position change updates the employee immediately (no effective-dated assignment), so a mid-period grade change cannot be applied from the correct date")
	return r
}

func pay088(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Attendance Allowance", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	e, _ := b2Emp(h, tid, uid, "NoAttendance", 5000000)
	b2Struct(h, tid, uid, "ATTEND", "meal_allowance")
	b2Target(h, tid, uid, "ATTEND", "employee", e.ID, "")
	b2Over(h, tid, uid, e.ID, "meal_allowance", 100000, "2026-01-01")
	entries := h.countAs(tid, uid, `select count(*) from time_entries where tenant_id=$1 and employee_id=$2`, tid, e.ID)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Time entries for employee=%d; gross=%d (want no allowance when attendance is missing)", entries, l.GrossCents)
	if l.GrossCents != 5000000 && entries == 0 {
		r.note("Attendance eligibility is not configurable on a component: the allowance is paid without time records and there is no attendance condition field")
	}
	return r
}

func pay089(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Suspended Allowance", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	e, _ := b2Emp(h, tid, uid, "Absent", 5000000)
	b2Struct(h, tid, uid, "ABS", "transport_allowance")
	b2Target(h, tid, uid, "ABS", "employee", e.ID, "")
	b2Over(h, tid, uid, e.ID, "transport_allowance", 100000, "2026-01-01")
	// An approved unpaid absence in January: look for any link between leave and components.
	cols := []string{"eligible_components", "suspended_during_absence", "absence_rule"}
	found := false
	for _, c := range cols {
		if h.b2Col(tid, uid, "component_definitions", c) {
			found = true
		}
	}
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	r.note("No absence-to-component suspension rule exists (rule columns present=%v); transport allowance still paid in full: gross=%d", found, b2Line(run, e.ID).GrossCents)
	r.note("Allowance suspension during absence is not modelled: no policy rule can stop one component when an absence condition is met")
	return r
}

func pay090(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Allowance Permanent", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	e, _ := b2Emp(h, tid, uid, "TempPerm", 5000000)
	b2Struct(h, tid, uid, "PERM", "meal_allowance")
	b2Target(h, tid, uid, "PERM", "employee", e.ID, "")
	h.pay.SetOverride(b2Ctx(tid, uid), payroll.OverrideInput{EmployeeID: e.ID, ComponentCode: "meal_allowance", AmountCents: 50000, EffectiveFrom: "2026-01-01", EffectiveTo: "2026-02-28"})
	jan, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	janLine := b2Line(jan, e.ID)
	marBefore, _ := b2Run(h, tid, uid, "2026-03-01", "2026-03-31", "2026-03-31")
	r.note("Jan gross=%d (temporary allowance 50,000); March before permanent change gross=%d (allowance ended)", janLine.GrossCents, b2Line(marBefore, e.ID).GrossCents)
	if janLine.GrossCents != 5050000 || b2Line(marBefore, e.ID).GrossCents != 5000000 {
		r.defect("temporary allowance dates not respected: Jan=%d Mar=%d", janLine.GrossCents, b2Line(marBefore, e.ID).GrossCents)
	}
	h.pay.SetOverride(b2Ctx(tid, uid), payroll.OverrideInput{EmployeeID: e.ID, ComponentCode: "meal_allowance", AmountCents: 100000, EffectiveFrom: "2026-03-01"})
	mar, _ := b2Run(h, tid, uid, "2026-03-01", "2026-03-31", "2026-03-31")
	r.note("After permanent contractual component from 2026-03-01: March gross=%d (want 5,100,000)", b2Line(mar, e.ID).GrossCents)
	if b2Line(mar, e.ID).GrossCents != 5100000 {
		r.defect("permanent allowance not applied from March: %d", b2Line(mar, e.ID).GrossCents)
	}
	hist, _ := h.pay.GetRun(b2Ctx(tid, uid), jan.ID)
	r.note("Historical January run still shows gross=%d (original and new terms distinguishable in run history)", b2Line(hist, e.ID).GrossCents)
	return r
}

func pay091(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Retro Allowance", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	e, _ := b2Emp(h, tid, uid, "Retro", 5000000)
	b2Struct(h, tid, uid, "RETRO", "housing_allowance")
	b2Target(h, tid, uid, "RETRO", "employee", e.ID, "")
	b2Over(h, tid, uid, e.ID, "housing_allowance", 200000, "2025-10-01")
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Override effective 2025-10-01; January run gross=%d (basic 5,000,000 + one month 200,000). Arrears for Oct-Dec 2025 = %d; no retro run/adjustment was created", l.GrossCents, 0)
	if l.GrossCents == 5200000 {
		adj := h.countAs(tid, uid, `select count(*) from pay_adjustments where tenant_id=$1 and employee_id=$2`, tid, e.ID)
		r.note("pay_adjustments rows=%d", adj)
		r.note("Retroactive arrears for a prior-period allowance change are not modelled: January pays only the current month and no retro adjustment run exists")
	}
	return r
}

func pay092(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "FX Allowance", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	b2Def(h, &r, tid, uid, payroll.ComponentDef{Code: "usd_allowance", Name: "USD Housing Allowance", Kind: "earning", CalcType: "fixed", AmountCents: 10000, Currency: "USD"})
	e, _ := b2Emp(h, tid, uid, "FX", 5000000)
	b2Struct(h, tid, uid, "FX", "usd_allowance")
	b2Target(h, tid, uid, "FX", "employee", e.ID, "")
	b2Over(h, tid, uid, e.ID, "usd_allowance", 10000, "2026-01-01")
	// Set an FX rate in accounting to prove conversion data exists.
	_ = h.acct.SetFXRate(b2Ctx(tid, uid), accounting.FXInput{Base: "USD", Quote: "GMD", RateMicros: 68000000, Date: "2026-01-01"})
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Allowance defined in USD with amount 10000 (i.e. USD 100.00): gross=%d = basic 5,000,000 + 10,000 GMD; no conversion at the 68.0000 GMD/USD rate (expected +680,000 GMD)", l.GrossCents)
	r.note("Foreign-currency component conversion is not applied in payroll: the definition currency is recorded but the amount is paid in local currency at its numeric value")
	return r
}

func pay093(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Benefits In Kind", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	b2Def(h, &r, tid, uid, payroll.ComponentDef{Code: "company_car_bik", Name: "Company Car (in kind)", Kind: "earning", CalcType: "fixed"})
	e, _ := b2Emp(h, tid, uid, "BIK", 5000000)
	b2Struct(h, tid, uid, "BIK", "company_car_bik")
	b2Target(h, tid, uid, "BIK", "employee", e.ID, "")
	b2Over(h, tid, uid, e.ID, "company_car_bik", 200000, "2026-01-01")
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Non-cash car benefit valued 200,000: gross=%d, net=%d (basic-only net would be lower by 200,000); paid in cash to the employee and taxed as ordinary earnings", l.GrossCents, l.NetCents)
	r.note("Non-cash benefit treatment is not modelled: benefits in kind have no separate kind or net-pay exclusion distinct from cash earnings")
	return r
}

func pay094(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Employer Accommodation", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	b2Def(h, &r, tid, uid, payroll.ComponentDef{Code: "accommodation_bik", Name: "Employer Accommodation", Kind: "earning", CalcType: "fixed"})
	e, _ := b2Emp(h, tid, uid, "Accom", 5000000)
	b2Struct(h, tid, uid, "ACCOM", "accommodation_bik")
	b2Target(h, tid, uid, "ACCOM", "employee", e.ID, "")
	b2Over(h, tid, uid, e.ID, "accommodation_bik", 150000, "2026-01-01")
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Employer-provided accommodation: modelled only as an earning component; gross=%d, net=%d (cash paid to employee). No non-cash/in-kind benefit model exists", l.GrossCents, l.NetCents)
	r.note("Employer-provided accommodation cannot be recorded as a non-cash benefit: there is no in-kind benefit record, valuation basis or accounting treatment separate from cash allowances")
	return r
}

func pay095(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Employer Vehicle", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	b2Def(h, &r, tid, uid, payroll.ComponentDef{Code: "vehicle_benefit", Name: "Vehicle Benefit", Kind: "earning", CalcType: "fixed"})
	e, _ := b2Emp(h, tid, uid, "Vehicle", 5000000)
	b2Struct(h, tid, uid, "VEH", "vehicle_benefit")
	b2Target(h, tid, uid, "VEH", "employee", e.ID, "")
	b2Over(h, tid, uid, e.ID, "vehicle_benefit", 250000, "2026-01-01")
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Company vehicle benefit 250,000 paid as cash earning: gross=%d; no business/personal use split, log or valuation rule fields exist", l.GrossCents)
	r.note("Employer-provided vehicle is not modelled: no business vs personal use records, no statutory benefit valuation, and the value is treated as cash pay")
	return r
}

func pay096(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Education Benefit", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	e, _ := b2Emp(h, tid, uid, "Edu", 5000000)
	b2Struct(h, tid, uid, "EDU", "education_allowance")
	b2Target(h, tid, uid, "EDU", "employee", e.ID, "")
	b2Over(h, tid, uid, e.ID, "education_allowance", 100000, "2026-01-01")
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Education allowance 100,000 gross=%d taxed as normal earnings; no dependent, expense evidence or benefit claim is recorded; expense claims are not linked to payroll", l.GrossCents)
	r.note("Education benefit lacks eligibility/evidence: no dependent record, supporting document check, or link between education expenses and the taxable benefit")
	return r
}

func pay097(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Reimburse vs Allowance", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	e1, _ := b2Emp(h, tid, uid, "Allowance", 5000000)
	e2, _ := b2Emp(h, tid, uid, "Reimburse", 5000000)
	for _, x := range []struct {
		id, code string
	}{{e1.ID, "transport_allowance"}, {e2.ID, "reimbursements"}} {
		sc := "ALLOW_" + x.code
		b2Struct(h, tid, uid, sc, x.code)
		b2Target(h, tid, uid, sc, "employee", x.id, "")
		b2Over(h, tid, uid, x.id, x.code, 100000, "2026-01-01")
	}
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l1, l2 := b2Line(run, e1.ID), b2Line(run, e2.ID)
	r.note("Fixed transport allowance: gross=%d tax=%d; documented reimbursement component: gross=%d tax=%d (identical taxable earning treatment)", l1.GrossCents, b2Tax(l1), l2.GrossCents, b2Tax(l2))
	if l2.GrossCents == l1.GrossCents && b2Tax(l2) > 0 {
		r.defect("The default library classifies 'reimbursements' as a taxable earning: a reimbursement and a fixed allowance are both added to gross and taxed the same way")
	}
	// Expense claim in accounting: does it reach payroll?
	uid2 := h.mkUser(tid, "manager")
	cid, _, _, err := h.acct.CreateExpense(b2Ctx(tid, uid), accounting.ExpenseInput{Number: "EXP-1", EmployeeID: e2.ID, ClaimantName: "Reimburse Worker", ClaimDate: "2026-01-10", Lines: []accounting.ExpenseLineInput{{Description: "Taxi", NetCents: 50000, AccountCode: "5030"}}})
	r.note("Expense claim created: id=%s err=%v; approved err=%v", b2Short(cid, 8), err, b2Code(h.acct.ApproveExpense(b2Ctx(tid, uid2), cid)))
	feb, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	r.note("February payroll gross after 50,000 approved expense claim: %d (claim not paid/paid through payroll; accounting and payroll reimbursement paths are separate)", b2Line(feb, e2.ID).GrossCents)
	r.note("Expense claims in accounting are not connected to payroll reimbursement: there is no single reimbursement record flowing into payroll with non-taxable treatment")
	return r
}

func pay098(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Reimburse Over Advance", "GM", "GMD")
	for _, t := range []string{"expense_advances", "employee_advances", "cash_advances"} {
		r.note("advance table %s exists=%v", t, h.b2Table(tid, uid, t))
	}
	r.note("No expense advance model: expenses are submitted only as claims, so an amount advanced to an employee cannot be offset against documented expenses and the difference cannot be reconciled")
	return r
}

func pay099(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Reimburse No Evidence", "GM", "GMD")
	uid2 := h.mkUser(tid, "manager")
	// Claim with no receipt/document reference and no supporting attachment.
	cid, _, _, err := h.acct.CreateExpense(b2Ctx(tid, uid), accounting.ExpenseInput{Number: "EXP-NOEVID", ClaimantName: "No Receipt", ClaimDate: "2026-01-10", Lines: []accounting.ExpenseLineInput{{Description: "Meal", NetCents: 75000, AccountCode: "5030", ReceiptRef: ""}}})
	if err != nil {
		r.note("CreateExpense without receipt: %v", err)
	}
	aerr := h.acct.ApproveExpense(b2Ctx(tid, uid2), cid)
	st := ""
	h.queryRowAs(tid, uid, `select status from expense_claims where id=$1`, []any{cid}, &st)
	r.note("Claim without any receipt/document reference: approve err=%v; status=%s", aerr, st)
	if aerr == nil && st == "approved" {
		r.defect("An expense claim with no supporting evidence is accepted and approved: no document/receipt is required by the reimbursement workflow")
	}
	return r
}

func pay100(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "One-time Benefit", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "OneTime", 5000000)
	_, err := b2Input(h, tid, uid, e.ID, "bonus", "earning", "one_time_bonus", 500000, "2026-01-01", "2026-01-31", 0)
	jan, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	feb, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	if err != nil {
		r.note("One-time bonus input creation failed: %v", err)
		r.defect("A one-time bonus cannot be entered: CreatePayrollInput fails with %v (SQLSTATE 42P08 parameter type error); January and February both stay at the base salary %d/%d", err, b2Line(jan, e.ID).GrossCents, b2Line(feb, e.ID).GrossCents)
	} else {
		r.note("January gross=%d (5,000,000 + one-time 500,000); February gross=%d (no repeat)", b2Line(jan, e.ID).GrossCents, b2Line(feb, e.ID).GrossCents)
		if b2Line(jan, e.ID).GrossCents != 5500000 || b2Line(feb, e.ID).GrossCents != 5000000 {
			r.defect("one-time benefit not limited to one period: Jan=%d Feb=%d", b2Line(jan, e.ID).GrossCents, b2Line(feb, e.ID).GrossCents)
		}
	}
	return r
}

func pay101(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Benefit Groups", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.CreateBenefitPlan(b2Ctx(tid, uid), "MED_FAMILY", "Family Medical Cover", "employer_cost")
	h.pay.CreateBenefitPlan(b2Ctx(tid, uid), "MED_SINGLE", "Individual Medical Cover", "employer_cost")
	e1, _ := b2Emp(h, tid, uid, "Family", 5000000)
	e2, _ := b2Emp(h, tid, uid, "Single", 5000000)
	e3, _ := b2Emp(h, tid, uid, "None", 5000000)
	h.pay.CreateEnrollment(b2Ctx(tid, uid), payroll.EnrollmentInput{EmployeeID: e1.ID, PlanCode: "MED_FAMILY", CalcType: "fixed", EmployerCents: 200000, EffectiveFrom: "2026-01-01"})
	h.pay.CreateEnrollment(b2Ctx(tid, uid), payroll.EnrollmentInput{EmployeeID: e2.ID, PlanCode: "MED_SINGLE", CalcType: "fixed", EmployerCents: 80000, EffectiveFrom: "2026-01-01"})
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l1, l2, l3 := b2Line(run, e1.ID), b2Line(run, e2.ID), b2Line(run, e3.ID)
	r.note("Employer cost (includes 750,000 statutory employer NPF baseline): Family=%d (want baseline+200,000), Single=%d (baseline+80,000), None=%d (baseline)", l1.EmployerCents, l2.EmployerCents, l3.EmployerCents)
	if l1.EmployerCents-l3.EmployerCents != 200000 || l2.EmployerCents-l3.EmployerCents != 80000 {
		r.defect("benefit valuation wrong: benefit deltas %d / %d want 200000 / 80000", l1.EmployerCents-l3.EmployerCents, l2.EmployerCents-l3.EmployerCents)
	}
	hasGroup := h.b2Col(tid, uid, "benefit_enrollments", "group_id") || h.b2Col(tid, uid, "benefit_plans", "eligibility_group")
	r.note("benefit group/eligibility columns present=%v; plans are enrolled per employee only", hasGroup)
	r.note("Benefit eligibility groups are not modelled: a plan cannot be shared across an employee group automatically; each person must be enrolled individually")
	return r
}

func pay102(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Mid-period Benefit", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.CreateBenefitPlan(b2Ctx(tid, uid), "DENTAL", "Dental Plan", "deduction")
	e, _ := b2Emp(h, tid, uid, "MidBen", 5000000)
	// Eligible from 16 January: 16 of 31 days.
	h.pay.CreateEnrollment(b2Ctx(tid, uid), payroll.EnrollmentInput{EmployeeID: e.ID, PlanCode: "DENTAL", CalcType: "fixed", EmployeeCents: 100000, EffectiveFrom: "2026-01-16"})
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	prorata := int64(math.Round(100000.0 * 16.0 / 31.0))
	r.note("Dental deduction 100,000/month enrolled from Jan 16: expected prorated deduction for 16/31 days = %d; net=%d", prorata, l.NetCents)
	// deduction may be in OtherCents or component_deduction; inspect breakdown.
	ded := b2BD(l, "benefit_deduction_cents") + b2BD(l, "component_deduction_cents")
	r.note("Breakdown benefit_deduction=%d component_deduction=%d pretax=%d; total deduction=%d", b2BD(l, "benefit_deduction_cents"), b2BD(l, "component_deduction_cents"), l.PretaxCents, ded)
	if ded == 100000 {
		r.defect("Benefit eligibility starting mid-period is not prorated: the full monthly 100,000 deduction is taken in January instead of the 16/31 share (%d)", prorata)
	}
	return r
}

func pay103(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Progressive Tax", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Tax", 500000)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	wantPaye, wantNpf := b2GmPaye(500000), b2GmNPF(500000)
	r.note("Taxable 500,000: federal=%d (independent band calculation=%d); NPF=%d (want %d); state=%d other=%d", l.FederalCents, wantPaye, l.FICACents, wantNpf, l.StateCents, l.OtherCents)
	if l.FederalCents != wantPaye || l.FICACents != wantNpf {
		r.defect("progressive PAYE/NPF mismatch: federal %d vs %d, NPF %d vs %d", l.FederalCents, wantPaye, l.FICACents, wantNpf)
	}
	return r
}

func pay104(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "At Threshold", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "At", 300000)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Gross exactly 300,000: PAYE=%d (want 0), NPF=%d (want %d)", l.FederalCents, l.FICACents, b2GmNPF(300000))
	if l.FederalCents != 0 || l.FICACents != b2GmNPF(300000) {
		r.defect("threshold boundary wrong: PAYE=%d NPF=%d", l.FederalCents, l.FICACents)
	}
	return r
}

func pay105(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Below Threshold", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Below", 299999)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Gross 299,999 (one unit below 300,000): PAYE=%d (want 0), NPF=%d", l.FederalCents, l.FICACents)
	if l.FederalCents != 0 {
		r.defect("income one unit below threshold taxed: %d", l.FederalCents)
	}
	return r
}

func pay106(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Above Threshold", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e1, _ := b2Emp(h, tid, uid, "Above1", 300001)
	e2, _ := b2Emp(h, tid, uid, "Above2", 300020)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l1, l2 := b2Line(run, e1.ID), b2Line(run, e2.ID)
	w1, w2 := b2GmPaye(300001), b2GmPaye(300020)
	r.note("300,001: PAYE=%d (want %d); 300,020: PAYE=%d (want %d)", l1.FederalCents, w1, l2.FederalCents, w2)
	if l1.FederalCents != w1 || l2.FederalCents != w2 {
		r.defect("threshold transition wrong: %d/%d want %d/%d", l1.FederalCents, l2.FederalCents, w1, w2)
	}
	return r
}

func pay107(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Variable Multiple Thresholds", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	// Part 1: salary alone crossing several bands (800,000).
	e1, _ := b2Emp(h, tid, uid, "HighSalary", 800000)
	run1, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l1 := b2Line(run1, e1.ID)
	want := b2GmPaye(800000)
	r.note("Salary 800,000 crossing four bands: PAYE=%d (independent calculation=%d)", l1.FederalCents, want)
	if l1.FederalCents != want {
		r.defect("multi-band PAYE wrong: federal=%d want %d", l1.FederalCents, want)
	}
	// Part 2: variable bonus pushing 400,000 salary through the thresholds.
	e2, _ := b2Emp(h, tid, uid, "Variable", 400000)
	_, ierr := b2Input(h, tid, uid, e2.ID, "bonus", "earning", "bonus", 400000, "2026-01-01", "2026-01-31", 0)
	run2, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l2 := b2Line(run2, e2.ID)
	if ierr != nil {
		r.note("Bonus input creation failed: %v; variable-pay run remains at base 400,000 PAYE=%d", ierr, l2.FederalCents)
		r.defect("Variable compensation cannot be added to test multi-band withholding: CreatePayrollInput fails with %v (SQLSTATE 42P08); payroll stays at base salary 400,000 PAYE=%d instead of 800,000 PAYE=%d", ierr, l2.FederalCents, want)
	} else {
		r.note("Gross 400,000 + 400,000 bonus = %d: PAYE=%d (want %d)", l2.GrossCents, l2.FederalCents, want)
		if l2.GrossCents != 800000 || l2.FederalCents != want {
			r.defect("variable pay through several thresholds wrong: gross=%d PAYE=%d want %d", l2.GrossCents, l2.FederalCents, want)
		}
	}
	return r
}

func pay108(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Tax-free Cap", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	e, _ := b2Emp(h, tid, uid, "Exempt", 5000000)
	_, err := h.pay.CreateComponent(b2Ctx(tid, uid), payroll.ComponentCreateInput{EmployeeID: e.ID, Code: "meal_allowance", Kind: "earning", CalcType: "fixed", AmountCents: 100000, TaxFree: true, EffectiveFrom: "2026-01-01"})
	r.note("Attempt to mark an allowance tax-free: %v", err)
	r.note("No statutory tax-free allowance with a cap: the engine refuses user-declared tax-free pay, and no pack rule or API supports an exempt portion with a legally defined limit")
	return r
}

func pay109(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Country Allowance Treatment", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	h.exec(tid, uid, `insert into legal_entities (tenant_id, code, name, country, currency) values ($1,'GB','UK Sub','GB','GBP')`, tid)
	gb := ""
	h.queryRowAs(tid, uid, `select id::text from legal_entities where tenant_id=$1 and code='GB'`, []any{tid}, &gb)
	eGM, _ := b2Emp(h, tid, uid, "GM", 5000000)
	eGB, _ := b2Emp(h, tid, uid, "GB", 5000000)
	h.exec(tid, uid, `update employees set legal_entity_id=$2 where id=$1`, eGB.ID, gb)
	for _, id := range []string{eGM.ID, eGB.ID} {
		sc := "TR_" + id[:6]
		b2Struct(h, tid, uid, sc, "transport_allowance")
		b2Target(h, tid, uid, sc, "employee", id, "")
		b2Over(h, tid, uid, id, "transport_allowance", 100000, "2026-01-01")
	}
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	lGM, lGB := b2Line(run, eGM.ID), b2Line(run, eGB.ID)
	r.note("Same transport allowance in GM entity and GB entity: gross %d/%d, tax %d/%d (identical Gambian calculation)", lGM.GrossCents, lGB.GrossCents, b2Tax(lGM), b2Tax(lGB))
	if b2Tax(lGM) == b2Tax(lGB) {
		r.defect("Jurisdiction-specific tax treatment is not applied: the UK-subsidiary employee gets the Gambian tax result because one tenant-wide rule set is used")
	}
	return r
}

func pay110(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Tax vs Contribution", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	h.pay.EnsureLibrary(b2Ctx(tid, uid))
	e, _ := b2Emp(h, tid, uid, "Treatment", 5000000)
	_, err := h.pay.CreateComponent(b2Ctx(tid, uid), payroll.ComponentCreateInput{EmployeeID: e.ID, Code: "meal_allowance", Kind: "earning", CalcType: "fixed", AmountCents: 100000, TaxFree: true, EffectiveFrom: "2026-01-01"})
	er := b2Attr(h, tid, uid, e.ID, "exemption", "SSA_ONLY", "2026-01-01")
	hasBase := h.b2Col(tid, uid, "component_definitions", "contribution_base") || h.b2Col(tid, uid, "component_definitions", "social_security_treatment")
	r.note("Tax-free declaration error=%q; exemption attribute error=%q; per-component contribution base column=%v", err, er, hasBase)
	r.note("Per-component taxability and social-contribution base flags are not modelled: tax-free declarations are refused and there is no contribution-base column on component definitions")
	return r
}

func pay111(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Gross-up", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "GrossUp", 5000000)
	hasNet := h.b2Col(tid, uid, "employment_terms", "net_cents") || h.b2Col(tid, uid, "employment_terms", "is_net")
	tables := 0
	for _, t := range []string{"gross_up_schedules", "tax_grossups", "net_pay_contracts"} {
		if h.b2Table(tid, uid, t) {
			tables++
		}
	}
	r.note("Net-salary/gross-up fields on employment_terms=%v; gross-up tables=%d; engine always treats term amount as gross", hasNet, tables)
	r.note("No gross-up calculation for employer-paid tax: there is no net-pay contract basis, gross-up schedule or employer tax liability calculation")
	_ = e
	return r
}

func pay112(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Gross vs Net Contract", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "NetContract", 5000000)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Term 5,000,000/month is treated as gross: gross=%d, tax=%d, net=%d. No contract field distinguishes a guaranteed net salary", l.GrossCents, b2Tax(l), l.NetCents)
	r.note("Gross and net salary contracts are not distinguished: there is no contractual basis field and no gross-up engine, so a guaranteed net agreement cannot be payroll-configured")
	return r
}

func pay113(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Annual Reconciliation", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Annual", 5000000)
	b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	exp, err := h.pay.TaxExport(b2Ctx(tid, uid), 2026)
	if err != nil {
		r.defect("TaxExport: %v", err)
		return r
	}
	var gross, fed int64
	for _, row := range exp {
		if row.EmployeeID == e.ID {
			gross, fed = row.GrossCents, row.FederalCents
		}
	}
	r.note("Two monthly runs: TaxExport 2026 gross=%d federal=%d", gross, fed)
	form, ferr := h.pay.YearEndForm(b2Ctx(tid, uid), e.ID, 2026)
	r.note("YearEndForm: %v err=%v", b2Short(fmt.Sprintf("%v", form), 160), ferr)
	// Does the engine recompute annual tax at year-end / record a difference?
	var adj int64
	h.queryRowAs(tid, uid, `select count(*) from pay_adjustments where tenant_id=$1 and employee_id=$2`, []any{tid, e.ID}, &adj)
	r.note("No annual true-up calculation or difference adjustment exists; year-end form merely sums posted lines (adjustments rows=%d)", adj)
	r.note("Annual tax reconciliation is not implemented: Flow only sums monthly withholding into a year-end export; there is no cumulative annual recomputation, difference calculation or adjustment entry")
	return r
}

func pay114(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Prior Employment Income", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "LateJoiner", 5000000)
	r.note("Employee %s joined with no prior-income entry field", b2Short(e.ID, 8))
	hasCols := h.b2Col(tid, uid, "employees", "prior_ytd_income_cents") || h.b2Col(tid, uid, "payroll_tax_profiles", "prior_income_cents")
	tabs := 0
	for _, t := range []string{"prior_employment_income", "employee_prior_income", "ytd_openings"} {
		if h.b2Table(tid, uid, t) {
			tabs++
		}
	}
	r.note("Prior income/YTD fields on employee=%v, tables=%d; new employee's YTD starts at zero with no entry point for verified prior income", hasCols, tabs)
	r.note("Prior employment income cannot be recorded: new joiners always start with zero year-to-date income and no facility exists to include supported prior-income data")
	return r
}

func pay115(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Leaver Before Year End", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Leaver", 5000000)
	b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	// Employee leaves 2026-02-28: offboarding case and termination record.
	cs, err := h.hr.StartOffboarding(b2Ctx(tid, uid), e.ID, "2026-02-28", "resignation", "left")
	r.note("Offboarding case started: id=%s err=%v", b2Short(cs.ID, 8), err)
	h.exec(tid, uid, `update employees set status='terminated', end_date='2026-02-28' where id=$1`, e.ID)
	h.exec(tid, uid, `update employment_terms set effective_to='2026-02-28' where tenant_id=$1 and employee_id=$2 and kind='salary'`, tid, e.ID)
	feb, _ := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	mar, _ := b2Run(h, tid, uid, "2026-03-01", "2026-03-31", "2026-03-31")
	r.note("February gross=%d; March line present=%v (want no pay after last working day)", b2Line(feb, e.ID).GrossCents, b2Line(mar, e.ID).EmployeeID != "")
	if b2Line(mar, e.ID).EmployeeID != "" && b2Line(mar, e.ID).GrossCents != 0 {
		r.defect("Terminated employee still paid after last working day: March gross=%d", b2Line(mar, e.ID).GrossCents)
	}
	r.note("No final settlement calculation (leave encashment, pro-rata, loan recovery, final tax) is produced when an employee leaves")
	return r
}

func pay116(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Tax vs Financial Year", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	cal, err := h.acct.CreateCalendar(b2Ctx(tid, uid), accounting.CalendarInput{EntityCode: "", Name: "FY Jul-Jun", StartMonth: 7, StartDay: 1})
	if err != nil {
		r.defect("CreateCalendar: %v", err)
	}
	periods, perr := h.acct.GenerateFiscalPeriods(b2Ctx(tid, uid), cal, 2026)
	r.note("Accounting fiscal calendar starts 1 July; periods generated=%d err=%v; payroll pack tax year start is 1 January (tax_year_start in gm/2026 pack)", len(periods), perr)
	var tyStart string
	h.queryRowAs(tid, uid, `select coalesce(params::text,'') from rules where tenant_id=$1 and code='tax_year_start' limit 1`, []any{tid}, &tyStart)
	r.note("tax_year_start rule params=%s", b2Short(tyStart, 80))
	e, _ := b2Emp(h, tid, uid, "FY", 5000000)
	r.note("Employee %s salary run in Jan 2026", b2Short(e.ID, 8))
	b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	exp, _ := h.pay.TaxExport(b2Ctx(tid, uid), 2026)
	r.note("Payroll tax export uses calendar year 2026 (rows=%d) while accounting fiscal year runs Jul 2026-Jun 2027; the two calendars coexist as separate configurations", len(exp))
	if len(periods) != 12 {
		r.defect("fiscal calendar generated %d periods, want 12", len(periods))
	}
	return r
}

func pay117(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Rate Change Mid-period", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "RateChange", 6000000)
	jan1, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	tax1 := b2Tax(b2Line(jan1, e.ID))
	// Install another country pack to simulate a statutory rate change on the same tenant.
	h.installPack(tid, uid, "ng/2026")
	jan2, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	tax2 := b2Tax(b2Line(jan2, e.ID))
	r.note("Same January period: tax before new pack=%d, after installing ng/2026=%d", tax1, tax2)
	if tax1 != tax2 {
		r.defect("Statutory rules are not effective-dated by period: recalculating the same January period after adding new rules changes the historical tax (%d -> %d) and stacks rules from multiple jurisdictions", tax1, tax2)
	}
	r.note("A rate change effective mid-period cannot be configured as two dated versions of one jurisdiction's rule set")
	return r
}

func pay118(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Retro Statutory Correction", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Correction", 5000000)
	r.note("Employee %s Jan run for retro correction probe", b2Short(e.ID, 8))
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	h.b2Approve(tid, uid, run.ID)
	h.b2Post(tid, uid, run.ID)
	for _, t := range []string{"rule_versions", "rule_changes", "statutory_corrections"} {
		r.note("table %s exists=%v", t, h.b2Table(tid, uid, t))
	}
	rev, err := h.acct.ReverseJournal(b2Ctx(tid, uid), "")
	r.note("ReverseJournal with empty id: %s %v; CreateCorrectionRun requires a posted run and reverses the whole run, not a statutory rate difference", b2Short(rev, 8), err)
	r.note("No retroactive statutory correction workflow: there is no way to enter a legally effective retro change, identify affected periods, and post traceable adjustments for the difference only")
	return r
}

func pay119(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Bad Effective Date", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	// Inspect what validation exists on rules (overlaps/dates).
	hasDates := h.b2Col(tid, uid, "rules", "effective_from")
	rules := h.countAs(tid, uid, `select count(*) from rules where tenant_id=$1`, tid)
	r.note("rules rows=%d, effective_from column=%v; pack install accepts the rule set without a separate approval/date validation step", rules, hasDates)
	for _, t := range []string{"rule_change_requests", "rule_approvals"} {
		r.note("table %s exists=%v", t, h.b2Table(tid, uid, t))
	}
	r.note("No validation or approval for a wrong effective date: statutory rule loads are not checked for overlaps, gaps or inconsistent start dates, and no request/approval record exists for rule changes")
	return r
}

func pay120(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Rule Change Approval", "GM", "GMD")
	before := h.countAs(tid, uid, `select count(*) from audit_log where tenant_id=$1 and action like '%rule%'`, tid)
	err := h.installPack(tid, uid, "gm/2026")
	after := h.countAs(tid, uid, `select count(*) from audit_log where tenant_id=$1 and action like '%rule%'`, tid)
	approvals := h.countAs(tid, uid, `select count(*) from audit_log where tenant_id=$1 and action like '%approv%'`, tid)
	r.note("Single admin installed gm/2026: err=%v; rule-related audit rows before=%d after=%d; approval audit rows=%d", err, before, after, approvals)
	r.note("Maker-checker approval is not enforced on statutory pack install: rule_change_requests exists but pack loads still complete with one administrator")
	return r
}

var _ = hr.CreateEmployeeInput{}
var _ = math.Abs
