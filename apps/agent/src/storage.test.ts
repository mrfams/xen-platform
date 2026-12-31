import { test } from "node:test";
import assert from "node:assert/strict";

// R2 values must be set before the config module is loaded.
process.env.R2_ACCOUNT_ID = "test-account";
process.env.R2_ACCESS_KEY_ID = "test-key";
process.env.R2_SECRET_ACCESS_KEY = "test-secret";
process.env.R2_BUCKET = "test-bucket";
const { objectKey, keyBelongsTo, signedPutUrl, signedGetUrl } = await import("./storage.js");

test("objectKey is tenant-scoped and keyBelongsTo rejects other prefixes", () => {
  const key = objectKey("t1", "u1", "f1", "My Invoice!.pdf");
  assert.equal(key, "t1/u1/f1/My_Invoice_.pdf");
  assert.equal(keyBelongsTo(key, "t1", "u1", "f1"), true);
  assert.equal(keyBelongsTo(key, "t2", "u1", "f1"), false);
  assert.equal(keyBelongsTo(key, "t1", "u2", "f1"), false);
  assert.equal(keyBelongsTo("t1/u1/f1/../x", "t1", "u1", "f1"), false);
  assert.equal(keyBelongsTo("t1/u1/f1/", "t1", "u1", "f1"), false);
});

test("signedPutUrl gives a short-lived PUT URL with a signature", async () => {
  const out = await signedPutUrl("t1", "u1", "f1", "invoice.pdf", "application/pdf", 300);
  assert.ok(out);
  const u = new URL(out!.url);
  assert.equal(u.searchParams.get("X-Amz-Expires"), "300");
  assert.ok(u.searchParams.get("X-Amz-Signature"));
  assert.ok(out!.key.startsWith("t1/u1/f1/"));
  // Expiry is clamped to at most 15 minutes.
  const long = await signedPutUrl("t1", "u1", "f1", "a.txt", "text/plain", 99999);
  assert.equal(new URL(long!.url).searchParams.get("X-Amz-Expires"), "900");
});

test("signedGetUrl signs R2 rows only", async () => {
  const url = await signedGetUrl(
    { storage: "r2", storage_key: "t1/u1/f1/a.txt", name: "a.txt" },
    120,
  );
  assert.ok(url && new URL(url).searchParams.get("X-Amz-Expires") === "120");
  const local = await signedGetUrl({ storage: "local", storage_key: "f1", name: "a.txt" });
  assert.equal(local, null);
});
