# Entity Document Browser & Pre-Signed Download

**Date**: 2026-02-16
**Author**: Technical Architecture Team
**Status**: Proposal for Review
**Prerequisites**: ZIP Document Import (completed), Files Module (completed)

---

## Problem Statement

The ZIP document import feature uploads documents to S3 and links them to entities via manifest metadata. However, there is currently no way for users to **browse, view, or download** these documents per entity. Users need an entity-scoped document browser that lists associated files and provides one-click download via S3 pre-signed URLs.

Additionally, there is a **critical gap**: the document import processor uploads files via `SaveUploadedFile` but does **not** set `entity_type` / `entity_id` on the file record in the `files.files` table. The entity association is captured in import job result metadata but never persisted to the file record. This must be fixed for the `GET /api/v1/files/entity/{entity_type}/{entity_id}` endpoint to return imported documents.

---

## What Already Exists

### Backend (Ready)

| Capability | Status | Location |
|---|---|---|
| Pre-signed URL generation (S3 + MinIO) | Done | `FileService.GetFileURL(fileID, expiry)` |
| File-to-entity association model | Done | `files.files.entity_type` + `entity_id` columns |
| List files by entity endpoint | Done | `GET /api/v1/files/entity/{entity_type}/{entity_id}` |
| Get file metadata endpoint | Done | `GET /api/v1/files/{id}` |
| Get pre-signed URL endpoint | Done | `GET /api/v1/files/{id}/url?expiry=60` |
| File download/redirect endpoint | Done | `GET /api/v1/files/{id}/download` |
| RLS tenant isolation on files | Done | `tenant_isolation_files` policy |
| Composite index for entity queries | Done | `idx_files_tenant_entity (tenant_id, entity_type, entity_id)` |

### Frontend (Partial)

| Capability | Status | Location |
|---|---|---|
| Property document manager | Exists (mock data) | `PropertyDocumentManager.vue` |
| Document preview modal | Exists (mock data) | `DocumentPreviewModal.vue` |
| Document edit modal | Exists (mock data) | `DocumentEditModal.vue` |
| Document service (API client) | Exists (property-scoped, mocks) | `documentService.ts` |

---

## Scope

### Phase 1: Backend Fix + Generic API Service (Small)

Fix the entity linkage gap and create a reusable frontend API service.

### Phase 2: Entity Document Browser Component (Medium)

Build a generic, reusable `EntityDocumentBrowser.vue` component that can be embedded in any entity detail view.

### Phase 3: Integration into Entity Views (Small per entity)

Add the document browser tab/section to all entity detail views.

---

## Phase 1: Backend Fix + API Service

### 1.1 Fix Document Import Entity Linkage

**Problem**: `DocumentImportProcessor.ProcessRecord` calls `SaveUploadedFile(ctx, reader, name, contentType, tenantID)` which goes through `fileServiceAdapter` using `FileCategoryOther` with **no entity association**.

**Solution**: Extend `DocumentFileService` interface to accept entity metadata.

**File**: `internal/modules/import/infrastructure/processors/document_import_processor.go`

```go
// DocumentFileService - extended interface
type DocumentFileService interface {
    SaveUploadedFile(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID) (string, error)
    SaveUploadedFileWithEntity(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID, entityType string, entityID domain.ID, category string) (string, error)
}
```

The processor's `ProcessRecord` method changes from `SaveUploadedFile` to `SaveUploadedFileWithEntity`, passing the resolved `entityType`, `resolvedEntityID`, and `category` from the manifest row. The adapter in `cmd/api/bootstrap/modules/import.go` implements this by setting `EntityType`, `EntityID`, and `Category` on the `UploadFileRequest`.

**Category mapping** (manifest `category` value to `FileCategory`):

The Files module defines 14 file categories. The manifest's optional `category` field maps to these:

| Manifest Value | FileCategory Constant | Description |
|---|---|---|
| `contract` | `contract_document` | Contracts and agreements |
| `invoice` / `financial` | `financial_document` | Invoices, receipts, financial statements |
| `lease` | `lease_document` | Lease agreements and amendments |
| `legal` | `legal_document` | Legal notices, court documents |
| `photo` / `image` | `property_image` | Property photos |
| `inspection` | `property_inspection` | Inspection reports |
| `maintenance` | `maintenance_photo` | Maintenance request photos/evidence |
| `tenant` | `tenant_document` | Tenant identification, references |
| `owner` | `owner_document` | Owner identification, tax forms |
| `marketing` | `marketing_material` | Listings, brochures |
| `user` / `avatar` | `user_document` | User-related documents |
| (empty or unknown) | `other` | Default fallback |

**Entity type normalization** (manifest `entity_type` to files `entity_type`):

All entity types in the system are valid values for `entity_type`. The entity resolver registry resolves identifiers (UUID, email, code) to UUIDs. Currently registered resolvers: `owner` (by email/code/UUID), `renter` (by email/UUID). All other entity types fall through to the UUID-only resolver.

| Manifest Value | Files entity_type | Resolver | Detail View |
|---|---|---|---|
| `property` | `property` | UUID | `PropertyDetailView.vue` |
| `owner` | `owner` | email / code / UUID | `OwnerDetailView.vue` |
| `renter` | `renter` | email / UUID | `RenterDetailView.vue` |
| `lease` | `lease` | UUID | `LeaseDetailView.vue` |
| `unit` | `unit` | UUID | (within PropertyDetailView) |
| `engagement` | `engagement` | UUID | `EngagementDetailView.vue` |
| `prospect` | `prospect` | UUID | `ProspectDetailView.vue` |
| `maintenance_request` | `maintenance_request` | UUID | `MaintenanceRequestDetailView.vue` |
| `invoice` | `invoice` | UUID | (within AccountDetailView) |
| `tax_declaration` | `tax_declaration` | UUID | `TaxDeclarationDetailView.vue` |
| `tax_notice` | `tax_notice` | UUID | `TaxNoticeDetailView.vue` |
| `tenant` | `tenant` | UUID | `TenantDetailView.vue` |
| `user` | `user` | UUID | `UserDetailView.vue` |

### 1.2 Frontend API Service

**File**: `frontend/maagi-ui/src/services/entityFileApi.ts`

A generic, entity-agnostic file API service wrapping the existing backend endpoints:

```typescript
/** All entity types that can have documents attached */
export type DocumentEntityType =
  | 'property' | 'unit' | 'owner' | 'renter' | 'lease'
  | 'engagement' | 'prospect' | 'maintenance_request'
  | 'invoice' | 'tax_declaration' | 'tax_notice'
  | 'tenant' | 'user'

/** All file categories from the Files module */
export type FileCategory =
  | 'property_image' | 'property_document' | 'user_avatar' | 'user_document'
  | 'contract_document' | 'financial_document' | 'maintenance_photo'
  | 'legal_document' | 'tenant_document' | 'owner_document'
  | 'property_inspection' | 'lease_document' | 'marketing_material' | 'other'

export interface EntityFile {
  id: string
  original_name: string
  file_name: string
  file_size: number
  mime_type: string
  file_type: string                        // image, document, video, audio, other
  file_category: FileCategory
  entity_type: DocumentEntityType | null
  entity_id: string | null
  is_public: boolean
  security_classification: string
  uploaded_by: string
  uploaded_at: string
  last_accessed_at: string | null
  thumbnail_url: string | null
}

export const entityFileApi = {
  /** List all files for an entity */
  getFilesByEntity(entityType: DocumentEntityType, entityId: string): Promise<EntityFile[]>

  /** Get a pre-signed download URL (default 60 min expiry) */
  getDownloadUrl(fileId: string, expiryMinutes?: number): Promise<string>

  /** Get file metadata */
  getFileMetadata(fileId: string): Promise<EntityFile>

  /** Delete a file */
  deleteFile(fileId: string): Promise<void>
}
```

This calls the existing backend endpoints:
- `GET /api/v1/files/entity/{entity_type}/{entity_id}`
- `GET /api/v1/files/{id}/url?expiry={minutes}`
- `GET /api/v1/files/{id}`
- `DELETE /api/v1/files/{id}`

---

## Phase 2: Entity Document Browser Component

### 2.1 Component: `EntityDocumentBrowser.vue`

A reusable component that accepts `entityType` and `entityId` props and renders a document list with download actions.

