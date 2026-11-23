# PATCH-on-Action Migration — Outbox Dead-Letter Actions (Requeue / Discard)

**Date:** 2026-06-11
**Status:** Phases 1 + 3 + 4 shipped; Phase 2 N/A (no FE callers). **Phase 4 (sunset → 410) DONE (2026-09-04)** — both legacy POSTs now return `410 Gone` / `ENDPOINT_REMOVED` via `presentation.SendEndpointRemoved` (dispatcher live `outbox_routes.go:33`; legacy POSTs still registered `outbox_routes.go:35-36` for a discoverable 410). **Phase 5 (delete routes + already-deleted `outbox_deprecation.go`) is the only step left** — next release. See Revision History.
**Related:**
- Backlog B15 ("API endpoint explosion")
- [`patch-on-action-migration-tenant-admin-actions.md`](./patch-on-action-migration-tenant-admin-actions.md) (immediate precedent — same dispatcher / deprecation / counter pattern)
- [`patch-on-action-migration-prospects-documents.md`](./patch-on-action-migration-prospects-documents.md)
- [`patch-on-action-migration-lease-lifecycle.md`](./patch-on-action-migration-lease-lifecycle.md)

**Severity:** P3 — two endpoints, no frontend callers, admin-only blast radius. Right time because we just shipped the equivalent migration for tenant admin actions and the dev DLQ drain forced these endpoints into the spotlight.

## Revision History

| Date       | Change |
|------------|--------|
| 2026-06-11 | Initial proposal. Two legacy `POST /outbox/dead-letter/:id/{requeue\|discard}` → one `PATCH /outbox/dead-letter/:id { action }`. Mirrors the tenant-admin migration exactly: same dispatcher discriminator, same deprecation headers, same Sunset date. **Phases 1 + 3 shipped together** in the same PR. Live-verified against dev: 8/8 dispatcher unit tests green; `outbox_legacy_action_verb_calls_total{action="..."}` increments per legacy POST; both legacy POSTs return `Deprecation: true` / `Sunset: Mon, 11 Aug 2026 00:00:00 GMT` / `Link: ... rel="successor-version"` / `X-Deprecation-Message`. |
| 2026-09-04 | **Code re-verification (no code change).** Phases 1 + 3 confirmed: `PatchDeadLetter` dispatcher live (`outbox_handler.go:429`, switch `:450` → `requeue`/`discard`); route `outbox_routes.go:33`. **Phase 4 is now overdue** — the `Sunset: 2026-08-11` window has elapsed but both legacy POSTs (`outbox_routes.go:35-36`) are still registered and still return 200, not 410. Action: check `outbox_legacy_action_verb_calls_total`, flip both handler bodies to `410 ENDPOINT_REMOVED`, then delete the routes + `outbox_deprecation.go` a release later. Tracked in `docs/BACKLOG.md` §A. |
| 2026-09-04 | **Phase 4 shipped.** Flipped `RequeueDeadLetter`/`DiscardDeadLetter` handler bodies to `presentation.SendEndpointRemoved` → `410 Gone` (`ENDPOINT_REMOVED`) with the RFC 8594 successor headers (`Successor: /api/v1/outbox/dead-letter/:id`, per-action `X-Deprecation-Message`, `Sunset: 2026-08-11`). Go/no-go decided on **Dev** per low-traffic guidance: these are platform-admin-only DLQ ops with no frontend callers. Deleted `outbox_deprecation.go` (the `setOutboxDeprecationHeaders` helper + `outbox_legacy_action_verb_calls_total` counter are now dead); moved the sunset date to an `outboxActionVerbSunset` const in the handler. Replaced the five legacy-POST unit tests (success / state / reason validation) with two 410 assertions — the real behaviour is covered by the PATCH dispatcher tests. Routes stay registered one release so callers see a 410 (not a bare 404). **Phase 5 (delete `outbox_routes.go:35-36`) = next release.** Build + `go vet` + package tests green. |

---

## Scope

Two system-admin POSTs on `messaging.event_outbox` violate the [no-action-verbs-in-URLs](../../../CLAUDE-API-GUIDELINES.md) rule. They sit in `internal/shared/presentation/routes/outbox_routes.go`:

```go
group.POST("/dead-letter/:id/requeue", handler.RequeueDeadLetter)
group.POST("/dead-letter/:id/discard", handler.DiscardDeadLetter)
```

Handlers live at `internal/shared/presentation/handlers/outbox_handler.go`. Both are state transitions on a single `OutboxEvent` row — the natural fit for PATCH-on-action.

## Target shape

```
PATCH /api/v1/outbox/dead-letter/:id
Authorization: Bearer <platform-admin-token>
Content-Type: application/json

{
  "action": "requeue" | "discard",
  // optional action-specific field:
  "reason": "..."           // discard (required); ignored on requeue
}
```

Three rules from the payments / tenant precedent:

1. **One action per request.** `action` is required; if absent → 400 `outbox_action_missing`. (There are no general-edit fields on this resource, so the "mixes transition + edit" check the tenant dispatcher needs doesn't apply here.)
2. **Per-action validation** inside the dispatcher. `discard` requires `reason`; missing → 400 `outbox_action_field_missing`. `requeue` takes no extra fields.
3. **Action enum is closed.** Unknown action → 400 `outbox_action_unknown`, with the valid set in the error message.

No general `PUT /:id` exists for outbox events — they are append-only audit records, not editable resources. So the dispatcher is the *only* mutation endpoint after Phase 4.

## Phase plan

### Phase 1 — Add dispatcher alongside legacy POSTs (shipped 2026-06-11)

- New handler `OutboxHandler.PatchDeadLetter(c *gin.Context)` reads `action` from body, switches to `dispatchRequeue()` / `dispatchDiscard()`. Each path replicates the legacy POST's validation + audit-extraction + store call.
- Route registered as `group.PATCH("/dead-letter/:id", handler.PatchDeadLetter)` — fits next to the existing `GET /dead-letter/:id`.
- Legacy POSTs **stay live and unchanged** in this phase. No behaviour change for the existing httpie / curl callers.
- 8 unit tests cover the dispatcher surface unreachable from the legacy POST tests:
  - Invalid UUID → 400 `invalid_event_id`
  - Missing `action` → 400 `outbox_action_missing`
  - Unknown action → 400 `outbox_action_unknown`
  - `discard` without `reason` → 400 `outbox_action_field_missing`
  - Requeue happy path → 200 `{new_status:"pending"}`
  - Discard happy path → 200 `{discard_reason:"..."}`
  - Event not in dead_letter state → 409 `event_not_in_dead_letter_state`
  - `setOutboxDeprecationHeaders` header set + counter increment

### Phase 2 — Frontend migration to PATCH (N/A)

There are no frontend callers — these endpoints are admin-only, used by ops via httpie / curl / shell scripts. Skipped.

### Phase 3 — Deprecation headers + metric on legacy POSTs (shipped 2026-06-11)

- Both legacy POSTs now emit `Deprecation: true` / `Sunset: Mon, 11 Aug 2026 00:00:00 GMT` / `Link: </api/v1/outbox/dead-letter/:id>; rel="successor-version"` / `X-Deprecation-Message: Use PATCH /api/v1/outbox/dead-letter/:id with {"action":"..."}` per RFC 8594.
- New Prometheus counter `outbox_legacy_action_verb_calls_total{action="requeue|discard"}` — same pattern as B17's `rental_legacy_action_verb_calls_total` and the tenant migration's `tenant_legacy_action_verb_calls_total`. Use it to watch drop-off in dev / staging.
- Swagger / OpenAPI annotations on the legacy handlers flipped to `@Deprecated` + `deprecated: true` in `docs/api/paths/outbox.yaml`.

### Phase 4 — Sunset → 410 (DONE 2026-09-04)

- Go/no-go decided on **Dev** (low traffic per current guidance): these are platform-admin-only DLQ
  ops with no frontend callers, so the counter was not needed. `outbox_deprecation.go` (helper +
  `outbox_legacy_action_verb_calls_total`) was deleted.
- Both handler bodies now call `presentation.SendEndpointRemoved(c, DeprecationInfo{...})` →
  `410 Gone` (`ENDPOINT_REMOVED`), keeping the RFC 8594 successor headers (preferred over a bare
  `SendErrorResponseWithCode`).

### Phase 5 — Route removal (next release)

- Remove the two legacy route registrations (`outbox_routes.go:35-36`). After this the paths 404.
  Handlers can be deleted at the same time. `outbox_deprecation.go` is already gone.

## Test plan

- `make test-unit` green — 8 new dispatcher tests + the existing legacy-POST tests still pass (route still wired).
- `make test-integration` green — no new integration tests; the legacy POST integration coverage is sufficient since `dispatchRequeue` / `dispatchDiscard` share the same store calls.
- Smoke: hit `PATCH /api/v1/outbox/dead-letter/{id}` with `{"action":"requeue"}` and `{"action":"discard","reason":"..."}` against dev — verify counter increments on the legacy POST hit, doesn't increment on the PATCH hit.

## RLS + migration register

| Item | RLS? | Migration |
|---|---|---|
| `messaging.event_outbox` reads/writes | Service-scope only — no per-tenant RLS (the outbox is platform infrastructure) | None — no schema changes |

No Goose migrations needed; this is pure API-shape refactoring.

## Rollback path

- Phase 1: revert the PATCH route registration — POSTs continue to serve.
- Phase 3: revert the deprecation-header calls — counter still defined but never incremented.
- Phase 4 (post-sunset): revert restores handler bodies — possible because Phase 1 dispatcher kept the underlying store calls intact.

## Open questions

| # | Question | Owner | Defer until |
|---|---|---|---|
| Q1 | Should `discard` require a typed-confirmation field (e.g. `confirm_event_id` must match `:id`) for destructive-action safety, similar to `tenant.reset`? | Architecture team | Not for v1 — outbox events are append-only audit records, not destructive at the data layer. |
| Q2 | Add bulk variants (`PATCH /api/v1/outbox/dead-letter` with `{action, ids: [...]}`) since the dev drain script just looped 8 pages of single PATCHes? | Ops | Out of scope for this migration; track separately if the bulk drain ever needs to happen in prod (it shouldn't — DLQ should be small). |

## Effort

- Phase 1 + 3: ~2 hours (handler dispatcher + 8 unit tests + Swagger + deprecation headers + counter). Already done.
- Phase 4: ~30 minutes (handler bodies → 410, then route removal + deprecation.go delete).

Total: ~2.5 hours across 2 PRs over 60 days.

## Why now (re-stated)

Discovering the 700-deep dev DLQ today required calling these endpoints by hand. The tenant migration was fresh in mind, the precedent file (`tenant/handlers/deprecation.go`) was right there, and copying the pattern took less time than writing this proposal. Keeping the codebase consistent across DLQ + tenant + lease + rental modules means future maintainers don't have to learn three different deprecation conventions.
