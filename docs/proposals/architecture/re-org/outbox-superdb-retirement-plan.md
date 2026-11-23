# SuperDB / Outbox pgx Retirement — Implementation Plan (#412)

> ✅ **COMPLETE (2026-10-04).** `app.SuperDB` was retired (#412/#1093) and the OutboxStore is
> now **pgx-only** — the GORM `*gorm.DB` field, `SaveEvent(tx *gorm.DB)`, the GORM fallback
> branches, the legacy constructors, and the gorm import were all removed (#1137). Production
> runs `outbox.NewOutboxStorePgx(app.SuperPgxPool)`; the ~56 integration callers migrated to
> `NewOutboxStorePgx(pool)` and the no-pool unit tests use `outboxtest.NewFake()` behind the new
> narrow `outbox.Writer` port (#1135 financial, #1136 owner/user). The sibling inbox store was
> flipped the same way (#1138). The plan below is retained as the historical design record.

Fully-scoped plan to retire `app.SuperDB` (the GORM superuser handle). This is the
GORM-exit capstone and the highest-blast-radius change in the system (event
delivery), so it gets its own dedicated, test-validated PR — NOT bundled.

## Revision History
| Date | Change |
|------|--------|
| 2026-10-04 | ✅ **DONE.** Outbox store collapsed to pgx-only (#1137): dropped the `*gorm.DB` field, `SaveEvent(tx *gorm.DB)`, GORM fallbacks, legacy constructors, gorm import. Preceded by the `outbox.Writer` port + `outboxtest.Fake` migration of service fields/unit tests (#1135 financial, #1136 owner/user). `app.SuperDB` already gone (#412/#1093). Inbox store flipped in parallel (#1138, open). |
| 2026-10-02 | Plan written after full scoping (method inventory + caller/test survey). |

## Why it's bigger than a one-line swap
- `app.SuperDB *gorm.DB` has **3 consumers**: `app.OutboxStore` (publisher/DLQ),
  the audit writer (`register_routes.go`), and the `migrationDB` alias (`main.go`).
- `outbox.NewOutboxStore(db *gorm.DB)` is called in **~90 places — almost all tests**
  passing a GORM handle. **No interface seam** (`app.OutboxStore` is concrete).
  → A straight `*gorm.DB`→`*pgxpool.Pool` signature change ripples to ~90 files.
- The OutboxStore has **~22 methods** on `s.db` (the SuperDB handle): the publisher
  (`GetUnpublishedEvents(WithMaxRetries)`, `ProcessEventsWithLock`, `MarkAsPublished`,
  `MarkManyAsPublished`, `RecordPublishingError`, `GetFailedEvents`), the DLQ
  (`PromoteToDeadLetter`, `ListDeadLetter`, `CountDeadLetter`, `GetDeadLetterEvent`,
  `RequeueFromDeadLetter`, `DiscardFromDeadLetter`), and cleanup/metrics
  (`CountByStatus`, `CleanupDeadLetterEvents`, `CleanupPublishedEvents`,
  `DeleteFailedEventsByIDs`, `CountUnpublished`, `CountFailed`).
- `SaveEvent(ctx, tx *gorm.DB, …)` takes the **caller's** GORM tx (app.DB, not
  SuperDB) → **keep its signature** (no caller ripple). Only its `tx==nil` fallback
  touches `s.db`. `SaveEventOnTx` (pgx) already exists for pgx-tx callers.

## Design — dual-backend store (additive, no test ripple)
1. Add `pool *pgxpool.Pool` to `OutboxStore` + `NewOutboxStorePgx(pool) *OutboxStore`.
   Keep `NewOutboxStore(db *gorm.DB)` for the ~90 test callers (pool nil → GORM path).
2. Each of the ~22 `s.db` methods: `if s.pool != nil { return s.<m>Pgx(ctx, …) }`
   then the existing GORM body. The pgx bodies live in a new `store_pgx.go`
   (one `scanOutboxEvent` helper; `discarded_by::text`→`*string`→`*uuid.UUID` to
   avoid pgtype friction; nullable `*time.Time`/`*string` scan directly in pgx v5).
3. `SaveEvent` fallback: `if tx != nil { gorm } else if s.pool != nil { pgx standalone insert (reuse marshalOutboxEvent) } else { gorm s.db }`.
4. Production wiring: `app.OutboxStore = outbox.NewOutboxStorePgx(app.SuperPgxPool)`.

## Audit writer
`register_routes.go` does `app.SuperDB.DB()` → `*sql.DB`. Open a dedicated
`*sql.DB` on the super DSN in `main.go` (or expose one alongside `SuperPgxPool`) and
pass it to the audit service; drop the `app.SuperDB` dependency.

## Then delete `app.SuperDB`
Remove the field (`application.go:26`), the assignment (`main.go:172`), and the
`NewOutboxStore(app.SuperDB)` call. `go build ./... ` + grep for `SuperDB` = 0.

## Test strategy (REQUIRED — the pgx path must not ship untested)
- Convert the **core** outbox tests `internal/shared/infrastructure/messaging/outbox/integration_test.go`
  (~5 sites) to `NewOutboxStorePgx(pool)` so the new publisher/DLQ pgx path is
  exercised (GetUnpublished → Process → MarkPublished → Promote → List/Requeue/Discard → cleanup).
- Leave the other ~85 callers on the GORM path (they test OTHER components via
  `SaveEvent`, not the publisher).
- Run `projector_dlq_test.go` + the outbox integration suite green before PR.

## Sequencing (own PR, ~1 focused pass)
1. `store_pgx.go` (pgx bodies) + dual-backend delegation in `store.go`.
2. Convert core outbox integration tests to pgx; get them green.
3. Wire production (`NewOutboxStorePgx(SuperPgxPool)`).
4. Audit writer → dedicated `*sql.DB`.
5. Delete `app.SuperDB`; `go build ./...`; full outbox + projector-DLQ suites.
6. (Later) migrate remaining GORM `SaveEvent(tx)` callers → `SaveEventOnTx` as
   those flows move to pgx; then drop the GORM path + GORM import entirely.

## Risk notes
- Highest-blast-radius path (all event delivery). Do it rested, not bundled.
- The dual-backend keeps the GORM path as a safety net during rollout; the pgx
  path is validated by the converted core tests before production uses it.
- Row parity: the pgx reads must match the GORM struct exactly (see the SELECT
  column list already used in `GetUnpublishedEventsWithMaxRetries`).
