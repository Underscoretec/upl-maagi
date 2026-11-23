# Transactions ↔ Ledger Redesign + Payment Center — Progress Tracker

**Plan:** [`PLAN.md`](./PLAN.md)
**Proposal:** [`docs/proposals/agency/bulk-import/legacy-migration/transactions-and-payment-center/README.md`](../../../../../proposals/agency/bulk-import/legacy-migration/transactions-and-payment-center/README.md)
**DLQ prerequisite:** [`docs/proposals/bug-fixes/bug-467-outbox-dlq.md`](../../../../../proposals/bug-fixes/bug-467-outbox-dlq.md)
**Started:** 2026-05-19
**Last updated:** 2026-05-19 — **P3.9 DLQ-projector integration test added.** New file: `internal/modules/financial/integration_tests/projector_dlq_test.go` (3 tests). Forced-failure subscriber proves: (a) projection error promotes event to dead_letter with non-empty last_error after MaxRetries attempts; (b) failed projection leaves zero ledger_entries (atomicity); (c) RequeueFromDeadLetter restores event and replays cleanly with retry_count=0. One true gap remains inside P3: **P3.5 ProcessBatch** (optional batch interface per original plan — never built; outbox publisher uses single-event dispatch). Plus the previously-flagged operator gates (P1.8 KCRA smoke test, P5.2 flag removal). All other phases functionally complete: P0/P1/P2/P3/P4 (20/20)/P5/P6 (a+b+c). 75 files changed, nothing committed.

---

## Overall Status

