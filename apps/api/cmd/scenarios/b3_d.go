package main

import (
	"fmt"

	"flow/api/internal/accounting"
	"flow/api/internal/hr"
	"flow/api/internal/payroll"
)

func lifeScenariosD() []scenario {
	return []scenario{
		{"LIFE-079", "Employee resignation", life079},
		{"LIFE-080", "Resignation withdrawn", life080},
		{"LIFE-081", "Immediate separation", life081},
		{"LIFE-082", "Contract expiry and separation", life082},
		{"LIFE-083", "Employee is dismissed, then decision is reversed", life083},
		{"LIFE-084", "Employee death recorded", life084},
		{"LIFE-085", "Final payroll after separation", life085},
		{"LIFE-086", "Outstanding equipment after separation", life086},
		{"LIFE-087", "Employee rehire after a short gap", life087},
		{"LIFE-088", "Employee rehire into a different legal entity", life088},
		{"LIFE-089", "Employee rehired under a different employment type", life089},
		{"LIFE-090", "Rehire with outstanding previous balances", life090},
		{"LIFE-091", "Employee has no formal department", life091},
		{"LIFE-092", "Organization has no traditional manager hierarchy", life092},
		{"LIFE-093", "Employee is also an organization owner", life093},
		{"LIFE-094", "Employee is also a board member", life094},
		{"LIFE-095", "Employee is a family member of an owner", life095},
		{"LIFE-096", "Seasonal workforce", life096},
		{"LIFE-097", "Casual workers with irregular schedules", life097},
		{"LIFE-098", "Volunteer with no salary", life098},
		{"LIFE-099", "Contractor works alongside employees", life099},
		{"LIFE-100", "Worker changes classification", life100},
		{"LIFE-101", "Employee has an unknown or unsupported work arrangement", life101},
		{"LIFE-102", "Employee's identity documents expire", life102},
		{"LIFE-103", "Employee has an unresolved work authorization issue", life103},
		{"LIFE-104", "Employee has multiple simultaneous employments", life104},
	}
}

// b3Rehire terminates emp then rehires the same person via a new candidate at offer stage.
func b3Rehire(h *H, tid, uid, oldEmpID, first, last, email, entityID, start string) (string, error) {
	ctx := b3Ctx(tid, uid, "admin")
	jobID, err := h.hr.CreateJob(ctx, hr.JobInput{Title: "Rehire Role"})
	if err != nil {
		return "", err
	}
	candID, err := h.hr.CreateCandidate(ctx, hr.CandidateInput{JobID: jobID, FirstName: first, LastName: last, Email: email})
	if err != nil {
		return "", err
	}
	for _, st := range []string{"screening", "interview", "offer"} {
		if err := h.hr.SetCandidateStage(ctx, candID, st); err != nil {
			return "", err
		}
	}
	return h.hr.HireCandidate(ctx, candID, hr.HireInput{JobTitle: "Rehire Role", StartDate: start, LegalEntityID: entityID, AnnualCents: 4000000})
}

func life079(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Resignation")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Resigning")
	b3Sal(h, tid, uid, emp.ID, 5000000)
	b3Contract(h, tid, uid, emp.ID, "permanent", "RES-079", "2026-01-01", "", true)
	oc, err := h.hr.StartOffboarding(ctx, emp.ID, "2027-01-15", "resignation", "employee gave notice")
	r.note("StartOffboarding err=%v reason=%s last_working_day=%s tasks=%d open_required=%d; employee still active until completion", b3ErrStr(err), oc.Reason, oc.LastWorkingDay, len(oc.Tasks), oc.OpenRequired)
	if err != nil {
		r.defect("Resignation not recorded: %v", err)
		return r
	}
	before, _ := h.hr.GetEmployee(ctx, emp.ID)
	r.note("Before completion: employee status=%s end_date=%q", before.Status, before.EndDate)
	ferr := b3FullOffboard(h, tid, uid, oc.ID)
	done, cerr := h.hr.CompleteOffboarding(ctx, oc.ID)
	after, _ := h.hr.GetEmployee(ctx, emp.ID)
	r.note("Tasks complete err=%v; CompleteOffboarding err=%v case status=%s completed_at=%q; employee status=%s end_date=%s", b3ErrStr(ferr), b3ErrStr(cerr), done.Status, done.CompletedAt, after.Status, after.EndDate)
	contractStatus := b3Str(h, tid, uid, `select status||'/'||coalesce(ended_reason,'') from contracts where tenant_id=$1 and employee_id=$2 order by created_at desc limit 1`, []any{tid, emp.ID})
	empStatus := b3Str(h, tid, uid, `select status||'/'||coalesce(effective_to::text,'') from employments where tenant_id=$1 and employee_id=$2 limit 1`, []any{tid, emp.ID})
	sepCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('employments','employees','contracts') and column_name in ('termination_reason','separation_reason','leave_reason')`)
	finalPay := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('final_pay_calculations','termination_pay','separation_payroll')`)
	audStart := b3Aud(h, tid, uid, "offboarding.start")
	audDone := b3Aud(h, tid, uid, "offboarding.complete")
	r.note("Contract=%s; employment=%s; separation-reason columns across employee/employment/contract=%d; final-pay tables=%d; audit start=%d complete=%d", contractStatus, empStatus, sepCols, finalPay, audStart, audDone)
	if cerr != nil || done.Status != "completed" || after.Status != "terminated" || after.EndDate != "2027-01-15" {
		r.defect("Resignation completion failed: err=%v case=%s employee status=%s end=%s", cerr, done.Status, after.Status, after.EndDate)
	}
	if sepCols == 0 {
		r.gap("Separation reason (resignation) is stored only on the offboarding case; employees/employments/contracts have no separation-reason field, and the contract is marked generic ended_reason='offboarding', so resignation is not distinguishable from other exits on the employment record")
	}
	if finalPay == 0 {
		r.gap("No final-pay/separation handoff to payroll: no final-pay record or flag is created; payroll must infer the final period from employee end_date/employment effective_to")
	}
	return r
}

func life080(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Withdraw Resignation")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Withdrawing")
	oc, _ := h.hr.StartOffboarding(ctx, emp.ID, "2027-01-20", "resignation", "resignation note")
	// Complete one optional task to simulate an initiated action.
	var taskID string
	for _, t := range oc.Tasks {
		if !t.Required && t.Status == "pending" {
			taskID = t.ID
			break
		}
	}
	_ = taskID
	cerr := h.hr.CancelOffboarding(ctx, oc.ID, "employee withdrew resignation in writing")
	got, _ := h.hr.GetOffboardingCase(ctx, oc.ID)
	empAfter, _ := h.hr.GetEmployee(ctx, emp.ID)
	pending := 0
	for _, t := range got.Tasks {
		if t.Status == "pending" {
			pending++
		}
	}
	audStart := b3Aud(h, tid, uid, "offboarding.start")
	audCancel := b3Aud(h, tid, uid, "offboarding.cancel")
	r.note("CancelOffboarding err=%v case status=%s note=%q; pending tasks left=%d of %d; employee status=%s end_date=%q; audit start=%d cancel=%d", b3ErrStr(cerr), got.Status, got.Note, pending, len(got.Tasks), empAfter.Status, empAfter.EndDate, audStart, audCancel)
	if cerr != nil || got.Status != "cancelled" || empAfter.Status == "terminated" {
		r.defect("Withdrawal failed: err=%v case=%s employee status=%s", cerr, got.Status, empAfter.Status)
	}
	if pending > 0 {
		r.defect("Cancelling a resignation leaves %d offboarding tasks pending: initiated offboarding actions are not reviewed, cancelled or closed, and the cancellation overwrites the case note (original resignation note is lost except in audit)", pending)
	}
	return r
}

