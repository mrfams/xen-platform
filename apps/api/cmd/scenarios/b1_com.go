package main

import (
	"fmt"

	"xeem/api/internal/app"
	"xeem/api/internal/hr"
	"xeem/api/internal/httpx"
	"xeem/api/internal/payroll"
)

func comScenarios() []scenario {
	return []scenario{
		{"COM-001", "Foreign employee, multiple jobs and departmental allowances", com001},
		{"COM-002", "Hospital employee with changing employment conditions", com002},
		{"COM-003", "Multinational employee with a mid-period transfer", com003},
		{"COM-004", "Acquisition with incomplete employee records", com004},
		{"COM-005", "Employee has multiple simultaneous changes", com005},
		{"COM-006", "Employee termination while multiple arrangements remain active", com006},
		{"COM-007", "Shared HR team with restricted subsidiary access", com007},
		{"COM-008", "Organisation has no formal employee categories", com008},
	}
}

func com001(h *H) Res {
	r := Res{}
	tid := h.newTenant("Foreign Multi Job", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	d1, _ := h.hr.CreateDepartment(ctx, "Administration", "ADM", "")
	d2, _ := h.hr.CreateDepartment(ctx, "Teaching", "TCH", "")
	e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Foreign", LastName: "Lecturer", DepartmentID: d1.ID, WorkerType: "employee"})
	h.hr.UpdateEmployeeRecord(ctx, e.ID, map[string]any{"nationality": "NG", "work_permit_ref": "WP-777", "work_permit_expiry": "2026-02-15"})
	// Two jobs, each in its own department with its own term.
	j2, err := h.pay.CreateEmployment(ctx, payroll.EmploymentInput{EmployeeID: e.ID, Code: "LECT", Kind: "part_time", Label: "Lecturer", EffectiveFrom: "2026-01-01"})
	if err != nil {
		r.defect("CreateEmployment: %v", err)
	}
	h.addTerm(tid, uid, e.ID, "salary", 4000000, "2026-01-01", "")
	h.exec(tid, uid, `insert into employment_terms (tenant_id, employee_id, employment_id, kind, amount_cents, pay_frequency, effective_from)
		values ($1,$2,$3,'salary',24000000,'monthly','2026-01-01')`, tid, e.ID, j2.ID)
	// Two departmental allowances: admin allowance on d1, teaching allowance on department target d2 linked to job2's dept? The employee has only one department column; assign job-specific dept via employment.
	h.exec(tid, uid, `update employments set department_id=$2, location='GM' where id=$1`, j2.ID, d2.ID)
	h.pay.EnsureLibrary(ctx)
	h.pay.CreateComponentDef(ctx, payroll.ComponentDef{Code: "admin_allow", Name: "Admin allowance", Kind: "earning", CalcType: "fixed", AmountCents: 40000})
	h.pay.CreateComponentDef(ctx, payroll.ComponentDef{Code: "teach_allow", Name: "Teaching allowance", Kind: "earning", CalcType: "fixed", AmountCents: 25000})
	for code, comp := range map[string]string{"ST_ADM": "admin_allow", "ST_TCH": "teach_allow"} {
		lines := []struct {
			ComponentCode string `json:"component_code"`
			Mandatory     bool   `json:"mandatory"`
		}{{ComponentCode: comp, Mandatory: true}}
		h.pay.CreateStructure(ctx, payroll.StructureInput{Code: code, Name: code, Lines: lines})
	}
	h.pay.AssignStructureToTarget(ctx, payroll.StructureTargetInput{StructureCode: "ST_ADM", TargetType: "department", TargetID: d1.ID})
	h.pay.AssignStructureToTarget(ctx, payroll.StructureTargetInput{StructureCode: "ST_TCH", TargetType: "department", TargetID: d2.ID})
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("Payroll for a foreign employee with two jobs fails to calculate: %v (pay_run_lines insert omits employment_id -> collides with pay_run_lines_primary_uniq). Salary duplication and per-job allowances could not be evaluated", err)
		h.hr.RunHRMonitors(ctx)
		alerts := h.countAs(tid, uid, `select count(*) from ops_alerts where tenant_id=$1 and (kind ilike '%permit%' or message ilike '%permit%')`, tid)
		if alerts == 0 {
			r.defect("Work authorization expiring 2026-02-15 raised no alert (expiry stored on the employee but no monitor checks it)")
		}
		return r
	}
	l, ok := findLine(run, e.ID)
	if !ok {
		r.defect("employee missing from payroll")
		return r
	}
	// Expected no duplicate salary: two jobs 4,000,000 + 2,000,000 = 6,000,000; allowances: admin 40,000 (job1 dept) and teaching 25,000 (job2 dept).
	totalGross := sumLinesFor(run, e.ID)
	r.note("Foreign worker with 2 jobs: %d line(s), total gross=%d, first line gross=%d, breakdown=%s", countLinesFor(run, e.ID), totalGross, l.GrossCents, trunc(fmt.Sprintf("%v", l.Breakdown), 300))
	if totalGross != 6065000 {
		r.defect("Total gross %d does not match 4,000,000 + 2,000,000 + allowances 40,000 + 25,000 (expected 6,065,000)", totalGross)
	}
	// Near-expiry permit: no alert.
	h.hr.RunHRMonitors(ctx)
	alerts := h.countAs(tid, uid, `select count(*) from ops_alerts where tenant_id=$1 and (kind ilike '%permit%' or message ilike '%permit%')`, tid)
	if alerts == 0 {
		r.defect("Work authorization expiring 2026-02-15 raised no alert (expiry field stored but no monitor)")
	}
	// Statutory assumption: nationality NG does not alter GM pack.
	r.note("Tax calculated with the tenant GM pack regardless of nationality NG / jurisdiction attribute (none set)")
	return r
}

