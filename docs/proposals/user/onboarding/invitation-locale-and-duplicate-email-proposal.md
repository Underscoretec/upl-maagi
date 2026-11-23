# Invitation Locale Continuity & Duplicate-Email Onboarding

**Date:** 2026-04-27
**Status:** Proposal
**Author:** Engineering
**Revision:** 1.8

### Revision History

| Rev | Date | Changes |
|-----|------|---------|
| 1.0 | 2026-04-27 | Initial proposal covering locale mismatch, duplicate-email onboarding, tenant switcher i18n, and cross-org invitation. |
| 1.1 | 2026-04-27 | Incorporated platform admin-only tenant creation model (no self-signup). Added activation URL locale bug (Flow A). Added `UserProvisioningService` auto-link (3.2.A) alongside invitation auto-link (3.2.B). Reframed "same admin email across tenants" from edge case to primary provisioning workflow. Expanded verification plan with multi-tenant provisioning scenarios (2nd tenant, 10th tenant). Added `pending` account guard edge case. |
| 1.2 | 2026-04-27 | Corrected API endpoint from `POST /api/v1/tenants/express` / `CreateTenantExpress()` to `POST /api/v1/tenants` / `CreateTenant()` (line 146 of `tenant_service.go`). Updated request structure to reflect `CreateTenantRequest` with `Localization.PrimaryLanguage` for language setting. |
| 1.3 | 2026-04-27 | Clarified two-user-record behavior based on a production incident. Confirmed `users` table allows same email across tenants via `(email, tenant_id)` unique index. Documented that `find_user_tenant_ids_by_email()` only returns `active` users — pending users are invisible in the tenant switcher. Explained why second activation often fails (code expiry, admin ignores duplicate email). Added database schema details showing the `active`/`pending` split. |
| 1.4 | 2026-04-27 | Clarified roles: platform admin only provisions tenants, the agency owner (specified via `admin_email`) is the end user who activates. Added `POST /api/v1/tenants/express` (`CreateTenantExpress`) coverage — both endpoints share the same `UserProvisioningService` path, so the auto-link fix applies to both. Added notification email requirement: when auto-linking, the agency owner must receive a "You have been added to {Org}" email since no activation email is sent. Updated implementation plan with step 3b2 (notification email service). |
| 1.5 | 2026-04-27 | Added `TenantSwitcher.vue` hardcoded English strings as concrete bug (5 strings on lines 27, 45, 50, 54, 91) — confirmed via production screenshot. Added **Option 1: Tenant Membership Table** as alternative to cloning user records. Kept Option 2 (clone) as short-term fix. |
| 1.6 | 2026-04-27 | Adopted **Tenant Membership Table** as the primary approach (removed clone option from implementation plan). Added ERD showing `tenant_memberships` table relationships to `users`, `organizations`, and `roles`. Added migration DDL with RLS policy. Restructured Phase 3 into 5 sub-phases (3a: schema, 3b: provisioning, 3c: invitation, 3d: auth/switching, 3e: deduplication) for incremental delivery. Replaced Phase 4 (password sync) with Phase 4 (cleanup) — password divergence is eliminated by the single-identity model. Updated edge cases for membership lifecycle (suspension, removal). Added verification steps 9 (password change) and 10 (membership suspension). |
| 1.7 | 2026-04-27 | Added **passwordless login impact analysis** — magic link and passkey flows both use `user.GetTenantID()` for JWT generation; documented per-file changes needed in Phase 3d/3e. Converted all database DDL to **Goose migration format** (`-- +goose Up/Down`, `StatementBegin/End`, `IF NOT EXISTS`). Added explicit **RLS inventory update steps** in Phases 3a.3, 3d.4, and 3e.7 referencing `docs/implementation/security/dynamic-credentials/rls-table-inventory.md`. Added FORCE + GRANT to migration DDL. Added `find_user_memberships_by_email()` SECURITY DEFINER function in Phase 3d. |
| 1.8 | 2026-04-27 | Documented **cross-tenant access for platform admins** — `cross_tenant_access` table is **not replaced** by the membership model. The two mechanisms serve different purposes: memberships for permanent tenant belonging (agency owners/members), cross-tenant grants for administrative inspection (system admins). Added comparison table and updated `SwitchTenant()` flow diagram showing the three switching paths (primary, system admin via grants, regular user via memberships). Added `cross_tenant_access.go` and `tenant_switching_service.go:198-227` to key files. |

---

## 1. Problem Statement

Four related issues affect the invitation and onboarding experience:

### 1.1 Locale Mismatch After Invitation/Activation Click

The locale mismatch affects **two distinct flows**, both admin-provisioned:

**Flow A — Tenant Activation (Platform Admin creates tenant):**
The platform admin creates a new tenant via `POST /api/v1/tenants` with a `language` field (e.g. `"fr"`). The `UserProvisioningService` creates the admin user with `PreferredLanguage = event.PreferredLanguage` and sends an activation email in the correct language. However, the activation URL (`/activate?email=...&code=...`) carries **no locale parameter**. When the admin clicks the link, the frontend defaults to English (browser default / `getInitialLocale()` fallback).

**Flow B — Team Member Invitation (Agency Admin invites user):**
The agency admin invites a team member or external user (owner, vendor, renter). The invitation email is sent in the **agency's language** (e.g. French). The invitation URL includes `?lang=fr`, but `getInitialLocale()` in `enhancedI18n.ts` checks for `?locale=` (not `?lang=`), so the i18n system initializes in English before the component mounts.

**Shared root causes:**
- `getInitialLocale()` checks `?locale=` — activation URLs have no locale param at all, invitation URLs use `?lang=` instead.
- After accepting/activating and redirecting to the dashboard, the locale is **not persisted** to `localStorage`. The user's `PreferredLanguage` is set server-side, but the frontend never reads it back during the initial redirect.
- The `redirectToDashboard()` call navigates to a new route, losing any query param.

### 1.2 Same Agency Owner Email Across Multiple Tenants

The **standard operating model** is:
1. The **platform admin** creates tenants via `POST /api/v1/tenants`, specifying the **agency owner's email** in the `admin_email` field.
2. The **agency owner** (a different person) receives the activation email and activates their account.

