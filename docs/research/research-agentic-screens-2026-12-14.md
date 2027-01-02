# Research: agentic screens for Xeem

Date: 2026-12-14
Question: Xeem is agentic. Most work goes through agent chat.
What few screens do we still need?
This note covers: general agentic work tools, AI accounting tools,
classic ERP, agentic ERP, and open source code I read directly.
It ends with a plan for Xeem. It is a thinking document, not a build order.

## 1. What I checked

### 1.1 General agentic work tools

- **Claude (Chat + Cowork, now one home).** One message box for a fast
  question and for a long task. No mode choice. The agent makes a plan,
  shows each step, works in the cloud while you step away, and gives
  back finished files ("artifacts": documents, sheets, dashboards).
  Projects hold files, instructions and memory. Scheduled tasks run
  without you. Your job at the end is review, like a colleague's work.
  Source: Anthropic help pages on Cowork, artifacts, projects, scheduled tasks.
- **Manus.** A task view, not a chat log: goal, live progress, timer,
  stop button, the agent's computer view, replay of what it did, and
  real files out. Projects hold shared context for parallel tasks.
  Permission mode is chosen up front ("Approve for me" and similar).
- **Devin / OpenHands (coding agents).** A session has: chat, a
  Progress/Activity list (grouped tool calls, expandable), a plan you
  can edit, files/IDE pane, and a terminal pane. Warp's plan editor
  keeps versions of the plan. The plan stays on screen and becomes
  the record of the run.
- **Sierra Agent Studio / Decagon.** For agent builders: traces that
  show, step by step, what the agent called, why, and how long each
  step took. One assistant stays with you across pages and sees what
  you are looking at. Changes go through review, then release.
- **Mem.** Capture first, organize later. The agent follows up from
  your notes and calendar. Lesson: an inbox of "needs attention"
  beats folders.

### 1.2 AI accounting and finance tools (closest to Xeem)

- **Digits (Agentic General Ledger).** Five places: Ledger, Checklist,
  Reconciliations, Vault (documents in), Ask Digits (command bar).
  The agent books and categorizes all day. Humans see a **Checklist**:
  a queue of exceptions, in three panels (list, filters, detail).
  "Ask Digits" is a bar on every page: ask, start a task, upload a
  document, see tasks that need you. Rules are written in plain
  English by the user; the system turns them into fixed checks that
  never guess. Locked periods: proposals queue for approval instead
  of posting. Reconciliation matches carry evidence tied to the
  statement document itself.
- **Basis.** Agents do the first pass end to end (daily coding,
  month-end close, tax, audit) and hand finished, cited work to a
  person for review. Every figure links to its source. Entries are
  staged for review before anything posts. "People start at review."
- **Kick (self-driving bookkeeping).** Next to the classic ledger
  screens sits an **Actions** task list: agent tasks with due dates,
  assignee (often "Kick"), and status. The agent's work is visible
  as tasks, not buried in chat.
- **Truewind.** Turns bank statements and files into reviewable
  journal entries and reconciliations. Your ledger stays the source
  of truth; **your team keeps final posting authority.**
- **Rillet (calls itself "the agentic ERP").** A live ledger, a close
  calendar/checklist, and an agent ("Aura") that codes transactions.
  Classic screens plus a close checklist, run continuously.
- **Karbon Kai / Canopy Coworker.** Practice tools: the agent works
  from tasks, flags "needs attention" items, and answers inside the
  conversation thread where the work already is.
- **Brex Assistant / Audit / Review agents.** The assistant messages
  the employee first (after a card purchase, missing receipt), in
  chat, Slack, WhatsApp. An audit agent watches spend by risk. A
  review agent auto-approves low-risk items and escalates the rest.
- **Ramp Intelligence.** Policy is enforced by the agent. Low-risk
  approvals are automatic; risky or doubtful items are flagged to a
  person fast. Employees can text the agent "can I expense this?"
- **Gusto agents / Mercury MCP.** The agent lives inside Claude,
  ChatGPT, Slack — and for money, the rule is hard: the agent can
  *prepare* a payment; a person must *approve it inside the product*.
  Gusto says the same for payroll: the agent assembles, running
  payroll stays a human call every time.

