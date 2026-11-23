# Multi-Tenant Authentication — Progress Tracker

> **Feature:** Multi-Tenant Login & Tenant Switching
> **Design Doc:** [design-doc.md](./design-doc.md)
> **Implementation Plan:** [implementation-plan.md](./implementation-plan.md)
> **Created:** 2026-03-28
> **Last Updated:** 2026-03-28

---

## Status Summary

| Phase | Status | Progress |
|-------|--------|----------|
| Phase 1: Backend Foundation | ✅ Complete | 5/5 |
| Phase 2: Frontend Login Selection | ✅ Complete | 4/4 |
| Phase 3: Post-Login Switching | ✅ Complete | 2/2 |
| Testing | In Progress | 2/3 |

**Overall:** 13/14 tasks complete

---

## Phase 1: Backend Foundation

| # | Task | Status | Notes |
|---|------|--------|-------|
| 1.1 | `FindAllByEmail` repository method | ✅ Done | Added to shared, auth, and user domain interfaces + implementations + 6 mocks |
| 1.2 | Enhance discovery service | ✅ Done | Returns `tenants[]` in response when multi-tenant user detected; added `WithDiscoveryTenantRepo` option |
| 1.3 | Accept `tenant_id` in login request | ✅ Done | `LoginRequest.TenantID`, `MultiTenantError`, 409 response via `SendErrorResponseWithDetails` |
| 1.4 | Fix magic link multi-tenant handling | ✅ Done | Uses `FindAllByEmail` + `tenantNameResolver` (not tenantRepo); 409 response with tenant options |
| 1.5 | Extend tenant switching for regular users | ✅ Done | Multi-tenant users can switch via `FindAllByEmail`; system admin cross-tenant access preserved |

**Key changes:**
- `internal/shared/presentation/errors.go` — Added `SendErrorResponseWithDetails()` for structured error details (API guideline compliance)
- `internal/shared/repositories/user_repository.go` — Added `FindAllByEmail` to shared interface
- `internal/modules/auth/application/services/discovery_service.go` — `DiscoverResponse.Tenants`, `WithDiscoveryTenantRepo` option
- `internal/modules/auth/application/services/tenant_switching_service.go` — `WithAuthUserRepo` option, multi-tenant user switching
- `internal/modules/auth/application/services/authentication_service.go` — Multi-tenant login detection with 409 flow
- `internal/modules/auth/interfaces/http/handlers/auth_handler.go` — 409 via `presentation.SendErrorResponseWithDetails`
- `internal/modules/auth/interfaces/http/handlers/magic_link_handler.go` — Multi-tenant detection + 409 response
- `cmd/api/main.go` — Wired `WithAuthUserRepo` and `WithDiscoveryTenantRepo` options

---

## Phase 2: Frontend — Tenant Selection at Login

| # | Task | Status | Assignee | Notes |
|---|------|--------|----------|-------|
| 2.1 | Update auth types & API service | ✅ Done | `TenantOption`, `MultiTenantError` types; `MultiTenantLoginError` class; 409 handling in login + magic link |
| 2.2 | Create TenantSelectModal component | ✅ Done | Accessible modal with `aria-modal`, CheckCircleIcon selection, i18n (EN/FR) |
| 2.3 | Integrate into login + magic link views | ✅ Done | `SimpleLoginForm` catches `MultiTenantLoginError`, shows modal, retries with `tenant_id` |
| 2.4 | Remember last tenant selection | ✅ Done | `localStorage.setItem('maagi_last_tenant_id', ...)` — pre-selects on reopen |

**Key changes:**
- `src/types/auth.ts` — Added `TenantOption`, `MultiTenantError` types; `tenant_id` on `LoginCredentials`
- `src/services/authApi.ts` — `MultiTenantLoginError` class; 409 handling in `login()` and `requestMagicLink()`; `tenantId` param on `requestMagicLink`
- `src/services/authDiscovery.service.ts` — `tenants` field in `DiscoverResponse` and `AuthMethodDiscoveryResult`
- `src/features/auth/components/TenantSelectModal.vue` — New accessible modal with localStorage recall
- `src/features/auth/components/SimpleLoginForm.vue` — Catches `MultiTenantLoginError`, shows modal, retries with `tenant_id`
- `src/locales/enhanced/en/auth.json` — Added `tenantSelect` section
- `src/locales/enhanced/fr/auth.json` — Added `tenantSelect` section (French)

---

## Phase 3: Post-Login Tenant Switching

