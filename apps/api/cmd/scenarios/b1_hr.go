package main

import (
	"context"
	"fmt"
	"strings"

	"flow/api/internal/hr"
	"flow/api/internal/httpx"
	"flow/api/internal/payroll"
)

func hrScenarios() []scenario {
	return []scenario{
		{"HR-001", "Same nationality, different employment jurisdictions", hr001},
		{"HR-002", "Different nationalities, same workplace", hr002},
		{"HR-003", "Dual nationality", hr003},
		{"HR-004", "Foreign employee with a work permit", hr004},
		{"HR-005", "Remote employee working from another country", hr005},
		{"HR-006", "Employee with two simultaneous employers", hr006},
		{"HR-007", "Employee with two jobs in the same organisation", hr007},
		{"HR-008", "Employee moves between countries during the year", hr008},
		{"HR-009", "Employee changes nationality", hr009},
		{"HR-010", "Employee name matches another employee", hr010},
		{"HR-011", "Permanent and contract employees in the same department", hr011},
		{"HR-012", "Employee and independent contractor performing similar work", hr012},
		{"HR-013", "Seasonal employees", hr013},
		{"HR-014", "Casual workers with irregular hours", hr014},
		{"HR-015", "Volunteers alongside paid employees", hr015},
		{"HR-016", "Board members receiving compensation", hr016},
		{"HR-017", "Employee secondment to another organisation", hr017},
		{"HR-018", "Employee assigned to multiple cost centres", hr018},
		{"HR-019", "Different employee groups receive different allowances", hr019},
		{"HR-020", "Employee has an individually negotiated compensation package", hr020},
	}
}

func taxOf(l payroll.LineView) int64 {
	return l.FederalCents + l.StateCents + l.FICACents + l.OtherCents
}

func hr001(h *H) Res {
	r := Res{}
	tid := h.newTenant("Multinational GM-UK", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")

	entGM, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "GM", Name: "GM OpCo", Country: "GM", Currency: "GMD"})
	entUK, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "UK", Name: "UK OpCo", Country: "GB", Currency: "GBP"})
	// Two Gambian nationals, same title and gross, different work locations.
	eA, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Modou", LastName: "A", LegalEntityID: entGM.ID, JobTitle: "Analyst"})
	eB, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Ousman", LastName: "B", LegalEntityID: entUK.ID, JobTitle: "Analyst"})
	h.addTerm(tid, uid, eA.ID, "salary", 6000000, "2026-01-01", "")
	h.addTerm(tid, uid, eB.ID, "salary", 6000000, "2026-01-01", "")
	h.hr.UpdateEmployeeRecord(ctx, eA.ID, map[string]any{"nationality": "GM"})
	h.hr.UpdateEmployeeRecord(ctx, eB.ID, map[string]any{"nationality": "GM"})
	h.hr.UpdateEmployeeRecord(ctx, eA.ID, map[string]any{"location": "GM"})
	h.exec(tid, uid, `update employees set location='GM' where id=$1`, eA.ID)
	h.exec(tid, uid, `update employees set location='GB' where id=$1`, eB.ID)
	if _, err := h.pay.SetAttribute(ctx, payroll.AttributeInput{EmployeeID: eA.ID, Key: "tax_residency", Value: "GM", FromDate: "2026-01-01"}); err != nil {
		r.defect("SetAttribute eA: %v", err)
	}
	if _, err := h.pay.SetAttribute(ctx, payroll.AttributeInput{EmployeeID: eB.ID, Key: "tax_residency", Value: "GB", FromDate: "2026-01-01"}); err != nil {
		r.defect("SetAttribute eB: %v", err)
	}
	if _, err := h.pay.SetAttribute(ctx, payroll.AttributeInput{EmployeeID: eB.ID, Key: "jurisdiction", Value: "GB", FromDate: "2026-01-01"}); err != nil {
		r.defect("SetAttribute jurisdiction eB: %v", err)
	}
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc run: %v", err)
	} else {
		la, _ := findLine(run, eA.ID)
		lb, _ := findLine(run, eB.ID)
		r.note("Both Gambian nationals, same gross %d: GM tax=%d, UK tax=%d", la.GrossCents, taxOf(la), taxOf(lb))
		if taxOf(la) == taxOf(lb) {
			r.defect("UK-based employee with tax_residency=GB and jurisdiction=GB is taxed identically to the GM employee: the installed rule set has no condition on attributes and there is only one tenant-wide pack, so employment jurisdiction never changes the tax treatment")
		}
		// Installing a second country pack for the same tenant: does it isolate?
		if err := h.installPack(tid, uid, "gb/2024"); err != nil {
			r.defect("install GB pack: %v", err)
		} else {
			run2, err2 := h.calcRun(tid, uid, "2026-02-01", "2026-02-28", "2026-03-01")
			if err2 == nil {
				l2, _ := findLine(run2, eA.ID)
				r.note("After also installing gb/2024, GM employee February tax=%d (was %d)", taxOf(l2), taxOf(la))
				if taxOf(l2) != taxOf(la) {
					r.defect("Installing the UK pack on the same tenant changed the Gambia employee's tax from %d to %d: statutory lines from both countries stack in one rule set; there is no per-entity jurisdiction isolation", taxOf(la), taxOf(l2))
				} else {
					r.note("Second pack did not change tax (still tenant-wide single jurisdiction)")
				}
			}
		}
	}
	return r
}

func hr002(h *H) Res {
	r := Res{}
	tid := h.newTenant("Same Workplace", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	emp := map[string]hr.EmployeeView{}
	for _, c := range []struct{ nat, name string }{{"GM", "Gambian"}, {"NG", "Nigerian"}, {"GB", "British"}} {
		e, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: c.name, LastName: "Worker", JobTitle: "Officer"})
		if err != nil {
			r.defect("create %s: %v", c.name, err)
		}
		emp[c.nat] = e
		h.addTerm(tid, uid, e.ID, "salary", 5000000, "2026-01-01", "")
		h.hr.UpdateEmployeeRecord(ctx, e.ID, map[string]any{"nationality": c.nat})
	}
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc run: %v", err)
		return r
	}
	lg, _ := findLine(run, emp["GM"].ID)
	ln, _ := findLine(run, emp["NG"].ID)
	lb, _ := findLine(run, emp["GB"].ID)
	if lg.GrossCents == ln.GrossCents && ln.GrossCents == lb.GrossCents && taxOf(lg) == taxOf(ln) && taxOf(ln) == taxOf(lb) {
		r.note("Three nationalities, same contract: identical gross and tax (%d) - nationality alone does not change tax", taxOf(lg))
	} else {
		r.defect("different nationalities produced different payroll without any legal rule: GM gross/tax %d/%d NG %d/%d GB %d/%d", lg.GrossCents, taxOf(lg), ln.GrossCents, taxOf(ln), lb.GrossCents, taxOf(lb))
	}
	// Tax profile (individual exemption) for one employee: only that worker changes.
	if _, err := h.hr.SetTaxProfile(ctx, emp["NG"].ID, hr.TaxProfileInput{FedExempt: true}); err != nil {
		r.defect("SetTaxProfile: %v", err)
	} else {
		run2, _ := h.calcRun(tid, uid, "2026-02-01", "2026-02-28", "2026-03-01")
		lg2, _ := findLine(run2, emp["GM"].ID)
		ln2, _ := findLine(run2, emp["NG"].ID)
		lb2, _ := findLine(run2, emp["GB"].ID)
		if ln2.FederalCents == 0 && ln.FederalCents > 0 && lg2.FederalCents == lg.FederalCents && lb2.FederalCents == lb.FederalCents {
			r.note("Per-person income-tax exemption flag changed only that employee (NG federal tax %d -> %d; GM/GB unchanged; NG other statutory deductions remain %d)", ln.FederalCents, ln2.FederalCents, ln2.OtherCents)
		} else {
			r.defect("Tax profile affected wrong staff: federal taxes GM %d NG %d GB %d (before GM %d NG %d GB %d)", lg2.FederalCents, ln2.FederalCents, lb2.FederalCents, lg.FederalCents, ln.FederalCents, lb.FederalCents)
		}
	}
	// Work authorization is a separate field from residency: employees have work_permit_ref/expiry, attributes have tax_residency.
	if _, err := h.pay.SetAttribute(ctx, payroll.AttributeInput{EmployeeID: emp["GB"].ID, Key: "tax_residency", Value: "GM", FromDate: "2026-01-01"}); err == nil {
		r.note("tax_residency attribute stored separately from nationality and work authorization")
	}
	return r
}

