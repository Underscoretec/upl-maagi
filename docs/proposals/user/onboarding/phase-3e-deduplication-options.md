# Phase 3e: User Deduplication — Options Analysis

**Date:** 2026-04-28
**Context:** Phases 1–3d shipped. `tenant_memberships` table operational. New users auto-linked via memberships. Existing duplicate user records (same email, different tenants) continue to work through the legacy path.

**Question:** Should `users.tenant_id` be removed, or kept as "home tenant"?

---

## Current State (After Phase 3d)

```
users table:
  - email + tenant_id unique index (allows same email in multiple tenants)
  - tenant_id used by: 65 Go files, RLS policies on users table, JWT generation,
    all FindByEmail(email, tenantID) queries, passwordless login flows
  - Existing duplicates: e.g. francoisezorogou@gmail.com has 2 user records
    (one per tenant, each with different user_id, potentially different passwords)

tenant_memberships table (NEW):
  - user_id + tenant_id unique index
  - Backfilled from existing users (1 membership per user record)
  - New users get membership instead of duplicate record (Phase 3b/3c)
  - Auth/switching reads memberships as fallback (Phase 3d)
```

Two user populations coexist:
- **Legacy users:** Multiple user records for the same email. Switching works via `loadTargetTenantUser()` (loads the duplicate record from the target tenant).
- **New users (post-Phase 3b):** Single user record + N membership rows. Switching works via the membership fallback path.

---

## Option A: Keep `users.tenant_id` as "Home Tenant"

`users.tenant_id` stays in the schema. It represents the tenant where the user was **first created** (their "home" or "primary" tenant). Existing duplicates are left as-is.

### What Changes

| Area | Change | Effort |
|------|--------|--------|
| Schema | None | Zero |
| RLS policies | None — `users` table keeps `tenant_id = app.current_tenant()` | Zero |
| JWT generation | None — `user.GetTenantID()` continues to work | Zero |
| `FindByEmail(email, tenantID)` | None — still queries by email + tenant_id | Zero |
| Passwordless login | None — `magic_link.TenantID` and `passkey_credential.TenantID` still resolve correctly | Zero |
| `FindAllByEmail` | Kept — returns duplicate user records for legacy users | Zero |
| Event handlers (65 files) | None — all `user.GetTenantID()` calls continue to work | Zero |
| Existing duplicates | Left in place — both records remain active | Zero |
| Password divergence (legacy) | Remains for existing duplicates — each record has its own password hash | Accepted |

### What Doesn't Change

- `users.tenant_id` column stays
- `idx_users_email_tenant_unique` index stays
- `users.primary_role_id` column stays
- All 65 files using `GetTenantID()` stay unchanged
- All RLS policies stay unchanged
- `find_user_tenant_ids_by_email()` function stays (for legacy users)
- `cross_tenant_access` table stays (for system admins)

### New Behavior (Already Shipped)

- **New tenant provisioning:** `UserProvisioningService` checks `FindByEmailGlobal`. If active user exists → creates membership, not duplicate. User's `tenant_id` stays as original home tenant.
- **Invitation acceptance:** `AcceptInvitation` checks `FindByEmailGlobal`. If active user exists → creates membership, not duplicate.
- **Login:** `discoverMembershipOnlyTenants()` finds membership-only tenants and adds them to the tenant selector.
- **Switching:** Membership path fires as fallback when no duplicate user record exists in target tenant.
- **Available tenants:** `GetAvailableTenants()` merges user-record tenants + membership tenants.

### Pros

1. **Zero risk** — no schema changes, no RLS changes, no code changes to 65+ files
2. **Fully backward compatible** — existing users, sessions, events, handlers all work unchanged
3. **Already done** — Phases 1–3d deliver all the functional benefits without Phase 3e
4. **Incremental** — legacy duplicates naturally become irrelevant over time as membership model handles new multi-tenant users
5. **Passwordless login unaffected** — magic link and passkey flows don't need adaptation
6. **No migration risk** — no data merging, no FK repointing, no chance of data loss

