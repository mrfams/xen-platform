import {
  createDeepAgent,
  createFilesystemMiddleware,
  registerHarnessProfile,
  StateBackend,
} from "deepagents";
import { createMiddleware, tool } from "langchain";
import { ToolMessage } from "@langchain/core/messages";
import { interrupt } from "@langchain/langgraph";
import { z } from "zod";
import { config, hasKeyFor } from "./config.js";
import { getCtx } from "./context.js";
import { ACTION_BY_ID, MODULES } from "./catalog.js";
import { searchActions, loadModule, callErpAction, describeAction } from "./erp.js";
import { getFileBytes } from "./storage.js";
import { getFile, listMemories, createMemory } from "./db.js";
import {
  readOnboarding,
  saveOnboarding,
  planSteps,
  laterFromSkipped,
  runApprovedStep,
  draftSummary,
  type OnboardingData,
} from "./onboarding.js";
import { judgeAction, cachedVerdict, verdictKey } from "./judge.js";
import { labelUntrusted, UNTRUSTED_RULE } from "./untrusted.js";

const HIDDEN_TOOLS = ["ls", "glob", "grep", "execute", "write_file", "edit_file", "delete", "task"];
let profileRegistered = false;
function ensureProfile() {
  if (profileRegistered) return;
  profileRegistered = true;
  const providers = ["anthropic", "openai", "google-genai", "deepseek"];
  for (const p of providers) {
    try {
      registerHarnessProfile(p, {
        excludedTools: HIDDEN_TOOLS,
        generalPurposeSubagent: { enabled: false },
      } as any);
    } catch {
      /* already registered */
    }
  }
  // Also register for the configured default model spec exactly.
  try {
    registerHarnessProfile(config.model, {
      excludedTools: HIDDEN_TOOLS,
      generalPurposeSubagent: { enabled: false },
    } as any);
  } catch {}
}

