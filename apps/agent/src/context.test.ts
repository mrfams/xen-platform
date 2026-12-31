import { test } from "node:test";
import assert from "node:assert/strict";
import { getCtx, runWithCtx } from "./context.js";

test("getCtx throws outside a context", () => {
  assert.throws(() => getCtx(), /No request context/);
});

test("runWithCtx provides context to getCtx", async () => {
  const ctx = {
    token: "t",
    tenantId: "ten",
    userId: "u",
    role: "owner",
    chatId: "c",
    mode: "ask" as const,
    plan: false,
    userText: "hi",
  };
  await runWithCtx(ctx, async () => {
    assert.equal(getCtx().tenantId, "ten");
    assert.equal(getCtx().userText, "hi");
  });
});
