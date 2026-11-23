# Owner Disbursement Import — `financial.transactions` schema gap, the Ledger vs. Transactions split, and the missing Payment Center

**Date:** 2026-05-19
**Status:** Discovery / proposal — review pending
**Scope:** Why every row of the KCRA owner-disbursement import (`/tmp/Paiement_Proprietaire_17-01-01_26-05-06.csv` → 2281 canonical rows) fails on submit with `pq: column "contract_id" of relation "transactions" does not exist`, what we learned about the live disbursement code paths, and the broader inconsistency between three places where disbursement-shaped data is being written (or supposed to be written).

## Revision History

| Date       | Change                                                                                          |
| ---------- | ----------------------------------------------------------------------------------------------- |
| 2026-05-19 | Initial document. Captures the import-time `contract_id` schema gap, the `payment_method` validator drift (`bank_deposit` rejected), the `financial.transactions`-as-central-view architecture (per agency owner), the side-by-side `LedgerEntry` read-view, the partial `OwnerAdvanceService` flow, and the missing Payment Center UI. Five findings, six recommended fixes — ranked. |
| 2026-05-19 | **Correction**: §4.3 was wrong — Payment Center DOES exist at `/financial/payments` → `OwnerPaymentsView.vue` → `OwnerPaymentDashboard.vue`. The grep missed it because it's mounted under `/financial/`, not `/payments/`, and the file is named `OwnerPaymentsView` not `PaymentCenterView`. New finding (§4.3-revised): the page IS wired but **doesn't actually record payments** — it renders a financial summary, the "Create Payment Batch" button calls a service whose `calculateBatchSummary` is explicitly a mock (`// Mock implementation - in real system, this would query actual data`), and NO code path from the Payment Center writes to `financial.transactions`, `ledger_entries`, or `owner.owner_payments`. The page is a stub-dashboard, not a working payment-recording surface. |
| 2026-05-19 | Clarification from the agency owner — "read-only" was a UX constraint (no direct-write UI button) not an architectural one. Transactions and Ledger are meant to **complement** each other: `Transaction` records the event, `LedgerEntry` is the double-entry projection. Rewrote §7 Tier 3 with two formal alternatives: **Alt A** (service-orchestrated synchronous dual-write — small refactor, strong consistency) and **Alt B** (event-driven projection with Ledger derived from Transactions — bigger refactor, rebuildable, requires the DLQ gap to be closed first). Added §7 sub-section comparing to the renter-payment write path (currently ledger-only via `PostRentPaymentDoubleEntry`) and documented the DLQ prerequisite (§B.4). |
| 2026-05-19 | §B.4 (DLQ prerequisite) replaced its inline MVP design with a reference to the existing **`docs/proposals/bug-fixes/bug-467-outbox-dlq.md`** proposal (already scoped, awaiting review). That proposal recommends a terminal-status column on `event_outbox` with admin endpoints + Prometheus alerting, ~11-12h backend PR. Also corrected the description of the gap: failed events are not "stuck forever" — they're **silently hard-deleted after 24h** by `CleanupFailedEvents` (`outbox/processor.go:280-302`), which is worse than the original framing. Sequencing for Alt B: Bug #467 ships first → Alt B can rely on the DLQ for safety. Surfaced the three open questions in Bug #467 that need answers if Alt B is approved (requeue semantics, discard reason field, tenant scoping). |
| 2026-05-19 | **Tier 3 Alt B formally selected.** All three Bug #467 open questions answered: Q1 requeue resets `published_attempts` to 0 + appends audit-note to `last_error`; Q2 discard requires non-empty `{reason}` payload (new columns `discard_reason`, `discarded_by`, `discarded_at`); Q3 phased tenant scoping (phase 1 platform-admin only, phase 2 tenant-scoped read-only). Bug #467 endpoints simplified — no `/admin` URL namespace (still gated by `system:admin` permission). §9 rewritten as a decisions table + sequencing diagram + "why Alt B over Alt A" rationale. Added new top-of-doc **Terminology** section formally distinguishing owner payout (the money movement) vs. owner disbursement (the period statement that triggers a payout) vs. owner advance (a forward payout against future collections — the only one that creates an owner liability instead of settling one). Added §11 **Future Work** for renter-payment alignment (extend Alt B to cover `PostRentPaymentDoubleEntry` and `LedgerPostingService` after owner-disbursement ships — eliminates the two parallel ledger-write implementations that caused multiple bugs this sprint). |

---

## Terminology — owner payout vs. disbursement vs. advance

Three terms get used interchangeably throughout the codebase and prior docs. They are **not** synonyms — and the disbursement-import work depends on distinguishing them.

