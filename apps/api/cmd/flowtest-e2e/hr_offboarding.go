package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/db"
	"flow/api/internal/hr"
)

// runHROffboarding proves the exit path: the checklist blocks the exit,
// a required step cannot be waived without a reason, and a completed
// exit ends contracts, closes employments and sets the end date.
func runHROffboarding(store *db.Store, tenantID, userID string) {
	ctx := ctxFor(tenantID, userID, "admin", "user")
	svc := &hr.Service{Store: store}
	prefix := "HR exit: "

	fail := func(format string, a ...any) {
		fmt.Fprintf(os.Stderr, "FAIL "+prefix+format+"\n", a...)
		os.Exit(1)
	}

	var empID string
	err := store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), `insert into employees (tenant_id, first_name, last_name, status, start_date, job_title)
			values ($1,'Lamin','Ceesay','active','2024-03-01','Store keeper') returning id::text`, tenantID).Scan(&empID)
	})
	must(err, prefix+"seed leaver")

	// A live contract must be ended by the exit.
	if _, err := svc.CreateContract(ctx, hr.ContractInput{
		EmployeeID: empID, ContractTypeCode: "permanent", Reference: "C-9001",
		StartDate: "2024-03-01", Activate: true,
	}); err != nil {
		fail("create contract: %v", err)
	}

	c, err := svc.StartOffboarding(ctx, empID, "2026-12-31", "resignation", "moving abroad")
	must(err, prefix+"start exit")
	if len(c.Tasks) != 10 {
		fail("expected 10 checklist steps, got %d", len(c.Tasks))
	}
	if c.OpenRequired == 0 {
		fail("a new exit must have open required steps")
	}
	fmt.Printf("ok %sexit planned with %d steps (%d required open)\n", prefix, len(c.Tasks), c.OpenRequired)

	// A second plan for the same person must be refused.
	if _, err := svc.StartOffboarding(ctx, empID, "2027-01-31", "resignation", ""); err == nil {
		fail("a second open exit plan was accepted")
	}
	// A bad reason must be refused.
	if _, err := svc.StartOffboarding(ctx, empID, "2027-01-31", "boredom", ""); err == nil {
		fail("an unknown exit reason was accepted")
	}
	// A last day before the start date must be refused.
	if _, err := svc.StartOffboarding(ctx, empID, "2020-01-01", "resignation", ""); err == nil {
		fail("a last working day before the start date was accepted")
	}
	fmt.Printf("ok %sduplicate plan, bad reason and bad date refused\n", prefix)

	// The exit cannot close while required steps are open.
	if _, err := svc.CompleteOffboarding(ctx, c.ID); err == nil {
		fail("exit completed with open required steps")
	}
	fmt.Printf("ok %sexit blocked by open required steps\n", prefix)

	// A required step cannot be waived without a real reason.
	var requiredTaskID string
	for _, t := range c.Tasks {
		if t.Required && t.Status == "pending" {
			requiredTaskID = t.ID
			break
		}
	}
	if requiredTaskID == "" {
		fail("no required task found")
	}
	if err := svc.WaiveOffboardTask(ctx, requiredTaskID, "ok"); err == nil {
		fail("a required step was waived with a one word reason")
	}
	fmt.Printf("ok %srequired step needs a written reason to waive\n", prefix)

	// Finish every required step.
	for _, t := range c.Tasks {
		if t.Required && t.Status == "pending" {
			if err := svc.CompleteOffboardTask(ctx, t.ID, "done"); err != nil {
				fail("complete task %s: %v", t.TaskKey, err)
			}
		}
	}
	// Completing the same step twice must be refused.
	if err := svc.CompleteOffboardTask(ctx, requiredTaskID, "again"); err == nil {
		fail("a closed step was completed twice")
	}
	fmt.Printf("ok %srequired steps closed once each\n", prefix)

	done, err := svc.CompleteOffboarding(ctx, c.ID)
	must(err, prefix+"complete exit")
	if done.Status != "completed" {
		fail("exit status is %s", done.Status)
	}
	// Closing twice must be refused.
	if _, err := svc.CompleteOffboarding(ctx, c.ID); err == nil {
		fail("exit completed twice")
	}

	// The person, the contract and the employment must all show the exit.
	var status, endDate, contractStatus, empStatus string
	var openEmployments int
	err = store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(context.Background(), `select status, coalesce(end_date::text,'') from employees
			where tenant_id=$1 and id=$2::uuid`, tenantID, empID).Scan(&status, &endDate); err != nil {
			return err
		}
		if err := tx.QueryRow(context.Background(), `select status from contracts
			where tenant_id=$1 and employee_id=$2::uuid order by created_at desc limit 1`, tenantID, empID).Scan(&contractStatus); err != nil {
			return err
		}
		if err := tx.QueryRow(context.Background(), `select coalesce(status,'') from employments
			where tenant_id=$1 and employee_id=$2::uuid order by created_at desc limit 1`, tenantID, empID).Scan(&empStatus); err != nil {
			return err
		}
		return tx.QueryRow(context.Background(), `select count(*) from employments
			where tenant_id=$1 and employee_id=$2::uuid and (effective_to is null or effective_to > '2026-12-31')`,
			tenantID, empID).Scan(&openEmployments)
	})
	must(err, prefix+"read state after exit")
	if status != "terminated" || endDate != "2026-12-31" {
		fail("person not terminated on the last working day: %s %s", status, endDate)
	}
	if contractStatus != "terminated" {
		fail("contract still %s after the exit", contractStatus)
	}
	if openEmployments != 0 {
		fail("%d employment(s) still open after the exit", openEmployments)
	}
	fmt.Printf("ok %sexit closed person, contract and employments\n", prefix)

	// Certificate only after the exit, and it names the person.
	cert, err := svc.CertificateOfService(ctx, empID)
	must(err, prefix+"certificate")
	if !strings.Contains(cert, "Lamin Ceesay") || !strings.Contains(cert, "Store keeper") {
		fail("certificate does not name the person and role")
	}
	fmt.Printf("ok %scertificate of service issued\n", prefix)

	// A second exit for a person who has left must be refused.
	if _, err := svc.StartOffboarding(ctx, empID, "2027-06-30", "resignation", ""); err == nil {
		fail("an exit was started for a person who already left")
	}
	fmt.Printf("ok %sexit refused for a person who already left\n", prefix)

	// Cancel path: a plan can be stopped and the person stays.
	var emp2 string
	err = store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), `insert into employees (tenant_id, first_name, last_name, status, start_date)
			values ($1,'Isatou','Touray','active','2025-01-01') returning id::text`, tenantID).Scan(&emp2)
	})
	must(err, prefix+"seed second leaver")
	c2, err := svc.StartOffboarding(ctx, emp2, "2027-02-28", "end_of_contract", "")
	must(err, prefix+"start second exit")
	if err := svc.CancelOffboarding(ctx, c2.ID, "no"); err == nil {
		fail("exit cancelled with a one word reason")
	}
	must(svc.CancelOffboarding(ctx, c2.ID, "contract was renewed"), prefix+"cancel exit")
	var stillActive string
	err = store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), `select status from employees where tenant_id=$1 and id=$2::uuid`,
			tenantID, emp2).Scan(&stillActive)
	})
	must(err, prefix+"read cancelled person")
	if stillActive != "active" {
		fail("a cancelled exit changed the person status to %s", stillActive)
	}
	fmt.Printf("ok %scancelled exit leaves the person employed\n", prefix)
}
