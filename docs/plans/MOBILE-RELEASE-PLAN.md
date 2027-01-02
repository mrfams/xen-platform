# Mobile perfection, repo purge and release plan

Date: 31 December 2026. Status: waiting for owner approval.

Goal: make the Android app complete, clean the repository, and push all work to
GitHub with a tagged Android release. The app must let a user do on the phone
what they can do on the web: create a company, invite and add users, manage
people, approve work, run payroll, read money pages and use Xeem chat.

## What we have today

- Android app: Kotlin + Jetpack Compose, min SDK 23, target SDK 35, version 1.0.2 (code 3).
- Screens: Sign in, Sign up, Today, Waiting, Time, Leave, Pay, Payslip detail,
  Me, Timesheet detail, Xeem chat list and conversation.
- Data layer: `XeemRepository` (~60 calls), `ApiClient` (OkHttp), encrypted
  session store, offline punch queue, FCM token registration.
- Release: `.github/workflows/android.yml` builds a debug APK on every push and
  a signed release APK on tags `android-v*`, then publishes a GitHub Release.
- Problems found:
  - Default API/agent URLs in `build.gradle.kts` and `android.yml` still point
    to old Vercel hosts (`xen-flow-api.vercel.app`, `xen-flow-agent.vercel.app`).
  - No screens to create a company, invite users, manage members, employees,
    payroll, accounting, settings or agent admin.
  - No Play Store bundle (AAB) step.
  - 430 uncommitted or untracked paths in git.
  - Local junk: `apps/android/app/build` (164 MB), `apps/android/.gradle`
    (2.3 MB), `apps/web/dev.log`, `apps/web/web.log`, `assets/video/*.log`,
    `apps/api/xenadmin.exe`, plus ignored scratch scripts in `tools/`.
  - Stale docs and plans: `docs/plans/PLAN-legacy.md`, `docs/archive/*`,
    `docs/plans/LAUNCH-PLAN.md` (superseded by `PRODUCTION-TODO.md`).

## Phase 0 — Decisions and guard rails

1. Confirm the GitHub repo (`origin` = `mrfams/xen-platform`,
   `old-origin` = `mrfams/flow-erp`) and the target branch (`main`).
2. Confirm production URLs for the API and agent (Cloud Run domains) and set
   them as repo variables `XEEM_API_URL` / `XEEM_AGENT_URL`.
3. Confirm release channel: GitHub Release APK first, then Play Store (AAB) or
   both in one release.
4. Never commit: `.env*` (except `*.example`), keystores, `*.jks`, tokens, logs,
   build folders, local DB data.

## Phase 1 — Purge rubbish and clean the repo

1. Delete ignored local junk (not tracked by git):
   - `apps/android/app/build`, `apps/android/.gradle`, `apps/android/build`
   - `apps/web/.next`, `apps/web/dev.log`, `apps/web/web.log`
   - `assets/video/*.log`
   - `apps/api/xenadmin.exe`, `apps/api/testdb.exe`
   - scratch ignored files under `tools/` (`dbg*.mjs`, `*.log`, `*.pid`, `*.txt`)
2. Delete dead files that are tracked (after a final `grep` check):
   - `docs/plans/PLAN-legacy.md`, `docs/plans/LAUNCH-PLAN.md`, `docs/archive/*`
   - dead code/table list from `docs/engineering/DEAD_CODE_LOG.md` that is
     still present and unused.
3. Tighten `.gitignore`:
   - `*.jks`, `*.keystore`, `*.aab`, `*.apk` (except none), `.gradle/`,
     `local.properties`, `google-services.json`, `apps/web/*.log`.
4. Run `git status`, `git ls-files` scans for large/generated files and confirm
   no secret is tracked. Keep `tools/scenario-catalogue.json` (large but used
   by the test platform).

Done when: `git status --ignored` shows only expected folders (`node_modules`,
tool caches), no log, binary or build folder is tracked, and the tree still
passes all checks.

## Phase 2 — Android app base cleanup and release plumbing

1. Fix `build.gradle.kts` defaults: no old Vercel hosts. Read API and agent
   URLs from Gradle properties set by CI variables.