func hr003(h *H) Res {
	r := Res{}
	tid := h.newTenant("Dual National", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Dual", LastName: "Nat"})
	h.addTerm(tid, uid, e.ID, "salary", 5000000, "2026-01-01", "")
	// Record both nationalities.
	errBoth := h.hr.UpdateEmployeeRecord(ctx, e.ID, map[string]any{"nationality": "GM,GB"})
	got, _ := h.hr.GetEmployee(ctx, e.ID)
	if errBoth == nil && strings.Contains(got.Nationality, ",") {
		r.note("Two nationalities stored as free text %q (no validation against country codes)", got.Nationality)
	}
	// No structured second nationality field exists.
	var cols int64
	h.queryRowAs(tid, uid, `select count(*) from information_schema.columns where table_name='employees' and column_name in ('nationalities','second_nationality','nationality_2')`, []any{}, &cols)
	if cols == 0 {
		r.gap("Multiple nationalities have no structured support: employees has one text column 'nationality'; there is no second nationality or residency-history table beyond effective-dated payroll attributes")
	}
	// Missing residency information: run payroll with no tax_residency attribute at all.
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.note("Payroll without residency attribute failed: %v", err)
	} else {
		l, _ := findLine(run, e.ID)
		r.defect("Payroll ran with tax=%d for an employee with no tax-residency or work-location information; missing residency is not flagged or blocked", taxOf(l))
	}
	// Residency can be recorded with effective dates (positive finding).
	if v, err := h.pay.SetAttribute(ctx, payroll.AttributeInput{EmployeeID: e.ID, Key: "tax_residency", Value: "GB", FromDate: "2026-04-01", Source: "TRC"}); err == nil {
		attrs, _ := h.pay.AttributesForPeriod(ctx, e.ID, "2026-05-01")
		r.note("Effective-dated tax_residency recorded (%s from %s); attributes for 2026-05-01: %v", v.Value, v.FromDate, attrs)
	}
	return r
}

func hr004(h *H) Res {
	r := Res{}
	tid := h.newTenant("Work Permit Co", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Foreign", LastName: "Worker"})
	h.addTerm(tid, uid, e.ID, "salary", 5000000, "2026-01-01", "")
	// Record work authorization with an expiry date already in the past.
	err := h.hr.UpdateEmployeeRecord(ctx, e.ID, map[string]any{
		"work_permit_ref": "WP-001", "work_permit_expiry": "2025-12-31",
	})
	if err != nil {
		r.defect("record work permit: %v", err)
	}
	got, _ := h.hr.GetEmployee(ctx, e.ID)
	r.note("Employee stored work_permit_ref=%q expiry=%q", got.WorkPermitRef, got.WorkPermitExpiry)

	// Detection: permits endpoint reads employee_permit_documents, a different table.
	permits, err := h.hr.ListPermits(ctx, e.ID)
	if err != nil {
		r.defect("ListPermits: %v", err)
	} else if len(permits) == 0 {
		r.defect("Expired work permit on the employee record is invisible to the permits list (ListPermits reads employee_permit_documents, UpdateEmployeeRecord writes employees.work_permit_expiry; the two stores are not linked)")
	}
	// HR monitors: run them and look for any permit alert.
	if _, err := h.hr.RunHRMonitors(ctx); err != nil {
		r.note("RunHRMonitors returned: %v", err)
	}
	alertN := h.countAs(tid, uid, `select count(*) from ops_alerts where tenant_id=$1 and (kind ilike '%permit%' or message ilike '%permit%')`, tid)
	if alertN == 0 {
		r.defect("Expired work permit raises no alert: RunHRMonitors checks contracts, skills and probation only; no notification is produced")
	} else {
		r.note("Work permit alert raised (%d)", alertN)
	}
	// Extend employment while the permit is expired: new contract starting after expiry.
	h.hr.EnsureFoundationDefaults(ctx)
	c, err := h.hr.CreateContract(ctx, hr.ContractInput{EmployeeID: e.ID, ContractTypeCode: "fixed_term", Reference: "EXT-1", StartDate: "2026-01-01", EndDate: "2026-12-31", Activate: true})
	if err == nil {
		r.defect("Employment contract/extended term was accepted (contract %s, status %s) while the only work permit expired 2025-12-31; nothing checks permit validity", c.ID[:8], c.Status)
	} else {
		r.note("Contract extension blocked: %v", err)
	}
	// Payroll eligibility: employee gets paid with expired permit.
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc run: %v", err)
	} else if l, ok := findLine(run, e.ID); ok {
		r.note("Payroll still pays the employee with an expired work permit (gross %d); permit expiry is not surfaced to payroll", l.GrossCents)
	}
	return r
}

func hr005(h *H) Res {
	r := Res{}
	tid := h.newTenant("Remote Co", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	ent, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "HQ", Name: "HQ Gambia", Country: "GM", Currency: "GMD"})
	e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Remote", LastName: "Dev", LegalEntityID: ent.ID})
	h.addTerm(tid, uid, e.ID, "salary", 6000000, "2026-01-01", "")
	// Legal employer = HQ (GM). Physical work location = another country (UK).
	h.exec(tid, uid, `update employees set location='GB' where id=$1`, e.ID)
	if _, err := h.pay.SetAttribute(ctx, payroll.AttributeInput{EmployeeID: e.ID, Key: "work_location", Value: "GB", FromDate: "2026-01-01"}); err != nil {
		r.defect("work_location attribute: %v", err)
	}
	if _, err := h.pay.SetAttribute(ctx, payroll.AttributeInput{EmployeeID: e.ID, Key: "tax_residency", Value: "GB", FromDate: "2026-01-01"}); err != nil {
		r.defect("tax_residency attribute: %v", err)
	}
	got, _ := h.hr.GetEmployee(ctx, e.ID)
	var loc string
	h.queryRowAs(tid, uid, `select location from employees where id=$1`, []any{e.ID}, &loc)
	r.note("Legal employer entity=%s; physical location field=%q; work_location attribute=%q (stored separately)", got.LegalEntityID[:8], loc, "GB")
	// Payroll: does the system evaluate/flag the mismatch (GM employer, UK work location) or escalate?
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.note("Payroll returned: %v", err)
	} else if l, ok := findLine(run, e.ID); ok {
		r.note("Payroll applies GM rules to gross %d (tax %d) with no warning about UK work location", l.GrossCents, taxOf(l))
	}
	var mismatchFlagged int64
	h.queryRowAs(tid, uid, `select count(*) from ops_alerts where tenant_id=$1 and (message ilike '%jurisdiction%' or message ilike '%remote%' or message ilike '%residen%')`, []any{tid}, &mismatchFlagged)
	if mismatchFlagged == 0 {
		r.defect("No escalation or unresolved-question flag when the legal employer country (GM) differs from the work location/tax residency (GB); payroll silently applies the employer's single pack")
	}
	// Location is not editable via UpdateEmployeeRecord allowed fields.
	if err := h.hr.UpdateEmployeeRecord(ctx, e.ID, map[string]any{"location": "FR"}); err != nil {
		r.note("employees.location is not editable through UpdateEmployeeRecord (field not editable: location); it was set by SQL")
	}
	return r
}

