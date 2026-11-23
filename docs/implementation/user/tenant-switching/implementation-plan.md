# Multi-Tenant Authentication — Implementation Plan

## Overview

This plan implements the design described in [design-doc.md](./design-doc.md) to allow users with accounts in multiple tenants to select which agency they log into, and to switch tenants after login.

---

## Phase 1: Backend Foundation

### Task 1.1: Add `FindAllByEmail` Repository Method

**Files:**
- `internal/modules/user/domain/repositories.go` — Add interface method
- `internal/modules/auth/infrastructure/repositories/user_repository.go` — Add implementation

**Details:**
- Query: `SELECT * FROM user_management.users WHERE email = ? AND status = 'active'` (using GORM `.Find()`)
- Preload `PrimaryRole` only (not full Roles tree — performance)
- Returns `[]*User` slice
- No RLS bypass needed — this query is pre-authentication

**Estimate:** Small

---

### Task 1.2: Enhance Discovery Service

**Files:**
- `internal/modules/auth/application/services/discovery_service.go` — Modify `DiscoverMethods()`

**Details:**
- Replace `FindByEmailGlobal` with `FindAllByEmail`
- For each user found, resolve tenant name via `tenantRepo.FindByID()`
- Populate new `Tenants []TenantOption` and `RequiresSelection bool` fields in response
- If 0 users: return generic response (don't reveal non-existence)
- If 1 user: same as today + populate single tenant info
- If 2+ users: set `requires_selection = true`, return tenant list with role labels

**Dependencies:** Task 1.1

**Estimate:** Medium

---

### Task 1.3: Accept `tenant_id` in Login Request

**Files:**
- `internal/modules/auth/application/services/authentication_service.go` — Modify `LoginRequest` and `Login()`
- `internal/modules/auth/interfaces/http/handlers/auth_handler.go` — Handle `ErrMultipleTenantsFound`

**Details:**
- Add `TenantID string` to `LoginRequest` (optional, validated as UUID if present)
- If `tenant_id` provided: use `FindByEmail(email, tenantID)` instead of `FindByEmailGlobal`
- If `tenant_id` omitted: use `FindAllByEmail`, proceed if 1 result, return 409 if multiple
- New sentinel error `ErrMultipleTenantsFound`
- Handler returns HTTP 409 with `{ error: "multiple_tenants_found", details: { tenants: [...] } }`

**Dependencies:** Task 1.1

**Estimate:** Medium

---

### Task 1.4: Fix Magic Link Multi-Tenant Handling

**Files:**
- `internal/modules/auth/interfaces/http/handlers/magic_link_handler.go` — Modify `RequestMagicLink()`

**Details:**
- In the fallback path (no `tenant_id` provided), replace `FindByEmailGlobal` with `FindAllByEmail`
- If 1 user: proceed as today
- If 2+ users: return HTTP 409 with tenant list (same format as login)
- Frontend must re-request with explicit `tenant_id`

**Dependencies:** Task 1.1

**Estimate:** Small

---

### Task 1.5: Extend Tenant Switching for Regular Users

**Files:**
- `internal/modules/auth/application/services/tenant_switching_service.go` — Modify `SwitchTenant()` and `GetAvailableTenants()`

**Details:**

**`SwitchTenant()`:**
- Current: blocks non-system users at line 88-93
- New: if non-system user, check if same email exists as active user in target tenant
- If yes: generate JWT using the **target tenant's user record** (different user ID, different roles)
- If no: return 403 "you do not have an account in the target organization"

**`GetAvailableTenants()`:**
- Current: only returns cross-tenant access grants for system users
- New: for any user, also query `FindAllByEmail` and include tenants where the user has an active account
- Deduplicate with existing cross-tenant grants

**Dependencies:** Task 1.1

**Estimate:** Medium

---

## Phase 2: Frontend — Tenant Selection at Login

### Task 2.1: Update Auth Discovery Service

**Files:**
- `frontend/maagi-ui/src/services/authDiscovery.service.ts` — Update types and handling
- `frontend/maagi-ui/src/types/auth.ts` — Add `TenantOption` type

**Details:**
- Add `TenantOption` interface: `{ tenant_id, tenant_name, tenant_logo?, user_role }`
- Update `DiscoverResponse` type with `tenants` and `requires_selection` fields
- Update `authApi.ts` login method to accept optional `tenant_id`

**Estimate:** Small

---

### Task 2.2: Create Tenant Selection Modal

**Files:**
- `frontend/maagi-ui/src/features/auth/components/TenantSelectModal.vue` — New component

**Details:**
- Receives `tenants: TenantOption[]` as prop
- Renders a list of agencies with name and role badge
- Emits `select(tenant_id)` event
- Accessible: keyboard navigation, ARIA labels
- i18n keys in both `en/auth.json` and `fr/auth.json`:
  - `auth.tenantSelect.title`: "Select Your Organization" / "Sélectionnez votre organisation"
  - `auth.tenantSelect.subtitle`: "Your account is associated with multiple organizations" / "Votre compte est associé à plusieurs organisations"
  - `auth.tenantSelect.role.owner`: "Property Owner" / "Propriétaire"
  - `auth.tenantSelect.role.renter`: "Renter" / "Locataire"
  - `auth.tenantSelect.role.vendor`: "Service Provider" / "Prestataire"

**Estimate:** Medium

---

### Task 2.3: Integrate Tenant Selection into Login Flow

**Files:**
- `frontend/maagi-ui/src/features/auth/views/LoginView.vue` — Handle 409 response
- `frontend/maagi-ui/src/features/auth/views/MagicLinkRequestView.vue` — Handle 409 response

**Details:**
- On login attempt, if 409 `multiple_tenants_found`:
  1. Show TenantSelectModal with the returned tenant list
  2. On selection, retry login with `tenant_id` included
- On magic link request, if 409 `tenant_selection_required`:
  1. Show TenantSelectModal
  2. On selection, retry magic link request with `tenant_id`
- Store selected `tenant_id` in `localStorage` key `last_tenant_${email_hash}` for future pre-selection

**Estimate:** Medium

---

### Task 2.4: Remember Last Tenant Selection

**Files:**
- `frontend/maagi-ui/src/services/authApi.ts` — Add tenant memory helpers
- `frontend/maagi-ui/src/features/auth/views/LoginView.vue` — Pre-select remembered tenant

**Details:**
- `setLastTenant(email: string, tenantId: string)` — stores in localStorage
- `getLastTenant(email: string): string | null` — retrieves from localStorage
- During discovery, if `requires_selection` and a remembered tenant exists, auto-select it but still show the modal with it pre-highlighted
- User can always change selection

**Estimate:** Small

---

## Phase 3: Post-Login Tenant Switching

### Task 3.1: Fetch Available Tenants on Login

**Files:**
- `frontend/maagi-ui/src/stores/auth.ts` or `useUserContext.ts` — Add `availableTenants` state
- `frontend/maagi-ui/src/services/authApi.ts` — Call `GET /auth/available-tenants` after login

**Details:**
- After successful login, call `GET /api/v1/auth/available-tenants`
- Store result in user context
- If only 1 tenant: no switcher needed
- If 2+ tenants: enable the switcher UI

**Estimate:** Small

---

### Task 3.2: Tenant Switcher Dropdown in App Header

**Files:**
- `frontend/maagi-ui/src/components/TenantSwitcher.vue` — New component
- `frontend/maagi-ui/src/components/AppHeader.vue` — Integrate switcher

**Details:**
- Replaces the static tenant name display in the header when multiple tenants available
- Dropdown shows all available tenants with the current one highlighted
- On selection: calls `POST /api/v1/auth/switch-tenant` with `target_tenant_id`
- On success: stores new access token, reloads user context, navigates to dashboard
- Loading state while switching

**Estimate:** Medium

---

### Task 3.3: Magic Link Email Template Enhancement

**Files:**
- Email template for magic links (location TBD — check `internal/modules/auth/infrastructure/email/`)

**Details:**
- Include tenant name in the magic link email: "Click here to sign in to **AGIRE Group SARL**"
- Prevents confusion for multi-tenant users

**Estimate:** Small

---

## Testing Plan

### Unit Tests
- `FindAllByEmail` returns correct users across tenants
- `Login` with explicit `tenant_id` authenticates against correct tenant
- `Login` without `tenant_id` returns 409 when multiple tenants exist
- `SwitchTenant` allows non-system user to switch to tenant where their email exists
- `SwitchTenant` blocks non-system user from switching to tenant where they have no account
- `GetAvailableTenants` returns email-based tenants for regular users

### Integration Tests
- Full login flow: discover → select tenant → login → verify JWT has correct tenant_id
- Magic link flow: request → 409 → re-request with tenant_id → receive link → verify
- Tenant switch flow: login to tenant A → switch to tenant B → verify new JWT has tenant B's user ID and roles

### E2E Tests
- Multi-tenant user sees tenant selection modal on login
- Selecting a tenant completes login to correct agency
- Tenant switcher in header works after login
- Magic link with multi-tenant email shows tenant selection
- Remembered tenant is pre-selected on subsequent login

---

## Rollout Strategy

1. **Phase 1 (Backend)** can be deployed independently — all changes are backward-compatible
2. **Phase 2 (Frontend login)** should be deployed alongside Phase 1 to handle 409 responses gracefully
3. **Phase 3 (Post-login switching)** can be deployed incrementally after Phases 1-2 are stable

**Feature flag:** `multi_tenant_login_enabled` in `configs/features/feature_flags.json` — when disabled, the backend falls back to `FindByEmailGlobal()` (current behavior).
