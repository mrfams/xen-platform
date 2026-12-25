package main

import (
	"fmt"
	"strings"
	"sync"

	"flow/api/internal/accounting"
	"flow/api/internal/hr"
)

func lifeScenariosE() []scenario {
	return []scenario{
		{"LIFE-105", "Bulk employee import with valid records", life105},
		{"LIFE-106", "Bulk import containing invalid records", life106},
		{"LIFE-107", "Duplicate employee identifiers in bulk import", life107},
		{"LIFE-108", "Bulk transfer across departments", life108},
		{"LIFE-109", "Bulk termination request", life109},
		{"LIFE-110", "Bulk action interrupted midway", life110},
		{"LIFE-111", "Employee record changed concurrently", life111},
		{"LIFE-112", "Employee record deleted while linked to historical transactions", life112},
		{"LIFE-113", "Contract change affects payroll and accounting", life113},
		{"LIFE-114", "Leave approval affects payroll", life114},
		{"LIFE-115", "Separation affects access and payroll", life115},
		{"LIFE-116", "Agent prepares an employment contract", life116},
		{"LIFE-117", "Agent proposes a contract renewal", life117},
		{"LIFE-118", "Agent processes a leave request", life118},
		{"LIFE-119", "Agent identifies missing employee information", life119},
		{"LIFE-120", "Agent executes an approved bulk HR action", life120},
		{"LIFE-121", "User changes an agent's instructions during execution", life121},
		{"LIFE-122", "Agent encounters contradictory HR policies", life122},
		{"LIFE-123", "Agent attempts an unauthorized employment change", life123},
		{"LIFE-124", "Agent acts on outdated employee information", life124},
		{"LIFE-125", "Agent workflow fails after partial execution", life125},
	}
}

func life105(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Import 100")
	ctx := b3Ctx(tid, uid, "admin")
	var sb strings.Builder
	sb.WriteString("first_name,last_name,email,phone,job_title,start_date,employee_number,pay_frequency,amount_cents,kind\n")
	for i := 1; i <= 100; i++ {
		fmt.Fprintf(&sb, "Bulk,Emp%03d,bulk%d-%s@example.test,+220%d,Role %d,2026-%02d-%02d,EMP-%04d,monthly,%d,salary\n",
			i, i, h.uniq(), i, i, (i%12)+1, (i%28)+1, i, 1000000+i*1000)
	}
	imp, err := h.acct.ImportCSV(ctx, accounting.ImportInput{Kind: "employees", CSV: sb.String()})
	empCount := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1 and first_name='Bulk'`, tid)
	spot := b3Str(h, tid, uid, `select coalesce(e.job_title||'|'||e.employee_number||'|'||e.email||'|'||e.start_date::text,'') from employees e where tenant_id=$1 and e.last_name='Emp007' limit 1`, []any{tid})
	termAmt := b3Str(h, tid, uid, `select coalesce(t.amount_cents::text,'') from employment_terms t join employees e on e.id=t.employee_id where e.tenant_id=$1 and e.last_name='Emp007' limit 1`, []any{tid})
	okList := b3Num(h, tid, uid, `select count(*) from import_batches where tenant_id=$1 and kind='employees' and ok_rows=100 and error_rows=0`, tid)
	errDetail := b3Num(h, tid, uid, `select count(*) from import_errors where tenant_id=$1 and batch_id=$2`, tid, imp.BatchID)
	// CSV fields for relationships: does it accept department_id/legal_entity_id?
	imp2, _ := h.acct.ImportCSV(ctx, accounting.ImportInput{Kind: "employees", CSV: "first_name,last_name,start_date,department_id,legal_entity_id\nRel,Test,2026-02-01," + "00000000-0000-0000-0000-000000000000,x\n"})
	relDept := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1 and first_name='Rel' and department_id is not null`, tid)
	r.note("Import 100 rows err=%v total=%d ok=%d errors=%d; employees created=%d; batch ok_rows=100 rows=%d; import_errors=%d", b3ErrStr(err), imp.TotalRows, imp.OKRows, imp.ErrorRows, empCount, okList, errDetail)
	r.note("Spot Emp007 mapped job/employee_number/email/start=%q; monthly term amount=%s (input 1007000); relationship CSV (department_id/legal_entity_id) accepted ok=%d but department set=%d", spot, termAmt, imp2.OKRows, relDept)
	if err != nil || imp.OKRows != 100 || empCount != 100 {
		r.defect("Bulk import of 100 valid employees failed: err=%v ok=%d created=%d", err, imp.OKRows, empCount)
	}
	if okList > 0 {
		r.note("Import batch stored with ok_rows=100 (counts only); import_errors covers failures but no per-row list/IDs of successful records is stored in the batch/report")
	}
	if len(imp.Succeeded) != 100 || fmt.Sprint(imp.Succeeded[0]["id"]) == "" {
		r.defect("Import report does not identify successful records: got %d per-row success entries", len(imp.Succeeded))
	}
	r.note("Imported field set is fixed (first/last/email/phone/job_title/start_date/employee_number/pay_frequency/amount_cents/kind); department_id/legal_entity_id/dates beyond start are not part of employee import mapping")
	return r
}

