# PMS API Simplification Recommendations

Oct 24, 2026 · Analysis of `openapi-bundled-2026-10-24v2.yaml` (API v1.32.0)

## Executive summary

The v1.32.0 spec exposes **980 operations on 817 paths** across 67 top-level path prefixes; a realistic target is **roughly 600–650 operations** (about −35 to −40%) without losing any capability. The size comes less from the domain than from four habits: deprecated routes that outlived their sunset, three coexisting ways to change state, the same business concept served by several resource families, and an untyped contract that pushes complexity into clients.

- **105 operations are already deprecated**, and every sunset date in the spec except 2026-12-31 (2026-04-27, 07-31, 08-11, 10-01) has passed as of today. Removing them is the cheapest 11% cut.
- **State changes use three patterns at once**: PATCH-with-action, legacy POST verbs, and a separate POST `/transition` (leases, prospects, maintenance requests). 86 live action-verb routes still bypass the PATCH convention the team already chose.
- **Overlapping families**: 5 statement families, 4 settlement flows, 6 payment-recording entry points, 5 analytics/KPI namespaces, 13 search POSTs, 24 health-ish paths, 2 WebSocket endpoints and 9 SSE streams, 3 configuration systems.
- **Weak contract**: 648 of 980 operations (66%) document only the generic `APIResponse` as their success body, 175 request bodies are a bare `type: object`, 740 operations have no `operationId`, and there are 5 different Money schemas mixing major and minor units.

The recommendations below are ordered by payoff per unit of effort: delete first, then converge patterns, then merge families, then harden the contract so the surface stays small.

## Surface by the numbers

Two thirds of operations return an untyped envelope and 11% are already deprecated, so the spec is both larger and vaguer than the product needs.

| Measure | Value | Why it matters |
| --- | --- | --- |
| Paths / operations | 817 / 980 | GET 482, POST 345, PUT 62, PATCH 52, DELETE 39 |
| Deprecated operations | 105 (11%) | All but one sunset date already passed |
| Live action-verb routes (POST/PUT `/{id}/verb`) | 86 | Contradict the PATCH-with-action convention |
| Top-level path prefixes | 67 | Several are one-route namespaces (`/rental`, `/collections`, `/transactions`, `/ws`) |
| 2xx body = bare `APIResponse` | 648 (66%) | Clients cannot generate types; `data` is untyped |
| Request body = bare `type: object` | 175 | No validation contract at all |
| Operations without `operationId` | 740 (76%) | SDK method names are generated from paths |
| Tags used / declared | 143 / 122 | 33 used but undeclared, 12 declared but unused |
| Schemas / unreferenced | 291 / 33 | e.g. `SalesListing`, `SalesOffer`, `Owner`, `UserPreferences` never referenced |
| Money schemas | 5 | `Money`, `MoneyAmount`, `MoneyDTO`, `MoneyInput`, `MoneyResponseDTO`; major vs minor units differ |
| Pagination styles | 4 | `page`+`limit`, `page`+`page_size`, `limit`+`offset`, shared `PageParam` |
| Public (unauthenticated) operations | 40 | Includes mock checkout pages and health probes |

![Sixteen prefixes hold most of the API surface: 617 of 980 operations (63%); 67 of them already deprecated](ops-by-prefix.png)

*Source: openapi-bundled-2026-10-24v2.yaml · operations per first path segment, top 16 of 67*

`/owners` alone carries 102 operations because it mixes the owner record, owner portal (`/owners/me/*`), statements, advances, payment waves and groups; maintenance and sales hold the most deprecated routes.

## 1. Quick wins: delete what is already dead (≈ −120 operations)

These need no design decisions, only a check of production access logs (the Prometheus counter `rental_legacy_action_verb_calls_total` and gateway logs) to confirm zero traffic.

