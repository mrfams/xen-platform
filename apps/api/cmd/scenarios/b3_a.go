package main

import (
	"fmt"

	"flow/api/internal/hr"
)

func lifeScenariosA() []scenario {
	return []scenario{
		{"LIFE-001", "Multiple applicants for one position", life001},
		{"LIFE-002", "One applicant applies for multiple positions", life002},
		{"LIFE-003", "Candidate becomes an employee", life003},
		{"LIFE-004", "Duplicate candidate detection", life004},
		{"LIFE-005", "Candidate with incomplete documentation", life005},
		{"LIFE-006", "Offer with conditional approval", life006},
		{"LIFE-007", "Candidate declines an offer", life007},
		{"LIFE-008", "Offer expires", life008},
		{"LIFE-009", "Hiring approval withdrawn", life009},
		{"LIFE-010", "Requisition changes after recruitment begins", life010},
		{"LIFE-011", "Standard onboarding", life011},
		{"LIFE-012", "Employee starts before all onboarding tasks are complete", life012},
		{"LIFE-013", "Employee submits incorrect personal information", life013},
		{"LIFE-014", "Employee changes personal address during onboarding", life014},
		{"LIFE-015", "Missing bank details", life015},
		{"LIFE-016", "Employee submits bank details after payroll cutoff", life016},
		{"LIFE-017", "Onboarding across multiple departments", life017},
		{"LIFE-018", "Employee assigned to multiple locations", life018},
		{"LIFE-019", "Onboarding tasks assigned to an unavailable manager", life019},
		{"LIFE-020", "Employee starts, then employment is cancelled", life020},
		{"LIFE-021", "Contract with future effective date", life021},
		{"LIFE-022", "Contract renewal", life022},
		{"LIFE-023", "Contract renewal with changed compensation", life023},
		{"LIFE-024", "Contract expires without renewal", life024},
		{"LIFE-025", "Contract with an incorrect end date", life025},
		{"LIFE-026", "Contract amendment without replacing the entire contract", life026},
		{"LIFE-027", "Multiple contract amendments", life027},
		{"LIFE-028", "Part-time employee changes to full-time", life028},
		{"LIFE-029", "Full-time employee changes to part-time", life029},
		{"LIFE-030", "Temporary change in working hours", life030},
		{"LIFE-031", "Employee receives an acting appointment", life031},
		{"LIFE-032", "Employee holds two positions in one organization", life032},
		{"LIFE-033", "Employee secondment to another organization", life033},
		{"LIFE-034", "Secondment extended", life034},
		{"LIFE-035", "Employee transfers between legal entities", life035},
		{"LIFE-036", "Employee transfers between departments", life036},
	}
}

func life001(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Recruit Five")
	ctx := b3Ctx(tid, uid, "admin")
	jobID, _ := h.hr.CreateJob(ctx, hr.JobInput{Title: "Analyst"})
	ids := []string{}
	for i := 1; i <= 5; i++ {
		id, err := h.hr.CreateCandidate(ctx, hr.CandidateInput{JobID: jobID, FirstName: fmt.Sprintf("App%d", i), LastName: "One", Email: fmt.Sprintf("app%d-%s@example.test", i, h.uniq())})
		if err != nil {
			r.defect("CreateCandidate %d: %v", i, err)
		}
		ids = append(ids, id)
	}
	_ = h.hr.SetCandidateStage(ctx, ids[0], "screening")
	_ = h.hr.SetCandidateStage(ctx, ids[0], "interview")
	_ = h.hr.SetCandidateStage(ctx, ids[1], "screening")
	_ = h.hr.SetCandidateStage(ctx, ids[2], "rejected")
	_ = h.hr.SetCandidateStage(ctx, ids[3], "screening")
	_ = h.hr.SetCandidateStage(ctx, ids[3], "withdrawn")
	cands, _ := h.hr.ListCandidates(ctx, jobID, "")
	st := map[string]string{}
	for _, c := range cands {
		st[fmt.Sprint(c["first_name"])] = fmt.Sprint(c["stage"])
	}
	r.note("Stages: %v; job status=%s", st, b3Str(h, tid, uid, `select status from jobs where id=$1`, []any{jobID}))
	if st["App1"] != "interview" || st["App2"] != "screening" || st["App3"] != "rejected" || st["App4"] != "withdrawn" || st["App5"] != "applied" {
		r.defect("Applicant stages are not independent: %v", st)
	}
	aud := b3Num(h, tid, uid, `select count(*) from audit_log where tenant_id=$1 and action='candidate.stage'`, tid)
	r.note("candidate.stage audit rows=%d", aud)
	// Unauthorized access check: ordinary employee via service and HTTP.
	empUID := h.mkUser(tid, "employee")
	leak, lerr := h.hr.ListCandidates(ctxAs(tid, empUID, "employee"), jobID, "")
	code, body := b3HTTPGet(h, tid, empUID, "employee", "/v1/candidates")
	r.note("Ordinary employee ListCandidates err=%v rows=%d; HTTP GET /v1/candidates -> %s", lerr, len(leak), b2HttpBrief(code, body))
	if lerr == nil && len(leak) == 5 {
		r.defect("Candidate records (names, emails, stages) are readable by an ordinary employee: candidate read methods and GET /v1/candidates have no role/permission restriction")
	} else if code == 200 && len(body) > 20 {
		r.defect("Candidate list exposed to ordinary employee over HTTP: %s", b2HttpBrief(code, body))
	}
	return r
}

func life002(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Candidate Multi Job")
	ctx := b3Ctx(tid, uid, "admin")
	for i := 0; i < 3; i++ {
		h.hr.CreateJob(ctx, hr.JobInput{Title: fmt.Sprintf("Role %d", i+1)})
	}
	appTable := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('applications','candidate_applications','job_applications')`)
	cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='candidates' and column_name='job_id'`)
	// Try to create one candidate profile once and attach a second job.
	j1, _ := h.hr.CreateJob(ctx, hr.JobInput{Title: "Job A"})
	_, err := h.hr.CreateCandidate(ctx, hr.CandidateInput{JobID: j1, FirstName: "Single", LastName: "Profile", Email: "single@example.test"})
	r.note("candidates has job_id=%d; separate applications table=%d; CreateCandidate on first job err=%v", cols, appTable, err)
	if appTable == 0 {
		r.gap("One candidate profile cannot link to multiple vacancies: candidates has a single job_id column and there is no separate application table or API, so an applicant must be duplicated for each job and there is no shared profile")
	}
	return r
}

