import { NextResponse } from "next/server";

// Error intake endpoint. Forwards browser errors to Sentry when
// SENTRY_DSN_WEB is configured (DSN like https://key@host/project).
// Always answers 204 so the page never sees a failure from reporting.

const hits = new Map<string, { n: number; ts: number }>();

function limited(ip: string): boolean {
  const now = Date.now();
  const cur = hits.get(ip);
  if (!cur || now - cur.ts > 60_000) {
    hits.set(ip, { n: 1, ts: now });
    return false;
  }
  cur.n += 1;
  return cur.n > 20;
}

function parseDsn(dsn: string): { key: string; host: string; project: string } | null {
  try {
    const u = new URL(dsn);
    const project = u.pathname.replace(/^\//, "");
    if (!u.username || !u.host || !project) return null;
    return { key: u.username, host: u.host, project };
  } catch {
    return null;
  }
}

export async function POST(req: Request) {
  try {
    const ip = req.headers.get("x-forwarded-for")?.split(",")[0]?.trim() ?? "local";
    if (limited(ip)) return new NextResponse(null, { status: 204 });

    const body = await req.json().catch(() => null);
    const message = String(body?.message ?? "").slice(0, 500);
    const stack = String(body?.stack ?? "").slice(0, 4000);
    const path = String(body?.path ?? "").slice(0, 300);
    const dsn = process.env.SENTRY_DSN_WEB ?? "";
    const parsed = dsn ? parseDsn(dsn) : null;
    if (!message || !parsed) return new NextResponse(null, { status: 204 });

    const eventId = crypto.randomUUID().replace(/-/g, "");
    const event = {
      event_id: eventId,
      timestamp: new Date().toISOString(),
      platform: "javascript",
      level: "error",
      environment: process.env.NODE_ENV ?? "production",
      release: process.env.SENTRY_RELEASE ?? "xeem-web@dev",
      tags: { path },
      exception: { values: [{ type: "Error", value: message }] },
      extra: { stack },
    };
    const envelope =
      JSON.stringify({ event_id: eventId, dsn }) +
      "\n" +
      JSON.stringify({ type: "event" }) +
      "\n" +
      JSON.stringify(event) +
      "\n";
    await fetch(`https://${parsed.host}/api/${parsed.project}/envelope/`, {
      method: "POST",
      headers: {
        "Content-Type": "application/x-sentry-envelope",
        "X-Sentry-Auth": `Sentry sentry_version=7, sentry_client=xeem-web/1.0, sentry_key=${parsed.key}`,
      },
      body: envelope,
      signal: AbortSignal.timeout(3000),
    }).catch(() => {});
  } catch {
    /* ignore */
  }
  return new NextResponse(null, { status: 204 });
}
