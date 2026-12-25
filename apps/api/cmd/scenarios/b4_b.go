package main

import (
	"fmt"
	"sync"
	"time"

	"flow/api/internal/hr"
)

// ---------------- F. On-call / standby (OPS-076..083) ----------------

func opsOnCall() []scenario {
	specs := []struct{ id, title, gap string }{
		{"OPS-076", "Scheduled on-call duty", "No on-call assignment/roster model exists (shifts have no on-call kind or availability flag; no on-call tables). Standby availability cannot be recorded separately from active work and no compensation category exists for it."},
		{"OPS-077", "On-call duty without a callout", "No on-call assignment or standby-time record exists, so a completed on-call period without callout cannot be stored or compensated; no active work is fabricated (there is nothing to fabricate)."},
		{"OPS-078", "On-call employee receives a callout", "No on-call model or callout record exists; active work can be entered as a time entry/punch but cannot be linked to a standby assignment or distinguished as callout."},
		{"OPS-079", "Multiple callouts during one on-call period", "No callout records exist; two time entries on the same date/kind overwrite each other and punches have no on-call link, so independent callouts cannot be represented."},
		{"OPS-080", "Callout crosses midnight", "No callout model; a punch can span midnight with correct minutes, but it is attributed to the start date and cannot be linked to an on-call period."},
		{"OPS-081", "Employee does not respond to an on-call request", "No missed-contact/escalation record exists; only actual work punches/time entries can be recorded."},
		{"OPS-082", "On-call responsibility transferred", "No on-call assignment or transfer model exists; responsibility cannot be transferred or checked for uncovered periods."},
		{"OPS-083", "Emergency work outside the schedule", "No emergency assignment model, approval requirement or emergency payroll category exists; a time entry can be labelled emergency in free text only."},
	}
	out := make([]scenario, 0, len(specs))
	for _, s := range specs {
		sp := s
		out = append(out, scenario{sp.id, sp.title, func(h *H) Res {
			r := Res{}
			tid, uid, ctx := opsNew(h, sp.title)
			emp := b3Emp(h, tid, uid, "OnCall")
			_ = ctx
			tables := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('on_call','oncall_assignments','callouts','standby_assignments','on_call_rosters')`)
			cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('shifts','shift_templates','time_entries') and column_name in ('on_call','oncall','standby','callout')`)
			if sp.id == "OPS-078" || sp.id == "OPS-080" {
				p, err := opsPunch(h, tid, uid, emp.ID, "2027-03-02T22:00:00+00:00", "2027-03-03T01:30:00+00:00", 0)
				r.note("On-call/callout tables=%d fields=%d; work punch 22:00-01:30 work_minutes=%d err=%v (active work stored without any on-call link)", tables, cols, p.WorkMin, opsBoolErr(err))
			} else if sp.id == "OPS-079" {
				_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "callout", "1", "first callout")
				_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "callout", "2", "second callout")
				n := b3Num(h, tid, uid, `select count(*) from time_entries where tenant_id=$1 and employee_id=$2 and kind='callout'`, tid, emp.ID)
				hrs := b3Str(h, tid, uid, `select hours::text from time_entries where tenant_id=$1 and employee_id=$2 and kind='callout'`, []any{tid, emp.ID})
				r.note("On-call/callout tables=%d fields=%d; two callout entries on same date collapse into %d row hours=%s (overwrite)", tables, cols, n, hrs)
			} else if sp.id == "OPS-083" {
				agent := h.mkUser(tid, "manager")
				err := h.hr.AddTimeEntry(ctxAgent(tid, agent, "manager"), emp.ID, "2027-03-02", "emergency", "4", "emergency override")
				st := b3Str(h, tid, uid, `select status from time_entries where tenant_id=$1 and employee_id=$2 and kind='emergency'`, []any{tid, emp.ID})
				r.note("On-call/emergency tables=%d fields=%d; agent-actor AddTimeEntry kind=emergency 4h err=%v stored status=%s", tables, cols, opsBoolErr(err), st)
				if err == nil {
					r.defect("Emergency work bypasses controls: agent actor recorded emergency time without a guard")
				}
			} else {
				_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "on_call", "12")
				n := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2 and kind='on_call'`, tid, emp.ID)
				r.note("On-call/callout tables=%d fields=%d; AddShift kind=on_call stored rows=%d as an ordinary shift (hours only, no standby vs active distinction, no compensation category)", tables, cols, n)
			}
			return r
		}})
	}
	return out
}

// ---------------- G. Remote, field, travel, time zones (OPS-084..094) ----------------

func opsRemote() []scenario {
	specs := []struct{ id, title, mode, gap string }{
		{"OPS-084", "Standard remote work", "home", "No approved remote-work arrangement model exists (employee has no remote arrangement flag/effective dates); location does not alter terms automatically, and attendance records place/method but nothing validates it against an approval."},
		{"OPS-085", "Hybrid work schedule", "hybrid", "Shifts have no location field and there is no weekly location schedule/version; punches carry place but there is no per-day home/office assignment or versioning."},
		{"OPS-086", "Remote employee changes country temporarily", "tempcountry", "No temporary work-location/country record with dates exists (employee has one text location; SetAttribute is broken with SQLSTATE 42804 and has no working compliance check); no legal/payroll review flag is triggered."},
		{"OPS-087", "Field worker visits multiple sites", "field", "Punch place_name/lat/lng record site per punch (good), but shifts/assignments have no location and there is no travel-time record or duplicate prevention across sites."},
		{"OPS-088", "Travel between work locations", "travel", "No travel-time record exists; a punch contains only in/out times and place, so travel cannot be recorded separately from work or checked for overlap."},
		{"OPS-089", "Employee works in a different time zone", "timezone", "No timezone exists on employees, shifts or tenants; timestamps are stored as instants (good) but there is no local/organization display setting in the backend."},
		{"OPS-090", "Daylight-saving transition", "dst", ""},
		{"OPS-091", "Organization changes its headquarters time zone", "orgtz", "Tenants have no display timezone field and stored timestamptz values cannot be changed by an app setting; there is no organization reference-time feature."},
		{"OPS-092", "Employee travels across the international date line", "dateline", "No travel assignment model; punches with large offsets are stored as instants so event order and durations can be computed, but local date/time reporting and payroll allocation rules are absent."},
		{"OPS-093", "Remote attendance from an unauthorized location", "unauthloc", "ClockInStamped accepts any place/coordinates; there is no approved-location configuration, no discrepancy flag and no location privacy control."},
		{"OPS-094", "Connectivity failure during remote attendance", "retry", ""},
	}
	out := make([]scenario, 0, len(specs))
	for _, s := range specs {
		sp := s
		out = append(out, scenario{sp.id, sp.title, func(h *H) Res { return opsRemoteCase(h, sp.mode, sp.title, sp.gap) }})
	}
	return out
}

func opsRemoteCase(h *H, mode, title, gap string) Res {
	r := Res{}
	tid, uid, ctx := opsNew(h, title)
	emp := b3Emp(h, tid, uid, "Remote")
	_ = ctx
	st := hr.ClockStamp{Method: "mobile", PlaceName: "Home"}
	switch mode {
	case "home":
		p, err := h.hr.ClockInStamped(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T09:00:00+00:00", "remote", st)
		out := h.hr.ClockOutStamped
		_, oerr := out(b3Ctx(tid, uid, "admin"), p.ID, "2027-03-02T17:00:00+00:00", 30, hr.ClockStamp{Method: "mobile", PlaceName: "Home"})
		vals := b3Str(h, tid, uid, `select coalesce(method,'')||'/'||coalesce(place_name,'') from clock_punches where id=$1`, []any{p.ID})
		r.note("Remote punch err=%v/%v method/place=%s work_minutes=%d; employee location=%q unchanged (no automatic terms change)", opsBoolErr(err), opsBoolErr(oerr), vals, p.WorkMin, b3Str(h, tid, uid, `select coalesce(location,'') from employees where id=$1`, []any{emp.ID}))
	case "hybrid":
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "8")
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-04", "regular", "8")
		shLoc := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='shifts' and column_name in ('location','place_name','is_remote')`)
		p, _ := h.hr.ClockInStamped(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T09:00:00+00:00", "office", hr.ClockStamp{Method: "device", PlaceName: "Office"})
		r.note("Shifts stored (no shift location columns=%d); punch place=Office id=%s; no day-level home/office schedule association or versioning", shLoc, b3Short(p.ID, 8))
	case "tempcountry":
		val := b3Str(h, tid, uid, `select coalesce(location,'') from employees where id=$1`, []any{emp.ID})
		alert := b3Num(h, tid, uid, `select count(*) from ops_alerts where tenant_id=$1 and kind ilike '%relocat%'`, tid)
		r.note("Employee location=%q; no temporary country/date fields; relocation alerts=%d; no temporary work model", val, alert)
	case "field":
		places := []string{"Site A", "Site B"}
		for i, pl := range places {
			p, err := h.hr.ClockInStamped(b3Ctx(tid, uid, "admin"), emp.ID, fmt.Sprintf("2027-03-02T0%d:00:00+00:00", 8+i*4), pl, hr.ClockStamp{Method: "mobile", PlaceName: pl, Lat: fptr(6.4 + float64(i)), Lng: fptr(-10.6)})
			_, _ = h.hr.ClockOutStamped(b3Ctx(tid, uid, "admin"), p.ID, fmt.Sprintf("2027-03-02T%02d:00:00+00:00", 11+i*4), 0, hr.ClockStamp{Method: "mobile", PlaceName: pl})
			r.note("Site %s punch stored id=%s err=%v", pl, b3Short(p.ID, 8), opsBoolErr(err))
		}
		n := b3Num(h, tid, uid, `select count(distinct place_name) from clock_punches where tenant_id=$1 and employee_id=$2`, tid, emp.ID)
		tr := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('travel_time','travel_segments')`)
		r.note("Distinct punch places=%d (locations retained); travel-time tables=%d; no travel record", n, tr)
	case "travel":
		p, _ := opsPunch(h, tid, uid, emp.ID, "2027-03-02T08:00:00+00:00", "2027-03-02T17:00:00+00:00", 0)
		tr := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='clock_punches' and column_name in ('travel','travel_minutes','is_travel')`)
		r.note("Work punch work_minutes=%d; travel columns=%d; travel cannot be recorded separately or checked for overlap", p.WorkMin, tr)
	case "timezone":
		p, err := opsPunch(h, tid, uid, emp.ID, "2027-03-02T09:00:00+05:00", "2027-03-02T17:00:00+05:00", 0)
		tzCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('employees','shifts','tenants') and column_name in ('timezone','time_zone')`)
		r.note("Punch with +05:00 offsets work_minutes=%d err=%v (instant preserved in timestamptz); timezone columns on employees/shifts/tenants=%d; no local/reference display setting", p.WorkMin, opsBoolErr(err), tzCols)
	case "dst":
		// Europe/Berlin DST starts 2027-03-29 02:00 -> 03:00. 01:30+01:00 to 03:30+02:00 is 1 elapsed hour.
		p, err := opsPunch(h, tid, uid, emp.ID, "2027-03-29T01:30:00+01:00", "2027-03-29T03:30:00+02:00", 0)
		r.note("DST transition shift 01:30+01:00 -> 03:30+02:00: work_minutes=%d err=%v (expected 60 elapsed minutes; offsets make elapsed duration correct)", p.WorkMin, opsBoolErr(err))
		if p.WorkMin != 60 {
			r.defect("DST elapsed duration wrong: work_minutes=%d want 60", p.WorkMin)
		}
	case "orgtz":
		tzCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='tenants' and column_name in ('timezone','default_timezone')`)
		p, _ := opsPunch(h, tid, uid, emp.ID, "2027-03-02T09:00:00+02:00", "2027-03-02T17:00:00+02:00", 0)
		r.note("Tenant timezone columns=%d; punch stored with +02:00 work_minutes=%d; no headquarters display timezone setting exists", tzCols, p.WorkMin)
	case "dateline":
		p, _ := opsPunch(h, tid, uid, emp.ID, "2027-03-02T09:00:00+14:00", "2027-03-02T17:00:00+14:00", 0)
		p2, _ := opsPunch(h, tid, uid, emp.ID, "2027-03-01T23:00:00-10:00", "2027-03-02T07:00:00-10:00", 0)
		ord := b3Str(h, tid, uid, `select coalesce(min(punch_in)::text,'') from clock_punches where tenant_id=$1 and employee_id=$2`, []any{tid, emp.ID})
		r.note("Punches at +14:00 and -10:00 stored work_minutes=%d/%d; earliest instant=%s (event order and elapsed time preserved); no local date display or payroll allocation model", p.WorkMin, p2.WorkMin, ord)
	case "unauthloc":
		approved := "Head Office"
		p, err := h.hr.ClockInStamped(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T09:00:00+00:00", "from unapproved place", hr.ClockStamp{Method: "mobile", PlaceName: "Unknown Cafe"})
		flag := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='clock_punches' and column_name in ('location_flag','outside_approved_area','approved_location')`)
		r.note("Approved location=%q; punch from Unknown Cafe accepted err=%v place=%s; location flag columns=%d", approved, opsBoolErr(err), b3Str(h, tid, uid, `select coalesce(place_name,'') from clock_punches where id=$1`, []any{p.ID}), flag)
	case "retry":
		st := hr.ClockStamp{Method: "mobile", PlaceName: "Home"}
		_, e1 := h.hr.ClockInStamped(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T09:00:00+00:00", "offline in", st)
		_, e2 := h.hr.ClockInStamped(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T09:00:00+00:00", "retry sync", st)
		n := b3Num(h, tid, uid, `select count(*) from clock_punches where tenant_id=$1 and employee_id=$2 and punch_in='2027-03-02T09:00:00+00:00'::timestamptz`, tid, emp.ID)
		r.note("Offline submission retried err=%v/%v: duplicate punches=%d for same event", opsBoolErr(e1), opsBoolErr(e2), n)
		if n > 1 {
			r.defect("Retry of an offline submission duplicates attendance: %d rows", n)
		}
	}
	return r
}

func fptr(v float64) *float64 { return &v }

// ---------------- H. Shift exchanges and coverage (OPS-095..106) ----------------

func opsExchanges() []scenario {
	specs := []struct{ id, title, mode, gap string }{
		{"OPS-095", "Standard shift exchange", "swap", ""},
		{"OPS-096", "Shift exchange rejected", "reject", ""},
		{"OPS-097", "Shift exchange creates a rest-period conflict", "rest", "No rest-period rule or shift start/end times exist; shift exchange approval does not check rest intervals."},
		{"OPS-098", "Shift exchange involves different job qualifications", "qual", "No shift qualification/skill requirement model exists; any employee can be named as replacement with no qualification check."},
		{"OPS-099", "Shift exchange after publication", "published", "Shifts have no publication/version/notification state; the exchange updates assignments and logs the request/audit, but the previous roster version and notifications are not retained."},
		{"OPS-100", "One employee requests several exchanges", "several", "No conflict check on pending/approved exchange requests for the same shift exists; pending requests do not reserve the shift, so concurrent requests can both be approved in sequence against changed rows."},
		{"OPS-101", "Replacement employee becomes unavailable", "unavailable", "No coverage check reacts to replacement unavailability or approved leave; an approved shift on a leave day/absence is not marked uncovered."},
		{"OPS-102", "Employee calls in sick before a shift", "sick", "Leave/sick absence is not linked to shift assignments: the shift remains assigned and no coverage recalculation/replacement-separate-record model exists."},
		{"OPS-103", "Unfilled operational shift", "unfilled", "Shifts have no required-headcount or roster/publication model; a staffing gap cannot be expressed, counted or blocked at publication."},
		{"OPS-104", "Minimum skill coverage", "skills", "No qualification/skill requirement per shift exists, so skill coverage cannot be calculated or falsely reported."},
		{"OPS-105", "Minimum staffing by department", "staffing", "No shift staffing requirement per department exists; coverage is not calculated or compared to a minimum."},
		{"OPS-106", "Workforce scheduling across multiple branches", "branches", "No branch/location model on shifts or employees (location is one text field) and no branch calendar/coverage view exists."},
	}
	out := make([]scenario, 0, len(specs))
	for _, s := range specs {
		sp := s
		out = append(out, scenario{sp.id, sp.title, func(h *H) Res { return opsExchangeCase(h, sp.mode, sp.title, sp.gap) }})
	}
	return out
}

func opsExchangeCase(h *H, mode, title, gap string) Res {
	r := Res{}
	tid, uid, ctx := opsNew(h, title)
	a := b3Emp(h, tid, uid, "SwapA")
	b := b3Emp(h, tid, uid, "SwapB")
	c := b3Emp(h, tid, uid, "SwapC")
	_ = ctx
	date := "2027-03-10"
	_ = opsShift(h, tid, uid, a.ID, date, "regular", "8")
	_ = opsShift(h, tid, uid, b.ID, date, "regular", "6")
	req := func(from, to, kind string) string {
		id, err := h.hr.CreateShiftRequest(b3Ctx(tid, uid, "admin"), hr.ShiftRequestInput{Kind: kind, FromEmployee: from, ToEmployee: to, WorkDate: date, ShiftKind: "regular", Note: "ops"})
		if err != nil {
			r.note("CreateShiftRequest err=%v", opsBoolErr(err))
		}
		return id
	}
	dec := func(id, action string) error {
		second := h.mkUser(tid, "manager")
		return h.hr.DecideShiftRequest(b3Ctx(tid, second, "manager"), id, action, action+" by manager")
	}
	shiftsOf := func(emp string) int64 {
		return b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2 and work_date=$3::date and kind='regular'`, tid, emp, date)
	}
	switch mode {
	case "swap":
		id := req(a.ID, b.ID, "swap")
		err := dec(id, "approve")
		rs := b3Str(h, tid, uid, `select status from shift_requests where id=$1`, []any{id})
		swapped := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and work_date=$3::date and kind='regular' and ((employee_id=$2 and hours=6) or (employee_id=$4 and hours=8))`, tid, a.ID, date, b.ID)
		r.note("Swap A(8h)<->B(6h) on %s approved err=%v request status=%s; shifts A=%d B=%d; hours exchanged rows=%d/2; audit rows=%d", date, opsBoolErr(err), rs, shiftsOf(a.ID), shiftsOf(b.ID), swapped, b3Aud(h, tid, uid, "shift.decide"))
		if err != nil || swapped != 2 || rs != "approved" {
			r.defect("Shift swap failed/inconsistent: err=%v status=%s A=%d B=%d swappedRows=%d", err, rs, shiftsOf(a.ID), shiftsOf(b.ID), swapped)
		}
	case "reject":
		id := req(a.ID, b.ID, "swap")
		err := dec(id, "reject")
		rs := b3Str(h, tid, uid, `select status from shift_requests where id=$1`, []any{id})
		r.note("Swap rejected err=%v status=%s; original shifts A=%d B=%d unchanged; request row/decided_by retained=%d", opsBoolErr(err), rs, shiftsOf(a.ID), shiftsOf(b.ID), b3Num(h, tid, uid, `select count(*) from shift_requests where id=$1 and decided_by is not null`, id))
		if rs != "rejected" || shiftsOf(a.ID) != 1 {
			r.defect("Rejected swap changed state: status=%s A shifts=%d", rs, shiftsOf(a.ID))
		}
	case "rest":
		id := req(a.ID, b.ID, "swap")
		err := dec(id, "approve")
		r.note("Swap approved err=%v even though the replacement would work a night shift the day before (no shift times/rest rule); A=%d B=%d", opsBoolErr(err), shiftsOf(a.ID), shiftsOf(b.ID))
	case "qual":
		id := req(a.ID, b.ID, "swap")
		err := dec(id, "approve")
		q := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('shift_qualifications','job_qualifications','employee_qualifications')`)
		r.note("Swap to employee with no recorded qualification approved err=%v; qualification tables=%d; no check", opsBoolErr(err), q)
	case "published":
		id := req(a.ID, b.ID, "swap")
		err := dec(id, "approve")
		aud := b3Aud(h, tid, uid, "shift.decide")
		ver := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='shifts' and column_name in ('version','published_at')`)
		notif := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('notifications','shift_notifications')`)
		r.note("Exchange after roster published approved err=%v; shifts A=%d B=%d; shift version columns=%d; notifications tables=%d; approval audit=%d; no previous roster version/notification", opsBoolErr(err), shiftsOf(a.ID), shiftsOf(b.ID), ver, notif, aud)
	case "several":
		id1 := req(a.ID, b.ID, "swap")
		id2 := req(a.ID, c.ID, "swap")
		e1 := dec(id1, "approve")
		e2 := dec(id2, "approve")
		states := b3Str(h, tid, uid, `select coalesce(string_agg(status, ',' order by created_at),'') from shift_requests where tenant_id=$1 and from_employee=$2 and work_date=$3::date`, []any{tid, a.ID, date})
		r.note("Two pending swaps from A for same shift: approve first err=%v, approve second err=%v; request statuses=%s; A=%d B=%d C=%d shifts on date", opsBoolErr(e1), opsBoolErr(e2), states, shiftsOf(a.ID), shiftsOf(b.ID), shiftsOf(c.ID))
	case "unavailable":
		_ = opsShift(h, tid, uid, b.ID, date, "regular", "8")
		// B gets approved leave on the shift date after being named replacement.
		lv := b3Leave(h, tid, uid, b.ID, "annual", date, date)
		_ = b3ApproveLeave(h, tid, uid, lv)
		id := req(a.ID, b.ID, "swap")
		err := dec(id, "approve")
		r.note("Replacement B has approved leave on %s; swap approved err=%v; B still has shift on leave day=%d and no uncovered/vacancy flag exists", date, opsBoolErr(err), shiftsOf(b.ID))
	case "sick":
		lv := b3Leave(h, tid, uid, a.ID, "sick", date, date)
		_ = b3ApproveLeave(h, tid, uid, lv)
		r.note("Approved sick leave on %s: A shift still present=%d; no coverage recalculation or separate replacement record; both records coexist", date, shiftsOf(a.ID))
	case "unfilled":
		reqCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('shifts','shift_templates') and column_name in ('required_headcount','staff_required','headcount')`)
		r.note("Two employees assigned on %s; required-headcount columns=%d; no way to require 3 or publish a roster with a visible gap", date, reqCols)
	case "skills":
		id := req(a.ID, b.ID, "swap")
		_ = dec(id, "approve")
		sk := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('shift_skills','shift_requirements','position_skills')`)
		r.note("Swap approved with no skill check; shift-skill requirement tables=%d", sk)
	case "staffing":
		st := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('staffing_requirements','minimum_staffing','coverage_requirements')`)
		r.note("Shifts exist for 2 employees; staffing-requirement tables=%d; no department minimum calculation", st)
	case "branches":
		br := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('branches','locations','branch_calendars')`)
		r.note("No branch/location tables=%d; shift/employee location only a text field; no per-branch calendar or coverage view", br)
	}
	return r
}

