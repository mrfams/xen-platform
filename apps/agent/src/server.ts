import express from "express";
import cors from "cors";
import multer from "multer";
import { randomUUID } from "node:crypto";
import { fileURLToPath } from "node:url";
import { resolve } from "node:path";
import { HumanMessage } from "@langchain/core/messages";
import { Command } from "@langchain/langgraph";
import { initCheckpointer } from "./checkpointer.js";
import {
  config,
  configuredProviders,
  hasKeyFor,
  judgeReady,
  judgeSpec,
  providerEnvName,
  r2Configured,
} from "./config.js";
import {
  validateUpload,
  validateFileMeta,
  scanWithHook,
  uploadErrorMessage,
  assertStorageReadyForEnv,
} from "./uploads.js";
import { runWithCtx, type UserCtx } from "./context.js";
import {
  listChats,
  getChat,
  createChat,
  updateChat,
  deleteChat,
  listMessages,
  insertMessage,
  insertFile,
  listFiles,
  getFile,
  filesOlderThan,
  deleteFileRow,
  createMemory,
  deleteMemory,
  listKnowledge,
  createKnowledge,
  deleteKnowledge,
  upsertPending,
  getPending,
  clearPending,
  touchChatTitleIfDefault,
  listMemories,
  agentRunsThisMonth,
  agentTokensThisMonth,
  addAgentUsage,
} from "./db.js";
import {
  putFile,
  deleteFileBytes,
  storageBackend,
  signedPutUrl,
  signedGetUrl,
  getR2Object,
  keyBelongsTo,
} from "./storage.js";
import { getAgent, moduleList, modelReady } from "./agent.js";
import {
  readOnboarding,
  saveOnboarding,
  planSteps,
  laterFromSkipped,
  runApprovedStep,
  type OnboardingData,
} from "./onboarding.js";
import { logForAdmin } from "./userLog.js";
import { reportError, traceAgentRun, parseTraceparent, makeTraceparent } from "./observability.js";

const app = express();
app.use(cors({ origin: config.webOrigin.split(",").map((s) => s.trim()), credentials: true }));
// Security headers on every response.
app.use((_req, res, next) => {
  res.setHeader("X-Content-Type-Options", "nosniff");
  res.setHeader("X-Frame-Options", "DENY");
  res.setHeader("Referrer-Policy", "strict-origin-when-cross-origin");
  res.setHeader("Permissions-Policy", "camera=(), microphone=(), geolocation=()");
  res.setHeader("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'");
  next();
});
app.use(express.json({ limit: "2mb" }));

const upload = multer({ storage: multer.memoryStorage(), limits: { fileSize: 25 * 1024 * 1024 } });

type Me = { tenantId: string; userId: string; role: string; actor: string; traceId?: string };

async function verifyToken(token: string): Promise<Me> {
  const res = await fetch(`${config.apiUrl}/v1/me`, {
    headers: { Authorization: `Bearer ${token}`, Accept: "application/json" },
    signal: AbortSignal.timeout(10000),
  });
  if (!res.ok)
    throw Object.assign(new Error("Your session has expired. Please sign in again."), {
      status: 401,
    });
  const j: any = await res.json();
  return {
    tenantId: String(j.tenant_id),
    userId: String(j.user_id),
    role: String(j.role ?? ""),
    actor: String(j.actor ?? "user"),
  };
}

function bearer(req: express.Request): string {
  const h = String(req.headers.authorization ?? "");
  if (h.startsWith("Bearer ")) return h.slice(7).trim();
  const c = String((req.headers as any).cookie ?? "");
  const m = c.match(/(?:^|;\s*)xeem_token=([^;]+)/);
  if (m) return decodeURIComponent(m[1]!);
  return "";
}

function fail(res: express.Response, e: any, req?: express.Request) {
  const status = e?.status ?? 500;
  const detail = String(e?.message ?? e);
  // Full detail goes to the admin log only. Users see a short action.
  logForAdmin({
    kind: "error",
    status,
    detail,
    path: req ? `${req.method} ${req.path}` : undefined,
  });
  if (status >= 500)
    void reportError(e, { path: req ? `${req.method} ${req.path}` : "unknown", status });
  const userText = status === 401 ? "Please sign in again." : "Something went wrong. Try again.";
  res.status(status).json({ error: userText });
}

async function auth(
  req: express.Request,
  res: express.Response,
): Promise<(Me & { token: string }) | null> {
  try {
    const token = bearer(req);
    if (!token) {
      logForAdmin({
        kind: "no-token",
        status: 401,
        detail: "No token sent.",
        path: `${req.method} ${req.path}`,
      });
      res.status(401).json({ error: "Please sign in again." });
      return null;
    }
    const me = await verifyToken(token);
    const traceId = parseTraceparent(String(req.headers.traceparent ?? ""));
    res.setHeader("Traceparent", makeTraceparent(traceId));
    return { ...me, token, traceId };
  } catch (e: any) {
    fail(res, e, req);
    return null;
  }
}

function cleanMode(v: unknown): "ask" | "autonomous" | "full" {
  return v === "autonomous" || v === "full" ? v : "ask";
}

function chatOut(c: any) {
  return {
    id: c.id,
    title: c.title,
    mode: c.mode,
    plan: !!c.plan,
    model: c.model || "",
    created_at: c.created_at,
    updated_at: c.updated_at,
  };
}

app.get("/healthz", (_req, res) =>
  res.json({ ok: true, service: "xeem-agent", storage: storageBackend() }),
);

