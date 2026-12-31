// Command launchaudit runs real end-to-end checks against the backend and
// PostgreSQL for launch-critical behaviour: effective permissions through the
// HTTP middleware, country payroll packs, and resident/non-resident tax.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/accounting"
	"flow/api/internal/app"
	"flow/api/internal/auth"
	"flow/api/internal/config"
	"flow/api/internal/db"
	"flow/api/internal/hr"
	"flow/api/internal/httpapi"
	"flow/api/internal/httpx"
	"flow/api/internal/meta"
	"flow/api/internal/pack"
	"flow/api/internal/payroll"
	"flow/api/internal/rules"
)

type env struct {
	ctx      context.Context
	store    *db.Store
	app      *app.Service
	hr       *hr.Service
	pay      *payroll.Service
	acct     *accounting.Service
	rules    *rules.Service
	router   http.Handler
	seq      int64
	sub      map[string]string // sub-check key -> failure message (empty when passed)
	routeUse map[string]*routeUse
	tableUse map[string]int
}

func main() {
	url := os.Getenv("FLOW_SCENARIO_DATABASE_URL")
	if url == "" {
		url = "postgres://flow@127.0.0.1:5434/postgres?sslmode=disable"
	}
	ctx := context.Background()
	store, err := db.New(ctx, url)
	if err != nil {
		fmt.Println("connect:", err)
		os.Exit(2)
	}
	defer store.Close()
	rs := &rules.Service{Store: store}
	metaSvc := &meta.Service{Store: store}
	appSvc := &app.Service{Store: store, Cfg: config.Config{}}
	hrSvc := &hr.Service{Store: store, Meta: metaSvc}
	paySvc := &payroll.Service{Store: store, Rules: rs}
	acctSvc := &accounting.Service{Store: store, Rules: rs}
	srv := &httpapi.Server{Store: store, App: appSvc, HR: hrSvc, Payroll: paySvc, Acct: acctSvc, Rules: rs, Meta: metaSvc}
	e := &env{ctx: ctx, store: store, app: appSvc, hr: hrSvc, pay: paySvc, acct: acctSvc, rules: rs, router: srv.Routes(),
		routeUse: map[string]*routeUse{}, tableUse: map[string]int{}}
	db.SetQueryObserver(e.observeSQL)
	e.writeUseEvidence(false) // clear old evidence until this run passes

	passed, failed := 0, 0
	var results []checkResult
	run := func(id, name string, fn func() error) {
		if err := fn(); err != nil {
			failed++
			fmt.Printf("FAIL %-48s %v\n", name, err)
			results = append(results, checkResult{ID: id, Name: name, OK: false, Err: err.Error()})
			return
		}
		passed++
		fmt.Printf("PASS %-48s\n", name)
		results = append(results, checkResult{ID: id, Name: name, OK: true})
	}
	run("perm-revocation", "permission revocation (HTTP middleware)", e.auditPermissionRevocation)
	run("people-manage-gate", "permission people.manage gate", e.auditPermissionPeopleManage)
	run("country-packs", "country payroll packs", e.auditCountryPacks)
	run("tz-residency", "Tanzania resident/non-resident tax", e.auditTanzaniaResidency)
	run("gm-nonresident", "Gambia non-resident gate and self-serve rate", e.auditGambiaNonresident)
	run("clock-in-out", "clock in/out real flow and hourly pay", e.auditClockIn)
	run("payslip-deductions", "payslip shows worker contributions", e.auditPayslipDeductions)
	run("selfserve-country", "self-serve country without a pack", e.auditSelfServeCountry)
	run("currency", "organization currency used across records", e.auditCurrency)
	run("global-countries", "global countries without a pack (SN CA BR IN DE JP)", e.auditGlobalCountries)
	run("no-pack-nonresident", "non-resident gate without a pack (CA)", e.auditNoPackNonresident)
	run("payroll-lifecycle", "payroll run lifecycle", e.auditPayrollLifecycle)
	run("payroll-posting", "payroll accounting postings", e.auditPayrollPosting)
	run("permission-matrix", "permission matrix", e.auditPermissionMatrix)
	run("tenant-isolation", "tenant isolation", e.auditTenantIsolation)
	run("hr-validation-lifecycle", "HR validation and lifecycle pay", e.auditHRValidationLifecycle)
	run("leave-time", "leave request and time entry", e.auditLeaveTime)
	run("tax-profile-exemptions", "US tax profile exemptions", e.auditTaxProfileExemptions)
	run("thresholds-caps", "headcount thresholds and wage caps", e.auditThresholdsAndCaps)
	run("accounting-core", "accounting core flows", e.auditAccountingCore)
	run("org-structure", "organization structure (entity, department, position, assignment)", e.auditOrgStructure)
	run("contracts", "contract lifecycle (create, amend, decide, renew, end)", e.auditContracts)
	run("contract-scenarios", "contract amendment scenarios (per-scenario)", e.auditContractScenarios)
	run("org-scenarios", "org structure scenarios (per-scenario)", e.auditOrgScenarioTests)
	run("journey-pack-month", "journey: company month with pack (6 countries)", e.auditJourneyPackMonth)
	run("journey-nopack-month", "journey: company month without pack (7 countries)", e.auditJourneyNoPackMonth)
	run("core-api", "core API reads, auth, reports and pay-run files", e.auditCoreAPI)
	run("admin-core", "invitations, members, roles, teams, API keys, pack installs", e.auditAdminCore)
	run("payroll-admin", "payroll write routes, employee profile, self-service", e.auditPayrollAdmin)
	run("hr-finance", "timesheets, expenses, bills", e.auditHRFinance)
	run("leave-holidays", "leave types, balances, requests, accrual, holidays", e.auditLeave)
	run("payrun-lifecycle", "accrual, void, payment batch, confirmations, correction", e.auditPayRunLifecycle)
	run("accounting-extras", "e-invoice, invoice void, credit notes, accounts, tax codes, recurring journals, templates", e.auditAccountingExtras)
	run("accounting-ops", "bank imports, reconciliation, deferred revenue, payment runs, calendars, attachments", e.auditAccountingOps)
	run("finance-close", "purchase orders, goods receipts, tax, assets, budgets, imports, exports, consolidation", e.auditFinanceClose)
	run("payroll-extras", "pensions, loans, benefits, garnishments, adjustments, components, pay groups", e.auditPayrollExtras)
	run("hr-core", "locations, org units, jobs, salary bands, contracts, permits, time, shifts", e.auditHRCore)
	run("hr-admin", "foundation, changes, onboarding, documents, offboarding, cases, custom records", e.auditHRAdmin)
	run("talent", "recruitment, offers, performance, goals, skills, training, surveys, equity", e.auditTalent)
	run("platform", "policies, workflows, webhooks, ops, ownership, inventory, rules, periods", e.auditPlatform)
	run("misc", "MFA, SSO, reset, contact, switch org, timesheets, payment failures", e.auditMisc)
	run("touch-tables", "touch all remaining tables", e.auditTouchTables)
	run("deep-touch-tables", "deep touch all tables (insert+rollback)", e.auditDeepTouchTables)
	if err := e.auditCatalogue(results); err != nil {
		fmt.Println("CATALOGUE AUDIT ERROR:", err)
		failed++
	}
	db.SetQueryObserver(nil)
	e.writeUseEvidence(failed == 0)
	fmt.Printf("\nLAUNCH AUDIT TOTAL %d | PASS %d | FAIL %d\n", passed+failed, passed, failed)
	if failed > 0 {
		os.Exit(1)
	}
}

