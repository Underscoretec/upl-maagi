# Proposal: Handling Terminated Leases with Outstanding Balances

**Date**: 2026-02-11
**Status**: Draft / Under Review
**Author**: Development Team
**Related Spec**: `docs/specifications/000-MAAGI_SPECIFICATIONS-v2.md` (Tenant tracking, section a.2)

---

## Problem Statement

When a lease reaches the `terminated` state, the current domain model treats it as a **terminal state** with no further transitions. However, in practice a renter may still owe money to the agency at the point of termination: unpaid rent, late fees, repair costs from the exit inventory, unpaid utility bills (CIE/SODECI), or unpaid rental charges.

The specification explicitly requires (section "Tenant tracking"):

> Once the exit inventory has been carried out, the tenant's final account is drawn up by deducting from his security deposit the estimate for the repair work validated by himself, unpaid SODECI and CIE invoices, unpaid rent and unpaid rental charges, if any.

> Contractually, the IA has thirty (30) days to reimburse the tenant's security deposit or balance of account.

> The application must be able to generate the all-account balance, manage the repayment deadlines, and track the tasks to be carried out by the teams, from the announcement of the tenant's departure to the settlement of the all-account balance, which may be in favor of the tenant (credit balance) or the owner (debit balance).

### Current State (What Exists Today)

| Component | Current Behavior | Gap |
|-----------|-----------------|-----|
| `Lease.Status` | `terminated` is a terminal state; no further transitions | No way to distinguish "settled" vs "unsettled" terminations |
| `RentPayment` | Individual records track per-period payments with statuses (pending, overdue, partial, paid) | Records exist independently; no aggregate "final balance" concept |
| `Invoice` (financial module) | Tracks `OutstandingAmount` per invoice | No rollup into a post-termination settlement document |
| `OwnerStatement` (owner module) | Period-based snapshots; no running balance | Cannot answer "what is the owner's balance right now?" without generating a statement |
| Security deposit | Stored as `Lease.SecurityDeposit` with `GetRefundableAmount()` | No deduction logic against outstanding debts |
| Exit inventory | Not yet implemented | No cost estimates feeding into final settlement |
| 30-day refund window | Not tracked | No deadline management for security deposit return |

### Business Rules to Satisfy

1. **Final Account Calculation** ("solde de tout compte"): Security deposit minus (unpaid rent + late fees + repair costs + unpaid utilities + unpaid charges). Result is either a credit (agency owes renter) or a debit (renter owes agency).
2. **30-Day Refund Window**: Agency has 30 calendar days from exit inventory to refund the tenant's credit balance.
3. **Debt Collection**: If the balance is a debit (renter owes), the agency must track and pursue collection.
4. **Renter History Retention**: The renter is "removed" from active management but their history is preserved for a configurable period.
5. **Owner Visibility**: Debit balances may affect the owner's monthly statement if the agency cannot recover the debt.

---

## Alternative 1: Lease Settlement Sub-Status

### Concept

Add a **settlement status** field to the existing `Lease` aggregate. The lease's primary status remains `terminated`, but a secondary field tracks the financial settlement lifecycle. This is the lightest-touch approach that extends the existing domain model without introducing new aggregates.

### Domain Model Changes

```go
// New settlement status enum
type LeaseSettlementStatus string

const (
    SettlementStatusNone       LeaseSettlementStatus = "none"        // No settlement needed (or lease not yet terminated)
    SettlementStatusPending    LeaseSettlementStatus = "pending"     // Awaiting final account calculation
    SettlementStatusInProgress LeaseSettlementStatus = "in_progress" // Settlement being processed
    SettlementStatusCompleted  LeaseSettlementStatus = "completed"   // Fully settled (zero balance)
    SettlementStatusDisputed   LeaseSettlementStatus = "disputed"    // Renter disputes charges
    SettlementStatusWrittenOff LeaseSettlementStatus = "written_off" // Debt deemed uncollectable
)

// Extended Lease fields
type Lease struct {
    // ... existing fields ...

    // Settlement tracking (populated on termination)
    SettlementStatus     LeaseSettlementStatus
    SettlementDueDate    *time.Time    // 30 days from exit inventory
    SecurityDepositHeld  domain.Money  // Original deposit held
    DeductionsTotal      domain.Money  // Sum of all deductions
    SettlementBalance    domain.Money  // Positive = credit to renter, negative = renter owes
    SettlementCompletedAt *time.Time
    SettlementNotes      string
}
```

### State Flow

```
Lease.Status = "active"
    |
    v
Lease.Status = "terminated"
Lease.SettlementStatus = "pending"
    |
    |-- Exit inventory conducted
    |-- Final account calculated
    |
    v
Lease.SettlementStatus = "in_progress"
    |
    |-- Credit balance -> agency refunds renter within 30 days
    |   |-- Refund completed -> SettlementStatus = "completed"
    |
    |-- Zero balance -> SettlementStatus = "completed"
    |
    |-- Debit balance -> renter owes money
        |-- Renter pays -> SettlementStatus = "completed"
        |-- Renter disputes -> SettlementStatus = "disputed"
        |-- Agency writes off -> SettlementStatus = "written_off"
```

### Key Methods on Lease

```go
func (l *Lease) InitiateSettlement(exitInventoryDate time.Time, deductions []SettlementDeduction) error
func (l *Lease) CalculateSettlementBalance() domain.Money
func (l *Lease) RecordSettlementPayment(amount domain.Money) error
func (l *Lease) CompleteSettlement() error
func (l *Lease) DisputeSettlement(reason string) error
func (l *Lease) WriteOffBalance(approvedBy domain.ID, reason string) error
func (l *Lease) IsSettlementOverdue() bool  // Past 30-day window with credit balance
```

### Database Migration

```sql
ALTER TABLE rental.leases
ADD COLUMN IF NOT EXISTS settlement_status VARCHAR(20) DEFAULT 'none',
ADD COLUMN IF NOT EXISTS settlement_due_date TIMESTAMPTZ,
ADD COLUMN IF NOT EXISTS security_deposit_held JSONB,
ADD COLUMN IF NOT EXISTS deductions_total JSONB,
ADD COLUMN IF NOT EXISTS settlement_balance JSONB,
ADD COLUMN IF NOT EXISTS settlement_completed_at TIMESTAMPTZ,
ADD COLUMN IF NOT EXISTS settlement_notes TEXT;

CREATE INDEX IF NOT EXISTS idx_leases_settlement_status
ON rental.leases(settlement_status) WHERE settlement_status != 'none';
```

### Advantages

- **Minimal change**: No new aggregates, repositories, or database tables. Extends existing Lease entity.
- **Simple querying**: "Show me all terminated leases with unsettled balances" is a single-table query.
- **Familiar model**: Developers already understand the Lease aggregate; settlement is just another lifecycle phase.
- **Atomic consistency**: Settlement state lives on the same aggregate as the lease, guaranteeing transactional consistency.

