package httpapi

import (
	"io"
	"net/http"

	"xeem/api/internal/accounting"
	"xeem/api/internal/httpx"
)

// Connector routes: list and save tenant integrations, run bank feed and
// Google Workspace sync, send a Slack test message, receive Stripe billing
// webhooks, and read billing state.
func (s *Server) connectors(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/connectors", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.ListConnectors(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("PUT /v1/connectors/{kind}", func(w http.ResponseWriter, r *http.Request) {
		var in accounting.ConnectorInput
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.WriteError(w, err)
			return
		}
		out, err := s.Acct.SaveConnector(r.Context(), r.PathValue("kind"), in)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/connectors/{kind}/sync", func(w http.ResponseWriter, r *http.Request) {
		var out map[string]any
		var err error
		switch r.PathValue("kind") {
		case "bank_feed":
			out, err = s.Acct.SyncBankFeed(r.Context())
		case "google_workspace":
			out, err = s.Acct.SyncGoogleWorkspace(r.Context())
		default:
			httpx.WriteError(w, httpx.BadRequest("this connector does not have a sync. Use kind bank_feed or google_workspace, or the test route for slack."))
			return
		}
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	mux.HandleFunc("POST /v1/connectors/slack/test", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Text string `json:"text"`
		}
		_ = httpx.DecodeJSON(r, &in)
		if err := s.Acct.TestSlack(r.Context(), in.Text); err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, map[string]any{"sent": true})
	})
	mux.HandleFunc("GET /v1/billing", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.Acct.GetBilling(r.Context())
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
	// Public: Stripe posts here. The tenant id is in the path and the
	// Stripe-Signature header must match that tenant's signing secret.
	mux.HandleFunc("POST /v1/connectors/stripe/webhook/{tenant_id}", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			httpx.WriteError(w, httpx.BadRequest("body could not be read"))
			return
		}
		out, err := s.Acct.StripeWebhook(r.Context(), r.PathValue("tenant_id"), r.Header.Get("Stripe-Signature"), body)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		httpx.WriteJSON(w, 200, out)
	})
}