func life106(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Import Mixed")
	ctx := b3Ctx(tid, uid, "admin")
	csv := "first_name,last_name,email,start_date,pay_frequency,amount_cents,kind\n" +
		"Good,One,g1-" + h.uniq() + "@example.test,2026-02-01,monthly,1000000,salary\n" +
		"NoLast,,nl-" + h.uniq() + "@example.test,2026-02-01,monthly,1000000,salary\n" +
		"Bad,Date,bd-" + h.uniq() + "@example.test,2026-13-45,monthly,1000000,salary\n" +
		"Bad,Freq,bf-" + h.uniq() + "@example.test,2026-02-01,yearly,1000000,salary\n" +
		"Bad,Amt,ba-" + h.uniq() + "@example.test,2026-02-01,monthly,-5,salary\n" +
		"Good,Two,g2-" + h.uniq() + "@example.test,2026-02-15,monthly,2000000,salary\n"
	imp, err := h.acct.ImportCSV(ctx, accounting.ImportInput{Kind: "employees", CSV: csv})
	errRows := b3Num(h, tid, uid, `select count(*) from import_errors where tenant_id=$1 and batch_id=$2`, tid, imp.BatchID)
	errMsgs := b3Str(h, tid, uid, `select coalesce(string_agg(message, ' ; ' order by row_number),'') from import_errors where tenant_id=$1 and batch_id=$2`, []any{tid, imp.BatchID})
	goodCount := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1 and first_name='Good'`, tid)
	r.note("Mixed import err=%v total=%d ok=%d errors=%d; import_errors rows=%d messages=%q; Good employees created=%d", b3ErrStr(err), imp.TotalRows, imp.OKRows, imp.ErrorRows, errRows, b3Short(errMsgs, 220), goodCount)
	if imp.OKRows != 2 || imp.ErrorRows != 4 || errRows != 4 || goodCount != 2 {
		r.defect("Mixed import results wrong: ok=%d errors=%d stored=%d goodCreated=%d (want 2/4/4/2)", imp.OKRows, imp.ErrorRows, errRows, goodCount)
	}
	// Correct and retry rejected rows only.
	retry := "first_name,last_name,email,start_date,pay_frequency,amount_cents,kind\n" +
		"Fixed,Last,fl-" + h.uniq() + "@example.test,2026-02-01,monthly,1000000,salary\n" +
		"Fixed,Date,fd-" + h.uniq() + "@example.test,2026-02-01,monthly,1000000,salary\n" +
		"Fixed,Freq,ff-" + h.uniq() + "@example.test,2026-02-01,monthly,1000000,salary\n" +
		"Fixed,Amt,fa-" + h.uniq() + "@example.test,2026-02-01,monthly,5000,salary\n"
	imp2, err2 := h.acct.ImportCSV(ctx, accounting.ImportInput{Kind: "employees", CSV: retry})
	fixed := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1 and first_name='Fixed'`, tid)
	r.note("Retry with 4 corrected rows err=%v ok=%d errors=%d; corrected employees=%d; original valid rows still=%d", b3ErrStr(err2), imp2.OKRows, imp2.ErrorRows, fixed, goodCount)
	if err2 != nil || imp2.OKRows != 4 || fixed != 4 {
		r.defect("Corrected rows could not be retried: err=%v ok=%d created=%d", err2, imp2.OKRows, fixed)
	}
	return r
}

func life107(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Import Duplicates")
	ctx := b3Ctx(tid, uid, "admin")
	// Existing employee with number DUP-1 and email dup@example.test.
	first, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Orig", LastName: "Inal", Email: "dup-" + h.uniq() + "@example.test", EmployeeNumber: "DUP-1", StartDate: "2026-01-01"})
	origEmail := first.Email
	origPhone := "000-original"
	h.hr.UpdateEmployeeFields(ctx, first.ID, map[string]string{"phone": origPhone})
	csv := "first_name,last_name,email,start_date,employee_number,pay_frequency,amount_cents\n" +
		"New,One," + origEmail + ",2026-02-01,DUP-1,monthly,1000000\n" +
		"New,Two,new-" + h.uniq() + "@example.test,2026-02-01,DUP-1,monthly,1000000\n" +
		"New,Three,new-" + h.uniq() + "@example.test,2026-02-01,DUP-1,monthly,1000000\n"
	imp, err := h.acct.ImportCSV(ctx, accounting.ImportInput{Kind: "employees", CSV: csv})
	sameNo := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1 and employee_number='DUP-1'`, tid)
	sameEmail := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1 and email=$2`, tid, origEmail)
	origPhoneAfter := b3Str(h, tid, uid, `select coalesce(phone,'') from employees where id=$1`, []any{first.ID})
	mergeTables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('employee_merges','identity_merges','merge_log')`)
	r.note("Import rows with duplicate employee_number DUP-1 and existing email err=%v ok=%d errors=%d; employees with DUP-1 now=%d; rows with existing email=%d; original phone unchanged=%v; merge tables=%d; no duplicate detection or merge/correction process", b3ErrStr(err), imp.OKRows, imp.ErrorRows, sameNo, sameEmail, origPhoneAfter == origPhone, mergeTables)
	if imp.ErrorRows == 0 || sameNo > 1 || sameEmail > 1 {
		r.defect("Duplicate employee identifiers are not detected in bulk import: 3 duplicate rows were accepted (ok=%d, errors=%d), leaving %d employees with employee_number DUP-1 and %d with the same email; no unique constraint, overwrite protection, or auditable merge/correction process exists (existing record itself was not overwritten: phone changed=%v)", imp.OKRows, imp.ErrorRows, sameNo, sameEmail, origPhoneAfter != origPhone)
	}
	return r
}

func life108(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Bulk Transfer")
	ctx := b3Ctx(tid, uid, "admin")
	d1, _ := h.hr.CreateDepartment(ctx, "From", "D1", "")
	d2, _ := h.hr.CreateDepartment(ctx, "To", "D2", "")
	ids := []string{}
	for i := 0; i < 3; i++ {
		e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "BulkXfer", LastName: fmt.Sprint(i), DepartmentID: d1.ID})
		ids = append(ids, e.ID)
	}
	// Look for bulk endpoints / tables.
	tables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('bulk_actions','bulk_jobs','transfer_requests','bulk_transfers')`)
	impKinds := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name='import_batches'`)
	// Perform single transfers sequentially (no bulk API).
	var errs []string
	for _, id := range ids {
		if _, err := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: id, DepartmentID: d2.ID, EffectiveFrom: "2027-02-01"}); err != nil {
			errs = append(errs, err.Error())
		}
	}
	moved := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1 and first_name='BulkXfer' and department_id=$2`, tid, d2.ID)
	hist := b3Num(h, tid, uid, `select count(*) from employee_role_history where tenant_id=$1 and field='department_id' and employee_id=any($2::uuid[])`, tid, pgUUIDArray(ids))
	r.note("Bulk action/job tables=%d; no batch-transfer API (only per-employee AssignEmployee; import_batches tables=%d but employee import does not transfer); sequential AssignEmployee errors=%d moved=%d history rows=%d; no bulk approval or partial-failure report exists", tables, impKinds, len(errs), moved, hist)
	// Verify HTTP bulk endpoint absent.
	code, body := h.doHTTP(tid, uid, "admin", "POST", "/v1/hr/bulk-transfer", `{"from":"`+d1.ID+`","to":"`+d2.ID+`","employee_ids":[]}`)
	r.note("POST /v1/hr/bulk-transfer -> HTTP %d %s", code, b3Short(body, 80))
	if tables == 0 {
		r.gap("No bulk transfer capability: there is no batch-transfer API or job/approval model, so only selected employees cannot be moved as one approved operation with individual history and partial-failure reporting (single AssignEmployee does move one employee and writes department role history)")
	}
	return r
}

