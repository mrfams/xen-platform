package main

import (
	"fmt"

	"flow/api/internal/hr"
)

func lifeScenariosB() []scenario {
	return []scenario{
		{"LIFE-037", "Standard annual leave request", life037},
		{"LIFE-038", "Leave request exceeds available entitlement", life038},
		{"LIFE-039", "Leave spanning two calendar years", life039},
		{"LIFE-040", "Leave request changed after approval", life040},
		{"LIFE-041", "Leave cancellation after approval", life041},
		{"LIFE-042", "Leave overlaps with a public holiday", life042},
		{"LIFE-043", "Leave overlaps with a non-working day", life043},
		{"LIFE-044", "Employee changes work schedule during approved leave", life044},
		{"LIFE-045", "Sick absence with incomplete documentation", life045},
		{"LIFE-046", "Extended absence", life046},
		{"LIFE-047", "Overlapping absence records", life047},
		{"LIFE-048", "Employee has multiple simultaneous leave categories", life048},
		{"LIFE-049", "Leave balance correction", life049},
		{"LIFE-050", "Leave carryover", life050},
		{"LIFE-051", "Leave entitlement changes during the year", life051},
		{"LIFE-052", "Shift worker requests leave", life052},
		{"LIFE-053", "Employee works across midnight", life053},
		{"LIFE-054", "Employee forgets to clock in", life054},
		{"LIFE-055", "Duplicate attendance event", life055},
		{"LIFE-056", "Attendance correction after payroll approval", life056},
		{"LIFE-057", "Employee works an unscheduled shift", life057},
		{"LIFE-058", "Employee changes shifts with another employee", life058},
	}
}

func life037(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Annual Leave")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Leave")
	h.hr.UpsertLeaveType(ctx, "pto", "Annual leave", 10000, false, 2500, 0, 500)
	h.hr.SetLeaveBalance(ctx, e.ID, "pto", 2026, 2500, 0)
	lv := b3Leave(h, tid, uid, e.ID, "pto", "2026-03-02", "2026-03-04")
	pend := h.hr.ListLeaveBalances
	_ = pend
	bs, _ := h.hr.ListLeaveBalances(ctx, e.ID, 2026)
	if len(bs) == 1 {
		r.note("Before approval: pending=%d available=%d", bs[0].PendingHundredths, bs[0].AvailableHundredths)
	}
	err := b3ApproveLeave(h, tid, uid, lv)
	bs2, _ := h.hr.ListLeaveBalances(ctx, e.ID, 2026)
	if len(bs2) == 1 {
		r.note("After approval: err=%v used=%d pending=%d available=%d (want 300/0/2200)", b3ErrStr(err), bs2[0].UsedHundredths, bs2[0].PendingHundredths, bs2[0].AvailableHundredths)
		if bs2[0].UsedHundredths != 300 || bs2[0].AvailableHundredths != 2200 {
			r.defect("Leave balance wrong after 3-day approved leave: used=%d available=%d", bs2[0].UsedHundredths, bs2[0].AvailableHundredths)
		}
	}
	aud := b3Num(h, tid, uid, `select count(*) from audit_log where tenant_id=$1 and action='leave.decide'`, tid)
	ts, tserr := h.hr.BuildTimesheet(ctx, e.ID, "2026-03-01", "2026-03-31")
	absN := 0
	for _, l := range ts.Lines {
		if l.Kind == "absence" {
			absN++
		}
	}
	r.note("leave.decide audit=%d; BuildTimesheet err=%v absence lines=%d absence_days=%d", aud, b3ErrStr(tserr), absN, ts.AbsenceDays)
	if absN != 3 {
		r.defect("Approved leave not reflected in attendance/timesheet: absence lines=%d want 3", absN)
	}
	// Invalid date range validation.
	bad, berr := h.hr.CreateLeave(ctx, e.ID, "pto", "2026-05-10", "2026-05-01")
	r.note("CreateLeave with start after end err=%v id=%s", b3ErrStr(berr), b3Short(bad, 8))
	if berr == nil && bad != "" {
		r.defect("Leave request with end date before start date is accepted without validation (no date-range check in CreateLeave)")
	}
	return r
}

