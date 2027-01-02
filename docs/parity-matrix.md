# Flow parity matrix (web vs Android)

Date: 2027-01-02. Status: draft.

Legend: W = web has it, M = mobile has it, both = on both sides, gap = only one side.

## Core navigation
| Area | Web | Mobile | Status |
|---|---|---|---|
| Today / home | /today, /home | Today tab | both |
| Waiting / approvals | /waiting | Waiting tab | both |
| Time | /me (time) | Time tab | both |
| Pay | /payroll | Pay tab | both |
| Me / profile | /me | Me tab | both |
| Chat | /chat | ChatList/Conversation | both |
| Search / browse | shell palette | none | gap (M missing) |

## Employee self-service
| Area | Web | Mobile | Status |
|---|---|---|---|
| My payslips | /me | PayslipDetail | both |
| My leave | /me | LeaveScreen | both |
| My documents | /me | DocumentsScreen | both |
| Bank change request | /me | MeScreen bank sheet | both |
| Tax forms | /me | TaxProfileScreen | both |
| My timesheets | /me | TimesheetsScreen | both |
| Clock in/out | /me | Today/Time | both |

## Manager
| Area | Web | Mobile | Status |
|---|---|---|---|
| Team list | /team | MembersScreen | both |
| Leave approvals | /team | LeaveTeamScreen | both |
| Timesheet approvals | /team | TimesheetsScreen | both |
| Team cost | /reports | none | gap (M missing) |

## Finance (accounting)
| Area | Web | Mobile | Status |
|---|---|---|---|
| Invoices | /accounting, /receivables | InvoicesScreen, InvoiceCreateScreen | both |
| Bills | /accounting | BillsScreen, BillCreateScreen | both |
| Journals | /accounting | JournalsScreen | both |
| Reports (TB/PL/BS/CF/aging/GL) | /reports, /accounting | ReportsScreen | both |
| VAT returns | /vat | VatScreen | both |
| Periods / close | /close, /accounting | PeriodsScreen | both (close checklist M partial) |
| Bank accounts | /accounting | BankAccountsScreen | both |
| Unmatched lines | /accounting | UnmatchedLinesScreen | both |
| Expenses | /payments? /accounting | ExpensesScreen | both |
| Aging | /accounting | AgingScreen | both |
| Customer statements | /statements | none | gap (M missing) |
| Payment runs | /payments | none | gap (M missing) |
| Fixed assets | /accounting | none | gap (M missing, view-only candidate) |
| Budgets | /accounting | none | gap (M missing, view-only candidate) |
| FX | /accounting | none | gap (M missing, view-only candidate) |
| Opening balances | /accounting | none | gap (M missing) |
| Receivables holds/write-offs | /receivables | none | gap (M missing) |

## HR
| Area | Web | Mobile | Status |
|---|---|---|---|
| Employees list/detail/create | /employees | EmployeesScreen + detail + create | both |
| Departments/locations | /organization | OrgStructureScreen | both |
| Onboarding | /lifecycle | OnboardingScreen | both |
| Hiring (ATS) | /hiring | none | gap (M: link to web) |
| Cases | /cases | none | gap (M: link to web) |
| Policies | /policies | none | gap (M: link to web) |
| Growth/performance | /growth | none | gap (M: link to web) |
| Learning | /learning | none | gap (M: link to web) |
| Settlement estimator | /settlement | none | gap (M: link to web) |
| Access admin | /access | MembersScreen (partial) | gap (M partial) |
| Organization settings | /organization, /settings | OrganizationScreen, SettingsScreen | both |
| Packs | /packs | none | gap (M: link to web) |
| Rules authoring | /rules | none | gap (M: link to web) |
| Workflows/docs | /workflows | none | gap (M: link to web) |
| Restore paused company | /restore | none | gap (M missing) |
| Agents/recurring jobs | /agents | none | gap (M: link to web) |
| Settings/import | /settings/import | none | gap (M missing) |
| Settings/sso | /settings/sso | none | gap (M missing) |
| Settings (company) | /settings | SettingsScreen | both |
| Admin tax profile | /employees | TaxProfileScreen | both |
| Documents | /accounting? /me | DocumentsScreen | both |

## Mobile-only (web has no equivalent screen)
| Area | Mobile | Web | Decision |
|---|---|---|---|
| Aging (dedicated screen) | AgingScreen | (inside accounting) | keep mobile; web already covers via accounting |
| Bank accounts (dedicated) | BankAccountsScreen | (inside accounting) | keep mobile |
| Unmatched lines (dedicated) | UnmatchedLinesScreen | (inside accounting) | keep mobile |
| Timesheet detail | TimesheetDetailScreen | (inside team/payroll) | keep mobile |
| Payslip detail | PayslipDetailScreen | (payslip view) | keep mobile |
| Tax profile | TaxProfileScreen | (employee detail) | keep mobile |

## Web-only by design (mobile links out)
rules authoring, workflows/docs, packs, hiring, cases, policies, growth, learning, settlement, receivables holds, statements send, payments runs download, access admin deep, organization deep, agents, import, sso.

## Shared foundations status
- Money input: web MoneyInput exists; mobile MoneyField exists (thousand separators, numeric-only) and is used on invoice/bill create, pay sheets, bank accounts, employees pay terms, tax profile.
- Date input: web DatePicker exists; mobile FlowDatePicker exists and is used on invoice/bill create and pay sheets.
- Pickers: mobile FlowSelect exists and is used for currency, country, and ref data; NumberField filters numeric inputs.
- Empty/loading states: mobile EmptyState/LoadingState/SkeletonList exist and are used on most list screens.
- Error banner: exists both sides.
- Web-only admin screens: mobile MeScreen now links out to the web app via BuildConfig.WEB_BASE_URL.

## Next action
Run Android build in CI and Neon migration verification; finish owner items outside code scope.