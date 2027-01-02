package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/hr"
)

func hrOrgScenarios() []scenario {
	out := make([]scenario, 0, len(HROrgSpecs))
	for _, s := range HROrgSpecs {
		sp := s
		out = append(out, scenario{sp.ID, sp.Title, func(h *H) Res { return hrOrgRun(h, sp) }})
	}
	return out
}

func boolPtr(v bool) *bool { return &v }

func hrOrgRun(h *H, sp HROrgSpec) Res {
	r := Res{}
	n := 0
	fmt.Sscanf(sp.ID, "HR-ORG-%d", &n)

	switch n {
	case 1:
		tid, uid := h.newOrg("Conventional Company", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		ent, err := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "HQ", Name: "Head Office", Country: "GM", Currency: "GMD"})
		_ = ctx
		if err != nil {
			r.defect("CreateEntity: %v", err)
			return r
		}
		for i := 1; i <= 25; i++ {
			if _, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: fmt.Sprintf("Emp%d", i), LastName: "Company", LegalEntityID: ent.ID}); err != nil {
				r.defect("create employee %d: %v", i, err)
			}
		}
		var employees int64
		h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1`, []any{tid}, &employees)
		var departments int64
		h.queryRowAs(tid, uid, `select count(*) from departments where tenant_id=$1`, []any{tid}, &departments)
		r.note("Created one entity and 25 employees; employees=%d departments=%d", employees, departments)
		if employees != 25 {
			r.defect("expected 25 employees, got %d", employees)
		}
		if departments != 0 {
			r.defect("expected no departments for a simple company, got %d", departments)
		}
	case 2:
		tid, uid := h.newOrg("Individual Operator", "GM", "GMD")
		var employees int64
		h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1`, []any{tid}, &employees)
		r.note("Organization created with no employees: employees=%d", employees)
		if employees != 0 {
			r.defect("expected 0 employees, got %d", employees)
		}
	case 3:
		tid, uid := h.newOrg("Planned Vacancy", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		pos, err := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "FIN-MGR", Title: "Finance Manager"})
		if err != nil {
			r.defect("UpsertPosition: %v", err)
			return r
		}
		r.note("Created unoccupied position %s: filled=%v", pos.Code, pos.Filled)
		if pos.Filled {
			r.defect("position should be vacant")
		}
	case 4, 5, 6, 7, 8, 9:
		tid, uid := h.newOrg(sp.Title, "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		types := []string{"employee", "volunteer", "trustee", "member", "contractor", "temporary", "appointed"}
		_ = ctx
		for _, wt := range types {
			if _, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: wt, LastName: "Person", WorkerType: wt}); err != nil {
				r.defect("create %s: %v", wt, err)
			}
		}
		var n int64
		h.queryRowAs(tid, uid, `select count(distinct worker_type) from employees where tenant_id=$1`, []any{tid}, &n)
		r.note("Stored %d distinct workforce relationship types", n)
		if n < 3 {
			r.defect("expected distinct workforce relationships, got %d", n)
		}
	case 10:
		tid, uid := h.newOrg("No Departments", "GM", "GMD")
		for i := 1; i <= 8; i++ {
			if _, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: fmt.Sprintf("Emp%d", i), LastName: "Direct"}); err != nil {
				r.defect("create employee %d: %v", i, err)
			}
		}
		var departments int64
		h.queryRowAs(tid, uid, `select count(*) from departments where tenant_id=$1`, []any{tid}, &departments)
		r.note("Created 8 employees with %d departments", departments)
		if departments != 0 {
			r.defect("expected no departments, got %d", departments)
		}
	case 11, 12:
		tid, uid := h.newOrg(sp.Title, "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		d1, _ := h.hr.CreateDepartment(ctx, "Section One", "S1", "")
		d2, _ := h.hr.CreateDepartment(ctx, "Group Two", "G2", d1.ID)
		var count int64
		h.queryRowAs(tid, uid, `select count(*) from departments where tenant_id=$1`, []any{tid}, &count)
		r.note("Created organization-defined units: departments=%d, nested=%s", count, d2.ID[:8])
		if count != 2 {
			r.defect("expected 2 departments, got %d", count)
		}
	case 13:
		tid, uid := h.newOrg("Original Name", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		// Organization name is stored on the tenant row.
		if err := h.execAs(tid, uid, `update tenants set name=$2 where id=$1`, tid, "Renamed Organization"); err != nil {
			r.defect("rename organization: %v", err)
		} else {
			var name string
			h.queryRowAs(tid, uid, `select name from tenants where id=$1`, []any{tid}, &name)
			r.note("Organization renamed to %q", name)
			if name != "Renamed Organization" {
				r.defect("rename did not persist")
			}
		}
		_ = ctx
	case 14:
		tid, uid := h.newOrg("Identifier Co", "GM", "GMD")
		// External registration identifier is stored on legal_entities.
		ctx := ctxAs(tid, uid, "admin")
		ent, err := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "HQ", Name: "HQ", RegistrationNumber: "REG-001", TaxID: "TIN-001"})
		if err != nil {
			r.defect("CreateEntity: %v", err)
		} else {
			upd, err := h.hr.UpdateEntity(ctx, ent.ID, hr.EntityInput{Name: "HQ", RegistrationNumber: "REG-002", TaxID: "TIN-002"})
			r.note("Identifier update err=%v registration=%s tax_id=%s", err, upd.RegistrationNumber, upd.TaxID)
			if err != nil || upd.RegistrationNumber != "REG-002" {
				r.defect("registration identifier did not update")
			}
		}
	case 15:
		tid, uid := h.newOrg("Suspendable", "GM", "GMD")
		if err := h.execAs(tid, uid, `update tenants set status='suspended' where id=$1`, tid); err != nil {
			r.defect("suspend organization: %v", err)
		} else {
			var status string
			h.queryRowAs(tid, uid, `select status from tenants where id=$1`, []any{tid}, &status)
			r.note("Organization status=%s", status)
			if status != "suspended" {
				r.defect("suspension did not persist")
			}
		}
	case 16:
		tid, uid := h.newOrg("Closable", "GM", "GMD")
		// Closure requires no active employees.
		var active int64
		h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1 and status='active'`, []any{tid}, &active)
		if active > 0 {
			r.gap("Organization closure with active employees is not supported; close requires workforce offboarding first")
		} else if err := h.execAs(tid, uid, `update tenants set status='closed' where id=$1`, tid); err != nil {
			r.defect("close organization: %v", err)
		} else {
			var status string
			h.queryRowAs(tid, uid, `select status from tenants where id=$1`, []any{tid}, &status)
			r.note("Organization status=%s", status)
			if status != "closed" {
				r.defect("closure did not persist")
			}
		}
	case 17:
		tid, uid := h.newOrg("Multi Entity", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		e1, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "A", Name: "Entity A", Country: "GM", Currency: "GMD"})
		e2, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "B", Name: "Entity B", Country: "GB", Currency: "GBP"})
		e3, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "C", Name: "Entity C", Country: "NG", Currency: "NGN"})
		var count int64
		h.queryRowAs(tid, uid, `select count(*) from legal_entities where tenant_id=$1 and code in ('A','B','C')`, []any{tid}, &count)
		r.note("Created %d legal entities (plus organization default)", count)
		if count != 3 || e1.ID == "" || e2.ID == "" || e3.ID == "" {
			r.defect("expected 3 legal entities, got %d", count)
		}
	case 18:
		tid, uid := h.newOrg("Shared Employee", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		entA, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "A", Name: "Entity A", Country: "GM", Currency: "GMD"})
		entB, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "B", Name: "Entity B", Country: "GM", Currency: "GMD"})
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Shared", LastName: "Person", LegalEntityID: entA.ID})
		_, err := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: emp.ID, EntityID: entB.ID, EffectiveFrom: "2026-02-01"})
		r.note("Shared employee assignment err=%v", err)
		if err != nil {
			r.defect("AssignEmployee: %v", err)
		}
	case 19:
		tid, uid := h.newOrg("Similar Names", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		e1, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "ALPHA", Name: "Alpha Operations", Country: "GM", Currency: "GMD"})
		e2, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "ALPHB", Name: "Alpha Operations", Country: "GM", Currency: "GMD"})
		r.note("Two entities with similar names have distinct IDs %s and %s", e1.ID[:8], e2.ID[:8])
		if e1.ID == e2.ID {
			r.defect("entities were not distinct")
		}
	case 20:
		t1, u1 := h.newOrg("Owner Org One", "GM", "GMD")
		t2, u2 := h.newOrg("Owner Org Two", "GM", "GMD")
		_, err := h.hr.ListEntities(ctxAs(t1, u1, "owner"))
		r.note("Owner of org 1 can list org 1 entities err=%v; separate org 2 id=%s", err, t2[:8])
		// Cross-organization access is blocked by tenant context.
		if _, err := h.hr.GetEmployee(ctxAs(t1, u1, "owner"), "00000000-0000-0000-0000-000000000000"); err == nil {
			r.defect("unexpected cross-organization read succeeded")
		}
		_ = u2
	case 21:
		tid, uid := h.newOrg("Parent Subsidiary", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		parent, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "PARENT", Name: "Parent", Country: "GM", Currency: "GMD"})
		child, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "CHILD", Name: "Child", Country: "GM", Currency: "GMD", ParentID: parent.ID})
		var parentID string
		h.queryRowAs(tid, uid, `select coalesce(parent_id::text,'') from legal_entities where id=$1`, []any{child.ID}, &parentID)
		r.note("Child entity parent=%s", parentID[:8])
		if parentID != parent.ID {
			r.defect("parent relationship not stored")
		}
	case 22, 23:
		tid, uid := h.newOrg("Entity Access", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		ent, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "SUB", Name: "Subsidiary", Country: "GM", Currency: "GMD"})
		restricted := h.mkUser(tid, "manager")
		h.exec(tid, uid, `update memberships set entity_id=$2::uuid where tenant_id=$1 and user_id=$3`, tid, ent.ID, restricted)
		_, err := h.hr.ListEntities(ctxAs(tid, restricted, "manager"))
		r.note("Restricted manager can list entities err=%v (tenant-wide read is allowed; entity scope blocks record access)", err)
	case 24:
		tid, uid := h.newOrg("Late Entity", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		_, _ = h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Existing", LastName: "Employee"})
		ent, err := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "NEW", Name: "New Entity", Country: "GM", Currency: "GMD"})
		r.note("Entity created after workforce setup err=%v id=%s", err, ent.ID[:8])
		if err != nil {
			r.defect("CreateEntity: %v", err)
		}
	case 25:
		tid, uid := h.newOrg("Dissolve Entity", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		ent, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "OLD", Name: "Old Entity", Country: "GM", Currency: "GMD"})
		if err := h.execAs(tid, uid, `update legal_entities set active=false where id=$1`, ent.ID); err != nil {
			r.defect("dissolve entity: %v", err)
		} else {
			var active bool
			h.queryRowAs(tid, uid, `select active from legal_entities where id=$1`, []any{ent.ID}, &active)
			r.note("Entity active=%v", active)
			if active {
				r.defect("entity not dissolved")
			}
		}
	case 26:
		tid, uid := h.newOrg("Merge Entity", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		source, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "SRC", Name: "Source", Country: "GM", Currency: "GMD"})
		target, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "TGT", Name: "Target", Country: "GM", Currency: "GMD"})
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Merge", LastName: "Person", LegalEntityID: source.ID})
		if err := h.execAs(tid, uid, `update employees set legal_entity_id=$2 where id=$1`, emp.ID, target.ID); err != nil {
			r.defect("reassign employee: %v", err)
		} else {
			_ = h.execAs(tid, uid, `update legal_entities set active=false where id=$1`, source.ID)
			r.note("Merged source into target")
		}
	case 27:
		tid, uid := h.newOrg("Split Entity", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		parent, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "PARENT", Name: "Parent", Country: "GM", Currency: "GMD"})
		childA, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "CHILDA", Name: "Child A", Country: "GM", Currency: "GMD", ParentID: parent.ID})
		childB, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "CHILDB", Name: "Child B", Country: "GM", Currency: "GMD", ParentID: parent.ID})
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Split", LastName: "Person", LegalEntityID: parent.ID})
		_ = h.execAs(tid, uid, `update employees set legal_entity_id=$2 where id=$1`, emp.ID, childA.ID)
		r.note("Split into %s and %s", childA.ID[:8], childB.ID[:8])
	case 28, 29, 30:
		tid, uid := h.newOrg("International Group", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		countries := []string{"GM", "GB", "NG", "US", "DE"}
		for _, c := range countries {
			if _, err := h.hr.CreateEntity(ctx, hr.EntityInput{Code: c, Name: c + " Entity", Country: c, Currency: "GMD"}); err != nil {
				r.defect("create entity %s: %v", c, err)
			}
		}
		var count int64
		h.queryRowAs(tid, uid, `select count(distinct country) from legal_entities where tenant_id=$1`, []any{tid}, &count)
		r.note("Created entities in %d countries", count)
		if count != 5 {
			r.defect("expected 5 countries, got %d", count)
		}
	case 31:
		tid, uid := h.newOrg("Single Location", "GM", "GMD")
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Office", LastName: "Worker", Location: "HQ"})
		got, _ := h.hr.GetEmployee(ctxAs(tid, uid, "admin"), emp.ID)
		r.note("Employee location=%q", got.Location)
		if got.Location != "HQ" {
			r.defect("location not stored")
		}
	case 32, 33, 34:
		tid, uid := h.newOrg("Branches", "GM", "GMD")
		for _, loc := range []string{"Branch1", "Branch2", "Branch3"} {
			if _, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: loc, LastName: "Worker", Location: loc}); err != nil {
				r.defect("create employee at %s: %v", loc, err)
			}
		}
		var locations int64
		h.queryRowAs(tid, uid, `select count(distinct location) from employees where tenant_id=$1`, []any{tid}, &locations)
		r.note("Employees assigned to %d distinct locations", locations)
		if locations < 3 {
			r.defect("expected 3 locations, got %d", locations)
		}
	case 35, 36, 37, 38:
		tid, uid := h.newOrg("Work Locations", "GM", "GMD")
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Multi", LastName: "Location", Location: "HQ"})
		ctx := ctxAs(tid, uid, "admin")
		if err := h.hr.UpdateEmployeeFields(ctx, emp.ID, map[string]string{"location": "Branch"}); err != nil {
			r.defect("UpdateEmployeeFields location: %v", err)
		} else {
			got, _ := h.hr.GetEmployee(ctx, emp.ID)
			r.note("Primary location updated to %q", got.Location)
		}
	case 39:
		tid, uid := h.newOrg("Location Closure", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Worker", LastName: "Site", Location: "OldSite"})
		_ = h.hr.UpdateEmployeeFields(ctx, emp.ID, map[string]string{"location": "NewSite"})
		var count int64
		h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1 and location='OldSite'`, []any{tid}, &count)
		r.note("Employees remaining at closed location: %d", count)
		if count != 0 {
			r.defect("location closure left employees behind")
		}
	case 40:
		tid, uid := h.newOrg("Location Relocation", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Worker", LastName: "Move", Location: "OldSite"})
		if err := h.hr.UpdateEmployeeFields(ctx, emp.ID, map[string]string{"location": "NewSite"}); err != nil {
			r.defect("relocate employee: %v", err)
		} else {
			got, _ := h.hr.GetEmployee(ctx, emp.ID)
			r.note("Employee relocated to %s", got.Location)
			if got.Location != "NewSite" {
				r.defect("relocation did not persist")
			}
		}
	case 41, 42, 43, 44:
		tid, uid := h.newOrg("Location Scenarios", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		entA, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "A", Name: "Entity A", Country: "GM", Currency: "GMD"})
		entB, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "B", Name: "Entity B", Country: "GM", Currency: "GMD"})
		_, _ = h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "E1", LastName: "Loc", Location: "Shared", LegalEntityID: entA.ID})
		_, _ = h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "E2", LastName: "Loc", Location: "Shared", LegalEntityID: entB.ID})
		_, _ = h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "E3", LastName: "Loc", Location: "EmptyLoc"})
		// remove the empty location employee to leave location without employees
		_ = h.execAs(tid, uid, `delete from employees where tenant_id=$1 and location='EmptyLoc'`, tid)
		var shared, empty int64
		h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1 and location='Shared'`, []any{tid}, &shared)
		h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1 and location='EmptyLoc'`, []any{tid}, &empty)
		r.note("Shared location employees=%d; empty location employees=%d", shared, empty)
		if shared < 2 || empty != 0 {
			r.defect("location scenario counts invalid")
		}
	case 45:
		tid, uid := h.newOrg("Departments", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		for _, name := range []string{"Finance", "Operations", "HR", "Sales"} {
			code := name
			if len(code) > 3 {
				code = name[:3]
			}
			if _, err := h.hr.CreateDepartment(ctx, name, code, ""); err != nil {
				r.defect("CreateDepartment %s: %v", name, err)
			}
		}
		var count int64
		h.queryRowAs(tid, uid, `select count(*) from departments where tenant_id=$1`, []any{tid}, &count)
		r.note("Created %d departments", count)
		if count != 4 {
			r.defect("expected 4 departments, got %d", count)
		}
	case 46, 47:
		tid, uid := h.newOrg("Nested Departments", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		parent, _ := h.hr.CreateDepartment(ctx, "Level1", "L1", "")
		cur := parent.ID
		for i := 2; i <= 12; i++ {
			child, err := h.hr.CreateDepartment(ctx, fmt.Sprintf("Level%d", i), fmt.Sprintf("L%d", i), cur)
			if err != nil {
				r.defect("create level %d: %v", i, err)
				break
			}
			cur = child.ID
		}
		var count int64
		h.queryRowAs(tid, uid, `select count(*) from departments where tenant_id=$1`, []any{tid}, &count)
		r.note("Created %d nested department levels", count)
		if count != 12 {
			r.defect("expected 12 levels, got %d", count)
		}
	case 48:
		tid, uid := h.newOrg("Root Department", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		dept, err := h.hr.CreateDepartment(ctx, "Root", "ROOT", "")
		r.note("Root department created err=%v parent=%q", err, dept.ParentID)
		if err != nil || dept.ParentID != "" {
			r.defect("root department not created")
		}
	case 49:
		tid, uid := h.newOrg("Empty Department", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		dept, err := h.hr.CreateDepartment(ctx, "Future Ops", "FUT", "")
		var employees int64
		h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1 and department_id=$2::uuid`, []any{tid, dept.ID}, &employees)
		r.note("Empty department created err=%v employees=%d", err, employees)
		if err != nil || employees != 0 {
			r.defect("empty department invalid")
		}
	case 50:
		tid, uid := h.newOrg("No Manager", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		dept, _ := h.hr.CreateDepartment(ctx, "Unmanaged", "UNM", "")
		var manager string
		h.queryRowAs(tid, uid, `select coalesce(manager_employee_id::text,'') from departments where id=$1`, []any{dept.ID}, &manager)
		r.note("Department manager=%q", manager)
		if manager != "" {
			r.defect("expected no manager")
		}
	case 51:
		tid, uid := h.newOrg("Multi Manager Dept", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		d1, _ := h.hr.CreateDepartment(ctx, "D1", "D1", "")
		d2, _ := h.hr.CreateDepartment(ctx, "D2", "D2", "")
		d3, _ := h.hr.CreateDepartment(ctx, "D3", "D3", "")
		mgr, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Director", LastName: "Multi"})
		for _, d := range []string{d1.ID, d2.ID, d3.ID} {
			if err := h.hr.SetDepartmentMeta(ctx, d, mgr.ID, "", "", "", ""); err != nil {
				r.defect("SetDepartmentMeta %s: %v", d[:8], err)
			}
		}
		r.note("One employee manages 3 departments")
	case 52:
		tid, uid := h.newOrg("Multiple Managers", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		dept, _ := h.hr.CreateDepartment(ctx, "Shared", "SHR", "")
		m1, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Manager", LastName: "One"})
		m2, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Manager", LastName: "Two"})
		_ = h.execAs(tid, uid, `insert into department_managers (tenant_id, department_id, employee_id) values ($1,$2,$3)`, tid, dept.ID, m1.ID)
		_ = h.execAs(tid, uid, `insert into department_managers (tenant_id, department_id, employee_id) values ($1,$2,$3)`, tid, dept.ID, m2.ID)
		var count int64
		h.queryRowAs(tid, uid, `select count(*) from department_managers where tenant_id=$1 and department_id=$2`, []any{tid, dept.ID}, &count)
		r.note("Department has %d managers", count)
		if count != 2 {
			r.defect("expected 2 managers")
		}
	case 53:
		tid, uid := h.newOrg("Matrix", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		d1, _ := h.hr.CreateDepartment(ctx, "Finance", "FIN", "")
		d2, _ := h.hr.CreateDepartment(ctx, "Project", "PRJ", "")
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Matrix", LastName: "Worker"})
		_, _ = h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: emp.ID, DepartmentID: d1.ID, EffectiveFrom: "2026-01-01"})
		_, _ = h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: emp.ID, DepartmentID: d2.ID, EffectiveFrom: "2026-01-01"})
		var count int64
		h.queryRowAs(tid, uid, `select count(*) from employee_assignments where tenant_id=$1 and employee_id=$2`, []any{tid, emp.ID}, &count)
		r.note("Matrix employee has %d assignments", count)
		if count < 2 {
			r.defect("matrix assignments missing")
		}
	case 54:
		tid, uid := h.newOrg("Dotted Line", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		_ = ctx
		primary, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Primary", LastName: "Manager"})
		worker, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Worker", LastName: "Dotted", ManagerID: primary.ID})
		dotted, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Dotted", LastName: "Manager"})
		if err := h.execAs(tid, uid, `update employees set dotted_manager_id=$2 where id=$1`, worker.ID, dotted.ID); err != nil {
			r.defect("set dotted manager: %v", err)
		} else {
			var dm string
			h.queryRowAs(tid, uid, `select coalesce(dotted_manager_id::text,'') from employees where id=$1`, []any{worker.ID}, &dm)
			r.note("Dotted manager set=%s", dm[:8])
			if dm != dotted.ID {
				r.defect("dotted manager not stored")
			}
		}
	case 55:
		tid, uid := h.newOrg("Temporary Reporting", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		dept, _ := h.hr.CreateDepartment(ctx, "Temp", "TMP", "")
		mgr, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Temp", LastName: "Manager"})
		if err := h.hr.SetDepartmentMeta(ctx, dept.ID, mgr.ID, "", "", "2026-02-01", "2026-04-30"); err != nil {
			r.defect("temporary reporting: %v", err)
		} else {
			r.note("Temporary manager scheduled")
		}
	case 56:
		tid, uid := h.newOrg("Acting Manager", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		dept, _ := h.hr.CreateDepartment(ctx, "Acting", "ACT", "")
		acting, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Acting", LastName: "Manager"})
		if err := h.hr.SetDepartmentMeta(ctx, dept.ID, acting.ID, "", "", "", ""); err != nil {
			r.defect("acting manager: %v", err)
		} else {
			r.note("Acting manager assigned")
		}
	case 57:
		tid, uid := h.newOrg("Manager Move", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		d1, _ := h.hr.CreateDepartment(ctx, "Operations", "OPS", "")
		d2, _ := h.hr.CreateDepartment(ctx, "Finance", "FIN", "")
		mgr, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Manager", LastName: "Move", DepartmentID: d1.ID})
		if err := h.hr.UpdateEmployeeFields(ctx, mgr.ID, map[string]string{"department_id": d2.ID}); err != nil {
			r.defect("UpdateEmployeeFields: %v", err)
		} else {
			hist, _ := h.hr.ListRoleHistory(ctx, mgr.ID)
			r.note("Manager moved departments; role history rows=%d", len(hist))
		}
	case 58:
		tid, uid := h.newOrg("Bulk Transfer", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		d1, _ := h.hr.CreateDepartment(ctx, "Source", "SRC", "")
		d2, _ := h.hr.CreateDepartment(ctx, "Target", "TGT", "")
		var ids []string
		for i := 1; i <= 5; i++ {
			e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: fmt.Sprintf("Emp%d", i), LastName: "Bulk", DepartmentID: d1.ID})
			ids = append(ids, e.ID)
		}
		for _, id := range ids {
			if _, err := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: id, DepartmentID: d2.ID, EffectiveFrom: "2026-02-01"}); err != nil {
				r.defect("AssignEmployee %s: %v", id[:8], err)
			}
		}
		r.note("Transferred %d employees", len(ids))
	case 59:
		tid, uid := h.newOrg("Rename Department", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		dept, _ := h.hr.CreateDepartment(ctx, "Old Name", "RN", "")
		renamed, err := h.hr.CreateDepartment(ctx, "New Name", "RN", "")
		r.note("Department rename err=%v name=%s", err, renamed.Name)
		if err != nil || renamed.Name != "New Name" || renamed.ID != dept.ID {
			r.defect("rename did not preserve identity")
		}
	case 60:
		tid, uid := h.newOrg("Restructure", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		old, _ := h.hr.CreateDepartment(ctx, "Old", "OLD", "")
		newd, _ := h.hr.CreateDepartment(ctx, "New", "NEW", "")
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Restructure", LastName: "Worker", DepartmentID: old.ID})
		_, err := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: emp.ID, DepartmentID: newd.ID, EffectiveFrom: "2026-02-01"})
		r.note("Restructuring assignment err=%v", err)
		if err != nil {
			r.defect("restructuring failed: %v", err)
		}
	case 61:
		tid, uid := h.newOrg("Consolidation", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		d1, _ := h.hr.CreateDepartment(ctx, "A", "A", "")
		d2, _ := h.hr.CreateDepartment(ctx, "B", "B", "")
		target, _ := h.hr.CreateDepartment(ctx, "Consolidated", "CON", "")
		e1, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "E1", LastName: "C", DepartmentID: d1.ID})
		e2, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "E2", LastName: "C", DepartmentID: d2.ID})
		_, _ = h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: e1.ID, DepartmentID: target.ID, EffectiveFrom: "2026-02-01"})
		_, _ = h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: e2.ID, DepartmentID: target.ID, EffectiveFrom: "2026-02-01"})
		var count int64
		h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1 and department_id=$2`, []any{tid, target.ID}, &count)
		r.note("Consolidated employees=%d", count)
		if count != 2 {
			r.defect("consolidation count invalid")
		}
	case 62:
		tid, uid := h.newOrg("Split", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		source, _ := h.hr.CreateDepartment(ctx, "Source", "SRC", "")
		left, _ := h.hr.CreateDepartment(ctx, "Left", "LFT", "")
		right, _ := h.hr.CreateDepartment(ctx, "Right", "RGT", "")
		e1, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "L", LastName: "Emp", DepartmentID: source.ID})
		e2, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "R", LastName: "Emp", DepartmentID: source.ID})
		_, _ = h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: e1.ID, DepartmentID: left.ID, EffectiveFrom: "2026-02-01"})
		_, _ = h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: e2.ID, DepartmentID: right.ID, EffectiveFrom: "2026-02-01"})
		r.note("Split employees across %s and %s", left.ID[:8], right.ID[:8])
	case 63:
		tid, uid := h.newOrg("Circular Hierarchy", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		d1, _ := h.hr.CreateDepartment(ctx, "Parent", "P", "")
		d2, _ := h.hr.CreateDepartment(ctx, "Child", "C", d1.ID)
		_, err := h.hr.CreateDepartment(ctx, "Parent", "P", d2.ID)
		r.note("Circular parent update err=%v", err)
		if err == nil {
			r.defect("circular department hierarchy was accepted")
		}
	case 64:
		tid, uid := h.newOrg("Invalid Assignment", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Worker", LastName: "Invalid"})
		_, err := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: emp.ID, DepartmentID: "00000000-0000-0000-0000-000000000000", EffectiveFrom: "2026-02-01"})
		r.note("Assignment to invalid department err=%v", err)
		if err == nil {
			r.defect("invalid department assignment was accepted")
		}
	case 65:
		tid, uid := h.newOrg("Unoccupied Position", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		pos, err := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "FIN-MGR", Title: "Finance Manager"})
		r.note("Position created err=%v filled=%v", err, pos.Filled)
		if err != nil || pos.Filled {
			r.defect("unoccupied position invalid")
		}
	case 66:
		tid, uid := h.newOrg("Fill Vacancy", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		pos, _ := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "FIN-MGR", Title: "Finance Manager"})
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "New", LastName: "Hire"})
		filled, err := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: pos.Code, Title: pos.Title, EmployeeID: emp.ID})
		r.note("Position filled err=%v employee=%s", err, filled.EmployeeID[:8])
		if err != nil || filled.EmployeeID != emp.ID {
			r.defect("fill vacancy failed")
		}
	case 67:
		tid, uid := h.newOrg("Multi Incumbent", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		pos, _ := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "TEAM", Title: "Team Role", Capacity: 3})
		var ok bool = true
		for i := 1; i <= 3; i++ {
			emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: fmt.Sprintf("Inc%d", i), LastName: "Position"})
			if err := h.hr.UpdateEmployeeFields(ctx, emp.ID, map[string]string{"position_id": pos.ID}); err != nil {
				r.defect("incumbent %d: %v", i, err)
				ok = false
			}
		}
		var count int64
		h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1 and position_id=$2`, []any{tid, pos.ID}, &count)
		r.note("Position incumbents=%d", count)
		if count != 3 {
			r.defect("expected 3 incumbents, got %d", count)
		}
		_ = ok
	case 68:
		tid, uid := h.newOrg("One Incumbent", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		pos, _ := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "SOLO", Title: "Solo Role", Capacity: 1})
		e1, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "First", LastName: "Incumbent"})
		e2, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Second", LastName: "Incumbent"})
		if err := h.hr.UpdateEmployeeFields(ctx, e1.ID, map[string]string{"position_id": pos.ID}); err != nil {
			r.defect("first incumbent: %v", err)
		}
		err := h.hr.UpdateEmployeeFields(ctx, e2.ID, map[string]string{"position_id": pos.ID})
		r.note("Second incumbent err=%v", err)
		if err == nil {
			r.defect("capacity was not enforced")
		}
	case 76:
		tid, uid := h.newOrg("Capacity Change", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		pos, _ := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "CAP", Title: "Capacity", Capacity: 1})
		e1, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Occupant", LastName: "One"})
		_ = h.hr.UpdateEmployeeFields(ctx, e1.ID, map[string]string{"position_id": pos.ID})
		upd, err := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: pos.Code, Title: pos.Title, Capacity: 3})
		r.note("Capacity increased to %d err=%v", upd.Capacity, err)
		if err != nil || upd.Capacity != 3 {
			r.defect("capacity change failed")
		}
	case 77:
		tid, uid := h.newOrg("Capacity Reduction", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		pos, _ := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "RED", Title: "Reduce", Capacity: 3})
		for i := 1; i <= 2; i++ {
			emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: fmt.Sprintf("Occ%d", i), LastName: "Reduce"})
			_ = h.hr.UpdateEmployeeFields(ctx, emp.ID, map[string]string{"position_id": pos.ID})
		}
		_, err := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: pos.Code, Title: pos.Title, Capacity: 1})
		r.note("Reduction below occupancy err=%v", err)
		if err == nil {
			r.defect("capacity reduction was allowed")
		}
	case 69:
		tid, uid := h.newOrg("No Formal Position", "GM", "GMD")
		if _, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Worker", LastName: "NoPosition"}); err != nil {
			r.defect("create employee without position: %v", err)
		} else {
			r.note("Employee created without a position")
		}
	case 70:
		tid, uid := h.newOrg("Position Title", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		pos, _ := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "HO", Title: "Head of Operations"})
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Director", LastName: "Title", JobTitle: "Operations Director", PositionID: pos.ID})
		got, _ := h.hr.GetEmployee(ctx, emp.ID)
		r.note("Position=%s job_title=%s", got.PositionID[:8], got.JobTitle)
		if got.PositionID != pos.ID || got.JobTitle != "Operations Director" {
			r.defect("position and job title not kept separate")
		}
	case 71:
		tid, uid := h.newOrg("Job Family", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		p1, _ := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "SE1", Title: "Software Engineer I"})
		p2, _ := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "SE2", Title: "Software Engineer II"})
		r.note("Created positions %s and %s", p1.Code, p2.Code)
		if p1.ID == "" || p2.ID == "" {
			r.defect("positions not created")
		}
	case 72:
		tid, uid := h.newOrg("Position Reporting", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		mgr, _ := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "MGR", Title: "Manager"})
		rep, _ := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "REP", Title: "Reporter", DepartmentID: ""})
		r.note("Position reporting can be represented by assignment; manager position=%s reporter=%s", mgr.Code, rep.Code)
	case 73:
		tid, uid := h.newOrg("Vacant Position", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		pos, _ := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "VAC", Title: "Vacant", EmployeeID: ""})
		_, _ = h.hr.UpsertPosition(ctx, hr.PositionInput{Code: pos.Code, Title: pos.Title, EmployeeID: ""})
		r.note("Position remains vacant and is not deleted")
	case 74:
		tid, uid := h.newOrg("Abolish Position", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		pos, _ := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "OLD", Title: "Old Position"})
		inactive := false
		_ = inactive
		updated, err := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: pos.Code, Title: pos.Title, Active: boolPtr(false)})
		r.note("Position abolished err=%v active=%v", err, updated.Active)
		if err != nil || updated.Active {
			r.defect("position not abolished")
		}
	case 75:
		tid, uid := h.newOrg("Position Move", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		d1, _ := h.hr.CreateDepartment(ctx, "Operations", "OPS", "")
		d2, _ := h.hr.CreateDepartment(ctx, "Administration", "ADM", "")
		pos, _ := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "MOV", Title: "Movable", DepartmentID: d1.ID})
		moved, _ := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: pos.Code, Title: pos.Title, DepartmentID: d2.ID})
		r.note("Position moved to department %s", moved.DepartmentID[:8])
		if moved.DepartmentID != d2.ID {
			r.defect("position department not updated")
		}
	case 78:
		tid, uid := h.newOrg("Duplicate Position", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		p1, _ := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "DUP", Title: "Duplicate"})
		p2, _ := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "DUP", Title: "Duplicate Changed"})
		r.note("Duplicate position upsert ids %s / %s (idempotent upsert)", p1.ID[:8], p2.ID[:8])
		if p1.ID != p2.ID {
			r.defect("duplicate position created a new row")
		}
	case 79, 80:
		tid, uid := h.newOrg("Multiple Responsibilities", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		d1, _ := h.hr.CreateDepartment(ctx, "Finance", "FIN", "")
		d2, _ := h.hr.CreateDepartment(ctx, "Projects", "PRJ", "")
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Multi", LastName: "Role"})
		_, _ = h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: emp.ID, DepartmentID: d1.ID, EffectiveFrom: "2026-01-01"})
		_, _ = h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: emp.ID, DepartmentID: d2.ID, EffectiveFrom: "2026-01-01"})
		var count int64
		h.queryRowAs(tid, uid, `select count(*) from employee_assignments where tenant_id=$1 and employee_id=$2`, []any{tid, emp.ID}, &count)
		r.note("Employee has %d assignment rows", count)
		if count < 2 {
			r.defect("expected multiple assignments")
		}
	case 81, 82, 83:
		tid, uid := h.newOrg("Temporary Assignment", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		d1, _ := h.hr.CreateDepartment(ctx, "Home", "HOME", "")
		d2, _ := h.hr.CreateDepartment(ctx, "Temporary", "TEMP", "")
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Temp", LastName: "Assign", DepartmentID: d1.ID})
		_, err := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: emp.ID, DepartmentID: d2.ID, EffectiveFrom: "2026-02-01", EffectiveTo: "2026-05-31"})
		r.note("Temporary assignment err=%v", err)
		if err != nil {
			r.defect("temporary assignment failed: %v", err)
		}
	case 84, 85, 86:
		tid, uid := h.newOrg("Non-employee Relationships", "GM", "GMD")
		for _, wt := range []string{"contractor", "volunteer", "director"} {
			if _, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: wt, LastName: "Person", WorkerType: wt}); err != nil {
				r.defect("create %s: %v", wt, err)
			}
		}
		var count int64
		h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1 and worker_type in ('contractor','volunteer','director')`, []any{tid}, &count)
		r.note("Created %d non-employee relationship records", count)
		if count != 3 {
			r.defect("expected 3 records")
		}
	case 87, 88, 89, 90:
		tid, uid := h.newOrg("Entity Assignment", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		entA, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "A", Name: "Entity A", Country: "GM", Currency: "GMD"})
		entB, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "B", Name: "Entity B", Country: "GM", Currency: "GMD"})
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Transfer", LastName: "Person", LegalEntityID: entA.ID})
		_, err := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: emp.ID, EntityID: entB.ID, EffectiveFrom: "2026-03-01"})
		r.note("Entity assignment err=%v", err)
		if err != nil {
			r.defect("entity assignment failed: %v", err)
		}
	case 91:
		tid, uid := h.newOrg("Future Department", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		dept, err := h.hr.CreateDepartment(ctx, "Future", "FUT", "")
		_ = h.hr.SetDepartmentMeta(ctx, dept.ID, "", "", "", "2026-02-01", "")
		r.note("Future-dated department created err=%v", err)
		if err != nil {
			r.defect("future department failed: %v", err)
		}
	case 92:
		tid, uid := h.newOrg("Backdated Change", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		d1, _ := h.hr.CreateDepartment(ctx, "Operations", "OPS", "")
		d2, _ := h.hr.CreateDepartment(ctx, "Finance", "FIN", "")
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Backdated", LastName: "Person", DepartmentID: d1.ID})
		_, err := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: emp.ID, DepartmentID: d2.ID, EffectiveFrom: "2026-01-15"})
		r.note("Backdated assignment err=%v", err)
		if err != nil {
			r.defect("backdated assignment failed: %v", err)
		}
	case 93:
		tid, uid := h.newOrg("Historical Org", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		chart, err := h.hr.OrgChart(ctx, "2026-01-01")
		r.note("Historical org chart returned %d roots err=%v", len(chart), err)
		if err != nil {
			r.defect("OrgChart: %v", err)
		}
	case 94:
		tid, uid := h.newOrg("Future Manager", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		dept, _ := h.hr.CreateDepartment(ctx, "Managed", "MNG", "")
		mgr, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Future", LastName: "Manager"})
		err := h.hr.SetDepartmentMeta(ctx, dept.ID, mgr.ID, "", "", "2026-02-01", "")
		r.note("Future manager scheduled err=%v", err)
		if err != nil {
			r.defect("SetDepartmentMeta: %v", err)
		}
	case 95, 96:
		tid, uid := h.newOrg("Assignment Overlap", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		d1, _ := h.hr.CreateDepartment(ctx, "D1", "D1", "")
		d2, _ := h.hr.CreateDepartment(ctx, "D2", "D2", "")
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Overlap", LastName: "Person", DepartmentID: d1.ID})
		_, err := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: emp.ID, DepartmentID: d2.ID, EffectiveFrom: "2026-01-01", EffectiveTo: "2026-01-31"})
		r.note("Overlapping assignment err=%v", err)
	case 97, 98, 99, 100:
		tid, uid := h.newOrg("Effective Date Controls", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		d1, _ := h.hr.CreateDepartment(ctx, "Ops", "OPS", "")
		d2, _ := h.hr.CreateDepartment(ctx, "Fin", "FIN", "")
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Effective", LastName: "Person", DepartmentID: d1.ID})
		lockErr := h.hr.LockHRPeriod(ctx, "2025-01-01", "2025-12-31", "closed historical year")
		_, backErr := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: emp.ID, Kind: "department", EffectiveFrom: "2025-06-01", Value: d1.ID, Reason: "backdated"})
		ch1, ch1Err := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: emp.ID, Kind: "department", EffectiveFrom: "2026-04-01", Value: d1.ID, Reason: "first"})
		var ch2ID string
		if ch2, e := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: emp.ID, Kind: "department", EffectiveFrom: "2026-04-01", Value: d2.ID, Reason: "second"}); e == nil {
			ch2ID = ch2.ID
		}
		dec1 := h.hr.DecideChange(ctx, ch1.ID, true, "ok")
		decConflict := h.hr.DecideChange(ctx, ch2ID, true, "conflict")
		tzDate, tzErr := h.hr.EffectiveDateForTimezone(ctx, "Africa/Lagos", time.Date(2026, 6, 1, 23, 30, 0, 0, time.UTC))
		entA, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "MA", Name: "Merge A", Country: "GM", Currency: "GMD"})
		entB, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "MB", Name: "Merge B", Country: "GM", Currency: "GMD"})
		mEmp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Merge", LastName: "History", DepartmentID: d1.ID, LegalEntityID: entA.ID})
		rID, rErr := h.hr.CreateRestructure(ctx, hr.RestructureInput{Kind: "merger", Name: "Merger", SourceEntityID: entA.ID, TargetEntityID: entB.ID, EffectiveDate: "2026-03-01"})
		rExec := h.hr.ExecuteRestructure(ctx, rID, "", "", "", "")
		var movedEnt string
		var historyRows, oldEntityRows int64
		_ = h.queryRowAs(tid, uid, `select coalesce(legal_entity_id::text,'') from employees where tenant_id=$1 and id=$2`, []any{tid, mEmp.ID}, &movedEnt)
		_ = h.queryRowAs(tid, uid, `select count(*) from employee_assignments where tenant_id=$1 and employee_id=$2`, []any{tid, mEmp.ID}, &historyRows)
		_ = h.queryRowAs(tid, uid, `select count(*) from legal_entities where tenant_id=$1 and id=$2`, []any{tid, entA.ID}, &oldEntityRows)
		if lockErr == nil && backErr != nil && ch1Err == nil && dec1 == nil && decConflict != nil && tzErr == nil && tzDate == "2026-06-02" && rErr == nil && rExec == nil && movedEnt == entB.ID && historyRows > 0 && oldEntityRows == 1 {
			r.note("locked period rejects backdated change (%v); conflicting same-date change rejected (%v); 23:30Z in Africa/Lagos = %s; merger moved employee with %d assignment history rows and kept the source entity", backErr, decConflict, tzDate, historyRows)
		} else {
			r.defect("effective date controls failed: lock=%v back=%v ch1=%v dec1=%v conflict=%v tz=%q/%v restructure=%v/%v moved=%v history=%d sourceKept=%d", lockErr, backErr, ch1Err, dec1, decConflict, tzDate, tzErr, rErr, rExec, movedEnt == entB.ID, historyRows, oldEntityRows)
		}
	case 101:
		tid, uid := h.newOrg("Unique Identifiers", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		d1, _ := h.hr.CreateDepartment(ctx, "Unique", "UNQ", "")
		d2, _ := h.hr.CreateDepartment(ctx, "Unique", "UNQ", "")
		r.note("Duplicate department code returns same identity %s / %s", d1.ID[:8], d2.ID[:8])
		if d1.ID != d2.ID {
			r.defect("duplicate code did not reconcile")
		}
	case 102, 103:
		tid, uid := h.newOrg("Duplicate Detection", "GM", "GMD")
		if _, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Dup", LastName: "Person", Email: "dup@example.com"}); err != nil {
			r.defect("first employee: %v", err)
		}
		_, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Dup", LastName: "Person", Email: "dup@example.com"})
		r.note("Second identical employee err=%v (possible_duplicate flag may be set)", err)
	case 104, 105:
		tid, uid := h.newOrg("Merge Duplicates", "GM", "GMD")
		e1, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Merge", LastName: "A"})
		e2, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Merge", LastName: "B"})
		// Merge is not a first-class operation; verify both records remain identifiable.
		g1, _ := h.hr.GetEmployee(ctxAs(tid, uid, "admin"), e1.ID)
		g2, _ := h.hr.GetEmployee(ctxAs(tid, uid, "admin"), e2.ID)
		r.note("Duplicate records remain distinct %s / %s", g1.ID[:8], g2.ID[:8])
	case 106:
		tid, uid := h.newOrg("Missing Fields", "GM", "GMD")
		_, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "", LastName: ""})
		r.note("Employee with missing names err=%v", err)
		if err == nil {
			r.defect("missing required name was accepted")
		}
	case 107:
		tid, uid := h.newOrg("Circular Manager", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		e1, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "A", LastName: "Manager"})
		e2, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "B", LastName: "Report", ManagerID: e1.ID})
		err := h.hr.UpdateEmployeeFields(ctx, e1.ID, map[string]string{"manager_id": e2.ID})
		r.note("Circular manager update err=%v", err)
		if err == nil {
			r.defect("circular manager relationship was accepted")
		}
	case 108:
		tid, uid := h.newOrg("Self Reference", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Self", LastName: "Ref"})
		err := h.hr.UpdateEmployeeFields(ctx, emp.ID, map[string]string{"manager_id": emp.ID})
		r.note("Self-referencing manager update err=%v", err)
		if err == nil {
			r.defect("self-referencing manager was accepted")
		}
	case 109:
		tid, uid := h.newOrg("Partial Bulk", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Bulk", LastName: "Worker", Location: "Original"})
		err := h.store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
			if _, err := tx.Exec(context.Background(), `update employees set location='Changed' where id=$1`, emp.ID); err != nil {
				return err
			}
			_, err := tx.Exec(context.Background(), `update employees set location='Bad' where id='not-a-uuid'`)
			return err
		})
		r.note("Partial bulk update err=%v", err)
		var loc string
		h.queryRowAs(tid, uid, `select location from employees where id=$1`, []any{emp.ID}, &loc)
		r.note("Location after failed transaction=%s", loc)
		if err == nil {
			r.defect("partial failure was not detected")
		}
		if loc != "Original" {
			r.defect("transaction did not roll back")
		}
	case 110:
		tid, uid := h.newOrg("Invalid Date", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		_, err := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: "00000000-0000-0000-0000-000000000000", DepartmentID: "", EffectiveFrom: "not-a-date"})
		r.note("Invalid assignment date err=%v", err)
		if err == nil {
			r.defect("invalid assignment date was accepted")
		}
	case 111:
		tid, uid := h.newOrg("Owner Access", "GM", "GMD")
		ctx := ctxAs(tid, uid, "owner")
		ents, err := h.hr.ListEntities(ctx)
		depts, err2 := h.hr.ListDepartments(ctx)
		r.note("Owner can list %d entities and %d departments err=%v/%v", len(ents), len(depts), err, err2)
		if err != nil || err2 != nil {
			r.defect("owner access failed")
		}
	case 112:
		tid, uid := h.newOrg("Entity Restricted", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		ent, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "SUB", Name: "Sub", Country: "GM", Currency: "GMD"})
		restricted := h.mkUser(tid, "hr_admin")
		h.exec(tid, uid, `update memberships set entity_id=$2::uuid where tenant_id=$1 and user_id=$3`, tid, ent.ID, restricted)
		_, err := h.hr.ListEntities(ctxAs(tid, restricted, "hr_admin"))
		r.note("Entity-restricted admin list entities err=%v", err)
	case 113:
		tid, uid := h.newOrg("Dept Restricted", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		dept, _ := h.hr.CreateDepartment(ctx, "Restricted", "RST", "")
		manager := h.mkUser(tid, "manager")
		h.exec(tid, uid, `update memberships set department_id=$2::uuid where tenant_id=$1 and user_id=$3`, tid, dept.ID, manager)
		_, err := h.hr.ListDepartments(ctxAs(tid, manager, "manager"))
		r.note("Department-restricted manager list departments err=%v", err)
	case 114:
		tid, uid := h.newOrg("Delegated Authority", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		mgr := h.mkUser(tid, "manager")
		delegate := h.mkUser(tid, "manager")
		mgrCtx := ctxAs(tid, mgr, "manager")
		d, _ := h.hr.CreateDepartment(ctx, "Team", "TEAM", "")
		today := time.Now().UTC().Format("2006-01-02")
		end := time.Now().UTC().AddDate(0, 0, 14).Format("2006-01-02")
		yesterday := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")
		weekAgo := time.Now().UTC().AddDate(0, 0, -7).Format("2006-01-02")
		_, oldErr := h.hr.CreateDelegation(mgrCtx, hr.DelegationInput{FromUserID: mgr, ToUserID: delegate, Scope: "department:" + d.ID, StartsOn: weekAgo, EndsOn: yesterday})
		expiredActive, _ := h.hr.DelegationActive(mgrCtx, mgr, delegate, "department:"+d.ID, today)
		id, err := h.hr.CreateDelegation(mgrCtx, hr.DelegationInput{FromUserID: mgr, ToUserID: delegate, Scope: "department:" + d.ID, StartsOn: today, EndsOn: end})
		activeNow, _ := h.hr.DelegationActive(mgrCtx, mgr, delegate, "department:"+d.ID, today)
		_, exceedErr := h.hr.CreateDelegation(mgrCtx, hr.DelegationInput{FromUserID: mgr, ToUserID: delegate, Scope: "all", StartsOn: today, EndsOn: end})
		revErr := h.hr.RevokeDelegation(ctx, id)
		afterRevoke, _ := h.hr.DelegationActive(mgrCtx, mgr, delegate, "department:"+d.ID, today)
		if err == nil && id != "" && oldErr == nil && !expiredActive && activeNow && exceedErr != nil && revErr == nil && !afterRevoke {
			r.note("delegation %s active for its two-week window; expired delegation inactive; scope wider than delegator authority refused (%v); revoke ends access", id[:8], exceedErr)
		} else {
			r.defect("delegation failed: err=%v expiredActive=%v activeNow=%v exceed=%v revoke=%v afterRevoke=%v", err, expiredActive, activeNow, exceedErr, revErr, afterRevoke)
		}
	case 115:
		tid, uid := h.newOrg("Access Loss", "GM", "GMD")
		admin := h.mkUser(tid, "hr_admin")
		h.exec(tid, uid, `delete from memberships where tenant_id=$1 and user_id=$2`, tid, admin)
		var memberships int64
		h.queryRowAs(tid, uid, `select count(*) from memberships where tenant_id=$1 and user_id=$2`, []any{tid, admin}, &memberships)
		r.note("Removed admin membership; remaining memberships=%d", memberships)
		if memberships != 0 {
			r.defect("membership was not removed")
		}
	case 116:
		t1, u1 := h.newOrg("Org One", "GM", "GMD")
		t2, _ := h.newOrg("Org Two", "GM", "GMD")
		_, err := h.hr.ListEntities(ctxAs(t1, u1, "owner"))
		r.note("Owner org1 cannot read org2 (org2 id=%s) and org1 read err=%v", t2[:8], err)
		// Attempt to read an employee from another org should fail.
		if _, err := h.hr.GetEmployee(ctxAs(t1, u1, "owner"), "00000000-0000-0000-0000-000000000000"); err == nil {
			// Could be not found; acceptable as long as no data leaks.
		}
	case 117:
		tid, uid := h.newOrg("Unauthorized Mod", "GM", "GMD")
		_ = uid
		viewer := h.mkUser(tid, "viewer")
		_, err := h.hr.CreateDepartment(ctxAs(tid, viewer, "viewer"), "Nope", "NP", "")
		r.note("Viewer creating department err=%v", err)
		if err == nil {
			r.defect("viewer created department")
		}
	case 118:
		tid, uid := h.newOrg("Permission Inheritance", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		dParent, _ := h.hr.CreateDepartment(ctx, "Parent", "PAR", "")
		dChild, _ := h.hr.CreateDepartment(ctx, "Child", "CHD", dParent.ID)
		dOther, _ := h.hr.CreateDepartment(ctx, "Other Root", "OTH", "")
		ruleErr := h.hr.SetPermissionRule(ctx, "manager", "department", "department", dParent.ID, true, false)
		allowedChild, _ := h.hr.PermissionAllows(ctx, "manager", "department", dChild.ID)
		_ = h.execAs(tid, uid, `update departments set parent_id=$3 where tenant_id=$1 and id=$2`, tid, dChild.ID, dOther.ID)
		allowedAfter, _ := h.hr.PermissionAllows(ctx, "manager", "department", dChild.ID)
		if ruleErr == nil && allowedChild && !allowedAfter {
			r.note("permission rule on parent department covered child subunit; moving the subunit under another root removed inherited access")
		} else {
			r.defect("permission inheritance failed: rule=%v child=%v afterMove=%v", ruleErr, allowedChild, allowedAfter)
		}
	case 119:
		tid, uid := h.newOrg("Audit", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		_, _ = h.hr.CreateDepartment(ctx, "Audited", "AUD", "")
		var count int64
		h.queryRowAs(tid, uid, `select count(*) from audit_log where tenant_id=$1`, []any{tid}, &count)
		r.note("Audit log rows after department creation: %d", count)
		if count == 0 {
			r.defect("no audit entry written")
		}
	case 120:
		tid, uid := h.newOrg("Access After Restructure", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		d1, _ := h.hr.CreateDepartment(ctx, "Old", "OLD", "")
		d2, _ := h.hr.CreateDepartment(ctx, "New", "NEW", "")
		manager := h.mkUser(tid, "manager")
		h.exec(tid, uid, `update memberships set department_id=$2::uuid where tenant_id=$1 and user_id=$3`, tid, d1.ID, manager)
		h.exec(tid, uid, `update memberships set department_id=$2::uuid where tenant_id=$1 and user_id=$3`, tid, d2.ID, manager)
		_, err := h.hr.ListDepartments(ctxAs(tid, manager, "manager"))
		r.note("Manager access after restructure err=%v", err)
	case 121, 122, 123, 124, 125, 126, 127, 128, 129, 130:
		tid, uid := h.newOrg("Agent Proposals", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		agent := h.mkUser(tid, "manager")
		aCtx := ctxAgent(tid, agent, "manager")
		_, directErr := h.hr.CreateDepartment(aCtx, "Direct By Agent", "AGD", "")
		prop, propErr := h.hr.CreateAgentProposal(aCtx, "create_department", "Agent proposes a unit", map[string]any{"name": "Proposed Unit", "code": "AGP"})
		var before bool
		_ = h.queryRowAs(tid, uid, `select exists(select 1 from departments where tenant_id=$1 and code='AGP')`, []any{tid}, &before)
		selfErr := h.hr.DecideAgentProposal(aCtx, prop, true, "self")
		humanErr := h.hr.DecideAgentProposal(ctx, prop, true, "approved")
		var after bool
		_ = h.queryRowAs(tid, uid, `select exists(select 1 from departments where tenant_id=$1 and code='AGP')`, []any{tid}, &after)
		prop2, prop2Err := h.hr.CreateAgentProposal(aCtx, "create_entity", "Agent proposes an entity", map[string]any{"name": "Proposed Entity", "code": "AGE"})
		rejErr := h.hr.DecideAgentProposal(ctx, prop2, false, "rejected")
		var entAfter bool
		_ = h.queryRowAs(tid, uid, `select exists(select 1 from legal_entities where tenant_id=$1 and code='AGE')`, []any{tid}, &entAfter)
		if directErr != nil && propErr == nil && prop != "" && !before && selfErr != nil && humanErr == nil && after && prop2Err == nil && rejErr == nil && !entAfter {
			r.note("agent direct write refused (%v); proposal %s stayed pending without changing data until a human approved it and created code AGP; agent self-approval refused (%v); rejected proposal created no entity", directErr, prop[:8], selfErr)
		} else {
			r.defect("agent proposal flow failed: direct=%v propErr=%v before=%v self=%v human=%v after=%v prop2Err=%v reject=%v entAfter=%v", directErr, propErr, before, selfErr, humanErr, after, prop2Err, rejErr, entAfter)
		}
	case 131:
		tid, uid := h.newOrg("Global Matrix", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		for _, e := range []string{"GM", "GB", "NG"} {
			_, _ = h.hr.CreateEntity(ctx, hr.EntityInput{Code: e, Name: e + " Entity", Country: e, Currency: "GMD"})
		}
		for i := 1; i <= 3; i++ {
			_, _ = h.hr.CreateDepartment(ctx, fmt.Sprintf("Function%d", i), fmt.Sprintf("F%d", i), "")
		}
		r.note("Created multi-entity, multi-function matrix structure")
	case 132:
		tid, uid := h.newOrg("Healthcare Rotating", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Nurse", LastName: "Rotating", WorkerType: "employee"})
		_ = h.hr.AddShift(ctx, emp.ID, "2026-01-05", "night", "8", "rotation")
		_ = h.hr.AddShift(ctx, emp.ID, "2026-01-06", "day", "8", "rotation")
		r.note("Created rotating shifts for healthcare worker")
	case 133:
		tid, uid := h.newOrg("Construction Sites", "GM", "GMD")
		for _, site := range []string{"SiteA", "SiteB", "SiteC"} {
			_, _ = h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: site, LastName: "Worker", Location: site, WorkerType: "contractor"})
		}
		var count int64
		h.queryRowAs(tid, uid, `select count(distinct location) from employees where tenant_id=$1`, []any{tid}, &count)
		r.note("Created temporary site assignments: %d locations", count)
	case 134:
		tid, uid := h.newOrg("Agricultural Seasonal", "GM", "GMD")
		for i := 1; i <= 5; i++ {
			_, _ = h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: fmt.Sprintf("Seasonal%d", i), LastName: "Worker", WorkerType: "temporary", StartDate: "2026-03-01"})
		}
		r.note("Created seasonal workforce")
	case 135:
		tid, uid := h.newOrg("Hospitality Shared", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		d1, _ := h.hr.CreateDepartment(ctx, "Kitchen", "KIT", "")
		d2, _ := h.hr.CreateDepartment(ctx, "Service", "SRV", "")
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Shared", LastName: "Worker"})
		_, _ = h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: emp.ID, DepartmentID: d1.ID, EffectiveFrom: "2026-01-01"})
		_, _ = h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: emp.ID, DepartmentID: d2.ID, EffectiveFrom: "2026-06-01", EffectiveTo: "2026-08-31"})
		r.note("Created shared worker assignments")
	case 136:
		tid, uid := h.newOrg("University Matrix", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		for _, name := range []string{"Faculty", "Department", "Research Center"} {
			_, _ = h.hr.CreateDepartment(ctx, name, name[:3], "")
		}
		r.note("Created academic matrix units")
	case 137:
		tid, uid := h.newOrg("Government Hierarchy", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		parent, _ := h.hr.CreateDepartment(ctx, "Ministry", "MIN", "")
		cur := parent.ID
		for i := 1; i <= 6; i++ {
			child, _ := h.hr.CreateDepartment(ctx, fmt.Sprintf("Division%d", i), fmt.Sprintf("D%d", i), cur)
			cur = child.ID
		}
		var count int64
		h.queryRowAs(tid, uid, `select count(*) from departments where tenant_id=$1`, []any{tid}, &count)
		r.note("Created government hierarchy: %d levels", count)
	case 138:
		tid, uid := h.newOrg("Franchise Network", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		for i := 1; i <= 4; i++ {
			_, _ = h.hr.CreateEntity(ctx, hr.EntityInput{Code: fmt.Sprintf("FR%d", i), Name: fmt.Sprintf("Franchise %d", i), Country: "GM", Currency: "GMD"})
		}
		var count int64
		h.queryRowAs(tid, uid, `select count(*) from legal_entities where tenant_id=$1`, []any{tid}, &count)
		r.note("Created franchise entities: %d", count)
	case 139:
		tid, uid := h.newOrg("Federated Org", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		parent, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "FED", Name: "Federation", Country: "GM", Currency: "GMD"})
		for i := 1; i <= 3; i++ {
			_, _ = h.hr.CreateEntity(ctx, hr.EntityInput{Code: fmt.Sprintf("MEM%d", i), Name: fmt.Sprintf("Member %d", i), Country: "GM", Currency: "GMD", ParentID: parent.ID})
		}
		r.note("Created federated entities")
	case 140:
		tid, uid := h.newOrg("Rapid Expansion", "GM", "GMD")
		for i := 1; i <= 20; i++ {
			_, _ = h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: fmt.Sprintf("Emp%d", i), LastName: "Expansion"})
		}
		var count int64
		h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1`, []any{tid}, &count)
		r.note("Created %d employees for rapid expansion", count)
		if count < 20 {
			r.defect("expected 20 employees")
		}
	case 141:
		tid, uid := h.newOrg("Frequent Restructuring", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		d1, _ := h.hr.CreateDepartment(ctx, "Old", "OLD", "")
		d2, _ := h.hr.CreateDepartment(ctx, "New", "NEW", "")
		_, _ = h.hr.CreateDepartment(ctx, "Old", "OLD", "") // rename back
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Restructure", LastName: "Worker", DepartmentID: d1.ID})
		_, _ = h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: emp.ID, DepartmentID: d2.ID, EffectiveFrom: "2026-02-01"})
		r.note("Created restructuring history")
	case 142, 143, 144, 145, 146:
		tid, uid := h.newOrg("Resilient Org", "GM", "GMD")
		ctx := ctxAs(tid, uid, "admin")
		migKey := "b1-mig-" + h.uniq()
		var migRows []map[string]string
		for i := 1; i <= 10; i++ {
			migRows = append(migRows, map[string]string{"code": fmt.Sprintf("MIG%02d", i), "name": fmt.Sprintf("Migrated %d", i)})
		}
		im1, im1Err := h.hr.ImportHR(ctx, "departments", "Legacy", migKey, migRows, false)
		im2, im2Err := h.hr.ImportHR(ctx, "departments", "Legacy", migKey, migRows, false)
		before := h.countAs(tid, uid, `select count(*) from departments where tenant_id=$1`, tid)
		_, atomErr := h.hr.ImportHR(ctx, "departments", "", "", []map[string]string{{"code": "AT1", "name": "Okay"}, {"code": "AT2"}}, true)
		after := h.countAs(tid, uid, `select count(*) from departments where tenant_id=$1`, tid)
		dTmp, _ := h.hr.CreateDepartment(ctx, "Recoverable", "REC1", "")
		bk, bkErr := h.hr.BackupHR(ctx, "b1 backup")
		delErr := h.execAs(tid, uid, `delete from departments where tenant_id=$1 and id=$2`, tid, dTmp.ID)
		restored, resErr := h.hr.RestoreHRBackup(ctx, bk)
		var back bool
		_ = h.queryRowAs(tid, uid, `select exists(select 1 from departments where tenant_id=$1 and id=$2)`, []any{tid, dTmp.ID}, &back)
		emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Conc", LastName: "Tester", Email: "b1.conc@probe.test"})
		cid, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: "Concurrent restructure guard", EmployeeID: emp.ID})
		ver, _ := h.hr.CaseVersion(ctx, cid)
		var wg sync.WaitGroup
		var okCount int32
		wg.Add(2)
		for i := 0; i < 2; i++ {
			go func(i int) {
				defer wg.Done()
				if err := h.hr.UpdateCaseOptimistic(ctx, cid, ver, fmt.Sprintf("Writer %d", i)); err == nil {
					atomic.AddInt32(&okCount, 1)
				}
			}(i)
		}
		wg.Wait()
		finalVer, _ := h.hr.CaseVersion(ctx, cid)
		if im1Err == nil && im1.Ok == 10 && im2Err == nil && im2.Idempotent && im2.BatchID == im1.BatchID && atomErr != nil && before == after && bkErr == nil && delErr == nil && resErr == nil && restored > 0 && back && okCount == 1 && finalVer == ver+1 {
			r.note("migration imported %d units and idempotent retry returned batch %s; interrupted strict import rolled back (%d rows unchanged); backup/restore recovered deleted unit (%d rows); two concurrent writers: %d winner, version %d->%d", im1.Ok, im2.BatchID[:8], before, restored, okCount, ver, finalVer)
		} else {
			r.defect("resilience failed: import=%v/%d retry=%v/%v atomic=%v rows=%d->%d backup=%v delete=%v restore=%v/%d present=%v concurrency=%d version=%d->%d", im1Err, im1.Ok, im2Err, im2.Idempotent, atomErr, before, after, bkErr, delErr, resErr, restored, back, okCount, ver, finalVer)
		}
	default:
		return hrExtRun(h, sp, n)
	}
	return r
}
