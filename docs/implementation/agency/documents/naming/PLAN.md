# Document Naming & Identification - Implementation Plan

**Proposal**: [document-naming-and-identification-proposal.md](../../../../proposals/agency/portal/documents/document-naming-and-identification-proposal.md)
**Created**: 2026-04-05
**Status**: NOT STARTED

---

## Overview

Implement entity-aware document naming, structured metadata, and document lifecycle management. Documents will be identifiable by filename alone (renter code, billing month, property code) without needing to open them.

---

## Phase 1: Fix Year Format & Basic Naming

**Priority**: CRITICAL | **Effort**: 2h

Fix the immediate bug where years are 5 digits (`02026`) and prepare the foundation.

### 1.1 Fix `formatNumber` year padding

**File**: `internal/modules/documents/domain/document.go`

Change:
```go
// Current
func formatNumber(prefix string, year, sequence int) string {
    return formatString("%s-%04d-%05d", prefix, year, sequence)
}

// Fixed
func formatNumber(prefix string, year, sequence int) string {
    return formatString("%s-%04d-%d", prefix, sequence, year)
}
```

**Tests**:
- `TestFormatNumber_YearIs4Digits` — verify `2026` not `02026`
- `TestFormatNumber_SequenceZeroPadded` — verify `0003` not `3`

### 1.2 Add `GenerateDocumentNumberWithContext` method

**File**: `internal/modules/documents/domain/document.go`

New method that accepts entity code and billing period:
```go
func (d *Document) GenerateDocumentNumberWithContext(
    prefix string, entityCode string, billingMonth string, sequence int,
) string
```

**Tests**:
- `TestGenerateDocumentNumberWithContext_MonthlyInvoice` → `INV-R-JJ99Z-04-2026-001`
- `TestGenerateDocumentNumberWithContext_Receipt` → `REC-R-JJ99Z-04-2026-001`
- `TestGenerateDocumentNumberWithContext_WorkOrder` → `WO-S3KS6-APT2B-001`
- `TestGenerateDocumentNumberWithContext_LeaseContract` → `LEASE-R-JJ99Z-001`
- `TestGenerateDocumentNumberWithContext_NoEntityCode_FallsBack` → `INV-0001-2026` (backward compat)

---

## Phase 2: Entity Context Metadata

**Priority**: HIGH | **Effort**: 4h

### 2.1 Add `DocumentEntityContext` struct

**File**: `internal/modules/documents/domain/document.go`

```go
type DocumentEntityContext struct {
    EntityType   string `json:"entity_type"`
    EntityID     string `json:"entity_id"`
    EntityCode   string `json:"entity_code"`
    PropertyName string `json:"property_name,omitempty"`
    PersonName   string `json:"person_name,omitempty"`
    PersonType   string `json:"person_type,omitempty"`
    LeaseNumber  string `json:"lease_number,omitempty"`
    BillingMonth string `json:"billing_month,omitempty"`
}
```

### 2.2 Add `EntityContext` field to `Document`

**File**: `internal/modules/documents/domain/document.go`

```go
EntityContext *DocumentEntityContext `json:"entity_context,omitempty"`
```

**Migration**: `20260405000001_add_entity_context_to_documents.sql`
```sql
ALTER TABLE documents_management.documents
ADD COLUMN IF NOT EXISTS entity_context JSONB;
```

### 2.3 Expose entity context in document list API

**File**: `internal/modules/documents/interfaces/http/document_handler.go`

Ensure `entity_context` is included in the GET /documents response.

**Tests**:
- `TestDocument_EntityContext_SerializesCorrectly`
- `TestDocument_EntityContext_NullWhenNotSet`

---

## Phase 3: Assembler Updates

**Priority**: HIGH | **Effort**: 4h

Update each assembler to populate entity context and return the entity code for naming.

### 3.1 Define `AssemblerResult` return type

**File**: `internal/modules/documents/application/services/data_assembler.go`

Add entity context to the assembler return or extend the interface:
```go
type AssemblerEntityContext struct {
    EntityCode   string
    BillingMonth string // "04-2026" for monthly, "" for non-periodic
    PropertyCode string // For work orders
    UnitLabel    string // For work orders
}
```

### 3.2 Update `RentalInvoiceAssembler`

**File**: `internal/modules/documents/application/services/assemblers/rental_invoice_assembler.go`

- Return `renterCode` as entity code
- Return `billingMonth` from the billing date
- Populate `DocumentEntityContext` with property name, renter name, lease number

**Tests**:
- `TestRentalInvoiceAssembler_ReturnsEntityContext`
- `TestRentalInvoiceAssembler_EntityCode_IsRenterCode`

### 3.3 Update `LeaseReceiptAssembler`

**File**: `internal/modules/documents/application/services/assemblers/lease_receipt_assembler.go`

Same pattern as invoice — return renter code and billing month.

**Tests**:
- `TestLeaseReceiptAssembler_ReturnsEntityContext`

### 3.4 Update `OwnerStatementAssembler`

**File**: `internal/modules/documents/application/services/assemblers/owner_statement_assembler.go`

- Return `ownerCode` as entity code
- Return billing month from statement period