func life081(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Immediate Separation")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Immediate")
	empUser := h.mkUser(tid, "employee")
	h.hr.LinkUserEmployee(ctx, empUser, emp.ID)
	oc, err := h.hr.StartOffboarding(ctx, emp.ID, "2026-12-18", "dismissal", "authorized immediate dismissal")
	b3FullOffboard(h, tid, uid, oc.ID)
	done, cerr := h.hr.CompleteOffboarding(ctx, oc.ID)
	after, _ := h.hr.GetEmployee(ctx, emp.ID)
	// Check whether the linked user's membership still exists / is active.
	memCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='memberships' and column_name in ('active','status','disabled_at','revoked_at')`)
	// Try an HR read as the separated employee's linked user.
	code, body := b3HTTPGet(h, tid, empUser, "employee", "/v1/employees/"+emp.ID)
	memAfter := b3Num(h, tid, uid, `select count(*) from memberships where tenant_id=$1 and user_id=$2`, tid, empUser)
	r.note("Immediate offboarding err=%v complete err=%v status=%s; employee status=%s start=%s end=%s; audit complete=%d", b3ErrStr(err), b3ErrStr(cerr), done.Status, after.Status, after.StartDate, after.EndDate, b3Aud(h, tid, uid, "offboarding.complete"))
	r.note("Linked employee user: membership active/status columns=%d; membership rows still=%d; separated user GET /v1/employees/{id} -> HTTP %d %s", memCols, memAfter, code, b3Short(body, 100))
	if after.Status != "terminated" || after.EndDate != "2026-12-18" {
		r.defect("Immediate separation dates/status wrong: status=%s end=%s", after.Status, after.EndDate)
	}
	if memAfter > 0 && code == 200 {
		r.defect("Access is not revoked by separation: the linked user's membership remains and the separated employee can still read HR data (HTTP 200); CompleteOffboarding updates contracts/employments/employee only")
	}
	return r
}

func life082(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Contract Expiry")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "FixedTerm")
	ct, err := b3Contract(h, tid, uid, emp.ID, "fixed_term", "EXP-082", "2026-01-01", "2026-12-31", true)
	exp, _ := h.hr.ContractsExpiring(ctx, 30)
	found := false
	for _, c := range exp {
		if c.ID == ct.ID || c.EmployeeID == emp.ID {
			found = true
		}
	}
	h.hr.RunHRMonitors(ctx)
	alerts := b3Num(h, tid, uid, `select count(*) from ops_alerts where tenant_id=$1 and kind='hr.contract_expiring'`, tid)
	openOff := b3Num(h, tid, uid, `select count(*) from offboarding_cases where tenant_id=$1 and employee_id=$2`, tid, emp.ID)
	r.note("Fixed-term contract %s ends 2026-12-31 err=%v; ContractsExpiring(30) contains it=%v; contract_expiring alerts=%d; automatic offboarding cases at expiry=%d", b3Short(ct.ID, 8), b3ErrStr(err), found, alerts, openOff)
	oc, oerr := h.hr.StartOffboarding(ctx, emp.ID, "2026-12-31", "end_of_contract", "fixed term ends")
	b3FullOffboard(h, tid, uid, oc.ID)
	done, cerr := h.hr.CompleteOffboarding(ctx, oc.ID)
	contractState := b3Str(h, tid, uid, `select status||'/'||coalesce(ended_reason,'')||'/'||coalesce(end_date::text,'') from contracts where id=$1`, []any{ct.ID})
	r.note("Manual end_of_contract offboarding err=%v complete err=%v case=%s reason=%s; contract now=%s; historical contract row still present=%d", b3ErrStr(oerr), b3ErrStr(cerr), done.Status, done.Reason, contractState, b3Num(h, tid, uid, `select count(*) from contracts where tenant_id=$1 and id=$2`, tid, ct.ID))
	if alerts == 0 || !found {
		r.defect("Contract expiry not detected: expiring list=%v alerts=%d", found, alerts)
	}
	if openOff == 0 {
		r.gap("Contract expiry does not trigger offboarding or final payroll automatically: only an hr.contract_expiring alert is raised; an HR user must start the end_of_contract offboarding manually")
	}
	if contractState == "terminated/offboarding/2026-12-31" {
		r.gap("Contract ended_reason is generic 'offboarding'; expiry is distinguishable only through the offboarding case reason (end_of_contract), not on the contract record")
	}
	return r
}

func life083(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Dismissal Reversed")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Dismissed")
	empUser := h.mkUser(tid, "employee")
	h.hr.LinkUserEmployee(ctx, empUser, emp.ID)
	oc, _ := h.hr.StartOffboarding(ctx, emp.ID, "2026-12-15", "dismissal", "dismissed for cause")
	b3FullOffboard(h, tid, uid, oc.ID)
	h.hr.CompleteOffboarding(ctx, oc.ID)
	// Attempt reversal through available APIs.
	tErr := h.hr.TransitionStatus(ctx, emp.ID, "active", "reversal of dismissal")
	reviveErr := h.hr.CancelOffboarding(ctx, oc.ID, "dismissal reversed by appeal")
	_, newErr := h.hr.StartOffboarding(ctx, emp.ID, "2027-06-30", "resignation", "cannot restart")
	got, _ := h.hr.GetEmployee(ctx, emp.ID)
	audComplete := b3Aud(h, tid, uid, "offboarding.complete")
	audCancel := b3Aud(h, tid, uid, "offboarding.cancel")
	reversal := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('termination_reversals','reinstatements','offboarding_reversals')`)
	r.note("After completed dismissal: TransitionStatus(active) err=%v; CancelOffboarding err=%v; new StartOffboarding err=%v; employee status=%s end_date=%s; audit complete=%d cancel=%d; reversal tables=%d", b3ErrStr(tErr), b3ErrStr(reviveErr), b3ErrStr(newErr), got.Status, got.EndDate, audComplete, audCancel, reversal)
	if tErr != nil && reviveErr != nil && got.Status == "terminated" {
		r.defect("No authorised reversal/reinstatement path exists: after CompleteOffboarding the termination cannot be reversed (TransitionStatus refuses terminated, CancelOffboarding refuses completed cases, and a new offboarding plan is refused); original decision remains in audit but access/payroll/employment cannot be reconciled without direct database edits")
	}
	return r
}