func life038(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Leave Over Balance")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "OverLeave")
	h.hr.SetLeaveBalance(ctx, e.ID, "pto", 2026, 200, 0)                // 2 days
	lv := b3Leave(h, tid, uid, e.ID, "pto", "2026-04-06", "2026-04-10") // 5 days
	lerr := b3ApproveLeave(h, tid, uid, lv)
	bs, _ := h.hr.ListLeaveBalances(ctx, e.ID, 2026)
	if len(bs) == 1 {
		r.note("Balance 2 days; 5-day request approval err=%v; used=%d available=%d", b3ErrStr(lerr), bs[0].UsedHundredths, bs[0].AvailableHundredths)
		if lerr == nil && bs[0].AvailableHundredths < 0 {
			r.defect("Leave exceeding entitlement is approved and creates a negative balance: 5 days approved against 2 days available (available=%d); there is no rejection, exception approval route or reason", bs[0].AvailableHundredths)
		}
	}
	return r
}

func life039(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Leave Cross Year")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "YearEnd")
	h.hr.SetLeaveBalance(ctx, e.ID, "pto", 2026, 1000, 0)
	h.hr.SetLeaveBalance(ctx, e.ID, "pto", 2027, 1000, 0)
	lv := b3Leave(h, tid, uid, e.ID, "pto", "2026-12-30", "2027-01-03")
	err := b3ApproveLeave(h, tid, uid, lv)
	b26, _ := h.hr.ListLeaveBalances(ctx, e.ID, 2026)
	b27, _ := h.hr.ListLeaveBalances(ctx, e.ID, 2027)
	u26, u27 := int64(0), int64(0)
	if len(b26) == 1 {
		u26 = b26[0].UsedHundredths
	}
	if len(b27) == 1 {
		u27 = b27[0].UsedHundredths
	}
	r.note("Leave 2026-12-30..2027-01-03 approval err=%v: 2026 used=%d (want 200 working days), 2027 used=%d (want 100 working day; 2-3 Jan is weekend)", b3ErrStr(err), u26, u27)
	if u26 != 200 || u27 != 100 {
		r.defect("Cross-year leave allocation wrong: 2026=%d (want 200), 2027=%d (want 100)", u26, u27)
	}
	hasClose := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('leave_year_closes','leave_carryovers')`)
	r.note("leave-year close/carryover tables=%d; no service closes a leave year or applies expiry", hasClose)
	if hasClose == 0 {
		r.gap("No leave-year closing or carryover/expiry process: cross-year days split correctly by calendar arithmetic, but carryover must be set manually and expiry rules/dates are not modelled")
	}
	return r
}

func life040(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Leave Changed")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "ChangeLeave")
	h.hr.SetLeaveBalance(ctx, e.ID, "pto", 2026, 2500, 0)
	lv := b3Leave(h, tid, uid, e.ID, "pto", "2026-03-02", "2026-03-04")
	b3ApproveLeave(h, tid, uid, lv)
	// Attempt to change through any known API.
	hasUpdate := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='leave_requests' and column_name in ('updated_by','change_reason','previous_id','superseded_by')`)
	lv2 := b3Leave(h, tid, uid, e.ID, "pto", "2026-03-03", "2026-03-05")
	bs, _ := h.hr.ListLeaveBalances(ctx, e.ID, 2026)
	used := int64(0)
	if len(bs) == 1 {
		used = bs[0].UsedHundredths
	}
	r.note("Approved request %s unchanged; no update/modify API (audit columns=%d); a second request %s was created pending; used days=%d (original 3 days only)", b3Short(lv, 8), hasUpdate, b3Short(lv2, 8), used)
	if hasUpdate == 0 {
		r.gap("Approved leave cannot be changed: no change request, reapproval workflow or link to a superseding request")
	}
	return r
}