**Props**:

```typescript
type EntityType =
  | 'property' | 'unit' | 'owner' | 'renter' | 'lease'
  | 'engagement' | 'prospect' | 'maintenance_request'
  | 'invoice' | 'tax_declaration' | 'tax_notice'
  | 'tenant' | 'user'

interface Props {
  entityType: EntityType    // Any supported entity type
  entityId: string          // UUID of the entity
  title?: string            // Optional section title override
  showUpload?: boolean      // Show upload button (default: false, import-only for now)
  showDelete?: boolean      // Show delete action (default: true for admins)
  emptyMessage?: string     // Custom empty state message
}
```

**Features**:

| Feature | Description |
|---|---|
| File list table | Name, type, size, category, uploaded date, actions |
| Category filter | Dropdown to filter by file category |
| Sort controls | Sort by name, date, size |
| Download button | Fetches pre-signed URL, opens in new tab or triggers download |
| Preview (images/PDFs) | Inline preview modal for supported types |
| File type icons | Visual icons per MIME type (PDF, image, Word, etc.) |
| Empty state | Friendly message when no documents exist |
| Loading skeleton | Skeleton loader during API fetch |
| Error state | Retry button on API failure |
| Responsive | Card layout on mobile, table on desktop |

**Layout**:

```
+------------------------------------------------------------------+
| Documents (5)                              [Filter: All types v]  |
+------------------------------------------------------------------+
| Icon | Name                  | Category | Size   | Date   | Actions |
|------|-----------------------|----------|--------|--------|---------|
| PDF  | lease_agreement.pdf   | Lease    | 2.1 MB | Feb 16 | [DL][P] |
| PDF  | invoice_001.pdf       | Invoice  | 845 KB | Feb 16 | [DL][P] |
| JPG  | property_photo.jpg    | Photo    | 3.4 MB | Feb 16 | [DL][P] |
| DOC  | contract_renewal.docx | Contract | 156 KB | Feb 16 | [DL][P] |
| PDF  | inspection_report.pdf | Inspect. | 1.2 MB | Feb 16 | [DL][P] |
+------------------------------------------------------------------+
|              Showing 5 of 5 documents                            |
+------------------------------------------------------------------+

[DL] = Download (pre-signed URL)  [P] = Preview modal
```

### 2.2 Component: `FilePreviewModal.vue`

Reuse/extend the existing `DocumentPreviewModal.vue` pattern:

- **PDFs**: Embed via `<iframe>` with pre-signed URL
- **Images**: `<img>` tag with pre-signed URL
- **Other files**: Show metadata + download button (no inline preview)
- **Expiry handling**: If pre-signed URL expires during viewing, auto-refresh

### 2.3 Composable: `useEntityDocuments`

```typescript
export function useEntityDocuments(entityType: string, entityId: string) {
  const files = ref<EntityFile[]>([])
  const isLoading = ref(false)
  const error = ref<string | null>(null)
  const selectedCategory = ref<string | null>(null)

  const filteredFiles = computed(() => { /* filter by category */ })

  async function fetchFiles(): Promise<void>
  async function downloadFile(fileId: string): Promise<void>
  async function deleteFile(fileId: string): Promise<void>
  function getFileIcon(mimeType: string): Component

  return { files, isLoading, error, filteredFiles, selectedCategory,
           fetchFiles, downloadFile, deleteFile, getFileIcon }
}
```

### 2.4 i18n Keys

**English** (`src/locales/enhanced/en/documents.json`):

```json
{
  "browser": {
    "title": "Documents",
    "titleWithCount": "Documents ({count})",
    "empty": "No documents found for this {entityType}.",
    "emptyAfterImport": "Import documents using the Bulk Import wizard to see them here.",
    "loading": "Loading documents...",
    "error": "Failed to load documents. Please try again.",
    "retry": "Retry",
    "filter": {
      "all": "All types",
      "property_image": "Property Photos",
      "property_document": "Property Documents",
      "contract_document": "Contracts",
      "financial_document": "Financial",
      "lease_document": "Lease Documents",
      "legal_document": "Legal",
      "maintenance_photo": "Maintenance Photos",
      "tenant_document": "Tenant Documents",
      "owner_document": "Owner Documents",
      "property_inspection": "Inspections",
      "marketing_material": "Marketing",
      "user_document": "User Documents",
      "other": "Other"
    },
    "columns": {
      "name": "Name",
      "category": "Category",
      "size": "Size",
      "uploadedAt": "Uploaded",
      "actions": "Actions"
    },
    "actions": {
      "download": "Download",
      "preview": "Preview",
      "delete": "Delete",
      "confirmDelete": "Are you sure you want to delete this document?"
    },
    "preview": {
      "title": "Document Preview",
      "unsupported": "Preview not available for this file type.",
      "downloadInstead": "Download to view"
    }
  }
}
```