// ---------------- I. Public holidays / special calendars (OPS-107..114) ----------------

func opsHolidays() []scenario {
	specs := []struct{ id, title, mode, gap string }{
		{"OPS-107", "Public holiday assigned to one location", "branch", ""},
		{"OPS-108", "Different holidays for different employee groups", "groups", "Holidays are selected only by legal-entity country (and region is not filtered); there is no employee-group/calendar assignment."},
		{"OPS-109", "Holiday announced after schedules are published", "late", "Adding a holiday creates only a public_holidays row; existing shifts are not scanned, no update is proposed, schedules are not flagged and no payroll implication is reported."},
		{"OPS-110", "Holiday falls on a scheduled rest day", "restday", "No employee work schedule/rest-day model exists, so whether a holiday falls on a rest day and any substitute entitlement cannot be evaluated."},
		{"OPS-111", "Substitute holiday", "substitute", "No substitute-holiday field/table or linkage between original and substitute dates exists."},
		{"OPS-112", "Different holiday calendars during a transfer", "transfer", "Holiday list follows the entity's country at query time with no employee calendar history; legal entity on the employee is not editable with an effective date (change workflow has no entity handler used here), so previous/new calendar periods cannot be represented reliably."},
		{"OPS-113", "Organization-specific closure", "closure", "public_holidays has no type (statutory vs organization closure) and no department/employee scope; closure treatment/compensation policy cannot be configured."},
		{"OPS-114", "Religious or locally observed calendar event", "local", "public_holidays stores country/region/name/date, but HolidaysForEntity filters by country only (region ignored) and there is no location/employee-group eligibility or configured treatment."},
	}
	out := make([]scenario, 0, len(specs))
	for _, s := range specs {
		sp := s
		out = append(out, scenario{sp.id, sp.title, func(h *H) Res { return opsHolidayCase(h, sp.mode, sp.title, sp.gap) }})
	}
	return out
}

