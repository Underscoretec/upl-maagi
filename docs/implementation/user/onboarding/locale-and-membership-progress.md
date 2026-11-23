# Invitation Locale & Tenant Membership — Implementation Progress

**Proposal:** [invitation-locale-and-duplicate-email-proposal.md](../../../proposals/user/onboarding/invitation-locale-and-duplicate-email-proposal.md) (Rev 1.8)
**Started:** 2026-04-28
**Status:** Option A complete — Phases 1, 2, 3a–3e done. Role-from-membership switch working (SECURITY DEFINER + sidebar fixes). Phase 4 (cleanup) deferred. See Option B long-term plan for future evolution.

## Overview

Resolves four production issues:
1. **Locale mismatch** — activation/invitation emails sent in FR but landing page renders in EN
2. **Duplicate-email onboarding** — agency owners must re-activate for each tenant; second activation often fails
3. **Tenant switcher i18n** — hardcoded English strings in `TenantSwitcher.vue`
4. **Cross-org member invitation** — existing users must re-register when invited to another org

The core architectural change is the **tenant membership table** — decoupling user identity from tenant scope so a single user record can belong to multiple tenants via membership rows.

## Constraints

- All database changes via Goose embedded migrations (`internal/infrastructure/database/migrations/`)
- Follow existing DDD patterns (domain entity → repository interface → infrastructure impl)
- Follow `CLAUDE-API-GUIDELINES.md` for any new/modified HTTP endpoints
- All new code backed by passing tests
- Frontend i18n: all exposed UI must support both French and English
- RLS changes reported to `docs/implementation/security/dynamic-credentials/rls-table-inventory.md`
- `cross_tenant_access` for platform admins is **unchanged** — membership model only affects regular multi-tenant users

## Phase Tracker

| Phase | Description | Status | Notes |
|-------|-------------|--------|-------|
| **1** | **Locale Continuity** | Done | 2026-04-28 |
| 1a | Add `&locale=` to activation email URL | Done | `activation_email_service.go` — added `url.QueryEscape(locale)` param |
| 1b | Change `&lang=` to `&locale=` in invitation URL | Done | `team_invitation_service.go:279` |
| 1c | Remove manual `?lang=` handling from InvitationAcceptanceView | Done | Removed 4-line block from `onMounted` |
| 1d | Persist locale to localStorage before redirect | Done | Added in `handlePasswordSubmit` + `handlePasskeyRegistration` |
| 1e | Apply `preferred_language` to i18n on login | Done | `enhancedI18n.ts` singleton + `auth.ts` login action |
| 1f | Tests: locale flows end-to-end | Done | `TestActivationEmailService` + `TestAuthHandler_Login_MultiTenant` pass |
| **2** | **Tenant Switcher i18n** | Done | 2026-04-28 |
| 2a | Replace hardcoded English in `TenantSwitcher.vue` with `t()` | Done | 5 strings replaced with `t('tenants.switcher.*')` |
| 2b | Add `switcher.*` keys to `en/tenants.json` + `fr/tenants.json` | Done | New files created, glob loader picks them up |
| 2c | Add `PreferredLanguage` to `MultiTenantError` response | Done | `types.go` + `authentication_service.go` + `auth_handler.go` |
| 2d | Apply `preferred_language` before showing tenant select modal | Done | `UnifiedLoginView.vue` + `SimpleLoginForm.vue` — calls `setLocale()` |
| 2e | Audit role slugs in `en/auth.json` + `fr/auth.json` | Done | Added 9 missing slugs: `agency_owner`, `property_agent`, `senior_property_agent`, `accountant`, `compliance_officer`, `office_manager`, `team_leader`, `vendor`, `tenant` |
| 2f | Tests: switcher renders in FR when user pref is FR | Done | vue-tsc clean, 3 backend test cases pass |
| **3a** | **Schema & Domain — Tenant Memberships** | Done | 2026-04-28 |
| 3a.1 | Goose migration: create `tenant_memberships` table | Done | `20260428000001` — RLS + FORCE + tenant_isolation + GRANT |
| 3a.2 | Goose migration: backfill memberships from existing `users` | Done | `20260428000002` — DO $$ with ON CONFLICT |
| 3a.3 | Update RLS inventory document | Done | Rev 16: +1 table, +1 SECURITY DEFINER function, counts updated |
| 3a.4 | Domain: `TenantMembership` entity | Done | `tenant_membership.go` — 8 unit tests pass |
| 3a.5 | Repository: `TenantMembershipRepository` interface + impl | Done | Interface in `repositories.go`, impl uses `database.GetDB` + SECURITY DEFINER |
| 3a.6 | Tests: repository + backfill verification | Done | Domain tests pass, integration tests skipped (requires testcontainer) |
| **3b** | **Provisioning Auto-Link** | Done | 2026-04-28 |
| 3b.1 | Add `FindByEmailGlobal` check before `createPendingUser()` | Done | Both `CreateTenant` and `CreateTenantExpress` paths |
| 3b.2 | Implement `addTenantMembership()` | Done | Creates membership in transaction, skips activation |
| 3b.3 | "Organization added" notification email service | Done | `membership_notification_email_service.go` — EN/FR templates, 6 tests |
| 3b.4 | Tests: provisioning with existing user creates membership | Done | 3 tests: active→membership, new→user, pending→user |
| **3c** | **Invitation Auto-Link** | Done | 2026-04-28 |
| 3c.1 | Add `FindByEmailGlobal` check in `AcceptInvitation` | Done | Delegates to `addMembershipFromInvitation()` |
| 3c.2 | Add `existing_user` + `requires_auth` to `ValidateInvitationToken` | Done | Checks password hash for passwordless detection |
| 3c.3 | Frontend: "Link Account" UI when `existing_user` is true | Done | 3-branch conditional: link / auth-required / register |
| 3c.4 | Frontend: handle auto-link response | Done | `linkAccount()` in composable + `handleLinkAccount()` in view |
| 3c.5 | Tests: invitation acceptance for existing user | Done | 6 backend tests; vue-tsc clean |
| **3d** | **Auth & Switching Read from Memberships** | Done | 2026-04-28 |
| 3d.1 | `Login()` discovers membership-only tenants | Done | `discoverMembershipOnlyTenants()` helper; triggers multi-tenant selector |
| 3d.2 | `GetAvailableTenants` queries memberships | Done | Appends membership tenants after user-record tenants, deduplicates |
| 3d.3 | Goose migration: SECURITY DEFINER function | Done | Already created in 3a (migration `20260428000003`) |
| 3d.4 | Update RLS inventory | Done | Already updated in 3a.3 |
| 3d.5 | `SwitchTenant` membership path | Done | Path B fallback after existing paths; system admin path unchanged |
| 3d.5b | Load role from membership during switch | Done | `applyMembershipRole()` — loads role + permissions from membership.role_id for correct JWT |
| 3d.6 | Adapt magic link + passkey for membership model | Deferred | `users.tenant_id` retained — passwordless flows unchanged until Phase 3e |
| 3d.7 | Tests: login + tenant switch | Done | 4 tests: membership discovery, membership switch, system admin unchanged, login selector |
| **3e** | **Merge Existing Duplicates** | Done | 2026-04-30 |
| 3e.1 | Goose migration: backup duplicate records | Done | `users_dedup_backup` — 4 records backed up |
| 3e.2 | Goose migration: merge duplicates | Done | `20260430000001` — tenant-status-aware, FK repoint, idempotent |
| 3e.3 | Verify: no emails with multiple user records | Done | `remaining_duplicates = 0` confirmed |
| **4** | **Cleanup** | Not started | After Phase 3e stable |
| 4a | Drop `find_user_tenant_ids_by_email()` function | Not started | Goose migration — once all users resolved via memberships |
| 4b | Evaluate removing `FindAllByEmail` | Not started | May still be useful as fallback |
| 4c | Document `cross_tenant_access` retention | Not started | Kept for platform admins |