func life041(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Cancel Leave")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "CancelLeave")
	h.hr.SetLeaveBalance(ctx, e.ID, "pto", 2026, 2500, 0)
	lv := b3Leave(h, tid, uid, e.ID, "pto", "2026-03-02", "2026-03-04")
	b3ApproveLeave(h, tid, uid, lv)
	cerr := h.hr.DecideLeave(ctx, lv, false)
	bs, _ := h.hr.ListLeaveBalances(ctx, e.ID, 2026)
	used := int64(0)
	if len(bs) == 1 {
		used = bs[0].UsedHundredths
	}
	cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='leave_requests' and column_name in ('cancelled_at','cancelled_by','cancel_reason')`)
	r.note("Approved leave cancel attempt via DecideLeave(false) err=%v; used remains=%d; cancel columns=%d", b3ErrStr(cerr), used, cols)
	if cerr != nil || used != 0 || cols == 0 {
		r.gap("Approved leave cannot be cancelled: no cancellation operation, audit or balance restoration")
	}
	return r
}

func life042(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Leave Holiday")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Holiday")
	h.hr.CreateHoliday(ctx, "GM", "", "Test Public Holiday", "2026-03-03", false)
	h.hr.SetLeaveBalance(ctx, e.ID, "pto", 2026, 2500, 0)
	lv := b3Leave(h, tid, uid, e.ID, "pto", "2026-03-02", "2026-03-04")
	err := b3ApproveLeave(h, tid, uid, lv)
	bs, _ := h.hr.ListLeaveBalances(ctx, e.ID, 2026)
	used := int64(0)
	if len(bs) == 1 {
		used = bs[0].UsedHundredths
	}
	hols, _ := h.hr.ListHolidays(ctx, 2026)
	r.note("Holiday 2026-03-03 exists (holidays=%d); 3-day leave approved err=%v deducted used=%d (all 3 calendar days incl holiday; want 200 if holiday excluded)", len(hols), b3ErrStr(err), used)
	if used == 300 {
		r.defect("Public holiday inside approved leave is deducted as leave: balance used=%d for 02..04 March including the 03 March holiday; leave calculation ignores public_holidays and no leave policy option excludes holidays", used)
	}
	return r
}

func life043(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Leave Weekend")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Weekend")
	h.hr.SetLeaveBalance(ctx, e.ID, "pto", 2026, 2500, 0)
	// 2026-03-06 is Friday, 07-08 weekend, 09 Monday.
	lv := b3Leave(h, tid, uid, e.ID, "pto", "2026-03-06", "2026-03-09")
	err := b3ApproveLeave(h, tid, uid, lv)
	bs, _ := h.hr.ListLeaveBalances(ctx, e.ID, 2026)
	used := int64(0)
	if len(bs) == 1 {
		used = bs[0].UsedHundredths
	}
	hasSchedule := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employees' and column_name ilike '%schedule%'`)
	r.note("Fri-Mon leave approval err=%v used=%d hundredths (4 calendar days; want 2 working days if weekend excluded); employee schedule columns=%d", b3ErrStr(err), used, hasSchedule)
	if used == 400 {
		r.defect("Non-working days are deducted as leave: Friday-to-Monday request deducts 4 calendar days including Saturday and Sunday; leave uses a universal calendar-day count, not the employee's work schedule")
	}
	return r
}

func life044(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Schedule During Leave")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "SchedLeave")
	h.hr.SetLeaveBalance(ctx, e.ID, "pto", 2026, 2500, 0)
	lv := b3Leave(h, tid, uid, e.ID, "pto", "2026-03-02", "2026-03-06")
	b3ApproveLeave(h, tid, uid, lv)
	// Publish a rotating shift schedule in place during the leave.
	h.hr.UpsertShiftTemplate(ctx, "rot1", "Rotating A", "regular", "8")
	rot, rerr := h.hr.PublishRotation(ctx, e.ID, "rot1", "2026-02-01", "2026-04-30", 2)
	bs, _ := h.hr.ListLeaveBalances(ctx, e.ID, 2026)
	used := int64(0)
	if len(bs) == 1 {
		used = bs[0].UsedHundredths
	}
	rev := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('leave_reviews','leave_schedule_reviews')`)
	r.note("Rotation published err=%v shifts=%d; approved leave 5 days used=%d unaffected; leave review records=%d; no effective-dated employee schedule exists", b3ErrStr(rerr), rot.ShiftsAdded, used, rev)
	if rev == 0 {
		r.gap("Leave is not linked to an effective-dated work schedule: publishing or changing a rotation during approved leave neither changes leave days nor triggers any review; there is no employee work-schedule model that leave can compare against")
	}
	return r
}

func life045(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Sick No Doc")
	e := b3Emp(h, tid, uid, "Sick")
	lv := b3Leave(h, tid, uid, e.ID, "sick", "2026-04-06", "2026-04-08")
	err := b3ApproveLeave(h, tid, uid, lv)
	reqCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='leave_requests' and column_name in ('document_required','document_id','evidence','verified')`)
	tables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('leave_documents','medical_certificates','sick_notes')`)
	r.note("Sick leave 3 days approved without any document err=%v; leave_requests requirement/document columns=%d; medical document tables=%d", b3ErrStr(err), reqCols, tables)
	if reqCols == 0 && tables == 0 {
		r.gap("Sick absence has no documentation requirement or confidentiality control: leave_requests has no document/evidence field and there is no policy flag for a required medical certificate, so an undocumented absence is approved with no missing-requirement flag")
	}
	return r
}

func life046(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Extended Absence")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Extended")
	l1 := b3Leave(h, tid, uid, e.ID, "sick", "2026-01-20", "2026-02-10")
	b3ApproveLeave(h, tid, uid, l1)
	// Extend: create another approved record (no extend API).
	l2 := b3Leave(h, tid, uid, e.ID, "sick", "2026-02-11", "2026-02-20")
	b3ApproveLeave(h, tid, uid, l2)
	tsJan, _ := h.hr.BuildTimesheet(ctx, e.ID, "2026-01-01", "2026-01-31")
	tsFeb, _ := h.hr.BuildTimesheet(ctx, e.ID, "2026-02-01", "2026-02-28")
	janAbs, febAbs := map[string]bool{}, map[string]bool{}
	for _, l := range tsJan.Lines {
		if l.Kind == "absence" {
			janAbs[l.WorkDate] = true
		}
	}
	for _, l := range tsFeb.Lines {
		if l.Kind == "absence" {
			febAbs[l.WorkDate] = true
		}
	}
	rtw := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='leave_requests' and column_name in ('return_to_work','rtw_date','fit_for_work')`)
	r.note("Absence 20 Jan-10 Feb + extension 11-20 Feb (two records %s/%s): Jan absence days=%d (want 12), Feb=%d (want 20); return-to-work columns=%d", b3Short(l1, 8), b3Short(l2, 8), len(janAbs), len(febAbs), rtw)
	if len(janAbs) != 12 || len(febAbs) != 20 {
		r.defect("Extended absence days wrong across periods: Jan=%d want 12, Feb=%d want 20", len(janAbs), len(febAbs))
	}
	if rtw == 0 {
		r.gap("Absences cannot be formally extended and return-to-work is not tracked: no return-to-work status/field")
	}
	return r
}

