# Schema Restructuring & Audit

A one-time cleanup of the PostgreSQL schema layout for long-term maintainability, done **now while
pre-full-prod** (deferring only raises the blast radius). Covers the naming-consistency pass, a few
misplaced tables, the new **`config`** schema (which also homes the L0→L3 config ladder and the
subscription plans — see [subscription-plans-and-plan-scoped-roles.md](../../user/subscription-plans-and-plan-scoped-roles.md)),
and the sequencing to land it safely.

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-10-26 | Initial audit + target map: `files`→`storage`, `auth`+`user_management`→`identity`, drop `_management` suffixes, introduce `config` schema (platform/country/tenant/entity config + plans), move `tax.country_configs`→`config.country_profiles` and `tenant.tenant_settings`→`config.tenant_config`, drop dead backup tables. |
| 0.6 | 2026-11-02 | **Reversal:** `import_management.import_jobs` **stays in `import`** (not moved to `jobs`) — the move added a dual-target codemod + a cross-schema FK for no gain; `import_jobs` is a domain table, `jobs` is River infra. `import_management`→`import` is a clean uniform rename. |
| 0.5 | 2026-11-02 | **Readiness + execution runbook written** (config half shipped; renames pending). Code-verified blast-radius inventory, the repeatable per-rename recipe, per-schema order (lowest-ref first, `identity` merge last), and verification — see [schema-rename-execution-runbook.md](./schema-rename-execution-runbook.md). Confirmed: `migration_role` owns all target schemas (in-band renames viable); `password_reset_tokens` `auth` copy is DEAD (no collision survives); app pins no connection `search_path` (every ref is schema-qualified → codemod is the work); frontend clean. |
| 0.4 | 2026-10-26 | Answer review: **renames are in-band `migration_role` Goose migrations** (migration_role **owns** the schemas + has CREATE-on-db — verified), not out-of-band superuser; this makes **fresh bootstraps deterministic** (the "future Goose migrations work" guarantee) — only prereq is the tracked CREATE-on-db grant on prod. Added **scripted podman/docker `backup`+`verify` helper**. Added **scattered audit-tables** analysis (verdict: leave domain audit trails; only the `_management`→`audit` rename). Revised R4 accordingly. |
| 0.3 | 2026-10-26 | Review: **outbox/inbox stay in `messaging`** (NATS infra); only `import_management.import_jobs`→`jobs` confirmed (scheduler tables deferred to the audit). Added the **full table-by-table audit** (flagged candidates incl. the sales/property split, numbering/workflow tables, template/settings tables, dead backups). Added **R6** (indexes/FKs/sequences/triggers are preserved on rename/move; only source SQL breaks) and an **Execution runbook** with the superuser steps + the pre-step **DB dump**. Dropped `plan_translations` (i18n is FE-owned). |
| 0.2 | 2026-10-26 | Review: **keep existing names** on move (`country_configs`, `tenant_settings` — no rename churn); also move `tenant.{tenant_settings_versions, regulatory_profiles, regulatory_profile_versions}` into `config`. Add a **`jobs` consolidation** (move generic `messaging.{event_outbox, schedule_definitions, schedule_execution_history, tenant_schedules}`; domain schedules stay). **Deepened Risks & Collisions** (R1 `password_reset_tokens` — only shared name; R2 reference sweep incl. SECURITY DEFINER `search_path`; R3 blue/green overlap + transitional views; R4 Goose/superuser; R5 dead-table cleanup) and updated sequencing. Kept the full-audit note. |

---

## Audit — current schemas (24)

