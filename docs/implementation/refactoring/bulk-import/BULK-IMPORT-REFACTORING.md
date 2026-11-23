# Bulk Import Refactoring Design Document

## Problem Statement

The current bulk import wizard implementation has two critical issues:

1. **404 Error**: Frontend calls `POST /import/validate` which doesn't exist in the backend routes
2. **Blocking Flow**: The wizard blocks user interaction during validation and import, unlike the prospect import which uses a non-blocking async pattern with toast notifications

### Screenshot Analysis

The error console shows:
```
POST /api/v1/import/validate - 404 (Not Found)
```

## Current State Analysis

### Frontend Endpoints (importApi.ts)

| Method | Current Endpoint | Status |
|--------|-----------------|--------|
| validateFile() | `POST /import/validate` | **404 - Not Registered** |
| createImportJob() | `POST /imports/jobs` | Working |
| getJobStatus() | `GET /imports/jobs/{id}` | Working |
| getJobReport() | `GET /import/{jobId}/report` | **Wrong path** |
| listJobs() | `GET /import/jobs` | **Wrong path** |

### Backend Registered Routes (import.go)

All routes are under `/api/v1/imports/`:
- `POST /api/v1/imports/jobs` - CreateImportJob (V2)
- `GET /api/v1/imports/jobs/:id` - GetImportJob (V2)
- `GET /api/v1/imports/jobs` - ListImportJobs (V2)
- `DELETE /api/v1/imports/jobs/:id` - CancelImportJob (V2)
- `GET /api/v1/imports/templates/:entity_type` - GetTemplate
- `GET /api/v1/imports/templates/:entity_type/download` - DownloadTemplate
- `GET /api/v1/imports/templates` - ListTemplates

**Note**: No validation endpoint is registered. The old V1 `ImportHandler.ValidateCSV()` exists but is never wired to a route.

### Reference Implementation: Prospect Import

The prospect import (`BulkImportProspectsModal.vue`) demonstrates the correct pattern:

```typescript
// Direct API call - no separate validation step
const result = await prospectApi.bulkImport(selectedFile.value)

// Show toast immediately
toast.info(`Processing ${selectedFile.value.name}. You'll be notified when complete.`, 'Import Started')

// Close modal - don't block
emit('close')
```

**Key characteristics:**
- No separate validation step (validation happens server-side during processing)
- Returns HTTP 202 Accepted with job_id
- Shows toast notification immediately
- Closes modal and returns control to user
- Background processing via NATS JetStream
- Real-time updates via WebSocket (optional)

## Proposed Solution

### Approach: Align with Prospect Import Pattern

Remove the blocking validation step and follow the async, non-blocking pattern used by prospect import.

### Architecture Changes

#### 1. Frontend Flow Changes

**Current Flow (Blocking):**
```
Step 1: Select Type
Step 2: Download Template
Step 3: Upload File
Step 4: Validate Data ← BLOCKING CALL (404 error)
Step 5: Review Import
Step 6: Import Progress ← BLOCKING until complete
```

**New Flow (Non-Blocking):**
```
Step 1: Select Type
Step 2: Download Template
Step 3: Upload File
Step 4: Review & Start Import ← Shows summary, starts async job
[Modal closes with toast notification]
[Background processing with optional toast updates]
```

#### 2. API Endpoint Fixes

**File: `frontend/maagi-ui/src/services/importApi.ts`**

| Change | From | To |
|--------|------|-----|
| Remove | `validateFile()` | N/A (remove function) |
| Fix | `GET /import/{jobId}/report` | `GET /imports/jobs/{jobId}/report` |
| Fix | `GET /import/jobs` | `GET /imports/jobs` |

#### 3. Component Changes

**File: `frontend/maagi-ui/src/features/import/components/BulkImportWizard.vue`**

1. Remove `validate-data` step from wizard
2. Combine "Review Import" with import execution
3. On "Start Import" click:
   - Call `POST /api/v1/imports/jobs` with file
   - Show toast: "Import started. You'll be notified when complete."
   - Close modal/wizard
4. Remove blocking progress screen (optional: keep for users who want to watch)

### Detailed Implementation Plan

#### Phase 1: Fix API Endpoints (Low Risk)

**Files to modify:**
- `frontend/maagi-ui/src/services/importApi.ts`

**Changes:**
```typescript
// REMOVE: This function causes the 404
// async validateFile(file: File, entityType: string): Promise<ValidationResult>

// FIX: Correct endpoint paths
async getJobReport(jobId: string): Promise<ImportReport> {
  const response = await apiClient.get(`/imports/jobs/${jobId}/report`)
  // ...
}

