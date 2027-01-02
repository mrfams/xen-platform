import { config } from "./config.js";
import { getOnboarding, upsertOnboarding } from "./db.js";
import { getCtx } from "./context.js";
import { makeTraceparent } from "./observability.js";

export type OrgFacts = {
  legal_name?: string;
  entity_type?: string;
  country?: string;
  country_name?: string;
  currency?: string;
  address?: string;
  industry?: string;
  size_range?: string;
  paid_before?: string;
  books_fresh?: string;
  start_date?: string;
  tax_id?: string;
  year_end_month?: string;
  who?: string;
  pay_frequency?: string;
  first_task?: string;
  needs?: string;
  needs_note?: string;
  who_note?: string;
  pay_note?: string;
};

// Which parts of Xeem a company asked for. No answer yet means all three,
// so the start still works for people who skip the question.
export function partsOf(a: OrgFacts): { pay: boolean; books: boolean; people: boolean } {
  const list = String(a.needs ?? "")
    .split(",")
    .map((x) => x.trim())
    .filter(Boolean);
  const has = (k: string) => list.length === 0 || list.includes(k);
  return { pay: has("payroll"), books: has("accounting"), people: has("hr") };
}

export type OnboardingData = {
  status: "not_started" | "in_progress" | "done_for_now";
  answers: OrgFacts;
  steps: { id: string; title: string; detail: string; state: "pending" | "done" | "skipped" }[];
  later: { id: string; title: string; detail: string; href: string }[];
  updated_at?: string;
};

const PACK_BY_COUNTRY: Record<string, string> = {
  US: "/v1/packs/us/install",
  GB: "/v1/packs/uk/install",
  UK: "/v1/packs/uk/install",
  GM: "/v1/packs/gm/install",
};

const DEFAULT_LATER: OnboardingData["later"] = [
  {
    id: "later-tax-rules",
    title: "Add your tax rules",
    detail: "Tax rules can come later. Xeem will show what is missing before you run pay.",
    href: "/settings",
  },
];

const OPENING_BALANCES_LATER: OnboardingData["later"][number] = {
  id: "later-opening-balances",
  title: "Add opening balances (only if you already traded)",
  detail:
    "If your books already started, add the balances on your start date. New companies can skip this.",
  href: "/records",
};

export function emptyOnboarding(): OnboardingData {
  return { status: "not_started", answers: {}, steps: [], later: [] };
}

export async function readOnboarding(tenantId: string, _userId: string): Promise<OnboardingData> {
  const row = await getOnboarding(tenantId).catch(() => null);
  if (!row?.data) return emptyOnboarding();
  const d = typeof row.data === "string" ? JSON.parse(row.data) : row.data;
  return {
    status: d.status ?? "not_started",
    answers: d.answers ?? {},
    steps: Array.isArray(d.steps) ? d.steps : [],
    later: Array.isArray(d.later) ? d.later : [],
    updated_at: row.updated_at,
  };
}

export async function saveOnboarding(
  tenantId: string,
  userId: string,
  data: OnboardingData,
): Promise<OnboardingData> {
  const row = await upsertOnboarding(tenantId, userId, data);
  return { ...data, updated_at: row.updated_at };
}

function countryLabel(a: OrgFacts): string {
  if (a.country_name?.trim()) return a.country_name.trim();
  const c = (a.country ?? "").toUpperCase();
  return c === "US"
    ? "United States"
    : c === "GB" || c === "UK"
      ? "United Kingdom"
      : c === "GM"
        ? "Gambia"
        : c === "KE"
          ? "Kenya"
          : c || "your country";
}

function fiscalStartMonth(a: OrgFacts): number {
  const m = parseInt(String(a.year_end_month ?? ""), 10);
  if (!Number.isFinite(m) || m < 1 || m > 12) return 1;
  return (m % 12) + 1;
}