The platform admin is only responsible for provisioning — they do not log in as the agency owner or use the tenant switcher. The agency owner is the end user who must deal with the activation flow.

When the same agency owner manages multiple agencies (or the platform admin provisions multiple tenants with the same owner email), each call to `CreateTenant` triggers `UserProvisioningService.ProvisionUserFromTenantCreation()`, which:
1. Creates a **new, separate user record** (status: `pending`, temp password) in the new tenant's scope.
2. Generates a new activation code (24h expiry).
3. Sends an activation email to the agency owner.

This means the agency owner must **repeat the full activation flow** (click link, set name, set password) for every tenant — even though they already have a verified, active account from a previous tenant. Each tenant ends up with a separate user record, potentially with different passwords.

The same issue occurs when an agency admin invites a user who already has an account in another tenant (e.g. an owner who manages properties across agencies, or an agency manager working for multiple agencies). The invitation acceptance creates a new user record requiring re-registration.

**What happens in practice:**

The system creates **two separate user records** — one per tenant, confirmed by a production incident:

| Tenant | User Status | Activation Code | Outcome |
|--------|------------|-----------------|---------|
| Tenant A (created first) | `active` | `used` | Agency owner activated successfully, set password |
| Tenant B (created second) | `pending` | expired | Agency owner clicks activation link → **fails** |

The agency owner can log in (via the active record in Tenant A), and the tenant switcher uses `find_user_tenant_ids_by_email()` which **only returns `active` users**. So the pending Tenant B user does **not** appear in the switcher — unless the agency owner manages to activate it (setting a potentially different password).

If the agency owner does successfully activate in both tenants, both appear in the switcher. But if the second activation fails or the code expires, the agency owner is stuck: they received an activation email for Tenant B, but they cannot access it.

Additionally, when the auto-link solution is implemented (see 3.2), the agency owner needs to be **notified** that they have been provisioned for a new organization — since they will no longer receive an activation email, there is no other signal that the new tenant exists.

**Key pain points:**
- Agency owner must activate separately for each tenant they are provisioned for — redundant friction.
- The second activation often fails (code expires, or the agency owner assumes the link is a duplicate and ignores it), leaving the user in `pending` and the tenant inaccessible.
- When both activations succeed, password divergence across tenants: each activation sets a new password.
- No mechanism to auto-link an already-activated agency owner to a new tenant.
- Without activation email, there is no notification to the agency owner that a new organization has been provisioned for them.

### 1.3 Tenant Switcher Translation Gaps

Two components handle tenant switching with different i18n maturity:

**`TenantSelectModal.vue`** (login-time picker) has proper i18n with both EN/FR translations and role slug translation via `translateRole()`. However, the switcher appears **before** the user's locale preference is applied, and the backend's multi-tenant login error response does not include `preferred_language`.

**`TenantSwitcher.vue`** (header dropdown, shown after login) has **hardcoded English strings** — confirmed in production with a French-language tenant:
- Line 27: `"Current Tenant"` (should be `"Organisation actuelle"` in FR)
- Line 45: `"Switch to"` (should be `"Changer vers"`)
- Line 50: `"Loading tenants..."` (should be `"Chargement..."`)
- Line 54: `"No other tenants available"` (should be `"Aucune autre organisation disponible"`)
- Line 91: `"Manage Tenants"` (should be `"Gérer les organisations"`)

### 1.4 Cross-Organization Member Invitation

When a user is invited as a **member** (e.g. agency_manager) from another organization and already has an account, the same duplicate-email issue from 1.2 applies. The system creates a separate user record in the new tenant rather than linking the existing identity.

---

## 2. Current Architecture

### Tenant Provisioning Model

Tenants are **exclusively created by platform administrators** — there is no self-signup. The platform admin specifies the **agency owner's email** (`admin_email`); the agency owner is a separate person who receives the activation email.

Two tenant creation endpoints exist (both follow the same async provisioning path):

```
Platform Admin creates tenant (standard)
  POST /api/v1/tenants  ← currently used
    ├─ Input: name, domain, company_info, admin_email, localization (primary_language), etc.
    ├─ Creates tenant record
    ├─ Publishes EnhancedTenantCreatedEvent (includes Localization.PrimaryLanguage as PreferredLanguage)
    └─ Async: UserProvisioningService
         ├─ Creates agency owner user (PreferredLanguage from event)
         ├─ Provisions role templates (based on plan type)
         ├─ Creates activation code (24h expiry)
         └─ Sends activation email to agency owner (localized, but URL has no ?locale= param)  ← BUG

Platform Admin creates tenant (express — may be used later)
  POST /api/v1/tenants/express
    ├─ Input: organization_name, admin_email, plan_type, language, template, etc.
    ├─ Auto-generates domain if not provided
    ├─ Creates tenant record (status: onboarding)
    ├─ Publishes EnhancedTenantCreatedEvent (same as standard path)
    └─ Same async UserProvisioningService flow as above

Agency Admin invites user (after tenant is active)
  POST /api/v1/users/invitations/bulk
    ├─ Input: email, role, optional locale
    ├─ resolveLocale(): explicit → tenant primary language → empty
    ├─ Creates TeamInvitation (Locale stored in DB)
    ├─ Publishes TeamInvitationCreatedEvent (includes Locale)
    └─ Async: InvitationEmailHandler
         ├─ Sends localized email
         └─ URL: /invitations/accept?token=xxx&lang=fr  ← PARAM MISMATCH
```

Both `CreateTenant` and `CreateTenantExpress` publish the same `EnhancedTenantCreatedEvent` and use the same `UserProvisioningService` — the auto-link fix (3.2.A) applies to both paths.

### Locale Flow (Current — Broken)

```
Activation Email (new tenant admin)
  ├─ Email sent in correct language (FR)
  ├─ URL: /activate?email=...&code=...  ← NO LOCALE PARAM
  └─ Frontend: getInitialLocale() → no ?locale= → falls back to 'en'  ← BUG

Invitation Email (team member / external user)
  ├─ Email sent in correct language (FR)
  ├─ URL: /invitations/accept?token=xxx&lang=fr
  ├─ Frontend: getInitialLocale() → checks ?locale= (NOT ?lang=)  ← BUG
  ├─ InvitationAcceptanceView onMounted → reads ?lang= → sets locale  ← TOO LATE
  └─ After accept → redirectToDashboard() → locale lost  ← BUG

Post-Login (both flows)
  ├─ authApi.ts reads user.preferred_language from API
  └─ Sets locale from user context  ← ONLY IF user context loads before first render
```

