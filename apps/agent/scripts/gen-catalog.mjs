import { readFileSync, writeFileSync, readdirSync } from "node:fs";

const root = new URL("../../api/internal/httpapi/", import.meta.url);
const files = readdirSync(root)
  .filter((f) => f.endsWith(".go"))
  .sort();
const raw = new Set();
for (const f of files) {
  const text = readFileSync(new URL(f, root), "utf8");
  for (const m of text.matchAll(/"((?:GET|POST|PUT|PATCH|DELETE) \/v1\/[^"]+)"/g)) raw.add(m[1]);
}
const routes = [...raw].sort();

const EXCLUDE_PREFIXES = [
  "/v1/auth/",
  "/v1/health",
  "/v1/me",
  "/v1/agents",
  "/v1/ownership/",
  "/v1/organizations",
  "/v1/invite/",
  "/v1/invitations",
];
const GENERIC = new Set([
  "GET /v1/capabilities",
  "GET /v1/tenants",
  "GET /v1/meta/objects",
  "POST /v1/meta/fields",
  "GET /v1/module-permissions",
  "POST /v1/module-permissions",
  "GET /v1/rules",
  "POST /v1/rules",
  "POST /v1/rules/test",
  "POST /v1/rules/{id}/approve",
  "GET /v1/webhooks",
  "POST /v1/webhooks",
  "GET /v1/webhooks/deliveries",
  "POST /v1/webhooks/{event}/test",
  "GET /v1/ops/alerts",
  "POST /v1/ops/alerts/{id}/ack",
  "GET /v1/ops/backups",
  "POST /v1/ops/backups",
  "POST /v1/packs/gm/install",
  "POST /v1/packs/uk/install",
  "POST /v1/packs/us/install",
  "POST /v1/packs/ke/install",
  "POST /v1/packs/tz/install",
  "POST /v1/packs/ng/install",
  "GET /v1/documents",
  "GET /v1/attachments",
  "POST /v1/attachments",
  "POST /v1/imports/csv",
  "GET /v1/imports/{batchID}/errors",
  "GET /v1/saved-reports",
  "POST /v1/saved-reports",
]);

const MODULES = [
  {
    id: "finance",
    name: "Finance",
    blurb:
      "Money in and out: invoices, bills, payments, bank, ledger, reports, tax codes, assets, budgets and periods.",
    match: new RegExp(
      "^(accounts|journals|invoices|bills|credit-notes|payments|parties|bank-reconciliations|bank-change-requests|bank-imports|bank-import-rules|periods|reports|tax-codes|tax/|budgets|fixed-assets|assets/|fx-|fx/|opening-balances|recurring-journals|recurring-invoices|fiscal-calendars|intercompany-loans|equity-events|payment-runs|dunning-levels|cost-centers|ap-policies|exports/trial-balance)",
    ),
  },
  {
    id: "payroll",
    name: "Payroll",
    blurb:
      "Pay runs, pay cycles, payslips, loans, garnishments, adjustments and statutory payroll exports.",
    match: new RegExp(
      "^(pay-runs|pay-cycles|payroll/|payslips|pay-adjustments|pay-components|pay-groups|employee-loans|garnishments|pension-)",
    ),
  },
  {
    id: "people",
    name: "People",
    blurb:
      "Employees, terms, org structure, leave, time, clock, hiring, performance, benefits and documents about people.",
    match: new RegExp(
      "^(employees|candidates|jobs|departments|positions|org/|org-chart|leave-|holidays|clock|time-entries|shifts|shift-|attendance-rules|onboarding-steps|performance-|reviews|goals|surveys|benefit-|flex-|policies|profile-changes|raise-proposals|salary-bands|headcount-plans|courses|course-|documents/|compliance|statutory-leave-kinds|workflows|workflow-templates|exports/employees|contracts|employments|offboarding|timesheets|time-rules|offers|scorecards|references|performance-criteria|employee-skills|course-requirements|training|hr-country-rules|hr-custom-record|hr-monitors|agent/hr|reports/hr-intelligence|talent-pools|talent-pool-members|employee-referrals|recognitions|engagement-surveys)",
    ),
  },
  {
    id: "stock",
    name: "Stock and buying",
    blurb:
      "Stock items and moves, purchase orders, goods receipts, expenses and bills to suppliers.",
    match: new RegExp("^(inventory/|purchase-orders|goods-receipts|expenses|projects)"),
  },
  {
    id: "setup",
    name: "Company setup",
    blurb:
      "Organization profile, structure, legal entities, members, invitations, roles, bank accounts, API keys and module permissions.",
    match: new RegExp(
      "^(organization|org/|teams|locations|entities|members|memberships|bank-accounts|api-keys|capabilities|meta/|module-permissions|rules|webhooks|ops/|packs/|audit-report|saved-reports|imports/|attachments)",
    ),
  },
];

