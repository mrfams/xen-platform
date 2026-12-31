// Command scenarios runs the FLOW scenario catalogue against the real
// backend services and a real Postgres database. It records every
// scenario (pass, defect, gap) so the run can be repeated later.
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

// Res is one scenario result.
type Res struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Evidence []string `json:"evidence"`
	Defects  []string `json:"defects"`
	Gaps     []string `json:"gaps"`
	Fatal    string   `json:"fatal,omitempty"`
	Status   string   `json:"status"`
}

func (r *Res) note(format string, a ...any) {
	r.Evidence = append(r.Evidence, fmt.Sprintf(format, a...))
}
func (r *Res) defect(format string, a ...any) {
	r.Defects = append(r.Defects, fmt.Sprintf(format, a...))
}
func (r *Res) gap(format string, a ...any) {
	r.Gaps = append(r.Gaps, fmt.Sprintf(format, a...))
}

func (r *Res) finalise() {
	switch {
	case r.Fatal != "":
		r.Status = "HARNESS_ERROR"
	case len(r.Defects) > 0:
		r.Status = "DEFECT"
	case len(r.Gaps) > 0:
		r.Status = "GAP"
	default:
		r.Status = "PASS"
	}
}

// H holds shared services and helpers for the running scenarios.
type H struct {
	ctx    context.Context
	store  *db.Store
	hr     *hr.Service
	pay    *payroll.Service
	acct   *accounting.Service
	app    *app.Service
	meta   *meta.Service
	router http.Handler
	seq    int64
}

func newH(store *db.Store) *H {
	rs := &rules.Service{Store: store}
	metaSvc := &meta.Service{Store: store}
	appSvc := &app.Service{Store: store, Cfg: config.Config{}}
	hrSvc := &hr.Service{Store: store, Meta: metaSvc}
	paySvc := &payroll.Service{Store: store, Rules: rs}
	acctSvc := &accounting.Service{Store: store, Rules: rs}
	srv := &httpapi.Server{Store: store, App: appSvc, HR: hrSvc, Payroll: paySvc, Acct: acctSvc, Rules: rs, Meta: metaSvc}
	return &H{
		ctx:    context.Background(),
		store:  store,
		hr:     hrSvc,
		pay:    paySvc,
		acct:   acctSvc,
		app:    appSvc,
		meta:   metaSvc,
		router: srv.Routes(),
	}
}

// doHTTP calls the real HTTP handler with the given identity context.
func (h *H) doHTTP(tid, uid, role, method, path, body string) (int, string) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req = req.WithContext(ctxAs(tid, uid, role))
	rec := httptest.NewRecorder()
	h.router.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func (h *H) uniq() string {
	n := atomic.AddInt64(&h.seq, 1)
	return fmt.Sprintf("%d_%d", time.Now().UnixNano()%1_000_000_000, n)
}

// newTenant creates a fresh organization and returns its id.
func (h *H) newTenant(name, country, currency string) string {
	tid := ""
	err := h.store.WithTenant(h.ctx, "", "", func(tx pgx.Tx) error {
		return tx.QueryRow(h.ctx, `insert into tenants (name, slug, country, currency)
			values ($1,$2,$3,$4) returning id::text`,
			name, "scn-"+h.uniq(), country, currency).Scan(&tid)
	})
	if err != nil {
		panic("newTenant: " + err.Error())
	}
	return tid
}

// mkUser creates a login and a membership in the tenant.
func (h *H) mkUser(tid, role string) string {
	uid := ""
	email := fmt.Sprintf("%s-%s@scenario.test", role, h.uniq())
	err := h.store.WithTenant(h.ctx, "", "", func(tx pgx.Tx) error {
		if err := tx.QueryRow(h.ctx, `insert into users (email, name) values ($1,$2) returning id::text`,
			email, strings.Title(role)).Scan(&uid); err != nil {
			return err
		}
		_, err := tx.Exec(h.ctx, `insert into memberships (tenant_id, user_id, role) values ($1,$2,$3)`, tid, uid, role)
		return err
	})
	if err != nil {
		panic("mkUser: " + err.Error())
	}
	return uid
}

// mkUserNoTenant creates a login with no membership yet (for CreateOrganization).
func (h *H) mkUserNoTenant(prefix string) string {
	uid := ""
	email := fmt.Sprintf("%s-%s@scenario.test", prefix, h.uniq())
	err := h.store.WithUser(h.ctx, "", func(tx pgx.Tx) error {
		return tx.QueryRow(h.ctx, `insert into users (email, name) values ($1,$2) returning id::text`, email, prefix).Scan(&uid)
	})
	if err != nil {
		panic("mkUserNoTenant: " + err.Error())
	}
	return uid
}

