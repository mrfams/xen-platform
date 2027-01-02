package httpapi

import (
	"encoding/json"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
)

// SCIM 2.0 user provisioning for enterprise identity providers (Okta,
// Entra ID, Google Workspace). Bearer SCIM tokens are tenant-scoped and
// only accepted on /scim/v2 routes. Users created here get a Xeem account
// (users + active membership) with no password; they sign in with SSO or a
// password reset. Roles: admin, manager, member, viewer. Owner is refused.

const (
	scimUserSchema  = "urn:ietf:params:scim:schemas:core:2.0:User"
	scimErrorSchema = "urn:ietf:params:scim:schemas:api:2.0:Error"
	scimXeemSchema  = "urn:ietf:params:scim:schemas:extension:xeem:2.0:User"
)

type scimName struct {
	GivenName  string `json:"givenName,omitempty"`
	FamilyName string `json:"familyName,omitempty"`
	Formatted  string `json:"formatted,omitempty"`
}

type scimEmail struct {
	Value   string `json:"value"`
	Primary bool   `json:"primary,omitempty"`
	Type    string `json:"type,omitempty"`
}

type scimMeta struct {
	ResourceType string `json:"resourceType"`
	Created      string `json:"created,omitempty"`
	LastModified string `json:"lastModified,omitempty"`
	Location     string `json:"location,omitempty"`
}

type scimUser struct {
	Schemas    []string       `json:"schemas"`
	ID         string         `json:"id,omitempty"`
	ExternalID string         `json:"externalId,omitempty"`
	UserName   string         `json:"userName"`
	Name       scimName       `json:"name,omitempty"`
	Emails     []scimEmail    `json:"emails,omitempty"`
	Active     bool           `json:"active"`
	Role       string         `json:"role,omitempty"`
	Meta       scimMeta       `json:"meta"`
	Xeem       map[string]any `json:"urn:ietf:params:scim:schemas:extension:xeem:2.0:User,omitempty"`
}

type scimPatchOp struct {
	Op    string          `json:"op"`
	Path  string          `json:"path,omitempty"`
	Value json.RawMessage `json:"value,omitempty"`
}

func scimErr(w http.ResponseWriter, status int, scimType, detail string) {
	w.Header().Set("Content-Type", "application/scim+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"schemas":  []string{scimErrorSchema},
		"status":   strconv.Itoa(status),
		"scimType": scimType,
		"detail":   detail,
	})
}

func scimJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/scim+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func scimBool(v json.RawMessage) (bool, bool) {
	var b bool
	if err := json.Unmarshal(v, &b); err == nil {
		return b, true
	}
	var s string
	if err := json.Unmarshal(v, &s); err == nil {
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "true":
			return true, true
		case "false":
			return false, true
		}
	}
	return false, false
}

func scimString(v json.RawMessage) (string, bool) {
	var s string
	if err := json.Unmarshal(v, &s); err == nil {
		return s, true
	}
	return "", false
}

func splitName(name scimName, userName string) (string, string) {
	first := strings.TrimSpace(name.GivenName)
	last := strings.TrimSpace(name.FamilyName)
	if first == "" && last == "" && strings.TrimSpace(name.Formatted) != "" {
		parts := strings.Fields(name.Formatted)
		if len(parts) > 0 {
			first = parts[0]
		}
		if len(parts) > 1 {
			last = strings.Join(parts[1:], " ")
		}
	}
	if first == "" && last == "" {
		first = strings.TrimSpace(userName)
	}
	if last == "" {
		last = "-"
	}
	return first, last
}

func scimRole(user scimUser) string {
	role := strings.ToLower(strings.TrimSpace(user.Role))
	if m, ok := user.Xeem["role"]; ok {
		if s, ok := m.(string); ok && strings.TrimSpace(s) != "" {
			role = strings.ToLower(strings.TrimSpace(s))
		}
	}
	switch role {
	case "admin", "manager", "member", "viewer":
		return role
	case "", "user", "employee":
		return "member"
	}
	return ""
}

func scimLocation(id string) string { return "/scim/v2/Users/" + id }