| Schema | Tables | Note |
|---|---|---|
| financial | 37 | consistent |
| rental | 26 | consistent |
| owner | 24 | consistent |
| **user_management** | 24 | `_management` suffix; → **identity** (merge with auth) |
| **audit_management** | 19 | `_management` suffix → **audit** |
| tax | 14 | holds **`country_configs`** (cross-cutting, misplaced → `config.country_profiles`) |
| **auth** | 11 | → **identity** (merge with user_management) |
| messaging | 11 | consistent |
| tenant | 11 | holds **`tenant_settings`** (generic config → `config.tenant_config`) |
| property | 10 | consistent |
| **documents_management** | 7 | `_management` suffix → **documents** |
| reporting | 7 | consistent |
| **health_management** | 6 | `_management` suffix → **health** |
| jobs | 5 | consistent (River) |
| maintenance | 4 | consistent |
| sales | 4 | consistent |
| **import_management** | 2 | `_management` suffix → **import** |
| notifications | 2 | consistent |
| ocr | 2 | consistent |
| engagement | 1 | consistent |
| **files** | 1 | singular/odd → **storage** |
| task | 1 | consistent |

### Inconsistencies found
1. **`_management` suffix on 5 schemas only** — `audit_management`, `documents_management`,
   `health_management`, `import_management`, `user_management`; the other 19 have no suffix. Drop it.
2. **`files` schema** (1 table) — rename to **`storage`** (matches the storage-service domain; room
   for future buckets/metadata tables).
3. **`auth` + `user_management` are one domain split in two** — merge into **`identity`**.
   ⚠ **Collision:** both define `password_reset_tokens` — consolidate to one on merge (keep
   `identity.password_reset_tokens`; migrate/drop the duplicate; verify which the code uses).
4. **Misplaced config tables** — `tax.country_configs` (country packs are cross-cutting, not tax) and
   `tenant.tenant_settings` (generic per-tenant config) belong in the new **`config`** schema.
5. **Dead/backup tables** in `user_management` — `users_dedup_backup`, `users_usertype_backup` —
   drop (verify no references first).
6. **`import_management.import_jobs`** — a generic job queue → `jobs` (confirmed).

### Full table-by-table audit — flagged candidates
A pass over **all ~200 tables** (every `schema.table`) vs. its ideal schema was done; the bulk sit
correctly in their domain schema. The **flagged** candidates (everything not listed here was reviewed
and fits):

| Table(s) | Today | Proposed | Confidence / note |
|---|---|---|---|
| `country_configs` | `tax` | `config` | High — country packs are cross-cutting, not tax |
| `tenant_settings` (+ `_versions`) | `tenant` | `config` | High — generic per-tenant config (L2) |
| `regulatory_profiles` (+ `_versions`) | `tenant` | `config` | High — regulatory *config*; confirm country- vs tenant-scoped (sets RLS) |
| `numbering_schemes`, `numbering_sequence_counters`, `lease_numbering_schemes`, `lease_sequence_counters` | `tenant` | `config` (candidate) | Medium — numbering is cross-cutting config; or a `numbering` schema |
| `workflow_definitions` | `tenant` | `config` (candidate) | Medium — workflow config |
| `import_jobs` | `import_management` | `jobs` | High (confirmed) |
| `schedule_definitions`, `schedule_execution_history`, `tenant_schedules` | `messaging` | `jobs` (candidate) | Medium — scheduler engine; **deferred** (sit beside the NATS outbox) |
| `invoice_html_templates` | `financial` | `documents` (candidate) | Medium — a document template beside `documents.templates` |
| `brand_settings`, `document_automation_settings` | `documents_management` | `config` (candidate) | Low/Medium — tenant branding/doc *settings* |
| **Sales/property split** — `property.{sales_listings, sales_offers}` vs `sales.{listings, offers, viewings, transactions}` | `property` + `sales` | consolidate | **Drift** — sales concern split across two schemas; decide one owner (likely `sales` owns sales, `property` owns rentals) |
| `users_dedup_backup`, `users_usertype_backup` | `user_management` | **drop** | High — dead backups |

**Stays put (reviewed):** `event_outbox`/`event_inbox` (messaging/NATS), all domain schedules, the
`audit_events_YYYY_MM` partitions (with their parent), all `v_*`/`*_view` views, and every
domain-core table in `financial`/`rental`/`owner`/`property`/`maintenance`/`tax`/`sales`.