### User Creation Flow (Multi-Tenant — Current Behavior)

**Database model:** `users` table has a unique index on `(email, tenant_id)` — two records with the same email CAN coexist in different tenants.

**Tenant switcher visibility:** `find_user_tenant_ids_by_email()` SECURITY DEFINER function only returns users with `status = 'active'`. Pending users are invisible in the switcher.

```
Platform admin creates Tenant A with agency owner bob@agency.com
  ├─ UserProvisioningService → createPendingUser() → user (pending, temp password)
  ├─ Activation email sent to bob@agency.com → Bob clicks link → sets real password → status: active
  └─ Bob logs in, single tenant, no switcher needed

Platform admin creates Tenant B with same bob@agency.com
  ├─ UserProvisioningService → createPendingUser() → SECOND user record (pending, new temp password)
  ├─ Activation email sent to bob@agency.com → Bob clicks link → activation often FAILS:
  │   - Code may have expired (24h window)
  │   - Bob may ignore email (assumes duplicate of first)
  │   - If activation succeeds → sets DIFFERENT password → status: active
  ├─ If pending: Tenant B invisible in switcher (find_user_tenant_ids_by_email filters active only)
  └─ If active: Tenant B appears in switcher, but passwords may diverge

Agency admin invites owner@example.com to Tenant B (already active in Tenant A)
  ├─ Creates TeamInvitation → sends invitation email
  ├─ AcceptInvitation:
  │   ├─ FindByEmail(email, tenantB) → not found
  │   ├─ Create NEW user record in Tenant B
  │   │   └─ User fills name + password again (REDUNDANT)
  │   └─ User.PreferredLanguage = invitation.Locale
  └─ Both tenants visible in switcher (both active), potential password divergence
```

### Key Files

| Area | File | Concern |
|------|------|---------|
| Tenant creation (standard) | `tenant_service.go:146-293` | `CreateTenant()` — same email reused across tenants |
| Tenant creation (express) | `tenant_service.go:295-434` | `CreateTenantExpress()` — same provisioning path, may be used later |
| User provisioning | `user_provisioning_service.go:180-260` | Creates new user per tenant, no global email check |
| User cloning | `user_provisioning_service.go:500-538` | `createPendingUser()` — needs auto-link branch |
| Activation email | `activation_email_service.go:51` | URL: `/activate?email=...&code=...` (no locale) |
| Locale resolution | `team_invitation_service.go:159-170` | `resolveLocale()` |
| Invitation URL | `team_invitation_service.go:275-279` | Appends `&lang=` |
| Email localization | `team_invitation_email_service.go:51-111` | Template selection |
| i18n init | `enhancedI18n.ts:139-155` | Checks `?locale=`, not `?lang=` |
| Acceptance view | `InvitationAcceptanceView.vue:634-639` | Reads `?lang=` on mount |
| User creation | `team_invitation_service.go:503-576` | Tenant-scoped FindByEmail |
| Multi-tenant login | `authentication_service.go:114-166` | FindAllByEmail → tenant select |
| Cross-tenant access | `tenant_switching_service.go:198-227` | System admin path — uses `cross_tenant_access` grants (UNCHANGED by membership model) |
| Cross-tenant domain | `cross_tenant_access.go` | Grant validation: `IsActive`, `IsExpired()`, `RevokedAt` |
| Tenant switcher (login) | `TenantSelectModal.vue` | Role translation, locale before render |
| Tenant switcher (header) | `TenantSwitcher.vue:27,45,50,54,91` | **Hardcoded English** — "Current Tenant", "Switch to", etc. |
| Tenant switcher i18n | `en/auth.json:113-131`, `fr/auth.json:113-131` | Role slugs |

---

## 3. Proposed Solution

### 3.1 Fix Locale Continuity (Quick Win)

**Goal:** The language flows seamlessly from admin provisioning / invitation email → acceptance/activation page → onboarding → dashboard.

#### 3.1.A — Add `?locale=` to Activation URL

The activation email URL currently has no locale parameter. Add it:

**File:** `activation_email_service.go:51`
```go
// Before
activationURL := fmt.Sprintf("%s/activate?email=%s&code=%s",
    strings.TrimSuffix(s.baseURL, "/"), email, activationCode)

// After
activationURL := fmt.Sprintf("%s/activate?email=%s&code=%s&locale=%s",
    strings.TrimSuffix(s.baseURL, "/"), email, activationCode, locale)
```

This affects the initial admin onboarding after platform admin creates a tenant.

#### 3.1.B — Unify Invitation URL Parameter Name

Change the backend to use `?locale=` instead of `?lang=` in the invitation URL, matching what `getInitialLocale()` already checks:

**File:** `team_invitation_service.go:277`
```go
// Before
invitationURL += "&lang=" + url.QueryEscape(locale)
// After
invitationURL += "&locale=" + url.QueryEscape(locale)
```

This makes `getInitialLocale()` pick up the locale **before** the Vue app renders, and automatically persists it to `localStorage`.

**Remove** the manual `?lang=` handling from `InvitationAcceptanceView.vue:634-639` (now redundant — `getInitialLocale()` handles it).

#### 3.1.C — Persist Locale to localStorage on Acceptance/Activation

After successful invitation acceptance or account activation, before `redirectToDashboard()`, save the locale:

```typescript
// InvitationAcceptanceView.vue — after acceptWithPassword/acceptWithMagicLink
localStorage.setItem('locale', locale.value)
```

Same in the activation view. This ensures the dashboard route inherits the correct locale even after the `?locale=` query param is lost during navigation.

#### 3.1.D — Apply User's PreferredLanguage After Login

When `authStore.initializeFromWizardSignup()` processes the response, it should read `user.preferred_language` and update the i18n locale:

