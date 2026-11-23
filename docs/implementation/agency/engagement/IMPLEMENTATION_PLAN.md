# Engagement Module Implementation Plan

**Date**: February 12, 2026
**Status**: In Progress
**Approach**: DDD Aggregate Root with phased integration
**Branch**: `fix/agency-bugs`

---

## Table of Contents

1. [Overview](#overview)
2. [Architecture Summary](#architecture-summary)
3. [Phase 1: Core Engagement Module](#phase-1-core-engagement-module)
4. [Phase 2: FK Migration](#phase-2-fk-migration)
5. [Phase 3: Service Integration](#phase-3-service-integration)
6. [Phase 4: Import Processor Integration](#phase-4-import-processor-integration)
7. [Critical Files Reference](#critical-files-reference)
8. [Verification](#verification)

---

## Overview

The Engagement model is a first-class DDD aggregate that formally represents the relationship between an agency, a property, and a specific service type (RENTAL, SALES, TAX). Currently, the codebase implicitly ties all operations to `property_id` without distinguishing what type of management is being performed. This creates friction when a property requires tax-only management (no rental), or when an owner wants different service configurations per property.

This plan implements the Engagement module as specified in Section 6 of `docs/proposals/agency/improvements/TAX_ONLY_PROPERTY_MANAGEMENT_PROPOSAL.md`.

**Key architectural decision**: OwnerAccount stays 1-per-owner (Option B). Engagement context is added via `engagement_id` on LedgerEntry (following the existing `WithProperty()` builder pattern), not by splitting OwnerAccounts.

---

## Architecture Summary

### Domain Model

```
Engagement (Aggregate Root)
├── PropertyID     → property.properties(id)
├── OwnerID        → owner.owners(id)
├── EngagementType → rental | sales | tax
├── Status         → draft | active | paused | closed
├── StartDate, EndDate
├── CommissionRate
├── Metadata (JSONB)
└── Notes
```

### Status State Machine

```
draft ──→ active ──→ paused ──→ active (resume)
  │          │          │
  └──→ closed ←─────────┘
```

### Module Structure

```
internal/modules/engagement/
├── domain/
│   ├── engagement.go           # Aggregate root
│   ├── engagement_type.go      # Type enum (rental, sales, tax)
│   ├── engagement_status.go    # Status enum with transitions
│   ├── events.go               # Domain events
│   └── repositories.go         # Repository interface
├── application/services/
│   └── engagement_service.go   # Application service + DTOs
├── infrastructure/repositories/
│   └── engagement_repository.go # GORM implementation
└── presentation/
    ├── handlers/
    │   └── engagement_handler.go # HTTP handlers
    └── routes/
        └── engagement_routes.go  # Route setup
```

---

## Phase 1: Core Engagement Module

### 1.1 Database Migration

**File**: `internal/infrastructure/database/migrations/20260213000001_create_engagement_tables.sql`

- Creates `engagement` schema with `engagements` table
- All required columns: id, tenant_id, property_id, owner_id, engagement_type, status, dates, commission_rate, metadata, notes, audit fields, version
- Unique partial index: one active engagement per type per property per tenant
- Conditional FKs to property_management.properties and owner.owners
- RLS policy for tenant isolation

### 1.2 Domain Layer

**Files under `internal/modules/engagement/domain/`**:

- **`engagement.go`** - Aggregate root embedding `sharedDomain.AggregateRoot`. Constructor `NewEngagement()` validates invariants and creates in draft status. Methods: `Activate()`, `Pause()`, `Close()`, `IsActive()`. Each transition validates preconditions and emits domain events.

- **`engagement_type.go`** - `EngagementType` string enum: `EngagementTypeRental`, `EngagementTypeSales`, `EngagementTypeTax`. Methods: `IsValid()`, `String()`, `ParseEngagementType()`.

- **`engagement_status.go`** - `EngagementStatus` string enum: `EngagementStatusDraft`, `EngagementStatusActive`, `EngagementStatusPaused`, `EngagementStatusClosed`. Methods: `IsValid()`, `CanTransitionTo()`, `String()`, `ParseEngagementStatus()`.

- **`events.go`** - Domain events: `EngagementCreatedEvent`, `EngagementActivatedEvent`, `EngagementPausedEvent`, `EngagementClosedEvent`. Each implements `sharedDomain.DomainEvent` interface.

- **`repositories.go`** - `EngagementRepository` interface with: `Create`, `Update`, `FindByID`, `FindByPropertyID`, `FindByPropertyAndType`, `FindActiveByPropertyAndType`, `FindByOwnerID`, `List`.

### 1.3 Infrastructure Layer

**File**: `internal/modules/engagement/infrastructure/repositories/engagement_repository.go`

GORM implementation of `EngagementRepository`. All queries scoped by `tenant_id`. Uses `database.GetDB(ctx, r.db)` for transaction support.

### 1.4 Application Layer

**File**: `internal/modules/engagement/application/services/engagement_service.go`

DTOs: `CreateEngagementRequest`, `UpdateEngagementRequest`, `EngagementResponse`, `EngagementListResponse`.

Service methods: `CreateEngagement`, `ActivateEngagement`, `PauseEngagement`, `CloseEngagement`, `GetEngagement`, `GetByPropertyAndType`, `ListEngagements`, `ListByProperty`, `ListByOwner`, `UpdateEngagement`.

Includes uniqueness check before create/activate to prevent duplicate active engagements.

### 1.5 Presentation Layer

**Handler** (`engagement_handler.go`): REST endpoints following API guidelines:
- `POST   /api/v1/engagements` - Create engagement
- `GET    /api/v1/engagements` - List engagements (filters: type, status, property_id, owner_id)
- `GET    /api/v1/engagements/:id` - Get by ID
- `PATCH  /api/v1/engagements/:id` - Update
- `POST   /api/v1/engagements/:id/activate` - Activate
- `POST   /api/v1/engagements/:id/pause` - Pause
- `POST   /api/v1/engagements/:id/close` - Close
- `GET    /api/v1/properties/:id/engagements` - List by property

**Routes** (`engagement_routes.go`): Auth middleware chain: `RequireAuth()` -> `TenantContextMiddleware()` -> `DataAccessMiddleware()`.

### 1.6 Module Bootstrap

**File**: `cmd/api/bootstrap/modules/engagement.go`

Registered at priority 8 in `cmd/api/main.go` (after Property at 7, before Owner at 9).

### 1.7 Event Stream Configuration

**Modified**: `configs/events/event_streams.json`

Added `engagement-events` stream with subjects: `engagement.created`, `engagement.activated`, `engagement.paused`, `engagement.closed`.

### 1.8 Phase 1 Tests

- `engagement_test.go` - Aggregate root: constructor validation, status transitions, event emission, full lifecycle
- `engagement_type_test.go` - Type enum validation and parsing
- `engagement_status_test.go` - Status transitions (all 16 combinations) and parsing
- `engagement_service_test.go` - Service tests with mocked repository (testify/mock): create, activate, pause, close, get, list, update, error cases

---

## Phase 2: FK Migration (Existing Table Integration)

### 2.1 Add engagement_id to Existing Tables

**File**: `internal/infrastructure/database/migrations/20260220000001_add_engagement_fks.sql`

Add nullable `engagement_id UUID` FK to:
- `rental.leases`
- `financial.renter_accounts`
- `financial.ledger_entries`
- `maintenance.maintenance_requests`

Each with: `ADD COLUMN IF NOT EXISTS engagement_id UUID REFERENCES engagement.engagements(id)` + index.

**Do NOT add engagement_id to**:
- `financial.owner_accounts` (Option B: stays 1-per-owner)
- `tax.property_tax_accounts` (owner-level, no property_id)
- `property.units` (physical entity, not engagement-scoped)

### 2.2 Data Backfill

Same migration file, after column additions:
- Create RENTAL engagements for each property with active leases
- Create TAX engagements for each property with entries in `tax.tax_accounts`
- Backfill `engagement_id` on `rental.leases` from the created rental engagements
- Backfill `engagement_id` on `financial.renter_accounts` via their lease's engagement
- Backfill `engagement_id` on `financial.ledger_entries` from their account's engagement context

---

## Phase 3: Service Integration

### 3.1 LedgerEntry Enhancement

**Modify**: `internal/modules/financial/domain/ledger_entry.go`
- Add `EngagementID *sharedDomain.ID` field
- Add `WithEngagement(engagementID)` builder method (following `WithProperty()` pattern)

### 3.2 PostRentPaymentDoubleEntry

**Modify**: `internal/modules/financial/application/services/ledger_service.go`
- Add `EngagementID` to `PostRentPaymentDoubleEntryRequest`
- Apply `.WithEngagement()` on both renter and owner ledger entries

### 3.3 Lease Domain + Service

**Modify**: `internal/modules/rental/domain/lease.go` - Add `EngagementID` field
**Modify**: `internal/modules/rental/application/services/lease_service.go` - Add `EngagementID` to `CreateLeaseRequest`

### 3.4 RenterAccount Domain + Service

**Modify**: `internal/modules/financial/domain/renter_account.go` - Add `EngagementID` field
**Modify**: `internal/modules/financial/application/services/renter_account_service.go` - Add `EngagementID` to `CreateRenterAccountRequest`

---

## Phase 4: Import Processor Integration

### 4.1 Import Processor Changes

**Modify**: `internal/modules/import/infrastructure/processors/legacy_combo_import_processor.go`

- Add `engagementService` field and `engagementCache`
- New method: `ensureEngagementExists()` - check cache, find existing, create if needed
- Insert between property/unit creation and lease creation
- Non-blocking: log warning on failure, return nil

### 4.2 Import Module Bootstrap

**Modify**: `cmd/api/bootstrap/modules/import.go`
- Get EngagementModule from ModuleRegistry
- Pass `engagementService` to processor (nil-safe)

---

## Critical Files Reference

### New Files

| File | Purpose |
|------|---------|
| `migrations/20260213000001_create_engagement_tables.sql` | Schema + table |
| `engagement/domain/engagement.go` | Aggregate root |
| `engagement/domain/engagement_type.go` | Type enum |
| `engagement/domain/engagement_status.go` | Status enum |
| `engagement/domain/events.go` | Domain events |
| `engagement/domain/repositories.go` | Repository interface |
| `engagement/infrastructure/repositories/engagement_repository.go` | GORM impl |
| `engagement/application/services/engagement_service.go` | App service |
| `engagement/presentation/handlers/engagement_handler.go` | HTTP handler |
| `engagement/presentation/routes/engagement_routes.go` | Route setup |
| `cmd/api/bootstrap/modules/engagement.go` | Module bootstrap |

### Modified Files

| File | Change |
|------|--------|
| `cmd/api/main.go` | Register EngagementModule, shift priorities |
| `configs/events/event_streams.json` | Add engagement-events stream |

### Key Patterns Reused

| Pattern | Reference File |
|---------|---------------|
| AggregateRoot embedding | `internal/shared/domain/entity.go` |
| Domain events | `internal/modules/rental/domain/events.go` |
| Repository interface | `internal/modules/rental/domain/repositories.go` |
| GORM repository impl | `internal/modules/property/infrastructure/repositories/property_repository.go` |
| HTTP handler + routes | `internal/modules/rental/presentation/handlers/lease_handler.go` |
| Module bootstrap | `cmd/api/bootstrap/modules/property.go` |
| Builder pattern | `internal/modules/financial/domain/ledger_entry.go` |

---

## Verification

```bash
# Build
go build ./internal/modules/engagement/... && go build ./cmd/api/...

# Unit tests
go test ./internal/modules/engagement/... -v

# Full test suite after integration
go test ./internal/modules/financial/... -v -run TestLedger
go test ./internal/modules/rental/... -v -run TestLease
```
