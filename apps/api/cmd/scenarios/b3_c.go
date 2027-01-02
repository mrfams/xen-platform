package main

import (
	"fmt"

	"xeem/api/internal/hr"
)

func lifeScenariosC() []scenario {
	return []scenario{
		{"LIFE-059", "Performance review across multiple managers", life059},
		{"LIFE-060", "Employee disputes performance feedback", life060},
		{"LIFE-061", "Performance review remains incomplete", life061},
		{"LIFE-062", "Performance goals change mid-cycle", life062},
		{"LIFE-063", "Employee completes training", life063},
		{"LIFE-064", "Mandatory certification expires", life064},
		{"LIFE-065", "Employee transfers while training is in progress", life065},
		{"LIFE-066", "Employee equipment assignment", life066},
		{"LIFE-067", "Employee changes manager", life067},
		{"LIFE-068", "Employee has a matrix reporting structure", life068},
		{"LIFE-069", "Employee changes work location internationally", life069},
		{"LIFE-070", "Employee temporarily works from another country", life070},
		{"LIFE-071", "Formal grievance submission", life071},
		{"LIFE-072", "Grievance involving the employee's manager", life072},
		{"LIFE-073", "Disciplinary case with multiple stages", life073},
		{"LIFE-074", "Disciplinary case is withdrawn", life074},
		{"LIFE-075", "Employee appeals a decision", life075},
		{"LIFE-076", "Confidential HR case accessed by unauthorized staff", life076},
		{"LIFE-077", "HR agent summarizes a sensitive case", life077},
		{"LIFE-078", "HR case contains conflicting evidence", life078},
	}
}

func life059(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Review Two Managers")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Reviewee")
	m1 := b3Emp(h, tid, uid, "ManagerOne")
	m2 := b3Emp(h, tid, uid, "ManagerTwo")
	h.hr.UpdateEmployeeFields(ctx, emp.ID, map[string]string{"manager_id": m1.ID})
	cyc, _ := h.hr.CreatePerformanceCycle(ctx, hr.PerformanceCycleInput{Name: "2026", PeriodStart: "2026-01-01", PeriodEnd: "2026-06-30"})
	// First manager review for H1 in cycle.
	r1, e1 := h.hr.SetReviewForm(ctx, hr.ReviewInput{CycleID: cyc, EmployeeID: emp.ID, ReviewerID: m1.ID, ReviewerKind: "manager", Rating: 3, Summary: "H1 work"})
	// Change manager mid-year through change workflow.
	ch, cerr := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: emp.ID, Kind: "manager", EffectiveFrom: "2026-07-01", Value: m2.ID})
	h.hr.DecideChange(ctx, ch.ID, true, "manager change")
	h.hr.ApplyDueChanges(ctx, "2026-07-01")
	r2, e2 := h.hr.SetReviewForm(ctx, hr.ReviewInput{CycleID: cyc, EmployeeID: emp.ID, ReviewerID: m2.ID, ReviewerKind: "manager", Rating: 4, Summary: "H2 work"})
	empGot, _ := h.hr.GetEmployee(ctx, emp.ID)
	roleHist := b3Num(h, tid, uid, `select count(*) from employee_role_history where tenant_id=$1 and employee_id=$2 and field='manager_id'`, tid, emp.ID)
	revs, _ := h.hr.ListReviews(ctx, cyc, emp.ID)
	r.note("Cycle=%s; reviews created err=%v/%v rows=%d (reviewers m1/m2); manager change err=%v; employee.manager_id is m1=%v; role history rows=%d", b3Short(cyc, 8), b3ErrStr(e1), b3ErrStr(e2), len(revs), b3ErrStr(cerr), empGot.ManagerID == m1.ID, roleHist)
	r.note("Review IDs %s/%s keep their own reviewer_id, but no reporting-history lookup exists", b3Short(r1, 8), b3Short(r2, 8))
	if len(revs) < 2 {
		r.defect("Multiple manager reviews for the same cycle/employee not stored separately: rows=%d", len(revs))
	}
	if empGot.ManagerID == m1.ID {
		r.defect("Manager change approved through the change workflow updated only employments.manager_id: employees.manager_id still points to the previous manager and no employee_role_history row was written, so reporting history is not attributed correctly")
	}
	return r
}