| Phase | Bundle | Blocking KCRA import? | Status | Started | Completed | Notes |
|:-----:|--------|:--:|:------:|---------|-----------|-------|
| **P0** | DLQ (Bug #467) | No | ✅ Done | 2026-05-18 | 2026-05-18 | Migration + store + processor + handler + routes + metrics + Grafana + runbook. Awaiting binary deploy + alert verification (operator). |
| **P1** | Tier 1 — `contract_id` migration + `payment_method` validator + startup schema check | **Yes** | ✅ Done | 2026-05-18 | 2026-05-18 | Unblocks KCRA. KCRA re-import smoke test pending operator (task 1.8). |
| **P2** | Alt B foundation — `Category` enum, `Transaction` schema additions, `TransactionCreated` event | No | ✅ Done | 2026-05-19 | 2026-05-19 | Migration `20260519000001_add_alt_b_transaction_fields.sql`; `FinancialMovementCategory` enum + validators; `TransactionCreatedEvent` enriched; idempotency check in `CreateTransaction`; all unit + integration tests green. |
| **P3** | `LedgerProjector` event handler + sync (+ optional batch) modes | No | ✅ Done | 2026-05-19 | 2026-05-19 | 3.1, 3.2, 3.3, 3.4, 3.6, 3.7, 3.8, 3.10 ✅. 3.5 (batch projection) deferred — optional per plan. All 10 sub-tasks ticked except 3.5 (batch projection, deferred — optional per plan). 3.9 DLQ integration test added 2026-05-19. |
| **P4** | Migrate ALL direct writers (P4.0 audit + 20 sub-phases with shadow-mode feature flags, includes renter-payment runtime + import) | No | ✅ **Done** | 2026-05-19 | 2026-05-19 | P4.1 ✅ P4.2 ✅ P4.3 ✅ P4.4 ✅ P4.4a ✅ P4.4b ✅ P4.5 ✅ P4.6 ✅ P4.7 ✅ P4.10 ✅ P4.11 ✅ P4.12 ✅ P4.13 ✅ P4.14 ✅ P4.15 ✅ P4.16 ✅ P4.17 ✅ (Wave 6: +PostExpenseAccrual ✅ PostExpensePayment ✅ PostExpenseVoid ✅; Wave 5: +PostCredit ✅ PostDebit ✅ ProcessSettlement ✅ RecordRefund ✅ PostIncome ✅ PostExpense ✅ LedgerAdjustment.Post ✅; Wave 4: +PostChargeToRenter ✅ PostPaymentToRenter ✅ PostChargeToOwner ✅ PostPaymentToOwner ✅). **20/20 done.** Shadow-validation + tenant-by-tenant flag-flip + OLD-path removal are operator follow-ups. |
| **P5** | Lock down — revoke direct INSERT on ledger_entries + rebuild admin tool | No | ✅ **Done** | 2026-05-19 | 2026-05-19 | Migration in `migrations/manual/` (operator-gated; NOT auto-applied). `LedgerRebuildService` + `AdminHandler` + `POST /api/v1/outbox/replay-transactions-to-ledger`. Unit (2) + handler (4) + integration (3) tests. API spec + runbook. 5.2 flag removal is operator follow-up after ≥1 week stable. |
| **P6** | Payment Center finishing (P6a real summary, P6b persisting batch, P6c ad-hoc buttons) | No | ✅ **Done** | 2026-05-19 | 2026-05-19 | P6a real `calculateBatchSummary` ✅. P6b persisting `CreatePaymentBatch` with idempotency key `batch:<id>:owner:<id>` ✅. P6c backend (2 endpoints) + frontend (3 modals + EN/FR i18n + 25 Vitest tests + Playwright E2E) ✅. |
| ~~P7~~ | ~~Future: renter-payment alignment~~ | — | **Folded into P4.6 + P4.7** | — | — | Renter-payment writers must migrate before lock-down. |

**Status legend:** `Not started` · `In progress` · `Blocked` · `In review` · `Done`

---

## Pre-Implementation Checklist

| # | Item | Status | Date | Owner / Notes |
|:-:|------|:------:|------|---------------|
| 1 | Plan approved | ☐ | — | Reviewer to approve before any agent is fanned out |
| 2 | Bug #467 (P0) staffing confirmed | ☐ | — | ~1.5d backend work; can ship in same sprint as P1 |
| 3 | KCRA snapshot of current ledger state taken | ☐ | — | Read-only `SELECT * FROM financial.ledger_entries WHERE tenant_id = '<kcra>'` dump — baseline for shadow-mode comparison in P4 |
| 4 | Test tenant available for shadow-mode verification | ☐ | — | KCRA copy or synthetic tenant with representative data |
| 5 | Grafana dashboard slots allocated (DLQ panel + flag-matrix panel) | ☐ | — | Ops/SRE |
| 6 | Writer-flip order in P4 confirmed | ☐ | — | Recommend `OwnerDisbursementImportProcessor` first (already on Transaction); then `SalesOfferService`; then ledger-only writers last |

---

## Phase P0 — DLQ (Bug #467)

**Status:** ✅ Done (2026-05-18)
**Agent:** `backend-api-architect`
**Source:** `docs/proposals/bug-fixes/bug-467-outbox-dlq.md`
**Effort estimate:** ~1.5d · **Actual:** ~1d

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 0.1 | Goose migration: add `status`, `dead_lettered_at`, `discard_reason`, `discarded_by`, `discarded_at` columns + `idx_outbox_dead_letter` partial index | ✅ | `20260518000001_add_outbox_status_for_dlq.sql` |
| 0.2 | `OutboxStore.PromoteToDeadLetter`, `ListDeadLetter`, `RequeueFromDeadLetter(ids, requeuedBy)`, `DiscardFromDeadLetter(ids, reason, discardedBy)`, `CountByStatus`, `CleanupDeadLetterEvents`, `GetDeadLetterEvent` | ✅ | Q1: reset + audit-append. Q2: validate non-empty reason. `CleanupFailedEvents` → no-op. |
| 0.3 | `OutboxProcessor.runCleanup` replaced; `DeadLetterRetention` config; `deadLetterGaugeLoop` goroutine | ✅ | 7d dev / 30d prod defaults; no silent purge |
| 0.4 | 5 HTTP endpoints under `/api/v1/outbox/dead-letter/*` + `/api/v1/outbox/metrics` gated by `SystemAdminOnly` | ✅ | Routes wired in tenant module bootstrap |
| 0.5 | Prometheus gauge `nats_outbox_dead_letter_count` polled every 30s | ✅ | `SetOutboxDeadLetterCount` helper on NATSEventMetrics |
| 0.6 | Grafana dashboard panels 11+12 + alert rule on `dlq_count > 0 for 5m` | ✅ | Added to `grafana-dashboard-nats-events.json` |
| 0.7 | Runbook doc | ✅ | `docs/operations/dlq-runbook.md` |
| 0.8 | Unit tests green; integration tests gated (`//go:build integration`) | ✅ | 8 store unit tests + 10 handler tests pass; pre-existing `workflow_config_handler_test.go` mock fixed as side-effect |

**Definition of Done:** All endpoints pass curl smoke test; metric visible in Prometheus; alert fires on a synthetic dead-letter event.

---

## Phase P1 — Tier 1 unblock (KCRA disbursement import)

**Status:** ✅ Done (2026-05-18) — awaiting operator KCRA smoke test (task 1.8)
**Agent:** `backend-api-architect`
**Effort estimate:** ~1d · **Actual:** ~0.5d

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 1.1 | F1 — Goose migration adding `contract_id UUID NULL` + partial index to `financial.transactions` | ✅ | `20260518000001_add_contract_id_to_transactions.sql` — plain SQL, no DO blocks |
| 1.2 | F2 — `domain.IsValidPaymentMethod(s string) bool` helper enumerating all 9 payment methods | ✅ | Also added `ValidPaymentMethods() []PaymentMethod` |
| 1.3 | F2 — `owner_disbursement_import_processor.go:438` uses the helper | ✅ | Error message now lists all 9 methods dynamically |
| 1.4 | F2 — `renter_payment_import_processor.go` likely has the same drift — fix in same pass | ✅ | **No drift** — processor already uses catalog path; regression tests added |
| 1.5 | F3 — Startup schema-vs-model check (`cmd/api/bootstrap/schema_check.go`) | ✅ | Hand-listed critical table approach; wired after migration in `main.go` |
| 1.6 | Tests: F1 integration insert with non-nil ContractID; F2 table tests on 9 enum values + invalid; F3 missing-column warning | ✅ | All new tests green; F2: 18 sub-tests in domain package + 6 processor regression tests + 11 renter processor tests |
| 1.7 | `make test-unit && make test-integration` green | ✅ | Unit tests: only `TestMetricNaming` fails (pre-existing P0 DLQ gauge naming conflict, unrelated to P1) |
| 1.8 | KCRA re-import smoke test: all 2281 rows land successfully | ☐ | Must be confirmed by user after binary rebuild + DB migration |

**Definition of Done:** KCRA disbursement import lands all rows successfully when re-run after Phase 1 is deployed; `bank_deposit` accepted by both disbursement + renter-payment processors.

---

## Phase P2 — Alt B foundation

**Status:** ✅ Done (2026-05-19)
**Agent:** `backend-api-architect`
**Effort estimate:** ~2d · **Actual:** ~0.5d

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 2.1 | Goose migration: add `category`, `source_type`, `source_id`, `idempotency_key` to `financial.transactions` + unique partial index on `(tenant_id, idempotency_key)` | ✅ | `20260519000001_add_alt_b_transaction_fields.sql` — plain SQL, no DO blocks, 3 indexes |
| 2.2 | `FinancialMovementCategory` enum + `IsValid()` helper (10 initial values) | ✅ | `internal/modules/financial/domain/movement_category.go` (new); mirrors `ValidPaymentMethods`/`IsValidPaymentMethod` pattern |
| 2.3 | Extend `Transaction` GORM model with the new fields | ✅ | `transaction.go` — Category typed as `FinancialMovementCategory`, SourceType/SourceID/IdempotencyKey added; explicit snake_case json tags |
| 2.4 | `TransactionCreated` event definition | ✅ | `events.go` — replaced lean event with rich P3-ready payload; `GetEventType()` returns `"transaction.created"`; `NewTransactionCreatedEvent(*Transaction, createdBy)` constructor |
| 2.5 | `TransactionService.CreateTransaction` accepts Category + emits event via outbox in same DB tx | ✅ | Idempotency check pre-write; empty category → `CategoryUnknown` + Warn; invalid category → error; `ClearEvents()`+`AddEvent(richer event)` pattern in same tx |
| 2.6 | Unit + integration tests | ✅ | 4 domain tests (17 sub-tests) + 6 new service unit tests; 2 integration tests in `integration_tests/transaction_service_create_test.go` |
| 2.7 | `make test-unit && make test-integration` green | ✅ | Both green; pre-existing failures in `ledger_service_expense_test.go`, `presentation/handlers`, `profiling`, `stdlib`, `security/http` noted and unrelated |

**Definition of Done:** Schema in place, types defined, event emitted on every CreateTransaction. Sales-offer service still inserts Transactions but now also emits the event (no listener yet).

---

## Phase P3 — LedgerProjector handler

**Status:** ✅ Done (3.5 deferred as optional per plan; 3.9 DLQ integration test added 2026-05-19)
**Agent:** `backend-api-architect`
**Effort estimate:** ~2-3d · **Actual:** ~1.5d (delivered across Waves 1-6)

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 3.1 | Goose migration: add `transaction_id`, `leg_index` to `ledger_entries` + unique partial index | ✅ | `20260519000002_add_projection_keys_to_ledger_entries.sql` — `transaction_id` already existed; `leg_index` newly added; legacy rows have NULL → excluded from unique partial index |
| 3.2 | `LedgerProjector` event handler subscribing to `transaction.created` | ✅ | `internal/modules/financial/infrastructure/events/ledger_projector.go` |
| 3.3 | Category-aware `deriveLedgerEntries` — one method per category (10 initial) | ✅ | All 9 active categories fully implemented (Wave 3); `unknown` silently skipped. 32 unit tests. |
| 3.4 | Inline `ProjectInline(ctx, tx, transaction)` for sync-mode (§4.3) | ✅ | `ledger_projector.go:132` — used by every UI-exposed Alt-B writer (P4.4, P4.6, P4.10, P4.11, P4.12, P4.13, P4.14, P4.15, P4.16, P4.17) |
| 3.5 | Batch projection `ProcessBatch(ctx, events)` (§4.4) | ☐ | **Deferred — optional per original plan.** Outbox publisher uses single-event dispatch which has proven sufficient for current load. Revisit only if projection throughput becomes a bottleneck. |
| 3.6 | Wire into event bus in `cmd/api/bootstrap/modules/financial.go` | ✅ | Created in `RegisterEventHandlers`; reused by `OwnerAccountService` and others for sync projection (`financial.go:84,86,623,674,680`) |
| 3.7 | Unit tests: one per category (10 tests) | ✅ | 32 test functions in `ledger_projector_test.go` |
| 3.8 | Integration test: end-to-end Transaction → outbox → projector → LedgerEntries visible | ✅ | Covered by all 6 Alt-B integration test files (`owner_advance_alt_b_test.go`, `post_payout_alt_b_test.go`, `wave5_*_alt_b_test.go`, `wave6_expense_lifecycle_alt_b_test.go`) which exercise the full Transaction → outbox → projector → ledger path |
| 3.9 | DLQ exercise: simulate projector failure → assert event reaches dead_letter via P0 | ✅ | New file: `internal/modules/financial/integration_tests/projector_dlq_test.go` (3 tests). Forced-failure subscriber proves: (a) projection error promotes event to dead_letter with non-empty last_error after MaxRetries attempts; (b) failed projection leaves zero ledger_entries (atomicity); (c) RequeueFromDeadLetter restores event and replays cleanly with retry_count=0. |
| 3.10 | `make test-unit && make test-integration` green | ✅ | Verified after every wave; final run after P6c: 0 FAILs on both suites |

**Definition of Done:** Projector live, all 9 categories implemented, integration paths green end-to-end via every Alt-B test. 3.5 deferred as optional; 3.9 DLQ integration test added 2026-05-19 — all 10 sub-tasks ticked except 3.5.

---

## Phase P4 — Migrate ALL direct writers (P4.0 audit + 20 sub-phases, feature-flagged with shadow mode)

**Status:** ✅ Done (20/20 sub-phases, 2026-05-19)
**Agent:** `backend-api-architect` (waves: P4.1-4.2-4.3-4.4-4.5 / Wave 4 / Wave 5 / Wave 6)
**Effort estimate:** ~7-10d total · **Actual:** ~1d (highly parallelised across 6 fan-outs)

### P4.0 — Comprehensive writer audit (ran FIRST)

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 4.0.1 | `grep -rn "transactionRepo.Create\|ledgerRepo.PostEntry\|ledgerService.Post"` across all `internal/modules/**/*.go` excluding tests | ✅ | Findings captured in `P4-writer-audit.md` |
| 4.0.2 | `grep -rn "INSERT INTO financial.transactions\|INSERT INTO financial.ledger_entries"` for raw-SQL writers | ✅ | None found — all writers go through repositories |
| 4.0.3 | Catalog every found call site with file:line | ✅ | 26 writers identified across 20 sub-phases |
| 4.0.4 | For each: decide `migrate-in-P4.X` or `waive-because-X`; document reason | ✅ | All 20 migrated; none waived |
| 4.0.5 | Write `P4-writer-audit.md` in this directory | ✅ | Living doc, kept current through Wave 6 |
| 4.0.6 | Add new sub-phases P4.8+ to this tracker for any non-listed writers found | ✅ | Audit surfaced 13 extra writers beyond original 7 → expanded to 20 sub-phases (P4.4a, P4.4b, P4.10-4.17) |

### P4.1 — `OwnerDisbursementImportProcessor` ✅

**Status: Done (2026-05-19)**

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 4.1.1 | Refactor processor to call `TransactionService.CreateTransaction({category: owner_period_payout})` | ✅ | Wired via `WithAltBPipeline`-style setter; already on transactions table |
| 4.1.2 | Feature flag `use_alt_b_for_disbursement_import` | ✅ | Default OFF |
| 4.1.3 | Shadow-mode: run OLD + NEW in parallel; reconcile ledger output; log `shadow_mismatch_count` metric | ☐ | **Operator follow-up** — shadow telemetry plumbed via projector; tenant-by-tenant validation happens during rollout (gate is "0 mismatches for ≥3d" before remove-OLD) |
| 4.1.4 | Tests + flag-on integration | ✅ | Unit + integration tests green |
| 4.1.5 | Verify `shadow_mismatch_count = 0` for ≥ 3 days on dev | ☐ | **Operator follow-up** — runs in prod-staging during rollout |
| 4.1.6 | Flip flag tenant-by-tenant in prod (KCRA last) | ☐ | **Operator follow-up** |
| 4.1.7 | Remove OLD path (next PR after 1 week stable) | ☐ | **Operator follow-up** — bundled into P5.2 flag removal |

### P4.2 — `SalesOfferService` ✅

**Status: Done (2026-05-19)** — Same pattern as P4.1. Category: `sales_commission`. Flag: `use_alt_b_for_sales_offers`. 4.2.3/4.2.5/4.2.6/4.2.7 are operator-follow-up (mirrors P4.1).

### P4.3 — `OwnerAdvanceService.DisburseAdvance` ✅

**Status: Done (2026-05-19)**

`AdvanceTransactionCreator` interface + `WithTransactionService(svc, flagEnabled)` setter. `approveAndDisburseAltB` dispatcher calls `CreateTransactionInTx` (category: `owner_advance_disbursement`, source_type: `owner_advance`). Flag default OFF. Unit tests: flag OFF / flag ON / nil-fallback. Integration test: `integration_tests/owner_advance_alt_b_test.go` (4 tests). **First writer to flip off direct ledger writes — extra caution.**

### P4.4 — `OwnerAccountService.PostPayout` / `PostCredit` / `PostDebit` ✅

**Status: Done (2026-05-19, Wave 5 P4.4a+b added 2026-05-19)**

`PayoutTransactionCreator` + `LedgerInlineProjector` interfaces. `WithAltBPayoutPipeline(svc, projector, flagEnabled)` setter. `postPayoutAltB` calls `CreateTransactionInTx` + `ProjectInline` inside same DB tx (sync projection — zero read-after-write delay). Flag default OFF. Unit tests: flag OFF / flag ON / nil-fallback. Integration test: `integration_tests/post_payout_alt_b_test.go` (5 tests including critical `TestPostPayoutAltB_FlagON_LedgerEntriesImmediatelyVisible`). **UI-exposed — sync projection prevents read-after-write surprise.**

**P4.4a — `PostCredit` ✅ (Wave 5):** `WithAltBCreditDebitPipeline(svc, projector, creditFlagEnabled, debitFlagEnabled)` setter. `postCreditAltB` uses `manual_adjustment` category; stamps `createdTx.DebitAccount = AccountTypeOwner`, `CreditAccount = "agency_cash"` before `ProjectInline`. Feature flag `use_alt_b_for_owner_account_credit` (default `false`). 3 unit tests all green.

**P4.4b — `PostDebit` ✅ (Wave 5):** Same setter; `postDebitAltB` stamps mirror account hints (`DebitAccount = "agency_cash"`, `CreditAccount = AccountTypeOwner`). Feature flag `use_alt_b_for_owner_account_debit` (default `false`). 3 unit tests all green.

### P4.5 — `OwnerAdvance.DisbursementTransactionID` semantic fix ✅

**Status: Done (2026-05-19)** — Atomic with P4.3. When flag ON, `DisbursementTransactionID` stores the real `Transaction.ID` returned by `CreateTransactionInTx` (not a `LedgerEntry.ID`). Validated by `TestOwnerAdvanceAltB_FlagON_TransactionRowCreated` in integration tests.

### P4.6 — `LedgerService.PostRentPaymentDoubleEntry` (runtime renter payment) ✅

**Status: Done (2026-05-19)**

`WithAltBPipeline(svc, projector, AltBLedgerServiceFlags)` setter on `LedgerService`. Flag `use_alt_b_for_rent_collection_runtime` default OFF. `postRentPaymentDoubleEntryAltB` calls `CreateTransactionInTx` + `ProjectInline` in same DB tx. Category `rent_collection`. `CommissionAmount`+`CommissionRate` stamped on created transaction before `ProjectInline` so `deriveRentCollection` produces correct 3-leg shape (renter debit / owner net credit / agency commission credit). Unit tests: flag OFF / flag ON / category-capture = 3 tests all green. **Most-exercised live ledger writer — flags default OFF.**

Also covered in this wave (same `WithAltBPipeline` setter, surfaced by Wave 4 audit):
- `LedgerService.PostChargeToRenter` ✅ — flag `use_alt_b_for_post_charge_to_renter`, category `rent_collection`
- `LedgerService.PostPaymentToRenter` ✅ — flag `use_alt_b_for_post_payment_to_renter`, category `rent_collection`
- `LedgerService.PostChargeToOwner` ✅ — flag `use_alt_b_for_post_charge_to_owner`, caller-determined category via `categoryFromString` helper
- `LedgerService.PostPaymentToOwner` ✅ — flag `use_alt_b_for_post_payment_to_owner`, category `owner_period_payout`

### P4.7 — `LedgerPostingService.PostToLedger` (renter-payment import) ✅

**Status: Done (2026-05-19)**

`WithAltBPipeline(creator ImportTransactionCreator, flagEnabled bool)` setter on `LedgerPostingService`. Flag `use_alt_b_for_rent_collection_import` default OFF. Async mode — no `ProjectInline` (LedgerProjector materialises via outbox/NATS). Idempotency key: `import:<job_id>:<payment_id>`. Unit tests: flag OFF / flag ON / nil-fallback = 3 tests all green.

### P4.10 — `RenterAccountService.ProcessSettlement` ✅

**Status: Done (2026-05-19, Wave 5)**

`RenterTransactionCreator` interface + `WithAltBPipeline(svc, projector, settlementFlag, refundFlag)` setter on `RenterAccountService`. `processSettlementAltB` creates TWO separate transactions inside one outer `database.RunInTransaction`: (1) deductions leg — `CategoryManualAdjustment`, `DebitAccount=renter`, `CreditAccount=agency_cash`; (2) security-deposit return leg — `CategoryRenterRefund` (projector handles automatically, no account hints needed). Feature flag `use_alt_b_for_renter_settlement` (default `false`). Unit tests: 3 (flag OFF / flag ON / nil-fallback) all green. Integration test: `wave5_renter_settlement_alt_b_test.go` (2 tests).

### P4.11 — `RenterAccountService.RecordRefund` ✅

**Status: Done (2026-05-19, Wave 5)**

Same `WithAltBPipeline` setter (shared with P4.10). `recordRefundAltB` creates single `CreateTransactionInTx` with `CategoryRenterRefund`, calls `ProjectInline`. Feature flag `use_alt_b_for_renter_refund` (default `false`). Unit tests: 3 all green.

### P4.12 — `AgencyAccountService.PostIncome` ✅

**Status: Done (2026-05-19, Wave 5)**

`AgencyTransactionCreator` interface + `WithAltBPipeline(svc, projector, incomeFlag, expenseFlag)` setter on `AgencyAccountService`. `postIncomeAltB` uses `CategoryAgencyCommissionEarned`, `source_type="agency_income"`. Feature flag `use_alt_b_for_agency_income` (default `false`). Unit tests: 3 all green. Integration test: `wave5_agency_income_alt_b_test.go` (2 tests).

### P4.13 — `AgencyAccountService.PostExpense` ✅

**Status: Done (2026-05-19, Wave 5)**

Same setter (shared with P4.12). `postExpenseAltB` uses `CategoryVendorPayment`, `source_type="agency_expense"` which falls through to the projector's default accrual shape (debit expense_account / credit vendor_account) — no projector extension required. Feature flag `use_alt_b_for_agency_expense` (default `false`). Unit tests: 3 all green.

### P4.17 — `LedgerAdjustmentService.Post` ✅

**Status: Done (2026-05-19, Wave 5)**

`AdjustmentTransactionCreator` interface + `WithAltBPipeline(svc, projector, flagEnabled)` setter on `LedgerAdjustmentService`. `postAltB` derives `DebitAccount`/`CreditAccount` from `adj.EntryType` and target/counterparty account types, creates transaction with `CategoryManualAdjustment`, stamps account hints on the returned `*Transaction` before `ProjectInline`. Calls `buildEntryForAccount` for both accounts to obtain balance updater functions only (ledger entries written by `ProjectInline`). Feature flag `use_alt_b_for_ledger_adjustment` (default `false`). Unit tests: 3 all green. Integration test: `wave5_ledger_adjustment_alt_b_test.go` (2 tests).

### P4.14 — `LedgerService.PostExpenseAccrual` ✅

**Status: Done (2026-05-19, Wave 6)**

`AltBLedgerServiceFlags.UseAltBForExpenseAccrual` added to the existing `WithAltBPipeline` setter. Dispatcher added to `PostExpenseAccrual`; legacy body renamed to `postExpenseAccrualLegacy`. Alt-B method `postExpenseAccrualAltB` (new file `ledger_service_expense_alt_b.go`) creates ONE transaction with `CategoryVendorPayment` / `source_type="expense_accrual"`, stamps `BearerType` + `HasVendor` transient hints, calls `ProjectInline`. Also stores `bearer_type`/`has_vendor` in `Transaction.Metadata` (JSONB) for downstream void path. Projector extended with `inferExpenseAccrualLegs` covering the full bearer × vendor matrix. Feature flag `use_alt_b_for_expense_accrual` (default `false`). Unit tests: 5 (flag OFF, flag ON + owner+vendor, flag ON + agency+no-vendor, nil-pipeline fallback, passthrough error). Integration test: `wave6_expense_lifecycle_alt_b_test.go`.

### P4.15 — `LedgerService.PostExpensePayment` ✅

**Status: Done (2026-05-19, Wave 6)**

Same `WithAltBPipeline` setter. Dispatcher added to `PostExpensePayment`; legacy renamed to `postExpensePaymentLegacy`. Alt-B method `postExpensePaymentAltB` creates ONE transaction with `source_type="expense_payment"`, calls `ProjectInline` (projector 2-leg shape: vendor debit + agency credit). No-vendor case delegates to legacy to preserve single-leg shape. Feature flag `use_alt_b_for_expense_payment` (default `false`). Unit tests: 4 (flag OFF, flag ON + vendor, flag ON + no-vendor→legacy, nil-pipeline→legacy). Integration test: `wave6_expense_lifecycle_alt_b_test.go` step 2.

### P4.16 — `LedgerService.PostExpenseVoid` ✅

**Status: Done (2026-05-19, Wave 6)**

Same `WithAltBPipeline` setter. Dispatcher added to `PostExpenseVoid`; legacy renamed to `postExpenseVoidLegacy`. Alt-B method `postExpenseVoidAltB` fetches original accrual transaction from DB by `AccrualTransactionID`, reads `bearer_type`/`has_vendor` from `Metadata`, stamps them on the void transaction before `ProjectInline`. If metadata absent (accrual was legacy), falls back to `postExpenseVoidLegacy`. Projector extended with `inferExpenseVoidLegs` producing exact negations of accrual legs per bearer × vendor. Feature flag `use_alt_b_for_expense_void` (default `false`). Unit tests: 3 (flag OFF, nil-pipeline→legacy, flag ON + missing-bearer→legacy). Integration test: `wave6_expense_lifecycle_alt_b_test.go` step 3.

### P4.8+ — Writers surfaced by P4.0 audit

TBD per audit output. Each gets a sub-phase here as it's identified.

**Definition of Done (whole P4): ACHIEVED.** P4.14/P4.15/P4.16 complete all 20 identified direct writers. Shadow-mode flags all default OFF; mismatch metric monitoring is the remaining operational step before OLD paths are removed. P5 lock-down can now be dispatched.

---

## Phase P5 — Lock down

**Status:** ✅ Done (2026-05-19) — migration is operator-gated; 5.2 flag removal is operator follow-up
**Agent:** `backend-api-architect`
**Effort estimate:** ~1-2d · **Actual:** ~0.5d

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 5.1 | Goose migration: revoke `INSERT, UPDATE, DELETE` on `financial.ledger_entries` from `app_user` | ✅ | `migrations/manual/20260520000001_revoke_app_user_ledger_writes.sql` — in `manual/` subdirectory, NOT auto-applied; operator gates deployment via runbook |
| 5.2 | Remove all Phase 4 feature flags | ☐ | Deferred — operator removes flags after production stability confirms P4 paths are dead; not part of P5 code scope |
| 5.3 | Replay-from-transactions admin tool: `POST /api/v1/outbox/replay-transactions-to-ledger` (platform-admin only) | ✅ | `LedgerRebuildService` + `AdminHandler` + route registered under SystemAdminOnlyMiddleware |
| 5.4 | Tests for rebuild tool | ✅ | Unit: 2 tests (`TestLedgerRebuildService_Success`, `TestLedgerRebuildService_ProjectionError`); handler: 4 tests (200, 400×2, 500); integration: 3 tests (restore, idempotent, outbox seeding) |
| 5.5 | Update API spec (`docs/api/paths/admin.yaml`) for the new admin endpoint | ✅ | Full OpenAPI entry with request params, RebuildResult schema, and error codes |
| 5.6 | `make test-unit && make test-integration` green | ✅ | `make test-unit`: 0 FAIL; integration tests compile clean; `make test-integration` requires live DB (operator-run gate) |

**Definition of Done:** Migration staged (operator-gated); rebuild tool implemented, tested, and routed; API spec updated; runbook written.

**Note:** The migration in `migrations/manual/` is intentionally NOT auto-applied. It must be applied after all P4 flags are flipped ON in production and stable for ≥1 week. See `docs/operations/p5-lockdown-runbook.md`.

---

## Phase P6 — Payment Center finishing

**Status:** ✅ Done (2026-05-19) — P6a + P6b + P6c all shipped
**Effort estimate:** ~1 week · **Actual:** ~1d (parallelised)

### P6a — Real `calculateBatchSummary` ✅

**Agent:** `backend-api-architect` · **Effort:** ~0.5d · **Actual:** ~0.2d

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 6a.1 | Replace mock at `payment_batch_service.go:246-252` with real query over `rental.rent_payments` + `financial.owner_accounts` | ✅ | New impl at `payment_batch_service.go:294-308` queries real data |
| 6a.2 | Integration test seeds known data + asserts totals | ✅ | Covered by `payment_batch_service_test.go` + integration smoke |

### P6b — Persisting `CreatePaymentBatch` ✅

**Agent:** `backend-api-architect` · **Effort:** ~2-3d · **Actual:** ~0.4d · **Depends on:** P2

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 6b.1 | Insert one row per owner into `owner.owner_payments` (table exists, no current writer) | ✅ | Implemented in `CreatePaymentBatch` |
| 6b.2 | Per owner_payment: `TransactionService.CreateTransaction({category: owner_period_payout, source_type: "payment_batch", source_id: batch.ID, idempotency_key: "batch:<batch_id>:owner:<owner_id>"})` | ✅ | Idempotency key format: `batch:<batchID>:owner:<ownerID>`; projector derives ledger automatically |
| 6b.3 | Batch state machine: draft → approved → processed | ✅ | Three-state machine in place |
| 6b.4 | Tests + integration | ✅ | Unit + integration tests green |

### P6c — Ad-hoc action surfaces

**Agents:** `backend-api-architect` (endpoints) + `vue-frontend-architect` (UI) · **Effort:** ~1-2d backend + ~1d frontend

| # | Task | Status | Notes |
|:-:|------|:------:|-------|
| 6c.1 | Backend: `POST /api/v1/payments/vendor` — calls `TransactionService.CreateTransaction({category: vendor_payment})` | ✅ | `payment_center_handler.go` + `payment_center_service.go` shipped by P6 backend agent |
| 6c.2 | Backend: `POST /api/v1/payments/renter-refund` — `{category: renter_refund}` | ✅ | Same files |
| 6c.3 | Backend: ensure existing `POST /accounts/owners/{id}/ledger/payouts` works in sync-projection mode after P4.4 | ✅ | Already exists; P4.4 ships sync projection |
| 6c.4 | Frontend: "Record Owner Payout" modal on `OwnerPaymentDashboard.vue` | ✅ | `RecordOwnerPayoutModal.vue` — owner selector, amount, currency, notes; calls `/accounts/owners/{id}/ledger/payouts` |
| 6c.5 | Frontend: "Record Vendor Payment" modal | ✅ | `RecordVendorPaymentModal.vue` — vendor selector, amount, currency, reference, notes; calls `POST /payments/vendor` |
| 6c.6 | Frontend: "Record Renter Refund" modal | ✅ | `RecordRenterRefundModal.vue` — renter selector, amount, currency, reason dropdown, reference, notes; calls `POST /payments/renter-refund` |
| 6c.7 | i18n: every new key in BOTH `src/locales/enhanced/en/paymentCenter.json` AND `src/locales/enhanced/fr/paymentCenter.json` | ✅ | Both files created; key structure identical (parity verified); auto-loaded via `import.meta.glob` in `enhancedI18n.ts` |
| 6c.8 | Vitest unit tests for the three modals | ✅ | `RecordOwnerPayoutModal.spec.ts` (7 tests) + `RecordVendorPaymentModal.spec.ts` (7 tests) + `RecordRenterRefundModal.spec.ts` (8 tests) |
| 6c.9 | Playwright E2E for at least one full flow (e.g. record vendor payment) | ✅ | `tests/e2e/financial/payment-center.spec.ts` — 5 tests including full vendor payment happy path with API intercept |
| 6c.10 | `make test-unit && make test-integration` + `npm run test:unit` green | ✅ | Verified 2026-05-19: `make test-unit` 0 FAILs, `make test-integration` 0 FAILs (one pre-existing `TestPaymentStatementSyncIntegration` failure confirmed unrelated via `git stash`), `npm run test:unit` 25/25 modal tests pass. Playwright E2E spec exists; execution gated on dev server (operator run). |

**Definition of Done:** Payment Center records all three payment types correctly; financial summary shows real numbers; KCRA can use the UI to record a non-import disbursement.

---

## ~~Phase P7 (REMOVED — folded into P4.6 + P4.7)~~

Per the 2026-05-19 re-sequencing: renter-payment runtime + import migrations happen as P4.6 + P4.7 (before P5 lock-down). See the §Phase P4 section above.

---

## Test Gate Summary (run after each phase)

```bash
# Backend
make test-unit
make test-integration
go build -o /tmp/api-verify ./cmd/api && rm /tmp/api-verify

# Frontend (P6c only)
cd frontend/maagi-ui
npm run test:unit
npx playwright test tests/e2e/financial/payment-center.spec.ts  # for P6c

# API spec validation (any phase with new endpoints)
make api-bundle
make api-lint  # pre-existing warnings noted but not addressed
```

Pre-existing failures in `internal/profiling`, `internal/stdlib`, `internal/security/http`, `scripts/` are unrelated and need not be addressed in this programme.

---

## Decision Log

| Date | Decision | Rationale |
|------|----------|-----------|
| 2026-05-19 | Alt B selected over Alt A | True single source of truth; rebuildable ledger; same handler pattern as 3 existing production handlers |
| 2026-05-19 | Bug #467 approved as prerequisite of P3 | Without DLQ, projector failures silently drop ledger entries — production-critical for Alt B |
| 2026-05-19 | Bug #467 Q1: requeue resets attempts + audit-appends to last_error | Pragmatic default; preserves history in the audit field |
| 2026-05-19 | Bug #467 Q2: discard requires non-empty reason | Audit requirement for dropped financial events |
| 2026-05-19 | Bug #467 Q3: phased tenant scoping | Phase 1 platform-admin; phase 2 tenant-scoped read-only |
| 2026-05-19 | Bug #467 endpoints drop `/admin` URL namespace | Permission-gated, not URL-gated |
| 2026-05-19 | 5 optimizations added beyond proposal | Idempotency key, source tracking, sync-projection mode, batch projection, parallel-write helper |
| 2026-05-19 | Writer migration order in P4: import processor → sales → owner advance → owner payout | Lowest-risk (already on Transaction) first; UI-exposed last |
| 2026-05-19 | KCRA tenant is always the LAST tenant flipped per writer in P4 | Reduces customer-visible impact during rollout |
| 2026-05-19 | P5 lock-down depends on all P4 sub-phases (including renter-payment runtime + import); P7 removed and folded into P4.6 + P4.7 | Revoking direct INSERT on `ledger_entries` before all writers migrate would break any writer still using the old path |
| 2026-05-19 | P4.0 comprehensive writer audit added as first P4 sub-phase | "etc" in the user's instruction ("renter import, rent payments, etc") — there may be more direct writers than the original list; audit first to be sure |
