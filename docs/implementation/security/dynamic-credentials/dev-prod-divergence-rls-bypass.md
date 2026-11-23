# Dev/Prod Divergence — Why RLS-Bypass Bugs Slip Through

**Last updated:** 2026-05-16
**Reported by:** Production incident on Butler Homes tenant
**Class of bug:** Repository code uses bare `r.db.WithContext(ctx)` instead of `database.GetDB(ctx, r.db).WithContext(ctx)`, bypassing the request's `SET ROLE app_user` transaction.

---

## The symptom

In production, an API endpoint that previously worked starts returning:

```json
{
  "details": "failed to count by status: pq: permission denied for schema financial",
  "error": "Internal Server Error",
  "message": "Failed to get account counts"
}
```

The same endpoint works fine in dev. The same code path. The same migration state on both DBs (per `goose_db_version`). What gives?

---

## The root cause — TWO independent things must align for the bug to appear

### 1. The repository code uses the bare DB connection

```go
// BAD — bypasses the request's RLS transaction
r.db.WithContext(ctx).Model(&domain.RenterAccount{}).Where(...)
```

Instead of the documented pattern:

```go
// GOOD — picks up the request's transaction from context
database.GetDB(ctx, r.db).WithContext(ctx).Model(&domain.RenterAccount{}).Where(...)
```

