# Expense Module - Architecture Document

## Version 1.0 - April 2026

### Table of Contents
1. [Executive Summary](#1-executive-summary)
2. [Architecture Overview](#2-architecture-overview)
3. [Domain Model](#3-domain-model)
4. [Ledger Integration](#4-ledger-integration)
5. [Contractor-Vendor Reconciliation](#5-contractor-vendor-reconciliation)
6. [Owner Advance Payments](#6-owner-advance-payments)
7. [Recurring Expense Schedules](#7-recurring-expense-schedules)
8. [Read-Only Ledger and Adjustments](#8-read-only-ledger-and-adjustments)
9. [OCR Integration](#9-ocr-integration)
10. [Data Model Design](#10-data-model-design)
11. [API Design](#11-api-design)
12. [Event-Driven Integration](#12-event-driven-integration)
13. [Statement Integration](#13-statement-integration)
14. [Frontend Architecture](#14-frontend-architecture)
15. [Security Architecture](#15-security-architecture)
16. [Currency Handling](#16-currency-handling)
17. [Testing Strategy](#17-testing-strategy)
18. [Migration Inventory](#18-migration-inventory)
19. [File Reference](#19-file-reference)

---

## 1. Executive Summary

### Problem

Before this module, "expenses" in MAAGI existed only as a thin feature of the owner statement domain (`OwnerExpense` in `owner.owner_expenses`). The implementation was partial:

- Expenses could only be recorded under an existing owner statement -- there was no standalone resource.
- Expenses were summed into the statement total but **never posted to the account ledger** (`financial.ledger_entries`), so the `financial.owner_accounts` balance and the net payable on the owner statement could drift apart.
- Declared domain events (`ExpenseRecordedEventType`, `ExpenseApprovedEventType`) were never published.
- Work-order `ActualCost` was captured but produced no financial entry.
- Property tax liability was isolated from the ledger.
- Recurring expenses had DB columns (`is_recurring`, `recurrence_pattern`) but no domain fields and no scheduler job.
- There was no vendor/supplier/accounts-payable concept anywhere in the codebase.
- The frontend `expenseApi.ts` called endpoints that did not exist on the server and silently fell back to mock data.

### Solution

A holistic expense module with **6 aggregates** living inside the existing `financial` module:

1. **Expense** -- any cost the agency incurs or processes, regardless of source
2. **Vendor** -- external party the agency has a financial relationship with
3. **VendorAccount** -- accounts-payable balance per vendor per tenant
4. **OwnerAdvance** -- cash disbursed to an owner ahead of rent collection, recoverable from future receipts
5. **LedgerAdjustment** -- the only remaining UI-driven path to write corrective entries to the ledger
6. **RecurringExpenseSchedule** -- auto-generates expenses on a fixed cadence

### Key Architectural Decisions

| Decision | Rationale |
|---|---|
| Expenses live inside `financial`, not a separate module | The ledger, accounts, invoices, and payments are all in `financial`. Splitting would require cross-module transactional handoffs for something that must be atomic (expense approval + ledger posting). |
| Vendor reconciliation with maintenance contractors via shared UUID | Contractors are operational (maintenance); vendors are financial. Same entity, two concerns, one ID. |
| Read-only ledger with `LedgerAdjustment` as escape hatch | Every ledger entry must trace back to a source document. Free-form writes are replaced by modeled, approvable correction records. |
| Owner advances as a sibling, not a child, of expenses | An advance is a receivable, not a cost. It has its own lifecycle (disbursement, recoupment from rent) and its own ledger posting pattern. |
| OCR as a shared infrastructure service, not an expense-only feature | OCR is reusable across expenses, maintenance estimates, cheque capture, and future document-driven flows. |

### Design Decision

This architecture was chosen from the proposal documented in `docs/proposals/agency/expenses/holistic-expense-handling-proposal.md`. The implementation was carried out across 11 phases (1, 2, 2b, 3, 4, 5, 6, 7, 8, 9, 10, 11) as documented in `docs/implementation/agency/expenses/PLAN.md`.

---

## 2. Architecture Overview

### System Architecture

```mermaid
graph TB
    subgraph "Frontend Layer"
        FE1[ExpenseListView / DetailView]
        FE2[VendorAutocomplete]
        FE3[OCRUploader]
        FE4[Dashboard Cards]
        FE5[AdvanceRequestForm]
        FE6[StatementReviewView]
    end

    subgraph "API Gateway"
        AUTH[JWT Authentication] --> TENANT[Tenant Context Middleware]
        TENANT --> PERM[Permission Middleware]
        PERM --> ROUTER[Gin Router]
    end

    subgraph "Application Layer"
        SVC1[ExpenseService]
        SVC2[VendorService]
        SVC3[OwnerAdvanceService]
        SVC4[LedgerAdjustmentService]
        SVC5[RecurringExpenseScheduleService]
        SVC6[LedgerService]
        SVC1 --> SVC6
        SVC3 --> SVC6
        SVC4 --> SVC6
    end

    subgraph "Domain Layer"
        AGG1[Expense]
        AGG2[Vendor]
        AGG3[VendorAccount]
        AGG4[OwnerAdvance]
        AGG5[LedgerAdjustment]
        AGG6[RecurringExpenseSchedule]
        EVT[Domain Events]
    end

    subgraph "Infrastructure Layer"
        REPO1[ExpenseRepository]
        REPO2[VendorRepository]
        REPO3[VendorAccountRepository]
        REPO4[OwnerAdvanceRepository]
        REPO5[LedgerAdjustmentRepository]
        REPO6[RecurringExpenseScheduleRepository]
        SCHED[FinancialScheduler]
        OCRP[OCR Provider]
        EVTH[Event Handlers]
    end

    subgraph "Database"
        DB1[(financial.expenses)]
        DB2[(financial.vendors)]
        DB3[(financial.vendor_accounts)]
        DB4[(financial.owner_advances)]
        DB5[(financial.ledger_adjustments)]
        DB6[(financial.recurring_expense_schedules)]
        DB7[(financial.ledger_entries)]
        DB8[(ocr.ocr_jobs)]
        DB9[(ocr.ocr_cache)]
    end

    subgraph "External"
        NATS[NATS JetStream]
        OCR_SIDECAR[OCR Sidecar - PaddleOCR / TrOCR]
    end

    FE1 --> ROUTER
    FE2 --> ROUTER
    FE3 --> ROUTER
    FE4 --> ROUTER
    FE5 --> ROUTER
    FE6 --> ROUTER

    ROUTER --> SVC1
    ROUTER --> SVC2
    ROUTER --> SVC3
    ROUTER --> SVC4
    ROUTER --> SVC5

    SVC1 --> REPO1
    SVC2 --> REPO2
    SVC2 --> REPO3
    SVC3 --> REPO4
    SVC4 --> REPO5
    SVC5 --> REPO6

    REPO1 --> DB1
    REPO2 --> DB2
    REPO3 --> DB3
    REPO4 --> DB4
    REPO5 --> DB5
    REPO6 --> DB6
    SVC6 --> DB7

    OCRP --> DB8
    OCRP --> DB9
    OCRP --> OCR_SIDECAR

    EVTH --> NATS
    SCHED --> SVC5
```

### Module Boundaries

| Layer | Expense | Vendor | OwnerAdvance | LedgerAdjustment | RecurringSchedule |
|---|---|---|---|---|---|
| **Domain** | `Expense` aggregate | `Vendor` + `VendorAccount` | `OwnerAdvance` aggregate | `LedgerAdjustment` aggregate | `RecurringExpenseSchedule` aggregate |
| **Application** | `ExpenseService` | `VendorService` | `OwnerAdvanceService` | `LedgerAdjustmentService` | `RecurringExpenseScheduleService` |
| **Infrastructure** | `ExpenseRepository` | `VendorRepository` + `VendorAccountRepository` | `OwnerAdvanceRepository` | `LedgerAdjustmentRepository` | `RecurringExpenseScheduleRepository` |
| **Presentation** | `ExpenseHandler` | `VendorHandler` | `OwnerAdvanceHandler` | `LedgerAdjustmentHandler` | `RecurringExpenseScheduleHandler` |
| **Database** | `financial.expenses` | `financial.vendors` + `financial.vendor_accounts` | `financial.owner_advances` | `financial.ledger_adjustments` | `financial.recurring_expense_schedules` |

---

## 3. Domain Model

### Expense Aggregate

The root aggregate for any cost the agency incurs or processes, regardless of source (manual entry, work order, recurring schedule, tax module, or bulk import). Table: `financial.expenses`.

```go
type Expense struct {
    AggregateRoot

    // Classification
    Category     ExpenseCategory   // 21 values (maintenance, repair, insurance, ...)
    Subcategory  string
    Description  string
    Reference    string            // external invoice/bill ref

    // Financial (all JSONB via Money)
    Amount       Money
    TaxAmount    *Money
    TotalAmount  Money

    // Attribution
    BearerType   ExpenseBearerType // owner | renter | agency | passthrough
    BearerID     *ID               // nil for agency bearer

    // Property / unit / lease context
    PropertyID, UnitID, LeaseID *ID

    // Source
    SourceType   ExpenseSourceType // manual | work_order | recurring | tax | import
    SourceID     *ID

    // Vendor / payee
    VendorID     *ID
    VendorName   string            // denormalized snapshot

    // Lifecycle
    Status       ExpenseStatus     // draft | pending_approval | approved | rejected | paid | voided
    IncurredDate time.Time
    DueDate, PaidDate *time.Time

    // Approval workflow
    ApprovedBy, RejectedBy *ID
    ApprovedAt, RejectedAt *time.Time
    RejectionNote string

    // Ledger linkage (populated by Phase 2 posting)
    AccrualTransactionID, PaymentTransactionID, VoidTransactionID *ID

    // Documents
    Receipts []ID               // file IDs in the documents module (JSONB array)

    // Recurring schedule linkage
    RecurringScheduleID *ID
}
```

#### Expense State Machine

```mermaid
stateDiagram-v2
    [*] --> draft : NewExpense()
    draft --> pending_approval : Submit()
    pending_approval --> approved : Approve(approverID)
    pending_approval --> rejected : Reject(rejecterID, reason)
    approved --> paid : MarkPaid(paidAt)
    approved --> voided : Void(reason)
    paid --> voided : Void(reason)
    rejected --> [*]
    voided --> [*]
```

**Status definitions:**

| Status | Ledger Effect | Terminal? |
|---|---|---|
| `draft` | None | No |
| `pending_approval` | None | No |
| `approved` | Accrual transaction posted (`expense_accrual`) | No |
| `rejected` | None | Yes |
| `paid` | Payment transaction posted (`expense_payment`) | No |
| `voided` | Void transaction posted (`expense_void`) | Yes |

#### Expense Categories (21 values)

Grouped by default bearer:

| Bearer | Categories |
|---|---|
| **Owner** | `maintenance`, `repair`, `insurance`, `utilities`, `hoa_fees`, `property_tax`, `land_tax`, `cleaning`, `security`, `gardening` |
| **Agency** | `office_rent`, `software_subscription`, `marketing`, `professional_legal`, `professional_accounting`, `bank_fees`, `office_supplies`, `travel` |
| **Renter** | `damage`, `late_penalty` |
| **Any** | `other` (defaults to agency) |

### Vendor Aggregate

External party the agency has a financial relationship with. When `VendorKind == contractor`, a corresponding row exists in `maintenance.contractors` sharing the same UUID. Table: `financial.vendors`.

```go
type Vendor struct {
    AggregateRoot

    VendorKind   VendorKind       // contractor | utility | insurer | tax_authority | software | professional_services | landlord | hoa | other
    DisplayName  string
    LegalName    string
    BusinessType string
    TaxID        string

    Email, Phone string
    Address      JSONMap          // JSONB for locale flexibility
    BankDetails  *VendorBankDetails
    PaymentTerms string

    Status       VendorStatus    // active | suspended | closed
    Notes        string
    Metadata     JSONMap
}
```

#### Vendor Status Machine

```mermaid
stateDiagram-v2
    [*] --> active : NewVendor()
    active --> suspended : Suspend(reason)
    active --> closed : Close()
    suspended --> active : Reactivate()
    suspended --> closed : Close()
    closed --> [*]
```

### VendorAccount Aggregate

Tracks what the agency owes a vendor (accounts-payable balance). One per vendor per tenant. Table: `financial.vendor_accounts`.

```go
type VendorAccount struct {
    AggregateRoot

    VendorID  ID
    Balance   Money    // positive = agency owes vendor; negative = vendor owes agency
    Currency  string   // locked at creation
    Status    VendorAccountStatus // active | suspended | closed
}
```

**Balance semantics:**
- `Credit(amount)` -- increases balance (expense approved, agency owes more)
- `Debit(amount)` -- decreases balance (expense paid, vendor settled). Rejects if balance would go negative.

### OwnerAdvance Aggregate

Cash paid to an owner ahead of rent collection. NOT an expense -- it is a receivable the agency expects to recover from future rents. Table: `financial.owner_advances`.

```go
type OwnerAdvance struct {
    AggregateRoot

    // Parties
    OwnerID    ID
    PropertyID *ID               // nil = owner-wide

    // Amounts (JSONB Money)
    PrincipalAmount   Money
    FeeAmount         *Money
    OutstandingAmount Money
    Currency          string     // default XOF

    // Lifecycle
    Status          OwnerAdvanceStatus
    RequestedAt     time.Time
    ApprovedAt      *time.Time
    ApprovedBy      *ID
    DisbursedAt     *time.Time
    FullyRecoupedAt *time.Time

    // Recoupment policy
    RecoupmentMode  RecoupmentMode   // full | percentage | fixed_amount
    RecoupmentRate  *int             // 1..100 when mode=percentage
    RecoupmentFixed *Money           // when mode=fixed_amount

    // Ledger linkage
    DisbursementTransactionID *ID

    // Context
    Reason            string       // min 20 chars
    Notes             string
    AttachmentFileIDs []ID
}
```

#### OwnerAdvance State Machine

```mermaid
stateDiagram-v2
    [*] --> requested : NewOwnerAdvance()
    requested --> approved : Approve(approverID)
    requested --> rejected : Reject(rejecterID, reason)
    approved --> disbursed : Disburse(txID, disbursedAt)
    disbursed --> partially_recouped : ApplyRecoupment(amount) [outstanding > 0]
    disbursed --> fully_recouped : ApplyRecoupment(amount) [outstanding = 0]
    partially_recouped --> partially_recouped : ApplyRecoupment(amount) [outstanding > 0]
    partially_recouped --> fully_recouped : ApplyRecoupment(amount) [outstanding = 0]
    disbursed --> written_off : WriteOff(reason, writerID)
    partially_recouped --> written_off : WriteOff(reason, writerID)
    rejected --> [*]
    fully_recouped --> [*]
    written_off --> [*]
```

**Recoupment modes:**

| Mode | Behaviour |
|---|---|
| `full` | Hold back 100% of the owner's net rent until the advance is cleared |
| `percentage` | Hold back N% of each net rent receipt (RecoupmentRate 1--100) |
| `fixed_amount` | Hold back a flat monetary amount per rent receipt |

The `ComputeRecoupmentForRent(netRentAmount)` method respects the mode and never exceeds the outstanding balance or the rent received.

### LedgerAdjustment Aggregate

The approvable, reversible escape hatch for corrections to the read-only `financial.ledger_entries` table. Table: `financial.ledger_adjustments`.

```go
type LedgerAdjustment struct {
    AggregateRoot

    // Target account
    TargetAccountID   ID
    TargetAccountType string        // renter | owner | agency | vendor

    // Counterparty account (required for balanced transactions)
    CounterpartyAccountID   *ID
    CounterpartyAccountType *string

    // Financial
    Amount    Money
    EntryType LedgerEntryType      // charge | payment | credit | debit | refund | write_off

    // Documentation (min 20 chars)
    Description string
    Reason      AdjustmentReason   // data_entry_error | legal_settlement | migration_correction | bank_reconciliation | other
    ReferencedEntryID     *ID
    SupportingDocumentIDs []ID     // at least one required before submission

    // Lifecycle
    Status    AdjustmentStatus
    CreatedBy ID
    ApprovedBy, SecondApproverID, RejectedBy, ReversedBy *ID
    PostedTransactionID *ID
    ReversesAdjustmentID *ID
}
```

#### LedgerAdjustment State Machine

```mermaid
stateDiagram-v2
    [*] --> draft : NewLedgerAdjustment()
    draft --> pending_approval : Submit(actorID)
    pending_approval --> approved : FirstApprove(approverID)
    pending_approval --> rejected : Reject(rejecterID, reason)
    approved --> posted : MarkPosted(txnID, actorID)
    approved --> rejected : Reject(rejecterID, reason)
    posted --> reversed : Reverse(reverserID)
    rejected --> [*]
    reversed --> [*]
```

**Submission pre-conditions:**
- At least one supporting document attached
- Counterparty account set (all adjustments must be balanced)
- Description at least 20 characters

**Four-eyes rule:** `SecondApprove(approverID)` requires a different user from the first approver. Used for high-value adjustments above a per-tenant threshold.

### RecurringExpenseSchedule Aggregate

Auto-generates expenses on a fixed cadence. Table: `financial.recurring_expense_schedules`.

```go
type RecurringExpenseSchedule struct {
    AggregateRoot

    // Template fields (copied into every generated Expense)
    Name        string
    Description string
    Category    ExpenseCategory
    BearerType  ExpenseBearerType
    BearerID    *ID
    PropertyID  *ID
    VendorID    *ID
    Amount      Money
    TaxAmount   *Money

    // Recurrence
    Frequency          ExpenseFrequency // weekly | biweekly | monthly | quarterly | semiannual | annually
    StartDate          time.Time
    EndDate            *time.Time
    NextGenerationDate time.Time        // indexed for scheduler query

    // Tracking
    LastGeneratedAt        *time.Time
    LastGeneratedExpenseID *ID
    AutoApprove            bool         // if true, auto-submits generated expense

    // Lifecycle
    Status         RecurringExpenseScheduleStatus // active | paused | completed | cancelled
    FailureCount   int
    LastFailureAt  *time.Time
    LastFailureReason string
    PausedAt       *time.Time
    PausedReason   string
    GeneratedCount int
}
```

#### Schedule Lifecycle

```mermaid
stateDiagram-v2
    [*] --> active : NewRecurringExpenseSchedule()
    active --> active : MarkGenerated(expenseID)
    active --> paused : Pause(reason)
    active --> paused : MarkFailed() x5 [auto-pause]
    active --> completed : MarkGenerated() [next > endDate]
    active --> cancelled : Cancel(reason)
    paused --> active : Resume()
    paused --> cancelled : Cancel(reason)
    completed --> [*]
    cancelled --> [*]
```

**Failure handling:** 5 consecutive failures trigger auto-pause (`maxConsecutiveFailuresBeforePause = 5`). `Resume()` resets the failure counter.

---

## 4. Ledger Integration

### Principle

Every approved expense posts balanced entries to the account ledger at the moment it becomes a liability, producing a GL-grade audit trail. The posting, state transition, and event publishing happen inside a single database transaction.

### Bearer Routing

The `BearerType` on the expense determines which account is debited:

| Bearer Type | Debited Account | Credited Account | Description |
|---|---|---|---|
| `owner` | `financial.owner_accounts` (owner's account) | `financial.vendor_accounts` (vendor) | Property-attributable cost borne by the owner |
| `renter` | `financial.renter_accounts` (renter's account) | `financial.vendor_accounts` (vendor) | Damage or penalty charged to renter |
| `agency` | `financial.agency_accounts` (tenant's agency) | `financial.vendor_accounts` (vendor) | Operating cost borne by the agency |
| `passthrough` | `financial.agency_accounts` (agency pays first) | `financial.vendor_accounts` (vendor) | Agency fronts cash, recoups from owner later |

### Sign Convention

All amounts on `financial.ledger_entries` are signed relative to the account they belong to:

| Account Type | Positive Amount | Negative Amount |
|---|---|---|
| **Owner** | Agency owes owner more | Agency owes owner less (expense deducted) |
| **Renter** | Renter owes more | Renter owes less |
| **Agency** | Income / balance increase | Expense / balance decrease |
| **Vendor** | Vendor is owed more | Vendor has been paid |

### Balanced Transactions

Every expense lifecycle event produces entries that net to zero within a single `TransactionID`:

**Accrual (on Approve):**

| Entry | Account | Entry Type | Amount | Source Type |
|---|---|---|---|---|
| 1 | Bearer (owner/renter/agency) | debit | -TotalAmount | `expense_accrual` |
| 2 | Vendor | credit | +TotalAmount | `expense_accrual` |

**Payment (on MarkPaid):**

| Entry | Account | Entry Type | Amount | Source Type |
|---|---|---|---|---|
| 1 | Vendor | debit | -TotalAmount | `expense_payment` |
| 2 | Cash/Bank (agency) | credit | +TotalAmount | `expense_payment` |

**Void (on Void):**

Mirror entries for the original accrual (and payment, if paid) with `source_type = expense_void`. Nets the economic effect to zero.

### Transactional Guarantee

The `ExpenseService.Approve` method demonstrates the pattern:

```go
err = database.RunInTransaction(ctx, s.db, func(txCtx context.Context, tx *gorm.DB) error {
    // 1. Persist the approved expense
    s.expenseRepo.Update(txCtx, expense)
    // 2. Post accrual to ledger (balanced transaction)
    result, err := s.ledgerService.PostExpenseAccrual(txCtx, accrualReq, tenantID, actorID)
    // 3. Store the transaction ID on the expense
    expense.AccrualTransactionID = &result.TransactionID
    s.expenseRepo.Update(txCtx, expense)
    // 4. Save domain events to outbox
    s.outboxStore.SaveEvent(txCtx, tx, event)
    return nil
})
```

If the ledger call fails, the entire transaction rolls back. The expense remains in `pending_approval`.

### Defensive Guard

`MarkPaid` refuses to proceed if `AccrualTransactionID` is nil, preventing orphaned payment entries in the ledger.

---

## 5. Contractor-Vendor Reconciliation

### Problem

Contractors are an operational concept (maintenance module) while vendors are a financial concept. The same real-world entity (e.g., a plumber) appears in both.

### Solution: Shared UUID, Split-by-Concern

When `ContractorService.CreateContractor` is called, it atomically creates both:
- A `maintenance.contractors` row (operational identity, specialties, availability)
- A `financial.vendors` row with the same UUID and `vendor_kind = 'contractor'`

Both rows share the same primary key. Updates to identity fields and status transitions propagate bidirectionally.

```mermaid
graph LR
    subgraph "Maintenance Module"
        C[Contractor<br/>specialties, availability, certifications]
    end
    subgraph "Financial Module"
        V[Vendor<br/>bank details, payment terms, AP balance]
        VA[VendorAccount<br/>balance tracking]
    end
    C -- "same UUID" --- V
    V --> VA
```

### Rules

- `VendorService.Create` rejects `vendor_kind = 'contractor'` -- contractors must be created through the maintenance module.
- Non-contractor vendors (utilities, insurers, tax authorities, software providers, etc.) are created directly via `VendorService.Create`.
- The migration `20260411000009_create_financial_vendors_from_contractors.sql` backfills existing contractors into `financial.vendors` preserving their UUIDs.

---

## 6. Owner Advance Payments

### Lifecycle

An owner advance represents cash disbursed to an owner ahead of rent collection. The agency expects to recover it from future rent receipts.

1. **Request** -- Owner (via portal) or agency admin creates the advance with a reason (min 20 chars) and recoupment policy.
2. **Approve + Disburse** -- Admin approves, which triggers a ledger posting (debit owner account, credit agency cash) and sets `status = disbursed`.
3. **Recoupment** -- On each rent payment, `PaymentService.RecordRentPayment` checks for open advances on the owner and splits the owner-credit leg accordingly (FIFO drain for multiple open advances).
4. **Fully Recouped** -- When `OutstandingAmount` reaches zero, the advance transitions to `fully_recouped`.
5. **Write-Off** -- If the agency decides to forgive the outstanding balance.

### Recoupment via FIFO Drain

When a rent payment arrives, the `ComputeRecoupmentForRent(netRentAmount)` method on each open advance calculates how much to hold back:

- **Full mode:** 100% of net rent, capped at outstanding balance
- **Percentage mode:** N% of net rent, capped at outstanding balance
- **Fixed mode:** Flat amount per receipt, capped at outstanding balance

Multiple open advances are drained in FIFO order (oldest first). The remaining net rent credits the owner account as usual.

### Ledger Posting

| Event | Source Type | Debit | Credit |
|---|---|---|---|
| Disbursement | `owner_advance_disbursement` | Owner account | Agency cash |
| Recoupment | `owner_advance_recoupment` | Rent receipt (splits owner credit leg) | Owner advance receivable |

---

## 7. Recurring Expense Schedules

### Architecture

The `FinancialScheduler` runs a cron job (`RecurringExpenseGenerationCron`, default: `0 30 6 * * *`) that:

1. Queries all schedules where `status = 'active'` and `next_generation_date <= now()` across all tenants.
2. For each due schedule, creates an `Expense` using the template fields (category, bearer, amount, vendor, property).
3. Calls `MarkGenerated(expenseID, now)` which advances `NextGenerationDate` based on `Frequency`.
4. If `AutoApprove` is true, submits the expense (draft -> pending_approval). Final human approval is still required.
5. On failure, calls `MarkFailed(reason)`. After 5 consecutive failures, the schedule auto-pauses.
6. If `NextGenerationDate` would exceed `EndDate`, the schedule transitions to `completed`.

### Frequency Computation

| Frequency | Next Date |
|---|---|
| `weekly` | +7 days |
| `biweekly` | +14 days |
| `monthly` | +1 month |
| `quarterly` | +3 months |
| `semiannual` | +6 months |
| `annually` | +1 year |

---

## 8. Read-Only Ledger and Adjustments

### Principle

> The ledger is a derived, append-only view of source transactions. UI users never write to it directly. Every entry arrives because a real business event happened: an invoice was issued, a payment was recorded, an expense was approved, an advance was disbursed, or an authorized adjustment was booked.

### What Changed

| Surface | Before | After |
|---|---|---|
| `PostLedgerEntryModal.vue` | Free-form modal allowing direct ledger writes | **Removed.** |
| Agency tab record buttons | "Enregistrer un revenu/depense" buttons | **Removed.** Read-only hint displayed. |
| Owner/renter account detail | Credit/debit/payout/charge buttons | **Removed.** Read-only hint displayed. |
| Manual credit/debit endpoints | Direct `PostEntry`/`PostEntries` calls | Deprecated with inline comments pointing to `/api/v1/ledger-adjustments`. |
| Corrections | No formal model | **`LedgerAdjustment` aggregate** with approval workflow. |

### LedgerAdjustment Rules

- Always produces a balanced transaction (target + counterparty accounts).
- Approval required for all adjustments -- no auto-approve regardless of amount.
- Supporting documentation mandatory (at least one document).
- High-value adjustments require a second approver (four-eyes principle).
- Reversible via a mirror transaction (never deleted).
- Description must be at least 20 characters.

### Startup Invariant Check

A warn-only health check runs at API startup:

```sql
SELECT COUNT(*) FROM financial.ledger_entries WHERE source_id IS NULL
```

Any result > 0 indicates pre-Phase-2b entries without source traceability.

---

## 9. OCR Integration

### Sidecar Architecture

OCR is implemented as a shared infrastructure service, not an expense-specific feature.

```mermaid
graph LR
    subgraph "MAAGI API"
        OCRP[OCR Provider Interface]
        CACHE[OCR Cache]
        EXTRACT[Field Extractors]
    end
    subgraph "Sidecar Container"
        PADDLE[PaddleOCR]
        TROCR[TrOCR]
    end
    OCRP --> PADDLE
    OCRP --> TROCR
    OCRP --> CACHE
    EXTRACT --> OCRP
```

### Components

| Component | Location | Purpose |
|---|---|---|
| Provider interface | `internal/shared/infrastructure/ocr/` | Abstraction over OCR backends |
| Field extractors | `internal/shared/infrastructure/ocr/` | Domain-specific extraction (amount, date, vendor name) |
| Cache | `ocr.ocr_cache` | Avoid re-processing identical documents |
| Job tracking | `ocr.ocr_jobs` | Async job status with WebSocket push on completion |
| Sidecar | `docker/ocr/` | Self-hosted PaddleOCR + TrOCR container |
| Vue component | `OCRUploader.vue` | Shared upload component with camera capture |

### Wiring Points

- **Expense recording:** Extract amount, date, vendor name from receipt photos
- **Cheque payment capture:** Extract amount and payee
- **Maintenance estimate/invoice upload:** Extract line items and totals

### Resource Budget

Per-tenant feature flag controls access. Prometheus metrics from the sidecar are wired into Grafana.

---

## 10. Data Model Design

### Table: `financial.expenses`

| Column | Type | Description |
|---|---|---|
| `id` | UUID PK | |
| `tenant_id` | UUID NOT NULL | RLS key |
| `category` | VARCHAR(50) NOT NULL | One of 21 expense categories |
| `subcategory` | VARCHAR(100) | |
| `description` | TEXT NOT NULL | |
| `reference` | VARCHAR(200) | External invoice/bill ref |
| `amount` | JSONB NOT NULL | Net amount (Money) |
| `tax_amount` | JSONB | Tax component (Money) |
| `total_amount` | JSONB NOT NULL | amount + tax_amount |
| `bearer_type` | VARCHAR(20) NOT NULL | owner/renter/agency/passthrough |
| `bearer_id` | UUID | FK to bearer entity |
| `property_id` | UUID | FK to property |
| `unit_id` | UUID | FK to unit |
| `lease_id` | UUID | FK to lease |
| `source_type` | VARCHAR(20) NOT NULL | manual/work_order/recurring/tax/import |
| `source_id` | UUID | FK to source entity |
| `vendor_id` | UUID | FK to financial.vendors |
| `vendor_name` | VARCHAR(200) | Denormalized snapshot |
| `status` | VARCHAR(20) NOT NULL | State machine status |
| `incurred_date` | TIMESTAMPTZ NOT NULL | |
| `due_date` | TIMESTAMPTZ | |
| `paid_date` | TIMESTAMPTZ | |
| `approved_by`, `approved_at` | UUID, TIMESTAMPTZ | |
| `rejected_by`, `rejected_at`, `rejection_note` | | |
| `accrual_transaction_id` | UUID | Ledger transaction ref |
| `payment_transaction_id` | UUID | Ledger transaction ref |
| `void_transaction_id` | UUID | Ledger transaction ref |
| `receipts` | JSONB | Array of file IDs |
| `recurring_schedule_id` | UUID | FK to schedule |
| `metadata` | JSONB | Extensibility |

**Indexes:** `tenant_id`, `bearer_id`, `property_id`, `vendor_id`, `status`, `incurred_date`, `source_type + source_id`.

### Table: `financial.vendors`

| Column | Type | Description |
|---|---|---|
| `id` | UUID PK | Shared with `maintenance.contractors` for `vendor_kind=contractor` |
| `tenant_id` | UUID NOT NULL | RLS key |
| `vendor_kind` | VARCHAR(30) NOT NULL | contractor/utility/insurer/tax_authority/software/professional_services/landlord/hoa/other |
| `display_name` | VARCHAR(200) NOT NULL | |
| `legal_name` | VARCHAR(200) | |
| `business_type` | VARCHAR(100) | |
| `tax_id` | VARCHAR(100) | |
| `email` | VARCHAR(200) | |
| `phone` | VARCHAR(50) | |
| `address` | JSONB | |
| `bank_details` | JSONB | VendorBankDetails value object |
| `payment_terms` | VARCHAR(100) | |
| `status` | VARCHAR(20) NOT NULL DEFAULT 'active' | |
| `notes` | TEXT | |
| `metadata` | JSONB | |

**Indexes:** `tenant_id`, `vendor_kind`, `display_name`, composite `(tenant_id, vendor_kind)`.

### Table: `financial.vendor_accounts`

| Column | Type | Description |
|---|---|---|
| `id` | UUID PK | |
| `tenant_id` | UUID NOT NULL | RLS key |
| `vendor_id` | UUID NOT NULL | FK, unique per tenant |
| `balance` | JSONB NOT NULL | Money (positive = agency owes vendor) |
| `currency` | VARCHAR(3) NOT NULL | Locked at creation |
| `status` | VARCHAR(20) NOT NULL DEFAULT 'active' | |

**Indexes:** `tenant_id`, unique `(vendor_id, tenant_id)`.

### Table: `financial.owner_advances`

| Column | Type | Description |
|---|---|---|
| `id` | UUID PK | |
| `tenant_id` | UUID NOT NULL | RLS key |
| `owner_id` | UUID NOT NULL | FK to owner |
| `property_id` | UUID | Optional property scope |
| `principal_amount` | JSONB NOT NULL | Original amount (Money) |
| `fee_amount` | JSONB | Optional fee |
| `outstanding_amount` | JSONB NOT NULL | Remaining to recoup (Money) |
| `currency` | VARCHAR(3) NOT NULL DEFAULT 'XOF' | |
| `status` | VARCHAR(20) NOT NULL DEFAULT 'requested' | |
| `requested_at` | TIMESTAMPTZ NOT NULL | |
| `approved_at`, `approved_by` | TIMESTAMPTZ, UUID | |
| `disbursed_at` | TIMESTAMPTZ | |
| `fully_recouped_at` | TIMESTAMPTZ | |
| `recoupment_mode` | VARCHAR(20) NOT NULL DEFAULT 'full' | |
| `recoupment_rate` | INTEGER | 1-100 for percentage mode |
| `recoupment_fixed` | JSONB | For fixed_amount mode |
| `disbursement_transaction_id` | UUID | Ledger ref |
| `reason` | TEXT NOT NULL | Min 20 chars |
| `notes` | TEXT | |
| `attachment_file_ids` | JSONB | Array of file IDs |
| `metadata` | JSONB | |

**Indexes:** `tenant_id`, `owner_id`, `property_id`, `status`.

### Table: `financial.ledger_adjustments`

| Column | Type | Description |
|---|---|---|
| `id` | UUID PK | |
| `tenant_id` | UUID NOT NULL | RLS key |
| `target_account_id` | UUID NOT NULL | |
| `target_account_type` | VARCHAR(20) NOT NULL | renter/owner/agency/vendor |
| `counterparty_account_id` | UUID | |
| `counterparty_account_type` | VARCHAR(20) | |
| `amount` | JSONB NOT NULL | Money |
| `entry_type` | VARCHAR(20) NOT NULL | |
| `description` | TEXT NOT NULL | Min 20 chars |
| `reason` | VARCHAR(50) NOT NULL | Enum |
| `referenced_entry_id` | UUID | Original bad entry |
| `supporting_document_ids` | JSONB | Array of file IDs |
| `status` | VARCHAR(20) NOT NULL | |
| `created_by` | UUID NOT NULL | |
| `approved_by`, `approved_at` | UUID, TIMESTAMPTZ | First approval |
| `second_approver_id`, `second_approved_at` | UUID, TIMESTAMPTZ | Four-eyes |
| `rejected_by`, `rejected_at`, `rejection_reason` | | |
| `posted_at`, `posted_transaction_id` | TIMESTAMPTZ, UUID | |
| `reversed_at`, `reversed_by`, `reverses_adjustment_id` | | |

**Indexes:** `tenant_id`, `status`, `target_account_id`.

### Table: `financial.recurring_expense_schedules`

| Column | Type | Description |
|---|---|---|
| `id` | UUID PK | |
| `tenant_id` | UUID NOT NULL | RLS key |
| `name` | VARCHAR(255) NOT NULL | |
| `description` | TEXT NOT NULL | |
| `category` | VARCHAR(50) NOT NULL | |
| `bearer_type` | VARCHAR(20) NOT NULL | |
| `bearer_id` | UUID | |
| `property_id` | UUID | |
| `vendor_id` | UUID | |
| `amount` | JSONB NOT NULL | Money |
| `tax_amount` | JSONB | |
| `frequency` | VARCHAR(20) NOT NULL | |
| `start_date` | TIMESTAMPTZ NOT NULL | |
| `end_date` | TIMESTAMPTZ | |
| `next_generation_date` | TIMESTAMPTZ NOT NULL | Indexed for scheduler |
| `last_generated_at` | TIMESTAMPTZ | |
| `last_generated_expense_id` | UUID | |
| `auto_approve` | BOOLEAN NOT NULL DEFAULT false | |
| `status` | VARCHAR(20) NOT NULL DEFAULT 'active' | |
| `failure_count` | INTEGER NOT NULL DEFAULT 0 | |
| `last_failure_at`, `last_failure_reason` | | |
| `paused_at`, `paused_reason` | | |
| `generated_count` | INTEGER NOT NULL DEFAULT 0 | |
| `metadata` | JSONB | |

**Indexes:** `tenant_id`, `next_generation_date`, `property_id`, `vendor_id`, `status`.

### Tables: `ocr.ocr_jobs` and `ocr.ocr_cache`

| Table | Purpose |
|---|---|
| `ocr.ocr_jobs` | Tracks async OCR processing jobs with status, input file, extracted fields, error messages |
| `ocr.ocr_cache` | Content-addressable cache keyed by document hash to avoid re-processing identical files |

---

## 11. API Design

Base path: `/api/v1`. All endpoints require JWT Bearer authentication and tenant context.

### Expense Endpoints

| Method | Path | Auth | Description |
|---|---|---|---|
| `POST` | `/expenses` | `financial:create` | Create expense (draft) |
| `GET` | `/expenses` | `financial:read` | List expenses (paginated, filterable) |
| `GET` | `/expenses/statistics` | `financial:read` | Aggregate statistics |
| `GET` | `/expenses/:id` | `financial:read` | Get expense by ID |
| `PATCH` | `/expenses/:id` | `financial:update` | Update draft expense |
| `DELETE` | `/expenses/:id` | `financial:delete` | Delete draft expense |
| `POST` | `/expenses/:id/submit` | `financial:update` | Submit for approval |
| `POST` | `/expenses/:id/approve` | `financial:update` | Approve expense |
| `POST` | `/expenses/:id/reject` | `financial:update` | Reject expense |
| `POST` | `/expenses/:id/mark-paid` | `financial:update` | Mark as paid |
| `POST` | `/expenses/:id/void` | `financial:update` | Void expense |
| `POST` | `/expenses/:id/receipts` | `financial:update` | Attach receipt |
| `DELETE` | `/expenses/:id/receipts/:file_id` | `financial:update` | Remove receipt |

### Recurring Expense Schedule Endpoints

| Method | Path | Auth | Description |
|---|---|---|---|
| `POST` | `/expenses/schedules` | `financial:create` | Create schedule |
| `GET` | `/expenses/schedules` | `financial:read` | List schedules |
| `GET` | `/expenses/schedules/:id` | `financial:read` | Get schedule |
| `PATCH` | `/expenses/schedules/:id` | `financial:update` | Update schedule |
| `DELETE` | `/expenses/schedules/:id` | `financial:delete` | Delete schedule |
| `POST` | `/expenses/schedules/:id/pause` | `financial:update` | Pause schedule |
| `POST` | `/expenses/schedules/:id/resume` | `financial:update` | Resume schedule |
| `POST` | `/expenses/schedules/:id/cancel` | `financial:update` | Cancel schedule |
| `POST` | `/expenses/schedules/run-now` | `financial:update` | Trigger immediate generation (admin) |

### Vendor Endpoints

| Method | Path | Auth | Description |
|---|---|---|---|
| `POST` | `/vendors` | `financial:create` | Create vendor (rejects `contractor` kind) |
| `GET` | `/vendors` | `financial:read` | List vendors |
| `GET` | `/vendors/:id` | `financial:read` | Get vendor |
| `PATCH` | `/vendors/:id` | `financial:update` | Update vendor |
| `GET` | `/vendors/:id/account` | `financial:read` | Get vendor AP balance |
| `GET` | `/vendors/:id/expenses` | `financial:read` | List vendor's expenses |
| `GET` | `/vendors/payables/aging` | `financial:read` | Vendor payables aging report |

### Ledger Adjustment Endpoints

| Method | Path | Auth | Description |
|---|---|---|---|
| `POST` | `/ledger-adjustments` | `financial:create` | Create adjustment (draft) |
| `GET` | `/ledger-adjustments` | `financial:read` | List adjustments |
| `GET` | `/ledger-adjustments/pending` | `financial:read` | List pending approvals |
| `GET` | `/ledger-adjustments/:id` | `financial:read` | Get adjustment |
| `PATCH` | `/ledger-adjustments/:id` | `financial:update` | Update draft |
| `POST` | `/ledger-adjustments/:id/submit` | `financial:update` | Submit for approval |
| `POST` | `/ledger-adjustments/:id/approve` | `financial:update` | First approval |
| `POST` | `/ledger-adjustments/:id/second-approve` | `financial:update` | Second approval (four-eyes) |
| `POST` | `/ledger-adjustments/:id/reject` | `financial:update` | Reject |
| `POST` | `/ledger-adjustments/:id/post` | `financial:create` | Post to ledger |
| `POST` | `/ledger-adjustments/:id/reverse` | `financial:update` | Reverse posted adjustment |
| `POST` | `/ledger-adjustments/:id/documents` | `financial:update` | Attach supporting document |

### Owner Advance Endpoints

**Agency per-owner:**

| Method | Path | Auth | Description |
|---|---|---|---|
| `GET` | `/owners/:id/advances` | `financial:read` | List advances for owner |
| `POST` | `/owners/:id/advances` | `financial:create` | Create advance |
| `GET` | `/owners/:id/advances/:advance_id` | `financial:read` | Get advance |
| `POST` | `/owners/:id/advances/:advance_id/approve` | `financial:update` | Approve and disburse |
| `POST` | `/owners/:id/advances/:advance_id/reject` | `financial:update` | Reject |
| `POST` | `/owners/:id/advances/:advance_id/write-off` | `financial:update` | Write off |
| `GET` | `/owners/:id/advances/:advance_id/ledger` | `financial:read` | Ledger entries for advance |
| `GET` | `/owners/:id/advances/:advance_id/recoupments` | `financial:read` | Recoupment history |

**Agency aggregate:**

| Method | Path | Auth | Description |
|---|---|---|---|
| `GET` | `/owners/advances` | `financial:read` | List all advances across owners |
| `GET` | `/owners/advances/statistics` | `financial:read` | Advance statistics |
| `GET` | `/owners/advances/aging` | `financial:read` | Aging report |
| `GET` | `/owners/advances/exposure-summary` | `financial:read` | Exposure dashboard |

**Owner portal (self-service):**

| Method | Path | Auth | Description |
|---|---|---|---|
| `GET` | `/owners/me/financial/advances` | owner auth | List my advances |
| `POST` | `/owners/me/financial/advances` | owner auth | Request advance |
| `GET` | `/owners/me/financial/advances/:advance_id` | owner auth | Get my advance |
| `GET` | `/owners/me/financial/advances/:advance_id/recoupments` | owner auth | My recoupment history |

### Dashboard Endpoints (Phase 11)

| Method | Path | Auth | Description |
|---|---|---|---|
| `GET` | `/dashboards/financial/expenses-summary` | `financial:read` | Financial dashboard expenses card |
| `GET` | `/dashboards/agency/expenses-kpi` | `financial:read` | Agency dashboard KPIs |
| `GET` | `/dashboards/property-manager/expenses-kpi` | `financial:read` | Property manager KPIs |

---

## 12. Event-Driven Integration

### Inbound Events (consumed by the expense module)

| Event | Source Module | Handler | Effect |
|---|---|---|---|
| `WorkOrderCompletedEvent` | Maintenance | `WorkOrderCompletedExpenseCreator` | Creates expense with `source_type=work_order`, `bearer_type=owner`, `amount=ActualCost`, `vendor_id=ContractorID` |
| `TaxInstallmentDueEvent` | Tax | Tax expense handler | Creates expense with `source_type=tax`, `category=property_tax`, `bearer_type=owner` |

### Outbound Events (published by the expense module)

| Event | Trigger | Consumers |
|---|---|---|
| `ExpenseCreatedEvent` | `NewExpense()` | Notification service |
| `ExpenseSubmittedEvent` | `Submit()` | Notification service (approval queue) |
| `ExpenseApprovedEvent` | `Approve()` | Statement assembler, notification service |
| `ExpenseRejectedEvent` | `Reject()` | Notification service |
| `ExpensePaidEvent` | `MarkPaid()` | Tax module (marks linked tax installment as paid) |
| `ExpenseVoidedEvent` | `Void()` | Statement assembler |
| `VendorCreatedEvent` | `NewVendor()` | -- |
| `VendorStatusChangedEvent` | Status transitions | Maintenance module (contractor sync) |
| `OwnerAdvanceRequestedEvent` | `NewOwnerAdvance()` | Notification service |
| `OwnerAdvanceApprovedEvent` | `Approve()` | Notification service |
| `OwnerAdvanceDisbursedEvent` | `Disburse()` | -- |
| `OwnerAdvanceRecoupedEvent` | `ApplyRecoupment()` | Notification service |
| `OwnerAdvanceFullyRecoupedEvent` | Outstanding hits 0 | Notification service |
| `RecurringExpenseScheduleCreatedEvent` | `NewRecurringExpenseSchedule()` | -- |
| `RecurringExpenseScheduleGeneratedEvent` | `MarkGenerated()` | -- |
| `RecurringExpenseScheduleFailedEvent` | `MarkFailed()` | Notification service (alert) |
| `RecurringExpenseSchedulePausedEvent` | Auto-pause or manual | Notification service (alert) |
| `LedgerAdjustmentCreatedEvent` | `NewLedgerAdjustment()` | -- |
| `LedgerAdjustmentApprovedEvent` | `FirstApprove()` | Notification service |
| `LedgerAdjustmentPostedEvent` | `MarkPosted()` | -- |
| `LedgerAdjustmentReversedEvent` | `Reverse()` | -- |

### Cron Jobs

| Job | Schedule | Action |
|---|---|---|
| `RecurringExpenseGenerationCron` | `0 30 6 * * *` (daily 06:30 UTC) | Generates expenses from due schedules |

---

## 13. Statement Integration

### How the Statement Assembler Reads Expenses

The `OwnerStatementService.GenerateStatement` reads expense totals from the ledger (not from `owner.owner_expenses`). It queries `financial.ledger_entries` where:

- `account_type = 'owner'`
- `account_id = <owner_account_id>`
- `source_type IN ('expense_accrual', 'expense_payment', 'expense_void')`
- `occurred_at` within the statement period

This ensures the statement reflects exactly what the ledger reflects -- no drift between the two views.

### Statement Review Workflow (Phase 9)

The statement lifecycle is: `draft -> pending_review -> finalized -> sent`. The `StatementReviewView` UI allows per-line actions: defer, annotate, split, dispute, and add adjustment (via `LedgerAdjustmentService`). Once finalized, the statement snapshot is immutable.

---

## 14. Frontend Architecture

### Feature Module Layout

```
frontend/maagi-ui/src/features/expenses/
├── views/
│   ├── ExpenseListView.vue
│   ├── ExpenseDetailView.vue
│   ├── RecordExpenseView.vue
│   ├── VendorListView.vue
│   └── VendorDetailView.vue
├── components/
│   ├── ExpenseCard.vue
│   ├── ExpenseStatusBadge.vue
│   ├── ExpenseBearerPicker.vue
│   ├── ExpenseCategoryPicker.vue
│   ├── ExpenseFilterBar.vue
│   ├── ExpenseApprovalActions.vue
│   ├── ExpenseTimeline.vue
│   ├── ReceiptDropzone.vue
│   ├── ReceiptThumbnailGrid.vue
│   ├── VendorAutocomplete.vue
│   └── VendorAccountBalance.vue
├── composables/
│   ├── useExpenseFilters.ts
│   ├── useExpensePermissions.ts
│   └── useExpenseTotals.ts
├── services/
│   ├── expenseApi.ts
│   └── vendorApi.ts
└── stores/
    └── expensesStore.ts
```

### Search-as-You-Type (VendorAutocomplete)

The `VendorAutocomplete` component provides search-as-you-type vendor selection backed by `GET /api/v1/vendors?search=<query>`. Debounced at 300ms, minimum 2 characters.

### Role-Based Permissions

| UI Profile | Can Create | Can Approve | Can Mark Paid | Can Void | Can View |
|---|---|---|---|---|---|
| ADMIN_DASHBOARD | Yes | Yes | Yes | Yes | All |
| AGENCY_DASHBOARD | Yes | Yes | Yes | Yes | All |
| FINANCIAL_DASHBOARD | Yes | Yes | Yes | Yes | All |
| PROPERTY_DASHBOARD | Yes | No | No | No | Property-scoped |
| OWNER_PORTAL | No | No | No | No | Own expenses |
| VENDOR_PORTAL | No | No | No | No | Own expenses |
| RENTER_PORTAL | No | No | No | No | Own charges |

### OCRUploader Component

Shared component at `src/components/shared/OCRUploader.vue`. Supports:
- Drag-and-drop file upload
- Camera capture (mobile-first)
- WebSocket-based progress notification
- Auto-fill of amount, date, and vendor name fields on OCR completion

### i18n

Full translations in `src/locales/enhanced/{en,fr}/expenses.json` and `vendors.json` covering:
- 21 expense categories, 6 statuses, 4 bearer types, 5 source types
- All form labels, action buttons, filter options
- Approval workflow messages and notifications
- Error messages and empty states

---

## 15. Security Architecture

### Row-Level Security

All new tables have RLS enabled with the standard tenant isolation policy:

```sql
ALTER TABLE financial.expenses ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.expenses FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.expenses
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- Same pattern for: vendors, vendor_accounts, owner_advances,
-- ledger_adjustments, recurring_expense_schedules,
-- ocr.ocr_jobs, ocr.ocr_cache
```

### Tenant Isolation

- Every handler extracts `tenant_id` from JWT context at the top
- Every service method takes `tenantID` as first argument after context
- Every repository query is scoped by tenant ID
- RLS provides defense-in-depth at the database layer

### Four-Eyes Approval for Adjustments

`LedgerAdjustment.SecondApprove(approverID)` enforces:
- Must be a different user from the first approver (`same_approver` error)
- Only available after first approval
- Required for adjustments above a per-tenant configurable threshold

### Sensitive Data

- `VendorBankDetails` (bank name, account number, IBAN) is stored as JSONB and never logged
- Tax IDs are stored but excluded from structured log output
- No SQL string concatenation in any repository method

---

## 16. Currency Handling

### ISO 4217 Exponents

MAAGI uses a `Money` value object that respects ISO 4217 currency exponents:

```go
type Money struct {
    Amount   int64  `json:"amount"`   // Amount in minor units
    Currency string `json:"currency"` // ISO 4217 currency code
}
```

| Currency | Exponent | Example: "5000 XOF" |
|---|---|---|
| XOF | 0 | `Money{Amount: 5000, Currency: "XOF"}` -- 5000 is the display value |
| USD | 2 | `Money{Amount: 5000, Currency: "USD"}` -- display value is 50.00 |
| KWD | 3 | `Money{Amount: 5000, Currency: "KWD"}` -- display value is 5.000 |

### Key Functions

| Function | Purpose |
|---|---|
| `NewMoney(amount float64, currency string)` | Converts a human-readable float to minor units using the ISO 4217 exponent for the currency. For XOF (exponent 0), `5000.0 -> 5000`. For USD (exponent 2), `50.00 -> 5000`. |
| `NewMoneyFromMinorUnits(amount int64, currency string)` | Creates Money directly when the amount is already in minor units. |
| `Float64()` | Converts back to a human-readable float using the currency's exponent. |
| `Add(other Money)` | Arithmetic with currency match enforcement. |
| `Subtract(other Money)` | Arithmetic with currency match enforcement. |
| `IsPositive()`, `IsNegative()`, `IsZero()` | Sign checks. |
| `GreaterThan(other Money)` | Comparison with currency match enforcement. |
| `Multiply(factor float64)` | Scaling (used by percentage recoupment). |

### Rule: Never Hardcode x100

Because XOF has exponent 0, the common pattern of `amount * 100` to convert to "cents" is **wrong** for XOF. Always use `NewMoney()` which reads the exponent from a lookup table. This rule is enforced by code review.

---

## 17. Testing Strategy

### Test Coverage by Phase

| Phase | Domain Unit | Service Unit | Repository Integration | Handler | E2E | Frontend |
|---|---|---|---|---|---|---|
| 1 (Foundations) | Expense, Vendor, VendorAccount status machines | ExpenseService, VendorService CRUD + lifecycle | Expense, Vendor, VendorAccount repos with tenant isolation | Expense, Vendor handlers (success + 4xx + 5xx) | Full expense lifecycle | -- |
| 2 (Ledger) | Balanced-transaction invariants | PostExpenseAccrual/Payment/Void | Ledger entries + vendor balance agree | -- | Approve -> verify ledger -> paid -> void | -- |
| 2b (Read-only) | LedgerAdjustment domain logic | Balanced invariant, approval flow, reversal | No `source_id IS NULL` after phase | Adjustment handler | Full adjustment lifecycle | -- |
| 3 (Frontend) | -- | -- | -- | -- | -- | Vitest composables/stores, Playwright per role |
| 4 (Maintenance) | WorkOrderCompletedEvent | Event handler creates expense | End-to-end event propagation | -- | Complete work order -> expense appears | -- |
| 5 (Recurring) | Schedule lifecycle, frequency computation | Generation, failure, auto-pause | Fast-clock scheduler test | Schedule handler | Schedule -> generated expenses | -- |
| 6 (Tax link) | TaxInstallmentDueEvent | Tax expense handler | Bidirectional link | -- | Tax due -> expense -> pay -> tax paid | -- |
| 7 (Bulk import) | CSV validation | ExpenseImportProcessor | Duplicates, partial failure | -- | Import file -> expenses created | -- |
| 8 (Advances) | OwnerAdvance lifecycle, recoupment math | FIFO drain, commission preservation | Payment-with-recoupment scenarios | Advance handler | Full advance lifecycle | Playwright owner portal |
| 9 (Statements) | -- | Ledger-sourced generation | Finalization snapshot immutability | -- | Full review flow | -- |
| 10 (OCR) | Cache, extractors | Provider integration | Against running sidecar | -- | -- | OCRUploader component |
| 11 (Reporting) | -- | Query correctness, aggregation edge cases | Timezone handling | Dashboard handler | -- | Dashboard cards |

### Test Patterns

- **Domain tests:** Pure unit tests with no database or HTTP dependencies
- **Service tests:** Mocked repositories, verify business logic orchestration
- **Repository tests:** Real PostgreSQL via test container, verify tenant isolation via RLS
- **Handler tests:** Mocked services via interfaces, Gin test context with tenant/user middleware simulation
- **E2E tests:** Full HTTP stack against a migrated database with seeded test data
- **Frontend tests:** Vitest for composables/stores, Playwright for role-based user journeys

---

## 18. Migration Inventory

| # | Migration File | Phase | Purpose |
|---|---|---|---|
| 1 | `20260411000009_create_financial_vendors_from_contractors.sql` | 1 | Create `financial.vendors` with RLS, backfill from `maintenance.contractors` preserving UUIDs |
| 2 | `20260411000010_add_vendor_kind_filter_indexes.sql` | 1 | Composite indexes on vendor_kind |
| 3 | `20260411000011_create_financial_vendor_accounts_table.sql` | 1 | Create `financial.vendor_accounts` with RLS |
| 4 | `20260411000012_create_financial_expenses_table.sql` | 1 | Create `financial.expenses` with RLS |
| 5 | `20260411000013_create_financial_recurring_expense_schedules.sql` | 5 | Create `financial.recurring_expense_schedules` with RLS |
| 6 | `20260411000014_create_financial_owner_advances_table.sql` | 8 | Create `financial.owner_advances` with RLS |
| 7 | `20260411000015_create_financial_ledger_adjustments_table.sql` | 2b | Create `financial.ledger_adjustments` with RLS |
| 8 | `20260411000016_extend_ledger_entries_for_vendor.sql` | 2 | Widen `account_type` CHECK to include `vendor`, add source_type values |
| 9 | `20260411000018_backfill_expenses_from_owner_expenses.sql` | 1 | Copy `owner.owner_expenses` rows into `financial.expenses`, preserve IDs |
| 10 | `20260411000019_backfill_ledger_entries_from_expenses.sql` | 2 | Replay accruals for historically-approved expenses |
| 11 | `20260411000020_add_owner_statement_review_fields.sql` | 9 | Status, snapshot columns, deferral linkage on owner statements |
| 12 | `20260411000101_create_ocr_schema.sql` | 10 | Create `ocr` schema |
| 13 | `20260411000102_create_ocr_jobs_table.sql` | 10 | Create `ocr.ocr_jobs` with RLS |
| 14 | `20260411000103_create_ocr_cache_table.sql` | 10 | Create `ocr.ocr_cache` |
| 15 | `20260412000001_fix_inflated_xof_expense_amounts.sql` | Post-launch | Fix XOF amounts that were incorrectly multiplied by 100 |

---

## 19. File Reference

### Domain Layer

| File | Purpose |
|---|---|
| `internal/modules/financial/domain/expense.go` | Expense aggregate root |
| `internal/modules/financial/domain/expense_category.go` | 21 expense categories with default bearer mapping |
| `internal/modules/financial/domain/expense_bearer.go` | Bearer type enum (owner/renter/agency/passthrough) |
| `internal/modules/financial/domain/expense_status.go` | Status enum with transition map |
| `internal/modules/financial/domain/expense_source.go` | Source type enum (manual/work_order/recurring/tax/import) |
| `internal/modules/financial/domain/expense_events.go` | Domain events |
| `internal/modules/financial/domain/vendor.go` | Vendor aggregate root |
| `internal/modules/financial/domain/vendor_events.go` | Vendor domain events |
| `internal/modules/financial/domain/vendor_account.go` | VendorAccount aggregate (AP balance) |
| `internal/modules/financial/domain/owner_advance.go` | OwnerAdvance aggregate root |
| `internal/modules/financial/domain/ledger_adjustment.go` | LedgerAdjustment aggregate root |
| `internal/modules/financial/domain/recurring_expense_schedule.go` | RecurringExpenseSchedule aggregate root |

### Application Layer

| File | Purpose |
|---|---|
| `internal/modules/financial/application/services/expense_service.go` | ExpenseService (CRUD + lifecycle + ledger wiring) |
| `internal/modules/financial/application/services/vendor_service.go` | VendorService |
| `internal/modules/financial/application/services/owner_advance_service.go` | OwnerAdvanceService |
| `internal/modules/financial/application/services/ledger_adjustment_service.go` | LedgerAdjustmentService |
| `internal/modules/financial/application/services/recurring_expense_schedule_service.go` | RecurringExpenseScheduleService |
| `internal/modules/financial/application/services/ledger_service.go` | LedgerService (extended with expense posting methods) |

### Infrastructure Layer

| File | Purpose |
|---|---|
| `internal/modules/financial/infrastructure/repositories/expense_repository.go` | Expense GORM implementation |
| `internal/modules/financial/infrastructure/repositories/vendor_repository.go` | Vendor GORM implementation |
| `internal/modules/financial/infrastructure/repositories/vendor_account_repository.go` | VendorAccount GORM implementation |
| `internal/modules/financial/infrastructure/repositories/owner_advance_repository.go` | OwnerAdvance GORM implementation |
| `internal/modules/financial/infrastructure/repositories/ledger_adjustment_repository.go` | LedgerAdjustment GORM implementation |
| `internal/modules/financial/infrastructure/repositories/recurring_expense_schedule_repository.go` | RecurringExpenseSchedule GORM implementation |
| `internal/shared/infrastructure/ocr/` | Shared OCR provider, extractors, cache |
| `docker/ocr/` | OCR sidecar container (Dockerfile + docker-compose) |

### Presentation Layer

| File | Purpose |
|---|---|
| `internal/modules/financial/presentation/handlers/expense_handler.go` | Expense HTTP handlers |
| `internal/modules/financial/presentation/handlers/vendor_handler.go` | Vendor HTTP handlers |
| `internal/modules/financial/presentation/handlers/owner_advance_handler.go` | Owner advance HTTP handlers |
| `internal/modules/financial/presentation/handlers/ledger_adjustment_handler.go` | Ledger adjustment HTTP handlers |
| `internal/modules/financial/presentation/handlers/recurring_expense_schedule_handler.go` | Recurring schedule HTTP handlers |
| `internal/modules/financial/presentation/handlers/dashboard_handler.go` | Phase 11 dashboard handlers |
| `internal/modules/financial/presentation/routes/financial_routes.go` | Route registration (all expense module routes) |

### Database

| File | Purpose |
|---|---|
| `internal/infrastructure/database/migrations/20260411000009_*.sql` | Vendor tables + backfill |
| `internal/infrastructure/database/migrations/20260411000010_*.sql` | Vendor indexes |
| `internal/infrastructure/database/migrations/20260411000011_*.sql` | Vendor accounts table |
| `internal/infrastructure/database/migrations/20260411000012_*.sql` | Expenses table |
| `internal/infrastructure/database/migrations/20260411000013_*.sql` | Recurring expense schedules table |
| `internal/infrastructure/database/migrations/20260411000014_*.sql` | Owner advances table |
| `internal/infrastructure/database/migrations/20260411000015_*.sql` | Ledger adjustments table |
| `internal/infrastructure/database/migrations/20260411000016_*.sql` | Ledger entries vendor extension |
| `internal/infrastructure/database/migrations/20260411000018_*.sql` | Expense backfill from owner_expenses |
| `internal/infrastructure/database/migrations/20260411000019_*.sql` | Ledger entries backfill |
| `internal/infrastructure/database/migrations/20260411000020_*.sql` | Statement review fields |
| `internal/infrastructure/database/migrations/20260411000101_*.sql` | OCR schema |
| `internal/infrastructure/database/migrations/20260411000102_*.sql` | OCR jobs table |
| `internal/infrastructure/database/migrations/20260411000103_*.sql` | OCR cache table |
| `internal/infrastructure/database/migrations/20260412000001_*.sql` | XOF amount fix |

### Documentation

| File | Purpose |
|---|---|
| `docs/proposals/agency/expenses/holistic-expense-handling-proposal.md` | Original design proposal |
| `docs/implementation/agency/expenses/PLAN.md` | 11-phase implementation plan |
| `docs/implementation/agency/expenses/PROGRESS_TRACKER.md` | Phase completion tracking |
| `docs/architecture/expense-module-architecture.md` | This document (Version 1.0) |
| `docs/architecture/account-ledger-swad.md` | Account ledger architecture (updated with Phase 2b) |
