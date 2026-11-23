# Phase 5 Operator Runbook — Engaging `migration_role` per Environment

**Audience**: operator with deploy access to the target environment.
**Goal**: switch the environment from "Goose runs as `DB_USER`" (legacy single-role) to "Goose runs as `migration_role`" (dev/prod parity end state).
**Risk**: medium — first phase that materially changes how migrations authenticate. Backout is a one-line revert in `.env` or removal of the GHA secret.

## Prerequisites

| Item | Why |
|---|---|
| Phase 1 migration applied in the target env | Creates `migration_role` (NOLOGIN, NOINHERIT, BYPASSRLS) + transfers schema ownership |
| Phase 2 binary deployed (≥ `feat/migration-role-phase-2`) | `GetMigrationDSN()` + `loadSecretsFromVault` for `secret/data/maagi/migration` |
| Phase 4 compose passthrough deployed (≥ `feat/migration-role-phase-4`) | `DB_MIGRATION_USER` / `DB_MIGRATION_PASSWORD` actually reach the container |

You can confirm Phase 1 is in place with:

```sh
docker exec maagi-postgres psql -U maagi_user -d maagi_db -tAc \
  "SELECT rolname, rolcanlogin, rolbypassrls FROM pg_roles WHERE rolname='migration_role';"
# Expect: migration_role|t|t
```

If the row is missing, Phase 1's migration `20260614231327_create_migration_role_and_transfer_ownership.sql` has not been applied — do that first.

> **Also required (per-environment, one-time):** `GRANT CREATE ON DATABASE <db> TO migration_role;`.
> Phase 1 makes `migration_role` OWN the 21 application schemas but grants only
> USAGE (not CREATE) on `public` and no database-level CREATE — so it cannot
> create a *new* schema. Migration `20260907022422` (`CREATE SCHEMA jobs`) is the
> first to need this and failed on staging with `permission denied for database`.
> The per-environment steps below include this grant. Prod may already have `jobs`
> from an out-of-band superuser fix; it still needs the grant before the next
> schema-creating migration.

## Per-environment procedure

### Staging (`deploy-vps-self-hosted.yml` / `deploy-vps-v2.yml` / `deploy-vps.yml`)

Staging uses the GHA-secret + sed substitution pattern. To engage `migration_role`:

1. **Generate a strong password** (one-time, store in your secrets manager):

   ```sh
   LC_ALL=C tr -dc 'A-Za-z0-9_-' </dev/urandom | head -c 32
   ```

2. **Set the matching password on the Postgres role, and grant it CREATE on the
   database** (from `[DB Server]`):

   ```sh
   docker exec -i maagi-postgres psql -U maagi_user -d maagi_db <<SQL
   ALTER ROLE migration_role PASSWORD '<the password from step 1>';
   -- Lets migration_role create NEW (self-owned) schemas, e.g. `jobs` in
   -- 20260907022422. Without it, schema-creating migrations fail with
   -- "permission denied for database". migration_role already owns the 21
   -- application schemas (Phase 1) but was never granted database-level CREATE.
   GRANT CREATE ON DATABASE maagi_db TO migration_role;
   SQL
   ```

3. **Add the GitHub repo secret**:
   - Settings → Secrets and variables → Actions
   - Add `DB_MIGRATION_PASSWORD` = the password from step 1
   - (Optional) Add repo variable `DB_MIGRATION_USER` = `migration_role` if you want it explicit; otherwise the workflow defaults to `migration_role`.

4. **Trigger the deploy workflow**. The "Create environment file from template" step will see the secret is set and substitute `__DB_MIGRATION_USER__` + `__DB_MIGRATION_PASSWORD__` in `/opt/maagi/.env`.

5. **Verify on the App Server** after the deploy:

   ```sh
   grep -E '^DB_MIGRATION_' /opt/maagi/.env
   # Expect:
   #   DB_MIGRATION_USER=migration_role
   #   DB_MIGRATION_PASSWORD=<password>
   ```

6. **Verify the API picked it up** in the API container logs:

   ```sh
   docker logs maagi-api 2>&1 | grep -i 'migration runner\|goose.*migrations'
   # Expect:
   #   ✅ Connected to PostgreSQL (migration runner)
   #   goose: no migrations to run. current version: <latest>
   ```

7. **Confirm the active connection authenticated as `migration_role`** during the goose run:

   ```sh
   docker exec maagi-postgres psql -U maagi_user -d maagi_db -c \
     "SELECT usename, application_name, state, backend_start
      FROM pg_stat_activity
      WHERE usename='migration_role'
      ORDER BY backend_start DESC LIMIT 3;"
   ```

### Production (`deploy-production-hetzner.yml`)