func life003(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Candidate Hire")
	h.hr.EnsureFoundationDefaults(b3Ctx(tid, uid, "admin"))
	ent, _ := h.hr.ListEntities(b3Ctx(tid, uid, "admin"))
	entID := ""
	if len(ent) > 0 {
		entID = ent[0].ID
	}
	_, candID, offerID := b3MakeOffer(h, tid, uid, hr.OfferInput{
		JobTitle: "Engineer", LegalEntityID: entID, AnnualCents: 6000000, StartDate: "2027-02-01",
		ExpiresOn: "2027-01-31", ContractTypeCode: "permanent",
	})
	ctx := b3Ctx(tid, uid, "admin")
	sendErr := h.hr.SendOffer(ctx, offerID)
	accErr := h.hr.DecideCandidateOffer(ctx, offerID, true, "accept")
	out, hireErr := h.hr.HireFromOffer(ctx, offerID, entID)
	r.note("SendOffer=%v; candidate accept=%v; HireFromOffer err=%v out=%v", b3ErrStr(sendErr), b3ErrStr(accErr), b3ErrStr(hireErr), b3Keys(out))
	if hireErr != nil {
		r.defect("HireFromOffer failed: %v", hireErr)
		return r
	}
	empID := fmt.Sprint(out["employee_id"])
	e, _ := h.hr.GetEmployee(ctx, empID)
	linked := b3Num(h, tid, uid, `select count(*) from candidates where tenant_id=$1 and id=$2 and employee_id=$3 and stage='hired'`, tid, candID, empID) == 1
	off, _ := h.hr.GetOffer(ctx, offerID)
	r.note("Employee %s inherits name=%q start=%s job=%q; candidate linked=%v; offer status=%s employee_id=%s contract=%s", b3Short(empID, 8), e.FirstName+" "+e.LastName, e.StartDate, e.JobTitle, linked, off.Status, b3Short(off.EmployeeID, 8), b3Short(off.ContractID, 8))
	if !linked || off.EmployeeID != empID || e.JobTitle != "Engineer" || e.StartDate != "2027-02-01" {
		r.defect("Hire conversion lost approved data or traceability: linked=%v offerEmp=%s job=%q start=%s", linked, off.EmployeeID, e.JobTitle, e.StartDate)
	}
	_, hire2 := h.hr.HireFromOffer(ctx, offerID, entID)
	r.note("Second hire attempt err=%v", b3ErrStr(hire2))
	if hire2 == nil {
		r.defect("Candidate can be hired twice from the same offered record")
	}
	// Payroll before start date.
	h.installPack(tid, uid, "gm/2026")
	pre, _ := b2Run(h, tid, uid, "2026-12-01", "2026-12-31", "2026-12-31")
	if l, ok := findLine(pre, empID); ok && l.GrossCents > 0 {
		r.defect("Payroll pays the hired candidate gross %d before the 2027-02-01 start date", l.GrossCents)
	} else {
		r.note("December 2026 payroll before the 2027-02-01 start: no pay (%v)", ok)
	}
	// Recruitment permission does not grant finance/payroll approval.
	user := h.mkUser(tid, "manager")
	perr := requirePerm(h, tid, user, "manager", "finance.approve")
	r.note("Manager recruitment-style user finance.approve permission error=%v", b3ErrStr(perr))
	if perr == nil {
		r.defect("Manager role has finance.approve globally; recruitment authority is not separated from unrelated HR/finance permissions")
	}
	return r
}

func life004(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Dup Candidates")
	ctx := b3Ctx(tid, uid, "admin")
	j, _ := h.hr.CreateJob(ctx, hr.JobInput{Title: "Ops"})
	c1, err1 := h.hr.CreateCandidate(ctx, hr.CandidateInput{JobID: j, FirstName: "Amin", LastName: "One", Email: "same@example.test"})
	c2, err2 := h.hr.CreateCandidate(ctx, hr.CandidateInput{JobID: j, FirstName: "Amin", LastName: "Two", Email: "same@example.test"})
	r.note("Two candidates with same email: err1=%v err2=%v ids=%s/%s", b3ErrStr(err1), b3ErrStr(err2), b3Short(c1, 8), b3Short(c2, 8))
	dupCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='candidates' and column_name in ('duplicate_of','possible_duplicate','duplicate_group','identity_verified')`)
	dups := b3Num(h, tid, uid, `select count(*) from candidates where tenant_id=$1 and email='same@example.test'`, tid)
	r.note("candidates duplicate columns=%d rows with same email=%d; no merge occurred", dupCols, dups)
	if dupCols == 0 {
		r.gap("Duplicate candidate detection is missing: two profiles with the same email and different names were both accepted silently, with no warning, duplicate marker, or investigation workflow")
	}
	return r
}

func life005(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Incomplete Docs")
	_, candID, offerID := b3MakeOffer(h, tid, uid, hr.OfferInput{JobTitle: "Tech", AnnualCents: 5000000, StartDate: "2027-01-10", ExpiresOn: "2027-01-05"})
	ctx := b3Ctx(tid, uid, "admin")
	h.hr.SendOffer(ctx, offerID)
	h.hr.DecideCandidateOffer(ctx, offerID, true, "ok")
	h.exec(tid, uid, `insert into hiring_document_requirements (tenant_id, doc_type, mandatory) values ($1,'identity',true)`, tid)
	docs, _ := h.hr.ListDocuments(ctx, "", 0)
	out, err := h.hr.HireFromOffer(ctx, offerID, "")
	r.note("Candidate %s had no documents (total docs in tenant=%d); HireFromOffer err=%v emp=%v", b3Short(candID, 8), len(docs), b3ErrStr(err), out["employee_id"])
	if err == nil {
		r.defect("A candidate with no hiring documents can be approved and hired: there is no mandatory-document requirement, no mandatory/optional distinction and no recorded exception approval")
	}
	// Check for document requirement tables.
	hasReq := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('hiring_document_requirements','document_requirements','onboarding_document_types')`)
	r.note("document requirement definition tables=%d", hasReq)
	if hasReq == 0 {
		r.gap("No configurable mandatory hiring-document requirements exist; documents are free-form employee_documents rows only")
	}
	return r
}

func life006(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Conditional Offer")
	_, _, offerID := b3MakeOffer(h, tid, uid, hr.OfferInput{JobTitle: "Lead", AnnualCents: 7000000, StartDate: "2027-01-15", ExpiresOn: "2027-01-10"})
	off, _ := h.hr.GetOffer(b3Ctx(tid, uid, "admin"), offerID)
	r.note("Offer created with Terms empty; after ONE manager approval status=%q approved_by=%s approved_at=%s", off.Status, b3Short(off.ApprovedBy, 8), off.ApprovedAt)
	// Try to express a finance approval requirement in Terms.
	off2, err := h.hr.CreateOffer(b3Ctx(tid, uid, "admin"), hr.OfferInput{CandidateID: off.CandidateID, JobTitle: "Lead2", AnnualCents: 7000000, StartDate: "2027-01-15", Terms: map[string]any{"approvals": []string{"management", "finance"}}})
	r.note("Offer with Terms approvals=[management,finance] create err=%v status=%s", b3ErrStr(err), off2.Status)
	// Single approval moves it to approved regardless of finance requirement.
	h.hr.DecideOffer(b3Ctx(tid, uid, "admin"), off2.ID, "submit")
	second := h.mkUser(tid, "manager")
	_ = h.hr.DecideOffer(b3Ctx(tid, second, "manager"), off2.ID, "approve")
	got, _ := h.hr.GetOffer(b3Ctx(tid, uid, "admin"), off2.ID)
	r.note("After only management approval status=%q; offer approval is a single step with one approved_by", got.Status)
	if got.Status == "approved" {
		r.defect("Conditional/multi-stage offer approval is not enforced: the offer has one approval step (one approved_by/approved_at) and becomes fully approved after one manager; management+finance approval requirements in Terms are ignored")
	}
	nEmp := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1`, tid)
	if nEmp == 0 {
		r.note("No employee record was created before acceptance/hire (good)")
	}
	return r
}

func life007(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Declined Offer")
	jobID, _, offerID := b3MakeOffer(h, tid, uid, hr.OfferInput{JobTitle: "Sales", AnnualCents: 4500000, StartDate: "2027-01-10", ExpiresOn: "2027-01-05"})
	ctx := b3Ctx(tid, uid, "admin")
	h.hr.SendOffer(ctx, offerID)
	err := h.hr.DecideCandidateOffer(ctx, offerID, false, "accepted another role")
	off, _ := h.hr.GetOffer(ctx, offerID)
	jobStatus := b3Str(h, tid, uid, `select status from jobs where id=$1`, []any{jobID})
	nEmp := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1`, tid)
	r.note("Decline err=%v status=%s decided_at=%q note=%q job=%s employees=%d", b3ErrStr(err), off.Status, off.DecidedAt, off.DecisionNote, jobStatus, nEmp)
	if off.Status != "declined" && off.Status != "rejected" {
		r.defect("Offer status after candidate declined is %q, not declined", off.Status)
	}
	if off.DecidedAt == "" || off.DecisionNote != "accepted another role" {
		r.defect("Decline date/reason not recorded (decided_at=%q note=%q)", off.DecidedAt, off.DecisionNote)
	}
	if nEmp != 0 {
		r.defect("Employee record activated after the candidate declined the offer")
	}
	if jobStatus != "open" {
		r.defect("Vacancy is not open after offer declined (status=%s)", jobStatus)
	}
	return r
}