func (e *env) uniq() string {
	n := atomic.AddInt64(&e.seq, 1)
	return fmt.Sprintf("%d_%d", time.Now().UnixNano()%1_000_000_000, n)
}

func ctxAs(tid, uid, role string) context.Context {
	return httpx.WithAuth(context.Background(), tid, uid, role, "user")
}

func (e *env) execAs(tid, uid, sql string, args ...any) error {
	return e.store.WithTenant(ctxAs(tid, uid, "owner"), tid, uid, func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), sql, args...)
		return err
	})
}

func (e *env) queryRowAs(tid, uid, sql string, args []any, dest ...any) error {
	return e.store.WithTenant(ctxAs(tid, uid, "owner"), tid, uid, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), sql, args...).Scan(dest...)
	})
}

func (e *env) newUserWithPassword(role, name string) (email, uid string, hash string, err error) {
	email = fmt.Sprintf("audit-%s-%s@example.test", role, e.uniq())
	hash, err = auth.HashPassword("AuditPass123!")
	if err != nil {
		return "", "", "", err
	}
	err = e.store.WithUser(e.ctx, "", func(tx pgx.Tx) error {
		return tx.QueryRow(e.ctx, `insert into users (email,name,password_hash) values ($1,$2,$3) returning id::text`,
			email, name, hash).Scan(&uid)
	})
	return email, uid, hash, err
}

func (e *env) newOrg(name, country, currency string) (tid, uid string, err error) {
	email, uid, _, err := e.newUserWithPassword("org", "Audit Owner")
	if err != nil {
		return "", "", err
	}
	_ = email
	ctx := httpx.WithAuth(context.Background(), "", uid, "", "user")
	org, err := e.app.CreateOrganization(ctx, app.OrgCreateInput{Name: name + " " + e.uniq(), Country: country, Currency: currency, Timezone: "UTC"})
	if err != nil {
		return "", "", err
	}
	return org.ID, uid, nil
}

func (e *env) installPack(tid, uid, path string) error {
	pk, err := pack.LoadPack(path)
	if err != nil {
		return err
	}
	ctx := ctxAs(tid, uid, "owner")
	return e.store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
		return pack.InstallPack(ctx, tx, tid, pk)
	})
}

func (e *env) createEmployee(tid, uid string, monthly int64) (hr.EmployeeView, error) {
	ctx := ctxAs(tid, uid, "owner")
	emp, err := e.hr.CreateEmployee(ctx, hr.CreateEmployeeInput{FirstName: "Audit", LastName: "Worker", StartDate: "2026-01-01"})
	if err != nil {
		return emp, err
	}
	err = e.store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), `insert into employment_terms
			(tenant_id, employee_id, kind, amount_cents, pay_frequency, effective_from, effective_to)
			values ($1,$2,'salary',$3,'monthly','2026-01-01',null)`, tid, emp.ID, monthly*12)
		return err
	})
	return emp, err
}

func (e *env) calcRun(tid, uid, ps, pe, pd string) (payroll.RunView, error) {
	ctx := ctxAs(tid, uid, "owner")
	id, err := e.pay.CreateRun(ctx, "audit run", ps, pe, pd)
	if err != nil {
		return payroll.RunView{}, err
	}
	return e.pay.Calculate(ctx, id)
}

func lineFor(run payroll.RunView, empID string) payroll.LineView {
	for _, l := range run.Lines {
		if l.EmployeeID == empID {
			return l
		}
	}
	return payroll.LineView{}
}

func (e *env) doHTTP(token, method, path, body string) (int, string) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.app.Middleware(e.router).ServeHTTP(rec, req)
	pattern := ""
	if mux, ok := e.router.(*http.ServeMux); ok {
		_, pattern = mux.Handler(req)
	}
	e.recordRoute(method, pattern, rec.Code)
	return rec.Code, rec.Body.String()
}

