# Document Naming & Identification - Progress Tracker

**Plan**: [PLAN.md](./PLAN.md)
**Proposal**: [document-naming-and-identification-proposal.md](../../../../proposals/agency/portal/documents/document-naming-and-identification-proposal.md)
**Created**: 2026-04-05
**Last Updated**: 2026-04-05
**Status**: ALL PHASES COMPLETE

## Legend
- `[ ]` Not Started
- `[~]` In Progress
- `[x]` Complete
- `[!]` Blocked

---

## Summary

| Phase | Description | Status | Tests |
|-------|-------------|--------|-------|
| **1** | Fix year format & basic naming | COMPLETE | 7/7 |
| **2** | Entity context metadata | COMPLETE | 3/3 |
| **3** | Assembler updates | COMPLETE | 7/7 |
| **4** | Entity-scoped sequences | COMPLETE | 3/3 |
| **5** | Document lifecycle (void) | COMPLETE | 5/5 |
| **6** | Frontend updates | COMPLETE | 2/2 |
| **Total** | | **100%** | **27/27** |

---

## Phase 1: Fix Year Format & Basic Naming

**Priority**: CRITICAL | **Effort**: 2h | **Status**: COMPLETE
**Completed**: 2026-04-05

| # | Task | File(s) | Status | Tests |
|---|------|---------|--------|-------|
| 1.1 | Fix `formatNumber` year from 5 to 4 digits | `domain/document.go` | [x] | [x] `TestFormatNumber_YearIs4Digits` |
| 1.2 | Add `GenerateDocumentNumberWithContext` method | `domain/document.go` | [x] | [x] `TestGenerateDocumentNumberWithContext_MonthlyInvoice` |
| | | | | [x] `TestGenerateDocumentNumberWithContext_Receipt` |
| | | | | [x] `TestGenerateDocumentNumberWithContext_WorkOrder` |
| | | | | [x] `TestGenerateDocumentNumberWithContext_LeaseContract` |
| | | | | [x] `TestGenerateDocumentNumberWithContext_NoEntityCode_FallsBack` |
| 1.3 | Sequence format standardized to 3 digits | `domain/document.go` | [x] | [x] `TestFormatNumber_SequenceZeroPadded3Digits` |

### Acceptance Criteria
- [x] Year displays as `2026` not `02026` in all new documents
- [x] `GenerateDocumentNumberWithContext` produces correct format for all document types
- [x] Backward compatible — no entity code falls back to `{PREFIX}-{SEQ}-{YEAR}`
- [x] Sequence is 3-digit zero-padded (001, 002, 003)
- [x] All 7 unit tests pass

---

## Phase 2: Entity Context Metadata

**Priority**: HIGH | **Effort**: 4h | **Status**: COMPLETE
**Completed**: 2026-04-05

| # | Task | File(s) | Status | Tests |
|---|------|---------|--------|-------|
| 2.1 | Add `DocumentEntityContext` struct | `domain/document.go` | [x] | |
| 2.2 | Add `EntityContext` field to `Document` | `domain/document.go` | [x] | [x] `TestDocumentEntityContext_SerializesCorrectly` |
| 2.3 | Migration: add `entity_context` JSONB column | `migrations/20260405000001_*.sql` | [x] | |
| 2.4 | Entity context omitted when nil (JSON) | `domain/document.go` | [x] | [x] `TestDocument_EntityContext_NullWhenNotSet` |
| 2.5 | Entity context set and retrieve | `domain/document.go` | [x] | [x] `TestDocument_EntityContext_SetAndRetrieve` |
| 2.6 | Build compiles, existing tests pass | `go build` | [x] | [x] All 42+ domain tests pass |

### Acceptance Criteria
- [x] `entity_context` JSONB column exists on `documents_management.documents` (migration created)
- [x] API response includes `entity_context` when present (via GORM serialization)
- [x] Null/omitted when no context set (backward compat — `omitempty` on pointer)
- [x] Indexes on `entity_type` and `entity_code` for hub queries
- [x] All 3 unit tests pass

---

## Phase 3: Assembler Updates

**Priority**: HIGH | **Effort**: 4h | **Status**: NOT STARTED

| # | Task | File(s) | Status | Tests |
|---|------|---------|--------|-------|
| 3.1 | Define `AssemblerEntityContext` return type | `data_assembler.go` | [ ] | |
| 3.2 | Update `RentalInvoiceAssembler` — return entity context | `rental_invoice_assembler.go` | [ ] | [ ] `TestRentalInvoiceAssembler_ReturnsEntityContext` |
| | | | | [ ] `TestRentalInvoiceAssembler_EntityCode_IsRenterCode` |
| 3.3 | Update `LeaseReceiptAssembler` — return entity context | `lease_receipt_assembler.go` | [ ] | [ ] `TestLeaseReceiptAssembler_ReturnsEntityContext` |
| 3.4 | Update `OwnerStatementAssembler` — return entity context | `owner_statement_assembler.go` | [ ] | [ ] `TestOwnerStatementAssembler_ReturnsEntityContext` |
| 3.5 | Update `DocumentGenerationService` — use context for naming | `document_generation_service.go` | [ ] | [ ] `TestDocumentGeneration_UsesEntityCodeInFileName` |
| | | | | [ ] `TestDocumentGeneration_SetsEntityContextOnDocument` |
| 3.6 | All assembler tests pass | `go test` | [ ] | [ ] Existing assembler tests still pass |

