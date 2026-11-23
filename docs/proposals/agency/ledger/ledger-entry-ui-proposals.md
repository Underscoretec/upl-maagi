# Ledger Entry UI Proposals

## Context

### Current State

The MAAGI financial module uses a **triple-account system** with a **double-entry ledger**:

| Account Type | Table | Purpose | Balance Meaning |
|---|---|---|---|
| **Renter** | `financial.renter_accounts` | Tracks what a renter owes (per lease) | Positive = renter owes agency |
| **Owner** | `financial.owner_accounts` | Tracks what the agency owes an owner (across all properties) | Positive = agency owes owner |
| **Agency** | Implicit (no table yet) | Tracks agency earnings (commissions, fees) | Commissions = delta between renter payment and owner credit |

### Ledger Entry Types

| Entry Type | Used On | Effect |
|---|---|---|
| `charge` | Renter | Increases renter debt (rent, fees, penalties) |
| `payment` | Renter, Owner | Renter: reduces debt. Owner: records payout |
| `credit` | Owner | Increases what agency owes owner (rent income, adjustments) |
| `debit` | Owner | Reduces what agency owes owner (expense deductions) |
| `refund` | Both | Returns funds |
| `write_off` | Renter | Forgives outstanding debt |

### Double-Entry Flow (Rent Collection)

When a renter pays 100,000 XOF rent with 10% agency commission:

```
Transaction ID: txn-abc-123

Renter Account:  payment  -100,000 XOF  (reduces renter debt)
Owner Account:   credit   +90,000 XOF   (agency owes owner, net of commission)

Agency keeps: 10,000 XOF commission (implicit)
```

### What Exists Today

**Backend endpoints**:
- `POST /accounts/renters/{id}/ledger/charges` — Post charge to renter
- `POST /accounts/renters/{id}/ledger/payments` — Post payment to renter
- `LedgerService.PostRentPaymentDoubleEntry()` — Double-entry rent collection (service only, no REST endpoint)
- `OwnerAccountService.PostCredit()` / `PostDebit()` / `PostPayout()` — Owner entries (service only, no REST endpoints)

**Frontend**: No UI for creating ledger entries. No agency account tab.

**Missing**:
- REST endpoints for owner credit/debit/payout
- REST endpoint for double-entry rent payment
- UI for any ledger entry creation
- Agency account tracking and UI

---

## Financial Flow Integration Map

This section clarifies how ledger entries integrate with invoices, payments, statements, and commissions.

### 1. Invoice -> Ledger Entry (Charge)

**Trigger**: When a rental invoice is generated (manually or via recurring schedule) and sent to a renter.

**Current flow**: Invoices are created via `POST /invoices` and exist independently in `financial.invoices`. They do NOT automatically create ledger entries.

**Proposed integration**: When an invoice status changes to `sent`, automatically post a `charge` entry to the renter's ledger:

```
Invoice #INV-2026-0042 sent to Jean Dupont
  -> Renter Account: charge +150,000 XOF
     category: "rent"
     source_type: "invoice", source_id: INV-2026-0042
     description: "Rent - March 2026"
```

This ensures the renter's balance reflects outstanding invoices immediately.

### 2. Payment -> Ledger Entry (Double-Entry)

**Trigger**: When a payment is completed (via gateway webhook or manual recording).

**Current flow**: Payments are tracked in `financial.payments` with status lifecycle (`pending` -> `processing` -> `completed`). The `PostRentPaymentDoubleEntry` service exists but is not called automatically on payment completion.

**Proposed integration**: When a payment status changes to `completed`, call `PostRentPaymentDoubleEntry`:

```
Payment #PAY-123 completed (150,000 XOF via Orange Money)
  -> Renter Account:  payment  -150,000 XOF  (renter debt cleared)
  -> Owner Account:   credit   +135,000 XOF  (net of 10% commission)
  -> Agency implicit: +15,000 XOF commission earned

  source_type: "payment", source_id: PAY-123
  Linked invoice: INV-2026-0042 status -> "paid"
```

### 3. Statement Generation -> Ledger Snapshot

**Trigger**: Agency generates an owner financial statement (monthly or on-demand via `StatementGenerator`).

**Current flow**: Statements are generated via the `GenerateStatementModal`. They summarize financial activity.

**Proposed integration**: Statements should be generated FROM the ledger, not independently:

