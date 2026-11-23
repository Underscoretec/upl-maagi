# DB-First Role Templates (retire the per-plan YAML seed)

Design for moving the role→permission **templates** from the per-subscription-plan YAML files
(`configs/roles/*.yaml`) into a DB-managed catalog, so there is a single source of truth for what
roles a tenant gets and what each role can do. Elaborates the backlog item *"RBAC: move role
templates DB-first (retire the YAML seed)"* and is the vehicle through which the
[feature-role access matrix](./feature-role-access-matrix.md) becomes enforceable without drift.

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-10-26 | Initial design. Captures the subscription-plan insight (the `configs/roles/*.yaml` files are per-plan templates, not roles), the 4-way drift problem, the DB catalog schema, the provisioning + authz read-path changes, and the YAML-retirement/backfill plan. |

---

## The insight: these YAML files are *subscription plans*, not roles

`configs/roles/` holds **three per-plan role templates**, one per subscription tier:

| File | `plan_type` | Target | Roles defined |
|---|---|---|---|
| `real-estate-starter.yaml` | starter | small | agency_owner, agency_admin, property_agent, leasing_agent, maintenance_coordinator, property_owner, tenant |
| `real-estate-professional.yaml` | professional | 6–25 users | + agency_manager, finance_manager, vendor |
| `real-estate-enterprise.yaml` | enterprise | 26–100+ | + office_manager, team_leader, senior_property_agent, legal_manager, collections_agent, accountant, compliance_officer, agency_staff |

So the **same role is duplicated across plans** with plan-specific permission sets (e.g.
`agency_manager` and `property_agent` exist in both professional and enterprise, defined twice).
`RoleTemplateService.ProvisionRoles(tenantID, templateType, planType)` picks the file by
`{templateType}-{planType}.yaml`, reads it **from disk at runtime**, and materialises the tenant's
roles + `role_permissions`.

## The problem: 4-way drift

A single "who can do what" change (e.g. the owners/renters/leases CRUD work from the matrix) must
be made consistently in **four** places, or access silently diverges:

1. **The plan YAMLs** — up to 3 files, once per role that appears in each (new tenants).
2. **A grant migration** — to update existing tenants (keyed by role slug across all plans).
3. **The live `role_permissions`** — the runtime authority Casbin actually reads.
4. **A second consumer** — `authz.YAMLCatalogLoader` globs the same `configs/roles/*.yaml` to seed
   Casbin policy, so it re-reads the files independently.

Consequences seen in practice:
- The owners/renters/leases episode: the migration fixed existing tenants, but the grants had to be
  hand-added to the Enterprise YAML; Professional/Starter new-tenant provisioning would have
  drifted until each file was patched too.
