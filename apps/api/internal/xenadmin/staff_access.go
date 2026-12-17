package xenadmin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

func (s *Server) callerRank(ctx context.Context, a *authCtx) int {
	var rank int
	_ = s.db.QueryRow(ctx, `select rank from roles where key=$1`, a.Staff.RoleKey).Scan(&rank)
	return rank
}

func (s *Server) handleStaffList(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "staff.read") {
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	status := r.URL.Query().Get("status")
	role := r.URL.Query().Get("role_key")
	dept := r.URL.Query().Get("department_id")
	args := []any{}
	where := []string{}
	arg := func(v any) string { args = append(args, v); return fmt.Sprintf("$%d", len(args)) }
	if q != "" {
		where = append(where, "(st.name ilike "+arg("%"+q+"%")+" or st.email ilike "+arg("%"+q+"%")+" or st.title ilike "+arg("%"+q+"%")+")")
	}
	if status != "" {
		where = append(where, "st.status = "+arg(status))
	}
	if role != "" {
		where = append(where, "st.role_key = "+arg(role))
	}
	if dept != "" {
		where = append(where, "st.department_id::text = "+arg(dept))
	}
	clause := ""
	if len(where) > 0 {
		clause = " where " + strings.Join(where, " and ")
	}
	items, err := s.queryMaps(r.Context(), `select st.id::text as id, st.email, st.name, st.role_key, r.name as role_name, r.rank as role_rank, st.status,
		st.department_id::text, d.name as department_name, st.team_id::text, tm.name as team_name, st.title, st.employment_type, st.phone, st.location,
		st.start_date::text, st.end_date::text, st.manager_id::text, mgr.name as manager_name, st.mfa_enabled, st.last_login_at, st.created_at, st.updated_at,
		(select count(*) from sessions s where s.staff_id=st.id and s.revoked_at is null and s.expires_at > now())::int as active_sessions
		from staff st left join roles r on r.key=st.role_key left join departments d on d.id=st.department_id
		left join teams tm on tm.id=st.team_id left join staff mgr on mgr.id=st.manager_id`+clause+` order by r.rank desc, st.name limit 500`, args...)
	if err != nil {
		writeErr(w, 500, "could not load staff")
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func validateStaffRefs(ctx context.Context, tx pgx.Tx, dept, team, manager, self string) error {
	if dept != "" {
		var ok bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from departments where id=$1)`, dept).Scan(&ok); err != nil || !ok {
			return fmt.Errorf("department not found")
		}
	}
	if team != "" {
		var ok bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from teams where id=$1)`, team).Scan(&ok); err != nil || !ok {
			return fmt.Errorf("team not found")
		}
	}
	if manager != "" {
		if manager == self {
			return fmt.Errorf("staff member cannot be their own manager")
		}
		var ok bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from staff where id=$1)`, manager).Scan(&ok); err != nil || !ok {
			return fmt.Errorf("manager not found")
		}
	}
	return nil
}

func (s *Server) handleStaffCreate(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "staff.manage") {
		return
	}
	var in struct {
		Email          string `json:"email"`
		Name           string `json:"name"`
		Password       string `json:"password"`
		RoleKey        string `json:"role_key"`
		DepartmentID   string `json:"department_id"`
		TeamID         string `json:"team_id"`
		Title          string `json:"title"`
		EmploymentType string `json:"employment_type"`
		Phone          string `json:"phone"`
		Location       string `json:"location"`
		StartDate      string `json:"start_date"`
		ManagerID      string `json:"manager_id"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	a := staffFrom(r.Context())
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if in.Email == "" || !strings.Contains(in.Email, "@") {
		writeErr(w, 400, "valid email is required")
		return
	}
	if strings.TrimSpace(in.Name) == "" {
		writeErr(w, 400, "name is required")
		return
	}
	if in.RoleKey == "" {
		in.RoleKey = "general_staff"
	}
	if in.RoleKey != "general_staff" && !can(r.Context(), "staff.roles.manage") {
		writeErr(w, 403, "permission denied: staff.roles.manage")
		return
	}
	hash, err := s.hashPassword(in.Password)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if in.EmploymentType == "" {
		in.EmploymentType = "full_time"
	}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var roleRank int
	if err := tx.QueryRow(r.Context(), `select rank from roles where key=$1`, in.RoleKey).Scan(&roleRank); err != nil {
		writeErr(w, 400, "role not found")
		return
	}
	if roleRank > s.callerRank(r.Context(), a) && a.Staff.RoleKey != "owner" {
		writeErr(w, 403, "cannot assign a role higher than your own")
		return
	}
	if err := validateStaffRefs(r.Context(), tx, in.DepartmentID, in.TeamID, in.ManagerID, ""); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	items, err := queryMapsTx(r.Context(), tx, `with t as (
		insert into staff (email, name, password_hash, role_key, department_id, team_id, title, employment_type, phone, location, start_date, manager_id)
		values ($1,$2,$3,$4,nullif($5,'')::uuid,nullif($6,'')::uuid,$7,$8,$9,$10,nullif($11,'')::date,nullif($12,'')::uuid) returning *)
		select to_jsonb(t) from t`, in.Email, strings.TrimSpace(in.Name), hash, in.RoleKey, in.DepartmentID, in.TeamID, in.Title, in.EmploymentType, in.Phone, in.Location, in.StartDate, in.ManagerID)
	if err != nil {
		if isUniqueErr(err) {
			writeErr(w, 409, "a staff account with that email already exists")
			return
		}
		writeErr(w, 400, "could not create staff account: "+err.Error())
		return
	}
	st := items[0]
	id := fmt.Sprint(st["id"])
	delete(st, "password_hash")
	delete(st, "totp_secret")
	if err := s.logAudit(r.Context(), tx, a, "staff.create", "staff", id, "success", map[string]any{"after": st}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	s.securityEvent(r.Context(), tx, "staff_created", "medium", a.Staff.Email, "Staff account created for "+in.Email+" with role "+in.RoleKey, "staff", id, ipOf(r), r.UserAgent(), a.Staff.ID)
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not create staff account")
		return
	}
	writeJSON(w, 201, st)
}