```typescript
// In initializeFromWizardSignup or the auth store
if (user.preferred_language && ['en', 'fr'].includes(user.preferred_language)) {
  i18n.global.locale.value = user.preferred_language
  localStorage.setItem('locale', user.preferred_language)
}
```

This also fixes the scenario where an existing user logs in and the UI should match their saved preference. This covers both the activation (new tenant admin) and invitation (team member) flows.

**Effort:** Small (4 files, ~20 lines changed)

### 3.2 Auto-Link Existing Users (Provisioning + Invitation)

**Goal:** When an agency owner (or any user) with an existing account is provisioned or invited to a new tenant, they should be auto-linked — no re-activation or re-registration.

**Context:** The platform admin provisions tenants and specifies the agency owner's email. The most common scenario is:
1. **Platform admin creates Tenant A** with `bob@agency.com` → Bob receives activation email, activates account (name, password).
2. **Platform admin creates Tenant B** with the same `bob@agency.com` → Bob should **not** have to re-activate. The new tenant should auto-link to his existing identity, and Bob should be **notified** that a new organization has been provisioned for him.
3. **Agency admin invites** a user who already has an account in another tenant → same auto-link behavior.

#### Approach: Tenant Membership Table

Instead of cloning user records across tenants, introduce a **membership join table** that links a single user identity to multiple tenants with per-tenant roles:

- The `users` table stores identity once (email, name, password hash).
- When the platform admin creates Tenant B with the same email, `UserProvisioningService` detects the active user via `FindByEmailGlobal` and **inserts a membership row** instead of creating a second user record.
- Login and tenant switching read from `tenant_memberships` to determine which tenants a user can access and what role they have in each.
- `find_user_tenant_ids_by_email()` is replaced by a membership query: `SELECT tenant_id FROM tenant_memberships WHERE user_id = ? AND status = 'active'`.
- Password, name, and email are managed in one place — no divergence.

**Advantages:**
- Single source of truth for identity — no password divergence, no stale name/email across clones.
- Clean separation of identity (who you are) from authorization (what you can do in each tenant).
- Adding a user to a new tenant is an INSERT, not a full user clone.
- Password changes, email changes, account deactivation apply globally.
- Per-tenant language preference via membership, not duplicated user records.

#### Relationship to Cross-Tenant Access (Platform Admins)

The current system has **two separate mechanisms** for accessing multiple tenants:

| Mechanism | Used By | How It Works |
|-----------|---------|-------------|
| Duplicate `users` records | Agency owners, members | Same email in multiple tenants → separate user record per tenant |
| `cross_tenant_access` grants | Platform admins (system tenant) | One user in system tenant + grant rows per target agency tenant |

Platform admins (e.g. `sysadmin@maagi.com`) **do not have user records in agency tenants**. They live in the system tenant (`00000000-0000-0000-0000-000000000001`) and access agency tenants via `cross_tenant_access` grants. When switching:
- JWT retains the system admin's roles/permissions (from system tenant).
- `CurrentTenantID` changes to the target agency.
- RLS sets `app.current_tenant_id` to the target, and system admin RLS policies allow access via role check (`current_setting('app.current_user_role') = 'system_admin'`).
- **No target user record is loaded** — unlike multi-tenant agency users.

**The tenant membership model does NOT replace `cross_tenant_access`.** The two serve different purposes:

| Aspect | `tenant_memberships` | `cross_tenant_access` |
|--------|---------------------|----------------------|
| **Purpose** | Permanent tenant belonging (user is a member of the org) | Temporary/administrative access (system admin can inspect the org) |
| **User record** | Single user, N memberships | Single user in system tenant, N grants |
| **Roles** | Per-membership role from the target tenant's role catalog | System admin retains system tenant roles |
| **Lifecycle** | Created when user is provisioned/invited, rarely removed | Can be granted, time-limited, revoked, audited |
| **JWT behavior** | Loads target tenant's role from membership | Keeps system tenant roles, only changes `CurrentTenantID` |
| **RLS behavior** | Standard `tenant_id = app.current_tenant()` | System admin bypass via role check in policy |

**Tenant switching logic after migration** (`SwitchTenant()` in `tenant_switching_service.go`):

```
User requests switch to targetTenantID:

1. If targetTenantID == primaryTenantID → allowed (home tenant)

2. If user is system admin (primaryTenantID == systemTenantID):
   → Check cross_tenant_access grants (UNCHANGED)
   → JWT: system roles, CurrentTenantID = target

3. If user is NOT system admin:
   → Check tenant_memberships for (user_id, target_tenant_id, status='active')
   → Load role from membership
   → JWT: target tenant role from membership, CurrentTenantID = target
```

Path 2 (system admin) is **unchanged** — `cross_tenant_access` continues to work as before. Only Path 3 (regular multi-tenant users) changes from loading a duplicate user record to reading a membership row.

**Migration path:** This can be done incrementally (see Phase 3 in Implementation Plan):
1. Create `tenant_memberships` table and backfill from existing `users`.
2. Update provisioning and invitation to insert memberships for known users.
3. Migrate login/auth/switching to read from memberships (Path 3 only; Path 2 unchanged).
4. Deduplicate user records (final cleanup).

#### ERD: Tenant Membership Model