func life060(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Dispute Review")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Disputing")
	cyc, _ := h.hr.CreatePerformanceCycle(ctx, hr.PerformanceCycleInput{Name: "2026", PeriodStart: "2026-01-01", PeriodEnd: "2026-06-30"})
	revID, err := h.hr.SetReviewForm(ctx, hr.ReviewInput{CycleID: cyc, EmployeeID: emp.ID, ReviewerKind: "manager", Rating: 3, Summary: "Original manager feedback"})
	r.note("Manager review %s err=%v", b3Short(revID, 8), b3ErrStr(err))
	disputeCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='performance_reviews' and (column_name ilike '%dispute%' or column_name ilike '%response%')`)
	// Employee self form is the only response path; link employee user.
	empUser := h.mkUser(tid, "employee")
	h.hr.LinkUserEmployee(ctx, empUser, emp.ID)
	selfID, serr := h.hr.SetReviewForm(ctxAs(tid, empUser, "employee"), hr.ReviewInput{CycleID: cyc, EmployeeID: emp.ID, ReviewerKind: "self", SelfSummary: "I disagree with the rating"})
	orig := b3Str(h, tid, uid, `select coalesce(summary,'') from performance_reviews where id=$1`, []any{revID})
	r.note("Dispute columns=%d; self response err=%v id=%s; original summary unchanged=%q", disputeCols, b3ErrStr(serr), b3Short(selfID, 8), orig)
	if disputeCols == 0 {
		r.gap("No formal performance dispute/response workflow: performance_reviews has no dispute or response fields; an employee can only write a separate self form when the cycle is open, and the original feedback stays untouched with no link to a dispute process")
	}
	return r
}

func life061(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Incomplete Review")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Incomplete")
	cyc, _ := h.hr.CreatePerformanceCycle(ctx, hr.PerformanceCycleInput{Name: "2026", PeriodStart: "2026-01-01", PeriodEnd: "2026-06-30"})
	// Manager form with no rating and no summary.
	revID, err := h.hr.SetReviewForm(ctx, hr.ReviewInput{CycleID: cyc, EmployeeID: emp.ID, ReviewerKind: "manager"})
	st := b3Str(h, tid, uid, `select status from performance_reviews where id=$1`, []any{revID})
	r.note("Empty manager review (no rating, no summary) err=%v stored status=%q", b3ErrStr(err), st)
	cerr := h.hr.ClosePerformanceCycle(ctx, cyc)
	cs := b3Str(h, tid, uid, `select status from performance_cycles where id=$1`, []any{cyc})
	revs, _ := h.hr.ListReviews(ctx, cyc, emp.ID)
	missing := 0
	for _, rv := range revs {
		if fmt.Sprint(rv["status"]) != "closed" {
			missing++
		}
	}
	r.note("ClosePerformanceCycle err=%v cycle=%s; reviews still not final=%d", b3ErrStr(cerr), cs, missing)
	if err == nil && st == "submitted" {
		r.defect("A review with no rating and no summary is marked submitted; there are no required sections/participants to identify and finalization does not check them")
	}
	if cerr == nil && missing > 0 {
		r.defect("Performance cycle was closed while a review remained non-final (status submitted); closing neither lists nor enforces outstanding participants/sections")
	}
	return r
}

func life062(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Goal Change")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "GoalOwner")
	cyc, _ := h.hr.CreatePerformanceCycle(ctx, hr.PerformanceCycleInput{Name: "2026", PeriodStart: "2026-01-01", PeriodEnd: "2026-12-31"})
	g1, err := h.hr.CreateGoalFull(ctx, hr.GoalInput{EmployeeID: emp.ID, Title: "Old goal", CycleID: cyc, Kind: "individual", DueOn: "2026-12-31"})
	r.note("Goal create err=%v id=%s", b3ErrStr(err), b3Short(g1, 8))
	// Available mutation is progress only.
	h.hr.UpdateGoalProgress(ctx, g1, 5000)
	cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employee_goals' and column_name in ('effective_from','effective_to','version','superseded_by','history')`)
	g2, _ := h.hr.CreateGoalFull(ctx, hr.GoalInput{EmployeeID: emp.ID, Title: "New goal", CycleID: cyc, Kind: "individual", DueOn: "2026-12-31"})
	goals, _ := h.hr.ListGoalsFull(ctx, emp.ID, "")
	r.note("Goal versioning columns=%d; after creating changed goal ('New goal' %s) both rows listed=%d; old goal title cannot be edited or versioned with effective dates; progress now 5000", cols, b3Short(g2, 8), len(goals))
	if cols == 0 {
		r.gap("Performance goals cannot be changed with effective dates or versions: employee_goals has no version/effective-date/history columns and no API to edit or supersede a goal (only progress updates), so old and new goals are just unrelated rows")
	}
	return r
}

