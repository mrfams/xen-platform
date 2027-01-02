package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"xeem/api/internal/httpx"
)

// Minimal Model Context Protocol (MCP) endpoint for external agents over
// Streamable HTTP (JSON-RPC 2.0 POST). It uses the normal API auth: a Xeem
// API key (xeem_sk_...) or a session must be present, so tenant isolation,
// roles, permissions and scopes apply to every tool call. Only read tools are
// exposed, and the agent actor type can never write through them.

type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type mcpTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

func mcpTools() []mcpTool {
	return []mcpTool{
		{
			Name:        "list_employees",
			Description: "List employees in the current organization. Needs people.read. Sensitive fields follow people.sensitive.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"search": map[string]any{"type": "string", "description": "name or email text"},
					"limit":  map[string]any{"type": "integer", "minimum": 1, "maximum": 100, "default": 25},
				},
			},
		},
		{
			Name:        "trial_balance",
			Description: "Get the trial balance for a date. Needs finance.read.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"as_of": map[string]any{"type": "string", "description": "date like 2026-01-31 (default today)"},
				},
			},
		},
		{
			Name:        "list_invoices",
			Description: "List invoices in the current organization. Needs finance.read.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"status": map[string]any{"type": "string", "description": "draft, sent, partial, paid, void or written_off"},
				},
			},
		},
	}
}

func (s *Server) mcp(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/mcp", func(w http.ResponseWriter, r *http.Request) {
		var req mcpRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			writeMCPError(w, nil, -32700, "parse error")
			return
		}
		if req.JSONRPC != "2.0" || req.Method == "" {
			writeMCPError(w, req.ID, -32600, "invalid request")
			return
		}
		switch req.Method {
		case "notifications/initialized":
			w.WriteHeader(http.StatusAccepted)
		case "initialize":
			writeMCPResult(w, req.ID, map[string]any{
				"protocolVersion": "2025-06-18",
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": "xeem", "version": "1.0.0"},
			})
		case "ping":
			writeMCPResult(w, req.ID, map[string]any{})
		case "tools/list":
			writeMCPResult(w, req.ID, map[string]any{"tools": mcpTools()})
		case "tools/call":
			var p struct {
				Name      string          `json:"name"`
				Arguments json.RawMessage `json:"arguments"`
			}
			if err := json.Unmarshal(req.Params, &p); err != nil || p.Name == "" {
				writeMCPError(w, req.ID, -32602, "tools/call needs a tool name")
				return
			}
			text, err := s.mcpCall(r, p.Name, p.Arguments)
			if err != nil {
				writeMCPError(w, req.ID, -32000, err.Error())
				return
			}
			writeMCPResult(w, req.ID, map[string]any{
				"content": []map[string]any{{"type": "text", "text": text}},
				"isError": false,
			})
		default:
			writeMCPError(w, req.ID, -32601, "method not found: "+req.Method)
		}
	})
}

func (s *Server) mcpCall(r *http.Request, name string, args json.RawMessage) (string, error) {
	ctx := r.Context()
	switch name {
	case "list_employees":
		var a struct {
			Search string `json:"search"`
			Limit  int    `json:"limit"`
		}
		_ = json.Unmarshal(args, &a)
		if a.Limit <= 0 || a.Limit > 100 {
			a.Limit = 25
		}
		rows, total, err := s.HR.ListEmployees(ctx, strings.TrimSpace(a.Search), a.Limit, 0)
		if err != nil {
			return "", err
		}
		raw, _ := json.Marshal(map[string]any{"employees": rows, "total": total})
		return string(raw), nil
	case "trial_balance":
		var a struct {
			AsOf string `json:"as_of"`
		}
		_ = json.Unmarshal(args, &a)
		rows, debit, credit, err := s.Acct.TrialBalance(ctx, strings.TrimSpace(a.AsOf))
		if err != nil {
			return "", err
		}
		raw, _ := json.Marshal(map[string]any{"rows": rows, "total_debit_cents": debit, "total_credit_cents": credit})
		return string(raw), nil
	case "list_invoices":
		var a struct {
			Status string `json:"status"`
		}
		_ = json.Unmarshal(args, &a)
		rows, err := s.Acct.ListInvoices(ctx, strings.TrimSpace(a.Status))
		if err != nil {
			return "", err
		}
		raw, _ := json.Marshal(map[string]any{"invoices": rows})
		return string(raw), nil
	default:
		return "", httpx.BadRequest("unknown tool: " + name)
	}
}

func writeMCPResult(w http.ResponseWriter, id json.RawMessage, result any) {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
}

func writeMCPError(w http.ResponseWriter, id json.RawMessage, code int, msg string) {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"jsonrpc": "2.0", "id": id,
		"error": map[string]any{"code": code, "message": msg},
	})
}
