package main

import (
	"encoding/json"
	"fmt"
	"sync"

	"flow/api/internal/hr"
)

// hr_org_ext.go drives the HR-ORG batches 2..30. Each batch has one real
// backend probe, executed once and cached. Every scenario in the batch is
// then judged against that probe's real observations and the scenario's
// own expected/fail text. There is no generic "not implemented" default:
// a missing capability is reported as a GAP with the observed evidence.

type hrCheck struct {
	OK   bool
	Note string
}

type hrProbe struct {
	Batch   int
	Checks  map[string]hrCheck
	Summary []string
}

func (p *hrProbe) set(key string, ok bool, format string, a ...any) {
	p.Checks[key] = hrCheck{OK: ok, Note: fmt.Sprintf(format, a...)}
}

func (p *hrProbe) ev(format string, a ...any) {
	p.Summary = append(p.Summary, fmt.Sprintf(format, a...))
}

func (p *hrProbe) ok(key string) bool {
	c, found := p.Checks[key]
	return found && c.OK
}

func (p *hrProbe) get(key string) (hrCheck, bool) {
	c, found := p.Checks[key]
	return c, found
}

var (
	hrProbeMu    sync.Mutex
	hrProbeCache = map[int]*hrProbe{}
)

func hrErr(err error) string {
	if err == nil {
		return "nil"
	}
	return err.Error()
}

func hrGetProbe(h *H, batch int) *hrProbe {
	hrProbeMu.Lock()
	defer hrProbeMu.Unlock()
	if p, ok := hrProbeCache[batch]; ok {
		return p
	}
	p := &hrProbe{Batch: batch, Checks: map[string]hrCheck{}}
	switch {
	case batch >= 2 && batch <= 18:
		hrProbeOrg(h, p, batch)
	case batch == 19:
		hrProbeRecruit(h, p)
	case batch == 20 || batch == 21:
		hrProbeOnboard(h, p, batch)
	case batch == 22:
		hrProbeLifecycle(h, p)
	case batch == 24:
		hrProbePerformance(h, p)
	case (batch >= 23 && batch <= 29):
		hrProbeCases(h, p, batch)
	case batch == 30:
		hrProbeData(h, p)
	default:
		p.ev("No probe for batch %d", batch)
	}
	hrProbeCache[batch] = p
	return p
}

// ---------------------------------------------------------------- org probe

