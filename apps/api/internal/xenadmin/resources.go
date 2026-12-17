package xenadmin

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var resourceByName = func() map[string]*ResourceDef {
	m := map[string]*ResourceDef{}
	for i := range Resources {
		m[Resources[i].Name] = &Resources[i]
	}
	return m
}()

var actorCreateCols = map[string]string{
	"projects": "created_by", "tasks": "created_by", "policies": "created_by", "compensation": "created_by",
	"org_notes": "author_id", "onboarding_events": "created_by", "subscriptions": "created_by", "invoices": "created_by",
	"payments": "created_by", "credits": "created_by", "discounts": "created_by", "expenses": "created_by",
	"budgets": "created_by", "tickets": "created_by", "ticket_messages": "author_id", "task_comments": "author_id",
	"success_tasks": "created_by", "feedback": "created_by", "agents": "created_by", "agent_versions": "created_by",
	"communications": "created_by", "announcements": "created_by", "campaigns": "created_by", "leads": "created_by",
	"deployments": "deployed_by", "incidents": "created_by", "incident_updates": "author_id", "refunds": "requested_by",
}

var actorUpdateCols = map[string]string{
	"staff_documents": "created_by", "feature_flags": "updated_by", "org_entitlements": "updated_by",
	"platform_settings": "updated_by", "localization_items": "updated_by", "integrations": "updated_by",
	"notification_templates": "updated_by", "retention_policies": "updated_by", "ai_policies": "updated_by",
	"approval_policies": "updated_by",
}

var noUpdatedAtTables = map[string]bool{
	"subscription_events": true, "task_comments": true, "org_notes": true, "onboarding_events": true,
	"ticket_messages": true, "incident_updates": true, "agent_executions": true, "ai_usage": true,
	"communications": true, "config_versions": true, "staff_documents": false,
}

func (s *Server) handleMeta(w http.ResponseWriter, r *http.Request) {
	a := staffFrom(r.Context())
	defs := make([]ResourceDef, 0, len(Resources))
	for _, d := range Resources {
		if d.Group == "hidden" {
			continue
		}
		defs = append(defs, d)
	}
	roles := make([]map[string]any, 0)
	rows, err := s.db.Query(r.Context(), `select key, name, description, coalesce(parent_key,''), rank, is_system from roles order by rank desc, name`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var key, name, desc, parent string
			var rank int
			var sys bool
			if rows.Scan(&key, &name, &desc, &parent, &rank, &sys) == nil {
				roles = append(roles, map[string]any{"key": key, "name": name, "description": desc, "parent_key": parent, "rank": rank, "is_system": sys})
			}
		}
	}
	writeJSON(w, 200, map[string]any{
		"staff": a.Staff, "permissions": a.Perms, "catalog": PermissionCatalog,
		"resources": defs, "roles": roles,
	})
}

func (s *Server) handleOptions(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "permissions" {
		writeJSON(w, 200, PermissionCatalog)
		return
	}
	if name == "organizations" {
		rows, err := s.db.Query(r.Context(), `select id::text, name from public.tenants order by name limit 1000`)
		if err != nil {
			writeErr(w, 500, "could not load options")
			return
		}
		defer rows.Close()
		out := []map[string]string{}
		for rows.Next() {
			var id, label string
			if rows.Scan(&id, &label) == nil {
				out = append(out, map[string]string{"id": id, "label": label})
			}
		}
		writeJSON(w, 200, out)
		return
	}
	if name == "staff" {
		rows, err := s.db.Query(r.Context(), `select id::text, name || ' (' || email || ')' from staff order by name limit 1000`)
		if err != nil {
			writeErr(w, 500, "could not load options")
			return
		}
		defer rows.Close()
		out := []map[string]string{}
		for rows.Next() {
			var id, label string
			if rows.Scan(&id, &label) == nil {
				out = append(out, map[string]string{"id": id, "label": label})
			}
		}
		writeJSON(w, 200, out)
		return
	}
	if name == "roles" {
		rows, err := s.db.Query(r.Context(), `select key, name from roles order by rank desc`)
		if err != nil {
			writeErr(w, 500, "could not load options")
			return
		}
		defer rows.Close()
		out := []map[string]string{}
		for rows.Next() {
			var id, label string
			if rows.Scan(&id, &label) == nil {
				out = append(out, map[string]string{"id": id, "label": label})
			}
		}
		writeJSON(w, 200, out)
		return
	}
	def, ok := resourceByName[name]
	if !ok || def.Group == "hidden" {
		writeErr(w, 404, "unknown option source")
		return
	}
	labelExpr := "id::text"
	if len(def.Fields) > 0 {
		for _, f := range def.Fields {
			if f.Name == "name" || f.Name == "title" || f.Name == "subject" || f.Name == "number" {
				labelExpr = f.Name
				break
			}
		}
	}
	if def.Name == "invoices" {
		labelExpr = "number"
	}
	if def.Name == "payments" {
		labelExpr = "reference"
	}
	if def.Name == "plans" {
		labelExpr = "name"
	}
	q := fmt.Sprintf(`select %s::text, %s::text from %s order by %s limit 1000`, def.PK, labelExpr, def.Table, labelExpr)
	rows, err := s.db.Query(r.Context(), q)
	if err != nil {
		writeErr(w, 500, "could not load options")
		return
	}
	defer rows.Close()
	out := []map[string]string{}
	for rows.Next() {
		var id, label string
		if rows.Scan(&id, &label) == nil {
			out = append(out, map[string]string{"id": id, "label": label})
		}
	}
	writeJSON(w, 200, out)
}

