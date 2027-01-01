package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"flow/api/internal/accounting"
	"flow/api/internal/app"
	"flow/api/internal/audit"
	"flow/api/internal/db"
	"flow/api/internal/hr"
	"flow/api/internal/httpx"
	"flow/api/internal/meta"
	"flow/api/internal/money"
	"flow/api/internal/outbox"
	"flow/api/internal/pack"
	"flow/api/internal/payroll"
	"flow/api/internal/push"
	"flow/api/internal/rulcalc"
	"flow/api/internal/rules"

	"github.com/jackc/pgx/v5"
)

// Server wires every service.
type Server struct {
	Store   *db.Store
	App     *app.Service
	HR      *hr.Service
	Payroll *payroll.Service
	Acct    *accounting.Service
	Rules   *rules.Service
	Meta    *meta.Service
	Push    *push.Service
	Resend  string // API key; empty = outbox only
	From    string
}

// Routes returns the full mux. Auth middleware is applied by the caller.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	s.app(mux)
	s.hr(mux)
	s.pay(mux)
	s.payroll47(mux)
	s.acct(mux)
	s.flex(mux)
	s.ops(mux)
	s.public(mux)
	s.org(mux)
	s.offboard(mux)
	s.tenantPurge(mux)
	s.featureFlags(mux)
	s.quotas(mux)
	s.notifications(mux)
	s.agents(mux)
	s.oidc(mux)
	s.scim(mux)
	s.scimTokenRoutes(mux)
	s.sso(mux)
	s.connectors(mux)
	s.mcp(mux)
	s.pushRoutes(mux)
	s.reportsExtras(mux)
	mux.HandleFunc("POST /v1/oauth/token", s.oauthToken)
	return mux
}

func (s *Server) tenant(ctx context.Context, fn func(pgx.Tx) error) error {
	return s.Store.WithTenant(ctx, httpx.TenantID(ctx), httpx.UserID(ctx), fn)
}

func (s *Server) app(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/auth/signup", func(w http.ResponseWriter, r *http.Request) {
		var in app.SignupInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.App.Signup(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		s.setAuthCookies(w, r, out)
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("POST /v1/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.App.Login(r.Context(), in.Email, in.Password)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		s.setAuthCookies(w, r, out)
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/auth/refresh", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Refresh string `json:"refresh"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if in.Refresh == "" {
			if c, cerr := r.Cookie(app.CookieRefresh); cerr == nil {
				in.Refresh = c.Value
			}
		}
		out, err := s.App.Refresh(r.Context(), in.Refresh)
		if err != nil {
			s.clearAuthCookies(w, r)
			httpx.WriteError(w, err)
			return
		}
		s.setAuthCookies(w, r, out)
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/auth/forgot", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Email string `json:"email"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		_ = s.App.ForgotPassword(r.Context(), in.Email)
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/auth/reset", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Token    string `json:"token"`
			Password string `json:"password"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.App.ResetPassword(r.Context(), in.Token, in.Password); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/auth/verify", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Token string `json:"token"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.App.VerifyEmail(r.Context(), in.Token); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "verified"})
	})
	mux.HandleFunc("POST /v1/auth/verify-email", func(w http.ResponseWriter, r *http.Request) {
		sent, err := s.App.RequestEmailVerification(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		status := "sent"
		if !sent {
			status = "already_verified"
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": status})
	})
	mux.HandleFunc("POST /v1/auth/password", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			CurrentPassword string `json:"current_password"`
			NewPassword     string `json:"new_password"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.App.ChangePassword(r.Context(), in.CurrentPassword, in.NewPassword); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/auth/mfa/verify", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Challenge string `json:"challenge"`
			Code      string `json:"code"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.App.VerifyMFA(r.Context(), in.Challenge, in.Code)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		s.setAuthCookies(w, r, out)
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/auth/mfa/enroll", func(w http.ResponseWriter, r *http.Request) {
		secret, err := s.App.EnrollMFA(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"secret": secret, "otp_auth_url": "otpauth://totp/Flow?secret=" + secret})
	})
	mux.HandleFunc("POST /v1/auth/mfa/confirm", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Code string `json:"code"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		codes, err := s.App.ConfirmMFA(r.Context(), in.Code)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"status": "enabled", "recovery_codes": codes})
	})
	mux.HandleFunc("POST /v1/auth/mfa/disable", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Code string `json:"code"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.App.DisableMFA(r.Context(), in.Code); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "disabled"})
	})
	mux.HandleFunc("POST /v1/auth/revoke-all", func(w http.ResponseWriter, r *http.Request) {
		if err := s.App.RevokeAllSessions(r.Context()); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "revoked"})
	})
	mux.HandleFunc("POST /v1/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		// Revoke the presented tokens so they stop working immediately, then
		// clear the browser cookies.
		toks := []string{}
		if c, err := r.Cookie(app.CookieSession); err == nil {
			toks = append(toks, c.Value)
		}
		if c, err := r.Cookie(app.CookieRefresh); err == nil {
			toks = append(toks, c.Value)
		}
		if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
			toks = append(toks, strings.TrimSpace(strings.TrimPrefix(h, "Bearer ")))
		}
		_ = s.App.LogoutToken(r.Context(), toks...)
		s.clearAuthCookies(w, r)
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/me", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.App.Me(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/tenants", func(w http.ResponseWriter, r *http.Request) {
		rows, err := s.App.ListMemberships(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, rows)
	})
	mux.HandleFunc("GET /v1/me/profile", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.App.MeProfile(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/auth/mfa/status", func(w http.ResponseWriter, r *http.Request) {
		enabled, err := s.App.MFAStatus(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]bool{"enabled": enabled})
	})
	mux.HandleFunc("GET /v1/members", func(w http.ResponseWriter, r *http.Request) {
		rows, err := s.App.ListMembers(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, rows)
	})
	mux.HandleFunc("GET /v1/api-keys", func(w http.ResponseWriter, r *http.Request) {
		rows, err := s.App.ListAPIKeys(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, rows)
	})
	mux.HandleFunc("POST /v1/api-keys/{id}/revoke", func(w http.ResponseWriter, r *http.Request) {
		if err := s.App.RevokeAPIKey(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "revoked"})
	})
	mux.HandleFunc("GET /v1/tenant/export", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		opt := app.ExportOptions{From: q.Get("from"), To: q.Get("to"), Sections: q["sections"]}
		if v := q.Get("audit_limit"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				opt.AuditLimit = n
			}
		}
		out, err := s.App.ExportTenant(r.Context(), opt)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/api-keys", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name   string   `json:"name"`
			Scopes []string `json:"scopes"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, raw, err := s.App.CreateAPIKey(r.Context(), in.Name, in.Scopes)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id, "key": raw})
	})
	mux.HandleFunc("POST /v1/packs/us/install", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		err := s.tenant(r.Context(), func(tx pgx.Tx) error {
			pk, _ := pack.LoadPack("us/2024")
			return pack.InstallPack(r.Context(), tx, httpx.TenantID(r.Context()), pk)
		})
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		_ = s.Meta.EnsureCore(r.Context())
		httpx.WriteJSON(w, 200, map[string]string{"status": "installed", "pack": "us-2024"})
	})
	mux.HandleFunc("POST /v1/packs/uk/install", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		err := s.tenant(r.Context(), func(tx pgx.Tx) error {
			pk, _ := pack.LoadPack("gb/2024")
			return pack.InstallPack(r.Context(), tx, httpx.TenantID(r.Context()), pk)
		})
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		_ = s.Meta.EnsureCore(r.Context())
		httpx.WriteJSON(w, 200, map[string]string{"status": "installed", "pack": "uk-2024"})
	})
	// Generic self-serve pack upload (draft version; tests first).
	mux.HandleFunc("POST /v1/packs/upload", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var p pack.PackJSON
		if err := httpx.DecodeJSON(r, &p); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := p.Validate(); err != nil {
			httpx.WriteError(w, httpx.BadRequest(err.Error()))
			return
		}
		if err := p.Test(); err != nil {
			httpx.WriteError(w, httpx.Unprocessable(err.Error()))
			return
		}
		p.Status = "draft"
		err := s.tenant(r.Context(), func(tx pgx.Tx) error {
			_, err := pack.EnsureCatalogVersionExport(r.Context(), tx, p)
			return err
		})
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]any{"status": "draft", "pack": p.Key, "version": p.Key})
	})
	// Approve a catalog version (human only).
	mux.HandleFunc("POST /v1/packs/{key}/versions/{version}/approve", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if httpx.ActorType(r.Context()) == "agent" {
			httpx.WriteError(w, httpx.Forbidden("the agent cannot approve, post or pay money. A person must do it."))
			return
		}
		v, _ := strconv.Atoi(r.PathValue("version"))
		err := s.tenant(r.Context(), func(tx pgx.Tx) error {
			return pack.ApproveCatalogVersion(r.Context(), tx, r.PathValue("key"), v)
		})
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "published"})
	})
	// Generic install from catalog (published only).
	mux.HandleFunc("POST /v1/packs/install", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Key string `json:"key"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		err := s.tenant(r.Context(), func(tx pgx.Tx) error {
			return pack.InstallCatalogPack(r.Context(), tx, httpx.TenantID(r.Context()), in.Key)
		})
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		_ = s.Meta.EnsureCore(r.Context())
		httpx.WriteJSON(w, 200, map[string]string{"status": "installed", "pack": in.Key})
	})
}

