# Production Release Readiness

Living checklist of open threads and the pre-go-live sequence. Status verified
against the codebase on 2026-10-02. Update per PR.

## Legend
✅ done · 🟡 partial · 🔴 open · ⏸️ deferred (by decision)

## 1. In-flight / recently merged
- ✅ Invoice-first agency payment: #6 settlement clobber (#1089), "Payment not
  found" invoice_id fix (#1089), modal-open UX (#1089).
- ✅ Universal payment clearance — cheque/bank stage pending → mark cleared, both
  billing modes (#1090); pending-cheque method display + reverse-pending (#1091).

## 2. Must-fix before production (correctness / data)
- ✅ **`owners.tax_management_preference` default violates its CHECK — FIXED
  (`20261002223218_fix_owners_tax_management_default.sql`, 2026-10-02; GH #919).**
  Default was `'agency_managed'` (`20250829131600`) while the CHECK was tightened to
  `IN ('owner','agency','exempt')` (`20251021000006`) with no matching
  `SET DEFAULT`. The migration sets the default to `'agency'` (an allowed value) +
  defensively normalizes stray legacy values. Verified on dev: default now
  `'agency'`. **Close GH #919.**
- ✅ **Schedule-mode ledger feeder gap — RESOLVED in code by the GORM exit
  (PR #1159).** The original failure was a cross-driver split: the pgx
  renter-account insert FK-referenced an engagement created *uncommitted* on a
  separate GORM connection → `fk_renter_accounts_engagement` 23503 → ~0
  renter_accounts → invoice-first ledger poster skipped → Total Commissions 0.
  With GORM fully removed the import now runs as **one ambient pgx tenant tx**
  (`import_event_handler.go` → `RunInBackgroundRLS` → `RunInTenantTx`, stashed in
  ctx); both the engagement write (`engagement_repository.go` Create) and
  `RenterAccountService.CreateRenterAccount` go through `database.InTenantTx`
  (enlist-or-open), so the renter-account insert **enlists in the same tx** and
  sees the uncommitted engagement/owner FK chain, with each fallible sub-unit
  savepoint-isolated. Verified on dev (KCRA, invoice mode): renter_accounts
  2→636, import 1004/1010, 0 FK/25P02; integration test
  `TestInTenantTx_EnlistSavepointIsolatesFailure`. **Downgraded follow-up (not a
  blocker):** dev confirmation was invoice-mode — run **one schedule-mode
  re-import smoke before the first prod pgx import** to confirm the schedule-mode
  path end-to-end.
- 🔴 **`migration_role` CREATE-on-database grant** is dropped on dev-volume
  recreation; ensure prod grants it out-of-band (new-schema migrations 500 without
  it). Ops checklist item.
- ✅ **`migration_role` type/jobs ownership completion — DONE (dev + staging + prod).**
  Phase 1's ownership transfer missed `pg_type`, so application enums stayed
  superuser-owned and `ALTER TYPE … ADD VALUE` (`20261005133200`) failed under the
  `migration_role` runner. Delivered as a one-time, idempotent **out-of-band superuser
  step** in `docs/implementation/security/dev-prod-role-parity/PHASE5-RUNBOOK.md` (NOT a
  goose migration — it reassigns superuser-owned objects, which the `migration_role`
  runner can't do and which fails the `TestMigrationsAfterPhaseOneAreMigrationRoleRunnable`
  guard). Applied + verified (enum + relation ownership → `0`) on all three envs 2026-10-06.
  Rollout surfaced two edge cases now baked into the runbook: `public.requestor_type_enum`
  (type loop de-scoped from the schema list) and column-owned sequences (`river_job_id_seq`
  — skipped; they follow their table).

## 3. Correctness items VERIFIED DONE (no action)
- ✅ Tax module schema/domain drift — reconciled (`20250830000000_consolidate_tax_schemas.sql`
  + targeted fixes). (Tax code still GORM — see §4.)
- ✅ Financial revenues/commissions drift — reconciled
  (`20260907191514_add_revenue_domain_drift_columns.sql`).
- ✅ Vault dynamic-cred expiry — `BeforeConnect` + bounded `MaxConnLifetime`
  (`pgx_dynamic_creds.go`), wired into pilot + River pools. Fixes the 2026-09-27 incident.
- ✅ Casbin authz — **enforcing by default** (`AUTHZ_CASBIN_ENFORCE_ENABLED` defaults
  on; fails safe to legacy check when the enforcer can't decide).

## 4. GORM-exit (internal refactor — ✅ COMPLETE: `go.mod` gorm-free, baseline **0**, PR #1155)
Low per-file risk; **the shared engine is high blast radius** — reach a stable
checkpoint before go-live, don't launch mid-migration. **✅ COMPLETE (PR #1155):**
the ratchet is at **0**, `go.mod`/`go.sum` carry no `gorm.io/*`, and no file (prod or
test) imports `gorm.io/gorm`. All 21 modules + the shared RLS core + cmd wiring + the
`app.DB` factory + the `_test.go` seeding harnesses are off GORM; `datatypes.JSON` and
the struct tags are retired. The app-layer guard now asserts the empty set.
- ✅ **Messaging infra — DONE.** Outbox store pgx-only (#1135 `outbox.Writer` port +
  `outboxtest.Fake` on financial; #1136 owner/user; #1137 collapsed `outbox/store.go` —
  dropped `*gorm.DB`/legacy constructors/`SaveEvent(tx)`/GORM fallbacks + gorm import).
  Inbox store pgx-only (#1138, open/under review — `inbox/store.go` over `*pgxpool.Pool`
  via `database.RunInSystemTx`; `inbox.Store` interface + `inboxtest.Fake`; ~40 handler
  files swept). Prod: `NewOutboxStorePgx(app.SuperPgxPool)` + `NewInboxStorePgx(app.PilotPgxPool)`.
- ✅ **SuperDB retirement (#412/#1093) — DONE.** `app.SuperDB` (GORM superuser) is gone;
  the outbox publisher/DLQ/cleanup run on `SuperPgxPool`.
- ✅ **Financial / tax / reporting modules — DONE** (all cleared to 0 GORM imports). Note:
  `domain/invoice.go`, `domain/transaction.go` keep GORM **tags** until `AutoMigrate` is
  removed (the ratchet tracks the import, not the tags).
- ✅ **cmd-wiring + prod-code batches + encrypt-documents — DONE (baseline 13→7).** `recurring_invoice_wiring.go`
  + `first_invoice_wiring.go` (invoice-settlement on an enlist-or-open pgx transactor) + `temporal.go`
  + `schema_check.go` + the `import.go` orphan-finder + the standalone `encrypt-documents` CLI all → pgx;
  property HTTP harness rewritten onto the shared pgx testbed (off the ratchet) + back in the integration lane.
- ✅ **Middleware GORM request-tx engine — REMOVED (baseline 7→6).** `presentation/middleware/tenant_context.go`
  dropped the entire GORM branch (`rlsDB`, `SetRLSDatabase`, `SetExecutionRole`, the per-request
  `*sql.Tx` + `SET ROLE`/GUCs + `ContextWithRLSConn` + GORM session `WithTx`); kept the
  `ContextWithTenant`/`ContextWithUserRole` seeding, tenant-status check, and the lazy pgx UoW.
  Its last `RLSConnFromContext` consumer — `owner_statement_service.go` `queryInSavepoint` — was
  vestigial (all 3 readers already run self-contained pgx `RunInTenantTx`) and was removed too. The
  reporting aggregator (`aggregators/runner.go`) never read the middleware conn — it is fed by
  `SQLRLSAggregationRunner.Run`, which opens its own RLS `*sql.Tx` and sets `ContextWithRLSConn`
  (verified: `agency_rollup_service.go:154`, `agency_rollup_event_handler.go:203`). `cmd/api/main.go`
  dropped the `SetRLSDatabase`/`middleware.SetExecutionRole` calls. Verified: unit lane + owner
  integration (incl. statement aggregation) green.
- ✅ **RLS-core GORM half REMOVED (baseline 6→5).** `database/tenant_context.go` dropped the dead GORM
  half — `SavepointConnPool`/`savepointTx`, `RegisterTenantContextCallbacks`, `redirectToRLSConn`,
  `RunInBackgroundRLSContext`, `RunInSystemContext`, and the `gorm.io/gorm`/`fmt`/`sync-atomic`
  imports — keeping the gorm-free helpers (`ContextWithTenant/UserRole`, `RLSConnFromContext`,
  `SetExecutionRole`/`GetExecutionRole`). `postgres.go` dropped the now-dead
  `RegisterTenantContextCallbacks(db)` wiring. Test consumers converted off GORM:
  `set_role_integration_test.go` **ported to the pgx twins** (`RunInSystemTx`/`RunInTenantTx`) and
  verified **live against dev** (6/6 pass — SET LOCAL ROLE + GUCs + revert-after-commit + rollback);
  `user_provisioning_service_test.go`'s SQLite transactor swapped `RunInBackgroundRLSContext`→
  `RunInTransaction` (no RLS on SQLite, equivalent). Unit lane green (124 ok).
- ✅ **`transaction_context.go` DELETED (baseline 5→4).** The whole file (`WithTx`/`TxFromContext`/
  `GetDB`/`RunInTransaction`/`MustRunInTransaction`) had 0 production callers; its 3 test consumers
  were converted to local GORM-tx seams — `user_provisioning_service_test.go` (mock repos; local
  `runInTx` over `db.Transaction`), `invoice_ledger_posting_g4_test.go`'s `dbTransactor` (pgx repos on
  the pilot pool; `db.Transaction` wrapper), `documents/receipt_generator_adapter_test.go` (`rlsDB :=
  tx` directly, mirroring the now-pgx adapter) — then the file + its test were removed. Verified: unit
  lane green (124 ok), documents receipt tests pass live, financial g4 payment-leg/commission
  integration tests green.
- ✅ **Production app.DB pool-collapse — DONE (baseline 4→3).** The GORM `app.DB` handle was removed:
  `application.go` dropped the `DB *gorm.DB` field + ctor param + shutdown close (gorm-free now). All
  app-user DB access runs on `app.PilotPgxPool` (the always-on RLS pgx pool). Consumers rerouted:
  `/health/db` + `/health/ready` → `PilotPgxPool.Ping`; `SetupHealthRoutes` → `stdlib.OpenDBFromPool`;
  the startup ledger-invariant orphan-count → `SuperPgxPool.QueryRow` (bypasses RLS — **fixes a latent
  bug**: the old `app.DB.Raw` ran RLS-blind with no tenant GUC and always saw 0; it now correctly
  counts across tenants). `main.go` dropped the `NewAppPostgresConnection` call + the dead commented
  `registerBulkImportRoutes` block; deleted the Go-ignored `_examples/` dir. **Live boot smoke on dev:
  app starts clean, health endpoints healthy, orphan-count works.** `postgres.go` stays on the ratchet
  — its `NewPostgresConnection`/`SetupSchemas` are still used by 6+2 integration test files (Phase B).
- ✅ **Test harnesses off GORM — `testbed.go` + `base_integration_suite.go` (baseline 3→1).**
  The migrate-once `testbed.go` flipped to `*sql.DB` (#1148); `base_integration_suite.go` rewritten as
  a gorm-free, **testbed-backed adapter** (lazy shared testbed via `sync.Once`; `SetupTestDatabase`/
  `SetupBareTestDatabase` return a `*sql.DB`-backed `TestDBContainer`; standalone `SeedTenantOrg`/
  `SeedUser`/`SeedRenter`/`SeedLease`/`SeedRentPayment` helpers). The ~22 consumer suites across
  auth/property/rental/maintenance/documents/owner/user/financial + the shared RLS subpackages were
  converted off `*gorm.DB` seeding. Crucially the old lightweight **FK-free AutoMigrate schemas were
  dropped** in favour of seeding FK parents against the **real goose-migrated schema** — which surfaced
  two latent prod bugs the AutoMigrate harness had masked: (1) `rental.renter_activations` was missing
  `updated_by` (written by `renter_activation_repository.go`); (2) the `rental.activation_status` enum
  lacked `delivered/attempted/completed/cancelled` (so every activation transition past `pending`/
  `expired`/`failed` would fail against the real enum). **Both fixed via migration.** Verified: unit
  lane + all converted integration packages green.
- ✅ **Shared engine / pool-collapse capstone — DONE (baseline 1→0).** `postgres.go` is gorm-free:
  `NewPostgresConnection`/`NewPostgresConnectionForMigrations`/`SetupSchemas` now return/take `*sql.DB`
  (dropped `gorm.io/gorm`/`driver/postgres`/`logger`); the dead `NewAppPostgresConnection` +
  `dynamicDSNConnector` were deleted. The prod migration runner (`cmd/api/main.go`) consumes the
  `*sql.DB` directly. Four **dead** root-`integration_tests` test files were removed (never in the CI
  package list; a pre-existing import cycle + removed-symbol refs — `SetupPropertyRoutes(db)` old
  signature, deleted `NewGormTenantRepository` — made them un-compilable; `tenant_user_provisioning_*`
  + `cross_module_workflow` also needed a live `:8080` server CI never stands up). The 2 live legacy
  consumers (`financial`/`reporting` integration_tests) keep a local `gorm.Open` over the `*sql.DB`
  (behaviour-neutral; their test binaries already carry gorm via sibling seeders). Infra ratchet now 0.
- ✅ **Drop `gorm.io/gorm` from `go.mod` — DONE (PR #1155).** The remaining `_test.go` seeding harnesses
  converted off `*gorm.DB`, domain-layer `gorm.io/datatypes` → `encoding/json.RawMessage` (~33 files),
  vestigial `gorm:""` struct tags stripped, and the gorm-tag schema-consistency boot check
  (`cmd/api/bootstrap/schema_check.go`) retired. `go mod tidy` removed `gorm.io/gorm`,
  `gorm.io/datatypes`, and `gorm.io/driver/{postgres,sqlite,mysql}` from `go.mod`/`go.sum`. The ratchet +
  baseline files are deleted; the app-layer guard `persistence_abstraction_test.go` now asserts the empty
  set (any new `gorm.io/gorm` import fails CI). **This is the "GORM gone" milestone — the exit is
  complete. `cmd/api` builds gorm-free.**
- `internal/infrastructure/repositories/bulk_import_job_adapter.go` + the grpc
  renter converters **don't compile on main** (pre-existing) — fix separately.

## 5. Deferred product features (⏸️ by decision)
- ⏸️ #5 first-invoice document template (CIV alignment) — design-first, not started.
- ⏸️ Post-clearance reversal of a *cleared* invoice-mode payment (needs invoice
  status-machine change + reversing allocation + ledger reversal).
- ⏸️ Home & Leasing Phase 6 (unified New Lease + prospect engagement dimension).
- 🟡 Recurring fees UI — lease-embedded fees + settings catalog editor exist; **no
  recurring-*schedule* management view** (`financial.recurring_expense_schedules`
  remains DB/API-only).
- ⏸️ UTC schema conversions — new tables use `TIMESTAMPTZ`; ~15 existing migrations
  still define plain `TIMESTAMP`, not retro-converted (pending prod-TZ checklist).
- ⏸️ Party master (portal per-party isolation shipped instead).
- ⏸️ Temporal pilot push — gated on prod infra.

## 6. Integration-test speed (Goose baseline)
450 migrations replayed **once per test package**. Strategy:
- ✅ **Move 1 (DONE): one shared template per suite run.** `make test-integration`
  (+ `-docker`) now runs `cmd/ittemplate` once to start ONE postgres container and
  build the migrated template, exports `MAAGI_IT_SHARED_HOST/PORT`, and runs every
  package against it. `testbed.NewTestbed` gained a **shared mode** (connects + clones,
  no container start, no migration) keyed on that env; absent it (direct `go test
  ./pkg`) it falls back to the original per-package owned container. Clone names are
  pid + process-global-counter scoped so the shared container never collides. Net: the
  ~450-migration replay + container start drops from once-per-package (~N) to **once
  per run**. Same migrations + same `CREATE DATABASE … TEMPLATE` clone → no schema risk.
- Move 2: `schema_baseline.sql` (roles + schema + seeded `goose_db_version`) loaded
  then goose-apply post-cutoff delta; CI drift-diff guard (build both ways).
- Move 3 (later): true in-repo squash for prod.

## 7. Re-org master plan status (`docs/proposals/architecture/re-org/`)
The modular-monolith reorg is the authoritative structural tracker
(`IMPLEMENTATION-PROGRESS.md`). Current workstream status (verified 2026-10-02):
- ✅ **WS A** housekeeping · **WS B** coupling ratchet · **WS C-guard** size ratchet
  · **WS C-split** god-files (size baseline **41→4**) · **WS 0** Alt-B ledger cleanup
  · **WS E** files promotion (#1045).
- 🟡 **WS F** hub read-ports / coupling burn-down — ~**104** files remain (frozen by
  the ratchet, not growing); burned down opportunistically.
- 🔴 **WS A-gRPC** retire loopback gRPC — `grpc_server_enabled` still `true`.
- 🔴 **WS D** HTTP structure (double-tree dedup, planes, webhook, rate-limit) — not started.
- 🔴 **WS G** per-module `Deps`/`Module` wiring — not started (depends on F per-module).
- 🔴 **WS H** `identity` grouping + `/me` chokepoint — not started. (Casbin enforce is
  already ON — §3; portal per-party isolation shipped separately.)
- ⏸️ **WS I** ConnectRPC at the edge — deferred/conditional.
- ⚠️ The structural workstreams (D/F/G/H/I) have been **largely paused** since
  2026-09-28 while product (home & leasing, invoice-first, mobile money, clearance)
  + GORM-exit work took priority (~136 commits). The GORM-exit + SuperDB capstone
  (§4) is the current structural focus.

## 8. Recommended pre-prod sequence
1. Land + soak flag-gated features (invoice-first stays OFF in prod).
2. Fix §2 (owners default, migration_role grant; close import feeder before pgx import).
3. Goose baseline (Move 1 → Move 2) to speed everything.
4. Finish or freeze SuperDB/outbox (§4 capstone) as a dedicated, soaked PR.
5. Feature freeze ~1–2 weeks pre-launch (bug-fixes only).
6. Go-live with new features dormant; flip per-tenant post-launch; resume GORM-exit tail.
