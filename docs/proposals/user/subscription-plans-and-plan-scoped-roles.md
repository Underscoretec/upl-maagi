# Subscription Plans as First-Class — plan-scoped roles & enforced quotas

Reframes the [DB-first role-templates](./db-first-role-templates.md) direction around **plans as
first-class entities**. Presents **two alternative architectures** (A and B) that both satisfy the
requirements, with trade-offs and a recommendation. Pairs with the
[feature-role access matrix](./feature-role-access-matrix.md) (the matrix stays the "who can do
what" spec; this decides how plans own roles and enforce limits).

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.6 | 2026-10-26 | Answer review: **`uuidv7` not required** (MAAGI uses `uuid_generate_v4` 97×, uuidv7 0×). **Keep the current `role_permissions` model** — it already yields resource/action/scope (via `app.list_role_permissions`) + effect (`denied`); reshaping it would touch the SECURITY DEFINER loader, Casbin, provisioning, the permission cache+trigger, and RLS — deferred as optional post-ship polish. The **reference catalog is the existing `permissions` table** (no new table); only `category`→module curation is needed. Step 1 of the sequence updated to no-reshape. |
| 0.5 | 2026-10-26 | **i18n → frontend-owned** (drop `config.plan_translations`; plan copy via FE i18n keys by code). Add a **role_permissions model comparison** vs a reference shape (inline `resource`/`action`/`effect text`/`uuidv7`) + recommendation (adopt the cleaner shape, add a `scope` column, keep a slim `resources`→module catalog for Proposal B). Added a recommended implementation sequence. |
| 0.4 | 2026-10-26 | Add **"How roles ↔ permissions link today"** (roles/role_permissions/permissions; slug grammar `resource:action[:scope]`; the existing `denied` effect + `scope` jsonb; a `property_agent` example). Fix the **ERD rendering** (removed parens/`=` from mermaid labels/comments). Keep existing config-ladder names (`country_configs`, `tenant_settings`) per review. |
| 0.1 | 2026-10-26 | Initial. Requirements + current-state audit + two alternative proposals (A: DB-canonical plan catalog with plan-scoped role templates; B: capability-tiered plans where roles are gated by plan capabilities) + comparison and recommendation. |
| 0.3 | 2026-10-26 | Fold in review: plan tables move to a new **`config`** schema (with the L0→L3 ladder) — see the companion [schema-restructuring-and-audit.md](../architecture/schema-restructuring-and-audit.md) (`files`→`storage`, `auth`+`user_management`→`identity`, drop `_management`). **Proposal B chosen** and **minimized** — reuses `permissions.category` (curated into modules) + `config.plan_modules`, **no new capability tables** — with SQL query examples tying it to the permissions table. Renamed `plan_l0_roles`→`plan_default_roles` (dropped "L0" from table names). |
| 0.2 | 2026-10-26 | Expanded enforced allocations into a **flexible quota model** (`plan_quotas` key/value: users/properties/owners/renters/vendors/custom_roles/storage) + **per-plan module toggles** (`plan_modules`) + **plan i18n** (`plan_translations`). Added **ERD diagrams** (shared foundation, Proposal A, Proposal B) with concrete `subscription.*` schema names, an explicit **RLS** section (plan tables are global reference — no per-tenant RLS), and a billing-forward/self-signup note. Resolved all open questions into **Decisions** (3 plans starter/professional/enterprise; S3-usage hard-block storage; soft-block downgrade; starter edit-L0-but-add-none; platform-admin-only plan editing). |

---

## Requirements (from the brief)

1. **Plans are first-class** — `starter`, `professional`, `enterprise` are real entities, not a
   string on a blob.
2. **Tied to the tenant at creation** — a tenant is bound to exactly one plan from day one.
3. **Baseline roles per plan** — each plan defines a baseline set of roles available to tenants on it.
4. **Plan-gated custom roles** — tenants can add their own roles subject to the plan (e.g. starter
   fixed/limited; higher tiers allow more).
5. **Enforced allocations (flexible, not a fixed list)** — a plan caps a set of **countable
   entities** and these are actually enforced before the create/invite/upload succeeds. The cap set
   must be **data-driven**, not hard-coded columns, because it will grow:
   - users (seats), properties, **owners**, **renters**, **vendors**, custom roles — any entity we
     want to bound is just another quota key.
   - **storage** (bytes) — enforced against real S3 usage (hard block; checked *before* upload).
6. **Per-plan modules (feature areas, tied to engagements)** — whole modules can be **enabled or
   disabled per plan** (e.g. maintenance, move-in/out, owner-disbursements, tax, insights). A
   disabled module's routes/UI are gated off for tenants on that plan.
7. **i18n — frontend-owned** — plan **name + description** (and module labels) are translatable in the
   UI via FE i18n keys (e.g. `plan.starter.name`), **not** a backend translations table. The backend
   returns the plan **code**; the FE localizes. (Keeps i18n out of the backend; consistent with the
   "backend returns codes, FE localizes" convention. Only 3 fixed, admin-managed plans.)

> **Self-signup:** not offered today (tenants are created by platform-admin), but the design must
> **not preclude** it — a future self-serve/billing flow should be able to pick a plan and bind it
> at creation without schema changes. See §Decisions (who edits plans) and §Billing-forward note.

## Current state (audit)

| Concern | Today | Gap |
|---|---|---|
| Plan storage | `tenant.organizations.subscription` **JSONB** (`plan_id, plan_name, status, max_users, max_properties, auto_renew, start_date`) | Not first-class; no `plans` table; no FK; not queryable/joinable |
| Plan definition | Scattered: YAML `restrictions:`, domain `NewTenantWithOptions` switch, the JSONB | Three copies drift; **naming inconsistent** — domain enum `basic/professional/enterprise`, validators `starter/pro/enterprise` vs `starter/professional/enterprise` |
| Baseline roles | The per-plan `configs/roles/*.yaml` templates (read from disk) | Duplicated per plan; see [db-first-role-templates.md](./db-first-role-templates.md) |
| Custom roles | `POST/PUT /api/v1/roles` gated by category/permission only | **Not plan-gated**; no cap; no plan-scoped permission ceiling |
| Quotas | `max_users`/`max_properties` stored in the JSONB (fixed keys) | **Not enforced** at invite/property-create; **no storage/owner/renter/vendor caps**; not extensible without schema change |
| Modules | No concept of per-plan module enable/disable | Can't tier feature areas (maintenance, tax, insights…) by plan |
| i18n | Plan name/description are ad-hoc strings | No translatable plan copy for the UI |

So: plans are a blob, their definitions are triplicated and inconsistently named, roles are
duplicated per plan, quotas are decorative and fixed-shape, and there's no module-tiering or i18n.
Both proposals below fix all seven requirements.

## How roles ↔ permissions link today (the model both proposals build on)

Three tables, all in `user_management` (→ `identity` after the schema restructuring):

```
roles (per-tenant)            role_permissions (join)              permissions (global)
  id, tenant_id, slug,   <--  role_id    FK                   -->  id, slug, category,
  name, ui_profile,           permission_id FK                     description, scope
  category, ...               denied   bool   (effect)
                              scope    jsonb  (row-scoping)
                              granted_at, granted_by
```

- **Permission slug grammar: `resource:action[:scope]`** — e.g. `properties:read`,
  `financial:read:region`, `owners:create`. Of 204 permissions, **130 are 2-part** (`resource:action`)
  and **74 add a scope segment** (`:own`/`:assigned`/`:office`/`:region`/`:team`). Wildcards are literal
  slugs (`notifications:*`, `*:*`).
- **Effect is explicit:** `role_permissions.denied` (boolean) — default **allow**, `true` = a
  **deny-override**. Plus `role_permissions.scope` (jsonb) for finer row-scoping. So a role's effective
  entry is essentially **`resource:action[:scope]` + effect(allow|deny) + optional scope-json** — the
  "resource:action:effect" shape, already present.
- **Runtime authority:** Casbin reads `role_permissions` (see
  [feature-role-access-matrix.md](./feature-role-access-matrix.md)); the YAML/catalog only *seeds* it.

**Example — `property_agent`'s entries** (`slug` | effect):

| Permission (`resource:action[:scope]`) | Effect | Category (→ module) |
|---|---|---|
| `properties:read` | allow | property_management |
| `owners:read` | allow | property_management |
| `leases:read` / `leases:create` / `leases:write` | allow | rental_management |
| `renters:read` / `renters:create` / `renters:write` | allow | rental_management |
| `tasks:read` / `tasks:write` | allow | task_management |

(All allow today; no denies in use. The `category` column is what Proposal B curates into
`module_code` to derive the plan ceiling — see the query examples under Proposal B.)

### Comparison — a cleaner reference `role_permissions` shape

A reference model worth considering (inline resource/action/effect, no permissions-catalog FK):
```
identity.role_permissions
  id       uuid pk default uuidv7()
  role_id  uuid not null  FK -> identity.roles(id) ON DELETE CASCADE
  resource text not null
  action   text not null
  effect   text not null default 'allow'
  UNIQUE (role_id, resource, action)
```

| Aspect | Current | Reference | Verdict |
|---|---|---|---|
| Resource/action | one `permissions.slug` (`resource:action[:scope]`) via FK to a **global catalog** | **inline** `resource` + `action` columns, no catalog | Reference is simpler to write/query (no join, no catalog seed); current gives a catalog (enumerate/describe/validate + the `category`→module mapping B relies on) |
| Effect | `denied boolean` | `effect text default 'allow'` | **Reference wins** — `text` effect is cleaner + extensible (`deny`, future) vs a bool |
| Scope (`:own`/`:region`…) | slug 3rd segment + `scope jsonb` | **absent** | Current supports scoping the matrix uses; reference would need a `scope` column added |
| PK | uuid (v4) | **uuidv7** (time-ordered, index-friendly) | **Reference wins** |
| Idempotency | `(role_id, permission_id)` | `(role_id, resource, action)` | Equivalent; reference's is self-describing |
| Module gating (Proposal B) | `permissions.category` → module | no catalog → needs a `resource`→module map elsewhere | Current has a natural home; reference needs a small `resources`/`modules` table |

**Recommendation — KEEP the current model for now; the reference shape is optional polish, not a
prerequisite for plans/B.** After checking the blast radius, the reshape isn't worth it yet:

- **The current model already provides everything B needs.** `app.list_role_permissions` (the
  security-definer loader Casbin reads) **already decomposes the slug into `resource`, `action`,
  `scope`**, and `role_permissions.denied` is the effect. So "resource:action:effect(:scope)" is
  already the effective runtime shape — just sourced from `permissions.slug` + `denied` rather than
  inline columns. B only needs **permission → module**, which is **`permissions.category`** (curated).
- **`uuidv7` is NOT required** — MAAGI uses `uuid_generate_v4()` on **97** columns and `uuidv7` on
  **zero**. Don't introduce a new ID scheme mid-codebase for one table; keep `uuid_generate_v4()`.
- **Side effects of reshaping `role_permissions`** (why we're deferring it) — it would touch:
  `app.list_role_permissions` (the SECURITY DEFINER loader), `authz/repo_loader.go` + `policy.go` +
  `shadow.go` (Casbin), `shared/repositories/role_repository.go` (CRUD), the YAML/catalog provisioning
  (`createRoleFromDefinition` inserts by `permission_id`), the **`permission_cache` + its invalidation
  trigger**, and the **RLS policies** on the role/permission join tables. That's a broad, well-tested
  surface; changing it buys cleanliness, not capability.
- **The "lightweight reference catalog" is the existing `permissions` table** (→ `identity.permissions`
  after the merge) — **no new table**. Shape: `permissions(slug, category, description, …)`. Why it's
  needed: B derives the plan ceiling from **permission.category → module** (the query examples above),
  and the custom-role editor enumerates valid permissions from it. The only change is **curating the
  39 messy `category` values into ~12–15 clean `module_code`s** (a data migration, pure win).
- **If/when we do want the cleaner shape later** (inline `resource`/`action`, `effect text`, optional
  `scope` column — keeping `uuid_generate_v4()`), do it as a **separate, parity-tested** migration
  behind the authz reconciliation tests — *after* plans/B ship. Not on the critical path.

## Shared foundation (common to A and B)

Both proposals share the same plan/entitlement/module primitives; they differ **only in how
roles relate to plans** (§Proposal A vs §Proposal B). (Plan i18n is FE-owned — no backend table.)

All plan tables live in a new **`config`** schema — alongside the L0→L3 config ladder it governs
(`platform_config`/`country_configs`/`tenant_settings`/`entity_config`) — introduced by
[schema-restructuring-and-audit.md](../architecture/schema-restructuring-and-audit.md). Plan tables
are global reference data (see §RLS).

- **`config.plans`** — the first-class plan. `code` PK (`starter`/`professional`/`enterprise`),
  `tier` (ordinal, for upgrade/downgrade comparisons), `is_active`, `features`/`pricing` summary,
  optional `billing_ref`. **No name/description columns** — the UI localizes from the `code` via FE
  i18n keys (no backend translations table; see requirement 7).
- **`config.plan_quotas`** — the **flexible** cap model: `(plan_code, quota_key, limit_value)` rows.
  `quota_key` ∈ {`users`, `properties`, `owners`, `renters`, `vendors`, `custom_roles`,
  `storage_bytes`, …}. Adding a new cap is **data**, not a migration of columns. `NULL`/absent =
  unlimited.
- **`config.plan_modules`** — per-plan **module/capability** toggles: `(plan_code, module_code,
  enabled)`. `module_code` ∈ {`maintenance`, `move`, `owner_disbursements`, `tax`, `insights`,
  `financial`, `leasing`, …}. This is the **single feature/capability switch** — it both hides a
  disabled module's routes/nav **and** (in Proposal B) gates which permissions a tenant's roles may
  use. `plan_quotas` is the orthogonal numeric cap.
- **Tenant → plan binding**: `tenant.organizations.plan_code` (FK → `config.plans.code`), set at
  creation. The legacy JSONB `subscription` column is **demoted to live billing state only**
  (`status`, `start_date`, `auto_renew`, provider refs) — never quota values.
- **`EntitlementService`** (one service, both proposals) — the single gate consulted at every bounded
  mutation. Two question shapes:
  - `CheckQuota(tenantID, quota_key)` — compares the live count (from the owning repo) against
    `plan_quotas`; called at **invite/activate user, create property, create owner/renter/vendor,
    create custom role**. Soft-block on downgrade overflow (see §Decisions).
  - `CheckStorage(tenantID, incomingBytes)` — compares **real S3 usage** (storage-service) +
    `incomingBytes` against the `storage_bytes` quota; **hard block before upload** if it would exceed.
  - `ModuleEnabled(tenantID, module_code)` — middleware/UI gate from `plan_modules`.
- **Role-template catalog** from [db-first-role-templates.md](./db-first-role-templates.md) — the DB
  tables that replace the YAML seed. Both proposals use it; they differ in whether it is keyed **by
  plan** (A) or **by capability** (B).

### ERD — shared foundation

```mermaid
erDiagram
    plans ||--o{ plan_quotas : caps
    plans ||--o{ plan_modules : toggles
    plans ||--o{ organizations : binds

    plans {
        text code PK
        int tier
        bool is_active
        text billing_ref
    }
    plan_quotas {
        text plan_code FK
        text quota_key
        bigint limit_value
    }
    plan_modules {
        text plan_code FK
        text module_code
        bool enabled
    }
    organizations {
        uuid id PK
        text plan_code FK
        jsonb subscription "billing state only"
    }
```

### RLS

- **`config.plans` + `plan_*` are global reference data** (platform-admin-managed, identical for
  every tenant) → **no per-tenant RLS**. `SELECT` to `app_user` (tenants read their plan's rows by
  `plan_code`); `INSERT/UPDATE/DELETE` to `migration_role` + platform-admin. No `tenant_id`, so the
  `app.current_tenant()` + FORCE convention does not apply. (Within `config`, only `tenant_settings` is
  tenant-scoped + RLS — see the schema doc.)
- **`tenant.organizations`** keeps its existing RLS; `plan_code` is just a new column on it.
- **Materialized tenant roles** (`identity.roles` / `role_permissions`) keep their existing
  tenant-scoped RLS — unchanged by either proposal. *(`identity` = the merged `user_management`+`auth`
  schema from the restructuring doc; `user_management` today.)*
- The **role-template catalog** tables (DB-first) are likewise **global reference** → no per-tenant
  RLS, same grant pattern.
- **`permissions`** (in `identity`/`user_management`) is already global; Proposal B adds no new RLS —
  it reads the existing `permissions.category`.

---

## Proposal A — DB-canonical Plan Catalog (plan-scoped role templates)

**Idea:** the plan directly owns its baseline role set. Extend the role-template catalog so each
template is mapped to a plan; provisioning seeds the tenant's baseline roles from its plan; custom
roles are capped by the plan and may only grant permissions the plan permits.

### Schema (adds to the shared foundation)
In the `config` schema (global reference → no per-tenant RLS).
```
config.plan_default_roles          -- the baseline roles a plan provisions
  plan_code FK, role_template_id FK (-> role_templates.role_templates.id)
  UNIQUE (plan_code, role_template_id)

config.plan_permission_ceiling     -- the max permission set a plan's roles (incl. custom) may use
  plan_code FK, permission_slug
  -- e.g. starter cannot grant financial:* ; enterprise = all
```
The DB-first catalog holds the role definitions; `plan_default_roles` selects which ones each plan
provisions.

### ERD — Proposal A (plan-scoped)

```mermaid
erDiagram
    plans ||--o{ plan_default_roles : "provisions"
    plans ||--o{ plan_permission_ceiling : "limits"
    role_templates ||--o{ plan_default_roles : "referenced by"
    role_templates ||--o{ rt_role_permissions : "grants"

    plan_default_roles {
        text plan_code FK
        uuid role_template_id FK
    }
    plan_permission_ceiling {
        text plan_code FK
        text permission_slug
    }
    role_templates {
        uuid id PK
        text slug
        text name
        text ui_profile
    }
    rt_role_permissions {
        uuid role_template_id FK
        text permission_slug
    }
```

### Behaviour
- **At creation:** bind `plan_code`; provisioning reads `plan_default_roles(plan_code)` → materialises
  those roles into the tenant's `roles`/`role_permissions` (the existing `ProvisionRoles` path, now
  catalog-backed and plan-filtered).
- **Custom roles:** `CreateRole` checks (1) the `custom_roles` quota in `plan_quotas`, (2) every
  requested permission ∈ `plan_permission_ceiling(plan_code)`. Starter = 0 → enable/disable baseline
  roles but add none; professional = small cap; enterprise = unlimited.
- **Quotas + modules:** `EntitlementService` reads `plan_quotas` / `plan_modules`.
- **Upgrade/downgrade:** change `plan_code`; reconcile adds newly-available baseline roles and flags
  now-excess custom roles / over-quota usage — **soft-block new adds; never auto-delete data**.

### Pros / cons
- ➕ Conceptually simplest; "a plan has these roles" is a direct join.
- ➖ Roles shared across plans are still **listed** per plan (defined once in `role_templates`, but
  `plan_default_roles` repeats the mapping) — less duplication than today, not zero.
- ➖ The permission ceiling is a **second list** to maintain alongside the role templates.

---

## Proposal B — Capability-Tiered Plans (minimal footprint) — **preferred**

**Idea:** decouple roles from plans via **modules/capabilities**, reusing what already exists. Roles
are defined **once, globally** (not per plan). A plan unlocks a set of **modules**; a role is
*available* to a tenant only if every permission it needs belongs to a module the plan unlocks.
Custom roles may only use permissions in unlocked modules. This dissolves per-plan role duplication
**and** adds almost no new tables.

### The key reuse — no new capability tables
`identity.permissions` (today `user_management.permissions`) **already has a `category` column**
(e.g. `financial`, `properties`, `maintenance`). We **curate `category` into a clean module set**
(the same `module_code` values used by `config.plan_modules`) and treat **module = capability**. Then:
- a permission's module is `permissions.category` — **no `permission_capabilities` table**;
- a role's required modules are the distinct categories of its permissions — **derived, no
  `role_capabilities` table**;
- a plan's unlocked modules are `config.plan_modules` (already in the shared foundation) — **no
  separate `capabilities`/`plan_capabilities` tables**.

So Proposal B adds **zero** new tables beyond the shared foundation; it adds a **data migration** to
clean up the 39 messy `permissions.category` values into ~12–15 curated modules.

### ERD — Proposal B (reuses `plan_modules` + `permissions.category`)

```mermaid
erDiagram
    plans ||--o{ plan_modules : unlocks
    plans ||--o{ plan_quotas : caps
    permissions ||--o{ role_template_permissions : grants
    role_templates ||--o{ role_template_permissions : composed_of

    plan_modules {
        text plan_code FK
        text module_code
        bool enabled
    }
    permissions {
        text slug PK
        text category "curated module key"
    }
    role_templates {
        uuid id PK
        text slug
        text name
    }
    role_template_permissions {
        uuid role_template_id FK
        text permission_slug FK
    }
```
Join key: `plan_modules.module_code = permissions.category`. A role is **offered** to a tenant iff
every one of its permissions' `category` is in the plan's enabled `module_code` set.

### Tie-in to `permissions` — query examples

Permission ceiling for a tenant's plan (what any role — baseline or custom — may use):
```sql
SELECT p.slug
FROM identity.permissions p
JOIN config.plan_modules pm ON pm.module_code = p.category AND pm.enabled
WHERE pm.plan_code = (SELECT plan_code FROM tenant.organizations WHERE id = $1);
```

Role templates offered to a plan (all required modules unlocked):
```sql
SELECT rt.slug
FROM role_templates.role_templates rt
WHERE NOT EXISTS (
  SELECT 1
  FROM role_templates.role_template_permissions rp
  JOIN identity.permissions p ON p.slug = rp.permission_slug
  WHERE rp.role_template_id = rt.id
    AND p.category NOT IN (
      SELECT module_code FROM config.plan_modules WHERE plan_code = $1 AND enabled
    )
);
```

Validate a custom-role request against the plan ceiling (returns disallowed slugs → 403 if any):
```sql
SELECT req.slug AS disallowed
FROM unnest($2::text[]) AS req(slug)
JOIN identity.permissions p ON p.slug = req.slug
WHERE p.category NOT IN (
  SELECT module_code FROM config.plan_modules WHERE plan_code = $1 AND enabled
);
```

### Behaviour
- **At creation:** bind `plan_code`; provisioning materialises every global role whose permissions'
  modules the plan unlocks → the tenant's baseline roles. (Enterprise unlocks all → gets all; starter
  unlocks few → gets the baseline subset.)
