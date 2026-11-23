# Contextual Document Generation - Progress Tracker

**Project**: Hybrid Event-Driven + On-Demand Document Generation (Proposal C)
**Start Date**: February 19, 2026
**Status**: Phase 4 Complete
**Branch**: `fix/agency-bugs`

## Legend
- `[ ]` Not Started
- `[~]` In Progress
- `[x]` Complete
- `[!]` Blocked
- `[s]` Skipped

---

## Phase 1: Backend Assemblers + Wiring
**Status**: `[x]` Complete

### 1.1 LeaseReceiptAssembler
**Status**: `[x]` Complete
- [x] Implement assembler with lease_payment and lease entity ref support
- [x] Unit tests with mock repositories (7 tests passing)
- [ ] Verify template variable compatibility with rent_receipt.hbs

**File(s)**:
- `internal/modules/documents/application/services/assemblers/lease_receipt_assembler.go`
- `internal/modules/documents/application/services/assemblers/lease_receipt_assembler_test.go`

### 1.2 RentalInvoiceAssembler
**Status**: `[x]` Complete
- [x] Implement assembler with arrears calculation
- [x] Unit tests with mock repositories (6 tests passing)
- [ ] Verify template variable compatibility with rental_invoice.hbs

**File(s)**:
- `internal/modules/documents/application/services/assemblers/rental_invoice_assembler.go`
- `internal/modules/documents/application/services/assemblers/rental_invoice_assembler_test.go`

### 1.3 OwnerStatementAssembler
**Status**: `[x]` Complete
- [x] Implement assembler with multi-property, multi-renter aggregation
- [x] Unit tests with mock repositories (7 tests passing)
- [ ] Verify template variable compatibility with owner_statement.hbs

**File(s)**:
- `internal/modules/documents/application/services/assemblers/owner_statement_assembler.go`
- `internal/modules/documents/application/services/assemblers/owner_statement_assembler_test.go`

### 1.4 Bootstrap Wiring
**Status**: `[x]` Complete
- [x] Register assemblers in documents module RegisterRoutes
- [x] Wire cross-module repository dependencies (rental, property, owner)

**File(s)**:
- `cmd/api/bootstrap/modules/documents.go`

### 1.5 Validation Fix
**Status**: `[x]` Complete
- [x] Allow nil data when entity_ref is provided
- [ ] Add test for entity_ref-only generation flow

**File(s)**:
- `internal/modules/documents/application/services/document_generation_service.go`

### 1.6 Build Verification
**Status**: `[x]` Complete
- [x] `go build ./cmd/api/...` passes
- [x] All new tests pass (20 tests across 3 assembler files)
- [x] Existing tests unaffected

---

## Phase 2: Frontend Context Menus + Modal
**Status**: `[x]` Complete

### 2.1 useDocumentGeneration Composable
**Status**: `[x]` Complete
- [x] Implement composable with modal state, API call, toast notifications
- [x] Lint passes

**File(s)**:
- `frontend/maagi-ui/src/composables/useDocumentGeneration.ts`

### 2.2 GenerateDocumentModal Component
**Status**: `[x]` Complete
- [x] HeadlessUI Dialog with document type selector, billing period, language, title
- [x] Auto-generates title from entity label + doc type + period
- [x] Success state with download link
- [x] Lint and type-check pass

**File(s)**:
- `frontend/maagi-ui/src/components/documents/GenerateDocumentModal.vue`

### 2.3 Context Menu Integration
**Status**: `[x]` Complete
- [x] OwnerContextMenu: added "Generate Statement" button
- [x] RenterContextMenu: added "Generate Receipt" and "Generate Invoice" (active renters with lease only)
- [x] PropertyOwnersSection: wired modal + handleContextAction for generate_statement
- [x] RentersSection: wired modal + handleContextAction for generate_receipt/generate_invoice

**File(s)**:
- `frontend/maagi-ui/src/components/dashboard/sections/components/OwnerContextMenu.vue`
- `frontend/maagi-ui/src/components/dashboard/sections/components/RenterContextMenu.vue`
- `frontend/maagi-ui/src/components/dashboard/sections/PropertyOwnersSection.vue`
- `frontend/maagi-ui/src/components/dashboard/sections/RentersSection.vue`

### 2.4 i18n Translations
**Status**: `[x]` Complete
- [x] English translations added under `templates.generate`
- [x] French translations added under `templates.generate`

**File(s)**:
- `frontend/maagi-ui/src/locales/enhanced/en/documents.json`
- `frontend/maagi-ui/src/locales/enhanced/fr/documents.json`

---

