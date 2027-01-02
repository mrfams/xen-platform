package httpapi

import (
	"net/http"
	"strings"

	"xeem/api/internal/app"
	"xeem/api/internal/httpx"
	"xeem/api/internal/refdata"
)

// org registers the universal organization model endpoints: profile,
// switching, roles and permissions, member lifecycle, invitations,
// ownership transfer, structure, teams, and locations.
func (s *Server) org(mux *http.ServeMux) {
	// ---- fixed reference lists (countries, currencies, time zones)
	mux.HandleFunc("GET /v1/reference", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, 200, refdata.Reference())
	})

	// ---- worker types (tenant-defined picker list for people forms)
	mux.HandleFunc("GET /v1/worker-types", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.App.ListWorkerTypes(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/worker-types", func(w http.ResponseWriter, r *http.Request) {
		var in app.WorkerTypeInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.App.CreateWorkerType(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})

	// ---- active organization and switching
	mux.HandleFunc("POST /v1/auth/switch-org", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			TenantID string `json:"tenant_id"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		org, role, err := s.App.SwitchOrg(r.Context(), in.TenantID)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"tenant_id": org.ID, "role": role, "organization": org})
	})
	mux.HandleFunc("GET /v1/organizations", func(w http.ResponseWriter, r *http.Request) {
		rows, err := s.App.ListMemberships(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, rows)
	})
	mux.HandleFunc("POST /v1/organizations", func(w http.ResponseWriter, r *http.Request) {
		var in app.OrgCreateInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		org, err := s.App.CreateOrganization(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, org)
	})
	mux.HandleFunc("GET /v1/organization", func(w http.ResponseWriter, r *http.Request) {
		org, err := s.App.GetOrganization(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, org)
	})
	mux.HandleFunc("PATCH /v1/organization", func(w http.ResponseWriter, r *http.Request) {
		var in app.OrgUpdateInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		org, err := s.App.UpdateOrganization(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, org)
	})

	// ---- roles and permissions
	mux.HandleFunc("GET /v1/org/roles", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.App.ListRoles(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/org/roles", func(w http.ResponseWriter, r *http.Request) {
		var in app.RoleInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.App.CreateRole(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("PATCH /v1/org/roles/{key}", func(w http.ResponseWriter, r *http.Request) {
		var in app.RoleUpdateInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.App.UpdateRole(r.Context(), r.PathValue("key"), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("DELETE /v1/org/roles/{key}", func(w http.ResponseWriter, r *http.Request) {
		if err := s.App.DeleteRole(r.Context(), r.PathValue("key")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "deleted"})
	})

	// ---- member lifecycle
	mux.HandleFunc("PATCH /v1/members/{userID}", func(w http.ResponseWriter, r *http.Request) {
		var in app.MemberUpdateInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		if err := s.App.UpdateMember(r.Context(), r.PathValue("userID"), in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/members/{userID}/suspend", func(w http.ResponseWriter, r *http.Request) {
		if err := s.App.SuspendMember(r.Context(), r.PathValue("userID")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "suspended"})
	})
	mux.HandleFunc("POST /v1/members/{userID}/restore", func(w http.ResponseWriter, r *http.Request) {
		if err := s.App.RestoreMember(r.Context(), r.PathValue("userID")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "active"})
	})
	mux.HandleFunc("DELETE /v1/members/{userID}", func(w http.ResponseWriter, r *http.Request) {
		if err := s.App.RemoveMember(r.Context(), r.PathValue("userID")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "removed"})
	})

	// ---- invitations (organization side)
	mux.HandleFunc("GET /v1/invitations", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.App.ListInvitations(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/invitations", func(w http.ResponseWriter, r *http.Request) {
		var in app.InviteInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.App.CreateInvitation(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("POST /v1/invitations/bulk", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Invites []struct {
				Email string `json:"email"`
				Role  string `json:"role"`
			} `json:"invites"`
			Emails        []string `json:"emails"`
			Role          string   `json:"role"`
			ExpiresInDays int      `json:"expires_in_days"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		type item struct {
			Email string `json:"email"`
			Role  string `json:"role"`
		}
		var items []item
		for _, v := range in.Invites {
			items = append(items, item{Email: v.Email, Role: v.Role})
		}
		for _, e := range in.Emails {
			items = append(items, item{Email: e, Role: in.Role})
		}
		if len(items) == 0 {
			httpx.WriteError(w, httpx.BadRequest("add at least one email"))
			return
		}
		if len(items) > 100 {
			httpx.WriteError(w, httpx.BadRequest("a bulk invite can have at most 100 people"))
			return
		}
		results := make([]map[string]any, 0, len(items))
		okCount := 0
		for _, it := range items {
			role := it.Role
			if role == "" {
				role = in.Role
			}
			out, err := s.App.CreateInvitation(r.Context(), app.InviteInput{
				Email: it.Email, Role: role, Kind: "email", ExpiresInDays: in.ExpiresInDays,
			})
			if err != nil {
				msg := "Could not invite this email."
				if he, ok := err.(*httpx.Error); ok && he.Status < 500 {
					msg = he.Message
				}
				results = append(results, map[string]any{"email": it.Email, "ok": false, "error": msg})
				continue
			}
			okCount++
			results = append(results, map[string]any{"email": it.Email, "ok": true, "id": out.ID, "invite_url": out.InviteURL})
		}
		httpx.WriteJSON(w, 200, map[string]any{"results": results, "sent": okCount, "total": len(items)})
	})
	mux.HandleFunc("POST /v1/invitations/{id}/resend", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.App.ResendInvitation(r.Context(), r.PathValue("id"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/invitations/{id}/revoke", func(w http.ResponseWriter, r *http.Request) {
		if err := s.App.RevokeInvitation(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "revoked"})
	})
	mux.HandleFunc("DELETE /v1/invitations/{id}", func(w http.ResponseWriter, r *http.Request) {
		if err := s.App.RevokeInvitation(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "revoked"})
	})

	// ---- public invitation token endpoints (no organization session needed)
	mux.HandleFunc("GET /v1/invite/{token}", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.App.PreviewInvitation(r.Context(), r.PathValue("token"))
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/invite/{token}/accept", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name     string `json:"name"`
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			// An empty body is fine for a signed-in member accepting.
			in = struct {
				Name     string `json:"name"`
				Email    string `json:"email"`
				Password string `json:"password"`
			}{}
		}
		bearer := ""
		if h := strings.TrimSpace(r.Header.Get("Authorization")); strings.HasPrefix(h, "Bearer ") {
			bearer = strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
		}
		out, err := s.App.AcceptInvitation(r.Context(), r.PathValue("token"), bearer, in.Name, in.Email, in.Password)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/invite/{token}/decline", func(w http.ResponseWriter, r *http.Request) {
		if err := s.App.DeclineInvitation(r.Context(), r.PathValue("token")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "declined"})
	})

	// ---- ownership transfer
	mux.HandleFunc("GET /v1/ownership/transfers", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.App.ListOwnershipTransfers(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/ownership/transfers", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			UserID string `json:"user_id"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.App.CreateOwnershipTransfer(r.Context(), in.UserID)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("POST /v1/ownership/transfers/{id}/accept", func(w http.ResponseWriter, r *http.Request) {
		if err := s.App.AcceptOwnershipTransfer(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "accepted"})
	})
	mux.HandleFunc("POST /v1/ownership/transfers/{id}/cancel", func(w http.ResponseWriter, r *http.Request) {
		if err := s.App.CancelOwnershipTransfer(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "cancelled"})
	})

	// ---- organization structure and optional groupings
	mux.HandleFunc("GET /v1/organization/structure", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.App.Structure(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("GET /v1/teams", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.App.ListTeams(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/teams", func(w http.ResponseWriter, r *http.Request) {
		var in app.TeamInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.App.CreateTeam(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("DELETE /v1/teams/{id}", func(w http.ResponseWriter, r *http.Request) {
		if err := s.App.DeleteTeam(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "deleted"})
	})
	mux.HandleFunc("GET /v1/locations", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.App.ListLocations(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/locations", func(w http.ResponseWriter, r *http.Request) {
		var in app.LocationInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.App.CreateLocation(r.Context(), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 201, out)
	})
	mux.HandleFunc("DELETE /v1/locations/{id}", func(w http.ResponseWriter, r *http.Request) {
		if err := s.App.DeleteLocation(r.Context(), r.PathValue("id")); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "deleted"})
	})
}