func buildSCIMUser(id, externalID, email, name, role, status, created string) scimUser {
	first, last := "", ""
	if parts := strings.Fields(name); len(parts) > 0 {
		first = parts[0]
		if len(parts) > 1 {
			last = strings.Join(parts[1:], " ")
		}
	}
	return scimUser{
		Schemas:    []string{scimUserSchema, scimXeemSchema},
		ID:         id,
		ExternalID: externalID,
		UserName:   email,
		Name:       scimName{GivenName: first, FamilyName: last, Formatted: name},
		Emails:     []scimEmail{{Value: email, Primary: true, Type: "work"}},
		Active:     status == "active",
		Role:       role,
		Meta:       scimMeta{ResourceType: "User", Created: created, LastModified: created, Location: scimLocation(id)},
		Xeem:       map[string]any{"role": role},
	}
}

type scimRow struct {
	id, email, name, role, status, externalID, created string
}

func (s *Server) scimUserByID(w http.ResponseWriter, r *http.Request, id string) {
	var row scimRow
	err := s.tenant(r.Context(), func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			select u.id::text, u.email, u.name, m.role, m.status,
			       coalesce(su.external_id,''), u.created_at::text
			from memberships m
			join users u on u.id = m.user_id
			left join scim_users su on su.tenant_id=m.tenant_id and su.user_id=u.id
			where m.tenant_id=$1 and u.id::text=$2 and m.status <> 'removed'`,
			httpx.TenantID(r.Context()), id).Scan(&row.id, &row.email, &row.name, &row.role, &row.status, &row.externalID, &row.created)
	})
	if err != nil {
		scimErr(w, http.StatusNotFound, "", "user not found")
		return
	}
	scimJSON(w, http.StatusOK, buildSCIMUser(row.id, row.externalID, row.email, row.name, row.role, row.status, row.created))
}

func (s *Server) scimListUsers(w http.ResponseWriter, r *http.Request) {
	start, _ := strconv.Atoi(r.URL.Query().Get("startIndex"))
	if start < 1 {
		start = 1
	}
	count, _ := strconv.Atoi(r.URL.Query().Get("count"))
	if count <= 0 || count > 500 {
		count = 100
	}
	filter := strings.TrimSpace(r.URL.Query().Get("filter"))
	var rows []scimRow
	err := s.tenant(r.Context(), func(tx pgx.Tx) error {
		rs, err := tx.Query(r.Context(), `
			select u.id::text, u.email, u.name, m.role, m.status,
			       coalesce(su.external_id,''), u.created_at::text
			from memberships m
			join users u on u.id = m.user_id
			left join scim_users su on su.tenant_id=m.tenant_id and su.user_id=u.id
			where m.tenant_id=$1 and m.status <> 'removed'
			order by u.created_at asc, u.id asc`, httpx.TenantID(r.Context()))
		if err != nil {
			return err
		}
		defer rs.Close()
		for rs.Next() {
			var row scimRow
			if err := rs.Scan(&row.id, &row.email, &row.name, &row.role, &row.status, &row.externalID, &row.created); err != nil {
				return err
			}
			rows = append(rows, row)
		}
		return rs.Err()
	})
	if err != nil {
		scimErr(w, http.StatusInternalServerError, "", "could not list users")
		return
	}
	// Simple RFC 7644 filters used by Okta and Entra: userName eq "x",
	// externalId eq "x", or active eq true/false. Other filters return all.
	if filter != "" {
		parts := strings.Fields(filter)
		if len(parts) >= 3 && strings.EqualFold(parts[1], "eq") {
			want := strings.Trim(strings.Join(parts[2:], " "), `"`)
			var keep []scimRow
			for _, row := range rows {
				switch strings.ToLower(parts[0]) {
				case "username":
					if strings.EqualFold(row.email, want) {
						keep = append(keep, row)
					}
				case "externalid":
					if row.externalID == want {
						keep = append(keep, row)
					}
				case "active":
					if (strings.EqualFold(want, "true") && row.status == "active") ||
						(strings.EqualFold(want, "false") && row.status != "active") {
						keep = append(keep, row)
					}
				default:
					keep = append(keep, row)
				}
			}
			rows = keep
		}
	}
	total := len(rows)
	from := start - 1
	if from > total {
		from = total
	}
	to := from + count
	if to > total {
		to = total
	}
	resources := make([]scimUser, 0, to-from)
	for _, row := range rows[from:to] {
		resources = append(resources, buildSCIMUser(row.id, row.externalID, row.email, row.name, row.role, row.status, row.created))
	}
	scimJSON(w, http.StatusOK, map[string]any{
		"schemas":      []string{"urn:ietf:params:scim:api:messages:2.0:ListResponse"},
		"totalResults": total,
		"startIndex":   start,
		"itemsPerPage": len(resources),
		"Resources":    resources,
	})
}

