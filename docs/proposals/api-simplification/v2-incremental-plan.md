# API Simplification v2 — Incremental Execution Plan

Companion to [`api-simplification-recommendations-v2.md`](./api-simplification-recommendations-v2.md) (the analysis: 980 ops → ~600–650 target). This doc sequences that analysis into independently-shippable increments, marks what is **already done**, and reconciles each recommendation against `docs/BACKLOG.md` §A so work isn't double-tracked.

**Authority:** [`00-api-simplification-status.md`](./00-api-simplification-status.md) remains the code-verified shipped-vs-pending register. This doc is the forward plan; when an increment ships, record it there.

## Revision History

| Date | Change |
|------|--------|
| 2026-10-24 | Initial plan. Derived from the v2 recommendations; calibrated to the work already shipped on `feat/api-simplification-and-snake-case-fixes` (past-sunset deletes, PATCH-on-action sweep, spec↔impl drift closure, OpenAPI 3.2.1 + Redocly gate). Added the backlog-reconciliation table and the planned-clients prioritization driver. |

## Baseline (as of 2026-10-24, API v1.32.0)

| Measure | v2 snapshot | Current (this branch) |
|---|---|---|
| Documented path-items | 817 | **797** (past-sunset batch already cut) |
| Operations | 980 | ~950 (est.) |
| `deprecated: true` operations | 105 | **84** |
| Target operations | — | ~600–650 (−35–40%) |

The v2 analysis predates this branch. Already landed toward it: removal of the past-sunset action verbs (invoice/expense/schedule/import), `/analytics/agency/reports*`, the `/rental/*` namespace aliases, and the tenant/outbox/sales/lease-PUT Phase-5 deletes; the full PATCH-on-action sweep for the consumer-facing modules; the spec↔implementation drift closure (phantom 85→0); and the OpenAPI 3.2.1 upgrade with the Redocly CI gate. Those are **not** re-listed as work below.

## The "search" clarification (two surfaces, one fixed)

A recurring point of confusion. There are two distinct search surfaces:

1. **Per-resource `POST /{resource}/search`** (leases, renters, properties, rent-payments, maintenance ×3) — addressed by #898 (item 9): the generic `internal/shared/query` GET successor shipped. **But the 7 deprecated `POST /{resource}/search` routes were never deleted** — they're still registered. Removable now (successors are live) → Phase 1.
2. **The standalone `/search` module** — untouched by #898: `GET /search/{fulltext,suggestions,analytics,health}`, `/search/location/{city}`, `/search/price/{min}/{max}`, `/search/properties/type/{type}`, and `POST /search/{advanced,location,owners,properties,renters}`. This is the omnibox the v2 §3 "Search" merge targets → Phase 4.

Backlog item 9 ("Done") is therefore only half-done; see the reconciliation table.

## Phases

Each phase ships independently; the frontend migrates once per family, not once per route. Estimated cuts are from the v2 analysis.

### Phase 1 — Delete what is already dead (v2 §1) · **partially done** · ≈ −120 ops
Prereq for each removal: confirm zero production traffic (gateway logs / `rental_legacy_action_verb_calls_total`) before deleting.

- ✅ **Shipped this branch:** past-sunset verbs + `/analytics/agency/reports*` + `/rental/*` aliases + tenant/outbox/sales/lease-PUT.
- ⏳ **Remaining:**
  - Delete the 7 deprecated `POST /{resource}/search` (successor GET is live).
  - Flatten `/api/v1/rental/invitations/*` → `/api/v1/invitations/*`, keeping the `/rental/*` form as an alias **with redirect** (URLs are embedded in already-sent invitation emails). *(backlog row 75)*
  - Move mock checkout (`/c/{token}*`, `/webpayment/{token}*`) to a dev-only spec / build flag.
  - Move test/debug routes off the public contract: `/notifications/test/*`, `/schedules/debug/cron-status`, `/schedules/{id}/test`.
  - Collapse `/ws` + `/realtime/ws`.
  - Metadata hygiene: declare 33 undeclared tags, drop 12 unused, delete 33 unreferenced schemas; fix the stale pagination/`/rental/` prose in `info.description`.
- **Not in this phase:** the 86 broad-sweep action verbs carry a **future** sunset (2027-03-15) — they are Phase 3, not dead.
- **Gate:** no client 404s in staging for 7 days.

### Phase 2 — Contract hardening (v2 §4) · governance, runs in parallel · few ops, most integrator value
- `operationId` on every operation (`verbNoun`, unique); typed 2xx + request schemas (eliminate bare `APIResponse` / `type:object`); one `Money` (int64 minor units); one pagination envelope (`PaginatedData`); RFC 9457 problem+json errors with stable UPPER_SNAKE codes; `format:uuid` + snake_case path/query params; `201`+`Location` on creates; `x-required-permission` generated from the router.
- **Gates already tracked:** the **spec-vs-router drift CI check** *(backlog row 48, added this branch)* and the **API linter** (Spectral/Redocly rules: operationId required, no verb segments, no bare bodies, no untyped `APIResponse`, snake_case, `format:uuid`, declared tags only).
- **Gate:** generated TypeScript client compiles with zero `any` in `data`.

