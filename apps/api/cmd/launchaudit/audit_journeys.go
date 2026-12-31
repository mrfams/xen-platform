package main

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Real company journeys for Phase 1 of docs/archive/LAUNCH_PLAN-2026-12-24.md.
//
// One journey = one full company month through the real HTTP router and real
// PostgreSQL, with exact expected values written by hand from the pack JSON or
// the product rule. Pack countries and no-pack countries both run the same
// shape: hire -> salary -> payroll -> approval -> posting -> payslip.

type journeyMonthCase struct {
	name, country, currency, pack string
	gross                         int64
	paye, state, fica, other      int64
	pretax, beforeTax, employer   int64
	net                           int64
}

func firstCalcLine(calc map[string]any) map[string]any {
	lines, _ := calc["lines"].([]any)
	if len(lines) == 0 {
		return nil
	}
	line, _ := lines[0].(map[string]any)
	return line
}

func (e *env) journeyCreateEmployee(token, first, last, start string) (int, string, string) {
	code, emp, raw := e.api(token, "POST", "/v1/employees", map[string]any{
		"first_name": first, "last_name": last, "start_date": start,
	})
	return code, jstr(emp, "id"), raw
}

func (e *env) journeySetSalary(token, empID string, monthlyCents int64) (int, string) {
	code, _, raw := e.api(token, "POST", "/v1/employees/terms", map[string]any{
		"employee_id": empID, "kind": "salary", "amount_cents": monthlyCents * 12,
		"pay_frequency": "monthly", "effective_from": "2026-01-01",
	})
	return code, raw
}

func (e *env) journeyCreateAndCalc(token, ps, pe, pd string) (int, map[string]any, string, string) {
	code, created, raw := e.api(token, "POST", "/v1/pay-runs", map[string]any{
		"label": "journey", "period_start": ps, "period_end": pe, "pay_date": pd,
	})
	if code != http.StatusCreated {
		return code, nil, raw, ""
	}
	runID := jstr(created, "id")
	code, calc, raw := e.api(token, "POST", "/v1/pay-runs/"+runID+"/calculate", map[string]any{})
	return code, calc, raw, runID
}

// journeyJournalTotals reads the posted journal for a run and checks the
// exact accounting effect: balanced, wages = gross, employer = employer cost,
// wages payable = net, remainder = tax payable.
func (e *env) journeyJournalTotals(tid, owner, jid string, wantGross, wantEmployer, wantNet int64) error {
	var totalDR, totalCR, wagesDR, employerDR, netCR, taxCR int64
	err := e.store.WithTenant(ctxAs(tid, owner, "owner"), tid, owner, func(tx pgx.Tx) error {
		rws, qerr := tx.Query(e.ctx, `select a.code, jl.debit_cents, jl.credit_cents
			from journal_lines jl join accounts a on a.id=jl.account_id
			where jl.tenant_id=$1 and jl.journal_id=$2`, tid, jid)
		if qerr != nil {
			return qerr
		}
		defer rws.Close()
		for rws.Next() {
			var code string
			var dr, cr int64
			if err := rws.Scan(&code, &dr, &cr); err != nil {
				return err
			}
			totalDR += dr
			totalCR += cr
			switch code {
			case "5010":
				wagesDR += dr - cr
			case "5020":
				employerDR += dr - cr
			case "2110":
				netCR += cr - dr
			case "2100":
				taxCR += cr - dr
			}
		}
		return rws.Err()
	})
	if err != nil {
		return fmt.Errorf("read journal: %w", err)
	}
	if totalDR != totalCR {
		return fmt.Errorf("journal unbalanced debit=%d credit=%d", totalDR, totalCR)
	}
	if wagesDR != wantGross {
		return fmt.Errorf("wages expense debit=%d; want gross %d", wagesDR, wantGross)
	}
	if employerDR != wantEmployer {
		return fmt.Errorf("employer expense debit=%d; want %d", employerDR, wantEmployer)
	}
	wantDR := wantGross + wantEmployer
	if totalDR != wantDR {
		return fmt.Errorf("total debit=%d; want gross+employer=%d", totalDR, wantDR)
	}
	if netCR != wantNet {
		return fmt.Errorf("wages payable credit=%d; want net %d", netCR, wantNet)
	}
	if taxCR != wantDR-wantNet {
		return fmt.Errorf("payroll tax liability credit=%d; want residual %d", taxCR, wantDR-wantNet)
	}
	return nil
}