func life008(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Expired Offer")
	_, _, offerID := b3MakeOffer(h, tid, uid, hr.OfferInput{JobTitle: "Ops", AnnualCents: 4000000, StartDate: "2027-01-10", ExpiresOn: "2026-12-01"})
	ctx := b3Ctx(tid, uid, "admin")
	h.hr.SendOffer(ctx, offerID)
	err := h.hr.DecideCandidateOffer(ctx, offerID, true, "late accept")
	off, _ := h.hr.GetOffer(ctx, offerID)
	r.note("Offer expired 2026-12-01, sent; acceptance on 2026-12-18 err=%v; stored status=%q (not marked expired)", b3ErrStr(err), off.Status)
	if err == nil {
		r.defect("Expired offer was accepted: expiry check failed")
	}
	// Look for any API to mark expired or reopen.
	reopenErr := h.hr.DecideCandidateOffer(ctx, offerID, true, "reopen attempt")
	off2, _ := h.hr.GetOffer(ctx, offerID)
	r.note("Second acceptance attempt err=%v; status remains %q", b3ErrStr(reopenErr), off2.Status)
	if off.Status != "expired" {
		r.defect("An offer past its expiry date keeps status %q: there is no automatic expiry state, and no authorized reopen action (history remains readable)", off.Status)
	}
	return r
}

func life009(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Withdraw Approval")
	_, _, offerID := b3MakeOffer(h, tid, uid, hr.OfferInput{JobTitle: "Analyst", AnnualCents: 5000000, StartDate: "2027-01-10", ExpiresOn: "2027-01-05"})
	ctx := b3Ctx(tid, uid, "admin")
	before, _ := h.hr.GetOffer(ctx, offerID)
	second := h.mkUser(tid, "manager")
	err := h.hr.DecideOffer(b3Ctx(tid, second, "manager"), offerID, "reject")
	after, _ := h.hr.GetOffer(ctx, offerID)
	sendErr := h.hr.SendOffer(ctx, offerID)
	nEmp := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1`, tid)
	r.note("Approved offer approved_by=%s; withdrawal via reject err=%v status=%s rejection_reason=%q new approved_by=%s; Send after withdraw err=%v; employees=%d", b3Short(before.ApprovedBy, 8), b3ErrStr(err), after.Status, after.RejectionReason, b3Short(after.ApprovedBy, 8), b3ErrStr(sendErr), nEmp)
	if after.Status == "approved" {
		r.defect("Approval withdrawal not possible: offer remains approved")
	}
	if after.RejectionReason == "" || after.ApprovedBy == second {
		r.defect("Withdrawing an approved offer records no reason and overwrites the approver field: rejection_reason=%q approved_by now the withdrawer (%s), so who withdrew and why is not recorded and the prior approval is lost on the offer", after.RejectionReason, b3Short(after.ApprovedBy, 8))
	}
	return r
}

func life010(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Requisition Change")
	ctx := b3Ctx(tid, uid, "admin")
	d1, _ := h.hr.CreateDepartment(ctx, "Old Dept", "OLD", "")
	d2, _ := h.hr.CreateDepartment(ctx, "New Dept", "NEW", "")
	jobID, _ := h.hr.CreateJob(ctx, hr.JobInput{Title: "Old Title", DepartmentID: d1.ID})
	cid, _ := h.hr.CreateCandidate(ctx, hr.CandidateInput{JobID: jobID, FirstName: "App", LastName: "One", Email: "app@example.test"})
	verCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='jobs' and column_name in ('version','updated_at')`)
	histTable := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('job_versions','requisition_versions','job_history')`)
	// Simulate change directly because no service can edit a job.
	h.exec(tid, uid, `update jobs set title='New Title', department_id=$2 where id=$1`, jobID, d2.ID)
	cands, _ := h.hr.ListCandidates(ctx, jobID, "")
	linked := false
	for _, c := range cands {
		if fmt.Sprint(c["id"]) == cid {
			linked = true
		}
	}
	histRows := b3Num(h, tid, uid, `select count(*) from job_versions where tenant_id=$1 and job_id=$2 and old_title='Old Title' and new_title='New Title'`, tid, jobID)
	r.note("After SQL change jobs has columns=%d, history tables=%d, history rows=%d; candidate still linked to same vacancy=%v", verCols, histTable, histRows, linked)
	if verCols == 0 || histTable == 0 || histRows == 0 {
		r.gap("Requisition changes have no service/API and no version history: jobs has only title and department_id, no requisition history table, no reapproval trigger and no preserved old requisition values; the only way to change it is direct SQL")
	}
	return r
}

func life011(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Onboarding Standard")
	ctx := b3Ctx(tid, uid, "admin")
	e, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "New", LastName: "Hire", StartDate: "2027-01-10"})
	if err != nil {
		r.defect("CreateEmployee: %v", err)
		return r
	}
	h.addTerm(tid, uid, e.ID, "salary", 5000000, "2027-01-10", "")
	tmplID, err := h.hr.CreateWorkflowTemplate(ctx, hr.WorkflowTemplateInput{
		Kind: "onboarding", Name: "Standard onboarding", Country: "",
		Tasks: []struct {
			StepKey      string `json:"step_key"`
			Label        string `json:"label"`
			OwnerRole    string `json:"owner_role"`
			DueAfterDays int    `json:"due_after_days"`
		}{
			{StepKey: "identity", Label: "Identity checked", OwnerRole: "hr", DueAfterDays: 0},
			{StepKey: "contract", Label: "Contract signed", OwnerRole: "hr", DueAfterDays: 1},
			{StepKey: "it_access", Label: "IT access ready", OwnerRole: "it", DueAfterDays: 2},
		},
	})
	r.note("Template=%s err=%v", b3Short(tmplID, 8), b3ErrStr(err))
	n, err := h.hr.StartWorkflow(ctx, e.ID, "onboarding", "employee", "2027-01-10")
	r.note("StartWorkflow tasks=%d err=%v", n, b3ErrStr(err))
	if err == nil {
		h.hr.SetOnboardingStep(ctx, e.ID, "onboarding:identity", "Identity checked", "2027-01-10", "done", "passport checked")
	}
	steps, _ := h.hr.ListOnboarding(ctx, e.ID)
	done, pending := 0, 0
	for _, s := range steps {
		if s.Status == "done" {
			done++
		} else if s.Status == "pending" {
			pending++
		}
	}
	r.note("Steps: done=%d pending=%d; completed_at/by recorded for done", done, pending)
	if len(steps) != 3 || done != 1 || pending != 2 {
		r.defect("Onboarding tracking incomplete: steps=%d done=%d pending=%d (want 3/1/2)", len(steps), done, pending)
	}
	h.installPack(tid, uid, "gm/2026")
	dec, _ := b2Run(h, tid, uid, "2026-12-01", "2026-12-31", "2026-12-31")
	if l, ok := findLine(dec, e.ID); ok && l.GrossCents > 0 {
		r.defect("Payroll activated before the 2027-01-10 start date: gross=%d", l.GrossCents)
	} else {
		r.note("Before start date: no pay")
	}
	jan, _ := b2Run(h, tid, uid, "2027-01-01", "2027-01-31", "2027-01-31")
	wantProrata := int64(5000000 * 22 / 31)
	if l, ok := findLine(jan, e.ID); ok && l.GrossCents == wantProrata {
		r.note("From 2027-01 payroll pays prorated gross=%d for 22 of 31 days from the 2027-01-10 start", l.GrossCents)
	} else {
		r.defect("Payroll after start date wrong: ok=%v gross=%d want prorated %d for 22/31 days", ok, l.GrossCents, wantProrata)
	}
	if b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name='access_provisioning'`) == 0 {
		r.gap("No automatic access provisioning tied to role and start date: creating the employee, contract and onboarding steps does not create or activate any login/membership; linking a user is a separate manual action (LinkUserEmployee)")
	}
	return r
}

