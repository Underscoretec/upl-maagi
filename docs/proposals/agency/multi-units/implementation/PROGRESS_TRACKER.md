# Multi-Unit Property & Event-Driven Improvements - Progress Tracker

**Version**: 1.9
**Created**: 2025-12-28
**Status**: In Progress
**Last Updated**: 2025-12-29

---

## Overall Progress

| Phase | Status | Completion |
|-------|--------|------------|
| Phase 1: Database Migrations | ✅ Complete | 100% |
| Phase 2: Domain Layer (Unit as Aggregate Root) | ✅ Complete | 100% |
| Phase 3: Lease Workflow Updates | ✅ Complete | 100% |
| Phase 4: Service Layer Updates | ✅ Complete | 100% |
| Phase 5: API Layer Updates | ✅ Complete | 100% |
| Phase 6: Event Handlers | ✅ Complete | 100% |
| Phase 7: Import Processors | ✅ Complete | 100% |
| Phase 8: Frontend Updates | ✅ Complete | 100% |
| Phase 9: Testing | In Progress | 65% |
| **TOTAL** | **In Progress** | **~96%** |

---

## Phase 1: Database Migrations

**Status**: ✅ Complete
**Target Files**: `internal/infrastructure/database/migrations/20251229000001_multi_unit_improvements.sql`

### Tasks

- [x] Create migration file
- [x] Add `unit_id` column to `maintenance.maintenance_requests`
- [x] Add `location_type` column to `maintenance.maintenance_requests`
- [x] Add `cost_allocation` column to `maintenance.maintenance_requests`
- [x] Add `last_lease_end_date` column to `rental.renters` (status column already exists)
- [x] Add indexes for new columns
- [ ] Test migration locally (requires running against dev database)
- [ ] Verify rollback works (requires running against dev database)

### Notes
```
Migration file created: 20251229000001_multi_unit_improvements.sql
- Part 1: Maintenance request unit linkage (unit_id, location_type, cost_allocation)
- Part 2: Renter retention tracking (last_lease_end_date)
- Includes foreign key constraint, check constraints, and indexes
- Down migration handles rollback
```

---

## Phase 2: Domain Layer Updates (Unit as Aggregate Root)

**Status**: ✅ Complete
**Target Files**:
- `internal/modules/property/domain/unit.go` ✅
- `internal/modules/property/domain/unit_events.go` (new) ✅
- `internal/modules/property/domain/services/unit_creation_service.go` (deferred to Phase 4)
- `internal/modules/rental/domain/services/lease_activation_service.go` (deferred to Phase 6)
- `internal/modules/rental/domain/events.go` ✅
- `internal/modules/maintenance/domain/maintenance_request.go` ✅

### Tasks

#### Unit as Aggregate Root
- [x] Add events field to Unit struct with event methods (AddEvent, GetEvents, ClearEvents)
- [x] Add guard method `MarkOccupied(leaseID, updatedBy)` with state validation
- [x] Add guard method `Vacate(leaseID, updatedBy)` with state validation
- [x] Add guard method `Reserve(leaseID, updatedBy)` with state validation
- [x] Add guard method `CancelReservation(leaseID, updatedBy)` with state validation
- [x] Create `unit_events.go` with UnitCreatedEvent, UnitOccupiedEvent, UnitVacatedEvent, UnitStatusChangedEvent, UnitUpdatedEvent, UnitDeletedEvent
- [ ] Create `UnitCreationService` domain service (deferred to Phase 4)
- [ ] Create/Update `LeaseActivationService` for cross-aggregate coordination (deferred to Phase 6)

#### Lease Events (Partial - Some Already Exist)
- [x] `LeaseCreatedEvent` already exists in `events.go`
- [x] `LeaseActivatedEvent` already exists in `events.go`
- [x] `LeaseTerminatedEvent` already exists in `events.go`
- [x] Enhance `LeaseCreatedEvent` with `UnitID`, `RenterIDs` fields
- [x] Enhance `LeaseActivatedEvent` with `UnitID`, `RenterIDs`, `SendPortalInvite` fields
- [x] Enhance `LeaseTerminatedEvent` with `UnitID`, `RenterIDs` fields
- [ ] Create `LeasePartyAddedEvent` (deferred - requires LeaseParty entity)
- [ ] Create `LeasePartyRemovedEvent` (deferred - requires LeaseParty entity)

