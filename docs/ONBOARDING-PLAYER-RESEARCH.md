# Onboarding research - what real players ask - 2026-12-13

No code changed. For user decision. Current /setup page NOT approved.

## HR / payroll platforms ask the organisation first

### Gusto (payroll + HR)
Source: https://support.gusto.com/article/100758300100000/Gusto-onboarding-guide-for-employers
1. Who will you pay? Myself as employee / US employees / non-US employees / US contractors / non-US contractors / vendors (paid by invoice).
2. Questions on payroll, team, business details. System recommends a package. User can Edit each recommendation.
3. Add another admin (optional choice).
4. Company address + phone. Mailing address can differ.
5. Federal tax: company type (sole proprietor, C-corp...), legal entity name (must match tax records), trading name, IRS form (941 or 944), IRS address.
6. Bank account, verify (instant login or small test deposits, 1-2 days).
7. Pay speed choice.
8. Pay schedule: system recommends weekly/biweekly/semi-monthly/monthly from who you pay. User can edit.
9. Own employee profile. Then add team, state tax, sign documents.
Note: Later steps change based on answers in step 2. Some steps only appear if needed.

### Rippling Payroll
Source: https://www.rippling.com/blog/how-to-sign-up-for-rippling-payroll
Registration asks 7 things only: company name, your name, email, phone, number of employees, HQ country, have you run payroll before.
Then a 15-step checklist in order, each step opens after the last: company details (filled from registration), addresses, registration/tax numbers, bank account, upload bank proof, verify bank, verify identity, add employees, add contractors, admin profiles, pick payroll bank account, pay schedules, tax forms, signatory, send invites.

### QuickBooks Payroll
Source: https://quickbooks.intuit.com/learn-support/en-us/help-article/payroll-setup/get-started-quickbooks-online-payroll/L0Tgxbdg0_US_en_US
Asks: have you paid employees this calendar year? Start date for paying. Main business address (work place decides tax duty). Payroll contact. Tax numbers (federal EIN, state accounts). Then each employee: details, pay, bank, leave balances if any.
Multiple work locations can be added later, when adding employees.

### ADP (advice, not a product flow)
Source: https://www.adp.com/resources/articles-and-insights/articles/p/payroll-setup
7 steps: tax ID number, classify workers, withholding forms from employees, benefits, pay schedule, choose payroll system, keep records.

## Accounting platforms ask company facts first, then books

### Xero
Sources: https://central.xero.com/s/article/Start-using-Xero-AU and https://capitalhill.co.nz/xero-set-up-nz-chart-of-accounts-gst-and-bank-feeds/
Create organisation: organisation/trading name, legal name, registered address, organisation type (company / sole trader / partnership), industry, company registration number, tax number (VAT/GST/IR number if registered).
Financial settings at the same time: financial year end (hard to change later; system defaults 31 Dec or 31 Mar if user does not choose), base currency, time zone, conversion/start date.
Then: default chart of accounts is given by industry; adapt it before entering transactions. VAT/GST scheme can stay "None" until actually registered. Bank accounts + opening balances. User can start using Xero as soon as the organisation is added; full setup can follow.
Industry choice pre-fills a relevant chart.

### QuickBooks Online
Sources: https://thetechhacker.com/2026/12/04/set-up-quickbooks-online-small-business and https://samslist.com/blog/quickbooks-online-setup-new-business
Signup questions: industry, entity type, what you want to track. Then company settings: legal name, tax ID, address, fiscal year start, tax form, accounting method (accrual or cash). Connect only business bank accounts. Build a short chart of accounts. Opening balances and start date before transactions. Sales tax set up only after registration. Invite accountant later.

## Agentic setup (agent does the work, human confirms)

### Flowwork Setup Assistant - closest to company setup
Source: https://www.flowwork.ai/ai/agents/setup-assistant
User tells the agent in plain words, e.g. "40 people in Bangalore and Pune, 5-day week, 9:30 to 6:30, 12 casual and 12 sick leaves, salaries on the last working day".
Agent plans, per module the company uses: departments and job titles, offices, holiday lists, leave types, weekly offs and shift, pay schedule, provident fund / ESI / professional tax, expense categories and limits.
Agent shows what it will create and what already exists. Asks short questions for anything missing. Never guesses legal/tax details. Applies each section only when user confirms. Existing settings kept unless user chooses change. Admins only.

### Microsoft Dynamics 365 HR Onboarding Agent
Sources: https://learn.microsoft.com/en-us/dynamics365/human-resources/hr-onboarding-agent-for-hr
Agent drafts worker records from recruitment data and documents. Recommends checklists and leave plans. HR reviews and confirms everything before anything is saved. No retyping.

### Factorial Onboarding Agent (ONE)
Source: https://help.factorialhr.com/en_US/onboarding-agent
One ticket per new hire. One task per step. Agent does steps it has tools for. Every other step becomes a task for a named person, with what is blocked and what is needed. No approve button - reply in ticket moves it on.

### Payhawk Implementation AI Agent
Source: https://payhawk.com/help/setup-ai-agent
Personalises setup by subscription, use case, current state. Does first the steps that let you start sooner (connect accounting, cards, funding). Skips steps not needed yet. Defers low-priority setup to later.

## Pattern across all players

1. First identify the organisation: legal name, trading name, type (company / sole trader / partnership), country, address, industry, size (number of people), currency, financial year end. These decide tax forms, currency, reports. Some are hard to change later (financial year end).
2. Then ask the situation: who you pay (myself / employees / contractors / vendors), in which country they work, have you paid people before this year, when do you want to start. Answers change which steps appear.
3. The system recommends a draft (pay schedule, package, chart by industry). User edits/confirms.
4. Steps run in order, but many can wait: bank verification takes 1-2 days, tax/VAT can stay unset until registered, departments and extra locations can be added later, employees can be invited to fill their own details.
5. Agentic versions: user speaks in plain words; agent drafts section by section; shows what exists vs what it will create; asks only for missing facts; never guesses tax/legal facts; applies only on confirm; missing items become tasks for later.

## Where current Flow /setup fails this pattern

- Asks country (as a 2-letter code), who you pay, pay frequency. That is step 2 of the pattern, with step 1 missing.
- Never asks: legal/trading name check, organisation type, industry, number of people, address, currency, financial year end, paid before / start date.
- Pay frequency asked flat, not recommended from who you pay (Gusto) and not tied to employees vs contractors.
- "Install country pack" is our internal word. No player shows this. They show the result: company tax details, chart of accounts, tax rules.
- Fixed buttons, no agent drafting. Flowwork/Microsoft pattern needs the agent to draft and confirm per section.
- Asks for a country code. Players use a country list (Rippling HQ country). A new user may not know codes, and our currency is silently wrong if code is wrong.

## Open decision for user

Hybrid recommended: short factual questions first (organisation facts user must give exactly - agent must not guess these), then agent in chat drafts the plan section by section (Company, Tax, Pay, Books, People), confirm/edit/skip per section, missing items to Later list. Same as Flowwork + Gusto/Rippling/Xero facts.
Needs a server model key for real agent chat. Without a key, buttons can collect facts but agent drafting cannot run.