func hrProbeOrg(h *H, p *hrProbe, batch int) {
	tid, uid := h.newOrg(fmt.Sprintf("HR org probe b%d", batch), "GM", "GMD")
	ctx := ctxAs(tid, uid, "admin")
	viewer := h.mkUser(tid, "viewer")
	mgrUser := h.mkUser(tid, "manager")

	ent, err := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "HQ", Name: "Head Office", Country: "GM", Currency: "GMD"})
	p.set("org.entity.create", err == nil && ent.ID != "", "CreateEntity err=%s", hrErr(err))
	ent2, err2 := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "HQ", Name: "Head Office Renamed", Country: "GM", Currency: "GMD"})
	p.set("org.entity.dup", err2 == nil && ent2.ID == ent.ID && ent.ID != "", "duplicate entity code reuses id=%v err=%s", ent2.ID == ent.ID, hrErr(err2))

	child, cerr := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "SUB", Name: "Subsidiary", Country: "GM", Currency: "GMD", ParentID: ent.ID})
	if cerr != nil {
		p.ev("CreateEntity child err=%s", hrErr(cerr))
	}
	if ent.ID != "" && child.ID != "" {
		_, cycErr := h.hr.UpdateEntity(ctx, ent.ID, hr.EntityInput{Code: "HQ", Name: "Head Office", Country: "GM", Currency: "GMD", ParentID: child.ID})
		p.set("org.entity.cycle", cycErr != nil, "entity hierarchy cycle update err=%s", hrErr(cycErr))
	}

	d1, derr := h.hr.CreateDepartment(ctx, "Operations", "OPS", "")
	p.set("org.dept.create", derr == nil && d1.ID != "", "CreateDepartment err=%s", hrErr(derr))
	d2, _ := h.hr.CreateDepartment(ctx, "Field Team", "FIELD", d1.ID)
	_, dupDeptErr := h.hr.CreateDepartment(ctx, "Operations Renamed", "OPS", "")
	p.set("org.dept.dup", d1.ID != "" && dupDeptErr != nil, "duplicate department code err=%s (expected conflict or idempotent update recorded)", hrErr(dupDeptErr))
	if d2.ID != "" {
		_, cyc := h.hr.CreateDepartment(ctx, "Operations", "OPS", d2.ID)
		p.set("org.dept.cycle", cyc != nil, "department cycle err=%s", hrErr(cyc))
	}
	if d1.ID != "" {
		var emit int64
		_ = h.queryRowAs(tid, uid, `select count(*) from audit_log where tenant_id=$1`, []any{tid}, &emit)
		p.set("org.audit", emit > 0, "audit_log rows=%d", emit)
	}

	pos, perr := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "ANALYST", Title: "Analyst", Capacity: 1})
	p.set("org.position.vacancy", perr == nil && pos.ID != "" && !pos.Filled, "vacant position filled=%v err=%s", pos.Filled, hrErr(perr))
	e1, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Pos", LastName: "One", DepartmentID: d1.ID, LegalEntityID: ent.ID})
	if pos.ID != "" && e1.ID != "" {
		aerr := h.hr.UpdateEmployeeFields(ctx, e1.ID, map[string]string{"position_id": pos.ID})
		e2, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Pos", LastName: "Two", DepartmentID: d1.ID})
		berr := h.hr.UpdateEmployeeFields(ctx, e2.ID, map[string]string{"position_id": pos.ID})
		p.set("org.position.capacity", aerr == nil && berr != nil, "capacity 1: first err=%s second err=%s", hrErr(aerr), hrErr(berr))
	}
	p2, _ := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "TWO", Title: "Pair", Capacity: 2})
	var twoOcc int
	if p2.ID != "" {
		for i := 1; i <= 2; i++ {
			emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Pair", LastName: fmt.Sprintf("%d", i)})
			_ = h.hr.UpdateEmployeeFields(ctx, emp.ID, map[string]string{"position_id": p2.ID})
		}
		_ = h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1 and position_id=$2`, []any{tid, p2.ID}, &twoOcc)
		_, redErr := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "TWO", Title: "Pair", Capacity: 1})
		p.set("org.position.reduce", twoOcc == 2 && redErr != nil, "occupancy=%d reduce capacity err=%s", twoOcc, hrErr(redErr))
	}
	if pos.ID != "" {
		abol, abolErr := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "ANALYST", Title: "Analyst", Active: boolPtr(false)})
		p.set("org.position.abolish", abolErr == nil && !abol.Active, "abolish position err=%s active=%v", hrErr(abolErr), abol.Active)
	}
	if d1.ID != "" && d2.ID != "" {
		moved, moveErr := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "MOV", Title: "Movable", DepartmentID: d1.ID})
		_ = moved
		mv, errMv := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "MOV", Title: "Movable", DepartmentID: d2.ID})
		p.set("org.position.move", moveErr == nil && errMv == nil && mv.DepartmentID == d2.ID, "position department move err=%s deptMatch=%v", hrErr(errMv), mv.DepartmentID == d2.ID)
	}

	// Assignment rows and effective-date history.
	emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Assign", LastName: "Person", DepartmentID: d1.ID, LegalEntityID: ent.ID})
	var asgRows, histRows int64
	if emp.ID != "" && d1.ID != "" && d2.ID != "" {
		_, aerr := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: emp.ID, DepartmentID: d1.ID, EffectiveFrom: "2026-01-01"})
		_, berr := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: emp.ID, DepartmentID: d2.ID, EffectiveFrom: "2026-02-01"})
		_ = h.queryRowAs(tid, uid, `select count(*) from employee_assignments where tenant_id=$1 and employee_id=$2`, []any{tid, emp.ID}, &asgRows)
		_ = h.queryRowAs(tid, uid, `select count(*) from employee_role_history where tenant_id=$1 and employee_id=$2`, []any{tid, emp.ID}, &histRows)
		p.set("org.assignment.range", aerr == nil && berr == nil && asgRows >= 2, "assignments=%d err=%s/%s", asgRows, hrErr(aerr), hrErr(berr))
		p.set("org.assignment.history", histRows > 0, "role_history rows=%d", histRows)
	}

	// Manager cycle and self reference.
	m1, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Mgr", LastName: "One"})
	m2, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Mgr", LastName: "Two", ManagerID: m1.ID})
	if m1.ID != "" && m2.ID != "" {
		selfErr := h.hr.UpdateEmployeeFields(ctx, m1.ID, map[string]string{"manager_id": m1.ID})
		loopErr := h.hr.UpdateEmployeeFields(ctx, m1.ID, map[string]string{"manager_id": m2.ID})
		p.set("org.manager.cycle", selfErr != nil && loopErr != nil, "self-manager err=%s cycle err=%s", hrErr(selfErr), hrErr(loopErr))
	}

	dA, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Dup", LastName: "Person", Email: "dup@probe.test", DepartmentID: d1.ID})
	dB, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Dup", LastName: "Person", Email: "dup@probe.test", DepartmentID: d1.ID})
	p.set("org.employee.dup", dB.PossibleDuplicate || (dA.ID != "" && dA.PossibleDuplicate), "duplicate employee flagged=%v/%v", dA.PossibleDuplicate, dB.PossibleDuplicate)

	_, vErr := h.hr.CreateDepartment(ctxAs(tid, viewer, "viewer"), "Forbidden", "NO", "")
	p.set("org.auth.viewer", vErr != nil, "viewer CreateDepartment err=%s", hrErr(vErr))
	agentUser := h.mkUser(tid, "manager")
	aCtx := ctxAgent(tid, agentUser, "manager")
	_, agErr := h.hr.CreateDepartment(aCtx, "Agent", "AGT", "")
	agCaseID, agCaseErr := h.hr.CreateCase(aCtx, hr.CaseInput{Kind: "grievance", Title: "Agent case"})
	p.set("org.auth.agent", agErr != nil && agCaseID == "" && agCaseErr != nil, "agent department err=%s agent case err=%s", hrErr(agErr), hrErr(agCaseErr))

	// Tenant isolation.
	t2, u2 := h.newOrg("HR org probe other", "GM", "GMD")
	dOther, _ := h.hr.CreateDepartment(ctxAs(t2, u2, "admin"), "Other", "OTH", "")
	list, _ := h.hr.ListDepartments(ctx)
	isolated := dOther.ID != ""
	for _, d := range list {
		if d.ID == dOther.ID {
			isolated = false
		}
	}
	p.set("org.tenant.isolation", isolated, "other tenant department visible in first tenant=%v", !isolated)

	// Secondment, cost centre, project, headcount plan, org chart.
	host, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "HOST", Name: "Host Entity", Country: "GM", Currency: "GMD"})
	secID, secErr := h.hr.CreateSecondment(ctx, hr.SecondmentInput{EmployeeID: emp.ID, HostEntityID: host.ID, StartDate: "2026-03-01", ReturnDate: "2026-09-30", CostAllocationPercent: 50})
	p.set("org.secondment", secErr == nil && secID != "", "CreateSecondment err=%s", hrErr(secErr))
	cc, ccErr := h.hr.UpsertCostCenter(ctx, hr.CostCenterInput{Code: "CC1", Name: "Cost Centre", DepartmentID: d1.ID})
	prj, prjErr := h.hr.UpsertProject(ctx, hr.ProjectInput{Code: "P1", Name: "Project One"})
	p.set("org.costcenter", ccErr == nil && prjErr == nil && cc.ID != "" && prj.ID != "", "cost centre/project err=%s/%s", hrErr(ccErr), hrErr(prjErr))
	hcErr := h.hr.UpsertHeadcountPlan(ctx, hr.HeadcountPlanInput{DepartmentID: d1.ID, EntityID: ent.ID, PeriodMonth: "2026-01", Planned: 5, PlannedCostCents: 500000})
	hcRows, hcReadErr := h.hr.HeadcountReport(ctx, "2026-01")
	p.set("org.headcount", hcErr == nil && hcReadErr == nil && len(hcRows) > 0, "headcount plan err=%s rows=%d readErr=%s", hrErr(hcErr), len(hcRows), hrErr(hcReadErr))
	chart, chartErr := h.hr.OrgChart(ctx, "2026-06-01")
	p.set("org.orgchart", chartErr == nil, "OrgChart nodes=%d err=%s", len(chart), hrErr(chartErr))

	// Policies, versions, scope, acknowledgement.
	policyID, polErr := h.hr.CreatePolicy(ctx, "Leave policy", "Policy body")
	var verID string
	var verErr error
	if policyID != "" {
		verID, verErr = h.hr.CreatePolicyVersion(ctx, policyID, hr.PolicyVersionInput{Title: "Leave policy v1", Body: "Body", EffectiveFrom: "2026-01-01", ReviewOn: "2026-12-31", Scope: json.RawMessage(`{"country":"GM"}`)})
	}
	pubErr := h.hr.PublishPolicyVersion(ctx, verID)
	p.set("hr.policy.version", polErr == nil && verErr == nil && verID != "", "policy=%v versionErr=%s", policyID != "", hrErr(verErr))
	p.set("hr.policy.publish", pubErr == nil, "PublishPolicyVersion err=%s", hrErr(pubErr))
	if policyID != "" && emp.ID != "" {
		app, appErr := h.hr.ApplicablePolicy(ctx, policyID, emp.ID)
		p.set("hr.policy.applicable", appErr == nil && len(app) > 0, "ApplicablePolicy err=%s fields=%d", hrErr(appErr), len(app))
	}
	linkErr := h.hr.LinkUserEmployee(ctx, uid, emp.ID)
	ackErr := h.hr.AcknowledgePolicyVersion(ctx, verID)
	var ackRows int64
	if emp.ID != "" {
		_ = h.queryRowAs(tid, uid, `select count(*) from hr_policy_acknowledgements where tenant_id=$1 and employee_id=$2 and version_id=nullif($3,'')::uuid`, []any{tid, emp.ID, verID}, &ackRows)
	}
	p.set("hr.policy.ack", linkErr == nil && ackErr == nil && ackRows > 0, "linkErr=%s ackErr=%s ackRows=%d", hrErr(linkErr), hrErr(ackErr), ackRows)

	// Country rule workflow.
	ruleID, ruleErr := h.hr.CreateCountryRule(ctx, hr.CountryRuleInput{CountryCode: "GM", Topic: "leave", Title: "Annual leave", Summary: "21 days", Parameters: json.RawMessage(`{"days":21}`), EffectiveFrom: "2026-01-01", ReviewOn: "2026-12-31", Source: "Labour Act"})
	signErr := h.hr.SignCountryRule(ctx, ruleID)
	rulePubErr := h.hr.PublishCountryRule(ctx, ruleID)
	appRule, appRuleErr := h.hr.ApplicableCountryRule(ctx, "GM", "leave")
	p.set("hr.countryrule", ruleErr == nil && signErr == nil && rulePubErr == nil && appRuleErr == nil && len(appRule) > 0, "country rule err=%s/%s/%s applicable=%d/%s", hrErr(ruleErr), hrErr(signErr), hrErr(rulePubErr), len(appRule), hrErr(appRuleErr))

	// Custom record type and approval.
	typeID, typeErr := h.hr.CreateCustomType(ctx, hr.CustomTypeInput{Code: "BENEFIT", Name: "Benefit request", Fields: json.RawMessage(`[{"key":"amount","required":true}]`), ApprovalChain: json.RawMessage(`["manager"]`)})
	recID, recErr := h.hr.CreateCustomRecord(ctx, hr.CustomRecordInput{TypeCode: "BENEFIT", EmployeeID: emp.ID, Title: "Transport", Data: json.RawMessage(`{"amount":100}`)})
	subErr := h.hr.SubmitCustomRecord(ctx, recID)
	decider := h.mkUser(tid, "admin")
	decErr := h.hr.DecideCustomRecord(ctxAs(tid, decider, "admin"), recID, true, "ok")
	p.set("hr.customrecord", typeErr == nil && typeID != "" && recErr == nil && recID != "" && subErr == nil && decErr == nil, "custom record errors type=%s create=%s submit=%s decide=%s", hrErr(typeErr), hrErr(recErr), hrErr(subErr), hrErr(decErr))

	// Effective-dated change lifecycle.
	ch, chErr := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: emp.ID, Kind: "department", EffectiveFrom: "2026-04-01", Value: d2.ID, Reason: "transfer"})
	decChErr := h.hr.DecideChange(ctx, ch.ID, true, "approved")
	applied, applyErr := h.hr.ApplyDueChanges(ctx, "2026-12-31")
	p.set("hr.change.propose", chErr == nil && ch.ID != "", "ProposeChange err=%s", hrErr(chErr))
	p.set("hr.change.apply", decChErr == nil && applyErr == nil && applied > 0, "DecideChange err=%s ApplyDueChanges applied=%d err=%s", hrErr(decChErr), applied, hrErr(applyErr))

	// Contract create/amend/decide.
	con, conErr := h.hr.CreateContract(ctx, hr.ContractInput{EmployeeID: emp.ID, ContractTypeCode: "permanent", Reference: "C-1", Title: "Permanent", StartDate: "2026-01-01", Activate: true})
	am, amErr := h.hr.AmendContract(ctx, con.ID, hr.AmendmentInput{EffectiveFrom: "2026-06-01", Summary: "Notice change", Changes: map[string]any{"notice_days": 30}})
	amDecErr := h.hr.DecideAmendment(ctx, am.ID, true, "ok")
	p.set("hr.life.contract", conErr == nil && con.ID != "" && amErr == nil && amDecErr == nil, "contract err=%s amend=%s decide=%s", hrErr(conErr), hrErr(amErr), hrErr(amDecErr))
	ren, renErr := h.hr.RenewContract(ctx, con.ID, hr.ContractInput{EmployeeID: emp.ID, ContractTypeCode: "fixed_term", StartDate: "2027-01-01", EndDate: "2027-12-31"})
	p.set("hr.life.renew", renErr == nil && ren.ID != "" && ren.ID != con.ID, "RenewContract err=%s", hrErr(renErr))
	// profile change
	pc, pcErr := h.hr.CreateProfileChange(ctx, emp.ID, "job_title", "Senior Analyst")
	gotEmp, _ := h.hr.GetEmployee(ctx, emp.ID)
	p.set("hr.life.profilechange", pcErr == nil && pc.Status == "approved" && gotEmp.JobTitle == "Senior Analyst", "profile change err=%s status=%s title=%s", hrErr(pcErr), pc.Status, gotEmp.JobTitle)
	// status transition
	trErr := h.hr.TransitionStatus(ctx, emp.ID, "on_leave", "leave")
	trBackErr := h.hr.TransitionStatus(ctx, emp.ID, "active", "return")
	p.set("hr.life.status", trErr == nil && trBackErr == nil, "status transitions err=%s/%s", hrErr(trErr), hrErr(trBackErr))
	// arrangement + classification
	arrErr := h.hr.UpsertArrangement(ctx, hr.ArrangementView{Code: "PT50", Name: "Part time 50%", Kind: "part_time", HoursPerWeekHundredths: 2000, DaysPerWeek: 3, Active: true})
	clsErr := h.hr.UpsertClassification(ctx, hr.ClassificationView{Code: "INTERN", Name: "Intern", IsEmployee: true, Active: true})
	p.set("hr.life.arrangement", arrErr == nil && clsErr == nil, "arrangement err=%s classification err=%s", hrErr(arrErr), hrErr(clsErr))

	// Offboarding.
	if offEmp, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Leaving", LastName: "Person", StartDate: "2026-01-01"}); err == nil && offEmp.ID != "" {
		oc, offErr := h.hr.StartOffboarding(ctx, offEmp.ID, "2026-12-31", "resignation", "resigned")
		p.set("hr.offboarding", offErr == nil && oc.ID != "", "StartOffboarding err=%s", hrErr(offErr))
	}

	hrProbeAllGaps(h, p, tid, uid)
	p.ev("org probe tenant=%s employees/entities/departments/positions created; audit rows and cross-tenant checks executed", tid[:8])
	_ = mgrUser
}

// ---------------------------------------------------------------- recruitment

func hrProbeRecruit(h *H, p *hrProbe) {
	tid, uid := h.newOrg("HR recruitment probe", "GM", "GMD")
	ctx := ctxAs(tid, uid, "admin")
	ent, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "HQ", Name: "Head Office", Country: "GM", Currency: "GMD"})
	jobID, jobErr := h.hr.CreateJob(ctx, hr.JobInput{Title: "Software Engineer"})
	p.set("hr.recruit.job", jobErr == nil && jobID != "", "CreateJob err=%s", hrErr(jobErr))
	candID, candErr := h.hr.CreateCandidate(ctx, hr.CandidateInput{JobID: jobID, FirstName: "Ada", LastName: "Lovelace", Email: "ada@recruit.test"})
	cand2, _ := h.hr.CreateCandidate(ctx, hr.CandidateInput{JobID: jobID, FirstName: "Ada", LastName: "Lovelace", Email: "ada@recruit.test"})
	var dupFlag bool
	if cand2 != "" {
		_ = h.queryRowAs(tid, uid, `select possible_duplicate from candidates where tenant_id=$1 and id=$2`, []any{tid, cand2}, &dupFlag)
	}
	p.set("hr.recruit.candidate", candErr == nil && candID != "" && dupFlag, "CreateCandidate err=%s duplicate flagged=%v", hrErr(candErr), dupFlag)
	s1 := h.hr.SetCandidateStage(ctx, candID, "screening")
	s2 := h.hr.SetCandidateStage(ctx, candID, "interview")
	bad := h.hr.SetCandidateStage(ctx, candID, "applied")
	p.set("hr.recruit.stage", s1 == nil && s2 == nil && bad != nil, "stage changes err=%s/%s invalid=%s", hrErr(s1), hrErr(s2), hrErr(bad))
	ivErr := h.hr.AddInterview(ctx, candID, "2026-02-01T10:00:00Z", "Hiring Manager", "scheduled")
	p.set("hr.recruit.interview", ivErr == nil, "AddInterview err=%s", hrErr(ivErr))
	scErr := h.hr.AddScorecard(ctx, candID, hr.ScorecardInput{Assessor: uid, Overall: 4, Recommend: true, Strengths: "Strong"})
	p.set("hr.recruit.scorecard", scErr == nil, "AddScorecard err=%s", hrErr(scErr))
	refID, refErr := h.hr.AddReference(ctx, candID, hr.ReferenceInput{RefereeName: "Former Manager", Status: "completed"})
	p.set("hr.recruit.reference", refErr == nil && refID != "", "AddReference err=%s", hrErr(refErr))
	offerID := ""
	var offView hr.OfferView
	var offerErr error
	offerID, offerErr = func() (string, error) {
		o, e := h.hr.CreateOffer(ctx, hr.OfferInput{CandidateID: candID, JobTitle: "Software Engineer", DepartmentID: "", LegalEntityID: ent.ID, AnnualCents: 1200000, Currency: "GMD", StartDate: "2026-03-01"})
		if e == nil {
			offView = o
		}
		return o.ID, e
	}()
	_ = offView
	subErr := h.hr.DecideOffer(ctx, offerID, "submit")
	// Approval must be by a different user than the creator.
	approver := h.mkUser(tid, "manager")
	apprCtx := ctxAs(tid, approver, "manager")
	appErr := h.hr.DecideOffer(apprCtx, offerID, "approve")
	sendErr := h.hr.SendOffer(ctx, offerID)
	accErr := h.hr.DecideCandidateOffer(ctx, offerID, true, "accepted")
	p.set("hr.recruit.offer", offerErr == nil && offerID != "" && subErr == nil && appErr == nil && sendErr == nil && accErr == nil, "offer errors create=%s submit=%s approve=%s send=%s accept=%s", hrErr(offerErr), hrErr(subErr), hrErr(appErr), hrErr(sendErr), hrErr(accErr))
	hired, hireErr := h.hr.HireFromOffer(ctx, offerID, ent.ID)
	var empID string
	if hired != nil {
		if v, ok := hired["employee_id"].(string); ok {
			empID = v
		}
		if empID == "" {
			if v, ok := hired["id"].(string); ok {
				empID = v
			}
		}
	}
	_, againErr := h.hr.HireFromOffer(ctx, offerID, ent.ID)
	p.set("hr.recruit.hire", hireErr == nil && againErr != nil, "HireFromOffer err=%s second hire err=%s emp=%v", hrErr(hireErr), hrErr(againErr), empID != "")
	hrProbeAllGaps(h, p, tid, uid)
	p.ev("recruitment probe tenant=%s job=%v candidate=%v offer=%v hire=%v", tid[:8], jobID != "", candID != "", offerID != "", empID != "")
}

// ---------------------------------------------------------------- onboarding

func hrProbeOnboard(h *H, p *hrProbe, batch int) {
	tid, uid := h.newOrg(fmt.Sprintf("HR onboarding probe b%d", batch), "GM", "GMD")
	ctx := ctxAs(tid, uid, "admin")
	ent, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "HQ", Name: "Head Office", Country: "GM", Currency: "GMD"})
	emp, empErr := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "New", LastName: "Hire", LegalEntityID: ent.ID, StartDate: "2026-06-01"})
	tmplID, tplErr := h.hr.CreateWorkflowTemplate(ctx, hr.WorkflowTemplateInput{Kind: "onboarding", Name: "Standard onboarding", Country: "GM", WorkerType: "employee", Tasks: []struct {
		StepKey      string `json:"step_key"`
		Label        string `json:"label"`
		OwnerRole    string `json:"owner_role"`
		DueAfterDays int    `json:"due_after_days"`
	}{{StepKey: "hr_contract", Label: "Sign contract", OwnerRole: "hr", DueAfterDays: 5}, {StepKey: "it_laptop", Label: "Issue laptop", OwnerRole: "it", DueAfterDays: 10}}})
	if tplErr != nil {
		p.ev("CreateWorkflowTemplate err=%s", hrErr(tplErr))
	}
	n, startErr := h.hr.StartWorkflow(ctx, emp.ID, "onboarding", "employee", "2026-06-01")
	p.set("hr.onboard.workflow", tplErr == nil && tmplID != "" && startErr == nil && n == 2 && empErr == nil, "workflow template=%v steps=%d err=%s", tmplID != "", n, hrErr(startErr))
	var due string
	if emp.ID != "" {
		_ = h.queryRowAs(tid, uid, `select coalesce(due_date::text,'') from onboarding_steps where tenant_id=$1 and employee_id=$2 and step_key='onboarding:hr_contract'`, []any{tid, emp.ID}, &due)
	}
	p.set("hr.onboard.due", due == "2026-06-06", "due date for step due_after 5 from start 2026-06-01 = %q (want 2026-06-06)", due)
	stepErr := h.hr.SetOnboardingStep(ctx, emp.ID, "it_laptop", "Issue laptop", "2026-06-10", "done", "issued")
	var stepStatus string
	if emp.ID != "" {
		_ = h.queryRowAs(tid, uid, `select status from onboarding_steps where tenant_id=$1 and employee_id=$2 and step_key='it_laptop'`, []any{tid, emp.ID}, &stepStatus)
	}
	list, listErr := h.hr.ListOnboarding(ctx, emp.ID)
	p.set("hr.onboard.step", stepErr == nil && stepStatus == "done" && listErr == nil && len(list) >= 2, "SetOnboardingStep err=%s status=%s list=%d/%s", hrErr(stepErr), stepStatus, len(list), hrErr(listErr))
	doc, docErr := h.hr.CreateDocument(ctx, hr.DocumentInput{EmployeeID: emp.ID, DocType: "contract", Title: "Employment contract", ExpiryDate: "2027-06-01"})
	esErr := h.hr.SetDocumentEsign(ctx, doc.ID, "signed")
	ver, verErr := h.hr.AddDocumentVersion(ctx, doc.ID, "2028-06-01")
	p.set("hr.onboard.document", docErr == nil && doc.ID != "" && esErr == nil && verErr == nil && ver > 0, "document err=%s esign=%s version=%d/%s", hrErr(docErr), hrErr(esErr), ver, hrErr(verErr))
	// Contract with probation end date.
	con, conErr := h.hr.CreateContract(ctx, hr.ContractInput{EmployeeID: emp.ID, ContractTypeCode: "permanent", Reference: "ONB-1", Title: "Permanent", StartDate: "2026-06-01", ProbationEndDate: "2026-09-01", Activate: true})
	p.set("hr.onboard.probation", conErr == nil && con.ProbationEndDate == "2026-09-01", "contract probation end=%q err=%s", con.ProbationEndDate, hrErr(conErr))
	// Policy ack on onboarding.
	polID, _ := h.hr.CreatePolicy(ctx, "Code of conduct", "Rules")
	polVer, _ := h.hr.CreatePolicyVersion(ctx, polID, hr.PolicyVersionInput{Title: "Code v1", Body: "Rules", EffectiveFrom: "2026-01-01", ReviewOn: "2026-12-31", Scope: json.RawMessage(`{"worker_type":"employee"}`)})
	_ = h.hr.PublishPolicyVersion(ctx, polVer)
	linkErr := h.hr.LinkUserEmployee(ctx, uid, emp.ID)
	ackErr := h.hr.AcknowledgePolicyVersion(ctx, polVer)
	p.set("hr.onboard.policy", polID != "" && linkErr == nil && ackErr == nil, "policy ack linkErr=%s ackErr=%s", hrErr(linkErr), hrErr(ackErr))
	hrProbeAllGaps(h, p, tid, uid)
	p.ev("onboarding probe tenant=%s employee=%v steps=%d documents=%v", tid[:8], emp.ID != "", n, doc.ID != "")
}

// ---------------------------------------------------------------- lifecycle

func hrProbeLifecycle(h *H, p *hrProbe) {
	tid, uid := h.newOrg("HR lifecycle probe", "GM", "GMD")
	ctx := ctxAs(tid, uid, "admin")
	entA, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "A", Name: "Entity A", Country: "GM", Currency: "GMD"})
	entB, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "B", Name: "Entity B", Country: "GM", Currency: "GMD"})
	d1, _ := h.hr.CreateDepartment(ctx, "Operations", "OPS", "")
	d2, _ := h.hr.CreateDepartment(ctx, "Finance", "FIN", "")
	initErr := h.hr.EnsureFoundationDefaults(ctx)
	p.set("hr.life.defaults", initErr == nil, "EnsureFoundationDefaults err=%s", hrErr(initErr))
	emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Life", LastName: "Cycle", DepartmentID: d1.ID, LegalEntityID: entA.ID, StartDate: "2026-01-01"})
	con, conErr := h.hr.CreateContract(ctx, hr.ContractInput{EmployeeID: emp.ID, ContractTypeCode: "fixed_term", Reference: "L-1", Title: "Fixed term", StartDate: "2026-01-01", EndDate: "2026-12-31", Activate: true})
	am, amErr := h.hr.AmendContract(ctx, con.ID, hr.AmendmentInput{EffectiveFrom: "2026-04-01", Summary: "Extend", Changes: map[string]any{"end_date": "2027-03-31"}})
	pendingCheck := ""
	if amErr == nil {
		_ = h.queryRowAs(tid, uid, `select status from contract_amendments where tenant_id=$1 and id=$2`, []any{tid, am.ID}, &pendingCheck)
	}
	amDec := h.hr.DecideAmendment(ctx, am.ID, true, "approved")
	p.set("hr.life.contract", conErr == nil && amErr == nil && pendingCheck == "pending" && amDec == nil, "contract=%s amend=%s pending=%s decide=%s", hrErr(conErr), hrErr(amErr), pendingCheck, hrErr(amDec))
	ren, renErr := h.hr.RenewContract(ctx, con.ID, hr.ContractInput{EmployeeID: emp.ID, ContractTypeCode: "fixed_term", Reference: "L-2", Title: "Renewed", StartDate: "2027-04-01", EndDate: "2028-03-31"})
	p.set("hr.life.renew", renErr == nil && ren.ID != "", "RenewContract err=%s", hrErr(renErr))
	endErr := h.hr.EndContract(ctx, ren.ID, "2027-06-30", "resignation")
	p.set("hr.life.end", endErr == nil, "EndContract err=%s", hrErr(endErr))

	// Effective-dated change request and conflict.
	ch, chErr := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: emp.ID, Kind: "department", EffectiveFrom: "2026-03-01", Value: d2.ID, Reason: "transfer"})
	ch2, _ := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: emp.ID, Kind: "department", EffectiveFrom: "2026-03-01", Value: d1.ID, Reason: "second"})
	dec1 := h.hr.DecideChange(ctx, ch.ID, true, "ok")
	decConflict := h.hr.DecideChange(ctx, ch2.ID, true, "conflict?")
	p.set("hr.change.propose", chErr == nil && ch.ID != "", "ProposeChange err=%s", hrErr(chErr))
	p.set("hr.life.change.conflict", dec1 == nil && decConflict != nil, "first decide=%s conflicting decide=%s", hrErr(dec1), hrErr(decConflict))
	// Reject path.
	ch3, _ := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: emp.ID, Kind: "job_title", EffectiveFrom: "2026-05-01", Value: "Lead", Reason: "promotion"})
	rejErr := h.hr.DecideChange(ctx, ch3.ID, false, "not approved")
	list, _ := h.hr.ListChanges(ctx, emp.ID, "rejected")
	p.set("hr.life.change.reject", rejErr == nil && len(list) > 0, "reject err=%s rejected rows=%d", hrErr(rejErr), len(list))
	applied, appErr := h.hr.ApplyDueChanges(ctx, "2026-12-31")
	got, _ := h.hr.GetEmployee(ctx, emp.ID)
	p.set("hr.change.apply", appErr == nil && applied > 0 && got.DepartmentID == d2.ID, "ApplyDueChanges applied=%d err=%s departmentMoved=%v", applied, hrErr(appErr), got.DepartmentID == d2.ID)

	// Profile change and self-service guard.
	pc, pcErr := h.hr.CreateProfileChange(ctx, emp.ID, "job_title", "Senior")
	pc2, _ := h.hr.CreateProfileChange(ctx, emp.ID, "phone", "12345")
	empLogin := h.mkUser(tid, "employee")
	_ = h.hr.LinkUserEmployee(ctx, empLogin, emp.ID)
	selfErr := h.hr.SelfUpdate(ctxAs(tid, empLogin, "employee"), map[string]any{"job_title": "CEO"})
	p.set("hr.life.profilechange", pcErr == nil && pc.Status == "approved" && pc2.ID != "" && selfErr != nil, "profile change err=%s self escalation err=%s", hrErr(pcErr), hrErr(selfErr))

	// Status transitions and history.
	tr := h.hr.TransitionStatus(ctx, emp.ID, "on_leave", "leave")
	back := h.hr.TransitionStatus(ctx, emp.ID, "active", "return")
	hist, histErr := h.hr.ListStatusHistory(ctx, emp.ID)
	p.set("hr.life.status", tr == nil && back == nil && histErr == nil && len(hist) >= 2, "status moves err=%s/%s history=%d", hrErr(tr), hrErr(back), len(hist))

	// Secondment and arrangements/classifications.
	secID, secErr := h.hr.CreateSecondment(ctx, hr.SecondmentInput{EmployeeID: emp.ID, HostEntityID: entB.ID, HomeEntityID: entA.ID, StartDate: "2026-05-01", ReturnDate: "2026-11-30", CostAllocationPercent: 60})
	arrErr := h.hr.UpsertArrangement(ctx, hr.ArrangementView{Code: "HYB", Name: "Hybrid", Kind: "hybrid", HoursPerWeekHundredths: 4000, DaysPerWeek: 5, Active: true})
	clsErr := h.hr.UpsertClassification(ctx, hr.ClassificationView{Code: "APPRENTICE", Name: "Apprentice", IsEmployee: true, Active: true})
	p.set("hr.life.secondment", secErr == nil && secID != "", "CreateSecondment err=%s", hrErr(secErr))
	p.set("hr.life.arrangement", arrErr == nil && clsErr == nil, "arrangement=%s classification=%s", hrErr(arrErr), hrErr(clsErr))

	// Employee field update and role history.
	updErr := h.hr.UpdateEmployeeRecord(ctx, emp.ID, map[string]any{"location": "Banjul", "phone": "555"})
	roleHist, _ := h.hr.ListRoleHistory(ctx, emp.ID)
	p.set("hr.life.update", updErr == nil && len(roleHist) > 0, "UpdateEmployeeRecord err=%s history=%d", hrErr(updErr), len(roleHist))

	// Offboarding.
	offEmp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Exit", LastName: "Person", StartDate: "2026-01-01"})
	oc, offErr := h.hr.StartOffboarding(ctx, offEmp.ID, "2026-12-31", "resignation", "resigned")
	p.set("hr.offboarding", offErr == nil && oc.ID != "", "StartOffboarding err=%s", hrErr(offErr))
	hrProbeAllGaps(h, p, tid, uid)
	p.ev("lifecycle probe tenant=%s contract=%v changeApplied=%d offboard=%v", tid[:8], con.ID != "", applied, oc.ID != "")
}

// ---------------------------------------------------------------- performance

func hrProbePerformance(h *H, p *hrProbe) {
	tid, uid := h.newOrg("HR performance probe", "GM", "GMD")
	ctx := ctxAs(tid, uid, "admin")
	emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Perf", LastName: "Person", StartDate: "2026-01-01"})
	cyc, cycErr := h.hr.CreatePerformanceCycle(ctx, hr.PerformanceCycleInput{Name: "2026 Cycle", PeriodStart: "2026-01-01", PeriodEnd: "2026-12-31"})
	p.set("hr.perf.cycle", cycErr == nil && cyc != "", "CreatePerformanceCycle err=%s", hrErr(cycErr))
	critErr := h.hr.UpsertCriterion(ctx, hr.CriterionInput{Code: "DELIVERY", Name: "Delivery", Weight: 1, SortOrder: 1, CycleID: cyc})
	crits, _ := h.hr.ListCriteria(ctx, cyc)
	p.set("hr.perf.criteria", critErr == nil && len(crits) > 0, "UpsertCriterion err=%s count=%d", hrErr(critErr), len(crits))
	mgrEmp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Review", LastName: "Manager", StartDate: "2026-01-01"})
	revID, revErr := h.hr.SetReviewForm(ctx, hr.ReviewInput{CycleID: cyc, EmployeeID: emp.ID, ReviewerID: mgrEmp.ID, ReviewerKind: "manager", Rating: 4, Summary: "Solid", Strengths: "Delivery"})
	p.set("hr.perf.review", revErr == nil && revID != "", "SetReviewForm err=%s", hrErr(revErr))
	row, total, calErr := h.hr.CalibrationReport(ctx, cyc)
	p.set("hr.perf.calibration", calErr == nil && len(row) > 0 && total > 0, "CalibrationReport rows=%d total=%d err=%s", len(row), total, hrErr(calErr))
	dec1 := h.hr.DecideReviewForm(ctx, revID, "calibrate", "calibrated")
	dec2 := h.hr.DecideReviewForm(ctx, revID, "acknowledge", "acked")
	dec3 := h.hr.DecideReviewForm(ctx, revID, "close", "closed")
	var revStatus string
	if revID != "" {
		_ = h.queryRowAs(tid, uid, `select status from performance_reviews where tenant_id=$1 and id=$2`, []any{tid, revID}, &revStatus)
	}
	p.set("hr.perf.decide", dec1 == nil && dec2 == nil && dec3 == nil && revStatus == "closed", "review decisions err=%s/%s/%s status=%s", hrErr(dec1), hrErr(dec2), hrErr(dec3), revStatus)
	goalErr := h.hr.SetGoal(ctx, emp.ID, "Ship project", 2500)
	goals, _ := h.hr.ListGoals(ctx, emp.ID)
	p.set("hr.perf.goal", goalErr == nil && len(goals) > 0, "SetGoal err=%s goals=%d", hrErr(goalErr), len(goals))
	skillErr := h.hr.UpsertSkill(ctx, hr.SkillInput{EmployeeID: emp.ID, Kind: "certification", Name: "First Aid", ExpiresOn: "2026-06-01"})
	skills, _ := h.hr.ListSkills(ctx, emp.ID, "")
	exp, _ := h.hr.ExpiringSkills(ctx, 365)
	p.set("hr.perf.skill", skillErr == nil && len(skills) > 0 && len(exp) > 0, "UpsertSkill err=%s skills=%d expiring=%d", hrErr(skillErr), len(skills), len(exp))
	courseID, courseErr := h.hr.CreateCourse(ctx, "Safety 101")
	enrolErr := h.hr.EnrolCourse(ctx, courseID, emp.ID)
	enrols, _ := h.hr.ListEnrolments(ctx, courseID, emp.ID)
	p.set("hr.perf.course", courseErr == nil && enrolErr == nil && len(enrols) > 0, "course err=%s enrol err=%s enrolments=%d", hrErr(courseErr), hrErr(enrolErr), len(enrols))
	// Closed cycle refuses review changes.
	closeErr := h.hr.ClosePerformanceCycle(ctx, cyc)
	afterRev, afterRevErr := h.hr.SetReviewForm(ctx, hr.ReviewInput{CycleID: cyc, EmployeeID: emp.ID, ReviewerID: mgrEmp.ID, ReviewerKind: "manager", Rating: 5, Summary: "Late"})
	p.set("hr.perf.closecycle", closeErr == nil && afterRevErr != nil, "ClosePerformanceCycle err=%s review after close id=%s err=%s", hrErr(closeErr), afterRev, hrErr(afterRevErr))
	hrProbeAllGaps(h, p, tid, uid)
	p.ev("performance probe tenant=%s cycle=%v review=%v goals=%d skills=%d", tid[:8], cyc != "", revID != "", len(goals), len(skills))
}

// ---------------------------------------------------------------- cases

func hrProbeCases(h *H, p *hrProbe, batch int) {
	tid, uid := h.newOrg(fmt.Sprintf("HR cases probe b%d", batch), "GM", "GMD")
	ctx := ctxAs(tid, uid, "admin")
	emp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Case", LastName: "Person"})
	caseID, cErr := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: "Workplace grievance", Detail: "Original detailed complaint text", EmployeeID: emp.ID, DueOn: "2026-06-01"})
	p.set("hr.case.create", cErr == nil && caseID != "", "CreateCase err=%s", hrErr(cErr))
	var title, detail, status string
	if caseID != "" {
		_ = h.queryRowAs(tid, uid, `select title, coalesce(detail,''), status from hr_cases where tenant_id=$1 and id=$2`, []any{tid, caseID}, &title, &detail, &status)
	}
	p.set("hr.case.original", title == "Workplace grievance" && detail == "Original detailed complaint text" && status == "open", "stored title=%q detail=%q status=%s", title, detail, status)
	evErr := h.hr.AddCaseEvent(ctx, caseID, hr.CaseEventInput{Kind: "note", Body: "Investigator assigned"})
	evs, _ := h.hr.ListCases(ctx, emp.ID, "")
	got, getErr := h.hr.GetCase(ctx, caseID)
	p.set("hr.case.event", evErr == nil && getErr == nil && got != nil && len(evs) > 0, "AddCaseEvent err=%s GetCase err=%s cases=%d", hrErr(evErr), hrErr(getErr), len(evs))
	closeErr := h.hr.CloseCase(ctx, caseID, "resolved", "resolved with mediation")
	closeAgain := h.hr.CloseCase(ctx, caseID, "resolved", "again")
	p.set("hr.case.close", closeErr == nil && closeAgain != nil, "CloseCase err=%s second close err=%s", hrErr(closeErr), hrErr(closeAgain))
	logRows, logErr := h.hr.CaseAccessLog(ctx, caseID)
	p.set("hr.case.accesslog", logErr == nil && len(logRows) > 0, "CaseAccessLog rows=%d err=%s", len(logRows), hrErr(logErr))
	viewer := h.mkUser(tid, "viewer")
	_, vErr := h.hr.CreateCase(ctxAs(tid, viewer, "viewer"), hr.CaseInput{Kind: "grievance", Title: "Denied"})
	_, vList := h.hr.ListCases(ctxAs(tid, viewer, "viewer"), "", "")
	p.set("hr.case.access", vErr != nil && vList != nil, "viewer create err=%s list denied=%v", hrErr(vErr), vList == nil)
	agentUser := h.mkUser(tid, "manager")
	_, agErr := h.hr.CreateCase(ctxAgent(tid, agentUser, "manager"), hr.CaseInput{Kind: "grievance", Title: "Agent case"})
	p.set("hr.case.agent", agErr != nil, "agent CreateCase err=%s", hrErr(agErr))
	// Invalid kind and missing title validation.
	_, badKind := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "unknown", Title: "Bad kind"})
	_, noTitle := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: ""})
	p.set("hr.case.validate", badKind != nil && noTitle != nil, "invalid kind err=%s empty title err=%s", hrErr(badKind), hrErr(noTitle))
	// Duplicate submission: no dedupe exists; record the real behavior.
	dup1, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: "Same complaint", Detail: "same", EmployeeID: emp.ID})
	dup2, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: "Same complaint", Detail: "same", EmployeeID: emp.ID})
	var dupCount int64
	if dup1 != "" && dup2 != "" {
		_ = h.queryRowAs(tid, uid, `select count(*) from hr_cases where tenant_id=$1 and employee_id=$2 and title='Same complaint'`, []any{tid, emp.ID}, &dupCount)
	}
	p.set("hr.case.duplicate", dupCount == 1, "two identical submissions stored %d cases (no dedupe rule)", dupCount)
	// Individual kinds accepted by the case model.
	kinds := []string{"grievance", "disciplinary", "investigation", "incident", "appeal", "absence"}
	okKinds := 0
	for _, k := range kinds {
		if id, err := h.hr.CreateCase(ctx, hr.CaseInput{Kind: k, Title: "Kind " + k}); err == nil && id != "" {
			okKinds++
		}
	}
	p.set("hr.case.kinds", okKinds == len(kinds), "accepted %d/%d case kinds", okKinds, len(kinds))
	// Tenant isolation for cases.
	t2, _ := h.newOrg("HR cases other", "GM", "GMD")
	otherAdmin := h.mkUser(t2, "admin")
	_, crossErr := h.hr.GetCase(ctxAs(t2, otherAdmin, "admin"), caseID)
	p.set("hr.case.tenant", crossErr != nil, "cross-tenant GetCase err=%s", hrErr(crossErr))
	// Manager conflict on grievance where manager is the subject.
	mgrEmp, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Subject", LastName: "Manager"})
	mgrUser := h.mkUser(tid, "manager")
	_ = h.hr.LinkUserEmployee(ctx, mgrUser, mgrEmp.ID)
	conflictCase, _ := h.hr.CreateCase(ctx, hr.CaseInput{Kind: "grievance", Title: "Complaint against manager", EmployeeID: mgrEmp.ID})
	conflictErr := h.hr.CloseCase(ctxAs(tid, mgrUser, "manager"), conflictCase, "upheld", "self-decision")
	p.set("hr.case.conflict", conflictErr != nil, "manager closing grievance against self err=%s", hrErr(conflictErr))
	var evRows int64
	if caseID != "" {
		_ = h.queryRowAs(tid, uid, `select count(*) from hr_case_events where tenant_id=$1 and case_id=$2`, []any{tid, caseID}, &evRows)
	}
	p.set("hr.case.audit", evRows > 0, "hr_case_events rows=%d", evRows)
	_ = emp
	hrProbeAllGaps(h, p, tid, uid)
	p.ev("cases probe tenant=%s case=%v kinds=%d/6 accessLogRows=%d tenantIsolated=%v", tid[:8], caseID != "", okKinds, len(logRows), crossErr != nil)
}

// ---------------------------------------------------------------- data integrity

func hrProbeData(h *H, p *hrProbe) {
	tid, uid := h.newOrg("HR data probe", "GM", "GMD")
	ctx := ctxAs(tid, uid, "admin")
	emp, empErr := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Data", LastName: "Person", Email: "data@probe.test", Phone: "555-0100", DateOfBirth: "1990-01-01"})
	p.set("hr.data.identity", empErr == nil && emp.ID != "", "CreateEmployee err=%s", hrErr(empErr))
	dup, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Data", LastName: "Person", Email: "data@probe.test"})
	var emailRows int64
	_ = h.queryRowAs(tid, uid, `select count(*) from employees where tenant_id=$1 and lower(email)='data@probe.test'`, []any{tid}, &emailRows)
	p.set("hr.data.dup", dup.PossibleDuplicate, "duplicate row flagged=%v emailRows=%d", dup.PossibleDuplicate, emailRows)
	_, strictDupErr := h.hr.CreateEmployee(ctx, hr.CreateEmployeeInput{FirstName: "Data", LastName: "Other", Email: "data@probe.test", StrictUnique: true})
	p.set("hr.data.dup_reject", strictDupErr != nil && emailRows == 1, "strict duplicate employee err=%s rows=%d", hrErr(strictDupErr), emailRows)
	_ = h.hr.UpdateEmployeeRecord(ctx, emp.ID, map[string]any{"phone": "555-0199", "location": "Banjul"})
	rh, _ := h.hr.ListRoleHistory(ctx, emp.ID)
	var auditCount int64
	_ = h.queryRowAs(tid, uid, `select count(*) from audit_log where tenant_id=$1`, []any{tid}, &auditCount)
	p.set("hr.data.audit", len(rh) > 0 && auditCount > 0, "role_history=%d audit_log=%d", len(rh), auditCount)
	bankErr := h.hr.SetBank(ctx, emp.ID, "Data Person", "1234", "5678")
	got, _ := h.hr.GetEmployee(ctx, emp.ID)
	p.set("hr.data.mask", bankErr == nil && got.BankLast4 == "5678", "SetBank err=%s maskedLast4=%q", hrErr(bankErr), got.BankLast4)
	// Viewer read of employee list and sensitive reads.
	viewer := h.mkUser(tid, "viewer")
	_, _, vErr := h.hr.ListEmployees(ctxAs(tid, viewer, "viewer"), "", 50, 0)
	p.set("hr.data.viewer", vErr == nil, "viewer ListEmployees err=%s", hrErr(vErr))
	reads, readsErr := h.hr.ListSensitiveReads(ctx, emp.ID, 20)
	_, _ = h.hr.GetEmployee(ctx, emp.ID)
	reads2, _ := h.hr.ListSensitiveReads(ctx, emp.ID, 20)
	p.set("hr.data.sensitive_reads", readsErr == nil && len(reads2) >= len(reads), "sensitive read log rows=%d err=%s", len(reads2), hrErr(readsErr))
	// Tenant isolation.
	t2, u2 := h.newOrg("HR data other", "GM", "GMD")
	_, crossErr := h.hr.GetEmployee(ctxAs(t2, u2, "owner"), emp.ID)
	p.set("hr.data.isolation", crossErr != nil, "cross-tenant GetEmployee err=%s", hrErr(crossErr))
	// Agent guard on writes.
	agentUser := h.mkUser(tid, "manager")
	_, _ = h.createEmp(tid, agentUser, hr.CreateEmployeeInput{FirstName: "Agent", LastName: "Write"})
	aCtx := ctxAgent(tid, agentUser, "manager")
	_, agDirect := h.hr.CreateEmployee(aCtx, hr.CreateEmployeeInput{FirstName: "Agent", LastName: "Direct"})
	p.set("hr.data.agent", agDirect != nil, "agent CreateEmployee err=%s", hrErr(agDirect))
	// Reports.
	rep, repErr := h.hr.HRReports(ctx, 2026, "2026-06-01")
	p.set("hr.data.report", repErr == nil && rep.Headcount >= 1, "HRReports headcount=%d err=%s", rep.Headcount, hrErr(repErr))
	// Retention/legal hold/import/export support tables.
	var retTabs int64
	_ = h.queryRowAs(tid, uid, `select count(*) from information_schema.tables where table_name in ('hr_retention_policies','hr_legal_holds','hr_consent_records','hr_data_subject_requests','hr_exports','hr_import_batches')`, []any{}, &retTabs)
	p.set("hr.data.retention_tables", retTabs > 0, "HR retention/legal-hold/consent/DSR/import/export tables=%d", retTabs)
	var cols int64
	_ = h.queryRowAs(tid, uid, `select count(*) from information_schema.columns where table_name='employees' and column_name in ('retention_expiry','legal_hold','data_classification','consent_status')`, []any{}, &cols)
	p.set("hr.data.employee_cols", cols > 0, "employee privacy/retention columns=%d", cols)
	hrProbeAllGaps(h, p, tid, uid)
	p.ev("data probe tenant=%s employee=%v duplicateFlag=%v auditRows=%d sensitiveReads=%d retentionTables=%d", tid[:8], emp.ID != "", dup.PossibleDuplicate, auditCount, len(reads2), retTabs)
	_ = u2
}