- **Custom roles:** gated by the `custom_roles` module + the `custom_roles` quota in `plan_quotas`
  (**starter: module off → enable/disable its baseline set but add none**, per Decisions); a custom
  role may only include permissions whose `category` is an unlocked module — the ceiling is **derived**
  (third query above), not a maintained list.
- **Quotas + modules:** same `EntitlementService` (`plan_quotas` / `plan_modules`).
- **Upgrade:** unlocking a module instantly makes its roles/permissions available — no per-plan role
  copies to touch. **Downgrade:** roles needing a now-locked module are disabled (data kept);
  over-quota usage soft-blocks new adds.

### Pros / cons
- ➕ **Kills per-plan role duplication** — roles defined once; availability derived.
- ➕ **Minimal footprint** — reuses `permissions.category` + `config.plan_modules`; **no new
  capability/role-capability/permission-capability tables** (your "avoid new tables" ask).
- ➕ Custom-role ceiling is **derived** from one join — not a second list to maintain (A's downside).
- ➕ Module = the single feature switch (hides routes/nav **and** gates permissions).
- ➖ Requires a **one-time cleanup** of `permissions.category` into a curated module set (in-scope per
  "clean up inconsistencies"; a pure-win data migration regardless of A/B).
- ➖ Indirection: "why can't starter see role X?" traces category→module (the queries above are the
  tooling).

---

## Comparison

| Dimension | A — Plan-scoped templates | B — Module/capability-tiered (minimized) |
|---|---|---|
| Role duplication across plans | Reduced (mapping repeats) | **Eliminated** (roles global) |
| New tables beyond shared foundation | `plan_default_roles` + `plan_permission_ceiling` | **None** (reuses `permissions.category` + `plan_modules`) |
| Custom-role permission ceiling | Separate per-plan list | **Derived** from one join |
| Initial build cost | Lower | Low (one `category` cleanup migration) |
| Pricing/upsell modelling | Adequate | **Strong** (module/feature matrix) |
| "Why is X unavailable?" explainability | Direct | Query-derived (tooling = the queries) |
| Fit with DB-first catalog | Direct extension | Direct extension (no extra layer) |
| Quota enforcement | Same `EntitlementService` | Same `EntitlementService` |

## Recommendation — **Proposal B (minimized)**, per product preference

B is the chosen direction. In its minimized form it **eliminates per-plan role duplication** (the
problem that started this thread) **and** adds **no new tables** beyond the shared foundation — it
reuses `identity.permissions.category` (curated into modules) and `config.plan_modules`. Its one cost
is a one-time `category` cleanup migration, which is a pure win we want regardless (and fits the
"clean up inconsistencies now, pre-prod" directive). A stays documented as the simpler fallback if the
derived model proves awkward.

Do these **shared** pieces first (pure wins, independent of the A/B choice):
1. `config.plans` + `plan_quotas` + `plan_modules` (in the new `config` schema; plan name/description
   are FE i18n keys, no backend translations table —
   see [schema-restructuring-and-audit.md](../architecture/schema-restructuring-and-audit.md));
   **normalize the plan codes** (kill `basic`/`pro`), migrate `tenant.organizations` to a `plan_code`
   FK (demote JSONB to billing state only).
2. The `EntitlementService` + wire it into user-invite, property/owner/renter/vendor-create, and
   file-upload — quotas actually enforced (incl. the **storage** check against S3 usage) — plus a
   `ModuleEnabled` middleware/UI gate from `plan_modules`.
3. **Curate `permissions.category` into a clean module set** (the B enabler; also fixes the messy 39
   categories), then plan-gate `CreateRole` via the `custom_roles` quota + the derived ceiling.

## Decisions (resolved with product)
- **Plan codes:** canonical set is **`starter` / `professional` / `enterprise`** (3 plans today);
  retire `basic`/`pro`. Normalize the domain enum + both validators to these.
- **Storage quota:** measured from the **S3 storage-service usage** (not a side counter). **Hard
  block**: before an upload, `CheckStorage` verifies `currentUsage + incomingBytes ≤ storage_bytes`
  and rejects if it would exceed.
- **Downgrade policy:** **soft-block new adds** when over the new plan's quotas (users/properties/
  custom-roles/etc.); never force-reduce or delete existing data.