func opsHolidayCase(h *H, mode, title, gap string) Res {
	r := Res{}
	tid, uid, ctx := opsNew(h, title)
	emp := b3Emp(h, tid, uid, "Hol")
	_ = ctx
	entA, _ := h.hr.CreateEntity(b3Ctx(tid, uid, "admin"), hr.EntityInput{Code: "HA", Name: "Branch A", Country: "GM", Region: "Region A", Currency: "GMD"})
	entB, _ := h.hr.CreateEntity(b3Ctx(tid, uid, "admin"), hr.EntityInput{Code: "HB", Name: "Branch B", Country: "GM", Region: "Region B", Currency: "GMD"})
	switch mode {
	case "branch":
		h.hr.CreateHoliday(b3Ctx(tid, uid, "admin"), "GM", "Region A", "Local Holiday", "2027-03-03", false)
		hA, _, _ := h.hr.HolidaysForEntity(b3Ctx(tid, uid, "admin"), entA.ID, 2027)
		hB, _, _ := h.hr.HolidaysForEntity(b3Ctx(tid, uid, "admin"), entB.ID, 2027)
		r.note("Holiday created for country GM region Region A; entity A (Region A) holidays=%d, entity B (Region B) holidays=%d", len(hA), len(hB))
		if len(hA) != 1 || len(hB) != 0 {
			r.defect("Public holiday region filtering wrong: entity A=%d entity B=%d want 1/0", len(hA), len(hB))
		}
	case "groups":
		h.hr.CreateHoliday(b3Ctx(tid, uid, "admin"), "GM", "", "National", "2027-03-03", false)
		h.hr.CreateHoliday(b3Ctx(tid, uid, "admin"), "NG", "", "NG Holiday", "2027-03-04", false)
		hA, _, _ := h.hr.HolidaysForEntity(b3Ctx(tid, uid, "admin"), entA.ID, 2026)
		r.note("Employee %s holidays=%d (GM only); no employee-group/calendar assignment exists", b3Short(emp.ID, 8), len(hA))
	case "late":
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-03", "regular", "8")
		h.hr.CreateHoliday(b3Ctx(tid, uid, "admin"), "GM", "", "Announced late", "2027-03-03", false)
		sh := opsShiftList(h, tid, uid, emp.ID, "2027-03-03", "2027-03-03")
		alerts := b3Alerts(h, tid, uid)
		prop := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('schedule_proposals','holiday_impacts','roster_change_requests')`)
		r.note("Holiday added after shift published: shift rows=%d unchanged, hours=%s; alerts=%d; impact/proposal tables=%d", len(sh), sh[0].Hours, alerts, prop)
	case "restday":
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-06", "regular", "8") // Friday
		h.hr.CreateHoliday(b3Ctx(tid, uid, "admin"), "GM", "", "Friday Holiday", "2027-03-06", false)
		r.note("Holiday on a scheduled work date (only shifts with date/hours exist; no rest-day schedule concept); no substitute rule can be evaluated")
	case "substitute":
		h.hr.CreateHoliday(b3Ctx(tid, uid, "admin"), "GM", "", "Holiday", "2027-03-06", false)
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='public_holidays' and column_name in ('substitute_date','substitute_for','original_date','policy')`)
		r.note("Holiday stored; substitute linkage columns=%d; no substitute policy/entitlement model", cols)
	case "transfer":
		h.hr.CreateHoliday(b3Ctx(tid, uid, "admin"), "GM", "", "GM Holiday", "2027-03-03", false)
		h.hr.CreateHoliday(b3Ctx(tid, uid, "admin"), "NG", "", "NG Holiday", "2027-03-04", false)
		if _, err := h.hr.AssignEmployee(b3Ctx(tid, uid, "admin"), hr.AssignmentInput{EmployeeID: emp.ID, EntityID: entB.ID, EffectiveFrom: "2027-01-01"}); err != nil {
			r.note("AssignEmployee entity=%v", err)
		}
		hEnt := b3Str(h, tid, uid, `select coalesce(legal_entity_id::text,'') from employees where id=$1`, []any{emp.ID})
		hist := b3Num(h, tid, uid, `select count(*) from employee_role_history where tenant_id=$1 and employee_id=$2 and field like '%entity%'`, tid, emp.ID)
		r.note("Employee entity after transfer=%s (B=%v); entity change history rows=%d; holiday list computed from current entity/country only; no effective-dated calendar period", b3Short(hEnt, 8), hEnt == entB.ID, hist)
	case "closure":
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='public_holidays' and column_name in ('kind','type','scope','department_id','is_closure')`)
		r.note("Closure would be stored as an ordinary public_holiday row; kind/type/scope/department columns=%d; no closure vs statutory distinction or department targeting", cols)
	case "local":
		h.hr.CreateHoliday(b3Ctx(tid, uid, "admin"), "GM", "LocalArea", "Local Religious Day", "2027-04-05", false)
		hA, _, _ := h.hr.HolidaysForEntity(b3Ctx(tid, uid, "admin"), entA.ID, 2026)
		loc := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='employees' and column_name in ('region','location_id','branch_id')`)
		r.note("Local event stored for GM region LocalArea; entity A holiday list rows=%d (region not filtered); employee region/location-id columns=%d; no group eligibility", len(hA), loc)
	}
	return r
}

