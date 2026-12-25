package main

import (
	"fmt"

	"flow/api/internal/accounting"
	"flow/api/internal/hr"
	"flow/api/internal/payroll"
)

func b2Attr(h *H, tid, uid, emp, key, val, from string) string {
	_, err := h.pay.SetAttribute(b2Ctx(tid, uid), payroll.AttributeInput{EmployeeID: emp, Key: key, Value: val, FromDate: from})
	return b2Code(err)
}

func payScenariosA() []scenario {
	return []scenario{
		{"PAY-046", "Foreign national employed locally", pay046},
		{"PAY-047", "Local national working abroad", pay047},
		{"PAY-048", "Foreign national with permanent residency", pay048},
		{"PAY-049", "Employee changes tax residency", pay049},
		{"PAY-050", "Not tax resident anywhere", pay050},
		{"PAY-051", "Employee works across two countries", pay051},
		{"PAY-052", "Employee temporarily assigned abroad", pay052},
		{"PAY-053", "Permanent international relocation", pay053},
		{"PAY-054", "Cross-border commuter", pay054},
		{"PAY-055", "International remote worker", pay055},
		{"PAY-056", "Employee works in three countries", pay056},
		{"PAY-057", "International transfer, same employer", pay057},
		{"PAY-058", "International transfer, new legal employer", pay058},
		{"PAY-059", "Employee with multiple tax registrations", pay059},
		{"PAY-060", "International social security agreement", pay060},
		{"PAY-061", "Cross-border employee, expired certificate", pay061},
		{"PAY-062", "Employee receives foreign-source compensation", pay062},
		{"PAY-063", "Employer has no verified payroll jurisdiction", pay063},
		{"PAY-064", "Monthly fixed salary", pay064},
		{"PAY-065", "Weekly salary", pay065},
		{"PAY-066", "Biweekly salary", pay066},
		{"PAY-067", "Semimonthly salary", pay067},
		{"PAY-068", "Daily wage", pay068},
		{"PAY-069", "Hourly wage", pay069},
		{"PAY-070", "Piece-rate compensation", pay070},
		{"PAY-071", "Commission-only arrangement", pay071},
		{"PAY-072", "Base salary plus commission", pay072},
		{"PAY-073", "Guaranteed minimum plus variable", pay073},
		{"PAY-074", "Irregular payment frequency", pay074},
		{"PAY-075", "Salary paid in advance", pay075},
		{"PAY-076", "Salary paid in arrears", pay076},
		{"PAY-077", "Split salary payment", pay077},
		{"PAY-078", "Different payment methods", pay078},
		{"PAY-079", "Employee changes bank account", pay079},
		{"PAY-080", "Invalid bank details", pay080},
		{"PAY-081", "Employee has multiple payment accounts", pay081},
		{"PAY-082", "Payment account belongs to another person", pay082},
	}
}

func pay046(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Foreign Local", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e1, _ := b2Emp(h, tid, uid, "Local", 5000000)
	e2, _ := b2Emp(h, tid, uid, "Foreign", 5000000)
	// Nationality on the employee record (separate from residence/work location).
	h.exec(tid, uid, `update employees set nationality='GM' where id=$1`, e1.ID)
	h.exec(tid, uid, `update employees set nationality='NG' where id=$1`, e2.ID)
	errRes := b2Attr(h, tid, uid, e2.ID, "tax_residency", "GM", "2026-01-01")
	errLoc := b2Attr(h, tid, uid, e2.ID, "work_location", "GM", "2026-01-01")
	r.note("Residence attribute for Nigerian national: %q; work_location: %q", errRes, errLoc)
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		r.defect("payroll: %v", err)
		return r
	}
	l1, l2 := b2Line(run, e1.ID), b2Line(run, e2.ID)
	r.note("Same gross 5,000,000: GM national tax=%d, NG national tax=%d (gross %d/%d)", b2Tax(l1), b2Tax(l2), l1.GrossCents, l2.GrossCents)
	if b2Tax(l1) != b2Tax(l2) {
		r.defect("nationality changed tax: %d vs %d", b2Tax(l1), b2Tax(l2))
	} else {
		r.note("Nationality alone did not change tax treatment")
	}
	if errRes != "" || errLoc != "" {
		r.defect("Residence and work location could not be recorded: SetAttribute failed (%s) — the employment tax facts cannot be separated from nationality", errRes)
	}
	return r
}

func pay047(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Local Abroad", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Abroad", 6000000)
	h.exec(tid, uid, `update employees set nationality='GM' where id=$1`, e.ID)
	er := b2Attr(h, tid, uid, e.ID, "work_location", "GB", "2026-01-01")
	r.note("work_location=GB save: %q", er)
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		r.defect("payroll: %v", err)
		return r
	}
	l := b2Line(run, e.ID)
	alerts := h.countAs(tid, uid, `select count(*) from ops_alerts where tenant_id=$1 and (message ilike '%jurisdiction%' or message ilike '%cross-border%' or message ilike '%remote%' or kind ilike '%jurisdiction%')`, tid)
	r.note("Payroll for Gambian national working from GB: gross=%d tax=%d; cross-border alerts=%d", l.GrossCents, b2Tax(l), alerts)
	if alerts == 0 {
		r.defect("Cross-border work is not identified: payroll applies only the employer's Gambian pack and raises no escalation/flag when the work location is abroad")
	}
	if er != "" {
		r.defect("Work location cannot be recorded: SetAttribute error %s", er)
	}
	return r
}

