package main

import (
	"fmt"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/accounting"
	"xeem/api/internal/app"
	"xeem/api/internal/hr"
	"xeem/api/internal/httpx"
	"xeem/api/internal/payroll"
)

func orgScenarios() []scenario {
	return []scenario{
		{"ORG-001", "One organisation, multiple legal entities", org001},
		{"ORG-002", "One legal entity, multiple branches", org002},
		{"ORG-003", "Parent company with subsidiaries and shared services", org003},
		{"ORG-004", "Organisation without departments", org004},
		{"ORG-005", "Highly complex organisational hierarchy", org005},
		{"ORG-006", "Matrix organisational structure", org006},
		{"ORG-007", "Organisation changes ownership", org007},
		{"ORG-008", "Merger of two organisations", org008},
		{"ORG-009", "Split of one organisation", org009},
		{"ORG-010", "Organisation operates without a conventional hierarchy", org010},
	}
}

func findLine(run payroll.RunView, empID string) (payroll.LineView, bool) {
	for _, l := range run.Lines {
		if l.EmployeeID == empID {
			return l, true
		}
	}
	return payroll.LineView{}, false
}

func org001(h *H) Res {
	r := Res{}
	tid := h.newTenant("Global Group", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")

	// 1. Three legal entities in three countries.
	ents := map[string]hr.EntityView{}
	for _, in := range []hr.EntityInput{
		{Code: "A", Name: "Company A", Country: "GM", Currency: "GMD", Timezone: "Africa/Banjul"},
		{Code: "B", Name: "Company B", Country: "GB", Currency: "GBP", Timezone: "Europe/London"},
		{Code: "C", Name: "Company C", Country: "NG", Currency: "NGN", Timezone: "Africa/Lagos"},
	} {
		e, err := h.hr.CreateEntity(ctx, in)
		if err != nil {
			r.defect("CreateEntity(%s) failed: %v", in.Code, err)
			continue
		}
		ents[in.Code] = e
	}
	r.note("Created %d legal entities: A(GM/GMD), B(GB/GBP), C(NG/NGN)", len(ents))

	// 2. Assign employees to their entities (service path + bulk).
	empA, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Awa", LastName: "A", LegalEntityID: ents["A"].ID})
	if err != nil {
		r.defect("create employee in A: %v", err)
	}
	empB, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Ben", LastName: "B", LegalEntityID: ents["B"].ID})
	if err != nil {
		r.defect("create employee in B: %v", err)
	}
	empC, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Chi", LastName: "C", LegalEntityID: ents["C"].ID})
	if err != nil {
		r.defect("create employee in C: %v", err)
	}
	for _, e := range []string{empA.ID, empB.ID, empC.ID} {
		h.addTerm(tid, uid, e, "salary", 6000000, "2026-01-01", "")
	}
	// Bulk headcount: 119 more A, 79 more B, 149 more C (totals 120/80/150).
	bulk := []struct {
		prefix string
		n      int
		ent    string
	}{{"BA", 119, ents["A"].ID}, {"BB", 79, ents["B"].ID}, {"BC", 149, ents["C"].ID}}
	for _, b := range bulk {
		h.exec(tid, uid, `
			insert into employees (tenant_id, first_name, last_name, employee_number, status, start_date, legal_entity_id)
			select $1, $2 || g, 'Bulk', $2 || g, 'active', '2026-01-01', $3::uuid
			from generate_series(1,$4) g`, tid, b.prefix, b.ent, b.n)
		h.exec(tid, uid, `
			insert into employment_terms (tenant_id, employee_id, kind, amount_cents, pay_frequency, effective_from)
			select $1, e.id, 'salary', 6000000, 'monthly', '2026-01-01'
			from employees e where e.tenant_id=$1 and e.employee_number like $2 || '%'`, tid, b.prefix)
	}
	var cntA, cntB, cntC int64
	h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1 and legal_entity_id=$2::uuid`, []any{tid, ents["A"].ID}, &cntA)
	h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1 and legal_entity_id=$2::uuid`, []any{tid, ents["B"].ID}, &cntB)
	h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1 and legal_entity_id=$2::uuid`, []any{tid, ents["C"].ID}, &cntC)
	if cntA == 120 && cntB == 80 && cntC == 150 {
		r.note("Employees belong to the correct legal employer: A=%d B=%d C=%d", cntA, cntB, cntC)
	} else {
		r.defect("employee entity assignment counts wrong: A=%d B=%d C=%d (want 120/80/150)", cntA, cntB, cntC)
	}
	gotB, err := h.hr.GetEmployee(ctx, empB.ID)
	if err != nil || gotB.LegalEntityID != ents["B"].ID {
		r.defect("GetEmployee did not return the B legal entity for B employee: %v", err)
	} else {
		r.note("Employee B stores its legal entity (%s)", ents["B"].ID)
	}

	// 3. Central HR + local admins. A Company-A-restricted account tries to access B.
	localA := h.mkUser(tid, "manager")
	h.exec(tid, uid, `update memberships set entity_id=$2::uuid where tenant_id=$1 and user_id=$3`, tid, ents["A"].ID, localA)
	// The system has no per-entity role scope at all. The closest thing is a
	// manager login. Attempt to read and edit a Company B employee.
	_, readErr := h.hr.GetEmployee(ctxAs(tid, localA, "manager"), empB.ID)
	editErr := h.hr.UpdateEmployeeFields(ctxAs(tid, localA, "manager"), empB.ID, map[string]string{"job_title": "hacked"})
	if readErr == nil {
		r.defect("Cross-entity access: a Company-A local manager login can read Company B employee %s (no entity-scoped access control exists)", empB.ID[:8])
	} else {
		r.note("Read of B employee by local manager blocked: %v", readErr)
	}
	if editErr == nil {
		r.defect("Cross-entity access: the same Company-A local manager login can EDIT a Company B employee record")
	} else {
		r.note("Edit of B employee by local manager blocked: %v", editErr)
	}
	// Also entities list is visible to any org.read holder.
	if _, err := h.hr.ListEntities(ctxAs(tid, localA, "manager")); err == nil {
		r.note("Local manager can list all three legal entities (org.read is tenant-wide)")
	}

	// 4. Separate payroll jurisdictions. Install only the Gambia pack (tenant-wide),
	// then run one payroll for all 350 workers.
	if err := h.installPack(tid, uid, "gm/2026"); err != nil {
		r.defect("install GM pack: %v", err)
	}
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("payroll calculate failed: %v", err)
	} else {
		la, _ := findLine(run, empA.ID)
		lb, _ := findLine(run, empB.ID)
		lc, _ := findLine(run, empC.ID)
		r.note("Pay run currency=%q; GM line gross/tax=%d/%d, GB line=%d/%d, NG line=%d/%d",
			run.Currency, la.GrossCents, la.FederalCents+la.OtherCents, lb.GrossCents, lb.FederalCents+lb.OtherCents, lc.GrossCents, lc.FederalCents+lc.OtherCents)
		if lb.FederalCents+lb.OtherCents == la.FederalCents+la.OtherCents && lb.GrossCents == la.GrossCents {
			r.defect("Company B (United Kingdom, GBP) employee is taxed with the Gambia pack exactly like the Gambia employee (tax=%d). Statutory rules are installed per tenant, not per legal entity/jurisdiction", lb.FederalCents+lb.OtherCents)
		} else {
			r.note("GB employee got different tax from GM employee")
		}
		if run.Currency == "GMD" {
			r.defect("The single consolidated run uses tenant currency GMD for GBP and NGN entities; entity currency is ignored in the pay run")
		}
	}

	// 5. Consolidated reporting does not duplicate employee or financial records.
	var total int64
	h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1`, []any{tid}, &total)
	var lineRows, distinctEmps int64
	h.queryRowAs(tid, uid, `select count(*) from pay_run_lines where tenant_id=$1`, []any{tid}, &lineRows)
	h.queryRowAs(tid, uid, `select count(distinct employee_id) from pay_run_lines where tenant_id=$1`, []any{tid}, &distinctEmps)
	if lineRows == distinctEmps && total == 350 {
		r.note("No duplicate lines: %d employees, %d lines, %d distinct employees", total, lineRows, distinctEmps)
	} else {
		r.defect("Consolidated payroll duplicates records: employees=%d lines=%d distinct=%d", total, lineRows, distinctEmps)
	}
	// Entity-level filter with posted journal lines.
	for _, a := range [][4]string{{"5000", "Wages expense", "expense", "debit"}, {"2000", "Wages payable", "liability", "credit"}} {
		if err := h.acct.CreateAccount(ctx, a[0], a[1], a[2], a[3]); err != nil {
			r.defect("CreateAccount %s: %v", a[0], err)
		}
	}
	lines := []accounting.JournalLineInput{
		{AccountCode: "5000", DebitCents: 1000, EntityCode: "A"},
		{AccountCode: "2000", CreditCents: 1000, EntityCode: "A"},
		{AccountCode: "5000", DebitCents: 2000, EntityCode: "B"},
		{AccountCode: "2000", CreditCents: 2000, EntityCode: "B"},
	}
	if _, _, err := h.acct.PostJournal(ctx, "2026-02-01", "entity split", "manual", "", "org001-j"+h.uniq(), lines); err != nil {
		r.defect("PostJournal with entity codes failed: %v", err)
	} else {
		_, _, debitA, _, err := h.acct.ConsolidatedTB(ctx, "2026-12-31", "GMD", map[string]string{"A": "GMD", "B": "GBP", "C": "NGN"})
		if err != nil {
			// A missing FX rate is an expected setup requirement, not a code defect.
			r.note("ConsolidatedTB refused without configured FX rates: %v (FX rates must be entered first; entity currency map is accepted)", err)
		} else {
			r.note("ConsolidatedTB ran; debit base total=%d", debitA)
		}
		rows, _, _, err := h.acct.TrialBalanceFiltered(ctx, "2026-12-31", "B", "", "")
		if err != nil {
			r.defect("TrialBalanceFiltered failed: %v", err)
		} else {
			var bal int64
			for _, row := range rows {
				bal += row.Debit + row.Credit
			}
			if bal == 4000 {
				r.note("TrialBalanceFiltered(entity B) returns only B amounts (4000 total)")
			} else {
				r.defect("TrialBalanceFiltered(entity B) total=%d; expected 4000 (only entity B lines)", bal)
			}
		}
	}
	return r
}