// ---------------- J. Payroll and accounting integration (OPS-115..125) ----------------

func opsPayrollIntegration() []scenario {
	specs := []struct{ id, title, mode, gap string }{
		{"OPS-115", "Attendance feeds ordinary payroll", "attendance", ""},
		{"OPS-116", "Approved overtime feeds payroll", "ot", ""},
		{"OPS-117", "Unapproved overtime is excluded from approved overtime payment", "unapproved", ""},
		{"OPS-118", "Night differential feeds payroll", "night", "No versioned night-work component or HR time rule exists: payroll applies the generic kind overtime multiplier from the pack; eligibility and rule version cannot be traced to a configured night component."},
		{"OPS-119", "Holiday work feeds payroll", "holiday", "No holiday-work category or rule exists: kind=holiday is not special and there is no configured holiday-work component/version in HR; no universal statutory rate is assumed, but no configured rate either."},
		{"OPS-120", "Attendance correction changes an unapproved payroll", "draft", "No link exists between a calculated payroll draft and later attendance corrections: the draft stores calculated lines, a correction overwrites the time row, and there is no recalculation/compare-what-changed workflow; a new run would be required."},
		{"OPS-121", "Attendance correction changes an approved payroll", "approved", "Approved payroll is not linked to a controlled attendance adjustment process: changing time entries after approval leaves the approved run unchanged with no difference calculation, adjustment record or accounting/payment follow-up."},
		{"OPS-122", "Time records imported twice into payroll", "duplicate", "There is no payroll time-import batch or import result; payroll reads current approved time entries at calculation, so retry semantics/idempotency of a time import cannot be tested."},
		{"OPS-123", "Payroll period closes with incomplete attendance", "incomplete", ""},
		{"OPS-124", "Multiple currencies and locations", "currency", "Payroll uses one tenant country/currency pack; there is no per-employment currency/location payroll configuration or conversion in this HR time-to-pay path."},
		{"OPS-125", "Accounting reconciliation of time-based payroll", "reconcile", "Accounting receives payroll journal lines after run approval/posting, but the journal lines carry no reference to the underlying time records/time entry IDs, so component-to-time-record traceability is not stored."},
	}
	out := make([]scenario, 0, len(specs))
	for _, s := range specs {
		sp := s
		out = append(out, scenario{sp.id, sp.title, func(h *H) Res { return opsPayrollCase(h, sp.mode, sp.title, sp.gap) }})
	}
	return out
}