## Files Created

| File | Phase | Purpose |
|------|-------|---------|
| `frontend/maagi-ui/src/locales/enhanced/en/tenants.json` | 2b | EN translation keys for tenant switcher |
| `frontend/maagi-ui/src/locales/enhanced/fr/tenants.json` | 2b | FR translation keys for tenant switcher |
| `internal/infrastructure/database/migrations/20260428000001_create_tenant_memberships.sql` | 3a.1 | Create table + RLS + SECURITY DEFINER |
| `internal/infrastructure/database/migrations/20260428000002_backfill_tenant_memberships.sql` | 3a.2 | Backfill from existing users |
| `internal/infrastructure/database/migrations/20260428000003_membership_lookup_function.sql` | 3a.2 | SECURITY DEFINER for pre-auth lookup |
| `internal/modules/user/domain/tenant_membership.go` | 3a.4 | TenantMembership domain entity |
| `internal/modules/user/domain/tenant_membership_test.go` | 3a.4 | 8 unit tests |
| `internal/modules/user/infrastructure/repositories/tenant_membership_repository.go` | 3a.5 | Repository implementation |
| `internal/modules/user/infrastructure/repositories/tenant_membership_repository_test.go` | 3a.6 | Integration test suite |
| `internal/modules/user/infrastructure/email/membership_notification_email_service.go` | 3b.3 | EN/FR notification email for auto-linked users |
| `internal/modules/user/infrastructure/email/membership_notification_email_service_test.go` | 3b.3 | 6 tests for notification email |
| `internal/modules/user/application/services/team_invitation_service_test.go` | 3c.5 | 6 tests for invitation auto-link |
| `frontend/maagi-ui/src/locales/enhanced/en/team.json` | 3c.3 | EN "Link Account" translations |
| `frontend/maagi-ui/src/locales/enhanced/fr/team.json` | 3c.3 | FR "Link Account" translations |

## Files Modified