### 1.3 Classic ERP and agentic ERP (big vendors)

- **Odoo / ERPNext (classic, open source).** One pattern repeats:
  **list view** (table of records), **form view** (one record),
  **kanban, calendar, dashboard, reports**, grouped into module
  "workspaces" (ERPNext Desk) or apps (Odoo). Dashboards are
  secondary. Master data and bulk work live in tables and forms.
  This pattern is not dying; agents sit on top of it.
- **SAP Joule, Oracle Fusion agents, NetSuite SuiteAgents,
  Dynamics 365 Copilot, Workday Sana, Infor, Sage Intacct agents,
  Acumatica.** The shared shape in 2025–26: keep the strict core
  (ledger, controls, approvals) rigid; put agents around it.
  Named agents do one workflow (Payables, Ledger, Payments,
  Payroll, Close). NetSuite adds **AI Workspaces** — people,
  agents, information and approvals in one place per process
  (example: Autonomous Close). Workday's pitch is three verbs:
  Anticipate, Advise, Act — with human approval at decision points.
  Deloitte's summary of agentic ERP: lean core with rules and
  workflows "rigid where needed, such as financial accounting,
  compliance, accounts payable."

### 1.4 Open source code I read directly

- **Lambda ERP** (`lambdadevelopment/lambda-erp`). Chat-first ERP.
  Frontend has chat, classic document forms, reports, and settings.
  The chat creates documents and changes reports; forms remain for
  direct work. Country chart/tax "packs" are data — the same shape
  as Xeem packs. Setup of a new company (chart of accounts) happens
  **in chat, with approval before anything is created**.
- **Jarvis for ERPNext** (`aerele/jarvis`). The richest screen set:
  chat; **File Box** (drop bills/statements in, agent prepares
  drafts, surfaces uncertainty); **Approval Board** (inspect draft,
  evidence, approve or reject, source conversation one click away);
  **Wiki** (what the agent knows, where from, who it applies to);
  **Business Notes**; **Skills** (saved rules); **Macros** (saved
  step sequences, runnable on schedule); **Triggers** (start work
  when a record changes); **Agents** (background checkers that bring
  findings); saved **Dashboards** made from a question. Motto:
  "Ask. Verify. Approve. Repeat." Agent acts *as you*, under your
  own permissions. Nothing important happens without you.
- **ERPClaw** (`avansaber/erpclaw`). Chat-only books for small
  firms. The model can read but cannot write. Every change returns
  as a **card in chat**: "Yes, go ahead / No / Change something."
  Nothing reaches the books without a person's Yes. Ledger is
  append-only; undo is a reversing entry. The server computes ids
  and totals; the model never invents them.
- **Vyogo frappe_ai / frappe-ai-agent.** A chat sidebar inside
  ERPNext that knows your current page. Answers render as markdown
  **plus KPI cards, charts and tables** in chat. Writes show an
  **Allow / Deny card** and run on a one-time token. Admins can set
  read-only, auto-approve creates, or auto-approve all.
- **Casys mcp-erpnext / hvgerp-mcp.** Agents in Claude etc. operate
  ERPNext through **interactive viewers inside the host chat**: a
  document list table (sort/filter/export, row click → detail),
  invoice viewer, stock viewer. Submit/cancel buttons are guarded.
  This is "generative UI": the agent shows real app components.
- **CopilotKit / AG-UI (pattern, not a product).** Three shapes:
  (1) display components in chat (tables, charts); (2) tool cards
  showing live status of a real action; (3) human-in-the-loop cards
  (approve/edit/reject). Fixed approval controls, flexible display.

## 2. Patterns that repeat everywhere

1. **One home: the message box.** Chat and task are the same place
   (Claude unified, Digits Ask bar, Workday in Copilot, Gusto in
   Claude/ChatGPT). Nobody picks a "mode". A global ask bar on
   every page, which knows the page you are on, beats a chat page
   you must navigate to.