Production uses Vault for passwords (declarative `.env` for non-secret config). To engage `migration_role`:

1. **Provision Vault KV**. Vault runs in Docker on the prod app host (`maagi-vault` container), so the script auto-detects and runs `docker exec maagi-vault vault ...` — no local `vault` CLI needed.

   ```sh
   # [App Server] (host with the maagi-vault container)
   export VAULT_TOKEN=<vault token with update on secret/data/maagi/migration>
   bash scripts/ops/vault-bootstrap-migration-creds.sh
   ```

   The script:
   - Auto-detects local `vault` CLI → `docker exec maagi-vault` → `podman exec maagi-vault` (override with `--runtime` / `--container`)
   - Generates a random 32-char password (or accepts `--password <value>`)
   - Writes `secret/maagi/migration` with `user=migration_role` + `password=<...>`
   - Prints the SQL the operator must run against Postgres (step 2 below)

   To inspect the current state without changing it: `bash scripts/ops/vault-bootstrap-migration-creds.sh --read`.

2. **Set the matching password on the Postgres role, and grant it CREATE on the
   database** (from `[DB Server]`, paste password from script output):

   ```sh
   docker exec -i maagi-postgres psql -U maagi_user -d maagi_db <<SQL
   ALTER ROLE migration_role PASSWORD '<the generated password>';
   -- Parity grant: lets migration_role create NEW self-owned schemas (see the
   -- staging step above for the rationale). Safe to run repeatedly.
   GRANT CREATE ON DATABASE maagi_db TO migration_role;
   SQL
   ```

3. **Trigger the deploy workflow**. The "Create App environment file" step writes `DB_MIGRATION_USER=migration_role` into `/opt/maagi/.env` (already part of this PR). At API startup, Phase 2's `loadSecretsFromVault` reads `secret/data/maagi/migration` and overrides `cfg.Database.MigrationUser` + `cfg.Database.MigrationPassword`.

4. **Verify** the same way as staging (steps 5–7 above). The `[VAULT] Loaded migration credentials from Vault` line in the API log confirms the Vault read succeeded.

### Dev (`make dev-bootstrap-roles`)

Dev uses the existing Phase 3 path:

```sh
make dev-bootstrap-roles
# Append the printed env vars to .env.local
# Restart the API
```