func com002(h *H) Res {
	r := Res{}
	tid := h.newTenant("Hospital", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	wardA, _ := h.hr.CreateDepartment(ctx, "Ward A", "WARDA", "")
	wardB, _ := h.hr.CreateDepartment(ctx, "Ward B", "WARDB", "")
	nurse, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Nurse", LastName: "Joy", DepartmentID: wardA.ID, WorkerType: "employee"})
	h.addTerm(tid, uid, nurse.ID, "salary", 5000000, "2026-01-01", "")
	// Approved salary adjustment effective 2026-01-16 (mid-month): new term.
	h.addTerm(tid, uid, nurse.ID, "salary", 5600000, "2026-01-16", "")
	// Rotating shifts: time entries across the month including night/weekend.
	for d := 1; d <= 20; d++ {
		date := fmt.Sprintf("2026-01-%02d", d)
		kind := "regular"
		if d%5 == 0 {
			kind = "night"
		}
		h.hr.AddTimeEntry(ctx, nurse.ID, date, kind, "8", "rotating", "approved")
	}
	// Approved unpaid leave for 3 days mid-month.
	lvID, _ := h.hr.CreateLeave(ctx, nurse.ID, "unpaid", "2026-01-12", "2026-01-14")
	h.hr.DecideLeave(ctx, lvID, true)
	// Shift allowance component.
	h.pay.EnsureLibrary(ctx)
	h.pay.CreateComponentDef(ctx, payroll.ComponentDef{Code: "shift_allow2", Name: "Shift allowance", Kind: "earning", CalcType: "fixed", AmountCents: 30000})
	lines := []struct {
		ComponentCode string `json:"component_code"`
		Mandatory     bool   `json:"mandatory"`
	}{{ComponentCode: "shift_allow2", Mandatory: true}}
	h.pay.CreateStructure(ctx, payroll.StructureInput{Code: "NURSE_PKG", Name: "Nurse package", Lines: lines})
	// Assign structure to employee target.
	h.pay.AssignStructureToTarget(ctx, payroll.StructureTargetInput{StructureCode: "NURSE_PKG", TargetType: "employee", TargetID: nurse.ID})
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc run: %v", err)
		return r
	}
	l, ok := findLine(run, nurse.ID)
	if !ok {
		r.defect("nurse missing from payroll")
		return r
	}
	r.note("Nurse Jan: gross=%d tax=%d dept=%s breakdown=%s", l.GrossCents, taxOf(l), l.DepartmentID[:8], trunc(fmt.Sprintf("%v", l.Breakdown), 350))
	// Mid-period department change to Ward B effective 2026-01-16.
	_, _ = h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: nurse.ID, DepartmentID: wardB.ID, EffectiveFrom: "2026-01-16"})
	run2, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err == nil {
		l2, _ := findLine(run2, nurse.ID)
		r.note("After assigning Ward B effective Jan 16, recalculated Jan line: gross=%d dept=%s", l2.GrossCents, l2.DepartmentID[:8])
		if l2.GrossCents != l.GrossCents {
			r.defect("Department change (no salary change) altered January gross from %d to %d", l.GrossCents, l2.GrossCents)
		}
		if l2.DepartmentID == wardB.ID {
			r.defect("Mid-month department change puts the entire month's cost in Ward B (effective date Jan 16 ignored; no split between Ward A and Ward B)")
		}
	}
	// Salary adjustment mid-month: does the January gross prorate 15 days at 5,000,000 and 16 days at 5,600,000?
	expectProrata := int64(5000000*15/31) + int64(5600000*16/31)
	if l.GrossCents == 5600000 || l.GrossCents == 5000000 {
		r.defect("Mid-month salary adjustment is not prorated: January gross=%d uses a single full-month salary instead of ~%d (15 days @5,000,000 + 16 days @5,600,000). Payroll picks one effective term for the whole period", l.GrossCents, expectProrata)
	} else {
		r.note("Jan gross compared with prorated estimate %d", expectProrata)
	}
	// Leave treatment: unpaid leave deduction check by running a second nurse without leave.
	control, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Nurse", LastName: "NoLeave", DepartmentID: wardA.ID})
	h.addTerm(tid, uid, control.ID, "salary", 5000000, "2026-01-01", "")
	run3, _ := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	lc, _ := findLine(run3, control.ID)
	r.note("Control nurse (no leave, no shifts, same salary): gross=%d (expected 5,000,000)", lc.GrossCents)
	// Clean mid-month salary adjustment check (no other activity): 5,000,000 for 15 days then 5,600,000 for 16 days.
	adj, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Nurse", LastName: "Adj", DepartmentID: wardA.ID})
	h.addTerm(tid, uid, adj.ID, "salary", 5000000, "2026-01-01", "")
	h.addTerm(tid, uid, adj.ID, "salary", 5600000, "2026-01-16", "")
	run4, err4 := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err4 == nil {
		la, _ := findLine(run4, adj.ID)
		r.note("Mid-month salary adjustment employee (no leave/shifts): Jan gross=%d; prorated expectation is %d (15 days @5,000,000 + 16 days @5,600,000)", la.GrossCents, expectProrata)
		if la.GrossCents != expectProrata {
			r.defect("Mid-month salary adjustment is not prorated: January pays %d using only the later term (or one term) instead of %d for the two effective-dated salary terms", la.GrossCents, expectProrata)
		}
	}
	return r
}

