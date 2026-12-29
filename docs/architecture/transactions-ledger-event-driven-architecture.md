# Transactions ↔ Ledger Event-Driven Architecture

## Revision History

| Date | Version | Change |
|------|---------|--------|
| 2026-05-19 | 1.0 | Initial document. Covers P0–P6 of the Transactions↔Ledger redesign: DLQ implementation, Tier-1 import fixes, Alt B foundation, LedgerProjector, 20-writer migration, P5 lock-down, and Payment Center completion. |

---

## Table of Contents

1. [Executive Summary](#executive-summary)
2. [Context and Motivation](#context-and-motivation)
3. [Alternatives Considered](#alternatives-considered)
4. [Core Concepts](#core-concepts)
5. [Data Flow](#data-flow)
6. [Idempotency](#idempotency)
7. [The LedgerProjector](#the-ledgerprojector)
8. [Writers Reference Table](#writers-reference-table)
9. [DLQ Integration](#dlq-integration)
10. [Lock-Down (P5)](#lock-down-p5)
11. [Payment Center (P6)](#payment-center-p6)
12. [Feature Flags and Rollout](#feature-flags-and-rollout)
13. [Testing Strategy](#testing-strategy)
14. [File Reference](#file-reference)
15. [Future Work](#future-work)
16. [Cross-Reference](#cross-reference)

---

## Executive Summary

The financial module of MAAGI previously had two parallel, inconsistently maintained write surfaces for financial data: `financial.transactions` (declared as the source of truth) and `financial.ledger_entries` (intended as a read-model projection). In practice most writers targeted the ledger directly and bypassed transactions entirely, while the payment workflows that did write transactions never produced corresponding ledger entries. This created an unauditable gap, caused the KCRA disbursement import to fail, and made the agency ledger screens unreliable.

The redesign makes `financial.transactions` the authoritative write surface for every financial movement and makes `financial.ledger_entries` a derived, append-only projection produced by a single event handler — the `LedgerProjector`. The ledger is now provably derivable from transactions and can be rebuilt from scratch at any time.

```
+--------------------------------------------------+
|  WHAT CHANGED                                    |
|                                                  |
|  Before                                          |
|    Writers ──> ledger_entries (direct writes)    |
|    Writers ──> transactions (sometimes, broken)  |
|    No single source of truth                     |
|    No rebuild capability                         |
|    Silent event purge after 24h on failure       |
|                                                  |
|  After                                           |
|    Writers ──> transactions (always)             |
|    Projector ──> ledger_entries (derived only)   |
|    One source of truth: financial.transactions   |
|    Rebuild admin endpoint: POST /outbox/replay-  |
|      transactions-to-ledger                      |
|    DLQ: failed events retained 30d, visible via  |
|      admin API and Grafana alert                 |
+--------------------------------------------------+
```

---

## Context and Motivation

The KCRA disbursement import (2281 canonical rows) failed completely on submission in May 2026 with two distinct errors:

1. `pq: column "contract_id" of relation "transactions" does not exist` — the GORM model had declared the field but no migration had added the column.
2. `payment_method must be one of: bank_transfer, cash, check, ...` — the import processor's payment-method validator was hand-coded and had drifted from the domain enum.

Investigation of the root cause revealed a wider architecture problem:

- `financial.transactions` was the stated source of truth but had no migration for `contract_id`. No test exercised a non-nil `ContractID` in production before this import.
- Most financial writers — `OwnerAdvanceService.DisburseAdvance`, `OwnerAccountService.PostPayout`, `LedgerService.PostRentPaymentDoubleEntry`, and the renter-payment import — wrote directly to `financial.ledger_entries` without creating a transaction record. The ledger was effectively acting as a dual-purpose table: read-view for the agency UI and write target for the application.
- The Payment Center UI (`/financial/payments`) existed but could not record any payment. Its `PaymentBatchService.calculateBatchSummary` was a stub with hardcoded numbers.
- Failed outbox events were silently purged after 24 hours by `CleanupFailedEvents`, making any projection failure unrecoverable overnight.

The formal proposal documenting these findings and the two redesign alternatives is at `docs/proposals/agency/bulk-import/legacy-migration/transactions-and-payment-center/README.md`.

---

## Alternatives Considered

### Alternative A — Service-orchestrated dual-write (synchronous)

A shared `FinancialMovementService.Record(ctx, movement)` primitive that every writer delegates to. Inside one database transaction it inserts the `Transaction` row and derives and inserts the paired `LedgerEntry` rows. Both writes commit atomically.

**Advantages:** Strong consistency (both tables always agree). No new infrastructure. Incremental writer migration.

**Disadvantages:** No rebuildability — if the ledger drifts due to a data-fix script or a bug, there is no replay path. New writers can still bypass the primitive (drift risk). Future projections (analytics, tax reports) each need to consume raw data.

### Alternative B — Event-driven projection (selected)

`financial.transactions` is the write model. `financial.ledger_entries` is a read-model projection rebuilt from `TransactionCreated` events.

Every writer creates a `Transaction` (and only a Transaction). The transactional outbox emits `transaction.created` on commit. The `LedgerProjector` event handler consumes the event, derives the paired `LedgerEntry` rows from the transaction's `Category`, and inserts them in a separate database transaction.

**Advantages:**
- `financial.transactions` is the definitive source of truth. The ledger is provably derivable.
- The ledger is rebuildable: truncate and replay from transactions to recover from any data corruption.
- Same handler pattern as the existing production handlers (`EngagementTerminatedOwnerAccountHandler`, `TenantAgencyAccountProvisioningHandler`). No new infrastructure.
- Future projections are additional event subscribers, not schema changes.

**Trade-offs accepted:**
- Eventual consistency window (sub-second in practice) between transaction commit and ledger projection.
- More moving parts: handler, retries, DLQ monitoring.
- Larger migration of 20 existing ledger-only writers to the new pipeline.
- Prerequisite: the DLQ gap must be closed first (Bug #467), otherwise projector failures silently drop ledger entries.

**Why Alt B over Alt A:** The rebuildability argument is decisive. The first time a customer reports stale ledger entries from an old data-fix script, Alt B makes recovery trivial (replay); Alt A makes it manual. The DLQ work (Bug #467) is independently valuable regardless of which alternative is chosen.

---

## Core Concepts

### Transaction (source of truth)

A row in `financial.transactions` represents every financial movement in the system: a rent payment received, a payout disbursed to an owner, an advance, a vendor payment, a refund. It is the authoritative record. Nothing is ever deleted from this table.

Key fields added by the Alt B redesign:

| Field | Type | Purpose |
|-------|------|---------|
| `category` | `varchar(64)` | `FinancialMovementCategory` value; drives projector derivation |
| `source_type` | `varchar(64)` | Originating record type (e.g. `import_job`, `payment_batch`, `owner_advance`) |
| `source_id` | `uuid` | Originating record ID |
| `idempotency_key` | `text` | Caller-supplied dedup key; unique per tenant when non-null |
| `contract_id` | `uuid` | Lease reference (legacy name for `lease_id`); added by P1 migration |

Transient (not persisted, `gorm:"-"`):

| Field | Purpose |
|-------|---------|
| `DebitAccount` / `CreditAccount` | Routing hints for `manual_adjustment` category |
| `BearerType` / `HasVendor` | Routing hints for `vendor_payment` / `expense_accrual` categories |

These transient fields are set by writers before calling `ProjectInline` so the projector can select the correct multi-leg shape without re-querying the database.

### FinancialMovementCategory enum

The category determines which debit/credit legs the `LedgerProjector` derives. Defined in `internal/modules/financial/domain/movement_category.go`.

| Value | Constant | Description |
|-------|----------|-------------|
| `rent_collection` | `CategoryRentCollection` | Rent payment received from a renter (3-leg entry) |
| `owner_period_payout` | `CategoryOwnerPeriodPayout` | Monthly disbursement to a property owner |
| `owner_advance_disbursement` | `CategoryOwnerAdvanceDisburse` | Advance paid to owner against future rent |
| `owner_advance_recoupment` | `CategoryOwnerAdvanceRecoup` | Recovery of prior advance from rent proceeds |
| `agency_commission_earned` | `CategoryAgencyCommissionEarned` | Commission income earned by the agency |
| `vendor_payment` | `CategoryVendorPayment` | Payment to a maintenance vendor or contractor |
| `sales_commission` | `CategorySalesCommission` | Commission earned on a property sale |
| `renter_refund` | `CategoryRenterRefund` | Refund returned to a renter |
| `manual_adjustment` | `CategoryManualAdjustment` | Manually entered correction (requires `DebitAccount`/`CreditAccount`) |
| `unknown` | `CategoryUnknown` | Backfill default for pre-P2 rows; projector silently skips |

New categories require: (1) a new constant in `movement_category.go`, (2) a new `derive*` method in `ledger_projector.go`, and (3) a new case in `deriveLedgerEntries`.

### LedgerEntry (projection)

A row in `financial.ledger_entries` is a derived, append-only accounting line. Post-P5 lock-down, application code cannot insert, update, or delete ledger entries directly — only the `LedgerProjector` writes to this table. The `account-ledger-swad.md` document (see Cross-Reference) provides the full schema and entry-type definitions.

Two columns were added by the Alt B redesign:

| Column | Purpose |
|--------|---------|
| `transaction_id` | Links the entry to its source transaction (was already present for pre-existing double-entry linking; repurposed here as the projection key) |
| `leg_index` | Integer (0, 1, 2, ...) distinguishing the debit and credit legs of the same transaction |

The pair `(transaction_id, leg_index)` has a unique partial index (`uq_ledger_entries_transaction_leg`) excluding legacy rows where `transaction_id IS NULL`. This index is the DB-level idempotency guard — a re-delivered event that tries to insert the same leg is a silent no-op.

### TransactionCreatedEvent

The bridge between the write model and the projection. Emitted by `TransactionService.CreateTransaction` after the transaction row is committed. Subscribed to by `LedgerProjector`. Topic: `transaction.created`.

Payload carries the full transaction state so the projector never needs to re-query the database:

```
TransactionCreatedEvent {
    TransactionID    UUID
    TenantID         UUID
    Category         FinancialMovementCategory
    Amount           Money
    CommissionAmount Money        // non-zero only for rent_collection
    CommissionRate   float64      // audit/display only
    DebitAccount     string       // manual_adjustment hint
    CreditAccount    string       // manual_adjustment hint
    BearerType       string       // vendor_payment hint
    HasVendor        bool         // vendor_payment hint
    PropertyID       *UUID
    ContractID       *UUID
    SourceType       string
    SourceID         *UUID
    OccurredAt       time.Time
    Description      string
}
```

### Financial Movement terminology

Three related terms get confused in the codebase. The formal definitions:

| Term | Trigger | Balance effect | Code surface |
|------|---------|----------------|--------------|
| **Owner Disbursement** | End-of-period statement: rent collected minus commission equals net owed | Owner balance → zero | `OwnerDisbursementImportProcessor`; `PaymentBatchService` (P6) |
| **Owner Payout** | The actual money movement (wire, cash) from agency to owner | Owner balance → zero | `OwnerAccountService.PostPayout`; P4.4 |
| **Owner Advance** | Forward payment against future rent; creates recoupment obligation | Owner balance → negative (liability) | `OwnerAdvanceService`; P4.3 |

A Disbursement results in a Payout. An Advance also produces a Payout but is NOT a Disbursement. Both converge on the same `Transaction` write path, distinguished by category (`owner_period_payout` vs. `owner_advance_disbursement`).

---

## Data Flow

### Async path (default for non-UI writers)

Used by: disbursement import (P4.1), sales offers (P4.2), renter-payment import (P4.7).

```
+----------+    1. CreateTransaction    +-------------------+
|  Writer  | ─────────────────────────> | financial.        |
| (service)|                           | transactions      |
+----------+                           +-------------------+
     |                                          |
     |  2. INSERT event_outbox row              |
     |     (same DB tx as #1)                   |
     v                                          |
+---------------+   3. COMMIT                  |
|  event_outbox |                              |
|  (pending)    |                              |
+---------------+                              |
     |                                          |
     | 4. OutboxProcessor polls                 |
     |    publishes to NATS JetStream           |
     v                                          |
+-------------------+                          |
|  NATS JetStream   |                          |
|  transaction.     |                          |
|  created          |                          |
+-------------------+                          |
     |                                          |
     | 5. LedgerProjector.Handle()              |
     |    inbox.ProcessIdempotent()             |
     v                                          |
+-------------------+   6. INSERT entries      |
|  LedgerProjector  | ─────────────────────>   |
|  (derive + insert)| (separate DB tx)         |
+-------------------+                          |
     |                                          |
     v                                          |
+-------------------+                          |
|  financial.       |                          |
|  ledger_entries   |                          |
+-------------------+
```

The window between step 3 (commit) and step 6 (projection) is sub-second under normal conditions. UIs that require strong consistency read from `financial.transactions` directly; the ledger is a derived view for agency-facing screens.

### Sync path (UI-exposed writers)

Used by: owner payouts (P4.4), owner credit/debit (P4.4a/b), runtime rent collection (P4.6), renter settlement/refund (P4.10/P4.11), agency income/expense (P4.12/P4.13), ledger adjustments (P4.17), expense accrual/payment/void (P4.14/P4.15/P4.16).

These writers use `ProjectInline` instead of waiting for the async event. The transaction insert and the ledger projection share a single database transaction. There is no read-after-write delay for the UI caller.

```
+----------+
|  Writer  |
| (service)|
+----------+
     |
     | 1. database.RunInTransaction(...)
     |
     |   a. CreateTransactionInTx(ctx, tx, req)
     |      INSERT financial.transactions ───────> +-------------------+
     |      (within caller's tx)                   | financial.        |
     |      emits event via outbox in same tx       | transactions      |
     |                                              +-------------------+
     |
     |   b. Stamp transient hints on returned *Transaction
     |      (DebitAccount / CreditAccount / BearerType / HasVendor)
     |
     |   c. ledgerProjector.ProjectInline(ctx, tx, transaction)
     |      deriveLedgerEntries(...)
     |      insertEntries(ctx, tx, entries) ───────> +-------------------+
     |      (same tx — no separate commit)            | financial.        |
     |                                                | ledger_entries    |
     |                                                +-------------------+
     |
     |   d. Update account balance (OwnerAccount, RenterAccount, etc.)
     |      Save domain events to outbox
     |
     | 2. COMMIT  (transaction + ledger entries + balance update atomically)
     v
+----------+
| Response |
| returned |
+----------+

Note: when the async event handler fires later for the same transaction,
the (transaction_id, leg_index) unique index makes the insert a silent no-op.
```

### DLQ failure path

When the async `LedgerProjector.Handle` fails permanently (bug, schema mismatch, persistent DB outage):

```
+-------------------+
|  NATS JetStream   |
|  transaction.     |
|  created          |
+-------------------+
     |
     | Handle() called — projector errors
     |
     v
+-------------------+  attempt 1, 2, 3...
|  LedgerProjector  |  (MaxRetries configured per outbox processor)
|  error on every   |
|  attempt          |
+-------------------+
     |
     | After MaxRetries exhausted
     v
+-------------------+
|  OutboxProcessor  |
|  calls            |
|  PromoteToDeadLetter()
+-------------------+
     |
     v
+-------------------+
|  event_outbox     |
|  status =         |
|  'dead_letter'    |
|  dead_lettered_at |
|  last_error (msg) |
+-------------------+
     |
     +---> Prometheus gauge: nats_outbox_dead_letter_count > 0
     +---> Grafana alert fires (dlq_count > 0 for 5m)
     +---> Admin inspects via GET /api/v1/outbox/dead-letter/
     |
     | Operator decision:
     |
     +---> POST /api/v1/outbox/dead-letter/:id/requeue
     |     (resets published_attempts to 0, appends audit note to last_error)
     |     LedgerProjector retries cleanly after fix is deployed
     |
     +---> POST /api/v1/outbox/dead-letter/:id/discard
           (requires non-empty {reason}; stored in discard_reason + discarded_by + discarded_at)
           Use POST /api/v1/outbox/replay-transactions-to-ledger to rebuild
           the missed entry from the transaction record
```

Events in `dead_letter` status are retained for 30 days (production) before cleanup. They are never silently purged — the old `CleanupFailedEvents` path is now a no-op.

### Rebuild flow (P5 admin endpoint)

When the ledger drifts or after a batch of dead-letter events are discarded without requeue, an operator can replay all transactions through the projector:

```
+----------+    POST /api/v1/outbox/         +-------------------+
| Platform |    replay-transactions-to-ledger | LedgerRebuild     |
| Admin    | ───────────────────────────────> | Service           |
+----------+    (gated: system:admin)        +-------------------+
                                                      |
                                        1. Query all financial.transactions
                                           for tenant (optionally date-ranged)
                                           ordered by transaction_date ASC
                                                      |
                                        2. For each transaction:
                                           ProjectInline(ctx, tx, transaction)
                                           (within one DB tx per transaction)
                                                      |
                                        3. Unique index silently skips
                                           already-projected entries
                                                      |
                                        4. Return RebuildResult {
                                             processed, projected, skipped, errors
                                           }
                                                      v
                                             +-------------------+
                                             | financial.        |
                                             | ledger_entries    |
                                             | (now consistent   |
                                             |  with transactions)|
                                             +-------------------+
```

The rebuild is idempotent. Running it on an already-consistent ledger produces zero new rows (all skipped by the unique partial index). Running it after discarding dead-letter events fills in any missing projection.

---

## Idempotency

### DB-level guard

The unique partial index on `financial.ledger_entries`:

```sql
CREATE UNIQUE INDEX uq_ledger_entries_transaction_leg
    ON financial.ledger_entries(transaction_id, leg_index)
    WHERE transaction_id IS NOT NULL;
```

Any attempt to insert a `(transaction_id, leg_index)` pair that already exists is treated by the projector as a silent no-op (`isUniqueConstraintViolation` check in `insertEntries`). This means:

- If `ProjectInline` succeeds and the async event fires later for the same transaction, the second insert does nothing.
- If the async event is re-delivered by NATS (at-least-once delivery), the re-insert does nothing.
- If the rebuild endpoint processes a transaction that was already projected, it does nothing.

### Transaction-level guard (idempotency_key)

Writers that may retry (import processors, payment batch creation) pass an `IdempotencyKey` to `TransactionService.CreateTransaction`. The service checks for an existing row with the same `(tenant_id, idempotency_key)` before inserting:

```go
if req.IdempotencyKey != "" {
    existing, err := s.repo.GetByIdempotencyKey(ctx, tenantID, req.IdempotencyKey)
    if err == nil && existing != nil {
        // Return the existing transaction — no-op
        return existing, nil
    }
}
```

The unique partial index on `financial.transactions`:

```sql
CREATE UNIQUE INDEX uq_transactions_tenant_idempotency_key
    ON financial.transactions(tenant_id, idempotency_key)
    WHERE idempotency_key IS NOT NULL AND idempotency_key <> '';
```

### Key format conventions

| Writer | Format | Example |
|--------|--------|---------|
| Payment batch | `batch:<batchID>:owner:<ownerID>` | `batch:3f2a-...:owner:9c1b-...` |
| Renter-payment import | `import:<jobID>:<paymentID>` | `import:abc123:pay-456` |
| Owner disbursement import | `import:<jobID>:<rowIndex>` | `import:abc123:1` |

---

## The LedgerProjector

**File:** `internal/modules/financial/infrastructure/events/ledger_projector.go`

The `LedgerProjector` is the only service permitted to write to `financial.ledger_entries` after P5 lock-down. It subscribes to `transaction.created` (async) and exposes `ProjectInline(ctx, tx, transaction)` (sync).

### Handler wiring

```go
// GetEventType returns the NATS subject / outbox topic.
func (p *LedgerProjector) GetEventType() string { return "transaction.created" }

// GetHandlerName is the stable identifier for inbox deduplication.
func (p *LedgerProjector) GetHandlerName() string { return "LedgerProjector" }
```

Pattern mirrors `EngagementTerminatedOwnerAccountHandler` (inbox idempotency, then a tenant transaction):
1. Marshal event payload for `InboxStore`.
2. Wrap body in `inbox.ProcessIdempotent` for handler-level dedup.
3. Unmarshal `TransactionCreatedEvent` inside the idempotent body.
4. Run inside `database.RunInBackgroundRLSContext` with the event's `TenantID`.
5. Call `deriveLedgerEntries`, then `insertEntries`.

### The nine derive methods

| Method | Category | Legs | Notes |
|--------|----------|------|-------|
| `deriveOwnerPayout` | `owner_period_payout` | 2 | owner debit, agency cash credit |
| `deriveSalesCommission` | `sales_commission` | 2 | agency cash debit, commission revenue credit |
| `deriveOwnerAdvanceDisbursement` | `owner_advance_disbursement` | 2 | owner debit, agency cash credit |
| `deriveOwnerAdvanceRecoupment` | `owner_advance_recoupment` | 2 | agency cash debit, owner credit (reduces liability) |
| `deriveAgencyCommission` | `agency_commission_earned` | 2 | receivable debit, commission income credit |
| `deriveVendorPayment` | `vendor_payment` | 2–4 | bearer-aware; delegates to `inferExpenseAccrualLegs` or `inferExpenseVoidLegs` based on `BearerType` + `HasVendor` |
| `deriveRenterRefund` | `renter_refund` | 2 | agency cash debit, renter credit |
| `deriveManualAdjustment` | `manual_adjustment` | 2 | reads `DebitAccount`/`CreditAccount` from event; returns nil if either is missing |
| `deriveRentCollection` | `rent_collection` | 3 | renter debit, owner net credit, agency commission credit |

The `unknown` category is silently skipped with a Warn log. Unrecognised categories are also skipped with a Warn log. Neither is DLQ-worthy.

### Bearer-aware expense legs

The `vendor_payment` category must reproduce the legacy `PostExpenseAccrual`/`PostExpenseVoid` shape, which varies by who bears the expense and whether a vendor is involved:

`inferExpenseAccrualLegs(t)` — selects the leg shape based on `BearerType` ("owner", "agency", "renter") and `HasVendor` (whether a vendor account is the counterparty). Four shapes are supported:

| Bearer | Has Vendor | Leg 0 | Leg 1 |
|--------|-----------|-------|-------|
| owner | true | owner debit | vendor credit |
| owner | false | owner debit | agency expense credit |
| agency | true | agency expense debit | vendor credit |
| agency | false | agency expense debit | agency cash credit |

`inferExpenseVoidLegs(t)` — produces exact negations of the accrual legs. The void writer reads `bearer_type`/`has_vendor` from the original accrual transaction's `Metadata` JSONB field so the void shape always mirrors the accrual shape even when the two writes are far apart in time.

### Adding a new category

1. Add a constant to `ValidFinancialMovementCategories()` in `movement_category.go`.
2. Implement a `derive<CategoryName>(t TransactionCreatedEvent) []*LedgerEntry` method on `LedgerProjector`.
3. Add the new case to the `switch` in `deriveLedgerEntries`.
4. Add unit tests in `ledger_projector_test.go`.
5. Add a feature flag for the writer.
6. Implement the writer's `postXxxAltB` method.

---

## Writers Reference Table

All 20 writer sub-phases from P4. "Sync/Async" refers to the projection mode: sync writers call `ProjectInline` within the same DB transaction; async writers rely on the outbox/NATS path.

| # | Writer method | Category | Feature flag | Mode | File |
|---|---------------|----------|-------------|------|------|
| P4.1 | `OwnerDisbursementImportProcessor` | `owner_period_payout` | `use_alt_b_for_disbursement_import` | Async | `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go` |
| P4.2 | `SalesOfferService.CreateSalesOffer` | `sales_commission` | `use_alt_b_for_sales_offers` | Async | `internal/modules/sales/application/services/sales_offer_service.go` |
| P4.3 | `OwnerAdvanceService.DisburseAdvance` | `owner_advance_disbursement` | `use_alt_b_for_owner_advances` | Sync | `internal/modules/financial/application/services/owner_advance_service.go` |
| P4.4 | `OwnerAccountService.PostPayout` | `owner_period_payout` | `use_alt_b_for_owner_payouts` | Sync | `internal/modules/financial/application/services/owner_account_service.go` |
| P4.4a | `OwnerAccountService.PostCredit` | `manual_adjustment` | `use_alt_b_for_owner_account_credit` | Sync | `internal/modules/financial/application/services/owner_account_service.go` |
| P4.4b | `OwnerAccountService.PostDebit` | `manual_adjustment` | `use_alt_b_for_owner_account_debit` | Sync | `internal/modules/financial/application/services/owner_account_service.go` |
| P4.5 | `OwnerAdvance.DisbursementTransactionID` semantic fix | — | (folded into P4.3) | — | Same file as P4.3 |
| P4.6 | `LedgerService.PostRentPaymentDoubleEntry` (runtime) | `rent_collection` | `use_alt_b_for_rent_collection_runtime` | Sync | `internal/modules/financial/application/services/ledger_service.go` |
| P4.6 | `LedgerService.PostChargeToRenter` | `rent_collection` | `use_alt_b_for_post_charge_to_renter` | Sync | `internal/modules/financial/application/services/ledger_service.go` |
| P4.6 | `LedgerService.PostPaymentToRenter` | `rent_collection` | `use_alt_b_for_post_payment_to_renter` | Sync | `internal/modules/financial/application/services/ledger_service.go` |
| P4.6 | `LedgerService.PostChargeToOwner` | caller-determined | `use_alt_b_for_post_charge_to_owner` | Sync | `internal/modules/financial/application/services/ledger_service.go` |
| P4.6 | `LedgerService.PostPaymentToOwner` | `owner_period_payout` | `use_alt_b_for_post_payment_to_owner` | Sync | `internal/modules/financial/application/services/ledger_service.go` |
| P4.7 | `LedgerPostingService.PostToLedger` (import) | `rent_collection` | `use_alt_b_for_rent_collection_import` | Async | `internal/modules/financial/application/services/ledger_posting_service.go` |
| P4.10 | `RenterAccountService.ProcessSettlement` | `manual_adjustment` + `renter_refund` | `use_alt_b_for_renter_settlement` | Sync | `internal/modules/financial/application/services/renter_account_service.go` |
| P4.11 | `RenterAccountService.RecordRefund` | `renter_refund` | `use_alt_b_for_renter_refund` | Sync | `internal/modules/financial/application/services/renter_account_service.go` |
| P4.12 | `AgencyAccountService.PostIncome` | `agency_commission_earned` | `use_alt_b_for_agency_income` | Sync | `internal/modules/financial/application/services/agency_account_service.go` |
| P4.13 | `AgencyAccountService.PostExpense` | `vendor_payment` | `use_alt_b_for_agency_expense` | Sync | `internal/modules/financial/application/services/agency_account_service.go` |
| P4.14 | `LedgerService.PostExpenseAccrual` | `vendor_payment` | `use_alt_b_for_expense_accrual` | Sync | `internal/modules/financial/application/services/ledger_service_expense_alt_b.go` |
| P4.15 | `LedgerService.PostExpensePayment` | `vendor_payment` | `use_alt_b_for_expense_payment` | Sync | `internal/modules/financial/application/services/ledger_service_expense_alt_b.go` |
| P4.16 | `LedgerService.PostExpenseVoid` | `vendor_payment` | `use_alt_b_for_expense_void` | Sync | `internal/modules/financial/application/services/ledger_service_expense_alt_b.go` |
| P4.17 | `LedgerAdjustmentService.Post` | `manual_adjustment` | `use_alt_b_for_ledger_adjustment` | Sync | `internal/modules/financial/application/services/ledger_adjustment_service_alt_b.go` |

**Flag default:** all 20 flags default to `false` in `configs/features/feature_flags.json`. Operators flip them tenant-by-tenant. KCRA is always the last tenant flipped for any given writer.

**Shadow-mode:** When a flag is ON, the Alt-B writer executes. The legacy writer body is renamed (e.g. `postPayoutLegacy`) and no longer runs. Shadow reconciliation (comparing old and new ledger output before removing the legacy path) is an operator follow-up gate: "zero `shadow_mismatch_count` metric for three days before removing the OLD path".

---

## DLQ Integration

### Background — Bug #467

Before this redesign, failed outbox events were retried up to `MaxRetries` times. After exhausting retries the `CleanupFailedEvents` job hard-deleted them, producing only an INFO log line. Under Alt B, a failed `TransactionCreated` event means a missing ledger entry — invisible until someone reconciles by hand.

Bug #467 (proposal at `docs/proposals/bug-fixes/bug-467-outbox-dlq.md`) replaced the silent-purge path with a terminal-status column approach.

### Schema changes (P0 migration)

Migration `20260518000002_add_outbox_status_for_dlq.sql` added to `messaging.event_outbox`:

| Column | Type | Purpose |
|--------|------|---------|
| `status` | `varchar(20)` | `pending`, `published`, `dead_letter`, `discarded` |
| `dead_lettered_at` | `timestamptz` | When the event was promoted to dead_letter |
| `discard_reason` | `text NOT NULL DEFAULT ''` | Required reason when discarding |
| `discarded_by` | `uuid` | User who discarded |
| `discarded_at` | `timestamptz` | When discarded |

Partial index `idx_outbox_dead_letter` on `(status) WHERE status = 'dead_letter'` provides fast DLQ queries without scanning the full outbox table.

### Promotion

`OutboxProcessor.runCleanup` no longer deletes rows. When `published_attempts >= MaxRetries`, it calls `OutboxStore.PromoteToDeadLetter(eventID)`, which sets `status = 'dead_letter'` and records `dead_lettered_at`. The event is retained for 30 days (production default; 7 days dev default).

### Admin endpoints

All endpoints gated by `system:admin` permission (not URL-namespaced `/admin`):

| Method | Path | Purpose |
|--------|------|---------|
| `GET` | `/api/v1/outbox/dead-letter/` | List dead-letter events (paginated, filterable by tenant) |
| `GET` | `/api/v1/outbox/dead-letter/:id` | Get single dead-letter event details |
| `POST` | `/api/v1/outbox/dead-letter/:id/requeue` | Requeue: reset `published_attempts` to 0, append audit note to `last_error` |
| `POST` | `/api/v1/outbox/dead-letter/:id/discard` | Discard: requires non-empty `{reason}` body; sets `status = 'discarded'` |
| `GET` | `/api/v1/outbox/metrics` | DLQ count and status breakdown |

### Q1 — Requeue semantics

Requeue resets `published_attempts` to 0 and appends an audit note to `last_error` (preserves history). The event re-enters the normal publish cycle on the next outbox poll tick.

### Q2 — Discard reason

`POST /discard` requires a non-empty `{reason}` payload. The reason is stored in `discard_reason TEXT NOT NULL` (enforced at the application layer — the DB column accepts empty, but the endpoint rejects it). Required for audit when a financial event is permanently dropped.

### Q3 — Tenant scoping (phased)

Phase 1 (current): platform-admin only via `system:admin` permission. Phase 2 (future): tenant-scoped read-only access for agency admins so they can inspect their own tenant's stuck events without requeue/discard capability.

### Monitoring

`nats_outbox_dead_letter_count` Prometheus gauge is updated every 30 seconds by `deadLetterGaugeLoop`. A Grafana alert fires when the count is `> 0 for 5 minutes`. See `docs/operations/dlq-runbook.md` for the full investigation and recovery playbook.

---

## Lock-Down (P5)

### Principle

Once all P4 writers are migrated and their feature flags are flipped ON in production, the application role (`app_user`) should have no ability to write to `financial.ledger_entries` directly. Only the projector (operating as `app_user` in normal flow) writes via `INSERT` — but that INSERT is delegated through the projector's own GORM calls, which the application role still needs. The lock-down actually targets direct writes from any code path that was NOT the projector.

In practice, this is implemented by revoking `INSERT`, `UPDATE`, and `DELETE` on `financial.ledger_entries` from `app_user` at the PostgreSQL level. The projector's inserts continue to work because they execute as `app_user` but go through the projector service — the permission removal has no effect on the projector's own `INSERT` statements. What it prevents is any future code accidentally calling a direct `ledgerRepo.PostEntry()` method.

### Migration placement

The migration `20260520000001_revoke_app_user_ledger_writes.sql` is placed in `internal/infrastructure/database/migrations/manual/` — a subdirectory that is NOT scanned by the automatic Goose startup coordinator. It is applied manually by the operator after all P4 flags are confirmed stable for one week in production.

The runbook is at `docs/operations/p5-lockdown-runbook.md`.

```sql
-- migrations/manual/20260520000001_revoke_app_user_ledger_writes.sql
-- Apply ONLY after all P4 feature flags are ON in production and stable for >= 1 week.

REVOKE INSERT, UPDATE, DELETE ON financial.ledger_entries FROM app_user;
```

This is a staged approach because applying the revoke before all P4 flags are flipped ON would immediately break any writer still on the legacy path.

### Rebuild-from-transactions admin endpoint

`POST /api/v1/outbox/replay-transactions-to-ledger` (gated by `system:admin`) calls `LedgerRebuildService.RebuildForTenant(ctx, tenantID, opts)`:

- Queries all `financial.transactions` for the tenant, optionally filtered by `from_date` / `to_date`.
- Iterates in `transaction_date ASC` order.
- Calls `ProjectInline` per transaction in an individual DB transaction.
- Returns `RebuildResult { Processed, Projected, Skipped, Errors }`.

The `Skipped` count reflects entries already present (idempotent). `Errors` records individual failures with transaction IDs; the run continues rather than aborting on the first error.

Full OpenAPI specification: `docs/api/paths/admin.yaml`.

### P5.2 — Flag removal (operator follow-up)

After the P5 lock-down migration is applied and production is stable, a follow-up PR removes all 20 `use_alt_b_*` feature flags from `configs/features/feature_flags.json` and deletes the legacy code paths (renamed to `*Legacy` in P4). This is an operator-gated step, not included in the P5 code scope.

---

## Payment Center (P6)

The Payment Center (`/financial/payments`) existed before this redesign but could not record any payment. Its `PaymentBatchService.calculateBatchSummary` returned hardcoded stub numbers (5 owners, 8 properties, 15000.00 XOF). No code path from the UI wrote to `financial.transactions`, `financial.ledger_entries`, or `owner.owner_payments`.

P6 completed the Payment Center in three sub-phases.

### P6a — Real batch summary

`PaymentBatchService.calculateBatchSummary` was replaced with a real query over `rental.rent_payments` and `financial.owner_accounts` for the requested month/year. The KCRA financial summary cards now show live data.

### P6b — Persisting batch creation

`PaymentBatchService.CreatePaymentBatch` now:

1. Inserts one row per owner into `owner.owner_payments` (the table existed but had no writer).
2. For each owner payment, calls `TransactionService.CreateTransaction({ category: owner_period_payout, source_type: "payment_batch", source_id: batch.ID, idempotency_key: "batch:<batchID>:owner:<ownerID>" })`.
3. The `LedgerProjector` async path derives the ledger entries automatically — `CreatePaymentBatch` does not write to the ledger directly.
4. Implements a three-state batch state machine: `draft → approved → processed`.

The idempotency key `batch:<batchID>:owner:<ownerID>` ensures that a retry of the batch creation endpoint does not produce duplicate transactions for the same owner.

### P6c — Ad-hoc action surfaces

Two new backend endpoints under the `PaymentCenterHandler`:

| Method | Path | Category | Handler |
|--------|------|----------|---------|
| `POST` | `/api/v1/payments/vendor` | `vendor_payment` | `PaymentCenterHandler.RecordVendorPayment` |
| `POST` | `/api/v1/payments/renter-refund` | `renter_refund` | `PaymentCenterHandler.RecordRenterRefund` |

The existing `POST /api/v1/accounts/owners/:id/ledger/payouts` (P4.4 sync projection) is the backend for the "Record Owner Payout" action.

Three frontend modals added to `OwnerPaymentDashboard.vue`:

| Modal | Endpoint | Fields |
|-------|----------|--------|
| `RecordOwnerPayoutModal.vue` | `POST /accounts/owners/{id}/ledger/payouts` | Owner selector, amount, currency, notes |
| `RecordVendorPaymentModal.vue` | `POST /api/v1/payments/vendor` | Vendor selector, amount, currency, reference, notes |
| `RecordRenterRefundModal.vue` | `POST /api/v1/payments/renter-refund` | Renter selector, amount, currency, reason dropdown, reference, notes |

i18n keys for all three modals are in both `src/locales/enhanced/en/paymentCenter.json` and `src/locales/enhanced/fr/paymentCenter.json` (EN/FR parity enforced; auto-loaded via `import.meta.glob` in `enhancedI18n.ts`).

---

## Feature Flags and Rollout

### The 20 Alt-B flags

All 20 flags are in `configs/features/feature_flags.json`. All default to `false`. See the Writers Reference Table for the mapping between flag names and writer methods.

```json
{
  "use_alt_b_for_disbursement_import": false,
  "use_alt_b_for_sales_offers": false,
  "use_alt_b_for_owner_advances": false,
  "use_alt_b_for_owner_payouts": false,
  "use_alt_b_for_post_charge_to_renter": false,
  "use_alt_b_for_post_payment_to_renter": false,
  "use_alt_b_for_rent_collection_runtime": false,
  "use_alt_b_for_post_charge_to_owner": false,
  "use_alt_b_for_post_payment_to_owner": false,
  "use_alt_b_for_rent_collection_import": false,
  "use_alt_b_for_owner_account_credit": false,
  "use_alt_b_for_owner_account_debit": false,
  "use_alt_b_for_renter_settlement": false,
  "use_alt_b_for_renter_refund": false,
  "use_alt_b_for_agency_income": false,
  "use_alt_b_for_agency_expense": false,
  "use_alt_b_for_ledger_adjustment": false,
  "use_alt_b_for_expense_accrual": false,
  "use_alt_b_for_expense_payment": false,
  "use_alt_b_for_expense_void": false
}
```

### Shadow-mode pattern

The Alt-B dispatcher in each writer follows this pattern:

```go
func (s *OwnerAccountService) PostPayout(ctx context.Context, req PostPayoutRequest, ...) (*LedgerEntry, error) {
    if s.altBPipeline != nil && s.altBPipeline.Enabled {
        return s.postPayoutAltB(ctx, req, ...)
    }
    return s.postPayoutLegacy(ctx, req, ...)
}
```

When the flag is OFF, the legacy path (`postPayoutLegacy`) runs. When ON, the Alt-B path (`postPayoutAltB`) runs. Both paths exist in code until the operator-gated P5.2 removal.

The `shadow_mismatch_count` Prometheus metric is incremented when the Alt-B path produces a different ledger shape than the legacy path would have produced (reconciled via a side-by-side query). The gate for removing the legacy path is zero mismatches for three days on dev/staging before any production tenant flip.

### Tenant-by-tenant rollout order

Per the decision log: flip each flag in the following order:

1. Non-KCRA tenants (lower stakes, can absorb a mismatch)
2. KCRA is always the last tenant flipped for every writer

This ensures that if any writer has an edge-case mismatch, it is discovered on a lower-stakes tenant before affecting the production KCRA ledger.

### Operator-gated remove-OLD step

After one week of stable production operation with all flags ON, a follow-up PR (P5.2):
1. Removes all 20 `use_alt_b_*` entries from `feature_flags.json`.
2. Deletes all `*Legacy` method bodies.
3. Removes all `altBPipeline` setter wiring and interface definitions that are no longer needed.

---

## Testing Strategy

### Unit tests per derive method

`internal/modules/financial/infrastructure/events/ledger_projector_test.go` contains 32 test functions, one or more per category:

- Each test builds a `TransactionCreatedEvent` with a known amount and category.
- Calls `deriveLedgerEntries(event)`.
- Asserts: correct number of legs, correct `entry_type` per leg, correct `leg_index` values, correct `account_type` per leg, and that amounts sum correctly (debit legs + credit legs balance).

For `rent_collection`: tests cover zero-commission and non-zero-commission cases.
For `vendor_payment` (`deriveVendorPayment`): tests cover all four bearer × has-vendor combinations.
For `manual_adjustment`: tests verify that missing `DebitAccount` or `CreditAccount` returns nil (safe skip).

### Integration tests per writer wave

Each Alt-B writer sub-phase has at least one integration test in `internal/modules/financial/integration_tests/`:

| Test file | Writer(s) | Asserts |
|-----------|-----------|---------|
| `owner_advance_alt_b_test.go` | P4.3 (`DisburseAdvance`) | Transaction row created; `DisbursementTransactionID` is `Transaction.ID` (not `LedgerEntry.ID`); projector derives correct 2-leg shape |
| `post_payout_alt_b_test.go` | P4.4 (`PostPayout`) | Sync projection: ledger entries visible immediately after HTTP return (no async wait); flag-OFF path writes to ledger only (regression) |
| `wave5_renter_settlement_alt_b_test.go` | P4.10/P4.11 | Two transactions created per settlement (deductions + refund legs); ledger shape matches legacy |
| `wave5_agency_income_alt_b_test.go` | P4.12 | Agency income transaction and projection |
| `wave5_ledger_adjustment_alt_b_test.go` | P4.17 | Manual adjustment with explicit account hints |
| `wave6_expense_lifecycle_alt_b_test.go` | P4.14/P4.15/P4.16 | Full three-step lifecycle: accrual, payment, void; void reads `bearer_type`/`has_vendor` from accrual transaction metadata |

### Projector DLQ contract test

`internal/modules/financial/integration_tests/projector_dlq_test.go` (3 tests):

1. **Promotion test**: forced-failure subscriber exhausts `MaxRetries`; verifies event reaches `status = 'dead_letter'` with non-empty `last_error`.
2. **Atomicity test**: confirms that a failed projection leaves zero `ledger_entries` for that transaction (the projector's transaction is rolled back on error).
3. **Requeue test**: calls `RequeueFromDeadLetter`; verifies `published_attempts` resets to 0; a non-failing subscriber then processes the event and the ledger entry appears.

### Shadow mismatch metric

`shadow_mismatch_count` (Prometheus counter, label `writer`) is incremented when Alt-B and legacy produce different ledger entry counts or amounts for the same business event. A Grafana alert on `shadow_mismatch_count > 0` is the gate condition before any production tenant flag flip.

---

## File Reference

### Domain

| File | Purpose |
|------|---------|
| `internal/modules/financial/domain/transaction.go` | `Transaction` aggregate root; `TransactionStatus`, `CommissionStatus` enums; `NewTransaction` constructor; status machine |
| `internal/modules/financial/domain/movement_category.go` | `FinancialMovementCategory` enum; `ValidFinancialMovementCategories()`; `IsValidFinancialMovementCategory()` |
| `internal/modules/financial/domain/events.go` | `TransactionCreatedEvent` struct and constructor; all other financial domain events |

### Projector

| File | Purpose |
|------|---------|
| `internal/modules/financial/infrastructure/events/ledger_projector.go` | `LedgerProjector`: `Handle`, `ProjectInline`, `deriveLedgerEntries`, all 9 `derive*` methods, `inferExpenseAccrualLegs`, `inferExpenseVoidLegs`, `insertEntries` |

### Application services

| File | Purpose |
|------|---------|
| `internal/modules/financial/application/services/transaction_service.go` | `TransactionService.CreateTransaction` (idempotency guard, event emit); `CreateTransactionInTx` (used by sync-projection writers) |
| `internal/modules/financial/application/services/owner_account_service.go` | `PostPayout`, `PostCredit`, `PostDebit` with Alt-B dispatch; `postPayoutAltB`, `postCreditAltB`, `postDebitAltB` |
| `internal/modules/financial/application/services/renter_account_service_alt_b.go` | `processSettlementAltB`, `recordRefundAltB` |
| `internal/modules/financial/application/services/agency_account_service_alt_b.go` | `postIncomeAltB`, `postExpenseAltB` |
| `internal/modules/financial/application/services/ledger_service_expense_alt_b.go` | `postExpenseAccrualAltB`, `postExpensePaymentAltB`, `postExpenseVoidAltB` |
| `internal/modules/financial/application/services/ledger_adjustment_service_alt_b.go` | `postAltB` for `LedgerAdjustmentService` |
| `internal/modules/financial/application/services/ledger_rebuild_service.go` | `LedgerRebuildService.RebuildForTenant`; `RebuildResult` |
| `internal/modules/financial/application/services/payment_center_service.go` | `RecordVendorPayment`, `RecordRenterRefund` |

### Handlers

| File | Purpose |
|------|---------|
| `internal/modules/financial/presentation/handlers/admin_handler.go` | `POST /api/v1/outbox/replay-transactions-to-ledger` (platform-admin only) |
| `internal/modules/financial/presentation/handlers/payment_center_handler.go` | `POST /api/v1/payments/vendor`, `POST /api/v1/payments/renter-refund` |

### Migrations (automatic — embedded in binary)

| File | Phase | Purpose |
|------|-------|---------|
| `internal/infrastructure/database/migrations/20260518000001_add_contract_id_to_transactions.sql` | P1 | Adds `contract_id UUID` and partial index to `financial.transactions` (unblocks KCRA import) |
| `internal/infrastructure/database/migrations/20260518000002_add_outbox_status_for_dlq.sql` | P0 | Adds `status`, `dead_lettered_at`, `discard_reason`, `discarded_by`, `discarded_at` to `messaging.event_outbox`; partial index `idx_outbox_dead_letter` |
| `internal/infrastructure/database/migrations/20260519000001_add_alt_b_transaction_fields.sql` | P2 | Adds `category`, `source_type`, `source_id`, `idempotency_key` to `financial.transactions`; unique partial index `uq_transactions_tenant_idempotency_key` |
| `internal/infrastructure/database/migrations/20260519000002_add_projection_keys_to_ledger_entries.sql` | P3 | Adds `leg_index` to `financial.ledger_entries`; unique partial index `uq_ledger_entries_transaction_leg` on `(transaction_id, leg_index) WHERE transaction_id IS NOT NULL` |

### Migrations (manual — operator-gated, NOT auto-applied)

| File | Phase | Purpose |
|------|-------|---------|
| `internal/infrastructure/database/migrations/manual/20260520000001_revoke_app_user_ledger_writes.sql` | P5 | Revokes `INSERT, UPDATE, DELETE` on `financial.ledger_entries` from `app_user`; apply after all P4 flags stable for ≥1 week |

### Integration tests

| File | Coverage |
|------|---------|
| `internal/modules/financial/integration_tests/owner_advance_alt_b_test.go` | P4.3 owner advance disbursement |
| `internal/modules/financial/integration_tests/post_payout_alt_b_test.go` | P4.4 owner payout sync projection |
| `internal/modules/financial/integration_tests/wave5_renter_settlement_alt_b_test.go` | P4.10/P4.11 settlement and refund |
| `internal/modules/financial/integration_tests/wave5_agency_income_alt_b_test.go` | P4.12 agency income |
| `internal/modules/financial/integration_tests/wave5_ledger_adjustment_alt_b_test.go` | P4.17 ledger adjustment |
| `internal/modules/financial/integration_tests/wave6_expense_lifecycle_alt_b_test.go` | P4.14/P4.15/P4.16 expense lifecycle |
| `internal/modules/financial/integration_tests/projector_dlq_test.go` | DLQ contract (promotion, atomicity, requeue) |

### Frontend

| File | Purpose |
|------|---------|
| `frontend/maagi-ui/src/features/financial/components/RecordOwnerPayoutModal.vue` | P6c owner payout modal |
| `frontend/maagi-ui/src/features/financial/components/RecordVendorPaymentModal.vue` | P6c vendor payment modal |
| `frontend/maagi-ui/src/features/financial/components/RecordRenterRefundModal.vue` | P6c renter refund modal |
| `frontend/maagi-ui/src/locales/enhanced/en/paymentCenter.json` | English i18n keys for all three modals |
| `frontend/maagi-ui/src/locales/enhanced/fr/paymentCenter.json` | French i18n keys (parity with EN) |

### API specification

| File | Purpose |
|------|---------|
| `docs/api/paths/admin.yaml` | OpenAPI spec for `POST /outbox/replay-transactions-to-ledger`: request params, `RebuildResult` schema, error codes |

---

## Future Work

### P3.5 — Batch projection (deferred)

The original plan included a `ProcessBatch(ctx, events []DomainEvent)` method on `LedgerProjector` for bulk projection throughput. The outbox publisher uses single-event dispatch, which has proven sufficient for current load. `ProcessBatch` is not implemented. It should be revisited only if projection throughput becomes a bottleneck (monitor via `nats_outbox_consumer_lag` metric).

### Operator-gated steps still pending

The following items are confirmed complete in code but require human operator action before they take effect:

| Item | Gate | Action |
|------|------|--------|
| P1.8 — KCRA re-import smoke test | After binary rebuild + DB migration | Re-run the 2281-row disbursement import; confirm all rows succeed |
| P4.x — Shadow validation | Per-writer, per-tenant | Monitor `shadow_mismatch_count = 0` for ≥3 days on dev |
| P4.x — Tenant flag flip | Per-writer, per-tenant | Flip each `use_alt_b_*` flag in `feature_flags.json` (non-KCRA first, KCRA last) |
| P5.1 — Lock-down migration | After all P4 flags stable in prod ≥1 week | Apply `migrations/manual/20260520000001_revoke_app_user_ledger_writes.sql` manually |
| P5.2 — Flag removal | After P5.1 | Remove 20 flags and delete legacy code paths in a follow-up PR |
| P0.x — DLQ alert verification | After binary deploy | Confirm `nats_outbox_dead_letter_count` metric visible in Prometheus; fire a synthetic dead-letter event to confirm the Grafana alert triggers |

### Renter-payment runtime alignment (closed — folded into P4.6 + P4.7)

The original plan had a separate "P7" for aligning the live renter-payment recording path (`LedgerService.PostRentPaymentDoubleEntry`) and the renter-payment import (`LedgerPostingService.PostToLedger`) with the Alt B pipeline. This was moved forward to P4.6 and P4.7 to ensure all direct ledger writers were migrated before P5 lock-down. The separate P7 plan is closed — both writers are covered.

### Bug #467 Phase 2 — Tenant-scoped DLQ read access

Q3 from the Bug #467 proposal approved a phased approach. Phase 1 (current) is platform-admin only. Phase 2 extends dead-letter event visibility to agency admins for their own tenant's events, without requeue or discard capability. This is tracked in `docs/proposals/bug-fixes/bug-467-outbox-dlq.md` under open items.

---

## Cross-Reference

| Document | Relationship |
|----------|-------------|
| `docs/architecture/account-ledger-swad.md` | The ledger domain document this complements. Defines `LedgerEntry`, `RenterAccount`, `OwnerAccount`, `AgencyAccount` aggregates, their state machines, API endpoints, and migration history. The present document describes how ledger entries are created (via projection); the SWAD describes what they mean. |
| `docs/architecture/nats-event-driven-architecture.md` | Event-bus mechanics: JetStream streams, outbox/inbox patterns, event envelope structure, Prometheus metrics, distributed tracing. The `LedgerProjector` is a standard event handler within this infrastructure. |
| `docs/architecture/OUTBOX_TRANSACTIONAL_CONSISTENCY.md` | Detailed design of the transactional outbox pattern used to guarantee that `transaction.created` is always published after the transaction row commits, never before. The `LedgerProjector` relies on this guarantee. |
| `docs/proposals/agency/bulk-import/legacy-migration/transactions-and-payment-center/README.md` | The original proposal: root cause analysis of the KCRA disbursement import failure, the five findings, the two redesign alternatives (Alt A and Alt B), the formal decision log, and the sequencing diagram. The present document is the authoritative architecture description of what was built; the proposal is the record of why. |
| `docs/implementation/agency/bulk-import/legacy-migration/transactions-and-payment-center/PROGRESS_TRACKER.md` | Phase-by-phase delivery tracker: per-task status, actual effort vs. estimate, decision log, test gate results. The ground truth for what was shipped in each phase. |
| `docs/proposals/bug-fixes/bug-467-outbox-dlq.md` | The DLQ proposal (Bug #467): evidence of the silent-purge gap, Option A design (terminal-status column), endpoint specifications, Q1/Q2/Q3 open questions and their resolutions. This is the prerequisite that enabled Alt B to be safe for production-critical financial projections. |
| `docs/operations/dlq-runbook.md` | Operational runbook for the DLQ: how to investigate dead-letter events, when to requeue vs. discard, and how to use the rebuild endpoint to recover missing ledger entries after a discard. |
| `docs/operations/p5-lockdown-runbook.md` | Operational runbook for applying the P5 manual migration (revoking `app_user` write access on `financial.ledger_entries`): prerequisites, validation steps, rollback procedure. |
