# Ledger Entry UI & Agency Account - Progress Tracker

**Project**: Ledger Entry UI + Agency Account (Financial Module Extension)
**Start Date**: February 14, 2026
**Status**: Phase 4 Complete (All Phases Done)
**Branch**: `fix/agency-bugs`

---

## Legend

- `[ ]` Not Started
- `[~]` In Progress
- `[x]` Complete
- `[!]` Blocked
- `[s]` Skipped

---

## Phase 1: Inline Actions + Owner REST Endpoints

**Status**: `[x]` Complete

### 1.1 Owner Account REST Endpoints (Backend)

**Status**: `[x]` Complete

- [x] Add `PostCredit`, `PostDebit`, `PostPayout` to `OwnerAccountServiceInterface` in handler
- [x] Implement `PostOwnerCredit` handler method
- [x] Implement `PostOwnerDebit` handler method
- [x] Implement `PostOwnerPayout` handler method
- [x] Add request validation (amount > 0, required fields)

**File**: `internal/modules/financial/presentation/handlers/account_handler.go`

---

### 1.2 Double-Entry Payment REST Endpoint (Backend)

**Status**: `[x]` Complete

- [x] Add `LedgerServiceInterface` to handler (or extend existing interface)
- [x] Implement `PostDoubleEntryPayment` handler method
- [x] Parse `PostDoubleEntryPaymentRequest` with commission rate, owner account ID
- [x] Delegate to `ledgerService.PostRentPaymentDoubleEntry()`

**File**: `internal/modules/financial/presentation/handlers/account_handler.go`

---

### 1.3 Register Routes (Backend)

**Status**: `[x]` Complete

- [x] Add `POST /accounts/owners/:id/ledger/credits` route
- [x] Add `POST /accounts/owners/:id/ledger/debits` route
- [x] Add `POST /accounts/owners/:id/ledger/payouts` route
- [x] Add `POST /accounts/renters/:id/ledger/double-entry-payment` route

**File**: `internal/modules/financial/presentation/routes/financial_routes.go`

---

### 1.4 Backend Build Verification

**Status**: `[x]` Complete

- [x] `go build ./internal/modules/financial/...` - Clean
- [x] `go build ./cmd/api/...` - Clean
- [ ] Test endpoints manually or via curl

---

### 1.5 Frontend: PostLedgerEntryModal Component

**Status**: `[x]` Complete

- [x] Create `PostLedgerEntryModal.vue` with modal panel
- [x] Form fields: Amount, Currency, Category (dropdown), Description, Date, Notes
- [x] Category options vary by entry type (charge vs credit vs debit etc.)
- [x] Double-entry fields when `enableDoubleEntry` prop is true
- [x] Commission preview (owner receives, agency commission) when double-entry enabled
- [x] Form validation (amount > 0, required fields)
- [x] API call on submit (different endpoint per account type + entry type)
- [x] Close modal and emit refresh event on success

**File**: `frontend/maagi-ui/src/features/financial/components/PostLedgerEntryModal.vue`

---

### 1.6 Frontend: Inline Action Buttons

**Status**: `[x]` Complete

- [x] Add action buttons to renter account detail: "Post Charge", "Record Payment", "Double-Entry Payment"
- [x] Add action buttons to owner account detail: "Post Credit", "Post Debit", "Record Payout"
- [x] Wire buttons to open `PostLedgerEntryModal` with correct props
- [x] Refresh ledger entries after successful post

**File**: `frontend/maagi-ui/src/features/financial/views/AccountDetailView.vue`

---

### 1.7 Frontend: API Service Updates

**Status**: `[x]` Complete

- [x] Add `postOwnerCredit()` method
- [x] Add `postOwnerDebit()` method
- [x] Add `postOwnerPayout()` method
- [x] Add `postDoubleEntryPayment()` method

**File**: `frontend/maagi-ui/src/services/accountApi.ts`

---

### 1.8 Frontend: TypeScript Types

**Status**: `[x]` Complete

