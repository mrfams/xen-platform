package main

import (
	"strconv"
	"strings"

	"flow/api/internal/accounting"
	"flow/api/internal/hr"
	"flow/api/internal/payroll"
)

func b9Scenarios() []scenario {
	out := make([]scenario, 0, len(B9Specs))
	for _, s := range B9Specs {
		sp := s
		out = append(out, scenario{sp.ID, sp.Title, func(h *H) Res { return b9Run(h, sp) }})
	}
	return out
}

func b9Gap(sec string) string {
	return "Cross-module integration capability for " + sec + " is not implemented end-to-end in the Go backend. HR and payroll services, payroll calculation/approval/posting and generic accounting journals exist, but the required synchronization, approval, retroactive, multi-entity, agentic, recovery, close or advanced business-combination workflow is missing or only partially represented."
}

func b9PayrollTenant(h *H, title string) (string, string, string) {
	tid, uid, _ := b5New(h, title)
	accChart(h, tid, uid)
	_ = h.acct.CreateAccount(b3Ctx(tid, uid, "admin"), "2110", "Wages Payable", "liability", "credit")
	return tid, uid, ""
}

func b9Run(h *H, sp B9Spec) Res {
	r := Res{}
	n, _ := strconv.Atoi(strings.TrimPrefix(sp.ID, "INT-"))
	needPay := n == 1 || n == 2 || n == 3 || n == 11 || n == 106 || n == 107 || n == 364 || n == 365
	if !needPay {
		tid, uid, _ := accNew(h, sp.Title)
		accChart(h, tid, uid)
		// Record a nearest-capability observation on the real services/tables.
		tabs := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('employees','pay_runs','journal_lines','leave_requests','time_entries')`)
		r.note("Integration scenario %s (%s): core HR/payroll/accounting tables present=%d; required cross-module workflow is not implemented", sp.ID, sp.Section, tabs)
		accLegacyApply(h, &r, sp.ID, sp.Title, sp.Section)
		r.note("%s", b9Gap(sp.Section))
		return r
	}
	tid, uid, _ := b9PayrollTenant(h, sp.Title)
	switch n {
	case 1:
		emp := b5Emp(h, tid, uid, "NewHire", "2027-01-01")
		b5Sal(h, tid, uid, emp, 500000, "2027-01-01")
		rv, line, err := b5CalcFor(h, tid, uid, emp, "2027-03-01", "2027-03-31", "2027-04-05")
		r.note("HR employee %s with salary term 500000; payroll run lines=%d found=%v gross=%d err=%v", b3Short(emp, 8), len(rv.Lines), line.EmployeeID != "", line.GrossCents, opsBoolErr(err))
		if err != nil || line.EmployeeID == "" || line.GrossCents != 500000 {
			r.defect("Employee from HR not available with correct compensation in payroll: err=%v found=%v gross=%d", err, line.EmployeeID != "", line.GrossCents)
		}
	case 2:
		e, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "", LastName: ""})
		r.note("Create employee with missing mandatory name fields: err=%v id=%s (invalid profile must be rejected)", opsBoolErr(err), b3Short(e.ID, 8))
		if err == nil {
			r.defect("Incomplete employee profile was accepted without mandatory-field validation")
		}
	case 3:
		emp := b5Emp(h, tid, uid, "NoSalary", "2027-01-01")
		rv, line, err := b5CalcFor(h, tid, uid, emp, "2027-03-01", "2027-03-31", "2027-04-05")
		found := line.EmployeeID != ""
		r.note("Employee with no salary term: calculate err=%v lines=%d found=%v gross=%d (missing salary should be identified, not silently paid at 0)", opsBoolErr(err), len(rv.Lines), found, line.GrossCents)
		if err == nil && found && line.GrossCents == 0 {
			r.defect("Employee without salary was included in payroll at gross 0 with no missing-salary block or warning")
		}
	case 11:
		emp := b5Emp(h, tid, uid, "Promoted", "2027-01-01")
		b5Sal(h, tid, uid, emp, 500000, "2027-01-01")
		b5Sal(h, tid, uid, emp, 600000, "2027-02-01")
		_, line, err := b5CalcFor(h, tid, uid, emp, "2027-02-01", "2027-02-28", "2027-03-05")
		r.note("Promotion salary change from 500000 to 600000 effective 2027-02-01; February gross=%d err=%v (expected 600000)", line.GrossCents, opsBoolErr(err))
		if err != nil || line.GrossCents != 600000 {
			r.defect("Promotion salary change not applied correctly: gross=%d want 600000", line.GrossCents)
		}
	case 106, 107, 364, 365:
		emp := b5Emp(h, tid, uid, "Posted", "2027-01-01")
		b5Sal(h, tid, uid, emp, 500000, "2027-01-01")
		rv, line, err := b5CalcFor(h, tid, uid, emp, "2027-03-01", "2027-03-31", "2027-04-05")
		if err != nil {
			r.defect("Payroll calculation failed before posting: %v", err)
			return r
		}
		aerr := h.b2Approve(tid, uid, rv.ID)
		code, body := h.b2Post(tid, uid, rv.ID)
		jid := b3Str(h, tid, uid, `select coalesce(journal_id::text,'') from pay_runs where id=$1`, []any{rv.ID})
		debit := b3Num(h, tid, uid, `select coalesce(sum(jl.debit_cents),0) from journal_lines jl where jl.tenant_id=$1 and jl.journal_id=$2::uuid`, tid, jid)
		credit := b3Num(h, tid, uid, `select coalesce(sum(jl.credit_cents),0) from journal_lines jl where jl.tenant_id=$1 and jl.journal_id=$2::uuid`, tid, jid)
		lines := b3Num(h, tid, uid, `select count(*) from journal_lines where tenant_id=$1 and journal_id=$2::uuid`, tid, jid)
		r.note("Payroll gross=%d employer=%d net=%d; approve err=%v; post HTTP %d %s; journal=%s lines=%d debit=%d credit=%d balanced=%v", line.GrossCents, line.EmployerCents, line.NetCents, opsBoolErr(aerr), code, b3Short(body, 60), b3Short(jid, 8), lines, debit, credit, debit == credit)
		if err != nil || aerr != nil || code < 200 || code >= 300 || lines == 0 || debit != credit || debit == 0 {
			r.defect("Payroll journal posting/reconciliation failed: calcErr=%v approveErr=%v HTTP=%d journal=%q lines=%d debit=%d credit=%d", err, aerr, code, jid, lines, debit, credit)
		}
		if n == 364 {
			wages := b3Num(h, tid, uid, `select coalesce(sum(jl.debit_cents),0) from journal_lines jl join accounts a on a.id=jl.account_id where jl.tenant_id=$1 and jl.journal_id=$2::uuid and a.code='5010'`, tid, jid)
			r.note("Payroll-to-ledger: run gross=%d matches wages expense debit=%d (journal %s)", line.GrossCents, wages, b3Short(jid, 8))
			if wages != line.GrossCents {
				r.defect("Payroll gross and ledger wages expense differ: run=%d ledger=%d", line.GrossCents, wages)
			}
		}
		if n == 365 {
			netWages := b3Num(h, tid, uid, `select coalesce(sum(jl.credit_cents),0) from journal_lines jl join accounts a on a.id=jl.account_id where jl.tenant_id=$1 and jl.journal_id=$2::uuid and a.code='2110'`, tid, jid)
			r.note("Net-pay agreement: run net=%d vs wages payable credit=%d (journal %s)", line.NetCents, netWages, b3Short(jid, 8))
			if netWages != line.NetCents {
				r.defect("Payroll net pay and wages payable credit differ: run=%d credit=%d", line.NetCents, netWages)
			}
		}
	default:
		r.note("Integration scenario %s: not directly exercised", sp.ID)
		accLegacyApply(h, &r, sp.ID, sp.Title, sp.Section)
		r.note("%s", b9Gap(sp.Section))
	}
	return r
}

var _ = accounting.JournalLineInput{}
var _ = payroll.RunView{}