func com003(h *H) Res {
	r := Res{}
	tid := h.newTenant("Transfer Loan Co", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	gmE, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "GM", Name: "GM Entity", Country: "GM", Currency: "GMD"})
	ngE, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "NG", Name: "NG Entity", Country: "NG", Currency: "NGN"})
	e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Trans", LastName: "Loan", LegalEntityID: gmE.ID})
	h.addTerm(tid, uid, e.ID, "salary", 7000000, "2026-01-01", "")
	// Outstanding employee loan: principal 1,000,000, 200,000 per period.
	h.exec(tid, uid, `insert into employee_loans (tenant_id, employee_id, code, principal_cents, per_period_cents, effective_from, status)
		values ($1,$2,'LOAN1',1000000,200000,'2026-01-01','active')`, tid, e.ID)
	h.installPack(tid, uid, "gm/2026")
	loanOf := func(l payroll.LineView) int64 {
		if m, ok := l.Breakdown.(map[string]any); ok {
			switch v := m["loan_recovery_cents"].(type) {
			case int64:
				return v
			case float64:
				return int64(v)
			}
		}
		return -1
	}
	jan, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("Jan run: %v", err)
		return r
	}
	lj, _ := findLine(jan, e.ID)
	r.note("Jan (GM): gross=%d, statutory=%d, net=%d, loan recovery implied by net=%d", lj.GrossCents, taxOf(lj), lj.NetCents, loanOf(lj))
	if loanOf(lj) == 0 {
		r.defect("Employee loan with per_period_cents=200000 is not recovered at all (implied loan recovery = 0): loadLoans uses coalesce(fixed_cents, per_period_cents, 0) but fixed_cents is NOT NULL DEFAULT 0, so the per-period amount is never used")
	}
	// Now configure fixed_cents and verify recovery behaviour across months.
	h.exec(tid, uid, `update employee_loans set fixed_cents=200000 where tenant_id=$1 and employee_id=$2 and code='LOAN1'`, tid, e.ID)
	// Mid-period transfer to NG entity with a different allowance effective 2026-01-16 and currency NGN.
	h.pay.AssignStructureToTarget(ctx, payroll.StructureTargetInput{StructureCode: "X", TargetType: "employee", TargetID: e.ID})
	_, errA := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: e.ID, EntityID: ngE.ID, EffectiveFrom: "2026-01-16"})
	if errA != nil {
		r.defect("AssignEmployee transfer: %v", errA)
	}
	if err := h.installPack(tid, uid, "ng/2026"); err != nil {
		r.note("install ng pack: %v", err)
	}
	jan2, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("Jan recalculated after transfer: %v", err)
		return r
	}
	lj2, _ := findLine(jan2, e.ID)
	r.note("Recalculated Jan after installing NG pack and transfer: currency=%q tax=%d loan recovery=%d", jan2.Currency, taxOf(lj2), loanOf(lj2))
	if loanOf(lj2) != 200000 {
		r.defect("With fixed_cents=200000 the loan should recover 200,000 in the January period, got %d", loanOf(lj2))
	}
	if jan2.Currency != "NGN" {
		r.defect("Currency handling wrong: run currency stays %q after NG pack/transfer (tenant currency GMD), no per-entity currency or FX conversion", jan2.Currency)
	}
	if lj2.OtherCents != lj.OtherCents {
		r.note("Loan deduction changed: %d -> %d", lj.OtherCents, lj2.OtherCents)
	}
	// Multiple runs: is the loan deducted again in February beyond principal? (1000000 principal, 200000 x 6 periods)
	for _, m := range []int{2, 3, 4, 5, 6, 7} {
		ps, pe, pd := fmt.Sprintf("2026-%02d-01", m), fmt.Sprintf("2026-%02d-28", m), fmt.Sprintf("2026-%02d-28", m)
		run, err := h.calcRun(tid, uid, ps, pe, pd)
		if err != nil {
			r.note("month %d run: %v", m, err)
			continue
		}
		if l, ok := findLine(run, e.ID); ok {
			r.note("month %d loan recovery=%d net=%d", m, loanOf(l), l.NetCents)

			if m == 2 && loanOf(l) != 200000 {
				r.defect("Loan with fixed_cents=200000 recovers %d in month 2, expected 200,000", loanOf(l))
			}
			if m >= 6 && loanOf(l) > 0 {
				r.defect("Loan over-recovery: principal 1,000,000 at 200,000/period should be fully recovered after 5 periods (Jan recalc + Feb..May), but month %d recovers %d", m, loanOf(l))
			}
		}
	}
	// Accounting allocation: payroll line entity after transfer = NG for the whole January (effective date not respected).
	r.note("January line entity snapshot after transfer = %s (original GM history on the stored run remains GM=%s)", lj2.EntityID[:8], lj.EntityID[:8])
	if lj2.EntityID != lj.EntityID {
		r.defect("Recalculating the same January period changed its entity allocation from %s to %s: mid-period transfer effective Jan 16 replaces the whole month's entity with no split", lj.EntityID[:8], lj2.EntityID[:8])
	}
	return r
}