```
Owner Statement - February 2026 for Amadou Diallo
  Sources: All ledger entries on Amadou's owner account where
           occurred_at BETWEEN 2026-02-01 AND 2026-02-28

  Line items:
  - Rent income (Property A, Unit 1):  +135,000 XOF
  - Rent income (Property A, Unit 2):  +90,000 XOF
  - Maintenance deduction:             -25,000 XOF
  - Previous balance carried forward:  +50,000 XOF
  ────────────────────────────────────────────────
  Statement balance:                   +250,000 XOF
```

The statement itself does NOT create ledger entries. It is a read-only report built from existing entries.

### 4. Owner Payout -> Ledger Entry (Debit/Payment)

**Trigger**: Agency pays an owner via bank transfer (transfer order).

**Current flow**: Transfer orders are managed via `TransferOrderManager`. The `PostPayout` service method exists but has no REST endpoint.

**Proposed integration**: When a transfer order is executed:

```
Transfer Order #TO-2026-015 executed (250,000 XOF to Amadou's bank)
  -> Owner Account: payment  -250,000 XOF  (reduces what agency owes)
     category: "payout"
     source_type: "transfer_order", source_id: TO-2026-015
     description: "Payout - February 2026"
```

### 5. Commission -> Agency Ledger Entry

**Trigger**: When a commission is calculated and approved.

**Current flow**: Commissions are tracked in `financial.commissions` with lifecycle `calculated` -> `approved` -> `paid`. They exist independently.

**Proposed integration**: Commissions are already implicitly captured in the double-entry (the delta between renter payment and owner credit). For explicit tracking, when a commission is approved:

```
Commission #COM-456 approved (15,000 XOF for rent collection)
  -> Agency Account: credit +15,000 XOF
     category: "commission_income"
     source_type: "commission", source_id: COM-456
```

---

## Proposal A: "Inline Actions" — Quick-Post from Account Detail

**Concept**: Add action buttons at the top of each account's ledger tab. Clicking opens a slide-over panel with a compact form.

### Renter Account Actions

| Button | Entry Type | Use Case |
|---|---|---|
| + Post Charge | `charge` | Monthly rent, late fees, utility charges, maintenance fees |
| + Record Payment | `payment` | Cash/check payment received, bank transfer confirmed |
| + Post Refund | `refund` | Overpayment return, deposit refund |

### Owner Account Actions

| Button | Entry Type | Use Case |
|---|---|---|
| + Post Credit | `credit` | Rent income, adjustment in owner's favor |
| + Post Debit | `debit` | Maintenance deduction, management fees, tax withholding |
| + Record Payout | `payment` | Bank transfer to owner executed |

### Form Fields

```
┌──────────────────────────────────────────┐
│  Post Charge to Jean Dupont              │
│                                          │
│  Amount *        [___________] XOF       │
│                                          │
│  Category *      [rent          ▾]       │
│    rent | utilities | late_fee |          │
│    maintenance | security_deposit |       │
│    penalty | other                        │
│                                          │
│  Description *   [________________]      │
│                                          │
│  Date            [2026-02-14    📅]      │
│                                          │
│  Property        Résidence Riviera (RO)  │
│                                          │
│  Link to Invoice [Select invoice  ▾]     │
│                  (optional)              │
│                                          │
│  Notes           [________________]      │
│                                          │
│        [Cancel]           [Post Entry]   │
└──────────────────────────────────────────┘
```

**Key addition**: The "Link to Invoice" dropdown lets the user tie a charge to an existing invoice (populates `source_type: "invoice"` and `source_id`). Similarly, "Record Payment" can link to an existing payment record.

### Double-Entry Option

When recording a renter payment, offer a toggle: **"Auto-credit owner account"**. When enabled, the system calls `PostRentPaymentDoubleEntry` instead of a simple payment entry, ensuring the owner gets credited and commission is calculated.

```
┌──────────────────────────────────────────┐
│  Record Payment from Jean Dupont         │
│                                          │
│  Amount *        [150,000______] XOF     │
│                                          │
│  ☑ Auto-credit owner account             │
│    Owner: Amadou Diallo                  │
│    Commission rate: 10%                  │
│    Owner receives: 135,000 XOF           │
│    Agency commission: 15,000 XOF         │
│                                          │
│  ...                                     │
└──────────────────────────────────────────┘
```

