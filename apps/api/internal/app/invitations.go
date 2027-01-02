package app

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/auth"
	"xeem/api/internal/httpx"
	"xeem/api/internal/outbox"
	"xeem/api/internal/quota"
)

type InvitationView struct {
	ID            string `json:"id"`
	Email         string `json:"email,omitempty"`
	Kind          string `json:"kind"`
	RoleKey       string `json:"role_key"`
	RoleLabel     string `json:"role_label"`
	Status        string `json:"status"`
	MaxUses       int    `json:"max_uses"`
	Uses          int    `json:"uses"`
	ExpiresAt     string `json:"expires_at"`
	CreatedAt     string `json:"created_at"`
	InvitedByName string `json:"invited_by_name,omitempty"`
	InvitedByID   string `json:"invited_by,omitempty"`
	InviteURL     string `json:"invite_url,omitempty"`
}

type InviteInput struct {
	Email         string `json:"email"`
	Role          string `json:"role"`
	Kind          string `json:"kind"`
	ExpiresInDays int    `json:"expires_in_days"`
	MaxUses       int    `json:"max_uses"`
}

type InviteAcceptResult struct {
	AuthOutput
	Joined     bool `json:"joined"`
	NewAccount bool `json:"new_account"`
}

func validEmail(email string) bool {
	if email == "" || len(email) > 254 || !strings.Contains(email, "@") {
		return false
	}
	_, err := mail.ParseAddress(email)
	return err == nil
}

func (s *Service) inviteURL(raw string) string {
	return strings.TrimRight(s.Cfg.AppURL, "/") + "/invite/" + raw
}

func roleLabelTx(ctx context.Context, tx pgx.Tx, tenantID, key string) string {
	var label string
	if err := tx.QueryRow(ctx, `select name from org_roles where tenant_id=$1 and key=$2`, tenantID, key).Scan(&label); err == nil && label != "" {
		return label
	}
	if r, ok := DefaultRoleMap[key]; ok {
		return r.Name
	}
	return key
}

func (s *Service) enqueueInviteMail(ctx context.Context, tx pgx.Tx, tenantID, to, orgName, inviterName, roleLabel, link string) error {
	if to == "" {
		return nil
	}
	return outbox.Enqueue(ctx, tx, tenantID, "email", map[string]any{
		"to":      to,
		"subject": inviterName + " invited you to " + orgName + " on Xeem",
		"body": fmt.Sprintf("%s invited you to join %s on Xeem as %s.\n\nAccept or decline here: %s\n\nThis link expires in 7 days. If you were not invited, ignore this message.",
			inviterName, orgName, roleLabel, link),
	}, "")
}

// CreateInvitation creates an email invitation or a shareable invitation link.
func (s *Service) CreateInvitation(ctx context.Context, in InviteInput) (InvitationView, error) {
	if err := httpx.RequirePermission(ctx, "members.invite"); err != nil {
		return InvitationView{}, err
	}
	return s.createInvitation(ctx, in)
}