**French** (`src/locales/enhanced/fr/documents.json`): Mirror with French translations.

---

## Phase 3: Integration into Entity Views

Embed `<EntityDocumentBrowser>` as a tab or section in each entity's detail view. Each integration is a single component drop-in with 2 props. The component handles all data fetching, filtering, and download logic internally.

### Tier 1 — Core Entities (Primary document targets)

These are the entities most likely to have documents attached via bulk import or direct upload.

| # | Entity | View File | Usage |
|---|---|---|---|
| 3.1 | Property | `src/features/properties/views/PropertyDetailView.vue` | Deeds, photos, floor plans, inspections |
| 3.2 | Owner | `src/features/owners/views/OwnerDetailView.vue` | ID documents, tax forms, contracts |
| 3.3 | Renter | `src/features/renters/views/RenterDetailView.vue` | ID copies, references, pay stubs |
| 3.4 | Lease | `src/features/leases/views/LeaseDetailView.vue` | Signed lease, amendments, addenda |

```vue
<!-- Example: Property detail view -->
<EntityDocumentBrowser
  entity-type="property"
  :entity-id="property.id"
  :title="$t('documents.browser.title')"
/>
```

### Tier 2 — Operational Entities

| # | Entity | View File | Usage |
|---|---|---|---|
| 3.5 | Maintenance Request | `src/features/maintenance/views/MaintenanceRequestDetailView.vue` | Before/after photos, invoices, work orders |
| 3.6 | Engagement | `src/features/engagements/views/EngagementDetailView.vue` | Proposals, signed mandates, correspondence |
| 3.7 | Prospect | `src/features/prospects/views/ProspectDetailView.vue` | Application forms, screening reports |
| 3.8 | Invoice | `src/features/financial/views/AccountDetailView.vue` | PDF invoices, payment receipts |

### Tier 3 — Tax & Compliance Entities

| # | Entity | View File | Usage |
|---|---|---|---|
| 3.9 | Tax Declaration | `src/features/property-tax/views/TaxDeclarationDetailView.vue` | Declaration forms, assessor letters |
| 3.10 | Tax Notice | `src/features/property-tax/views/TaxNoticeDetailView.vue` | Notice scans, payment confirmations |

### Tier 4 — Administrative Entities

| # | Entity | View File | Usage |
|---|---|---|---|
| 3.11 | Tenant (Agency) | `src/features/tenants/views/TenantDetailView.vue` | Business licenses, agency certifications |
| 3.12 | User | `src/features/users/views/UserDetailView.vue` | ID verification, certifications |

### Implementation Priority

Tier 1 should be implemented first as it covers the primary document import use case. Tiers 2-4 can follow incrementally — each is a single `<EntityDocumentBrowser>` drop-in.

---

## Pre-Signed URL Flow

```
User clicks "Download"
        │
        v
Frontend: GET /api/v1/files/{id}/url?expiry=60
        │
        v
Backend: FileHandler.GetFileURL()
        │
        v
FileService.GetFileURL(fileID, 60min)
        │
        ├── file.IsPublic? → return file.StorageURL directly
        │
        └── file.IsPrivate? → storageService.GetFileURL(storagePath, 60min)
                │
                ├── S3:   aws.Request.Presign(60min)
                └── MinIO: PresignedGetObject(bucket, object, 60min)
                        │
                        v
              Returns: https://s3.example.com/bucket/path?X-Amz-Signature=...&Expires=3600
        │
        v
Frontend: window.open(presignedUrl, '_blank')  // or <a download>
```

