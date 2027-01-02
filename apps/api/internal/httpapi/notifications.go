package httpapi

import (
	"net/http"

	"xeem/api/internal/httpx"
)

func (s *Server) notifications(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/notifications", func(w http.ResponseWriter, r *http.Request) {
		tid := httpx.TenantID(r.Context())
		uid := httpx.UserID(r.Context())
		limit, offset := httpx.ParsePagination(r)
		rows, err := s.Store.Pool.Query(r.Context(), `
			select id::text, kind, title, body, link, coalesce(read_at::text,''), created_at::text
			from notifications
			where tenant_id=$1 and (user_id is null or user_id=$2::uuid)
			order by created_at desc
			limit $3 offset $4`, tid, uid, limit, offset)
		if err != nil {
			httpx.WriteError(w, httpx.Internal("query failed"))
			return
		}
		defer rows.Close()
		out := []map[string]any{}
		for rows.Next() {
			var id, kind, title, body, link, readAt, createdAt string
			if err := rows.Scan(&id, &kind, &title, &body, &link, &readAt, &createdAt); err != nil {
				continue
			}
			out = append(out, map[string]any{
				"id": id, "kind": kind, "title": title, "body": body,
				"link": link, "read_at": readAt, "created_at": createdAt,
			})
		}
		httpx.WriteJSON(w, 200, map[string]any{"items": out})
	})

	mux.HandleFunc("POST /v1/notifications/{id}/read", func(w http.ResponseWriter, r *http.Request) {
		tid := httpx.TenantID(r.Context())
		uid := httpx.UserID(r.Context())
		id := r.PathValue("id")
		_, err := s.Store.Pool.Exec(r.Context(), `
			update notifications set read_at=now()
			where id=$1 and tenant_id=$2 and (user_id is null or user_id=$3::uuid)`,
			id, tid, uid)
		if err != nil {
			httpx.WriteError(w, httpx.Internal("update failed"))
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("POST /v1/notifications/read-all", func(w http.ResponseWriter, r *http.Request) {
		tid := httpx.TenantID(r.Context())
		uid := httpx.UserID(r.Context())
		_, err := s.Store.Pool.Exec(r.Context(), `
			update notifications set read_at=now()
			where tenant_id=$1 and (user_id is null or user_id=$2::uuid) and read_at is null`,
			tid, uid)
		if err != nil {
			httpx.WriteError(w, httpx.Internal("update failed"))
			return
		}
		httpx.WriteJSON(w, 200, map[string]string{"status": "ok"})
	})
}
