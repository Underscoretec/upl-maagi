# Vault Dynamic Credentials & GitHub OIDC Implementation Plan

Last updated: 2026-03-12

## Context

This plan builds on the existing [Vault Production Plan](./vault-production-plan.md) (phases 1-4),
which migrated static secrets from `.env` files into Vault KV v2 with AppRole auth. That work
is complete and running in production.

**Remaining issues this plan addresses:**

1. **Passwords at rest** — Vault Agent renders DB credentials to a file (even on tmpfs) that
   PostgreSQL and backup containers consume. Any container with access to the shared volume
   can read all secrets.
2. **Static DB credentials** — A single long-lived `maagi_app` password is shared between
   Vault, Vault Agent, CI/CD, and PostgreSQL. Rotating it requires coordinated changes
   across all four. The `cut -d= -f2` truncation bug (2026-03-12) was a direct consequence
   of this fragile flow.
3. **Static GitHub secrets** — CI/CD workflows authenticate via SSH keys and static secrets
   stored in GitHub repository settings. Compromise of the repo settings exposes production.
4. **Static S3 backup credentials** — Long-lived Hetzner Object Storage keys sit in Vault
   but never rotate.

## Proposal Source

Adapted from the reference architecture in `secure_saas_vault_postgres_oidc_backups.md`, which
describes dynamic credentials via Vault's database secrets engine, GitHub OIDC for CI/CD, and
Vault-issued S3 credentials for backups.

## Current State (as of 2026-03-12)

| Component | Status |
|-----------|--------|
| Vault production mode (file storage, AppRole) | Running |
| KV v2 secrets for all 15 secrets | Running |
| Go config loads from Vault via AppRole | Running |
| Vault Agent on DB server (AppRole, template rendering) | Running |
| DB secrets on tmpfs volume (no persistent disk) | Pending deploy |
| PostgreSQL `POSTGRES_PASSWORD_FILE` | Pending deploy |
| CI/CD reads secrets from Vault Agent container | Pending deploy |
| `ALTER ROLE` only on first role creation | Pending deploy |

## Architecture Overview

```
                     GitHub Actions
                           │
                           │ OIDC token (no static secrets)
                           ▼
                        Vault ──────────────────┐
                           │                    │
             ┌─────────────┼─────────────┐      │
             │             │             │      │
      dynamic DB      dynamic DB    S3 creds   │
      credentials     credentials   (backup)   │
      (1h TTL)        (1h TTL)                  │
             │             │             │      │
             ▼             ▼             ▼      │
         API server    DB server    Backup      │
             │         (Vault Agent) container  │
             │             │             │      │
             ▼             ▼             ▼      │
          PostgreSQL ◄─────┘       S3 Storage   │
                                                │
                     deploy / migrate ◄─────────┘
```

### What Changes

| Area | Before | After |
|------|--------|-------|
| DB auth | Static `maagi_app` password in Vault KV | Vault database engine creates temp users with TTL |
| CI/CD auth | SSH keys + static secrets in GitHub | OIDC JWT → Vault → short-lived token |
| Backup S3 | Static keys in Vault KV | Vault-issued temp credentials (or keep static with rotation policy) |
| Password rotation | Manual, error-prone, breaks deploys | Automatic — Vault handles TTL and renewal |
| Vault Agent role | Renders static secrets to file | Requests dynamic DB lease, renders temp creds |

---

## Phase 5: Dynamic PostgreSQL Credentials

**Goal**: Replace the static `maagi_app` password with Vault-generated temporary database
users. Vault creates a new PostgreSQL role on each lease request, with a configurable TTL.

### 5.1 Enable Vault Database Secrets Engine

On the app server:

```bash
vault secrets enable database
```

### 5.2 Configure PostgreSQL Connection

Vault needs a privileged connection to PostgreSQL to create/revoke temp roles.
Use the existing `maagi_user` (superuser) over the private network:

```bash
vault write database/config/maagi-postgres \
  plugin_name="postgresql-database-plugin" \
  allowed_roles="maagi-app-role,maagi-backup-role" \
  connection_url="postgresql://{{username}}:{{password}}@<DB_PRIVATE_IP>:5432/maagi_db?sslmode=require" \
  username="maagi_user" \
  password="<current_maagi_user_password>" \
  password_authentication="scram-sha-256"
```