**Security**: Pre-signed URLs are time-limited (default 60 min), tenant-isolated via storage path (`tenants/{tenant_id}/...`), and the initial metadata request requires JWT authentication.

---

## Implementation Estimate

| Phase | Scope | Files Changed |
|---|---|---|
| **Phase 1** | Backend fix + API service | 3 backend + 1 frontend |
| **Phase 2** | Browser component + composable + i18n | 5 frontend files |
| **Phase 3** | Entity view integrations (12 views) | 1 file per entity type |

### Phase 1 Files

| File | Change |
|---|---|
| `internal/modules/import/infrastructure/processors/document_import_processor.go` | Add `SaveUploadedFileWithEntity`, use it in `ProcessRecord` |
| `cmd/api/bootstrap/modules/import.go` | Implement `SaveUploadedFileWithEntity` on `fileServiceAdapter` |
| `internal/modules/import/infrastructure/processors/document_import_processor_test.go` | Add method to mock, test entity linkage |
| `frontend/maagi-ui/src/services/entityFileApi.ts` | New generic file API service |

### Phase 2 Files

| File | Change |
|---|---|
| `frontend/maagi-ui/src/features/documents/components/EntityDocumentBrowser.vue` | New component |
| `frontend/maagi-ui/src/features/documents/components/FilePreviewModal.vue` | New component |
| `frontend/maagi-ui/src/features/documents/composables/useEntityDocuments.ts` | New composable |
| `frontend/maagi-ui/src/locales/enhanced/en/documents.json` | English translations |
| `frontend/maagi-ui/src/locales/enhanced/fr/documents.json` | French translations |

### Phase 3 Files

One file per entity detail view — add the `<EntityDocumentBrowser>` component:

| Tier | View File | Entity Type |
|---|---|---|
| 1 | `src/features/properties/views/PropertyDetailView.vue` | `property` |
| 1 | `src/features/owners/views/OwnerDetailView.vue` | `owner` |
| 1 | `src/features/renters/views/RenterDetailView.vue` | `renter` |
| 1 | `src/features/leases/views/LeaseDetailView.vue` | `lease` |
| 2 | `src/features/maintenance/views/MaintenanceRequestDetailView.vue` | `maintenance_request` |
| 2 | `src/features/engagements/views/EngagementDetailView.vue` | `engagement` |
| 2 | `src/features/prospects/views/ProspectDetailView.vue` | `prospect` |
| 2 | `src/features/financial/views/AccountDetailView.vue` | `invoice` |
| 3 | `src/features/property-tax/views/TaxDeclarationDetailView.vue` | `tax_declaration` |
| 3 | `src/features/property-tax/views/TaxNoticeDetailView.vue` | `tax_notice` |
| 4 | `src/features/tenants/views/TenantDetailView.vue` | `tenant` |
| 4 | `src/features/users/views/UserDetailView.vue` | `user` |

---

## Key Design Decisions

1. **Generic component, not entity-specific**: One `EntityDocumentBrowser` works for all entity types via props. Avoids duplicating logic per entity.

2. **Pre-signed URLs over proxy streaming**: The backend generates a time-limited S3 URL and the browser downloads directly from S3. This offloads bandwidth from the API server. The alternative (streaming through the API) would add latency and server load.

3. **Fix linkage at import time, not query time**: Rather than querying import job results to find files, we fix the root cause - files get `entity_type`/`entity_id` set during import. This makes the existing `GET /api/v1/files/entity/{type}/{id}` endpoint work without any changes.

4. **No new backend endpoints needed**: All required APIs already exist in the Files module. The only backend change is fixing the import processor to pass entity metadata through to the file record.

5. **Category mapping at import time**: The manifest `category` field maps to the Files module's `FileCategory` enum during upload. This enables category filtering in the browser without additional metadata stores.

---

## Future Enhancements (Out of Scope)

- **Full-text search**: Search document contents (requires text extraction pipeline)
- **Bulk download**: Download all entity documents as a ZIP
- **Document versioning**: Replace a document while keeping history
- **Drag-and-drop upload**: Upload documents directly from the browser component
- **Thumbnail generation**: Auto-generate thumbnails for PDFs and images
- **Access audit log**: Track who viewed/downloaded each document
