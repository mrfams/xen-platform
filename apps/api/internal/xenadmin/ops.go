package xenadmin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type serviceCheckResult struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	OldStatus string `json:"old_status"`
	Version   string `json:"version"`
	Error     string `json:"error"`
}

func probeService(ctx context.Context, endpoint string) (status, version, errMsg string) {
	client := &http.Client{Timeout: 6 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "down", "", "invalid health URL"
	}
	resp, err := client.Do(req)
	if err != nil {
		return "down", "", truncate(err.Error(), 300)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 16*1024))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "down", "", fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
	var payload map[string]any
	if json.Unmarshal(body, &payload) == nil {
		if v, ok := payload["version"].(string); ok {
			version = v
		}
	}
	return "operational", version, ""
}

func (s *Server) runServiceCheck(ctx context.Context, id string) (serviceCheckResult, error) {
	var name, endpoint, oldStatus, oldVersion string
	if err := s.db.QueryRow(ctx, `select name, endpoint, status, version from services where id=$1`, id).Scan(&name, &endpoint, &oldStatus, &oldVersion); err != nil {
		return serviceCheckResult{}, fmt.Errorf("service not found")
	}
	res := serviceCheckResult{ID: id, Name: name, OldStatus: oldStatus, Version: oldVersion}
	if strings.TrimSpace(endpoint) == "" {
		res.Status = "unknown"
		res.Error = "no health URL configured"
		res.Version = oldVersion
		return res, nil
	}
	status, version, errMsg := probeService(ctx, endpoint)
	res.Status = status
	res.Error = errMsg
	if version != "" {
		res.Version = version
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return res, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `update services set status=$1, version=case when $2 <> '' then $2 else version end, last_checked_at=now(), last_error=$3, updated_at=now() where id=$4`, status, version, errMsg, id); err != nil {
		return res, err
	}
	if status != oldStatus {
		if status == "down" {
			_, _ = tx.Exec(ctx, `insert into notifications (staff_id, kind, title, body, link)
				select distinct st.id, 'incident', 'Service is down: '||$1, $2, '/engineering' from staff st
				where st.status='active' and (st.role_key in ('owner','super_admin','engineer') or exists (select 1 from role_permissions rp where rp.role_key=st.role_key and rp.permission='ops.manage'))`, name, truncate(errMsg, 300))
		}
		a := &authCtx{Staff: Staff{ID: "", Email: "system@xen.local", Name: "Health checker"}}
		_ = s.logAudit(ctx, tx, a, "service.status_change", "service", id, "success", map[string]any{"name": name, "from": oldStatus, "to": status, "error": errMsg})
	}
	if err := tx.Commit(ctx); err != nil {
		return res, err
	}
	return res, nil
}

func (s *Server) handleServiceCheck(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "ops.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid service id")
		return
	}
	res, err := s.runServiceCheck(r.Context(), id)
	if err != nil {
		writeErr(w, 404, err.Error())
		return
	}
	a := staffFrom(r.Context())
	s.audit(a, r, "service.check", "service", id, "success", map[string]any{"status": res.Status, "error": res.Error})
	writeJSON(w, 200, map[string]any{"ok": true, "result": res})
}

func (s *Server) handleServiceCheckAll(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "ops.manage") {
		return
	}
	rows, err := s.db.Query(r.Context(), `select id::text from services where endpoint <> '' order by name`)
	if err != nil {
		writeErr(w, 500, "could not load services")
		return
	}
	ids := []string{}
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	results := make([]serviceCheckResult, 0, len(ids))
	for _, id := range ids {
		res, err := s.runServiceCheck(r.Context(), id)
		if err == nil {
			results = append(results, res)
		}
	}
	s.audit(staffFrom(r.Context()), r, "service.check_all", "service", "", "success", map[string]any{"checked": len(results)})
	writeJSON(w, 200, map[string]any{"ok": true, "results": results})
}

func (s *Server) handleJobs(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "ops.read") {
		return
	}
	counts, _ := s.queryMaps(r.Context(), `select status, count(*)::int as count from public.outbox group by status`)
	failed, err := s.queryMaps(r.Context(), `select id::text as id, kind, status, attempts, last_error, available_at, created_at, sent_at from public.outbox where status in ('failed','dead') order by available_at desc limit 100`)
	if err != nil {
		failed = []map[string]any{}
	}
	queued, _ := s.queryMaps(r.Context(), `select count(*)::int as pending, count(*) filter (where available_at <= now())::int as due from public.outbox where status='pending'`)
	writeJSON(w, 200, map[string]any{"counts": counts, "failed": failed, "queue": queued})
}

func (s *Server) handleIncidentUpdate(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "ops.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid incident id")
		return
	}
	var in struct {
		Status     string `json:"status"`
		Body       string `json:"body"`
		RootCause  string `json:"root_cause"`
		Resolution string `json:"resolution"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	if !oneOf(in.Status, "open", "investigating", "identified", "monitoring", "resolved") {
		writeErr(w, 400, "invalid incident status")
		return
	}
	in.Body = strings.TrimSpace(in.Body)
	if in.Body == "" {
		writeErr(w, 400, "update body is required")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var number, oldStatus string
	if err := tx.QueryRow(r.Context(), `select number, status from incidents where id=$1 for update`, id).Scan(&number, &oldStatus); err != nil {
		writeErr(w, 404, "incident not found")
		return
	}
	_, err = tx.Exec(r.Context(), `update incidents set status=$1, resolved_at=case when $1='resolved' then coalesce(resolved_at, now()) else null end,
		root_cause=coalesce(nullif($2,''), root_cause), resolution=coalesce(nullif($3,''), resolution), updated_at=now() where id=$4`, in.Status, in.RootCause, in.Resolution, id)
	if err != nil {
		writeErr(w, 500, "could not update incident")
		return
	}
	if _, err := tx.Exec(r.Context(), `insert into incident_updates (incident_id, author_id, status, body) values ($1,$2,$3,$4)`, id, a.Staff.ID, in.Status, in.Body); err != nil {
		writeErr(w, 500, "could not add incident update")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, "incident.update", "incident", id, "success", map[string]any{"number": number, "from": oldStatus, "to": in.Status, "body": truncate(in.Body, 300)}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not update incident")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "status": in.Status})
}