func com004(h *H) Res {
	r := Res{}
	tid := h.newTenant("Acquisition Target", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	// 300 employees imported; 25 missing contract information (no terms, no contract); duplicates names.
	h.exec(tid, uid, `
		insert into employees (tenant_id, first_name, last_name, employee_number, status, start_date)
		select $1, 'Acq' || g, 'Worker', 'A' || g, 'active', '2026-01-01'
		from generate_series(1,300) g`, tid)
	h.exec(tid, uid, `
		insert into employment_terms (tenant_id, employee_id, kind, amount_cents, pay_frequency, effective_from)
		select $1, id, 'salary', 4000000, 'monthly', '2026-01-01'
		from employees where tenant_id=$1 and employee_number not in (select 'A' || g from generate_series(1,25) g)`, tid)
	// Duplicate names (two pairs with identical names, different ids).
	h.exec(tid, uid, `update employees set first_name='Dup', last_name='Name' where tenant_id=$1 and employee_number in ('A26','A27')`, tid)
	// Validation: run payroll - what happens to the 25 with no terms?
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc run: %v", err)
		return r
	}
	paid, unpaid := 0, 0
	var totalGross int64
	for _, l := range run.Lines {
		paid++
		totalGross += l.GrossCents
		if l.GrossCents == 0 {
			unpaid++
		}
	}
	r.note("300 employees, 25 without terms/contracts: pay run produced %d lines, %d zero-gross, total gross=%d", paid, unpaid, totalGross)
	// Check validation endpoint/list: are incomplete records flagged anywhere?
	var flagCols int64
	h.queryRowAs(tid, uid, `select count(*) from information_schema.columns where table_name='employees' and column_name like '%incomplete%' or table_name='data_imports'`, []any{}, &flagCols)
	if unpaid > 0 && flagCols == 0 {
		r.defect("%d employees with missing contract/salary information were silently paid 0 in the run; there is no validation report or 'incomplete record' flag before accepting migrated data", unpaid)
	}
	// Import capability: employee master-data import in the backend?
	var importN int64
	h.queryRowAs(tid, uid, `select count(*) from information_schema.tables where table_name='data_imports' or table_name='import_batches'`, []any{}, &importN)
	if importN == 0 {
		r.gap("No employee master-data import/migration workflow with validation: records can only be created one by one via API or direct SQL; there is no import batch that reports missing contracts, duplicate names and salary inconsistencies before acceptance")
	}
	r.note("Payroll history liabilities are not imported; no reconciliation of opening balances exists")
	_ = ctx
	return r
}