// auditJourneyPackMonth runs one full company month in each pack country.
func (e *env) auditJourneyPackMonth() error {
	cases := []journeyMonthCase{
		{name: "Gambia", country: "GM", currency: "GMD", pack: "gm/2026",
			gross: 5000000, paye: 1133270, fica: 250000, employer: 750000, net: 3616730},
		{name: "United States", country: "US", currency: "USD", pack: "us/2024",
			gross: 5000000, paye: 1494123, fica: 382500, employer: 386700, net: 3123377},
		{name: "United Kingdom", country: "GB", currency: "GBP", pack: "gb/2024",
			gross: 5000000, paye: 2093125, fica: 123198, employer: 802738, net: 2783677},
		{name: "Kenya", country: "KE", currency: "KES", pack: "ke/2026",
			gross: 5000000, paye: 584585, beforeTax: 512500, employer: 380000, net: 3902915},
		{name: "Nigeria", country: "NG", currency: "NGN", pack: "ng/2026",
			gross: 5000000, state: 125000, beforeTax: 400000, employer: 550000, net: 4475000},
		{name: "Tanzania", country: "TZ", currency: "TZS", pack: "tz/2026",
			gross: 5000000, state: 150000, beforeTax: 500000, employer: 675000, net: 4350000},
	}
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}
	for _, tc := range cases {
		tid, owner, token, err := e.newOrgLogin("Journey "+tc.name, tc.country, tc.currency)
		if err != nil {
			return fmt.Errorf("%s org: %w", tc.name, err)
		}
		if err := e.installPack(tid, owner, tc.pack); err != nil {
			return fmt.Errorf("%s install pack: %w", tc.name, err)
		}
		// Bad input must be rejected and must not create an employee.
		code, _, raw := e.journeyCreateEmployee(token, "Bad", "Date", "not-a-date")
		if code < 400 || code >= 500 {
			fail("%s invalid start_date status=%d body=%s; want 4xx", tc.name, code, trunc(raw, 160))
		}
		code, empID, raw := e.journeyCreateEmployee(token, "Journey", "Worker", "2026-01-01")
		if code != http.StatusCreated || empID == "" {
			fail("%s create employee status=%d body=%s; want 201", tc.name, code, trunc(raw, 160))
			continue
		}
		code, raw = e.journeySetSalary(token, empID, tc.gross)
		if code != http.StatusCreated {
			fail("%s set salary status=%d body=%s; want 201", tc.name, code, trunc(raw, 160))
			continue
		}
		code, calc, raw, runID := e.journeyCreateAndCalc(token, "2026-01-01", "2026-01-31", "2026-01-31")
		if code != http.StatusOK {
			fail("%s calculate status=%d body=%s; want 200", tc.name, code, trunc(raw, 200))
			continue
		}
		line := firstCalcLine(calc)
		if line == nil {
			fail("%s calculate returned no lines: %s", tc.name, trunc(raw, 200))
			continue
		}
		wantPretax := tc.pretax + tc.beforeTax
		got := [8]int64{
			jnum(line, "gross_cents"), jnum(line, "pretax_cents"), jnum(line, "federal_tax_cents"),
			jnum(line, "state_tax_cents"), jnum(line, "fica_cents"), jnum(line, "other_deductions_cents"),
			jnum(line, "employer_cost_cents"), jnum(line, "net_cents"),
		}
		want := [8]int64{tc.gross, wantPretax, tc.paye, tc.state, tc.fica, tc.other, tc.employer, tc.net}
		if got != want {
			fail("%s gross/pretax/PAYE/state/fica/other/employer/net=%v; want %v", tc.name, got, want)
		}
		if cur := jstr(calc, "currency"); cur != tc.currency {
			fail("%s pay run currency=%q; want %q", tc.name, cur, tc.currency)
		}
		// Preparer cannot approve their own run.
		code, _, raw = e.api(token, "POST", "/v1/pay-runs/"+runID+"/approve", map[string]any{})
		if code >= 200 && code < 300 {
			fail("%s preparer approved own run status=%d body=%s; want 4xx", tc.name, code, trunc(raw, 120))
		}
		// Another manager approves.
		_, _, adminToken, err := e.addMember(tid, "admin", "Journey Approver")
		if err != nil {
			return fmt.Errorf("%s approver: %w", tc.name, err)
		}
		code, _, raw = e.api(adminToken, "POST", "/v1/pay-runs/"+runID+"/approve", map[string]any{})
		if code != http.StatusOK {
			fail("%s approve status=%d body=%s; want 200", tc.name, code, trunc(raw, 160))
			continue
		}
		code, posted, raw := e.api(token, "POST", "/v1/pay-runs/"+runID+"/post", map[string]any{})
		if code != http.StatusOK {
			fail("%s post status=%d body=%s; want 200", tc.name, code, trunc(raw, 160))
			continue
		}
		jid := jstr(posted, "journal_id")
		if jid == "" {
			fail("%s post returned no journal id: %s", tc.name, trunc(raw, 160))
			continue
		}
		if err := e.journeyJournalTotals(tid, owner, jid, tc.gross, tc.employer, tc.net); err != nil {
			fail("%s %v", tc.name, err)
		}
		// No double post.
		code, _, _ = e.api(token, "POST", "/v1/pay-runs/"+runID+"/post", map[string]any{})
		if code < 400 {
			fail("%s double post status=%d; want 4xx", tc.name, code)
		}
		// Payslip and pay run line must record the pack version used.
		wantPV := strings.ReplaceAll(tc.pack, "/", "-") + "@v1"
		var body, packVer, ruleVer string
		qerr := e.store.WithTenant(ctxAs(tid, owner, "owner"), tid, owner, func(tx pgx.Tx) error {
			return tx.QueryRow(e.ctx, `select p.body, p.pack_version,
					coalesce(l.rule_versions->>'pack_version','')
				from payslips p join pay_run_lines l on l.id=p.pay_run_line_id
				where l.tenant_id=$1 and l.pay_run_id=$2 limit 1`, tid, runID).Scan(&body, &packVer, &ruleVer)
		})
		if qerr != nil {
			fail("%s payslip row: %v", tc.name, qerr)
		} else {
			if packVer != wantPV {
				fail("%s payslip pack_version=%q; want %q", tc.name, packVer, wantPV)
			}
			if !strings.Contains(body, "Tax rules version: "+wantPV) {
				fail("%s payslip body missing tax rules version %q", tc.name, wantPV)
			}
			if ruleVer != wantPV {
				fail("%s pay run line pack_version=%q; want %q", tc.name, ruleVer, wantPV)
			}
		}
		fmt.Printf("  evidence: %-14s gross=%d net=%d employer=%d journal=%s pack=%s\n",
			tc.name, got[0], got[7], got[6], jid, packVer)
	}
	if len(failures) > 0 {
		return fmt.Errorf("%d journey pack checks failed", len(failures))
	}
	return nil
}

