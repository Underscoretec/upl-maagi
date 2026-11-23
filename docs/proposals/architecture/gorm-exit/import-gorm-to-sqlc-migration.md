# Import Module GORM → sqlc/pgx Migration Strategy

> Companion to [`owner-gorm-to-sqlc-migration.md`](./owner-gorm-to-sqlc-migration.md),
> [`rental-gorm-to-sqlc-migration.md`](./rental-gorm-to-sqlc-migration.md), and the
> [master plan](./gorm-exit-master-plan.md). Import is **high leverage**: its
> `import_job_repository` is one of the two remaining production callers of the GORM-tx
> `outboxStore.SaveEvent(ctx, tx *gorm.DB, …)`, so converting import (with tax) is what
> lets the `messaging/outbox` package finally drop its `gorm.io/gorm` import.

## Revision History
| Date | Change |
|------|--------|
| 2026-10-02 | Initial plan. 3 non-test GORM files. All patterns already exist elsewhere (user `BackgroundRLSRunner` pgx template; owner `SaveEventOnTx` outbox pattern). |

## 1. Why import is a priority
Import + tax are the last two modules whose production code calls the GORM-tx outbox
write `SaveEvent(ctx, tx *gorm.DB, …)`. Until both are pgx, the outbox keeps its GORM
import and the ~65 outbox test-caller files cannot be retired. Import is the smaller of
the two (3 files vs 18) and every pattern it needs is already in the codebase.

## 2. The 3 files, categorized
| Category | File (lines) | Conversion |
|----------|--------------|------------|
| **(A) Background RLS runner** | `infrastructure/repositories/background_rls_runner.go` (33) | **Trivial** — the `user` module already has the identical pgx version (`internal/modules/user/infrastructure/repositories/background_rls_runner.go`): `pool *pgxpool.Pool` + `database.RunInTenantTx(ctx, pool, tenantID, database.UserRoleFromContext(ctx), …)`. Copy it; drop the GORM `RunInBackgroundRLSContext` call. |
| **(B) Job repo + outbox** | `infrastructure/repositories/import_job_repository.go` (239) | Single-table CRUD on `import` schema (`import_jobs`). Convert CRUD → sqlc (`importdb` block) or hand-pgx; the event-publishing `Save()` runs insert/update + `outboxStore.SaveEvent(ctx, db, event)` under the ctx GORM tx → move to a pgx tx (`RunInTenantTx` / the pgx request UoW) + `SaveEventOnTx(ctx, tx, event)` (owner pattern). This removes a GORM outbox caller. |
| **(C) Legacy processor metadata writes** | `processors/legacy_combo_import_processor.go` (`db *gorm.DB` field + `WithDB`) + `processors/legacy_combo_entities_lease.go` (2× `p.db.WithContext(ctx).Exec(...)` raw metadata UPDATEs) | The `db` is **optional, nil-safe**, used only for direct legacy-id metadata writes that bypass service DTOs. Swap the field to `*pgxpool.Pool`; the 2 raw `Exec` become `pool.Exec` / tenant-scoped `RunInTenantTx`. |

Domain: `import/domain` `ImportJob` struct carries `gorm:""` tags — keep them until no
AutoMigrate harness reads it (#945 guardrail); they don't block the import.

## 3. Transactional / outbox coupling (critical path)
- **`Save()` flow** (`import_job_repository.go:43`): today `db := database.GetDB(ctx, r.db)`
  (GORM tx from `TenantContextMiddleware`), then `Create/Updates` + a loop of
  `outboxStore.SaveEvent(ctx, db, event)`. Convert the whole flow together: run under a
  pgx tenant tx and publish via `SaveEventOnTx(ctx, tx, event)` so the job write + outbox
  rows commit atomically in **one** pgx tx (same win as the owner event-handler flip).
- Callers' tx boundary: whoever wraps `Save()` in a GORM tx must move to the pgx UoW with
  it (regression rule — don't flip the writer while the enclosing tx is still GORM).

## 4. RLS & wiring
All three are wired in `cmd/api/bootstrap/modules/import.go` with `app.DB` (the RLS-subject
GORM handle):
- `:107` `NewPostgresImportJobRepository(app.DB, app.OutboxStore)`
- `:243` `legacyComboProcessor.WithDB(app.DB)`
- `:675` `NewBackgroundRLSRunner(app.DB)`

Each must pass an **RLS-subject pgx pool** instead (the one the `user` background runner
already uses — confirm the bootstrap pool handle; import's background job processing must
stay tenant-isolated). The outbox write inside `Save()` uses the **ambient tenant tx**, not
the superuser pool.

## 5. Cross-module contracts (keep stable)
- `ImportJobRepository` interface (domain) — convert behind it unchanged.
- `BackgroundRLSRunner.RunInBackgroundRLS(ctx, tenantID, fn)` signature — unchanged (only
  the backing driver changes), so the event handler that calls it is untouched.
- `LegacyComboImportProcessor` public `WithDB`/builder API — keep the nil-safe shape
  (swap the param type; callers already pass one handle).

## 6. Phased plan
0. **Foundation** — add an `importdb` sqlc block (if going sqlc for `import_jobs`); confirm
   the bootstrap RLS pgx pool handle. No behavior change.
1. **BackgroundRLSRunner → pgx** — copy the user template; rewire `import.go:675`. Leaf,
   low risk.
2. **import_job_repository → pgx** — CRUD (sqlc/pgx) + `Save()` whole-flow to a pgx tenant
   tx + `SaveEventOnTx`; rewire `import.go:107`. **Removes a GORM outbox caller.**
3. **Legacy processor metadata writes → pgx** — field `*pgxpool.Pool`, the 2 raw Exec →
   pgx; rewire `import.go:243`. Import module then GORM-free.
4. (After tax is also done) the outbox `gorm.io/gorm` import can drop — see master plan.

## 7. Risks & verification
| Risk | Mitigation |
|------|------------|
| Import is data-destructive/creative (leases, payments, owners) — correctness critical | Convert behind unchanged interfaces; run the import integration suites; smoke a legacy-combo import on the populated dev DB. |
| Atomicity regression on `Save()` | Flip the writer WITH its tx boundary; `SaveEventOnTx` must share the job-write tx. |
| RLS pool availability | Use the same RLS-subject pgx pool the `user` background runner uses; ensure it's non-nil in bootstrap (not flag-gated off). |
| Nil-safe `WithDB` metadata path | Preserve the nil-skip behavior; only the driver type changes. |
| Cross-module test callers | `make pre-push` (unit + integration compile) before every push; grep callers incl. `_test.go`. |