| Action | Operations removed | Evidence in the spec |
| --- | --- | --- |
| Remove all 105 deprecated operations, including the 410 lease PUT and the deprecated alias routes | ≈ 104 | Sunsets 2026-04-27 (`/properties/owner/{owner_id}*`), 2026-07-31 (rent-payment verbs), 2026-08-11 (tenant and outbox verbs), 2026-10-01 (invoice, expense, schedule, import verbs) |
| Remove deprecated routes with no sunset (maintenance, sales, contractor verbs, `POST */search`) | included above | Marked `deprecated: true` with no date: set 2026-12-31 and remove with the document templates |
| Delete `PUT /leases/{id}` | 1 | Documented as "Removed — returns 410 Gone" yet still listed |
| Drop alias namespaces: `/analytics/agency/reports*`, `/renter-statements/me*`, `/tenants/current/lease-numbering*` | 13 | Each duplicates `/reporting/jobs`, `/renters/me/statements`, `/numbering/lease` (9 of the 13 are already counted as deprecated) |
| Move mock checkout pages `/c/{token}*`, `/webpayment/{token}*` out of the public spec | 6 | Mock-only; ship them in a dev-only spec or behind a build flag |
| Remove test/debug endpoints from the public contract: `/notifications/test/*`, `/schedules/debug/cron-status`, `/schedules/{id}/test` | 5 | Keep as internal admin routes |
| Collapse `/ws` and `/realtime/ws` | 1 | Identical description and message types |
| Clean metadata: declare the 33 undeclared tags, drop the 12 unused ones, delete the 33 unreferenced schemas | 0 ops | Shrinks the docs and generated SDK |

Also fix the stale prose that misleads integrators: the info block says the default page size is 10 and the parameter is `limit`, while most new endpoints use `page_size` defaulting to 20; several descriptions still reference a `/rental/` prefix (`/rental/renters/me`, `/rental/payments/{id}`) that the paths no longer have.

## 2. One way to change state (≈ −60 operations)

Finish the migration you started: every lifecycle change is `PATCH /{resource}/{id}` with an `action` discriminator, and `GET /{resource}/{id}/transitions` is the only companion route. Today leases and prospects accept the same transition three ways (PATCH action, `POST /{id}/transition`, legacy verbs), and 86 live verb routes never got the PATCH form.

**Rules to adopt**

1. `PATCH` with `action` changes state; `PATCH` without `action` edits fields; mixing them returns one shared error code `BODY_MIXES_TRANSITION_AND_EDIT` (today there is also a `TENANT_` prefixed variant and lowercase `outbox_action_*` codes).
2. Action names are snake_case everywhere. Today kebab (`mark-paid`, `write-off`, `second-approve`, `initiate-settlement`) and snake (`sign_owner`, `no_show`, `apply_late_fee`, `convert_to_renter`) coexist, sometimes in one resource family.
3. Each PATCH body is a `oneOf` with `discriminator: action`, one typed schema per action, instead of `additionalProperties: true`. Most current action bodies (agreements, owners, advances, offers, viewings, leases, prospects) accept anything.
4. Keep `GET /{id}/transitions` (useful for UI buttons) but delete the three `POST /{id}/transition` routes on leases, prospects and maintenance requests.

**Live verb routes to fold into PATCH**

| Family | Routes today | Becomes |
| --- | --- | --- |
| Owner statement review | 9 POSTs: open-review, refresh, defer-line, annotate-line, finalize, mark-sent, send, discard, reopen | `PATCH /owners/{id}/statements/{sid}` actions; line notes as `PATCH .../lines/{entryId}` |
| Lease amendments and transfers | 6 POSTs: approve, reject, cancel | `PATCH /leases/{id}/amendments/{aid}`, `PATCH /leases/{id}/transfers/{tid}` |
| Lease settlement, move-out settlement | calculate, finalize (x2) | One settlement resource (section 3), `action: finalize` |
| Renter identity | verify, reject | `PATCH /renters/{id}` `verify_identity` / `reject_identity`, same as owners already do |
| Legacy owner approvals | `PUT /owners/adjustments/{id}/approve`, `PUT /owners/expenses/{id}/approve` | Delete: superseded by `/ledger-adjustments` and `/expenses` |
| Maintenance | onboarding advance/reject, work-order approve-budget, progress, preventive execute | `PATCH` on contractor onboarding, work order, schedule |
| Messaging and content | announcements publish/cancel, message-templates activate/deactivate, document templates set-default, version publish, conversation mute/unmute/read | `PATCH` on the resource; read state as `PATCH /conversations/{id}/participants/me` |
| Scheduling and batches | schedules pause/resume, payment-batches complete/retry-failed, numbering confirm, config and regulatory-profile rollback | `PATCH` actions |
| Ratings (3 routes) | `POST /{id}/rating` on requests, work orders, contractors | A `rating` field on the completion action |

