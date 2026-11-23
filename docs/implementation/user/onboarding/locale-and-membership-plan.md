# Invitation Locale & Tenant Membership — Implementation Plan

**Proposal:** [invitation-locale-and-duplicate-email-proposal.md](../../../proposals/user/onboarding/invitation-locale-and-duplicate-email-proposal.md) (Rev 1.8)
**Progress Tracker:** [locale-and-membership-progress.md](./locale-and-membership-progress.md)
**Date:** 2026-04-28

## Conventions

- **Migrations:** Goose SQL in `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_description.sql`
- **API endpoints:** Follow `CLAUDE-API-GUIDELINES.md` (`presentation.SendSuccessResponse()`, tenant context extraction, proper error codes)
- **Domain entities:** `internal/modules/{module}/domain/`
- **Repository interfaces:** `internal/modules/{module}/domain/repositories.go`
- **Repository implementations:** `internal/modules/{module}/infrastructure/repositories/`
- **Tests:** `*_test.go` alongside source files; use `testify/assert` + `testify/require`
- **Frontend i18n:** All user-visible strings in both `en/*.json` and `fr/*.json`
- **RLS changes:** Update `docs/implementation/security/dynamic-credentials/rls-table-inventory.md`

---

## Phase 1: Locale Continuity

**Goal:** Email language → landing page language → dashboard language, seamlessly.
**Parallelizable:** Backend (1a, 1b) and frontend (1c, 1d, 1e) can run concurrently.

### 1a — Backend: Add `&locale=` to Activation URL

**File:** `internal/modules/user/infrastructure/email/activation_email_service.go`
**Line:** ~51

```go
// Change:
activationURL := fmt.Sprintf("%s/activate?email=%s&code=%s",
    strings.TrimSuffix(s.baseURL, "/"), email, activationCode)
// To:
activationURL := fmt.Sprintf("%s/activate?email=%s&code=%s&locale=%s",
    strings.TrimSuffix(s.baseURL, "/"), email, activationCode, url.QueryEscape(locale))
```

**Test:** Update `activation_email_service_test.go` — verify URL contains `&locale=en` or `&locale=fr`.

### 1b — Backend: Unify Invitation URL Parameter

**File:** `internal/modules/user/application/services/team_invitation_service.go`
**Line:** ~277

```go
// Change:
invitationURL += "&lang=" + url.QueryEscape(locale)
// To:
invitationURL += "&locale=" + url.QueryEscape(locale)
```

**Test:** Update `team_invitation_service_test.go` — verify invitation URL contains `&locale=` not `&lang=`.

### 1c — Frontend: Remove Manual `?lang=` Handling

**File:** `frontend/maagi-ui/src/features/auth/views/InvitationAcceptanceView.vue`
**Lines:** 634-639

Remove the `onMounted` block that reads `route.query.lang` — now handled by `getInitialLocale()` which reads `?locale=` at i18n init time.

### 1d — Frontend: Persist Locale on Acceptance/Activation

**File:** `frontend/maagi-ui/src/features/auth/views/InvitationAcceptanceView.vue`

Before `redirectToDashboard()` in both `handlePasswordSubmit` and magic link acceptance:
```typescript
localStorage.setItem('locale', locale.value)
```

Same in the activation view (if separate).

### 1e — Frontend: Apply `preferred_language` After Login

**File:** `frontend/maagi-ui/src/services/userContextAdapter.ts` or auth store

After login response is processed:
```typescript
if (user.preferred_language && ['en', 'fr'].includes(user.preferred_language)) {
  const i18n = useI18n()
  i18n.locale.value = user.preferred_language
  localStorage.setItem('locale', user.preferred_language)
}
```

### 1f — Tests

- **Backend:** `go test ./internal/modules/user/infrastructure/email/ -run TestActivationEmail -v`
- **Backend:** `go test ./internal/modules/user/application/services/ -run TestInvitation -v`
- **Frontend:** Manual verification — create invitation in FR tenant → click link → verify FR throughout

---

## Phase 2: Tenant Switcher i18n

**Goal:** No hardcoded English in tenant switcher. Role names translated. Locale applied before modal.
**Parallelizable:** Frontend (2a, 2b) and backend (2c) can run concurrently.

### 2a — Frontend: Translate TenantSwitcher.vue

**File:** `frontend/maagi-ui/src/features/tenants/components/TenantSwitcher.vue`

Add `const { t } = useI18n()` to setup, then replace:

