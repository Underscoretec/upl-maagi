# Transactions ↔ Ledger Redesign + Payment Center — Implementation Plan

**Status:** Awaiting approval
**Date created:** 2026-05-19
**Source proposal:** [`docs/proposals/agency/bulk-import/legacy-migration/transactions-and-payment-center/README.md`](../../../../../proposals/agency/bulk-import/legacy-migration/transactions-and-payment-center/README.md)
**Prerequisite proposal:** [`docs/proposals/bug-fixes/bug-467-outbox-dlq.md`](../../../../../proposals/bug-fixes/bug-467-outbox-dlq.md)
**Live progress:** [`PROGRESS_TRACKER.md`](./PROGRESS_TRACKER.md)
**API guidelines:** [`/CLAUDE-API-GUIDELINES.md`](../../../../../../CLAUDE-API-GUIDELINES.md)

## Revision History

| Date | Change |
|------|--------|
| 2026-05-19 | Initial plan. Captures Tier 1 (unblock KCRA), Tier 2 (Payment Center), Tier 3 Alt B (Transaction-as-truth + Ledger-as-projection), Tier 4 (Future: renter-payment alignment), with Bug #467 (DLQ) sequenced as a Phase 0 prerequisite of Tier 3. Adds five optimizations beyond what the proposal called out (§4): idempotency key, source tracking columns, sync-projection mode for hot writes, batch projection for imports, parallel-write migration helper. |
| 2026-05-19 | **Re-sequenced per reviewer feedback**: P5 (lock-down — revokes direct INSERT on ledger_entries) must come AFTER **every** direct writer is migrated, not just the 5 in original P4. Renter-payment runtime + import writers were originally scoped as P7 ("future") but they write directly to the ledger today, so they're folded into P4 as **P4.6** (`PostRentPaymentDoubleEntry` runtime) and **P4.7** (`LedgerPostingService` import). **P7 is removed.** Added new **P4.0**: comprehensive audit of `grep ledgerRepo.PostEntry`, `transactionRepo.Create`, etc. to catch any direct writer the original plan missed. P5 now strictly depends on the full P4 (all sub-phases done + zero shadow-mode mismatches). P6 (Payment Center) sequence unchanged. |

---

## 1. Scope