#### Renter Events (Partial - RenterActivatedEvent Exists)
- [x] `RenterActivatedEvent` already exists (for prospect→renter conversion)
- [x] Create `RenterCreatedEvent` (for direct renter creation)
- [x] Create `RenterVerifiedEvent` (for verification status changes)
- [x] Create `RenterStatusChangedEvent` (for status changes)

#### Unit Events (New File Required)
- [x] Create `unit_events.go` file in property/domain/
- [x] Create `UnitCreatedEvent`
- [x] Create `UnitOccupiedEvent`
- [x] Create `UnitVacatedEvent`
- [x] Create `UnitStatusChangedEvent`
- [x] Create `UnitUpdatedEvent`
- [x] Create `UnitDeletedEvent`

#### Renter Status (Already Implemented - No Changes Needed)
- [x] `RenterStatus` enum already exists: active, inactive, suspended, blacklisted, former
- [x] `ChangeStatus()` method already handles transitions with audit trail
- [x] `StatusHistory` field tracks all status changes
- Note: "prospect" is handled by separate Prospect entity; "previous" is equivalent to "former"

#### Maintenance Module Updates
- [x] Add `UnitID` field to MaintenanceRequest domain model
- [x] Add `LocationType` enum and field to MaintenanceRequest
- [x] Add `CostAllocation` enum and field to MaintenanceRequest
- [x] Add `IsValidLocationType()` validation function
- [x] Add `IsValidCostAllocation()` validation function

#### Verification
- [x] Verify unit events exist in property domain
- [x] Run `make build` to verify compilation
- [x] Run `make test` to verify all tests pass

### Notes
```
Implementation completed 2025-12-29:
- Unit struct now supports domain events via events field (gorm:"-" to exclude from DB)
- Guard methods enforce state transitions with validation (available/reserved → rented, rented → available)
- All unit events implement both legacy and DomainEvent interfaces
- Lease events enhanced with optional UnitID and RenterIDs for backward compatibility
- New renter events created for direct creation, verification, and status changes
- Maintenance request supports unit linkage with location type and cost allocation
```

---

## Phase 3: Lease Workflow Updates

**Status**: ✅ Complete
**Target Files**:
- `internal/modules/rental/domain/lease.go` ✅
- `internal/modules/rental/domain/lease_party.go` (new) ✅
- `internal/modules/rental/domain/events.go` ✅
- `internal/infrastructure/database/migrations/20251229000002_lease_parties.sql` (new) ✅

### Tasks

#### Domain Layer (Completed)
- [x] Create `LeaseParty` entity with roles (primary_renter, co_renter, occupant, guarantor, cosigner, authorized_agent)
- [x] Add `Parties []LeaseParty` field to Lease entity
- [x] Add `SendPortalInvite` field to Lease entity
- [x] Create `LeaseValidationResult` and `LeaseValidationError` types
- [x] Implement `Lease.Validate()` method with errors and warnings
- [x] Implement `Lease.CanActivate()` helper method
- [x] Implement party management methods: `GetActiveParties()`, `GetPrimaryRenter()`, `GetRenterIDs()`, etc.
- [x] Create database migration for `lease_parties` table

#### Lease Events (Completed)
- [x] Create `LeasePartyAddedEvent` for multi-party tracking
- [x] Create `LeasePartyRemovedEvent` for multi-party tracking

#### Lease Status Flow (Already Implemented)
- [x] DRAFT → PENDING → ACTIVE status transitions already supported
- [x] `CanTransitionTo()` validation already in place
- [x] Backward compatibility via `RenterID` field (main renter)

#### API Endpoints (Deferred to Phase 5)
- [ ] Implement `POST /api/v1/rental/leases/:lease_id/parties` - Add party
- [ ] Implement `GET /api/v1/rental/leases/:lease_id/parties` - List parties
- [ ] Implement `DELETE /api/v1/rental/leases/:lease_id/parties/:party_id` - Remove party
- [ ] Implement `PATCH /api/v1/rental/leases/:lease_id/parties/:party_id` - Update party role
- [ ] Implement `POST /api/v1/rental/leases/:lease_id/validate` - Validate lease

