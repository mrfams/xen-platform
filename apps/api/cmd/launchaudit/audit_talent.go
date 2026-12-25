package main

import (
	"fmt"
	"net/http"
)

// auditTalent covers recruitment, offers, performance, goals, skills,
// training, talent pools, referrals, recognition, surveys and equity.

func (e *env) auditTalent() error {
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}

	tid, owner, token, err := e.newOrgLogin("Talent", "GM", "GMD")
	if err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return fmt.Errorf("install pack: %w", err)
	}
	_, _, adminToken, err := e.addMember(tid, "admin", "Talent Admin")
	if err != nil {
		return fmt.Errorf("admin: %w", err)
	}
	code, empID, raw := e.journeyCreateEmployee(token, "Talent", "Worker", "2026-01-01")
	if code != http.StatusCreated || empID == "" {
		return fmt.Errorf("employee: status=%d body=%s", code, trunc(raw, 200))
	}
	if code, raw = e.journeySetSalary(token, empID, 5000000); code != http.StatusCreated {
		return fmt.Errorf("salary: status=%d body=%s", code, trunc(raw, 200))
	}
	do := func(label, tok, method, path string, body any, want int) (int, map[string]any, string) {
		code, out, raw := e.api(tok, method, path, body)
		if code != want {
			fail("%s status=%d body=%s; want %d", label, code, trunc(raw, 200), want)
		}
		return code, out, raw
	}
	list := func(label, path, key, want string) {
		code, raw := e.doHTTP(token, "GET", path, "")
		if code != http.StatusOK {
			fail("%s list status=%d body=%s", label, code, trunc(raw, 200))
			return
		}
		if want != "" && !hasStr(decodeArrRaw(raw), key, want) {
			fail("%s list missing %q body=%s", label, want, trunc(raw, 240))
		}
	}

	// Job and candidate pipeline.
	code, job, raw := do("create job", token, "POST", "/v1/jobs", map[string]any{"title": "Audit Engineer"}, http.StatusCreated)
	jobID := jstr(job, "id")
	if code == 201 && jobID == "" {
		fail("job id missing: %s", trunc(raw, 160))
	}
	code, cand, raw := do("create candidate", token, "POST", "/v1/candidates", map[string]any{
		"job_id": jobID, "first_name": "Casey", "last_name": "Candidate", "email": "casey@example.com",
	}, http.StatusCreated)
	candID := jstr(cand, "id")
	if code == 201 && candID == "" {
		fail("candidate id missing: %s", trunc(raw, 160))
	}
	list("candidates", "/v1/candidates?job_id="+jobID, "id", candID)
	if candID != "" {
		do("candidate summary", token, "GET", "/v1/candidates/"+candID+"/summary", nil, http.StatusOK)
		do("candidate stage", token, "POST", "/v1/candidates/"+candID+"/stage", map[string]any{"stage": "screening"}, http.StatusOK)
		do("candidate interview", token, "POST", "/v1/candidates/"+candID+"/interviews", map[string]any{
			"scheduled_at": "2026-06-01T10:00:00Z", "interviewer": "Owner", "outcome": "pass",
		}, http.StatusCreated)
		icode, iraw := e.doHTTP(token, "GET", "/v1/interviews?candidate_id="+candID, "")
		interviewID := ""
		if iarr := decodeArrRaw(iraw); len(iarr) > 0 {
			interviewID = jstr(iarr[0], "id")
		}
		if icode != http.StatusOK || interviewID == "" {
			fail("interview id missing: status=%d body=%s", icode, trunc(iraw, 200))
		}
		do("candidate scorecard", token, "POST", "/v1/candidates/"+candID+"/scorecards", map[string]any{
			"interview_id": interviewID, "assessor": "Owner", "overall": 4, "recommend": true,
			"strengths": "clear", "concerns": "none",
		}, http.StatusOK)
		do("candidate reference", token, "POST", "/v1/candidates/"+candID+"/references", map[string]any{
			"referee_name": "Ref One", "referee_role": "Manager", "status": "completed", "outcome": "positive",
		}, http.StatusCreated)
		list("interviews", "/v1/interviews?candidate_id="+candID, "candidate_id", candID)
	}

	// Offer: create, list, get, submit, approve, send, accept, hire.
	code, off, raw := do("create offer", token, "POST", "/v1/offers", map[string]any{
		"candidate_id": candID, "job_title": "Audit Engineer", "annual_cents": 6000000,
		"currency": "GMD", "start_date": "2026-07-01", "contract_type_code": "permanent",
	}, http.StatusCreated)
	offerID := jstr(off, "id")
	if code == 201 && offerID == "" {
		fail("offer id missing: %s", trunc(raw, 160))
	}
	list("offers", "/v1/offers?candidate_id="+candID, "id", offerID)
	if offerID != "" {
		do("get offer", token, "GET", "/v1/offers/"+offerID, nil, http.StatusOK)
		do("submit offer", token, "POST", "/v1/offers/"+offerID+"/decide", map[string]any{"action": "submit"}, http.StatusOK)
		do("approve offer", adminToken, "POST", "/v1/offers/"+offerID+"/decide", map[string]any{"action": "approve"}, http.StatusOK)
		do("send offer", token, "POST", "/v1/offers/"+offerID+"/send", map[string]any{}, http.StatusOK)
		do("candidate accepts offer", token, "POST", "/v1/offers/"+offerID+"/candidate-decision", map[string]any{
			"accept": true, "note": "accepted",
		}, http.StatusOK)
		do("hire from offer", token, "POST", "/v1/offers/"+offerID+"/hire", map[string]any{}, http.StatusCreated)
	}

	// Candidate direct hire on a second candidate.
	code, cand2, raw := do("create candidate 2", token, "POST", "/v1/candidates", map[string]any{
		"job_id": jobID, "first_name": "Dana", "last_name": "Direct", "email": "dana@example.com",
	}, http.StatusCreated)
	cand2ID := jstr(cand2, "id")
	if code == 201 && cand2ID != "" {
		for _, st := range []string{"screening", "interview", "offer"} {
			do("candidate 2 stage "+st, token, "POST", "/v1/candidates/"+cand2ID+"/stage", map[string]any{"stage": st}, http.StatusOK)
		}
		do("hire candidate", token, "POST", "/v1/candidates/"+cand2ID+"/hire", map[string]any{
			"job_title": "Audit Engineer", "start_date": "2026-08-01", "term_kind": "permanent",
			"annual_cents": 5500000,
		}, http.StatusCreated)
	}

	// Performance: cycle, criteria, review form, reads, decide, close.
	code, cyc, raw := do("performance cycle", token, "POST", "/v1/performance-cycles", map[string]any{
		"name": "2026 Audit", "period_start": "2026-01-01", "period_end": "2026-12-31",
	}, http.StatusCreated)
	cycID := jstr(cyc, "id")
	if code == 201 && cycID == "" {
		fail("cycle id missing: %s", trunc(raw, 160))
	}
	list("cycles", "/v1/performance-cycles", "name", "2026 Audit")
	do("criterion", adminToken, "POST", "/v1/performance-criteria", map[string]any{
		"code": "QUAL", "name": "Quality", "weight": 1, "sort_order": 1, "cycle_id": cycID,
	}, http.StatusOK)
	list("criteria", "/v1/performance-criteria?cycle_id="+cycID, "code", "QUAL")
	code, rev, raw := do("review form", token, "POST", "/v1/performance-reviews/form", map[string]any{
		"cycle_id": cycID, "employee_id": empID, "reviewer_kind": "manager",
		"rating": 4, "summary": "strong",
	}, http.StatusOK)
	revID := jstr(rev, "id")
	if code == 200 && revID == "" {
		fail("review id missing: %s", trunc(raw, 160))
	}
	list("reviews", "/v1/performance-reviews?cycle_id="+cycID, "employee_id", empID)
	do("calibration", token, "GET", "/v1/performance-cycles/"+cycID+"/calibration", nil, http.StatusOK)
	if revID != "" {
		do("calibrate review", adminToken, "POST", "/v1/performance-reviews/"+revID+"/decide", map[string]any{
			"action": "calibrate", "note": "calibrated",
		}, http.StatusOK)
		do("close review", adminToken, "POST", "/v1/performance-reviews/"+revID+"/decide", map[string]any{
			"action": "close", "note": "final",
		}, http.StatusOK)
	}
	do("close cycle", adminToken, "POST", "/v1/performance-cycles/"+cycID+"/close", map[string]any{}, http.StatusOK)

	// Goals, both simple and full.
	do("simple goal", token, "POST", "/v1/goals", map[string]any{
		"employee_id": empID, "title": "Ship audit", "progress_hundredths": 0,
	}, http.StatusCreated)
	list("goals", "/v1/goals?employee_id="+empID, "title", "Ship audit")
	code, goal, raw := do("full goal", token, "POST", "/v1/goals/full", map[string]any{
		"employee_id": empID, "title": "Grow audit", "due_on": "2026-12-31", "kind": "individual",
	}, http.StatusCreated)
	goalID := jstr(goal, "id")
	if code == 201 && goalID != "" {
		do("goal progress", token, "POST", "/v1/goals/"+goalID+"/progress", map[string]any{"progress_hundredths": 5000}, http.StatusOK)
	}
	list("goals full", "/v1/goals/full?employee_id="+empID, "title", "Grow audit")

	// Skills and expiring list.
	do("skill", token, "POST", "/v1/employee-skills", map[string]any{
		"employee_id": empID, "kind": "certification", "name": "Audit Cert",
		"issuer": "Board", "issued_on": "2026-01-01", "expires_on": "2027-01-01",
	}, http.StatusOK)
	list("skills", "/v1/employee-skills?employee_id="+empID, "name", "Audit Cert")
	do("expiring skills", token, "GET", "/v1/employee-skills/expiring?days=400", nil, http.StatusOK)

	// Courses, requirements, enrolment lifecycle.
	code, course, raw := do("create course", token, "POST", "/v1/courses", map[string]any{"title": "Audit Safety"}, http.StatusCreated)
	courseID := jstr(course, "id")
	if code == 201 && courseID == "" {
		fail("course id missing: %s", trunc(raw, 160))
	}
	list("courses", "/v1/courses", "title", "Audit Safety")
	do("course requirement", adminToken, "POST", "/v1/course-requirements", map[string]any{
		"course_id": courseID, "applies_to": "all", "due_after_days": 30, "active": true,
	}, http.StatusOK)
	list("course requirements", "/v1/course-requirements", "course_id", courseID)
	do("enrol required", token, "POST", "/v1/training/enrol-required", map[string]any{
		"course_id": courseID, "employee_id": empID, "due_on": "2026-12-31",
	}, http.StatusOK)
	do("apply training", token, "POST", "/v1/training/apply", map[string]any{
		"employee_id": empID, "anchor_date": "2026-01-01",
	}, http.StatusOK)
	do("enrol course", token, "POST", "/v1/course-enrolments", map[string]any{
		"course_id": courseID, "employee_id": empID,
	}, http.StatusCreated)
	code, raw = e.doHTTP(token, "GET", "/v1/course-enrolments?employee_id="+empID, "")
	enrolID := ""
	if arr := decodeArrRaw(raw); len(arr) > 0 {
		enrolID = jstr(arr[0], "id")
	}
	if code != http.StatusOK || enrolID == "" {
		fail("course enrolments list empty: status=%d body=%s", code, trunc(raw, 200))
	} else {
		do("start course", token, "POST", "/v1/course-enrolments/"+enrolID+"/start", map[string]any{}, http.StatusOK)
		do("complete course", token, "POST", "/v1/course-enrolments/"+enrolID+"/complete", map[string]any{}, http.StatusOK)
	}

	// Talent pool and member.
	code, pool, raw := do("talent pool", token, "POST", "/v1/talent-pools", map[string]any{
		"name": "Audit Pool", "note": "future",
	}, http.StatusCreated)
	poolID := jstr(pool, "id")
	if code == 201 && poolID == "" {
		fail("pool id missing: %s", trunc(raw, 160))
	}
	list("talent pools", "/v1/talent-pools", "name", "Audit Pool")
	if poolID != "" {
		do("talent pool member", token, "POST", "/v1/talent-pools/"+poolID+"/members", map[string]any{"candidate_id": candID}, http.StatusOK)
		list("talent pool members", "/v1/talent-pool-members?pool_id="+poolID, "candidate_id", candID)
	}

	// Referral and recognition.
	code, ref, raw := do("referral", adminToken, "POST", "/v1/employee-referrals", map[string]any{
		"referrer_id": empID, "referred_name": "Rae Referral",
		"referred_email": "rae@example.com", "bonus_cents": 10000,
	}, http.StatusCreated)
	refID := jstr(ref, "id")
	if code == 201 && refID == "" {
		fail("referral id missing: %s", trunc(raw, 160))
	}
	list("referrals", "/v1/employee-referrals", "referred_name", "Rae Referral")
	if refID != "" {
		do("referral status", token, "POST", "/v1/employee-referrals/"+refID+"/status", map[string]any{"status": "hired"}, http.StatusOK)
	}
	do("recognition", adminToken, "POST", "/v1/recognitions", map[string]any{
		"to_employee": empID, "message": "great work",
	}, http.StatusCreated)
	list("recognitions", "/v1/recognitions?employee_id="+empID, "to_employee", empID)

	// Surveys: simple and scored.
	code, survey, raw := do("simple survey", adminToken, "POST", "/v1/surveys", map[string]any{
		"title": "Audit Survey", "question": "How is it?",
	}, http.StatusCreated)
	surveyID := jstr(survey, "id")
	if code == 201 && surveyID == "" {
		fail("survey id missing: %s", trunc(raw, 160))
	}
	if surveyID != "" {
		do("survey response", token, "POST", "/v1/surveys/"+surveyID+"/respond", map[string]any{"answer": "good"}, http.StatusCreated)
		do("survey report", token, "GET", "/v1/surveys/"+surveyID+"/report", nil, http.StatusOK)
	}
	code, eng, raw := do("engagement survey", adminToken, "POST", "/v1/engagement-surveys", map[string]any{
		"title": "Audit eNPS", "question": "Recommend?", "kind": "engagement", "score_max": 10, "status": "open",
	}, http.StatusCreated)
	engID := jstr(eng, "id")
	if code == 201 && engID == "" {
		fail("engagement id missing: %s", trunc(raw, 160))
	}
	if engID != "" {
		do("engagement response", token, "POST", "/v1/engagement-surveys/"+engID+"/respond", map[string]any{
			"answer": "yes", "score": 9,
		}, http.StatusCreated)
		do("engagement report", token, "GET", "/v1/engagement-surveys/"+engID+"/report", nil, http.StatusOK)
	}

	// Equity event and list.
	do("equity event", token, "POST", "/v1/equity-events", map[string]any{
		"employee_id": empID, "code": "EQ1", "kind": "vest", "shares": 10,
		"price_cents": 1000, "vest_value_cents": 10000, "effective_date": "2026-06-30",
	}, http.StatusCreated)
	list("equity events", "/v1/equity-events?employee_id="+empID, "employee_id", empID)

	// Stamped clock read is a plain read.
	do("punches stamped", token, "GET", "/v1/clock/punches-stamped?employee_id="+empID, nil, http.StatusOK)

	if len(failures) > 0 {
		return fmt.Errorf("%d talent checks failed", len(failures))
	}
	return nil
}