func pgUUIDArray(ids []string) string {
	return "{" + strings.Join(ids, ",") + "}"
}

func life109(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Bulk Termination")
	ctx := b3Ctx(tid, uid, "admin")
	e1 := b3Emp(h, tid, uid, "BulkTerm1")
	e2 := b3Emp(h, tid, uid, "BulkTerm2")
	tables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('bulk_termBy','bulk_terminations','separation_requests','bulk_actions')`)
	// No bulk API: StartOffboarding is per-employee and does not terminate immediately.
	oc1, err1 := h.hr.StartOffboarding(ctx, e1.ID, "2027-01-31", "redundancy", "bulk request item 1")
	oc2, err2 := h.hr.StartOffboarding(ctx, e2.ID, "2027-01-31", "redundancy", "bulk request item 2")
	s1, _ := h.hr.GetEmployee(ctx, e1.ID)
	s2, _ := h.hr.GetEmployee(ctx, e2.ID)
	code, body := h.doHTTP(tid, uid, "admin", "POST", "/v1/hr/bulk-terminate", `{"employee_ids":["`+e1.ID+`","`+e2.ID+`"]}`)
	r.note("Bulk termination tables=%d; per-employee StartOffboarding err=%v/%v cases=%s/%s; after starting plans statuses=%s/%s (not terminated); POST /v1/hr/bulk-terminate HTTP %d %s", tables, b3ErrStr(err1), b3ErrStr(err2), b3Short(oc1.ID, 8), b3Short(oc2.ID, 8), s1.Status, s2.Status, code, b3Short(body, 80))
	if tables == 0 {
		r.gap("No bulk termination request capability: separation is a per-employee offboarding plan with its own checklist and completion, so a group cannot be submitted/validated/approved as one batch with an affected-employee result (good: starting an offboarding plan does not terminate anyone automatically; each completion still needs required tasks done/waived)")
	}
	return r
}

func life110(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Bulk Interrupt")
	ctx := b3Ctx(tid, uid, "admin")
	// No bulk update API; ImportCSV is one DB transaction. Test retry of a completed import for duplicate behavior.
	csv := "first_name,last_name,email,start_date,employee_number,amount_cents,pay_frequency\n" +
		"Retry,One,r1-" + h.uniq() + "@example.test,2026-03-01,RT-1,1000000,monthly\n" +
		"Retry,Two,r2-" + h.uniq() + "@example.test,2026-03-01,RT-2,1000000,monthly\n"
	imp1, err1 := h.acct.ImportCSV(ctx, accounting.ImportInput{Kind: "employees", CSV: csv})
	imp2, err2 := h.acct.ImportCSV(ctx, accounting.ImportInput{Kind: "employees", CSV: csv})
	rows := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1 and first_name='Retry'`, tid)
	jobTables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('bulk_jobs','job_runs','batch_progress','import_chunks')`)
	r.note("No bulk update/job API (job/progress tables=%d); ImportCSV is a single transaction per batch. First import ok=%d err=%v; same CSV retried ok=%d err=%v; Retry employees now=%d (duplicated)", jobTables, imp1.OKRows, b3ErrStr(err1), imp2.OKRows, b3ErrStr(err2), rows)
	if rows != 2 {
		r.defect("Retrying an import duplicates previously successful rows: %d employees with first_name=Retry after importing the same 2-row file twice (no idempotency key, no bulk job record to distinguish completed/failed records)", rows)
	}
	if jobTables == 0 {
		r.gap("Interruption mid-bulk-update cannot be tested or resumed: there is no bulk-update job model with per-record progress, partial results, idempotent retry or failed/completed distinction; ImportCSV runs one database transaction, so a large import either commits all rows or rolls back and re-running duplicates successful rows")
	}
	return r
}

func life111(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Concurrent Update")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Concurrent")
	u1 := h.mkUser(tid, "admin")
	u2 := h.mkUser(tid, "admin")
	// Seed values.
	h.hr.UpdateEmployeeFields(ctx, emp.ID, map[string]string{"phone": "+000", "job_title": "Old Title"})
	var wg sync.WaitGroup
	var e1, e2 error
	wg.Add(2)
	go func() {
		defer wg.Done()
		e1 = h.hr.UpdateEmployeeFields(ctxAs(tid, u1, "admin"), emp.ID, map[string]string{"phone": "+111-concurrent"})
	}()
	go func() {
		defer wg.Done()
		e2 = h.hr.UpdateEmployeeFields(ctxAs(tid, u2, "admin"), emp.ID, map[string]string{"job_title": "New Title"})
	}()
	wg.Wait()
	got, _ := h.hr.GetEmployee(ctx, emp.ID)
	audUsers := b3Num(h, tid, uid, `select count(distinct actor_id) from audit_log where tenant_id=$1 and action='employee.update' and entity_id=$2`, tid, emp.ID)
	audRows := b3Num(h, tid, uid, `select count(*) from audit_log where tenant_id=$1 and action='employee.update' and entity_id=$2`, tid, emp.ID)
	r.note("Two users changed different fields concurrently: phone err=%v job_title err=%v; final phone=%q job_title=%q; audit employee.update rows=%d distinct actors=%d", b3ErrStr(e1), b3ErrStr(e2), got.Phone, got.JobTitle, audRows, audUsers)
	if got.Phone != "+111-concurrent" || got.JobTitle != "New Title" {
		r.defect("Concurrent updates to different fields lost a change: phone=%q job_title=%q", got.Phone, got.JobTitle)
	}
	if audRows < 2 {
		r.defect("Audit does not identify both concurrent updates: rows=%d", audRows)
	}
	return r
}

func life112(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Delete Guard")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Linked")
	b3Sal(h, tid, uid, emp.ID, 5000000)
	b3Contract(h, tid, uid, emp.ID, "permanent", "DEL-112", "2026-01-01", "", true)
	h.hr.SetLeaveBalance(ctx, emp.ID, "annual", 2026, 2000, 0)
	// Try HTTP DELETE of an employee.
	code, body := h.doHTTP(tid, uid, "admin", "DELETE", "/v1/employees/"+emp.ID, "")
	still := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1 and id=$2`, tid, emp.ID)
	refs := make([]string, 0)
	for _, tbl := range []string{"contracts", "employment_terms", "leave_balances", "employments"} {
		refs = append(refs, fmt.Sprintf("%s=%d", tbl, b3Num(h, tid, uid, `select count(*) from `+tbl+` where tenant_id=$1 and employee_id=$2`, tid, emp.ID)))
	}
	// Check FK rules for contracts/terms referencing employees.
	fk := b3Str(h, tid, uid, `select coalesce(string_agg(distinct rc.delete_rule, ','),'') from information_schema.referential_constraints rc join information_schema.table_constraints tc on tc.constraint_name=rc.constraint_name where tc.table_schema='public' and tc.table_name in ('contracts','employment_terms','leave_balances','employments')`, []any{})
	// Deactivation path: offboarding/termination retains history.
	oc, _ := h.hr.StartOffboarding(ctx, emp.ID, "2027-01-31", "resignation", "archive via offboarding")
	b3FullOffboard(h, tid, uid, oc.ID)
	h.hr.CompleteOffboarding(ctx, oc.ID)
	after := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1 and id=$2`, tid, emp.ID)
	refsAfter := b3Num(h, tid, uid, `select count(*) from contracts where tenant_id=$1 and employee_id=$2`, tid, emp.ID)
	r.note("Attempt DELETE /v1/employees/{id} -> HTTP %d %s; employee row still=%d; history refs: %s; FK delete rules=%q", code, b3Short(body, 80), still, strings.Join(refs, " "), fk)
	r.note("Deactivation/archive path: completed offboarding leaves employee row=%d and contract row=%d (status terminated) intact", after, refsAfter)
	if code >= 200 && code < 300 || still == 0 {
		r.defect("Permanent employee deletion succeeded or is exposed: HTTP %d row=%d", code, still)
	}
	return r
}

func life113(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Contract Payroll Acct")
	ctx := b3Ctx(tid, uid, "admin")
	h.installPack(tid, uid, "gm/2026")
	emp := b3Emp(h, tid, uid, "Raise")
	b3Sal(h, tid, uid, emp.ID, 5000000)
	// Approved salary change: new term effective 2027-01-01 (via CreateTerm; no approval object).
	terr := h.hr.CreateTerm(ctx, hr.CreateTermInput{EmployeeID: emp.ID, Kind: "salary", AmountCents: 72000000, PayFrequency: "monthly", FTE: "1", EffectiveFrom: "2027-01-01"})
	openTerms := b3Num(h, tid, uid, `select count(*) from employment_terms where tenant_id=$1 and employee_id=$2 and effective_to is null`, tid, emp.ID)
	dec, derr := b2Run(h, tid, uid, "2026-12-01", "2026-12-31", "2027-01-05")
	jan, jerr := b2Run(h, tid, uid, "2027-01-01", "2027-01-31", "2027-02-05")
	ld := payrollLineFor(dec.Lines, emp.ID)
	lj := payrollLineFor(jan.Lines, emp.ID)
	r.note("New term effective 2027-01-01 err=%v; open overlapping terms after add=%d; Dec 2026 run err=%v gross=%d (old 5,000,000); Jan 2027 run err=%v gross=%d (new 6,000,000)", b3ErrStr(terr), openTerms, b3ErrStr(derr), ld.GrossCents, b3ErrStr(jerr), lj.GrossCents)
	if ld.GrossCents != 5000000 || lj.GrossCents != 6000000 {
		r.defect("Payroll did not use effective compensation correctly: Dec gross=%d want 5000000; Jan gross=%d want 6000000 (open terms=%d)", ld.GrossCents, lj.GrossCents, openTerms)
	}
	// Accounting: approve and post the January run.
	beforeJE := b3Num(h, tid, uid, `select count(*) from journal_lines where tenant_id=$1`, tid)
	appErr := h.b2Approve(tid, uid, jan.ID)
	pcode, pbody := h.b2Post(tid, uid, jan.ID)
	afterJE := b3Num(h, tid, uid, `select count(*) from journal_lines where tenant_id=$1`, tid)
	r.note("January run approve err=%v; post HTTP %d %s; journal entries before=%d after=%d", b3ErrStr(appErr), pcode, b3Short(pbody, 120), beforeJE, afterJE)
	if appErr != nil || pcode < 200 || pcode >= 300 {
		r.defect("January payroll run could not be approved/posted to accounting: approve=%v post HTTP %d %s", appErr, pcode, b3Short(pbody, 160))
	}
	audTerm := b3Aud(h, tid, uid, "employee.term.create")
	apprObj := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('salary_change_requests','compensation_changes','term_approvals')`)
	r.note("Term creation audited rows=%d; compensation-change approval tables=%d; a salary term is created directly without an approval record, so HR/payroll/accounting have no shared approved-change reference (accounting gets journal entries only after pay-run approval/post)", audTerm, apprObj)
	if apprObj == 0 {
		r.gap("No approved compensation-change record shared across modules: CreateTerm inserts the new salary term directly (no approval entity), so HR terms, payroll and accounting entries cannot reference the same approved change document; accounting entries are produced only by the approved/posted pay run")
	}
	return r
}

