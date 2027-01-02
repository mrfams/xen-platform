# Xeem — Launch Pack

This file is the go-live guide. It covers the three running parts,
the settings each one needs, the start steps, and the checks to run
before you open the app to users.

No Docker is used. Each part runs as a normal program on the server.

## The three parts

1. **Web app** (`apps/web`). This is the page the user sees.
2. **Go API** (`apps/api`). This owns all business data and rules.
3. **Agent service** (`apps/agent`). This owns chat, files, memory,
   and the safety judge. It calls the Go API with the signed-in
   user's own token, so Go checks still apply.

The browser talks only to the web app. The web app forwards requests:
`/v1/agent/*` goes to the agent service, the rest goes to the Go API.

## Settings (names only — set real values on the server)

Copy `.env.example` to `.env` on each host. Never commit `.env`.

Database:
- `DATABASE_URL` — pooled connection, used at run time.
- `DATABASE_URL_UNPOOLED` — direct connection, used for migrations.

Go API:
- `PORT` (default 8080), `APP_URL`, `ENV`, `RUN_MIGRATIONS=true`
- `JWT_SECRET` — a long random value.
- `RESEND_API_KEY`, `EMAIL_FROM` — email. Without them, email queues.
- `TRIGGER_SECRET_KEY` — background jobs. Without it, jobs run in-process.

Agent service:
- `AGENT_PORT` (default 8199)
- `XEEM_API_URL` — where the Go API is (default `http://localhost:8080`).
- `XEEM_MODEL` — main chat model, format `provider:model-name`.
  Example: `anthropic:claude-sonnet-4-6`. Users never choose this.
  Only the server sets it.
- `XEEM_JUDGE_MODEL` — safety-judge model. Empty means: use `XEEM_MODEL`.
- `WEB_ORIGIN` — the web app address the agent service trusts.
- `DATABASE_URL` — same database as the Go API.

AI keys (set only the one your model needs):
- `ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `GOOGLE_API_KEY`, `DEEPSEEK_API_KEY`

File storage (R2). If these are empty, files stay on the local disk
of the agent host. Local disk is fine for one host only.
- `R2_ACCOUNT_ID`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`, `R2_BUCKET`
- `XEEM_LOCAL_FILES_DIR` — optional local folder override.

Web app:
- `NEXT_PUBLIC_API_URL` — Go API address.
- `NEXT_PUBLIC_AGENT_URL` — agent service address (read by the web
  server at start, used for the `/v1/agent/*` forward).

## Start steps (no Docker)

You need Node.js 22 and Go 1.27 on the server.

1. **Install.** In the repo root run `npm install`.
   Then in `apps/agent` run `npm install`.
2. **Database.** In the repo root run `npm run migrate` once.
   This applies the Go tables and the agent tables
   (migration `0020_agent_service.sql`).
3. **Go API.** In `apps/api` run `go build -o xeem-api ./cmd/api`.
   Then run `./xeem-api`. It listens on port 8080.
4. **Agent service.** In `apps/agent` run `npm run build`.
   Then run `node dist/server.js`. It listens on port 8199.
   The agent service must reach the Go API and the database.
5. **Web app.** In `apps/web` run `npm run build`.
   Then run `npm start`. It listens on port 3000.
   Set `NEXT_PUBLIC_API_URL` and `NEXT_PUBLIC_AGENT_URL` to the
   addresses of the two services before you build and start.
6. Restart the web app after changing those two addresses. The
   forward rules are read at start.

## Health checks

- Go API: `GET /healthz` returns status ok.
- Agent service: `GET /healthz` returns ok and the storage kind
  (`r2` or `local`).
- Agent setup: `GET /v1/agent/config` shows whether a model key is
  ready (`anyReady`), whether the judge is ready (`judgeReady`), and
  the storage kind. It never shows key values to chat users. This
  endpoint is for setup checks only.
- Web app: open `/` and sign in.

## Go-live keys checklist

Without these keys the app still runs, but some parts stay off.
Nothing is faked. The chat shows a short setup message and changes
nothing.

1. **AI key for the chat model** (`ANTHROPIC_API_KEY` or
   `OPENAI_API_KEY` or `GOOGLE_API_KEY` or `DEEPSEEK_API_KEY`),
   matching `XEEM_MODEL`. Without it: chat saves messages and shows
   the setup message. No real reply.
2. **Judge key** (`XEEM_JUDGE_MODEL` plus its provider key). Without
   it the safety judge asks the user before every write. That is the
   safe path, and it works.
3. **R2 keys** (`R2_ACCOUNT_ID`, `R2_ACCESS_KEY_ID`,
   `R2_SECRET_ACCESS_KEY`, `R2_BUCKET`). Without them files stay on
   the local disk of the agent host.
4. **Email key** (`RESEND_API_KEY`, `EMAIL_FROM`). Without it,
   payslip email queues in the outbox and is not sent.
5. **Job key** (`TRIGGER_SECRET_KEY`). Without it, background jobs
   run in-process.

## First checks after start

1. Sign in. Open Chat. Send a short message.
   - With keys: you get a real reply.
   - Without keys: you get the short setup message, and your message
     is saved once.
2. Try a write in Ask mode (Access level → Ask before changes).
   Xeem must stop and show the approval card.
3. Try the same write in Auto mode. The judge must allow a clear
   request and stop a guessed one.
4. Upload a small file in chat. Read it back.
5. Sign out and open a deep page (for example Settings). You must
   land on sign-in, and sign-in must return you to that page.
6. Wrong password must show only: "Email or password is wrong.
   Try again."

## Rollback

- Stop the three programs. Start the previous builds:
  the old `xeem-api` file, the old agent `dist` folder, and the old
  web build.
- Migrations are forward-fix only. Do not roll back the database
  with a down migration. Fix forward instead.

## Known limits (honest list)

- Real AI replies, real judge decisions, and real R2 uploads were
  NOT tested here. No provider keys were set on this machine.
  Test them after keys are set (see the checklist above).
- With local-disk storage, files live on one host. Use R2 before
  running more than one agent host.
- Users never choose a model. The model is server-only
  (`XEEM_MODEL`). An admin page to change it is planned, not built.

## Work added on 2027-01-01 (phases 3-7, 10, 12)

- Phase 3: attendance corrections with approval; shift rotations list and roster coverage gaps; timesheet approval writes time entries idempotently.
- Phase 4: learning and skills screen (courses, enrolments, required training, skills with expiry).
- Phase 5: HR cases screen (restricted, events, access log) and policies screen (versions, publish, acknowledge).
- Phase 6: payroll country-as-data check; no country names in the calc path.
- Phase 7: accounting depth UI (dunning levels tab, run-due recurring invoices, dunning dry run).
- Phase 10: employee profile renders nested values without raw JSON.
- OpenAPI routes: 645 registered after the new routes.