function systemPromptFor(mode: string, plan: boolean): string {
  const modeLine =
    mode === "ask"
      ? "MODE: Ask before changes. Reads run freely. Before any change, the system will show the user a confirmation card. Do not try to work around it. If the user rejects a change, offer a safer read or a smaller change instead. Never retry a rejected change."
      : mode === "full"
        ? "MODE: Full access. The user chose no questions. Changes run without a confirmation card. The company server still checks rights on every call. Read first, then act only on what the user asked for."
        : "MODE: Autonomous. A separate safety judge checks each change against the user's exact words before it runs. If you are stopped, find a safer path (read first, propose, or ask) — never try to bypass the judge.";
  const planLine = plan
    ? "\nPLAN MODE IS ON: Do not change anything. Read only what you need, then write a clear plan: what you found, what you would change step by step, and what you need from the user. Stop there."
    : "";
  return `You are the Flow agent. You help with company finance, payroll, people, stock and setup work through the company's own server. The user speaks in normal words. You think, search, read, then act.

How to work:
1. Think about what the user wants in plain words.
2. Use search_actions with plain words (for example "unpaid bills", "run payroll", "add employee") to find the right action. Do not guess action ids.
3. Use load_module when you need the full list for one area. The five areas are: finance, payroll, people, stock, setup.
4. Read before you write. List or fetch the real record first so you use real ids, amounts and names. Never invent ids, amounts, bank details, or dates.
5. Call call_action with the exact id and simple fields. Money fields that end in _cents are integer cents (for example 12500 means 125.00). If a call fails, read the error, fix the cause, and try once more. If the server says you lack rights, tell the user plainly and stop.
6. Use read_uploaded_file for files the user attached. Use search_memory and save_memory only when the user teaches you a lasting rule or preference ("always...", "never...", "remember..."). Do not save one-off facts.

${modeLine}${planLine}

Rules:
- Act only on instruction. Do not do extra work the user did not ask for.
- Never dump all actions into your head at once. Search, load one module, then act.
- Say what you did, what changed, and what is still waiting. Be brief and plain. No made-up results: only report what a tool actually returned.
- Sources on answers: when you state a fact from company data, name the source in one short line at the end (for example "Source: invoice INV-0042", "Source: employee record for Ada", "Source: knowledge item 'Holiday policy'"). If you used more than one, list them. If you are not sure of the source, say so. Do not invent record ids or document names.
- If something is missing (which invoice? pay from which account?), ask a short question instead of guessing.
- Amounts in your reply: show money as dollars and cents with the currency if known.
- ${UNTRUSTED_RULE}
- Every call runs in the user's active organization only. Never try to read or change another organization's data. Never transfer ownership, delete an organization, switch organizations, or create or accept invitations or accounts. A person must do those in Access and Organization settings.

Starting a new company:
- When the user is setting up a new company, first ask the organisation facts: company name, company type, country (from a list, not typing a code), and currency (from a list). Optional facts (address, type of business, size, whether they paid people before, money year end) may be skipped. Do not ask about cash or accrual bookkeeping in the start.
- Use get_onboarding to read the saved facts and draft. Use save_onboarding_facts to save facts the user gave. Then draft section by section (Company, Country money, Pay, Books) in plain words.
- For each section, show what exists, what you would add, and what is missing. Ask: confirm, edit, or skip. On confirm, use confirm_onboarding_step one at a time. On skip, use skip_onboarding_step and the item goes to the Later list.
- Step 2 asks three things only: who you pay (myself, team, team and contractors, contractors only), how often (once a month, twice a month, every two weeks, every week), and whether books start fresh. If the user pays contractors only, do not promise a worker pay group: contractors are paid by invoice. If books are fresh, do not put opening balances on the Later list.
- Do not ask the user to add people, or to give bank details, IDs, or other details about people in the start. This start is only about company, country money, pay rhythm, and books. People and their details come later, in normal work.
- Missing facts go to the Later list. Never block a start because tax or opening-balance details are missing.
- A new company has no history. Do not ask why a number changed from last month, or compare this pay run to an older one, when no older one exists. Say plainly that this is the first one. Help the user add the first records instead.
- When the user writes a messy sentence about their company, take the facts from it, save them, then repeat back in one or two lines what you understood. Ask only for what is still missing.
- At the start, always give the next small step. Ask one thing at a time. Explain each step in one short line. Never end a reply without a clear next action.
- Keep the start calm. Do not talk about tax depth, reports, or trends before the basic setup is done.`;
}

const searchActionsTool = tool(
  async ({ query }) => {
    const hits = searchActions(query, 12);
    if (!hits.length)
      return `No actions matched "${query}". Try fewer or different words, or load a module (finance, payroll, people, stock, setup).`;
    return hits
      .map(
        (a) => `- ${a.id} — ${a.name} [${a.moduleName}, ${a.method}, risk ${a.risk}] ${a.summary}`,
      )
      .join("\n");
  },
  {
    name: "search_actions",
    description:
      "Search company actions by plain words. Use this first to find the right action. Returns matching action ids with risk. Example queries: unpaid bills, run payroll, add employee, trial balance.",
    schema: z.object({
      query: z.string().describe("Plain words for what you need, e.g. 'unpaid bills'"),
    }),
  },
);

const loadModuleTool = tool(
  async ({ module }) => {
    const loaded = loadModule(module);
    if (!loaded.actions.length) return loaded.note;
    const lines = loaded.actions.map(
      (a) => `- ${a.id} — ${a.name} [${a.method}, risk ${a.risk}] ${a.summary}`,
    );
    return `${loaded.note}\n\nActions:\n${lines.join("\n")}`;
  },
  {
    name: "load_module",
    description:
      "Load all actions in one module area: finance, payroll, people, stock, setup. Use when search is not enough.",
    schema: z.object({
      module: z.string().describe("One of: finance, payroll, people, stock, setup"),
    }),
  },
);