app.get("/v1/agent/config", async (_req, res) => {
  const providers = configuredProviders();
  const models = [
    ...(providers.includes("anthropic")
      ? [
          { id: "anthropic:claude-sonnet-4-6", label: "Claude Sonnet 4.6" },
          { id: "anthropic:claude-haiku-4-5", label: "Claude Haiku 4.5" },
        ]
      : []),
    ...(providers.includes("openai")
      ? [
          { id: "openai:gpt-5-mini", label: "GPT-5 mini" },
          { id: "openai:gpt-5", label: "GPT-5" },
        ]
      : []),
    ...(providers.includes("google-genai")
      ? [
          { id: "google-genai:gemini-2.5-flash", label: "Gemini 2.5 Flash" },
          { id: "google-genai:gemini-2.5-pro", label: "Gemini 2.5 Pro" },
        ]
      : []),
    ...(providers.includes("deepseek")
      ? [{ id: "deepseek:deepseek-chat", label: "DeepSeek Chat" }]
      : []),
  ];
  res.json({
    defaultModel: config.model,
    models,
    judgeModel: judgeSpec(),
    judgeReady: judgeReady(),
    providers,
    anyReady: models.length > 0,
    storage: storageBackend(),
    modules: moduleList(),
  });
});

app.post("/v1/agent/config/check", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  const model = String(req.body?.model ?? config.model);
  const envName = providerEnvName(model.split(":")[0] ?? "");
  res.json({
    model,
    ready: hasKeyFor(model),
    envName,
    keySet: Boolean(process.env[envName]?.trim()),
  });
});

// --- chats ---
app.get("/v1/agent/chats", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    res.json({ chats: (await listChats(a.tenantId, a.userId)).map(chatOut) });
  } catch (e) {
    fail(res, e, req);
  }
});

app.post("/v1/agent/chats", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const title = String(req.body?.title ?? "New conversation").slice(0, 120) || "New conversation";
    const mode = cleanMode(req.body?.mode);
    const plan = Boolean(req.body?.plan);
    const model = config.model;
    const row = await createChat(a.tenantId, a.userId, title, mode, plan, model);
    res.json({ chat: chatOut(row) });
  } catch (e) {
    fail(res, e, req);
  }
});

app.get("/v1/agent/chats/:id", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const chat = await getChat(a.tenantId, a.userId, req.params.id);
    if (!chat) return res.status(404).json({ error: "Chat not found." });
    const messages = await listMessages(chat.id, a.tenantId, a.userId);
    const pendingRow = await getPending(chat.id, a.tenantId, a.userId).catch(() => null);
    const files = await listFiles(a.tenantId, a.userId, chat.id).catch(() => []);
    res.json({
      chat: chatOut(chat),
      messages: messages.map((m) => ({
        id: m.id,
        role: m.role,
        body: m.body,
        tool_calls: m.tool_calls,
        created_at: m.created_at,
      })),
      pending: pendingRow && pendingRow.status === "waiting" ? pendingRow.payload : null,
      files: files.map((f) => ({
        id: f.id,
        name: f.name,
        mime: f.mime,
        size: f.size,
        created_at: f.created_at,
      })),
    });
  } catch (e) {
    fail(res, e, req);
  }
});

app.patch("/v1/agent/chats/:id", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const patch: any = {};
    if (typeof req.body?.title === "string") {
      const t = req.body.title.trim();
      if (!t) return res.status(400).json({ error: "Give the chat a name first." });
      patch.title = t.slice(0, 120);
    }
    if (req.body?.mode) patch.mode = cleanMode(req.body.mode);
    if (typeof req.body?.plan === "boolean") patch.plan = req.body.plan;
    // Model is chosen on the server (XEEM_MODEL). Client model values are ignored.
    const row = await updateChat(a.tenantId, a.userId, req.params.id, patch);
    if (!row) return res.status(404).json({ error: "Chat not found." });
    res.json({ chat: chatOut(row) });
  } catch (e) {
    fail(res, e, req);
  }
});

app.delete("/v1/agent/chats/:id", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const existing = await getChat(a.tenantId, a.userId, req.params.id).catch(() => null);
    if (!existing) return res.status(404).json({ error: "Chat not found." });
    const files = await listFiles(a.tenantId, a.userId, req.params.id).catch(() => []);
    for (const f of files) await deleteFileBytes(f);
    const ok = await deleteChat(a.tenantId, a.userId, req.params.id);
    if (!ok) return res.status(404).json({ error: "Chat not found." });
    res.json({ ok: true });
  } catch (e) {
    fail(res, e, req);
  }
});

// --- files ---
app.post("/v1/agent/chats/:id/files", upload.single("file"), async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const chat = await getChat(a.tenantId, a.userId, req.params.id);
    if (!chat) return res.status(404).json({ error: "Chat not found." });
    const f = (req as any).file as
      { originalname: string; mimetype: string; size: number; buffer: Buffer } | undefined;
    if (!f) return res.status(400).json({ error: "No file was sent. Choose a file first." });
    const check = validateUpload({
      name: f.originalname,
      mime: f.mimetype,
      buffer: f.buffer,
      size: f.size,
    });
    if (!check.ok) return res.status(400).json({ error: uploadErrorMessage(check.reason) });
    const scan = await scanWithHook(f.buffer);
    if (!scan.ok) return res.status(400).json({ error: uploadErrorMessage(scan.reason) });
    const fileId = randomUUID();
    const stored = await putFile(
      a.tenantId,
      a.userId,
      fileId,
      f.originalname,
      f.mimetype,
      f.buffer,
    );
    const row = await insertFile(
      a.tenantId,
      a.userId,
      chat.id,
      f.originalname.slice(0, 200),
      f.mimetype || "",
      f.size,
      stored.key,
      stored.storage,
    );
    res.json({
      file: {
        id: row.id,
        name: row.name,
        mime: row.mime,
        size: row.size,
        storage: row.storage,
        created_at: row.created_at,
      },
    });
  } catch (e: any) {
    fail(res, e, req);
  }
});