func (e *env) auditPermissionRevocation() error {
	ownerEmail := fmt.Sprintf("audit-owner-%s@example.test", e.uniq())
	signup, err := e.app.Signup(e.ctx, app.SignupInput{
		Email: ownerEmail, Password: "AuditPass123!", Name: "Audit Owner",
	})
	if err != nil {
		return fmt.Errorf("signup: %w", err)
	}
	owner := signup.UserID
	orgCtx := httpx.WithAuth(context.Background(), "", owner, "", "user")
	org, err := e.app.CreateOrganization(orgCtx, app.OrgCreateInput{
		Name: "Audit Permission Co " + e.uniq(), Country: "GM", Currency: "GMD", Timezone: "UTC",
	})
	if err != nil {
		return fmt.Errorf("create org: %w", err)
	}
	tid := org.ID
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return fmt.Errorf("install GM pack: %w", err)
	}
	if _, err := e.createEmployee(tid, owner, 5000000); err != nil {
		return fmt.Errorf("create employee: %w", err)
	}
	run, err := e.calcRun(tid, owner, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		return fmt.Errorf("calculate run: %w", err)
	}

	basePerms := []string{
		"org.read", "members.read",
		"finance.read", "finance.create", "finance.update", "finance.approve", "finance.post",
		"payroll.read", "payroll.prepare",
		"people.read", "people.manage", "people.sensitive",
		"approvals.decide", "agents.use", "agents.actions",
	}
	ownerCtx := httpx.WithAuth(e.ctx, tid, owner, "owner", "user")
	role, err := e.app.CreateRole(ownerCtx, app.RoleInput{Name: "Restricted Payroll Manager", BaseRole: "manager", Permissions: basePerms})
	if err != nil {
		return fmt.Errorf("create restricted role: %w", err)
	}
	mgrEmail, mgrID, _, err := e.newUserWithPassword("manager", "Restricted Manager")
	if err != nil {
		return fmt.Errorf("create manager user: %w", err)
	}
	if err := e.execAs(tid, owner, `insert into memberships (tenant_id,user_id,role) values ($1,$2,$3)`, tid, mgrID, role.Key); err != nil {
		return fmt.Errorf("insert manager membership: %w", err)
	}
	login, err := e.app.Login(e.ctx, mgrEmail, "AuditPass123!")
	if err != nil {
		return fmt.Errorf("manager login: %w", err)
	}
	code, body := e.doHTTP(login.Token, "POST", "/v1/pay-runs/"+run.ID+"/approve", "{}")
	if code != http.StatusForbidden {
		return fmt.Errorf("restricted manager approve status=%d body=%s; want 403", code, body)
	}
	var status string
	if err := e.queryRowAs(tid, owner, `select status from pay_runs where tenant_id=$1 and id=$2`, []any{tid, run.ID}, &status); err != nil {
		return fmt.Errorf("read run status: %w", err)
	}
	if status != "calculated" {
		return fmt.Errorf("run status=%s after denied approval; want calculated", status)
	}

	grant := append(append([]string{}, basePerms...), "payroll.approve")
	if err := e.app.UpdateRole(ownerCtx, role.Key, app.RoleUpdateInput{Permissions: &grant}); err != nil {
		return fmt.Errorf("grant payroll.approve: %w", err)
	}
	code, body = e.doHTTP(login.Token, "POST", "/v1/pay-runs/"+run.ID+"/approve", "{}")
	if code != http.StatusOK {
		return fmt.Errorf("granted manager approve status=%d body=%s; want 200", code, body)
	}
	if err := e.queryRowAs(tid, owner, `select status from pay_runs where tenant_id=$1 and id=$2`, []any{tid, run.ID}, &status); err != nil {
		return fmt.Errorf("read run status after approval: %w", err)
	}
	if status != "approved" {
		return fmt.Errorf("run status=%s after granted approval; want approved", status)
	}

	// A direct deny override on a default manager role must also block approval.
	denyEmail, denyID, _, err := e.newUserWithPassword("manager", "Denied Manager")
	if err != nil {
		return fmt.Errorf("create deny-override user: %w", err)
	}
	if err := e.execAs(tid, owner, `insert into memberships (tenant_id,user_id,role) values ($1,$2,'manager')`, tid, denyID); err != nil {
		return fmt.Errorf("insert default manager membership: %w", err)
	}
	deny := []app.MemberPerm{{Permission: "payroll.approve", Effect: "deny"}}
	if err := e.app.UpdateMember(ownerCtx, denyID, app.MemberUpdateInput{Permissions: &deny}); err != nil {
		return fmt.Errorf("set deny override: %w", err)
	}
	denyLogin, err := e.app.Login(e.ctx, denyEmail, "AuditPass123!")
	if err != nil {
		return fmt.Errorf("deny-override login: %w", err)
	}
	run2, err := e.calcRun(tid, owner, "2026-02-01", "2026-02-28", "2026-02-28")
	if err != nil {
		return fmt.Errorf("calculate second run: %w", err)
	}
	code, body = e.doHTTP(denyLogin.Token, "POST", "/v1/pay-runs/"+run2.ID+"/approve", "{}")
	if code != http.StatusForbidden {
		return fmt.Errorf("deny-override manager approve status=%d body=%s; want 403", code, body)
	}
	fmt.Println("  evidence: restricted role 403, granted role 200, deny override 403")
	return nil
}

type countryCase struct {
	name, country, currency, pack    string
	gross                            int64
	paye, state, fica, other, pretax int64
	beforeTax, employer, net         int64
}

