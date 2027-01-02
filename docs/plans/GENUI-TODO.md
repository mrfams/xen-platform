# Xeem — Generative UI (GenUI) Build Todo

Production grade. Launch grade. No toy code. No tutorial code.
This todo covers the move from text-only agent replies to a composable
Generative UI system inside Xeem. It builds on the existing chat, agent,
and backend. It does not replace them.

Standing rules from `TODO.md` still apply: business logic in Go only;
Next.js renders and calls the API; money in integer cents; every tenant
table has `tenant_id`, forced RLS, audit on mutation; a phase gate that
fails stops the next phase.

Implementation status (2026-12-26): Phases 1-14 implemented in code.
Web build (`npm run build:web`) and agent build (`npm run build` in apps/agent)
pass. Scenarios in Phase 15 were not run (no database available in this
environment). Phase 16 verification (security review, docs, demo) pending.

Owner approval was given; Phase 1 code started. The build order in
Section 5 of `docs/research/research-agentic-screens-2026-12-14.md` is
already approved. This todo turns that into an executable plan.

---

## Phase 0 — Inspect and decide (no code)

- [x] Read and confirm the existing agent chat flow end to end:
      `apps/agent/src/server.ts` (SSE events: token, tool_call,
      tool_result, pending, message, done), `apps/web/app/(app)/chat/page.tsx`,
      `apps/web/lib/api.ts` (`streamChatTurn`).
- [x] Confirm the existing card primitives that must be reused, not
      replaced: `PlanCard`, `PlanFromText` (`lib/cards.tsx`), `Steps`
      (`lib/timeline.tsx`), `ArtifactPanel` (`lib/artifact.tsx`), the
      approval ask-card in `chat/page.tsx`, file chips.
- [x] Confirm no UI library is installed yet. Search result: only
      `next`, `react`, `react-dom`. No shadcn, no CopilotKit, no AI SDK,
      no chart library, no table library. Decide install set here.
- [x] Decide on the UI library approach. Options to evaluate:
      (a) shadcn/ui (copy-in components, Tailwind-based, matches the
      "copy into your repo" model); (b) keep the current hand-written
      CSS in `xeem.css` and add only primitives. Record the decision and
      the reason in `XEEM.md`. Note: Xeem's web app does not use
      Tailwind today; adopting shadcn means adopting Tailwind. This is a
      real cost and must be an explicit decision.
- [x] Decide on charting: Recharts chosen (see Resolved decisions).
- [x] Decide on tables: TanStack Table chosen (see Resolved decisions).
- [x] Decide on forms: React Hook Form + Zod chosen (see Resolved decisions).
- [x] Decide on structured output transport. Resolved: AG-UI protocol
      (replaces the custom `ui` SSE event). GenUI payload travels as
      AG-UI events alongside text.
- [x] Decide where validation lives: frontend Zod schemas mirror a
      registry; agent must emit only registered component types.
- [x] Decide the component registry shape: a central map from component
      type string to { schema, React component, permitted actions }.
      Future modules register into this map without editing core code.
- [x] Write the decisions into `XEEM.md` and this file before any code.

Exit check 0: a written decision record exists for library, charting,
tables, forms, transport, validation, and registry. No code changed yet.

---

## Phase 1 — Foundation: primitives and design tokens

- [ ] Audit `apps/web/app/globals.css` and `xeem.css` for existing
      tokens (colors, spacing, radius, typography). Document them.
- [ ] Add the chosen UI library (shadcn or primitives) without breaking
      the existing pages. Install only what Phase 1 needs.
- [ ] Create `apps/web/lib/genui/` folder with subfolders:
      `registry/`, `schema/`, `renderer/`, `components/`, `hooks/`.
- [ ] Add a base `Card` primitive that wraps the existing card look so
      new components feel native.
- [ ] Add `cn()` helper (clsx + tailwind-merge) if Tailwind is adopted.
- [ ] Add a `Skeleton` / loading primitive.
- [ ] Add an `EmptyState` primitive.
- [ ] Add an `ErrorState` primitive (graceful fallback target).
- [ ] Add a `StatusBadge` primitive with consistent colors for
      success / warning / danger / info / neutral.
