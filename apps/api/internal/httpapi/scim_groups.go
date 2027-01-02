package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/httpx"
)

// SCIM 2.0 Groups. Xeem mirrors IdP groups and their member user IDs so
// provisioning tools can push and read groups. Groups do not grant Xeem
// permissions; roles stay on the User resource.

const (
	scimGroupSchema = "urn:ietf:params:scim:schemas:core:2.0:Group"
	scimListSchema  = "urn:ietf:params:scim:api:messages:2.0:ListResponse"
)

type scimGroupMember struct {
	Value   string `json:"value"`
	Display string `json:"display,omitempty"`
	Ref     string `json:"$ref,omitempty"`
}

type scimGroup struct {
	Schemas     []string          `json:"schemas"`
	ID          string            `json:"id,omitempty"`
	DisplayName string            `json:"displayName"`
	ExternalID  string            `json:"externalId,omitempty"`
	Members     []scimGroupMember `json:"members"`
	Meta        scimMeta          `json:"meta"`
}

func scimGroupLocation(id string) string { return "/scim/v2/Groups/" + id }

func (s *Server) loadSCIMGroup(r *http.Request, id string) (scimGroup, error) {
	g := scimGroup{Schemas: []string{scimGroupSchema}, Members: []scimGroupMember{}}
	err := s.tenant(r.Context(), func(tx pgx.Tx) error {
		var created, updated string
		if err := tx.QueryRow(r.Context(), `
			select id::text, display_name, coalesce(external_id,''), created_at::text, updated_at::text
			from scim_groups where tenant_id=$1 and id::text=$2`,
			httpx.TenantID(r.Context()), id).Scan(&g.ID, &g.DisplayName, &g.ExternalID, &created, &updated); err != nil {
			return err
		}
		rows, err := tx.Query(r.Context(), `
			select u.id::text, u.name, u.email
			from scim_group_members gm join users u on u.id=gm.user_id
			where gm.tenant_id=$1 and gm.group_id::text=$2
			order by u.name asc, u.id asc`, httpx.TenantID(r.Context()), id)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var uid, name, email string
			if err := rows.Scan(&uid, &name, &email); err != nil {
				return err
			}
			g.Members = append(g.Members, scimGroupMember{Value: uid, Display: name, Ref: scimLocation(uid)})
		}
		if err := rows.Err(); err != nil {
			return err
		}
		g.Meta = scimMeta{ResourceType: "Group", Created: created, LastModified: updated, Location: scimGroupLocation(g.ID)}
		return nil
	})
	return g, err
}

func (s *Server) scimListGroups(w http.ResponseWriter, r *http.Request) {
	start, _ := strconv.Atoi(r.URL.Query().Get("startIndex"))
	if start < 1 {
		start = 1
	}
	count, _ := strconv.Atoi(r.URL.Query().Get("count"))
	if count <= 0 || count > 500 {
		count = 100
	}
	filter := strings.TrimSpace(r.URL.Query().Get("filter"))
	var ids []string
	err := s.tenant(r.Context(), func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `select id::text from scim_groups where tenant_id=$1 order by display_name asc, id asc`, httpx.TenantID(r.Context()))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		return rows.Err()
	})
	if err != nil {
		scimErr(w, http.StatusInternalServerError, "", "could not list groups")
		return
	}
	groups := make([]scimGroup, 0, len(ids))
	for _, id := range ids {
		g, err := s.loadSCIMGroup(r, id)
		if err != nil {
			continue
		}
		groups = append(groups, g)
	}
	if filter != "" {
		parts := strings.Fields(filter)
		if len(parts) >= 3 && strings.EqualFold(parts[1], "eq") {
			want := strings.Trim(strings.Join(parts[2:], " "), `"`)
			var keep []scimGroup
			for _, g := range groups {
				switch strings.ToLower(parts[0]) {
				case "displayname":
					if strings.EqualFold(g.DisplayName, want) {
						keep = append(keep, g)
					}
				case "externalid":
					if g.ExternalID == want {
						keep = append(keep, g)
					}
				default:
					keep = append(keep, g)
				}
			}
			groups = keep
		}
	}
	total := len(groups)
	from := start - 1
	if from > total {
		from = total
	}
	to := from + count
	if to > total {
		to = total
	}
	page := groups[from:to]
	if page == nil {
		page = []scimGroup{}
	}
	scimJSON(w, http.StatusOK, map[string]any{
		"schemas": []string{scimListSchema}, "totalResults": total,
		"startIndex": start, "itemsPerPage": len(page), "Resources": page,
	})
}