**Tests**:
- `TestOwnerStatementAssembler_ReturnsEntityContext`

### 3.5 Update `DocumentGenerationService`

**File**: `internal/modules/documents/application/services/document_generation_service.go`

After assembler returns, use entity context to:
1. Generate document number with `GenerateDocumentNumberWithContext`
2. Set `EntityContext` on the document
3. Use entity-scoped sequence

**Tests**:
- `TestDocumentGeneration_UsesEntityCodeInFileName`
- `TestDocumentGeneration_SetsEntityContextOnDocument`

---

## Phase 4: Entity-Scoped Sequences

**Priority**: MEDIUM | **Effort**: 3h

### 4.1 Migration: Add columns to `document_sequences`

**File**: `internal/infrastructure/database/migrations/20260405000002_add_entity_scope_to_document_sequences.sql`

```sql
ALTER TABLE documents_management.document_sequences
ADD COLUMN IF NOT EXISTS entity_code VARCHAR(20) DEFAULT '',
ADD COLUMN IF NOT EXISTS period VARCHAR(7) DEFAULT '';

-- Drop old unique constraint and create new one
-- (handle in migration with IF EXISTS checks)
```

### 4.2 Update `GetNextSequence` repository method

**File**: `internal/modules/documents/infrastructure/repositories/document_repository.go`

Change signature to accept entity code and period:
```go
func (r *Repo) GetNextSequence(ctx, tenantID, docType, year, entityCode, period) (int, error)
```

**Tests**:
- `TestGetNextSequence_ScopedByEntityCode` — different entities get independent sequences
- `TestGetNextSequence_ScopedByPeriod` — different months get independent sequences
- `TestGetNextSequence_BackwardCompat_EmptyEntityCode` — works like before when no entity code

---

## Phase 5: Document Lifecycle (Void & Regenerate)

**Priority**: MEDIUM | **Effort**: 3h

### 5.1 Add `Void` method to `Document`

**File**: `internal/modules/documents/domain/document.go`

```go
func (d *Document) Void(reason string) error
```

New status: `StatusVoided = "voided"`

### 5.2 Add void endpoint

**File**: `internal/modules/documents/interfaces/http/document_handler.go`

```
POST /api/v1/documents/:id/void
Body: { "reason": "Replaced by INV-R-JJ99Z-04-2026-002" }
```

### 5.3 Regeneration logic

When generating a document for an entity+period that already exists:
- Mark existing document(s) as voided
- Generate new document with incremented sequence

**Tests**:
- `TestDocument_Void_SetsStatus`
- `TestDocument_Void_RequiresGeneratedStatus`
- `TestRegeneration_VoidsOldDocument`
- `TestRegeneration_IncrementsSequence`

---

## Phase 6: Frontend Updates

**Priority**: HIGH | **Effort**: 3h

### 6.1 Update document display names

The frontend should show the new naming in:
- Lease detail Documents tab
- Document Hub
- Download filenames

### 6.2 Show entity context in Document Hub

Use `entity_context` from the API to show property name, person name columns (ties into Hub Redesign Phase 2).

**Tests**:
- TypeScript compilation (`vue-tsc --noEmit`)
- Verify document names render correctly in lease detail view

---

## Test Strategy

### Unit Tests (Go)

| Area | Tests | File |
|------|-------|------|
| Document number formatting | 6 | `domain/document_test.go` |
| Entity context serialization | 3 | `domain/document_test.go` |
| Assembler entity context | 4 | `assemblers/*_test.go` |
| Sequence scoping | 4 | `repositories/document_repository_test.go` |
| Void lifecycle | 3 | `domain/document_test.go` |
| **Total** | **20** | |

### Integration Tests

| Area | Tests | File |
|------|-------|------|
| Document generation with naming | 3 | `infrastructure/integration_test.go` |
| Sequence isolation | 2 | `infrastructure/integration_test.go` |
| **Total** | **5** | |

### E2E Tests

| Area | Tests | File |
|------|-------|------|
| Invoice filename includes renter code | 1 | `test/e2e/api/` |
| Receipt filename includes billing month | 1 | `test/e2e/api/` |
| **Total** | **2** | |

---

## Dependencies

| Phase | Depends On | Notes |
|-------|-----------|-------|
| Phase 1 | None | Can start immediately |
| Phase 2 | Phase 1 | Needs `GenerateDocumentNumberWithContext` |
| Phase 3 | Phase 2 | Assemblers populate entity context |
| Phase 4 | Phase 3 | Sequences use entity code from assemblers |
| Phase 5 | Phase 2 | Void uses document metadata |
| Phase 6 | Phases 3-4 | Frontend reads new naming and context |

---

## Risks

| Risk | Impact | Mitigation |
|------|--------|-----------|
| Existing documents have old names | LOW | No retroactive rename — old names stay; new naming for new docs only |
| Entity code missing on some entities | MEDIUM | Fallback to global sequence when entity code is empty |
| S3 paths use document number | LOW | S3 path is stored separately from display name |
| Template hardcoded references to `invoiceNumber` | LOW | `invoiceNumber` field still populated from new format |