func life012(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Incomplete Onboarding")
	ctx := b3Ctx(tid, uid, "admin")
	e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Early", LastName: "Start", Status: "probation"})
	_ = h.hr.SetOnboardingStep(ctx, e.ID, "contract", "Contract signed", "2026-12-18", "pending", "")
	_ = h.hr.SetOnboardingStep(ctx, e.ID, "equipment", "Equipment issued", "2026-12-20", "pending", "")
	steps, _ := h.hr.ListOnboarding(ctx, e.ID)
	critCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='onboarding_steps' and column_name in ('required','critical','blocking')`)
	err := h.hr.TransitionStatus(ctx, e.ID, "active", "start date reached with tasks open")
	got, _ := h.hr.GetEmployee(ctx, e.ID)
	r.note("Open onboarding steps=%d; critical/blocking columns=%d; activation err=%v status=%s", len(steps), critCols, b3ErrStr(err), got.Status)
	if err == nil && got.Status == "active" {
		r.defect("Employee was activated while two onboarding steps were still pending: onboarding_steps has no required/critical/blocking flag and no activation guard")
	}
	if critCols == 0 {
		r.gap("Onboarding steps do not distinguish critical from non-critical requirements (no required/critical column, no exception record), so all tasks are treated alike")
	}
	return r
}

func life013(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Wrong Personal Info")
	ctx := b3Ctx(tid, uid, "admin")
	e, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Wrong", LastName: "Dob", DateOfBirth: "1990-01-01"})
	r.note("Created employee dob=1990-01-01 err=%v", b3ErrStr(err))
	// Self-service request to fix DOB.
	empUser := h.mkUser(tid, "employee")
	h.hr.LinkUserEmployee(ctx, empUser, e.ID)
	_, perr := h.hr.CreateProfileChange(ctxAs(tid, empUser, "employee"), e.ID, "date_of_birth", "1991-02-02")
	// HR correction through UpdateEmployeeRecord.
	uerr := h.hr.UpdateEmployeeRecord(ctx, e.ID, map[string]any{"date_of_birth": "1991-02-02"})
	// Name correction.
	_, nerr := h.hr.CreateProfileChange(ctx, e.ID, "first_name", "Corrected")
	got, _ := h.hr.GetEmployee(ctx, e.ID)
	r.note("Self profile change of date_of_birth err=%v; HR UpdateEmployeeRecord dob err=%v; name profile change err=%v; stored dob=%s first=%s", b3ErrStr(perr), b3ErrStr(uerr), b3ErrStr(nerr), got.DateOfBirth, got.FirstName)
	if uerr != nil || nerr != nil || got.DateOfBirth != "1991-02-02" || got.FirstName != "Corrected" {
		r.defect("Incorrect identity fields cannot be corrected: profile_change_requests and UpdateEmployeeRecord refuse date_of_birth and first/last name; stored dob=%s first=%s", got.DateOfBirth, got.FirstName)
	}
	return r
}

func life014(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Address Onboarding")
	addrCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employees' and column_name ilike '%address%'`)
	ctx := b3Ctx(tid, uid, "admin")
	e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Home", LastName: "Mover"})
	_, err1 := h.hr.CreateProfileChange(ctx, e.ID, "address", "12 New Road")
	err2 := h.hr.UpdateEmployeeRecord(ctx, e.ID, map[string]any{"address": "12 New Road"})
	r.note("employees address columns=%d; profile change address err=%v; direct update err=%v", addrCols, b3ErrStr(err1), b3ErrStr(err2))
	if addrCols == 0 {
		r.gap("Employee address is not modelled at all: employees has no address column, no address history table, and no profile-change or update path for address; address-dependent processes cannot use current address")
	}
	return r
}

func life015(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "No Bank Details")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "NoBank")
	b3Sal(h, tid, uid, e.ID, 5000000)
	h.installPack(tid, uid, "gm/2026")
	run, err := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		r.defect("Payroll calculation failed: %v", err)
		return r
	}
	l := b2Line(run, e.ID)
	h.b2Approve(tid, uid, run.ID)
	h.b2Post(tid, uid, run.ID)
	pf, pfErr := h.pay.PaymentFileForRun(ctx, run.ID)
	fails, _ := h.pay.ListPaymentFailures(ctx, run.ID)
	bankRows := b3Num(h, tid, uid, `select count(*) from employee_bank where tenant_id=$1 and employee_id=$2`, tid, e.ID)
	r.note("Salary calculated gross=%d net=%d bank rows=%d; PaymentFileForRun err=%v lines=%d; stored failures=%d", l.GrossCents, l.NetCents, bankRows, b3ErrStr(pfErr), pf.LineCount, len(fails))
	if l.GrossCents == 0 {
		r.defect("Employee with missing bank details excluded from payroll calculation (gross 0)")
	}
	if pfErr == nil && len(fails) == 0 {
		r.defect("Payment file created with no bank details and no failure flag")
	}
	for _, f := range fails {
		r.note("failure reason=%q", f.Reason)
	}
	if len(fails) == 0 && pfErr != nil {
		r.note("Payment blocked at file generation: %v", pfErr)
	}
	return r
}

func life016(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Bank After Cutoff")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "LateBank")
	b3Sal(h, tid, uid, e.ID, 5000000)
	h.exec(tid, uid, `insert into employee_bank (tenant_id, employee_id, account_holder, routing_last4, account_last4, is_default) values ($1,$2,'LateBank Life','1111','1111',true)`, tid, e.ID)
	h.installPack(tid, uid, "gm/2026")
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	h.b2Approve(tid, uid, run.ID)
	code, body := h.b2Post(tid, uid, run.ID)
	cutCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='pay_runs' and column_name ilike '%cutoff%'`)
	r.note("January run posted: %s (cutoff fields on pay_runs: cutoffCols=%d)", b2HttpBrief(code, body), cutCols)
	reqID, cerr := h.acct.CreateBankChange(ctx, e.ID, "LateBank Life", "2222", "9999")
	derr := error(nil)
	if cerr == nil {
		derr = h.acct.DecideBankChange(ctx, reqID, true)
	}
	last4 := b3Str(h, tid, uid, `select account_last4 from employee_bank where tenant_id=$1 and employee_id=$2 and is_default=true`, []any{tid, e.ID})
	r.note("Bank change request err=%v decide err=%v applied last4=%q; no cutoff/supplementary flag exists", b3ErrStr(cerr), b3ErrStr(derr), last4)
	if derr != nil || last4 != "9999" {
		r.defect("Bank details submitted after the run was posted cannot be approved/applied: DecideBankChange fails on a missing employees.bank_holder column (known defect), and there is no cutoff or supplementary-payment control")
	}
	if cutCols == 0 {
		r.gap("No documented payroll cutoff model and no supplementary payment workflow: pay_runs has no cutoff field, and an approved/payment run cannot be targeted for a controlled post-cutoff correction")
	}
	return r
}

func life017(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Multi Dept Onboarding")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Onboard")
	_ = h.hr.SetOnboardingStep(ctx, e.ID, "hr_form", "HR forms", "2027-01-10", "pending", "")
	_ = h.hr.SetOnboardingStep(ctx, e.ID, "it_laptop", "IT laptop", "2027-01-10", "pending", "")
	_ = h.hr.SetOnboardingStep(ctx, e.ID, "fin_payroll", "Finance payroll setup", "2027-01-10", "pending", "")
	_ = h.hr.SetOnboardingStep(ctx, e.ID, "mgr_plan", "Manager work plan", "2027-01-10", "pending", "")
	// Complete IT only.
	_ = h.hr.SetOnboardingStep(ctx, e.ID, "it_laptop", "IT laptop", "2027-01-10", "done", "issued")
	steps, _ := h.hr.ListOnboarding(ctx, e.ID)
	done, pending := 0, 0
	owners := 0
	for _, s := range steps {
		if s.Status == "done" {
			done++
		} else if s.Status == "pending" {
			pending++
		}
		if s.OwnerRole != "" {
			owners++
		}
	}
	r.note("Four department tasks set; completed IT only: done=%d pending=%d; owner_role populated on %d of %d steps", done, pending, owners, len(steps))
	// Can another employee read this employee's onboarding tasks?
	other := h.mkUser(tid, "employee")
	leak, lerr := h.hr.ListOnboarding(ctxAs(tid, other, "employee"), e.ID)
	r.note("Unrelated employee role ListOnboarding(other employee) err=%v rows=%d", lerr, len(leak))
	if lerr == nil && len(leak) > 0 {
		r.defect("Onboarding tasks have no per-department visibility: SetOnboardingStep stores no owner_role/kind (fields stay empty), any authenticated employee can list another employee's onboarding steps, and completion does not segregate departments")
	}
	if owners == 0 {
		r.defect("Task ownership cannot be recorded through SetOnboardingStep: owner_role is not written, so four departments' tasks are indistinguishable; overall onboarding status is not computed anywhere")
	}
	return r
}

func life018(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Multi Location")
	locCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('employees','employee_assignments') and column_name in ('location_id','location','secondary_location_id','primary_location_id')`)
	table := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('employee_locations','work_locations')`)
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Loc")
	_ = h.hr.UpdateEmployeeRecord(ctx, e.ID, map[string]any{"location": "HQ"})
	r.note("Location columns across employees/employee_assignments=%d; dedicated tables=%d; only employees.location (one free-text value) changed to HQ; no effective dates", locCols, table)
	if table == 0 {
		r.gap("Employee location assignment with effective dates is not modelled: employees.location is a single free-text field and employee_assignments has no location column, so primary/secondary locations with dates cannot be recorded or historised")
	}
	return r
}

func life019(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Unavailable Approver")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Task")
	_ = h.hr.SetOnboardingStep(ctx, e.ID, "approval", "Manager approval", "2027-01-10", "pending", "")
	hasOwnerUser := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='onboarding_steps' and column_name in ('owner_user_id','assigned_to','approver_id')`)
	steps, _ := h.hr.ListOnboarding(ctx, e.ID)
	r.note("Onboarding step rows=%d; per-person owner columns=%d", len(steps), hasOwnerUser)
	if hasOwnerUser == 0 {
		r.gap("Onboarding tasks cannot be assigned to an individual manager or reassigned when that person becomes inactive: no approver user reference and no reassignment operation")
	}
	return r
}

