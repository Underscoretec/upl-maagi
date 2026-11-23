# PATCH-on-Action Migration — Tenant Admin Actions (Suspend / Activate / Reset)

**Date:** 2026-06-07
**Status:** Phases 1-4 shipped. **Phase 4 (sunset → 410) DONE (2026-09-04)** — the three legacy POSTs now return `410 Gone` / `ENDPOINT_REMOVED` via `presentation.SendEndpointRemoved` (dispatcher live at `tenant_routes.go:49`; legacy POSTs still registered `tenant_routes.go:55-57` for a discoverable 410). **Phase 5 (delete route registrations) is the only step left** — next release. See Revision History.
**Related:**
- Backlog B15 ("API endpoint explosion")
- Wave 3/3.5 of `payment-async-clearance` (precedent — three POSTs → one PATCH dispatcher)
- [`patch-on-action-migration-prospects-documents.md`](./patch-on-action-migration-prospects-documents.md) (sibling pilot in flight)
- Temporal pilot's new `PATCH /api/v1/tenants/:id/feature-flags` endpoint (already follows the pattern — provides a worked example in the same module)

**Severity:** P3 — three endpoints, small blast radius. Right time because we're already editing the tenant system-admin routes for the Temporal pilot's feature-flags endpoint.

## Revision History

| Date       | Change |
|------------|--------|
| 2026-06-07 | Initial proposal. Three legacy `POST /:id/{suspend\|activate\|reset}` → one `PATCH /:id { action }`. Platform-admin-only; reuses Wave 3/3.5 deprecation cadence. |
| 2026-06-09 | **Phase 1 + 3 shipped together** (commit hash will be added when this PR merges). `PatchTenant` dispatcher live at `PATCH /tenants/:id`; legacy POSTs carry `Deprecation: true` / `Sunset: 2026-08-11` / `Link: ... rel="successor-version"` headers per RFC 8594. 9/9 dispatcher unit tests green. Live-verified end-to-end against the dev API + the reactive Schedule-reconciliation handler (also shipped today). Phases 2 (FE migration) and 4 (sunset/410) remain. |
| 2026-06-09 | **Phase 2 shipped.** Six frontend call sites migrated across three files: `tenantApiService.ts` (resetTenantData / suspendTenant / activateTenant), `tenantService.ts` (legacy suspendTenant), `TenantManagementView.vue` (activateTenant + bulk activate loop). All now call `apiClient.patch('/tenants/:id', { action: ... })`. `vue-tsc` clean. Temporal workflows e2e smoke re-run after the migration — all three workflows still green. |
| 2026-06-09 | **Phase 3 completion.** Extracted `setDeprecationHeaders` into a dedicated `internal/modules/tenant/presentation/handlers/deprecation.go` and added the Prometheus counter `tenant_legacy_action_verb_calls_total{action="suspend\|activate\|reset"}` (was missing — the earlier 2026-06-09 entry shipped headers only). Mirrors the rental B17 precedent so Phase 4 deletion stays a single-file cleanup. Counter increment now asserted in the existing unit test. |
| 2026-09-04 | **Code re-verification (no code change).** Phases 1-3 confirmed shipped: dispatcher `PatchTenant` live (`tenant_handler.go:519`, switch `:548` → `suspend`/`activate`/`reset`); route `tenant_routes.go:49`. **Phase 4 is now overdue** — the `Sunset: 2026-08-11` window has elapsed but the three legacy POSTs (`tenant_routes.go:55-57`) are still registered and still return 200, not 410. Action: check the `tenant_legacy_action_verb_calls_total` counter for residual traffic, then flip the three handler bodies to `410 ENDPOINT_REMOVED` and remove the routes a release later. Tracked in `docs/BACKLOG.md` §A. |
| 2026-09-04 | **Phase 4 shipped.** Flipped `SuspendTenant`/`ActivateTenant`/`ResetTenantData` handler bodies to `presentation.SendEndpointRemoved` → `410 Gone` (`ENDPOINT_REMOVED`) with the RFC 8594 successor headers (`Successor: /api/v1/tenants/:id`, per-action `X-Deprecation-Message`, `Sunset: 2026-08-11`). Go/no-go decided on **Dev** per low-traffic guidance rather than the Prometheus counter: caller audit found zero legacy callers — the frontend tenant lifecycle already uses `apiClient.patch('/tenants/:id', {action})` (Phase 2), and no backend/script hits the verbs. Deleted `handlers/deprecation.go` (the `setDeprecationHeaders` helper + `tenant_legacy_action_verb_calls_total` counter are now dead) and its header-emission unit test; moved the sunset date to a `tenantActionVerbSunset` const in the handler. Routes stay registered one release so callers see a 410 (not a bare 404). **Phase 5 (delete `tenant_routes.go:55-57`) = next release.** Build + `go vet` + package tests green. |