**Backend needed**:
- `POST /accounts/owners/{id}/ledger/credits` (new)
- `POST /accounts/owners/{id}/ledger/debits` (new)
- `POST /accounts/owners/{id}/ledger/payouts` (new)
- `POST /accounts/renters/{id}/ledger/double-entry-payment` (new — wraps `PostRentPaymentDoubleEntry`)

---

## Proposal B: "Batch Ledger Wizard" — Bulk Entry from the Accounts List

**Concept**: A multi-step wizard for posting the same type of entry to multiple accounts at once.

### Primary Use Cases

1. **Monthly rent charges**: On the 1st of each month, post rent charges to all active renter accounts
2. **Late fee application**: On the 10th, apply late fees to all accounts still in arrears
3. **Owner payouts**: On the 15th and 28th (bi-monthly), record payouts to all owners with positive balances
4. **Utility charges**: Post shared utility costs across all units in a property

### UX Flow

```
Step 1: Select Operation
┌──────────────────────────────────────────┐
│  What would you like to do?              │
│                                          │
│  ○ Post charges to renters               │
│  ○ Record payments from renters          │
│  ○ Credit owner accounts                 │
│  ○ Record owner payouts                  │
│  ○ Apply late fees                       │
└──────────────────────────────────────────┘

Step 2: Select Accounts
┌──────────────────────────────────────────┐
│  Filter: [All Properties ▾] [Active ▾]   │
│                                          │
│  ☑ Select All (47 accounts)              │
│  ──────────────────────────────────────  │
│  ☑ Jean Dupont    Riviera Unit 1  Curr.  │
│  ☑ Marie Konan    Riviera Unit 2  Arr.   │
│  ☐ Fatou Sow      Cocody Unit 3   Curr.  │
│  ...                                     │
└──────────────────────────────────────────┘

Step 3: Entry Details
┌──────────────────────────────────────────┐
│  Amount mode:                            │
│  ○ Same amount for all: [_______] XOF   │
│  ● Per-account (from lease rent amount)  │
│                                          │
│  Category: [rent ▾]                      │
│  Description: [Rent - March 2026]        │
│  Date: [2026-03-01 📅]                   │
│                                          │
│  ☑ Auto-create invoices                  │
│  ☑ Auto-credit owner accounts            │
└──────────────────────────────────────────┘

Step 4: Review & Confirm
┌──────────────────────────────────────────┐
│  47 charges to post                      │
│  Total: 7,050,000 XOF                   │
│                                          │
│  Jean Dupont    150,000 XOF → balance    │
│  Marie Konan    100,000 XOF → balance    │
│  ...                                     │
│                                          │
│  [Cancel]              [Post 47 Entries] │
└──────────────────────────────────────────┘
```

### Integration with Invoices and Statements

- **"Auto-create invoices" toggle**: When enabled, each charge also generates an invoice in `financial.invoices`. The ledger entry's `source_type` is set to `"invoice"` and links to the created invoice.
- **"Auto-credit owner accounts" toggle**: When enabled for rent charges, the system uses `PostRentPaymentDoubleEntry` so owner accounts are credited and commissions calculated in the same transaction.
- **Statement impact**: All entries posted via batch appear in the next owner statement automatically (statements are generated from ledger entries).

**Backend needed**:
- `POST /accounts/renters/ledger/batch` — Batch charge/payment posting
- `POST /accounts/owners/ledger/batch` — Batch credit/debit/payout posting
- Integration with `InvoiceService.CreateInvoice()` for auto-invoice generation

---

## Proposal C: "Contextual Entry Points" — Multiple Entry Points Throughout the App

**Concept**: Place "Record Payment" and "Post Charge" buttons at natural touchpoints across the app. A shared `PostLedgerEntryModal.vue` component handles the form everywhere.

### Entry Points and Pre-filled Context