| Line | Before | After |
|------|--------|-------|
| 27 | `"Current Tenant"` | `{{ t('tenants.switcher.currentTenant') }}` |
| 45 | `"Switch to"` | `{{ t('tenants.switcher.switchTo') }}` |
| 50 | `"Loading tenants..."` | `{{ t('tenants.switcher.loading') }}` |
| 54 | `"No other tenants available"` | `{{ t('tenants.switcher.noOtherTenants') }}` |
| 91 | `"Manage Tenants"` | `{{ t('tenants.switcher.manageTenants') }}` |

### 2b — Frontend: Add Translation Keys

**File:** `frontend/maagi-ui/src/locales/enhanced/en/tenants.json` (create or extend)

```json
{
  "switcher": {
    "currentTenant": "Current Organization",
    "switchTo": "Switch to",
    "loading": "Loading organizations...",
    "noOtherTenants": "No other organizations available",
    "manageTenants": "Manage Organizations"
  }
}
```

**File:** `frontend/maagi-ui/src/locales/enhanced/fr/tenants.json`

```json
{
  "switcher": {
    "currentTenant": "Organisation actuelle",
    "switchTo": "Changer vers",
    "loading": "Chargement des organisations...",
    "noOtherTenants": "Aucune autre organisation disponible",
    "manageTenants": "Gerer les organisations"
  }
}
```

### 2c — Backend: Add `PreferredLanguage` to Multi-Tenant Error

**File:** `internal/modules/auth/application/services/types.go`

Add `PreferredLanguage string` to `MultiTenantError` struct.

**File:** `internal/modules/auth/application/services/authentication_service.go`

Set `PreferredLanguage` from the first user record found during `FindAllByEmail`.

**File:** `internal/modules/auth/interfaces/http/handlers/auth_handler.go`

Include `preferred_language` in the JSON response for multi-tenant error.

### 2d — Frontend: Apply Locale Before Tenant Select Modal

**File:** Auth store login flow (where `MultiTenantError` is handled)

```typescript
if (err.preferred_language && ['en', 'fr'].includes(err.preferred_language)) {
  i18n.global.locale.value = err.preferred_language
  localStorage.setItem('locale', err.preferred_language)
}
```

### 2e — Audit Role Slugs

Compare role slugs in `configs/roles/` templates against `en/auth.json` and `fr/auth.json` `tenantSelect.roles.*` keys. Add any missing translations.

### 2f — Tests

- **Frontend:** Verify `TenantSwitcher.vue` renders in FR when locale is FR
- **Backend:** `go test ./internal/modules/auth/... -run TestMultiTenant -v` — verify `preferred_language` in response

---

## Phase 3a: Schema & Domain — Tenant Memberships

**Goal:** Create the table, backfill from existing data, build the domain layer. No behavioral change.

### 3a.1 — Goose Migration: Create Table

**File:** `internal/infrastructure/database/migrations/20260428000001_create_tenant_memberships.sql`

See proposal for full DDL. Key elements:
- `user_management.tenant_memberships` with `(user_id, tenant_id)` unique constraint
- RLS ENABLE + FORCE + `tenant_isolation` policy using `app.current_tenant()`
- GRANT SELECT, INSERT, UPDATE, DELETE to `app_user`
- SECURITY DEFINER function `user_management.find_user_memberships_by_email(TEXT)` for pre-auth lookup

### 3a.2 — Goose Migration: Backfill

**File:** `internal/infrastructure/database/migrations/20260428000002_backfill_tenant_memberships.sql`

```sql
-- +goose StatementBegin
DO $$
BEGIN
    INSERT INTO user_management.tenant_memberships (user_id, tenant_id, role_id, status, preferred_language, joined_at)
    SELECT u.id, u.tenant_id, u.primary_role_id, u.status, u.preferred_language, u.created_at
    FROM user_management.users u
    WHERE u.tenant_id IS NOT NULL
    ON CONFLICT (user_id, tenant_id) DO NOTHING;
END $$;
-- +goose StatementEnd
```

### 3a.3 — Update RLS Inventory

**File:** `docs/implementation/security/dynamic-credentials/rls-table-inventory.md`

Add to `user_management` table:
```
| tenant_memberships | Yes | Yes | Yes | tenant_isolation | Added YYYYMMDDHHMMSS; links users to tenants with per-tenant role |
```

Update summary counts: total tables +1, tables with tenant_id +1, fully protected +1.

### 3a.4 — Domain Entity

**File:** `internal/modules/user/domain/tenant_membership.go`

```go
type TenantMembership struct {
    domain.Entity
    UserID            domain.ID
    TenantID          domain.ID
    RoleID            *domain.ID
    Status            string // active, suspended, removed
    PreferredLanguage string
    JoinedAt          time.Time
    InvitedBy         *domain.ID
}
```

Follow pattern from `cross_tenant_access.go` for validation methods.