func (s *Service) createInvitation(ctx context.Context, in InviteInput) (InvitationView, error) {
	tid := httpx.TenantID(ctx)
	uid := httpx.UserID(ctx)
	email := strings.ToLower(strings.TrimSpace(in.Email))
	kind := strings.TrimSpace(in.Kind)
	if kind == "" {
		if email != "" {
			kind = "email"
		} else {
			kind = "link"
		}
	}
	if kind != "email" && kind != "link" {
		return InvitationView{}, httpx.BadRequest("invitation kind must be email or link")
	}
	if kind == "email" && !validEmail(email) {
		return InvitationView{}, httpx.BadRequest("a valid email is required for an email invitation")
	}
	if kind == "link" {
		email = ""
	}
	days := in.ExpiresInDays
	if days == 0 {
		days = 7
	}
	if days < 1 || days > 90 {
		return InvitationView{}, httpx.BadRequest("expiry must be between 1 and 90 days")
	}
	maxUses := 1
	if kind == "link" {
		maxUses = in.MaxUses
		if maxUses == 0 {
			maxUses = 10
		}
		if maxUses < 1 || maxUses > 500 {
			return InvitationView{}, httpx.BadRequest("link use count must be between 1 and 500")
		}
	}
	role := strings.TrimSpace(in.Role)
	if role == "" {
		role = "employee"
	}
	raw, hash, err := auth.NewToken()
	if err != nil {
		return InvitationView{}, httpx.Internal("token failed")
	}
	link := s.inviteURL(raw)
	var out InvitationView
	err = s.Store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
		if _, _, ok, err := roleExists(ctx, tx, tid, role); err != nil {
			return err
		} else if !ok {
			return httpx.BadRequest("role not found")
		}
		// Quota: refuse when one more person would pass the member cap.
		if err := quota.CheckMembers(ctx, tx, tid, 1); err != nil {
			return err
		}
		var orgName, inviterName string
		_ = tx.QueryRow(ctx, `select name from tenants where id=$1`, tid).Scan(&orgName)
		_ = tx.QueryRow(ctx, `select coalesce(name,'') from users where id=$1`, uid).Scan(&inviterName)
		if inviterName == "" {
			inviterName = "An administrator"
		}
		if kind == "email" {
			var existing string
			err := tx.QueryRow(ctx, `
				select m.status from memberships m join users u on u.id=m.user_id
				where m.tenant_id=$1 and lower(u.email)=$2`, tid, email).Scan(&existing)
			if err == nil && existing == "active" {
				return httpx.Conflict("that email is already a member of this organization")
			}
			// New invitation replaces older pending ones for the same email.
			_, _ = tx.Exec(ctx, `update invitations set status='revoked' where tenant_id=$1 and kind='email' and lower(email)=$2 and status='pending'`, tid, email)
		}
		var id, expires string
		if err := tx.QueryRow(ctx, `
			insert into invitations (tenant_id, email, kind, role_key, token_hash, max_uses, expires_at, invited_by)
			values ($1, nullif($2,''), $3, $4, $5, $6, now()+($7 || ' days')::interval, $8)
			returning id::text, expires_at::text`,
			tid, email, kind, role, hash, maxUses, fmt.Sprintf("%d", days), uid).Scan(&id, &expires); err != nil {
			return err
		}
		label := roleLabelTx(ctx, tx, tid, role)
		out = InvitationView{ID: id, Email: email, Kind: kind, RoleKey: role, RoleLabel: label,
			Status: "pending", MaxUses: maxUses, Uses: 0, ExpiresAt: expires, InvitedByName: inviterName,
			InvitedByID: uid, InviteURL: link}
		if err := s.enqueueInviteMail(ctx, tx, tid, email, orgName, inviterName, label, link); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "invitation.create", "invitation", id, nil,
			map[string]any{"kind": kind, "email": email, "role": role, "expires_at": expires})
	})
	if err != nil {
		return InvitationView{}, err
	}
	return out, nil
}