| Location | Button | Pre-filled Fields |
|---|---|---|
| **Lease Detail** | "Record Rent Payment" | Renter account, property, unit, amount = monthly rent, category = "rent", auto-credit owner ON |
| **Lease Detail** | "Post Charge" | Renter account, property, unit, category dropdown |
| **Property Units Tab** | "Charge Tenant" (per unit) | Renter account from active lease, property, unit |
| **Owner Payment Dashboard** | "Record Payout" | Owner account, amount = current balance, category = "payout" |
| **Owner Payment Dashboard** | "Post Debit" | Owner account, category dropdown (maintenance, tax, fee) |
| **Invoice Detail** | "Record Payment" | Renter account, amount = invoice total, source = invoice, auto-credit owner ON |
| **Payment Detail** | "Post to Ledger" | Account from payment context, amount, source = payment |
| **Financial Dashboard** | "Quick Entry" | Blank form, user selects account type and account |
| **Account Detail** | Inline actions | Same as Proposal A |

### Shared Component API

```typescript
// PostLedgerEntryModal.vue props
interface LedgerEntryModalProps {
  accountId?: string
  accountType: 'renter' | 'owner' | 'agency'
  entryType: 'charge' | 'payment' | 'credit' | 'debit' | 'refund' | 'payout'
  prefill?: {
    amount?: number
    currency?: string
    category?: string
    description?: string
    propertyId?: string
    sourceType?: string    // 'invoice' | 'payment' | 'transfer_order'
    sourceId?: string
    notes?: string
  }
  enableDoubleEntry?: boolean  // Show "auto-credit owner" toggle
  commissionRate?: number      // Pre-fill commission rate
  ownerAccountId?: string      // For double-entry counterparty
}

// Usage from Lease Detail
openLedgerEntryModal({
  accountId: lease.renterAccountId,
  accountType: 'renter',
  entryType: 'payment',
  prefill: {
    amount: lease.monthlyRent,
    category: 'rent_payment',
    description: `Rent - ${currentMonthName}`,
    propertyId: lease.propertyId
  },
  enableDoubleEntry: true,
  commissionRate: engagement.commissionRate,
  ownerAccountId: owner.accountId
})
```

### Integration with Existing Financial Workflows

**From Invoice**: When viewing an invoice, the "Record Payment" button opens the modal pre-filled with the invoice amount and links the ledger entry back to the invoice via `source_type: "invoice"`. If the payment covers the full invoice amount, the invoice status is updated to `paid`.

**From Payment**: When a payment is confirmed (e.g., via gateway webhook), a "Post to Ledger" button appears on the payment detail. This ensures payments received through external gateways get properly recorded in the ledger.

**From Transfer Order**: When a transfer order for an owner payout is executed, the "Mark as Paid" action creates a `payment` entry on the owner account with `source_type: "transfer_order"`.

**Statement Generation**: The `GenerateStatementModal` already queries ledger entries by date range. All entries created via any of these entry points automatically appear in statements. No additional integration needed.

---

## Proposal D: "Agency Account Tab" — Dedicated Agency Financial Tracking

**Concept**: Add a third tab ("Agency") to the Account Ledger view alongside "Renter Accounts" and "Owner Accounts". This tab tracks the agency's own financial position: commissions earned, operating expenses, and net income.

### Why It's Needed

Currently, agency commissions are **implicit** — they exist as the delta between renter payments and owner credits. There is no place for the agency to:
- See total commissions earned this month
- Record operating expenses (office rent, staff salaries, software subscriptions)
- Track agency-specific income (engagement fees, document processing fees)
- View a P&L-style breakdown of agency finances

### Data Model

The `AccountTypeAgency` constant already exists in the domain (`ledger_entry.go:58`). Ledger entries with `account_type: "agency"` can be posted today. What's missing is:

1. **An `agency_accounts` table** — One per tenant (the agency itself)
2. **REST endpoints** for agency ledger entries
3. **Frontend tab and views**

### Agency Account Schema

```sql
CREATE TABLE IF NOT EXISTS financial.agency_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id),
    name VARCHAR(200) NOT NULL DEFAULT 'Agency Operating Account',
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    balance JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    fiscal_year_start DATE,
    opened_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    closed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    version INT NOT NULL DEFAULT 1,
    UNIQUE(tenant_id)  -- One agency account per tenant
);
```

### Agency Ledger Entry Categories