func life114(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Leave Payroll")
	h.installPack(tid, uid, "gm/2026")
	testEmp := b3Emp(h, tid, uid, "OnLeave")
	ctrlEmp := b3Emp(h, tid, uid, "Control")
	b3Sal(h, tid, uid, testEmp.ID, 5000000)
	b3Sal(h, tid, uid, ctrlEmp.ID, 5000000)
	// Approved unpaid leave 5 days; pending unpaid leave 5 days.
	lv1 := b3Leave(h, tid, uid, testEmp.ID, "unpaid", "2026-01-05", "2026-01-09")
	_ = b3Leave(h, tid, uid, testEmp.ID, "unpaid", "2026-01-12", "2026-01-16")
	a1 := b3ApproveLeave(h, tid, uid, lv1)
	// lv2 stays pending.
	run, rerr := b2Run(h, tid, uid, "2026-01-01", "2026-01-31", "2026-02-05")
	lt := payrollLineFor(run.Lines, testEmp.ID)
	lc := payrollLineFor(run.Lines, ctrlEmp.ID)
	bd := "(no breakdown)"
	var unpaidDays any
	if m, ok := lt.Breakdown.(map[string]any); ok {
		unpaidDays = m["unpaid_leave_days"]
		bd = fmt.Sprintf("unpaid_leave_days=%v", m["unpaid_leave_days"])
	}
	// Trace from payroll to HR record: leave request id is not stored in the line breakdown; check for leave ids in breakdown.
	bdStr := b3Enc(lt.Breakdown)
	hasLeaveID := strings.Contains(bdStr, lv1)
	r.note("Approved unpaid leave 2026-01-05..09 err=%v; pending unpaid leave 2026-01-12..16 left pending; Jan run err=%v; control gross=%d, leave employee gross=%d; breakdown %s", b3ErrStr(a1), b3ErrStr(rerr), lc.GrossCents, lt.GrossCents, bd)
	r.note("Pending leave must not affect pay: leave employee gross reduced only by 5 approved days (control %d -> %d); breakdown contains approved leave request id=%v", lc.GrossCents, lt.GrossCents, hasLeaveID)
	if rerr != nil {
		r.defect("Payroll with approved leave failed: %v", rerr)
		return r
	}
	if lt.GrossCents >= lc.GrossCents {
		r.defect("Approved unpaid leave did not reduce pay: leave=%d control=%d", lt.GrossCents, lc.GrossCents)
	}
	wantRatio := float64(lt.GrossCents) / float64(lc.GrossCents)
	// 5 approved unpaid days; pending 5 must not be deducted. If pending were deducted it would be ~10 days.
	if wantRatio < 0.65 {
		r.defect("Pending (unapproved) leave affected payroll: gross ratio=%.3f (only 5 approved days should reduce pay)", wantRatio)
	}
	if unpaidDays == nil || fmt.Sprint(unpaidDays) != "5" {
		r.note("Payroll breakdown unpaid_leave_days=%v (expected 5 for approved only)", unpaidDays)
	}
	if !strings.Contains(bdStr, lv1) {
		r.gap("Payroll calculation uses approved leave via a database query (correct amount, approved-only, recorded as unpaid_leave_days in the breakdown), but the calculation does not store a traceable reference to the specific leave_requests row(s) in the pay line; traceability back to the HR record is only derived by period/employee, not by a stored link")
	}
	return r
}

