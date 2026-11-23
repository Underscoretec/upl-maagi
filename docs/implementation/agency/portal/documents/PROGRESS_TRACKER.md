# Entity Document Browser - Progress Tracker

**Project**: Entity Document Browser & Pre-Signed Download
**Proposal**: `docs/proposals/agency/portal/documents/entity-document-browser-proposal.md`
**Start Date**: February 16, 2026
**Status**: In Progress
**Branch**: `fix/agency-bugs`

---

## Legend

- `[ ]` Not Started
- `[~]` In Progress
- `[x]` Complete
- `[!]` Blocked
- `[s]` Skipped

---

## Phase 1: Backend Fix + Frontend API Service

**Status**: `[x]` Complete

### Step 1.1 — Extend DocumentFileService interface

**Status**: `[x]` Complete

- [x] Add `SaveUploadedFileWithEntity()` to `DocumentFileService` interface
- [x] Add `mapCategoryToFileCategory()` helper for manifest category → FileCategory mapping
- [x] Update `ProcessRecord()` to call `SaveUploadedFileWithEntity()` with resolved entity metadata
- [x] Verify existing `SaveUploadedFile()` still works for backward compatibility

**Files**:
- `internal/modules/import/infrastructure/processors/document_import_processor.go`

---

### Step 1.2 — Implement adapter method

**Status**: `[x]` Complete

- [x] Add `SaveUploadedFileWithEntity()` on `fileServiceAdapter`
- [x] Set `EntityType`, `EntityID`, and `Category` on `UploadFileRequest`
- [x] Verify `go build ./cmd/api/...` passes

**Files**:
- `cmd/api/bootstrap/modules/import.go`

---

### Step 1.3 — Backend tests

**Status**: `[x]` Complete

- [x] Add `SaveUploadedFileWithEntity()` to mock `mockDocumentFileService` in processor tests
- [x] Add test: entity metadata is passed through to file service on upload
- [x] Add test: category mapping covers all 15 manifest values (including case-insensitive)
- [x] Add test: empty/unknown category defaults to `other`
- [x] Add test: backward compat — CSV imports still use `SaveUploadedFile()`
- [x] Run `go test ./internal/modules/import/... -count=1 -short` — all pass
- [x] Run `go vet ./internal/modules/import/...` — clean (pre-existing LegacyCombo issue excluded)

**Files**:
- `internal/modules/import/infrastructure/processors/document_import_processor_test.go`

---

### Step 1.4 — Frontend API service

**Status**: `[x]` Complete

- [x] Create `entityFileApi.ts` with `DocumentEntityType` and `FileCategory` types
- [x] Implement `getFilesByEntity()` → `GET /api/v1/files/entity/{type}/{id}`
- [x] Implement `getDownloadUrl()` → `GET /api/v1/files/{id}/url?expiry={min}`
- [x] Implement `getFileMetadata()` → `GET /api/v1/files/{id}`
- [x] Implement `deleteFile()` → `DELETE /api/v1/files/{id}`

**Files**:
- `frontend/maagi-ui/src/services/entityFileApi.ts`

---

### Step 1.5 — Frontend API service tests

**Status**: `[x]` Complete

- [x] Create unit test for `entityFileApi`
- [x] Test: `getFilesByEntity` calls correct endpoint with entity type and ID
- [x] Test: `getDownloadUrl` calls correct endpoint with default and custom expiry
- [x] Test: `getFileMetadata` calls correct endpoint
- [x] Test: `deleteFile` calls correct endpoint
- [x] Test: error handling for API failures (3 error tests)
- [x] Run `npm run test:unit -- entityFileApi` — all 9 tests pass

**Files**:
- `frontend/maagi-ui/src/services/__tests__/entityFileApi.spec.ts`

---

### Step 1.6 — Build verification (Phase 1)

**Status**: `[x]` Complete

- [x] `go build ./cmd/api/...` — passes
- [x] `go vet ./cmd/api/...` — clean
- [x] `go test ./internal/modules/import/infrastructure/processors/... -run TestDocument|TestMapCategory` — all pass
- [x] `cd frontend/maagi-ui && npm run type-check` — no new errors (pre-existing in unrelated files)
- [x] `cd frontend/maagi-ui && npm run build` — passes

