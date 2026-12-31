# Performance budget

Targets for the signed-in web app and the public site. They are budgets, not
records: measure before you claim them.

## Budgets (mobile, 4x CPU slowdown, Fast 3G)

| Measure | Budget | Notes |
| --- | --- | --- |
| Largest Contentful Paint | 2.5 s or less | Home and Records are the pages to watch |
| Interaction to Next Paint | 200 ms or less | Buttons that call the API must show a busy state at once |
| Cumulative Layout Shift | 0.1 or less | Tables and banners must not push content after load |
| First-load JavaScript per route | 250 KB gzip or less | API pages under `app/(app)` share the shell |
| API p95 for list routes | 400 ms or less at 100 rows | Measured by the API `http.server.duration` metric |

## How to measure

1. Web: `cd apps/web && npm run build`, then `npm run start`. In Chrome DevTools,
   open Lighthouse on `/home`, `/records`, `/close`, and the public `/pricing`.
   Record LCP, INP (from a recording), CLS, and the JS transfer size.
2. API: run the load test against staging. Read the p95 per route from the
   `http.server.duration` histogram in the OTLP backend.
3. Write the numbers and the date in this file under "Last run". A number older
   than a month is not evidence.

## Known heavy spots

- `/records` loads one table per tab on demand. Keep it that way: do not load
  every tab at once.
- `/close` makes two calls on load (checklist and periods) and one when you ask
  for the comparison. Keep the comparison on demand.
- The side menu loads recent chats once and refreshes every 60 s. Do not lower
  that interval without a reason.

## Last run

Not measured yet. No staging deploy with the current build.
