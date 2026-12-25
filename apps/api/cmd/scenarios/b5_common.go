package main

import (
	"context"
	"fmt"

	"flow/api/internal/hr"
	"flow/api/internal/payroll"
)

func payrollEmployee(first, start string) hr.CreateEmployeeInput {
	return hr.CreateEmployeeInput{FirstName: first, LastName: "Comp", StartDate: start}
}

func entityIn(code, name, country, currency string) hr.EntityInput {
	return hr.EntityInput{Code: code, Name: name, Country: country, Currency: currency}
}

func assignmentIn(empID, entityID, from string) hr.AssignmentInput {
	return hr.AssignmentInput{EmployeeID: empID, EntityID: entityID, EffectiveFrom: from}
}

// ---------- Batch 5 (COMP) shared helpers ----------

func b5New(h *H, name string) (string, string, context.Context) {
	tid, uid := b3New(h, "COMP "+name)
	_ = h.installPack(tid, uid, "gm/2026")
	return tid, uid, b3Ctx(tid, uid, "admin")
}

func b5Emp(h *H, tid, uid, first, start string) string {
	if start == "" {
		start = "2027-01-01"
	}
	e, err := h.createEmp(tid, uid, payrollEmployee(first, start))
	if err != nil {
		panic("b5Emp: " + err.Error())
	}
	return e.ID
}

func b5Sal(h *H, tid, uid, empID string, monthly int64, from string) {
	if from == "" {
		from = "2027-01-01"
	}
	if err := h.addTerm(tid, uid, empID, "salary", monthly, from, ""); err != nil {
		panic("b5Sal: " + err.Error())
	}
}

func b5Term(h *H, tid, uid, empID, kind string, amount int64, freq, from, to string) error {
	if from == "" {
		from = "2027-01-01"
	}
	return h.execAs(tid, uid, `insert into employment_terms
		(tenant_id, employee_id, kind, amount_cents, pay_frequency, effective_from, effective_to)
		values ($1,$2,$3,$4,$5,$6::date,nullif($7,'')::date)`, tid, empID, kind, amount, freq, from, to)
}

func b5Comp(h *H, tid, uid, empID, code, kind, calc string, amount, pct int64, from, to string) error {
	if from == "" {
		from = "2027-01-01"
	}
	_, err := h.pay.CreateComponent(b3Ctx(tid, uid, "admin"), payroll.ComponentCreateInput{
		EmployeeID: empID, Code: code, Kind: kind, CalcType: calc,
		AmountCents: amount, PctBPS: pct, EffectiveFrom: from, EffectiveTo: to,
	})
	return err
}

func b5Time(h *H, tid, uid, empID, date, kind, hours string) error {
	return opsTimeEntry(h, tid, uid, empID, date, kind, hours, "comp scenario")
}

func b5Run(h *H, tid, uid, ps, pe, pd string, runType ...string) (payroll.RunView, payroll.LineView, error) {
	ctx := b3Ctx(tid, uid, "admin")
	id, err := h.pay.CreateRun(ctx, "COMP run", ps, pe, pd, runType...)
	if err != nil {
		return payroll.RunView{}, payroll.LineView{}, err
	}
	rv, err := h.pay.Calculate(ctx, id)
	return rv, payroll.LineView{}, err
}

func b5CalcFor(h *H, tid, uid, empID, ps, pe, pd string, runType ...string) (payroll.RunView, payroll.LineView, error) {
	ctx := b3Ctx(tid, uid, "admin")
	id, err := h.pay.CreateRun(ctx, "COMP run", ps, pe, pd, runType...)
	if err != nil {
		return payroll.RunView{}, payroll.LineView{}, err
	}
	rv, err := h.pay.Calculate(ctx, id)
	if err != nil {
		return rv, payroll.LineView{}, err
	}
	return rv, payrollLineFor(rv.Lines, empID), nil
}

func b5Input(h *H, tid, uid, empID, source, kind, code string, amount int64, ps, pe string, autoApprove bool) (string, error) {
	ctx := b3Ctx(tid, uid, "admin")
	v, err := h.pay.CreatePayrollInput(ctx, payroll.PayrollInputInput{
		EmployeeID: empID, Source: source, Kind: kind, Code: code, AmountCents: amount,
		PeriodStart: ps, PeriodEnd: pe, Note: "COMP input", AutoApprove: autoApprove,
	})
	if err != nil {
		return "", err
	}
	if !autoApprove && source != "attendance" && source != "shifts" && source != "overtime" && source != "leave" {
		second := h.mkUser(tid, "manager")
		if err := h.pay.ApprovePayrollInput(b3Ctx(tid, second, "manager"), v.ID); err != nil {
			return v.ID, err
		}
	}
	return v.ID, nil
}

func b5BD(l payroll.LineView) string {
	return fmt.Sprintf("gross=%d net=%d pretax=%d fed=%d otherDed=%d breakdown=%v", l.GrossCents, l.NetCents, l.PretaxCents, l.FederalCents, l.OtherCents, l.Breakdown)
}

func b5RunFor(h *H, tid, uid, empID string, rv payroll.RunView) payroll.LineView {
	return payrollLineFor(rv.Lines, empID)
}

func compScenarios() []scenario {
	var all []scenario
	all = append(all, compScenariosA()...)
	all = append(all, compScenariosB()...)
	all = append(all, compScenariosC()...)
	return all
}