---

## Phase 2: Entity Document Browser Component

**Status**: `[x]` Complete

### Step 2.1 — i18n translations (EN + FR)

**Status**: `[x]` Complete

- [x] Create `en/documents.json` with all `browser.*` keys
- [x] Create `fr/documents.json` — French mirror of all keys
- [x] Auto-discovered by glob-based i18n loader (no manual registration needed)

**Files**:
- `frontend/maagi-ui/src/locales/enhanced/en/documents.json`
- `frontend/maagi-ui/src/locales/enhanced/fr/documents.json`

---

### Step 2.2 — useEntityDocuments composable

**Status**: `[x]` Complete

- [x] Created composable with reactive state: `files`, `isLoading`, `error`, `selectedCategory`, `sortBy`, `sortDirection`
- [x] Implemented `fetchFiles()`, `filteredFiles`, `downloadFile()`, `deleteFile()`, `getFileIcon()`, `formatFileSize()`, `toggleSort()`

**Files**:
- `frontend/maagi-ui/src/features/documents/composables/useEntityDocuments.ts`

---

### Step 2.3 — useEntityDocuments tests

**Status**: `[x]` Complete

- [x] 11 tests covering: fetchFiles, isLoading, error handling, filteredFiles, downloadFile, deleteFile, getFileIcon (4 types), formatFileSize
- [x] All 11 tests pass

**Files**:
- `frontend/maagi-ui/src/features/documents/composables/__tests__/useEntityDocuments.spec.ts`

---

### Step 2.4 — EntityDocumentBrowser component

**Status**: `[x]` Complete

- [x] Props: `entityType`, `entityId`, `title?`, `showDelete?`, `emptyMessage?`
- [x] Desktop table + mobile card layout (responsive)
- [x] Category filter, sort controls, download/preview/delete actions
- [x] Loading/error/empty states, delete confirmation dialog, ARIA labels

**Files**:
- `frontend/maagi-ui/src/features/documents/components/EntityDocumentBrowser.vue`

---

### Step 2.5 — FilePreviewModal component

**Status**: `[x]` Complete

- [x] PDF preview (iframe), image preview (img), unsupported type fallback
- [x] Escape key close, auto-refresh URL after 50 minutes, loading state

**Files**:
- `frontend/maagi-ui/src/features/documents/components/FilePreviewModal.vue`

---

### Step 2.6 — Component tests

**Status**: `[x]` Complete

- [x] 8 EntityDocumentBrowser tests: file list rendering, empty/loading/error states, retry, showDelete, category filter
- [x] All 28 tests pass across 3 test files

**Files**:
- `frontend/maagi-ui/src/features/documents/components/__tests__/EntityDocumentBrowser.spec.ts`

---

### Step 2.7 — Build verification (Phase 2)

**Status**: `[x]` Complete

- [x] `npm run build` — passes
- [x] All 28 tests pass (9 API + 11 composable + 8 component)

---

## Phase 3: Integration into Entity Views

**Status**: `[x]` Complete

### Tier 1 — Core Entities

#### Step 3.1 — Property detail

**Status**: `[x]` Complete

- [x] Add `<EntityDocumentBrowser entity-type="property" :entity-id="property.id" />` to PropertyDetailView
- [x] Existing `PropertyDocumentsTab` component updated to use `EntityDocumentBrowser`
- [x] Renders in the existing Documents tab

**File**: `frontend/maagi-ui/src/features/properties/components/tabs/PropertyDocumentsTab.vue`

---

#### Step 3.2 — Owner detail

**Status**: `[x]` Complete

- [x] Add `<EntityDocumentBrowser entity-type="owner" :entity-id="ownerId" />`
- [x] Added as new "Documents" tab alongside Overview and Properties tabs

**File**: `frontend/maagi-ui/src/features/owners/views/OwnerDetailView.vue`

---

#### Step 3.3 — Renter detail

**Status**: `[x]` Complete

