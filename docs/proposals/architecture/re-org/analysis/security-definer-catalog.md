# MAAGI — `SECURITY DEFINER` Function Catalog

Purpose: a single, authoritative catalog of every PostgreSQL `SECURITY DEFINER` function in the
MAAGI database. `SECURITY DEFINER` functions execute with the **privileges of the function owner**
(not the caller), so they deliberately **bypass Row-Level Security (RLS)**. That makes them the
most security-sensitive SQL in the system and the reason this catalog exists: it is the basis for a
full, maintained inventory and periodic review.

Scope & method: entries are extracted from `internal/infrastructure/database/migrations/*.sql`
(25 migration files define or alter these functions). This complements the implementation-level
note at `docs/implementation/security/dynamic-credentials/security-definer-function-inventory.md`
and should be kept in sync with it.

> **Why `SECURITY DEFINER` at all?** Two legitimate needs: (1) **pre-authentication lookups** —
> login/registration/refresh run *before* a tenant RLS context exists, so they cannot be
> RLS-scoped; (2) **cross-tenant background workers** — schedulers/reconcilers must scan multiple
> tenants. A handful of **RLS helper functions** are also `SECURITY DEFINER` so policies get a
> consistent tenant/role reading regardless of caller.

---

## 1. Hardening convention (required for every entry)

A `SECURITY DEFINER` function **must pin `search_path`**. Without it, a caller who controls their
session `search_path` can shadow an unqualified name the function resolves and have it run with the
owner's elevated rights — a privilege-escalation vector. The project convention (see
`20260923161706_harden_audit_securitydefiner_search_path.sql`):

```sql
-- pg_temp LAST so a malicious temp object can never take precedence
ALTER FUNCTION <fn>(<args>) SET search_path = pg_catalog, pg_temp;   -- or: pg_catalog
```

**Status:** most functions pin `search_path`. The `audit_management` trio historically did **not**
and was hardened on 2026-09-23 (migrations `20260923161706` + `20260923182947`). Any new entry
without a pinned `search_path` is a defect (see §4 review checklist).

---

## 2. Catalog

24 named functions across 8 schemas. Columns: **Function** (schema-qualified), **Category**,
**Purpose**, **`search_path` pinned?**, **Defining migration**.

### 2.1 RLS helper functions (`app`, called *by* RLS policies)

| Function | Purpose | search_path | Migration |
|---|---|---|---|
| `app.current_tenant()` | Returns current tenant UUID from session GUC; used by 34+ RLS policies | ✅ `pg_catalog` | `20260312000001_create_app_helper_functions.sql` |
| `app.current_user_role()` | Returns current user role from session GUC | ✅ `pg_catalog` | `20260312000001_create_app_helper_functions.sql` |
| `app.find_permission_by_slug(...)` | Permission lookup by slug (authz cache) | ✅ | `20260512000001_add_find_permission_by_slug_function.sql` |
| `app.list_role_permissions(...)` | Flattened role→permission list (authz) | ✅ | `20260512000004_add_list_role_permissions_function.sql` |

### 2.2 Tenant-context functions (`audit_management`)

| Function | Purpose | search_path | Migration |
|---|---|---|---|
| `audit_management.set_tenant_context(uuid)` | Set audit tenant GUC for audit writes | ✅ `pg_catalog, pg_temp` (hardened) | def `20250912000002`; hardened `20260923161706`/`20260923182947` |
| `audit_management.clear_tenant_context()` | Clear audit tenant GUC | ✅ (hardened) | def `20250912000002`; hardened `20260923*` |
| `audit_management.validate_tenant_access(uuid)` | Validate tenant access for audit | ✅ (hardened) | def `20250912000002`; hardened `20260923*` |

### 2.3 Pre-authentication lookups (run before an RLS tenant context exists)

| Function | Purpose | search_path | Migration |
|---|---|---|---|
| `auth.lookup_session_by_refresh_token(...)` | Resolve a session from a refresh token (token refresh, pre-context) | ✅ | `20260428000004_session_lookup_bypass_rls.sql` |
| `user_management.find_user_auth_context(...)` | Load user + roles + permissions for login | ✅ | `20260330000003_add_find_user_auth_context_function.sql` |
| `user_management.find_user_memberships_by_email(...)` | Tenant memberships by email (login/tenant-switch) | ✅ | `20260428000003_membership_lookup_function.sql` |
| `user_management.find_user_tenant_ids_by_email(...)` | Tenant IDs for a user email (login discovery) | ✅ | `20260330000002_add_user_tenants_by_email_function.sql` |
| `user_management.lookup_activation_code(...)` | Resolve an activation code (account activation, pre-login) | ✅ | `20260404000003_add_activation_code_lookup_function.sql` |
| `user_management.lookup_invitation_tenant(...)` | Resolve tenant for a team invitation token | ✅ | `20260328000001_add_invitation_token_lookup_function.sql` |
| `user_management.lookup_role_with_permissions(...)` | Role + permissions lookup | ✅ | `20260430000002_role_lookup_function.sql` |
| `rental.lookup_invitation_tenant(...)` | Resolve tenant for a renter invitation token | ✅ | `20260328000001_add_invitation_token_lookup_function.sql` |
| `tenant.lookup_tenant_by_id(...)` | Minimal tenant record by id (tenant switch) | ✅ | `20260330000001_add_tenant_lookup_function.sql` |
| `tenant.lookup_tenant_name(...)` | Tenant display name (pre-context UI) | ✅ | `20260328000002_add_tenant_name_lookup_function.sql` |