func life047(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Overlap Absence")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Overlap")
	h.hr.SetLeaveBalance(ctx, e.ID, "pto", 2026, 2500, 0)
	l1 := b3Leave(h, tid, uid, e.ID, "pto", "2026-04-06", "2026-04-08")
	b3ApproveLeave(h, tid, uid, l1)
	l2 := b3Leave(h, tid, uid, e.ID, "sick", "2026-04-07", "2026-04-09")
	e2 := b3ApproveLeave(h, tid, uid, l2)
	pb, _ := h.hr.ListLeaveBalances(ctx, e.ID, 2026)
	used := map[string]int64{}
	for _, b := range pb {
		used[b.Kind] = b.UsedHundredths
	}
	r.note("Approved pto 6-8 Apr then sick 7-9 Apr: second approval err=%v; used pto=%d sick=%d (7-8 Apr counted in both categories)", b3ErrStr(e2), used["pto"], used["sick"])
	if e2 == nil && used["pto"] > 0 && used["sick"] > 0 {
		r.defect("Overlapping absences are accepted without conflict detection: 7-8 April is counted as both pto and sick leave, deducting two balances for the same days; there is no precedence/review workflow")
	}
	return r
}

func life048(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Multi Leave Types")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "MultiKind")
	h.hr.UpsertLeaveType(ctx, "pto", "Annual", 10000, false, 2000, 0, 0)
	h.hr.UpsertLeaveType(ctx, "unpaid", "Unpaid", 0, true, 2000, 0, 0)
	h.hr.SetLeaveBalance(ctx, e.ID, "pto", 2026, 2000, 0)
	h.hr.SetLeaveBalance(ctx, e.ID, "unpaid", 2026, 2000, 0)
	l1 := b3Leave(h, tid, uid, e.ID, "pto", "2026-04-06", "2026-04-08")
	l2 := b3Leave(h, tid, uid, e.ID, "unpaid", "2026-04-07", "2026-04-09")
	h.hr.DecideLeave(ctx, l1, true)
	e2 := h.hr.DecideLeave(ctx, l2, true)
	pb, _ := h.hr.ListLeaveBalances(ctx, e.ID, 2026)
	r.note("Configured paid pto and unpaid types; overlapping requests approved (2nd err=%v); balances: pto=%d unpaid=%d; no overlap flag", b3ErrStr(e2), balkind(pb, "pto"), balkind(pb, "unpaid"))
	if e2 == nil {
		r.defect("Two leave categories with different pay treatment can overlap without a conflict flag; each balance is deducted for 7-8 April with no explicit precedence policy")
	}
	return r
}

func balkind(bs []hr.LeaveBalanceView, kind string) int64 {
	for _, b := range bs {
		if b.Kind == kind {
			return b.UsedHundredths
		}
	}
	return 0
}