### Cons

1. **Dual model forever** — two code paths coexist (legacy duplicate-user + membership). Cognitive overhead for developers.
2. **Password divergence persists** for existing duplicate users — if a user changes their password in Tenant A, Tenant B still has the old hash. (Mitigated: multi-tenant login verifies against all accounts, any match succeeds.)
3. **Data duplication** — existing duplicates remain (2 user records instead of 1). Minor storage cost.
4. **`FindAllByEmail` still needed** — the legacy function returning multiple user records can't be removed.
5. **Stale user data** — if a user updates their name/email in one tenant, the other duplicate record doesn't update. (Mitigated: rare scenario, users rarely change names.)

### Required Fix (Shipped)

The membership switch path must load the role from `membership.role_id`, not from the primary user's role. Without this, users with different roles across organizations get the wrong UI profile and permissions. **Fix shipped in Phase 3d patch** — `applyMembershipRole()` loads the role and permissions from the target tenant before JWT generation.

### Mandatory Cleanup: Merge Existing Duplicates

While `users.tenant_id` stays and the schema doesn't change, the existing duplicate user records **must be cleaned up** to eliminate password divergence and stale data. This is a data migration (not a schema change) and can be executed tenant-by-tenant with rollback capability.

**Current duplicates:**

| Email | User Status | Tenant | Tenant Status | Action |
|-------|------------|--------|---------------|--------|
| `ceo@butlerhomes.com` | `pending` | Butler Homes (`47bc10ce`) | **inactive** | Safe delete — abandoned tenant, never activated |
| `ceo@butlerhomes.com` | `active` | Butler Homes (`1f5ad259`) | onboarding | **Keep** as primary |
| `francoisezorogou@gmail.com` | `active` | AGIRE Group SARL (`5825f022`) | onboarding | **Keep** as primary (earliest) |
| `francoisezorogou@gmail.com` | `active` | UAT LLC (`f71a4ee7`) | onboarding | Delete record, create membership, repoint FKs |

#### Step 1: Identify Duplicates (with Tenant Status)

```sql
SELECT u.email, u.id AS user_id, u.tenant_id, o.name AS tenant_name,
       u.status AS user_status, o.status AS tenant_status,
       u.last_login_at, u.created_at
FROM user_management.users u
JOIN tenant.organizations o ON o.tenant_id = u.tenant_id
WHERE u.email IN (
    SELECT email FROM user_management.users GROUP BY email HAVING COUNT(*) > 1
)
ORDER BY u.email, u.created_at;
```

This reveals cases where duplicates exist because the **same tenant was re-created** (e.g. first tenant deactivated, second created with same name/email). The tenant status is critical for deciding which record to keep.

#### Step 2: Pick Primary Record

For each duplicate email, the **primary** record is selected using this priority:
1. User in an **active or onboarding** tenant (over inactive/suspended tenants)
2. User with `active` status (over `pending` or `inactive`)
3. If multiple candidates remain, the one with the most recent `last_login_at`
4. If still tied, the one with the earliest `created_at` (first activated)

Records in **inactive/suspended tenants** with `pending` user status are safe deletes — the user never activated and the tenant is abandoned.

**Example from production data:**

| Email | User Status | Tenant Status | Action |
|-------|------------|---------------|--------|
| `ceo@butlerhomes.com` in tenant `47bc10ce` | pending | **inactive** | Delete — abandoned tenant, user never activated |
| `ceo@butlerhomes.com` in tenant `1f5ad259` | active | onboarding | **Keep** — active user in live tenant |

#### Step 3: Ensure Memberships Exist

For duplicates in **active/onboarding tenants**, create a membership pointing to the primary user_id before deleting the duplicate record. Skip memberships for inactive/suspended tenants — no point linking a user to an abandoned tenant.