```
┌─────────────────────────────┐       ┌──────────────────────────────────────┐
│  tenant.organizations       │       │  user_management.users               │
├─────────────────────────────┤       ├──────────────────────────────────────┤
│ PK  id           UUID       │       │ PK  id                 UUID         │
│     tenant_id    UUID       │       │     email              VARCHAR  UQ  │
│     name         VARCHAR    │       │     password_hash      VARCHAR      │
│     domain       VARCHAR    │       │     first_name         VARCHAR      │
│     status       VARCHAR    │       │     last_name          VARCHAR      │
│     agency_type  VARCHAR    │       │     phone              VARCHAR      │
│     ...                     │       │     status             VARCHAR      │
└──────────┬──────────────────┘       │     preferred_language VARCHAR      │
           │                          │     email_verified_at  TIMESTAMPTZ  │
           │ 1                        │     metadata           JSONB        │
           │                          │     created_at         TIMESTAMPTZ  │
           ├──────────────────┐       │     updated_at         TIMESTAMPTZ  │
           │                  │       └──────────┬───────────────────────────┘
           │ N                │                  │
┌──────────▼──────────────────▼───┐              │ 1
│  user_management                │              │
│  .tenant_memberships   (NEW)    │              │ N
├─────────────────────────────────┤   ┌──────────▼───────────────────────────┐
│ PK  id               UUID      │   │  user_management.tenant_memberships  │
│ FK  user_id          UUID  ────────►│  (same table, showing FK direction)  │
│ FK  tenant_id        UUID  ◄───┤   └──────────────────────────────────────┘
│ FK  role_id          UUID  ──┐ │
│     status           VARCHAR │ │       ┌──────────────────────────────┐
│     preferred_language VARC  │ │       │  user_management.roles       │
│     joined_at        TSTZ   │ │       ├──────────────────────────────┤
│     invited_by       UUID   │ └──────►│ PK  id          UUID         │
│     created_at       TSTZ   │         │     tenant_id   UUID         │
│     updated_at       TSTZ   │         │     name        VARCHAR      │
│                             │         │     slug        VARCHAR      │
│  UQ (user_id, tenant_id)   │         │     category    VARCHAR      │
└─────────────────────────────┘         │     ui_profile  VARCHAR      │
                                        └──────────────────────────────┘
```

**Key changes from current model:**
- `users.tenant_id` is **removed** — the user is no longer scoped to a single tenant.
- `users.email` becomes globally unique (not `(email, tenant_id)`).
- `users.primary_role_id` is removed — role is per-membership, not per-user.
- The new `tenant_memberships` table holds the N:M relationship between users and tenants, with per-tenant role assignment and language preference.

**Goose Migration** (`internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_create_tenant_memberships.sql`):

```sql
-- +goose Up
-- Migration: Create tenant_memberships table
-- Purpose: Decouple user identity from tenant scope. Users have one identity,
--          memberships link them to tenants with per-tenant role and language.

CREATE TABLE IF NOT EXISTS user_management.tenant_memberships (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            UUID NOT NULL,
    tenant_id          UUID NOT NULL,
    role_id            UUID REFERENCES user_management.roles(id),
    status             VARCHAR(20) NOT NULL DEFAULT 'active',
    preferred_language VARCHAR(10) DEFAULT 'fr',
    joined_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    invited_by         UUID,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_user_tenant UNIQUE (user_id, tenant_id)
);

CREATE INDEX IF NOT EXISTS idx_memberships_user_id ON user_management.tenant_memberships(user_id);
CREATE INDEX IF NOT EXISTS idx_memberships_tenant_id ON user_management.tenant_memberships(tenant_id);
CREATE INDEX IF NOT EXISTS idx_memberships_status ON user_management.tenant_memberships(status);

-- RLS: enable + force + tenant_isolation policy
ALTER TABLE user_management.tenant_memberships ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.tenant_memberships FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_management.tenant_memberships
    USING (tenant_id = app.current_tenant());

-- Grant access to application role
GRANT SELECT, INSERT, UPDATE, DELETE ON user_management.tenant_memberships TO app_user;

COMMENT ON TABLE user_management.tenant_memberships IS
    'Links a user identity to one or more tenants with per-tenant role and language preference.';

-- +goose Down
DROP TABLE IF EXISTS user_management.tenant_memberships;
```

**RLS inventory update required:** Add `tenant_memberships` to `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` under `user_management` schema (see Phase 3a implementation step).

#### Impact on Passwordless Login (Magic Link & Passkey)

The tenant membership model affects passwordless login flows because both currently resolve `tenant_id` from `user.GetTenantID()` (the `users.tenant_id` column). This must be adapted:

**Magic Link Flow:**
- `GenerateMagicLink` calls `FindByEmail(email, tenantID)` — currently queries `users WHERE email = ? AND tenant_id = ?`. After migration, this becomes a membership join: `users JOIN tenant_memberships ON ... WHERE email = ? AND tenant_memberships.tenant_id = ?`.
- `ValidateMagicLink` calls `FindByEmail(email, *magicLink.TenantID)` — same adaptation.
- The magic link record itself stores `TenantID` (nullable). This is unaffected — the magic link table is separate.