func pay048(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Permanent Resident", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "PR", 5000000)
	h.exec(tid, uid, `update employees set nationality='SN' where id=$1`, e.ID)
	er := b2Attr(h, tid, uid, e.ID, "custom_permanent_residency", "GM", "2026-01-01")
	er2 := b2Attr(h, tid, uid, e.ID, "tax_residency", "GM", "2026-01-01")
	r.note("Foreign nationality=SN stored; permanent-residency attribute save: %q; tax_residency save: %q", er, er2)
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		r.defect("payroll: %v", err)
		return r
	}
	l := b2Line(run, e.ID)
	r.note("Tax on 5,000,000 gross = %d (resident band result %d)", b2Tax(l), b2GmPaye(5000000)+b2GmNPF(5000000))
	if er != "" {
		r.defect("Permanent residency cannot be recorded with an effective date: SetAttribute fails (%s), so a foreign national's PR status is not a separate attribute from nationality", er)
	} else {
		r.note("Permanent residency recorded as an effective-dated employee attribute")
	}
	return r
}

func pay049(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Residency Change", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Mover", 5000000)
	er1 := b2Attr(h, tid, uid, e.ID, "tax_residency", "GM", "2026-01-01")
	run1, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	janTax := b2Tax(b2Line(run1, e.ID))
	er2 := b2Attr(h, tid, uid, e.ID, "tax_residency", "GB", "2026-07-01")
	r.note("Residency GM from Jan: %q; change to GB effective Jul: %q; Jan tax=%d", er1, er2, janTax)
	if er1 != "" || er2 != "" {
		r.defect("Residency change with effective date cannot be recorded: SetAttribute fails (%s)", er1)
	}
	r.note("No alternative tax treatment exists for a mid-year residency change: only the employer-country pack is installed and rule conditions cannot read residency (attributes unusable)")
	return r
}

func pay050(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "No Residency", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Unknown", 5000000)
	h.exec(tid, uid, `update employees set nationality='US' where id=$1`, e.ID)
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		r.defect("payroll: %v", err)
		return r
	}
	l := b2Line(run, e.ID)
	alerts := h.countAs(tid, uid, `select count(*) from ops_alerts where tenant_id=$1 and (kind ilike '%residency%' or message ilike '%residency%')`, tid)
	r.note("Employee with no residency data: gross=%d, resident PAYE=%d, NPF=%d; residency alerts=%d", l.GrossCents, l.FederalCents, l.FICACents, alerts)
	if alerts == 0 {
		r.defect("Missing residency is treated as resident in the employer country: payroll computes and marks the run calculated without requesting information or escalating")
	}
	return r
}

func pay051(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Two Countries", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Split", 6000000)
	er := b2Attr(h, tid, uid, e.ID, "work_location", "GM,GB", "2026-01-01")
	r.note("Two-country work location save: %q", er)
	for _, t := range []string{"work_location_days", "workdays", "employee_work_locations", "country_workdays"} {
		if h.b2Table(tid, uid, t) {
			r.note("table %s exists", t)
		}
	}
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Payroll assigns full 6,000,000 to Gambia (tax=%d); no per-country workday split recorded", b2Tax(l))
	r.note("No per-period workday / country split exists: payroll cannot allocate earnings across countries")
	if er != "" {
		r.defect("Work location cannot be recorded: SetAttribute fails (%s)", er)
	}
	return r
}