Keep as POST, because they create something or are not resource state: auth and OTP flows, `/documents/generate`, report generation, clone/duplicate (they create a new resource; model as `POST /message-templates` with `source_id`), `run-now` jobs, invitation send/resend.

## 3. Merge overlapping resource families (≈ −150 to −190 operations)

The largest remaining cut comes from serving each business concept through one resource. Estimates below count live (non-deprecated) operations only.

| Concept | Served today by | Proposed single home | Est. ops saved |
| --- | --- | --- | --- |
| Reporting, KPIs, analytics | `/analytics/*` (9), `/reporting/*` (16), `/dashboards/*` (3), `/revenue/*` (7), `/financial/dashboard-kpi`, `/payments/center-kpi`, 15+ `*/stats` and `*/statistics` | `GET /{resource}/stats` per resource + `GET /reports/{key}` from a catalog + `/reports/jobs` for async | 30–40 |
| Tenant configuration | `/config` (5), `/customizations/*` (5), 20+ `/tenants/current/*` settings routes, `/documents/brand-settings` and `/automation-settings`, inspection-template and charge-schedule overrides, `/workflows/*/overrides` | `/config` registry: typed JSON knobs for fee catalog, inspection template, barème, numbering, brand | 25–35 |
| Ledger writes | renter `charges`, `payments`, `double-entry-payment`; owner `credits`, `debits`, `payouts`; agency `income`, `expense`; two batch routes; two `/ledger/filtered` routes | Ledger becomes read-only (`GET /accounts/{type}/{id}/ledger`); writes only via domain events and `/ledger-adjustments` | 11 |
| Search | 7 live `POST /search/*`, `/search/location/{city}`, `/search/price/{min}/{max}`, `/search/properties/type/{type}`, `/search/fulltext`, `/search/suggestions` | Filters + `q` on each list endpoint; one `GET /search?q=&types=` for the omnibox (suggestions via `?mode=suggest`) | 10 |
| Statements | `/statements`, `/owners/{id}/statements*`, `/owners/me/statements*` and `/owners/me/financial/statements`, `/renter-statements*`, `/renters/{id}/account-statement*`, `/renters/me/statements*`, `/tax/statements/*` | `/statements` with `party_type`, `kind` (`payout`, `account`, `tax`); one document sub-resource | 15–20 |
| Money in and out | `/payments`, `/rent-payments`, `/payments/invoice-settlement`, `/payments/vendor`, `/payments/renter-refund`, owner `payment-waves` and `transfer-orders`, `/disbursements`, `/payment-batches` | Inbound: `/payments` with allocations. Outbound: `/disbursements` (owner, vendor, renter refund, tax) + `/payment-batches` | 10–15 |
| Settlement | `/leases/{id}/settlement*` (4), `/move-events/{id}/settlement*` (4), renter-account settlement actions | `/leases/{id}/settlement`; the move-out event links to it | 5–6 |
| Realtime | 9 `/realtime/sse/*` streams, `/ws`, `/realtime/ws`, `/realtime/ws/info`, `/realtime/metrics` | One `GET /events/stream?topics=` (SSE) + one WebSocket; topics authorized per role | 10 |
| Health | `/health`, `/health/ready`, `/health/db`, `/health/inbox`, `/health/outbox` and 6 module `*/health` probes | `/health/live`, `/health/ready` (component breakdown in the body) | 8–9 |
| File access | `/files/{id}/download`, `/url`, `/inline`, `/secure/files/*` (3), `/public/files/*`, `/documents/{id}/content`, `/presigned`, statement `document/content` routes | `GET /files/{id}/content` (Range, inline vs attachment by param) + `POST /files/{id}/links` for signed URLs | 8–10 |
| Payout destinations | `/owners/{id}/bank-accounts*` (4), `/payment-destinations*`, vendor `bank_details` | `/payment-destinations` only (already polymorphic) | 4 |
| Collections list views | `/rent-payments/overdue`, `/pending`, `/due-in-range`, `/arrears`, `/collections`, `/owners/me/payments/overdue`, `/leases/active`, `/leases/expiring`, `/agreements/expiring`, `/maintenance/*/overdue`, `/emergency` | Query filters on the parent list (`status`, `due_before`, `expiring_within_days`, `priority`) | 12–15 |
| Contractors vs vendors | `/maintenance/contractors/*` writes a hidden `financial.vendors` row | `/vendors?kind=contractor`, contractor-only data as `/vendors/{id}/contractor-profile` | 5–8 |

