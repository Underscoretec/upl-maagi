# PATCH-on-Action Migration — Pilot on Prospects + Documents

**Date:** 2026-05-27
**Status:** **NOT STARTED** (code-verified 2026-09-04) — the only one of the three PATCH-on-action pilots still unbuilt. No `PatchProspect`/`PatchDocument` handler exists; prospects still expose per-verb POSTs (`rental_routes.go:290-294`) plus the pre-existing `POST /:id/transition` dispatcher (`rental_routes.go:286`, a noun endpoint but not PATCH); documents still expose pure action-verb POSTs (`documents/interfaces/http/routes.go:66-69`, `:82`, `:87`, `:90`). Note the deprecation-timeline dates below (T+60 = 2026-07-26) are stale placeholders from the original proposal — reset them at implementation time.
**Related:** Backlog B15 ("API endpoint explosion"), B17 (rental payments sunset 2026-07-31), Wave 3/3.5 of `payment-async-clearance` (precedent). Both sibling pilots (`tenant-admin`, `outbox-dead-letter`) and the financial batch (invoices/expenses/disbursements) have since shipped — this pilot is now the pattern's remaining unproven surface.
**Severity:** P2 — maintenance burden, not a runtime defect. Compounds with every new transition we add.

## Revision History

| Date       | Change |
|------------|--------|
| 2026-05-27 | Initial proposal. Pilot on prospects + documents. Blast radius enumerated below; ~13 backend routes, 8 FE call sites, 4 admin-UI components touched. Reuses the proven Wave 3/3.5 deprecation pattern (`RFC 8594` headers, 60-day sunset, metric-gated removal). |
| 2026-09-04 | **Code re-verification — still NOT STARTED.** Confirmed no dispatcher exists for either module: prospects keep 5 per-verb POSTs (`submit-application`/`start-vetting`/`approve`/`reject`/`convert-to-renter`, `rental_routes.go:290-294`) alongside the older `POST /:id/transition` (`:286`); documents keep `regenerate`/`send`/`archive`/`void` (`routes.go:66-69`) and templates keep `clone`/`rollback`/`active-version` (`routes.go:82,87,90`). Since this doc was written, the two sibling pilots and the financial batch shipped, so the pattern is proven — this pilot no longer needs to answer "does it scale?", only "is it worth the deprecation-window overhead here?" Recommend either scheduling it or explicitly parking it (like the schedules row in `docs/BACKLOG.md` §A). Deprecation dates in §"Deprecation timeline" are stale and must be reset on implementation. |

---

## Why now

We already have **one** module on the target pattern: `PATCH /rental/payments/:id { action }` consolidated three legacy `POST /:id/process|refund|late-fee` verbs into a single dispatcher (see `internal/modules/rental/presentation/handlers/payment_patch_handler.go:57`). It worked, the sunset window is now baked into B17.

The rest of the codebase is drifting in the opposite direction. Every new lifecycle action (`approve`, `start-vetting`, `convert-to-renter`, …) gets its own verb endpoint, each with its own handler boilerplate, Swagger annotation (often stale — see the 13-file sweep just done on `prospect_handler.go`), permission check, and FE call site.

The pilot answers two questions:
1. **Does the pattern scale beyond payments?** — i.e. are the prospects + documents lifecycle actions clean enough to fit one dispatcher?
2. **What does removing N verb endpoints actually cost?** — measured in FE diff, test diff, and deprecation-period overhead.

## Pattern (recap)

```
PATCH /<resource>/:id
Content-Type: application/json

{
  "action": "<action-name>",   // required for state transitions
  ...action-specific payload fields...
}
```

Three rules, taken from the payments precedent:
1. **One action per request.** Mixing fields from two action families → 400 `BODY_MIXES_TRANSITION_AND_EDIT`.
2. **Per-action permission check** inside the dispatcher, before any state mutation.
3. **Outbox / event emission** unchanged. The dispatcher is a thin router; existing service methods do the work.

Free-form field edits without an action (i.e. `PATCH /:id { firstName: "..." }`) can come later — the payment dispatcher currently returns 400 `NOT_IMPLEMENTED` for that case, and we'll match that.