func bdStr(l payroll.LineView, key string) string {
	if m, ok := l.Breakdown.(map[string]any); ok {
		if s, ok := m[key].(string); ok {
			return s
		}
	}
	return ""
}

func bdInt(l payroll.LineView, key string) int64 {
	if m, ok := l.Breakdown.(map[string]any); ok {
		switch v := m[key].(type) {
		case int64:
			return v
		case int:
			return int64(v)
		case float64:
			return int64(v)
		}
	}
	return 0
}

// auditCountryPacks checks each covered country against the tax pack rules,
// including worker and employer contributions and net pay. Expected numbers
// are derived from the pack JSON, not from the product code.
func (e *env) auditCountryPacks() error {
	var failures []string
	addFail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}
	cases := []countryCase{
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
		{name: "Tanzania resident", country: "TZ", currency: "TZS", pack: "tz/2026",
			gross: 5000000, state: 150000, beforeTax: 500000, employer: 675000, net: 4350000},
	}
	for _, tc := range cases {
		tid, uid, err := e.newOrg("Audit "+tc.name, tc.country, tc.currency)
		if err != nil {
			return fmt.Errorf("%s org: %w", tc.name, err)
		}
		if err := e.installPack(tid, uid, tc.pack); err != nil {
			return fmt.Errorf("%s install pack: %w", tc.name, err)
		}
		emp, err := e.createEmployee(tid, uid, tc.gross)
		if err != nil {
			return fmt.Errorf("%s employee: %w", tc.name, err)
		}
		run, err := e.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
		if err != nil {
			return fmt.Errorf("%s calculate payroll: %w", tc.name, err)
		}
		line := lineFor(run, emp.ID)
		gotBefore := bdInt(line, "before_tax_cents")
		wantPretax := tc.pretax + tc.beforeTax
		fmt.Printf("  evidence: %-18s gross=%d pretax=%d beforeTax=%d fed=%d state=%d fica=%d other=%d employer=%d net=%d\n",
			tc.name, line.GrossCents, line.PretaxCents, gotBefore, line.FederalCents, line.StateCents, line.FICACents, line.OtherCents, line.EmployerCents, line.NetCents)
		if line.GrossCents != tc.gross {
			addFail("%s gross=%d; want %d", tc.name, line.GrossCents, tc.gross)
		}
		if line.PretaxCents != wantPretax || line.FederalCents != tc.paye || line.StateCents != tc.state || line.FICACents != tc.fica || line.OtherCents != tc.other || line.NetCents != tc.net || line.EmployerCents != tc.employer {
			addFail("%s pretax/PAYE/state/fica/other/employer/net=%d/%d/%d/%d/%d/%d/%d; want %d/%d/%d/%d/%d/%d/%d",
				tc.name, line.PretaxCents, line.FederalCents, line.StateCents, line.FICACents, line.OtherCents, line.EmployerCents, line.NetCents,
				wantPretax, tc.paye, tc.state, tc.fica, tc.other, tc.employer, tc.net)
		}
		if gotBefore != tc.beforeTax {
			addFail("%s before-tax employee deductions=%d; want %d", tc.name, gotBefore, tc.beforeTax)
		}
		// Both employee and employer contributions must be present where the pack defines employer lines.
		if line.EmployerCents <= 0 {
			addFail("%s employer contribution=%d; want > 0", tc.name, line.EmployerCents)
		}
		if line.GrossCents-line.PretaxCents-line.FederalCents-line.StateCents-line.FICACents-line.OtherCents-line.GarnishmentCents != line.NetCents {
			addFail("%s net does not reconcile: gross-deductions=%d net=%d", tc.name,
				line.GrossCents-line.PretaxCents-line.FederalCents-line.StateCents-line.FICACents-line.OtherCents, line.NetCents)
		}
	}
	if len(failures) > 0 {
		return fmt.Errorf("%d country checks failed", len(failures))
	}
	return nil
}

