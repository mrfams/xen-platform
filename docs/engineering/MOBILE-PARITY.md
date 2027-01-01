# Mobile Parity (Android APK)

Date: 2027-01-01. Scope: APK only, no Play Store bundle, no iOS.
App source: `apps/android` (Kotlin + Jetpack Compose, Material 3).

This table maps every web route group to a phone path or states why it is
web-only. A "phone path" means a screen exists in the Android app. It does not
claim the screen was visually reviewed on a device.

## Bottom navigation

| Tab | Screen | What it does |
|---|---|---|
| Today | `TodayScreen` | Start screen: alerts, waiting items, quick links |
| Waiting | `WaitingScreen` | Approvals and items that need a person |
| Time | `TimeScreen` | Clock in/out, timesheets, leave, team time |
| Pay | `PayScreen` | Payslips, pay runs (managers), pay profile |
| Me | `MeScreen` | Own record, documents, bank change, leave |

More hub: `MoreScreen` links to every other phone screen below.

## Route group parity

| Web route group | Phone path | Status | Notes |
|---|---|---|---|
| `/home` | Today tab | Covered | |
| `/waiting`, `/needs-you`, `/waiting/item` | Waiting tab | Covered | Approve/reject for allowed roles |
| `/chat` | Chat list + conversation | Covered | Propose-only for the agent |
| `/me` (pay, leave, time, documents, bank change) | Me tab + PayslipDetail, Leave, Timesheets, Documents, Time, TaxProfile | Covered | Offline punch queue with idempotency |
| `/team` | LeaveTeamScreen, Timesheets, Time | Covered | Manager scope enforced by API |
| `/lifecycle` | OnboardingScreen | Covered | First-day checklist |
| `/settlement` | More → Settlement link | Partial | Opens web-only estimate; final settlement run stays on web |
| `/hiring` | — | Web-only | ATS needs long forms, scorecards, and offer comparison |
| `/growth` | — | Web-only | Review cycles, goals, and salary bands need wide tables |
| `/reports` | ReportsScreen | Covered | Key reports and ranges |
| `/accounting` | Invoices, InvoiceCreate, Bills, BillCreate, Journals, Expenses, Periods, BankAccounts, UnmatchedLines, Aging, Vat | Covered | Detail actions limited to what a phone screen supports |
| `/receivables` | Invoices, Aging | Covered | Holds and write-offs stay on web |
| `/payments` | PayRuns, More → Payment runs | Partial | Bank file download opens the web file |
| `/statements` | Aging, Vat | Partial | Customer statement send stays on web |
| `/close` | PeriodsScreen | Covered | Open, lock, checklist |
| `/records` | Employees, Documents, OrgScreens | Covered | Search lists; full export stays on web |
| `/organization` | OrgStructureScreen, OrgScreens | Covered | Structure editing on phone; bulk setup on web |
| `/access` | SettingsScreen | Partial | Member list and role view; invitation admin stays on web |
| `/settings`, `/settings/sso`, `/settings/import` | SettingsScreen | Partial | Profile, sessions, device tokens; SSO and CSV import stay on web |
| `/payroll` | PayRuns, PayslipDetail, TaxProfile | Covered | calculate/approve for managers only |
| `/packs` | — | Web-only | Pack install and statutory review need audit context |
| `/rules` | — | Web-only | Rule authoring and test runner need an editor |
| `/workflows` | — | Web-only | Workflow and document template editors need wide space |
| `/agents` (via chat/More) | Chat + Today | Covered | Agent actions appear in waiting and chat |
| `/accounting` extras (budgets, inventory, POs, loans) | More → Accounting lists | Partial | Read lists on phone; create/edit on web |

## Cross-cutting phone features

| Feature | Where | Status |
|---|---|---|
| Offline punch queue | `PunchQueue.kt` | Covered |
| Camera / gallery upload | Me → Documents | Covered |
| Share sheet for payslips | Payslip detail | Covered |
| Native date picker | Shared form fields | Covered |
| Light/dark theme | `Theme.kt` | Covered |
| Splash and adaptive icon | resources | Covered |
| Role-aware navigation | `MainViewModel.kt` | Covered |
| MFA step-up sheet | Login flow | Partial |
| Pull to refresh and offline cache | list screens | Partial |
| WorkManager retry | punch queue | Covered |
| Accessibility (48dp, content descriptions, font scale) | shared components | Partial |
| Unit tests | `FormatsTest.kt`, queue tests | Partial |
| Compose UI tests | — | Not present |

## Web-only reasons

- **Hiring**: scorecards, references, and offer comparison need wide tables.
- **Growth**: review cycles and salary band matrices need wide tables.
- **Packs**: installing or reviewing a country pack changes pay for everyone;
  it needs the full diff and audit screen.
- **Rules**: the authoring form and test runner need code-style editing.
- **Workflows & documents**: editors need wide space and version history.
- **SSO and CSV import**: setup and error review need multi-step forms.

## Open gaps

- Step-up MFA sheet is not wired on every sensitive action.
- Payment runs do not download the bank file inside the app.
- Compose UI tests are not written yet.
- Screens were built but not visually reviewed on a device in this session.
