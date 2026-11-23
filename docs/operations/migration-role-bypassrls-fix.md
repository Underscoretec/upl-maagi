# Operator Fix — `migration_role` BYPASSRLS Drift

**One-time fix per environment** where `migration_role` is missing the
`BYPASSRLS` (and `NOINHERIT`) attributes that the Phase 1 role-parity
migration intended.

## Symptom

Login returns `{"code":"invalid_credentials"}` for every account,
**even with the correct password**. The dev/prod-parity work
(`feat/dev-prod-role-parity`, June 2026) moved the runtime app pool to
`maagi_app` + `SET ROLE app_user` (NOBYPASSRLS). The pre-auth lookup
path in `cmd/api/bootstrap/modules/auth.go` routes through
`app.SuperDB = migrationDB` so it can read `user_management.users`
before any tenant context exists.

This only works if `migration_role` has **`BYPASSRLS=t`**. When the
attribute is missing, the lookup hits RLS, returns 0 rows, and the
handler returns `invalid_credentials`.

## Diagnosis

```sh
# [DB Server, any env]
docker exec maagi-postgres psql -U maagi_user -d maagi_db -c \
  "SELECT rolname, rolbypassrls, rolinherit FROM pg_roles WHERE rolname='migration_role';"
```

**Expected (healthy):**

| rolname        | rolbypassrls | rolinherit |
|----------------|--------------|------------|
| migration_role | `t`          | `f`        |

**Drifted (login broken):**

| rolname        | rolbypassrls | rolinherit |
|----------------|--------------|------------|
| migration_role | `f`          | `t`        |

## Fix (one-time per drifted env)

```sh
# [DB Server, run as the database superuser — NOT as migration_role]
docker exec -i maagi-postgres psql -U maagi_user -d maagi_db <<'SQL'
ALTER ROLE migration_role BYPASSRLS NOINHERIT;
SELECT rolname, rolbypassrls, rolinherit FROM pg_roles WHERE rolname='migration_role';
SQL
```

In **dev** the container is `maagi-postgres-dev`, user is `maagi_user`
(double-g), DB is `maagi_db`:

```sh
podman exec -i maagi-postgres-dev psql -U maagi_user -d maagi_db -c \
  "ALTER ROLE migration_role BYPASSRLS NOINHERIT;"
```

**Why not a Goose migration?** Only PostgreSQL superusers can grant
`BYPASSRLS`. Goose runs as `migration_role` (per Phase 5), and
`migration_role` is not a member of `maagi_user` (the superuser).
There's no way for a Goose migration to escalate. Operator-run as
superuser is the only path.

**No restart needed.** Postgres re-evaluates role attributes per query
on each existing connection; the next pre-auth lookup picks up the new
attribute.

## Verify

```sh
# [Any laptop with network to the API]
curl -s -X POST <api-base>/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"<test-user>","password":"<password>"}' \
  | jq '{ok: (.data.access_token != null), error, code}'
```

`ok: true` → fix applied successfully.

## Why this drift happens

Migration `20260614231327_create_migration_role_and_transfer_ownership.sql`
includes `BYPASSRLS NOINHERIT` in its `CREATE ROLE migration_role`
statement, but the `CREATE` is guarded by `IF NOT EXISTS`. On any env
where `migration_role` was pre-created without those attributes —
typically by an interrupted earlier attempt, hand-crafted dev setup,
or pre-Phase-1 manual provisioning — the `CREATE` skipped and the
attributes were never applied.

Prod went through the migration cleanly and has the correct state. Dev
environments with manual role provisioning may have drifted.

## Related

- `docs/implementation/security/dynamic-credentials/rls-table-inventory.md`
  — documents the role-attribute invariant that pre-auth lookups depend on
- `docs/implementation/security/dev-prod-role-parity/` — the broader
  parity work this attribute belongs to
- Future structural change: replace the `app.SuperDB` indirection with
  SECURITY DEFINER functions + a dedicated `auth_definer` role with
  `BYPASSRLS=t`. That work is "Phase 7 prep" and is not blocked by this
  operator fix.
