import { appendFileSync, mkdirSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

// Full error details for the internal admin platform.
// Users never see these. They only see a short action ("Please sign in again.").
const here = dirname(fileURLToPath(import.meta.url));
const logPath = resolve(here, "..", "data", "admin-errors.jsonl");

export function logForAdmin(entry: {
  kind: string;
  status: number;
  detail: string;
  path?: string;
  chatId?: string;
  userId?: string;
  tenantId?: string;
}): void {
  try {
    mkdirSync(dirname(logPath), { recursive: true });
    appendFileSync(
      logPath,
      JSON.stringify({ at: new Date().toISOString(), ...entry }) + "\n",
      "utf8",
    );
  } catch {
    // Logging must never break a request.
  }
}