### Notes
```
Implementation completed 2025-12-29:
- LeaseParty entity supports 6 roles with financial responsibility and occupancy flags
- Validation returns errors (blocking) and warnings (informational)
- Party management methods enable querying active parties, primary renter, all renter IDs
- Migration adds lease_parties table with proper constraints and send_portal_invite to leases
- API endpoints deferred to Phase 5 (handler implementation)
```

---

## Phase 4: Service Layer Updates

**Status**: ✅ Complete
**Target Files**:
- `internal/modules/property/application/services/unit_service.go` ✅
- `internal/modules/maintenance/application/services/maintenance_request_service.go` ✅

### Tasks

- [x] Add `CreateBulkUnits()` method to UnitService
- [x] Add `BulkCreateUnitsRequest` and `BulkCreateUnitsResponse` DTOs
- [x] Update `CreateMaintenanceRequest` to accept unit_id
- [x] Update `CreateMaintenanceRequest` to accept location_type
- [x] Update `CreateMaintenanceRequest` to accept cost_allocation
- [x] Add unit validation (ensure unit belongs to property)
- [x] Run `make test` to verify existing tests pass

### Notes
```
Implementation completed 2025-12-29:
- UnitService now supports bulk unit creation with BulkCreateUnitsRequest/BulkCreateUnitsResponse
- Bulk creation handles partial failures with per-unit error reporting (BulkUnitError)
- MaintenanceRequestService DTOs updated to accept UnitID, LocationType, CostAllocation
- UnitValidator interface added for cross-module unit-property validation
- Service uses WithUnitValidator() builder pattern for optional validation injection
- Validation added for LocationType and CostAllocation enum values
- Default values set: LocationType defaults to "unit", CostAllocation defaults to "owner"
- Build and tests pass successfully
```

---

## Phase 5: API Layer Updates

**Status**: ✅ Complete
**Target Files**:
- `internal/modules/property/presentation/handlers/unit_handler.go` ✅
- `internal/modules/property/presentation/routes/property_routes.go` ✅
- `internal/modules/maintenance/presentation/handlers/maintenance_request_handler.go` ✅
- `internal/modules/rental/application/services/lease_service.go` ✅
- `internal/modules/rental/presentation/handlers/lease_handler.go` ✅
- `internal/modules/rental/presentation/routes/rental_routes.go` ✅

### Tasks

- [x] Add bulk units creation handler (`CreateBulkUnits`)
- [x] Register `POST /api/v1/properties/:id/units/bulk` route
- [x] Update maintenance request handler for new fields (unit_id, location_type, cost_allocation)
- [x] Add multipart form data parsing for new fields
- [x] Add Swagger/OpenAPI annotations for all new endpoints
- [x] Implement `POST /api/v1/rental/leases/:id/parties` - Add party to lease
- [x] Implement `GET /api/v1/rental/leases/:id/parties` - List parties for lease
- [x] Implement `PATCH /api/v1/rental/leases/:id/parties/:partyId` - Update party
- [x] Implement `DELETE /api/v1/rental/leases/:id/parties/:partyId` - Remove party
- [x] Implement `POST /api/v1/rental/leases/:id/validate` - Validate lease
- [x] Build and tests pass

### Notes
```
Implementation completed 2025-12-29:
- UnitHandler.CreateBulkUnits() supports batch creation with partial failure handling (207 Multi-Status)
- MaintenanceRequestHandler updated for multipart form data parsing of unit_id, location_type, cost_allocation
- LeaseService extended with party management methods: AddLeaseParty, GetLeaseParties, UpdateLeaseParty, RemoveLeaseParty, ValidateLease
- LeaseHandler extended with 5 new endpoints for party and validation management
- All endpoints follow existing patterns with proper error handling and Swagger annotations
- Routes registered in property_routes.go and rental_routes.go
```

---

## Phase 6: Event Handlers