### Notes on the three hardest merges

- **Ledger.** The spec says `/ledger-adjustments` is "the only UI-facing path for writing corrective entries" and the ledger is rebuilt by `replay-transactions-to-ledger`, yet 11 routes still post entries directly. Direct writes bypass the projector and are the likeliest source of balance drift, which is also why `/outbox/reconcile-owner-balances` exists. Removing them is a correctness fix, not just a size cut.
- **Receivables.** `rent-payments` rows carry `amount_due`, `due_date`, late fees and status, which is an invoice in all but name, alongside `/invoices`, `/invoices/runs`, `/recurring-schedules` and `/leases/{id}/invoice-preview`. Short term, align vocabulary. Medium term, make the rent installment an invoice of `type: rent` and let `/payments` allocate to invoices; this removes a whole parallel lifecycle (`process`, `clear`, `reverse`, `apply_late_fee`, `refund`).
- **Configuration.** You already built the right engine: `/config/schema`, `/config/effective`, versioned `PATCH /config` and rollback. Every per-feature settings route that reads or writes a tenant knob should become a registry key; keep bespoke editors only where validation needs a dedicated preview (numbering preview, template preview).

## 4. Make the contract consistent

These changes remove few routes but cut most of the effort an integrator spends; they also make a smaller surface stay small, because a generated SDK exposes duplication immediately.

| Area | Today | Standard to adopt |
| --- | --- | --- |
| Success envelope | `{success, message, data}` in most modules; `{status: "success" \| "error", message, data}` in documents; some responses unwrapped | One envelope `{data, meta?}` (or keep `success`) defined once as `Envelope<T>` via `allOf` |
| Errors | `ErrorResponse {success, message, error}`, auth `{error, code, message, details}`, many responses with only a description | RFC 9457 `application/problem+json` with a stable UPPER_SNAKE `code`; error codes listed per operation |
| Response typing | 648 operations document only `APIResponse` (untyped `data`) | Every 2xx references a concrete schema; CI fails on new bare `APIResponse` |
| Request typing | 175 bodies are `type: object`; action bodies use `additionalProperties: true` | Named request schemas; `oneOf` + `discriminator` for actions |
| Operation names | 740 of 980 lack `operationId` | Required, `verbNoun` form, unique; it is the SDK method name |
| Pagination | `page`+`limit`, `page`+`page_size`, `limit`+`offset`; list keys vary (`accounts`, `entries`, `leases`, `data.data`, `statements` + `total_count`) | `page`/`page_size` (max 100) returning `PaginatedData {items, total, page, page_size, total_pages, has_next}`; cursor pagination for ledgers and event logs |
| Money | 5 schemas: integer minor units (`Money`), float major units (`MoneyDTO`, `MoneyInput`), plain `number` in portal, analytics and summaries | One `Money {amount: int64 minor units, currency}`; XOF has 0 decimals, so minor = major, but EUR/USD do not. The unit example `75000000 XOF` for monthly rent suggests units are already being confused |
| Identifiers | 124 `{id}` params without `format: uuid`; mixed `{unitId}`, `{lineId}`, `{workflowType}` vs `{statement_id}`, `{job_id}` | `snake_case` path params, `format: uuid` |
| Query params | `propertyId`/`unitId` (maintenance) vs `property_id`; date ranges as `from`/`to`, `date_from`/`date_to`, `start_date`/`end_date` | `snake_case`; one range pair `date_from`/`date_to` |
| Create status | `200` on some creates (expenses, vendors, invoices, payments), `201` elsewhere | `201` + `Location`; `202` for async jobs |
| Authorization | Permissions in prose ("Requires `move:manage`") | `x-required-permission` per operation, generated from the router so docs cannot drift |
| Vocabulary | "tenant" means the agency organization while "renter" is the occupant; descriptions still say `/rental/...` | A glossary in `info.description`; consider `organization` for the agency in v2 |

## 5. Target resource map

After the merges, every business concept has one home and the published contract splits by audience, so an agency developer, a portal developer and an integrator each read a spec a fraction of today's size.