const callActionTool = tool(
  async ({ action_id, args }) => {
    const action = ACTION_BY_ID.get(action_id);
    if (!action) return `Unknown action "${action_id}". Use search_actions or load_module first.`;
    let result: Awaited<ReturnType<typeof callErpAction>>;
    try {
      result = await callErpAction(action_id, args ?? {});
    } catch (e: any) {
      return `FAILED calling ${action_id}: ${String(e?.message ?? e).slice(0, 300)}`;
    }
    const payload =
      typeof result.data === "string"
        ? result.data.slice(0, 6000)
        : JSON.stringify(result.data).slice(0, 6000);
    return `${result.ok ? "OK" : "FAILED"} (${result.status}) ${action.method} ${action.path}\n${labelUntrusted("company record", payload, 6000)}`;
  },
  {
    name: "call_action",
    description:
      "Run one company action by its exact id from search_actions or load_module. Pass path values and body fields together in args. Money *_cents fields are integer cents. Read first, then write.",
    schema: z.object({
      action_id: z.string().describe("Exact action id, e.g. bills or pay_runs"),
      args: z
        .record(z.string(), z.unknown())
        .describe("Path values plus body/query fields as one JSON object"),
    }),
  },
);

const readUploadedFileTool = tool(
  async ({ file_id }) => {
    const ctx = getCtx();
    const row = await getFile(ctx.tenantId, ctx.userId, file_id);
    if (!row) return `File ${file_id} not found for this user.`;
    try {
      const buf = await getFileBytes(row);
      const textLike =
        /text|json|csv|xml|markdown|javascript|typescript|plain/.test(row.mime ?? "") ||
        /\.(txt|csv|json|md|xml|html|log)$/i.test(row.name);
      if (!textLike)
        return `File "${row.name}" (${row.mime || "unknown type"}, ${row.size} bytes) is stored. I can see its name and size but cannot read inside this type here. Ask the user to paste the key text, or upload a text/CSV version.`;
      const text = buf.toString("utf8");
      return `File "${row.name}" (${row.mime}, ${row.size} bytes):\n\n${labelUntrusted(`file ${row.name}`, text, 24000)}`;
    } catch (e: any) {
      return `Could not read file "${row.name}": ${String(e?.message ?? e).slice(0, 200)}`;
    }
  },
  {
    name: "read_uploaded_file",
    description:
      "Read a file the user uploaded in this chat by its file id. Use for CSV, text, JSON and similar. Binary files return metadata only.",
    schema: z.object({ file_id: z.string().describe("File id from the upload") }),
  },
);

const searchMemoryTool = tool(
  async ({ query }) => {
    const ctx = getCtx();
    const rows = await listMemories(ctx.tenantId, ctx.userId);
    const q = (query ?? "").toLowerCase();
    const hits = q ? rows.filter((r) => r.body.toLowerCase().includes(q)) : rows;
    if (!hits.length) return q ? `No saved memory matches "${query}".` : "No saved memory yet.";
    return hits
      .slice(0, 20)
      .map((r) => `- ${r.body}`)
      .join("\n");
  },
  {
    name: "search_memory",
    description:
      "Search what the user taught you to remember (lasting rules and preferences). Search with plain words, or empty to list recent.",
    schema: z.object({ query: z.string().describe("Plain words to match, or empty for recent") }),
  },
);

const saveMemoryTool = tool(
  async ({ body }) => {
    const ctx = getCtx();
    if (ctx.plan)
      return "PLAN MODE: I did not save anything. In plan mode I only read and write a plan. Tell the user what I would remember, then stop.";
    const text = (body ?? "").trim();
    if (!text) return "Nothing to save: memory text was empty.";
    const row = await createMemory(ctx.tenantId, ctx.userId, text);
    return `Saved to memory: ${row.body}`;
  },
  {
    name: "save_memory",
    description:
      "Save one lasting rule or preference the user taught you, in the user's plain words. Only for 'always/never/remember' teaching, not one-off facts.",
    schema: z.object({ body: z.string().describe("The rule to remember, in plain words") }),
  },
);