(No Vault involved in dev by default. If your dev Vault is provisioned and you want to test the Vault path locally, you can run the bootstrap script against it — the dev Vault runs in Podman as `maagi-vault`, so the script's auto-detection picks `podman exec` and the invocation is identical: `VAULT_TOKEN=<...> bash scripts/ops/vault-bootstrap-migration-creds.sh`.)

## Migration authoring rules (the `migration_role` era)

Once an environment runs Goose as `migration_role`, every migration ordered
**after** Phase 1 (`20260614231327`) must be runnable by it. `migration_role`
owns the 21 application schemas and (with the grant above) can create new
schemas, but it is **not a superuser** and has only USAGE on `public`. So:

| Do | Don't | Why |
|---|---|---|
| Create objects in an owned schema: `CREATE TABLE financial.foo (...)` | Unqualified `CREATE TABLE foo (...)` (falls through to `public`) | `migration_role` has USAGE, not CREATE, on `public` |
| `CREATE SCHEMA newthing;` (migration_role becomes owner) | Put tables in `public` | New schemas are fine; `public` is off-limits for DDL |
| Put extensions in the pre–Phase-1 bootstrap | `CREATE EXTENSION ...` after Phase 1 | Extensions are superuser-only |

**When you `CREATE SCHEMA`, also wire the runtime grants for it.** Phase 1's
`ALTER DEFAULT PRIVILEGES FOR ROLE migration_role` only covers the original 21
schemas — it does **not** fire for a brand-new schema, so tables created there
get no automatic `app_user` / `app_readonly` grants. In the same migration, add:

```sql
CREATE SCHEMA IF NOT EXISTS newthing;                      -- migration_role owns it
GRANT USAGE ON SCHEMA newthing TO app_user, app_readonly;
ALTER DEFAULT PRIVILEGES IN SCHEMA newthing
  GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO app_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA newthing
  GRANT USAGE, SELECT ON SEQUENCES TO app_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA newthing
  GRANT SELECT ON TABLES TO app_readonly;
-- then create the tables
```

(The `jobs` schema migration `20260907022422` did the equivalent with explicit
per-table grants, incl. `MAINTAIN` for River's reindexer.)

These rules are enforced statically by
`internal/architecture/migration_role_runnable_test.go`
(`TestMigrationsAfterPhaseOneAreMigrationRoleRunnable`), which runs on every PR —
no database required. It exists because dev and CI bootstrap their test DBs as a
**superuser** (dev `maagi_user`; the integration testcontainer `POSTGRES_USER=testuser`),
so a privilege-exceeding migration passes there and only fails in staging/prod.
A full runtime flip (running the whole historical chain as `migration_role` in
dev/CI) is impossible — the early infrastructure migrations use superuser-only
`CREATE EXTENSION` — so the static check is the parity gate. If you have a
legitimate need to break a rule, fix the migration; do **not** extend the
guardrail's grandfather list.

## Out-of-band superuser fixes (one-time, per environment)

Some corrections cannot be goose migrations because they are superuser-only and
would fail the `migration_role` runner (and the static guard above). Run them once
per environment as the bootstrap superuser via `docker exec`, exactly like the
`GRANT CREATE ON DATABASE` / `ALTER ROLE ... PASSWORD` steps earlier in this
runbook. The superuser name differs by env: **prod `maagi_user`**, **dev
`maagi_user`** (double-g).

### Complete the Phase 1 ownership transfer (types + `jobs`/`task`)

**Why:** Phase 1 (`20260614231327`) transferred ownership of schemas, relations
and functions, but **not `pg_type` entries** — so every application enum stayed
owned by the bootstrap superuser. `ALTER TYPE ... ADD VALUE` requires ownership,
so the first post-handoff enum change
(`20261005133200_align_renter_activation_status_enum`) fails under `migration_role`
with `must be owner of type rental.activation_status`. This also folds the `jobs`
(River) and `task` schemas into `migration_role` ownership.

**When:** once per environment, **before** deploying the release that contains
`20261005133200`. Idempotent — re-running only touches objects not already owned by
`migration_role`, so it is safe to run on fresh databases too (where migrations
bootstrapped as the superuser before Phase 5 engagement).

```bash
# prod: -U maagi_user  •  dev: -U maagi_user
docker exec -i maagi-postgres psql -U maagi_user -d maagi_db <<'SQL'
DO $$
DECLARE
    r RECORD;
    s TEXT;
    target OID := (SELECT oid FROM pg_roles WHERE rolname = 'migration_role');
    schemas TEXT[] := ARRAY[
        'app','audit_management','auth','documents_management','engagement','files',
        'financial','health_management','import_management','jobs','maintenance',
        'messaging','notifications','ocr','owner','property','rental','reporting',
        'sales','task','tax','tenant','user_management'];
BEGIN
    -- Schemas (jobs/task folded in; others already transferred by Phase 1).
    FOREACH s IN ARRAY schemas LOOP
        IF EXISTS (SELECT 1 FROM pg_namespace WHERE nspname = s AND nspowner <> target) THEN
            EXECUTE format('ALTER SCHEMA %I OWNER TO migration_role', s);
        END IF;
    END LOOP;

    -- Types: enums, domains, standalone composites (skip array + table row-types).
    -- NOT scoped to `schemas`: a type can live in `public` (e.g.
    -- public.requestor_type_enum), and reassigning a type's OWNER does not require
    -- owning its schema — so cover every non-catalog schema. (The `public` SCHEMA
    -- itself still stays postgres-owned; we never ALTER SCHEMA public.)
    FOR r IN
        SELECT n.nspname, t.typname FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
        WHERE n.nspname NOT IN ('pg_catalog','information_schema') AND t.typowner <> target
          AND t.typname NOT LIKE '\_%'
          AND (t.typtype IN ('e','d')
               OR (t.typtype='c' AND EXISTS (SELECT 1 FROM pg_class c WHERE c.reltype=t.oid AND c.relkind='c')))
    LOOP
        EXECUTE format('ALTER TYPE %I.%I OWNER TO migration_role', r.nspname, r.typname);
    END LOOP;

    -- Relations (tables/partitions/sequences/views/matviews/foreign tables).
    -- Skip column-OWNED sequences (serial/identity): they are linked to a table
    -- column and their owner follows the table automatically — a direct
    -- ALTER SEQUENCE ... OWNER errors ("cannot change owner ... linked to table").
    -- Reassigning the table carries them. (Order-independent: without this filter
    -- the run only succeeds when the table happens to be processed before its
    -- sequence — which is why dev/staging passed but prod failed.)
    FOR r IN
        SELECT n.nspname, c.relname, c.relkind FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE n.nspname = ANY(schemas) AND c.relkind IN ('r','p','S','v','m','f') AND c.relowner <> target
          AND NOT (c.relkind = 'S' AND EXISTS (
                SELECT 1 FROM pg_depend d
                WHERE d.classid = 'pg_class'::regclass AND d.objid = c.oid
                  AND d.refclassid = 'pg_class'::regclass AND d.deptype IN ('a','i') AND d.refobjsubid > 0))
    LOOP
        EXECUTE format('ALTER %s %I.%I OWNER TO migration_role',
            CASE r.relkind WHEN 'S' THEN 'SEQUENCE' WHEN 'v' THEN 'VIEW'
                           WHEN 'm' THEN 'MATERIALIZED VIEW' WHEN 'f' THEN 'FOREIGN TABLE'
                           ELSE 'TABLE' END, r.nspname, r.relname);
    END LOOP;

    -- Functions/procedures.
    FOR r IN
        SELECT n.nspname, p.proname, pg_get_function_identity_arguments(p.oid) AS args
        FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
        WHERE n.nspname = ANY(schemas) AND p.proowner <> target
    LOOP
        EXECUTE format('ALTER FUNCTION %I.%I(%s) OWNER TO migration_role', r.nspname, r.proname, r.args);
    END LOOP;
END $$;
SQL
```

**Verify** — both must return `0`:

```bash
# (a) no enum left owned by a non-migration_role role (any non-catalog schema,
#     including public)
docker exec maagi-postgres psql -U maagi_user -d maagi_db -tAc \
  "SELECT count(*) FROM pg_type t JOIN pg_namespace n ON n.oid=t.typnamespace
   JOIN pg_roles r ON r.oid=t.typowner
   WHERE t.typtype='e' AND n.nspname NOT IN ('pg_catalog','information_schema')
     AND r.rolname <> 'migration_role';"

# (b) no app relation left behind (public excluded by design — Phase 1 keeps
#     public relations out of migration_role ownership; only goose_db_version moved)
docker exec maagi-postgres psql -U maagi_user -d maagi_db -tAc \
  "SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
   JOIN pg_roles r ON r.oid=c.relowner
   WHERE c.relkind IN ('r','p','S','v','m','f')
     AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast','public')
     AND r.rolname <> 'migration_role';"
```

**Validated:** dev + staging + prod (2026-10-06) reach `0` after one run. Two
issues surfaced during rollout and are already fixed in the script above:
- **staging:** `public.requestor_type_enum` — an enum in `public` the originally
  schema-scoped type loop skipped; the de-scoped type loop now catches it.
- **prod:** column-owned sequences (`jobs.river_job_id_seq` et al.) can't be
  `ALTER SEQUENCE ... OWNER`'d directly (linked to their table); the relations
  loop now skips them and lets the table reassignment carry them. Dev/staging only
  passed because the table happened to be processed before its sequence.

## Backout

| If something breaks | What to revert |
|---|---|
| Goose can't authenticate (Connection refused / auth fail) | Remove `DB_MIGRATION_PASSWORD` secret (staging) or delete `secret/maagi/migration` (prod), redeploy. Phase 2's Go fallback kicks in and Goose returns to running as `DB_USER`. |
| `migration_role` password drift between Vault and Postgres | Re-run `scripts/ops/vault-bootstrap-migration-creds.sh --password <known value>` then `ALTER ROLE migration_role PASSWORD '<same value>'` on Postgres. |
| Whole environment stuck mid-rollout | Removing `DB_MIGRATION_USER` / `DB_MIGRATION_PASSWORD` from `/opt/maagi/.env` and `docker compose -f docker-compose.vps.yml up -d --force-recreate maagi-api` returns to fallback within one restart. |

## Verification checklist

| Step | Command | Expected |
|---|---|---|
| Postgres role exists | `... pg_roles WHERE rolname='migration_role'` | row present, `rolcanlogin=t` |
| Postgres role has a password | `... pg_authid WHERE rolname='migration_role' AND rolpassword IS NOT NULL` | row present |
| Vault KV populated (prod only) | `vault kv get secret/maagi/migration` | shows `user` + `password` keys |
| `.env` has the user | `grep DB_MIGRATION_USER /opt/maagi/.env` | `DB_MIGRATION_USER=migration_role` |
| API log shows the connect | API logs contain `Connected to PostgreSQL (migration runner)` | ✓ |
| Goose can READ via this role | Goose log contains `goose: no migrations to run. current version: ...` | ✓ |
| Active connection authenticated as `migration_role` | `pg_stat_activity` query above | row exists during/just after startup |

If all seven pass, Phase 5 is engaged for that environment.

## Sequencing

| Env | Order | Rationale |
|---|---|---|
| Dev | First (already done — Phase 3) | Catches any local issue with the Phase 1 migration + Phase 2 plumbing |
| Staging | Second | Catches workflow + sed substitution issues without affecting customers |
| Production | Third, after staging has soaked for ≥ 1 deploy cycle | Vault path is different from staging's sed path, but both engage the same Go fallback rule — staging soak validates everything except the Vault read code path itself, which is exercised by the live prod boot |

Do not roll out all three at once.
