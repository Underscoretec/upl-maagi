# Maintenance Request File Attachments

**Date:** 2026-05-01
**Status:** Proposal
**Priority:** High — production gap

---

## Problem

Three file attachment gaps in the maintenance module:

1. **Renter maintenance request creation**: Frontend supports image selection and preview, but the backend handler has a `TODO: Handle file uploads here if needed` — files are accepted as multipart form-data but never processed or stored.

2. **Agency "create on behalf" form**: When an agency staff creates a maintenance request on behalf of a renter (`CreateMaintenanceRequestView.vue`), the form has no file/image upload support at all — it sends JSON only, no multipart. There is no UI to attach photos of the issue.

3. **Agency estimation/approval workflow**: No UI to attach files (quotes, invoices, inspection photos) during the estimation or approval stages of a maintenance request.

## Current State

| Layer | File Selection | File Upload | File Storage | File Display |
|-------|:-:|:-:|:-:|:-:|
| Renter request creation | Yes (images) | Partial (multipart accepted, not processed) | No | N/A |
| Agency "create on behalf" | No | No | No | N/A |
| Agency detail view | No | No | No | Template exists (reads `.images` array) |
| Estimation/approval | No | No | No | No |
| File infrastructure | N/A | Yes (`FileService`) | Yes (S3/local) | Yes (`EntityDocumentBrowser`) |

## Key Files