- **Custom-role ceiling (starter):** starter may **enable/disable its baseline roles but add none**
  (`custom_roles` quota = 0; baseline roles remain toggleable); professional = small cap; enterprise =
  unlimited.
- **Who edits plans:** **platform-admin only** (migrations / admin UI). Plans are global reference
  data; no self-serve editing.
- **Schema placement:** plans + the L0→L3 config ladder live in a new **`config`** schema; the broader
  schema cleanup (`files`→`storage`, `auth`+`user_management`→`identity`, drop `_management` suffixes,
  move `tax.country_configs`→`config.country_configs`) is specified in
  [schema-restructuring-and-audit.md](../architecture/schema-restructuring-and-audit.md) and run as a
  **separate workstream** so it doesn't block the plans feature.
- **Chosen architecture:** **Proposal B (minimized)** — module/capability tiering reusing
  `permissions.category` + `config.plan_modules`.

### Billing-forward note (self-signup later)
Self-signup is **not** offered now, but nothing here blocks it: a future billing/self-serve flow sets
`tenant.organizations.plan_code` at creation exactly as platform-admin does, and the JSONB
`subscription` already holds the billing lifecycle (`status`, `start_date`, `auto_renew`,
provider refs). If billing later owns plan *definitions* (pricing/quotas), `plan_quotas`/`plan_modules`
become a **cache synced from billing webhooks** — the `EntitlementService` read-path is unchanged.