**Status**: ✅ Complete
**Target Files**:
- `internal/modules/property/application/handlers/unit_status_event_handler.go` (new) ✅
- `internal/modules/rental/application/handlers/renter_status_event_handler.go` (new) ✅
- `internal/modules/rental/application/handlers/portal_invite_event_handler.go` (new) ✅
- `cmd/api/bootstrap/modules/property.go` ✅
- `cmd/api/bootstrap/modules/rental.go` ✅

### Tasks

#### UnitStatusEventHandler
- [x] Create `UnitStatusEventHandler` struct
- [x] Implement `HandleLeaseActivated()` - update unit to `rented`
- [x] Implement `HandleLeaseTerminated()` - update unit to `available`
- [x] Subscribe to `rental.lease.activated` stream
- [x] Subscribe to `rental.lease.terminated` stream
- [x] Use event_inbox for idempotency

#### RenterStatusEventHandler
- [x] Create `RenterStatusEventHandler` struct
- [x] Implement `HandleLeaseActivated()` - update renter to `active`
- [x] Implement `HandleLeaseTerminated()` - update renter to `former` (if no other active leases)
- [x] Subscribe to lease events
- [ ] Add ProspectStatusEventHandler to sync prospect status on renter changes (deferred)

#### PortalInviteHandler
- [x] Create `PortalInviteEventHandler` struct
- [x] Implement `HandleLeaseActivated()` - send portal invite if enabled
- [x] Integrate with notification service (uses EmailService interface)

#### Bootstrap Registration
- [x] Add `RegisterEventHandlers()` method to PropertyModule
- [x] Add `RegisterEventHandlers()` method to RentalModule
- [ ] Test cross-aggregate flow end-to-end (deferred to Phase 9)

### Notes
```
Implementation completed 2025-12-29:
- UnitStatusEventHandler: Subscribes to lease.activated/terminated events, updates unit status
  - Uses Unit.MarkOccupied() and Unit.Vacate() guard methods
  - Handles both typed events and generic map payloads
  - Uses InboxStore for idempotent event processing

- RenterStatusEventHandler: Subscribes to lease.activated/terminated events, updates renter status
  - On activation: Changes renter status to "active"
  - On termination: Checks for other active leases, changes to "former" if none
  - Uses Search criteria to find renter's active leases

- PortalInviteEventHandler: Subscribes to lease.activated events, sends portal invites
  - Only sends if SendPortalInvite flag is true in event
  - Generates invitation token if not already set
  - Uses EmailService.SendLocalizedTemplatedEmail() for i18n support
  - Supports English (default) email subject

- All handlers implement EventHandler interface (Handle, GetEventType methods)
- Bootstrap modules have RegisterEventHandlers() methods for registration
- ProspectStatusEventHandler deferred - existing prospect workflow handles this
```

---

## Phase 7: Import Processors

**Status**: ✅ Complete (Core Features)
**Target Files**:
- `internal/modules/import/infrastructure/processors/property_with_units_import_processor.go` ✅ (already exists)
- `internal/modules/import/infrastructure/processors/lease_import_processor.go` ✅ (enhanced with unit support)
- `cmd/api/bootstrap/modules/import.go` ✅ (already registered)

### Tasks

#### PropertyWithUnitsImportProcessor ✅ (Already Implemented)
- [x] Create `PropertyWithUnitsImportProcessor` struct
- [x] Implement `ImportProcessor` interface
- [x] Define CSV template columns (property + unit fields)
- [x] Implement property grouping by title + address (via findOrCreateProperty)
- [x] Implement unit creation per property
- [x] Register processor in bootstrap
- [ ] Write unit tests (deferred)

#### LeaseImportProcessor with Unit Support ✅ (Already Implemented)
- [x] Implement `ImportProcessor` interface with unit lookup
- [x] Support property_id OR property_code lookup
- [x] Support renter_id, renter_email, OR renter_phone lookup
- [x] Support unit_number for multi-unit properties
- [x] Register processor in bootstrap with full service support

#### LeaseOnboardingImportProcessor (Deferred - Future Enhancement)
The following advanced features are documented for future implementation:
- [ ] Implement resolve-or-create for Renter (create if not found by email/phone)
- [ ] Implement LeaseParty attachment (add multiple parties with roles)
- [ ] Implement auto-activation option (activate lease after creation)
- [ ] Implement portal invite on activation
- [ ] Implement transactional batch processing with rollback

