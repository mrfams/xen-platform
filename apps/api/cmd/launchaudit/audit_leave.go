package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// auditLeave covers leave and holiday routes over the real HTTP router:
// leave types, balances, adjustments, requests and their approval, accrual,
// and public holidays for the company's legal entity.

func (e *env) auditLeave() error {
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}
	call := func(label, token, method, path, body string, wantCode int) (int, string) {
		code, raw := e.doHTTP(token, method, path, body)
		if code != wantCode {
			fail("%s status=%d body=%s; want %d", label, code, trunc(raw, 160), wantCode)
		}
		if len(raw) > 0 && !json.Valid([]byte(raw)) {
			fail("%s returned invalid JSON: %s", label, trunc(raw, 160))
		}
		return code, raw
	}

	tid, owner, token, err := e.newOrgLogin("Leave Co", "GM", "GMD")
	if err != nil {
		return fmt.Errorf("org: %w", err)
	}
	_ = tid
	_ = owner
	code, empID, raw := e.journeyCreateEmployee(token, "Leave", "Worker", "2026-01-01")
	if code != http.StatusCreated || empID == "" {
		return fmt.Errorf("employee create status=%d body=%s", code, trunc(raw, 200))
	}

	// Leave type.
	call("leave type upsert", token, "POST", "/v1/leave-types",
		`{"code":"vacation","name":"Vacation","paid_bps":10000,"counts_worked":false}`, http.StatusOK)
	code, raw = call("leave types list", token, "GET", "/v1/leave-types", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"code":"vacation"`) {
		fail("leave types missing vacation: %s", trunc(raw, 200))
	}

	// Balance, adjustment, then request and approval.
	call("leave balance set", token, "POST", "/v1/leave-balances",
		fmt.Sprintf(`{"employee_id":%q,"kind":"vacation","year":2026,"entitled_hundredths":2000,"carryover_hundredths":500}`, empID), http.StatusCreated)
	code, raw = call("leave balances get", token, "GET", "/v1/leave-balances?employee_id="+empID+"&year=2026", "", http.StatusOK)
	if code == 200 && (!strings.Contains(raw, `"entitled_hundredths":2000`) || !strings.Contains(raw, `"carryover_hundredths":500`) || !strings.Contains(raw, `"available_hundredths":2500`)) {
		fail("leave balance wrong: %s", trunc(raw, 240))
	}
	call("leave adjustment", token, "POST", "/v1/leave-adjustments",
		fmt.Sprintf(`{"employee_id":%q,"kind":"vacation","year":2026,"delta_hundredths":300,"reason":"audit grant"}`, empID), http.StatusCreated)
	code, raw = call("leave balances after adjust", token, "GET",
		"/v1/leave-balances?employee_id="+empID+"&year=2026", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"adjustments_hundredths":300`) {
		fail("leave adjustment not applied: %s", trunc(raw, 240))
	}

	code, raw = call("leave request create", token, "POST", "/v1/leave-requests",
		fmt.Sprintf(`{"employee_id":%q,"kind":"vacation","start_date":"2026-03-02","end_date":"2026-03-03"}`, empID), http.StatusCreated)
	leaveID := jstr(decodeAny(raw), "id")
	code, raw = call("leave requests list", token, "GET", "/v1/leave-requests?employee_id="+empID, "", http.StatusOK)
	if code == 200 && (!strings.Contains(raw, leaveID) || !strings.Contains(raw, `"status":"pending"`)) {
		fail("leave requests missing pending request: %s", trunc(raw, 240))
	}
	call("leave decide", token, "POST", "/v1/leave-requests/"+leaveID+"/decide", `{"approve":true}`, http.StatusOK)
	code, raw = call("leave balances after approve", token, "GET",
		"/v1/leave-balances?employee_id="+empID+"&year=2026", "", http.StatusOK)
	if code == 200 && (!strings.Contains(raw, `"used_hundredths":200`) || !strings.Contains(raw, `"available_hundredths":2600`)) {
		fail("leave balance after approval wrong (want used 200, available 2600): %s", trunc(raw, 240))
	}

	// Accrual: start 2026-01-01 to 2026-06-30 = 5 months x 100 = 500.
	code, raw = call("leave accrual", token, "POST", "/v1/leave-accrual",
		fmt.Sprintf(`{"employee_id":%q,"as_of":"2026-06-30","params":{"kind":"vacation","monthly_hundredths":100,"max_hundredths":1200}}`, empID), http.StatusOK)
	if code == 200 && !strings.Contains(raw, `"earned_hundredths":500`) {
		fail("leave accrual earned not 500: %s", trunc(raw, 160))
	}

	// Holidays: create, list, entity list.
	call("holiday create", token, "POST", "/v1/holidays",
		`{"country":"GM","region":"","name":"Audit Day","holiday_date":"2026-05-01","recurring":false}`, http.StatusCreated)
	code, raw = call("holidays list", token, "GET", "/v1/holidays?year=2026", "", http.StatusOK)
	if code == 200 && !strings.Contains(raw, "Audit Day") {
		fail("holidays list missing Audit Day: %s", trunc(raw, 200))
	}
	code, raw = call("entities list", token, "GET", "/v1/entities", "", http.StatusOK)
	entities := decodeArr(raw)
	entityID := ""
	if len(entities) > 0 {
		entityID = jstr(entities[0], "id")
	}
	if entityID == "" {
		fail("entities list returned no entity: %s", trunc(raw, 160))
	} else {
		code, raw = call("holidays entity", token, "GET", "/v1/holidays/entity?entity_id="+entityID+"&year=2026", "", http.StatusOK)
		if code == 200 && (!strings.Contains(raw, "Audit Day") || !strings.Contains(raw, `"country":"GM"`)) {
			fail("holidays entity missing Audit Day/GM: %s", trunc(raw, 240))
		}
	}

	if len(failures) > 0 {
		return fmt.Errorf("%d leave checks failed", len(failures))
	}
	return nil
}