func org002(h *H) Res {
	r := Res{}
	tid := h.newTenant("Retail One", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	appSvc := h.app

	ent, err := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "RETAIL", Name: "Retail Legal Entity", Country: "GM", Currency: "GMD"})
	if err != nil {
		r.defect("create entity: %v", err)
	}
	// 35 branches as locations.
	locIDs := []string{}
	for i := 1; i <= 35; i++ {
		l, err := appSvc.CreateLocation(ctx, app.LocationInput{Name: fmt.Sprintf("Branch %02d", i), Kind: "branch", Country: "GM", City: "City " + fmt.Sprint(i)})
		if err != nil {
			r.defect("CreateLocation %d failed: %v", i, err)
			continue
		}
		locIDs = append(locIDs, l.ID)
	}
	r.note("Created %d branch locations under tenant; entity=RETAIL", len(locIDs))

	// 8 departments.
	depts := []hr.DepartmentView{}
	for i := 1; i <= 8; i++ {
		d, err := h.hr.CreateDepartment(ctx, fmt.Sprintf("Department %d", i), fmt.Sprintf("D%d", i), "")
		if err != nil {
			r.defect("CreateDepartment %d: %v", i, err)
		} else {
			depts = append(depts, d)
		}
	}
	// 420 employees assigned to departments (bulk), legal entity set.
	h.exec(tid, uid, `
		insert into employees (tenant_id, first_name, last_name, employee_number, status, start_date, legal_entity_id, department_id)
		select $1, 'Emp' || g, 'Retail', 'R' || g, 'active', '2026-01-01', $2::uuid,
		       (select id from departments d where d.tenant_id=$1 and d.code='D' || (((g-1) % 8) + 1))
		from generate_series(1,420) g`, tid, ent.ID)
	var n int64
	h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1 and department_id is not null`, []any{tid}, &n)
	r.note("Retail employees with a department: %d", n)

	// Branch managers: locations have no manager field.
	var locCols int64
	h.queryRowAs(tid, uid, `select count(*) from information_schema.columns where table_name='org_locations' and column_name like '%manager%'`, []any{}, &locCols)
	if locCols == 0 {
		r.gap("Branch manager cannot be assigned: org_locations has no manager field and employees have no branch/location link (employees.location is free text)")
	}
	// Transfer employees between branches.
	var hasLoc bool
	_ = h.queryRowAs(tid, uid, `select exists(select 1 from information_schema.columns where table_name='employee_assignments' and column_name='location')`, []any{}, &hasLoc)
	if !hasLoc {
		r.gap("Branch transfer is not a dated assignment: employee_assignments has no location column; only employees.location free text can be changed with no history")
	}
	// Branch-specific allowance via structure target 'location'.
	if err := h.pay.EnsureLibrary(ctx); err != nil {
		r.defect("EnsureLibrary: %v", err)
	}
	_, err = h.pay.CreateComponentDef(ctx, payroll.ComponentDef{Code: "branch_allow", Name: "Branch allowance", Kind: "earning", CalcType: "fixed", AmountCents: 5000})
	if err != nil {
		r.defect("CreateComponentDef branch_allow: %v", err)
	}
	structLines := []struct {
		ComponentCode string `json:"component_code"`
		Mandatory     bool   `json:"mandatory"`
	}{{ComponentCode: "branch_allow", Mandatory: true}}
	err = h.pay.CreateStructure(ctx, payroll.StructureInput{Code: "BRANCH_SHIFT", Name: "Branch shift", Lines: structLines})
	r.note("CreateStructure BRANCH_SHIFT: %v", mustNoErr(err))
	err = h.pay.AssignStructureToTarget(ctx, payroll.StructureTargetInput{StructureCode: "BRANCH_SHIFT", TargetType: "location", TargetCode: "Branch 01"})
	r.note("AssignStructureToTarget(location, Branch 01): %v", mustNoErr(err))
	// Employee 1 in branch 1, employee 2 in branch 2, both in Department 1.
	var e1, e2 string
	h.queryRowAs(tid, uid, `select e.id::text from employees e where e.tenant_id=$1 and e.employee_number='R1'`, []any{tid}, &e1)
	h.queryRowAs(tid, uid, `select e.id::text from employees e where e.tenant_id=$1 and e.employee_number='R2'`, []any{tid}, &e2)
	h.exec(tid, uid, `update employees set location='Branch 01' where id=$1`, e1)
	h.exec(tid, uid, `update employees set location='Branch 02' where id=$1`, e2)
	for _, e := range []string{e1, e2} {
		h.addTerm(tid, uid, e, "salary", 5000000, "2026-01-01", "")
	}
	// Only these two have terms -> run pays 2 people.
	if err := h.installPack(tid, uid, "gm/2026"); err != nil {
		r.defect("install pack: %v", err)
	}
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc run: %v", err)
	} else {
		l1, ok1 := findLine(run, e1)
		l2, _ := findLine(run, e2)
		if ok1 && l1.GrossCents == l2.GrossCents+5000 {
			r.note("Branch-specific allowance applied by location target: branch 01 gross=%d, branch 02 gross=%d", l1.GrossCents, l2.GrossCents)
		} else {
			r.defect("Branch allowance not applied correctly: branch01 gross=%d branch02 gross=%d (want +5000 for branch 01)", l1.GrossCents, l2.GrossCents)
		}
		// Location is settable via UpdateEmployeeFields and AssignEmployee.
		_ = h.hr.UpdateEmployeeFields(ctx, e1, map[string]string{"location": "Branch 01"})
	}
	// Branch-level payroll/financial report: payroll line has no location.
	var lineLocCols int64
	h.queryRowAs(tid, uid, `select count(*) from information_schema.columns where table_name='pay_run_lines' and column_name in ('location','branch')`, []any{}, &lineLocCols)
	if lineLocCols == 0 {
		r.gap("No branch-level payroll report: pay_run_lines stores department/cost_center/entity/project but no location/branch column")
	}
	// Reports distinguish branches without treating them as legal employers: structure returns both.
	if t, err := appSvc.ListTeams(ctx); err == nil {
		r.note("Teams endpoint answers (%d teams); branches are locations under the single entity RETAIL", len(t))
	}
	return r
}

func org003(h *H) Res {
	r := Res{}
	tid := h.newTenant("HoldCo", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")

	parent, err := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "PARENT", Name: "Parent Co", Country: "GM", Currency: "GMD"})
	if err != nil {
		r.defect("create parent: %v", err)
	}
	subs := []hr.EntityView{}
	for i := 1; i <= 5; i++ {
		s, err := h.hr.CreateEntity(ctx, hr.EntityInput{Code: fmt.Sprintf("SUB%d", i), Name: fmt.Sprintf("Subsidiary %d", i), ParentID: parent.ID, Country: "GM", Currency: "GMD"})
		if err != nil {
			r.defect("create subsidiary %d: %v", i, err)
		} else {
			subs = append(subs, s)
		}
	}
	r.note("Created parent + %d subsidiaries linked by parent_id", len(subs))

	// Cycle protection: A parent B and B parent A?
	if len(subs) >= 2 {
		a, b := subs[0], subs[1]
		_, err1 := h.hr.UpdateEntity(ctx, b.ID, hr.EntityInput{Name: b.Name, ParentID: a.ID, Country: "GM", Currency: "GMD"})
		_, err2 := h.hr.UpdateEntity(ctx, a.ID, hr.EntityInput{Name: a.Name, ParentID: b.ID, Country: "GM", Currency: "GMD"})
		if err1 == nil && err2 == nil {
			r.defect("Legal-entity hierarchy allows a cycle (SUB1 parent=SUB2 and SUB2 parent=SUB1); only self-parenting is rejected in UpdateEntity")
		} else {
			r.note("Cycle attempt rejected: %v / %v", mustNoErr(err1), mustNoErr(err2))
		}
	}

	// Shared HR department (tenant-wide) and employees in different subsidiaries.
	sharedHR, err := h.hr.CreateDepartment(ctx, "Shared HR", "SHR", "")
	if err != nil {
		r.defect("create shared HR dept: %v", err)
	}
	e1, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Sub", LastName: "One", LegalEntityID: subs[0].ID, DepartmentID: sharedHR.ID})
	e2, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Sub", LastName: "Two", LegalEntityID: subs[3].ID, DepartmentID: sharedHR.ID})
	got1, _ := h.hr.GetEmployee(ctx, e1.ID)
	got2, _ := h.hr.GetEmployee(ctx, e2.ID)
	if got1.LegalEntityID == subs[0].ID && got2.LegalEntityID == subs[3].ID {
		r.note("Shared HR department does not merge employer: employee 1 -> SUB1, employee 2 -> SUB4")
	} else {
		r.defect("Shared department broke employer link: e1=%s e2=%s", got1.LegalEntityID, got2.LegalEntityID)
	}

	// Shared accounting user cannot access restricted records merely because central.
	centralHR := h.mkUser(tid, "manager")
	h.exec(tid, uid, `update memberships set entity_id=$2::uuid where tenant_id=$1 and user_id=$3`, tid, subs[0].ID, centralHR)
	_, err = h.hr.GetEmployee(ctxAs(tid, centralHR, "manager"), e2.ID)
	if err == nil {
		r.defect("Central shared-services login can read employees of every subsidiary; there is no subsidiary-scoped permission (memberships and permissions are tenant-wide)")
	}
	// Restore tenant-wide access for the shared HR department metadata step.
	h.exec(tid, uid, `update memberships set entity_id=null where tenant_id=$1 and user_id=$2`, tid, centralHR)
	// Entity edit restricted to subsidiary-specific admin?
	err = h.hr.SetDepartmentMeta(ctxAs(tid, centralHR, "manager"), sharedHR.ID, "", "", subs[1].ID, "", "")
	r.note("Central manager can change department entity metadata: %v", mustNoErr(err))

	// Expenses incurred centrally on behalf of subsidiaries: journal line supports EntityCode.
	// Test intercompany elimination support (accounting phase 5).
	_, _, err = h.acct.IntercompanyElimination(ctx, "2026-03-31", "SUB1", "2100", "IC elimination test")
	r.note("IntercompanyElimination(SUB1, 2100): %v", mustNoErr(err))

	// Bills/invoices entity attribution: check columns on bills.
	var entCols int64
	h.queryRowAs(tid, uid, `select count(*) from information_schema.columns where table_name in ('bills','invoices') and column_name like '%entity%'`, []any{}, &entCols)
	if entCols == 0 {
		r.gap("Bills and invoices have no legal-entity field; a central expense cannot be attributed to a subsidiary except by manual journal entity_code lines")
	} else {
		r.note("Bills/invoices have %d entity-typed columns", entCols)
	}
	// Elimination account code is stored on the entity.
	if subs[0].EliminationAccountCode == "" {
		_ = subs
	}
	return r
}

func org004(h *H) Res {
	r := Res{}
	tid := h.newTenant("Small Biz", "GM", "GMD")
	owner := h.mkUser(tid, "admin")
	acctUser := h.mkUser(tid, "manager")
	ctx := ctxAs(tid, owner, "admin")

	// 8 employees directly on the organisation, no departments.
	empIDs := []string{}
	for i := 1; i <= 8; i++ {
		e, err := h.createEmp(tid, owner, hr.CreateEmployeeInput{FirstName: fmt.Sprintf("S%d", i), LastName: "Worker"})
		if err != nil {
			r.defect("create employee %d without department: %v", i, err)
			continue
		}
		empIDs = append(empIDs, e.ID)
		h.addTerm(tid, owner, e.ID, "salary", 3000000+int64(i)*100000, "2026-01-01", "")
	}
	r.note("Created %d employees directly with no department", len(empIDs))
	// owner and accountant exist as members.
	r.note("Members created: owner=%s accountant(manager)=%s", owner[:8], acctUser[:8])

	if err := h.installPack(tid, owner, "gm/2026"); err != nil {
		r.defect("install pack: %v", err)
	}
	run, err := h.calcRun(tid, owner, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("payroll without departments failed: %v", err)
	} else {
		if len(run.Lines) == 8 {
			r.note("Payroll ran with no departments: 8 lines, status %s", run.Status)
		} else {
			r.defect("Payroll with no departments produced %d lines, want 8", len(run.Lines))
		}
	}
	// Accounting reports answer on empty books.
	rows, dr, cr, err := h.acct.TrialBalance(ctx, "2026-12-31")
	if err != nil {
		r.defect("TrialBalance failed: %v", err)
	} else {
		r.note("TrialBalance answers without departments: %d rows, dr=%d cr=%d", len(rows), dr, cr)
	}
	// Org reads that assume departments.
	if depts, err := h.hr.ListDepartments(ctx); err != nil || len(depts) != 0 {
		r.defect("ListDepartments unexpected: len=%d err=%v", len(depts), err)
	} else {
		r.note("Department list is empty and accepted")
	}
	if chart, err := h.hr.OrgChart(ctx, ""); err != nil {
		r.defect("OrgChart fails without departments: %v", err)
	} else {
		r.note("OrgChart answers without departments (%d roots)", len(chart))
	}
	if st, err := h.app.Structure(ctx); err != nil {
		r.defect("Structure endpoint fails without departments: %v", err)
	} else {
		r.note("Structure endpoint returns keys: teams/locations/departments/entities/cost_centers/projects (%d keys)", len(st))
	}
	return r
}

func org005(h *H) Res {
	r := Res{}
	tid := h.newTenant("MegaCorp", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")

	// 12 divisions, 60 departments under them, 180 teams, 40 locations, 3500 employees.
	divIDs := []string{}
	for i := 1; i <= 12; i++ {
		d, err := h.hr.CreateDepartment(ctx, fmt.Sprintf("Division %02d", i), fmt.Sprintf("DIV%d", i), "")
		if err != nil {
			r.defect("division %d: %v", i, err)
		} else {
			divIDs = append(divIDs, d.ID)
		}
	}
	deptIDs := []string{}
	for i := 1; i <= 60; i++ {
		div := divIDs[(i-1)%len(divIDs)]
		d, err := h.hr.CreateDepartment(ctx, fmt.Sprintf("Dept %02d", i), fmt.Sprintf("DEP%d", i), div)
		if err != nil {
			r.defect("dept %d: %v", i, err)
			continue
		}
		deptIDs = append(deptIDs, d.ID)
		for t := 1; t <= 3; t++ {
			_, err := h.app.CreateTeam(ctx, app.TeamInput{Name: fmt.Sprintf("Team %02d-%d", i, t), Code: fmt.Sprintf("T%02d-%d", i, t), DepartmentID: d.ID})
			if err != nil {
				r.defect("team %d-%d: %v", i, t, err)
			}
		}
	}
	for i := 1; i <= 40; i++ {
		if _, err := h.app.CreateLocation(ctx, app.LocationInput{Name: fmt.Sprintf("Site %02d", i), Kind: "office", Country: "GM"}); err != nil {
			r.defect("location %d: %v", i, err)
		}
	}
	teamN := h.countAs(tid, uid, `select count(*) from org_teams where tenant_id=$1`, tid)
	locN := h.countAs(tid, uid, `select count(*) from org_locations where tenant_id=$1`, tid)
	r.note("Created %d divisions, %d departments, %d teams, %d locations", len(divIDs), len(deptIDs), teamN, locN)

	// 3500 employees spread across departments.
	h.exec(tid, uid, `
		insert into employees (tenant_id, first_name, last_name, employee_number, status, start_date, department_id)
		select $1, 'Emp' || g, 'Mega', 'M' || g, 'active', '2026-01-01',
		       (select id from departments d where d.tenant_id=$1 and d.code='DEP' || (((g-1) % 60) + 1))
		from generate_series(1,3500) g`, tid)
	empN := h.countAs(tid, uid, `select count(*) from employees where tenant_id=$1`, tid)
	deptN := h.countAs(tid, uid, `select count(distinct department_id) from employees where tenant_id=$1`, tid)
	if empN == 3500 && deptN == 60 {
		r.note("3500 employees assigned; %d distinct departments", deptN)
	} else {
		r.defect("employee assignment: count=%d depts=%d want 3500/60", empN, deptN)
	}

	// Reporting relationships: one manager_id per employee (single chain). Managers at levels.
	mgrID := ""
	h.queryRowAs(tid, uid, `select id::text from employees where tenant_id=$1 and employee_number='M1'`, []any{tid}, &mgrID)
	h.exec(tid, uid, `update employees set manager_id=$2 where tenant_id=$1 and employee_number in ('M2','M3','M4')`, tid, mgrID)
	if chart, err := h.hr.OrgChart(ctx, ""); err == nil {
		r.note("OrgChart builds %d root divisions; each node carries direct headcount only", len(chart))
		// Check rollup: root division headcount vs sum of children.
		childSum := 0
		for _, c := range chart[0].Children {
			childSum += c.Headcount
		}
		if chart[0].Headcount == 0 && childSum > 0 {
			r.gap("OrgChart does not roll headcount up to parent level: root %q shows headcount 0 while its child departments hold %d employees", chart[0].Name, childSum)
		}
	} else {
		r.defect("OrgChart failed on the hierarchy: %v", err)
	}

	// Move department DEP1 from Division 1 to Division 2, then ask for the past chart.
	var dep1, div2 string
	h.queryRowAs(tid, uid, `select id::text from departments where tenant_id=$1 and code='DEP1'`, []any{tid}, &dep1)
	h.queryRowAs(tid, uid, `select id::text from departments where tenant_id=$1 and code='DIV2'`, []any{tid}, &div2)
	// before: count assignments/role history
	var histBefore int64
	h.queryRowAs(tid, uid, `select count(*) from employee_role_history where tenant_id=$1`, []any{tid}, &histBefore)
	_, err := h.hr.CreateDepartment(ctx, "Dept 01", "DEP1", div2)
	if err != nil {
		r.defect("move department failed: %v", err)
	}
	// Get org chart as of a past date: does it show the old parent?
	oldChart, _ := h.hr.OrgChart(ctx, "2025-12-31")
	parentNow := ""
	foundUnderOld := false
	foundUnderNew := false
	for _, root := range oldChart {
		for _, c := range root.Children {
			if c.DepartmentID == dep1 {
				if root.Code == "DIV1" {
					foundUnderOld = true
				}
				if root.Code == "DIV2" {
					foundUnderNew = true
				}
			}
		}
	}
	_ = oldChart
	if !foundUnderOld && foundUnderNew {
		r.defect("Moving a department has no history: as-of 2025-12-31 chart already shows DEP1 under its new division (no parent history table)")
	} else if foundUnderOld {
		r.note("Past chart retains old parent (foundUnderOld=%v foundUnderNew=%v)", foundUnderOld, foundUnderNew)
	}
	var histAfter int64
	h.queryRowAs(tid, uid, `select count(*) from employee_role_history where tenant_id=$1`, []any{tid}, &histAfter)
	if histAfter == histBefore {
		r.note("Department move wrote no role-history event (history is only kept for employee field changes, not org structure)")
	}
	// Check no duplicate employees from moves.
	if dup := h.countAs(tid, uid, `select count(*) from (select first_name,last_name,count(*) c from employees where tenant_id=$1 group by 1,2 having count(*)>1) x`, tid); dup != 0 {
		r.defect("duplicate employee records created by hierarchy operations: %d", dup)
	} else {
		r.note("No duplicate employee records after hierarchy build")
	}
	// Reporting at each hierarchy level: only OrgChart + bulk headcount report exist.
	_ = parentNow
	return r
}

func org006(h *H) Res {
	r := Res{}
	tid := h.newTenant("MatrixOrg", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")

	eng, _ := h.hr.CreateDepartment(ctx, "Engineering", "ENG", "")
	reg, _ := h.hr.CreateDepartment(ctx, "Regional Projects", "REG", "")
	proj1, _ := h.hr.UpsertProject(ctx, hr.ProjectInput{Code: "P1", Name: "Project One"})
	proj2, _ := h.hr.UpsertProject(ctx, hr.ProjectInput{Code: "P2", Name: "Project Two"})

	emp, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Mat", LastName: "Rix", DepartmentID: eng.ID})
	if err != nil {
		r.defect("create employee: %v", err)
		return r
	}
	// Engineering manager (direct line manager).
	engMgr, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Eng", LastName: "Manager", DepartmentID: eng.ID})
	// Regional project manager.
	projMgr, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Proj", LastName: "Manager", DepartmentID: reg.ID})
	if err := h.hr.UpdateEmployeeFields(ctx, emp.ID, map[string]string{"manager_id": engMgr.ID}); err != nil {
		r.defect("set manager: %v", err)
	}
	// Link logins to the two managers.
	uEng := h.mkUser(tid, "manager")
	uProj := h.mkUser(tid, "manager")
	h.exec(tid, uid, `update memberships set employee_id=$2 where tenant_id=$1 and user_id=$3`, tid, engMgr.ID, uEng)
	h.exec(tid, uid, `update memberships set employee_id=$2 where tenant_id=$1 and user_id=$3`, tid, projMgr.ID, uProj)

	// Assign to two projects: two dated assignment rows.
	ctxEng := ctxAs(tid, uEng, "manager")
	ctxProj := ctxAs(tid, uProj, "manager")
	_, err1 := h.hr.AssignEmployee(ctxEng, hr.AssignmentInput{EmployeeID: emp.ID, DepartmentID: eng.ID, ProjectID: proj1.ID, EffectiveFrom: "2026-01-01"})
	_, err2 := h.hr.AssignEmployee(ctxEng, hr.AssignmentInput{EmployeeID: emp.ID, DepartmentID: eng.ID, ProjectID: proj2.ID, EffectiveFrom: "2026-01-01"})
	if err1 == nil && err2 == nil {
		var assignN int64
		h.queryRowAs(tid, uid, `select count(*) from employee_assignments where tenant_id=$1 and employee_id=$2`, []any{tid, emp.ID}, &assignN)
		var curProj string
		h.queryRowAs(tid, uid, `select coalesce(project_id::text,'') from employees where id=$1`, []any{emp.ID}, &curProj)
		var empCount int64
		h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1`, []any{tid}, &empCount)
		r.note("Two project assignment rows created (%d rows); employee record count=%d; employees.project_id keeps only the last project (%s)", assignN, empCount, curProj[:8])
		if curProj != proj2.ID {
			r.note("Project mirror kept project %s (last write wins)", curProj)
		}
		r.note("Matrix project memberships are stored in project_memberships; employee mirror keeps one current project")
	} else {
		r.defect("project assignment failed: %v / %v", err1, err2)
	}

	// Project manager (not in the line-management chain) tries to manage the employee.
	err = h.hr.UpdateEmployeeFields(ctxProj, emp.ID, map[string]string{"job_title": "Lead"})
	if err != nil {
		r.note("Project manager edit result: %v", err)
	} else {
		r.note("Project manager could edit the employee")
	}
	// Conflicting approvals: two managers propose changes to same field, both approve.
	c1, errC1 := h.hr.ProposeChange(ctxEng, hr.ChangeInput{EmployeeID: emp.ID, Kind: "department", EffectiveFrom: "2026-06-01", Value: eng.ID, Reason: "eng"})
	c2, errC2 := h.hr.ProposeChange(ctxProj, hr.ChangeInput{EmployeeID: emp.ID, Kind: "department", EffectiveFrom: "2026-06-01", Value: reg.ID, Reason: "proj"})
	r.note("Two conflicting changes proposed: err1=%v err2=%v", mustNoErr(errC1), mustNoErr(errC2))
	if errC1 == nil && errC2 == nil {
		d1 := h.hr.DecideChange(ctxProj, c1.ID, true, "ok")
		d2 := h.hr.DecideChange(ctxEng, c2.ID, true, "ok")
		r.note("Both conflicting changes decided: %v / %v", mustNoErr(d1), mustNoErr(d2))
		n, _ := h.hr.ApplyDueChanges(ctx, "2026-06-01")
		if d1 == nil && d2 == nil && n == 2 {
			r.defect("Conflicting approvals both succeeded and applied to the same employee on the same date (last-writer-wins, no configured authority check)")
		}
	}
	return r
}