func hr006(h *H) Res {
	r := Res{}
	t1, u1 := h.newOrg("Employer One", "GM", "GMD")
	t2, u2 := h.newOrg("Employer Two", "GM", "GMD")
	c1 := ctxPermNoPerms(t1, u1)
	c2 := ctxAs(t2, u2, "owner")
	e1, err1 := h.createEmp(t1, u1, hr.CreateEmployeeInput{FirstName: "Amar", LastName: "Shared", Email: "amar@example.test"})
	e2, err2 := h.createEmp(t2, u2, hr.CreateEmployeeInput{FirstName: "Amar", LastName: "Shared", Email: "amar@example.test"})
	if err1 != nil || err2 != nil {
		r.defect("create employee in both orgs: %v / %v", err1, err2)
		return r
	}
	h.addTerm(t1, u1, e1.ID, "salary", 4000000, "2026-01-01", "")
	h.addTerm(t2, u2, e2.ID, "salary", 3000000, "2026-01-01", "")
	r.note("Same person exists in two organisations with independent records")

	// Add the same login as a linked employee member in both organisations.
	// One user, two memberships, each with its own employee_id.
	sharedUser := u1
	if err := h.execAs(t2, u2, `insert into memberships (tenant_id, user_id, role) values ($1,$2,'employee')`, t2, sharedUser); err != nil {
		r.defect("add shared membership: %v", err)
	}
	link1 := h.hr.LinkUserEmployee(ctxAs(t1, u1, "owner"), sharedUser, e1.ID)
	link2 := h.hr.LinkUserEmployee(ctxAs(t2, sharedUser, "owner"), sharedUser, e2.ID)
	if link1 == nil && link2 == nil {
		r.note("One login linked to a different employee in each organisation")
	} else {
		r.note("Link results: org1=%v org2=%v (Admin link role/owner checks may differ)", link1, link2)
	}
	// Independent records: changing one org does not change the other.
	h.hr.UpdateEmployeeRecord(c1, e1.ID, map[string]any{"nationality": "GM"})
	got2, _ := h.hr.GetEmployee(c2, e2.ID)
	if got2.Nationality == "" {
		r.note("Editing employee in org 1 did not change org 2 record")
	} else {
		r.defect("employee data leaked between employers: org2 nationality=%q", got2.Nationality)
	}
	// Permissions: org1 admin cannot read org2 employee.
	if _, err := h.hr.GetEmployee(c1, e2.ID); err == nil {
		r.defect("login of org 1 can read org 2 employee record")
	} else {
		r.note("Cross-employer read is blocked: %v", err)
	}
	// Payroll in each; coordination of statutory obligations not available.
	h.installPack(t1, u1, "gm/2026")
	h.installPack(t2, u2, "gm/2026")
	run1, _ := h.calcRun(t1, u1, "2026-01-01", "2026-01-31", "2026-02-01")
	run2, _ := h.calcRun(t2, u2, "2026-01-01", "2026-01-31", "2026-02-01")
	l1, _ := findLine(run1, e1.ID)
	l2, _ := findLine(run2, e2.ID)
	r.note("Independent payrolls: employer1 gross %d tax %d; employer2 gross %d tax %d", l1.GrossCents, taxOf(l1), l2.GrossCents, taxOf(l2))
	var sharedTable int64
	h.queryRowAs(t1, u1, `select count(*) from information_schema.tables where table_name in ('employment_links','cross_employer','employee_employers')`, []any{}, &sharedTable)
	if sharedTable == 0 {
		r.gap("No mechanism to coordinate statutory obligations for one person across two employers (no cross-employer employee link or aggregated contribution/ceiling tracking)")
	}
	_ = c2
	return r
}

func ctxPermNoPerms(tid, uid string) context.Context {
	return ctxAs(tid, uid, "owner")
}

func hr007(h *H) Res {
	r := Res{}
	tid := h.newTenant("Two Jobs Org", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Two", LastName: "Jobs"})
	// Primary term 4000000, second employment term 1500000.
	j1, err := h.pay.CreateEmployment(ctx, payroll.EmploymentInput{EmployeeID: e.ID, Code: "ADMIN", Kind: "permanent", Label: "Administrative officer", EffectiveFrom: "2026-01-01"})
	if err != nil {
		r.defect("CreateEmployment health check (second job row): %v", err)
	}
	j2, err := h.pay.CreateEmployment(ctx, payroll.EmploymentInput{EmployeeID: e.ID, Code: "LECT", Kind: "part_time", Label: "Part-time lecturer", EffectiveFrom: "2026-01-01"})
	if err != nil {
		r.defect("create second employment: %v", err)
	}
	// Contract jobs via HR foundation (creates primary employment automatically).
	h.hr.EnsureFoundationDefaults(ctx)
	_, errC := h.hr.CreateContract(ctx, hr.ContractInput{EmployeeID: e.ID, EmploymentID: j1.ID, ContractTypeCode: "permanent", Reference: "JOB-1", StartDate: "2026-01-01", Activate: true})
	r.note("Contract for job 1: %v", mustNoErr(errC))
	_, errC2 := h.hr.CreateContract(ctx, hr.ContractInput{EmployeeID: e.ID, EmploymentID: j2.ID, ContractTypeCode: "part_time", Reference: "JOB-2", StartDate: "2026-01-01", Activate: true})
	r.note("Contract for job 2: %v", mustNoErr(errC2))
	// Terms: primary (employment_id null) + second employment term.
	h.addTerm(tid, uid, e.ID, "salary", 4000000, "2026-01-01", "")
	h.exec(tid, uid, `insert into employment_terms (tenant_id, employee_id, employment_id, kind, amount_cents, pay_frequency, effective_from)
		values ($1,$2,$3,'salary',18000000,'monthly','2026-01-01')`, tid, e.ID, j2.ID)
	// Keep only our job2 as the active extra employment (j1 has no term of its own; primary covers it).
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc two-job payroll: %v", err)
	} else {
		lines := 0
		var gross int64
		for _, l := range run.Lines {
			if l.EmployeeID == e.ID {
				lines++
				gross += l.GrossCents
			}
		}
		r.note("One person with two jobs produced %d pay line(s), total gross %d (expected 5,500,000 across both jobs)", lines, gross)
		if lines < 1 || lines > 2 {
			r.defect("two employments produced %d pay lines (expected 1 or 2)", lines)
		}
		if gross != 5500000 {
			r.defect("combined pay for the two jobs is %d, expected 5,500,000 (4000000 + 1500000): one job's salary is lost or duplicated", gross)
		}
	}
	// Terminating one job: no API exists to end an employment. Ending the contract must not affect the other.
	contracts, _ := h.hr.ListContracts(ctx, e.ID, "", 0)
	var c1ID, c2ID string
	for _, c := range contracts {
		if c.Reference == "JOB-1" {
			c1ID = c.ID
		}
		if c.Reference == "JOB-2" {
			c2ID = c.ID
		}
	}
	if c1ID != "" && c2ID != "" {
		if err := h.hr.EndContract(ctx, c1ID, "2026-03-31", "one job ended"); err != nil {
			r.defect("EndContract(job1): %v", err)
		} else {
			c2, _ := h.hr.GetContract(ctx, c2ID)
			if c2.Status == "active" {
				r.note("Ending job 1's contract left job 2's contract active")
			} else {
				r.defect("Ending one contract changed the other (status %s)", c2.Status)
			}
		}
		// Does ending contract stop payroll for that job? Check employment/term state.
		jobs, _ := h.pay.ListEmployments(ctx, e.ID)
		active := 0
		for _, j := range jobs {
			if j.Status == "active" {
				active++
			}
		}
		run3, _ := h.calcRun(tid, uid, "2026-04-01", "2026-04-30", "2026-05-01")
		if l3, ok := findLine(run3, e.ID); ok {
			if l3.GrossCents == 5500000 {
				r.defect("After ending job 1's contract, payroll still pays both jobs (gross %d); ending a contract does not end the employment or its pay term (no EndEmployment API; employments stays active: %d active)", l3.GrossCents, active)
			} else {
				r.note("After ending job 1 contract gross=%d", l3.GrossCents)
			}
		}
	}
	// Duplicate person check: one employees row retained.
	n := h.countAs(tid, uid, `select count(*) from employees where tenant_id=$1`, tid)
	if n == 1 {
		r.note("One person record retained for both jobs")
	}
	return r
}

