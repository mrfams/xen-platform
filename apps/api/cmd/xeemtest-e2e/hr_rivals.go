package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/db"
	"xeem/api/internal/hr"
)

// runRivals proves the rival-parity additions from migration 0037:
// shift swaps/drop/pickup move future shift rows only after a
// different person approves; the agent can never decide, create a
// request, or mark a referral paid; talent pools link candidates
// idempotently; referrals record bonus data only; recognition posts
// a message; engagement surveys score anonymously, hide small
// department groups, and compute eNPS exactly; goal cascades carry
// parent/cycle/due/kind and progress is owner-or-manager only;
// clock in/out stamps record method, place and coordinates, and a
// bad stamp creates no punch.
func runRivals(store *db.Store, tenantID, userID, secondUserID string) {
	prefix := "RIVALS: "
	bg := context.Background()
	fail := func(format string, a ...any) {
		fmt.Fprintf(os.Stderr, "FAIL "+prefix+format+"\n", a...)
		os.Exit(1)
	}
	svc := &hr.Service{Store: store}

	ownerCtx := ctxFor(tenantID, userID, "owner", "user")
	managerCtx := ctxFor(tenantID, secondUserID, "manager", "user")
	memberCtx := ctxFor(tenantID, secondUserID, "member", "user")
	agentCtx := ctxFor(tenantID, userID, "owner", "agent")

	future := func(days int) string {
		return time.Now().AddDate(0, 0, days).Format("2006-01-02")
	}
	runTag := fmt.Sprintf("%d", time.Now().UnixNano())
	swapDay := future(7)
	dropDay := future(8)
	pickupDay := future(9)

	// ---- seed departments, employees, linked survey respondents ----
	var bigDeptID, smallDeptID, empA, empB string
	var bigEmpIDs, respUserIDs [3]string
	var respUserID string
	err := store.WithTenant(bg, tenantID, userID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(bg, `insert into departments (tenant_id, name, code)
			values ($1,'Rivals Big','RIVBIG') returning id::text`, tenantID).Scan(&bigDeptID); err != nil {
			return err
		}
		if err := tx.QueryRow(bg, `insert into departments (tenant_id, name, code)
			values ($1,'Rivals Small','RIVSML') returning id::text`, tenantID).Scan(&smallDeptID); err != nil {
			return err
		}
		mkEmp := func(first, last, dept string) (string, error) {
			var id string
			err := tx.QueryRow(bg, `insert into employees
				(tenant_id, first_name, last_name, email, status, start_date, department_id)
				values ($1,$2,$3,$4,'active','2026-01-01',nullif($5,'')::uuid) returning id::text`,
				tenantID, first, last, first+last+runTag+"@rivals.test", dept).Scan(&id)
			return id, err
		}
		var err error
		if empA, err = mkEmp("RivA", "One", bigDeptID); err != nil {
			return err
		}
		if empB, err = mkEmp("RivB", "Two", smallDeptID); err != nil {
			return err
		}
		for i := 0; i < 3; i++ {
			if bigEmpIDs[i], err = mkEmp(fmt.Sprintf("Big%d", i), "Worker", bigDeptID); err != nil {
				return err
			}
		}
		mkRespUser := func(email, name, empID string, slot *string) error {
			var uid string
			if err := tx.QueryRow(bg, `insert into users (email, name) values ($1,$2) returning id::text`, email, name).Scan(&uid); err != nil {
				return err
			}
			if _, err := tx.Exec(bg, `insert into memberships (tenant_id, user_id, role, employee_id)
				values ($1,$2,'member',$3)`, tenantID, uid, empID); err != nil {
				return err
			}
			*slot = uid
			return nil
		}
		for i := 0; i < 3; i++ {
			if err := mkRespUser(fmt.Sprintf("bigresp%d%s@rivals.test", i, runTag), fmt.Sprintf("Big Resp %d", i), bigEmpIDs[i], &respUserIDs[i]); err != nil {
				return err
			}
		}
		if err := mkRespUser("smallresp"+runTag+"@rivals.test", "Small Resp", empB, &respUserID); err != nil {
			return err
		}
		return nil
	})
	must(err, prefix+"seed")

	shiftHours := func(empID, day string) (string, bool) {
		shifts, err := svc.ListShifts(managerCtx, empID, day, day)
		if err != nil || len(shifts) == 0 {
			return "", false
		}
		return shifts[0].Hours, true
	}

	// ---- shifts: swap trades hours, drop deletes, pickup creates ----
	must(svc.AddShift(managerCtx, empA, swapDay, "regular", "8", "a-note"), prefix+"add shift A")
	must(svc.AddShift(managerCtx, empB, swapDay, "regular", "6", "b-note"), prefix+"add shift B")
	must(svc.AddShift(managerCtx, empA, dropDay, "regular", "8", ""), prefix+"add drop shift")
	ha, okA := shiftHours(empA, swapDay)
	hb, okB := shiftHours(empB, swapDay)
	if !okA || !okB || ha == hb {
		fail("seed shifts wrong: A ok=%v hours=%q B ok=%v hours=%q", okA, ha, okB, hb)
	}

	swapID, err := svc.CreateShiftRequest(ownerCtx, hr.ShiftRequestInput{
		Kind: "swap", FromEmployee: empA, ToEmployee: empB,
		WorkDate: swapDay, ShiftKind: "regular", Note: "please swap"})
	must(err, prefix+"create swap")

	// The requester cannot decide their own request.
	if err := svc.DecideShiftRequest(ownerCtx, swapID, "approve", ""); err == nil {
		fail("requester decided own swap")
	}
	// The agent can never decide, even with owner role.
	if err := svc.DecideShiftRequest(agentCtx, swapID, "approve", ""); err == nil {
		fail("agent decided swap")
	}
	// The agent can never create a request.
	if _, err := svc.CreateShiftRequest(agentCtx, hr.ShiftRequestInput{
		Kind: "drop", FromEmployee: empA, WorkDate: dropDay, ShiftKind: "regular"}); err == nil {
		fail("agent created shift request")
	}
	fmt.Printf("ok %sself-decide and agent decide/create refused\n", prefix)

	must(svc.DecideShiftRequest(managerCtx, swapID, "approve", "agreed"), prefix+"approve swap")
	na, okA := shiftHours(empA, swapDay)
	nb, okB := shiftHours(empB, swapDay)
	if !okA || !okB || na != hb || nb != ha {
		fail("swap did not trade hours: A %q->%q B %q->%q want A=%q B=%q", ha, na, hb, nb, hb, ha)
	}
	// A decided request stays decided.
	if err := svc.DecideShiftRequest(managerCtx, swapID, "approve", ""); err == nil {
		fail("second swap decision accepted")
	}
	fmt.Printf("ok %sswap approved by another person, hours traded (A=%s B=%s), re-decide refused\n", prefix, na, nb)

	dropID, err := svc.CreateShiftRequest(ownerCtx, hr.ShiftRequestInput{
		Kind: "drop", FromEmployee: empA, WorkDate: dropDay, ShiftKind: "regular"})
	must(err, prefix+"create drop")
	must(svc.DecideShiftRequest(managerCtx, dropID, "approve", ""), prefix+"approve drop")
	if _, ok := shiftHours(empA, dropDay); ok {
		fail("drop left the shift row in place")
	}
	fmt.Printf("ok %sapproved drop removed the future shift row\n", prefix)

	pickID, err := svc.CreateShiftRequest(ownerCtx, hr.ShiftRequestInput{
		Kind: "pickup", ToEmployee: empB, WorkDate: pickupDay, ShiftKind: "regular"})
	must(err, prefix+"create pickup")
	must(svc.DecideShiftRequest(managerCtx, pickID, "approve", ""), prefix+"approve pickup")
	ph, ok := shiftHours(empB, pickupDay)
	if !ok || !strings.HasPrefix(ph, "8") {
		fail("open pickup did not create the picker shift: ok=%v hours=%q", ok, ph)
	}
	fmt.Printf("ok %sopen pickup approved created picker shift (%s hours)\n", prefix, ph)

	// ---- talent pool: candidate linked once, duplicate add is safe ----
	candID, err := svc.CreateCandidate(managerCtx, hr.CandidateInput{
		FirstName: "Pool", LastName: "Person", Email: "pool" + runTag + "@rivals.test"})
	must(err, prefix+"create candidate")
	poolName := "Rivals Pool " + swapDay
	poolID, err := svc.CreateTalentPool(managerCtx, hr.TalentPoolInput{Name: poolName, Note: "n"})
	must(err, prefix+"create talent pool")
	must(svc.AddToTalentPool(managerCtx, poolID, candID), prefix+"add to pool")
	must(svc.AddToTalentPool(otherMemberCtx(tenantID, secondUserID), poolID, candID), prefix+"re-add to pool (manager rank via user role map)")
	members, err := svc.ListTalentPoolMembers(managerCtx, poolID)
	must(err, prefix+"list pool members")
	if len(members) != 1 {
		fail("pool members=%d want 1 after duplicate add", len(members))
	}
	pools, err := svc.ListTalentPools(managerCtx)
	must(err, prefix+"list pools")
	foundPool := false
	for _, p := range pools {
		if fmt.Sprint(p["name"]) == poolName {
			foundPool = true
			if fmt.Sprint(p["members"]) != "1" && fmt.Sprintf("%v", p["members"]) != "1" {
				fail("pool members in list = %v (%T), want 1", p["members"], p["members"])
			}
		}
	}
	if !foundPool {
		fail("created pool not in list")
	}
	fmt.Printf("ok %stalent pool links candidate once (%d member rows)\n", prefix, len(members))

	// ---- referral: bonus is data, paid is person-only ----
	if _, err := svc.CreateReferral(memberCtx, hr.ReferralInput{
		ReferrerID: empA, CandidateID: candID, ReferredName: "Pool Person", BonusCents: -1}); err == nil {
		fail("negative bonus accepted")
	}
	refID, err := svc.CreateReferral(memberCtx, hr.ReferralInput{
		ReferrerID: empA, CandidateID: candID, ReferredName: "Pool Person",
		ReferredMail: "pool" + runTag + "@rivals.test", BonusCents: 50000, Note: "strong referral"})
	must(err, prefix+"create referral")
	if err := svc.SetReferralStatus(agentCtx, refID, "paid"); err == nil {
		fail("agent marked referral paid")
	}
	must(svc.SetReferralStatus(managerCtx, refID, "paid"), prefix+"person marks referral paid")
	refs, err := svc.ListReferrals(managerCtx, "paid", "")
	must(err, prefix+"list paid referrals")
	foundRef := false
	for _, r := range refs {
		if fmt.Sprint(r["referred_name"]) == "Pool Person" && fmt.Sprintf("%v", r["bonus_cents"]) == "50000" {
			foundRef = true
		}
	}
	if !foundRef {
		fail("paid referral not listed")
	}
	fmt.Printf("ok %sreferral bonus recorded as data, agent paid-mark refused, person paid ok\n", prefix)

	// ---- recognition ----
	recID, err := svc.CreateRecognition(memberCtx, empB, "Thanks for covering the counter")
	must(err, prefix+"create recognition")
	if recID == "" {
		fail("recognition id empty")
	}
	recs, err := svc.ListRecognitions(managerCtx, empB)
	must(err, prefix+"list recognitions")
	if len(recs) == 0 {
		fail("recognition for empB not listed")
	}
	fmt.Printf("ok %srecognition posted and listed (%d for employee)\n", prefix, len(recs))

	// ---- engagement survey: scored, anonymous, small group hidden ----
	surveyID, err := svc.CreateSurveyFull(ownerCtx, hr.SurveyInput{
		Title: "Rivals eNPS " + swapDay, Question: "Recommend us?", Kind: "engagement", MinGroup: 3})
	must(err, prefix+"create survey")
	if _, err := svc.CreateSurveyFull(memberCtx, hr.SurveyInput{Title: "nope", Kind: "engagement"}); err == nil {
		fail("member created survey (admin required)")
	}

	intp := func(v int) *int { return &v }
	bigScores := []int{10, 9, 2}
	for i, sc := range bigScores {
		rctx := ctxFor(tenantID, respUserIDs[i], "member", "user")
		must(svc.RespondSurveyFull(rctx, surveyID, "", intp(sc)), fmt.Sprintf("%sbig dept answer %d", prefix, sc))
	}
	smallCtx := ctxFor(tenantID, respUserID, "member", "user")
	must(svc.RespondSurveyFull(smallCtx, surveyID, "", intp(10)), prefix+"small dept answer")
	// Out-of-range score refused before any row is written.
	if err := svc.RespondSurveyFull(smallCtx, surveyID, "", intp(11)); err == nil {
		fail("score 11 accepted")
	}

	rep, err := svc.EngagementReport(managerCtx, surveyID)
	must(err, prefix+"engagement report")
	if rep.ENPS == nil || *rep.ENPS != 50 {
		fail("eNPS wrong: enps=%v want 50 (promoters=3 passives=0 detractors=1 scored=4)", rep.ENPS)
	}
	if rep.Promoters != 3 || rep.Passives != 0 || rep.Detractors != 1 || rep.Scored != 4 {
		fail("eNPS buckets wrong: p=%d pa=%d d=%d scored=%d want 3/0/1/4", rep.Promoters, rep.Passives, rep.Detractors, rep.Scored)
	}
	if rep.Responses != 4 {
		fail("responses=%d want 4", rep.Responses)
	}
	if rep.HiddenGroups != 1 {
		fail("hidden_groups=%d want 1 (small dept has 1 answer, min_group=3)", rep.HiddenGroups)
	}
	if len(rep.ByDepartment) != 1 || fmt.Sprint(rep.ByDepartment[0]["department_name"]) != "Rivals Big" {
		fail("by_department wrong: %+v", rep.ByDepartment)
	}
	if n, _ := rep.ByDepartment[0]["responses"].(int); n != 3 {
		fail("big dept responses=%v want 3", rep.ByDepartment[0]["responses"])
	}
	fmt.Printf("ok %seNPS exact (50 from 10/9/2/10 overall), small group hidden in by_department\n", prefix)

	// Closed survey refuses new answers; member cannot read the report.
	closedID, err := svc.CreateSurveyFull(ownerCtx, hr.SurveyInput{
		Title: "Rivals closed", Question: "q", Kind: "pulse", Status: "closed"})
	must(err, prefix+"create closed survey")
	if err := svc.RespondSurveyFull(smallCtx, closedID, "", intp(5)); err == nil {
		fail("closed survey accepted an answer")
	}
	if _, err := svc.EngagementReport(memberCtx, surveyID); err == nil {
		fail("member read engagement report (manager required)")
	}
	fmt.Printf("ok %sclosed survey refuses answers, report is manager-only\n", prefix)

	// ---- goals: cascade, due date, owner-or-manager progress ----
	cycleID := ""
	must(store.WithTenant(bg, tenantID, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(bg, `insert into performance_cycles (tenant_id, name, period_start, period_end)
			values ($1,'Rivals Cycle','2026-01-01','2026-12-31') returning id::text`, tenantID).Scan(&cycleID)
	}), prefix+"seed cycle")
	parentID, err := svc.CreateGoalFull(managerCtx, hr.GoalInput{
		EmployeeID: empA, Title: "Company goal Rivals", Kind: "company"})
	must(err, prefix+"create parent goal")
	goalID, err := svc.CreateGoalFull(managerCtx, hr.GoalInput{
		EmployeeID: empA, Title: "Personal goal Rivals", ParentID: parentID,
		CycleID: cycleID, DueOn: "2026-11-30", Kind: "individual"})
	must(err, prefix+"create child goal")
	// A member who is not the goal owner (big respondent 0 is linked
	// to a different employee record) must be refused.
	nonOwnerCtx := ctxFor(tenantID, respUserIDs[0], "member", "user")
	if err := svc.UpdateGoalProgress(nonOwnerCtx, goalID, 5000); err == nil {
		fail("non-owner member updated goal progress")
	}
	must(svc.UpdateGoalProgress(managerCtx, goalID, 5000), prefix+"manager updates progress")
	goals, err := svc.ListGoalsFull(managerCtx, empA, "individual")
	must(err, prefix+"list goals")
	foundGoal := false
	for _, g := range goals {
		if fmt.Sprint(g["title"]) == "Personal goal Rivals" {
			foundGoal = true
			_ = goalID
			if fmt.Sprint(g["parent_title"]) != "Company goal Rivals" {
				fail("child goal parent_title=%v", g["parent_title"])
			}
			if fmt.Sprint(g["due_on"]) != "2026-11-30" {
				fail("child goal due_on=%v", g["due_on"])
			}
			if fmt.Sprint(g["cycle_name"]) != "Rivals Cycle" {
				fail("child goal cycle_name=%v", g["cycle_name"])
			}
			if fmt.Sprintf("%v", g["progress_hundredths"]) != "5000" {
				fail("progress_hundredths=%v want 5000", g["progress_hundredths"])
			}
		}
	}
	if !foundGoal {
		fail("child goal not in list")
	}
	fmt.Printf("ok %sgoal cascade carries parent/cycle/due, non-owner progress refused, manager progress saved\n", prefix)

	// ---- clock stamps: how/where recorded, bad stamp makes no punch ----
	lat, lng := 13.45, -16.57
	inView, err := svc.ClockInStamped(managerCtx, empA, "2026-01-05T08:10:00Z", "shift:08:00",
		hr.ClockStamp{Method: "mobile", PlaceName: "Main Office", Lat: &lat, Lng: &lng})
	must(err, prefix+"clock in stamped")
	outView, err := svc.ClockOutStamped(managerCtx, inView.ID, "2026-01-05T17:00:00Z", 30,
		hr.ClockStamp{Method: "kiosk", PlaceName: "Main Office", Lat: &lat, Lng: &lng})
	must(err, prefix+"clock out stamped")
	if outView.WorkMin <= 0 {
		fail("clock out work_minutes=%d want >0", outView.WorkMin)
	}
	// Bad stamp (unknown method) is refused before a punch is made;
	// (lat without lng) is refused too. Use a fresh day so the count
	// check below proves nothing was created.
	if _, err := svc.ClockInStamped(managerCtx, empA, "2026-01-06T08:10:00Z", "",
		hr.ClockStamp{Method: "telepathy"}); err == nil {
		fail("unknown clock method accepted")
	}
	if _, err := svc.ClockInStamped(managerCtx, empA, "2026-01-06T08:10:00Z", "",
		hr.ClockStamp{Method: "mobile", Lat: &lat}); err == nil {
		fail("lat without lng accepted")
	}
	stamped, err := svc.ListPunchesStamped(managerCtx, empA, "2026-01-05", "2026-01-06")
	must(err, prefix+"list stamped punches")
	countJan6 := 0
	foundStamp := false
	for _, p := range stamped {
		if strings.HasPrefix(fmt.Sprint(p["punch_in"]), "2026-01-06") {
			countJan6++
		}
		if fmt.Sprint(p["method"]) == "mobile" && fmt.Sprint(p["place_name"]) == "Main Office" {
			foundStamp = true
			_ = inView.ID
			if fmt.Sprint(p["method"]) != "mobile" || fmt.Sprint(p["place_name"]) != "Main Office" {
				fail("in stamp wrong: method=%v place=%v", p["method"], p["place_name"])
			}
			if fmt.Sprint(p["out_method"]) != "kiosk" {
				fail("out stamp method=%v want kiosk", p["out_method"])
			}
			if !strings.Contains(fmt.Sprint(p["lat"]), "13.45") {
				fail("lat=%v want 13.45", p["lat"])
			}
			if !strings.Contains(fmt.Sprint(p["out_lat"]), "13.45") {
				fail("out_lat=%v want 13.45", p["out_lat"])
			}
		}
	}
	if countJan6 != 0 {
		fail("bad stamps created %d punches on 2026-01-06, want 0", countJan6)
	}
	if !foundStamp {
		fail("stamped punch not in list")
	}
	fmt.Printf("ok %sclock stamps record mobile-in kiosk-out with place and coordinates, bad stamps create nothing\n", prefix)

	fmt.Printf("ok %srival parity proved\n", prefix)
}

// otherMemberCtx builds a manager context for the second user; the
// name stays honest about intent (a second person, not the creator
// flow in main) and is used only for the duplicate pool add, which
// only needs manager rank. It is a thin alias to keep the call site
// readable.
func otherMemberCtx(tenantID, userID string) context.Context {
	return ctxFor(tenantID, userID, "manager", "user")
}