### Disadvantages

- **Aggregate bloat**: The Lease entity is already large (30+ fields). Adding 7 more fields increases cognitive load.
- **Single Responsibility concern**: Settlement is a distinct business process being shoehorned into the lease lifecycle.
- **Limited detail**: Tracking individual deduction line items (repair costs, unpaid rent breakdown, utility bills) requires either a JSONB blob or a separate child table, which dilutes the "no new tables" advantage.
- **Rigid**: If settlement rules diverge from lease rules (different permissions, different audit requirements, different workflows), they are coupled.
- **No running balance**: Only tracks the terminated-lease case. Cannot answer "does this renter owe money?" during an active lease.
- **No owner applicability**: Does nothing for the equivalent owner problem (no running balance for owners either).

### Effort Estimate

- Backend: ~3-4 days (domain changes, migration, service methods, HTTP endpoints)
- Frontend: ~2-3 days (settlement status display, settlement form, settlement actions on lease detail page)
- Tests: ~1-2 days

---

## Alternative 2: Split Responsibility with Account-per-Role Ledger (Recommended)

### Concept

Settlement involves two distinct concerns that belong to different modules:

| Concern | Nature | Module |
|---|---|---|
| **What is owed** — itemizing deductions from the security deposit (unpaid rent, repair costs, utilities, late fees, lease break fee) | Rental/lease domain knowledge | **Rental module** — knows lease terms, exit inventory findings, outstanding rent periods |
| **Collecting/refunding what is owed** — tracking payments, issuing refunds, enforcing deadlines, reporting | Financial operations | **Financial module** — already does this for every other money flow |

This alternative introduces three complementary concepts:

1. **`SettlementCalculation`** (rental module) — a value object produced at termination that itemizes what the renter owes or is owed. This is the "solde de tout compte" document.
2. **Role-specific account aggregates** (financial module) — `RenterAccount` and `OwnerAccount` as separate aggregate roots with their own lifecycles, statuses, and typed fields.
3. **Shared `LedgerEntry`** (financial module) — a single, unified ledger entry entity used by all account types. Same table, same invariants, same audit trail.

### Why Separate Aggregates with a Shared Ledger?

Today the financial module has `ClientID` on invoices and payments, but no entity that answers: **"What is this party's current financial position?"** This gap exists for both renters and owners:

| | Renter | Owner |
|---|---|---|
| **Money flows in** | Rent, fees, deposits paid to agency | Rents collected on their behalf by agency |
| **Money flows out** | Security deposit refund | Bi-monthly payouts (11th & 20th), minus commission & expenses |
| **Today** | Balance scattered across individual `RentPayment` records | Period-based `OwnerStatement` snapshots — no running balance |
| **Gap** | "Does this renter owe money?" requires scanning all payments | "What is this owner's current balance?" requires generating a statement |
| **What we need** | Running balance + account status | Running balance + real-time visibility |

But while the *need* is the same, the *domain rules* are different:

| Aspect | RenterAccount | OwnerAccount |
|---|---|---|
| Opened when | Lease activates | Owner registered |
| Closed when | Balance settled post-termination | Rarely/never |
| Lease-dependent | Yes (one per lease) | No (spans many leases and properties) |
| Documents produced | Settlement invoice | Monthly statement |
| Charges flow | Rent **from** renter to agency | Expenses **against** owner's balance |
| Payments flow | Renter **pays** agency | Agency **pays** owner |
| Status vocabulary | current, in_arrears, settling, awaiting_refund... | active, pending_payout, payout_processing... |

In DDD terms, these are **different aggregates** — different lifecycles, different invariants, different reasons to change. What's shared is the **ledger entry**: same schema, same table, same audit rules.

This is exactly how property ERPs, fintech systems, and payment processors are built:
- **One ledger model** (the `LedgerEntry` entity)
- **Many account aggregates** (`RenterAccount`, `OwnerAccount`, `AgencyAccount`)
- **Accounts define meaning**; the ledger provides mechanics

The owner module already has a comprehensive statement system (`OwnerStatement`, `PaymentSchedule`, `CommissionService`, payment wave processing). But statements are **snapshots** — they answer "what happened in January?" They don't answer "what is the owner's balance right now?" between statement periods. An `OwnerAccount` provides this real-time layer without replacing the existing statement system.

| Lifecycle Phase | Renter Account | Owner Account |
|---|---|---|
| **Opened** | Lease activated | Owner onboarded / first property managed |
| **Active** | Rent charges posted, payments recorded, late fees applied | Rent collected credited, commission deducted, expenses charged |
| **Settlement / Payout** | Settlement deductions posted, security deposit credited | Bi-monthly payout debited, statement generated from entries |
| **Closed** | Zero balance after settlement | Owner exits management |

### Domain Model — Financial Module (Account Aggregates)

#### RenterAccount — tracks what a renter owes (or is owed)

```go
type RenterAccount struct {
    domain.AggregateRoot

    // Identity
    RenterID        domain.ID
    RenterName      string
    RenterEmail     string
    RenterPhone     string

    // Lease context
    LeaseID         domain.ID
    PropertyID      domain.ID
    UnitID          *domain.ID
    OwnerID         domain.ID

    // Status (renter-specific lifecycle)
    Status          RenterAccountStatus

    // Running balance (positive = renter owes agency, negative = agency owes renter)
    Balance         domain.Money
    Currency        string

    // Security deposit held by agency
    SecurityDepositHeld domain.Money

    // Settlement context (populated after lease termination)
    SettlementDueDate   *time.Time  // 30 days from exit inventory
    SettlementInvoiceID *domain.ID

    // Lifecycle
    OpenedAt        time.Time
    ClosedAt        *time.Time

    Notes           string
    Metadata        domain.JSONMap
}

type RenterAccountStatus string

const (
    RenterStatusCurrent         RenterAccountStatus = "current"          // Active lease, balance zero or credit
    RenterStatusInArrears       RenterAccountStatus = "in_arrears"       // Active lease, renter owes money
    RenterStatusSettling        RenterAccountStatus = "settling"         // Lease terminated, settlement in progress
    RenterStatusAwaitingPayment RenterAccountStatus = "awaiting_payment" // Settlement done, renter owes
    RenterStatusAwaitingRefund  RenterAccountStatus = "awaiting_refund"  // Settlement done, agency owes refund
    RenterStatusInCollections   RenterAccountStatus = "in_collections"   // Escalated to legal
    RenterStatusSettled         RenterAccountStatus = "settled"          // Zero balance, account closed
    RenterStatusWrittenOff      RenterAccountStatus = "written_off"      // Debt forgiven
)
```

#### OwnerAccount — tracks what the agency owes an owner