## Pilot scope

### Module A — Prospects (`/api/v1/rental/prospects`)

**Backend routes today** (`internal/modules/rental/presentation/routes/rental_routes.go:271-293`):

| Line | Endpoint | Status | After migration |
|---|---|---|---|
| 274 | `POST /` | CRUD | keep |
| 275 | `GET /` | CRUD | keep |
| 276 | `GET /:id` | CRUD | keep |
| 277 | `PUT /:id` | CRUD (full replace) | keep; **out of scope** for this pilot |
| 278 | `DELETE /:id` | CRUD | keep |
| **281** | **`POST /:id/transition`** | Action dispatcher (POST) | **migrate to `PATCH /:id`** |
| 282 | `GET /:id/transitions` | Discovery | keep |
| **285** | **`POST /:id/submit-application`** | Verb | **fold into `PATCH /:id { action: "submit_application" }`** |
| **286** | **`POST /:id/start-vetting`** | Verb | **fold into `PATCH /:id { action: "start_vetting" }`** |
| **287** | **`POST /:id/approve`** | Verb | **fold into `PATCH /:id { action: "approve" }`** |
| **288** | **`POST /:id/reject`** | Verb | **fold into `PATCH /:id { action: "reject" }`** |
| **289** | **`POST /:id/convert-to-renter`** | Verb | **fold into `PATCH /:id { action: "convert_to_renter" }`** |
| 292 | `GET /:id/vetting-status` | Read-only | keep |

**Net result:** 5 verb endpoints + 1 POST-transition dispatcher → **1 PATCH dispatcher**. The good news: the existing `TransitionProspectRequest` (`prospect_service.go:147`) already carries an `Action` field, and the underlying service methods (`ApproveProspect`, `RejectProspect`, etc.) are already what the existing `POST /:id/transition` dispatches to. So the migration is mostly **route plumbing**, not domain rework.

### Module B — Documents (`/api/v1/documents`)

**Backend routes today** (`internal/modules/documents/interfaces/http/routes.go:51-95`):