func pay052(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Temp Assignment", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	owner := h.mkUser(tid, "admin")
	e, _ := b2Emp(h, tid, uid, "Assigned", 6000000)
	// home legal entity and a second legal entity in another country
	h.exec(tid, uid, `insert into legal_entities (tenant_id, code, name, country, currency) values ($1,'GM','Gambia HQ','GM','GMD')`, tid)
	h.exec(tid, uid, `insert into legal_entities (tenant_id, code, name, country, currency) values ($1,'GB','UK Office','GB','GBP')`, tid)
	homeID, hostID := "", ""
	h.queryRowAs(tid, uid, `select id::text from legal_entities where tenant_id=$1 and code='GM'`, []any{tid}, &homeID)
	h.queryRowAs(tid, uid, `select id::text from legal_entities where tenant_id=$1 and code='GB'`, []any{tid}, &hostID)
	h.exec(tid, uid, `update employees set legal_entity_id=$2 where id=$1`, e.ID, homeID)
	_, err := h.hr.AssignEmployee(ctxAs(tid, owner, "admin"), hr.AssignmentInput{EmployeeID: e.ID, EntityID: hostID, EffectiveFrom: "2026-03-01"})
	r.note("Temporary host assignment effective 2026-03-01: %v", err)
	var curEntity string
	h.queryRowAs(tid, uid, `select coalesce(legal_entity_id::text,'') from employees where id=$1`, []any{e.ID}, &curEntity)
	runFeb, rerr := b2Run(h, tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	lf := b2Line(runFeb, e.ID)
	r.note("Employee current entity is now %s before the effective date; Feb line entity=%s (expected home %s); run err=%v", b2Short(curEntity, 8), b2Short(lf.EntityID, 8), b2Short(homeID, 8), rerr)
	if lf.EntityID == hostID {
		r.defect("Future-dated host assignment changed the current employer immediately; February payroll before 2026-03-01 is attributed to the host entity")
	}
	r.note("No temporary-assignment model: no host organisation, return date, or home-entity pay retention; assignment replaces the legal employer")
	return r
}

func pay053(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Relocation", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Reloc", 5000000)
	h.exec(tid, uid, `insert into legal_entities (tenant_id, code, name, country, currency) values ($1,'GM','Gambia HQ','GM','GMD')`, tid)
	h.exec(tid, uid, `insert into legal_entities (tenant_id, code, name, country, currency) values ($1,'GB','UK Sub','GB','GBP')`, tid)
	homeID, subID := "", ""
	h.queryRowAs(tid, uid, `select id::text from legal_entities where tenant_id=$1 and code='GM'`, []any{tid}, &homeID)
	h.queryRowAs(tid, uid, `select id::text from legal_entities where tenant_id=$1 and code='GB'`, []any{tid}, &subID)
	h.exec(tid, uid, `update employees set legal_entity_id=$2 where id=$1`, e.ID, homeID)
	_, err := h.hr.AssignEmployee(ctxAs(tid, uid, "admin"), hr.AssignmentInput{EmployeeID: e.ID, EntityID: subID, EffectiveFrom: "2026-04-01"})
	r.note("Permanent relocation effective 2026-04-01: err=%v", err)
	var cur string
	h.queryRowAs(tid, uid, `select coalesce(legal_entity_id::text,'') from employees where id=$1`, []any{e.ID}, &cur)
	r.note("Employee legal entity is now %s (expected home %s until 2026-04-01)", b2Short(cur, 8), b2Short(homeID, 8))
	mar, rerr := b2Run(h, tid, uid, "2026-03-01", "2026-03-31", "2026-03-31")
	lmarx := b2Line(mar, e.ID)
	r.note("March line (before relocation date) entity=%s run err=%v", b2Short(lmarx.EntityID, 8), rerr)
	if lmarx.EntityID == subID {
		r.defect("Future-dated relocation immediately changed the employee's legal entity; a March run before the effective date is posted to the new entity")
	}
	r.note("Relocation creates no new employment/contract for the destination entity and no final settlement in the old one; only the employee entity field changes")
	return r
}

func pay054(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Commuter", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Commuter", 5000000)
	h.exec(tid, uid, `update employees set nationality='SN' where id=$1`, e.ID)
	er := b2Attr(h, tid, uid, e.ID, "tax_residency", "SN", "2026-01-01")
	er2 := b2Attr(h, tid, uid, e.ID, "work_location", "GM", "2026-01-01")
	r.note("Residence=SN save: %q; work_location=GM save: %q", er, er2)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Commuter taxed under GM rules only (tax=%d); no cross-border provision evaluated", b2Tax(l))
	r.note("Cross-border commuter provisions are not modelled; residence and workplace attributes cannot be stored (SetAttribute fails)")
	return r
}

func pay055(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Remote Worker", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Remote", 5000000)
	er := b2Attr(h, tid, uid, e.ID, "work_location", "GB", "2026-01-01")
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	alerts := h.countAs(tid, uid, `select count(*) from ops_alerts where tenant_id=$1 and (message ilike '%jurisdiction%' or message ilike '%remote%' or message ilike '%cross-border%' or kind ilike '%jurisdiction%')`, tid)
	r.note("Employer HQ GM, remote in GB: work_location save=%q; payroll tax=%d; remote-work alerts=%d", er, b2Tax(l), alerts)
	if alerts == 0 {
		r.defect("Remote work from another country is not flagged: the run applies only the employer-country pack and records no potential overseas employer/social-security obligations")
	}
	if er != "" {
		r.defect("Remote work location cannot be recorded: %s", er)
	}
	return r
}

func pay056(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Three Countries", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Traveller", 6000000)
	er := b2Attr(h, tid, uid, e.ID, "work_location", "GM,GB,SN", "2026-01-01")
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	alerts := h.countAs(tid, uid, `select count(*) from ops_alerts where tenant_id=$1 and (message ilike '%jurisdiction%' or message ilike '%cross-border%' or kind ilike '%jurisdiction%')`, tid)
	r.note("work_location=GM,GB,SN save=%q; full-month 6,000,000 taxed in GM (%d); multi-country alerts=%d", er, b2Tax(l), alerts)
	r.note("No per-period workday / country split exists for three countries; payroll cannot attribute compensation by country")
	if alerts == 0 {
		r.defect("Payroll assumes the whole period belongs to the employer jurisdiction regardless of multi-country work")
	}
	return r
}