| File | Phase | Change |
|------|-------|--------|
| `internal/modules/user/infrastructure/email/activation_email_service.go` | 1a | Added `&locale=` to activation URL |
| `internal/modules/user/infrastructure/email/activation_email_service_test.go` | 1f | Updated URL assertions to include `&locale=` |
| `internal/modules/user/application/services/team_invitation_service.go` | 1b | Changed `&lang=` to `&locale=` |
| `frontend/maagi-ui/src/features/auth/views/InvitationAcceptanceView.vue` | 1c,1d | Removed `?lang=` handling, added localStorage persist |
| `frontend/maagi-ui/src/i18n/enhancedI18n.ts` | 1e | Added `_i18nInstance` singleton, extended `setLocale()` |
| `frontend/maagi-ui/src/stores/auth.ts` | 1e | Apply `preferred_language` on login |
| `frontend/maagi-ui/src/features/tenants/components/TenantSwitcher.vue` | 2a | Replaced 5 hardcoded strings with `t()` calls |
| `internal/modules/auth/application/services/types.go` | 2c | Added `PreferredLanguage` to `MultiTenantError` |
| `internal/modules/auth/application/services/authentication_service.go` | 2c | Set `PreferredLanguage` from first user record |
| `internal/modules/auth/interfaces/http/handlers/auth_handler.go` | 2c | Include `preferred_language` in error response |
| `internal/modules/auth/interfaces/http/handlers/auth_handler_test.go` | 2f | Added `TestAuthHandler_Login_MultiTenant` (3 cases) |
| `frontend/maagi-ui/src/services/authApi.ts` | 2d | Extract `preferred_language` from 409 error |
| `frontend/maagi-ui/src/features/auth/views/UnifiedLoginView.vue` | 2d | Apply locale before tenant select modal |
| `frontend/maagi-ui/src/features/auth/components/SimpleLoginForm.vue` | 2d | Apply locale before tenant select modal |
| `frontend/maagi-ui/src/locales/enhanced/en/auth.json` | 2e | Added 9 missing role slugs |
| `frontend/maagi-ui/src/locales/enhanced/fr/auth.json` | 2e | Added 9 missing role slugs (FR) |
| `internal/modules/user/domain/repositories.go` | 3a.5 | Added `TenantMembershipRepository` interface |
| `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` | 3a.3 | Rev 16: +1 table, +1 function, counts updated |
| `internal/modules/user/application/services/user_provisioning_service.go` | 3b.1 | Auto-link guard + `addTenantMembership()` |
| `internal/modules/user/application/services/user_provisioning_service_test.go` | 3b.4 | 3 provisioning auto-link tests |
| `internal/modules/user/application/services/team_invitation_service.go` | 3c.1 | `addMembershipFromInvitation()` + `ValidateInvitationToken` flags |
| `cmd/api/bootstrap/modules/user.go` | 3b/3c | Wire membership repo + notification service |
| `cmd/api/main.go` | 3b | Pass email service to `InitializeCrossModuleServices` |
| `frontend/maagi-ui/src/types/teamInvitation.ts` | 3c.3 | Added `existingUser` + `requiresAuth` fields |
| `frontend/maagi-ui/src/services/teamInvitation.service.ts` | 3c.3 | Map new backend fields |
| `frontend/maagi-ui/src/composables/useInvitationAcceptance.ts` | 3c.4 | Added `linkAccount()` method |
| `frontend/maagi-ui/src/features/auth/views/InvitationAcceptanceView.vue` | 3c.3 | 3-branch UI: link / auth-required / register |
| `internal/modules/auth/application/services/tenant_switching_service.go` | 3d.2,3d.5 | Membership discovery in GetAvailableTenants + SwitchTenant |
| `internal/modules/auth/application/services/authentication_service.go` | 3d.1 | discoverMembershipOnlyTenants + login multi-tenant detection |
| `internal/modules/auth/application/services/tenant_switching_service_test.go` | 3d.7 | 3 tests: membership discovery, switch, system admin |
| `internal/modules/auth/application/services/authentication_service_test.go` | 3d.7 | 1 test: login with memberships shows selector |

## Key Decisions

| Decision | Rationale | Date |
|----------|-----------|------|
| Membership table over user cloning | Single identity eliminates password divergence, stale data, redundant activations | 2026-04-27 |
| `cross_tenant_access` retained for platform admins | Serves different purpose: temporary admin inspection vs permanent membership | 2026-04-27 |
| Phase 3e deferred until 3a–3d stable | Removing `users.tenant_id` is invasive; backward-compat during transition | 2026-04-27 |
| Notification email for auto-linked users | Without activation email, agency owner has no signal that new tenant exists | 2026-04-27 |

## Dependency Graph

```
Phase 1 (Locale) ─────────────────── can ship independently
Phase 2 (Switcher i18n) ──────────── can ship independently

Phase 3a (Schema + Domain) ────┐
                               ├──→ Phase 3b (Provisioning) ──┐
                               ├──→ Phase 3c (Invitation)  ───┤
                               │                              ├──→ Phase 3e (Dedup)
                               └──→ Phase 3d (Auth/Switch) ──┘         │
                                                                       ▼
                                                               Phase 4 (Cleanup)
```

Phases 1 and 2 are independent quick wins — can ship before Phase 3 starts.
Phase 3b and 3c can run in parallel after 3a completes.
Phase 3d depends on 3b and 3c (needs membership rows to exist for testing).
Phase 3e is the final step, only after all of 3a–3d are stable in production.