| Line | Endpoint | Status | After migration |
|---|---|---|---|
| 57 | `POST /documents/setup` | Bulk template setup | keep (multi-resource op, doesn't fit PATCH-on-action) |
| 61 | `POST /documents/generate` | Creation (with side-effect) | keep — it's a `POST` because it creates a new doc; not a state transition |
| 62 | `GET /documents` | List | keep |
| 63 | `GET /documents/:id` | Get | keep |
| 64 | `GET /documents/by-number/:number` | Alt lookup | keep (or fold into `GET /documents?number=X` separately) |
| 65 | `GET /documents/:id/download` | Stream | keep (sub-resource, not a state change) |
| **66** | **`POST /documents/:id/regenerate`** | Verb | **fold into `PATCH /documents/:id { action: "regenerate" }`** |
| **67** | **`POST /documents/:id/send`** | Verb | **fold into `PATCH /documents/:id { action: "send", recipient }`** |
| **68** | **`POST /documents/:id/archive`** | Verb | **fold into `PATCH /documents/:id { action: "archive" }`** |
| **69** | **`POST /documents/:id/void`** | Verb | **fold into `PATCH /documents/:id { action: "void" }`** |
| 72-81 | `/templates/*` deprecated set | Already deprecated → `/documents/setup` | leave as-is; sunset already running |
| **82** | **`POST /templates/:id/clone`** | Verb | **fold into `PATCH /templates/:id { action: "clone" }`** |
| 83 | `POST /templates/:id/preview` | Read-only side effect | keep as `POST` (renders without persisting — not a state change) **or** convert to `POST /templates/:id/previews` (resource creation) |
| **87** | **`POST /templates/:id/rollback`** | Verb | **fold into `PATCH /templates/:id { action: "rollback", to_version }`** |
| **90** | **`PUT /templates/:id/active-version`** | Sub-resource verb | **fold into `PATCH /templates/:id { action: "set_active_version", version }`** |
| 93-95 | `/brand-settings/*` | Settings (GET/PUT/POST reset) | keep PUT; convert reset to `PATCH /brand-settings { action: "reset" }` (low-priority, single endpoint) |
| 98 | `GET /documents/deprecated-endpoints` | Introspection | keep (could move to OpenAPI extension later) |

**Net result:** 4 doc verb endpoints + 3 template verb endpoints + 1 brand-settings reset → folded into **2 PATCH dispatchers** (`/documents/:id` and `/templates/:id`).

## Blast radius

### Backend

| Area | Count | Notes |
|---|---:|---|
| New handler files | 2 | `prospect_patch_handler.go`, `document_patch_handler.go` (mirror `payment_patch_handler.go`) |
| Existing handler funcs reused as dispatch targets | 9 | `ApproveProspect`, `RejectProspect`, etc. — already exist, just unwired from per-verb routes |
| Routes added (PATCH) | 2 | `/rental/prospects/:id`, `/documents/:id` (+ `/templates/:id` for module B's template verbs) |
| Routes flagged deprecated | 9 | 5 prospect + 4 doc verbs (+ 3 template verbs + 1 brand reset = 8 if Module B's template scope is included) |
| Route deletion (sunset) | same 9 | After T+60 |
| Per-action permission checks | 9 | Mirror `payment_patch_handler.go` — already on each verb handler, just relocated |
| `dto.PatchPaymentRequest` analogue | 2 | `PatchProspectRequest`, `PatchDocumentRequest` |
| Error codes added | ~6 | `INVALID_ACTION`, `BODY_MIXES_TRANSITION_AND_EDIT`, `ACTION_NOT_AVAILABLE_FOR_STATUS` (reuse payment vocabulary) |
| Tests new | ~25 | Handler tests per action + dispatcher dispatch matrix |
| Tests updated | ~15 | Existing handler tests for legacy verbs keep passing (they hit the wrapped legacy route) |

### Frontend

Existing call sites (grepped on `services/`):

| File | Method calls (today) | After migration |
|---|---|---|
| `services/prospectApi.ts` | `submitApplication`, `approveProspect`, `rejectProspect`, `startVetting`, `convertToRenter`, `transitionProspect` (6 methods) | One `transitionProspect(id, { action, ...payload })`. Keep the named wrappers as thin facades calling `transitionProspect` for a deprecation period so views don't all change at once. |
| `composables/useProspects.ts` | Same six wrappers | No code change required if `prospectApi` keeps the facade methods. |
| `composables/useWorkflow.ts:62` | Already uses `transitionProspect` | **No change** — already aligned with the pattern |
| `services/documentService.ts:164` | `/documents/:id/preview` | Out of scope (keep as POST) |
| `services/documentTemplatesApi.ts:234,293,307,365` | `clone`, `rollback`, `active-version` (PUT), template preview | Map to `PATCH /templates/:id { action }` via new facade methods; deprecate the old methods over the same sunset window |

**Net FE diff:** ~30 lines per facade method × 9 methods = ~270 LOC moved, no UX-visible change.

### Tests + scripts

| Layer | Touch |
|---|---|
| Backend unit tests (handler) | ~25 new; ~15 legacy still passing through the deprecated routes during the sunset window |
| Backend integration tests | One new dispatch-matrix test per module proving the legacy POST and the new PATCH both reach the same service method with the same observable outcome |
| Vitest (FE composables) | No change if facade methods stay; otherwise update mock targets |
| Playwright E2E | No change — exercises user flows, not endpoints. Confirms there's no UX regression. |
| Scripts | Grep for `/api/v1/rental/prospects/.*\/(approve\|reject\|...)\|/api/v1/documents/.*\/(regenerate\|send\|...)` — none found in `scripts/` today |

## Deprecation timeline (mirror B17)

```
T+0    (proposal merged)       PATCH dispatcher ships alongside legacy verbs.
                               Legacy POST handlers wrapped with deprecationMiddleware:
                                 Deprecation: true
                                 Sunset: 2026-07-26   ← T+60
                                 Link: <PATCH /rental/prospects/{id}>; rel="successor-version"
                               Add Prometheus counter `legacy_action_verb_calls_total{module,verb}`.
                               FE facade methods rerouted to PATCH (transparent to views).

T+30   (~2026-06-27)           Mid-window check on the counter. If non-zero outside of
                               our own test runs, surface in `#api-deprecations` channel
                               with the calling IPs / user-agents for outreach.

T+60   (~2026-07-26)           Sunset day. Swap legacy POST handlers to return
                               410 Gone with body `{ "code": "ENDPOINT_RETIRED",
                                 "successor": "PATCH /rental/prospects/:id" }`.
                               Counter stays — measures any straggling clients.

T+75   (~2026-08-10)           Remove route registrations entirely. Delete dead handler
                               funcs. Open a follow-up PR to delete the FE facade
                               wrappers (their bodies are now one-liners — collapse at call
                               sites).
```

Each milestone gets a calendar item up-front so it doesn't fall off the radar (we missed it once already with the template `/templates/...` set — those have a 2026-12-31 sunset that nobody is tracking).

## Implementation order

1. **PR 1 — Prospects dispatcher** (smaller, well-understood):
   - Add `PatchProspectRequest`, `PatchProspect` handler dispatcher.
   - Mount `PATCH /rental/prospects/:id`.
   - Wrap the 5 legacy POST routes with `deprecationMiddleware`.
   - Add metric counter.
   - Update `prospectApi.ts` facade methods to call PATCH; views unchanged.
   - Tests: unit + integration (dispatch matrix).

2. **PR 2 — Documents dispatcher** (slightly larger surface):
   - Same pattern; covers `/documents/:id { action: regenerate|send|archive|void }`.
   - Tests as above.

3. **PR 3 — Templates dispatcher** (optional, schedule after PR 2 settles):
   - Covers `/templates/:id { action: clone|rollback|set_active_version }`.
   - Template preview and the deprecated `/templates/*` set stay as-is.

4. **PR 4 (T+60) — Sunset enforcement** (B17-style):
   - Legacy routes return 410 Gone.
   - Calendar event scheduled at T+0.

## Risks

| Risk | Mitigation |
|---|---|
| Stale Swagger annotations (we just hit this on prospect_handler) | The new dispatcher gets one `@Router /rental/prospects/{id} [patch]` annotation; the legacy ones get a `Deprecated:` swag annotation pointing at the successor. Add a CI check that fails when an `@Router` path doesn't resolve to a real mounted route. |
| External integrations calling legacy verbs | The metric counter surfaces this before sunset day. The 60-day window matches what B17 already promises external callers; reusing it sets predictable expectations. |
| Mixed-field requests becoming the new bug class | Borrow the payment dispatcher's `BODY_MIXES_TRANSITION_AND_EDIT` guard. Tests cover the matrix. |
| Permission drift between old and new handlers | Each dispatch arm explicitly calls `authzService.CanAccessResource(...)` with the same `resource:action` string the legacy handler used. A regression test asserts equal authz behaviour for each pair. |
| FE deploy lag — old FE talking to new BE | No issue; legacy POSTs keep working through T+60. |
| BE deploy lag — new FE talking to old BE | The FE facade methods can be coded to call **legacy POST** first, then switch to PATCH once the FE knows the BE has caught up. Or: hold the FE swap until BE is in prod (one-PR ordering). |

## What this proposal does **not** cover

- Free-form field edits (`PATCH /:id { firstName: "..." }`). Matches the payment dispatcher's current state — `400 NOT_IMPLEMENTED` until we have a need.
- Endpoints outside the two pilot modules. Once the pilot lands we know the per-module cost; the rest of the codebase becomes a project plan, not a proposal.
- The `/templates/setup` consolidation that's already running its own sunset (2026-12-31). Left alone.
- The `POST /documents/generate` endpoint — it's a resource creation, not a state transition, and stays.

## Sister fix worth scheduling alongside

Every other handler module has the same stale-Swagger-`@Router` drift as `prospect_handler.go` did (see the sweep in `prospect-approval-document-flow.md` rev 2). A separate ~30-minute sed pass + CI guard is worth its own small PR — independent of this proposal but the same root cause (no automated check that `@Router` paths resolve).