### 2.4 Cross-tenant background workers (schedulers / reconcilers)

| Function | Purpose | search_path | Migration |
|---|---|---|---|
| `tenant.list_tenants_for_workflow_reconciler(...)` | Enumerate tenants for the Temporal workflow reconciler | ✅ | `20260614192416` + `20260614202042` (return-type change) |
| `messaging.list_active_tenant_schedules(...)` | Active message schedules across tenants | ✅ | `20260916185544_tenant_schedule_cross_tenant_lookup_functions.sql` |
| `messaging.list_due_tenant_schedules(...)` | Due message schedules across tenants | ✅ | `20260916185544` |
| `messaging.get_tenant_schedule_by_id(...)` | Fetch one tenant schedule cross-tenant | ✅ | `20260916185544` |
| `financial.list_due_recurring_expense_schedules(...)` | Due recurring-expense schedules across tenants | ✅ | `20260907185609_add_list_due_recurring_expense_schedules_function.sql` |
| `financial.list_stuck_pending_payments(...)` | Stuck pending payments sweep (ops) | ✅ | `20260924012715_add_list_stuck_pending_payments_function.sql` |
| `financial.lookup_payment_tenant_by_reference(...)` | Resolve tenant for an inbound payment webhook (pre-context) | ✅ | `20260924001024_add_payment_tenant_lookup_function.sql` |

---

## 3. Risk view

- **Breadth.** 24 RLS-bypassing functions is a meaningful escalation surface; each must be minimal,
  parameterized, and individually justified (this catalog is that justification record).
- **Webhook resolver.** `financial.lookup_payment_tenant_by_reference` resolves tenant for an
  *inbound* payment webhook before any auth context — pair it with the webhook-plane hardening in
  [`security.md`](./security.md) (provider signature verification, idempotency).
- **Pre-auth lookups** are the login attack surface's SQL floor: a bug here bypasses tenant
  isolation for unauthenticated callers. Keep parameter types strict (UUID/text) and return the
  minimal columns.
- **Cross-tenant workers** intentionally see all tenants; ensure their *callers* are internal
  schedulers only (not reachable from the HTTP surface).

---

## 4. Review checklist (run each release / each new function)

For every `SECURITY DEFINER` function, confirm:

1. **`SET search_path` is pinned** (`pg_catalog` or `pg_catalog, pg_temp`, `pg_temp` last).
2. **Justified** by pre-auth or cross-tenant need — not used where an RLS-scoped query would work.
3. **Minimal surface** — narrow parameters (typed), returns only needed columns, no dynamic SQL on
   caller input.
4. **Least-privilege grants** — `EXECUTE` granted only to the roles that need it (`maagi_app` /
   `app_user`), never `PUBLIC`.
5. **Cataloged here** with purpose + migration, and mirrored in the implementation inventory.

### Suggested automated guard
Add a migration-lint / integration test (in `internal/architecture` or a DB test) that queries
`pg_proc` for `prosecdef = true` and **fails if any such function has no `proconfig` entry setting
`search_path`**, and asserts the set of `SECURITY DEFINER` functions matches this catalog (so a new
one can't be added without updating the catalog).

```sql
-- functions that are SECURITY DEFINER but do NOT pin search_path (should return 0 rows)
SELECT n.nspname, p.proname
FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
WHERE p.prosecdef
  AND NOT EXISTS (SELECT 1 FROM unnest(coalesce(p.proconfig,'{}')) c WHERE c LIKE 'search_path=%');
```

---

## 5. Maintenance

- **Source of truth:** the migrations under `internal/infrastructure/database/migrations/`.
- **Update trigger:** any migration that `CREATE`s/`ALTER`s a `SECURITY DEFINER` function must
  update this catalog in the same PR.
- **Cross-references:** [`rls-catalog.md`](./rls-catalog.md) (the RLS these functions bypass),
  [`security.md`](./security.md) (§ risks S5), [`database-schema.md`](./database-schema.md) (§4 D6).