- [x] Add `PostPayoutRequest` interface
- [x] Add `PostDoubleEntryPaymentRequest` interface
- [x] Add `DoubleEntryResult` interface

**File**: `frontend/maagi-ui/src/types/account.ts`

---

### 1.9 Frontend: Translations

**Status**: `[x]` Complete

- [x] Add English translations for ledger entry modal
- [x] Add French translations for ledger entry modal

**Files**: `frontend/maagi-ui/src/locales/enhanced/en/accounts.json`, `fr/accounts.json`

---

### 1.10 Frontend Build Verification

**Status**: `[x]` Complete

- [x] `npm run type-check` - No new errors (pre-existing errors in other files only)
- [x] `npx vite build` - Clean
- [ ] Manual UI verification: open account detail, click action buttons, post entry

---

## Phase 2: Agency Account Tab + Triple-Entry Commission

**Status**: `[x]` Complete

### 2.1 Database Migration

**Status**: `[x]` Complete

- [x] Create `financial.agency_accounts` table migration
- [x] Add columns: id, tenant_id, name, status, balance (JSONB), currency, fiscal_year_start, timestamps, version
- [x] Add UNIQUE constraint on tenant_id (one agency account per tenant)
- [x] Add RLS policy with `NULLIF` pattern
- [x] Create separate permissions migration for `maagi_app` role
- [x] Fix FK reference: `tenant.organizations(id)` (not `tenant.tenants`)

**Files**: `20260223000001_create_agency_accounts.sql`, `20260223000002_agency_accounts_permissions.sql`

---

### 2.2 Domain Layer

**Status**: `[x]` Complete

- [x] Create `AgencyAccount` entity with `AggregateRoot` embedding
- [x] Add `TableName()` returning `"financial.agency_accounts"`
- [x] Add `AgencyAccountRepository` interface to `account_repositories.go`
- [x] Add `AgencyAccountOpenedEvent` and `AgencyAccountStatusChangedEvent`

**Files**: `agency_account.go`, `account_repositories.go`, `account_events.go`

---

### 2.3 Infrastructure Layer

**Status**: `[x]` Complete

- [x] Create `AgencyAccountRepository` GORM implementation
- [x] All queries scoped by `tenant_id`
- [x] `GetOrCreate` with race-condition handling

**Files**: `agency_account_repository.go`, `repository_factory.go`

---

### 2.4 Application Layer

**Status**: `[x]` Complete

- [x] Create `AgencyAccountService` with all methods
- [x] `GetOrCreateAccount`, `PostIncome`, `PostExpense`, `GetLedgerEntries`, `GetStats`

**File**: `agency_account_service.go`

---

### 2.5 Triple-Entry: Update PostRentPaymentDoubleEntry

**Status**: `[x]` Complete

- [x] Add `agencyAccountRepo` dependency to `LedgerService`
- [x] Third entry: agency commission with same `transactionID`
- [x] Backward-compatible (skips if repo is nil or commission is 0)

**File**: `ledger_service.go`

---

### 2.6 Agency REST Endpoints (Backend)

**Status**: `[x]` Complete

- [x] 5 handler methods: GetAgencyAccount, GetAgencyLedgerEntries, GetAgencyStats, PostAgencyIncome, PostAgencyExpense

**File**: `account_handler.go`

---

### 2.7 Register Routes (Backend)

**Status**: `[x]` Complete

**File**: `financial_routes.go`

---

### 2.8 Module Bootstrap Wiring

**Status**: `[x]` Complete

**File**: `financial.go`

---

### 2.9 Backend Build Verification

**Status**: `[x]` Complete

- [x] `go build ./internal/modules/financial/...` - Clean
- [x] `go build ./cmd/api/...` - Clean

---

### 2.10-2.14 Frontend (Agency Tab, API, Store, Translations, Build)

**Status**: `[x]` Complete