func (s *Server) hr(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/employees", func(w http.ResponseWriter, r *http.Request) {
		var in hr.CreateEmployeeInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.CreateEmployee(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/employees", func(w http.ResponseWriter, r *http.Request) {
		limit, offset := httpx.ParsePagination(r)
		rows, total, err := s.HR.ListEmployees(r.Context(), r.URL.Query().Get("q"), limit, offset)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"items": rows, "total": total})
	})
	mux.HandleFunc("GET /v1/employees/{id}", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.GetEmployee(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/employees/terms", func(w http.ResponseWriter, r *http.Request) {
		var in hr.CreateTermInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.CreateTerm(r.Context(), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/employees/{id}/bank", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Holder        string `json:"holder"`
			RoutingLast4  string `json:"routing_last4"`
			AccountLast4  string `json:"account_last4"`
			AccountNumber string `json:"account_number,omitempty"`
			RoutingNumber string `json:"routing_number,omitempty"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		// Full numbers (optional) are encrypted server-side (AES-GCM)
		// and stored sealed; screens only ever see last-4. Last-4 is
		// derived from full numbers when given.
		sealedAcc, sealedRou := "", ""
		if in.AccountNumber != "" {
			v, serr := payroll.SealFieldValue(in.AccountNumber)
			if serr != nil {
				httpx.WriteError(w, httpx.BadRequest("account number could not be stored securely (FLOW_FIELD_KEY not configured)"))
				return
			}
			sealedAcc = v
			if len(in.AccountNumber) >= 4 {
				in.AccountLast4 = in.AccountNumber[len(in.AccountNumber)-4:]
			}
		}
		if in.RoutingNumber != "" {
			v, serr := payroll.SealFieldValue(in.RoutingNumber)
			if serr != nil {
				httpx.WriteError(w, httpx.BadRequest("routing number could not be stored securely (FLOW_FIELD_KEY not configured)"))
				return
			}
			sealedRou = v
			if len(in.RoutingNumber) >= 4 {
				in.RoutingLast4 = in.RoutingNumber[len(in.RoutingNumber)-4:]
			}
		}
		if err := s.HR.SetBankSealed(r.Context(), r.PathValue("id"), in.Holder, in.RoutingLast4, in.AccountLast4, sealedAcc, sealedRou); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if sealedAcc != "" || sealedRou != "" {
			_ = s.Payroll.RecordFieldKeyVersion(r.Context(), "employee_bank", payroll.FieldKeyVersion())
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/time-entries", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EmployeeID string `json:"employee_id"`
			WorkDate   string `json:"work_date"`
			Kind       string `json:"kind"`
			Hours      string `json:"hours"`
			Note       string `json:"note"`
			Status     string `json:"status"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.AddTimeEntry(r.Context(), in.EmployeeID, in.WorkDate, in.Kind, in.Hours, in.Note, in.Status); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/time-entries/{id}/decide", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Approve bool `json:"approve"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.DecideTimeEntry(r.Context(), r.PathValue("id"), in.Approve); err != nil {
			httpx.WriteError(w, err)
			return
		}
		status := "rejected"
		if in.Approve {
			status = "approved"
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": status})
	})
	mux.HandleFunc("POST /v1/shifts", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EmployeeID string `json:"employee_id"`
			WorkDate   string `json:"work_date"`
			Kind       string `json:"kind"`
			Hours      string `json:"hours"`
			Note       string `json:"note"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.AddShift(r.Context(), in.EmployeeID, in.WorkDate, in.Kind, in.Hours, in.Note); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/shifts", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListShifts(r.Context(), r.URL.Query().Get("employee_id"), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/leave-requests", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EmployeeID string `json:"employee_id"`
			Kind       string `json:"kind"`
			StartDate  string `json:"start_date"`
			EndDate    string `json:"end_date"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.CreateLeave(r.Context(), in.EmployeeID, in.Kind, in.StartDate, in.EndDate)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/leave-requests", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListLeave(r.Context(), r.URL.Query().Get("employee_id"), r.URL.Query().Get("status"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/leave-requests/{id}/decide", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Approve bool `json:"approve"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.DecideLeave(r.Context(), r.PathValue("id"), in.Approve); err != nil {
			httpx.WriteError(w, err)
			return
		}
		status := "rejected"
		if in.Approve {
			status = "approved"
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": status})
	})
	mux.HandleFunc("GET /v1/leave-balances", func(w http.ResponseWriter, r *http.Request) {
		year := 0
		if y := r.URL.Query().Get("year"); y != "" {
			for _, c := range y {
				if c < '0' || c > '9' {
					httpx.WriteError(w, httpx.BadRequest("year must be a number"))
					return
				}
				year = year*10 + int(c-'0')
			}
		}
		out, err := s.HR.ListLeaveBalances(r.Context(), r.URL.Query().Get("employee_id"), year)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/leave-balances", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EmployeeID          string `json:"employee_id"`
			Kind                string `json:"kind"`
			Year                int    `json:"year"`
			EntitledHundredths  int64  `json:"entitled_hundredths"`
			CarryoverHundredths int64  `json:"carryover_hundredths"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.SetLeaveBalance(r.Context(), in.EmployeeID, in.Kind, in.Year, in.EntitledHundredths, in.CarryoverHundredths); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/leave-adjustments", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListLeaveAdjustments(r.Context(), r.URL.Query().Get("employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/leave-adjustments", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EmployeeID      string `json:"employee_id"`
			Kind            string `json:"kind"`
			Year            int    `json:"year"`
			DeltaHundredths int64  `json:"delta_hundredths"`
			Reason          string `json:"reason"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.AdjustLeave(r.Context(), in.EmployeeID, in.Kind, in.Year, in.DeltaHundredths, in.Reason); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/time-entries", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListTimeEntries(r.Context(), r.URL.Query().Get("employee_id"), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/attendance-corrections", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListAttendanceCorrections(r.Context(), r.URL.Query().Get("employee_id"), r.URL.Query().Get("status"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/attendance-corrections", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EmployeeID string `json:"employee_id"`
			WorkDate   string `json:"work_date"`
			Kind       string `json:"kind"`
			Hours      string `json:"hours"`
			Reason     string `json:"reason"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.CreateAttendanceCorrection(r.Context(), in.EmployeeID, in.WorkDate, in.Kind, in.Hours, in.Reason)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("POST /v1/attendance-corrections/{id}/decide", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Approve bool `json:"approve"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.DecideAttendanceCorrection(r.Context(), r.PathValue("id"), in.Approve); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/employees/{id}/terminate", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			EndDate string `json:"end_date"`
		}
		_ = httpx.DecodeJSON(r, &in)
		if err := s.HR.TerminateEmployee(r.Context(), r.PathValue("id"), in.EndDate); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "terminated"})
	})
	mux.HandleFunc("POST /v1/departments", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name     string `json:"name"`
			Code     string `json:"code"`
			ParentID string `json:"parent_id"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.CreateDepartment(r.Context(), in.Name, in.Code, in.ParentID)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/departments", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListDepartments(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("PATCH /v1/departments/{id}/meta", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ManagerID     string `json:"manager_employee_id"`
			CostCenterID  string `json:"cost_center_id"`
			EntityID      string `json:"entity_id"`
			EffectiveFrom string `json:"effective_from"`
			EffectiveTo   string `json:"effective_to"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.SetDepartmentMeta(r.Context(), r.PathValue("id"), in.ManagerID, in.CostCenterID, in.EntityID, in.EffectiveFrom, in.EffectiveTo); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/entities", func(w http.ResponseWriter, r *http.Request) {
		var in hr.EntityInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.CreateEntity(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/entities", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListEntities(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("PATCH /v1/entities/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in hr.EntityInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.UpdateEntity(r.Context(), r.PathValue("id"), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/cost-centers", func(w http.ResponseWriter, r *http.Request) {
		var in hr.CostCenterInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.UpsertCostCenter(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/cost-centers", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListCostCenters(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/projects", func(w http.ResponseWriter, r *http.Request) {
		var in hr.ProjectInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.UpsertProject(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/projects", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListProjects(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/positions", func(w http.ResponseWriter, r *http.Request) {
		var in hr.PositionInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.UpsertPosition(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/positions", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListPositions(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/org/assignments", func(w http.ResponseWriter, r *http.Request) {
		var in hr.AssignmentInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.AssignEmployee(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("POST /v1/headcount-plans", func(w http.ResponseWriter, r *http.Request) {
		var in hr.HeadcountPlanInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		err := s.HR.UpsertHeadcountPlan(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/reports/headcount", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.HeadcountReport(r.Context(), r.URL.Query().Get("period_month"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/org-chart", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.OrgChart(r.Context(), r.URL.Query().Get("as_of"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	// Phase 2: HR lifecycle.
	mux.HandleFunc("POST /v1/memberships/{userID}/link-employee", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EmployeeID string `json:"employee_id"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.LinkUserEmployee(r.Context(), r.PathValue("userID"), in.EmployeeID); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("PATCH /v1/employees/{id}/record", func(w http.ResponseWriter, r *http.Request) {
		var fields map[string]any
		if err := httpx.DecodeJSON(r, &fields); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.UpdateEmployeeRecord(r.Context(), r.PathValue("id"), fields); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/employees/{id}/status", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Status string `json:"status"`
			Reason string `json:"reason"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.TransitionStatus(r.Context(), r.PathValue("id"), in.Status, in.Reason); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/employees/{id}/status-history", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListStatusHistory(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/me/employee", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.SelfMe(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/me/payslips", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.SelfPayslips(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("PATCH /v1/me/employee", func(w http.ResponseWriter, r *http.Request) {
		var fields map[string]any
		if err := httpx.DecodeJSON(r, &fields); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.SelfUpdate(r.Context(), fields); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/me/leave-requests", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.SelfLeave(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/me/leave-requests", func(w http.ResponseWriter, r *http.Request) {
		if httpx.ActorType(r.Context()) == "agent" {
			httpx.WriteError(w, httpx.Forbidden("the agent cannot request leave. A person must do it."))
			return
		}
		var in struct {
			Kind      string `json:"kind"`
			StartDate string `json:"start_date"`
			EndDate   string `json:"end_date"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.SelfRequestLeave(r.Context(), in.Kind, in.StartDate, in.EndDate)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/me/time-entries", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.SelfTimeEntries(r.Context(), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/me/time-entries", func(w http.ResponseWriter, r *http.Request) {
		if httpx.ActorType(r.Context()) == "agent" {
			httpx.WriteError(w, httpx.Forbidden("the agent cannot add time entries. A person must do it."))
			return
		}
		var in struct {
			WorkDate string `json:"work_date"`
			Kind     string `json:"kind"`
			Hours    string `json:"hours"`
			Note     string `json:"note"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.SelfAddTimeEntry(r.Context(), in.WorkDate, in.Kind, in.Hours, in.Note); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "pending"})
	})
	mux.HandleFunc("GET /v1/me/team", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.TeamList(r.Context(), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/me/payslip/{lineID}/pdf", func(w http.ResponseWriter, r *http.Request) {
		pdf, err := s.HR.PayslipPDF(r.Context(), r.PathValue("lineID"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.WriteHeader(200)
		_, _ = w.Write(pdf)
	})
	mux.HandleFunc("GET /v1/workflow-templates", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListWorkflowTemplates(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/workflow-templates", func(w http.ResponseWriter, r *http.Request) {
		var in hr.WorkflowTemplateInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.CreateWorkflowTemplate(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("POST /v1/workflows/start", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EmployeeID string `json:"employee_id"`
			Kind       string `json:"kind"`
			WorkerType string `json:"worker_type"`
			StartDate  string `json:"start_date"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		n, err := s.HR.StartWorkflow(r.Context(), in.EmployeeID, in.Kind, in.WorkerType, in.StartDate)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]any{"status": "ok", "tasks": n})
	})
	mux.HandleFunc("PATCH /v1/documents/{id}/esign", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EsignStatus string `json:"esign_status"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.SetDocumentEsign(r.Context(), r.PathValue("id"), in.EsignStatus); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/documents/{id}/versions", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ExpiryDate string `json:"expiry_date"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		v, err := s.HR.AddDocumentVersion(r.Context(), r.PathValue("id"), in.ExpiryDate)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]any{"version": v})
	})
	mux.HandleFunc("POST /v1/jobs", func(w http.ResponseWriter, r *http.Request) {
		var in hr.JobInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.CreateJob(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("POST /v1/candidates", func(w http.ResponseWriter, r *http.Request) {
		var in hr.CandidateInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.CreateCandidate(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("POST /v1/candidates/{id}/stage", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Stage string `json:"stage"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.SetCandidateStage(r.Context(), r.PathValue("id"), in.Stage); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/candidates/{id}/interviews", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ScheduledAt string `json:"scheduled_at"`
			Interviewer string `json:"interviewer"`
			Outcome     string `json:"outcome"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.AddInterview(r.Context(), r.PathValue("id"), in.ScheduledAt, in.Interviewer, in.Outcome); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/candidates/{id}/hire", func(w http.ResponseWriter, r *http.Request) {
		var in hr.HireInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.HireCandidate(r.Context(), r.PathValue("id"), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("POST /v1/performance-cycles", func(w http.ResponseWriter, r *http.Request) {
		var in hr.PerformanceCycleInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.CreatePerformanceCycle(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("POST /v1/performance-reviews", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			CycleID    string `json:"cycle_id"`
			EmployeeID string `json:"employee_id"`
			ReviewerID string `json:"reviewer_id"`
			Rating     int    `json:"rating"`
			Summary    string `json:"summary"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.SubmitReview(r.Context(), in.CycleID, in.EmployeeID, in.ReviewerID, in.Rating, in.Summary); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/performance-cycles/{id}/calibration", func(w http.ResponseWriter, r *http.Request) {
		rows, total, err := s.HR.CalibrationReport(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"rows": rows, "total_rating": total, "count": len(rows)})
	})
	mux.HandleFunc("POST /v1/goals", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EmployeeID         string `json:"employee_id"`
			Title              string `json:"title"`
			ProgressHundredths int64  `json:"progress_hundredths"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.SetGoal(r.Context(), in.EmployeeID, in.Title, in.ProgressHundredths); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/salary-bands", func(w http.ResponseWriter, r *http.Request) {
		var in hr.SalaryBandInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.UpsertSalaryBand(r.Context(), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/raise-proposals", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EmployeeID    string `json:"employee_id"`
			ProposeCents  int64  `json:"propose_cents"`
			EffectiveFrom string `json:"effective_from"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, outside, err := s.HR.ProposeRaise(r.Context(), in.EmployeeID, in.ProposeCents, in.EffectiveFrom)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]any{"status": "ok", "id": id, "outside_band": outside})
	})
	mux.HandleFunc("POST /v1/raise-proposals/{id}/apply", func(w http.ResponseWriter, r *http.Request) {
		if err := s.HR.ApplyRaise(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/policies", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title string `json:"title"`
			Body  string `json:"body"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.CreatePolicy(r.Context(), in.Title, in.Body)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("POST /v1/policies/{id}/acknowledge", func(w http.ResponseWriter, r *http.Request) {
		if err := s.HR.AcknowledgePolicy(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/policies/{id}/report", func(w http.ResponseWriter, r *http.Request) {
		rows, acked, total, err := s.HR.PolicyReport(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"rows": rows, "acknowledged": acked, "total": total})
	})
	mux.HandleFunc("POST /v1/courses", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title string `json:"title"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.CreateCourse(r.Context(), in.Title)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("POST /v1/course-enrolments", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			CourseID   string `json:"course_id"`
			EmployeeID string `json:"employee_id"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.EnrolCourse(r.Context(), in.CourseID, in.EmployeeID); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/course-enrolments/{id}/complete", func(w http.ResponseWriter, r *http.Request) {
		if err := s.HR.CompleteCourse(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/surveys", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title    string `json:"title"`
			Question string `json:"question"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.HR.CreateSurvey(r.Context(), in.Title, in.Question)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("POST /v1/surveys/{id}/respond", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Answer string `json:"answer"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.RespondSurvey(r.Context(), r.PathValue("id"), in.Answer); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/surveys/{id}/report", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.SurveyReport(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/reports/hr", func(w http.ResponseWriter, r *http.Request) {
		year := 0
		if y := r.URL.Query().Get("year"); y != "" {
			fmt.Sscan(y, &year)
		}
		if year == 0 {
			year = time.Now().UTC().Year()
		}
		out, err := s.HR.HRReports(r.Context(), year, r.URL.Query().Get("as_of"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/reports/department-cost", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.DeptCost(r.Context(), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("PATCH /v1/employees/{id}/fields", func(w http.ResponseWriter, r *http.Request) {
		var fields map[string]string
		if err := httpx.DecodeJSON(r, &fields); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.UpdateEmployeeFields(r.Context(), r.PathValue("id"), fields); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("PATCH /v1/employees/{id}/custom-fields", func(w http.ResponseWriter, r *http.Request) {
		var patch map[string]any
		if err := httpx.DecodeJSON(r, &patch); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.UpdateEmployeeCustomFields(r.Context(), r.PathValue("id"), patch); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/employees/{id}/tax-profile", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.GetTaxProfile(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/employees/{id}/tax-profile", func(w http.ResponseWriter, r *http.Request) {
		var in hr.TaxProfileInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.SetTaxProfile(r.Context(), r.PathValue("id"), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/employees/{id}/role-history", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListRoleHistory(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/employees/{id}/documents", func(w http.ResponseWriter, r *http.Request) {
		var in hr.DocumentInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		in.EmployeeID = r.PathValue("id")
		out, err := s.HR.CreateDocument(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/documents", func(w http.ResponseWriter, r *http.Request) {
		days := 0
		if y := r.URL.Query().Get("expiring_within_days"); y != "" {
			for _, c := range y {
				if c < '0' || c > '9' {
					httpx.WriteError(w, httpx.BadRequest("expiring_within_days must be a number"))
					return
				}
				days = days*10 + int(c-'0')
			}
		}
		out, err := s.HR.ListDocuments(r.Context(), r.URL.Query().Get("employee_id"), days)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/onboarding-steps", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EmployeeID string `json:"employee_id"`
			StepKey    string `json:"step_key"`
			Label      string `json:"label"`
			DueDate    string `json:"due_date"`
			Status     string `json:"status"`
			Note       string `json:"note"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.SetOnboardingStep(r.Context(), in.EmployeeID, in.StepKey, in.Label, in.DueDate, in.Status, in.Note); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/onboarding-steps", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListOnboarding(r.Context(), r.URL.Query().Get("employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/profile-changes", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EmployeeID string `json:"employee_id"`
			Field      string `json:"field"`
			NewValue   string `json:"new_value"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.CreateProfileChange(r.Context(), in.EmployeeID, in.Field, in.NewValue)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/profile-changes", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListProfileChanges(r.Context(), r.URL.Query().Get("employee_id"), r.URL.Query().Get("status"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/profile-changes/{id}/decide", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Approve bool `json:"approve"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.HR.DecideProfileChange(r.Context(), r.PathValue("id"), in.Approve); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/holidays", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Country     string `json:"country"`
			Region      string `json:"region"`
			Name        string `json:"name"`
			HolidayDate string `json:"holiday_date"`
			Recurring   bool   `json:"recurring"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.CreateHoliday(r.Context(), in.Country, in.Region, in.Name, in.HolidayDate, in.Recurring)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/holidays", func(w http.ResponseWriter, r *http.Request) {
		year := 0
		if y := r.URL.Query().Get("year"); y != "" {
			for _, c := range y {
				if c < '0' || c > '9' {
					httpx.WriteError(w, httpx.BadRequest("year must be a number"))
					return
				}
				year = year*10 + int(c-'0')
			}
		}
		out, err := s.HR.ListHolidays(r.Context(), year)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// Phase 3: leave types as data.
	mux.HandleFunc("POST /v1/leave-types", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Code         string `json:"code"`
			Name         string `json:"name"`
			PaidBPS      int64  `json:"paid_bps"`
			CountsWorked bool   `json:"counts_worked"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.UpsertLeaveType(r.Context(), in.Code, in.Name, in.PaidBPS, in.CountsWorked, 0, 0, 0)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/leave-types", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListLeaveTypes(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// Phase 3: clock punches.
	mux.HandleFunc("POST /v1/clock/in", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EmployeeID string   `json:"employee_id"`
			At         string   `json:"at"`
			Note       string   `json:"note"`
			ClientRef  string   `json:"client_ref"`
			Method     string   `json:"method"`
			PlaceName  string   `json:"place_name"`
			Lat        *float64 `json:"lat"`
			Lng        *float64 `json:"lng"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.ClockInStampedRef(r.Context(), in.EmployeeID, in.At, in.Note, in.ClientRef, hr.ClockStamp{Method: in.Method, PlaceName: in.PlaceName, Lat: in.Lat, Lng: in.Lng})
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("POST /v1/clock/out", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			PunchID   string   `json:"punch_id"`
			At        string   `json:"at"`
			BreakMin  int64    `json:"break_minutes"`
			Method    string   `json:"method"`
			PlaceName string   `json:"place_name"`
			Lat       *float64 `json:"lat"`
			Lng       *float64 `json:"lng"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.ClockOutStamped(r.Context(), in.PunchID, in.At, in.BreakMin, hr.ClockStamp{Method: in.Method, PlaceName: in.PlaceName, Lat: in.Lat, Lng: in.Lng})
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/clock/punches", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListPunches(r.Context(), r.URL.Query().Get("employee_id"), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// Phase 3: attendance rules as data.
	mux.HandleFunc("GET /v1/attendance-rules", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListAttendanceRules(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/attendance-rules", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Code      string `json:"code"`
			GraceMin  int64  `json:"grace_minutes"`
			DeductBPS int64  `json:"deduct_bps"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.UpsertAttendanceRule(r.Context(), in.Code, in.GraceMin, in.DeductBPS)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// Phase 3: flex balances.
	mux.HandleFunc("GET /v1/flex-entries", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListFlexEntries(r.Context(), r.URL.Query().Get("employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/flex-entries", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EmployeeID string `json:"employee_id"`
			EntryDate  string `json:"entry_date"`
			Minutes    int64  `json:"minutes"`
			Source     string `json:"source"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.AddFlexEntry(r.Context(), in.EmployeeID, in.EntryDate, in.Minutes, in.Source)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/flex-balance", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.FlexBalance(r.Context(), r.URL.Query().Get("employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// Phase 3: shift templates and rotations (the roster plan).
	mux.HandleFunc("GET /v1/shift-templates", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListShiftTemplates(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/shift-templates", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Code  string `json:"code"`
			Name  string `json:"name"`
			Kind  string `json:"kind"`
			Hours string `json:"hours"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.UpsertShiftTemplate(r.Context(), in.Code, in.Name, in.Kind, in.Hours)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/shift-rotations/publish", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EmployeeID   string `json:"employee_id"`
			TemplateCode string `json:"template_code"`
			StartDate    string `json:"start_date"`
			EndDate      string `json:"end_date"`
			RepeatDays   int64  `json:"repeat_days"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.HR.PublishRotation(r.Context(), in.EmployeeID, in.TemplateCode, in.StartDate, in.EndDate, in.RepeatDays)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/shift-rotations", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.ListShiftRotations(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/roster/coverage", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.RosterCoverage(r.Context(), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})

	// Phase 3: holidays per entity country.
	mux.HandleFunc("GET /v1/holidays/entity", func(w http.ResponseWriter, r *http.Request) {
		year := 0
		if y := r.URL.Query().Get("year"); y != "" {
			for _, c := range y {
				if c < '0' || c > '9' {
					httpx.WriteError(w, httpx.BadRequest("year must be a number"))
					return
				}
				year = year*10 + int(c-'0')
			}
		}
		out, country, err := s.HR.HolidaysForEntity(r.Context(), r.URL.Query().Get("entity_id"), year)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"country": country, "holidays": out})
	})
	mux.HandleFunc("GET /v1/reports/absence", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.HR.AbsenceReport(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/leave-accrual", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EmployeeID string           `json:"employee_id"`
			AsOf       string           `json:"as_of"`
			Params     hr.AccrualParams `json:"params"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if in.Params.Kind == "" && in.EmployeeID != "" {
			// params are tenant rule data; the caller passes the resolved values.
		}
		earned, err := s.HR.AccrueLeave(r.Context(), in.EmployeeID, in.AsOf, in.Params)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"earned_hundredths": earned})
	})
}

func (s *Server) pay(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/pay-cycles", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Frequency  string `json:"frequency"`
			AnchorDate string `json:"anchor_date"`
			Label      string `json:"label"`
			CustomDays int    `json:"custom_days"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.CreateCycle(r.Context(), in.Frequency, in.AnchorDate, in.Label, in.CustomDays)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/pay-cycles", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListCycles(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/pay-cycles/preview", func(w http.ResponseWriter, r *http.Request) {
		ps, pe := payroll.PeriodForDate(r.URL.Query().Get("frequency"), r.URL.Query().Get("anchor_date"), r.URL.Query().Get("date"))
		httpx.WriteJSON(w, 200, map[string]any{"period_start": ps, "period_end": pe, "pay_date": pe})
	})
	mux.HandleFunc("POST /v1/pay-adjustments", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.AdjustmentInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.CreateAdjustment(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/pay-adjustments", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListAdjustments(r.Context(), r.URL.Query().Get("employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/pay-runs", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Label       string `json:"label"`
			PeriodStart string `json:"period_start"`
			PeriodEnd   string `json:"period_end"`
			PayDate     string `json:"pay_date"`
			RunType     string `json:"run_type"`
			PayGroupID  string `json:"pay_group_id,omitempty"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Payroll.CreateRunForGroup(r.Context(), in.Label, in.PeriodStart, in.PeriodEnd, in.PayDate, in.PayGroupID, in.RunType)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("POST /v1/pay-runs/{id}/calculate", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.Calculate(r.Context(), r.PathValue("id"))
		if err != nil {
			// Missing statutory setup is a user-fixable state, not a server error.
			if strings.Contains(err.Error(), "no statutory tax rules installed") {
				httpx.WriteError(w, httpx.Unprocessable(err.Error()))
				return
			}
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/pay-runs/{id}", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.GetRun(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/pay-runs", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		limit, offset := httpx.ParsePagination(r)
		out, err := s.Payroll.ListRuns(r.Context(), limit, offset)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/pay-runs/{id}/approve", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var ab struct {
			SecondApproverID string `json:"second_approver_id"`
		}
		_ = httpx.DecodeJSON(r, &ab) // body optional; empty = no second approver
		if err := s.Payroll.Approve(r.Context(), r.PathValue("id"), ab.SecondApproverID); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "approved"})
	})
	mux.HandleFunc("POST /v1/pay-runs/{id}/post", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		// Post the payroll journal from totals, then queue payslip emails.
		run, err := s.Payroll.GetRun(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		if run.Status != "approved" {
			httpx.WriteError(w, httpx.Conflict("run must be approved before posting"))
			return
		}
		var totals map[string]int64 = map[string]int64{}
		if b, ok := run.Totals.(map[string]any); ok {
			for k, v := range b {
				if f, ok := v.(float64); ok {
					totals[k] = int64(f)
				}
			}
		}
		if len(totals) == 0 {
			// Recompute from lines.
			totals = map[string]int64{}
			for _, l := range run.Lines {
				totals["gross_cents"] += l.GrossCents
				totals["federal_tax_cents"] += l.FederalCents
				totals["fica_cents"] += l.FICACents
				totals["net_cents"] += l.NetCents
				totals["employer_cost_cents"] += l.EmployerCents
			}
		}
		// Dr 5010 Wages (gross) + Dr 5020 Payroll Tax Expense (employer)
		// Cr 2110 Wages Payable (net) + Cr 2100 Payroll Tax Payable (rest).
		// Balanced by construction: credits are computed from debits so the
		// residual lands in payroll tax payable.
		mapping, _ := s.Payroll.JournalMapping(r.Context())
		debitsCents := totals["gross_cents"] + totals["employer_cost_cents"]
		taxPayable := debitsCents - totals["net_cents"]
		mk := func(amount int64, debit bool, code string) accounting.JournalLineInput {
			l := accounting.JournalLineInput{AccountCode: code}
			if debit {
				l.DebitCents = amount
			} else {
				l.CreditCents = amount
			}
			return l
		}
		// Debit legs split by assignment group (entity|cost center|project)
		// so cost-center and entity reports tie to the run totals exactly:
		// group sums are plain additions of the same per-line cents posted.
		// Credit legs stay at run level. Legacy runs have no group fields:
		// one empty group, same totals as before.
		// Resolve dimension IDs to tenant codes. Journal lines and TB filters
		// speak codes; pay lines snapshot IDs.
		codeOf := map[string]string{}
		_ = s.tenant(r.Context(), func(tx pgx.Tx) error {
			for _, q := range []string{
				`select id::text, code from legal_entities where tenant_id=$1`,
				`select id::text, code from cost_centers where tenant_id=$1`,
				`select id::text, code from projects where tenant_id=$1`,
			} {
				rws, qerr := tx.Query(r.Context(), q, httpx.TenantID(r.Context()))
				if qerr != nil {
					return qerr
				}
				for rws.Next() {
					var id, code string
					if err := rws.Scan(&id, &code); err != nil {
						rws.Close()
						return err
					}
					codeOf[id] = code
				}
				err := rws.Err()
				rws.Close()
				if err != nil {
					return err
				}
			}
			return nil
		})
		type grp struct {
			entity, cc, proj string
			gross, employer  int64
			buckets          map[string]int64
		}
		groups := map[string]*grp{}
		order := []string{}
		// Mid-period assignment splits: a line with split rows posts
		// per-segment debit legs (Prorate by segment days, last segment
		// takes the remainder so cents tie exact). Lines without splits
		// use their snapshot group. Credit legs stay at run level.
		splitsByLine, _ := s.Payroll.RunSplits(r.Context(), run.ID)
		addGrpB := func(entity, cc, proj string, gross, employer int64, buckets []payroll.ExpenseBucket) {
			key := entity + "|" + cc + "|" + proj
			g, ok := groups[key]
			if !ok {
				g = &grp{entity: entity, cc: cc, proj: proj, buckets: map[string]int64{}}
				groups[key] = g
				order = append(order, key)
			}
			g.gross += gross
			g.employer += employer
			for _, b := range buckets {
				g.buckets[b.AccountKey] += b.AmountCents
			}
		}
		compByLine, _ := s.Payroll.ComponentAmountsByLineForRun(r.Context(), run.ID)
		addLineSplit := func(l payroll.LineView, segs []payroll.SplitRow, ent, cc_, proj string) {
			buckets := []payroll.ExpenseBucket{}
			if ca, ok := compByLine[l.ID]; ok {
				buckets = payroll.SplitGrossByExpenseForLine(l.GrossCents, ca)
			}
			if len(segs) == 0 {
				addGrpB(ent, cc_, proj, l.GrossCents, l.EmployerCents, buckets)
				return
			}
			totalDays := 0
			for _, sg := range segs {
				totalDays += sg.Days
			}
			grossLeft, empLeft := l.GrossCents, l.EmployerCents
			buckLeft := map[string]int64{}
			for _, b := range buckets {
				buckLeft[b.AccountKey] += b.AmountCents
			}
			for i, sg := range segs {
				var gAmt, eAmt int64
				var segB []payroll.ExpenseBucket
				if i == len(segs)-1 {
					gAmt, eAmt = grossLeft, empLeft
					for k, v := range buckLeft {
						segB = append(segB, payroll.ExpenseBucket{AccountKey: k, AmountCents: v})
					}
				} else if totalDays > 0 {
					gAmt = int64(money.Prorate(money.Cents(l.GrossCents), sg.Days, totalDays))
					eAmt = int64(money.Prorate(money.Cents(l.EmployerCents), sg.Days, totalDays))
					grossLeft -= gAmt
					empLeft -= eAmt
					for k, v := range buckLeft {
						pa := int64(money.Prorate(money.Cents(v), sg.Days, totalDays))
						segB = append(segB, payroll.ExpenseBucket{AccountKey: k, AmountCents: pa})
						buckLeft[k] -= pa
					}
				}
				addGrpB(codeOf[sg.Entity], codeOf[sg.CC], codeOf[sg.Project], gAmt, eAmt, segB)
			}
		}
		for _, l := range run.Lines {
			addLineSplit(l, splitsByLine[l.ID], codeOf[l.EntityID], codeOf[l.CostCenterID], codeOf[l.ProjectID])
		}
		lines := []accounting.JournalLineInput{}
		for _, key := range order {
			g := groups[key]
			memo := "payroll " + run.PeriodStart
			// Wage expense legs split by bucket (salary/allowance/
			// bonus/other) from stored component amounts. Buckets
			// without a mapping ride wages_expense. Employer leg
			// unchanged. Bucket sums tie to group gross exactly.
			if len(g.buckets) > 0 {
				keys := make([]string, 0, len(g.buckets))
				for k := range g.buckets {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				for _, bk := range keys {
					amt := g.buckets[bk]
					if amt == 0 {
						continue
					}
					acc := mapping[bk]
					if acc == "" && strings.HasPrefix(bk, "acct:") {
						acc = strings.TrimPrefix(bk, "acct:")
					}
					if acc == "" {
						acc = mapping["wages_expense"]
					}
					dl := mk(amt, true, acc)
					dl.EntityCode, dl.CostCenterCode, dl.ProjectCode, dl.Memo = g.entity, g.cc, g.proj, memo
					lines = append(lines, dl)
				}
			} else if g.gross != 0 {
				dl := mk(g.gross, true, mapping["wages_expense"])
				dl.EntityCode, dl.CostCenterCode, dl.ProjectCode, dl.Memo = g.entity, g.cc, g.proj, memo
				lines = append(lines, dl)
			}
			if g.employer != 0 {
				dl := mk(g.employer, true, mapping["employer_tax_expense"])
				dl.EntityCode, dl.CostCenterCode, dl.ProjectCode, dl.Memo = g.entity, g.cc, g.proj, memo
				lines = append(lines, dl)
			}
		}
		if totals["net_cents"] != 0 {
			lines = append(lines, mk(totals["net_cents"], false, mapping["wages_payable"]))
		}
		// Statutory credits split by liability account from the stored
		// per-line amounts (P5.1). Falls back to one residual credit
		// when a run has no stored amounts; credits always sum to the
		// residual so the journal balances exactly.
		{
			postedTax := int64(0)
			if amounts, aerr := s.Payroll.StatutoryAmountsForRun(r.Context(), run.ID); aerr == nil && len(amounts) > 0 {
				byAccount := map[string]int64{}
				orderAcc := []string{}
				for _, a := range amounts {
					if a.AmountCents == 0 || strings.HasPrefix(a.Code, "comp:") {
						continue
					}
					addCred := func(account string, amt int64) {
						if account == "" {
							account = mapping["payroll_tax_payable"]
						}
						if _, ok := byAccount[account]; !ok {
							orderAcc = append(orderAcc, account)
						}
						byAccount[account] += amt
					}
					liability := mapping["payroll_tax_payable"]
					if liability == "" {
						liability = "2100"
					}
					switch a.Side {
					case "employer":
						addCred(liability, a.AmountCents)
					case "both":
						acc := a.AccountCode
						if acc != "" && strings.HasPrefix(acc, "2") {
							addCred(acc, a.AmountCents)
						} else {
							addCred(liability, a.AmountCents)
						}
						addCred(liability, a.AmountCents)
					default:
						addCred(a.AccountCode, a.AmountCents)
					}
				}
				sort.Strings(orderAcc)
				for _, acc := range orderAcc {
					v := byAccount[acc]
					if v < 0 {
						v = -v
					}
					if v != 0 && v <= taxPayable {
						lines = append(lines, mk(v, false, acc))
						postedTax += v
					}
				}
			}
			if residual := taxPayable - postedTax; residual != 0 {
				lines = append(lines, mk(residual, false, mapping["payroll_tax_payable"]))
			}
		}
		// Accrual netting: an accrued run posts the reversal of its
		// accrual journal first, so month-end accrual then pay leaves
		// exactly one expense. The reversal carries the accrual date.
		if accID, accDate, _ := s.Payroll.AccrualJournal(r.Context(), run.ID); accID != "" {
			_ = accDate
			if _, rerr := s.Acct.ReverseJournal(r.Context(), accID); rerr != nil {
				httpx.WriteError(w, rerr)
				return
			}
		}
		jid, num, err := s.Acct.PostJournal(r.Context(), run.PayDate, "Payroll "+run.Label, "pay_run", run.ID, "payrun:"+run.ID+":"+run.PeriodStart, lines)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		_ = s.tenant(r.Context(), func(tx pgx.Tx) error {
			_, err := tx.Exec(r.Context(), `update pay_runs set status='posted', journal_id=$2 where id=$1`, run.ID, jid)
			if err == nil {
				err = audit.Write(r.Context(), tx, httpx.TenantID(r.Context()), "payroll.run.post", "pay_run", run.ID, nil, map[string]any{"journal": num})
			}
			return err
		})
		_ = s.Payroll.WritePayslips(r.Context(), run)
		_ = s.Payroll.QueuePayslipEmails(r.Context(), run.ID, run.Lines)
		httpx.WriteJSON(w, 200, map[string]any{"status": "posted", "journal_id": jid, "journal_number": num})
	})
	mux.HandleFunc("POST /v1/pay-runs/{id}/void", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Payroll.VoidRun(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "voided"})
	})
	mux.HandleFunc("POST /v1/pay-runs/{id}/correct", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		run, err := s.Payroll.GetRun(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		if run.Status != "posted" {
			httpx.WriteError(w, httpx.Conflict("only a posted run can be corrected"))
			return
		}
		if run.JournalID == "" {
			httpx.WriteError(w, httpx.Conflict("posted run has no journal to reverse"))
			return
		}
		locked, lerr := s.Acct.PeriodLocked(r.Context(), run.PeriodEnd)
		if lerr != nil {
			httpx.WriteError(w, lerr)
			return
		}
		if locked {
			httpx.WriteError(w, httpx.Conflict("accounting period is locked; correction is not allowed"))
			return
		}
		revID, err := s.Acct.ReverseJournal(r.Context(), run.JournalID)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		corrID, err := s.Payroll.CreateCorrectionRun(r.Context(), run, revID)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]any{"status": "corrected", "correction_run_id": corrID, "reversal_journal_id": revID})
	})
	mux.HandleFunc("GET /v1/pay-runs/{id}/payslips", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListPayslips(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/pay-runs/{id}/accrue", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			AccrualDate string `json:"accrual_date"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		run, err := s.Payroll.GetRun(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		if run.Status != "approved" && run.Status != "calculated" {
			httpx.WriteError(w, httpx.Conflict("run must be calculated or approved before accrual"))
			return
		}
		var totals map[string]int64 = map[string]int64{}
		if b, ok := run.Totals.(map[string]any); ok {
			for k, v := range b {
				if f, ok := v.(float64); ok {
					totals[k] = int64(f)
				}
			}
		}
		if len(totals) == 0 {
			for _, l := range run.Lines {
				totals["gross_cents"] += l.GrossCents
				totals["employer_cost_cents"] += l.EmployerCents
				totals["net_cents"] += l.NetCents
			}
		}
		mapping, _ := s.Payroll.JournalMapping(r.Context())
		debitsCents := totals["gross_cents"] + totals["employer_cost_cents"]
		taxPayable := debitsCents - totals["net_cents"]
		mk := func(amount int64, debit bool, code string) accounting.JournalLineInput {
			l := accounting.JournalLineInput{AccountCode: code}
			if debit {
				l.DebitCents = amount
			} else {
				l.CreditCents = amount
			}
			return l
		}
		memo := "payroll accrual " + run.PeriodStart
		codeOf := map[string]string{}
		_ = s.tenant(r.Context(), func(tx pgx.Tx) error {
			for _, q := range []string{
				`select id::text, code from legal_entities where tenant_id=$1`,
				`select id::text, code from cost_centers where tenant_id=$1`,
				`select id::text, code from projects where tenant_id=$1`,
			} {
				rws, qerr := tx.Query(r.Context(), q, httpx.TenantID(r.Context()))
				if qerr != nil {
					return qerr
				}
				for rws.Next() {
					var id, code string
					if err := rws.Scan(&id, &code); err != nil {
						rws.Close()
						return err
					}
					codeOf[id] = code
				}
				err := rws.Err()
				rws.Close()
				if err != nil {
					return err
				}
			}
			return nil
		})
		type grp struct {
			entity, cc, proj string
			gross, employer  int64
			buckets          map[string]int64
		}
		groups := map[string]*grp{}
		order := []string{}
		splitsByLine, _ := s.Payroll.RunSplits(r.Context(), run.ID)
		addGrpB := func(entity, cc, proj string, gross, employer int64, buckets []payroll.ExpenseBucket) {
			key := entity + "|" + cc + "|" + proj
			g, ok := groups[key]
			if !ok {
				g = &grp{entity: entity, cc: cc, proj: proj, buckets: map[string]int64{}}
				groups[key] = g
				order = append(order, key)
			}
			g.gross += gross
			g.employer += employer
			for _, b := range buckets {
				g.buckets[b.AccountKey] += b.AmountCents
			}
		}
		compByLine, _ := s.Payroll.ComponentAmountsByLineForRun(r.Context(), run.ID)
		addLineSplit := func(l payroll.LineView, segs []payroll.SplitRow, ent, cc_, proj string) {
			buckets := []payroll.ExpenseBucket{}
			if ca, ok := compByLine[l.ID]; ok {
				buckets = payroll.SplitGrossByExpenseForLine(l.GrossCents, ca)
			}
			if len(segs) == 0 {
				addGrpB(ent, cc_, proj, l.GrossCents, l.EmployerCents, buckets)
				return
			}
			totalDays := 0
			for _, sg := range segs {
				totalDays += sg.Days
			}
			grossLeft, empLeft := l.GrossCents, l.EmployerCents
			buckLeft := map[string]int64{}
			for _, b := range buckets {
				buckLeft[b.AccountKey] += b.AmountCents
			}
			for i, sg := range segs {
				var gAmt, eAmt int64
				var segB []payroll.ExpenseBucket
				if i == len(segs)-1 {
					gAmt, eAmt = grossLeft, empLeft
					for k, v := range buckLeft {
						segB = append(segB, payroll.ExpenseBucket{AccountKey: k, AmountCents: v})
					}
				} else if totalDays > 0 {
					gAmt = int64(money.Prorate(money.Cents(l.GrossCents), sg.Days, totalDays))
					eAmt = int64(money.Prorate(money.Cents(l.EmployerCents), sg.Days, totalDays))
					grossLeft -= gAmt
					empLeft -= eAmt
					for k, v := range buckLeft {
						pa := int64(money.Prorate(money.Cents(v), sg.Days, totalDays))
						segB = append(segB, payroll.ExpenseBucket{AccountKey: k, AmountCents: pa})
						buckLeft[k] -= pa
					}
				}
				addGrpB(codeOf[sg.Entity], codeOf[sg.CC], codeOf[sg.Project], gAmt, eAmt, segB)
			}
		}
		for _, l := range run.Lines {
			addLineSplit(l, splitsByLine[l.ID], codeOf[l.EntityID], codeOf[l.CostCenterID], codeOf[l.ProjectID])
		}
		lines := []accounting.JournalLineInput{}
		for _, key := range order {
			g := groups[key]
			if len(g.buckets) > 0 {
				keys := make([]string, 0, len(g.buckets))
				for k := range g.buckets {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				for _, bk := range keys {
					amt := g.buckets[bk]
					if amt == 0 {
						continue
					}
					acc := mapping[bk]
					if acc == "" && strings.HasPrefix(bk, "acct:") {
						acc = strings.TrimPrefix(bk, "acct:")
					}
					if acc == "" {
						acc = mapping["wages_expense"]
					}
					dl := mk(amt, true, acc)
					dl.EntityCode, dl.CostCenterCode, dl.ProjectCode, dl.Memo = g.entity, g.cc, g.proj, memo
					lines = append(lines, dl)
				}
			} else if g.gross != 0 {
				dl := mk(g.gross, true, mapping["wages_expense"])
				dl.EntityCode, dl.CostCenterCode, dl.ProjectCode, dl.Memo = g.entity, g.cc, g.proj, memo
				lines = append(lines, dl)
			}
			if g.employer != 0 {
				dl := mk(g.employer, true, mapping["employer_tax_expense"])
				dl.EntityCode, dl.CostCenterCode, dl.ProjectCode, dl.Memo = g.entity, g.cc, g.proj, memo
				lines = append(lines, dl)
			}
		}
		if totals["net_cents"] != 0 {
			lines = append(lines, mk(totals["net_cents"], false, mapping["wages_payable"]))
		}
		// Statutory credits split by liability account from the stored
		// per-line amounts (P5.1). Falls back to one residual credit
		// when a run has no stored amounts; credits always sum to the
		// residual so the journal balances exactly.
		{
			postedTax := int64(0)
			if amounts, aerr := s.Payroll.StatutoryAmountsForRun(r.Context(), run.ID); aerr == nil && len(amounts) > 0 {
				byAccount := map[string]int64{}
				orderAcc := []string{}
				for _, a := range amounts {
					if a.AmountCents == 0 || strings.HasPrefix(a.Code, "comp:") {
						continue
					}
					addCred := func(account string, amt int64) {
						if account == "" {
							account = mapping["payroll_tax_payable"]
						}
						if _, ok := byAccount[account]; !ok {
							orderAcc = append(orderAcc, account)
						}
						byAccount[account] += amt
					}
					liability := mapping["payroll_tax_payable"]
					if liability == "" {
						liability = "2100"
					}
					switch a.Side {
					case "employer":
						addCred(liability, a.AmountCents)
					case "both":
						acc := a.AccountCode
						if acc != "" && strings.HasPrefix(acc, "2") {
							addCred(acc, a.AmountCents)
						} else {
							addCred(liability, a.AmountCents)
						}
						addCred(liability, a.AmountCents)
					default:
						addCred(a.AccountCode, a.AmountCents)
					}
				}
				sort.Strings(orderAcc)
				for _, acc := range orderAcc {
					v := byAccount[acc]
					if v < 0 {
						v = -v
					}
					if v != 0 && v <= taxPayable {
						lines = append(lines, mk(v, false, acc))
						postedTax += v
					}
				}
			}
			if residual := taxPayable - postedTax; residual != 0 {
				lines = append(lines, mk(residual, false, mapping["payroll_tax_payable"]))
			}
		}
		jid, num, err := s.Acct.PostJournal(r.Context(), in.AccrualDate, "Payroll accrual "+run.Label, "pay_run_accrual", run.ID, "payrun-accrual:"+run.ID, lines)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Payroll.RecordAccrual(r.Context(), run.ID, jid, in.AccrualDate); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"status": "accrued", "journal_id": jid, "journal_number": num, "accrual_date": in.AccrualDate})
	})
	mux.HandleFunc("POST /v1/pay-groups", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.PayGroupInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Payroll.CreatePayGroup(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/pay-groups", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListPayGroups(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/employees/{id}/pay-group", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			PayGroupID string `json:"pay_group_id"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Payroll.SetEmployeePayGroup(r.Context(), r.PathValue("id"), in.PayGroupID); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "updated"})
	})
	mux.HandleFunc("POST /v1/pension-schemes", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.PensionSchemeInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Payroll.CreatePensionScheme(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/pension-schemes", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListPensionSchemes(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/pension-enrollments", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.PensionEnrollmentInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Payroll.CreatePensionEnrollment(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/pension-enrollments", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListPensionEnrollments(r.Context(), r.URL.Query().Get("employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/pension-enrollments/{id}/opt-out", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			OptOutDate string `json:"opt_out_date"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		err := s.Payroll.OptOutPension(r.Context(), r.PathValue("id"), in.OptOutDate)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "opted_out"})
	})
	mux.HandleFunc("POST /v1/employee-loans", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.LoanInputData
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Payroll.CreateLoan(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/employee-loans", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListLoans(r.Context(), r.URL.Query().Get("employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/employee-loans/{id}/balance", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.LoanBalance(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/statutory-leave-kinds", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.StatutoryKindInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Payroll.CreateStatutoryKind(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/statutory-leave-kinds", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListStatutoryKinds(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/equity-events", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.EquityEventInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Payroll.CreateEquityEvent(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/equity-events", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListEquityEvents(r.Context(), r.URL.Query().Get("employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/pay-runs/{id}/pension-file", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.PensionFileForRun(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/reports/payroll-cost", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.PayrollCostReport(r.Context(), r.URL.Query().Get("entity_code"), r.URL.Query().Get("cost_center_code"), r.URL.Query().Get("project_code"), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/reports/tax-remittance", func(w http.ResponseWriter, r *http.Request) {
		year, _ := strconv.Atoi(r.URL.Query().Get("year"))
		out, err := s.Payroll.TaxRemittanceReport(r.Context(), year)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/reports/garnishment-remittance", func(w http.ResponseWriter, r *http.Request) {
		year, _ := strconv.Atoi(r.URL.Query().Get("year"))
		out, err := s.Payroll.GarnishmentRemittanceReport(r.Context(), year)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/reports/contractor-totals", func(w http.ResponseWriter, r *http.Request) {
		year, _ := strconv.Atoi(r.URL.Query().Get("year"))
		out, err := s.Payroll.ContractorTotalsReport(r.Context(), year)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/reports/new-hires", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.NewHiresReport(r.Context(), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/payslips/{id}", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.GetPayslip(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/benefit-plans", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Code string `json:"code"`
			Name string `json:"name"`
			Kind string `json:"kind"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.CreateBenefitPlan(r.Context(), in.Code, in.Name, in.Kind)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/benefit-plans", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListBenefitPlans(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/benefit-enrollments", func(w http.ResponseWriter, r *http.Request) {
		var in payroll.EnrollmentInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.CreateEnrollment(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/benefit-enrollments", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListEnrollments(r.Context(), r.URL.Query().Get("employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/benefit-enrollments/{id}/end", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EffectiveTo string `json:"effective_to"`
		}
		_ = httpx.DecodeJSON(r, &in)
		if err := s.Payroll.EndEnrollment(r.Context(), r.PathValue("id"), in.EffectiveTo); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ended"})
	})
	mux.HandleFunc("POST /v1/garnishments", func(w http.ResponseWriter, r *http.Request) {
		var in payroll.GarnishmentInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.CreateGarnishment(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/garnishments", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListGarnishments(r.Context(), r.URL.Query().Get("employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/garnishments/{id}/end", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			EffectiveTo string `json:"effective_to"`
		}
		_ = httpx.DecodeJSON(r, &in)
		if err := s.Payroll.EndGarnishment(r.Context(), r.PathValue("id"), in.EffectiveTo); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ended"})
	})
	// Final settlement for one employee: reads the salary term that applied on
	// the last day and the unused pto balance, then returns the estimate.
	// It reads only; the pay run applies tax.
	mux.HandleFunc("GET /v1/payroll/final-settlement", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		emp := r.URL.Query().Get("employee_id")
		lastDay := r.URL.Query().Get("last_day")
		if emp == "" {
			httpx.WriteError(w, httpx.BadRequest("employee_id required"))
			return
		}
		if lastDay == "" {
			lastDay = time.Now().UTC().Format("2006-01-02")
		}
		ld, perr := time.Parse("2006-01-02", lastDay)
		if perr != nil {
			httpx.WriteError(w, httpx.BadRequest("last_day must be a date like 2026-01-31"))
			return
		}
		term, err := s.Payroll.SalaryTermFor(r.Context(), emp, lastDay)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		monthly, err := payroll.MonthlyBaseCents(term.AmountCents, term.PayFrequency)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		// Default period: the calendar month of the last day.
		periodStart := r.URL.Query().Get("period_start")
		periodEnd := r.URL.Query().Get("period_end")
		if periodStart == "" {
			periodStart = time.Date(ld.Year(), ld.Month(), 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
		}
		if periodEnd == "" {
			periodEnd = time.Date(ld.Year(), ld.Month()+1, 0, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
		}
		// Unused pto: the available balance for the year of the last day.
		unused := int64(0)
		if bal, berr := s.HR.ListLeaveBalances(r.Context(), emp, ld.Year()); berr == nil {
			for _, b := range bal {
				if b.Kind == "pto" && b.AvailableHundredths > 0 {
					unused += b.AvailableHundredths
				}
			}
		}
		est, err := payroll.ComputeFinalSettlement(payroll.FinalSettlementInput{
			MonthlyBaseCents: monthly,
			PeriodStart:      periodStart,
			PeriodEnd:        periodEnd,
			LastDay:          lastDay,
			UnusedLeaveDays:  int(unused),
			DailyRateCents:   payroll.DailyRateCents(monthly),
		})
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{
			"employee_id":        emp,
			"employee_name":      term.EmployeeName,
			"pay_frequency":      term.PayFrequency,
			"term_amount_cents":  term.AmountCents,
			"monthly_base_cents": monthly,
			"daily_rate_cents":   payroll.DailyRateCents(monthly),
			"period_start":       periodStart,
			"period_end":         periodEnd,
			"last_day":           lastDay,
			"days_in_period":     est.DaysInPeriod,
			"days_worked":        est.DaysWorked,
			"prorated_pay_cents": est.ProratedPay,
			"leave_payout_cents": est.LeavePayout,
			"gross_total_cents":  est.GrossTotal,
			"unused_leave_days":  est.UnusedLeaveDays,
		})
	})

	// Final settlement calculator: prorated pay to the last day, plus unused
	// leave. Reads nothing and writes nothing; the run applies tax.
	mux.HandleFunc("POST /v1/payroll/final-settlement/preview", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.FinalSettlementInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.PreviewFinalSettlement(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	// Arrears calculator: the part of a paid period that was paid at an old
	// rate after a change took effect. Reads nothing and writes nothing.
	mux.HandleFunc("POST /v1/payroll/arrears/preview", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.ArrearsInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.PreviewArrears(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	// Post arrears into the next run: one approved input the next calculation
	// pays once and consumes. Refused for the agent and for a duplicate.
	mux.HandleFunc("POST /v1/payroll/arrears", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.ArrearsPostInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.PostArrearsInput(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("POST /v1/payroll/inputs", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.PayrollInputInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			httpx.WriteError(w, httpx.BadRequest("bad json"))
			return
		}
		out, err := s.Payroll.CreatePayrollInput(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("POST /v1/payroll/inputs/{id}/approve", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Payroll.ApprovePayrollInput(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "approved"})
	})
	mux.HandleFunc("POST /v1/payroll/permits", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.PermitInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.CreatePermit(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/payroll/permits", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListPermits(r.Context(), r.URL.Query().Get("employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/payroll/inputs", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListPayrollInputs(r.Context(), r.URL.Query().Get("employee_id"), r.URL.Query().Get("period_start"), r.URL.Query().Get("period_end"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/payroll/components/definitions", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.ComponentDef
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			httpx.WriteError(w, httpx.BadRequest("bad json"))
			return
		}
		out, err := s.Payroll.CreateComponentDef(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/payroll/components/definitions", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListComponentDefs(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/payroll/compensation/structures", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.StructureInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			httpx.WriteError(w, httpx.BadRequest("bad json"))
			return
		}
		if err := s.Payroll.CreateStructure(r.Context(), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "created"})
	})
	mux.HandleFunc("POST /v1/payroll/employments", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.EmploymentInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			httpx.WriteError(w, httpx.BadRequest("bad json"))
			return
		}
		out, err := s.Payroll.CreateEmployment(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/payroll/employees/{id}/employments", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListEmployments(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/payroll/component-overrides", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in payroll.OverrideInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			httpx.WriteError(w, httpx.BadRequest("bad json"))
			return
		}
		if err := s.Payroll.SetOverride(r.Context(), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "saved"})
	})
	mux.HandleFunc("POST /v1/pay-components", func(w http.ResponseWriter, r *http.Request) {
		var in payroll.ComponentCreateInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Payroll.CreateComponent(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/pay-components", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.ListComponents(r.Context(), r.URL.Query().Get("employee_id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/pay-runs/{id}/bank-file", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Payroll.PaymentFileForRun(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/payroll/tax-export", func(w http.ResponseWriter, r *http.Request) {
		year := 0
		if y := r.URL.Query().Get("year"); y != "" {
			for _, c := range y {
				if c < '0' || c > '9' {
					httpx.WriteError(w, httpx.BadRequest("year must be a number"))
					return
				}
				year = year*10 + int(c-'0')
			}
		}
		out, err := s.Payroll.TaxExport(r.Context(), year)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/payroll/year-end", func(w http.ResponseWriter, r *http.Request) {
		year := 0
		if y := r.URL.Query().Get("year"); y != "" {
			for _, c := range y {
				if c < '0' || c > '9' {
					httpx.WriteError(w, httpx.BadRequest("year must be a number"))
					return
				}
				year = year*10 + int(c-'0')
			}
		}
		out, err := s.Payroll.YearEndForm(r.Context(), r.URL.Query().Get("employee_id"), year)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
}

func (s *Server) acct(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/accounts", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListAccounts(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/accounts", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Code   string `json:"code"`
			Name   string `json:"name"`
			Type   string `json:"type"`
			Normal string `json:"normal"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Acct.CreateAccount(r.Context(), in.Code, in.Name, in.Type, in.Normal); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/periods", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListPeriods(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/periods", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Label string `json:"label"`
			Start string `json:"start_date"`
			End   string `json:"end_date"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Acct.CreatePeriod(r.Context(), in.Label, in.Start, in.End); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/periods/{id}/reopen", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Reason string `json:"reason"`
		}
		_ = httpx.DecodeJSON(r, &in)
		if err := s.Acct.ReopenPeriod(r.Context(), r.PathValue("id"), in.Reason); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "open"})
	})

	mux.HandleFunc("POST /v1/periods/{id}/lock", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Acct.ClosePeriod(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "locked"})
	})
	mux.HandleFunc("POST /v1/journals", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Date        string                        `json:"date"`
			Memo        string                        `json:"memo"`
			SourceType  string                        `json:"source_type"`
			SourceID    string                        `json:"source_id"`
			Idempotency string                        `json:"idempotency_key"`
			Lines       []accounting.JournalLineInput `json:"lines"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, num, err := s.Acct.PostJournal(r.Context(), in.Date, in.Memo, in.SourceType, in.SourceID, in.Idempotency, in.Lines)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id, "number": num})
	})
	mux.HandleFunc("POST /v1/journals/{id}/reverse", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		rev, err := s.Acct.ReverseJournal(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"reversal_id": rev})
	})
	mux.HandleFunc("GET /v1/journals", func(w http.ResponseWriter, r *http.Request) {
		limit, offset := httpx.ParsePagination(r)
		out, err := s.Acct.ListJournals(r.Context(), limit, offset)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/invoices", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Number   string                    `json:"number"`
			Customer string                    `json:"customer_name"`
			Email    string                    `json:"customer_email"`
			Issue    string                    `json:"issue_date"`
			Due      string                    `json:"due_date"`
			Memo     string                    `json:"memo"`
			Send     bool                      `json:"send"`
			Lines    []accounting.DocLineInput `json:"lines"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateInvoice(r.Context(), in.Number, in.Customer, in.Email, in.Issue, in.Due, in.Memo, in.Lines, in.Send)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("POST /v1/bills", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Number          string                    `json:"number"`
			Vendor          string                    `json:"vendor_name"`
			PurchaseOrderID string                    `json:"purchase_order_id"`
			Issue           string                    `json:"issue_date"`
			Due             string                    `json:"due_date"`
			Memo            string                    `json:"memo"`
			Lines           []accounting.DocLineInput `json:"lines"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateBillPO(r.Context(), in.Number, in.Vendor, in.PurchaseOrderID, in.Issue, in.Due, in.Memo, in.Lines)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/invoices", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListInvoices(r.Context(), r.URL.Query().Get("status"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/invoices/{id}", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.GetInvoice(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/payments", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListPayments(r.Context(), r.URL.Query().Get("kind"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/bills", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListBills(r.Context(), r.URL.Query().Get("status"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/bills/{id}", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.GetBill(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/bills/{id}/approve", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Acct.ApproveBill(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "approved"})
	})
	mux.HandleFunc("POST /v1/bills/{id}/post", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		jid, err := s.Acct.PostBill(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "posted", "journal_id": jid})
	})
	mux.HandleFunc("POST /v1/invoices/{id}/void", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Acct.VoidInvoice(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "void"})
	})
	// Dispute holds: the money stays on the books, but the document leaves
	// dunning and payment runs until a person releases it.
	mux.HandleFunc("GET /v1/holds", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListHeld(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/invoices/{id}/hold", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Reason string `json:"reason"`
		}
		_ = httpx.DecodeJSON(r, &in)
		if err := s.Acct.HoldInvoice(r.Context(), r.PathValue("id"), in.Reason); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "held"})
	})
	mux.HandleFunc("POST /v1/invoices/{id}/release", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Acct.ReleaseInvoiceHold(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "released"})
	})
	mux.HandleFunc("POST /v1/invoices/{id}/write-off", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Reason string `json:"reason"`
			Date   string `json:"date"`
		}
		_ = httpx.DecodeJSON(r, &in)
		out, err := s.Acct.WriteOffInvoice(r.Context(), r.PathValue("id"), in.Reason, in.Date)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/bills/{id}/hold", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Reason string `json:"reason"`
		}
		_ = httpx.DecodeJSON(r, &in)
		if err := s.Acct.HoldBill(r.Context(), r.PathValue("id"), in.Reason); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "held"})
	})
	mux.HandleFunc("POST /v1/bills/{id}/release", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Acct.ReleaseBillHold(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "released"})
	})

	// VAT return filings: draft from the report, then file with a reference.
	// A filed return keeps its numbers and never changes.
	mux.HandleFunc("GET /v1/vat-filings", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Acct.ListVATFilings(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/vat-filings", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			From string `json:"from"`
			To   string `json:"to"`
			Note string `json:"note"`
		}
		_ = httpx.DecodeJSON(r, &in)
		out, err := s.Acct.CreateDraftVATFiling(r.Context(), in.From, in.To, in.Note)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("POST /v1/vat-filings/{id}/file", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Reference string `json:"reference"`
		}
		_ = httpx.DecodeJSON(r, &in)
		out, err := s.Acct.FileVATFiling(r.Context(), r.PathValue("id"), in.Reference)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/exports/vat-filing.csv", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id := r.URL.Query().Get("id")
		if id == "" {
			httpx.WriteError(w, httpx.BadRequest("id required"))
			return
		}
		v, err := s.Acct.GetVATFiling(r.Context(), id)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=vat-filing-%s.csv", v.To))
		_, _ = w.Write([]byte(accounting.VATFilingCSV(v)))
	})

	mux.HandleFunc("POST /v1/credit-notes", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in accounting.CreditNoteInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateCreditNote(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/credit-notes", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListCreditNotes(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/credit-notes/{id}/issue", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		jid, err := s.Acct.IssueCreditNote(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "issued", "journal_id": jid})
	})
	mux.HandleFunc("GET /v1/parties", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListParties(r.Context(), r.URL.Query().Get("kind"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/parties", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in accounting.PartyInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Acct.CreateParty(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("POST /v1/periods/{id}/checklist", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Lock  bool `json:"lock"`
			Force bool `json:"force"`
		}
		_ = httpx.DecodeJSON(r, &in)
		if in.Lock {
			checks, err := s.Acct.PeriodCloseChecklistAndLock(r.Context(), r.PathValue("id"), in.Force)
			if err != nil {
				httpx.WriteError(w, err)
				return
			}
			httpx.WriteJSON(w, 200, map[string]any{"checks": checks})
			return
		}
		checks, err := s.Acct.PeriodCloseChecklist(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"checks": checks})
	})
	mux.HandleFunc("GET /v1/reports/general-ledger", func(w http.ResponseWriter, r *http.Request) {
		acct := r.URL.Query().Get("account")
		if acct == "" {
			httpx.WriteError(w, httpx.BadRequest("account required"))
			return
		}
		from := r.URL.Query().Get("from")
		to := r.URL.Query().Get("to")
		if from == "" {
			from = "2000-01-01"
		}
		if to == "" {
			to = time.Now().UTC().Format("2006-01-02")
		}
		lines, opening, err := s.Acct.GeneralLedger(r.Context(), acct, from, to)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"account": acct, "opening_cents": opening, "lines": lines})
	})
	mux.HandleFunc("GET /v1/reports/cash-flow", func(w http.ResponseWriter, r *http.Request) {
		from := r.URL.Query().Get("from")
		to := r.URL.Query().Get("to")
		if from == "" {
			from = "2000-01-01"
		}
		if to == "" {
			to = time.Now().UTC().Format("2006-01-02")
		}
		out, err := s.Acct.CashFlow(r.Context(), from, to)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/reports/bank-reconciliations", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListReconciliations(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/bank-reconciliations", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			BankAccountCode  string                     `json:"bank_account_code"`
			StatementDate    string                     `json:"statement_date"`
			StatementBalance int64                      `json:"statement_balance_cents"`
			Lines            []accounting.BankLineInput `json:"lines"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateReconciliation(r.Context(), in.BankAccountCode, in.StatementDate, in.StatementBalance, in.Lines)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/bank-reconciliations/{id}", func(w http.ResponseWriter, r *http.Request) {
		view, _, detail, err := s.Acct.GetReconciliation(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"reconciliation": view, "lines": detail})
	})
	mux.HandleFunc("POST /v1/bank-reconciliations/{id}/lines/{lineId}/match", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			JournalID string `json:"journal_id"`
		}
		_ = httpx.DecodeJSON(r, &in)
		if err := s.Acct.MatchBankLine(r.Context(), r.PathValue("id"), r.PathValue("lineId"), in.JournalID); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "matched"})
	})
	mux.HandleFunc("GET /v1/budgets", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListBudgets(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/budgets", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Name  string                       `json:"name"`
			Year  int                          `json:"year"`
			Lines []accounting.BudgetLineInput `json:"lines"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateBudget(r.Context(), in.Name, in.Year, in.Lines)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/budgets/{id}/vs-actual", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.BudgetVsActual(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/fixed-assets", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in accounting.AssetInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Acct.CreateAsset(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/fixed-assets", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListAssets(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/fixed-assets/{id}/depreciate", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			PeriodMonth string `json:"period_month"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		amt, jid, err := s.Acct.PostDepreciation(r.Context(), r.PathValue("id"), in.PeriodMonth)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"amount_cents": amt, "journal_id": jid})
	})
	mux.HandleFunc("POST /v1/fx-rates", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in accounting.FXInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Acct.SetFXRate(r.Context(), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/fx-rates/convert", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		var amt int64
		for _, c := range q.Get("amount_cents") {
			if c < '0' || c > '9' {
				if c != '-' {
					httpx.WriteError(w, httpx.BadRequest("amount_cents must be a number"))
					return
				}
			}
		}
		_ = q.Get("amount_cents")
		amtStr := q.Get("amount_cents")
		for _, c := range amtStr {
			if c >= '0' && c <= '9' {
				amt = amt*10 + int64(c-'0')
			}
		}
		converted, rate, err := s.Acct.ConvertCents(r.Context(), amt, q.Get("from"), q.Get("to"), q.Get("date"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"converted_cents": converted, "rate_micros": rate})
	})
	mux.HandleFunc("POST /v1/opening-balances", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			AsOfDate string                    `json:"as_of_date"`
			Items    []accounting.OpeningInput `json:"items"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		jid, err := s.Acct.SetOpeningBalances(r.Context(), in.AsOfDate, in.Items)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"journal_id": jid})
	})
	mux.HandleFunc("GET /v1/opening-balances", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListOpeningBalances(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/recurring-journals", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in accounting.RecurringInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, err := s.Acct.CreateRecurring(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id})
	})
	mux.HandleFunc("GET /v1/recurring-journals", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListRecurring(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/recurring-journals/run-due", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			AsOf string `json:"as_of"`
		}
		_ = httpx.DecodeJSON(r, &in)
		n, err := s.Acct.RunDueRecurring(r.Context(), in.AsOf)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"posted": n})
	})
	mux.HandleFunc("POST /v1/payments", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			InvoiceID string `json:"invoice_id"`
			BillID    string `json:"bill_id"`
			Amount    int64  `json:"amount_cents"`
			Date      string `json:"date"`
			Method    string `json:"method"`
			BankCode  string `json:"bank_account_code"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if in.BillID != "" {
			if err := s.Acct.RecordBillPayment(r.Context(), in.BillID, in.Amount, in.Date, in.Method, in.BankCode); err != nil {
				httpx.WriteError(w, err)
				return
			}
			httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
			return
		}
		if err := s.Acct.RecordInvoicePaymentV2(r.Context(), in.InvoiceID, in.Amount, in.Date, in.Method, in.BankCode); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/reports/trial-balance", func(w http.ResponseWriter, r *http.Request) {
		asOf := r.URL.Query().Get("as_of")
		if asOf == "" {
			asOf = time.Now().UTC().Format("2006-01-02")
		}
		rows, td, tc, err := s.Acct.TrialBalanceFilteredDept(r.Context(), asOf, r.URL.Query().Get("entity_code"), r.URL.Query().Get("cost_center_code"), r.URL.Query().Get("project_code"), r.URL.Query().Get("department_code"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"rows": rows, "total_debit_cents": td, "total_credit_cents": tc, "balanced": td == tc})
	})
	mux.HandleFunc("POST /v1/reports/consolidate", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "manager"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var in struct {
			Date        string `json:"date"`
			EntityCode  string `json:"entity_code"`
			AccountCode string `json:"account_code"`
			Memo        string `json:"memo"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		id, num, err := s.Acct.IntercompanyElimination(r.Context(), in.Date, in.EntityCode, in.AccountCode, in.Memo)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"id": id, "number": num})
	})
	mux.HandleFunc("GET /v1/reports/aging", func(w http.ResponseWriter, r *http.Request) {
		asOf := r.URL.Query().Get("as_of")
		if asOf == "" {
			asOf = time.Now().UTC().Format("2006-01-02")
		}
		ar, err := s.Acct.Aging(r.Context(), "ar", asOf)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		ap, err := s.Acct.Aging(r.Context(), "ap", asOf)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"ar": ar, "ap": ap})
	})
	mux.HandleFunc("GET /v1/reports/pl", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		from, to := q.Get("from"), q.Get("to")
		// Range mode (from/to) also returns the window before it, so a person
		// can see this month against the last one. Without from/to the old
		// as-of view is unchanged.
		if from != "" || to != "" {
			if from == "" || to == "" {
				httpx.WriteError(w, httpx.BadRequest("send both from and to as dates like 2026-01-01"))
				return
			}
			revenue, expense, err := s.Acct.PLRange(r.Context(), from, to)
			if err != nil {
				httpx.WriteError(w, err)
				return
			}
			prevFrom, prevTo, err := accounting.PreviousRange(from, to)
			if err != nil {
				httpx.WriteError(w, err)
				return
			}
			prevRevenue, prevExpense, err := s.Acct.PLRange(r.Context(), prevFrom, prevTo)
			if err != nil {
				httpx.WriteError(w, err)
				return
			}
			hettp := func(now, before int64) map[string]any {
				// No percentage when the earlier window is zero: it would read
				// as an infinite jump instead of "new".
				var pct *float64
				if before != 0 {
					v := float64(now-before) * 100 / float64(before)
					pct = &v
				}
				return map[string]any{"change_cents": now - before, "change_percent": pct}
			}
			httpx.WriteJSON(w, 200, map[string]any{
				"mode": "range", "from": from, "to": to,
				"revenue_cents": revenue, "expense_cents": expense, "net_cents": revenue - expense,
				"previous": map[string]any{
					"from": prevFrom, "to": prevTo,
					"revenue_cents": prevRevenue, "expense_cents": prevExpense,
					"net_cents": prevRevenue - prevExpense,
				},
				"change": map[string]any{
					"revenue": hettp(revenue, prevRevenue),
					"expense": hettp(expense, prevExpense),
					"net":     hettp(revenue-expense, prevRevenue-prevExpense),
				},
			})
			return
		}
		asOf := q.Get("as_of")
		if asOf == "" {
			asOf = time.Now().UTC().Format("2006-01-02")
		}
		rows, _, _, err := s.Acct.TrialBalance(r.Context(), asOf)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		var revenue, expense int64
		for _, row := range rows {
			switch row.Type {
			case "income":
				revenue += row.Credit - row.Debit
			case "expense":
				expense += row.Debit - row.Credit
			}
		}
		httpx.WriteJSON(w, 200, map[string]any{"revenue_cents": revenue, "expense_cents": expense, "net_cents": revenue - expense})
	})
	mux.HandleFunc("GET /v1/reports/balance-sheet", func(w http.ResponseWriter, r *http.Request) {
		asOf := r.URL.Query().Get("as_of")
		if asOf == "" {
			asOf = time.Now().UTC().Format("2006-01-02")
		}
		rows, _, _, err := s.Acct.TrialBalance(r.Context(), asOf)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		assets, liab, equity, retained, lines, balanced := accounting.BuildBalanceSheet(rows)
		httpx.WriteJSON(w, 200, map[string]any{
			"assets_cents": assets, "liabilities_cents": liab,
			"equity_cents": equity + retained, "retained_earnings_cents": retained,
			"current_earnings_cents": retained,
			"balanced":               balanced,
			"rows":                   lines,
			"as_of":                  asOf,
		})
	})
	s.acctP5(mux)
	s.phase6(mux)
	s.phase34(mux)
	s.phase511(mux)
	s.hrFoundation(mux)
	s.hrReads(mux)
	s.hrOffboarding(mux)
	s.hrTimesheets(mux)
	s.hrDevelopment(mux)
	s.hrCases(mux)
	s.hrIntelligence(mux)
	s.hrPhase7(mux)
	s.hrRivals(mux)
}

