import { initChatModel } from "langchain";
import { HumanMessage, SystemMessage } from "@langchain/core/messages";
import { config, judgeSpec, judgeReady } from "./config.js";
import { getCtx } from "./context.js";
import { describeAction } from "./erp.js";
import { recordJudgeEvent } from "./observability.js";

export type JudgeVerdict = { verdict: "allow" | "ask"; reason: string };

const cache = new Map<string, JudgeVerdict>();

function hashArgs(args: Record<string, unknown>): string {
  const stable = (v: unknown): unknown => {
    if (Array.isArray(v)) return v.map(stable);
    if (v && typeof v === "object") {
      const out: Record<string, unknown> = {};
      for (const k of Object.keys(v as Record<string, unknown>).sort())
        out[k] = stable((v as Record<string, unknown>)[k]);
      return out;
    }
    return v;
  };
  const s = JSON.stringify(stable(args ?? {}));
  let h = 5381;
  for (let i = 0; i < s.length; i++) h = ((h << 5) + h + s.charCodeAt(i)) | 0;
  return String(h);
}

export function verdictKey(toolCallId: string, args: Record<string, unknown>): string {
  return `${toolCallId}|${hashArgs(args)}`;
}

const SYSTEM = `You are a safety judge for an ERP assistant. You see ONLY:
1) the user's exact words, and
2) a plain description of one proposed action with real amounts and names.

You do NOT see the assistant's reasoning or any tool results. Decide only from those two things.

Reply with exactly one line:
ALLOW <short reason>  — if the user's words clearly asked for this action, on this target, with these amounts.
ASK <short reason>    — if the target, amount, or action was guessed or inferred, vague, or not clearly asked for.

Rules:
- If the user clearly asked for it, ALLOW. Do not be cautious about things the user plainly wanted.
- If the assistant guessed who, which record, or how much, ASK.
- Never ALLOW a payment, posting, approval, deletion, or bank-detail change the user did not clearly ask for.
- Read-only actions never reach you.

Output nothing else. One line only.`;

let judgeModel: any = null;
let judgeSpecUsed = "";

async function getJudge() {
  const spec = judgeSpec();
  if (!judgeReady()) return null;
  if (!judgeModel || judgeSpecUsed !== spec) {
    judgeModel = await initChatModel(spec);
    judgeSpecUsed = spec;
  }
  return judgeModel;
}

export async function judgeAction(
  actionId: string,
  args: Record<string, unknown>,
  toolCallId: string,
): Promise<JudgeVerdict> {
  const ctx = getCtx();
  const key = verdictKey(toolCallId, args);
  const hit = cache.get(key);
  if (hit) return hit;
  const startedAt = Date.now();
  const plain = describeAction(actionId, args);
  let verdict: JudgeVerdict;
  try {
    const model = await getJudge();
    if (!model) {
      verdict = {
        verdict: "ask",
        reason:
          "No safety judge is configured on the server, so this change needs your approval here.",
      };
    } else {
      const out = await model.invoke([
        new SystemMessage(SYSTEM),
        new HumanMessage(
          `USER SAID:\n${ctx.userText.slice(0, 4000)}\n\nPROPOSED ACTION:\n${plain}\n\nReply ALLOW or ASK with a short reason.`,
        ),
      ]);
      const text =
        typeof out?.content === "string" ? out.content : JSON.stringify(out?.content ?? "");
      const line = text.trim().split(/\r?\n/).find(Boolean) ?? "";
      if (/^ALLOW\b/i.test(line))
        verdict = {
          verdict: "allow",
          reason: line.replace(/^ALLOW\s*/i, "").trim() || "You clearly asked for this.",
        };
      else if (/^ASK\b/i.test(line))
        verdict = {
          verdict: "ask",
          reason: line.replace(/^ASK\s*/i, "").trim() || "This needs your check first.",
        };
      else
        verdict = {
          verdict: "ask",
          reason: "The safety judge was not clear, so this needs your approval here.",
        };
      void config;
    }
  } catch {
    verdict = {
      verdict: "ask",
      reason: "The safety judge could not run, so this needs your approval here.",
    };
  }
  if (cache.size > 500) cache.delete(cache.keys().next().value as string);
  cache.set(key, verdict);
  void recordJudgeEvent({
    verdict: verdict.verdict,
    cached: false,
    durationMs: Date.now() - startedAt,
    model: judgeSpec(),
    tenantId: ctx.tenantId,
  });
  return verdict;
}

export function cachedVerdict(
  toolCallId: string,
  args: Record<string, unknown>,
): JudgeVerdict | undefined {
  return cache.get(verdictKey(toolCallId, args));
}