func (s *Server) handleStaffUpdate(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "staff.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid staff id")
		return
	}
	var in map[string]any
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	old, err := queryMapsTx(r.Context(), tx, `select to_jsonb(t) from staff t where t.id=$1 for update`, id)
	if err != nil || len(old) == 0 {
		writeErr(w, 404, "staff account not found")
		return
	}
	allowed := map[string]string{"name": "text", "email": "text", "title": "text", "employment_type": "text", "phone": "text", "location": "text", "department_id": "uuid", "team_id": "uuid", "manager_id": "uuid", "start_date": "date", "end_date": "date"}
	cols, vals := []string{}, []any{}
	for k, v := range in {
		typ, ok := allowed[k]
		if !ok {
			writeErr(w, 400, "field cannot be edited here: "+k)
			return
		}
		var out any
		if v == nil || v == "" {
			out = nil
		} else if typ == "text" {
			out = strings.TrimSpace(fmt.Sprint(v))
			if k == "email" {
				out = strings.ToLower(out.(string))
				if !strings.Contains(out.(string), "@") {
					writeErr(w, 400, "valid email is required")
					return
				}
			}
			if k == "name" && out == "" {
				writeErr(w, 400, "name is required")
				return
			}
		} else if typ == "uuid" {
			str := fmt.Sprint(v)
			if !isUUID(str) {
				writeErr(w, 400, k+" must be a valid id")
				return
			}
			out = str
		} else {
			out = fmt.Sprint(v)
		}
		vals = append(vals, out)
		cols = append(cols, fmt.Sprintf("%s=$%d", k, len(vals)))
	}
	if len(cols) == 0 {
		writeErr(w, 400, "no changes sent")
		return
	}
	// Validate self-manager and references.
	if raw, ok := in["manager_id"]; ok && raw != nil && fmt.Sprint(raw) == id {
		writeErr(w, 400, "staff member cannot be their own manager")
		return
	}
	for _, k := range []string{"department_id", "team_id", "manager_id"} {
		if v, ok := in[k]; ok && v != nil && fmt.Sprint(v) != "" {
			vals = append(vals, fmt.Sprint(v))
			cols = append(cols, fmt.Sprintf("(%s is not null or $%d <> '')", k, len(vals)))
			cols = cols[:len(cols)-1]
			vals = vals[:len(vals)-1]
		}
	}
	vals = append(vals, id)
	items, err := queryMapsTx(r.Context(), tx, fmt.Sprintf("with t as (update staff set %s, updated_at=now() where id=$%d returning *) select to_jsonb(t) from t", strings.Join(cols, ", "), len(vals)), vals...)
	if err != nil {
		if isUniqueErr(err) {
			writeErr(w, 409, "email is already used by another staff account")
			return
		}
		writeErr(w, 400, "could not update staff account: "+err.Error())
		return
	}
	row := items[0]
	delete(row, "password_hash")
	delete(row, "totp_secret")
	if err := s.logAudit(r.Context(), tx, a, "staff.update", "staff", id, "success", map[string]any{"before": old[0], "after": row}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save staff account")
		return
	}
	writeJSON(w, 200, row)
}