func (s *Server) flex(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/meta/objects", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Meta.ListObjects(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/meta/fields", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ObjectKey string `json:"object_key"`
			Key       string `json:"key"`
			Label     string `json:"label"`
			Type      string `json:"type"`
			Required  bool   `json:"required"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Meta.AddField(r.Context(), in.ObjectKey, in.Key, in.Label, in.Type, in.Required); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/workflow-definitions", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Meta.ListWorkflowDefs(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/workflow-definitions", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Key   string         `json:"key"`
			Label string         `json:"label"`
			Steps []meta.StepDef `json:"steps"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Meta.SaveWorkflowDef(r.Context(), in.Key, in.Label, in.Steps)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/document-templates", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Meta.ListDocumentTemplates(r.Context(), r.URL.Query().Get("key"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/document-templates", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Key    string `json:"key"`
			Kind   string `json:"kind"`
			Body   string `json:"body"`
			Active *bool  `json:"active"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		active := true
		if in.Active != nil {
			active = *in.Active
		}
		out, err := s.Meta.SaveDocumentTemplate(r.Context(), in.Key, in.Kind, in.Body, active)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("GET /v1/rules", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Rules.List(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/rules", func(w http.ResponseWriter, r *http.Request) {
		var in rules.CreateInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Rules.Create(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("POST /v1/rules/test", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Expression string             `json:"expression"`
			Cases      []rulcalc.TestCase `json:"cases"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.Rules.Test(in.Expression, in.Cases); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "pass"})
	})
	mux.HandleFunc("POST /v1/rules/{id}/approve", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Rules.Approve(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "approved"})
	})
	mux.HandleFunc("POST /v1/rules/{id}/deactivate", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Rules.Deactivate(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "archived"})
	})
	mux.HandleFunc("GET /v1/capabilities", func(w http.ResponseWriter, r *http.Request) {
		var out []map[string]any
		err := s.tenant(r.Context(), func(tx pgx.Tx) error {
			rows, err := tx.Query(r.Context(), `
				select module, capability, description, test_ref from capabilities
				where tenant_id=$1 or tenant_id is null order by module, capability`, httpx.TenantID(r.Context()))
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var m, c, d, t string
				_ = rows.Scan(&m, &c, &d, &t)
				out = append(out, map[string]any{"module": m, "capability": c, "description": d, "test_ref": t})
			}
			return rows.Err()
		})
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
}

