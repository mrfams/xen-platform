package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Evidence of real use for the capability gate (Phase 2 of docs/archive/LAUNCH_PLAN-2026-12-24.md).
//
// Route use: every HTTP request made by the passing launch audit is recorded
// with its matched ServeMux pattern. Because a passing audit check asserts the
// exact response values, a hit here means the route was called and its result
// was checked.
//
// Table use: every SQL statement executed through the audit's store is parsed
// for table names. A passing audit run proves these tables were really read or
// written by a checked flow.

type routeUse struct {
	Route  string         `json:"route"`
	Calls  int            `json:"calls"`
	Status map[string]int `json:"status"`
}

var (
	reInsert = regexp.MustCompile(`(?i)\binsert\s+into\s+(?:public\.)?([a-z_][a-z0-9_]*)`)
	reUpdate = regexp.MustCompile(`(?i)\bupdate\s+(?:public\.)?([a-z_][a-z0-9_]*)\s+set\b`)
	reDelete = regexp.MustCompile(`(?i)\bdelete\s+from\s+(?:public\.)?([a-z_][a-z0-9_]*)`)
	reFrom   = regexp.MustCompile(`(?i)\bfrom\s+(?:only\s+)?(?:public\.)?([a-z_][a-z0-9_]*)\b`)
	reJoin   = regexp.MustCompile(`(?i)\bjoin\s+(?:public\.)?([a-z_][a-z0-9_]*)\b`)
)

func (e *env) observeSQL(sql string) {
	if e.tableUse == nil {
		return
	}
	for _, rx := range []*regexp.Regexp{reInsert, reUpdate, reDelete, reFrom, reJoin} {
		for _, m := range rx.FindAllStringSubmatch(sql, -1) {
			if len(m) > 1 && m[1] != "" {
				e.tableUse[strings.ToLower(m[1])]++
			}
		}
	}
}

func (e *env) recordRoute(method, pattern string, status int) {
	if e.routeUse == nil || pattern == "" {
		return
	}
	key := pattern
	if !strings.HasPrefix(key, method+" ") {
		// ServeMux patterns may be method-less; keep the real method.
		key = method + " " + strings.TrimPrefix(pattern, method+" ")
	}
	ru := e.routeUse[key]
	if ru == nil {
		ru = &routeUse{Route: key, Status: map[string]int{}}
		e.routeUse[key] = ru
	}
	ru.Calls++
	ru.Status[statusKey(status)]++
}

func statusKey(code int) string {
	switch {
	case code >= 200 && code < 300:
		return "2xx"
	case code >= 300 && code < 400:
		return "3xx"
	case code >= 400 && code < 500:
		return "4xx"
	case code >= 500:
		return "5xx"
	default:
		return "other"
	}
}

// writeUseEvidence writes the route and table use reports. When the audit did
// not pass, the reports are written as not passing and empty, so the gate can
// never count them.
func (e *env) writeUseEvidence(auditPassed bool) {
	now := time.Now().UTC().Format(time.RFC3339)
	routes := make([]routeUse, 0, len(e.routeUse))
	tables := make([]string, 0, len(e.tableUse))
	if auditPassed {
		for _, ru := range e.routeUse {
			routes = append(routes, *ru)
		}
		sort.Slice(routes, func(i, j int) bool { return routes[i].Route < routes[j].Route })
		for t := range e.tableUse {
			tables = append(tables, t)
		}
		sort.Strings(tables)
	}
	writeJSONFile("../../artifacts/route-use-evidence.json", map[string]any{
		"generatedAt": now, "test": "launchaudit", "auditPassed": auditPassed, "routes": routes,
	})
	writeJSONFile("../../artifacts/table-use-evidence.json", map[string]any{
		"generatedAt": now, "test": "launchaudit", "auditPassed": auditPassed, "tables": tables,
	})
}

func writeJSONFile(path string, v any) {
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	_ = os.WriteFile(path, b, 0o644)
}