The middleware (`TenantContextMiddleware`) installs a per-request transaction in the context. That transaction has already issued:
- `SET ROLE app_user` (grants the connection access to all schemas via `app_user`'s grants)
- `SET LOCAL app.current_tenant_id = '...'` (enables RLS filtering)

The bare connection doesn't inherit any of that. It connects as `maagi_app` directly.

### 2. The `maagi_app` role has different inheritance settings in dev vs prod

Per Phase 8.1.5 (migration `20260312000005_revoke_direct_maagi_app_table_access.sql`):
- `maagi_app` is set to `NOINHERIT`
- All direct table grants on `maagi_app` are revoked
- Only `app_user` and `app_readonly` role memberships remain — with `WITH INHERIT FALSE, SET TRUE`
- This means: `maagi_app` can call `SET ROLE app_user`, but does NOT automatically inherit `app_user`'s privileges

**In production**, this migration took effect. `maagi_app` truly has no schema/table grants on its own. Any bare connection query fails with `permission denied`.

**In development**, the migration is marked as applied (`is_applied = true` in `goose_db_version`) but the role state has **drifted**. As of 2026-05-16:

```
$ podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db \
    -c "SELECT rolname, rolinherit FROM pg_roles WHERE rolname='maagi_app';"

 rolname   | rolinherit
-----------+------------
 maagi_app | t              ← should be `f` per the migration
```

Because `rolinherit=t`, `maagi_app` automatically inherits `app_user`'s grants via membership. Bare queries silently succeed.

### Why does dev's role state diverge from the migration?

Most likely causes (not yet confirmed in any single case):

- Manual `ALTER ROLE maagi_app INHERIT` issued during a previous debugging session
- A subsequent migration (or fixture) restored `INHERIT` and was later reverted
- The role was dropped + recreated outside Goose (e.g., via the dev-environment bootstrap script)
- A test-fixture `defer` that flips inheritance is missing its cleanup

The migration itself is correct. The state drifts because dev's role lifecycle isn't fully managed by Goose.

---

## Why this bug class keeps recurring

The combination is silent: **the migration writer** doesn't know they need to enforce NOINHERIT (the test DB happily inherits), and **the repository writer** doesn't know they need to use `GetDB` (the bare query works locally). Both authors are looking at green tests + a working dev environment.

This is mentioned in `rls-table-inventory.md` after the silent-zero-rows bug in `LeaseHandler.ExportLeasesCSV` (Rev 19). The 2026-05-16 financial incident is the third documented recurrence.

---

## What we've shipped to make this less likely

### 1. Repository-layer fix (2026-05-16)

All 17 financial repositories migrated from the bare pattern to `database.GetDB(ctx, r.db).WithContext(ctx)`. 197 call sites. Only 2 documented intentional bypasses remain:
- `bank_catalog_repo.go` (global catalog, no tenant_id)
- `recurring_expense_schedule_repository.go::GetDueForGeneration` (cross-tenant worker)

### 2. Static-analysis regression test

`internal/modules/financial/infrastructure/repositories/rls_bypass_lint_test.go` — runs as part of `make test-unit`. Scans all repo files in this directory and fails the build if `r.db.WithContext(` appears outside the allowed bypass list. Any future repo that regresses to the bare pattern breaks CI.

### 3. Behavior-level regression tests

`internal/modules/financial/infrastructure/repositories/rls_context_propagation_test.go` — sqlmock-based tests asserting:
- `CountAll` runs on the request transaction when one is in context (catches the prod bug)
- `CountAll` falls back to `r.db` when no tx is in context (catches over-eager refactors that break workers)

Repeatable pattern — clone for other high-risk methods if a regression occurs.

---

## What would actually catch this BEFORE the repository fix

The repository code is a workaround for an underlying dev/prod divergence. The deeper fix is to make dev mirror prod's role state.

### Option A — Force dev's `maagi_app` to NOINHERIT permanently

Add a step to the dev-env bootstrap (e.g. a Makefile target or container init script) that runs:

```sql
ALTER ROLE maagi_app NOINHERIT;
REVOKE app_user FROM maagi_app;
GRANT app_user TO maagi_app WITH INHERIT FALSE, SET TRUE;
REVOKE app_readonly FROM maagi_app;
GRANT app_readonly TO maagi_app WITH INHERIT FALSE, SET TRUE;
```

…or simply: at container startup, re-run migration `20260312000005` to reassert the desired state.

Once dev matches prod, any bare-DB query fails in dev immediately, and developers fix it before pushing.

### Option B — CI smoke check against a fresh DB

Add a CI job that:
1. Spins up a clean Postgres
2. Applies all migrations
3. Boots the app with `DB_APP_USER=maagi_app`
4. Hits a representative list of endpoints (including `/accounts/renters/stats`)
5. Asserts 200 OK

Catches missing schema grants AND bare-DB regressions in the same job. Heavier than the static-analysis test but more comprehensive.

### Option C — Periodically reconcile dev role state

A scheduled job (or a `make reconcile-dev-roles` target) that runs the Phase 8.1.5 SQL again. Reverts any drift caused by manual `ALTER ROLE` debugging sessions.

---

## Quick checks for the next time this surfaces

If a prod-only `permission denied for schema X` error appears:

1. **Confirm the symptom:** does the same endpoint work in dev?
2. **Identify the repository method** in the stack trace.
3. **Check for the bare pattern:** `grep "r.db.WithContext(ctx)" path/to/that_repository.go`
4. **Fix with `database.GetDB(...)`** — see this directory's other repos for examples.
5. **Add to the lint allowlist only if RLS is intentionally bypassed** (and document why in the source file).
6. **Run the new lint test** to verify: `go test ./internal/modules/financial/infrastructure/repositories/ -run TestNoBareRDBWithContext`
7. **Extend the lint** to other modules if the same class of bug surfaces there: `internal/modules/owner/`, `internal/modules/rental/`, etc.

---

## See also

- `docs/implementation/security/dynamic-credentials/PROGRESS.md` — Phase 8 architecture overview
- `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` — RLS coverage status + the "HTTP Handlers Reading RLS-Protected Tables" section
- `docs/implementation/security/postgres_rls_saas_architecture.md` — the role hierarchy design (auth roles vs execution roles)
- `internal/shared/infrastructure/database/transaction_context.go` — `WithTx`, `TxFromContext`, `GetDB` helpers
- `internal/shared/presentation/middleware/tenant_context.go` — middleware that installs the transaction + SET ROLE