func life049(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Leave Adjustment")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Adjust")
	h.hr.SetLeaveBalance(ctx, e.ID, "pto", 2026, 2000, 0)
	err := h.hr.AdjustLeave(ctx, e.ID, "pto", 2026, 200, "correction from payroll")
	bs, _ := h.hr.ListLeaveBalances(ctx, e.ID, 2026)
	adjRows := b3Num(h, tid, uid, `select count(*) from leave_adjustments where tenant_id=$1 and employee_id=$2`, tid, e.ID)
	aud := b3Aud(h, tid, uid, "leave.adjust")
	r.note("AdjustLeave +200 err=%v: entitled=2000 adjustments=200 available=%d; adjustment rows=%d audit=%d", b3ErrStr(err), bs[0].AdjustmentsHundredths, adjRows, aud)
	if bs[0].AdjustmentsHundredths != 200 || bs[0].AvailableHundredths != 2200 {
		r.defect("Leave adjustment did not recalculate balance correctly: adjustments=%d available=%d", bs[0].AdjustmentsHundredths, bs[0].AvailableHundredths)
	}
	// Unauthorized correction by ordinary employee for another employee.
	other := h.mkUser(tid, "employee")
	uerr := h.hr.AdjustLeave(ctxAs(tid, other, "employee"), e.ID, "pto", 2026, 500, "unauthorized silent correction")
	bs2, _ := h.hr.ListLeaveBalances(ctx, e.ID, 2026)
	r.note("Ordinary employee role AdjustLeave on another employee: err=%v; available now=%d; adjustment rows=%d", b3ErrStr(uerr), bs2[0].AvailableHundredths, b3Num(h, tid, uid, `select count(*) from leave_adjustments where tenant_id=$1 and employee_id=$2`, tid, e.ID))
	if uerr == nil {
		r.defect("Unauthorised leave correction is allowed: AdjustLeave has no role/approval check, so any authenticated employee can add leave days to any employee with no approval")
	}
	return r
}

func life050(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Leave Carryover")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Carry")
	h.hr.UpsertLeaveType(ctx, "pto", "Annual", 10000, false, 2500, 0, 500)
	h.hr.SetLeaveBalance(ctx, e.ID, "pto", 2026, 2500, 0)
	// No closing operation exists; check schema and tables.
	expCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='leave_balances' and column_name in ('expiry_date','expires_on')`)
	capCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='leave_types' and column_name='carryover_cap_hundredths'`)
	closeAPI := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('leave_year_close','leave_runs')`)
	r.note("leave types carryover_cap column=%d; leave_balances expiry columns=%d; leave-year closing tables=%d; no service closes the leave year", capCols, expCols, closeAPI)
	cerr := h.hr.CloseLeaveYear(ctx, 2026)
	bs27, _ := h.hr.ListLeaveBalances(ctx, e.ID, 2027)
	carried := int64(0)
	if len(bs27) > 0 {
		carried = bs27[0].CarryoverHundredths
	}
	r.note("CloseLeaveYear err=%v; 2027 carryover=%d (cap 500)", b3ErrStr(cerr), carried)
	if cerr != nil || carried != 500 {
		r.defect("Leave carryover close wrong: err=%v carried=%d want 500", b3ErrStr(cerr), carried)
	}
	return r
}

func life051(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Entitlement Change")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "EntChange")
	h.hr.SetLeaveBalance(ctx, e.ID, "pto", 2026, 2000, 0)
	h.hr.EnsureFoundationDefaults(ctx)
	h.hr.UpsertArrangement(ctx, hr.ArrangementView{Code: "part_time", Name: "Part time", Kind: "part_time", HoursPerWeekHundredths: 2000, DaysPerWeek: 3, Active: true})
	ch, cerr := h.hr.ProposeChange(ctx, hr.ChangeInput{EmployeeID: e.ID, Kind: "arrangement", EffectiveFrom: "2026-07-01", Value: "part_time"})
	h.hr.DecideChange(ctx, ch.ID, true, "approved")
	h.hr.ApplyDueChanges(ctx, "2026-07-01")
	bs, _ := h.hr.ListLeaveBalances(ctx, e.ID, 2026)
	r.note("Arrangement changed to part_time effective 2026-07-01 (err=%v); leave entitlement remains %d available=%d; no proration or auto-adjustment occurred; only manual AdjustLeave exists", b3ErrStr(cerr), bs[0].EntitledHundredths, bs[0].AvailableHundredths)
	if b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name='leave_entitlement_ledger'`) == 0 {
		r.gap("Leave entitlement is manual only: changing working hours/eligibility mid-year does not prorate or adjust the balance (no policy effective-date link), and there is no historical entitlement ledger beyond individual adjustment rows")
	}
	return r
}