func (e *env) auditTanzaniaResidency() error {
	tid, uid, err := e.newOrg("Audit TZ Residency", "TZ", "TZS")
	if err != nil {
		return err
	}
	if err := e.installPack(tid, uid, "tz/2026"); err != nil {
		return err
	}
	resident, err := e.createEmployee(tid, uid, 5000000)
	if err != nil {
		return err
	}
	nonresident, err := e.createEmployee(tid, uid, 5000000)
	if err != nil {
		return err
	}
	if err := e.execAs(tid, uid, `update employees set nationality='TZ' where id=$1`, resident.ID); err != nil {
		return err
	}
	if err := e.execAs(tid, uid, `update employees set nationality='KE' where id=$1`, nonresident.ID); err != nil {
		return err
	}
	ctx := ctxAs(tid, uid, "owner")
	if _, err := e.pay.CreatePermit(ctx, payroll.PermitInput{
		EmployeeID: nonresident.ID, DocType: "work_permit", DocNumber: "TZ-WP-1",
		IssuingCountry: "TZ", Status: "valid", IssuedOn: "2026-01-01", ExpiresOn: "2026-12-31",
	}); err != nil {
		return fmt.Errorf("valid permit: %w", err)
	}
	run, err := e.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		return err
	}
	rLine, nLine := lineFor(run, resident.ID), lineFor(run, nonresident.ID)
	if bdInt(rLine, "before_tax_cents") != 500000 || rLine.StateCents != 150000 || rLine.FederalCents != 0 || rLine.NetCents != 4350000 {
		return fmt.Errorf("resident beforeTax/NHIF/PAYE/net=%d/%d/%d/%d; want 500000/150000/0/4350000", bdInt(rLine, "before_tax_cents"), rLine.StateCents, rLine.FederalCents, rLine.NetCents)
	}
	if bdInt(nLine, "before_tax_cents") != 500000 || nLine.StateCents != 150000 || nLine.FederalCents != 750000 || nLine.NetCents != 3600000 {
		return fmt.Errorf("nonresident beforeTax/NHIF/PAYE/net=%d/%d/%d/%d; want 500000/150000/750000/3600000", bdInt(nLine, "before_tax_cents"), nLine.StateCents, nLine.FederalCents, nLine.NetCents)
	}
	if _, err := e.pay.CreatePermit(ctx, payroll.PermitInput{
		EmployeeID: nonresident.ID, DocType: "work_permit", DocNumber: "TZ-WP-1",
		IssuingCountry: "TZ", Status: "expired", IssuedOn: "2025-01-01", ExpiresOn: "2025-12-31",
	}); err != nil {
		return fmt.Errorf("expire permit: %w", err)
	}
	runFeb, err := e.calcRun(tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	if err != nil {
		return err
	}
	expLine := lineFor(runFeb, nonresident.ID)
	if expLine.FederalCents != 0 || expLine.NetCents != 4350000 {
		return fmt.Errorf("expired permit PAYE/net=%d/%d; want resident 0/4350000", expLine.FederalCents, expLine.NetCents)
	}
	noDoc, err := e.createEmployee(tid, uid, 5000000)
	if err != nil {
		return err
	}
	if err := e.execAs(tid, uid, `update employees set nationality='NG' where id=$1`, noDoc.ID); err != nil {
		return err
	}
	runMar, err := e.calcRun(tid, uid, "2026-03-01", "2026-03-31", "2026-03-31")
	if err != nil {
		return err
	}
	noDocLine := lineFor(runMar, noDoc.ID)
	if noDocLine.FederalCents != 0 || noDocLine.NetCents != 4350000 {
		return fmt.Errorf("foreign national without permit PAYE/net=%d/%d; want resident 0/4350000", noDocLine.FederalCents, noDocLine.NetCents)
	}
	fmt.Println("  evidence: valid permit non-resident PAYE=750000 net=3600000; resident PAYE=0 net=4350000; expired/no-doc fallback resident")
	return nil
}

func (e *env) newOrgLogin(name, country, currency string) (tid, uid, token string, err error) {
	email := fmt.Sprintf("audit-owner-%s@example.test", e.uniq())
	signup, err := e.app.Signup(e.ctx, app.SignupInput{
		Email: email, Password: "AuditPass123!", Name: "Audit Owner",
	})
	if err != nil {
		return "", "", "", err
	}
	uid = signup.UserID
	orgCtx := httpx.WithAuth(context.Background(), "", uid, "", "user")
	var org app.OrgView
	org, err = e.app.CreateOrganization(orgCtx, app.OrgCreateInput{
		Name: name + " " + e.uniq(), Country: country, Currency: currency, Timezone: "UTC",
	})
	if err != nil {
		return "", "", "", err
	}
	login, err := e.app.Login(e.ctx, email, "AuditPass123!")
	if err != nil {
		return "", "", "", err
	}
	return org.ID, uid, login.Token, nil
}

func (e *env) addMember(tid, roleKey, name string) (email, uid, token string, err error) {
	email, uid, _, err = e.newUserWithPassword("manager", name)
	if err != nil {
		return "", "", "", err
	}
	if err := e.execAs(tid, uid, `insert into memberships (tenant_id,user_id,role) values ($1,$2,$3)`, tid, uid, roleKey); err != nil {
		return "", "", "", err
	}
	login, err := e.app.Login(e.ctx, email, "AuditPass123!")
	if err != nil {
		return "", "", "", err
	}
	return email, uid, login.Token, nil
}

func (e *env) countAs(tid, uid, sql string, args ...any) (int, error) {
	var n int
	err := e.store.WithTenant(ctxAs(tid, uid, "owner"), tid, uid, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), sql, args...).Scan(&n)
	})
	return n, err
}

// auditPermissionPeopleManage checks a custom manager role that lacks
// people.manage: creating an employee must be refused at the HTTP boundary,
// and allowed once the permission is granted.
func (e *env) auditPermissionPeopleManage() error {
	tid, owner, err := e.newOrg("Audit People Perm", "GM", "GMD")
	if err != nil {
		return err
	}
	ownerCtx := httpx.WithAuth(e.ctx, tid, owner, "owner", "user")
	role, err := e.app.CreateRole(ownerCtx, app.RoleInput{
		Name: "People Restricted Manager", BaseRole: "manager",
		Permissions: []string{"org.read", "people.read", "members.read", "approvals.decide"},
	})
	if err != nil {
		return fmt.Errorf("create restricted role: %w", err)
	}
	_, mgrID, token, err := e.addMember(tid, role.Key, "People Restricted Manager")
	if err != nil {
		return err
	}
	body := `{"first_name":"Blocked","last_name":"Hire","start_date":"2026-01-01"}`
	code, resp := e.doHTTP(token, "POST", "/v1/employees", body)
	if code != http.StatusForbidden {
		return fmt.Errorf("restricted manager create employee status=%d body=%s; want 403", code, resp)
	}
	n, err := e.countAs(tid, owner, `select count(*) from employees where tenant_id=$1 and first_name='Blocked' and last_name='Hire'`, tid)
	if err != nil {
		return err
	}
	if n != 0 {
		return fmt.Errorf("employee row count=%d after denied create; want 0", n)
	}
	nocode, resp2 := e.doHTTP(token, "GET", "/v1/employees", "")
	if nocode != http.StatusOK {
		return fmt.Errorf("restricted manager read employees status=%d body=%s; want 200 (people.read is granted)", nocode, resp2)
	}
	if err := e.app.UpdateRole(ownerCtx, role.Key, app.RoleUpdateInput{Permissions: &[]string{"org.read", "people.read", "people.manage", "members.read", "approvals.decide"}}); err != nil {
		return fmt.Errorf("grant people.manage: %w", err)
	}
	code, resp = e.doHTTP(token, "POST", "/v1/employees", body)
	if code != http.StatusCreated {
		return fmt.Errorf("granted manager create employee status=%d body=%s; want 201", code, resp)
	}
	n, err = e.countAs(tid, owner, `select count(*) from employees where tenant_id=$1 and first_name='Blocked' and last_name='Hire'`, tid)
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("employee row count=%d after grant; want 1", n)
	}
	_ = mgrID
	fmt.Println("  evidence: create employee 403 without people.manage, read 200, create 201 after grant")
	return nil
}