---

## Scope

Three system-admin POSTs on `tenant.organizations` violate the [no-action-verbs-in-URLs](../../../CLAUDE-API-GUIDELINES.md) rule. They sit in `internal/modules/tenant/presentation/routes/tenant_routes.go`:

```go
systemAdminRoutes.POST("/:id/suspend",  tenantHandler.SuspendTenant)
systemAdminRoutes.POST("/:id/activate", tenantHandler.ActivateTenant)
systemAdminRoutes.POST("/:id/reset",    tenantHandler.ResetTenantData)
```

Handlers live at `internal/modules/tenant/presentation/handlers/tenant_handler.go`. All three are state transitions on the `Tenant` aggregate — the natural fit for PATCH-on-action.

## Target shape

```
PATCH /api/v1/tenants/:id
Authorization: Bearer <platform-admin-token>
Content-Type: application/json

{
  "action": "suspend" | "activate" | "reset",
  // optional action-specific fields:
  "reason": "..."           // suspend
  "confirmed_by": "..."     // reset (destructive — confirmation field)
}
```

Same three rules from the payments precedent (`payment_patch_handler.go:57`):

1. **One action per request.** `action` is required; if absent → 400 `TENANT_ACTION_MISSING`. If the body also contains non-action fields like `name` (used by the existing `PUT /:id` for general updates), → 400 `TENANT_BODY_MIXES_TRANSITION_AND_EDIT`.
2. **Per-action permission check** inside the dispatcher. `SystemAdminOnlyMiddleware` already gates the route, but `reset` is destructive — add a second check (e.g. require a fresh re-auth header, or a confirmation token) to avoid `--data-binary` foot-guns.
3. **Action enum is closed.** Unknown action → 400 `TENANT_ACTION_UNKNOWN`, with the valid set in the error message.

The existing `PUT /:id` for general tenant updates STAYS — different semantic ("replace the resource"). PATCH-on-action handles **transitions**, PUT handles **edits**. The same module currently mixes both, which is fine as long as the dispatcher rejects bodies that try to mix transition + edit fields.

## Phase plan

### Phase 1 — Add dispatcher alongside legacy POSTs (1 PR)

- New handler `TenantHandler.PatchTenant(c *gin.Context)` reads `action` from body, switches to `suspendAction()`, `activateAction()`, `resetAction()`. Bodies wired through typed action structs (one per action) so each gets its own validation + permission gate.
- Route registered as `systemAdminRoutes.PATCH("/:id", tenantHandler.PatchTenant)` — fits next to the existing `PUT /:id`.
- Legacy POSTs **stay live and unchanged** in this phase. No behavior change for callers. Pure addition.
- Tests:
  - Per-action success path (3 tests)
  - `action` missing → 400 `TENANT_ACTION_MISSING`
  - Unknown action → 400 `TENANT_ACTION_UNKNOWN`
  - Body mixes transition + edit → 400 `TENANT_BODY_MIXES_TRANSITION_AND_EDIT`
  - `reset` without confirmation → 403 `TENANT_RESET_CONFIRMATION_REQUIRED`

### Phase 2 — Frontend migration to PATCH (1 PR)

- Locate FE call sites — likely 3-5 admin-UI components, search `axios.post.*\/suspend|\/activate|\/reset` against `tenants/`.
- Update each to call `PATCH /api/v1/tenants/:id { action: "..." }`.
- Add i18n strings for any new confirmation dialogs (en + fr per the project standard).
- E2E test on the platform-admin tenant-management page.

