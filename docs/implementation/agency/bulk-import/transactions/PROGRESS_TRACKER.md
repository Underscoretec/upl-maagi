# Historical Transaction Import - Progress Tracker

## Overview
Two-phase approach for importing historical financial transactions (renter payments and owner disbursements) with selective ledger posting.

## Phase 1: Domain Model Changes + Database Migrations
**Status: COMPLETE**

- [x] Add `EntityTypeRenterPayments` and `EntityTypeOwnerDisbursements` constants
- [x] Add `ImportJobType` validation entries
- [x] Add orchestrator mappings (`CreateImportJob` + `convertJobTypeToEntityType`)
- [x] Generalize ZIP handling (check `zip_temp_path` instead of entity type)
- [x] Add `Source`, `LedgerStatus`, `ImportJobID` fields to `RentPayment` domain
- [x] Add `LedgerStatus`, `ImportJobID` fields to `Transaction` domain
- [x] Migration: `20260226000001_add_import_tracking_to_rent_payments.sql`
- [x] Migration: `20260226000002_add_import_tracking_to_transactions.sql`
- [x] Update `value_objects_test.go` for new entity types

## Phase 2: Renter Payment Import Processor
**Status: COMPLETE**

- [x] `renter_payment_import_processor.go` — full processor implementation
- [x] CSV template with 16 fields (lease_id, renter_code, amounts, dates, status, skip_ledger, etc.)
- [x] Validation: required fields, amount checks, date format, status/method enum validation
- [x] Processing: lease resolution (by UUID, lease number, or renter code), payment creation, status handling
- [x] Ledger integration: skip_ledger flag controls `ledger_status` (pending vs posted)
- [x] Shared helpers moved to `validation_utils.go`

## Phase 3: Owner Disbursement Import Processor
**Status: COMPLETE**

- [x] `owner_disbursement_import_processor.go` — full processor implementation
- [x] CSV template with 17 fields (property_id, owner_email, amounts, commission, dates, status, skip_ledger, etc.)
- [x] Validation: required fields, amount/rate checks, date format, status/method enum validation
- [x] Processing: property and owner resolution, transaction creation with commission tracking
- [x] Ledger integration: skip_ledger flag, optional credit posting to owner account

## Phase 4: Bootstrap Wiring
**Status: COMPLETE**

- [x] Add `GetPaymentService()` getter to `RentalModule`
- [x] Add `GetTransactionRepo()` getter to `FinancialModule`
- [x] Register `RenterPaymentImportProcessor` with payment repo, lease repo, ledger service, account services
- [x] Register `OwnerDisbursementImportProcessor` with transaction repo, ledger service, resolver functions
- [x] Wire `LedgerPostingService` to import handler
- [x] Add 3 ledger posting routes: `POST /post-ledger`, `PATCH /skip-ledger`, `GET /ledger-status`

## Phase 5: Selective Ledger Posting (Phase B Endpoints)
**Status: COMPLETE**

- [x] `ledger_posting_service.go` — PostToLedger, SkipLedger, GetLedgerStatus methods
- [x] Handler methods in `import_handler_v2.go` — PostToLedger, SkipLedger, GetLedgerStatus
- [x] `SetLedgerPostingService()` setter for dependency injection

## Phase 6: Documentation
**Status: COMPLETE**

- [x] Progress tracker (this file)
- [x] Implementation guide

## Verification
- [x] `go build ./cmd/...` compiles clean
- [x] `go test ./internal/modules/import/... -short -count=1` all pass
- [x] `go test ./internal/modules/rental/... -short -count=1` all pass
- [x] `go test ./internal/modules/financial/... -short -count=1` all pass
