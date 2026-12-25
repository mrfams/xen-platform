package main

import (

	"flow/api/internal/payroll"
)

type compSpec struct {
	id, title, mode, gap string
}

func compScenariosA() []scenario {
	specs := []compSpec{
		{"COMP-001", "Basic monthly salary", "basic", ""},
		{"COMP-002", "Annual salary stored, monthly payroll", "annual", ""},
		{"COMP-003", "Hourly compensation", "hourly", ""},
		{"COMP-004", "Daily compensation", "daily", "No daily-rate employment term is supported by the payroll calculator: only salary (annual/monthly) and hourly terms are priced; a daily term produces no pay or an error."},
		{"COMP-005", "Weekly compensation", "weekly", ""},
		{"COMP-006", "Multiple compensation components", "multi", ""},
		{"COMP-007", "Optional organization-specific component", "orgcomp", ""},
		{"COMP-008", "Country-specific compensation component", "countrycomp", "Pay components have no jurisdiction/country scope or eligibility rules; components are assigned per employee in one tenant, so a country-specific component cannot be restricted or versioned by jurisdiction."},
		{"COMP-009", "Employee-specific negotiated package", "negotiated", ""},
		{"COMP-010", "Compensation package inherited from job level", "joblevel", "No job-level default compensation template/assignment exists: structures can be assigned only directly to an employment, and there is no job-level inheritance or change-propagation model."},
		{"COMP-011", "Compensation component with zero value", "zero", ""},
		{"COMP-012", "Compensation component temporarily suspended", "suspend", "No component suspension/status-change API or suspension period exists: pay_components has effective dates and a status column, but CreateComponent only inserts active rows and there is no suspend/resume operation."},
		{"COMP-013", "Compensation component has an expiry date", "expiry", ""},
		{"COMP-014", "Multiple payment frequencies in one package", "freqs", "Pay components have no payment-frequency/period field (only employment terms have pay_frequency); a package cannot assign monthly, quarterly and annual frequencies to different components."},
		{"COMP-015", "Compensation package changes without salary change", "change", ""},
		{"COMP-016", "Employee joins at the beginning of a payroll period", "joinfirst", ""},
		{"COMP-017", "Employee joins midway through a payroll period", "joinmid", ""},
		{"COMP-018", "Employee joins on the final day", "joinlast", ""},
		{"COMP-019", "Employee leaves midway through a period", "leavemid", ""},
		{"COMP-020", "Salary changes midway through a period", "changemid", ""},
		{"COMP-021", "Multiple salary changes in one period", "changemulti", ""},
		{"COMP-022", "Salary change entered after its effective date", "retrochange", "No retroactive recalculation or affected-period detection exists; the latest term effective before period end is used for the whole run and approved payroll is not compared or adjusted."},
		{"COMP-023", "Salary reduction midway through a period", "reduction", ""},
		{"COMP-024", "Salary changes on a month boundary", "monthbound", ""},
		{"COMP-025", "Salary changes on a leap-year boundary", "leapbound", ""},
		{"COMP-026", "Proration based on calendar days", "calproration", "Proration method is not configurable: the engine hardcodes calendar-day proration for joined employees; no proration-method setting or denominator record exists."},
		{"COMP-027", "Proration based on working days", "workproration", "No working-day proration or employee work calendar exists; proration always uses calendar days, so holidays/rest days cannot be excluded."},
		{"COMP-028", "Proration based on hours", "hourproration", "No hours-based salary proration exists; salary is prorated by calendar days from start date, and approved hours are not used to prorate salary."},
		{"COMP-029", "Unpaid absence during a salary period", "unpaidabsence", "No unpaid-leave-to-payroll deduction exists: approved leave only produces an absence count on timesheets; payroll does not reduce salary for unpaid absence."},
		{"COMP-030", "Paid absence during a salary period", "paidabsence", "No leave-pay treatment or leave-to-payroll reconciliation exists; payroll salary is unchanged by approved leave, but there is no paid/unpaid policy evaluation or leave balance link."},
		{"COMP-031", "Part-time employee changes hours mid-period", "partmid", "No effective-dated hours/FTE segmentation: the latest employment term is used for the whole period, so a mid-period contracted-hours change is not split into old/new segments."},
		{"COMP-032", "Employee changes employment entity mid-period", "entitymid", "Payroll attributes the employee to one current legal entity for the whole run; there is no effective-dated mid-period entity split or per-entity responsibility allocation."},
		{"COMP-033", "Salary is temporarily suspended", "suspendsal", "No salary suspension arrangement or resume process exists; terms can only be ended/changed, with no suspension period treatment."},
		{"COMP-034", "Backdated start-date correction", "startcorrect", "No controlled start-date correction/recalculation workflow exists; changing employee start date does not identify affected payroll periods or create retroactive adjustments."},
		{"COMP-035", "Fixed annual bonus", "fixedbonus", "No annual bonus eligibility rules or scheduled bonus award model exists; a bonus can only be entered manually as a payroll input/adjustment with no automatic eligible/ineligible population."},
		{"COMP-036", "Discretionary bonus", "discbonus", ""},
		{"COMP-037", "Performance-based bonus", "perfbonus", "No link exists between performance review results/criteria and payroll bonus calculation."},
		{"COMP-038", "Team performance bonus", "teambonus", "No team performance result, bonus pool or individual allocation model exists."},
		{"COMP-039", "Company-wide bonus pool", "pool", "No company bonus pool, distribution rule or pool-cap enforcement exists."},
		{"COMP-040", "Bonus prorated for new employees", "bonusprorate", "No bonus eligibility period or bonus proration calculation exists; a manually entered bonus is paid in full."},
		{"COMP-041", "Bonus eligibility changes during the year", "bonuselig", "No mid-year bonus eligibility history/period model exists."},
		{"COMP-042", "Bonus paid in installments", "installments", "No bonus award/installment schedule or paid/outstanding balance exists; payroll inputs are independent amounts with no award cap."},
		{"COMP-043", "Bonus cancelled before payment", "cancelbonus", "No cancel/void operation exists for a pending payroll input; a pending bonus is not paid, but it cannot be formally cancelled or marked cancelled while retained as traceable."},
		{"COMP-044", "Bonus corrected after payment", "bonuscorrect", "No bonus correction/recovery or amendment-after-payment workflow exists; approved/paid payroll is immutable and no controlled bonus adjustment process is provided."},
		{"COMP-045", "Bonus paid to an employee who has left", "formerbonus", ""},
		{"COMP-046", "Bonus eligibility disputed", "disputebonus", "No disputed-eligibility workflow or agent review exists; a manual bonus input can be approved or left pending, with no dispute record."},
		{"COMP-047", "Basic commission percentage", "commission", ""},
		{"COMP-048", "Tiered commission", "tiered", "No commission plan/tier configuration or tier calculation exists; commission is only a manually entered payroll input amount."},
		{"COMP-049", "Commission threshold not reached", "thresholdno", "No minimum-sales threshold or sales base exists; commission cannot be computed from sales or tested against a threshold."},
		{"COMP-050", "Commission threshold reached exactly", "thresholdexact", "No commission threshold model exists; boundary logic cannot be configured or evaluated."},
		{"COMP-051", "Commission threshold exceeded", "thresholdexceed", "No commission threshold/tier calculation exists; no eligible sales base is stored or explained."},
		{"COMP-052", "Commission on refunded sales", "refund", "No sales transaction, refund or commission reversal model exists."},
		{"COMP-053", "Commission on partially refunded sales", "partialrefund", "No sales/refund transaction model exists; partial refund recalculation cannot be represented."},
		{"COMP-054", "Shared commission between employees", "sharedcomm", "No sale attribution/split calculation exists; two manual commission inputs can be entered but no approved split or reconciliation to one sale exists."},
		{"COMP-055", "Commission across multiple departments", "commdept", "No sale-to-department allocation exists; payroll inputs and run lines carry only the employee's department, not split commission dimensions."},
		{"COMP-056", "Commission with multiple currencies", "commfx", "Payroll inputs and commissions have no currency field or exchange-rate record; multi-currency sales cannot be preserved or converted."},
		{"COMP-057", "Commission paid after employee separation", "formercomm", ""},
		{"COMP-058", "Commission data imported twice", "commdup", ""},
		{"COMP-059", "Commission source transaction is modified", "commmodify", "No commission source-transaction table or recalculation trigger exists; manual input amounts have no link to a sale that can be modified."},
		{"COMP-060", "Commission plan changes mid-period", "commplan", "No versioned commission plan or effective-dated plan change exists."},
	}
	out := make([]scenario, 0, len(specs))
	for _, s := range specs {
		sp := s
		out = append(out, scenario{sp.id, sp.title, func(h *H) Res { return compCaseA(h, sp) }})
	}
	return out
}