func com005(h *H) Res {
	r := Res{}
	tid := h.newTenant("Many Changes", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	oldDept, _ := h.hr.CreateDepartment(ctx, "Old Dept", "OLD", "")
	newDept, _ := h.hr.CreateDepartment(ctx, "New Dept", "NEW", "")
	branchA, _ := h.app.CreateLocation(ctx, app.LocationInput{Name: "Branch A", Kind: "branch", Country: "GM", City: "BRA"})
	branchB, _ := h.app.CreateLocation(ctx, app.LocationInput{Name: "Branch B", Kind: "branch", Country: "GM", City: "BRB"})
	oldMgr, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Old", LastName: "Manager", DepartmentID: oldDept.ID})
	newMgr, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "New", LastName: "Manager", DepartmentID: newDept.ID})
	e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Moving", LastName: "Emp", DepartmentID: oldDept.ID, ManagerID: oldMgr.ID})
	h.addTerm(tid, uid, e.ID, "salary", 5000000, "2026-01-01", "")
	h.hr.EnsureFoundationDefaults(ctx)
	// Primary employment from contract creation (so changes can target it).
	c, err := h.hr.CreateContract(ctx, hr.ContractInput{EmployeeID: e.ID, ContractTypeCode: "permanent", Reference: "M-1", StartDate: "2026-01-01", Activate: true})
	if err != nil {
		r.defect("CreateContract: %v", err)
		return r
	}
	empID := c.EmploymentID
	// All changes with different effective dates: department Feb 1, manager Feb 15, branch/location Mar 1, promotion (job title) Mar 15, hours/fte Apr 1.
	changes := []hr.ChangeInput{
		{EmployeeID: e.ID, EmploymentID: empID, Kind: "department", EffectiveFrom: "2026-02-01", Value: newDept.ID, Reason: "promotion dept"},
		{EmployeeID: e.ID, EmploymentID: empID, Kind: "manager", EffectiveFrom: "2026-02-15", Value: newMgr.ID, Reason: "new manager"},
		{EmployeeID: e.ID, EmploymentID: empID, Kind: "location", EffectiveFrom: "2026-03-01", Value: "Branch B", Reason: "moves branch"},
		{EmployeeID: e.ID, EmploymentID: empID, Kind: "job_title", EffectiveFrom: "2026-03-15", Value: "Senior Manager", Reason: "promotion"},
		{EmployeeID: e.ID, EmploymentID: empID, Kind: "fte", EffectiveFrom: "2026-04-01", Value: 60, Reason: "hours change"},
	}
	accepted := 0
	for i, ch := range changes {
		out, err := h.hr.ProposeChange(ctx, ch)
		if err != nil {
			r.gap("Change kind %q (change #%d) is not supported: %v", ch.Kind, i+1, err)
			continue
		}
		if err := h.hr.DecideChange(ctx, out.ID, true, "ok"); err != nil {
			r.defect("DecideChange %s: %v", ch.Kind, err)
			continue
		}
		accepted++
	}
	r.note("Accepted and approved %d of %d dated changes", accepted, len(changes))
	// Apply due changes incrementally and check each date.
	checks := []struct{ asOf, what, want string }{
		{"2026-01-31", "no change yet", ""},
		{"2026-02-01", "department", newDept.ID},
		{"2026-02-14", "manager not yet", oldMgr.ID},
		{"2026-02-15", "manager", newMgr.ID},
	}
	for _, chk := range checks {
		n, err := h.hr.ApplyDueChanges(ctx, chk.asOf)
		if err != nil {
			r.defect("ApplyDueChanges(%s): %v", chk.asOf, err)
			continue
		}
		r.note("ApplyDueChanges(%s): applied %d", chk.asOf, n)
	}
	// Apply the remaining dated changes (March/April) and inspect the employment record.
	nRest, _ := h.hr.ApplyDueChanges(ctx, "2026-04-01")
	r.note("ApplyDueChanges(2026-04-01): applied %d", nRest)
	var locCol, titleCol string
	var fteCol int64
	h.queryRowAs(tid, uid, `select coalesce(location,''), coalesce(job_title,''), coalesce(fte_hundredths,0) from employments where id=$1`, []any{empID}, &locCol, &titleCol, &fteCol)
	r.note("Employment after all dated changes: location=%q job_title=%q fte_hundredths=%d", locCol, titleCol, fteCol)
	if locCol != "Branch B" {
		r.defect("Branch change (kind 'location', effective 2026-03-01) was accepted but employment.location=%q after its date; the change was not applied", locCol)
	}
	if fteCol != 60 {
		r.defect("FTE change (kind 'fte', effective 2026-04-01) was accepted but employment.fte_hundredths=%d, expected 60", fteCol)
	}
	// Employee's current mirror vs employment fields after changes: did the Feb 1 dept change reach the employee row?
	got, _ := h.hr.GetEmployee(ctx, e.ID)
	r.note("Employee current department after changes = %s; new department = %s; manager=%s", got.DepartmentID[:8], newDept.ID[:8], got.ManagerID[:8])
	if got.DepartmentID != newDept.ID {
		r.defect("ApplyDueChanges updates the employments table only; employees.department_id (used for payroll allocation and org chart) stays %s (new dept is %s)", got.DepartmentID[:8], newDept.ID[:8])
	}
	_ = branchA
	_ = branchB
	// New allowance: not part of the dated HR change workflow.
	if _, err := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: e.ID, EmploymentID: empID, Kind: "allowance", EffectiveFrom: "2026-03-15", Value: "housing", Reason: "new allowance"}); err != nil {
		r.gap("A new allowance cannot be requested as a dated HR change (%v); allowance changes only exist as compensation structure/override rows, which have no approval/change-request workflow", err)
	}
	return r
}