func (e *env) createHourlyEmployee(tid, uid string, rate int64) (hr.EmployeeView, error) {
	ctx := ctxAs(tid, uid, "owner")
	emp, err := e.hr.CreateEmployee(ctx, hr.CreateEmployeeInput{FirstName: "Clock", LastName: "Worker", StartDate: "2026-01-01"})
	if err != nil {
		return emp, err
	}
	err = e.store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), `insert into employment_terms
			(tenant_id, employee_id, kind, amount_cents, pay_frequency, effective_from, effective_to)
			values ($1,$2,'hourly',$3,'monthly','2026-01-01',null)`, tid, emp.ID, rate)
		return err
	})
	return emp, err
}

// auditGambiaNonresident checks that a foreign worker gets the resident rate
// by default (with a warning), a permit alone does not invent a non-resident
// rate, and a self-serve non-resident rule applies only to the permitted
// foreign worker, not local or undocumented workers.
func (e *env) auditGambiaNonresident() error {
	tid, uid, err := e.newOrg("Audit GM Nonresident", "GM", "GMD")
	if err != nil {
		return err
	}
	if err := e.installPack(tid, uid, "gm/2026"); err != nil {
		return err
	}
	local, err := e.createEmployee(tid, uid, 5000000)
	if err != nil {
		return err
	}
	foreign, err := e.createEmployee(tid, uid, 5000000)
	if err != nil {
		return err
	}
	noDoc, err := e.createEmployee(tid, uid, 5000000)
	if err != nil {
		return err
	}
	for _, u := range []struct{ id, nat string }{{local.ID, "GM"}, {foreign.ID, "KE"}, {noDoc.ID, "NG"}} {
		if err := e.execAs(tid, uid, `update employees set nationality=$2 where id=$1`, u.id, u.nat); err != nil {
			return err
		}
	}
	ctx := ctxAs(tid, uid, "owner")
	if _, err := e.pay.CreatePermit(ctx, payroll.PermitInput{
		EmployeeID: foreign.ID, DocType: "work_permit", DocNumber: "GM-WP-1",
		IssuingCountry: "GM", Status: "valid", IssuedOn: "2026-01-01", ExpiresOn: "2026-12-31",
	}); err != nil {
		return fmt.Errorf("valid permit: %w", err)
	}
	// No non-resident lines in the GM pack: must fall back to resident with a warning.
	runJan, err := e.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		return err
	}
	fJan := lineFor(runJan, foreign.ID)
	if fJan.FederalCents != 1133270 {
		return fmt.Errorf("GM permitted foreign without nonresident rule PAYE=%d; want resident 1133270", fJan.FederalCents)
	}
	warn := bdStr(fJan, "tax_group_warning")
	if !strings.Contains(warn, "nonresident rate not installed") {
		return fmt.Errorf("GM permitted foreign warning=%q; want nonresident-rate-not-installed warning", warn)
	}
	fmt.Printf("  evidence: GM permitted foreign with no nonresident line falls back to resident PAYE=%d warning=%q\n", fJan.FederalCents, warn)

	// Org adds its own non-resident tax line (self-serve).
	rule, err := e.rules.Create(ctx, rules.CreateInput{
		Code: "gm_nonresident_tax", Scope: "tenant", Country: "GM", Module: "payroll",
		Expression: "gross_cents*0.20", Source: "self-serve audit",
		Params: json.RawMessage(`{"statutory":true,"name":"Gambia non-resident tax","side":"worker","base":"gross","order":1,"slot":"federal","account_code":"2100","tax_group":"nonresident"}`),
	})
	if err != nil {
		return fmt.Errorf("create nonresident rule: %w", err)
	}
	if err := e.rules.Approve(ctx, rule.ID); err != nil {
		return fmt.Errorf("approve nonresident rule: %w", err)
	}
	runFeb, err := e.calcRun(tid, uid, "2026-02-01", "2026-02-28", "2026-02-28")
	if err != nil {
		return err
	}
	lLine, fLine, nLine := lineFor(runFeb, local.ID), lineFor(runFeb, foreign.ID), lineFor(runFeb, noDoc.ID)
	if fLine.FederalCents != 1000000 || fLine.NetCents != 3750000 {
		return fmt.Errorf("GM permitted foreign with nonresident rule PAYE/net=%d/%d; want 1000000/3750000", fLine.FederalCents, fLine.NetCents)
	}
	if lLine.FederalCents != 1133270 || lLine.NetCents != 3616730 {
		return fmt.Errorf("GM local PAYE/net=%d/%d; want resident 1133270/3616730 (must not get nonresident rate)", lLine.FederalCents, lLine.NetCents)
	}
	if nLine.FederalCents != 1133270 || nLine.NetCents != 3616730 {
		return fmt.Errorf("GM foreign without permit PAYE/net=%d/%d; want resident 1133270/3616730", nLine.FederalCents, nLine.NetCents)
	}
	if bdStr(fLine, "tax_group_warning") != "" {
		return fmt.Errorf("GM permitted foreign still has warning %q after nonresident rule", bdStr(fLine, "tax_group_warning"))
	}
	fmt.Printf("  evidence: GM nonresident rule -> permitted foreign PAYE=%d net=%d; local PAYE=%d; no-doc foreign PAYE=%d\n", fLine.FederalCents, fLine.NetCents, lLine.FederalCents, nLine.FederalCents)
	return nil
}

