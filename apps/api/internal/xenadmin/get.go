package xenadmin

import (
	"fmt"
	"net/http"
)

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	id := r.PathValue("id")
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
	rows, err := s.queryMaps(r.Context(), fmt.Sprintf("select to_jsonb(t) from %s t where t.%s = $1", def.Table, def.PK), id)
	if err != nil || len(rows) == 0 {
		writeErr(w, 404, "record not found")
		return
	}
	if def.Special == "sensitive" {
		s.logDataAccess(r.Context(), a, name, id, "view", def.Label+" detail view")
	}
	writeJSON(w, 200, rows[0])
}