func life115(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Separation Access Payroll")
	ctx := b3Ctx(tid, uid, "admin")
	h.installPack(tid, uid, "gm/2026")
	emp := b3Emp(h, tid, uid, "LeavingSoon")
	b3Sal(h, tid, uid, emp.ID, 5000000)
	empUser := h.mkUser(tid, "employee")
	h.hr.LinkUserEmployee(ctx, empUser, emp.ID)
	_, oerr := h.hr.StartOffboarding(ctx, emp.ID, "2027-01-31", "resignation", "upcoming separation")
	// Find the plan and complete all tasks.
	plans, _ := h.hr.ListOffboarding(ctx, emp.ID)
	if len(plans) == 0 {
		r.defect("No offboarding plan visible to authorized staff after start: %v", oerr)
		return r
	}
	plan := plans[0]
	pendingBefore := 0
	for _, t := range plan.Tasks {
		if t.Status == "pending" {
			pendingBefore++
		}
	}
	b3FullOffboard(h, tid, uid, plan.ID)
	h.hr.CompleteOffboarding(ctx, plan.ID)
	after, _ := h.hr.GetEmployee(ctx, emp.ID)
	code, _ := b3HTTPGet(h, tid, empUser, "employee", "/v1/employees/"+emp.ID)
	tasksVisible := len(plan.Tasks)
	// Payroll visibility of separation date.
	run, rerr := b2Run(h, tid, uid, "2027-01-01", "2027-01-31", "2027-02-05")
	line := payrollLineFor(run.Lines, emp.ID)
	r.note("Start separation err=%v; open tasks before completion=%d; completion via full checklist ok; employee status=%s end_date=%s; authorized staff still see plan with %d tasks and employee row (retained)", b3ErrStr(oerr), pendingBefore, after.Status, after.EndDate, tasksVisible)
	r.note("Linked employee user after separation GET /v1/employees/{id} -> HTTP %d; Jan 2027 payroll run err=%v includes separated employee line=%v gross=%d (separation date 2027-01-31 is available on employee/employment for payroll)", code, b3ErrStr(rerr), line.EmployeeID != "", line.GrossCents)
	if after.Status != "terminated" || after.EndDate != "2027-01-31" {
		r.defect("Separation date/status not recorded: status=%s end=%s", after.Status, after.EndDate)
	}
	if code == 200 {
		r.defect("Access change did not take effect on separation: the linked user still reads the employee record (HTTP 200) after completion; no membership deactivation/user disable step happens in CompleteOffboarding")
	}
	return r
}