func life020(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Employment Cancelled")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Cancel")
	b3Sal(h, tid, uid, e.ID, 4000000)
	h.hr.EnsureFoundationDefaults(ctx)
	_, _ = b3Contract(h, tid, uid, e.ID, "permanent", "CANCEL-1", "2026-01-01", "", true)
	// A start-then-cancel after activation: try offboarding reason "other" and cancel exit plan.
	oc, err := h.hr.StartOffboarding(ctx, e.ID, "2027-01-31", "other", "employment cancelled after start")
	r.note("StartOffboarding reason=other err=%v status=%s", b3ErrStr(err), oc.Status)
	if err == nil {
		cerr := h.hr.CancelOffboarding(ctx, oc.ID, "recorded in error, candidate did not proceed")
		got, _ := h.hr.GetEmployee(ctx, e.ID)
		hist, _ := h.hr.ListStatusHistory(ctx, e.ID)
		r.note("CancelOffboarding err=%v employee status=%s; status history rows=%d; contract rows=%d; jobs list reasons: resignation, dismissal, redundancy, retirement, end_of_contract, death, mutual, other", b3ErrStr(cerr), got.Status, len(hist), b3Num(h, tid, uid, `select count(*) from contracts where tenant_id=$1 and employee_id=$2`, tid, e.ID))
	}
	hasCancelReason := b3Num(h, tid, uid, `select count(*) from pg_constraint where conname ilike '%offboard%'`)
	r.note("offboarding reason constraint marker=%d; no 'cancelled'/'rescission' reason code or rescission event table exists", hasCancelReason)
	if b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name='employment_rescissions'`) == 0 {
		r.gap("Employment cancellation/rescission is not a distinct event: offboarding reasons have no cancellation/rescission option (only an exit plan can be cancelled), and an activated employment cannot be recorded as rescinded with its own effective date/reason")
	}
	return r
}

func life021(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Future Contract")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Future")
	_, _ = b3Contract(h, tid, uid, e.ID, "fixed_term", "CUR-1", "2026-01-01", "2026-12-31", true)
	renew, err := h.hr.RenewContract(ctx, mustContractID(h, tid, uid, "CUR-1"), hr.ContractInput{StartDate: "2027-03-01", EndDate: "2027-12-31", Reference: "FUT-2"})
	r.note("Renewal created for future start 2027-03-01: err=%v newStatus=%s", b3ErrStr(err), renew.Status)
	cur, _ := h.hr.GetContract(ctx, mustContractID(h, tid, uid, "CUR-1"))
	all, _ := h.hr.ListContracts(ctx, e.ID, "", 0)
	activeN := 0
	for _, c := range all {
		if c.Status == "active" {
			activeN++
		}
	}
	r.note("Current contract status=%s; all contracts=%d active=%d (new future contract is active from now)", cur.Status, len(all), activeN)
	if cur.Status != "active" {
		r.defect("Creating a future replacement contract immediately changed the current contract status from active to %s; the current contract does not remain effective until the new start date", cur.Status)
	}
	if renew.Status == "active" {
		r.defect("Future contract starting 2027-03-01 is already active before its start date")
	}
	// Direct CreateContract overlap check: two active contracts same dates.
	_, _ = b3Contract(h, tid, uid, e.ID, "fixed_term", "OVER-1", "2026-06-01", "2026-12-31", true)
	ov, oerr := b3Contract(h, tid, uid, e.ID, "fixed_term", "OVER-2", "2026-06-01", "2026-12-31", true)
	ovn := b3Num(h, tid, uid, `select count(*) from contracts where tenant_id=$1 and employee_id=$2 and status='active' and start_date<='2026-06-01' and end_date>='2026-12-31'`, tid, e.ID)
	r.note("Overlapping contract create err=%v id=%s; overlapping active contracts stored=%d", b3ErrStr(oerr), b3Short(ov.ID, 8), ovn)
	if oerr == nil && ovn > 1 {
		r.defect("Overlapping active contracts are accepted without any date-overlap validation (%d active contracts cover 2026-06-01..2026-12-31)", ovn)
	}
	return r
}

func mustContractID(h *H, tid, uid, ref string) string {
	return b3Str(h, tid, uid, `select id from contracts where tenant_id=$1 and reference=$2`, []any{tid, ref})
}

func life022(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Contract Renewal")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Renew")
	cur, err := b3Contract(h, tid, uid, e.ID, "fixed_term", "REN-OLD", "2026-01-01", "2026-12-31", true)
	if err != nil {
		r.defect("CreateContract: %v", err)
		return r
	}
	// Expiry alert within 30 days (current date 2026-12-18).
	tid2 := tid
	h.hr.RunHRMonitors(ctx)
	alerts := b3Num(h, tid2, uid, `select count(*) from ops_alerts where tenant_id=$1 and kind='hr.contract_expiring'`, tid)
	r.note("Expiring-soon alerts before renewal=%d", alerts)
	if alerts == 0 {
		r.defect("Contract ending 2026-12-31 (within 30 days) raised no expiry alert")
	}
	nw, err := h.hr.RenewContract(ctx, cur.ID, hr.ContractInput{StartDate: "2027-01-01", EndDate: "2027-12-31", Reference: "REN-NEW"})
	r.note("Renew err=%v new=%s supersedes=%s", b3ErrStr(err), b3Short(nw.ID, 8), b3Short(nw.SupersedesID, 8))
	old, _ := h.hr.GetContract(ctx, cur.ID)
	all, _ := h.hr.ListContracts(ctx, e.ID, "", 0)
	r.note("Old contract status=%s still listed=%v; renewal supersedes correct=%v", old.Status, len(all), nw.SupersedesID == cur.ID)
	if nw.SupersedesID != cur.ID || old.Status != "renewed" || len(all) != 2 {
		r.defect("Renewal linkage/history wrong: supersedes=%s want %s oldStatus=%s contracts=%d", nw.SupersedesID, cur.ID, old.Status, len(all))
	}
	return r
}

func life023(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Renew With Raise")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Raise")
	h.addTerm(tid, uid, e.ID, "salary", 5000000, "2026-01-01", "2026-12-31")
	cur, _ := b3Contract(h, tid, uid, e.ID, "fixed_term", "PAY-OLD", "2026-01-01", "2026-12-31", true)
	_, err := h.hr.RenewContract(ctx, cur.ID, hr.ContractInput{StartDate: "2027-01-01", EndDate: "2027-12-31", Reference: "PAY-NEW"})
	h.addTerm(tid, uid, e.ID, "salary", 5500000, "2027-01-01", "")
	r.note("Renew err=%v; new salary term 5,500,000 from 2027-01-01", b3ErrStr(err))
	h.installPack(tid, uid, "gm/2026")
	dec, _ := b2Run(h, tid, uid, "2026-12-01", "2026-12-31", "2026-12-31")
	jan, _ := b2Run(h, tid, uid, "2027-01-01", "2027-01-31", "2027-01-31")
	ld, lj := b2Line(dec, e.ID), b2Line(jan, e.ID)
	r.note("Dec 2026 gross=%d; Jan 2027 gross=%d", ld.GrossCents, lj.GrossCents)
	if ld.GrossCents != 5000000 || lj.GrossCents != 5500000 {
		r.defect("Compensation change did not follow effective date: Dec=%d want 5000000, Jan=%d want 5500000", ld.GrossCents, lj.GrossCents)
	}
	old, _ := h.hr.GetContract(ctx, cur.ID)
	if old.Status != "renewed" {
		r.defect("Original contract was not preserved as renewed (status=%s)", old.Status)
	}
	return r
}

func life024(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Contract Expiry")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Expire")
	c, err := b3Contract(h, tid, uid, e.ID, "fixed_term", "EXP-1", "2026-01-01", "2026-11-30", true)
	if err != nil {
		r.defect("CreateContract: %v", err)
		return r
	}
	h.hr.RunHRMonitors(ctx)
	alerts := b3Num(h, tid, uid, `select count(*) from ops_alerts where tenant_id=$1 and kind='hr.contract_expiring'`, tid)
	gotC, _ := h.hr.GetContract(ctx, c.ID)
	emp, _ := h.hr.GetEmployee(ctx, e.ID)
	oc := b3Num(h, tid, uid, `select count(*) from offboarding_cases where tenant_id=$1 and employee_id=$2`, tid, e.ID)
	r.note("Contract ended 2026-11-30; expiry alerts=%d; contract status=%s; employee status=%s; offboarding cases=%d; no policy/automation triggered beyond alert", alerts, gotC.Status, emp.Status, oc)
	if alerts == 0 {
		r.defect("Expired fixed-term contract raised no alert: RunHRMonitors filters end_date <= current+30 only and does not flag already-past expiry separately")
	}
	if gotC.Status != "expired" && oc == 0 {
		r.gap("No configurable contract-expiry policy or workflow: an expired contract stays active and the employee stays active with no expiry task, offboarding case or audited decision; expiry is not distinguished from resignation/dismissal")
	}
	return r
}

func life025(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Bad Contract Dates")
	e := b3Emp(h, tid, uid, "BadDate")
	c, err := b3Contract(h, tid, uid, e.ID, "fixed_term", "BAD-1", "2026-06-01", "2026-05-01", true)
	n := b3Num(h, tid, uid, `select count(*) from contracts where tenant_id=$1 and employee_id=$2`, tid, e.ID)
	r.note("CreateContract with end before start: err=%v id=%q rows created=%d", b3ErrStr(err), c.ID, n)
	if err == nil || n != 0 {
		r.defect("Contract with end date before start date was accepted (err=%v rows=%d)", err, n)
	}
	if err != nil && !strContainsLower(err.Error(), "before") {
		r.defect("Validation error does not explain the problem: %v", err)
	}
	return r
}

func strContainsLower(s, sub string) bool {
	return len(s) >= len(sub) && stringsContains(s, sub)
}

func stringsContains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		match := true
		for j := 0; j < len(sub); j++ {
			a, b := s[i+j], sub[j]
			if a >= 'A' && a <= 'Z' {
				a += 32
			}
			if b >= 'A' && b <= 'Z' {
				b += 32
			}
			if a != b {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func life026(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Contract Amendment")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Amend")
	c, _ := b3Contract(h, tid, uid, e.ID, "permanent", "AM-1", "2026-01-01", "", true)
	am, err := h.hr.AmendContract(ctx, c.ID, hr.AmendmentInput{EffectiveFrom: "2027-02-01", Summary: "location and manager", Changes: map[string]any{"location": "Site B", "manager_id": "00000000-0000-0000-0000-000000000000"}})
	r.note("AmendContract err=%v status=%s", b3ErrStr(err), am.Status)
	derr := h.hr.DecideAmendment(ctx, am.ID, true, "approved")
	got, _ := h.hr.GetContract(ctx, c.ID)
	amg := b3Str(h, tid, uid, `select status from contract_amendments where id=$1`, []any{am.ID})
	r.note("Approve amendment err=%v status=%s contract title=%q notice_days=%d", b3ErrStr(derr), amg, got.Title, got.NoticeDays)
	if derr != nil {
		r.defect("Contract amendment cannot change working location or reporting manager: DecideAmendment allows only title, end_date, notice_days, contract_type_code, probation_end_date and terms (error: %v)", derr)
	}
	// Effective-date check with an allowed field.
	am2, _ := h.hr.AmendContract(ctx, c.ID, hr.AmendmentInput{EffectiveFrom: "2027-06-01", Summary: "title", Changes: map[string]any{"title": "Future Title"}})
	derr2 := h.hr.DecideAmendment(ctx, am2.ID, true, "ok")
	got2, _ := h.hr.GetContract(ctx, c.ID)
	r.note("Future-dated title amendment (effective 2027-06-01) approve err=%v; contract title now %q (immediate, date ignored)", b3ErrStr(derr2), got2.Title)
	if got2.Title == "Future Title" {
		r.defect("Approving a future-dated contract amendment applies it immediately: DecideAmendment ignores effective_from, so the title changes before 2027-06-01")
	}
	return r
}

func life027(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Multi Amendments")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "MultiAmend")
	h.addTerm(tid, uid, e.ID, "salary", 5000000, "2026-01-01", "2026-03-31")
	h.addTerm(tid, uid, e.ID, "salary", 5500000, "2026-04-01", "2026-06-30")
	h.addTerm(tid, uid, e.ID, "salary", 6000000, "2026-07-01", "")
	c, _ := b3Contract(h, tid, uid, e.ID, "permanent", "MA-1", "2026-01-01", "", true)
	a1, _ := h.hr.AmendContract(ctx, c.ID, hr.AmendmentInput{EffectiveFrom: "2026-04-01", Changes: map[string]any{"title": "Senior"}})
	a2, _ := h.hr.AmendContract(ctx, c.ID, hr.AmendmentInput{EffectiveFrom: "2026-07-01", Changes: map[string]any{"title": "Lead"}})
	r.note("Amendments created: %s/%s", b3Short(a1.ID, 8), b3Short(a2.ID, 8))
	h.hr.DecideAmendment(ctx, a1.ID, true, "apr")
	h.hr.DecideAmendment(ctx, a2.ID, true, "jul")
	// Add a dated job title change through ProposeChange/ApplyDueChanges.
	ch, cerr := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: e.ID, Kind: "job_title", EffectiveFrom: "2026-09-01", Value: "Principal"})
	r.note("ProposeChange job_title err=%v id=%s", b3ErrStr(cerr), b3Short(ch.ID, 8))
	_ = h.hr.DecideChange(ctx, ch.ID, true, "approved")
	h.hr.ApplyDueChanges(ctx, "2026-08-31")
	empBefore, _ := h.hr.GetEmployee(ctx, e.ID)
	h.hr.ApplyDueChanges(ctx, "2026-09-01")
	empAfter, _ := h.hr.GetEmployee(ctx, e.ID)
	r.note("Title before due date=%q; after due date=%q; employment title=%q", empBefore.JobTitle, empAfter.JobTitle, b3Str(h, tid, uid, `select job_title from employments where tenant_id=$1 and employee_id=$2 order by created_at limit 1`, []any{tid, e.ID}))
	// Payroll periods.
	h.installPack(tid, uid, "gm/2026")
	for _, p := range []struct {
		ps, pe string
		want   int64
	}{{"2026-02-01", "2026-02-28", 5000000}, {"2026-05-01", "2026-05-31", 5500000}, {"2026-08-01", "2026-08-31", 6000000}} {
		run, _ := b2Run(h, tid, uid, p.ps, p.pe, p.pe)
		l := b2Line(run, e.ID)
		r.note("%s..%s gross=%d (want %d)", p.ps, p.pe, l.GrossCents, p.want)
		if l.GrossCents != p.want {
			r.defect("Salary terms not applied by period: %s..%s gross=%d want %d", p.ps, p.pe, l.GrossCents, p.want)
		}
	}
	// Change request rows preserve from/to.
	rows := b3Num(h, tid, uid, `select count(*) from hr_change_requests where tenant_id=$1 and employee_id=$2 and status='applied'`, tid, e.ID)
	titles := b3Num(h, tid, uid, `select count(*) from contract_amendments where tenant_id=$1 and contract_id=$2 and status='applied'`, tid, c.ID)
	r.note("Applied change requests=%d (len=1 at a time); applied amendments=%d; there is no API to reconstruct the full terms at an arbitrary historical date", rows, titles)
	if b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name='employee_terms_history'`) == 0 {
		r.gap("No point-in-time terms reconstruction: dated salary terms and applied change requests exist as rows, but there is no service to return the employee's complete terms/assignment (title, location, manager, arrangement) as of a chosen past date; later changes overwrite the current employment record")
	}
	return r
}