**Important**: After writing this config, rotate the root credentials so Vault
owns the superuser password and the original value is no longer valid:

```bash
vault write -force database/rotate-root-credentials/maagi-postgres
```

### 5.3 Define Dynamic Roles

**Application role** (for API server):

```bash
vault write database/roles/maagi-app-role \
  db_name="maagi-postgres" \
  creation_statements="
    CREATE ROLE \"{{name}}\" LOGIN PASSWORD '{{password}}'
      VALID UNTIL '{{expiration}}'
      IN ROLE maagi_app;
    COMMENT ON ROLE \"{{name}}\" IS 'Vault-generated dynamic credential';
  " \
  revocation_statements="
    REASSIGN OWNED BY \"{{name}}\" TO maagi_user;
    DROP ROLE IF EXISTS \"{{name}}\";
  " \
  default_ttl="1h" \
  max_ttl="24h"
```

Key design points:

- `IN ROLE maagi_app` — the temp user inherits all grants/RLS policies of `maagi_app`.
  No need to duplicate GRANT statements.
- `VALID UNTIL '{{expiration}}'` — PostgreSQL enforces expiry even if Vault fails to revoke.
- `REASSIGN OWNED BY` in revocation prevents orphaned objects.
- 1h TTL with 24h max — the API's Vault client renews the lease automatically.

**Backup role** (for DB server backup container):

```bash
vault write database/roles/maagi-backup-role \
  db_name="maagi-postgres" \
  creation_statements="
    CREATE ROLE \"{{name}}\" LOGIN PASSWORD '{{password}}'
      VALID UNTIL '{{expiration}}';
    GRANT SELECT ON ALL TABLES IN SCHEMA public, tenant, user_management,
      property_management, rental_management, financial_management,
      maintenance_management, reporting, file_management TO \"{{name}}\";
  " \
  revocation_statements="
    DROP ROLE IF EXISTS \"{{name}}\";
  " \
  default_ttl="2h" \
  max_ttl="4h"
```

### 5.4 Update Vault Policies

**`maagi-api` policy** — add database credential access:

```hcl
# Dynamic database credentials
path "database/creds/maagi-app-role" {
  capabilities = ["read"]
}

# Lease renewal
path "sys/leases/renew" {
  capabilities = ["update"]
}
```

**`maagi-db-backup` policy** — add backup credential access:

```hcl
# Dynamic database credentials for backup
path "database/creds/maagi-backup-role" {
  capabilities = ["read"]
}

path "sys/leases/renew" {
  capabilities = ["update"]
}
```

### 5.5 Update Go Application Config

Modify `internal/shared/config/config.go` to request dynamic credentials:

```go
// After static KV loading, request dynamic DB credentials if database engine is available
func (vc *VaultClient) getDynamicDBCredentials() (user, password string, leaseDuration int, err error) {
    secret, err := vc.client.Read("database/creds/maagi-app-role")
    if err != nil {
        return "", "", 0, fmt.Errorf("vault dynamic DB creds: %w", err)
    }
    return secret.Data["username"].(string),
           secret.Data["password"].(string),
           secret.LeaseDuration,
           nil
}
```

The application must:

1. Request credentials at startup
2. Renew the lease before TTL expires (use Vault SDK's `LifetimeWatcher`)
3. On renewal failure, request new credentials and reconnect

**Connection pool handling**: When credentials rotate, existing connections authenticated
with the old credentials remain valid until PostgreSQL's `VALID UNTIL` expires. New
connections use new credentials. This means:

- Set `VALID UNTIL` slightly longer than TTL (Vault does this automatically)
- The Go connection pool (`database/sql`) creates new connections with current creds
- Old connections drain naturally

### 5.6 Update Vault Agent Template (DB Server)

Replace the static password template with a dynamic credential request:

```hcl
# configs/vault/agent/agent.hcl
template {
  contents = <<-EOF
    {{ with secret "database/creds/maagi-backup-role" }}
    PGUSER={{ .Data.username }}
    PGPASSWORD={{ .Data.password }}
    {{ end }}
    {{ with secret "secret/data/maagi/s3-backup" }}
    S3_ACCESS_KEY_ID={{ .Data.data.access_key }}
    S3_SECRET_ACCESS_KEY={{ .Data.data.secret_key }}
    {{ end }}
  EOF
  destination = "/vault/secrets/db-secrets.env"
  perms       = 0640
}
```

The Vault Agent automatically renews the database lease and re-renders the template
when credentials change.

### 5.7 PostgreSQL Connection for Vault

Vault needs to reach PostgreSQL on the DB server to create/revoke roles.
This is already possible — PostgreSQL listens on `0.0.0.0:5432` and the servers
communicate over Hetzner's private network.

**Firewall verification**: Ensure the DB server firewall allows port 5432 from
the app server's private IP (this should already be in place).

### 5.8 Cleanup: Remove Static maagi_app Password

Once dynamic credentials are working:

1. Remove `app_password` from `vault kv secret/maagi/database`
2. Remove `DB_APP_PASSWORD` from Vault Agent template
3. Remove `POSTGRES_PASSWORD_FILE` (no longer needed — postgres superuser
   password managed by Vault after root rotation)
4. Remove the `ALTER ROLE maagi_app` step from CI/CD entirely
5. Keep the `maagi_app` role in PostgreSQL as the **parent role** that temp
   users inherit from (`IN ROLE maagi_app`)

---

## Phase 6: GitHub Actions OIDC Authentication

**Goal**: Eliminate static secrets from GitHub repository settings. CI/CD
authenticates to Vault via OIDC, receives a short-lived token, and uses it
for deployment operations.

### 6.1 Enable JWT Auth in Vault

```bash
vault auth enable jwt
```

### 6.2 Configure GitHub OIDC Provider

```bash
vault write auth/jwt/config \
  oidc_discovery_url="https://token.actions.githubusercontent.com" \
  bound_issuer="https://token.actions.githubusercontent.com"
```

### 6.3 Create Deploy Role

```bash
vault write auth/jwt/role/maagi-deploy \
  role_type="jwt" \
  bound_audiences="https://github.com/ethoscloud" \
  bound_subject="repo:ethoscloud/maagi:ref:refs/heads/main" \
  user_claim="sub" \
  policies="deploy-policy" \
  ttl="15m" \
  max_ttl="30m"
```

**Bound subject** restricts to the `main` branch of the MAAGI repo. Pushes
to other branches or forks cannot authenticate.

### 6.4 Deploy Policy

```hcl
# Policy: deploy-policy
# Used by GitHub Actions CI/CD via OIDC

# Read database config for health checks
path "database/creds/maagi-app-role" {
  capabilities = ["read"]
}

# Read deployment-related secrets (if any)
path "secret/data/maagi/deployment/*" {
  capabilities = ["read"]
}

# No write access to production secrets
```

### 6.5 Update GitHub Actions Workflow

```yaml
# .github/workflows/deploy-production-hetzner.yml
permissions:
  id-token: write
  contents: read

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Authenticate to Vault via OIDC
        id: vault-auth
        run: |
          # Request OIDC token from GitHub
          OIDC_TOKEN=$(curl -sS -H "Authorization: bearer $ACTIONS_ID_TOKEN_REQUEST_TOKEN" \
            "$ACTIONS_ID_TOKEN_REQUEST_URL&audience=https://github.com/ethoscloud" | jq -r '.value')

          # Exchange for Vault token
          VAULT_TOKEN=$(curl -sS --request POST \
            --data "{\"role\":\"maagi-deploy\",\"jwt\":\"$OIDC_TOKEN\"}" \
            "${{ secrets.VAULT_ADDR }}/v1/auth/jwt/login" | jq -r '.auth.client_token')

          echo "VAULT_TOKEN=$VAULT_TOKEN" >> "$GITHUB_ENV"
          echo "::add-mask::$VAULT_TOKEN"
```

### 6.6 Secrets That Can Be Removed from GitHub

After OIDC is working, these GitHub repository secrets can be removed:

| Secret | Replacement |
|--------|-------------|
| `DB_VPS_USER` | Read from Vault `secret/maagi/deployment` |
| `DB_VPS_HOST` | Read from Vault `secret/maagi/deployment` |
| `APP_VPS_USER` | Read from Vault `secret/maagi/deployment` |
| `APP_VPS_HOST` | Read from Vault `secret/maagi/deployment` |

**Keep in GitHub**: `VAULT_ADDR` (the Vault endpoint URL — not a secret, just
infrastructure config). SSH keys for server access may still need to be in
GitHub unless you switch to Vault SSH certificate signing (future enhancement).

### 6.7 Vault Network Access for GitHub Actions

GitHub Actions runners need to reach Vault over the internet. This requires:

1. Vault listener bound to the public interface (or reverse proxy)
2. TLS enabled (mandatory for public exposure)
3. Firewall: allow port 8200 from GitHub Actions IP ranges, or use Traefik
   with a `/v1/auth/jwt/login` route only

**Recommended approach**: Add a Traefik route that proxies only the
`/v1/auth/jwt/login` endpoint to Vault. All other Vault paths remain
internal-only. This minimizes the attack surface.

---

## Phase 7: Backup Credential Improvements

### 7.1 Dynamic S3 Credentials (If Supported)

Hetzner Object Storage uses static access keys — it does not support
IAM-style temporary credentials like AWS STS. Dynamic S3 credentials
via Vault's AWS secrets engine are **not applicable** here.

**Alternative**: Vault KV with rotation policy. Create a scheduled job
that rotates the Hetzner S3 keys periodically and updates Vault:

```bash
# Rotation script (run monthly or on-demand)
# 1. Create new Hetzner S3 key via API
# 2. Update Vault: vault kv put secret/maagi/s3-backup access_key=... secret_key=...
# 3. Delete old Hetzner S3 key
```

### 7.2 Dynamic DB Credentials for Backup

This is covered by Phase 5 — the backup container gets its own dynamic
PostgreSQL credentials via `database/creds/maagi-backup-role` with
read-only access and a 2h TTL.

### 7.3 Backup Encryption

Add GPG encryption before S3 upload:

```bash
pg_dump -h postgres -U "$PGUSER" maagi_db \
  | gzip \
  | gpg --symmetric --cipher-algo AES256 --passphrase-file /run/secrets/backup-encryption-key \
  > backup.sql.gz.gpg
```

The encryption key is stored in Vault at `secret/maagi/backup-encryption`
and rendered by Vault Agent.

---

## Rollout Order

| Step | Phase | Description | Risk | Reversible? |
|------|-------|-------------|------|-------------|
| 1 | 5.1-5.2 | Enable database engine, configure connection | Low | Yes (disable engine) |
| 2 | 5.3 | Define dynamic roles | Low | Yes (delete roles) |
| 3 | 5.4 | Update Vault policies | Low | Yes (revert policies) |
| 4 | 5.5 | Update Go app to use dynamic creds | Medium | Yes (fall back to KV) |
| 5 | — | **Verify**: API connects with dynamic creds, leases renew | — | — |
| 6 | 5.6 | Update Vault Agent for dynamic backup creds | Medium | Yes (revert template) |
| 7 | — | **Verify**: Backup runs with dynamic creds | — | — |
| 8 | 5.2 | Rotate root credentials (`maagi_user`) | **High** | No (Vault owns it) |
| 9 | 5.8 | Remove static `maagi_app` password from KV | Medium | Yes (re-add) |
| 10 | 6.1-6.5 | Set up OIDC auth and update CI/CD | Medium | Yes (revert workflow) |
| 11 | 6.6 | Remove static secrets from GitHub | **High** | Re-add manually |
| 12 | 7.3 | Add backup encryption | Low | Yes (remove gpg step) |

**Critical checkpoints** before proceeding:

- After step 5: Confirm the API is connecting successfully with dynamic credentials
  and that lease renewal works across a full TTL cycle (1 hour minimum observation).
- After step 7: Run a full backup + restore test with dynamic credentials.
- After step 8: Root rotation is irreversible. Vault becomes the sole owner of the
  superuser password. Ensure Vault is stable and backed up first.
- After step 10: Test a full CI/CD deploy cycle before removing static secrets.

---

## Impact on Current Issues

| Issue | How This Resolves It |
|-------|---------------------|
| Password truncation (`cut -d= -f2`) | Eliminated — no password parsing in CI/CD |
| Secrets file at rest on DB server | Eliminated — Vault Agent requests dynamic creds, no static passwords |
| `ALTER ROLE` on every deploy | Eliminated — Vault creates/destroys temp roles automatically |
| Password mismatch after deploy | Eliminated — no shared static password to get out of sync |
| Manual password rotation | Eliminated — Vault handles TTL-based rotation |
| Static secrets in GitHub | Eliminated — OIDC provides short-lived tokens |

## Prerequisites

- Vault running in production mode (Phase 1-2 from vault-production-plan.md) ✅
- PostgreSQL accessible from Vault over private network ✅
- `maagi_app` role exists with proper RLS grants ✅
- Vault Agent running on DB server ✅
- TLS on Vault (required before Phase 6 — public OIDC endpoint)

---

## Phase 8: PostgreSQL Role Architecture Improvements

**Source**: `postgres_rls_saas_architecture.md` proposes a full role hierarchy with
separated authentication and execution roles, dedicated migration/worker/readonly/admin
roles, and advanced RLS patterns.

### 8.0 Current MAAGI RLS State (What Already Exists)

MAAGI already has a mature RLS implementation:

| Feature | Status | Implementation |
|---------|--------|----------------|
| Tenant isolation via RLS | Done | 25+ tables across 10+ schemas |
| `FORCE ROW LEVEL SECURITY` | Done | All RLS-enabled tables |
| Per-request tenant context | Done | `SET LOCAL` via `set_config('app.current_tenant_id', $1, true)` in transaction |
| Dual DB connections | Done | Superuser (`maagi_user`) for migrations, app user (`maagi_app`) for requests |
| GORM SavepointConnPool | Done | Error isolation within RLS transactions |
| Platform admin cross-tenant read | Done | `tenant.is_platform_admin()` helper function |
| Background RLS context | Done | `RunInBackgroundRLSContext()` for async/event handlers |
| JWT claims → DB context | Done | AuthMiddleware extracts tenant_id/role → TenantContextMiddleware sets via `SET LOCAL` |

The proposals below are evaluated against this existing implementation.

### 8.1 ADOPTED: Separate Authentication from Execution Roles

**Proposal**: Split `maagi_app` into `app_authenticator` (LOGIN, no table access) and
`app_user` (NOLOGIN, holds all grants). The authenticator connects, then `SET ROLE app_user`.

**Why this is beneficial**:

- **Defense in depth**: If a connection is established but `SET ROLE` fails or is
  skipped (bug, misconfiguration), the authenticator role has zero table access.
  Currently, `maagi_app` can query any table even without `SET LOCAL` tenant context —
  it just sees all rows (no RLS filtering without `app.current_tenant_id` set). With
  the split, a bare connection can do nothing.
- **Principle of least privilege**: LOGIN credentials should not carry data access
  privileges. The password authenticates; the role authorizes.
- **Connection pooling safety**: With pgBouncer (future), the pool connects as
  `app_authenticator` and does `SET ROLE` per checkout. If a connection leaks back
  to the pool without `RESET ROLE`, it has no privileges — safe by default.
- **Aligns with dynamic credentials**: When Vault generates temp users (Phase 5),
  those temp users inherit from `maagi_app` via `IN ROLE`. If `maagi_app` is the
  execution role (NOLOGIN), the temp users do `SET ROLE maagi_app` after connecting,
  maintaining the same pattern.

**Migration** (zero downtime):

```sql
-- Step 1: Create the execution role
CREATE ROLE app_user NOLOGIN NOBYPASSRLS;

-- Step 2: Copy all grants from maagi_app to app_user
-- (USAGE on schemas, CRUD on tables, sequences, functions — already granted to maagi_app)
GRANT USAGE ON SCHEMA tenant, user_management, property_management,
  rental_management, financial_management, maintenance_management,
  reporting, file_management, owner, tax_management, audit_management,
  import_management TO app_user;

GRANT SELECT, INSERT, UPDATE, DELETE
  ON ALL TABLES IN SCHEMA tenant, user_management, property_management,
  rental_management, financial_management, maintenance_management,
  reporting, file_management, owner, tax_management, audit_management,
  import_management TO app_user;

GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA tenant, user_management,
  property_management, rental_management, financial_management,
  maintenance_management, reporting, file_management, owner,
  tax_management, audit_management, import_management TO app_user;

-- Step 3: Set default privileges for future objects
ALTER DEFAULT PRIVILEGES IN SCHEMA tenant, user_management, property_management,
  rental_management, financial_management, maintenance_management,
  reporting, file_management, owner, tax_management, audit_management,
  import_management
  GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO app_user;

ALTER DEFAULT PRIVILEGES IN SCHEMA tenant, user_management, property_management,
  rental_management, financial_management, maintenance_management,
  reporting, file_management, owner, tax_management, audit_management,
  import_management
  GRANT USAGE, SELECT ON SEQUENCES TO app_user;

-- Step 4: Allow maagi_app to assume app_user
GRANT app_user TO maagi_app;

-- Step 5: Revoke direct table access from maagi_app
REVOKE ALL ON ALL TABLES IN SCHEMA tenant, user_management, property_management,
  rental_management, financial_management, maintenance_management,
  reporting, file_management, owner, tax_management, audit_management,
  import_management FROM maagi_app;

REVOKE ALL ON ALL SEQUENCES IN SCHEMA tenant, user_management, property_management,
  rental_management, financial_management, maintenance_management,
  reporting, file_management, owner, tax_management, audit_management,
  import_management FROM maagi_app;
```

**Go code change** — add `SET ROLE` in `TenantContextMiddleware`:

```go
// In the raw transaction, before SET LOCAL for tenant context:
_, err = tx.ExecContext(ctx, "SET ROLE app_user")
if err != nil {
    return fmt.Errorf("SET ROLE app_user: %w", err)
}
```

And in `RESET ROLE` at transaction end (already implicit on commit/rollback for
`SET LOCAL`, but `SET ROLE` is session-scoped — with raw transactions this is
handled by connection return to pool).

### 8.2 ADOPTED: Read-Only Analytics Role

**Proposal**: Create `app_readonly` (NOLOGIN, NOBYPASSRLS) with SELECT-only access.

**Why this is beneficial**:

- **Reporting safety**: The reporting module and future analytics queries cannot
  accidentally mutate data, even if a bug constructs an UPDATE/DELETE.
- **Tenant-scoped reads**: RLS still enforced — readonly doesn't mean cross-tenant.
- **Future Grafana/BI access**: External tools can connect via a readonly
  authenticator without risk of data modification.
- **Backup role alignment**: The backup role (Phase 5.3) already needs SELECT-only.
  `app_readonly` can serve as the parent role for backup dynamic credentials.

**Migration**:

```sql
CREATE ROLE app_readonly NOLOGIN NOBYPASSRLS;

GRANT USAGE ON SCHEMA tenant, user_management, property_management,
  rental_management, financial_management, maintenance_management,
  reporting, file_management, owner, tax_management, audit_management,
  import_management TO app_readonly;

GRANT SELECT ON ALL TABLES IN SCHEMA tenant, user_management,
  property_management, rental_management, financial_management,
  maintenance_management, reporting, file_management, owner,
  tax_management, audit_management, import_management TO app_readonly;

ALTER DEFAULT PRIVILEGES IN SCHEMA tenant, user_management, property_management,
  rental_management, financial_management, maintenance_management,
  reporting, file_management, owner, tax_management, audit_management,
  import_management
  GRANT SELECT ON TABLES TO app_readonly;
```

### 8.3 ADOPTED: Dedicated Migration Role

**Proposal**: Create `migration_role` (LOGIN) that owns schemas and runs DDL,
replacing superuser for migrations.

**Why this is beneficial**:

- **Reduced superuser exposure**: Migrations currently run as `maagi_user` (superuser).
  A compromised migration (bad SQL, supply chain attack in a migration tool) has
  full superuser access — can drop databases, read pg_shadow, disable RLS.
- **Schema ownership clarity**: `migration_role` owns the schemas and tables. DDL
  changes (ALTER TABLE, CREATE INDEX) require ownership. Application roles only get
  DML (SELECT/INSERT/UPDATE/DELETE).
- **Audit trail**: Distinct role in pg_stat_activity makes it clear when migrations
  are running vs application queries.

**Migration**:

```sql
CREATE ROLE migration_role LOGIN PASSWORD '...'
  NOSUPERUSER CREATEDB CREATEROLE;

-- Transfer schema ownership
ALTER SCHEMA tenant OWNER TO migration_role;
ALTER SCHEMA user_management OWNER TO migration_role;
-- ... (all application schemas)

-- Grant migration_role ability to manage app_user grants
GRANT app_user TO migration_role WITH ADMIN OPTION;
GRANT app_readonly TO migration_role WITH ADMIN OPTION;
```

**Go change**: Use `migration_role` credentials for `migrationDB` connection in
`cmd/api/main.go` instead of `maagi_user`.

### 8.4 ADOPTED: Security Definer Helper Functions

**Proposal**: Centralize RLS context lookups in `SECURITY DEFINER` functions.

**Why this is beneficial**:

- **DRY policy definitions**: Currently, every RLS policy repeats
  `NULLIF(current_setting('app.current_tenant_id', true), '')::UUID`. A helper
  like `app.current_tenant()` reduces this to one function call.
- **Easier to audit**: One function to verify correctness, not 25+ inline expressions.
- **Extensible**: Adding user_id or role context to policies becomes a function change,
  not a migration touching every table.
- **Already partially done**: `tenant.is_platform_admin()` already exists as a helper.
  This extends the pattern to tenant context.

**Migration**:

```sql
-- Create app schema for helper functions (separate from business schemas)
CREATE SCHEMA IF NOT EXISTS app;

CREATE OR REPLACE FUNCTION app.current_tenant()
RETURNS uuid
LANGUAGE sql STABLE SECURITY DEFINER
AS $$
  SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID;
$$;

CREATE OR REPLACE FUNCTION app.current_user_role()
RETURNS text
LANGUAGE sql STABLE SECURITY DEFINER
AS $$
  SELECT current_setting('app.current_user_role', true);
$$;

-- Grant execute to app_user
GRANT USAGE ON SCHEMA app TO app_user, app_readonly;
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA app TO app_user, app_readonly;
```

Existing policies can be migrated incrementally — no rush to rewrite all 25+ at once.

### 8.5 REJECTED: Separate Worker Authenticator / Execution Role

**Proposal**: Create `worker_authenticator` (LOGIN) and `app_worker` (NOLOGIN) for
background jobs (billing, scheduled tasks, async processing).

**Why rejected**:

- **MAAGI workers share the same process**: Background jobs (NATS event handlers,
  scheduled tasks, import processing) run inside the same Go API binary, not in
  separate containers. They share the same DB connection pool.
- **`RunInBackgroundRLSContext()` already handles this**: Background operations open
  their own transaction with `SET LOCAL` for tenant context. They use the same
  `maagi_app` connection with proper RLS enforcement.
- **No privilege difference**: Workers need the same CRUD access as request handlers.
  A separate role would have identical grants — added complexity with no security benefit.
- **Future consideration**: If MAAGI moves to dedicated worker containers (separate
  binary, separate deployment), this becomes relevant. Not applicable today.

### 8.6 REJECTED: Admin / Support Role (BYPASSRLS)

**Proposal**: Create `app_admin` (LOGIN, BYPASSRLS, NOSUPERUSER) for cross-tenant
debugging and operations support.

**Why rejected**:

- **Platform admin already handled via RLS policies**: The existing
  `tenant.is_platform_admin()` function grants cross-tenant SELECT access to
  platform administrators through RLS policies — not by bypassing RLS.
  This is more secure because:
  - Access is explicitly defined per table via policies
  - Audit trail shows what was accessed (RLS policies are logged)
  - Admin access is read-only by policy, not by role grant
- **BYPASSRLS is dangerous**: Any role with BYPASSRLS can read/write all tenant
  data with zero filtering. A bug or compromised admin session sees everything.
  The current RLS-based approach is strictly more secure.
- **Operational access via superuser**: For genuine emergency debugging that
  requires full bypass, `maagi_user` (superuser) already exists and is protected
  by Vault. This is an intentionally high-friction path.

### 8.7 REJECTED: Tenant Membership Table for RLS (Pattern 1)

**Proposal**: Replace `tenant_id` column-based isolation with a `tenant_memberships`
join table for multi-tenant user access.

**Why rejected**:

- **Performance**: Every row access requires a subquery join to `tenant_memberships`.
  With 25+ RLS-enabled tables, this adds significant overhead. The current
  `tenant_id = current_setting(...)` comparison is an index lookup — O(1).
- **MAAGI's model is single-tenant per request**: Users belong to one tenant.
  The JWT contains one `tenant_id`. There's no use case for a user accessing
  multiple tenants in a single request.
- **Platform admin handled differently**: Cross-tenant access for admins is
  through explicit RLS policies (`is_platform_admin()`), not membership tables.
- **Agency model is tenant-scoped**: Agencies, property managers, and owners all
  operate within their assigned tenant. Multi-agency access is a business feature
  that would be better handled at the application layer, not the DB layer.

### 8.8 Summary: Role Architecture Target State

```
                           postgres (SUPERUSER)
                               │
                 ┌─────────────┼──────────────┐
                 │             │              │
          migration_role   maagi_user     (reserved for
          (LOGIN, DDL)    (superuser,      emergency only)
                │          Vault-managed)
                │ owns schemas
                ▼
         application schemas
                │
        ┌───────┴───────┐
        │               │
    app_user        app_readonly
   (NOLOGIN,        (NOLOGIN,
    RLS enforced)    SELECT only)
        │               │
        │ IN ROLE        │ IN ROLE
        │               │
  Vault dynamic     Vault dynamic
  temp users        temp users
  (1h TTL)          (backup, 2h TTL)
```

**Existing `maagi_app`** transitions to the authenticator role:
- Retains LOGIN
- Loses direct table grants
- Gets `GRANT app_user TO maagi_app`
- Vault dynamic users do `IN ROLE maagi_app` → then `SET ROLE app_user`

### 8.9 RLS Improvements Rollout

| Step | Change | Risk | Reversible? |
|------|--------|------|-------------|
| 1 | Create `app_user`, `app_readonly` roles | Low | Yes (drop roles) |
| 2 | Grant privileges to `app_user` | Low | Yes (revoke) |
| 3 | Create `app.current_tenant()` helper | Low | Yes (drop function) |
| 4 | Add `SET ROLE app_user` to TenantContextMiddleware | Medium | Yes (remove line) |
| 5 | **Verify**: Full test suite passes with `SET ROLE` | — | — |
| 6 | Revoke direct table access from `maagi_app` | **High** | Yes (re-grant) |
| 7 | Create `migration_role`, transfer schema ownership | Medium | Yes (revert ownership) |
| 8 | Switch migration DSN to `migration_role` | Medium | Yes (revert DSN) |
| 9 | Migrate helper functions into existing policies (incremental) | Low | Yes |

**Step 6 is the critical point**: After revoking direct access from `maagi_app`,
any code path that queries without going through TenantContextMiddleware will break.
This is intentional — it surfaces any unprotected query paths. Run the full test
suite between steps 5 and 6.

---

## References

- [Vault Database Secrets Engine](https://developer.hashicorp.com/vault/docs/secrets/databases/postgresql)
- [Vault GitHub Actions OIDC](https://developer.hashicorp.com/vault/tutorials/cloud-ops/github-actions-oidc)
- [Vault Agent Template](https://developer.hashicorp.com/vault/docs/agent/template)
- [PostgreSQL VALID UNTIL](https://www.postgresql.org/docs/17/sql-createrole.html)
- [PostgreSQL Row Level Security](https://www.postgresql.org/docs/17/ddl-rowsecurity.html)
- [PostgreSQL SET ROLE](https://www.postgresql.org/docs/17/sql-set-role.html)
- [Existing vault-production-plan.md](./vault-production-plan.md)
- [RLS Architecture Proposal](./postgres_rls_saas_architecture.md)