2. **The queue is the main screen, not the dashboard.**
   Digits Checklist, Kick Actions, Jarvis Approval Board, Canopy
   "Needs Attention", NetSuite AI Workspaces all answer one
   question first: *what needs me now?* Then: what is running?
   Then: what happened while I was away. Charts come last.
3. **Work arrives as a finished artifact, with evidence.**
   A staged journal, a payslip PDF, a report, a draft bill — each
   with source links ("every figure cited", Basis; match tied to
   the statement, Digits). Chat text alone is not trusted.
4. **Approval is an exact card, outside the chat scroll.**
   ERPClaw card, frappe Allow/Deny, Mercury "approve in Mercury".
   Buttons name the act ("Post journal", not "OK"). An Edit path
   sits next to Approve so people correct instead of restarting.
   Standing rules decide the rest: **allow / ask / never** per
   action type (Brex review agent, Digits plain-English checks).
5. **The plan is visible and editable, and becomes the record.**
   Devin Progress, Manus steps, Warp plan versions. For Xeem:
   numbered steps (check bills → calculate → show anomalies →
   wait for approval), each step expandable to its inputs and result.
6. **Replay/trace for trust, not raw thinking.**
   Manus replay, Sierra traces, Decagon timelines: step, tool,
   record touched, time taken, retry. Xeem version: run timeline
   linking to the actual records and audit-log rows.
7. **Background work is normal.** Scheduled tasks (Claude), triggers
   and macros (Jarvis), continuous coding (Digits/Basis). The
   screen for this is a simple list: running, waiting for you,
   failed (with retry), done. Xeem's worker already does parts:
   outbox mail, bill alerts, webhook sending, revenue posting.
8. **Documents in, drafts out.** File Box (Jarvis), Vault (Digits),
   confirm cards (Frappe IDP): upload a bill or statement → agent
   extracts → editable draft → person confirms → record created.
9. **Classic tables/forms do not die; they move down one level.**
   Bulk lists (1,000 bank lines), master data, print/PDF, search/
   filter/export, and audit trails stay as real screens (Odoo/
   ERPNext list+form; Lambda keeps document forms). The agent
   links into them; it does not replace them.
10. **Money rule is universal:** agent prepares, person approves,
    posting authority stays with the team (Mercury, Gusto,
    Truewind, ERPClaw, Xeem's current backend rules). Locked
    periods turn agent writes into queued proposals (Digits).
11. **Memory/knowledge is a screen, not a hidden prompt.**
    Jarvis Wiki + Business Notes + Skills; Claude Projects; Xeem
    already has agent memory/knowledge tables. People must see
    and correct what the agent believes about their company.

## 3. What this means for Xeem today

Current web screens (`apps/web/app/(app)`): Today (73 lines),
Approvals (62), Chat (605), Employees (88), My record (99),
Payroll (138), Accounting (530 — one mega page), Accounting
extended, Reports (107), Dashboard (134), Agents (93),
Rules & fields (106), Settings (670). Navigation lists 13 items.

Problems this research exposes:

- 13 top-level items is classic-ERP sprawl. Rivals lead with
  2–3 places: ask bar, today's queue, records.
- Approvals exist as a page, but the live approval card is inside
  chat. If a person misses the chat moment, the work hides.
  Jarvis/Digits lesson: the queue must persist outside chat.
- Accounting at 530 lines in one page will not scale to ledger,
  invoices, bills, bank, close. It needs splitting into records.
- Chat renders text and one pending card. It has no table card,
  chart/KPI card, document card, file card, or plan card — the
  generative-UI shapes every reviewed product now uses.
- No global ask bar. Digits/Workday/Gusto all put the agent on
  every page with page context. Xeem's shell has chat starters;
  the next step is one ask box in the shell header.
- No "working" surface for background runs (alerts, webhooks,
  posting). Sierra/Manus lesson: show steps, or people re-ask.

## 4. Proposed Xeem screens (few, on purpose)

Keep **four** top destinations. Everything else opens from chat
cards or from Records.

### 4.1 Chat — the front door (home)

One message box for questions and tasks (Claude unified model).
Inside chat, the agent renders real components:

- **Plan card:** numbered steps, editable, then Run. Stays as the
  record of the run. (Devin/Warp pattern.)
- **Action card:** the exact pending action — "Post January payroll
  journal: Dr wages 5000…, Cr …, total …" — with Approve (named
  verb), Edit, Reject. Money and posting actions are never only
  in chat; the same card also lands in Today queue (Section 4.2).
  (ERPClaw/frappe_ai pattern; Xeem backend already blocks the
  agent from approving — the card is a person clicking.)