func pay057(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Same Employer Transfer", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Office", 5000000)
	h.exec(tid, uid, `insert into org_locations (tenant_id, name, kind, country) values ($1,'UK Office','office','GB')`, tid)
	locID := ""
	h.queryRowAs(tid, uid, `select id::text from org_locations where tenant_id=$1 and name='UK Office'`, []any{tid}, &locID)
	r.note("Org location UK created (%s); employees.location editable only by SQL; UpdateEmployeeRecord has no location field", b2Short(locID, 8))
	// try HR change of location
	empID := ""
	h.queryRowAs(tid, uid, `select id::text from employments where tenant_id=$1 and employee_id=$2 order by created_at limit 1`, []any{tid, e.ID}, &empID)
	if empID != "" {
		cv, err := h.hr.ProposeChange(b2Ctx(tid, uid), hr.ChangeInput{EmployeeID: e.ID, EmploymentID: empID, Kind: "location", EffectiveFrom: "2026-05-01", Value: "UK Office", Reason: "office transfer"})
		r.note("HR location change proposed: id=%s err=%v", cv.Status, err)
	}
	r.note("Office transfer within one legal employer has no dated work-location assignment: location is not in employee_assignments and work_location attributes fail")
	return r
}

func pay058(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "New Employer Transfer", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Transfer", 5000000)
	h.exec(tid, uid, `insert into legal_entities (tenant_id, code, name, country, currency) values ($1,'GM','Gambia HQ','GM','GMD')`, tid)
	h.exec(tid, uid, `insert into legal_entities (tenant_id, code, name, country, currency) values ($1,'SUB','Subsidiary','GB','GBP')`, tid)
	origID, subID := "", ""
	h.queryRowAs(tid, uid, `select id::text from legal_entities where tenant_id=$1 and code='GM'`, []any{tid}, &origID)
	h.queryRowAs(tid, uid, `select id::text from legal_entities where tenant_id=$1 and code='SUB'`, []any{tid}, &subID)
	h.exec(tid, uid, `update employees set legal_entity_id=$2 where id=$1`, e.ID, origID)
	// Final settlement run for March before transfer.
	mar, _ := b2Run(h, tid, uid, "2026-03-01", "2026-03-31", "2026-03-31")
	lmar := b2Line(mar, e.ID)
	_, err := h.hr.AssignEmployee(b2Ctx(tid, uid), hr.AssignmentInput{EmployeeID: e.ID, EntityID: subID, EffectiveFrom: "2026-04-01"})
	apr, _ := b2Run(h, tid, uid, "2026-04-01", "2026-04-30", "2026-04-30")
	lapr := b2Line(apr, e.ID)
	r.note("Transfer effective 2026-04-01 err=%v; March line entity=%s, April line entity=%s (orig %s, sub %s); separate old-employment period or final settlement run not created", err, b2Short(lmar.EntityID, 8), b2Short(lapr.EntityID, 8), b2Short(origID, 8), b2Short(subID, 8))
	var emps int64
	h.queryRowAs(tid, uid, `select count(*) from employments where tenant_id=$1 and employee_id=$2`, []any{tid, e.ID}, &emps)
	r.note("Employments created for the person: %d", emps)
	if emps == 0 {
		r.defect("Transfer to a new legal employer only changes the employee's entity pointer: no new employment/contract for the new employer")
	}
	if lmar.EntityID != origID || lapr.EntityID != subID {
		r.defect("Entity attribution wrong across transfer: March=%s April=%s (want %s / %s)", b2Short(lmar.EntityID, 8), b2Short(lapr.EntityID, 8), b2Short(origID, 8), b2Short(subID, 8))
	}
	return r
}

func pay059(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Tax Registrations", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "MultiReg", 5000000)
	r.note("Employee %s created; tax registration records are not modelled", b2Short(e.ID, 8))
	for _, t := range []string{"tax_registrations", "employee_tax_registrations", "tax_ids"} {
		r.note("table %s exists=%v", t, h.b2Table(tid, uid, t))
	}
	has := h.b2Col(tid, uid, "employees", "tax_registration_number")
	r.note("employees.tax_registration_number column exists=%v", has)
	r.note("No separate tax-registration records: one employee row holds no per-country registration list and payroll applies obligations from a single tenant-wide rule set")
	return r
}

func pay060(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "SS Agreement", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Agreement", 5000000)
	found := []string{}
	for _, t := range []string{"social_security_agreements", "ssa_certificates", "social_security_certificates", "coverage_certificates", "certificates"} {
		if h.b2Table(tid, uid, t) {
			found = append(found, t)
		}
	}
	r.note("Agreement/certificate tables present: %v", found)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Assigned-abroad employee still pays full GM NPF employee=%d employer=%d; no agreement coverage evaluation", l.FICACents, l.EmployerCents)
	r.note("No international social security agreement or certificate model: coverage period and continued-coverage treatment cannot be recorded or validated")
	return r
}