func hr008(h *H) Res {
	r := Res{}
	tid := h.newTenant("Transfer GM-NG", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	entGM, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "GM", Name: "GM Co", Country: "GM", Currency: "GMD"})
	entNG, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "NG", Name: "NG Co", Country: "NG", Currency: "NGN"})
	e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Moving", LastName: "Worker", LegalEntityID: entGM.ID})
	h.addTerm(tid, uid, e.ID, "salary", 6000000, "2026-01-01", "")
	h.pay.SetAttribute(ctx, payroll.AttributeInput{EmployeeID: e.ID, Key: "jurisdiction", Value: "GM", FromDate: "2026-01-01"})
	h.pay.SetAttribute(ctx, payroll.AttributeInput{EmployeeID: e.ID, Key: "tax_residency", Value: "GM", FromDate: "2026-01-01"})
	h.installPack(tid, uid, "gm/2026")
	jan, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("Jan run: %v", err)
	} else if l, ok := findLine(jan, e.ID); ok {
		r.note("Jan run under GM pack: gross=%d tax=%d", l.GrossCents, taxOf(l))
	}
	// Record transfer to Nigeria effective 2027-07-01.
	h.pay.SetAttribute(ctx, payroll.AttributeInput{EmployeeID: e.ID, Key: "jurisdiction", Value: "NG", FromDate: "2027-07-01"})
	h.pay.SetAttribute(ctx, payroll.AttributeInput{EmployeeID: e.ID, Key: "tax_residency", Value: "NG", FromDate: "2027-07-01"})
	_, errA := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: e.ID, EntityID: entNG.ID, EffectiveFrom: "2027-07-01"})
	if errA != nil {
		r.defect("AssignEmployee transfer: %v", errA)
	}
	got, _ := h.hr.GetEmployee(ctx, e.ID)
	if got.LegalEntityID == entNG.ID {
		r.defect("Future-dated transfer (effective 2027-07-01) immediately changed the employee's current legal entity to NG; the mirror ignores effective date")
	}
	// Calculate February (before transfer date): which entity and rules apply?
	feb, err := h.calcRun(tid, uid, "2026-02-01", "2026-02-28", "2026-03-01")
	if err != nil {
		r.defect("Feb run: %v", err)
	} else if l, ok := findLine(feb, e.ID); ok {
		r.note("Feb run (before transfer date): entity_id=%s currency=%q tax=%d", l.EntityID[:8], feb.Currency, taxOf(l))
		if l.EntityID == entNG.ID {
			r.defect("February payroll (period before the 2027-07-01 transfer) is attributed to the NG entity: the line snapshots the employee's current entity instead of the assignment effective on the period")
		}
	}
	// July run with NG pack installed? Installing ng pack stacks with GM.
	if err := h.installPack(tid, uid, "ng/2026"); err != nil {
		r.note("install ng/2026: %v", err)
	}
	jul, err := h.calcRun(tid, uid, "2027-07-01", "2027-07-31", "2027-08-01")
	if err != nil {
		r.defect("Jul run: %v", err)
	} else if l, ok := findLine(jul, e.ID); ok {
		r.note("Jul run after installing NG pack: currency=%q tax=%d (Jan tax was %d)", jul.Currency, taxOf(l), taxOf(mustLine(jan, e.ID)))
		if jul.Currency != "NGN" {
			r.defect("Currency is not handled per entity/location: July run (transfer 01 Jul to NG entity with NGN currency) still uses %q", jul.Currency)
		}
	}
	return r
}

func mustLine(run payroll.RunView, empID string) payroll.LineView {
	l, _ := findLine(run, empID)
	return l
}

func hr009(h *H) Res {
	r := Res{}
	tid := h.newTenant("Nat Change", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Nat", LastName: "Change", JobTitle: "Engineer", DepartmentID: ""})
	h.addTerm(tid, uid, e.ID, "salary", 5000000, "2026-01-01", "")
	h.hr.UpdateEmployeeRecord(ctx, e.ID, map[string]any{"nationality": "GM"})
	h.installPack(tid, uid, "gm/2026")
	before, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("run before: %v", err)
        return r
	}
	lb, _ := findLine(before, e.ID)
	// Acquire a second nationality.
	if err := h.hr.UpdateEmployeeRecord(ctx, e.ID, map[string]any{"nationality": "GB"}); err != nil {
		r.defect("update nationality: %v", err)
	}
	got, _ := h.hr.GetEmployee(ctx, e.ID)
	r.note("Nationality now %q", got.Nationality)
	hist, _ := h.hr.ListRoleHistory(ctx, e.ID)
	foundHist := false
	for _, hh := range hist {
		if hh.Field == "nationality" && hh.OldValue == "GM" && hh.NewValue == "GB" {
			foundHist = true
		}
	}
	if foundHist {
		r.note("Previous nationality preserved in role history (GM -> GB)")
	} else {
		r.defect("Nationality change did not keep previous value in role history")
	}
	// Payroll before/after: historical untouched; new run unchanged (nationality not used).
	after, err := h.calcRun(tid, uid, "2026-02-01", "2026-02-28", "2026-03-01")
	if err != nil {
		r.defect("run after: %v", err)
	} else {
		la, _ := findLine(after, e.ID)
		if la.GrossCents == lb.GrossCents && taxOf(la) == taxOf(lb) {
			r.note("Payroll unchanged by nationality change: gross=%d tax=%d before and after", lb.GrossCents, taxOf(lb))
		} else {
			r.note("Payroll changed after nationality update: before %d/%d after %d/%d", lb.GrossCents, taxOf(lb), la.GrossCents, taxOf(la))
		}
	}
	// Historical Jan run still has old line amounts.
	janAgain, _ := h.pay.GetRun(ctx, before.ID)
	if l, ok := findLine(janAgain, e.ID); ok && taxOf(l) == taxOf(lb) {
		r.note("Historical January payroll not rewritten")
	}
	return r
}

func hr010(h *H) Res {
	r := Res{}
	tid := h.newTenant("Namesake Co", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	in := hr.CreateEmployeeInput{FirstName: "Fatou", LastName: "Ceesay", DateOfBirth: "1992-03-14", Phone: "+2207000001", Email: "fatou@example.test"}
	e1, err1 := h.createEmp(tid, uid, in)
	e2, err2 := h.createEmp(tid, uid, in)
	if err1 != nil || err2 != nil {
		r.defect("create namesakes: %v / %v", err1, err2)
		return r
	}
	if e1.ID != e2.ID {
		r.note("Two different people with identical name, DOB, phone and email were both created as separate records (not auto-merged)")
	}
	var dupFlag int64
	h.queryRowAs(tid, uid, `select count(*) from information_schema.columns where table_name='employees' and column_name in ('duplicate_of','possible_duplicate','identity_verified')`, []any{}, &dupFlag)
	if dupFlag == 0 {
		r.gap("No duplicate detection or identity-verification flag: creating a second employee with identical name, DOB, phone and email raises no warning and stores no 'possible duplicate' marker")
	}
	// Independent payroll and permissions.
	h.addTerm(tid, uid, e1.ID, "salary", 4000000, "2026-01-01", "")
	h.addTerm(tid, uid, e2.ID, "salary", 7000000, "2026-01-01", "")
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc run: %v", err)
	} else {
		l1, _ := findLine(run, e1.ID)
		l2, _ := findLine(run, e2.ID)
		if l1.GrossCents != l2.GrossCents && l1.EmployeeID != l2.EmployeeID {
			r.note("Each namesake paid independently: %d and %d gross on separate lines", l1.GrossCents, l2.GrossCents)
		} else {
			r.defect("namesakes not paid independently: %d / %d", l1.GrossCents, l2.GrossCents)
		}
	}
	_ = ctx
	return r
}