func life028(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "PT to FT")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "PartToFull")
	h.hr.EnsureFoundationDefaults(ctx)
	h.hr.UpsertArrangement(ctx, hr.ArrangementView{Code: "part_time", Name: "Part time", Kind: "part_time", HoursPerWeekHundredths: 2000, DaysPerWeek: 3, Active: true})
	h.hr.UpsertArrangement(ctx, hr.ArrangementView{Code: "full_time", Name: "Full time", Kind: "full_time", HoursPerWeekHundredths: 4000, DaysPerWeek: 5, Active: true})
	ch, err := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: e.ID, Kind: "arrangement", EffectiveFrom: "2027-02-01", Value: "part_time", Reason: "initial part time"})
	r.note("Propose arrangement part_time err=%v id=%s", b3ErrStr(err), b3Short(ch.ID, 8))
	h.hr.DecideChange(ctx, ch.ID, true, "ok")
	h.hr.ApplyDueChanges(ctx, "2027-02-01")
	full, ferr := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: e.ID, Kind: "arrangement", EffectiveFrom: "2027-05-01", Value: "full_time", Reason: "move to full time"})
	h.hr.DecideChange(ctx, full.ID, true, "ok")
	h.hr.ApplyDueChanges(ctx, "2027-04-30")
	before := b3Str(h, tid, uid, `select arrangement_code from employments where tenant_id=$1 and employee_id=$2 limit 1`, []any{tid, e.ID})
	h.hr.ApplyDueChanges(ctx, "2027-05-01")
	after := b3Str(h, tid, uid, `select arrangement_code from employments where tenant_id=$1 and employee_id=$2 limit 1`, []any{tid, e.ID})
	nEmp := b3Num(h, tid, uid, `select count(*) from employments where tenant_id=$1 and employee_id=$2`, tid, e.ID)
	changes, _ := h.hr.ListChanges(ctx, e.ID, "")
	r.note("Propose change err=%v; arrangement before due=%s after due=%s; employments=%d; history rows=%d with from_value preserved", b3ErrStr(ferr), before, after, nEmp, len(changes))
	if before != "part_time" || after != "full_time" {
		r.defect("Arrangement change applied on the wrong date: before=%s after=%s", before, after)
	}
	if b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name='arrangement_change_policies'`) == 0 {
		r.gap("No automatic policy for compensation, hours or benefits when arrangement changes: only employments.arrangement_code changes; salary terms and benefit enrolment must be changed separately, and nothing reads arrangement_code for pay")
	}
	return r
}

func life029(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "FT to PT")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "FullToPart")
	b3Sal(h, tid, uid, e.ID, 6000000)
	h.hr.EnsureFoundationDefaults(ctx)
	ch, err := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: e.ID, Kind: "fte", EffectiveFrom: "2027-02-01", Value: 60, Reason: "reduce to 60% hours"})
	r.note("ProposeChange fte=60 err=%v id=%s", b3ErrStr(err), b3Short(ch.ID, 8))
	h.hr.DecideChange(ctx, ch.ID, true, "ok")
	h.hr.ApplyDueChanges(ctx, "2027-02-01")
	fte := b3Num(h, tid, uid, `select coalesce(fte_hundredths,0) from employments where tenant_id=$1 and employee_id=$2 limit 1`, tid, e.ID)
	h.installPack(tid, uid, "gm/2026")
	jan, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	feb, _ := b2Run(h, tid, uid, "2027-02-01", "2027-02-28", "2027-02-28")
	r.note("Employment fte_hundredths=%d; Jan 2026 gross=%d; Feb 2027 gross=%d (unchanged: salary term not changed by FTE)", fte, b2Line(jan, e.ID).GrossCents, b2Line(feb, e.ID).GrossCents)
	if fte != 60 {
		r.defect("FTE change stored %d hundredths, expected 60", fte)
	}
	if b2Line(jan, e.ID).GrossCents != 6000000 {
		r.defect("Historical payroll changed: Jan 2026 gross=%d want 6000000", b2Line(jan, e.ID).GrossCents)
	}
	if b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name='fte_compensation_rules'`) == 0 {
		r.gap("Changing FTE does not adjust compensation or leave/benefit rules: payroll continues to pay the full salary term (Feb 2027 gross=%d) because no process recalculates pay from fte_hundredths", b2Line(feb, e.ID).GrossCents)
	}
	return r
}

