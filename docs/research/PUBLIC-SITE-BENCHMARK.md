# Public site benchmark

Date: 16 December 2026.
Scope: Xeem public pages at launch compared with the platforms the owner named.

## Pages we studied (visited, not only searched)

| Platform | Pages opened | What we saw and used |
|---|---|---|
| Anthropic | `/`, `/company` | Mission-led copy, plain principles, a Company page with purpose and values. We used this for the About page and the calm, high-contrast type. |
| Rillet | `/`, `/product/continuous-close-ledger`, `/security`, `/pricing` (help page seen) | Deep mega menu, product page with a hero, three value points, feature blocks, customer quote, related products, FAQ. Security page with role access, period locks, audit commitments, certification section. Pricing is quote-only. We mirrored the deep product pages, security matrix, and honest quote-only pricing. |
| Campfire | `/`, `/ember`, `/core-accounting` | Strong one-line hero, product tour, bento features, human-in-the-loop section, FAQs on every product page. We used the product-page depth and FAQ pattern, without invented customer logos. |
| Ramp | `/`, `/security`, `/pricing` | Glassy floating header, bento "one platform" cards, agent framing, pricing with plan cards, comparison table, FAQ. We used the floating glass header, plan cards, and comparison table. |
| Digits | `/`, `/pricing`, `/security/` | Outcome-led copy, security layers, trust status, clear calls to action. We used the layered control cards and plain-language trust copy. |
| Cursor | `/`, `/pricing` | Short, direct sentences; tabbed product preview; "who it is for" and "what's new" sections. We used the compact top nav, tabs in the hero preview, and direct copy. |
| OpenAI | `/about/` | Clean corporate About page: mission, structure, links to more. We used a short, clear About structure with values and scope. |
| Apple | `/business/` | Generous whitespace, very large type, product-led story, facts with footnotes, FAQ accordion, small local nav. We used the big typography, wide breathing room, and honest fact labels. |

## Xeem public site: what shipped

| Page | Purpose | Main sections |
|---|---|---|
| `/` | Landing page | Hero with live tab preview (Waiting, Agents, Books), sectors strip, old-way/new-way values, four modules, how it works, control dark section, rules-as-data, a day with Xeem, comparison, roles, FAQ, CTA |
| `/product` | Product overview | Four pillars, shared core, platform layers, platform surface (8 items), configure/compose/extend, FAQ |
| `/product/agents` | Agents and controls | How a task runs (4 steps), Ask vs Auto, review panel, task grid, "never" dark section, FAQ |
| `/product/finance` | Accounting and finance | Payables, receivables, ledger; capture-to-report flow; 8 reports; multi-entity/currency; buying and stock; controls; FAQ |
| `/product/payroll` | Payroll | Five-step run, country packs (6), workspace features, time to pay, honest limits, FAQ |
| `/product/people` | People and HR | Hire/grow/work/reward, dated record, privacy by role, sensitive HR cases, learning register, FAQ |
| `/solutions` | Who it is for | Six organisation types, group structure, six roles, country rules, FAQ |
| `/pricing` | Pricing | Three plans, four pricing factors, full comparison table, FAQ. Quote-only, no invented prices |
| `/security` | Security and trust | Six control layers, agent capability matrix, data protection, honest certification status, reviewers, FAQ |
| `/about` | Company | Why Xeem exists, eight beliefs, how we build, what we do not do, links |
| `/contact` | Contact | Real form saved by the Go API (topic routing, validation, honeypot, rate limit), side cards, next steps |
| `/terms`, `/privacy` | Legal | 15-section terms and 15-section privacy policy with table of contents |
| `/login`, `/signup` | Auth | Moved off `/` to their own routes. Landing is now `/`. Deep links return after sign-in. |
| 404 | Not found | Branded page with navigation and useful links. Returns HTTP 404. |

Also shipped: `robots.txt`, `sitemap.xml`, per-page titles and descriptions, Open Graph basics, skip link, keyboard focus styles, reduced-motion support, real Chrome tests at 1440, 1024, 768, and 390 widths.

## Benchmark after build

| Check | Peers | Xeem | Result |
|---|---|---|---|
| Clear hero promise + preview | All peers | "Work done by agents. Approved by people." with tabbed product preview | Meets |
| Navigation depth | Rillet, Campfire, Ramp | Glass nav with product mega menu + grouped mobile drawer | Meets |
| Deep product pages | Rillet (10+), Campfire (3) | 5 product pages with multiple sections + FAQ | Meets for launch scope |
| Pricing transparency | Ramp, Digits, Cursor show prices; Rillet is quote-only | Quote-only with 3 plans, factors, comparison table | Meets Rillet model; no fake prices |
| Security/trust | Rillet, Digits, Campfire | Six layers, agent matrix, honest certification status | Meets in content; no audit badge yet (on purpose) |
| Customer proof | All peers show logos/quotes/case studies | No fake logos, quotes, or customer counts | Gap: needs real customers after launch |
| Legal pages | All peers | Full terms and privacy | Meets; needs counsel review |
| Responsive | All peers | 390, 768, 1024, 1440 checked; no overflow | Meets |
| Speed / assets | All peers use photos/video | Pure HTML/CSS/SVG, two font files, no images or trackers | Meets / lighter |
| 404 and auth routing | Standard | Branded 404, `/login`, `/signup`, `/onboarding` | Meets |

## Honest gaps before or after launch

1. No real customer logos, quotes, case studies, or numbers. We left them out rather than invent them.
2. No blog, changelog, help center, or docs section yet. These need real content and ownership.
3. No analytics or consent banner. The site has no ad trackers or non-essential cookies; add analytics only with a real need and a consent decision.
4. Legal pages are a solid baseline, not legal advice. A qualified adviser should review them with the real Xeem entity, address, and governing law.
5. Security page states no independent audit is complete. Add the report and badge only after it is earned.
6. Pricing is quote-only pending the owner's price list. The page is ready to take numbers when set.
7. Set `NEXT_PUBLIC_SITE_URL` in production so metadata, `robots.txt`, and `sitemap.xml` use the real domain.
8. New signup → onboarding was not run end to end in this pass; login and deep-link return were tested in the browser.
