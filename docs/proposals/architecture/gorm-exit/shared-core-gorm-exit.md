# Shared-Core + Wiring GORM Exit (the Tail)

> Companion to the per-module plans + the [master plan](./gorm-exit-master-plan.md).
> This covers the GORM **foundation** (`internal/shared/infrastructure`), the
> `cmd/api/bootstrap` wiring, dead code, and the small shared stragglers. The headline:
> `app.DB *gorm.DB` is the app-user RLS connection threaded through everything — it is
> the **final milestone**, flipped only after every module above is pgx.

## Revision History
| Date | Change |
|------|--------|
| 2026-10-05 | **Production app.DB pool-collapse → baseline 3 (Phase A).** Removed the GORM `app.DB` handle: `application.go` dropped `DB *gorm.DB` (field + `NewApplication` param + `DB: db` + shutdown close + gorm import) — now gorm-free. All app-user DB access runs on `app.PilotPgxPool` (always-on RLS pgx pool; it already carries the Vault dynamic-cred provider, so no behaviour loss). Consumers rerouted: `register_routes.go` `/health/db` + `/health/ready` → `PilotPgxPool.Ping`, `SetupHealthRoutes` → `stdlib.OpenDBFromPool(PilotPgxPool)`; `init_modules.go` startup ledger-invariant orphan-count → `SuperPgxPool.QueryRow` (**latent-bug fix**: old `app.DB.Raw` ran RLS-blind with no tenant GUC → always 0; now correctly counts cross-tenant). `main.go` dropped the `NewAppPostgresConnection` call + the dead commented `registerBulkImportRoutes` block; deleted the Go-ignored `_examples/` dir. **Audit finding:** `postgres.go` stays on the ratchet because `NewPostgresConnection`/`SetupSchemas` are still used by 6+2 integration `_test.go` files — so Phase A delivers application.go only (4→3); the postgres.go factory removal moves to Phase B with those test conversions. Verified: unit lane green (124 ok), ratchet green, **live boot smoke on dev** (clean start, health endpoints healthy, orphan-count works). |
| 2026-10-05 | **`transaction_context.go` DELETED → baseline 4.** The entire file (`WithTx`/`TxFromContext`/`GetDB`/`RunInTransaction`/`MustRunInTransaction`, all over `*gorm.DB`) had **0 production callers** — the only live `GetDB(ctx,r.db)` hits were in a dead `/* */` block in `owner_portal_repository.go`. Its 3 test consumers were converted to local GORM-tx seams so the shared helpers could go: `user_provisioning_service_test.go` (mock repos + fake outbox; added a local `runInTx` over `w.db.Transaction`, dropped the `database` import), `invoice_ledger_posting_g4_test.go`'s `dbTransactor` (service repos run on the pgx pilot pool, so the GORM tx is just the test's atomicity seam → `t.db.Transaction` wrapper), and `documents/receipt_generator_adapter_test.go` (the adapter is now pgx `RunInTenantTx`; the test's `database.GetDB(ctx,db)` returned the already-RLS-scoped `tx`, so → `rlsDB := tx`, dropped `database`+`context` imports). Then the file and `transaction_context_test.go` were removed. Verified: unit lane green (124 ok); documents receipt tests pass **live** against dev; financial g4 payment-leg + commission-math integration tests green. **Remaining tail: `postgres.go` `app.DB` factory + 2 test harnesses + `application.go`, then drop gorm from `go.mod`.** |
| 2026-10-05 | **RLS-core GORM half REMOVED → baseline 5.** `database/tenant_context.go` dropped its dead GORM half — `SavepointConnPool`/`savepointTx` (GORM `ConnPool`/`TxCommitter`), `ContextWithSavepointPool`/`SavepointPoolFromContext`, `RegisterTenantContextCallbacks`, `redirectToRLSConn`, `RunInBackgroundRLSContext`, `RunInSystemContext`, and the `gorm.io/gorm`/`fmt`/`sync/atomic` imports — keeping the gorm-free helpers (`ContextWithTenant`/`UserRole`, `TenantFromContext`/`UserRoleFromContext`, `ContextWithRLSConn`/`RLSConnFromContext` (`*sql.Tx`, used by the reporting RLS runner), `SetExecutionRole`/`GetExecutionRole`). `postgres.go` dropped the now-dead `RegisterTenantContextCallbacks(db)` call (its only live caller). All prod callers of the removed funcs were already gone; the 2 test consumers were converted: `set_role_integration_test.go` **ported to the pgx twins** `RunInSystemTx`/`RunInTenantTx` (verified LIVE against dev — 6/6: SET LOCAL ROLE sets `app_user` + reverts after commit, tenant+user_role GUCs set, rollback clean), and `user_provisioning_service_test.go`'s SQLite fake transactor swapped `RunInBackgroundRLSContext`→`RunInTransaction` (SQLite has no RLS; equivalent). A stale `SavepointConnPool` comment in `import_orchestrator_jobs.go` was corrected to describe the current per-record isolation. Unit lane green (124 ok). **Remaining tail: `transaction_context.go` (0 prod callers, ~4 test consumers) + `postgres.go` `app.DB` factory + 2 test harnesses + `application.go`, then drop gorm from `go.mod`.** |
| 2026-10-05 | **Middleware GORM request-tx engine REMOVED → baseline 6.** `presentation/middleware/tenant_context.go` dropped the entire GORM branch (`rlsDB` var, `SetRLSDatabase`, `SetExecutionRole`, the per-request `*sql.Tx` + `SET ROLE`/GUCs + `ContextWithRLSConn` + GORM-session `WithTx`, `gorm.io/gorm`+`database/sql` imports); kept `ContextWithTenant`/`ContextWithUserRole` seeding, tenant-status check, and the lazy pgx UoW. Its last `RLSConnFromContext` consumer — `owner_statement_service.go` `queryInSavepoint` — was vestigial (all 3 readers already run self-contained pgx `RunInTenantTx`) and was removed. The reporting aggregator (`aggregators/runner.go`) never read the middleware conn — it is fed by `SQLRLSAggregationRunner.Run` (own RLS `*sql.Tx` + `ContextWithRLSConn`; `agency_rollup_service.go:154`). `cmd/api/main.go` dropped the `SetRLSDatabase`/`middleware.SetExecutionRole` calls. No live `GetDB`/`WithTx`/`TxFromContext` callers remain (sole `GetDB(ctx,r.db)` hits are in dead `/* */` code). Verified: unit lane + owner integration (incl. statement aggregation) green. **Remaining tail: RLS core (`tenant_context.go`/`transaction_context.go`) + `postgres.go` `app.DB` factory + 2 test harnesses + `application.go`, then drop gorm from `go.mod`.** |
| 2026-10-04 | **cmd-wiring slice 1 + property harness → baseline 11.** `recurring_invoice_wiring.go` adapters → pgx on `app.PilotPgxPool` (`RunInSystemTx`/`RunInTenantTx`), gorm import dropped (§6), integration-tested in `cmd/api/bootstrap/modules`. Property HTTP harness (§8) rewritten off the removed GORM `TestDBContainer` onto the shared pgx testbed, renamed `_test.go` (off the ratchet); package back in `INTEGRATION_TEST_PACKAGES`. **Remaining tail: RLS core (`tenant_context.go`/`transaction_context.go`) + `postgres.go` `app.DB` factory + 2 test harnesses + cmd (first_invoice/temporal/application/schema_check/encrypt-documents).** |
| 2026-10-04 | **Messaging infra DONE → baseline 13.** Outbox store **pgx-only** (#1135 `outbox.Writer` port + `outboxtest.Fake` on financial; #1136 owner/user; #1137 collapsed `outbox/store.go` — dropped `*gorm.DB`, `NewOutboxStore`/`NewOutboxStoreWithTracer`/`SaveEvent(tx *gorm.DB)` + GORM fallbacks + the gorm import; prod `NewOutboxStorePgx(app.SuperPgxPool)`, ~56 integration callers migrated). Inbox store **pgx-only** (#1138, open): `inbox/store.go` over `*pgxpool.Pool`, every op via `database.RunInSystemTx` (SET LOCAL ROLE exec role, no tenant GUC); `NewInboxStorePgx(pool)`, removed legacy constructors/tracer/gorm import; new `inbox.Store` interface + `inboxtest.Fake`, ~40 handler files swept `*inbox.InboxStore`→`inbox.Store`; prod wires `app.InboxStore = inbox.NewInboxStorePgx(app.PilotPgxPool)`. §5 (outbox removal) + the inbox line of §4 are now CLOSED. **Remaining tail: the RLS core (`tenant_context.go`/`transaction_context.go`) + `postgres.go` `app.DB` factory + test harnesses + cmd wiring.** |
| 2026-10-02 | Initial plan from catalog. Identifies 4 dead files to delete now, 2 quick wins (numbering, documents lookup), the pgx background-RLS twin that unblocks the handler tier, and the app.DB tail. |

## 1. Immediate: DEAD code to DELETE (zero-risk ratchet wins)
| File (lines) | Why dead |
|--------------|----------|
| `internal/shared/query/gormq/gormq.go` (98) | No production callers; live code uses `query.BuildWhere`/`OrderBySQL`. Delete + its `gormq_test.go`; scrub doc mentions in `query.go`. |
| `internal/infrastructure/repositories/bulk_import_job_adapter.go` (312) | `NewBulkImportJobRepositoryAdapter` has zero references anywhere. |
| `internal/shared/infrastructure/events/event_aware_unit_of_work.go` (199) | Only built by the unused `event_system.CreateUnitOfWork`. |
| `internal/shared/infrastructure/events/postgres_outbox_repository.go` (212) | Superseded by `messaging/outbox/store.go`; zero usages. |
| (+ in `events/event_system.go`) the unused `CreateUnitOfWork` method | Removing it drops that file's GORM import. |

These 4 deletions take the ratchet down with no behavior change — do first, verify with the unit lane.

## 2. Quick wins (pgx sibling / trivial)
| File (lines) | Conversion |
|--------------|------------|
| `internal/shared/numbering/repository.go` (116) | A pgx sibling (`pgx_repository.go`, `NewPgxRepository(tx)`) already implements the same `Repository` interface. Add a **pool-backed** pgx variant (or route via the pgx UoW) and repoint `numbering.NewService` (wired at `bootstrap/modules/financial_routes.go:373`); delete the GORM repo. |
| `cmd/api/bootstrap/modules/documents.go` (787) | Already ~all pgx (`app.PilotPgxPool`). The ONLY GORM touch is `gormUserNameLookup{db: app.DB}` reading `user_management.users`. Replace with a pgx reader on the pilot pool → file drops GORM. |

## 3. The enabler: a pgx background-RLS twin
Many event handlers (financial ×7, reporting ×1, messaging scheduler, tax ×2) hold
`db *gorm.DB` ONLY to call `database.RunInBackgroundRLSContext(ctx, db, tenantID, …)`
(GORM) or `RunInSystemContext(ctx, db, …)`. The pgx equivalents already exist —
`RunInTenantTx(ctx, pool, tenantID, role, …)` and `RunInSystemTx` in
`database/pgx_tenant_context.go`. Provide a thin pgx **background-RLS** helper (or use
`RunInTenantTx` directly, as the owner/user handlers already do) so each handler can drop
its `*gorm.DB` and take the pilot pool. This single primitive unblocks the whole handler
tier across modules.

## 4. Shared/infrastructure foundation (the core, convert late)
| File (lines) | Role | Order |
|--------------|------|-------|
| ~~`database/tenant_context.go` (417)~~ | ✅ **DONE (baseline 6→5).** GORM half removed (`RegisterTenantContextCallbacks`, `RunInBackgroundRLSContext`, `RunInSystemContext`, `SavepointConnPool`/`savepointTx`, savepoint-pool ctx helpers + gorm import). Kept the gorm-free helpers. `postgres.go` call dropped; `set_role_integration_test.go` ported to pgx twins (live-verified), `user_provisioning_service_test.go` → `RunInTransaction`. | ✅ done |
| ~~`database/transaction_context.go` (74)~~ | ✅ **DONE (baseline 5→4).** 0 prod callers; 3 test consumers converted to local GORM-tx seams (`user_provisioning_service_test` `runInTx`, g4 `dbTransactor` `db.Transaction`, documents receipt `rlsDB := tx`), then file + test deleted. pgx twin = `pgx_tx_context.go`. | ✅ done |
| ~~`messaging/inbox/store.go` (412)~~ | ✅ **DONE (#1138, open).** Now pgx-only over `*pgxpool.Pool`; every op via `database.RunInSystemTx` (SET LOCAL ROLE exec role, no tenant GUC). `NewInboxStorePgx(pool)`; legacy constructors/tracer/gorm import removed. New `inbox.Store` interface + `inboxtest.Fake`; ~40 handler files swept to the interface. | ✅ done |
| ~~`messaging/outbox/store.go` (733)~~ | ✅ **DONE (#1137).** Collapsed to pgx-only — `*gorm.DB` field, `NewOutboxStore`/`NewOutboxStoreWithTracer`/`SaveEvent(tx *gorm.DB)` + all GORM fallbacks + the gorm import removed. Prod `NewOutboxStorePgx(app.SuperPgxPool)`. | ✅ done |
| ~~`messaging/outbox/listener.go`~~ | ✅ DONE — dead GORM handle removed; the listener drives off the DSN (`pq.Listener`) + the processor, no `*gorm.DB`. Off the ratchet. |
| ~~`database/postgres.go` (204)~~ | ✅ **DONE (baseline 1→0).** Gorm-free: `NewPostgresConnection`/`NewPostgresConnectionForMigrations`/`SetupSchemas` → `*sql.DB`; dead `NewAppPostgresConnection`+`dynamicDSNConnector` deleted; migration runner consumes `*sql.DB`. 4 dead root test consumers deleted; 2 live legacy consumers keep a local `gorm.Open`. | ✅ done |

## 5. Outbox GORM-import removal (the 2-caller gate) — ✅ DONE (#1135/#1136/#1137)
Tax + import migrated to `SaveEventCtx`/pgx (their own plans), removing the last production
`SaveEvent(tx *gorm.DB)` callers. Then a narrow `outbox.Writer` port (`SaveEventCtx`) +
`outboxtest.Fake` were introduced and the financial (#1135) then owner/user (#1136) service
fields + unit tests moved onto them. #1137 collapsed `outbox/store.go` to **pgx-only** —
deleted the `*gorm.DB` field, `NewOutboxStore`/`NewOutboxStoreWithTracer`,
`SaveEvent(ctx, tx *gorm.DB)`, all per-method GORM fallback branches, and the gorm import
(baseline 15→14). Production runs `NewOutboxStorePgx(app.SuperPgxPool)`; ~56 integration-test
callers now use `NewOutboxStorePgx(pool)` and no-pool unit tests use `outboxtest.NewFake()`.
**Outbox is GORM-free** (store + listener both pgx-only; off the ratchet).

## 6. cmd/api/bootstrap wiring (convert LAST, mostly trivial residue)
| File (lines) | GORM residue |
|--------------|--------------|
| `bootstrap/application.go` (290) | Owns `DB *gorm.DB`. Inbox already flipped — prod wires `app.InboxStore = inbox.NewInboxStorePgx(app.PilotPgxPool)` (#1138). Remaining: drop `DB` once the `app.DB` factory flip lands. |
| ~~`bootstrap/schema_check.go` (343)~~ | ✅ **DONE.** Reads live columns via pgx `information_schema` (tag reflection unchanged); `main.go` opens a short-lived pgx pool over the migration DSN. gorm import dropped. |
| ~~`bootstrap/modules/temporal.go` (1014)~~ | ✅ **DONE.** `tenantFlagProvider`/lifecycle-handler/reconciler → `RunInTenantTx`/`RunInSystemTx` on `app.PilotPgxPool` (reconciler reuses the SECDEF tenant lister). gorm import dropped. |
| ~~`bootstrap/modules/first_invoice_wiring.go` (415)~~ | ✅ **DONE.** `gormTransactor` removed (sole consumer: invoice-settlement service); `financial_startup.go` wires `NewInvoicePaymentService` with the pgx transactor. `pgxTransactor` reworked to enlist-or-open (`database.InTenantTx`) — enlists in the ambient import tx, opens a fresh tenant tx on HTTP. gorm import dropped (baseline 11→10). |
| ~~`bootstrap/modules/recurring_invoice_wiring.go` (334)~~ | ✅ **DONE.** `sysRunner`/`tenantListerAdapter`/`rlsRunner` → pgx on `app.PilotPgxPool` via `RunInSystemTx`/`RunInTenantTx`; gorm import dropped (baseline 13→12). Integration-tested in `cmd/api/bootstrap/modules`. |
| (documents.go — see §2 quick win) | one `gormUserNameLookup`. |

## 7. Standalone CLI (independent, lowest priority)
`cmd/encrypt-documents/main.go` (485) — one-off migration binary with its OWN GORM
connection (`files.files`), not wired into the app. Convert independently or retire if the
migration has already run everywhere. Confirm before deleting.

## 8. property straggler — ✅ DONE
`internal/modules/property/presentation/handlers/http_integration_test_setup.go` was rewritten off the
removed GORM `TestDBContainer` onto the shared pgx testbed and renamed to `_test.go` (off the ratchet,
baseline 12→11). The drifted suite was rewritten against current request/response types + production-style
service wiring; the package is back in `INTEGRATION_TEST_PACKAGES`.

## 9. Phased plan
1. ✅ **Deletes** (§1) — 4 dead files + dead `CreateUnitOfWork`. Ratchet −4/−5, zero risk.
2. ✅ **Quick wins** (§2) — numbering → pgx sibling; documents `gormUserNameLookup` → pgx. −2.
3. ✅ **pgx background-RLS twin** (§3) — handler tier across modules now on `RunInTenantTx`/`RunInSystemTx`.
4. ✅ **Inbox** → pgx `RunInSystemTx` (#1138, open). Hot path; `inbox.Store` interface + `inboxtest.Fake`.
5. ✅ **Outbox GORM removal** (#1135/#1136/#1137, see §5) — store is pgx-only; listener GORM handle already removed (off the ratchet).
6. **cmd wiring residue** (§6) — ✅ recurring-invoice, first-invoice, temporal, schema_check, import orphan-finder all done. Remaining: `application.go` + the standalone `encrypt-documents` CLI (capstone).
7. **RLS core + connection factory LAST** — `tenant_context.go` → `transaction_context.go` → `postgres.go` (flip `app.DB` to pgx). The final milestone; retire `schema_check.go` with the domain tags.
   - ✅ `tenant_context.go` (middleware + database halves) removed; `transaction_context.go` deleted; `app.DB` pool-collapse done.
   - ✅ **Test harnesses off GORM (baseline 3→1):** `testbed.go` flipped to `*sql.DB` (#1148); `base_integration_suite.go` rewritten as a gorm-free testbed-backed adapter with standalone seed helpers (`SeedTenantOrg/SeedUser/SeedRenter/SeedLease/SeedRentPayment`). The ~22 consumer suites were converted off `*gorm.DB`; the FK-free AutoMigrate schemas were replaced by seeding FK parents against the real goose-migrated schema (which surfaced + fixed two latent prod bugs — `renter_activations.updated_by` and the `activation_status` enum — via migration).
   - ✅ **`postgres.go` gorm-free (baseline 1→0, infra exit COMPLETE):** `NewPostgresConnection`/`NewPostgresConnectionForMigrations`/`SetupSchemas` return/take `*sql.DB`; dead `NewAppPostgresConnection`+`dynamicDSNConnector` deleted; `cmd/api/main.go` migration runner consumes `*sql.DB` directly. Of the "6+2" consumers, 4 were **dead** root-`integration_tests` files (not in the CI list; pre-existing import cycle + removed-symbol refs + need a live `:8080` server) → deleted; the 2 live legacy consumers (`financial`/`reporting`) keep a local `gorm.Open` over the `*sql.DB` (behaviour-neutral). Infra ratchet baseline now **0**.
   - 🔴 **Drop `gorm.io/gorm` from `go.mod` (next PR):** convert the `_test.go` `*gorm.DB` fixture seeders (~50 files; prod repos already pgx) + retire domain `gorm.io/datatypes`/struct tags, then remove gorm from `go.mod` and delete the ratchet guard.

## 10. Risks & verification
| Risk | Mitigation |
|------|------------|
| RLS/isolation correctness (`tenant_context.go` touches every request) | Convert last, keep GORM path until no `GetDB`/GORM repo remains; dual UoW already commits in lockstep. |
| Inbox idempotency (many callers) | Preserve exactly-once semantics; integration-test the hot path. |
| Deleting "dead" code that's secretly wired by reflection/DI | grep callers incl. `_test.go` + name-based wiring before each delete. |
| `app.DB` flip blast radius | Only after every module is pgx; it's mechanical at that point. |
| Background-job SET ROLE / NOINHERIT contract | The pgx twins must SET ROLE app_user; smoke on populated dev DB (testcontainers mask grants). |