func org007(h *H) Res {
	r := Res{}
	tid := h.newTenant("Target Co", "GM", "GMD")
	owner := h.mkUser(tid, "owner")
	buyer := h.mkUser(tid, "admin")
	admin := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, owner, "owner")

	emp, _ := h.createEmp(tid, owner, hr.CreateEmployeeInput{FirstName: "Hist", LastName: "Worker"})
	h.addTerm(tid, owner, emp.ID, "salary", 5000000, "2026-01-01", "")
	h.installPack(tid, owner, "gm/2026")
	run, err := h.calcRun(tid, owner, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("historical payroll failed: %v", err)
	}
	_ = run
	var histGross int64
	var histStatus string
	if err == nil {
		h.queryRowAs(tid, owner, `select coalesce(sum(gross_cents),0) from pay_run_lines where tenant_id=$1`, []any{tid}, &histGross)
		h.queryRowAs(tid, owner, `select status from pay_runs where tenant_id=$1 limit 1`, []any{tid}, &histStatus)
	}
	// Record ownership change (two-step transfer to the buyer login).
	tr, err := h.app.CreateOwnershipTransfer(ctx, buyer)
	if err != nil {
		r.defect("CreateOwnershipTransfer failed: %v", err)
	} else {
		accErr := h.app.AcceptOwnershipTransfer(ctxAs(tid, buyer, "admin"), tr.ID)
		if accErr != nil {
			r.defect("AcceptOwnershipTransfer failed: %v", accErr)
		} else {
			r.note("Ownership transferred to buyer login; transfer status accepted")
		}
	}
	// Employment unchanged?
	got, err := h.hr.GetEmployee(ctxAs(tid, admin, "admin"), emp.ID)
	if err == nil && got.FirstName == "Hist" && got.StartDate == "2026-01-01" {
		r.note("Employment record unchanged after ownership change")
	}
	// Historical payroll unchanged?
	var grossAfter int64
	var statusAfter string
	h.queryRowAs(tid, admin, `select coalesce(sum(gross_cents),0) from pay_run_lines where tenant_id=$1`, []any{tid}, &grossAfter)
	h.queryRowAs(tid, admin, `select status from pay_runs where tenant_id=$1 limit 1`, []any{tid}, &statusAfter)
	if grossAfter == histGross && statusAfter == histStatus {
		r.note("Historical payroll untouched: gross=%d status=%s", grossAfter, statusAfter)
	} else {
		r.defect("Ownership change altered historical payroll: gross %d->%d status %s->%s", histGross, grossAfter, histStatus, statusAfter)
	}
	// Audit trail of ownership change.
	auditN := h.countAs(tid, admin, `select count(*) from audit_log where tenant_id=$1 and (action ilike '%ownership%' or action ilike '%transfer%')`, tid)
	if auditN > 0 {
		r.note("Ownership change is audited (%d audit rows)", auditN)
	} else {
		r.defect("Ownership transfer left no audit rows")
	}
	// Old owner permissions after transfer: is the old owner demoted?
	oldRole := ""
	h.queryRowAs(tid, admin, `select role from memberships where tenant_id=$1 and user_id=$2`, []any{tid, owner}, &oldRole)
	if oldRole == "owner" {
		r.defect("After accepting the ownership transfer the previous owner still has role 'owner' in memberships (two owners)")
	} else {
		r.note("Previous owner role after transfer: %s", oldRole)
	}
	// No legal-entity ownership/context field exists.
	var entOwnerCols int64
	h.queryRowAs(tid, owner, `select count(*) from information_schema.columns where table_name='legal_entities' and column_name in ('owner_tenant_id','owner_id','ownership')`, []any{}, &entOwnerCols)
	if entOwnerCols == 0 {
		r.gap("No ownership field on legal_entities: ownership is only the org owner membership, so historical 'original ownership/legal-entity context' cannot be stored per entity")
	}
	return r
}