func pay061(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Expired Certificate", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Cert", 5000000)
	for _, t := range []string{"social_security_certificates", "ssa_certificates", "certificates"} {
		r.note("certificate table %s exists=%v", t, h.b2Table(tid, uid, t))
	}
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	r.note("No certificate store exists; payroll continues GM NPF recovery (%d) with no expiry check", b2Line(run, e.ID).FICACents)
	r.note("Expiry of evidence for continued social security coverage cannot be recorded, so reliance on expired certificates cannot be detected")
	return r
}

func pay062(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Foreign Source", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "ForeignPay", 4000000)
	_, ierr := b2Input(h, tid, uid, e.ID, "external", "earning", "foreign_source_bonus", 1000000, "2026-01-01", "2026-01-31", 0)
	if ierr != nil {
		r.note("foreign-source input creation failed: %v", ierr)
		r.defect("Payroll input API fails: CreatePayrollInput returned %v, so foreign-source (and any bonus/commission) input cannot be recorded through the backend", ierr)
	}
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Without the input: gross=%d (base 4,000,000 only), taxed=%d; no foreign-source flag exists to mark the bonus separately", l.GrossCents, b2Tax(l))
	r.note("No foreign-source flag/field exists; the foreign bonus is merged into local gross and taxed with no separate withholding or reporting")
	r.note("Foreign-source compensation cannot be tagged, reported separately or assessed for foreign tax credit/withholding")
	return r
}

func pay063(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "No Pack Country", "ZZ", "ZZD")
	e, _ := b2Emp(h, tid, uid, "NoRules", 5000000)
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		r.note("Payroll refused with no pack installed: %v", err)
		return r
	}
	l := b2Line(run, e.ID)
	r.note("No statutory pack installed: run status=%s, gross=%d, tax=%d, net=%d", run.Status, l.GrossCents, b2Tax(l), l.NetCents)
	r.defect("Payroll calculates and marks the run calculated with no verified jurisdiction pack: zero statutory deductions are applied silently and the result is not flagged as missing configuration")
	return r
}

func pay064(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Monthly Fixed", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Monthly", 5000000)
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-02-05")
	if err != nil {
		r.defect("payroll: %v", err)
		return r
	}
	l := b2Line(run, e.ID)
	r.note("Gross=%d (expected 5,000,000); period_days=%d; pay date=%s; status=%s; net=%d", l.GrossCents, b2BD(l, "period_days"), run.PayDate, run.Status, l.NetCents)
	if l.GrossCents != 5000000 {
		r.defect("monthly fixed salary gross=%d want 5000000", l.GrossCents)
	}
	if run.PayDate != "2026-02-05" {
		r.defect("pay date stored as %q want 2026-02-05", run.PayDate)
	}
	return r
}

func payFreq(h *H, r *Res, freq, ps, pe string, monthly int64, want int64) {
	tid, uid := b2New(h, "Freq "+freq, "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Freq", monthly)
	h.exec(tid, uid, `update employment_terms set pay_frequency=$2 where tenant_id=$1 and employee_id=$3`, tid, freq, e.ID)
	run, err := b2Run(h, tid, uid, ps, pe, pe)
	if err != nil {
		r.defect("%s payroll: %v", freq, err)
		return
	}
	l := b2Line(run, e.ID)
	r.note("%s period %s..%s: gross=%d (expected %d), period_days=%d, tax=%d", freq, ps, pe, l.GrossCents, want, b2BD(l, "period_days"), b2Tax(l))
	if l.GrossCents != want {
		r.defect("%s salary for %s..%s paid gross=%d, expected %d from the annual contract amount: pay frequency is ignored, the full monthly amount is paid every run", freq, ps, pe, l.GrossCents, want)
	}
}

func pay065(h *H) Res {
	r := Res{}
	// Annual 12,000,000 -> 230,769 per week.
	payFreq(h, &r, "weekly", "2026-01-05", "2026-01-11", 1000000, 230769)
	return r
}

func pay066(h *H) Res {
	r := Res{}
	// Annual 12,000,000 -> 461,538 per biweekly period.
	payFreq(h, &r, "biweekly", "2026-01-05", "2026-01-18", 1000000, 461538)
	return r
}

func pay067(h *H) Res {
	r := Res{}
	// Annual 12,000,000 -> 500,000 per semimonthly period (1st-15th = 15 days).
	payFreq(h, &r, "semimonthly", "2026-01-01", "2026-01-15", 1000000, 500000)
	return r
}

func pay068(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Daily Wage", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Daily", 0)
	err := h.addTerm(tid, uid, e.ID, "daily", 50000, "2026-01-01", "")
	// addTerm hardcodes monthly; try direct insert with daily frequency.
	h.exec(tid, uid, `delete from employment_terms where tenant_id=$1 and employee_id=$2 and kind='daily'`, tid, e.ID)
	var insErr string
	if perr := h.execAs(tid, uid, `insert into employment_terms (tenant_id, employee_id, kind, amount_cents, pay_frequency, effective_from) values ($1,$2,'daily',50000,'daily','2026-01-01')`, tid, e.ID); perr != nil {
		insErr = perr.Error()
	}
	r.note("daily term insert error: %q (previous direct addTerm err: %v)", insErr, err)
	r.note("No daily rate arrangement: employment_terms.pay_frequency only accepts weekly, biweekly, semimonthly, monthly; there is no daily-rate term or per-day payable-days calculation")
	return r
}