| File | Current State |
|------|--------------|
| `internal/modules/maintenance/presentation/handlers/maintenance_request_handler.go:1156` | `TODO: Handle file uploads here if needed` |
| `internal/modules/maintenance/domain/maintenance_request.go:73-76` | `BeforeImages`, `AfterImages`, `DocumentURLs` — string arrays |
| `frontend/maagi-ui/src/features/renters/views/RenterMaintenanceRequestView.vue` | Image picker + preview, sends as `multipart/form-data` |
| `frontend/maagi-ui/src/features/renters/services/maintenanceApi.ts:439-474` | `uploadAttachments()` method defined but backend route missing |
| `frontend/maagi-ui/src/features/maintenance/views/MaintenanceRequestDetailView.vue:535-557` | Image grid template (reads `.images` which isn't populated) |
| `internal/modules/documents/files/domain/file.go:103` | `FileCategoryMaintenancePhoto` already defined |
| `frontend/maagi-ui/src/features/maintenance/views/CreateMaintenanceRequestView.vue` | Agency "create on behalf" form — JSON only, no file upload UI |
| `frontend/maagi-ui/src/features/maintenance/services/maintenanceAgencyApi.ts:378` | `createRequest()` — sends JSON, not multipart |
| `frontend/maagi-ui/src/features/maintenance/composables/useMaintenanceAgency.ts:459` | `createRequest()` composable — passes data directly |

## Proposed Solution

Leverage the existing `FileService` and `EntityDocumentBrowser` infrastructure — same pattern used by the documents module.

### Phase 1: Backend — Process File Uploads on Request Creation

**File:** `maintenance_request_handler.go`

Replace the TODO at line 1156 with actual file processing:
1. Extract files from multipart `before_images[]` / `attachments[]` fields
2. Upload each file via `FileService.UploadFile()` with:
   - `EntityType: "maintenance_request"`
   - `EntityID: request.ID`
   - `Category: FileCategoryMaintenancePhoto`
3. Store returned file IDs/URLs in `request.BeforeImages`

**New route:** `POST /api/v1/maintenance/requests/:id/attachments` — for adding files to existing requests (estimation/approval stage).

### Phase 2: Backend — Attachment Endpoint for Estimation/Approval

**File:** `maintenance_request_handler.go`

Add handler for `POST /api/v1/maintenance/requests/:id/attachments`:
- Accepts multipart files
- Uploads via `FileService`
- Appends to `request.DocumentURLs` (for quotes, invoices) or `request.BeforeImages`/`request.AfterImages` depending on a `category` form field
- Returns updated file list

### Phase 3: Frontend — Renter Request Creation (fix existing)

**File:** `RenterMaintenanceRequestView.vue`

Already works — sends files as `before_images[index]` in multipart. Backend fix (Phase 1) completes the flow.

### Phase 3b: Frontend — Agency "Create on Behalf" Form

**File:** `CreateMaintenanceRequestView.vue`

Add a file/image upload section to the form:
1. Add a file input with drag-and-drop zone (reuse pattern from `RenterMaintenanceRequestView.vue`)
2. Show image previews for selected files
3. On submit, switch from `JSON` to `multipart/form-data` when files are present (same pattern as the renter form)

**File:** `maintenanceAgencyApi.ts`

Update `createRequest()` to support multipart when files are present:
```typescript
async createRequest(data: Partial<MaintenanceRequest>, files?: File[]): Promise<MaintenanceRequest> {
  if (files && files.length > 0) {
    const formData = new FormData()
    // Append all fields as form fields
    for (const [key, value] of Object.entries(data)) {
      if (value !== undefined && value !== null) {
        formData.append(key, typeof value === 'object' ? JSON.stringify(value) : String(value))
      }
    }
    // Append files
    files.forEach((file, index) => {
      formData.append(`before_images[${index}]`, file)
    })
    const response = await this.client.post<ApiResponse<MaintenanceRequest>>(
      `${this.baseUrl}/requests`, formData,
      { headers: { 'Content-Type': 'multipart/form-data' } }
    )
    return handleApiResponse(response)
  }
  // No files — send JSON as before
  const response = await this.client.post<ApiResponse<MaintenanceRequest>>(
    `${this.baseUrl}/requests`, data
  )
  return handleApiResponse(response)
}
```

**i18n keys** (added to maintenance locale files):
```json
"createRequest": {
  "attachPhotos": "Attach Photos",
  "attachPhotosHint": "Add photos of the issue (optional)",
  "dragDrop": "Drag and drop or click to select",
  "maxFiles": "Maximum 5 files, 10 MB each"
}
```

French:
```json
"createRequest": {
  "attachPhotos": "Joindre des photos",
  "attachPhotosHint": "Ajoutez des photos du probleme (optionnel)",
  "dragDrop": "Glissez-deposez ou cliquez pour selectionner",
  "maxFiles": "Maximum 5 fichiers, 10 Mo chacun"
}
```

### Phase 4: Frontend — Agency Detail View Attachments

**File:** `MaintenanceRequestDetailView.vue`

Add an `EntityDocumentBrowser` component (same as used in prospect detail) filtered to `entity_type: "maintenance_request"`:

```vue
<EntityDocumentBrowser
  entity-type="maintenance_request"
  :entity-id="selectedRequest.id"
  :title="t('maintenance.attachments', 'Pieces jointes')"
  :show-delete="true"
/>
```

Add a file upload dropzone for the estimation/approval panel — using an `EntityFileUpload` component or a simple drag-and-drop area that calls the new attachment endpoint.

### Phase 5: i18n

Add to both `en/*.json` and `fr/*.json`:
```json
"maintenance": {
  "attachments": "Attachments",
  "addAttachment": "Add Attachment",
  "dropFiles": "Drop files here or click to upload",
  "maxFileSize": "Maximum file size: 10 MB",
  "supportedFormats": "Supported: PDF, JPG, PNG, HEIC"
}
```

French:
```json
"maintenance": {
  "attachments": "Pieces jointes",
  "addAttachment": "Ajouter une piece jointe",
  "dropFiles": "Deposez les fichiers ici ou cliquez pour telecharger",
  "maxFileSize": "Taille maximale : 10 Mo",
  "supportedFormats": "Formats : PDF, JPG, PNG, HEIC"
}
```

## Effort Estimate

| Phase | Effort | Files |
|-------|--------|-------|
| 1 | Small | 1 backend handler — process multipart file uploads |
| 2 | Small | 1 backend handler + 1 route — attachment endpoint |
| 3 | None | Renter form already works once Phase 1 is done |
| 3b | Medium | 1 frontend view + 1 API service + 1 composable — agency "create on behalf" file upload |
| 4 | Medium | 1 frontend view + component — detail view attachments |
| 5 | Small | 2 locale files (EN + FR) |
| **Total** | **~1.5 days** | |