// ListInvitations lists invitations in the active organization. It first
// marks pending rows past their expiry as expired.
func (s *Service) ListInvitations(ctx context.Context) ([]InvitationView, error) {
	if err := requireAny(ctx, "members.read", "members.invite"); err != nil {
		return nil, err
	}
	tid := httpx.TenantID(ctx)
	uid := httpx.UserID(ctx)
	out := []InvitationView{}
	err := s.Store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
		_, _ = tx.Exec(ctx, `update invitations set status='expired' where tenant_id=$1 and status='pending' and expires_at <= now()`, tid)
		rows, err := tx.Query(ctx, `
			select i.id::text, coalesce(i.email,''), i.kind, i.role_key, coalesce(r.name, i.role_key),
			  i.status, i.max_uses, i.uses, i.expires_at::text, i.created_at::text,
			  coalesce(u.name,''), coalesce(u.email,'')
			from invitations i
			left join org_roles r on r.tenant_id=i.tenant_id and r.key=i.role_key
			left join users u on u.id=i.invited_by
			where i.tenant_id=$1 order by i.created_at desc limit 250`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v InvitationView
			var inviterEmail string
			if err := rows.Scan(&v.ID, &v.Email, &v.Kind, &v.RoleKey, &v.RoleLabel, &v.Status,
				&v.MaxUses, &v.Uses, &v.ExpiresAt, &v.CreatedAt, &v.InvitedByName, &inviterEmail); err != nil {
				return err
			}
			if v.InvitedByName == "" {
				v.InvitedByName = inviterEmail
			}
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// ResendInvitation rotates the token and extends the expiry. It returns a
// fresh invite link for both email and link invitations.
func (s *Service) ResendInvitation(ctx context.Context, id string) (InvitationView, error) {
	if err := httpx.RequirePermission(ctx, "members.invite"); err != nil {
		return InvitationView{}, err
	}
	tid := httpx.TenantID(ctx)
	uid := httpx.UserID(ctx)
	raw, hash, err := auth.NewToken()
	if err != nil {
		return InvitationView{}, httpx.Internal("token failed")
	}
	link := s.inviteURL(raw)
	var out InvitationView
	err = s.Store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
		_, _ = tx.Exec(ctx, `update invitations set status='expired' where tenant_id=$1 and status='pending' and expires_at <= now()`, tid)
		var kind, role, status, email, expires string
		var maxUses, uses int
		qerr := tx.QueryRow(ctx, `
			select coalesce(email,''), kind, role_key, status, max_uses, uses, expires_at::text
			from invitations where id=$1 and tenant_id=$2 for update`, id, tid).
			Scan(&email, &kind, &role, &status, &maxUses, &uses, &expires)
		if qerr != nil {
			if errors.Is(qerr, pgx.ErrNoRows) {
				return httpx.NotFound("invitation not found")
			}
			return qerr
		}
		if status != "pending" {
			return httpx.Conflict("only pending invitations can be resent")
		}
		newUses := uses
		if kind == "link" {
			newUses = 0
		}
		if err := tx.QueryRow(ctx, `
			update invitations set token_hash=$3, status='pending', uses=$4,
			  expires_at=now()+interval '7 days', updated_at=now()
			where id=$1 and tenant_id=$2 returning expires_at::text`,
			id, tid, hash, newUses).Scan(&expires); err != nil {
			return err
		}
		label := roleLabelTx(ctx, tx, tid, role)
		var inviterName, orgName string
		_ = tx.QueryRow(ctx, `select coalesce(name,'') from users where id=$1`, uid).Scan(&inviterName)
		_ = tx.QueryRow(ctx, `select name from tenants where id=$1`, tid).Scan(&orgName)
		if inviterName == "" {
			inviterName = "An administrator"
		}
		out = InvitationView{ID: id, Email: email, Kind: kind, RoleKey: role, RoleLabel: label,
			Status: "pending", MaxUses: maxUses, Uses: newUses, ExpiresAt: expires, InvitedByName: inviterName,
			InvitedByID: uid, InviteURL: link}
		if kind == "email" && email != "" {
			if err := s.enqueueInviteMail(ctx, tx, tid, email, orgName, inviterName, label, link); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tid, "invitation.resend", "invitation", id, nil, map[string]any{"expires_at": expires})
	})
	if err != nil {
		return InvitationView{}, err
	}
	return out, nil
}

// RevokeInvitation cancels a pending invitation.
func (s *Service) RevokeInvitation(ctx context.Context, id string) error {
	if err := httpx.RequirePermission(ctx, "members.invite"); err != nil {
		return err
	}
	tid := httpx.TenantID(ctx)
	return s.Store.WithTenant(ctx, tid, httpx.UserID(ctx), func(tx pgx.Tx) error {
		ct, err := tx.Exec(ctx, `update invitations set status='revoked' where id=$1 and tenant_id=$2 and status='pending'`, id, tid)
		if err != nil {
			return err
		}
		if ct.RowsAffected() == 0 {
			return httpx.NotFound("pending invitation not found")
		}
		return audit.Write(ctx, tx, tid, "invitation.revoke", "invitation", id, nil, nil)
	})
}

