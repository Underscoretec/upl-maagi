# MAAGI Backend — Database Schema: Analysis & Recommendations

Scope: the PostgreSQL schema, its migration strategy, multi-tenant isolation model, and data-type
choices. Grounded in direct inspection of `internal/infrastructure/database/migrations/` (438
`.sql` files) and the generated `internal/infrastructure/database/sqlc/schema.sql` (23,945 lines).
Companion to [architecture-overview.md](./architecture-overview.md) and
[critical-analysis.md](./critical-analysis.md).

---

## 1. Overview

- **Engine:** PostgreSQL 17, a single logical database.
- **Extensions:** `uuid-ossp` (UUID PKs) and `btree_gin`.
- **Layout:** **schema-per-module** — 22 PostgreSQL schemas isolate each module's tables.
- **Migrations:** [goose](https://github.com/pressly/goose), embedded in the binary and run at
  startup (`cmd/api/main.go`) with `AllowMissing: true` (out-of-order application permitted).
- **Access layer:** GORM + `sqlc` (generated from `schema.sql`), both over `pgx/v5`.
- **Isolation:** PostgreSQL **Row-Level Security (RLS)** enforced through a non-superuser role.

### The 22 schemas
`app` (RLS helper functions), `auth`, `user_management`, `tenant`, `property`, `owner`,
`financial`, `rental`, `maintenance`, `tax`, `files`, `audit_management`, `messaging`,
`documents_management`, `import_management`, `reporting`, `health_management`, `notifications`,
`engagement`, `sales`, `ocr`, and `jobs` (River background-job queue).

> **Identity schema group.** `auth`, `user_management`, and `tenant` together form the identity /
> IAM domain. If the code is consolidated into an `identity` module
> (see [codebase-reorganization.md §9](../codebase-reorganization.md)), these **three schemas
> should remain separate as-is** — a Go module boundary is not a database-schema boundary. Merging
> or renaming them would rewrite 45 RLS-enabling migrations, 34+ policies, and 67
> `SECURITY DEFINER` functions that reference them by name, for no functional gain. Document them
> as a group; do not merge them.

### Custom ENUM types (examples)
`property.property_type`, `property.property_status`, `financial.transaction_type`,
`rental.lease_status`. Several later migrations `ALTER TYPE ... ADD VALUE` to extend these
(e.g. adding property statuses, prospect statuses, tax-installment statuses).

---

## 2. Multi-tenant isolation (RLS) — the schema's defining feature

This is the strongest and most important part of the data layer.

- **Non-superuser role.** The app connects as `maagi_app`
  (`LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE`) so RLS is *not* bypassed (RLS is skipped for
  superusers and table owners). A dev password is set in-migration and overridden in production.
  Additional roles exist: `app_user`, `app_readonly`, and a dedicated **migration role** that owns
  the tables (ownership transfer migration), so the runtime role is neither superuser nor owner.
- **Session context.** `public.set_tenant_context(tenant_id, user_role)` sets transaction-local
  GUCs `app.current_tenant_id` / `app.current_user_role` (via `set_config(..., true)`).
  `clear_tenant_context()` resets them.
- **Centralized helpers.** `app.current_tenant()` and `app.current_user_role()` (both
  `STABLE SECURITY DEFINER`, `SET search_path = pg_catalog`) are referenced by **34+ RLS
  policies**, replacing repeated inline `current_setting(...)::uuid` expressions. Platform-admin
  bypass is centralized in `tenant.is_platform_admin()`.
- **Phased rollout.** RLS was enabled in **waves** to de-risk a live cutover:
  - wave1 (`20260318000001`): owner, financial, documents
  - wave2 (`20260318000002`): rental, messaging
  - wave3 (`20260318000003`): auth, tax, health
  - wave4 (`20260318000004`): `FORCE ROW LEVEL SECURITY` + policy migration to helpers
  In total, **45 migration files** contain `ENABLE ROW LEVEL SECURITY`.
- **Least-privilege hardening over time.** A `manual/` migration
  (`revoke_app_user_ledger_writes`) revokes the app role's direct write access to the ledger
  (enforcing an append-only ledger through functions), and
  `revoke_direct_maagi_app_table_access` pushes some access through `SECURITY DEFINER` functions.
- **Pre-auth carve-outs.** Login/registration run before tenant context exists, so **67
  `SECURITY DEFINER` function definitions** across migrations provide RLS-bypassing lookups
  (`find_user_auth_context`, `session_lookup_bypass_rls`, `add_tenant_name_lookup_function`,
  activation/invitation token lookups, etc.), plus the RLS helper functions above.

**Assessment:** database-enforced tenant isolation with a phased rollout and least-privilege
hardening is excellent practice — well beyond app-only tenant checks. The main risks are the
breadth of the `SECURITY DEFINER` surface (§4) and RLS's per-request transaction cost
(see critical-analysis P2).

---

## 3. Data-type conventions

- **Primary keys:** UUID (`uuid-ossp`).
- **Money:** the domain models `Money{Amount int64 (minor units), Currency string}`. In the DB
  this is **mid-migration**:
  - Newer tables store it as a single **JSONB** column. `20260317000003_convert_money_to_jsonb.sql`
    (17 KB) and `20260519180000_change_transaction_amount_to_jsonb.sql` convert legacy columns.
  - Legacy tables still split it into `*_amount BIGINT` + `*_currency CHAR(3)`, kept in sync by
    GORM hooks and, in some cases, DB triggers (`paid_amount_trigger*`).
  So a given money field may be JSONB **or** split columns depending on the table's age.
- **Optimistic locking:** `version` columns on aggregate roots
  (`add_version_columns_to_aggregate_roots`).
- **Soft deletes:** `deleted_at` / status enums with partial unique indexes to allow re-use of a
  key after soft delete (`fix_unique_constraints_for_soft_delete`).
- **Audit partitioning:** `audit_management` uses monthly time-range partitions
  (`add_audit_partitions_2026`).

---

## 4. Issues observed

### D1 — Migration history shows heavy schema drift/repair *(most telling signal)*
Among 438 migrations there is a large population of corrective migrations:
`fix_*` (e.g. `fix_maintenance_columns`, `fix_invoice_amount_columns`,
`fix_tax_installments_columns`), `align_*` (`align_invoices_with_domain`,
`align_payments_with_domain`), and dozens of `backfill_*`. There is even a
`temp_remove_constraint` and an `add_missing_*` family. This indicates the schema was frequently
reshaped *after* tables shipped — normal for a fast product, but it accumulates into a migration
history that is hard to reason about and slow to replay from scratch.

### D2 — Money representation is not uniform
JSONB vs split-column money (D-types above) means aggregation queries must handle both forms
(the reporting aggregators already special-case JSONB amounts, per `design/reporting.md`). JSONB
money is also harder to index and `SUM()` efficiently than a typed column.

### D3 — Seed data mixed into schema migrations
Large seed migrations live alongside DDL — e.g. `seed_default_document_templates.sql` is **335
KB**, plus many `seed_*` (regulatory profiles, workflow definitions, fee catalogs, payment
methods, demo users). Mixing environment/reference data with structural DDL makes migrations
heavy, environment-specific, and slow, and couples "schema shape" to "seeded content."

### D4 — `AllowMissing: true` (out-of-order migrations)
Startup runs goose with out-of-order application allowed. This is pragmatic for parallel branches
but weakens the guarantee that every environment converges to an identical, ordered schema; two
environments could reach different intermediate states.

### D5 — Startup-time migration on the serving path
The API binary runs migrations at boot (unless `SKIP_STARTUP_MIGRATION=true`). A long or failed
migration blocks startup, and multiple instances booting together can race (goose locks help, but
this couples deploy to schema change).

### D6 — Large `SECURITY DEFINER` surface
67 `SECURITY DEFINER` function definitions is a lot of privileged, RLS-bypassing code. Each is a
potential escalation path if `search_path` isn't pinned or inputs aren't validated. (Recent
migrations like `harden_audit_securitydefiner_search_path` and
`audit_searchpath_align_to_convention` show the team is aware and hardening — good, but the
surface remains broad.)

### D7 — Generated `schema.sql` is enormous (24k lines)
The single sqlc schema file is 803 KB. It's generated, but it's a signal of table sprawl and makes
manual schema review impractical without tooling.

### D8 — Transitional dual columns
`add_alt_b_transaction_fields` and similar add parallel columns for the in-flight ledger "Alt-B"
migration, so some tables carry both old and new fields simultaneously (mirrors the code-level
dual paths in `design/financial.md`).

---

## 5. Recommendations

### R1 — Finish the money-type migration and standardize on ONE representation
Complete the move to a single money representation everywhere. For heavy-aggregation tables prefer
typed columns (`amount_minor BIGINT NOT NULL`, `currency CHAR(3) NOT NULL`) which index/`SUM`
cheaply; if JSONB is kept for flexibility, add generated columns + indexes for the amount/currency
so reports don't scan JSONB. Then delete the GORM-hook/trigger sync code (D2).

### R2 — Separate reference/seed data from schema migrations
Move seed/reference data (document templates, regulatory profiles, fee catalogs, payment methods,
demo data) out of goose DDL migrations into a separate, idempotent, environment-aware seeding
step (e.g. a `cmd/seed` tool or data-only migrations clearly namespaced). Keeps structural
migrations small and fast (D3).

### R3 — Consider a squash/baseline of the migration history
Once the schema stabilizes, generate a single baseline migration representing current state and
archive the historical `fix_*`/`align_*`/`backfill_*` chain. New environments then apply one
baseline + recent deltas instead of replaying 438 files (addresses D1/D7). Keep the archived
history for reference.

### R4 — Decouple migrations from application startup
Run migrations as an explicit, gated deploy step (a Kubernetes/CI job or `./api migrate up`)
rather than on every boot. Keep `SKIP_STARTUP_MIGRATION=true` as the production default so the
serving binary never blocks on DDL and instances don't race (D5).

### R5 — Tighten and inventory `SECURITY DEFINER` functions
Maintain a catalog of every `SECURITY DEFINER` function with its justification; require
`SET search_path` on all of them (continue the audit-hardening pattern); add a
migration-lint/test that fails if a new `SECURITY DEFINER` function omits a pinned `search_path`
(addresses D6, and ties to critical-analysis S5).

### R6 — Reconsider out-of-order migrations for release branches
Prefer strictly-ordered migrations on the main line; reserve `AllowMissing` for controlled cases.
Add a CI check that a fresh DB migrates cleanly end-to-end and matches `schema.sql` (guards D4).

### R7 — Add index-coverage guardrails on hot paths
Several targeted index migrations already exist (`index_rent_payments_tenant_period`,
`index_invoices_lease_role_period`, `outbox_performance_indexes`, `add_vendor_kind_filter_indexes`).
Extend this: ensure every RLS-filtered hot table has an index leading with `tenant_id`, and back
search columns with `pg_trgm`/GIN or generated `tsvector` (see critical-analysis P1). Enable
`pg_stat_statements` and add slow-query alerts.

### R8 — Retire transitional dual columns after the Alt-B cutover
Once the invoice-mode ledger is the sole feeder, drop the parallel `alt_b_*` columns and any
legacy money columns so tables carry a single source of truth (D8).

### R9 — Keep the RLS model; document it as the canonical isolation contract
The wave-based RLS rollout and helper-function centralization are strengths. Write a short
"tenant isolation contract" doc: every tenant-scoped table MUST have RLS enabled + a policy using
`app.current_tenant()`, and add a test that asserts no tenant-scoped table is missing a policy.

---

## 6. Quick reference — where to look

| Concern | File(s) |
|---|---|
| Schemas, extensions, base ENUMs | `migrations/20250828120000_infrastructure.sql` |
| RLS enablement (initial) | `migrations/20260201160000_enable_rls_tenant_isolation.sql` |
| RLS waves | `migrations/20260318000001..4_rls_wave*.sql` |
| RLS helper functions | `migrations/20260312000001_create_app_helper_functions.sql` |
| App roles & ownership | `migrations/20260312000002_create_app_user_role.sql`, `..._create_app_readonly_role.sql`, `20260614231327_create_migration_role_and_transfer_ownership.sql` |
| Money → JSONB | `migrations/20260317000003_convert_money_to_jsonb.sql`, `20260519180000_change_transaction_amount_to_jsonb.sql` |
| Append-only ledger enforcement | `migrations/manual/20260520000001_revoke_app_user_ledger_writes.sql`, `20260312000005_revoke_direct_maagi_app_table_access.sql` |
| Generated schema (sqlc) | `internal/infrastructure/database/sqlc/schema.sql` |
| Goose runner | `internal/infrastructure/database/goose_migrator.go`, `goose_startup.go` |