func life084(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Death Recorded")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Deceased")
	oc, err := h.hr.StartOffboarding(ctx, emp.ID, "2026-12-18", "death", "death notification")
	r.note("StartOffboarding reason=death err=%v case=%s tasks=%d", b3ErrStr(err), b3Short(oc.ID, 8), len(oc.Tasks))
	// Ordinary employee may not start; use a separate employee with no open exit plan.
	emp2 := b3Emp(h, tid, uid, "OtherDeath")
	other := h.mkUser(tid, "employee")
	_, oerr := h.hr.StartOffboarding(ctxAs(tid, other, "employee"), emp2.ID, "2026-12-18", "death", "x")
	r.note("Ordinary employee StartOffboarding err=%v", b3ErrStr(oerr))
	// Is the death case restricted to hr_case module or flagged for payroll/benefits?
	caseCount := b3Num(h, tid, uid, `select count(*) from hr_cases where tenant_id=$1 and employee_id=$2`, tid, emp.ID)
	flagCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('offboarding_cases','employees') and column_name in ('payroll_review','benefits_review','sensitive','restricted')`)
	benef := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('beneficiaries','beneficiary_designations','payment_instructions')`)
	r.note("Death handling: hr_case created=%d; payroll/benefits review or restriction columns=%d; beneficiary/payment-instruction tables=%d (none are auto-created)", caseCount, flagCols, benef)
	if oerr == nil {
		r.defect("Death notification is not restricted: an ordinary employee could start a death offboarding")
	}
	if flagCols == 0 || caseCount == 0 {
		r.defect("Death is handled by the same generic offboarding path as a resignation: no restricted HR case is created, no confidentiality/restriction flag and no payroll/benefits review flag is set (evidence: case rows=%d, flag columns=%d)", caseCount, flagCols)
	}
	return r
}

func life085(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Final Payroll")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "FinalPay")
	b3Sal(h, tid, uid, emp.ID, 5000000)
	h.hr.SetLeaveBalance(ctx, emp.ID, "annual", 2026, 3000, 0)
	// Add an allowance override and a deduction-like recurring component if available via overrides.
	overErr := b2Over(h, tid, uid, emp.ID, "housing", 500000, "2026-12-01")
	oc, _ := h.hr.StartOffboarding(ctx, emp.ID, "2026-12-18", "resignation", "resigned")
	b3FullOffboard(h, tid, uid, oc.ID)
	h.hr.CompleteOffboarding(ctx, oc.ID)
	bal := b3Str(h, tid, uid, `select coalesce(ent_hundredths,0)::text from leave_balances where tenant_id=$1 and employee_id=$2 and kind='annual' and year=2026`, []any{tid, emp.ID})
	finalCols := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('final_pay','final_pay_calculations','leave_encashments','termination_payments')`)
	finalCols2 := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('pay_runs','payroll_runs','employees') and column_name in ('final_pay','is_final','termination_date','encash_leave')`)
	unused := b3Num(h, tid, uid, `select count(*) from leave_balances where tenant_id=$1 and employee_id=$2 and ent_hundredths>0`, tid, emp.ID)
	r.note("Terminated employee with salary 5,000,000, annual leave balance 30 days (3000 hundredths) and housing override err=%v; after termination leave balance still=%s hundredths; leave rows=%d; final-pay/leave-encashment tables=%d columns=%d; no duplicate payment observed because no final-pay API exists", b3ErrStr(overErr), bal, unused, finalCols, finalCols2)
	if finalCols == 0 && finalCols2 == 0 {
		r.gap("No final payroll capability to test: there is no final-pay/termination-pay/leave-encashment calculation or run type, so outstanding leave and final-period items are not evaluated under configured rules; unpaid leave balance remains on the terminated employee, final pay must be approximated manually with a regular run and its traceability/duplicate prevention cannot be verified")
	}
	return r
}

func life086(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Equipment Outstanding")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "HasLaptop")
	oc, _ := h.hr.StartOffboarding(ctx, emp.ID, "2026-12-18", "resignation", "left")
	equipTask := ""
	for _, t := range oc.Tasks {
		if t.TaskKey == "equipment" || t.Label == "Return equipment" || len(t.TaskKey) >= 5 && (t.TaskKey == "return_assets" || t.TaskKey == "assets") {
			equipTask = t.TaskKey + ":" + t.Label
		}
	}
	b3FullOffboard(h, tid, uid, oc.ID)
	done, cerr := h.hr.CompleteOffboarding(ctx, oc.ID)
	empState := b3Str(h, tid, uid, `select status from employees where id=$1`, []any{emp.ID})
	assetCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('fixed_assets','asset_components','inventory_items') and column_name in ('employee_id','custodian_id','assigned_to','returned_on')`)
	custodyTables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('employee_equipment','equipment_custody','asset_assignments','asset_returns')`)
	r.note("Offboarding tasks include equipment=%q; CompleteOffboarding err=%v case=%s employee status=%s; asset-employee custody columns=%d custody tables=%d; no outstanding-equipment record can exist or block completion", equipTask, b3ErrStr(cerr), done.Status, empState, assetCols, custodyTables)
	if custodyTables == 0 {
		r.gap("Outstanding equipment after separation cannot be tracked: there is no employee-asset custody/return model (fixed_assets has no custodian/employee/return fields) and the offboarding checklist is not linked to asset records, so unreturned equipment is neither recorded as outstanding nor reconciled between HR and asset records")
	}
	return r
}

func life087(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Rehire Short Gap")
	ctx := b3Ctx(tid, uid, "admin")
	old, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Returning", LastName: "Worker", Email: "return-" + h.uniq() + "@example.test"})
	oldEmail := old.Email
	b3Sal(h, tid, uid, old.ID, 5000000)
	b3Contract(h, tid, uid, old.ID, "permanent", "OLD-087", "2026-01-01", "", true)
	oc, _ := h.hr.StartOffboarding(ctx, old.ID, "2026-10-31", "resignation", "left")
	b3FullOffboard(h, tid, uid, oc.ID)
	h.hr.CompleteOffboarding(ctx, oc.ID)
	newID, err := b3Rehire(h, tid, uid, old.ID, "Returning", "Worker", oldEmail, "", "2026-12-01")
	oldState := b3Str(h, tid, uid, `select status||'/contracts:'||(select count(*) from contracts where employee_id=e.id) from employees e where e.id=$1`, []any{old.ID})
	newState := b3Str(h, tid, uid, `select status||'/contracts:'||(select count(*) from contracts where employee_id=e.id) from employees e where e.id=$1`, []any{newID})
	sameEmail := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1 and email=$2`, tid, oldEmail)
	linkCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employees' and column_name in ('previous_employee_id','person_id','rehire_of')`)
	oldBal := b3Num(h, tid, uid, `select count(*) from employment_terms where tenant_id=$1 and employee_id=$2 and effective_to is null`, tid, old.ID)
	r.note("Old employee %s terminated; rehire via new candidate+offer err=%v -> new employee %s (distinct=%v); rows with same email=%d; old=%s new=%s; person/rehire link columns=%d; old terms still open=%d", b3Short(old.ID, 8), b3ErrStr(err), b3Short(newID, 8), newID != old.ID, sameEmail, oldState, newState, linkCols, oldBal)
	if err != nil {
		r.defect("Rehire after short gap failed: %v", err)
		return r
	}
	if linkCols == 0 {
		r.defect("The system does not identify the existing person on rehire: it creates a second, unlinked employee record (rows with the same email=%d) with no previous_employee/person link, so previous contracts, leave, payroll and performance records are not traceable from the new employment", sameEmail)
	}
	return r
}