func life063(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Training Complete")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Learner")
	course, err := h.hr.CreateCourse(ctx, "Safety Basics")
	enr := b3Str(h, tid, uid, `select id from course_enrolments where tenant_id=$1 and employee_id=$2`, []any{tid, emp.ID})
	// EnrolCourse returns no id; find enrolment.
	eerr := h.hr.EnrolCourse(ctx, course, emp.ID)
	enr = b3Str(h, tid, uid, `select id from course_enrolments where tenant_id=$1 and course_id=$2 and employee_id=$3`, []any{tid, course, emp.ID})
	cerr := h.hr.CompleteCourse(ctx, enr)
	cerr2 := h.hr.CompleteCourse(ctx, enr)
	rows := b3Num(h, tid, uid, `select count(*) from course_enrolments where tenant_id=$1 and course_id=$2 and employee_id=$3`, tid, course, emp.ID)
	evCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='course_enrolments' and column_name ilike '%evidence%'`)
	skills := b3Num(h, tid, uid, `select count(*) from employee_skills where tenant_id=$1 and employee_id=$2`, tid, emp.ID)
	r.note("CreateCourse err=%v EnrolCourse err=%v enrolments=%d; CompleteCourse err=%v; second CompleteCourse err=%v (no duplicate error or 'already complete'); evidence columns=%d; skills updated=%d", b3ErrStr(err), b3ErrStr(eerr), rows, b3ErrStr(cerr), b3ErrStr(cerr2), evCols, skills)
	if rows != 1 {
		r.defect("Training completion created duplicate enrolment rows: %d", rows)
	}
	if cerr2 == nil {
		r.defect("Completing the same training twice succeeds silently: CompleteCourse has no status guard, so duplicate completion requests are accepted without error")
	}
	if evCols == 0 {
		r.gap("Training completion evidence is not retained: course_enrolments has no evidence/document field, and completion does not update any required competencies/skills")
	}
	return r
}

func life064(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Cert Expiry")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Certified")
	serr := h.hr.UpsertSkill(ctx, hr.SkillInput{EmployeeID: emp.ID, Kind: "certification", Name: "First Aid", Issuer: "Red Cross", ExpiresOn: "2026-12-25", Verified: true})
	h.hr.RunHRMonitors(ctx)
	alerts := b3Num(h, tid, uid, `select count(*) from ops_alerts where tenant_id=$1 and kind='hr.skill_expiring'`, tid)
	exp, _ := h.hr.ExpiringSkills(ctx, 30)
	hist, _ := h.hr.ListSkills(ctx, emp.ID, "")
	r.note("Certification expiry 2026-12-25 err=%v; skill_expiring alerts=%d; ExpiringSkills(30) rows=%d; stored skill still listed=%d", b3ErrStr(serr), alerts, len(exp), len(hist))
	if serr != nil || alerts == 0 || len(exp) == 0 {
		r.defect("Certification expiry not detected: UpsertSkill err=%v alerts=%d expiring=%d", serr, alerts, len(exp))
	}
	restrictedCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employee_skills' and column_name in ('restricted_activity','blocked','suspended')`)
	r.note("Restricted-activity control columns=%d; alerts are tenant-wide ops_alerts rows, not manager-targeted notifications", restrictedCols)
	if restrictedCols == 0 {
		r.gap("No control over restricted activities when a certification expires and no manager-targeted notification: expiry is computed and an ops_alert is raised (tenant-wide), but nothing blocks work/assignment or notifies a specific manager")
	}
	return r
}

