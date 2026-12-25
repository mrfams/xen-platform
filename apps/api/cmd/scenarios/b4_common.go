package main

import (
	"context"
	"strings"

	"flow/api/internal/hr"
)

// ---------- Batch 4 (OPS) shared helpers ----------

func opsNew(h *H, name string) (string, string, context.Context) {
	tid, uid := b3New(h, "OPS "+name)
	return tid, uid, b3Ctx(tid, uid, "admin")
}

func opsTpl(h *H, tid, uid, code, kind, hours string) hr.ShiftTemplateView {
	v, err := h.hr.UpsertShiftTemplate(b3Ctx(tid, uid, "admin"), code, "OPS "+code, kind, hours)
	if err != nil {
		panic("opsTpl: " + err.Error())
	}
	return v
}

func opsShift(h *H, tid, uid, empID, date, kind, hours string) error {
	return h.hr.AddShift(b3Ctx(tid, uid, "admin"), empID, date, kind, hours, "ops")
}

func opsShiftList(h *H, tid, uid, empID, from, to string) []hr.ShiftView {
	v, _ := h.hr.ListShifts(b3Ctx(tid, uid, "admin"), empID, from, to)
	return v
}

func opsRule(h *H, tid, uid string, daily, weekly int) error {
	return h.hr.UpsertTimeRule(b3Ctx(tid, uid, "admin"), hr.TimeRule{Code: "OPS", Name: "OPS rule", OvertimeDaily: daily, OvertimeWeekly: weekly, RoundToMinutes: 1, Active: true})
}

func opsSheet(h *H, tid, uid, empID, ps, pe string) hr.TimesheetView {
	v, err := h.hr.BuildTimesheet(b3Ctx(tid, uid, "admin"), empID, ps, pe)
	if err != nil {
		return hr.TimesheetView{RejectedReason: "ERR " + err.Error()}
	}
	return v
}

func opsPunch(h *H, tid, uid, empID, in, out string, breakMin int64) (hr.PunchView, error) {
	ctx := b3Ctx(tid, uid, "admin")
	p, err := h.hr.ClockIn(ctx, empID, in, "ops punch")
	if err != nil {
		return p, err
	}
	return h.hr.ClockOut(ctx, p.ID, out, breakMin)
}

func opsTimeEntry(h *H, tid, uid, empID, date, kind, hours, note string, status ...string) error {
	return h.hr.AddTimeEntry(b3Ctx(tid, uid, "admin"), empID, date, kind, hours, note, status...)
}

func opsLineSum(v hr.TimesheetView) (reg, ot, other, absence int) {
	for _, l := range v.Lines {
		switch l.Kind {
		case "regular":
			reg += l.HoursHundredths
		case "overtime":
			ot += l.HoursHundredths
		case "absence":
			absence++
		default:
			other += l.HoursHundredths
		}
	}
	return
}

func opsHas(m map[string]int64, k string) string {
	var s []string
	for kk := range m {
		s = append(s, kk)
	}
	return strings.Join(s, ",")
}

func opsBoolErr(err error) string { return b3ErrStr(err) }
