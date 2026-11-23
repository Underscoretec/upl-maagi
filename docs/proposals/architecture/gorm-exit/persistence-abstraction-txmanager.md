# Persistence Abstraction: TxManager + ctx-only repositories

## Revision History

| Date       | Change                                                                 |
| ---------- | ---------------------------------------------------------------------- |
| 2026-09-10 | Initial proposal: TxManager port, pgx ctx-tx primitive, ratchet guardrail. |

## Problem

The GORM→pgx/sqlc migration has been surgical and scattered instead of a clean
repository swap. Root cause: the persistence driver leaks past the infrastructure
layer.

1. **The unit-of-work is parameterized by the driver.** Both transaction helpers
   hand the concrete driver to the caller:
   - `RunInTransaction(ctx, db *gorm.DB, fn func(ctx, tx *gorm.DB) error)`
   - `RunInTenantTx(ctx, pool, tenant, fn func(ctx, tx pgx.Tx) error)`
2. **~24 financial application-service files hold `s.db *gorm.DB`** (78 across all
   modules import a driver) — the application layer depends on infrastructure.
3. **~114 repository/writer method signatures expose a concrete tx type**
   (`FooOnTx(ctx, tx pgx.Tx, …)` / `FooInTx(tx *gorm.DB, …)`). Because the tx type
   is *in the interface*, the implementation can't be swapped behind it — every
   caller changes too.

The GORM side already had the right idea (`TxFromContext` + `GetDB` carry the tx
in the context, so GORM repos take no tx parameter). The pgx side never got that,
which is what spawned the `*OnTx(pgx.Tx)` proliferation.

## Target pattern

Carry the tx in the context on the pgx side too, put one driver-agnostic port in
front of the unit-of-work, and make repositories ctx-only.

```go
// Application depends ONLY on these — no gorm, no pgx, no s.db:
type TxManager interface {
    WithinTenantTx(ctx, tenantID string, fn func(ctx) error) error   // hides gorm/pgx + RLS GUCs
}
type LedgerRepository interface {
    PostEntries(ctx, entries) error                                  // resolves the tx from ctx
}

// Service — swappable persistence, zero driver imports:
func (s *LedgerService) PostCharge(ctx, req) error {
    return s.tx.WithinTenantTx(ctx, req.TenantID.String(), func(ctx) error {
        return s.ledgerRepo.PostEntries(ctx, buildLegs(req))
    })
}

// Repository — resolves tx-or-pool from ctx; no driver in its signature:
func (r *LedgerRepository) PostEntries(ctx, entries) error {
    q := financialdb.New(database.PgxExecutorFromContext(ctx, r.pool))
    // ...
}
```

Swapping the persistence driver becomes: supply a different `TxManager` + repo
implementations. Domain and application code are untouched. The ~114
`*OnTx(pgx.Tx)` methods collapse into ctx-only methods.

The RLS scoping (`SET LOCAL ROLE` + tenant GUCs) that `RunInTenantTx` performs
moves *inside* the `TxManager` implementation — where it belongs.

## What ships now (this PR)

- **`persistence.TxManager`** port — `internal/shared/application/persistence/tx_manager.go`
  (imports only `context`; no driver may ever be added to this package).
- **pgx ctx-tx primitive** — `internal/shared/infrastructure/database/pgx_tx_context.go`:
  `WithPgxTx` / `PgxTxFromContext` / `PgxExecutorFromContext(ctx, pool)`
  (the pgx analogue of `WithTx`/`TxFromContext`/`GetDB`). `RunInTenantTx` and
  `RunInSystemTx` now stash the tx into the ctx they pass to `fn`, so ctx-only
  repositories enlist automatically — existing `*OnTx` call sites are unaffected.
- **`database.PgxTxManager`** — pgx implementation over the RLS-fenced pool
  (`pgx_tx_manager.go`); satisfies `persistence.TxManager` (compile-time assert
  in `txmgr_port_assert_test.go`).
- **Ratchet guardrail** — `internal/architecture/persistence_abstraction_test.go`
  fails the build if any `.../application/...` file imports `gorm.io/gorm` or
  `github.com/jackc/pgx` and is not in `testdata/persistence_driver_baseline.txt`
  (78 pre-existing entries). The baseline only shrinks.

## The rule (apply forward)

- **New or changed application-service code MUST NOT import a DB driver or hold a
  `*gorm.DB`/pool.** Take a `persistence.TxManager` + repository interfaces.
- **New repository methods MUST be ctx-only** — no `pgx.Tx`/`*gorm.DB` in the
  signature; resolve the executor via `PgxExecutorFromContext`.
- Wrap multi-repository writes in `TxManager.WithinTenantTx`.

## Migration plan (opportunistic)

1. ✅ Ship the port, primitive, impl, guardrail, and this doc.
2. When a service is next touched, convert it: drop `s.db`, take a `TxManager`,
   switch its repos to ctx-only, and remove its baseline entry (ratchet tightens).
3. Collapse `*OnTx(pgx.Tx)` methods into ctx-only methods as their repos are
   converted.
4. When the baseline reaches zero, delete it and flip the guardrail to assert the
   empty set; drop the driver-typed `RunInTransaction`/`RunInTenantTx` callback
   forms once no caller needs the raw tx.
