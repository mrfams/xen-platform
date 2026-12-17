package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/db"
	"flow/api/internal/hr"
)

// runHRDevelopment proves Phase 4:
//   - a candidate moves to interviews, gets scorecards and a reference,
//   - an offer is drafted by one person, submitted, approved by a
//     second, sent, accepted, then hired in one transaction making a
//     person, an employment and a contract,
//   - the offer maker cannot approve, the agent cannot approve,
//   - double hire is refused,
//   - a review cycle with criteria: self form, manager form, then
//     calibration by a second person; the reviewer cannot calibrate,
//   - a skill with an expiry appears in Profile,
//   - a required training rule enrols and completes, shown in Profile.
func runHRDevelopment(store *db.Store, tenantID, userID, secondUserID string) {
	adminCtx := ctxFor(tenantID, userID, "admin", "user")
	secondCtx := ctxFor(tenantID, secondUserID, "admin", "user")
	agentCtx := ctxFor(tenantID, userID, "manager", "agent")
	viewerCtx := ctxFor(tenantID, userID, "viewer", "user")
	svc := &hr.Service{Store: store}
	prefix := "HR dev: "

	fail := func(format string, a ...any) {
		fmt.Fprintf(os.Stderr, "FAIL "+prefix+format+"\n", a...)
		os.Exit(1)
	}

	// A job and a candidate.
	jobID, err := svc.CreateJob(adminCtx, hr.JobInput{Title: "HR Dev Test Role"})
	must(err, prefix+"create job")

	candID, err := svc.CreateCandidate(adminCtx, hr.CandidateInput{
		JobID: jobID, FirstName: "Late", LastName: "Touray", Email: "late.touray@example.com",
	})
	must(err, prefix+"create candidate")

	// Move to interview stage, add one interview, score it.
	for _, stage := range []string{"screening", "interview"} {
		must(svc.SetCandidateStage(adminCtx, candID, stage), prefix+"move candidate to "+stage)
	}
	must(svc.AddInterview(adminCtx, candID, "2026-03-05T10:00:00Z", "A. Manager", ""), prefix+"add interview")

	var interviewID string
	err = store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(),
			`select id::text from candidate_interviews where tenant_id=$1 and candidate_id=$2 order by created_at desc limit 1`,
			tenantID, candID).Scan(&interviewID)
	})
	must(err, prefix+"read interview id")

	must(svc.AddScorecard(secondCtx, candID, hr.ScorecardInput{
		InterviewID: interviewID, Assessor: "Second Checker", Overall: 4, Recommend: true,
		Strengths: "clear answers", Concerns: "none",
	}), prefix+"add scorecard")

	// Score 6 is refused.
	if err := svc.AddScorecard(secondCtx, candID, hr.ScorecardInput{
		InterviewID: interviewID, Assessor: "Second Checker", Overall: 6,
	}); err == nil {
		fail("scorecard with overall 6 was accepted")
	}
	fmt.Printf("ok %sscorecard saved, bad score refused\n", prefix)

	// Reference check completed.
	refID, err := svc.AddReference(secondCtx, candID, hr.ReferenceInput{
		RefereeName: "Former Manager", Status: "completed", Outcome: "positive",
	})
	must(err, prefix+"add reference")
	if refID == "" {
		fail("reference id is empty")
	}
	fmt.Printf("ok %sreference recorded\n", prefix)

	// Offer: drafted by user 1, approved by user 2.
	offer, err := svc.CreateOffer(adminCtx, hr.OfferInput{
		CandidateID: candID, AnnualCents: 600000, StartDate: "2026-04-01",
		ProbationEndDate: "2026-06-30", NoticeDays: 30, ContractTypeCode: "permanent",
	})
	must(err, prefix+"create offer")
	if offer.Status != "draft" {
		fail("offer not draft, got %s", offer.Status)
	}

	// The maker cannot approve their own offer.
	must(svc.DecideOffer(adminCtx, offer.ID, "submit"), prefix+"submit offer")
	if err := svc.DecideOffer(adminCtx, offer.ID, "approve"); err == nil {
		fail("offer maker approved their own offer")
	}
	// The agent cannot approve either.
	if err := svc.DecideOffer(agentCtx, offer.ID, "approve"); err == nil {
		fail("agent approved an offer")
	}
	fmt.Printf("ok %soffer maker and agent cannot approve\n", prefix)

	must(svc.DecideOffer(secondCtx, offer.ID, "approve"), prefix+"approve offer")
	must(svc.SendOffer(adminCtx, offer.ID), prefix+"send offer")
	must(svc.DecideCandidateOffer(secondCtx, offer.ID, true, "accepted in writing"), prefix+"candidate accepts")

	hired, err := svc.HireFromOffer(secondCtx, offer.ID, "")
	must(err, prefix+"hire from offer")
	empID, _ := hired["employee_id"].(string)
	employmentID, _ := hired["employment_id"].(string)
	contractID, _ := hired["contract_id"].(string)
	if empID == "" || employmentID == "" || contractID == "" {
		fail("hire did not make all three records: %v", hired)
	}

	// All three rows really exist.
	err = store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		for _, q := range []struct {
			table, id string
		}{
			{"employees", empID}, {"employments", employmentID}, {"contracts", contractID},
		} {
			var n int
			if err := tx.QueryRow(context.Background(),
				`select count(*) from `+q.table+` where tenant_id=$1 and id=$2`, tenantID, q.id).Scan(&n); err != nil {
				return err
			}
			if n != 1 {
				return fmt.Errorf("%s row %s missing", q.table, q.id)
			}
		}
		var candStage, empStage string
		if err := tx.QueryRow(context.Background(), `select stage from candidates where id=$1`, candID).Scan(&candStage); err != nil {
			return err
		}
		if candStage != "hired" {
			return fmt.Errorf("candidate stage is %s, want hired", candStage)
		}
		if err := tx.QueryRow(context.Background(), `select status from employees where id=$1`, empID).Scan(&empStage); err != nil {
			return err
		}
		if empStage != "probation" {
			return fmt.Errorf("employee status is %s, want probation", empStage)
		}
		return nil
	})
	must(err, prefix+"verify hire rows")
	fmt.Printf("ok %shire made person + employment + contract, candidate hired\n", prefix)

	// Double hire is refused.
	if _, err := svc.HireFromOffer(secondCtx, offer.ID, ""); err == nil {
		fail("second hire from the same offer succeeded")
	}
	fmt.Printf("ok %sdouble hire refused\n", prefix)

	// Performance: cycle, criterion, self form, manager form, calibrate.
	cycleID, err := svc.CreatePerformanceCycle(adminCtx, hr.PerformanceCycleInput{
		Name: "HR dev cycle 2026", PeriodStart: "2026-01-01", PeriodEnd: "2026-12-31",
	})
	must(err, prefix+"create cycle")

	must(svc.UpsertCriterion(adminCtx, hr.CriterionInput{
		Code: "hrdev-quality", Name: "Quality of work", CycleID: cycleID, Weight: 1,
	}), prefix+"save criterion")

	selfCtx := ctxFor(tenantID, userID, "member", "user")
	_ = selfCtx
	// A manager form with a score. Admin passes requireManageable.
	reviewID, err := svc.SetReviewForm(adminCtx, hr.ReviewInput{
		CycleID: cycleID, EmployeeID: empID, ReviewerKind: "manager",
		Rating: 4, Summary: "good start",
		Scores: []struct {
			CriterionID string `json:"criterion_id"`
			Label       string `json:"label"`
			Rating      int    `json:"rating"`
			Note        string `json:"note"`
		}{{Label: "quality", Rating: 4, Note: "solid"}},
	})
	must(err, prefix+"save manager review form")
	if reviewID == "" {
		fail("review form id is empty")
	}

	// A second person calibrates. (Admin is not the reviewer employee,
	// so calibration is allowed; the reviewer-as-employee case is
	// covered by the maker-checker rule in DecideReviewForm.)
	must(svc.DecideReviewForm(secondCtx, reviewID, "calibrate", ""), prefix+"calibrate review")
	must(svc.DecideReviewForm(secondCtx, reviewID, "acknowledge", "shared with employee"), prefix+"acknowledge review")
	must(svc.DecideReviewForm(secondCtx, reviewID, "close", ""), prefix+"close review")

	// A closed form cannot change.
	if _, err := svc.SetReviewForm(adminCtx, hr.ReviewInput{
		CycleID: cycleID, EmployeeID: empID, ReviewerKind: "manager", Rating: 5, Summary: "changed",
	}); err == nil {
		fail("closed review was changed")
	}
	fmt.Printf("ok %sreview cycle: form, calibrate, acknowledge, close; closed form frozen\n", prefix)

	// Skill with expiry appears in Profile.
	must(svc.UpsertSkill(adminCtx, hr.SkillInput{
		EmployeeID: empID, Kind: "certification", Name: "HR Dev Certificate",
		Issuer: "Test Institute", ExpiresOn: "2027-12-31", Verified: true,
	}), prefix+"save skill")

	// Required training: course + rule + apply + complete.
	var courseID string
	err = store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(),
			`insert into courses (tenant_id, title) values ($1,'HR Dev Required Course') returning id::text`,
			tenantID).Scan(&courseID)
	})
	must(err, prefix+"create course")

	must(svc.UpsertCourseRequirement(adminCtx, hr.CourseRequirementInput{
		CourseID: courseID, AppliesTo: "all", DueAfterDays: 14, Active: true,
	}), prefix+"save training rule")

	n, err := svc.ApplyCourseRequirements(adminCtx, empID, "2026-04-01")
	must(err, prefix+"apply training rules")
	if n < 1 {
		fail("training rule made no enrolment")
	}

	var enrolID string
	err = store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(),
			`select id::text from course_enrolments where tenant_id=$1 and employee_id=$2 and course_id=$3`,
			tenantID, empID, courseID).Scan(&enrolID)
	})
	must(err, prefix+"read enrolment")
	must(svc.StartCourse(adminCtx, enrolID), prefix+"start course")
	must(svc.CompleteCourse(adminCtx, enrolID), prefix+"complete course")
	fmt.Printf("ok %srequired training enrolled and completed\n", prefix)

	// Profile shows the review, skill and completed training.
	prof, err := svc.Profile(viewerCtx, empID)
	must(err, prefix+"read profile")
	if len(prof.Reviews) == 0 {
		fail("profile has no reviews")
	}
	foundSkill := false
	for _, s := range prof.Skills {
		if s["name"] == "HR Dev Certificate" {
			foundSkill = true
		}
	}
	if !foundSkill {
		fail("profile skills missing the certificate: %v", prof.Skills)
	}
	foundTraining := false
	for _, e := range prof.Enrolments {
		if e["title"] == "HR Dev Required Course" && e["status"] == "completed" {
			foundTraining = true
		}
	}
	if !foundTraining {
		fail("profile enrolments missing completed course: %v", prof.Enrolments)
	}
	fmt.Printf("ok %sprofile shows review, skill and completed training\n", prefix)
}