- No **admin-facing** way to view or edit the plan templates (the role create/edit APIs
  `POST`/`PUT /api/v1/roles` edit a *tenant's* roles, not the templates).
- Prod must ship the YAML files on disk (they're read at runtime, not embedded), so the template
  set is coupled to deploy artifacts.

## Goals / non-goals

**Goals**
- One source of truth for the plan→role→permission templates, in the DB.
- Migrations as the only change path (admin API optional, later).
- Provisioning (`ProvisionRoles`) and the Casbin policy seed read the catalog, not disk YAML.
- Retire `configs/roles/*.yaml` as a runtime dependency.
- No change to the runtime authority: Casbin keeps reading `role_permissions`; this is about how
  that table (and new tenants) get *seeded*.

**Non-goals**
- Re-deciding the matrix (that's [feature-role-access-matrix.md](./feature-role-access-matrix.md)).
- Per-tenant customisation of roles (already supported post-provisioning via the roles API) — the
  catalog governs the *defaults*.
- Scoped-permission redesign (`:assigned`/`:office`/`:region`) — tracked with the matrix.

## Design

### Catalog schema (new, in `user_management`, global / NULL-tenant)
A normalized catalog keyed by `(template_type, plan_type)`:

```
role_template_catalog
  id, template_type, plan_type, name, description, version, is_active
  UNIQUE (template_type, plan_type)

role_template_roles
  id, catalog_id FK, slug, name, description, category, ui_profile,
  organization_level, department, is_system_role, metadata JSONB
  UNIQUE (catalog_id, slug)

role_template_role_permissions
  role_template_role_id FK, permission_slug         -- references the permission catalog by slug
  UNIQUE (role_template_role_id, permission_slug)

role_template_default_assignments
  catalog_id FK, assignment_key, role_slug          -- tenant_creator / default_internal / default_manager / ...
  UNIQUE (catalog_id, assignment_key)
```

`permission_slug` stays string-keyed (matching the existing global `user_management.permissions`
catalog and the wildcard slugs like `notifications:*`). Keeping it as a slug — rather than a hard FK
to `permissions.id` — mirrors how `role_permissions` is populated by slug today and avoids ordering
constraints between the permission catalog and the template catalog.

> **Alternative considered — one JSONB document per `(template_type, plan_type)`.** Simpler to seed
> (dump the YAML as-is) but loses queryability ("which templates grant `owners:delete`?") and makes
> partial updates a read-modify-write. The normalized form above is preferred; a JSONB `metadata`
> column on the role row covers the free-form `features`/`restrictions` the YAML carries.

### Provisioning read-path change
`RoleTemplateService.LoadTemplate(templateType, planType)` stops doing `os.ReadFile(configs/roles/
{..}.yaml)` and instead reads the catalog:
`SELECT ... FROM role_template_catalog JOIN role_template_roles ... WHERE template_type=$1 AND plan_type=$2 AND is_active`.
The returned shape is the existing `RoleTemplate`/`RoleDefinition` struct, so
`createRoleFromDefinition` and the rest of `ProvisionRoles` are unchanged. A **bootstrap fallback**
reads the YAML only if the catalog is empty (first boot before the seed migration runs), logged
loudly, and removed once the seed is guaranteed.

### Casbin policy seed change
`authz.YAMLCatalogLoader` (globs `configs/roles/*.yaml`) is replaced by a catalog-backed loader that
reads `role_template_role_permissions` across all active catalogs, producing the same `RolePolicy`
set. Same interface, DB source.

### Change path
A **matrix change becomes one migration** that upserts the affected `role_template_role_permissions`
rows **and** (optionally, same migration) grants to existing tenants' `role_permissions` by slug —
both derived from the same list. Removes the "edit 3 YAMLs + a migration" dance. A future admin API
over the catalog is possible but out of scope here.

## Migration & rollout
1. **Create** the catalog tables (migration; `migration_role`-runnable; RLS not needed — global
   reference data, but follow the project's forced-RLS convention if the table is tenant-scoped,
   which it is not).
2. **Seed** the catalog from the current three YAMLs (one-time migration generated from the files as
   they stand *after* the matrix increments land, so the catalog is born correct — including the
   owners/renters/leases grants for **all three plans**, closing the Professional/Starter gap).
3. **Flip** `LoadTemplate` + the Casbin loader to the catalog (behind the empty-catalog fallback).
4. **Burn-in**: provision a throwaway tenant per plan in dev/staging; diff the resulting
   `role_permissions` against a YAML-provisioned baseline — must be identical.
5. **Retire** the YAML files (delete `configs/roles/*.yaml` + the disk-read code + the
   `TestIntegration`/loader references) once the catalog is authoritative on all environments.
6. **Reconcile** existing tenants once (dry-run diff live `role_permissions` vs the catalog per plan;
   fix drift) so DB state matches the new single source.

## Verification
- Unit: catalog loader returns the same `RoleTemplate` as the YAML loader for each `(type, plan)`
  (golden test comparing the two during the transition).
- Integration: tenant provisioning per plan yields identical `role_permissions` pre/post flip.
- Arch guard: extend the integration-coverage/`migration_role` guards to the new tables.

## Relationship to the matrix
The [feature-role access matrix](./feature-role-access-matrix.md) is the **spec**; this catalog is its
**storage + enforcement path**. Once DB-first lands, a matrix change is a single catalog migration
(all plans at once), and the dual/triple-update caveat in the matrix's remediation plan goes away.

## Out of scope
- Admin UI/API to edit the catalog at runtime (future).
- Scoped-permission model changes (with the matrix).
- The non-`real-estate` `template_type`s (e.g. `property-management`), if any ship — the schema
  already keys on `template_type` so they slot in.
