# Holistic Expense Handling — Proposal

**Status**: Draft (rev. 3 — added generic OCR, read-only ledger principle, statement review-and-edit flow, RESTful nesting of advance endpoints)
**Author**: Engineering
**Date**: 2026-04-11
**Related**:
- Current state review: `docs/implementation/agency/expenses/CURRENT_STATE_REVIEW.md`
- Ledger implementation plan: `docs/implementation/agency/ledger/IMPLEMENTATION_PLAN.md`

---

## 1. Problem Statement

Today, "expenses" in MAAGI exist only as a thin feature of the owner statement domain (`OwnerExpense` → `owner.owner_expenses`). The implementation is partial:

- Expenses can only be recorded *under an existing owner statement* — there is no standalone resource.
- Expenses are summed into the statement total but **never post to the account ledger** (`financial.ledger_entries`). See the "Account Ledger — No Connection" section of the current-state review.
- Declared domain events (`ExpenseRecordedEventType`, `ExpenseApprovedEventType`) are never published.
- Work-order `ActualCost` is captured but does not produce any financial entry.
- Property tax liability (`tax.ConsolidatedTaxAccount`) is isolated from the ledger.
- Recurring expenses (insurance, tax installments, HOA, subscriptions) have DB columns (`is_recurring`, `recurrence_pattern`) but no domain fields and no scheduler job.
- There is no vendor/supplier/accounts-payable concept anywhere in the codebase.
- The frontend `expenseApi.ts` calls a half-dozen endpoints that don't exist on the server and silently falls back to mock data.

The practical consequences:

1. The `financial.owner_accounts` balance and the net payable on the owner statement can drift apart because expenses bypass the ledger.
2. No GL-style audit trail exists for expenses — they cannot be reconciled, traced, or aged.
3. Completed maintenance work does not affect any owner's payout.
4. The agency has no view of its own operating expenses.
5. Tax due dates are not represented as financial obligations.

This proposal defines a **holistic expense model** that covers every source of expense the agency encounters, routes each to the correct ledger accounts, and reuses existing MAAGI infrastructure (recurring scheduler, event bus, document hub, RLS).

---

## 2. Goals & Non-Goals

### Goals

1. A single `Expense` aggregate that represents *any* cost the agency incurs or processes, regardless of source.
2. Every expense posts balanced entries to the account ledger at the moment it becomes a liability, producing a GL-grade audit trail.
3. Clear rules for who bears each expense (owner, renter, agency, or passed-through to a vendor) and how that routes through the ledger.
4. Automatic expense creation from the three natural sources already present in MAAGI: **completed work orders**, **recurring schedules**, and **tax module events**.
5. Reusable for ad-hoc manual entries and for bulk imports of historical data.
6. Full approval workflow with states, audit, and rejection — posting to the ledger only on approval.
7. Receipt attachments stored in the document hub with the same `entity_context` mechanism used by invoices/receipts.
8. Multi-currency safe (XOF default, same `domain.Money` JSONB pattern as the rest of the financial module).
9. A distinct but adjacent model for **owner advance payments** — cash disbursed to an owner ahead of rent collection, recoupable from future receipts — without misclassifying them as expenses (see §5bis).
10. All new functionality lives inside the existing `financial` module, colocated with the ledger and the accounts it posts against (see §2.5).
11. **Read-only ledger**: the ledger is a derived view of source transactions, never a write target for UI users. All changes flow in from the real business events (invoice, payment, expense, advance, adjustment) and reflect automatically (see §2.6).
12. A generic **OCR capability** shared across expenses, maintenance estimates, cheque capture, and any other document-driven flow — not an expense-only feature (see §9bis).
13. Owner statements **capture every expense automatically from the ledger** and allow the agency admin to review, edit, defer, and annotate before finalization (see §6.7).

### Non-Goals

- Budget tracking / variance analysis (may be a future phase).
- Purchase orders (POs) — the agency is not a large enough buyer to need a PO workflow.
- Payroll — out of scope; agency salaries are handled outside MAAGI.
- Foreign-currency conversion accounting — expenses are recorded in the currency they are incurred; FX rules are deferred.
- Replacing the existing commission-calculation path in `PostRentPaymentDoubleEntry` — commissions are already ledger-wired and are not reclassified as expenses.

---

## 2.5. Module Placement — This Lives Inside the `financial` Module

An earlier draft of this proposal placed a new top-level module at `internal/modules/expenses/`. On review, that decision is **reversed**. Expenses are an accounting concern and belong inside `internal/modules/financial/` alongside ledger entries, accounts, invoices, payments, and recurring schedules.

### Why not a separate module?

1. **Domain language is already financial.** Every data structure an expense touches — `LedgerEntry`, `RenterAccount`, `OwnerAccount`, `AgencyAccount`, `RecurringInvoiceSchedule`, `FinancialScheduler` — already lives in `internal/modules/financial/`. Creating a sibling module would require importing half of financial's public surface across a new module boundary.
2. **A separate module forces event-based coupling that has no benefit.** Posting to the ledger is a **direct, synchronous, transactional** operation — the expense accrual and the ledger entries must land in the same DB transaction so a mid-flight failure cannot leave an approved expense with no matching ledger row. If expenses lived in a sibling module, that transactional guarantee would either be broken (events are eventually-consistent) or would require the expense module to import the financial repository layer — at which point the boundary is fictional.
3. **Circular-dependency risk.** Owner statements, invoices, and payments all need to *read* expense data (statements display expenses, the refund flow may consume expense history). If expenses were a sibling module, `financial` would have to import `expenses` for statement rendering while `expenses` imports `financial` for ledger posting. A cycle, solved only by introducing a third shared module — overkill.
4. **The financial module already co-hosts multiple aggregates.** `invoice.go`, `payment.go`, `ledger_entry.go`, `renter_account.go`, `owner_account.go`, `agency_account.go`, `recurring_schedule.go` all sit side-by-side in `internal/modules/financial/domain/`. Adding `expense.go`, `vendor.go`, `vendor_account.go`, and `owner_advance.go` follows the same pattern. The module is organized by aggregate, not by sub-feature.
5. **Cohesion over separation when the bounded context is the same.** Expenses, invoices, and payments are all events on the same ledger. They are not a separate bounded context — they are three kinds of entries in the same book. DDD says split when the ubiquitous language diverges. Here it does not.

### What moves, what stays

The only things that move out of the `owner` module are:
- `owner.OwnerExpense` domain type → `financial.Expense` (with broader scope than owner-attributable)
- `owner.owner_expenses` table → `financial.expenses` (via backfill migration; old table retired after deprecation window)

Nothing else shifts. The owner module keeps its statement aggregate, its financial-integration service facade, and its public API. The statement service now pulls expense totals from the ledger (via the new `ExpenseService`) instead of from its own child collection.

### Revised package layout

```
internal/modules/financial/
├── domain/
│   ├── ledger_entry.go              (existing)
│   ├── renter_account.go            (existing)
│   ├── owner_account.go             (existing)
│   ├── agency_account.go            (existing)
│   ├── invoice.go                   (existing)
│   ├── payment.go                   (existing)
│   ├── recurring_schedule.go        (existing)
│   ├── expense.go                   (NEW)
│   ├── expense_events.go            (NEW)
│   ├── vendor.go                    (NEW)
│   ├── vendor_account.go            (NEW)
│   ├── recurring_expense_schedule.go (NEW)
│   └── owner_advance.go             (NEW — see §5bis)
├── application/services/
│   ├── ledger_service.go            (existing — extend with expense posting methods)
│   ├── invoice_service.go           (existing)
│   ├── payment_service.go           (existing)
│   ├── expense_service.go           (NEW)
│   ├── vendor_service.go            (NEW)
│   └── owner_advance_service.go     (NEW)
├── infrastructure/
│   ├── repositories/                (extend with expense_repository.go, vendor_repository.go, etc.)
│   └── scheduler/
│       └── financial_scheduler.go   (existing — add RecurringExpenseGenerationCron job)
└── interfaces/http/
    └── handlers/
        ├── expense_handler.go       (NEW)
        ├── vendor_handler.go        (NEW)
        └── owner_advance_handler.go (NEW)
```

This keeps the ledger service as the single point of truth for all postings, avoids cross-module transactional handoffs, and leaves the `owner` module free to consume expense totals through a clean service call.

---

## 2.6. The Ledger Is Read-Only (in the UI)

Today the ledger has a writable surface — `PostLedgerEntryModal.vue` and the manual owner-credit / owner-debit / payout REST endpoints — that lets an agency user post entries directly into `financial.ledger_entries` without an underlying business transaction. This is a **design smell** and this proposal takes the opportunity to close it.

### The principle

> **The ledger is a derived, append-only view of source transactions. UI users never write to it directly. Every entry arrives because some real business event happened: an invoice was issued, a payment was recorded, an expense was approved, an advance was disbursed, or an authorized adjustment was booked.**

### Why this matters

1. **Integrity**. A ledger entry posted from a modal has no source document, no approval trail, no idempotency key, and no way to explain *why* it exists two years later during an audit. A ledger entry that comes from an `Invoice` or `Payment` always has a traceable `source_type` + `source_id` and is reconstructible from its origin.
2. **Double-entry preservation**. Manual one-sided posts break the balanced-transaction guarantee that `PostRentPaymentDoubleEntry` carefully maintains. They also silently diverge account balances that should net to zero across counterparties.
3. **Auditability**. External auditors expect that every line in the GL traces back to a source document. Manual posts are effectively "trust me" entries and are the first things auditors flag.
4. **Training & operations**. Staff turnover in agencies is real. A UI that lets any authorized user debit an owner account with a free-form description is a footgun — mistakes are easy to make, hard to trace, and sometimes impossible to reverse cleanly.
5. **Reconciliation**. When the ledger is read-only, "reconcile the ledger against source records" is trivially `SELECT COUNT(*) FROM ledger_entries WHERE source_id IS NULL` — which must always return zero.

### What this changes

| Surface | Today | After |
|---|---|---|
| `PostLedgerEntryModal.vue` | Free-form ledger post | **Removed.** Replaced by the appropriate source-transaction flow (record expense, record payment, create adjustment). |
| Manual owner-credit endpoint | Direct ledger insert | Delegates to a new `LedgerAdjustmentService` that creates a modeled, approvable adjustment record — which then posts to the ledger via the normal channel. |
| Manual owner-debit endpoint | Direct ledger insert | Same — routed through `LedgerAdjustmentService`. |
| Manual payout endpoint | Direct ledger insert | Routed through `OwnerPayoutService` (new thin service) with explicit `OwnerPayout` aggregate. Creates an approvable record, then posts on approval. |
| Ledger detail view | Read + write | **Read-only.** Filterable, exportable, drill-down to source, but no edit/delete/create actions. |

### The escape hatch: `LedgerAdjustment`

Real life has corrections. A cash receipt was misrecorded as 500 000 instead of 50 000. An invoice that should never have existed was posted last year and the customer has been gone for six months. These legitimate needs do **not** justify a free-form ledger writer — they justify a modeled, auditable, reversible correction primitive.

```go
type LedgerAdjustment struct {
    domain.Entity

    // What is being adjusted
    TargetAccountID   domain.ID
    TargetAccountType string           // "renter" | "owner" | "agency" | "vendor"
    CounterpartyAccountID   *domain.ID  // required for balanced transactions
    CounterpartyAccountType *string

    // Amounts & direction
    Amount          domain.Money
    EntryType       LedgerEntryType   // charge, payment, credit, debit, refund, write_off
    Description     string            // required, non-empty, ≥20 chars

    // Traceability
    Reason          AdjustmentReason  // enum: data_entry_error, legal_settlement, migration_correction, bank_reconciliation, other
    ReferencedEntryID *domain.ID      // optional: the original bad entry being corrected
    SupportingDocumentIDs []domain.ID // at least one document is required (scanned authorization)

    // Lifecycle
    Status          AdjustmentStatus  // draft | pending_approval | approved | rejected | posted | reversed
    CreatedBy       domain.ID
    ApprovedBy      *domain.ID
    ApprovedAt      *time.Time
    PostedAt        *time.Time
    ReversedAt      *time.Time

    // Ledger linkage
    TransactionID   *domain.ID        // set once posted
}
```

**Rules enforced by `LedgerAdjustmentService`**:

- An adjustment **always** produces a balanced transaction (target + counterparty). No one-sided posts.
- Approval is required for all adjustments — no auto-approve, regardless of amount.
- Supporting documentation is mandatory. An adjustment with zero attached documents cannot be submitted.
- Adjustments above a per-tenant threshold require a second approver (four-eyes principle).
- An adjustment can be **reversed** (not deleted). Reversal creates a mirror adjustment with signs flipped and `ReferencedEntryID` pointing at the original posted transaction.
- Adjustments referencing a prior period (before the last finalized owner statement) must explicitly flag "re-open prior period" and notify affected owners.

This turns what used to be "click a button in the ledger modal" into a deliberate, auditable workflow — which is the right trade-off for an operation that is always rare and always sensitive.

### UI impact on the existing ledger views

- `LedgerListView.vue` keeps all its filtering, grouping, and pagination but loses any "New entry" CTA.
- Each row gains a "View source" action that navigates to the originating invoice / payment / expense / advance / adjustment.
- A new top-level navigation item "Adjustments" appears under the Financial dashboard for users with the `ledger:adjust` permission.
- The existing `PostLedgerEntryModal.vue` is replaced by `RecordAdjustmentView.vue` — similar form fields but wrapped in the full adjustment lifecycle (draft → approval → posting).

### Migration

The read-only refactor is not coupled to the expense module — it's a cleanup that becomes possible once expenses are ledger-wired, because at that point the manual-post endpoints are only used for corrections. The refactor gets its own phase (Phase 2b — see §10) so it can be shipped independently and rolled back if it reveals a workflow we didn't anticipate.

---

## 3. Expense Taxonomy

Expenses in a property-management agency fall into **three orthogonal dimensions**:

### 3.1 Who bears the cost (determines ledger routing)