Implement the full Tier 1-4 programme from the proposal. All architectural decisions are resolved (Alt B selected; Bug #467 approved as prerequisite; all three #467 Q's answered). This plan describes:

- Phase sequencing across four tiers + DLQ prerequisite
- File-level touch lists and migration scripts per phase
- Five optimizations identified during planning (§4 below)
- Cross-cutting requirements (i18n, API standards, test gates, frontend EN/FR)
- Fan-out strategy when work goes parallel
- Definition of Done per phase

This is the implementation companion to the proposal — it does not re-argue the design; it describes how to land it.

---

## 2. Phase Sequencing

```
Phase 0 (Bug #467 DLQ) ──────────┐
                                 │ (DLQ must exist before Alt B Phase 3)
Phase 1 (Tier 1 unblock) ────────┤── parallel with Phase 0
                                 │
                    ┌────────────┴────┐
                    │                 │
                    ▼                 ▼
   Phase 2 (Tier 3 Alt B foundation)  Phase 6 (Tier 2 Payment Center)
                    │                 │
                    ▼                 │
   Phase 3 (LedgerProjector)          │ (can run in parallel,
                    │                 │  but Phase 6 also calls
                    ▼                 │  TransactionService from Phase 2)
   Phase 4 (Migrate writers)          │
                    │                 │
                    ▼                 │
   Phase 5 (Lock down ledger access) ─┘
                    │
                    ▼
   Phase 7 (Tier 4 Future: renter-payment alignment)
```

| Phase | Bundle | Blocking next KCRA import? | Depends on | Effort |
|:-----:|--------|:--:|------------|:------:|
| **P0** | Bug #467 — DLQ (terminal status, endpoints, alerting) | No | — | ~1.5d |
| **P1** | Tier 1 — contract_id migration + payment_method validator + startup schema check | **Yes** | — | ~1d |
| **P2** | Alt B foundation — FinancialMovementCategory enum, Transaction.Category + source columns + idempotency key, TransactionCreated event | No (Tier 1 already unblocks the import) | — | ~2d |
| **P3** | Alt B core — `LedgerProjector` event handler + integration tests | No | P0 (DLQ), P2 | ~2-3d |
| **P4** | Writer migrations (P4.0 audit + 7 writer sub-phases including renter-payment runtime + import, feature-flagged with shadow mode) | No | P3 | ~7-10d |
| **P5** | Lock down — revoke direct INSERT on ledger_entries, retire feature flags, replay-from-transactions admin tool | No | **All of P4** (no remaining direct writers) | ~1-2d |
| **P6** | Tier 2 — Payment Center: real summary + persisting CreatePaymentBatch + ad-hoc action buttons + i18n EN/FR | No | P2 (uses TransactionService) | ~1 week |
| ~~P7~~ | Folded into P4.6 + P4.7 — renter-payment runtime + import migrations must happen before lock-down | — | — | — |

**Total: ~22-30 dev-days end-to-end. Blocking pair for KCRA import = P1 (~1d).**

P0 and P1 can ship together as one PR if convenient — they touch disjoint files.

---

## 3. Cross-Cutting Requirements

| Requirement | Verification |
|-------------|--------------|
| Tests cover new code | New unit tests for every branch + table-driven regression tests where applicable. `make test-unit` + `make test-integration` green per phase. |
| Existing patterns preserved | Mirror existing event handler shape (`EngagementClosedFinancialHandler`, `TenantAgencyAccountProvisioningHandler`) for the projector. Use `inbox.ProcessIdempotent` for handler idempotency. |
| Database changes via Goose | All schema work is a new file under `internal/infrastructure/database/migrations/`. Plain SQL only; no `DO $$` blocks (per `feedback_goose_migrations`). Rebuild binary after each migration. |
| API compliance | Follow `CLAUDE-API-GUIDELINES.md`: `presentation.SendSuccessResponse` / `SendErrorResponse{WithCode}`, lowercase_snake error codes, snake_case JSON tags, tenant context extraction, Swagger annotations on every handler. |
| Backend error codes | Per `feedback_backend_error_codes_not_i18n`: lowercase_snake codes like `transaction_category_invalid`, `projection_failed`, `idempotency_conflict`. Backend stays language-agnostic; frontend maps codes to i18n keys. |
| Frontend i18n | Any UI string must exist in both `src/locales/enhanced/en/*.json` and `src/locales/enhanced/fr/*.json`. New locale namespace: `paymentCenter.json` if not present. |
| Backend test gates | After each phase: `make test-unit && make test-integration`. Pre-existing failures (`internal/profiling`, etc.) noted but not addressed. |
| Frontend test gates | `npm run test:unit` for new components; Playwright E2E for the Payment Center flow (P6). |
| Feature flags | Use `configs/features/feature_flags.json` for all writer migrations (P4) so each can be flipped tenant-by-tenant. |

---

## 4. Optimizations Identified During Planning (Beyond the Proposal)

The proposal scoped the core redesign but didn't address operational details that surfaced during planning. Five additions:

### 4.1 Idempotency key on `Transaction`

**Problem:** Re-running an import (a known scenario — happened multiple times for KCRA) would create duplicate `Transaction` rows for the same legacy row.

**Solution:** Add `Transaction.IdempotencyKey TEXT NULL` column with a unique index `(tenant_id, idempotency_key) WHERE idempotency_key IS NOT NULL`. The import processor sets it to `import:{job_id}:{source_row_idx}`. Live UI writers leave it NULL (their natural idempotency comes from the user pressing the button once).

**Inserted as part of P2.**

### 4.2 Source / correlation tracking on `Transaction`

**Problem:** Once Transactions are the source of truth, tracing back from a Transaction (or its derived LedgerEntry) to the originating record (import job row, payment batch, owner advance) is essential for support and debugging.

**Solution:** The model already has some of this (`property_id`, `invoice_id`, `payment_id`, `contract_id`) but lacks a generic source pointer. Add:
- `Transaction.SourceType TEXT` — e.g. `import_job`, `payment_batch`, `owner_advance`, `lease_payment`, `manual_entry`
- `Transaction.SourceID UUID` — the originating record's ID

The Ledger projector copies these into each derived LedgerEntry (which already has `source_type` + `source_id` columns from earlier work).

**Inserted as part of P2.**

### 4.3 Synchronous-projection mode for hot writes

**Problem:** The default async projection has a sub-second eventual-consistency window. For UI flows where the user records a payment and immediately re-reads the ledger on the same screen, that window is visible.

**Solution:** Offer two modes on `TransactionService.CreateTransaction`:
- `ProjectionMode = async` (default) — emit event, projector handles ledger out-of-band
- `ProjectionMode = sync` — run the projector body inline within the same DB transaction; skip the event for the projection (still emit for other subscribers)

The HTTP handler decides per endpoint. Live "record a payout" endpoints use `sync`. The import processor (which doesn't care about a tight read-after-write loop) uses `async`.

Same projector body runs in both modes — just different invocation. No code duplication.

**Inserted as part of P3.**

### 4.4 Batch projection for high-volume imports

**Problem:** The KCRA disbursement import will write ~2300 Transactions in one job. With the default outbox publisher's per-event handler invocation, that's 2300 individual handler calls. For larger tenants this could be slow.

**Solution:** The projector handler offers a batch entrypoint. When the outbox publisher dispatches a contiguous run of `transaction.created` events to the same handler, it can batch them. Implementation:
- Add a `ProcessBatch(ctx, events []OutboxEvent) error` method to the handler interface (optional — handlers without it fall back to per-event)
- LedgerProjector implements it: groups events by tenant, runs all paired-entry inserts in one DB transaction per batch
- The publisher gathers up to N events per tick (configurable, default 50) and dispatches them as a batch when the handler supports it

This is a generic improvement to the outbox infrastructure that benefits any high-throughput handler. Worth the extra complexity given imports are the main write source.

**Inserted as part of P3.**

### 4.5 Parallel-write migration helper

**Problem:** Migrating an existing ledger-only writer (e.g. `OwnerAccountService.PostPayout`) to the new Transaction-based path is risky — if the new code produces different ledger entries than the old code, real customer data drifts silently.

**Solution:** During the writer-migration phase (P4), each migrated writer enters a "shadow mode" first:
1. The OLD code path runs (writes ledger directly)
2. The NEW code path ALSO runs (writes Transaction, projector derives ledger)
3. A reconciliation step compares the two ledger entries produced
4. Any mismatch is logged + alerted but does NOT block the user's action
5. Once the metric `shadow_mismatch_count` stays at zero for N days, the OLD path is retired

This is the same pattern used for the gRPC rollout (`USE_GRPC_NOTIFICATION` flag) — small, well-understood, low-risk. The shadow code paths are removed in P5.

**Inserted as a sub-pattern within P4.**

---

## 5. Phase Detail

### Phase 0 — DLQ (Bug #467)

**Goal:** Implement the terminal-status DLQ design per `docs/proposals/bug-fixes/bug-467-outbox-dlq.md` so failed events become visible + replayable instead of silently purged.

**Scope** (per the bug-467 proposal, with the three Q answers approved):
- Goose migration: `messaging.event_outbox` adds `status`, `dead_lettered_at`, `discard_reason`, `discarded_by`, `discarded_at` columns + `idx_outbox_dead_letter` partial index
- `OutboxStore`: `PromoteToDeadLetter`, `ListDeadLetter`, `RequeueFromDeadLetter(ids, requeuedBy)` (resets attempts + audit-appends), `DiscardFromDeadLetter(ids, reason, discardedBy)` (validates reason non-empty), `CountByStatus`, `CleanupDeadLetterEvents`
- `OutboxProcessor.runCleanup` replaced: promote to dead-letter, retain 30 days, no silent purge
- 5 HTTP endpoints under `/api/v1/outbox/dead-letter/*` (no `/admin` namespace per the approved decision), all gated by `RequirePermission("system","admin")` phase 1
- Prometheus gauge `outbox_dead_letter_count` polled every 30s
- Grafana dashboard panel + alert on `dlq_count > 0 for 5m`
- Runbook documenting the operator triage flow

**Files:**
- `internal/infrastructure/database/migrations/2026MMDDHHMMSS_add_outbox_status_for_dlq.sql` (new)
- `internal/shared/infrastructure/messaging/outbox/store.go` (extend)
- `internal/shared/infrastructure/messaging/outbox/processor.go` (replace runCleanup, extend config)
- `internal/shared/presentation/handlers/outbox_handler.go` (new)
- `internal/shared/presentation/routes/outbox_routes.go` (new)
- `cmd/api/bootstrap/*` (register routes)
- `configs/monitoring/grafana-dashboard-*.json` (dashboard panel)
- `docs/operations/dlq-runbook.md` (new)

**Test gates:**
- Unit: `PromoteToDeadLetter`, `RequeueFromDeadLetter`, `DiscardFromDeadLetter`, `CleanupDeadLetterEvents` — all decision-table tests
- Integration: stop NATS → save event → assert promotion to dead_letter after retries exhausted → requeue → assert published
- `make test-unit && make test-integration`

**Definition of Done:** All endpoints pass curl smoke test; metric visible in Prometheus; alert fires on a synthetic dead-letter event.

**Owner:** `backend-api-architect`

---

### Phase 1 — Tier 1 unblock (KCRA disbursement import)

**Goal:** Land the three small fixes that allow the existing `OwnerDisbursementImportProcessor` path to succeed against the current data model. Unblocks KCRA today; backwards-compatible with the future Alt B refactor.

**Scope:**

| Task | File | Effort |
|------|------|--------|
| **F1** — Add `contract_id` column to `financial.transactions` | `internal/infrastructure/database/migrations/2026MMDDHHMMSS_add_contract_id_to_transactions.sql` (new) | ~1h |
| **F2** — Align `payment_method` validator with `domain.PaymentMethod` enum via new `domain.IsValidPaymentMethod(s string) bool` helper | `internal/modules/financial/domain/payment.go` (add helper), `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go:438` (use helper), `internal/modules/import/infrastructure/processors/renter_payment_import_processor.go` (likely same drift — fix in same pass), tests on both | ~2h |
| **F3** — Optional defense-in-depth: startup schema-vs-model check that compares each `gorm:"column:..."` tag against `information_schema.columns` and logs warnings | `cmd/api/bootstrap/schema_check.go` (new) + tests | ~3h |

**Migration sketch:**

```sql
-- +goose Up
ALTER TABLE financial.transactions ADD COLUMN IF NOT EXISTS contract_id UUID;
CREATE INDEX IF NOT EXISTS idx_transactions_contract_id
    ON financial.transactions(contract_id) WHERE contract_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS financial.idx_transactions_contract_id;
ALTER TABLE financial.transactions DROP COLUMN IF EXISTS contract_id;
```

**Test gates:**
- F1: integration test creates a `Transaction` with a non-nil `ContractID`, asserts INSERT succeeds
- F2: table-driven tests over all 9 `PaymentMethod` enum values + `bank_deposit` accepted, `invalid_method` rejected. Same for renter-payment processor.
- F3: spin up a test DB with a deliberately-missing column, assert warning logged
- `make test-unit && make test-integration`

**Definition of Done:**
- KCRA disbursement import (the 2281-row file) lands all rows successfully when re-run after Phase 1 is deployed
- `bank_deposit` accepted by both disbursement + renter-payment processors

**Owner:** `backend-api-architect`

---

### Phase 2 — Alt B foundation

**Goal:** Establish the schema + types + event for the Alt B redesign without flipping any writers yet. After P2, the world looks the same to all callers; the new infrastructure is dormant until P3 wires the projector.

**Scope:**

| Task | File | Effort |
|------|------|--------|
| Goose migration: add `category VARCHAR(64) NOT NULL DEFAULT 'unknown'`, `source_type VARCHAR(64) NULL`, `source_id UUID NULL`, `idempotency_key TEXT NULL` to `financial.transactions`, plus `UNIQUE (tenant_id, idempotency_key) WHERE idempotency_key IS NOT NULL` index | New migration file | ~1h |
| `FinancialMovementCategory` enum + `IsValid()` helper | `internal/modules/financial/domain/movement_category.go` (new) | ~1h |
| Extend `Transaction` GORM model with new fields | `internal/modules/financial/domain/transaction.go` | ~½h |
| Define `TransactionCreated` event | `internal/modules/financial/domain/events.go` (or wherever transaction events live) | ~½h |
| Update `TransactionService.CreateTransaction` to accept Category + emit event via outbox in same tx | `internal/modules/financial/application/services/transaction_service.go` | ~2h |
| Unit + integration tests for all the above | — | ~3h |

**Categories enumerated (initial — extensible):**
- `rent_collection` — runtime rent payment OR historical from import
- `owner_period_payout` — period-end disbursement (the KCRA case)
- `owner_advance_disbursement` — advance payment to owner (future-rent loan)
- `owner_advance_recoupment` — when future rent is collected against an advance
- `agency_commission_earned` — agency's commission cut of a rent collection
- `vendor_payment` — paying a contractor or supplier (future Payment Center)
- `sales_commission` — commission on a sales offer
- `renter_refund` — security deposit return, overpayment
- `manual_adjustment` — operator-initiated ledger correction
- `unknown` — backfill default; never written by new code

**Test gates:**
- Migration applies cleanly forward + backward
- `IsValidPaymentCategory` table test over all 10 values + one invalid
- `TransactionService.CreateTransaction` integration test: a successful Create commits both the Transaction row AND an outbox event in the same DB tx (assert via SELECT on both)
- Idempotency: two creates with the same `idempotency_key` → second returns the first's ID, no duplicate row
- `make test-unit && make test-integration`

**Definition of Done:** New schema in place, types defined, event emitted on every CreateTransaction. No writer is flipped yet — sales-offer service still inserts Transactions as today, just now also emits the event (which no one listens to yet).

**Owner:** `backend-api-architect`

---

### Phase 3 — LedgerProjector handler

**Goal:** Build the `LedgerProjector` event handler that subscribes to `TransactionCreated`, derives paired `LedgerEntry` rows per the Transaction's `category`, and persists them. Idempotent via `(transaction_id, leg_index)` PK on ledger_entries.

**Scope:**

| Task | File | Effort |
|------|------|--------|
| Goose migration: add `transaction_id UUID NULL`, `leg_index SMALLINT NULL` to `financial.ledger_entries`; add unique index `(transaction_id, leg_index) WHERE transaction_id IS NOT NULL` | New migration | ~1h |
| Backfill plan for existing ledger entries (transaction_id stays NULL — they pre-date projection) | Documented in migration comment | — |
| `LedgerProjector` event handler with category-aware derivation | `internal/modules/financial/infrastructure/events/ledger_projector.go` (new) | ~4-6h |
| Wire into event bus in bootstrap | `cmd/api/bootstrap/modules/financial.go` | ~½h |
| Sync-projection mode helper for hot writes (§4.3) | Same projector file — `ProjectInline(ctx, tx, transaction)` method callable from inside a writer's tx | ~2h |
| Batch projection support (§4.4) | Extend handler interface with optional `ProcessBatch` + plumb through outbox publisher | ~3h |
| Unit tests: one per category covering its paired-entry derivation | `ledger_projector_test.go` | ~3h |
| Integration test: end-to-end Transaction → outbox → projector → LedgerEntries visible in DB | `internal/modules/financial/integration_tests/` | ~2h |

**Projector body (illustrative):**

```go
func (p *LedgerProjector) Handle(ctx context.Context, event domain.DomainEvent) error {
    payload := event.GetPayload().(TransactionCreatedPayload)
    return p.inboxStore.ProcessIdempotent(ctx, payload.TenantID, event.GetEventID(), p.GetHandlerName(), event.GetEventType(), payload, func(ctx context.Context) error {
        entries := p.deriveLedgerEntries(payload)  // category-aware
        return p.ledgerRepo.InsertBatch(ctx, entries)
    })
}

func (p *LedgerProjector) deriveLedgerEntries(t TransactionCreatedPayload) []LedgerEntry {
    switch t.Category {
    case "rent_collection":
        return p.deriveRentCollection(t)        // debit renter, credit owner net of commission
    case "owner_period_payout":
        return p.deriveOwnerPayout(t)           // debit owner, credit agency cash
    case "owner_advance_disbursement":
        return p.deriveOwnerAdvance(t)          // debit owner (creates liability), credit agency cash
    // ... one method per category
    default:
        return nil  // unknown category; logged
    }
}
```

**Test gates:**
- One unit test per category — assert correct debit/credit pair, correct accounts, correct amount + sign
- Integration: `TransactionService.CreateTransaction({category: owner_period_payout})` → wait for projection → SELECT * FROM ledger_entries WHERE transaction_id = X — assert 2 rows present with correct shape
- Idempotency: re-deliver the same event → no duplicate ledger entries (PK constraint catches it)
- DLQ integration: simulate a projector failure → assert event reaches dead_letter via Phase 0 infrastructure
- `make test-unit && make test-integration`

**Definition of Done:** Projector live, all categories implemented, integration test green end-to-end, DLQ exercise green.

**Owner:** `backend-api-architect`

---

### Phase 4 — Migrate writers (audit + 7 sub-phases, feature-flagged with shadow mode)

**Goal:** Cut **every** writer that touches `financial.transactions` or `financial.ledger_entries` over from its current path to `TransactionService.CreateTransaction`. The projector handles the ledger automatically. Use the parallel-write helper (§4.5) for safe rollout. **P5 (lock-down) cannot start until every writer found in P4.0 is migrated and stable.**

#### P4.0 — Comprehensive writer audit (FIRST sub-phase, must complete before any migration)

Before flipping anything, do a fresh grep-based inventory of every place that:
- Calls `transactionRepo.Create` or any wrapper of it
- Calls `ledgerRepo.PostEntry`, `ledgerService.PostX`, or any direct ledger write
- Directly INSERTs into `financial.transactions` or `financial.ledger_entries` via raw SQL

The list at the start of this plan (5 writers) was assembled at proposal-writing time. The audit may surface more (e.g. tests that seed data, batch jobs, scheduled tasks, internal admin tools). Every direct writer found must either be migrated in P4 OR have an explicit waiver documented in the audit output.

**Deliverable:** `docs/implementation/agency/bulk-import/legacy-migration/transactions-and-payment-center/P4-writer-audit.md` listing every found call site with file:line and a decision: `migrate-in-P4.X` or `waive-because-X`.

**Effort:** ~0.5 day.

#### Per-writer sub-phases

| # | Writer | Today | New shape | Feature flag | Risk |
|:-:|--------|-------|-----------|--------------|------|
| 4.1 | `OwnerDisbursementImportProcessor` (Phase 1 already unblocked the legacy path) | Writes `Transaction` directly | Writes `Transaction` via `TransactionService.CreateTransaction({category: owner_period_payout})`; projector derives ledger | `use_alt_b_for_disbursement_import` | Low — already on transactions table |
| 4.2 | `SalesOfferService` | Writes `Transaction` directly | Same — via `TransactionService` with `category: sales_commission` | `use_alt_b_for_sales_offers` | Low |
| 4.3 | `OwnerAdvanceService.DisburseAdvance` | Writes ledger directly | `TransactionService.CreateTransaction({category: owner_advance_disbursement})`; projector derives ledger | `use_alt_b_for_owner_advances` | Medium — first writer to flip off direct ledger writes |
| 4.4 | `OwnerAccountService.PostPayout` (HTTP `/accounts/owners/{id}/ledger/payouts`) | Writes ledger directly | `TransactionService.CreateTransaction({category: owner_period_payout, projection_mode: sync})`; HTTP response unchanged | `use_alt_b_for_owner_payouts` | Medium — UI-exposed; sync projection prevents read-after-write surprise |
| 4.5 | `OwnerAdvance.DisbursementTransactionID` field semantic fix | Stores LedgerEntry.ID (misleading) | Stores Transaction.ID (correct); paired with 4.3 cutover | (no flag — atomic with 4.3) | Low — same PR as 4.3 |
| **4.6** | **`LedgerService.PostRentPaymentDoubleEntry` (runtime renter-payment via HTTP `/accounts/renters/{id}/ledger/double-entry-payment`)** | Writes ledger directly | `TransactionService.CreateTransaction({category: rent_collection, projection_mode: sync})`; projector derives the renter-debit + owner-credit + agency-commission-credit triple | `use_alt_b_for_rent_collection_runtime` | Medium — most-exercised live ledger writer |
| **4.7** | **`LedgerPostingService.PostToLedger` (renter-payment import path; the auto-trigger code from earlier this sprint)** | Writes ledger directly | `TransactionService.CreateTransaction({category: rent_collection, source_type: "import_job", source_id: <job_id>, idempotency_key: "import:<job_id>:<row_idx>", projection_mode: async})` per row; consolidates the duplicate commission logic with 4.6 into ONE function in the projector | `use_alt_b_for_rent_collection_import` | Medium — touches the historical-data path |
| **4.8** | **Any additional writers surfaced by P4.0 audit** | TBD | TBD | TBD | TBD |

#### Per sub-phase pattern

1. Implement the new code path
2. Behind feature flag, both paths run in parallel (shadow mode); compare resulting ledger entries; log + metric on mismatch
3. Verify `shadow_mismatch_count` stays at zero for ≥ 3 days on the dev tenant
4. Flip the flag tenant-by-tenant in prod (KCRA last)
5. After stable for ≥ 1 week per tenant, remove the OLD code path in the next PR

**Effort per sub-phase:** ~1-1.5 days (implementation + shadow + monitoring window). 4.1 + 4.2 can run in parallel (both already-on-Transaction, low risk). 4.3-4.7 recommend sequential to limit blast radius. 4.8 effort TBD by audit findings.

#### Test gates per sub-phase
- Unit: new code path produces the expected `Transaction` shape
- Integration: shadow mode produces identical ledger entries for representative scenarios
- E2E: existing handler tests still pass against the flag-on path
- `make test-unit && make test-integration`

**Definition of Done (whole P4):** All sub-phases done; P4.0 audit confirms zero remaining direct-write call sites; `shadow_mismatch_count = 0` across all tenants for ≥ 1 week; all OLD code paths removed.

**Owner:** `backend-api-architect` (P4.0 + each sub-phase as separate PRs)

---

### Phase 5 — Lock down

**Goal:** Make Alt B the ONLY way to write to `financial.ledger_entries`. Build the rebuild-from-transactions admin tool.

**Scope:**

| Task | File | Effort |
|------|------|--------|
| Goose migration: revoke `INSERT, UPDATE, DELETE` on `financial.ledger_entries` from the `app_user` role; only the `migration_role` (used by the projector wrapper) can write | New migration | ~1h |
| Remove all feature flags from Phase 4 | `configs/features/feature_flags.json` + flag-reading code | ~½h |
| Replay-from-transactions admin tool: HTTP endpoint `POST /api/v1/outbox/replay-transactions-to-ledger` (platform-admin only) that wipes ledger entries for a tenant and re-runs the projector against all transactions ordered by `occurred_at` | `internal/modules/financial/presentation/handlers/admin_handler.go` (new) + service | ~4h |
| Unit + integration tests for the rebuild tool | — | ~2h |
| Update API spec (`docs/api/paths/financial.yaml`) for the new admin endpoint | — | ~½h |

**Test gates:**
- Integration: insert a known set of transactions on a fixture tenant, run the rebuild, assert the resulting ledger matches a hand-computed expected value
- Direct INSERT on ledger_entries as `app_user` fails with permission denied
- `make test-unit && make test-integration`

**Definition of Done:** No writer in the codebase touches `ledger_entries` directly; rebuild tool tested in dev.

**Owner:** `backend-api-architect`

---

### Phase 6 — Payment Center (Tier 2) — finish what's there

**Goal:** Make the existing `OwnerPaymentsView` actually record payments. Three sub-phases.

#### 6a. Real `calculateBatchSummary`

Replace the mock in `internal/modules/owner/application/services/payment_batch_service.go:246-252` with a real query over `rental.rent_payments` + `financial.owner_accounts` for the requested month/year. Returns true totals (collected rent, commission earned, expenses, net owed per owner).

Test: integration test seeds a tenant with known data, calls the summary, asserts totals.

**Effort:** ~0.5 day

#### 6b. Persisting `CreatePaymentBatch`

The service today builds an in-memory aggregate and never writes. Now it:
1. Inserts one row into `owner.owner_payments` per owner in the batch (table exists in schema; just unused)
2. **For each owner_payment, calls `TransactionService.CreateTransaction({category: owner_period_payout, source_type: "payment_batch", source_id: batch.ID, idempotency_key: "batch:<batch_id>:owner:<owner_id>"})`**
3. The projector derives the ledger entries
4. The batch tracks state (draft → approved → processed)

**Effort:** ~2-3 days. Depends on Phase 2 (TransactionService.Create + categories).

#### 6c. Ad-hoc action surfaces on `OwnerPaymentDashboard.vue`

Three new buttons + modals:
- **"Record Owner Payout"** — POSTs `/api/v1/accounts/owners/{id}/ledger/payouts` (handler exists post-Phase 4.4; sync-projection mode)
- **"Record Vendor Payment"** — NEW endpoint `POST /api/v1/payments/vendor` + backend service that calls `TransactionService.CreateTransaction({category: vendor_payment})`. Includes vendor selection, amount, reference, notes.
- **"Record Renter Refund"** — NEW endpoint `POST /api/v1/payments/renter-refund` + backend service that calls `TransactionService.CreateTransaction({category: renter_refund})`. Includes renter selection, amount, reason (security_deposit / overpayment / other), reference.

All three modals translated EN + FR. Use the existing pattern from `CreatePaymentBatchModal.vue`.

**Effort:** ~1-2 days (backend endpoints) + ~1 day (frontend modals + i18n).

#### Test gates for the whole phase

- Unit: each new backend endpoint
- Integration: end-to-end record-a-payout → see Transaction + LedgerEntry created
- Frontend: Vitest unit tests for the three modals; Playwright E2E for at least one full flow (e.g. record vendor payment)
- i18n verification: every new translation key present in both `en/` and `fr/` JSON files
- `make test-unit && make test-integration` + `cd frontend/maagi-ui && npm run test:unit`

**Definition of Done:** Payment Center records all three payment types correctly; financial summary shows real numbers; KCRA can use the UI to record a non-import disbursement.

**Owner:** P6a + P6b: `backend-api-architect`. P6c backend: `backend-api-architect`. P6c frontend: `vue-frontend-architect`.

---

### ~~Phase 7 — REMOVED (folded into P4.6 + P4.7)~~

The original P7 covered `LedgerService.PostRentPaymentDoubleEntry` (runtime renter payment) and `LedgerPostingService.PostToLedger` (renter-payment import). Both write directly to `financial.ledger_entries` today, so per the re-sequencing decision (revision history 2026-05-19) they are now **P4.6** and **P4.7**. P5 (lock-down) does not run until they're migrated — otherwise the revocation of direct `ledger_entries` INSERT privileges would break them.

---

## 6. Risks & Mitigations

| Risk | Likelihood | Impact | Mitigation |
|------|:--:|:--:|------------|
| Projector bug projects wrong ledger entries → silent data corruption | Low | High | Shadow mode in P4 catches mismatches; DLQ + alert catches projector failures; rebuild-from-transactions tool provides recovery (P5) |
| Eventual-consistency window confuses UI screens that read ledger immediately after a write | Medium | Low | Sync-projection mode for hot writes (§4.3); document the contract (UIs that need read-after-write consistency use sync mode) |
| Outbox throughput becomes a bottleneck under bulk-import load (~2300 events from one KCRA import) | Medium | Medium | Batch projection (§4.4); benchmark before P3 closes |
| DLQ work (Phase 0) slips → P3 can't safely proceed | Medium | Medium | P0 and P1 are independent; P1 ships standalone. P3 starts only when P0 is in dev. |
| Feature-flag complexity in P4 → operational confusion across tenants | Low | Medium | Flag matrix dashboard (per-tenant per-writer status); retire flags aggressively in P5 |
| KCRA tenant left in inconsistent state during a writer flip | Low | High | KCRA is always the LAST tenant flipped per writer (P4); manual verification before flip; rebuild tool standby |
| Existing tests for old writers break during cutover | High | Low | Each writer migration includes test updates in the same PR; shadow mode keeps old code path testable until retirement |

---

## 7. Pre-Implementation Checklist

| # | Item | Status | Owner / Notes |
|:-:|------|:------:|---------------|
| 1 | Plan approved | ☐ | Reviewer to approve before any agent is fanned out |
| 2 | Bug #467 (P0) staffing confirmed | ☐ | ~1.5d backend work; can ship in same sprint as P1 |
| 3 | KCRA snapshot of current ledger state taken (baseline for shadow-mode comparison in P4) | ☐ | Read-only `SELECT * FROM financial.ledger_entries WHERE tenant_id = '<kcra>'` dump |
| 4 | Test tenant available for shadow-mode verification | ☐ | KCRA copy or synthetic tenant with representative data |
| 5 | Grafana dashboard slot for DLQ panel + flag-matrix panel allocated | ☐ | Ops/SRE |
| 6 | Decision: which writers in P4 ship in which order (recommend `OwnerDisbursementImportProcessor` first since it's already on Transaction; then `SalesOfferService`; then the two ledger-only ones last) | ☐ | Confirm at plan approval |

---

## 8. Fan-out Strategy

Most phases are single-PR backend work. Where parallelization helps:

- **P0 + P1** can be different agents working concurrently (disjoint files; just merge in order: P0 first because P1 doesn't depend on it but they're easier to review separately)
- **P2** is sequential (foundation for everything)
- **P3** is sequential (one handler)
- **P4** sub-phases are sequential by recommendation (not by hard dependency) — each is a separate PR; one agent can do all five in sequence, OR parallelize 4.1 + 4.2 (both already-on-Transaction writers, low risk)
- **P5** is sequential
- **P6** can have THREE concurrent agents: P6a (one backend agent), P6b (a different backend agent), P6c-backend (a third) + P6c-frontend (`vue-frontend-architect`)
- **P7** is sequential and depends on P5

**Agent invocation pattern** (matches the established sprint cadence): dispatch each phase with a focused brief, await report, run test gates, update PROGRESS_TRACKER.md, then dispatch the next.

---

## 9. Definition of Done (whole programme)

- All ledger entries derived from Transactions; no service writes ledger directly
- DLQ visible + alertable for projector failures
- KCRA disbursement import + renter-payment import + runtime rent collection + runtime payouts all flow through the same `TransactionService → LedgerProjector` pipeline
- Payment Center records all three payment types (owner payout, vendor payment, renter refund) and persists them as Transactions
- Rebuild-from-transactions admin tool tested and documented
- `financial.transactions` is the single source of truth; `financial.ledger_entries` is provably derived from it
- All test suites green
- Frontend changes have EN + FR i18n coverage
- API specs at `docs/api/paths/*.yaml` updated for any new endpoints

---

## 10. Related

- Proposal: `docs/proposals/agency/bulk-import/legacy-migration/transactions-and-payment-center/README.md`
- DLQ proposal (Phase 0 source): `docs/proposals/bug-fixes/bug-467-outbox-dlq.md`
- Existing event-handler pattern reference: `internal/modules/financial/infrastructure/events/engagement_closed_handler.go`, `engagement_terminated_handler.go`
- Outbox infrastructure: `internal/shared/infrastructure/messaging/outbox/`
- API guidelines: `CLAUDE-API-GUIDELINES.md`
- Memory: `feedback_backend_error_codes_not_i18n`, `feedback_goose_migrations`, `feedback_api_snake_case`, `feedback_no_coauthor_footer`, `feedback_no_push_before_user_tests`
