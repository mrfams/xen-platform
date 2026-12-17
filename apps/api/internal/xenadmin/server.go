package xenadmin

import (
	"context"
	"io"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schemaFS embed.FS

type Server struct {
	db        *pgxpool.Pool
	mux       *http.ServeMux
	origin    string
	secretKey []byte
	dev       bool
}

type Staff struct {
	ID             string  `json:"id"`
	Email          string  `json:"email"`
	Name           string  `json:"name"`
	RoleKey        string  `json:"role_key"`
	RoleName       string  `json:"role_name,omitempty"`
	Status         string  `json:"status"`
	DepartmentID   *string `json:"department_id"`
	TeamID         *string `json:"team_id"`
	Title          string  `json:"title"`
	EmploymentType string  `json:"employment_type"`
	Phone          string  `json:"phone"`
	Location       string  `json:"location"`
	StartDate      *string `json:"start_date"`
	EndDate        *string `json:"end_date"`
	ManagerID      *string `json:"manager_id"`
	MFAEnabled     bool    `json:"mfa_enabled"`
	LastLoginAt    *string `json:"last_login_at"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

type authCtx struct {
	Staff Staff
	Perms map[string]bool
	Token string
	IP    string
}

type ctxKey string

const authKey ctxKey = "admin_auth"

func staffFrom(ctx context.Context) *authCtx {
	v, _ := ctx.Value(authKey).(*authCtx)
	return v
}

func New(ctx context.Context, db *pgxpool.Pool, origin string, dev bool, secret string) (*Server, error) {
	s := &Server{db: db, origin: origin, dev: dev}
	if secret == "" {
		secret = "dev-admin-secret-key-change-me"
	}
	sum := sha256.Sum256([]byte(secret))
	s.secretKey = sum[:]
	if err := s.migrate(ctx); err != nil {
		return nil, err
	}
	if err := s.seed(ctx); err != nil {
		return nil, err
	}
	s.routes()
	return s, nil
}

func (s *Server) migrate(ctx context.Context) error {
	sqlBytes, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		return err
	}
	// pgx simple protocol executes multiple statements without parameters.
	conn, err := s.db.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, string(sqlBytes)); err != nil {
		return fmt.Errorf("admin schema: %w", err)
	}
	return nil
}

func (s *Server) routes() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("POST /admin/auth/login", s.handleLogin)
	mux.HandleFunc("POST /admin/auth/mfa", s.handleMFAChallenge)
	mux.HandleFunc("POST /admin/auth/logout", s.withAuth(s.handleLogout))
	mux.HandleFunc("GET /admin/auth/me", s.withAuth(s.handleMe))
	mux.HandleFunc("POST /admin/auth/password", s.withAuth(s.handleChangePassword))
	mux.HandleFunc("POST /admin/auth/mfa/setup", s.withAuth(s.handleMFASetup))
	mux.HandleFunc("POST /admin/auth/mfa/enable", s.withAuth(s.handleMFAEnable))
	mux.HandleFunc("POST /admin/auth/mfa/disable", s.withAuth(s.handleMFADisable))
	mux.HandleFunc("GET /admin/meta", s.withAuth(s.handleMeta))
	mux.HandleFunc("GET /admin/overview", s.withAuth(s.handleOverview))
	mux.HandleFunc("GET /admin/search", s.withAuth(s.handleSearch))
	mux.HandleFunc("GET /admin/notifications", s.withAuth(s.handleNotifications))
	mux.HandleFunc("POST /admin/notifications/read-all", s.withAuth(s.handleNotificationsReadAll))
	mux.HandleFunc("POST /admin/notifications/{id}/read", s.withAuth(s.handleNotificationRead))
	mux.HandleFunc("GET /admin/resources/{name}", s.withAuth(s.handleList))
	mux.HandleFunc("GET /admin/resources/{name}/{id}", s.withAuth(s.handleGet))
	mux.HandleFunc("POST /admin/resources/{name}", s.withAuth(s.handleCreate))
	mux.HandleFunc("PATCH /admin/resources/{name}/{id}", s.withAuth(s.handleUpdate))
	mux.HandleFunc("DELETE /admin/resources/{name}/{id}", s.withAuth(s.handleDelete))
	mux.HandleFunc("GET /admin/options/{name}", s.withAuth(s.handleOptions))
	mux.Handle("GET /admin/customers/organizations", s.withAuth(http.HandlerFunc(s.handleOrgList)))
	mux.Handle("GET /admin/customers/organizations/{id}", s.withAuth(http.HandlerFunc(s.handleOrgDetail)))
	mux.Handle("PATCH /admin/customers/organizations/{id}", s.withAuth(http.HandlerFunc(s.handleOrgUpdate)))
	mux.Handle("POST /admin/customers/organizations/{id}/status", s.withAuth(http.HandlerFunc(s.handleOrgStatus)))
	mux.Handle("GET /admin/customers/users", s.withAuth(http.HandlerFunc(s.handleUserList)))
	mux.Handle("GET /admin/customers/users/{id}", s.withAuth(http.HandlerFunc(s.handleUserDetail)))
	mux.Handle("PATCH /admin/customers/users/{id}", s.withAuth(http.HandlerFunc(s.handleUserUpdate)))
	mux.Handle("POST /admin/customers/users/{id}/status", s.withAuth(http.HandlerFunc(s.handleUserStatus)))
	mux.Handle("POST /admin/customers/users/{id}/revoke-sessions", s.withAuth(http.HandlerFunc(s.handleUserRevokeSessions)))
	mux.Handle("GET /admin/staff", s.withAuth(http.HandlerFunc(s.handleStaffList)))
	mux.Handle("POST /admin/staff", s.withAuth(http.HandlerFunc(s.handleStaffCreate)))
	mux.Handle("PATCH /admin/staff/{id}", s.withAuth(http.HandlerFunc(s.handleStaffUpdate)))
	mux.Handle("POST /admin/staff/{id}/role", s.withAuth(http.HandlerFunc(s.handleStaffRole)))
	mux.Handle("POST /admin/staff/{id}/status", s.withAuth(http.HandlerFunc(s.handleStaffStatus)))
	mux.Handle("POST /admin/staff/{id}/password", s.withAuth(http.HandlerFunc(s.handleStaffPassword)))
	mux.Handle("GET /admin/access/roles", s.withAuth(http.HandlerFunc(s.handleRolesList)))
	mux.Handle("POST /admin/access/roles", s.withAuth(http.HandlerFunc(s.handleRoleCreate)))
	mux.Handle("PATCH /admin/access/roles/{key}", s.withAuth(http.HandlerFunc(s.handleRoleUpdate)))
	mux.Handle("DELETE /admin/access/roles/{key}", s.withAuth(http.HandlerFunc(s.handleRoleDelete)))
	mux.Handle("POST /admin/access/grants/{id}/revoke", s.withAuth(http.HandlerFunc(s.handleGrantRevoke)))
	mux.Handle("GET /admin/access/sessions", s.withAuth(http.HandlerFunc(s.handleAdminSessions)))
	mux.Handle("POST /admin/access/sessions/{id}/revoke", s.withAuth(http.HandlerFunc(s.handleAdminSessionRevoke)))
	mux.Handle("GET /admin/security/events", s.withAuth(http.HandlerFunc(s.handleSecurityEvents)))
	mux.Handle("GET /admin/security/audit", s.withAuth(http.HandlerFunc(s.handleAuditList)))
	mux.Handle("POST /admin/security/audit/verify", s.withAuth(http.HandlerFunc(s.handleAuditVerify)))
	mux.Handle("GET /admin/security/data-access", s.withAuth(http.HandlerFunc(s.handleDataAccessList)))
	mux.Handle("GET /admin/approvals", s.withAuth(http.HandlerFunc(s.handleApprovalsList)))
	mux.Handle("POST /admin/approvals/{id}/decide", s.withAuth(http.HandlerFunc(s.handleApprovalDecide)))
	mux.Handle("POST /admin/billing/subscriptions", s.withAuth(http.HandlerFunc(s.handleSubscriptionCreate)))
	mux.Handle("POST /admin/billing/subscriptions/{id}/change-plan", s.withAuth(http.HandlerFunc(s.handleSubscriptionChangePlan)))
	mux.Handle("POST /admin/billing/subscriptions/{id}/cancel", s.withAuth(http.HandlerFunc(s.handleSubscriptionCancel)))
	mux.Handle("POST /admin/billing/subscriptions/{id}/renew", s.withAuth(http.HandlerFunc(s.handleSubscriptionRenew)))
	mux.Handle("POST /admin/billing/invoices/{id}/payments", s.withAuth(http.HandlerFunc(s.handleInvoicePayment)))
	mux.Handle("POST /admin/billing/payments/{id}/refund", s.withAuth(http.HandlerFunc(s.handleRefundRequest)))
	mux.Handle("POST /admin/finance/expenses/{id}/decide", s.withAuth(http.HandlerFunc(s.handleExpenseDecide)))
	mux.Handle("GET /admin/support/tickets/{id}/messages", s.withAuth(http.HandlerFunc(s.handleTicketMessages)))
	mux.Handle("POST /admin/support/tickets/{id}/messages", s.withAuth(http.HandlerFunc(s.handleTicketMessageCreate)))
	mux.Handle("POST /admin/support/tickets/{id}/assign", s.withAuth(http.HandlerFunc(s.handleTicketAssign)))
	mux.Handle("POST /admin/support/tickets/{id}/status", s.withAuth(http.HandlerFunc(s.handleTicketStatus)))
	mux.Handle("POST /admin/support/tickets/{id}/escalate", s.withAuth(http.HandlerFunc(s.handleTicketEscalate)))
	mux.Handle("POST /admin/ai/providers/{id}/secret", s.withAuth(http.HandlerFunc(s.handleAIProviderSecret)))
	mux.Handle("POST /admin/ai/agents/{id}/deploy", s.withAuth(http.HandlerFunc(s.handleAgentDeploy)))
	mux.Handle("POST /admin/ai/agents/{id}/rollback", s.withAuth(http.HandlerFunc(s.handleAgentRollback)))
	mux.Handle("GET /admin/ai/overview", s.withAuth(http.HandlerFunc(s.handleAIOverview)))
	mux.Handle("POST /admin/platform/announcements/{id}/publish", s.withAuth(http.HandlerFunc(s.handleAnnouncementPublish)))
	mux.Handle("POST /admin/platform/integrations/{id}/check", s.withAuth(http.HandlerFunc(s.handleIntegrationCheck)))
	mux.Handle("GET /admin/platform/versions", s.withAuth(http.HandlerFunc(s.handleConfigVersions)))
	mux.Handle("POST /admin/platform/versions/{id}/restore", s.withAuth(http.HandlerFunc(s.handleConfigRestore)))
	mux.Handle("POST /admin/comms/send", s.withAuth(http.HandlerFunc(s.handleCommSend)))
	mux.Handle("POST /admin/ops/services/{id}/check", s.withAuth(http.HandlerFunc(s.handleServiceCheck)))
	mux.Handle("POST /admin/ops/services/check-all", s.withAuth(http.HandlerFunc(s.handleServiceCheckAll)))
	mux.Handle("GET /admin/ops/jobs", s.withAuth(http.HandlerFunc(s.handleJobs)))
	mux.Handle("POST /admin/ops/incidents/{id}/update", s.withAuth(http.HandlerFunc(s.handleIncidentUpdate)))
	mux.Handle("GET /admin/analytics", s.withAuth(http.HandlerFunc(s.handleAnalytics)))
	mux.Handle("GET /admin/analytics/export", s.withAuth(http.HandlerFunc(s.handleAnalyticsExport)))
	mux.Handle("GET /admin/assistant/playbooks", s.withAuth(http.HandlerFunc(s.handlePlaybooks)))
	mux.Handle("POST /admin/assistant/run", s.withAuth(http.HandlerFunc(s.handleAssistantRun)))
	mux.Handle("GET /admin/settings/internal", s.withAuth(http.HandlerFunc(s.handleSettingsGet)))
	mux.Handle("PATCH /admin/settings/internal", s.withAuth(http.HandlerFunc(s.handleSettingsUpdate)))
	mux.HandleFunc("OPTIONS /", s.handleOptionsPreflight)
	s.mux = mux
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	defer func() {
		if rec := recover(); rec != nil {
			log.Printf("panic %s %s: %v", r.Method, r.URL.Path, rec)
			writeErr(w, 500, "internal error")
		}
	}()
	if s.origin != "" && r.Method != "OPTIONS" {
		o := r.Header.Get("Origin")
		if o == s.origin || o == "" {
			w.Header().Set("Access-Control-Allow-Origin", s.origin)
			w.Header().Set("Vary", "Origin")
		}
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	s.mux.ServeHTTP(w, r)
	if r.URL.Path != "/healthz" {
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, statusFromWriter(w), time.Since(start).Round(time.Millisecond))
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) { w.status = code; w.ResponseWriter.WriteHeader(code) }
func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = 200
	}
	return w.ResponseWriter.Write(b)
}
func statusFromWriter(w http.ResponseWriter) int {
	if sw, ok := w.(*statusWriter); ok && sw.status != 0 {
		return sw.status
	}
	return 200
}

func (s *Server) handleOptionsPreflight(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", s.origin)
	w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PATCH,DELETE,OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization,Content-Type,X-Admin-Token")
	w.Header().Set("Access-Control-Max-Age", "600")
	w.WriteHeader(204)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := s.db.Ping(r.Context()); err != nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "service": "xen-admin", "version": "1.0.0", "time": time.Now().UTC()})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

func decode(r *http.Request, dst any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 2<<20))
	return dec.Decode(dst)
}

func nowISO(t time.Time) string { return t.UTC().Format(time.RFC3339) }
func ipOf(r *http.Request) string {
	if x := r.Header.Get("X-Forwarded-For"); x != "" {
		return strings.TrimSpace(strings.Split(x, ",")[0])
	}
	return r.RemoteAddr
}

func randToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func hashToken(t string) string {
	sum := sha256.Sum256([]byte(t))
	return hex.EncodeToString(sum[:])
}

func isUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
		} else if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func (s *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := ""
		if a := r.Header.Get("Authorization"); strings.HasPrefix(a, "Bearer ") {
			token = strings.TrimSpace(strings.TrimPrefix(a, "Bearer "))
		}
		if token == "" {
			token = r.Header.Get("X-Admin-Token")
		}
		if token == "" {
			writeErr(w, 401, "authentication required")
			return
		}
		var st Staff
		var roleName *string
		row := s.db.QueryRow(r.Context(), `
			select st.id::text, st.email, st.name, st.role_key, r.name, st.status, st.department_id::text, st.team_id::text,
			       st.title, st.employment_type, st.phone, st.location, st.start_date::text, st.end_date::text, st.manager_id::text,
			       st.mfa_enabled, st.last_login_at::text, st.created_at::text, st.updated_at::text
			from sessions se join staff st on st.id = se.staff_id left join roles r on r.key = st.role_key
			where se.token_hash = $1 and se.revoked_at is null and se.expires_at > now()`, hashToken(token))
		var dept, team, start, end, mgr, last *string
		err := row.Scan(&st.ID, &st.Email, &st.Name, &st.RoleKey, &roleName, &st.Status, &dept, &team, &st.Title, &st.EmploymentType, &st.Phone, &st.Location, &start, &end, &mgr, &st.MFAEnabled, &last, &st.CreatedAt, &st.UpdatedAt)
		if err != nil {
			writeErr(w, 401, "invalid or expired session")
			return
		}
		if roleName != nil {
			st.RoleName = *roleName
		}
		st.DepartmentID, st.TeamID, st.StartDate, st.EndDate, st.ManagerID, st.LastLoginAt = dept, team, start, end, mgr, last
		if st.Status != "active" {
			writeErr(w, 403, "staff account is not active")
			return
		}
		perms, err := s.effectivePermissions(r.Context(), st.ID, st.RoleKey)
		if err != nil {
			writeErr(w, 500, "could not load permissions")
			return
		}
		_, _ = s.db.Exec(r.Context(), `update sessions set last_seen_at = now() where token_hash = $1`, hashToken(token))
		ctx := context.WithValue(r.Context(), authKey, &authCtx{Staff: st, Perms: perms, Token: token, IP: ipOf(r)})
		next(w, r.WithContext(ctx))
	}
}

func (s *Server) roleChain(ctx context.Context, roleKey string) ([]string, error) {
	var chain []string
	seen := map[string]bool{}
	cur := roleKey
	for cur != "" && len(chain) < 12 {
		if seen[cur] {
			break
		}
		seen[cur] = true
		chain = append(chain, cur)
		var parent *string
		if err := s.db.QueryRow(ctx, `select parent_key from roles where key = $1`, cur).Scan(&parent); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				break
			}
			return nil, err
		}
		if parent == nil {
			break
		}
		cur = *parent
	}
	return chain, nil
}

func (s *Server) effectivePermissions(ctx context.Context, staffID, roleKey string) (map[string]bool, error) {
	out := map[string]bool{}
	if roleKey == "owner" {
		for _, k := range allPermissionKeys() {
			out[k] = true
		}
		return out, nil
	}
	chain, err := s.roleChain(ctx, roleKey)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `select permission from role_permissions where role_key = any($1)`, chain)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		if validPermission(p) {
			out[p] = true
		}
	}
	rows2, err := s.db.Query(ctx, `select permission from access_grants where staff_id=$1 and revoked_at is null and expires_at > now()`, staffID)
	if err != nil {
		return nil, err
	}
	defer rows2.Close()
	for rows2.Next() {
		var p string
		if err := rows2.Scan(&p); err != nil {
			return nil, err
		}
		if validPermission(p) {
			out[p] = true
		}
	}
	return out, nil
}

func can(ctx context.Context, perm string) bool {
	a := staffFrom(ctx)
	if a == nil {
		return false
	}
	if a.Staff.RoleKey == "owner" {
		return true
	}
	if perm == "" {
		return true
	}
	return a.Perms[perm]
}

func requirePerm(w http.ResponseWriter, r *http.Request, perm string) bool {
	if !can(r.Context(), perm) {
		writeErr(w, 403, "permission denied: "+perm)
		return false
	}
	return true
}

// LogAudit appends one row to the tamper-evident hash chain.
func (s *Server) logAudit(ctx context.Context, tx pgx.Tx, a *authCtx, action, resType, resID, outcome string, payload map[string]any) error {
	if payload == nil {
		payload = map[string]any{}
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	text := string(raw)
	if _, err := tx.Exec(ctx, `select pg_advisory_xact_lock(918273645)`); err != nil {
		return err
	}
	var prev string
	err = tx.QueryRow(ctx, `select entry_hash from audit_log order by id desc limit 1`).Scan(&prev)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	actorID, email, name := "", "", ""
	if a != nil {
		actorID, email, name = a.Staff.ID, a.Staff.Email, a.Staff.Name
	}
	h := sha256.Sum256([]byte(strings.Join([]string{prev, actorID, email, action, resType, resID, outcome, text}, "|")))
	entry := hex.EncodeToString(h[:])
	_, err = tx.Exec(ctx, `insert into audit_log (actor_id, actor_email, actor_name, action, resource_type, resource_id, outcome, context, context_text, prev_hash, entry_hash)
		values (nullif($1,'')::uuid, $2, $3, $4, $5, $6, $7, $8::jsonb, $9, $10, $11)`, actorID, email, name, action, resType, resID, outcome, text, text, prev, entry)
	return err
}

func (s *Server) audit(a *authCtx, r *http.Request, action, resType, resID, outcome string, payload map[string]any) {
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		log.Printf("audit begin: %v", err)
		return
	}
	defer tx.Rollback(r.Context())
	if err := s.logAudit(r.Context(), tx, a, action, resType, resID, outcome, payload); err != nil {
		log.Printf("audit insert: %v", err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		log.Printf("audit commit: %v", err)
	}
}

func (s *Server) securityEvent(ctx context.Context, tx pgx.Tx, kind, severity, email, detail, resType, resID, ip, ua string, staffID string) {
	_, err := tx.Exec(ctx, `insert into security_events (kind, severity, actor_staff_id, actor_email, ip, user_agent, detail, resource_type, resource_id)
		values ($1,$2,nullif($3,'')::uuid,$4,$5,$6,$7,$8,$9)`, kind, severity, staffID, email, ip, ua, detail, resType, resID)
	if err != nil {
		log.Printf("security event: %v", err)
	}
}

func (s *Server) logDataAccess(ctx context.Context, a *authCtx, resType, resID, action, reason string) {
	if a == nil {
		return
	}
	_, _ = s.db.Exec(ctx, `insert into data_access_log (staff_id, staff_email, resource_type, resource_id, action, reason) values ($1,$2,$3,$4,$5,$6)`, a.Staff.ID, a.Staff.Email, resType, resID, action, reason)
}

func (s *Server) notifyStaffTx(ctx context.Context, tx pgx.Tx, staffID, kind, title, body, link string) {
	_, _ = tx.Exec(ctx, `insert into notifications (staff_id, kind, title, body, link) values ($1,$2,$3,$4,$5)`, staffID, kind, title, body, link)
}

func (s *Server) notifyApproversTx(ctx context.Context, tx pgx.Tx, kind, title, body, link string) {
	_, _ = tx.Exec(ctx, `insert into notifications (staff_id, kind, title, body, link)
		select distinct st.id, $1, $2, $3, $4 from staff st
		where st.status = 'active' and (st.role_key in ('owner','super_admin','executive','security_admin')
			or exists (select 1 from role_permissions rp where rp.role_key = st.role_key and rp.permission = 'approvals.decide'))`, kind, title, body, link)
}

func (s *Server) logSecurity(r *http.Request, kind, severity, email, detail, resType, resID, staffID string) {
	if _, err := s.db.Exec(r.Context(), `insert into security_events (kind, severity, actor_staff_id, actor_email, ip, user_agent, detail, resource_type, resource_id)
		values ($1,$2,nullif($3,'')::uuid,$4,$5,$6,$7,$8,$9)`, kind, severity, staffID, email, ipOf(r), r.UserAgent(), detail, resType, resID); err != nil {
		log.Printf("security event: %v", err)
	}
}

func parseInt(s string, def, min, max int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	if n < min {
		return min
	}
	if n > max {
		return max
	}
	return n
}

func (s *Server) requireDB(w http.ResponseWriter) bool {
	if s.db == nil {
		writeErr(w, 503, "database unavailable")
		return false
	}
	return true
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
