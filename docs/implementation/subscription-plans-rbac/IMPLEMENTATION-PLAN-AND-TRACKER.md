# Subscription Plans + RBAC — Implementation Plan & Progress Tracker

Living tracker for executing the **approved** designs. Update the **Status** column + the per-step
checkboxes in each PR that advances a step (this doc travels with the work and is the source of truth
for "where are we").

**Approved designs (PR #1211):**
- [feature-role-access-matrix.md](../../proposals/user/feature-role-access-matrix.md)
- [subscription-plans-and-plan-scoped-roles.md](../../proposals/user/subscription-plans-and-plan-scoped-roles.md) — **Proposal B (minimized)**
- [db-first-role-templates.md](../../proposals/user/db-first-role-templates.md)
- [schema-restructuring-and-audit.md](../../proposals/architecture/schema-restructuring-and-audit.md)

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-10-26 | Initial plan + tracker after design approval (PR #1211). |

## Guardrails (apply to every step)
- One step = one focused PR; **unit + integration lanes green locally before push** (never push red).
- **No attribution** in commits/PRs. Push only on explicit "push it".
- Migrations: actual-local-datetime filenames, **`migration_role`-runnable**, idempotent; apply via Goose.
- Authz changes gated by the **authz reconciliation tests** (no silent access change).
- Take a **DB dump** before schema migrations (the `backup` helper); rely on prod blue/green.

---

## Status at a glance

| Step | Workstream | Effort | Depends on | Status | PR |
|---|---|---|---|---|---|
| S1 | Permission `category` → module curation | M | — | ✅ done | #1212 |
| S2 | `config` schema + plans core (+ plan_code FK, code normalization) | M | S1 (module codes) | ✅ done | #1212 |
| S3 | `EntitlementService` (quotas + storage + module gate) + `CreateRole` gate | M→L | S2 | ✅ done (S3a + S3b.1/.2/.3/.5/.6/.7/.8). **S3b.4 CreateRole deferred to S4** (design: [S3-entitlement-storage-design.md](./S3-entitlement-storage-design.md)) | #1213 |
| **CFG** | **Config schema consolidation (L0→L3 foundation)** — `platform_configs`(L0)/`region`+`country_profiles`(L1)/`tenant_settings`(L2 kv)/`entity_configs`(L3); kv standard; versioning everywhere | L | S2 | 🟡 in progress (design approved: [config-schema-consolidation.md](../../proposals/architecture/config-schema-consolidation.md)) | — |
| S4 | DB-first role-template catalog + Proposal B provisioning (retire YAML seed) | L | S1, S2, **CFG** (catalog lands in `config`) | 🟡 S4.0–S4.7 + S4.8 reconcile done (catalog, flip, CreateRole gate, tenant→renter, membership + matrix grants, tenant reconcile). **Deferred:** YAML retirement (post-ship), FE `renter` slug (cross-repo), agency_staff baseline. Design: [S4-role-template-catalog-design.md](./S4-role-template-catalog-design.md) | — |
| S5 | Schema restructuring (renames/moves) — parallel; **config section superseded by CFG** | L | prod CREATE-on-db grant | ⬜ not started | — |
| S6 | Sales/property consolidation (mini-design first) | M | (audit) | ⬜ deferred | — |
| S7 | **Insights / Agency Performance** (owner-only, `insights:view` + `insights` module) | L | S2, S3 | ⬜ not started | — |

Legend: ⬜ not started · 🟡 in progress · ✅ done · ⏸️ blocked/deferred.

---

## S1 — Permission `category` → module curation  *(in progress — held)*
Enables Proposal B's plan ceiling; **no `role_permissions` reshape**, no uuidv7.
- [x] Define the curated module set — derived from the permission **resource** (slug prefix), not the
      messy categories. **Canonical set (18 live + 1 reserved):**
      `properties`, `listings`, `leasing`, `leases`, `move`, `renters`, `owners`, `maintenance`,
      `vendors`, `financial`, `tax`, `reporting`, `documents`, `messaging`, `tasks`, `identity`,
      `settings`, `platform` — **plus `insights` (reserved, no permission yet)** for the future
      owner-only Agency-Performance feature. The `*:*` full-access wildcard stays outside the taxonomy.
- [x] Map every resource → `module_code` (migration `20261026214930_curate_permission_categories_to_modules.sql`;
      53 resources → 18 modules; `*:*` untouched).
- [x] Migration: update `permissions.category` to the curated codes (data-only; backup table for a clean
      `goose down`; verified round-trip on dev).
- [x] Verify authz parity — `shared/authz` unit + `authz_reconciliation` integration **green**
      (category is descriptive; not read by enforcement).
- [ ] Full unit + integration lanes green before push.
- **Accept:** `SELECT DISTINCT category` = the curated set (✓ on dev); authz tests green (✓).

> **`insights` module (future, owner-only):** reserved here so S2 `config.plan_modules` can include it
> and the future `insights:view` permission (the Agency-Performance / Pilotage view — matrix §Insights)
> lands with `category = 'insights'`, gated to `agency_owner` only. S1 creates no `insights:*` permission
> yet — it's reserved, built with the Insights feature.

## S2 — `config` schema + plans core  *(in progress — held, batched with S1)*
Migration `20261026215846_config_schema_and_plans.sql`.
- [x] Create `config` schema (global reference; `USAGE`+`SELECT` to `app_user`; owned by `migration_role`).
- [x] `config.plans` (code/tier/is_active/features/billing_ref; **no name/desc** — FE i18n); seeded 3.
- [x] `config.plan_quotas` (users/properties/owners/renters/vendors/custom_roles/storage_bytes) + seed
      (starter/professional values; enterprise NULL=unlimited). **⚠ numbers are placeholders — confirm with product.**
- [x] `config.plan_modules` (module_code toggles per plan) + seed from S1's module set
      (enterprise 19/19, professional 18/19 no-insights, starter 15/19). **⚠ tiers placeholder — confirm.**
- [x] `tenant.organizations.plan_code` FK + backfill from JSONB (`basic`→`starter`, else map; default
      `professional`); verified: professional 38 / enterprise 15 / starter 5.
- [x] **Normalize plan codes** — retired `basic`/`pro`: domain enum `SubscriptionPlanStarter`, both
      validators → `starter`/`professional`/`enterprise`, onboarding handler valid-plans + messages.
- [ ] **Deferred to S3:** stop reading quotas from the JSONB (`EntitlementService` reads `plan_quotas`);
      JSONB kept for billing state for now.
- **Accept:** every tenant has a valid `plan_code` (✓); plans/quotas/modules seeded (✓); codes normalized
      (✓); tenant + migrations-integration + authz lanes green (✓).

## S3 — `EntitlementService` + enforcement
### S3a — the engine *(done — held)*
- [x] `files.tenant_storage_usage` counter (migration `20261026222824`, forced RLS, backfilled from live files).
- [x] `EntitlementService` (`internal/shared/application/services/entitlement_service.go`):
      - `ReserveStorage`/`ReleaseStorage` — **atomic single-statement reserve** (race-free), NULL cap = unlimited.
      - `CheckQuota(tenant, quota_key, currentCount)` — vs `config.plan_quotas` (caller supplies the count).
      - `ModuleEnabled(tenant, module_code)` — from `config.plan_modules`.
      - `StorageUsage` / `CheckStorage` (non-authoritative pre-flight).
- [x] Integration tests (new `integration_tests/entitlement` pkg): within/over cap, unlimited enterprise,
      count quotas, module toggles, and a **concurrency proof** (10×1 GiB vs 5 GiB cap → exactly 5 admit).
### S3b — wiring *(in progress)*
- [x] **S3b.1** — Construct + register `EntitlementService` in bootstrap (`EntitlementModule`,
      `ServiceRegistry` key `shared.entitlementService`, Priority 1) + reusable `RequireModule(checker,
      moduleCode)` gin middleware (`internal/shared/presentation/middleware/plan_module.go`): 403
      `entitlement.module_disabled` / 401 `entitlement.tenant_context_missing` / 500
      `entitlement.check_failed`; fail-open on a nil checker (plan boundary, not a security boundary).
      Unit-tested against a fake checker.
- [x] **S3b.2** — Storage: `ReserveStorage`→write→`ReleaseStorage`-on-failure wired into the file upload
      path (`FileService.UploadFile` via a driver-free `StorageReserver` port + bootstrap adapter);
      `ReleaseStorage` on `DeleteFile`; **413** `entitlement.storage_quota_exceeded`. Same reserve/release
      helper added to `Secure`/`EncryptedFileService` (dormant — not constructed in prod — so no-op until
      activated). Unit tests: within/over cap, persist-failure rollback, delete-release, nil no-op.
      *(Imports go through `FileService` via the encryption adapter, so the live path is covered.)*
- [x] **S3b.3 (properties/owners/renters/vendors)** — Count-quota gate via a driver-free `QuotaChecker`
      port + a generic bootstrap `EntitlementQuotaAdapter` (maps `ErrQuotaExceeded` → ok=false; one
      instance satisfies every module's identically-shaped port). Each service counts the tenant's rows
      and rejects at/over the plan cap with a domain sentinel → **409 `entitlement.quota_exceeded`**:
      `PropertyService.CreateProperty`, `OwnerService.CreateOwner`, `RenterProfileService
      .CreateRenterProfile`, `VendorService.Create`. Nil-safe; unit-tested (over-cap + within-cap) per
      resource.
- [x] **S3b.3 (users = agency staff)** — The `users` quota counts **agency-staff seats only**,
      excluding the `agency_owner` (the 4-type model: team / owners / renters / vendors, never mixed).
      `CountAgencyStaffUsers` (users with an `agency`-category role, minus any `agency_owner` holder;
      external portal roles excluded by category). Gated at `UserService.CreateUser` **and**
      `TeamInvitationService.AcceptInvitation`, both **role-conditional** (only agency-staff roles count;
      owner/renter/vendor party invites are governed by their entity quotas). 409
      `entitlement.quota_exceeded`. Staff-count SQL validated against live dev data. *(Onboarding-bootstrap
      provisioning is intentionally NOT gated; CreateUser has no HTTP route today — accept is the live
      path. Unit tests deferred — user-services pkg is unit-excluded; SQL validated live instead.)*
- [x] **S3b.4** — Plan-gate `CreateRole`: `custom_roles` quota + derived module ceiling. **Unblocked and
      delivered as S4.5** — the `roles.is_custom` marker (S4.2) resolved the modeling gap. See S4.5.
- [x] **S3b.5 (vendors; tax/move deferred)** — `RequireModule` applied to the `/api/v1/vendors` group
      (403 `entitlement.module_disabled` where the plan disables `vendors`; reads `config.plan_modules`
      live). The other starter-disabled modules — `tax` (7 sub-groups) and `move` (3 route files) —
      follow the identical pattern, deferred until per-plan module **tiers are product-confirmed**
      (currently placeholders). `insights` has no routes yet (S7). FE nav gate is a frontend task.
- [x] **S3b.6** — Usage endpoint `GET /api/v1/entitlements/usage` (storage used/limit/percent/unlimited
      + plan count-quota caps). Live per-resource *counts* fold in with the S3b.3 gates. *(JSONB quota-read
      demotion still pending — see S3b.8.)*
- [x] **S3b.7** — Reconcile-from-storage safety-net job (River, daily, idempotent): recomputes each
      tenant's `used_bytes` from the authoritative `files.files` rows (per-tenant RLS tx — a bulk system
      UPDATE can't cross the table's FORCE RLS). Integration-tested.
- [x] **S3b.8** — Verified there was **no** JSONB quota enforcement to remove (pre-S3 the
      `subscription.max_users/max_properties` values were stored but never checked). Fields kept for the
      FE/JSON contract and **documented as non-authoritative** — `config.plan_quotas` + the usage
      endpoint are the source of truth.
- **Accept:** over-quota create blocked with a clear code; upload over storage blocked (413); disabled
      module 403s/hides; starter can't add a custom role.

## CFG — Config schema consolidation (L0→L3 foundation)  *(sequences before S4)*
Design approved: [config-schema-consolidation.md](../../proposals/architecture/config-schema-consolidation.md).
Behaviour-neutral by construction — every step is additive-first (old source kept for a dual-read/blue-green
window; drops only after), resolvers keep the Go constant as a code fallback, golden tests assert identical
resolved values pre/post. **Impact confirmed:** import reads only L0 (`DefaultPaymentProfile`, Go/neutral) +
L3 (`lease.Settings`, contained in the lease repo); it does not read L1/L2. Core activities are repo-mediated,
so repoints are contained. In-band `migration_role` migrations.

- [x] **CFG.1a — L0 `config.platform_configs` foundation**: table (+ `platform_config_versions`), global
      (no RLS); sqlc (`sharedcfg`); `PostgresPlatformConfigStore` + driver-free
      `customizations.PlatformConfigProvider` (DB override else registry `Default` → empty table is
      behaviour-identical). Unit + integration tested. Additive — nothing consumes it for resolution yet.
- [x] **CFG.1b — seed L0 defaults into the DB + register provider**: `SeedPlatformConfigDefaults`
      (idempotent startup upsert of the registry `Default`s; v1 backfill version; never clobbers an admin
      edit; super-pool write) wired in `EntitlementModule.Startup`; `PlatformConfigProvider` registered
      (`shared.platformConfigProvider`). L0 defaults now live in the DB, editable without a rebuild.
      Behaviour-neutral (nothing consumes it for resolution yet). Integration-tested.
- [~] **CFG.1c — repoint resolution to read L0 from the provider** *(in progress)*
  - [x] `customizations.ResolveL0[T]` helper (override→T else goDefault; never breaks resolution).
  - [x] **Reference: `TaxLinePolicyResolver`** repointed (nil-safe `SetL0Provider`, `Spec.Initial` via
        ResolveL0, wired in `financial_routes`) + golden tests (no-provider/empty-store → Go const; override
        applied). Pattern established for the remaining **scalar** resolvers (currency, dial_code, ui_schema).
  - [x] **Hot payment-profile path** (approach **a** — composite key, no seed needed for neutrality):
        `LeaseService.resolvePaymentProfile` (both branches) + `MatcherImportHook.evaluateRecurring` source
        L0 via `ResolveL0(ctx, provider, "payment_profile", DefaultPaymentProfile())`; nil-safe setters wired
        in `rental.go`/`import.go`. Golden-tested byte-identical when unseeded (import + lease create
        unaffected) + composite override applied. **Import/core protected.**
  - [x] **All remaining resolvers repointed** — tenant: `currency`, `dial_code`, `charge_schedule`,
        `move_inspection_template` (variant key), `fee_catalog`, `renter_document_culture`; financial:
        `settlement_policy`, `payment_method_catalog` (region-variant key). `ui_schema` has no L0 (L1-only).
        Wired post-Startup via a structural `SetL0Provider` interface in `init_modules.wireL0ConfigProviders`
        (+ `settlement_policy` inline in financial startup). Golden-tested currency/dial_code.
  - [x] **Override-semantics fix (caught by a golden test)** — `ResolveL0` reads the **DB override only**
        (`GetOverride`) then the resolver goDefault, NOT the registry Default (which can differ, e.g.
        `currency` knob "" vs resolver "XOF"). CFG.1b auto-seed **dropped**: `platform_configs` holds explicit
        admin overrides only (empty = neutral); defaults stay the code default-of-record, DB-overridable
        without a rebuild. `provider.Get` (registry fallback) retained for the future knob-snapshot consumer.
  - **CFG.1 (L0) DONE.** L0 is DB-overridable without rebuilds across all resolvers; behaviour-neutral.
- [x] **CFG.1.5 — config key standardization** (`namespace.snake_case`, concept-based) — design:
      [config-key-standardization.md](../../proposals/architecture/config-key-standardization.md) v0.2 (approved).
      Final taxonomy: `billing`/`payments`/`statements`/`localization`/`identity`/`limits`/`compliance`/
      `inspections`/`documents` (deliberately finer than the broad `financial.*`); self-documenting leaf names.
  - [x] **CFG.1.5a — approved before/after map** for all 22 registry keys + resolver-only L0 keys; cleanup +
        no-migration rationale documented. Deleted the 22 dropped-seeder **artifacts** from dev
        `config.platform_configs` (not real overrides; the `currency`="" row caused live drift).
  - [x] **CFG.1.5b — code rename applied** (`731dd6542`, `3dc5f87ef`). Single source of truth
        `customizations/key_aliases.go` (`legacyKeyAliases` + `CanonicalKey`). Renamed: 22 registry `Key`
        literals; `Def`/`ValidateJSON`/`GroupForKnob` normalize via `CanonicalKey`; knob-apply switch labels
        + routing + `GetConfigLayerSnapshot` emit; all resolver `ResolveL0`/`Spec.Name` keys; version-record
        labels; and the handler switches keyed on `def.Key`/`d.Key` (effective-read `resolveKnob`, write-path
        `validateKnobValue` generation-schedule check, `applyClears`). **NO L2 data migration** —
        `organizations.settings` JSONB is keyed by the `TenantSettings` struct tags, not knob keys.
        **FE compat**: legacy keys accepted on the write/validation path via `CanonicalKey` for one release;
        **backend returns the new (canonical) keys** on effective-read (per the approved doc). Build + arch
        guards + `customizations`/resolver unit + tenant-handlers unit + full `make test-unit` + the
        `sharedcfg` integration test all green.
- [ ] **CFG.2 — L1 `config.region_profiles` + `country_profiles` (+versions)**: consolidate
      `tax.country_configs` + `tenant.regulatory_profiles`; region→country resolution; transitional views;
      drop old after the window.
- [ ] **CFG.3 — L2 `config.tenant_settings` (kv) (+versions)**: extract off `organizations.settings`;
      rewrite the knob-apply path (struct-JSONB → per-key upsert) + repo reads; decompose data to rows;
      dual-read; drop `organizations.settings` + the dead `tenant.tenant_settings`. *(largest piece)*
- [ ] **CFG.4 — L3 `config.entity_configs` (kv) (+versions)**: generalize `leases.settings`; migrate lease
      settings as `entity_type='lease'` rows; resolver L3 + the import lease-create write repoint; drop
      `leases.settings` after.
- [ ] **CFG.5 — Generic versioning** helper unifying all `_versions` tables (append-on-write + rollback,
      immutable grants) — replaces the copy-paste twins.
- [ ] **CFG.6 — Platform-admin config write path** (phased, after the tables): runtime editing of L0
      (`platform_configs` + `plans*`) + jurisdiction profiles, so platform admins change config without
      migrations. DB + migration-seed first (kills the rebuild requirement); admin API/UI follows.
- **Accept:** resolved config values identical pre/post each step (golden tests per resolver); import +
  core tenant ops unaffected; the customizations registry governs all kv keys across L0/L2/L3.

## S4 — DB-first role templates + Proposal B provisioning
**Design: [S4-role-template-catalog-design.md](./S4-role-template-catalog-design.md) (v0.1).** Two audit
findings refine the proposals: (F1) same-slug roles carry **genuinely different permission sets per plan**
→ the catalog stays **keyed by `(template_type, plan_type)`**, NOT globally deduped (pure-B dedup would
change access); (F2) production Casbin **already seeds from the DB** (`RepoCatalogLoader`), so **no prod
Casbin loader change** is needed — only the parity-test oracle. Decisions: catalog in `config` schema;
**no `config.plan_default_roles`** (the plan-keyed catalog subsumes it); Proposal-B module-derivation is
the **custom-role ceiling + CI invariant**, not the provisioning authority; add `roles.is_custom` (unblocks
S3b.4).
- [x] **S4.0** — `plan_modules` seed-fix: **enable `vendors` for starter** (Q1 — the module gates the
      agency feature, not portal access; the vendor portal stays off via role provisioning). Migration
      `20261027174311_plan_modules_enable_vendors_for_starter.sql` (data-only UPDATE on global reference,
      idempotent, `migration_role`-runnable, `goose down` reverts); applied on dev — vendors now enabled on
      all 3 plans. Makes S3b.5's `/vendors` gate pass on starter.
- [x] **S4.1** — catalog tables `config.role_template_{catalog,roles,role_permissions,assignments}`
      (migration `20261027174433`; global reference, no RLS, SELECT to app_user, `migration_role`-owned;
      applied on dev) + sqlc read package `rolecatalogdb` (`internal/shared/infrastructure/sqlc/rolecatalog`)
      + driver-free port `services.RoleTemplateCatalogReader` (`LoadTemplate`/`CatalogCount`,
      `ErrCatalogTemplateNotFound`) + infra impl `PostgresRoleTemplateCatalogReader` (RunInSystemTx,
      assembles the existing `*RoleTemplate` shape so `createRoleFromDefinition` is unchanged). Build +
      arch guards green. *(Not yet wired into `RoleTemplateService` — that's S4.4.)*
- [x] **S4.2** — `user_management.roles.is_custom boolean NOT NULL DEFAULT false` (migration
      `20261027175551`; applied on dev). Backfill: custom iff tenant-scoped, **not the system tenant**,
      not a system role, and slug ∉ the 19 template slugs. Dev result: only the demo tenant's legacy
      `agent`/`renter` flagged (platform `system_admin` in the system tenant correctly excluded).
      Unblocks the `custom_roles` quota (S4.5).
- [x] **S4.3** — generated seed migration `20261027175922` (catalog = today's YAML **verbatim**; applied
      on dev). Data generated from `configs/roles/*.yaml`; INSERTs wire FKs via scalar subqueries, idempotent
      (`ON CONFLICT DO NOTHING`), `migration_role`-runnable, `goose down` deletes the `real-estate` rows.
      Verified byte-for-byte vs source: roles 7/10/19, perms 94/148/230, assignments 4/7/19 per
      starter/professional/enterprise — identical to the YAMLs. Gap-closing stays out (S4.7).
- [x] **S4.4** — flipped `RoleTemplateService.LoadTemplate` to the catalog (catalog-first; loud YAML
      fallback on empty/miss via `SetCatalogReader`, wired in `user.go` bootstrap over `PilotPgxPool`).
      Provisioned roles get `is_custom=false` automatically via the column DEFAULT (explicit `true` for
      API-created roles is S4.5). **Burn-in**: data-level diff (472 role→perm rows + role attributes +
      assignments catalog-vs-YAML **identical**) and an automated integration test
      (`integration_tests/rolecatalog`, in the Makefile list) asserting `catalog.LoadTemplate ==
      yaml.LoadTemplate` per plan — **green** (starter/professional/enterprise). Build + service unit green.
- [x] **S4.5 (= S3b.4)** — plan-gate `CreateRole`. `roles.IsCustom=true` on API-created roles; sqlc
      `CreateRole` writes `is_custom` + new `CountCustomRolesByTenant`; `RoleRepositoryImpl.CountCustomRoles`.
      `RoleManagementService` gains nil-safe `QuotaChecker`/`CustomRoleCounter`/`ModuleChecker` ports:
      **custom_roles quota** (count vs cap → `ErrCustomRoleQuotaExceeded` → **409 `entitlement.quota_exceeded`**)
      + **derived module ceiling** (each requested perm's `permissions.category` must be an enabled
      `plan_modules` module → `ErrPermissionOutsidePlanModules` → **403 `entitlement.module_disabled`**;
      unmapped `*:*` not gated). Wired in `user.go` via the `EntitlementQuotaAdapter` (now also `ModuleEnabled`)
      + repo type-assert. Unit-tested (quota/ceiling/success-is_custom/nil-safe) + full unit lane green.
- [x] **S4.6 — Supersede `fix/rbac-quick-wins`:** durable parts folded in (migration `20261027183320` +
      code); interim per-tenant `role_permissions` backfill and enterprise-only YAML grant edits **dropped**
      (catalog + S4.7 replace them). Delivered: (1) the 11 owners/renters/leases CRUD **permission slugs**
      in the global catalog (curated categories; no `leases:delete`; idempotent `NOT EXISTS`); (2) **route
      guards** — `POST /owners` (owners:create, nil-safe), lease `POST`/`PATCH` (leases:create/write),
      renter `POST`/`PUT`/`PATCH`/`DELETE` (renters:create/write/delete); (3) **compliance_officer
      ui_profile** admin→agency_dashboard in the catalog, live roles, and the YAML. Build + burn-in
      (catalog==YAML still identical) + full unit lane green.
- **S4.7 — role-template corrections + matrix-driven grants** *(product-revised scope)*. Audit found
  the Enterprise rbac-quick-wins grants never landed on this branch, so owners/renters/leases CRUD must
  be granted across **all** plans; the user also revised role↔plan membership + renamed the renter role.
  - [x] **S4.7-A — rename `tenant` role → `renter`** (the slug `tenant` is reserved for the tenant org).
        Migration `20261027191039`: catalog roles + `default_tenant_role` assignment + existing live roles
        (collision-safe on `UNIQUE(tenant_id,slug)`; dev: 82 renamed cleanly, no collision). YAMLs + the
        registration valid-roles list updated. `ui_profile` stays `renter_portal`; Casbin re-seeds by
        role_id. Build + burn-in + full unit lane green. **FE follow-up (S4.8):** maagi-ui must accept the
        `renter` role slug (portal routing by `renter_portal` is unaffected).
  - [x] **S4.7-B — add roles to lower plans** (migration `20261027191701`; applied). `property_manager`
        → starter+professional; `agency_staff`/`collections_agent`/`accountant` → professional. Trimmed =
        Enterprise capability minus disabled-module perms (only `move:*` dropped from property_manager on
        starter). Catalog + YAMLs generated from one source (burn-in: catalog==YAML green). Role counts
        starter 8 / professional 14 / enterprise 19. **Note:** the fuller `agency_staff` operational
        baseline (matrix §agency_staff: properties/maintenance create-write) is NOT in this branch's
        Enterprise def and was not re-derived here — a separate matrix follow-up.
  - [x] **S4.7-C — owners/renters/leases CRUD grant distribution** (migration `20261027192046`; applied).
        Matrix levels per role, unscoped (pending scope redesign; same trade-off as rbac-quick-wins); delete
        limited to agency_owner/admin/manager/office_manager; no `leases:delete`. One `INSERT..SELECT`
        joined on the catalog so each grant lands only where the role is provisioned (104 role-perm pairs →
        enterprise/professional/starter). External portal roles excluded. Catalog + YAMLs in sync (burn-in
        green). Grant totals: starter 48 / professional 78 / enterprise 105 (incl. pre-existing owners:approve).
- [~] **S4.8 — transition close-out** *(reconcile done; the rest deferred by design/cross-repo)*
  - [x] **Reconcile existing tenants** — migration `20261027195900` (applied on dev). Catalog-derived,
        idempotent SQL projection (functionally identical to re-running ProvisionRoles for every tenant:
        same slug→permission_id resolution): (1) creates missing role instances for each tenant's plan,
        (2) adds missing role_permission grants; skips unresolved slugs like ProvisionRoles does; Casbin
        re-seeds on startup. Dev dry-run → applied → re-check **0 missing roles / 0 missing grants** (135
        roles + 1766 grants added). Verified clean in a fresh clone (integration template). Forward-only
        (Down is a no-op — a data projection can't be cleanly reversed).
  - [ ] **Retire `configs/roles/*.yaml` + the disk-read fallback** — **defer until the catalog is proven on
        all envs post-ship** (unpushed branch = not yet). Deleting the YAML forces reworking the burn-in test
        and the Casbin parity-test oracle (both read the YAML) → repoint the oracle off YAML.
  - [ ] **FE `renter` slug (cross-repo)** — maagi-ui must accept the `renter` role slug (from S4.7-A);
        `renter_portal` is unchanged so portal routing is unaffected. Needs coordination outside this repo.
  - [ ] **agency_staff operational baseline** — the fuller matrix §agency_staff grants (properties/
        maintenance create-write) aren't in this branch's Enterprise def and were not re-derived (S4.7-B note).
- **Product answers:** Q1 ✅ `vendors` gates the agency feature (not portal) → enable on starter (S4.0);
      vendor portal stays off via role provisioning. Q2 ✅ Prof/Starter owners/renters/leases CRUD from the
      feature-role access matrix (S4.7).
- **Accept:** new tenant on each plan provisions correct roles from the catalog; burn-in diff identical;
      YAML seed gone; authz parity green.

## S5 — Schema restructuring (parallel workstream)
In-band `migration_role` Goose migrations (owner + CREATE-on-db). **Prereq:** confirm the
`GRANT CREATE ON DATABASE … TO migration_role` on **prod** (tracked Tier-1 ops item) before the first
prod rename. One schema per PR; `backup`+`verify` script; transitional views for the blue/green window.
- [ ] `files` → `storage`
- [ ] `import_management.import_jobs` → `jobs.import_jobs`
- [ ] `import_management` → `import`, `health_management` → `health`, `documents_management` → `documents`,
      `audit_management` → `audit`
- [ ] `config` moves: `tax.country_configs`, `tenant.{tenant_settings, tenant_settings_versions,
      regulatory_profiles, regulatory_profile_versions}` → `config.*` (names kept)
- [ ] `auth` + `user_management` → **`identity`** (last; resolve `password_reset_tokens` collision; drop
      `users_*_backup`)
- **Accept:** each rename/move green on a fresh bootstrap (deterministic); sqlc regen clean; lanes green.

## S6 — Sales/property consolidation *(deferred — needs its own mini-design)*
- [ ] Mini-design: one owner for sales (`sales.*`) vs rentals/property (`property.*`); migrate the
      duplicated `property.{sales_listings, sales_offers}` ↔ `sales.{listings, offers, viewings, transactions}`.

## S7 — Insights / Agency Performance *(owner-only; future feature)*
The consolidated agency-economics view (Pilotage → Performance; matrix §Insights, companion pp. 5/11/39).
- [ ] Create the **`insights:view`** permission with `category = 'insights'` (the reserved module).
- [ ] Add `insights` to `config.plan_modules` (which plans unlock it); gate the view by the module +
      grant `insights:view` to **`agency_owner` only**.
- [ ] Build the view: four performance layers (agency economics, portfolio, relationship health,
      operational efficiency), **separate from Financial Operations**; consolidate the scattered biz KPIs.
- [ ] Financial-dashboard cleanup (move strategic KPIs out to Insights).
- **Accept:** only `agency_owner` on an insights-enabled plan sees it; Financial Ops no longer carries
      the strategic KPIs.

---

## Sequencing & dependencies
S1 → S2 → S3; S4 needs S1+S2; **S5 runs in parallel** (independent; the `identity` rename later just
repoints S1's tables). S6 after its mini-design. Recommended start: **S1** (smallest, foundational,
pure win).

## Rollback
Each step: revert the PR + `goose down` the step's migration (data-only `category` curation and grant
seeds are reversible; schema moves revert via the inverse `SET SCHEMA`/rename). Keep the pre-step dump.