## Recommended implementation sequence

Ordered by dependency + risk; each step its own PR, lanes green before the next. Take a **DB
dump/snapshot before any migration** (and rely on prod blue/green).

1. **Permission-model foundation** (enables B; **no `role_permissions` reshape** — keep the current
   model). In the current `user_management` schema (the `identity` rename is a later, independent move):
   a. **Curate `permissions.category`** → a clean **module set** (`module_code`s shared with
      `config.plan_modules`). This is the only change — a data migration over the existing catalog.
   b. Keep `role_permissions`, `app.list_role_permissions`, and the Casbin loader **as-is**.
   c. Verify authz parity (no access changes) with the existing authz reconciliation tests.
   *(The optional cleaner `role_permissions` shape — inline resource/action/effect — is deferred to a
   separate parity-tested migration after plans/B; keeps `uuid_generate_v4()`, not uuidv7.)*
2. **`config` schema + plans core** (pull the `config` schema forward from the restructuring doc):
   `config.plans` + `plan_quotas` + `plan_modules`; `tenant.organizations.plan_code` FK; **normalize
   plan codes** (retire `basic`/`pro`, fix the validators/enum); demote JSONB `subscription` to billing
   state. Seed the 3 plans + their quotas/modules.
3. **`EntitlementService`** + wiring: `CheckQuota` at invite/property/owner/renter/vendor/custom-role
   create; `CheckStorage` (hard block vs S3 usage) at upload; `ModuleEnabled` middleware/UI gate.
   Plan-gate `CreateRole` (quota + derived module ceiling).
4. **DB-first role templates** (catalog) with Proposal B availability (module-derived); provisioning
   reads the catalog + `plan_modules`; retire the per-plan YAML seed. Replaces the interim
   `fix/rbac-quick-wins` grant approach.
5. **Schema restructuring** (separate, parallel workstream, incremental per
   [schema-restructuring-and-audit.md](../architecture/schema-restructuring-and-audit.md)) —
   `files`→`storage` first … `identity` merge last. Does not block 1–4; the `identity` rename simply
   repoints the step-1 tables when it lands.

> Steps 1–4 are the plans/RBAC feature; step 5 is the cleanup workstream. Start with **step 1** — it's
> the foundation everything else builds on and the biggest permission change, so it's lowest-risk to do
> first while the surface is small.
