package main

import (
	"fmt"
	"strings"

	"flow/api/internal/hr"
)

type opsCase struct {
	id, title string
	fn        func(*H) Res
}

func wrapOps(cases []opsCase) []scenario {
	out := make([]scenario, 0, len(cases))
	for _, c := range cases {
		out = append(out, scenario{c.id, c.title, c.fn})
	}
	return out
}

func opsScenarioIDs() []scenario {
	var all []scenario
	all = append(all, opsSchedules()...)
	all = append(all, opsRotations()...)
	all = append(all, opsAttendance()...)
	all = append(all, opsBreaksRest()...)
	all = append(all, opsOvertime()...)
	all = append(all, opsOnCall()...)
	all = append(all, opsRemote()...)
	all = append(all, opsExchanges()...)
	all = append(all, opsHolidays()...)
	all = append(all, opsPayrollIntegration()...)
	all = append(all, opsAgent()...)
	all = append(all, opsStress()...)
	return all
}

// ---------------- A. Work Schedule Configuration (OPS-001..015) ----------------

func opsSchedules() []scenario {
	type spec struct {
		id, title string
		kind      string
		gap       string
	}
	specs := []spec{
		{"OPS-001", "Standard fixed schedule", "fixed5", "No work-schedule/calendar model: shifts hold only date, hours and kind (no weekday pattern, start/end time, effective dates or publication). PublishRotation repeats one template every N days, so a five-day week cannot be represented (7 days are created for a 7-day range or 1 day per week for repeat=7); payroll uses shifts only when no approved time entry exists."},
		{"OPS-002", "Different working days", "days", "Working-day patterns (Sunday-Thursday, Monday-Friday, Tuesday-Saturday) cannot be configured: PublishRotation repeats every N days including weekends, and leave/attendance use calendar days with no employee schedule. No universal weekend is applied, but only because no weekend is modelled at all."},
		{"OPS-003", "Different daily working hours", "hours", "Per-employee shift hours are stored separately (8h vs 6h, totals differ and one employee's change does not affect the other), but there are no start/finish times, so daily working hours as a time window cannot be represented or compared; only a numeric hours value exists."},
		{"OPS-004", "Unequal weekly schedules", "unequal", "Individual shift rows preserve unequal daily hours and a weekly total can be summed from them, but shifts are not a schedule; overtime is evaluated only by hr_time_rules on clock punches (daily threshold), not against the schedule, and no weekly overtime rule is applied."},
		{"OPS-005", "Compressed workweek", "compressed", "A compressed arrangement can only be approximated as individual shift rows with long hours; there is no published schedule, no contracted-hours comparison, and no schedule concept that distinguishes non-working days from absences (unassigned days are simply absent from shifts)."},
		{"OPS-006", "Flexible working hours", "flex", "No flexible-window or core-hour configuration exists: shifts have no start/end times, time rules only store overtime thresholds/rounding, and attendance is not checked against core hours."},
		{"OPS-007", "Variable weekly schedule", "variable", "Four different weekly shifts can be stored on different dates, but there is no published schedule version/effective-date model: shift rows only have work_date, and re-publishing/overwriting the same date/kind leaves no previous version."},
		{"OPS-008", "Employee has no fixed schedule", "casual", "A casual worker with no shifts has no automatic absences (good), and AddTimeEntry/AddShift records actual work, but there is no availability vs approved-assignment distinction and no approved assignment flag beyond the shift/time-entry kind."},
		{"OPS-009", "Schedule changes after publication", "change", "There is no publication or version history: AddShift upserts on (employee, date, kind) and silently overwrites hours; audit logs only the new value (no before value), no notification is sent, and the previous published shift cannot be retrieved except from an older audit row if present."},
		{"OPS-010", "Schedule change without authorization", "unauth", "AddShift/UpsertShiftTemplate/PublishRotation have no role check: a viewer/read-only caller (and an agent actor) can change shifts and templates; the original shift is changed and no denial is logged."},
		{"OPS-011", "Schedule overlaps with another assignment", "overlap", "Two shifts on the same date with different kinds are both accepted (8h regular + 8h night = 16h on one day); there is no overlap/conflict check and no exception mechanism."},
		{"OPS-012", "Employee assigned to multiple locations on one day", "locations", "Shifts have no location field and there is no assignment/transition/travel model; clock punches can record a place name and coordinates separately, but shifts cannot be attributed to a location and overlapping assignments are not flagged."},
		{"OPS-013", "Schedule inherited from an organizational template", "template100", ""},
		{"OPS-014", "Schedule differs by employee group", "groups", "Shifts/templates are not linked to worker type, classification or department: there is no group schedule rule, no eligibility check, and no schedule review when classification changes."},
		{"OPS-015", "Organization has multiple operating calendars", "calendars", "Public holidays are selected by the legal entity's country (public_holidays country/region; HolidaysForEntity ignores region), but there is no per-location or business-unit working calendar and no effective-dated calendar transfer; weekday working patterns are not modelled."},
	}
	out := make([]scenario, 0, len(specs))
	for _, s := range specs {
		sp := s
		out = append(out, scenario{sp.id, sp.title, func(h *H) Res { return opsScheduleCase(h, sp.kind, sp.title, sp.gap) }})
	}
	return out
}