- [x] Agency tab in `AccountsListView.vue` with KPI cards, ledger table, income/expense modal
- [x] API methods in `accountApi.ts`
- [x] Types in `account.ts`
- [x] Store actions in `accountStore.ts`
- [x] `PostLedgerEntryModal.vue` extended for `accountType='agency'`
- [x] EN/FR translations
- [x] `npm run type-check` - Clean
- [x] `npx vite build` - Clean

---

## Phase 3: Contextual Entry Points + Invoice/Payment Integration

**Status**: `[x]` Complete

### 3.1 Idempotency: ExistsBySource (Backend)

**Status**: `[x]` Complete

- [x] Add `ExistsBySource(ctx, sourceType, sourceID, tenantID)` to `LedgerRepository` interface
- [x] Implement with `COUNT(*)` query in infrastructure repository

**Files**: `domain/account_repositories.go`, `infrastructure/repositories/ledger_repository.go`

---

### 3.2 Invoice -> Charge Automation (Backend)

**Status**: `[x]` Complete

- [x] Add `SetLedgerIntegration()` setter to `InvoiceService`
- [x] Add `autoPostChargeForInvoice()` private method with idempotency check
- [x] Map invoice type to ledger category (rental→rent, maintenance→maintenance, etc.)
- [x] Non-blocking goroutine call after `SendInvoice()` transaction commits
- [x] Wire in bootstrap module

**Files**: `invoice_service.go`, `financial.go`

---

### 3.3 Payment -> Triple-Entry Automation (Backend)

**Status**: `[x]` Complete

- [x] Add `SetLedgerIntegration()` setter to `PaymentService`
- [x] Add `InvoicePaidMarker` interface to break circular dependency
- [x] Add `autoPostPaymentLedgerEntries()` with idempotency, owner lookup, triple-entry
- [x] Auto-mark linked invoice as paid
- [x] Non-blocking goroutine call in `ProcessWebhook()` on status=completed
- [x] Wire in bootstrap module

**Files**: `payment_service.go`, `financial.go`

---

### 3.4 Transfer Order -> Payout Automation (Backend)

**Status**: `[s]` Skipped

- No transfer order entity exists. Payouts remain manual via `/accounts/owners/:id/ledger/payouts`.

---

### 3.5 Contextual Entry Points (Frontend)

**Status**: `[x]` Complete

- [x] Lease Detail: "View Account" button navigates to renter account list (active leases only)
- [x] Property Leases Tab: per-row BanknotesIcon button to renter account (active leases)
- [x] Owner Payment Dashboard: "View Owner Accounts" link in Quick Actions grid
- [x] EN/FR translations added for `viewAccount` and `viewOwnerAccounts`

**Files**: `LeaseDetailView.vue`, `PropertyLeasesTab.vue`, `OwnerPaymentDashboard.vue`, leases.json (en/fr), financial.json (en/fr)

---

### 3.6 Statement Verification

**Status**: `[x]` Complete

- [x] Confirmed `GetEntriesByDateRange` is scoped by `accountID` — agency entries naturally excluded
- [x] No code changes needed

---

### 3.7 Build Verification

**Status**: `[x]` Complete

- [x] `go build ./internal/modules/financial/...` - Clean
- [x] `go build ./cmd/api/...` - Clean
- [x] `npm run type-check` - Clean
- [x] `npx vite build` - Clean

---

## Phase 4: Batch Ledger Wizard

**Status**: `[x]` Complete

### 4.1 Batch Service Methods (Backend)

**Status**: `[x]` Complete

- [x] Add `BatchLedgerEntryItem`, `BatchLedgerRequest`, `BatchEntryResult`, `BatchLedgerResponse` types
- [x] Implement `PostBatchRenterEntries` on `LedgerService` (charge/payment, partial success)
- [x] Implement `PostBatchOwnerEntries` on `LedgerService` (credit/debit/payout, partial success)
- [x] Design: one-by-one processing (not single transaction) for partial success semantics

**File**: `internal/modules/financial/application/services/ledger_service.go`

---

### 4.2 Batch Handlers (Backend)