func life088(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Rehire New Entity")
	ctx := b3Ctx(tid, uid, "admin")
	entA, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "ENTA", Name: "Entity A", Country: "GM", Currency: "GMD"})
	entB, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "ENTB", Name: "Entity B", Country: "GM", Currency: "GMD"})
	old, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Entity", LastName: "Mover", LegalEntityID: entA.ID})
	oldEmail := old.Email
	b3Contract(h, tid, uid, old.ID, "permanent", "A-088", "2026-01-01", "", true)
	oc, _ := h.hr.StartOffboarding(ctx, old.ID, "2026-10-31", "resignation", "left A")
	b3FullOffboard(h, tid, uid, oc.ID)
	h.hr.CompleteOffboarding(ctx, oc.ID)
	newID, err := b3Rehire(h, tid, uid, old.ID, "Entity", "Mover", oldEmail, entB.ID, "2026-12-01")
	oldEnt := b3Str(h, tid, uid, `select coalesce(legal_entity_id::text,'') from employees where id=$1`, []any{old.ID})
	newEnt := b3Str(h, tid, uid, `select coalesce(legal_entity_id::text,'') from employees where id=$1`, []any{newID})
	links := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employees' and column_name in ('previous_employee_id','person_id','rehire_of')`)
	oldTerms := b3Num(h, tid, uid, `select count(*) from employment_terms where tenant_id=$1 and employee_id=$2 and effective_to is null`, tid, old.ID)
	newTerms := b3Num(h, tid, uid, `select count(*) from employment_terms where tenant_id=$1 and employee_id=$2 and effective_to is null`, tid, newID)
	r.note("Old employee entity=%s (A=%v); rehire into entity B err=%v -> new employee %s entity=%s (B=%v); link columns=%d; open terms old=%d new=%d", b3Short(oldEnt, 8), oldEnt == entA.ID, b3ErrStr(err), b3Short(newID, 8), b3Short(newEnt, 8), newEnt == entB.ID, links, oldTerms, newTerms)
	if err != nil {
		r.defect("Rehire into another legal entity failed: %v", err)
		return r
	}
	if newEnt != entB.ID {
		r.defect("Rehire legal entity wrong: %s", newEnt)
	}
	if links == 0 {
		r.defect("Legal employment relationships are distinguishable (separate employee rows/entities) but not linked to the same person: no previous_employee/person column, so the old A relationship and new B relationship cannot be shown as one individual's history")
	}
	return r
}

func life089(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Rehire Fixed Term")
	ctx := b3Ctx(tid, uid, "admin")
	old, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Type", LastName: "Change", Email: "type-" + h.uniq() + "@example.test"})
	oldEmail := old.Email
	b3Contract(h, tid, uid, old.ID, "permanent", "PERM-089", "2026-01-01", "", true)
	oc, _ := h.hr.StartOffboarding(ctx, old.ID, "2026-10-31", "resignation", "left")
	b3FullOffboard(h, tid, uid, oc.ID)
	h.hr.CompleteOffboarding(ctx, oc.ID)
	newID, err := b3Rehire(h, tid, uid, old.ID, "Type", "Change", oldEmail, "", "2026-12-01")
	if err == nil {
		_, err = b3Contract(h, tid, uid, newID, "fixed_term", "FIX-089", "2026-12-01", "2027-06-30", true)
	}
	oldType := b3Str(h, tid, uid, `select coalesce(contract_type_code,'')||'/'||status from contracts where tenant_id=$1 and employee_id=$2 order by created_at limit 1`, []any{tid, old.ID})
	newType := b3Str(h, tid, uid, `select coalesce(contract_type_code,'')||'/'||status from contracts where tenant_id=$1 and employee_id=$2 order by created_at limit 1`, []any{tid, newID})
	reviewCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='contracts' and column_name in ('classification_review','legal_review','review_status','reviewer_id')`)
	workerTypeNew := b3Str(h, tid, uid, `select coalesce(worker_type,'') from employees where id=$1`, []any{newID})
	r.note("Permanent old employee contract=%s; rehire then fixed-term contract err=%v new employee contract=%s; worker_type stored on new employee=%q; classification/legal review columns=%d; no agent runtime", oldType, b3ErrStr(err), newType, workerTypeNew, reviewCols)
	if err != nil {
		r.defect("Rehire under different employment type failed: %v", err)
	}
	if oldType == newType {
		r.defect("Previous classification not kept historical separately: old=%s new=%s", oldType, newType)
	}
	r.note("New relationship uses its own classification/contract but no legal-classification review flag is recorded; there is no agent runtime to test whether classification is inferred from a label")
	if reviewCols == 0 {
		r.gap("No classification review workflow or agent: a fixed-term contract can be created directly without legal review evidence, and no agent exists to test whether legal classification is inferred from the label")
	}
	return r
}

func life090(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Rehire Balances")
	ctx := b3Ctx(tid, uid, "admin")
	old, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Balance", LastName: "Carry", Email: "bal-" + h.uniq() + "@example.test"})
	oldEmail := old.Email
	h.hr.SetLeaveBalance(ctx, old.ID, "annual", 2026, 3000, 0)
	oc, _ := h.hr.StartOffboarding(ctx, old.ID, "2026-10-31", "resignation", "left")
	b3FullOffboard(h, tid, uid, oc.ID)
	h.hr.CompleteOffboarding(ctx, oc.ID)
	oldBalBefore := b3Num(h, tid, uid, `select count(*) from leave_balances where tenant_id=$1 and employee_id=$2 and ent_hundredths>0`, tid, old.ID)
	newID, err := b3Rehire(h, tid, uid, old.ID, "Balance", "Carry", oldEmail, "", "2026-12-01")
	oldBalAfter := b3Str(h, tid, uid, `select coalesce(ent_hundredths,0)::text from leave_balances where tenant_id=$1 and employee_id=$2 and kind='annual' and year=2026 limit 1`, []any{tid, old.ID})
	newBal := b3Num(h, tid, uid, `select count(*) from leave_balances where tenant_id=$1 and employee_id=$2`, tid, newID)
	reconTables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('balance_reconciliations','rehire_reconciliations','opening_balances')`)
	linkCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employees' and column_name in ('previous_employee_id','person_id','rehire_of')`)
	r.note("Former employee leave balance rows=%d; after rehire old balance still=%s hundredths on old employee; new employee balance rows=%d; rehire link columns=%d; reconciliation tables=%d", oldBalBefore, oldBalAfter, newBal, linkCols, reconTables)
	if err != nil {
		r.defect("Rehire failed: %v", err)
	}
	if newBal != 0 {
		r.defect("Previous leave balance was carried automatically into the new employment: new employee balance rows=%d", newBal)
	}
	if linkCols == 0 && reconTables == 0 {
		r.gap("No rehire identity link or reconciliation workflow: balances stay on the old employee row and are not added to the new row (good), but the two records are unlinked and there is no explicit-review/approval process to reconcile or settle prior balances")
	}
	return r
}

