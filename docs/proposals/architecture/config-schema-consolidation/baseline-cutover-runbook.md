# Migration baseline — cutover runbook

## Revision History

| Version | Date | Change |
|---|---|---|
| 0.7 | 2026-11-05 | **✅ CUTOVER EXECUTED on dev → staging → prod.** Each existing env was version-stamped (`20261103201816`) + public-hygiene applied, then the baselined binary deployed. Verified on every env: `goose: no migrations to run. current version: 20261103201816` (baseline skipped), `🌱 … ✅ Reference data seeding completed` (seed-once `0 inserted`), schema/data unchanged, hygiene landed, app healthy. First post-baseline **tail migration** merged/validated (PR #1255 — demo-admin role fix): on each stamped env `migrate up` skips the baseline and applies only the new migration — the baseline+tail flow proven live. Binary already stripped (`-s -w`, ~93 MB). **Remaining follow-up:** fresh-dev-reset bootstrap (see below) — not a blocker; existing envs are done. |
| 0.6 | 2026-11-04 | **Cutover code landed** (PR `chore/migration-baseline-cutover`): 543 migrations archived, baseline `20261103201816_baseline_schema.sql` shipped + re-proven EQUIVALENT (both axes) + fresh-env `migrate up` smoke. sqlc schema regenerated (sqlc-gen identical); fixed a latent `gen-sqlc-schema.sh` `#`-comment bug; arch guards skip the generated baseline. Only the per-env version-stamp OPS remain. |
| 0.5 | 2026-11-04 | **Prod seeder-wiring fix.** Verified the seeders on dev+staging+prod: prod's serving containers run `SKIP_STARTUP_MIGRATION=true`, so the app-startup seeder was skipped there. Wired `SeedReferenceData` to also run after a successful `main migrate up` (the one-shot prod uses to apply schema) — smoke-confirmed on a fresh replay. Added a per-env seeder-verification section + the prod wiring gotcha. |
| 0.4 | 2026-11-03 | Equivalence harness extended with the reference-row axis (`cmd/seed-reference` seeds DB-BASE; its reference-row inventory is diffed against DB-REF) — **✅ EQUIVALENT** on both axes. Reference files re-extracted from a fresh migration replay (canonical); the seeder prerequisite is now fully done. |
| 0.3 | 2026-11-03 | All 8 seeder domains shipped + proven (permissions incl. wildcard perms, plans, schedule_definitions, country_profiles, workflow_definitions, role_catalog, system_tenant, document_templates). Sysadmin credential uses `SYSADMIN_BOOTSTRAP_PASSWORD`/forced-reset. Only the equivalence-harness reference-row check remains before the archive. |
| 0.2 | 2026-11-03 | Seeder prerequisite in progress: `internal/infrastructure/seed/` shipped with the permissions, plans and schedule-definitions domains (see the status bullet + the plan's "Implementation status"). Recorded per-domain upsert semantics. Remaining domains + the equivalence-harness reference-row check still block the archive. |
| 0.1 | 2026-11-02 | Initial. The execution companion to [schema-rename-init-and-baseline-plan.md](./schema-rename-init-and-baseline-plan.md). Covers the final coordinated cutover: archive the pre-baseline migrations, ship the baseline, bootstrap real envs, and version-stamp existing envs (dev→staging→prod). |

## Status / prerequisites

- The baseline **generator + equivalence harness** are merged (#1250): `scripts/ops/baseline-build-and-verify.sh`, `scripts/ops/baseline-public-hygiene.sql`. The baseline is proven equivalent to a full replay (identical object inventory + app grants).
- The **replay paths are baseline-ready** (this PR): `scripts/gen-sqlc-schema.sh` and `internal/shared/integration_tests/testbed.go` (covers every integration test via `SetupTestDatabase`/`BuildSharedTemplate`/`cmd/ittemplate`) now create the app roles + extensions before Goose runs. This is a no-op pre-step today and REQUIRED after the archive.
- **Reference-data seeders (Option 2) — ✅ DONE (all 8 domains + equivalence check).** A schema-only baseline drops the reference/system seed data that currently lives in migration `INSERT`s (permissions, country_profiles, plans, templates, schedules, system tenant + sysadmin — ~600 rows). Before archiving, those must be reseeded by idempotent **startup seeders** (`SeedReferenceData`, reference data as `configs/reference/*.json`), and demo seed moved to dev-only. See the plan's "Seed / reference data" + "Implementation status" sections. Without this, fresh envs (CI, new staging, dev reset) come up with empty permissions/catalog → broken. **Shipped:** `internal/infrastructure/seed/` with all 8 domains — permissions (180 global, canonical fresh-replay), plans, schedule_definitions, country_profiles, workflow_definitions, role_catalog, system_tenant (sysadmin credential via `SYSADMIN_BOOTSTRAP_PASSWORD`/forced-reset, no hash in-repo), document_templates — wired to run after migrations in **both** paths: `cmd/api/main.go` app startup (dev/staging, which migrate at startup) **and** `main migrate up` (prod + any env with `SKIP_STARTUP_MIGRATION=true`, where the serving containers skip startup migrations and a one-shot `migrate up` applies schema) — so the seeders run exactly where migrations run. Proven (per-domain reproduce/idempotency/seed-once + a full `SeedAll` orchestrator test; content no-op vs live dev; `migrate up` smoke-seeds a fresh replay). The equivalence harness (`scripts/ops/baseline-build-and-verify.sh`) now proves **(baseline + seeders) == full migration replay** on both axes (schema + reference rows, via `cmd/seed-reference`) — **✅ EQUIVALENT**. Per-domain upsert semantics: sync (`DO UPDATE`) for immutable catalogs, seed-once (`DO NOTHING`) for runtime-editable ones (see the plan's "Upsert semantics").
- **Code steps DONE** (PR #1254): the 543 pre-baseline migrations are archived to `migrations/archive/pre-baseline-20261103/`; the verified baseline `migrations/20261103201816_baseline_schema.sql` ships in `migrations/` (**baseline version_id = `20261103201816`**); sqlc schema regenerated (sqlc-gen byte-identical); the naive-timestamp + migration_role arch guards skip the generated baseline; a latent `gen-sqlc-schema.sh` `#`-comment bug was fixed. CI/testbed replay paths bootstrap roles+extensions+**memberships** before goose (`testbed.go`, `cmd/seed-reference`, `gen-sqlc-schema.sh`).
- **✅ CUTOVER EXECUTED + VERIFIED on dev → staging → prod** (2026-11-05): each existing env version-stamped (`20261103201816`) + hygiene applied, then the baselined binary deployed; `migrate up` skipped the baseline and the app came up healthy with the seeders a no-op. First post-baseline tail migration (#1255) validated the baseline+tail flow live.
- **Remaining follow-up (NOT a blocker — existing envs are done):** automate the **fresh-env bootstrap** so a brand-new env (a dev reset, a new staging/prod) creates roles + grants (incl. `CREATE on public` for migration_role) + extensions + the role **memberships** BEFORE the app's first `goose up` — the baseline assumes they pre-exist. Today: CI/testbed handle it in-code; `scripts/docker-init/01-infrastructure.sql` still creates schemas the old way and isn't mounted by `docker-compose.dev.yml` (what `make dev-services` uses), so a fresh dev reset would fail the baseline until this lands. Tracked in `docs/BACKLOG.md`. Also retire the stale `scripts/docker-init/03-seed-demo.sql` (old schema names; demo isn't seeded post-baseline).

> ⚠ **Ordering invariant:** once the baselined binary ships, deploying it to an *already-migrated* env that has NOT been version-stamped makes goose try to RUN the baseline → its guard (`IF EXISTS identity.users → RAISE`) fails the deploy. **Version-stamp each env BEFORE deploying the baselined binary to it.** CI / fresh envs are unaffected (they run baseline → tail cleanly).

## The bootstrap layer (what the baseline assumes pre-exists)

The baseline runs as `migration_role` and assumes a superuser already created:
1. Roles: `migration_role` (LOGIN, CREATEDB, CREATEROLE), `app_user`, `app_readonly`, `maagi_app`.
2. `GRANT CREATE, CONNECT ON DATABASE <db> TO migration_role;` and `GRANT CREATE, USAGE ON SCHEMA public TO migration_role;` (PG15+ — goose needs CREATE on public for `goose_db_version`).
3. **Role memberships** (⚠ cluster-level — `pg_dump` does NOT capture these, so they are NOT in the baseline and MUST be in the bootstrap; without them the runtime `SET LOCAL ROLE app_user` (DB_EXECUTION_ROLE) fails on a fresh env):
   ```sql
   GRANT app_user     TO maagi_app      WITH INHERIT FALSE, SET TRUE;
   GRANT app_readonly TO maagi_app      WITH INHERIT FALSE, SET TRUE;
   GRANT app_user     TO migration_role WITH INHERIT FALSE, SET TRUE;
   ```
4. Extensions in `public`: `uuid-ossp`, `btree_gin`, `pg_trgm`.

> Existing envs (dev/staging/prod being version-stamped) already have these memberships from the archived role-parity migrations — nothing to add. Only a brand-NEW env's bootstrap must include them.

Where this comes from per env:
- **CI / testcontainers / `make sqlc-schema`** — handled in-code (this PR).
- **Dev** — add the above to `scripts/docker-init/01-infrastructure.sql` (superuser, container-init), replacing the schema-creation it used to do (the baseline owns schemas now). Existing dev DBs already have the roles from past migrations.
- **Staging / prod** — roles already exist (created by the now-archived migrations). For a FRESH staging/prod, the Vault/role-parity bootstrap must create them before first migrate, and set `SYSADMIN_BOOTSTRAP_PASSWORD` (else the sysadmin is seeded locked + forced-reset). Existing envs: nothing to add; just version-stamp.

## Verifying the seeders ran (every env, every deploy)

The seeders run where migrations run: **app startup** on dev/staging (migrate-at-boot), and the **`migrate up` one-shot** on prod (serving containers have `SKIP_STARTUP_MIGRATION=true`). After a deploy, confirm the seed block in that env's logs — on prod that's the `migrate up` one-shot's output (captured by the deploy job), elsewhere the API container log:

```bash
# dev: /tmp/app.log ; staging/prod container: docker logs <api-or-migrate-container>
grep -aE "🌱|Reference data seeding (completed|failed)" <log> | tail -15
```

Pass: the 8 `🌱 reference seed:` lines, each seed-once domain at `0 inserted` (**pre-cutover** — migrations still seed them; **post-cutover** a fresh env shows real insert counts), `✅ Reference data seeding completed`, and no `Reference data seeding failed`. Verified pre-cutover on dev + staging + prod (all `0 inserted`) and via a `migrate up` smoke on a fresh replay.

> ⚠ **Prod wiring gotcha:** prod's serving containers set `SKIP_STARTUP_MIGRATION=true`, so the app-startup seeder is skipped there — the seeders run only from `main migrate up`. Both the app-startup and `migrate up` paths were wired (see the seeder bullet above). Don't assume app-startup logs will show the seed block on prod.

## Cutover steps

### 1. Regenerate + verify the baseline
```bash
bash scripts/ops/baseline-build-and-verify.sh   # must end: ✅ EQUIVALENT
```
This writes `internal/infrastructure/database/migrations-baseline/<ts>_baseline_schema.sql`.

### 2. Archive the pre-baseline migrations + ship the baseline
```bash
cd internal/infrastructure/database/migrations
mkdir -p archive/pre-baseline-<date>
git mv <all pre-baseline *.sql> archive/pre-baseline-<date>/   # the 543
git mv ../migrations-baseline/<ts>_baseline_schema.sql ./       # baseline into migrations/
```
The embed is `//go:embed migrations/*.sql` (non-recursive) — files under `archive/` are no longer shipped. The binary now embeds baseline + any post-baseline migrations.

### 3. Verify (local + CI)
- `make sqlc-schema` → `make sqlc-gen` clean; `go build ./...` (minus known-broken pkgs).
- `go test ./internal/architecture/...` (migration_role-runnable + naive-timestamp guards on the baseline — add the baseline to the timestamp baseline list if its generated functions trip it).
- Full integration suite in **CI** (ubuntu, not memory-constrained): must be green — this is the real proof the testbed bootstrap + baseline work end-to-end.
- Fresh `docker-compose` bootstrap + a login/import smoke.

### 4. Version-stamp existing envs (dev → staging → prod), each BEFORE its deploy
As a superuser, mark the baseline applied so goose skips it, and apply the public hygiene (existing envs keep the old public functions until now):
```bash
# 1. public hygiene (superuser — the functions are superuser-owned on real envs)
psql -f scripts/ops/baseline-public-hygiene.sql
# 2. version-stamp the baseline as applied (so goose never runs it here)
psql -c "INSERT INTO public.goose_db_version (version_id, is_applied, tstamp)
         VALUES (20261103201816, true, now())  -- baseline version_id
         ON CONFLICT DO NOTHING;"
```
Then deploy the baselined binary. Verify the app is healthy + `pg_dump` schema is unchanged.
Dry-run the whole step on a **clone** of prod first.

### 5. Flip CI (automatic)
Once `migrations/` = baseline + tail, every fresh replay (CI testcontainers, `make sqlc-schema`) uses the baseline — a large integration-suite speed-up (1 baseline vs 543 migrations per template build).

## Rollback
- Pre-deploy: `git revert` the archive PR (restores the 543 to `migrations/`); existing envs are untouched (they were only version-stamped, which is harmless if the baseline is gone).
- The archived migrations remain in-repo under `archive/` for history + emergency re-expansion.

See also: [schema-rename-init-and-baseline-plan.md](./schema-rename-init-and-baseline-plan.md) · `scripts/ops/baseline-build-and-verify.sh`.
