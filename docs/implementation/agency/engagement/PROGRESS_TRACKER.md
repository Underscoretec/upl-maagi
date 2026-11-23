# Engagement Module - Progress Tracker

**Project**: Engagement Module (DDD Aggregate Root)
**Start Date**: February 12, 2026
**Status**: Phase 1 Complete, Phase 2 Pending
**Branch**: `fix/agency-bugs`

---

## Legend

- `[ ]` Not Started
- `[~]` In Progress
- `[x]` Complete
- `[!]` Blocked
- `[s]` Skipped

---

## Phase 1: Core Engagement Module

**Status**: `[x]` Complete
**Completion Date**: February 12, 2026

### 1.1 Database Migration

**Status**: `[x]` Complete

- [x] Create `engagement` schema
- [x] Create `engagements` table with all columns
- [x] Add unique partial index (one active per type per property per tenant)
- [x] Add conditional FKs to property and owner
- [x] Add RLS policy for tenant isolation
- [x] Add down migration

**File**: `internal/infrastructure/database/migrations/20260213000001_create_engagement_tables.sql`

---

### 1.2 Domain Layer

**Status**: `[x]` Complete

- [x] Create `engagement.go` aggregate root
  - [x] Embed `sharedDomain.AggregateRoot`
  - [x] `NewEngagement()` constructor with validation
  - [x] `Activate()`, `Pause()`, `Close()` transitions
  - [x] `IsActive()` helper
  - [x] `TableName()` returns `"engagement.engagements"`
  - [x] Domain event emission on all transitions
- [x] Create `engagement_type.go` enum
  - [x] Constants: rental, sales, tax
  - [x] `IsValid()`, `String()`, `ParseEngagementType()`
- [x] Create `engagement_status.go` enum
  - [x] Constants: draft, active, paused, closed
  - [x] `IsValid()`, `CanTransitionTo()`, `String()`, `ParseEngagementStatus()`
  - [x] Transition rules: draft->active/closed, active->paused/closed, paused->active/closed, closed->(none)
- [x] Create `events.go` domain events
  - [x] `EngagementCreatedEvent`
  - [x] `EngagementActivatedEvent`
  - [x] `EngagementPausedEvent`
  - [x] `EngagementClosedEvent`
  - [x] All implement `DomainEvent` interface (8 methods)
- [x] Create `repositories.go` interface
  - [x] `Create`, `Update`, `FindByID`, `FindByPropertyID`
  - [x] `FindByPropertyAndType`, `FindActiveByPropertyAndType`
  - [x] `FindByOwnerID`, `List`
  - [x] `EngagementListFilters` struct

**Files**: `internal/modules/engagement/domain/`

---

### 1.3 Infrastructure Layer

**Status**: `[x]` Complete

- [x] Create GORM `EngagementRepository`
- [x] All queries scoped by `tenant_id`
- [x] Transaction support via `database.GetDB(ctx, r.db)`
- [x] `FindByPropertyAndType` returns nil (not error) when not found
- [x] `List` returns total count with results

**File**: `internal/modules/engagement/infrastructure/repositories/engagement_repository.go`

---

### 1.4 Application Layer

**Status**: `[x]` Complete

- [x] Create request/response DTOs
- [x] `CreateEngagement` with uniqueness check
- [x] `ActivateEngagement` with uniqueness check
- [x] `PauseEngagement`
- [x] `CloseEngagement`
- [x] `GetEngagement`
- [x] `GetByPropertyAndType`
- [x] `ListEngagements` with pagination + limit clamping
- [x] `ListByProperty`
- [x] `ListByOwner`
- [x] `UpdateEngagement`

**File**: `internal/modules/engagement/application/services/engagement_service.go`

---

### 1.5 Presentation Layer

**Status**: `[x]` Complete

- [x] HTTP handlers for all endpoints
- [x] `POST /api/v1/engagements` - Create
- [x] `GET /api/v1/engagements` - List with filters
- [x] `GET /api/v1/engagements/:id` - Get by ID
- [x] `PATCH /api/v1/engagements/:id` - Update
- [x] `POST /api/v1/engagements/:id/activate`
- [x] `POST /api/v1/engagements/:id/pause`
- [x] `POST /api/v1/engagements/:id/close`
- [x] `GET /api/v1/properties/:id/engagements` - List by property
- [x] Route setup with auth middleware chain

**Files**: `internal/modules/engagement/presentation/handlers/engagement_handler.go`, `routes/engagement_routes.go`

---

### 1.6 Module Bootstrap + Wiring

**Status**: `[x]` Complete

- [x] Create `EngagementModule` bootstrap
- [x] Register at priority 8 in `main.go`
- [x] Shift downstream module priorities
- [x] Route registration in `registerModuleRoutes()`
- [x] Getter methods: `GetEngagementService()`, `GetEngagementRepository()`

**Files**: `cmd/api/bootstrap/modules/engagement.go`, `cmd/api/main.go`

---

### 1.7 Event Stream Configuration

**Status**: `[x]` Complete

- [x] Add `engagement-events` stream
- [x] Add 4 event types: created, activated, paused, closed

**File**: `configs/events/event_streams.json`

---

### 1.8 Phase 1 Tests

**Status**: `[x]` Complete

- [x] `engagement_type_test.go` - IsValid, String, ParseEngagementType
- [x] `engagement_status_test.go` - IsValid, CanTransitionTo (16 combos), ParseEngagementStatus
- [x] `engagement_test.go` - Constructor validation (6 error cases), all 3 types, Activate/Pause/Close transitions, invalid transitions, IsActive, full lifecycle, version increments
- [x] `engagement_service_test.go` - 21 tests with mock repository: create (success, optional fields, invalid type, duplicate, repo error), activate (success, blocked, not found), pause (success, invalid), close (success, from closed), get, getByPropertyAndType (success, not found), list (success, limit clamped), listByProperty, listByOwner, update (success, not found)