// Direct upload through a short-lived signed URL (item 3.9). Step 1 signs a
// PUT URL for R2; step 2 checks the uploaded bytes (type, size, EICAR and the
// scanner hook) before the file is registered to the chat.
app.post("/v1/agent/chats/:id/files/upload-url", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const chat = await getChat(a.tenantId, a.userId, req.params.id);
    if (!chat) return res.status(404).json({ error: "Chat not found." });
    const name = String(req.body?.name ?? "").trim();
    const mime = String(req.body?.mime ?? "").trim();
    const size = Number(req.body?.size ?? 0);
    const meta = validateFileMeta({ name, mime, size });
    if (!meta.ok) return res.status(400).json({ error: uploadErrorMessage(meta.reason) });
    if (!name) return res.status(400).json({ error: "The file needs a name." });
    if (!r2Configured()) {
      return res
        .status(409)
        .json({ error: "Direct upload needs R2 storage. Send the file in the chat instead." });
    }
    const fileId = randomUUID();
    const signed = await signedPutUrl(a.tenantId, a.userId, fileId, name, mime, 300);
    if (!signed) return res.status(503).json({ error: "Upload URL could not be made." });
    res.json({
      file_id: fileId,
      upload_url: signed.url,
      key: signed.key,
      expires_in: signed.expires_in,
      method: "PUT",
      headers: { "Content-Type": mime || "application/octet-stream" },
    });
  } catch (e) {
    fail(res, e, req);
  }
});

app.post("/v1/agent/chats/:id/files/complete", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const chat = await getChat(a.tenantId, a.userId, req.params.id);
    if (!chat) return res.status(404).json({ error: "Chat not found." });
    const fileId = String(req.body?.file_id ?? "").trim();
    const key = String(req.body?.key ?? "").trim();
    const name = String(req.body?.name ?? "").trim();
    const mime = String(req.body?.mime ?? "").trim();
    if (!fileId || !key || !name)
      return res.status(400).json({ error: "file_id, key and name are required." });
    if (!keyBelongsTo(key, a.tenantId, a.userId, fileId)) {
      return res.status(400).json({ error: "That upload key does not belong to this file." });
    }
    if (!r2Configured()) return res.status(409).json({ error: "R2 storage is not configured." });
    let bytes: Buffer;
    try {
      bytes = await getR2Object(key);
    } catch {
      return res.status(400).json({ error: "The file was not uploaded. Try again." });
    }
    const check = validateUpload({ name, mime, buffer: bytes, size: bytes.length });
    if (!check.ok) {
      await deleteFileBytes({ storage: "r2", storage_key: key, name });
      return res.status(400).json({ error: uploadErrorMessage(check.reason) });
    }
    const scan = await scanWithHook(bytes);
    if (!scan.ok) {
      await deleteFileBytes({ storage: "r2", storage_key: key, name });
      return res.status(400).json({ error: uploadErrorMessage(scan.reason) });
    }
    const row = await insertFile(
      a.tenantId,
      a.userId,
      chat.id,
      name.slice(0, 200),
      mime || "application/octet-stream",
      bytes.length,
      key,
      "r2",
    );
    res.json({
      file: {
        id: row.id,
        name: row.name,
        mime: row.mime,
        size: row.size,
        storage: row.storage,
        created_at: row.created_at,
      },
    });
  } catch (e) {
    fail(res, e, req);
  }
});

// Short-lived download link for one of the caller's own files.
app.get("/v1/agent/files/:id/download-url", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const row = await getFile(a.tenantId, a.userId, req.params.id);
    if (!row) return res.status(404).json({ error: "File not found." });
    const url = await signedGetUrl(row, 300);
    if (!url) return res.status(409).json({ error: "Download links need R2 storage." });
    res.json({ url, expires_in: 300 });
  } catch (e) {
    fail(res, e, req);
  }
});

app.get("/v1/agent/chats/:id/files", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const files = await listFiles(a.tenantId, a.userId, req.params.id);
    res.json({
      files: files.map((f) => ({
        id: f.id,
        name: f.name,
        mime: f.mime,
        size: f.size,
        created_at: f.created_at,
      })),
    });
  } catch (e) {
    fail(res, e, req);
  }
});

