# Dynamic Credentials & RLS Hardening — Implementation

Last updated: 2026-03-12

Parent plan: [vault-dynamic-credentials-plan.md](../vault-dynamic-credentials-plan.md)

## Overview

The security hardening work is split across two plan documents:

**Phases 1-4** (complete): [vault-production-plan.md](../vault-production-plan.md)

| Phase | Description | Status |
|-------|-------------|--------|
| 1 | Vault production mode (file storage, no dev mode) | Complete |
| 2 | Migrate all 15 secrets to Vault KV v2 | Complete |
| 3 | DB server secret access via Vault Agent | Complete |
| 4 | Audit logging and monitoring | Complete |

**Phases 5-8** (this folder): [vault-dynamic-credentials-plan.md](../vault-dynamic-credentials-plan.md)

| Phase | Description | Status |
|-------|-------------|--------|
| 5 | Dynamic PostgreSQL credentials via Vault database engine | Complete (5.1-5.6) |
| 6 | GitHub Actions OIDC authentication | Complete |
| 7 | Backup credential improvements | Not started |
| 8 | PostgreSQL role architecture (auth/exec split, readonly, migration, helpers) | Complete (8.1-8.4) |
| 9 | RLS Expansion — close 101-table gap ([plan](../rls-expansion-plan.md)) | Not started |

## Implementation Order

Phase 8 (role architecture) is implemented **first** because it establishes the role
hierarchy that Phase 5 (dynamic credentials) builds on. Specifically:

1. `app_user` must exist before Vault dynamic users can `SET ROLE app_user`
2. `app_readonly` must exist before backup dynamic users can inherit from it
3. `migration_role` should own schemas before Vault rotates the root password

## Documents

| File | Purpose |
|------|---------|
| [PROGRESS.md](./PROGRESS.md) | Task tracker with status for all implementation steps |
| [rls-table-inventory.md](./rls-table-inventory.md) | Complete inventory of all tables and their RLS status |

## Migration Files

All database changes are Goose migration scripts in
`internal/infrastructure/database/migrations/`. Naming convention:

```
20260312NNNNNN_description.sql
```

| Migration | Phase | Description |
|-----------|-------|-------------|
| `20260312000001_create_app_helper_functions.sql` | 8.4 | `app` schema + `current_tenant()` / `current_user_role()` helpers |
| `20260312000002_create_app_user_role.sql` | 8.1 | `app_user` (NOLOGIN) with full CRUD grants, `GRANT app_user TO maagi_app` |
| `20260312000003_create_app_readonly_role.sql` | 8.2 | `app_readonly` (NOLOGIN) with SELECT-only grants |
| `20260312000004_migrate_rls_policies_to_helpers.sql` | 8.4 | Rewrite policies to use `app.current_tenant()` (incremental, batch 1) |
| `20260312000005_revoke_direct_maagi_app_access.sql` | 8.1 | Revoke direct table grants from `maagi_app` (the critical step) |
| `20260312000006_create_migration_role.sql` | 8.3 | `migration_role` + schema ownership transfer |

## Testing Requirements

Every change requires verification before the next step. See PROGRESS.md for
per-task test plans.

**Test infrastructure:**
- `make test` — Unit tests (must pass before any deploy)
- `make test-integration` — Integration tests with real PostgreSQL
- Manual: Connect as `maagi_app`, verify `SET ROLE app_user` works, verify bare connection has no access
- Manual: Full API smoke test on staging before production deploy

## Rollback

Each migration is designed to be reversible. The `-- +goose Down` section of every
migration undoes the change. Rollback order is reverse of apply order.

**Emergency rollback** (if production breaks after `20260312000005`):
```bash
# Re-grant direct access to maagi_app (immediate fix)
docker exec maagi-postgres psql -U maagi_user -d maagi_db -c "
  DO \$\$
  DECLARE s TEXT;
  BEGIN
    FOREACH s IN ARRAY ARRAY['tenant','user_management','auth','owner','property',
      'rental','financial','maintenance','tax','files','audit_management',
      'messaging','documents_management','import_management','reporting',
      'health_management','notifications','engagement','sales'] LOOP
      EXECUTE format('GRANT SELECT,INSERT,UPDATE,DELETE ON ALL TABLES IN SCHEMA %I TO maagi_app', s);
      EXECUTE format('GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA %I TO maagi_app', s);
    END LOOP;
  END \$\$;
"
```