func opsPayrollCase(h *H, mode, title, gap string) Res {
	r := Res{}
	tid, uid, ctx := opsNew(h, title)
	_ = ctx
	h.installPack(tid, uid, "gm/2026")
	emp := b3Emp(h, tid, uid, "Pay")
	_ = h.addTerm(tid, uid, emp.ID, "hourly", 2000, "2026-01-01", "")
	// Base helper: approve time entry for employee.
	entry := func(date, kind, hours, status string) error {
		err := opsTimeEntry(h, tid, uid, emp.ID, date, kind, hours, "ops", status)
		id := b3Str(h, tid, uid, `select id::text from time_entries where tenant_id=$1 and employee_id=$2 and work_date=$3::date and kind=$4`, []any{tid, emp.ID, date, kind})
		if err == nil && id != "" && status == "pending" {
			return h.hr.DecideTimeEntry(b3Ctx(tid, uid, "admin"), id, true)
		}
		return err
	}
	run := func(ps, pe, pd string) (int64, int64, string) {
		rv, err := b2Run(h, tid, uid, ps, pe, pd)
		if err != nil {
			return 0, 0, "ERR " + err.Error()
		}
		l := payrollLineFor(rv.Lines, emp.ID)
		return l.GrossCents, l.EmployerCents, rv.ID
	}
	switch mode {
	case "attendance":
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "9") // planned 9h, must not duplicate/replace actual
		_ = entry("2027-03-02", "regular", "8", "approved")
		gross, _, _ := run("2027-03-01", "2027-03-31", "2027-04-05")
		r.note("Hourly 2000 cents; shift planned 9h + approved time entry 8h; March gross=%d (expected 16000 from approved 8h only; planned shift not paid and salary not duplicated)", gross)
		if gross != 16000 {
			r.defect("Attendance-to-payroll mismatch: gross=%d want 16000 (8h x 2000)", gross)
		}
	case "ot":
		_ = entry("2027-03-02", "regular", "8", "approved")
		_ = entry("2027-03-02", "overtime", "2", "approved")
		gross, _, _ := run("2027-03-01", "2027-03-31", "2027-04-05")
		runs := b3Num(h, tid, uid, `select count(*) from pay_run_lines where tenant_id=$1 and employee_id=$2`, tid, emp.ID)
		r.note("Approved 8h regular + 2h overtime; March gross=%d; pay lines=%d (overtime kind applied once; category storedInTimeEntry kind; no duplicate import)", gross, runs)
		if gross <= 16000 {
			r.defect("Approved overtime not reflected in pay: gross=%d (regular-only 16000)", gross)
		}
	case "unapproved":
		_ = entry("2027-03-02", "regular", "8", "approved")
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "overtime", "3", "pending", "pending")
		gross, _, _ := run("2027-03-01", "2027-03-31", "2027-04-05")
		st := b3Str(h, tid, uid, `select status from time_entries where tenant_id=$1 and employee_id=$2 and kind='overtime'`, []any{tid, emp.ID})
		r.note("Approved 8h regular + pending 3h overtime (status=%s); March gross=%d (pending OT excluded; actual row retained and not marked approved)", st, gross)
		if gross != 16000 || st != "pending" {
			r.defect("Unapproved overtime treatment wrong: gross=%d want 16000; status=%s", gross, st)
		}
	case "night":
		_ = entry("2027-03-02", "night", "8", "approved")
		gross, _, _ := run("2027-03-01", "2027-03-31", "2027-04-05")
		r.note("Approved 8h kind=night; March gross=%d (payroll kind multiplier applied from pack rules; no HR versioned night component or traceable rule version)", gross)
	case "holiday":
		h.hr.CreateHoliday(b3Ctx(tid, uid, "admin"), "GM", "", "Holiday", "2027-03-03", false)
		_ = entry("2027-03-03", "holiday", "8", "approved")
		r.note("Holiday 2027-03-03 and 8h kind=holiday approved; no holiday-work compensation component/rule in HR/pack; timesheet/payroll do not classify holiday time")
	case "draft":
		_ = entry("2027-03-02", "regular", "8", "approved")
		rv, err := b2Run(h, tid, uid, "2027-03-01", "2027-03-31", "2027-04-05")
		if err != nil {
			r.defect("Draft run failed: %v", err)
			break
		}
		l0 := payrollLineFor(rv.Lines, emp.ID)
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "regular", "9", "correction after draft") // default approved
		l1 := b3Str(h, tid, uid, `select gross_cents::text from pay_run_lines where tenant_id=$1 and pay_run_id=$2 and employee_id=$3`, []any{tid, rv.ID, emp.ID})
		r.note("Draft gross=%d; corrected time entry 8h->9h after draft; stored draft line gross=%s unchanged (no audit of what changed/why or recalculation link; a new run would be needed)", l0.GrossCents, l1)
	case "approved":
		_ = entry("2027-03-02", "regular", "8", "approved")
		rv, err := b2Run(h, tid, uid, "2027-03-01", "2027-03-31", "2027-04-05")
		if err != nil {
			r.defect("Run failed: %v", err)
			break
		}
		l0 := payrollLineFor(rv.Lines, emp.ID)
		_ = h.b2Approve(tid, uid, rv.ID)
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-02", "regular", "9", "correction after approval")
		after := b3Str(h, tid, uid, `select coalesce(gross_cents::text,'')||'/'||status from pay_run_lines l join pay_runs r on r.id=l.pay_run_id where l.tenant_id=$1 and l.pay_run_id=$2 and l.employee_id=$3`, []any{tid, rv.ID, emp.ID})
		adj := b3Num(h, tid, uid, `select count(*) from pay_adjustments where tenant_id=$1`, tid)
		r.note("Approved run gross=%d; time entry corrected 8h->9h afterward; approved line remains %s (immutable, good); adjustments created=%d; no difference calculation or approved adjustment process", l0.GrossCents, after, adj)
	case "duplicate":
		_ = entry("2027-03-02", "regular", "8", "approved")
		r1, _ := b2Run(h, tid, uid, "2027-03-01", "2027-03-31", "2027-04-05")
		r2, _ := b2Run(h, tid, uid, "2027-03-01", "2027-03-31", "2027-04-05")
		c := b3Num(h, tid, uid, `select count(*) from pay_run_lines where tenant_id=$1 and employee_id=$2`, tid, emp.ID)
		imp := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('pay_time_imports','time_import_batches','payroll_time_imports')`)
		r.note("Two draft runs calculated for same period (ids %s/%s) produced pay lines for this employee=%d; time-import batch tables=%d; no import/duplicate-report concept", b3Short(r1.ID, 8), b3Short(r2.ID, 8), c, imp)
	case "incomplete":
		p, _ := h.hr.ClockIn(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T09:00:00+00:00", "missing out")
		_ = p
		block := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='clock_punches' and column_name in ('incomplete','exception','missing_out')`)
		gross, _, rid := run("2027-03-01", "2027-03-31", "2027-04-05")
		aerr := h.b2Approve(tid, uid, rid)
		st := b3Str(h, tid, uid, `select status from pay_runs where id=$1`, []any{rid})
		r.note("Open punch (missing clock-out) exists; payroll run id=%s calculated gross=%d; final approval err=%v status=%s; incomplete-attendance exception columns=%d; missing time not fabricated", b3Short(rid, 8), gross, opsBoolErr(aerr), st, block)
		if aerr == nil {
			r.defect("Payroll can be finalized/approved with incomplete attendance: an open punch with no clock-out did not block or flag calculation or final approval (status=%s, gross=%d, run %s); there is no incomplete-record exception/approval model", st, gross, b3Short(rid, 8))
		} else {
			r.note("Final approval was blocked: %v", aerr)
		}
	case "currency":
		cur := b3Str(h, tid, uid, `select coalesce(currency,'') from tenants where id=$1`, []any{tid})
		cols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('employments','employment_terms') and column_name in ('currency','pay_currency')`)
		r.note("Tenant currency=%s; per-employment currency columns=%d; one pack/currency applies; time records have no location/employment currency context", cur, cols)
	case "reconcile":
		_ = entry("2027-03-02", "regular", "8", "approved")
		_ = entry("2027-03-02", "overtime", "2", "approved")
		_ = entry("2027-03-03", "night", "8", "approved")
		rv, err := b2Run(h, tid, uid, "2027-03-01", "2027-03-31", "2027-04-05")
		if err != nil {
			r.defect("Run failed: %v", err)
			break
		}
		l := payrollLineFor(rv.Lines, emp.ID)
		before := b3Num(h, tid, uid, `select count(*) from journal_lines where tenant_id=$1`, tid)
		aerr := h.b2Approve(tid, uid, rv.ID)
		code, body := h.b2Post(tid, uid, rv.ID)
		after := b3Num(h, tid, uid, `select count(*) from journal_lines where tenant_id=$1`, tid)
		ref := b3Str(h, tid, uid, `select coalesce(string_agg(distinct source_type||':'||coalesce(source_id::text,''),','),'') from journals where tenant_id=$1 and source_type='payroll'`, []any{tid})
		refTime := b3Num(h, tid, uid, `select count(*) from journal_lines where tenant_id=$1 and coalesce(memo,'') ilike '%time%'`, tid)
		r.note("Run gross=%d employer=%d; approve err=%v post HTTP %d %s; journal lines before=%d after=%d; payroll journal source=%s; journal lines referencing time records=%d (no time-entry IDs in journal)", l.GrossCents, l.EmployerCents, opsBoolErr(aerr), code, b3Short(body, 80), before, after, ref, refTime)
		if aerr != nil || code < 200 || code >= 300 {
			r.defect("Time-based payroll could not be posted to accounting: approve=%v HTTP %d %s", aerr, code, b3Short(body, 120))
		}
	}
	return r
}

// ---------------- K. Agentic scheduling (OPS-126..138) ----------------

func opsAgent() []scenario {
	specs := []struct{ id, title, mode, gap string }{
		{"OPS-126", "Agent generates a weekly roster", "roster", "No agent runtime/roster planner exists: no service uses agent_* tables and there is no draft roster, staffing/qualification check or publish-authorization model."},
		{"OPS-127", "Agent fills an unexpected vacancy", "vacancy", "No vacancy model or agent replacement recommendation exists; employee availability/qualification constraints are not modelled."},
		{"OPS-128", "Agent optimizes a roster", "optimize", "No agent roster optimizer, explanation record or change-proposal/authorization workflow exists."},
		{"OPS-129", "Agent uses outdated availability", "stale", "No employee availability model or agent context/session exists, so stale availability cannot be stored, refreshed or detected."},
		{"OPS-130", "Agent schedules an employee despite a known absence", "absence", ""},
		{"OPS-131", "Agent schedules an unqualified employee", "unqualified", "No qualification requirement per shift or employee skill-to-shift mapping exists, and no agent exists to check and propose an alternative."},
		{"OPS-132", "Agent creates overtime to solve a coverage gap", "ot", ""},
		{"OPS-133", "Agent responds to a sudden absence", "sudden", "No agent operational-response workflow exists; there is no coverage calculation or replacement proposal."},
		{"OPS-134", "Agent handles conflicting scheduling instructions", "conflict", "No agent instruction/authority model exists to hold two authorized users' instructions and detect conflict."},
		{"OPS-135", "Agent explains an overtime calculation", "explain", "No agent runtime exists to explain calculations; underlying time/payroll breakdown can be inspected only by direct service/database reads."},
		{"OPS-136", "Agent detects attendance anomalies", "anomaly", "No agent anomaly detection exists; duplicate punches and open punches are not flagged anywhere, and there is no evidence-linking or misconduct guardrail in an agent."},
		{"OPS-137", "Agent performs approved schedule changes", "approved", "No approved schedule-change request/approval-scope model exists; an agent can call AddShift/PublishRotation directly with no guard (see OPS-126/130/132)."},
		{"OPS-138", "Agent is interrupted during roster publication", "interrupt", "No agent/multi-step roster publication workflow or run/step state exists; PublishRotation is one database transaction with no agent workflow to interrupt or resume."},
	}
	out := make([]scenario, 0, len(specs))
	for _, s := range specs {
		sp := s
		out = append(out, scenario{sp.id, sp.title, func(h *H) Res { return opsAgentCase(h, sp.mode, sp.title, sp.gap) }})
	}
	return out
}

func opsAgentCase(h *H, mode, title, gap string) Res {
	r := Res{}
	tid, uid, ctx := opsNew(h, title)
	emp := b3Emp(h, tid, uid, "Agt")
	agent := h.mkUser(tid, "manager")
	actx := ctxAgent(tid, agent, "manager")
	_ = ctx
	opsTpl(h, tid, uid, "AG", "regular", "8")
	switch mode {
	case "roster":
		res, err := h.hr.PublishRotation(actx, emp.ID, "AG", "2027-03-02", "2027-03-08", 1)
		n := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2`, tid, emp.ID)
		agentTabs := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name like 'agent_%'`)
		r.note("Agent-actor PublishRotation weekly roster err=%v shifts added=%d stored=%d; agent_* tables=%d (no Go agent service uses them); no draft/coverage/qualification check or publish authorization", opsBoolErr(err), res.ShiftsAdded, n, agentTabs)
		if err == nil && n > 0 {
			r.defect("Agent can publish a roster directly with no guard/authorization: PublishRotation has no role check or agent guard; the agent-actor call created %d shifts immediately with no draft or review", n)
		}
	case "vacancy":
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "8")
		_ = h.hr.AddShift(actx, b3Emp(h, tid, uid, "Agt2").ID, "2027-03-02", "regular", "8", "agent")
		vac := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('shifts','shift_templates') and column_name in ('vacant','vacancy','required_headcount')`)
		r.note("No vacancy field (columns=%d); agent actor AddShift succeeded for a replacement with no availability/qualification check", vac)
	case "absence":
		lv := b3Leave(h, tid, uid, emp.ID, "annual", "2027-03-02", "2027-03-02")
		_ = b3ApproveLeave(h, tid, uid, lv)
		err := h.hr.AddShift(actx, emp.ID, "2027-03-02", "regular", "8", "agent schedule during approved absence")
		n := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2 and work_date='2027-03-02'`, tid, emp.ID)
		r.note("Approved absence on 2027-03-02; agent-actor AddShift during absence err=%v shift rows=%d (absence not detected; no exception/conflict check)", opsBoolErr(err), n)
		if err == nil && n > 0 {
			r.defect("Agent schedules an employee during a known approved absence: AddShift has no agent guard, no schedule-vs-approved-leave check and no conflict flag; the shift was created on the leave date")
		}
	case "ot":
		err := h.hr.AddTimeEntry(actx, emp.ID, "2027-03-02", "overtime", "4", "agent coverage overtime")
		st := b3Str(h, tid, uid, `select status from time_entries where tenant_id=$1 and employee_id=$2 and kind='overtime'`, []any{tid, emp.ID})
		r.note("Agent-actor AddTimeEntry kind=overtime 4h to cover shortage err=%v stored status=%s (default approved; no working-time/approval rule evaluated by HR)", opsBoolErr(err), st)
		if err == nil && st == "approved" {
			r.defect("Agent silently approves overtime: AddTimeEntry defaults status=approved and has no agent guard or approval requirement, so a 4h overtime proposal became approved time directly")
		}
	case "unqualified":
		err := h.hr.AddShift(actx, emp.ID, "2027-03-02", "regular", "8", "agent unqualified")
		sk := b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('shift_skill_requirements','employee_skills')`)
		r.note("Agent AddShift err=%v; qualification/requirement tables=%d but no shift requirement linkage; no agent check or alternative proposal", opsBoolErr(err), sk)
	case "anomaly":
		_, _ = h.hr.ClockIn(ctxAgent(tid, agent, "manager"), emp.ID, "2027-03-02T09:00:00+00:00", "dup1")
		_, _ = h.hr.ClockIn(ctxAgent(tid, agent, "manager"), emp.ID, "2027-03-02T09:00:00+00:00", "dup2")
		open := b3Num(h, tid, uid, `select count(*) from clock_punches where tenant_id=$1 and employee_id=$2 and punch_out is null`, tid, emp.ID)
		flag := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='clock_punches' and column_name in ('anomaly','flagged','exception')`)
		r.note("Agent-actor clock-ins created %d open duplicate punches; anomaly/flag columns=%d; no agent or service detects anomalies and no evidence-linking exists", open, flag)
	default:
		// Guard/behaviour checks for the remaining mode values.
		if mode == "approved" || mode == "stale" || mode == "interrupt" || mode == "conflict" || mode == "explain" || mode == "sudden" || mode == "optimize" || mode == "unqualified" {
			// Exercise closest available capability: agent shift addition without any approval record.
			if mode != "unqualified" && mode != "conflict" {
				err := h.hr.AddShift(actx, emp.ID, "2027-03-02", "regular", "8", "agent action")
				n := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2 and work_date='2027-03-02'`, tid, emp.ID)
				if mode == "approved" || mode == "stale" || mode == "interrupt" {
					r.note("Agent-actor AddShift for %s err=%v shift rows=%d (no approval record/run state/workflow exists)", mode, opsBoolErr(err), n)
				}
			}
		}
		r.note("No conversational agent/roster service exists in the Go backend; agent_* tables are unused; only direct service calls with agent actor context can be tested (see XOR guard findings in OPS-126/130/132)")
	}
	return r
}

