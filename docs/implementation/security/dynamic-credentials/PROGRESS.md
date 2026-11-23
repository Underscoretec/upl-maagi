# Implementation Progress Tracker

Last updated: 2026-03-22 (Phase 8.3: migration_role risk assessment added)

## Legend

- [ ] Not started
- [~] In progress
- [x] Complete
- [!] Blocked

---

## Phase 8: PostgreSQL Role Architecture (Do First)

### 8.4 — Helper Functions (Low Risk, No Breaking Changes)

- [x] **8.4.1** Create Goose migration `20260312000001_create_app_helper_functions.sql`
  - Create `app` schema
  - Create `app.current_tenant()` → returns `NULLIF(current_setting('app.current_tenant_id', true), '')::UUID`
  - Create `app.current_user_role()` → returns `current_setting('app.current_user_role', true)`
  - Grant EXECUTE to `maagi_app` (existing app role still has access)
  - `-- +goose Down`: drop functions, drop schema
  - **Test**: Connect as `maagi_app`, call `SELECT app.current_tenant()` — should return NULL (no context set). Set context, call again — should return UUID.

- [x] **8.4.2** Create Goose migration `20260312000004_migrate_rls_policies_to_helpers.sql`
  - Rewrite tenant_isolation policies on 5 high-traffic tables to use `app.current_tenant()`:
    - `owner.owners`
    - `property.properties`
    - `rental.leases`
    - `financial.invoices`
    - `user_management.users`
  - `-- +goose Down`: revert to inline `NULLIF(current_setting(...))` expressions
  - **Test**: `make test-integration` — all existing RLS tests must pass unchanged. Manual: verify tenant isolation still works on these 5 tables.
  - **Note**: Remaining tables migrated incrementally in future PRs. No urgency.

### 8.1 — Auth/Execution Role Separation

- [x] **8.1.1** Create Goose migration `20260312000002_create_app_user_role.sql`
  - `CREATE ROLE app_user NOLOGIN NOBYPASSRLS`
  - Grant USAGE on all 19 schemas to `app_user`
  - Grant CRUD on all existing tables + sequences to `app_user`
  - `ALTER DEFAULT PRIVILEGES` for future tables/sequences
  - Grant EXECUTE on functions in `app`, `audit_management` schemas
  - `GRANT app_user TO maagi_app` (allows `SET ROLE`)
  - `-- +goose Down`: revoke grants, drop role
  - **Test**: Connect as `maagi_app`, run `SET ROLE app_user`, query `owner.owners` — should work. `RESET ROLE`, query again — should also work (maagi_app still has direct grants at this point).

- [x] **8.1.2** Add `SET ROLE app_user` to TenantContextMiddleware
  - File: `internal/shared/presentation/middleware/tenant_context.go`
  - Add `rawTx.ExecContext(ctx, "SET ROLE app_user")` after `BeginTx`, before `set_config`
  - Add env var `DB_EXECUTION_ROLE` (default: `app_user`) for configurability
  - If `DB_EXECUTION_ROLE` is empty, skip `SET ROLE` (backward compat for dev)
  - **Test**:
    - `make test` — all unit tests pass
    - `make test-integration` — all integration tests pass
    - Manual: verify all 7 UI profiles load correctly (dashboard, navigation, data)
    - Manual: verify import, file upload/download, invoice generation work
    - Observe in `pg_stat_activity`: queries show `app_user` not `maagi_app`

- [x] **8.1.3** Add `SET ROLE app_user` to `RunInBackgroundRLSContext`
  - File: `internal/shared/infrastructure/database/tenant_context.go`
  - Same pattern: `SET ROLE` before `set_config` in background transaction
  - **Test**: Trigger a NATS event that writes to DB (e.g., import completion). Verify it succeeds.

- [x] **8.1.4** Local verification (replaces 24h staging soak)
  - Ran full integration test suite: all 6 SET ROLE tests pass
  - Started API locally with `DB_EXECUTION_ROLE=app_user` + NOINHERIT active
  - Confirmed: login, property listing, scheduler execution all succeed
  - Confirmed: zero `permission denied` errors after full scheduler cycle
  - PostgreSQL logs show `SET ROLE app_user` before every scheduler query