> The **sales/property split** is the one finding that's a *consolidation* (not a move) and deserves
> its own mini-design — it's drift, not just placement. Flagged for the workstream, not resolved here.

### Scattered audit/log tables → consolidate into `audit`? (verdict: mostly no)
Audit-ish tables live outside the `audit` schema: `owner.encryption_audit`, `property.property_code_audit`,
`user_management.{role_audit_log, cross_tenant_audit_log, user_activities}`, `owner.owner_activities`.
Worth moving them into `audit`?

- **Verdict: leave them.** These are **domain audit trails** with **domain FKs** (e.g. `role_audit_log`→
  roles, `property_code_audit`→properties). Moving them to `audit` creates **cross-schema FKs** and
  couples `audit` to every domain for little gain — the platform-wide cross-cutting audit already lives
  in **`audit.audit_events`** (the central log). Keep domain audit beside its domain.
- **Definitely stay — not audit at all:** the domain `*_events` (`rental.{lease_party_events, move_events,
  prospect_lifecycle_events, rent_payment_events}`) are **event-sourcing/domain history**, not audit.
- **Possible exceptions** (low priority): `owner.encryption_audit` and `property.property_code_audit` are
  thin, cross-cutting-ish logs with few FKs — *candidates* if we later want all security/audit trails in
  one schema, but not worth the churn now.

Net: the only audit-schema action is the `_management`→`audit` **rename**; no table consolidation.

## Target map

### Renames (drop `_management`, fix odd names)
| From | To |
|---|---|
| `user_management` + `auth` | **`identity`** (merge) |
| `audit_management` | `audit` |
| `documents_management` | `documents` |
| `health_management` | `health` |
| `import_management` | `import` |
| `files` | `storage` |

### New — `config` schema (L0→L3 ladder + plans in one place)
**Keep existing table names where they already exist** (per review — avoid rename churn on top of the
schema move): `country_configs` and `tenant_settings` move as-is rather than being renamed to
`country_profiles`/`tenant_config`.

| Table | Description | RLS |
|---|---|---|
| `platform_config` | Global platform settings (key/value) — **L0** (new; today L0 is Go constants) | ✗ |
| `country_configs` | Per-country defaults (currency, date format, VAT, timezone) — **L1** (moved from `tax.country_configs`, name kept) | ✗ |
| `tenant_settings` | Per-tenant config overrides — **L2** (moved from `tenant.tenant_settings`, name kept) | ✓ |
| `tenant_settings_versions` | History of `tenant_settings` (moved from `tenant`) | ✓ |
| `regulatory_profiles` | Regulatory/compliance config (moved from `tenant`) | ✗ |
| `regulatory_profile_versions` | History of `regulatory_profiles` (moved from `tenant`) | ✗ |
| `entity_config` | Per-entity config (e.g. per-property/-lease settings) — **L3** (new) | ✗ |
| `plans` | Subscription plans with features/pricing (no name/desc — FE i18n by code) | ✗ |
| `plan_quotas` | Flexible caps (`quota_key`→`limit_value`) | ✗ |
| `plan_modules` | Per-plan module/capability toggles | ✗ |
| `plan_default_roles` | Baseline roles a plan provisions (optional — see plans doc) | ✗ |

This folds the config-resolution ladder (today: L0 Go constants, L1 `tax.country_configs`, L2
`tenant.tenant_settings`, L3 on the lease) into **first-class `config.*` tables**, and gives the
subscription plans a natural home alongside the config they govern. The resolvers
(`internal/modules/tenant/application/resolvers/*`) repoint from the old sources to `config.*`.