func (s *Server) ops(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/health", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /openapi.json", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, 200, OpenAPI())
	})
	mux.HandleFunc("GET /v1/outbox/pending", func(w http.ResponseWriter, r *http.Request) {
		if err := httpx.RequireRole(r.Context(), "admin"); err != nil {
			httpx.WriteError(w, err)
			return
		}
		var out []map[string]any
		err := s.tenant(r.Context(), func(tx pgx.Tx) error {
			rows, err := tx.Query(r.Context(), `
				select id, kind, status, attempts, created_at::text, payload, idempotency_key from outbox
				where tenant_id=$1 order by created_at desc limit 50`, httpx.TenantID(r.Context()))
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var m map[string]any = map[string]any{}
				var id, kind, status, created string
				var att int
				var payload []byte
				var idem string
				_ = rows.Scan(&id, &kind, &status, &att, &created, &payload, &idem)
				var p struct {
					To      string `json:"to"`
					Subject string `json:"subject"`
				}
				_ = json.Unmarshal(payload, &p)
				m["id"], m["kind"], m["status"], m["attempts"], m["created_at"] = id, kind, status, att, created
				m["to"], m["subject"], m["idempotency_key"] = p.To, p.Subject, idem
				out = append(out, m)
			}
			return rows.Err()
		})
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
}