async listJobs(params?: ListJobsParams): Promise<ImportJobList> {
  const response = await apiClient.get('/imports/jobs', { params })
  // ...
}
```

#### Phase 2: Simplify Wizard Flow (Medium Risk)

**Files to modify:**
- `frontend/maagi-ui/src/features/import/components/BulkImportWizard.vue`
- `frontend/maagi-ui/src/stores/import.ts`

**Changes:**

1. **Remove validation step from wizard steps array:**
```typescript
const steps = [
  { id: 'select-type', title: 'Select Type' },
  { id: 'download-template', title: 'Download Template' },
  { id: 'upload-file', title: 'Upload File' },
  { id: 'review-import', title: 'Review & Import' },  // Combined step
  // REMOVED: { id: 'validate-data', ... }
  // REMOVED: { id: 'import-progress', ... }
]
```

2. **Update handleStartImport() to be non-blocking:**
```typescript
async function handleStartImport() {
  try {
    isSubmitting.value = true

    // Create import job (returns 202 Accepted)
    const result = await importApi.createImportJob({
      file: selectedFile.value,
      entityType: selectedEntityType.value,
      skipDuplicates: options.skipDuplicates,
      continueOnError: options.continueOnError
    })

    // Show toast notification
    toast.info(
      `Processing ${selectedFile.value.name}. You'll be notified when complete.`,
      'Import Started'
    )

    // Close wizard and return to list
    emit('close')
    emit('import-started', result.job_id)

  } catch (error) {
    toast.error('Failed to start import', error.message)
  } finally {
    isSubmitting.value = false
  }
}
```

3. **Remove handleValidateFile() function entirely**

#### Phase 3: Add Toast Notifications (Enhancement)

**Files to modify:**
- `frontend/maagi-ui/src/composables/useImportNotifications.ts` (new file)

**Implementation:**
```typescript
// New composable for import job notifications
export function useImportNotifications() {
  const { subscribe } = useWebSocket()
  const toast = useToast()

  function watchJob(jobId: string) {
    subscribe(`import.job.${jobId}`, (event) => {
      if (event.type === 'completed') {
        toast.success(
          `Import completed: ${event.data.successCount} records imported`,
          'Import Complete'
        )
      } else if (event.type === 'failed') {
        toast.error(
          `Import failed: ${event.data.error}`,
          'Import Failed'
        )
      }
    })
  }

  return { watchJob }
}
```

#### Phase 4: Backend Enhancement (Optional)

If validation feedback before import is required:

**Option A: Add validation endpoint**
```go
// cmd/api/bootstrap/modules/import.go
importGroup.POST("/validate", importHandlerV2.ValidateFile)
```

**Option B: Return validation errors in job creation response**
```go
// Already supported - validation happens during job creation
// Returns 422 Unprocessable Entity with validation errors
```

### Files to Modify Summary

| File | Changes | Risk |
|------|---------|------|
| `frontend/maagi-ui/src/services/importApi.ts` | Fix endpoints, remove validateFile() | Low |
| `frontend/maagi-ui/src/features/import/components/BulkImportWizard.vue` | Remove validation step, make non-blocking | Medium |
| `frontend/maagi-ui/src/stores/import.ts` | Remove validation-related state | Low |
| `frontend/maagi-ui/src/composables/useImportNotifications.ts` | New file for WebSocket notifications | Low |

### Testing Plan

1. **Unit Tests:**
   - Test importApi functions with correct endpoints
   - Test wizard step navigation (without validation step)
   - Test toast notifications

2. **Integration Tests:**
   - Upload valid CSV → expect job created, toast shown, modal closed
   - Upload invalid CSV → expect error toast with details
   - Check job status via WebSocket updates

3. **E2E Tests:**
   - Complete import flow for each entity type (owner, property, renter)
   - Verify non-blocking behavior (modal closes immediately)
   - Verify toast notifications appear

### Migration Notes

- No database migrations required
- No backend API changes required (uses existing V2 endpoints)
- Frontend-only changes
- Backwards compatible (no breaking changes to API contracts)

### Rollback Plan

If issues arise:
1. Revert frontend changes
2. Re-enable validation step with mock/stub response
3. Users can still use the manual import process

## Appendix: Code Examples

### Current BulkImportProspectsModal.vue (Reference)

```vue
<script setup lang="ts">
// Simplified prospect import - the pattern to follow
async function handleImport() {
  if (!selectedFile.value) return

  isImporting.value = true
  try {
    const result = await prospectApi.bulkImport(selectedFile.value)

    toast.info(
      `Processing ${selectedFile.value.name}. You'll be notified when complete.`,
      'Import Started'
    )

    emit('close')
  } catch (error) {
    toast.error('Import failed', error.message)
  } finally {
    isImporting.value = false
  }
}
</script>
```

### New Simplified Import API

```typescript
// frontend/maagi-ui/src/services/importApi.ts

export const importApi = {
  /**
   * Start an import job (async, non-blocking)
   * Returns job_id for tracking
   */
  async createJob(params: CreateJobParams): Promise<{ jobId: string }> {
    const formData = new FormData()
    formData.append('file', params.file)
    formData.append('entity_type', params.entityType)
    formData.append('skip_duplicates', String(params.skipDuplicates ?? true))
    formData.append('continue_on_error', String(params.continueOnError ?? true))

    const response = await apiClient.post('/imports/jobs', formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    })

    return { jobId: response.data.data.job.id }
  },

  /**
   * Get job status (for polling or display)
   */
  async getJobStatus(jobId: string): Promise<ImportJob> {
    const response = await apiClient.get(`/imports/jobs/${jobId}`)
    return response.data.data
  },

  /**
   * List all import jobs
   */
  async listJobs(params?: ListParams): Promise<ImportJobList> {
    const response = await apiClient.get('/imports/jobs', { params })
    return response.data.data
  },

  /**
   * Get template for entity type
   */
  async getTemplate(entityType: string): Promise<ImportTemplate> {
    const response = await apiClient.get(`/imports/templates/${entityType}`)
    return response.data.data
  },

  /**
   * Download template CSV
   */
  async downloadTemplate(entityType: string): Promise<Blob> {
    const response = await apiClient.get(
      `/imports/templates/${entityType}/download`,
      { responseType: 'blob' }
    )
    return response.data
  }
}
```

## Timeline Estimate

| Phase | Duration | Dependencies |
|-------|----------|--------------|
| Phase 1: Fix API Endpoints | 1-2 hours | None |
| Phase 2: Simplify Wizard | 2-4 hours | Phase 1 |
| Phase 3: Toast Notifications | 1-2 hours | Phase 2, WebSocket setup |
| Testing | 2-3 hours | All phases |
| **Total** | **6-11 hours** | - |

## Approval

- [ ] Technical Review
- [ ] Product Review
- [ ] Ready for Implementation
