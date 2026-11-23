# Account-per-Role Ledger — Implementation Plan

**Date**: February 11, 2026
**Status**: Planning
**Proposal**: `docs/proposals/agency/leases/terminated-lease-outstanding-balance.md` (Alternative 2)
**Estimated Duration**: 20-27 days

---

## Table of Contents

1. [Overview](#overview)
2. [Architecture Summary](#architecture-summary)
3. [Phase 1: Renter Account Foundation](#phase-1-renter-account-foundation)
4. [Phase 2: Settlement Calculation](#phase-2-settlement-calculation)
5. [Phase 3: Settlement Execution](#phase-3-settlement-execution)
6. [Phase 4: Owner Account](#phase-4-owner-account)
7. [Phase 5: Frontend](#phase-5-frontend)
8. [Testing Strategy](#testing-strategy)
9. [Event Configuration](#event-configuration)
10. [Rollout Plan](#rollout-plan)

---

## Overview

This plan implements the **Account-per-Role Ledger** system — separate `RenterAccount` and `OwnerAccount` aggregates sharing a unified `LedgerEntry` entity with double-entry accounting. The system solves:

1. **Terminated leases with outstanding balances** — every renter has a running account; post-termination debt is tracked naturally
2. **Real-time owner balance visibility** — owners see what they're owed without generating a statement
3. **Settlement workflow** — the "solde de tout compte" is a structured calculation in the rental module, executed by the financial module

### Key Objectives

1. Introduce `RenterAccount` and `OwnerAccount` aggregates in the financial module
2. Introduce a shared `LedgerEntry` entity with double-entry support
3. Build a `SettlementCalculation` value object in the rental module
4. Wire cross-module events (lease → renter account, renter payment → owner credit)
5. Expose unified `/api/v1/accounts` API following existing conventions
6. Maintain all existing `OwnerStatement` and `PaymentSchedule` functionality

---

## Architecture Summary

### New Components

```
internal/modules/financial/
├── domain/
│   ├── renter_account.go          # RenterAccount aggregate root
│   ├── owner_account.go           # OwnerAccount aggregate root
│   ├── ledger_entry.go            # Shared LedgerEntry entity
│   ├── account_events.go          # Account-specific domain events
│   └── account_repositories.go    # Repository interfaces
├── application/
│   └── services/
│       ├── renter_account_service.go
│       ├── owner_account_service.go
│       └── ledger_service.go
├── infrastructure/
│   ├── repositories/
│   │   ├── renter_account_repository.go
│   │   ├── owner_account_repository.go
│   │   └── ledger_repository.go
│   └── events/
│       └── account_event_handler.go  # Handles incoming events from rental/owner
├── presentation/
│   ├── handlers/
│   │   └── account_handler.go
│   └── routes/
│       └── account_routes.go

internal/modules/rental/
├── domain/
│   ├── settlement.go              # SettlementCalculation value object
│   └── events.go                  # Add LeaseSettlementCalculatedEvent
├── application/
│   └── services/
│       └── settlement_service.go
└── presentation/
    ├── handlers/
    │   └── settlement_handler.go
    └── routes/
        └── settlement_routes.go
```

### Database Tables

```
financial.renter_accounts    # One per renter per lease
financial.owner_accounts     # One per owner
financial.ledger_entries     # Shared, all account types, double-entry
```

### Technology Stack

- **Backend**: Go 1.21+, Gin, GORM, PostgreSQL 17
- **Events**: NATS JetStream
- **Testing**: testify/suite, testify/mock, TestContainers (integration)
- **API**: RESTful, `presentation.SendSuccessResponse/SendErrorResponse`

---

## Phase 1: Renter Account Foundation

**Scope**: Financial module — domain model, database, repository, event handlers, API
**Estimated**: 8-10 days

### 1.1 Domain Model — RenterAccount Aggregate

**File**: `internal/modules/financial/domain/renter_account.go`

Create the `RenterAccount` aggregate root following the `Payment` entity pattern:
- Embed `sharedDomain.AggregateRoot`
- Fields: `RenterID`, `LeaseID`, `PropertyID`, `UnitID`, `OwnerID`, `Status`, `Balance`, `Currency`, `SecurityDepositHeld`, `SettlementDueDate`, `SettlementInvoiceID`, `OpenedAt`, `ClosedAt`, `Notes`, `Metadata`
- Status enum: `RenterAccountStatus` with values: `current`, `in_arrears`, `settling`, `awaiting_payment`, `awaiting_refund`, `in_collections`, `settled`, `written_off`
- Status transition validation map (like `Payment.isValidStatusTransition`)
- Constructor: `NewRenterAccount(renterID, leaseID, propertyID, ownerID, tenantID, createdBy domain.ID, securityDeposit domain.Money) *RenterAccount`
- Methods:
  - `PostEntry(entry *LedgerEntry) error` — validates and updates running balance
  - `UpdateStatus(newStatus RenterAccountStatus, reason string) error` — validates transition
  - `InitiateSettlement(dueDate time.Time) error`
  - `Close() error` — only if balance is zero
  - `WriteOff(approvedBy domain.ID, reason string) error`
  - `IsOverdueRefund() bool`
- Domain events emitted: `RenterAccountOpenedEvent`, `RenterAccountStatusChangedEvent`
- `TableName()` returns `"financial.renter_accounts"`

### 1.2 Domain Model — LedgerEntry Entity

**File**: `internal/modules/financial/domain/ledger_entry.go`

Create the shared `LedgerEntry` entity:
- Embed `sharedDomain.AggregateRoot` (for ID generation and tenant tracking)
- Fields: `AccountID`, `AccountType`, `EntryType`, `Category`, `Description`, `Amount`, `Balance`, `CounterpartyAccountID`, `CounterpartyAccountType`, `SourceType`, `SourceID`, `TransactionID`, `PropertyID`, `OccurredAt`, `PostedAt`, `PostedBy`, `Notes`
- Enums: `AccountType` (renter, owner, agency), `LedgerEntryType` (charge, payment, credit, debit, refund, write_off)
- Constructor: `NewLedgerEntry(accountID domain.ID, accountType AccountType, entryType LedgerEntryType, ...) *LedgerEntry`
- Immutable after creation — no update methods
- `TableName()` returns `"financial.ledger_entries"`

### 1.3 Domain Events

**File**: `internal/modules/financial/domain/account_events.go`

Follow the `BaseDomainEvent` pattern from `financial/domain/events.go`:

```go
// New event types to register
"account.renter.opened"          // RenterAccountOpenedEvent
"account.renter.status_changed"  // RenterAccountStatusChangedEvent
"account.renter.settled"         // RenterAccountSettledEvent
"account.refund.overdue"         // RefundOverdueEvent
"account.sent_to_collections"    // AccountSentToCollectionsEvent
"account.owner.opened"           // OwnerAccountOpenedEvent (Phase 4)
"account.owner.status_changed"   // OwnerAccountStatusChangedEvent (Phase 4)
"ledger.entries.posted"          // LedgerEntriesPostedEvent
```

Each event uses `sharedDomain.NewBaseDomainEvent()` and populates `event.Payload` map.

### 1.4 Repository Interfaces

**File**: `internal/modules/financial/domain/account_repositories.go`

Define three interfaces following the `PaymentRepository` pattern:
- `RenterAccountRepository` — CRUD + status queries (`FindInArrears`, `FindAwaitingRefund`, `FindOverdueRefunds`)
- `OwnerAccountRepository` — CRUD + status queries (`FindPendingPayout`)
- `LedgerRepository` — `PostEntry`, `PostEntries` (atomic batch), `GetEntries`, `GetEntriesByDateRange`, `GetEntriesByTransactionID`, `GetUnbalancedTransactions`

All methods accept `context.Context` and `tenantID domain.ID` for multi-tenancy.

### 1.5 Database Migration

**File**: `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_account_ledger_tables.sql`

Create three tables:
- `financial.renter_accounts` — typed columns, indexes on `tenant_id`, `renter_id`, `lease_id`, `status`, unique index on `(renter_id, lease_id) WHERE closed_at IS NULL`
- `financial.owner_accounts` — typed columns (Phase 4 but create table now to avoid second migration)
- `financial.ledger_entries` — unified table with `counterparty_account_id`, `transaction_id`, indexes on `account_id`, `transaction_id`, `occurred_at`, `counterparty_account_id`
- `financial.transaction_reconciliation` view

Use `IF NOT EXISTS` and `IF EXISTS` for idempotency. Follow the safe migration pattern from CLAUDE.md.

### 1.6 Repository Implementations

**Files**:
- `internal/modules/financial/infrastructure/repositories/renter_account_repository.go`
- `internal/modules/financial/infrastructure/repositories/ledger_repository.go`

Follow the `PaymentRepository` GORM pattern:
- Wrap `*gorm.DB`
- Use `WithContext(ctx)` on all queries
- Domain errors for not-found, wrapped `fmt.Errorf` for other failures
- Separate count + pagination queries for lists
- `PostEntries` uses `db.Transaction()` for atomic batch inserts

Update `repository_factory.go` to add:
- `CreateRenterAccountRepository() domain.RenterAccountRepository`
- `CreateLedgerRepository() domain.LedgerRepository`

### 1.7 Application Service — RenterAccountService

**File**: `internal/modules/financial/application/services/renter_account_service.go`

Dependencies: `RenterAccountRepository`, `LedgerRepository`, `EventBus`, `Logger`, `*gorm.DB`, `*outbox.OutboxStore`

Methods:
- `OpenAccount(ctx, renterID, leaseID, propertyID, ownerID, tenantID, createdBy domain.ID, securityDeposit domain.Money) (*RenterAccount, error)`
- `PostCharge(ctx, accountID, tenantID domain.ID, amount domain.Money, category, description, sourceType string, sourceID *domain.ID) (*LedgerEntry, error)`
- `PostPayment(ctx, accountID, tenantID domain.ID, amount domain.Money, ...) (*LedgerEntry, error)`
- `GetAccount(ctx, accountID, tenantID domain.ID) (*RenterAccount, error)`
- `ListAccounts(ctx, tenantID domain.ID, filters RenterAccountFilters, limit, offset int) ([]*RenterAccount, int64, error)`
- `GetEntries(ctx, accountID, tenantID domain.ID, from, to *time.Time, limit, offset int) ([]*LedgerEntry, int64, error)`
- `WriteOff(ctx, accountID, tenantID, approvedBy domain.ID, reason string) error`

### 1.8 Application Service — LedgerService

**File**: `internal/modules/financial/application/services/ledger_service.go`

Handles double-entry posting logic:
- `PostDoubleEntry(ctx, debitAccountID domain.ID, debitAccountType AccountType, creditAccountID domain.ID, creditAccountType AccountType, amount domain.Money, ...) (domain.ID, error)` — returns TransactionID
- `GetTransaction(ctx, transactionID, tenantID domain.ID) ([]*LedgerEntry, error)`
- `GetUnbalancedTransactions(ctx, tenantID domain.ID) ([]domain.ID, error)`

### 1.9 Event Handler — AccountEventHandler

**File**: `internal/modules/financial/infrastructure/events/account_event_handler.go`

Follow the `FinancialEventHandler` pattern from the owner module:
- Implements `sharedDomain.EventHandler`
- Uses `inboxStore.ProcessIdempotent()` for deduplication
- `Handle()` method with type-switch routing

Handles:
- `rental.lease.activated` → open `RenterAccount`, record security deposit held
- `rental.payment.due` → post charge entry on renter account
- `rental.payment.overdue` → post late fee entry on renter account
- `rental.payment.received` → post payment entry on renter account

### 1.10 HTTP Handler & Routes

**File**: `internal/modules/financial/presentation/handlers/account_handler.go`

Follow the `PaymentHandler` pattern:
- Swagger annotations on every method
- Extract `tenant_id` and `user_id` from context
- Use `presentation.SendSuccessResponse()` and `presentation.SendErrorResponse()`
- Request DTOs separate from domain models

Endpoints:
- `ListAccounts` — `GET /api/v1/accounts` with query params `?type=renter|owner&status=...&property_id=...`
- `GetAccount` — `GET /api/v1/accounts/:id`
- `GetAccountEntries` — `GET /api/v1/accounts/:id/entries` with `?from=...&to=...&category=...`
- `PostAdjustment` — `POST /api/v1/accounts/:id/entries`
- `WriteOffBalance` — `POST /api/v1/accounts/:id/write-off`
- `GetRentersInArrears` — `GET /api/v1/accounts/renters/in-arrears`
- `GetOverdueRefunds` — `GET /api/v1/accounts/renters/overdue-refunds`
- `GetTransaction` — `GET /api/v1/ledger/transactions/:id`
- `GetUnbalanced` — `GET /api/v1/ledger/unbalanced`

**File**: `internal/modules/financial/presentation/routes/account_routes.go`

Follow the `SetupFinancialRoutes` pattern:
- Auth middleware + tenant context middleware
- Permission-based access control: `RequirePermission("financial", "read|create|update")`
- Route groups: `/api/v1/accounts`, `/api/v1/ledger`

### 1.11 Module Registration

Update `cmd/api/bootstrap/modules/financial.go`:
- Add `renterAccountRepo`, `ledgerRepo` fields
- Create repositories in `Startup()` using factory
- Register in `RepositoryRegistry`
- Create `RenterAccountService` and `LedgerService`
- Create `AccountHandler` in `RegisterRoutes()`
- Call `SetupAccountRoutes()` in `RegisterRoutes()`
- Register `AccountEventHandler` with the event bus for rental events

### 1.12 Event Stream Configuration

Update `configs/events/event_streams.json`:
- Add new subjects to `financial-events` stream: `account.renter.opened`, `account.renter.status_changed`, `account.renter.settled`, `account.refund.overdue`, `account.sent_to_collections`, `ledger.entries.posted`
- Add event type definitions with schemas

### 1.13 Tests — Phase 1

**Domain Unit Tests**:
- `internal/modules/financial/domain/renter_account_test.go` — suite-based
  - `TestNewRenterAccount_Success`, `TestNewRenterAccount_Validation`
  - `TestUpdateStatus_ValidTransitions`, `TestUpdateStatus_InvalidTransitions`
  - `TestInitiateSettlement`, `TestClose_ZeroBalance`, `TestClose_NonZeroBalance`
  - `TestWriteOff`, `TestIsOverdueRefund`
  - Verify domain events emitted on state changes

- `internal/modules/financial/domain/ledger_entry_test.go` — suite-based
  - `TestNewLedgerEntry_Success`, `TestNewLedgerEntry_Validation`
  - Verify immutability

**Service Unit Tests**:
- `internal/modules/financial/application/services/renter_account_service_test.go` — mock-based suite
  - Mock `RenterAccountRepository`, `LedgerRepository`, `EventBus`
  - `TestOpenAccount_Success`, `TestOpenAccount_DuplicateError`
  - `TestPostCharge_Success`, `TestPostPayment_UpdatesBalance`
  - `TestWriteOff_Success`, `TestWriteOff_AlreadyClosed`

- `internal/modules/financial/application/services/ledger_service_test.go`
  - `TestPostDoubleEntry_Success`, `TestPostDoubleEntry_NetsToZero`
  - `TestGetUnbalancedTransactions`

**Repository Integration Tests**:
- `internal/modules/financial/infrastructure/repositories/renter_account_repository_integration_test.go`
  - Uses TestContainers, extends `BaseIntegrationTestSuite`
  - `TestCreate`, `TestGetByID`, `TestFindInArrears`, `TestFindOverdueRefunds`

- `internal/modules/financial/infrastructure/repositories/ledger_repository_integration_test.go`
  - `TestPostEntry`, `TestPostEntries_Atomic`, `TestGetEntriesByTransactionID`

**Handler Tests**:
- `internal/modules/financial/presentation/handlers/account_handler_test.go`
  - Uses `TestSetup` with Gin test mode, mock repositories
  - `TestListAccounts_FilterByType`, `TestGetAccount_Success`, `TestGetAccount_NotFound`
  - `TestGetAccountEntries_Paginated`, `TestPostAdjustment_Success`
  - `TestWriteOff_Success`

**Event Handler Tests**:
- `internal/modules/financial/infrastructure/events/account_event_handler_test.go`
  - Mock services, verify account creation on LeaseActivatedEvent
  - Verify charge posting on PaymentDueEvent
  - Verify idempotent processing (same event processed twice)

---

## Phase 2: Settlement Calculation

**Scope**: Rental module — value object, service, handler, event
**Estimated**: 2-3 days

### 2.1 Domain Model — SettlementCalculation

**File**: `internal/modules/rental/domain/settlement.go`

Value object (not an aggregate — no persistence, no repository):
- `SettlementCalculation` struct with `LeaseID`, `RenterID`, `OwnerID`, `PropertyID`, `UnitID`, `TerminationDate`, `ExitInventoryDate`, `SecurityDepositHeld`, `Deductions []SettlementDeduction`, `DeductionsTotal`, `NetBalance`, `CalculatedBy`, `CalculatedAt`, `Notes`
- `SettlementDeduction` struct with `Type`, `Description`, `Amount`, `Reference`, `DocumentURL`, `AcknowledgedByRenter`
- `DeductionType` enum: `unpaid_rent`, `late_fees`, `repair_cost`, `utility_bill`, `cleaning_fee`, `key_replacement`, `lease_break_fee`, `other`
- `Calculate()` method that computes `DeductionsTotal` and `NetBalance` (SecurityDeposit - Deductions)

### 2.2 Domain Event — LeaseSettlementCalculatedEvent

**File**: `internal/modules/rental/domain/events.go` (extend existing)

Add `LeaseSettlementCalculatedEvent` following existing event pattern:
- Event type: `"rental.lease.settlement_calculated"`
- Payload: full `SettlementCalculation` object

### 2.3 Application Service — SettlementService

**File**: `internal/modules/rental/application/services/settlement_service.go`

Dependencies: `LeaseRepository`, `RentPaymentRepository`, `EventBus`, `Logger`

Methods:
- `CalculateSettlement(ctx, leaseID, tenantID, calculatedBy domain.ID, exitInventoryDate *time.Time) (*SettlementCalculation, error)` — gathers all outstanding items from lease
- `AddDeduction(ctx, calculation *SettlementCalculation, deduction SettlementDeduction) error`
- `FinalizeSettlement(ctx, calculation *SettlementCalculation) error` — publishes `LeaseSettlementCalculatedEvent`

### 2.4 HTTP Handler & Routes

**File**: `internal/modules/rental/presentation/handlers/settlement_handler.go`

Endpoints following existing rental module conventions:
- `POST /api/v1/rental/leases/:id/settlement/calculate` — calculate settlement
- `GET /api/v1/rental/leases/:id/settlement` — get settlement calculation
- `POST /api/v1/rental/leases/:id/settlement/deductions` — add deduction
- `POST /api/v1/rental/leases/:id/settlement/finalize` — finalize and publish event

**File**: `internal/modules/rental/presentation/routes/settlement_routes.go`

Register under existing rental route group with auth and permission middleware.

### 2.5 Event Stream Configuration

Update `configs/events/event_streams.json`:
- Add `rental.lease.settlement_calculated` to `rental-events` stream

### 2.6 Tests — Phase 2

**Domain Tests**:
- `internal/modules/rental/domain/settlement_test.go`
  - `TestCalculate_CreditBalance` (deposit > deductions → agency owes renter)
  - `TestCalculate_DebitBalance` (deductions > deposit → renter owes)
  - `TestCalculate_ZeroBalance`
  - `TestCalculate_NoDeductions`

**Service Tests**:
- `internal/modules/rental/application/services/settlement_service_test.go`
  - Mock `LeaseRepository`, `RentPaymentRepository`
  - `TestCalculateSettlement_GathersOutstandingRent`
  - `TestFinalizeSettlement_PublishesEvent`

**Handler Tests**:
- `internal/modules/rental/presentation/handlers/settlement_handler_test.go`
  - `TestCalculateSettlement_Success`, `TestCalculateSettlement_LeaseNotTerminated`
  - `TestFinalizeSettlement_Success`

---

## Phase 3: Settlement Execution

**Scope**: Financial module — event handler, status transitions, scheduled job
**Estimated**: 3-4 days

### 3.1 Settlement Event Handler

Extend `AccountEventHandler` to handle `rental.lease.settlement_calculated`:
1. Look up the renter account by `LeaseID`
2. Post settlement deduction entries (one per deduction item)
3. Post security deposit credit entry
4. Update account status to `settling` → `awaiting_payment` or `awaiting_refund` based on net balance
5. Set `SettlementDueDate` (exit inventory date + 30 days)
6. Create settlement invoice via existing `InvoiceService`

### 3.2 Status Transition Logic

Add status transition methods to `RenterAccountService`:
- `ProcessSettlement(ctx, accountID, tenantID domain.ID, calculation SettlementCalculation) error`
- `RecordRefund(ctx, accountID, tenantID domain.ID, amount domain.Money, paymentID domain.ID) error`
- `EscalateToCollections(ctx, accountID, tenantID domain.ID, approvedBy domain.ID) error`

### 3.3 Scheduled Job — Overdue Refund Check

Follow the `FinancialScheduler` pattern:
- Add a cron job that runs daily
- Query `RenterAccount WHERE status = 'awaiting_refund' AND settlement_due_date < NOW()`
- Publish `RefundOverdueEvent` for each overdue account

### 3.4 Tests — Phase 3

**Event Handler Tests**:
- `TestHandleSettlementCalculated_CreditBalance_SetsAwaitingRefund`
- `TestHandleSettlementCalculated_DebitBalance_SetsAwaitingPayment`
- `TestHandleSettlementCalculated_PostsDeductionEntries`
- `TestHandleSettlementCalculated_PostsSecurityDepositCredit`

**Service Tests**:
- `TestProcessSettlement_Success`
- `TestRecordRefund_ClosesAccountOnZeroBalance`
- `TestEscalateToCollections_Success`

**Scheduler Tests**:
- `TestOverdueRefundCheck_FindsOverdueAccounts`
- `TestOverdueRefundCheck_PublishesEvents`

---

## Phase 4: Owner Account

**Scope**: Financial module — OwnerAccount aggregate, double-entry wiring, API
**Estimated**: 4-5 days

### 4.1 Domain Model — OwnerAccount Aggregate

**File**: `internal/modules/financial/domain/owner_account.go`

Same pattern as `RenterAccount` but with owner-specific fields:
- `OwnerID`, `Status`, `Balance`, `Currency`, `CommissionType`, `CommissionRate`, `PaymentScheduleID`, `PrimaryBankAccountID`, `TaxManagement`, `LastStatementID`, `LastPayoutDate`
- Status enum: `active`, `pending_payout`, `payout_processing`, `overpaid`, `suspended`, `closed`
- `TableName()` returns `"financial.owner_accounts"`

### 4.2 Repository Implementation

**File**: `internal/modules/financial/infrastructure/repositories/owner_account_repository.go`

Same GORM pattern. Update `repository_factory.go`.

### 4.3 Application Service — OwnerAccountService

**File**: `internal/modules/financial/application/services/owner_account_service.go`

Methods: `OpenAccount`, `PostCredit`, `PostDebit`, `PostPayout`, `GetAccount`, `ListAccounts`, `GetEntries`

### 4.4 Double-Entry Wiring

Extend `AccountEventHandler`:
- On `rental.payment.received` (renter pays rent):
  1. Post payment entry on renter account (-amount)
  2. Post credit entry on owner account (+amount minus commission)
  3. Link via `TransactionID` and `CounterpartyAccountID`
- On `owner.payout.processed`:
  1. Post payment entry on owner account (-amount)

### 4.5 API Extension

Extend `AccountHandler`:
- `ListAccounts` already supports `?type=owner`
- Add `GetOwnersPendingPayout` — `GET /api/v1/accounts/owners/pending-payout`

### 4.6 Event Stream Configuration

Update `configs/events/event_streams.json`:
- Add `account.owner.opened`, `account.owner.status_changed` to `financial-events` stream

### 4.7 Tests — Phase 4

**Domain Tests**: `owner_account_test.go` — same patterns as renter
**Service Tests**: `owner_account_service_test.go`
**Double-Entry Tests**:
- `TestRentPayment_CreatesRenterAndOwnerEntries`
- `TestRentPayment_TransactionNetsToZero`
- `TestOwnerPayout_ReducesOwnerBalance`

**Integration Tests**: `owner_account_repository_integration_test.go`

---

## Phase 5: Frontend

**Scope**: Vue.js frontend — account pages, settlement UI, balance widgets
**Estimated**: 5-7 days

### 5.1 Types and API Service

- `src/types/account.ts` — `Account`, `RenterAccount`, `OwnerAccount`, `LedgerEntry`, `AccountFilters`
- `src/services/accountApi.ts` — API client for `/api/v1/accounts` and `/api/v1/ledger`

### 5.2 Account Store

- `src/stores/accountStore.ts` — Pinia store for account state, actions, computed properties

### 5.3 Account List Page

- `src/features/accounts/views/AccountListView.vue` — unified list with type filter tabs
- `src/features/accounts/components/AccountTable.vue`
- `src/features/accounts/components/AccountStatusBadge.vue`
- `src/features/accounts/components/AccountFilters.vue`

### 5.4 Account Detail Page

- `src/features/accounts/views/AccountDetailView.vue`
- `src/features/accounts/components/LedgerEntryTimeline.vue`
- `src/features/accounts/components/AccountBalanceCard.vue`

### 5.5 Settlement UI

- `src/features/leases/views/LeaseSettlementView.vue`
- `src/features/leases/components/SettlementDeductionForm.vue`
- `src/features/leases/components/SettlementSummary.vue`

### 5.6 Balance Widgets

- `src/features/dashboard/components/widgets/ArrearsWidget.vue`
- `src/features/dashboard/components/widgets/OverdueRefundsWidget.vue`
- Owner portal balance widget on owner detail page

### 5.7 i18n Translations

- `src/locales/enhanced/en/accounts.json`
- `src/locales/enhanced/fr/accounts.json`

### 5.8 Tests — Phase 5

**Unit Tests**: Vitest for store, composables, components
**E2E Tests**: Playwright for user journeys:
- Dashboard → Arrears widget → Account detail → Ledger entries
- Lease detail → Settlement → Calculate → Finalize
- Account list → Filter by type → View account → View entries

---

## Testing Strategy

### Unit Tests

| Layer | Location | Pattern | Coverage Target |
|---|---|---|---|
| Domain entities | `domain/*_test.go` | testify/suite, `SetupTest()` | 90%+ |
| Application services | `services/*_test.go` | testify/suite + mock | 85%+ |
| Event handlers | `events/*_test.go` | testify/mock, idempotent | 85%+ |
| HTTP handlers | `handlers/*_test.go` | gin.TestMode, TestSetup | 80%+ |

### Integration Tests

| Component | Location | Pattern |
|---|---|---|
| Renter account repo | `repositories/renter_account_repository_integration_test.go` | TestContainers + `BaseIntegrationTestSuite` |
| Owner account repo | `repositories/owner_account_repository_integration_test.go` | TestContainers + `BaseIntegrationTestSuite` |
| Ledger repo | `repositories/ledger_repository_integration_test.go` | TestContainers, verify atomic batches |

### API Tests

| Endpoint | Scenarios |
|---|---|
| `GET /api/v1/accounts` | List all, filter by type, filter by status, pagination |
| `GET /api/v1/accounts/:id` | Success, not found, wrong tenant |
| `GET /api/v1/accounts/:id/entries` | Paginated, date range, category filter |
| `POST /api/v1/accounts/:id/entries` | Valid adjustment, invalid amount, unauthorized |
| `POST /api/v1/accounts/:id/write-off` | Success, already closed, insufficient permissions |
| `GET /api/v1/accounts/renters/in-arrears` | Returns only in_arrears accounts |
| `GET /api/v1/accounts/renters/overdue-refunds` | Returns only overdue refund accounts |
| `GET /api/v1/ledger/transactions/:id` | Returns all sides of a double-entry |
| `POST /api/v1/rental/leases/:id/settlement/calculate` | Success, lease not terminated |
| `POST /api/v1/rental/leases/:id/settlement/finalize` | Success, publishes event |

### Test Commands

```bash
# Unit tests
make test

# Integration tests (requires Docker/Podman)
make test-integration

# All backend tests
make test && make test-integration

# Frontend unit tests
cd frontend/maagi-ui && npm run test:unit

# Frontend E2E tests
cd frontend/maagi-ui && npm run test:e2e
```

---

## Event Configuration

### New Event Types

| Event Type | Stream | Publisher | Consumer |
|---|---|---|---|
| `rental.lease.settlement_calculated` | rental-events | Rental module (settlement service) | Financial module (account event handler) |
| `account.renter.opened` | financial-events | Financial module | — (notification, KPI) |
| `account.renter.status_changed` | financial-events | Financial module | — (notification, KPI) |
| `account.renter.settled` | financial-events | Financial module | — (notification) |
| `account.refund.overdue` | financial-events | Financial module (scheduler) | — (notification, alert) |
| `account.sent_to_collections` | financial-events | Financial module | — (notification) |
| `account.owner.opened` | financial-events | Financial module | — (notification) |
| `account.owner.status_changed` | financial-events | Financial module | — (notification) |
| `ledger.entries.posted` | financial-events | Financial module | — (audit, KPI) |

### Existing Events Consumed

| Event Type | Current Publisher | New Consumer Action |
|---|---|---|
| `rental.lease.activated` | Rental module | Open `RenterAccount` |
| `rental.payment.due` | Rental module | Post charge entry |
| `rental.payment.overdue` | Rental module | Post late fee entry |
| `rental.payment.received` | Rental module | Post payment entry on renter + credit on owner |
| `owner.onboarded` | Owner module | Open `OwnerAccount` |
| `owner.payout.processed` | Owner module | Post payout entry on owner account |

### Registration

Event handlers are registered in `cmd/api/bootstrap/modules/financial.go` during `Startup()`:
```go
accountEventHandler := accountEvents.NewAccountEventHandler(
    renterAccountService, ownerAccountService, ledgerService, eventBus, logger, db, inboxStore,
)
eventBus.Subscribe("rental.lease.activated", accountEventHandler)
eventBus.Subscribe("rental.payment.due", accountEventHandler)
eventBus.Subscribe("rental.payment.overdue", accountEventHandler)
eventBus.Subscribe("rental.payment.received", accountEventHandler)
eventBus.Subscribe("rental.lease.settlement_calculated", accountEventHandler)
eventBus.Subscribe("owner.onboarded", accountEventHandler)
eventBus.Subscribe("owner.payout.processed", accountEventHandler)
```

---

## Rollout Plan

### Phase 1: Internal Testing
- Deploy to staging
- Verify account creation on lease activation
- Verify ledger entries on rent payments
- Verify settlement flow end-to-end
- Verify double-entry reconciliation

### Phase 2: Data Migration (if needed)
- Backfill `RenterAccount` for existing active leases
- Backfill `OwnerAccount` for existing owners
- Initial balance = 0 (no historical entries)

### Phase 3: Production
- Feature flag: `ACCOUNT_LEDGER_ENABLED=true`
- Monitor event processing latency
- Monitor ledger reconciliation (unbalanced transactions)
- Monitor scheduled job execution

---

## Dependencies & Prerequisites

- PostgreSQL 17 running with `financial` schema
- NATS JetStream running with `financial-events` and `rental-events` streams
- Existing `LeaseActivatedEvent`, `PaymentDueEvent`, `PaymentReceivedEvent` events publishing correctly
- Existing `OwnerOnboardedEvent` and `OwnerPayoutProcessedEvent` events publishing correctly

---

**Last Updated**: February 11, 2026