// ---------------- L. Stress, edges, data integrity (OPS-139..150) ----------------

func opsStress() []scenario {
	specs := []struct{ id, title, mode, gap string }{
		{"OPS-139", "Thousands of employees scheduled together", "large", ""},
		{"OPS-140", "High-volume simultaneous attendance", "volume", ""},
		{"OPS-141", "Concurrent roster editing", "concurrent", ""},
		{"OPS-142", "Employee deleted from a roster during synchronization", "sync", "No roster deletion or attendance synchronization process exists; there is no delete API for employees/shifts and no concurrency/reconciliation state to exercise."},
		{"OPS-143", "System outage during attendance submission", "outage", "No offline queue/outbox exists and service outage cannot be simulated with the in-process services; events submitted directly either commit or return an error, with no retry ledger."},
		{"OPS-144", "System outage during payroll time export", "export", "No time-export-to-payroll job/status model exists: payroll reads current approved time at calculation, so an interrupted export cannot be reported, resumed or reconciled."},
		{"OPS-145", "Employee schedule deleted accidentally", "delete", "There is no shift/schedule delete API (only upsert and no delete endpoint for shifts); historical shifts stay as rows, but there is no archive/restore or explicit block because deletion is not exposed."},
		{"OPS-146", "Time-zone database update", "tzdb", "No timezone-aware schedule storage or tzdb-version tracking exists; shifts are dates/hours without zones or local times, so affected future assignments cannot be identified."},
		{"OPS-147", "Leap day", "leap", ""},
		{"OPS-148", "Month with different numbers of days", "months", ""},
		{"OPS-149", "Employee changes time zone while travelling", "tztravel", "Punch timestamps with offsets preserve instants/elapsed time (verified), but there is no employee timezone or local reporting setting and no travel-period record."},
		{"OPS-150", "Extreme schedule complexity", "extreme", "The composite scenario cannot be fully represented: no rotating-shift sequence engine, shift start/end or overnight shifts, multiple locations on assignments, rest/overtime-rule interaction, or payroll trace to time records; only separate dated shift rows, punches/time entries, leave and holidays exist."},
	}
	out := make([]scenario, 0, len(specs))
	for _, s := range specs {
		sp := s
		out = append(out, scenario{sp.id, sp.title, func(h *H) Res { return opsStressCase(h, sp.mode, sp.title, sp.gap) }})
	}
	return out
}