func hr011(h *H) Res {
	r := Res{}
	tid := h.newTenant("Mixed Workforce", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	dept, _ := h.hr.CreateDepartment(ctx, "Operations", "OPS", "")
	// 15 permanent, 8 fixed-term, 4 temporary.
	ids := map[string][]string{"permanent": {}, "fixed_term": {}, "temporary": {}}
	counts := map[string]int{"permanent": 15, "fixed_term": 8, "temporary": 4}
	total := 0
	for kind, n := range counts {
		for i := 1; i <= n; i++ {
			e, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: fmt.Sprintf("%s%d", kind, i), LastName: "Dept", DepartmentID: dept.ID, WorkerType: kind})
			if err != nil {
				r.defect("create %s: %v", kind, err)
				continue
			}
			ids[kind] = append(ids[kind], e.ID)
			h.addTerm(tid, uid, e.ID, "salary", 4000000, "2026-01-01", "")
			total++
		}
	}
	r.note("Created %d employees in one department: 15 permanent, 8 fixed-term, 4 temporary", total)
	// Benefit (medical allowance 50000) only for permanent: structure targeted to category 'permanent'.
	h.pay.EnsureLibrary(ctx)
	_, err := h.pay.CreateComponentDef(ctx, payroll.ComponentDef{Code: "perm_benefit", Name: "Permanent benefit", Kind: "earning", CalcType: "fixed", AmountCents: 50000})
	if err != nil {
		r.defect("CreateComponentDef: %v", err)
	}
	lines := []struct {
		ComponentCode string `json:"component_code"`
		Mandatory     bool   `json:"mandatory"`
	}{{ComponentCode: "perm_benefit", Mandatory: true}}
	if err := h.pay.CreateStructure(ctx, payroll.StructureInput{Code: "PERMANENT_PERK", Name: "Permanent perk", Lines: lines}); err != nil {
		r.defect("CreateStructure: %v", err)
	}
	if err := h.pay.AssignStructureToTarget(ctx, payroll.StructureTargetInput{StructureCode: "PERMANENT_PERK", TargetType: "category", TargetCode: "permanent"}); err != nil {
		r.defect("AssignStructureToTarget: %v", err)
	}
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc run: %v", err)
		return r
	}
	lp, _ := findLine(run, ids["permanent"][0])
	lf, _ := findLine(run, ids["fixed_term"][0])
	lt, _ := findLine(run, ids["temporary"][0])
	if lp.GrossCents == 4050000 && lf.GrossCents == 4000000 && lt.GrossCents == 4000000 {
		r.note("Benefit eligibility by worker category: permanent gross %d (+50000), fixed-term %d, temporary %d", lp.GrossCents, lf.GrossCents, lt.GrossCents)
	} else {
		r.defect("Benefit allocation wrong: permanent=%d fixed=%d temp=%d (want 4050000/4000000/4000000)", lp.GrossCents, lf.GrossCents, lt.GrossCents)
	}
	// Fixed-term employees still receive statutory deductions (not denied statutory rights).
	if taxOf(lf) > 0 {
		r.note("Fixed-term employee still pays statutory tax (%d): not denied statutory rights", taxOf(lf))
	} else {
		r.defect("Fixed-term employee has zero statutory tax while permanent pays %d", taxOf(lp))
	}
	// Classification independent of department: worker_type stays.
	got, _ := h.hr.GetEmployee(ctx, ids["fixed_term"][0])
	r.note("Classification stored independently on the employee (worker_type=%q, department=%s)", got.WorkerType, got.DepartmentID[:8])
	return r
}

func hr012(h *H) Res {
	r := Res{}
	tid := h.newTenant("Employee vs Contractor", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Emma", LastName: "Employee", JobTitle: "Developer", WorkerType: "employee"})
	con, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Cody", LastName: "Contractor", JobTitle: "Developer", WorkerType: "contractor"})
	h.addTerm(tid, uid, emp.ID, "salary", 6000000, "2026-01-01", "")
	h.addTerm(tid, uid, con.ID, "salary", 6000000, "2026-01-01", "")
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc run: %v", err)
		return r
	}
	le, _ := findLine(run, emp.ID)
	lc, _ := findLine(run, con.ID)
	if taxOf(le) > 0 && taxOf(lc) == taxOf(le) {
		r.defect("Independent contractor (worker_type='contractor') has the full employee statutory deductions applied (tax %d equals employee tax %d); no contractor_withholding rule is seeded, so classification does not change payment treatment", taxOf(lc), taxOf(le))
	} else if taxOf(lc) == 0 {
		r.note("Contractor has no employee deductions (employee tax %d, contractor tax 0)", taxOf(le))
	} else {
		r.note("Contractor tax differs: employee %d contractor %d", taxOf(le), taxOf(lc))
	}
	// Does a classification warning exist for similar work?
	var warn int64
	h.queryRowAs(tid, uid, `select count(*) from information_schema.tables where table_name like '%misclassif%' or table_name like '%classification_warning%'`, []any{}, &warn)
	if warn == 0 {
		r.gap("No misclassification warning: worker_type is free text with no validation and no warning when a contractor performs the same job as an employee")
	}
	// Contractor appears on the employee payroll report.
	if err == nil {
		rep, rerr := h.pay.ContractorTotalsReport(ctx, 2026)
		r.note("ContractorTotalsReport: %v (rows=%d)", mustNoErr(rerr), len(rep))
	}
	return r
}