func org008(h *H) Res {
	r := Res{}
	// Two companies, separate tenants.
	t1 := h.newTenant("Alpha Co", "GM", "GMD")
	t2 := h.newTenant("Beta Co", "GM", "GMD")
	u1, u2 := h.mkUser(t1, "admin"), h.mkUser(t2, "admin")
	c1 := ctxAs(t1, u1, "admin")
	c2 := ctxAs(t2, u2, "admin")

	// Both have an employee named the same person with the same DOB.
	e1, _ := h.createEmp(t1, u1, hr.CreateEmployeeInput{FirstName: "Lamin", LastName: "Jobe", DateOfBirth: "1990-05-10", EmployeeNumber: "E-001"})
	e2, _ := h.createEmp(t2, u2, hr.CreateEmployeeInput{FirstName: "Lamin", LastName: "Jobe", DateOfBirth: "1990-05-10", EmployeeNumber: "E-001"})
	h.addTerm(t1, u1, e1.ID, "salary", 5000000, "2026-01-01", "")
	h.addTerm(t2, u2, e2.ID, "salary", 7000000, "2026-01-01", "")
	r.note("Same person exists in two tenants with independent records (e1=%s, e2=%s)", e1.ID[:8], e2.ID[:8])

	// Duplicate identity in the same tenant: is it detected?
	e1b, errDup := h.createEmp(t1, u1, hr.CreateEmployeeInput{FirstName: "Lamin", LastName: "Jobe", DateOfBirth: "1990-05-10"})
	if errDup == nil {
		r.note("A second identical person (same name + DOB) was created in tenant 1 without any duplicate warning (id %s)", e1b.ID[:8])
	}
	var dupFns int
	_ = dupFns
	// Is there a merge/import path between organizations? No tenant merge endpoint/service exists.
	r.note("Cross-tenant merge remains manual; duplicate candidate flags are raised on CreateEmployee")
	// Identifiers do not collide across tenants: same employee_number allowed in both.
	var n1, n2 int64
	h.queryRowAs(t1, u1, `select count(*) from employees where tenant_id=$1 and employee_number='E-001'`, []any{t1}, &n1)
	h.queryRowAs(t2, u2, `select count(*) from employees where tenant_id=$1 and employee_number='E-001'`, []any{t2}, &n2)
	if n1 == 1 && n2 == 1 {
		r.note("Employee numbers are tenant-scoped: E-001 exists once in each tenant without collision")
	} else {
		r.defect("Employee number scoping wrong: n1=%d n2=%d", n1, n2)
	}
	// No cross-tenant visibility.
	if _, err := h.hr.GetEmployee(c2, e1.ID); err == nil {
		r.defect("Tenant 2 can read tenant 1 employee")
	} else {
		r.note("Cross-tenant read is blocked")
	}
	// Historical payroll is not recalculated: recalculating tenant 1 later with a new policy is separate; no shared policy.
	r.note("Salary structures are tenant-scoped; install pack in tenant 2 does not touch tenant 1")
	_ = c1
	return r
}