### 3a.5 — Repository

**Interface:** `internal/modules/user/domain/repositories.go` — add `TenantMembershipRepository`
**Impl:** `internal/modules/user/infrastructure/repositories/tenant_membership_repository.go`

Methods: `Create`, `FindByUserID`, `FindByUserAndTenant`, `FindActiveByEmail` (SECURITY DEFINER), `UpdateStatus`.

### 3a.6 — Tests

- Repository integration tests with test DB
- Verify backfill count matches user count
- Verify RLS isolation (membership in Tenant A not visible from Tenant B context)

---

## Phase 3b: Provisioning Auto-Link

**Goal:** Platform admin creates 2nd tenant with same email → membership created, notification sent, no activation.

### 3b.1 — Modify UserProvisioningService

**File:** `internal/modules/user/application/services/user_provisioning_service.go`

In `ProvisionUserFromTenantCreation()`, before `createPendingUser()`:

```go
existingUser, err := s.userRepo.FindByEmailGlobal(ctx, adminEmail)
if err == nil && existingUser != nil && existingUser.Status == UserStatusActive {
    return s.addTenantMembership(ctx, existingUser, event, role)
}
```

### 3b.2 — Implement `addTenantMembership()`

Same file. Creates membership row, publishes event, triggers notification email.

### 3b.3 — Notification Email Service

**File:** `internal/modules/user/infrastructure/email/membership_notification_email_service.go`

Two templates: `membership_notification_en` and `membership_notification_fr`.
Content: "You have been added to {OrganizationName}. Log in and use the organization switcher to access it."

### 3b.4 — Tests

- `user_provisioning_service_test.go`: mock `FindByEmailGlobal` returning active user → verify membership created, not user
- `membership_notification_email_service_test.go`: verify EN/FR templates render correctly

---

## Phase 3c: Invitation Auto-Link

**Goal:** Existing user invited to new org → "Link Account" one-click, no re-registration.

### 3c.1 — Modify AcceptInvitation

**File:** `internal/modules/user/application/services/team_invitation_service.go`

After `FindByEmail(email, tenantID)` returns not found:

```go
existingUser, globalErr := s.userRepo.FindByEmailGlobal(ctx, invitation.Email)
if globalErr == nil && existingUser != nil && existingUser.Status == UserStatusActive {
    return s.addMembershipFromInvitation(ctx, existingUser, invitation, role)
}
```

### 3c.2 — Add `existing_user` Flag to ValidateInvitationToken

**File:** `internal/modules/user/interfaces/http/handlers/team_invitation_handler.go`

Add `ExistingUser bool` and `RequiresAuth bool` to the validation response DTO.
Check `FindByEmailGlobal` in the handler and set flags accordingly.

### 3c.3 — Frontend: "Link Account" UI

**File:** `frontend/maagi-ui/src/features/auth/views/InvitationAcceptanceView.vue`

When `invitation.existing_user` is true:
- Show confirmation panel instead of registration form
- Button: "Link Account" / "Lier le compte"
- Success message: "Your account has been linked to {OrgName}" / "Votre compte a ete lie a {OrgName}"

### 3c.4 — Frontend: Handle Auto-Link Response

**File:** `frontend/maagi-ui/src/composables/useInvitationAcceptance.ts`

Add `linkAccount(token)` method that calls `POST /api/v1/invitations/accept` with minimal payload (no password needed).

### 3c.5 — Tests

- `team_invitation_service_test.go`: existing user → membership created, user returned
- `team_invitation_handler_test.go`: validate returns `existing_user: true`
- Frontend: verify "Link Account" UI renders when flag is set

---

## Phase 3d: Auth & Switching Read from Memberships

**Goal:** Login and tenant switcher use memberships instead of duplicate user records.
**Note:** Path 2 (system admin via `cross_tenant_access`) is unchanged.

### 3d.1 — Authentication Service

**File:** `internal/modules/auth/application/services/authentication_service.go`

Modify multi-tenant user path: query `tenant_memberships JOIN users` instead of `FindAllByEmail` returning multiple user records.

### 3d.2 — Tenant Switching Service

**File:** `internal/modules/auth/application/services/tenant_switching_service.go`

In `GetAvailableTenants()`, replace `find_user_tenant_ids_by_email()` call with membership query for non-system users.

In `SwitchTenant()`, Path 3: load role from `tenant_memberships` instead of loading target tenant's user record.

### 3d.3 — Goose Migration: SECURITY DEFINER Function

**File:** `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_membership_lookup_function.sql`