func (s *Server) scimCreateGroup(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var in scimGroup
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		scimErr(w, http.StatusBadRequest, "invalidSyntax", "bad JSON body")
		return
	}
	display := strings.TrimSpace(in.DisplayName)
	if display == "" || len(display) > 255 {
		scimErr(w, http.StatusBadRequest, "invalidValue", "displayName is required")
		return
	}
	externalID := strings.TrimSpace(in.ExternalID)
	var id string
	err := s.tenant(r.Context(), func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `
			insert into scim_groups (tenant_id, display_name, external_id) values ($1,$2,nullif($3,''))
			returning id::text`, httpx.TenantID(r.Context()), display, externalID).Scan(&id); err != nil {
			return err
		}
		if werr := s.replaceSCIMGroupMembers(r, tx, id, in.Members); werr != nil {
			return werr
		}
		return audit.Write(r.Context(), tx, httpx.TenantID(r.Context()), "scim.group_create", "group", id, nil,
			map[string]any{"displayName": display, "members": len(in.Members)})
	})
	if err != nil {
		if he, ok := err.(*httpx.Error); ok {
			scimErr(w, he.Status, "invalidValue", he.Message)
			return
		}
		scimErr(w, http.StatusConflict, "uniqueness", "group already exists or name is in use")
		return
	}
	g, err := s.loadSCIMGroup(r, id)
	if err != nil {
		scimErr(w, http.StatusInternalServerError, "", "could not load group")
		return
	}
	w.Header().Set("Location", scimGroupLocation(id))
	scimJSON(w, http.StatusCreated, g)
}

// replaceSCIMGroupMembers checks that every member is an active member of
// this tenant, then replaces the group member set.
func (s *Server) replaceSCIMGroupMembers(r *http.Request, tx pgx.Tx, groupID string, members []scimGroupMember) error {
	seen := map[string]bool{}
	for _, m := range members {
		uid := strings.TrimSpace(m.Value)
		if uid == "" {
			return httpx.BadRequest("member value (user id) is required")
		}
		if seen[uid] {
			continue
		}
		seen[uid] = true
		var ok bool
		if err := tx.QueryRow(r.Context(), `
			select exists(select 1 from memberships where tenant_id=$1 and user_id::text=$2 and status <> 'removed')`,
			httpx.TenantID(r.Context()), uid).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return httpx.BadRequest("member is not a user in this organization")
		}
	}
	if _, err := tx.Exec(r.Context(), `delete from scim_group_members where tenant_id=$1 and group_id=$2`,
		httpx.TenantID(r.Context()), groupID); err != nil {
		return err
	}
	for uid := range seen {
		if _, err := tx.Exec(r.Context(), `
			insert into scim_group_members (tenant_id, group_id, user_id) values ($1,$2,$3)`,
			httpx.TenantID(r.Context()), groupID, uid); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) scimGroupByID(w http.ResponseWriter, r *http.Request, id string) {
	g, err := s.loadSCIMGroup(r, id)
	if err != nil {
		scimErr(w, http.StatusNotFound, "", "group not found")
		return
	}
	scimJSON(w, http.StatusOK, g)
}

func (s *Server) scimPutGroup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := s.loadSCIMGroup(r, id); err != nil {
		scimErr(w, http.StatusNotFound, "", "group not found")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var in scimGroup
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		scimErr(w, http.StatusBadRequest, "invalidSyntax", "bad JSON body")
		return
	}
	display := strings.TrimSpace(in.DisplayName)
	if display == "" || len(display) > 255 {
		scimErr(w, http.StatusBadRequest, "invalidValue", "displayName is required")
		return
	}
	externalID := strings.TrimSpace(in.ExternalID)
	err := s.tenant(r.Context(), func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `
			update scim_groups set display_name=$3, external_id=nullif($4,''), updated_at=now()
			where tenant_id=$1 and id::text=$2`, httpx.TenantID(r.Context()), id, display, externalID); err != nil {
			return err
		}
		if err := s.replaceSCIMGroupMembers(r, tx, id, in.Members); err != nil {
			return err
		}
		return audit.Write(r.Context(), tx, httpx.TenantID(r.Context()), "scim.group_update", "group", id, nil,
			map[string]any{"displayName": display, "members": len(in.Members)})
	})
	if err != nil {
		if he, ok := err.(*httpx.Error); ok {
			scimErr(w, he.Status, "invalidValue", he.Message)
			return
		}
		scimErr(w, http.StatusConflict, "uniqueness", "group name already used or member is invalid")
		return
	}
	g, err := s.loadSCIMGroup(r, id)
	if err != nil {
		scimErr(w, http.StatusInternalServerError, "", "could not load group")
		return
	}
	scimJSON(w, http.StatusOK, g)
}