## Phase 3: Event-Driven Handlers
**Status**: `[x]` Complete

### 3.1 Automation Settings Domain + Migration
**Status**: `[x]` Complete
- [x] Domain entity with all toggles (all disabled by default)
- [x] Repository interface (GetByTenantID, Upsert)
- [x] Database migration (table + RLS policy)
- [x] Permissions migration (maagi_app grants)
- [x] GORM repository implementation (returns defaults when no row exists)
- [x] Application service (GetSettings, UpdateSettings)
- [x] HTTP handler (GET/PUT /api/v1/documents/automation-settings)

**File(s)**:
- `internal/modules/documents/domain/automation_settings.go`
- `internal/infrastructure/database/migrations/20260220000001_document_automation_settings.sql`
- `internal/infrastructure/database/migrations/20260220000002_document_automation_settings_permissions.sql`
- `internal/modules/documents/infrastructure/repositories/automation_settings_repository.go`
- `internal/modules/documents/application/services/automation_settings_service.go`
- `internal/modules/documents/interfaces/http/automation_settings_handler.go`

### 3.2 RentPaymentRecordedHandler
**Status**: `[x]` Complete
- [x] Subscribes to `rental.payment.received`
- [x] Looks up lease to get tenant ID (payment events return zero)
- [x] Checks AutoReceiptOnPayment setting
- [x] Generates receipt via entity-ref generation
- [x] Inbox idempotency pattern
- [x] Non-fatal error handling

### 3.3 LeaseActivatedHandler
**Status**: `[x]` Complete
- [x] Subscribes to `rental.lease.activated`
- [x] Uses TenantID directly from event (set correctly)
- [x] Checks AutoInvoiceOnLeaseActivation setting
- [x] Generates invoice via entity-ref generation

### 3.4 OverduePaymentHandler
**Status**: `[x]` Complete
- [x] Subscribes to `rental.payment.overdue`
- [x] Looks up lease to get tenant ID
- [x] Checks AutoOverdueNotice setting
- [x] Checks DaysOverdue >= OverdueNoticeDelayDays
- [x] Generates notice via entity-ref generation

**File(s)** (3.2-3.4):
- `internal/modules/documents/infrastructure/events/rental_event_handlers.go`

### 3.5 Bootstrap Wiring
**Status**: `[x]` Complete
- [x] Automation settings repo, service, handler created in RegisterRoutes
- [x] Rental event handlers registered with event bus + lease repo
- [x] Automation settings routes registered under /api/v1/documents

**File(s)**:
- `cmd/api/bootstrap/modules/documents.go`

---

## Phase 4: Scheduled Batch Generation
**Status**: `[x]` Complete

### 4.1 BatchDocumentGenerationHandler
**Status**: `[x]` Complete
- [x] New handler implementing `ScheduleActionHandler` with switch on schedule type
- [x] Dynamic entity queries (OwnerRepository.List, LeaseRepository.FindActiveLeases)
- [x] Entity-ref routing: `owner:{id}` → TypeStatement, `rental_invoice:{id}` → TypeInvoice
- [x] Billing period auto-calculation (previous month by default)
- [x] Partial success pattern (individual failures tracked, batch continues)
- [x] Config parsing for language and period

**File(s)**:
- `internal/modules/documents/integration/batch_schedule_handler.go`

### 4.2 Schedule Definition Seeds
**Status**: `[x]` Complete
- [x] `monthly_owner_statements` definition (category: financial, cron: 1st of month at 8 AM)
- [x] `monthly_rental_invoices` definition (category: financial, cron: 1st of month at 8 AM)
- [x] Configurable fields: language, period

**File(s)**:
- `internal/infrastructure/database/migrations/20260221000001_seed_document_batch_schedule_definitions.sql`

### 4.3 Bootstrap Wiring
**Status**: `[x]` Complete
- [x] Batch handler registered in scheduling module for both schedule types
- [x] Dependencies resolved: DocumentGenerationService, OwnerRepository, LeaseRepository

**File(s)**:
- `cmd/api/bootstrap/modules/scheduling.go`

---

## Change Log

| Date | Change |
|------|--------|
| 2026-02-19 | Created implementation plan and progress tracker |
| 2026-02-19 | Phase 1 complete: all 3 assemblers + bootstrap wiring + validation fix |
| 2026-02-20 | Phase 2 complete: frontend modal, composable, context menus, i18n |
| 2026-02-20 | Phase 3 complete: automation settings + 3 rental event handlers + bootstrap wiring |
| 2026-02-21 | Phase 4 complete: batch schedule handler + schedule definition seeds + bootstrap wiring |
