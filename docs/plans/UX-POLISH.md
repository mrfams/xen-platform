# UX polish plan

Fixes for the Android app and the API it calls.

## 1. Country, currency and worker type pickers
- Build one shared `XeemSelect` bottom-sheet picker with search, selected check mark and optional "Add new" row.
- Use it for every selector: org type, country, currency, time zone, nationality, worker type, pay kind, pay frequency, filing status, bank account currency.
- Add `GET /v1/worker-types` and `POST /v1/worker-types`. Seed default types (employee, contractor, intern, part-time, volunteer) for every org, and allow adding more from the picker.
- Nationality is a country picker from `/v1/reference`; no free text.

## 2. Me tab: Onboarding, Aging, Settings
- Aging: parse `/v1/reports/aging` and show receivables and payables by bucket with money totals, not raw JSON.
- Onboarding: show new-hire checklists grouped by employee, allow starting a standard checklist for an employee and marking steps done or skipped.
- Settings: show real settings (organization summary with edit link, appearance, API keys, connectors, about) instead of an empty page.

## 3. Person detail
- Clean profile card and details section with edit sheet (job title, email, phone, worker type picker, nationality picker, date of birth).
- Pay terms: clear cards and an add-term sheet using pickers and a date picker.
- Tax profile: plain language screen. Show generic fields for all countries; show US-only fields only for US orgs. Explain what each field changes.
- One status section with allowed moves explained (on leave = still employed, not working; end employment = exited with end date; rehire = active).

## 4. Month close
- Tap a period to open a review sheet that runs the checklist first and shows each check with its detail.
- Lock only from the review sheet; if checks fail, explain and offer "Lock anyway" with confirmation.
- Reopen opens a sheet with a reason field (5 characters minimum) and shows validation errors there.
- Allow creating a period when none exists.

## 5. Journals
- Add search, status filters, line details in the detail sheet, and the organization currency.