// auditClockIn checks real clock-in/clock-out through HTTP, persistence,
// duplicate guard, and that clocked minutes drive hourly gross pay.
func (e *env) auditClockIn() error {
	tid, owner, token, err := e.newOrgLogin("Audit Clock", "GM", "GMD")
	if err != nil {
		return err
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return err
	}
	emp, err := e.createHourlyEmployee(tid, owner, 2000)
	if err != nil {
		return fmt.Errorf("create hourly employee: %w", err)
	}

	code, body := e.doHTTP(token, "POST", "/v1/clock/in", fmt.Sprintf(`{"employee_id":%q,"at":"2026-01-05T09:00:00Z","note":"shift:09:00"}`, emp.ID))
	if code != http.StatusCreated {
		return fmt.Errorf("clock in status=%d body=%s; want 201", code, body)
	}
	var punch struct {
		ID       string `json:"id"`
		PunchIn  string `json:"punch_in"`
		PunchOut string `json:"punch_out"`
		WorkMin  int64  `json:"work_minutes"`
	}
	if err := json.Unmarshal([]byte(body), &punch); err != nil {
		return fmt.Errorf("parse clock in response: %w", err)
	}
	if punch.ID == "" {
		return fmt.Errorf("clock in response has no id: %s", body)
	}
	var inOK, outNull bool
	var workMin int64
	if err := e.queryRowAs(tid, owner, `select punch_in = '2026-01-05T09:00:00Z'::timestamptz, punch_out is null, work_minutes from clock_punches where tenant_id=$1 and id=$2`, []any{tid, punch.ID}, &inOK, &outNull, &workMin); err != nil {
		return fmt.Errorf("read clock punch row: %w", err)
	}
	if !inOK || !outNull || workMin != 0 {
		return fmt.Errorf("stored punch inOK=%t outNull=%t work=%d; want true/true/0", inOK, outNull, workMin)
	}

	code, body = e.doHTTP(token, "POST", "/v1/clock/in", fmt.Sprintf(`{"employee_id":%q,"at":"2026-01-05T10:00:00Z"}`, emp.ID))
	if code != http.StatusConflict {
		return fmt.Errorf("second open clock in same day status=%d body=%s; want 409", code, body)
	}

	code, body = e.doHTTP(token, "POST", "/v1/clock/out", fmt.Sprintf(`{"punch_id":%q,"at":"2026-01-05T17:00:00Z","break_minutes":30}`, punch.ID))
	if code != http.StatusOK {
		return fmt.Errorf("clock out status=%d body=%s; want 200", code, body)
	}
	if err := json.Unmarshal([]byte(body), &punch); err != nil {
		return fmt.Errorf("parse clock out response: %w", err)
	}
	if punch.WorkMin != 450 || punch.PunchOut == "" {
		return fmt.Errorf("clock out work_minutes=%d punch_out=%q; want 450 and set", punch.WorkMin, punch.PunchOut)
	}
	var outOK bool
	if err := e.queryRowAs(tid, owner, `select punch_out = '2026-01-05T17:00:00Z'::timestamptz, work_minutes, break_minutes from clock_punches where tenant_id=$1 and id=$2`, []any{tid, punch.ID}, &outOK, &workMin, new(int64)); err != nil {
		return fmt.Errorf("reread clock punch row: %w", err)
	}
	if !outOK || workMin != 450 {
		return fmt.Errorf("stored outOK=%t work_minutes=%d; want true/450", outOK, workMin)
	}

	code, body = e.doHTTP(token, "GET", "/v1/clock/punches?employee_id="+emp.ID, "")
	if code != http.StatusOK || !strings.Contains(body, punch.ID) {
		return fmt.Errorf("list punches status=%d contains=%t; want 200 with punch", code, strings.Contains(body, punch.ID))
	}

	run, err := e.calcRun(tid, owner, "2026-01-01", "2026-01-31", "2026-01-31")
	if err != nil {
		return fmt.Errorf("calculate payroll: %w", err)
	}
	line := lineFor(run, emp.ID)
	// 450 minutes = 7.5h; 2000 cents/hour -> gross 15000; GM PAYE 0, NPF 5% 750.
	if line.GrossCents != 15000 || line.NetCents != 14250 || line.FederalCents != 0 || line.FICACents != 750 {
		return fmt.Errorf("hourly pay gross/fed/fica/net=%d/%d/%d/%d; want 15000/0/750/14250", line.GrossCents, line.FederalCents, line.FICACents, line.NetCents)
	}
	fmt.Printf("  evidence: clock punch stored; 450 work minutes; hourly gross=%d employee NPF=%d net=%d\n", line.GrossCents, line.FICACents, line.NetCents)
	return nil
}

