# Document Hub Redesign - Implementation Plan

**Design**: [document-hub-redesign.md](./document-hub-redesign.md)
**Created**: 2026-04-05
**Status**: NOT STARTED
**Depends On**: [Document Naming Phase 2-3](../naming/PLAN.md) (entity context metadata)

---

## Overview

Redesign the Document Hub to support bulk operations, entity context columns, filtering, and grouping. The hub currently shows a flat list with no way to identify document owners or perform bulk actions.

---

## Phase 1: Bulk Selection & Delete

**Priority**: HIGH | **Effort**: 5h

### 1.1 Backend: Bulk delete endpoint

**File**: `internal/modules/documents/interfaces/http/document_handler.go`

```
DELETE /api/v1/documents/bulk
Body: { "file_ids": ["uuid1", "uuid2", ...] }
Response: { "success": true, "data": { "deleted": 3, "failed": 0, "errors": [] } }
```

- Validate all file IDs belong to the requesting tenant (security)
- Delete from S3 storage + DB record
- Return partial success if some fail

**Tests**:
- `TestBulkDelete_AllSucceed`
- `TestBulkDelete_SomeFail_ReturnsPartial`
- `TestBulkDelete_CrossTenantRejected`
- `TestBulkDelete_EmptyList_Returns400`

### 1.2 Frontend: Selection state

**File**: `src/features/documents/components/DocumentHub.vue` (or equivalent)

- Add `selectedIds: Set<string>` reactive state
- Checkbox column in table header (select all) and per row
- Selection count display

### 1.3 Frontend: Bulk action bar

**File**: `src/features/documents/components/BulkActionBar.vue` (new)

- Floating bar appears when 1+ documents selected
- Shows count: "3 document(s) sélectionné(s)"
- Actions: [Tout télécharger] [Supprimer (3)]
- Bulk delete confirmation modal with file list

### 1.4 Frontend: Wire bulk delete API

**File**: `src/services/documentService.ts`

- Add `bulkDelete(fileIds: string[]): Promise<BulkDeleteResult>`
- Handle partial success in UI

**Tests**:
- `vue-tsc --noEmit` — TypeScript compiles
- Manual: select 3 docs → delete → verify removed

---

## Phase 2: Entity Context Columns

**Priority**: HIGH | **Effort**: 6h
**Depends On**: [Naming Phase 2-3](../naming/PLAN.md)

### 2.1 Backend: Enrich document list with entity context

**File**: `internal/modules/documents/interfaces/http/document_handler.go`

Add `include=entity_context` query param to `GET /documents`. When set, join/lookup entity data for each document.

Option A (recommended): Read from `entity_context` JSONB column (populated by Naming Phase 3)
Option B (fallback): Parse `related_entity` field and lookup entity names

**Tests**:
- `TestListDocuments_WithEntityContext_ReturnsPropertyAndPersonName`
- `TestListDocuments_WithoutInclude_NoEntityContext`

### 2.2 Frontend: Add columns to Document Hub table

**File**: `src/features/documents/components/DocumentHub.vue`

New columns:
| Column | Source | Display |
|--------|--------|---------|
| Entity | `entity_context.lease_number` or `entity_context.entity_type` | "LSE-...dc" |
| Property / Person | `entity_context.property_name` + `entity_context.person_name` | "Immeuble IMPALA / Ndzie Claudia" |

### 2.3 Frontend: Mobile card layout with entity info

Cards show entity context below the document name.

**Tests**:
- `vue-tsc --noEmit`
- Manual: verify columns appear with correct data

---

## Phase 3: Filtering

**Priority**: MEDIUM | **Effort**: 4h

### 3.1 Backend: Filter query params

**File**: `internal/modules/documents/interfaces/http/document_handler.go`

Add query params to `GET /documents`:
- `document_type` — filter by type (invoice, receipt, statement)
- `entity_type` — filter by entity (lease, owner)
- `from_date` / `to_date` — date range filter

**Tests**:
- `TestListDocuments_FilterByType`
- `TestListDocuments_FilterByDateRange`

### 3.2 Frontend: Filter bar component

**File**: `src/features/documents/components/DocumentFilterBar.vue` (new)

Dropdowns:
- Type: Tous | Factures | Quittances | Relevés | Contrats | Autres
- Date range: From / To pickers
- Search: text search on document name

**Tests**:
- `vue-tsc --noEmit`

---

## Phase 4: Grouping Toggle

**Priority**: LOW | **Effort**: 3h

### 4.1 Frontend: Group by selector

**File**: `src/features/documents/components/DocumentHub.vue`

Toggle between:
- Liste (flat — current behavior)
- Par entité (accordion grouped by lease/owner)
- Par type (grouped by document type)

### 4.2 Frontend: Accordion group component

**File**: `src/features/documents/components/DocumentGroup.vue` (new)

Collapsible section with group header showing entity name and document count.

**Tests**:
- `vue-tsc --noEmit`

---

## Test Strategy

### Backend Tests

| Phase | Tests | Type |
|-------|-------|------|
| 1 | Bulk delete (4 tests) | Unit + Integration |
| 2 | Entity context enrichment (2 tests) | Unit |
| 3 | Filter query params (2 tests) | Unit |
| **Total** | **8** | |

### Frontend Tests

| Phase | Tests | Type |
|-------|-------|------|
| All | TypeScript compilation | `vue-tsc --noEmit` |
| 1 | Bulk selection + delete flow | Manual |
| 2 | Entity columns display | Manual |
| 3 | Filter interactions | Manual |
| 4 | Grouping toggle | Manual |

### E2E Tests

| Phase | Tests | File |
|-------|-------|------|
| 1 | Bulk delete API | `test/e2e/api/` |
| 2 | Document list with entity context | `test/e2e/api/` |

---

## Dependencies

| Phase | Depends On |
|-------|-----------|
| Phase 1 | None — can start immediately |
| Phase 2 | Naming Phase 2-3 (entity context on documents) |
| Phase 3 | Phase 2 (filters use entity_type from context) |
| Phase 4 | Phase 2 (grouping uses entity context) |
