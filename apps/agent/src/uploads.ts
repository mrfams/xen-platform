// Upload validation (item 3.9). Runs before a file is written to storage.
// Blocks dangerous file types, oversize files, and the EICAR test virus.
import { r2Configured } from "./config.js";

export const MAX_UPLOAD_BYTES = 25 * 1024 * 1024;

// File types Flow accepts for chat attachments (invoices, statements, lists,
// images, documents). Anything else is refused with a plain message.
const ALLOWED_MIME = new Set([
  "application/pdf",
  "text/plain",
  "text/csv",
  "text/markdown",
  "application/json",
  "application/xml",
  "text/xml",
  "image/png",
  "image/jpeg",
  "image/gif",
  "image/webp",
  "application/zip",
  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
  "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
  "application/vnd.openxmlformats-officedocument.presentationml.presentation",
  "application/msword",
  "application/vnd.ms-excel",
  "application/octet-stream",
]);

// Extensions that are never accepted, even if the declared MIME looks safe.
const BLOCKED_EXT = new Set([
  "html",
  "htm",
  "xhtml",
  "svg",
  "js",
  "mjs",
  "cjs",
  "ts",
  "jsx",
  "tsx",
  "php",
  "phtml",
  "jsp",
  "asp",
  "aspx",
  "exe",
  "dll",
  "msi",
  "bat",
  "cmd",
  "com",
  "scr",
  "ps1",
  "sh",
  "bash",
  "vbs",
  "wsf",
  "jar",
  "apk",
  "dmg",
  "iso",
  "scr",
  "hta",
  "lnk",
  "reg",
]);

// Could not read a raw EICAR literal here, so build the marker at runtime.
const EICAR_MARKER = [
  "EICAR-STANDARD-ANTIVIRUS-TEST-FILE",
  "X5O!P%@AP[4",
  "\\PZX54(P^)7CC)7}",
].join("");

export type UploadCheck =
  { ok: true } | { ok: false; reason: "size" | "type" | "virus" | "scanner" };

function extensionOf(name: string): string {
  const base = name.toLowerCase().split(/[\\/]/).pop() ?? "";
  const idx = base.lastIndexOf(".");
  return idx > 0 ? base.slice(idx + 1) : "";
}

export function validateUpload(input: {
  name: string;
  mime: string;
  buffer: Buffer;
  size?: number;
}): UploadCheck {
  const size = input.size ?? input.buffer.length;
  if (size <= 0 || size > MAX_UPLOAD_BYTES || input.buffer.length > MAX_UPLOAD_BYTES) {
    return { ok: false, reason: "size" };
  }
  const ext = extensionOf(input.name || "");
  if (ext && BLOCKED_EXT.has(ext)) {
    return { ok: false, reason: "type" };
  }
  const mime = (input.mime || "").toLowerCase().split(";")[0].trim();
  if (mime && !ALLOWED_MIME.has(mime)) {
    return { ok: false, reason: "type" };
  }
  // Virus test signature anywhere in the first 1 MiB (EICAR is tiny).
  const head = input.buffer
    .subarray(0, Math.min(input.buffer.length, 1024 * 1024))
    .toString("latin1");
  if (head.includes(EICAR_MARKER) || head.includes("EICAR-STANDARD-ANTIVIRUS-TEST-FILE")) {
    return { ok: false, reason: "virus" };
  }
  return { ok: true };
}

export function uploadErrorMessage(reason: "size" | "type" | "virus" | "scanner"): string {
  if (reason === "size") return "That file is too large. The limit is 25 MB.";
  if (reason === "virus") return "The file did not pass the safety check.";
  if (reason === "scanner")
    return "The virus scan is not available right now. Try again in a moment.";
  return "That file type is not allowed. Use PDF, image, CSV, text, Office, or ZIP files.";
}

// validateFileMeta checks name, type and size without the bytes (used before
// a direct-to-storage upload URL is signed).
export function validateFileMeta(input: { name: string; mime: string; size: number }): UploadCheck {
  if (!Number.isFinite(input.size) || input.size <= 0 || input.size > MAX_UPLOAD_BYTES) {
    return { ok: false, reason: "size" };
  }
  const ext = extensionOf(input.name || "");
  if (ext && BLOCKED_EXT.has(ext)) return { ok: false, reason: "type" };
  const mime = (input.mime || "").toLowerCase().split(";")[0].trim();
  if (mime && !ALLOWED_MIME.has(mime)) return { ok: false, reason: "type" };
  return { ok: true };
}

// Virus scanner hook (item 3.9). When FLOW_AV_SCANNER_URL is set, every
// upload is sent to that scanner before it is stored or registered. The
// scanner returns HTTP 200 with {"clean":true|false}. Any scanner error is
// treated as a failure (fail closed) so an unscanned file is never kept.
// Without the URL, only the built-in EICAR check runs.
export async function scanWithHook(buffer: Buffer): Promise<UploadCheck> {
  const url = (process.env.FLOW_AV_SCANNER_URL ?? "").trim();
  if (!url) return { ok: true };
  try {
    const ctrl = new AbortController();
    const timer = setTimeout(() => ctrl.abort(), 15000);
    const headers: Record<string, string> = { "Content-Type": "application/octet-stream" };
    const token = (process.env.FLOW_AV_SCANNER_TOKEN ?? "").trim();
    if (token) headers.Authorization = `Bearer ${token}`;
    const res = await fetch(url, { method: "POST", headers, body: buffer, signal: ctrl.signal });
    clearTimeout(timer);
    if (!res.ok) return { ok: false, reason: "scanner" };
    const raw = await res.text();
    if (!raw.trim()) return { ok: true }; // 204/200 with empty body = clean
    let parsed: { clean?: boolean };
    try {
      parsed = JSON.parse(raw) as { clean?: boolean };
    } catch {
      return { ok: false, reason: "scanner" };
    }
    if (parsed.clean === true) return { ok: true };
    if (parsed.clean === false) return { ok: false, reason: "virus" };
    return { ok: false, reason: "scanner" };
  } catch {
    return { ok: false, reason: "scanner" };
  }
}

// Production must use R2, never local disk. Throws in production when R2 is
// not configured so the service fails closed at startup.
export function assertStorageReadyForEnv(env: string, configured: boolean): void {
  if (env === "production" && !configured) {
    throw new Error(
      "R2 storage is required in production (R2_ACCOUNT_ID, R2_ACCESS_KEY_ID, R2_SECRET_ACCESS_KEY, R2_BUCKET)",
    );
  }
}

export function storageReadyForThisEnv(): boolean {
  try {
    assertStorageReadyForEnv(process.env.ENV ?? "development", r2Configured());
    return true;
  } catch {
    return false;
  }
}