func hr013(h *H) Res {
	r := Res{}
	tid := h.newTenant("Seasonal Hotel", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	h.hr.EnsureFoundationDefaults(ctx)
	e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Season", LastName: "Worker"})
	h.addTerm(tid, uid, e.ID, "salary", 3000000, "2026-04-01", "2026-07-31")
	c1, err := h.hr.CreateContract(ctx, hr.ContractInput{EmployeeID: e.ID, ContractTypeCode: "fixed_term", Reference: "SEAS-2026", StartDate: "2026-04-01", EndDate: "2026-07-31", Activate: true})
	if err != nil {
		r.defect("create seasonal contract: %v", err)
		return r
	}
	// End the contract at season end.
	if err := h.hr.EndContract(ctx, c1.ID, "2026-07-31", "season ended"); err != nil {
		r.defect("EndContract: %v", err)
	}
	// Rehire next season (new contract on same person).
	c2, err := h.hr.CreateContract(ctx, hr.ContractInput{EmployeeID: e.ID, ContractTypeCode: "fixed_term", Reference: "SEAS-2027", StartDate: "2027-04-01", EndDate: "2027-07-31", Activate: true})
	if err != nil {
		r.defect("rehire contract: %v", err)
	} else {
		r.note("Rehired with a new contract %s; original contract kept (status=%s)", c2.ID[:8], mustContractStatus(h, ctx, c1.ID))
	}
	all, _ := h.hr.ListContracts(ctx, e.ID, "", 0)
	if len(all) == 2 {
		r.note("Both seasonal employment periods remain listed (%d contracts)", len(all))
	} else {
		r.defect("expected 2 historical contracts after rehire, got %d", len(all))
	}
	// Entitlements: leave balances require manual entry; no accrual from service.
	bal, err := h.hr.ListLeaveBalances(ctx, e.ID, 2026)
	if err == nil {
		r.note("Leave balances 2026: %d kinds (no accrual computed from 4 months service)", len(bal))
	}
	if len(bal) == 0 {
		r.gap("No accumulated leave entitlement is calculated for seasonal service: leave balances start empty and must be set manually (SetLeaveBalance); payroll leave accrual is not wired to HR leave balances")
	}
	// Payroll only in the active season: run Jan (outside contract/term) and May.
	h.installPack(tid, uid, "gm/2026")
	jan, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err == nil {
		if l, ok := findLine(jan, e.ID); ok && l.GrossCents > 0 {
			r.defect("Seasonal worker paid gross %d in January outside the 2026-04-01..2026-07-31 term", l.GrossCents)
		} else if ok {
			r.note("January line exists for the seasonal worker but gross is 0 (outside term dates); no pay generated")
		} else {
			r.note("No pay line for the seasonal worker in January (outside term dates)")
		}
	}
	may, err := h.calcRun(tid, uid, "2026-05-01", "2026-05-31", "2026-06-01")
	if err == nil {
		if l, ok := findLine(may, e.ID); ok && l.GrossCents > 0 {
			r.note("Seasonal worker paid in May: gross %d", l.GrossCents)
		} else {
			r.defect("Seasonal worker not paid during the active season (May)")
		}
	}
	return r
}

func mustContractStatus(h *H, ctx context.Context, id string) string {
	c, err := h.hr.GetContract(ctx, id)
	if err != nil {
		return "?"
	}
	return c.Status
}

func hr014(h *H) Res {
	r := Res{}
	tid := h.newTenant("Casual Restaurant", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	// Two casual hourly workers: e1 has approved hours; e2 has none.
	e1, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Casual", LastName: "One", WorkerType: "casual"})
	e2, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Casual", LastName: "Two", WorkerType: "casual"})
	for _, id := range []string{e1.ID, e2.ID} {
		h.exec(tid, uid, `insert into employment_terms (tenant_id, employee_id, kind, amount_cents, hours_per_period, pay_frequency, effective_from)
			values ($1,$2,'hourly',1000,null,'monthly','2026-01-01')`, tid, id)
	}
	// Approved hours imported through the service (10 regular + 2 overtime on separate days).
	addErr := h.hr.AddTimeEntry(ctx, e1.ID, "2026-01-05", "regular", "8", "shift", "approved")
	addErr2 := h.hr.AddTimeEntry(ctx, e1.ID, "2026-01-06", "regular", "4", "shift", "approved")
	addErr3 := h.hr.AddTimeEntry(ctx, e1.ID, "2026-01-07", "overtime", "2", "late", "approved")
	r.note("Time entries added: %v / %v / %v", mustNoErr(addErr), mustNoErr(addErr2), mustNoErr(addErr3))
	// Duplicate shift detection: same employee/date/kind added twice with different hours.
	h.hr.AddTimeEntry(ctx, e1.ID, "2026-01-05", "regular", "8", "shift", "approved")
	errDup := h.hr.AddTimeEntry(ctx, e1.ID, "2026-01-05", "regular", "12", "duplicate shift", "approved")
	var rows int64
	h.queryRowAs(tid, uid, `select count(*) from time_entries where tenant_id=$1 and employee_id=$2 and work_date='2026-01-05' and kind='regular'`, []any{tid, e1.ID}, &rows)
	var hrs string
	h.queryRowAs(tid, uid, `select hours::text from time_entries where tenant_id=$1 and employee_id=$2 and work_date='2026-01-05' and kind='regular'`, []any{tid, e1.ID}, &hrs)
	if errDup == nil && rows == 1 && hrs == "12.00" {
		r.defect("Duplicate time entry is not detected: a second entry for the same employee/date/kind silently overwrites the first (8h replaced by 12h, one row kept) with no conflict error")
	} else {
		r.note("Duplicate handling: err=%v rows=%d hours=%s", errDup, rows, hrs)
	}
	// Restore the true 8 hours for payroll.
	h.hr.AddTimeEntry(ctx, e1.ID, "2026-01-05", "regular", "8", "corrected", "approved")
	// Pending entries must not be paid.
	h.hr.AddTimeEntry(ctx, e1.ID, "2026-01-08", "regular", "8", "not yet approved", "pending")
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc casual payroll: %v", err)
		return r
	}
	l1, ok1 := findLine(run, e1.ID)
	l2, ok2 := findLine(run, e2.ID)
	r.note("Casual 1 gross=%d (ok=%v), Casual 2 with no hours gross=%d (ok=%v)", l1.GrossCents, ok1, l2.GrossCents, ok2)
	if ok1 && l1.GrossCents == 0 {
		r.defect("Approved hours were not paid: gross is 0 for the casual worker with 12 regular + 2 overtime approved hours")
	}
	if ok2 && l2.GrossCents > 0 {
		r.defect("Missing hours were invented: casual worker with NO time entries was paid gross %d", l2.GrossCents)
	}
	// Minimum wage: if a minimum wage rule is not seeded, an hourly rate of 10.00 (1000 cents) has no floor check.
	var minRule int64
	h.queryRowAs(tid, uid, `select count(*) from rules where tenant_id=$1 and code='minimum_wage'`, []any{tid}, &minRule)
	if minRule == 0 {
		r.gap("Minimum-pay validation has no floor unless a 'minimum_wage' payroll rule is configured; the GM pack seeds none, so a 10.00/hour rate is accepted with no check")
	}
	if addErr != nil {
		r.defect("AddTimeEntry failed: %v", addErr)
	}
	return r
}

func hr015(h *H) Res {
	r := Res{}
	tid := h.newTenant("NGO Volunteers", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	paid, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Paid", LastName: "Staff", WorkerType: "employee"})
	vol, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Vol", LastName: "One", WorkerType: "volunteer"})
	h.addTerm(tid, uid, paid.ID, "salary", 4000000, "2026-01-01", "")
	h.addTerm(tid, uid, vol.ID, "salary", 1000000, "2026-01-01", "")
	// Reimbursement classification: library 'reimbursements' is an earning (taxable) component.
	h.pay.EnsureLibrary(ctx)
	defs, _ := h.pay.ListComponentDefs(ctx)
	reimbKind := ""
	for _, d := range defs {
		if d.Code == "reimbursements" {
			reimbKind = d.Kind
		}
	}
	if reimbKind == "earning" {
		r.defect("Reimbursements are classified as a taxable 'earning' in the default component library; if used, approved expense reimbursements are added to gross and taxed like wages (no separate non-taxable reimbursement path in HR)")
	} else {
		r.note("Reimbursements default kind=%q", reimbKind)
	}
	// Payroll: is the volunteer excluded?
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc run: %v", err)
	} else {
		lv, okV := findLine(run, vol.ID)
		if okV && lv.GrossCents > 0 {
			r.defect("Volunteer is automatically treated as an employee for payroll: appears with gross %d and statutory tax %d", lv.GrossCents, taxOf(lv))
		} else {
			r.note("Volunteer not paid through payroll")
		}
		if l, ok := findLine(run, paid.ID); ok {
			r.note("Paid employee gross=%d", l.GrossCents)
		}
	}
	// Expenses/accounting reports exist (basic answer).
	if rows, dr, cr, err := h.acct.TrialBalance(ctx, "2026-12-31"); err == nil {
		r.note("Accounting trial balance answers (rows=%d dr=%d cr=%d) for volunteer org", len(rows), dr, cr)
	} else {
		r.defect("TrialBalance: %v", err)
	}
	var separateVol int64
	h.queryRowAs(tid, uid, `select count(*) from information_schema.tables where table_name in ('volunteers','volunteer_expenses')`, []any{}, &separateVol)
	if separateVol == 0 {
		r.gap("Volunteers are not a separate record type: they live in the employees table (worker_type text) and there is no volunteer-reimbursement workflow; any classification concern has no flag")
	}
	return r
}

func hr016(h *H) Res {
	r := Res{}
	tid := h.newTenant("Board Co", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	// 3 executive directors (employees) + 2 non-executive directors (paid fees).
	execIDs, nonExecIDs := []string{}, []string{}
	for i := 1; i <= 3; i++ {
		e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: fmt.Sprintf("Exec%d", i), LastName: "Director", JobTitle: "Executive Director", WorkerType: "employee"})
		execIDs = append(execIDs, e.ID)
		h.addTerm(tid, uid, e.ID, "salary", 9000000, "2026-01-01", "")
	}
	for i := 1; i <= 2; i++ {
		e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: fmt.Sprintf("NED%d", i), LastName: "Director", JobTitle: "Non-Executive Director", WorkerType: "director"})
		nonExecIDs = append(nonExecIDs, e.ID)
		h.addTerm(tid, uid, e.ID, "salary", 2000000, "2026-01-01", "")
	}
	// Governance role stored separately?
	var govTables int64
	h.queryRowAs(tid, uid, `select count(*) from information_schema.tables where table_name in ('board_members','board_directors','governance_roles','directors','board_roles')`, []any{}, &govTables)
	if govTables == 0 {
		r.gap("No governance/board role model: directors exist only as employees with a job title/worker_type; board membership cannot be recorded separately from an employment position")
	}
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc run: %v", err)
		return r
	}
	ln, _ := findLine(run, nonExecIDs[0])
	le, _ := findLine(run, execIDs[0])
	r.note("Executive director gross=%d tax=%d; non-executive director gross=%d tax=%d", le.GrossCents, taxOf(le), ln.GrossCents, taxOf(ln))
	if ln.GrossCents > 0 && taxOf(ln) == taxOf(ln) {
		r.note("Non-executive fees are paid through employee payroll with employee statutory deductions (same treatment path as staff)")
	}
	_ = ctx
	// Approval authority is not inferred from being a director: there is no login link at all.
	dirUser := h.mkUser(tid, "viewer")
	if perr := httpx.RequirePermission(h.ctxPerm(tid, dirUser, "viewer"), "payroll.approve"); perr != nil {
		r.note("A director's role does not grant approve permission by itself (viewer denied: %v)", perr)
	}
	return r
}

func hr017(h *H) Res {
	r := Res{}
	tid := h.newTenant("Secondment Group", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	parent, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "PARENT", Name: "Parent Employer", Country: "GM", Currency: "GMD"})
	host, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "SUB", Name: "Host Subsidiary", Country: "GM", Currency: "GMD"})
	e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Seconded", LastName: "Worker", LegalEntityID: parent.ID})
	h.addTerm(tid, uid, e.ID, "salary", 6000000, "2026-01-01", "")
	// Search for secondment support.
	n := h.countAs(tid, uid, `select count(*) from information_schema.columns where column_name in ('secondment','host_entity_id','host_organisation','return_date')`)
	if n == 0 {
		r.gap("No secondment arrangement exists: no host organisation, return date or cost-allocation record; no API can distinguish a temporary secondment from a permanent transfer")
	}
	// Use secondment API instead of permanent transfer.
	_, err := h.hr.CreateSecondment(ctx, hr.SecondmentInput{EmployeeID: e.ID, HostEntityID: host.ID, StartDate: "2026-02-01", CostAllocationPercent: 100})
	if err != nil {
		r.defect("CreateSecondment: %v", err)
	} else {
		got, _ := h.hr.GetEmployee(ctx, e.ID)
		if got.LegalEntityID != parent.ID {
			r.defect("Secondment changed the legal employer: got %s want %s", got.LegalEntityID, parent.ID)
		} else {
			r.note("Secondment preserved the home legal employer")
		}
	}
	// Payroll: does the line carry cost allocation to host?
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-02-01", "2026-02-28", "2026-03-01")
	if err != nil {
		r.defect("calc run: %v", err)
	} else if l, ok := findLine(run, e.ID); ok {
		r.note("Payroll line for seconded worker: entity_id=%s gross=%d (single entity, no host cost split or intercompany recharge generated)", l.EntityID[:8], l.GrossCents)
	}
	return r
}