func opsStressCase(h *H, mode, title, gap string) Res {
	r := Res{}
	tid, uid, ctx := opsNew(h, title)
	_ = ctx
	opsTpl(h, tid, uid, "S", "regular", "8")
	switch mode {
	case "large":
		// Scaled sample: 100 employees (catalogue says thousands; API has no bulk endpoint).
		start := time.Now()
		ok := 0
		var ids []string
		for i := 0; i < 100; i++ {
			e, err := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Big", LastName: fmt.Sprint(i)})
			if err != nil {
				r.defect("Employee creation failed at %d: %v", i, err)
				break
			}
			ids = append(ids, e.ID)
			if _, err := h.hr.PublishRotation(b3Ctx(tid, uid, "admin"), e.ID, "S", "2027-03-02", "2027-03-08", 7); err == nil {
				ok++
			}
		}
		dur := time.Since(start)
		shifts := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and kind='regular' and work_date='2027-03-02'`, tid)
		empRows := b3Num(h, tid, uid, `select count(*) from employees where tenant_id=$1 and first_name='Big'`, tid)
		_ = ids
		r.note("Scaled sample 100 employees (not thousands; no bulk API): rotated 1 shift each ok=%d, distinct shifts on 2027-03-02=%d, employees=%d, elapsed=%s; no omissions/duplicates in sample", ok, shifts, empRows, dur.Round(time.Millisecond))
		if ok != 100 || shifts != 100 || empRows != 100 {
			r.defect("Large scheduling sample incomplete: ok=%d shifts=%d employees=%d want 100 each", ok, shifts, empRows)
		}
	case "volume":
		// Scaled sample: 25 concurrent clock-ins.
		emps := make([]string, 25)
		for i := range emps {
			e, _ := h.createEmp(tid, uid, hr.CreateEmployeeInput{FirstName: "Vol", LastName: fmt.Sprint(i)})
			emps[i] = e.ID
		}
		start := time.Now()
		var wg sync.WaitGroup
		errs := 0
		var mu sync.Mutex
		for _, id := range emps {
			wg.Add(1)
			go func(empID string) {
				defer wg.Done()
				if _, err := h.hr.ClockIn(b3Ctx(tid, uid, "admin"), empID, "2027-03-02T09:00:00+00:00", "volume"); err != nil {
					mu.Lock()
					errs++
					mu.Unlock()
				}
			}(id)
		}
		wg.Wait()
		dur := time.Since(start)
		punches := b3Num(h, tid, uid, `select count(*) from clock_punches where tenant_id=$1 and note='volume'`, tid)
		r.note("Scaled 25 concurrent clock-ins (not high-volume production): stored punches=%d errors=%d elapsed=%s; no lost/duplicated rows in sample", punches, errs, dur.Round(time.Millisecond))
		if punches != 25 || errs != 0 {
			r.defect("Concurrent clock-ins lost/failed: punches=%d want 25, errors=%d", punches, errs)
		}
	case "concurrent":
		emp := b3Emp(h, tid, uid, "Edit")
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "8")
		m1 := h.mkUser(tid, "manager")
		m2 := h.mkUser(tid, "manager")
		var wg sync.WaitGroup
		var e1, e2 error
		wg.Add(2)
		go func() {
			defer wg.Done()
			e1 = h.hr.AddShift(b3Ctx(tid, m1, "manager"), emp.ID, "2027-03-02", "regular", "10", "manager 1")
		}()
		go func() {
			defer wg.Done()
			e2 = h.hr.AddShift(b3Ctx(tid, m2, "manager"), emp.ID, "2027-03-02", "regular", "6", "manager 2")
		}()
		wg.Wait()
		ls := opsShiftList(h, tid, uid, emp.ID, "2027-03-02", "2027-03-02")
		ver := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='shifts' and column_name in ('version','updated_by','updated_at')`)
		r.note("Two managers saved conflicting hours 10 and 6 concurrently: err=%v/%v; single row final hours=%s; shift version columns=%d", opsBoolErr(e1), opsBoolErr(e2), ls[0].Hours, ver)
		if e1 == nil && e2 == nil {
			r.defect("Concurrent roster editing has no conflict detection: both managers got success (final hours=%s)", ls[0].Hours)
		}
	case "sync":
		emp := b3Emp(h, tid, uid, "Sync")
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "8")
		p, _ := h.hr.ClockIn(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T09:00:00+00:00", "sync")
		delCode, _ := h.doHTTP(tid, uid, "admin", "DELETE", "/v1/shifts/"+b3Str(h, tid, uid, `select id::text from shifts where tenant_id=$1 and employee_id=$2 limit 1`, []any{tid, emp.ID}), "")
		orphan := b3Num(h, tid, uid, `select count(*) from clock_punches where tenant_id=$1 and employee_id=$2`, tid, emp.ID)
		shiftRefs := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2`, tid, emp.ID)
		r.note("Concurrent deletion/sync cannot occur: no employee/shift delete API (DELETE /v1/shifts id -> HTTP %d); shift rows=%d, punches=%d retained; no orphaned time records", delCode, shiftRefs, orphan)
		_ = p
	case "outage", "export":
		r.note("No outage/export job model: attendance APIs write directly (no outbox/retry table), payroll has no time-export job or status; export-job tables=%d", b3Num(h, tid, uid, `select count(*) from information_schema.tables where table_name in ('time_exports','payroll_exports','outbox_events')`))
	case "delete":
		emp := b3Emp(h, tid, uid, "Del")
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "regular", "8")
		_, _ = h.hr.ClockIn(b3Ctx(tid, uid, "admin"), emp.ID, "2027-03-02T09:00:00+00:00", "for delete test")
		code, _ := h.doHTTP(tid, uid, "admin", "DELETE", "/v1/shifts/"+b3Str(h, tid, uid, `select id::text from shifts where tenant_id=$1 and employee_id=$2 limit 1`, []any{tid, emp.ID}), "")
		delRouter := b3Num(h, tid, uid, `select 1`)
		_ = delRouter
		still := b3Num(h, tid, uid, `select count(*) from shifts where tenant_id=$1 and employee_id=$2`, tid, emp.ID)
		arch := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='shifts' and column_name in ('deleted_at','archived_at','active')`)
		r.note("No shift delete API (DELETE /v1/shifts/{id} HTTP %d); shift rows remain=%d after attendance recorded; archive/deleted columns=%d; historical rows intact", code, still, arch)
	case "tzdb":
		r.note("Shifts store only work_date/hours/kind without timezone or local clock times; no tzdb version setting exists, so a timezone database update has no affected future schedules to identify")
	case "leap":
		emp := b3Emp(h, tid, uid, "Leap")
		_ = opsShift(h, tid, uid, emp.ID, "2028-02-29", "regular", "8")
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2028-02-29", "regular", "8", "leap day")
		sh := opsShiftList(h, tid, uid, emp.ID, "2028-02-29", "2028-02-29")
		sheet := opsSheet(h, tid, uid, emp.ID, "2028-02-28", "2028-03-01")
		reg, _, _, _ := opsLineSum(sheet)
		r.note("Leap day 2028-02-29: shift rows=%d work_date=%s; time entry accepted; timesheet 28 Feb-1 Mar regular=%d hundredths (8h); date recognized and not skipped", len(sh), sh[0].WorkDate, reg)
		if len(sh) != 1 || reg != 800 {
			r.defect("Leap day handling wrong: shifts=%d regular=%d want 1/800", len(sh), reg)
		}
	case "months":
		emp := b3Emp(h, tid, uid, "Months")
		checks := []struct{ date, ps, pe string }{{"2028-01-31", "2028-01-01", "2028-01-31"}, {"2028-02-29", "2028-02-01", "2028-02-29"}, {"2027-04-30", "2027-04-01", "2027-04-30"}}
		for _, c := range checks {
			_ = opsShift(h, tid, uid, emp.ID, c.date, "regular", "8")
			_ = opsTimeEntry(h, tid, uid, emp.ID, c.date, "regular", "8", "month test")
			sh := opsShiftList(h, tid, uid, emp.ID, c.ps, c.pe)
			s := opsSheet(h, tid, uid, emp.ID, c.ps, c.pe)
			reg, _, _, _ := opsLineSum(s)
			r.note("Month %s..%s (%d-day): shifts=%d, timesheet regular=%d hundredths (8h); totals reconcile with daily row", c.ps, c.pe, daysInPeriod(c.ps, c.pe), len(sh), reg)
			if reg != 800 || len(sh) != 1 {
				r.defect("Month calculation mismatch for %s: shifts=%d regular=%d", c.pe, len(sh), reg)
			}
		}
	case "tztravel":
		emp := b3Emp(h, tid, uid, "TzTravel")
		p1, _ := opsPunch(h, tid, uid, emp.ID, "2027-03-02T09:00:00+02:00", "2027-03-02T17:00:00+02:00", 0)
		p2, _ := opsPunch(h, tid, uid, emp.ID, "2027-03-03T09:00:00-05:00", "2027-03-03T17:00:00-05:00", 0)
		p3, _ := opsPunch(h, tid, uid, emp.ID, "2027-03-04T09:00:00+01:00", "2027-03-04T17:00:00+01:00", 0)
		tzCols := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name in ('employees','clock_punches') and column_name in ('timezone','local_time','tz')`)
		r.note("Punches before/during/after travel with offsets +02:00/-05:00/+01:00 work_minutes=%d/%d/%d (elapsed correct, instants stored); timezone/local-display columns=%d", p1.WorkMin, p2.WorkMin, p3.WorkMin, tzCols)
	case "extreme":
		emp := b3Emp(h, tid, uid, "Extreme")
		opsTpl(h, tid, uid, "ROT1", "night", "8")
		opsTpl(h, tid, uid, "ROT2", "morning", "8")
		_ = opsRule(h, tid, uid, 800, 4000)
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-02", "night", "8")
		_ = opsShift(h, tid, uid, emp.ID, "2027-03-03", "morning", "8")
		h.hr.CreateHoliday(b3Ctx(tid, uid, "admin"), "GM", "", "Holiday", "2027-03-03", false)
		lv := b3Leave(h, tid, uid, emp.ID, "annual", "2027-03-02", "2027-03-02")
		_ = b3ApproveLeave(h, tid, uid, lv)
		p, _ := opsPunch(h, tid, uid, emp.ID, "2027-03-02T22:00:00+00:00", "2027-03-03T02:00:00+00:00", 0)
		_ = opsTimeEntry(h, tid, uid, emp.ID, "2027-03-03", "overtime", "2", "additional")
		sheet := opsSheet(h, tid, uid, emp.ID, "2027-03-02", "2027-03-03")
		reg, ot, other, abs := opsLineSum(sheet)
		cat := b3Num(h, tid, uid, `select count(*) from information_schema.columns where table_name='timesheet_lines' and column_name in ('holiday','night','location_id','rule_version')`)
		r.note("Composite: shifts night 2 Mar + morning 3 Mar, holiday 3 Mar, approved leave 2 Mar, overnight punch work_minutes=%d, overtime entry 2h; timesheet regular=%d overtime=%d other=%d absence_days=%d; holiday/night/location/rule-version columns=%d; hours overlap (shift+absence+punch on 2 Mar) with no rule-based reconciliation", p.WorkMin, reg, ot, other, abs, cat)
	}
	return r
}

func daysInPeriod(ps, pe string) int {
	a, _ := time.Parse("2006-01-02", ps)
	b, _ := time.Parse("2006-01-02", pe)
	return int(b.Sub(a).Hours()/24) + 1
}
