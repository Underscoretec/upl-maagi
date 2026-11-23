# Phase 5.7 — Root Credential Rotation: Validation Plan

## The Problem

`vault write -force database/rotate-root-credentials/maagi-postgres` changes the `maagi_user` PostgreSQL password to a value only Vault knows. After this:

- **Vault database engine** — keeps working (stores the new password internally)
- **Dynamic credentials** (`database/creds/maagi-app-dynamic`) — keep working
- **Migration connection** (`NewPostgresConnection`) — **BREAKS** because it reads `maagi_user`'s password from Vault KV (`secret/maagi/database` → `password`), which is now stale
- **Vault Agent `db-secrets.env.tpl`** — renders stale `DB_PASSWORD`/`POSTGRES_PASSWORD` from the same KV path
- **App startup** — fails because migrations can't connect

## Root Cause

The migration/superuser connection and the app connection use different credential sources:

| Connection | Source | After rotation |
|-----------|--------|---------------|
| `NewPostgresConnection` (migrations) | Vault KV `secret/maagi/database` → `password` | **Stale** — old password |
| `NewAppPostgresConnection` (app queries) | `database/creds/maagi-app-dynamic` | Works — Vault generates fresh creds |

## Recommended Solution: Pull Phase 8.3 Forward

Create a dedicated `migration_role` before rotating root. This role has its own password stored in Vault KV, independent of `maagi_user`.

### Step 1: Create `migration_role` in PostgreSQL

```sql
-- Run as maagi_user (current superuser) via docker exec
CREATE ROLE migration_role LOGIN PASSWORD '<vault-generated>'
  NOSUPERUSER CREATEDB CREATEROLE;

-- Transfer schema ownership for all application schemas
-- (migrations need DDL: CREATE TABLE, ALTER TABLE, etc.)
ALTER SCHEMA tenant OWNER TO migration_role;
ALTER SCHEMA user_management OWNER TO migration_role;
ALTER SCHEMA property OWNER TO migration_role;
ALTER SCHEMA owner OWNER TO migration_role;
ALTER SCHEMA rental OWNER TO migration_role;
ALTER SCHEMA financial OWNER TO migration_role;
ALTER SCHEMA maintenance OWNER TO migration_role;
ALTER SCHEMA tax OWNER TO migration_role;
ALTER SCHEMA reporting OWNER TO migration_role;
ALTER SCHEMA file_management OWNER TO migration_role;
ALTER SCHEMA messaging OWNER TO migration_role;
ALTER SCHEMA audit_management OWNER TO migration_role;
ALTER SCHEMA notification OWNER TO migration_role;
ALTER SCHEMA engagement OWNER TO migration_role;
ALTER SCHEMA document OWNER TO migration_role;
ALTER SCHEMA app OWNER TO migration_role;
ALTER SCHEMA auth OWNER TO migration_role;
-- ... all 19 schemas

-- Grant app roles (migrations create/modify grants for these)
GRANT app_user TO migration_role WITH ADMIN OPTION;
GRANT app_readonly TO migration_role WITH ADMIN OPTION;
GRANT maagi_app TO migration_role WITH ADMIN OPTION;

-- Goose version tracking (in public schema)
GRANT ALL ON TABLE public.goose_db_version TO migration_role;
GRANT USAGE ON SCHEMA public TO migration_role;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO migration_role;
```

### Step 2: Store credentials in Vault KV

```bash
vault kv put secret/maagi/migration \
  user="migration_role" \
  password="<the-generated-password>"
```

### Step 3: Update Go config (`config.go`)

- Add `Database.MigrationUser` / `Database.MigrationPassword` fields
- In `loadSecretsFromVault()`, read from `secret/data/maagi/migration`
- `GetDatabaseDSN()` prefers migration credentials, falls back to superuser:

```go
func (c *Config) GetDatabaseDSN() string {
    user := c.Database.MigrationUser
    password := c.Database.MigrationPassword
    if user == "" {
        user = c.Database.User
        password = c.Database.Password
    }
    return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
        c.Database.Host, c.Database.Port, user, password, c.Database.Name, c.Database.SSLMode)
}
```

### Step 4: Update Vault policy

Add to `docker/vault/policies/maagi-api.hcl`:

```hcl
path "secret/data/maagi/migration" {
  capabilities = ["read"]
}
```

### Step 5: Deploy and validate (pre-rotation)

Run a full deploy cycle with `migration_role` for the migration connection:

- [ ] Goose migrations run successfully
- [ ] API starts and serves requests
- [ ] Login works (SuperDB queries use migration_role)
- [ ] Outbox listener works (LISTEN/NOTIFY on migration_role connection)
- [ ] Scheduler jobs execute without errors

### Step 6: Pre-rotation checklist

- [ ] Vault file storage is backed up (`/vault/file` volume snapshot)
- [ ] Dynamic creds working for API (verified in Phase 5.5.3)
- [ ] Dynamic creds working for backup (5.6 deployed)
- [ ] Migration_role deployed and verified (Step 5 above)
- [ ] Emergency access plan: `docker exec` into PostgreSQL container (peer auth) to manually reset password if needed

### Step 7: Execute rotation

```bash
vault write -force database/rotate-root-credentials/maagi-postgres
```

### Step 8: Post-rotation verification

- [ ] `vault read database/creds/maagi-app-dynamic` — fresh dynamic creds still work
- [ ] API still serving requests (restart API to verify fresh startup)
- [ ] Direct `psql -U maagi_user` with old password **fails** (expected — confirms rotation)
- [ ] `docker exec` into postgres and `psql -U maagi_user` still works (peer auth, no password)

### Step 9: Cleanup

- Update Vault KV `secret/maagi/database` — remove or mark `password` field as `"rotated-by-vault-do-not-use"`
- Update `db-secrets.env.tpl` — remove `DB_PASSWORD` and `POSTGRES_PASSWORD` lines (nothing should need them after migration_role is in place)

## Rollback Procedure

If root is rotated before migration_role is ready:

1. `docker exec -it maagi-postgres psql -U maagi_user -d maagi_db` (peer auth inside container, no password needed)
2. `ALTER ROLE maagi_user PASSWORD 'new-known-password';`
3. `vault kv put secret/maagi/database password=new-known-password ...`
4. Restart API

## Why Not Other Approaches

| Option | Why not |
|--------|---------|
| Update Vault KV after rotation | Impossible — Vault doesn't expose the new password after `rotate-root-credentials` |
| Dynamic creds for migrations | Risky — TTL could expire during long migrations; DDL requires schema ownership |
| Defer 5.7 indefinitely | Leaves a known static password as attack surface |

## Implementation Order

1. **Phase 6** (OIDC) — independent, no blockers, do first
2. **Phase 8.3** (migration_role) — prerequisite for 5.7, pull forward
3. **Phase 5.7** (root rotation) — only after 8.3 is deployed and validated in production
