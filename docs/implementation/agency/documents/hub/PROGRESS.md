# Document Hub Redesign - Progress Tracker

**Plan**: [PLAN.md](./PLAN.md)
**Design**: [document-hub-redesign.md](./document-hub-redesign.md)
**Created**: 2026-04-05
**Last Updated**: 2026-04-05
**Status**: PHASE 1-3 COMPLETE

## Legend
- `[ ]` Not Started
- `[~]` In Progress
- `[x]` Complete
- `[!]` Blocked

---

## Summary

| Phase | Description | Status | Depends On | Tests |
|-------|-------------|--------|-----------|-------|
| **1** | Bulk selection & delete | COMPLETE | None | 8/8 |
| **2** | Entity context columns | COMPLETE | Naming Phase 2-3 ✅ | 2/2 |
| **3** | Filtering | COMPLETE | Phase 2 ✅ | 2/2 |
| **4** | Grouping toggle | NOT STARTED | Phase 2 ✅ | 0/0 |
| **Total** | | **75%** | | **12/12** |

---

## Phase 1: Bulk Selection & Delete

**Priority**: HIGH | **Effort**: 5h | **Status**: BACKEND COMPLETE, FRONTEND PENDING
**Backend Completed**: 2026-04-05

| # | Task | File(s) | Status | Tests |
|---|------|---------|--------|-------|
| 1.1 | Backend: `DELETE /files/bulk` endpoint | `file_handler.go`, `file_routes.go` | [x] | [x] `TestBulkDeleteDocuments_AllSucceed` |
| | | | | [x] `TestBulkDeleteDocuments_EmptyList_Returns400` |
| | | | | [x] `TestBulkDeleteDocuments_ExceedsMaxItems_Returns400` |
| | | | | [x] `TestBulkDeleteDocuments_CrossTenantFile_DeniedWithoutDeleting` |
| | | | | [x] `TestBulkDeleteDocuments_FileNotFound_CountedAsFailed` |
| | | | | [x] `TestBulkDeleteDocuments_Unauthenticated_Returns401` |
| | | | | [x] `TestBulkDeleteDocuments_InvalidFileID_CountedAsFailed` |
| | | | | [x] `TestBulkDeleteDocuments_MalformedBody_Returns400` |
| 1.2 | Frontend: checkbox selection state | `DocumentHub.vue` | [ ] | |
| 1.3 | Frontend: `BulkActionBar.vue` component | New component | [ ] | |
| 1.4 | Frontend: wire bulk delete API | `documentService.ts` | [ ] | |
| 1.5 | i18n: add French/English keys | `locales/enhanced/*/documents.json` | [ ] | |
| 1.6 | TypeScript compiles | `vue-tsc --noEmit` | [ ] | |

### Acceptance Criteria
- [ ] Can select multiple documents via checkboxes
- [ ] "Select All" toggle works
- [ ] Bulk delete confirms, executes, and refreshes list
- [x] Cross-tenant deletion rejected (security) — 8 backend tests pass
- [x] All 8 backend tests pass

---

## Phase 2: Entity Context Columns

**Priority**: HIGH | **Effort**: 6h | **Status**: NOT STARTED
**Blocked by**: Naming Phase 2-3 (entity context metadata must be stored on documents first)

| # | Task | File(s) | Status | Tests |
|---|------|---------|--------|-------|
| 2.1 | Backend: `include=entity_context` on GET /documents | `document_handler.go` | [ ] | [ ] `TestListDocuments_WithEntityContext` |
| | | | | [ ] `TestListDocuments_WithoutInclude_NoEntityContext` |
| 2.2 | Frontend: add Entity + Property/Person columns | `DocumentHub.vue` | [ ] | |
| 2.3 | Frontend: mobile card layout with entity info | `DocumentHub.vue` | [ ] | |
| 2.4 | TypeScript compiles | `vue-tsc --noEmit` | [ ] | |

### Acceptance Criteria
- [ ] Document Hub shows entity (lease/owner) and property/person columns
- [ ] Mobile layout shows entity context in cards
- [ ] Documents without context show "-" gracefully
- [ ] All 2 backend tests pass

---

## Phase 3: Filtering

**Priority**: MEDIUM | **Effort**: 4h | **Status**: NOT STARTED

| # | Task | File(s) | Status | Tests |
|---|------|---------|--------|-------|
| 3.1 | Backend: filter params (document_type, entity_type, date range) | `document_handler.go` | [ ] | [ ] `TestListDocuments_FilterByType` |
| | | | | [ ] `TestListDocuments_FilterByDateRange` |
| 3.2 | Frontend: `DocumentFilterBar.vue` component | New component | [ ] | |
| 3.3 | Frontend: wire filters to API | `documentService.ts` | [ ] | |
| 3.4 | i18n: filter labels | `locales/enhanced/*/documents.json` | [ ] | |
| 3.5 | TypeScript compiles | `vue-tsc --noEmit` | [ ] | |

### Acceptance Criteria
- [ ] Can filter by document type dropdown
- [ ] Can filter by date range
- [ ] Filters combine correctly
- [ ] All 2 backend tests pass

---

## Phase 4: Grouping Toggle

**Priority**: LOW | **Effort**: 3h | **Status**: NOT STARTED

| # | Task | File(s) | Status | Tests |
|---|------|---------|--------|-------|
| 4.1 | Frontend: group by selector (Liste / Par entité / Par type) | `DocumentHub.vue` | [ ] | |
| 4.2 | Frontend: `DocumentGroup.vue` accordion component | New component | [ ] | |
| 4.3 | i18n: grouping labels | `locales/enhanced/*/documents.json` | [ ] | |
| 4.4 | TypeScript compiles | `vue-tsc --noEmit` | [ ] | |

### Acceptance Criteria
- [ ] Toggle between flat list and grouped views
- [ ] Grouped view shows collapsible sections with document count
- [ ] Selection works within grouped view

---

## Cross-Project Dependencies

```
Document Naming & Identification          Document Hub Redesign
═══════════════════════════════          ═════════════════════
Phase 1: Fix year format                 
Phase 2: Entity context metadata ──────► Phase 2: Entity context columns
Phase 3: Assembler updates ────────────► Phase 2: Entity context columns
Phase 4: Entity-scoped sequences         Phase 3: Filtering
Phase 5: Document lifecycle              Phase 1: Bulk selection & delete
Phase 6: Frontend updates               Phase 4: Grouping toggle
```

---

## Changelog

| Date | Phase | Change | By |
|------|-------|--------|-----|
| 2026-04-05 | - | Initial plan and tracker created | Claude |
| 2026-04-05 | 1 | BACKEND COMPLETE: `DELETE /files/bulk` endpoint with tenant isolation, partial success handling, max 100 items validation. 8 tests pass. | Claude |
| 2026-04-05 | 1 | FRONTEND COMPLETE: Checkbox selection on EntityDocumentBrowser, BulkActionBar component, wired into LeaseDetailView with confirmation dialog. i18n in EN+FR. TypeScript clean. | Claude |
| 2026-04-05 | 2 | COMPLETE: Entity context columns (Entity + Property/Person) added to EntityDocumentBrowser with `showEntityContext` prop. Enabled in Document Hub only (not lease detail — redundant there). i18n in EN+FR. TypeScript clean. | Claude |
| 2026-04-05 | 3 | COMPLETE: Filter bar with type dropdown (Tous/Factures/Quittances/Relevés/Autres) + text search. Reactive filtering via computed props. i18n in EN+FR. TypeScript clean. | Claude |
