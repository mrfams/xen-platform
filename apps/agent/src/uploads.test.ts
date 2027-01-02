import { test } from "node:test";
import assert from "node:assert/strict";
import {
  validateUpload,
  validateFileMeta,
  scanWithHook,
  assertStorageReadyForEnv,
  uploadErrorMessage,
  MAX_UPLOAD_BYTES,
} from "./uploads.js";
import { createServer } from "node:http";

test("accepts safe business files", () => {
  assert.deepEqual(
    validateUpload({
      name: "invoice.pdf",
      mime: "application/pdf",
      buffer: Buffer.from("%PDF-1.4 test"),
    }),
    { ok: true },
  );
  assert.deepEqual(
    validateUpload({
      name: "people.csv",
      mime: "text/csv",
      buffer: Buffer.from("name,pay\nAda,100"),
    }),
    { ok: true },
  );
  assert.deepEqual(
    validateUpload({
      name: "photo.PNG",
      mime: "image/png",
      buffer: Buffer.from([0x89, 0x50, 0x4e, 0x47]),
    }),
    { ok: true },
  );
});

test("blocks dangerous types by extension or MIME", () => {
  assert.equal(
    validateUpload({ name: "page.html", mime: "text/html", buffer: Buffer.from("<script>") }).ok,
    false,
  );
  assert.equal(
    validateUpload({ name: "logo.svg", mime: "image/svg+xml", buffer: Buffer.from("<svg/>") }).ok,
    false,
  );
  assert.equal(
    validateUpload({ name: "notes.html", mime: "text/plain", buffer: Buffer.from("x") }).ok,
    false,
  );
  assert.equal(
    validateUpload({
      name: "setup.exe",
      mime: "application/octet-stream",
      buffer: Buffer.from("MZ"),
    }).ok,
    false,
  );
  assert.equal(
    validateUpload({ name: "x.bin", mime: "application/x-msdownload", buffer: Buffer.from("MZ") })
      .ok,
    false,
  );
});

test("blocks the EICAR virus test string", () => {
  const marker = [
    "X5O!P%@AP[4",
    "\\PZX54(P^)7CC)7}",
    "$EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*",
  ].join("");
  const res = validateUpload({
    name: "test.txt",
    mime: "text/plain",
    buffer: Buffer.from("hello " + marker),
  });
  assert.deepEqual(res, { ok: false, reason: "virus" });
  assert.match(uploadErrorMessage("virus"), /safety check/);
});

test("blocks empty and oversize files", () => {
  assert.deepEqual(
    validateUpload({ name: "empty.txt", mime: "text/plain", buffer: Buffer.alloc(0) }),
    { ok: false, reason: "size" },
  );
  assert.deepEqual(
    validateUpload({
      name: "big.csv",
      mime: "text/csv",
      buffer: Buffer.alloc(10),
      size: MAX_UPLOAD_BYTES + 1,
    }),
    { ok: false, reason: "size" },
  );
});

test("production requires R2 storage", () => {
  assert.throws(() => assertStorageReadyForEnv("production", false), /R2 storage is required/);
  assert.doesNotThrow(() => assertStorageReadyForEnv("production", true));
  assert.doesNotThrow(() => assertStorageReadyForEnv("development", false));
});

test("validateFileMeta checks name, type and size without bytes", () => {
  assert.deepEqual(validateFileMeta({ name: "invoice.pdf", mime: "application/pdf", size: 1200 }), {
    ok: true,
  });
  assert.deepEqual(
    validateFileMeta({ name: "run.exe", mime: "application/octet-stream", size: 10 }),
    { ok: false, reason: "type" },
  );
  assert.deepEqual(validateFileMeta({ name: "a.txt", mime: "text/plain", size: 0 }), {
    ok: false,
    reason: "size",
  });
  assert.deepEqual(
    validateFileMeta({ name: "a.txt", mime: "text/plain", size: MAX_UPLOAD_BYTES + 1 }),
    { ok: false, reason: "size" },
  );
});

test("scanWithHook is off without XEEM_AV_SCANNER_URL", async () => {
  delete process.env.XEEM_AV_SCANNER_URL;
  assert.deepEqual(await scanWithHook(Buffer.from("hello")), { ok: true });
});

test("scanWithHook accepts clean and blocks infected or failing scanners", async () => {
  let mode: "clean" | "infected" | "down" | "garbage" = "clean";
  const server = createServer((req, res) => {
    const chunks: Buffer[] = [];
    req.on("data", (c) => chunks.push(c));
    req.on("end", () => {
      if (req.headers.authorization !== "Bearer scan-token") {
        res.writeHead(401).end();
        return;
      }
      if (mode === "clean") {
        res
          .writeHead(200, { "Content-Type": "application/json" })
          .end(JSON.stringify({ clean: true }));
      } else if (mode === "infected") {
        res
          .writeHead(200, { "Content-Type": "application/json" })
          .end(JSON.stringify({ clean: false }));
      } else if (mode === "down") {
        res.writeHead(503).end();
      } else {
        res.writeHead(200).end("not json");
      }
    });
  });
  await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
  const addr = server.address() as { port: number };
  process.env.XEEM_AV_SCANNER_URL = `http://127.0.0.1:${addr.port}/scan`;
  process.env.XEEM_AV_SCANNER_TOKEN = "scan-token";
  try {
    assert.deepEqual(await scanWithHook(Buffer.from("clean bytes")), { ok: true });
    mode = "infected";
    assert.deepEqual(await scanWithHook(Buffer.from("bad bytes")), { ok: false, reason: "virus" });
    mode = "down";
    assert.deepEqual(await scanWithHook(Buffer.from("x")), { ok: false, reason: "scanner" });
    mode = "garbage";
    assert.deepEqual(await scanWithHook(Buffer.from("x")), { ok: false, reason: "scanner" });
    assert.match(uploadErrorMessage("scanner"), /virus scan/);
  } finally {
    delete process.env.XEEM_AV_SCANNER_URL;
    delete process.env.XEEM_AV_SCANNER_TOKEN;
    server.close();
  }
});