**Moves into `config` (from their current schema):** `tax.country_configs`,
`tenant.{tenant_settings, tenant_settings_versions, regulatory_profiles, regulatory_profile_versions}`.
`regulatory_profiles` are regulatory *configuration*, not tenant-core, so they belong with the config
ladder (confirm whether they're country- or tenant-scoped during the move — sets their RLS).

### Also — into the `jobs` schema
> **REVERSED (2026-11-02):** `import_management.import_jobs` **stays in `import`** (rides the `import_management`→`import` rename). Moving it to `jobs` added a dual-target codemod + a cross-schema FK (`import_skipped_rows.job_id`) for no real gain — `import_jobs` is a domain import-tracking table, not River/generic background-job infra. The `jobs` schema keeps only the River tables. See [schema-rename-execution-runbook.md](./schema-rename-execution-runbook.md) Rev 0.2.

~~The `jobs` schema today holds only River tables (`river_*`). Confirmed move:~~

| ~~Table (today)~~ | ~~→~~ | ~~Note~~ |
|---|---|---|
| ~~`import_management.import_jobs`~~ | ~~`jobs.import_jobs`~~ | ~~generic job queue~~ — **reversed, stays in `import`** |

**Stays put (corrected from v0.1):**
- **`messaging.event_outbox` + `event_inbox` STAY in `messaging`** — they are the **NATS messaging
  infrastructure** (transactional outbox/inbox for event delivery), not generic job infra.
- **Domain schedules stay** in their domain schemas — `financial.recurring_*_schedules`,
  `maintenance.preventive_schedules`, `owner.payment_schedules`, `tax.tax_payment_schedules`,
  `rental.bulk_import_jobs`, `ocr.ocr_jobs`.
- **`messaging.{schedule_definitions, schedule_execution_history, tenant_schedules}`** — the universal
  scheduler engine: **candidates** for `jobs`, but **deferred to the full audit decision** (they sit
  beside the NATS outbox today; moving them is a judgment call, not asserted here).

### RLS
- `config.tenant_settings` (+ `_versions`) is **tenant-scoped** → forced RLS (`app.current_tenant()` +
  FORCE), as `tenant.tenant_settings` is today.
- All other `config.*` (platform/country/entity/regulatory/plans/plan_*) are **global reference** →
  **no per-tenant RLS**; `SELECT` to `app_user`, writes to `migration_role` + platform-admin.
  (`entity_config`/`regulatory_profiles` are global because the entity/country id is the key; if either
  later needs tenant isolation, add RLS then — confirm `regulatory_profiles`' scoping on move.)
- `identity.*` keeps the existing per-table RLS from `user_management`/`auth` after the merge.
- `jobs.*` (moved scheduler tables) keep whatever RLS they have today (`tenant_schedules` is
  tenant-scoped — preserve its policy on move).

## Risks, collisions & mitigations

`ALTER SCHEMA … RENAME TO …`, `ALTER TABLE … SET SCHEMA …`, and `CREATE SCHEMA` are instant catalog
ops (no data copy) and FKs/indexes/sequences follow the object by OID — **but a rename/move is not
backward-compatible at the reference layer**, which is where the large blast radius lives.

### R1 — The `password_reset_tokens` collision (the merge's sharp edge)
`auth` **and** `user_management` each define `password_reset_tokens`. Merging both into `identity`
makes them collide on the same `identity.password_reset_tokens` name. Steps + risks:
- **Determine the live one:** grep the code for which schema's table is actually written/read
  (`auth.password_reset_tokens` vs `user_management.password_reset_tokens`). The other is likely dead.
- **If both are live** (different flows): merge the data into one table (reconcile columns; may differ),
  or keep two **distinct** names in `identity` (e.g. `password_reset_tokens` + `legacy_password_reset_tokens`)
  until the dead path is retired. Do **not** silently drop either before confirming zero reads.
- **FK + code repoint:** any FK or query referencing the old schema-qualified name must move in the
  same change. Risk: a missed reference 500s at runtime (not at compile time, for raw SQL).
- This collision is the single blocking reason to do the `identity` merge **last**, as its own PR.

> Checked: `password_reset_tokens` is the **only** name shared between `auth` and `user_management`;
> all other tables are distinct, so the merge has exactly one name collision.

### R2 — Reference sweep (the bulk of the work; silent at compile time for raw SQL)
Every schema-qualified reference must change **atomically with the rename/move**, or it breaks:
- **sqlc** — `infrastructure/sqlc/queries/*.sql` + `schema.sql`, then `make sqlc-gen` to regenerate
  (generated Go embeds schema-qualified names). Compile catches sqlc-generated call sites; it does
  **not** catch raw SQL strings.
- **Raw SQL in repositories** + **Go string literals** (e.g. `"user_management.users"`) — **not**
  compile-checked; a miss fails only at runtime. Grep is the safety net.
- **RLS policies** — recreated against the new schema (policies are per-table, survive a rename, but
  any policy body referencing a schema-qualified object must update).
- **SECURITY DEFINER functions** — the `app.*` helpers (`app.current_tenant()`, role loaders) and any
  function with a pinned `search_path` or schema-qualified body. A stale `search_path` silently
  resolves to the wrong/nonexistent schema → RLS bypass or errors. High-severity if missed.
- **GRANTs + `ALTER DEFAULT PRIVILEGES`** — per-schema; re-establish for `app_user`/`migration_role`
  on the new schema or new tenants lose access.
- **Views / materialized views**, **triggers**, and **cross-schema FKs** that name the schema.
- **Connection `search_path`**, **Grafana/monitoring queries**, **backup/restore scripts**,
  **blue/green deploy configs**.

### R3 — Blue/green overlap window (the deploy-time trap)
Prod runs **blue/green** (`maagi-api-blue`/`-green`): during a deploy, **old and new code run
concurrently** against **one database**. A bare rename makes the DB match only the new code → the old
(still-serving) instance breaks mid-deploy. Mitigations (pick per step):
- **Transitional view/alias:** after moving `x.t`→`y.t`, create `CREATE VIEW x.t AS SELECT * FROM y.t`
  (updatable view or rule) so old code keeps working through the overlap; drop the view in the next
  release once no instance references the old name. Lowest-risk for high-reference schemas.
- **Two-release dance:** release 1 adds the new schema + dual-writes/reads or views; release 2 removes
  the old. More work, zero-downtime.
- **Maintenance window:** acceptable for the low-reference schemas (`files`, `import`, `health`) where
  a brief window is cheaper than view scaffolding.

### R4 — Goose history + privileges (resolved: in-band is possible)
- **Goose history is append-only** — never rewrite old migrations; add **forward** rename/move
  migrations.
- **Correction:** `ALTER SCHEMA RENAME` / `SET SCHEMA` / `CREATE SCHEMA` require **owner +
  `CREATE`-on-database**, *not* superuser. `migration_role` **owns the schemas** (Phase-5) and has
  `CREATE`-on-db, so these run as **normal `migration_role` Goose migrations** and **pass**
  `TestMigrationsAfterPhaseOneAreMigrationRoleRunnable` (owner op, not `public`). See §Execution.
- The only residual risk is an env where the `CREATE`-on-database grant is missing — the tracked
  Tier-1 ops item; confirm on prod before the first rename migration.

### R5 — Dead-table cleanup
`user_management.users_dedup_backup` / `users_usertype_backup` — confirm zero references (code + FKs +
views) before dropping; they're backups, so also confirm they're captured in a real backup first.

### R6 — Indexes, FKs, sequences, triggers (what's preserved vs. what breaks)
`ALTER SCHEMA … RENAME` and `ALTER TABLE … SET SCHEMA` are **metadata-only** and the dependent objects
**follow the table/schema automatically**:
- **Indexes, PK/UNIQUE/CHECK constraints, triggers, sequences (incl. `SERIAL`/identity), and defaults**
  move with the table; their (unqualified) names are unchanged — no action needed.
- **Foreign keys follow by OID**, including **cross-schema FKs** pointing *into* a moved/renamed table
  (e.g. an FK from `rental.*` into `tenant.tenant_settings` stays valid after it becomes
  `config.tenant_settings`) — Postgres updates the catalog reference transparently.
- **Partitioned tables** (`audit_events_YYYY_MM`) move with their parent only if the parent is moved;
  move the parent, partitions follow.

**What does break** is purely the **source-of-truth SQL** that *names* the schema: the sqlc
`schema.sql`, FK/index DDL in future migrations, and any raw SQL — those must be updated to the new
schema (R2). The live DB objects themselves are fine. **Caveat:** a cross-schema FK means two schemas
must move in a compatible order (or within one migration) so the referenced table exists when the
referencing FK is (re)validated — sequence dependent pairs together.

## Execution — in-band Goose migrations (preferred), not out-of-band superuser

**Correction to the earlier "out-of-band superuser" framing.** `migration_role` **already owns every
schema** (verified: `auth`, `files`, `tax`, `tenant`, `user_management`, `messaging`,
`import_management` → owner `migration_role`, from the Phase-5 ownership transfer) **and holds
`CREATE` on the database**. In Postgres, `ALTER SCHEMA … RENAME`, `ALTER TABLE … SET SCHEMA`, and
`CREATE SCHEMA` need **owner + `CREATE`-on-database**, *not* superuser. So the renames/moves are
**normal forward Goose migrations run by `migration_role`** — no out-of-band step.

### This is how we guarantee future Goose migrations work without a hitch
- The rename/move is a **deterministic forward migration** in the embedded sequence. A **fresh
  bootstrap** (new env, dev-volume recreation, DR) replays the full sequence and ends on the **new**
  names — there's no "out-of-band rename" that a fresh DB could miss (the drift trap). Old historical
  migrations keep creating old names; the later rename migration transforms them, in order, every time.
- It **passes `TestMigrationsAfterPhaseOneAreMigrationRoleRunnable`** — the op is an owner action, not
  superuser, and writes to its own schema, not `public`.
- **Sole prerequisite:** `GRANT CREATE ON DATABASE … TO migration_role` must be present on the target
  env. It is on dev (verified) and is the already-tracked Tier-1 ops item for prod — confirm it before
  running the first rename migration in prod (otherwise `CREATE SCHEMA`/rename fails there). Dev/CI run
  migrations as superuser, so they're unconditionally fine.
- **Add a guard migration** at the end of each step that asserts the new state
  (`SELECT 1 FROM information_schema.schemata WHERE schema_name='storage'` etc.) so a half-applied env
  fails loudly rather than limping.

### Migration body (migration_role-runnable)
```sql
-- +goose Up   (rename, e.g. files -> storage)
ALTER SCHEMA files RENAME TO storage;
GRANT USAGE ON SCHEMA storage TO app_user;                 -- object grants survive; USAGE re-asserted
ALTER DEFAULT PRIVILEGES IN SCHEMA storage GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO app_user;

-- move, e.g. tax.country_configs -> config.country_configs
CREATE SCHEMA IF NOT EXISTS config;
GRANT USAGE ON SCHEMA config TO app_user;
ALTER TABLE tax.country_configs SET SCHEMA config;          -- indexes/FKs/triggers/sequences follow (R6)
GRANT SELECT, INSERT, UPDATE, DELETE ON config.country_configs TO app_user;

-- transitional compat for the blue/green overlap (R3), dropped in the next release
CREATE SCHEMA IF NOT EXISTS tax;
CREATE VIEW tax.country_configs AS SELECT * FROM config.country_configs;
```
SECURITY DEFINER helpers that pin a `search_path` or schema-qualify a moved object (the `app.*` RLS
helpers) are updated in the **same migration** (`ALTER FUNCTION app.current_tenant() SET search_path =
config, identity, public;` / `CREATE OR REPLACE FUNCTION …`).

### Scripted helpers (Podman + Docker) — backup + verify, repeatable
The migration itself runs on startup; the **backup (step 0)** and **verification** are scripted so the
transition is repeatable across environments. Follows the repo convention that ops scripts target the
**containerized** DB (podman or docker exec), never a host `psql`:

```bash
#!/usr/bin/env bash
# scripts/ops/schema-restructure-helper.sh  (backup | verify)
set -euo pipefail
CTR="$(command -v podman >/dev/null 2>&1 && echo podman || echo docker)"   # prefer podman, fall back to docker
PG="${PG_CONTAINER:-maagi-postgres-dev}"; DB="${DB_NAME:-maagi_db}"; USER="${DB_SUPERUSER:-maagi_user}"
psql() { "$CTR" exec -i "$PG" psql -U "$USER" -d "$DB" "$@"; }

case "${1:?backup|verify}" in
  backup)   # step 0 — schema-scoped logical dump before the migration
    ns="${2:?schema}"; out="backups/pre_${ns}_$(date +%Y%m%d%H%M).dump"; mkdir -p backups
    "$CTR" exec "$PG" pg_dump -U "$USER" -d "$DB" -Fc -n "$ns" > "$out"; echo "dumped -> $out" ;;
  verify)   # post-migration assertions
    ns="${2:?schema}"
    psql -c "SELECT has_schema_privilege('app_user','$ns','USAGE') AS usage;"
    psql -c "SELECT count(*) AS tables FROM information_schema.tables WHERE table_schema='$ns';"
    psql -c "SELECT polname FROM pg_policies WHERE schemaname='$ns';"          # RLS present
    psql -c "SELECT conname, conrelid::regclass FROM pg_constraint WHERE connamespace='$ns'::regnamespace;" ;;
esac
```
(No `chmod` in-repo per convention; invoke via `bash scripts/ops/schema-restructure-helper.sh …`.
`PG_CONTAINER`/`DB_*` env vars override the dev defaults for staging/prod container names, e.g.
`maagi-api-blue`'s DB host.)

**Out-of-band superuser remains only a fallback** if an env lacks the `CREATE`-on-database grant and it
can't be granted — then the rename SQL above is run once by a superuser via the same script
(`DB_SUPERUSER` override), documented like `PHASE5-RUNBOOK.md`.

## Sequencing (safe, incremental)
1. **Lowest-reference first** to build confidence: `files`→`storage`, then `import_management`→`import`,
   `health_management`→`health`, `documents_management`→`documents`, `audit_management`→`audit`.
   (Low enough reference counts that a brief maintenance window may beat view scaffolding — R3.)
2. **`jobs` consolidation**: move the generic scheduler/outbox tables `messaging.{event_outbox,
   schedule_definitions, schedule_execution_history, tenant_schedules}` → `jobs.*` (preserve
   `tenant_schedules`' RLS). Domain schedules stay put.
3. **`config` schema**: create it; move `tax.country_configs`→`config.country_configs` and
   `tenant.{tenant_settings, tenant_settings_versions, regulatory_profiles, regulatory_profile_versions}`
   → `config.*` (names kept; transitional views per R3 during the overlap); add `platform_config`
   /`entity_config`; land `plans` + plan_* here (plans doc).
4. **`identity` merge** last (largest, R1): create `identity`, move `user_management` + `auth` tables in,
   resolve the `password_reset_tokens` collision, drop the dead backup tables (R5), repoint everything.
5. Each step is **one focused PR**: forward `migration_role`-runnable rename/move migration (§Execution)
   + a guard/assert migration + transitional view where the reference count warrants (R3) + codemod of
   references + `sqlc` regen + the `backup`/`verify` script run + full unit/integration lanes green.
   Keep this workstream **separate** from the plans/RBAC feature work so neither blocks the other.

## Effort
- DB ops: trivial per schema (catalog rename/move), superuser-gated.
- Code: **large mechanical sweep** per schema (hundreds of references for the big ones —
  `user_management`/`financial`-adjacent); small for `files`/`import`/`health`.
- Net: high-value, high-breadth, low-algorithmic-risk; best done now, one schema per PR, with a
  reference-count taken per schema before each (e.g. `grep -rn "user_management\." | wc -l`).
