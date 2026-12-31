package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestMCPHandshakeAndToolsList checks the MCP endpoint protocol without a
// database: initialize, tools/list, ping, unknown method and bad JSON.
func TestMCPHandshakeAndToolsList(t *testing.T) {
	s := &Server{App: nil}
	mux := http.NewServeMux()
	s.mcp(mux)
	call := func(body string) (*httptest.ResponseRecorder, map[string]any) {
		req := httptest.NewRequest(http.MethodPost, "/v1/mcp", strings.NewReader(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec, out
	}
	rec, out := call(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
	if rec.Code != 200 || out["result"] == nil {
		t.Fatalf("initialize: %d %s", rec.Code, rec.Body.String())
	}
	res := out["result"].(map[string]any)
	if res["protocolVersion"] == "" || res["serverInfo"] == nil {
		t.Fatalf("initialize result: %v", res)
	}
	rec, out = call(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	if rec.Code != 200 {
		t.Fatalf("tools/list: %d", rec.Code)
	}
	tools := out["result"].(map[string]any)["tools"].([]any)
	names := map[string]bool{}
	for _, raw := range tools {
		m := raw.(map[string]any)
		names[m["name"].(string)] = true
		if m["description"] == "" || m["inputSchema"] == nil {
			t.Fatalf("tool missing description/schema: %v", m)
		}
	}
	for _, want := range []string{"list_employees", "trial_balance", "list_invoices"} {
		if !names[want] {
			t.Fatalf("tool %s missing: %v", want, names)
		}
	}
	rec, _ = call(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("notification: %d", rec.Code)
	}
	rec, out = call(`{"jsonrpc":"2.0","id":3,"method":"no/such"}`)
	errObj, _ := out["error"].(map[string]any)
	if rec.Code != 200 || errObj == nil || int(errObj["code"].(float64)) != -32601 {
		t.Fatalf("unknown method: %s", rec.Body.String())
	}
	rec, out = call(`{not json`)
	errObj, _ = out["error"].(map[string]any)
	if errObj == nil || int(errObj["code"].(float64)) != -32700 {
		t.Fatalf("bad json: %s", rec.Body.String())
	}
	rec, out = call(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"nope"}}`)
	errObj, _ = out["error"].(map[string]any)
	if errObj == nil {
		t.Fatalf("unknown tool must be an error: %s", rec.Body.String())
	}
}
