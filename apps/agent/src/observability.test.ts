import { test } from "node:test";
import assert from "node:assert/strict";
import { parseTraceparent, makeTraceparent, langfuseReady } from "./observability.js";

test("parseTraceparent reads valid header and rejects bad ones", () => {
  assert.equal(
    parseTraceparent("00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"),
    "4bf92f3577b34da6a3ce929d0e0e4736",
  );
  assert.equal(parseTraceparent(""), undefined);
  assert.equal(parseTraceparent("00-abc-def-01"), undefined);
  assert.equal(
    parseTraceparent("00-00000000000000000000000000000000-00f067aa0ba902b7-01"),
    undefined,
  );
  assert.equal(parseTraceparent(undefined), undefined);
});

test("makeTraceparent continues a trace id or starts a new one", () => {
  const tp = makeTraceparent("4bf92f3577b34da6a3ce929d0e0e4736");
  assert.match(tp, /^00-4bf92f3577b34da6a3ce929d0e0e4736-[0-9a-f]{16}-01$/);
  const fresh = makeTraceparent();
  assert.match(fresh, /^00-[0-9a-f]{32}-[0-9a-f]{16}-01$/);
  assert.notEqual(fresh, makeTraceparent());
});

test("langfuseReady is false without keys", () => {
  const pk = process.env.LANGFUSE_PUBLIC_KEY;
  const sk = process.env.LANGFUSE_SECRET_KEY;
  delete process.env.LANGFUSE_PUBLIC_KEY;
  delete process.env.LANGFUSE_SECRET_KEY;
  assert.equal(langfuseReady(), false);
  if (pk !== undefined) process.env.LANGFUSE_PUBLIC_KEY = pk;
  if (sk !== undefined) process.env.LANGFUSE_SECRET_KEY = sk;
});

test("traceAgentRun sends token usage, cost and judge events to Langfuse", async () => {
  const pk = process.env.LANGFUSE_PUBLIC_KEY;
  const sk = process.env.LANGFUSE_SECRET_KEY;
  const host = process.env.LANGFUSE_HOST;
  process.env.LANGFUSE_PUBLIC_KEY = "pk-test";
  process.env.LANGFUSE_SECRET_KEY = "sk-test";
  process.env.LANGFUSE_HOST = "https://langfuse.invalid";
  const origFetch = globalThis.fetch;
  let batch: any[] = [];
  globalThis.fetch = (async (_url: any, init: any) => {
    batch = JSON.parse(String(init?.body ?? "{}")).batch ?? [];
    return new Response("{}", { status: 200 });
  }) as any;
  try {
    const { traceAgentRun, recordJudgeEvent } = await import("./observability.js");
    await traceAgentRun({
      name: "agent.chat",
      usage: { inputTokens: 1200, outputTokens: 300 },
      costUsd: 0.012,
      metadata: { tenant_id: "t1" },
      judge: { verdict: "allow", cached: false, durationMs: 42, model: "judge-1" },
    });
    const gen = batch.find((e) => e.type === "generation-create");
    assert.ok(gen, "generation event missing");
    assert.equal(gen.body.usage.total, 1500);
    assert.equal(gen.body.usage.unit, "TOKENS");
    assert.equal(gen.body.metadata.cost_usd, 0.012);
    const judgeSpan = batch.find((e) => e.type === "span-create" && e.body.name === "safety.judge");
    assert.ok(judgeSpan, "judge span missing");
    assert.equal(judgeSpan.body.metadata.verdict, "allow");
    batch = [];
    await recordJudgeEvent({
      verdict: "ask",
      cached: false,
      durationMs: 9,
      model: "j",
      tenantId: "t1",
    });
    assert.ok(batch.some((e) => e.type === "span-create" && e.body.metadata.verdict === "ask"));
  } finally {
    globalThis.fetch = origFetch;
    if (pk !== undefined) process.env.LANGFUSE_PUBLIC_KEY = pk;
    else delete process.env.LANGFUSE_PUBLIC_KEY;
    if (sk !== undefined) process.env.LANGFUSE_SECRET_KEY = sk;
    else delete process.env.LANGFUSE_SECRET_KEY;
    if (host !== undefined) process.env.LANGFUSE_HOST = host;
    else delete process.env.LANGFUSE_HOST;
  }
});
