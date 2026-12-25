package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"flow/api/internal/hr"
	"flow/api/internal/httpx"
	"flow/api/internal/payroll"
)

// ---------- Batch 2 shared helpers ----------

func b2New(h *H, name, country, currency string) (string, string) {
	tid := h.newTenant(name, country, currency)
	uid := h.mkUser(tid, "admin")
	return tid, uid
}

func b2Ctx(tid, uid string) context.Context { return ctxAs(tid, uid, "admin") }

// b2Emp creates an employee with a monthly salary term from 2026-01-01.
func b2Emp(h *H, tid, uid, first string, monthly int64) (hr.EmployeeView, error) {
	e, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: first, LastName: "Worker"})
	if err != nil {
		return e, err
	}
	if monthly > 0 {
		if err := h.addTerm(tid, uid, e.ID, "salary", monthly, "2026-01-01", ""); err != nil {
			return e, err
		}
	}
	return e, nil
}

func b2Line(run payroll.RunView, empID string) payroll.LineView {
	for _, l := range run.Lines {
		if l.EmployeeID == empID {
			return l
		}
	}
	return payroll.LineView{}
}

func b2LinesFor(run payroll.RunView, empID string) []payroll.LineView {
	var out []payroll.LineView
	for _, l := range run.Lines {
		if l.EmployeeID == empID {
			out = append(out, l)
		}
	}
	return out
}

func b2Tax(l payroll.LineView) int64 {
	return l.FederalCents + l.StateCents + l.FICACents + l.OtherCents
}

func b2ToInt(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case float64:
		return int64(x)
	case json.Number:
		i, _ := x.Int64()
		return i
	}
	return 0
}

// b2BD reads an integer key out of a line breakdown.
func b2BD(l payroll.LineView, key string) int64 {
	if m, ok := l.Breakdown.(map[string]any); ok {
		return b2ToInt(m[key])
	}
	return 0
}

// b2BDList returns a breakdown array (e.g. component_lines, statutory_lines).
func b2BDList(l payroll.LineView, key string) []map[string]any {
	m, ok := l.Breakdown.(map[string]any)
	if !ok {
		return nil
	}
	arr, ok := m[key].([]any)
	if !ok {
		return nil
	}
	out := make([]map[string]any, 0, len(arr))
	for _, x := range arr {
		if mm, ok := x.(map[string]any); ok {
			out = append(out, mm)
		}
	}
	return out
}

func b2Struct(h *H, tid, uid, code string, comps ...string) error {
	ctx := b2Ctx(tid, uid)
	in := payroll.StructureInput{Code: code, Name: code}
	for _, c := range comps {
		in.Lines = append(in.Lines, struct {
			ComponentCode string `json:"component_code"`
			Mandatory     bool   `json:"mandatory"`
		}{ComponentCode: c, Mandatory: true})
	}
	return h.pay.CreateStructure(ctx, in)
}

func b2Target(h *H, tid, uid, code, typ, id, targetCode string) error {
	return h.pay.AssignStructureToTarget(b2Ctx(tid, uid), payroll.StructureTargetInput{
		StructureCode: code, TargetType: typ, TargetID: id, TargetCode: targetCode,
	})
}

func b2Over(h *H, tid, uid, empID, comp string, amt int64, from string) error {
	if from == "" {
		from = "2026-01-01"
	}
	return h.pay.SetOverride(b2Ctx(tid, uid), payroll.OverrideInput{
		EmployeeID: empID, ComponentCode: comp, AmountCents: amt, EffectiveFrom: from,
	})
}

// b2Input creates a payroll input and approves it (unless already approved).
func b2Input(h *H, tid, uid, empID, source, kind, code string, amt int64, ps, pe string, qty int64) (string, error) {
	ctx := b2Ctx(tid, uid)
	v, err := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{
		EmployeeID: empID, Source: source, Kind: kind, Code: code, AmountCents: amt,
		QuantityHundredths: qty, PeriodStart: ps, PeriodEnd: pe,
	})
	if err != nil {
		return "", err
	}
	if v.Status == "pending" {
		if err := h.pay.ApprovePayrollInput(ctx, v.ID); err != nil {
			return v.ID, err
		}
	}
	return v.ID, nil
}

// b2Run creates and calculates a run for a period as the admin user.
func b2Run(h *H, tid, uid, ps, pe, pd string) (payroll.RunView, error) {
	return h.calcRun(tid, uid, ps, pe, pd)
}

func b2RunForGroup(h *H, tid, uid, ps, pe, pd, groupID string) (payroll.RunView, error) {
	ctx := b2Ctx(tid, uid)
	id, err := h.pay.CreateRunForGroup(ctx, "scenario group run", ps, pe, pd, groupID)
	if err != nil {
		return payroll.RunView{}, err
	}
	return h.pay.Calculate(ctx, id)
}

// b2Post posts a pay run through the real HTTP handler; the run must be approved.
func (h *H) b2Approve(tid, uid, runID string) error {
	second := h.mkUser(tid, "manager")
	return h.pay.Approve(b2Perm(h, tid, second, "manager"), runID, "")
}

func (h *H) b2Post(tid, uid, runID string) (int, string) {
	return h.doHTTP(tid, uid, "admin", "POST", "/v1/pay-runs/"+runID+"/post", "")
}

// b2Table reports whether a table exists in the schema.
func (h *H) b2Table(tid, uid, name string) bool {
	return h.countAs(tid, uid, `select count(*) from information_schema.tables where table_schema='public' and table_name=$1`, name) > 0
}

func (h *H) b2Col(tid, uid, table, col string) bool {
	return h.countAs(tid, uid, `select count(*) from information_schema.columns where table_schema='public' and table_name=$1 and column_name=$2`, table, col) > 0
}

// b2RulesList returns rule codes active for the tenant (via SQL) for evidence.
func (h *H) b2RuleCount(tid, uid string) int64 {
	return h.countAs(tid, uid, `select count(*) from rules where tenant_id=$1`, tid)
}

func b2Code(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func b2Short(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > n {
		return s[:n]
	}
	return s
}

func b2HttpBrief(code int, body string) string {
	return fmt.Sprintf("HTTP %d %s", code, b2Short(body, 200))
}

// b2GmPaye is an independent implementation of the published Gambia 2026
// PAYE bands (GRA/SSHFC 2026 pack) used to verify the engine's tax result.
func b2GmPaye(gross int64) int64 {
	f := float64(gross)
	var v float64
	switch {
	case f <= 300000:
		v = 0
	case f <= 383300:
		v = (f - 300000) * 0.05
	case f <= 466700:
		v = 4165 + (f-383300)*0.10
	case f <= 550000:
		v = 12485 + (f-466700)*0.15
	case f <= 633300:
		v = 24935 + (f-550000)*0.20
	default:
		v = 41595 + (f-633300)*0.25
	}
	return int64(math.Floor(v + 0.5))
}

func b2GmNPF(gross int64) int64 { return int64(math.Floor(float64(gross)*0.05 + 0.5)) }

// b2NeedAdmin returns a permission-carrying context for a user/role.
func b2Perm(h *H, tid, uid, role string) context.Context {
	base := httpx.WithAuth(context.Background(), tid, uid, role, "user")
	perms, rank, err := h.app.EffectivePermissions(base, tid, uid, role)
	if err != nil {
		return base
	}
	return httpx.WithPermissions(base, perms, rank, false)
}