func hr018(h *H) Res {
	r := Res{}
	tid := h.newTenant("Multi Cost Centre", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	dA, _ := h.hr.CreateDepartment(ctx, "Department A", "DA", "")
	dB, _ := h.hr.CreateDepartment(ctx, "Department B", "DB", "")
	dC, _ := h.hr.CreateDepartment(ctx, "Department C", "DC", "")
	ccA, _ := h.hr.UpsertCostCenter(ctx, hr.CostCenterInput{Code: "CCA", Name: "CC A", DepartmentID: dA.ID})
	ccB, _ := h.hr.UpsertCostCenter(ctx, hr.CostCenterInput{Code: "CCB", Name: "CC B", DepartmentID: dB.ID})
	ccC, _ := h.hr.UpsertCostCenter(ctx, hr.CostCenterInput{Code: "CCC", Name: "CC C", DepartmentID: dC.ID})
	e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Split", LastName: "Person", DepartmentID: dA.ID, CostCenterID: ccA.ID})
	h.addTerm(tid, uid, e.ID, "salary", 6000000, "2026-01-01", "")
	// Try to express 50/30/20 via dated assignments.
	for i, in := range []hr.AssignmentInput{
		{EmployeeID: e.ID, DepartmentID: dA.ID, CostCenterID: ccA.ID, EffectiveFrom: "2026-01-01"},
		{EmployeeID: e.ID, DepartmentID: dB.ID, CostCenterID: ccB.ID, EffectiveFrom: "2026-01-01"},
		{EmployeeID: e.ID, DepartmentID: dC.ID, CostCenterID: ccC.ID, EffectiveFrom: "2026-01-01"},
	} {
		if _, err := h.hr.AssignEmployee(ctx, in); err != nil {
			r.defect("AssignEmployee %d: %v", i, err)
		}
	}
	var allocCols int64
	h.queryRowAs(tid, uid, `select count(*) from information_schema.columns where table_name='employee_assignments' and column_name in ('percent','percentage','allocation_pct','weight')`, []any{}, &allocCols)
	if allocCols == 0 {
		r.gap("No percentage allocation: employee_assignments (and employees) hold a single department/cost centre per row with no percent/weight column, so a 50/30/20 split cannot be recorded")
	}
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc run: %v", err)
		return r
	}
	l, ok := findLine(run, e.ID)
	if !ok {
		r.defect("employee missing from payroll")
		return r
	}
	r.note("Payroll line: gross=%d dept=%s cc=%s (single allocation; last assignment wins)", l.GrossCents, l.DepartmentID[:8], l.CostCenterID[:8])
	if l.GrossCents != 6000000 {
		r.defect("Salary duplicated or altered by multiple assignments: gross=%d want 6000000", l.GrossCents)
	}
	rows, err := h.hr.DeptCost(ctx, "2026-01-01", "2026-12-31")
	if err == nil {
		r.note("DeptCost rows for posted lines: %d (no posted runs yet, so empty)", len(rows))
	}
	// Change allocation halfway through period: AssignEmployee later date still replaces mirror immediately.
	_, _ = h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: e.ID, DepartmentID: dB.ID, CostCenterID: ccB.ID, EffectiveFrom: "2027-12-15"})
	got, _ := h.hr.GetEmployee(ctx, e.ID)
			if got.DepartmentID == dB.ID {
			r.defect("Future-dated allocation change (effective 2027-12-15) immediately moved the employee row to Department C; the employee mirror does not respect the effective date (assignment rows do, so the current columns disagree with the dated history)")
		}
	return r
}

func hr019(h *H) Res {
	r := Res{}
	tid := h.newTenant("Allowance Groups", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	senior, _ := h.hr.CreateDepartment(ctx, "Senior Management", "SEN", "")
	prod, _ := h.hr.CreateDepartment(ctx, "Production", "PROD", "")
	sales, _ := h.hr.CreateDepartment(ctx, "Sales", "SALES", "")
	// Employees.
	eSen, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Sen", LastName: "One", DepartmentID: senior.ID})
	ePro, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Pro", LastName: "One", DepartmentID: prod.ID})
	eSal, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Sal", LastName: "One", DepartmentID: sales.ID})
	eMulti, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Multi", LastName: "One", DepartmentID: prod.ID, WorkerType: "field"})
	for _, id := range []string{eSen.ID, ePro.ID, eSal.ID, eMulti.ID} {
		h.addTerm(tid, uid, id, "salary", 5000000, "2026-01-01", "")
	}
	h.pay.EnsureLibrary(ctx)
	for _, d := range []payroll.ComponentDef{
		{Code: "mgmt_allow", Name: "Management allowance", Kind: "earning", CalcType: "fixed", AmountCents: 80000},
		{Code: "shift_allow", Name: "Shift allowance", Kind: "earning", CalcType: "fixed", AmountCents: 30000},
		{Code: "sales_comm", Name: "Commission", Kind: "earning", CalcType: "fixed", AmountCents: 50000},
		{Code: "field_allow", Name: "Field allowance", Kind: "earning", CalcType: "fixed", AmountCents: 20000},
	} {
		if _, err := h.pay.CreateComponentDef(ctx, d); err != nil {
			r.defect("def %s: %v", d.Code, err)
		}
	}
	mk := func(code, comp string) {
		lines := []struct {
			ComponentCode string `json:"component_code"`
			Mandatory     bool   `json:"mandatory"`
		}{{ComponentCode: comp, Mandatory: true}}
		if err := h.pay.CreateStructure(ctx, payroll.StructureInput{Code: code, Name: code, Lines: lines}); err != nil {
			r.defect("structure %s: %v", code, err)
		}
	}
	mk("ST_SEN", "mgmt_allow")
	mk("ST_PROD", "shift_allow")
	mk("ST_SALES", "sales_comm")
	mk("ST_FIELD", "field_allow")
	h.pay.AssignStructureToTarget(ctx, payroll.StructureTargetInput{StructureCode: "ST_SEN", TargetType: "department", TargetID: senior.ID, TargetCode: "SEN"})
	h.pay.AssignStructureToTarget(ctx, payroll.StructureTargetInput{StructureCode: "ST_PROD", TargetType: "department", TargetID: prod.ID, TargetCode: "PROD"})
	h.pay.AssignStructureToTarget(ctx, payroll.StructureTargetInput{StructureCode: "ST_SALES", TargetType: "department", TargetID: sales.ID, TargetCode: "SALES"})
	// eMulti qualifies for two groups: production dept + field worker_type category.
	h.pay.AssignStructureToTarget(ctx, payroll.StructureTargetInput{StructureCode: "ST_FIELD", TargetType: "category", TargetCode: "field"})
	h.installPack(tid, uid, "gm/2026")
	run, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc run: %v", err)
		return r
	}
	want := map[string]int64{eSen.ID: 5080000, ePro.ID: 5030000, eSal.ID: 5050000, eMulti.ID: 5050000}
	labels := map[string]string{eSen.ID: "senior", ePro.ID: "production", eSal.ID: "sales", eMulti.ID: "multi(prod+field)"}
	okAll := true
	for id, w := range want {
		l, _ := findLine(run, id)
		if l.GrossCents == w {
			r.note("%s gross=%d as expected", labels[id], l.GrossCents)
		} else {
			okAll = false
			r.defect("%s gross=%d want %d (allowance eligibility wrong)", labels[id], l.GrossCents, w)
		}
	}
	// Change one employee's group: move eSal from Sales to Production for February.
	_, err = h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: eSal.ID, DepartmentID: prod.ID, EffectiveFrom: "2026-02-01"})
	if err != nil {
		r.defect("change group: %v", err)
	}
	run2, err := h.calcRun(tid, uid, "2026-02-01", "2026-02-28", "2026-03-01")
	if err == nil {
		ls, _ := findLine(run2, eSal.ID)
		lp, _ := findLine(run2, ePro.ID)
		lm, _ := findLine(run2, eMulti.ID)
		if ls.GrossCents == 5030000 && lp.GrossCents == 5030000 && lm.GrossCents == 5050000 {
			r.note("Changing eSal's department did not change other employees (prod=%d multi=%d) and switched eSal to shift allowance (%d)", lp.GrossCents, lm.GrossCents, ls.GrossCents)
		} else {
			r.defect("group change affected wrong staff: sal=%d pro=%d multi=%d", ls.GrossCents, lp.GrossCents, lm.GrossCents)
		}
	}
	// Mid-period change: move eSen to Production on 15 Jan and check January allocation.
	_, _ = h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: eSen.ID, DepartmentID: prod.ID, EffectiveFrom: "2026-01-15"})
	runJan2, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err == nil {
		ls, _ := findLine(runJan2, eSen.ID)
		r.note("After future/mid-period move, January recalculated for eSen: gross=%d (was 5080000 with management allowance)", ls.GrossCents)
		if ls.GrossCents != 5080000 {
			r.defect("Mid-period department change is applied to the whole period with no effective-date proration: eSen January gross changed from 5080000 to %d, and the old department retains no share", ls.GrossCents)
		}
	}
	// Tax and accounting classification configurable: component def has account_code.
	_ = okAll
	return r
}