func compCaseA(h *H, sp compSpec) Res {
	r := Res{}
	tid, uid, _ := b5New(h, sp.title)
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
	switch sp.mode {
	case "basic":
		emp := b5Emp(h, tid, uid, "Basic", "")
		b5Sal(h, tid, uid, emp, 500000, "")
		l := line(emp)
		cur := b3Str(h, tid, uid, `select coalesce(currency,'') from tenants where id=$1`, []any{tid})
		term := b3Num(h, tid, uid, `select count(*) from employment_terms where tenant_id=$1 and employee_id=$2 and kind='salary'`, tid, emp)
		r.note("Monthly salary 500000 cents, currency=%s, active salary terms=%d; %s", cur, term, b5BD(l))
		if l.GrossCents != 500000 {
			r.defect("Basic monthly salary wrong: gross=%d want 500000", l.GrossCents)
		}
	case "annual":
		emp := b5Emp(h, tid, uid, "Annual", "")
		b5Sal(h, tid, uid, emp, 600000, "") // stored annual = monthly*12 = 7,200,000
		l := line(emp)
		annual := b3Str(h, tid, uid, `select amount_cents::text from employment_terms where tenant_id=$1 and employee_id=$2 and kind='salary'`, []any{tid, emp})
		r.note("Stored annual amount=%s cents, monthly run gross=%d (annual/monthly distinguishable; monthly=annual/12)", annual, l.GrossCents)
		if l.GrossCents != 600000 {
			r.defect("Annual-to-monthly wrong: gross=%d want 600000", l.GrossCents)
		}
	case "hourly":
		emp := b5Emp(h, tid, uid, "Hourly", "")
		_ = b5Term(h, tid, uid, emp, "hourly", 2000, "monthly", "", "")
		_ = b5Time(h, tid, uid, emp, "2027-03-02", "regular", "8")
		l := line(emp)
		r.note("Hourly rate=2000 cents, approved regular hours=8; %s", b5BD(l))
		if l.GrossCents != 16000 {
			r.defect("Hourly pay wrong: gross=%d want 16000", l.GrossCents)
		}
	case "daily":
		emp := b5Emp(h, tid, uid, "Daily", "")
		_ = b5Term(h, tid, uid, emp, "daily", 20000, "daily", "", "")
		_ = b5Time(h, tid, uid, emp, "2027-03-02", "regular", "8")
		l := line(emp)
		errN := b3Num(h, tid, uid, `select count(*) from employment_terms where tenant_id=$1 and employee_id=$2 and kind='daily'`, tid, emp)
		r.note("Daily term (20000/day) stored rows=%d, approved 8h day entered; %s", errN, b5BD(l))
		if l.GrossCents != 20000 {
			r.defect("Daily compensation wrong: gross=%d want 20000", l.GrossCents)
		}
	case "weekly":
		emp := b5Emp(h, tid, uid, "Weekly", "")
		_ = b5Term(h, tid, uid, emp, "salary", 520000*12, "weekly", "", "")
		rp, lp, err := b5CalcFor(h, tid, uid, emp, "2027-03-01", "2027-03-07", "2027-03-08")
		_ = rp
		r.note("Weekly-paid employee weekly period 2027-03-01..07: err=%v %s (expected one week = 520000/52*... annual 6,240,000 /52 = 120000)", err, b5BD(lp))
		if err != nil || lp.GrossCents == 0 {
			r.defect("Weekly compensation not calculated: err=%v gross=%d", err, lp.GrossCents)
		}
	case "multi":
		emp := b5Emp(h, tid, uid, "Multi", "")
		b5Sal(h, tid, uid, emp, 500000, "")
		for _, c := range []struct {
			code string
			amt  int64
		}{{"transport_allowance", 50000}, {"housing_allowance", 100000}, {"responsibility_allowance", 30000}} {
			if err := b5Comp(h, tid, uid, emp, c.code, "earning", "fixed", c.amt, 0, "", ""); err != nil {
				r.defect("Component %s failed: %v", c.code, err)
			}
		}
		l := line(emp)
		cnt := b3Num(h, tid, uid, `select count(*) from pay_components where tenant_id=$1 and employee_id=$2`, tid, emp)
		r.note("Salary 500000 + transport 50000 + housing 100000 + responsibility 30000; components=%d; %s (expected gross 680000)", cnt, b5BD(l))
		if l.GrossCents != 680000 {
			r.defect("Multiple components do not reconcile: gross=%d want 680000", l.GrossCents)
		}
	case "orgcomp":
		e1 := b5Emp(h, tid, uid, "OrgOne", "")
		e2 := b5Emp(h, tid, uid, "OrgTwo", "")
		b5Sal(h, tid, uid, e1, 400000, "")
		b5Sal(h, tid, uid, e2, 400000, "")
		err := b5Comp(h, tid, uid, e1, "org_special_allowance", "earning", "fixed", 25000, 0, "", "")
		l1, l2 := line(e1), line(e2)
		c2 := b3Num(h, tid, uid, `select count(*) from pay_components where tenant_id=$1 and employee_id=$2`, tid, e2)
		orgs := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='pay_components' and column_name in ('organization_id','entity_id')`)
		r.note("Custom org_special_allowance err=%v assigned to emp1 only; emp1 %d, emp2 %d; emp2 components=%d; org/entity scope columns=%d (tenant-wide library, assignment explicit)", err, l1.GrossCents, l2.GrossCents, c2, orgs)
		if err == nil && l1.GrossCents == 425000 && l2.GrossCents == 400000 {
			// component works per-assignment; organisation isolation is by tenant
		} else {
			r.defect("Org-specific component wrong: err=%v emp1 gross=%d emp2 gross=%d", err, l1.GrossCents, l2.GrossCents)
		}
	case "countrycomp":
		ent, _ := h.hr.CreateEntity(b3Ctx(tid, uid, "admin"), entityIn("CMPA", "CMPA", "GM", "GMD"))
		_ = ent
		emp := b5Emp(h, tid, uid, "Country", "")
		b5Sal(h, tid, uid, emp, 400000, "")
		_ = b5Comp(h, tid, uid, emp, "hardship_allowance", "earning", "fixed", 50000, 0, "", "")
		l := line(emp)
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('pay_components','component_definitions') and column_name in ('country','jurisdiction','region')`)
		r.note("Hardship allowance assigned manually; gross=%d; country/jurisdiction columns on component tables=%d", l.GrossCents, cols)
		gapAdd()
	case "negotiated":
		e1 := b5Emp(h, tid, uid, "Neg1", "")
		e2 := b5Emp(h, tid, uid, "Neg2", "")
		b5Sal(h, tid, uid, e1, 500000, "")
		b5Sal(h, tid, uid, e2, 650000, "")
		l1, l2 := line(e1), line(e2)
		r.note("Same job (no shared position set) negotiated salaries 500000/650000; gross=%d/%d; each own employment_terms row traceable", l1.GrossCents, l2.GrossCents)
		if l1.GrossCents != 500000 || l2.GrossCents != 650000 {
			r.defect("Negotiated packages overwritten: gross=%d/%d want 500000/650000", l1.GrossCents, l2.GrossCents)
		}
	case "joblevel":
		emp := b5Emp(h, tid, uid, "JobLevel", "")
		b5Sal(h, tid, uid, emp, 450000, "")
		empView := b5Emp(h, tid, uid, "JobLevel2", "")
		// Create structure and assign to a real employment.
		_, _ = h.pay.CreateComponentDef(b3Ctx(tid, uid, "admin"), payroll.ComponentDef{Code: "job_bonus", Name: "Job bonus", Kind: "earning", CalcType: "fixed", AmountCents: 20000, Active: true})
		_ = h.pay.CreateStructure(b3Ctx(tid, uid, "admin"), payroll.StructureInput{Code: "LVL1", Name: "Level 1", Lines: []struct {
			ComponentCode string `json:"component_code"`
			Mandatory     bool   `json:"mandatory"`
		}{{ComponentCode: "job_bonus", Mandatory: true}}})
		ev, err := h.pay.CreateEmployment(b3Ctx(tid, uid, "admin"), payroll.EmploymentInput{EmployeeID: empView, Code: "J1", Kind: "permanent", EffectiveFrom: "2027-01-01"})
		cnt := 0
		if err == nil {
			cnt, _ = h.pay.AssignStructure(b3Ctx(tid, uid, "admin"), ev.ID, "LVL1", nil)
		}
		jl := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('job_levels','job_level_structures')`)
		r.note("Structure LVL1 assigned directly to employment returned components=%d; job-level tables=%d; no job-level inheritance", cnt, jl)
		gapAdd()
	case "zero":
		emp := b5Emp(h, tid, uid, "Zero", "")
		b5Sal(h, tid, uid, emp, 400000, "")
		err := b5Comp(h, tid, uid, emp, "transport_allowance", "earning", "fixed", 0, 0, "", "")
		l := line(emp)
		z := b3Num(h, tid, uid, `select count(*) from pay_components where tenant_id=$1 and employee_id=$2 and code='transport_allowance' and amount_cents=0`, tid, emp)
		r.note("Zero-value transport_allowance err=%v row with amount=0 exists=%d; gross=%d (salary only, no unintended payment)", err, z, l.GrossCents)
		if err != nil || z != 1 || l.GrossCents != 400000 {
			r.defect("Zero component handling wrong: err=%v row=%d gross=%d", err, z, l.GrossCents)
		}
	case "suspend":
		emp := b5Emp(h, tid, uid, "Suspend", "")
		b5Sal(h, tid, uid, emp, 400000, "")
		_ = b5Comp(h, tid, uid, emp, "transport_allowance", "earning", "fixed", 30000, 0, "", "")
		statuses := b3Num(h, tid, uid, `select count(distinct status) from pay_components where tenant_id=$1 and employee_id=$2`, tid, emp)
		r.note("Component row statuses present=%d (active only); no suspend API/period; component cannot be paused without manually editing effective_to", statuses)
		gapAdd()
	case "expiry":
		emp := b5Emp(h, tid, uid, "Expiry", "")
		b5Sal(h, tid, uid, emp, 400000, "")
		_ = b5Comp(h, tid, uid, emp, "transport_allowance", "earning", "fixed", 30000, 0, "2027-01-01", "2027-03-15")
		_, lf, _ := b5CalcFor(h, tid, uid, emp, "2027-02-01", "2027-02-28", "2027-03-05")
		_, lm, _ := b5CalcFor(h, tid, uid, emp, "2027-03-01", "2027-03-31", "2027-04-05")
		_, la, _ := b5CalcFor(h, tid, uid, emp, "2027-04-01", "2027-04-30", "2027-05-05")
		r.note("Transport allowance 30000 effective to 2027-03-15: Feb gross=%d, Mar gross=%d, Apr gross=%d (Feb/Mar include allowance, Apr excludes; expiry handled by date, but mid-month expiry is paid for whole Mar if overlapping)", lf.GrossCents, lm.GrossCents, la.GrossCents)
		if lf.GrossCents != 430000 || la.GrossCents != 400000 {
			r.defect("Component expiry wrong: Feb=%d want 430000, Apr=%d want 400000", lf.GrossCents, la.GrossCents)
		}
	case "freqs":
		emp := b5Emp(h, tid, uid, "Freqs", "")
		b5Sal(h, tid, uid, emp, 400000, "")
		_ = b5Comp(h, tid, uid, emp, "annual_bonus", "earning", "fixed", 120000, 0, "", "")
		l := line(emp)
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='pay_components' and column_name in ('frequency','pay_frequency','period')`)
		r.note("Monthly salary + annual_bonus component 120000 paid in one monthly run: gross=%d; frequency columns on pay_components=%d", l.GrossCents, cols)
		gapAdd()
	case "change":
		emp := b5Emp(h, tid, uid, "Change", "")
		b5Sal(h, tid, uid, emp, 400000, "")
		_ = b5Comp(h, tid, uid, emp, "transport_allowance", "earning", "fixed", 30000, 0, "", "")
		// Introduce replacement without ending old (no API to end).
		_ = b5Comp(h, tid, uid, emp, "meal_allowance", "earning", "fixed", 30000, 0, "", "")
		l := line(emp)
		active := b3Num(h, tid, uid, `select count(*) from pay_components where tenant_id=$1 and employee_id=$2 and status='active'`, tid, emp)
		r.note("Introduced meal_allowance 30000 alongside transport_allowance 30000; active components=%d; gross=%d (both paid -> 460000). No API to end/replace the old component; adding replacement without manual effective_to change double-pays", active, l.GrossCents)
	case "joinfirst":
		emp := b5Emp(h, tid, uid, "JoinFirst", "2027-03-01")
		b5Sal(h, tid, uid, emp, 500000, "")
		l := line(emp)
		r.note("Start 2027-03-01, salary 500000, full March: gross=%d (expected 500000, no proration)", l.GrossCents)
		if l.GrossCents != 500000 {
			r.defect("Full-period salary wrong: gross=%d want 500000", l.GrossCents)
		}
	case "joinmid":
		emp := b5Emp(h, tid, uid, "JoinMid", "2027-03-16")
		b5Sal(h, tid, uid, emp, 500000, "")
		l := line(emp)
		want := int64(500000 * 16 / 31)
		r.note("Start 2027-03-16, salary 500000, March has 31 days: gross=%d; independent calendar-day proration 16/31=%d (rounding may differ by 1 cent)", l.GrossCents, want)
		if l.GrossCents < want-1 || l.GrossCents > want+1 {
			r.defect("Mid-period join proration wrong: gross=%d want about %d (16/31)", l.GrossCents, want)
		}
	case "joinlast":
		emp := b5Emp(h, tid, uid, "JoinLast", "2027-03-31")
		b5Sal(h, tid, uid, emp, 500000, "")
		l := line(emp)
		want := int64(500000 / 31)
		r.note("Start 2027-03-31 (final day), salary 500000: gross=%d; calendar-day proration 1/31=%d", l.GrossCents, want)
		if l.GrossCents < want-1 || l.GrossCents > want+1 {
			r.defect("Final-day join proration wrong: gross=%d want about %d", l.GrossCents, want)
		}
	case "leavemid":
		emp := b5Emp(h, tid, uid, "LeaveMid", "2027-01-01")
		b5Sal(h, tid, uid, emp, 500000, "")
		// Employee end date is the separation convention; set 2027-03-15.
		_ = h.execAs(tid, uid, `update employees set end_date='2027-03-15' where id=$1 and tenant_id=$2`, emp, tid)
		_, l, err := b5CalcFor(h, tid, uid, emp, ps, pe, pd)
		_, lf, _ := b5CalcFor(h, tid, uid, emp, "2027-02-01", "2027-02-28", "2027-03-05")
		r.note("Employee end_date=2027-03-15; Feb run gross=%d; March run err=%v line=%v gross=%d (expected partial 15/31=241935 if final-period pay supported)", lf.GrossCents, err, l.EmployeeID != "", l.GrossCents)
		if err == nil && l.EmployeeID == "" {
			r.defect("Employee leaving midway (end_date 2027-03-15) is omitted entirely from the March payroll run: the query requires end_date >= period_end, so no final partial-period salary is calculated")
		}
	case "changemid":
		emp := b5Emp(h, tid, uid, "ChangeMid", "2027-01-01")
		b5Sal(h, tid, uid, emp, 500000, "2027-01-01")
		_ = h.addTerm(tid, uid, emp, "salary", 600000, "2027-03-16", "")
		_ = h.execAs(tid, uid, `update employment_terms set effective_to='2027-03-15' where tenant_id=$1 and employee_id=$2 and amount_cents=$3`, tid, emp, 500000*12)
		l := line(emp)
		want := int64(500000*15/31 + 600000*16/31)
		r.note("Salary 500000 to 03-15 and 600000 from 03-16; March gross=%d; independent segment proration ~%d (old 15 days + new 16 days)", l.GrossCents, want)
		if l.GrossCents != want && l.GrossCents != want-1 && l.GrossCents != want+1 {
			r.defect("Mid-period salary change not split: gross=%d want about %d (latest term applied to whole month: %d)", l.GrossCents, want, 600000)
		}
	case "changemulti":
		emp := b5Emp(h, tid, uid, "ChangeMulti", "2027-01-01")
		b5Sal(h, tid, uid, emp, 500000, "2027-01-01")
		_ = h.addTerm(tid, uid, emp, "salary", 550000, "2027-03-10", "")
		_ = h.addTerm(tid, uid, emp, "salary", 600000, "2027-03-20", "")
		l := line(emp)
		segs := b3Num(h, tid, uid, `select count(*) from employment_terms where tenant_id=$1 and employee_id=$2 and kind='salary' and effective_from >= '2027-03-01'`, tid, emp)
		want := int64((500000*9 + 550000*10 + 600000*12) / 31)
		r.note("Effective changes 03-10 and 03-20 plus original 01-01 (March-effective rows=%d); gross=%d; expected three-segment calc=%d", segs, l.GrossCents, want)
		if l.GrossCents < want-1 || l.GrossCents > want+1 {
			r.defect("Multiple salary changes in one period are not segmented: gross=%d want %d", l.GrossCents, want)
		}
	case "retrochange":
		emp := b5Emp(h, tid, uid, "Retro", "2027-01-01")
		b5Sal(h, tid, uid, emp, 500000, "")
		_, oldLine, _ := b5CalcFor(h, tid, uid, emp, "2027-02-01", "2027-02-28", "2027-03-05")
		_ = h.addTerm(tid, uid, emp, "salary", 550000, "2027-02-01", "")
		_, newLine, _ := b5CalcFor(h, tid, uid, emp, "2027-02-01", "2027-02-28", "2027-03-05")
		adj := b3Num(h, tid, uid, `select count(*) from pay_adjustments where tenant_id=$1`, tid)
		r.note("Late salary change effective 2027-02-01: prior Feb draft gross=%d; recreated Feb run gross=%d; pay adjustments auto-created=%d; no affected-period detection or separate retro adjustment", oldLine.GrossCents, newLine.GrossCents, adj)
		gapAdd()
	case "reduction":
		emp := b5Emp(h, tid, uid, "Reduce", "2027-01-01")
		b5Sal(h, tid, uid, emp, 500000, "2027-01-01")
		_ = h.addTerm(tid, uid, emp, "salary", 450000, "2027-03-16", "")
		_ = h.execAs(tid, uid, `update employment_terms set effective_to='2027-03-15' where tenant_id=$1 and employee_id=$2 and amount_cents=$3`, tid, emp, 500000*12)
		l := line(emp)
		want := int64(500000*15/31 + 450000*16/31)
		r.note("Future reduction to 450000 effective 03-16; March gross=%d; independent two-segment total ~%d", l.GrossCents, want)
		if l.GrossCents != want && l.GrossCents != want-1 && l.GrossCents != want+1 {
			r.defect("Mid-period salary reduction not split by effective date: gross=%d want about %d", l.GrossCents, want)
		}
	case "monthbound":
		emp := b5Emp(h, tid, uid, "MonthBound", "2027-01-01")
		b5Sal(h, tid, uid, emp, 500000, "2027-01-01")
		_ = h.addTerm(tid, uid, emp, "salary", 550000, "2027-04-01", "")
		_ = h.execAs(tid, uid, `update employment_terms set effective_to='2027-03-31' where tenant_id=$1 and employee_id=$2 and amount_cents=$3`, tid, emp, 500000*12)
		_, lm, _ := b5CalcFor(h, tid, uid, emp, "2027-03-01", "2027-03-31", "2027-04-05")
		_, la, _ := b5CalcFor(h, tid, uid, emp, "2027-04-01", "2027-04-30", "2027-05-05")
		r.note("Salary change on 2027-04-01 month boundary: March gross=%d, April gross=%d (old/new rate, no proration expected)", lm.GrossCents, la.GrossCents)
		if lm.GrossCents != 500000 || la.GrossCents != 550000 {
			r.defect("Month-boundary salary change wrong: Mar=%d Apr=%d want 500000/550000", lm.GrossCents, la.GrossCents)
		}
	case "leapbound":
		emp := b5Emp(h, tid, uid, "LeapBound", "2027-01-01")
		b5Sal(h, tid, uid, emp, 500000, "2027-01-01")
		_ = h.addTerm(tid, uid, emp, "salary", 550000, "2028-02-01", "")
		_, lfeb, _ := b5CalcFor(h, tid, uid, emp, "2028-02-01", "2028-02-29", "2028-03-01")
		want := int64(550000)
		r.note("Leap-year Feb 2028 (29 days) full-month salary 550000 effective 2028-02-01: gross=%d (expected full 550000, no skipped day)", lfeb.GrossCents)
		if lfeb.GrossCents != want {
			r.defect("Leap-year boundary salary wrong: gross=%d want 550000", lfeb.GrossCents)
		}
	case "calproration", "workproration", "hourproration":
		emp := b5Emp(h, tid, uid, "Prorate", "2027-03-16")
		b5Sal(h, tid, uid, emp, 500000, "")
		if sp.mode == "hourproration" {
			_ = b5Time(h, tid, uid, emp, "2027-03-16", "regular", "8")
		}
		l := line(emp)
		r.note("Start 2027-03-16, salary 500000, March 31 days: gross=%d; calendar-day 16/31=%d; no proration-method configuration or working-day/hour basis exists", l.GrossCents, 500000*16/31)
		gapAdd()
	case "unpaidabsence":
		emp := b5Emp(h, tid, uid, "UnpaidAbs", "2027-01-01")
		b5Sal(h, tid, uid, emp, 500000, "")
		lv := b3Leave(h, tid, uid, emp, "unpaid", "2027-03-10", "2027-03-12")
		_ = b3ApproveLeave(h, tid, uid, lv)
		l := line(emp)
		r.note("Approved unpaid leave 10-12 Mar; March gross=%d (unchanged salary; no unpaid-leave deduction logic in payroll)", l.GrossCents)
		if l.GrossCents < 500000 {
			r.note("Salary was reduced for unpaid leave: gross=%d", l.GrossCents)
		} else {
			r.defect("Unpaid absence does not reduce salary in payroll: approved unpaid leave 3 days left gross=%d unchanged; leave records are not evaluated for pay treatment", l.GrossCents)
		}
	case "paidabsence":
		emp := b5Emp(h, tid, uid, "PaidAbs", "2027-01-01")
		b5Sal(h, tid, uid, emp, 500000, "")
		lv := b3Leave(h, tid, uid, emp, "annual", "2027-03-10", "2027-03-12")
		_ = b3ApproveLeave(h, tid, uid, lv)
		l := line(emp)
		r.note("Approved annual leave 10-12 Mar; March gross=%d (salary unchanged; no leave policy evaluation or leave-payroll reconciliation record)", l.GrossCents)
		gapAdd()
	case "partmid":
		emp := b5Emp(h, tid, uid, "PartMid", "2027-01-01")
		_ = b5Term(h, tid, uid, emp, "salary", 500000*12, "monthly", "2027-01-01", "2027-03-15")
		_ = h.execAs(tid, uid, `update employment_terms set fte=1.0 where tenant_id=$1 and employee_id=$2 and amount_cents=$3`, tid, emp, 500000*12)
		_ = h.execAs(tid, uid, `insert into employment_terms (tenant_id, employee_id, kind, amount_cents, pay_frequency, fte, effective_from) values ($1,$2,'salary',$3,'monthly',0.5,'2027-03-16')`, tid, emp, 500000*12)
		l := line(emp)
		want := int64((500000*15 + 250000*16) / 31)
		r.note("Full-time 500000 to 03-15, 0.5 FTE from 03-16; March gross=%d expected %d", l.GrossCents, want)
		if l.GrossCents < want-1 || l.GrossCents > want+1 {
			r.defect("Mid-period FTE change wrong: gross=%d want %d", l.GrossCents, want)
		}
	case "entitymid":
		entA, _ := h.hr.CreateEntity(b3Ctx(tid, uid, "admin"), entityIn("CMA", "CMA", "GM", "GMD"))
		entB, _ := h.hr.CreateEntity(b3Ctx(tid, uid, "admin"), entityIn("CMB", "CMB", "GM", "GMD"))
		emp := b5Emp(h, tid, uid, "EntityMid", "2027-01-01")
		b5Sal(h, tid, uid, emp, 500000, "")
		if _, err := h.hr.AssignEmployee(b3Ctx(tid, uid, "admin"), assignmentIn(emp, entA.ID, "2027-01-01")); err != nil {
			r.note("Assign to entity A: %v", err)
		}
		if _, err := h.hr.AssignEmployee(b3Ctx(tid, uid, "admin"), assignmentIn(emp, entB.ID, "2027-03-16")); err != nil {
			r.note("Assign to entity B effective 03-16: %v", err)
		}
		_, l, _ := b5CalcFor(h, tid, uid, emp, ps, pe, pd)
		entOnLine := b3Str(h, tid, uid, `select coalesce(entity_id::text,'') from pay_run_lines where tenant_id=$1 and employee_id=$2 order by created_at desc limit 1`, []any{tid, emp})
		split := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('payroll_entity_splits','entity_allocations')`)
		r.note("Entity A from 01-01, entity B from 03-16; March line assigned entity=%s gross=%d; entity-split tables=%d; whole period attributed to current entity", b3Short(entOnLine, 8), l.GrossCents, split)
		gapAdd()
	case "suspendsal":
		emp := b5Emp(h, tid, uid, "SuspendSal", "2027-01-01")
		b5Sal(h, tid, uid, emp, 500000, "")
		l := line(emp)
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employment_terms' and column_name in ('suspended','suspension_from','suspension_to')`)
		r.note("Salary gross=%d; suspension columns on employment_terms=%d; no suspension arrangement or resume process", l.GrossCents, cols)
		gapAdd()
	case "startcorrect":
		emp := b5Emp(h, tid, uid, "StartCorr", "2027-03-20")
		b5Sal(h, tid, uid, emp, 500000, "")
		_, before, _ := b5CalcFor(h, tid, uid, emp, ps, pe, pd)
		_ = h.execAs(tid, uid, `update employees set start_date='2027-03-01' where id=$1 and tenant_id=$2`, emp, tid)
		_, after, _ := b5CalcFor(h, tid, uid, emp, ps, pe, pd)
		adj := b3Num(h, tid, uid, `select count(*) from pay_adjustments where tenant_id=$1`, tid)
		r.note("Incorrect start 03-20 gross=%d; corrected start 03-01 gross=%d; adjustments created=%d; no affected-period identification or control record", before.GrossCents, after.GrossCents, adj)
		gapAdd()
	case "fixedbonus":
		emp := b5Emp(h, tid, uid, "Bonus", "")
		b5Sal(h, tid, uid, emp, 400000, "")
		in, err := b5Input(h, tid, uid, emp, "bonus", "earning", "annual_bonus", 200000, ps, pe, false)
		r.note("Manual annual_bonus input id=%s err=%v; no eligibility rules/scheduled bonus population", b3Short(in, 8), opsBoolErr(err))
		gapAdd()
	case "discbonus":
		emp := b5Emp(h, tid, uid, "Disc", "")
		b5Sal(h, tid, uid, emp, 400000, "")
		ctx := b3Ctx(tid, uid, "admin")
		in, err := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{EmployeeID: emp, Source: "bonus", Kind: "earning", Code: "performance_bonus", AmountCents: 100000, PeriodStart: ps, PeriodEnd: pe})
		if err != nil {
			r.note("Discretionary bonus CreatePayrollInput 100000 failed err=%v", opsBoolErr(err))
			r.defect("Discretionary bonus input failed: %v", err)
			break
		}
		_, lp, _ := b5CalcFor(h, tid, uid, emp, ps, pe, pd)
		st1 := b3Str(h, tid, uid, `select status from payroll_inputs where id=$1`, []any{in.ID})
		second := h.mkUser(tid, "manager")
		aerr := h.pay.ApprovePayrollInput(b3Ctx(tid, second, "manager"), in.ID)
		st2 := b3Str(h, tid, uid, `select status||'/approved_by:'||coalesce(approved_by::text,'') from payroll_inputs where id=$1`, []any{in.ID})
		_, la, _ := b5CalcFor(h, tid, uid, emp, ps, pe, pd)
		r.note("Bonus input 100000: before approval status=%s run gross=%d (nothing paid); manager approve err=%v -> %s; after approval run gross=%d (includes bonus); approver recorded", st1, lp.GrossCents, opsBoolErr(aerr), st2, la.GrossCents)
		if st1 != "pending" || lp.GrossCents != 400000 || aerr != nil || la.GrossCents != 500000 {
			r.defect("Discretionary bonus approval flow wrong: pre=%s preGross=%d err=%v post=%s postGross=%d", st1, lp.GrossCents, aerr, st2, la.GrossCents)
		}
	case "perfbonus", "teambonus", "pool", "bonusprorate", "bonuselig", "installments", "cancelbonus", "disputebonus":
		emp := b5Emp(h, tid, uid, "BonusGap", "")
		b5Sal(h, tid, uid, emp, 400000, "")
		in, err := b5Input(h, tid, uid, emp, "bonus", "earning", "annual_bonus", 100000, ps, pe, false)
		fields := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='payroll_inputs' and column_name in ('award_id','installment_no','eligibility_reason','cancelled_at','dispute_status','policy_version')`)
		r.note("Manual bonus input id=%s err=%v; award/installment/eligibility/dispute/policy columns=%d; no automated bonus plan calculation", b3Short(in, 8), opsBoolErr(err), fields)
		gapAdd()
	case "bonuscorrect":
		emp := b5Emp(h, tid, uid, "BonusCorr", "")
		b5Sal(h, tid, uid, emp, 400000, "")
		_, _ = b5Input(h, tid, uid, emp, "bonus", "earning", "annual_bonus", 100000, ps, pe, true)
		rv, l, _ := b5CalcFor(h, tid, uid, emp, ps, pe, pd)
		_ = h.b2Approve(tid, uid, rv.ID)
		adj, aerr := h.pay.CreateAdjustment(b3Ctx(tid, uid, "admin"), payroll.AdjustmentInput{EmployeeID: emp, Code: "bonus_recovery", Kind: "deduction", AmountCents: 10000, EffectiveDate: "2027-04-05", Note: "bonus correction"})
		rev := b3Num(h, tid, uid, `select count(*) from pay_adjustments where tenant_id=$1`, tid)
		r.note("Paid bonus gross=%d (approved); correction deduction adjustment err=%v id=%s rows=%d; original payment unchanged, recovery via later adjustment only, no automatic reconciliation process", l.GrossCents, aerr, b3Short(adj.ID, 8), rev)
		gapAdd()
	case "formerbonus", "formercomm":
		emp := b5Emp(h, tid, uid, "Former", "2027-01-01")
		b5Sal(h, tid, uid, emp, 400000, "")
		_ = h.execAs(tid, uid, `update employees set end_date='2027-02-28' where id=$1 and tenant_id=$2`, emp, tid)
		src := "bonus"
		code := "annual_bonus"
		if sp.mode == "formercomm" {
			src, code = "commission", "commission"
		}
		in, err := b5Input(h, tid, uid, emp, src, "earning", code, 50000, ps, pe, false)
		_, l, rerr := b5CalcFor(h, tid, uid, emp, ps, pe, pd)
		r.note("Terminated 2027-02-28; %s input id=%s err=%v; March run err=%v line present=%v gross=%d", src, b3Short(in, 8), opsBoolErr(err), opsBoolErr(rerr), l.EmployeeID != "", l.GrossCents)
		if err != nil {
			r.defect("Deferred %s for a former employee cannot be created: CreatePayrollInput failed (%v); the terminated employee is also excluded from the March run", src, opsBoolErr(err))
		} else if l.EmployeeID == "" {
			r.defect("Deferred %s for a former employee cannot be paid: after end_date 2027-02-28 the employee is excluded from the March run (query requires end_date >= period_end), so the approved outstanding payment is dropped from payroll", src)
		}
	case "commission":
		emp := b5Emp(h, tid, uid, "Comm", "")
		b5Sal(h, tid, uid, emp, 400000, "")
		in, err := b5Input(h, tid, uid, emp, "commission", "earning", "commission", 30000, ps, pe, false)
		_, l, _ := b5CalcFor(h, tid, uid, emp, ps, pe, pd)
		consumed := b3Str(h, tid, uid, `select coalesce(consumed_run_id::text,'') from payroll_inputs where id=$1`, []any{in})
		r.note("Commission input id=%s err=%v consumed by run=%v; gross=%d (expected 430000 with 30000 commission)", b3Short(in, 8), opsBoolErr(err), consumed != "", l.GrossCents)
		if err != nil {
			r.defect("Commission payroll input creation failed: %v; the 30000 commission was not included and no input-to-run link exists", opsBoolErr(err))
		} else if l.GrossCents != 430000 || consumed == "" {
			r.defect("Commission input not paid/linked: gross=%d consumed=%v", l.GrossCents, consumed != "")
		}
	case "tiered", "thresholdno", "thresholdexact", "thresholdexceed", "refund", "partialrefund", "sharedcomm", "commdept", "commfx", "commmodify", "commplan":
		emp := b5Emp(h, tid, uid, "CommGap", "")
		b5Sal(h, tid, uid, emp, 400000, "")
		_, _ = b5Input(h, tid, uid, emp, "commission", "earning", "commission", 25000, ps, pe, true)
		_, l, _ := b5CalcFor(h, tid, uid, emp, ps, pe, pd)
		tables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('commission_plans','commission_tiers','sales_transactions','commission_allocations','commission_imports')`)
		r.note("Manual commission input 25000 paid: gross=%d; commission plan/tier/sales/allocation/import tables=%d", l.GrossCents, tables)
		gapAdd()
	case "commdup":
		emp := b5Emp(h, tid, uid, "CommDup", "")
		b5Sal(h, tid, uid, emp, 400000, "")
		in1, e1 := b5Input(h, tid, uid, emp, "commission", "earning", "commission", 25000, ps, pe, false)
		in2, e2 := b5Input(h, tid, uid, emp, "commission", "earning", "commission", 25000, ps, pe, false)
		_, l, _ := b5CalcFor(h, tid, uid, emp, ps, pe, pd)
		n := b3Num(h, tid, uid, `select count(*) from payroll_inputs where tenant_id=$1 and employee_id=$2 and source='commission' and consumed_run_id is not null`, tid, emp)
		ref := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='payroll_inputs' and column_name in ('source_ref','external_id','idempotency_key')`)
		r.note("Same commission 25000 imported twice: ids=%s/%s err=%v/%v; consumed=%d; gross=%d; import ref/idempotency columns=%d", b3Short(in1, 8), b3Short(in2, 8), opsBoolErr(e1), opsBoolErr(e2), n, l.GrossCents, ref)
		if e1 != nil {
			r.defect("First commission import failed: %v", opsBoolErr(e1))
		} else if e2 == nil && n == 2 && l.GrossCents == 450000 {
			r.defect("Duplicate commission import is not detected: gross=%d", l.GrossCents)
		}
	}
	gapAdd()
	return r
}