- **Table card:** rows from a real query (open bills, unmatched
  bank lines) with "Open in Records" deep link. (Casys viewers.)
- **Chart/KPI card:** cash, arrears, payroll cost trend — display
  only, data from backend reports, never model arithmetic.
- **Document card:** payslip pack, invoice, report, filing prep —
  preview + download + open. (Cowork artifacts.)
- **File card:** uploaded bill/statement/CSV with extracted lines,
  editable, confirm → draft record. (File Box/Vault pattern.)
- **Exception card:** why flagged, evidence link, recommended
  action, one-click "send to Today queue" is automatic.

A global **Ask bar** in the shell header (Digits pattern) sends
page context: "explain this run", "why is this bill flagged".

### 4.2 Today — the queue (merge Today + Approvals)

The supervision screen. Three zones, in this order
(agent-dashboard pattern from research):

1. **Needs you:** approval cards waiting (pay runs, payment
   batches, bills, bank changes, filing local submits), agent
   questions, failed items. Each item: what, amount, why now,
   evidence link, Approve/Edit/Reject. Nothing here expires
   because a chat scrolled past.
2. **Working:** running background tasks with step + elapsed time
   (payroll calculation, imports, webhook retries, revenue
   posting). Stop/retry where safe.
3. **Done while away:** recent completions, alerts sent, audit
   highlights. Links to full audit log in Settings.

Badge on the nav = count of zone 1 only.

### 4.3 Records — classic ERP, one section

Tables and forms for bulk and audit work. Opens from chat cards,
Today items, or search. Sub-views (not top-level nav):

- People: employees list + form (+terms), company users/access.
- Payroll: runs list + run detail (lines table, anomalies,
  totals tie-out, approve/post actions, payment file + batch
  status, confirmations, payslips). This one screen must exist
  as a real table — payroll review in chat text is not safe.
- Money in/out: invoices, bills, payments, bank accounts
  (sealed), bank lines/reconciliation, imports (CSV errors list).
- Ledger: accounts, journals, trial balance/P&L/balance sheet,
  periods + lock (locked-period proposals queue here, Digits
  pattern), budgets, assets, deferred revenue schedules.
- File Box: uploads waiting to become drafts (inbox zero goal).

Split today's 530-line Accounting mega page into these routes.

### 4.4 Settings — admin only, deep but one place

- Company: profile, country/currency, packs (install, status).
- People & access: members, roles, API keys, SSO status.
- Bank: sealed accounts (no numbers shown), default account.
- **Agent rules:** standing permissions allow/ask/never per
  action type; approval limits (incl. second approver); what the
  agent may do unattended. Plain-English instructions list
  (Digits pattern) with the deterministic checks they became.
- Knowledge: memory notes, knowledge articles, document
  templates, custom fields/rules library, Wiki-style "what the
  agent knows about us" with correct/delete.
- Filing: pack status, filing preparations (list, hash, reasons),
  `XEEM_FILING_ENABLED` state shown as on/off (name only).
- Launch readiness (admin endpoint already built).
- Audit log: full trail (who/what/when/before-after), tenant only.
- Appearance/account/MFA (existing).

### 4.5 Screens that stay separate by law of trust

- **Payslip viewer** (employee "My record"): own pay, leave, bank
  change request. Simple, printable. Mobile app deferred; this
  web view must work on a phone browser.
- **Payroll run review** and **payment batch approve**: full
  tables; approver ≠ maker enforced by backend; checksum shown.
- **Audit log** (in Settings, above).

### 4.6 What we deliberately do not build