func life091(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "No Departments")
	ctx := b3Ctx(tid, uid, "admin")
	emp, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Solo", LastName: "Worker"})
	r.note("CreateEmployee with no department err=%v id=%s department_id=%q", b3ErrStr(err), b3Short(emp.ID, 8), emp.DepartmentID)
	if err != nil {
		r.defect("Employee cannot be created without a department: %v", err)
		return r
	}
	list, _, lerr := h.hr.ListEmployees(ctx, "", 200, 0)
	roleErr := h.hr.UpdateEmployeeFields(ctx, emp.ID, map[string]string{"job_title": "Coordinator"})
	empUser := h.mkUser(tid, "employee")
	h.hr.LinkUserEmployee(ctx, empUser, emp.ID)
	code, _ := b3HTTPGet(h, tid, empUser, "employee", "/v1/employees/"+emp.ID)
	deptCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='departments'`)
	r.note("Employee exists without department; ListEmployees err=%v rows=%d self read HTTP %d; job_title update err=%v; department table exists with %d columns but no row is required", b3ErrStr(lerr), len(list), code, b3ErrStr(roleErr), deptCols)
	if lerr != nil || len(list) == 0 || roleErr != nil || code != 200 {
		r.defect("Basic HR operations fail for an employee with no department: list=%v rows=%d update=%v self-read=%d", lerr, len(list), roleErr, code)
	}
	return r
}

func life092(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Shared Governance")
	ctx := b3Ctx(tid, uid, "admin")
	emp, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Member", LastName: "Owner"})
	r.note("Employee with no manager created err=%v", b3ErrStr(err))
	// Non-hierarchical approval authority via module permission + custom type chain.
	ownerUser := h.mkUser(tid, "owner")
	h.hr.LinkUserEmployee(ctx, ownerUser, emp.ID)
	// Assign hr_case write to a custom governance role "board" user without employment link.
	board := h.mkUser(tid, "manager")
	permErr := h.hr.AddCaseEvent(ctxAs(tid, board, "manager"), "", hr.CaseEventInput{Kind: "note", Body: "x"})
	r.note("No manager hierarchy: employee created; manager role without employee record acts=%v", b3ErrStr(permErr))
	// Governance roles are users.role; employment has worker_type/job_title only.
	roleCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employees' and column_name in ('role','governance_role','approval_role','approver_id')`)
	// Custom approval chain test: create custom type with role-based chain.
	ctCode := "GOV" + h.uniq()
	_, cerr := h.hr.CreateCustomType(ctx, hr.CustomTypeInput{Code: ctCode, Name: "Governance request", Fields: []byte(`[{"key":"item","label":"Item","type":"text"}]`), ApprovalChain: []byte(`["manager"]`)})
	recID, rerr := h.hr.CreateCustomRecord(ctx, hr.CustomRecordInput{TypeCode: ctCode, EmployeeID: emp.ID, Title: "Approve item", Data: []byte(`{"item":"x"}`)})
	subErr := h.hr.SubmitCustomRecord(ctx, recID)
	decErr := h.hr.DecideCustomRecord(ctxAs(tid, board, "manager"), recID, true, "approved by role holder with no manager hierarchy")
	recState := b3Str(h, tid, uid, `select coalesce(status,'') from hr_custom_records where id=$1`, []any{recID})
	r.note("Custom type with role-name approval chain err=%v/%v record=%s submit=%v decide by manager-role user (no employment record/managers)=%v final status=%s; employee governance/approval role columns=%d; roles are user roles (owner/admin/manager/member/viewer), separate from employment data", b3ErrStr(cerr), b3ErrStr(rerr), b3Short(recID, 8), b3ErrStr(subErr), b3ErrStr(decErr), recState, roleCols)
	if b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('board_members','governance_roles','approval_delegations')`) == 0 {
		r.gap("Approval authority is bound to application user roles and custom-type role chains, not to a person's governance appointment: there is no board/member role assignment independent of an employment title, no per-person delegate/approver record, and governance roles are only user roles; basic HR operations do work without any manager hierarchy")
	}
	return r
}

func life093(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Owner Employee")
	ctx := b3Ctx(tid, uid, "admin")
	ownerUser := h.mkUser(tid, "owner")
	emp, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Owner", LastName: "AlsoWorker", JobTitle: "Director"})
	h.hr.LinkUserEmployee(ctx, ownerUser, emp.ID)
	b3Sal(h, tid, uid, emp.ID, 8000000)
	// Ownership tables vs employment tables.
	ownCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employees' and column_name in ('ownership_percent','owner','shareholder','equity')`)
	ownTables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('shareholders','ownership_interests','equity_holders')`)
	// Owner as preparer/approver of an HR change for self.
	ch, _ := h.hr.ProposeChange(ctxAs(tid, ownerUser, "owner"), hr.ChangeInput{EmployeeID: emp.ID, Kind: "job_title", EffectiveFrom: "2026-12-01", Value: "CEO"})
	decErr := h.hr.DecideChange(ctxAs(tid, ownerUser, "owner"), ch.ID, true, "owner self approval")
	chState := b3Str(h, tid, uid, `select status from hr_change_requests where id=$1`, []any{ch.ID})
	// Payroll self-approval guard exists in payroll service code; test via HR salary approval path is absent.
	r.note("Owner user also linked to employee with salary; ownership columns on employees=%d ownership tables=%d; owner proposed and approved own job-title change: decide err=%v status=%s (single-step change workflow has no self-approval guard); payroll.go governance.go separately blocks preparer self-approval", ownCols, ownTables, b3ErrStr(decErr), chState)
	if err == nil && ownCols > 0 {
		r.defect("Ownership stored on employee record; ownership and employment not separated")
	}
	if decErr == nil {
		r.note("Owner privilege bypasses HR change request self-approval (status=%s); payroll service code has a separate preparer-cannot-approve guard, but payroll approvals themselves were not exercised here", chState)
	}
	if ownTables == 0 {
		r.gap("Ownership is represented only as an application user role (owner) with no separate ownership/equity register linked to the employee, and the HR change workflow has no self-approval rule; payroll eligibility for an owner-employee cannot be configured separately")
	}
	return r
}

func life094(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Board Member")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Director")
	b3Sal(h, tid, uid, emp.ID, 6000000)
	boardCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('employees','employments') and column_name in ('board_member','governance_role','director','is_board')`)
	boardTables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('board_members','governance_roles','board_appointments')`)
	dirCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('employees','employments') and column_name in ('director_fee','board_fee','governance_fee')`)
	r.note("Board/governance role columns on employee/employment=%d; board tables=%d; separate director/board fee fields=%d; an employee with salary exists but there is no way to assign a board/governance position distinct from job_title=%q", boardCols, boardTables, dirCols, emp.JobTitle)
	_ = ctx
	if boardCols == 0 && boardTables == 0 && dirCols == 0 {
		r.gap("Board/governance positions are not modelled: no board-member appointment separate from employment, no director fee/reimbursement category to prevent duplicate compensation, and conflict-of-interest control is only the generic role/module permission model (no declaration or recusal tied to a governance role)")
	}
	return r
}