### Phase 3 — One way to change state (v2 §2) · **unblocked** · ≈ −60 ops
Previously parked on the authz-engine decision; **Casbin now enforces, so per-action authz is available** — this unblocks the broad verb sweep.
- Fold the 86 live verb routes into `PATCH /{resource}/{id}` with an `action` discriminator; snake_case action names everywhere; `oneOf`+`discriminator` typed action bodies.
- Retire the three `POST /{id}/transition` (leases, prospects, maintenance requests), reconciling their action vocabulary into the PATCH enum first. *(backlog row 56)*
- Owner-statement review verbs (9 POSTs: open-review/refresh/defer-line/annotate-line/finalize/mark-sent/send/discard/reopen) → PATCH actions. *(the "second-pass" set flagged 2026-10-24, noted in `00-status` §6)*
- **Gate:** legacy-verb counter at zero before deleting the verbs (60-day Sunset window).

### Phase 4 — Merge overlapping families (v2 §3) · ≈ −150 to −190 ops · by risk order
health → realtime → **search module (surface ②)** → file access → payout destinations → collections-as-filters → reporting/stats → statements → settlement → **ledger writes** → configuration registry.
- **Statements:** the shared read-layer (`GET /statements` + adapters) already shipped *(backlog row 52)* — remaining is folding the per-family statement routes behind it + the vendor type.
- **Ledger writes** (11 direct-post routes → read-only + events/`/ledger-adjustments`): a **correctness fix** (direct writes bypass the projector and cause the balance drift `/outbox/reconcile-owner-balances` exists to repair), not just a size cut. Do last, behind a reconciliation check.
- **Configuration:** the `/config` registry engine already exists; migrate per-feature settings routes to registry keys.
- **Collections:** `/overdue`, `/pending`, `/arrears`, `/expiring`, etc. → query filters on the parent list.

### Phase 5 — Split the published spec by audience (v2 §5/§7)
Agency / Portal (mobile) / Partner / Platform-Admin / Public+Webhooks. Portal routes stay as `/me` aliases over the agency handlers. Partner = a curated subset of agency routes (not new endpoints) + OAuth2 scopes. Webhook routes (`POST /payments/webhooks/{provider}`) for Wave/Orange/MoMo in the OpenAPI `webhooks` section.

## Prioritization — the planned-clients driver

v2 §7 is the key sequencing argument: **mobile apps, third-party/partner integrations, and Wave/Orange callbacks are still ahead**, and every route that survives into their first release becomes a contract that cannot be removed without breaking an installed app or partner. Therefore:

- **Do Phases 1–3 before any planned client starts building**, then freeze a v1 baseline.
- This **raises Phase 2 (contract hardening) + the linter/drift gates** above the Phase-4 family merges in priority — currently those governance items sit as scattered P3s in the backlog. The merges can continue after the client baseline is frozen; the contract shape cannot.

## Backlog reconciliation

Several v2 items already have `docs/BACKLOG.md` §A rows — track them there, not as new items. Corrections to apply:

| v2 item | Backlog row | Status / action |
|---|---|---|
| Delete deprecated routes | (this branch) | Past-sunset batch done; remaining items above are new Phase-1 rows |
| Spec-vs-router drift CI check | row 48 (PROPOSED) | Keep; promote in Phase 2 |
| API linter rules | — | **Add a row** (Phase 2 governance) |
| One transition pattern / 86 verbs | §6 inventory in `00-status` | Un-park (Casbin unblocks); make a Phase-3 row |
| Retire `POST /:id/transition` | row 56 (Pending) | Keep; Phase 3 |
| Owner-statement review verbs | `00-status` §6 note | Make an explicit Phase-3 row |
| Statements generalization | row 52 (DONE read-layer) | Keep; Phase-4 remainder = fold family routes + vendor |
| `POST /{resource}/search` + `/search` module | item 9 (marked "Done") | **Re-open as two rows:** (a) delete the deprecated POST-search aliases (Phase 1); (b) consolidate the `/search` omnibox module (Phase 4). Item 9 only shipped the per-resource GET successor. |
| `/rental/invitations/*` flatten | row 75 (Not started) | Keep; Phase 1 (alias-with-redirect) |
| Shared deprecation utility | row 51 (Pending) | Keep; folds into Phase 1/3 cleanup |
| Unified `/jobs` façade | row 57 (Parked) | Keep parked (no consumer); revisit in Phase 4 reporting/stats |
| Ledger direct-write removal | — | **Add a row** (Phase 4, correctness — ties to the orphan `source_id` row and `/outbox/reconcile-owner-balances`) |
| Money/pagination/operationId/problem+json | — | **Add rows** under Phase 2 |

## Governance rules that keep the surface small (v2 §6)

- CI linter enforcing: `operationId` required; no verb segments outside an allow-list; no bare `type:object` bodies; no untyped `APIResponse`; snake_case params; `format:uuid` on ids; declared tags only.
- Every deprecation carries a `Sunset` **and a removal ticket**; a scheduled CI job fails once a sunset passes and the route still exists (exactly the state this effort is unwinding).
- A new top-level path prefix needs an architecture review (target ≈40 prefixes, down from 67).
- Track one number per release — **live operations** — published in the changelog next to the version.