![Target: four audience-specific APIs, about 40 prefixes instead of 67](target-resource-map.png)

*Proposed target surface · 4 published specs, 9 agency domains*

The portal routes stay as `/me` aliases but share the agency handlers with a forced owner or renter filter, so a fix lands once. Platform-only operations (outbox replay, tenant health scoring, regulatory profiles, bank catalogue) move under `/admin`, which also removes the confusing overlap between `/health/*` probes and tenant-health analytics.

## 6. Roadmap and governance

Sequence the work so each phase ships independently and the frontend migrates once per family, not once per route.

1. **Clean-up (weeks 1–2, ≈ −120 ops).** Confirm zero traffic on deprecated routes from gateway logs, delete them, move mocks and test routes to a dev-only spec, fix tags and unreferenced schemas. Gate: no client 404s in staging for 7 days.
2. **Contract hardening (weeks 2–6, parallel).** Add `operationId` everywhere, typed response and request schemas, one `Money`, one pagination envelope, problem+json errors. Generate the TypeScript client from the spec and switch the frontend to it. Gate: generated client compiles with zero `any` in `data`.
3. **One transition pattern (weeks 4–8, ≈ −60 ops).** Add PATCH actions for the 86 verb routes, mark the verbs deprecated with a 60-day `Sunset`, delete `POST /{id}/transition`. Gate: legacy-verb counter at zero.
4. **Family merges (weeks 6–16, ≈ −150 to −190 ops).** In order of risk: health, realtime, search, file access, payout destinations, collection views, reporting/stats, statements, settlement, ledger writes, configuration. The ledger and receivables merges last, behind a reconciliation check.
5. **Split the published spec by audience.** Agency API, Portal API (`/owners/me`, `/renters/me`), Partner API (scoped subset for third parties), Platform Admin API (`/admin`, `/outbox`, tenant health, regulatory profiles), Public and Webhooks. Each document is a fraction of today's size even before cuts.

**Rules that keep it small**

- An API linter in CI (Spectral or Redocly) enforcing: `operationId` required, no verb segments outside an allow-list, no bare `type: object` bodies, no untyped `APIResponse`, snake_case params, `format: uuid` on ids, declared tags only.
- Every deprecation carries `Sunset` and a removal ticket; a scheduled job fails CI once a sunset date passes and the route still exists, which is exactly the state the spec is in today.
- A new top-level path prefix needs an architecture review; the target is about 40 prefixes, down from 67.
- Track one number per release: live operations. Publish it in the changelog next to the version.

## 7. Implications of the planned clients

Mobile apps, third-party integrations and Wave / Orange callbacks are still ahead, so the cheapest moment to cut is now: every route that survives into their first release becomes a contract you cannot remove without breaking an installed app or a partner. Do phases 1–3 before any of them starts building, then freeze a v1 baseline.

| Client | What it changes | Recommendation |
| --- | --- | --- |
| Mobile apps (owner, renter, field agent) | Old app versions stay installed for months; networks are slow and drop requests | Deprecation window of at least 6 months with `Sunset` headers and a minimum-app-version check; generated typed SDK; `Idempotency-Key` required on every payment and other money-moving POST; cursor pagination, `ETag` / `If-None-Match`, and lean list payloads; the portal spec is the mobile contract |
| Third-party integrations (accounting, banks, listing portals, AGIRE partners) | Outside code you do not control, needing stable scopes and quotas | A separate **Partner API** spec: OAuth2 client-credentials with scopes mapped to existing permissions (`financial:read`, `move:view`), per-client rate limits, read-mostly resources; outbound webhooks for events instead of polling, built on the event catalog and the outbox you already run |
| Wave, Orange Money, MTN MoMo callbacks | Providers call you; the webhook is the sole settlement source | One inbound route per provider, `POST /payments/webhooks/{provider}`, documented in the OpenAPI `webhooks` / callbacks section rather than as a staff endpoint; signature verification and a timestamp window; idempotent on the provider transaction id; unmatched payments land in the suspense queue, never as errors to the provider; mock checkout pages (`/c/{token}`, `/webpayment/{token}`) stay in the dev-only spec |

This adds one audience to phase 5: the published set becomes Agency, Portal (mobile), Partner, Platform Admin, and Public plus Webhooks. The Partner API should start as a curated subset of agency routes, not new endpoints, so it does not undo the reduction.