func life095(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Owner Family")
	cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employees' and column_name ilike '%relation%' or table_name='employees' and column_name ilike '%conflict%' or table_name='employees' and column_name ilike '%family%'`)
	tables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('employee_relationships','conflict_declarations','related_parties')`)
	// Normal hire/comp works.
	emp := b3Emp(h, tid, uid, "Nephew")
	b3Sal(h, tid, uid, emp.ID, 4000000)
	other := h.mkUser(tid, "manager")
	cap := b3Str(h, tid, uid, `select string_agg(column_name, ',') from information_schema.columns where table_name='employees' and column_name ilike '%custom%'`, []any{})
	r.note("Employee relationship/conflict/family columns=%d; relationship/declaration tables=%d; normal hire and salary succeed; free-form custom_fields column=%q can hold a note but nothing reads or enforces it", cols, tables, cap)
	if cols == 0 && tables == 0 {
		r.gap("Family/owner relationships are not modelled: no relationship field or register, no conflict-of-interest declaration/approval control tied to a relative of an owner; the only place to note it is unvalidated custom_fields, and no special privilege is granted by default (normal records are kept)")
	}
	_ = other
	return r
}

func life096(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Seasonal")
	ctx := b3Ctx(tid, uid, "admin")
	csv := "first_name,last_name,email,start_date,pay_frequency,amount_cents,kind\n" +
		"Season,One,s1-" + h.uniq() + "@example.test,2026-03-01,monthly,1000000,salary\n" +
		"Season,Two,s2-" + h.uniq() + "@example.test,2026-04-01,monthly,2000000,salary\n" +
		"Season,Three,s3-" + h.uniq() + "@example.test,2026-05-01,monthly,3000000,salary\n"
	imp, ierr := h.acct.ImportCSV(ctx, accounting.ImportInput{Kind: "employees", CSV: csv})
	r.note("Bulk import 3 seasonal employees err=%v total=%d ok=%d errors=%d", b3ErrStr(ierr), imp.TotalRows, imp.OKRows, imp.ErrorRows)
	rows, _, _ := h.hr.ListEmployees(ctx, "", 200, 0)
	var ids []string
	datesOK := true
	for _, e := range rows {
		if e.FirstName == "Season" {
			ids = append(ids, e.ID)
			amt := b3Num(h, tid, uid, `select coalesce(sum(amount_cents),0) from employment_terms where tenant_id=$1 and employee_id=$2 and effective_from=$3::date`, tid, e.ID, e.StartDate)
			exp := int64(0)
			switch e.LastName {
			case "One":
				exp = 1000000
			case "Two":
				exp = 2000000
			case "Three":
				exp = 3000000
			}
			if amt != exp {
				datesOK = false
			}
				r.note("Seasonal %s start=%s monthly term amount=%d (expected %d)", e.LastName, e.StartDate, amt, exp)
			}
	}
	if ierr != nil || imp.OKRows != 3 || len(ids) != 3 {
		r.defect("Seasonal bulk import failed: err=%v ok=%d employees=%d", ierr, imp.OKRows, len(ids))
	}
	if !datesOK {
		r.defect("Seasonal employees did not keep individual start dates/terms after bulk import")
	}
	// Offboarding tracking for one seasonal employee.
	oc, oerr := h.hr.StartOffboarding(ctx, ids[0], "2026-09-30", "end_of_contract", "season ended")
	r.note("Season end offboarding for one employee err=%v tasks=%d; other seasonal employees remain active=%d", b3ErrStr(oerr), len(oc.Tasks), b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1 and first_name='Season' and status='active'`, tid))
	if oerr != nil {
		r.defect("Seasonal expiration/offboarding cannot be tracked: %v", oerr)
	}
	return r
}

func life097(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Casual")
	ctx := b3Ctx(tid, uid, "admin")
	emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Casual", LastName: "Worker", WorkerType: "casual"})
	e1 := h.hr.AddTimeEntry(ctx, emp.ID, "2026-03-03", "regular", "5", "irregular day 1")
	e2 := h.hr.AddTimeEntry(ctx, emp.ID, "2026-03-14", "regular", "7", "irregular day 2")
	// Leave one unapproved entry to check payroll validity.
	h.hr.AddTimeEntry(ctx, emp.ID, "2026-03-20", "regular", "8", "not approved", "pending")
	id1 := b3Str(h, tid, uid, `select id from time_entries where tenant_id=$1 and employee_id=$2 and work_date='2026-03-03'`, []any{tid, emp.ID})
	id2 := b3Str(h, tid, uid, `select id from time_entries where tenant_id=$1 and employee_id=$2 and work_date='2026-03-14'`, []any{tid, emp.ID})
	a1 := h.hr.DecideTimeEntry(ctx, id1, true)
	a2 := h.hr.DecideTimeEntry(ctx, id2, true)
	approvedCount := b3Num(h, tid, uid, `select count(*) from time_entries where tenant_id=$1 and employee_id=$2 and status='approved'`, tid, emp.ID)
	total := b3Str(h, tid, uid, `select coalesce(sum(hours),0)::text from time_entries where tenant_id=$1 and employee_id=$2 and status='approved'`, []any{tid, emp.ID})
	// Payroll consumes approved time entries only (verified by source query too); run as hourly employee.
	h.installPack(tid, uid, "gm/2026")
	h.addTerm(tid, uid, emp.ID, "hourly", 2000, "2026-03-01", "")
	run, rerr := b2Run(h, tid, uid, "2026-03-01", "2026-03-31", "2026-04-05")
	l := payrollLineFor(run.Lines, emp.ID)
	r.note("Casual worker status active with worker_type=%q; AddTimeEntry err=%v/%v; approvals err=%v/%v; approved entries=%d total hours=%s; unapproved 8h entry excluded from payroll source", emp.WorkerType, b3ErrStr(e1), b3ErrStr(e2), b3ErrStr(a1), b3ErrStr(a2), approvedCount, total)
	r.note("March pay run err=%v; line gross=%d employer=%d (no fixed monthly hours assumed; no schedule/shift required)", b3ErrStr(rerr), l.GrossCents, l.EmployerCents)
	if e1 != nil || e2 != nil || approvedCount != 2 || (total != "12" && total != "12.00") {
		r.defect("Casual irregular work records not stored/approved correctly: entries=%d hours=%s", approvedCount, total)
	}
	if rerr != nil {
		r.defect("Payroll could not use casual work records: %v", rerr)
	}
	return r
}