func opsScheduleCase(h *H, kind, title, gap string) Res {
	r := Res{}
	tid, uid, ctx := opsNew(h, title)
	emp := b3Emp(h, tid, uid, "Sched")
	opsTpl(h, tid, uid, "DAY8", "regular", "8")
	_ = ctx
	switch kind {
	case "fixed5":
		res, _ := h.hr.PublishRotation(b3Ctx(tid, uid, "admin"), emp.ID, "DAY8", "2027-03-02", "2027-03-08", 1)
		ls := opsShiftList(h, tid, uid, emp.ID, "2027-03-02", "2027-03-08")
		r.note("PublishRotation Mon-Sun repeat=1 created shifts=%d (dates %s..%s incl. weekend); no 5-day pattern possible; repeat=7 would create only 1 shift/week", res.ShiftsAdded, ls[0].WorkDate, ls[len(ls)-1].WorkDate)
	case "days":
		opsShift(h, tid, uid, emp.ID, "2027-03-01", "regular", "8") // Sunday
		opsShift(h, tid, uid, emp.ID, "2027-03-06", "regular", "8") // Friday
		ls := opsShiftList(h, tid, uid, emp.ID, "2027-03-01", "2027-03-07")
		r.note("Shifts can be stored on arbitrary dates (rows=%d on 1 Mar and 6 Mar) but there is no working-day pattern per employee; leave/payroll cannot compare attendance to a schedule", len(ls))
	case "hours":
		opsTpl(h, tid, uid, "DAY6", "regular", "6")
		e2 := b3Emp(h, tid, uid, "Sched2")
		h.hr.PublishRotation(b3Ctx(tid, uid, "admin"), emp.ID, "DAY8", "2027-03-02", "2027-03-06", 1)
		h.hr.PublishRotation(b3Ctx(tid, uid, "admin"), e2.ID, "DAY6", "2027-03-02", "2027-03-06", 1)
		l1 := opsShiftList(h, tid, uid, emp.ID, "2027-03-02", "2027-03-06")
		l2 := opsShiftList(h, tid, uid, e2.ID, "2027-03-02", "2027-03-06")
		r.note("Employee 1 shifts=%d hours=%s; employee 2 shifts=%d hours=%s (separate rows, one change does not affect the other)", len(l1), l1[0].Hours, len(l2), l2[0].Hours)
	case "unequal":
		opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "10")
		opsShift(h, tid, uid, emp.ID, "2027-03-03", "regular", "6")
		opsShift(h, tid, uid, emp.ID, "2027-03-04", "regular", "8")
		sum := b3Str(h, tid, uid, `select coalesce(sum(hours),0)::text from shifts where tenant_id=$1 and employee_id=$2`, []any{tid, emp.ID})
		opsRule(h, tid, uid, 800, 4000)
		opsShift(h, tid, uid, emp.ID, "2027-03-05", "regular", "8")
		opsShift(h, tid, uid, emp.ID, "2027-03-06", "regular", "9")
		sheet := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-06")
		reg, ot, _, _ := opsLineSum(sheet)
		r.note("Unequal daily shifts stored (10/6/8/8/9h, weekly total from rows=%s); weekly threshold 40h applied by BuildTimesheet: regular=%d overtime=%d", sum, reg, ot)
		if reg != 4000 || ot != 100 {
			r.defect("Weekly threshold not applied to unequal shifts: regular=%d overtime=%d want 4000/100", reg, ot)
		}
	case "compressed":
		for _, d := range []string{"2027-03-02", "2027-03-03", "2027-03-04", "2027-03-05"} {
			opsShift(h, tid, uid, emp.ID, d, "regular", "10")
		}
		ls := opsShiftList(h, tid, uid, emp.ID, "2027-03-02", "2027-03-08")
		r.note("Four 10h shifts stored for 2-5 Mar (%d rows); unassigned 6-8 Mar produce no absence because no schedule/calendar exists; there is no arrangement record with contracted weekly hours", len(ls))
	case "flex":
		opsRule(h, tid, uid, 0, 0)
		opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "8")
		r.note("Time rule stored only overtime thresholds/rounding; shifts have no start/finish, so start 07:00-15:00 vs 10:00-18:00 cannot be represented; core-hour checks cannot run")
	case "variable":
		for i, tpl := range []string{"W1", "W2", "W3", "W4"} {
			opsTpl(h, tid, uid, tpl, "regular", fmt.Sprint(6+i))
			res, err := h.hr.PublishRotation(b3Ctx(tid, uid, "admin"), emp.ID, tpl, fmt.Sprintf("2027-03-%02d", 2+i*7), fmt.Sprintf("2027-03-%02d", 8+i*7), 7)
			r.note("Publish %s for week %d err=%v shifts=%d", tpl, i+1, err, res.ShiftsAdded)
		}
		all := opsShiftList(h, tid, uid, emp.ID, "2027-03-01", "2027-03-31")
		verCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='shifts' and column_name in ('version','published_at','effective_from','template_id')`)
		r.note("Four weekly shifts stored on separate dates (rows=%d, hours per date vary); version/effective/publication columns on shifts=%d; there is no schedule header, only row-level dates, and re-publishing overwrites silently", len(all), verCols)
	case "casual":
		before := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2`, tid, emp.ID)
		opsShift(h, tid, uid, emp.ID, "2027-03-05", "regular", "5")
		sheet := opsSheet(h, tid, uid, emp.ID, "2027-03-01", "2027-03-10")
		r.note("Casual worker shifts before=%d, after one selected assignment=%d; timesheet absence_days=%d lines=%d (unassigned days not treated as absence; shift copied at source=shift)", before, b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2`, tid, emp.ID), sheet.AbsenceDays, len(sheet.Lines))
	case "change":
		opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "8")
		opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "10")
		ls := opsShiftList(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		aud := b3Aud(h, tid, uid, "shift.create")
		prev := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2 and hours=8`, tid, emp.ID)
		hist := b3Num(h, tid, uid, `select count(*) from shift_history where tenant_id=$1 and employee_id=$2 and old_hours=8 and new_hours=10`, tid, emp.ID)
		ver := b3Num(h, tid, uid, `select version from shifts where tenant_id=$1 and employee_id=$2 and work_date='2027-03-02'`, tid, emp.ID)
		r.note("Published shift 8h then changed to %sh: one row remains, hours=8 rows=%d; version=%d; history rows with old 8h/new 10h=%d; audit shift.create rows=%d", ls[0].Hours, prev, ver, hist, aud)
		if hist == 0 || ver < 2 {
			r.defect("Schedule change after publication leaves no previous version and no old value")
		}
	case "unauth":
		viewer := h.mkUser(tid, "viewer")
		opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "8")
		err := h.hr.AddShift(b3Ctx(tid, viewer, "viewer"), emp.ID, "2027-03-02", "regular", "4", "viewer edit")
		got := opsShiftList(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		r.note("Read-only viewer AddShift err=%v; shift hours now=%s (was 8)", opsBoolErr(err), got[0].Hours)
		if err == nil {
			r.defect("Schedule change lacks authorization: a viewer changed the shift")
		}
	case "overlap":
		opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "8")
		e2 := opsShift(h, tid, uid, emp.ID, "2027-03-02", "night", "8")
		total := b3Str(h, tid, uid, `select coalesce(sum(hours),0)::text from shifts where tenant_id=$1 and employee_id=$2 and work_date='2027-03-02'`, []any{tid, emp.ID})
		r.note("Two shifts on 2027-03-02 with kinds regular/night: second err=%v, total hours=%s", opsBoolErr(e2), total)
		if e2 == nil {
			r.defect("Overlapping shift assignments are silently accepted")
		}
	case "locations":
		stamp := hr.ClockStamp{Method: "mobile", PlaceName: "Site A"}
		p, err := h.hr.ClockInStamped(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T09:00:00+00:00", "at A", stamp)
		locCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='shifts' and column_name in ('location_id','place_name','site_id')`)
		shiftLoc := b3Str(h, tid, uid, `select coalesce(note,'') from shifts where tenant_id=$1 and employee_id=$2 limit 1`, []any{tid, emp.ID})
		r.note("ClockInStamped place=A punch=%s err=%v; shift location columns=%d; no shift exists for the day (shift note=%q); punches can carry place but shifts/assignments cannot", b3Short(p.ID, 8), opsBoolErr(err), locCols, shiftLoc)
	case "template100":
		// Scaled 100-employee template assignment via AddShift loop (no bulk endpoint).
		base := b3Emp(h, tid, uid, "Base")
		for i := 0; i < 100; i++ {
			e, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Tpl", LastName: fmt.Sprint(i)})
			if err != nil {
				r.defect("Could not create template employee %d: %v", i, err)
				break
			}
			if err := opsShift(h, tid, uid, e.ID, "2027-03-02", "regular", "8"); err != nil {
				r.defect("Template shift failed for employee %d: %v", i, err)
				break
			}
		}
		count := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and work_date='2027-03-02' and kind='regular' and hours=8`, tid)
		opsTpl(h, tid, uid, "DAY8", "regular", "10")
		afterOld := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and work_date='2027-03-02' and hours=8`, tid)
		_ = opsShift(h, tid, uid, base.ID, "2027-03-02", "regular", "9")
		exc := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2 and hours=9`, tid, base.ID)
		r.note("Loop assigned template shift to 100 employees (rows with 8h on 2027-03-02=%d); changing template hours to 10 left historical 8h rows=%d (no silent rewrite); individual exception 9h stored=%d; there is no bulk-assign API or employee-template inheritance record", count, afterOld, exc)
		if count != 100 {
			r.defect("Template assignment to 100 employees created %d rows instead of 100", count)
		}
	case "groups":
		opsTpl(h, tid, uid, "PERM", "regular", "8")
		opsTpl(h, tid, uid, "TEMP", "regular", "6")
		r.note("Templates PERM(8h) and TEMP(6h) exist only as code/name/kind/hours; there is no worker_type/classification/department binding, so applying by group is manual per employee")
	case "calendars":
		ent1, _ := h.hr.CreateEntity(b3Ctx(tid, uid, "admin"), hr.EntityInput{Code: "GM1", Name: "GM Co", Country: "GM", Currency: "GMD"})
		ent2, _ := h.hr.CreateEntity(b3Ctx(tid, uid, "admin"), hr.EntityInput{Code: "NG1", Name: "NG Co", Country: "NG", Currency: "NGN"})
		h.hr.CreateHoliday(b3Ctx(tid, uid, "admin"), "GM", "", "GM Day", "2027-03-03", false)
		h.hr.CreateHoliday(b3Ctx(tid, uid, "admin"), "NG", "", "NG Day", "2027-03-04", false)
		h1, _, _ := h.hr.HolidaysForEntity(b3Ctx(tid, uid, "admin"), ent1.ID, 2026)
		h2, _, _ := h.hr.HolidaysForEntity(b3Ctx(tid, uid, "admin"), ent2.ID, 2026)
		calTables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('work_calendars','operating_calendars','locations')`)
		r.note("GM entity holidays=%d (GM Day), NG entity holidays=%d (NG Day); work-calendar/location tables=%d; no working-day calendar and no effective-dated transfer calendar", len(h1), len(h2), calTables)
	}
	return r
}

// ---------------- B. Rotating Shifts and Continuous Operations (OPS-016..030) ----------------

func opsRotations() []scenario {
	type spec struct{ id, title, mode, gap string }
	specs := []spec{
		{"OPS-016", "Two-shift operation", "two", "No shift definition with start/end times or coverage requirement: morning/evening exist only as kind/hours rows; coverage counts can be queried from shifts but no roster/coverage calculation or shift time information exists."},
		{"OPS-017", "Three-shift operation", "three", ""},
		{"OPS-018", "Rotating weekly shifts", "rotate", "No rotation-sequence rules or rest/working-time evaluation exist: PublishRotation repeats one template every N days; different shift kinds must be added manually and no rules check sequence or rest."},
		{"OPS-019", "Rotating shift pattern crosses a month boundary", "month", ""},
		{"OPS-020", "Rotating shift pattern crosses a year boundary", "year", ""},
		{"OPS-021", "Employee changes shift group", "group", "No shift group/cycle model or effective-dated assignment: shifts are per-date rows; changing group is only adding/overwriting rows, with no group assignment history and no gap/overlap check."},
		{"OPS-022", "Employee works a night shift crossing midnight", "night", "The shift model has only a date and numeric hours; midnight-crossing shifts cannot be represented as a coherent dated assignment. Clock punches do compute elapsed time across midnight correctly, but shift-to-punch matching is not possible."},
		{"OPS-023", "Night shift crosses a payroll period boundary", "boundary", "No payroll time-allocation rule exists: payroll attributes approved time entries by work_date and clock punches by punch_in date, so an overnight punch is wholly in the start period with no configurable split."},
		{"OPS-024", "Shift begins before a public holiday and ends during it", "holidaybefore", "Shifts have no start/end times and no holiday-segment logic exists; a holiday can be stored but crossing shifts/punches cannot be split into holiday/non-holiday portions."},
		{"OPS-025", "Shift begins during a public holiday and ends afterward", "holidayafter", "No holiday-work segment classification or multiplier logic exists in HR time calculation; the whole punch is counted as regular minutes regardless of the holiday."},
		{"OPS-026", "Consecutive night shifts", "consec", "No rest-period rule or unsafe-assignment validation exists: consecutive night shifts are accepted without flags."},
		{"OPS-027", "Shift rotation interrupted by leave", "leave", "Leave does not evaluate scheduled work: approved leave adds an absence line on the same date even when a shift exists; the rotation sequence is unaffected but the two records coexist without conflict handling."},
		{"OPS-028", "Employee returns from extended absence", "return", "No return-to-work/availability process or schedule-change communication exists; shifts already published (old or new) simply remain as rows."},
		{"OPS-029", "Shift handover", "handover", "No handover field, required handover duration or overlap handling exists; time is recorded only as punches/time entries and cannot be attributed to handover."},
		{"OPS-030", "Continuous operation with multiple teams", "teams", "No coverage requirement, team/roster model, vacant-shift marking or rest-constraint evaluation exists; shifts can be added per employee/date only."},
	}
	out := make([]scenario, 0, len(specs))
	for _, s := range specs {
		sp := s
		out = append(out, scenario{sp.id, sp.title, func(h *H) Res { return opsRotationCase(h, sp.mode, sp.title, sp.gap) }})
	}
	return out
}

func opsRotationCase(h *H, mode, title, gap string) Res {
	r := Res{}
	tid, uid, ctx := opsNew(h, title)
	emp := b3Emp(h, tid, uid, "Rot")
	e2 := b3Emp(h, tid, uid, "Rot2")
	_ = ctx
	opsTpl(h, tid, uid, "MORN", "morning", "8")
	opsTpl(h, tid, uid, "EVE", "evening", "8")
	opsTpl(h, tid, uid, "NIGHT", "night", "8")
	switch mode {
	case "two":
		h.hr.PublishRotation(b3Ctx(tid, uid, "admin"), emp.ID, "MORN", "2027-03-02", "2027-03-08", 1)
		h.hr.PublishRotation(b3Ctx(tid, uid, "admin"), e2.ID, "EVE", "2027-03-02", "2027-03-08", 1)
		m := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2 and kind='morning'`, tid, emp.ID)
		e := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2 and kind='evening'`, tid, e2.ID)
		r.note("Morning shifts=%d for employee 1; evening shifts=%d for employee 2; distinguishable by kind; coverage countable from shifts; no start/end time or coverage model", m, e)
	case "three":
		for _, k := range []string{"morning", "evening", "night"} {
			_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", k, "8")
		}
		n := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2 and work_date='2027-03-02'`, tid, emp.ID)
		r.note("Three kinds added for the same employee/date: rows=%d", n)
		if n > 1 {
			r.defect("No conflicting-assignment prevention for three-shift roster: rows=%d", n)
		}
	case "rotate":
		weeks := []struct{ tpl, kind string }{{"MORN", "morning"}, {"EVE", "evening"}, {"NIGHT", "night"}, {"MORN", "morning"}}
		for i, w := range weeks {
			res, _ := h.hr.PublishRotation(b3Ctx(tid, uid, "admin"), emp.ID, w.tpl, fmt.Sprintf("2027-03-%02d", 2+i*7), fmt.Sprintf("2027-03-%02d", 2+i*7), 7)
			r.note("Week %d %s shifts=%d", i+1, w.kind, res.ShiftsAdded)
		}
		n := len(opsShiftList(h, tid, uid, emp.ID, "2027-03-01", "2027-03-31"))
		r.note("Four-week sequence stored as %d dated shifts; no sequence rule/rest check exists", n)
	case "month":
		res, err := h.hr.PublishRotation(b3Ctx(tid, uid, "admin"), emp.ID, "MORN", "2027-03-25", "2027-04-10", 7)
		ls := opsShiftList(h, tid, uid, emp.ID, "2027-03-01", "2027-04-30")
		r.note("Rotation 2027-03-25..2027-04-10 repeat=7 err=%v shifts=%d: %s (spans Mar/Apr, no loss/dup at boundary; date-based rows only)", opsBoolErr(err), res.ShiftsAdded, opsShiftDates(ls))
		if len(ls) != 3 {
			r.defect("Month-boundary rotation created %d shifts, expected 3 (Mar 25, Apr 1, Apr 8)", len(ls))
		}
	case "year":
		res, err := h.hr.PublishRotation(b3Ctx(tid, uid, "admin"), emp.ID, "MORN", "2027-12-28", "2028-01-11", 7)
		ls := opsShiftList(h, tid, uid, emp.ID, "2027-12-01", "2028-01-31")
		r.note("Rotation 2027-12-28..2028-01-11 repeat=7 err=%v shifts=%d: %s; holiday lists query per year; historical shifts stay as rows", opsBoolErr(err), res.ShiftsAdded, opsShiftDates(ls))
		if len(ls) != 3 {
			r.defect("Year-boundary rotation created %d shifts, expected 3 (Dec 28, Jan 4, Jan 11)", len(ls))
		}
	case "group":
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "morning", "8")
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-03", "morning", "8")
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-03", "night", "8") // overlaps same date different kind
		ls := opsShiftList(h, tid, uid, emp.ID, "2027-03-01", "2027-03-05")
		grpTables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('shift_groups','rotation_groups','shift_assignments')`)
		r.note("After manual shift-group change: %d shift rows (%s); group/assignment tables=%d", len(ls), opsShiftDates(ls), grpTables)
	case "night":
		p, err := opsPunch(h, tid, uid, emp.ID, "2027-03-02T22:00:00+00:00", "2027-03-03T06:00:00+00:00", 0)
		shCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='shifts' and column_name in ('start_time','end_time','starts_at','ends_at')`)
		r.note("Punch 22:00->06:00 across midnight work_minutes=%d err=%v; shift start/end columns=%d so a midnight-crossing shift cannot be represented; punch is attributed to punch_in date", p.WorkMin, opsBoolErr(err), shCols)
	case "boundary":
		p, err := opsPunch(h, tid, uid, emp.ID, "2027-01-31T22:00:00+00:00", "2027-02-01T06:00:00+00:00", 0)
		jan := opsSheet(h, tid, uid, emp.ID, "2027-01-01", "2027-01-31")
		feb := opsSheet(h, tid, uid, emp.ID, "2027-02-01", "2027-02-28")
		r.note("Overnight punch Jan31 22:00 -> Feb1 06:00 work_minutes=%d err=%v; Jan timesheet worked_minutes=%d lines=%d, Feb worked_minutes=%d lines=%d (all in start period; no allocation rule)", p.WorkMin, opsBoolErr(err), jan.WorkedMinutes, len(jan.Lines), feb.WorkedMinutes, len(feb.Lines))
	case "holidaybefore", "holidayafter":
		h.hr.CreateHoliday(b3Ctx(tid, uid, "admin"), "GM", "", "Holiday", "2027-03-03", false)
		in, out := "2027-03-02T22:00:00+00:00", "2027-03-03T06:00:00+00:00"
		if mode == "holidayafter" {
			in, out = "2027-03-03T22:00:00+00:00", "2027-03-04T06:00:00+00:00"
		}
		p, err := opsPunch(h, tid, uid, emp.ID, in, out, 0)
		sheet := opsSheet(h, tid, uid, emp.ID, "2027-03-01", "2027-03-05")
		reg, ot, other, _ := opsLineSum(sheet)
		holCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='timesheet_lines' and column_name in ('holiday','segment_start','segment_end')`)
		r.note("Punch %s -> %s across holiday 2027-03-03 work_minutes=%d err=%v; timesheet regular=%d overtime=%d other=%d; holiday segment columns=%d", in, out, p.WorkMin, opsBoolErr(err), reg, ot, other, holCols)
	case "consec":
		for i := 0; i < 4; i++ {
			_ = opsShift(h, tid, uid, emp.ID, fmt.Sprintf("2027-03-%02d", 2+i), "night", "8")
		}
		restTables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('rest_rules','working_time_rules','shift_constraints')`)
		r.note("4 consecutive night shifts stored (rows=%d); no rest rule/constraint table=%d and no validator flags unsafe consecutive assignments", b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2 and kind='night'`, tid, emp.ID), restTables)
	case "leave":
		h.hr.PublishRotation(b3Ctx(tid, uid, "admin"), emp.ID, "MORN", "2027-03-02", "2027-03-08", 1)
		lv := b3Leave(h, tid, uid, emp.ID, "annual", "2027-03-04", "2027-03-05")
		_ = b3ApproveLeave(h, tid, uid, lv)
		sheet := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-08")
		reg, _, _, abs := opsLineSum(sheet)
		sameDay := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2 and work_date in ('2027-03-04','2027-03-05')`, tid, emp.ID)
		ls := opsShiftList(h, tid, uid, emp.ID, "2027-03-02", "2027-03-08")
		r.note("Rotation 7 shifts; approved leave 4-5 Mar; shifts on those dates still=%d; timesheet regular=%d hundredths, absence_days=%d (absence line added on same dates as shifts); remaining shifts=%d (rotation resumes, not shifted)", sameDay, reg, abs, len(ls))
	case "return":
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "morning", "8")
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-20", "night", "8")
		ls := opsShiftList(h, tid, uid, emp.ID, "2027-03-01", "2027-03-31")
		rtw := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employees' and column_name in ('return_to_work_date','availability_status')`)
		r.note("Old morning shift (2 Mar) and new night shift (20 Mar) stored as rows (%d); no return-to-work field/columns=%d; no notice/communication mechanism", len(ls), rtw)
	case "handover":
		h.hr.UpsertTimeRule(b3Ctx(tid, uid, "admin"), hr.TimeRule{Code: "OPS", Name: "rule", RoundToMinutes: 15, Active: true})
		r.note("TimeRule supports only overtime thresholds/rounding; shift_templates and shifts have no handover field/duration; handover requirements cannot be represented or counted separately")
	case "teams":
		teams := []string{"TeamA", "TeamB", "TeamC"}
		for ti, t := range teams {
			e := b3Emp(h, tid, uid, t)
			for d := 2; d <= 15; d++ {
				kind := "morning"
				if (d+ti)%2 == 0 {
					kind = "night"
				}
				_ = opsShift(h, tid, uid, e.ID, fmt.Sprintf("2027-03-%02d", d), kind, "8")
			}
		}
		cov := b3Num(h, tid, uid, `select count(distinct work_date) from shifts where tenant_id=$1 and note='ops'`, tid)
		req := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('shifts','shift_templates') and column_name in ('required_headcount','required_staff','vacant')`)
		r.note("Three teams given multi-week shifts covering %d distinct dates; required-headcount/vacant columns=%d; there is no coverage requirement model, vacancy marker or rest-constraint evaluation", cov, req)
	}
	return r
}

func opsShiftDates(ls []hr.ShiftView) string {
	if len(ls) == 0 {
		return "none"
	}
	s := ls[0].WorkDate + "(" + ls[0].Kind + ")"
	for i := 1; i < len(ls) && i < 6; i++ {
		s += "," + ls[i].WorkDate + "(" + ls[i].Kind + ")"
	}
	if len(ls) > 6 {
		s += ",..."
	}
	return s
}

// ---------------- C. Attendance Capture (OPS-031..045) ----------------

func opsAttendance() []scenario {
	type spec struct{ id, title, mode, gap string }
	specs := []spec{
		{"OPS-031", "Standard clock-in and clock-out", "std", ""},
		{"OPS-032", "Employee clocks in early", "early", "There is no scheduled start/finish time to compare with: shifts have only hours, so 'early' attendance cannot be detected or evaluated against configured payable-time rules."},
		{"OPS-033", "Employee clocks out late", "late", "No review/exception flag is produced for extra time; with no time rule threshold (default) 9.5h is counted as regular and no additional-compensation review is flagged."},
		{"OPS-034", "Employee clocks in twice", "doublein", ""},
		{"OPS-035", "Employee clocks out without clocking in", "outonly", "ClockOut requires an existing punch ID, so an orphan clock-out cannot be submitted and no incomplete-attendance exception record exists; corrections can be made only by entering a time entry."},
		{"OPS-036", "Missing clock-out", "missingout", "An open punch is listed with empty punch_out/work_minutes=0 (duration not fabricated, good), but nothing identifies or flags it as incomplete and there is no correction-request workflow beyond manually closing or adding a time entry."},
		{"OPS-037", "Attendance event submitted offline", "offline", "No offline/sync model exists: punch rows have method/place/created_at but no device event ID, sync time, or offline flag; duplicates are accepted."},
		{"OPS-038", "Attendance device sends duplicate events", "dupdevice", ""},
		{"OPS-039", "Device clock is incorrect", "badclock", "Event time (punch_in) and server receipt time (created_at) are both stored, but there is no discrepancy check/flag and no verification status; an unreliable timestamp is accepted as actual work time."},
		{"OPS-040", "Attendance arrives out of order", "outoforder", ""},
		{"OPS-041", "Attendance from different devices", "devices", "ClockInStamped/ClockOutStamped preserve method and place per punch (location evidence kept), but there is no device identifier model, no conflict detection across sources and no source-rule precedence."},
		{"OPS-042", "Unauthorized attendance correction", "unauth", ""},
		{"OPS-043", "Manager approves an attendance correction", "approve", ""},
		{"OPS-044", "Attendance correction after a completed payroll period", "closed", ""},
		{"OPS-045", "Employee uses multiple attendance methods", "methods", "Time entries and punches preserve source (time_entry/punch) and status, but there is no verification-status field, no source-precedence rule and no conflict detection when both exist on the same date."},
	}
	out := make([]scenario, 0, len(specs))
	for _, s := range specs {
		sp := s
		out = append(out, scenario{sp.id, sp.title, func(h *H) Res { return opsAttendanceCase(h, sp.mode, sp.title, sp.gap) }})
	}
	return out
}

func opsAttendanceCase(h *H, mode, title, gap string) Res {
	r := Res{}
	tid, uid, ctx := opsNew(h, title)
	emp := b3Emp(h, tid, uid, "Att")
	_ = ctx
	switch mode {
	case "std":
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "8")
		p, err := opsPunch(h, tid, uid, emp.ID, "2027-03-02T09:00:00+00:00", "2027-03-02T17:00:00+00:00", 30)
		sheet := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		src := ""
		if len(sheet.Lines) > 0 {
			src = sheet.Lines[0].Source + "/" + sheet.Lines[0].Kind
		}
		r.note("Punch linked employee=%v id=%s work_minutes=%d err=%v; timesheet picks source=%s (actual vs planned shift 8h remain distinguishable: punch 7.5h vs shift 8h)", p.EmployeeID == emp.ID, b3Short(p.ID, 8), p.WorkMin, opsBoolErr(err), src)
	case "early":
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "8")
		p, err := opsPunch(h, tid, uid, emp.ID, "2027-03-02T08:00:00+00:00", "2027-03-02T17:00:00+00:00", 0)
		sheet := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		reg, ot, _, _ := opsLineSum(sheet)
		r.note("Scheduled hours=8 (no start time); early punch 08:00 preserved in punch_in=%s; work_minutes=%d err=%v; timesheet regular=%d overtime=%d (early time not marked overtime, but cannot be compared to a scheduled start)", p.PunchIn, p.WorkMin, opsBoolErr(err), reg, ot)
	case "late":
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "8")
		p, err := opsPunch(h, tid, uid, emp.ID, "2027-03-02T09:00:00+00:00", "2027-03-02T19:00:00+00:00", 30)
		sheet := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		reg, ot, _, _ := opsLineSum(sheet)
		flagCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='clock_punches' and column_name in ('review_flag','exception','requires_approval')`)
		r.note("Late clock-out preserved punch_out=%s work_minutes=%d err=%v; timesheet regular=%d overtime=%d; review/exception columns=%d; no review flag created", p.PunchOut, p.WorkMin, opsBoolErr(err), reg, ot, flagCols)
	case "doublein":
		p1, e1 := h.hr.ClockIn(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T09:00:00+00:00", "first")
		p2, e2 := h.hr.ClockIn(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T09:05:00+00:00", "second")
		open := b3Num(h, tid, uid, `select count(*) from clock_punches where tenant_id=$1 and employee_id=$2 and punch_out is null`, tid, emp.ID)
		r.note("Two clock-ins at 09:00 and 09:05 err=%v/%v; open punches=%d", opsBoolErr(e1), opsBoolErr(e2), open)
		if e2 == nil || open > 1 {
			r.defect("Duplicate/conflicting clock-in is not detected: open punches=%d", open)
		}
		_ = p1
		_ = p2
	case "outonly":
		// No API for a clock-out without a punch ID; correction via pending time entry.
		errOut := "no orphan clock-out API: ClockOut requires an existing punch id"
		te := opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "regular", "8", "manager correction", "pending")
		pending := b3Num(h, tid, uid, `select count(*) from time_entries where tenant_id=$1 and employee_id=$2 and status='pending'`, tid, emp.ID)
		incomplete := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='clock_punches' and column_name in ('incomplete','exception','missing_out')`)
		r.note("%s; correction time entry pending err=%v rows=%d; incomplete-attendance flag columns=%d", errOut, opsBoolErr(te), pending, incomplete)
	case "missingout":
		p, err := h.hr.ClockIn(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T09:00:00+00:00", "forgot out")
		ls, _ := h.hr.ListPunches(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02", "2027-03-02")
		flag := b3Num(h, tid, uid, `select count(*) from clock_punches where tenant_id=$1 and employee_id=$2 and punch_out is null and (note ilike '%missing%' or note ilike '%incomplete%')`, tid, emp.ID)
		sheet := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		r.note("Open punch %s err=%v; ListPunches rows=%d punch_out=%q work_minutes=%d; timesheet worked_minutes=%d lines=%d; flagged incomplete punches=%d", b3Short(p.ID, 8), opsBoolErr(err), len(ls), ls[0].PunchOut, ls[0].WorkMin, sheet.WorkedMinutes, len(sheet.Lines), flag)
	case "offline", "dupdevice":
		st := hr.ClockStamp{Method: "biometric", PlaceName: "Gate 1"}
		p1, e1 := h.hr.ClockInStamped(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T09:00:00+00:00", "offline", st)
		p2, e2 := h.hr.ClockInStamped(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T09:00:00+00:00", "offline sync retry", st)
		rows := b3Num(h, tid, uid, `select count(*) from clock_punches where tenant_id=$1 and employee_id=$2 and punch_in='2027-03-02T09:00:00+00:00'::timestamptz`, tid, emp.ID)
		syncCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='clock_punches' and column_name in ('device_event_id','synced_at','offline','source_event_id')`)
		r.note("Same device event submitted twice err=%v/%v ids=%s/%s; duplicate punch rows at same timestamp=%d; device-event/sync/offline columns=%d", opsBoolErr(e1), opsBoolErr(e2), b3Short(p1.ID, 8), b3Short(p2.ID, 8), rows, syncCols)
		if mode == "dupdevice" {
			if rows > 1 {
				r.defect("Attendance device duplicate events are not idempotent: %d identical punches", rows)
			}
		} else {
			}
	case "badclock":
		p, err := h.hr.ClockInStamped(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T03:00:00+00:00", "device clock wrong", hr.ClockStamp{Method: "device", PlaceName: "Gate 1"})
		created := b3Str(h, tid, uid, `select created_at::text from clock_punches where id=$1`, []any{p.ID})
		flag := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='clock_punches' and column_name in ('clock_skew','time_discrepancy','verified','trusted')`)
		r.note("Submitted event timestamp=%s (wrong device clock) err=%v; server receipt created_at=%s (distinguishable); discrepancy/trust columns=%d", p.PunchIn, opsBoolErr(err), created, flag)
	case "outoforder":
		p, _ := h.hr.ClockIn(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T10:00:00+00:00", "in")
		out, err := h.hr.ClockOut(b3Ctx(tid, uid, "admin"), p.ID, "2027-03-02T09:00:00+00:00", 0)
		rows, _ := h.hr.ListPunches(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02", "2027-03-02")
		if err != nil {
			r.note("Clock-out 09:00 before clock-in 10:00 rejected err=%v; stored punch_out=%q work_minutes=%d (no negative/fabricated time)", opsBoolErr(err), rows[0].PunchOut, rows[0].WorkMin)
		} else {
			r.note("Clock-out 09:00 before clock-in 10:00 accepted: punch_out=%s work_minutes=%d", out.PunchOut, out.WorkMin)
			r.defect("Out-of-order punch accepted: clock-out before clock-in yields work_minutes=%d without an incomplete flag", out.WorkMin)
		}
	case "devices":
		inSt := hr.ClockStamp{Method: "device", PlaceName: "Head Office"}
		outSt := hr.ClockStamp{Method: "device", PlaceName: "Branch B"}
		p, e1 := h.hr.ClockInStamped(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T09:00:00+00:00", "in", inSt)
		_, e2 := h.hr.ClockOutStamped(b3Ctx(tid, uid, "admin"), p.ID, "2027-03-02T17:00:00+00:00", 30, outSt)
		vals := b3Str(h, tid, uid, `select coalesce(method,'')||'|'||coalesce(place_name,'')||'|'||coalesce(out_place_name,'') from clock_punches where id=$1`, []any{p.ID})
		devCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='clock_punches' and column_name in ('device_id','in_device_id','out_device_id')`)
		r.note("Stamped in/out err=%v/%v; source/location fields=%q; device identifier columns=%d; no conflict detection across sources", opsBoolErr(e1), opsBoolErr(e2), vals, devCols)
	case "unauth":
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "8")
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "regular", "8", "original")
		viewer := h.mkUser(tid, "viewer")
		err := h.hr.AddTimeEntry(b3Ctx(tid, viewer, "viewer"), emp.ID, "2027-03-02", "regular", "4", "viewer correction")
		hrs := b3Str(h, tid, uid, `select hours::text from time_entries where tenant_id=$1 and employee_id=$2 and work_date='2027-03-02' and kind='regular'`, []any{tid, emp.ID})
		r.note("Read-only viewer AddTimeEntry err=%v; hours now=%s (was 8)", opsBoolErr(err), hrs)
		if err == nil {
			r.defect("Attendance correction has no authorization: hours now=%s", hrs)
		}
	case "approve":
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "regular", "8", "original")
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "regular", "7", "corrected to 7h after missing punch", "pending")
		entry := b3Str(h, tid, uid, `select id::text from time_entries where tenant_id=$1 and employee_id=$2 and work_date='2027-03-02' and kind='regular'`, []any{tid, emp.ID})
		second := h.mkUser(tid, "manager")
		err := h.hr.DecideTimeEntry(b3Ctx(tid, second, "manager"), entry, true)
		status := b3Str(h, tid, uid, `select status||'/'||coalesce(approved_by::text,'')||'/'||coalesce(note,'') from time_entries where id=$1`, []any{entry})
		histRows := b3Num(h, tid, uid, `select count(*) from time_entry_history where tenant_id=$1 and old_hours=8 and new_hours=7`, tid)
		r.note("Correction 8h to 7h pending then manager approved err=%v; row status/approver/note=%s; history rows=%d", opsBoolErr(err), status, histRows)
		if histRows == 0 {
			r.defect("Attendance correction does not retain the original value")
		}
	case "closed":
		h.installPack(tid, uid, "gm/2026")
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "regular", "8", "approved")
		sheet := opsSheet(h, tid, uid, emp.ID, "2027-03-01", "2027-03-31")
		_ = h.hr.SubmitTimesheet(b3Ctx(tid, uid, "admin"), sheet.ID)
		second := h.mkUser(tid, "manager")
		_, aerr := h.hr.ApproveTimesheet(b3Ctx(tid, second, "manager"), sheet.ID)
		lerr := h.hr.LockTimesheet(b3Ctx(tid, uid, "admin"), sheet.ID, "")
		// Correction after lock: new time entry overwrites the source; timesheet stays locked until reopen.
		cerr := opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "regular", "6", "after payroll correction")
		status := b3Str(h, tid, uid, `select status from timesheets where id=$1`, []any{sheet.ID})
		rerr := h.hr.ReopenTimesheet(b3Ctx(tid, uid, "admin"), sheet.ID, "post-payroll correction")
		after := b3Str(h, tid, uid, `select status from timesheets where id=$1`, []any{sheet.ID})
		adj := b3Num(h, tid, uid, `select count(*) from pay_adjustments where tenant_id=$1`, tid)
		r.note("Approve err=%v; lock with empty pay_run err=%v; correction 8h->6h after lock err=%v; timesheet stays %s; reopen err=%v -> %s; pay adjustments created=%d", opsBoolErr(aerr), opsBoolErr(lerr), opsBoolErr(cerr), status, opsBoolErr(rerr), after, adj)
		if cerr == nil || status != "locked" {
			r.defect("Correction after a locked period is uncontrolled: correction err=%v status=%s", cerr, status)
		} else {
			}
	case "methods":
		st := hr.ClockStamp{Method: "device", PlaceName: "Gate 1"}
		_, _ = h.hr.ClockInStamped(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T09:00:00+00:00", "device in", st)
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "regular", "8", "manager-entered")
		sheet := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		srcs := ""
		for _, l := range sheet.Lines {
			srcs += fmt.Sprintf("%s/%s(%d) ", l.Kind, l.Source, l.HoursHundredths)
		}
		conf := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='timesheet_lines' and column_name in ('verified','verification_status','conflict')`)
		r.note("Device punch open + manager time entry 8h both exist; timesheet lines: %s (time entry wins precedence, punch ignored that day); verification/conflict columns=%d", srcs, conf)
	}
	return r
}

// ---------------- D. Breaks, Rest Periods (OPS-046..060) ----------------

func opsBreaksRest() []scenario {
	type spec struct{ id, title, mode, gap string }
	specs := []spec{
		{"OPS-046", "Fixed unpaid break", "fixed", ""},
		{"OPS-047", "Paid break", "paid", "No paid/unpaid break type exists: ClockOut always subtracts break_minutes from worked time, so a paid break cannot be represented."},
		{"OPS-048", "Multiple breaks in one shift", "multiple", "Only one total break_minutes per punch exists; there are no individual break events or break rules, so multiple breaks cannot be recorded separately."},
		{"OPS-049", "Employee skips a scheduled break", "skip", "No required-break rule or missing-break detection exists; skipping break is stored as break_minutes=0 with no exception flag."},
		{"OPS-050", "Employee takes a longer break", "longer", "No scheduled break duration exists to compare with actual break_minutes; the actual deduction is applied but the exception is not visible as a comparison."},
		{"OPS-051", "Employee takes a shorter break", "shorter", "No minimum-break rule exists; a short break is accepted with no discrepancy/review flag."},
		{"OPS-052", "Break crosses midnight", "midnight", "Break duration is a single minutes value; date allocation of the break is not tracked (the whole punch is attributed to punch_in date), so a break crossing midnight cannot be split by date."},
		{"OPS-053", "Split shift", "split", "Two separate punches in one day are stored, and the gap is not paid (good), but there is no split-shift rule, schedule or split-shift premium evaluation."},
		{"OPS-054", "Minimum rest between shifts", "rest", "No shift start/end times, no rest-period policy and no pre-publication conflict check exist."},
		{"OPS-055", "Rest period crosses a time-zone boundary", "tz", "No timezone is stored on shifts/employees and there is no rest-period calculation; punch elapsed time uses timestamp instants (offset-aware), but shift intervals cannot be compared."},
		{"OPS-056", "Weekly rest requirement", "weekly", "No weekly-rest policy or reference-period configuration exists."},
		{"OPS-057", "Schedule contains an unusually long shift", "long", "Shifts have no start/end times and no maximum-length check: AddShift/PublishRotation accept any hours value with no flag or exception."},
		{"OPS-058", "Schedule violates maximum working hours", "maxhours", "No working-time rule set exists beyond daily overtime thresholds on punches; no jurisdiction limit, rule version or violation report."},
		{"OPS-059", "Working-time rule changes", "rulechange", ""},
		{"OPS-060", "Employee has multiple overlapping work arrangements", "multi", "There is no schedule/assignment overlap evaluation and no multiple-employment model; shifts/templates are per employee rows with no combined working-time check."},
	}
	out := make([]scenario, 0, len(specs))
	for _, s := range specs {
		sp := s
		out = append(out, scenario{sp.id, sp.title, func(h *H) Res { return opsBreakCase(h, sp.mode, sp.title, sp.gap) }})
	}
	return out
}

func opsBreakCase(h *H, mode, title, gap string) Res {
	r := Res{}
	tid, uid, ctx := opsNew(h, title)
	emp := b3Emp(h, tid, uid, "Brk")
	_ = ctx
	switch mode {
	case "fixed":
		p, err := opsPunch(h, tid, uid, emp.ID, "2027-03-02T09:00:00+00:00", "2027-03-02T17:00:00+00:00", 30)
		r.note("09:00-17:00 with unpaid break 30 min: work_minutes=%d (expected 450), err=%v; single break value applied once", p.WorkMin, opsBoolErr(err))
		if p.WorkMin != 450 {
			r.defect("Fixed unpaid break wrong: work_minutes=%d want 450", p.WorkMin)
		}
	case "paid":
		p, _ := opsPunch(h, tid, uid, emp.ID, "2027-03-02T09:00:00+00:00", "2027-03-02T17:00:00+00:00", 30)
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='clock_punches' and column_name in ('break_paid','paid_break_minutes','break_type')`)
		r.note("Break 30 recorded; work_minutes=%d (break always deducted); break paid/type columns=%d; no paid-break configuration", p.WorkMin, cols)
	case "multiple":
		p, _ := opsPunch(h, tid, uid, emp.ID, "2027-03-02T09:00:00+00:00", "2027-03-02T17:00:00+00:00", 45)
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('break_events','punch_breaks')`)
		r.note("Total break 45 minutes stored in one break_minutes value; work_minutes=%d; break-event tables=%d", p.WorkMin, cols)
	case "skip":
		p, _ := opsPunch(h, tid, uid, emp.ID, "2027-03-02T09:00:00+00:00", "2027-03-02T17:00:00+00:00", 0)
		flag := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='clock_punches' and column_name in ('break_exception','missing_break','break_required')`)
		r.note("No break taken: break_minutes=0 work_minutes=%d; missing-break/flag columns=%d", p.WorkMin, flag)
	case "longer":
		p, _ := opsPunch(h, tid, uid, emp.ID, "2027-03-02T09:00:00+00:00", "2027-03-02T17:00:00+00:00", 60)
		r.note("Break 60 min recorded: work_minutes=%d (7h); no scheduled break duration exists to compare, no exception record", p.WorkMin)
	case "shorter":
		p, _ := opsPunch(h, tid, uid, emp.ID, "2027-03-02T09:00:00+00:00", "2027-03-02T17:00:00+00:00", 10)
		r.note("Break 10 min recorded: work_minutes=%d (7h50m); no minimum-break check or discrepancy flag", p.WorkMin)
	case "midnight":
		p, _ := opsPunch(h, tid, uid, emp.ID, "2027-03-02T22:00:00+00:00", "2027-03-03T06:00:00+00:00", 30)
		r.note("Overnight punch 22:00-06:00 break 30: work_minutes=%d (450; break duration accurate); punch attributed only to 2027-03-02, no break date split", p.WorkMin)
	case "split":
		p1, _ := opsPunch(h, tid, uid, emp.ID, "2027-03-02T08:00:00+00:00", "2027-03-02T12:00:00+00:00", 0)
		p2, _ := opsPunch(h, tid, uid, emp.ID, "2027-03-02T17:00:00+00:00", "2027-03-02T21:00:00+00:00", 0)
		sheet := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		r.note("Two periods work_minutes=%d+%d, timesheet worked_minutes=%d (gap not paid); no split-shift rule/premium evaluation", p1.WorkMin, p2.WorkMin, sheet.WorkedMinutes)
	case "rest":
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "night", "8")
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-03", "morning", "8")
		pol := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('rest_policies','rest_rules','working_time_rules')`)
		r.note("Consecutive night then morning shifts stored; no times to compute rest interval; rest-policy tables=%d; no pre-publication conflict check", pol)
	case "tz":
		p, err := opsPunch(h, tid, uid, emp.ID, "2027-03-02T22:00:00+02:00", "2027-03-03T06:00:00+02:00", 0)
		tzCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('employees','shifts') and column_name in ('timezone','time_zone','tz')`)
		r.note("Punch with +02:00 offsets across midnight work_minutes=%d err=%v; employee/shift timezone columns=%d; no rest-period model", p.WorkMin, opsBoolErr(err), tzCols)
	case "weekly":
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "8")
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-08", "regular", "8")
		r.note("Shifts on all 7 days can be stored; no weekly-rest policy/reference-period configuration exists")
	case "long":
		err := opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "16")
		got := opsShiftList(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		flag := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='shifts' and column_name in ('flagged','exception','review_required')`)
		r.note("16h shift stored err=%v hours=%s; flag/exception columns=%d; no threshold or authorization required", opsBoolErr(err), got[0].Hours, flag)
	case "maxhours":
		opsRule(h, tid, uid, 800, 4000)
		for d := 2; d <= 7; d++ {
			_ = opsShift(h, tid, uid, emp.ID, fmt.Sprintf("2027-03-%02d", d), "regular", "10")
		}
		sheet := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-07")
		r.note("Six 10h shifts on consecutive days stored; timesheet total lines=%d (60h) with no violation/versioned-rule flag; rule table has no effective dates", len(sheet.Lines))
	case "rulechange":
		opsRule(h, tid, uid, 800, 0)
		_, _ = opsPunch(h, tid, uid, emp.ID, "2027-03-02T09:00:00+00:00", "2027-03-02T19:00:00+00:00", 0)
		s1 := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		opsRule(h, tid, uid, 1000, 0)
		s2 := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		r1, o1, _, _ := opsLineSum(s1)
		r2, o2, _, _ := opsLineSum(s2)
		r.note("Same 10h punch with daily rule 8h: regular=%d overtime=%d; after changing rule to 10h and rebuilding draft: regular=%d overtime=%d", r1, o1, r2, o2)
		if o1 != o2 {
			r.defect("Working-time rule is not versioned: overtime changed from %d to %d", o1, o2)
		}
	case "multi":
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "8")
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "evening", "4")
		n := len(opsShiftList(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02"))
		_ = n
		empCount := b3Num(h, tid, uid, `select count(*) from employments where tenant_id=$1 and employee_id=$2`, tid, emp.ID)
		r.note("Two overlapping shift rows on one day kept separately (total 12h); no combined working-time check; employment records=%d", empCount)
	}
	return r
}

// ---------------- E. Overtime (OPS-061..075) ----------------

func opsOvertime() []scenario {
	type spec struct{ id, title, mode, gap string }
	specs := []spec{
		{"OPS-061", "Overtime after scheduled daily hours", "daily", ""},
		{"OPS-062", "Overtime after weekly threshold", "weekly", ""},
		{"OPS-063", "Daily and weekly overtime overlap", "overlap", ""},
		{"OPS-064", "Approved overtime", "approved", ""},
		{"OPS-065", "Unapproved overtime", "unapproved", ""},
		{"OPS-066", "Overtime request rejected after work was performed", "rejected", ""},
		{"OPS-067", "Overtime rate changes during a payroll period", "rate", "hr_time_rules has no effective dates/versions and overtime rate/multiplier lives in payroll rules without an effective-dated HR record here; there is no way to apply different overtime rates to two segments of one period from HR."},
		{"OPS-068", "Overtime on a public holiday", "holiday", "There is no holiday-work category or holiday+overtime precedence rule; adding kind=overtime on a holiday is not combined with holiday policy and no multiplier is assumed by HR timesheets."},
		{"OPS-069", "Overtime during a night shift", "night", "No night+overtime combination rules exist: kinds are stored separately and only named kinds get a payroll multiplier; there is no HR rule combining night and overtime or preventing double count."},
		{"OPS-070", "Overtime crosses midnight", "midnight", "Time entries and punches are attributed to a single work date/punch_in date; there is no split at midnight for overtime categories or calendar allocation."},
		{"OPS-071", "Overtime exceeds configured limits", "limit", "There is no maximum-overtime limit or excess flag/review process: any hours beyond the daily threshold are classified as overtime with no cap."},
		{"OPS-072", "Overtime compensation through time off", "toil", "No time-off-in-lieu conversion model, credit ledger or balance-update process exists."},
		{"OPS-073", "Overtime balance expires", "expiry", "No TOIL balance or expiry policy exists; balances/expiry cannot be tracked or expired."},
		{"OPS-074", "Overtime correction after approval", "correct", ""},
		{"OPS-075", "Overtime across multiple employments", "multi", "No multiple-employment or combined-hours model exists; overtime is recorded per employee row and one person cannot have two linked employments."},
	}
	out := make([]scenario, 0, len(specs))
	for _, s := range specs {
		sp := s
		out = append(out, scenario{sp.id, sp.title, func(h *H) Res { return opsOvertimeCase(h, sp.mode, sp.title, sp.gap) }})
	}
	return out
}

func opsOvertimeCase(h *H, mode, title, gap string) Res {
	r := Res{}
	tid, uid, ctx := opsNew(h, title)
	emp := b3Emp(h, tid, uid, "OT")
	_ = ctx
	punch := func(in, out string) hr.PunchView {
		p, _ := opsPunch(h, tid, uid, emp.ID, in, out, 0)
		return p
	}
	switch mode {
	case "daily":
		opsRule(h, tid, uid, 800, 0)
		p := punch("2027-03-02T09:00:00+00:00", "2027-03-02T19:00:00+00:00") // 10h
		s := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		reg, ot, _, _ := opsLineSum(s)
		r.note("Daily threshold 8h; 10h punch work_minutes=%d; timesheet regular=%d overtime=%d (expected 800/200)", p.WorkMin, reg, ot)
		if reg != 800 || ot != 200 {
			r.defect("Daily overtime split wrong: regular=%d overtime=%d want 800/200", reg, ot)
		}
	case "weekly":
		opsRule(h, tid, uid, 0, 4000) // weekly 40h, daily none
		for d := 2; d <= 6; d++ {
			punch(fmt.Sprintf("2027-03-%02dT09:00:00+00:00", d), fmt.Sprintf("2027-03-%02dT18:00:00+00:00", d)) // 9h x5=45h
		}
		s := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-06")
		reg, ot, _, _ := opsLineSum(s)
		r.note("Weekly threshold 40h, daily=0; five 9h punches (45h) -> timesheet regular=%d overtime=%d", reg, ot)
		if reg != 4000 || ot != 500 {
			r.defect("Weekly overtime split wrong: regular=%d overtime=%d want 4000/500", reg, ot)
		}
	case "overlap":
		opsRule(h, tid, uid, 800, 4000)
		for d := 2; d <= 6; d++ {
			punch(fmt.Sprintf("2027-03-%02dT09:00:00+00:00", d), fmt.Sprintf("2027-03-%02dT19:00:00+00:00", d)) // 10h each => 2h OT/day => 10h OT (50 total)
		}
		s := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-06")
		reg, ot, _, _ := opsLineSum(s)
		r.note("Daily 8h + weekly 40h: 5x10h=50h; timesheet regular=%d overtime=%d", reg, ot)
		if reg != 4000 || ot != 1000 {
			r.defect("Daily/weekly overtime overlap wrong: regular=%d overtime=%d want 4000/1000", reg, ot)
		}
	case "approved":
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "regular", "8", "normal")
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "overtime", "2", "approved OT", "pending")
		id := b3Str(h, tid, uid, `select id::text from time_entries where tenant_id=$1 and employee_id=$2 and kind='overtime'`, []any{tid, emp.ID})
		err := h.hr.DecideTimeEntry(b3Ctx(tid, uid, "admin"), id, true)
		appr := b3Str(h, tid, uid, `select status||'/'||coalesce(approved_by::text,'') from time_entries where id=$1`, []any{id})
		s := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		reg, ot, _, _ := opsLineSum(s)
		r.note("Overtime 2h approved err=%v status/approver=%s; timesheet regular=%d overtime=%d (category and hours preserved, approval evidence stored)", opsBoolErr(err), appr, reg, ot)
		if err != nil || ot != 200 {
			r.defect("Approved overtime not transferred: err=%v overtime=%d want 200", err, ot)
		}
	case "unapproved":
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "regular", "8", "normal")
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "overtime", "3", "unapproved", "pending")
		st := b3Str(h, tid, uid, `select status from time_entries where tenant_id=$1 and employee_id=$2 and kind='overtime'`, []any{tid, emp.ID})
		s := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		_, ot, _, _ := opsLineSum(s)
		r.note("Pending overtime 3h kept in time_entries status=%s (actual work preserved); timesheet overtime=%d (excluded from approved time)", st, ot)
		if ot != 0 || st != "pending" {
			r.defect("Unapproved overtime treatment wrong: status=%s timesheet OT=%d", st, ot)
		}
	case "rejected":
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "regular", "8", "normal")
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "overtime", "2", "worked then rejected", "pending")
		id := b3Str(h, tid, uid, `select id::text from time_entries where tenant_id=$1 and employee_id=$2 and kind='overtime'`, []any{tid, emp.ID})
		err := h.hr.DecideTimeEntry(b3Ctx(tid, uid, "admin"), id, false)
		st := b3Str(h, tid, uid, `select status from time_entries where id=$1`, []any{id})
		s := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		_, ot, _, _ := opsLineSum(s)
		r.note("Reject work err=%v stored status=%s (row still exists, hours 2 preserved); timesheet overtime=%d; approval/payment distinguishability and legal-review flag (none) observed", opsBoolErr(err), st, ot)
		if st != "rejected" {
			r.defect("Rejected overtime status not stored: %s", st)
		}
	case "rate":
		opsRule(h, tid, uid, 800, 0)
		punch("2027-03-02T09:00:00+00:00", "2027-03-02T11:00:00+00:00") // dummy
		r.note("No versioned HR overtime rate exists (time rule stores thresholds only; rate/kind multiplier belongs to payroll rules)")
	case "holiday":
		h.hr.CreateHoliday(b3Ctx(tid, uid, "admin"), "GM", "", "Holiday", "2027-03-03", false)
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-03", "overtime", "8", "holiday OT")
		s := opsSheet(h, tid, uid, emp.ID, "2027-03-03", "2027-03-03")
		_, ot, _, _ := opsLineSum(s)
		r.note("Holiday 2027-03-03 and overtime 8h stored; timesheet overtime=%d; no holiday category/combination or multiplier logic", ot)
	case "night":
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "night", "8", "night shift")
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "overtime", "2", "extra")
		s := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		_, ot, other, _ := opsLineSum(s)
		r.note("Night 8h + overtime 2h stored as separate kinds; timesheet overtime=%d other=%d (total %d); no night+OT combination rule", ot, other, other+ot)
	case "midnight":
		p, _ := opsPunch(h, tid, uid, emp.ID, "2027-03-02T22:00:00+00:00", "2027-03-03T02:00:00+00:00", 0)
		opsRule(h, tid, uid, 800, 0)
		s1 := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		s2 := opsSheet(h, tid, uid, emp.ID, "2027-03-03", "2027-03-03")
		reg1, ot1, _, _ := opsLineSum(s1)
		reg2, ot2, _, _ := opsLineSum(s2)
		r.note("Punch 22:00-02:00 work_minutes=%d with daily rule 8h; Mar 2 sheet reg=%d ot=%d; Mar 3 sheet reg=%d ot=%d (all 4h on start date; no midnight split)", p.WorkMin, reg1, ot1, reg2, ot2)
	case "limit":
		opsRule(h, tid, uid, 800, 0)
		punch("2027-03-02T06:00:00+00:00", "2027-03-02T20:00:00+00:00") // 14h
		s := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		reg, ot, _, _ := opsLineSum(s)
		lim := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='hr_time_rules' and column_name in ('max_overtime','overtime_limit','max_daily')`)
		r.note("14h punch with 8h daily threshold: regular=%d overtime=%d; overtime limit columns=%d; excess is not flagged or capped and no review record exists", reg, ot, lim)
	case "toil", "expiry":
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "overtime", "2", "eligible OT")
		t7 := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('toil_ledger','time_off_in_lieu','overtime_banks')`)
		t7c := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('leave_balances','leave_types') and column_name in ('expires_on','earned_from_overtime','toil')`)
		r.note("Overtime row exists; time-credit/TOIL tables=%d, expiry/TOIL columns=%d; no conversion, earned/expired ledger or balance update exists", t7, t7c)
	case "correct":
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "overtime", "2", "approved OT", "pending")
		id := b3Str(h, tid, uid, `select id::text from time_entries where tenant_id=$1 and employee_id=$2 and kind='overtime'`, []any{tid, emp.ID})
		_ = h.hr.DecideTimeEntry(b3Ctx(tid, uid, "admin"), id, true)
		err := opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "overtime", "1", "corrected to 1h") // default approved
		st := b3Str(h, tid, uid, `select hours::text||'/'||status||'/approved_by:'||coalesce(approved_by::text,'') from time_entries where id=$1`, []any{id})
		histRows := b3Num(h, tid, uid, `select count(*) from time_entry_history where tenant_id=$1 and old_hours=2 and new_hours=1`, tid)
		r.note("Approved 2h OT then corrected to 1h err=%v; row hours/status/approved_by=%s; history rows=%d", opsBoolErr(err), st, histRows)
		if histRows == 0 || !strings.HasPrefix(st, "1.00/pending") {
			r.defect("Overtime correction did not retain history or require reapproval: %s", st)
		}
	case "multi":
		e2 := b3Emp(h, tid, uid, "OT2")
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "overtime", "2", "a")
		_ = opsTimeEntry(h, tid, uid, e2.ID, "2027-03-02", "overtime", "3", "b")
		empRows := b3Num(h, tid, uid, `select count(*) from employments where tenant_id=$1 and employee_id=$2`, tid, emp.ID)
		r.note("Overtime recorded on two separate employee rows (2h/3h); one employee has employments rows=%d; no multiple-employment record or combined-hours check", empRows)
	}
	return r
}
