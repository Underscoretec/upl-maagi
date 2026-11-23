# Lease Amendments, Transfers & Party Changes — Progress Tracker

**Project**: Lease Amendments, Transfers, Auto-Renewal & Party History
**Start Date**: 2026-03-03
**Status**: Complete
**Proposal**: [lease-amendments-transfers-party-changes.md](../../proposals/agency/leases/lease-amendments-transfers-party-changes.md)

---

## Legend

- `[ ]` Not Started
- `[~]` In Progress
- `[x]` Complete
- `[!]` Blocked
- `[s]` Skipped

---

## Phase 1: Lease Amendments (P1)

**Status**: `[x]` Complete
**Start Date**: 2026-03-03
**Completion Date**: 2026-03-03

### 1.1 Database Migration

- [x] Create `20260303000001_create_lease_amendments_table.sql`
- [x] Table: `rental.lease_amendments` with all columns per proposal
- [x] RLS policy for tenant isolation
- [x] Indexes on `lease_id`, `tenant_id`, `status`
- [x] Create `20260303000002_lease_amendments_permissions.sql` (maagi_app grants)

### 1.2 Domain Entity

- [x] Create `internal/modules/rental/domain/lease_amendment.go`
  - [x] `AmendmentStatus` enum (draft, pending_approval, approved, rejected, superseded)
  - [x] `AmendmentType` enum (rent_change, term_extension, term_modification, party_change, other)
  - [x] `LeaseAmendment` struct with all fields
  - [x] Validation methods
  - [x] Status transition methods (Submit, Approve, Reject, Supersede)
- [x] Add `LeaseAmendmentRepository` interface to `repositories.go`
- [x] Add `LeaseAmendedEvent` and `LeaseAmendmentRejectedEvent` to `events.go`

### 1.3 Repository Implementation

- [x] Create `internal/modules/rental/infrastructure/repositories/lease_amendment_repository.go`
  - [x] GORM-based implementation of `LeaseAmendmentRepository`
  - [x] CRUD operations
  - [x] FindByLeaseID, FindByStatus queries
  - [x] Amendment number generation

### 1.4 Service Layer

- [x] Create `internal/modules/rental/application/services/lease_amendment_service.go`
  - [x] Request/Response DTOs
  - [x] CreateAmendment (creates draft)
  - [x] UpdateAmendment (update draft only)
  - [x] ApproveAmendment (applies changes to lease)
  - [x] RejectAmendment
  - [x] ListAmendments / GetAmendment
  - [x] Domain event publishing on approve/reject

### 1.5 HTTP Handler & Routes

- [x] Create `internal/modules/rental/presentation/handlers/lease_amendment_handler.go`
  - [x] Swagger annotations
  - [x] CreateAmendment handler
  - [x] UpdateAmendment handler
  - [x] ApproveAmendment handler
  - [x] RejectAmendment handler
  - [x] ListAmendments handler
  - [x] GetAmendment handler
- [x] Register routes in `rental_routes.go` under `/leases/:id/amendments`

### 1.6 Tests

- [x] Domain entity tests (33 tests — validation, status transitions)
- [x] Service layer tests (15 tests — CRUD, approve/reject workflow)
- [x] Handler tests (14 tests — HTTP request/response)
- [x] All tests pass: `go test ./internal/modules/rental/... -short -count=1`

### 1.7 Build Verification

- [x] `go build ./cmd/api/...` passes
- [x] Full test suite passes

---

## Phase 2: Auto-Renewal (P2)

**Status**: `[x]` Complete
**Completion Date**: 2026-03-03

### 2.1 Domain Events

- [x] `LeaseAutoRenewalDueEvent` — lease with auto-renewal approaching expiry
- [x] `LeaseAutoRenewedEvent` — auto-renewal created a new lease
- [x] `LeaseAutoRenewalOptedOutEvent` — renter/agency opted out

### 2.2 Auto-Renewal Service

