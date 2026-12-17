package xenadmin

import (
	"fmt"
	"net/http"
	"strings"
)

func (s *Server) handleConfigVersions(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "platform.read") {
		return
	}
	args := []any{}
	where := []string{}
	arg := func(v any) string { args = append(args, v); return fmt.Sprintf("$%d", len(args)) }
	if rt := strings.TrimSpace(r.URL.Query().Get("resource_type")); rt != "" {
		where = append(where, "v.resource_type = "+arg(rt))
	}
	if rid := strings.TrimSpace(r.URL.Query().Get("resource_id")); rid != "" {
		where = append(where, "v.resource_id = "+arg(rid))
	}
	clause := ""
	if len(where) > 0 {
		clause = " where " + strings.Join(where, " and ")
	}
	items, err := s.queryMaps(r.Context(), `select v.id, v.resource_type, v.resource_id, v.snapshot, v.note, v.changed_at,
		coalesce(st.name,'System') as changed_by_name, coalesce(st.email,'') as changed_by_email
		from config_versions v left join staff st on st.id=v.changed_by`+clause+` order by v.id desc limit 200`, args...)
	if err != nil {
		writeErr(w, 500, "could not load configuration history")
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}