| Bearer | Examples | Ledger effect |
|---|---|---|
| **Owner** | Property repairs, insurance premium, property tax, HOA fees, utilities paid by agency on behalf of owner, agency management fee charged to owner | Debit `OwnerAccount` (reduces what agency owes owner), credit `VendorAccount` or `AgencyAccount` |
| **Renter** | Security-deposit deductions, damages, utility back-charges | Debit `RenterAccount` (increases tenant debt), credit `OwnerAccount` or `VendorAccount` |
| **Agency** | Office rent, software subscriptions, marketing, professional services, bank fees | Debit `AgencyAccount` (reduces net income), credit `VendorAccount` or cash |
| **Pass-through / reimbursable** | Emergency repair paid by agency and later billed back to the owner | Two-step: record agency cash-out first, then reclassify to owner on reimbursement |

### 3.2 How the expense is created (determines automation surface)

| Source | Trigger | Automation |
|---|---|---|
| **Maintenance** | Work order reaches `completed` with `ActualCost` set | Automatic — via event handler |
| **Recurring schedule** | Monthly/quarterly/annual cron (insurance, HOA, subscriptions, tax installments) | Automatic — via `FinancialScheduler` extension |
| **Tax module** | Tax assessment published, installment due date reached | Automatic — via event handler |
| **Manual entry** | Agency user records a one-off bill in the UI | Explicit UI flow |
| **Bulk import** | Legacy/combo CSV import | Batch creation, same validation as manual entry |

### 3.3 Lifecycle status (determines when it hits the ledger)

```
draft ──► pending_approval ──► approved ──► paid
                  │                 │
                  ▼                 ▼
               rejected          voided
```

- **draft**: in-progress entry, not yet submitted. Not on the ledger.
- **pending_approval**: submitted, awaiting approver. Not on the ledger.
- **approved**: accounting recognizes the liability. **Ledger entries are posted here** (accrual).
- **paid**: the vendor/owner has been settled. **A second ledger entry closes the payable** (cash out).
- **rejected** / **voided**: terminal. If it had been approved, a reversing ledger entry is posted to undo the original.

Expenses created from automatic sources (maintenance, recurring, tax) may skip `draft` and land directly in `pending_approval` or `approved` depending on configuration (see §6.3).

---

## 4. Target Domain Model

### 4.1 `Expense` aggregate (new)

Lives in `internal/modules/financial/domain/expense.go` (see §2.5 for the rationale).

```go
type Expense struct {
    domain.Entity // id, tenant_id, audit

    // Classification
    Category      ExpenseCategory // enum — see §4.2
    Subcategory   string          // free-form, validated per category
    Description   string
    Reference     string          // external invoice/bill reference

    // Financial
    Amount        domain.Money
    TaxAmount     *domain.Money   // VAT/TVA portion, optional
    TotalAmount   domain.Money    // Amount + TaxAmount

    // Attribution (who bears it)
    BearerType    ExpenseBearerType // owner | renter | agency | passthrough
    BearerID      *domain.ID        // owner_id / renter_id / nil for agency
    PropertyID    *domain.ID        // optional, required for owner-attributable
    UnitID        *domain.ID        // optional
    LeaseID       *domain.ID        // optional, for renter-attributable

    // Source (how it was created)
    SourceType    ExpenseSourceType // manual | work_order | recurring | tax | import
    SourceID      *domain.ID        // e.g. work_order_id, recurring_schedule_id

    // Vendor / payee
    VendorID      *domain.ID
    VendorName    string            // denormalized snapshot

    // Lifecycle
    Status        ExpenseStatus
    IncurredDate  time.Time         // when the expense was incurred
    DueDate       *time.Time        // when payment is due
    PaidDate      *time.Time

    // Approval
    ApprovedBy    *domain.ID
    ApprovedAt    *time.Time
    RejectedBy    *domain.ID
    RejectedAt    *time.Time
    RejectionNote string

    // Ledger linkage
    AccrualTransactionID *domain.ID // set when Status moves to approved
    PaymentTransactionID *domain.ID // set when Status moves to paid
    VoidTransactionID    *domain.ID // set when voided after approval

    // Documents
    Receipts      []domain.ID       // file IDs in the documents module

    // Recurring linkage
    RecurringScheduleID *domain.ID
}
```

### 4.2 Category enum (closed set)

A closed enum avoids the current free-form `Category` string that the frontend already enumerates without validation.

```go
type ExpenseCategory string
const (
    // Property operations (usually owner-bearer)
    CategoryMaintenance     ExpenseCategory = "maintenance"
    CategoryRepair          ExpenseCategory = "repair"
    CategoryInsurance       ExpenseCategory = "insurance"
    CategoryUtilities       ExpenseCategory = "utilities"
    CategoryHOAFees         ExpenseCategory = "hoa_fees"
    CategoryPropertyTax     ExpenseCategory = "property_tax"
    CategoryLandTax         ExpenseCategory = "land_tax"
    CategoryCleaning        ExpenseCategory = "cleaning"
    CategorySecurity        ExpenseCategory = "security"
    CategoryGardening       ExpenseCategory = "gardening"

    // Agency management (agency-bearer)
    CategoryOfficeRent      ExpenseCategory = "office_rent"
    CategorySoftware        ExpenseCategory = "software_subscription"
    CategoryMarketing       ExpenseCategory = "marketing"
    CategoryLegal           ExpenseCategory = "professional_legal"
    CategoryAccounting      ExpenseCategory = "professional_accounting"
    CategoryBankFees        ExpenseCategory = "bank_fees"
    CategoryOfficeSupplies  ExpenseCategory = "office_supplies"
    CategoryTravel          ExpenseCategory = "travel"

    // Renter-attributable
    CategoryDamage          ExpenseCategory = "damage"
    CategoryLatePenalty     ExpenseCategory = "late_penalty" // usually via invoice, but fallback

    // Catch-all
    CategoryOther           ExpenseCategory = "other"
)
```

Each category has a **default bearer** that the UI pre-fills but the user can override (e.g. the agency may absorb a small repair).

### 4.3 New account type: `VendorAccount`

To preserve true double-entry, add a fourth account type alongside `RenterAccount`, `OwnerAccount`, `AgencyAccount`. A `VendorAccount` represents a supplier / contractor / utility company the agency has a payable relationship with.

```go
type VendorAccount struct {
    domain.Entity
    VendorID    domain.ID
    VendorName  string
    Balance     domain.Money  // positive = agency owes vendor
    Status      VendorAccountStatus
    Category    string        // contractor, utility, insurer, landlord, tax_authority, other
    TaxID       string        // for 1099-equivalent reporting
    BankDetails *VendorBankDetails
}
```

**Balance semantics**: positive = agency owes vendor (mirror of owner account). A new approved expense **credits** the vendor (balance increases). A paid expense **debits** the vendor (balance decreases, matching a cash outflow from the agency).

Vendors are optional: an ad-hoc expense may leave `VendorID` nil and post the credit leg directly to the agency account's cash category instead.

Extend the ledger `account_type` constraint to include `"vendor"`.

### 4.4 Reconciliation with the existing `Contractor` concept

**MAAGI already has a vendor-like concept — it's called `Contractor`, and it lives in the maintenance module.** This proposal does **not** introduce a second, parallel identity system. Instead, `Vendor` becomes the **unified identity + financial layer**, and the existing `Contractor` record becomes a **specialized profile** on top of it that captures maintenance-specific concerns.

#### What exists today

The `internal/modules/maintenance/domain/contractor.go` aggregate is rich: a 66-field struct covering identity, business type, licensing, tax ID, insurance, certifications, bank-adjacent fields (hourly rate, minimum charge, payment terms), service areas, specialties, availability schedule, performance metrics (rating, completed jobs, on-time completion), status machine (`active → inactive → suspended → blacklisted`), and onboarding stages. It has 20 HTTP endpoints under `/api/v1/maintenance/contractors`, an `ContractorSelectionService`, `ContractorPerformanceService`, `ContractorOnboardingService`, and is referenced from `WorkOrder.ContractorID`.

In other words: the maintenance module already has vendors, it just calls them contractors, models only one kind of supplier (the kind that performs work), and doesn't know how to post a payable balance to the ledger.

Deleting it and replacing with a new `Vendor` would be hostile, break 20 live endpoints, lose rich fields (specialties, ratings, availability), and waste the onboarding workflow that's already built. That's not happening.

#### What we do instead

**Split the contractor concept along the natural seam**: identity + money on one side, maintenance-specific behaviour on the other.

```
┌─────────────────────────────────────────────┐
│ financial.vendors                           │  ← NEW, identity + financial
│  id, tenant_id                              │
│  display_name, legal_name                   │
│  business_type (enum)                       │
│  tax_id                                     │
│  email, phone, address (JSONB)              │
│  bank_details (JSONB)                       │
│  payment_terms                              │
│  vendor_kind (enum: contractor | utility |  │
│     insurer | tax_authority | software |    │
│     professional_services | other)          │
│  status (active | suspended | closed)       │
│  created_at, updated_at, ...                │
└──────────────┬──────────────────────────────┘
               │ 1:1 (optional — only when kind=contractor)
               ▼
┌─────────────────────────────────────────────┐
│ maintenance.contractors                     │  ← EXISTING, slimmed down
│  id = vendor_id                             │  (same UUID, PK = FK)
│  specialties (JSONB)                        │
│  service_areas (JSONB)                      │
│  certifications (JSONB)                     │
│  insurance_info (JSONB)                     │
│  license_number, license_expiry             │
│  availability_schedule (JSONB)              │
│  emergency_available                        │
│  rating, completed_jobs                     │
│  preferred_vendor                           │
│  hourly_rate, minimum_charge                │
│  notes, tags                                │
│  verified, verified_at                      │
└─────────────────────────────────────────────┘
```

**Fields that move** (from `maintenance.contractors` to `financial.vendors`): `company_name` (→ `display_name`), `contact_name`, `email`, `phone`, `secondary_phone`, `website`, `address`, `business_type`, `tax_id`, `payment_terms`, `status`, `created_at`, `updated_at`, `created_by`, `updated_by`.

**Fields that stay** on `maintenance.contractors` (purely maintenance concerns): `specialties`, `service_areas`, `certifications`, `insurance_info`, `license_number`, `license_expiry`, `hourly_rate`, `minimum_charge`, `availability_schedule`, `emergency_available`, `rating`, `completed_jobs`, `preferred_vendor`, `verified`, `verified_at`, `notes`, `tags`.

**Fields that are duplicated temporarily** during the migration window: the moved fields stay on `maintenance.contractors` as shadow columns until the Go domain layer is fully cut over, at which point a follow-up Goose migration drops them. This lets the refactor land in small pieces.

#### Preserved UUID identity

A contractor's existing UUID becomes the primary key of both the `financial.vendors` row and the `maintenance.contractors` row. The two rows always share the same `id`. This means:

- `WorkOrder.ContractorID` continues to work unchanged — it now doubles as a vendor ID.
- `Expense.VendorID` pointing at a contractor-backed vendor is a simple UUID match.
- Any external reference to a contractor ID remains valid. No UUID remapping, no fragile lookup tables.

#### Vendor kinds

The `financial.vendors` table adds a `vendor_kind` enum to tell the UI and the service layer what sort of supplier this is:

```go
type VendorKind string
const (
    VendorKindContractor            VendorKind = "contractor"
    VendorKindUtility               VendorKind = "utility"
    VendorKindInsurer               VendorKind = "insurer"
    VendorKindTaxAuthority          VendorKind = "tax_authority"
    VendorKindSoftware              VendorKind = "software"
    VendorKindProfessionalServices  VendorKind = "professional_services"
    VendorKindLandlord              VendorKind = "landlord"
    VendorKindHOA                   VendorKind = "hoa"
    VendorKindOther                 VendorKind = "other"
)
```

When `vendor_kind = 'contractor'`, there **must** be a matching `maintenance.contractors` row. When `vendor_kind` is anything else, no contractor profile exists and `JOIN maintenance.contractors` returns `NULL` — which is fine because the expense flow never needs contractor-specific fields.

#### Service layer wiring

- **`ContractorService.CreateContractor()`** (existing) is updated to create the `vendors` row first, then the `contractors` row, in the same DB transaction. Failure in either rolls both back. The existing request DTO and the existing `POST /api/v1/maintenance/contractors` endpoint stay **unchanged** externally — it's the same call, with a slightly different internal choreography.
- **`VendorService.Create()`** (new) creates a vendor-only row for non-contractor suppliers. It refuses to create a `vendor_kind = 'contractor'` row — contractor creation must go through `ContractorService` so the maintenance profile is also populated.
- **`VendorService.GetByID()`** returns the base vendor record; maintenance-specific fields require a separate call to `ContractorService` (or a deliberate JOIN).
- **`ContractorService.GetContractor()`** returns the full fused view (vendor fields + contractor profile fields) so existing callers see the same DTO shape they always have.
- **`WorkOrder` assignment** looks up contractors via `ContractorService` (unchanged).
- **Expense recording** looks up vendors via `VendorService`. A contractor shows up in the vendor autocomplete like any other supplier — the UI distinguishes kinds visually but the data path is the same.

#### API reconciliation

The existing endpoints under `/api/v1/maintenance/contractors` **all stay**. None are deprecated. They remain the canonical way to manage contractors — with specialties, ratings, availability, and onboarding — because that's what they're good at.

The new `/api/v1/vendors` endpoints (§7.3) cover **all** vendors, including contractors when listed at the vendor layer (for the expense recording flow, payables reporting, and the vendor-payable-balance dashboard). Overlap is intentional and benign:

| Endpoint | Purpose | Returns |
|---|---|---|
| `GET /api/v1/maintenance/contractors` | Maintenance-centric list: "who can fix the plumbing next week?" | Full contractor DTO with specialties, availability, rating |
| `GET /api/v1/vendors` | Financial-centric list: "who do we owe money to?" | Lean vendor DTO with balance, kind, tax ID |
| `GET /api/v1/vendors/:id` | Base vendor identity + financial fields | Vendor DTO only |
| `GET /api/v1/maintenance/contractors/:id` | Full fused view for maintenance dashboards | Vendor + contractor profile |
| `POST /api/v1/vendors` | Create a non-contractor vendor (insurer, utility, etc.) | 400 if `kind=contractor` is passed — must use the contractor endpoint |
| `POST /api/v1/maintenance/contractors` | Create a contractor (also creates vendor row under the hood) | Unchanged DTO |
| `GET /api/v1/vendors/:id/account` | Vendor ledger account (balance, payable aging) | Works for any vendor, contractor or not |
| `GET /api/v1/vendors/:id/expenses` | Expense history against this vendor | Works for any vendor, contractor or not |