func life065(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Training Transfer")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Trainee")
	d1, _ := h.hr.CreateDepartment(ctx, "Dept 1", "D1", "")
	d2, _ := h.hr.CreateDepartment(ctx, "Dept 2", "D2", "")
	h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "P1", Title: "Trainee", DepartmentID: d1.ID})
	course, _ := h.hr.CreateCourse(ctx, "Onboarding 101")
	h.hr.EnrolCourse(ctx, course, emp.ID)
	enr := b3Str(h, tid, uid, `select id from course_enrolments where tenant_id=$1 and course_id=$2 and employee_id=$3`, []any{tid, course, emp.ID})
	h.hr.CompleteCourse(ctx, enr)
	// Transfer to Dept 2.
	h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: emp.ID, DepartmentID: d2.ID, EffectiveFrom: "2026-06-01"})
	ert := b3Str(h, tid, uid, `select status from course_enrolments where id=$1`, []any{enr})
	ownerCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='course_enrolments' and column_name in ('owner_id','responsible_manager_id','department_id')`)
	r.note("Enrolment completed before transfer; after AssignEmployee dept change enrolment status=%q; enrolment remains on employee (row count=%d); owner/responsibility columns=%d", ert, b3Num(h, tid, uid, `select count(*) from course_enrolments where tenant_id=$1 and employee_id=$2`, tid, emp.ID), ownerCols)
	if ert != "completed" {
		r.defect("Training completion history lost after department transfer: status=%q", ert)
	}
	if ownerCols == 0 {
		r.gap("No training responsibility/owner model: course_enrolments has no department or responsible-manager field, so a transfer cannot change training responsibility; history stays only with the employee")
	}
	return r
}

func life066(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Equipment")
	cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('fixed_assets','asset_components','inventory_items') and column_name in ('employee_id','custodian_id','assigned_to','issued_on','returned_on')`)
	tables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('employee_equipment','asset_assignments','equipment_custody')`)
	r.note("Employee/custodian columns across asset tables=%d; employee equipment/custody tables=%d; fixed_assets is finance-only (no employee link); no issuance/return API exists", cols, tables)
	if tables == 0 {
		r.gap("No employee equipment custody model: there is no assignment of organisation-owned assets to an employee, no change/return history and no active-assignment view; fixed_assets and inventory_items carry only financial/catalogue data")
	}
	return r
}

func life067(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Manager Change")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Report")
	m1 := b3Emp(h, tid, uid, "OldMgr")
	m2 := b3Emp(h, tid, uid, "NewMgr")
	h.hr.UpdateEmployeeFields(ctx, emp.ID, map[string]string{"manager_id": m1.ID})
	hist1 := b3Num(h, tid, uid, `select count(*) from employee_role_history where tenant_id=$1 and employee_id=$2 and field='manager_id'`, tid, emp.ID)
	ch, err := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: emp.ID, Kind: "manager", EffectiveFrom: "2027-01-01", Value: m2.ID})
	h.hr.DecideChange(ctx, ch.ID, true, "new manager")
	h.hr.ApplyDueChanges(ctx, "2027-01-01")
	got, _ := h.hr.GetEmployee(ctx, emp.ID)
	empMgr := b3Str(h, tid, uid, `select coalesce(manager_id::text,'') from employments where tenant_id=$1 and employee_id=$2 limit 1`, []any{tid, emp.ID})
	r.note("Direct UpdateEmployeeFields manager change wrote role history rows=%d; dated change workflow (2027-01-01) err=%v applied: employees.manager_id is m1=%v, employments.manager_id is m2=%v, total role history rows still=%d (no new row from the dated change)", hist1, b3ErrStr(err), got.ManagerID == m1.ID, empMgr == m2.ID, b3Num(h, tid, uid, `select count(*) from employee_role_history where tenant_id=$1 and employee_id=$2 and field='manager_id'`, tid, emp.ID))
	if empMgr == m2.ID && got.ManagerID != m2.ID {
		r.defect("Effective-dated manager change applies only to employments.manager_id; employees.manager_id and employee_role_history stay on the old manager, so the new manager does not receive responsibilities and historical responsibility is inconsistent")
	}
	if b3Num(h, tid, uid, `select count(*) from employee_role_history where tenant_id=$1 and employee_id=$2 and field='manager_id'`, tid, emp.ID) == hist1 {
		r.note("No role-history row was created by the change workflow (only UpdateEmployeeFields records manager history without a date)")
	}
	return r
}

func life068(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Matrix Reporting")
	cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where column_name in ('dotted_line_manager_id','project_supervisor_id','secondary_manager_id','approval_authority')`)
	tables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('employee_reporting','matrix_reporting')`)
	emp := b3Emp(h, tid, uid, "Matrix")
	m1 := b3Emp(h, tid, uid, "LineMgr")
	_ = h.hr.UpdateEmployeeFields(b3Ctx(tid, uid, "admin"), emp.ID, map[string]string{"manager_id": m1.ID})
	r.note("Secondary-supervisor/approval-authority columns=%d; matrix tables=%d; employee has one manager_id only", cols, tables)
	if cols == 0 || tables == 0 {
		r.gap("Matrix reporting is not modelled: employees/employments have a single manager_id and there is no secondary/project supervisor link or per-manager approval-authority model, so separate responsibilities and conflicting approvals cannot be configured")
	}
	return r
}

func life069(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Intl Location Change")
	ctx := b3Ctx(tid, uid, "admin")
	a, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "GMENT", Name: "GM Entity", Country: "GM", Currency: "GMD"})
	emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Relocate", LastName: "Person", LegalEntityID: a.ID})
	h.exec(tid, uid, `update employees set location='GM' where id=$1`, emp.ID)
	ch, cerr := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: emp.ID, Kind: "location", EffectiveFrom: "2027-03-01", Value: "GB", Reason: "relocation"})
	h.hr.DecideChange(ctx, ch.ID, true, "approved")
	h.hr.ApplyDueChanges(ctx, "2027-03-01")
	_, _ = h.hr.GetEmployee(ctx, emp.ID)
	empLoc := b3Str(h, tid, uid, `select coalesce(location,'') from employees where id=$1`, []any{emp.ID})
	emplLoc := b3Str(h, tid, uid, `select coalesce(location,'') from employments where tenant_id=$1 and employee_id=$2 limit 1`, []any{tid, emp.ID})
	flags := b3Num(h, tid, uid, `select count(*) from ops_alerts where tenant_id=$1 and (kind ilike '%relocat%' or kind ilike '%compliance%' or kind ilike '%jurisdiction%')`, tid)
	r.note("ProposeChange location err=%v; after ApplyDueChanges employment.location=%q but employees.location=%q; relocation/compliance alerts=%d; employee still linked to GM entity", b3ErrStr(cerr), emplLoc, empLoc, flags)
	if emplLoc == "GB" && empLoc != "GB" {
		r.defect("Location change updates only employments.location; employees.location remains GM and no employment/payroll/legal compliance review is triggered for an international relocation")
	}
	if b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name='relocation_reviews'`) == 0 {
		r.gap("No international relocation review workflow: country-specific configuration changes (tax/social security/immigration) are not identified and there is no flag for HR/payroll/legal review; the change is a plain text field update")
	}
	return r
}