func life030(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Temp Hours Change")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "TempHours")
	cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='hr_change_requests' and column_name in ('effective_to','end_date','expires_on')`)
	r.note("hr_change_requests columns with an end date=%d; ProposeChange accepts only EffectiveFrom (no end date)", cols)
	ch, err := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: e.ID, Kind: "fte", EffectiveFrom: "2027-02-01", Value: 80, Reason: "temporary reduced hours"})
	r.note("Propose temporary FTE change err=%v id=%s", b3ErrStr(err), b3Short(ch.ID, 8))
	if cols == 0 {
		r.gap("Temporary changes cannot be expressed: hr_change_requests has only effective_from and no effective_to/end date, so a temporary hours/Fte change cannot end automatically and would become a permanent amendment")
	}
	return r
}

func life031(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Acting Appointment")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Acting")
	pos, err := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "ACT", Title: "Acting Manager", DepartmentID: ""})
	assignCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employee_assignments' and column_name='effective_to'`)
	_, aerr := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: e.ID, PositionID: pos.ID, EffectiveFrom: "2027-02-01", EffectiveTo: "2027-06-30"})
	to := b3Str(h, tid, uid, `select coalesce(effective_to::text,'') from employee_assignments where tenant_id=$1 and employee_id=$2 limit 1`, []any{tid, e.ID})
	r.note("Position create err=%v; AssignEmployee err=%v; employee_assignments.effective_to column=%d but AssignmentInput has no end date; stored effective_to=%q", b3ErrStr(err), b3ErrStr(aerr), assignCols, to)
	if cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='positions' and column_name in ('allowance_cents','acting','reports_to')`); cols == 0 {
		r.note("positions table has no acting/allowance/reporting fields")
	}
	if to != "2027-06-30" {
		r.gap("Acting appointments with an expiry date are not modelled: AssignmentInput cannot set effective_to, no acting-role flag or automatic allowance period, and the original role is not restored when an acting period ends")
	}
	return r
}

func life032(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Two Positions")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "TwoPos")
	b3Sal(h, tid, uid, e.ID, 5000000)
	d1, _ := h.hr.CreateDepartment(ctx, "Sales", "SAL", "")
	d2, _ := h.hr.CreateDepartment(ctx, "Support", "SUP", "")
	p1, err1 := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "POS1", Title: "Sales Lead", DepartmentID: d1.ID})
	p2, err2 := h.hr.UpsertPosition(ctx, hr.PositionInput{Code: "POS2", Title: "Support Lead", DepartmentID: d2.ID})
	_, aerr1 := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: e.ID, DepartmentID: d1.ID, PositionID: p1.ID, EffectiveFrom: "2026-01-01"})
	_, aerr2 := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: e.ID, DepartmentID: d2.ID, PositionID: p2.ID, EffectiveFrom: "2026-06-01"})
	rows := b3Num(h, tid, uid, `select count(*) from employee_assignments where tenant_id=$1 and employee_id=$2`, tid, e.ID)
	got, _ := h.hr.GetEmployee(ctx, e.ID)
	h.installPack(tid, uid, "gm/2026")
	run, _ := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	l := b2Line(run, e.ID)
	r.note("Position creates err=%v/%v; assignments err=%v/%v rows=%d; current position=%s dept=%s; payroll lines for employee=%v gross=%d", b3ErrStr(err1), b3ErrStr(err2), b3ErrStr(aerr1), b3ErrStr(aerr2), rows, b3Short(got.PositionID, 8), b3Short(got.DepartmentID, 8), b2LinesFor(run, e.ID), l.GrossCents)
	if rows != 2 {
		r.defect("Two dated assignments not preserved: rows=%d", rows)
	}
	if l.GrossCents != 5000000 || len(b2LinesFor(run, e.ID)) != 1 {
		r.defect("Compensation duplicated or lost for two positions: lines=%d gross=%d", len(b2LinesFor(run, e.ID)), l.GrossCents)
	}
	if len(b2LinesFor(run, e.ID)) == 1 && l.GrossCents == 5000000 && rows == 2 {
		if closure := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employee_assignments' and column_name in ('manager_id','approver_id')`); closure == 0 {
			r.gap("Per-position responsibilities/approvals are not modelled: assignment rows have department, entity, cost centre, project and position, but no reporting manager or approval authority per assignment; the employee has one manager pointer")
		}
	}
	return r
}

