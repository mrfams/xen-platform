# Audit findings 2026-12-13 (continue here if interrupted)

Agent (apps/agent/src):
1. storage.ts localDir(): default candidate is dist/../../data/files = apps/agent/data/files only if exists; else first candidate dist/../../ = apps/data/files (wrong). Writes and reads use same function now, but uploads from older run orphaned. Fix: resolve relative to repo/apps/agent root properly for both src and dist, and env override FLOW_LOCAL_FILES_DIR.
2. judge.ts: exception message leaked into user-facing reason (raw error slice). Fix: plain reason only.
3. judge.ts cache unbounded Map. Fix: cap size (delete oldest).
4. judge.ts: resume with edited args uses new key - ok. But judge result cached per toolCallId only; gate re-run on resume with same args ok.
5. erp.ts callErpAction: mutates caller args (delete a[p]) - gate re-runs/middleware may reuse object. Fix: copy.
6. erp.ts fillPath throws - call_action tool lets it throw to model framework. Fix: catch in callActionTool and return FAILED text. Also fetch network throw uncaught.
7. server.ts: modelSpec taken from client body (req.body.model) - user-chosen model. User rule: server decides FLOW_MODEL only. Fix: ignore client model everywhere messages/resume/create; keep chat.model column set to config.model. Config check endpoint keep auth.
8. server.ts verifyToken: no timeout on fetch to Go. Add AbortSignal.timeout(10000).
9. server.ts: no JSON error handler for malformed JSON / multer limit / express 404 -> HTML errors leak to API client. Add error middleware + 404 JSON short text.
10. server.ts DELETE chat: db rows cascade, but file bytes on local disk orphaned; R2 objects orphaned. Fix: list files before delete, delete bytes best-effort (add deleteFileBytes storage fn; local unlink, R2 DeleteObject).
11. db.ts clearPending(chatId) unscoped (no tenant/user). Fix signature with tenant/user and update callers.
12. server.ts streamRun: fallback getState picks LAST ai message - on resume-error path could re-save old text as new assistant message (duplicate). Guard: only fallback when stream captured nothing AND no error occurred. Also on agent error with pending existing, do not clear pending unless we know run ended normally: pending var null on error -> clears waiting pending. Fix: track failed flag; only clear when run completed.
13. server.ts messages: insert errors swallowed silently (.catch(()=>{})) - user turn could vanish. Log to admin on insert failure (keep best-effort but record).
14. server.ts: turnContent inserted AFTER run; if client aborted, server still inserts - acceptable. If streamRun throws before insert, user msg lost in catch path of outer handler. Outer catch should also insert user text? streamRun inserts at end. Improve: insert user message BEFORE run for messages route (like no-key path) and pass turnContent null. Simpler and durable.
15. chat page: files attached stay in attached list after reload as chips (from getChat) - intended (files saved). But they are re-sent as fileIds on every later message (attached never cleared) - model re-reads same file repeatedly. Fix web: clear attached selection after send (files remain in chat history server-side), or track sent ids. Do: after successful send start, clear attached chips.
16. save_memory tool not gated by plan mode - plan mode must change nothing, but memory save is a change. Gate writes of save_memory in plan mode similar to call_action. Also gate says plan blocks only call_action.
17. agent.ts applyDecision edit: edited action_id not re-validated/risk re-check; edit could switch to a read action or different write without judge. Acceptable since user edited, but in autonomous mode edited write should be re-judged? Keep: user explicitly edited = user intent. Note only.
18. checkpointer init race: listen starts accepting before PostgresSaver ready -> first runs use MemorySaver agents? getAgent uses sharedCheckpointer at creation; cache cleared on set. Race small. Fix: await initCheckpointer before listen.
19. userLog path: dist/userLog.js -> ../data = apps/agent/data correct.
20. server.ts resume: userText empty for judge on resumed runs - judge ctx.userText from req body (web sends none). Judge on resume-after-edit may lack original words. Web should send last user text? Server can load last user message from db for ctx.userText. Fix server: if body userText empty, fetch last user message body.
21. db.ts insertMessage updates agent_chats.updated_at without tenant check - internal only, low risk; add tenant/user filter anyway.
22. server.ts GET /v1/agent/config public but returns judgeModel/defaultModel names - used by Agents page for admins. Keep (no secrets), note.
23. erp searchActions: fine. describeAction redacts UUID values - good for judge (no ids) but judge cannot check which record - by design earlier.
24. context: role stored unused in gate - Go checks rights anyway. fine.

Web (apps/web):
25. Raw e.message shown to users in: accounting, phase5, dashboard install, me, today, approvals, shell rename/delete, agents, employees, settings, flex, reports, payroll. Chat page uses userAction(status) correctly. Fix: add shared userActionFor(e) export in lib/api.ts, use everywhere; keep console.warn detail.
26. Login page (app/page.tsx) shows err.message from Go (e.g. wrong password text from Go is user-safe?) - Go auth messages are plain ("invalid email or password" style). Keep but map 401 to plain text to be safe.
27. Ask card fields show raw cents number (e.g. 120000) while description shows money. Fix chat page: format *_cents fields as money.
28. send() in chat: on stream error, user bubble stays but server may have saved user msg -> reload shows once. ok.
29. streamChatTurn: server "error" event text replaced by chat onError with plain text already. ok.
30. shell.tsx rename/delete raw errors (see 25).
31. Chat getChat catch uses userAction - good; but 404 chat shows error above composer while old messages remain - acceptable.

Tests to run after fixes:
- freshness: rebuild agent+web, restart agent+web (Go already up).
- curl: no token 401 short; bad token 401; good token chats CRUD; cross-user? single demo user only - second user signup via Go then try access demo chat id -> 404. Upload file + list + getChat files; oversize? skip 25MB (test wrong content-type no file -> 400 short). Malformed JSON -> JSON error short. Unknown route /v1/agent/nope -> JSON 404. Memory/knowledge CRUD + blank 400. Chat create with mode full saved; message no-key reply saved once (messages count 2). Pending endpoint null. Rename empty title -> 400 after fix (server: reject blank title in PATCH).
- Browser CDP if chrome available: login, /chat send no-key, /settings, /dashboard, /agents, /today, /approvals, /employees, /payroll, /accounting, /reports, /me, /flex - check no raw errors/console errors, screenshots light/dark key pages.
- Cleanup all test data (chats/memories/knowledge second user). Keep demo data only.

Server PATCH title blank: fix in server.ts (400 "Give the chat a name first.") - add to list.

Also createChat model field: force config.model.