func life052(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Shift Leave")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "ShiftLeave")
	h.hr.SetLeaveBalance(ctx, e.ID, "pto", 2026, 2500, 0)
	h.hr.UpsertShiftTemplate(ctx, "rot", "Rotation 2-on", "regular", "8")
	rot, rerr := h.hr.PublishRotation(ctx, e.ID, "rot", "2026-03-01", "2026-03-31", 2)
	lv := b3Leave(h, tid, uid, e.ID, "pto", "2026-03-02", "2026-03-08")
	lerr := b3ApproveLeave(h, tid, uid, lv)
	bs, _ := h.hr.ListLeaveBalances(ctx, e.ID, 2026)
	used := int64(0)
	if len(bs) == 1 {
		used = bs[0].UsedHundredths
	}
	r.note("Rotation shifts=%d err=%v; 7-day leave across shifts approval err=%v; balance used=%d (want 300 for scheduled shifts on 3,5,7 March)", rot.ShiftsAdded, b3ErrStr(rerr), b3ErrStr(lerr), used)
	if used != 300 {
		r.defect("Leave for a shift worker is counted on plain calendar dates instead of scheduled working time: used=%d, want 300", used)
	}
	return r
}

func life053(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Across Midnight")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Midnight")
	h.hr.SetLeaveBalance(ctx, e.ID, "pto", 2026, 2500, 0)
	p, err := h.hr.ClockIn(ctx, e.ID, "2026-12-10T22:00:00Z", "night shift")
	r.note("ClockIn 22:00 err=%v", b3ErrStr(err))
	var p2 hr.PunchView
	if err == nil {
		p2, err = h.hr.ClockOut(ctx, p.ID, "2026-12-11T06:00:00Z", 30)
	}
	r.note("ClockOut next day 06:00 break 30 err=%v; one punch=%s work_minutes=%d (want 450)", b3ErrStr(err), b3Short(p2.ID, 8), p2.WorkMin)
	if err != nil || p2.WorkMin != 450 {
		r.defect("Overnight shift attendance wrong: err=%v work_minutes=%d want 450 as one unit", err, p2.WorkMin)
	}
	ts, _ := h.hr.BuildTimesheet(ctx, e.ID, "2026-12-10", "2026-12-11")
	reg := 0
	for _, l := range ts.Lines {
		if l.Kind == "regular" {
			reg += l.HoursHundredths
		}
	}
	r.note("Timesheet regular minutes/hundredths=%d; one day bucket on punch_in date", reg)
	// Partial-day absence over an overnight shift.
	absCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='leave_requests' and column_name in ('start_time','end_time','half_day','hours')`)
	r.note("Partial absence columns on leave_requests=%d", absCols)
	if absCols == 0 {
		r.gap("Partial absence within a shift cannot be allocated: leave_requests holds whole dates only with no start/end time or hours, so an absence affecting part of an overnight shift cannot be recorded")
	}
	return r
}

func life054(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Missing Clock In")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "NoClock")
	// Missing clock-in detection: any table/status for missing punches?
	missCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='clock_punches' and column_name in ('missing','exception','status')`)
	r.note("clock_punches missing/exception/status columns=%d; no process flags a missing clock-in against a schedule", missCols)
	// Correction request via time entry pending, then approval.
	errP := h.hr.AddTimeEntry(ctx, e.ID, "2026-12-10", "regular", "8", "forgot to clock in", "pending")
	ts1, _ := h.hr.BuildTimesheet(ctx, e.ID, "2026-12-10", "2026-12-10")
	// Find pending entry and approve it as manager user.
	entryID := b3Str(h, tid, uid, `select id from time_entries where tenant_id=$1 and employee_id=$2 and work_date='2026-12-10' limit 1`, []any{tid, e.ID})
	mgr := h.mkUser(tid, "manager")
	aerr := h.hr.DecideTimeEntry(ctxAs(tid, mgr, "manager"), entryID, true)
	ts2, _ := h.hr.BuildTimesheet(ctx, e.ID, "2026-12-10", "2026-12-10")
	reg1, reg2 := 0, 0
	for _, l := range ts1.Lines {
		if l.Kind == "regular" {
			reg1 += l.HoursHundredths
		}
	}
	for _, l := range ts2.Lines {
		if l.Kind == "regular" {
			reg2 += l.HoursHundredths
		}
	}
	r.note("Pending correction add err=%v; draft timesheet regular=%d; DecideTimeEntry approve err=%v; after approval timesheet regular=%d", b3ErrStr(errP), reg1, b3ErrStr(aerr), reg2)
	if reg1 != 0 || reg2 != 800 {
		r.defect("Attendance correction workflow wrong: pending entry contributed=%d before approval, %d after approval (want 0 then 800)", reg1, reg2)
	}
	if missCols == 0 {
		r.gap("Missing clock-in is not detected or flagged: there is no expected-schedule comparison or missing-punch exception record; a correction can only be entered manually as a new time entry")
	}
	return r
}