- [x] **8.1.4a** Fix background query bypass paths (see rls-table-inventory.md §4)
  - Implemented `RunInSystemContext` helper for cross-tenant system queries
  - Wrapped messaging scheduler (2 jobs), financial scheduler (2 jobs),
    schedule executor (ExecuteSchedule, ExecuteScheduleNow) in `RunInSystemContext`
  - Wired `SetDB(app.DB)` in bootstrap for all 3 components
  - Rental/tax schedulers are dead code (not bootstrapped) — no fix needed
  - **Test**: Shadow stack — rebuild image, verify no `permission denied` errors in logs

- [x] **8.1.5** Create Goose migration `20260312000005_revoke_direct_maagi_app_table_access.sql`
  - Three-part approach (PG16+ requires all three):
    1. `ALTER ROLE maagi_app NOINHERIT` — role-level inheritance off
    2. `GRANT app_user TO maagi_app WITH INHERIT FALSE, SET TRUE` — per-membership control
    3. Revoke direct table grants on all 19 schemas
  - Keep `USAGE ON SCHEMA` and `CONNECT` on database
  - `-- +goose Down`: restore INHERIT, re-grant memberships with INHERIT TRUE, re-grant tables
  - Fixed startup bypass: document template seeding wrapped in `RunInSystemContext`
  - **Key finding**: PG16+ `pg_auth_members.inherit_option` overrides role-level NOINHERIT
  - **Test** (all passing locally):
    - Bare `maagi_app` → `permission denied for table announcements`
    - `SET ROLE app_user` → queries work normally
    - API login, property listing, scheduler execution all succeed
    - Integration test `TestSetRole_BareMaagiAppBlocked` confirms enforcement

### 8.2 — Read-Only Role

- [x] **8.2.1** Create Goose migration `20260312000003_create_app_readonly_role.sql`
  - `CREATE ROLE app_readonly NOLOGIN NOBYPASSRLS`
  - Grant USAGE on all 19 schemas
  - Grant SELECT on all existing tables
  - `ALTER DEFAULT PRIVILEGES` for SELECT on future tables
  - Grant EXECUTE on `app.current_tenant()`, `app.current_user_role()`
  - `-- +goose Down`: revoke grants, drop role
  - **Test**: Connect as user with `GRANT app_readonly`, `SET ROLE app_readonly`. SELECT works, INSERT fails with permission denied.

### 8.3 — Migration Role (Deferred — Low Priority)

**Status**: Not started. Deferred because Phases 8.1, 5, and 6 already close the critical security gaps.

**Current state**: Migrations run as `maagi_user` (superuser) via `NewPostgresConnection()` in `cmd/api/main.go:91`. The superuser DSN lives in the API container's `.env` file. The `GooseStartupCoordinator` runs embedded Goose migrations at every app startup using this superuser connection, then a separate `NewAppPostgresConnection()` creates the RLS-subject connection for runtime queries.

**Security gap**: If the API container is compromised, the attacker gets superuser credentials from `.env`. The `migration_role` approach reduces this to a privileged-but-not-superuser credential. The init-container approach eliminates it entirely.

#### Superuser Operations Audit (Completed 2026-03-22)

Audited all SQL migrations in `internal/infrastructure/database/migrations/`. Findings:

**Strictly requires superuser (or database owner):**

| Operation | File | Notes |
|-----------|------|-------|
| `GRANT CONNECT ON DATABASE ... TO maagi_app` | `20260201160000_enable_rls_tenant_isolation.sql:29` | Requires DB owner. `migration_role` would need DB ownership or this grant done once by superuser. |

**Requires CREATEROLE (PG17 compatible):**

| Operation | File | Notes |
|-----------|------|-------|
| `CREATE ROLE maagi_app LOGIN PASSWORD ...` | `20260201160000:20` | PG16+ allows CREATEROLE to grant LOGIN+PASSWORD |
| `CREATE ROLE app_user NOLOGIN` | `20260312000002:18` | CREATEROLE sufficient |
| `CREATE ROLE app_readonly NOLOGIN` | `20260312000003:12` | CREATEROLE sufficient |
| `DROP ROLE IF EXISTS ...` (3 roles) | Various down migrations | Must be admin of the role |
| `ALTER ROLE maagi_app NOINHERIT/INHERIT` | `20260312000005:34,76` | Must be admin of the role |
| `GRANT role TO role` (6 statements) | `20260312000002`, `000003`, `000005` | Needs ADMIN option on granted role |
| `GRANT ... WITH INHERIT FALSE, SET TRUE` | `20260312000005:38-39` | PG16+ syntax, ADMIN on role |
| `COMMENT ON ROLE` (2 statements) | `20260312000002:73`, `000003:63` | Must be admin of the role |