function riskOf(method) {
  if (method === "GET" || method === "HEAD") return "read";
  if (method === "DELETE") return "destructive";
  return "change";
}
function humanize(s) {
  return s
    .replace(/([a-z])([A-Z])/g, "$1 $2")
    .replace(/[-_]+/g, " ")
    .trim()
    .toLowerCase();
}
function wordsOf(path) {
  const clean = path
    .replace(/\{[^}]+\}/g, " ")
    .replace(/\.csv$/g, " csv")
    .replace(/\//g, " ");
  return humanize(clean).split(/\s+/).filter(Boolean);
}
function titleCase(s) {
  return s
    .split(" ")
    .map((w) => (w ? w[0].toUpperCase() + w.slice(1) : w))
    .join(" ");
}

const extras = [
  { method: "GET", path: "/v1/employees", summary: "List employees (search with ?q=)" },
  {
    method: "GET",
    path: "/v1/reports/trial-balance",
    summary: "Trial balance report (?as_of=, ?q= for dimensions)",
  },
  { method: "GET", path: "/v1/reports/pl", summary: "Profit and loss report" },
  { method: "GET", path: "/v1/reports/balance-sheet", summary: "Balance sheet report" },
  { method: "GET", path: "/v1/accounts", summary: "Chart of accounts" },
  { method: "GET", path: "/v1/periods", summary: "Accounting periods" },
  { method: "GET", path: "/v1/pay-runs", summary: "Pay runs" },
  {
    method: "GET",
    path: "/v1/terms",
    summary: "Employee terms (pay, bank, role are in employee records; see employees)",
  },
];