```sql
-- For each duplicate user record in a live tenant that is NOT the primary:
INSERT INTO user_management.tenant_memberships (user_id, tenant_id, role_id, status, preferred_language, joined_at)
SELECT :primary_user_id, u.tenant_id, u.primary_role_id, u.status, u.preferred_language, u.created_at
FROM user_management.users u
JOIN tenant.organizations o ON o.tenant_id = u.tenant_id
WHERE u.id = :duplicate_user_id
  AND o.status NOT IN ('inactive', 'suspended')  -- skip abandoned tenants
ON CONFLICT (user_id, tenant_id) DO NOTHING;
```

#### Step 4: Repoint FK References

Tables that reference `users.id` via FK or business logic — each must be updated to point from the duplicate user_id to the primary user_id:

| Table | FK Column | Notes |
|-------|-----------|-------|
| `auth.sessions` | `user_id` | Active sessions for duplicate user |
| `auth.passkey_credentials` | `user_id` | Passkey registrations |
| `user_management.user_roles` | `user_id` | Role assignments |
| `user_management.activation_codes` | `user_email` | By email, not user_id — no repoint needed |
| `user_management.magic_links` | `user_id` (if exists) | Magic link associations |
| `user_management.team_invitations` | `invited_by` | May reference duplicate as inviter |
| `user_management.tenant_memberships` | `user_id` | Repoint to primary |
| `owner.owners` | `user_id` | Owner profile links |
| `rental.renters` | `user_id` (if exists) | Renter profile links |
| `notifications.notification_preferences` | `user_id` | Per-user prefs |

```sql
-- Example: repoint owner records
UPDATE owner.owners SET user_id = :primary_user_id
WHERE user_id = :duplicate_user_id;

-- Example: repoint sessions
UPDATE auth.sessions SET user_id = :primary_user_id
WHERE user_id = :duplicate_user_id;
```

#### Step 5: Delete Duplicate Records

```sql
-- Remove user_roles for duplicate
DELETE FROM user_management.user_roles WHERE user_id = :duplicate_user_id;

-- Remove the duplicate user record
DELETE FROM user_management.users WHERE id = :duplicate_user_id;
```

#### Step 6: Verify

```sql
-- Should return 0 after cleanup
SELECT COUNT(*) FROM user_management.users
WHERE email IN (SELECT email FROM user_management.users GROUP BY email HAVING COUNT(*) > 1);
```

#### Implementation: Goose Migration

**File:** `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_merge_duplicate_users.sql`

The migration should:
1. Run inside a transaction (Goose default)
2. Use `DO $$ ... $$` with `StatementBegin/End` for PL/pgSQL
3. Log each merge operation via `RAISE NOTICE`
4. Be idempotent (safe to re-run)
5. Only merge when the primary record is `active`
6. **Check tenant status** — records in `inactive`/`suspended` tenants with `pending` user status are safe deletes (no FK repointing needed, no membership created)
7. Records in live tenants (`active`/`onboarding`) get full FK repoint + membership creation

**Primary selection logic in PL/pgSQL:**

```sql
-- For each duplicate email, pick the primary user:
-- Priority: active tenant > inactive tenant, then active user > pending user,
-- then most recent login, then earliest creation.
SELECT u.id INTO primary_id
FROM user_management.users u
JOIN tenant.organizations o ON o.tenant_id = u.tenant_id
WHERE u.email = dup_email
ORDER BY
    CASE o.status WHEN 'active' THEN 1 WHEN 'onboarding' THEN 2 ELSE 3 END,
    CASE u.status WHEN 'active' THEN 1 WHEN 'pending' THEN 2 ELSE 3 END,
    u.last_login_at DESC NULLS LAST,
    u.created_at ASC
LIMIT 1;
```

#### Rollback Strategy

Before the migration runs, snapshot the affected records:

```sql
CREATE TABLE IF NOT EXISTS user_management.users_dedup_backup AS
SELECT * FROM user_management.users
WHERE email IN (SELECT email FROM user_management.users GROUP BY email HAVING COUNT(*) > 1);
```

If rollback is needed, restore from this backup table.