func com006(h *H) Res {
	r := Res{}
	tid := h.newTenant("Two Jobs Exit", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Two", LastName: "Arrangements"})
	h.hr.EnsureFoundationDefaults(ctx)
	// Arrangement 1: primary employment via contract.
	c1, err1 := h.hr.CreateContract(ctx, hr.ContractInput{EmployeeID: e.ID, ContractTypeCode: "permanent", Reference: "P-1", StartDate: "2026-01-01", Activate: true})
	// Arrangement 2: its own employment row first, then the contract on it.
	j2, errJ := h.pay.CreateEmployment(ctx, payroll.EmploymentInput{EmployeeID: e.ID, Code: "J2", Kind: "part_time", Label: "Second arrangement", EffectiveFrom: "2026-01-01"})
	if errJ != nil {
		r.defect("CreateEmployment second arrangement: %v", errJ)
		return r
	}
	c2, err2 := h.hr.CreateContract(ctx, hr.ContractInput{EmployeeID: e.ID, EmploymentID: j2.ID, ContractTypeCode: "part_time", Reference: "P-2", StartDate: "2026-01-01", Activate: true})
	if err1 != nil || err2 != nil {
		r.defect("create two contracts: %v / %v", err1, err2)
		return r
	}
	if c1.EmploymentID == c2.EmploymentID {
		r.defect("Two contracts created for the same person both attached to the SAME employment %s", c1.EmploymentID[:8])
	} else {
		r.note("Two contracts got separate employments (%s, %s)", c1.EmploymentID[:8], c2.EmploymentID[:8])
	}
	// Terms for both: 4,000,000/month primary and 2,000,000/month second.
	h.addTerm(tid, uid, e.ID, "salary", 4000000, "2026-01-01", "")
	h.exec(tid, uid, `insert into employment_terms (tenant_id, employee_id, employment_id, kind, amount_cents, pay_frequency, effective_from)
		values ($1,$2,$3,'salary',24000000,'monthly','2026-01-01')`, tid, e.ID, j2.ID)
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("Payroll with two active arrangements fails to calculate: %v (the pay_run_lines insert omits employment_id, so the second job row collides with pay_run_lines_primary_uniq)", err)
	} else if l, ok := findLine(run, e.ID); ok {
		r.note("Before termination: lines for employee=%d gross=%d (expected 6,000,000 across both arrangements)", countLinesFor(run, e.ID), l.GrossCents)
	}
	// Terminate one arrangement: end contract 1 only.
	if err := h.hr.EndContract(ctx, c1.ID, "2026-03-31", "one arrangement ends"); err != nil {
		r.defect("EndContract: %v", err)
	}
	got2, _ := h.hr.GetContract(ctx, c2.ID)
	if got2.Status == "active" {
		r.note("Ending arrangement 1 left arrangement 2 contract active")
	} else {
		r.defect("Ending arrangement 1 changed arrangement 2 status to %s", got2.Status)
	}
	ge, _ := h.hr.GetEmployee(ctx, e.ID)
	r.note("Employee status after ending one contract: %s (still active)", ge.Status)
	// Payroll after one arrangement ends: is the ended job's term still paid?
	apr, err := h.calcRun(tid, uid, "2026-04-01", "2026-04-30", "2026-05-01")
	if err != nil {
		r.note("April payroll after ending arrangement 1 returned: %v", err)
	} else if l, ok := findLine(apr, e.ID); ok {
		r.note("April (after 2026-03-31 end of arrangement 1): lines=%d total gross for employee=%d (expected only remaining arrangement 2 = 2,000,000)", countLinesFor(apr, e.ID), sumLinesFor(apr, e.ID))
		if sumLinesFor(apr, e.ID) == 6000000 {
			r.defect("Terminated arrangement 1 is still paid in April: total gross=%d (both salaries). Ending a contract does not end the employment or close its pay term; no EndEmployment API exists", sumLinesFor(apr, e.ID))
		} else if sumLinesFor(apr, e.ID) != 2000000 {
			r.defect("April total gross=%d, expected 2,000,000 for remaining arrangement", sumLinesFor(apr, e.ID))
		}
		_ = l
	}
	return r
}