export function planSteps(answers: OrgFacts): OnboardingData["steps"] {
  const country = (answers.country ?? "").toUpperCase();
  const packPath = PACK_BY_COUNTRY[country];
  const name = answers.legal_name?.trim() || "your company";
  const steps: OnboardingData["steps"] = [];
  steps.push({
    id: "company",
    title: `Set up ${name} as your main company record`,
    detail: `${countryLabel(answers)}${answers.currency ? `, money in ${answers.currency.toUpperCase()}` : ""}. You can change names and details later.`,
    state: "pending",
  });
  if (packPath) {
    steps.push({
      id: "country-money",
      title: `Add the ready-made accounts and tax rules for ${countryLabel(answers)}`,
      detail:
        "Basic money accounts, pay items, and tax rules for your country. You can change them later.",
      state: "pending",
    });
  } else {
    steps.push({
      id: "country-money",
      title: `Start accounts and tax rules for ${countryLabel(answers)}`,
      detail:
        "Xeem has no ready-made set for this country yet. Basic accounts and tax rules stay on your Later list. Nothing is blocked.",
      state: "pending",
    });
  }
  const parts = partsOf(answers);
  const who = answers.who ?? "";
  const freq = answers.pay_frequency ?? "";
  const freqWord =
    freq === "weekly"
      ? "every week"
      : freq === "biweekly"
        ? "every two weeks"
        : freq === "semimonthly"
          ? "twice a month"
          : "once a month";
  if (!parts.pay && !parts.people) {
    steps.push({
      id: "pay",
      title: "No pay setup needed",
      detail:
        "You said you do not need payroll. Nothing is set for pay. You can turn it on later in chat.",
      state: "pending",
    });
  } else if (who === "contractors") {
    steps.push({
      id: "pay",
      title: "Set up contractor pay",
      detail:
        "Contractors are paid by invoice, not by a worker pay run. Xeem will note this and will not set a worker pay group. You can change this later.",
      state: "pending",
    });
  } else if (who) {
    steps.push({
      id: "pay",
      title: `Set how you pay: ${freqWord}`,
      detail:
        who === "team_contractors"
          ? "One main pay group. Contractors can be added later. You can change the rhythm later."
          : "This only records how often you pay people. You can change it later.",
      state: "pending",
    });
  } else {
    steps.push({
      id: "pay",
      title: "Set how you pay",
      detail: "Tell Xeem how often you pay in Step 2. Until then this waits. Nothing is set.",
      state: "pending",
    });
  }
  const fresh = answers.books_fresh === "yes";
  if (!parts.books) {
    steps.push({
      id: "books",
      title: "No books start needed",
      detail:
        "You said you do not need accounting. Nothing is set for books. You can turn it on later in chat.",
      state: "pending",
    });
  } else
    steps.push({
      id: "books",
      title: fresh ? "Start your books fresh" : "Set your book start",
      detail: fresh
        ? "New books. Xeem will not ask for opening balances. You can add them later if you need them."
        : answers.books_fresh === "no"
          ? "Opening balances go on your Later list. Xeem will not block you if this waits."
          : "Opening balances can wait. Xeem will not block you if this waits.",
      state: "pending",
    });
  return steps;
}