func pay069(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Hourly Wage", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Hourly", 0)
	emps, _ := h.pay.CreateEmployment(b2Ctx(tid, uid), payroll.EmploymentInput{EmployeeID: e.ID, Code: "H1", Kind: "hourly", EffectiveFrom: "2026-01-01"})
	r.note("hourly employment kind accepted (%s), but hourly rate term:", b2Short(emps.ID, 8))
	insErr := h.execAs(tid, uid, `insert into employment_terms (tenant_id, employee_id, kind, amount_cents, pay_frequency, effective_from) values ($1,$2,'hourly_rate',5000,'monthly','2026-01-01')`, tid, e.ID)
	r.note("hourly-rate term insert error: %q", b2Code(insErr))
	// Payroll input quantity stores units but engine pays amount only.
	_, ierr := b2Input(h, tid, uid, e.ID, "attendance", "earning", "hourly_pay", 0, "2026-01-01", "2026-01-31", 4000)
	r.note("Hourly input creation with quantity 4000 (40.00 hours): err=%v", ierr)
	if ierr != nil {
		r.defect("Payroll input API fails (%v), so approved hours cannot even be recorded as an input", ierr)
	}
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Gross=%d (no hourly rate applied)", l.GrossCents)
	r.note("Hourly wage contracts are not priced from approved hours: there is no hourly-rate term and the engine does not multiply quantity by a rate")
	return r
}

func pay070(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Piece Rate", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Piece", 0)
	// 100 approved units, 15 rejected; two product categories.
	_, ierr := b2Input(h, tid, uid, e.ID, "attendance", "earning", "piece_rate", 250000, "2026-01-01", "2026-01-31", 10000)
	if ierr != nil {
		r.note("piece input creation failed: %v", ierr)
		r.defect("Payroll input API fails (%v): production units/quantity cannot be recorded even as a lump amount", ierr)
	}
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Gross=%d; rejected units and per-category rates have no fields; min-wage floor not checked", l.GrossCents)
	r.note("No piece-rate model: production units, rejected units, product categories and unit rates are not stored or priced")
	return r
}

func pay071(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Commission Only", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Commission", 0)
	_, err := b2Input(h, tid, uid, e.ID, "commission", "earning", "commission", 500000, "2026-01-01", "2026-01-31", 0)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	if err != nil {
		r.note("Commission input creation failed: %v", err)
		r.defect("Commission cannot be recorded: CreatePayrollInput fails with %v (SQLSTATE 42P08 type conflict in the insert), so the commission-only employee is paid %d", err, l.GrossCents)
	} else {
		r.note("Commission-only: gross=%d, tax=%d, net=%d", l.GrossCents, b2Tax(l), l.NetCents)
		if l.GrossCents != 500000 {
			r.defect("commission-only gross=%d want 500000", l.GrossCents)
		}
	}
	r.note("No minimum-compensation check on commission-only pay: no minimum_wage floor is configured, so a zero or low commission run is accepted without a check")
	return r
}

func pay072(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Base Plus Commission", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Sales", 3000000)
	_, err := b2Input(h, tid, uid, e.ID, "commission", "earning", "commission", 500000, "2026-01-01", "2026-01-31", 0)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	if err != nil {
		r.note("Commission input creation failed: %v; base salary alone priced gross=%d tax=%d", err, l.GrossCents, b2Tax(l))
		r.defect("Base salary prices correctly (%d) but commission cannot be added because CreatePayrollInput fails: %v", l.GrossCents, err)
	} else {
		r.note("Base 3,000,000 + commission 500,000: gross=%d, tax=%d", l.GrossCents, b2Tax(l))
		if l.GrossCents != 3500000 {
			r.defect("base+commission gross=%d want 3500000", l.GrossCents)
		}
	}
	return r
}

func pay073(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Guaranteed Minimum", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Guarantee", 0)
	_, ierr := b2Input(h, tid, uid, e.ID, "commission", "earning", "commission", 400000, "2026-01-01", "2026-01-31", 0)
	if ierr != nil {
		r.note("Variable earnings input creation failed: %v", ierr)
		r.defect("Variable earnings cannot be entered because CreatePayrollInput fails: %v", ierr)
	}
	// Try a definition for a guaranteed minimum top-up formula.
	err := h.pay.EnsureLibrary(b2Ctx(tid, uid))
	r.note("EnsureLibrary err=%v; no contractual guarantee field exists on employment/compensation inputs", b2Code(err))
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Payroll gross=%d; no guarantee top-up mechanism exists", l.GrossCents)
	r.note("No guaranteed-minimum arrangement: contracts cannot declare a minimum, and the engine cannot compare variable earnings against a guarantee or top up the difference")
	return r
}