#### Scheduling

This cleanup should be executed **after Phases 1–3d are stable in production** (2+ weeks). It can be run during a maintenance window since it modifies production data, but the blast radius is limited to the N duplicate users (currently 2).

---

## Option B: Remove `users.tenant_id` (Full Single-Identity)

`users.tenant_id` is dropped. Each email has exactly one user record. All tenant associations live exclusively in `tenant_memberships`. The user record becomes a pure identity object.

### What Changes

| Area | Change | Effort |
|------|--------|--------|
| Schema | Drop `users.tenant_id`, `users.primary_role_id`. Change email unique index from `(email, tenant_id)` to `(email)`. | 1 migration |
| Data migration | Merge duplicate user records: keep one per email, repoint all FKs, merge metadata, delete duplicates. | 1 large migration |
| RLS policies | `users` policy changes from `tenant_id = app.current_tenant()` to `id IN (SELECT user_id FROM tenant_memberships WHERE tenant_id = app.current_tenant())` — subquery on every user access. | 1 migration + performance testing |
| JWT generation | `generateTokens(user)` must accept `tenantID` as parameter (no longer on user). All 8 callers updated. | ~8 files |
| `FindByEmail(email, tenantID)` | Must JOIN through `tenant_memberships` instead of WHERE on `users.tenant_id`. | ~6 repository files |
| `FindAllByEmail` | No longer returns multiple records — returns 1 user. Tenant discovery is membership-only. | ~3 files |
| `user.GetTenantID()` | Removed from domain entity. All 65 call sites must resolve tenant from context/membership. | 40+ files |
| Passwordless login | `magic_link_service.go` and `passkey_service.go` must resolve tenant from `magic_link.TenantID` / `credential.TenantID` instead of `user.GetTenantID()`. | 2 files |
| Event handlers | All handlers that call `user.GetTenantID()` to set RLS context or publish events must get `tenantID` from event payload or context instead. | 30+ files |
| `Entity` base struct | `TenantID` is on the shared `Entity` base. Removing it from users means either: (a) users don't embed `Entity`, or (b) `TenantID` is left on `Entity` but ignored for users. Both are messy. | Domain layer |
| `user_roles` table | Currently FK to `users`. With deduplicated users, role assignment becomes per-membership (already in `tenant_memberships.role_id`), but `user_roles` is used by Preload in many queries. | ~10 files |
| FK references | Tables referencing `users.id`: `auth.sessions`, `owner.owners`, `rental.renters`, `auth.passkey_credentials`, `user_management.activation_codes`, `user_management.magic_links`, `user_management.team_invitations`, etc. All duplicate user_id FKs must be repointed to the merged primary ID. | 1 data migration, FK integrity validation |
| Test suite | Widespread test changes — any test that creates a user with `TenantID` must be updated. | 50+ test files |

### Detailed Migration Steps

1. **Goose migration: Merge duplicates** — For each email with N records, keep the `active` one with the most recent `last_login_at`. Create memberships for any missing tenants. Repoint all FK references (`auth.sessions.user_id`, `owner.owners.user_id`, etc.) from duplicate IDs to primary ID. Delete duplicates.
2. **Goose migration: Drop columns** — `ALTER TABLE users DROP COLUMN tenant_id`, `DROP COLUMN primary_role_id`. Drop `idx_users_email_tenant_unique`, create `idx_users_email_unique` on `(email)`.
3. **Goose migration: Update RLS** — Replace `tenant_isolation` policy on `users` with membership-join-based policy.
4. **Domain changes** — Remove `TenantID` and `PrimaryRoleID` from `User` entity. Update `NewUser()`, `NewUserWithRole()`, `NewUserPasswordless()`.
5. **Repository changes** — All `FindByEmail(email, tenantID)` → membership join. `FindByID` → no longer filtered by tenant (user is global).
6. **Auth changes** — `generateTokens()` accepts `tenantID` param. `Login()` resolves tenant from membership. `RefreshToken()` resolves tenant from session.
7. **Event handler changes** — All 30+ handlers using `user.GetTenantID()` switch to reading tenant from event payload.
8. **Passwordless changes** — Magic link and passkey services resolve tenant from their own domain objects.