- [x] Add `<EntityDocumentBrowser entity-type="renter" :entity-id="renter.id" />`
- [x] Added as card section between Lease Information and Portal Access

**File**: `frontend/maagi-ui/src/features/renters/views/RenterDetailView.vue`

---

#### Step 3.4 — Lease detail

**Status**: `[x]` Complete

- [x] Add `<EntityDocumentBrowser entity-type="lease" :entity-id="currentLease.id" />`
- [x] Replaced "Coming Soon" placeholder in existing Documents tab

**File**: `frontend/maagi-ui/src/features/leases/views/LeaseDetailView.vue`

---

### Tier 2 — Operational Entities

#### Step 3.5 — Maintenance request detail

**Status**: `[x]` Complete

- [x] Add `<EntityDocumentBrowser entity-type="maintenance_request" :entity-id="selectedRequest.id" />`
- [x] Added as section in main content area before Images/Attachments

**File**: `frontend/maagi-ui/src/features/maintenance/views/MaintenanceRequestDetailView.vue`

---

#### Step 3.6 — Engagement detail

**Status**: `[x]` Complete

- [x] Add `<EntityDocumentBrowser entity-type="engagement" :entity-id="currentEngagement.id" />`
- [x] Added as section below the detail content

**File**: `frontend/maagi-ui/src/features/engagements/views/EngagementDetailView.vue`

---

#### Step 3.7 — Prospect detail

**Status**: `[x]` Complete

- [x] Add `<EntityDocumentBrowser entity-type="prospect" :entity-id="prospectId" />`
- [x] Added as info-section card below Status History

**File**: `frontend/maagi-ui/src/features/prospects/views/ProspectDetailView.vue`

---

#### Step 3.8 — Account / Invoice detail

**Status**: `[x]` Complete

- [x] Add `<EntityDocumentBrowser entity-type="invoice" :entity-id="accountId" />`
- [x] Added below the ledger timeline

**File**: `frontend/maagi-ui/src/features/financial/views/AccountDetailView.vue`

---

### Tier 3 — Tax & Compliance Entities

#### Step 3.9 — Tax declaration detail

**Status**: `[x]` Complete

- [x] Add `<EntityDocumentBrowser entity-type="tax_declaration" :entity-id="declaration.id" />`
- [x] Added below Payment History section

**File**: `frontend/maagi-ui/src/features/property-tax/views/TaxDeclarationDetailView.vue`

---

#### Step 3.10 — Tax notice detail

**Status**: `[x]` Complete

- [x] Add `<EntityDocumentBrowser entity-type="tax_notice" :entity-id="notice.id" />`
- [x] Added in left column after Payment History

**File**: `frontend/maagi-ui/src/features/property-tax/views/TaxNoticeDetailView.vue`

---

### Tier 4 — Administrative Entities

#### Step 3.11 — Tenant detail

**Status**: `[x]` Complete

- [x] Add `<EntityDocumentBrowser entity-type="tenant" :entity-id="tenant.id" />`
- [x] Added as new "Documents" tab alongside existing tabs

**File**: `frontend/maagi-ui/src/features/tenants/views/TenantDetailView.vue`

---

#### Step 3.12 — User detail

**Status**: `[x]` Complete

- [x] Add `<EntityDocumentBrowser entity-type="user" :entity-id="user.id" />`
- [x] Added as section before Recent Activity

**File**: `frontend/maagi-ui/src/features/users/views/UserDetailView.vue`

---

### Step 3.13 — Build verification (Phase 3)

**Status**: `[x]` Complete

- [x] `cd frontend/maagi-ui && npm run type-check` — pre-existing errors only (no new errors from our changes)
- [x] `cd frontend/maagi-ui && npm run build` (vite build) — passes
- [x] Document-related tests: 28/28 pass (9 API + 11 composable + 8 component)

---

## Final Verification

**Status**: `[x]` Complete

- [x] Backend import tests: `go test ./internal/modules/import/... -run TestDocument|TestMapCategory` — all pass
- [x] Frontend vite build: passes
- [x] Frontend document tests: 28/28 pass
- [ ] Manual E2E: import ZIP → browse entity documents → download via pre-signed URL