func life055(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Duplicate Punch")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "DupPunch")
	p1, err1 := h.hr.ClockIn(ctx, e.ID, "2026-12-10T08:00:00Z", "shift")
	p2, err2 := h.hr.ClockIn(ctx, e.ID, "2026-12-10T08:00:00Z", "shift retry")
	n := b3Num(h, tid, uid, `select count(*) from clock_punches where tenant_id=$1 and employee_id=$2 and punch_in='2026-12-10T08:00:00Z'`, tid, e.ID)
	r.note("Two identical ClockIn calls err=%v/%v ids=%s/%s; duplicate punch rows=%d", b3ErrStr(err1), b3ErrStr(err2), b3Short(p1.ID, 8), b3Short(p2.ID, 8), n)
	if n > 1 {
		r.defect("Duplicate attendance event is stored twice: two identical clock-in punches at the same timestamp (%d rows); there is no duplicate detection, so closing both doubles counted time", n)
	}
	// Duplicate time entries same day/kind overwrite instead of reject.
	h.hr.AddTimeEntry(ctx, e.ID, "2026-12-11", "regular", "8", "first", "approved")
	h.hr.AddTimeEntry(ctx, e.ID, "2026-12-11", "regular", "12", "duplicate", "approved")
	rows := b3Num(h, tid, uid, `select count(*) from time_entries where tenant_id=$1 and employee_id=$2 and work_date='2026-12-11' and kind='regular'`, tid, e.ID)
	hrs := b3Str(h, tid, uid, `select hours::text from time_entries where tenant_id=$1 and employee_id=$2 and work_date='2026-12-11' and kind='regular'`, []any{tid, e.ID})
	r.note("Duplicate time entry same day/kind: rows=%d hours=%s (original 8 overwritten by 12)", rows, hrs)
	if rows == 1 && hrs != "8.00" {
		r.defect("Duplicate time entry silently overwrites the original: second add for same date/kind replaced 8 hours with %s with no duplicate error or history", hrs)
	}
	return r
}

func life056(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Correction After Approval")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "PostPay")
	h.hr.UpsertTimeRule(ctx, hr.TimeRule{Code: "std", Name: "Standard", RoundToMinutes: 1, Active: true})
	h.hr.AddTimeEntry(ctx, e.ID, "2026-12-01", "regular", "8", "shift", "approved")
	ts, err := h.hr.BuildTimesheet(ctx, e.ID, "2026-12-01", "2026-12-31")
	if err != nil {
		r.defect("BuildTimesheet: %v", err)
		return r
	}
	if err := h.hr.SubmitTimesheet(ctx, ts.ID); err != nil {
		r.note("SubmitTimesheet err=%v", err)
	}
	mgr := h.mkUser(tid, "manager")
	_, aerr := h.hr.ApproveTimesheet(ctxAs(tid, mgr, "manager"), ts.ID)
	lerr := h.hr.LockTimesheet(ctx, ts.ID, "")
	r.note("Approve err=%v; Lock err=%v; timesheet status=%s", b3ErrStr(aerr), b3ErrStr(lerr), b3Str(h, tid, uid, `select status from timesheets where id=$1`, []any{ts.ID}))
	// Reopen after approval with reason.
	rerr := h.hr.ReopenTimesheet(ctx, ts.ID, "missing hours correction")
	st := b3Str(h, tid, uid, `select status from timesheets where id=$1`, []any{ts.ID})
	te := b3Num(h, tid, uid, `select count(*) from time_entries where tenant_id=$1 and employee_id=$2 and note=$3`, tid, e.ID, "ts:"+ts.ID)
	adj := b3Num(h, tid, uid, `select count(*) from pay_adjustments where tenant_id=$1`, tid)
	aud := b3Aud(h, tid, uid, "timesheet.reopen")
	r.note("Reopen err=%v status=%s; written time entries remaining=%d; pay adjustments created=%d; reopen audit=%d", b3ErrStr(rerr), st, te, adj, aud)
	if rerr == nil && te == 0 {
		r.defect("An approved/locked timesheet can be reopened and its written time entries deleted without attaching to the pay run; no adjustment record is raised, so correction has no controlled payroll adjustment path")
	}
	r.note("No pay run was linked here; LockTimesheet accepts an empty pay_run_id and ReopenTimesheet does not check pay_run_id")
	return r
}