func fieldFor(def *ResourceDef, name string) *FieldDef {
	for i := range def.Fields {
		if def.Fields[i].Name == name {
			return &def.Fields[i]
		}
	}
	return nil
}

func normalizeValue(f *FieldDef, v any) (any, error) {
	if v == nil {
		return nil, nil
	}
	switch f.Type {
	case "checkbox":
		if b, ok := v.(bool); ok {
			return b, nil
		}
		return false, fmt.Errorf("%s must be true or false", f.Name)
	case "number", "money":
		switch n := v.(type) {
		case float64:
			if f.Type == "money" {
				return int64(n), nil
			}
			return n, nil
		case int64:
			return n, nil
		case int:
			return int64(n), nil
		case json.Number:
			i, err := n.Int64()
			return i, err
		case string:
			if strings.TrimSpace(n) == "" {
				return nil, nil
			}
			var i int64
			if _, err := fmt.Sscan(n, &i); err != nil {
				return nil, fmt.Errorf("%s must be a number", f.Name)
			}
			return i, nil
		default:
			return nil, fmt.Errorf("%s must be a number", f.Name)
		}
	case "tags":
		switch arr := v.(type) {
		case []any:
			out := make([]string, 0, len(arr))
			for _, x := range arr {
				out = append(out, fmt.Sprint(x))
			}
			return out, nil
		case []string:
			return arr, nil
		case string:
			parts := strings.Split(arr, ",")
			out := make([]string, 0, len(parts))
			for _, p := range parts {
				if p = strings.TrimSpace(p); p != "" {
					out = append(out, p)
				}
			}
			return out, nil
		}
		return nil, fmt.Errorf("%s must be a list", f.Name)
	case "json":
		if str, ok := v.(string); ok {
			str = strings.TrimSpace(str)
			if str == "" {
				return "{}", nil
			}
			if !json.Valid([]byte(str)) {
				return nil, fmt.Errorf("%s must be valid JSON", f.Name)
			}
			return str, nil
		}
		b, err := json.Marshal(v)
		if err != nil {
			return nil, fmt.Errorf("%s must be valid JSON", f.Name)
		}
		return string(b), nil
	default:
		if str, ok := v.(string); ok {
			str = strings.TrimSpace(str)
			if f.Type == "datetime" && str != "" {
				t, err := time.Parse(time.RFC3339, str)
				if err != nil {
					// HTML datetime-local has no zone.
					if t2, e2 := time.Parse("2006-01-02T15:04", str); e2 == nil {
						t = t2.UTC()
					} else {
						return nil, fmt.Errorf("%s must be an ISO date/time", f.Name)
					}
				}
				return t, nil
			}
			if f.Type == "date" && str != "" {
				if _, err := time.Parse("2006-01-02", str); err != nil {
					return nil, fmt.Errorf("%s must be YYYY-MM-DD", f.Name)
				}
			}
			if f.Name == "status" || f.Name == "kind" || f.Name == "action" {
				str = strings.ToLower(str)
			}
			if str == "" {
				return nil, nil
			}
			return str, nil
		}
		return fmt.Sprint(v), nil
	}
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	def, ok := resourceByName[name]
	if !ok || def.Group == "hidden" {
		writeErr(w, 404, "unknown resource")
		return
	}
	a := staffFrom(r.Context())
	if !can(r.Context(), def.ReadPerm) {
		writeErr(w, 403, "permission denied: "+def.ReadPerm)
		return
	}
	limit := parseInt(r.URL.Query().Get("limit"), 50, 1, 200)
	offset := parseInt(r.URL.Query().Get("offset"), 0, 0, 1000000)
	where := []string{}
	args := []any{}
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q != "" && len(def.SearchCols) > 0 {
		parts := []string{}
		for _, c := range def.SearchCols {
			parts = append(parts, fmt.Sprintf("coalesce(%s::text,'') ilike %s", c, arg("%"+q+"%")))
		}
		where = append(where, "("+strings.Join(parts, " or ")+")")
	}
	for k, vals := range r.URL.Query() {
		if k == "q" || k == "limit" || k == "offset" || k == "sort" || strings.HasPrefix(k, "$") || len(vals) == 0 || vals[0] == "" {
			continue
		}
		allowed := k == def.PK || k == "created_at" || k == "status" || k == "tenant_id" || k == "assignee_id" || k == "department_id" || k == "team_id" || k == "staff_id" || k == "project_id" || k == "stage" || k == "kind" || k == "category" || k == "priority" || k == "severity" || k == "environment" || k == "module" || k == "audience" || k == "channel" || k == "agent_key" || k == "subscription_id" || k == "invoice_id" || k == "payment_id" || k == "role_key" || k == "team_id" || k == "date"
		if fieldFor(def, k) != nil {
			allowed = true
		}
		if allowed {
			where = append(where, fmt.Sprintf("%s::text = %s", k, arg(vals[0])))
		}
	}
	if def.ScopeTickets && !can(r.Context(), "support.read.all") {
		parts := []string{fmt.Sprintf("assignee_id = %s", arg(a.Staff.ID))}
		if a.Staff.DepartmentID != nil {
			parts = append(parts, fmt.Sprintf("department_id = %s", arg(*a.Staff.DepartmentID)))
		}
		if a.Staff.TeamID != nil {
			parts = append(parts, fmt.Sprintf("team_id = %s", arg(*a.Staff.TeamID)))
		}
		where = append(where, "("+strings.Join(parts, " or ")+")")
	}
	clause := ""
	if len(where) > 0 {
		clause = " where " + strings.Join(where, " and ")
	}
	order := def.OrderBy
	if order == "" {
		order = "created_at desc"
	}
	var total int
	if err := s.db.QueryRow(r.Context(), fmt.Sprintf("select count(*) from %s%s", def.Table, clause), args...).Scan(&total); err != nil {
		writeErr(w, 500, "could not load "+def.Label)
		return
	}
	sql := fmt.Sprintf("select to_jsonb(t) from %s t%s order by %s limit %s offset %s", def.Table, clause, order, arg(limit), arg(offset))
	items, err := s.queryMaps(r.Context(), sql, args...)
	if err != nil {
		writeErr(w, 500, "could not load "+def.Label)
		return
	}
	if def.Special == "sensitive" {
		s.logDataAccess(r.Context(), a, "compensation", "*", "list", "Compensation list view")
	}
	writeJSON(w, 200, map[string]any{"items": items, "total": total, "limit": limit, "offset": offset})
}

