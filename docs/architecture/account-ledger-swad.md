# Account Ledger Module - Design and Architecture Document

## Version 4.1 - October 2026

### Changelog

| Version | Date | Changes |
|---|---|---|
| 4.1 | October 2026 | **Owner balance cache fixed.** `owner_accounts.balance` is now a ledger-derived projection (`RecomputeOwnerBalanceFromLedger` = Σ owner legs), closing the v4.0 Known Divergence #1: the invoice-first `rent_income` legs were overwriting (not accumulating) because `applyRentCollectionSplit` read via a `GetByID` that ignored the ambient tx. `applyRentCollectionSplit` now uses `GetByIDForUpdate` + the post-insert recompute; an operator-run idempotent `reconcile-owner-balances` admin endpoint heals existing data (dev KCRA: cache now == ledger net +145.4M). |
| 4.0 | October 2026 | **Aligned to the implemented "Model B" trust accounting.** Documents the `agency_bucket` dimension (cash / commission / deposit_liability / renter_credit / other) that now separates client money from agency P&L on each agency ledger leg — superseding the per-`kind` agency-account rows. Replaced the triple-entry rent example with the live **invoice-first 4-leg flow** (renter −full, agency +full trust cash, owner +net rent income, agency +commission) and the real category vocabulary. Marked the SUM=0 `transaction_reconciliation` view **obsolete under Model B** (trust legs intentionally never net to zero per transaction) and documented the intended-but-unenforced `TrustImbalance` identity. Re-scored the 3.1 "Known Divergences" against current code/DB (most fixed/superseded via buckets) and recorded the one confirmed live defect: the **owner `owner_accounts.balance` cache double-counts the payout** (ledger +145.4M vs cache −268.6M for KCRA; reproduced deterministically by the 2026-10-18 clean re-import). Grounded against the KCRA dev tenant. |
| 3.1 | October 2026 | Added "Known Divergences & Latent Bugs (as of 2026-10)" under Double-Entry Accounting: documents the unbalanced `owner_period_payout` transaction, the agency commission/cash commingling, the missing rent cash-in leg, the gross-vs-net payout bug (fixed), and the mislabeled dashboard "Net Balance". Surfaced by the KCRA re-import reconciliation. (Re-scored in v4.0.) |
| 3.0 | April 2026 | Added Section 16: Read-Only Ledger Refactor (Phase 2b). Updated Architecture Overview diagram with VendorAccount, LedgerAdjustment, expense module consumers, and OCR sidecar. Integrated expense module ledger source types and vendor account type. |
| 2.0 | February 2026 | Added AgencyAccount aggregate, triple-entry commission, batch operations, agency account endpoints. |
| 1.0 | February 2026 | Initial version with RenterAccount, OwnerAccount, LedgerEntry, settlement workflow. |