// newOrg creates an organization through the real app service so default
// roles, permissions and the initial legal entity exist, and returns the
// tenant id plus the owner login id.
func (h *H) newOrg(name, country, currency string) (string, string) {
	uid := h.mkUserNoTenant("owner")
	ctx := httpx.WithAuth(context.Background(), "", uid, "", "user")
	org, err := h.app.CreateOrganization(ctx, app.OrgCreateInput{Name: name, Country: country, Currency: currency, Timezone: "UTC"})
	if err != nil {
		panic("newOrg: " + err.Error())
	}
	return org.ID, uid
}

// addMember adds an existing or new user as a member with a default role.
func (h *H) addMember(tid, role string) string {
	return h.mkUser(tid, role)
}

// ctxPerm mirrors the HTTP middleware: it loads effective permissions for the
// caller and attaches them so RequirePermission / RequireRole behave as in
// production. direct=true means no route-level permission was checked.
func (h *H) ctxPerm(tid, uid, role string) context.Context {
	base := httpx.WithAuth(context.Background(), tid, uid, role, "user")
	perms, rank, err := h.app.EffectivePermissions(base, tid, uid, role)
	if err != nil {
		return base
	}
	return httpx.WithPermissions(base, perms, rank, false)
}

func ctxAs(tid, uid, role string) context.Context {
	return httpx.WithAuth(context.Background(), tid, uid, role, "user")
}

func ctxAgent(tid, uid, role string) context.Context {
	return httpx.WithAuth(context.Background(), tid, uid, role, "agent")
}

func (h *H) execAs(tid, uid string, sql string, args ...any) error {
	ctx := ctxAs(tid, uid, "admin")
	return h.store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), sql, args...)
		return err
	})
}

func (h *H) queryRowAs(tid, uid string, sql string, args []any, dest ...any) error {
	ctx := ctxAs(tid, uid, "admin")
	return h.store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), sql, args...).Scan(dest...)
	})
}

func (h *H) countAs(tid, uid string, sql string, args ...any) int64 {
	var n int64
	err := h.store.WithTenant(ctxAs(tid, uid, "admin"), tid, uid, func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), sql, args...).Scan(&n)
	})
	if err != nil {
		panic("count: " + err.Error())
	}
	return n
}

// installPack installs a country tax pack for the tenant (as admin).
func (h *H) installPack(tid, uid, path string) error {
	pk, err := pack.LoadPack(path)
	if err != nil {
		return err
	}
	ctx := ctxAs(tid, uid, "admin")
	return h.store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
		return pack.InstallPack(ctx, tx, tid, pk)
	})
}

// createEmp creates an employee as admin and returns the view.
func (h *H) createEmp(tid, uid string, in hr.CreateEmployeeInput) (hr.EmployeeView, error) {
	if in.StartDate == "" {
		in.StartDate = "2026-01-01"
	}
	return h.hr.CreateEmployee(ctxAs(tid, uid, "admin"), in)
}

// addTerm adds an employment term for an employee. For salary kind, cents is
// the MONTHLY amount the scenario intends; the database stores the annual
// amount (the payroll engine treats 'salary' amount_cents as annual).
func (h *H) addTerm(tid, uid, empID, kind string, cents int64, from, to string) error {
	ctx := ctxAs(tid, uid, "admin")
	amount := cents
	if kind == "salary" {
		amount = cents * 12
	}
	return h.store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), `insert into employment_terms
			(tenant_id, employee_id, kind, amount_cents, pay_frequency, effective_from, effective_to)
			values ($1,$2,$3,$4,'monthly',$5::date,nullif($6,'')::date)`,
			tid, empID, kind, amount, from, to)
		return err
	})
}

// calcRun creates and calculates a monthly pay run for the tenant.
func (h *H) calcRun(tid, uid, ps, pe, payDate string) (payroll.RunView, error) {
	ctx := ctxAs(tid, uid, "admin")
	id, err := h.pay.CreateRun(ctx, "scenario run", ps, pe, payDate)
	if err != nil {
		return payroll.RunView{}, err
	}
	return h.pay.Calculate(ctx, id)
}

// direct SQL helpers with tenant context.
func (h *H) exec(tid, uid string, sql string, args ...any) {
	if err := h.execAs(tid, uid, sql, args...); err != nil {
		panic("exec: " + err.Error() + " :: " + sql)
	}
}

func mustNoErr(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func trunc(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

func writeResults(path string, res []Res) error {
	raw, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}