**Requires CREATE on database (not superuser):**

| Operation | Count | Notes |
|-----------|-------|-------|
| `CREATE SCHEMA IF NOT EXISTS` | 22 statements across 13 files | `CREATE` privilege on DB sufficient |
| `CREATE EXTENSION IF NOT EXISTS uuid-ossp, btree_gin` | 2 statements in `20250828120000` | Trusted extensions on PG13+, no superuser needed |

**No special privileges (safe with schema ownership):**

| Operation | Count | Notes |
|-----------|-------|-------|
| `GRANT ... ON TABLES/SEQUENCES/FUNCTIONS` | 40+ statements | Owner of objects can grant |
| `ALTER DEFAULT PRIVILEGES` | 20+ statements across 9 files | Affects objects created by current role |
| `SECURITY DEFINER` functions | 5 functions in 2 files | Any schema owner can create |
| `CREATE TABLE/INDEX/TRIGGER` | All DDL | Schema owner sufficient |

**Security concern (not a privilege issue):**
- 3 `SECURITY DEFINER` functions in `20250912000002_audit_tenant_isolation.sql` lack `SET search_path`. If owned by superuser, they're vulnerable to search_path manipulation. Switching to `migration_role` ownership actually *improves* this.

**Audit conclusion**: Only 1 statement (`GRANT CONNECT ON DATABASE`) strictly requires superuser. All other operations work with a role that has: database ownership + `CREATEROLE` + `CREATE` on the database. On PG17, `migration_role` is **viable** with these privileges.

#### Approach Comparison: migration_role vs Init Container

##### Option A: migration_role (Evolve Current Framework)

Keep the existing `GooseStartupCoordinator` at-startup pattern. Replace `maagi_user` with a less-privileged `migration_role`.

**Implementation:**
1. Migration `20260312000006` creates `migration_role` as DB owner with `CREATEROLE` (run once as `maagi_user`)
2. Transfer schema ownership for all 19 schemas to `migration_role`
3. `GRANT app_user, app_readonly TO migration_role WITH ADMIN OPTION`
4. Go config reads `DB_MIGRATION_USER` / `DB_MIGRATION_PASSWORD` for the migration connection
5. Vault stores `migration_role` password at `secret/maagi/database/migration_password`
6. CI/CD `.env` template adds `DB_MIGRATION_USER=migration_role` + password from Vault