- [x] Create `internal/modules/rental/application/services/lease_auto_renewal_service.go`
  - [x] `AutoRenewalConfig` with `DefaultRenewalDurationMonths`, `MaxConsecutiveAutoRenewals`, `RequireAgencyConfirmation`
  - [x] `FindAutoRenewableLeases()` — finds active leases within renewal notice window
  - [x] `ProcessAutoRenewal()` — supports `new_lease` and `extend_in_place` modes
  - [x] `OptOutRenewal()` — disables auto-renewal, publishes opt-out event
- [x] Add `AutoRenewalMode` field to `LeaseTerms` struct

### 2.3 Auto-Renewal Scheduler Job

- [x] Add `processAutoRenewals()` to `ReminderScheduler`
- [x] Add `AutoRenewalProcessingCron` and `EnableAutoRenewalProcessing` to `SchedulerConfig`
- [x] Default cron: daily at 1 AM
- [x] `SetAutoRenewalService()` setter method
- [x] `RunJobManually("auto_renewal_processing")` support

### 2.4 HTTP Handler & Routes

- [x] Create `internal/modules/rental/presentation/handlers/lease_auto_renewal_handler.go`
  - [x] `OptOutRenewal` endpoint: `POST /leases/:id/opt-out-renewal`
  - [x] Swagger annotations
- [x] Register route in `rental_routes.go`

### 2.5 Bootstrap Wiring

- [x] Wire service and handler in `cmd/api/bootstrap/modules/rental.go`

### 2.6 Tests

- [x] Service tests (13 tests — find, process, opt-out scenarios)
- [x] Handler tests (10 tests — HTTP request/response, validation, auth)
- [x] All tests pass

### 2.7 Build Verification

- [x] `go build ./cmd/api/...` passes

---

## Phase 3: Lease Transfers (P3)

**Status**: `[x]` Complete
**Completion Date**: 2026-03-03

### 3.1 Database Migration

- [x] Create `20260303000003_create_lease_transfers_table.sql`
  - [x] Table: `rental.lease_transfers` with all columns
  - [x] CHECK constraints on `transfer_type` and `status`
  - [x] RLS policy for tenant isolation
  - [x] Indexes on `tenant_id`, `lease_id`, `from_renter_id`, `to_renter_id`, `status`
  - [x] Unique constraint on `(tenant_id, lease_id, transfer_number)`
- [x] Create `20260303000004_lease_transfers_permissions.sql` (maagi_app grants)

### 3.2 Domain Entity

- [x] Create `internal/modules/rental/domain/lease_transfer.go`
  - [x] `TransferType` enum (full_transfer, sublease, assignment)
  - [x] `TransferStatus` enum (draft, pending_approval, approved, rejected, completed, cancelled)
  - [x] `DepositAction` enum (transfer, refund_and_collect, retain)
  - [x] `LeaseTransfer` struct with all fields
  - [x] `NewLeaseTransfer()` constructor with validation
  - [x] Status transitions: `Submit()`, `Approve()`, `Reject()`, `Complete()`, `Cancel()`
  - [x] `Validate()` method
- [x] Add `LeaseTransferRepository` interface to `repositories.go`
- [x] Add `LeaseTransferCompletedEvent` to `events.go`

### 3.3 Repository Implementation

- [x] Create `internal/modules/rental/infrastructure/repositories/lease_transfer_repository.go`
  - [x] GORM-based implementation
  - [x] Auto-generates `transfer_number` per tenant+lease
  - [x] CRUD + query methods

### 3.4 Service Layer

- [x] Create `internal/modules/rental/application/services/lease_transfer_service.go`
  - [x] Request DTOs: `CreateTransferRequest`, `UpdateTransferRequest`, `RejectTransferRequest`
  - [x] `CreateTransfer()` — validates active lease, derives from_renter
  - [x] `ApproveTransfer()` — approves, updates lease renter_id, applies rent change, completes
  - [x] `RejectTransfer()`, `CancelTransfer()`, `UpdateTransfer()`
  - [x] `GetTransfer()`, `ListTransfers()`
  - [x] Domain event publishing on completion