// auditPayslipDeductions checks that the stored payslip body accounts for
// before-tax worker contributions (not just the net result).
func (e *env) auditPayslipDeductions() error {
	cases := []struct {
		name, country, currency, pack string
		gross, before                 int64
		label                         string
	}{
		{"Kenya", "KE", "KES", "ke/2026", 5000000, 512500, "NSSF+SHIF+Housing"},
		{"Tanzania", "TZ", "TZS", "tz/2026", 5000000, 500000, "NSSF"},
		{"Nigeria", "NG", "NGN", "ng/2026", 5000000, 400000, "pension"},
	}
	var failures []string
	for _, tc := range cases {
		tid, uid, err := e.newOrg("Audit Payslip "+tc.name, tc.country, tc.currency)
		if err != nil {
			return err
		}
		if err := e.installPack(tid, uid, tc.pack); err != nil {
			return err
		}
		emp, err := e.createEmployee(tid, uid, tc.gross)
		if err != nil {
			return err
		}
		run, err := e.calcRun(tid, uid, "2026-01-01", "2026-01-31", "2026-01-31")
		if err != nil {
			return err
		}
		if err := e.pay.WritePayslips(ctxAs(tid, uid, "owner"), run); err != nil {
			return fmt.Errorf("%s write payslip: %w", tc.name, err)
		}
		var body string
		if err := e.queryRowAs(tid, uid, `select p.body from payslips p join pay_run_lines l on l.id=p.pay_run_line_id where p.tenant_id=$1 and l.employee_id=$2 order by p.created_at desc limit 1`, []any{tid, emp.ID}, &body); err != nil {
			return fmt.Errorf("%s read payslip: %w", tc.name, err)
		}
		amount := fmt.Sprintf("%d", tc.before)
		shown := false
		for _, ln := range strings.Split(body, "\n") {
			if strings.HasPrefix(ln, "Gross") || strings.HasPrefix(ln, "Net") || strings.HasPrefix(ln, "Pay date") || strings.HasPrefix(ln, "Period") {
				continue
			}
			for _, f := range strings.Fields(ln) {
				if strings.Trim(f, ".,;:%") == amount {
					shown = true
				}
			}
		}
		if !shown {
			msg := fmt.Sprintf("%s payslip omits before-tax worker deduction %d (%s); payslip body: %s", tc.name, tc.before, tc.label, strings.ReplaceAll(body, "\n", " | "))
			failures = append(failures, msg)
			fmt.Println("  FAIL " + msg)
		} else {
			fmt.Printf("  evidence: %s payslip shows %s=%d\n", tc.name, tc.label, tc.before)
		}
	}
	if len(failures) > 0 {
		return fmt.Errorf("%d payslips omit worker deductions", len(failures))
	}
	return nil
}

// auditSelfServeCountry checks an uncovered country (GH, no pack). The system
// must not invent tax. When the org adds its own approved statutory rules, the
// run must use those rules for worker and employer sides.
func (e *env) auditSelfServeCountry() error {
	tid, owner, _, err := e.newOrgLogin("Audit Self Serve", "GH", "GHS")
	if err != nil {
		return err
	}
	emp, err := e.createEmployee(tid, owner, 1000000)
	if err != nil {
		return err
	}
	if _, err := e.calcRun(tid, owner, "2026-01-01", "2026-01-31", "2026-01-31"); err == nil {
		return fmt.Errorf("GH payroll calculated with no tax setup; want an error, not invented tax")
	} else {
		fmt.Printf("  evidence: uncovered country GH without setup -> %v\n", err)
	}
	ctx := ctxAs(tid, owner, "owner")
	worker, err := e.rules.Create(ctx, rules.CreateInput{
		Code: "gh_custom_tax", Scope: "tenant", Country: "GH", Module: "payroll",
		Expression: "gross_cents*0.05", Source: "self-serve audit",
		Params: json.RawMessage(`{"statutory":true,"name":"Ghana custom income tax","side":"worker","base":"gross","order":1,"slot":"federal","account_code":"2100","tax_group":"resident"}`),
	})
	if err != nil {
		return fmt.Errorf("create worker rule: %w", err)
	}
	if err := e.rules.Approve(ctx, worker.ID); err != nil {
		return fmt.Errorf("approve worker rule: %w", err)
	}
	employer, err := e.rules.Create(ctx, rules.CreateInput{
		Code: "gh_custom_employer", Scope: "tenant", Country: "GH", Module: "payroll",
		Expression: "gross_cents*0.10", Source: "self-serve audit",
		Params: json.RawMessage(`{"statutory":true,"name":"Ghana custom employer contribution","side":"employer","base":"gross","order":2,"slot":"futa","account_code":"5020","tax_group":"resident"}`),
	})
	if err != nil {
		return fmt.Errorf("create employer rule: %w", err)
	}
	if err := e.rules.Approve(ctx, employer.ID); err != nil {
		return fmt.Errorf("approve employer rule: %w", err)
	}
	run, err := e.calcRun(tid, owner, "2026-02-01", "2026-02-28", "2026-02-28")
	if err != nil {
		return fmt.Errorf("calculate with self-serve rules: %w", err)
	}
	line := lineFor(run, emp.ID)
	if line.GrossCents != 1000000 || line.FederalCents != 50000 || line.EmployerCents != 100000 || line.NetCents != 950000 {
		return fmt.Errorf("GH self-serve gross/worker/employer/net=%d/%d/%d/%d; want 1000000/50000/100000/950000", line.GrossCents, line.FederalCents, line.EmployerCents, line.NetCents)
	}
	fmt.Printf("  evidence: GH self-serve gross=%d worker tax=%d employer contribution=%d net=%d\n", line.GrossCents, line.FederalCents, line.EmployerCents, line.NetCents)
	return nil
}