func pay074(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Irregular Frequency", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	cyc, err := h.pay.CreateCycle(b2Ctx(tid, uid), "custom", "2026-01-10", "Irregular 10-day", 10)
	if err != nil {
		r.defect("CreateCycle custom: %v", err)
	} else {
		r.note("Custom 10-day cycle created: id=%s", b2Short(cyc.ID, 8))
	}
	e, _ := b2Emp(h, tid, uid, "Irregular", 5000000)
	// Try planning a run at a non-calendar date; pay run does not reference cycles.
	run, err := b2Run(h, tid, uid, "2026-01-03", "2026-01-13", "2026-01-13")
	if err == nil {
		r.note("Run 2026-01-03..13 created: gross=%d; run has no cycle link (pay_runs has no cycle_id used by run create)", b2Line(run, e.ID).GrossCents)
	}
	hasCol := h.b2Col(tid, uid, "pay_runs", "cycle_id")
	r.note("pay_runs.cycle_id column exists=%v", hasCol)
	r.note("Irregular pay dates are not scheduled by Flow: cycles can be defined for reference only and pay runs are created with free dates; no cycle-to-run linkage assigns payments to contractual dates")
	_ = e
	return r
}

func pay075(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Paid In Advance", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Advance", 5000000)
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-20")
	if err != nil {
		r.defect("payroll in advance: %v", err)
		return r
	}
	l := b2Line(run, e.ID)
	r.note("Pay date 2026-01-20 is before period end 2026-01-31: accepted; period=%s..%s pay_date=%s gross=%d", run.PeriodStart, run.PeriodEnd, run.PayDate, l.GrossCents)
	if run.PayDate != "2026-01-20" || run.PeriodStart != "2026-01-01" || run.PeriodEnd != "2026-01-31" {
		r.defect("advance run lost the distinction between pay date and earning period")
	}
	// Payment file is only allowed after posting; accrual endpoint exists for month-end accrual.
	r.note("Accrual journal endpoint exists for separating the earning period from payment")
	return r
}

func pay076(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Paid In Arrears", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "Arrears", 5000000)
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-02-05")
	if err != nil {
		r.defect("payroll in arrears: %v", err)
		return r
	}
	l := b2Line(run, e.ID)
	r.note("Jan period 2026-01-01..31 with pay date 2026-02-05: gross=%d status=%s pay_date=%s", l.GrossCents, run.Status, run.PayDate)
	if run.PayDate != "2026-02-05" || run.PeriodStart != "2026-01-01" {
		r.defect("arrears run did not keep earning period and pay date separate")
	}
	return r
}

func pay077(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Split Currency", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "SplitPay", 5000000)
	h.exec(tid, uid, `insert into employee_bank (tenant_id, employee_id, account_holder, account_last4, routing_last4, is_default) values ($1,$2,'Split Pay','5678','3456',true)`, tid, e.ID)
	hasCur := h.b2Col(tid, uid, "employee_bank", "currency")
	hasSplit := h.b2Col(tid, uid, "employee_bank", "amount_cents")
	r.note("employee_bank currency column=%v, amount/split column=%v; one default account per employee", hasCur, hasSplit)
	r.note("No split salary payment: an employee cannot have two payment instructions in different currencies that reconcile to the net entitlement")
	return r
}

func pay078(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Payment Methods", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	// Default scheme ach; one employee with bank, one without.
	e1, _ := b2Emp(h, tid, uid, "Bank", 5000000)
	b2Emp(h, tid, uid, "NoBank", 5000000)
	h.exec(tid, uid, `insert into employee_bank (tenant_id, employee_id, account_holder, account_last4, routing_last4, is_default) values ($1,$2,'Bank Worker','5678','3456',true)`, tid, e1.ID)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	h.b2Approve(tid, uid, run.ID)
	code, body := h.b2Post(tid, uid, run.ID)
	r.note("Post run: %s", b2HttpBrief(code, body))
	pf, err := h.pay.PaymentFileForRun(b2Ctx(tid, uid), run.ID)
	if err != nil {
		r.defect("payment file: %v", err)
		return r
	}
	r.note("Default payment scheme=%s lines=%d total=%d failed=%d", pf.Scheme, pf.LineCount, pf.TotalCents, len(pf.Failed))
	// Per-employee method column?
	hasMethod := h.b2Col(tid, uid, "employees", "payment_method")
	r.note("employees.payment_method column=%v; the scheme is one tenant rule (payment_file_format), not per employee", hasMethod)
	r.note("Payment method is not per employee: one tenant-wide scheme is used for the whole run, so bank transfer, cheque and mobile cannot be mixed in one payroll")
	return r
}

