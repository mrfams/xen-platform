package xenadmin

import (
	"fmt"
	"net/http"
	"strings"
)

type ticketAccess struct {
	ID, Number, Status, Priority               string
	TenantID, AssigneeID, TeamID, DepartmentID *string
	CreatedBy                                  *string
}

func (s *Server) loadTicket(r *http.Request, id string) (*ticketAccess, bool) {
	if !isUUID(id) {
		return nil, false
	}
	t := &ticketAccess{}
	err := s.db.QueryRow(r.Context(), `select id::text, number, status, priority, tenant_id::text, assignee_id::text, team_id::text, department_id::text, created_by::text from tickets where id=$1`, id).
		Scan(&t.ID, &t.Number, &t.Status, &t.Priority, &t.TenantID, &t.AssigneeID, &t.TeamID, &t.DepartmentID, &t.CreatedBy)
	if err != nil {
		return nil, false
	}
	return t, true
}

func (s *Server) canAccessTicket(r *http.Request, t *ticketAccess) bool {
	a := staffFrom(r.Context())
	if can(r.Context(), "support.read.all") {
		return true
	}
	if t.AssigneeID != nil && *t.AssigneeID == a.Staff.ID {
		return true
	}
	if t.DepartmentID != nil && a.Staff.DepartmentID != nil && *t.DepartmentID == *a.Staff.DepartmentID {
		return true
	}
	if t.TeamID != nil && a.Staff.TeamID != nil && *t.TeamID == *a.Staff.TeamID {
		return true
	}
	return false
}

func (s *Server) handleTicketMessages(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "support.read") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid ticket id")
		return
	}
	t, ok := s.loadTicket(r, id)
	if !ok {
		writeErr(w, 404, "ticket not found")
		return
	}
	if !s.canAccessTicket(r, t) {
		writeErr(w, 403, "ticket is outside your assigned team")
		return
	}
	items, err := s.queryMaps(r.Context(), `select id, ticket_id::text as ticket_id, author_type, author_id::text as author_id, author_name, body, internal, created_at
		from ticket_messages where ticket_id=$1 order by created_at asc`, id)
	if err != nil {
		writeErr(w, 500, "could not load messages")
		return
	}
	canConversations := can(r.Context(), "support.conversations.read")
	out := make([]map[string]any, 0, len(items))
	hasCustomer := false
	for _, m := range items {
		internal, _ := m["internal"].(bool)
		if !internal {
			hasCustomer = true
			if !canConversations {
				continue
			}
		}
		out = append(out, m)
	}
	if hasCustomer && canConversations {
		s.logDataAccess(r.Context(), staffFrom(r.Context()), "ticket_conversation", id, "view", "Read customer support conversation")
	}
	writeJSON(w, 200, map[string]any{"items": out, "conversation_access": canConversations, "ticket": map[string]any{"id": t.ID, "number": t.Number, "status": t.Status, "priority": t.Priority, "tenant_id": t.TenantID, "assignee_id": t.AssigneeID, "team_id": t.TeamID, "department_id": t.DepartmentID}})
}