- [ ] Verify `npm run build:web` still passes after adding primitives.

Exit check 1: primitives render in a throwaway page; web build green;
no existing page visually broken (owner spot check).

---

## Phase 2 — Structured output contract (JSON schema)

- [ ] Define the GenUI response envelope type:
      `{ text?: string; components: UiNode[] }` where `UiNode` is
      `{ type, id?, props, data?, layout?, actions?, interaction? }`.
- [ ] Define `UiNode` and all sub-types in TypeScript
      (`apps/web/lib/genui/schema/types.ts`).
- [ ] Define a Zod schema for the envelope and for each component type.
      One schema file per component family.
- [ ] Define layout schemas: `vertical`, `horizontal`, `grid`
      (with `columns`), `tabs`, `accordion`. Support nesting.
- [ ] Define action schemas: `{ id, label, verb, risk, requiresConfirm,
      payload }`. Risk levels match the agent: read / change /
      destructive.
- [ ] Define interaction schemas for inputs: single select, multi select,
      custom text, dropdown, conditional fields, multi-step.
- [ ] Define a component registry descriptor type:
      `{ type, title, description, propsSchema, dataSchema, actionsSchema,
      interactionSchema, component: React.ComponentType }`.
- [ ] Add a validator function `validateUiPayload(input)` that returns
      `{ ok, data, errors }`. It must reject unknown component types,
      invalid props, and missing required data.
- [ ] Add tests for the validator: valid payload passes; unknown type
      fails; bad props fail; nested layout validates.
- [ ] Document the contract in `docs/plans/GENUI-CONTRACT.md` (short).

Exit check 2: validator tests pass; contract doc exists; no renderer yet.

---

## Phase 3 — Dynamic renderer

- [ ] Build `GenUIRenderer` component that takes a validated `UiNode[]`
      and renders each node via the registry.
- [ ] Support multiple components per response (vertical stack by default).
- [ ] Support layout nodes: vertical, horizontal, grid, tabs, accordion.
- [ ] Support responsive rendering (grid collapses on small screens).
- [ ] Support component-specific validation before render; on failure,
      render a text fallback, never a broken component.
- [ ] Support graceful fallback to plain text when the payload is missing
      or invalid. Never crash the chat.
- [ ] Add an error boundary around the renderer so one bad component
      cannot break the whole chat.
- [ ] Ensure the renderer never executes AI-generated code. It only maps
      registered type strings to registered components.
- [ ] Add a dev-only "show raw payload" toggle for debugging.

Exit check 3: renderer renders a hand-written payload with 3 different
component types in a test page; invalid payload shows fallback text.

---

## Phase 4 — Streaming and progressive render

- [ ] Add a new SSE event `ui` to the agent server
      (`apps/agent/src/server.ts`) that carries a validated UI payload.
- [ ] The frontend `streamChatTurn` handles `ui` events and calls a new
      `onUi` handler.
- [ ] Chat page stores incoming UI payloads on the assistant message
      (field `ui?: UiNode[]`) and renders them via `GenUIRenderer`.
- [ ] Progressive render: text tokens appear first; UI payload appears
      when the `ui` event arrives. Do not render a partial UI.
- [ ] Show loading state for tool execution (already have `Steps`).
      Keep it.
- [ ] Show a "thinking" state while waiting for the first token.
- [ ] Never render incomplete or invalid structured output as completed UI.
      Validate before render; on failure, keep text only and log to admin.
- [ ] Persist UI payloads in saved messages so reopening a chat shows
      the same UI. Extend the message shape in `db.ts` and `api.ts`.
- [ ] Verify `npm run build:web` and `npm run build` (agent) pass.

Exit check 4: a chat turn can stream text plus a `ui` event; the UI
renders after validation; reopening the chat shows it again.

---

## Phase 5 — Interactive input components

- [ ] Build `ChoiceGroup` component: single selection, multi selection,
      custom text ("Other"), dropdown variant.
- [ ] Build `InteractiveForm` component: text, textarea, date picker,
      number, slider, checkbox, radio group, searchable dropdown.
- [ ] Build `MultiStepForm` component with step indicator, back/next,
      per-step validation, submit.