| Concept | Trigger | What it is | Owner balance before → after | Schedule | Code surface today |
|---|---|---|---|---|---|
| **Owner Disbursement** | End of a collection period (typically monthly) | A **statement** computed by the agency: rent collected − commission − expenses = net amount owed to the owner. Bundles the calculation with the resulting payment. The KCRA legacy CSV (`Paiement_Proprietaire`) is exactly this — one row per (`idreleve` = statement id, `datereleve` = period). | Positive (rent has been collected on the owner's behalf) → Zero (or carries forward) | Recurring, period-end | `OwnerDisbursementImportProcessor` (legacy backfill), `owner_disbursement_query.go` (read), `PaymentBatchService` (intended but stub) |
| **Owner Payout** | The actual money movement | The **transfer of funds** from agency cash to the owner's bank. A payout is the money-movement leg of a disbursement OR of an advance — it's the *act of paying*, distinct from the *reason for paying*. | Positive → Zero | When the agency executes the wire / check / cash hand-off (typically bi-monthly at KCRA: 11th & 20th) | `OwnerAccountService.PostPayout` → `POST /accounts/owners/{id}/ledger/payouts` |
| **Owner Advance** | Ad-hoc, BEFORE rent is collected | A **forward-payment** the agency extends to an owner against future collections — effectively a short-term loan from the agency. Creates a recoupment obligation that's offset by subsequent rent collections. | Zero or positive → **Negative** (owner now owes the agency back) | One-off per request; recouped over future periods | `OwnerAdvanceService` (full state machine: draft → approved → disbursed → recouping → recouped) |

### How the three relate

```
                       ┌──── Disbursement (the statement) ───┐
                       │  - Computes net amount owed         │
                       │  - Recurring, period-end            │
                       │                                     │
                       │  Triggers ──┐                       │
                       └─────────────┼───────────────────────┘
                                     │
                                     ▼
                              ┌─── Payout (the money movement) ───┐
                              │  - Transfer of funds              │
                              │  - The "verb"                     │
                              └─────────────▲─────────────────────┘
                                            │
                                            │ Also triggered by
                                            │
                       ┌─── Advance (forward payment) ──┐
                       │  - One-off, future-rent loan   │
                       │  - Creates recoupment           │
                       └─────────────────────────────────┘
```

A Disbursement statement results in a Payout. An Advance also produces a Payout but is NOT a Disbursement (no period statement; creates a liability instead of settling one). Every Payout traces back to either a Disbursement or an Advance.

### Why the distinction matters for this proposal

- The KCRA import covers **Disbursements only** — period statements. `OwnerAdvanceService` is the only "Advance" path today.
- The Payment Center's "Create Payment Batch" feature is for **Payouts** — grouping multiple Disbursements' settle-payments into one bi-monthly batch.
- All three concepts converge on the same underlying primitive in the redesign (§7 Tier 3): each produces a `Transaction` row with a distinct `category` (`owner_period_payout`, `owner_advance`, etc.), and the Ledger projector derives the same paired debit/credit shape regardless of source.

---

## 1. Symptom

KCRA disbursement import (job `1f5c7d5f-b107-4fcd-a524-599214270a35`, 2281 records submitted):

```
"summary": { "failed_records": 2281, "successful_records": 0 }
```

Two distinct error patterns:

- **3 rows** (the rows whose `modepaiement = VERSEMENT SUR COMPTE`, which our mapping translates to `bank_deposit`):
  > `payment_method - payment_method must be one of: bank_transfer, cash, check, orange_money, wave, other`

- **2278 rows** (everything else):
  > `failed to create transaction: failed to create transaction: pq: column "contract_id" of relation "transactions" does not exist`

Both are backend defects, not data defects.

---

## 2. Finding 1 — `payment_method` validator drift

The financial domain enum at `internal/modules/financial/domain/payment.go:92-100` declares 9 payment methods:

```go
PaymentMethodCard, PaymentMethodBankTransfer, PaymentMethodBankDeposit,
PaymentMethodOrangeMoney, PaymentMethodWave, PaymentMethodMoovMoney,
PaymentMethodCrypto, PaymentMethodCash, PaymentMethodCheck
```

The owner-disbursement import processor at `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go:438` hardcodes a narrower 6-method allow-list:

```
"payment_method must be one of: bank_transfer, cash, check, orange_money, wave, other"
```

The processor rejects `bank_deposit`, `card`, `moov_money`, and `crypto`. The validator is out of sync with the domain.

**Fix:** derive the validator's allow-list from `domain.PaymentMethod` (or call a `domain.IsValidPaymentMethod(s)` predicate) so they can't drift again. Same pattern probably affects the renter-payment import validator and any other validator that lists payment methods.

---

## 3. Finding 2 — `financial.transactions` table is missing `contract_id`

The GORM model `internal/modules/financial/domain/transaction.go:41` declares the field:

```go
ContractID *sharedDomain.ID `json:"contract_id,omitempty" gorm:"type:uuid;index"`
```

But the live `financial.transactions` table has no such column (`\d financial.transactions` confirms: only `property_id`, `invoice_id`, `payment_id`, no `contract_id`). When the import calls `transactionRepo.Create(ctx, transaction)`, GORM generates an `INSERT INTO financial.transactions (..., contract_id, ...) VALUES (...)` and Postgres rejects with `42703`.

### What `contract_id` means

`ContractID` is the **legacy name for `lease_id`**. When the codebase separated finance from rentals, leases were called "contracts" and the financial module never got renamed. Confirmed at `payment_service.go:625`:

```go
s.renterAccountRepo.GetByLeaseID(ctx, *payment.ContractID, ...)
//                              ^ uses payment.ContractID as a lease ID
```

The same field appears on `Invoice`, `Payment`, `RecurringSchedule`, `Transaction`, `InvoiceCreatedEvent` — every one is "link this financial record to the lease it relates to". For owner-statement-level disbursements (which aggregate multiple leases over a period), the field is semantically nullable.

### Why it was never noticed

The Go model has the field. Migrations don't. No automated check caught the drift. The code paths that write to `financial.transactions` weren't exercised in production with a non-nil `ContractID` until this import — the live code paths either bypass `financial.transactions` entirely (see Finding 3) or set `ContractID = nil` (and even nil triggers `INSERT INTO ... (contract_id, ...)` in GORM, which still fails).

**Fix:** Goose migration adding the column:

```sql
ALTER TABLE financial.transactions ADD COLUMN IF NOT EXISTS contract_id UUID;
CREATE INDEX IF NOT EXISTS idx_transactions_contract_id
    ON financial.transactions(contract_id) WHERE contract_id IS NOT NULL;
```

(Plain SQL, no `DO $$` block — per memory `feedback_goose_migrations`. Rebuild the binary so the embedded migration runs on startup.)

**Follow-up:** consider whether to add a runtime schema-vs-model check at startup (compare GORM schema against `information_schema.columns`) to catch this class of drift early.

---

## 4. Finding 3 — Two parallel "transaction" code paths today

There are **two distinct write surfaces** for disbursement-shaped data in the current code base, with a third that's planned but missing.

### 4.1 `financial.transactions` (central source of truth)

Per the agency owner: **`financial.transactions` is the centralized, source-of-truth ledger**. Every financial movement should land here.

Current writers (`grep transactionRepo.Create`):

| File | What it writes |
|------|----------------|
| `internal/modules/financial/application/services/transaction_service.go:185` | The canonical CreateTransaction service entrypoint |
| `internal/modules/sales/application/services/sales_offer_service.go:233` | Sales-offer transactions |
| `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go:601` | Opening-balance row at import |
| `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go:810` | Disbursement row at import |

Read surface: `TransactionService` exposes `GetByID`, `GetByTenant`, `GetByProperty`, `GetByAgent`, `GetByClient`, `GetTransactionStats`, `GetUnpaidCommissions`. No HTTP handler currently uses these (the search returned no `TransactionHandler`), so the central transactions are written but not yet read via API.

### 4.2 `financial.ledger_entries` (intended as a read-only view for the agency)

Per the agency owner: **`LedgerEntry` was added later as an agency-facing read-only view**, not as a replacement for `Transaction`. The double-entry pairing (debit/credit) is purely for presentation in the agency's "Account Ledger" screens.

But in practice, the ledger is currently being WRITTEN to as if it were the source of truth, in two places:

1. **`OwnerAdvanceService.DisburseAdvance`** (`internal/modules/financial/application/services/owner_advance_service.go:200+`) — creates paired `LedgerEntry` rows (debit owner_account, credit agency cash) and links them via `WithSource("owner_advance_disbursement", advance.ID)`. **Does NOT touch `financial.transactions`.** The field name `OwnerAdvance.DisbursementTransactionID` is misleading: it stores a `LedgerEntry.ID`, not a `Transaction.ID`.

2. **Renter payment posting** — historical rent charges and payments land on `ledger_entries` via the `LedgerPostingService` (driven by the renter-payments import and the runtime payment recording flow). Same shape: write to ledger, not to transactions.

So the ledger is doing double duty: read-view for the agency UI (intended) AND write target for two key flows (unintended drift from the central-view model).

### 4.3 The Payment Center (exists but doesn't actually record payments)

Per the agency owner: **the Payment Center was supposed to be the agency's UI for recording payments to all counterparties** (owners, contractors, vendors) — i.e. the human-facing path that produces `Transaction` rows for ad-hoc disbursements outside of the import. It is mounted in the UI but **doesn't fulfil that purpose**.

#### What's actually there

- **Route**: `path: '/financial/payments'` → `name: 'owner-payments'` → `OwnerPaymentsView.vue` (`router/index.ts:1531-1535`). Nav links labeled "Payment Center" in `FinancialManagerNavigation.vue:13`, `FinancialEnhancedNavigation.vue:25`, `AdaptiveNavigation.vue:237` all resolve here. The "Financial Overview" page (`/financial`) also surfaces an "Owner Payments → Manage bi-monthly owner payments (11th & 20th)" tile that links to the same route.
- **Component**: `OwnerPaymentsView.vue` is a thin wrapper around `OwnerPaymentDashboard.vue` (≈700 lines).
- **What renders**: a "Financial Summary" header with month/year selectors + a "+ Create Payment Batch" button; KPI cards (Total Rent Collected, Total Commissions, Total Expenses, Net Revenue); Collection Performance gauges; "Owner Payments" status counts (Scheduled / Completed / Pending); Upcoming Schedule list; Quick Actions. Everything reads through `useOwnerFinancialStore.fetchFinancialDashboard()` → `OwnerPaymentService.getFinancialDashboard()`.

#### What it doesn't do

- **No flow records a payment** to anyone. The view is read-only. The only mutating action is "Create Payment Batch" → opens `CreatePaymentBatchModal` → `POST /api/v1/owner-payments/batches` → `PaymentBatchService.CreatePaymentBatch` (`internal/modules/owner/application/services/payment_batch_service.go:120`).
- **`PaymentBatchService` is explicitly a mock**. From the source at line 246-252:
  ```go
  func (s *PaymentBatchService) calculateBatchSummary(ctx context.Context, req CreatePaymentBatchRequest) (*PaymentBatchSummary, error) {
      // Mock implementation - in real system, this would query actual data
      return &PaymentBatchSummary{
          TotalOwners:     5,
          TotalProperties: 8,
          TotalRentCollected: domain.Money{
              Amount:   15000.00, ...
  ```
  Hardcoded numbers (5 owners, 8 properties, 15000.00 rent). Explains why every KCRA financial summary card on the live screenshot shows `0 F CFA` — the dashboard query reads real data (which is zero because nothing's been recorded yet), but the moment a batch is "created" the math comes from a hardcoded literal.
- **No persistence**. A `grep transactionRepo\|ledgerRepo\|ownerPaymentsRepo\|paymentRepo\|tx\.Create` on `payment_batch_service.go` returns **zero matches**. The service builds a `PaymentBatch` aggregate in memory, runs `calculateBatchSummary` (mock), and emits domain events via the unit-of-work, but no repository row gets inserted. The `owner.owner_payments` and `owner.payment_schedules` tables (which DO exist in the schema) are not written by this path.
- **`/accounts/owners/{id}/ledger/payouts`** (`account_handler.go:1513` → `OwnerAccountService.PostPayout`) does exist and does write — but only to `financial.ledger_entries` via `ledgerRepo.PostEntry`. It bypasses `financial.transactions` entirely. The Payment Center UI doesn't expose this endpoint either (no button on the dashboard surfaces "Record Payout" — only "Create Payment Batch").

#### Net effect

The Payment Center renders a dashboard that displays numbers but cannot create the rows those numbers would aggregate. The agency owner's expectation — "Payments are recorded via the Payment Center" (literally quoted in the `AccountDetailView.vue:96` comment) — is unmet. The only way to actually move money in the system today is:

1. **`OwnerAdvanceService.DisburseAdvance`** — internal service, no UI surface I could find, writes to `ledger_entries` only
2. **`OwnerAccountService.PostPayout`** — has an HTTP route but no UI button on the Payment Center; writes to `ledger_entries` only
3. **`OwnerDisbursementImportProcessor`** — bulk-import path, writes to `financial.transactions` (currently blocked by `contract_id` missing)
4. **`SalesOfferService`** — sales-only, writes to `financial.transactions`

So three of four working paths write to `ledger_entries` (the agency owner's stated read-only view); only sales and the broken import target the actual source-of-truth table. The Payment Center, which was designed to be the central write surface, doesn't write to anything.

### Where the three paths interact

```
                                ┌─────────────────────────────────┐
            ┌──────────────────▶│  financial.transactions         │
            │                   │  (central source of truth)      │
  Import    │                   │                                 │
  (KCRA)    │                   │  WRITERS:                       │
            │                   │   • TransactionService          │
            │  (BROKEN today    │   • Sales offers                │
            │   by missing      │   • Owner-disbursement import   │
            │   contract_id)    │     (this proposal's blocker)   │
            │                   │                                 │
            │                   │  READERS:                       │
            │                   │   • TransactionService only —   │
            │                   │     no HTTP exposure today      │
            │                   └─────────────────────────────────┘
            │                                  │
            │                                  │ (intended: derived
            │                                  │  read-view only)
            │                                  ▼
            │                   ┌─────────────────────────────────┐
            │                   │  financial.ledger_entries       │
            │                   │  (agency read-view)             │
            │                   │                                 │
            └──────────────────▶│  WRITERS (drift — these         │
  Owner advances ──────────────▶│  bypass financial.transactions):│
  (OwnerAdvanceService)         │   • OwnerAdvanceService         │
                                │   • LedgerPostingService        │
  Renter payments ─────────────▶│     (import + runtime)          │
  (LedgerPostingService)        │                                 │
                                │  READERS:                       │
                                │   • Agency UI account screens   │
                                │   • owner_disbursement_query    │
                                └─────────────────────────────────┘

  Payment Center  ──── (EXISTS at /financial/payments but writes NOTHING)
  (Vue UI)             - Dashboard renders financial summary (mostly zeros for KCRA)
                       - "Create Payment Batch" → PaymentBatchService (mock — no persistence)
                       - No path from the UI to PostOwnerPayout or to any disbursement write
```

The arrows that go to **only** the ledger (and not the central transactions table) are inconsistencies relative to the agency owner's stated model. Owner advances disbursed today never appear in `financial.transactions`. Historical rent posted from the renter-payments import also never appears there.

---

## 5. Finding 4 — `OwnerAdvanceService` doesn't cover the full disbursement use case

`OwnerAdvanceService` was introduced recently for a narrow case: an owner asks for a cash advance against future rents. It:

- Creates an `OwnerAdvance` record with principal + reason + state machine (draft → approved → disbursed → recouping → recouped)
- On disburse: writes paired `LedgerEntry` rows (debit owner, credit agency cash)
- Tracks recoupment as future rent collections offset the advance

It does NOT handle:

- **Period-end disbursements** — the case the KCRA import is trying to migrate. A statement-level payout aggregating one month's rent across all of an owner's properties.
- **Vendor / contractor payments** — there's no flow for paying maintenance contractors, insurance, etc.
- **Refunds to renters** — security deposit return, overpayment refunds.

In other words, OwnerAdvance is one column of the disbursement matrix. The Payment Center was meant to be the umbrella for all four (advance, period payout, vendor pay, refund). Until that exists, the only disbursement-shaped writers are: OwnerAdvanceService (one slice, ledger-only) and the import processor (writing to the central table that's broken).

---

## 6. Finding 5 — The import processor follows the right pattern, but is blocked

Given the agency owner's clarification (transactions = central source of truth, ledger = derived view), the import processor is architecturally CORRECT: it writes to `financial.transactions`. The fixes needed are:

1. The missing migration (Finding 2 — add `contract_id` column)
2. The payment-method validator alignment (Finding 1)
3. After both: re-run the import. The 2281 rows should land as Transaction records.

What WON'T happen, because of the drift in Finding 3, is automatic propagation to `ledger_entries` — the read-view won't reflect the imported disbursements unless either:

- (a) the import processor ALSO writes paired ledger entries, OR
- (b) a downstream projection / event handler hydrates ledger entries from new transaction rows

Today the read-view rebuilds for renter payments via direct ledger writes (LedgerPostingService); transactions written by sales offers also don't appear in the agency ledger view. So this is a pre-existing gap that the import will inherit.

---

## 7. Recommended Fixes — Ranked

### Tier 1 — Unblock the KCRA import (immediate, low-risk, ~1 day)

**F1. Goose migration adding `financial.transactions.contract_id`**

```sql
-- internal/infrastructure/database/migrations/2026MMDDHHMMSS_add_contract_id_to_transactions.sql

-- +goose Up
ALTER TABLE financial.transactions
    ADD COLUMN IF NOT EXISTS contract_id UUID;

CREATE INDEX IF NOT EXISTS idx_transactions_contract_id
    ON financial.transactions(contract_id) WHERE contract_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS financial.idx_transactions_contract_id;
ALTER TABLE financial.transactions DROP COLUMN IF EXISTS contract_id;
```

Plain SQL, no `DO $$`. Rebuild the binary; the embedded migration runs on startup. Adds the column the GORM model already expects. Backward-compatible (column is nullable).

**F2. Align the `payment_method` validator with the domain enum**

In `owner_disbursement_import_processor.go:430-440`: replace the hardcoded list with a call to `domain.IsValidPaymentMethod(s)` (add the predicate to the domain if not present). Apply the same pattern to:

- `renter_payment_import_processor.go` (likely the same drift)
- Any other handler that validates payment_method against a hand-typed list

**F3. Add a startup schema check** (defense-in-depth — small, optional)

After all migrations apply, run a per-model verification that compares each `gorm:"column:..."` tag to `information_schema.columns`. Log a structured warning on mismatch. Catches this class of drift early without aborting startup.

Estimated effort: F1 + F2 ≈ 1 dev-day with tests. F3 ≈ another day.

### Tier 2 — Make the existing Payment Center actually record payments (medium, ~1 week)

The page is wired and reachable; the gap is the write path. Three sub-items:

**F4a. Finish `PaymentBatchService.calculateBatchSummary`** — replace the hardcoded mock at `payment_batch_service.go:246-252` with the real query over `rental.rent_payments` + `financial.owner_accounts` for the requested month/year. Without this the batch numbers shown in the UI are fiction.

**F4b. Make `PaymentBatchService.CreatePaymentBatch` actually persist**

Today it builds an in-memory aggregate and emits events but doesn't write rows. It needs to:
1. Insert one row per owner-payment into `owner.owner_payments` (the table exists in schema; no writer today)
2. **Insert paired rows into `financial.transactions`** (the central source of truth) — currently the disbursement-import is the only path that targets this table, and it's broken (Tier 1)
3. (Optional, depending on Tier 3 decision) — also derive `financial.ledger_entries` for the agency read-view

This is the work that turns the Payment Center from a dashboard into a functional control surface.

**F4c. Add write-action surfaces on `OwnerPaymentDashboard.vue`**

Today the only mutating action is "Create Payment Batch" (for scheduled bi-monthly payouts). Add per-owner / per-vendor / per-renter ad-hoc action surfaces:
- "Record Owner Payout" — POSTs `/accounts/owners/{id}/ledger/payouts` (handler exists; just needs a button + modal)
- "Record Vendor Payment" — needs a new endpoint (`/payments/vendor`) backed by `TransactionService.CreateTransaction` with category=`vendor_payment`
- "Record Renter Refund" — same shape, category=`renter_refund`

The first surfaces an endpoint that's already implemented (`PostOwnerPayout`). The other two need backend work too — but the backend pattern is `TransactionService.CreateTransaction` with the right category enum, so it's small.

**Estimated effort**: F4a ~ 0.5 day, F4b ~ 2-3 days (depending on Tier 3 decision), F4c ~ 1-2 days. Total ≈ 1 week.

### Tier 3 — Redesign so Transactions and Ledger complement each other (larger, design-first)

**Clarified mental model (per agency owner):** The Ledger is "read-only" at the **UI** layer — agency staff can't write into it directly. Writes come from various sources (rent collections, advances, payouts, sales). `financial.transactions` is the centralized record of every financial movement; the Ledger is the double-entry projection used for agency-facing views. They **complement** each other — not alternatives. Today the codebase has drift in both directions, plus a third table (`financial.payments`) that holds payment-instrument records.

Two alternatives for a redesign. Pick one direction; both end up with every monetary movement producing one `Transaction` AND its paired `LedgerEntries`.

#### Alternative A — Service-orchestrated dual-write (synchronous)

A shared primitive that every financial writer delegates to. Inside one DB transaction it inserts the `Transaction` row + its derived paired `LedgerEntry` rows. Commits both atomically.

```go
// internal/modules/financial/application/services/financial_movement_service.go
func (s *FinancialMovementService) Record(ctx, m FinancialMovement) (*Result, error) {
    // single DB tx:
    //   1. INSERT financial.transactions  (the event)
    //   2. Derive paired LedgerEntry rows from m.Category
    //   3. INSERT financial.ledger_entries (debit + credit)
    //   4. COMMIT
}
```

Every existing writer migrates to call `Record(...)` instead of touching either table directly:

| Writer | Today | Alt A |
|---|---|---|
| `OwnerAdvanceService.DisburseAdvance` | ledger only | `Record({category: owner_advance, ...})` |
| `OwnerAccountService.PostPayout` (HTTP `/ledger/payouts`) | ledger only | `Record({category: owner_payout, ...})` |
| `LedgerService.PostRentPaymentDoubleEntry` (HTTP `/ledger/double-entry-payment` — the live renter-payment path) | ledger only | `Record({category: rent_collection, ...})` |
| `OwnerDisbursementImportProcessor` | transactions only (broken — Tier 1) | `Record({category: owner_period_payout, ...})` |
| `SalesOfferService` | transactions only | `Record({category: sales_commission, ...})` |
| `PaymentBatchService` (Payment Center) | nothing | `Record(...)` per owner in batch |
| New: vendor pay, renter refund | doesn't exist | `Record({category: vendor_payment / renter_refund, ...})` |

**Pros**
- Strong consistency — every Transaction has its LedgerEntries the moment it's visible (same DB tx). No race conditions for UIs that read both.
- Simple mental model: "to record a financial movement, call `Record`". One method.
- Incremental migration — refactor writers one at a time.
- No new infrastructure.
- Easy to test — pure function from `FinancialMovement` → `(Transaction, []LedgerEntry)`.

**Cons**
- Drift risk — a future service can still bypass the primitive and write directly. Mitigation: revoke direct INSERT/UPDATE privileges on both tables from the app role; only `FinancialMovementService` has them.
- Category enum becomes a contract — every new movement type touches the primitive. Known coupling point.
- No native rebuildability — if the ledger ever drifts (e.g. a future data-fix script mutates Transactions directly), there's no replay path.

#### Alternative B — Event-driven projection (Transactions as source of truth, Ledger as derived read model)  ⭐ recommended for long term

Transactions are the write model. The Ledger is a read-model projection rebuilt from `TransactionCreated` events.

```
[Writer]              [transactions table]              [outbox]                [ledger_entries table]
                              │                            │                            │
service.CreateTransaction ───▶│                            │                            │
                              ├─ INSERT transaction        │                            │
                              ├─ INSERT outbox row ────────▶                            │
                              └─ COMMIT                                                 │
                                                           │ (async)                    │
                                            LedgerProjector│ event handler              │
                                            subscribes to ◀┘                            │
                                            transaction.created                          │
                                            INSERT paired entries  ─────────────────────▶
```

Every writer creates a `Transaction` (and only a Transaction). The shared transactional outbox (`messaging.event_outbox`) emits `transaction.created` on commit. A new `LedgerProjector` event handler consumes the event, derives the paired `LedgerEntry` rows from the transaction's category, and inserts them in a separate DB transaction. Idempotent — primary key on `(transaction_id, leg_index)` makes re-delivery safe.

Pattern is identical to existing event handlers in the codebase:
- `EngagementClosedFinancialHandler` — subscribes to `engagement.closed`, mutates owner accounts
- `EngagementTerminatedOwnerAccountHandler` (Bug E follow-up) — same shape
- `TenantAgencyAccountProvisioningHandler` (Bug C) — subscribes to `tenant.created`, provisions agency accounts

All three use `inbox.ProcessIdempotent(...)` for idempotency. The Ledger projector would be the fourth handler of the same pattern, with the additional bonus that the projection IS the source of agency-visible read data.

##### B.1 What this implies for each writer

| Writer | Today | Alt B |
|---|---|---|
| `OwnerAdvanceService.DisburseAdvance` | writes ledger directly | writes `Transaction` (category=`owner_advance`), emits event, projector handles ledger |
| `OwnerAccountService.PostPayout` | writes ledger directly | writes `Transaction` (category=`owner_payout`), emits event, projector handles ledger |
| `LedgerService.PostRentPaymentDoubleEntry` | writes ledger directly | writes `Transaction` (category=`rent_collection`), emits event, projector handles ledger |
| `OwnerDisbursementImportProcessor` | writes `Transaction` only | unchanged write; projector adds ledger automatically |
| `SalesOfferService` | writes `Transaction` only | unchanged write; projector adds ledger automatically |
| `PaymentBatchService` (Payment Center) | writes nothing | writes one `Transaction` per owner in batch |

##### B.2 Bonus capability — rebuildability

A standalone admin job can replay the projection from scratch:

```sql
TRUNCATE financial.ledger_entries;
-- worker reads all transactions ordered by occurred_at,
-- runs each through the projector body, inserts paired entries
```

That capability doesn't exist today and is invaluable the first time a customer reports stale ledger entries from an old data-fix script. The ledger is provably derivable; if it disagrees with the transactions, the ledger is wrong.

##### B.3 Failure modes and what catches them

| Failure | Detection | Recovery |
|---|---|---|
| Writer crashes before commit | DB rollback — no Transaction, no event, no ledger | Retry the user's action |
| Writer commits, outbox publisher crashes | Outbox row stays `pending` — publisher picks it up on next tick | Automatic (outbox is durable) |
| Event delivered but projector fails permanently (bug, bad data) | Today: outbox marks event `failed`, retries indefinitely. **No DLQ exists.** | **Manual: SQL inspection of `event_outbox` for failed rows.** See §B.4 prerequisite. |
| Projector succeeds but in different tx → eventual consistency window | Sub-second typically; UIs reading both tables can see a Transaction without its LedgerEntries for a moment | Document the window; UIs that need synchronous consistency read from Transactions only (the Ledger is the projection — Transactions are the truth) |
| Two transactions race on same account, projector processes out of order | Possible — the projector projects each event independently | Add an `occurred_at`-ordered processing queue per account, OR accept that ordering of entries doesn't change balance correctness (debit/credit math is commutative). Recommend the latter — much simpler. |

##### B.4 Prerequisite — DLQ gap (already proposed as Bug #467)

The DLQ gap is already scoped in a dedicated proposal: **`docs/proposals/bug-fixes/bug-467-outbox-dlq.md`** (dated 2026-05-12). That proposal:

- Confirms the gap with hard evidence: `runCleanup` at `outbox/processor.go:280-302` calls `CleanupFailedEvents` which **hard-deletes any row with `published_attempts >= MaxRetries AND created_at < NOW() - 24h`**. The reporter's "stays forever" framing was actually wrong — the worse reality is **silent purge after 24h** with only an INFO log line.
- Recommends **Option A: terminal-status column on `event_outbox`** (add `status ∈ {pending, published, dead_letter, discarded}` + `dead_lettered_at`, 30-day retention on dead-letter rows, admin HTTP endpoints for list/inspect/requeue/discard, Prometheus gauge + Grafana alert). Rejects a separate DLQ table because the existing partial indexes already work as a DLQ index.
- Inventories the substantial scaffolding already in place: `published_attempts`, `last_error`, `GetFailedEvents` (no caller), `DeleteFailedEventsByIDs` (no caller), `idx_outbox_failed_attempts` partial index comment explicitly says "Helps identify events that exceeded max retries for DLQ processing".
- Estimates **~11-12 hours of backend work** (schema + 5 store methods + processor refactor + 5 admin endpoints + metrics + alert + runbook).

**Why this blocks Alt B specifically:**

The Ledger is the agency's authoritative read view. If a `TransactionCreated` event fails to project (projector bug, schema mismatch, transient DB outage that exhausts retries), today the projection silently drops and the agency dashboard misses entries — invisible until someone reconciles by hand. Today's other event handlers (`EngagementClosed`, `TenantProvisioning`) have the same theoretical exposure, but their failures cascade visibly (account status doesn't transition; tenant doesn't get accounts) — operators notice. A missing ledger entry on a single transaction has no such cascade.

The Ledger projector in Alt B raises this exposure from "rare edge case" to "production-critical" because it becomes the only writer of every agency-visible balance row. The existing 24h silent purge would mean any projector failure during an overnight period is unrecoverable by morning.

**Sequencing implication for the team:**

1. Bug #467's recommended Option A ships first (~11-12h backend PR — already scoped, awaiting review per its `Status: Proposal — awaiting review` header)
2. Alt B work begins, knowing it can rely on `status='dead_letter'` for safety: a failed `TransactionCreated` event lands in the DLQ visible to the admin API + Grafana alert, NOT silently purged
3. The Alt B projector adds itself to the same retry+DLQ machinery as the existing handlers — no new infrastructure needed

**Open questions in Bug #467 that need answers if Alt B is approved:**

- **Q1 — Requeue semantics**: reset `published_attempts` to 0, or preserve history? (Bug #467 recommends reset + audit-log in `last_error`.)
- **Q2 — Discard reason field**: should `POST /discard` require a `{reason}` payload? (Recommend yes; needed for audit when the projector dropped financial data.)
- **Q3 — Tenant scoping**: are dead-letter events platform-admin only, or can agency admins see their own tenant's stuck events? (Recommend phase 1 platform-only, phase 2 tenant-scoped read-only.)

These questions block Bug #467 from shipping. If Alt B is approved, get them answered as part of the same review cycle so the DLQ unblocks immediately.

##### B.5 Operational complexity ledger

| Capability | Alt A | Alt B (with DLQ) |
|---|---|---|
| Consistency | Strong (same DB tx) | Eventual (<1s typical, never seen >10s in our existing handlers) |
| Source-of-truth | Both tables, dual-written | Transactions definitive; Ledger provably derived |
| Rebuildability | None | Built-in (replay from transactions) |
| New writer ergonomics | Call `Record(movement)` | Insert Transaction, fire event |
| Failure handling | DB-transaction semantics | Outbox retry + DLQ + replay |
| Drift risk | Medium (writer can bypass primitive) | Low (revoke direct INSERT on ledger; only projector writes) |
| Operational complexity | Low | Medium (handler, retries, monitoring, DLQ) |
| Future projections (analytics, statements, tax) | Each consumes its own data | Each is just another event subscriber |
| Industry analogue | Conventional DDD application services | CQRS / event sourcing (lite) |
| Prerequisites | None | DLQ implementation |

#### How this compares to the renter-payment flow today

The renter-payment HTTP write path is a useful reference because it's the most-exercised live disbursement-shaped write in the codebase:

- `POST /api/v1/accounts/renters/{id}/ledger/double-entry-payment` → `LedgerService.PostRentPaymentDoubleEntry`
- Writes paired `LedgerEntry` rows (debit renter, credit owner net of commission, optionally credit agency commission revenue)
- **Does NOT write to `financial.transactions`** — same ledger-only pattern as `PostOwnerPayout`
- Has been the dominant write path since the ledger module landed

**Under Alt A**, this becomes `FinancialMovementService.Record({category: rent_collection, ...})` — same single-tx-dual-write semantics as everything else.

**Under Alt B**, this becomes `TransactionService.Create({category: rent_collection, ...})` — and the projector handles the ledger. The current `PostRentPaymentDoubleEntry` shape is essentially a hand-coded projector body; under Alt B, that body gets moved into the projector handler and re-used for both runtime renter-payments AND the legacy renter-payments import.

This is significant for the import work we just shipped: **both alternatives let the renter-payments import and runtime renter-payment recording share the same ledger-generation code**. Today they don't — `LedgerPostingService` (import) and `LedgerService.PostRentPaymentDoubleEntry` (runtime) have slightly different ledger shapes for the same conceptual event (rent payment posted). That divergence has caused multiple bugs this sprint (the KCRA commission application, the double-firing concerns) and will keep causing them until they converge.

#### F6. Rename `Transaction.ContractID` → `Transaction.LeaseID` (eventual cleanup, low priority)

The field exists on `Invoice`, `Payment`, `RecurringSchedule`, `Transaction`, `InvoiceCreatedEvent`. Renaming is a cross-cutting change with a migration. Worth doing on the next major financial-module refactor; not urgent.

---

## 8. Cross-cutting Issues to Watch

- **`OwnerAdvance.DisbursementTransactionID`** stores a `LedgerEntry.ID`, not a `Transaction.ID`. Misleading name. Either rename it (`DisbursementLedgerEntryID`) or — better, per the agency owner's model — make `OwnerAdvanceService` actually create a `Transaction` and reference its ID.
- **Sales-offer transactions** also land in `financial.transactions` but DON'T appear in the agency ledger view (no LedgerEntry projection). Same gap as the disbursement import will inherit until F5 lands.
- **Schema-vs-model drift detection** — this won't be the last time. F3 is cheap insurance.
- **Renter-payments import validator** is very likely to have the same `payment_method` hardcoded list as the disbursement one. Should be fixed in the same pass as F2.

---

## 9. Decisions

### Approved 2026-05-19

| Decision | Status | Notes |
|---|---|---|
| **Tier 1 (F1 + F2)** — unblock the KCRA import | Pending approval | ~1 day, low risk, no architectural dependencies |
| **Tier 2 (F4a-c)** — finish the Payment Center so it actually persists | Pending scheduling | Independent of Tier 3 — can ship before or after |
| **Tier 3 direction** | ✅ **Alt B selected** (event-driven projection) | See §7 Tier 3 B for full design |
| **Bug #467 (DLQ)** | ✅ Approved as prerequisite of Alt B | Independently useful — P2 even if Alt B is deferred |
| **Bug #467 Q1 — Requeue semantics** | ✅ Reset `published_attempts` to 0 + audit-log appended to `last_error` | The pragmatic default; preserves history in the audit field |
| **Bug #467 Q2 — Discard reason field** | ✅ Required `{reason}` payload | Stored in new `discard_reason TEXT NOT NULL` column + `discarded_by` + `discarded_at` |
| **Bug #467 Q3 — Tenant scoping** | ✅ Phased approach approved | Phase 1: platform-admin only; Phase 2: tenant-scoped read-only for agency admins (no requeue/discard) |
| **Bug #467 endpoint paths** | ✅ Drop `/admin` namespace | `/api/v1/outbox/dead-letter/...` (still gated by `system:admin` permission, no URL-level namespace) |

### Sequencing

```
       ┌──────────────────┐
       │  Tier 1 fixes    │  ≈1 day  (unblocks KCRA disbursement import immediately)
       │  (F1 + F2 + F3)  │
       └────────┬─────────┘
                │
                ├─────────────► ┌─────────────────────────────────────────┐
                │               │  Tier 2 — finish Payment Center        │  ≈1 week  (parallel; no Tier 3 dependency)
                │               │  (F4a calculateBatchSummary, F4b write,│
                │               │   F4c ad-hoc action surfaces)          │
                │               └─────────────────────────────────────────┘
                │
                ▼
       ┌──────────────────┐
       │  Bug #467 (DLQ)  │  ≈11-12h backend PR  (prerequisite of Alt B)
       │  Approved 2026-  │  • Terminal status column on event_outbox
       │  05-19           │  • Operator endpoints at /api/v1/outbox/...
       └────────┬─────────┘  • Grafana alert on dlq count
                │
                ▼
       ┌──────────────────┐
       │  Tier 3 Alt B    │  multi-week sequenced rollout
       │  Phase 1: build  │  - New TransactionService category enum
       │   LedgerProjector│  - LedgerProjector event handler
       │  Phase 2: migrate│  - Migrate writers one-at-a-time off direct
       │   writers        │    ledger writes onto TransactionService
       │  Phase 3: revoke │  - Revoke direct INSERT on ledger_entries
       │   ledger access  │    from app role
       └────────┬─────────┘
                │
                ▼
       ┌──────────────────┐
       │  Tier 4 — Future │  see §11 below
       │  work: renter-   │
       │  payments        │
       │  alignment       │
       └──────────────────┘
```

### Why Alt B over Alt A

- True single source of truth — Transactions are authoritative; the Ledger is provably derivable. Resolves the "which table is canonical" debate permanently.
- The ledger is **rebuildable** from transactions — invaluable for fixing past data bugs.
- Same handler pattern as the three existing production handlers (`EngagementClosed`, `EngagementTerminated`, `TenantProvisioning`) — no new infrastructure to learn or operate.
- Once landed, future projections (analytics, statements, tax reports) are just additional event subscribers. Cheap to add.
- The 1-day eventual-consistency window (sub-second in practice for the existing handlers) is acceptable for the financial-projection use case — UIs that need strong consistency read directly from `financial.transactions`.
- DLQ work (Bug #467) is independently valuable: today's silent purge of failed events is a real P2 even without Alt B.

The trade-off accepted: more moving parts (handler, retry, DLQ monitoring) and a larger migration of existing ledger-only writers (`OwnerAdvanceService`, `OwnerAccountService.PostPayout`, `LedgerService.PostRentPaymentDoubleEntry`) than Alt A would have required.
3. **Decide on Tier 3 direction (F5a vs F5b)** at proposal-review time — this is the bigger conversation about the read-view-vs-source-of-truth split. Doesn't need to land before the KCRA import goes through.

## 10. Related

**Backend**
- `scripts/legacy-migrate/examples/kcra/disbursements-mapping.json` — the canonical mapping for KCRA disbursements (works correctly today; output blocked by the backend issues above)
- `internal/modules/financial/domain/transaction.go:41` — the GORM model with the missing column
- `internal/modules/financial/application/services/owner_advance_service.go:200+` — the ledger-only advance path
- `internal/modules/financial/application/services/owner_account_service.go:424` — `PostPayout` (ledger-only; has HTTP endpoint, no UI button)
- `internal/modules/financial/presentation/handlers/account_handler.go:1513` — `PostOwnerPayout` handler (`/accounts/owners/{id}/ledger/payouts`)
- `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go:438,601,810` — the import call sites
- `internal/modules/owner/application/services/payment_batch_service.go:120,246` — Payment Center batch service (mock + no persistence)
- `internal/modules/owner/presentation/handlers/payment_batch_handler.go:41` — `POST /owner-payments/batches`

**Frontend**
- `frontend/maagi-ui/src/router/index.ts:1531-1535` — `/financial/payments` → `owner-payments` route
- `frontend/maagi-ui/src/features/financial/views/OwnerPaymentsView.vue` — Payment Center entry view (wrapper)
- `frontend/maagi-ui/src/features/financial/components/OwnerPaymentDashboard.vue` — actual dashboard (≈700 lines)
- `frontend/maagi-ui/src/features/financial/components/CreatePaymentBatchModal.vue` — batch creation modal
- `frontend/maagi-ui/src/stores/ownerFinancial.ts:146,160` — `fetchDashboardData`, `processPaymentBatch`
- `frontend/maagi-ui/src/features/financial/views/AccountDetailView.vue:96` — the inline comment that documents the intended design

**Docs**
- `docs/proposals/agency/bulk-import/legacy-migration/owner-disbursements-import.md` — the original owner-disbursement import design doc (pre-dates this investigation)
- `docs/proposals/bug-fixes/bug-467-outbox-dlq.md` — the DLQ proposal that Alt B (§7 Tier 3 B) requires as a prerequisite. Already drafted (Option A: terminal-status column on `event_outbox`), ~11-12h backend PR, awaiting review.

**Memory**
- `feedback_backend_error_codes_not_i18n`, `feedback_goose_migrations`, `feedback_api_snake_case` (apply to fix-implementation phase)

---

## 11. Future Work — Align Renter-Payment Recording with the Same Model

**Scope**: extend the Alt B redesign to cover live runtime renter-payment recording (currently `LedgerService.PostRentPaymentDoubleEntry`) AND the legacy renter-payments import (currently `LedgerPostingService`), so all rent-collection events flow through the same Transaction → Projector pipeline as owner disbursements.

**Trigger**: AFTER Tier 3 (Alt B) ships for owner disbursements. Do not start before — the projector pattern needs to be proven on the smaller surface first.

### Why this matters

The renter-payment write path is the **most-exercised live disbursement-shaped write** in the codebase. Today it's split into two parallel implementations:

| Write surface | Path | Output |
|---|---|---|
| Runtime UI | `POST /accounts/renters/{id}/ledger/double-entry-payment` → `LedgerService.PostRentPaymentDoubleEntry` | Paired ledger entries (renter debit + owner credit + optional agency commission credit) |
| Legacy import | `RenterPaymentImportProcessor` → `LedgerPostingService.PostToLedger` | Paired ledger entries (same shape, slightly different code path) |

Both write to `financial.ledger_entries` only — no `financial.transactions` row. The two implementations have **drifted in subtle ways** this sprint (commission application logic, double-firing concerns, missing `import_job_id` stamping in Bug discovered earlier). Every bug found in one had to be re-found and re-fixed in the other.

Under Alt B, both converge on:
- Writers create a `Transaction` row with `category = 'rent_collection'`
- The `LedgerProjector` (same handler the owner-disbursement work introduces) derives the paired LedgerEntries from the transaction
- Single code path, single source of truth, single bug surface

### What's in scope

1. **Live UI path** (`PostRentPaymentDoubleEntry`):
   - Change the implementation to write a `Transaction` and emit `transaction.created` (instead of writing the ledger directly)
   - The HTTP endpoint, request/response shape, validation — all unchanged. Only the internals.
   - The renter-account screen continues to read the same ledger entries; they now arrive from the projector instead of from a direct write.

2. **Legacy import path** (`LedgerPostingService.PostToLedger`):
   - Replace the direct ledger writes with `Transaction` writes (category `rent_collection`, with `source_type='import_job'` + `source_id=<job_id>` for traceability)
   - Auto-trigger logic (the `019ed4d7a` work) keeps the same shape — eligible job types fire the bulk posting at job end
   - Idempotency: the projector's `(transaction_id, leg_index)` PK guarantees re-delivery safety; the import's existing `ledger_status` field on `rent_payments` becomes the marker for "transaction was created" instead of "ledger was posted directly"

3. **Projector extension** — the `LedgerProjector` handler grows a new case for `category='rent_collection'`. Same handler-body shape as the owner-disbursement cases. New unit tests for the rent-collection projection (debit renter, credit owner net of commission, optionally credit agency commission revenue).

4. **Cleanup** — `LedgerService.PostRentPaymentDoubleEntry` and `LedgerPostingService.PostToLedger` both retire from "ledger writer" to "thin wrapper around `TransactionService.CreateTransaction`". The duplicate commission-application logic in the two services becomes ONE function in the projector.

### What's out of scope (yet)

- **`OwnerAdvanceService`** — already moves to the Alt B model as part of Tier 3 (it's in the writer migration table at §7 Tier 3 B.1). Not a separate effort.
- **`SalesOfferService`** — likewise covered by Tier 3.
- **`PaymentBatchService`** — covered by Tier 2 (F4b) for the persistence work, then naturally uses the Tier 3 pipeline once it exists.

### Estimated effort

- Refactor `PostRentPaymentDoubleEntry` to delegate to `TransactionService`: **0.5-1 day** (small surface; tests already exist)
- Refactor `LedgerPostingService.PostToLedger` to delegate to `TransactionService` for new posts: **1-2 days** (larger surface, more edge cases — commission resolution chain, opening-balance handling, source/import_job_id stamping)
- Extend the projector for `rent_collection` category + tests: **0.5 day**
- Retire the duplicate commission logic: **0.5 day** (consolidation, no behavior change)
- Integration test: end-to-end rent-payment via both UI and import, asserting Transactions written + Ledger projected: **1 day**

**Total: ~3-5 days backend work**, contingent on Alt B being fully landed first.

### Migration safety

Two ways to ship:

- **Big-bang**: switch both writers in one PR. Simple, but if the projector has a bug, runtime rent collection breaks.
- **Phased** (recommended): ship a feature flag (`use_transaction_projector_for_rent_collection`, default off). Both code paths exist. Operators flip the flag tenant-by-tenant, monitor the projection lag and DLQ, then remove the legacy path after a stable period.

Use the existing `configs/features/feature_flags.json` infrastructure.