**Test Results**: All 42 tests pass

---

### 1.9 Build Verification

**Status**: `[x]` Complete

- [x] `go build ./internal/modules/engagement/...` - Clean
- [x] `go build ./cmd/api/...` - Clean
- [x] `go test ./internal/modules/engagement/... -v` - 42/42 pass

---

## Phase 2: FK Migration (Existing Table Integration)

**Status**: `[x]` Complete
**Completion Date**: February 12, 2026

### 2.1 Add engagement_id to Existing Tables

**Status**: `[x]` Complete

- [x] Create migration `20260220000001_add_engagement_fks.sql`
- [x] Add `engagement_id UUID` to `rental.leases`
- [x] Add `engagement_id UUID` to `financial.renter_accounts`
- [x] Add `engagement_id UUID` to `financial.ledger_entries`
- [x] Add `engagement_id UUID` to `maintenance.maintenance_requests`
- [x] Add indexes for each FK
- [x] Add FK constraints (conditional, with ON DELETE SET NULL)
- [x] Down migration drops constraints, indexes, and columns

**File**: `internal/infrastructure/database/migrations/20260220000001_add_engagement_fks.sql`

### 2.2 Data Backfill

**Status**: `[x]` Complete

- [x] Create RENTAL engagements for properties with active leases
- [s] Create TAX engagements for properties with tax accounts (skipped - tax_accounts don't have property_id, deferred to Phase 4)
- [x] Backfill `engagement_id` on leases
- [x] Backfill `engagement_id` on renter_accounts (via lease)
- [x] Backfill `engagement_id` on ledger_entries (via renter account + property context for owner entries)

---

## Phase 3: Service Integration

**Status**: `[x]` Complete
**Completion Date**: February 12, 2026

### 3.1 LedgerEntry Enhancement

**Status**: `[x]` Complete

- [x] Add `EngagementID *sharedDomain.ID` field to `ledger_entry.go`
- [x] Add `WithEngagement()` builder method (follows `WithProperty()` pattern)

**File**: `internal/modules/financial/domain/ledger_entry.go`

### 3.2 PostRentPaymentDoubleEntry

**Status**: `[x]` Complete

- [x] Add `EngagementID` to `PostRentPaymentDoubleEntryRequest`
- [x] Apply `.WithEngagement()` on both renter and owner entries

**File**: `internal/modules/financial/application/services/ledger_service.go`

### 3.3 Lease Domain + Service

**Status**: `[x]` Complete

- [x] Add `EngagementID *domain.ID` field to `lease.go`
- [x] Add `EngagementID` to `CreateLeaseRequest`
- [x] Set `EngagementID` on lease in `CreateLease()` method

**Files**: `internal/modules/rental/domain/lease.go`, `internal/modules/rental/application/services/lease_service.go`

### 3.4 RenterAccount Domain + Service

**Status**: `[x]` Complete

- [x] Add `EngagementID *sharedDomain.ID` field to `renter_account.go`
- [x] Add `EngagementID` to `CreateRenterAccountRequest`
- [x] Set `EngagementID` on account in `CreateRenterAccount()` method

**Files**: `internal/modules/financial/domain/renter_account.go`, `internal/modules/financial/application/services/renter_account_service.go`

### 3.5 Build Verification

**Status**: `[x]` Complete

- [x] `go build ./internal/modules/engagement/...` - Clean
- [x] `go build ./internal/modules/financial/...` - Clean
- [x] `go build ./internal/modules/rental/...` - Clean
- [x] `go build ./cmd/api/...` - Clean
- [x] Engagement tests still pass (42/42)
- [x] Pre-existing test failures in financial/rental confirmed unrelated to our changes

---

## Phase 4: Import Processor Integration

**Status**: `[x]` Complete
**Completion Date**: February 12, 2026

### 4.1 Import Processor Changes

**Status**: `[x]` Complete

- [x] Add `EngagementServiceForImport` interface with CreateEngagement, ActivateEngagement, GetByPropertyAndType
- [x] Add `engagementService` field to processor
- [x] Add `engagementCache map[string]domain.ID` for performance
- [x] Add `WithEngagementService()` setter method
- [x] Implement `ensureEngagementExists()` method (cache-first, find-existing, create+activate, nil-safe)
- [x] Clear engagement cache in `PreProcess()`
- [x] Insert engagement phase (Phase 3.5) between renter and lease creation
- [x] Update `createLease()` to accept and pass `engagementID`
- [x] Update `createRenterAccount()` to pass `engagementID`

**File**: `internal/modules/import/infrastructure/processors/legacy_combo_import_processor.go`

### 4.2 Import Module Bootstrap

**Status**: `[x]` Complete

- [x] Get EngagementModule from ModuleRegistry (nil-safe)
- [x] Call `WithEngagementService()` on legacyComboProcessor

**File**: `cmd/api/bootstrap/modules/import.go`

### 4.3 RLS Compliance

**Status**: `[x]` Complete

- [x] Updated engagement migration to use standardized RLS pattern: `NULLIF(current_setting(...), '')::UUID`
- [x] Policy name aligned to `tenant_isolation` (matches all other tables)
- [x] Removed `TO CURRENT_USER` clause (matches standardized pattern)

**File**: `internal/infrastructure/database/migrations/20260213000001_create_engagement_tables.sql`

### 4.4 Build Verification

**Status**: `[x]` Complete

- [x] `go build ./internal/modules/import/...` - Clean
- [x] `go build ./cmd/api/...` - Clean
- [x] `go test ./internal/modules/engagement/... -v` - 42/42 pass