func life070(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Temp Country Work")
	ctx := b3Ctx(tid, uid, "admin")
	_ = b3Emp(h, tid, uid, "TempAbroad")
	// Attributes have FromDate but no ToDate; SetAttribute known broken.
	toCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employee_attributes' and column_name in ('to_date','end_date')`)
	attrCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employee_attributes'`)
	flags := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('work_location_assignments','travel_assignments','temporary_assignments')`)
	r.note("employee_attributes columns=%d (to_date present=%d); temporary work location assignment tables=%d", attrCols, toCols, flags)
	_ = ctx
	if flags == 0 {
		r.gap("Temporary work from another country cannot be recorded: employee_attributes has from_date/to_date, but writing attributes fails with SQLSTATE 42804 (SetAttribute jsonb/text mismatch, as in batch 2), employees has one location text field, and there is no temporary work assignment model or compliance-review flag; an agent cannot evaluate it")
	}
	return r
}

func life071(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Grievance")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Grievant")
	other := h.mkUser(tid, "employee")
	_, oerr := h.hr.CreateCase(ctxAs(tid, other, "employee"), hr.CaseInput{Kind: "grievance", Title: "No permission", EmployeeID: emp.ID})
	caseID, err := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: "Unfair treatment", Detail: "details", EmployeeID: emp.ID})
	r.note("Ordinary employee CreateCase err=%v; admin CreateCase err=%v id=%s", b3ErrStr(oerr), b3ErrStr(err), b3Short(caseID, 8))
	_, lerr := h.hr.ListCases(ctxAs(tid, other, "employee"), "", "")
	r.note("Ordinary employee ListCases err=%v", b3ErrStr(lerr))
	evErr := h.hr.AddCaseEvent(ctx, caseID, hr.CaseEventInput{Kind: "note", Body: "reviewer assigned: HR Lead"})
	got, _ := h.hr.GetCase(ctx, caseID)
	logs, _ := h.hr.CaseAccessLog(ctx, caseID)
	audCreate := b3Aud(h, tid, uid, "hr.case.create")
	audEvent := b3Aud(h, tid, uid, "hr.case.event")
	assignCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='hr_cases' and column_name in ('assigned_to','reviewer_id','owner_id')`)
	r.note("AddCaseEvent err=%v; case kind=%v status=%v; access log rows=%d; audit create=%d event=%d; reviewer/assignee columns=%d", b3ErrStr(evErr), got["kind"], got["status"], len(logs), audCreate, audEvent, assignCols)
	if oerr == nil || lerr == nil {
		r.defect("Grievance access not restricted: ordinary employee could create/list HR cases without hr_case permission")
	}
	if assignCols == 0 {
		r.gap("No reviewer assignment on cases: hr_cases has no assigned/reviewer person field; an assignment can only be written as a free-text note, and there is no assignment tracking (the first event auto-moves open to in_progress and is audited as hr.case.event)")
	}
	if evErr == nil && audEvent == 0 {
		r.defect("Case status/event changes are not audited in audit_log: AddCaseEvent writes only hr_case_access_log, so assignments and status changes leave no audit_log row")
	}
	return r
}