**Passkey Flow:**
- `FinishLogin` calls `user.GetTenantID()` to set JWT claims. After migration, tenant_id comes from the selected membership, not the user record.
- Passkey credentials store their own `tenant_id` — this column is unaffected (it's on `auth.passkey_credentials`, not `users`).
- `BeginAuthenticatedRegistration` checks `user.GetTenantID() == tenantID` — must be adapted to check membership.

**JWT Token Generation:**
- `authService.generateTokens(user)` reads `user.GetTenantID()` for the `tenant_id` JWT claim. After Phase 3e (user deduplication), this must be changed to accept `tenantID` as a parameter resolved from the active membership or session context.

**Migration strategy:** During Phases 3a–3d, `users.tenant_id` is retained for backward compatibility. Auth flows continue to read it. Only in Phase 3e is the column removed, at which point all auth flows must be updated to resolve tenant from memberships. The key files to update:

| File | Current Behavior | Phase 3e Change |
|------|-----------------|-----------------|
| `magic_link_service.go:244` | `user.GetTenantID()` | Resolve from membership via magic link's `TenantID` |
| `passkey_service.go:581` | `user.GetTenantID()` | Resolve from credential's `TenantID` |
| `authentication_service.go:392` | `user.GetTenantID()` for JWT | Accept `tenantID` parameter from login/switch context |
| `passkey_service.go:181` | `user.GetTenantID() == tenantID` | Query `tenant_memberships WHERE user_id = ? AND tenant_id = ?` |

#### 3.2.A — Auto-Link During Tenant Provisioning

Modify `UserProvisioningService.ProvisionUserFromTenantCreation()` to check for an existing user globally before creating a new one:

```go
// In ProvisionUserFromTenantCreation, before createPendingUser()

existingUser, err := s.userRepo.FindByEmailGlobal(ctx, adminEmail)
if err == nil && existingUser != nil && existingUser.Status == UserStatusActive {
    // User already has an active account — create a membership, not a user
    return s.addTenantMembership(ctx, existingUser, event.AggregateID, role, event.PreferredLanguage)
}

// Truly new user — proceed with createPendingUser + activation email
```

`addTenantMembership` would:
1. INSERT a row into `tenant_memberships` with the user's ID, target tenant, assigned role, and language.
2. **Skip the activation email** — the agency owner is already verified.
3. **Send a notification email** instead — informing the agency owner that they have been provisioned for a new organization (e.g. "You have been added to {OrganizationName}. Log in and use the organization switcher to access it."). Without this notification, the agency owner has no way of knowing a new tenant was created for them.

On next login, the agency owner sees the new tenant in the tenant switcher and can switch to it immediately.

This applies to both `POST /api/v1/tenants` and `POST /api/v1/tenants/express` since both use the same `UserProvisioningService`.

#### 3.2.B — Auto-Link During Invitation Acceptance

Same pattern for the invitation flow. Modify `AcceptInvitation` in `TeamInvitationService`:

```go
// After FindByEmail(email, invitation.TenantID) returns error (not found)

existingUser, globalErr := s.userRepo.FindByEmailGlobal(ctx, invitation.Email)
if globalErr == nil && existingUser != nil && existingUser.Status == UserStatusActive {
    // User has a verified account — create membership, not a new user
    return s.addMembershipFromInvitation(ctx, existingUser, invitation, role)
}

// Truly new user — proceed with full registration
```

**Token validation enhancement:** The `ValidateInvitationToken` response should include an `existing_user` flag so the frontend can adapt the UI:

- `existing_user: false` → Show full registration form (name, password).
- `existing_user: true` → Show confirmation screen: "You already have a MAAGI account. Click below to link {OrganizationName} to your account." with a single "Link Account" button.

For password-based users, clicking "Link Account" creates the membership directly (no re-entry needed). For passwordless users (magic link / passkey), the user must authenticate first (see 3.2.C below).

#### 3.2.C — Authenticate-Then-Link (Fallback for Passwordless Users)

If the existing user has no password (magic link / passkey only), they must prove ownership of their account:

1. `ValidateInvitationToken` returns `existing_user: true, requires_auth: true`.
2. Frontend shows: "You already have a MAAGI account. Please sign in to link this organization."
3. User is redirected to login with a redirect back to the acceptance URL.
4. After login, the acceptance endpoint recognizes the authenticated user and creates the membership.

#### Summary

| Scenario | Current Behavior | Proposed Behavior |
|----------|-----------------|-------------------|
| Platform admin creates 2nd tenant with same agency owner email | Activation email → often fails (code expires) → tenant inaccessible | Membership created + notification email → agency owner sees new tenant in switcher immediately |
| Platform admin creates 10th tenant with same email | 10 separate activations, most fail | 10 membership rows, 1 user record, zero friction after first activation |
| Agency admin invites existing user from another org | Full re-registration (name, password) | "Link Account" one-click → membership created |
| Invitation for passwordless user | Full re-registration | Redirect to login, then membership created |

### 3.3 Fix Tenant Switcher i18n

#### 3.3.A — Translate Hardcoded Strings in TenantSwitcher.vue

Replace all hardcoded English strings in `TenantSwitcher.vue` with i18n keys:

```vue
<!-- Before -->
<div class="text-xs ...">Current Tenant</div>
<!-- After -->
<div class="text-xs ...">{{ t('tenants.switcher.currentTenant') }}</div>
```

Add corresponding keys to both locale files:

```json
// en/tenants.json
"switcher": {
  "currentTenant": "Current Tenant",
  "switchTo": "Switch to",
  "loading": "Loading tenants...",
  "noOtherTenants": "No other tenants available",
  "manageTenants": "Manage Tenants"
}

// fr/tenants.json
"switcher": {
  "currentTenant": "Organisation actuelle",
  "switchTo": "Changer vers",
  "loading": "Chargement des organisations...",
  "noOtherTenants": "Aucune autre organisation disponible",
  "manageTenants": "Gérer les organisations"
}
```

#### 3.3.B — Include PreferredLanguage in Multi-Tenant Login Response

The `TenantSelectModal` (login-time picker) appears before the user's locale is known. The backend should return `preferred_language` in the multi-tenant error response:

```go
// authentication_service.go — MultiTenantError response
type MultiTenantError struct {
    Tenants           []TenantOption
    PreferredLanguage string  // from the first user record found
}
```

The frontend applies this locale before rendering the `TenantSelectModal`:

```typescript
if (err.preferred_language && ['en', 'fr'].includes(err.preferred_language)) {
  i18n.global.locale.value = err.preferred_language
  localStorage.setItem('locale', err.preferred_language)
}
```

#### 3.3.C — Ensure All Role Slugs Are Translated

The `translateRole()` function falls back to `tenant.user_role` (raw English name) when the slug isn't in the translation file. Current coverage:

**Translated:** `platform_administrator`, `agency_admin`, `agency_manager`, `property_manager`, `finance_manager`, `property_owner`, `service_provider`, `renter`, `leasing_agent`, `maintenance_coordinator`

**Action:** Audit that all role slugs provisioned by `RoleTemplateService` (from plan templates like `real-estate-starter.yaml`) are present in both `en/auth.json` and `fr/auth.json`. For custom roles created by agencies, the fallback to the raw name is acceptable.

**Effort:** Small (1 component, 2 locale files, 1 backend field)

### 3.4 Cross-Organization Member Invitation

This is the same issue as 3.2 but for internal agency roles (e.g. an agency manager working for multiple agencies). The fix from 3.2.B covers this — `FindByEmailGlobal` checks all tenants regardless of the invitation's role type (owner, member, renter, agency_manager). A membership row is created with the role from the invitation and the `preferred_language` from the invitation locale or target tenant language.

---

## 4. Implementation Plan

### Phase 1: Locale Continuity (Priority: High, Effort: Small)

| Step | File | Change |
|------|------|--------|
| 1a | `activation_email_service.go` | Add `&locale={locale}` to activation URL |
| 1b | `team_invitation_service.go` | Change `&lang=` to `&locale=` in invitation URL |
| 1c | `InvitationAcceptanceView.vue` | Remove manual `?lang=` handling (now handled by i18n init) |
| 1d | `InvitationAcceptanceView.vue` | Add `localStorage.setItem('locale', locale.value)` before redirect |
| 1e | Activation view (if separate) | Same localStorage persistence as 1d |
| 1f | Auth store / `userContextAdapter.ts` | Apply `preferred_language` to i18n locale on login |
| 1g | Verify | Test both flows: activation (new admin) and invitation (team member) |

### Phase 2: Tenant Switcher i18n (Priority: High, Effort: Small)

| Step | File | Change |
|------|------|--------|
| 2a | `TenantSwitcher.vue` | Replace 5 hardcoded English strings with `t()` calls |
| 2b | `en/tenants.json`, `fr/tenants.json` | Add `switcher.*` translation keys |
| 2c | `authentication_service.go` | Add `PreferredLanguage` to `MultiTenantError` / `TenantOption` |
| 2d | Auth store login flow | Apply `preferred_language` before showing tenant select modal |
| 2e | `en/auth.json`, `fr/auth.json` | Audit and add any missing role slugs |

### Phase 3: Tenant Membership Table (Priority: High, Effort: Large — Phased)

#### Phase 3a: Schema & Domain (no behavioral change yet)

| Step | File | Change |
|------|------|--------|
| 3a.1 | Goose migration: `YYYYMMDDHHMMSS_create_tenant_memberships.sql` | Create `user_management.tenant_memberships` table with RLS ENABLE + FORCE + `tenant_isolation` policy + `app_user` grants (see DDL above) |
| 3a.2 | Goose migration: `YYYYMMDDHHMMSS_backfill_tenant_memberships.sql` | Backfill memberships from existing `users` — one membership per user record: `INSERT INTO tenant_memberships (user_id, tenant_id, role_id, status, preferred_language, joined_at) SELECT id, tenant_id, primary_role_id, status, preferred_language, created_at FROM users` |
| 3a.3 | `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` | Add `tenant_memberships` row to `user_management` schema table (tenant_id: Yes, RLS: Yes, FORCE: Yes, Policies: tenant_isolation). Update summary counts (total tables, tables with tenant_id, fully protected). |
| 3a.4 | Domain | Create `TenantMembership` domain entity with `UserID`, `TenantID`, `RoleID`, `Status`, `PreferredLanguage`, `JoinedAt` |
| 3a.5 | Repository | Create `TenantMembershipRepository` — `Create`, `FindByUserID`, `FindByUserAndTenant`, `FindActiveByEmail` (uses SECURITY DEFINER for pre-auth email lookup) |
| 3a.6 | Verify | Backfill produces correct membership count; existing behavior unchanged |

#### Phase 3b: Provisioning uses memberships (auto-link)

| Step | File | Change |
|------|------|--------|
| 3b.1 | `user_provisioning_service.go` | Add `FindByEmailGlobal` check before `createPendingUser()` — if active user exists, call `addTenantMembership()` instead (applies to both `CreateTenant` and `CreateTenantExpress`) |
| 3b.2 | `user_provisioning_service.go` | Implement `addTenantMembership()` — INSERT membership row, skip activation email |
| 3b.3 | New: `membership_notification_email_service.go` | "Organization added" notification email — localized, includes org name, explains tenant switcher |
| 3b.4 | Verify | Platform admin creates 2 tenants with same email → 1st requires activation, 2nd gets membership + notification |

#### Phase 3c: Invitation uses memberships (auto-link)

| Step | File | Change |
|------|------|--------|
| 3c.1 | `team_invitation_service.go` | Add `FindByEmailGlobal` check in `AcceptInvitation` — if active user exists, call `addMembershipFromInvitation()` |
| 3c.2 | `team_invitation_handler.go` | Add `existing_user` + `requires_auth` flags to `ValidateInvitationToken` response |
| 3c.3 | `InvitationAcceptanceView.vue` | Show "Link Account" UI when `existing_user` is true |
| 3c.4 | `useInvitationAcceptance.ts` | Handle auto-link response (skip form, show success) |
| 3c.5 | Verify | Create user in Tenant A → Invite same email to Tenant B → Membership created, no re-registration |

#### Phase 3d: Auth & tenant switching read from memberships

| Step | File | Change |
|------|------|--------|
| 3d.1 | `authentication_service.go` | `FindAllByEmail` queries memberships joined to users (instead of multiple user records) |
| 3d.2 | `tenant_switching_service.go` | `GetAvailableTenants` queries `tenant_memberships WHERE user_id = ? AND status = 'active'` (replaces `find_user_tenant_ids_by_email`) |
| 3d.3 | Goose migration: `YYYYMMDDHHMMSS_replace_tenant_lookup_with_membership.sql` | Create new SECURITY DEFINER function `user_management.find_user_memberships_by_email(TEXT)` that queries `tenant_memberships JOIN users`. Update or deprecate `find_user_tenant_ids_by_email()`. |
| 3d.4 | `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` | Add new SECURITY DEFINER function to the inventory table |
| 3d.5 | JWT claims | `tenant_id` in JWT comes from the selected membership, not from `users.tenant_id` |
| 3d.6 | `magic_link_service.go`, `passkey_service.go` | Adapt passwordless login to resolve tenant from membership/credential instead of `user.GetTenantID()` (see "Impact on Passwordless Login" section) |
| 3d.7 | Verify | Login (password, magic link, passkey) with multi-tenant user → switcher shows all tenants from memberships → switch works |

#### Phase 3e: User identity deduplication

| Step | File | Change |
|------|------|--------|
| 3e.1 | Goose migration: `YYYYMMDDHHMMSS_deduplicate_users.sql` | Deduplicate user records: for each email with multiple records, keep the `active` one, merge metadata, delete duplicates. Use `-- +goose StatementBegin` / `-- +goose StatementEnd` for DO $$ block. |
| 3e.2 | Goose migration: `YYYYMMDDHHMMSS_remove_tenant_id_from_users.sql` | Drop `tenant_id` column from `users` (identity no longer scoped to tenant). Drop `idx_users_email_tenant_unique` index. |
| 3e.3 | Same migration | Change `users.email` unique index from `(email, tenant_id)` to just `(email)` |
| 3e.4 | Same migration | Drop `users.primary_role_id` column (role is per-membership) |
| 3e.5 | Domain/Repos | Update `User` domain entity and all repositories to remove `TenantID` and `PrimaryRoleID` fields. Update `generateTokens()` to accept `tenantID` parameter. |
| 3e.6 | Goose migration: `YYYYMMDDHHMMSS_update_users_rls_to_membership.sql` | Update `users` RLS policy — user visibility based on membership join: `USING (id IN (SELECT user_id FROM tenant_memberships WHERE tenant_id = app.current_tenant()))` |
| 3e.7 | `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` | Update `users` row — change Notes to reflect membership-based policy. Remove `tenant_id: Yes` → `tenant_id: No (via membership join)`. Update summary counts. |
| 3e.8 | Verify | Full regression — all auth flows (password, magic link, passkey), tenant switching, role-based access |

**Note:** Phase 3e is the most invasive step. Phases 3a–3d can be shipped incrementally while keeping backward compatibility (the `users.tenant_id` column is still read by existing code; memberships are the new source of truth for multi-tenant resolution). Phase 3e removes the legacy column once all consumers have migrated.

**All database changes use Goose embedded migrations** in `internal/infrastructure/database/migrations/`. Migrations are embedded in the Go binary and run automatically on application startup via `GooseStartupCoordinator`.

### Phase 4: Cleanup (Priority: Low, after Phase 3e)

| Step | File | Change |
|------|------|--------|
| 4a | Migration | Drop `find_user_tenant_ids_by_email()` SECURITY DEFINER function (replaced by membership queries) |
| 4b | Codebase | Remove `FindAllByEmail` from auth user repository (replaced by membership lookups) |
| 4c | Codebase | Remove `cross_tenant_access` table if fully replaced by memberships |

---

## 5. Edge Cases

| Scenario | Expected Behavior |
|----------|-------------------|
| Platform admin creates tenant with `language: "fr"` | Activation email in FR, activation URL has `?locale=fr`, activation page in FR, onboarding wizard in FR |
| Platform admin creates 1st tenant with `bob@agency.com` | Full activation flow: user created + membership for Tenant A → email → click link → set password → active |
| Platform admin creates 2nd–Nth tenant with same email | Membership row inserted for each new tenant + notification email → agency owner sees all tenants in switcher on next login |
| Agency admin invites user who exists in another tenant | "Link Account" one-click → membership created (password users) or redirect-to-login (passwordless users) |
| Invitation with no locale, tenant has no primary language | Default to `'en'`, URL has no `?locale=` param, frontend uses localStorage/default |
| User in Tenant A uses passkey, invited to Tenant B | Redirect to login, authenticate with passkey, then membership created |
| Duplicate membership (same user + same tenant) | `UNIQUE(user_id, tenant_id)` constraint prevents; invitation returns "user_already_exists" |
| Membership suspended by agency admin | `status = 'suspended'` — user cannot access that tenant, filtered from switcher |
| Agency owner removed from one tenant | `status = 'removed'` — tenant disappears from switcher, user identity unchanged |
| Password change | Single password hash on user record — applies to all tenants automatically, no sync needed |
| Agency changes primary language after invitations sent | No impact — invitation locale was resolved at send time and stored on the invitation record |
| Platform admin creates tenant for email with only a `pending` (not yet activated) user | No auto-link — treat as new user, send activation email (only link to `active` users) |

---

## 6. Security Considerations

- **Membership model:** Single password hash per user — consistent across all tenants by design. No divergence risk.
- **Authenticate-then-link:** For passwordless users, proving account ownership before creating membership ensures no unauthorized tenant access.
- **RLS adaptation:** Membership-based RLS must ensure a user can only see data in tenants where they have an active membership. The `app.current_tenant()` pattern remains — the membership table is used for tenant discovery, not for per-request authorization.
- **Token validation `existing_user` flag:** Does not expose sensitive data — it only indicates that an account exists for that email. The email is already known from the invitation itself.
- **Activation URL locale:** Adding `?locale=` to activation URLs does not leak any sensitive information — it only carries the language preference set by the platform admin during tenant creation.
- **Membership suspension/removal:** Agency admins can suspend or remove a user from their tenant without affecting the user's identity or access to other tenants.

---

## 7. Verification Plan

1. **Activation locale (first tenant):** Platform admin creates tenant with `language: "fr"` → Agency owner receives activation email in FR → Click link → Verify activation page renders in FR → Complete activation → Verify onboarding wizard in FR → Verify dashboard in FR
2. **Auto-link provisioning (subsequent tenants):** Platform admin creates second tenant with same agency owner email → Verify **notification email** sent (not activation email) → Verify membership row created → Agency owner logs in → Verify new tenant appears in switcher → Switch to new tenant successfully
3. **Auto-link provisioning (10 tenants):** Platform admin creates 10 tenants with same agency owner email → Only first requires activation → Remaining 9 create membership rows + notification emails → All 10 appear in tenant switcher
4. **Invitation locale (team member):** Agency admin (FR agency) invites owner → Owner receives email in FR → Click link → Verify acceptance page renders in FR → Accept → Verify dashboard renders in FR → Logout → Login again → Verify FR persists
5. **Auto-link invitation:** Agency admin of Tenant B invites `bob@example.com` (active in Tenant A) → Verify "Link Account" UI (no re-registration) → Membership created → Login → Verify both tenants in switcher → Switch between them
6. **Tenant switcher i18n:** Login with multi-tenant user → Verify switcher labels in correct language (no "Current Tenant" in FR) → Verify all role names are translated → Switch tenant → Verify dashboard locale matches
7. **Cross-org member:** Invite existing user as `agency_manager` to new org → Verify membership created with correct role
8. **Passwordless user:** User in Tenant A uses magic link only → Invite to Tenant B → Verify redirect-to-login flow → After login → Verify membership created
9. **Password change:** User changes password → Verify single update on user record → Login to all tenants with new password succeeds
10. **Membership suspension:** Agency admin suspends user → Verify tenant disappears from switcher → Other tenants unaffected