| # | Task | Status | Assignee | Notes |
|---|------|--------|----------|-------|
| 3.1 | Fetch available tenants on login + wire to store | ✅ Done | | `authApi.getAvailableTenants()` called in `loadTenantContext()`; merges with existing tenant data; enables `canSwitchTenant` when >1 tenant |
| 3.2 | Tenant switcher uses real switch API | ✅ Done | | `tenantStore.switchTenant()` calls `authApi.switchTenant()` → new JWT → reloads user context; existing `TenantSwitcher.vue` and `SimpleAppHeader.vue` already wired |

**Note:** Magic link email template enhancement (tenant name in email) was removed from scope — it's a backend email template change unrelated to the core multi-tenant auth flow.

**Key changes:**
- `src/stores/tenant.ts` — `loadTenantContext()` now calls `authApi.getAvailableTenants()` to detect multi-tenant users and populate `availableTenants`; `switchTenant()` now calls `authApi.switchTenant()` for real JWT-based switching and reloads user context via `authStore.fetchCurrentUser()`
- `src/services/authApi.ts` — Added `getAvailableTenants()` and `switchTenant()` methods (Phase 2 prep)
- Existing `TenantSwitcher.vue` and `SimpleAppHeader.vue` required no changes — they already consume `tenantStore`

---

## Testing

| # | Task | Status | Notes |
|---|------|--------|-------|
| T1 | Unit tests (backend) | ✅ Done | `tenant_switching_service_test.go` and `discovery_service_test.go` — covers multi-tenant switching, available tenants, discovery with tenants; existing auth tests updated for `FindAllByEmail` |
| T2 | Integration tests | ⬜ Not Started | Full login + switch flow |
| T3 | E2E tests (frontend) | ✅ Done | `tests/e2e/multi-tenant-login.spec.ts` — 7 tests covering 409 flow, tenant modal, localStorage recall, cancel, magic link 409, post-login switching, context reload |

---

## Decisions Log

| Date | Decision | Rationale |
|------|----------|-----------|
| 2026-03-28 | Use 409 Conflict for multi-tenant response | Standard HTTP code for "request valid but conflicting state; client must disambiguate" |
| 2026-03-28 | Return tenant list in discovery (pre-auth) | Acceptable security trade-off; discovery already hints at user existence |
| 2026-03-28 | Mint new JWT with target user's claims on switch | Prevents privilege escalation across tenants |
| 2026-03-28 | No DB migration required | Same email across tenants already supported by schema |
| 2026-03-28 | Use `SendErrorResponseWithDetails` for 409 | API guideline compliance — no raw `c.JSON()` in handlers |
| 2026-03-28 | Use functional options for new dependencies | Backward-compatible constructor changes for discovery + tenant switching services |

---

## Blockers & Risks

| Risk | Impact | Mitigation |
|------|--------|------------|
| Frontend deployed before backend | 409 errors shown as raw JSON | Deploy backend first; feature flag gates new behavior |
| Email enumeration via discovery | Attacker can probe which emails have accounts | Existing rate limiting; discovery already leaks "Welcome back" hint |
| Token confusion during switch | User sees stale data from previous tenant | Full context reload after switch; clear Pinia stores |

---

## Changelog

- **2026-03-28:** Initial design doc, implementation plan, and progress tracker created
- **2026-03-28:** Phase 1 Backend complete — all 5 tasks implemented and compiling
- **2026-03-28:** Phase 2 Frontend complete — TenantSelectModal, auth API 409 handling, i18n, localStorage recall
- **2026-03-28:** Phase 3 Post-Login Switching complete — tenant store wired to `authApi.getAvailableTenants()` and `authApi.switchTenant()`; JWT-based switching with user context reload; existing TenantSwitcher UI works without changes
- **2026-03-28:** E2E tests complete — 7 Playwright tests covering 409 login flow, tenant selection modal, localStorage recall, cancel behavior, magic link 409, post-login tenant switching, and context reload
- **2026-03-28:** Backend unit tests complete — tenant switching + discovery service tests; existing auth tests updated from `FindByEmailGlobal` to `FindAllByEmail`
- **2026-03-28:** **CRITICAL BUG FIX** — `FindAllByEmail` in both auth and user repo implementations only preloaded `PrimaryRole` but NOT `Roles`, `Roles.Permissions`, or `PrimaryRole.Permissions`. This caused the login response to return users with empty `Roles[]`, making the frontend `determineUIProfile()` fall through to `RENTER_PORTAL` for ALL users. Fixed by adding full preloads matching `FindByEmailGlobal` pattern. Also added defensive frontend fix: `authApi.ts` now falls back to `primary_role` when `roles[]` is empty.
