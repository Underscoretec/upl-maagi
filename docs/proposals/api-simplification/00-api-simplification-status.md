# API Simplification — Consolidated Status and Prioritized Backlog

**This is the single current entry point for the api-simplification effort.** Every other doc in
this folder is either a formal review (`api-review.md`,
`rest_api_review_and_optimization_recommendations.md`) or a per-migration plan. This file tracks
what is actually shipped vs pending, code-verified, and ranks what to do next.

**Status:** Living index — code-verified 2026-09-04.
**Authority note:** proposal `**Status:**` headers drift. This file and `docs/BACKLOG.md` §A are the
code-verified truth; per-doc headers were re-synced on 2026-09-04 to match.

## Revision History

| Date       | Change |
|------------|--------|
| 2026-10-24 | **v2 recommendations + incremental plan added.** `api-simplification-recommendations-v2.md` (980 ops → ~600–650 target analysis) and `v2-incremental-plan.md` (the phased execution plan + backlog reconciliation). Phases 1–3 (delete dead / contract hardening / one transition pattern) are prioritized ahead of the family merges because the planned mobile/partner/Wave clients freeze the contract. |
| 2026-10-12 | **Config-endpoints consolidation proposed** (new doc `config-endpoints-consolidation.md`). Inventoried every config endpoint — they sprawl across four namespaces (`/tenants/current/*`, `/customizations/*`, `/numbering/*`, `/tenants/current/payment-gateways`), numbering is defined twice, and the effective read is Financial-only. Phased plan (0 numbering de-dup → 1 registry schema+effective reads → 2 one `/config/*` namespace → 3 generic validated+versioned writes) toward a long-term **registry-driven config API** ("the knob registry is the contract"), building on `../customizations/13-config-schema-versioning.md`. Proposal only. |
| 2026-09-14 | **Full deprecation audit + spec drift closed.** Cross-referenced every deprecated/410 route in code against `deprecated: true` in the spec (~113 endpoints). All action-verb batches were already correct; the drift was elsewhere and is now fixed: marked `deprecated: true` on the un-flagged `POST …/search` endpoints (leases, renters, rent-payments, maintenance requests/work-orders/contractors, properties) and on `PUT /leases/{id}` (returns 410); **added** the deprecated verb ops that were missing from the spec entirely (`/prospects/{id}/{start-vetting,convert-to-renter}`, `/tax/accounts/{id}/{suspend,activate}`, `/imports/jobs/{id}/{post-ledger,skip-ledger}`) plus the live `POST /leases/{id}/transition`, and wired all seven new path-items into `openapi.yaml`; removed reverse-drift `deprecated: true` from `GET /expenses/statistics`; collapsed the lease lifecycle verbs' dual tags so Swagger stops double-listing them. Left the orphaned `/viewings*` + `/listings/sales*` 410 items (not referenced by `openapi.yaml`, slated for deletion) — backlogged. Verified: all path files parse, no duplicate keys, every new `$ref` resolves. |
| 2026-09-14 | **OpenAPI spec synced to the owner/sales/rental/financial batch.** The batch's code shipped the PATCH dispatchers + verb deprecations but hadn't updated the spec. Added the canonical `patch:` operations (owners, agreements, owner-advances, sales viewings/offers, renters, prospects, renter-accounts, financial payments; extended the existing PATCH on listings/leases/rent-payments/ledger-adjustments/payment-destinations with their action enums) and marked every migrated action-verb POST `deprecated: true` with a successor note, across `paths/{owners,sales,rental,financial}.yaml` (openapi 1.30.0→1.31.0). NOTE: the Spectral `maagi-no-verbs-in-paths` rule stays at `warn` — it matches path strings regardless of `deprecated`, so it can only flip to `error` once the deprecated verb paths are actually removed (410/delete phase), not now. |
| 2026-09-14 | **Financial PATCH-on-action shipped (item 6 — remaining workflows; same batch branch).** Invoices/expenses/disbursements/schedules were already migrated; this covers the rest. New dispatchers (peek `action`, delegate, unknown→400): `PatchLedgerAdjustment` (`submit\|approve\|second-approve\|reject\|post\|reverse`), `PatchAdvanceForOwner` on `/owners/:id/advances/:advance_id` (`approve\|reject\|write-off`), `PatchRenterAccount` on `/accounts/renters/:id` (`initiate-settlement\|complete-settlement\|write-off\|escalate`), payment-destination `Patch` (`verify`, `""`→update), `PatchPayment` on `/payments/:id` (`refund`). Dispatcher-reachable sub-handlers switched to `ShouldBindBodyWith`; all legacy verb POSTs deprecated via `financialActionDeprecation` (Sunset 2026-10-01). **Frontend switched**: `accountApi` (settlement/write-off/escalate), `paymentDestinationApi` (verify) + its unit test. e2e: `smoke-e2e-financial-transitions.sh` (dispatcher 400 + deprecation headers across all five resources; full transition happy-paths deferred — heavy financial fixtures). **Deferred/backlogged**: batch `retry-failed`/`complete` verbs (batch-processing ops, not resource-state transitions). |
| 2026-09-14 | **Owner + sales + rental PATCH-on-action shipped (item 6 — batched, one branch, no PR yet).** Three more modules migrated. **Owner**: `PatchOwner` on `PATCH /owners/:id` (`verify\|reject\|verify_identity\|reject_identity`, `""`→update); `PatchAgreement` on `PATCH /agreements/:id` (`submit\|sign_owner\|sign_agency\|terminate`). **Also wired the previously-dead `/agreements` API** — `SetupAgreementRoutes` was defined but never registered (a `:owner_id` vs `:id` wildcard clash crashed startup); aligned the owner-scoped route to `:id` and registered it, so agreements are live for the first time. **Sales**: `PatchListing` (`publish\|pause\|withdraw\|sold`), `PatchViewing` (`confirm\|complete\|cancel\|no_show`), `PatchOffer` (`accept\|reject\|counter\|withdraw`). **Rental**: leases + rent-payments already had complete PATCH dispatchers (F6/F7) — their legacy verb POSTs are now deprecated (payments already self-deprecate via a module-local helper, left as-is to avoid double-emit); **new** `PatchRenterProfile` (`verify\|reject`) and `PatchProspect` (`submit_application\|start_vetting\|approve\|reject\|convert_to_renter`). All legacy verb POSTs deprecated via shared `presentation.Deprecated` (Sunset 2027-03-15); dispatcher-reachable sub-handlers switched to `ShouldBindBodyWith`. **Frontend switched**: `agreement.ts`, `salesApi.ts`, `renterService.ts`, `prospectApi.ts` (leaseApi already PATCHed). New transition-driving e2e smokes (create→drive lifecycle via PATCH, assert status, reject invalid transitions with 4xx, verify deprecation headers, clean-by-default): `smoke-e2e-owner-transitions.sh`, `smoke-e2e-sales-transitions.sh`, `smoke-e2e-rental-transitions.sh`. Follow-ups noted: full agreement submit→sign→terminate and sales/prospect happy paths need heavier fixtures; rental's module-local payment `deprecation.go` should migrate to the shared utility. |
| 2026-09-14 | **Maintenance PATCH-on-action shipped (item 6 — full module).** All three sub-resources got `Patch<Resource>` action dispatchers: `PATCH /maintenance/requests/:id` (`approve\|reject\|assign\|complete\|cancel`), `/work-orders/:id` (`assign\|schedule\|start\|complete\|cancel\|suspend\|resume`), `/contractors/:id` (`activate\|deactivate\|suspend\|blacklist`); `""` → partial update. Dispatcher-reachable sub-handlers switched to `ShouldBindBodyWith`. All 16 verb POSTs deprecated via the shared `presentation.Deprecated` (Sunset 2027-03-15) + `deprecated:true` in `paths/maintenance.yaml` (openapi 1.29.0→1.30.0, Spectral 0 errors). **Also fixed improper rejection:** invalid transitions returned `500 "Service error"`; added `error_status.go` classifier so domain/state/validation errors map to proper 4xx (404/409/400) — verified by the smoke's negative assertions. **Frontend switched**: `maintenanceAgencyApi` (requests), `workOrderApi` (assign/start/complete), `contractorApi` (activate/deactivate/suspend). **Also exposed the previously-unwired tax `close`** as a PATCH action (service existed, no route). New transition-driving e2e smokes (create → drive full lifecycle via PATCH, asserting status + rejecting invalid transitions + deprecation headers, `--clean`): `smoke-e2e-maintenance-transitions.sh`, `smoke-e2e-engagement-transitions.sh`, `smoke-e2e-tax-transitions.sh`. Surfaced a pre-existing bug (backlogged): `work_orders_status_check` omits `scheduled`. |
| 2026-09-14 | **Engagement + tax-account PATCH-on-action shipped (item 6, first two modules).** `PatchEngagement` overloads `PATCH /engagements/:id` → `{"action":"activate\|pause\|close"}`; `PatchAccount` overloads `PATCH /tax/accounts/:id` → `{"action":"suspend\|activate"}`; `""` → partial update. Dispatcher-reachable update handlers switched to `ShouldBindBodyWith`. Deprecated the five action-verb POSTs via the shared `presentation.Deprecated` (Sunset 2027-03-15). **Frontend switched to the new endpoints**: `engagementApi` activate/pause/close and `usePropertyTaxAccount` suspend/activate now PATCH `{action}`. Existing permissions preserved (no authz-engine dependency). Spec: engagement PATCH op + `deprecated:true` on its verbs (openapi 1.28.0→1.29.0, Spectral 0 errors); tax account endpoints were already undocumented in the spec (pre-existing gap, not expanded here). Runtime-smoked: PATCH dispatch (bogus→400, valid→routed) + deprecation headers. |
| 2026-09-14 | **Schedules PATCH-on-action shipped (item 8).** Added a `PatchSchedule` action dispatcher to both schedule resources — `recurring-schedules` (new `PATCH /:id` alongside the existing `PUT`) and `expenses/schedules` (overloaded the existing `PATCH /:id`) — routing `{"action":"pause\|resume\|cancel"}` to the lifecycle handlers, `""` to a partial update. Sub-handlers reachable via the dispatcher switched `ShouldBindJSON`→`ShouldBindBodyWith` (cached-body re-read, mirroring the shipped expense PATCH). Deprecated the six `POST /:id/{pause,resume,cancel}` verbs via `financialActionDeprecation` (Sunset 2026-10-01). Spec: added the PATCH ops + `deprecated: true` on the verbs in `paths/financial.yaml` (openapi 1.27.0→1.28.0; Spectral 0 errors). Runtime-smoked: PATCH `{action}` dispatch (bogus→400, valid→routed) + deprecation headers on all six POSTs. No FE callers. |
| 2026-09-14 | **Generic query framework + POST /search retirement shipped (item 9), merged #898.** New driver-free `internal/shared/query` (op:value parser + `FilterConfig` allowlist + pgx `BuildWhere`/`OrderBySQL` + `query/gormq` GORM applier). Rolled out: **leases** & **renters** got generic-query GETs backed by **pgx read paths** (`lease_pgx_reader.go`, `renter_pgx_reader.go`) with `POST /search` deprecated; **rent-payments**, **properties**, **maintenance** (requests/work-orders/contractors) got their `POST /search` deprecated toward the existing GET (bespoke handlers / no pilot pool — pgx deferred); dead **`/listings/rentals`** block removed. Item 13 (renter-profiles dup) confirmed already gone. E2e smokes: `smoke-e2e-lease-search.sh`, `smoke-e2e-renter-search.sh`, `smoke-e2e-search-deprecations.sh`. New backlog `B-soft-delete-default` (renter hard-delete gap → soft-delete all main entities). |
| 2026-09-14 | **`/rental` namespace flattened** (extraneous-namespace removal). All five `/rental` resource groups moved to canonical top-level paths, each keeping the `/rental/*` path as a deprecated alias (Deprecation + Sunset + successor `Link` via a local `deprecationMiddleware`) for one grace period, then 410: `/rental/leases`→`/leases`, `/rental/prospects`→`/prospects`, `/rental/renters`→`/renters`, `/rental/reminders`→`/reminders`, and `/rental/payments`→**`/rent-payments`** (NOT `/payments` — the financial module owns that; a bare `/payments` would collide → gin duplicate-route panic; rent payments are a distinct resource, and the cluster is live: 8 FE consumers + rental `PaymentService`, so removal was ruled out). Route blocks extracted into closures and registered under both prefixes (no routes deleted; canonical added). Frontend service adapters, swag `@Router` annotations, and `openapi.yaml` + `paths/rental.yaml` all updated per group. Runtime-verified: API starts with no panic; canonical + alias both return 401 (registered). Parked under `/rental` by design: `renter-profiles` (already a deprecated dup of `renters` — backlog item 13; 410s in the final sweep) and `/rental/health` (ops probe). |
| 2026-09-04 | Initial consolidated status. Code-verified every migration in this folder against handlers + routes + `docs/BACKLOG.md` §A. Added the shipped-vs-pending register, the prioritized backlog, and the two-track framing (per-resource PATCH migrations vs the folder-level review backlog). Re-synced the status headers on the three PATCH-on-action docs + the jobs doc. |
| 2026-09-04 | **Tenant-admin + outbox Phase 4 shipped** (backlog items 1-2 → done). Flipped `suspend/activate/reset` and `requeue/discard` legacy POSTs to 410 Gone via `presentation.SendEndpointRemoved`. Decision made on Dev per low-traffic guidance: zero legacy callers (frontend tenant lifecycle already PATCHes; outbox verbs unused). Deleted both `deprecation.go` helper files + their `*_legacy_action_verb_calls_total` counters and the header-emission tests; replaced the outbox legacy-POST tests with 410 assertions. Routes remain registered one release for a discoverable 410 — Phase 5 (delete registrations) is next release. |
| 2026-09-05 | **Spectral guardrail armed + prospects/documents parked** (backlog items 5 → done, 4 → parked). Cleared the 6 pre-existing structural errors — 6 invalid `entry_type` examples in `financial.yaml` (they used category words `payout`/`income`/`expense`; corrected to the real `LedgerEntryType` primitives `payment`/`credit`/`debit`) and the duplicate `/properties/{id\|propertyId}/images` path (merged GET+POST under `/properties/{id}/images`, removed the dangling ref in `openapi.yaml`). Dropped `continue-on-error` in `api-guard.yml` so structural errors now block PRs; MAAGI style rules stay at `warn` pending the verb sweep. Prospects+documents pilot parked into the authz-gated verb sweep (pattern already proven; standalone pilot adds no learning). |
| 2026-09-13 | **Sales/viewing namespace pilot — deprecated property-module aliases flipped to 410.** Investigation found `/sales/*` (sales module) is already the canonical listings/viewings/offers API and the property module's `/listings/sales`, root `/viewings`, and `/listings/{listing_id}/viewings` are *already-deprecated aliases* pointing at it (Sunset 27 Apr 2026, now elapsed; frontend uses only `salesApi.ts` → `/sales/*`). So the inventory's "flatten `/sales`→`/listings`" was the wrong direction — instead retired the 9 stale alias paths to 410 Gone via `endpointRemoved`/`SendEndpointRemoved`, removed them from `openapi.yaml` (616→607 paths, v1.26.0→1.27.0). Routes kept one release for a discoverable 410; registrations + dead property handler methods deleted next release. No FE change (already off them). |
| 2026-09-05 | **Lease `PUT /rental/leases/:id` flipped to 410** (backlog item 3, lease portion → done). `UpdateLease` now returns 410 Gone via `SendEndpointRemoved` (successor: PATCH). The one remaining caller — the frontend `leaseDefaultsApi.updateLeasePaymentProfile` payment-terms update — was migrated from PUT to PATCH in the same change (the store path `leaseApi.updateLease` already used PATCH). `PatchLease` accepts the identical `{settings:{payment_profile}}` body (its `PatchLeaseRequest.Settings` field). Route kept one release for a discoverable 410. Remaining action-verb POSTs on leases (sign/activate/terminate/…) are parked behind the authz-engine sweep. |