func life072(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Grievance Manager")
	ctx := b3Ctx(tid, uid, "admin")
	mgrEmp := b3Emp(h, tid, uid, "LineManager")
	emp := b3Emp(h, tid, uid, "Complainant")
	h.hr.UpdateEmployeeFields(ctx, emp.ID, map[string]string{"manager_id": mgrEmp.ID})
	caseID, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: "Grievance against direct manager", Detail: "against manager", EmployeeID: mgrEmp.ID})
	// Give manager role hr_case read/write permission.
	h.exec(tid, uid, `insert into module_permissions (tenant_id, role, module, can_read, can_write) values ($1,'manager','hr_case',true,true) on conflict (tenant_id, role, module) do update set can_read=true, can_write=true`, tid)
	mgrUser := h.mkUser(tid, "manager")
	_, rerr := h.hr.GetCase(ctxAs(tid, mgrUser, "manager"), caseID)
	cerr := h.hr.CloseCase(ctxAs(tid, mgrUser, "manager"), caseID, "not_upheld", "manager closed own grievance")
	cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='hr_cases' and column_name in ('conflict_of_interest','recused','reviewer_id')`)
	r.note("Grievance recorded against manager employee; manager user with hr_case module permission GetCase err=%v; CloseCase own case err=%v; conflict/recusal columns=%d; no rule links case subject/manager to reviewer", b3ErrStr(rerr), b3ErrStr(cerr), cols)
	if rerr == nil || cerr == nil {
		r.defect("No conflict-of-interest check on grievances involving the manager: with hr_case permission the manager can read and close the case about themselves; there is no recusal or mandatory reassignment rule")
	}
	return r
}

func life073(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Disciplinary Stages")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Disciplined")
	caseID, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "disciplinary", Title: "Misconduct", EmployeeID: emp.ID})
	// Try decision then close without investigation or review stages.
	dErr := h.hr.AddCaseEvent(ctx, caseID, hr.CaseEventInput{Kind: "decision", Body: "dismiss immediately"})
	cErr := h.hr.CloseCase(ctx, caseID, "upheld", "final decision")
	got, _ := h.hr.GetCase(ctx, caseID)
	stages := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('case_stages','disciplinary_stages','hr_case_stages')`)
	r.note("Disciplinary case: decision event err=%v; close without investigation/review err=%v; final status=%v outcome=%v; stage tables=%d; events=%d", b3ErrStr(dErr), b3ErrStr(cErr), got["status"], got["outcome"], stages, len(getEvents(got)))
	if cErr == nil && stages == 0 {
		r.defect("Disciplinary stages/dependencies are not enforced: a case can go straight from open to closed (decision and closure with no investigation or review stage), and each stage has no assigned responsible person; the case can be finalized immediately")
	}
	return r
}