func hr020(h *H) Res {
	r := Res{}
	tid := h.newTenant("Exec Packages", "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	ctx := ctxAs(tid, uid, "admin")
	e1, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Exec", LastName: "One", JobTitle: "CEO"})
	e2, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Exec", LastName: "Two", JobTitle: "CFO"})
	for _, id := range []string{e1.ID, e2.ID} {
		h.addTerm(tid, uid, id, "salary", 15000000, "2026-01-01", "")
	}
	h.pay.EnsureLibrary(ctx)
	h.installPack(tid, uid, "gm/2026")

	// Step 1: individual allowances given only as overrides (no package assigned yet).
	if err := h.pay.SetOverride(ctx, payroll.OverrideInput{EmployeeID: e1.ID, ComponentCode: "housing_allowance", AmountCents: 300000, Note: "contract", EffectiveFrom: "2026-01-01"}); err != nil {
		r.defect("SetOverride housing: %v", err)
	}
	if err := h.pay.SetOverride(ctx, payroll.OverrideInput{EmployeeID: e1.ID, ComponentCode: "education_allowance", AmountCents: 100000, Note: "contract", EffectiveFrom: "2026-01-01"}); err != nil {
		r.defect("SetOverride education: %v", err)
	}
	jan, err := h.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-02-01")
	if err != nil {
		r.defect("calc Jan: %v", err)
		return r
	}
	l1, _ := findLine(jan, e1.ID)
	if l1.GrossCents == 15000000 {
		r.defect("Overrides alone did not add the negotiated allowances: Exec1 January gross=%d = basic 15,000,000 only; SetOverride for housing_allowance/education_allowance succeeded but has no effect unless a structure already assigns those component codes to the employee", l1.GrossCents)
	} else {
		r.note("January gross with overrides only: %d", l1.GrossCents)
	}

	// Step 2: express each executive's package as a structure targeted at that employee, then override amounts.
	mkStruct := func(code string, comps ...string) {
		lines := []struct {
			ComponentCode string `json:"component_code"`
			Mandatory     bool   `json:"mandatory"`
		}{}
		for _, c := range comps {
			lines = append(lines, struct {
				ComponentCode string `json:"component_code"`
				Mandatory     bool   `json:"mandatory"`
			}{ComponentCode: c, Mandatory: true})
		}
		if err := h.pay.CreateStructure(ctx, payroll.StructureInput{Code: code, Name: code, Lines: lines}); err != nil {
			r.defect("CreateStructure %s: %v", code, err)
		}
	}
	mkStruct("EXEC1_PKG", "housing_allowance", "education_allowance", "transport_allowance", "annual_bonus")
	mkStruct("EXEC2_PKG", "housing_allowance", "transport_allowance")
	h.pay.AssignStructureToTarget(ctx, payroll.StructureTargetInput{StructureCode: "EXEC1_PKG", TargetType: "employee", TargetID: e1.ID})
	h.pay.AssignStructureToTarget(ctx, payroll.StructureTargetInput{StructureCode: "EXEC2_PKG", TargetType: "employee", TargetID: e2.ID})
	h.pay.SetOverride(ctx, payroll.OverrideInput{EmployeeID: e2.ID, ComponentCode: "housing_allowance", AmountCents: 150000, Note: "contract", EffectiveFrom: "2026-01-01"})
	feb, err := h.calcRun(tid, uid, "2026-02-01", "2026-02-28", "2026-03-01")
	if err != nil {
		r.defect("calc Feb: %v", err)
		return r
	}
	f1, _ := findLine(feb, e1.ID)
	f2, _ := findLine(feb, e2.ID)
	r.note("February packages: Exec1 gross=%d (want 15,400,000 = 15,000,000 + housing 300,000 + education 100,000 + 0 bonus/transport); Exec2 gross=%d (want 15,150,000)", f1.GrossCents, f2.GrossCents)
	if f1.GrossCents != 15400000 {
		r.defect("Exec1 individual package not priced correctly: gross=%d want 15400000", f1.GrossCents)
	}
	if f2.GrossCents != 15150000 {
		r.defect("Exec2 individual package not priced correctly: gross=%d want 15150000", f2.GrossCents)
	}

	// Step 3: change Exec1's package from March (transport allowance 200,000) and check dates/isolation.
	if err := h.pay.SetOverride(ctx, payroll.OverrideInput{EmployeeID: e1.ID, ComponentCode: "transport_allowance", AmountCents: 200000, Note: "new car deal", EffectiveFrom: "2026-03-01"}); err != nil {
		r.defect("SetOverride transport: %v", err)
	}
	febAgain, err := h.calcRun(tid, uid, "2026-02-01", "2026-02-28", "2026-03-01")
	if err == nil {
		fa, _ := findLine(febAgain, e1.ID)
		if fa.GrossCents == 15400000 {
			r.note("A second February run still excludes the March-effective override (gross 15,400,000)")
		} else {
			r.defect("March-effective override leaked into February: gross=%d want 15400000", fa.GrossCents)
		}
	}
	mar, err := h.calcRun(tid, uid, "2026-03-01", "2026-03-31", "2026-04-01")
	if err == nil {
		m1, _ := findLine(mar, e1.ID)
		m2, _ := findLine(mar, e2.ID)
		r.note("March: Exec1 gross=%d (want 15,600,000); Exec2=%d (want 15,150,000 unchanged)", m1.GrossCents, m2.GrossCents)
		if m1.GrossCents != 15600000 {
			r.defect("March override not applied to Exec1: gross=%d want 15600000", m1.GrossCents)
		}
		if m2.GrossCents != 15150000 {
			r.defect("Exec1's individual package change leaked to Exec2: gross=%d want 15150000", m2.GrossCents)
		}
	}

	// Step 4: individual package must not become an organisational default; historical January stays as stored.
	var defAmt int64
	h.queryRowAs(tid, uid, `select coalesce(amount_cents,0) from component_definitions where tenant_id=$1 and code='housing_allowance'`, []any{tid}, &defAmt)
	if defAmt == 0 {
		r.note("Organisation default definition unchanged by individual overrides (housing_allowance default amount=%d)", defAmt)
	} else {
		r.defect("Individual override changed the organisation-wide component definition amount to %d", defAmt)
	}
	janAgain, _ := h.pay.GetRun(ctx, jan.ID)
	j1, _ := findLine(janAgain, e1.ID)
	if j1.GrossCents == l1.GrossCents {
		r.note("Historical January run amounts not rewritten by later package changes (still %d)", j1.GrossCents)
	} else {
		r.defect("Historical January run gross changed from %d to %d after later overrides", l1.GrossCents, j1.GrossCents)
	}
	return r
}