### Table of Contents
1. [Executive Summary](#executive-summary)
2. [Architecture Overview](#architecture-overview)
3. [Domain Model](#domain-model)
4. [Double-Entry Accounting](#double-entry-accounting)
5. [Settlement Workflow](#settlement-workflow)
6. [Data Model Design](#data-model-design)
7. [API Design](#api-design)
8. [Application Services](#application-services)
9. [Event-Driven Integration](#event-driven-integration)
10. [Cross-Module Integration](#cross-module-integration)
11. [Frontend Architecture](#frontend-architecture)
12. [Security Architecture](#security-architecture)
13. [Testing Strategy](#testing-strategy)
14. [Migration Strategy](#migration-strategy)
15. [File Reference](#file-reference)
16. [Read-Only Ledger Refactor (Phase 2b)](#read-only-ledger-refactor-phase-2b)

---

## Executive Summary

The Account Ledger module is the financial backbone of the MAAGI real estate management system. It implements **account-per-role ledger accounting** — a pattern where every financial relationship (renter-to-agency, owner-to-agency) is modelled as a dedicated account with an immutable ledger of entries tracking every monetary event.

### Key Objectives
- Track running balances for renters (what they owe) and owners (what they are owed)
- Enforce double-entry integrity so that every rent payment produces a debit on one account and a credit on another
- Automate the settlement workflow when leases terminate (deductions, security deposit return, refund or collections)
- Provide an auditable, immutable financial history for compliance and reconciliation
- Support West African currency defaults (XOF) with multi-currency extensibility

### Business Value
Before this module, the system tracked invoices and payments as isolated records. There was no running balance per renter or per owner, no formal settlement process at lease termination, and no double-entry link between the renter's payment and the owner's income. The account ledger solves all three problems with a unified, consistent data model.

### Design Decision
This architecture was chosen from the proposal documented in `docs/proposals/agency/leases/terminated-lease-outstanding-balance.md` (Alternative 2: Account-per-Role Ledger). It was preferred over Alternative 1 (extending existing invoices) because it cleanly separates the accounting concern from invoice generation and supports the double-entry pattern required for agency commission deductions.

---

## Architecture Overview

### System Architecture

```mermaid
graph TB
    subgraph "Frontend Layer"
        A[Vue.js Account UI] --> B[Accounts List View]
        A --> C[Account Detail View]
        A --> D[Ledger Timeline]
        A --> E[Settlement Actions]
    end

    subgraph "API Gateway"
        F[JWT Authentication] --> G[Tenant Context Middleware]
        G --> H[Data Access Middleware]
        H --> I[Gin Router]
    end

    subgraph "Application Layer"
        J[RenterAccountService]
        K[OwnerAccountService]
        L[LedgerService]
        M2[AgencyAccountService]
        ES[ExpenseService]
        OAS[OwnerAdvanceService]
        L --> J
        L --> K
        ES --> L
        OAS --> L
    end

    subgraph "Domain Layer"
        M[RenterAccount Aggregate]
        N[OwnerAccount Aggregate]
        O[LedgerEntry Entity]
        P[Domain Events]
        Q2[AgencyAccount Aggregate]
        VA2[VendorAccount Aggregate]
        LA2[LedgerAdjustment Aggregate]
        M --> O
        N --> O
        Q2 --> O
        VA2 --> O
        LA2 --> O
    end

    subgraph "Infrastructure Layer"
        Q[RenterAccount Repository] --> R[(financial.renter_accounts)]
        S[OwnerAccount Repository] --> T[(financial.owner_accounts)]
        U[Ledger Repository] --> V[(financial.ledger_entries)]
        AA2[AgencyAccount Repository] --> AB2[(financial.agency_accounts)]
        W[Outbox Store] --> X[NATS JetStream]
    end

    subgraph "External Services"
        OCR_SIDECAR[OCR Sidecar]
    end

    subgraph "Cross-Module"
        Y[rental.leases]
        Z[property.properties]
        AA[owner.owners]
        BB[engagement.engagements]
    end

    I --> J
    I --> K
    I --> L
    J --> Q
    K --> S
    L --> U
    J --> W
    K --> W
```

### Module Boundaries

| Layer | Renter Accounts | Owner Accounts | Ledger |
|-------|----------------|----------------|--------|
| **Domain** | `RenterAccount` aggregate root | `OwnerAccount` aggregate root | `LedgerEntry` immutable entity |
| **Application** | `RenterAccountService` | `OwnerAccountService` | `LedgerService` |
| **Infrastructure** | `RenterAccountRepository` | `OwnerAccountRepository` | `LedgerRepository` |
| **Presentation** | Unified `AccountHandler` | Unified `AccountHandler` | Unified `AccountHandler` |
| **Database** | `financial.renter_accounts` | `financial.owner_accounts` | `financial.ledger_entries` |

### Key Design Principles
- **Immutable ledger**: `LedgerEntry` records are never updated or deleted after creation
- **Running balance**: Each entry stores the balance *after* that entry, enabling point-in-time balance queries without re-summing
- **Double-entry linking**: Entries created by the same business event share a `TransactionID` and reference each other via `CounterpartyAccountID`
- **Transactional consistency**: All balance updates and ledger posts happen within a single database transaction, with domain events saved to the outbox in the same transaction

---

## Domain Model

### RenterAccount Aggregate Root

Tracks what a renter owes (or is owed) for a specific lease. **One account per renter per lease.** Opened when the lease activates, closed when the balance settles after termination.

```go
type RenterAccount struct {
    AggregateRoot                           // ID, TenantID, Version, CreatedAt, ...

    // Identity
    RenterID, RenterName, RenterEmail, RenterPhone

    // Lease context
    LeaseID, PropertyID, UnitID, OwnerID, EngagementID

    // Financial state
    Status              RenterAccountStatus // State machine (8 states)
    Balance             Money               // Positive = renter owes agency
    Currency            string              // Default: XOF
    SecurityDepositHeld Money               // Held by agency

    // Settlement
    SettlementDueDate   *time.Time          // 30 days from exit inventory
    SettlementInvoiceID *ID                 // Optional link to invoice

    // Lifecycle
    OpenedAt, ClosedAt
}
```

#### Renter Account State Machine

```mermaid
stateDiagram-v2
    [*] --> current : Lease activates
    current --> in_arrears : Balance becomes positive
    in_arrears --> current : Renter catches up
    current --> settling : Lease terminated
    in_arrears --> settling : Lease terminated
    settling --> awaiting_payment : Settlement done, renter owes
    settling --> awaiting_refund : Settlement done, agency owes
    settling --> settled : Zero balance
    awaiting_payment --> settled : Renter paid
    awaiting_payment --> in_collections : Escalated
    awaiting_payment --> written_off : Debt forgiven
    awaiting_refund --> settled : Refund issued
    in_collections --> settled : Eventually paid
    in_collections --> written_off : Debt forgiven
    settled --> [*]
    written_off --> [*]
```

**Status definitions:**

| Status | Meaning | Terminal? |
|--------|---------|-----------|
| `current` | Active lease, balance zero or credit | No |
| `in_arrears` | Active lease, renter owes money | No |
| `settling` | Lease terminated, settlement in progress | No |
| `awaiting_payment` | Settlement done, renter owes money | No |
| `awaiting_refund` | Settlement done, agency owes refund | No |
| `in_collections` | Escalated to legal/collections | No |
| `settled` | Zero balance, account closed | Yes |
| `written_off` | Debt forgiven | Yes |

#### Key Domain Methods

| Method | Purpose |
|--------|---------|
| `UpdateBalance(newBalance)` | Sets balance after ledger entry is posted |
| `CheckArrearsStatus()` | Auto-transitions between `current` and `in_arrears` based on balance sign |
| `InitiateSettlement(dueDate)` | Moves to `settling`, sets 30-day deadline |
| `CompleteSettlement()` | Routes to `awaiting_payment`, `awaiting_refund`, or `settled` based on balance |
| `WriteOff(approvedBy, reason)` | Forgives outstanding balance |
| `EscalateToCollections(reason)` | Marks for legal action |
| `Close()` | Closes account (only if balance is zero) |

### OwnerAccount Aggregate Root

Tracks what the agency owes an owner. **One account per owner** (spans all their properties). Opened when the owner is onboarded, rarely closed.

```go
type OwnerAccount struct {
    AggregateRoot

    // Identity
    OwnerID, OwnerName, OwnerEmail, OwnerPhone

    // Financial state
    Status         OwnerAccountStatus // State machine (6 states)
    Balance        Money              // Positive = agency owes owner
    Currency       string             // Default: XOF

    // Commission (denormalized from owner for fast access)
    CommissionType string             // percentage, fixed, tiered
    CommissionRate float64            // e.g. 10.00

    // Payment
    PaymentScheduleID, PrimaryBankAccountID
    TaxManagement  string             // owner, agency, exempt

    // Tracking
    LastStatementID *ID
    LastPayoutDate  *time.Time

    // Lifecycle
    OpenedAt, ClosedAt
}
```

#### Owner Account State Machine

```mermaid
stateDiagram-v2
    [*] --> active : Owner onboarded
    active --> pending_payout : Balance accumulated
    active --> suspended : Admin action
    active --> closed : Relationship ended
    pending_payout --> payout_processing : Payment wave triggered
    pending_payout --> active : Balance cleared (adjustment)
    pending_payout --> suspended : Admin action
    payout_processing --> active : Payout completed
    payout_processing --> overpaid : Payout exceeded balance
    overpaid --> active : Next collection covers overpayment
    suspended --> active : Reinstated
    suspended --> closed : Relationship ended
    closed --> [*]
```

**Status definitions:**

| Status | Meaning | Terminal? |
|--------|---------|-----------|
| `active` | Normal operating state | No |
| `pending_payout` | Balance accumulated, awaiting payment wave | No |
| `payout_processing` | Payment wave in progress | No |
| `overpaid` | Owner was paid more than earned | No |
| `suspended` | Temporarily frozen by admin | No |
| `closed` | Relationship ended | Yes |

### AgencyAccount Aggregate Root

Tracks the agency's own financial account. **One account per tenant** (shared across all properties and engagements). Opened automatically on first use, rarely closed.

```go
type AgencyAccount struct {
    AggregateRoot

    // Identity
    Name        string             // e.g. "MAAGI Demo Company Account"

    // Financial state
    Status      AgencyAccountStatus // active | suspended | closed
    Balance     Money              // Net balance (income - expenses)
    Currency    string             // Default: XOF

    // Fiscal tracking
    FiscalYearStart int            // Month number (1-12)

    // Lifecycle
    OpenedAt, ClosedAt
}
```

#### Agency Account Operations

The agency account supports two primary entry types:

| Operation | Entry Type | Effect | Usage |
|-----------|------------|--------|-------|
| **PostIncome** | credit | Increases balance | Commission revenue, service fees |
| **PostExpense** | debit | Decreases balance | Office costs, marketing, operational expenses |

**Status definitions:**

| Status | Meaning | Terminal? |
|--------|---------|-----------|
| `active` | Normal operating state | No |
| `suspended` | Temporarily frozen by admin | No |
| `closed` | Account closed (rare) | Yes |

#### Key Domain Methods

| Method | Purpose |
|--------|---------|
| `GetOrCreateAccount(tenantID)` | Auto-creates agency account if none exists (UNIQUE constraint on tenant_id) |
| `PostIncome(amount, category, description)` | Records income entry |
| `PostExpense(amount, category, description)` | Records expense entry |
| `UpdateBalance(newBalance)` | Sets balance after ledger entry is posted |

#### Model B: one account, five buckets (current)

The single agency account per tenant is no longer read as one net figure. Each
agency **ledger leg** carries an `agency_bucket` (`domain/agency_bucket.go`) that
separates **client money** (trust cash, deposit liabilities, renter credit held)
from **agency P&L** (commission + fees − opex). This replaced the earlier
per-`kind` `agency_accounts` rows (`commission_revenue` / `cash` /
`deposit_liability`) — in practice a tenant now keeps a single
`agency_accounts` row (e.g. KCRA: `kind='commission_revenue'`), and the
cash/commission/deposit split is a **bucket projection over the ledger**, not
separate rows.

`AgencyAccountService.GetStats` surfaces the buckets separately — notably
**`NetBalance`** (the `commission` bucket: the agency's actual P&L) vs
**`TrustCash`** (the `cash` bucket: client money held) — so owner-payout cash
movements no longer pollute the reported "Net Balance". `AgencyBalances`
(`agency_bucket.go`) also defines a `TrustImbalance` identity
(`cash − (owner payables + deposit_liability + renter_credit + other + commission)`),
the intended Model-B reconciliation check — but note it is **not currently
enforced anywhere in runtime code** (see Reconciliation).

### LedgerEntry Entity

An immutable line in the unified ledger. All account types share the same `LedgerEntry` schema. One business event may create entries on multiple accounts (double-entry), linked by `TransactionID` and `CounterpartyAccountID`.

```go
type LedgerEntry struct {
    AggregateRoot

    // Account reference
    AccountID   ID
    AccountType AccountType     // renter | owner | agency | vendor

    // Model B trust bucket — set ONLY on agency legs (NULL otherwise). Separates
    // client money from agency P&L on the single agency account:
    //   cash | commission | deposit_liability | renter_credit | other
    // See domain/agency_bucket.go. DB CHECK: chk_ledger_entries_agency_bucket.
    AgencyBucket *AgencyBucket

    // Entry details
    EntryType   LedgerEntryType // charge | payment | credit | debit | refund | write_off
    Category    string          // live set, e.g. "renter_charge", "renter_payment",
                                 // "rent_income", "owner_period_payout",
                                 // "commission_income", "fee_revenue",
                                 // "trust_cash_in", "credit_application",
                                 // "deposit_held", "overpayment_cash_held",
                                 // "renter_credit_held"
    Description string
    Amount      Money           // Signed: positive adds to balance, negative reduces it
    Balance     Money           // Running balance AFTER this entry

    // Double-entry link
    CounterpartyAccountID   *ID
    CounterpartyAccountType *AccountType

    // Source reference (links to originating record)
    SourceType  string          // e.g. "invoice", "payment", "lease"
    SourceID    *ID

    // Transaction grouping
    TransactionID ID            // All entries from the same event share this

    // Context
    PropertyID   *ID
    EngagementID *ID

    // Timestamps
    OccurredAt time.Time        // When the financial event happened
    PostedAt   time.Time        // When recorded in the ledger
    PostedBy   ID
}
```

**Entry types:**

| Type | Direction | Usage |
|------|-----------|-------|
| `charge` | Increases debt | Rent due, fees, settlement deductions |
| `payment` | Reduces debt | Rent payment received, owner payout |
| `credit` | Positive adjustment | Security deposit return, rent income to owner |
| `debit` | Negative adjustment | Commission deduction from owner |
| `refund` | Refund issued | Security deposit refund to renter |
| `write_off` | Debt forgiven | Bad debt write-off |

#### Builder Pattern

```go
entry := NewLedgerEntry(accountID, AccountTypeRenter, LedgerEntryTypePayment, ...)
entry.WithCounterparty(ownerAccountID, AccountTypeOwner)  // Double-entry link
entry.WithSource("invoice", invoiceID)                     // Originating record
entry.WithProperty(propertyID)                             // Property context
entry.WithEngagement(engagementID)                         // Engagement context
entry.WithNotes("Additional details")
```

### Balance Sign Conventions

| Account | Positive balance | Negative balance |
|---------|-----------------|------------------|
| **Renter** | Renter owes agency | Agency owes renter (credit/deposit) |
| **Owner** | Agency owes owner | Owner owes agency (overpayment recovery) |
| **Agency** | — balance is read **per bucket**, not as one figure (see below) | — |
| **Vendor** | Agency owes vendor | — |

**Agency is read per `agency_bucket`, not as a single balance** (Model B):

| Bucket | Meaning | Sign |
|--------|---------|------|
| `commission` | Agency P&L — commission + fee revenue minus opex (the "Net Balance") | + = earned |
| `cash` | Client trust cash held — gross rent collected (`trust_cash_in`) + overpayments, minus owner payouts | + = cash on hand |
| `deposit_liability` | Security deposits held on behalf of renters | + = owed back |
| `renter_credit` | Standing renter credit held | + = owed back |
| `other` | Residual | — |

> **`owner_accounts.balance` is a ledger-derived projection (v4.1).** It is
> recomputed as `Σ`(owner ledger legs) on each owner posting, so it always equals
> the owner ledger. (Before v4.1 the invoice-first rent path overwrote rather than
> accumulated it — see Known Divergences #1, now fixed; drifted data is healed via
> the `reconcile-owner-balances` admin endpoint.) The ledger remains authoritative.

---

## Double-Entry Accounting

The most critical operation in the ledger is the **double-entry rent payment**, which atomically updates both the renter and owner accounts in a single database transaction.

### Rent Payment Flow

When a rent payment of 500,000 XOF is received with a 10% commission:

```mermaid
sequenceDiagram
    participant API as API Handler
    participant LS as LedgerService
    participant DB as PostgreSQL (Transaction)
    participant RA as RenterAccount
    participant OA as OwnerAccount
    participant LR as LedgerRepository

    API->>LS: PostRentPaymentDoubleEntry(req)
    LS->>DB: BEGIN TRANSACTION
    LS->>RA: Load renter account
    LS->>OA: Load owner account
    Note over LS: Commission = 500,000 x 10% = 50,000
    Note over LS: Owner credit = 500,000 - 50,000 = 450,000
    Note over LS: Generate shared TransactionID

    LS->>LR: Create renter entry (payment, -500,000)
    Note over LR: Entry.CounterpartyAccountID = ownerAccountID
    LS->>LR: Create owner entry (credit, +450,000)
    Note over LR: Entry.CounterpartyAccountID = renterAccountID
    LS->>LR: PostEntries([renterEntry, ownerEntry])

    LS->>RA: UpdateBalance(newBalance)
    LS->>RA: CheckArrearsStatus()
    LS->>OA: UpdateBalance(newBalance)

    LS->>DB: Save events to outbox
    LS->>DB: COMMIT
```

> **The mermaid above shows the LEGACY schedule-mode double-entry
> (`PostRentPaymentDoubleEntry`).** It still exists for schedule leases, but the
> go-forward path is **invoice-first** (`billing_mode='invoice'`), which posts a
> different, richer set of legs via `InvoiceLedgerPoster.applyAllocation` — see
> below. The branch name `feat/deprecate-rent-payments-writes` reflects the
> retirement of the legacy write path.

**Current (invoice-first) rent collection — 4 legs** for a 500,000 XOF clearing
payment at 10% commission (`invoice_ledger_poster.go` → `PostPaymentToRenter` /
`PostAgencyCashIn` / `PostRentCollectionSplit`):

| Leg | Account | `agency_bucket` | Category | Type | Amount |
|-----|---------|-----------------|----------|------|--------|
| 1 | Renter | — | `renter_payment` | payment | **−500,000** (full cash) |
| 2 | Agency | `cash` | `trust_cash_in` | credit | **+500,000** (GROSS cash into trust) |
| 3 | Owner | — | `rent_income` | credit | **+450,000** (rent − commission) |
| 4 | Agency | `commission` | `commission_income` | credit | **+50,000** (commission, only if > 0) |

If the allocation includes non-rent items, `postItemTypeRecognitionForAllocation`
adds further agency legs — `deposit_held` (bucket `deposit_liability`) and/or
`fee_revenue` (bucket `commission`). So the agency now receives **both** a gross
cash-in leg (trust) **and** a commission leg — it is no longer "commission only"
(this fixes the former "missing cash-in leg" divergence). Note these legs do
**not** sum to zero per transaction — that is intentional under Model B (see
Reconciliation).

### Reconciliation

> **⚠ The per-transaction `SUM = 0` view below is OBSOLETE under Model B.** It was
> valid when every transaction was a closed renter↔owner(↔agency-commission)
> double/triple entry. Model B's trust legs intentionally break per-transaction
> zero-sum: rent collection posts a one-sided gross `trust_cash_in` (+500k with no
> matching −500k leg on that transaction), and `owner_period_payout` posts two
> same-direction legs (owner −X and agency-cash −X). Live result: **all 9,639 KCRA
> transactions are flagged `unbalanced`** — the check no longer carries signal.
>
> The intended replacement is the **trust-balance identity**, not per-transaction
> zero-sum: across the whole tenant, `agency cash bucket` must equal
> `Σ owner payables + deposit_liability + renter_credit + other + commission`.
> `AgencyBalances.TrustImbalance` (`domain/agency_bucket.go`) computes exactly this
> — but it is **defined and not yet called/enforced anywhere in runtime code**. So
> today there is *no* active ledger invariant; this is a gap to wire.

The database still includes the legacy reconciliation view (retained for history):

```sql
CREATE OR REPLACE VIEW financial.transaction_reconciliation AS
SELECT
    transaction_id,
    tenant_id,
    COUNT(*) AS entry_count,
    SUM((amount->>'amount')::NUMERIC) AS net_amount,
    CASE
        WHEN SUM((amount->>'amount')::NUMERIC) = 0 THEN 'balanced'
        ELSE 'unbalanced'
    END AS status,
    MIN(posted_at) AS first_posted_at
FROM financial.ledger_entries
GROUP BY transaction_id, tenant_id;
```

The `LedgerService.GetUnbalancedTransactions()` method exposes unbalanced transactions for operational monitoring.

### Commission & trust recognition (Model B)

The legacy "triple-entry" (renter −500k / owner +450k / agency-commission +50k,
all on one zero-sum transaction) is **superseded** by the invoice-first 4-leg
flow documented under *Rent Payment Flow* above. The agency now receives a gross
`trust_cash_in` leg (bucket `cash`) **and** a `commission_income` leg (bucket
`commission`), so commission revenue and client cash are recorded distinctly on
the single agency account via `agency_bucket` — rather than a single +50k
commission leg. Commission is still skipped when 0. The transaction is **not**
zero-sum (see Reconciliation).

### Known Divergences & Latent Bugs (re-scored 2026-10-18)

The v3.1 list below was written before Model B's `agency_bucket` work landed. It
has been **re-scored against current code + the clean 2026-10-18 KCRA re-import**.
Most items are now fixed or superseded. Item #1 (the owner balance cache) was
the one confirmed live defect — **now FIXED** (owner balance is a ledger-derived
projection).

1. **FIXED (v4.1) — `owner_accounts.balance` drifted from the owner ledger.**
   The cache was not a faithful projection: KCRA `Σ owner ledger legs =
   +145,451,797` vs `Σ owner_accounts.balance = −268,585,727` (gap −414M),
   reproduced deterministically by the clean 2026-10-18 re-import.
   **Root cause (pinned — NOT the "doubled payout" it resembled):** the
   invoice-first owner `rent_income` legs did not accumulate.
   `applyRentCollectionSplit` read the owner account via
   `ownerAccountRepo.GetByID`, which runs its own `RunInTenantTx` and **ignores
   the ambient `txCtx`**; during a bulk invoice-first import (one whole-job tx
   across many `PostRentCollectionSplit` calls) every `rent_income` leg read a
   stale ~0 balance and **overwrote** rather than accumulated. Only the last
   rent_income survived; payouts/credit-apps then accumulated from that wrong
   base, so the drift ≈ −Σpayout (hence the doubled-payout *appearance*). The
   per-leg `balance` running column shows it plainly: each rent_income leg's
   running balance equals its own amount. (The separate inline+async
   same-transaction double was already guarded in `ledger_projector_pgx.go`,
   commit `40e42c159` — a *different* defect.)
   **Fix:** `owner_accounts.balance` is now a **ledger-derived projection**.
   `applyRentCollectionSplit` reads via `ownerAcctPgx.GetByIDForUpdate` (enlists
   in `txCtx` + row lock) and, after posting the owner leg, persists
   `RecomputeOwnerBalanceFromLedger` (`Σ` owner legs) instead of an incremental
   `Balance.Add` — correct independent of read isolation/ordering
   (`ledger_service_rent.go`; `SumOwnerLedgerBalance` query +
   `RecomputeOwnerBalanceFromLedger` on the ledger pgx writer). Existing drifted
   data is healed by the operator-run, idempotent **`POST
   /api/v1/outbox/reconcile-owner-balances?tenant_id=`** (SystemAdminOnly →
   `OwnerBalanceReconciliationService`). Verified on dev KCRA: after remediation
   `Σ owner_accounts.balance == Σ owner ledger legs == 145,451,797` (81 of 115
   accounts corrected; re-run idempotent).

2. **`owner_period_payout` is a two-same-direction-leg transaction — now a trust
   movement, NOT the old "debits commission" bug.** `deriveOwnerPayout` still posts
   owner −X and agency −X (so the SUM=0 view flags it `unbalanced`), **but the agency
   leg now lands in the `cash` bucket**, not `commission_revenue`. Economically it is
   a correct trust movement (client-cash down as money leaves for the owner); it only
   looks "unbalanced" because the SUM=0 view is obsolete under Model B (see
   Reconciliation). The v3.1 claim that it "debits the commission account" and
   pollutes P&L is **no longer true**.

3. **FIXED — agency commission/cash commingling.** Model B's `agency_bucket`
   separates P&L (`commission`) from client money (`cash` / `deposit_liability` /
   `renter_credit`). `GetStats` reports `NetBalance` (commission) and `TrustCash`
   (cash) separately. The per-`kind` row approach was superseded by per-leg buckets.

4. **FIXED — missing agency cash-in leg on rent collection.** Rent collection now
   posts a gross `trust_cash_in` leg (bucket `cash`): KCRA +506,004,550 across 1,629
   legs, exactly matching renter_payment −506,004,550.

5. **FIXED — owner payout GROSS vs NET.** `deriveOwnerPayout` uses `t.NetAmount`
   (reversement), and the disbursement import passes `NetAmount` explicitly.

6. **PARTIALLY ADDRESSED — dashboard "Net Balance" tile.** `GetStats` now separates
   `NetBalance` (commission bucket) from `TrustCash`, so Net Balance no longer
   includes payouts. The legacy Vue dashboard still exists; verify the specific tile
   binding before considering this fully closed. (Legacy dashboard is slated for
   retirement.)

7. **LARGELY FIXED (code) — agency mixed sign conventions.** Bucket separation plus
   fixes to `deriveSalesCommission` (now two +X legs in distinct buckets, so sales
   commission revenue is no longer self-cancelled) and `deriveOwnerAdvanceDisbursement`
   (debit for cash-out) resolve the v3.1 sign issues in code. Caveat: KCRA has **zero**
   live rows for `vendor_payment`, `owner_advance_disbursement/recoupment`,
   `renter_refund`, `sales_commission`, so these are verified by code review only, not
   against live data.

Plans/background:
[`model-b-trust-accounting-implementation-plan.md`](../proposals/agency/ledger/model-b-trust-accounting-implementation-plan.md),
[`agency-account-cash-vs-commission-separation.md`](../proposals/agency/ledger/agency-account-cash-vs-commission-separation.md).

---

## Settlement Workflow

The settlement process is triggered when a lease terminates and orchestrates the financial close-out of the renter's account.

### Settlement Flow

```mermaid
sequenceDiagram
    participant RM as Rental Module
    participant EH as SettlementEventHandler
    participant RAS as RenterAccountService
    participant LR as LedgerRepository
    participant DB as PostgreSQL

    RM->>RM: Lease terminated
    RM->>RM: SettlementService.CalculateSettlement()
    Note over RM: Deductions: unpaid rent, damages, cleaning
    RM->>EH: LeaseSettlementCalculatedEvent (via NATS)

    EH->>RAS: ProcessSettlement(req)
    RAS->>DB: BEGIN TRANSACTION
    RAS->>RAS: Lookup account by lease_id
    RAS->>RAS: InitiateSettlement() (status → settling)

    loop For each deduction
        RAS->>LR: Post charge entry (deduction amount)
        Note over LR: Category: settlement_deduction
    end

    alt Security deposit > 0
        RAS->>LR: Post credit entry (security deposit return)
        Note over LR: Category: security_deposit_return
    end

    RAS->>RAS: UpdateBalance(runningBalance)
    RAS->>RAS: CompleteSettlement()

    alt Balance > 0 (renter owes)
        Note over RAS: Status → awaiting_payment
    else Balance < 0 (agency owes)
        Note over RAS: Status → awaiting_refund
    else Balance = 0
        Note over RAS: Status → settled (closed)
    end

    RAS->>DB: Save events to outbox
    RAS->>DB: COMMIT
```

### Settlement Example

Lease termination with 200,000 XOF security deposit, 150,000 XOF unpaid rent, 30,000 XOF cleaning:

| Step | Entry | Amount | Running Balance |
|------|-------|--------|----------------|
| Starting balance | — | — | 0 XOF |
| Unpaid rent deduction | charge | +150,000 | 150,000 XOF |
| Cleaning deduction | charge | +30,000 | 180,000 XOF |
| Security deposit return | credit | -200,000 | -20,000 XOF |
| **Result** | Status → `awaiting_refund` | | Agency owes renter 20,000 XOF |

### Post-Settlement Operations

| Operation | Endpoint | Trigger |
|-----------|----------|---------|
| Record refund | `RecordRefund()` | Agency issues refund → closes account |
| Escalate | `POST /:id/escalate` | Renter doesn't pay → legal/collections |
| Write off | `POST /:id/write-off` | Bad debt forgiven → closes account |
| Overdue check | Cron: `processOverdueRefundCheck()` | 30-day deadline passed → emits `RefundOverdueEvent` |

---

## Data Model Design

### Entity-Relationship Diagram

```mermaid
erDiagram
    RENTER_ACCOUNTS ||--o{ LEDGER_ENTRIES : "has entries"
    OWNER_ACCOUNTS ||--o{ LEDGER_ENTRIES : "has entries"
    RENTER_ACCOUNTS }o--|| LEASES : "linked to"
    RENTER_ACCOUNTS }o--|| PROPERTIES : "references"
    RENTER_ACCOUNTS }o--|| OWNERS : "references"
    OWNER_ACCOUNTS }o--|| OWNERS : "belongs to"
    LEDGER_ENTRIES }o--o| LEDGER_ENTRIES : "counterparty"
    LEDGER_ENTRIES }o--o| PROPERTIES : "property context"
    LEDGER_ENTRIES }o--o| ENGAGEMENTS : "engagement context"
```

### Table: `financial.renter_accounts`

```sql
CREATE TABLE financial.renter_accounts (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id             UUID NOT NULL,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by            UUID NOT NULL,
    updated_by            UUID NOT NULL,
    renter_id             UUID NOT NULL,
    renter_name           VARCHAR(200),
    renter_email          VARCHAR(200),
    renter_phone          VARCHAR(50),
    lease_id              UUID NOT NULL,
    property_id           UUID NOT NULL,
    unit_id               UUID,
    owner_id              UUID NOT NULL,
    engagement_id         UUID,                              -- FK added via migration 20260220000001
    status                VARCHAR(30) NOT NULL DEFAULT 'current',
    balance               JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    currency              VARCHAR(3) NOT NULL DEFAULT 'XOF',
    security_deposit_held JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    settlement_due_date   TIMESTAMPTZ,
    settlement_invoice_id UUID,
    opened_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    closed_at             TIMESTAMPTZ,
    notes                 TEXT,
    metadata              JSONB DEFAULT '{}',
    version               INTEGER NOT NULL DEFAULT 1,

    CONSTRAINT chk_renter_account_status CHECK (status IN (
        'current', 'in_arrears', 'settling', 'awaiting_payment',
        'awaiting_refund', 'in_collections', 'settled', 'written_off'
    ))
);
```

**Indexes:**

| Index | Columns | Purpose |
|-------|---------|---------|
| `idx_renter_accounts_tenant` | `tenant_id` | RLS and tenant queries |
| `idx_renter_accounts_renter` | `renter_id` | Lookup by renter |
| `idx_renter_accounts_lease` | `lease_id` | Lookup by lease |
| `idx_renter_accounts_status` | `status` | Filter by status |
| `idx_renter_accounts_property` | `property_id` | Filter by property |
| `idx_renter_accounts_owner` | `owner_id` | Filter by owner |
| `uq_renter_accounts_lease_active` | `(renter_id, lease_id) WHERE closed_at IS NULL` | **Business invariant**: one open account per renter per lease |

### Table: `financial.owner_accounts`

```sql
CREATE TABLE financial.owner_accounts (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id               UUID NOT NULL,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by              UUID NOT NULL,
    updated_by              UUID NOT NULL,
    owner_id                UUID NOT NULL,
    owner_name              VARCHAR(200),
    owner_email             VARCHAR(200),
    owner_phone             VARCHAR(50),
    status                  VARCHAR(30) NOT NULL DEFAULT 'active',
    balance                 JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    currency                VARCHAR(3) NOT NULL DEFAULT 'XOF',
    commission_type         VARCHAR(20),
    commission_rate         NUMERIC(5,2),
    payment_schedule_id     UUID,
    primary_bank_account_id UUID,
    tax_management          VARCHAR(20) DEFAULT 'owner',
    last_statement_id       UUID,
    last_payout_date        TIMESTAMPTZ,
    opened_at               TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    closed_at               TIMESTAMPTZ,
    notes                   TEXT,
    metadata                JSONB DEFAULT '{}',
    version                 INTEGER NOT NULL DEFAULT 1,

    CONSTRAINT chk_owner_account_status CHECK (status IN (
        'active', 'pending_payout', 'payout_processing',
        'overpaid', 'suspended', 'closed'
    ))
);
```

**Indexes:**

| Index | Columns | Purpose |
|-------|---------|---------|
| `idx_owner_accounts_tenant` | `tenant_id` | RLS and tenant queries |
| `idx_owner_accounts_owner` | `owner_id` | Lookup by owner |
| `idx_owner_accounts_status` | `status` | Filter by status |
| `uq_owner_accounts_owner_active` | `(owner_id) WHERE closed_at IS NULL` | **Business invariant**: one open account per owner |

### Table: `financial.ledger_entries`

```sql
CREATE TABLE financial.ledger_entries (
    id                        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id                 UUID NOT NULL,
    created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by                UUID NOT NULL,
    updated_by                UUID NOT NULL,
    account_id                UUID NOT NULL,
    account_type              VARCHAR(20) NOT NULL,
    entry_type                VARCHAR(20) NOT NULL,
    category                  VARCHAR(50),
    description               TEXT NOT NULL,
    amount                    JSONB NOT NULL,
    balance                   JSONB NOT NULL,
    counterparty_account_id   UUID,
    counterparty_account_type VARCHAR(20),
    source_type               VARCHAR(50),
    source_id                 UUID,
    transaction_id            UUID NOT NULL,
    property_id               UUID,
    engagement_id             UUID,                          -- FK added via migration 20260220000001
    occurred_at               TIMESTAMPTZ NOT NULL,
    posted_at                 TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    posted_by                 UUID,
    notes                     TEXT,
    version                   INTEGER NOT NULL DEFAULT 1,

    CONSTRAINT chk_ledger_account_type CHECK (account_type IN ('renter', 'owner', 'agency')),
    CONSTRAINT chk_ledger_entry_type CHECK (entry_type IN (
        'charge', 'payment', 'credit', 'debit', 'refund', 'write_off'
    ))
);
```

**Indexes:**

| Index | Columns | Purpose |
|-------|---------|---------|
| `idx_ledger_entries_account` | `account_id` | Primary lookup |
| `idx_ledger_entries_tenant` | `tenant_id` | RLS |
| `idx_ledger_entries_posted` | `posted_at` | Time-based queries |
| `idx_ledger_entries_occurred` | `occurred_at` | Business-date queries |
| `idx_ledger_entries_source` | `(source_type, source_id)` | Source lookups |
| `idx_ledger_entries_transaction` | `transaction_id` | Double-entry reconciliation |
| `idx_ledger_entries_category` | `category` | Category filtering |
| `idx_ledger_entries_property` | `property_id WHERE NOT NULL` | Property-scoped queries |
| `idx_ledger_entries_counterparty` | `counterparty_account_id WHERE NOT NULL` | Cross-account queries |
| `idx_ledger_entries_account_occurred` | `(account_id, occurred_at DESC)` | **Most common query**: paginated ledger for an account |

### Row-Level Security

All three tables have RLS policies enforcing tenant isolation:

```sql
ALTER TABLE financial.renter_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.renter_accounts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.renter_accounts
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- Same pattern for owner_accounts and ledger_entries
```

---

## API Design

Base path: `/api/v1/accounts`

All endpoints require JWT Bearer authentication and `financial` permission scope.

### Renter Account Endpoints

#### `POST /accounts/renters` - Create Renter Account

```json
// Request
{
  "renter_id": "uuid",
  "lease_id": "uuid",
  "property_id": "uuid",
  "owner_id": "uuid",
  "unit_id": "uuid",                    // optional
  "security_deposit": 200000,           // minor currency units
  "currency": "XOF",                    // optional, default XOF
  "renter_name": "Amadou Diallo",       // optional, for display
  "renter_email": "amadou@example.com", // optional
  "renter_phone": "+221771234567"       // optional
}
// Response: 201 Created
```

#### `GET /accounts/renters` - List Renter Accounts

Query parameters: `status`, `property_id`, `page` (default 1), `page_size` (default 20, max 100)

```json
// Response
{
  "success": true,
  "data": {
    "accounts": [...],
    "total_count": 45,
    "page": 1,
    "page_size": 20,
    "total_pages": 3
  }
}
```

#### `GET /accounts/renters/stats` - Renter Account Statistics

```json
// Response
{
  "data": {
    "counts_by_status": {
      "current": 30,
      "in_arrears": 8,
      "settling": 2,
      "awaiting_payment": 3,
      "settled": 15
    },
    "total_outstanding": { "amount": 1250000, "currency": "XOF" }
  }
}
```

#### `GET /accounts/renters/:id` - Get Renter Account

#### `POST /accounts/renters/:id/initiate-settlement` - Initiate Settlement

```json
// Request
{ "settlement_due_date": "2026-04-15" }
```

#### `POST /accounts/renters/:id/complete-settlement` - Complete Settlement

No request body. Transitions based on balance (→ `awaiting_payment`, `awaiting_refund`, or `settled`).

#### `POST /accounts/renters/:id/write-off` - Write Off Balance

```json
// Request
{ "reason": "Renter relocated, debt unrecoverable" }
```

#### `POST /accounts/renters/:id/escalate` - Escalate to Collections

```json
// Request
{ "reason": "Non-payment after 3 formal notices" }
```

#### `GET /accounts/renters/:id/ledger` - Get Ledger Entries

Query parameters: `from_date` (YYYY-MM-DD), `to_date` (YYYY-MM-DD), `page`, `page_size`

```json
// Response
{
  "data": {
    "entries": [
      {
        "id": "uuid",
        "entry_type": "payment",
        "category": "rent_payment",
        "description": "Rent payment received",
        "amount": { "amount": -500000, "currency": "XOF" },
        "balance": { "amount": 0, "currency": "XOF" },
        "counterparty_account_id": "owner-account-uuid",
        "counterparty_account_type": "owner",
        "transaction_id": "shared-txn-uuid",
        "occurred_at": "2026-02-01T10:00:00Z",
        "posted_at": "2026-02-01T10:00:01Z"
      }
    ],
    "total_count": 24,
    "page": 1,
    "page_size": 20,
    "total_pages": 2
  }
}
```

#### `POST /accounts/renters/:id/ledger/charges` - Post Charge

```json
// Request
{
  "amount": 500000,
  "currency": "XOF",
  "category": "monthly_rent",
  "description": "Rent for March 2026",
  "occurred_at": "2026-03-01T00:00:00Z",
  "source_type": "invoice",
  "source_id": "invoice-uuid",
  "property_id": "property-uuid",
  "notes": "Auto-generated from recurring invoice"
}
// Response: 201 Created with LedgerEntry
```

#### `POST /accounts/renters/:id/ledger/payments` - Post Payment

Same request shape as charges. Creates a payment entry that reduces the renter's balance.

#### `POST /accounts/renters/:id/ledger/double-entry-payment` - Double-Entry Payment

Posts a rent payment with commission split (triple-entry if agency account exists).

```json
// Request
{
  "amount": 500000,
  "currency": "XOF",
  "description": "Rent payment for March 2026",
  "occurred_at": "2026-03-01T10:00:00Z",
  "source_type": "payment",
  "source_id": "payment-uuid",
  "commission_rate": 10.00
}
// Response: 201 Created with array of LedgerEntry (2-3 entries)
```

#### `POST /accounts/renters/ledger/batch` - Batch Renter Operations

Posts charges or payments to multiple renter accounts in a single request.

```json
// Request
{
  "operation": "charge",  // or "payment"
  "entries": [
    {
      "account_id": "uuid",
      "amount": 500000,
      "currency": "XOF",
      "category": "monthly_rent",
      "description": "Rent for March 2026",
      "occurred_at": "2026-03-01T00:00:00Z"
    }
  ]
}
// Response: 200 OK with partial success results
{
  "data": {
    "successful": [...],
    "failed": [...]
  }
}
```

### Owner Account Endpoints

#### `POST /accounts/owners` - Create Owner Account

```json
// Request
{
  "owner_id": "uuid",
  "currency": "XOF",
  "commission_type": "percentage",
  "commission_rate": 10.00,
  "owner_name": "Fatou Sow",
  "owner_email": "fatou@example.com",
  "owner_phone": "+221776543210"
}
```

#### `GET /accounts/owners` - List Owner Accounts

Query parameters: `status`, `page`, `page_size`

#### `GET /accounts/owners/stats` - Owner Account Statistics

```json
// Response
{
  "data": {
    "counts_by_status": {
      "active": 40,
      "pending_payout": 12,
      "payout_processing": 3,
      "suspended": 1,
      "closed": 5
    },
    "total_owed": { "amount": 8500000, "currency": "XOF" }
  }
}
```

#### `GET /accounts/owners/pending-payout` - List Pending Payouts

Returns owner accounts with accumulated balance awaiting payment wave.

#### `GET /accounts/owners/:id` - Get Owner Account

#### `GET /accounts/owners/:id/ledger` - Get Owner Ledger Entries

Query parameters: `page`, `page_size`

#### `POST /accounts/owners/:id/ledger/credits` - Post Credit to Owner

Posts a credit entry to an owner account (increases what agency owes).

```json
// Request
{
  "amount": 450000,
  "currency": "XOF",
  "category": "rent_collection",
  "description": "Owner's share of rent (net of commission)",
  "occurred_at": "2026-03-01T10:00:00Z"
}
// Response: 201 Created with LedgerEntry
```

#### `POST /accounts/owners/:id/ledger/debits` - Post Debit to Owner

Posts a debit entry to an owner account (reduces what agency owes).

```json
// Request
{
  "amount": 50000,
  "currency": "XOF",
  "category": "commission",
  "description": "10% agency commission",
  "occurred_at": "2026-03-01T10:00:00Z"
}
// Response: 201 Created with LedgerEntry
```

#### `POST /accounts/owners/:id/ledger/payouts` - Record Payout

Records a payout to an owner, reducing the balance and updating the last payout date.

```json
// Request
{
  "amount": 400000,
  "currency": "XOF",
  "description": "March payout wave",
  "payment_reference": "BANK-TRANSFER-123",
  "occurred_at": "2026-03-05T14:00:00Z"
}
// Response: 201 Created with LedgerEntry
```

#### `POST /accounts/owners/ledger/batch` - Batch Owner Operations

Posts credits, debits, or payouts to multiple owner accounts in a single request.

```json
// Request
{
  "operation": "credit",  // or "debit" or "payout"
  "entries": [
    {
      "account_id": "uuid",
      "amount": 450000,
      "currency": "XOF",
      "category": "rent_collection",
      "description": "Owner's share of rent",
      "occurred_at": "2026-03-01T10:00:00Z"
    }
  ]
}
// Response: 200 OK with partial success results
```

### Agency Account Endpoints

#### `GET /accounts/agency` - Get or Create Agency Account

Auto-creates the agency account for the current tenant if it doesn't exist.

```json
// Response: 200 OK
{
  "data": {
    "id": "uuid",
    "tenant_id": "uuid",
    "name": "MAAGI Demo Company Account",
    "status": "active",
    "balance": { "amount": 1250000, "currency": "XOF" },
    "currency": "XOF",
    "fiscal_year_start": 1,
    "opened_at": "2026-01-01T00:00:00Z"
  }
}
```

#### `GET /accounts/agency/ledger` - Get Agency Ledger Entries

Query parameters: `page`, `page_size`, `from_date`, `to_date`, `category`

```json
// Response: 200 OK with paginated ledger entries
```

#### `GET /accounts/agency/stats` - Get Agency Statistics

Returns net balance, MTD income, and MTD expenses.

```json
// Response: 200 OK
{
  "data": {
    "net_balance": { "amount": 1250000, "currency": "XOF" },
    "mtd_income": { "amount": 850000, "currency": "XOF" },
    "mtd_expenses": { "amount": 200000, "currency": "XOF" }
  }
}
```

#### `POST /accounts/agency/ledger/income` - Post Agency Income

```json
// Request
{
  "amount": 50000,
  "currency": "XOF",
  "category": "commission",
  "description": "10% commission on rent payment",
  "occurred_at": "2026-03-01T10:00:00Z"
}
// Response: 201 Created with LedgerEntry
```

#### `POST /accounts/agency/ledger/expense` - Post Agency Expense

```json
// Request
{
  "amount": 25000,
  "currency": "XOF",
  "category": "marketing",
  "description": "Facebook advertising for March",
  "occurred_at": "2026-03-10T08:00:00Z"
}
// Response: 201 Created with LedgerEntry
```

### Permission Requirements

All endpoints are protected by `RequirePermission("financial", action)`:

| Action | Endpoints |
|--------|-----------|
| `read` | All GET endpoints |
| `create` | POST create account, POST charge/payment |
| `update` | POST settlement, write-off, escalate |

---

## Application Services

### LedgerService

The central service coordinating all ledger operations. It holds references to both account repositories and the ledger repository.

**Key operations:**

| Method | Description |
|--------|-------------|
| `PostChargeToRenter(req)` | Posts charge, updates renter balance, checks arrears status |
| `PostPaymentToRenter(req)` | Posts payment, updates renter balance, checks arrears status |
| `PostRentPaymentDoubleEntry(req)` | Atomic double-entry: renter payment + owner credit (minus commission) |
| `PostBatchRenterEntries(req)` | Batch charge/payment across multiple renter accounts (partial success) |
| `PostChargeToOwner(...)` | Posts credit to owner account |
| `PostPaymentToOwner(...)` | Posts payout to owner account |
| `PostBatchOwnerEntries(req)` | Batch credit/debit/payout across multiple owner accounts (partial success) |
| `GetAccountLedger(...)` | Paginated ledger retrieval |
| `GetAccountLedgerByDateRange(...)` | Date-filtered ledger retrieval |
| `GetTransactionEntries(...)` | All entries for a transaction ID (reconciliation) |
| `GetUnbalancedTransactions(...)` | Finds transactions that don't net to zero |

**Transaction pattern used by all write methods:**

```go
err := database.RunInTransaction(ctx, s.db, func(txCtx context.Context, tx *gorm.DB) error {
    // 1. Load account(s)
    // 2. Calculate new balance
    // 3. Create ledger entry(ies)
    // 4. Post to ledger repository
    // 5. Update account balance
    // 6. Check status transitions
    // 7. Save domain events to outbox (in same transaction)
    return nil
})
```

### RenterAccountService

Manages the full renter account lifecycle including the complex settlement orchestration.

**Key operations:**

| Method | Description |
|--------|-------------|
| `CreateRenterAccount(req)` | Opens account when lease activates |
| `InitiateSettlement(accountID, dueDate)` | Transitions to `settling` |
| `CompleteSettlement(accountID)` | Routes to final status based on balance |
| `ProcessSettlement(req)` | **Full orchestration**: posts deductions, applies deposit, transitions |
| `WriteOffAccount(accountID, reason)` | Forgives outstanding balance |
| `EscalateToCollections(accountID, reason)` | Escalates to legal |
| `RecordRefund(accountID, amount, ref)` | Records refund, auto-closes if zero |
| `CountByStatus(tenantID)` | Aggregated status counts |
| `GetTotalOutstanding(tenantID)` | Total amount owed by all renters |

### OwnerAccountService

Manages owner accounts with credit/debit/payout operations.

**Key operations:**

| Method | Description |
|--------|-------------|
| `OpenAccount(req)` | Creates account during owner onboarding |
| `PostCredit(req)` | Posts credit entry (increases what agency owes) |
| `PostDebit(req)` | Posts debit entry (reduces what agency owes) |
| `PostPayout(req)` | Records payout, transitions status, records payout date |
| `ListPendingPayout(tenantID)` | Accounts with accumulated balance |
| `GetTotalOwed(tenantID)` | Total amount agency owes to all owners |

### AgencyAccountService

Manages the agency's own financial account (one per tenant).

**Key operations:**

| Method | Description |
|--------|-------------|
| `GetOrCreateAccount(tenantID)` | Auto-creates agency account if none exists (UNIQUE constraint on tenant_id) |
| `PostIncome(req)` | Posts income entry (commission, fees) |
| `PostExpense(req)` | Posts expense entry (office costs, marketing) |
| `GetLedgerEntries(tenantID, page, pageSize)` | Paginated agency ledger |
| `GetStats(tenantID)` | Net balance, MTD income, MTD expenses |

---

## Event-Driven Integration

### Domain Events

All events are published via the transactional outbox pattern (saved in the same transaction as the database writes, then relayed to NATS JetStream by the outbox worker).

| Event | Trigger | Payload |
|-------|---------|---------|
| `account.renter.opened` | Renter account created | `renter_id`, `lease_id`, `property_id` |
| `account.renter.status_changed` | Status transition | `from_status`, `to_status`, `reason` |
| `account.renter.settled` | Account fully settled | `renter_id`, `lease_id` |
| `account.refund.overdue` | 30-day refund deadline passed | `renter_id`, `lease_id`, `balance` |
| `account.sent_to_collections` | Escalated to legal | `renter_id`, `lease_id`, `balance`, `reason` |
| `account.owner.opened` | Owner account created | `owner_id` |
| `account.owner.status_changed` | Status transition | `from_status`, `to_status`, `reason` |
| `ledger.entries.posted` | Entries posted to ledger | `transaction_id`, `entry_count`, `account_ids` |

### NATS Configuration

Configured in `configs/events/event_streams.json` under the `FINANCIAL` stream:

```json
{
  "name": "FINANCIAL",
  "subjects": [
    "financial.>",
    "account.>"
  ]
}
```

### Scheduled Jobs

The `FinancialScheduler` runs a cron job:

- **`processOverdueRefundCheck()`** — Queries renter accounts where `status = 'awaiting_refund'` and `settlement_due_date` has passed, emits `RefundOverdueEvent` for each.

---

## Cross-Module Integration

### Invoice → Charge Automation

When an invoice is sent (`InvoiceService.SendInvoice()`), a charge entry is automatically posted to the linked renter account via `LedgerService.PostChargeToRenter()`. Uses `ExistsBySource` for idempotency (source_type=`invoice`, source_id=invoice ID).

### Payment → Triple-Entry Automation

When a payment webhook reports `status=completed`, the `PaymentService` automatically posts a triple-entry (renter payment + owner credit + agency commission) via `LedgerService.PostRentPaymentDoubleEntry()`. If the payment is linked to an invoice, the invoice is auto-marked as paid.

### Inbound Dependencies (consumed by this module)

| Module | Integration Point | Mechanism |
|--------|------------------|-----------|
| **Rental** | Lease activation → create renter account | Service call |
| **Rental** | Lease termination → process settlement | NATS event `LeaseSettlementCalculatedEvent` |
| **Owner** | Owner onboarding → create owner account | Service call |
| **Invoice** | Invoice sent → post charge to renter | Service call with idempotency check |
| **Payment** | Payment completed → post triple-entry | Service call with idempotency check |

### Outbound References (FK columns on account/ledger tables)

| Column | References | Table |
|--------|-----------|-------|
| `renter_accounts.lease_id` | `rental.leases.id` | Lease this account tracks |
| `renter_accounts.property_id` | `property.properties.id` | Property context |
| `renter_accounts.owner_id` | `owner.owners.id` | Property owner |
| `renter_accounts.engagement_id` | `engagement.engagements.id` | Service engagement |
| `owner_accounts.owner_id` | `owner.owners.id` | Owner identity |
| `ledger_entries.property_id` | `property.properties.id` | Property context |
| `ledger_entries.engagement_id` | `engagement.engagements.id` | Engagement context |

### FK Migration

Migration `20260220000001_add_engagement_fks.sql` adds `engagement_id` FK columns to `renter_accounts`, `ledger_entries`, `rental.leases`, and `maintenance.maintenance_requests` — plus backfill queries that populate existing rows by matching property_id + engagement type.

### Renter vs Owner Account Comparison

| Aspect | Renter Account | Owner Account |
|--------|---------------|---------------|
| **Cardinality** | One per renter per lease | One per owner (all properties) |
| **Balance sign** | Positive = renter owes agency | Positive = agency owes owner |
| **Lifecycle** | Opens on lease activation, closes on settlement | Opens on onboarding, rarely closed |
| **Status focus** | Arrears detection, settlement, collections | Payout waves, commission tracking |
| **Settlement** | Complex multi-step workflow | N/A (direct payout) |
| **Special fields** | `security_deposit_held`, `settlement_due_date` | `commission_rate`, `last_payout_date` |
| **Primary trigger** | Lease lifecycle events | Rent collection, monthly payouts |

---

## Frontend Architecture

### Component Tree

```
src/features/financial/views/
├── AccountsListView.vue          # Tabbed list (renter + owner + agency)
└── AccountDetailView.vue         # Detail + ledger timeline

src/features/financial/components/
├── PostLedgerEntryModal.vue      # Modal for posting single ledger entries
└── BatchLedgerWizard.vue         # 4-step batch operations wizard

src/stores/
└── accountStore.ts               # Pinia state management

src/services/
└── accountApi.ts                 # API client

src/types/
└── account.ts                    # TypeScript interfaces

src/locales/enhanced/{en,fr}/
└── accounts.json                 # i18n translations
```

### Routes

| Path | View | Description |
|------|------|-------------|
| `/financial/accounts` | `AccountsListView` | Tabbed list with stats |
| `/financial/accounts/:type/:id` | `AccountDetailView` | Account detail + ledger |

### AccountsListView

- **Tab switcher**: Renter / Owner / Agency accounts (three tabs)
- **Statistics cards**: Total accounts, in-arrears/pending-payout count, outstanding/owed totals
  - Agency tab shows: net balance, MTD income, MTD expenses
- **Filters**: Status dropdown (adapts options based on active tab), search
- **Table**: Account identity, status badge, balance (color-coded), security deposit or commission info
- **Actions**: "Post Entry" button opens `PostLedgerEntryModal`, "Batch Operations" opens `BatchLedgerWizard`
- **Pagination**: Full page controls

### AccountDetailView

- **Header**: Account holder name/email, status badge, large balance display (color-coded)
- **Info cards** (3-column grid):
  - Renter: security deposit, lease ID, currency
  - Owner: commission rate/type, last payout date, tax management
- **Settlement actions** (renter only): Initiate settlement, complete settlement, escalate — shown contextually based on current status
- **Ledger timeline**: Chronological entry list with:
  - Direction icon (up = debit, down = credit)
  - Description, category, timestamp
  - Amount (color-coded positive/negative)
  - Balance-after display
  - Counterparty link for double-entry entries
  - Pagination

### PostLedgerEntryModal

Modal component for posting single ledger entries:

- **Type selection**: Charge, Payment, Credit, Debit, Payout, Income, Expense
- **Account selection**: Dropdown filtered by account type (adapts to entry type)
- **Entry details**: Amount, currency, category, description, occurred date
- **Validation**: Real-time validation, error display
- **Submission**: Posts to appropriate endpoint based on entry type

### BatchLedgerWizard

Four-step wizard for batch operations across multiple accounts:

**Step 1: Select Operation**
- Choose operation type: Charge, Payment, Credit, Debit, Payout
- Operation determines which accounts are available in next step

**Step 2: Select Accounts**
- Filterable account list with checkboxes
- "Select All" / "Deselect All" buttons
- Search by name, email, or account ID
- Shows current balance for each account

**Step 3: Entry Details**
- **Same-for-all mode**: Single amount/description applied to all selected accounts
- **Custom-per-account mode**: Individual amounts/descriptions per account
- Category, occurred date, notes (shared across all entries)

**Step 4: Review & Confirm**
- Table showing all entries to be posted
- Per-entry results after submission (successful/failed)
- Partial success handling: some entries succeed, others fail with error messages
- Download results as CSV option

### Pinia Store (`accountStore`)

State shape:

```typescript
{
  // Accounts
  renterAccounts: RenterAccount[]
  ownerAccounts: OwnerAccount[]
  agencyAccount: AgencyAccount | null
  currentAccount: RenterAccount | OwnerAccount | AgencyAccount | null
  activeTab: 'renter' | 'owner' | 'agency'

  // Statistics
  renterStats: RenterAccountStats | null
  ownerStats: OwnerAccountStats | null
  agencyStats: AgencyAccountStats | null

  // Ledger
  ledgerEntries: LedgerEntry[]
  ledgerPagination: { page, pageSize, totalItems, totalPages }

  // UI state
  isLoading, isLoadingLedger, error
  pagination: { page, pageSize, totalItems, totalPages }
  filters: AccountFilters
}
```

### i18n

Full translations in both English (`en/accounts.json`) and French (`fr/accounts.json`) covering:
- All 13 account statuses (8 renter + 5 owner)
- 6 ledger entry types
- Table headers, filter labels, action buttons
- Settlement workflow messages
- Error messages
- Empty states

---

## Security Architecture

### Authentication and Authorization

1. **JWT Bearer token** required on all endpoints
2. **Tenant context** extracted from JWT — sets `app.current_tenant_id` session variable
3. **Permission middleware**: `RequirePermission("financial", "read|create|update")` on all routes
4. **RBAC roles with access**: Agency Admin, Agency Manager, Finance Manager, Property Manager

### Row-Level Security

All three tables (`renter_accounts`, `owner_accounts`, `ledger_entries`) have RLS policies:

```sql
CREATE POLICY tenant_isolation ON financial.renter_accounts
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
```

The `maagi_app` role (used by the API) is subject to RLS. The `maagi_user` role (used by migrations) bypasses RLS.

### Data Protection

- **Immutable ledger**: `LedgerEntry` records are never updated or deleted in application code
- **Optimistic locking**: `version` column on all three tables prevents concurrent balance corruption
- **Transactional integrity**: All balance updates happen within database transactions with outbox event saving
- **Balance sign validation**: Domain methods enforce that accounts cannot close with non-zero balances

---

## Testing Strategy

### Unit Tests

| Test File | Coverage | Tests |
|-----------|----------|-------|
| `domain/renter_account_test.go` | State machine, business rules, invariants | Status transitions, settlement flow, arrears detection |
| `domain/owner_account_test.go` | State machine, business rules | Status transitions, payout recording |
| `domain/ledger_entry_test.go` | Entry creation, builder methods | Builder pattern, validation |
| `application/services/renter_account_settlement_test.go` | Settlement orchestration | ProcessSettlement, deductions, deposit return |
| `application/services/owner_account_service_test.go` | Owner account operations | Open, credit, debit, payout |
| `presentation/handlers/account_handler_test.go` | HTTP handlers | All endpoints: create, get, list, stats, settlement, ledger, charges, payments |

**Total documented tests**: 122 across domain, service, and handler layers.

### Test Patterns

- **Domain tests**: Pure unit tests with no database or HTTP dependencies
- **Handler tests**: Mock services injected via interfaces, Gin test context with tenant/user middleware simulation
- **Service tests**: Transaction rollback pattern for database isolation (when running integration tests)

---

## Migration Strategy

### Migrations Applied

| Migration | Purpose |
|-----------|---------|
| `20260211000001_account_ledger_tables.sql` | Creates all 3 tables, indexes, unique constraints, and reconciliation view |
| `20260211000003_enable_rls_account_ledger_tables.sql` | Enables RLS and creates tenant_isolation policies |
| `20260220000001_add_engagement_fks.sql` | Adds `engagement_id` FK to renter_accounts and ledger_entries, with backfill queries |
| `20260223000001_create_agency_accounts.sql` | Creates `financial.agency_accounts` table with UNIQUE on tenant_id, JSONB balance, RLS policy |
| `20260223000002_agency_accounts_permissions.sql` | Grants for `maagi_app` role on agency_accounts |

### Schema Permissions

The `financial` schema already has grants for `maagi_app` from earlier financial module migrations. No additional permission migration was needed because the tables are created within the existing `financial` schema.

---

## File Reference

### Backend

| File | Purpose |
|------|---------|
| `internal/modules/financial/domain/renter_account.go` | RenterAccount aggregate root |
| `internal/modules/financial/domain/owner_account.go` | OwnerAccount aggregate root |
| `internal/modules/financial/domain/agency_account.go` | AgencyAccount aggregate root |
| `internal/modules/financial/domain/ledger_entry.go` | LedgerEntry entity |
| `internal/modules/financial/domain/account_events.go` | Domain events (7 event types) |
| `internal/modules/financial/domain/account_repositories.go` | Repository interfaces |
| `internal/modules/financial/infrastructure/repositories/renter_account_repository.go` | RenterAccount GORM implementation |
| `internal/modules/financial/infrastructure/repositories/owner_account_repository.go` | OwnerAccount GORM implementation |
| `internal/modules/financial/infrastructure/repositories/agency_account_repository.go` | AgencyAccount GORM implementation |
| `internal/modules/financial/infrastructure/repositories/ledger_repository.go` | Ledger GORM implementation |
| `internal/modules/financial/application/services/renter_account_service.go` | RenterAccountService |
| `internal/modules/financial/application/services/owner_account_service.go` | OwnerAccountService |
| `internal/modules/financial/application/services/agency_account_service.go` | AgencyAccountService |
| `internal/modules/financial/application/services/ledger_service.go` | LedgerService (double-entry) |
| `internal/modules/financial/presentation/handlers/account_handler.go` | HTTP handlers (1100 lines) |
| `internal/modules/financial/presentation/routes/financial_routes.go` | Route registration |

### Database

| File | Purpose |
|------|---------|
| `internal/infrastructure/database/migrations/20260211000001_account_ledger_tables.sql` | Table creation |
| `internal/infrastructure/database/migrations/20260211000003_enable_rls_account_ledger_tables.sql` | RLS policies |
| `internal/infrastructure/database/migrations/20260220000001_add_engagement_fks.sql` | Engagement FK + backfill |
| `internal/infrastructure/database/migrations/20260223000001_create_agency_accounts.sql` | Agency accounts table |
| `internal/infrastructure/database/migrations/20260223000002_agency_accounts_permissions.sql` | Agency accounts maagi_app grants |

### Frontend

| File | Purpose |
|------|---------|
| `frontend/maagi-ui/src/types/account.ts` | TypeScript interfaces |
| `frontend/maagi-ui/src/services/accountApi.ts` | API client service |
| `frontend/maagi-ui/src/stores/accountStore.ts` | Pinia store |
| `frontend/maagi-ui/src/features/financial/views/AccountsListView.vue` | Tabbed list view (3 tabs) |
| `frontend/maagi-ui/src/features/financial/views/AccountDetailView.vue` | Detail + ledger |
| `frontend/maagi-ui/src/features/financial/components/PostLedgerEntryModal.vue` | Single ledger entry posting modal |
| `frontend/maagi-ui/src/features/financial/components/BatchLedgerWizard.vue` | 4-step batch operations wizard |
| `frontend/maagi-ui/src/locales/enhanced/en/accounts.json` | English translations |
| `frontend/maagi-ui/src/locales/enhanced/fr/accounts.json` | French translations |

### Tests

| File | Tests |
|------|-------|
| `domain/renter_account_test.go` | Renter account domain logic |
| `domain/owner_account_test.go` | Owner account domain logic |
| `domain/ledger_entry_test.go` | Ledger entry creation |
| `application/services/renter_account_settlement_test.go` | Settlement orchestration |
| `application/services/owner_account_service_test.go` | Owner account service |
| `presentation/handlers/account_handler_test.go` | HTTP handler tests |

### Documentation

| File | Purpose |
|------|---------|
| `docs/api/openapi.yaml` | OpenAPI 3.0 spec (36+ endpoints, 25+ schemas) |
| `docs/proposals/agency/leases/terminated-lease-outstanding-balance.md` | Original design proposal |
| `docs/implementation/agency/leases/ACCOUNT_LEDGER_IMPLEMENTATION_PLAN.md` | Implementation plan |
| `docs/implementation/agency/leases/ACCOUNT_LEDGER_PROGRESS_TRACKER.md` | Progress tracker |
| `docs/architecture/account-ledger-swad.md` | This document (Version 3.0) |
| `docs/architecture/expense-module-architecture.md` | Expense module architecture (companion document) |

---

## Read-Only Ledger Refactor (Phase 2b)

### Principle

> The ledger is a derived, append-only view of source transactions. UI users never write to it directly. Every entry arrives because a real business event happened: an invoice was issued, a payment was recorded, an expense was approved, an advance was disbursed, or an authorized adjustment was booked.

### What Changed

| Surface | Before | After |
|---|---|---|
| `PostLedgerEntryModal.vue` | Free-form modal allowing direct ledger writes | **Removed.** |
| Agency tab record buttons | "Enregistrer un revenu/depense" buttons | **Removed.** Read-only hint displayed instead. |
| Owner/renter account detail | Credit/debit/payout/charge buttons | **Removed.** Read-only hint displayed. |
| Manual credit/debit endpoints | Direct `PostEntry`/`PostEntries` calls | Deprecated with inline comments pointing to `/api/v1/ledger-adjustments`. |
| Corrections | No formal model | **`LedgerAdjustment` aggregate** with approval workflow, four-eyes threshold, supporting documents required, reversible. |

### LedgerAdjustment Aggregate

The only remaining UI-driven path to write to `financial.ledger_entries`. Workflow:
`draft -> pending_approval -> approved -> posted -> reversed`

Rules:
- Always balanced (target + counterparty accounts)
- Approval required for all adjustments (no auto-approve)
- Supporting documents mandatory
- High-value adjustments require a second approver (four-eyes)
- Reversible via a mirror transaction (never deleted)

See `docs/architecture/expense-module-architecture.md` Section 8 for the full aggregate definition and state machine.

### New Source Types

Expenses introduced new `source_type` values on `financial.ledger_entries`:
- `expense_accrual` -- posted when an expense is approved
- `expense_payment` -- posted when an expense is marked paid
- `expense_void` -- posted when an expense is voided (mirror of accrual + payment)
- `owner_advance_disbursement` -- posted when an advance is approved and disbursed
- `owner_advance_recoupment` -- posted when rent payment is split for advance recovery
- `ledger_adjustment` -- posted when a correction is approved

### Vendor Account Type

The `account_type` CHECK constraint on `financial.ledger_entries` was widened from `('renter', 'owner', 'agency')` to include `'vendor'`, enabling balanced expense transactions where the vendor is the counterparty. Migration: `20260411000016_extend_ledger_entries_for_vendor.sql`.

### Startup Invariant Check

A warn-only health check runs at API startup:

```sql
SELECT COUNT(*) FROM financial.ledger_entries WHERE source_id IS NULL
```

Any result > 0 indicates pre-Phase-2b entries without source traceability. These should be investigated and either backfilled or reversed via `LedgerAdjustmentService`.
