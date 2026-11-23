# Ledger Entry UI & Agency Account - Implementation Plan

**Date**: February 14, 2026
**Status**: Not Started
**Approach**: Incremental extension of existing financial module (DDD)
**Branch**: `fix/agency-bugs`
**Proposal**: `docs/proposals/agency/ledger/ledger-entry-ui-proposals.md`

---

## Table of Contents

1. [Overview](#overview)
2. [Architecture Summary](#architecture-summary)
3. [Phase 1: Inline Actions + Owner REST Endpoints](#phase-1-inline-actions--owner-rest-endpoints)
4. [Phase 2: Agency Account Tab + Triple-Entry Commission](#phase-2-agency-account-tab--triple-entry-commission)
5. [Phase 3: Contextual Entry Points + Invoice/Payment Integration](#phase-3-contextual-entry-points--invoicepayment-integration)
6. [Phase 4: Batch Ledger Wizard](#phase-4-batch-ledger-wizard)
7. [Critical Files Reference](#critical-files-reference)
8. [Verification](#verification)

---

## Overview

The MAAGI financial module has a functional ledger system with domain services for posting entries (`PostRentPaymentDoubleEntry`, `PostCredit`, `PostDebit`, `PostPayout`), but most of these are only accessible programmatically. There is no UI for creating ledger entries, no REST endpoints for owner account operations, and no agency financial tracking.

This plan implements four proposals from the ledger entry UI proposal document:

- **Proposal A**: Inline action buttons on account detail pages
- **Proposal B**: Batch wizard for bulk operations
- **Proposal C**: Contextual entry points throughout the app
- **Proposal D**: Agency account tab with explicit commission tracking

**Key architectural decisions**:
- Extend the existing financial module (no new DDD module needed)
- Agency account uses a new `financial.agency_accounts` table (one per tenant)
- `PostRentPaymentDoubleEntry` becomes a triple-entry: renter debit + owner credit + agency commission
- All new endpoints follow the existing `account_handler.go` pattern
- Shared `PostLedgerEntryModal.vue` component used across all entry points

---

## Architecture Summary

### Triple-Account System (Current)

```
Renter Account (per lease)      ← charge, payment, refund, write_off
Owner Account  (per owner)      ← credit, debit, payment (payout)
Agency Account (per tenant) NEW ← credit (income), debit (expense)
```

### Financial Flow Integration

```
Invoice (sent)      ──→ Renter: charge    (source_type: "invoice")
Payment (completed) ──→ Renter: payment   + Owner: credit + Agency: credit
Transfer (executed) ──→ Owner: payment    (source_type: "transfer_order")
Commission (approved)──→ Agency: credit   (source_type: "commission")
```

### Module Structure (Extensions)

```
internal/modules/financial/
├── domain/
│   ├── agency_account.go          # NEW: Agency account entity
│   ├── account_repositories.go    # MODIFY: Add AgencyAccountRepository
│   ├── ledger_entry.go            # Existing (already has AccountTypeAgency)
│   └── ...
├── application/services/
│   ├── agency_account_service.go  # NEW: Agency account service
│   ├── owner_account_service.go   # Existing (PostCredit/PostDebit/PostPayout already exist)
│   ├── ledger_service.go          # MODIFY: Triple-entry in PostRentPaymentDoubleEntry
│   └── ...
├── infrastructure/repositories/
│   ├── agency_account_repository.go # NEW: GORM implementation
│   └── ...
└── presentation/
    ├── handlers/
    │   └── account_handler.go     # MODIFY: Add owner + agency + double-entry endpoints
    └── routes/
        └── financial_routes.go    # MODIFY: Register new routes
```

### Frontend Structure (Extensions)

```
frontend/maagi-ui/src/
├── features/financial/
│   ├── components/
│   │   ├── PostLedgerEntryModal.vue  # NEW: Shared ledger entry form
│   │   ├── AgencyAccountTab.vue      # NEW: Agency tab component
│   │   └── BatchLedgerWizard.vue     # NEW: Phase 4 wizard
│   └── views/
│       └── AccountsListView.vue      # MODIFY: Add agency tab, inline actions
├── services/
│   └── accountApi.ts                 # MODIFY: Add new API methods
├── types/
│   └── account.ts                    # MODIFY: Add agency types
└── locales/enhanced/
    ├── en/financial.json             # MODIFY: Add ledger entry translations
    └── fr/financial.json             # MODIFY: Add ledger entry translations
```

---

## Phase 1: Inline Actions + Owner REST Endpoints

**Goal**: Enable manual ledger entry posting from account detail pages. Expose owner account operations via REST.

### 1.1 Owner Account REST Endpoints (Backend)

**Modify**: `internal/modules/financial/presentation/handlers/account_handler.go`

Add 3 new handler methods that delegate to the existing `OwnerAccountService` methods:

| Endpoint | Handler Method | Delegates To |
|---|---|---|
| `POST /accounts/owners/:id/ledger/credits` | `PostOwnerCredit` | `ownerAccountService.PostCredit()` |
| `POST /accounts/owners/:id/ledger/debits` | `PostOwnerDebit` | `ownerAccountService.PostDebit()` |
| `POST /accounts/owners/:id/ledger/payouts` | `PostOwnerPayout` | `ownerAccountService.PostPayout()` |

Request body for each:

```go
type PostOwnerLedgerEntryRequest struct {
    Amount      float64 `json:"amount" binding:"required,gt=0"`
    Currency    string  `json:"currency" binding:"required"`
    Category    string  `json:"category" binding:"required"`
    Description string  `json:"description" binding:"required"`
    OccurredAt  string  `json:"occurred_at"`          // optional, defaults to now
    SourceType  string  `json:"source_type"`           // optional: "invoice", "transfer_order", etc.
    SourceID    string  `json:"source_id"`             // optional: linked entity ID
    Notes       string  `json:"notes"`                 // optional
    PropertyID  string  `json:"property_id"`           // optional context
}
```

**Pattern**: Follow the existing `PostRenterCharge` and `PostRenterPayment` handlers in the same file.

### 1.2 Double-Entry Payment REST Endpoint (Backend)

**Modify**: `internal/modules/financial/presentation/handlers/account_handler.go`

Add handler for the existing `PostRentPaymentDoubleEntry` service method:

| Endpoint | Handler Method | Delegates To |
|---|---|---|
| `POST /accounts/renters/:id/ledger/double-entry-payment` | `PostDoubleEntryPayment` | `ledgerService.PostRentPaymentDoubleEntry()` |

Request body:

```go
type PostDoubleEntryPaymentRequest struct {
    Amount         float64 `json:"amount" binding:"required,gt=0"`
    Currency       string  `json:"currency" binding:"required"`
    Description    string  `json:"description" binding:"required"`
    PropertyID     string  `json:"property_id" binding:"required"`
    OwnerAccountID string  `json:"owner_account_id" binding:"required"`
    CommissionRate float64 `json:"commission_rate" binding:"required,gte=0,lte=100"`
    EngagementID   string  `json:"engagement_id"`     // optional
    SourceType     string  `json:"source_type"`        // optional
    SourceID       string  `json:"source_id"`          // optional
}
```

### 1.3 Register Routes (Backend)

**Modify**: `internal/modules/financial/presentation/routes/financial_routes.go`

Add routes for the 4 new endpoints under the existing `/accounts` group:

```go
// Owner ledger operations
accounts.POST("/owners/:id/ledger/credits", accountHandler.PostOwnerCredit)
accounts.POST("/owners/:id/ledger/debits", accountHandler.PostOwnerDebit)
accounts.POST("/owners/:id/ledger/payouts", accountHandler.PostOwnerPayout)

// Double-entry payment
accounts.POST("/renters/:id/ledger/double-entry-payment", accountHandler.PostDoubleEntryPayment)
```

### 1.4 Handler Interface Updates (Backend)

**Modify**: `internal/modules/financial/presentation/handlers/account_handler.go`

Add `PostCredit`, `PostDebit`, `PostPayout` to `OwnerAccountServiceInterface` (they already exist on the service, but may not be on the handler's interface).

Add `PostRentPaymentDoubleEntry` to a new or existing `LedgerServiceInterface` on the handler.

### 1.5 Frontend: PostLedgerEntryModal Component

**Create**: `frontend/maagi-ui/src/features/financial/components/PostLedgerEntryModal.vue`

Shared modal component used across all entry points. Props:

```typescript
interface PostLedgerEntryModalProps {
  show: boolean
  accountId: string
  accountType: 'renter' | 'owner' | 'agency'
  entryType: 'charge' | 'payment' | 'credit' | 'debit' | 'refund' | 'payout'
  accountName?: string           // Display name (e.g., "Jean Dupont")
  prefill?: {
    amount?: number
    currency?: string
    category?: string
    description?: string
    propertyId?: string
    sourceType?: string
    sourceId?: string
    notes?: string
  }
  enableDoubleEntry?: boolean    // Show "auto-credit owner" toggle
  commissionRate?: number
  ownerAccountId?: string
}
```

Form fields: Amount (required), Currency (default XOF), Category (dropdown per entry type), Description (required), Date (default today), Source link (optional), Notes (optional).

When `enableDoubleEntry` is true and toggled on, show owner info + commission preview.

### 1.6 Frontend: Inline Action Buttons

**Modify**: `frontend/maagi-ui/src/features/financial/views/AccountsListView.vue`

Add action buttons to the account detail/ledger tab views:
- Renter accounts: "Post Charge", "Record Payment", "Post Refund"
- Owner accounts: "Post Credit", "Post Debit", "Record Payout"

Each button opens `PostLedgerEntryModal` with appropriate `accountType` and `entryType` props.

### 1.7 Frontend: API Service Updates

**Modify**: `frontend/maagi-ui/src/services/accountApi.ts`

Add methods:

```typescript
postOwnerCredit(ownerId: string, data: PostLedgerEntryData): Promise<LedgerEntry>
postOwnerDebit(ownerId: string, data: PostLedgerEntryData): Promise<LedgerEntry>
postOwnerPayout(ownerId: string, data: PostLedgerEntryData): Promise<LedgerEntry>
postDoubleEntryPayment(renterId: string, data: DoubleEntryPaymentData): Promise<DoubleEntryResult>
```

### 1.8 Frontend: TypeScript Types

**Modify**: `frontend/maagi-ui/src/types/account.ts`

Add:

```typescript
interface PostLedgerEntryData {
  amount: number
  currency: string
  category: string
  description: string
  occurred_at?: string
  source_type?: string
  source_id?: string
  notes?: string
  property_id?: string
}

interface DoubleEntryPaymentData {
  amount: number
  currency: string
  description: string
  property_id: string
  owner_account_id: string
  commission_rate: number
  engagement_id?: string
  source_type?: string
  source_id?: string
}
```

### 1.9 Frontend: Translations

**Modify**: `frontend/maagi-ui/src/locales/enhanced/en/financial.json`
**Modify**: `frontend/maagi-ui/src/locales/enhanced/fr/financial.json`

Add keys for: postCharge, recordPayment, postRefund, postCredit, postDebit, recordPayout, doubleEntryPayment, amount, category, description, occurredAt, sourceLink, notes, postEntry, cancel, entryPostedSuccess, autoCredit owner, commissionRate, ownerReceives, agencyCommission.

---

## Phase 2: Agency Account Tab + Triple-Entry Commission

**Goal**: Add explicit agency financial tracking. Make commission visible in the ledger. Add agency tab to the Account Ledger view.

### 2.1 Database Migration

**Create**: `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_create_agency_accounts.sql`

```sql
-- Create agency_accounts table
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

-- RLS policy
ALTER TABLE financial.agency_accounts ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.agency_accounts
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_agency_accounts_tenant_id ON financial.agency_accounts(tenant_id);
```

**Create**: `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_agency_accounts_permissions.sql`

```sql
-- Permissions for maagi_app role (separate migration for safety)
GRANT SELECT, INSERT, UPDATE, DELETE ON financial.agency_accounts TO maagi_app;
```

### 2.2 Domain Layer

**Create**: `internal/modules/financial/domain/agency_account.go`

```go
type AgencyAccount struct {
    sharedDomain.AggregateRoot
    TenantID        sharedDomain.ID
    Name            string
    Status          string // active, closed
    Balance         domain.Money
    Currency        string
    FiscalYearStart *time.Time
    OpenedAt        time.Time
    ClosedAt        *time.Time
}

func (a AgencyAccount) TableName() string { return "financial.agency_accounts" }
```

**Modify**: `internal/modules/financial/domain/account_repositories.go`

Add `AgencyAccountRepository` interface:

```go
type AgencyAccountRepository interface {
    Create(ctx context.Context, account *AgencyAccount) error
    FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*AgencyAccount, error)
    FindByTenantID(ctx context.Context, tenantID sharedDomain.ID) (*AgencyAccount, error)
    Update(ctx context.Context, account *AgencyAccount) error
    GetOrCreate(ctx context.Context, tenantID sharedDomain.ID) (*AgencyAccount, error)
}
```

### 2.3 Infrastructure Layer

**Create**: `internal/modules/financial/infrastructure/repositories/agency_account_repository.go`

GORM implementation. `GetOrCreate` finds existing or creates a new default agency account for the tenant.

### 2.4 Application Layer

**Create**: `internal/modules/financial/application/services/agency_account_service.go`

```go
type AgencyAccountService struct {
    agencyAccountRepo domain.AgencyAccountRepository
    ledgerRepo        domain.LedgerEntryRepository
}

// Methods:
func (s *AgencyAccountService) GetOrCreateAccount(ctx, tenantID) (*domain.AgencyAccount, error)
func (s *AgencyAccountService) PostIncome(ctx, tenantID, req) (*domain.LedgerEntry, error)
func (s *AgencyAccountService) PostExpense(ctx, tenantID, req) (*domain.LedgerEntry, error)
func (s *AgencyAccountService) GetLedgerEntries(ctx, tenantID, filters) ([]domain.LedgerEntry, int64, error)
func (s *AgencyAccountService) GetStats(ctx, tenantID) (*AgencyStats, error)
```

### 2.5 Triple-Entry: Update PostRentPaymentDoubleEntry

**Modify**: `internal/modules/financial/application/services/ledger_service.go`

Update `PostRentPaymentDoubleEntry` to post a third entry to the agency account:

```go
// After posting renter payment and owner credit...
// Post agency commission entry
agencyAccount, err := s.agencyAccountRepo.GetOrCreate(ctx, req.TenantID)
if err == nil && commission.Amount > 0 {
    agencyEntry := domain.NewLedgerEntry(
        agencyAccount.ID,
        domain.AccountTypeAgency,
        domain.EntryTypeCredit,
        commission,
        "commission_income",
        fmt.Sprintf("Commission on rent payment - %s", req.Description),
        transactionID,
    )
    agencyEntry.WithProperty(req.PropertyID)
    if req.EngagementID != nil {
        agencyEntry.WithEngagement(*req.EngagementID)
    }
    s.ledgerRepo.Create(ctx, agencyEntry)
}
```

### 2.6 Agency REST Endpoints (Backend)

**Modify**: `internal/modules/financial/presentation/handlers/account_handler.go`

Add handler methods:

| Endpoint | Handler Method |
|---|---|
| `GET /accounts/agency` | `GetAgencyAccount` |
| `GET /accounts/agency/ledger` | `GetAgencyLedgerEntries` |
| `GET /accounts/agency/stats` | `GetAgencyStats` |
| `POST /accounts/agency/ledger/income` | `PostAgencyIncome` |
| `POST /accounts/agency/ledger/expense` | `PostAgencyExpense` |

### 2.7 Register Routes (Backend)

**Modify**: `internal/modules/financial/presentation/routes/financial_routes.go`

```go
// Agency account
accounts.GET("/agency", accountHandler.GetAgencyAccount)
accounts.GET("/agency/ledger", accountHandler.GetAgencyLedgerEntries)
accounts.GET("/agency/stats", accountHandler.GetAgencyStats)
accounts.POST("/agency/ledger/income", accountHandler.PostAgencyIncome)
accounts.POST("/agency/ledger/expense", accountHandler.PostAgencyExpense)
```

### 2.8 Module Bootstrap Wiring

**Modify**: `cmd/api/bootstrap/modules/financial.go` (or wherever FinancialModule is bootstrapped)

Wire `AgencyAccountRepository` and `AgencyAccountService`. Pass agency account repo to `LedgerService` for triple-entry support.

### 2.9 Frontend: Agency Tab Component

**Create**: `frontend/maagi-ui/src/features/financial/components/AgencyAccountTab.vue`

- KPI cards: Net Balance, MTD Income, MTD Expenses
- Action buttons: "+ Record Income", "+ Record Expense"
- Ledger entry table with pagination
- Date range filter
- Category filter

### 2.10 Frontend: Integrate Agency Tab

**Modify**: `frontend/maagi-ui/src/features/financial/views/AccountsListView.vue`

Add third tab "Agency" alongside "Renter Accounts" and "Owner Accounts".

### 2.11 Frontend: API + Types + Store

**Modify**: `frontend/maagi-ui/src/services/accountApi.ts` — Add agency API methods
**Modify**: `frontend/maagi-ui/src/types/account.ts` — Add `AgencyAccount`, `AgencyStats` types
**Modify**: `frontend/maagi-ui/src/stores/financial.ts` — Add agency state

### 2.12 Frontend: Translations

**Modify**: `frontend/maagi-ui/src/locales/enhanced/en/financial.json`
**Modify**: `frontend/maagi-ui/src/locales/enhanced/fr/financial.json`

Add keys for: agencyTab, netBalance, monthlyIncome, monthlyExpenses, recordIncome, recordExpense, commissionIncome, engagementFee, officeRent, staffSalary, etc.

---

## Phase 3: Contextual Entry Points + Invoice/Payment Integration

**Goal**: Place ledger entry buttons at natural workflow touchpoints. Automate ledger posting on invoice send and payment completion.

### 3.1 Contextual Entry Points (Frontend)

**Modify**: Multiple view files to add entry point buttons that open `PostLedgerEntryModal`:

| Location | File | Button | Pre-filled |
|---|---|---|---|
| Lease Detail | `LeaseDetailView.vue` | "Record Rent Payment" | renter account, amount=monthly rent, category=rent, enableDoubleEntry=true |
| Lease Detail | `LeaseDetailView.vue` | "Post Charge" | renter account, property |
| Property Units | `PropertyDetailView.vue` | "Charge Tenant" (per unit) | renter from active lease |
| Owner Dashboard | Owner account section | "Record Payout" | owner account, amount=balance |
| Owner Dashboard | Owner account section | "Post Debit" | owner account |
| Invoice Detail | `InvoiceDetailView.vue` | "Record Payment" | renter account, amount=invoice total, source=invoice |

Each entry point imports `PostLedgerEntryModal` and passes contextual `prefill` props.

### 3.2 Event-Driven: Invoice -> Charge (Backend)

**Modify**: `internal/modules/financial/application/services/invoice_service.go`

When `UpdateInvoiceStatus` changes status to `sent`:
- Look up the renter account from the invoice's lease/renter context
- Call `renterAccountService.PostCharge()` with `source_type: "invoice"`, `source_id: invoice.ID`
- This ensures every sent invoice creates a corresponding charge in the renter's ledger

### 3.3 Event-Driven: Payment -> Double-Entry (Backend)

**Modify**: `internal/modules/financial/application/services/payment_service.go`

When a payment status changes to `completed`:
- Look up the renter account and associated owner account
- Call `ledgerService.PostRentPaymentDoubleEntry()` (now triple-entry with agency commission)
- Set `source_type: "payment"`, `source_id: payment.ID`
- Update linked invoice status to `paid` if applicable

### 3.4 Event-Driven: Transfer Order -> Payout (Backend)

**Modify**: Transfer order service (if exists) or `owner_account_service.go`

When a transfer order is executed:
- Call `ownerAccountService.PostPayout()` with `source_type: "transfer_order"`, `source_id: transferOrder.ID`

### 3.5 Statement Generation from Ledger

The `GenerateStatementModal` already queries ledger entries by date range. Verify that statements correctly pull from ledger entries and include all new entry types. No code changes expected, but verify integration.

---

## Phase 4: Batch Ledger Wizard

**Goal**: Enable bulk operations for month-end processing (rent charges, late fees, owner payouts).

### 4.1 Batch Endpoints (Backend)

**Modify**: `internal/modules/financial/presentation/handlers/account_handler.go`

| Endpoint | Handler |
|---|---|
| `POST /accounts/renters/ledger/batch` | `PostRenterBatchEntries` |
| `POST /accounts/owners/ledger/batch` | `PostOwnerBatchEntries` |

Request body:

```go
type BatchLedgerEntryRequest struct {
    Operation string `json:"operation" binding:"required"` // charge, payment, credit, debit, payout
    Entries []struct {
        AccountID   string  `json:"account_id" binding:"required"`
        Amount      float64 `json:"amount" binding:"required,gt=0"`
        Description string  `json:"description"`
    } `json:"entries" binding:"required,min=1,max=500"`
    Category    string `json:"category" binding:"required"`
    Currency    string `json:"currency" binding:"required"`
    Description string `json:"description" binding:"required"` // default description
    OccurredAt  string `json:"occurred_at"`
    AutoInvoice bool   `json:"auto_invoice"`        // Phase 3 integration
    AutoCredit  bool   `json:"auto_credit_owner"`   // For rent charges
}
```

Response includes success/failure counts and individual results.

### 4.2 Batch Service (Backend)

**Create**: `internal/modules/financial/application/services/batch_ledger_service.go`

Orchestrates batch operations:
- Validates all accounts exist and belong to tenant
- Posts entries in a transaction
- Optionally creates invoices (if `auto_invoice`)
- Optionally posts owner credits (if `auto_credit_owner`)
- Returns detailed results

### 4.3 Frontend: BatchLedgerWizard Component

**Create**: `frontend/maagi-ui/src/features/financial/components/BatchLedgerWizard.vue`

Multi-step wizard:
1. **Select Operation**: Charge renters / Record payments / Credit owners / Record payouts / Apply late fees
2. **Select Accounts**: Filterable list with checkboxes. Filter by property, status. "Select All" option.
3. **Entry Details**: Amount mode (same for all / per-account from lease), category, description, date, toggles for auto-invoice and auto-credit
4. **Review & Confirm**: Summary table showing each entry, total amount, count

### 4.4 Frontend: Batch API + Types

**Modify**: `frontend/maagi-ui/src/services/accountApi.ts`
**Modify**: `frontend/maagi-ui/src/types/account.ts`

Add batch request/response types and API methods.

### 4.5 Frontend: Batch Entry Point

**Modify**: `frontend/maagi-ui/src/features/financial/views/AccountsListView.vue`

Add "Batch Operations" button to the accounts list header. Opens `BatchLedgerWizard`.

### 4.6 Frontend: Translations

Add batch-specific translations in both `en` and `fr` locale files.

---

## Critical Files Reference

### New Files

| File | Phase | Purpose |
|------|-------|---------|
| `migrations/YYYYMMDDHHMMSS_create_agency_accounts.sql` | 2 | Agency accounts table |
| `migrations/YYYYMMDDHHMMSS_agency_accounts_permissions.sql` | 2 | maagi_app role grants |
| `financial/domain/agency_account.go` | 2 | Agency account entity |
| `financial/infrastructure/repositories/agency_account_repository.go` | 2 | GORM implementation |
| `financial/application/services/agency_account_service.go` | 2 | Agency account service |
| `financial/application/services/batch_ledger_service.go` | 4 | Batch operations |
| `features/financial/components/PostLedgerEntryModal.vue` | 1 | Shared entry form |
| `features/financial/components/AgencyAccountTab.vue` | 2 | Agency tab |
| `features/financial/components/BatchLedgerWizard.vue` | 4 | Batch wizard |

### Modified Files

| File | Phase | Change |
|------|-------|--------|
| `presentation/handlers/account_handler.go` | 1,2,4 | Add owner/agency/batch endpoints |
| `presentation/routes/financial_routes.go` | 1,2,4 | Register new routes |
| `application/services/ledger_service.go` | 2 | Triple-entry commission |
| `domain/account_repositories.go` | 2 | Add AgencyAccountRepository |
| `services/accountApi.ts` | 1,2,4 | Add API methods |
| `types/account.ts` | 1,2,4 | Add types |
| `views/AccountsListView.vue` | 1,2,4 | Inline actions, agency tab, batch button |
| `locales/enhanced/en/financial.json` | 1,2,3,4 | English translations |
| `locales/enhanced/fr/financial.json` | 1,2,3,4 | French translations |
| `application/services/invoice_service.go` | 3 | Invoice->charge automation |
| `application/services/payment_service.go` | 3 | Payment->double-entry automation |

### Key Patterns Reused

| Pattern | Reference File |
|---------|---------------|
| Account entity | `financial/domain/renter_account.go` |
| Account repository | `financial/infrastructure/repositories/renter_account_repository.go` |
| Account handler endpoints | `financial/presentation/handlers/account_handler.go` |
| Ledger entry creation | `financial/application/services/ledger_service.go` |
| Double-entry transaction | `PostRentPaymentDoubleEntry` in `ledger_service.go` |
| Account type enum | `financial/domain/ledger_entry.go` (AccountTypeAgency) |
| Builder pattern | `WithProperty()`, `WithEngagement()` on `ledger_entry.go` |
| Slide-over modal | Existing modal components in `features/financial/components/` |

---

## Verification

### Per-Phase

```bash
# Backend build
go build ./internal/modules/financial/... && go build ./cmd/api/...

# Backend tests
go test ./internal/modules/financial/... -v

# Frontend type-check
cd frontend/maagi-ui && npm run type-check

# Frontend build
cd frontend/maagi-ui && npm run build
```

### Integration Testing

```bash
# Phase 1: Test owner endpoints
curl -X POST localhost:8080/api/v1/accounts/owners/{id}/ledger/credits \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"amount": 90000, "currency": "XOF", "category": "rent_income", "description": "March rent"}'

# Phase 2: Verify triple-entry
curl -X POST localhost:8080/api/v1/accounts/renters/{id}/ledger/double-entry-payment \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"amount": 100000, "currency": "XOF", "description": "March rent", "property_id": "...", "owner_account_id": "...", "commission_rate": 10}'
# Check that renter, owner, AND agency accounts all have new entries

# Phase 2: Agency stats
curl localhost:8080/api/v1/accounts/agency/stats -H "Authorization: Bearer $TOKEN"

# Phase 4: Batch operation
curl -X POST localhost:8080/api/v1/accounts/renters/ledger/batch \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"operation": "charge", "category": "rent", "currency": "XOF", "description": "March 2026 rent", "entries": [...]}'
```
