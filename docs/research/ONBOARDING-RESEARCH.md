# Onboarding research — what Xeem must do so any user can start

Date: 13 Dec 2026. Sources were read on the web. Links are at the end of each part.

## The problem in Xeem today

- Signup asks only company name, your name, email, password.
- No country. No currency. No company type. No "who will you pay?" question.
- The user lands on empty pages. Xeem says nothing. The user must know HR, payroll and accounting words, and must know which page to open.
- Pages are missing for departments, shifts, hours, leave, and for many employee fields. A normal user cannot finish setup by clicking.
- Result: the account is created, but the work is not done. A user with low computer skills stops here.

## What the research says

### 1. A blank first screen kills most signups

- One review of 117 B2B products found 68% drop the new user on an empty screen.
- Average activation (first real result) across 62 B2B companies is 37.5%. Most users never reach it.
- Average checklist completion is 19.2%. The median company sees about 1 in 10 users finish a checklist.
- A tour or checklist does not do the work. It only tells the user to do the work. People close the tab.

Sources:
- https://agency.uxplanet.org/blog/saas-onboarding-ux/
- https://www.empact.partners/empact-zone/user-onboarding-statistics
- https://aimdoc.ai/blog/ai-onboarding-for-saas

### 2. The agent must do the setup, not describe it

- Strong agent-led onboarding: the agent builds a complete, editable first draft from very little input. The user approves each step. The agent does not dump a wizard of questions first.
- Real results: Navattic activation rose 33% to 47% when the agent built the first draft. Bettermode rose 54% to 73% (14-day activation).
- Airtable "Omni": user describes the app in plain words. The agent builds tables, fields and records. The user edits.
- Miro and Notion: the first screen is a conversation with ready-made starting prompts, not a blank dashboard.
- Gusto AI: the agent prepares payroll (hours, bonuses, leave), flags what blocks the run, and the human approves. Approval always stays with the human.
- SAP and Oracle payroll agents: validate, explain, suggest the next action, and keep a human in control at every step.

Sources:
- https://asktenured.com/catalog/onboarding/agent-led-onboarding
- https://aimdoc.ai/blog/ai-onboarding-for-saas
- https://ui-patterns.com/blog/onboarding-is-becoming-a-conversation
- https://gusto.com/product/agents
- https://www.workday.com/en-us/ai-agents/hr/payroll.html

### 3. Safety rules that make users trust the agent

- Show the plan first. Get a clear yes for each step.
- Every key field the agent filled must be accepted, edited, or typed by the user. "Accept all" to clear the screen is a failure.
- Mark guesses clearly. A field the agent is unsure about must look different from a field it is sure about.
- The agent stops at a draft for risky or irreversible steps. The user presses the final button.
- Measure how much users change the draft, not only how fast they finish. Fast can mean the user stopped reading.

Source: https://asktenured.com/catalog/onboarding/agent-led-onboarding

### 4. How payroll products set up a new company (Gusto, QuickBooks, Xero)

All three follow the same order. None of them start with a blank dashboard.

1. Who will you pay? Myself / employees / contractors / people in other countries.
2. Where is the business? Address decides tax duties.
3. When do you pay people? Weekly, monthly, pay date.
4. Add the team: name, start date, pay rate (hourly or salary), bank details, tax number.
5. Add past pay (year-to-date) if you already paid people this year.
6. Set up tax numbers and the bank account.
7. Map payroll to accounts: wages expense, employer tax, wages payable, tax payable. The product suggests accounts and the user confirms.
8. Defer what can wait. QuickBooks says tax e-file can be done after the first payroll.

Key points for Xeem:
- Ask who you pay first. That one answer changes all later steps.
- Employees can fill in their own details (QuickBooks Workforce, Gusto self-onboarding). The owner does not type everything.
- Import from the old system (ADP, Paychex, Gusto, spreadsheet). Do not make the user retype 50 people.
- The account map is suggested by the product, confirmed by the user. The user never invents account codes.

Sources:
- https://support.gusto.com/article/100758300100000/gusto-onboarding-guide-for-employers
- https://quickbooks.intuit.com/learn-support/en-us/help-article/payroll-setup/get-started-quickbooks-online-payroll/L0Tgxbdg0_US_en_US
- https://central.xero.com/s/article/Set-up-your-organisation-with-payroll

### 5. ERP setup is a project — for big companies. Xeem must hide the project.

- Classic ERP implementation (NetSuite, SAP): discovery, design, data migration, testing, go-live. Weeks to months, with consultants.
- SAP now sells agents for this: a Data Management Assistant that finds bad data and proposes fixes for approval; a Configuration Assistant that maps old settings to new ones and builds them after approval. The human stays in control; the agent cannot yet handle every local tax rule reliably.
- Lesson for Xeem: data cleaning and account mapping are the slow parts. The agent should do these and show the result for a yes/no. The user should never see "migration workstream" or raw codes.

Sources:
- https://www.netsuite.com/portal/resource/articles/erp/erp-implementation-guide.shtml
- https://news.sap.com/2026/10/migration-and-modernization-assistants-sap-customer-cloud-erp-transformations
- https://erpstrategy.solutions/articles/ai-agents-in-an-erp-program

### 6. Design for users with low computer skills

Research on low-literacy and novice users is consistent:

