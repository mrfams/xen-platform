package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/db"
	"flow/api/internal/hr"
)

// runHRFoundation proves the HR foundation against a real database:
// contracts, amendments, renewals, endings, working arrangements,
// classifications, and effective-dated changes with two employments
// for one person. Every refusal is checked too, not only the happy path.
func runHRFoundation(store *db.Store, tenantID, userID, otherTenantID, otherUserID string) {
	ctx := ctxFor(tenantID, userID, "admin", "user")
	svc := &hr.Service{Store: store}
	prefix := "HR: "

	fail := func(format string, a ...any) {
		fmt.Fprintf(os.Stderr, "FAIL "+prefix+format+"\n", a...)
		os.Exit(1)
	}

	// ---------- defaults ----------
	must(svc.EnsureFoundationDefaults(ctx), prefix+"foundation defaults")
	types, err := svc.ListContractTypes(ctx)
	must(err, prefix+"list contract types")
	if len(types) < 5 {
		fail("expected default contract types, got %d", len(types))
	}
	classes, err := svc.ListClassifications(ctx)
	must(err, prefix+"list classifications")
	if len(classes) < 4 {
		fail("expected default classifications, got %d", len(classes))
	}
	arrs, err := svc.ListArrangements(ctx)
	must(err, prefix+"list arrangements")
	if len(arrs) < 6 {
		fail("expected default arrangements, got %d", len(arrs))
	}
	// Running it twice must not duplicate or fail.
	must(svc.EnsureFoundationDefaults(ctx), prefix+"foundation defaults are idempotent")
	fmt.Printf("ok %sdefaults seeded (%d types, %d classes, %d arrangements)\n", prefix, len(types), len(classes), len(arrs))

	// ---------- people and two employments ----------
	var empID, deptA, deptB string
	err = store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(context.Background(), `insert into employees (tenant_id, first_name, last_name, status, start_date)
			values ($1,'Awa','Jallow','active','2026-01-01') returning id::text`, tenantID).Scan(&empID); err != nil {
			return err
		}
		if err := tx.QueryRow(context.Background(), `insert into departments (tenant_id, name) values ($1,'Finance') returning id::text`, tenantID).Scan(&deptA); err != nil {
			return err
		}
		return tx.QueryRow(context.Background(), `insert into departments (tenant_id, name) values ($1,'Teaching') returning id::text`, tenantID).Scan(&deptB)
	})
	must(err, prefix+"seed person and departments")

	// Contract with no employment given: the service makes the primary one.
	c1, err := svc.CreateContract(ctx, hr.ContractInput{
		EmployeeID: empID, ContractTypeCode: "permanent", Reference: "C-1001",
		Title: "Finance officer", StartDate: "2026-01-01", NoticeDays: 30, Activate: true,
	})
	must(err, prefix+"create contract")
	if c1.EmploymentID == "" {
		fail("contract has no employment")
	}
	if c1.Status != "active" {
		fail("expected active contract, got %s", c1.Status)
	}

	// Same reference twice must be refused.
	if _, err := svc.CreateContract(ctx, hr.ContractInput{
		EmployeeID: empID, Reference: "C-1001", StartDate: "2026-02-01",
	}); err == nil {
		fail("duplicate contract reference was accepted")
	}
	fmt.Printf("ok %sduplicate contract reference refused\n", prefix)

	// Bad dates and negative notice must be refused.
	if _, err := svc.CreateContract(ctx, hr.ContractInput{EmployeeID: empID, StartDate: "2026-03-01", EndDate: "2026-02-01"}); err == nil {
		fail("end before start was accepted")
	}
	if _, err := svc.CreateContract(ctx, hr.ContractInput{EmployeeID: empID, StartDate: "2026-03-01", NoticeDays: -5}); err == nil {
		fail("negative notice days was accepted")
	}
	fmt.Printf("ok %sbad contract dates and notice refused\n", prefix)

	// ---------- amendment ----------
	am, err := svc.AmendContract(ctx, c1.ID, hr.AmendmentInput{
		EffectiveFrom: "2026-04-01", Summary: "Extend to year end",
		Changes: map[string]any{"end_date": "2026-12-31", "notice_days": 60},
	})
	must(err, prefix+"propose amendment")
	if am.Status != "pending" {
		fail("amendment should start pending, got %s", am.Status)
	}
	// Unknown field must be refused at decision time, not silently ignored.
	bad, err := svc.AmendContract(ctx, c1.ID, hr.AmendmentInput{
		EffectiveFrom: "2026-04-01", Changes: map[string]any{"salary_cents": 999},
	})
	must(err, prefix+"propose amendment with unknown field")
	if err := svc.DecideAmendment(ctx, bad.ID, true, "try"); err == nil {
		fail("amendment with unknown field was applied")
	}
	fmt.Printf("ok %sunknown amendment field refused\n", prefix)

	must(svc.DecideAmendment(ctx, am.ID, true, "approved by HR"), prefix+"approve amendment")
	got, err := svc.GetContract(ctx, c1.ID)
	must(err, prefix+"read amended contract")
	if got.EndDate != "2026-12-31" || got.NoticeDays != 60 {
		fail("amendment not applied: end=%s notice=%d", got.EndDate, got.NoticeDays)
	}
	// Deciding twice must be refused.
	if err := svc.DecideAmendment(ctx, am.ID, true, "again"); err == nil {
		fail("amendment decided twice")
	}
	fmt.Printf("ok %samendment applied once (end %s, notice %d)\n", prefix, got.EndDate, got.NoticeDays)

	// ---------- renewal keeps history ----------
	c2, err := svc.RenewContract(ctx, c1.ID, hr.ContractInput{StartDate: "2027-01-01", EndDate: "2027-12-31", Reference: "C-1002"})
	must(err, prefix+"renew contract")
	if c2.SupersedesID != c1.ID {
		fail("renewal does not point at the old contract")
	}
	old, err := svc.GetContract(ctx, c1.ID)
	must(err, prefix+"read old contract")
	if old.Status != "renewed" {
		fail("old contract should be renewed, got %s", old.Status)
	}
	all, err := svc.ListContracts(ctx, empID, "", 0)
	must(err, prefix+"list contracts for person")
	if len(all) != 2 {
		fail("expected 2 contracts after renewal, got %d", len(all))
	}
	fmt.Printf("ok %srenewal keeps both contracts (%d rows)\n", prefix, len(all))

	// ---------- ending ----------
	must(svc.EndContract(ctx, c2.ID, "2027-06-30", "resigned"), prefix+"end contract")
	if err := svc.EndContract(ctx, c2.ID, "2027-07-01", "again"); err == nil {
		fail("contract ended twice")
	}
	fmt.Printf("ok %scontract ended once\n", prefix)

	// ---------- second employment for the same person ----------
	var emp2 string
	err = store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), `insert into employments (tenant_id, employee_id, code, kind, label, effective_from, status)
			values ($1,$2,'LECT','part_time','Lecturer','2026-01-01','active') returning id::text`, tenantID, empID).Scan(&emp2)
	})
	must(err, prefix+"second employment")
	c3, err := svc.CreateContract(ctx, hr.ContractInput{
		EmployeeID: empID, EmploymentID: emp2, ContractTypeCode: "part_time",
		Reference: "C-2001", StartDate: "2026-01-01", Activate: true,
	})
	must(err, prefix+"contract on second employment")
	if c3.EmploymentID != emp2 {
		fail("contract attached to the wrong employment")
	}
	fmt.Printf("ok %sone person holds two employments with separate contracts\n", prefix)

	// ---------- effective-dated change ----------
	ch, err := svc.ProposeChange(ctx, hr.ChangeInput{
		EmployeeID: empID, EmploymentID: emp2, Kind: "department",
		EffectiveFrom: "2026-05-01", Value: deptB, Reason: "moved to teaching",
	})
	must(err, prefix+"propose department change")
	if ch.Status != "pending" {
		fail("change should start pending")
	}
	// Nothing applies before approval.
	n, err := svc.ApplyDueChanges(ctx, "2026-06-01")
	must(err, prefix+"apply due changes before approval")
	if n != 0 {
		fail("unapproved change was applied")
	}
	if err := svc.DecideChange(ctx, ch.ID, true, "ok"); err != nil {
		fail("approve change: %v", err)
	}
	// Date not reached yet: still nothing.
	n, err = svc.ApplyDueChanges(ctx, "2026-04-30")
	must(err, prefix+"apply due changes before effective date")
	if n != 0 {
		fail("change applied before its effective date")
	}
	n, err = svc.ApplyDueChanges(ctx, "2026-05-01")
	must(err, prefix+"apply due changes on effective date")
	if n != 1 {
		fail("expected 1 applied change, got %d", n)
	}
	// Running again must apply nothing (idempotent).
	n, err = svc.ApplyDueChanges(ctx, "2026-05-01")
	must(err, prefix+"apply due changes again")
	if n != 0 {
		fail("change applied twice")
	}
	var deptOfEmp2, deptOfEmp1 string
	err = store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(context.Background(), `select coalesce(department_id::text,'') from employments where tenant_id=$1 and id=$2::uuid`, tenantID, emp2).Scan(&deptOfEmp2); err != nil {
			return err
		}
		return tx.QueryRow(context.Background(), `select coalesce(department_id::text,'') from employments where tenant_id=$1 and id=$2::uuid`, tenantID, c1.EmploymentID).Scan(&deptOfEmp1)
	})
	must(err, prefix+"read employments after change")
	if deptOfEmp2 != deptB {
		fail("change did not reach the second employment")
	}
	if deptOfEmp1 == deptB {
		fail("change leaked into the other employment")
	}
	fmt.Printf("ok %sdated change applied to one employment only\n", prefix)

	// Unknown change kind must be refused.
	if _, err := svc.ProposeChange(ctx, hr.ChangeInput{EmployeeID: empID, Kind: "salary", EffectiveFrom: "2026-05-01", Value: 1}); err == nil {
		fail("unknown change kind was accepted")
	}
	fmt.Printf("ok %sunknown change kind refused\n", prefix)

	// ---------- expiring contracts ----------
	// A live contract that ends soon must appear in the window, and one
	// that ends far away must not.
	c4, err := svc.CreateContract(ctx, hr.ContractInput{
		EmployeeID: empID, ContractTypeCode: "fixed_term", Reference: "C-3001",
		StartDate: "2026-01-01", EndDate: "2026-12-31", Activate: true,
	})
	must(err, prefix+"create expiring contract")
	exp, err := svc.ContractsExpiring(ctx, 30)
	must(err, prefix+"contracts expiring")
	found := false
	for _, c := range exp {
		if c.ID == c4.ID {
			found = true
		}
	}
	if !found {
		fail("contract ending this month is missing from the 30 day window")
	}
	// The ended contract must not appear.
	for _, c := range exp {
		if c.ID == c2.ID {
			fail("an ended contract appeared in the expiry window")
		}
	}
	fmt.Printf("ok %scontract expiry window returns %d live rows\n", prefix, len(exp))

	// ---------- tenant isolation ----------
	otherCtx := ctxFor(otherTenantID, otherUserID, "admin", "user")
	otherList, err := svc.ListContracts(otherCtx, "", "", 0)
	must(err, prefix+"other tenant list contracts")
	if len(otherList) != 0 {
		fail("other tenant saw %d contracts", len(otherList))
	}
	if _, err := svc.GetContract(otherCtx, c1.ID); err == nil {
		fail("other tenant read a contract by id")
	}
	fmt.Printf("ok %scontracts are isolated per company\n", prefix)

	_ = deptA
}
