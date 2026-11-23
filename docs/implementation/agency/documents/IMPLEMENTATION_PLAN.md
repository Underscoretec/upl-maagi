# Contextual Document Generation - Implementation Plan

**Proposal**: Hybrid Event-Driven + On-Demand (Proposal C)
**Reference**: `docs/proposals/agency/templates/contextual-document-generation-proposal.md`
**Branch**: `fix/agency-bugs`
**Start Date**: February 19, 2026

## Overview

Implement contextual document generation that allows agents to generate receipts, invoices, and owner statements from entity context (renter, owner, property). The system supports three trigger paths: on-demand (agent-initiated), event-driven (automatic), and scheduled (batch).

## Architecture

### Core Pattern: DataAssembler + AssemblerRegistry

The existing `DataAssembler` interface and `AssemblerRegistry` (in `internal/modules/documents/application/services/data_assembler.go`) provide the extensibility point. Each new document type gets a dedicated assembler that:

1. Receives an `EntityRef` (e.g., `lease:uuid`, `owner:uuid`)
2. Fetches data from cross-module repositories via direct service injection
3. Returns a `map[string]interface{}` matching Handlebars template variables

### Cross-Module Data Access

Uses **direct service injection** (proven pattern from InvoiceAssembler) with repository interfaces from:
- **Rental**: `LeaseRepository`, `RentPaymentRepository`, `RenterProfileRepository`
- **Owner**: `OwnerRepository`, `FinancialRepository`
- **Property**: `PropertyRepository`

### Entity Reference Formats

| Entity Ref | Assembler | Documents |
|-----------|-----------|-----------|
| `lease:{leaseID}` | LeaseReceiptAssembler | Receipt, Invoice |
| `lease_payment:{paymentID}` | LeaseReceiptAssembler | Receipt |
| `owner:{ownerID}` | OwnerStatementAssembler | Statement |

---

## Phases

### Phase 1: Backend Assemblers (Core)

**Goal**: Enable `POST /api/v1/documents/generate` with `entity_ref` to auto-assemble data from business entities.

#### 1.1 LeaseReceiptAssembler
- **Entity refs**: `lease:{id}` (with `billingMonth` option), `lease_payment:{id}`
- **Data sources**: Lease, RenterProfile, Property, RentPayment
- **Template vars**: Matches `rent_receipt.hbs` / `rent_receipt_stamped.hbs` data contract
- **File**: `internal/modules/documents/application/services/assemblers/lease_receipt_assembler.go`
- **Test**: `internal/modules/documents/application/services/assemblers/lease_receipt_assembler_test.go`

#### 1.2 RentalInvoiceAssembler
- **Entity ref**: `lease:{id}` (with `billingMonth` option)
- **Data sources**: Lease, RenterProfile, Property, RentPayment (arrears calculation)
- **Template vars**: Matches `rental_invoice.hbs` data contract
- **File**: `internal/modules/documents/application/services/assemblers/rental_invoice_assembler.go`
- **Test**: `internal/modules/documents/application/services/assemblers/rental_invoice_assembler_test.go`

#### 1.3 OwnerStatementAssembler
- **Entity ref**: `owner:{id}` (with `period` option)
- **Data sources**: Owner, Property (by owner), Lease (by property), RentPayment, FinancialRepository (expenses)
- **Template vars**: Matches `owner_statement.hbs` data contract
- **File**: `internal/modules/documents/application/services/assemblers/owner_statement_assembler.go`
- **Test**: `internal/modules/documents/application/services/assemblers/owner_statement_assembler_test.go`

#### 1.4 Bootstrap Wiring
- Register all three assemblers in `cmd/api/bootstrap/modules/documents.go`
- Wire cross-module repository dependencies from ServiceRegistry/RepositoryRegistry
- **File**: `cmd/api/bootstrap/modules/documents.go` (modify RegisterRoutes)

#### 1.5 Validation Request Relaxation
- Current `validateGenerateRequest` requires `req.Data != nil`
- When `entity_ref` is provided, data assembly happens after validation
- Allow `nil` data when `entity_ref` is set
- **File**: `internal/modules/documents/application/services/document_generation_service.go`

### Phase 2: Frontend Context Menus + Modal (Future)

> Deferred to separate implementation cycle. Phase 1 delivers the API foundation.

- DocumentGenerationModal component
- useDocumentGeneration composable
- Context menus on RenterDetailView, OwnerDetailView, PropertyDetailView

### Phase 3: Event-Driven Handlers (Future)

> Deferred. Requires Phase 1 assemblers.

- RentPaymentRecordedHandler
- LeaseActivatedHandler
- OverduePaymentHandler
- DocumentAutomationSettings domain entity + migration + API

### Phase 4: Scheduled Batch Generation (Future)

> Deferred. Requires Phase 1 assemblers + Phase 3 automation settings.

- Enhance DocumentScheduleActionHandler for entity-driven batch generation
- Monthly owner statements cron
- Monthly rental invoices cron

---

## Key Design Decisions

1. **Direct injection over gRPC**: Modular monolith pattern, proven by InvoiceAssembler. DataProvider interface abstraction can be added later if modules are extracted.

2. **Assembler per entity type, not per document type**: `LeaseReceiptAssembler` handles both receipt and invoice from `lease:` entity ref. The document type is determined by `document_type` in the request.

3. **Options map for period/month**: The `options` parameter on `AssembleData` carries `billingMonth`, `period`, etc. This avoids changing the interface signature.

4. **Template variable compatibility**: Assembled data maps must match existing Handlebars template variable names exactly. No template changes needed.

5. **Relaxed validation**: When `entity_ref` is provided, `data` can be nil (it will be populated by the assembler). Explicit `data` fields override assembled values.
