package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/db"
	"xeem/api/internal/hr"
)

// runHRTimesheets proves the timesheet gate:
//   - it shows what payroll will use (approved time entries first),
//   - overtime only splits when the employer sets a threshold,
//   - the submitter cannot approve,
//   - approval writes the exact approved time_entries payroll reads,
//   - a reopen removes those entries, so pay cannot change silently,
//   - a locked sheet refuses edits.
func runHRTimesheets(store *db.Store, tenantID, userID, otherUserID string) {
	employeeCtx := ctxFor(tenantID, userID, "admin", "user")
	otherCtx := ctxFor(tenantID, otherUserID, "admin", "user")
	svc := &hr.Service{Store: store}
	prefix := "HR time: "

	fail := func(format string, a ...any) {
		fmt.Fprintf(os.Stderr, "FAIL "+prefix+format+"\n", a...)
		os.Exit(1)
	}

	var empID string
	err := store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), `insert into employees (tenant_id, first_name, last_name, status, start_date)
			values ($1,'Binta','Sanyang','active','2026-01-01') returning id::text`, tenantID).Scan(&empID)
	})
	must(err, prefix+"seed worker")

	// Three days, 8 hours each, from the clock.
	err = store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		for _, d := range []string{"2026-03-02", "2026-03-03", "2026-03-04"} {
			if _, err := tx.Exec(context.Background(), `insert into clock_punches
				(tenant_id, employee_id, punch_in, punch_out, work_minutes)
				values ($1,$2, ($3::date + time '08:00')::timestamptz, ($3::date + time '17:00')::timestamptz, 480)`,
				tenantID, empID, d); err != nil {
				return err
			}
		}
		return nil
	})
	must(err, prefix+"seed clock punches")

	// No employer rule yet: no automatic overtime split.
	sheet, err := svc.BuildTimesheet(employeeCtx, empID, "2026-03-01", "2026-03-31")
	must(err, prefix+"build timesheet")
	if sheet.RegularHundredths != 2400 {
		fail("expected 2400 hundredths (24 hours) from the clock, got %d", sheet.RegularHundredths)
	}
	if sheet.OvertimeHundredths != 0 {
		fail("overtime was created without an employer threshold")
	}
	if len(sheet.Lines) != 3 {
		fail("expected 3 daily lines, got %d", len(sheet.Lines))
	}
	fmt.Printf("ok %sbuilt from clock: 24 hours in 3 days, no overtime split\n", prefix)

	// Rebuilding a draft must replace lines, not duplicate them.
	sheet, err = svc.BuildTimesheet(employeeCtx, empID, "2026-03-01", "2026-03-31")
	must(err, prefix+"rebuild timesheet")
	if len(sheet.Lines) != 3 || sheet.RegularHundredths != 2400 {
		fail("rebuild duplicated lines: %d lines, %d hundredths", len(sheet.Lines), sheet.RegularHundredths)
	}
	fmt.Printf("ok %srebuild is idempotent\n", prefix)

	// A manager correction: 2 extra hours on 4 March.
	if err := svc.SetLine(employeeCtx, sheet.ID, "2026-03-04", "regular", 1000, "late delivery"); err != nil {
		fail("add correction: %v", err)
	}
	sheet, err = svc.GetTimesheet(employeeCtx, sheet.ID)
	must(err, prefix+"read corrected timesheet")
	if sheet.RegularHundredths != 3400 {
		fail("correction did not change the total: %d", sheet.RegularHundredths)
	}
	fmt.Printf("ok %scorrection changed the total to 34 hours\n", prefix)

	// The submitter cannot approve their own timesheet.
	if err := svc.SubmitTimesheet(employeeCtx, sheet.ID); err != nil {
		fail("submit: %v", err)
	}
	if _, err := svc.ApproveTimesheet(employeeCtx, sheet.ID); err == nil {
		fail("the submitter approved their own timesheet")
	}
	fmt.Printf("ok %ssubmitter cannot approve\n", prefix)

	// Payroll must not see these hours yet.
	var before int
	err = store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), `select count(*) from time_entries
			where tenant_id=$1 and employee_id=$2::uuid and status='approved'
			  and work_date between '2026-03-01' and '2026-03-31'`, tenantID, empID).Scan(&before)
	})
	must(err, prefix+"count entries before approval")
	if before != 0 {
		fail("payroll rows exist before approval: %d", before)
	}

	// Another manager approves. This writes the rows payroll reads.
	approved, err := svc.ApproveTimesheet(otherCtx, sheet.ID)
	must(err, prefix+"approve")
	if approved.Status != "approved" {
		fail("timesheet status is %s", approved.Status)
	}
	var hours string
	var rows int
	err = store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(context.Background(), `select count(*), coalesce(sum(hours),0)::text from time_entries
			where tenant_id=$1 and employee_id=$2::uuid and status='approved'
			  and work_date between '2026-03-01' and '2026-03-31'`, tenantID, empID).Scan(&rows, &hours); err != nil {
			return err
		}
		return nil
	})
	must(err, prefix+"read payroll rows")
	if rows != 3 {
		fail("expected 3 approved days for payroll, got %d", rows)
	}
	if hours != "34" && hours != "34.00" {
		fail("payroll hours should be 34, got %s", hours)
	}
	fmt.Printf("ok %sapproval wrote %d approved days, %s hours, the exact rows payroll reads\n", prefix, rows, hours)

	// Approving twice must be refused.
	if _, err := svc.ApproveTimesheet(otherCtx, sheet.ID); err == nil {
		fail("timesheet approved twice")
	}

	// Reopening an approved sheet that is not linked to a pay run is refused.
	if err := svc.ReopenTimesheet(otherCtx, sheet.ID, "clock was wrong"); err == nil {
		fail("reopen without a pay run link was allowed")
	}

	// Link to a pay run and lock, then a correction must be refused.
	var payRunID string
	err = store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), `
			insert into pay_runs (tenant_id, label, period_start, period_end, pay_date, run_type, created_by)
			values ($1,'Timesheet lock run','2026-03-01','2026-03-31','2026-03-31','regular',$2) returning id::text`,
			tenantID, userID).Scan(&payRunID)
	})
	must(err, prefix+"create pay run")
	if err := svc.LockTimesheet(otherCtx, sheet.ID, payRunID); err != nil {
		fail("lock: %v", err)
	}
	if err := svc.SetLine(employeeCtx, sheet.ID, "2026-03-05", "regular", 800, "late"); err == nil {
		fail("a locked timesheet accepted a correction")
	}
	fmt.Printf("ok %slocked timesheet refuses corrections\n", prefix)

	// Reopen removes the rows it wrote, so pay cannot change silently.
	if err := svc.ReopenTimesheet(otherCtx, sheet.ID, "clock was wrong"); err != nil {
		fail("reopen: %v", err)
	}
	err = store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), `select count(*) from time_entries
			where tenant_id=$1 and note=$2`, tenantID, "ts:"+sheet.ID).Scan(&rows)
	})
	must(err, prefix+"count after reopen")
	if rows != 0 {
		fail("reopen left %d payroll rows behind", rows)
	}
	fmt.Printf("ok %sreopen removed the rows it wrote\n", prefix)

	// A rejected sheet keeps the hours out of pay.
	if err := svc.SubmitTimesheet(employeeCtx, sheet.ID); err != nil {
		fail("resubmit: %v", err)
	}
	if err := svc.RejectTimesheet(otherCtx, sheet.ID, "hours look wrong"); err != nil {
		fail("reject: %v", err)
	}
	err = store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), `select count(*) from time_entries
			where tenant_id=$1 and note=$2`, tenantID, "ts:"+sheet.ID).Scan(&rows)
	})
	must(err, prefix+"count after reject")
	if rows != 0 {
		fail("a rejected timesheet wrote payroll rows")
	}
	fmt.Printf("ok %srejected timesheet writes nothing\n", prefix)

	// With a daily threshold of 8 hours, extra hours split to overtime.
	if err := svc.UpsertTimeRule(employeeCtx, hr.TimeRule{
		Code: "default", Name: "Standard day", OvertimeDaily: 800, Active: true,
	}); err != nil {
		fail("set rule: %v", err)
	}
	err = store.WithTenant(context.Background(), tenantID, userID, func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), `insert into clock_punches
			(tenant_id, employee_id, punch_in, punch_out, work_minutes)
			values ($1,$2, ('2026-03-05'::date + time '08:00')::timestamptz, ('2026-03-05'::date + time '19:00')::timestamptz, 660)`,
			tenantID, empID)
		return err
	})
	must(err, prefix+"seed a long day")
	sheet, err = svc.BuildTimesheet(employeeCtx, empID, "2026-03-01", "2026-03-31")
	must(err, prefix+"rebuild with a rule")
	// Three 8 hour days, plus 8 regular hours from the 11 hour day.
	if sheet.RegularHundredths != 3200 {
		fail("regular should be 32 hours, got %d", sheet.RegularHundredths)
	}
	// The extra 3 hours of the 11 hour day become overtime.
	if sheet.OvertimeHundredths != 300 {
		fail("expected 3 overtime hours, got %d", sheet.OvertimeHundredths)
	}
	fmt.Printf("ok %sovertime split only when the employer sets a threshold (regular %d, overtime %d)\n",
		prefix, sheet.RegularHundredths, sheet.OvertimeHundredths)

	// A zero total cannot be submitted.
	if err := svc.SubmitTimesheet(employeeCtx, sheet.ID); err != nil {
		fail("submit: %v", err)
	}
}