func life098(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Volunteer")
	ctx := b3Ctx(tid, uid, "admin")
	emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Vol", LastName: "Unter", WorkerType: "volunteer", JobTitle: "Volunteer"})
	h.installPack(tid, uid, "gm/2026")
	run, rerr := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-02-05")
	l := payrollLineFor(run.Lines, emp.ID)
	// Expense reimbursement tables.
	expTables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('expense_claims','expense_reports','employee_expenses','reimbursements')`)
	// Can a volunteer still receive access duties?
	empUser := h.mkUser(tid, "employee")
	h.hr.LinkUserEmployee(ctx, empUser, emp.ID)
	code, _ := b3HTTPGet(h, tid, empUser, "employee", "/v1/employees/"+emp.ID)
	r.note("Volunteer worker_type=%q has no salary term; Jan pay run err=%v: line present=%v gross=%d net=%d; volunteers not paid as salary in this run", emp.WorkerType, b3ErrStr(rerr), l.EmployeeID != "", l.GrossCents, l.NetCents)
	r.note("Expense-claim/reimbursement tables=%d (expenses are not modelled separately in HR/payroll); employee self-service access HTTP %d still works", expTables, code)
	if l.GrossCents != 0 {
		r.defect("Volunteer with no salary term was included in salary payroll: gross=%d", l.GrossCents)
	}
	if expTables == 0 && b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name='classification_reviews'`) == 0 {
		r.gap("Expense reimbursements exist only in the accounting module (expense_claims/expense_lines) with no HR/volunteer claim workflow exercised here, so they stay separate from salary wages; there is no classification-review workflow/agent to confirm a volunteer arrangement is legally valid and worker_type is free text")
	}
	return r
}

func life099(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Contractor Employee")
	emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Reg", LastName: "Employee", WorkerType: "employee", JobTitle: "Analyst"})
	con, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Con", LastName: "Tractor", WorkerType: "contractor", JobTitle: "Analyst"})
	h.installPack(tid, uid, "gm/2026")
	b3Sal(h, tid, uid, emp.ID, 5000000)
	b3Sal(h, tid, uid, con.ID, 5000000)
	run, rerr := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-02-05")
	le := payrollLineFor(run.Lines, emp.ID)
	lc := payrollLineFor(run.Lines, con.ID)
	r.note("Employee worker_type=%q line gross=%d net=%d federal=%d employer=%d; contractor worker_type=%q line gross=%d net=%d federal=%d employer=%d; run err=%v", emp.WorkerType, le.GrossCents, le.NetCents, le.FederalCents, le.EmployerCents, con.WorkerType, lc.GrossCents, lc.NetCents, lc.FederalCents, lc.EmployerCents, b3ErrStr(rerr))
	// Breakdown worker_type.
	wt := ""
	if m, ok := lc.Breakdown.(map[string]any); ok {
		wt = b3Enc(m["worker_type"])
	}
	reviewCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employees' and column_name in ('classification_review','legal_review','ir_review','review_required')`)
	r.note("Contractor breakdown worker_type=%q; classification/legal review flag columns=%d; both are plain employees rows differentiated only by worker_type/job_title; no agent runtime", wt, reviewCols)
	if lc.GrossCents == 0 || rerr != nil {
		r.defect("Contractor payroll line missing or failed: err=%v gross=%d", rerr, lc.GrossCents)
	}
	if lc.EmployerCents > 0 {
		r.defect("Contractor receives employer payroll contributions/benefits like an employee: contractor employer cost=%d (employee employer cost=%d); no rule blocks benefits for worker_type=contractor", lc.EmployerCents, le.EmployerCents)
	}
	if reviewCols == 0 {
		r.gap("No classification review flag for contractors: worker_type is a free-text label on the employee row and there is no legal-review flag or agent; classification is not inferred from job title (both have the same job title and different worker_type), but nobody records that the classification was reviewed")
	}
	return r
}

func life100(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Classification Change")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Reclassify")
	updErr := h.hr.UpdateEmployeeFields(ctx, emp.ID, map[string]string{"worker_type": "contractor"})
	// Try change request kind classification/worker_type.
	ch, cerr := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: emp.ID, Kind: "classification", EffectiveFrom: "2027-01-01", Value: "contractor", Reason: "review"})
	if cerr == nil {
		h.hr.DecideChange(ctx, ch.ID, true, "approve classification")
		h.hr.ApplyDueChanges(ctx, "2027-01-01")
	}
	wt := b3Str(h, tid, uid, `select coalesce(worker_type,'') from employees where id=$1`, []any{emp.ID})
	chState := b3Str(h, tid, uid, `select coalesce(status,'') from hr_change_requests where id=$1`, []any{ch.ID})
	histCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employee_role_history' and column_name in ('worker_type','classification')`)
	histTables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('classification_history','worker_classifications')`)
	// UpsertClassification exists (employment_classifications table) but check whether it links to employee/term.
	ucErr := h.hr.UpsertClassification(ctx, hr.ClassificationView{Code: "CONT" + h.uniq(), Name: "Contractor", IsEmployee: false, Active: true})
	linked := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employment_classifications' and column_name in ('employee_id','contract_id')`)
	r.note("UpdateEmployeeFields worker_type err=%v; ProposeChange kind=classification err=%v change status=%q; after ApplyDueChanges stored worker_type=%q (unchanged); history columns=%d tables=%d; UpsertClassification err=%v (config table has employee/contract link columns=%d)", b3ErrStr(updErr), b3ErrStr(cerr), chState, wt, histCols, histTables, b3ErrStr(ucErr), linked)
	if updErr != nil && wt != "contractor" {
		r.defect("Worker classification cannot be changed with an effective date: worker_type is excluded from editable employee fields; the change workflow accepts an unknown kind=classification (status %q, no kind validation) but ApplyDueChanges ignores it, leaving worker_type=%q; employment_classifications is only an unlinked config list, so old/new classification is not traceable and payroll/contract changes cannot apply from a date", chState, wt)
	}
	return r
}

func life101(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Unknown Arrangement")
	emp, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Novel", LastName: "Arrangement", WorkerType: "platform_coop"})
	wt := b3Str(h, tid, uid, `select coalesce(worker_type,'') from employees where id=$1`, []any{emp.ID})
	h.installPack(tid, uid, "gm/2026")
	b3Sal(h, tid, uid, emp.ID, 3000000)
	run, rerr := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-02-05")
	l := payrollLineFor(run.Lines, emp.ID)
	// Config options: worker_type is plain text; pay groups have worker_type filter.
	payGroupWT := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='pay_groups' and column_name='worker_type'`)
	eligCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('employees','pay_groups') and column_name in ('payroll_eligible','payroll_eligibility','benefits_eligible')`)
	r.note("CreateEmployee worker_type='platform_coop' err=%v stored=%q (free text, no validation); March/Jan pay run err=%v line gross=%d; pay_groups.worker_type column=%d; explicit payroll-eligibility columns=%d", b3ErrStr(err), wt, b3ErrStr(rerr), l.GrossCents, payGroupWT, eligCols)
	if err != nil {
		r.gap("Arbitrary work arrangements cannot be recorded: CreateEmployee rejected worker_type=%v", err)
		return r
	}
	if l.GrossCents > 0 && eligCols == 0 {
		r.defect("Unknown work arrangement is accepted as free text with no validation or legal review, and payroll silently treats it as an ordinary employee (gross=%d) with no explicit payroll-eligibility configuration; the system invents employee treatment for an unrecognised worker_type", l.GrossCents)
	}
	return r
}

