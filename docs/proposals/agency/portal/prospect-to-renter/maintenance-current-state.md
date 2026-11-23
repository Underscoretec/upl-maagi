# Maintenance Reporting: Current State Analysis

**Date:** 2025-11-09
**Analyzed By:** Development Team
**User Tested:** renter01@maagi-demo.com (Renter Portal)

---

## Executive Summary

The renter portal **DOES have photo upload capability** for maintenance requests, but it's **partially implemented**. The UI and domain model support images, but the backend integration with the sophisticated file storage module is incomplete.

### Status: 70% Complete

**✅ What Works:**
- Photo upload UI with drag-and-drop
- Maintenance categorization (13 categories)
- Priority selection (low, medium, high, urgent)
- Complete workflow (12 status types)
- Communication logging
- Satisfaction rating system

**⚠️ What's Partially Implemented:**
- Backend file upload handler exists but has placeholder code ("TODO: Handle file uploads")
- Domain model has BeforeImages/AfterImages fields
- File storage infrastructure exists separately but not integrated

**❌ What's Missing:**
- Video upload support
- File preview before submission
- Upload progress indicators
- Integration with file storage module
- Camera API integration for mobile

---

## Detailed Findings

### 1. Frontend Implementation

#### MaintenanceRequestFormModal.vue
**Location:** `frontend/maagi-ui/src/features/renters/components/maintenance/MaintenanceRequestFormModal.vue`

**Photo Upload UI (Lines 176-196):**
```vue
<div class="space-y-2">
  <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
    {{ t('maintenanceRequest.attachments') }}
  </label>
  <div class="flex items-center justify-center w-full">
    <label class="flex flex-col items-center justify-center w-full h-32 border-2 border-gray-300 border-dashed rounded-lg cursor-pointer bg-gray-50 dark:hover:bg-bray-800 dark:bg-gray-700 hover:bg-gray-100 dark:border-gray-600 dark:hover:border-gray-500 dark:hover:bg-gray-600">
      <div class="flex flex-col items-center justify-center pt-5 pb-6">
        <UploadIcon class="w-8 h-8 mb-2 text-gray-500 dark:text-gray-400" />
        <p class="mb-2 text-sm text-gray-500 dark:text-gray-400">
          <span class="font-semibold">{{ t('maintenanceRequest.clickToUpload') }}</span> {{ t('maintenanceRequest.orDragAndDrop') }}
        </p>
        <p class="text-xs text-gray-500 dark:text-gray-400">
          PNG, JPG, GIF {{ t('maintenanceRequest.upTo') }} 10MB
        </p>
      </div>
      <input id="dropzone-file" type="file" class="hidden" accept="image/*" multiple @change="handleFileUpload" />
    </label>
  </div>
</div>
```

**Key Details:**
- ✅ File input with `accept="image/*"` (images only)
- ✅ `multiple` attribute (multiple files allowed)
- ✅ Drag-and-drop visual design
- ✅ 10MB size limit displayed
- ❌ No video support (`accept="image/*"` instead of `image/*,video/*`)
- ❌ No file preview
- ❌ No upload progress

**File Handling (Lines 315-320):**
```javascript
const handleFileUpload = (event) => {
  const files = event.target.files
  if (files && files.length > 0) {
    formData.value.attachments = Array.from(files)
  }
}
```

**Storage:**
- Files stored in `formData.attachments` array
- Sent to backend on form submission

---

### 2. Backend Implementation

#### Maintenance Request Handler
**Location:** `internal/modules/maintenance/presentation/handlers/maintenance_request_handler.go`

**Multipart Form Support (Lines 48-54):**
```go
// CreateMaintenanceRequest handles creation of new maintenance requests
func (h *MaintenanceRequestHandler) CreateMaintenanceRequest(c *gin.Context) {
    contentType := c.GetHeader("Content-Type")

    if strings.Contains(contentType, "multipart/form-data") {
        h.handleMultipartRequest(c)
        return
    }

    h.handleJSONRequest(c)
}
```