```go
type OwnerAccount struct {
    domain.AggregateRoot

    // Identity
    OwnerID         domain.ID
    OwnerName       string
    OwnerEmail      string
    OwnerPhone      string

    // Status (owner-specific lifecycle)
    Status          OwnerAccountStatus

    // Running balance (positive = agency owes owner, negative = owner owes agency)
    Balance         domain.Money
    Currency        string

    // Commission configuration (denormalized from owner for fast access)
    CommissionType  string      // percentage, fixed, tiered
    CommissionRate  float64

    // Payment schedule
    PaymentScheduleID    *domain.ID
    PrimaryBankAccountID *domain.ID
    TaxManagement        string     // owner, agency, exempt

    // Last payout tracking
    LastStatementID *domain.ID
    LastPayoutDate  *time.Time

    // Lifecycle
    OpenedAt        time.Time
    ClosedAt        *time.Time

    Notes           string
    Metadata        domain.JSONMap
}

type OwnerAccountStatus string

const (
    OwnerStatusActive            OwnerAccountStatus = "active"             // Normal state
    OwnerStatusPendingPayout     OwnerAccountStatus = "pending_payout"     // Balance accumulated, awaiting payment wave
    OwnerStatusPayoutProcessing  OwnerAccountStatus = "payout_processing"  // Payment wave in progress
    OwnerStatusOverpaid          OwnerAccountStatus = "overpaid"           // Owner was paid more than earned
    OwnerStatusSuspended         OwnerAccountStatus = "suspended"          // Temporarily frozen
    OwnerStatusClosed            OwnerAccountStatus = "closed"             // Relationship ended
)
```

#### AgencyAccount (future phase) — tracks the agency's own position

```go
// AgencyAccount tracks the agency's financial position.
// One per tenant (agency). Receives commission entries, tracks cash held for owners.
// Not required for Phase 1 but completes the double-entry model.
type AgencyAccount struct {
    domain.AggregateRoot

    Status   AgencyAccountStatus
    Balance  domain.Money
    Currency string

    OpenedAt time.Time
    Metadata domain.JSONMap
}
```

### Shared Ledger Entry

All accounts share the same `LedgerEntry` entity — same table, same invariants, same audit trail. This is the accounting backbone.

```go
// LedgerEntry is an immutable line in the unified ledger.
// One event may create entries on multiple accounts (double-entry).
type LedgerEntry struct {
    domain.AggregateRoot

    // Which account this entry belongs to
    AccountID   domain.ID
    AccountType AccountType     // renter, owner, agency

    // Entry details
    EntryType   LedgerEntryType
    Category    string          // "rent", "commission", "maintenance", "tax", "settlement", "payout"
    Description string
    Amount      domain.Money    // Positive or negative relative to account (see sign conventions)
    Balance     domain.Money    // Running balance after this entry

    // Double-entry link — which account holds the other side of this transaction
    CounterpartyAccountID   *domain.ID
    CounterpartyAccountType *AccountType

    // Source reference — links back to the originating record
    SourceType  string         // "rent_charge", "payment", "late_fee", "commission", "expense", "payout", "settlement_deduction", "refund", "write_off"
    SourceID    *domain.ID     // Invoice ID, Payment ID, etc.

    // Transaction grouping — all entries created by the same event share this ID
    TransactionID domain.ID

    // Property context (for multi-property owners)
    PropertyID  *domain.ID

    OccurredAt  time.Time      // When the financial event happened
    PostedAt    time.Time      // When it was recorded in the ledger
    PostedBy    domain.ID
    Notes       string
}

type AccountType string

const (
    AccountTypeRenter AccountType = "renter"
    AccountTypeOwner  AccountType = "owner"
    AccountTypeAgency AccountType = "agency"
)

type LedgerEntryType string

const (
    EntryTypeCharge   LedgerEntryType = "charge"
    EntryTypePayment  LedgerEntryType = "payment"
    EntryTypeCredit   LedgerEntryType = "credit"
    EntryTypeDebit    LedgerEntryType = "debit"
    EntryTypeRefund   LedgerEntryType = "refund"
    EntryTypeWriteOff LedgerEntryType = "write_off"
)
```

### Double-Entry: One Event, Multiple Accounts

The key difference from the previous version: a single business event posts entries to **multiple accounts** linked by `TransactionID` and `CounterpartyAccountID`. This gives automatic reconciliation.