- One question per screen. Show progress ("Step 2 of 5").
- Big tap targets. Choices instead of typing, where possible.
- Plain words people already use. Never use system words ("disbursement" becomes "paid into your bank").
- Numbers with an example under the box ("10 digits, like 0712 345 678").
- Voice input and read-aloud help. Photos of documents (a payslip, a bank card) beat typed forms.
- Mistakes must be cheap: show the result before saving, allow undo, say plainly what cannot be undone.
- No time pressure. Let the user stop and continue later. Remember where they stopped.
- A human or the agent must be reachable in the flow, not hidden in a help centre.

Sources:
- https://neeleshjain.com/blog/designing-for-low-digital-literacy
- https://www.digital.gov.au/policy/digital-experience/digital-inclusion-standard/inclusive-digital-design-tips
- https://www.nngroup.com/articles/empty-state-interface-design

## The Xeem plan that comes out of this research

### The first screen (replaces the blank dashboard)

After signup, the user lands on Xeem, not on empty pages. Xeem speaks first, in plain words:

"Welcome. I will set up your company with you. It takes a few minutes. You can stop any time and come back."

One question at a time, big choice buttons:

1. Which country is your business in? (list, with search; "Other" supported)
2. Who will you pay? (Myself / My team / Contractors too / People in other countries)
3. How do you pay people now? (Monthly / Weekly / I do not pay anyone yet)
4. How many people? (Just me / 2–10 / 11–50 / More than 50)

Each answer changes the path. That is what most onboarding gets wrong: questions that change nothing.

### Xeem builds a draft. The user says yes.

From those answers plus the country, Xeem installs a country pack:

- Default chart of accounts for that country (wages, tax payable, bank, sales, expenses).
- Tax rules for that country as drafts, with the rates shown in plain words: "Tax: 0 to $10,000 a year = 10%; above that = 20%."
- Standard fields for that country (tax number, social number, and so on).
- A pay schedule default.

Then Xeem shows a short plan in plain words and asks for a yes per part:

"I will now add 12 accounts, set monthly pay on the 28th, and add tax at 10% and 20%.
You can change any of it. Shall I continue? buttons: Yes, change something, skip"

Nothing risky happens without a yes. Posting real pay and sending money always need a fresh yes.

### People: three ways in, none of them typing 50 forms

1. Upload a spreadsheet or photo: Xeem reads it, shows a clean table, asks the user to fix rows that look wrong. This is the fastest path and the one low-skill users can do.
2. Invite employees: each person fills in their own bank and tax details on their phone. Xeem checks and chases.
3. Type one by one: a short form, one thing per screen ("What is Amina's pay? Monthly $6,000 or $30 an hour?"). Big buttons for hourly/salary.

For every person Xeem confirms back in plain words: "Amina — $6,000 a month. Bank ending 9876. Looks right?"

### The first real result (the activation moment)

Onboarding ends at a result the user can see, not at a tour's end:

- A test payslip for one person, calculated live, explained line by line: "Gross $6,000. Tax −$883. Net $5,117. This is a test. Nothing is paid."
- Plus one sample invoice or a live trial balance that balances.

The user can keep it, change it, or delete the test. Only then does Xeem say "Your company is ready."

### Experienced users go faster, beginners go slower — same path

- Beginner mode: Xeem explains each word once ("Gross pay means pay before tax.").
- Expert mode: the same steps, no explanations, keyboard-friendly, bulk import.
- The user can switch any time. The system is the same; only the help changes.

### After setup: Xeem keeps the company ready

- The home screen shows one next action only: "Payday is Friday. 3 people have no hours yet. Add them?" with a button.
- Xeem checks silently: missing bank details, no hours for hourly staff, tax draft not approved. It raises one item at a time, when it matters.
- Every empty page (Employees, Accounting, Payroll) shows a next step and a button, never a blank. Sample data is labelled "Example — delete me."

### WhatXeem already has vs what must be built

Already works (engine side):
- Country-scoped tax rules as data; banded tax; Pension/sickness data; contractor withholding.
- Accounts, journals, balanced trial balance; payroll draft → calculate → approve → post.
- Agent with ask/auto/full modes; approval before changes; file upload; memory.

Must be built (this is the gap the demo exposed):
1. Country + currency + "who will you pay" at signup/first screen; country packs that seed accounts, taxes, fields, pay schedule.
2. First-screen Xeem conversation (one question at a time, choice buttons, visible progress, stop-and-resume).
3. Plan-and-yes screen for the draft setup; per-field accept/edit for agent-filled values; "not sure" markers.
4. Spreadsheet/photo import for employees and customers with a plain preview-and-fix table.
5. Employee invite/self-fill link.
6. Pages or agent flows for departments, entities, cost centres, shifts, hours, leave — a user must be able to do these without an API.
7. Rule params box + rule edit/version, so account mapping can be set in the product.
8. Empty-state design on every page (one next action, labelled example data).
9. Test payslip as the activation moment; "company ready" state that tracks setup completeness on the server.
10. Progress memory on the server, so setup survives a closed tab and a new device.

## How we will know it works

- Activation = new company reaches a correct test payslip. Target: first session, under 15 minutes.
- Measure: share of signups that reach the test payslip; time to get there; edits users make to agent drafts; where users stop.
- Test with the demo method: a fresh signup in visible Chrome, no scripts, a person who has never used payroll software. If that person cannot finish, the onboarding fails — not the person.