**File Parsing Function (Lines 679-841):**
```go
func (h *MaintenanceRequestHandler) parseFormDataRequest(c *gin.Context) (*domain.MaintenanceRequest, error) {
    // ... extensive parsing logic ...

    // Lines 837-839 - PLACEHOLDER CODE:
    // TODO: Handle file uploads here if needed
    // files := form.File["images"]
    // Process uploaded files and add to req.BeforeImages

    return req, nil
}
```

**Key Finding:** The infrastructure exists but **file processing is not implemented** (TODO comment).

---

### 3. Domain Model

#### MaintenanceRequest
**Location:** `internal/modules/maintenance/domain/maintenance_request.go`

**Media Fields (Lines 64-67):**
```go
type MaintenanceRequest struct {
    // ... other fields ...

    BeforeImages      []string               `json:"before_images" gorm:"type:json"`
    AfterImages       []string               `json:"after_images" gorm:"type:json"`
    DocumentURLs      []string               `json:"document_urls" gorm:"type:json"`

    // ... other fields ...
}
```

**Complete Model Includes:**
- 13 maintenance categories (plumbing, electrical, HVAC, carpentry, painting, flooring, roofing, landscaping, appliance, security, cleaning, general, emergency)
- 12 status types (submitted, reviewing, assessing, approved, rejected, assigned, scheduled, in_progress, on_hold, completed, cancelled, follow_up)
- Priority levels (low, medium, high, urgent)
- Satisfaction rating (1-5 stars)
- Communication log (JSONB array)
- Estimated/actual cost tracking
- Recurring request support

---

### 4. File Storage Infrastructure

#### Comprehensive File Module Exists!
**Location:** `internal/modules/files/`

**Key Features:**
- ✅ Multi-tenant secure storage with strict tenant isolation
- ✅ AWS S3 SDK integration
- ✅ MinIO support (S3-compatible)
- ✅ Local storage for development
- ✅ Automatic thumbnail generation for images
- ✅ Image optimization (WebP/JPEG/PNG)
- ✅ Virus scanning capability
- ✅ Checksum validation
- ✅ ACL enforcement (public/private files)
- ✅ Multiple size variants (thumbnail, small, medium, large)

**Path Structure:**
```
tenants/{tenant-uuid}/{category}/{year}/{month}/{hash}_{filename}
Example: tenants/550e8400-e29b-41d4-a716-446655440001/property_images/2025/11/abc123_photo.jpg
```

**File Categories Available:**
```go
FileCategoryPropertyImage
FileCategoryPropertyDocument
FileCategoryUserAvatar
FileCategoryMaintenanceImage  // ← This should be used for maintenance photos
FileCategoryContractDocument
```

---

## What Needs to Be Done

### Immediate (High Priority)
1. **Complete Backend Integration** (2-3 days)
   - Remove TODO placeholder in `parseFormDataRequest`
   - Integrate with file storage service (`SecureFileService`)
   - Process uploaded files and store URLs in `BeforeImages`
   - Generate thumbnails for images
   - Validate file types and sizes server-side

2. **Add Video Support** (1 day)
   - Update frontend: `accept="image/*,video/*"`
   - Add video thumbnail generation in file module
   - Update file validation to accept video formats
   - Consider file size limits for videos (recommend 50MB max)

### Short-Term (Medium Priority)
3. **Enhance Upload UX** (2-3 days)
   - Add file preview (thumbnails) before submission
   - Implement upload progress indicators
   - Show uploaded file list with remove option
   - Add client-side image compression before upload

4. **Mobile Camera Integration** (1-2 days)
   - Direct camera access for mobile users
   - Capture photo/video directly in-app
   - Optimize for mobile bandwidth (compress on-device)

### Nice-to-Have (Low Priority)
5. **Advanced Features** (3-4 days)
   - Real-time upload progress via WebSockets
   - Batch upload with retry logic
   - Image annotation (draw on photo to highlight issue)
   - Before/after photo comparison for completed requests

---

## Implementation Plan