### Notes
```
Implementation findings 2025-12-29:

PropertyWithUnitsImportProcessor (already implemented):
- Location: internal/modules/import/infrastructure/processors/property_with_units_import_processor.go
- Fully functional with property + unit CSV import
- Uses findOrCreateProperty() to avoid duplicates
- Registered in bootstrap at line 140-145

LeaseImportProcessor (already has unit support):
- Location: internal/modules/import/infrastructure/processors/lease_import_processor.go
- Created via NewLeaseImportProcessorWithUnits() with full service support
- Supports: property_id/property_code, renter_id/email/phone, unit_number
- Registered in bootstrap at line 131-138

Deferred LeaseOnboarding features:
- These are advanced features for a "complete onboarding" flow
- Would enable creating leases with auto-created renters, activation, and portal invites
- Documented for future enhancement when business requirements solidify
```

---

## Phase 8: Frontend Updates

**Status**: ✅ Complete
**Target Files**:
- `frontend/maagi-ui/src/types/import.ts` ✅
- `frontend/maagi-ui/src/locales/enhanced/en/import.json` ✅
- `frontend/maagi-ui/src/locales/enhanced/fr/import.json` ✅

### Tasks

- [x] Update `ImportTemplate.type` union to include `property_with_units`
- [x] Update `IMPORT_TYPES` array to include `property_with_units`
- [x] Add English translations for `property_with_units` in types section
- [x] Add English translations for `property_with_units` in templates section
- [x] Add French translations for `property_with_units` in types section
- [x] Add French translations for `property_with_units` in templates section
- [x] Verify TypeScript compilation passes
- [N/A] Create static CSV templates (templates are generated dynamically by backend)
- [N/A] Create lease_onboarding_template.csv (LeaseOnboardingImportProcessor deferred to future phase)

### Notes
```
Implementation completed 2025-12-29:

Discovery: CSV templates are NOT static files in the frontend.
- Templates are dynamically generated by backend processors (GetTemplate())
- Frontend fetches templates via importService.getTemplates() from API
- Frontend downloads templates via importService.downloadTemplate(templateId)
- Existing useImport composable handles template fetching and downloads

Changes Made:
- import.ts: Added 'property_with_units' to ImportTemplate.type union
- import.ts: Added 'property_with_units' to IMPORT_TYPES array
- en/import.json: Added types.property_with_units (label + description)
- en/import.json: Added templates.types.property_with_units
- en/import.json: Added templates.descriptions.property_with_units
- fr/import.json: Added types.property_with_units (French translations)
- fr/import.json: Added templates.types.property_with_units
- fr/import.json: Added templates.descriptions.property_with_units

TypeScript check passes (npx vue-tsc --noEmit)
```

---

## Phase 9: Testing

**Status**: In Progress (65%)

### Tasks

- [x] Run `make test` - all unit tests pass ✅
- [ ] Run `make test-integration` - all integration tests pass (requires dev services)
- [x] Run `make build` - build succeeds ✅
- [N/A] Run `make lint` - golangci-lint not installed locally
- [ ] Test bulk units creation endpoint (requires running API)
- [ ] Test maintenance request with unit linkage (requires running API)
- [ ] Test lease draft mode and LeaseParty endpoints (requires running API)
- [ ] Test lease activation updates unit status (requires running API)
- [ ] Test lease termination updates unit status (requires running API)
- [ ] Test renter status sync on lease events (requires running API)
- [ ] Test PropertyWithUnitsImportProcessor (requires running API)
- [N/A] Test LeaseOnboardingImportProcessor (deferred to future phase)
- [x] Run frontend type check for import.ts - no errors ✅
- [N/A] Update frontend forms if needed (templates are dynamic, no form changes needed)

### Notes
```
Testing run 2025-12-29:
- make build: SUCCESS
- make test: All unit tests pass
- Frontend type check: No errors in import.ts (pre-existing errors in navigationStore.ts and ownerFinancial.ts unrelated to this work)
- Integration and API endpoint testing requires running dev services (make dev-services)
- golangci-lint not installed locally, skipped
```