- [ ] Build `ConditionalField` wrapper that shows/hides fields based on
      another field's value.
- [ ] All input components report their value back through a callback
      `onChange(value)` and a submit callback `onSubmit(value)`.
- [ ] On submit, the frontend sends the value back to the agent as a
      new user message (or a resume event) so the AI receives it as
      conversation context. Define the payload shape: `{ type: "ui_input",
      componentId, value }`.
- [ ] Add a confirmation dialog component (`ConfirmDialog`) with named
      verb (e.g. "Post journal", not "OK").
- [ ] Ensure inputs are accessible: keyboard navigation, focus
      management, ARIA labels.

Exit check 5: a hand-built choice group and a multi-step form work in a
test page; submitting sends a message back to chat.

---

## Phase 6 — Component library: general

Build each component as a registered GenUI component with a Zod schema.
Each must use backend data only; never compute money in the frontend.

- [ ] `StatCard` (label, value, delta, trend, status).
- [ ] `StatCardGroup` (responsive grid of StatCards).
- [ ] `DataTable` (columns, rows, sort, filter, pagination, row actions,
      empty state). Use TanStack Table if chosen.
- [ ] `ChartCard` wrapper with title, subtitle, legend.
- [ ] `LineChart`, `BarChart`, `AreaChart`, `PieChart` (Recharts if chosen).
- [ ] `Badge` / `StatusIndicator` with consistent variants.
- [ ] `Tabs`, `Accordion`, `Timeline`, `Progress`, `Carousel`.
- [ ] `Button`, `ActionMenu` (dropdown of actions with risk colors).
- [ ] `SearchableDropdown`.
- [ ] `Dialog` / `ConfirmDialog` (already in Phase 5).
- [ ] `KeyValueList` (label/value pairs).
- [ ] `EmptyState`, `ErrorState` (already in Phase 1, register them).

Exit check 6: all general components render from a validated payload in
the test page; no component computes money.

---

## Phase 7 — Component library: HR

- [ ] `EmployeeCard` (name, role, department, status, photo placeholder).
- [ ] `EmployeeDirectory` (searchable grid/list of EmployeeCards).
- [ ] `DepartmentTable`.
- [ ] `LeaveRequestCard` with status and approve/reject actions.
- [ ] `LeaveRequestTable` (bulk approval).
- [ ] `AttendanceSummary` (clocked hours, late minutes, overtime).
- [ ] `OnboardingChecklist` (steps with owner, due date, status).
- [ ] `RecruitmentSummary` (open jobs, candidates by stage).
- [ ] `HRAnalytics` (headcount, turnover, absence rate cards + chart).

Exit check 7: HR components render from backend employee/leave data;
permission-gated fields (salary) are masked when the role lacks access.

---

## Phase 8 — Component library: Payroll

- [ ] `PayrollSummary` (gross, tax, deductions, net, employer cost).
- [ ] `SalaryBreakdown` (per-element list with amounts).
- [ ] `PayrollTable` (per-employee lines for a run).
- [ ] `PayslipCard` (preview + download link).
- [ ] `TaxDeductionBreakdown`.
- [ ] `PayrollApprovalCard` (run totals, anomalies, approve/post actions).
- [ ] `PayrollPeriodSummary`.
- [ ] `PaymentBatchStatus` (batch status, counts, totals).

Exit check 8: payroll components render from real pay-run data; amounts
match the backend to the cent.

---

## Phase 9 — Component library: Accounting

- [ ] `InvoiceCard`, `InvoiceTable` (with status indicators).
- [ ] `ExpenseSummary`.
- [ ] `FinancialStatement` (trial balance / P&L / balance sheet view).
- [ ] `RevenueExpenseChart`.
- [ ] `CashFlowChart`.
- [ ] `AccountBalanceCard`.
- [ ] `TransactionTable`.
- [ ] `ReconciliationInterface` (bank lines + match actions).
- [ ] `FinancialReportSummary` (report totals + drill link).

Exit check 9: accounting components render from real journal/invoice/
bill data; reports tie to the ledger.

---

## Phase 10 — Agent integration: structured responses