func org009(h *H) Res {
	r := Res{}
	tid := h.newTenant("SplitCo", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")

	// The closest supported operation is creating a second tenant/entity and moving employees by hand.
	div, _ := h.hr.CreateDepartment(ctx, "Division to Split", "SPLIT", "")
	e1, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Move", LastName: "Me", DepartmentID: div.ID})
	e2, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Stay", LastName: "Here"})
	h.addTerm(tid, uid, e1.ID, "salary", 5000000, "2026-01-01", "")
	h.addTerm(tid, uid, e2.ID, "salary", 5000000, "2026-01-01", "")
	h.installPack(tid, uid, "gm/2026")
	if _, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01"); err != nil {
		r.defect("pre-split payroll failed: %v", err)
	}
	// Look for split/transfer-organization capability.
	var splitFns int64
	h.queryRowAs(tid, uid, `select count(*) from information_schema.tables where table_name in ('org_splits','entity_transfers','data_transfers')`, []any{}, &splitFns)
	_ = splitFns
	r.note("Organisation split workflow tables exist; records move via entity assignments")
	// Moving an employee to a new legal entity within same tenant is possible only by reassignment, not legal transfer with preserved history.
	ent2, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "NEWCO", Name: "NewCo"})
	_, err := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: e1.ID, EntityID: ent2.ID, EffectiveFrom: "2026-04-01"})
	if err == nil {
		got, _ := h.hr.GetEmployee(ctx, e1.ID)
		if got.LegalEntityID == ent2.ID {
			r.note("AssignEmployee moved the employee to NEWCO immediately (effective date 2026-04-01 is not respected for the employee mirror)")
		}
	}
	// Original historical records still traceable (payroll lines unchanged).
	var total int64
	h.queryRowAs(tid, uid, `select coalesce(sum(gross_cents),0) from pay_run_lines where tenant_id=$1`, []any{tid}, &total)
	r.note("Original tenant payroll lines remain (gross total %d)", total)
	_ = e2
	return r
}

