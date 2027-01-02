# Data subject request procedure

Version 1.0, 31 December 2026. Owner: privacy lead. Review: yearly.

A data subject is a person whose personal data Xeem processes. This procedure
covers access, correction, export, deletion, restriction and objection
requests. Most requests come from employees of a customer company. The
customer is the controller and Xeem is the processor. Send requests from a
company to that company first, unless the law says the person may ask Xeem
directly.

## 1. Receive and log

1. Any request that arrives by email, contact form or post goes to the privacy
   lead within one business day.
2. Open a row in the request log with: date received, name, contact, company,
   request type, and legal deadline (one month under GDPR, extendable by two
   months for complex cases).
3. Do not ask for more data than needed to find the person. Never ask for a
   password or a full ID document by email.

## 2. Identify and route

1. If the request comes from a customer company, forward it to that company's
   owner and record the date. Help the owner use the self-service tools. The
   customer answers the person; Xeem helps and keeps evidence.
2. If Xeem must answer directly, verify the person's identity with the email
   on the account or another low-friction check.
3. If the request is clearly unfounded or excessive (for example repeated
   copies), state why in writing and offer the fee or refusal path in the DPA.

## 3. Fulfil each request type

| Request | How |
| --- | --- |
| Access or copy | Company owner exports company data (JSON) and the person's record on `/me`. The audit log CSV shows access history. |
| Correction | Company owner or manager edits the record. Payroll history keeps the old version by design for tax law; explain this in the reply. |
| Export (portability) | Company owner uses the JSON export and/or the employee data export. |
| Deletion | Company owner closes the company and uses the 30-day restore window, then the two-person purge (`POST /v1/organizations/{id}/purge`, second owner approves). A person removed from a company is deleted or anonymised after the customer confirms. |
| Restriction or objection | Company owner pauses the company or removes the person's access. |
| Breach notice | Follow `docs/engineering/ONCALL.md` and the DPA notice times. |

Records kept under tax and employment law (payroll, journals, audit rows) are
not deleted on request while the law requires them. Tell the person which
records remain, why, and for how long. See `docs/engineering/DATA-GOVERNANCE.md`.

## 4. Reply and close

1. Reply in plain language. Say what was done, what was not done, and why.
2. Give the date and the person who answered. Keep the reply in the log.
3. Close the row with the date. Keep the log for three years.
4. If the person complains, give them the right to complain to their data
   protection authority. Tell the customer company about any complaint.

## 5. Records

Keep in the request log: request date, type, company, action, reply date and
owner. Keep no special-category data in the log itself. Report request counts
and response times to the privacy lead each quarter.