- [ ] Update the agent system prompt / instructions to describe the
      available GenUI components and when to use them. The AI must
      decide which interface fits the request. Do not force UI into
      simple conversational answers.
- [ ] Add a tool or output mode that lets the agent emit a validated UI
      payload. Prefer a structured output channel (new SSE `ui` event)
      over parsing prose.
- [ ] The agent must retrieve real data via existing ERP tools before
      emitting UI. It must never invent records, amounts, or employees.
- [ ] If data is unavailable, the agent emits text only explaining so.
- [ ] Combine text + multiple components in one response (intro text,
      stat cards, chart, table, action buttons).
- [ ] Respect permissions: the agent only requests data the user can
      see; the backend enforces access. Never trust UI instructions as
      authorization.
- [ ] Add a fallback: if the agent cannot produce valid UI, it sends
      text only.

Exit check 10: for 5 sample requests, the agent returns a valid UI
payload that renders correctly; for a simple question it returns text
only.

---

## Phase 11 — Agentic actions, permissions, confirmations

- [ ] Wire UI action buttons to real backend operations via the existing
      agent tools (`call_action` / `callErpAction`). No simulated actions.
- [ ] Every write action goes through the existing approval flow (pending
      card) unless the user's mode allows auto. Reuse the ask-card.
- [ ] Confirmation dialogs for destructive or sensitive actions
      (delete, post, pay, approve payroll).
- [ ] Permission checks on the backend for every action; UI hides actions
      the user cannot perform, but the backend is the source of truth.
- [ ] Payroll-specific: preparing a pay run does not approve or pay it.
      Posting a journal requires approval. Deleting records requires
      confirmation.
- [ ] Financial transactions never execute merely because the AI
      generated a button.
- [ ] Undo / reversal support where the backend already provides it
      (reversing journals, voiding drafts). Surface an "Undo" button.
- [ ] Audit: every UI-triggered action writes an audit row (already
      backend behavior; verify it still does).

Exit check 11: an action button triggers a real backend change after
approval; an unauthorized user cannot trigger it; audit row exists.

---

## Phase 12 — Truly dynamic composition (no fixed screens)

- [ ] The AI composes interfaces from registered components instead of
      selecting a pre-built screen. No dedicated "SuspendedEmployee"
      component: an employee profile + department + status + suspension
      reason + actions, composed from existing parts.
- [ ] Support nested layouts and conditional sections in the renderer
      (already in Phase 3; verify with a composed example).
- [ ] Support context-aware component selection (the AI picks components
      based on intent and available data).
- [ ] Support component-specific interactions (each component declares
      its own actions).
- [ ] Reusable layouts: a "dashboard" layout (stats + chart + table) is
      just a layout node, not a special component.
- [ ] Distinguish data from presentation: data comes from backend tools;
      the AI only decides presentation. The renderer only renders
      registered, validated components.
- [ ] Demonstrate one new composed interface that has no dedicated
      component and no dedicated screen, end to end, with real data.