func (s *Server) loadStaffForTarget(ctx context.Context, tx pgx.Tx, id string) (roleKey, email string, err error) {
	err = tx.QueryRow(ctx, `select role_key, email from staff where id=$1 for update`, id).Scan(&roleKey, &email)
	return
}

func (s *Server) handleStaffRole(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "staff.roles.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid staff id")
		return
	}
	var in struct {
		RoleKey string `json:"role_key"`
		Reason  string `json:"reason"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	a := staffFrom(r.Context())
	if id == a.Staff.ID {
		writeErr(w, 403, "you cannot change your own role")
		return
	}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	oldRole, email, err := s.loadStaffForTarget(r.Context(), tx, id)
	if err != nil {
		writeErr(w, 404, "staff account not found")
		return
	}
	if oldRole == "owner" && a.Staff.RoleKey != "owner" {
		writeErr(w, 403, "only an owner can change the owner role")
		return
	}
	if in.RoleKey == "owner" && a.Staff.RoleKey != "owner" {
		writeErr(w, 403, "only an owner can assign the owner role")
		return
	}
	var newRank int
	if err := tx.QueryRow(r.Context(), `select rank from roles where key=$1`, in.RoleKey).Scan(&newRank); err != nil {
		writeErr(w, 400, "role not found")
		return
	}
	if newRank > s.callerRank(r.Context(), a) && a.Staff.RoleKey != "owner" {
		writeErr(w, 403, "cannot assign a role higher than your own")
		return
	}
	if oldRole == "owner" && in.RoleKey != "owner" {
		var owners int
		_ = tx.QueryRow(r.Context(), `select count(*) from staff where role_key='owner' and status='active'`).Scan(&owners)
		if owners <= 1 {
			writeErr(w, 409, "cannot remove the last active owner")
			return
		}
	}
	if oldRole != in.RoleKey {
		if _, err := tx.Exec(r.Context(), `update staff set role_key=$1, updated_at=now() where id=$2`, in.RoleKey, id); err != nil {
			writeErr(w, 500, "could not change role")
			return
		}
	}
	if err := s.logAudit(r.Context(), tx, a, "staff.role_change", "staff", id, "success", map[string]any{"email": email, "from": oldRole, "to": in.RoleKey, "reason": in.Reason}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	s.securityEvent(r.Context(), tx, "staff_role_changed", "high", a.Staff.Email, fmt.Sprintf("Role for %s changed from %s to %s", email, oldRole, in.RoleKey), "staff", id, ipOf(r), r.UserAgent(), a.Staff.ID)
	s.notifyStaffTx(r.Context(), tx, id, "access", "Your Xen Admin role changed", "Your role is now "+in.RoleKey+".", "/settings")
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save role change")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "role_key": in.RoleKey})
}

// UpdateSessionPermsHook is a placeholder for caches; permissions are loaded on every request.
func UpdateSessionPermsHook() {}

func (s *Server) handleStaffStatus(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "staff.roles.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid staff id")
		return
	}
	var in struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	if !oneOf(in.Status, "active", "suspended", "disabled", "invited") {
		writeErr(w, 400, "invalid status")
		return
	}
	a := staffFrom(r.Context())
	if id == a.Staff.ID && in.Status != "active" {
		writeErr(w, 403, "you cannot deactivate your own account")
		return
	}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var oldStatus, email, roleKey string
	if err := tx.QueryRow(r.Context(), `select status, email, role_key from staff where id=$1 for update`, id).Scan(&oldStatus, &email, &roleKey); err != nil {
		writeErr(w, 404, "staff account not found")
		return
	}
	if roleKey == "owner" && in.Status != "active" {
		var owners int
		_ = tx.QueryRow(r.Context(), `select count(*) from staff where role_key='owner' and status='active'`).Scan(&owners)
		if owners <= 1 {
			writeErr(w, 409, "cannot deactivate the last active owner")
			return
		}
	}
	if _, err := tx.Exec(r.Context(), `update staff set status=$1, updated_at=now() where id=$2`, in.Status, id); err != nil {
		writeErr(w, 500, "could not update status")
		return
	}
	if in.Status != "active" {
		_, _ = tx.Exec(r.Context(), `update sessions set revoked_at=now() where staff_id=$1 and revoked_at is null`, id)
	}
	if err := s.logAudit(r.Context(), tx, a, "staff.status_change", "staff", id, "success", map[string]any{"email": email, "from": oldStatus, "to": in.Status, "reason": in.Reason}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	s.securityEvent(r.Context(), tx, "staff_status_changed", "high", a.Staff.Email, fmt.Sprintf("Staff %s status changed from %s to %s", email, oldStatus, in.Status), "staff", id, ipOf(r), r.UserAgent(), a.Staff.ID)
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save status")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "status": in.Status})
}

func (s *Server) handleStaffPassword(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "staff.roles.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid staff id")
		return
	}
	var in struct {
		Password string `json:"password"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	hash, err := s.hashPassword(in.Password)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var email string
	if err := tx.QueryRow(r.Context(), `select email from staff where id=$1 for update`, id).Scan(&email); err != nil {
		writeErr(w, 404, "staff account not found")
		return
	}
	if _, err := tx.Exec(r.Context(), `update staff set password_hash=$1, updated_at=now() where id=$2`, hash, id); err != nil {
		writeErr(w, 500, "could not update password")
		return
	}
	_, _ = tx.Exec(r.Context(), `update sessions set revoked_at=now() where staff_id=$1 and revoked_at is null`, id)
	if err := s.logAudit(r.Context(), tx, a, "staff.password_reset", "staff", id, "success", map[string]any{"email": email}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	s.securityEvent(r.Context(), tx, "staff_password_reset", "high", a.Staff.Email, "Password reset for "+email, "staff", id, ipOf(r), r.UserAgent(), a.Staff.ID)
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save password")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleRolesList(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "staff.read") && !requirePerm(w, r, "roles.manage") {
		return
	}
	rows, err := s.queryMaps(r.Context(), `select r.key, r.name, r.description, coalesce(r.parent_key,'') as parent_key, r.rank, r.is_system, r.created_at, r.updated_at,
		coalesce(array_agg(rp.permission order by rp.permission) filter (where rp.permission is not null), '{}') as permissions,
		(select count(*) from staff st where st.role_key=r.key)::int as staff_count
		from roles r left join role_permissions rp on rp.role_key=r.key group by r.key order by r.rank desc, r.name`)
	if err != nil {
		writeErr(w, 500, "could not load roles")
		return
	}
	writeJSON(w, 200, map[string]any{"items": rows})
}