### Phase 1: Complete Basic Integration (Week 1)
```go
// Example implementation for parseFormDataRequest

func (h *MaintenanceRequestHandler) parseFormDataRequest(c *gin.Context) (*domain.MaintenanceRequest, error) {
    // ... existing parsing ...

    // Process uploaded files
    form, err := c.MultipartForm()
    if err != nil {
        return nil, err
    }

    files := form.File["images"]
    if len(files) > 0 {
        var imageURLs []string

        for _, file := range files {
            // Validate file
            if !isValidImageFile(file) {
                continue
            }

            // Upload to file storage service
            fileMetadata := &domain.FileMetadata{
                TenantID:      req.TenantID,
                Category:      domain.FileCategoryMaintenanceImage,
                OriginalName:  file.Filename,
                ContentType:   file.Header.Get("Content-Type"),
                Size:          file.Size,
                UploadedBy:    req.RequestorID,
            }

            fileData, err := file.Open()
            if err != nil {
                continue
            }
            defer fileData.Close()

            uploadedFile, err := h.fileService.Upload(c, fileMetadata, fileData)
            if err != nil {
                continue
            }

            imageURLs = append(imageURLs, uploadedFile.URL)
        }

        req.BeforeImages = imageURLs
    }

    return req, nil
}
```

### Phase 2: Add Video Support (Week 1)
- Update file validation to accept video MIME types
- Add video thumbnail generation in file service
- Update frontend file input

### Phase 3: Enhanced UX (Week 2)
- File preview component
- Upload progress tracking
- Error handling and retry logic

---

## Testing Checklist

- [ ] Upload single image (JPEG, PNG, GIF)
- [ ] Upload multiple images
- [ ] Upload video (MP4, MOV, AVI)
- [ ] Verify file size limits enforced
- [ ] Verify tenant isolation (files only accessible to tenant)
- [ ] Verify thumbnails generated correctly
- [ ] Test on mobile device (camera capture)
- [ ] Test upload progress indicators
- [ ] Test file preview before submission
- [ ] Test backend validation (reject invalid files)
- [ ] Verify files stored correctly in S3/MinIO
- [ ] Verify URLs stored in maintenance request
- [ ] Test file deletion on request cancellation
- [ ] Verify images display in agency dashboard

---

## Current Maintenance Workflow

**12 Status Types:**
1. `submitted` - Initial submission
2. `reviewing` - Under review by agency
3. `assessing` - Being assessed for scope/cost
4. `approved` - Approved for work
5. `rejected` - Rejected with reason
6. `assigned` - Assigned to contractor/vendor
7. `scheduled` - Work scheduled with date/time
8. `in_progress` - Work currently in progress
9. `on_hold` - Temporarily paused
10. `completed` - Work completed
11. `cancelled` - Request cancelled
12. `follow_up` - Requires follow-up action

**Status Transition Rules:**
- Low/Medium priority: Auto-approved
- High/Urgent priority: Requires manual approval
- Work order created upon assignment to vendor
- Communication log tracks all updates
- Renter can rate upon completion (1-5 stars)

---

## API Endpoints (Existing)

```
POST   /api/v1/maintenance/requests                  # Create request (multipart supported)
GET    /api/v1/maintenance/requests/{id}             # Get specific request
GET    /api/v1/maintenance/requests                  # List requests (paginated)
POST   /api/v1/maintenance/requests/search           # Search with filters
PUT    /api/v1/maintenance/requests/{id}             # Update request
POST   /api/v1/maintenance/requests/{id}/approve     # Approve request
POST   /api/v1/maintenance/requests/{id}/reject      # Reject request
POST   /api/v1/maintenance/requests/{id}/assign      # Assign to vendor
POST   /api/v1/maintenance/requests/{id}/complete    # Complete request
POST   /api/v1/maintenance/requests/{id}/cancel      # Cancel request
POST   /api/v1/maintenance/requests/{id}/rating      # Set satisfaction rating
```

---

## Recommendation

**Priority: Medium** - Photo upload works at UI level but needs backend completion.

**Effort:** 5-7 days total
- 2-3 days: Complete backend integration
- 1 day: Add video support
- 2-3 days: Enhanced UX (preview, progress)

**Business Impact:**
- ⚠️ Currently: Photos uploaded but may not be stored properly
- ✅ After fix: Full media documentation of issues
- ✅ Reduced disputes with photo/video evidence
- ✅ Faster issue resolution with visual context

**Risk:** Low - Core functionality exists, just needs integration completion.

---

**Document Version:** 1.0
**Last Updated:** 2025-11-09
**Next Review:** After backend integration complete