| Category | Entry Type | Source | Description |
|---|---|---|---|
| `commission_income` | `credit` | Automatic (from double-entry) | Commission earned on rent collection |
| `engagement_fee` | `credit` | Manual or from engagement | Fee for property engagement/onboarding |
| `document_fee` | `credit` | Manual | Document processing fee |
| `late_fee_income` | `credit` | Automatic (from late fee charge) | Late fee revenue |
| `office_rent` | `debit` | Manual | Monthly office rent |
| `staff_salary` | `debit` | Manual | Staff compensation |
| `software` | `debit` | Manual | Software subscriptions |
| `marketing` | `debit` | Manual | Marketing expenses |
| `maintenance_advance` | `debit` | Manual | Maintenance paid on behalf of owner |
| `tax_payment` | `debit` | Manual | Tax obligations |
| `bank_fees` | `debit` | Manual | Banking charges |
| `misc_income` | `credit` | Manual | Other income |
| `misc_expense` | `debit` | Manual | Other expenses |

### UI: Agency Tab in Account Ledger

```
┌─────────────────────────────────────────────────────┐
│  Account Ledger                                      │
│                                                      │
│  [Renter Accounts (47)] [Owner Accounts (12)] [Agency]│
│                                                      │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐          │
│  │ Net       │  │ Income   │  │ Expenses │          │
│  │ Balance   │  │ (MTD)    │  │ (MTD)    │          │
│  │ 2.4M XOF │  │ 3.1M XOF│  │ 0.7M XOF│          │
│  └──────────┘  └──────────┘  └──────────┘          │
│                                                      │
│  [+ Record Income]  [+ Record Expense]               │
│                                                      │
│  ┌─────────────────────────────────────────────┐    │
│  │ Date       │ Category        │ Desc   │ Amt  │    │
│  │ 2026-02-14 │ commission      │ Rent.. │ +15K │    │
│  │ 2026-02-13 │ commission      │ Rent.. │ +13K │    │
│  │ 2026-02-10 │ office_rent     │ Feb..  │ -80K │    │
│  │ 2026-02-05 │ engagement_fee  │ New..  │ +50K │    │
│  │ 2026-02-01 │ staff_salary    │ Jan..  │ -350K│    │
│  └─────────────────────────────────────────────┘    │
│                                                      │
│  Showing 1-20 of 156 entries                         │
└─────────────────────────────────────────────────────┘
```

### Automatic Commission Posting

When `PostRentPaymentDoubleEntry` is called, a **third entry** is added to the transaction for the agency account:

```
Transaction ID: txn-abc-123

Renter Account:  payment  -100,000 XOF   (renter debt reduced)
Owner Account:   credit   +90,000 XOF    (agency owes owner)
Agency Account:  credit   +10,000 XOF    (commission earned)

Net: -100,000 + 90,000 + 10,000 = 0 (balanced)
```

This makes commissions **explicit** in the ledger, visible in the Agency tab, and part of the triple-entry audit trail.

### Backend Needed

- `financial.agency_accounts` table + migration
- `AgencyAccount` domain entity
- `AgencyAccountRepository` + service
- REST endpoints:
  - `POST /accounts/agency/ledger/income` — Record income
  - `POST /accounts/agency/ledger/expense` — Record expense
  - `GET /accounts/agency/ledger` — List entries
  - `GET /accounts/agency/stats` — KPIs (net balance, MTD income, MTD expenses)
- Update `PostRentPaymentDoubleEntry` to post a third entry to the agency account

---

## Recommendation

### Phased Implementation

| Phase | What | Why | Effort |
|---|---|---|---|
| **Phase 1** | Proposal A (inline actions) + owner REST endpoints | Quick win, enables manual entry from account detail | Small |
| **Phase 2** | Proposal D (agency account tab) + triple-entry commission | Makes agency finances visible, completes the accounting model | Medium |
| **Phase 3** | Proposal C (contextual entry points) + invoice/payment integration | Natural workflow, reduces clicks, ensures ledger-invoice consistency | Medium |
| **Phase 4** | Proposal B (batch wizard) | Unlocks month-end bulk operations for large agencies | Large |

### Integration Priority

1. **Payment -> Ledger** (Phase 1): When a payment is marked complete, post to ledger automatically
2. **Invoice -> Charge** (Phase 3): When an invoice is sent, post a charge to the renter ledger
3. **Transfer Order -> Payout** (Phase 3): When a transfer is executed, post a payout to the owner ledger
4. **Commission -> Agency** (Phase 2): When rent is collected, post commission to the agency account
5. **Statement from Ledger** (Phase 3): Generate statements by querying ledger entries for a date range