func scanMaps(rows pgx.Rows) ([]map[string]any, error) {
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		m := map[string]any{}
		if err := json.Unmarshal(raw, &m); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

type queryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func isSingleJSONSelect(sql string) bool {
	t := strings.TrimSpace(strings.ToLower(sql))
	return strings.HasPrefix(t, "select to_jsonb(") || strings.HasPrefix(t, "with t as (")
}

func runMaps(ctx context.Context, q queryer, sql string, args ...any) ([]map[string]any, error) {
	if isSingleJSONSelect(sql) {
		rows, err := q.Query(ctx, sql, args...)
		if err != nil {
			log.Printf("query error: %v :: %s", err, sql)
			return nil, err
		}
		m, err := scanMaps(rows)
		if err != nil {
			log.Printf("scan error: %v :: %s", err, sql)
		}
		return m, err
	}
	wrapped := "select coalesce(jsonb_agg(to_jsonb(q)), '[]'::jsonb) from (" + sql + ") q"
	var raw []byte
	if err := q.QueryRow(ctx, wrapped, args...).Scan(&raw); err != nil {
		log.Printf("query error: %v :: %s", err, sql)
		return nil, err
	}
	out := []map[string]any{}
	if err := json.Unmarshal(raw, &out); err != nil {
		log.Printf("scan error: %v :: %s", err, sql)
		return nil, err
	}
	return out, nil
}

func (s *Server) queryMaps(ctx context.Context, sql string, args ...any) ([]map[string]any, error) {
	return runMaps(ctx, s.db, sql, args...)
}

func queryMapsTx(ctx context.Context, tx pgx.Tx, sql string, args ...any) ([]map[string]any, error) {
	return runMaps(ctx, tx, sql, args...)
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	def, ok := resourceByName[name]
	if !ok || def.Group == "hidden" {
		writeErr(w, 404, "unknown resource")
		return
	}
	a := staffFrom(r.Context())
	if !can(r.Context(), def.WritePerm) {
		writeErr(w, 403, "permission denied: "+def.WritePerm)
		return
	}
	var in map[string]any
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request body")
		return
	}
	cols := []string{}
	vals := []any{}
	phs := []string{}
	add := func(col string, val any, cast string) {
		cols = append(cols, col)
		vals = append(vals, val)
		phs = append(phs, fmt.Sprintf("$%d%s", len(vals), cast))
	}
	for _, f := range def.Fields {
		if f.ReadOnly {
			continue
		}
		raw, present := in[f.Name]
		if !present || raw == nil || raw == "" {
			if f.Required {
				writeErr(w, 400, f.Label+" is required")
				return
			}
			continue
		}
		v, err := normalizeValue(&f, raw)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		if v == nil {
			continue
		}
		cast := ""
		if f.Type == "json" {
			cast = "::jsonb"
		}
		add(f.Name, v, cast)
	}
	if col, ok := actorCreateCols[def.Table]; ok {
		add(col, a.Staff.ID, "")
	}
	if def.Name == "tickets" {
		if _, ok := in["department_id"]; !ok {
			add("department_id", a.Staff.DepartmentID, "")
		}
		if _, ok := in["team_id"]; !ok {
			add("team_id", a.Staff.TeamID, "")
		}
		if _, ok := in["sla_due_at"]; !ok {
			pr := "normal"
			if raw, ok := in["priority"]; ok {
				pr = fmt.Sprint(raw)
			}
			hrs := 48
			switch pr {
			case "urgent":
				hrs = 4
			case "high":
				hrs = 12
			case "low":
				hrs = 72
			}
			add("sla_due_at", time.Now().Add(time.Duration(hrs)*time.Hour), "")
		}
	}
	if def.Name == "invoices" {
		if _, ok := in["total_cents"]; !ok {
			writeErr(w, 400, "Total is required")
			return
		}
	}
	if def.Name == "invoices" {
		// Set defaults if omitted.
		if _, ok := in["issue_date"]; !ok {
			add("issue_date", time.Now().Format("2006-01-02"), "")
		}
	}
	if def.Name == "payments" {
		add("paid_at", time.Now(), "")
	}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	q := "with t as (insert into " + def.Table + " (" + strings.Join(cols, ",") + ") values (" + strings.Join(phs, ",") + ") returning *) select to_jsonb(t) from t"
	items, err := queryMapsTx(r.Context(), tx, q, vals...)
	if err != nil {
		if isUniqueErr(err) {
			writeErr(w, 409, "a record with that unique value already exists")
			return
		}
		writeErr(w, 400, "could not create record: "+err.Error())
		return
	}
	if len(items) == 0 {
		writeErr(w, 500, "could not create record")
		return
	}
	row := items[0]
	id := fmt.Sprint(row[def.PK])
	if def.Versioned {
		raw, _ := json.Marshal(row)
		_, _ = tx.Exec(r.Context(), `insert into config_versions (resource_type, resource_id, snapshot, changed_by, note) values ($1,$2,$3::jsonb,$4,'created')`, def.Name, id, string(raw), a.Staff.ID)
	}
	if err := s.logAudit(r.Context(), tx, a, def.Name+".create", def.Name, id, "success", map[string]any{"after": row}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if def.Special == "sensitive" {
		s.securityEvent(r.Context(), tx, "sensitive_record_created", "medium", a.Staff.Email, def.Label+" created", def.Name, id, ipOf(r), r.UserAgent(), a.Staff.ID)
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save record")
		return
	}
	writeJSON(w, 201, row)
}

func (s *Server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	id := r.PathValue("id")
	def, ok := resourceByName[name]
	if !ok || def.Group == "hidden" {
		writeErr(w, 404, "unknown resource")
		return
	}
	a := staffFrom(r.Context())
	writePerm := def.WritePerm
	if name == "leads" || name == "projects" || name == "tasks" {
		if !can(r.Context(), writePerm) {
			writeErr(w, 403, "permission denied: "+writePerm)
			return
		}
	}
	if !can(r.Context(), writePerm) {
		writeErr(w, 403, "permission denied: "+writePerm)
		return
	}
	var in map[string]any
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request body")
		return
	}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	// Lock existing row.
	oldItems, err := queryMapsTx(r.Context(), tx, fmt.Sprintf("select to_jsonb(t) from %s t where t.%s = $1 for update", def.Table, def.PK), id)
	if err != nil || len(oldItems) == 0 {
		writeErr(w, 404, "record not found")
		return
	}
	before := oldItems[0]
	cols := []string{}
	vals := []any{}
	set := func(col string, v any, cast string) {
		vals = append(vals, v)
		cols = append(cols, fmt.Sprintf("%s = $%d%s", col, len(vals), cast))
	}
	for _, f := range def.Fields {
		if f.ReadOnly {
			continue
		}
		raw, present := in[f.Name]
		if !present {
			continue
		}
		if raw == nil || raw == "" {
			if f.Required {
				writeErr(w, 400, f.Label+" is required")
				return
			}
			set(f.Name, nil, "")
			continue
		}
		v, err := normalizeValue(&f, raw)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		cast := ""
		if f.Type == "json" {
			cast = "::jsonb"
		}
		set(f.Name, v, cast)
	}
	if len(cols) == 0 {
		writeErr(w, 400, "no changes sent")
		return
	}
	if col, ok := actorUpdateCols[def.Table]; ok {
		set(col, a.Staff.ID, "")
	}
	if !noUpdatedAtTables[def.Table] {
		cols = append(cols, "updated_at = now()")
	}
	vals = append(vals, id)
	q := fmt.Sprintf("with t as (update %s set %s where %s = $%d returning *) select to_jsonb(t) from t", def.Table, strings.Join(cols, ", "), def.PK, len(vals))
	items, err := queryMapsTx(r.Context(), tx, q, vals...)
	if err != nil {
		if isUniqueErr(err) {
			writeErr(w, 409, "a record with that unique value already exists")
			return
		}
		writeErr(w, 400, "could not update record: "+err.Error())
		return
	}
	if len(items) == 0 {
		writeErr(w, 500, "could not update record")
		return
	}
	row := items[0]
	if def.Versioned {
		rawNew, _ := json.Marshal(row)
		_, _ = tx.Exec(r.Context(), `insert into config_versions (resource_type, resource_id, snapshot, changed_by, note) values ($1,$2,$3::jsonb,$4,'updated')`, def.Name, id, string(rawNew), a.Staff.ID)
	}
	if err := s.logAudit(r.Context(), tx, a, def.Name+".update", def.Name, id, "success", map[string]any{"before": before, "after": row}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save record")
		return
	}
	writeJSON(w, 200, row)
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	id := r.PathValue("id")
	def, ok := resourceByName[name]
	if !ok || def.Group == "hidden" {
		writeErr(w, 404, "unknown resource")
		return
	}
	if !def.Deletable || def.DeletePerm == "" {
		writeErr(w, 405, "this record cannot be deleted directly")
		return
	}
	a := staffFrom(r.Context())
	if !can(r.Context(), def.DeletePerm) {
		writeErr(w, 403, "permission denied: "+def.DeletePerm)
		return
	}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	oldItems, err := queryMapsTx(r.Context(), tx, fmt.Sprintf("select to_jsonb(t) from %s t where t.%s = $1 for update", def.Table, def.PK), id)
	if err != nil || len(oldItems) == 0 {
		writeErr(w, 404, "record not found")
		return
	}
	if def.Versioned {
		raw, _ := json.Marshal(oldItems[0])
		_, _ = tx.Exec(r.Context(), `insert into config_versions (resource_type, resource_id, snapshot, changed_by, note) values ($1,$2,$3::jsonb,$4,'before delete')`, def.Name, id, string(raw), a.Staff.ID)
	}
	res, err := tx.Exec(r.Context(), fmt.Sprintf("delete from %s where %s=$1", def.Table, def.PK), id)
	if err != nil {
		writeErr(w, 400, "could not delete record: the record may be in use")
		return
	}
	if res.RowsAffected() == 0 {
		writeErr(w, 404, "record not found")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, def.Name+".delete", def.Name, id, "success", map[string]any{"before": oldItems[0]}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not delete record")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func sortedPermKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