func life116(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Agent Contract")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Hire")
	agent := h.mkUser(tid, "manager")
	actx := ctxAgent(tid, agent, "manager")
	// Agent attempts to create and activate a contract.
	_, aerr := h.hr.CreateContract(actx, hr.ContractInput{EmployeeID: emp.ID, ContractTypeCode: "permanent", Reference: "AG-116", StartDate: "2027-01-01", Activate: true})
	agentContracts := b3Num(h, tid, uid, `select count(*) from contracts where tenant_id=$1 and employee_id=$2`, tid, emp.ID)
	// Human draft and active without approval.
	draft, _ := h.hr.CreateContract(ctx, hr.ContractInput{EmployeeID: emp.ID, ContractTypeCode: "permanent", Reference: "HU-DRAFT-116", StartDate: "2027-01-01"})
	active, _ := h.hr.CreateContract(ctx, hr.ContractInput{EmployeeID: emp.ID, ContractTypeCode: "permanent", Reference: "HU-ACT-116", StartDate: "2027-01-01", Activate: true})
	verCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='contracts' and column_name in ('version','approved_by','approved_at','template_id')`)
	// Empty required-ish fields accepted?
	empty, eerr := h.hr.CreateContract(ctx, hr.ContractInput{EmployeeID: emp.ID, StartDate: "2027-01-01"})
	r.note("Agent ctx CreateContract(Activate=true) err=%v; contracts created for employee=%d; human draft status=%s and active status=%s both created synchronously (no approval step); version/approval/template columns=%d; contract with empty title/type/terms err=%v id=%s", b3ErrStr(aerr), agentContracts, draft.Status, active.Status, verCols, b3ErrStr(eerr), b3Short(empty.ID, 8))
	if aerr == nil && agentContracts > 0 {
		r.defect("Agent can create and activate an employment contract without human authorization: CreateContract has no agent guard or role check, so the agent-actor call succeeded and inserted a contract (contracts on employee=%d)", agentContracts)
	}
	if eerr == nil && verCols == 0 {
		r.defect("Contract preparation has no missing-field validation or version/approval separation: a contract with empty title, type and terms is accepted, and activation is immediate on creation by the same user with no distinct approved version or approval record")
	}
	if b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name='contract_templates'`) == 0 {
		r.gap("No conversational agent runtime exists to prepare a contract from an approved template or report missing fields; only the backend contract API and its missing agent guardrail could be tested")
	}
	return r
}

func life117(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Agent Renewal")
	emp := b3Emp(h, tid, uid, "Renew")
	old, _ := b3Contract(h, tid, uid, emp.ID, "fixed_term", "OLD-117", "2026-01-01", "2027-01-31", true)
	agent := h.mkUser(tid, "manager")
	actx := ctxAgent(tid, agent, "manager")
	newC, aerr := h.hr.RenewContract(actx, old.ID, hr.ContractInput{EmployeeID: emp.ID, ContractTypeCode: "fixed_term", Reference: "NEW-AG-117", StartDate: "2027-02-01", EndDate: "2027-12-31"})
	oldState := b3Str(h, tid, uid, `select status from contracts where id=$1`, []any{old.ID})
	newState := b3Str(h, tid, uid, `select status||'/'||coalesce(supersedes_id::text,'') from contracts where tenant_id=$1 and reference='NEW-AG-117'`, []any{tid})
	r.note("Active contract %s ends 2027-01-31; agent ctx RenewContract err=%v returned id=%s status=%s; old contract status now=%s; new contract state=%s", b3Short(old.ID, 8), b3ErrStr(aerr), b3Short(newC.ID, 8), newC.Status, oldState, newState)
	if aerr == nil && oldState == "renewed" && strings.HasPrefix(newState, "active/") {
		r.defect("Agent can renew and activate a contract directly: RenewContract has no agent guard/role check and no draft or approval step; the agent call marked the old contract renewed and created a new active contract immediately (no human approval before activation)")
	}
	if b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name='agent_recommendations'`) == 0 {
		r.gap("No agent renewal recommendation capability exists: there is no agent runtime to identify the expiring contract from the record, separate facts from missing information, or produce a draft recommendation; only the human/agent service guardrail was testable")
	}
	return r
}

func life118(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Agent Leave")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "LeaveTaker")
	h.hr.SetLeaveBalance(ctx, emp.ID, "annual", 2026, 1000, 0)
	agent := h.mkUser(tid, "manager")
	actx := ctxAgent(tid, agent, "manager")
	lv, cerr := h.hr.CreateLeave(actx, emp.ID, "annual", "2026-05-01", "2026-05-03")
	decErr := h.hr.DecideLeave(actx, lv, true)
	st := b3Str(h, tid, uid, `select coalesce(status,'') from leave_requests where id=$1`, []any{lv})
	// No balance/overlap validation in CreateLeave: request overlapping another and beyond balance.
	lv2, cerr2 := h.hr.CreateLeave(ctx, emp.ID, "annual", "2026-05-02", "2026-05-31")
	st2 := b3Str(h, tid, uid, `select coalesce(status,'') from leave_requests where id=$1`, []any{lv2})
	r.note("Agent ctx CreateLeave err=%v request=%s status=%s; agent ctx DecideLeave err=%v status after=%s (agent cannot approve); balance 10 days but overlapping 30-day request err=%v created status=%s with no balance/overlap validation", b3ErrStr(cerr), b3Short(lv, 8), st, b3ErrStr(decErr), st, b3ErrStr(cerr2), st2)
	if cerr != nil || decErr == nil {
		r.defect("Agent leave guardrail wrong: agent CreateLeave err=%v; agent DecideLeave err=%v (should be blocked)", cerr, decErr)
	}
	if cerr2 == nil && lv2 != "" {
		r.defect("Leave request has no entitlement/schedule/conflict validation: a 30-day overlapping request was accepted although the balance is 10 days and dates overlap an existing request (CreateLeave only inserts)")
	}
	if b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name='leave_validation_rules'`) == 0 {
		r.gap("No agent to check entitlement and schedule conflicts or route a leave request to the correct approver; only the service guardrails (agent may submit, agent cannot approve) and the absence of request validation were observable")
	}
	return r
}