The `vendor_id` returned by `/maintenance/contractors/:id` and the `id` returned by `/vendors/:id` are the same UUID, so cross-API links work trivially.

#### Frontend reconciliation

The existing maintenance contractors UI stays put — property managers use it to pick contractors for work orders, to rate them, to check availability, to manage onboarding.

The new vendor UI (§9.1) has two entry points:

- **"Vendors" list** at `/vendors` — shows every vendor with a `vendor_kind` filter chip. When a user filters to "Contractors" and clicks through, the detail view deep-links into the existing maintenance contractor detail screen rather than showing a half-empty vendor page.
- **Vendor autocomplete** inside the expense recording form — shows all vendors including contractors. A contractor result displays a small "Contractor" badge so the user knows this is the same plumber they assigned to a work order last week.

No feature ships a "Contractors (financial)" tab that duplicates the existing maintenance screens. The rule is: if it's about *doing work*, it lives under maintenance; if it's about *paying someone*, it lives under vendors; and contractors naturally span both without duplicating data.

#### Migration (Goose)

| Migration | Purpose |
|---|---|
| `20260411000009_create_financial_vendors_from_contractors.sql` | Create `financial.vendors` table with RLS; backfill one vendor row per existing `maintenance.contractors` row using the same UUID, copying identity and financial fields; set `vendor_kind = 'contractor'` for every backfilled row. |
| `20260411000010_add_vendor_kind_filter_indexes.sql` | Add indexes on `vendor_kind`, `status`, and a composite index on `(tenant_id, vendor_kind, status)` for common filter queries. |
| *(later, after Go cut-over)* | A future Goose migration drops the duplicated identity columns from `maintenance.contractors` once every code path reads them from `financial.vendors`. This is deliberately deferred so the refactor can land in small, reviewable pieces. |

The backfill preserves UUIDs, is idempotent (skips any contractor row that already has a matching vendor), runs in a single transaction per tenant, and does not touch `WorkOrder.ContractorID` at all — that column simply starts pointing at rows that now also exist in `financial.vendors`.

#### What this buys us

1. **No duplicate vendor identities**. A plumber hired for a work order and invoicing the agency for parts is one row in `financial.vendors`, not two.
2. **Ledger-aware contractors**. Completing a work order auto-creates an expense (§6.1) that posts to the contractor's vendor account — closing the loop from work assignment to financial settlement.
3. **Non-contractor vendors get first-class treatment**. An insurance company, a utility, or a tax authority is no longer forced into a "contractor" row with empty specialty arrays.
4. **The existing 20 maintenance endpoints keep working**, zero external breakage.
5. **Future consolidation is optional**. If a later product decision wants to unify the two UIs entirely, the data model already supports it. If not, the split-by-concern layout stays natural.

---

## 5. Ledger Posting Rules

All ledger postings follow the existing `LedgerService` pattern (`internal/modules/financial/application/services/ledger_service.go`), which already supports balanced transactions via `TransactionID` grouping. Every posting described below groups its legs under a single `TransactionID`.

New `SourceType` values on `ledger_entries.source_type`: `"expense_accrual"`, `"expense_payment"`, `"expense_void"`.

### 5.1 Owner-bearer expense (e.g. roof repair)

**On approval** (accrual):
```
Debit  OwnerAccount.balance  -amount   (reduces what agency owes owner)
Credit VendorAccount.balance  +amount   (agency now owes vendor)
TransactionID = T1, SourceType = "expense_accrual", SourceID = expense.id
```

**On payment** (cash out):
```
Debit  VendorAccount.balance  -amount   (agency has paid vendor, payable cleared)
Debit  AgencyAccount.balance  -amount   (cash out from agency)
TransactionID = T2, SourceType = "expense_payment"
```

The two entries are balanced against each other: agency cash decreases, vendor payable clears.

### 5.2 Agency-bearer expense (e.g. office rent)

**On approval**:
```
Debit  AgencyAccount.balance  -amount   (recognized expense, reduces net income)
Credit VendorAccount.balance  +amount
```

**On payment**:
```
Debit  VendorAccount.balance  -amount
(cash-out leg already reflected at accrual; or track via separate "cash" sub-account if needed)
```

### 5.3 Renter-bearer expense (e.g. security-deposit damage deduction)

**On approval**:
```
Debit  RenterAccount.balance  +amount   (renter now owes it — increases debt)
Credit OwnerAccount.balance   +amount   (owner will receive it)
```

This reuses the existing charge-renter / credit-owner pattern from `PostRentPaymentDoubleEntry` but with a different source type.

### 5.4 Pass-through / reimbursable expense

Two-phase:

**Phase 1 — Agency pays vendor upfront**:
```
Debit  AgencyAccount.balance  -amount
Credit VendorAccount.balance  +amount   (then immediately settled on payment)
```

**Phase 2 — Reimbursed by owner** (creates a linked companion expense with bearer=owner):
```
Debit  OwnerAccount.balance   -amount
Credit AgencyAccount.balance  +amount   (agency cash recovered)
```

### 5.5 Void / reversal

If an approved expense is later voided, post a mirror transaction with all signs flipped, referencing `VoidTransactionID`. Never delete the original entries — ledger entries are immutable.

---

## 5bis. Owner Advance Payments — Related but Distinct

An owner advance is **not an expense**. It is a disbursement from agency cash to an owner, paid *ahead of* — and secured against — future rent the agency will collect on that owner's behalf. Treating it as an expense would misclassify it in every report (expenses are costs consumed; an advance is a receivable the agency expects to recoup).

This section defines a separate concept: the `OwnerAdvance` aggregate, which lives next to `Expense` in the financial module and shares the same ledger but has its own lifecycle.

### 5bis.1 Why it needs its own aggregate

The `OwnerAccount.Balance` already carries negative-balance semantics ("negative = owner owes agency", per the current-state review) and could in principle represent an advance as a plain negative balance. But that's not enough, because:

1. **Lifecycle is distinct.** Advances move through `requested → approved → disbursed → partially_recouped → fully_recouped` (with optional `written_off`). The owner account balance has no concept of these stages.
2. **Recoupment needs a rule.** When the next rent arrives, does the agency hold back 100% until the advance is cleared, or only 50% so the owner still receives something? That policy is per-advance, not per-account.
3. **Reporting requires separation.** "How much is currently outstanding in advances across all owners?" cannot be answered from a simple balance sum — some owners may have negative balances for other reasons (overpayments, commission adjustments).
4. **Approval is different from expense approval.** An advance is exposure to the agency's cash; many agencies restrict approval to the agency admin role even when expense approval is delegated to property managers.
5. **Interest and fees.** Some agencies charge an administrative fee or interest on advances. That fee is itself an `Expense` (agency income), conceptually distinct from the principal.

### 5bis.2 Domain model

```go
type OwnerAdvance struct {
    domain.Entity

    OwnerID         domain.ID
    PropertyID      *domain.ID       // optional; advance may be scoped to one property or owner-wide

    // Amounts
    PrincipalAmount domain.Money     // requested / disbursed
    FeeAmount       *domain.Money    // optional administrative fee (creates a separate Expense)
    OutstandingAmount domain.Money   // principal remaining after recoupments

    // Lifecycle
    Status          OwnerAdvanceStatus
    RequestedAt     time.Time
    ApprovedAt      *time.Time
    ApprovedBy      *domain.ID
    DisbursedAt     *time.Time
    FullyRecoupedAt *time.Time

    // Recoupment policy
    RecoupmentMode  RecoupmentMode   // full | percentage | fixed_amount
    RecoupmentRate  *int             // when mode=percentage: 1..100
    RecoupmentFixed *domain.Money    // when mode=fixed_amount: subtract this per rent receipt

    // Ledger linkage
    DisbursementTransactionID *domain.ID
    RecoupmentEntries         []AdvanceRecoupmentEntry

    // Notes
    Reason          string           // why was the advance requested
    Notes           string
    Attachments     []domain.ID      // optional: owner's signed request form
}

type OwnerAdvanceStatus string
const (
    AdvanceRequested         OwnerAdvanceStatus = "requested"
    AdvanceApproved          OwnerAdvanceStatus = "approved"
    AdvanceRejected          OwnerAdvanceStatus = "rejected"
    AdvanceDisbursed         OwnerAdvanceStatus = "disbursed"
    AdvancePartiallyRecouped OwnerAdvanceStatus = "partially_recouped"
    AdvanceFullyRecouped     OwnerAdvanceStatus = "fully_recouped"
    AdvanceWrittenOff        OwnerAdvanceStatus = "written_off"
)

type RecoupmentMode string
const (
    RecoupmentFull       RecoupmentMode = "full"        // hold back 100% of future rent until cleared
    RecoupmentPercentage RecoupmentMode = "percentage"  // hold back N% of each rent receipt
    RecoupmentFixedMode  RecoupmentMode = "fixed_amount" // hold back a flat amount per month
)

type AdvanceRecoupmentEntry struct {
    ID               domain.ID
    AdvanceID        domain.ID
    PaymentID        domain.ID        // the rent payment that triggered recoupment
    Amount           domain.Money     // amount recouped from this payment
    RemainingAfter   domain.Money     // outstanding balance after this recoupment
    RecoupedAt       time.Time
    TransactionID    domain.ID        // ledger transaction
}
```

### 5bis.3 Ledger posting

**On approval + disbursement** (balanced transaction):

```
Debit  OwnerAccount.balance  -principal   (owner balance drops, possibly negative)
Debit  AgencyAccount.balance -principal   (cash out from agency)
TransactionID = T1
SourceType = "owner_advance_disbursement"
SourceID = owner_advance.id
```

No vendor is involved — the payee is the owner themselves. Unlike an expense, there is no `VendorAccount` leg.

**Optional fee leg** (if `FeeAmount != nil`) — post a standard `Expense{category=bank_fees, bearer=owner}` in the same transaction so the fee is recorded as income against the owner, not a separate cash flow.

**On rent receipt** (automatic recoupment): when `PaymentService.RecordRentPayment()` runs, it checks for open advances against the same `OwnerID` before posting the normal rent double-entry. If found, it splits the owner-credit leg:

```
Rent payment = 500 000 XOF
Outstanding advance = 300 000 XOF, mode = full
Commission rate = 10%

Standard double-entry (unchanged):
  Credit RenterAccount  +500k  (renter debt paid down)

Modified owner-side leg:
  Net rent to owner = 500k - 10% commission = 450k
  Recouped against advance = min(300k, 450k) = 300k
  → Credit OwnerAccount  +150k   (net of commission and recoupment)
  → OwnerAdvance transitions: partially_recouped → fully_recouped
  → New AdvanceRecoupmentEntry recorded

Agency leg (unchanged): +50k commission income
```

The recoupment is a **ledger bookkeeping split**, not a new set of entries. The owner's net credit is smaller because the advance gets settled first. This matches the natural accounting — the advance is just a prior draw against the same income stream.

**Percentage mode example**: rent 500k, commission 50k, net 450k, advance 300k at 50% rate → recoup `min(300k, 450k * 0.5)` = 225k → owner credit = 450k - 225k = 225k → advance outstanding → 75k.

### 5bis.4 Categorization in the UI

Owner advances are **not** shown under "Expenses" in any UI surface. They get their own navigation entry and their own ledger-view filter:

- **Owner detail** → a new "Advances" tab (distinct from "Expenses" and "Statements")
- **Financial Dashboard** → KPI card: "Outstanding advances" (sum of all `outstanding_amount` across active advances)
- **Agency Dashboard** → "Exposure from owner advances" prominently displayed since it represents agency cash tied up in receivables
- **Ledger view** → entries with `source_type = 'owner_advance_disbursement'` or `source_type = 'owner_advance_recoupment'` display with a distinct colour/icon and link back to the advance record

### 5bis.5 Reporting

A dedicated report surfaces:

| Column | Source |
|---|---|
| Owner | `owner.owners.name` |
| Principal | `owner_advance.principal_amount` |
| Outstanding | `owner_advance.outstanding_amount` |
| Disbursed | `owner_advance.disbursed_at` |
| Days outstanding | `NOW() - disbursed_at` |
| Recoupment mode | `owner_advance.recoupment_mode` + rate |
| Estimated clearance | computed from historical rent cadence |
| Status | `owner_advance.status` |

Aging buckets (0-30, 31-60, 61-90, 90+) match the existing renter-account aging report pattern.

### 5bis.6 API surface

All advance endpoints are nested under their parent owner, matching the existing resource-nesting pattern used elsewhere in the API (e.g. `/owners/:id/statements`, `/owners/:id/properties`). Cross-owner aggregate views live under an admin-scoped prefix.

**Agency-facing (nested under owner)**:

```
GET    /api/v1/owners/:owner_id/advances                        List this owner's advances
POST   /api/v1/owners/:owner_id/advances                        Create (request)
GET    /api/v1/owners/:owner_id/advances/:advance_id            Detail (with recoupment history)
PATCH  /api/v1/owners/:owner_id/advances/:advance_id            Update (draft only)
POST   /api/v1/owners/:owner_id/advances/:advance_id/approve    Approve + disburse (posts ledger)
POST   /api/v1/owners/:owner_id/advances/:advance_id/reject     Reject
POST   /api/v1/owners/:owner_id/advances/:advance_id/write-off  Write off outstanding balance
GET    /api/v1/owners/:owner_id/advances/:advance_id/ledger     Ledger entries for this advance
```

**Agency-wide aggregates** (agency admin / finance manager role — enforced by middleware):

```
GET    /api/v1/owners/advances                                  Cross-owner list with filters & pagination
GET    /api/v1/owners/advances/statistics                       Total outstanding exposure, counts by status
GET    /api/v1/owners/advances/aging                            Aging report (0-30, 31-60, 61-90, 90+)
```

