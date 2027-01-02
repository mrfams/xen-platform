package main

import (
	"context"
	"fmt"
	"strings"

	"xeem/api/internal/hr"
	"xeem/api/internal/httpx"
)

// ---------- Batch 3 shared helpers ----------

func b3New(h *H, name string) (string, string) {
	tid := h.newTenant(name, "GM", "GMD")
	uid := h.mkUser(tid, "admin")
	return tid, uid
}

func b3Ctx(tid, uid, role string) context.Context {
	return ctxAs(tid, uid, role)
}

// b3Emp creates an employee with start date 2026-01-01.
func b3Emp(h *H, tid, uid, first string) hr.EmployeeView {
	ctx := ctxAs(tid, uid, "admin")
	e, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: first, LastName: "Life"})
	if err != nil {
		panic("b3Emp: " + err.Error())
	}
	_ = ctx
	return e
}

func b3Sal(h *H, tid, uid, empID string, monthly int64) {
	if err := h.addTerm(tid, uid, empID, "salary", monthly, "2026-01-01", ""); err != nil {
		panic("b3Sal: " + err.Error())
	}
}

func b3Num(h *H, tid, uid, q string, args ...any) int64 {
	return h.countAs(tid, uid, q, args...)
}

func b3Str(h *H, tid, uid, q string, args []any) string {
	var s string
	if err := h.queryRowAs(tid, uid, q, args, &s); err != nil {
		return ""
	}
	return s
}

func b3Aud(h *H, tid, uid, pattern string) int64 {
	return b3Num(h, tid, uid, `select count(*) from audit_log where tenant_id=$1 and action like $2`, tid, pattern)
}

func b3Alerts(h *H, tid, uid string) int64 {
	return b3Num(h, tid, uid, `select count(*) from ops_alerts where tenant_id=$1`, tid)
}

// b3FullOffboard completes or waives all tasks of an offboarding case.
func b3FullOffboard(h *H, tid, uid, caseID string) error {
	ctx := ctxAs(tid, uid, "admin")
	c, err := h.hr.GetOffboardingCase(ctx, caseID)
	if err != nil {
		return err
	}
	for _, t := range c.Tasks {
		if t.Status != "pending" {
			continue
		}
		if t.Required {
			if err := h.hr.CompleteOffboardTask(ctx, t.ID, "done in scenario"); err != nil {
				return err
			}
		} else {
			if err := h.hr.WaiveOffboardTask(ctx, t.ID, "not needed"); err != nil {
				return err
			}
		}
	}
	return nil
}

// b3MakeOffer creates a job/candidate/offer and approves it as a second manager.
func b3MakeOffer(h *H, tid, uid string, offer hr.OfferInput) (jobID, candID, offerID string) {
	ctx := ctxAs(tid, uid, "admin")
	jobID, err := h.hr.CreateJob(ctx, hr.JobInput{Title: "Lifecycle Role", DepartmentID: offer.DepartmentID})
	if err != nil {
		panic("CreateJob: " + err.Error())
	}
	candID, err = h.hr.CreateCandidate(ctx, hr.CandidateInput{JobID: jobID, FirstName: "Cand", LastName: "Date", Email: "cand-" + h.uniq() + "@example.test"})
	if err != nil {
		panic("CreateCandidate: " + err.Error())
	}
	offer.CandidateID = candID
	off, err := h.hr.CreateOffer(ctx, offer)
	if err != nil {
		panic("CreateOffer: " + err.Error())
	}
	if err := h.hr.DecideOffer(ctx, off.ID, "submit"); err != nil {
		panic("submit offer: " + err.Error())
	}
	second := h.mkUser(tid, "manager")
	if err := h.hr.DecideOffer(ctxAs(tid, second, "manager"), off.ID, "approve"); err != nil {
		panic("approve offer: " + err.Error())
	}
	return jobID, candID, off.ID
}

func b3Contract(h *H, tid, uid, empID, typ, ref, start, end string, activate bool) (hr.ContractView, error) {
	h.hr.EnsureFoundationDefaults(ctxAs(tid, uid, "admin"))
	return h.hr.CreateContract(ctxAs(tid, uid, "admin"), hr.ContractInput{
		EmployeeID: empID, ContractTypeCode: typ, Reference: ref,
		StartDate: start, EndDate: end, Activate: activate,
	})
}

func b3Leave(h *H, tid, uid, empID, kind, start, end string) string {
	ctx := ctxAs(tid, uid, "admin")
	id, err := h.hr.CreateLeave(ctx, empID, kind, start, end)
	if err != nil {
		return ""
	}
	return id
}

func b3ApproveLeave(h *H, tid, uid, leaveID string) error {
	return h.hr.DecideLeave(ctxAs(tid, uid, "admin"), leaveID, true)
}

func b3HTTPGet(h *H, tid, uid, role, path string) (int, string) {
	return h.doHTTP(tid, uid, role, "GET", path, "")
}

func b3Short(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > n {
		return s[:n]
	}
	return s
}

func b3ErrStr(err error) string {
	if err == nil {
		return "<nil>"
	}
	return err.Error()
}

func b3Keys(m map[string]any) string {
	if m == nil {
		return "<nil>"
	}
	return fmt.Sprintf("keys=%d employee_id=%v", len(m), m["employee_id"])
}

func requirePerm(h *H, tid, uid, role, perm string) error {
	return httpx.RequirePermission(b2Perm(h, tid, uid, role), perm)
}

var _ = fmt.Sprintf
var _ = httpx.WithAuth