### Phase 3 — Deprecation headers + metrics on legacy POSTs (1 PR)

- Add `Deprecation: true`, `Sunset: <date>`, `Link: </api/v1/tenants/:id>; rel="successor-version"` headers per RFC 8594.
- Add Prometheus counter `tenant_legacy_action_verb_calls_total{action="suspend|activate|reset"}` — same pattern as B17's `rental_legacy_action_verb_calls_total`.
- Update Swagger annotations on the legacy handlers to mark them deprecated.

### Phase 4 — Sunset → 410 (DONE 2026-09-04)

- Go/no-go was decided on **Dev** (low traffic in both dev and prod per current guidance) via a
  caller audit rather than the Prometheus counter: zero legacy callers — the frontend already PATCHes
  (Phase 2), no backend/script hits the verbs. The `tenant_legacy_action_verb_calls_total` counter was
  deleted along with `deprecation.go`.
- The three handler bodies now call `presentation.SendEndpointRemoved(c, DeprecationInfo{...})` →
  `410 Gone` (`ENDPOINT_REMOVED`). This is preferred over a bare `SendErrorResponseWithCode` because
  it keeps the RFC 8594 `Sunset` + `Link: rel="successor-version"` + `X-Deprecation-Message` headers so
  callers still see the successor.

### Phase 5 — Route removal (next release)

- Remove the three legacy route registrations (`tenant_routes.go:55-57`). After this the paths 404.
  Handlers can be deleted at the same time. Kept one release so the 410 is discoverable.

## Test plan

Per the project standard:
- `make test-unit` green
- `make test-integration` green (no integration tests for these endpoints today — Phase 1 PR adds them)
- E2E: existing platform-admin tenant-management spec under `tests/e2e/admin/` — update assertions to send PATCH instead of POST in Phase 2

## RLS + migration register

| Item | RLS? | Migration |
|---|---|---|
| `tenant.organizations` reads/writes | YES — existing `tenant_isolation` + platform-admin override policies | None — no schema changes |

No Goose migrations needed; this is pure API-shape refactoring.

## Rollback path

- Phase 1: revert the PATCH route registration — POSTs continue to serve.
- Phase 2: revert the FE PR — clients call POST again.
- Phase 3: revert the deprecation-header middleware change.
- Phase 4 (post-sunset): revert removes 410 responses and restores handler bodies — possible because Phase 1 dispatcher kept the underlying domain methods intact.

## Open questions

| # | Question | Owner | Defer until |
|---|---|---|---|
| Q1 | Should `reset` require a typed-confirmation field (e.g. `confirm_tenant_id` must match `:id`) instead of just a header? | Architecture team | Phase 1 design review |
| Q2 | Do we add the same PATCH pattern to non-system-admin tenant settings (accounting-settings, lease-defaults, feature-flags)? | Architecture team | Out of scope for this migration — those are already PATCH, just on focused sub-paths |
| Q3 | Should the deprecation window be the same 60 days as B17's payments sunset? | Ops | Phase 3 — align with deploy cadence |

## Effort

- Phase 1: ~3 hours (handler dispatcher + 5 unit tests + Swagger annotations + 1 integration test)
- Phase 2: ~2 hours (FE migration + i18n + E2E update)
- Phase 3: ~1 hour (headers + metric + Swagger)
- Phase 4: ~30 minutes (handler bodies → 410, then route removal)

Total: ~6.5 hours across 4 PRs over 60 days.

## Why now (re-stated)

The Temporal pilot's `PATCH /api/v1/tenants/:id/feature-flags` already follows the pattern in the same module. Doing this migration immediately keeps the tenant routes file consistent — half-and-half is worse than either extreme. The 3 POSTs are also the most concrete remaining violation of the no-action-verbs rule in the tenant module; clearing them closes the door on the pattern continuing to spread here.

**Not in scope right now** — this is a planning doc. Implementation is gated on confirmation that the prospects+documents pilot ([`patch-on-action-migration-prospects-documents.md`](./patch-on-action-migration-prospects-documents.md)) lands cleanly first, since that's the broader-blast-radius test of the pattern.