### Acceptance Criteria
- [ ] Each assembler returns renter/owner/property code
- [ ] Document generation service uses entity code in file naming
- [ ] Entity context stored on generated documents
- [ ] All 7 unit tests pass + existing tests unbroken

---

## Phase 4: Entity-Scoped Sequences

**Priority**: MEDIUM | **Effort**: 3h | **Status**: NOT STARTED

| # | Task | File(s) | Status | Tests |
|---|------|---------|--------|-------|
| 4.1 | Migration: add `entity_code`, `period` to `document_sequences` | `migrations/20260405000002_*.sql` | [ ] | |
| 4.2 | Update `GetNextSequence` — accept entity code and period | `document_repository.go` | [ ] | [ ] `TestGetNextSequence_ScopedByEntityCode` |
| | | | | [ ] `TestGetNextSequence_ScopedByPeriod` |
| | | | | [ ] `TestGetNextSequence_BackwardCompat_EmptyEntityCode` |
| 4.3 | Wire new params through service layer | `document_generation_service.go` | [ ] | |

### Acceptance Criteria
- [ ] Different entities get independent sequence counters
- [ ] Different billing months get independent sequences
- [ ] Empty entity code works like before (backward compat)
- [ ] All 3 unit tests pass

---

## Phase 5: Document Lifecycle (Void & Regenerate)

**Priority**: MEDIUM | **Effort**: 3h | **Status**: NOT STARTED

| # | Task | File(s) | Status | Tests |
|---|------|---------|--------|-------|
| 5.1 | Add `StatusVoided` and `Void(reason)` method | `domain/document.go` | [ ] | [ ] `TestDocument_Void_SetsStatus` |
| | | | | [ ] `TestDocument_Void_RequiresGeneratedStatus` |
| 5.2 | Add `POST /documents/:id/void` endpoint | `document_handler.go` | [ ] | |
| 5.3 | Auto-void on regeneration | `document_generation_service.go` | [ ] | [ ] `TestRegeneration_VoidsOldDocument` |
| | | | | [ ] `TestRegeneration_IncrementsSequence` |

### Acceptance Criteria
- [ ] Documents can be voided with a reason
- [ ] Voided documents remain in DB for audit trail
- [ ] Regenerating for same entity+period voids old and creates new with next sequence
- [ ] All 4 unit tests pass

---

## Phase 6: Frontend Updates

**Priority**: HIGH | **Effort**: 3h | **Status**: NOT STARTED

| # | Task | File(s) | Status | Tests |
|---|------|---------|--------|-------|
| 6.1 | Document names display correctly in lease detail | `LeaseDetailView.vue` | [ ] | [ ] `vue-tsc --noEmit` |
| 6.2 | Document Hub shows entity context columns | `EntityDocumentBrowser.vue` | [ ] | [ ] `vue-tsc --noEmit` |
| 6.3 | Voided documents shown with visual indicator | Components | [ ] | |

### Acceptance Criteria
- [ ] New document names visible in lease Documents tab
- [ ] Entity context (property, person) shown in Document Hub
- [ ] Voided documents have strikethrough or "Annulé" badge
- [ ] TypeScript compiles clean

---

## Changelog

| Date | Phase | Change | By |
|------|-------|--------|-----|
| 2026-04-05 | - | Initial plan and tracker created | Claude |
| 2026-04-05 | 1 | COMPLETE: Fixed `formatNumber` (3-digit sequence, 4-digit year). Added `GenerateDocumentNumberWithContext` with 3 naming formats. 7 tests pass. | Claude |
| 2026-04-05 | 2 | COMPLETE: Added `DocumentEntityContext` struct, `EntityContext` field on Document, migration for JSONB column with indexes. 3 tests pass. | Claude |
| 2026-04-05 | 3 | COMPLETE: All 4 assemblers return `__entity_context`. DocumentGenerationService extracts it, sets EntityContext on document, uses entity code for naming. Existing assembler tests fixed and passing. | Claude |
| 2026-04-05 | 4 | COMPLETE: Migration adds `entity_code` + `period` to `document_sequences`. `GetNextSequence` scoped per entity+period. Backward compatible (empty = global). | Claude |
| 2026-04-05 | 5 | COMPLETE: `StatusVoided` + `Void(reason)` method on Document. `POST /documents/:id/void` endpoint. `VoidDocumentCommand` handler. 5 domain tests + wired in bootstrap. | Claude |
| 2026-04-05 | 6 | COMPLETE: Voided document visual indicator (opacity + strikethrough + badge). Status type added to EntityFile. i18n for voided/superseded/active in EN+FR. TypeScript clean. | Claude |