**Status**: `[x]` Complete

- [x] Add `PostBatchRenterEntries` and `PostBatchOwnerEntries` to `LedgerServiceInterface`
- [x] Add `BatchLedgerRequestDTO` and `BatchLedgerEntryItemDTO` DTOs
- [x] Implement `PostBatchRenterLedgerEntries` handler
- [x] Implement `PostBatchOwnerLedgerEntries` handler
- [x] Implement `convertBatchDTO` helper for DTO→service conversion
- [x] Validate account IDs, amounts, and dates per entry

**File**: `internal/modules/financial/presentation/handlers/account_handler.go`

---

### 4.3 Register Routes (Backend)

**Status**: `[x]` Complete

- [x] Add `POST /accounts/renters/ledger/batch` route (before `/:id` catch-all)
- [x] Add `POST /accounts/owners/ledger/batch` route (before `/:id` catch-all)

**File**: `internal/modules/financial/presentation/routes/financial_routes.go`

---

### 4.4 Backend Build Verification

**Status**: `[x]` Complete

- [x] `go build ./cmd/api/...` — Clean

---

### 4.5 Frontend: TypeScript Types + API Methods

**Status**: `[x]` Complete

- [x] Add `BatchLedgerEntryItem`, `BatchLedgerRequest`, `BatchEntryResult`, `BatchLedgerResponse` types
- [x] Add `postBatchRenterEntries()` API method with snake_case mapping
- [x] Add `postBatchOwnerEntries()` API method with snake_case mapping

**Files**: `types/account.ts`, `services/accountApi.ts`

---

### 4.6 Frontend: BatchLedgerWizard Component

**Status**: `[x]` Complete

- [x] Create `BatchLedgerWizard.vue` 4-step modal wizard
- [x] Step 1: Select operation (charge, payment, credit, debit, payout) with radio cards
- [x] Step 2: Select accounts (filterable list, checkboxes, Select All, status + balance display)
- [x] Step 3: Entry details ("Same for all" / "Custom per account" amounts, category, description, date, notes, running total)
- [x] Step 4: Review & confirm (summary table, submit with loading, per-entry result display)
- [x] Auto-derive account type from operation, clear selections on operation change
- [x] Step validation gating (canAdvance computed)

**File**: `frontend/maagi-ui/src/features/financial/components/BatchLedgerWizard.vue`

---

### 4.7 Frontend: Batch Entry Point

**Status**: `[x]` Complete

- [x] Add "Batch Operations" button to accounts list header (visible on renter/owner tabs)
- [x] Wire to open `BatchLedgerWizard` with renter/owner accounts as props
- [x] Refresh account list and stats after batch completes

**File**: `frontend/maagi-ui/src/features/financial/views/AccountsListView.vue`

---

### 4.8 Frontend: Translations

**Status**: `[x]` Complete

- [x] Add `batchLedger` section to English translations (wizard steps, operations, labels, results)
- [x] Add `batchLedger` section to French translations

**Files**: `locales/enhanced/en/accounts.json`, `locales/enhanced/fr/accounts.json`

---

### 4.9 Frontend Build Verification

**Status**: `[x]` Complete

- [x] `npx vue-tsc --noEmit` — Clean
- [x] `npx vite build` — Clean
- [ ] Manual UI verification: open wizard, complete all 4 steps, verify entries posted

---

## Bug Fix: occurred_at Time Parsing

**Status**: `[x]` Complete

- [x] Root cause: HTML `<input type="date">` sends `"YYYY-MM-DD"` but handlers expected RFC3339
- [x] Added `parseOccurredAt()` helper accepting both RFC3339 and `YYYY-MM-DD` formats
- [x] Fixed 6 handler call sites: PostCharge, PostPayment, PostOwnerCredit, PostOwnerDebit, PostDoubleEntryPayment, convertBatchDTO
- [x] Agency income/expense handlers were not affected (already used date-only format)

**File**: `internal/modules/financial/presentation/handlers/account_handler.go`