### Pros

1. **Clean architecture** — single source of truth for identity, clean separation of identity from tenant authorization
2. **No password divergence** — single password hash per email, changes apply everywhere
3. **No stale data** — name, email, metadata changes apply globally
4. **No dual code paths** — all tenant resolution goes through memberships
5. **`FindAllByEmail` can be removed** — simplifies codebase
6. **Smaller user table** — no duplicate rows

### Cons

1. **Massive blast radius** — touches 65+ Go files, 50+ tests, 3 migrations, RLS policies, domain layer, all auth flows
2. **High regression risk** — any error in FK repointing or RLS policy change could cause data leaks or access failures
3. **Performance concern** — `users` RLS with subquery through `tenant_memberships` is slower than direct `tenant_id =` comparison. Every user query pays this cost.
4. **Entity base struct problem** — `User` inherits `TenantID` from `Entity`. Removing it requires either breaking the inheritance or special-casing users.
5. **Irreversible** — once duplicates are merged and columns dropped, rollback requires restoring from backup
6. **Long stabilization** — weeks of testing across all 7 UI profiles, all auth methods, all event handlers
7. **Blocks other work** — large PR touching 65+ files creates merge conflicts with all other feature branches
8. **Passwordless login risk** — magic link and passkey flows are security-critical; changing their tenant resolution is high-risk

---

## Comparison

| Factor | Option A (Keep) | Option B (Remove) |
|--------|:-:|:-:|
| Code changes | 0 files | 65+ files |
| Migration risk | None | High (FK repointing, RLS change) |
| Regression risk | None | High (auth, passwordless, events) |
| Time to ship | Already done | Weeks |
| Password divergence | Legacy users only | Eliminated |
| Data duplication | Legacy users only | Eliminated |
| Dual code paths | Yes (legacy + membership) | No |
| Performance impact | None | Negative (subquery RLS) |
| Reversibility | N/A | Irreversible |
| Developer cognitive load | Two paths to understand | One clean path |
| New users affected | No (already use memberships) | No |
| Existing users affected | No | Yes (data migration) |
| Blocks other work | No | Yes (large PR) |

---

## Recommendation

**Option A (Keep `users.tenant_id`)** for now. The functional benefits are already shipped (Phases 1–3d). New users won't have duplicates. The legacy dual path adds minor cognitive overhead but carries zero risk.

**Option B** is the architecturally cleaner end state, but the cost/risk ratio is unfavorable at this stage. It can be revisited when:
- The codebase has comprehensive integration tests covering all auth flows
- There's a dedicated sprint for the migration with no other feature work in flight
- The number of legacy duplicate users is quantified and a tenant-by-tenant rollout plan is prepared

The optional cleanup from Option A (merging existing duplicates without removing the column) can be done incrementally as a lower-risk alternative to Option B.

---

## Appendix: Option B — Full File Impact Inventory

### Source Files Using `user.GetTenantID()` (44 files)

All of these call `GetTenantID()` on a user object to resolve the tenant context. In Option B, every call site must be changed to resolve tenant from membership, event payload, or request context instead.

**Auth module (8 files):**
| File | Usage |
|------|-------|
| `internal/modules/auth/application/handlers/password_reset_email_handler.go` | RLS context for password reset email |
| `internal/modules/auth/application/services/authentication_service.go` | JWT generation, tenant status check on refresh, multi-tenant login |
| `internal/modules/auth/application/services/discovery_service.go` | Auth method discovery per tenant |
| `internal/modules/auth/application/services/passkey_service.go` | Tenant verification during passkey registration + login |
| `internal/modules/auth/application/services/tenant_switching_service.go` | Primary tenant resolution, switch response generation |
| `internal/modules/auth/infrastructure/events/auth_event_handlers.go` | Login/logout event publishing with tenant context |
| `internal/modules/auth/interfaces/http/handlers/magic_link_handler.go` | Tenant context for magic link flows |
| `internal/modules/user/interfaces/http/handlers/team_invitation_handler.go` | Invitation acceptance tenant validation |