func countLinesFor(run payroll.RunView, empID string) int {
	n := 0
	for _, l := range run.Lines {
		if l.EmployeeID == empID {
			n++
		}
	}
	return n
}

func sumLinesFor(run payroll.RunView, empID string) int64 {
	var n int64
	for _, l := range run.Lines {
		if l.EmployeeID == empID {
			n += l.GrossCents
		}
	}
	return n
}

func com007(h *H) Res {
	r := Res{}
	tid, owner := h.newOrg("Shared HR Group", "GM", "GMD")
	ctx := ctxAs(tid, owner, "owner")
	parent, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "PARENT", Name: "Parent"})
	subs := []hr.EntityView{}
	for i := 1; i <= 5; i++ {
		s, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: fmt.Sprintf("S%d", i), Name: fmt.Sprintf("Subsidiary %d", i), ParentID: parent.ID})
		subs = append(subs, s)
	}
	// Different administrators permitted to manage different subsidiaries: configure via permissions?
	hrUser := h.mkUser(tid, "manager")
	hrCtx := h.ctxPerm(tid, hrUser, "manager")
	// Create/edit/view/approve across subsidiaries.
	emps := []string{}
	for i := 0; i < 5; i++ {
		e, err := h.hr.CreateEmployee(hrCtx, hr.CreateEmployeeInput{FirstName: fmt.Sprintf("Sub%d", i+1), LastName: "Worker", LegalEntityID: subs[i].ID, StartDate: "2026-01-01"})
		if err != nil {
			r.defect("hr manager create employee in sub %d: %v", i+1, err)
			continue
		}
		emps = append(emps, e.ID)
	}
	r.note("Central HR manager created %d employees across 5 subsidiaries", len(emps))
	// Restricted admin for subsidiary 1 should NOT edit subsidiary 2: no scope exists.
	restricted := h.mkUser(tid, "manager")
	h.exec(tid, owner, `update memberships set entity_id=$2::uuid where tenant_id=$1 and user_id=$3`, tid, subs[0].ID, restricted)
	resCtx := h.ctxPerm(tid, restricted, "manager")
	editErr := h.hr.UpdateEmployeeFields(resCtx, emps[1], map[string]string{"job_title": "changed by S1 admin"})
	if editErr == nil {
		r.defect("A manager intended to be restricted to Subsidiary 1 edited a Subsidiary 2 employee (job_title changed); role permissions are tenant-wide with no entity/subsidiary scope on memberships or roles")
	} else {
		r.note("Restricted edit blocked: %v", editErr)
	}
	// Approval across boundary: restricted manager can approve a pay run for whole group (includes all subsidiaries).
	h.installPack(tid, owner, "gm/2026")
	for _, id := range emps {
		h.addTerm(tid, uidSafe(hrUser), id, "salary", 4000000, "2026-01-01", "")
	}
	prepCtx := h.ctxPerm(tid, hrUser, "manager")
	run, err := h.calcRun(tid, hrUser, "2026-01-01", "2026-01-31", "2026-02-01")
	if err == nil {
		if p := httpx.RequirePermission(h.ctxPerm(tid, restricted, "manager"), "payroll.approve"); p != nil {
			r.note("Restricted manager lacks payroll.approve: %v", p)
		} else if aerr := h.pay.Approve(resCtx, run.ID, ""); aerr != nil {
			r.note("Restricted manager approve blocked: %v", aerr)
		} else {
			r.defect("A manager restricted to Subsidiary 1 approved a group-wide pay run covering all 5 subsidiaries (run status now approved); approvals have no subsidiary boundary")
		}
	} else {
		r.note("Group payroll calculate returned: %v", err)
	}
	_ = prepCtx
	// No per-entity permission rows.
	var entityPermCols int64
	h.queryRowAs(tid, owner, `select count(*) from information_schema.columns where table_name in ('memberships','role_permissions','membership_permissions','org_roles') and column_name like '%entity%'`, []any{}, &entityPermCols)
	if entityPermCols == 0 {
		r.gap("Access boundary is not configurable: memberships/roles/permissions tables have no entity/subsidiary column, so 'different administrators manage different subsidiaries' cannot be expressed")
	} else {
		r.note("Memberships now carry entity_id for subsidiary scope")
	}
	return r
}