- A dashboard home with charts first (research: queue first).
- Module nav sprawl (13 items → 4).
- Model picker (standing rule: server `XEEM_MODEL` only).
- A fake "agent computer" screen — Xeem's agent uses API tools;
  a step timeline with record links gives the same trust.
- Separate pages per report; reports are document cards in chat
  plus a saved library inside Records.

## 5. Build order (proposal, not yet approved)

1. **Chat cards:** upgrade pending card → Action card with named
   verb + Edit; add Table, Document, File, Plan cards. Backend
   already returns pending actions; cards are web-side rendering
   of API results (amounts always from backend).
2. **Ask bar** in shell header with page context.
3. **Today queue:** merge Today+Approvals; zone 1 reads the same
   pending actions as chat cards (one backend queue, two views).
4. **Records split:** employees, payroll runs + detail, invoices,
   bills, bank, ledger routes; retire the accounting mega page.
5. **File Box:** upload → extract → confirm card → draft. (Bill/
   statement capture exists in backend; screen is missing.)
6. **Settings gaps:** agent rules screen, filing prep list,
   launch readiness page, audit log already partly there.
7. **Working/traces:** run timeline per chat task + scheduled
   list (worker jobs: mail, alerts, webhooks, revenue posting).
8. **Close checklist** (later): month-end steps like Digits/
   Kick/NetSuite autonomous close, driven by period lock state.

## 6. Owner decisions (2026-12-14, in this chat)

1. Chat box: **everywhere** — small ask box on every page + full
   chat page for long work. (Recommended option, chosen by owner.)
2. Cards: **yes** — approval, table, file, document and plan cards
   in chat. Text only was rejected. Amounts on cards come from
   the backend, never from model arithmetic.
3. Four places, new simple names: **Chat / Needs you / Books /
   Settings**. Old Today becomes Needs you; old Records becomes
   Books. All later text in this doc uses these names.

Approved for build: ask box everywhere, cards in chat, and the
4 places above. Standing agent permissions and build order
(Section 5) still need the owner's yes before first code.

Owner, same day: standing rules approved (allow = read + drafts;
ask = any write; never = approve/post/pay). Build order approved:
ask box + cards + Needs you first, then Books split, File Box,
Settings gaps. Owner condition: professional, real launch,
production grade — not toy, not tutorial level.

## 7. Sources

- Anthropic: Cowork help/product pages, artifacts, projects,
  scheduled tasks, Chat+Cowork unified note.
- Manus docs/teardowns: task view, computer/replay, files, projects.
- Devin/OpenHands/Warp docs: Progress tab, plan editor, sessions.
- Sierra Agent Studio + traces; Decagon AOP/traces.
- Digits: help center (Checklist, Ask Digits, Agentic Close,
  Locked Periods posts, product pages).
- Basis (getbasis.ai): CAS/tax/audit pages, staged-review model.
- Kick, Truewind, Rillet, Karbon Kai, Canopy Coworker product pages.
- Brex Intelligent Finance/Assistant; Ramp Intelligence;
  Gusto agents; Mercury MCP docs.
- Oracle Fusion AI agents; NetSuite SuiteAgents/AI Workspaces;
  SAP Joule; Dynamics 365 Copilot/agents; Workday Sana + Payroll
  Agent; Infor Industry AI; Sage Intacct agents; Deloitte
  agentic ERP article (Mar 2026).
- Odoo and ERPNext/Frappe docs: list/form/kanban/dashboard,
  Desk workspaces, DocTypes.
- Open source (read on GitHub): lambdadevelopment/lambda-erp
  (README + frontend/src tree), aerele/jarvis (README),
  avansaber/erpclaw (README), vyogotech/frappe_ai +
  frappe-ai-agent (READMEs), Casys-AI/mcp-erpnext +
  hvgllc/hvgerp-mcp (README viewer tables).
- UI pattern sources: CopilotKit generative UI docs; agent
  dashboard/inbox/approval pattern articles (Kore.ai Inbox,
  human-in-the-loop pattern libraries, Slack approval guidance).
