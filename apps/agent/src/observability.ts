// Lightweight observability for the agent service. No SDKs: Sentry and
// Langfuse both accept plain HTTP JSON. With no keys set, calls are no-ops.

type Tags = Record<string, string | number | boolean | undefined>;

/** Read the 32-hex trace id from a W3C traceparent header. */
export function parseTraceparent(header: string | undefined): string | undefined {
  if (!header) return undefined;
  const m = /^00-([0-9a-f]{32})-([0-9a-f]{16})-[0-9a-f]{2}$/i.exec(header.trim());
  if (!m || m[1] === "00000000000000000000000000000000") return undefined;
  return m[1].toLowerCase();
}

const hex = (n: number) =>
  Array.from({ length: n }, () => Math.floor(Math.random() * 16).toString(16)).join("");

/** Build a traceparent that continues traceId (or starts a new trace). */
export function makeTraceparent(traceId?: string): string {
  const tid = traceId && /^[0-9a-f]{32}$/i.test(traceId) ? traceId.toLowerCase() : hex(32);
  return `00-${tid}-${hex(16)}-01`;
}

function parseSentryDsn(dsn: string): { key: string; host: string; project: string } | null {
  try {
    const u = new URL(dsn);
    const project = u.pathname.replace(/^\//, "");
    if (!u.username || !u.host || !project) return null;
    return { key: u.username, host: u.host, project };
  } catch {
    return null;
  }
}

/** Send one error event to Sentry. Scrubs obvious secrets from the message. */
export async function reportError(err: unknown, tags: Tags = {}): Promise<void> {
  const dsn = process.env.SENTRY_DSN_AGENT ?? "";
  if (!dsn) return;
  const parsed = parseSentryDsn(dsn);
  if (!parsed) return;
  let msg = err instanceof Error ? `${err.name}: ${err.message}` : String(err ?? "unknown error");
  msg = msg.replace(/((?:xeem|flow)_sk_|Bearer\s+)[A-Za-z0-9._-]+/g, "$1[redacted]").slice(0, 500);
  const eventId = crypto.randomUUID().replace(/-/g, "");
  const event = {
    event_id: eventId,
    timestamp: new Date().toISOString(),
    platform: "node",
    level: "error",
    environment: process.env.ENV ?? "development",
    release: process.env.SENTRY_RELEASE ?? "xeem-agent@dev",
    tags,
    exception: { values: [{ type: err instanceof Error ? err.name : "Error", value: msg }] },
  };
  const envelope =
    JSON.stringify({ event_id: eventId, dsn }) +
    "\n" +
    JSON.stringify({ type: "event" }) +
    "\n" +
    JSON.stringify(event) +
    "\n";
  try {
    await fetch(`https://${parsed.host}/api/${parsed.project}/envelope/`, {
      method: "POST",
      headers: {
        "Content-Type": "application/x-sentry-envelope",
        "X-Sentry-Auth": `Sentry sentry_version=7, sentry_client=xeem-agent/1.0, sentry_key=${parsed.key}`,
      },
      body: envelope,
      signal: AbortSignal.timeout(3000),
    });
  } catch {
    /* never let telemetry break a request */
  }
}

// ---------- Langfuse (LLM traces: prompt, output, model, tools, latency) ----------

function langfuseAuth(): { host: string; auth: string } | null {
  const pk = process.env.LANGFUSE_PUBLIC_KEY ?? "";
  const sk = process.env.LANGFUSE_SECRET_KEY ?? "";
  if (!pk || !sk) return null;
  const host = (process.env.LANGFUSE_HOST ?? "https://cloud.langfuse.com").replace(/\/$/, "");
  return { host, auth: "Basic " + Buffer.from(`${pk}:${sk}`).toString("base64") };
}

export function langfuseReady(): boolean {
  return langfuseAuth() !== null;
}

type TraceInput = {
  name: string;
  usage?: { inputTokens?: number; outputTokens?: number };
  costUsd?: number;
  judge?: { verdict: string; cached: boolean; durationMs: number; model: string };
  userId?: string;
  sessionId?: string;
  input?: unknown;
  output?: unknown;
  metadata?: Record<string, unknown>;
  tags?: string[];
  startTime?: Date;
  endTime?: Date;
  level?: "DEFAULT" | "WARNING" | "ERROR";
  statusMessage?: string;
};

/** Send one trace (one agent run) to Langfuse. Fire-and-forget. */
export async function traceAgentRun(t: TraceInput): Promise<void> {
  const cfg = langfuseAuth();
  if (!cfg) return;
  const now = new Date().toISOString();
  const id = crypto.randomUUID();
  // One trace-create event plus one span covering the whole run.
  const events = [
    {
      id: crypto.randomUUID(),
      type: "trace-create",
      timestamp: now,
      body: {
        id,
        name: t.name,
        userId: t.userId,
        sessionId: t.sessionId,
        input: t.input,
        output: t.output,
        metadata: t.metadata ?? {},
        tags: t.tags ?? [],
        release: process.env.SENTRY_RELEASE ?? undefined,
      },
    },
    {
      id: crypto.randomUUID(),
      type: "span-create",
      timestamp: now,
      body: {
        id: crypto.randomUUID(),
        traceId: id,
        name: "agent.run",
        startTime: (t.startTime ?? new Date()).toISOString(),
        endTime: (t.endTime ?? new Date()).toISOString(),
        level: t.level ?? "DEFAULT",
        statusMessage: t.statusMessage,
        input: t.input,
        output: t.output,
        metadata: { model: process.env.XEEM_MODEL ?? "", ...(t.metadata ?? {}) },
      },
    },
  ];
  const startIso = (t.startTime ?? new Date()).toISOString();
  const endIso = (t.endTime ?? new Date()).toISOString();
  const inTok = t.usage?.inputTokens ?? 0;
  const outTok = t.usage?.outputTokens ?? 0;
  if (t.usage || t.costUsd !== undefined) {
    events.push({
      id: crypto.randomUUID(),
      type: "generation-create",
      timestamp: now,
      body: {
        id: crypto.randomUUID(),
        traceId: id,
        name: "llm.completion",
        model: process.env.XEEM_MODEL ?? "",
        startTime: startIso,
        endTime: endIso,
        usage: { input: inTok, output: outTok, total: inTok + outTok, unit: "TOKENS" },
        metadata: {
          cost_usd: t.costUsd ?? null,
          tenant_id: t.metadata?.tenant_id ?? null,
        },
      },
    } as any);
  }
  if (t.judge) {
    events.push({
      id: crypto.randomUUID(),
      type: "span-create",
      timestamp: now,
      body: {
        id: crypto.randomUUID(),
        traceId: id,
        name: "safety.judge",
        startTime: startIso,
        endTime: endIso,
        metadata: {
          verdict: t.judge.verdict,
          cached: t.judge.cached,
          duration_ms: t.judge.durationMs,
          model: t.judge.model,
        },
      },
    } as any);
  }
  try {
    await fetch(`${cfg.host}/api/public/ingestion`, {
      method: "POST",
      headers: { "Content-Type": "application/json", Authorization: cfg.auth },
      body: JSON.stringify({ batch: events }),
      signal: AbortSignal.timeout(3000),
    });
  } catch {
    /* never let telemetry break a request */
  }
}

/** Send one safety-judge decision to Langfuse (fire-and-forget). */
export async function recordJudgeEvent(j: {
  verdict: string;
  cached: boolean;
  durationMs: number;
  model: string;
  tenantId?: string;
}): Promise<void> {
  const cfg = langfuseAuth();
  if (!cfg) return;
  const now = new Date().toISOString();
  const traceId = crypto.randomUUID();
  const batch = [
    {
      id: crypto.randomUUID(),
      type: "trace-create",
      timestamp: now,
      body: { id: traceId, name: "safety.judge", metadata: { tenant_id: j.tenantId ?? null } },
    },
    {
      id: crypto.randomUUID(),
      type: "span-create",
      timestamp: now,
      body: {
        id: crypto.randomUUID(),
        traceId,
        name: "safety.judge",
        startTime: now,
        endTime: now,
        metadata: {
          verdict: j.verdict,
          cached: j.cached,
          duration_ms: j.durationMs,
          model: j.model,
        },
      },
    },
  ];
  try {
    await fetch(`${cfg.host}/api/public/ingestion`, {
      method: "POST",
      headers: { "Content-Type": "application/json", Authorization: cfg.auth },
      body: JSON.stringify({ batch }),
      signal: AbortSignal.timeout(3000),
    });
  } catch {
    /* never let telemetry break a request */
  }
}
