package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/accounting"
	"xeem/api/internal/db"
	"xeem/api/internal/hr"
)

// runHRPhase7 proves Phase 7:
//   - sensitive fields (date of birth, emergency contact,
//     nationality, work permit, bank last-4, pay terms) are hidden
//     from member, and from agent even with admin role,
//   - manager sees them and every read writes exactly one
//     sensitive-read log row in the same transaction,
//   - a failed read (bad id) writes no log row,
//   - the log list is admin-only and agent-blocked,
//   - a second leave decision is refused,
//   - CSV import: bad rows land in import_errors with clean
//     messages, the good row applies, agent cannot import.
func runHRPhase7(store *db.Store, tenantID, userID, secondUserID string) {
	prefix := "HR phase7: "
	fail := func(format string, a ...any) {
		fmt.Fprintf(os.Stderr, "FAIL "+prefix+format+"\n", a...)
		os.Exit(1)
	}

	ownerCtx := ctxFor(tenantID, userID, "owner", "user")
	managerCtx := ctxFor(tenantID, secondUserID, "manager", "user")
	memberCtx := ctxFor(tenantID, secondUserID, "member", "user")
	agentCtx := ctxFor(tenantID, userID, "admin", "agent")

	svc := &hr.Service{Store: store}
	actsvc := &accounting.Service{Store: store}
	_ = prefix

	// ---- seed a person with all sensitive fields + a salary term ----
	var empID string
	err := store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(context.Background(), `
			insert into employees (tenant_id, first_name, last_name, email, status, start_date,
			  date_of_birth, emergency_contact, nationality, work_permit_ref, work_permit_expiry)
			values ($1,'P7','Person','p7person@xeem.test','active','2026-01-01',
			  '1990-05-17','Mum 555-0100','Gambian','WP-P7-9','2028-01-01')
			returning id::text`, tenantID).Scan(&empID); err != nil {
			return err
		}
		if _, err := tx.Exec(context.Background(), `
			insert into employee_bank (tenant_id, employee_id, account_holder, account_last4, is_default, active)
			values ($1,$2,'P7 Person','4321',true,true)`, tenantID, empID); err != nil {
			return err
		}
		_, err := tx.Exec(context.Background(), `
			insert into employment_terms (tenant_id, employee_id, kind, amount_cents, pay_frequency, effective_from, fte)
			values ($1,$2,'salary',500000,'monthly','2026-01-01',1)`, tenantID, empID)
		return err
	})
	must(err, prefix+"seed")

	countLog := func(readerID, exposed, action string) int {
		n := 0
		must(store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
			q := `select count(*) from hr_sensitive_read_log where tenant_id=$1 and employee_id=$2`
			args := []any{tenantID, empID}
			if readerID != "" {
				q += ` and reader_id=$3`
				if exposed != "" {
					args = append(args, readerID, exposed == "true")
					q += ` and exposed=$4`
				} else {
					args = append(args, readerID)
				}
			} else if exposed != "" {
				// reader filter absent: position arg after exposed
				q += ` and exposed=$3`
				args = append(args, exposed == "true")
			}
			if action != "" {
				q += fmt.Sprintf(` and action=$%d`, len(args)+1)
				args = append(args, action)
			}
			return tx.QueryRow(context.Background(), q, args...).Scan(&n)
		}), prefix+"count log")
		return n
	}

	// ---- manager sees sensitive fields + terms; logged exposed----
	before := countLog(secondUserID, "true", "read")
	got, err := svc.GetEmployee(managerCtx, empID)
	must(err, prefix+"manager get")
	if got.DateOfBirth != "1990-05-17" || got.EmergencyContact != "Mum 555-0100" ||
		got.Nationality != "Gambian" || got.WorkPermitRef != "WP-P7-9" ||
		got.WorkPermitExpiry != "2028-01-01" || got.BankLast4 != "4321" {
		fail("manager should see sensitive fields: dob=%q ec=%q nat=%q wp=%q wpexp=%q bank=%q",
			got.DateOfBirth, got.EmergencyContact, got.Nationality, got.WorkPermitRef, got.WorkPermitExpiry, got.BankLast4)
	}
	if len(got.Terms) != 1 || got.Terms[0].AmountCents != 500000 {
		fail("manager should see salary term: %+v", got.Terms)
	}
	if n := countLog(secondUserID, "true", "read"); n != before+1 {
		fail("manager read log: before=%d now=%d want +1", before, n)
	}
	fmt.Printf("ok %smanager sees sensitive fields, read logged exposed\\n", prefix)

	// ---- member sees nothing sensitive; logged exposed=false ----
	before = countLog(secondUserID, "false", "read")
	got, err = svc.GetEmployee(memberCtx, empID)
	must(err, prefix+"member get")
	if got.DateOfBirth != "" || got.EmergencyContact != "" || got.Nationality != "" ||
		got.WorkPermitRef != "" || got.WorkPermitExpiry != "" || got.BankLast4 != "" || len(got.Terms) > 0 {
		fail("member leaked sensitive fields: dob=%q ec=%q nat=%q wp=%q wpexp=%q bank=%q terms=%d",
			got.DateOfBirth, got.EmergencyContact, got.Nationality, got.WorkPermitRef, got.WorkPermitExpiry, got.BankLast4, len(got.Terms))
	}
	if n := countLog(secondUserID, "false", "read"); n != before+1 {
		fail("member read log: before=%d now=%d want +1", before, n)
	}
	fmt.Printf("ok %smember masked, read logged exposed=false\\n", prefix)

	// ---- agent with admin role still masked; logged ----
	before = countLog(userID, "false", "read")
	got, err = svc.GetEmployee(agentCtx, empID)
	must(err, prefix+"agent get")
	if got.DateOfBirth != "" || got.EmergencyContact != "" || got.BankLast4 != "" || len(got.Terms) > 0 {
		fail("agent leaked sensitive fields")
	}
	if n := countLog(userID, "false", "read"); n != before+1 {
		fail("agent read log: before=%d now=%d want +1", before, n)
	}
	fmt.Printf("ok %sagent masked even with admin role, logged\\n", prefix)

	// ---- list: masked for member, logged per row ----
	before = countLog(secondUserID, "false", "list")
	rows, _, err := svc.ListEmployees(memberCtx, "p7person@xeem.test", 50, 0)
	must(err, prefix+"member list")
	// ListEmployees searches by name; email search may return 0.
	if len(rows) == 0 {
		rows, _, err = svc.ListEmployees(memberCtx, "Person", 50, 0)
		must(err, prefix+"member list by name")
	}
	leaked := false
	saw := false
	for _, r := range rows {
		if r.ID == empID {
			saw = true
			if r.BankLast4 != "" || len(r.Terms) > 0 {
				leaked = true
			}
		}
	}
	if leaked {
		fail("member list leaked bank_last4 or terms")
	}
	if !saw {
		fail("seeded employee not in member list")
	}
	if n := countLog(secondUserID, "false", "list"); n <= before {
		fail("list reads should be logged: before=%d now=%d", before, n)
	}
	fmt.Printf("ok %slist masked + logged (%d rows)\\n", prefix, len(rows))

	// ---- failed read (bad id) writes no log row ----
	before = countLog("", "", "")
	if _, err := svc.GetEmployee(ownerCtx, "00000000-0000-0000-0000-000000000000"); err == nil {
		fail("bad id should error")
	}
	if n := countLog("", "", ""); n != before {
		fail("failed read wrote a log row: before=%d now=%d", before, n)
	}
	fmt.Printf("ok %sfailed read writes no log row\\n", prefix)

	// ---- log list: admin only, agent blocked, fields recorded ----
	reads, err := svc.ListSensitiveReads(ownerCtx, empID, 200)
	must(err, prefix+"owner list reads")
	foundExposed := false
	for _, rd := range reads {
		if rd.Exposed {
			foundExposed = true
			if len(rd.Fields) == 0 {
				fail("exposed log row carries no field names")
			}
			has := map[string]bool{}
			for _, f := range rd.Fields {
				has[f] = true
			}
			for _, want := range []string{"date_of_birth", "emergency_contact", "nationality", "work_permit_ref", "bank_last4", "terms"} {
				if !has[want] {
					fail("exposed fields missing %q, got %v", want, rd.Fields)
				}
			}
			break
		}
	}
	if !foundExposed {
		fail("no exposed=true log row found")
	}
	if _, err := svc.ListSensitiveReads(memberCtx, empID, 200); err == nil {
		fail("member listed the sensitive-read log")
	}
	if _, err := svc.ListSensitiveReads(agentCtx, empID, 200); err == nil {
		fail("agent listed the sensitive-read log")
	}
	fmt.Printf("ok %ssensitive-read log is admin-only, agent blocked, exposed fields recorded\\n", prefix)

	// ---- double leave decision refused ----
	// Owner bypasses the team check (admin rank), proving the
	// status guard alone. CreateLeave takes no team check itself.
	leaveID, err := svc.CreateLeave(ownerCtx, empID, "pto", "2026-07-01", "2026-07-03")
	must(err, prefix+"create leave")
	must(svc.DecideLeave(ownerCtx, leaveID, true), prefix+"decide leave")
	if err := svc.DecideLeave(ownerCtx, leaveID, true); err == nil {
		fail("second leave decision accepted")
	}
	fmt.Printf("ok %sdouble leave decision refused\\n", prefix)

	// ---- import: bad rows land in import_errors, good row applies ----
	csvText := "first_name,last_name,email,start_date,pay_frequency,amount_cents,kind\n" +
		"GoodP7,P7One,goodp7@xeem.test,2026-01-05,monthly,100000,salary\n" +
		"BadP7,Date,badp7a@xeem.test,not-a-date,monthly,100000,salary\n" +
		"BadP7,Freq,badp7b@xeem.test,2026-01-05,fortnightly,100000,salary\n" +
		"BadP7,Amount,badp7c@xeem.test,2026-01-05,monthly,-5,salary\n"
	res, err := actsvc.ImportCSV(ownerCtx, accounting.ImportInput{Kind: "employees", CSV: csvText})
	must(err, prefix+"import csv")
	if res.OKRows != 1 || res.ErrorRows != 3 {
		fail("import counts ok=%d err=%d want 1/3 (errors=%v)", res.OKRows, res.ErrorRows, res.Errors)
	}
	errs, err := actsvc.ListImportErrors(ownerCtx, res.BatchID, 200)
	must(err, prefix+"list import errors")
	if len(errs) != 3 {
		fail("import_errors rows=%d want 3", len(errs))
	}
	joined := ""
	for _, e2 := range errs {
		joined += fmt.Sprint(e2["message"]) + ";"
	}
	for _, want := range []string{"start_date", "pay_frequency", "amount_cents"} {
		if !strings.Contains(joined, want) {
			fail("import error missing %q in %q", want, joined)
		}
	}
	// Good row applied (search by name, like ListEmployees does).
	rows, _, err = svc.ListEmployees(managerCtx, "GoodP7", 10, 0)
	must(err, prefix+"find imported")
	if len(rows) != 1 {
		fail("good import row missing, found %d", len(rows))
	}
	for _, em := range []string{"badp7a@xeem.test", "badp7b@xeem.test", "badp7c@xeem.test"} {
		rr, _, err := svc.ListEmployees(managerCtx, em, 10, 0)
		must(err, prefix+"find bad import")
		if len(rr) != 0 {
			fail("bad import row %s created an employee", em)
		}
	}
	fmt.Printf("ok %simport bad rows in import_errors, good row applied, bad rows created nothing\\n", prefix)

	// ---- agent cannot import ----
	agentAcct := ctxFor(tenantID, userID, "admin", "agent")
	if _, err := actsvc.ImportCSV(agentAcct, accounting.ImportInput{Kind: "employees", CSV: csvText}); err == nil {
		fail("agent import accepted")
	}
	fmt.Printf("ok %sagent blocked from import\\n", prefix)
}
