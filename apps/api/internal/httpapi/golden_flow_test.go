package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/accounting"
	"xeem/api/internal/app"
	"xeem/api/internal/auth"
	"xeem/api/internal/config"
	"xeem/api/internal/db"
	"xeem/api/internal/hr"
	"xeem/api/internal/meta"
	"xeem/api/internal/migrations"
	"xeem/api/internal/payroll"
	"xeem/api/internal/rules"
)

// TestHTTPGoldenFlow runs the whole money path over HTTP with the real
// middleware and a real Postgres database:
//
//	signup -> organization -> install US pack -> employee + salary term ->
//	pay run -> calculate -> approve -> post (balanced journal) -> payslips ->
//	invoice (sent, posted) -> payment -> invoice paid -> trial balance ties.
//
// It asserts exact cents: gross equals the term amount, net equals gross
// minus every deduction line, payslip net equals the run line, invoice total
// equals quantity * unit + tax, and the trial balance debits equal credits.
// It is skipped when XEEM_TEST_DATABASE_URL is unset.
func TestHTTPGoldenFlow(t *testing.T) {
	dbURL := os.Getenv("XEEM_TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("set XEEM_TEST_DATABASE_URL to run HTTP golden flow test")
	}
	if os.Getenv("XEEM_FIELD_KEY") == "" {
		_ = os.Setenv("XEEM_FIELD_KEY", strings.Repeat("ab", 32))
	}
	t.Setenv("XEEM_WEBHOOK_ALLOW_PRIVATE", "1")
	ctx := context.Background()
	store, err := db.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer store.Close()
	if err := store.Migrate(ctx, migrations.FS, migrations.Dir); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	cfg := config.Config{
		Env: "test", AppURL: "http://localhost:3000",
		JWTSecret: strings.Repeat("x", 32), EmailFrom: "no-reply@example.com",
	}
	svc := &app.Service{Store: store, Cfg: cfg}
	metaSvc := &meta.Service{Store: store}
	rulesSvc := &rules.Service{Store: store}
	srv := &Server{
		Store: store, App: svc,
		HR:      &hr.Service{Store: store, Meta: metaSvc},
		Payroll: &payroll.Service{Store: store, Rules: rulesSvc},
		Acct:    &accounting.Service{Store: store, Rules: rulesSvc},
		Rules:   rulesSvc, Meta: metaSvc,
	}
	handler := svc.Middleware(srv.Routes())
	tag := fmt.Sprintf("%d", time.Now().UnixNano())

	call := func(method, path, token string, body any) (int, []byte) {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			if err := json.NewEncoder(&buf).Encode(body); err != nil {
				t.Fatal(err)
			}
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.Bytes()
	}
	mustCode := func(want int, method, path, token string, body any) []byte {
		t.Helper()
		code, raw := call(method, path, token, body)
		if code != want {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, code, want, raw)
		}
		return raw
	}

	// Signup + organization.
	var authOut app.AuthOutput
	raw := mustCode(201, "POST", "/v1/auth/signup", "", map[string]any{
		"email": "golden-" + tag + "@example.test", "password": "StrongPass123!", "name": "Golden Owner",
	})
	if err := json.Unmarshal(raw, &authOut); err != nil {
		t.Fatal(err)
	}
	token := authOut.Token
	mustCode(201, "POST", "/v1/organizations", token, map[string]any{
		"name": "Golden Co " + tag, "country": "US", "currency": "USD",
	})
	// Install the US country pack (statutory rules, accounts, mappings).
	mustCode(200, "POST", "/v1/packs/us/install", token, map[string]any{})

	// Employee + salary term: USD 72,000.00 a year = 6,000.00 a month.
	const annualCents int64 = 7200000
	const grossCents int64 = annualCents / 12
	var emp struct {
		ID string `json:"id"`
	}
	raw = mustCode(201, "POST", "/v1/employees", token, map[string]any{
		"first_name": "Grace", "last_name": "Hopper", "start_date": "2026-01-01",
		"email": "grace-" + tag + "@example.test", "job_title": "Engineer",
	})
	_ = json.Unmarshal(raw, &emp)
	if emp.ID == "" {
		t.Fatalf("employee id missing: %s", raw)
	}
	mustCode(201, "POST", "/v1/employees/terms", token, map[string]any{
		"employee_id": emp.ID, "kind": "salary", "amount_cents": annualCents,
		"pay_frequency": "monthly", "effective_from": "2026-01-01",
	})

	// Pay run -> calculate.
	var run struct {
		ID string `json:"id"`
	}
	raw = mustCode(201, "POST", "/v1/pay-runs", token, map[string]any{
		"label": "January 2026", "period_start": "2026-01-01", "period_end": "2026-01-31",
		"pay_date": "2026-01-31", "run_type": "regular",
	})
	_ = json.Unmarshal(raw, &run)
	if run.ID == "" {
		t.Fatalf("pay run id missing: %s", raw)
	}
	raw = mustCode(200, "POST", "/v1/pay-runs/"+run.ID+"/calculate", token, map[string]any{})
	var calc payroll.RunView
	if err := json.Unmarshal(raw, &calc); err != nil {
		t.Fatal(err)
	}
	if len(calc.Lines) != 1 {
		t.Fatalf("expected 1 pay line, got %d: %s", len(calc.Lines), raw)
	}
	line := calc.Lines[0]
	if line.GrossCents != grossCents {
		t.Fatalf("gross_cents = %d, want %d", line.GrossCents, grossCents)
	}
	wantNet := line.GrossCents - line.PretaxCents - line.FederalCents - line.StateCents -
		line.FICACents - line.OtherCents - line.GarnishmentCents
	if line.NetCents != wantNet {
		t.Fatalf("net_cents = %d, want gross minus deductions = %d (line %+v)", line.NetCents, wantNet, line)
	}
	if line.NetCents <= 0 || line.NetCents >= line.GrossCents {
		t.Fatalf("net_cents = %d, expected a positive amount below gross", line.NetCents)
	}
	t.Logf("pay line: gross=%d federal=%d state=%d fica=%d net=%d employer=%d",
		line.GrossCents, line.FederalCents, line.StateCents, line.FICACents, line.NetCents, line.EmployerCents)

	// A second manager approves (the preparer can not approve their own run).
	approverEmail := "approver-" + tag + "@example.test"
	hash, err := auth.HashPassword("StrongPass123!")
	if err != nil {
		t.Fatal(err)
	}
	var tenantID, ownerID string
	// The owner id and tenant id come from the session listing endpoint.
	raw = mustCode(200, "GET", "/v1/me", token, nil)
	var me struct {
		UserID   string `json:"user_id"`
		TenantID string `json:"tenant_id"`
		Role     string `json:"role"`
	}
	if err := json.Unmarshal(raw, &me); err != nil {
		t.Fatal(err)
	}
	ownerID, tenantID = me.UserID, me.TenantID
	if tenantID == "" {
		t.Fatalf("owner has no active tenant: %s", raw)
	}
	err = store.WithTenant(ctx, tenantID, ownerID, func(tx pgx.Tx) error {
		var uid string
		if err := tx.QueryRow(ctx, `insert into users (email, name, password_hash) values ($1,$2,$3) returning id::text`,
			approverEmail, "Second Manager", hash).Scan(&uid); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `insert into memberships (tenant_id, user_id, role) values ($1,$2,'manager')`, tenantID, uid)
		return err
	})
	if err != nil {
		t.Fatalf("create approver: %v", err)
	}
	raw = mustCode(200, "POST", "/v1/auth/login", "", map[string]any{
		"email": approverEmail, "password": "StrongPass123!",
	})
	var approver app.AuthOutput
	if err := json.Unmarshal(raw, &approver); err != nil {
		t.Fatal(err)
	}
	if approver.Token == "" {
		t.Fatalf("approver login gave no token: %s", raw)
	}
	// Two-person rule: the preparer is refused.
	if code, raw := call("POST", "/v1/pay-runs/"+run.ID+"/approve", token, map[string]any{}); code != http.StatusBadRequest {
		t.Fatalf("preparer approve: got %d %s, want 400", code, raw)
	}
	// Approve -> post.
	mustCode(200, "POST", "/v1/pay-runs/"+run.ID+"/approve", approver.Token, map[string]any{})
	mustCode(200, "POST", "/v1/pay-runs/"+run.ID+"/post", token, map[string]any{})
	raw = mustCode(200, "GET", "/v1/pay-runs/"+run.ID, token, nil)
	var posted payroll.RunView
	if err := json.Unmarshal(raw, &posted); err != nil {
		t.Fatal(err)
	}
	if posted.Status != "posted" {
		t.Fatalf("run status = %q, want posted", posted.Status)
	}
	if posted.JournalID == "" {
		t.Fatalf("posted run has no journal: %s", raw)
	}

	// Payslips: employee net equals the run line net, in exact cents.
	raw = mustCode(200, "GET", "/v1/pay-runs/"+run.ID+"/payslips", token, nil)
	var slips []struct {
		EmployeeID string `json:"employee_id"`
		LineID     string `json:"pay_run_line_id"`
		Body       string `json:"body"`
	}
	if err := json.Unmarshal(raw, &slips); err != nil {
		t.Fatalf("payslips parse: %v (%s)", err, raw)
	}
	found := false
	netPlain := fmt.Sprintf("%d", line.NetCents)
	netDecimal := fmt.Sprintf("%d.%02d", line.NetCents/100, line.NetCents%100)
	for _, s := range slips {
		if s.EmployeeID == emp.ID {
			found = true
			if !strings.Contains(s.Body, netPlain) && !strings.Contains(s.Body, netDecimal) {
				t.Fatalf("payslip body does not show net %d: %q", line.NetCents, s.Body)
			}
			// Withheld amounts must match the run line too.
			if line.FederalCents > 0 && !strings.Contains(s.Body, fmt.Sprintf("%d", line.FederalCents)) {
				t.Fatalf("payslip body missing federal tax %d: %q", line.FederalCents, s.Body)
			}
		}
	}
	if !found {
		t.Fatalf("no payslip for employee: %s", raw)
	}

	// Capture webhook events for the tenant in a local receiver.
	var hookMu sync.Mutex
	hookEvents := map[string]int{}
	hookSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var wrapped struct {
			Event string `json:"event"`
		}
		_ = json.NewDecoder(r.Body).Decode(&wrapped)
		hookMu.Lock()
		hookEvents[wrapped.Event]++
		hookMu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer hookSrv.Close()
	err = store.WithTenant(ctx, tenantID, ownerID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `insert into webhooks (tenant_id, url, events, secret, active) values ($1,$2,$3,$4,true)`,
			tenantID, hookSrv.URL, []string{"*"}, "golden-webhook-secret-1234")
		return err
	})
	if err != nil {
		t.Fatalf("insert webhook: %v", err)
	}

	// Invoice 2 x 500.00 + 50.00 tax = 1050.00, sent (posts AR/revenue/tax).
	raw = mustCode(201, "POST", "/v1/invoices", token, map[string]any{
		"number": "INV-" + tag, "customer_name": "Acme Ltd", "customer_email": "ap@acme.test",
		"issue_date": "2026-01-15", "due_date": "2026-02-14", "memo": "Consulting", "send": true,
		"lines": []map[string]any{{
			"description": "Consulting", "quantity": "2", "unit_cents": 50000, "tax_cents": 5000,
		}},
	})
	var inv struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &inv)
	if inv.ID == "" {
		t.Fatalf("invoice id missing: %s", raw)
	}
	const invoiceTotal int64 = 2*50000 + 5000
	// Pay the exact invoice total.
	mustCode(201, "POST", "/v1/payments", token, map[string]any{
		"invoice_id": inv.ID, "amount_cents": invoiceTotal, "date": "2026-01-20", "method": "bank_transfer",
	})
	// Invoice is now paid; overpayment must be refused.
	raw = mustCode(200, "GET", "/v1/invoices?status=paid", token, nil)
	if !bytes.Contains(raw, []byte(inv.ID)) {
		t.Fatalf("paid invoice list missing invoice: %s", raw)
	}
	if code, _ := call("POST", "/v1/payments", token, map[string]any{
		"invoice_id": inv.ID, "amount_cents": 1, "date": "2026-01-21", "method": "bank_transfer",
	}); code == 201 {
		t.Fatal("overpayment was accepted on a paid invoice")
	}

	// Deliver webhooks; the invoice and payment actions must have queued
	// their events.
	if _, werr := srv.Acct.DeliverWebhooks(ctx, 50); werr != nil {
		t.Fatalf("deliver webhooks: %v", werr)
	}
	hookMu.Lock()
	for _, ev := range []string{"invoice.created", "invoice.payment", "invoice.paid"} {
		if hookEvents[ev] == 0 {
			t.Errorf("webhook event %q was not delivered; got %v", ev, hookEvents)
		}
	}
	if hookEvents["journal.posted"] == 0 {
		t.Errorf("webhook event journal.posted was not delivered; got %v", hookEvents)
	}
	hookMu.Unlock()

	// Trial balance ties: debits equal credits, and payroll journal exists.
	raw = mustCode(200, "GET", "/v1/reports/trial-balance?as_of=2026-01-31", token, nil)
	var tb struct {
		TotalDebit  int64 `json:"total_debit_cents"`
		TotalCredit int64 `json:"total_credit_cents"`
		Balanced    bool  `json:"balanced"`
	}
	if err := json.Unmarshal(raw, &tb); err != nil {
		t.Fatalf("trial balance parse: %v (%s)", err, raw)
	}
	if !tb.Balanced || tb.TotalDebit != tb.TotalCredit {
		t.Fatalf("trial balance does not tie: debit=%d credit=%d balanced=%v", tb.TotalDebit, tb.TotalCredit, tb.Balanced)
	}
	if tb.TotalDebit <= 0 {
		t.Fatalf("trial balance is empty: debit=%d", tb.TotalDebit)
	}
	t.Logf("trial balance ties: debit=credit=%d cents", tb.TotalDebit)

	// Ledger invariant: every journal in the tenant has equal debit and credit.
	var unbalanced int
	err = store.WithTenant(ctx, tenantID, ownerID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			select count(*) from (
			  select j.id from journals j
			  left join journal_lines l on l.journal_id = j.id and l.tenant_id = j.tenant_id
			  where j.tenant_id = $1
			  group by j.id
			  having coalesce(sum(l.debit_cents),0) <> coalesce(sum(l.credit_cents),0)
			) x`, tenantID).Scan(&unbalanced)
	})
	if err != nil {
		t.Fatalf("ledger invariant query: %v", err)
	}
	if unbalanced != 0 {
		t.Fatalf("%d unbalanced journals in tenant", unbalanced)
	}

	// Payroll snapshot: a posted run is frozen. A later salary change and a
	// February run with the new salary must not change January's payslip.
	janBody := ""
	raw = mustCode(200, "GET", "/v1/pay-runs/"+run.ID+"/payslips", token, nil)
	var janSlips []struct {
		EmployeeID string `json:"employee_id"`
		Body       string `json:"body"`
	}
	_ = json.Unmarshal(raw, &janSlips)
	for _, s := range janSlips {
		if s.EmployeeID == emp.ID {
			janBody = s.Body
		}
	}
	if janBody == "" {
		t.Fatal("January payslip body is empty")
	}
	if code, raw := call("POST", "/v1/pay-runs/"+run.ID+"/calculate", token, map[string]any{}); code != http.StatusConflict {
		t.Fatalf("recalculate posted run: got %d %s, want 409", code, raw)
	}
	const newAnnualCents int64 = 8400000 // 700,000 cents a month
	mustCode(201, "POST", "/v1/employees/terms", token, map[string]any{
		"employee_id": emp.ID, "kind": "salary", "amount_cents": newAnnualCents,
		"pay_frequency": "monthly", "effective_from": "2026-02-01",
	})
	var febRun struct {
		ID string `json:"id"`
	}
	raw = mustCode(201, "POST", "/v1/pay-runs", token, map[string]any{
		"label": "February 2026", "period_start": "2026-02-01", "period_end": "2026-02-28",
		"pay_date": "2026-02-28", "run_type": "regular",
	})
	_ = json.Unmarshal(raw, &febRun)
	raw = mustCode(200, "POST", "/v1/pay-runs/"+febRun.ID+"/calculate", token, map[string]any{})
	var febCalc payroll.RunView
	if err := json.Unmarshal(raw, &febCalc); err != nil {
		t.Fatal(err)
	}
	if len(febCalc.Lines) != 1 || febCalc.Lines[0].GrossCents != newAnnualCents/12 {
		t.Fatalf("February gross = %+v, want %d", febCalc.Lines, newAnnualCents/12)
	}
	raw = mustCode(200, "GET", "/v1/pay-runs/"+run.ID+"/payslips", token, nil)
	_ = json.Unmarshal(raw, &janSlips)
	for _, s := range janSlips {
		if s.EmployeeID == emp.ID && s.Body != janBody {
			t.Fatal("January payslip changed after a later salary change")
		}
	}
	t.Logf("snapshot: January payslip frozen at net %d; February gross %d", line.NetCents, febCalc.Lines[0].GrossCents)
}