// auditJourneyNoPackMonth runs one full company month in countries that have
// no pack: payroll must stop before rules exist, then work with the company's
// own rules and its own currency.
func (e *env) auditJourneyNoPackMonth() error {
	countries := []struct{ name, code, currency string }{
		{"Ghana", "GH", "GHS"},
		{"Senegal", "SN", "XOF"},
		{"Canada", "CA", "CAD"},
		{"Brazil", "BR", "BRL"},
		{"India", "IN", "INR"},
		{"Germany", "DE", "EUR"},
		{"Japan", "JP", "JPY"},
	}
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}
	for _, tc := range countries {
		tid, owner, token, err := e.newOrgLogin("Journey "+tc.name, tc.code, tc.currency)
		if err != nil {
			return fmt.Errorf("%s org: %w", tc.name, err)
		}
		code, empID, raw := e.journeyCreateEmployee(token, "Journey", "Worker", "2026-01-01")
		if code != http.StatusCreated || empID == "" {
			fail("%s create employee status=%d body=%s; want 201", tc.name, code, trunc(raw, 160))
			continue
		}
		code, raw = e.journeySetSalary(token, empID, 1000000)
		if code != http.StatusCreated {
			fail("%s set salary status=%d body=%s; want 201", tc.name, code, trunc(raw, 160))
			continue
		}
		// With no pack and no own rules payroll must stop (4xx), never invent tax.
		code, _, raw, _ = e.journeyCreateAndCalc(token, "2026-01-01", "2026-01-31", "2026-01-31")
		if code < 400 || code >= 500 {
			fail("%s calculate without rules status=%d body=%s; want 4xx", tc.name, code, trunc(raw, 160))
		} else if !strings.Contains(raw, "no statutory tax rules installed") {
			fail("%s no-rules body=%s; want 'no statutory tax rules installed'", tc.name, trunc(raw, 200))
		}
		// The company adds its own worker 5% and employer 10% rules via HTTP.
		addRule := func(suffix, expression, side string, order int) string {
			code, rule, raw := e.api(token, "POST", "/v1/rules", map[string]any{
				"code": "journey_" + strings.ToLower(tc.code) + "_" + suffix, "scope": "tenant",
				"country": tc.code, "module": "payroll", "expression": expression, "source": "journey self-serve",
				"params": map[string]any{
					"statutory": true, "name": tc.code + " " + suffix, "side": side, "base": "gross",
					"order": order, "slot": map[string]string{"worker": "federal", "employer": "futa"}[side],
					"account_code": map[string]string{"worker": "2100", "employer": "5020"}[side],
					"tax_group":    "resident",
				},
			})
			if code != http.StatusCreated {
				fail("%s create %s rule status=%d body=%s; want 201", tc.name, suffix, code, trunc(raw, 160))
				return ""
			}
			id := jstr(rule, "id")
			if id == "" {
				fail("%s create %s rule returned no id: %s", tc.name, suffix, trunc(raw, 160))
				return ""
			}
			code, _, raw = e.api(token, "POST", "/v1/rules/"+id+"/approve", map[string]any{})
			if code != http.StatusOK {
				fail("%s approve %s rule status=%d body=%s; want 200", tc.name, suffix, code, trunc(raw, 160))
				return ""
			}
			return id
		}
		workerRule := addRule("worker", "gross_cents*0.05", "worker", 1)
		employerRule := addRule("employer", "gross_cents*0.10", "employer", 2)
		if workerRule == "" || employerRule == "" {
			continue
		}
		code, calc, raw, runID := e.journeyCreateAndCalc(token, "2026-02-01", "2026-02-28", "2026-02-28")
		if code != http.StatusOK {
			fail("%s calculate with own rules status=%d body=%s; want 200", tc.name, code, trunc(raw, 200))
			continue
		}
		line := firstCalcLine(calc)
		if line == nil {
			fail("%s calculate returned no lines: %s", tc.name, trunc(raw, 200))
			continue
		}
		got := [4]int64{
			jnum(line, "gross_cents"), jnum(line, "federal_tax_cents"),
			jnum(line, "employer_cost_cents"), jnum(line, "net_cents"),
		}
		want := [4]int64{1000000, 50000, 100000, 950000}
		if got != want {
			fail("%s gross/worker/employer/net=%v; want %v", tc.name, got, want)
		}
		if cur := jstr(calc, "currency"); cur != tc.currency {
			fail("%s pay run currency=%q; want %q", tc.name, cur, tc.currency)
		}
		_, _, adminToken, err := e.addMember(tid, "admin", "Journey Approver")
		if err != nil {
			return fmt.Errorf("%s approver: %w", tc.name, err)
		}
		code, _, raw = e.api(adminToken, "POST", "/v1/pay-runs/"+runID+"/approve", map[string]any{})
		if code != http.StatusOK {
			fail("%s approve status=%d body=%s; want 200", tc.name, code, trunc(raw, 160))
			continue
		}
		code, posted, raw := e.api(token, "POST", "/v1/pay-runs/"+runID+"/post", map[string]any{})
		if code != http.StatusOK {
			fail("%s post status=%d body=%s; want 200", tc.name, code, trunc(raw, 160))
			continue
		}
		jid := jstr(posted, "journal_id")
		if jid == "" {
			fail("%s post returned no journal id: %s", tc.name, trunc(raw, 160))
			continue
		}
		if err := e.journeyJournalTotals(tid, owner, jid, 1000000, 100000, 950000); err != nil {
			fail("%s %v", tc.name, err)
		}
		// The run line records the rule versions used.
		var workerVer, employerVer, payslipCount string
		qerr := e.store.WithTenant(ctxAs(tid, owner, "owner"), tid, owner, func(tx pgx.Tx) error {
			if err := tx.QueryRow(e.ctx, `select
					coalesce(l.rule_versions->'rules'->>'journey_`+strings.ToLower(tc.code)+`_worker',''),
					coalesce(l.rule_versions->'rules'->>'journey_`+strings.ToLower(tc.code)+`_employer','')
				from pay_run_lines l where l.tenant_id=$1 and l.pay_run_id=$2 limit 1`,
				tid, runID).Scan(&workerVer, &employerVer); err != nil {
				return err
			}
			return tx.QueryRow(e.ctx, `select count(*)::text from payslips p join pay_run_lines l on l.id=p.pay_run_line_id
				where l.tenant_id=$1 and l.pay_run_id=$2`, tid, runID).Scan(&payslipCount)
		})
		if qerr != nil {
			fail("%s run line versions: %v", tc.name, qerr)
		} else {
			if workerVer != "1" || employerVer != "1" {
				fail("%s rule versions worker/employer=%q/%q; want 1/1", tc.name, workerVer, employerVer)
			}
			if payslipCount != "1" {
				fail("%s payslip count=%s; want 1", tc.name, payslipCount)
			}
		}
		fmt.Printf("  evidence: %-9s (%s %s) no-pack 4xx, own rules gross=%d worker=%d employer=%d net=%d currency=%q journal=%s\n",
			tc.name, tc.code, tc.currency, got[0], got[1], got[2], got[3], tc.currency, jid)
	}
	if len(failures) > 0 {
		return fmt.Errorf("%d journey no-pack checks failed", len(failures))
	}
	return nil
}