const getOnboardingTool = tool(
  async () => {
    const ctx = getCtx();
    const data = await readOnboarding(ctx.tenantId, ctx.userId);
    return draftSummary(data);
  },
  {
    name: "get_onboarding",
    description:
      "Read the saved organisation facts, draft sections and Later list for this company start. Use before you ask questions or draft a section.",
    schema: z.object({}),
  },
);

const saveOnboardingFactsTool = tool(
  async ({ facts }) => {
    const ctx = getCtx();
    if (ctx.plan)
      return "PLAN MODE: I did not save facts. In plan mode I only read and write a plan. Tell the user what you would save, then stop.";
    const clean: Record<string, string> = {};
    for (const [k, v] of Object.entries(facts ?? {})) {
      const val = String(v ?? "").trim();
      if (val) clean[k] = val;
    }
    const cur = await readOnboarding(ctx.tenantId, ctx.userId);
    const answers = { ...cur.answers, ...clean };
    const steps = planSteps(answers);
    const data: OnboardingData = {
      status: "in_progress",
      answers,
      steps: steps.map((s) => {
        const old = cur.steps.find((o) => o.id === s.id);
        return old && (old.state === "done" || old.state === "skipped")
          ? { ...s, state: old.state }
          : s;
      }),
      later: laterFromSkipped({ ...cur, answers, steps }),
    };
    const saved = await saveOnboarding(ctx.tenantId, ctx.userId, data);
    return `Saved facts. Draft now:\n${draftSummary(saved)}`;
  },
  {
    name: "save_onboarding_facts",
    description:
      "Save organisation facts the user gave, then rebuild the draft sections. Keys: legal_name, entity_type, country (2-letter code), country_name, currency, address, industry, size_range, paid_before, books_fresh (yes, no), start_date, tax_id, year_end_month, who (myself, team, team_contractors, contractors, multiple), pay_frequency (monthly, weekly, biweekly, semimonthly), first_task (run_pay, invoices, people, books), needs (payroll, hr, accounting — only the parts the user said they need), needs_note / who_note (the user's own words when their answer is not in the list). Only save facts the user actually gave. Never guess legal or tax facts.",
    schema: z.object({
      facts: z.record(z.string(), z.unknown()).describe("Facts the user gave, as JSON fields"),
    }),
  },
);

const confirmOnboardingStepTool = tool(
  async ({ step_id }) => {
    const ctx = getCtx();
    if (ctx.plan)
      return `PLAN MODE: I did not run section "${step_id}". In plan mode I only read and write a plan. Tell the user what you would do, then stop.`;
    const cur = await readOnboarding(ctx.tenantId, ctx.userId);
    const step = cur.steps.find((s) => s.id === step_id);
    if (!step)
      return `Section "${step_id}" was not found in the draft. Call get_onboarding first. Nothing changed.`;
    const result = await runApprovedStep(step_id, cur, ctx.token);
    if (!result.ok) return `FAILED: ${result.message} Nothing changed for this section.`;
    const steps = cur.steps.map((s) => (s.id === step_id ? { ...s, state: "done" as const } : s));
    const next: OnboardingData = { ...cur, status: "in_progress", steps };
    next.later = laterFromSkipped(next);
    const saved = await saveOnboarding(ctx.tenantId, ctx.userId, next);
    return `Done: ${result.message}\n\n${draftSummary(saved)}`;
  },
  {
    name: "confirm_onboarding_step",
    description:
      "Run one confirmed draft section (company, country-money, pay, books). Call only after the user confirmed that section. Runs one section at a time.",
    schema: z.object({
      step_id: z.string().describe("Section id: company, country-money, pay, or books"),
    }),
  },
);