func (s *Server) scimPatchGroup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	cur, err := s.loadSCIMGroup(r, id)
	if err != nil {
		scimErr(w, http.StatusNotFound, "", "group not found")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var body struct {
		Operations []scimPatchOp `json:"Operations"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		scimErr(w, http.StatusBadRequest, "invalidSyntax", "bad JSON body")
		return
	}
	display, externalID := cur.DisplayName, cur.ExternalID
	members := append([]scimGroupMember{}, cur.Members...)
	for _, op := range body.Operations {
		path := strings.ToLower(strings.TrimSpace(op.Path))
		verb := strings.ToLower(strings.TrimSpace(op.Op))
		switch {
		case path == "displayname":
			if v, ok := scimString(op.Value); ok && strings.TrimSpace(v) != "" {
				display = strings.TrimSpace(v)
			}
		case path == "externalid":
			if v, ok := scimString(op.Value); ok {
				externalID = strings.TrimSpace(v)
			}
		case path == "members" || strings.HasPrefix(path, "members["):
			var list []scimGroupMember
			if verb == "remove" && strings.HasPrefix(path, "members[") {
				// Value path remove carries no value list.
			} else if err := json.Unmarshal(op.Value, &list); err != nil {
				scimErr(w, http.StatusBadRequest, "invalidSyntax", "members value must be a list")
				return
			}
			if verb == "add" {
				for _, m := range list {
					found := false
					for _, e := range members {
						if e.Value == m.Value {
							found = true
						}
					}
					if !found {
						members = append(members, m)
					}
				}
			} else if verb == "remove" {
				if strings.HasPrefix(path, "members[") {
					// RFC 7644 value path, e.g. members[value eq "<id>"].
					want := ""
					if i := strings.Index(path, `"`); i >= 0 {
						if j := strings.Index(path[i+1:], `"`); j >= 0 {
							want = path[i+1 : i+1+j]
						}
					}
					var keep []scimGroupMember
					for _, e := range members {
						if e.Value != want {
							keep = append(keep, e)
						}
					}
					members = keep
				} else {
					remove := map[string]bool{}
					for _, m := range list {
						remove[m.Value] = true
					}
					var keep []scimGroupMember
					for _, e := range members {
						if !remove[e.Value] {
							keep = append(keep, e)
						}
					}
					members = keep
				}
			} else {
				members = list
			}
		}
	}
	if strings.TrimSpace(display) == "" || len(display) > 255 {
		scimErr(w, http.StatusBadRequest, "invalidValue", "displayName is required")
		return
	}
	err = s.tenant(r.Context(), func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `
			update scim_groups set display_name=$3, external_id=nullif($4,''), updated_at=now()
			where tenant_id=$1 and id::text=$2`, httpx.TenantID(r.Context()), id, display, externalID); err != nil {
			return err
		}
		if err := s.replaceSCIMGroupMembers(r, tx, id, members); err != nil {
			return err
		}
		return audit.Write(r.Context(), tx, httpx.TenantID(r.Context()), "scim.group_update", "group", id,
			map[string]any{"displayName": cur.DisplayName, "members": len(cur.Members)},
			map[string]any{"displayName": display, "members": len(members)})
	})
	if err != nil {
		if he, ok := err.(*httpx.Error); ok {
			scimErr(w, he.Status, "invalidValue", he.Message)
			return
		}
		scimErr(w, http.StatusConflict, "uniqueness", "group name already used or member is invalid")
		return
	}
	g, err := s.loadSCIMGroup(r, id)
	if err != nil {
		scimErr(w, http.StatusInternalServerError, "", "could not load group")
		return
	}
	scimJSON(w, http.StatusOK, g)
}

func (s *Server) scimDeleteGroup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := s.tenant(r.Context(), func(tx pgx.Tx) error {
		ct, err := tx.Exec(r.Context(), `delete from scim_groups where tenant_id=$1 and id::text=$2`, httpx.TenantID(r.Context()), id)
		if err != nil {
			return err
		}
		if ct.RowsAffected() == 0 {
			return httpx.NotFound("group not found")
		}
		return audit.Write(r.Context(), tx, httpx.TenantID(r.Context()), "scim.group_delete", "group", id, nil, nil)
	})
	if err != nil {
		scimErr(w, http.StatusNotFound, "", "group not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) scimGroupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /scim/v2/Groups", s.scimListGroups)
	mux.HandleFunc("POST /scim/v2/Groups", s.scimCreateGroup)
	mux.HandleFunc("GET /scim/v2/Groups/{id}", func(w http.ResponseWriter, r *http.Request) {
		s.scimGroupByID(w, r, r.PathValue("id"))
	})
	mux.HandleFunc("PUT /scim/v2/Groups/{id}", s.scimPutGroup)
	mux.HandleFunc("PATCH /scim/v2/Groups/{id}", s.scimPatchGroup)
	mux.HandleFunc("DELETE /scim/v2/Groups/{id}", s.scimDeleteGroup)
}
