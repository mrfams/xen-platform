package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// auditAdminCore covers organization administration over real HTTP:
// invitations (create, preview, accept, decline, resend, revoke, delete,
// bulk), member lifecycle (list, role update, suspend, restore, remove),
// org roles, teams, API keys, and the remaining country pack install routes.

func inviteToken(u string) string {
	i := strings.LastIndex(u, "/invite/")
	if i < 0 {
		return ""
	}
	return strings.TrimSpace(u[i+len("/invite/"):])
}

func (e *env) auditAdminCore() error {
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
		if len(raw) > 0 && !json.Valid([]byte(raw)) && !strings.HasPrefix(raw, "%PDF") {
			fail("%s returned invalid JSON: %s", label, trunc(raw, 160))
		}
		return code, raw
	}

	uniq := e.uniq()
	orgName := "Admin Core Co " + uniq
	nameGiven := "Admin Core"
	tid, _, token, err := e.newOrgLogin(nameGiven, "GM", "GMD")
	if err != nil {
		return fmt.Errorf("org signup: %w", err)
	}
	_ = orgName

	// Remaining pack install routes: every pack must report 200 and its name.
	for slug, want := range map[string]string{
		"us": "us-2024", "uk": "uk-2024", "ke": "ke-2026", "ng": "ng-2026", "tz": "tz-2026",
	} {
		code, raw := e.doHTTP(token, "POST", "/v1/packs/"+slug+"/install", "{}")
		if code != http.StatusOK || !strings.Contains(raw, `"pack":"`+want+`"`) {
			fail("pack %s install status=%d body=%s; want 200 %s", slug, code, trunc(raw, 160), want)
		}
	}

	// Invitation accept xeem: create -> list -> preview -> accept -> member.
	emailA := fmt.Sprintf("audit-invite-a-%s@example.test", uniq)
	code, raw := call("invite create", token, "POST", "/v1/invitations",
		fmt.Sprintf(`{"email":%q,"role":"employee"}`, emailA), http.StatusCreated)
	inv := decodeAny(raw)
	idA, urlA := jstr(inv, "id"), jstr(inv, "invite_url")
	tokA := inviteToken(urlA)
	if idA == "" || tokA == "" {
		return fmt.Errorf("invite create returned no id or token: %s", trunc(raw, 200))
	}
	code, raw = call("invitations list", token, "GET", "/v1/invitations", "", http.StatusOK)
	if code == 200 && (!strings.Contains(raw, emailA) || !strings.Contains(raw, idA)) {
		fail("invitations list missing %s/%s: %s", emailA, idA, trunc(raw, 200))
	}
	code, raw = call("invite preview", "", "GET", "/v1/invite/"+tokA, "", http.StatusOK)
	if code == 200 && (!strings.Contains(raw, emailA) || !strings.Contains(raw, "Admin Core")) {
		fail("invite preview wrong content: %s", trunc(raw, 200))
	}
	code, raw = call("invite accept", "", "POST", "/v1/invite/"+tokA+"/accept",
		fmt.Sprintf(`{"name":"Invited Person","email":%q,"password":"InvitePass123!"}`, emailA), http.StatusOK)
	accepted := decodeAny(raw)
	invitedID := jstr(accepted, "user_id")
	if code == 200 && (jstr(accepted, "tenant_id") != tid || !strings.Contains(raw, `"joined":true`) || invitedID == "") {
		fail("invite accept wrong result: %s", trunc(raw, 200))
	}

	// Member lifecycle on the accepted person.
	code, raw = call("members list", token, "GET", "/v1/members", "", http.StatusOK)
	if code == 200 && (!strings.Contains(raw, emailA) || !strings.Contains(raw, invitedID)) {
		fail("members list missing accepted invite: %s", trunc(raw, 200))
	}
	if invitedID != "" {
		call("member role update", token, "PATCH", "/v1/members/"+invitedID, `{"role":"manager"}`, http.StatusOK)
		code, raw = call("members list after promote", token, "GET", "/v1/members", "", http.StatusOK)
		if code == 200 && !strings.Contains(raw, `"role":"manager"`) {
			fail("member role not updated to manager: %s", trunc(raw, 200))
		}
		call("member suspend", token, "POST", "/v1/members/"+invitedID+"/suspend", "{}", http.StatusOK)
		call("member restore", token, "POST", "/v1/members/"+invitedID+"/restore", "{}", http.StatusOK)
		call("member remove", token, "DELETE", "/v1/members/"+invitedID, "", http.StatusOK)
		code, raw = call("members list after remove", token, "GET", "/v1/members", "", http.StatusOK)
		if code == 200 && !strings.Contains(raw, `"status":"removed"`) {
			fail("members list missing removed status: %s", trunc(raw, 200))
		}
	}

	// Decline flow.
	emailB := fmt.Sprintf("audit-invite-b-%s@example.test", uniq)
	code, raw = call("invite B create", token, "POST", "/v1/invitations",
		fmt.Sprintf(`{"email":%q,"role":"employee"}`, emailB), http.StatusCreated)
	tokB := inviteToken(jstr(decodeAny(raw), "invite_url"))
	if tokB != "" {
		call("invite decline", "", "POST", "/v1/invite/"+tokB+"/decline", "{}", http.StatusOK)
		code, raw = call("invitations list after decline", token, "GET", "/v1/invitations", "", http.StatusOK)
		if code == 200 && !strings.Contains(raw, `"status":"declined"`) {
			fail("invitations list missing declined status: %s", trunc(raw, 200))
		}
	}

	// Resend rotates the token, then revoke kills it.
	emailC := fmt.Sprintf("audit-invite-c-%s@example.test", uniq)
	code, raw = call("invite C create", token, "POST", "/v1/invitations",
		fmt.Sprintf(`{"email":%q,"role":"employee"}`, emailC), http.StatusCreated)
	invC := decodeAny(raw)
	idC, tokC := jstr(invC, "id"), inviteToken(jstr(invC, "invite_url"))
	code, raw = call("invite resend", token, "POST", "/v1/invitations/"+idC+"/resend", "{}", http.StatusOK)
	tokC2 := inviteToken(jstr(decodeAny(raw), "invite_url"))
	if code == 200 && (tokC2 == "" || tokC2 == tokC) {
		fail("resend did not rotate token: old=%q new=%q", tokC, tokC2)
	}
	call("invite revoke", token, "POST", "/v1/invitations/"+idC+"/revoke", "{}", http.StatusOK)
	if tokC2 != "" {
		code, _ = e.doHTTP("", "GET", "/v1/invite/"+tokC2, "")
		if code < 400 || code >= 500 {
			fail("revoked invite preview status=%d; want 4xx", code)
		}
	}

	// Delete route on a fresh invitation.
	emailD := fmt.Sprintf("audit-invite-d-%s@example.test", uniq)
	code, raw = call("invite D create", token, "POST", "/v1/invitations",
		fmt.Sprintf(`{"email":%q,"role":"employee"}`, emailD), http.StatusCreated)
	idD := jstr(decodeAny(raw), "id")
	call("invite delete", token, "DELETE", "/v1/invitations/"+idD, "", http.StatusOK)

	// Bulk invitation.
	emailE := fmt.Sprintf("audit-invite-e-%s@example.test", uniq)
	code, raw = call("invite bulk", token, "POST", "/v1/invitations/bulk",
		fmt.Sprintf(`{"emails":[%q],"role":"employee"}`, emailE), http.StatusOK)
	if code == 200 && (!strings.Contains(raw, `"sent":1`) || !strings.Contains(raw, `"total":1`)) {
		fail("bulk invite want sent=1 total=1: %s", trunc(raw, 200))
	}

	// Org roles: create, patch, delete with exact list checks.
	code, raw = call("org roles list", token, "GET", "/v1/org/roles", "", http.StatusOK)
	roleName := "Audit Role " + uniq
	code, raw = call("org role create", token, "POST", "/v1/org/roles",
		fmt.Sprintf(`{"name":%q,"description":"before","base_role":"employee","permissions":["people.read"]}`, roleName), http.StatusCreated)
	roleKey := jstr(decodeAny(raw), "key")
	if code == 201 && roleKey == "" {
		fail("role create returned no key: %s", trunc(raw, 160))
	}
	if roleKey != "" {
		call("org role patch", token, "PATCH", "/v1/org/roles/"+roleKey, `{"description":"after"}`, http.StatusOK)
		code, raw = call("org roles list after patch", token, "GET", "/v1/org/roles", "", http.StatusOK)
		if code == 200 && (!strings.Contains(raw, roleName) || !strings.Contains(raw, `"description":"after"`)) {
			fail("role list missing patched role: %s", trunc(raw, 240))
		}
		call("org role delete", token, "DELETE", "/v1/org/roles/"+roleKey, "", http.StatusOK)
		code, raw = call("org roles list after delete", token, "GET", "/v1/org/roles", "", http.StatusOK)
		if code == 200 && strings.Contains(raw, `"key":"`+roleKey+`"`) {
			fail("deleted role still listed: %s", trunc(raw, 200))
		}
	}
	call("org assignments", token, "GET", "/v1/org/assignments", "", http.StatusOK)

	// Teams: create, list, delete.
	call("teams list", token, "GET", "/v1/teams", "", http.StatusOK)
	code, raw = call("team create", token, "POST", "/v1/teams", `{"name":"Audit Team","code":"AUDIT"}`, http.StatusCreated)
	teamID := jstr(decodeAny(raw), "id")
	if code == 201 {
		code, raw = call("teams list after create", token, "GET", "/v1/teams", "", http.StatusOK)
		if code == 200 && !strings.Contains(raw, "Audit Team") {
			fail("teams list missing new team: %s", trunc(raw, 160))
		}
		call("team delete", token, "DELETE", "/v1/teams/"+teamID, "", http.StatusOK)
		code, raw = call("teams list after delete", token, "GET", "/v1/teams", "", http.StatusOK)
		if code == 200 && strings.Contains(raw, "Audit Team") {
			fail("deleted team still listed: %s", trunc(raw, 160))
		}
	}

	// API keys: create returns secret once; list hides it; revoke kills it.
	call("api-keys list", token, "GET", "/v1/api-keys", "", http.StatusOK)
	code, raw = call("api-key create", token, "POST", "/v1/api-keys", `{"name":"Audit Key","scopes":["people.read"]}`, http.StatusCreated)
	keyID, keyRaw := jstr(decodeAny(raw), "id"), jstr(decodeAny(raw), "key")
	if code == 201 && (keyID == "" || keyRaw == "") {
		fail("api-key create returned no id or key: %s", trunc(raw, 160))
	}
	if keyID != "" {
		code, raw = call("api-keys list after create", token, "GET", "/v1/api-keys", "", http.StatusOK)
		if code == 200 && (!strings.Contains(raw, "Audit Key") || (keyRaw != "" && strings.Contains(raw, keyRaw))) {
			fail("api-keys list missing name or leaked raw key: %s", trunc(raw, 200))
		}
		call("api-key revoke", token, "POST", "/v1/api-keys/"+keyID+"/revoke", "{}", http.StatusOK)
	}

	if len(failures) > 0 {
		return fmt.Errorf("%d admin core checks failed", len(failures))
	}
	return nil
}
