package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"flow/api/internal/audit"
	"flow/api/internal/auth"
	"flow/api/internal/httpx"
	"flow/api/internal/outbox"
)

// RoleView is one role with its permission bundle.
type RoleView struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Rank        int      `json:"rank"`
	IsSystem    bool     `json:"is_system"`
	Permissions []string `json:"permissions"`
	MemberCount int      `json:"member_count"`
}

type RoleInput struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	BaseRole    string   `json:"base_role"`
	Permissions []string `json:"permissions"`
}

type RoleUpdateInput struct {
	Name        *string   `json:"name"`
	Description *string   `json:"description"`
	Permissions *[]string `json:"permissions"`
}

func validatePermissions(list []string) ([]string, error) {
	seen := map[string]bool{}
	out := []string{}
	for _, p := range list {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if !IsValidPermission(p) {
			return nil, httpx.BadRequest("unknown permission: " + p)
		}
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out, nil
}

// ListRoles returns roles, their permission bundles, the permission catalog,
// and whether the caller can manage them.
func (s *Service) ListRoles(ctx context.Context) (map[string]any, error) {
	if err := httpx.RequirePermission(ctx, "org.read"); err != nil {
		return nil, err
	}
	tid := httpx.TenantID(ctx)
	roles := []RoleView{}
	err := s.Store.WithTenant(ctx, tid, httpx.UserID(ctx), func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select r.key, r.name, r.description, r.rank, r.is_system,
			  (select count(*) from memberships m where m.tenant_id=r.tenant_id and m.role=r.key and m.status='active')
			from org_roles r where r.tenant_id=$1 order by r.rank desc, r.name`, tid)
		if err != nil {
			return err
		}
		idx := map[string]int{}
		for rows.Next() {
			var r RoleView
			if err := rows.Scan(&r.Key, &r.Name, &r.Description, &r.Rank, &r.IsSystem, &r.MemberCount); err != nil {
				rows.Close()
				return err
			}
			r.Permissions = []string{}
			idx[r.Key] = len(roles)
			roles = append(roles, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		pr, err := tx.Query(ctx, `select role_key, permission from role_permissions where tenant_id=$1 order by permission`, tid)
		if err != nil {
			return err
		}
		defer pr.Close()
		for pr.Next() {
			var key, perm string
			if err := pr.Scan(&key, &perm); err != nil {
				return err
			}
			if i, ok := idx[key]; ok {
				roles[i].Permissions = append(roles[i].Permissions, perm)
			}
		}
		return pr.Err()
	})
	if err != nil {
		return nil, err
	}
	for i := range roles {
		if roles[i].Key == "owner" {
			roles[i].Permissions = keysAll()
		}
	}
	return map[string]any{
		"roles":       roles,
		"permissions": PermissionCatalog,
		"can_manage":  httpx.HasPermission(ctx, "roles.manage"),
	}, nil
}

// CreateRole adds a custom role with its own permission bundle. Custom
// roles are organization data, not code.
func (s *Service) CreateRole(ctx context.Context, in RoleInput) (RoleView, error) {
	if err := httpx.RequirePermission(ctx, "roles.manage"); err != nil {
		return RoleView{}, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return RoleView{}, httpx.BadRequest("role name required")
	}
	if len(name) > 60 || len(in.Description) > 300 {
		return RoleView{}, httpx.BadRequest("role name or description is too long")
	}
	key := auth.Slugify(name)
	if key == "" || key == "company" {
		key = "role-" + randomSuffix()
	}
	if len(key) > 48 {
		key = key[:48]
	}
	if _, system := DefaultRoleMap[key]; system {
		return RoleView{}, httpx.Conflict("that role name is reserved; choose another name")
	}
	base := strings.TrimSpace(in.BaseRole)
	if base == "" {
		base = "employee"
	}
	baseRank := 2
	if r, ok := DefaultRoleMap[base]; ok {
		baseRank = r.Rank
	} else {
		return RoleView{}, httpx.BadRequest("base role is not valid")
	}
	var perms []string
	if in.Permissions != nil {
		v, err := validatePermissions(in.Permissions)
		if err != nil {
			return RoleView{}, err
		}
		perms = v
	} else {
		for _, r := range DefaultRoles {
			if r.Key == base {
				perms = r.Permissions
				break
			}
		}
	}
	tid := httpx.TenantID(ctx)
	out := RoleView{Key: key, Name: name, Description: strings.TrimSpace(in.Description), Rank: baseRank, Permissions: perms}
	err := s.Store.WithTenant(ctx, tid, httpx.UserID(ctx), func(tx pgx.Tx) error {
		var one int
		if err := tx.QueryRow(ctx, `select 1 from org_roles where tenant_id=$1 and key=$2`, tid, key).Scan(&one); err == nil {
			return httpx.Conflict("a role with that name already exists")
		}
		if _, err := tx.Exec(ctx, `
			insert into org_roles (tenant_id, key, name, description, rank, is_system)
			values ($1,$2,$3,$4,$5,false)`, tid, key, name, out.Description, baseRank); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return httpx.Conflict("a role with that name already exists")
			}
			return err
		}
		for _, p := range perms {
			if _, err := tx.Exec(ctx, `insert into role_permissions (tenant_id, role_key, permission) values ($1,$2,$3)`, tid, key, p); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tid, "role.create", "role", key, nil, map[string]any{"name": name, "permissions": perms})
	})
	if err != nil {
		return RoleView{}, err
	}
	return out, nil
}

// UpdateRole changes a role description/name (custom only) and its permissions.
func (s *Service) UpdateRole(ctx context.Context, key string, in RoleUpdateInput) error {
	if err := httpx.RequirePermission(ctx, "roles.manage"); err != nil {
		return err
	}
	if key == "owner" && in.Permissions != nil {
		return httpx.BadRequest("the owner role always has every permission")
	}
	var perms []string
	var hasPerms bool
	if in.Permissions != nil {
		v, err := validatePermissions(*in.Permissions)
		if err != nil {
			return err
		}
		perms, hasPerms = v, true
	}
	tid := httpx.TenantID(ctx)
	return s.Store.WithTenant(ctx, tid, httpx.UserID(ctx), func(tx pgx.Tx) error {
		var name, description string
		var isSystem bool
		qerr := tx.QueryRow(ctx, `select name, description, is_system from org_roles where tenant_id=$1 and key=$2 for update`, tid, key).Scan(&name, &description, &isSystem)
		if qerr != nil {
			if errors.Is(qerr, pgx.ErrNoRows) {
				return httpx.NotFound("role not found")
			}
			return qerr
		}
		beforePerms := []string{}
		rows, err := tx.Query(ctx, `select permission from role_permissions where tenant_id=$1 and role_key=$2`, tid, key)
		if err != nil {
			return err
		}
		for rows.Next() {
			var p string
			if err := rows.Scan(&p); err != nil {
				rows.Close()
				return err
			}
			beforePerms = append(beforePerms, p)
		}
		rows.Close()
		newName, newDesc := name, description
		if in.Name != nil {
			n := strings.TrimSpace(*in.Name)
			if n == "" {
				return httpx.BadRequest("role name required")
			}
			if isSystem && n != name {
				return httpx.BadRequest("built-in role names cannot change; add a custom role instead")
			}
			if len(n) > 60 {
				return httpx.BadRequest("role name is too long")
			}
			newName = n
		}
		if in.Description != nil {
			if len(*in.Description) > 300 {
				return httpx.BadRequest("role description is too long")
			}
			newDesc = strings.TrimSpace(*in.Description)
		}
		if _, err := tx.Exec(ctx, `update org_roles set name=$3, description=$4 where tenant_id=$1 and key=$2`, tid, key, newName, newDesc); err != nil {
			return err
		}
		if hasPerms {
			if _, err := tx.Exec(ctx, `delete from role_permissions where tenant_id=$1 and role_key=$2`, tid, key); err != nil {
				return err
			}
			for _, p := range perms {
				if _, err := tx.Exec(ctx, `insert into role_permissions (tenant_id, role_key, permission) values ($1,$2,$3)`, tid, key, p); err != nil {
					return err
				}
			}
		}
		return audit.Write(ctx, tx, tid, "role.update", "role", key,
			map[string]any{"name": name, "permissions": beforePerms},
			map[string]any{"name": newName, "permissions": perms})
	})
}

// DeleteRole removes an unused custom role.
func (s *Service) DeleteRole(ctx context.Context, key string) error {
	if err := httpx.RequirePermission(ctx, "roles.manage"); err != nil {
		return err
	}
	tid := httpx.TenantID(ctx)
	return s.Store.WithTenant(ctx, tid, httpx.UserID(ctx), func(tx pgx.Tx) error {
		var isSystem bool
		qerr := tx.QueryRow(ctx, `select is_system from org_roles where tenant_id=$1 and key=$2`, tid, key).Scan(&isSystem)
		if qerr != nil {
			if errors.Is(qerr, pgx.ErrNoRows) {
				return httpx.NotFound("role not found")
			}
			return qerr
		}
		if isSystem {
			return httpx.BadRequest("built-in roles cannot be deleted")
		}
		var count int
		if err := tx.QueryRow(ctx, `select count(*) from memberships where tenant_id=$1 and role=$2 and status in ('active','suspended')`, tid, key).Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			return httpx.Conflict("this role is still assigned to members")
		}
		if _, err := tx.Exec(ctx, `delete from role_permissions where tenant_id=$1 and role_key=$2`, tid, key); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `delete from org_roles where tenant_id=$1 and key=$2`, tid, key); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "role.delete", "role", key, nil, nil)
	})
}

// MemberPerm is one per-member permission override.
type MemberPerm struct {
	Permission string `json:"permission"`
	Effect     string `json:"effect"`
}

type MemberUpdateInput struct {
	Role        *string       `json:"role"`
	Permissions *[]MemberPerm `json:"permissions"`
}

// ListMembers returns all memberships in the active organization including
// suspended and removed rows, with direct permission overrides.
func (s *Service) ListMembers(ctx context.Context) ([]map[string]any, error) {
	if err := requireAny(ctx, "members.read", "roles.manage", "members.invite", "members.manage"); err != nil {
		return nil, err
	}
	tid := httpx.TenantID(ctx)
	rows := []map[string]any{}
	err := s.Store.WithTenant(ctx, tid, httpx.UserID(ctx), func(tx pgx.Tx) error {
		r, err := tx.Query(ctx, `
			select m.user_id::text, coalesce(u.email,''), coalesce(u.name,''), m.role,
			  coalesce(ro.name, m.role), m.status, coalesce(m.employee_id::text,''), m.created_at::text
			from memberships m
			join users u on u.id = m.user_id
			left join org_roles ro on ro.tenant_id = m.tenant_id and ro.key = m.role
			where m.tenant_id=$1 order by
			  case m.status when 'active' then 0 when 'suspended' then 1 else 2 end,
			  m.created_at`, tid)
		if err != nil {
			return err
		}
		idx := map[string]int{}
		for r.Next() {
			var uid, email, name, role, roleLabel, status, empID, created string
			if err := r.Scan(&uid, &email, &name, &role, &roleLabel, &status, &empID, &created); err != nil {
				r.Close()
				return err
			}
			idx[uid] = len(rows)
			rows = append(rows, map[string]any{
				"user_id": uid, "email": email, "name": name, "role": role,
				"role_label": roleLabel, "status": status, "employee_id": empID,
				"created_at": created, "permissions": []map[string]string{},
				"is_owner": role == "owner",
			})
		}
		r.Close()
		if err := r.Err(); err != nil {
			return err
		}
		pr, err := tx.Query(ctx, `select user_id::text, permission, effect from membership_permissions where tenant_id=$1 order by permission`, tid)
		if err != nil {
			return err
		}
		defer pr.Close()
		for pr.Next() {
			var uid, perm, effect string
			if err := pr.Scan(&uid, &perm, &effect); err != nil {
				return err
			}
			if i, ok := idx[uid]; ok {
				arr := rows[i]["permissions"].([]map[string]string)
				rows[i]["permissions"] = append(arr, map[string]string{"permission": perm, "effect": effect})
			}
		}
		return pr.Err()
	})
	return rows, err
}

// UpdateMember changes a member's role and/or direct permission overrides.
func (s *Service) UpdateMember(ctx context.Context, userID string, in MemberUpdateInput) error {
	caller := httpx.UserID(ctx)
	tid := httpx.TenantID(ctx)
	if userID == "" {
		return httpx.BadRequest("member id required")
	}
	if in.Role != nil {
		if err := httpx.RequirePermission(ctx, "members.manage"); err != nil {
			return err
		}
	}
	if in.Permissions != nil {
		if err := httpx.RequirePermission(ctx, "roles.manage"); err != nil {
			return err
		}
	}
	if in.Role == nil && in.Permissions == nil {
		return httpx.BadRequest("nothing to update")
	}
	var newPerms []MemberPerm
	if in.Permissions != nil {
		seen := map[string]bool{}
		for _, p := range *in.Permissions {
			if !IsValidPermission(p.Permission) {
				return httpx.BadRequest("unknown permission: " + p.Permission)
			}
			if p.Effect != "allow" && p.Effect != "deny" {
				return httpx.BadRequest("effect must be allow or deny")
			}
			if seen[p.Permission] {
				return httpx.BadRequest("duplicate permission override")
			}
			seen[p.Permission] = true
			newPerms = append(newPerms, p)
		}
	}
	err := s.Store.WithTenant(ctx, tid, caller, func(tx pgx.Tx) error {
		var role, status string
		qerr := tx.QueryRow(ctx, `select role, status from memberships where tenant_id=$1 and user_id=$2 for update`, tid, userID).Scan(&role, &status)
		if qerr != nil {
			if errors.Is(qerr, pgx.ErrNoRows) {
				return httpx.NotFound("member not found")
			}
			return qerr
		}
		if status == "removed" {
			return httpx.BadRequest("this person was removed; invite them again to restore access")
		}
		if role == "owner" {
			return httpx.BadRequest("the owner role changes only through an ownership transfer")
		}
		if in.Role != nil {
			nextRole := strings.TrimSpace(*in.Role)
			if nextRole == "owner" {
				return httpx.BadRequest("use an ownership transfer to make another person owner")
			}
			if userID == caller {
				return httpx.BadRequest("you cannot change your own role; ask another admin")
			}
			if nextRole != role {
				_, _, ok, err := roleExists(ctx, tx, tid, nextRole)
				if err != nil {
					return err
				}
				if !ok {
					return httpx.BadRequest("role not found")
				}
				if _, err := tx.Exec(ctx, `update memberships set role=$3 where tenant_id=$1 and user_id=$2`, tid, userID, nextRole); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, `delete from membership_permissions where tenant_id=$1 and user_id=$2 and permission='owner'`, tid, userID); err != nil {
					return err
				}
				if err := audit.Write(ctx, tx, tid, "member.role_change", "user", userID, map[string]any{"role": role}, map[string]any{"role": nextRole}); err != nil {
					return err
				}
			}
		}
		if in.Permissions != nil {
			before := []map[string]string{}
			rows, err := tx.Query(ctx, `select permission, effect from membership_permissions where tenant_id=$1 and user_id=$2`, tid, userID)
			if err != nil {
				return err
			}
			for rows.Next() {
				var p, e string
				if err := rows.Scan(&p, &e); err != nil {
					rows.Close()
					return err
				}
				before = append(before, map[string]string{"permission": p, "effect": e})
			}
			rows.Close()
			if _, err := tx.Exec(ctx, `delete from membership_permissions where tenant_id=$1 and user_id=$2`, tid, userID); err != nil {
				return err
			}
			after := []map[string]string{}
			for _, p := range newPerms {
				if _, err := tx.Exec(ctx, `insert into membership_permissions (tenant_id, user_id, permission, effect) values ($1,$2,$3,$4)`, tid, userID, p.Permission, p.Effect); err != nil {
					return err
				}
				after = append(after, map[string]string{"permission": p.Permission, "effect": p.Effect})
			}
			if err := audit.Write(ctx, tx, tid, "member.permissions_set", "user", userID, map[string]any{"overrides": before}, map[string]any{"overrides": after}); err != nil {
				return err
			}
		}
		return nil
	})
	// A role or permission change must show on the next request, not after
	// the short cache TTL.
	if err == nil && s.Sessions != nil {
		s.Sessions.ForgetUser(ctx, userID)
	}
	return err
}

func (s *Service) setMemberStatus(ctx context.Context, userID, target string, allowedFrom ...string) error {
	if err := httpx.RequirePermission(ctx, "members.manage"); err != nil {
		return err
	}
	caller := httpx.UserID(ctx)
	tid := httpx.TenantID(ctx)
	if userID == caller {
		return httpx.BadRequest("you cannot change your own membership status")
	}
	err := s.Store.WithTenant(ctx, tid, caller, func(tx pgx.Tx) error {
		var role, status string
		qerr := tx.QueryRow(ctx, `select role, status from memberships where tenant_id=$1 and user_id=$2 for update`, tid, userID).Scan(&role, &status)
		if qerr != nil {
			if errors.Is(qerr, pgx.ErrNoRows) {
				return httpx.NotFound("member not found")
			}
			return qerr
		}
		if role == "owner" {
			return httpx.BadRequest("the owner cannot be suspended or removed; transfer ownership first")
		}
		ok := false
		for _, a := range allowedFrom {
			if status == a {
				ok = true
			}
		}
		if !ok {
			return httpx.Conflict("member status is " + status)
		}
		if _, err := tx.Exec(ctx, `update memberships set status=$3 where tenant_id=$1 and user_id=$2`, tid, userID, target); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "member.status_change", "user", userID, map[string]any{"status": status}, map[string]any{"status": target})
	})
	if err == nil && s.Sessions != nil {
		s.Sessions.ForgetUser(ctx, userID)
	}
	return err
}

func (s *Service) SuspendMember(ctx context.Context, userID string) error {
	return s.setMemberStatus(ctx, userID, "suspended", "active")
}

func (s *Service) RestoreMember(ctx context.Context, userID string) error {
	return s.setMemberStatus(ctx, userID, "active", "suspended")
}

func (s *Service) RemoveMember(ctx context.Context, userID string) error {
	// Removing clears any direct overrides so a later invitation starts clean.
	err := s.setMemberStatus(ctx, userID, "removed", "active", "suspended")
	if err != nil {
		return err
	}
	tid := httpx.TenantID(ctx)
	_ = s.Store.WithTenant(ctx, tid, httpx.UserID(ctx), func(tx pgx.Tx) error {
		_, _ = tx.Exec(ctx, `delete from membership_permissions where tenant_id=$1 and user_id=$2`, tid, userID)
		return nil
	})
	return nil
}

// ------------------------------------------------ ownership transfer

type OwnershipTransferView struct {
	ID         string `json:"id"`
	FromUserID string `json:"from_user_id"`
	FromName   string `json:"from_name"`
	FromEmail  string `json:"from_email"`
	ToUserID   string `json:"to_user_id"`
	ToName     string `json:"to_name"`
	ToEmail    string `json:"to_email"`
	Status     string `json:"status"`
	ExpiresAt  string `json:"expires_at"`
	CreatedAt  string `json:"created_at"`
	Incoming   bool   `json:"incoming"`
	Outgoing   bool   `json:"outgoing"`
}

// CreateOwnershipTransfer starts a controlled transfer to an active member.
func (s *Service) CreateOwnershipTransfer(ctx context.Context, toUserID string) (OwnershipTransferView, error) {
	if err := httpx.RequirePermission(ctx, "ownership.transfer"); err != nil {
		return OwnershipTransferView{}, err
	}
	from := httpx.UserID(ctx)
	tid := httpx.TenantID(ctx)
	if toUserID == "" {
		return OwnershipTransferView{}, httpx.BadRequest("choose a member")
	}
	if toUserID == from {
		return OwnershipTransferView{}, httpx.BadRequest("you already own this organization")
	}
	var out OwnershipTransferView
	err := s.Store.WithTenant(ctx, tid, from, func(tx pgx.Tx) error {
		var myRole, toRole, toStatus, toEmail, toName string
		if err := tx.QueryRow(ctx, `select role from memberships where tenant_id=$1 and user_id=$2 and status='active'`, tid, from).Scan(&myRole); err != nil || myRole != "owner" {
			return httpx.Forbidden("only the current owner can start a transfer")
		}
		if err := tx.QueryRow(ctx, `
			select m.role, m.status, coalesce(u.email,''), coalesce(u.name,'')
			from memberships m join users u on u.id=m.user_id
			where m.tenant_id=$1 and m.user_id=$2`, tid, toUserID).Scan(&toRole, &toStatus, &toEmail, &toName); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("member not found")
			}
			return err
		}
		if toStatus != "active" {
			return httpx.BadRequest("the new owner must be an active member")
		}
		if _, err := tx.Exec(ctx, `update ownership_transfers set status='expired' where tenant_id=$1 and status='pending' and expires_at <= now()`, tid); err != nil {
			return err
		}
		var id, expires string
		qerr := tx.QueryRow(ctx, `
			insert into ownership_transfers (tenant_id, from_user_id, to_user_id, expires_at)
			values ($1,$2,$3, now()+interval '7 days')
			returning id::text, expires_at::text`, tid, from, toUserID).Scan(&id, &expires)
		if qerr != nil {
			var pgErr *pgconn.PgError
			if errors.As(qerr, &pgErr) && pgErr.Code == "23505" {
				return httpx.Conflict("there is already a pending transfer for this organization")
			}
			return qerr
		}
		var fromEmail, fromName string
		_ = tx.QueryRow(ctx, `select coalesce(email,''), coalesce(name,'') from users where id=$1`, from).Scan(&fromEmail, &fromName)
		out = OwnershipTransferView{ID: id, FromUserID: from, FromName: fromName, FromEmail: fromEmail,
			ToUserID: toUserID, ToName: toName, ToEmail: toEmail, Status: "pending",
			ExpiresAt: expires, Incoming: false, Outgoing: true}
		var orgName string
		_ = tx.QueryRow(ctx, `select name from tenants where id=$1`, tid).Scan(&orgName)
		if err := audit.Write(ctx, tx, tid, "ownership.transfer_requested", "ownership_transfer", id,
			map[string]any{"to_user_id": toUserID}, nil); err != nil {
			return err
		}
		if toEmail != "" {
			link := strings.TrimRight(s.Cfg.AppURL, "/") + "/access"
			_ = outbox.Enqueue(ctx, tx, tid, "email", map[string]any{
				"to": toEmail, "subject": "Ownership transfer for " + orgName + " on Flow",
				"body": fmt.Sprintf("%s wants to transfer ownership of %s to you. Sign in and open Access to accept or decline: %s", fromName, orgName, link),
			}, "ownership:"+id)
		}
		return nil
	})
	return out, err
}

// ListOwnershipTransfers lists pending transfers the caller can see.
func (s *Service) ListOwnershipTransfers(ctx context.Context) ([]OwnershipTransferView, error) {
	if err := httpx.RequirePermission(ctx, "org.read"); err != nil {
		return nil, err
	}
	tid := httpx.TenantID(ctx)
	uid := httpx.UserID(ctx)
	out := []OwnershipTransferView{}
	err := s.Store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
		_, _ = tx.Exec(ctx, `update ownership_transfers set status='expired' where tenant_id=$1 and status='pending' and expires_at <= now()`, tid)
		all := httpx.HasPermission(ctx, "ownership.transfer")
		q := `
			select t.id::text, t.from_user_id::text, coalesce(fu.name,''), coalesce(fu.email,''),
			  t.to_user_id::text, coalesce(tu.name,''), coalesce(tu.email,''), t.status,
			  t.expires_at::text, t.created_at::text
			from ownership_transfers t
			join users fu on fu.id=t.from_user_id
			join users tu on tu.id=t.to_user_id
			where t.tenant_id=$1 and t.status='pending'`
		args := []any{tid}
		if !all {
			q += ` and t.to_user_id=$2`
			args = append(args, uid)
		}
		q += ` order by t.created_at desc`
		rows, err := tx.Query(ctx, q, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v OwnershipTransferView
			if err := rows.Scan(&v.ID, &v.FromUserID, &v.FromName, &v.FromEmail,
				&v.ToUserID, &v.ToName, &v.ToEmail, &v.Status, &v.ExpiresAt, &v.CreatedAt); err != nil {
				return err
			}
			v.Incoming = v.ToUserID == uid
			v.Outgoing = v.FromUserID == uid
			out = append(out, v)
		}
		return rows.Err()
	})
	return out, err
}

// AcceptOwnershipTransfer completes a two-step transfer. Only the named
// target can accept, and only while their membership is active.
func (s *Service) AcceptOwnershipTransfer(ctx context.Context, id string) error {
	uid := httpx.UserID(ctx)
	if uid == "" {
		return httpx.Unauthorized("sign in required")
	}
	return s.Store.WithUser(ctx, uid, func(tx pgx.Tx) error {
		var tid, fromUser, toUser, status string
		var expired bool
		qerr := tx.QueryRow(ctx, `
			select tenant_id::text, from_user_id::text, to_user_id::text, status, expires_at <= now()
			from ownership_transfers where id=$1 for update`, id).Scan(&tid, &fromUser, &toUser, &status, &expired)
		if qerr != nil {
			if errors.Is(qerr, pgx.ErrNoRows) {
				return httpx.NotFound("transfer not found")
			}
			return qerr
		}
		if toUser != uid {
			return httpx.Forbidden("this transfer is for another person")
		}
		if status != "pending" {
			return httpx.Conflict("this transfer is " + status)
		}
		if expired {
			_, _ = tx.Exec(ctx, `update ownership_transfers set status='expired' where id=$1`, id)
			return httpx.BadRequest("this transfer has expired")
		}
		if _, err := tx.Exec(ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tid, uid); err != nil {
			return err
		}
		var toRole, toStatus, fromRole string
		if err := tx.QueryRow(ctx, `select role, status from memberships where tenant_id=$1 and user_id=$2 for update`, tid, uid).Scan(&toRole, &toStatus); err != nil {
			return httpx.Forbidden("you are not a member of this organization")
		}
		if toStatus != "active" {
			return httpx.BadRequest("your membership must be active to accept")
		}
		if err := tx.QueryRow(ctx, `select role from memberships where tenant_id=$1 and user_id=$2 for update`, tid, fromUser).Scan(&fromRole); err != nil || fromRole != "owner" {
			return httpx.Conflict("the current owner has changed; ask for a new transfer")
		}
		if _, err := tx.Exec(ctx, `update memberships set role='admin' where tenant_id=$1 and user_id=$2`, tid, fromUser); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update memberships set role='owner' where tenant_id=$1 and user_id=$2`, tid, uid); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update ownership_transfers set status='accepted', accepted_at=now() where id=$1`, id); err != nil {
			return err
		}
		if err := audit.Write(ctx, tx, tid, "ownership.transfer_accepted", "ownership_transfer", id,
			map[string]any{"from_user_id": fromUser, "to_user_id": uid},
			map[string]any{"old_owner_role": "admin", "new_owner_user_id": uid}); err != nil {
			return err
		}
		return nil
	})
}

// CancelOwnershipTransfer stops a pending transfer.
func (s *Service) CancelOwnershipTransfer(ctx context.Context, id string) error {
	if err := httpx.RequirePermission(ctx, "ownership.transfer"); err != nil {
		return err
	}
	tid := httpx.TenantID(ctx)
	uid := httpx.UserID(ctx)
	return s.Store.WithTenant(ctx, tid, uid, func(tx pgx.Tx) error {
		ct, err := tx.Exec(ctx, `update ownership_transfers set status='cancelled' where id=$1 and tenant_id=$2 and from_user_id=$3 and status='pending'`, id, tid, uid)
		if err != nil {
			return err
		}
		if ct.RowsAffected() == 0 {
			return httpx.NotFound("pending transfer not found")
		}
		return audit.Write(ctx, tx, tid, "ownership.transfer_cancelled", "ownership_transfer", id, nil, nil)
	})
}

// jsonString is a tiny helper for optional JSON output.
func jsonString(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

var _ = time.Now