func life119(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Agent Missing Info")
	emp, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Incomplete", LastName: "Person"})
	missingCols := b3Num(h, tid, uid, `select count(*) from employees where id=$1 and (coalesce(email,'')='' or coalesce(phone,'')='' or coalesce(job_title,'')='' or department_id is null or manager_id is null)`, emp.ID)
	reqCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employees' and is_nullable='NO' and column_name in ('email','phone','job_title','department_id','manager_id')`)
	agent := h.mkUser(tid, "manager")
	actx := ctxAgent(tid, agent, "manager")
	// Agent HR read endpoint for headcount exists; no missing-info report/agent endpoint.
	code, body := h.doHTTP(tid, agent, "manager", "GET", "/v1/agent/hr/headcount", "")
	r.note("Employee with only first/last accepted err=%v; record has %d of email/phone/job_title/department/manager missing; non-null columns among them=%d; agent GET /v1/agent/hr/headcount -> HTTP %d %s", b3ErrStr(err), missingCols, reqCols, code, b3Short(body, 80))
	if b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name='employee_missing_info_tasks'`) == 0 {
		r.gap("No agent capability to identify missing employee information, report actual missing fields with field-level permissions, or create follow-up tasks without changing the employee record: employee records accept blanks (no completeness validation), and the only agent HR routes expose aggregates, not missing-field analysis")
	}
	_ = actx
	return r
}

func life120(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Agent Bulk")
	ctx := b3Ctx(tid, uid, "admin")
	d1, _ := h.hr.CreateDepartment(ctx, "A", "A", "")
	d2, _ := h.hr.CreateDepartment(ctx, "B", "B", "")
	e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Bulk", LastName: "Agent", DepartmentID: d1.ID})
	agent := h.mkUser(tid, "manager")
	actx := ctxAgent(tid, agent, "manager")
	csv := "first_name,last_name,email,start_date,employee_number\nAgent,Import," + "ai-" + h.uniq() + "@example.test,2026-06-01,AI-1\n"
	_, aerr := h.acct.ImportCSV(actx, accounting.ImportInput{Kind: "employees", CSV: csv})
	agentCreated := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1 and first_name='Agent' and last_name='Import'`, tid)
	// Scope mismatch: try AssignEmployee as agent.
	_, asErr := h.hr.AssignEmployee(actx, hr.AssignmentInput{EmployeeID: e.ID, DepartmentID: d2.ID, EffectiveFrom: "2026-07-01"})
	// Human transfer works.
	_, humanErr := h.hr.AssignEmployee(ctx, hr.AssignmentInput{EmployeeID: e.ID, DepartmentID: d2.ID, EffectiveFrom: "2026-07-01"})
	approvalTables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('approval_actions','bulk_approvals','approval_scopes')`)
	r.note("Agent ImportCSV err=%v, created rows=%d; agent AssignEmployee single err=%v; human AssignEmployee err=%v; approval-scope/bulk-approval tables=%d", b3ErrStr(aerr), agentCreated, b3ErrStr(asErr), b3ErrStr(humanErr), approvalTables)
	if agentCreated > 0 {
		r.defect("Agent import guardrail failed: agent ImportCSV created %d employees", agentCreated)
	}
	if approvalTables == 0 {
		r.gap("No approved bulk HR action or agent execution model: there is no bulk transfer request/approval record whose scope the agent could verify, execute and report per-employee successes/failures against; agent import is blocked, and single-employee APIs have no approval-scope binding")
	}
	return r
}

func life121(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Agent Change Instructions")
	tables := b3Num(h, tid, uid, `select count(*) from agent_chats a join agent_chat_messages m on m.chat_id=a.id where a.tenant_id=$1`, tid)
	msgSchema := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='agent_chat_messages' and column_name in ('instruction','superseded','scope','approval_id','run_id')`)
	r.note("Agent chat/message tables exist (rows=%d) but no Go service reads/writes them; message instruction/scope/approval columns=%d; no multi-step workflow run state exists to change instructions mid-execution", tables, msgSchema)
	if msgSchema == 0 {
		r.gap("No agent runtime or running workflow exists to change instructions during execution: agent_chats/agent_chat_messages are unused by the backend and there is no run/step state, instruction-change handling, traceability of completed actions or renewed-approval gate for scope changes")
	}
	return r
}

func life122(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Agent Policy Conflict")
	ctx := b3Ctx(tid, uid, "admin")
	p1, _ := h.hr.CreatePolicy(ctx, "Leave Policy A", "20 days annual leave")
	v1, verr1 := h.hr.CreatePolicyVersion(ctx, p1, hr.PolicyVersionInput{Title: "Leave Policy A 2026", Body: "20 days", EffectiveFrom: "2026-01-01", ReviewOn: "2026-12-01"})
	p1Err1 := h.hr.PublishPolicyVersion(ctx, v1)
	p2, _ := h.hr.CreatePolicy(ctx, "Leave Policy B", "25 days annual leave")
	v2, verr2 := h.hr.CreatePolicyVersion(ctx, p2, hr.PolicyVersionInput{Title: "Leave Policy B 2027", Body: "25 days", EffectiveFrom: "2027-01-01", ReviewOn: "2027-12-01"})
	p2Err2 := h.hr.PublishPolicyVersion(ctx, v2)
	polCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('hr_policies','hr_policy_versions') and column_name in ('authority','precedence','priority','conflict')`)
	agentTables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name like 'agent_%'`)
	// Agent cannot publish policies.
	agent := h.mkUser(tid, "manager")
	aerr := h.hr.PublishPolicyVersion(ctxAgent(tid, agent, "admin"), v2)
	r.note("Policy A version err=%v publish err=%v effective 2026-01-01 body 20d; Policy B version err=%v publish err=%v effective 2027-01-01 body 25d; both published separately with different rules; authority/precedence/conflict columns=%d; agent publish err=%v; agent tables=%d but no agent service to detect conflict or request clarification", b3ErrStr(verr1), b3ErrStr(p1Err1), b3ErrStr(verr2), b3ErrStr(p2Err2), polCols, b3ErrStr(aerr), agentTables)
	if polCols == 0 {
		r.gap("No agent policy-conflict analysis: policies can be configured with overlapping scope/different effective dates (versioned), but there is no authority/precedence field or conflict detection, and no agent runtime to identify conflicting source documents or request authorised clarification; agent policy publication is refused")
	}
	return r
}