// --- memory & knowledge ---
app.get("/v1/agent/memory", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    res.json({ memories: await listMemories(a.tenantId, a.userId) });
  } catch (e) {
    fail(res, e, req);
  }
});
app.post("/v1/agent/memory", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const body = String(req.body?.body ?? "").trim();
    if (!body) return res.status(400).json({ error: "Write the rule first." });
    res.json({ memory: await createMemory(a.tenantId, a.userId, body.slice(0, 4000)) });
  } catch (e) {
    fail(res, e, req);
  }
});
app.delete("/v1/agent/memory/:id", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    res.json({ ok: await deleteMemory(a.tenantId, a.userId, req.params.id) });
  } catch (e) {
    fail(res, e, req);
  }
});
app.get("/v1/agent/knowledge/search", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const q = String(req.query.q ?? "").toLowerCase();
    const rows = await listKnowledge(a.tenantId, a.userId);
    const hits = q ? rows.filter((r) => (r.title + " " + r.body).toLowerCase().includes(q)) : rows;
    res.json(
      hits.slice(0, 20).map((r) => ({ id: r.id, title: r.title, excerpt: r.body.slice(0, 280) })),
    );
  } catch (e) {
    fail(res, e, req);
  }
});
app.get("/v1/agent/memory/search", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const q = String(req.query.q ?? "").toLowerCase();
    const rows = await listMemories(a.tenantId, a.userId);
    const hits = q ? rows.filter((r) => r.body.toLowerCase().includes(q)) : rows;
    res.json(hits.slice(0, 20).map((r) => ({ id: r.id, body: r.body })));
  } catch (e) {
    fail(res, e, req);
  }
});
app.get("/v1/agent/knowledge", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    res.json({ knowledge: await listKnowledge(a.tenantId, a.userId) });
  } catch (e) {
    fail(res, e, req);
  }
});
app.post("/v1/agent/knowledge", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const title = String(req.body?.title ?? "").trim();
    const body = String(req.body?.body ?? "").trim();
    if (!title || !body) return res.status(400).json({ error: "Title and text are both needed." });
    res.json({
      item: await createKnowledge(a.tenantId, a.userId, title.slice(0, 200), body.slice(0, 20000)),
    });
  } catch (e) {
    fail(res, e, req);
  }
});
app.delete("/v1/agent/knowledge/:id", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    res.json({ ok: await deleteKnowledge(a.tenantId, a.userId, req.params.id) });
  } catch (e) {
    fail(res, e, req);
  }
});

app.get("/v1/agent/modules", (_req, res) => res.json({ modules: moduleList() }));

// --- onboarding: a start, not a gate ---
function cleanAnswers(raw: any): OnboardingData["answers"] {
  const who = ["myself", "team", "team_contractors", "contractors", "multiple"].includes(
    String(raw?.who ?? ""),
  )
    ? String(raw.who)
    : "";
  const freq = ["monthly", "weekly", "biweekly", "semimonthly"].includes(
    String(raw?.pay_frequency ?? ""),
  )
    ? String(raw.pay_frequency)
    : "";
  const s = (v: unknown, n = 200) =>
    String(v ?? "")
      .trim()
      .slice(0, n);
  const out: OnboardingData["answers"] = {};
  const pairs: [keyof OnboardingData["answers"], string][] = [
    ["legal_name", s(raw?.legal_name)],
    ["entity_type", s(raw?.entity_type)],
    [
      "country",
      String(raw?.country ?? "")
        .trim()
        .toUpperCase()
        .slice(0, 3),
    ],
    ["country_name", s(raw?.country_name, 120)],
    [
      "currency",
      String(raw?.currency ?? "")
        .trim()
        .toUpperCase()
        .slice(0, 8),
    ],
    ["address", s(raw?.address, 500)],
    ["industry", s(raw?.industry)],
    ["size_range", s(raw?.size_range, 60)],
    ["paid_before", s(raw?.paid_before, 60)],
    [
      "books_fresh",
      ["yes", "no", "unsure"].includes(String(raw?.books_fresh ?? ""))
        ? String(raw.books_fresh)
        : "",
    ],
    ["start_date", s(raw?.start_date, 40)],
    ["tax_id", s(raw?.tax_id, 80)],
    ["year_end_month", s(raw?.year_end_month, 20)],
    [
      "first_task",
      ["run_pay", "invoices", "people", "books"].includes(String(raw?.first_task ?? ""))
        ? String(raw.first_task)
        : "",
    ],
    [
      "needs",
      String(raw?.needs ?? "")
        .split(",")
        .map((x) => x.trim())
        .filter((x) => ["payroll", "hr", "accounting"].includes(x))
        .join(","),
    ],
    ["needs_note", s(raw?.needs_note, 300)],
    ["who_note", s(raw?.who_note, 300)],
    ["pay_note", s(raw?.pay_note, 300)],
  ];
  for (const [k, v] of pairs) if (v) (out as any)[k] = v;
  if (who) out.who = who;
  if (freq) out.pay_frequency = freq;
  return out;
}

app.get("/v1/agent/onboarding", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    res.json({ onboarding: await readOnboarding(a.tenantId, a.userId) });
  } catch (e) {
    fail(res, e, req);
  }
});

app.post("/v1/agent/onboarding/answers", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const cur = await readOnboarding(a.tenantId, a.userId);
    const answers = { ...cur.answers, ...cleanAnswers(req.body?.answers ?? {}) };
    const steps = planSteps(answers).map((s) => {
      const old = cur.steps.find((o) => o.id === s.id);
      return old && (old.state === "done" || old.state === "skipped")
        ? { ...s, state: old.state }
        : s;
    });
    const data: OnboardingData = {
      ...cur,
      status: "in_progress",
      answers,
      steps,
      later: laterFromSkipped({ ...cur, answers, steps }),
    };
    res.json({ onboarding: await saveOnboarding(a.tenantId, a.userId, data) });
  } catch (e) {
    fail(res, e, req);
  }
});