export function laterFromSkipped(data: OnboardingData): OnboardingData["later"] {
  const later = [...(data.later ?? [])];
  const have = new Set(later.map((l) => l.id));
  const skipped = (data.steps ?? []).filter((s) => s.state === "skipped");
  const hrefFor = (id: string) =>
    id === "books" ? "/records" : id === "country-money" ? "/settings" : "/onboarding";
  for (const s of skipped) {
    const id = `later-${s.id}`;
    if (have.has(id)) continue;
    later.push({
      id,
      title: s.title,
      detail: "You skipped this for now. Open Set up Xeem again when you are ready.",
      href: hrefFor(s.id),
    });
  }
  for (const item of DEFAULT_LATER) {
    if (!have.has(item.id) && !later.some((l) => l.id === item.id)) later.push(item);
  }
  // HR asked for means people and their terms come later, not in the start.
  if (partsOf(data.answers).people && !later.some((l) => l.id === "later-people")) {
    later.push({
      id: "later-people",
      title: "Add your people and their terms",
      detail:
        "Names, roles and pay terms. Add them on Access or ask Xeem in chat when you are ready.",
      href: "/access",
    });
  }
  // Opening balances only matter if the company traded before or books
  // do not start fresh. A fresh start never gets this item.
  const traded = data.answers?.paid_before === "yes" || data.answers?.books_fresh === "no";
  if (
    partsOf(data.answers).books &&
    traded &&
    !later.some((l) => l.id === OPENING_BALANCES_LATER.id)
  )
    later.push(OPENING_BALANCES_LATER);
  // A skipped pay step with no who answer means pay was never answered.
  // Keep the Later title honest instead of claiming a rhythm exists.
  if (data.answers?.books_fresh === "yes")
    return later.filter(
      (l) =>
        l.id !== OPENING_BALANCES_LATER.id &&
        l.id !== "later-bank-details" &&
        l.id !== "later-departments",
    );
  return later.filter((l) => l.id !== "later-bank-details" && l.id !== "later-departments");
}

let currentTraceId: string | undefined;
try {
  currentTraceId = getCtx().traceId;
} catch {
  /* no request context */
}

async function erpPost(
  path: string,
  token: string,
  body: unknown = {},
): Promise<{ ok: boolean; status: number; text: string }> {
  let traceId: string | undefined;
  try {
    traceId = getCtx().traceId;
  } catch {
    traceId = currentTraceId;
  }
  try {
    const res = await fetch(`${config.apiUrl}${path}`, {
      method: "POST",
      headers: {
        Authorization: `Bearer ${token}`,
        "Content-Type": "application/json",
        Accept: "application/json",
        Traceparent: makeTraceparent(traceId),
      },
      body: JSON.stringify(body),
      signal: AbortSignal.timeout(30000),
    });
    const text = await res.text();
    return { ok: res.ok, status: res.status, text: text.slice(0, 400) };
  } catch {
    return { ok: false, status: 502, text: "The company server could not be reached." };
  }
}

async function erpGet(
  path: string,
  token: string,
): Promise<{ ok: boolean; status: number; data: any }> {
  let traceId: string | undefined;
  try {
    traceId = getCtx().traceId;
  } catch {
    traceId = currentTraceId;
  }
  try {
    const res = await fetch(`${config.apiUrl}${path}`, {
      method: "GET",
      headers: {
        Authorization: `Bearer ${token}`,
        Accept: "application/json",
        Traceparent: makeTraceparent(traceId),
      },
      signal: AbortSignal.timeout(15000),
    });
    const text = await res.text();
    let data: any = null;
    try {
      data = JSON.parse(text);
    } catch {
      data = null;
    }
    return { ok: res.ok, status: res.status, data };
  } catch {
    return { ok: false, status: 502, data: null };
  }
}