func (s *Server) scimCreateUser(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var in scimUser
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		scimErr(w, http.StatusBadRequest, "invalidSyntax", "bad JSON body")
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.UserName))
	if email == "" && len(in.Emails) > 0 {
		email = strings.ToLower(strings.TrimSpace(in.Emails[0].Value))
	}
	if addr, err := mail.ParseAddress(email); err != nil || !strings.EqualFold(addr.Address, email) {
		scimErr(w, http.StatusBadRequest, "invalidValue", "userName must be a valid email address")
		return
	}
	role := scimRole(in)
	if role == "" {
		scimErr(w, http.StatusBadRequest, "invalidValue", "role must be admin, manager, member or viewer")
		return
	}
	first, last := splitName(in.Name, email)
	name := strings.TrimSpace(first + " " + last)
	externalID := strings.TrimSpace(in.ExternalID)
	var uid, created string
	err := s.tenant(r.Context(), func(tx pgx.Tx) error {
		var existing string
		qerr := tx.QueryRow(r.Context(), `select id::text from users where lower(email)=lower($1)`, email).Scan(&existing)
		if qerr == nil {
			var memberStatus string
			merr := tx.QueryRow(r.Context(), `select status from memberships where tenant_id=$1 and user_id=$2`,
				httpx.TenantID(r.Context()), existing).Scan(&memberStatus)
			if merr == nil && memberStatus != "removed" {
				return httpx.Conflict("user already exists in this organization")
			}
			uid = existing
		} else if qerr != pgx.ErrNoRows {
			return qerr
		} else {
			if err := tx.QueryRow(r.Context(), `
				insert into users (email, name) values ($1,$2) returning id::text, created_at::text`,
				email, name).Scan(&uid, &created); err != nil {
				return err
			}
		}
		if created == "" {
			_ = tx.QueryRow(r.Context(), `select created_at::text from users where id=$1`, uid).Scan(&created)
		}
		if _, err := tx.Exec(r.Context(), `
			insert into memberships (tenant_id, user_id, role, status) values ($1,$2,$3,'active')
			on conflict (tenant_id, user_id) do update set role=excluded.role, status='active'`,
			httpx.TenantID(r.Context()), uid, role); err != nil {
			return err
		}
		if externalID != "" {
			if _, err := tx.Exec(r.Context(), `
				insert into scim_users (tenant_id, user_id, external_id) values ($1,$2,$3)`,
				httpx.TenantID(r.Context()), uid, externalID); err != nil {
				return httpx.Conflict("externalId already used")
			}
		}
		return audit.Write(r.Context(), tx, httpx.TenantID(r.Context()), "scim.user_create", "user", uid, nil,
			map[string]any{"email": email, "role": role})
	})
	if err != nil {
		if he, ok := err.(*httpx.Error); ok {
			scimErr(w, he.Status, "uniqueness", he.Message)
			return
		}
		scimErr(w, http.StatusInternalServerError, "", "could not create user")
		return
	}
	w.Header().Set("Location", scimLocation(uid))
	scimJSON(w, http.StatusCreated, buildSCIMUser(uid, externalID, email, name, role, "active", created))
}

func (s *Server) scimPutUser(w http.ResponseWriter, r *http.Request) {
	s.scimUpdate(w, r, true)
}

func (s *Server) scimPatchUser(w http.ResponseWriter, r *http.Request) {
	s.scimUpdate(w, r, false)
}