// InvitationPreview is the public view of an invitation token. It does not
// reveal the token hash or any member list.
type InvitationPreview struct {
	OrgName       string `json:"org_name"`
	OrgType       string `json:"org_type"`
	Email         string `json:"email,omitempty"`
	Kind          string `json:"kind"`
	RoleKey       string `json:"role_key"`
	RoleLabel     string `json:"role_label"`
	Status        string `json:"status"`
	ExpiresAt     string `json:"expires_at"`
	AccountExists bool   `json:"account_exists"`
}

func (s *Service) lookupInviteTx(ctx context.Context, tx pgx.Tx, token string) (id, tenantID, email, kind, role, status, orgName, orgType, roleLabel, expires string, maxUses, uses int, err error) {
	hash := auth.HashToken(token)
	if _, err = tx.Exec(ctx, `select set_config('app.invite_token', $1, true)`, hash); err != nil {
		return
	}
	qerr := tx.QueryRow(ctx, `
		select id::text, tenant_id::text, coalesce(email,''), kind, role_key, status, expires_at::text, max_uses, uses
		from invitations where token_hash=$1 for update`, hash).
		Scan(&id, &tenantID, &email, &kind, &role, &status, &expires, &maxUses, &uses)
	if qerr != nil {
		if errors.Is(qerr, pgx.ErrNoRows) {
			err = httpx.NotFound("invitation not found")
		} else {
			err = qerr
		}
		return
	}
	if _, err = tx.Exec(ctx, `select set_config('app.tenant_id', $1, true)`, tenantID); err != nil {
		return
	}
	_ = tx.QueryRow(ctx, `select name, org_type from tenants where id=$1`, tenantID).Scan(&orgName, &orgType)
	roleLabel = roleLabelTx(ctx, tx, tenantID, role)
	if status == "pending" {
		var expired bool
		_ = tx.QueryRow(ctx, `select expires_at <= now() from invitations where id=$1`, id).Scan(&expired)
		if expired {
			status = "expired"
			_, _ = tx.Exec(ctx, `update invitations set status='expired' where id=$1 and status='pending'`, id)
		}
	}
	return
}

// PreviewInvitation returns public details for an invitation link.
func (s *Service) PreviewInvitation(ctx context.Context, token string) (InvitationPreview, error) {
	var out InvitationPreview
	if strings.TrimSpace(token) == "" {
		return out, httpx.NotFound("invitation not found")
	}
	err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		_, _, email, kind, role, status, orgName, orgType, roleLabel, expires, _, _, lerr := s.lookupInviteTx(ctx, tx, token)
		if lerr != nil {
			return lerr
		}
		if status != "pending" {
			return httpx.Conflict("this invitation is no longer active")
		}
		out = InvitationPreview{OrgName: orgName, OrgType: orgType, Email: email, Kind: kind,
			RoleKey: role, RoleLabel: roleLabel, Status: status, ExpiresAt: expires}
		if email != "" {
			var uid string
			if err := tx.QueryRow(ctx, `select id::text from users where lower(email)=$1`, strings.ToLower(email)).Scan(&uid); err == nil && uid != "" {
				out.AccountExists = true
			}
		}
		return nil
	})
	return out, err
}

// DeclineInvitation marks a pending invitation declined from its token.
func (s *Service) DeclineInvitation(ctx context.Context, token string) error {
	if strings.TrimSpace(token) == "" {
		return httpx.NotFound("invitation not found")
	}
	return s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		id, tenantID, _, _, _, status, _, _, _, _, _, _, lerr := s.lookupInviteTx(ctx, tx, token)
		if lerr != nil {
			return lerr
		}
		if status != "pending" {
			return httpx.Conflict("this invitation is " + status)
		}
		if _, err := tx.Exec(ctx, `update invitations set status='declined' where id=$1 and status='pending'`, id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tenantID, "invitation.decline", "invitation", id, nil, nil)
	})
}