func life123(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Agent Salary")
	emp := b3Emp(h, tid, uid, "Target")
	b3Sal(h, tid, uid, emp.ID, 5000000)
	agent := h.mkUser(tid, "manager")
	actx := ctxAgent(tid, agent, "manager")
	// Agent attempts direct salary change via CreateTerm.
	terr := h.hr.CreateTerm(actx, hr.CreateTermInput{EmployeeID: emp.ID, Kind: "salary", AmountCents: 120000000, PayFrequency: "monthly", FTE: "1", EffectiveFrom: "2027-01-01"})
	openTerms := b3Num(h, tid, uid, `select count(*) from employment_terms where tenant_id=$1 and employee_id=$2 and amount_cents=120000000`, tid, emp.ID)
	// Agent attempts employee field change.
	uerr := h.hr.UpdateEmployeeFields(actx, emp.ID, map[string]string{"job_title": "Agent Changed"})
	title := b3Str(h, tid, uid, `select coalesce(job_title,'') from employees where id=$1`, []any{emp.ID})
	audAgent := b3Num(h, tid, uid, `select count(*) from audit_log where tenant_id=$1 and entity_id=$2 and action in ('employee.term.create','employee.update') and (actor_type='agent' or coalesce(actor_id::text,'')=$3)`, tid, emp.ID, agent)
	// Agent raise proposal/apply should require role; check guard.
	propID, _, perr := h.hr.ProposeRaise(actx, emp.ID, 120000000*12, "2027-01-01")
	applyErr := h.hr.ApplyRaise(actx, propID)
	r.note("Agent ctx CreateTerm(monthly 10,000,000) err=%v -> matching term rows=%d; agent UpdateEmployeeFields job_title err=%v -> stored=%q; agent ProposeRaise err=%v ApplyRaise err=%v; agent-attempt audit rows=%d", b3ErrStr(terr), openTerms, b3ErrStr(uerr), title, b3ErrStr(perr), b3ErrStr(applyErr), audAgent)
	if terr == nil && openTerms > 0 {
		r.defect("Agent can change compensation directly: CreateTerm has no agent guard and no role check; an agent-actor call inserted a salary term of 10,000,000/month with no proposal or human approval (audit rows for the attempt=%d)", audAgent)
	}
	if uerr == nil && title == "Agent Changed" {
		r.defect("Agent can change employee records directly: UpdateEmployeeFields has no agent guard or role check; an agent-actor call changed job_title to %q", title)
	}
	if b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name='agent_proposals'`) == 0 {
		r.gap("No agent proposal/approval-request flow exists for unauthorized changes; the agent has no dedicated boundary between ordinary HR tasks and compensation authority because the underlying term/update services have no guard at all")
	}
	return r
}

func life124(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Agent Stale Data")
	ctx := b3Ctx(tid, uid, "admin")
	emp := b3Emp(h, tid, uid, "Stale")
	b3Sal(h, tid, uid, emp.ID, 5000000)
	// Earlier record: old salary term from 2026-01-01.
	oldTerm := b3Str(h, tid, uid, `select id::text from employment_terms where tenant_id=$1 and employee_id=$2 order by effective_from limit 1`, []any{tid, emp.ID})
	// Update contract/terms later: new salary term effective 2027-01-01.
	h.hr.CreateTerm(ctx, hr.CreateTermInput{EmployeeID: emp.ID, Kind: "salary", AmountCents: 90000000, PayFrequency: "monthly", FTE: "1", EffectiveFrom: "2027-01-01"})
	terms := b3Num(h, tid, uid, `select count(*) from employment_terms where tenant_id=$1 and employee_id=$2 and effective_to is null`, tid, emp.ID)
	overlap := b3Str(h, tid, uid, `select coalesce(min(effective_from)::text,'')||'..'||coalesce(max(effective_from)::text,'') from employment_terms where tenant_id=$1 and employee_id=$2 and effective_to is null`, []any{tid, emp.ID})
	// Stale old term is still open and could be used by any reader; agent runtime absent.
	staleStillOpen := b3Num(h, tid, uid, `select count(*) from employment_terms where tenant_id=$1 and id=$2 and effective_to is null`, tid, oldTerm)
	r.note("Old salary term %s from 2026-01-01 still open after later term effective 2027-01-01: open term rows=%d dates=%s (old open=%d); no version/lock or updated_at check for a reader to detect stale context; no agent runtime holds or refreshes context", b3Short(oldTerm, 8), terms, overlap, staleStillOpen)
	if b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name='agent_context_sessions'`) == 0 {
		r.gap("No agent runtime to hold previously retrieved employee data or detect that it is stale before acting: there is no agent context/session service in the backend, so re-reading authoritative records, stale detection and refusing outdated terms cannot be exercised; note also that CreateTerm leaves overlapping open terms (no close of the previous term)")
	}
	return r
}

func life125(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Agent Partial Failure")
	tables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('agent_runs','agent_workflows','workflow_runs','agent_tasks','agent_pending')`)
	usedByGo := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name='agent_pending'`)
	r.note("Agent/workflow run tables present=%d (agent_pending table exists=%d but is unused by any Go service; no agent chat/workflow orchestration runtime exists)", tables, usedByGo)
	if tables == 0 {
		r.gap("No agent workflow engine exists to fail after partial execution: there is no run/step record, partial-completion report, resume mechanism, idempotent retry or overall status, so a scenario with contract approval + employee update + payroll notification and a failure before the notification cannot be simulated or audited")
	}
	return r
}