const kept = [];
const skipped = [];
for (const line of routes) {
  const [method, path] = line.split(" ");
  if (
    EXCLUDE_PREFIXES.some(
      (p) => path === p || path.startsWith(p.endsWith("/") ? p : p + "/") || path === "/v1/me",
    )
  ) {
    skipped.push({ line, why: "auth/me/internal" });
    continue;
  }
  if (path === "/v1/employees/terms") {
    /* kept below via module match */
  }
  if (GENERIC.has(line)) {
    skipped.push({ line, why: "setup/admin (generic)" });
    continue;
  }
  const seg = path.replace(/^\/v1\//, "");
  const mod = MODULES.find((m) => m.match.test(seg));
  if (!mod) {
    skipped.push({ line, why: "no module matched" });
    continue;
  }
  const words = wordsOf(path);
  const params = [...path.matchAll(/\{(\w+)\}/g)].map((m) => m[1]);
  const nameWords = words.filter((w) => w !== "v1");
  const id = nameWords.join("_");
  const action = {
    id,
    name: titleCase(nameWords.join(" ")) + (path.includes("{") ? " (one record)" : ""),
    summary: `${method} ${path} — ${mod.name.toLowerCase()} ${riskOf(method)}. Params in path: ${params.length ? params.join(", ") : "none"}. Send JSON body for POST/PATCH; query string for GET filters.`,
    description: `Use for ${mod.name.toLowerCase()} work: ${words.slice(1).join(" ") || seg}. ${riskOf(method) === "read" ? "Read only; safe to run freely." : `This ${riskOf(method) === "destructive" ? "deletes or undoes something" : "changes company data"}; the server checks your rights.`}`,
    method,
    path,
    module: mod.id,
    moduleName: mod.name,
    risk: riskOf(method),
    params,
  };
  kept.push(action);
}

// Dedupe by method+path (same path diff method allowed)
const seen = new Set();
const uniq = [];
for (const a of kept) {
  const k = a.method + " " + a.path;
  if (seen.has(k)) continue;
  seen.add(k);
  uniq.push(a);
}

// Make every id unique. List vs one record vs write must not share an id,
// or call_action would run the wrong endpoint. Suffix by kind:
// GET collection -> _list, GET with a path param -> _one, POST -> _create,
// PATCH/PUT -> _update, DELETE -> _delete; a trailing verb segment stays.
function uniqueId(a) {
  const hasParam = a.params && a.params.length > 0;
  const segWords = a.path
    .replace(/^\/v1\//, "")
    .replace(/\{[^}]+\}/g, "")
    .replace(/\.csv$/, "")
    .split("/")
    .filter(Boolean);
  const last = (segWords[segWords.length - 1] || "").toLowerCase();
  const verbWords = new Set([
    "approve",
    "post",
    "pay",
    "void",
    "cancel",
    "close",
    "open",
    "reopen",
    "run",
    "submit",
    "reject",
    "publish",
    "install",
    "test",
    "import",
    "export",
    "ack",
    "sync",
    "match",
    "unmatch",
    "reconcile",
    "lock",
    "unlock",
    "finalize",
    "finalise",
    "process",
    "generate",
    "send",
    "remind",
    "escalate",
    "assign",
    "complete",
    "start",
    "stop",
    "activate",
    "deactivate",
    "enable",
    "disable",
    "retry",
    "rerun",
    "calculate",
    "compute",
    "build",
    "create",
    "update",
    "delete",
  ]);
  if (a.method === "GET" && !hasParam) return `${a.id}_list`;
  if (a.method === "GET" && hasParam) return `${a.id}_one`;
  if (a.method === "DELETE") return `${a.id}_delete`;
  if (a.method === "PATCH" || a.method === "PUT") return `${a.id}_update`;
  // POST: if the last path word is a verb, the base id already says it.
  if (verbWords.has(last)) return `${a.id}`;
  if (hasParam) {
    // POST to a specific record, e.g. /v1/bills/{id}/pay -> bills_pay (verb in path).
    const lastTwo = segWords.slice(-2).join(" ").toLowerCase();
    if ([...verbWords].some((v) => lastTwo.includes(v))) return `${a.id}`;
  }
  return `${a.id}_create`;
}
for (const a of uniq) a.id = uniqueId(a);
// Final safety: if any id still collides, append a counter.
const used = new Map();
for (const a of uniq) {
  if (used.has(a.id)) {
    const n = (used.get(a.id) || 1) + 1;
    used.set(a.id, n);
    a.id = `${a.id}_${n}`;
  } else used.set(a.id, 1);
}

// Attach extras (GET list helpers already covered; keep only if missing)
for (const e of extras) {
  if (uniq.some((a) => a.method === e.method && a.path === e.path)) continue;
  const seg = e.path.replace(/^\/v1\//, "");
  const mod = MODULES.find((m) => m.match.test(seg));
  if (!mod) continue;
  const words = wordsOf(e.path).filter((w) => w !== "v1");
  uniq.push({
    id: words.join("_"),
    name: titleCase(words.join(" ")),
    summary: `${e.method} ${e.path} — ${e.summary}`,
    description: `Helper for ${mod.name.toLowerCase()}: ${e.summary}. Read only.`,
    method: e.method,
    path: e.path,
    module: mod.id,
    moduleName: mod.name,
    risk: "read",
    params: [],
  });
}

const byModule = {};
for (const m of MODULES) byModule[m.id] = uniq.filter((a) => a.module === m.id);

const header = `// GENERATED by scripts/gen-catalog.mjs from the Go ERP routes. Do not edit by hand.
// Risk comes only from the HTTP method: GET = read, POST/PATCH = change, DELETE = destructive.
export type Risk = "read" | "change" | "destructive";
export type ErpAction = {
  id: string; name: string; summary: string; description: string;
  method: string; path: string; module: string; moduleName: string; risk: Risk; params: string[];
};
export type ErpModule = { id: string; name: string; blurb: string; actions: ErpAction[] };
`;

const body = MODULES.map((m) => {
  const acts = byModule[m.id];
  return `  {
    id: ${JSON.stringify(m.id)}, name: ${JSON.stringify(m.name)}, blurb: ${JSON.stringify(m.blurb)},
    actions: [\n${acts.map((a) => `      ${JSON.stringify(a)},`).join("\n")}\n    ],
  }`;
}).join(",\n");

const out = `${header}export const MODULES: ErpModule[] = [\n${body}\n];\n\nexport const ALL_ACTIONS: ErpAction[] = MODULES.flatMap((m) => m.actions);\nexport const ACTION_BY_ID = new Map(ALL_ACTIONS.map((a) => [a.id, a]));\n`;
writeFileSync(new URL("../src/catalog.ts", import.meta.url), out);
console.log("modules:", MODULES.map((m) => `${m.id}:${byModule[m.id].length}`).join(" "));
console.log("total actions:", uniq.length);
console.log("skipped:", skipped.length);
for (const s of skipped) console.log("  skip", s.line, "-", s.why);