The `/api/v1/owners/advances` path uses the `owners` collection root as a namespace for aggregate owner-related resources. The Gin router resolves this cleanly because:

- Static routes are matched before parameterized routes, so `/owners/advances` binds to the static handler before the `/owners/:id` handler can see it.
- Owner IDs are UUIDs, so the literal string `advances` can never collide with an owner ID at runtime.

Authorization is applied via role middleware, not via URL namespacing — there is no `/admin/` prefix convention in MAAGI. The aggregate endpoints are simply gated by the same permission checks used for other finance-manager surfaces.

**Owner portal — self-service** (matching the existing `/owners/me/*` convention for the owner portal):

```
GET    /api/v1/owners/me/financial/advances                     Owner sees their own advances
POST   /api/v1/owners/me/financial/advances                     Owner requests a new advance
GET    /api/v1/owners/me/financial/advances/:advance_id         Detail (read-only from owner's side)
GET    /api/v1/owners/me/financial/advances/:advance_id/recoupments  Recoupment timeline
```

The `/owners/me/*` endpoints are powered by the same service methods as the agency-facing endpoints; they differ only in authorization — the caller's identity is used to derive `owner_id` and every query is automatically scoped to that owner. This prevents the common mistake of exposing a generic list endpoint to the owner portal with an insufficient filter.

### 5bis.7 Relationship to the `Expense` aggregate

They are siblings, not a hierarchy:

| Concept | Aggregate | Accounts touched | Recoupable? |
|---|---|---|---|
| Expense (owner-bearer) | `Expense` | Owner ←→ Vendor | No — it's a cost |
| Expense (agency-bearer) | `Expense` | Agency ←→ Vendor | No |
| Expense (renter-bearer) | `Expense` | Renter ←→ Owner | Via rent collection |
| Owner advance | `OwnerAdvance` | Owner ←→ Agency | Yes — from future rent |

They share: the ledger, the approval workflow scaffold, the document-attachment mechanism, the audit trail, and the role-based visibility rules. They do not share: lifecycle, recoupment semantics, reporting aggregations, or navigation entry.

---

## 6. Integration Points

### 6.1 Maintenance → Expense

**Trigger**: `WorkOrderCompletedEvent` (to be added) published by `WorkOrder.Complete()` in `internal/modules/maintenance/domain/work_order.go:346`.

**Handler** (in the expenses module): subscribes to the event, creates an `Expense` with:
- `Category = maintenance` (or `repair` based on work-order type)
- `SourceType = work_order`, `SourceID = work_order.ID`
- `PropertyID`, `UnitID` from the work order
- `BearerType = owner` by default (configurable per-agency: some agencies absorb small repairs)
- `Amount = work_order.ActualCost`
- `VendorID = work_order.AssignedVendorID` (when we add vendor tracking to work orders)
- `Status = pending_approval` (configurable — may auto-approve under a threshold)

This finally gives completed work orders a financial footprint.

### 6.2 Recurring schedules → Expense

Extend `internal/modules/financial/domain/recurring_schedule.go` or introduce a sibling `RecurringExpenseSchedule` in the expenses module. The existing `FinancialScheduler` (`internal/modules/financial/infrastructure/scheduler/financial_scheduler.go`) already runs a daily cron and knows how to iterate tenants — add a third job:

```go
"RecurringExpenseGenerationCron": "0 30 6 * * *"  // daily 6:30 AM
```

Use cases:
- **Monthly property insurance** per property — auto-create `Expense{category=insurance, bearer=owner}` on the 1st of each month.
- **Quarterly HOA fees** per property in condos — same mechanism.
- **Annual land tax** per property — auto-create one expense per fiscal year.
- **Monthly agency SaaS subscriptions** — auto-create `Expense{category=software_subscription, bearer=agency}`.

The schedule carries a template (category, bearer, vendor, amount, property_id) and a frequency. Failure handling and auto-pause at 5 failures reuse the existing invoice-schedule patterns (`recurring_schedule.go:220-231`).

### 6.3 Tax module → Expense

**Trigger**: when a `TaxInstallment.DueDate` is reached, or when a new `ConsolidatedTaxAccount.CurrentAssessment` is published.

**Handler**: creates an `Expense{category=property_tax, bearer=owner, source_type=tax, source_id=tax_installment.ID}` and links back to the tax module so payment recorded in either module updates both.

This finally gives the tax module a ledger footprint without duplicating its domain logic.

### 6.4 Manual entry

Standard CRUD: `POST /api/v1/expenses`. UI flow:
1. Pick category → UI suggests bearer + available vendors
2. Enter amount, date, description
3. Attach receipts (uploads to the document hub with `entity_context = { entity_type: "expense", ... }`, matching the existing invoice/receipt pattern)
4. Submit → `pending_approval`
5. Approver reviews → `approved` (triggers ledger post) or `rejected`

### 6.5 Bulk import

New processor alongside the existing three (`LeaseImportProcessor`, `LeaseOnboardingImportProcessor`, `LegacyComboImportProcessor`): `ExpenseImportProcessor`.

CSV columns: `category, subcategory, description, amount, currency, tax_amount, incurred_date, bearer_type, bearer_identifier, property_reference, vendor_name, status`.

Imported expenses land in `approved` status only if the CSV explicitly says so — otherwise `pending_approval` — so historical data is ledger-posted after review.

### 6.6 Document hub

Receipts live in the existing `documents.files` table. Reuse the `EntityContext` pattern already in place for invoices/receipts:

```go
entityContext := &DocumentEntityContext{
    EntityType:  "expense",
    EntityID:    expense.ID,
    EntityCode:  vendor.Code,          // or "AGENCY" for agency expenses
    PropertyName: property.Title,      // optional
    PersonName:  vendor.Name,
    PersonType:  "vendor",
    BillingMonth: "04-2026",
}
```

The Document Hub already filters by `entity_type` — a new filter pill "Expenses" becomes available automatically.

### 6.7 Owner statements: automatic capture + review-and-edit before finalization

**Yes** — under this proposal every expense that affects an owner is automatically captured on their statement, and the agency admin gets a dedicated review step before the statement is locked and sent.

#### Automatic capture

Once expenses post to the ledger (Phase 2), the owner statement no longer reads from `owner.owner_expenses`. Instead, `OwnerStatementService.GenerateStatement(owner_id, period)` queries the ledger for every entry that matches:

```sql
SELECT * FROM financial.ledger_entries
WHERE account_type = 'owner'
  AND account_id = :owner_account_id
  AND occurred_at BETWEEN :period_start AND :period_end
  AND source_type IN ('invoice', 'payment', 'expense_accrual',
                      'owner_advance_disbursement', 'owner_advance_recoupment',
                      'ledger_adjustment')
ORDER BY occurred_at, posted_at;
```

Because the ledger is now the single source of truth for owner-side financial movements (per §2.6), this query by construction captures **everything**: rent income, commissions deducted, maintenance expenses, insurance, property tax, HOA fees, advance disbursements, advance recoupments, manual adjustments. Nothing can "escape" the statement unless it was never recorded at all.

#### Statement lifecycle

The existing `OwnerStatement` aggregate gains a slightly richer status machine:

```
draft ──► pending_review ──► finalized ──► sent ──► (locked)
              │                                │
              ▼                                ▼
           discarded                     reopened (rare, admin-only, audited)
```

- **draft**: the scheduler or a manual trigger has generated the statement from the ledger. Fully editable.
- **pending_review**: the agency admin has opened it and is curating. Ledger queries are re-run each time the statement is opened so new posts since last refresh are picked up.
- **finalized**: the admin has confirmed the statement. The line items are snapshotted onto the statement record so future ledger changes cannot retroactively alter the issued statement.
- **sent**: the finalized statement has been emailed / posted to the owner portal. Immutable from the UI.
- **reopened**: admin-only, audited, requires a reason. Reverts to `pending_review` but flags the statement as "re-issued" for the owner.

#### Review-and-edit screen

When an admin opens a `draft` or `pending_review` statement, they see:

1. **Header**: owner, period, computed totals (rent income, commissions, expenses, advances, net payable), and a "Last refreshed from ledger: 2s ago" timestamp with a refresh button.
2. **Sections**, each reading from a matching `source_type` filter:
   - Rent received (read-only — comes from `payment` entries)
   - Commissions retained (read-only — comes from the agency triple-entry leg)
   - **Expenses** — editable actions below
   - Advance recoupments for this period (read-only)
   - Ledger adjustments affecting this period (read-only, each one shows its reason and approver)
3. **Per-expense actions** (each row):
   - **Defer to next statement** → the expense is tagged `deferred_from_statement_id` and will appear on the next statement for the same owner. This does **not** delete the ledger entry — the entry stays where it is, but the statement presentation excludes it for this period. Deferrals must be explained in a note visible only to the admin.
   - **Annotate** → add a comment that will render on the PDF below the line item. Useful for context like "Emergency water leak repair — full invoice from plumber attached".
   - **Split** → for a large expense that should be partially charged to the owner and partially absorbed by the agency. Creates a linked agency-bearer expense for the absorbed portion via the normal expense flow.
   - **Raise a dispute** → flags the expense for re-review; status rolls back to `pending_approval` and a notification fires to the creator. Removes it from the current statement.
4. **Add ad-hoc line item** → does **not** post to the ledger directly. Instead, opens the `RecordAdjustmentView` (see §2.6) pre-scoped to this owner and this period; once the adjustment is approved + posted, it appears automatically on the next statement refresh.
5. **Preview** → renders the statement PDF with the current selection. Non-destructive — generates a watermarked "DRAFT" version to the document hub that auto-expires after 24 hours.
6. **Finalize** → confirmation dialog, snapshots line items, transitions state, triggers the `OwnerStatementFinalizedEvent`.

#### What cannot be edited

To preserve the ledger-is-truth invariant, the review screen explicitly **does not allow**:

- Deleting ledger entries (deferrals don't delete, they re-present)
- Changing amounts on existing entries (corrections are adjustments, not edits)
- Changing the date an entry occurred
- Removing an expense from the system entirely (only from this statement)

These constraints are enforced in both the service layer and the UI — the edit actions literally don't exist in the interface.

#### Backward-compatibility note

The current owner-statement PDF template already has an "Expenses" section. Under this model the section's data source changes (ledger query instead of `owner_expenses` child rows), but the template does not need to be updated — the assembler continues to feed it the same `{expenses, totalExpenses}` shape.

---

## 7. API Surface

All endpoints follow existing MAAGI conventions: `presentation.SendSuccessResponse` / `SendErrorResponse`, tenant extraction, `PaginatedData` wrapper for list endpoints.

### 7.1 Expense CRUD

```
GET    /api/v1/expenses                             List with filters & pagination
GET    /api/v1/expenses/:id                         Detail
POST   /api/v1/expenses                             Create (manual)
PATCH  /api/v1/expenses/:id                         Update (draft/pending only)
DELETE /api/v1/expenses/:id                         Delete (draft only)
POST   /api/v1/expenses/:id/submit                  Draft → pending_approval
POST   /api/v1/expenses/:id/approve                 Pending → approved (posts ledger)
POST   /api/v1/expenses/:id/reject                  Pending → rejected
POST   /api/v1/expenses/:id/mark-paid               Approved → paid (posts cash-out)
POST   /api/v1/expenses/:id/void                    Approved/paid → voided (reversing entry)
POST   /api/v1/expenses/:id/receipts                Attach receipt file
DELETE /api/v1/expenses/:id/receipts/:file_id       Remove receipt
GET    /api/v1/expenses/statistics                  Aggregates (by category, bearer, period)
```

### 7.2 Filters on list

`category`, `bearer_type`, `bearer_id`, `property_id`, `vendor_id`, `status`, `source_type`, `incurred_from`, `incurred_to`, `min_amount`, `max_amount`, `search` (description + reference).

### 7.3 Vendor CRUD (new)

```
GET    /api/v1/vendors                              List (filterable by kind, status, search)
GET    /api/v1/vendors/:id                          Detail
POST   /api/v1/vendors                              Create non-contractor vendor (kind=contractor rejected)
PATCH  /api/v1/vendors/:id                          Update
GET    /api/v1/vendors/:id/account                  Vendor account (balance, ledger entries)
GET    /api/v1/vendors/:id/expenses                 Vendor-scoped expense history
```

Contractor creation stays under `/api/v1/maintenance/contractors` (see §4.4 for the reconciliation). Both API surfaces see the same underlying `financial.vendors` row when the vendor kind is `contractor` — the split is by lifecycle concern, not by identity.

### 7.4 Recurring expense schedules

```
GET    /api/v1/expenses/schedules
POST   /api/v1/expenses/schedules
PATCH  /api/v1/expenses/schedules/:id
POST   /api/v1/expenses/schedules/:id/pause
POST   /api/v1/expenses/schedules/:id/resume
```

### 7.5 Backward compatibility

The current `POST /owners/:id/statements/:statement_id/expenses` endpoint stays in place for a deprecation period. Its handler becomes a thin adapter that calls the new expense service with `bearer_type=owner` and a synthetic statement linkage, then returns the same legacy DTO.

---

## 8. Database Migrations

All schema changes are **Goose migrations** under `internal/infrastructure/database/migrations/`, following the project's migration policy in `CLAUDE.md` (embedded, automatic on startup, version-tracked via `goose_db_version`).

Because §2.5 places all new aggregates inside the `financial` module, their tables live in the **`financial` schema** (schema-per-module convention). The `owner.owner_expenses` legacy table stays in `owner.*` until it is retired at the end of the deprecation window.

| Migration | Purpose |
|---|---|
| `20260411000009_create_financial_vendors_from_contractors.sql` | Create `financial.vendors` table with RLS; backfill one vendor row per existing `maintenance.contractors` row using the same UUID; set `vendor_kind = 'contractor'` (§4.4) |
| `20260411000010_add_vendor_kind_filter_indexes.sql` | Indexes on `(tenant_id, vendor_kind, status)` and search columns |
| `20260411000011_create_financial_vendor_accounts_table.sql` | `financial.vendor_accounts` — vendor payable balances |
| `20260411000012_create_financial_expenses_table.sql` | `financial.expenses` — the new unified expense table |
| `20260411000013_create_financial_recurring_expense_schedules.sql` | `financial.recurring_expense_schedules` |
| `20260411000014_create_financial_owner_advances_table.sql` | `financial.owner_advances` + `financial.owner_advance_recoupments` |
| `20260411000015_create_financial_ledger_adjustments_table.sql` | `financial.ledger_adjustments` for the read-only ledger refactor (§2.6) |
| `20260411000016_extend_ledger_entries_for_vendor.sql` | ALTER `account_type` CHECK to allow `'vendor'`, add indexes for vendor/advance queries, new `source_type` values |
| `20260411000017_add_work_order_assigned_vendor.sql` | Add `assigned_vendor_id` to `maintenance.work_orders` — aliased to the existing `contractor_id` for contractor work orders (§4.4) |
| `20260411000018_backfill_expenses_from_owner_expenses.sql` | Copy existing `owner.owner_expenses` rows into `financial.expenses` with `bearer_type=owner`, preserve IDs |
| `20260411000019_backfill_ledger_entries_from_expenses.sql` | Post accrual entries for historically approved expenses |
| `20260411000020_add_owner_statement_review_fields.sql` | Extend `owner.owner_statements` with `status` machine fields, finalization snapshot columns, and deferral linkage |
| *(deferred)* `202604xxxxxxxx_drop_duplicated_contractor_identity_columns.sql` | Follow-up migration that drops the moved identity columns from `maintenance.contractors` once every Go code path reads them from `financial.vendors` (§4.4). Deliberately deferred so the refactor lands in small pieces. |
| `20260411000001_create_ocr_schema.sql` | New `ocr` schema (ships with Phase 10, shown here for completeness) |
| `20260411000002_create_ocr_jobs_table.sql` | `ocr.ocr_jobs` |
| `20260411000003_create_ocr_cache_table.sql` | `ocr.ocr_cache` |

The backfill in step `000019` is critical: without it, pre-existing expenses remain invisible to the ledger. The migration runs in a single transaction per tenant, uses `SAVEPOINT` per expense, and is idempotent (skips rows that already have an `accrual_transaction_id`).

Each migration file follows the structure documented in `CLAUDE.md` (purpose comment, idempotent operations with `IF NOT EXISTS`, explicit FK validation). None of these are created via the Goose CLI `create` subcommand — they're authored by hand and dropped into the migrations directory, matching the existing pattern of files like `20250828120004_property_tables.sql`.

---

## 9. UI Workflows, Interactions & Integrations

This section replaces the earlier thin "Frontend Changes" draft with a concrete description of how each role actually uses the expense feature, what they see, and where the data surfaces across the rest of the app.

### 9.1 Feature module layout

`frontend/maagi-ui/src/features/expenses/`:

```
expenses/
├── views/
│   ├── ExpenseListView.vue          # /expenses
│   ├── ExpenseDetailView.vue        # /expenses/:id
│   ├── RecordExpenseView.vue        # /expenses/new
│   ├── RecurringSchedulesView.vue   # /expenses/schedules
│   ├── VendorListView.vue           # /vendors
│   ├── VendorDetailView.vue         # /vendors/:id
│   ├── OwnerAdvanceListView.vue     # /owner-advances
│   └── OwnerAdvanceDetailView.vue   # /owner-advances/:id
├── components/
│   ├── ExpenseCard.vue              # summary card used on list + dashboards
│   ├── ExpenseStatusBadge.vue       # 6-state badge, colour-coded
│   ├── ExpenseBearerPicker.vue      # owner/renter/agency/pass-through selector
│   ├── ExpenseCategoryPicker.vue    # grouped dropdown (Operations / Agency / Renter)
│   ├── ExpenseFilterBar.vue         # shared filter bar across all expense lists
│   ├── ExpenseApprovalActions.vue   # approve/reject/edit buttons with permission gates
│   ├── ExpenseTimeline.vue          # audit trail (created → submitted → approved → paid)
│   ├── ReceiptDropzone.vue          # drag-and-drop multi-file receipt upload
│   ├── ReceiptThumbnailGrid.vue
│   ├── VendorAutocomplete.vue       # typeahead search + "create new vendor" inline
│   ├── VendorAccountBalance.vue     # shows current payable to vendor
│   ├── RecurringScheduleForm.vue
│   ├── BulkActionBar.vue            # re-use the existing one from document hub
│   ├── OwnerAdvanceRequestForm.vue
│   ├── OwnerAdvanceRecoupmentTimeline.vue  # shows each rent receipt that chipped away
│   └── RecoupmentPolicyPicker.vue   # full / percentage / fixed-amount picker
├── composables/
│   ├── useExpenseFilters.ts         # URL ↔ filter state, debounced search
│   ├── useExpensePermissions.ts     # role-aware action visibility
│   └── useExpenseTotals.ts          # aggregation helpers for dashboards
├── services/
│   ├── expenseApi.ts                # rewritten — no mock fallbacks
│   ├── vendorApi.ts
│   └── ownerAdvanceApi.ts
└── stores/
    ├── expensesStore.ts             # Pinia — list caching, filter state
    └── ownerAdvancesStore.ts
```

### 9.2 Primary user journeys

#### Journey A — Manual expense entry by a Property Manager

**Role**: `property_manager` (PROPERTY_DASHBOARD profile)
**Entry point**: "Record expense" button visible on the Property detail, Owner detail, or global Expenses list.

1. **Form step 1 — Category** (full-width card, large tap targets for mobile)
   - Grouped dropdown: "Property operations" (maintenance, repair, insurance, …), "Agency operations" (office rent, software, …), "Renter-attributable" (damage, penalty).
   - Picking a category instantly pre-fills the **bearer** (e.g. `repair` → owner, `office_rent` → agency) — but the bearer picker remains editable.
   - Category determines which fields appear below (e.g. `insurance` adds a "Coverage period" picker, `property_tax` adds a "Tax year" field).

2. **Form step 2 — Bearer & attribution**
   - `ExpenseBearerPicker` shows four chips: Owner / Renter / Agency / Pass-through.
   - Choosing Owner → owner autocomplete + property autocomplete (property list is scoped to the selected owner's portfolio).
   - Choosing Renter → lease autocomplete; the form auto-links `property_id` and `bearer_id = lease.renter_id`.
   - Choosing Agency → no attribution fields.
   - Choosing Pass-through → a two-line explanation: "Agency pays upfront and will later rebill the owner. A companion expense will be created on reimbursement."

3. **Form step 3 — Amount & vendor**
   - Amount field with currency toggle (defaults to tenant currency, XOF). Big number input, number-pad on mobile.
   - Optional VAT/TVA field; total is live-computed below.
   - `VendorAutocomplete` — typing fetches from `GET /vendors?search=`. If no match, a "+ Create new vendor" option appears inline and opens a compact modal to capture name + phone + tax ID without leaving the form.
   - Incurred date picker (defaults to today).
   - Optional due date picker for unpaid bills.

4. **Form step 4 — Documentation**
   - `ReceiptDropzone`: drag multiple files, or tap to open the camera on mobile (for photographing paper bills in the field). Files upload in parallel with progress bars. Each file is stored via the existing document hub `UploadFile` endpoint with `entity_context = { entity_type: "expense", ... }`.
   - Free-text notes field.

5. **Submit**
   - Primary button **Submit for approval** → status becomes `pending_approval`, a notification fires to the configured approvers, the user lands on the detail view.
   - Secondary button **Save as draft** → status `draft`, visible only to creator under "My drafts".
   - Below the amount threshold configured per tenant (e.g. 25 000 XOF), an **Auto-approve** primary CTA replaces "Submit for approval" and immediately posts to the ledger.

#### Journey B — Approval by a Finance Manager

**Role**: `finance_manager` (FINANCIAL_DASHBOARD profile)
**Entry point**: a dashboard badge "3 expenses awaiting approval" and a dedicated inbox at `/expenses?status=pending_approval`.

1. Inbox shows a list grouped by bearer, with a summary header per group ("5 expenses — 2 450 000 XOF — 3 owners affected").
2. Each row shows: category icon, description, amount, property/owner, creator name, submitted-at, receipt thumbnail count.
3. Row actions (no drill-down needed for routine approvals):
   - **Approve** → confirmation toast ("This will post 450 000 XOF to the ledger. Continue?") → status becomes `approved`, ledger transaction posted synchronously, success toast includes a "View ledger entry" link.
   - **Reject** → required-reason modal → status becomes `rejected`, notification fires back to the creator with the reason.
   - **Open** → detail view for full context.
4. A **Bulk approve** button appears on the filter bar once multiple rows are selected. Same confirmation pattern, fans out into one ledger transaction per expense, progress bar shows "Approving 7 of 12…" and individual failures roll back only their own expense (not the whole batch).
5. The Timeline component on the detail view shows every state transition with actor + timestamp + reason.

#### Journey C — Recording payment and marking paid

Once an expense is `approved`, a **Record payment** action becomes available.

1. Modal collects: payment method (cash, cheque, bank transfer, mobile money), reference number, paid-at date, actual paid amount (may differ slightly from approved amount — e.g. rounding).
2. On submit, a second ledger transaction is posted (the cash-out leg from §5) and status transitions to `paid`.
3. A receipt/proof-of-payment file can be attached to the same expense entity — same `ReceiptDropzone` component, same document hub integration.

#### Journey D — Recurring schedule setup by an Agency Admin

**Role**: `agency_admin`
**Entry point**: `/expenses/schedules` → **New schedule** button.

1. Form is similar to the manual-entry form but adds:
   - **Frequency picker**: monthly, quarterly, semi-annual, annual, with a "starts on" date and an optional "ends on" date.
   - **Preview**: "Next 6 occurrences: 01 May 2026, 01 Jun 2026, …" — computed client-side from the frequency rule.
   - **Auto-approval checkbox** (default on for known vendors): schedules with auto-approve create expenses already in `approved` state on each occurrence. Otherwise, they land in `pending_approval` and need human review every time.
2. Saved schedules appear in a list with: next occurrence, last run result, a pause/resume toggle, and a "Run now" button for out-of-band generation.
3. Failure handling reuses the recurring-invoice pattern: 5 consecutive failures → status auto-pauses → admin is notified.

#### Journey E — Owner requests a cash advance (OwnerAdvance flow)

**Role**: `owner` (OWNER_PORTAL profile) or `property_manager` acting on the owner's behalf.

1. **Owner portal**: a new "Request advance" action on the Owner Dashboard card. The form collects:
   - Principal amount (with a warning if it exceeds a rolling 3-month average of net payouts).
   - Reason (free text, required).
   - Optional supporting document (e.g. a scanned letter requesting the advance).
   - Recoupment preference (the owner proposes; the agency can change on approval).
2. Submission creates an `OwnerAdvance{status=requested}` and notifies the agency admin.
3. **Agency admin review screen**:
   - Shows the request alongside: current owner account balance, last 6 months of net rent receipts, any open advances already on file, owner's rent collection history.
   - Admin picks the final recoupment mode (full / percentage / fixed) and rate.
   - **Approve** → status `approved` → ledger transaction posted (disbursement double-entry) → status `disbursed` in the same transaction → owner is notified + a "Signed request" document is generated and uploaded to the hub with entity context `{ entity_type: "owner_advance", ... }`.
4. **Owner-side visibility**: the Owner portal shows an "Outstanding advance" card on the dashboard with the current balance, recoupment mode, and a timeline of recoupments (each rent receipt that chipped away at the balance, with the corresponding recoupment amount).
5. **Automatic recoupment**: happens silently inside `PaymentService.RecordRentPayment` — no UI action needed. When a rent payment comes in, the owner's statement for that month shows a new line "Advance recouped: -225 000 XOF" under the rent income line, making the netting transparent.
6. **Fully recouped**: when `outstanding_amount` hits zero, status → `fully_recouped`, a notification fires to the owner ("Your advance has been fully recovered"), and the card disappears from the dashboard.

### 9.3 Cross-feature integrations

| Surface | Integration |
|---|---|
| **Owner detail → Expenses tab** | List filtered by `bearer_id = owner_id`, with a per-property sub-filter. Totals by category. Export-to-CSV button. |
| **Owner detail → Advances tab** | Current + historical advances, outstanding balance badge in the tab title, recoupment timeline per advance. |
| **Property detail → Expenses tab** | List filtered by `property_id`, grouped by year/month. Per-category totals displayed as a stacked bar chart above the table. |
| **Lease detail → Expenses tab** | Renter-attributable expenses filtered by `lease_id`. Empty state explains "Renter-attributable expenses are rare and usually come from security-deposit deductions". |
| **Maintenance work order detail** | Once a work order is `completed` with `actual_cost`, a card appears: "Expense auto-created: EXP-JJ99Z-04-2026-003". Clicking navigates to the expense detail. If still pending approval, a warning banner tells the work-order viewer that the cost hasn't yet hit the owner's statement. |
| **Document Hub** | New entity-type filter chip "Expenses". Bulk delete and bulk download work the same way as invoices/receipts. Entity-context columns show vendor name and property. |
| **Owner statement PDF** | Section "Expenses for the period" pulls from the ledger via `source_type IN ('expense_accrual', 'owner_advance_recoupment')` — no more reading from `owner.owner_expenses` directly. Each line links back to the source expense by reference. |
| **Agency dashboard KPI row** | Three new cards: "Expenses this month" (by category, stacked bar), "Pending approvals" (count + total value), "Outstanding owner advances" (exposure metric). |
| **Financial dashboard** | Expense aging report, vendor payables report, monthly trend chart, category breakdown. |
| **Renter portal** | No expense UI (renters don't see expenses). Exception: if a renter-attributable expense exists on their account, it surfaces as an additional charge line in their next invoice — but they see it as a charge, not an "expense". |
| **Vendor portal** | If the vendor portal is enabled (future), vendors see a read-only list of expenses the agency has recorded against them and their current payable balance. Out of scope for Phase 1. |
| **Global search (Cmd-K)** | Typing an amount, a reference, or a vendor name surfaces matching expenses alongside existing results. |

### 9.4 Empty states & helpful hints

Every list view has a designed empty state:

- **No expenses yet** (global list) → illustration + "Record your first expense" CTA + a secondary link to "Set up a recurring schedule for predictable monthly bills like insurance or SaaS subscriptions".
- **No expenses for this property** → "Expenses linked to this property will appear here. Completed work orders automatically create expenses."
- **No advances** → "Advances let you pay owners ahead of rent collection, recoupable from future receipts. Learn more →"
- **Pending approval inbox empty** → celebratory "All caught up" state.

### 9.5 Role-based visibility

Permission gates use the existing `PermissionGuard.vue` component. Baseline matrix:

| Action | admin | finance_mgr | property_mgr | owner | renter | vendor |
|---|---|---|---|---|---|---|
| View agency-bearer expenses | ✅ | ✅ | read-only | ❌ | ❌ | ❌ |
| View owner-bearer expenses (own) | ✅ | ✅ | ✅ | ✅ | ❌ | ❌ |
| View all owner-bearer expenses | ✅ | ✅ | ✅ | ❌ | ❌ | ❌ |
| Create manual expense | ✅ | ✅ | ✅ | ❌ | ❌ | ❌ |
| Approve expense | ✅ | ✅ | only under threshold | ❌ | ❌ | ❌ |
| Reject expense | ✅ | ✅ | ✅ | ❌ | ❌ | ❌ |
| Mark as paid | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ |
| Void approved expense | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ |
| View vendor payables | ✅ | ✅ | read-only | ❌ | ❌ | own only |
| Request owner advance | ✅ | ✅ | ✅ | ✅ (own) | ❌ | ❌ |
| Approve owner advance | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ |
| View owner advance exposure report | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ |

### 9.6 Notifications

New notification templates wired through the existing notifications module:

| Event | Audience | Channel | Template key |
|---|---|---|---|
| `expense.submitted` | Configured approvers | In-app + email | `notifications.expense.submitted` |
| `expense.approved` | Creator | In-app | `notifications.expense.approved` |
| `expense.rejected` | Creator | In-app + email (includes reason) | `notifications.expense.rejected` |
| `expense.paid` | Creator + property manager of affected property | In-app | `notifications.expense.paid` |
| `expense.recurring_failed` | Agency admin | In-app + email | `notifications.expense.recurring_failed` |
| `owner_advance.requested` | Agency admin | In-app + email | `notifications.owner_advance.requested` |
| `owner_advance.approved` | Owner | In-app + email + SMS (optional) | `notifications.owner_advance.approved` |
| `owner_advance.recouped` | Owner | In-app (per recoupment), email (on full recoupment only) | `notifications.owner_advance.recouped` |
| `owner_advance.fully_recouped` | Owner | In-app + email | `notifications.owner_advance.fully_recouped` |

Every template honors the user's preferred language (`user.preferred_language`), with both English and French copies in `src/locales/enhanced/{en,fr}/notifications.json`.

### 9.7 Mobile considerations

- The "Record expense" form is a top-priority mobile use case (property managers in the field taking photos of vendor invoices). The form is designed mobile-first: vertically stacked, large inputs, camera-direct receipt capture, offline draft queue (uses IndexedDB via the existing PWA service worker — form submissions queue when offline and auto-sync on reconnect).
- The approval inbox works in a swipe-to-approve pattern on mobile (swipe right = approve, swipe left = reject, tap = open).
- The owner portal's "Outstanding advance" card is the only advance-related mobile surface; all administrative flows stay desktop-first.

### 9.8 i18n

All customer-facing strings are translated to English and French. New files:

```
src/locales/enhanced/en/expenses.json
src/locales/enhanced/fr/expenses.json
src/locales/enhanced/en/owner-advances.json
src/locales/enhanced/fr/owner-advances.json
src/locales/enhanced/en/vendors.json
src/locales/enhanced/fr/vendors.json
```

Category enum keys: `expenses.category.maintenance`, `expenses.category.office_rent`, etc. Status keys: `expenses.status.pending_approval`, `expenses.status.paid`, `owner_advances.status.partially_recouped`. No hardcoded English anywhere — consistent with the project-wide rule.

### 9.9 Accessibility

- All form controls have associated labels and `aria-describedby` for error messages.
- Status badges have text + colour + icon so colour-blind users can still read them.
- The approval inbox is keyboard-navigable (j/k for up/down, a for approve, r for reject, o for open — shortcuts only active when the inbox has focus).
- Receipt thumbnail grid has alt text: "Receipt for {vendor} dated {date}".
- WCAG 2.1 AA compliance verified via the existing Playwright accessibility suite.

---

## 9bis. Generic OCR Capability

OCR is explicitly **not an expense-only feature**. Multiple flows in MAAGI benefit from extracting structured data out of images and PDFs — vendor receipts, scanned cheques for rent payments, maintenance estimates, contractor invoices, ID documents for renter verification, signed advance-request forms. Building an OCR pipeline inside the expenses module would be a waste; this section defines a **shared OCR service** in `internal/shared/infrastructure/ocr/` that every feature can call with a typed document hint.

### 9bis.1 Design principles

1. **Provider-agnostic.** The business logic never talks to Google Vision, AWS Textract, or Azure Document Intelligence directly. It calls a `OCRService` interface and a backend is selected at startup from config.
2. **Typed document hints.** Callers declare *what* they're sending (a receipt, a cheque, a maintenance estimate). The service routes to the appropriate extraction profile and returns a typed result — not a raw blob of text.
3. **Asynchronous by default.** OCR is slow (1–10s per page). The service returns a job ID immediately; callers subscribe to a completion event or poll. Synchronous mode exists for small, fast documents but is opt-in.
4. **Confidence scored.** Every extracted field carries a confidence value (0..1). The UI uses this to decide which fields to pre-fill with certainty, which to pre-fill with a "verify" badge, and which to leave blank.
5. **Cached.** The same document hash never runs through OCR twice — results are cached by `sha256(content) + document_type` in `ocr.ocr_cache` so re-opening a form with the same attachment is instant.
6. **Fails gracefully.** OCR is never on the critical path. If extraction fails or the provider is down, the user experience falls back to manual entry with no error dialog.
7. **Auditable.** Every OCR run logs the provider, the job ID, the latency, the token/page cost, and a redacted copy of the extracted fields so we can debug pre-fill mistakes later.

### 9bis.2 Supported document types (initial set)

| Type | Consumers | Extracted fields |
|---|---|---|
| `receipt` | Expenses, maintenance actual-cost attachments | vendor_name, vendor_tax_id, invoice_number, date, total_amount, tax_amount, currency, line_items[] |
| `cheque` | Rent payment recording, owner advance disbursements | bank_name, account_number, routing_code, payer_name, payee_name, amount_numeric, amount_words, cheque_number, date, memo |
| `maintenance_estimate` | Maintenance module (work-order estimate attachment) | vendor_name, scope_description, labor_cost, materials_cost, total_estimate, validity_period, date |
| `maintenance_invoice` | Maintenance module (work-order completion) | vendor_name, invoice_number, date, total_amount, line_items[], work_order_reference |
| `signed_form` | Owner advances, lease amendments | document_title, signer_name, signer_role, signed_date, witness_name |
| `id_document` | Renter / owner verification (future) | document_type (CNI, passport), full_name, date_of_birth, issue_date, expiry_date, document_number |
| `bank_statement` | Reconciliation (future) | account_number, period, opening_balance, closing_balance, transactions[] |

Types are a closed enum; adding a new type requires adding an extraction profile and a typed result struct. This prevents the "any document goes in, unstructured text comes out" anti-pattern.

### 9bis.3 Backend service

New package `internal/shared/infrastructure/ocr/`:

```
ocr/
├── service.go           # OCRService interface
├── types.go             # DocumentType enum, job status, result structs per type
├── cache.go             # hash-based result cache
├── providers/
│   ├── google_vision.go
│   ├── aws_textract.go
│   ├── azure_doc_intel.go
│   └── tesseract_local.go    # fallback for dev/offline
├── extractors/
│   ├── receipt_extractor.go   # post-processes raw OCR into typed ReceiptResult
│   ├── cheque_extractor.go
│   ├── estimate_extractor.go
│   └── ...
└── http/
    └── handler.go       # REST endpoints for direct upload + polling
```

**Service interface**:

```go
type OCRService interface {
    // Submit a file for extraction. Returns a job ID immediately.
    // The file is expected to already be uploaded to the document hub; fileID refers there.
    Submit(ctx context.Context, req SubmitRequest) (*OCRJob, error)

    // Get job status and result if complete.
    GetJob(ctx context.Context, jobID domain.ID) (*OCRJob, error)

    // Synchronous mode — blocks until the provider returns, max 10s. For small documents.
    ExtractSync(ctx context.Context, req SubmitRequest) (*OCRResult, error)

    // Cache lookup by file hash — returns immediately if already extracted.
    LookupCached(ctx context.Context, fileID domain.ID, docType DocumentType) (*OCRResult, bool, error)
}

type SubmitRequest struct {
    FileID       domain.ID
    DocumentType DocumentType
    Language     string        // "fr", "en" — improves accuracy for multilingual providers
    Metadata     map[string]string // caller context, e.g. expense_id, work_order_id
}

type OCRJob struct {
    ID         domain.ID
    Status     JobStatus  // pending | processing | completed | failed
    Progress   int        // 0..100
    Result     *OCRResult // nil until completed
    Error      string
    Provider   string     // "google_vision", "textract", etc.
    LatencyMS  int
    CreatedAt  time.Time
    FinishedAt *time.Time
}

type OCRResult struct {
    DocumentType DocumentType
    Fields       map[string]ExtractedField  // field name → value + confidence
    RawText      string                     // full extracted text for fallback
    Pages        int
    Language     string
}

type ExtractedField struct {
    Value      interface{}
    Confidence float64  // 0..1
    BoundingBox *BoundingBox  // for overlay on the UI (optional)
}
```

**Concrete result types** per document: `ReceiptResult`, `ChequeResult`, `EstimateResult`, etc., unmarshalled from the generic `Fields` map by the respective extractor. Callers work with the typed structs; the generic map exists only for storage.

### 9bis.4 HTTP API

```
POST   /api/v1/ocr/jobs                           Submit a file for extraction
GET    /api/v1/ocr/jobs/:id                       Get job status
POST   /api/v1/ocr/extract                        Synchronous extraction (short files only)
GET    /api/v1/ocr/cache?file_id=X&type=receipt   Check if already extracted
```

Results are also pushed over the existing WebSocket channel as `ocr.job.completed` events so the UI can update forms without polling.

### 9bis.5 Database

OCR tables live in a **dedicated `ocr` schema**, not in `financial`. OCR is a shared infrastructure capability — it processes receipts for expenses, cheques for payments, estimates for maintenance, and (later) ID documents for verification. Scoping its tables to `financial` would misrepresent the ownership and leak the responsibility into the wrong module. The schema name matches the Go package location at `internal/shared/infrastructure/ocr/`, following the existing MAAGI convention of schema-per-module.

All changes land as **Goose migrations** under `internal/infrastructure/database/migrations/` (per the project's migration policy in `CLAUDE.md`):

- `20260411000001_create_ocr_schema.sql` — creates the `ocr` schema and enables RLS
- `20260411000002_create_ocr_jobs_table.sql` — `ocr.ocr_jobs`
- `20260411000003_create_ocr_cache_table.sql` — `ocr.ocr_cache`

```sql
-- 20260411000001_create_ocr_schema.sql
CREATE SCHEMA IF NOT EXISTS ocr;
GRANT USAGE ON SCHEMA ocr TO maagi_app;

-- 20260411000002_create_ocr_jobs_table.sql
CREATE TABLE ocr.ocr_jobs (
    id            UUID PRIMARY KEY,
    tenant_id     UUID NOT NULL,
    file_id       UUID NOT NULL REFERENCES documents.files(id),
    document_type VARCHAR(50) NOT NULL,
    status        VARCHAR(20) NOT NULL,
    provider      VARCHAR(50),
    language      VARCHAR(10),
    latency_ms    INTEGER,
    cost_credits  NUMERIC(10,4),            -- cost tracking (0 for self-hosted)
    result_json   JSONB,                     -- full OCRResult
    error         TEXT,
    metadata      JSONB,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at   TIMESTAMPTZ,
    created_by    UUID NOT NULL
);

ALTER TABLE ocr.ocr_jobs ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON ocr.ocr_jobs
    USING (tenant_id = app.current_tenant());

CREATE INDEX idx_ocr_jobs_tenant_status ON ocr.ocr_jobs(tenant_id, status);
CREATE INDEX idx_ocr_jobs_file ON ocr.ocr_jobs(file_id);

-- 20260411000003_create_ocr_cache_table.sql
CREATE TABLE ocr.ocr_cache (
    id            UUID PRIMARY KEY,
    tenant_id     UUID NOT NULL,
    file_hash     VARCHAR(64) NOT NULL,      -- sha256 of file content
    document_type VARCHAR(50) NOT NULL,
    result_json   JSONB NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, file_hash, document_type)
);

ALTER TABLE ocr.ocr_cache ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON ocr.ocr_cache
    USING (tenant_id = app.current_tenant());
```

The cache is per-tenant to avoid cross-tenant leakage even though OCR results don't directly contain tenant data — this matches the RLS pattern used everywhere else in the codebase.

### 9bis.6 Frontend — reusable uploader component

`frontend/maagi-ui/src/shared/components/ocr/OCRUploader.vue`:

Props:
- `document-type: DocumentType` — required, tells the component which extraction profile to use
- `language: 'fr' | 'en'` — defaults to tenant language
- `auto-fill-target: Ref<T>` — optional, a form state object the component will populate
- `confidence-threshold: number` — defaults to 0.85; fields below this threshold are pre-filled but highlighted
- `max-files: number` — defaults to 1

Events:
- `@extracted(result: OCRResult)` — fires when extraction completes
- `@field-accepted(field: string)` — fires when the user confirms a pre-filled value
- `@field-corrected(field: string, oldValue, newValue)` — fires when the user overrides (feeds a "correction learning" log for future tuning)

Visual states:
1. **Empty**: standard file dropzone.
2. **Uploading**: progress bar.
3. **Extracting**: skeleton shimmer with "Reading receipt…" / "Reading cheque…" / "Reading estimate…" copy (i18n keyed).
4. **Results available**: a subtle panel shows each extracted field with a confidence dot (green ≥ 0.85, amber 0.60–0.85, red < 0.60). Clicking "Apply to form" populates the target.
5. **Low confidence**: fields below threshold are still shown but with an "Please verify" hint.
6. **Failed**: quiet fallback — form stays fully manual, a small toast says "Couldn't read the document, please fill in manually".

### 9bis.7 Integration with expenses

In the expense recording flow (Journey A, §9.2):

1. User drops a receipt into the `OCRUploader` (configured with `document-type="receipt"`).
2. The file uploads, the OCR job is submitted.
3. A few seconds later, `vendor_name`, `invoice_number`, `total_amount`, `invoice_date`, `tax_amount`, and `currency` are pre-filled in the form with confidence badges.
4. The user quickly scans, corrects anything wrong, and submits.

A conservative auto-submit path exists for recurring vendors the system knows: if confidence on all critical fields (amount, date, vendor) is ≥ 0.95 and the extracted vendor already exists in `financial.vendors` with at least 3 prior approved expenses, the recording form is pre-validated and the user just clicks "Submit for approval". This is a 10-second flow on mobile, in the field, which is the whole point.

### 9bis.8 Integration with payments (cheque capture)

In the rent payment recording flow:

1. Finance manager is recording a cheque payment from a renter.
2. They snap a photo of the cheque.
3. `OCRUploader` with `document-type="cheque"` extracts `bank_name`, `account_number`, `cheque_number`, `amount_numeric`, `amount_words`, `payer_name`, `date`.
4. The service cross-checks `amount_numeric` against `amount_words` — if they diverge, both values are flagged red and the user must confirm before proceeding. This catches the classic "850,000 in digits but eight hundred and fifty in words" forgery pattern.
5. The payment is recorded with the cheque image attached to the document hub and an audit-trail link to the OCR job.

### 9bis.9 Integration with maintenance

Two touchpoints:

- **Estimate attachment**: when a property manager uploads a vendor's quoted estimate, `OCRUploader` with `document-type="maintenance_estimate"` extracts `total_estimate`, `labor_cost`, `materials_cost`, `validity_period`. These populate the work order's `EstimatedCost` field.
- **Completion invoice**: when the vendor finishes and submits a final invoice, `OCRUploader` with `document-type="maintenance_invoice"` extracts the final amount, which populates `ActualCost`. Because completion triggers expense auto-creation (§6.1), this closes the loop: a contractor's paper invoice becomes a ledger entry with no manual transcription.

### 9bis.10 Self-hosted first — provider priority & deployment

OCR runs on a tight budget, so this proposal commits to a **self-hosted-first** approach. Paid cloud providers (Google Vision, AWS Textract) are kept as optional fallbacks but are **not** on the default path. The project ships with a working, zero-ongoing-cost OCR stack out of the box and only escalates to paid providers if a tenant explicitly opts in or a document type demonstrably needs it.

#### Primary choice: PaddleOCR

**Why**:
- **Free, Apache 2.0 licensed.** No ongoing cost regardless of volume.
- **French out of the box.** Ships with a French-trained model — important for the MAAGI market.
- **Strong on typed receipts and forms.** Significantly better than Tesseract for invoice-style documents, which is the highest-volume expected use case.
- **Layout-aware.** Returns bounding boxes and a structure tree, so the field-extraction post-processor can use position + text together instead of just a flat blob.
- **Official Docker images** published by PaddlePaddle. The `paddleocr/paddleocr:latest` image exposes a ready-to-run inference server.
- **CPU-friendly.** Runs acceptably on CPU-only hosts (~1–3s per page), which matches the current MAAGI VPS deployment. GPU acceleration is optional, not required.
- **Small enough to self-host.** ~2 GB image, 2–4 GB RAM working set. Fits comfortably alongside the existing PostgreSQL / NATS / Redis / Vault containers.

#### Secondary (handwriting): TrOCR

For cheques specifically — where handwriting recognition matters — PaddleOCR's handwriting model is workable but not excellent. Microsoft's **TrOCR** (`microsoft/trocr-base-handwritten`) is a stronger self-hosted option for handwritten fields and is available as a HuggingFace model runnable via a small FastAPI wrapper. It runs on CPU (slower, ~5–10s per cheque) or GPU (sub-second).

TrOCR is loaded lazily — only when a `cheque` document type is submitted and PaddleOCR's confidence on amount/payer fields is below threshold. This avoids keeping a second model resident unless there's traffic for it.

#### Fallback: Tesseract

Always-on last-resort fallback. If both PaddleOCR and TrOCR are unavailable (container down, model load failure), the service falls back to Tesseract for a best-effort result rather than failing the UI. Tesseract is already bundled via the Go `gosseract` binding and has no additional infrastructure footprint.

#### Optional (paid): Google Vision / AWS Textract

Kept in the provider interface but **disabled by default**. A tenant can enable them in their config if they have an existing relationship with the cloud provider and want higher accuracy on specific document types (typically ID documents). When enabled, the per-tenant daily budget cap (`daily_budget_per_tenant`) prevents runaway spend.

#### Deployment — Docker compose extension

The OCR service runs as a **sidecar container** in the existing Podman / Docker Compose stack. It's a thin FastAPI service that wraps PaddleOCR and exposes HTTP endpoints the Go backend calls over the internal network. No new orchestration platform, no new ports exposed externally.

```yaml
# docker/ocr/docker-compose.ocr.yml — included from the main compose file
services:
  maagi-ocr-dev:
    image: maagi/ocr-service:latest
    container_name: maagi-ocr-dev
    build:
      context: ./docker/ocr
      dockerfile: Dockerfile
    ports:
      - "127.0.0.1:9100:8000"   # bound to localhost only
    environment:
      PADDLE_OCR_LANG: "fr,en"
      PADDLE_OCR_USE_GPU: "false"
      TROCR_ENABLED: "true"
      TROCR_LAZY_LOAD: "true"
      MODEL_CACHE_DIR: "/models"
      MAX_CONCURRENT_REQUESTS: "4"
    volumes:
      - maggi_ocr_models:/models            # model weights cache
      - maggi_ocr_tmp:/tmp/ocr              # scratch area for uploads
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8000/health"]
      interval: 30s
      timeout: 10s
      retries: 3
    restart: unless-stopped
    deploy:
      resources:
        limits:
          cpus: "2.0"
          memory: "4G"
        reservations:
          memory: "2G"

volumes:
  maggi_ocr_models:
  maggi_ocr_tmp:
```

**Container internals** (`docker/ocr/Dockerfile`):

```dockerfile
FROM python:3.11-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    libglib2.0-0 libsm6 libxext6 libxrender1 libgl1 curl \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
# requirements.txt:
#   paddlepaddle==2.6.*
#   paddleocr==2.7.*
#   fastapi==0.109.*
#   uvicorn[standard]==0.27.*
#   transformers==4.38.*   # for TrOCR
#   torch==2.2.*           # CPU-only build selected in requirements
#   pillow==10.*

COPY app/ ./app/
EXPOSE 8000
HEALTHCHECK CMD curl -f http://localhost:8000/health || exit 1

CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000", "--workers", "2"]
```

**Go-side client** — the MAAGI API calls `http://maagi-ocr-dev:8000/extract` over the compose network. The client lives at `internal/shared/infrastructure/ocr/providers/selfhosted_http.go` and implements the same `OCRProvider` interface used by the (disabled-by-default) Google/AWS/Azure providers. Swapping backends is a config change, never a code change.

**Resource footprint** (empirically validated against similar deployments):

| Scenario | CPU | RAM (working set) | Throughput |
|---|---|---|---|
| PaddleOCR idle | < 5% | 1.2 GB (models loaded) | — |
| PaddleOCR receipt extraction (CPU) | 150–200% (2 cores) for 1–3s | 2.0 GB peak | ~15–25 pages/min |
| TrOCR cheque extraction (CPU, lazy loaded) | 200% for 5–10s | +1.5 GB when active | ~4–8 cheques/min |
| Both models resident | — | 3.5 GB | — |

This fits inside the existing MAAGI VPS envelope without requiring a hardware upgrade. For agencies processing more than ~100 documents/day, the VPS can be sized up to 4 vCPU / 8 GB without any code changes.

#### Configuration — self-hosted is the default

```yaml
ocr:
  default_provider: "selfhosted"
  providers:
    selfhosted:
      enabled: true
      url: "http://maagi-ocr-dev:8000"
      timeout_seconds: 30
      health_check_path: "/health"
    google_vision:
      enabled: false               # opt-in per tenant
      api_key_secret: "ocr/google/api_key"
      cost_per_page: 0.0015
    aws_textract:
      enabled: false               # opt-in per tenant
      region: "eu-west-1"
      cost_per_page: 0.0050
    tesseract_embedded:
      enabled: true                # always-on last-resort fallback
  routing:
    receipt: "selfhosted"
    cheque: "selfhosted"           # uses TrOCR path internally
    maintenance_estimate: "selfhosted"
    maintenance_invoice: "selfhosted"
    signed_form: "selfhosted"
    id_document: "selfhosted"
  caching:
    enabled: true
    ttl_days: 365
  daily_budget_per_tenant: 0       # no paid-provider spend by default
```

A tenant that wants to enable a paid provider flips `enabled: true` in their tenant-specific override config and sets a positive `daily_budget_per_tenant`. Everything else stays the same.

#### Makefile targets

```makefile
ocr-build:           ## Build the OCR sidecar image
	podman build -t maagi/ocr-service:latest docker/ocr/

ocr-up:              ## Start the OCR sidecar alongside dev services
	podman-compose -f docker-compose.yml -f docker/ocr/docker-compose.ocr.yml up -d maagi-ocr-dev

ocr-logs:            ## Tail OCR logs
	podman logs -f maagi-ocr-dev

ocr-test:            ## Integration test against the running sidecar
	go test ./internal/shared/infrastructure/ocr/... -tags=integration
```

#### Why not run OCR inside the Go binary?

Tempting, but rejected. PaddleOCR and TrOCR are Python-native and the Python ML ecosystem is where improvements land. Embedding them via cgo or rewriting model inference in Go would double the maintenance burden for no operational benefit. The sidecar-over-HTTP approach gives us clean separation, independent release cadence, easy model upgrades (pull a new image), and the option to scale OCR separately from the main API if throughput ever demands it.

#### Operational concerns

- **First start is slow.** PaddleOCR downloads its model weights on first run (~300 MB). The `maggi_ocr_models` named volume caches them so subsequent starts are instant.
- **Memory leaks.** Python ML inference servers occasionally drift upward in memory over days. The container has a `restart: unless-stopped` policy and Prometheus alerts on RSS > 3.5 GB, which triggers a rolling restart.
- **Concurrency.** Default of 4 concurrent requests is a safe starting point for a CPU-only setup. A queue in front (Redis-backed) handles bursts so the API never blocks.
- **Monitoring.** The sidecar exposes `/metrics` in Prometheus format — request count, latency p50/p95/p99, extraction confidence histograms, model memory usage. Wired into the existing Grafana stack at Phase 10 ship time.

### 9bis.11 Privacy & security

- Scanned documents may contain PII (names, addresses, bank account numbers). All OCR requests are logged with a redacted copy of extracted fields, never the full raw text.
- Cheque account numbers are masked (`****1234`) everywhere they appear in the UI outside the original preview image.
- ID document extraction (future) is gated behind a per-tenant feature flag because of GDPR-equivalent regulatory exposure.
- Documents sent to paid cloud providers are not persisted by the provider — verified per-contract. Agreements are documented in `docs/compliance/ocr-providers.md` (to be created).

### 9bis.12 Phasing

OCR lands in its own phase (Phase 10 — see §10) so that it can be delivered after the core expense and ledger work is stable. The expense feature works fine without OCR; OCR is purely a UX accelerator. Rolling it out as a separate, feature-flagged phase means we can A/B test the value without blocking the critical accounting work.

### 9bis.13 Groundwork for the future AI module

An AI module is planned but not yet in this proposal's scope. This subsection exists to make sure the OCR work is shaped today in a way that maximizes reuse when the AI module lands, so we don't end up with two parallel inference stacks or two ways of thinking about models.

#### What the AI module is likely to need

Based on common property-management use cases, a MAAGI AI module will most likely want:

1. **Document understanding beyond OCR** — turning raw OCR text into structured fields using an LLM. For example: "here's the text of a maintenance invoice, give me {vendor, amount, line items, work description}". This is exactly the post-processing step the OCR service already does with rule-based extractors, but an LLM can handle variations (handwritten annotations, non-standard layouts, multiple languages mixed in one document) that rules can't.
2. **Natural-language property search** — "show me all 3-bedroom properties in Cocody that need roof repair". Turns free text into a structured filter.
3. **Expense categorization assistance** — given a vendor name + line items, suggest the right expense category.
4. **Summarization** — "what happened on this property last quarter?" produces a narrative from invoices, expenses, work orders, payments.
5. **Chat with an owner statement** — conversational Q&A grounded in an owner's statement + supporting documents.
6. **Anomaly detection** — "this utility bill is 4× last month's average, flag for review".
7. **Lease / contract review** — extract key clauses, flag unusual terms, compare against a template.
8. **Translation** — translate renter/owner communications between English, French, and local languages.

All of these share infrastructure that OCR also needs: a **model inference endpoint**, **job queue**, **result cache**, **budget control**, **per-tenant quotas**, and **audit logging**. Building OCR today without thinking about this ends up in duplication.

#### Shared "inference gateway" concept

Rather than two independent services (one for OCR, one for LLMs), the plan is a single **inference gateway** at `internal/shared/infrastructure/inference/` that both OCR and AI workloads call:

```
inference gateway
├── ocr provider          (PaddleOCR, TrOCR, Tesseract, optional cloud)
├── llm provider          (Ollama / llama.cpp / vLLM local, optional OpenAI/Anthropic/Bedrock)
├── embedding provider    (bge-m3, multilingual-e5 local)
├── vector store          (pgvector on the existing PostgreSQL)
├── job queue             (Redis-backed, already in the stack)
├── result cache          (hash-based, already designed for OCR — reused for LLM calls)
├── budget controller     (per-tenant quotas, daily caps, alerting)
└── audit log             (who asked what, which model answered, token count, cost)
```

The OCR service described in §9bis.3 is **a specific kind of inference provider** inside this gateway. Its interface (`SubmitRequest` / `OCRJob` / `OCRResult`) is intentionally shaped to match what a general `InferenceJob` would look like, so the refactor into the gateway is mostly renaming rather than restructuring.

#### Concrete design choices today that make the future easier

1. **Job + cache tables have room to grow.** The `ocr.ocr_jobs` schema uses generic `provider`, `latency_ms`, `cost_credits`, `metadata`, `result_json` columns. When the gateway expands, these tables are renamed (`ocr_jobs` → `inference_jobs`) and the `document_type` column becomes `job_type` (an enum widened to include `ocr.receipt`, `llm.extract_fields`, `llm.summarize`, `embed.document`, etc.). The ALTER TABLE is trivial because no business logic in the Go side depends on the current column shape beyond the interface.
2. **Schema is `ocr` today, will become `inference` later.** Both `ocr.ocr_jobs` and `ocr.ocr_cache` will be renamed via a Goose migration when the AI module lands. The namespace change costs one migration; the alternative (starting with a generic `inference` schema now) risks over-engineering before we know the shape.
3. **Sidecar container pattern reused.** The PaddleOCR sidecar in `docker/ocr/` teaches us how to run a Python ML service alongside the Go backend. The AI module's LLM inference sidecar will reuse the same pattern: a separate container built under `docker/llm/` (likely wrapping Ollama or vLLM), same networking model, same health-check / metrics / restart policy. The DevOps playbook is identical.
4. **Budget controller is generic.** The `daily_budget_per_tenant` concept in the OCR config is a placeholder for a future per-tenant quota service that will also cover LLM token spend, embedding generation, and any other metered AI workload. The concept, even if implemented lightly today for OCR, is the same primitive the AI module will reach for.
5. **Audit log structure.** The `ocr.ocr_jobs` table already logs `provider`, `latency_ms`, `cost_credits`, `created_by`, and redacted `result_json`. This is exactly the shape an auditor will want for LLM calls too — just with different provider names.

#### Self-hosted LLM recommendation (preview, not in Phase 10 scope)

When the AI module lands, the self-hosted-first principle applied to OCR here extends to LLMs:

- **Primary runtime**: **Ollama** — single-binary model server with a simple HTTP API, trivial to containerize, supports the models we need. Runs CPU or GPU.
- **Recommended models** for MAAGI's French/English workload (sized for a typical VPS):
  - **Qwen 2.5 7B Instruct** (quantized q4) — strong multilingual including French, ~5 GB RAM
  - **Mistral Nemo 12B** (quantized q4) — excellent French, ~8 GB RAM, worth the extra memory if the VPS has headroom
  - **bge-m3** embeddings (multilingual) — ~500 MB, runs alongside the LLM
- **Alternative**: **vLLM** for higher throughput if we ever move to GPU hosting. More operationally complex but 5–10× the throughput of Ollama on the same hardware.
- **Last-resort paid fallback**: Anthropic Claude Haiku (cheap, low latency) or OpenAI gpt-4o-mini, behind the same budget controller.

This is future work — the current proposal **does not commit** to shipping any of this in Phase 10. It is laid out here so that the OCR Phase 10 work is structured in a way that makes the eventual AI module a natural extension rather than a rewrite.

#### Explicit non-commitments

To be clear about what this subsection is **not** proposing for Phase 10:

- No LLM calls during OCR extraction — the Phase 10 extractors are rule-based, not AI-based.
- No embeddings, no vector search, no chat interface.
- No model fine-tuning.
- No change to the existing `ocr` package name or `ocr.*` schema. Rename happens later, when the AI module actually ships.

---

## 10. Implementation Phases

| Phase | Scope | Dependencies |
|---|---|---|
| **Phase 1 — Foundations** | `Expense`, `Vendor`, `VendorAccount` aggregates inside `internal/modules/financial/`; reconcile with existing `maintenance.contractors` (§4.4) — backfill vendor rows from contractors, preserve UUIDs, wire `ContractorService.CreateContractor` to also create the vendor row; extend ledger `account_type` CHECK; manual-entry API + approval workflow; backfill migration from `owner.owner_expenses`. | — |
| **Phase 2 — Ledger posting** | Wire accrual + payment + void postings in `LedgerService`. Add `expense_accrual` / `expense_payment` / `expense_void` source types. Backfill ledger entries for historic approved expenses. | Phase 1 |
| **Phase 2b — Read-only ledger refactor** | Introduce `LedgerAdjustment` aggregate + service. Retire `PostLedgerEntryModal.vue` and manual ledger-post endpoints. Convert manual credit/debit/payout endpoints to route through approvable adjustments or `OwnerPayout`. Ledger detail view becomes read-only with drill-down to source. | Phase 2 |
| **Phase 3 — Frontend (expenses)** | Feature module, list/detail/create views, tabs on owner/property/lease, document-hub integration, i18n (EN+FR), notifications, role gates, mobile-first record form. | Phase 1, 2 |
| **Phase 4 — Maintenance integration** | Add `WorkOrderCompletedEvent`, handler that creates an `Expense`, `assigned_vendor_id` on work orders, auto-generated-expense card on work order detail view. | Phase 1, 2 |
| **Phase 5 — Recurring expenses** | `RecurringExpenseSchedule` domain + scheduler job alongside `RecurringInvoiceGenerationCron`. UI for managing schedules, failure notifications, auto-pause after 5 failures. | Phase 1, 2 |
| **Phase 6 — Tax module link** | Tax installment due → expense creation handler. Tax payment → mark expense paid. | Phase 2, 5 |
| **Phase 7 — Bulk import** | `ExpenseImportProcessor` + CSV schema + validation. | Phase 1, 2 |
| **Phase 8 — Owner advances** | `OwnerAdvance` aggregate, disbursement + recoupment wiring in `PaymentService.RecordRentPayment`, owner-portal request flow (`/owners/me/financial/advances`), admin approval screen (nested under `/owners/:id/advances`), exposure report, notifications. | Phase 1, 2, 2b, 3 |
| **Phase 9 — Statement review & finalize** | Owner statement lifecycle (`draft → pending_review → finalized → sent`), review-and-edit UI, ledger-sourced statement generation, deferral + annotation + dispute actions, finalize event, owner-portal delivery. | Phase 2, 2b, 3, 8 |
| **Phase 10 — Generic OCR capability** | `internal/shared/infrastructure/ocr/` service, **self-hosted PaddleOCR + TrOCR sidecar container** (`docker/ocr/`), pluggable provider interface, `ocr.ocr_jobs` + `ocr.ocr_cache` tables (new `ocr` schema, Goose migrations), `OCRUploader.vue` shared component, initial wiring into expenses (receipts), payments (cheques), and maintenance (estimates + invoices). Paid cloud providers kept behind opt-in flags. Feature-flagged per tenant. Shaped for later merge into the AI module's inference gateway (see §9bis.13). | Phase 3 |
| **Phase 11 — Reporting & dashboards** | Expense statistics endpoint, dashboard KPIs, advance exposure dashboards, OCR cost reporting, vendor payables aging. | All prior |

Each phase produces independently mergeable PRs and is individually reversible (feature-flagged behind `expenses_v2_enabled`).

---

## 11. Migration Path from `owner.owner_expenses`

1. **Phase 1 backfill** copies every row from `owner.owner_expenses` into `expenses.expenses`, preserving `id`. Legacy rows are marked `bearer_type=owner` and `source_type=manual`.
2. The legacy `POST /owners/:id/statements/:statement_id/expenses` endpoint is kept as a **thin adapter** over the new service for the deprecation window.
3. `FinancialIntegrationService.RecordExpense()` delegates to `expenseService.Create()` internally.
4. Statement totals are **re-computed from the ledger** rather than from `SUM(owner_expenses.amount)`, removing the drift risk.
5. After one release cycle, the legacy endpoint and `owner.owner_expenses` table are retired via a DROP migration.

Backward compatibility is explicit and removable, not permanent.

---

## 12. Open Questions

1. **VendorAccount vs. generic payable** — do we commit to a new `VendorAccount` type now, or start with agency-internal cash tracking and introduce vendor accounts in Phase 5? Recommendation: introduce `VendorAccount` in Phase 1 to avoid a later reshuffle, but keep `vendor_id` nullable so expenses without a tracked vendor still work.
2. **Auto-approval thresholds** — should expenses below a configurable threshold (e.g., 25 000 XOF) auto-approve on creation? Makes sense for small recurring utilities but needs per-tenant configuration.
3. **Commission as expense?** — currently commissions are posted inside `PostRentPaymentDoubleEntry` and never show up as an expense. Should we reclassify them for reporting consistency, or keep them separate as "income distribution" rather than "expense"? Recommendation: **keep separate**. Commissions are income-splitting, not agency cost.
4. **Pass-through model** — the two-phase reimbursement flow (§5.4) is clean but operationally heavy. Do we need it in Phase 1, or can it wait? Recommendation: wait. Start with direct owner-bearer; add pass-through when a customer asks.
5. **Foreign-currency expenses** — an owner in Côte d'Ivoire might receive an EUR-denominated insurance bill. Do we support that now or defer? Recommendation: defer. Record in bill currency, flag FX as a Phase 9 reporting concern.
6. **OCR provider choice** — Google Vision is the cheapest and fastest option for typed receipts but weaker on handwriting; AWS Textract handles handwritten cheques better but costs ~3× more. Recommendation: ship with both, route per document type (see §9bis.10), and allow per-tenant override if a customer has an existing cloud provider relationship.
7. **Ledger adjustment approval threshold** — at what amount does an adjustment require a second approver? Recommendation: per-tenant setting, default 500 000 XOF (~750 EUR). Below that, a single admin approver is enough; above, two are required.
8. **Statement deferral visibility to owner** — when an admin defers an expense from a statement, should the owner see "deferred from last month" on the next statement, or should it appear as a normal line item? Recommendation: show the deferral explicitly ("Carried from March 2026: 120 000 XOF maintenance") to preserve trust — surprise deferrals are exactly the kind of thing owners complain about.
7. **Owner advance caps** — should the system enforce a hard cap on advances per owner (e.g. no more than 3 months of average net rent)? Or is that a soft warning at request time, with ultimate authority left to the agency admin? Recommendation: **soft warning**. Display the rolling 3-month average and flag requests that exceed it, but do not block.
8. **Owner advance interest / admin fee** — do any MAAGI customers currently charge interest or a fixed admin fee on advances? If yes, model the fee as a companion `Expense{category=bank_fees, bearer=owner}` created in the same transaction. If no, keep the field nullable and leave the UI simple.
9. **Multiple simultaneous advances** — can an owner have more than one open advance at a time? Recommendation: yes, but recoupment drains them FIFO (oldest first) to prevent indefinite "newest-first" refreshing that hides stale debt.
10. **Recoupment during vacancy** — what happens to an active advance when the property has no active lease and no rent is flowing in? Recommendation: status transitions to a new `stalled` sub-state (still `partially_recouped` but flagged) and triggers a notification to the agency admin after 90 days.

---

## 13. Success Criteria

- Every approved expense in the system has a matching `expense_accrual` transaction in `financial.ledger_entries`.
- `SUM(ledger_entries.amount WHERE source_type LIKE 'expense_%')` reconciles to `SUM(expenses.total_amount WHERE status IN ('approved','paid'))` per tenant, per period.
- `financial.owner_accounts.balance` no longer drifts from the net payable on owner statements over a 90-day window.
- A completed work order produces a visible expense on the owner's statement within one minute of completion.
- Recurring insurance, HOA, and SaaS expenses auto-create monthly without human intervention, with a documented audit trail of cron runs.
- The frontend `expenseApi.ts` contains no `mock` fallbacks — every endpoint it calls exists on the server.
- All strings are translated to English and French.
- Every outstanding owner advance appears in the exposure dashboard and ages correctly by day bucket.
- Recoupment of a rent receipt against an open advance is fully automatic — zero manual intervention from the moment the rent is recorded.
- Owner advances never appear in "expense" reports or totals — the two are cleanly separated in every surface.
- `SELECT COUNT(*) FROM financial.ledger_entries WHERE source_id IS NULL AND source_type IS NULL` returns zero. Every entry has a traceable source.
- `PostLedgerEntryModal.vue` is deleted from the codebase. Every commit that re-introduces free-form ledger writes is rejected in code review.
- OCR pre-fill hits ≥ 80% field accuracy on typed receipts and ≥ 60% on handwritten cheques, measured via the correction telemetry (`@field-corrected` events).
- An agency admin can open a draft owner statement, review and edit every line, and finalize in under 3 minutes for a typical 5-property owner.
- No expense that has been approved and ledger-posted is ever missing from an owner statement that covers its incurred date.

---

## 14. References

- Current state: `docs/implementation/agency/expenses/CURRENT_STATE_REVIEW.md`
- Ledger domain: `internal/modules/financial/domain/ledger_entry.go:13-50`
- Ledger service: `internal/modules/financial/application/services/ledger_service.go:79, 164, 275, 498, 568, 672`
- Work order: `internal/modules/maintenance/domain/work_order.go:40-41, 106-115, 346`
- Recurring schedule: `internal/modules/financial/domain/recurring_schedule.go:13-22, 220-231, 301-333`
- Scheduler: `internal/modules/financial/infrastructure/scheduler/financial_scheduler.go:75-78, 208`
- Tax account: `internal/modules/tax/domain/consolidated_tax_account.go:1-65`
- Legacy `OwnerExpense`: `internal/modules/owner/domain/financial.go:109-136`