Exit check 12: a demo request ("show me an employee, his department and
reason for suspension") produces a composed UI from existing components
with real backend data, with no new component created for it.

---

## Phase 13 — Design polish and responsive

- [ ] Apply the design requirements: clean, minimal clutter, consistent
      typography and spacing, sophisticated tables and dashboards,
      subtle animations, responsive layouts, consistent status
      indicators, strong visual hierarchy.
- [ ] Match Xeem's existing look (xeem.css tokens) so GenUI feels native.
- [ ] Dark / light theme support if Xeem already has it; check
      `theme.tsx`.
- [ ] Responsive: all components work at phone width (self-service
      portal requirement).
- [ ] Animations: subtle only (fade, slide). No flashy motion.
- [ ] Accessibility: focus rings, contrast, keyboard paths.

Exit check 13: owner reviews 5 rendered screens; no visual regressions;
phone-width check on 2 components.

---

## Phase 14 — Extensibility: module registration API

- [ ] Define a registration function:
      `registerComponent(descriptor)` that adds to the central registry.
- [ ] Define `registerSchema(type, zodSchema)`.
- [ ] Define `registerActionHandler(type, handler)`.
- [ ] Provide a module-level entry point so a future ERP module (e.g.
      Inventory) can register its components without editing core code.
- [ ] Document the registration API with an example module.
- [ ] Verify the renderer picks up a newly registered component without
      code changes to the renderer.

Exit check 14: a throwaway module registers a new component and it
renders from a payload without editing renderer code.

---

## Phase 15 — Testing

Test the realistic scenarios from the spec. Each must use real backend
data and enforce permissions.

- [ ] Display all employees in an interactive table.
- [ ] Show an employee's profile.
- [ ] Display outstanding leave requests with approval options.
- [ ] Summarize payroll for a given month.
- [ ] Display a salary breakdown.
- [ ] Generate an accounting expense chart.
- [ ] Display unpaid invoices.
- [ ] Compare revenue across different periods.
- [ ] Ask the user questions through interactive options.
- [ ] Create a multi-step employee onboarding form.
- [ ] Generate a financial summary containing multiple components.
- [ ] Answer a simple question using normal text (no UI).
- [ ] Permission test: a viewer cannot see salary/payroll figures.
- [ ] Permission test: an unauthorized user cannot trigger a write
      action through a UI button.
- [ ] Fallback test: invalid payload renders text only, no crash.
- [ ] Regression: existing chat, approvals, today, and records pages
      still work.

Exit check 15: all listed scenarios pass with real backend data; permission
tests pass; no regressions in existing pages.

---

## Phase 16 — Production readiness

- [ ] Performance: renderer handles large tables (pagination, virtualize
      if needed). No layout shift on stream.
- [ ] Security review: no arbitrary code execution; all actions
      server-authorized; PII not leaked in UI payloads beyond what the
      user may see.
- [ ] Error tracking: renderer errors logged to admin log, not shown
      raw to users.
- [ ] Documentation: how to add a new component, how to add a module,
      how the contract works. Add to `docs/`.
- [ ] Demo: show the composed "employee + department + suspension
      reason" interface from Phase 12 to the owner with real data.
- [ ] Owner sign-off before merging to main.

Exit check 16: owner reviews the demo; documentation complete; no open
security findings.

---

## Resolved decisions (2026-12-26)

1. UI library: shadcn/ui + Tailwind CSS. Adopt Tailwind now (Xeem had
   none). Cost accepted: styling touches existing pages; keep Xeem's
   tokens in `apps/web/app/globals.css`.
2. Chart library: Recharts.
3. Table library: TanStack Table.
4. Form library: React Hook Form + Zod.
5. Date picker: React DayPicker where appropriate.
6. Transport: AG-UI protocol. It replaces the custom SSE `ui` event
   approach. Align agent SSE events to AG-UI event types over time;
   existing events stay until migration.
7. CopilotKit: not a dependency. Use the AG-UI protocol for transport
   and reuse CopilotKit's open source components (cards and others) as
   patterns copied into the repo.
8. Vercel AI SDK: only where it complements the existing agent service.
   Not a replacement.
9. Registry, validation location, and component registry shape: unchanged
   from Phase 0 items below.

Standing constraints from the decision:
- Follow Xeem's existing design language.
- Avoid duplicate libraries that solve the same problem.
- Centralized component registry; modules register without editing core.
- Composable and reusable components.
- AI dynamically combines components into new business interfaces.
- Extensible for future ERP modules.
- No dependency without a clear architectural benefit.
- Inspect the existing codebase before installing or replacing packages.
- Prioritize maintainability, performance, consistency, flexibility.

## What this plan deliberately does not do

- It does not replace the existing chat, approvals, or records pages.
  GenUI is an upgrade to how chat renders, plus new cards.
- It does not add a new backend. The agent service and Go API stay.
- It does not let the model compute money. Amounts always come from
  backend tools.
- It does not execute AI-generated code. The renderer maps registered
  type strings only.

## References

- `docs/research/research-agentic-screens-2026-12-14.md` (approved
  build order and screen plan).
- `TODO.md` (standing rules, phases A–G, parity plan).
- `XEEM.md` (product and architecture).
- Existing chat: `apps/web/app/(app)/chat/page.tsx`,
  `apps/agent/src/server.ts`, `apps/web/lib/api.ts`.