**User module (5 files):**
| File | Usage |
|------|-------|
| `internal/modules/user/application/eventhandlers/role_provisioning_handler.go` | RLS context for async role provisioning |
| `internal/modules/user/application/services/cross_tenant_access_service.go` | Validates source tenant is system tenant |
| `internal/modules/user/domain/user_role_validator.go` | Role-tenant validation |
| `internal/modules/user/infrastructure/events/invitation_email_handler.go` | Tenant context for invitation email |
| `internal/modules/user/infrastructure/events/user_event_handlers.go` | User event publishing |

**Financial module (6 files):**
| File | Usage |
|------|-------|
| `internal/modules/financial/domain/agency_account.go` | Tenant for account creation |
| `internal/modules/financial/domain/owner_account.go` | Tenant for account creation |
| `internal/modules/financial/domain/renter_account.go` | Tenant for account creation |
| `internal/modules/financial/infrastructure/events/engagement_closed_handler.go` | RLS context for financial event handling |
| `internal/modules/financial/infrastructure/events/payment_received_event_handler.go` | RLS context for payment event handling |
| `internal/modules/financial/infrastructure/events/settlement_event_handler.go` | RLS context for settlement |
| `internal/modules/financial/infrastructure/events/tax_installment_due_expense_handler.go` | RLS context for tax expense |
| `internal/modules/financial/infrastructure/events/work_order_completed_expense_handler.go` | RLS context for work order expense |

**Documents module (2 files):**
| File | Usage |
|------|-------|
| `internal/modules/documents/infrastructure/events/document_event_handlers.go` | Tenant context for document generation |
| `internal/modules/documents/infrastructure/events/rental_event_handlers.go` | Tenant context for rental document events |

**Property module (3 files):**
| File | Usage |
|------|-------|
| `internal/modules/property/application/handlers/property_status_event_handler.go` | RLS context for property status events |
| `internal/modules/property/application/handlers/unit_status_event_handler.go` | RLS context for unit status events |
| `internal/modules/property/infrastructure/events/property_event_handlers.go` | Property event publishing |

**Rental module (4 files):**
| File | Usage |
|------|-------|
| `internal/modules/rental/application/handlers/portal_invite_event_handler.go` | RLS context for portal invite |
| `internal/modules/rental/application/handlers/prospect_event_handlers.go` | RLS context for prospect events |
| `internal/modules/rental/application/handlers/renter_status_event_handler.go` | RLS context for renter status |
| `internal/modules/rental/infrastructure/events/event_publisher.go` | Rental event publishing |
| `internal/modules/rental/application/services/invoice_preview_service.go` | Tenant for invoice preview |

**Messaging module (3 files):**
| File | Usage |
|------|-------|
| `internal/modules/messaging/application/events/announcement_delivery_handler.go` | RLS context for announcement delivery |
| `internal/modules/messaging/application/events/message_notification_handler.go` | RLS context for message notifications |
| `internal/modules/messaging/application/events/realtime_message_handler.go` | RLS context for realtime messages |

**Sales module (4 files):**
| File | Usage |
|------|-------|
| `internal/modules/sales/infrastructure/events/engagement_closed_handler.go` | RLS context for sales engagement |
| `internal/modules/sales/infrastructure/events/engagement_handler.go` | RLS context for sales engagement |
| `internal/modules/sales/infrastructure/events/engagement_paused_handler.go` | RLS context for sales engagement |
| `internal/modules/sales/infrastructure/events/sale_completed_handler.go` | RLS context for sale completion |