// ProcessOutbox sends due emails via Resend when a key exists; otherwise it
// marks rows sent locally (dev). Retries use MarkRetry backoff.
func (s *Server) ProcessOutbox(ctx context.Context) (int, error) {
	var processed int
	err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		claimed, err := outbox.ClaimDue(ctx, tx, 20)
		if err != nil {
			return err
		}
		for _, c := range claimed {
			processed++
			var payload struct {
				To      string `json:"to"`
				Subject string `json:"subject"`
				Body    string `json:"body"`
			}
			_ = json.Unmarshal(c.Payload, &payload)
			if s.Resend != "" && payload.To != "" {
				if err := sendResend(ctx, s.Resend, s.From, payload.To, payload.Subject, payload.Body); err != nil {
					_ = outbox.MarkRetry(ctx, tx, c.ID, err.Error())
					continue
				}
			}
			if err := outbox.MarkSent(ctx, tx, c.ID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return processed, err
	}
	// Webhook deliveries ride the same tick (HTTP receivers get events).
	if n, werr := s.Acct.DeliverWebhooks(ctx, 20); werr != nil {
		return processed + n, werr
	} else {
		processed += n
	}
	return processed, nil
}

// ReplayDeadOutbox moves dead-letter outbox rows back to pending so they are
// retried after the cause (email outage, bad payload) is fixed.
func (s *Server) ReplayDeadOutbox(ctx context.Context) (int64, error) {
	var n int64
	err := s.Store.WithUser(ctx, "", func(tx pgx.Tx) error {
		var err error
		n, err = outbox.ReplayDead(ctx, tx)
		return err
	})
	return n, err
}

func sendResend(ctx context.Context, key, from, to, subject, body string) error {
	payload, _ := json.Marshal(map[string]any{
		"from": from, "to": []string{to}, "subject": subject, "text": body,
	})
	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.resend.com/emails", strings.NewReader(string(payload)))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("resend %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

// OpenAPI returns the route surface built from every registered route.
// tools/gen-openapi-routes.mjs writes openAPIRoutes.go from the router;
// TestOpenAPIContract fails if the file, source, and spec drift apart.
func OpenAPI() map[string]any {
	paths := map[string]any{}
	for _, r := range openAPIRoutes {
		parts := strings.SplitN(r, " ", 2)
		if len(parts) != 2 {
			continue
		}
		method, path := strings.ToLower(parts[0]), parts[1]
		item, ok := paths[path].(map[string]any)
		if !ok {
			item = map[string]any{}
			paths[path] = item
		}
		item[method] = map[string]any{
			"summary":   "Flow API",
			"responses": map[string]any{"200": map[string]any{"description": "OK"}},
		}
	}
	return map[string]any{
		"openapi": "3.1.0",
		"info":    map[string]any{"title": "Flow API", "version": "1.0.0"},
		"paths":   paths,
	}
}