**Renter pays 150,000 XOF rent (owner's commission is 10%):**

| Account | Entry Type | Amount | Balance After | Counterparty |
|---|---|---|---|---|
| RenterAccount | payment | -150,000 | 0 | OwnerAccount |
| OwnerAccount | credit | +135,000 | +135,000 | RenterAccount |
| AgencyAccount* | credit | +15,000 | +15,000 | OwnerAccount |

*AgencyAccount is optional Phase 2. Without it, the commission is just a debit on the OwnerAccount.*

**Agency pays owner in bi-monthly wave:**

| Account | Entry Type | Amount | Balance After | Counterparty |
|---|---|---|---|---|
| OwnerAccount | payment | -135,000 | 0 | AgencyAccount |
| AgencyAccount* | debit | -135,000 | -120,000 | OwnerAccount |

**Why this matters:**
- `SUM(all entries across all accounts for a TransactionID)` should net to zero — automatic reconciliation check
- Every entry on the owner's account traces back to the renter payment that caused it
- Audit trail is complete: you can follow money from renter → agency → owner

**Sign conventions:**

| Entry | Renter Account | Owner Account | Agency Account (future) |
|---|---|---|---|
| Rent charged / collected | +Amount (renter owes) | +Amount (agency owes owner) | — |
| Payment received / issued | -Amount (renter paid) | -Amount (payout to owner) | +Amount (agency received) |
| Late fee | +Amount (renter owes more) | — | — |
| Commission deducted | — | -Amount (deducted from owner) | +Amount (agency earned) |
| Expense charged | — | -Amount (deducted from owner) | — |
| Security deposit applied | -Amount (credit to renter) | — | — |
| Settlement deduction | +Amount (charge to renter) | — | — |

### Domain Model — Rental Module (Settlement Calculation)

The rental module produces the settlement calculation as a value object — a one-time computation based on lease state at termination:

```go
// SettlementCalculation is produced by the rental module when a lease terminates.
// It represents the "solde de tout compte" — the itemized final account.
type SettlementCalculation struct {
    LeaseID             domain.ID
    LeaseNumber         string
    PropertyID          domain.ID
    UnitID              *domain.ID
    RenterID            domain.ID
    OwnerID             domain.ID

    TerminationDate     time.Time
    ExitInventoryDate   *time.Time

    SecurityDepositHeld domain.Money
    Deductions          []SettlementDeduction

    DeductionsTotal     domain.Money
    NetBalance          domain.Money  // SecurityDeposit - Deductions. Positive = refund to renter.

    CalculatedBy        domain.ID
    CalculatedAt        time.Time
    Notes               string
}

type SettlementDeduction struct {
    Type                 DeductionType
    Description          string
    Amount               domain.Money
    Reference            string        // Invoice number, work order ID, rent period
    DocumentURL          string
    AcknowledgedByRenter bool
}

type DeductionType string

const (
    DeductionUnpaidRent     DeductionType = "unpaid_rent"
    DeductionLateFees       DeductionType = "late_fees"
    DeductionRepairCost     DeductionType = "repair_cost"
    DeductionUtilityBill    DeductionType = "utility_bill"
    DeductionCleaningFee    DeductionType = "cleaning_fee"
    DeductionKeyReplacement DeductionType = "key_replacement"
    DeductionLeaseBreakFee  DeductionType = "lease_break_fee"
    DeductionOther          DeductionType = "other"
)
```

The rental module publishes this via a domain event:

```go
type LeaseSettlementCalculatedEvent struct {
    domain.BaseEvent
    Calculation SettlementCalculation
}
```

### How It Flows — Renter Settlement

```
 RENTAL MODULE                              FINANCIAL MODULE
 --------------                              ----------------

 Lease activated ----LeaseActivatedEvent-----> RenterAccount created
                                              Status: current
                                              SecurityDepositHeld recorded

 Monthly rent due ---PaymentDueEvent--------> Entry: charge "Rent - Feb 2026" +150,000 XOF
                                              Balance: 150,000

 Renter pays --------PaymentReceivedEvent---> Entry: payment "Payment received" -150,000 XOF
                                              Balance: 0, Status: current

 Renter misses rent -PaymentOverdueEvent----> Entry: debit "Late fee" +3,000 XOF
                                              Status: in_arrears

 Lease terminated -> Rental module produces SettlementCalculation
                     Publishes LeaseSettlementCalculatedEvent
                         |
                         v
                     Financial module posts entries:
                       Entry: charge  "Unpaid rent - Jan"    +150,000
                       Entry: debit   "Late fee - Jan"       +3,000
                       Entry: charge  "Repair: kitchen"      +45,000
                       Entry: credit  "Security deposit"     -300,000
                       -------------------------------------------
                       Balance: -102,000 (agency owes renter)
                       Status: awaiting_refund
                       SettlementDueDate: exit_date + 30 days

                     Agency refunds --> Entry: refund -102,000 -> Balance: 0
                                        Status: closed
```

### How It Flows — Owner Payouts

```
 RENTAL MODULE                              FINANCIAL MODULE
 --------------                              ----------------

 Owner onboarded ---OwnerCreatedEvent-------> OwnerAccount created
                                              Status: active
                                              Commission config recorded

 Rent collected from renter                 > Entry: credit "Rent collected - Unit A" +150,000
   (PaymentReceivedEvent for renter           Entry: debit  "Commission (10%)"       -15,000
    triggers credit to owner account)         Balance: 135,000

 Maintenance expense approved               > Entry: debit "Plumbing repair"         -45,000
                                              Balance: 90,000

 11th of month - payment wave               > Entry: payment "Payout - Wave 1"       -90,000
   (PaymentSchedule triggers payout)          Balance: 0
                                              OwnerAccount.LastPayoutDate updated
                                              Existing OwnerStatement generated from entries

 More rent collected mid-month               > Entry: credit "Rent collected - Unit B" +200,000
                                              Balance: 200,000
                                              Status: pending_payout

 20th of month - payment wave               > Entry: payment "Payout - Wave 2"       -200,000
                                              Balance: 0
```

### Relationship with Existing Owner Statement System

The existing `OwnerStatement` system is **not replaced**. It continues to work as the periodic reporting document. The `OwnerAccount` enhances it:

| Concern | Before (OwnerStatement only) | After (OwnerAccount + OwnerStatement) |
|---|---|---|
| "What is the owner's balance right now?" | Generate a statement to find out | Query `OwnerAccount.Balance` |
| "What happened in January?" | Generate an `OwnerStatement` for the period | Generate statement FROM ledger entries for the period |
| "Which owners are owed money?" | Query all owners + compute | Query `OwnerAccount WHERE balance > 0` |
| Bi-monthly payout waves | Exists (PaymentSchedule + PayoutService) | Same — payout posts a payment entry to the account |
| Real-time owner portal | Not possible without running computation | `OwnerAccount.Balance` shown directly |

The `OwnerStatementService.GenerateStatement()` can optionally source its `RentalIncomes`, `Expenses`, and `Adjustments` from the account's ledger entries for the period, rather than re-querying the source systems.

### What Each Module Owns

**Rental module owns:**
- Lease terms, exit inventory, outstanding rent calculations
- Producing the `SettlementCalculation` with itemized deductions
- Publishing `LeaseSettlementCalculatedEvent`

**Owner module owns:**
- Owner onboarding, commission configuration, bank accounts
- Payment schedule configuration (bi-monthly 11th & 20th)
- Statement generation and delivery
- Payout wave orchestration (existing `OwnerPayoutService`)

**Financial module owns:**
- The `RenterAccount` and `OwnerAccount` aggregates and the shared `LedgerEntry` entity
- Account status transitions and enforcement (separate status sets per account type)
- Running balance maintenance and reconciliation
- Double-entry posting: one event creates linked entries on multiple accounts
- Settlement invoice creation (from renter settlement calculation)
- Refund deadline tracking and reminders
- Collection escalation and write-off
- Financial reporting and dashboards
- Owner statement data sourcing (ledger entries for period)

**Neither module duplicates the other's work.**

### Database Migration

```sql
-- =====================================================
-- Financial module: Account-per-Role Ledger
-- Separate tables per account type, unified ledger_entries
-- =====================================================

-- ----- Renter Accounts -----

CREATE TABLE IF NOT EXISTS financial.renter_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,

    renter_id UUID NOT NULL,
    renter_name VARCHAR(200),
    renter_email VARCHAR(200),
    renter_phone VARCHAR(50),

    lease_id UUID NOT NULL,
    property_id UUID NOT NULL,
    unit_id UUID,
    owner_id UUID NOT NULL,

    status VARCHAR(30) NOT NULL DEFAULT 'current',
    balance JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    currency VARCHAR(3) NOT NULL DEFAULT 'XOF',

    security_deposit_held JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    settlement_due_date TIMESTAMPTZ,
    settlement_invoice_id UUID,

    opened_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    closed_at TIMESTAMPTZ,

    notes TEXT,
    metadata JSONB DEFAULT '{}',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_renter_status CHECK (status IN (
        'current', 'in_arrears', 'settling', 'awaiting_payment',
        'awaiting_refund', 'in_collections', 'settled', 'written_off'
    ))
);

CREATE INDEX IF NOT EXISTS idx_renter_accounts_tenant ON financial.renter_accounts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_renter_accounts_renter ON financial.renter_accounts(renter_id);
CREATE INDEX IF NOT EXISTS idx_renter_accounts_lease ON financial.renter_accounts(lease_id);
CREATE INDEX IF NOT EXISTS idx_renter_accounts_status ON financial.renter_accounts(status);
CREATE INDEX IF NOT EXISTS idx_renter_accounts_property ON financial.renter_accounts(property_id);

-- One open account per renter per lease
CREATE UNIQUE INDEX IF NOT EXISTS uq_renter_accounts_lease_active
ON financial.renter_accounts(renter_id, lease_id)
WHERE closed_at IS NULL;

-- ----- Owner Accounts -----

CREATE TABLE IF NOT EXISTS financial.owner_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,

    owner_id UUID NOT NULL,
    owner_name VARCHAR(200),
    owner_email VARCHAR(200),
    owner_phone VARCHAR(50),

    status VARCHAR(30) NOT NULL DEFAULT 'active',
    balance JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    currency VARCHAR(3) NOT NULL DEFAULT 'XOF',

    commission_type VARCHAR(20),       -- percentage, fixed, tiered
    commission_rate NUMERIC(5,2),

    payment_schedule_id UUID,
    primary_bank_account_id UUID,
    tax_management VARCHAR(20) DEFAULT 'owner',  -- owner, agency, exempt

    last_statement_id UUID,
    last_payout_date TIMESTAMPTZ,

    opened_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    closed_at TIMESTAMPTZ,

    notes TEXT,
    metadata JSONB DEFAULT '{}',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_owner_status CHECK (status IN (
        'active', 'pending_payout', 'payout_processing',
        'overpaid', 'suspended', 'closed'
    ))
);

CREATE INDEX IF NOT EXISTS idx_owner_accounts_tenant ON financial.owner_accounts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_owner_accounts_owner ON financial.owner_accounts(owner_id);
CREATE INDEX IF NOT EXISTS idx_owner_accounts_status ON financial.owner_accounts(status);

-- One open account per owner
CREATE UNIQUE INDEX IF NOT EXISTS uq_owner_accounts_owner_active
ON financial.owner_accounts(owner_id)
WHERE closed_at IS NULL;

-- ----- Shared Ledger Entries -----
-- Single table for all account types with double-entry support.

CREATE TABLE IF NOT EXISTS financial.ledger_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,

    account_id UUID NOT NULL,          -- FK to renter_accounts OR owner_accounts (enforced by app)
    account_type VARCHAR(20) NOT NULL, -- renter, owner, agency

    entry_type VARCHAR(20) NOT NULL,   -- charge, payment, credit, debit, refund, write_off
    category VARCHAR(50),              -- rent, commission, maintenance, tax, settlement, payout, etc.
    description TEXT NOT NULL,
    amount JSONB NOT NULL,
    balance JSONB NOT NULL,            -- Running balance after this entry

    -- Double-entry: links this entry to the other side of the transaction
    counterparty_account_id UUID,
    counterparty_account_type VARCHAR(20),

    source_type VARCHAR(50),           -- rent_charge, payment, late_fee, commission, expense, payout, settlement_deduction, security_deposit_credit, refund, write_off
    source_id UUID,

    -- Groups all entries created by the same business event (for reconciliation)
    transaction_id UUID NOT NULL,

    property_id UUID,                  -- Per-property tracking for multi-property owners

    occurred_at TIMESTAMPTZ NOT NULL,  -- When the financial event happened
    posted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    posted_by UUID,
    notes TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_ledger_account_type CHECK (account_type IN ('renter', 'owner', 'agency')),
    CONSTRAINT chk_ledger_entry_type CHECK (entry_type IN ('charge', 'payment', 'credit', 'debit', 'refund', 'write_off'))
);

CREATE INDEX IF NOT EXISTS idx_ledger_entries_account ON financial.ledger_entries(account_id);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_tenant ON financial.ledger_entries(tenant_id);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_posted ON financial.ledger_entries(posted_at);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_occurred ON financial.ledger_entries(occurred_at);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_source ON financial.ledger_entries(source_type, source_id);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_transaction ON financial.ledger_entries(transaction_id);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_property ON financial.ledger_entries(property_id)
    WHERE property_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_ledger_entries_category ON financial.ledger_entries(category);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_counterparty ON financial.ledger_entries(counterparty_account_id)
    WHERE counterparty_account_id IS NOT NULL;

-- Reconciliation view: verify that all entries for a transaction net to zero
CREATE OR REPLACE VIEW financial.transaction_reconciliation AS
SELECT
    transaction_id,
    COUNT(*) AS entry_count,
    SUM((amount->>'amount')::NUMERIC) AS net_amount,
    CASE WHEN SUM((amount->>'amount')::NUMERIC) = 0 THEN 'balanced' ELSE 'unbalanced' END AS status
FROM financial.ledger_entries
GROUP BY transaction_id;
```

### Repository Interfaces (Financial Module)

Separate repositories per aggregate, plus a shared ledger repository. This reflects the DDD principle: one repository per aggregate root, plus the shared ledger entry entity.

```go
// ----- Renter Account Repository -----

type RenterAccountRepository interface {
    Create(ctx context.Context, account *RenterAccount) error
    GetByID(ctx context.Context, id, tenantID domain.ID) (*RenterAccount, error)
    GetByRenterID(ctx context.Context, renterID, tenantID domain.ID) (*RenterAccount, error)
    GetByLeaseID(ctx context.Context, leaseID, tenantID domain.ID) (*RenterAccount, error)
    GetActiveByRenter(ctx context.Context, renterID, tenantID domain.ID) (*RenterAccount, error)
    Update(ctx context.Context, account *RenterAccount) error

    // Renter-specific queries
    FindByStatus(ctx context.Context, status RenterAccountStatus, tenantID domain.ID) ([]*RenterAccount, error)
    FindByProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*RenterAccount, error)
    FindInArrears(ctx context.Context, tenantID domain.ID) ([]*RenterAccount, error)
    FindAwaitingRefund(ctx context.Context, tenantID domain.ID) ([]*RenterAccount, error)
    FindOverdueRefunds(ctx context.Context, tenantID domain.ID) ([]*RenterAccount, error)

    // Aggregations
    GetTotalOutstanding(ctx context.Context, tenantID domain.ID) (domain.Money, error)
}

// ----- Owner Account Repository -----

type OwnerAccountRepository interface {
    Create(ctx context.Context, account *OwnerAccount) error
    GetByID(ctx context.Context, id, tenantID domain.ID) (*OwnerAccount, error)
    GetByOwnerID(ctx context.Context, ownerID, tenantID domain.ID) (*OwnerAccount, error)
    GetActiveByOwner(ctx context.Context, ownerID, tenantID domain.ID) (*OwnerAccount, error)
    Update(ctx context.Context, account *OwnerAccount) error

    // Owner-specific queries
    FindByStatus(ctx context.Context, status OwnerAccountStatus, tenantID domain.ID) ([]*OwnerAccount, error)
    FindPendingPayout(ctx context.Context, tenantID domain.ID) ([]*OwnerAccount, error)

    // Aggregations
    GetTotalOwed(ctx context.Context, tenantID domain.ID) (domain.Money, error)
}

// ----- Shared Ledger Repository -----
// One repository for ledger entries, used by all account types.

type LedgerRepository interface {
    // Write
    PostEntry(ctx context.Context, entry *LedgerEntry) error
    PostEntries(ctx context.Context, entries []*LedgerEntry) error  // Atomic batch for double-entry

    // Read by account
    GetEntries(ctx context.Context, accountID, tenantID domain.ID, offset, limit int) ([]*LedgerEntry, error)
    GetEntriesByDateRange(ctx context.Context, accountID, tenantID domain.ID, from, to time.Time) ([]*LedgerEntry, error)
    GetEntriesByProperty(ctx context.Context, accountID, propertyID, tenantID domain.ID, from, to time.Time) ([]*LedgerEntry, error)
    GetEntriesByCategory(ctx context.Context, accountID, tenantID domain.ID, category string) ([]*LedgerEntry, error)

    // Read by transaction (for reconciliation — retrieves all sides of a double-entry)
    GetEntriesByTransactionID(ctx context.Context, transactionID, tenantID domain.ID) ([]*LedgerEntry, error)

    // Reconciliation
    GetUnbalancedTransactions(ctx context.Context, tenantID domain.ID) ([]domain.ID, error)
}
```

### API Endpoints

Following the existing conventions:
- Financial module: resources directly under `/api/v1/` (like `/api/v1/invoices`, `/api/v1/payments`, `/api/v1/revenue`)
- Rental module: nested under `/api/v1/rental/` (like `/api/v1/rental/leases`, `/api/v1/rental/renters`)
- Path parameters use `:id` (Gin router convention)

The API presents a **unified `/api/v1/accounts` resource**. Separate aggregates are a backend concern — the consumer works with "accounts" and filters by type. The handler resolves the account type from the database and delegates to the appropriate repository.

```
# Unified Accounts — financial module
# (follows /api/v1/{resource} pattern)
GET    /api/v1/accounts                                   List all accounts (?type=renter|owner&status=...&property_id=...)
GET    /api/v1/accounts/:id                               Get account by ID (works for any type — UUIDs are globally unique)
GET    /api/v1/accounts/:id/entries                       Ledger entries (paginated, ?from=...&to=...&category=...&property_id=...)
GET    /api/v1/accounts/:id/statement                     Generate account statement for date range
POST   /api/v1/accounts/:id/entries                       Post manual adjustment entry
POST   /api/v1/accounts/:id/write-off                     Write off outstanding balance

# Type-scoped convenience queries (pre-filtered views with domain-specific semantics)
GET    /api/v1/accounts/renters/in-arrears                Renters with outstanding balances
GET    /api/v1/accounts/renters/overdue-refunds           Renters past 30-day refund deadline
GET    /api/v1/accounts/owners/pending-payout             Owners with balance awaiting next payment wave

# Shared ledger — financial module (reconciliation / admin)
GET    /api/v1/ledger/transactions/:id                    All entries for a transaction (both sides of double-entry)
GET    /api/v1/ledger/unbalanced                          Transactions that don't net to zero

# Settlement calculation — rental module
# (follows /api/v1/rental/{resource} pattern)
POST   /api/v1/rental/leases/:id/settlement/calculate     Calculate settlement
GET    /api/v1/rental/leases/:id/settlement               Get settlement calculation
POST   /api/v1/rental/leases/:id/settlement/deductions    Add/edit deduction before finalizing
POST   /api/v1/rental/leases/:id/settlement/finalize      Finalize and publish to financial module
```

**How the handler resolves type**: `GET /api/v1/accounts/:id` looks up the ID in both `renter_accounts` and `owner_accounts` (or uses the `account_type` stored on `ledger_entries`). The response includes an `account_type` field so the consumer knows what it's looking at. This keeps the URL space clean while the backend maintains separate aggregates.

### Events

```go
// Rental module publishes:
LeaseActivatedEvent              // -> Financial module opens RenterAccount
LeaseSettlementCalculatedEvent   // -> Financial module posts settlement entries + creates settlement invoice
PaymentDueEvent                  // -> Financial module posts rent charge entry to RenterAccount
PaymentOverdueEvent              // -> Financial module posts late fee entry to RenterAccount

// Owner module publishes:
OwnerOnboardedEvent              // -> Financial module opens OwnerAccount
OwnerPayoutProcessedEvent        // -> Financial module posts payout entry to OwnerAccount

// Financial module publishes:
RenterAccountOpenedEvent         // RenterAccount created
OwnerAccountOpenedEvent          // OwnerAccount created
RenterAccountStatusChangedEvent  // Status transition on renter account
OwnerAccountStatusChangedEvent   // Status transition on owner account
RenterAccountSettledEvent        // Zero balance, renter account closing
RefundOverdueEvent               // Renter past 30-day refund window
AccountSentToCollectionsEvent    // Renter escalated to collections
LedgerEntriesPostedEvent         // Entries posted (includes TransactionID for reconciliation)
```

### Advantages

- **DDD-correct**: Separate aggregates for separate lifecycles. RenterAccount and OwnerAccount have different invariants, different statuses, different reasons to change — so they are different aggregates. No type-discriminator hacks.
- **Accounting-correct**: Double-entry via shared `LedgerEntry` with `TransactionID` and `CounterpartyAccountID`. One event creates linked entries on multiple accounts. `SUM(entries for transaction) = 0` is a built-in reconciliation check.
- **No duplication**: Rental module calculates settlement, financial module executes. Owner module configures payouts, financial module tracks the balance. Each module does what it knows.
- **Real-time visibility for everyone**: Owners see their balance in real time (spec requirement). Renters see theirs. No more "generate a statement to find out."
- **Owner statement integration**: The existing `OwnerStatement` can source data from ledger entries for a period. Renter payments automatically flow as credits to the owner account via double-entry.
- **Complete audit trail**: Every entry links to its counterparty and groups by transaction. Money can be traced from renter → agency → owner.
- **Original problem dissolves**: "Terminated lease with outstanding balance" is just a renter account with status `awaiting_payment`. No special case.
- **Scales naturally**: AgencyAccount can be added in a future phase using the same `LedgerEntry` table — no migration needed, just a new aggregate and new entries.

### Disadvantages

- **More tables**: Three tables (`renter_accounts`, `owner_accounts`, `ledger_entries`) instead of one `party_accounts` table. But each table is simpler and strongly typed.
- **Two modules involved**: Settlement requires coordination between rental and financial via events.
- **Running balance maintenance**: Balance on each account must stay in sync with its entries. Needs periodic reconciliation logic (the `transaction_reconciliation` view helps).
- **Owner system overlap**: The owner module already has statement generation. Need clear ownership rules for what sources from the account vs. what is computed independently. Migration path needed.
- **Effort**: Larger scope than a renter-only solution — but the separate aggregates are actually simpler to implement individually than a type-discriminated generic account.

### Effort Estimate

- Backend (rental side): ~2-3 days (settlement calculation, deduction gathering, event publishing)
- Backend (financial side): ~8-10 days (RenterAccount aggregate, OwnerAccount aggregate, shared LedgerEntry, separate repositories, migration, double-entry posting logic, event handlers for both renter and owner flows)
- Backend (owner integration): ~2-3 days (wire owner events to account, statement sourcing from ledger)
- Frontend: ~5-7 days (renter account list/detail with ledger, owner account list/detail with ledger, settlement view, balance widgets, reconciliation dashboard for admin)
- Tests: ~3-4 days

---

## Alternative 3: Financial Module Settlement Invoice

### Concept

Handle the post-termination balance entirely within the **financial module** by creating a **Settlement Invoice** (or "Final Account Invoice") that consolidates all outstanding debts and credits. The rental module's role ends at termination; the financial module picks up from there using its existing invoice and payment infrastructure.

This approach treats the post-termination balance as a financial concern, not a rental concern.

### Flow

```
Lease terminated (rental module)
    |
    v
LeaseTerminatedEvent consumed by Financial module
    |
    v
Financial module creates "Settlement Invoice"
    |-- Line item: Security deposit held (credit)
    |-- Line item: Unpaid rent for months X, Y (debit)
    |-- Line item: Late fees (debit)
    |-- Line item: Repair costs from exit inventory (debit)
    |-- Line item: Unpaid CIE bill (debit)
    |-- Line item: Unpaid SODECI bill (debit)
    |-- Line item: Early termination fee (debit)
    |
    v
Invoice.OutstandingAmount calculated
    |
    |-- Positive (renter owes) -> Standard invoice collection workflow
    |   |-- Reminders sent automatically
    |   |-- Payment recorded when renter pays
    |   |-- Overdue tracking via existing InvoiceStatus = "overdue"
    |
    |-- Negative (agency owes renter) -> Refund payment created
        |-- Payment of type "refund" initiated
        |-- 30-day deadline tracked via Invoice.DueDate
        |-- Completed when refund processed
```

### Domain Model Changes

```go
// New invoice type constant in financial module
const InvoiceTypeSettlement InvoiceType = "settlement"

// New payment type constant
const PaymentTypeSettlement PaymentType = "settlement"

// Extended Invoice metadata for settlement-specific data
type SettlementInvoiceMetadata struct {
    LeaseID             domain.ID       `json:"lease_id"`
    LeaseNumber         string          `json:"lease_number"`
    RenterID            domain.ID       `json:"renter_id"`
    PropertyID          domain.ID       `json:"property_id"`
    TerminationDate     time.Time       `json:"termination_date"`
    ExitInventoryDate   *time.Time      `json:"exit_inventory_date"`
    SecurityDepositHeld domain.Money    `json:"security_deposit_held"`
    SettlementType      string          `json:"settlement_type"` // "refund" or "collection"
}

// Invoice items would be used as deduction/credit line items:
// - InvoiceItem { Description: "Security Deposit Refund", UnitPrice: -500000, Quantity: 1 }
// - InvoiceItem { Description: "Unpaid Rent - January 2026", UnitPrice: 150000, Quantity: 1 }
// - InvoiceItem { Description: "Late Fee - January 2026", UnitPrice: 3000, Quantity: 1 }
// - InvoiceItem { Description: "Repair: Kitchen faucet replacement", UnitPrice: 45000, Quantity: 1 }
```

### Rental Module Changes

```go
// Minimal change: add a reference to the settlement invoice
type Lease struct {
    // ... existing fields ...
    SettlementInvoiceID *domain.ID  // Reference to financial module invoice
}
```

### Event Handler (Financial Module)

```go
func (h *SettlementHandler) HandleLeaseTerminated(ctx context.Context, event LeaseTerminatedEvent) error {
    // 1. Query rental module for all outstanding rent payments
    // 2. Query maintenance module for pending repair costs
    // 3. Get lease security deposit amount
    // 4. Create settlement invoice with all line items
    // 5. If balance favors renter, set DueDate = exitInventoryDate + 30 days
    // 6. If balance favors agency, begin standard collection workflow
    return h.invoiceService.CreateSettlementInvoice(ctx, settlementData)
}
```

### Advantages

- **Reuses existing infrastructure**: The financial module already has invoices, payments, reminders, overdue tracking, and reporting. No new aggregates needed.
- **Unified financial view**: Settlement balances appear alongside all other financial data in dashboards, owner statements, and reports.
- **Familiar workflow**: Agency staff already know how to manage invoices and payments. Settlement follows the same patterns.
- **Minimal new code**: Mostly configuration and event handling. The heavy lifting (payment processing, reminders, overdue marking) already exists.

### Disadvantages

- **Domain purity**: Settlement is a rental business concept being modeled as a financial instrument. The "why" (lease termination with obligations) is buried in invoice metadata rather than being explicit in the domain.
- **Limited settlement-specific workflow**: Disputes, renter acknowledgment of deductions, write-offs, and collection escalation don't map cleanly to the invoice lifecycle. Invoice statuses (draft, sent, viewed, partial, paid, overdue, cancelled, refunded, disputed) partially overlap but don't fully capture settlement semantics.
- **Cross-module coupling**: The financial module's event handler needs intimate knowledge of the rental domain to gather all outstanding amounts, creating tight coupling.
- **Querying complexity**: "Show all unsettled terminated leases" requires joining rental.leases with financial.invoices filtered by type and metadata.
- **Spec gap**: The specification describes the "solde de tout compte" as a distinct document with specific business rules (30-day window, renter acknowledgment, repair validation). An invoice doesn't capture all these semantics.
- **No running balance**: Only addresses the termination case. Does not provide real-time account status for active renters or owners.

### Effort Estimate

- Backend: ~3-4 days (new invoice type, event handler, settlement-specific queries, lease reference field)
- Frontend: ~2-3 days (settlement invoice view with lease context, deduction line items display, refund tracking)
- Tests: ~1-2 days

---

## Comparison Matrix

| Criteria | Alt 1: Sub-Status | Alt 2: Account-per-Role Ledger | Alt 3: Settlement Invoice |
|---|---|---|---|
| **Domain clarity** | Medium - Settlement mixed into Lease | High - Rental calculates, financial executes; separate aggregates per role | Low - Settlement lost in invoice model |
| **DDD correctness** | Low - Financial concern on rental aggregate | High - Separate aggregates for separate lifecycles; shared ledger entity | Medium - Reuses existing aggregate |
| **Accounting correctness** | Low - No ledger concept | High - Double-entry with counterparty linking and transaction grouping | Low - Single-sided invoice |
| **Spec alignment** | Medium - Captures balance only | High - Models "solde de tout compte" + real-time status | Medium - Captures amounts only |
| **Renter account status** | None - Only terminated leases | High - Every renter has running account with typed statuses | None - Scattered across invoices |
| **Owner account status** | None | High - Every owner has running balance with typed statuses | None |
| **Active lease arrears** | None - Only at termination | High - `in_arrears` visible during active lease | None |
| **Deduction tracking** | Low - JSONB or separate table | High - Itemized calculation + ledger entries with double-entry | Medium - Invoice line items |
| **Dispute handling** | Low - Single field | Medium - Account status + dispute flow | Low - Generic invoice dispute |
| **Collection escalation** | Low - Not modeled | High - `in_collections` status on renter account | Low - Would need extension |
| **30-day refund tracking** | Medium - Field only | High - `awaiting_refund` + deadline on renter account | Medium - DueDate reused |
| **Owner statement integration** | Medium - Cross-module query | High - OwnerAccount entries feed statements; existing system preserved | High - Already in financial |
| **Owner real-time balance** | None | High - `OwnerAccount.Balance` | None |
| **Renter portal visibility** | Medium | High - Balance + ledger always available | Medium - Shows as invoice |
| **Reconciliation** | None | High - Transaction-based reconciliation; entries must net to zero | None |
| **Audit trail** | Low - Single entity | High - Money traceable from renter → agency → owner | Medium - Invoice history |
| **Financial logic duplication** | High - Payment tracking on Lease | None - Financial module handles all | Low - Reuses invoices |
| **Implementation effort** | Low (~6-9 days) | Medium-High (~20-27 days) | Low (~6-9 days) |
| **Extensibility** | Low - Coupled to Lease | High - AgencyAccount adds via same ledger table; no migration | Medium - Constrained by invoices |

---

## Recommendation

**Alternative 2 (Split Responsibility + Account-per-Role Ledger)** is the recommended approach for the following reasons:

1. **The original question dissolves**: "How do we handle a terminated lease where the renter still owes money?" stops being a special case. Every renter has a `RenterAccount` with a balance. If non-zero after termination, the account stays open. The lease is terminated (rental concern). The debt is tracked (financial concern).

2. **Solves two problems at once**: The `OwnerAccount` gives owners real-time balance visibility — a spec requirement ("see in real time which tenants are up to date and which are not"). It supplements the existing `OwnerStatement` system without replacing it.

3. **DDD and accounting correct**: Separate aggregates for separate lifecycles (renter ≠ owner). Shared `LedgerEntry` with double-entry provides automatic reconciliation and complete audit trail. This is how property ERPs, fintech systems, and payment processors are built.

4. **No duplication**: Rental calculates settlement. Financial executes. Owner module configures payouts. Financial tracks balances. Each module does what it knows.

5. **Natural integration**: Renter payments automatically create credits on the owner account via double-entry. Owner statements source from ledger entries. Everything lives in the financial module where reporting happens.

6. **Future-proof**: `AgencyAccount` can be added as a third aggregate using the same `ledger_entries` table — no migration needed. The pattern also supports payment plans, renter credit scoring, vendor payment tracking, and collection agency integration.

### Suggested Implementation Order

**Phase 1: Renter Account (financial module)**
1. Domain model: `RenterAccount` aggregate with renter-specific statuses
2. Domain model: shared `LedgerEntry` entity with double-entry support (`CounterpartyAccountID`, `TransactionID`)
3. Database migration: `financial.renter_accounts` and `financial.ledger_entries`
4. `RenterAccountRepository` + `LedgerRepository` implementations
5. Event handler: `LeaseActivatedEvent` -> open `RenterAccount`, record security deposit
6. Event handlers: `PaymentDueEvent` -> post charge entry, `PaymentReceivedEvent` -> post payment entry
7. HTTP endpoints: `/api/v1/accounts` — unified listing, detail, ledger entries (renter flow)

**Phase 2: Settlement calculation (rental module)**
8. `SettlementCalculation` value object and `SettlementDeduction` types
9. Settlement calculation service: gathers outstanding rent, late fees, exit inventory costs, utility debts
10. HTTP endpoints: `/api/v1/rental/leases/:id/settlement` — calculate, add deductions, finalize
11. Event: `LeaseSettlementCalculatedEvent` published on finalization

**Phase 3: Settlement execution (financial module)**
12. Event handler: `LeaseSettlementCalculatedEvent` -> post settlement entries to `RenterAccount`, apply security deposit credit, create settlement invoice, set refund deadline
13. Account status transitions: `settling` -> `awaiting_payment`/`awaiting_refund` -> `settled`/`written_off`/`in_collections`
14. Scheduled job: check for overdue refunds, publish `RefundOverdueEvent`

**Phase 4: Owner Account (financial module)**
15. Domain model: `OwnerAccount` aggregate with owner-specific statuses
16. Database migration: `financial.owner_accounts` (ledger_entries table already exists)
17. `OwnerAccountRepository` implementation (reuses `LedgerRepository`)
18. Event handler: `OwnerOnboardedEvent` -> open `OwnerAccount`
19. Double-entry wiring: rent payment on renter account posts credit + commission debit on owner account
20. Wire payout events to post payment entries on owner account
21. HTTP endpoints: owner type support on `/api/v1/accounts` + `/api/v1/accounts/owners/pending-payout`
22. Optional: `OwnerStatementService` sources line items from ledger entries

**Phase 5: Frontend**
23. Renter account list page with status badges and balance
24. Renter account detail page with ledger entries timeline
25. Settlement calculation page for terminated leases (deduction itemization)
26. Owner account list page with balance and payout status
27. Owner account detail page with ledger entries (filterable by property)
28. Balance widgets on owner/renter portals
29. Reconciliation dashboard for admin (unbalanced transactions)
30. Overdue refund and arrears alerts on agency dashboard

**Phase 6 (future): Agency Account**
31. `AgencyAccount` aggregate — tracks commissions earned and cash held for owners
32. Extend double-entry: rent payment creates three entries (renter, owner, agency)
33. Full three-way reconciliation

---

## Open Questions

1. **Who approves the settlement calculation?** Should it require manager approval before being sent to the renter, or is the accountant's calculation sufficient?
2. **Renter acknowledgment**: Should the renter explicitly acknowledge/accept deductions via the portal, or is notification sufficient?
3. **Partial refund timing**: If some deductions are disputed but others are not, should the undisputed portion be refunded immediately?
4. **Write-off authority**: What threshold or approval level is needed to write off an uncollectable balance?
5. **Owner impact**: When a renter debt is written off, does it reduce the owner's next payment, or does the agency absorb the loss?
6. **Retention period**: How long should completed/closed accounts be retained before archival?
7. **Owner account migration**: Should existing owners get `OwnerAccount` records backfilled with historical entries, or start with a zero balance going forward?
8. **Multi-property owners**: One `OwnerAccount` per owner (with per-property entries via `property_id` on `LedgerEntry`), or one account per owner-property pair? The proposal assumes one account per owner with property filtering at the entry level.
9. **AgencyAccount timing**: When should the `AgencyAccount` (Phase 6) be introduced? It completes the double-entry model but adds scope. Can be deferred until commission reporting or bank reconciliation is needed.