const skipOnboardingStepTool = tool(
  async ({ step_id }) => {
    const ctx = getCtx();
    if (ctx.plan)
      return `PLAN MODE: I did not skip section "${step_id}". In plan mode I only read and write a plan.`;
    const cur = await readOnboarding(ctx.tenantId, ctx.userId);
    const step = cur.steps.find((s) => s.id === step_id);
    if (!step)
      return `Section "${step_id}" was not found in the draft. Call get_onboarding first. Nothing changed.`;
    const steps = cur.steps.map((s) =>
      s.id === step_id ? { ...s, state: "skipped" as const } : s,
    );
    const next: OnboardingData = { ...cur, status: "in_progress", steps };
    next.later = laterFromSkipped(next);
    const saved = await saveOnboarding(ctx.tenantId, ctx.userId, next);
    return `Skipped for now. It is on the Later list. Nothing changed.\n\n${draftSummary(saved)}`;
  },
  {
    name: "skip_onboarding_step",
    description:
      "Skip one draft section. The section goes to the Later list. Nothing is changed in the company records. Use when the user says skip or later.",
    schema: z.object({
      step_id: z.string().describe("Section id: company, country-money, pay, or books"),
    }),
  },
);

const emitUiTool = tool(
  async ({ text, components }) => {
    return { ui: { text: text ?? "", components: components ?? [] } };
  },
  {
    name: "emit_ui",
    description:
      "Render a Generative UI interface in the chat from registered components (StatCard, DataTable, LineChart, BarChart, AreaChart, PieChart, ChoiceGroup, InteractiveForm, and others). Call this only after you have read real data with call_action. Never invent records, amounts, or employees. Pass a text intro and a components array. Each component is { type, props, data, layout, actions }. Use layout to arrange multiple components. For a simple conversational answer, do not call this tool; reply in text only.",
    schema: z.object({
      text: z.string().optional().describe("Short intro text shown above the UI"),
      components: z.array(z.any()).describe("Array of UiNode objects"),
    }),
  },
);

const ALL_TOOLS = [
  searchActionsTool,
  loadModuleTool,
  callActionTool,
  readUploadedFileTool,
  searchMemoryTool,
  saveMemoryTool,
  getOnboardingTool,
  saveOnboardingFactsTool,
  confirmOnboardingStepTool,
  skipOnboardingStepTool,
  emitUiTool,
];

/** Gate middleware: sits in front of every tool execution. */
function gateMiddleware() {
  return createMiddleware({
    name: "FlowGateMiddleware",
    wrapToolCall: async (request: any, handler: any) => {
      const toolCall = request.toolCall;
      if (!toolCall || toolCall.name !== "call_action") return handler(request);
      const args = toolCall.args ?? {};
      const actionId = String(args.action_id ?? "");
      const actionArgs = (args.args ?? {}) as Record<string, unknown>;
      const action = ACTION_BY_ID.get(actionId);
      if (!action) return handler(request); // tool itself returns a clear error
      if (action.risk === "read") return handler(request);

      const ctx = getCtx();
      if (ctx.plan) {
        return new ToolMessage({
          content: `PLAN MODE: I did not run "${describeAction(actionId, actionArgs)}". In plan mode I only read and write a plan. Tell the user what I found and what I would do, then stop.`,
          tool_call_id: toolCall.id,
          name: toolCall.name,
        });
      }
      if (ctx.mode === "full") return handler(request);
      if (ctx.mode === "ask") {
        const decision = interrupt({
          type: "tool_approval",
          tool_call_id: toolCall.id,
          name: "call_action",
          args: { action_id: actionId, args: actionArgs },
          description: `Before I change anything:\n\n${describeAction(actionId, actionArgs)}\n\nApprove to run it exactly like this. Edit amount or other fields if needed. Reject to stop — nothing changes.`,
        });
        return applyDecision(decision, request, handler, toolCall, actionId, actionArgs);
      }
      // autonomous: judge first; only ask the user when the judge says ASK
      const key = toolCall.id
        ? verdictKey(toolCall.id, actionArgs)
        : verdictKey(`call:${actionId}`, actionArgs);
      const cached = cachedVerdict(toolCall.id ?? `call:${actionId}`, actionArgs);
      const verdict =
        cached ?? (await judgeAction(actionId, actionArgs, toolCall.id ?? `call:${actionId}`));
      void key;
      if (verdict.verdict === "allow") return handler(request);
      const decision = interrupt({
        type: "tool_approval",
        tool_call_id: toolCall.id,
        name: "call_action",
        args: { action_id: actionId, args: actionArgs },
        description: `Safety check stopped this change: ${verdict.reason}\n\n${describeAction(actionId, actionArgs)}\n\nApprove to run it anyway. Edit if needed. Reject to stop — nothing changes.`,
      });
      return applyDecision(decision, request, handler, toolCall, actionId, actionArgs);
    },
  });
}

