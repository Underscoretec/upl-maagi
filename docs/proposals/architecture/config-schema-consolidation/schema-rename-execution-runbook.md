# Schema rename — readiness and execution runbook

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.6 | 2026-11-02 | **Track COMPLETE** — all 6 steps merged (storage, import, health, documents, audit; identity merge via prep #1244 + merge #1245). Recorded the **identity-merge superuser prereq** (`ALTER FUNCTION public.revoke_expired_cross_tenant_access() OWNER TO migration_role`). **Revised the Final step**: container-init scripts must KEEP replay-start names under the current full-replay model — "final schema names in bootstrap" needs a **migration baseline/squash** first (see [schema-rename-init-and-baseline-plan.md](./schema-rename-init-and-baseline-plan.md)). |
| 0.5 | 2026-11-02 | Per-step execution notes folded in as each rename shipped (steps 1–5); identity merge split into a prep PR (drop dead tables) + the merge PR. |
| 0.4 | 2026-11-02 | Added **Deployment cadence (prod)**: merge per-PR, but batch all renames into ONE prod blue/green cutover at the end (pay the cutover window once); the identity merge gets its own deploy. |
| 0.3 | 2026-11-02 | Execution: **per-PR E2E requirement** (each rename ships a `scripts/ops/smoke-e2e-<schema>-schema.sh` smoke **and** Bruno coverage for the renamed endpoints — step 1 closed the `/files` Bruno gap that would otherwise hide a silent drift). Added the **final-step** re-import/bootstrap-script update (deferred to the end, after all schemas land). |
| 0.2 | 2026-11-02 | Review: **`import_jobs` stays in `import`** (not moved to `jobs`) — removes the dual-target codemod + the cross-schema FK, and keeps the import-domain job table with its domain. `import_management`→`import` is now a clean uniform rename. Supersedes the origin plan's "→ jobs" line. |
| 0.1 | 2026-11-02 | Readiness assessment + execution runbook for the pending schema renames (companion to [schema-restructuring-and-audit.md](./schema-restructuring-and-audit.md), which holds the target map + R1–R6). Concrete blast-radius inventory (code-verified), the repeatable per-rename recipe, per-schema order + specifics, and verification. Preparation only — no migrations written yet. |

## Scope and status

The **config** half of the restructuring is shipped (the `config.*` ladder, `tax.country_configs`→`config.country_profiles`, `tenant_settings`→`config.tenant_settings`). The schema renames/merge below are now **all shipped** (merged to `main`):

| From | To | Kind | Status |
|---|---|---|---|
| `files` | `storage` | rename (+ 4 enum types) | ✅ merged |
| `import_management` | `import` | rename (incl. `import_jobs` — **stays in `import`**, see note) | ✅ merged |
| `health_management` | `health` | rename | ✅ merged |
| `documents_management` | `documents` | rename | ✅ merged (#1242) |
| `audit_management` | `audit` | rename | ✅ merged (#1243) |
| `auth` + `user_management` | `identity` | **merge** (two schemas → one) | ✅ merged — prep #1244 + merge #1245 |

Drops shipped with the identity prep (#1244): `auth.password_reset_tokens` (dead duplicate — resolved the collision) + `user_management.{users_dedup_backup, users_usertype_backup, permissions_category_backup}`.

**Remaining (not schema renames):** the **prod cutover** (batched blue/green for the renames; identity its own deploy) and the **init-approach rework + migration baseline** — see the Final step and [schema-rename-init-and-baseline-plan.md](./schema-rename-init-and-baseline-plan.md).

### Identity-merge prod prerequisite (one-time, superuser, per env)
`public.revoke_expired_cross_tenant_access()` is owned by the bootstrap superuser (created in an early pre-`migration_role` migration), which `migration_role` cannot relocate. Before the identity merge migration runs on any env whose migrations run as `migration_role` (dev, staging, prod):
```sql
ALTER FUNCTION public.revoke_expired_cross_tenant_access() OWNER TO migration_role;
```
The merge migration has a **fail-fast guard** that raises with this exact command if any touched function isn't owner-runnable (it skips superuser runners / CI). Verified needed on dev + staging + prod (exactly this one function). The preflight check query is in the merge PR (#1245).

### Readiness — the mechanics are in place
- **`migration_role` OWNS all seven target schemas** (`20260614231327_create_migration_role_and_transfer_ownership.sql`), and `ALTER SCHEMA … RENAME` / `ALTER TABLE … SET SCHEMA` need only **owner + CREATE-on-database** (not superuser). So every rename is an **in-band, `migration_role`-runnable Goose migration**. The live `config`-schema + `jobs`-move migrations already prove the pattern.
- **One residual prod prereq:** confirm `GRANT CREATE ON DATABASE … TO migration_role` is present on prod (dev has it via `make dev-bootstrap-roles`; prod via the Phase-5 role-parity runbook) before the first rename migration — else a schema-creating/renaming migration fails `permission denied for database`.
- **No connection-level `search_path`** anywhere — the app relies entirely on **schema-qualified names**. Consequence: the blast radius is every schema-qualified reference (raw SQL strings, sqlc `.sql` queries, SECURITY DEFINER bodies + their `SET search_path`). Raw SQL is **silent at compile time** — the codemod is the real work (plan R2).
- **On rename, RLS policies + object grants follow by OID** — no re-grant needed. Only *new* grants/`ALTER DEFAULT PRIVILEGES` in the rename migration, policy/function bodies that schema-qualify, and the `app.*` SECDEF helper bodies (identity) need touching.
- **Frontend is clean** — 0 real DB-schema references (it talks to the API). No FE work.
- **Static guardrail** `internal/architecture/migration_role_runnable_test.go` already passes rename migrations (owner ops, not `public`, no `CREATE EXTENSION`). Do **not** grandfather them.

## Blast-radius inventory (code-verified)

Reference types: **GoSQL** = schema-qualified strings in `.go` (hand-written repos/domain `TableName()` + generated `*.sql.go`); **sqlc** = `.sql` query files that must be hand-edited (gen regenerates); **SECDEF** = SECURITY DEFINER functions (body and/or `SET search_path`); **RLS** = policy migrations; **GRANT** = grant/default-priv migrations; **Migs** = migrations touching the schema.

| Schema → | GoSQL (hand / gen) | sqlc query files | SECDEF | RLS | GRANT | Migs | Key risk |
|---|---|---|---|---|---|---|---|
| `health_management`→`health` | 29 / 0 | **none** | none | 1 | none | 3 | **All raw SQL, no sqlc/compile safety net** — highest silent-breakage per size |
| `files`→`storage` | ~11 real / gen | `file.sql`, `entitlement.sql`, `role_template.sql` | none | 7 | 2 | 22 | grep noise (only `files.files` + `files.tenant_storage_usage` real); **4 enum types** move; `sqlc.yaml` `files.*` enum `db_type` overrides; table lives in the **documents** gen package |
| `import_management`→`import` | 37 | `import_jobs.sql` | none | 4 | 1 | 19 | **clean uniform rename** — `import_management.*`→`import.*` (a single blanket rewrite); `import_jobs` stays put, so no dual-target and no cross-schema FK |
| `audit_management`→`audit` | 23 | `audit.sql`, `authorization_audit.sql` | 3 (names only; bodies use `pg_catalog`) | 2 | 3 | 13 | **partitioned** `audit_events` (+ children); schema used by BOTH the audit and auth modules |
| `documents_management`→`documents` | 76 (mostly gen) | 7 files | none | 8 | 1 | 37 | `sqlc.yaml` documents package **spans documents + files**; largest table set |
| `auth`+`user_management`→`identity` | 96 hand + ~346 gen (um) + auth | 17 (user) + 3 (auth) | ~13 (6 pin `user_management`, 1 pins `auth`, + `app.*` helper bodies) | many (RLS "waves") | 12 | ~40 | **merge, not rename**; `password_reset_tokens` collision; dead backups; `app.*` SECDEF bodies name `user_management` |

**Cross-cutting single points:**
- `internal/infrastructure/database/sqlc/schema.sql` — one snapshot naming **all** schemas; regenerated by `make sqlc-schema` (fresh Goose replay + `pg_dump`). Picks up renames automatically.
- `sqlc.yaml` — edit the `files.*` enum `db_type` overrides → `storage.*`; the `user_management.*` column overrides → `identity.*`; the documents-package comment.
- Multi-schema RLS "wave" migrations (`20260318000002/3/4`, `20260201160000`) touch several targets each — historical DDL, left as-is; only *new* rename migrations matter.
- Scripts naming these schemas: `clear_tenant_data.sh`, `clear_import_data.{sh,sql}`, `reset-production-passwords.sh`, `scripts/docker-init/*.sql`, `scripts/ops/smoke-*.sh`, `upload_owner_statement_template.sh`.

## The repeatable recipe (one PR per schema)

```mermaid
flowchart TD
    A[Forward migration: ALTER SCHEMA rename or SET SCHEMA moves] --> B[Transitional view: old-name view over new schema for blue/green overlap]
    B --> C[Guard migration: assert new schema exists, old gone]
    C --> D[Codemod: rewrite schema-qualified refs in .sql queries, raw-SQL .go, SECDEF bodies/search_path, scripts]
    D --> E[make sqlc-schema then make sqlc-gen]
    E --> F[Update sqlc.yaml overrides if any]
    F --> G[Verify: grep clean, unit, migrate up and down, reset-parity, dev smoke]
```

**Per step, concretely:**
1. **Forward migration** (`migration_role`-runnable): `ALTER SCHEMA <old> RENAME TO <new>;` (rename) or `ALTER TABLE <old>.<t> SET SCHEMA <new>;` (move). Re-assert schema-level `GRANT USAGE`/`ALTER DEFAULT PRIVILEGES` to `app_user`/`app_readonly`/`maagi_app` on the **new** name (object grants follow by OID; schema USAGE is worth re-asserting for clarity).
2. **Transitional view** (blue/green overlap, plan R3): `CREATE SCHEMA IF NOT EXISTS <old>; CREATE VIEW <old>.<t> AS SELECT * FROM <new>.<t>;` so the old slot keeps resolving during the deploy window. Dropped in the **next** release. For low-reference schemas (`files`, `health`, `import`) a brief **maintenance window** may be cheaper than view scaffolding. ⚠ The **identity merge** old slot *writes* to `users`/`sessions`/… — read-only views won't serve writes, so the merge needs either `INSTEAD OF` rules or (recommended) a short maintenance window.
3. **Guard migration:** `DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name='<new>') THEN RAISE EXCEPTION '…'; END IF; END $$;` so a half-applied env fails loudly.
4. **Codemod** (the bulk): rewrite every schema-qualified reference — `.sql` query files, hand-written raw-SQL `.go` + domain `TableName()`, SECDEF function bodies **and** their `SET search_path = pg_catalog, <old>` → `<new>`, and the scripts. Generated `*.sql.go` are NOT hand-edited (regenerated in step 5).
5. **Regenerate sqlc:** `make sqlc-schema` (new `schema.sql`) → `make sqlc-gen`.
6. **Verify** (below). Keep the PR green on unit + the affected integration packages before push.

## Execution order (lowest-reference first, merge last)

1. **`files`→`storage`** — small + bounded. Watch: the 4 in-schema enum types move with the schema; update the `sqlc.yaml` `files.*` enum `db_type` overrides; ignore grep false positives (router vars, JS `files.`); the table is in the documents gen package.
2. **`import_management`→`import`** — a **clean uniform rename**: one `ALTER SCHEMA import_management RENAME TO import` + a blanket codemod `import_management.*`→`import.*` (safe — single target). **Decision (review): `import_jobs` STAYS in `import`** (not moved to `jobs`), which removes the earlier dual-target codemod + the cross-schema `import_skipped_rows.job_id` FK, and keeps the import-domain job table co-located with the rest of the import domain (the `jobs` schema is for River/generic background-job infra, not domain import tracking).
3. **`health_management`→`health`** — no sqlc, **all raw SQL**; grep must be exhaustive (29 refs across `health` services/domain + 1 in `tenant_service_lifecycle.go`). No compile/sqlc net — rely on grep-clean + integration smoke.
4. **`documents_management`→`documents`** — largest table set; mostly sqlc-gen (regenerates) + 7 query files; cross-module raw SQL in rental/owner/financial/tenant; `sqlc.yaml` documents package spans documents+files (sequence after `files`→`storage` so that package is edited once more coherently).
5. **`audit_management`→`audit`** — partitioned `audit_events` (rename carries partitions); schema referenced by BOTH the audit and auth modules' sqlc; the 3 SECDEF functions are schema-qualified by *name* (move with OID) with `pg_catalog` bodies — no body rewrite, just confirm.
6. **`auth` + `user_management` → `identity` (LAST, merge)** — the big one:
   - **Drop the dead first** (removes the collision before the move): `DROP TABLE auth.password_reset_tokens` (dead — live is `user_management.password_reset_tokens`), `user_management.{users_dedup_backup, users_usertype_backup}` (+ verify `permissions_category_backup`). Also fix the **stale** `auth.otp_codes` test reference (no such table exists; live is `user_management.otp_codes`).
   - **Merge:** `ALTER SCHEMA user_management RENAME TO identity;` then `ALTER TABLE auth.<t> SET SCHEMA identity;` for the 10 live `auth` tables, then `DROP SCHEMA auth` (empty).
   - **SECDEF bodies:** rewrite the `app.*` helper bodies and the user/auth lookup functions that name `user_management.`/`auth.` + their `SET search_path`.
   - **Overlap:** old slot writes → prefer a **maintenance window** over read-only transitional views (or add `INSTEAD OF` rules).

Each is **one PR**: forward + guard migration, transitional view where warranted, codemod, `make sqlc-schema`/`sqlc-gen`, `sqlc.yaml` edits, backup/verify. Independent and revertible.

## Verification (per step)
- **Grep-clean:** no remaining `<old_schema>.` references in `internal/`, `cmd/`, `scripts/`, `sqlc.yaml` (allow archived/`scripts/archive/*`).
- **sqlc:** `make sqlc-schema` diff shows only the rename; `make sqlc-gen` clean; `go build ./...` (minus the known pre-existing-broken excluded packages).
- **Migrations:** `migrate up` on a fresh DB (fresh-bootstrap determinism) **and** on a populated dev DB; `migrate down` of the rename migration restores the old name (write a reversible Down).
- **Guardrail:** `go test ./internal/architecture/ -run MigrationRoleRunnable` green.
- **Reset parity:** update `scripts/clear_tenant_data.sh` + `tablesForReset()` to the new names; `TestResetTableListParityWithScript` green.
- **Lanes:** `make test-unit` + `make test-integration PKGS="…affected module(s)…"`; dev smoke of an affected flow (e.g. login for identity, upload for storage, an import for import).
- **E2E (per PR):** each rename PR ships a read-only API smoke under `scripts/ops/smoke-e2e-<schema>-schema.sh` that exercises the renamed schema's endpoints end-to-end on the populated dev DB, plus **Bruno coverage** (`bruno/<area>/*.bru`, run by `make api-test`) for the same endpoints so the suite keeps catching a future silent drift. Step 1 (files→storage): `scripts/ops/smoke-e2e-storage-schema.sh` + `bruno/files/*.bru`. (Bruno gap note: `/files` had **zero** Bruno coverage before this track, which is why `make api-test` would not have caught the rename — every renamed schema must close its own gap.)
- **Prod:** confirm the CREATE-on-database grant; deploy order migrate → green slot → health → cut over → (next release) drop transitional views.

## Deployment cadence (prod)
**Decision:** merge each rename PR to `main` as it lands (CI + staging exercise it per-PR), but **do NOT deploy each rename to prod independently — batch them into one consolidated blue/green cutover at the end.**

- **Why batch:** every rename is backward-incompatible for the *old* slot — the instant `ALTER SCHEMA … RENAME` runs, the still-serving blue slot breaks on its next query against the old name. So every prod deploy of a rename needs a migrate→cutover window (transitional views, or a short maintenance window) regardless of cadence. Batching pays that window **once** instead of per-rename. Migrations are sequential and run pre-flight; one final deploy simply replays all pending renames in timestamp order, and the **guard migrations assert state** so replay/partial-run is safe.
- **Exception — identity merge:** the final step is a *merge*, not a rename, and is the one genuinely risky change. Give it **its own prod deploy** (and its own cutover validation), separate from the batched renames.
- **Per-PR prod deploy is opt-in only** when you specifically want isolated per-rename rollback — the one thing batching gives up.

## Final step (after ALL renames land)

**Runtime scripts — DONE.** Scripts that run against the *migrated* DB were updated to the final names in lock-step and now target `identity` etc.: `scripts/clear_tenant_data.sh` (via `tablesForReset()` parity), `scripts/reset-production-passwords.sh`, `scripts/ops/smoke-*.sh`, `scripts/add-finance-manager-role.sql`, `scripts/authz_shadow_sweep.sh`.

**Container-init scripts — must KEEP replay-start names (finding from #1245).** The bootstrap scripts mounted to `/docker-entrypoint-initdb.d` run *before* the app replays Goose — `scripts/init-db.sql`, `scripts/docker-init/{01-infrastructure,02-permissions,03-seed-demo}.sql`, and the `scripts/migrate.sh` schema-count check. Under the **current full-replay model**, a fresh bootstrap replays *every* migration including `ALTER SCHEMA user_management RENAME TO identity` and the `auth` merge. So these scripts must create the **replay-start** schema set (`user_management` + `auth`, not `identity`): pre-creating `identity` makes the rename collide (`schema "identity" already exists`), and dropping `auth` breaks the merge's `SET SCHEMA`/`DROP SCHEMA`. The migrations own the transition. (An earlier codemod wrongly rewrote these to `identity`/dropped `auth`; reverted in #1245.)

> ⚠ **This is the init-approach problem to revisit.** "Bootstrap scripts named to the final schema" is only achievable once the migration history is **baselined/squashed** to the post-merge state, so fresh bootstrap no longer replays the rename/merge migrations. Until then, bootstrap must mirror the migrations' *starting* schema set — which is a maintenance smell (two sources of truth: init scripts + early migrations). See the dedicated plan: **[schema-rename-init-and-baseline-plan.md](./schema-rename-init-and-baseline-plan.md)**.

## Deferred / out of scope
- `documents_management.{brand_settings, document_automation_settings}` → `config` (candidate move; low priority — keep in `documents` for now).
- `permissions_category_backup` drop — verify dead before including.
- Table consolidation into `audit` — **rejected** (domain audit trails keep their domain FKs; only the schema rename).

See also: [schema-restructuring-and-audit.md](./schema-restructuring-and-audit.md) (target map + R1–R6) · [config-ladder-l0-l3-architecture.md](../../../architecture/config-ladder-l0-l3-architecture.md) (the config schema, which is rename-stable).