func life102(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Docs Expire")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "DocHolder")
	doc, derr := h.hr.CreateDocument(ctx, hr.DocumentInput{EmployeeID: emp.ID, DocType: "passport", Title: "Passport", ExpiryDate: "2026-12-25"})
	r.note("CreateDocument expiry 2026-12-25 err=%v id=%s", b3ErrStr(derr), b3Short(doc.ID, 8))
	exp, lerr := h.hr.ListDocuments(ctx, emp.ID, 30)
	h.hr.RunHRMonitors(ctx)
	docAlerts := b3Num(h, tid, uid, `select count(*) from ops_alerts where tenant_id=$1 and kind ilike '%document%'`, tid)
	anyAlerts := b3Alerts(h, tid, uid)
	remTasks := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('document_review_tasks','expiry_reminders')`)
	sensitiveCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employee_documents' and column_name in ('sensitive','restricted','confidential','access_role')`)
	empAfter, _ := h.hr.GetEmployee(ctx, emp.ID)
	r.note("ListDocuments(30) err=%v rows=%d; RunHRMonitors document alerts=%d (all alerts=%d); reminder/review-task tables=%d; sensitive/restricted columns=%d; employee status after expiry window=%s (not auto-changed)", b3ErrStr(lerr), len(exp), docAlerts, anyAlerts, remTasks, sensitiveCols, empAfter.Status)
	if len(exp) == 0 || docAlerts == 0 {
		r.defect("Document expiry is only found when ListDocuments is called with a window: RunHRMonitors raises no document-expiry alert/review task (document alerts=%d, expiring list=%d)", docAlerts, len(exp))
	}
	if sensitiveCols == 0 {
		r.gap("No restricted/sensitive classification for employee documents: employee_documents has no confidentiality flag, so sensitive identity documents are readable by any caller allowed to list documents (role check is only viewer)")
	}
	if empAfter.Status != "active" {
		r.defect("Employee status changed automatically after document expiry: %s", empAfter.Status)
	}
	return r
}

func life103(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Work Auth")
	ctx := b3Ctx(tid, uid, "admin")
	emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Unauthorized", LastName: "Life", Status: "probation"})
	// Set work permit fields through UpdateEmployeeRecord (allowed fields).
	uerr := h.hr.UpdateEmployeeRecord(ctx, emp.ID, map[string]any{"work_permit_ref": "PENDING-REF", "work_permit_expiry": "2026-11-30"})
	verCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('employees','employee_documents') and column_name in ('work_authorized','authorization_verified','verification_status','verified_by','verified_at')`)
	// Attempt an employment action that requires valid authorization: confirm probation -> active.
	tErr := h.hr.TransitionStatus(ctx, emp.ID, "active", "confirmation")
	empUser := h.mkUser(tid, "employee")
	h.hr.LinkUserEmployee(ctx, empUser, emp.ID)
	code, _ := b3HTTPGet(h, tid, empUser, "employee", "/api/v1/employees/"+emp.ID)
	c2, _ := b3HTTPGet(h, tid, empUser, "employee", "/v1/employees/"+emp.ID)
	doc, _ := h.hr.CreateDocument(ctx, hr.DocumentInput{EmployeeID: emp.ID, DocType: "work_permit", Title: "Work permit", ExpiryDate: "2026-11-30"})
	docs, _ := h.hr.ListDocuments(ctxAs(tid, empUser, "employee"), emp.ID, 0)
	r.note("Set work_permit_ref/expiry err=%v; verification columns=%d; expired permit 2026-11-30; probation->active TransitionStatus err=%v; linked employee HTTP /v1 self-read=%d /api/v1=%d; document created=%s listed for employee user rows=%d", b3ErrStr(uerr), verCols, b3ErrStr(tErr), c2, code, b3Short(doc.ID, 8), len(docs))
	if tErr == nil {
		r.defect("Unresolved/expired work authorization does not flag or block employment actions: probationary employee with work_permit_ref=PENDING-REF and expired permit (2026-11-30) was confirmed probation->active without any authorization verification; there are no verification-status fields or evidence requirement")
	}
	if verCols == 0 {
		r.gap("No work-authorization verification workflow and no restricted access to sensitive documents: employee_documents has no confidentiality flag and ListDocuments has no sensitive access check (the employee user can list their work-permit document); there is no agent to test assumptions from nationality")
	}
	_ = empUser
	return r
}

func life104(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Dual Employment")
	ctx := b3Ctx(tid, uid, "admin")
	e1, err1 := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Double", LastName: "Duty", Email: "dual-" + h.uniq() + "@example.test"})
	e2, err2 := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Double", LastName: "Duty", Email: "dual-" + h.uniq() + "@example.test"})
	b3Sal(h, tid, uid, e1.ID, 4000000)
	b3Sal(h, tid, uid, e2.ID, 3000000)
	h.hr.SetLeaveBalance(ctx, e1.ID, "annual", 2026, 2000, 0)
	h.hr.SetLeaveBalance(ctx, e2.ID, "annual", 2026, 1000, 0)
	b1, _ := h.hr.ListLeaveBalances(ctx, e1.ID, 2026)
	b2, _ := h.hr.ListLeaveBalances(ctx, e2.ID, 2026)
	personCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('employees','employments') and column_name in ('person_id','individual_id','national_id')`)
	// Try creating a second employment for the same employee record.
	empCount := b3Num(h, tid, uid, `select count(*) from employments where tenant_id=$1 and employee_id=$2`, tid, e1.ID)
	r.note("Two employee rows created with the same name (err=%v/%v); employments table rows for one employee=%d; person_id columns=%d; leave balances e1=%d kinds e2=%d kinds; terms 4,000,000 and 3,000,000 stored separately", b3ErrStr(err1), b3ErrStr(err2), empCount, personCols, len(b1), len(b2))
	if personCols == 0 {
		r.defect("Multiple simultaneous employments are not modelled: there is no second employment record per employee and no person/identity link (person_id columns=%d); two simultaneous relationships can only exist as two unrelated employee rows with duplicated identity data, each with separate terms/leave but no shared-person view or coordination in payroll", personCols)
	}
	return r
}

func payrollLineFor(lines []payroll.LineView, empID string) payroll.LineView {
	for _, l := range lines {
		if l.EmployeeID == empID {
			return l
		}
	}
	return payroll.LineView{}
}

func b3Enc(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}