// scimUpdate handles PUT (replace) and PATCH (partial) for a user.
func (s *Server) scimUpdate(w http.ResponseWriter, r *http.Request, replace bool) {
	id := r.PathValue("id")
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var row scimRow
	if err := s.tenant(r.Context(), func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			select u.id::text, u.email, u.name, m.role, m.status, coalesce(su.external_id,''), u.created_at::text
			from memberships m join users u on u.id=m.user_id
			left join scim_users su on su.tenant_id=m.tenant_id and su.user_id=u.id
			where m.tenant_id=$1 and u.id::text=$2 and m.status <> 'removed'`,
			httpx.TenantID(r.Context()), id).Scan(&row.id, &row.email, &row.name, &row.role, &row.status, &row.externalID, &row.created)
	}); err != nil {
		scimErr(w, http.StatusNotFound, "", "user not found")
		return
	}
	email, name, role, externalID := row.email, row.name, row.role, row.externalID
	active := row.status == "active"
	first, last := splitName(scimName{Formatted: name}, name)
	name = strings.TrimSpace(first + " " + last)

	if replace {
		var in scimUser
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			scimErr(w, http.StatusBadRequest, "invalidSyntax", "bad JSON body")
			return
		}
		email = strings.ToLower(strings.TrimSpace(in.UserName))
		if email == "" && len(in.Emails) > 0 {
			email = strings.ToLower(strings.TrimSpace(in.Emails[0].Value))
		}
		if addr, err := mail.ParseAddress(email); err != nil || !strings.EqualFold(addr.Address, email) {
			scimErr(w, http.StatusBadRequest, "invalidValue", "userName must be a valid email address")
			return
		}
		first, last = splitName(in.Name, email)
		name = strings.TrimSpace(first + " " + last)
		if r := scimRole(in); r != "" {
			role = r
		}
		externalID = strings.TrimSpace(in.ExternalID)
		active = in.Active
	} else {
		var body struct {
			Schemas    []string      `json:"schemas"`
			Operations []scimPatchOp `json:"Operations"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			scimErr(w, http.StatusBadRequest, "invalidSyntax", "bad JSON body")
			return
		}
		for _, op := range body.Operations {
			path := strings.ToLower(strings.TrimSpace(op.Path))
			switch {
			case path == "active" || path == "":
				if b, ok := scimBool(op.Value); ok {
					active = b
				} else if path == "" {
					var m map[string]any
					if json.Unmarshal(op.Value, &m) == nil {
						if v, ok := m["active"].(bool); ok {
							active = v
						}
					}
				}
			case path == "username":
				if v, ok := scimString(op.Value); ok && strings.TrimSpace(v) != "" {
					email = strings.ToLower(strings.TrimSpace(v))
				}
			case path == "name.givenname", path == "name.familyname", path == "name.formatted":
				if v, ok := scimString(op.Value); ok {
					cur := strings.Fields(name)
					g, f := "", ""
					if len(cur) > 0 {
						g = cur[0]
						f = strings.Join(cur[1:], " ")
					}
					switch path {
					case "name.givenname":
						g = v
					case "name.familyname":
						f = v
					case "name.formatted":
						g, f = splitName(scimName{Formatted: v}, email)
					}
					name = strings.TrimSpace(g + " " + f)
				}
			case path == "externalid":
				if v, ok := scimString(op.Value); ok {
					externalID = strings.TrimSpace(v)
				}
			case path == "role", path == scimXeemSchema+".role":
				if v, ok := scimString(op.Value); ok {
					if r := scimRole(scimUser{Role: v}); r != "" {
						role = r
					}
				}
			case strings.EqualFold(op.Op, "remove") && path == "active":
				active = false
			}
		}
	}
	if addr, err := mail.ParseAddress(email); err != nil || !strings.EqualFold(addr.Address, email) {
		scimErr(w, http.StatusBadRequest, "invalidValue", "userName must be a valid email address")
		return
	}
	status := "active"
	if !active {
		status = "suspended"
	}
	err := s.tenant(r.Context(), func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `update users set email=$2, name=$3 where id=$1`, id, email, name); err != nil {
			return httpx.Conflict("email already used")
		}
		if _, err := tx.Exec(r.Context(), `update memberships set role=$3, status=$4 where tenant_id=$1 and user_id=$2`,
			httpx.TenantID(r.Context()), id, role, status); err != nil {
			return err
		}
		if externalID != "" {
			if _, err := tx.Exec(r.Context(), `
				insert into scim_users (tenant_id, user_id, external_id) values ($1,$2,$3)
				on conflict (tenant_id, user_id) do update set external_id=excluded.external_id`,
				httpx.TenantID(r.Context()), id, externalID); err != nil {
				return httpx.Conflict("externalId already used")
			}
		}
		return audit.Write(r.Context(), tx, httpx.TenantID(r.Context()), "scim.user_update", "user", id,
			map[string]any{"email": row.email, "role": row.role, "status": row.status},
			map[string]any{"email": email, "role": role, "status": status})
	})
	if err != nil {
		if he, ok := err.(*httpx.Error); ok {
			scimErr(w, he.Status, "uniqueness", he.Message)
			return
		}
		scimErr(w, http.StatusInternalServerError, "", "could not update user")
		return
	}
	scimJSON(w, http.StatusOK, buildSCIMUser(id, externalID, email, name, role, status, row.created))
}