**Tax module (2 files):**
| File | Usage |
|------|-------|
| `internal/modules/tax/infrastructure/events/engagement_closed_handler.go` | RLS context for tax engagement |
| `internal/modules/tax/infrastructure/events/expense_paid_tax_handler.go` | RLS context for tax expense |

**Health module (1 file):**
| File | Usage |
|------|-------|
| `internal/modules/health/infrastructure/events/health_event_publisher.go` | Tenant context for health events |

**Shared infrastructure (3 files):**
| File | Usage |
|------|-------|
| `internal/shared/infrastructure/events/nats_event_bus.go` | Event metadata tenant_id |
| `internal/shared/infrastructure/events/tracing.go` | Trace context tenant_id |
| `internal/shared/infrastructure/messaging/outbox/store.go` | Outbox tenant_id |

### Repository Files Using `FindByEmail(email, tenantID)` (21 files)

These query users by email scoped to a tenant. In Option B, they must JOIN through `tenant_memberships`.

| File | Usage |
|------|-------|
| `internal/modules/auth/application/interfaces/repositories.go` | Interface definition |
| `internal/modules/auth/application/services/authentication_service.go` | Login with explicit tenant |
| `internal/modules/auth/application/services/magic_link_service.go` | Magic link generation + validation |
| `internal/modules/auth/infrastructure/email/magic_link_email_service.go` | User language lookup for email |
| `internal/modules/auth/infrastructure/email/password_reset_email_service.go` | User language lookup for email |
| `internal/modules/auth/infrastructure/repositories/magic_link_repository.go` | Magic link tenant lookup |
| `internal/modules/auth/infrastructure/repositories/passkey_session_repository.go` | Passkey session tenant lookup |
| `internal/modules/auth/infrastructure/repositories/user_repository.go` | Auth user repo implementation |
| `internal/modules/owner/application/import_service.go` | Owner import user lookup |
| `internal/modules/owner/application/interfaces/repositories.go` | Owner repo interface |
| `internal/modules/owner/infrastructure/repositories/owner_repository_adapter.go` | Owner repo adapter |
| `internal/modules/user/application/services/team_invitation_service.go` | Invitation acceptance user lookup |
| `internal/modules/user/application/services/test_mocks.go` | Test mocks |
| `internal/modules/user/application/services/user_provisioning_service.go` | Provisioning user lookup |
| `internal/modules/user/application/services/user_service.go` | User service CRUD |
| `internal/modules/user/domain/repositories.go` | User repo interface |
| `internal/modules/user/infrastructure/email/team_invitation_email_service.go` | Invitation email language lookup |
| `internal/modules/user/infrastructure/repositories/user_repository.go` | User repo implementation |
| `internal/shared/presentation/routes/repository_adapters.go` | Route-level repo adapters |
| `internal/shared/repositories/user_repository.go` | Shared user repo interface |
| `cmd/api/bootstrap/modules/owner_invitation_adapter.go` | Bootstrap wiring |

### Domain Entity Files (10 files)

These define or reference `TenantID` on user-related domain objects.

| File | Usage |
|------|-------|
| `internal/shared/domain/entity.go` | `Entity` base struct defines `TenantID` field + `AggregateRoot.GetTenantID()` |
| `internal/modules/user/domain/user.go` | `User` embeds `Entity` (inherits TenantID); `NewUser()`, `NewUserWithRole()` set it |
| `internal/modules/user/domain/user_events.go` | User events carry TenantID |
| `internal/modules/user/domain/role_events.go` | Role events carry TenantID |
| `internal/modules/user/domain/team_invitation_events.go` | Invitation events carry TenantID |
| `internal/modules/user/domain/activation_code.go` | Activation code has TenantID |
| `internal/modules/user/domain/cross_tenant_access.go` | Cross-tenant grants reference tenant IDs |
| `internal/modules/user/domain/role.go` | Roles are tenant-scoped |
| `internal/modules/user/domain/repositories.go` | Repo interfaces use TenantID params |
| `internal/modules/user/domain/user_role_validator.go` | Validates role-tenant association |

### Test Files (34 files)