**Pros:**
- Minimal code changes — only `config.go` + `postgres.go` need a new DSN path
- No CI/CD pipeline restructuring — same deploy flow, just different credentials
- Backward compatible — falls back to `DB_USER` if `DB_MIGRATION_USER` is unset
- Incremental — can deploy and test without changing the deployment architecture
- `migration_role` is still less dangerous than superuser (can't `ALTER SYSTEM`, can't bypass RLS, can't `COPY FROM PROGRAM`, can't load extensions, can't access `pg_authid`)
- Proven pattern — industry standard for separating migration and app privileges
- `SECURITY DEFINER` functions owned by `migration_role` are safer than superuser-owned

**Cons:**
- Superuser DSN (`maagi_user`) remains in `.env` until root rotation (Phase 5.7) — `migration_role` password is added alongside, not replacing it
- `migration_role` is still highly privileged: DB owner + `CREATEROLE` can create login roles, alter passwords, drop schemas
- Schema ownership transfer (19 schemas) is a high-blast-radius migration — hard to partially revert
- Chicken-and-egg deployment: first deploy runs `20260312000006` as `maagi_user`, then `.env` must switch to `migration_role` for subsequent deploys
- `ALTER DEFAULT PRIVILEGES` set by `maagi_user` won't affect objects created by `migration_role` — need to re-issue as `migration_role` after ownership transfer
- The migration credential is still long-lived in the API container's `.env` (present for the entire container lifetime, not just during migration)

##### Option B: Init Container (Separate Migration Step)

Extract migrations from app startup into a dedicated short-lived container or pre-deploy step.

**Implementation:**
1. Create a separate Docker entrypoint (or a small wrapper binary) that only runs `GooseStartupCoordinator`
2. In `docker-compose.production.yml`, add an init service:
   ```yaml
   migrate:
     image: ${API_IMAGE}
     entrypoint: ["/app/api", "--migrate-only"]
     env_file: [.env]
     depends_on:
       postgres: { condition: service_healthy }
     restart: "no"
   api:
     depends_on:
       migrate: { condition: service_completed_successfully }
   ```
3. The migrate container uses short-lived Vault dynamic credentials (from `database/creds/maagi-migration-dynamic`) with a 5-minute TTL
4. The API container's `.env` no longer contains `DB_USER` / `DB_PASSWORD` (superuser) at all
5. Add `--migrate-only` flag to `cmd/api/main.go` that runs migrations and exits
6. CI/CD deploy step requests migration creds from Vault via OIDC, passes to migrate container

**Pros:**
- Complete credential separation — API container never sees superuser or migration credentials
- Short-lived credentials — migration creds exist only for the ~30s migration window, then Vault revokes them
- Can keep using `maagi_user` (superuser) for migrations — no need for schema ownership transfer or `migration_role` at all
- No `ALTER DEFAULT PRIVILEGES` issues — same user (`maagi_user`) creates objects as before
- Eliminates the attack surface entirely — a compromised API container has zero path to DDL privileges
- Clean separation of concerns — migrations are a deployment step, not a runtime concern

**Cons:**
- Requires CI/CD pipeline changes — Docker Compose needs init service, deploy workflow needs migration step
- More complex deployment orchestration — migration must complete before API starts, error handling for migration failures
- Need a `--migrate-only` flag or separate binary in the API image
- Vault dynamic role for migration needs superuser-level grants (same Vault database engine, new role)
- Docker Compose `service_completed_successfully` condition requires Compose v2.20+ (healthcheck-based alternative for older versions)
- Local dev workflow changes — developers need to either keep at-startup migrations (via feature flag) or run a migration step before `make run-local`
- Rolling deployments become more complex — must ensure migration completes before any new API instance starts (already the case with at-startup, but now it's an explicit ordering constraint)

##### Recommendation

**For the CI/CD pipeline update the user is preparing**: Option A (migration_role) is lower risk and can be deployed incrementally alongside the current system. It requires fewer pipeline changes and preserves the at-startup migration pattern that's already working.

**For the longer term**: Option B (init container) is architecturally cleaner but should be a separate initiative after the CI/CD update is stable. It can be combined with Phase 5.7 (root credential rotation) since both aim to remove superuser credentials from the running API.

**Suggested order**:
1. Deploy Option A (migration_role) — validate it works in production
2. Later, migrate to Option B (init container) — remove migration credentials from API container entirely
3. Then complete Phase 5.7 (root rotation) — Vault owns `maagi_user` password, nobody else does

#### Tasks

- [ ] **8.3.1** Create Goose migration `20260312000006_create_migration_role.sql`
  - `CREATE ROLE migration_role LOGIN PASSWORD '...' NOSUPERUSER CREATEDB CREATEROLE`
  - `ALTER DATABASE maagi_db OWNER TO migration_role` (needed for `GRANT CONNECT`)
  - Password stored in Vault at `secret/maagi/database/migration_password`
  - Transfer schema ownership for all 19 schemas
  - `GRANT app_user, app_readonly TO migration_role WITH ADMIN OPTION`
  - Re-issue `ALTER DEFAULT PRIVILEGES` as `migration_role` for all 19 schemas (so future objects get correct grants)
  - `-- +goose Down`: revert ownership to `maagi_user`, drop role
  - **Test**: Run `make test-integration` using `migration_role` as the migration DSN. All migrations apply cleanly.
  - **Note**: This migration itself runs as `maagi_user` (superuser). Future migrations run as `migration_role`.

- [ ] **8.3.2** Update `config.go` / `postgres.go` to support `DB_MIGRATION_USER`
  - New env vars: `DB_MIGRATION_USER`, `DB_MIGRATION_PASSWORD`
  - If set, `migrationDB` in `cmd/api/main.go:91` connects as `migration_role` instead of `DB_USER`
  - Falls back to `DB_USER` if not set (backward compat)
  - **Test**: `make test` with `DB_MIGRATION_USER` set and unset.

- [ ] **8.3.3** Update CI/CD and Vault
  - Store `migration_role` password in Vault at `secret/maagi/database/migration_password`
  - Update deploy workflow `.env` template with `DB_MIGRATION_USER` and `DB_MIGRATION_PASSWORD`
  - **Test**: Full deploy cycle — migrations run as `migration_role`, API runs as `maagi_app`/dynamic creds.

- [ ] **8.3.4** (Future) Extract migrations to init container
  - Add `--migrate-only` flag to `cmd/api/main.go` (runs `GooseStartupCoordinator` then exits)
  - Add `migrate` init service to `docker-compose.production.yml`
  - API container depends on `migrate: { condition: service_completed_successfully }`
  - Remove `DB_USER` / `DB_PASSWORD` from API container `.env` entirely
  - Migration container uses short-lived Vault dynamic creds (new `maagi-migration-dynamic` Vault role, 5min TTL)
  - Keep `DB_MIGRATION_USER` fallback in Go config for local dev (at-startup migrations still work)
  - **Test**: Deploy with init container, verify migrations complete before API starts, verify API has no superuser credentials

---

## Phase 5: Dynamic PostgreSQL Credentials

**Prerequisite**: Phase 8.1 complete (app_user role exists and SET ROLE works)

### 5.1-5.2 — Vault Database Engine Setup

- [x] **5.1-5.4** Scripted setup: `scripts/vault-dynamic-db-setup.sh`
  - Idempotent script covering: enable database engine, configure PG connection,
    create API + backup dynamic roles, update Vault policies
  - Smoke test: request creds, verify SET ROLE, revoke test creds
  - Run: `VAULT_TOKEN=... DB_HOST=... DB_SUPERUSER_PASS=... ./scripts/vault-dynamic-db-setup.sh setup`
  - Dynamic roles use `NOINHERIT` + `INHERIT FALSE` to match Phase 8 security model
  - Updated policy files: `docker/vault/policies/maagi-api.hcl`, `maagi-db-backup.hcl`
  - **Deployed to production 2026-03-13**:
    - Production DB: `DB_NAME=maagi_db`, `DB_SUPERUSER=maagi_user`, `DB_HOST=10.0.1.2`
    - Verified: dynamic user connects to PostgreSQL, `SET ROLE app_user` works, queries succeed
    - Test credentials revoked after verification

### 5.3 — Define Dynamic Roles

- [x] **5.3.1-5.3.2** (included in 5.1-5.4 script above)

- [x] **5.4.1-5.4.2** (included in 5.1-5.4 script above)

### 5.5 — Go Application Changes

- [x] **5.5.1** Implement `DynamicDBCredentialProvider`
  - File: `internal/shared/config/vault_dynamic_db.go`
  - Requests `database/creds/maagi-app-dynamic` at startup
  - Background goroutine renews lease at 2/3 TTL; requests fresh creds on failure
  - Feature flag: `USE_VAULT_DYNAMIC_DB=true` (default: false)
  - Wired into `config.Load()` — overrides `AppUser`/`AppPassword` with dynamic creds
  - Lifecycle: `cfg.StartDynamicCredentials()` / `cfg.StopDynamicCredentials()` in `main.go`
  - Uses existing minimal Vault HTTP client (no SDK dependency)

- [x] **5.5.2** Dynamic credential connector for connection pool
  - Custom `dynamicDSNConnector` implements `driver.Connector` — builds fresh DSN
    per-connection using current credentials from the provider
  - `NewAppPostgresConnection` auto-detects dynamic provider and uses `sql.OpenDB(connector)`
  - Connection max lifetime reduced to 30min (vs 1h TTL) to recycle stale connections
  - Existing connections valid until PostgreSQL `VALID UNTIL`; new ones use latest creds
  - Falls back to `sql.Open` with static DSN when provider is nil

- [x] **5.5.3** Local soak test + production deployment
  - Started API with `USE_VAULT_DYNAMIC_DB=true VAULT_ADDR=http://localhost:8200 VAULT_TOKEN=dev-root-token`
  - Verified: `pg_stat_activity` shows Vault-generated usernames (`v-token-maagi-ap-...`)
  - Verified: login, property listing, scheduler execution all succeed with dynamic creds
  - Verified: bare dynamic user (without SET ROLE) gets `permission denied` — security model intact
  - Verified: `maagi_app` connections only for migration pool; app pool uses dynamic creds
  - **Deployed to production 2026-03-13**: `USE_VAULT_DYNAMIC_DB=true` in `.env`
  - Added `USE_VAULT_DYNAMIC_DB=true` to deploy workflow `.env` template (was missing, causing flag loss on redeploy)
  - Fixed log redaction: truncated username to 12 chars, removed lease ID from log output

### 5.6 — Vault Agent Dynamic Backup Creds

- [x] **5.6.1** Update `configs/vault/agent/agent.hcl` template
  - Added second template block rendering `backup-dynamic-creds.env` from `database/creds/maagi-backup-dynamic`
  - Template renders both `PGUSER`/`PGPASSWORD` (libpq) and `POSTGRES_USER`/`POSTGRES_PASSWORD` (backup image)
  - Vault Agent auto-renews the lease and re-renders on credential change
  - Mounted template in `docker-compose.production-db.yml` vault-agent volumes
  - **Fix**: Changed `perms` from `0640` to `0644` — Vault Agent runs as root, backup container reads as non-root (0640 caused permission denied)

- [x] **5.6.2** Update production backup containers to use dynamic credentials
  - `docker-compose.production.yml`: Added optional env_file for dynamic creds with static fallback
  - `docker-compose.production-db.yml`: Added optional env_file, backup image reads `POSTGRES_USER`/`POSTGRES_PASSWORD` from rendered file
  - Removed `DB_APP_PASSWORD` from `db-secrets.env.tpl` — replaced by dynamic credentials
  - **Test**: Full backup + restore cycle with dynamic creds (deferred to production deployment)

### 5.7 — Root Credential Rotation (HIGH RISK — Last)

- [ ] **5.7.1** Pre-rotation checklist
  - [ ] Vault is backed up (file storage snapshot)
  - [ ] Dynamic creds working for API (48h soak passed)
  - [ ] Dynamic creds working for backup (full cycle tested)
  - [ ] Emergency access plan documented (unseal keys accessible)

- [ ] **5.7.2** Rotate root credentials
  ```bash
  vault write -force database/rotate-root-credentials/maagi-postgres
  ```
  - After this, Vault owns the `maagi_user` password. Nobody else knows it.
  - **Test**: `vault read database/config/maagi-postgres` — confirms rotation. Direct `psql -U maagi_user` with old password fails.

- [ ] **5.7.3** Remove static credentials from Vault KV
  - Remove `app_password` from `secret/maagi/database`
  - Remove `DB_APP_PASSWORD` from Vault Agent template
  - Remove `ALTER ROLE` step from CI/CD workflow entirely
  - **Test**: Full deploy cycle — no password-related steps, no errors.

---

## Phase 6: GitHub Actions OIDC

**Prerequisite**: ~~TLS enabled on Vault~~ (Not needed — GHA runners connect via Tailscale VPN, reaching Vault at `http://<app-server-tailscale-ip>:8200` directly)

### 6.1-6.3 — Vault OIDC Setup

- [x] **6.1** Created `scripts/vault-oidc-setup.sh` — idempotent setup script
  - Enables JWT auth backend, configures GitHub OIDC discovery URL
  - Creates `deploy` role bound to `repo:ethoscloud/maagi:ref:refs/heads/main`, TTL 15m
  - Writes `deploy` policy (read-only: `secret/data/maagi/deployment/*`, `secret/data/maagi/database`)
  - Stores server connection details in Vault KV at `secret/maagi/deployment/servers`
  - Commands: `setup`, `test`, `status`, `teardown`
  - Run: `VAULT_TOKEN=... DB_VPS_USER=... DB_VPS_HOST=... DB_VPS_PRIVATE_IP=... APP_VPS_USER=... APP_VPS_HOST=... APP_VPS_PRIVATE_IP=... ./scripts/vault-oidc-setup.sh setup`

- [x] **6.2** Created `docker/vault/policies/deploy-policy.hcl`
  - Minimal read-only policy for deploy jobs
  - Paths: `secret/data/maagi/deployment/*` and `secret/data/maagi/database`

- [x] **6.3** Deploy role and KV config (handled by setup script)
  - Bound to `repo:ethoscloud/maagi:ref:refs/heads/main`
  - Audience: `https://github.com/ethoscloud`
  - **Test**: `vault-oidc-setup.sh test` validates JWT auth, role, policy, KV config

### 6.4-6.5 — CI/CD Workflow Update

- [x] **6.4** Updated `deploy-production-hetzner.yml`
  - Added `permissions: { id-token: write, contents: read, packages: read }` to both jobs
  - Added "Authenticate to Vault via OIDC" step after Tailscale in both jobs:
    - Requests GitHub OIDC token with audience `https://github.com/ethoscloud`
    - Exchanges for Vault token at `http://${{ secrets.APP_VPS_HOST }}:8200/v1/auth/jwt/login`
  - Added "Read deployment config from Vault" step reading `secret/data/maagi/deployment/servers`
  - Replaced `${{ secrets.DB_VPS_USER }}` → `${{ env.DB_VPS_USER }}` (and similar for DB_VPS_HOST, DB_VPS_PRIVATE_IP, APP_VPS_USER, APP_VPS_PRIVATE_IP)
  - `APP_VPS_HOST` remains a GitHub secret (chicken-and-egg: needed as Vault OIDC target)

- [x] **6.5** Added `backup-dynamic-creds.env.tpl` to Vault Agent configs SCP step

### 6.6 — Secrets Inventory After OIDC

| Secret | Action | Reason |
|--------|--------|--------|
| `TS_OAUTH_CLIENT_ID/SECRET` | **Keep** | Needed before Tailscale (before Vault reachable) |
| `GITHUB_TOKEN` | **Keep** | GitHub-provided |
| `VAULT_ROLE_ID/SECRET_ID` | **Keep** | Written to `.env` for API container AppRole |
| `VAULT_DB_ROLE_ID/SECRET_ID` | **Keep** | Written to DB server for Vault Agent |
| `APP_VPS_HOST` | **Keep** | Needed as Vault OIDC target (chicken-and-egg) |
| `DB_VPS_USER/HOST` | **Remove** | Now read from Vault via OIDC |
| `APP_VPS_USER` | **Remove** | Now read from Vault via OIDC |
| `DB_VPS_PRIVATE_IP` | **Remove** | Now read from Vault via OIDC |
| `APP_VPS_PRIVATE_IP` | **Remove** | Now read from Vault via OIDC |

- [x] **6.6.1** Remove static secrets from GitHub repository settings
  - **Completed 2026-03-13**: Removed 5 secrets after successful OIDC deploy cycle
  - Removed: `DB_VPS_USER`, `DB_VPS_HOST`, `DB_VPS_PRIVATE_IP`, `APP_VPS_USER`, `APP_VPS_PRIVATE_IP`
  - Deploy verified end-to-end with OIDC + Vault-stored config
  - **Rollback**: Re-add manually if needed

---

## Phase 9: RLS Expansion — Close the 101-Table Gap

**Design doc**: [../rls-expansion-plan.md](../rls-expansion-plan.md)
**Prerequisite**: Phase 8.1 complete (SET ROLE enforced) + Phase 8.4 (helper functions)

### 9.1 — Wave 1: P0 Sensitive Financial & Document Tables (22 tables)

- [ ] **9.1.1** Create migration `20260318000001_rls_wave1_owner_financial_docs.sql`
  - Enable RLS + FORCE + `tenant_isolation` policy using `app.current_tenant()` on:
    - owner: `owner_statements`, `owner_rental_incomes`, `owner_adjustments`, `payment_schedules`,
      `management_agreements`, `agreement_amendments`, `agreement_templates`, `agreement_notifications`,
      `agreement_metrics`, `tenant_payment_status`, `legal_documents`, `owner_messages`,
      `owner_activities`, `owner_group_members`, `encryption_audit`
    - financial: `commissions`, `recurring_invoice_schedules`, `invoice_html_templates`, `revenues`
    - documents_management: `documents`, `templates`
    - notifications: `notifications`
  - **Test**: `make test-integration` + manual smoke test all 7 UI profiles

### 9.2 — Wave 2: P1 Business Data & Messaging (25 tables)

- [ ] **9.2.1** Create migration `20260318000002_rls_wave2_rental_messaging.sql`
  - Enable RLS + FORCE + policy on:
    - rental: `tenant_profiles`, `renter_activations`, `renter_activation_attempts`,
      `renter_activation_notifications`, `bulk_import_jobs`, `bulk_import_records`,
      `bulk_import_validation_reports`, `lease_parties`, `prospect_lifecycle_events`, `vetting_workflows`
    - messaging: `announcements`, `announcement_acknowledgments`, `conversations`, `messages`,
      `conversation_participants`, `message_templates`, `schedule_definitions`, `tenant_schedules`,
      `schedule_execution_history`
    - documents_management: `template_versions`, `template_variables`, `document_sequences`
    - user_management: `departments`, `team_invitations`, `role_audit_log`
  - **Test**: Same as 9.1.1

### 9.3 — Wave 3: P2 Auth, Tax, Health, Reporting (21 tables)

- [ ] **9.3.1** Create migration `20260318000003_rls_wave3_auth_tax_health.sql`
  - Enable RLS + FORCE + policy on:
    - user_management: `activation_codes`, `magic_links`, `onboarding_progress`, `otp_codes`,
      `password_reset_tokens`, `role_hierarchy`, `tenant_policy_overrides`, `user_sessions`
    - auth: `api_keys`, `passkey_credentials`, `passkey_sessions`
    - tax: `tax_accounts`, `tax_account_management_periods`
    - property: `property_code_audit`
    - tenant: `registrations`
    - health_management: `health_metrics`, `service_health_snapshots`, `tenant_health_scores`
    - reporting: `platform_analytics_snapshots`, `tenant_usage_analytics`
    - audit_management: `authorization_decisions`
  - **Test**: Same as 9.1.1

### 9.4 — Wave 4: Fix FORCE + Migrate Remaining Policies (11 + ~30 tables)

- [ ] **9.4.1** Create migration `20260318000004_rls_wave4_force_and_policy_migration.sql`
  - Add missing FORCE on 11 tables: `rental.lease_amendments`, `rental.lease_transfers`,
    `rental.lease_party_events`, `financial.agency_accounts`, `documents_management.brand_settings`,
    `documents_management.document_automation_settings`, `engagement.engagements`,
    `sales.listings`, `sales.offers`, `sales.viewings`, `sales.transactions`
  - Migrate ~30 remaining inline `NULLIF(current_setting(...))` policies to `app.current_tenant()`
  - **Test**: Same as 9.1.1

### 9.5 — Wave 5: Add tenant_id to FK-Only Tables (Future)

- [ ] **9.5.1** Design migration plan for ~20 FK-only tables
  - Add `tenant_id` column, backfill from parent, add NOT NULL, enable RLS
  - Update GORM models to include TenantID field
  - Separate migration per schema to limit blast radius

---

## Phase 7: Backup Improvements

- [ ] **7.3.1** Add backup encryption
  - Store encryption key in Vault at `secret/maagi/backup-encryption`
  - Render via Vault Agent template
  - `pg_dump | gzip | gpg --symmetric` pipeline
  - **Test**: Encrypted backup → decrypt → restore → verify data integrity

- [ ] **7.3.2** Add backup restore procedure documentation
  - Decryption steps, credential retrieval, restore commands
  - **Test**: Tabletop exercise with team

---

## Deployment Schedule (Proposed)

| Week | Tasks | Risk |
|------|-------|------|
| 1 | 8.4.1, 8.1.1, 8.2.1 (migrations: helper functions, app_user, app_readonly) | Low |
| 1 | 8.4.2 (migrate 5 policies to helpers) | Low |
| 1 | 8.1.2, 8.1.3 (SET ROLE in middleware + background context) | Medium |
| 2 | 8.1.4 (staging 24h soak) | — |
| 2 | 8.1.5 (revoke direct maagi_app access) — **staging first** | High |
| 2 | Production deploy of Phase 8.1 | High |
| 3 | 5.1-5.4 (Vault database engine, dynamic roles, policies) | Low |
| 3 | 5.5.1-5.5.2 (Go dynamic credential provider) | Medium |
| 4 | 5.5.3 (staging 48h soak with dynamic creds) | — |
| 4 | 5.6 (Vault Agent dynamic backup creds) | Medium |
| 5 | Production deploy of Phase 5 (dynamic creds) — **DEPLOYED 2026-03-13** | Medium |
| 5 | 5.7 (root credential rotation) | High |
| 6 | 6.1-6.5 (OIDC setup + CI/CD update) — **DEPLOYED** | Medium |
| 6 | 6.6.1 (remove static GitHub secrets) — **COMPLETED 2026-03-13** | High |
| 7 | 7.3 (backup encryption) | Low |
| 7 | 8.3.1 (migration_role creation + schema ownership transfer) | High |
| 7 | 8.3.2-8.3.3 (Go config + CI/CD + Vault secret) | Medium |
| Future | 8.3.4 (init container extraction — separate initiative) | Medium |

## Notes

- All Goose migrations use `-- +goose StatementBegin` / `-- +goose StatementEnd`
  for `DO $$` blocks
- All migrations include `-- +goose Down` for rollback
- Feature flags (`USE_VAULT_DYNAMIC_DB`, `DB_EXECUTION_ROLE`) allow gradual rollout
  without code-level rollback
- No migration deletes data or drops tables
- The `migration_role` (8.3) is deferred because Phases 8.1/5/6 already close critical
  gaps. An init-container approach (8.3.3) may be preferable to a dedicated migration role.
  See risk assessment in §8.3 above before proceeding.