---

## 1. Baseline — is the surface actually shrinking?

Not yet. The consolidation is real on the resources it has touched, but the total surface is still
growing because new features add endpoints faster than the migrations remove them.

| Metric | `api-review.md` baseline | Current | Source |
|---|---|---|---|
| OpenAPI version reviewed | 1.15.0 | **1.26.0** (live `docs/api/openapi.yaml`) | spec header |
| Total paths | 609 | **~617** | `grep -cE '^  /'` on each spec |
| Handler registrations (non-test) — GET / POST / PUT / PATCH / DELETE | — | **569 / 436 / 97 / 40 / 57** | route-file grep |

The GET-vs-POST-vs-PATCH skew is the whole thesis in one line: **436 POST handlers, only 40 PATCH.**
Most state transitions are still action-verb POSTs. The migrations below convert those to PATCH.

> The `openapi-bundled.yaml` in this folder is the **frozen v1.15.0 artifact the reviews were written
> against** — do not edit it. The live spec is `docs/api/openapi.yaml` (v1.26.0).

## 2. The principles in play

Three conventions from `CLAUDE-API-GUIDELINES.md` / `docs/api/API_GUIDELINES.md` drive the work:

1. **No action verbs in URLs — use PATCH-with-action.** State transitions go through
   `PATCH /resource/:id` with an `action` field in the body, not `POST /resource/:id/verb`. This is
   the primary cause of endpoint explosion (Backlog B15) and the target of every migration in this
   folder.
