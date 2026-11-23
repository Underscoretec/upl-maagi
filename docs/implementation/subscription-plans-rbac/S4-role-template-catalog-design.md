# S4 — DB-First Role-Template Catalog + Proposal-B Provisioning (design)

Implementation design for **S4** of the subscription-plans/RBAC effort: move the role→permission
**templates** off the per-plan `configs/roles/*.yaml` disk files into a DB catalog in the `config`
schema, repoint provisioning to read it, plan-gate custom-role creation (unblocking **S3b.4**), and
retire the YAML seed — superseding the interim `fix/rbac-quick-wins` grant layer.

Companion to the approved proposals
[subscription-plans-and-plan-scoped-roles.md](../../proposals/user/subscription-plans-and-plan-scoped-roles.md)
(Proposal B, chosen) and [db-first-role-templates.md](../../proposals/user/db-first-role-templates.md),
and the "who can do what" spec [feature-role-access-matrix.md](../../proposals/user/feature-role-access-matrix.md).
Sibling of [S3-entitlement-storage-design.md](./S3-entitlement-storage-design.md); tracked in
[IMPLEMENTATION-PLAN-AND-TRACKER.md](./IMPLEMENTATION-PLAN-AND-TRACKER.md).

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.2 | 2026-10-27 | Product answers (Q1/Q2). **Q1:** the `vendors` module gates the **agency feature**, not portal access — vendor management is available on every plan, so `vendors` is **enabled on starter** too (one-line `plan_modules` seed-fix); external **portal access is a separate axis** = whether the plan's template provisions the party's portal role (starter provisions `property_owner`+`tenant`, not `vendor`). F3 reframed (not a conflict), D6 added (two-axis model), S4.0 seed-fix task added. **Q2:** Professional/Starter owners/renters/leases grants come from the feature-role access matrix. |
| 0.1 | 2026-10-27 | Initial design. Grounded in a current-state audit (provisioning path, Casbin reality, `config` schema, `roles` table). Two empirical findings reshape the proposals: (1) same-slug roles carry **genuinely different permission sets per plan** → the catalog must stay keyed by `(template_type, plan_type)`, not globally deduped; (2) production Casbin **already seeds from the DB**, so no prod loader change is needed. Settles catalog schema, the role of Proposal-B module-derivation, the `is_custom` marker (S3b.4), and a behaviour-neutral seed→flip→gap-close ordering. |

---

## 1. Purpose & scope

**In scope (S4):**
- A role-template catalog in the `config` schema (platform-admin reference data).
- Repoint `RoleTemplateService` provisioning to read the catalog instead of disk YAML.
- A `roles.is_custom` marker so the `custom_roles` quota can count user-added roles — **unblocks S3b.4**.
- Plan-gate `CreateRole`: `custom_roles` quota + the Proposal-B derived module ceiling.
- Seed the catalog from today's templates (behaviour-neutral), then a separate migration to close the
  Professional/Starter owners/renters/leases gap.
- Fold in the durable parts of `fix/rbac-quick-wins`; drop its interim backfill + YAML grant layer.
- Retire `configs/roles/*.yaml` as a runtime dependency.

**Out of scope:** the `role_permissions` reshape (inline resource/action/effect — deferred post-ship,
per Proposal B §Comparison); a runtime admin UI/API over the catalog (future); the `user_management`→
`identity` schema rename (S5); re-deciding the matrix itself.

## 2. Current state (audited 2026-10-27)