### 3.5 HTTP Handler & Routes

- [x] Create `internal/modules/rental/presentation/handlers/lease_transfer_handler.go`
  - [x] 7 endpoints: Create, List, Get, Update, Approve, Reject, Cancel
  - [x] Swagger annotations
- [x] Register 7 transfer routes in `rental_routes.go` under `/leases/:id/transfers`

### 3.6 Bootstrap Wiring

- [x] Wire repo, service, handler in `cmd/api/bootstrap/modules/rental.go`

### 3.7 Build Verification

- [x] `go build ./cmd/api/...` passes
- [x] Full rental module test suite passes

---

## Phase 4: Party Change History (P4)

**Status**: `[x]` Complete
**Completion Date**: 2026-03-03

### 4.1 Database Migration

- [x] Create `20260303000005_create_lease_party_events_table.sql`
  - [x] Table: `rental.lease_party_events` with all columns
  - [x] CHECK constraint on `event_type` (party_added, party_removed, role_changed, share_changed, signed)
  - [x] RLS policy for tenant isolation
  - [x] Indexes on `tenant_id`, `lease_id`, `renter_id`, `event_type`, `performed_at`
- [x] Create `20260303000006_lease_party_events_permissions.sql` (maagi_app grants)

### 4.2 Domain Entity

- [x] Create `internal/modules/rental/domain/lease_party_event.go`
  - [x] `PartyEventType` enum with 5 event types
  - [x] `LeasePartyHistoryEvent` struct with GORM tags
  - [x] Factory methods: `NewPartyAddedEvent()`, `NewPartyRemovedEvent()`, `NewPartyRoleChangedEvent()`, `NewPartyShareChangedEvent()`, `NewPartySignedEvent()`
  - [x] `Validate()` method

### 4.3 Repository

- [x] Add `LeasePartyHistoryEventRepository` interface to `repositories.go`
- [x] Create `internal/modules/rental/infrastructure/repositories/lease_party_event_repository.go`
  - [x] GORM-based implementation
  - [x] Create, FindByLeaseID, FindByRenterID

### 4.4 Integration with Existing Party Operations

- [x] Add `partyEventRepo` field to `LeaseService`
- [x] Add `WithPartyEventRepository()` setter method
- [x] Record `party_added` event in `AddLeaseParty()`
- [x] Record `role_changed` and `signed` events in `UpdateLeaseParty()`
- [x] Record `party_removed` event in `RemoveLeaseParty()`
- [x] All recording is best-effort (non-blocking on failure)

### 4.5 Bootstrap Wiring

- [x] Wire `partyEventRepo` in `cmd/api/bootstrap/modules/rental.go`

### 4.6 Build Verification

- [x] `go build ./cmd/api/...` passes
- [x] Full rental module test suite passes

---

## Summary

| Phase | Feature | Status | Tests |
|-------|---------|--------|-------|
| Phase 1 | Lease Amendments | Complete | 62 tests |
| Phase 2 | Auto-Renewal | Complete | 23 tests (13 service + 10 handler) |
| Phase 3 | Lease Transfers | Complete | Build verified |
| Phase 4 | Party Change History | Complete | Build verified |

**Total new files**: 16
**Total new tests**: 85+
**All builds pass**: Yes

---

## Change Log

| Date | Phase | Change |
|------|-------|--------|
| 2026-03-03 | Phase 1 | Started implementation |
| 2026-03-03 | Phase 1 | Completed: migration, domain, repo, service, handler, routes, 62 tests |
| 2026-03-03 | Phase 2 | Completed: auto-renewal service, scheduler job, handler, 23 tests |
| 2026-03-03 | Phase 3 | Completed: migration, domain, repo, service, handler (7 endpoints), routes |
| 2026-03-03 | Phase 4 | Completed: migration, domain, repo, integration with party ops, bootstrap wiring |
