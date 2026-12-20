# Flow

AI-native agentic ERP. HR & payroll, accounting & finance.

For any organisation. A company, an NGO, a school, or another group.
Any size, any country. Not only small companies.

## Local run (no keys needed)

Local Postgres is used for development. Neon, Resend, and Trigger.dev
are wired in Phase G for production.

```bash
cp .env.example .env   # then set DATABASE_URL to your local Postgres
npm install
npm run migrate        # applies SQL migrations
npm run dev:api        # Go API on :8080
cd apps/agent && npm install && npm run build && node dist/server.js  # agent on :8199
npm run dev:web        # Next.js on :3000
npm run dev:admin-api  # Xen Admin Go API on :8090
npm run dev:admin      # Xen Admin Next.js on :3100
```

## Android app

Native Android app in `apps/android` (Kotlin + Jetpack Compose, Android 6.0+).
See `docs/MOBILE-PLAN.md` for the plan and `docs/LAUNCH.md` for release notes.

- Local build: `cd apps/android && ./gradlew assembleDebug` (needs JDK 17 and
  the Android SDK with platform 35). APK: `app/build/outputs/apk/debug/app-debug.apk`.
- Backend: the app uses the Vercel services by default
  (`https://xen-flow-api.vercel.app` for the API and
  `https://xen-flow-agent.vercel.app` for the agent).
- Server address: set at build time with
  `-Pflow.apiBaseUrl=... -Pflow.agentBaseUrl=...`, or change the API address on
  the sign-in screen under the server button.
- CI: `.github/workflows/android.yml` runs unit tests, builds the debug APK and
  uploads it as an artifact. On a tag `android-v*` it also publishes a GitHub
  Release with `flow-android.apk` for direct install on a phone.

## Xen Admin

Xen Admin is the private internal app for company operations and Flow
platform administration. It has its own API (`apps/api/cmd/xenadmin`),
its own `xen_admin` database schema, and its own web app (`apps/admin`).

- Admin API: `http://localhost:8090` (`ADMIN_PORT`).
- Admin web: `http://localhost:3100` (`NEXT_PUBLIC_ADMIN_API_URL`).
- Local bootstrap owner: `owner@xen.test` / `XenAdmin!2026` (development only).
- Production needs `ADMIN_SECRET_KEY`, `ADMIN_BOOTSTRAP_PASSWORD`, and
  `ADMIN_WEB_ORIGIN`. Set `ADMIN_DATABASE_URL` if the admin schema uses a
  different database.
- Sensitive actions (organization suspend/delete, user suspend/delete,
  refunds) need a second staff approver. The audit log is hash-chained.


For production start steps and settings, see `docs/LAUNCH.md`.

## Production

- Set `DATABASE_URL`, `DATABASE_URL_UNPOOLED` to Neon.
- Set `RESEND_API_KEY` and `TRIGGER_SECRET_KEY`.
- Set one AI key (`ANTHROPIC_API_KEY` or `OPENAI_API_KEY` or
  `GOOGLE_API_KEY` or `DEEPSEEK_API_KEY`) and `FLOW_MODEL`.
- Set the R2 names (`R2_ACCOUNT_ID`, `R2_ACCESS_KEY_ID`,
  `R2_SECRET_ACCESS_KEY`, `R2_BUCKET`) or files stay on local disk.
- Run the three programs (Go API, agent service, web app) as normal
  programs. No Docker is needed. Steps: `docs/LAUNCH.md`.

See `FLOW.md` (product/architecture), `PLAN.md`, and `TODO.md` (A–G gates).
