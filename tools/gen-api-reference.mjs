// Generates docs/engineering/API-REFERENCE.md from the generated route list
// in apps/api/internal/httpapi/openapi_routes.go. Run after gen-openapi-routes.
import { readFileSync, writeFileSync } from "node:fs";

const src = readFileSync("apps/api/internal/httpapi/openapi_routes.go", "utf8");
const routes = [...src.matchAll(/"((?:GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS) [^"]+)"/g)]
  .map((m) => m[1])
  .sort();

const groupOf = (route) => {
  const method = route.split(" ")[0];
  const path = route.split(" ")[1];
  const parts = path.split("/").filter(Boolean);
  if (path.startsWith("/scim/")) return "SCIM 2.0";
  if (path.startsWith("/internal/")) return "Internal worker";
  if (parts[0] === "openapi.json" || parts[0] === "healthz" || parts[0] === "readyz" || parts[0] === "metrics") return "System";
  if (parts[0] === "v1") {
    if (parts[1] === "auth" || parts[1] === "oauth" || parts[1] === "sso" || parts[1] === "signup") return "Auth and SSO";
    if (parts[1] === "connectors" || parts[1] === "mcp" || parts[1] === "billing") return "Connectors, billing and MCP";
    if (parts[1] === "reports" || parts[1] === "exports") return "Reports and exports";
    if (parts[1] === "payroll" || parts[1] === "pay-runs") return "Payroll";
    if (parts[1] === "employees" || parts[1] === "leave-requests" || parts[1] === "time-entries" || parts[1] === "clock") return "People and time";
    if (parts[1] === "invoices" || parts[1] === "bills" || parts[1] === "payments" || parts[1] === "journals" || parts[1] === "accounts" || parts[1] === "vat-filings") return "Accounting";
    return `API /v1/${parts[1] ?? ""}`;
  }
  return `${method} other`;
};

const groups = new Map();
for (const r of routes) {
  const g = groupOf(r);
  if (!groups.has(g)) groups.set(g, []);
  groups.get(g).push(r);
}

const lines = [];
lines.push("# Xeem API reference");
lines.push("");
lines.push(`Generated from the Go router (${routes.length} routes). Do not edit by hand: run`);
lines.push("`node tools/gen-api-reference.mjs` after `node tools/gen-openapi-routes.mjs`.");
lines.push("");
lines.push("The live OpenAPI document is at `GET /openapi.json`. Auth, scopes, errors and the");
lines.push("typed TypeScript client are described in `docs/engineering/API-CLIENT.md`.");
lines.push("All routes under `/v1` need a session cookie or `Authorization: Bearer xeem_sk_...`");
lines.push("unless the group says Public. Agent API keys cannot post, approve or pay money.");
lines.push("");
lines.push("## Route index");
lines.push("");
for (const g of [...groups.keys()].sort()) {
  lines.push(`- [${g}](#${g.toLowerCase().replace(/[^a-z0-9]+/g, "-")}) (${groups.get(g).length})`);
}
for (const g of [...groups.keys()].sort()) {
  lines.push("");
  lines.push(`## ${g}`);
  lines.push("");
  lines.push("| Method | Path |");
  lines.push("| --- | --- |");
  for (const r of groups.get(g)) {
    const [method, path] = r.split(" ");
    lines.push(`| ${method} | \`${path}\` |`);
  }
}
writeFileSync("docs/engineering/API-REFERENCE.md", lines.join("\n") + "\n");
console.log(`wrote docs/engineering/API-REFERENCE.md (${routes.length} routes)`);