```sql
CREATE OR REPLACE FUNCTION user_management.find_user_memberships_by_email(p_email TEXT)
RETURNS TABLE (user_id UUID, tenant_id UUID, role_id UUID, status TEXT)
LANGUAGE SQL SECURITY DEFINER
SET search_path = pg_catalog, user_management
AS $$
    SELECT tm.user_id, tm.tenant_id, tm.role_id, tm.status
    FROM user_management.tenant_memberships tm
    JOIN user_management.users u ON u.id = tm.user_id
    WHERE u.email = p_email AND tm.status = 'active';
$$;
```

### 3d.4 — Update RLS Inventory

Add new SECURITY DEFINER function to inventory.

### 3d.5 — JWT: Tenant from Membership

Modify `generateTokens()` / `generateSwitchResponse()` to accept `tenantID` from membership context rather than `user.GetTenantID()`.

### 3d.6 — Passwordless Login Adaptation

**Files:** `magic_link_service.go`, `passkey_service.go`

During Phases 3a–3d, `users.tenant_id` is retained. Auth flows still read it. The membership query is the **new primary path** for multi-tenant discovery, but `user.GetTenantID()` still works for single-tenant scenarios.

Full adaptation (removing `user.GetTenantID()` dependency) happens in Phase 3e.

### 3d.7 — Tests

- Login with multi-tenant user → switcher shows tenants from memberships
- Tenant switch → JWT contains correct tenant_id from membership
- System admin switch → unchanged (still uses `cross_tenant_access`)
- Magic link + passkey login → works with membership model

---

## Phase 3e: User Identity Deduplication

**Goal:** Merge duplicate user records. Remove `users.tenant_id`. Single identity per email.
**Prerequisite:** Phases 3a–3d stable in production.

### 3e.1 — Goose Migration: Deduplicate Users

For each email with multiple records: keep the `active` one (prefer most recent), merge metadata, delete duplicates. Use `StatementBegin/End` for DO $$ block.

### 3e.2 — Goose Migration: Schema Changes

- Drop `users.tenant_id` column
- Drop `idx_users_email_tenant_unique` index
- Create `idx_users_email_unique` on `(email)` alone
- Drop `users.primary_role_id` column

### 3e.3 — Goose Migration: Update Users RLS

```sql
DROP POLICY IF EXISTS tenant_isolation ON user_management.users;
CREATE POLICY tenant_isolation ON user_management.users
    USING (id IN (
        SELECT user_id FROM user_management.tenant_memberships
        WHERE tenant_id = app.current_tenant()
    ));
```

### 3e.4 — Update RLS Inventory

Update `users` row: tenant_id No (via membership join). Update summary counts.

### 3e.5 — Domain & Repository Changes

- Remove `TenantID` and `PrimaryRoleID` from `User` entity
- Update `generateTokens()` to accept explicit `tenantID` parameter
- Update all `FindByEmail(email, tenantID)` to use membership join
- Update `magic_link_service.go`, `passkey_service.go` to resolve tenant from context

### 3e.6 — Tests

Full regression: password login, magic link, passkey, tenant switch (all 3 paths), role-based access, RLS isolation.

---

## Phase 4: Cleanup

**Goal:** Remove deprecated code and functions.

### 4a — Drop Legacy Function

Goose migration: `DROP FUNCTION IF EXISTS user_management.find_user_tenant_ids_by_email(TEXT);`

### 4b — Remove FindAllByEmail

Remove from auth user repository interface and implementation. All callers now use membership lookups.

### 4c — Evaluate cross_tenant_access Retention

Document decision: retained for platform admin access. Not replaced by memberships.

---

## Agent Assignment Strategy

Phases 1 and 2 are independent and can be implemented by separate agents in parallel.

Phase 3a is a prerequisite for 3b, 3c, and 3d. After 3a completes:
- **3b** (provisioning) and **3c** (invitation) can run in parallel — they touch different services
- **3d** (auth/switching) should run after 3b and 3c, as it needs membership data to test against

Phase 3e runs only after 3a–3d are stable.

| Agent | Phases | Focus |
|-------|--------|-------|
| Backend Agent 1 | 1a, 1b, 2c | Backend locale fixes + multi-tenant error response |
| Frontend Agent 1 | 1c, 1d, 1e, 2a, 2b, 2d, 2e | Frontend locale + switcher i18n |
| Backend Agent 2 | 3a | Schema, domain, repository, migrations |
| Backend Agent 3 | 3b | Provisioning auto-link + notification email |
| Backend Agent 4 | 3c.1, 3c.2 | Invitation auto-link backend |
| Frontend Agent 2 | 3c.3, 3c.4 | "Link Account" UI |
| Backend Agent 5 | 3d | Auth/switching + membership queries |
| Backend Agent 6 | 3e | Deduplication (after 3d stable) |