app.post("/v1/agent/onboarding/steps/:id/decide", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const stepId = String(req.params.id);
    const decision = String(req.body?.decision ?? "");
    if (decision !== "approve" && decision !== "skip")
      return res.status(400).json({ error: "Choose approve or skip first." });
    const cur = await readOnboarding(a.tenantId, a.userId);
    const step = cur.steps.find((s) => s.id === stepId);
    if (!step) return res.status(404).json({ error: "That setup step was not found." });
    let message = "";
    let state: OnboardingData["steps"][number]["state"];
    if (decision === "skip") {
      state = "skipped";
      message = "Skipped for now. It is on your Later list.";
    } else {
      const result = await runApprovedStep(stepId, cur, a.token);
      message = result.message;
      state = result.ok ? "done" : step.state;
      if (!result.ok) {
        const withLater: OnboardingData = { ...cur, later: laterFromSkipped(cur) };
        return res.json({
          onboarding: await saveOnboarding(a.tenantId, a.userId, withLater),
          message,
          ok: false,
        });
      }
    }
    const steps = cur.steps.map((s) => (s.id === stepId ? { ...s, state } : s));
    const next: OnboardingData = { ...cur, status: "in_progress", steps };
    next.later = laterFromSkipped(next);
    res.json({ onboarding: await saveOnboarding(a.tenantId, a.userId, next), message, ok: true });
  } catch (e) {
    fail(res, e, req);
  }
});

app.post("/v1/agent/onboarding/finish", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const cur = await readOnboarding(a.tenantId, a.userId);
    const next: OnboardingData = { ...cur, status: "done_for_now", later: laterFromSkipped(cur) };
    if (!next.later.length) next.later = laterFromSkipped(next);
    res.json({ onboarding: await saveOnboarding(a.tenantId, a.userId, next) });
  } catch (e) {
    fail(res, e, req);
  }
});

app.post("/v1/agent/onboarding/later/:id/done", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const cur = await readOnboarding(a.tenantId, a.userId);
    const next: OnboardingData = {
      ...cur,
      later: cur.later.filter((l) => l.id !== String(req.params.id)),
    };
    res.json({ onboarding: await saveOnboarding(a.tenantId, a.userId, next) });
  } catch (e) {
    fail(res, e, req);
  }
});