func (s *Server) scimDeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := s.tenant(r.Context(), func(tx pgx.Tx) error {
		ct, err := tx.Exec(r.Context(), `update memberships set status='removed' where tenant_id=$1 and user_id=$2 and status <> 'removed'`,
			httpx.TenantID(r.Context()), id)
		if err != nil {
			return err
		}
		if ct.RowsAffected() == 0 {
			return httpx.NotFound("user not found")
		}
		_, _ = tx.Exec(r.Context(), `delete from scim_users where tenant_id=$1 and user_id=$2`, httpx.TenantID(r.Context()), id)
		return audit.Write(r.Context(), tx, httpx.TenantID(r.Context()), "scim.user_delete", "user", id, nil, nil)
	})
	if err != nil {
		scimErr(w, http.StatusNotFound, "", "user not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) scim(mux *http.ServeMux) {
	mux.HandleFunc("GET /scim/v2/ServiceProviderConfig", func(w http.ResponseWriter, r *http.Request) {
		scimJSON(w, http.StatusOK, map[string]any{
			"schemas":          []string{"urn:ietf:params:scim:schemas:core:2.0:ServiceProviderConfig"},
			"patch":            map[string]any{"supported": true},
			"bulk":             map[string]any{"supported": false, "maxOperations": 0, "maxPayloadSize": 0},
			"filter":           map[string]any{"supported": true, "maxResults": 500},
			"changePassword":   map[string]any{"supported": false},
			"sort":             map[string]any{"supported": false},
			"etag":             map[string]any{"supported": false},
			"documentationUri": "/openapi.json",
		})
	})
	mux.HandleFunc("GET /scim/v2/ResourceTypes", func(w http.ResponseWriter, r *http.Request) {
		scimJSON(w, http.StatusOK, map[string]any{
			"schemas":      []string{"urn:ietf:params:scim:api:messages:2.0:ListResponse"},
			"totalResults": 2, "startIndex": 1, "itemsPerPage": 2,
			"Resources": []map[string]any{
				{
					"schemas": []string{"urn:ietf:params:scim:schemas:core:2.0:ResourceType"},
					"id":      "User", "name": "User", "endpoint": "/Users",
					"schema": scimUserSchema,
				},
				{
					"schemas": []string{"urn:ietf:params:scim:schemas:core:2.0:ResourceType"},
					"id":      "Group", "name": "Group", "endpoint": "/Groups",
					"schema": scimGroupSchema,
				},
			},
		})
	})
	mux.HandleFunc("GET /scim/v2/Users", s.scimListUsers)
	mux.HandleFunc("POST /scim/v2/Users", s.scimCreateUser)
	mux.HandleFunc("GET /scim/v2/Users/{id}", func(w http.ResponseWriter, r *http.Request) {
		s.scimUserByID(w, r, r.PathValue("id"))
	})
	mux.HandleFunc("PUT /scim/v2/Users/{id}", s.scimPutUser)
	mux.HandleFunc("PATCH /scim/v2/Users/{id}", s.scimPatchUser)
	mux.HandleFunc("DELETE /scim/v2/Users/{id}", s.scimDeleteUser)
	s.scimGroupRoutes(mux)
}
