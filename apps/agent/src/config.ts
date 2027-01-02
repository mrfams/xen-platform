import { readFileSync, existsSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

function loadDotEnv(): void {
  // Walk up from this file looking for ../../../../.env (repo root).
  let dir = dirname(fileURLToPath(import.meta.url));
  for (let i = 0; i < 8; i++) {
    const candidate = resolve(dir, ".env");
    if (existsSync(candidate)) {
      try {
        const text = readFileSync(candidate, "utf8");
        for (const line of text.split(/\r?\n/)) {
          const m = line.match(/^\s*([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.*)?\s*$/);
          if (!m) continue;
          const key = m[1];
          let val = (m[2] ?? "").trim();
          if (val.startsWith('"') && val.endsWith('"')) val = val.slice(1, -1);
          if (process.env[key] === undefined) process.env[key] = val;
        }
      } catch {
        /* ignore */
      }
      return;
    }
    const parent = dirname(dir);
    if (parent === dir) break;
    dir = parent;
  }
}
loadDotEnv();

// Legacy compatibility: read old FLOW_* names when XEEM_* is not set yet.
for (const k of Object.keys(process.env)) {
  if (k.startsWith("FLOW_") && process.env["XEEM_" + k.slice(5)] === undefined) {
    process.env["XEEM_" + k.slice(5)] = process.env[k];
  }
}

export const config = {
  port: Number(process.env.AGENT_PORT ?? 8199),
  apiUrl: (process.env.XEEM_API_URL ?? "http://localhost:8080").replace(/\/$/, ""),
  databaseUrl: process.env.DATABASE_URL ?? "",
  model: process.env.XEEM_MODEL ?? "anthropic:claude-sonnet-4-6",
  judgeModel: process.env.XEEM_JUDGE_MODEL ?? "",
  webOrigin: process.env.WEB_ORIGIN ?? "http://localhost:3000",
  agentUrl: process.env.NEXT_PUBLIC_AGENT_URL ?? "",
  r2: {
    accountId: process.env.R2_ACCOUNT_ID ?? "",
    accessKeyId: process.env.R2_ACCESS_KEY_ID ?? "",
    secretAccessKey: process.env.R2_SECRET_ACCESS_KEY ?? "",
    bucket: process.env.R2_BUCKET ?? "",
  },
};

export function configuredProviders(): string[] {
  const out: string[] = [];
  if (process.env.ANTHROPIC_API_KEY) out.push("anthropic");
  if (process.env.OPENAI_API_KEY) out.push("openai");
  if (process.env.GOOGLE_API_KEY) out.push("google-genai");
  if (process.env.DEEPSEEK_API_KEY) out.push("deepseek");
  return out;
}

export function providerOf(modelSpec: string): string {
  return modelSpec.split(":")[0] ?? "";
}

export function hasKeyFor(modelSpec: string): boolean {
  const key = process.env[providerEnvName(providerOf(modelSpec))];
  return Boolean(key && key.trim());
}

export function providerEnvName(provider: string): string {
  switch (provider) {
    case "anthropic":
      return "ANTHROPIC_API_KEY";
    case "openai":
      return "OPENAI_API_KEY";
    case "google-genai":
      return "GOOGLE_API_KEY";
    case "deepseek":
      return "DEEPSEEK_API_KEY";
    default:
      return `${provider.toUpperCase()}_API_KEY`;
  }
}

export function r2Configured(): boolean {
  const r = config.r2;
  return Boolean(r.accountId && r.accessKeyId && r.secretAccessKey && r.bucket);
}

export function judgeSpec(): string {
  return config.judgeModel || config.model;
}

export function judgeReady(): boolean {
  return hasKeyFor(judgeSpec());
}