export async function runApprovedStep(
  stepId: string,
  data: OnboardingData,
  token: string,
): Promise<{ ok: boolean; message: string }> {
  const a = data.answers;
  const country = (a.country ?? "").toUpperCase();
  if (stepId === "company") {
    const name = a.legal_name?.trim();
    if (!name)
      return {
        ok: false,
        message: "Add your company name first, then confirm this step. Nothing changed.",
      };
    const result = await erpPost("/v1/entities", token, {
      code: "MAIN",
      name,
      country,
      currency: (a.currency ?? "").toUpperCase(),
      fiscal_year_start_month: fiscalStartMonth(a),
    });
    return result.ok
      ? { ok: true, message: `${name} is now your main company record.` }
      : {
          ok: false,
          message:
            "The company record could not be saved. Nothing changed for this step. Try again.",
        };
  }
  if (stepId === "country-money") {
    const packPath = PACK_BY_COUNTRY[country];
    if (!packPath)
      return {
        ok: true,
        message:
          "No ready-made set was added for this country. Accounts and tax rules stay on your Later list.",
      };
    const result = await erpPost(packPath, token);
    return result.ok
      ? {
          ok: true,
          message: `Ready-made accounts and tax rules for ${countryLabel(a)} were added.`,
        }
      : {
          ok: false,
          message:
            "The ready-made accounts and tax rules could not be added. Nothing changed for this step.",
        };
  }
  if (stepId === "pay") {
    if (a.who === "contractors")
      return {
        ok: true,
        message:
          "Contractor pay noted. No worker pay group was set. Contractors are paid by invoice later.",
      };
    const freq = a.pay_frequency ?? "";
    if (a.who && !freq)
      return {
        ok: false,
        message:
          "Add how often you pay in Step 2 first, then finish. Nothing changed for this step.",
      };
    if (!a.who)
      return {
        ok: true,
        message: "No pay rhythm was set. Who you pay and how often wait on your Later list.",
      };
    // Retry-safe: if a former try already made the main pay group, keep it.
    const existing = await erpGet("/v1/pay-groups", token);
    if (existing.ok && Array.isArray(existing.data)) {
      const mine = existing.data.find(
        (g: any) => String(g?.code ?? "").toUpperCase() === "MAIN-PAY",
      );
      if (mine) {
        const had = String(mine.frequency ?? freq);
        return {
          ok: true,
          message: `Main pay already exists${had ? ` (${had})` : ""}. Nothing new was added.`,
        };
      }
    }
    const result = await erpPost("/v1/pay-groups", token, {
      code: "MAIN-PAY",
      label: "Main pay",
      currency: (a.currency ?? "").toUpperCase(),
      frequency: freq,
      worker_type: "employee",
    });
    if (result.status === 409) {
      return {
        ok: true,
        message: "Main pay already exists. Nothing new was added. You can change it later.",
      };
    }
    return result.ok
      ? { ok: true, message: `Pay is set to ${freq}. You can change it later.` }
      : {
          ok: false,
          message: "The pay setting could not be saved. Nothing changed for this step. Try again.",
        };
  }
  if (stepId === "books") {
    return {
      ok: true,
      message: "Book start noted. Opening balances can wait and stay on your Later list.",
    };
  }
  return { ok: false, message: "That step was not found. Nothing changed." };
}

export function draftSummary(data: OnboardingData): string {
  const a = data.answers;
  const lines = [
    `Company: ${a.legal_name?.trim() || "(name not given yet)"}`,
    `Type: ${a.entity_type || "(not given)"}`,
    `Country: ${countryLabel(a)}${a.currency ? ` (${a.currency.toUpperCase()})` : ""}`,
    `Who you pay: ${a.who || "(not given)"}`,
    `How often: ${a.pay_frequency || "(not given)"}`,
    `Books start fresh: ${a.books_fresh || "(not given)"}`,
    `Wants to start with: ${a.first_task || "(not chosen)"}`,
    `Needs: ${a.needs || "(all, or not asked)"}${a.needs_note ? ` — wrote: ${a.needs_note}` : ""}`,
    `Industry: ${a.industry || "(skipped)"}`,
    `People: ${a.size_range || "(skipped)"}`,
    `Paid people before: ${a.paid_before || "(skipped)"}`,
    `Money year ends: ${a.year_end_month ? `month ${a.year_end_month}` : "(skipped)"}`,
    "",
    "Draft plan (each part needs the user's yes before it runs):",
  ];
  for (const s of data.steps.length ? data.steps : planSteps(a))
    lines.push(`- ${s.title} — ${s.detail} [${s.state ?? "pending"}]`);
  if (data.later?.length) {
    lines.push("", "Later list:");
    for (const l of data.later) lines.push(`- ${l.title} — ${l.detail}`);
  }
  return lines.join("\n");
}