2. Version: 1.1.0 (versionCode 4).
3. Add release bundle: `bundleRelease` producing an AAB next to the APK.
4. Update `.github/workflows/android.yml`:
   - run unit tests and `lintDebug`
   - build debug APK on push and PR
   - on tag `android-v*`: build signed APK and AAB, publish GitHub Release,
     upload both files
   - optional Play Store upload job (needs service account secret; off by
     default)
5. Add missing release inputs: `ANDROID_KEYSTORE_BASE64`,
   `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD`,
   optional `PLAY_SERVICE_ACCOUNT_JSON`; repo variables `XEEM_API_URL`,
   `XEEM_AGENT_URL`, `XEEM_FIREBASE_*` (optional).
6. Add a local build path: install JDK 17 and Android command-line SDK under
   `C:\tools` so we can run `gradlew testDebugUnitTest assembleDebug` here, or
   rely on the GitHub Actions build if the machine has no room.

Done when: CI builds the APK and AAB, tests pass, and the release APK installs
and signs in against the production API.

## Phase 3 — Mobile feature parity (screens and data calls)

Rule for every screen: same Go API, no new business rules in the app. Hide or
disable actions the user's role cannot do. Show a clear message on 403.
Ask for the MFA code (step-up) when the API returns `mfa_step_up_required`.

### M4 — Company, users and settings (your top ask)
- Organization creation screen: name, country, currency, timezone, type.
- Organization switcher: list companies, switch, show paused/closed state.
- Members and invitations:
  - list members with roles
  - invite by email with role picker (owner/member/manager/viewer/admin rule)
  - cancel pending invitation, resend
  - change role, suspend, restore, remove member
  - accept invitation if the signed-in email matches
- Onboarding screen after signup (company name, country, currency).
- Account: profile, password change, email verification state, MFA setup
  (enroll, confirm, recovery codes), active sessions sign-out, sign out.
- Company settings: name, address, legal name, tax id, quotas, pause/close.

### M5 — People and HR
- Employees: list, search, filter by status; detail; create; edit; end
  employment; rehire.
- Employee terms (salary/hourly), tax profile (filing status, allowances,
  extra withholding, state, guaranteed net).
- Departments, teams, locations: list and add.
- Time: existing clock, punches, timesheets; add approvals for managers.
- Leave: existing request and approve; add calendars and balances for team.
- Lifecycle: onboarding checklist, offboarding exit plans.
- Hiring: jobs, candidates, interviews, offers, hire.
- Growth: review cycles, goals, salary bands, raise proposals.
- Records: documents, contracts, compliance expiry, claims if role allows.

### M6 — Payroll and approvals
- Pay runs: list, create, calculate, approve (second person), post, payslips.
- Payroll inputs, tax profiles, final settlement and arrears preview and post.
- Payslips for managers and self-service PDF share (already partly built).
- Waiting queue: expand to every approval type the web shows (pay runs,
  journals, bills, offers, timesheets, staff changes, agent changes).
- Expenses/claims approval.

### M7 — Accounting and money
- Invoices: list, detail, create, send, record payment, void, hold/release,
  write off.
- Bills: list, detail, create, approve, post, hold/release.
- Payments and payment runs: list, bank file download, record payment.
- Bank: bank accounts, transactions, reconciliation, rules, feed sync.
- Receivables: open invoices, holds, write-offs.
- Statements: customer statement with CSV share.
- VAT returns: list, draft, file; exports.
- Month close: checklist, lock, reopen.
- Reports: trial balance, P&L, balance sheet, cash flow, prior-year compare.
- Journals: list, detail, post.

### M8 — Agent, settings and platform
- Xeem chat upgrades: pending approval cards, file upload with camera, chat
  list actions, offline error handling, markdown rendering if missing.
- Settings: API keys, webhooks, SSO (protocol and fields view only on phone),
  SCIM tokens, audit log export, feature flags (owner), connectors status,
  billing status, quotas.
- Agents page: config and allowed tools view, chat shortcuts.
- Notifications: push registration (exists), deep link from push to the screen
  that needs action.
- Company lifecycle: restore page for closed/paused company.

### Cross-cutting (all phases)
- Role-aware navigation: bottom tabs stay Home, Waiting, Me; Time and Pay live under More; add a
  "More" hub under Me for role-gated sections so the bar stays simple.