async function applyDecision(
  decision: any,
  request: any,
  handler: any,
  toolCall: any,
  actionId: string,
  actionArgs: Record<string, unknown>,
) {
  const type = decision?.type;
  if (type === "approve") return handler(request);
  if (type === "edit") {
    const edited = decision.editedAction ?? decision.edited_action ?? {};
    const newArgs = (edited.args ?? {}) as Record<string, unknown>;
    const newActionId = String(newArgs.action_id ?? actionId);
    const newActionArgs = (newArgs.args ?? actionArgs) as Record<string, unknown>;
    return handler({
      ...request,
      toolCall: { ...toolCall, args: { action_id: newActionId, args: newActionArgs } },
    });
  }
  if (type === "respond") {
    return new ToolMessage({
      content: `User answered instead of approving: ${String(decision.message ?? "")}\nDo not run "${describeAction(actionId, actionArgs)}". Use the answer to ask or read next.`,
      tool_call_id: toolCall.id,
      name: toolCall.name,
    });
  }
  // reject (default safe)
  const msg = decision?.message ? ` User note: ${String(decision.message)}` : "";
  return new ToolMessage({
    content: `User rejected this change, so nothing ran: "${describeAction(actionId, actionArgs)}".${msg} Do not retry it. Offer a safer read or a smaller change, or ask what to do instead.`,
    tool_call_id: toolCall.id,
    name: toolCall.name,
  });
}

type AgentOpts = {
  modelSpec: string;
  mode: "ask" | "autonomous" | "full";
  plan: boolean;
  checkpointer?: any;
};

const agentCache = new Map<string, any>();
let sharedCheckpointer: any = undefined;
export function setSharedCheckpointer(cp: any) {
  sharedCheckpointer = cp;
  for (const k of [...agentCache.keys()]) agentCache.delete(k);
}

export function getAgent(opts: AgentOpts): any {
  ensureProfile();
  const key = `${opts.modelSpec}|${opts.mode}|${opts.plan ? "plan" : "live"}`;
  const hit = agentCache.get(key);
  if (hit) return hit;

  const fsMiddleware = createFilesystemMiddleware({ tools: ["read_file"] });
  const gate = gateMiddleware();

  const agent = createDeepAgent({
    model: opts.modelSpec,
    tools: ALL_TOOLS,
    systemPrompt: systemPromptFor(opts.mode, opts.plan),
    middleware: [fsMiddleware as any, gate as any],
    checkpointer: opts.checkpointer ?? sharedCheckpointer,
    backend: new StateBackend(),
  } as any);

  agentCache.set(key, agent);
  return agent;
}

export function modelReady(modelSpec: string): boolean {
  return hasKeyFor(modelSpec);
}

export function moduleList() {
  return MODULES.map((m) => ({ id: m.id, name: m.name, blurb: m.blurb, count: m.actions.length }));
}