func life033(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Secondment")
	ctx := b3Ctx(tid, uid, "admin")
	a, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "HOME", Name: "Home Co", Country: "GM", Currency: "GMD"})
	host, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "HOST", Name: "Host Co", Country: "GM", Currency: "GMD"})
	e0, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Second", LastName: "Worker", LegalEntityID: a.ID})
	secCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where column_name in ('secondment','host_entity_id','return_date','home_entity_id')`)
	r.note("Secondment/host/return columns across schema=%d", secCols)
	_, aerr := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: e0.ID, EntityID: host.ID, EffectiveFrom: "2027-02-01"})
	got, _ := h.hr.GetEmployee(ctx, e0.ID)
	r.note("AssignEmployee host err=%v; immediate employee legal entity is host=%v (effective date 2027-02-01 ignored)", b3ErrStr(aerr), got.LegalEntityID == host.ID)
	if secCols == 0 {
		r.gap("No secondment model: no host entity, return date, home employment link or payment-responsibility fields exist")
	}
	if got.LegalEntityID == host.ID {
		r.defect("Assigning an employee to a host entity immediately replaces the legal employer on employees.legal_entity_id; the original employment relationship is not preserved as the employer and the future effective date is ignored")
	}
	return r
}

func life034(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Secondment Extended")
	cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where column_name in ('secondment_end','secondment_extension','return_date')`)
	r.note("Secondment/extension columns=%d; no secondment record or extension operation exists in any service", cols)
	if cols == 0 {
		r.gap("Secondment extensions cannot be recorded or approved: there is no secondment entity, end date or extension history to extend; original end date traceability and automatic payroll/access updates are absent")
	}
	return r
}

func life035(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Entity Transfer")
	ctx := b3Ctx(tid, uid, "admin")
	a, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "EA", Name: "Entity A", Country: "GM", Currency: "GMD"})
	b, _ := h.hr.CreateEntity(ctx, hr.EntityInput{Code: "EB", Name: "Entity B", Country: "GM", Currency: "GMD"})
	e0, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Trans", LastName: "Fer", LegalEntityID: a.ID})
	b3Sal(h, tid, uid, e0.ID, 5000000)
	h.addTerm(tid, uid, e0.ID, "salary", 5000000, "2026-01-01", "")
	_, aerr := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: e0.ID, EntityID: b.ID, EffectiveFrom: "2027-02-01"})
	got, _ := h.hr.GetEmployee(ctx, e0.ID)
	hist := b3Num(h, tid, uid, `select count(*) from employee_assignments where tenant_id=$1 and employee_id=$2`, tid, e0.ID)
	h.hr.RunHRMonitors(ctx)
	r.note("AssignEmployee future entity transfer err=%v; current legal_entity immediate=%v; assignment rows=%d; employments=%d; entity change appears in role history=%d rows; no new employment/contract created", b3ErrStr(aerr), got.LegalEntityID == b.ID, hist, b3Num(h, tid, uid, `select count(*) from employments where tenant_id=$1 and employee_id=$2`, tid, e0.ID), b3Num(h, tid, uid, `select count(*) from employee_role_history where tenant_id=$1 and employee_id=$2 and field='legal_entity_id'`, tid, e0.ID))
	if aerr == nil && got.LegalEntityID == b.ID {
		r.defect("Future-dated legal-entity transfer immediately changed employees.legal_entity_id to Entity B; the prior and new employment relationships are not separately recorded (only a pointer change plus an assignment row) and the effective date is ignored")
	}
	return r
}

func life036(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Dept Transfer")
	ctx := b3Ctx(tid, uid, "admin")
	da, _ := h.hr.CreateDepartment(ctx, "Dept A", "DA", "")
	db, _ := h.hr.CreateDepartment(ctx, "Dept B", "DB", "")
	e0, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Dept", LastName: "Mover", DepartmentID: da.ID})
	_, aerr := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: e0.ID, DepartmentID: db.ID, EffectiveFrom: "2027-02-01"})
	got, _ := h.hr.GetEmployee(ctx, e0.ID)
	histField := b3Str(h, tid, uid, `select coalesce(old_value,'')||'->'||coalesce(new_value,'') from employee_role_history where tenant_id=$1 and employee_id=$2 and field='department_id' order by created_at desc limit 1`, []any{tid, e0.ID})
	hist := b3Num(h, tid, uid, `select count(*) from employee_role_history where tenant_id=$1 and employee_id=$2 and field='department_id'`, tid, e0.ID)
	empCount := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1`, tid)
	r.note("AssignEmployee future dept transfer err=%v; current dept immediate B=%v (effective 2027-02-01 ignored); role history rows=%d (%s); employee rows=%d; same employment id retained", b3ErrStr(aerr), got.DepartmentID == db.ID, hist, histField, empCount)
	if aerr == nil && got.DepartmentID == db.ID {
		r.defect("Future-dated department transfer (effective 2027-02-01) immediately changed employees.department_id to Dept B; history row carries the intended date, but current payroll/assignment uses Dept B before that date")
	}
	if empCount != 1 {
		r.defect("Department transfer created or removed employee rows: count=%d", empCount)
	}
	return r
}