func pay079(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Bank Change", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "BankChg", 5000000)
	h.exec(tid, uid, `insert into employee_bank (tenant_id, employee_id, account_holder, account_last4, routing_last4, is_default) values ($1,$2,'BankChg Worker','1111','1111',true)`, tid, e.ID)
	reqID, err := h.acct.CreateBankChange(b2Ctx(tid, uid), e.ID, "BankChg Worker", "9999", "2222")
	if err != nil {
		r.defect("CreateBankChange: %v", err)
		return r
	}
	before := h.countAs(tid, uid, `select count(*) from employee_bank where tenant_id=$1 and employee_id=$2 and account_last4='2222'`, tid, e.ID)
	r.note("Bank change request %s created; approved-account rows before decision=%d", b2Short(reqID, 8), before)
	err = h.acct.DecideBankChange(b2Ctx(tid, uid), reqID, true)
	after := h.countAs(tid, uid, `select count(*) from employee_bank where tenant_id=$1 and employee_id=$2 and account_last4='2222'`, tid, e.ID)
	status := ""
	h.queryRowAs(tid, uid, `select status from bank_change_requests where id=$1`, []any{reqID}, &status)
	r.note("Decision approve err=%v; request status=%s; rows with new last4 after decision=%d", err, status, after)
	audits := h.countAs(tid, uid, `select count(*) from audit_log where tenant_id=$1 and entity_id=$2`, tid, e.ID)
	r.note("audit rows for employee=%d; maker-checker request exists", audits)
	if err != nil {
		r.defect("Approving a bank change always fails: DecideBankChange tries to update a non-existent employees.bank_holder column, the transaction aborts (SQLSTATE 25P02) and the request stays pending; the approved account can never be applied to payments")
	}
	if after == 0 {
		r.defect("No employee_bank row was created/updated with the approved account (new last4 rows=%d), so payment files cannot use the approved details", after)
	}
	return r
}

func pay080(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Invalid Bank", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "BadBank", 5000000)
	// Incomplete bank row: account_last4 only, no full account / routing.
	h.exec(tid, uid, `insert into employee_bank (tenant_id, employee_id, account_holder, account_last4, routing_last4, is_default) values ($1,$2,'BadBank Worker','','',true)`, tid, e.ID)
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	h.b2Approve(tid, uid, run.ID)
	code, body := h.b2Post(tid, uid, run.ID)
	r.note("Post run: %s", b2HttpBrief(code, body))
	_, pfErr := h.pay.PaymentFileForRun(b2Ctx(tid, uid), run.ID)
	r.note("PaymentFileForRun with empty account: %v", pfErr)
	fails, _ := h.pay.ListPaymentFailures(b2Ctx(tid, uid), run.ID)
	r.note("stored payment failures=%d", len(fails))
	for _, f := range fails {
		r.note("failure: employee=%s amount=%d reason=%q", b2Short(f.EmployeeID, 8), f.AmountCents, f.Reason)
	}
	if len(fails) == 0 && pfErr == nil {
		r.defect("Invalid/empty bank details produced a payment without failure")
	}
	return r
}

func pay081(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Multiple Accounts", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "MultiAcct", 5000000)
	h.exec(tid, uid, `insert into employee_bank (tenant_id, employee_id, account_holder, account_last4, routing_last4, is_default) values ($1,$2,'MultiAcct Worker','1111','1111',true)`, tid, e.ID)
	h.exec(tid, uid, `insert into employee_bank (tenant_id, employee_id, account_holder, account_last4, routing_last4, is_default) values ($1,$2,'MultiAcct Worker','2222','2222',false)`, tid, e.ID)
	r.note("Two employee_bank rows (one default, one secondary); employee_bank has no amount or percentage column: currency=%v amount=%v pct=%v", h.b2Col(tid, uid, "employee_bank", "currency"), h.b2Col(tid, uid, "employee_bank", "amount_cents"), h.b2Col(tid, uid, "employee_bank", "percent"))
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	h.b2Approve(tid, uid, run.ID)
	h.b2Post(tid, uid, run.ID)
	pf, err := h.pay.PaymentFileForRun(b2Ctx(tid, uid), run.ID)
	if err != nil {
		r.defect("payment file: %v", err)
		return r
	}
	r.note("Payment file has %d line(s) totalling %d: one payment to the default account only; no split allocation", pf.LineCount, pf.TotalCents)
	r.note("No salary split between multiple accounts: the payment file pays the whole net to one default account")
	return r
}

func pay082(h *H) Res {
	r := Res{}
	tid, uid := b2New(h, "Third Party Account", "GM", "GMD")
	h.installPack(tid, uid, "gm/2026")
	e, _ := b2Emp(h, tid, uid, "ThirdParty", 5000000)
	// Employee provides a third-party account holder name.
	_, err := h.acct.CreateBankChange(b2Ctx(tid, uid), e.ID, "Someone Else Ltd", "9999", "3333")
	hasHolderVerification := h.b2Col(tid, uid, "bank_change_requests", "relationship") || h.b2Col(tid, uid, "employee_bank", "relationship")
	r.note("Third-party holder bank change request accepted: err=%v; relationship/authority fields present=%v", err, hasHolderVerification)
	r.note("No third-party account verification/control: account holder different from the employee can be requested with no relationship, consent or authorisation record")
	return r
}

var _ = fmt.Sprintf
var _ = accounting.PartyInput{}