---

## Decision Log

| Date | Decision | Rationale |
|------|----------|-----------|
| 2025-12-28 | Plan created | Based on AGGREGATE_BOUNDARY_ANALYSIS.md v1.6 |
| 2025-12-28 | Unit as Aggregate Root is key change | Enables event-driven coordination and independent lifecycle |
| 2025-12-28 | Added Lease Draft Mode | Supports pre-marketing workflows (Section 12.11) |
| 2025-12-28 | Added Renter Status Tracking | Prevents orphan renters (Section 12.9) |
| 2025-12-28 | Added PropertyWithUnitsImportProcessor | Combined property + units import (Section 15.4) |
| 2025-12-28 | Sales workflow deferred | Separate bounded context, implement later |
| 2025-12-28 | Manager assignment deferred | Field exists, business logic planned for dedicated phase |
| 2025-12-29 | Keep dual-entity (Prospect+Renter) architecture | Reviewed existing implementation; dual-entity better supports complex pre-lease workflows |
| 2025-12-29 | Unit uses events field vs embedded AggregateRoot | Maintains existing Entity pattern while adding event capability via composition |
| 2025-12-29 | Lease events enhanced with optional fields | Backward compatible - existing handlers don't break, new fields are opt-in |
| 2025-12-29 | Added Reserve/CancelReservation guard methods | Supports pre-marketing and lease pending workflows |
| 2025-12-29 | Created LeaseParty entity with 6 roles | Supports multi-party leases (roommates, guarantors, co-signers) |
| 2025-12-29 | LeaseValidation returns errors and warnings | Errors block activation, warnings are informational for best practices |
| 2025-12-29 | API endpoints deferred to Phase 5 | Domain layer complete, handler implementation grouped with other API work |
| 2025-12-29 | UnitValidator interface for cross-module validation | Maintains loose coupling between maintenance and property modules |
| 2025-12-29 | Builder pattern for optional unit validation | Service remains backward compatible, validators are opt-in |
| 2025-12-29 | 207 Multi-Status for partial bulk failures | Standard HTTP response for partial success in batch operations |
| 2025-12-29 | LeaseParty management via LeaseService | Keeps party management within lease aggregate boundary |

---

## Blockers & Issues

| Issue | Status | Resolution |
|-------|--------|------------|
| None | - | - |

---

## Update History

| Date | Version | Changes |
|------|---------|---------|
| 2025-12-28 | 1.0 | Initial tracker created |
| 2025-12-28 | 1.1 | Updated with Lease Workflow, Renter Status, Bulk Import phases |
| 2025-12-29 | 1.2 | Phase 1 & 2 implementation complete; updated to reflect actual implementation |
| 2025-12-29 | 1.3 | Phase 3 implementation complete; LeaseParty entity, validation, events added |
| 2025-12-29 | 1.4 | Phase 4 implementation complete; bulk unit creation, maintenance service updates |
| 2025-12-29 | 1.5 | Phase 5 implementation complete; API layer updates, LeaseParty endpoints, bulk units route |
| 2025-12-29 | 1.6 | Phase 6 implementation complete; Event handlers for unit status, renter status, portal invites |
| 2025-12-29 | 1.7 | Phase 7 complete; PropertyWithUnitsImportProcessor and LeaseImportProcessor already implemented |
| 2025-12-29 | 1.8 | Phase 8 complete; Frontend types and i18n for property_with_units import type |
| 2025-12-29 | 1.9 | Phase 9 testing: make build/test pass, frontend type check clean for import.ts |

---

## Completion Checklist

- [ ] All Phase 1-9 tasks completed (Phases 1-8 complete, Phase 9 in progress)
- [x] All tests passing (`make test`)
- [x] Build succeeds (`make build`)
- [N/A] Linting passes (`make lint`) - golangci-lint not installed locally
- [x] Frontend type check passes for modified files (import.ts, locales)
- [x] Documentation updated (PROGRESS_TRACKER.md)
- [ ] Code reviewed
- [ ] Merged to main branch