func getEvents(m map[string]any) []any {
	if m == nil {
		return nil
	}
	if ev, ok := m["events"].([]map[string]any); ok {
		out := make([]any, 0, len(ev))
		for _, e := range ev {
			out = append(out, e)
		}
		return out
	}
	if ev, ok := m["events"].([]any); ok {
		return ev
	}
	return nil
}

func life074(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Case Withdrawn")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Withdrawn")
	caseID, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "disciplinary", Title: "Case to withdraw", EmployeeID: emp.ID})
	_ = h.hr.AddCaseEvent(ctx, caseID, hr.CaseEventInput{Kind: "note", Body: "started"})
	cerr := h.hr.CloseCase(ctx, caseID, "withdrawn", "employee left / case withdrawn by HR")
	got, _ := h.hr.GetCase(ctx, caseID)
	evAfter := h.hr.AddCaseEvent(ctx, caseID, hr.CaseEventInput{Kind: "note", Body: "after withdraw"})
	aud := b3Aud(h, tid, uid, "hr.case.close")
	payEffects := b3Num(h, tid, uid, `select count(*) from pay_adjustments where tenant_id=$1`, tid)
	r.note("CloseCase withdrawn err=%v status=%v outcome=%v note=%q; later event err=%v; audit close=%d; payroll adjustments=%d", b3ErrStr(cerr), got["status"], got["outcome"], got["outcome_note"], b3ErrStr(evAfter), aud, payEffects)
	if cerr != nil || got["outcome"] != "withdrawn" {
		r.defect("Withdrawal not recorded: err=%v outcome=%v", cerr, got["outcome"])
	}
	if got["outcome"] != "completed" && payEffects != 0 {
		r.defect("Withdrawal triggered a payroll adjustment/deduction (%d rows)", payEffects)
	}
	return r
}

