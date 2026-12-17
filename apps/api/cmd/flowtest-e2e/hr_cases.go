package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/db"
	"flow/api/internal/hr"
)

// runHRCases proves Phase 5:
//   - a manager without the hr_case permission gets nothing,
//   - owner and admin can use cases,
//   - the agent is blocked on list, read, create, event and close,
//   - every action writes an access log row,
//   - a closed case refuses events and a second close,
//   - bad kind and bad outcome are refused,
//   - case data does not appear in Profile.
func runHRCases(store *db.Store, tenantID, userID, secondUserID string) {
	ownerCtx := ctxFor(tenantID, userID, "owner", "user")
	adminCtx := ctxFor(tenantID, userID, "admin", "user")
	managerCtx := ctxFor(tenantID, secondUserID, "manager", "user")
	agentCtx := ctxFor(tenantID, userID, "manager", "agent")
	agentAdminCtx := ctxFor(tenantID, userID, "admin", "agent")
	svc := &hr.Service{Store: store}
	prefix := "HR case: "

	fail := func(format string, a ...any) {
		fmt.Fprintf(os.Stderr, "FAIL "+prefix+format+"\n", a...)
		os.Exit(1)
	}

	// Seed one employee for the case subject.
	var empID string
	err := store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), `insert into employees (tenant_id, first_name, last_name, status, start_date)
			values ($1,'Case','Subject','active','2026-01-01') returning id::text`, tenantID).Scan(&empID)
	})
	must(err, prefix+"seed employee")

	// A manager with no hr_case row gets nothing.
	if _, err := svc.ListCases(managerCtx, "", ""); err == nil {
		fail("manager without hr_case permission listed cases")
	} else {
		fmt.Printf("ok %smanager without permission gets nothing on list (%v)\n", prefix, err)
	}
	if _, err := svc.CreateCase(managerCtx, hr.CaseInput{Kind: "grievance", Title: "should fail", EmployeeID: empID}); err == nil {
		fail("manager without hr_case permission created a case")
	}
	fmt.Printf("ok %smanager without permission cannot create\n", prefix)

	// Owner can create. Bad kind is refused first.
	if _, err := svc.CreateCase(ownerCtx, hr.CaseInput{Kind: "bogus", Title: "x"}); err == nil {
		fail("case with bad kind was accepted")
	}
	caseID, err := svc.CreateCase(ownerCtx, hr.CaseInput{
		Kind: "disciplinary", Title: "HR case proof title", Detail: "proof detail",
		EmployeeID: empID, DueOn: "2026-05-01",
	})
	must(err, prefix+"create case as owner")

	// Agent is blocked on every action, even as admin role.
	if _, err := svc.ListCases(agentCtx, "", ""); err == nil {
		fail("agent listed cases")
	}
	if _, err := svc.ListCases(agentAdminCtx, "", ""); err == nil {
		fail("agent with admin role listed cases")
	}
	if _, err := svc.GetCase(agentAdminCtx, caseID); err == nil {
		fail("agent read a case")
	}
	if _, err := svc.CreateCase(agentAdminCtx, hr.CaseInput{Kind: "grievance", Title: "agent case"}); err == nil {
		fail("agent created a case")
	}
	if err := svc.AddCaseEvent(agentAdminCtx, caseID, hr.CaseEventInput{Kind: "note", Body: "agent note"}); err == nil {
		fail("agent added a case event")
	}
	if err := svc.CloseCase(agentAdminCtx, caseID, "resolved", "agent close"); err == nil {
		fail("agent closed a case")
	}
	fmt.Printf("ok %sagent blocked on list, read, create, event, close\n", prefix)

	// Manager with no permission still cannot read this case.
	if _, err := svc.GetCase(managerCtx, caseID); err == nil {
		fail("manager without permission read a case")
	}
	fmt.Printf("ok %smanager without permission cannot read the case\n", prefix)

	// Admin can read and add an event. Bad event kind is refused.
	if err := svc.AddCaseEvent(adminCtx, caseID, hr.CaseEventInput{Kind: "bogus", Body: "x"}); err == nil {
		fail("case event with bad kind was accepted")
	}
	must(svc.AddCaseEvent(adminCtx, caseID, hr.CaseEventInput{Kind: "meeting", Body: "hearing held"}), prefix+"add event as admin")
	got, err := svc.GetCase(ownerCtx, caseID)
	must(err, prefix+"read case as owner")
	if got["title"] != "HR case proof title" {
		fail("case title mismatch: %v", got["title"])
	}
	if evs, _ := got["events"].([]map[string]any); len(evs) != 1 {
		fail("expected 1 event, got %v", got["events"])
	}
	fmt.Printf("ok %sadmin adds event, owner reads case with events\n", prefix)

	// Bad outcome refused. Good close works once.
	if err := svc.CloseCase(ownerCtx, caseID, "bogus", "x"); err == nil {
		fail("case close with bad outcome was accepted")
	}
	must(svc.CloseCase(ownerCtx, caseID, "resolved", "settled"), prefix+"close case")
	if err := svc.AddCaseEvent(ownerCtx, caseID, hr.CaseEventInput{Kind: "note", Body: "late note"}); err == nil {
		fail("closed case took a new event")
	}
	if err := svc.CloseCase(ownerCtx, caseID, "resolved", "again"); err == nil {
		fail("closed case closed twice")
	}
	fmt.Printf("ok %sclose works once, closed case refuses change\n", prefix)

	// Access log holds create, event, read, close rows (agent rows are
	// refused before logging, so they must not appear).
	log, err := svc.CaseAccessLog(ownerCtx, caseID)
	must(err, prefix+"read access log")
	counts := map[string]int{}
	for _, row := range log {
		if a, _ := row["action"].(string); a != "" {
			counts[a]++
		}
	}
	for _, want := range []string{"create", "event", "read", "close"} {
		if counts[want] < 1 {
			fail("access log missing %s rows: %v", want, counts)
		}
	}
	fmt.Printf("ok %saccess log holds create/event/read/close rows (%v)\n", prefix, counts)

	// Case data must not appear in the normal profile.
	prof, err := svc.Profile(ctxFor(tenantID, userID, "owner", "user"), empID)
	must(err, prefix+"read profile")
	raw, _ := json.Marshal(prof)
	js := strings.ToLower(string(raw))
	if strings.Contains(js, "hr_case") || strings.Contains(js, "caseproof") || strings.Contains(js, "\"cases\"") {
		fail("profile exposes hr cases")
	}
	fmt.Printf("ok %sprofile has no case data\n", prefix)
}
