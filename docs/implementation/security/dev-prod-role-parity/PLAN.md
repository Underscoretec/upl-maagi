# Dev / Prod Role Parity — Plan

**Date**: 2026-06-14
**Branch**: `feat/dev-prod-role-parity` (separate worktree off main)
**Parent plan**: [dynamic-credentials/README.md](../dynamic-credentials/README.md) — this work completes Phase 8.3 + adds dev/staging parity
**Motivation**: PR #545 shipped a `permission denied for schema tenant` bug that was only visible in production. Dev's superuser-only role model meant the bug was untestable until prod traffic hit it. This worktree fixes the parity gap and lands the deferred `migration_role` work in one cohesive line.

## The Problem

The three environments diverge significantly at the data tier today:

| Env | API connection role | Migration role | Enforces `SET ROLE`? | Enforces NOINHERIT? |
|---|---|---|---|---|
| **dev** | `maagi_user` (superuser) | `maagi_user` (superuser) | ❌ | ❌ |
| **staging** | `maagi_user` (superuser) via `${DB_PASSWORD}` from `.env` | `maagi_user` (superuser) | ❌ | ❌ |
| **prod** | Vault dynamic user (NOINHERIT) → `SET ROLE app_user` | `maagi_user` (superuser) via Vault KV | ✅ | ✅ |

Practical consequences:

1. **Prod-only failure modes** — any query that bypasses GORM's connection callback silently works in dev (superuser ignores grants), then fails in prod with `permission denied`. PR #545's reconciler bug was exactly this shape.
2. **Migration credential blast radius** — migrations still run as superuser. If maagi-api is compromised, the attacker gets superuser credentials and can `ALTER SYSTEM`, bypass RLS, or load arbitrary extensions.
3. **No safety net for future regressions** — `make test-integration` runs against dev's superuser model. It cannot detect `permission denied for schema X` bugs that a NOINHERIT-aware integration test could.

## Target State

| Env | API runtime user | Migration runtime user | NOINHERIT? | `SET ROLE`? |
|---|---|---|---|---|
| **dev** | `maagi_app`-shaped user (NOINHERIT) | `migration_role` | ✅ | ✅ |
| **staging** | `maagi_app`-shaped user (NOINHERIT) | `migration_role` | ✅ | ✅ |
| **prod** | (unchanged — already Vault dynamic with NOINHERIT) | `migration_role` (replaces superuser) | ✅ | ✅ |

Three matched environments. Dev catches what prod will catch. Migrations run as a privileged-but-not-superuser role.

---

## Why Split into Multiple Roles

Postgres's role system lets us model **principle of least privilege** at the database tier. Splitting one big "DBA-like" role into several narrow roles has these concrete benefits:

| Benefit | What it looks like in practice |
|---|---|
| **Blast radius containment** | A compromised maagi-api gets `app_user` privileges (CRUD on app tables only). It cannot drop schemas, load extensions, bypass RLS, or read other Postgres roles' passwords. |
| **Independent credential rotation** | Vault rotates the superuser (`maagi_user`) password without touching the runtime app connection (which uses dynamic creds tied to `app_user`). |
| **Audit clarity** | `pg_stat_activity` and Postgres logs show which role did each query. Anomalous activity (migrations during a request, reads from a writer connection) jumps out. |
| **Operator separation** | Backup service uses `app_readonly`. Migration tooling uses `migration_role`. API uses `app_user`. Compromise of one doesn't expose the others. |
| **RLS enforcement** | Superuser bypasses RLS. `app_user` does not. Forcing the runtime to use `app_user` means every query is subject to the RLS policies — defense in depth on top of application-layer tenant scoping. |
| **Testing parity** | When dev uses NOINHERIT + SET ROLE, prod-only failures (PR #545) surface in dev tests instead of in production. |
| **Defense against bad migrations** | A migration that tries to do something it shouldn't (drop a system schema, bypass RLS on a tenant table) fails at the database layer because `migration_role` lacks the privilege — even if the migration code is wrong. |

The cost is a one-time bootstrap complexity (creating the roles, granting the right privileges, transferring schema ownership). After that, the model is invisible to day-to-day development.

## Role Inventory

The full role hierarchy after this work lands:

| Role | LOGIN? | Privileges | Used by | Member of |
|---|---|---|---|---|
| **`maagi_user`** | ✅ | Superuser (created by Postgres bootstrap). Owns the DB. | Postgres bootstrap; emergency break-glass (`docker exec maagi-postgres psql -U maagi_user`); rotated by Vault Phase 5.7 | — |
| **`migration_role`** | ✅ | DB owner; `CREATEROLE`; owns all 19 application schemas; `ADMIN OPTION` on `app_user`, `app_readonly`, `maagi_app` | Goose migrations at API startup | — |
| **`maagi_app`** | ✅ | None directly (member of `app_user` with NOINHERIT) | Vault dynamic creds template uses this role as the parent | (becomes parent of dynamic users) |
| **`app_user`** | ❌ NOLOGIN | Full CRUD on all application tables; USAGE on application schemas; EXECUTE on app helper functions | `SET ROLE` target for API runtime queries | — |
| **`app_readonly`** | ❌ NOLOGIN | SELECT-only on all application tables | `SET ROLE` target for backup service + read-only ops | — |
| **`temporal_app`** | ✅ | Owns `temporal` + `temporal_visibility` databases (separate from `maagi_db`) | Temporal cluster connection | — |
| **`v-root-maagi-ap-XXXX`** *(dynamic)* | ✅ | None directly; NOINHERIT; `IN ROLE maagi_app`; `GRANT app_user TO ... WITH INHERIT FALSE, SET TRUE` | Vault generates one per maagi-api request lease; expires in 1 hour | `maagi_app`, `app_user` (via SET ROLE only) |

## Role Hierarchy Diagram

```
┌────────────────────────────────────────────────────────────────────────┐
│                                                                        │
│   maagi_user  (SUPERUSER, LOGIN)                                       │
│       │   • created by Postgres bootstrap                              │
│       │   • emergency break-glass only (peer auth)                     │
│       │   • password rotated by Vault Phase 5.7                        │
│       │                                                                │
│       │ — creates →                                                    │
│       │                                                                │
│       ▼                                                                │
│   migration_role  (LOGIN, CREATEROLE, DB OWNER)                        │
│       │   • Goose migrations connect as this role                      │
│       │   • owns 19 application schemas                                │
│       │   • ADMIN OPTION on app_user, app_readonly, maagi_app          │
│       │                                                                │
│       │ — creates / grants ownership →                                 │
│       │                                                                │
│       ├──► maagi_app    (LOGIN, NOINHERIT)                             │
│       │       │   • parent role for Vault dynamic users                │
│       │       │   • IN ROLE maagi_app: lets dynamic users SET ROLE     │
│       │       │     maagi_app to inherit grants                        │
│       │       │                                                        │
│       │       │ — Vault dynamic creds template →                       │
│       │       │                                                        │
│       │       ▼                                                        │
│       │   v-root-maagi-ap-XXXX  (LOGIN, NOINHERIT, 1h TTL)             │
│       │       │   • generated per Vault read                           │
│       │       │   • IN ROLE maagi_app + GRANT app_user TO ...          │
│       │       │     WITH INHERIT FALSE, SET TRUE                       │
│       │       │   • runtime connection callback: SET ROLE app_user     │
│       │       │     → privileges acquired for the request              │
│       │       │   • Vault auto-revokes on lease expiry                 │
│       │       └─────────────────────────────────────────────┐          │
│       │                                                     ▼          │
│       ├──► app_user      (NOLOGIN, CRUD)  ←─────── SET ROLE             │
│       │       │   • full CRUD on tables                                │
│       │       │   • USAGE on schemas                                   │
│       │       │   • EXECUTE on app helpers                             │
│       │       │   • RLS policies apply (no bypass)                     │
│       │       │                                                        │
│       │   (similarly: backup service ← SET ROLE → app_readonly)         │
│       │                                                                │
│       └──► app_readonly  (NOLOGIN, SELECT-only)                        │
│               • SELECT on all tables                                   │
│               • used by backup container                               │
│                                                                        │
│   temporal_app  (LOGIN, owns temporal + temporal_visibility DBs)       │
│       • separate from maagi_db                                         │
│       • used by Temporal cluster only                                  │
│                                                                        │
└────────────────────────────────────────────────────────────────────────┘
```

## Out of Scope (Tracked Elsewhere)

| Item | Where |
|---|---|
| Vault root password rotation (Phase 5.7) | [phase-5.7-validation-plan.md](../dynamic-credentials/phase-5.7-validation-plan.md). This worktree is its prerequisite. |
| Init-container migration pattern (Phase 8.3 Option B) | Future work; see DEPLOYMENT_PROPOSALS.md §Option B |
| Removing superuser from `.env` entirely | Sequencing — Phase 7 of this worktree |

## Phases

Each phase is shippable and reversible on its own. Phases land as separate PRs on top of main (not stacked).

### Phase 1 — `migration_role` Goose migration

**Status**: In Progress (PR pending)
**Risk**: Medium (touches schema ownership for 21 schemas + the Goose ledger)

The deferred Phase 8.3 migration. Creates `migration_role` (LOGIN NOINHERIT BYPASSRLS, no password — set out-of-band from Vault KV in Phase 5) and transfers ownership of every application schema + contained object to it.

**Schemas affected (21 total, not 19)**:

The original 19 schemas listed in migration `20260312000005` missed two:

| Schema | Why it was missed |
|---|---|
| `app` | Created in `20260312000001_create_app_helper_functions.sql` (the same dynamic-credentials series). Holds `app.current_tenant()` / `app.current_user_role()` — RLS helpers depend on it. |
| `ocr` | Added later in `20260411000101_create_ocr_schema.sql` (after the dynamic-credentials series shipped). Not folded into the original schema array. |

Full inventory: `app`, `audit_management`, `auth`, `documents_management`, `engagement`, `files`, `financial`, `health_management`, `import_management`, `maintenance`, `messaging`, `notifications`, `ocr`, `owner`, `property`, `rental`, `reporting`, `sales`, `tax`, `tenant`, `user_management`.

**`public.goose_db_version` (the Goose ledger)**:

The Goose tracking table lives in the `public` schema. Today it's owned by `maagi_user`. After this migration, `migration_role` will be the role *writing* to it on every migration run, so it makes sense for `migration_role` to own its own ledger.

- The **`public` SCHEMA stays owned by `postgres`** (Postgres default — never touched).
- Only the **`public.goose_db_version` TABLE** (and its backing sequence `goose_db_version_id_seq`) change owner to `migration_role`.
- `migration_role` is granted `USAGE ON SCHEMA public` so it can resolve the ledger.

This means nothing else in `public` is affected, and `postgres` retains schema-level admin authority on `public`.

**Deliverable**: `internal/infrastructure/database/migrations/20260614231327_create_migration_role_and_transfer_ownership.sql` following per-existing Goose conventions (StatementBegin/End, idempotent `DO $$ ... IF NOT EXISTS ...` blocks).

**Verification**:
- Apply against dev, then check ownership:
  ```sql
  -- Schemas
  SELECT nspname, pg_catalog.pg_get_userbyid(nspowner) AS owner
  FROM pg_namespace
  WHERE nspname IN (
      'app','audit_management','auth','documents_management','engagement',
      'files','financial','health_management','import_management',
      'maintenance','messaging','notifications','ocr','owner',
      'property','rental','reporting','sales','tax','tenant','user_management'
  )
  ORDER BY nspname;
  -- Expect: all 21 rows show owner='migration_role'

  -- Goose ledger
  SELECT relname, pg_catalog.pg_get_userbyid(relowner) AS owner
  FROM pg_class
  WHERE relname IN ('goose_db_version', 'goose_db_version_id_seq');
  -- Expect: both rows show owner='migration_role'

  -- Public schema (must stay postgres)
  SELECT nspname, pg_catalog.pg_get_userbyid(nspowner) AS owner
  FROM pg_namespace WHERE nspname = 'public';
  -- Expect: owner='postgres'

  -- Spot-check that app_user can still read existing tables
  SET ROLE app_user;
  SELECT COUNT(*) FROM tenant.organizations;  -- should succeed
  RESET ROLE;
  ```
- Apply against staging; confirm Goose succeeds and the running app continues functioning (existing grants on existing tables survive ownership change).
- Prod: migration runs on next deploy as `maagi_user` (still the configured user); no `.env` changes yet. Phase 3/4/5 switches the runner over.

**Acceptance gate before Phase 2**: All 21 schemas + `public.goose_db_version` owned by `migration_role` in dev + staging. Goose `up` and `down` both clean. Application traffic continues without errors on dev + staging.

### Phase 2 — Go config layer

**Status**: Pending
**Risk**: Low (additive, backwards-compatible)

- Add `Database.MigrationUser` / `Database.MigrationPassword` fields to `internal/shared/config/config.go`.
- `GetDatabaseDSN()` prefers migration creds when set, falls back to `DB_USER` / `DB_PASSWORD`.
- Update Vault policy `docker/vault/policies/maagi-api.hcl` to grant read on `secret/data/maagi/migration`.
- Update `loadSecretsFromVault()` to populate the migration fields.

**Verification**:
- Unit tests for the DSN fallback logic.
- Build clean against the existing maagi-api flows.

**Acceptance gate before Phase 3**: Migration container can connect with either `DB_USER` or `DB_MIGRATION_USER`; both paths exercised in tests.

### Phase 3 — Dev compose alignment

**Status**: Pending
**Risk**: Low (dev only; isolated from other envs)

Make `docker-compose.dev.yml` create the same role layering as prod:

1. Postgres still bootstraps with `POSTGRES_USER=maagi_user` (superuser).
2. After Goose migrations run, a local `maagi_app`-shaped user exists with `NOINHERIT` + `IN ROLE maagi_app` + `GRANT app_user TO maagi_app_dev WITH INHERIT FALSE, SET TRUE` (mirrors Vault's creation_statements).
3. The maagi-api dev profile connects as that local user (not as superuser).
4. Set `DB_EXECUTION_ROLE=app_user` so the existing `SET ROLE` middleware fires.
5. Migrations run via `GooseStartupCoordinator` at API startup with `migration_role` credentials — **same pattern as prod**.

**Verification**:
- Existing dev workflows (`make dev-services`, `make run-local`) work unchanged.
- The PR #545 bug scenario reproduces: a deliberately broken raw `app.DB.DB() + BeginTx` to read `tenant.organizations` fails in dev with `permission denied for schema tenant`. Confirms the parity is real.

**Acceptance gate before Phase 4**: Dev's behavior on a deliberately-broken cross-tenant read matches prod's behavior.

### Phase 4 — Staging compose alignment

**Status**: Pending
**Risk**: Low (staging only; rebuild on next deploy)

Mirror Phase 3 to `docker-compose.vps.yml`. Staging deploy workflows already rebuild the DB volume on rename — pickup is automatic after merge.

**Verification**:
- After staging deploy: confirm `maagi-api` runs as the maagi_app-shaped user.
- Confirm migration container runs as `migration_role`.
- Confirm `SET ROLE app_user` is observable via Postgres log or `pg_stat_activity`.

### Phase 5 — Deploy workflow plumbing for migration credentials

**Status**: Pending
**Risk**: Low-Medium (adds Vault KV writes + .env-build lines; opt-OUT defaults)

Decided: **migration credentials live in Vault KV at `secret/maagi/migration`** (see Decisions section). The deploy workflow reads them at deploy time and writes to `/opt/maagi/.env`.

**Vault KV setup** (one-time, before the first deploy of this phase):

```bash
# From [App Server] — Vault is reachable on maagi-network as maagi-vault:8200
# 1) Authenticate with a token that has write access to secret/maagi/*
docker exec -e VAULT_TOKEN=<admin-token> maagi-vault vault status

# 2) Write the migration credentials.
#    Use the migration_role password generated by Phase 1's migration.
docker exec -e VAULT_TOKEN=<admin-token> maagi-vault vault kv put \
  secret/maagi/migration \
  username="migration_role" \
  password="<password-generated-in-phase-1>"

# 3) Confirm the path is readable by the maagi-api AppRole
#    (no policy change needed — maagi-api.hcl already has
#     path "secret/data/maagi/*" { capabilities = ["read"] }).
docker exec -e VAULT_TOKEN=<admin-token> maagi-vault vault kv get \
  secret/maagi/migration
```

**Workflow changes**:
- `deploy-production-hetzner.yml` `Create App environment file` step adds two lines populating `DB_MIGRATION_USER` and `DB_MIGRATION_PASSWORD` from a CI-side Vault read (similar to how `BACKEND_IMAGE` and other secrets flow).
- `configs/deployment/env.template` (staging) gets `__DB_MIGRATION_USER__` and `__DB_MIGRATION_PASSWORD__` placeholders; the deploy workflow sed-substitutes from GHA secrets.
- Dev's `.env.dev.example` documents the local values (just `migration_role` + the password from Phase 1).

**Verification**:
- Next prod deploy populates the env, migrations run as `migration_role`, API runs unchanged.
- A force-failed deploy (intentionally wrong migration password) fails loud with a clear error — no silent fallback to `DB_USER`.

**Acceptance gate before Phase 6**: Prod migrations have run as `migration_role` for at least one deploy cycle without regression.

### Phase 6 — Integration test for NOINHERIT failure mode

**Status**: Pending
**Risk**: Low (test-only)

Decided: **testcontainer-go** for CI portability.

Add `internal/shared/infrastructure/database/role_parity_integration_test.go`:

- Uses `testcontainers-go` to spin up a real Postgres container.
- Bootstraps it with the same role layering as prod (apply Goose migrations + create a NOINHERIT maagi_app-shaped user).
- Runs a deliberately broken query (raw `*sql.DB` + cross-tenant SELECT) — asserts it fails with `permission denied for schema X`.
- Runs the same query through `database.RunInSystemContext` — asserts it succeeds.

This is the safety-net test that would have caught PR #545's bug pre-merge.

**Verification**:
- `make test-integration` runs the new test and passes.
- Test fails loudly if dev's role model regresses to superuser-only.

### Phase 7 — Remove superuser from runtime env

**Status**: Pending
**Risk**: Medium (changes the operator break-glass procedure)

Once Phases 1–5 are stable in prod for some bake period:

- Remove `DB_USER` / `DB_PASSWORD` (superuser) from the prod `.env` heredoc.
- API container has zero superuser credentials at runtime.
- Operator break-glass: `docker exec maagi-postgres psql -U maagi_user` via peer auth (no password needed).

**Acceptance gate**: This is the final step toward Phase 5.7 (root rotation). Once superuser is gone from `.env`, Vault can rotate the root password without breaking anything.

## Decisions

These are answers to the design questions that were open at PLAN seeding. They're settled now; phases reference them.

| Decision | Choice | Rationale |
|---|---|---|
| Where do migration credentials live? | **Vault KV at `secret/maagi/migration`** | Matches the [phase-5.7-validation-plan](../dynamic-credentials/phase-5.7-validation-plan.md) step 2 design. Existing `maagi-api.hcl` policy's `secret/data/maagi/*` glob already covers the path — no policy change needed. Setup instructions are in Phase 5. |
| How does dev run migrations as `migration_role`? | **Same as prod**: `GooseStartupCoordinator` at API startup, with `migration_role` credentials configured in dev `.env` | Dev should mirror prod's run-time behaviour. No dev-specific init container, no separate `make migrate` flow. The existing startup-coordinator path picks up `DB_MIGRATION_USER` from `.env` and runs migrations on each dev `make run-local`. |
| Integration test framework for Phase 6? | **testcontainers-go** | CI portability — no dependency on a local Postgres install on the runner; the test spins up its own ephemeral container with the exact role layering. Existing repo doesn't ship testcontainers yet, but it's the standard choice. |

## Risks + Mitigations

| Risk | Mitigation |
|---|---|
| Schema ownership transfer (Phase 1) is high blast radius | Migration is idempotent (`DO $$ ... IF NOT EXISTS ...`) and reversible via Goose Down. Apply against dev + staging first. |
| Dev/staging compose changes break developer workflows | Compose changes preserve `make dev-services` semantics. The role layering is additive, not replacement; dev still uses `maagi_user` for postgres bootstrap. |
| `ALTER DEFAULT PRIVILEGES` set by `maagi_user` won't affect objects created later by `migration_role` | Re-issue `ALTER DEFAULT PRIVILEGES` as `migration_role` after ownership transfer. Listed as a step in Phase 1's migration body. |
| Postgres dev-image healthcheck currently uses `maagi_user` | Healthcheck stays as `maagi_user` (superuser) for liveness only — doesn't affect app role layering. |

## Rollback

Per-phase:

- **Phase 1**: Goose Down restores schema ownership to original owner; drops `migration_role`.
- **Phase 2**: Code falls back to `DB_USER` / `DB_PASSWORD` when migration creds are empty — opt-in via env-var presence.
- **Phase 3/4**: Revert the compose changes; dev/staging fall back to superuser.
- **Phase 5**: Remove the `.env` lines; config-layer fallback handles it.
- **Phase 6**: Revert the test file.
- **Phase 7**: Restore `DB_USER` / `DB_PASSWORD` to the prod `.env` heredoc.

## References

- [DEPLOYMENT_PROPOSALS.md §Option A: migration_role](../../../deployment/releases/1.0/DEPLOYMENT_PROPOSALS.md) — full design rationale
- [dynamic-credentials/README.md](../dynamic-credentials/README.md) — phase numbering this fits into
- [dynamic-credentials/PROGRESS.md](../dynamic-credentials/PROGRESS.md) — Phase 8.3 task tracker (this work continues it)
- [phase-5.7-validation-plan.md](../dynamic-credentials/phase-5.7-validation-plan.md) — what's gated on this worktree completing
- PR #545 — the bug that motivated this worktree

## How to Use This Plan

Each phase is its own focused PR off `feat/dev-prod-role-parity`. PRs land on `main` directly (not stacked on each other) — each phase's deliverable is independently shippable. Status updates land in PROGRESS.md as each phase moves through pending → in-progress → verified.