// --- run helpers ---
function sseHeaders(res: express.Response) {
  res.writeHead(200, {
    "Content-Type": "text/event-stream",
    "Cache-Control": "no-cache",
    Connection: "keep-alive",
    "X-Accel-Buffering": "no",
  });
}
function send(res: express.Response, event: string, data: unknown) {
  if (res.writableEnded || res.destroyed) return;
  res.write(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`);
}

function textOf(msg: any): string {
  const c = msg?.content;
  if (typeof c === "string") return c;
  if (Array.isArray(c))
    return c.map((p: any) => (typeof p === "string" ? p : (p?.text ?? ""))).join("");
  return c ? String(c) : "";
}

function extractPending(result: any): any | null {
  const ints = result?.__interrupt__ ?? result?.interrupt ?? null;
  const list = Array.isArray(ints) ? ints : ints ? [ints] : [];
  for (const it of list) {
    const v = it?.value ?? it;
    if (v && typeof v === "object" && (v.type === "tool_approval" || v.args)) {
      // Custom interrupt() value passes through as-is.
      if (v.type === "tool_approval") return v;
      const reqs = (v as any).actionRequests;
      if (Array.isArray(reqs) && reqs[0]) {
        const r = reqs[0];
        return {
          type: "tool_approval",
          tool_call_id: String(r.toolCallId ?? r.id ?? ""),
          name: r.name ?? "call_action",
          args: r.args ?? {},
          description: String(r.description ?? ""),
        };
      }
    }
    if (v && typeof v === "object" && (v as any).actionRequests) {
      const r = (v as any).actionRequests[0];
      if (r)
        return {
          type: "tool_approval",
          tool_call_id: String(r.toolCallId ?? r.id ?? ""),
          name: r.name ?? "call_action",
          args: r.args ?? {},
          description: String(r.description ?? ""),
        };
    }
  }
  return null;
}

async function streamRun(
  input: any,
  threadId: string,
  agent: any,
  res: express.Response,
  ctx: UserCtx,
  turnContent: string | null,
) {
  const cfg = { configurable: { thread_id: threadId } };
  const startedAt = new Date();
  let finalText = "";
  let failed = false;
  const toolTrace: any[] = [];
  let pending: any = null;
  let uiPayload: any = null;
  // Send each tool call/result as it happens, so the chat can render
  // cards from server data while the turn runs. Very large payloads
  // are cut for the event too; the full record stays in Books.
  const TOOL_EVENT_MAX = 200_000;
  try {
    const stream = await agent.stream(input, {
      ...cfg,
      streamMode: ["messages", "updates"] as any,
    });
    for await (const chunk of stream) {
      const [mode, payload] = Array.isArray(chunk) ? chunk : [null, chunk];
      if (mode === "messages" && payload && payload[0]) {
        const msg = payload[0];
        const t = textOf(msg);
        if (
          t &&
          (msg._getType?.() === "ai" || msg.getType?.() === "ai" || msg.role === "assistant")
        ) {
          finalText += t;
          send(res, "token", { text: t });
        }
        const calls = msg.tool_calls ?? msg.additional_kwargs?.tool_calls;
        if (Array.isArray(calls))
          for (const c of calls) {
            toolTrace.push({ name: c.name, args: c.args });
            send(res, "tool_call", { name: c.name, args: c.args });
          }
      } else if (mode === "updates" && payload && typeof payload === "object") {
        const p: any = extractPending(payload);
        if (p) pending = p;
        // tool messages also arrive here on some versions
        const msgs = payload.messages;
        if (Array.isArray(msgs))
          for (const m of msgs) {
            const t = textOf(m);
            if (t && m._getType?.() === "tool") {
              toolTrace.push({ name: m.name ?? "tool", result: t.slice(0, 500) });
              const payload = t.length > TOOL_EVENT_MAX ? t.slice(0, TOOL_EVENT_MAX) : t;
              let parsedResult: any;
              try {
                parsedResult = JSON.parse(payload);
              } catch {
                parsedResult = payload;
              }
              send(res, "tool_result", { name: m.name ?? "tool", result: parsedResult });
              if (parsedResult && typeof parsedResult === "object" && parsedResult.ui) {
                uiPayload = parsedResult.ui;
                send(res, "ui", parsedResult.ui);
              }
            }
          }
      } else if (payload && typeof payload === "object") {
        const p: any = extractPending(payload);
        if (p) pending = p;
      }
    }
  } catch (e: any) {
    failed = true;
    logForAdmin({
      kind: "agent-error",
      status: 500,
      detail: String(e?.message ?? e),
      path: "agent run",
      chatId: ctx.chatId,
      userId: ctx.userId,
      tenantId: ctx.tenantId,
    });
    send(res, "error", { message: "Something went wrong. Try again." });
    void reportError(e, {
      path: "agent run",
      chatId: ctx.chatId,
      tenantId: ctx.tenantId,
      userId: ctx.userId,
    });
  }
  // If no streamed text captured on a clean run, fall back to graph state.
  // Never do this after a failure: the last saved text would be duplicated.
  if (!finalText.trim() && !failed) {
    try {
      const state: any = await agent.getState(cfg);
      const msgs = state?.values?.messages ?? [];
      for (let i = msgs.length - 1; i >= 0; i--) {
        const t = textOf(msgs[i]);
        const ty = msgs[i]._getType?.() ?? msgs[i].getType?.();
        if (t && ty === "ai") {
          finalText = t;
          break;
        }
      }
    } catch {
      /* keep empty */
    }
  }
  if (pending) {
    await upsertPending(ctx.chatId, ctx.tenantId, ctx.userId, pending).catch(() => {});
    send(res, "pending", { pending });
  } else {
    if (!failed) await clearPending(ctx.chatId, ctx.tenantId, ctx.userId).catch(() => {});
  }
  if (turnContent !== null) {
    await insertMessage(ctx.chatId, ctx.tenantId, ctx.userId, "user", turnContent).catch(
      (e: any) => {
        logForAdmin({
          kind: "error",
          status: 500,
          detail: String(e?.message ?? e),
          path: "insert user message",
          chatId: ctx.chatId,
          userId: ctx.userId,
          tenantId: ctx.tenantId,
        });
      },
    );
  }
  if (finalText.trim()) {
    const traceWithUi = uiPayload ? [...toolTrace, { name: "__ui", ui: uiPayload }] : toolTrace;
    const saved = await insertMessage(
      ctx.chatId,
      ctx.tenantId,
      ctx.userId,
      "assistant",
      finalText,
      traceWithUi,
    ).catch(() => null);
    send(res, "message", { id: saved?.id ?? "", role: "assistant", body: finalText });
  }
  // Token usage from the final graph state (best effort). It feeds the
  // monthly budget and the Langfuse generation/cost event.
  let tokensIn = 0;
  let tokensOut = 0;
  try {
    const st: any = await agent.getState(cfg);
    const msgs = st?.values?.messages ?? [];
    for (const m of msgs) {
      const u =
        m?.usage_metadata ??
        (typeof m?.kwargs === "object" && m?.kwargs ? m.kwargs.usage_metadata : undefined);
      if (!u) continue;
      tokensIn += Number(u.input_tokens ?? u.inputTokens ?? 0) || 0;
      tokensOut += Number(u.output_tokens ?? u.outputTokens ?? 0) || 0;
    }
  } catch {
    /* usage unavailable: zero */
  }
  try {
    await Promise.race([
      addAgentUsage(ctx.tenantId, tokensIn, tokensOut),
      new Promise((resolve) => setTimeout(resolve, 2000)),
    ]);
  } catch {
    /* usage write failed: budget stays approximate */
  }
  const costIn = Number(process.env.XEEM_AGENT_COST_IN_PER_MTOK ?? "0") || 0;
  const costOut = Number(process.env.XEEM_AGENT_COST_OUT_PER_MTOK ?? "0") || 0;
  const costUsd = (tokensIn * costIn + tokensOut * costOut) / 1_000_000;
  // One Langfuse trace per agent run: model, tools, output, latency, tokens.
  void traceAgentRun({
    name: "agent.chat",
    userId: ctx.userId,
    sessionId: ctx.chatId,
    input: turnContent ?? ctx.userText,
    output: finalText,
    startTime: startedAt,
    endTime: new Date(),
    level: failed ? "ERROR" : "DEFAULT",
    statusMessage: failed ? "agent run failed" : undefined,
    usage:
      tokensIn > 0 || tokensOut > 0
        ? { inputTokens: tokensIn, outputTokens: tokensOut }
        : undefined,
    costUsd: tokensIn > 0 || tokensOut > 0 ? costUsd : undefined,
    metadata: {
      tenant_id: ctx.tenantId,
      mode: ctx.mode,
      plan: ctx.plan,
      model: config.model,
      tool_calls: toolTrace.length,
      pending: pending ? pending.type : null,
      tokens_in: tokensIn,
      tokens_out: tokensOut,
      cost_usd: costUsd,
    },
  });
  send(res, "done", { pending: pending ?? null });
}

function noKeyReply(_modelSpec: string, hasFilesHint: string): string {
  return `Xeem is not ready to reply yet on this server, so I cannot do that right now. Nothing was changed.\n\nPlease try again later. If this keeps happening, contact your Xeem admin.${hasFilesHint}`;
}

app.post("/v1/agent/chats/:id/messages", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  const chatId = String(req.params.id);
  let chat: any;
  try {
    chat = await getChat(a.tenantId, a.userId, chatId);
  } catch (e) {
    return fail(res, e, req);
  }
  if (!chat) return res.status(404).json({ error: "Chat not found." });

  const text = String(req.body?.text ?? req.body?.content ?? "").trim();
  const fileIds: string[] = Array.isArray(req.body?.fileIds) ? req.body.fileIds.map(String) : [];
  if (!text && !fileIds.length)
    return res.status(400).json({ error: "Write a message or attach a file first." });

  const modelSpec = config.model;
  const mode = cleanMode(req.body?.mode ?? chat.mode);
  const plan = typeof req.body?.plan === "boolean" ? req.body.plan : Boolean(chat.plan);
  if (mode !== chat.mode || plan !== Boolean(chat.plan) || modelSpec !== chat.model) {
    await updateChat(a.tenantId, a.userId, chatId, { mode, plan, model: modelSpec }).catch(
      () => {},
    );
  }

  const userText =
    text +
    (fileIds.length
      ? `\n[Attached file id(s): ${fileIds.join(", ")}. Use read_uploaded_file with each id if you need the contents.]`
      : "");
  const ctx: UserCtx = {
    token: a.token,
    tenantId: a.tenantId,
    userId: a.userId,
    role: a.role,
    chatId,
    mode,
    plan,
    userText: text || userText,
    traceId: a.traceId,
  };

  const titleGuess = text.replace(/\s+/g, " ").slice(0, 60);
  if (titleGuess) touchChatTitleIfDefault(chatId, titleGuess).catch(() => {});

  // Monthly agent cap: refuse before any work runs. A failed count must not
  // block a turn, so errors fall through.
  try {
    const q = await agentRunsThisMonth(a.tenantId);
    if (q.used >= q.lim) {
      return res.status(403).json({
        error: `This company reached its monthly agent limit (${q.lim}). An owner can raise the limit in Settings.`,
      });
    }
  } catch {
    /* count failed: let the turn run */
  }
  // Monthly token budget: refuse before any model call when the company
  // already spent its budget (XEEM_AGENT_MONTHLY_TOKEN_BUDGET, 0 = no cap).
  try {
    const tb = await agentTokensThisMonth(a.tenantId);
    if (tb.lim > 0 && tb.used >= tb.lim) {
      return res.status(403).json({
        error: `This company reached its monthly agent token budget (${tb.lim}). An owner can raise it in Settings.`,
      });
    }
  } catch {
    /* usage table missing or query failed: let the turn run */
  }

  sseHeaders(res);
  send(res, "start", { chatId, mode, plan });

  if (!modelReady(modelSpec)) {
    const reply = noKeyReply(
      modelSpec,
      fileIds.length
        ? `\n\nYour ${fileIds.length} file(s) were saved to this chat and will be there when the key is set.`
        : "",
    );
    await insertMessage(chatId, a.tenantId, a.userId, "user", userText).catch(() => {});
    const saved = await insertMessage(chatId, a.tenantId, a.userId, "assistant", reply).catch(
      () => null,
    );
    send(res, "message", { id: saved?.id ?? "", role: "assistant", body: reply });
    send(res, "done", { pending: null });
    return res.end();
  }

  await insertMessage(chatId, a.tenantId, a.userId, "user", userText).catch((e: any) => {
    logForAdmin({
      kind: "error",
      status: 500,
      detail: String(e?.message ?? e),
      path: "insert user message",
      chatId,
      userId: a.userId,
      tenantId: a.tenantId,
    });
  });
  await runWithCtx(ctx, async () => {
    try {
      const agent = getAgent({ modelSpec, mode, plan });
      await streamRun({ messages: [new HumanMessage(userText)] }, chatId, agent, res, ctx, null);
    } catch (e: any) {
      logForAdmin({
        kind: "agent-error",
        status: 500,
        detail: String(e?.message ?? e),
        path: "agent run",
        chatId: ctx.chatId,
        userId: ctx.userId,
        tenantId: ctx.tenantId,
      });
      send(res, "error", { message: "Something went wrong. Try again." });
      send(res, "done", { pending: null });
    } finally {
      res.end();
    }
  });
});

app.post("/v1/agent/chats/:id/resume", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  const chatId = String(req.params.id);
  let chat: any;
  try {
    chat = await getChat(a.tenantId, a.userId, chatId);
  } catch (e) {
    return fail(res, e, req);
  }
  if (!chat) return res.status(404).json({ error: "Chat not found." });

  const decision = req.body?.decision ?? {};
  const type = String(decision.type ?? "reject");
  const clean: any = {
    type: type === "approve" || type === "edit" || type === "respond" ? type : "reject",
  };
  if (decision.message) clean.message = String(decision.message).slice(0, 2000);
  if (decision.editedAction || decision.edited_action) {
    const ed = decision.editedAction ?? decision.edited_action;
    clean.editedAction = { name: ed.name ?? "call_action", args: ed.args ?? {} };
    clean.edited_action = clean.editedAction;
  }
  const modelSpec = config.model;
  const mode = cleanMode(req.body?.mode ?? chat.mode);
  const plan = typeof req.body?.plan === "boolean" ? req.body.plan : Boolean(chat.plan);
  let resumeUserText = String(req.body?.userText ?? "");
  if (!resumeUserText) {
    try {
      const msgs = await listMessages(chatId, a.tenantId, a.userId);
      const lastUser = [...msgs].reverse().find((m: any) => m.role === "user");
      resumeUserText = lastUser ? String(lastUser.body ?? "") : "";
    } catch {
      /* judge will ask the user instead */
    }
  }
  const ctx: UserCtx = {
    token: a.token,
    tenantId: a.tenantId,
    userId: a.userId,
    role: a.role,
    chatId,
    mode,
    plan,
    userText: resumeUserText,
    traceId: a.traceId,
  };

  if (!modelReady(modelSpec)) {
    return res
      .status(503)
      .json({ error: "Xeem is not ready yet. Nothing was changed. Please try again later." });
  }

  sseHeaders(res);
  send(res, "start", { chatId, mode, plan });
  await runWithCtx(ctx, async () => {
    try {
      const agent = getAgent({ modelSpec, mode, plan });
      await streamRun(new Command({ resume: clean }), chatId, agent, res, ctx, null);
    } catch (e: any) {
      logForAdmin({
        kind: "agent-error",
        status: 500,
        detail: String(e?.message ?? e),
        path: "agent run",
        chatId: ctx.chatId,
        userId: ctx.userId,
        tenantId: ctx.tenantId,
      });
      send(res, "error", { message: "Something went wrong. Try again." });
      send(res, "done", { pending: null });
    } finally {
      res.end();
    }
  });
});

app.get("/v1/agent/chats/:id/pending", async (req, res) => {
  const a = await auth(req, res);
  if (!a) return;
  try {
    const row = await getPending(String(req.params.id), a.tenantId, a.userId);
    res.json({ pending: row && row.status === "waiting" ? row.payload : null });
  } catch (e) {
    fail(res, e, req);
  }
});

app.use((_req, res) => {
  res.status(404).json({ error: "Not found." });
});
// Malformed JSON, file-too-large and other body errors: short text only.
app.use((err: any, req: express.Request, res: express.Response, _next: express.NextFunction) => {
  const status =
    err?.status ??
    err?.statusCode ??
    (err?.type === "entity.too.large" || err?.code === "LIMIT_FILE_SIZE" ? 413 : 500);
  logForAdmin({
    kind: "error",
    status,
    detail: String(err?.message ?? err),
    path: `${req.method} ${req.path}`,
  });
  if (res.headersSent) return;
  const text =
    status === 413
      ? "That file is too large."
      : status === 400
        ? "That request could not be read. Send it again."
        : "Something went wrong. Try again.";
  res.status(status).json({ error: text });
});

// Upload retention sweep (item 3.9): delete chat files older than the keep
// window from R2/local storage and from agent_files. Default is 365 days;
// XEEM_UPLOAD_RETENTION_DAYS=0 turns the sweep off.
export async function sweepOldUploads(
  days = Number(process.env.XEEM_UPLOAD_RETENTION_DAYS ?? "365"),
): Promise<number> {
  if (!Number.isFinite(days) || days <= 0) return 0;
  const cutoff = new Date(Date.now() - days * 86400_000);
  const rows = await filesOlderThan(cutoff, 500);
  let n = 0;
  for (const r of rows) {
    await deleteFileBytes(r);
    await deleteFileRow(r.id);
    n++;
  }
  return n;
}

function startUploadRetention() {
  const days = Number(process.env.XEEM_UPLOAD_RETENTION_DAYS ?? "365");
  if (!Number.isFinite(days) || days <= 0) return;
  const run = () => {
    sweepOldUploads(days)
      .then((n) => {
        if (n > 0) console.log(`[xeem-agent] upload retention removed ${n} old files`);
      })
      .catch((e: any) =>
        console.error(`[xeem-agent] upload retention: ${String(e?.message ?? e)}`),
      );
  };
  const timer = setInterval(run, 6 * 3600_000);
  timer.unref?.();
}

const port = config.port;
export const ready = initCheckpointer();
const isMain = process.argv[1]
  ? resolve(process.argv[1]) === fileURLToPath(import.meta.url)
  : false;
if (isMain) {
  (async () => {
    // Production must use R2 object storage, never local disk.
    try {
      assertStorageReadyForEnv(process.env.ENV ?? "development", r2Configured());
    } catch (e: any) {
      console.error(`[xeem-agent] ${String(e?.message ?? e)}`);
      process.exit(1);
    }
    await ready;
    startUploadRetention();
    app.listen(port, () => {
      console.log(
        `[xeem-agent] listening on ${port}, model=${config.model}, judge=${judgeSpec()} ready=${judgeReady()}, storage=${storageBackend()}, api=${config.apiUrl}`,
      );
    });
  })();
}
export default app;