// SessionUserFromBearer returns the account behind a valid session token,
// even when the account has no active organization membership yet. Used by
// the public invitation acceptance endpoint.
func (s *Service) SessionUserFromBearer(ctx context.Context, raw string) (userID, email, name string, ok bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.HasPrefix(raw, "xeem_sk_") || strings.HasPrefix(raw, "flow_sk_") {
		return "", "", "", false
	}
	hash := auth.HashToken(raw)
	_ = s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `
			select u.id::text, coalesce(u.email,''), coalesce(u.name,'')
			from sessions s join users u on u.id=s.user_id
			where s.token_hash=$1 and s.revoked_at is null and s.expires_at > now() and s.kind='session'`, hash).Scan(&userID, &email, &name)
		if qerr == nil {
			ok = true
		}
		return nil
	})
	return
}

// AcceptInvitation adds the account to the organization, creating the
// account only when the email has no existing Xeem user. It never creates a
// duplicate account.
func (s *Service) AcceptInvitation(ctx context.Context, token, bearerToken, name, signupEmail, password string) (InviteAcceptResult, error) {
	if strings.TrimSpace(token) == "" {
		return InviteAcceptResult{}, httpx.NotFound("invitation not found")
	}
	sessionUserID, sessionEmail, sessionName, sessionOK := s.SessionUserFromBearer(ctx, bearerToken)
	var result InviteAcceptResult
	err := s.Store.WithUser(ctx, sessionUserID, func(tx pgx.Tx) error {
		id, tenantID, email, kind, role, status, _, _, rolesLabel, _, maxUses, uses, lerr := s.lookupInviteTx(ctx, tx, token)
		if lerr != nil {
			return lerr
		}
		if status == "expired" {
			return httpx.BadRequest("this invitation has expired. Ask for a new one.")
		}
		if status != "pending" {
			return httpx.Conflict("this invitation is no longer active")
		}
		if _, _, ok, err := roleExists(ctx, tx, tenantID, role); err != nil {
			return err
		} else if !ok {
			return httpx.Conflict("the invited role no longer exists. Ask for a new invitation.")
		}
		var uid, uemail, uname string
		newAccount := false
		if sessionOK {
			uid, uemail, uname = sessionUserID, sessionEmail, sessionName
			if email != "" && !strings.EqualFold(email, uemail) {
				return httpx.Forbidden("this invitation is for " + email + ". Sign in with that email to accept.")
			}
		} else {
			targetEmail := email
			if targetEmail == "" {
				targetEmail = strings.ToLower(strings.TrimSpace(signupEmail))
			}
			if !validEmail(targetEmail) {
				return httpx.BadRequest("a valid email is required")
			}
			var existingID string
			existingErr := tx.QueryRow(ctx, `select id::text from users where lower(email)=$1`, targetEmail).Scan(&existingID)
			if existingErr == nil && existingID != "" {
				return httpx.Conflict("you already have a Xeem account. Sign in to accept this invitation.")
			}
			if len(password) < 10 {
				return httpx.BadRequest("password must be at least 10 characters")
			}
			hash, err := auth.HashPassword(password)
			if err != nil {
				return httpx.Internal("hash failed")
			}
			uname = strings.TrimSpace(name)
			if uname == "" {
				uname = strings.Split(targetEmail, "@")[0]
			}
			uid, uemail = "", targetEmail
			if err := tx.QueryRow(ctx, `
				insert into users (email, name, password_hash) values ($1,$2,$3) returning id::text`,
				targetEmail, uname, hash).Scan(&uid); err != nil {
				return err
			}
			newAccount = true
		}
		// Membership state: active means already in; suspended/removed reactivate.
		var existingRole, existingStatus string
		mErr := tx.QueryRow(ctx, `select role, status from memberships where tenant_id=$1 and user_id=$2 for update`, tenantID, uid).Scan(&existingRole, &existingStatus)
		ctxActor := httpx.WithAuth(ctx, tenantID, uid, role, "user")
		if mErr == nil && existingStatus == "active" {
			return httpx.Conflict("you are already a member of this organization")
		}
		if mErr == nil {
			if _, err := tx.Exec(ctx, `update memberships set role=$3, status='active' where tenant_id=$1 and user_id=$2`, tenantID, uid, role); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `delete from membership_permissions where tenant_id=$1 and user_id=$2`, tenantID, uid); err != nil {
				return err
			}
			action := "member.rejoined"
			if existingStatus == "suspended" {
				action = "member.reactivated"
			}
			if err := audit.Write(ctxActor, tx, tenantID, action, "user", uid, map[string]any{"status": existingStatus}, map[string]any{"role": role, "status": "active"}); err != nil {
				return err
			}
		} else {
			// Quota: a join is one more person in the company.
			if err := quota.CheckMembers(ctx, tx, tenantID, 1); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `insert into memberships (tenant_id, user_id, role, status) values ($1,$2,$3,'active')`, tenantID, uid, role); err != nil {
				return err
			}
			if err := audit.Write(ctxActor, tx, tenantID, "member.join", "user", uid, nil, map[string]any{"role": role, "via": kind}); err != nil {
				return err
			}
		}
		// Give the new member a staff record so self-service tabs work.
		// Reuse an existing employee with the same email when present.
		var empID string
		if uemail != "" {
			_ = tx.QueryRow(ctx, `select id::text from employees where tenant_id=$1 and lower(coalesce(email,''))=lower($2) order by created_at asc limit 1`, tenantID, uemail).Scan(&empID)
		}
		if empID == "" {
			first, last := splitOwnerName(uname)
			if first == "" {
				first = "Member"
			}
			var leID string
			_ = tx.QueryRow(ctx, `select id::text from legal_entities where tenant_id=$1 and code='MAIN' limit 1`, tenantID).Scan(&leID)
			_ = tx.QueryRow(ctx, `
				insert into employees (tenant_id, first_name, last_name, email, status, start_date, legal_entity_id, custom_fields)
				values ($1,$2,$3,nullif($4,''),'active',current_date,nullif($5,'')::uuid,'{}'::jsonb)
				returning id`, tenantID, first, last, uemail, leID).Scan(&empID)
		}
		if empID != "" {
			_, _ = tx.Exec(ctx, `update memberships set employee_id=$1::uuid where tenant_id=$2 and user_id=$3 and employee_id is null`, empID, tenantID, uid)
		}

		newUses := uses + 1
		nextStatus := "pending"
		if kind == "email" || newUses >= maxUses {
			if kind == "email" {
				nextStatus = "accepted"
			} else {
				nextStatus = "exhausted"
			}
		}
		if _, err := tx.Exec(ctx, `
			update invitations set uses=$2, status=$3, accepted_by=$4, accepted_at=now(), updated_at=now()
			where id=$1`, id, newUses, nextStatus, uid); err != nil {
			return err
		}
		if err := audit.Write(ctxActor, tx, tenantID, "invitation.accept", "invitation", id, nil,
			map[string]any{"user_id": uid, "role": role, "new_account": newAccount}); err != nil {
			return err
		}
		result = InviteAcceptResult{AuthOutput: AuthOutput{UserID: uid, Email: uemail, TenantID: tenantID, Role: role},
			Joined: true, NewAccount: newAccount}
		if newAccount {
			rawTok, rawRef, err := issueSession(ctx, tx, uid, tenantID, "")
			if err != nil {
				return err
			}
			result.Token = rawTok
			result.Refresh = rawRef
			result.ExpiresAt = time.Now().Add(15 * time.Minute).Format(time.RFC3339)
		} else if bearerToken != "" {
			if err := setSessionFamilyTenant(ctx, tx, uid, auth.HashToken(bearerToken), tenantID); err != nil {
				return err
			}
			if s.Sessions != nil {
				s.Sessions.Forget(ctx, auth.HashToken(bearerToken))
			}
		}
		_ = rolesLabel
		_ = uname
		return nil
	})
	if err != nil {
		return InviteAcceptResult{}, err
	}
	return result, nil
}
