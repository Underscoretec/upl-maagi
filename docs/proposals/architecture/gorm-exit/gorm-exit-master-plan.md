# GORM Exit — Master Plan (Path to Zero)

> Master roadmap for removing `gorm.io/gorm` from the infrastructure layer. Companion to the
> existing family in this folder: `gorm-to-sqlc-migration.md`, `sqlc-financial-pilot-progress.md`,
> `gorm-to-sqlc-drift-backlog.md`, `sqlc-pgx-outbox-writer-scoping.md`, and the ledger-flip design.

## Revision History

| Date | Change |
|------|--------|
| 2026-10-06 | **✅ GORM EXIT COMPLETE — baseline 0; `gorm.io/*` dropped from `go.mod`/`go.sum` (PR #1155).** The prod shared-RLS-core pool-collapse (`database/{postgres,tenant_context,transaction_context}.go` + `middleware/tenant_context.go` → pgx on `app.PilotPgxPool`) landed just prior on main — `main` now has **0** real non-test `gorm.io/gorm` importers. This PR finishes the tail: ~33 `datatypes.JSON` → `encoding/json.RawMessage`, stripped all vestigial `gorm:""` struct tags, retired the gorm-tag schema-consistency boot check (`cmd/api/bootstrap/schema_check.go` + its `main.go` block), converted the last `_test.go` seeding harnesses, and `go mod tidy` removed `gorm.io/gorm`, `gorm.io/datatypes`, `gorm.io/driver/{postgres,sqlite,mysql}`. The ratchet + baseline files (`gorm_infra_exit_test.go`, `gorm_infra_baseline.txt`, `automigrate_tag_lock_test.go`) are deleted; the app-layer guard `persistence_abstraction_test.go` now asserts the **empty set**, so any new `gorm.io/gorm` import fails the build. **`cmd/api` builds gorm-free. The exit is done.** |
| 2026-10-05 | **encrypt-documents CLI → pgx → baseline 7.** The standalone document-encryption migration CLI (`cmd/encrypt-documents`) converted off its own GORM connection to a `pgxpool` (gorm.Open→pgxpool.New; verify/analyze/migrate/update queries → pgx). Independent of the `app.DB` engine. **Remaining (7): shared RLS core 4 (postgres/tenant_context/transaction_context/middleware) + test harnesses 2 + application.go — the app.DB pool-collapse capstone (reporting-aggregator tier + owner-statement-flow coupled conversion + ~52 test-harness files + go.mod).** |
| 2026-10-05 | **PROD-CODE BATCH (temporal + schema_check + import orphan-finder) → baseline 8.** Converted the production app/cmd GORM usage that is decoupled from the `app.DB` request-tx engine. `temporal.go`: `tenantFlagProvider`/lifecycle-handler/reconciler off `RunInBackgroundRLSContext`/`RunInSystemContext(app.DB,…)` → `RunInTenantTx`/`RunInSystemTx` on `app.PilotPgxPool` (reconciler reuses the SECDEF `tenant.list_tenants_for_workflow_reconciler()`). `schema_check.go`: startup model↔DB linter reads live columns via pgx `information_schema` (tag reflection unchanged); `main.go` opens a short-lived pgx pool over the migration DSN + logs via the structured `domain.Logger`. `import.go` owner-disbursement orphan-finder: raw GORM JOIN on `app.DB` → `TransactionRepository.FindOrphanedImportPayouts` (new `ListOrphanedImportPayouts` sqlc query; rows map via the existing `transactionRowToDomain`). Dropped 2 baseline files (temporal, schema_check) + 2 `app.DB` consumers (temporal, import). **Capstone-coupled, deferred:** the middleware GORM request-tx branch (still consumed by 2 `RLSConnFromContext` readers — `reporting/aggregators/runner.go`, `owner_statement_service.go`) + the standalone 485-line `encrypt-documents` CLI. **Remaining (8): shared RLS core 4 (postgres/tenant_context/transaction_context/middleware), test harnesses 2, cmd 2 (application, encrypt-documents).** |
| 2026-10-05 | **CMD-WIRING SLICE 2 (first_invoice_wiring) → baseline 10.** Removed the last GORM user in `first_invoice_wiring.go` — the `gormTransactor` (sole consumer: the invoice-settlement service). `financial_startup.go` now wires `NewInvoicePaymentService` with the pgx transactor (as the sibling `PaymentCorrelationService` already was). Reworked `pgxTransactor` to **enlist-or-open** via `database.InTenantTx`: enlists in an ambient pgx tx (background import via `BackgroundRLSRunner` → payment + correlation commit atomically with the import row, matching the old enlist-in-request-tx behaviour) and opens a fresh tenant tx otherwise (HTTP settlement; tenant/role from the ctx the tenant middleware seeds). Also fixes a latent HTTP-path non-atomicity (old gormTransactor wrapped a GORM tx around pgx payment+correlation writes that each opened their own tx). Verified: make test-unit, ratchet (10), money-path integration (invoice settlement cash/cheque-stage-clear/reverse, correlation sqlc_pilot, financial + import repos). **Remaining: shared RLS core 4, cmd 4 (application/temporal/schema_check/encrypt-documents), test harnesses 2.** |
| 2026-10-04 | **CMD-WIRING SLICE 1 + PROPERTY HARNESS → baseline 11.** `recurring_invoice_wiring.go` adapters (`sysRunner`/`tenantListerAdapter`/`rlsRunner`) converted off `app.DB` to pgx on `app.PilotPgxPool` via `database.RunInSystemTx`/`RunInTenantTx` (baseline 13→12), with a new integration test in `cmd/api/bootstrap/modules` (`TestTenantListerAdapter` reads the SECDEF tenant lister and excludes terminal-status tenants; `TestSysRunner`/`TestRlsRunner`). Property HTTP integration harness rewritten off the removed GORM `TestDBContainer` onto the shared pgx testbed and renamed to a `_test.go` file → off the ratchet (baseline 12→11); the drifted suite was rewritten against current request/response types + production-style service wiring, and `internal/modules/property/presentation/handlers` is back in `INTEGRATION_TEST_PACKAGES`. Also fixed two dormant pre-existing breaks surfaced by the lane (momo `mockCheckoutHTML` 5→6 args; `property_file_handler_test.go` nil currency resolver) and skipped two stale Bug #268 characterization tests. `auth/integration_tests` compiles again but its Discovery/Registration suites fail on pre-existing drift → stays excluded. **Remaining: shared RLS core 4, cmd 5 (first_invoice_wiring/temporal/application/schema_check/encrypt-documents), test harnesses 2.** |
| 2026-10-04 | **MESSAGING INFRA NOW GORM-FREE → baseline 13** (financial, reporting, property also cleared since the TAX+MESSAGING pass → 15 before this run). **Outbox COMPLETE (#1135/#1136/#1137):** #1135 introduced the narrow `outbox.Writer` port (`SaveEventCtx`) + `outboxtest.Fake` and moved the financial service fields + unit tests off sqlite onto them; #1136 did the same for owner/user; #1137 collapsed `outbox/store.go` to **pgx-only** — dropped the `*gorm.DB` field, `NewOutboxStore`/`NewOutboxStoreWithTracer`/`SaveEvent(tx *gorm.DB)` + all GORM fallbacks + the gorm import (baseline 15→14); production uses `NewOutboxStorePgx(app.SuperPgxPool)`, ~56 integration callers → `NewOutboxStorePgx(pool)`, no-pool unit tests → `outboxtest.NewFake()`. **Inbox COMPLETE (#1138, open/under review):** `inbox/store.go` is pgx-only over a `*pgxpool.Pool`, every op via `database.RunInSystemTx` (SET LOCAL ROLE execution role, no tenant GUC — the pgx twin of `RunInSystemContext(app.DB, …)`); constructor `NewInboxStorePgx(pool)`, removed `NewInboxStore`/`NewInboxStoreWithTracer`/tracer field/gorm import (baseline 14→13); new `inbox.Store` interface + `inboxtest.Fake`, ~40 handler files swept `*inbox.InboxStore`→`inbox.Store` (concrete store still satisfies it, wiring unchanged); production wires `app.InboxStore = inbox.NewInboxStorePgx(app.PilotPgxPool)`. **Remaining at baseline 13 (final stretch):** the RLS core in `database/tenant_context.go` (`RunInBackgroundRLSContext`, `RunInSystemContext`, `GetDB`), the `cmd` wiring, and the `postgres.go` `app.DB` factory (the last pool-collapse, once nothing else holds a `*gorm.DB`). |
| 2026-10-04 | **TAX + MESSAGING modules cleared → baseline 33** (owner, import, audit also cleared since the 09-23 distribution; 87→33). **Tax COMPLETE** (#1107–#1118): all leaf repos (payment/declaration/installment/notice) + the 759-line `consolidated_tax_repository` + store tx/outbox + 2 event handlers + 3 readers → sqlc/pgx; `tax_legal_proceeding` domain **reshaped to the table** then → sqlc; `tax_entities.go`/`gorm_hooks.go` deleted; the store's 3 raw cross-schema reads → pgx (incl. `tax.get_tax_account_by_id` SECDEF). Fixed 3 latent prod bugs (AutoMigrate-gap reconciliations: tax_declarations, tax_installments jsonb cols, tax_notices table) + per-slice date→timestamptz. **Messaging COMPLETE** (#1119 conversation/message/template → sqlc; #1121 announcement → sqlc/pgx with 2 cross-tenant SECDEF reads for the scheduler). New SECDEFs this run: `tax.list_pending_installments_due_within`, `tax.list_installments_for_reminders`, `tax.list_property_tax_accounts_by_ids`, `tax.get_tax_account_by_id`, `messaging.list_scheduled_announcements_due`, `messaging.list_expired_published_announcements` (inventory → 30). **Remaining: financial 14, shared-core 9, cmd 6, reporting 3, property 1.** (Orthogonal but shipped alongside: the scheduling-on-River consolidation — all live schedulers now on River, in-process robfig/cron engine deleted; see `universal-scheduler-river-consolidation.md`.) |
| 2026-10-02 | **Per-module GORM→sqlc plans written for ALL remaining modules** (65 non-test `gorm.io/gorm` files). New docs: [`tax-`](./tax-gorm-to-sqlc-migration.md) (18), [`financial-`](./financial-gorm-to-sqlc-migration.md) (15), [`import-`](./import-gorm-to-sqlc-migration.md) (3), [`messaging-`](./messaging-gorm-to-sqlc-migration.md) (3), [`reporting-`](./reporting-gorm-to-sqlc-migration.md) (3), [`shared-core-gorm-exit.md`](./shared-core-gorm-exit.md) (shared/infra 9 + cmd wiring 6 + dead code + numbering/documents/property/encrypt-documents). **Burn order:** (1) delete 4–5 DEAD files (`shared/query/gormq`, `infrastructure/.../bulk_import_job_adapter`, `shared/.../events/event_aware_unit_of_work` + `postgres_outbox_repository` + unused `CreateUnitOfWork`) — zero-risk ratchet wins; (2) quick wins (numbering pgx sibling, documents `gormUserNameLookup`); (3) import + tax (unblock outbox GORM removal); (4) financial dual-path repos + projector + handler tier (needs a pgx background-RLS twin); (5) inbox/outbox infra; (6) RLS core + `app.DB` factory LAST. `app.PilotPgxPool` is now always-on (Fatal-on-failure; pilot flag retired) → the RLS-subject pool for `RunInTenantTx`. |
| 2026-10-02 | **`gorm.io/datatypes` burn-down — owner module DONE (first slice).** Converted all 7 owner non-test files (`domain/{financial,owner_message,owner_activity,legal_document}.go` + `infrastructure/repositories/{owner_financial_repository,owner_portal_repository,owner_payment_schedule_pgx}.go`): `datatypes.JSON` → `domain.JSONRaw` (the shared driver-safe drop-in — identical Value/Scan/Marshal, no GORM dep). Owner's sqlc rows already return `json.RawMessage`, so the mappings simplified. Owner **production** code is now 100% gorm-family-free (0 `gorm.io/gorm` + 0 `gorm.io/datatypes`); remaining `gorm.io/gorm` in owner is test-harness-only (the blocked outbox test callers). Only symbol in use codebase-wide is `datatypes.JSON` (uniform conversion). ~35→~28 non-test files remain. |
| 2026-10-02 | **Outbox GORM path removal is BLOCKED (not just the ~90 test callers).** Production still calls the GORM-tx `SaveEvent(ctx, tx *gorm.DB, …)` in `tax/consolidated_tax_store.go` (4×) + `import/import_job_repository.go` (1×) — both modules still GORM. So the `messaging/outbox` `gorm.io/gorm` import stays until tax + import migrate to pgx; migrating the 65 integration-test caller files alone yields ZERO ratchet movement (and costs expensive integration-CI). Defer the test-caller churn until tax+import are pgx. |
| 2026-10-02 | **Directive: burn down `gorm.io/datatypes` too** — treat it like `gorm.io/gorm` (opportunistic, when a PR already touches a file). ~35 non-test files import it (notably `datatypes.JSON` on domain jsonb fields: scheduling, reporting, rental rent_payment, …). Replace with `encoding/json.RawMessage` / `sharedDomain.JSONRaw`/`JSONMap` (driver.Valuer/sql.Scanner round-trip; works with pgx + sqlc). Shrink as normal work touches files; add a ratchet entry once the count is driven down. |
| 2026-10-02 | **Audit → sqlc Phase 3 DONE — module 100% pgx/sqlc, `database/sql` gone.** `RecordEvents` (batch) → pgx tx + sqlc loop; `CreatePartition` (DDL) → `pool.Exec`; deleted dead `validateTenantAccess`; dropped the transitional `db *sql.DB` (constructor now `(pool, logger)`). Removed **`app.SuperSQLDB` + the `stdlib.OpenDBFromPool` shim** (main.go + bootstrap) — audit was its only consumer; `register_routes.go` passes `SuperPgxPool` only. Integration test adds batch + CreatePartition round-trip. §3 (audit → sqlc) is closed. See [`audit-sqlc-migration.md`](./audit-sqlc-migration.md). |
| 2026-10-02 | **Audit → sqlc Phase 2 DONE** — `RecordEvent` → sqlc `RecordAuditEvent :exec` on a **pinned connection** (`pool.Acquire` → set_tenant_context → insert → clear), closing the latent session-GUC-on-a-pooled-handle gap. `QueryEvents`/`GetAuditTrail`/`GetAuditStats` → raw pgx on the pool; **`lib/pq` dropped** (pgx `= ANY($n::uuid[])` natively). Fixed two pre-existing `GetAuditTrail` bugs: invalid `->>…->>` chain and snake_case jsonb keys vs protojson camelCase (it could never match a row). `db *sql.DB` now only backs RecordEvents + CreatePartition + dead validateTenantAccess (Phase 3). Integration test extended to a full record→read round-trip. See [`audit-sqlc-migration.md`](./audit-sqlc-migration.md). |
| 2026-10-02 | **Audit → sqlc Phase 1 DONE** — sqlc block `auditdb` (pgx/v5); converted the context-free methods to the SuperPgxPool: `GetEventByID` + `DeleteOldEvents` → sqlc, `HealthCheck` → `pool.Ping`. Repo holds `pool`+`q` (sqlc path) + transitional `db *sql.DB` (Phase-2 methods). Integration test added + registered in INTEGRATION_TEST_PACKAGES. Phase 2 = `RecordEvent` (conn-pinned set-context+insert+clear) + dynamic reads; Phase 3 = batch/DDL + drop the `db` handle & stdlib shim. See [`audit-sqlc-migration.md`](./audit-sqlc-migration.md). |
| 2026-10-02 | **Audit module → sqlc SCOPED** — plan in [`audit-sqlc-migration.md`](./audit-sqlc-migration.md). The lone `database/sql` repo (682 ln, never GORM; pgx-driven since #412). Phased: static queries → sqlc, dynamic (QueryEvents/GetAuditTrail) + DDL (CreatePartition) + batch → raw pgx; repo → `*pgxpool.Pool` (drops the `stdlib.OpenDBFromPool` shim); integration test required. Security-sensitive, not a prod blocker → implement phased, not one-shot. |
| 2026-10-02 | **SuperDB retired (#412) — the GORM superuser handle is gone.** `app.SuperDB *gorm.DB` removed. Two consumers moved: (1) **OutboxStore** gained a **pgx backend** (`NewOutboxStorePgx(SuperPgxPool)`, `store_pgx.go`) — the ~22 publisher/DLQ/cleanup methods now delegate to pgx when `pool != nil`; the GORM path stays for the ~90 `NewOutboxStore(*gorm.DB)` **test** callers (no ripple) + `SaveEvent(tx *gorm.DB)` (caller's app.DB tx, unchanged). Production publisher no longer needs SuperDB. (2) **Audit** writer now takes a superuser `*sql.DB` fed from the **same SuperPgxPool** via `stdlib.OpenDBFromPool` (pgx driver, one pool, no lib/pq) — the audit repo was already `database/sql` (never GORM). New pgx-backend integration tests (`pgx_backend_integration_test.go`) validate the publisher + DLQ path; the existing GORM-path tests still pass. **Follow-ups:** migrate the ~90 test callers + `SaveEvent(tx)` callers to pgx, then drop the GORM path + import from the outbox (closes `messaging/outbox` in the ratchet); and **audit module `database/sql` → sqlc** (tracked in the drift backlog). |
| 2026-09-26 | **OWNER COMPLETE — 3→0** (final sweep, same PR as the event-handlers): `owner_handler.go` de-GORM'd — `gorm.ErrRecordNotFound`→`pgx.ErrNoRows`, `db *gorm.DB`/`SetDB`→`pilotPool *pgxpool.Pool`/`SetPilotPool`, and the document-listing UNION query (files + generated docs) rewritten GORM `db.Raw(...).Scan` → pgx `RunInTenantTx` with `$N` placeholders and `::uuid` casts (tenant-scoped so RLS sees the tenant). `domain/financial.go` Cat-D: `DeletedAt gorm.DeletedAt`→`*time.Time`, dropped the `gorm.io/gorm` import (`gorm.io/datatypes` stays — doesn't count; `OwnerStatement` is not AutoMigrated anywhere). `infrastructure/encryption/data_migration.go` + its CLI `cmd/encrypt-data/main.go`: the cross-tenant encryption batch tool moved GORM→raw `*pgxpool.Pool` (Count/fetch/Update via pgx; dynamic SET-clause builder for the conditional encrypted columns; no RLS/tenant scoping — matches its elevated-creds ops posture). `internal/modules/owner/` is now fully GORM-free. Baseline −4 (3 owner internal + cmd/encrypt-data). |
| 2026-09-26 | **OWNER event-handlers → pgx** (owner 8→3): the 5 `infrastructure/events/*` files de-GORM'd. `financial_event_handler` + `payment_event_handler` dropped their `db *gorm.DB` field entirely — every `h.db.Transaction(func(tx){ outboxStore.SaveEvent(ctx, tx, e) })` became `outboxStore.SaveEventCtx(ctx, e)`, which prefers the ambient pgx tx (`SaveEventOnTx`) when one is present → inbox-mark and outbox-write now commit in **one** tx (the old GORM path used a separate tx — not atomic). `rental_event_handler` + `invitation_event_handler` took a `*pgxpool.Pool` and wrap their now-pgx repo/service calls in `RunInTenantTx(ctx, pool, tenantID, database.RoleAppUser, …)`; introduced `database.RoleAppUser` const (the `app.current_user_role` GUC value for background units — NOT the SET-LOCAL-ROLE Postgres role). `event_subscribers` + `cmd/api` bootstrap rewired pool-only. Fixed hand-rolled `messaging.event_outbox` DDL drift in `handlers_idempotency_test.go` (added `status` + `dead_lettered_at`/`discard_reason`/`discarded_by`/`discarded_at`). Left in owner: `owner_handler.go`, `domain/financial.go` (Cat-D tag), encryption CLI. |
| 2026-09-23 | **PIVOT + ratchet hardened.** Focus pivoted to mobile money (§0.5); GORM exit is now a background burn-down with a progressive-pickup guide. Extended the ratchet (`gorm_infra_exit_test.go`) to walk `cmd/` in addition to `internal/`, and baselined the 8 pre-existing `cmd/` GORM files (bootstrap wiring + 2 encrypt CLIs). Count 79→87 is wider coverage, not new GORM. Now **no new GORM can be introduced anywhere** (internal + cmd) — CI fails on any new importer. Messaging: message + template repos merged (#951/#952), 3 left. |
| 2026-09-22 | **REPORTING dormant report-builder/dashboard layer DELETED** (#948, re-landed as #949 — #948 accidentally merged into its stacked base branch, not main): the report/dashboard/report_template repos + report_service/dashboard_service + handlers + /reports & /dashboards routes were backed by tables that **never existed** (no Goose migration for reporting.reports/dashboards/report_templates/dashboard_widgets/data_sources) — every endpoint 500'd in prod. Deleted (same class as payment_workflow). Kept analytics/KPI/agency-rollup (live, over report_executions/*_analytics). reporting 6→3 (only the agency-rollup RLS cluster + routes remain). Note: reporting big-bang forks failed 3× (API/stall) — done inline in increments. |
| 2026-09-22 | **REPORTING dead repos deleted** (#947): DashboardWidget/DataSource/ReportExecution repositories had zero non-test callers (dead; live paths are the pgx stores) → deleted, not migrated. reporting 9→6. |
| 2026-09-21 | **AutoMigrate tag guardrail** (#945): new unit-lane test `TestAutoMigratedDomainStructsKeepGormTags` — derives from real `.AutoMigrate(...)`/`.MigrateTestDatabase(...)` call sites the set of domain structs still AutoMigrate-locked and fails if any has lost its `gorm:"..."` tags. Closes the #942 failure class (ratchet tracks the IMPORT, not tags; tag removal breaks AutoMigrate harnesses only at integration-runtime, which pre-push doesn't run). Rule: for Cat-D, drop the import/hook, KEEP tags until the harness moves to Goose. |
| 2026-09-21 | **ENGAGEMENT COMPLETE — 1→0** (#944): `engagement_repository.go` 8 reads → hand-pgx via `InTenantTx` (writes were already pgx). Caught + fixed a NULL-scan bug via live dev-DB smoke — pgx can't scan SQL NULL into non-pointer `notes string`/`metadata JSONMap` (34 rows have NULL notes); COALESCE'd both. Flagged: engagement has no integration-test package. |
| 2026-09-21 | **USER COMPLETE — 1→0** (#942): `domain/role.go` de-GORM'd — dropped the `gorm.io/gorm` import + `AfterFind` hook (→ `DeriveResourceAction()`), KEPT the struct tags (still AutoMigrated by 5 auth/user harnesses). First attempt stripped the tags and broke those AutoMigrate harnesses (CI-only, integration lane) → fixed + re-verified by running the auth+user integration suites. Motivated the #945 guardrail. |
| 2026-09-21 | **DOCUMENTS COMPLETE — 3→0** (#943): 2 adapters + 2 prospect handlers de-GORM'd. Root cause: doc persistence is already self-contained pgx (`GenerateDocument` opens its own `WithinTenantTx`), so the GORM `setupRLSContext` boundary was legacy scaffolding → replaced with tenant-ctx seeding + a pgx auxiliary read. |
| 2026-09-21 | **financial payment_workflow seam REMOVED** (#941): deleted the dead GORM `payment_workflow_repository.go` + factory hooks + `domain.PaymentWorkflowRepository` interface + Mock + the unused `PaymentService.workflowRepo` seam (dormant feature — mocked in prod, table never existed). Per the mobile-money decision (extend `Payment`, not revive `PaymentWorkflow`). financial 16→15. |
| 2026-09-21 | **Mobile-money proposal** (#939 + #940): `docs/proposals/architecture/mobile-money/mobile-money-integration-wave-orange.md` — go-forward design for Wave/Orange/MTN (BYO per-tenant credentials, unified provider abstraction, mock-first, settle-then-post to the direct ledger). DECISION: extend the `Payment` aggregate, do not revive `PaymentWorkflow` (→ #941). |
| 2026-09-21 | **Plan refresh** (#938): reconciled this doc to baseline 93 after the auth/user/property/rental/etc. burn-down. |
| 2026-09-21 | **RENTAL COMPLETE — module at 0** (#937): retired rental's last two GORM touchpoints. `lease_service.generatePaymentSchedule` outbox write → driver-agnostic `SaveEventCtx` (behavior-preserving today — no ambient tx at that call site; atomic-ready once rental writes move onto a ctx-carrying pgx TxManager). `integration_config.go` → dropped its last `gorm.io/gorm` import: the one remaining GORM line built `PaymentWorkflowRepository(c.DB)`, a **dormant feature** (runtime wires a mock; `financial.payment_workflows` has no Goose migration / does not exist; tests never invoke it), so a local no-op stub replaced it and the config went pool-only. `internal/modules/rental/` is now fully GORM-free. |
| 2026-09-20 | **PROPERTY — 7→1** (#936): all 5 infra repos migrated GORM→pgx — `property_repository` uses **sqlc for the wide 66-col row scan** + hand-rolled pgx for dynamic/preload/aggregate; `property_viewing`, `unit`, `sales_listing`, `rental_listing` hand-rolled pgx on shared loaders (`listing_pgx_common.go`); new `propertydb` sqlc block. Fixed two pre-existing SQL bugs (`GetPropertyCodeStats` unqualified table, `FindNearby` wrong column names). Only `presentation/handlers/http_integration_test_setup.go` remains (pre-existing-broken, CI-excluded — separate harness-repair follow-up). |
| 2026-09-20 | **RENTAL body — 27→1** (#934 docs, #935): full module conversion in one batch — lease + rent_payment + tx-writers + outbox cluster, renter profile, all leaves (prospect, vetting_workflow, statistics, renter_portal, lease_numbering(_confirmation), lease_amendment, lease_transfer, lease_party_event, rent_payment_event, renter_activation [reconciled + converted]), event publishers, HTTP handlers, and the `domain/lease.go`+`domain/renter.go` hooks/tags. Left only `integration_config.go` (cross-module constructor gate, closed 2026-09-21). |
| 2026-09-19 | **AUTH COMPLETE — 14→0** (#928/#930/#931/#932): Phase 1 migrated 9 auth-owned repos GORM→sqlc on a superuser pgx pool; Phase 2a removed the auth↔user repo duplication (auth consumes user's sqlc repos in RLS-bypass mode); Phase 2b converted tenant_login/tenant_switch readers; Phase 3 collapsed the mixed GORM/pgx transactional flows to single pgx boundaries (closes #407); login-time tenant-name lookup moved off SuperDB to pgx. |
| 2026-09-18 | **USER — 19→1** (#925/#926/#927): reconciled 3 missing tables; migrated leaf/identity repos (permission, activation_code, tenant_membership, team_invitation, onboarding, user_activity, user_communication, user_preferences, cross_tenant_access, background_rls_runner), `role_repository` (M2M), `user_repository`+`user_tx_writer`, `team_invitation_tx_writer`+`user_event_publisher`. Repaired cross-module test callers + timestamp precision after the flip. Only `domain/role.go` tags remain (Cat D — strip last). |
| 2026-09-18 | **MAINTENANCE COMPLETE — 8→0** (#922): all repos migrated (raw pgx then sqlc). |
| 2026-09-17 | **SALES COMPLETE — 4→0** (#923): all 4 repos → raw pgx then sqlc, GORM removed. |
| 2026-09-17 | **TENANT COMPLETE — 4→0** (#924): deleted dead publisher, dropped `gorm.DeletedAt` soft-delete, pgx settings provider; `domain/tenant.go` de-GORM'd. |
| 2026-09-17 | **NOTIFICATIONS / HEALTH / AUDIT COMPLETE — 0**: self-contained readers/appenders converted; dead health + audit readers deleted. |
| 2026-09-16 | **search conversion** (baseline 178→177): `postgres_search_repository.go` (1809 lines, 46 methods) rewritten GORM→raw pgx — dynamic filters (`sqlCond` WHERE builder in search_querybuilder.go, `?`→`$N` renumber), reads via `pgx.CollectRows`+`RowToStructByNameLax`, tenant-scoped through `database.RunInTenantTx` on `app.PilotPgxPool`; wired to the pilot pool (`search.go`). Fixed the two live bugs the safety net surfaced: retargeted `rental.renter_profiles`→`rental.renters` (+`l.renter_id`), and COALESCE'd nullable text columns (pgx won't coerce SQL NULL→Go string as GORM did; enum columns cast `::text` before COALESCE). Added `TestSearch_Renters` now that SearchRenters works. |
| 2026-09-15 | Initial master plan: 199-file inventory across 21 modules, five-category model, per-module state map, 8-wave prioritization. |
| 2026-09-15 | **Wave 0 delivered** (baseline 199→193): the financial sibling-ready repo tier migrated to pgx-only — payment_allocation, renter_credit, agency_account, owner_account, owner_advance, commission, transaction, ledger. Reclassified the remaining financial repos (payment, payment_workflow, renter_statement — no pgx writer yet) into a build-the-writer sub-wave; see §3. |
| 2026-09-15 | **Build-the-writer batch** (baseline 193→191): `payment` → pgx-only (new payment_pgx_writer.go + 7 sqlc queries; live writes Create/Update/Delete, dead bulk/cleanup methods to intent); `renter_statement` → pgx-only (dual-path collapse; write/numbering path was already pgx). `payment_workflow` deferred — it is wired to a Mock in production (`financial.go` uses `MockPaymentWorkflowRepository`; the real repo is unwired), so building sqlc scaffolding for it is low-value cleanup, batched later. |
| 2026-09-16 | **Wave 1 shared config repos** (baseline 184→182): `workflow_definition` (no RLS → `RunInSystemTx`) and `regulatory_profile` (SELECT `USING(true)` → global reads via `RunInSystemTx`; writes need `app.current_tenant()=system-tenant` → `RunInTenantTx(system-tenant)`) → sqlc+pgx via a new `sharedcfgdb` block. Filed the tenant_schedules FORCE-RLS cross-tenant cron finding as issue #914. |
| 2026-09-17 | **search safety net** (baseline unchanged 178): added a real testcontainer suite (internal/shared/integration_tests/search) exercising the LIVE GORM PostgreSQLSearchRepository (46 methods, previously mock-only) — the behavioral baseline that must stay green across the upcoming pgx conversion. Surfaced two pre-existing live bugs: SearchRenters queries the renamed-away rental.renter_profiles (errors today), and owner.owners.tax_management_preference DEFAULT violates its own CHECK. search conversion (raw pgx — dynamic filters don't fit sqlc) follows in increments. |
| 2026-09-16 | **Wave 1 tenant_schedule + scheduler** (baseline 180→178, resolves #914): tenant_schedule → sqlc+pgx (per-tenant CRUD on RunInTenantTx with soft-delete + optimistic-lock; the two cross-tenant cron reads go through new SECURITY DEFINER functions messaging.list_active_tenant_schedules() / list_due_tenant_schedules(before) so app_user/NOBYPASSRLS reads all tenants for the audited path). schedule_executor drops RunInSystemContext/gorm. Verified under a NOBYPASSRLS role (SetExecutionRole app_user) so RLS + the SECURITY DEFINER bypass are actually exercised (a superuser testcontainer would mask them). Scheduling cluster COMPLETE. |
| 2026-09-16 | **Wave 1 ocr** (baseline 182→180): `ocr` cache + job_store → sqlc+pgx (`ocrdb` block). Both tables FORCE-RLS → `RunInTenantTx` (tenant from param on writes, ctx on id-only ops). Fixed an async bug: `Service.process()` runs on `context.Background()` (no tenant) so under FORCE RLS the job writes would leave jobs stuck at "pending" — now seeds `ContextWithTenant(req.TenantID)` from the job. `scheduler` (schedule_executor) stays deferred — coupled to `tenant_schedule` (issue #914; resolution = SECURITY DEFINER cross-tenant fns). |
| 2026-09-16 | **Wave 1 scheduling (sqlc-per-module)** (baseline 186→184): stood up the `schedulingdb` sqlc block + shared `pgtype_helpers.go` + a testcontainer harness (`internal/shared/integration_tests/scheduling`); migrated `schedule_definition` and `schedule_execution` (both GLOBAL tables → `RunInSystemTx`). **`tenant_schedule` DEFERRED — dedicated test-first increment:** it has ENABLE+FORCE RLS, and its cross-tenant reads (`FindAllActive` startup, `FindActiveSchedulesDueForExecution` cron) run in system context with no tenant GUC → under FORCE RLS + NOBYPASSRLS `app_user` they return zero rows. This is a **pre-existing latent concern in the live code** (needs a product/infra decision: per-tenant loop or a BYPASSRLS system role) and a testcontainer runs as superuser so it MASKS the one path that matters — hence test-first + separate. |
| 2026-09-15 | **Wave 1 cleanup batch** (baseline 191→186): `health` repo layer DELETED (dead — unwired, no callers even in tests); `audit` sensitive-data-report reader DELETED (dead — service+handler defined but never constructed/routed); `errors.go` → typed `pgconn.PgError` (no gorm sentinel); `goose_startup.go` → takes `*sql.DB` directly. **Wave-1 finding:** several "leaf" targets are dead code (delete, don't migrate). Remaining Wave-1 (sized): `search` (1809-line live dynamic-search repo — its own increment; has integration tests), the shared schedule/workflow cluster (5 repos ~1928 lines, ~13 call sites across 5 bootstrap modules), `ocr` (2), `scheduler` (1). |

---


**Goal:** remove `gorm.io/gorm` from the infrastructure layer entirely. The app layer is already
driver-free (guardrail `internal/architecture/persistence_abstraction_test.go`, baseline zero).
Infra burn-down is tracked by `gorm_infra_exit_test.go` + `gorm_infra_baseline.txt` (ratchet: the
count may only shrink; a new importer OR a migrated-but-still-listed file both fail CI). **The ratchet
now walks BOTH `internal/` and `cmd/`** (2026-09-23) so no new GORM can slip into bootstrap wiring or
CLI tools either — see §0.5.

> **This plan is kept current after every merged PR** — each GORM-exit PR adds a Revision-History row and updates the baseline count + distribution. If they disagree with `gorm_infra_baseline.txt`, the baseline file is truth; reconcile here.

## 0.5 STATUS: pivoted — GORM exit is now a background burn-down (2026-09-23)

Engineering focus has **pivoted to the mobile-money feature** (see
`mobile-money-pivot-execution-plan.md`). The GORM exit's value is already banked (app layer 100%
driver-free; ~61% of infra done; the ratchet prevents any regression), so the remainder is an
**opportunistic background burn-down**, tackled progressively — ideally when a feature touches a
module, finish that module's exit as part of the work. It does **not** block feature development.

**✅ COMPLETE as of 2026-10-06 (PR #1155): baseline 0.** `gorm.io/gorm`, `gorm.io/datatypes`, and the
`gorm.io/driver/*` modules are gone from `go.mod`/`go.sum`; no file (prod or test) imports `gorm.io/gorm`.
Down from the original 202. **All 21 modules + the shared RLS core + cmd wiring + the `app.DB` factory
are off GORM.** The ratchet + baseline files are deleted; the app-layer guard
`persistence_abstraction_test.go` now asserts the empty set, so CI fails any new `gorm.io/gorm` import.
The remainder of this plan is retained as the historical record of the burn-down.

<details><summary>Historical status (pre-completion, 2026-10-04)</summary>

**Current baseline: 7 files** import `gorm.io/gorm` (as of 2026-10-04). Down from the original 202
(~94% of infra migrated). **19 modules cleared to 0** — rental, auth, tenant, sales, maintenance,
notifications, health, audit, search, user, documents, engagement, owner, import, messaging, tax,
**financial, reporting, property**. **Messaging infra (outbox + inbox stores) is now pgx-only too.**
Remaining GORM lives ONLY in the dead-last dominoes: the **shared RLS core** + **cmd/ wiring** + the
**`postgres.go` `app.DB` factory**.

</details>

## Baseline distribution — as of 2026-10-05 (baseline 8)

| Bucket | # | Notes |
|---|---|---|
| **shared core (RLS)** | 4 | dead-last dominoes — `database/{postgres,tenant_context,transaction_context}.go` (the RLS core: `RunInBackgroundRLSContext`/`RunInSystemContext`/`GetDB`/`RunInTransaction` + the `app.DB` factory) + `middleware/tenant_context.go` |
| **test harnesses** | 2 | `integration_tests/{base_integration_suite,testbed}.go` — back many integration tests via a `*gorm.DB`; convert last |
| **cmd/ bootstrap + tools** | 1 | `application.go` — dropped with the app.DB pool-collapse |
| financial / reporting / owner / tax / messaging / import / user / documents / engagement / rental / auth / tenant / sales / maintenance / notifications / health / audit / search | ✅ 0 | done — business code GORM-free |

> **Note:** property is fully GORM-free, business code **and** test harness. Its HTTP integration harness was rewritten onto the shared pgx testbed and is now a `_test.go` file (off the ratchet); the package is back in `INTEGRATION_TEST_PACKAGES`.

> **Messaging infra — DONE.** `messaging/outbox/store.go` (#1137) and `messaging/inbox/store.go`
> (#1138) are now **pgx-only**: the `*gorm.DB` field, legacy constructors, `SaveEvent(tx *gorm.DB)`
> and all GORM fallbacks are gone (gorm import dropped from both). Production runs
> `NewOutboxStorePgx(app.SuperPgxPool)` + `NewInboxStorePgx(app.PilotPgxPool)`; the narrow
> `outbox.Writer`/`inbox.Store` ports + `outboxtest.Fake`/`inboxtest.Fake` carry the unit tests. The
> `outbox/listener.go` GORM handle is already removed (off the ratchet).

### How to pick up a chunk progressively (order by risk, low→high) — ONLY the dead-last tail remains
All the module work (financial, reporting, property) and the messaging infra (outbox #1137, inbox
#1138, listener) are DONE. What's left is the shared RLS core + cmd wiring + the `app.DB` factory + the
test harnesses, in this order:
1. **cmd wiring leaves:** `recurring_invoice_wiring.go` ✅ done (sysRunner/tenantListerAdapter/rlsRunner → `RunInSystemTx`/`RunInTenantTx` on `app.PilotPgxPool`, integration-tested); `first_invoice_wiring.go` ✅ done (gormTransactor removed; invoice-settlement on pgx enlist-or-open transactor). Then `temporal.go`, `application.go`, `schema_check.go` tag-linter, `encrypt-documents` CLI.
2. **RLS core (`database/tenant_context.go` + `transaction_context.go`):** `RunInBackgroundRLSContext`/`RunInSystemContext`/`GetDB`/`RunInTransaction` GORM halves — remove once nothing calls them.
3. **`database/postgres.go` `app.DB` factory (LAST pool-collapse):** flip `app.DB` to pgx, drop the GORM factories; then the `integration_tests` harnesses + `middleware/tenant_context.go` GORM branch, then flip the guardrail to forbid `gorm.io/gorm` entirely and drop it from `go.mod` → **baseline 0**.

Use the proven per-flow recipe (§2). Do these **inline in small increments** — background forks proved unreliable in long sessions (salvage committed partial work if a fork is used; see the memory note).

**Shared core + harnesses (6 remaining):** `infrastructure/database` (3 — `postgres`, `tenant_context`, `transaction_context`), `presentation/middleware` (1); test harnesses `integration_tests` (2). The outbox + inbox stores and the outbox listener are now pgx-only (#1137/#1138 + the listener micro-win) and off the ratchet; the property HTTP harness was rewritten to pgx (`_test.go`, off the ratchet). (cmd = the other 2.)

**Audit module (`database/sql`, not GORM):** the 682-line `postgres_audit_repository.go` is the lone `database/sql` repo. Its connection is now pgx-driven (SuperPgxPool via `stdlib.OpenDBFromPool`, #412). A full `database/sql` → sqlc conversion is a tracked follow-up (not in the GORM ratchet).

---

## 0. The one finding that shapes everything: the pgx foundation is DONE

The hard part — the driver-agnostic transaction + RLS + outbox machinery — **already exists and
coexists with GORM today**:

- **Tx / RLS:** `PgxTxManager.WithinTenantTx`, `RunInTenantTx` (fail-closed on empty tenant),
  `RunInSystemTx`, `InTenantTx` (enlist-or-standalone), `PgxTxFromContext`, `PgxExecutorFromContext`
  (the pgx analogue of `GetDB`), `PgxUoW`/`RequestTx` (lazy per-request tx). Same GUC keys +
  `SET LOCAL ROLE` as the GORM path.
- **Atomic event publishing:** `outbox.SaveEventOnTx(ctx, pgx.Tx, event)` + the dispatcher
  `outbox.SaveEventCtx` (uses `PgxTxFromContext` → pgx writer, else GORM). ~28 call sites already
  on `SaveEventCtx`. So a repo can move to pgx and still write its outbox row in the same tx.
- **Per-request middleware already opens BOTH** a GORM RLS tx and a lazy pgx UoW and commits/rolls
  back both (`shared/presentation/middleware/tenant_context.go`).

**Consequence:** this is not a "build the abstraction" project — it's a **caller-conversion** project.
Every migration is: point a flow at the pgx UoW, swap its repos to the pgx/sqlc siblings, delete the
GORM code. The GORM core primitives become dead weight and get deleted last, once nothing calls them.

---

## 1. The five categories (a file's category fixes WHEN it can migrate)

| Cat | What | When it can go |
|-----|------|----------------|
| **A. Leaf repo** | writes NOT called inside another flow's GORM tx; own table | anytime |
| **B. Coupled repo** | writes run inside an enclosing GORM tx (import/projector/store+outbox) | only after that *flow* moves to the pgx UoW |
| **C. Event handler / projector** | `infrastructure/events/*.go` doing GORM work | after its repos are pgx AND it drops its own `db *gorm.DB` |
| **D. Domain tags / hooks** | `domain/*.go` with `gorm:"..."` tags or `Before*`/`AfterFind` hooks | LAST per entity — after every repo for that entity is GORM-free |
| **E. Shared core** | `internal/shared/**`, `goose_startup.go`, `gormq` | THE final dominoes — removable only when nothing else imports gorm |

**The regression rule (never repeat the renter_account/engagement scar):** flipping a write repo to
a separate pgx pool while its enclosing flow is still one GORM tx breaks atomicity — the pgx writer
opens its own connection and cannot see the GORM tx's uncommitted rows, and vice-versa. The concrete
failure was a pgx `renter_account` insert FK-referencing an `engagement` row still uncommitted in the
import's GORM tx → `23503`. **Writes migrate with their tx boundary, not before it.**

---

## 2. Proven per-flow recipe (validated on payment-correlation this session)

1. Swap the flow's transactor → `pgxTransactor{tm: NewPgxTxManager(pilotPool)}`
   (`RunInTransaction` → `WithinTenantTx(ctx, TenantFromContext(ctx), fn)`).
2. Make the flow's repos enlist: reads via sqlc/pgx sibling, writes via `*OnTx`, both dispatched by
   `database.InTenantTx(ctx, pool, tenantID, role, fn)`.
3. Route outbox writes through `SaveEventCtx` (or `SaveEventOnTx`) so events stay in the same tx.
4. Delete the GORM impl file / methods (separate-files convention makes this a file delete).
5. Seed tenant into ctx where a service has `tenantID` but sqlc derives it from ctx
   (`ctx = database.ContextWithTenant(ctx, tenantID.String())`) — the GORM path masked this gap.
6. Convert GORM-vs-pgx parity tests to pgx-only; delete `*_write_parity_test.go` GORM halves.
7. Remove migrated files from `gorm_infra_baseline.txt` (ratchet down).
8. `make pre-push` (compiles BOTH lanes — catches integration-tagged test callers) + run that flow's
   integration tests locally. Commit. **No push until asked.**

---

## 3. Module-by-module state

### FINANCIAL (16, was 24) — repo tier essentially done; remainder is event-handlers + tags + import-gated renter_account
**Remaining 16:** 7 event handlers (`engagement_closed`, `engagement_terminated`, `invoice_ledger_posting`, `payment_received`, `renter_statement_issuing`, `settlement`, `tenant_account_provisioning`) + `ledger_projector.go` (Cat C, Wave 4); `domain/invoice.go` + `domain/transaction.go` tags (Cat D, Wave 6); `renter_account_repository.go` (Cat B, Wave 5 — import-gated); `ledger_adjustment_repository.go` (leaf, convertible now); `payment_workflow_repository.go` (**dead — mocked in prod, table doesn't exist; delete rather than migrate**); `financial_scheduler.go` (→River #743); `repository_factory.go` + `test_helpers.go` (last-mile, drop `f.db` once all repos pgx).
- **Key finding (de-risked the account cluster):** the account repos passed to
  `LedgerProjector.WithAccountRepositories` are **identity-READ-only** there; balance *writes*
  already run through separate pgx tx-writers (`ownerAcctTx`/`renterAcctTx`/`agencyAcctTx`). So
  migrating an account repo is safe w.r.t. the projector — the gate is each repo's own write call
  sites. `LedgerService` is already fully on `WithinTenantTx` (imports no gorm); the account repos'
  GORM methods were dead in production (pilot pool is mandatory; writes go via the pgx ports).
- ✅ **DONE — pgx-only (Wave 0):** `payment_allocation`, `renter_credit` (payment-correlation flow),
  `owner_expense_reader` (#908), `agency_account`, `owner_account`, `owner_advance`, `commission`,
  `transaction`, `ledger`. Each: reads→sqlc siblings, writes→`InTenantTx`+`*OnTx`/`*Ctx`, GORM file
  rewritten, GORM-parity/`*_write_parity` tests removed, baseline ratcheted. `ledger` also added the
  `LedgerEntryExistsBySource` sqlc query (regenerated) for the idempotency guard.
- ✅ **DONE — build-the-writer batch:** `payment` (built payment_pgx_writer.go + 7 sqlc queries) and
  `renter_statement` (dual-path collapse; write/numbering path was already pgx). Both pgx-only,
  verified, baseline 193→191.
- ⏭ `payment_workflow` — **deferred (dead in prod):** `financial.go` wires a
  `MockPaymentWorkflowRepository`; the real GORM repo is unwired. Building sqlc scaffolding is
  low-value baseline cleanup — batch it whenever, or delete if the Mock wiring is made permanent.
- 🚫 `renter_account` — **Cat B, highest risk; held for Wave 5** (written in the import path; flip
  only once import moves to the pgx UoW).
- **Wave 4:** `ledger_projector.go` has its OWN `db *gorm.DB` + `enrichOwnerExpenseMetadata` GORM read
  → convert to sqlc; 7 event handlers; `financial_scheduler.go` (→River #743).
- **Wave 6 (Cat D):** `domain/invoice.go` + `domain/transaction.go` gorm tags. Plus `test_helpers.go`
  and the last-mile `repository_factory.go` (drop `f.db` once all financial repos are pgx).

### RENTAL — ✅ COMPLETE (27 → 0, #935 + #937)
Whole module off GORM: lease + rent_payment + tx-writers + outbox cluster, renter profile, all 11
leaves, event publishers, HTTP handlers, and `domain/lease.go`/`domain/renter.go` hooks+tags. The
last file (`integration_config.go`) went pool-only on 2026-09-21 — its only GORM line built the dead
`PaymentWorkflowRepository`, replaced by a local no-op stub. No `internal/modules/rental/` file
imports `gorm.io/gorm`. **Follow-up unlocked (financial-side, out of rental scope):** delete the now
fully-orphaned `payment_workflow_repository.go` + `CreatePaymentWorkflowRepository` + its
`CreateAllRepositories` slot to shrink the financial baseline too.

### OWNER — ✅ COMPLETE (21 → 0)
- **Repo tier** (statics + statement/expense/balance/payment-batch/portal reads&writes; #1008–#1011).
- **Event handlers** (financial/payment/rental/invitation + event_subscribers): financial/payment
  handlers were outbox-only GORM tx → driver-agnostic `SaveEventCtx` (which now enlists in the ambient
  pgx tx via `SaveEventOnTx` when present, giving true inbox+outbox atomicity); rental/invitation wrap
  their now-pgx repo/service calls in `RunInTenantTx(..., database.RoleAppUser, ...)` on the pilot pool;
  bootstrap + registry rewired pool-only.
- **Final sweep:** `presentation/handlers/owner_handler.go` (`gorm.ErrRecordNotFound`→`pgx.ErrNoRows`;
  `db`/`SetDB`→`pilotPool`/`SetPilotPool`; doc-listing union query → pgx `RunInTenantTx` with `$N`
  placeholders + `::uuid` casts); `domain/financial.go` (`gorm.DeletedAt`→`*time.Time`, dropped the gorm
  import — `datatypes` stays and doesn't count); `infrastructure/encryption/data_migration.go` + its CLI
  `cmd/encrypt-data/main.go` (cross-tenant ops tool → raw `*pgxpool.Pool`, no RLS/tenant scoping).
- `internal/modules/owner/` is now fully GORM-free (only test harnesses that AutoMigrate a local
  `testOutboxEvent` still import gorm — doesn't count toward the ratchet).

### AUTH — ✅ COMPLETE (14 → 0, #928/#930/#931/#932)
9 auth-owned repos → sqlc on a superuser pgx pool (Phase 1); auth↔user duplication removed by
consuming user's sqlc repos in RLS-bypass mode (Phase 2a); tenant_login/tenant_switch readers → pgx
(Phase 2b); mixed GORM/pgx transactional flows collapsed to single pgx boundaries (Phase 3, closes
#407); login-time tenant-name lookup moved off SuperDB. The `authorization_audit_repository`
infra→services cycle hazard was handled in the process.

### USER (1, was 19) — ✅ repos done; only `domain/role.go` left (Cat D)
All leaf/identity/coupled repos migrated (#925/#926/#927), including the shared **many2many**
`role_repository` and the `user_repository`+`user_tx_writer` provisioning cluster. Only
`domain/role.go` remains — the shared many2many + self-referential hierarchy + `gorm:"-"` computed
fields struct; strip its tags in Wave 6 once a grep confirms no GORM reader touches the Role entity
(auth is already off GORM, so this is close).

### TAX (18) — schema-drift blocked
- `property_tax_account` on sqlc (partial). **Blockers first:** `tax.tax_notices` and
  `financial.country_tax_configs` tables **don't exist** in schema; jsonb-vs-split Money drift on
  `TaxInstallment`/`TaxDeclaration`. Reconcile schema before write-side sqlc.
- **Delete, don't port (dead in prod, test-only):** `tax_account_repository.go`,
  `country_tax_config_repository.go`, `registry.go`. Notice repo: resolve schema (create table or drop feature) first.
- **Leaves:** the 3 readers (`tax_reminder_reader`, `tax_reports_reader`, `tax_statement_reader`).
- **Hard cluster:** `ConsolidatedTaxStore`+`ConsolidatedTaxRepository`+Declaration/Installment/Payment/
  LegalProceeding + `gorm_hooks.go` (Money split-column mapping) + tx-with-outbox — one unit.
- `engagement_closed_handler` writes tax inside a GORM RLS tx.

### SMALLER MODULES
- **tenant — ✅ COMPLETE (4 → 0, #924):** dead publisher deleted, `gorm.DeletedAt` dropped, pgx
  settings provider, `domain/tenant.go` de-GORM'd.
- **sales — ✅ COMPLETE (4 → 0, #923):** all 4 repos → raw pgx then sqlc.
- **maintenance — ✅ COMPLETE (8 → 0, #922):** all repos migrated (raw pgx → sqlc).
- **notifications / audit / health / search — ✅ COMPLETE (0):** self-contained readers/appenders
  converted; dead audit + health readers deleted.
- **property (0, was 7): ✅ COMPLETE** — repos done (#936); the HTTP integration harness
  (`presentation/handlers/http_integration_test_setup.go`) was rewritten onto the shared pgx testbed,
  renamed to a `_test.go` file (off the ratchet), and the package is back in `INTEGRATION_TEST_PACKAGES`.
- **engagement (1): pgx writer LIVE-wired** (`Create/Update`→`CreateCtx/UpdateCtx` when pool≠nil).
  Write hazard already handled; only `engagement_repository.go` reads remain — but **do not delete the
  dual-path Create**; it's the FK-visibility fix for import.
- **documents (3): near done** — repos already sqlc; only 2 adapters + 1 event handler (Cat C) remain. **Quick.**
- **messaging (5):** self-contained, no sqlc yet, medium, low risk.
- **reporting (9):** biggest remaining small module; some pgx groundwork (`kpi_reader`,
  `report_execution_store`); read-heavy, low risk, large.
- **import (3): riskiest, LAST** — the enclosing single job-level GORM tx is the crux of the whole
  exit and the source of the prior regression. Migrate only after financial (`renter_account`) +
  engagement write-paths are fully on the pgx UoW.

### SHARED CORE (23) — split into "anytime" vs "dead last"
- **Independent (own table / single wiring point — go anytime):**
  `postgres_{schedule_definition,schedule_execution,tenant_schedule,workflow_definition,regulatory_profile}_repository.go`,
  `ocr/cache.go`, `ocr/job_store.go`, `scheduler/schedule_executor.go` (swap `RunInSystemContext`→`RunInSystemTx`),
  `goose_startup.go` (only needs `*sql.DB` — trivial), `errors.go` (`IsUniqueViolation`→pgconn),
  `gormq/gormq.go` (dies as callers switch to `query.BuildWhere`).
- **Semi-coupled:** `numbering/repository.go` uses `GetDB` ambient tx → move with financial/rental numbering callers.
- **DEAD LAST (removal requires every module GORM-free):** `transaction_context.go`
  (`GetDB`/`RunInTransaction`, ~71 dependents), `tenant_context.go` GORM half (RLS callbacks,
  SavepointConnPool), `postgres.go` GORM factories, `middleware/tenant_context.go` GORM branch,
  `outbox/store.go` GORM `SaveEvent` + `inbox/store.go` + `event_aware_unit_of_work.go`/`event_system.go`.
- Test infra (`base_integration_suite.go`, `testbed.go`, `bulk_import_job_adapter.go`): migrate alongside the code they exercise.

---

## 4. Prioritization — recommended waves

> **Where we are (2026-09-21): baseline 93 / started 202 (54% done).** Waves 0–1 delivered, and Wave-2/3
> module bodies ran ahead of plan — rental, auth, tenant, sales, maintenance (coupled clusters and all)
> are fully done; user and property are down to a single Cat-D/dead-harness file each. **What's left,
> in rough execution order:** (a) finish the near-zero modules — user `domain/role.go`, property test
> harness, documents (3), engagement reads; (b) the self-contained bodies still pending — reporting (9),
> messaging (5), owner leaves; (c) owner core+statements clusters (21) and the financial event-handlers
> + `ledger_projector` (Wave 4); (d) tax schema reconciliation → tax cluster (18, Wave 4); (e) the
> import single-tx crux + financial `renter_account` (Wave 5); (f) domain tags (Wave 6); (g) shared core
> removal + drop `gorm.io/gorm` from `go.mod` (Wave 7). **Biggest remaining risks unchanged:** the import
> tx boundary and tax schema drift.

**Wave 0 — financial sibling-ready repo tier — ✅ DELIVERED (baseline 199→193).** The 8 repos whose
sqlc reader + pgx writer already existed, flipped to pgx-only and GORM removed: payment_allocation,
renter_credit, agency_account, owner_account, owner_advance, commission, transaction, ledger. All
verified locally (`make pre-push` + per-flow integration tests) and committed. *Excluded and carried
forward:* the build-the-writer financial repos (payment, payment_workflow, renter_statement), the
event handlers + projector GORM read (Wave 4), `renter_account` (Wave 5, import-gated), and the
financial domain tags (Wave 6).

**Wave 1 — cheap independent leaves — ✅ DELIVERED.** audit, search, health, the independent shared
repos + ocr + goose_startup + errors + scheduler all done (see revision history). Remaining leaf-class
stragglers folded into their module rows: documents (3), owner leaves, messaging (5), reporting (9).

**Wave 2 — self-contained module bodies — ✅ MOSTLY DELIVERED.** sales, maintenance, notifications,
property done; messaging (5) + reporting (9) still pending (greenfield sqlc, low risk).

**Wave 3 — coupled clusters — ✅ PARTIALLY DELIVERED.** rental lease+payment+outbox cluster done (#935);
user provisioning + the RoleRepos done (`domain/role.go` tags pending, Wave 6); tenant cluster done
(#924). **Still pending:** owner core + statements/financial (+ `domain/financial.go`, 91 tags).

**Wave 4 — schema-gated & event handlers.** tax schema reconciliation → tax hard cluster; delete the
3 dead tax files; convert remaining `infrastructure/events/*` handlers per module; `ledger_projector`
GORM read; `numbering`.

**Wave 5 — the last GORM writes: import + renter_account.** Move the import job to the pgx UoW, then
flip financial `renter_account` and finish engagement/import reads. This is the atomicity crux — do it
with the most local integration testing.

**Wave 6 — domain tags (Cat D).** Strip `gorm:` tags/hooks from invoice, transaction, lease, renter,
owner/financial, tenant, role, tax_entities once their repos are all pgx.

**Wave 7 — shared core removal (Cat E).** Delete `transaction_context.go` GORM half, `tenant_context.go`
GORM half + SavepointConnPool, `postgres.go` GORM factories, middleware GORM branch, GORM outbox/inbox/
UoW, `gormq`. Then drop `gorm.io/gorm` from `go.mod`. **Baseline hits 0.**

**Rationale for this order:** Waves 0–2 are ~70% of the file count at near-zero risk and prove the
recipe across every module shape (leaf, dormant-pgx, greenfield). Coupled/risky work (3–5) is deferred
until the pattern is boring and the pgx foundation is exercised everywhere. Domain tags and the shared
core are strictly last because they unblock only after their dependents are done. Cost = CI runs, so
each wave is one batched PR (many local commits, `make pre-push` each), not per-file PRs.

## 5. Risk register
- **Import single-tx boundary (Wave 5)** — the one place the renter_account/engagement scar lives. Gate everything on it.
- **Shared `RoleRepository` triple-interface** — migrate the two impls + role.go atomically or break auth.
- **Tax schema drift** — reconcile (or delete dead features) before touching tax writes.
- **outbox atomicity** — always route via `SaveEventCtx`; never split a write from its outbox row across drivers.
- **`domain/*.go` tag removal** — do only after grep confirms no GORM reader remains for that entity.