func (s *Server) handleTicketMessageCreate(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "support.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid ticket id")
		return
	}
	var in struct {
		Body       string `json:"body"`
		Internal   bool   `json:"internal"`
		AuthorType string `json:"author_type"`
		AuthorName string `json:"author_name"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	in.Body = strings.TrimSpace(in.Body)
	if in.Body == "" {
		writeErr(w, 400, "message body is required")
		return
	}
	t, ok := s.loadTicket(r, id)
	if !ok {
		writeErr(w, 404, "ticket not found")
		return
	}
	if !s.canAccessTicket(r, t) {
		writeErr(w, 403, "ticket is outside your assigned team")
		return
	}
	if in.AuthorType == "" {
		in.AuthorType = "staff"
	}
	if !oneOf(in.AuthorType, "staff", "customer", "system") {
		writeErr(w, 400, "invalid author_type")
		return
	}
	if !in.Internal && !can(r.Context(), "support.conversations.read") {
		writeErr(w, 403, "permission denied: support.conversations.read")
		return
	}
	a := staffFrom(r.Context())
	authorName := a.Staff.Name
	if in.AuthorType == "customer" {
		authorName = strings.TrimSpace(in.AuthorName)
		if authorName == "" {
			authorName = "Customer"
		}
	}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	rows, err := queryMapsTx(r.Context(), tx, `with t as (
		insert into ticket_messages (ticket_id, author_type, author_id, author_name, body, internal) values ($1,$2,$3,$4,$5,$6) returning *) select to_jsonb(t) from t`,
		id, in.AuthorType, a.Staff.ID, authorName, in.Body, in.Internal)
	if err != nil || len(rows) == 0 {
		writeErr(w, 500, "could not add message")
		return
	}
	if in.AuthorType == "staff" && !in.Internal {
		_, _ = tx.Exec(r.Context(), `update tickets set first_response_at=coalesce(first_response_at, now()), status=case when status='open' then 'in_progress' else status end, updated_at=now() where id=$1`, id)
	} else {
		_, _ = tx.Exec(r.Context(), `update tickets set updated_at=now() where id=$1`, id)
	}
	if err := s.logAudit(r.Context(), tx, a, "ticket.message", "ticket", id, "success", map[string]any{"internal": in.Internal, "author_type": in.AuthorType, "preview": truncate(in.Body, 200)}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not save message")
		return
	}
	writeJSON(w, 201, rows[0])
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func (s *Server) handleTicketAssign(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "support.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid ticket id")
		return
	}
	var in struct {
		AssigneeID string `json:"assignee_id"`
		TeamID     string `json:"team_id"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	if in.AssigneeID != "" && !isUUID(in.AssigneeID) {
		writeErr(w, 400, "invalid assignee_id")
		return
	}
	if in.TeamID != "" && !isUUID(in.TeamID) {
		writeErr(w, 400, "invalid team_id")
		return
	}
	t, ok := s.loadTicket(r, id)
	if !ok {
		writeErr(w, 404, "ticket not found")
		return
	}
	if !s.canAccessTicket(r, t) {
		writeErr(w, 403, "ticket is outside your assigned team")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	var teamID, deptID any
	teamID = in.TeamID
	if in.AssigneeID != "" {
		var stDept, stTeam *string
		if err := tx.QueryRow(r.Context(), `select department_id::text, team_id::text from staff where id=$1 and status='active'`, in.AssigneeID).Scan(&stDept, &stTeam); err != nil {
			writeErr(w, 400, "assignee not found or not active")
			return
		}
		if in.TeamID == "" {
			teamID = stTeam
		}
		deptID = stDept
	} else {
		if in.TeamID != "" {
			if err := tx.QueryRow(r.Context(), `select department_id::text from teams where id=$1`, in.TeamID).Scan(&deptID); err != nil {
				writeErr(w, 400, "team not found")
				return
			}
		}
	}
	if in.TeamID == "" && in.AssigneeID == "" {
		writeErr(w, 400, "assignee_id or team_id is required")
		return
	}
	if _, err := tx.Exec(r.Context(), `update tickets set assignee_id=nullif($1,'')::uuid, team_id=$2, department_id=coalesce($3, department_id), updated_at=now() where id=$4`, in.AssigneeID, teamID, deptID, id); err != nil {
		writeErr(w, 500, "could not assign ticket")
		return
	}
	if err := s.logAudit(r.Context(), tx, a, "ticket.assign", "ticket", id, "success", map[string]any{"assignee_id": in.AssigneeID, "team_id": in.TeamID}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if in.AssigneeID != "" && in.AssigneeID != a.Staff.ID {
		s.notifyStaffTx(r.Context(), tx, in.AssigneeID, "support", "Ticket "+t.Number+" assigned to you", "Priority: "+t.Priority, "/support")
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not assign ticket")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleTicketStatus(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "support.manage") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid ticket id")
		return
	}
	var in struct {
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	if !oneOf(in.Status, "open", "pending", "in_progress", "resolved", "closed") {
		writeErr(w, 400, "invalid ticket status")
		return
	}
	t, ok := s.loadTicket(r, id)
	if !ok {
		writeErr(w, 404, "ticket not found")
		return
	}
	if !s.canAccessTicket(r, t) {
		writeErr(w, 403, "ticket is outside your assigned team")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	if in.Status == "resolved" || in.Status == "closed" {
		_, err = tx.Exec(r.Context(), `update tickets set status=$1, resolved_at=coalesce(resolved_at, now()), updated_at=now() where id=$2`, in.Status, id)
	} else {
		_, err = tx.Exec(r.Context(), `update tickets set status=$1, resolved_at=null, updated_at=now() where id=$2`, in.Status, id)
	}
	if err != nil {
		writeErr(w, 500, "could not update ticket status")
		return
	}
	if strings.TrimSpace(in.Note) != "" {
		_, _ = tx.Exec(r.Context(), `insert into ticket_messages (ticket_id, author_type, author_id, author_name, body, internal) values ($1,'system',$2,$3,$4,true)`, id, a.Staff.ID, a.Staff.Name, "Status changed to "+in.Status+": "+in.Note)
	}
	if err := s.logAudit(r.Context(), tx, a, "ticket.status", "ticket", id, "success", map[string]any{"from": t.Status, "to": in.Status, "note": in.Note}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not update ticket")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "status": in.Status})
}

func (s *Server) handleTicketEscalate(w http.ResponseWriter, r *http.Request) {
	if !requirePerm(w, r, "support.escalate") {
		return
	}
	id := r.PathValue("id")
	if !isUUID(id) {
		writeErr(w, 400, "invalid ticket id")
		return
	}
	var in struct {
		Reason   string `json:"reason"`
		Priority string `json:"priority"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, 400, "invalid request")
		return
	}
	if strings.TrimSpace(in.Reason) == "" {
		writeErr(w, 400, "escalation reason is required")
		return
	}
	if in.Priority != "" && !oneOf(in.Priority, "low", "normal", "high", "urgent") {
		writeErr(w, 400, "invalid priority")
		return
	}
	t, ok := s.loadTicket(r, id)
	if !ok {
		writeErr(w, 404, "ticket not found")
		return
	}
	if !s.canAccessTicket(r, t) {
		writeErr(w, 403, "ticket is outside your assigned team")
		return
	}
	a := staffFrom(r.Context())
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeErr(w, 500, "database error")
		return
	}
	defer tx.Rollback(r.Context())
	priority := t.Priority
	if in.Priority != "" {
		priority = in.Priority
	} else if priority == "normal" || priority == "low" {
		priority = "high"
	}
	if _, err := tx.Exec(r.Context(), `update tickets set escalated=true, escalation_reason=$1, priority=$2, updated_at=now() where id=$3`, strings.TrimSpace(in.Reason), priority, id); err != nil {
		writeErr(w, 500, "could not escalate ticket")
		return
	}
	_, _ = tx.Exec(r.Context(), `insert into ticket_messages (ticket_id, author_type, author_id, author_name, body, internal) values ($1,'system',$2,$3,$4,true)`, id, a.Staff.ID, a.Staff.Name, "Ticket escalated: "+strings.TrimSpace(in.Reason))
	if err := s.logAudit(r.Context(), tx, a, "ticket.escalate", "ticket", id, "success", map[string]any{"reason": in.Reason, "priority": priority}); err != nil {
		writeErr(w, 500, "could not write audit log")
		return
	}
	s.notifyApproversTx(r.Context(), tx, "support", "Ticket escalated: "+t.Number, strings.TrimSpace(in.Reason), "/support")
	if err := tx.Commit(r.Context()); err != nil {
		writeErr(w, 500, "could not escalate ticket")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "priority": priority})
}

func ticketSummary(t *ticketAccess) string {
	return fmt.Sprintf("%s (%s)", t.Number, t.Status)
}