- Shared UI pieces: form fields, date picker, money input in cents, select
  sheets, confirm sheets, error/empty/loading states, pull to refresh.
- Step-up MFA sheet used by every sensitive write.
- Local cache for lists (read offline, clear on sign out). No auth tokens in
  plain storage.
- WorkManager retry rules for offline queue and push token registration.
- Accessibility: content descriptions, 48dp targets, dark mode, font scale.
- Unit tests for repository mapping and offline queue; Compose UI tests for
  critical forms where practical.
- Update `docs/plans/MOBILE-PLAN.md`, `docs/LAUNCH.md` and `PRODUCTION-TODO`
  when each group is proven.

Done when: for every web route group there is a phone path or a documented
reason it is web-only (for example wide report building), and the parity table
in `docs/engineering/MOBILE-PARITY.md` is complete.

## Phase 4 — Verify

1. Go: `go build ./...`, `go vet ./...`, `go test ./... -p 2 -count=1` with
   real Postgres, `golangci-lint run`, migration lint, route and contract
   checks, no-skip gate.
2. Web/admin/agent: Prettier check, ESLint, `tsc --noEmit`, agent build and tests.
3. Android: `./gradlew testDebugUnitTest lintDebug assembleDebug` and
   `bundleRelease` with test signing, in CI and locally if the SDK is installed.
4. Smoke on a device or emulator: sign up, create company, invite user, accept
   invite, install pack, add employee, run pay, post, check payslip, chat.
5. Check that no secret or junk file is in the commit.

## Phase 5 — Commit, push and release

1. Commit in logical groups (not one giant commit):
   - docs and plans
   - backend changes from the earlier production work
   - web/admin/agent changes
   - Android app changes (base, then each screen group)
   - CI and release workflow
   - repo cleanup
2. Push branch to `origin`. If `main` is protected, push a release branch and
   open a pull request; otherwise push `main` as you asked.
3. Wait for CI (Go tests with Postgres, lint, contract, Android build) to pass
   on GitHub.
4. Tag the Android release: `android-v1.1.0`, push the tag, confirm the GitHub
   Release has the APK and AAB.
5. Record the release in `CHANGELOG.md` and `PRODUCTION-TODO.md`.

## Outside work that only you can do

- Google Play Console account (one-time fee) and app listing: title,
  description, screenshots, feature graphic, privacy policy URL, data safety
  form, content rating, testers.
- Upload keystore: create it once and keep two safe backups. Put it in GitHub
  secrets. If it is lost, you cannot update the Play listing with the same key.
- Production domain and DNS for API, agent and web on Cloud Run.
- Firebase project + `google-services.json` values for push.
- GitHub repo settings: branch protection, required checks, secrets, variables.

## Mobile parity progress (updated)

Status as of latest commit. Screens built and wired:

- M4: settings (API keys, connectors), onboarding checklist, documents.
- M5: employees (list/search/filter/create/detail/end-employment/pay-terms/tax-profile/status), departments/teams/locations, team leave, timesheets, documents, onboarding.
- M6: pay runs (list/calculate/approve/post), expenses (list/approve/pay), timesheets (approve/reject).
- M7: invoices (list/filter/create/record payment/void/hold/release/write-off), bills (list/filter/create/approve/post/hold/release), journals (list/post/reverse), reports (trial balance/P&L/balance sheet/aging), VAT returns (list/file), month close/periods, bank accounts, unmatched lines, aging.
- M8: settings (API keys, connectors).
- Cross-cutting: More hub scaffold (not wired).

Still open: hiring, growth, records claims, employee edit, invoice/bill detail/send, receivables/statements, P&L/BS/CF detail, journals detail, chat upgrades, agents page, push deep links, restore page, step-up MFA, caching, WorkManager, accessibility, tests, docs parity table.

## Order of work

1. Phase 0 decisions (now).
2. Phase 1 purge (small, low risk).
3. Phase 2 release plumbing (small, unlocks installable builds).
4. Phase 3 in order: M4 → M5 → M6 → M7 → M8. Each group ships an APK build.
5. Phase 4 verify and Phase 5 push/release once you approve the final diff.