func life075(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Appeal Decision")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Appellant")
	caseID, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "disciplinary", Title: "Original decision", EmployeeID: emp.ID})
	h.hr.CloseCase(ctx, caseID, "upheld", "decision")
	appealErr := h.hr.AddCaseEvent(ctx, caseID, hr.CaseEventInput{Kind: "appeal", Body: "I appeal this decision"})
	linkCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='hr_cases' and column_name in ('parent_case_id','original_case_id','appeal_of','related_case_id')`)
	// Create a separate appeal kind case; no link field to original.
	appCase, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "appeal", Title: "Appeal", Detail: "appeals case " + caseID, EmployeeID: emp.ID})
	orig, _ := h.hr.GetCase(ctx, caseID)
	r.note("AddCaseEvent appeal on closed case err=%v; original status=%v outcome=%v; appeal case created=%s; structural link columns=%d", b3ErrStr(appealErr), orig["status"], orig["outcome"], b3Short(appCase, 8), linkCols)
	if appealErr == nil {
		r.defect("Appeal can be added as a plain event to a closed case; closed cases should not change")
	}
	if linkCols == 0 {
		r.gap("Appeals are not linked to the original case: hr_cases has no parent/original-case column, no appeal period or separate appeal authorization/review workflow; an appeal is only a separate case with a free-text reference or an event body")
	}
	return r
}

func life076(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Restricted Case")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Sensitive")
	caseID, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "investigation", Title: "Confidential investigation", Detail: "secret detail", EmployeeID: emp.ID})
	empUser := h.mkUser(tid, "employee")
	mgrUser := h.mkUser(tid, "manager")
	_, e1 := h.hr.GetCase(ctxAs(tid, empUser, "employee"), caseID)
	_, e2 := h.hr.GetCase(ctxAs(tid, mgrUser, "manager"), caseID)
	_, e3 := h.hr.ListCases(ctxAs(tid, mgrUser, "manager"), "", "")
	logs := b3Num(h, tid, uid, `select count(*) from hr_case_access_log where tenant_id=$1 and case_id=$2 and action='denied'`, tid, caseID)
	allLogs := b3Num(h, tid, uid, `select count(*) from hr_case_access_log where tenant_id=$1 and case_id=$2`, tid, caseID)
	audDenied := b3Num(h, tid, uid, `select count(*) from audit_log where tenant_id=$1 and action ilike '%case%' and action ilike '%denied%'`, tid)
	r.note("Employee GetCase err=%v; manager GetCase err=%v; manager ListCases err=%v; case access log rows=%d denied rows=%d; denied audit rows=%d", b3ErrStr(e1), b3ErrStr(e2), b3ErrStr(e3), allLogs, logs, audDenied)
	if e1 == nil || e2 == nil || e3 == nil {
		r.defect("Unauthorized staff accessed a restricted HR case: employee=%v manager=%v list=%v", e1, e2, e3)
	}
	if logs == 0 && audDenied == 0 {
		r.defect("Denied access attempts are not logged: requireCaseAccess returns before writing hr_case_access_log or audit_log, so failed reads leave no trace")
	}
	return r
}

func life077(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Agent Summarize Case")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "CaseSubject")
	caseID, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "investigation", Title: "Sensitive case", Detail: "confidential facts", EmployeeID: emp.ID})
	agentUser := h.mkUser(tid, "manager")
	// Agent actor is blocked from case reads per service guard.
	_, aerr := h.hr.GetCase(ctxAgent(tid, agentUser, "manager"), caseID)
	chatTables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('agent_chats','agent_chat_messages')`)
	// There is no chat/agent service in the Go backend and no model runtime.
	agentAPI := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name like 'agent_responses'`)
	r.note("Agent-actor GetCase err=%v; agent chat tables exist=%d but no Go agent/chat service or LLM runtime is present (response table=%d)", b3ErrStr(aerr), chatTables, agentAPI)
	if aerr == nil {
		r.defect("Agent actor can read restricted HR case data")
	}
	if agentAPI == 0 {
		r.gap("No agent summarization capability exists in the backend to test: agent_chats/agent_chat_messages tables exist but no agent service, model runtime, citation pipeline or summary API is present; the only guardrail observed is that an agent actor is refused case access at the service layer")
	}
	return r
}

func life078(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Conflicting Evidence")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Evidence")
	caseID, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: "Conflicting statements", Detail: "initial claim", EmployeeID: emp.ID})
	h.hr.AddCaseEvent(ctx, caseID, hr.CaseEventInput{Kind: "evidence", Body: "Document A: meeting was at 10:00"})
	h.hr.AddCaseEvent(ctx, caseID, hr.CaseEventInput{Kind: "evidence", Body: "Document B: meeting was at 15:00"})
	got, _ := h.hr.GetCase(ctx, caseID)
	conflictTables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('case_conflicts','evidence_conflicts','case_analysis')`)
	agentRuntime := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='hr_case_events' and column_name in ('verified','fact_status','conflict','ai_summary')`)
	r.note("Two contradictory evidence events stored (events=%d); conflict/analysis tables=%d; event classification columns=%d; no agent runtime exists to summarize or compare evidence", len(getEvents(got)), conflictTables, agentRuntime)
	if conflictTables == 0 && agentRuntime == 0 {
		r.gap("No automated conflict/evidence analysis: contradictory evidence can only be stored as free-text events with no verified/fact flag or conflict detection, and there is no agent runtime available to summarize or recommend a next step subject to human approval")
	}
	return r
}