func life057(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Unscheduled Work")
	ctx := b3Ctx(tid, uid, "admin")
	e := b3Emp(h, tid, uid, "Unsched")
	h.hr.AddShift(ctx, e.ID, "2026-12-07", "regular", "8", "scheduled")
	h.hr.AddTimeEntry(ctx, e.ID, "2026-12-08", "regular", "8", "worked unscheduled day", "approved")
	h.hr.AddTimeEntry(ctx, e.ID, "2026-12-09", "regular", "8", "not yet approved", "pending")
	ts, _ := h.hr.BuildTimesheet(ctx, e.ID, "2026-12-01", "2026-12-31")
	byDay := map[string][]string{}
	for _, l := range ts.Lines {
		byDay[l.WorkDate] = append(byDay[l.WorkDate], fmt.Sprintf("%s/%dh/%s", l.Kind, l.HoursHundredths, l.Source))
	}
	unschedFlag := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('timesheet_lines','time_entries') and column_name in ('unscheduled','exception','flagged','approved')`)
	r.note("Schedule lines: Dec 7=%v, Dec 8 actual=%v, Dec 9 pending=%v; exception/flag columns=%d", byDay["2026-12-07"], byDay["2026-12-08"], byDay["2026-12-09"], unschedFlag)
	if _, ok := byDay["2026-12-08"]; !ok {
		r.defect("Approved unscheduled work on 8 Dec missing from timesheet")
	}
	if _, ok := byDay["2026-12-09"]; ok {
		r.defect("Pending/unapproved time on 9 Dec appears in timesheet")
	}
	flagged := b3Num(h, tid, uid, `select count(*) from timesheet_lines where tenant_id=$1 and unscheduled=true and work_date='2026-12-08'`, tid)
	if flagged == 0 {
		r.gap("Unscheduled work is not flagged: timesheet_lines has no exception/unscheduled marker and there is no approval distinction for actual-vs-scheduled hours beyond the free-text source field")
	}
	return r
}

func life058(h *H) Res {
	r := Res{}
	tid, uid := b3New(h, "Shift Swap")
	ctx := b3Ctx(tid, uid, "admin")
	e1 := b3Emp(h, tid, uid, "SwapOne")
	e2 := b3Emp(h, tid, uid, "SwapTwo")
	h.hr.AddShift(ctx, e1.ID, "2027-01-15", "regular", "8", "e1 shift")
	h.hr.AddShift(ctx, e2.ID, "2027-01-15", "regular", "8", "e2 shift")
	req, err := h.hr.CreateShiftRequest(ctx, hr.ShiftRequestInput{Kind: "swap", FromEmployee: e1.ID, ToEmployee: e2.ID, WorkDate: "2027-01-15", ShiftKind: "regular", Note: "swap"})
	r.note("Swap request err=%v id=%s", b3ErrStr(err), b3Short(req, 8))
	// Requester cannot decide own request: admin created it, second manager approves.
	mgr := h.mkUser(tid, "manager")
	derr := h.hr.DecideShiftRequest(ctxAs(tid, mgr, "manager"), req, "approve", "approved swap")
	c1 := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2 and work_date='2027-01-15'`, tid, e1.ID)
	c2 := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2 and work_date='2027-01-15'`, tid, e2.ID)
	reqRow := b3Num(h, tid, uid, `select count(*) from shift_requests where tenant_id=$1 and id=$2 and status='approved' and decided_by is not null`, tid, req)
	r.note("Decide err=%v; e1 shifts on date=%d, e2=%d; approved request audit row=%d; original owners recorded only in shift_requests", b3ErrStr(derr), c1, c2, reqRow)
	if derr != nil || c1 < 1 || c2 < 1 {
		r.defect("Shift swap failed: decide err=%v e1 rows=%d e2 rows=%d", derr, c1, c2)
	}
	if b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name='shift_schedule_history'`) == 0 {
		r.gap("Shift swaps do not check coverage or rest-period constraints and keep no schedule history beyond the single request row: the old assignment is overwritten in shifts and no coverage/rest rule engine exists")
	}
	return r
}