| File |
|------|
| `internal/grpc/test/auth_interceptor_test.go` |
| `internal/grpc/test/shared_mocks.go` |
| `internal/modules/auth/application/services/agency_admin_role_test.go` |
| `internal/modules/auth/application/services/auth_service_test.go` |
| `internal/modules/auth/application/services/authentication_service_test.go` |
| `internal/modules/auth/application/services/authorization_service_test.go` |
| `internal/modules/auth/application/services/mocks_test.go` |
| `internal/modules/auth/application/services/registration_service_test.go` |
| `internal/modules/auth/application/services/tenant_switching_service_test.go` |
| `internal/modules/auth/application/services/unified_authorization_test.go` |
| `internal/modules/documents/domain/events_test.go` |
| `internal/modules/documents/infrastructure/events/document_event_handlers_test.go` |
| `internal/modules/engagement/domain/events_test.go` |
| `internal/modules/financial/application/services/owner_account_service_test.go` |
| `internal/modules/financial/application/services/renter_account_settlement_test.go` |
| `internal/modules/financial/infrastructure/events/payment_received_event_handler_test.go` |
| `internal/modules/financial/infrastructure/events/work_order_completed_expense_handler_test.go` |
| `internal/modules/owner/application/services/owner_statement_service_test.go` |
| `internal/modules/owner/infrastructure/events/rental_event_handler_test.go` |
| `internal/modules/property/application/services/unit_service_test.go` |
| `internal/modules/rental/domain/events_test.go` |
| `internal/modules/rental/infrastructure/repositories/renter_repository_integration_test.go` |
| `internal/modules/rental/integration_tests/event_driven_workflow_test.go` |
| `internal/modules/reporting/application/services/report_service_test.go` |
| `internal/modules/user/application/services/system_admin_migration_service_test.go` |
| `internal/modules/user/application/services/team_invitation_service_test.go` |
| `internal/modules/user/application/services/tenant_context_service_test.go` |
| `internal/modules/user/application/services/user_provisioning_service_test.go` |
| `internal/modules/user/domain/user_test.go` |
| `internal/modules/user/infrastructure/repositories/team_invitation_repository_test.go` |
| `internal/modules/user/integration_tests/system_admin_migration_integration_test.go` |
| `internal/shared/domain/entity_test.go` |
| `internal/shared/infrastructure/events/memory_event_bus_test.go` |
| `internal/shared/integration_tests/tenant_user_provisioning_e2e_test.go` |

### Migration Files Referencing `users.tenant_id` (50+ files)

These existing migrations reference `users.tenant_id` in their Up scripts. They don't need modification (they're already applied), but new Down scripts in Option B must account for them.

| File | Purpose |
|------|---------|
| `20250828120002_user_management_tables.sql` | Original users table creation |
| `20250828120011_seed_comprehensive_data.sql` | Seed data with tenant_id |
| `20260201160000_enable_rls_tenant_isolation.sql` | RLS policy on users |
| `20260310000001_fix_users_email_unique_constraint_multitenant.sql` | `(email, tenant_id)` unique index |
| `20260318000003_rls_wave3_auth_tax_health.sql` | RLS wave covering auth tables |
| `20260327000001_backfill_owner_user_id_links.sql` | Owner-user linking by tenant |
| `20260330000002_add_user_tenants_by_email_function.sql` | `find_user_tenant_ids_by_email()` |
| `20260330000003_add_find_user_auth_context_function.sql` | `find_user_auth_context()` |
| *(46 more migration files — see grep output above)* | Various seed data, schema fixes, RLS policies |

### Summary Counts

| Category | File Count |
|----------|:---------:|
| Source files using `GetTenantID()` | 44 |
| Repository files using `FindByEmail(email, tenantID)` | 21 |
| Domain entity files | 10 |
| Test files | 34 |
| Shared domain (`entity.go`) | 1 |
| Migration files (reference only, not modified) | 50+ |
| **Total files requiring changes** | **~110** |
