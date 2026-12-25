package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"flow/api/internal/auth"
)

// auditMisc covers the last routes: MFA, SSO, password reset, contact,
// switch organization, sensitive reads, surveys, timesheets and payment
// failure resolution.

func (e *env) auditMisc() error {
	var failures []string
	fail := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		failures = append(failures, msg)
		fmt.Println("  FAIL " + msg)
	}

	tid, owner, token, err := e.newOrgLogin("Misc", "GM", "GMD")
	if err != nil {
		return fmt.Errorf("org: %w", err)
	}
	if err := e.installPack(tid, owner, "gm/2026"); err != nil {
		return fmt.Errorf("install pack: %w", err)
	}
	code, empID, raw := e.journeyCreateEmployee(token, "Misc", "Worker", "2026-01-01")
	if code != http.StatusCreated || empID == "" {
		return fmt.Errorf("employee: status=%d body=%s", code, trunc(raw, 200))
	}
	if code, raw = e.journeySetSalary(token, empID, 5000000); code != http.StatusCreated {
		return fmt.Errorf("salary: status=%d body=%s", code, trunc(raw, 200))
	}
	do := func(label, tok, method, path string, body any, want int) (int, map[string]any, string) {
		code, out, raw := e.api(tok, method, path, body)
		if code != want {
			fail("%s status=%d body=%s; want %d", label, code, trunc(raw, 200), want)
		}
		return code, out, raw
	}

	// Contact form (public).
	do("contact", "", "POST", "/v1/contact", map[string]any{
		"name": "Audit Person", "email": "audit@example.com", "organisation": "Audit Co",
		"topic": "general", "message": "This is an audit message.",
	}, http.StatusCreated)

	// Sensitive reads and survey list.
	do("sensitive reads", token, "GET", "/v1/hr-sensitive-reads", nil, http.StatusOK)
	do("surveys list", token, "GET", "/v1/surveys", nil, http.StatusOK)

	// Timesheet: build, add a line, delete the line.
	code, sheet, raw := do("build timesheet", token, "POST", "/v1/timesheets/build", map[string]any{
		"employee_id": empID, "period_start": "2026-03-01", "period_end": "2026-03-31",
	}, http.StatusOK)
	sheetID := jstr(sheet, "id")
	if code == 200 && sheetID == "" {
		fail("timesheet id missing: %s", trunc(raw, 160))
	}
	if sheetID != "" {
		do("timesheet line", token, "POST", "/v1/timesheets/"+sheetID+"/lines", map[string]any{
			"work_date": "2026-03-02", "kind": "regular", "hours_hundredths": 800,
		}, http.StatusOK)
		code, got, raw := do("get timesheet", token, "GET", "/v1/timesheets/"+sheetID, nil, http.StatusOK)
		lineID := ""
		if code == 200 {
			var lines []map[string]any
			if rawLines, ok := got["lines"].([]any); ok {
				for _, v := range rawLines {
					if m, ok := v.(map[string]any); ok {
						lines = append(lines, m)
					}
				}
			}
			if len(lines) > 0 {
				lineID = jstr(lines[0], "id")
			}
		}
		if lineID == "" {
			fail("timesheet line id missing: %s", trunc(raw, 200))
		} else {
			do("delete timesheet line", token, "DELETE", "/v1/timesheet-lines/"+lineID, nil, http.StatusOK)
		}
	}

	// Legacy performance review create.
	code, cyc, raw := do("performance cycle", token, "POST", "/v1/performance-cycles", map[string]any{
		"name": "Misc Cycle", "period_start": "2026-01-01", "period_end": "2026-06-30",
	}, http.StatusCreated)
	cycID := jstr(cyc, "id")
	if code == 201 && cycID != "" {
		do("legacy review", token, "POST", "/v1/performance-reviews", map[string]any{
			"cycle_id": cycID, "employee_id": empID, "reviewer_id": owner,
			"rating": 4, "summary": "good",
		}, http.StatusCreated)
	}

	// Payment failure: a posted run plus one failure row, then resolve.
	_, _, adminToken, err := e.addMember(tid, "admin", "Misc Admin")
	if err != nil {
		return fmt.Errorf("admin: %w", err)
	}
	code, _, raw, runID := e.journeyCreateAndCalc(token, "2026-03-01", "2026-03-31", "2026-03-31")
	if code != http.StatusOK {
		fail("run calc status=%d body=%s", code, trunc(raw, 160))
	} else {
		if c, _, b := e.api(adminToken, "POST", "/v1/pay-runs/"+runID+"/approve", map[string]any{}); c != http.StatusOK {
			fail("approve run status=%d body=%s", c, trunc(b, 160))
		}
		do("post run", token, "POST", "/v1/pay-runs/"+runID+"/post", map[string]any{}, http.StatusOK)
		if err := e.execAs(tid, owner, `
			insert into payroll_payment_failures (tenant_id, pay_run_id, employee_id, amount_cents, reason, status)
			values ($1,$2,$3,5000,'audit failure','open')`, tid, runID, empID); err != nil {
			fail("insert failure: %v", err)
		} else {
			do("resolve payment failure", token, "POST", "/v1/pay-runs/"+runID+"/payment-failures/resolve", map[string]any{
				"employee_id": empID,
			}, http.StatusOK)
		}
	}

	// MFA: enroll, confirm, login challenge, verify, disable.
	email, _, mfaToken, err := e.addMember(tid, "member", "MFA Person")
	if err != nil {
		return fmt.Errorf("mfa user: %w", err)
	}
	code, enr, raw := do("mfa enroll", mfaToken, "POST", "/v1/auth/mfa/enroll", map[string]any{}, http.StatusOK)
	secret := jstr(enr, "secret")
	if code == 200 && secret == "" {
		fail("mfa secret missing: %s", trunc(raw, 160))
	}
	if secret != "" {
		totp, _ := auth.TOTPCode(secret, time.Now())
		do("mfa confirm", mfaToken, "POST", "/v1/auth/mfa/confirm", map[string]any{"code": totp}, http.StatusOK)
		login, lerr := e.app.Login(e.ctx, email, "AuditPass123!")
		if lerr != nil || !login.MFARequired || login.MFAChallenge == "" {
			fail("mfa login challenge missing: err=%v", lerr)
		} else {
			totp2, _ := auth.TOTPCode(secret, time.Now())
			do("mfa verify", "", "POST", "/v1/auth/mfa/verify", map[string]any{
				"challenge": login.MFAChallenge, "code": totp2,
			}, http.StatusOK)
			totp3, _ := auth.TOTPCode(secret, time.Now())
			do("mfa disable", mfaToken, "POST", "/v1/auth/mfa/disable", map[string]any{"code": totp3}, http.StatusOK)
		}
	}

	// OIDC: sign a token with the shared test secret for an existing user.
	secretOIDC := "audit-oidc-secret"
	_ = os.Setenv("FLOW_OIDC_SECRET", secretOIDC)
	_ = os.Setenv("FLOW_OIDC_ISSUER", "")
	header := b64url([]byte(`{"alg":"HS256","typ":"JWT"}`))
	claims, _ := json.Marshal(map[string]any{
		"email": email, "sub": "audit", "exp": time.Now().Add(time.Hour).Unix(),
	})
	payload := b64url(claims)
	mac := hmac.New(sha256.New, []byte(secretOIDC))
	mac.Write([]byte(header + "." + payload))
	sig := b64url(mac.Sum(nil))
	do("oidc login", "", "POST", "/v1/auth/oidc", map[string]any{
		"id_token": header + "." + payload + "." + sig,
	}, http.StatusOK)

	// Switch organization: create a second org, then switch back.
	code, org, raw := do("second organization", token, "POST", "/v1/organizations", map[string]any{
		"name": "Misc Second", "country": "GM", "currency": "GMD",
	}, http.StatusCreated)
	if code == 201 && jstr(org, "id") == "" {
		fail("second org id missing: %s", trunc(raw, 160))
	}
	do("switch organization", token, "POST", "/v1/auth/switch-org", map[string]any{
		"tenant_id": tid,
	}, http.StatusOK)

	// Password reset last: it revokes the current session tokens.
	resetRaw, resetHash, _ := auth.NewToken()
	if err := e.execAs(tid, owner, `
		insert into auth_tokens (user_id, kind, token_hash, expires_at)
		values ($1,'password_reset',$2,now()+interval '1 hour')`, owner, resetHash); err != nil {
		fail("insert reset token: %v", err)
	} else {
		do("password reset", "", "POST", "/v1/auth/reset", map[string]any{
			"token": resetRaw, "password": "NewAuditPass123!",
		}, http.StatusOK)
	}

	if len(failures) > 0 {
		return fmt.Errorf("%d misc checks failed", len(failures))
	}
	return nil
}

func b64url(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}