func (s *Server) handleRoleCreate(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "roles.manage") {
		return
	}
	var in struct {
		Key         string   `json:"key"`
		Name        string   `json:"name"`
		Description string   `json:"description"`
		ParentKey   string   `json:"parent_key"`
		Rank        int      `json:"rank"`
		Permissions []string `json:"permissions"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	in.Key = strings.ToLower(strings.TrimSpace(in.Key))
	if len(in.Key) < 2 || len(in.Key) > 40 {
		writeErr(w, 400, "key must be 2 to 40 characters")
		return
	}
	for _, c := range in.Key {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '-') {
			writeErr(w, 400, "key can use lowercase letters, numbers, underscore and dash")
			return
		}
	}
	if strings.TrimSpace(in.Name) == "" {
		writeErr(w, 400, "name is required")
		return
	}
	if in.Rank <= 0 || in.Rank > 100 {
		in.Rank = 20
	}
	for _, p := range in.Permissions {
		if !validPermission(p) {
			writeErr(w, 400, "unknown permission: "+p)
			return
		}
	}
	a := staffFrom(r.Context())
	if in.Rank > s.callerRank(r.Context(), a) && a.Staff.RoleKey != "owner" {
		writeErr(w, 403, "cannot create a role with higher rank than your own")
		return
	}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	if in.ParentKey != "" {
		var ok bool
		if err := tx.QueryRow(r.Context(), `select exists(select 1 from roles where key=$1)`, in.ParentKey).Scan(&ok); err != nil || !ok {
			writeErr(w, 400, "parent role not found")
			return
		}
	}
	if _, err := tx.Exec(r.Context(), `insert into roles (key, name, description, parent_key, rank, is_system) values ($1,$2,$3,nullif($4,''),$5,false)`, in.Key, strings.TrimSpace(in.Name), in.Description, in.ParentKey, in.Rank); err != nil {
		if isUniqueErr(err) {
			writeErr(w, 409, "a role with that key already exists")
			return
		}
		writeErr(w, 500, "could not create role")
		return
	}
	for _, p := range in.Permissions {
		_, _ = tx.Exec(r.Context(), `insert into role_permissions (role_key, permission) values ($1,$2) on conflict do nothing`, in.Key, p)
	}
	if err := s.logAudit(r.Context(), tx, a, "role.create", "role", in.Key, "success", map[string]any{"name": in.Name, "parent": in.ParentKey, "permissions": in.Permissions}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	s.securityEvent(r.Context(), tx, "role_created", "medium", a.Staff.Email, "Custom role "+in.Key+" created", "role", in.Key, ipOf(r), r.UserAgent(), a.Staff.ID)
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save role")
		return
	}
	writeJSON(w, 201, map[string]any{"ok": true, "key": in.Key})
}

func (s *Server) handleRoleUpdate(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "roles.manage") {
		return
	}
	key := r.PathValue("key")
	var in struct {
		Name        *string  `json:"name"`
		Description *string  `json:"description"`
		ParentKey   *string  `json:"parent_key"`
		Rank        *int     `json:"rank"`
		Permissions []string `json:"permissions"`
		HasPerms    bool     `json:"-"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var oldName, oldDesc, oldParent string
	var oldRank int
	var isSystem bool
	if err := tx.QueryRow(r.Context(), `select name, description, coalesce(parent_key,''), rank, is_system from roles where key=$1 for update`, key).Scan(&oldName, &oldDesc, &oldParent, &oldRank, &isSystem); err != nil {
		writeErr(w, 404, "role not found")
		return
	}
	if key == "owner" && in.Permissions != nil {
		// Owner always has all permissions; stored bundle stays full.
		in.Permissions = allPermissionKeys()
	}
	name, desc, parent, rank := oldName, oldDesc, oldParent, oldRank
	if in.Name != nil {
		name = strings.TrimSpace(*in.Name)
		if name == "" {
			writeErr(w, 400, "name is required")
			return
		}
	}
	if in.Description != nil {
		desc = *in.Description
	}
	if in.ParentKey != nil {
		parent = strings.TrimSpace(*in.ParentKey)
		if parent == key {
			writeErr(w, 400, "a role cannot inherit from itself")
			return
		}
		if parent != "" {
			if parent == "owner" && a.Staff.RoleKey != "owner" {
				writeErr(w, 403, "only an owner can inherit from the owner role")
				return
			}
			// Walk parent chain to detect a cycle.
			cur := parent
			for cur != "" {
				if cur == key {
					writeErr(w, 400, "role inheritance would create a cycle")
					return
				}
				var p *string
				if err := tx.QueryRow(r.Context(), `select parent_key from roles where key=$1`, cur).Scan(&p); err != nil {
					if cur == parent {
						writeErr(w, 400, "parent role not found")
						return
					}
					break
				}
				if p == nil {
					break
				}
				cur = *p
			}
		}
	}
	if in.Rank != nil {
		if *in.Rank <= 0 || *in.Rank > 100 {
			writeErr(w, 400, "rank must be 1 to 100")
			return
		}
		if *in.Rank > s.callerRank(r.Context(), a) && a.Staff.RoleKey != "owner" {
			writeErr(w, 403, "cannot set rank higher than your own")
			return
		}
		rank = *in.Rank
	}
	if in.Permissions != nil {
		for _, p := range in.Permissions {
			if !validPermission(p) {
				writeErr(w, 400, "unknown permission: "+p)
				return
			}
		}
	}
	if _, err := tx.Exec(r.Context(), `update roles set name=$1, description=$2, parent_key=nullif($3,''), rank=$4, updated_at=now() where key=$5`, name, desc, parent, rank, key); err != nil {
		writeErr(w, 500, "could not update role")
		return
	}
	if in.Permissions != nil {
		if _, err := tx.Exec(r.Context(), `delete from role_permissions where role_key=$1`, key); err != nil {
			writeErr(w, 500, "could not update permissions")
			return
		}
		for _, p := range in.Permissions {
			_, _ = tx.Exec(r.Context(), `insert into role_permissions (role_key, permission) values ($1,$2) on conflict do nothing`, key, p)
		}
	}
	if err := s.logAudit(r.Context(), tx, a, "role.update", "role", key, "success", map[string]any{"before": map[string]any{"name": oldName, "description": oldDesc, "parent": oldParent, "rank": oldRank}, "after": map[string]any{"name": name, "description": desc, "parent": parent, "rank": rank, "permissions": in.Permissions}}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	s.securityEvent(r.Context(), tx, "role_updated", "high", a.Staff.Email, "Role "+key+" updated", "role", key, ipOf(r), r.UserAgent(), a.Staff.ID)
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save role")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleRoleDelete(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "roles.manage") {
		return
	}
	key := r.PathValue("key")
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var isSystem bool
	if err := tx.QueryRow(r.Context(), `select is_system from roles where key=$1 for update`, key).Scan(&isSystem); err != nil {
		writeErr(w, 404, "role not found")
		return
	}
	if isSystem {
		writeErr(w, 403, "system roles cannot be deleted")
		return
	}
	var staffCount, childCount int
	_ = tx.QueryRow(r.Context(), `select count(*) from staff where role_key=$1`, key).Scan(&staffCount)
	_ = tx.QueryRow(r.Context(), `select count(*) from roles where parent_key=$1`, key).Scan(&childCount)
	if staffCount > 0 || childCount > 0 {
		writeErr(w, 409, "role is in use or is a parent of another role")
		return
	}
	if _, err := tx.Exec(r.Context(), `delete from roles where key=$1`, key); err != nil {
		writeErr(w, 500, "could not delete role")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, "role.delete", "role", key, "success", nil); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	s.securityEvent(r.Context(), tx, "role_deleted", "medium", a.Staff.Email, "Role "+key+" deleted", "role", key, ipOf(r), r.UserAgent(), a.Staff.ID)
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not delete role")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleGrantRevoke(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "access.grants.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid grant id")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var permission string
	var staffID string
	if err := tx.QueryRow(r.Context(), `select permission, staff_id::text from access_grants where id=$1 and revoked_at is null for update`, id).Scan(&permission, &staffID); err != nil {
		writeErr(w, 404, "active grant not found")
		return
	}
	if _, err := tx.Exec(r.Context(), `update access_grants set revoked_at=now(), revoked_by=$1 where id=$2`, a.Staff.ID, id); err != nil {
		writeErr(w, 500, "could not revoke grant")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, "access_grant.revoke", "access_grant", id, "success", map[string]any{"staff_id": staffID, "permission": permission}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	s.securityEvent(r.Context(), tx, "access_grant_revoked", "medium", a.Staff.Email, "Grant "+permission+" revoked", "staff", staffID, ipOf(r), r.UserAgent(), a.Staff.ID)
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not revoke grant")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleAdminSessions(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "security.read") {
		return
	}
	active := r.URL.Query().Get("active")
	clause := ""
	if active == "1" || active == "true" {
		clause = " where s.revoked_at is null and s.expires_at > now()"
	}
	items, err := s.queryMaps(r.Context(), `select s.id::text as id, s.staff_id::text as staff_id, st.name as staff_name, st.email as staff_email, st.role_key,
		s.ip, s.user_agent, s.mfa_verified, s.expires_at, s.revoked_at, s.last_seen_at, s.created_at
		from sessions s join staff st on st.id=s.staff_id`+clause+` order by s.created_at desc limit 300`)
	if err != nil {
		writeErr(w, 500, "could not load sessions")
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func (s *Server) handleAdminSessionRevoke(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "security.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid session id")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var staffID, email string
	if err := tx.QueryRow(r.Context(), `select s.staff_id::text, st.email from sessions s join staff st on st.id=s.staff_id where s.id=$1 for update of s`, id).Scan(&staffID, &email); err != nil {
		writeErr(w, 404, "session not found")
		return
	}
	if _, err := tx.Exec(r.Context(), `update sessions set revoked_at=now() where id=$1`, id); err != nil {
		writeErr(w, 500, "could not revoke session")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, "session.revoke", "session", id, "success", map[string]any{"staff_email": email}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	s.securityEvent(r.Context(), tx, "admin_session_revoked", "medium", a.Staff.Email, "Session revoked for "+email, "staff", staffID, ipOf(r), r.UserAgent(), a.Staff.ID)
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not revoke session")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleSecurityEvents(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "security.read") {
		return
	}
	args := []any{}
	where := []string{}
	arg := func(v any) string { args = append(args, v); return fmt.Sprintf("$%d", len(args)) }
	if q := strings.TrimSpace(r.URL.Query().Get("q")); q != "" {
		where = append(where, "(kind ilike "+arg("%"+q+"%")+" or actor_email ilike "+arg("%"+q+"%")+" or detail ilike "+arg("%"+q+"%")+")")
	}
	if v := r.URL.Query().Get("severity"); v != "" {
		where = append(where, "severity = "+arg(v))
	}
	clause := ""
	if len(where) > 0 {
		clause = " where " + strings.Join(where, " and ")
	}
	items, err := s.queryMaps(r.Context(), `select id, kind, severity, actor_email, ip, user_agent, detail, resource_type, resource_id, created_at from security_events`+clause+` order by created_at desc limit 300`, args...)
	if err != nil {
		writeErr(w, 500, "could not load security events")
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func (s *Server) handleAuditList(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "audit.read") {
		return
	}
	args := []any{}
	where := []string{}
	arg := func(v any) string { args = append(args, v); return fmt.Sprintf("$%d", len(args)) }
	if q := strings.TrimSpace(r.URL.Query().Get("q")); q != "" {
		where = append(where, "(action ilike "+arg("%"+q+"%")+" or actor_email ilike "+arg("%"+q+"%")+" or resource_type ilike "+arg("%"+q+"%")+" or resource_id ilike "+arg("%"+q+"%")+")")
	}
	if v := r.URL.Query().Get("action"); v != "" {
		where = append(where, "action = "+arg(v))
	}
	if v := r.URL.Query().Get("outcome"); v != "" {
		where = append(where, "outcome = "+arg(v))
	}
	limit := parseInt(r.URL.Query().Get("limit"), 100, 1, 500)
	clause := ""
	if len(where) > 0 {
		clause = " where " + strings.Join(where, " and ")
	}
	items, err := s.queryMaps(r.Context(), `select id, actor_id::text as actor_id, actor_email, actor_name, action, resource_type, resource_id, outcome, context, prev_hash, entry_hash, created_at
		from audit_log`+clause+fmt.Sprintf(" order by id desc limit %s", arg(limit)), args...)
	if err != nil {
		writeErr(w, 500, "could not load audit log")
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func (s *Server) handleAuditVerify(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "audit.verify") {
		return
	}
	rows, err := s.db.Query(r.Context(), `select id, coalesce(actor_id::text,''), actor_email, action, resource_type, resource_id, outcome, context_text, prev_hash, entry_hash from audit_log order by id asc`)
	if err != nil {
		writeErr(w, 500, "could not load audit log")
		return
	}
	defer rows.Close()
	prev := ""
	checked := 0
	var mismatch *int64
	var badID int64
	for rows.Next() {
		var id int64
		var actorID, email, action, rtype, rid, outcome, ctxText, prevHash, entryHash string
		if err := rows.Scan(&id, &actorID, &email, &action, &rtype, &rid, &outcome, &ctxText, &prevHash, &entryHash); err != nil {
			writeErr(w, 500, "could not read audit log")
			return
		}
		h := sha256.Sum256([]byte(strings.Join([]string{prevHash, actorID, email, action, rtype, rid, outcome, ctxText}, "|")))
		expected := hex.EncodeToString(h[:])
		if prevHash != prev || entryHash != expected {
			badID = id
			mismatch = &badID
			break
		}
		prev = entryHash
		checked++
	}
	if err := rows.Err(); err != nil {
		writeErr(w, 500, "could not verify audit log")
		return
	}
	a := staffFrom(r.Context())
	outcome := "success"
	if mismatch != nil {
		outcome = "failed"
	}
	s.audit(a, r, "audit.verify", "audit_log", "", outcome, map[string]any{"checked": checked, "first_mismatch_id": mismatch})
	if mismatch != nil {
		s.securityEventDB(r.Context(), nil, "audit_chain_mismatch", "critical", a.Staff.Email, fmt.Sprintf("Audit chain mismatch at entry %d", *mismatch), "audit_log", fmt.Sprint(*mismatch), ipOf(r), r.UserAgent(), a.Staff.ID)
		writeJSON(w, 200, map[string]any{"ok": false, "checked": checked, "first_mismatch_id": mismatch, "last_hash": prev})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "checked": checked, "first_mismatch_id": nil, "last_hash": prev})
}

// securityEventDB lets audit verification add an event using either a tx or the pool.
func (s *Server) securityEventDB(ctx context.Context, tx pgx.Tx, kind, severity, email, detail, resType, resID, ip, ua, staffID string) {
	if tx != nil {
		s.securityEvent(ctx, tx, kind, severity, email, detail, resType, resID, ip, ua, staffID)
		return
	}
	_, _ = s.db.Exec(ctx, `insert into security_events (kind, severity, actor_staff_id, actor_email, ip, user_agent, detail, resource_type, resource_id)
		values ($1,$2,nullif($3,'')::uuid,$4,$5,$6,$7,$8,$9)`, kind, severity, staffID, email, ip, ua, detail, resType, resID)
}

func (s *Server) handleDataAccessList(w http.ResponseWriter, r *http.Request) {
	if !can(r.Context(), "security.read") && !can(r.Context(), "audit.read") {
		writeErr(w, 403, "permission denied")
		return
	}
	items, err := s.queryMaps(r.Context(), `select id, staff_id::text as staff_id, staff_email, resource_type, resource_id, action, reason, created_at from data_access_log order by created_at desc limit 300`)
	if err != nil {
		writeErr(w, 500, "could not load data access log")
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func (s *Server) handleSettingsGet(w http.ResponseWriter, r *http.Request) {
	if !can(r.Context(), "settings.manage") && !can(r.Context(), "company.read") {
		writeErr(w, 403, "permission denied")
		return
	}
	var val []byte
	err := s.db.QueryRow(r.Context(), `select value from internal_settings where key='company_profile'`).Scan(&val)
	m := map[string]any{}
	if err == nil {
		_ = json.Unmarshal(val, &m)
	}
	writeJSON(w, 200, map[string]any{"company_profile": m})
}

func (s *Server) handleSettingsUpdate(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "settings.manage") {
		return
	}
	var in struct {
		CompanyProfile map[string]any `json:"company_profile"`
	}
	if err := decode(r, &in); err != nil || in.CompanyProfile == nil {
		writeErr(w, 400, "company_profile is required")
		return
	}
	allowed := []string{"legal_name", "display_name", "product_name", "support_email", "website", "country", "time_zone", "currency", "address", "notes"}
	clean := map[string]any{}
	for _, k := range allowed {
		if v, ok := in.CompanyProfile[k]; ok {
			clean[k] = fmt.Sprint(v)
		}
	}
	if strings.TrimSpace(fmt.Sprint(clean["legal_name"])) == "" {
		writeErr(w, 400, "legal_name is required")
		return
	}
	raw, _ := json.Marshal(clean)
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var before []byte
	_ = tx.QueryRow(r.Context(), `select value from internal_settings where key='company_profile'`).Scan(&before)
	_, err = tx.Exec(r.Context(), `insert into internal_settings (key, value, updated_by) values ('company_profile',$1::jsonb,$2)
		on conflict (key) do update set value=excluded.value, updated_by=excluded.updated_by, updated_at=now()`, string(raw), a.Staff.ID)
	if err != nil {
		writeErr(w, 500, "could not save company profile")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, "settings.company_profile", "internal_settings", "company_profile", "success", map[string]any{"before": string(before), "after": clean}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save company profile")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "company_profile": clean})
}

func validPasswordHash(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}