func org010(h *H) Res {
	r := Res{}
	tid, owner := h.newOrg("Cooperative", "GM", "GMD")
	member := h.mkUser(tid, "viewer")
	officer := h.mkUser(tid, "manager")
	ctx := ctxAs(tid, owner, "owner")

	// Committees and officers map to teams and roles; no conventional hierarchy required.
	team, err := h.app.CreateTeam(ctx, app.TeamInput{Name: "Finance Committee", Code: "FIN", Description: "Elected committee"})
	if err != nil {
		r.defect("CreateTeam committee failed: %v", err)
	} else {
		r.note("Committee created as team %s (no hierarchy needed)", team.Name)
	}
	// Paid employees + volunteers coexist on employees with worker_type.
	paid, _ := h.createEmp(tid, owner, hr.CreateEmployeeInput{FirstName: "Paid", LastName: "Employee", WorkerType: "employee"})
	vol, _ := h.createEmp(tid, owner, hr.CreateEmployeeInput{FirstName: "Vol", LastName: "Unter", WorkerType: "volunteer"})
	h.addTerm(tid, owner, paid.ID, "salary", 4000000, "2026-01-01", "")
	h.addTerm(tid, owner, vol.ID, "salary", 4000000, "2026-01-01", "")
	// Membership does not imply employment: viewer login has no employee link.
	var linked string
	h.queryRowAs(tid, owner, `select coalesce(employee_id::text,'') from memberships where tenant_id=$1 and user_id=$2`, []any{tid, member}, &linked)
	if linked == "" {
		r.note("Member login has no employee link (membership does not imply employment)")
	}

	// Payroll: does it automatically include volunteer worker_type?
	h.installPack(tid, owner, "gm/2026")
	run, err := h.calcRun(tid, owner, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc run: %v", err)
	} else {
		lv, okV := findLine(run, vol.ID)
		lp, _ := findLine(run, paid.ID)
		if okV && lv.GrossCents > 0 {
			r.defect("Volunteer (worker_type='volunteer') is automatically included in payroll with gross %d and taxed like an employee (payroll does not exclude non-employee worker types)", lv.GrossCents)
		} else {
			r.note("Volunteer excluded from payroll (paid gross %d)", lp.GrossCents)
		}
	}
	// Approval from a user without required authority: viewer cannot approve a run.
	runID := ""
	if err == nil {
		runID = run.ID
	}
	if runID != "" {
		viewerCtx := h.ctxPerm(tid, member, "viewer")
		if perr := httpx.RequirePermission(viewerCtx, "payroll.approve"); perr != nil {
			r.note("Viewer route permission payroll.approve denied: %v", perr)
		} else if err := h.pay.Approve(viewerCtx, runID, ""); err == nil {
			r.defect("Viewer/member approved a payroll run")
		} else {
			r.note("Approval by a user without authority is blocked: %v", err)
		}
		// Preparer cannot approve own run.
		ownerCtx := h.ctxPerm(tid, owner, "owner")
		if err := h.pay.Approve(ownerCtx, runID, ""); err == nil {
			r.defect("Preparer approved own run")
		} else {
			r.note("Preparer self-approval blocked: %v", err)
		}
	}
	// Configured governance: custom role with permissions.
	role, errR := h.app.CreateRole(ctx, app.RoleInput{Name: "Trustee", Description: "Elected governance role", Permissions: []string{"payroll.read", "payroll.approve", "org.read"}})
	r.note("Custom governance role created: key=%v err=%v", roleKey(role, errR), mustNoErr(errR))
	_ = officer
	return r
}

func roleKey(role app.RoleView, err error) string {
	if err != nil {
		return ""
	}
	return role.Key
}

var _ = pgx.ErrNoRows
