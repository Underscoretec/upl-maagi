# Init-approach rework + migration baseline — plan

## Revision History

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-11-05 | **✅ CUTOVER COMPLETE.** Baseline shipped + 543 migrations archived (#1254); version-stamped + hygiene-applied + baselined binary deployed on **dev → staging → prod**, all verified (baseline skipped, seeders no-op, schema unchanged, healthy). First post-baseline **tail migration** shipped + validated (#1255), proving the baseline+tail flow live. Fresh-env-bootstrap consolidation (step 5) is the only remaining item and affects brand-new envs only — tracked in `docs/BACKLOG.md`. See the cutover runbook rev 0.7. |
| 0.10 | 2026-11-03 | **Reference-row equivalence check added + CANONICAL re-extraction.** Extended `scripts/ops/baseline-build-and-verify.sh` with a second axis — after the baseline, DB-BASE is seeded via a new `cmd/seed-reference` and its reference-row inventory (counts + natural-key sets, volatile columns excluded) is diffed against DB-REF (full migration replay). This caught that the files first extracted from the **dev DB** had drifted from a fresh replay, so all drifted files were **re-extracted from a fresh migration replay** (the canonical source): permissions = **180 global** (incl. `*:*`; the 20 "wildcard"/…000 perms + 19 category wildcards were dev-only runtime drift, NOT migration-seeded — gone), schedule_definitions = **19** (dropped 2 junk `test_schedule`/`update_test` dev rows), system_tenant role_permissions = **244** (was 262 in dev). Harness bootstrap `migration_role` now has `BYPASSRLS` (matches real) so the seeders can write past FORCE-RLS. |
| 0.9 | 2026-11-03 | **All 8 seeder domains shipped.** Added workflow_definitions (sync), role_catalog (seed-once, 4-table hierarchy), system_tenant (seed-once; org + users + 17 roles + role-perms + membership; sysadmin credential via bootstrap-secret/forced-reset, no hash in the file), and document_templates (seed-once, 2 tables + circular current_version FK, 17 templates/15 versions). The 5 system-tenant perms live with system_tenant; there are NO demo-tenant perms. All domains proven (fresh-env reproduce + idempotency/seed-once + full `SeedAll` orchestrator test). (Canonical reference-row counts corrected in 0.10.) |
| 0.8 | 2026-11-03 | **Country-profiles domain shipped — first seed-once domain.** Added the `country_profiles` seeder (`config.country_profiles`, 20 global rows: 18 country + 2 region, keyed by the two partial unique indexes). Being control-plane-editable, it uses **seed-once** (`DO NOTHING` via a per-scope existence check) — proven to preserve a runtime edit across a reseed. Handles the `countries` text[] (pq.Array) and the nullable code/currency/legal/language columns; content no-op vs live dev. |
| 0.7 | 2026-11-03 | **Schedule-definitions domain shipped.** Added the `schedule_definitions` seeder (`messaging.schedule_definitions`, global, keyed on `schedule_type`, sync semantics with a full-column diff-guard; `configs/reference/schedule_definitions.json`, 21 rows incl. the jsonb config/channels/fields/tags/metadata). Proven (fresh-env reproduce + idempotency + jsonb-default/NULL handling + edit-propagation; content no-op vs live dev). |
| 0.6 | 2026-11-03 | **Plans domain shipped + seed-vs-sync semantics decided.** Added the `plans` seeder (`config.plans`/`plan_modules`/`plan_quotas`, nested `configs/reference/plans.json`, FK-ordered, 3/57/21 rows), proven (fresh-env reproduce + idempotency + full-stack `SeedAll` test; content no-op vs live dev). **Decision:** per-domain upsert semantics — **sync (`DO UPDATE`)** for immutable platform catalogs (permissions, plans), **seed-once (`DO NOTHING`)** for runtime-editable domains (country_profiles, role_catalog, base templates) so a deploy never clobbers control-plane/runtime edits. |
| 0.5 | 2026-11-03 | **First seeder shipped (permissions).** Built `internal/infrastructure/seed/` (`ReferenceSeeder` + the permissions domain), `configs/reference/permissions.json` (179 global rows), wired `SeedReferenceData` into `cmd/api/main.go` after `goose up`, and proved it (fresh-env reproduce + idempotency integration test, registered in `INTEGRATION_TEST_PACKAGES`; exact content no-op vs the live dev catalog). Reference files settled on **JSON** (regenerable, matches `configs/features/*.json`). Added the "Implementation status + established pattern" section the remaining domains follow. |
| 0.4 | 2026-11-03 | **Seed-data gap found + resolved (Option 2).** A schema-only baseline drops the reference/system seed data that lives in migration `INSERT`s (permissions, country_profiles, plans, templates, schedules, system tenant + sysadmin), which would break fresh envs. Decision: **idempotent startup seeders** (reference data as declarative config, like the existing role-catalog YAML loader) — baseline stays schema-only; seeders reseed reference data at boot; demo data moves to dev-only (fixing the demo-in-prod smell). Concrete enumeration + seeder design below. |
| 0.3 | 2026-11-02 | **Step 2 built + proven.** Added `scripts/ops/baseline-build-and-verify.sh` (generator + equivalence harness) + `scripts/ops/baseline-public-hygiene.sql`; `internal/infrastructure/database/migrations-baseline/` (generated, git-ignored). The baseline applies cleanly as `migration_role` and is **equivalent** to full-replay+hygiene (identical 1877-object inventory + identical app grants). Recorded the build results + sharp edges below. |
| 0.2 | 2026-11-02 | Expanded per review: added **Environment init reality** (dev docker-init vs goose-only staging/prod; the double-g/single-g username split; legacy `init-db.sql`), **What happens to the 543 embedded migrations**, the **staging/prod cut-over** (a no-op schema-wise — history reorganization, not a schema change), **testing with a fresh prod-representative container**, and folding the `public`-function hygiene into the baseline. |
| 0.1 | 2026-11-02 | Initial plan. Surfaced by the schema-rename track (#1245): container-init scripts cannot use the final schema names while fresh bootstrap still replays the rename/merge migrations. Proposes a Goose baseline (squash) + consolidating the three schema-creation sources into one. Planning only — no migration written yet. |

## Problem

Two coupled problems surfaced when the schema-rename track landed (see [schema-rename-execution-runbook.md](./schema-rename-execution-runbook.md), Final step):

1. **Fresh bootstrap replays the entire migration history.** There are **543** migrations (2025-01-17 → 2026-11-02), embedded in the binary and replayed in full on every new environment (CI testcontainers, a fresh dev DB, a new prod/staging). This is slow, and — more importantly — it means the DB passes *through* every historical intermediate state, including `user_management`→`identity` and the `auth` merge.

2. **Schemas are created in three places** (multiple sources of truth):
   - `scripts/init-db.sql` — 8 `CREATE SCHEMA` (container-init, `docker-entrypoint-initdb.d`).
   - `scripts/docker-init/01-infrastructure.sql` — 13 `CREATE SCHEMA` (container-init).
   - **25 migrations** — `CREATE SCHEMA` inside the Goose history.

Because of (1), the container-init scripts (which run *before* Goose) must create the **replay-start** schema set (`user_management` + `auth`), not the final `identity` — otherwise `ALTER SCHEMA user_management RENAME TO identity` collides and the `auth` merge fails. So the init scripts are pinned to *historical* names forever, diverging from the live schema, and the 3-way duplication has to be kept in sync by hand. This is the "init approach" smell the rename track exposed.

## Environment init reality (important — not all envs run the same bootstrap)

The init path differs by environment, which is central to how the baseline rolls out:

| Env | Compose | Superuser / DB | Init SQL mounted | Schema created by |
|---|---|---|---|---|
| **dev** | `docker-compose.yml` / `.dev.yml` / `-optimized.yml` | `maagi_user` / `maagi_db` (**double-g**) | `scripts/docker-init/{01,02,03}.sql` | docker-init (belt-and-suspenders) **+** goose migrations |
| **modern staging / prod** | `docker-compose.production-db.yml`, `.vps.yml` | `maagi_user` / `maagi_db` (**single-g**), creds **Vault-rendered** | `./database/init` — **does not exist in the repo → empty → no init SQL runs** | **goose migrations only** |
| **legacy prod** | `docker-compose.production.yml` | `${DB_USERNAME}` env | `scripts/init-db.sql` (+ `scripts/sql-seeds`) | init-db.sql **+** goose |

Key consequences:
- **`scripts/init-db.sql` is the original/legacy script** and hardcodes the **double-g `maagi_user`** (34 grants) — dev-shaped, mounted only by the legacy `docker-compose.production.yml`. Modern staging/prod do **not** use it (the hardcoded-credentials fix moved them to Vault-rendered creds + goose-only bootstrap). It should not be treated as the staging/prod source of truth.
- **Modern staging/prod bootstrap the schema entirely from goose** — there is no init SQL. Roles are created by **migrations** (`20260312000002_create_app_user_role.sql`, `20260614231327_create_migration_role_and_transfer_ownership.sql`), so the app is **name-agnostic** w.r.t. the Postgres superuser (it operates as `migration_role` / `app_user`, never the superuser by name). The only residual superuser bootstrap is roles + extensions + `GRANT CREATE ON DATABASE … TO migration_role` + the one-time `ALTER FUNCTION … OWNER` fixes.
- **The double-g `maggi` is a dev-only artifact.** Staging/prod are the "proper" single-g `maagi`. The baseline must therefore reference **no literal superuser name** — only the migration-created roles — so it is identical across dev (maggi) and staging/prod (maagi).

This is why the init-script consolidation (§C) is really a *dev* concern: modern staging/prod already have the clean story (goose owns the schema). The baseline lets **dev** join that model (drop the docker-init schema creation; let goose own it), and lets the whole fleet skip replaying the full 543.

## Goal

A **migration baseline**: collapse the 543-migration history into a single consolidated starting point that reflects the **current (post-identity-merge) schema**, so that:
- Fresh bootstrap creates the final schema set directly (no replay of renames/merges) → container-init scripts can name final schemas, or (better) stop creating schemas at all.
- Bootstrap is fast and deterministic (one baseline + a short tail of new migrations).
- There is **one source of truth** for the schema (the baseline), not three.
- Existing environments (dev/staging/prod) are untouched — they are already at/past the baseline state.

## Non-goals
- Changing any live schema (the baseline must be a byte-for-byte-equivalent of today's migrated schema).
- Dropping Goose. We stay on Goose; the baseline is a Goose migration.
- Re-seeding or touching data.

## Seed / reference data — the schema-only gap, and the fix (Option 2: startup seeders)

A `pg_dump --schema-only` baseline captures **no rows**. But a lot of reference/system
data lives in migration `INSERT`s today (99 migrations; ~34 seed reference data, mostly
`ON CONFLICT`-idempotent), so a baseline-only **fresh** env would be broken (empty
permissions/country_profiles/templates, no system tenant/sysadmin). Existing staging/prod
are unaffected (they already have the rows; version-stamping touches no data) — the gap is
only fresh envs (new staging, CI testcontainers, dev reset). Migrations also **mix demo
data with reference data** (demo company/users ship to prod), a pre-existing smell.

### What a fresh env actually needs (measured on dev; 58 tenants)

| Table | Fresh env needs | Scope |
|---|---|---|
| `identity.permissions` | 204 | global |
| `config.country_profiles` | 20 | global |
| `config.plans` / `plan_modules` / `plan_quotas` | 3 / 57 / 21 | global |
| `messaging.schedule_definitions` | 21 | global |
| `tenant.workflow_definitions` | 5 | global — **but no `tenant_id` column; it's L0/platform config misplaced in the `tenant` schema (hygiene follow-up: move to `config`)** |
| `config.role_template_catalog` / `roles` / `role_permissions` | 3 / 41 / 750 | global — **seeder domain** (migration-seeded by `20261027175922_seed_role_template_catalog.sql`; the `configs/roles/*.yaml` + its fallback loader get RETIRED, per the DB-first-role-templates plan — `docs/BACKLOG.md` + `proposals/user/db-first-role-templates.md`) |
| `tenant.organizations` | 1 | system tenant `00000000-…-001` |
| `identity.roles` / `role_permissions` / `user_roles` | 17 / 262 / 1 | system tenant |
| `identity.users` / `tenant_memberships` | 2 / 1 | system tenant (sysadmin) |
| `documents.templates` / `template_versions` | 17 / 15 | **`is_system_template = true`** (the "Default …" base set); per-tenant custom + tenant-default (`is_default` without `is_system_template`) are excluded |

≈ **600 rows across ~12 tables** — small and bounded. Everything demo (`550e8400`) and
real-tenant is **excluded** from the baseline/seed.

### Decision: Option 2 — idempotent startup seeders

Reference data becomes **declarative config**, reseeded idempotently at app boot — exactly
the pattern already in place for the role-template catalog (`internal/shared/authz/yaml_loader.go`,
invoked from `cmd/api/bootstrap/modules/user.go:129`, which loads `configs/roles/*.yaml`
when the catalog is empty). The baseline stays **schema-only**; the seeders own reference data.

Design:
1. A `SeedReferenceData(ctx)` bootstrap step runs **after** `goose up`, idempotent (safe on
   every boot; no-ops when rows exist).
2. One loader per domain, reading a declarative source and upserting
   (`INSERT … ON CONFLICT DO UPDATE/NOTHING`). **Reference files are JSON**
   (`configs/reference/*.json`) — the catalogs are extracted from the live DB via
   `jsonb_agg` and are regenerable, and JSON matches the existing machine-config
   convention (`configs/features/feature_flags.json`). (The role-template catalog
   below stays the exception while it co-exists with the YAML loader it retires.)
   - `configs/reference/permissions.json` → `identity.permissions` — **✅ IMPLEMENTED** (180 global, sync; see status below).
   - `configs/reference/country_profiles.json` → `config.country_profiles` — **✅ IMPLEMENTED** (seed-once; control-plane-editable).
   - `configs/reference/plans.json` → `config.plans` / `plan_modules` / `plan_quotas` — **✅ IMPLEMENTED** (nested: each plan owns its modules + quotas; FK-ordered; sync semantics).
   - `configs/reference/document_templates.json` → `documents.templates` (+ `template_versions`) — **✅ IMPLEMENTED** (seed-once;
     scoped to `is_system_template = true` (the "Default …" base set; per-tenant custom
     + tenant-default are NOT seeded); single JSON with nested versions, not a directory).
   - `configs/reference/schedule_definitions.json` → `messaging.schedule_definitions` — **✅ IMPLEMENTED** (global, keyed on `schedule_type`, sync).
   - `configs/reference/workflow_definitions.json` → `tenant.workflow_definitions` — **✅ IMPLEMENTED** (5 global, sync; see the hygiene note below).
   - `configs/reference/role_catalog.json` → `config.role_template_catalog` / `_roles` /
     `_role_permissions` / `_assignments` — **✅ IMPLEMENTED** (seed-once at the catalog grain).
     Intended to **replace** the `configs/roles/*.yaml` + `authz.YAMLCatalogLoader` fallback —
     but the seeder does **NOT** remove the YAML loader; that retirement is the DB-first-role-templates
     initiative's (`docs/BACKLOG.md`, `proposals/user/db-first-role-templates.md`) — coordinate there.
   - `configs/reference/system_tenant.json` → the system `tenant.organizations` row,
     the system users (sysadmin + locked service account), the 17 system roles + their
     role_permissions/user_roles/membership, and the **5 system-tenant permissions** — **✅ IMPLEMENTED** (seed-once;
     sysadmin credential via bootstrap-secret/forced-reset, see status below).

> **Hygiene (separate, non-blocking):** `tenant.workflow_definitions` has no `tenant_id` —
> it's 5 global platform state-machines misplaced in the `tenant` schema. It should move to
> `config` (L0) like `country_profiles`/`plans`. Seed it as global reference for now; track the
> schema move with the other DB-namespace-hygiene follow-ups.
3. **Port** the reference data out of the migration `INSERT`s into those config files
   (one-time); the migration `INSERT`s then become inert on fresh envs (archived with the
   rest) and no-ops on existing envs (rows already present).
4. **Demo data** (`docker-init/03-seed-demo.sql` + the demo rows currently in migrations)
   stays **dev-only** — never seeded on staging/prod. This fixes the demo-in-prod smell.

Why Option 2 over baking a curated `--data-only` dump into the baseline (Option 1):
no stale point-in-time snapshot, reference data versioned as config, decoupled from
migrations, the demo-in-prod smell is fixed, and it reuses a proven pattern. Cost is higher
upfront (port ~600 rows to config + ~6 loaders) but the reference set is small and bounded.

Verification: a fresh bootstrap (baseline + `SeedReferenceData`) must reproduce the
reference/system rows a full replay produces (extend the equivalence harness with a
reference-row check, scoped to global + system-tenant).

### Implementation status + the established pattern

**Permissions domain — ✅ shipped** (first pattern; the remaining domains follow it):

- **Package** `internal/infrastructure/seed/` (module-level infra, depends only on
  `database/sql` — no import of the `database` package, so no cycle). `ReferenceSeeder`
  (`reference_seeder.go`) holds a `*sql.DB` + the reference dir and runs one method per
  domain from `SeedAll(ctx)`; `permissions.go` is the first domain.
- **Source** `configs/reference/permissions.json` — the 180 **global** (`tenant_id IS NULL`)
  permissions a **fresh migration replay** seeds (incl. the `*:*` super-wildcard). The 5
  system-tenant permissions belong to the `system_tenant` domain (they FK its org). There are
  no tenant/demo permissions. (The dev DB additionally carries ~20 `…000`-scoped category
  wildcards that are runtime drift, NOT migration-seeded — the equivalence harness proved they
  are absent from a fresh replay, so they are deliberately excluded.)
- **Upsert** keyed on the unique `slug` (`permissions_slug_key`); `tenant_id` from the row
  (NULL in the canonical catalog); identity columns (name/description/category/scope) kept in
  sync. A `WHERE … IS DISTINCT FROM` guard suppresses the `updated_at` bump on a no-op reseed,
  so booting an already-seeded env touches zero rows. Upsert never deletes — a slug dropped
  from the file is retained.
- **Wiring** `cmd/api/main.go` calls `seed.NewReferenceSeeder(migrationDB, "configs/reference").SeedAll`
  **after** `coordinator.ExecuteStartupSequence` (i.e. after `goose up`), over the
  migration/superuser connection (reference tables are global; the write must not be
  RLS-scoped). Skipped when `SKIP_STARTUP_MIGRATION=true`.
- **Proven** (`internal/infrastructure/seed/permissions_seed_test.go`, `//go:build integration`,
  registered in `INTEGRATION_TEST_PACKAGES`): a fresh schema-only DB + seeder reproduces the
  180-row catalog; idempotent (id + `updated_at` stable on reseed); edits propagate; dropped
  rows retained; empty description → NULL. Cross-checked by the equivalence harness against a
  full migration replay (see "Equivalence" below).

**Plans domain — ✅ shipped.** `plans.go` + `configs/reference/plans.json` (nested: each plan
owns its `modules` + `quotas`). Upserts `config.plans` before its children (FK `plan_code`),
sync semantics with a diff-guard on `plans.updated_at` (children have no timestamp). Proven in
`plans_seed_test.go` (fresh-env reproduce of 3 plans / 57 modules / 21 quotas, idempotency,
edit-propagation, nullable `limit_value` → NULL, retain-dropped) + a full-stack
`TestSeedAll_RealFiles` exercising the orchestrator over both domains; content no-op vs live dev.

**Schedule-definitions domain — ✅ shipped.** `schedule_definitions.go` + `configs/reference/schedule_definitions.json`
(whole-row minus generated id/timestamps; 19 global rows — a fresh replay; dev's 2 extra
`test_schedule`/`update_test` rows are junk and excluded). Keyed on `schedule_type`; sync
semantics with a diff-guard across all content columns (incl. the jsonb config/channels/fields/tags/metadata).
Proven in `schedule_definitions_seed_test.go` (reproduce 19, idempotency, jsonb-default/NULL,
edit-propagation); content no-op vs live dev. Introduced the `jsonOr` helper (missing jsonb field → column default).

**Country-profiles domain — ✅ shipped (first seed-once domain).** `country_profiles.go` +
`configs/reference/country_profiles.json` (20 rows: 18 country + 2 region; whole row minus
generated id/timestamps/updated_by). Natural key is the two partial unique indexes
(`(country_code) WHERE scope_level='country'` / `(region) WHERE scope_level='region'`); the
seeder checks existence per scope and **inserts only when absent** (seed-once), so a deploy
never overwrites a control-plane edit — proven in `country_profiles_seed_test.go`
(`TestSeedCountryProfiles_SeedOncePreservesEdits`). Handles the `countries` text[] via
`pq.Array` and the nullable code/currency/legal_system/language columns. Content no-op vs live dev.

**Workflow-definitions domain — ✅ shipped.** `workflow_definitions.go` + `configs/reference/workflow_definitions.json`
(5 global platform state-machines). Sync, keyed on `workflow_type`, diff-guarded.

**Role-catalog domain — ✅ shipped (seed-once).** `role_catalog.go` + `configs/reference/role_catalog.json`
(the 4-table hierarchy `config.role_template_catalog`/`_roles`/`_role_permissions`/`_assignments`;
3 catalogs / 41 roles / 750 role-perms / 19 assignments). Seed-once at the catalog grain (if a
`(template_type, plan_type)` exists its whole subtree is skipped); children linked via
`INSERT … RETURNING id`; FK-depends on plans. Does NOT retire the YAML loader (that's the
DB-first-role-templates initiative). Proven incl. `SeedOncePreservesSubtree`.

**System-tenant domain — ✅ shipped (seed-once).** `system_tenant.go` + `configs/reference/system_tenant.json`
(system org + its 5 permissions + 2 users + 17 roles + 244 role-perms + user-role + membership).
Seed-once throughout (identity data never clobbered); FK children linked by resolving
slug/email→id maps. **Sysadmin credential:** the file carries NO hash — on a fresh env
`SYSADMIN_BOOTSTRAP_PASSWORD` (when set) is bcrypt-hashed + account active, else the account is
seeded LOCKED (`!`) + `pending` (forced reset) so no default credential ships to prod; the service
account is always locked. Proven incl. locked-by-default, bootstrap-secret, and
`SeedOncePreservesUser` (a real post-bootstrap credential survives a reseed).

**Document-templates domain — ✅ shipped (seed-once).** `document_templates.go` + `configs/reference/document_templates.json`
(the `is_system_template=true` base set: 17 templates / 15 versions, 2 global + 15 system-scoped).
Seed-once by `(tenant_id, name)`; handles the circular `current_version_id`↔`template_versions`
FK (insert template → insert versions → set current); `created_by` = the system sentinel id.
Proven incl. `SeedOncePreservesEdit` + current-version linkage.

**Upsert semantics (per-domain decision):**
- **Sync (`ON CONFLICT DO UPDATE`)** for **immutable platform catalogs** with no runtime edit
  path — the file is the source of truth and edits propagate. Used by `permissions`, `plans`.
  Always diff-guarded (`… IS DISTINCT FROM EXCLUDED.…`) so a no-op reseed never bumps `updated_at`.
- **Seed-once (`ON CONFLICT DO NOTHING`)** for **runtime-editable** domains — `country_profiles`
  (control-plane admin UI), `role_catalog` (DB-first role templates), base document templates.
  A fresh env gets the baseline; existing rows are never touched, so a deploy cannot clobber
  control-plane/runtime edits. (Edits to existing rows go through the runtime edit path, not the file.)

**Conventions for the remaining domains:** add a `<domain>.json` under `configs/reference/`,
a `seed<Domain>` method on `ReferenceSeeder` (idempotent upsert on the natural key per the
semantics above, absent-file skip), and a call from `SeedAll` in dependency order (system tenant
and anything FK-ing it come after the global catalogs). Each gets an integration subtest in the
same package; cross-domain wiring is covered by `TestSeedAll_RealFiles`. The equivalence-harness
reference-row check is the cross-cutting automated proof.

**Equivalence (both axes proven).** `scripts/ops/baseline-build-and-verify.sh` now verifies that a
fresh **(baseline + seeders)** env equals a **full migration replay** on two axes: (1) SCHEMA —
object inventory + app grants (1877 objects, all grants identical); (2) REFERENCE ROWS — after the
baseline, DB-BASE is seeded via `cmd/seed-reference` (as `migration_role`, which the harness now
grants `BYPASSRLS` to match the real role) and its reference-row inventory (counts + natural-key
sets, volatile columns excluded) is diffed against DB-REF (26 metrics identical). This caught that
the files first extracted from the dev DB had drifted — so the reference files are now extracted from
a **fresh migration replay** (the canonical source); see revision 0.10.

## Approach (recommended): Goose baseline migration + archive the history

### A. Produce the baseline
1. Generate a full, ownership-correct DDL dump of the current fully-migrated schema. We already generate one for sqlc (`internal/infrastructure/database/sqlc/schema.sql`, a `pg_dump` after a full replay) — the baseline is the same idea, but it must be **replayable by `migration_role`** and reproduce **everything** `pg_dump --schema-only` may under-capture or mis-own:
   - schemas, tables, partitions (the `audit.audit_events` monthly children), indexes, constraints, sequences;
   - **RLS policies** (`ENABLE/FORCE ROW LEVEL SECURITY` + each policy) — verify `pg_dump` emits them;
   - **grants** + `ALTER DEFAULT PRIVILEGES` for `app_user`/`app_readonly`/`maagi_app`;
   - **SECURITY DEFINER functions** with their `SET search_path` pins and **correct owners** (the identity-merge prereq showed `public.revoke_expired_cross_tenant_access` was superuser-owned; the baseline must create app functions owned by `migration_role`);
   - extensions (`uuid-ossp`, `btree_gin`, `pgcrypto`) — these need superuser and belong in the bootstrap layer, not the `migration_role` baseline (see §C).
2. Name it `0000000000000_baseline_schema.sql` (sorts first) or a dated `YYYYMMDD000000_baseline_<cutoff>.sql`. It is a normal Goose migration with a guard (`RAISE EXCEPTION` if a sentinel table already exists, so it never runs on a populated DB) and a no-op/`DROP SCHEMA … CASCADE` Down (document as irreversible).
3. **Archive the 543 historical migrations** out of the embedded `migrations/` dir (e.g. `migrations/archive/pre-baseline-2026-11/`) so Goose no longer embeds/replays them. Keep them in-repo for history.

### B. Don't re-run the baseline on existing environments (critical)
dev/staging/prod are already fully migrated — they must **not** execute the baseline (it would collide/`CREATE` over live objects, or with the guard, error). Options:
- **Version-stamp**: on each already-migrated env, insert the baseline's version into `goose_db_version` as applied (a one-time superuser/ops step), so Goose skips it and only runs the post-baseline tail. This is the standard squash procedure.
- The baseline's **guard** (sentinel-table check) is the safety net: if it's ever reached on a populated DB, it fails fast instead of corrupting.
- `AllowMissing` is already enabled, which eases the version-floor transition — confirm interaction with a baseline (test on a clone).

### C. Consolidate the init approach (fixes the 3-way duplication)
Split bootstrap cleanly into **superuser-only prereqs** vs **`migration_role` schema**:
- **Bootstrap/container-init (superuser, minimal, stable):** extensions, roles (`migration_role`, `app_user`, `app_readonly`, `maagi_app`), `GRANT CREATE ON DATABASE … TO migration_role`, and the one-time `ALTER FUNCTION … OWNER` class of fixes. **No `CREATE SCHEMA`** here anymore.
- **Baseline (`migration_role`):** all schemas + objects. Single source of truth.
- Result: `init-db.sql` / `docker-init/*` shrink to roles+extensions+grants; the schema list lives only in the baseline. The replay-start-vs-final-name problem disappears (fresh bootstrap goes straight to final names via the baseline).

### D. Verify equivalence (the gate)
- Build DB-A by **full replay** of the 543 migrations; build DB-B by **baseline only**. `pg_dump --schema-only` both and diff → must be empty (modulo the `\restrict` nonce). This proves the baseline is faithful.
- `make sqlc-schema` from the baseline path must produce the same `schema.sql` → `make sqlc-gen` clean, `go build ./...` green.
- Integration lane (testcontainers) switches to baseline + tail; full suite green.
- Fresh `docker-compose` bootstrap + a re-import smoke against the baselined DB.

## What happens to the 543 old migrations?

- **In the repo:** they stay — moved to `migrations/archive/pre-baseline-<date>/` for history. Still readable, `git blame`-able, referenced by past PRs. Nothing is deleted.
- **In the binary:** the embed directive is `//go:embed migrations/*.sql` — **non-recursive**, matching only `.sql` files directly in `migrations/`. Moving the 543 into `migrations/archive/pre-baseline-<date>/` therefore drops them from the embed automatically (no code change needed). So the shipped binary **no longer carries or replays the 543**; it carries the baseline + the post-baseline tail. This is the point: fresh installs stop replaying history.
- **In `goose_db_version`:** this table records which versions have run, per database. It is **per-env state, not shipped** — archiving the files does not erase it. On an already-migrated env it still lists all 543 version ids. Goose with `AllowMissing` tolerates "applied versions the binary no longer knows about"; the care-item is the reverse (a baseline version the binary knows that the env must treat as already-applied) — handled by version-stamping (below). **Must be validated on a clone**, because changing the embedded set under a populated `goose_db_version` is the sharp edge.

## The cut-over — what staging/prod actually experience

**The single most important point: on an already-migrated env, the baseline is a NO-OP for the schema.** staging and prod are already at `20261102120444` (post-identity-merge) once the rename track's prod deploy lands. The baseline is a *history reorganization*, not a schema change — it does not touch a single table. So its "cut-over" is nothing like the identity-merge cut-over.

Two distinct events, in order:

1. **Schema cut-over = the identity-merge prod deploy** (already planned, separate): migrate → blue/green → the one superuser `ALTER FUNCTION … OWNER` prereq → maintenance window. This is where the *schema actually changes* (`user_management`/`auth` → `identity`). **The baseline is created only AFTER prod is at this post-merge state**, so the baseline captures the final schema.
2. **Baseline cut-over = a deploy of the baselined binary + a one-time version-stamp.** No downtime, no schema change:
   - **Before deploy**, on each already-migrated env, version-stamp the baseline as applied (a single idempotent `INSERT INTO goose_db_version …` run by ops/superuser), so goose treats the baseline as done and never executes it. The baseline's **guard** (sentinel-table check) is the backstop: if goose ever did reach it on a populated DB, it `RAISE EXCEPTION`s instead of `CREATE`-ing over live objects.
   - **Deploy the baselined binary.** On startup goose reconciles `goose_db_version` against the embedded set (baseline + tail). Pending = only genuinely new post-baseline migrations (none at first). Result: no-op.
   - **Verify:** schema unchanged (a `pg_dump` diff before/after is empty); app healthy.

For a **fresh** environment (new staging, a reviewer's laptop, CI): goose runs **baseline → tail**, producing the final schema directly — no rename/merge replay, so no collision and container-init can finally name final schemas (or create none and let the baseline own them).

## Testing the baseline on a fresh, prod-representative container

Because the app is name-agnostic (operates as `migration_role`/`app_user`, created by migrations), you **can and should** test with the **proper single-g `maagi_user` / `maagi_db`** (mirroring staging/prod) rather than the dev double-g `maggi`:

```bash
# prod-representative: single-g names, NO dev docker-init mounts (goose-only bootstrap)
docker run -d --name maagi-baseline-test \
  -e POSTGRES_USER=maagi_user -e POSTGRES_DB=maagi_db -e POSTGRES_PASSWORD=... \
  -p 5433:5432 postgres:17
# then point a build of the baselined binary (or `goose up`) at it and let migrations create everything
```
This is also exactly how the equivalence gate (§D) should run: **DB-A** = a container built by full replay of the 543; **DB-B** = a container built by baseline-only; `pg_dump --schema-only --no-owner` both and diff → empty. Using single-g here proves the baseline carries **no literal superuser name**. (`make sqlc-schema` already replays into a bare throwaway Postgres with the default `postgres` superuser and succeeds — further proof the migrations don't depend on the `maggi`/`maagi` name.)

> The one thing to keep env-specific is the **superuser bootstrap** (roles + extensions + `GRANT CREATE ON DATABASE`): dev gets it via `make dev-bootstrap-roles`; staging/prod via the Vault/role-parity runbook. The baseline assumes those roles exist (it runs as `migration_role`).

## Folded-in hygiene (decided)

The `public`-schema function cleanup rides the baseline rather than a separate migration (one less superuser-prereq to coordinate): the baseline simply recreates everything owner-correct (`migration_role`) in the right schema and **does not** place these in `public` —
- `set_tenant_context` / `clear_tenant_context` — **dropped** (dead; the app uses `RunInTenantTx`, not these);
- `notify_outbox_event` — created in **`messaging`** (its only trigger is on `messaging.event_outbox`);
- `update_updated_at_column` — the `financial.invoice_html_templates` trigger points at a **`financial`** copy (matching the per-schema pattern), and `public` gets none.

Net: post-baseline `public` holds only the goose version table + extension-owned functions.

## Build results (step 2 — DONE, proven)

Tooling (committed; the baseline itself is generated, not committed — it would go stale as migrations keep landing):
- `scripts/ops/baseline-build-and-verify.sh` — generates the baseline AND proves equivalence in throwaway containers (one Postgres at a time, for memory):
  - **DB-REF** = replay all migrations + `baseline-public-hygiene.sql`; dump.
  - **baseline** = DB-REF's dump, minus `CREATE EXTENSION` (→ bootstrap), with `schemagen`→`migration_role` and the empty-`search_path` preamble line removed, wrapped as a guarded goose migration.
  - **DB-BASE** = bootstrap (roles + extensions + `GRANT CREATE,USAGE ON SCHEMA public` + `CREATE ON DATABASE` to `migration_role`, as superuser) then `goose up` the baseline **as migration_role**.
  - **Gate** (artifact-free): identical **object inventory** (tables/indexes/policies/functions/sequences/triggers/constraints) **and** identical **app grants** (app_user/app_readonly/maagi_app on domain objects).
- `scripts/ops/baseline-public-hygiene.sql` — the folded-in cleanup (drop dead `set/clear_tenant_context`; `notify_outbox_event`→`messaging`; `update_updated_at_column`→`financial`).

**Result:** baseline applies cleanly as `migration_role`; **EQUIVALENT** — 1877 objects identical; app grants identical (app_user 284, app_readonly 226, maagi_app 38).

**Sharp edges found (and handled):**
- `CREATE EXTENSION` is superuser-only → bootstrap layer, not the baseline.
- `migration_role` needs `GRANT CREATE,USAGE ON SCHEMA public` (PG15+) so goose can create `goose_db_version`.
- Keep pg_dump's `SET check_function_bodies = false` (functions reference not-yet-created tables → else 42P01), but **drop** `set_config('search_path','',false)` (it persists into goose's own `goose_db_version` INSERT → 42P01).
- The dump bakes in the creator superuser (`schemagen`) in 229 ADP/grant lines; map → `migration_role` (the real-env creator) so the baseline is `migration_role`-runnable (else `ALTER DEFAULT PRIVILEGES FOR ROLE schemagen` → 42501).
- macOS **BSD sed has no `\b`** — use plain tokens.
- Residual raw-dump text diffs are **cosmetic, not losses**: CHECK-constraint cast rendering (dump→restore normalization), grants on `public` extension functions (un-grantable by migration_role, app-irrelevant), ADP merge once granting-roles unify. Hence the inventory+grant gate rather than a raw `diff`.

## Alternatives considered
- **pg_dump-as-init (no Goose baseline):** load the dump in `docker-entrypoint-initdb.d`, keep only post-cutoff migrations in Goose. Rejected as primary: splits the schema across two mechanisms (initdb SQL + Goose) and re-introduces a second source of truth; the Goose-baseline keeps one tool owning the schema.
- **Do nothing / keep replaying 543:** the status quo. Keeps the init-name smell and a growing replay cost; acceptable short-term, but the smell compounds with every future rename.

## Risks / open questions
- **`pg_dump` fidelity** for RLS, default privileges, SECDEF `search_path`, and function/object **ownership** — must be audited; the baseline likely needs hand-adjustment on top of the raw dump (ownership `ALTER`s, grant re-assertion) to be `migration_role`-runnable and match the owner map.
- **Version-stamping prod** is a one-time irreversible ops step — needs its own mini-runbook + a dry-run on a prod clone.
- **`AllowMissing` + baseline** interaction — confirm Goose doesn't try to run archived migrations it still finds a version gap for; test on a clone.
- **Cutoff choice** — baseline at the current HEAD (post-identity-merge) so the whole rename track collapses into the baseline and the init scripts can finally name final schemas.

## Sequencing
1. This plan + review. ✅
2. Build the baseline + the equivalence gate (D) in a branch; prove DB-A == DB-B. ✅ (#1250)
3. Make the replay paths baseline-ready (bootstrap roles+extensions in gen-sqlc-schema + the test template). ✅ (branch `feat/baseline-cutover`)
4. **Build the reference-data seeders (Option 2):** ✅ **DONE.** All 8 domains shipped + proven (permissions, plans, schedule_definitions, country_profiles, workflow_definitions, role_catalog, system_tenant, document_templates — see "Implementation status"), loaders + `SeedReferenceData` wired after `goose up`, and the equivalence harness extended with the reference-row check (`scripts/ops/baseline-build-and-verify.sh` now seeds DB-BASE via `cmd/seed-reference` and diffs its reference-row inventory against DB-REF — **✅ EQUIVALENT** on both axes). Reference files are canonical (extracted from a fresh migration replay). Demo seed stays dev-only (no demo seeder, per decision).
5. Consolidate the init scripts (C). 🔶 **PARTIAL** — CI/testcontainers + `make sqlc-schema` bootstrap in-code (`testbed.go`, `cmd/seed-reference`, `gen-sqlc-schema.sh`); real-env bootstrap documented in the cutover runbook. **Remaining:** `scripts/docker-init/01-infrastructure.sql` still creates schemas the old way (and isn't mounted by `docker-compose.dev.yml`), so a FRESH dev reset has no automated roles/ext/membership bootstrap before the baseline — tracked in `docs/BACKLOG.md`. Existing envs unaffected.
6. Version-stamp dev → staging → prod (B), each after a clone dry-run. ✅ **DONE** (2026-11-05) — all three stamped (`20261103201816`) + hygiene applied; verified.
7. Archive the 543 + ship the baseline; flip CI/testcontainers to the baseline path. ✅ **DONE** (#1254 merged + deployed to all envs; CI/testbed replay the baseline automatically). First post-baseline tail migration shipped (#1255).

> **✅ Cutover complete** (2026-11-05): executed + verified on dev, staging, and prod; the baseline+tail flow is proven live. Only the fresh-env-bootstrap consolidation (step 5) remains, and it affects brand-new envs only.

See also: [schema-rename-execution-runbook.md](./schema-rename-execution-runbook.md) · [schema-restructuring-and-audit.md](./schema-restructuring-and-audit.md).