func uidSafe(s string) string { return s }

func com008(h *H) Res {
	r := Res{}
	tid := h.newTenant("No Categories Co", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	// No departments, grades, positions, teams, locations or allowance groups: 4 individually negotiated packages.
	salaries := []int64{4000000, 5200000, 3300000, 7100000}
	ids := []string{}
	for i, sal := range salaries {
		e, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: fmt.Sprintf("Ind%d", i+1), LastName: "Worker"})
		if err != nil {
			r.defect("create independent employee: %v", err)
			continue
		}
		ids = append(ids, e.ID)
		h.addTerm(tid, uid, e.ID, "salary", sal, "2026-01-01", "")
	}
	h.pay.EnsureLibrary(ctx)
	// Step 1: negotiate individual allowances by direct employee overrides, with no structure.
	if err := h.pay.SetOverride(ctx, payroll.OverrideInput{EmployeeID: ids[3], ComponentCode: "housing_allowance", AmountCents: 150000, Note: "negotiated", EffectiveFrom: "2026-01-01"}); err != nil {
		r.defect("SetOverride: %v", err)
	}
	if err := h.pay.SetOverride(ctx, payroll.OverrideInput{EmployeeID: ids[1], ComponentCode: "transport_allowance", AmountCents: 50000, Note: "negotiated", EffectiveFrom: "2026-01-01"}); err != nil {
		r.defect("SetOverride: %v", err)
	}
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc run: %v", err)
		return r
	}
	l2, _ := findLine(run, ids[1])
	l4, _ := findLine(run, ids[3])
	if l2.GrossCents == 5200000 && l4.GrossCents == 7100000 {
		r.defect("Individual allowance overrides have no effect unless a compensation structure already assigns that component: worker 2 gross=%d (want 5250000 with +50000 transport), worker 4 gross=%d (want 7250000 with +150000 housing); SetOverride returned no error and the row exists but is silently ignored", l2.GrossCents, l4.GrossCents)
	} else {
		r.note("Bare overrides priced: worker2=%d worker4=%d", l2.GrossCents, l4.GrossCents)
	}
	// Step 2: express the same individual packages through structures targeted at each employee.
	mkStruct := func(code, comp string) {
		lines := []struct {
			ComponentCode string `json:"component_code"`
			Mandatory     bool   `json:"mandatory"`
		}{{ComponentCode: comp, Mandatory: true}}
		h.pay.CreateStructure(ctx, payroll.StructureInput{Code: code, Name: code, Lines: lines})
	}
	mkStruct("IND_TRANSPORT", "transport_allowance")
	mkStruct("IND_HOUSING", "housing_allowance")
	h.pay.AssignStructureToTarget(ctx, payroll.StructureTargetInput{StructureCode: "IND_TRANSPORT", TargetType: "employee", TargetID: ids[1]})
	h.pay.AssignStructureToTarget(ctx, payroll.StructureTargetInput{StructureCode: "IND_HOUSING", TargetType: "employee", TargetID: ids[3]})
	feb, err := h.calcRun(tid, uid, "2026-02-01", "2026-02-28", "2026-03-01")
	if err != nil {
		r.defect("calc February with individual structures: %v", err)
	} else {
		want := []int64{4000000, 5250000, 3300000, 7250000}
		okAll := true
		for i, id := range ids {
			l, ok := findLine(feb, id)
			if !ok || l.GrossCents != want[i] {
				okAll = false
				r.defect("worker %d Feb gross=%d (want %d)", i+1, l.GrossCents, want[i])
			}
		}
		if okAll {
			r.note("With individual structures+overrides, 4 negotiated packages price correctly without any categories: Feb gross %v", want)
		}
	}
	// Structure reads answer with empty categories.
	if st, err := h.app.Structure(ctx); err == nil {
		r.note("Structure endpoint works with no formal categories (entities=%d)", len(st["entities"].([]map[string]any)))
	}
	if rows, err := h.hr.HeadcountReport(ctx, "2026-01"); err == nil {
		r.note("HeadcountReport works without departments (%d rows)", len(rows))
	} else {
		r.defect("HeadcountReport failed without departments: %v", err)
	}
	return r
}