2. **Reuse existing endpoints before adding new ones.** Reads prefer query-param expansion on
   existing GETs. Every new route needs a "why not the existing one" justification.
3. **Query-param expansion on GETs.** Filtering, sorting, pagination, field selection, and full-text
   `q` on the collection GET, rather than a sibling `POST /search`. Detailed grammar in
   `api-review.md` §6.

## 3. Shipped vs pending — PATCH-with-action migrations

```mermaid
flowchart LR
  A[Action-verb POST endpoints] --> B[PATCH dispatcher shipped]
  A --> C[Not yet migrated]
  B --> D[Legacy POST deprecated with Sunset header]
  D --> E[Phase 4 flip to 410 then delete]
  classDef done fill:#1b5e20,color:#fff
  classDef pend fill:#b71c1c,color:#fff
  class B done
  class C,E pend
```

| Resource / migration | PATCH dispatcher | Legacy verbs | State | Evidence |
|---|---|---|---|---|
| Rental **payments** (B17 precedent) | Yes — `clear / reverse / process / apply_late_fee / refund` | deprecated, Sunset 2026-07-31 | **Shipped** | `payment_patch_handler.go:102`; routes `rental_routes.go:142` |
| Financial **invoices** | Yes — `send / mark-paid / cancel` | deprecated, Sunset 2026-10-01 | **Shipped** (#618) | `invoice_handler.go:854,866`; routes `financial_routes.go:101,105-107` |
| Financial **expenses** | Yes — `submit / approve / reject / mark-paid / void` (+ edit) | deprecated, Sunset 2026-10-01 | **Shipped** (#620) | `expense_handler.go:402`; routes `financial_routes.go:306,309-313` |
| Financial **disbursements** | Yes — `request_signature / mark_deposited / confirm / validate / cancel / fail` (+ edit) | none (new resource) | **Shipped** | `disbursement_handler.go:460`; routes `financial_routes.go:469` |
| Rental **leases** | Yes — `sign / activate / terminate / cancel / renew / convert_to_invoice_billing` | **PUT → 410 Gone** (flipped); POST `transition`/`activate`/`cancel` still live | **Shipped** (PUT removed; action-verb POSTs pending) | `lease_handler.go` UpdateLease → `SendEndpointRemoved`; routes `rental_routes.go:64-65` |
| **Tenant-admin** | Yes — `suspend / activate / reset` | **410 Gone** (Ph4 flipped) | **Shipped Ph1-4** (410) | `tenant_handler.go` SuspendTenant/ActivateTenant/ResetTenantData → `SendEndpointRemoved`; routes still registered pending Ph5 delete `tenant_routes.go:55-57` |
| **Outbox dead-letter** | Yes — `requeue / discard` | **410 Gone** (Ph4 flipped) | **Shipped Ph1-4** (410) | `outbox_handler.go` RequeueDeadLetter/DiscardDeadLetter → `SendEndpointRemoved`; routes still registered pending Ph5 delete `outbox_routes.go:35-36` |
| **Import ledger** sub-actions | Yes — `post-ledger / skip-ledger` | deprecated, Sunset 2026-10-01 | **Shipped** | `import_handler_v2.go`; jobs doc §Convergence |
| **Prospects + documents** pilot | **No** | verbs still live, not deprecated | **Parked** (fold into the authz-gated verb sweep) | `rental_routes.go:290-294`; `documents/.../routes.go:66-69,82,87,90` |
| **Schedules** (recurring + expense) | **Yes** — `pause / resume / cancel` (+ update) via `PatchSchedule` | deprecated, Sunset 2026-10-01 | **Shipped** (item 8, 2026-09-14) | `recurring_schedule_handler.go` / `recurring_expense_schedule_handler.go` `PatchSchedule`; routes `financial_routes.go` (`recurring-schedules` PATCH + `expenses/schedules` PATCH) |
| **Engagement** | Yes — `activate / pause / close` (+ update) via `PatchEngagement` | deprecated, Sunset 2027-03-15 | **Shipped** (item 6, 2026-09-14; FE switched) | `engagement_handler.go` `PatchEngagement`; routes `engagement_routes.go`; FE `engagementApi.ts` |
| **Tax accounts** | Yes — `suspend / activate / close` (+ update) via `PatchAccount` | suspend/activate deprecated (Sunset 2027-03-15); `close` was an **unwired** FE call (service existed, no route) now exposed via PATCH | **Shipped** (item 6, 2026-09-14; FE switched) | `property_tax_account_handler.go` `PatchAccount` (+ new `CloseAccount`); routes `tax_routes.go`; FE `usePropertyTaxAccount.ts` |
| **Maintenance** (requests/work-orders/contractors) | Yes — full lifecycle verbs via `PatchMaintenanceRequest`/`PatchWorkOrder`/`PatchContractor` | 16 verb POSTs deprecated, Sunset 2027-03-15 | **Shipped** (item 6, 2026-09-14; FE switched; +4xx rejection fix) | `maintenance_request_handler.go`/`work_order_handler.go`/`contractor_handler.go` + `error_status.go`; routes `maintenance_routes.go`; FE `maintenanceAgencyApi.ts`/`workOrderApi.ts`/`contractorApi.ts` |

## 4. Shipped vs pending — jobs consolidation

Convergence is shipped; only the cross-domain read façade remains. See
`jobs-endpoints-consolidation.md`.

| Piece | State | Evidence |
|---|---|---|
| Import status flattened + list paginated + dead v1 handler deleted | **Shipped** (#614/#615) | jobs doc §Convergence |
| OCR always-202 (`/ocr/jobs`) + explicit sync `/ocr/extract` | **Shipped** | `ocr_routes.go:27-28` |
| Reporting roll-up moved to `/reporting/jobs`, always-202 | **Shipped** | `reporting_routes.go:204-206` |
| `/analytics/agency/reports*` deprecated alias | **Shipped**, Sunset 2026-10-01 | `reporting_routes.go:192` |
| Unified `/jobs` cross-domain read façade | **Parked** behind authz-engine eval (needs in-handler per-domain read authz + tenant-scoped List/Cancel on OCR) | jobs doc §Still parked; BACKLOG §A |

## 5. Prioritized backlog

Priority key: **P1** = do now (overdue or imminent, low cost, closes a loop). **P2** = high-leverage,
schedule next. **P3** = valuable, gated or larger. **Parked** = deliberately deferred (usually behind
the authz-engine evaluation, see `project_authz_engine_evaluation` / `docs/BACKLOG.md`).

| # | Item | Status | Priority | Principle |
|---|---|---|---|---|
| 1 | **Tenant-admin Phase 4** — flip `suspend/activate/reset` POSTs to 410, then delete | **Done** (410 flipped; Ph5 route-delete next release) | ~~P1~~ | No action verbs |
| 2 | **Outbox dead-letter Phase 4** — flip `requeue/discard` POSTs to 410, then delete | **Done** (410 flipped; Ph5 route-delete next release) | ~~P1~~ | No action verbs |
| 3 | **Job-alias + financial sunsets** — flip import ledger, `/analytics/agency/reports*`, invoice/expense verbs to 410 on 2026-10-01. (Lease PUT — **done**, flipped to 410 2026-09-05; FE payment-profile caller migrated to PATCH.) | Pending (2026-10-01 not yet due) | **P2** | No action verbs |
| 4 | **Prospects + documents pilot** — ~~decide: schedule or park~~ **PARKED** (decision 2026-09-05). The PATCH-with-action pattern is already proven by 4+ shipped migrations (payments/invoices/expenses/disbursements) plus the tenant/outbox/lease flips, so a standalone pilot adds no learning. These verbs fold into the broad action-verb sweep (item 6), which is gated behind the authz-engine (Casbin) decision — doing them piecemeal now would duplicate that per-action-authz work | **Parked** | **Parked** | No action verbs |
| 5 | **CI guardrail** — ~~add Spectral rules~~ **DONE (2026-09-05)**: Spectral **armed** (`--fail-severity error`, no `continue-on-error`) after clearing 6 structural errors; no-verbs-in-paths + snake_case rules run at `warn` until the verb sweep. oasdiff breaking-change gate still deferred (multi-file $refs + non-standard `Schema.examples`) | **Done** (Spectral); oasdiff deferred | ~~P2~~ | Governance |
| 6 | **Broad action-verb POST sweep** — engagement, tax, maintenance, **owner, sales, rental (leases/payments/renters/prospects), financial (ledger-adjustments/owner-advances/renter-accounts/payment-destinations/payments)** all shipped 2026-09-14 (existing permissions preserved). Messaging had no action verbs; **user** internal-tracking verbs intentionally scoped out (no FE/internal-HTTP callers, possible webhook targets); financial **batch** verbs and lease `/transition`,`/validate` are intentional exceptions. | **Done** for all consumer-facing modules (exceptions backlogged) | ~~P2~~ | No action verbs |
| 7 | **Unified `/jobs` read façade** — cross-domain resolver + new route group | Parked (authz-engine) | **Parked** | Reuse endpoints |
| 8 | **Schedules PATCH-on-action** — `recurring-schedules` add PATCH; `expenses/schedules` overload existing PATCH | **Done** (2026-09-14; `PatchSchedule` dispatcher both resources, 6 POST verbs deprecated Sunset 2026-10-01, spec+smoke) | ~~P3~~ | No action verbs |
| 9 | **POST-search to GET query params** — `POST /search` endpoints (`api-review.md` §6) | **Done** (2026-09-14, #898). Generic `internal/shared/query` framework; leases+renters on pgx generic-query GETs; rent-payments/properties/maintenance ×3 POST-search deprecated toward GET; sales already 410. Deferred (own follow-ups): pgx read migration for the bespoke/no-pool GETs; full op:value cutover for those | ~~P3~~ | Query-param on GETs |
| 10 | **Error-response coverage** — shared `ErrorResponse` (RFC 7807) on the ~96 ops missing 4xx/5xx | Not started | **P3** | Governance |
| 11 | **Parameter casing** — standardize path/query params on snake_case | Not started | **P3** | Governance |
| 12 | **Pagination + tags + stats naming** — one pagination style; 111 tags to ~30; stats/analytics naming (`api-review.md` §9, §7, §11) | Not started | **P3** | Governance |
| 13 | **Remove deprecated Renter Profiles cluster** | **Done** — the `/renter-profiles` dup group is gone from `rental_routes.go`; only the canonical `renters` group remains (RenterProfileHandler). Confirmed 2026-09-14 | ~~P3~~ | Reduce surface |

### Top 5 next actions (the short list)

1. ~~**Close Phase 4 on tenant-admin + outbox** (items 1-2)~~ — **done.** Both flipped to 410 Gone
   (`SendEndpointRemoved`); decision taken on Dev (zero legacy callers — tenant lifecycle already
   PATCHes in the frontend, outbox verbs have no callers). Deprecation helper files + their counters
   deleted. Routes stay registered one release for a discoverable 410; **Ph5 = delete the route
   registrations next release.** Next: the 2026-10-01 sunset batch (item 3).
2. ~~**Make the prospects + documents go/park decision** (item 4)~~ — **done: PARKED** into the
   authz-gated verb sweep (2026-09-05).
3. ~~**Add the Spectral CI guardrail** (item 5)~~ — **done: armed** (2026-09-05); oasdiff still deferred.
4. ~~**Schedules PATCH-on-action** (item 8)~~ — **done** (2026-09-14). ~~**POST /search → GET** (item 9)~~ — **done** (#898). ~~**Renter-profiles dup** (item 13)~~ — **done** (already removed).
5. **The 2026-10-01 sunset batch** (item 3) is now the nearest dated action — on/after that date, flip to 410 (and delete the earlier 410'd registrations per Phase 5): the import-ledger aliases, `/analytics/agency/reports*`, the financial invoice/expense verbs, and now the **schedule pause/resume/cancel verbs** (same Sunset). A scheduled routine already watches the tenant-admin counter; the rest are date-gated.
6. **The broad action-verb POST sweep** (item 6, §6) remains the bulk of B15 and stays **parked behind the authz-engine decision** — per-action authz is the real blocker. Casbin Phase 2 (enforcement) has landed, so this is what unblocks next; the governance items (10–12) are the other available P3 work.

## 6. Remaining action-verb POST inventory (the bulk of B15)

Beyond the migrated resources, these action-verb endpoints remain (module · representative verbs;
file:line in the per-module route files). This is the raw material for item 6.

- ~~**maintenance** — requests/work-orders/contractors verbs~~ **DONE 2026-09-14** (PATCH dispatchers; 4xx rejection fix; transition e2e)
- **sales** — listings `publish/pause/withdraw` (`:31-33`); viewings `confirm/complete/cancel` (`:46-48`); offers `accept/reject/withdraw` (`:57-60`)
- **owner** — `:id/verify`, `:id/reject`, identity `verify/reject` (double-registered `owner_routes.go:193-202`); statements `send/refresh/finalize/mark-sent/reopen` (`:222-241`) **+ statement sub-resources `statements/:statement_id/adjustments` (POST), `statements/:statement_id/open-review` and siblings** (flagged 2026-10-24 — second-pass PATCH-on-action candidates); agreements `submit/sign/terminate` (`agreement_routes.go:41-44`); expenses/adjustments `approve` (`:50-51`)
- **messaging** — announcements `publish/cancel/acknowledge`; templates `render/validate/duplicate/activate/deactivate`; conversations `mute/unmute` (`messaging/.../routes.go:78-134`)
- ~~**tax** — accounts `suspend/activate`~~ **DONE 2026-09-14** (`PatchAccount`)
- ~~**engagement** — `activate/pause/close`~~ **DONE 2026-09-14** (`PatchEngagement`)
- **financial (unmigrated)** — renter accounts `write-off/escalate/initiate-settlement/complete-settlement` (`:196-199`); ledger-adjustments `submit/approve/reject/post` (`:348-354`); owner advances `approve/reject/write-off` (`:390-392`); payment-destinations `verify` (`:514`); payment-batches `complete` (`:548`)
- **rental (unmigrated)** — leases `sign/activate/terminate/cancel/renew/validate` (verbs still live beside the PATCH); amendments/transfers `approve/reject/cancel`; renters `verify/reject/invite/identity`; prospects `approve/reject`
- **user** — `communications/:id/retry`, `activities/:id/complete`, onboarding `dismiss/complete`, preferences `reset`
- **reporting** — `reports/:id/execute`, `dashboards/:id/refresh`, `analytics/aggregate`
- **scheduling** — `:id/pause|resume|test|run-now`, `run-due` (`schedule_routes.go`)
- **auth** — `activate`, `otp/send|verify|resend`, `magic-link/verify` (auth idioms — usually exempt)

## 7. Related trackers

- `docs/BACKLOG.md` §A — the repo-wide code-verified register (this folder's items appear there too).
- `api-review.md` / `rest_api_review_and_optimization_recommendations.md` — the two formal reviews
  (findings + query conventions + revised-spec rationale). Baseline is v1.15.0; see §1.
- The three `patch-on-action-migration-*.md` — per-migration plans, now header-synced.
- `jobs-endpoints-consolidation.md` — async-job convergence + the parked `/jobs` façade.
</content>