### 2.1 Provisioning path
- `internal/modules/user/application/services/role_template_service.go` — `RoleTemplateService`.
  - `ProvisionRoles(ctx, tenantID, templateType, planType)` → `LoadTemplate(templateType, planType)`
    reads `configs/roles/{templateType}-{normalizedPlan}.yaml` via **`os.ReadFile`** (`normalizePlanType`
    maps `pro`→`professional`), then loops `template.Roles` → `createRoleFromDefinition` (per-role
    failures logged + skipped; errors only if zero roles created).
  - Unmarshal structs: `RoleTemplate{ Template{Name,PlanType,TemplateType,Description,Version},
    Roles []RoleDefinition, DefaultAssignments{TenantCreatorRole, DefaultInternalRole, …} }`;
    `RoleDefinition{ Name,Slug,Description,IsSystemRole,Category,UIProfile,OrganizationLevel,Department,
    Permissions []string, Metadata map[string]any }`. `metadata.features`/`metadata.restrictions`
    land in the free-form `Metadata` map (no typed fields; not consumed by provisioning).
  - `createRoleFromDefinition`: get-or-create the role by slug (`roleRepo.FindBySlug`); then for each
    permission slug resolve the id via `permissionRepo.FindBySlugBypassRLS` (SECURITY DEFINER, sees the
    global `tenant_id IS NULL` catalog) and insert via `roleRepo.AttachPermissionByID` (sqlc
    `AttachPermissionToRole(RoleID, PermissionID)`). **`role_permissions` is written by `permission_id`,
    resolved from the slug.** In-memory `role.permissions` is deliberately not set (Bug #461 RLS/UPSERT).
- **Callers** (both from `TenantCreatedEvent`): the async handler
  `role_provisioning_handler.go` (under `RunInBackgroundRLS`; `templateType` default `real-estate`,
  `planType` default `starter`), and a sync fallback in `user_provisioning_service.go`
  (`findOrProvisionOwnerRole`).

### 2.2 Casbin seed — already DB-backed (key simplification)
- **Production seeds Casbin from the DB, not YAML.** `cmd/api/bootstrap/modules/auth.go` → `StartShadow`
  → `RepoCatalogLoader` (`internal/shared/authz/repo_loader.go`) reads the live catalog via
  `app.list_role_permissions` (SECURITY DEFINER, flattened over `parent_role_id`).
- `authz.YAMLCatalogLoader` (`internal/shared/authz/yaml_loader.go`, globs `configs/roles/*.yaml`,
  unions permissions by slug) is used **only** by the parity test `casbin_phase0_parity_test.go`.
- **Consequence:** once provisioning writes `role_permissions` from the catalog, the production Casbin
  policy is automatically correct — **no prod Casbin loader change is required** (contra
  db-first-role-templates.md, which assumed the YAML loader was on the prod path). Only the parity
  test's oracle needs repointing.

### 2.3 `config` schema (S2, migration `20261026215846_config_schema_and_plans.sql`)
- `config.plans(code PK, tier, is_active, features jsonb, billing_ref, …)`; `config.plan_quotas(plan_code
  FK, quota_key, limit_value; PK(plan_code,quota_key))`; `config.plan_modules(plan_code FK, module_code,
  enabled; PK(plan_code,module_code))`. Global reference, **no RLS**, `GRANT SELECT` to `app_user`, writes
  reserved to `migration_role`/platform-admin.
- `custom_roles` quota already seeded: **starter 0 / professional 10 / enterprise NULL (unlimited)**.
- `config.plan_modules` seed — enabled set per plan: **enterprise** all 19; **professional** all except
  `insights`; **starter** all except `move`, `vendors`, `tax`, `insights`.
- **No `config.plan_default_roles` / role-template table exists** — the catalog is greenfield.
- Reads already follow a sqlc join pattern in `internal/shared/infrastructure/sqlc/entitlement/`
  (`ModuleEnabled`, `GetQuotaLimit` join `config.plan_modules`/`plan_quotas` → `tenant.organizations`
  on `plan_code`). The catalog should mirror this.

### 2.4 `roles` table (`user_management`)
- Columns: `id, tenant_id (nullable), name, slug, description, is_system_role, permissions(jsonb,
  legacy/unused), version, created_at, updated_at, created_by, updated_by, category('system'|'agency'|
  'external'|'service'), ui_profile, organization_level, parent_role_id, department, metadata`.
  `UNIQUE(tenant_id, slug)`.
- **No `is_custom` / `source` / `is_template` column.** `is_system_role` is a different axis (e.g.
  `property_agent` is a template role but `is_system_role=false`), so it cannot stand in for the
  template-vs-custom distinction the `custom_roles` quota needs.
- `role_permissions(id, role_id FK, permission_id FK→permissions(id), granted_at, granted_by, scope jsonb
  default '{}', denied bool default false)`; link by **`permission_id`**, `UNIQUE(role_id, permission_id)`.

### 2.5 `permissions.category` curated modules (S1, `20261026214930_…`)
`category` is set from the slug **resource prefix** (`split_part(slug,':',1)`) via a `resource→module`
map. Live module set (18): `properties, listings, leasing, leases, move, renters, owners, maintenance,
vendors, financial, tax, reporting, documents, messaging, tasks, identity, settings, platform`. `*:*`
is left unmapped. **`insights` is a plan-module toggle only — no permission maps to it.**

## 3. Findings that shape the design

**F1 — Per-plan permission tiering is real (not accidental duplication).** Comparing the three plan
YAMLs, every shared role slug has a **different** permission set per plan — and often different *slugs*,
not a subset:

| Role | starter | professional | enterprise |
|---|---|---|---|
| `property_agent` | granular `listings:read/write/publish`, `properties:write` | broad `listings:*`, `properties:write` | scoped `listings:*:own`, `properties:write:assigned` |
| `agency_admin` | 23 explicit perms | 19 `*`-wildcards | `*:*` |
| `tenant` | 6 perms | 10 perms | 8 scoped perms |

(`agency_owner`, `leasing_agent`, `maintenance_coordinator`, `property_owner`, `vendor`,
`finance_manager`, `agency_manager` likewise differ.) **Implication:** a globally-deduped "define once"
catalog (pure Proposal B) would have to *union* these, which **changes access** and fails a
behaviour-neutral flip. Module-intersection can't reproduce them either (starter's `listings:read` vs
enterprise's `listings:*:own` are different slugs). → **The catalog must preserve per-plan permission
sets** (keyed by `(template_type, plan_type)`), exactly as db-first-role-templates.md specified.

**F2 — Production Casbin already reads the DB** (§2.2) → no prod loader change; only the parity-test
oracle. Big de-risking vs the original proposal.

**F3 — The `vendors` module seed conflated feature-access with portal-access (resolved, Q1).**
`starter.maintenance_coordinator` grants `vendors:read/write/assign`, yet the starter seed **disabled**
the `vendors` module. Per product (Q1), the `vendors` module gates the **agency feature** (staff managing
vendor records at `/api/v1/vendors`, which is `financial:*`-guarded agency management — *not* a vendor
portal). That feature is available on every plan, so **`vendors` is enabled on starter** too; the odd
one out is fixed (owners/renters features are already enabled on starter). External **vendor-portal**
access stays off on starter via the separate portal axis (D6) — starter's template provisions no external
`vendor` role. So this is not a conflict once the seed is corrected; and it confirms module-derivation
governs *feature* access, never the provisioning set.

## 4. Design decisions

- **D1 — Catalog keyed by `(template_type, plan_type)`, in the `config` schema.** Faithful to today's
  per-plan templates (F1) ⇒ the flip is behaviour-neutral by construction. Placed in `config` (not
  `user_management`) per the tracker decision and consistent with the plan tables: global reference,
  no RLS, `GRANT SELECT` to `app_user`, writes to `migration_role`/platform-admin.
- **D2 — Proposal-B module-derivation is the custom-role *ceiling* + a CI invariant, NOT the
  provisioning authority.** Provisioning uses the explicit catalog rows (D1). The module model
  (`permissions.category ∈ plan's enabled modules`) governs: (a) what a *new custom role* may grant
  (the ceiling), and (b) a seed/CI invariant that flags template grants in disabled modules (F3).
- **D3 — No separate `config.plan_default_roles`.** A plan-keyed catalog already answers "which roles
  for this plan" (the roles under that `(template_type, plan_type)`), so the Proposal-A
  `plan_default_roles` table would be redundant. (The tracker's "reconciled with `config.plan_default_roles`"
  is satisfied by the plan-keyed catalog subsuming it.)
- **D4 — Add `user_management.roles.is_custom boolean NOT NULL DEFAULT false`** (template-provisioned =
  `false`; API-created = `true`). Minimal and exactly the axis the `custom_roles` quota needs. (`source
  text` was considered for extensibility but adds nothing S4 uses; revisit if a third origin appears.)
- **D5 — Casbin: no production loader change.** Repoint only the parity test's oracle from
  `YAMLCatalogLoader` to a catalog-backed loader (or keep YAML during the transition purely as the diff
  oracle, then delete with the files).
- **D6 — Two independent gating axes: feature vs portal (Q1).**
  - **Feature access** (agency staff using an area) = `config.plan_modules`. Gates routes
    (`RequireModule`) and the custom-role ceiling (D2). `owners`/`renters`/`vendors` are agency
    features → enabled on all plans (fixes the starter `vendors` seed, §S4.0).
  - **Portal access** (an external owner/renter/vendor logging into their portal) = whether the plan's
    **role template provisions that party's portal role** (`property_owner`/`tenant`/`vendor`).
    Template-level, already how it works — starter provisions `property_owner`+`tenant` but not `vendor`,
    so the vendor portal is off on starter independent of the feature module.
  The module ceiling therefore never blocks an agency entity-management permission just because that
  party's portal is a higher tier.

## 5. Catalog schema (new, `config` schema)

Mirrors db-first-role-templates.md's four tables, relocated to `config`, permission links **by slug**
(matching how `createRoleFromDefinition` resolves slug→id and the global slug catalog). Migration is
`migration_role`-runnable; no RLS (global reference).

```sql
-- One row per (template_type, plan_type) template.
config.role_template_catalog (
  id            uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  template_type text NOT NULL,            -- 'real-estate', …
  plan_type     text NOT NULL REFERENCES config.plans(code) ON DELETE RESTRICT,
  name          text NOT NULL,
  description   text,
  version       int  NOT NULL DEFAULT 1,
  is_active     boolean NOT NULL DEFAULT true,
  UNIQUE (template_type, plan_type)
);

-- The roles a template provisions (preserves per-plan definitions — F1/D1).
config.role_template_roles (
  id                 uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  catalog_id         uuid NOT NULL REFERENCES config.role_template_catalog(id) ON DELETE CASCADE,
  slug               text NOT NULL,
  name               text NOT NULL,
  description        text,
  category           text NOT NULL,       -- system|agency|external|service (roles.category)
  ui_profile         text NOT NULL,
  organization_level int,
  department         text,
  is_system_role     boolean NOT NULL DEFAULT false,
  metadata           jsonb   NOT NULL DEFAULT '{}'::jsonb,   -- free-form features/restrictions
  UNIQUE (catalog_id, slug)
);

-- Grants per template role, by permission slug (string, like today's provisioning).
config.role_template_role_permissions (
  role_template_role_id uuid NOT NULL REFERENCES config.role_template_roles(id) ON DELETE CASCADE,
  permission_slug       text NOT NULL,    -- references user_management.permissions.slug (incl. wildcards)
  denied                boolean NOT NULL DEFAULT false,  -- preserve the deny-override axis
  PRIMARY KEY (role_template_role_id, permission_slug)
);

-- Default-assignment keys (tenant_creator / default_internal / …) → role slug.
config.role_template_assignments (
  catalog_id     uuid NOT NULL REFERENCES config.role_template_catalog(id) ON DELETE CASCADE,
  assignment_key text NOT NULL,           -- tenant_creator_role, default_internal_role, …
  role_slug      text NOT NULL,
  PRIMARY KEY (catalog_id, assignment_key)
);
```
Grants: `GRANT SELECT ON config.role_template_* TO app_user;` writes implicit to `migration_role`/
platform-admin. `permission_slug` stays string-keyed (no hard FK to `permissions.id`) to match current
provisioning and avoid catalog ordering constraints; a CI check validates every `permission_slug`
exists in `permissions`.

## 6. Provisioning read-path change

- New read port + sqlc package (e.g. `internal/shared/infrastructure/sqlc/rolecatalog/`) with
  `LoadTemplate(templateType, planType)` returning the **existing** `*RoleTemplate` shape (catalog →
  roles → permissions → assignments). `createRoleFromDefinition` and the rest of `ProvisionRoles` are
  **unchanged** (still slug→id + `AttachPermissionByID`). Keep the application layer driver-free: a
  port in the module, a pgx/sqlc impl in infrastructure.
- `RoleTemplateService.LoadTemplate` switches from `os.ReadFile` to the catalog port.
- **Provisioning sets `roles.is_custom = false`** (D4).
- **Empty-catalog policy:** the catalog is authoritative. During the transition, if the catalog is
  empty, log **Error** and fall back to the YAML read once (loud, not silent — per "don't silently
  degrade on missing deps"); remove the fallback (and the files) after the seed is guaranteed on all
  envs (§8 step 5).

## 7. S3b.4 — plan-gate `CreateRole` (now unblocked by D4)

With `roles.is_custom`, the `custom_roles` quota is countable:
- `CountCustomRoles(tenantID)` = `COUNT(*) FROM roles WHERE tenant_id=$1 AND is_custom`.
- The role-create API path gates via the existing `EntitlementService.CheckQuota(tenant, 'custom_roles',
  currentCount)` → **409 `entitlement.quota_exceeded`** (starter cap 0 ⇒ enable/disable baseline roles
  but add none; professional 10; enterprise unlimited). Wire through the same driver-free `QuotaChecker`
  port + `EntitlementQuotaAdapter` used by S3b.3.
- **Derived module ceiling (Proposal B, D2):** reject a custom-role request whose requested permissions
  include any slug whose `permissions.category` is **not** an enabled `plan_modules.module_code` for the
  tenant's plan → **403** (disallowed-slugs query, proposal §"Validate a custom-role request"). Ceiling
  is derived from one join, not a maintained list.

## 8. Seed → flip → gap-close (ordering keeps the flip behaviour-neutral)

1. **Create** the `config.role_template_*` tables (migration; `migration_role`-runnable; no RLS).
2. **Add `roles.is_custom`** (migration). Backfill: `is_custom = true` for any tenant role whose slug is
   **not** a known template slug (across all template types); template slugs ⇒ `false`. (Conservative
   and correct for the quota: anything not provisioned by a template is a custom add.)
3. **Seed the catalog = today's YAML, verbatim** (one generated migration). This makes the flip provably
   neutral — the catalog reproduces exactly what disk provisioning does.
4. **Flip** `LoadTemplate` to the catalog (behind the loud empty-catalog fallback) + set `is_custom=false`
   on provisioning. **Burn-in:** provision a throwaway tenant per plan in dev; diff the resulting
   `role_permissions` against a YAML-provisioned baseline — **must be identical** (the safety net).
5. **Retire** `configs/roles/*.yaml` + the `os.ReadFile` path + the fallback once the catalog is
   authoritative on all envs; repoint the parity test oracle (D5).
6. **Gap-close (separate migration, reviewable on its own):** add the owners/renters/leases CRUD grants
   to the Professional/Starter template roles **per the matrix** — the single-migration, all-plans change
   that DB-first enables (closes the gap `fix/rbac-quick-wins` left in Enterprise-only). Optionally the
   same migration grants existing tenants by slug (derived from the same list).
7. **Reconcile** existing tenants once: dry-run diff live `role_permissions` vs the catalog per plan; fix
   drift so DB state matches the single source. Prefer self-healing re-provision over bespoke backfill.

## 9. Superseding `fix/rbac-quick-wins`

The RBAC work is 4 commits (`08e49afcc`, `290fc65a5`, `9bb9ba2c0`, `deb479400`) touching 6 files.

- **Fold in (durable):**
  - **7 new permission slugs** — `owners:{read,create,write,delete}`, `renters:{read,create,write,delete}`,
    `leases:{read,create,write}` (no `leases:delete` — termination is a lifecycle action). These are
    catalog INSERTs into `user_management.permissions` and belong in the permission catalog regardless.
  - **Route guards** — `owner_routes.go` guards the previously-unguarded `POST /owners`
    (`RequirePermission("owners","create")`, nil-middleware fallback preserved); `rental_routes.go`
    guards lease `POST`/`PATCH` and renter `POST/PUT/PATCH/DELETE`.
  - **compliance_officer dashboard fix** — `ui_profile: admin_dashboard → agency_dashboard` (tenant-level
    CO belongs on the agency dashboard). Lands in the **catalog seed** (template side); existing tenants
    via the step-7 reconcile.
- **Drop (interim):** the three migrations' per-tenant `role_permissions` **backfill** `INSERT…SELECT`
  blocks, and the hand-maintained **per-role grant lists** added to `real-estate-enterprise.yaml` — both
  replaced by the catalog + the §8.6 gap-close migration. (Keep the slug *definitions* and the guards.)

## 10. Verification & rollout

- **Unit:** catalog `LoadTemplate` returns the same `RoleTemplate` as the YAML loader for each
  `(type, plan)` (golden, during transition). `CreateRole` quota + ceiling: over-cap 409, out-of-module
  403, within-cap OK.
- **Integration:** per-plan provisioning yields **identical** `role_permissions` pre/post flip (§8.4
  burn-in) — the critical behaviour-neutral gate. New `integration_tests` coverage for the catalog read
  + `CreateRole` gate.
- **CI invariant (D2):** every `role_template_role_permissions.permission_slug` exists in `permissions`;
  and report (not fail, pending §9 product calls) template grants whose `category` is disabled for that
  plan — surfaces F3-type conflicts.
- **Arch guards:** extend the integration-coverage/`migration_role`-runnable guards to the new tables;
  application layer stays driver-free (port + infra impl, no pgx import).
- **Lanes:** `make test-unit` + targeted `make test-integration` green before any push (no push until
  both green; push only on explicit "push it"). Migrations applied via Goose; filenames use the actual
  local datetime.

## 11. Open questions (product)
- **Q1 — RESOLVED:** the `vendors` module gates the **agency feature**, not portal access → **enable
  `vendors` on starter** (§S4.0); vendor-portal access stays off on starter via the portal axis (D6:
  starter provisions no external `vendor` role). `move`/`tax`/`insights` remain genuine disabled
  *features* on starter (no portal duality). *(Other plan tiers still "placeholder — confirm with product.")*
- **Q2 — RESOLVED:** Professional/Starter owners/renters/leases grants come from
  [feature-role-access-matrix.md](../../proposals/user/feature-role-access-matrix.md) (§S4.7); Enterprise
  already has them via `fix/rbac-quick-wins`.
- **Q3 (open):** keep `role_template_role_permissions.denied` now (future deny-overrides) or add later?
  Current templates use no denies; column is cheap to keep for parity with `role_permissions` — kept.

## 12. Task breakdown (for the tracker)
- **S4.0** — `plan_modules` seed-fix: enable `vendors` for starter (Q1/D6). One-line, `migration_role`-
  runnable `UPDATE config.plan_modules SET enabled=true WHERE plan_code='starter' AND module_code='vendors'`;
  makes S3b.5's existing `/vendors` gate pass on starter. (Can ship ahead of the catalog work.)
- **S4.1** — catalog tables (`config.role_template_*`) migration + sqlc read package + driver-free port.
- **S4.2** — `roles.is_custom` migration + backfill.
- **S4.3** — generated seed migration (catalog = today's YAML, verbatim).
- **S4.4** — flip `LoadTemplate` to the catalog (loud empty fallback) + `is_custom=false` on provision;
  burn-in diff per plan.
- **S4.5** — `CreateRole` plan-gate (custom_roles quota + derived module ceiling) — closes **S3b.4**.
- **S4.6** — fold in `fix/rbac-quick-wins` durable parts (slugs + guards + CO fix); drop its interim layer.
- **S4.7** — gap-close migration (Professional/Starter owners/renters/leases per the matrix).
- **S4.8** — retire `configs/roles/*.yaml` + the disk read; repoint the parity-test oracle; reconcile
  existing tenants.
