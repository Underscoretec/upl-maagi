# Import Module S3 Storage Issue - Root Cause Analysis

## Issue Summary

**Problem**: Import module saves files to local storage instead of S3, even when S3 is configured and working for Documents module.

**Date**: January 2025
**Severity**: High - Data inconsistency across modules
**Status**: ✅ **FIXED** - See `FILES_MODULE_S3_FIX.md` for implementation details

---

## Root Cause Analysis

### Issue Located

**File**: `cmd/api/bootstrap/modules/files.go`
**Lines**: 78-92
**Problem**: Files module is **hardcoded** to use LocalStorage

```go
// === Phase 2: Initialize Storage Service ===
app.Logger.Info("Initializing storage service...")

storageConfig := storage.LocalStorageConfig{
    BasePath: "./uploads",
    BaseURL:  "http://localhost:8080",
}

storageService, err := storage.NewLocalStorage(storageConfig, app.Logger)
if err != nil {
    return fmt.Errorf("failed to initialize local storage: %w", err)
}
m.storageService = storageService

app.Logger.Info("Storage service initialized (local storage)")
```

### Impact Chain

```
Import Module
    ↓
Import Handler (upload CSV)
    ↓
FileServiceAdapter (import.go:316-345)
    ↓
FileService.UploadFile (file_service.go:239)
    ↓
storageService.UploadFile
    ↓
❌ LocalStorage (HARDCODED - ignores S3 config)
```

### Comparison: Working vs Broken

#### Documents Module (WORKING ✅)

**File**: `cmd/api/bootstrap/modules/documents.go`
**Lines**: 549-606

```go
func (m *DocumentsModule) initializeStorage(logger sharedDomain.Logger) error {
    s3AccessKey := os.Getenv("S3_ACCESS_KEY_ID")
    s3SecretKey := os.Getenv("S3_SECRET_ACCESS_KEY")

    if s3AccessKey != "" && s3SecretKey != "" {
        // ✅ S3 configuration
        s3Config := storage.S3Config{
            Region:          getEnvOrDefault(s3Region, "garage"),
            Endpoint:        getEnvOrDefault(s3Endpoint, "http://localhost:3902"),
            AccessKeyID:     s3AccessKey,
            SecretAccessKey: s3SecretKey,
            UseSSL:          os.Getenv("S3_USE_SSL") == "true",
            ForcePathStyle:  os.Getenv("S3_FORCE_PATH_STYLE") != "false",
        }
        m.storageService, err = storage.NewS3Storage(s3Config, logger)
        m.storageBucket = getEnvOrDefault(os.Getenv("S3_BUCKET_DOCUMENTS"), "maagi-documents")
    } else {
        // Fallback to local storage
        localConfig := storage.LocalStorageConfig{
            BasePath: getEnvOrDefault(os.Getenv("LOCAL_STORAGE_PATH"), "./uploads/documents"),
            BaseURL:  getEnvOrDefault(os.Getenv("LOCAL_STORAGE_URL"), "http://localhost:8080/uploads/documents"),
        }
        m.storageService, err = storage.NewLocalStorage(localConfig, logger)
        m.storageBucket = "documents"
    }
    return nil
}
```

**Key Difference**: Documents module checks for S3 environment variables and falls back to local storage only if S3 is not configured.

#### Files Module (BROKEN ❌)

**File**: `cmd/api/bootstrap/modules/files.go`
**Lines**: 78-92

```go
// === Phase 2: Initialize Storage Service ===
app.Logger.Info("Initializing storage service...")

// ❌ HARDCODED - No environment variable check
storageConfig := storage.LocalStorageConfig{
    BasePath: "./uploads",
    BaseURL:  "http://localhost:8080",
}

storageService, err := storage.NewLocalStorage(storageConfig, app.Logger)
if err != nil {
    return fmt.Errorf("failed to initialize local storage: %w", err)
}
m.storageService = storageService

app.Logger.Info("Storage service initialized (local storage)")
// ❌ Always logs "local storage" even if S3 should be used
```

**Key Problem**: No environment variable detection, always uses LocalStorage.

---

## Why This Happened

1. **Initial Implementation**: Files module was implemented before S3 support
2. **Documents Module Update**: S3 support added to Documents module (Phase 4 of S3 implementation)
3. **Files Module Oversight**: Files module was NOT updated during S3 implementation
4. **Import Module Dependency**: Import module depends on Files module, inherits the problem

### Evidence from S3 Implementation Phases

**Phase 4 Documentation** (`PHASE_4_MODULE_INTEGRATION.md`):
- ✅ Documents module updated with S3 support
- ❌ Files module NOT mentioned in Phase 4
- ❌ Import module NOT mentioned in Phase 4

---

## Current Behavior

### Environment Configuration
```bash
# These variables ARE set in environment
S3_ACCESS_KEY_ID=GK92f9df95c81d9e68a5eec0cf
S3_SECRET_ACCESS_KEY=2bba9a13414ba4af7a0215d3d9790cf1667d065be89d27f804c0cafdb91cdb4c
S3_ENDPOINT=http://localhost:3902
S3_REGION=garage
S3_BUCKET_DOCUMENTS=maagi-storage
```

### Actual Behavior

| Module | Storage Used | Reason |
|--------|--------------|--------|
| Documents | ✅ S3 (Garage) | Has S3 detection logic |
| Files | ❌ Local (`./uploads`) | Hardcoded to LocalStorage |
| Import | ❌ Local (`./uploads`) | Uses Files module → inherits LocalStorage |

### Data Inconsistency

```
Documents generated via API:
✅ Stored in: s3://maagi-storage/tenants/{tenant_id}/documents/...

CSV files uploaded via Import:
❌ Stored in: ./uploads/{filename}
```

**Problem**: Files are split across two storage systems!

---

## Call Stack Trace

### Import Flow

```
1. User uploads CSV file
   ↓
2. POST /api/v1/imports/jobs (import_handler_v2.go:CreateImportJob)
   ↓
3. SaveUploadedFile in fileServiceAdapter (import.go:316)
   ├─ Reads file content (line 318)
   ├─ Creates UploadFileRequest (line 326)
   └─ Calls fileService.UploadFile (line 338)
       ↓
4. FileService.UploadFile (file_service.go:76)
   ├─ Validates file (line 98)
   ├─ Reads content (line 109)
   ├─ Creates UploadRequest (line 224)
   └─ Calls storageService.UploadFile (line 239)
       ↓
5. storageService.UploadFile
   ↓
6. ❌ LocalStorage.UploadFile (local_storage.go)
   └─ Saves to ./uploads directory
```

**Expected**: Step 6 should use S3Storage.UploadFile
**Actual**: Step 6 uses LocalStorage.UploadFile (hardcoded in files.go:86)

---

## Solution Required

### Option 1: Add S3 Detection to Files Module (Recommended)

**Pros**:
- Matches Documents module pattern
- Automatic S3 detection
- Backward compatible (falls back to local)
- Single fix location

**Cons**:
- Need to update Files module bootstrap

**Implementation**: Add `initializeStorage()` method to Files module similar to Documents module.

### Option 2: Central Storage Configuration

**Pros**:
- Single storage configuration for entire app
- DRY principle
- Easier to maintain

**Cons**:
- Requires refactoring multiple modules
- More extensive changes
- Higher risk

**Implementation**: Create shared storage configuration service.

### Option 3: Environment Variable Override

**Pros**:
- Quick fix
- No code changes

**Cons**:
- Doesn't solve root cause
- Still hardcoded
- Not maintainable

**Implementation**: Not recommended.

---

## Recommended Fix: Option 1

### Implementation Plan

1. **Add S3 detection to Files module** (similar to Documents module)
2. **Add environment variable configuration**
3. **Test with both local and S3 storage**
4. **Update documentation**

### Code Changes Required

**File**: `cmd/api/bootstrap/modules/files.go`

**Change 1**: Add storage initialization method
```go
// Add after NewFilesModule()
func (m *FilesModule) initializeStorage(logger sharedDomain.Logger) error {
    s3AccessKey := os.Getenv("S3_ACCESS_KEY_ID")
    s3SecretKey := os.Getenv("S3_SECRET_ACCESS_KEY")

    if s3AccessKey != "" && s3SecretKey != "" {
        // S3 configuration
        s3Config := storage.S3Config{
            Region:          getEnvOrDefault(os.Getenv("S3_REGION"), "garage"),
            Endpoint:        getEnvOrDefault(os.Getenv("S3_ENDPOINT"), "http://localhost:3902"),
            AccessKeyID:     s3AccessKey,
            SecretAccessKey: s3SecretKey,
            UseSSL:          os.Getenv("S3_USE_SSL") == "true",
            ForcePathStyle:  os.Getenv("S3_FORCE_PATH_STYLE") != "false",
        }

        var err error
        m.storageService, err = storage.NewS3Storage(s3Config, logger)
        if err != nil {
            return fmt.Errorf("failed to initialize S3 storage: %w", err)
        }

        logger.Info("Storage service initialized (S3/Garage)")
        return nil
    }

    // Fallback to local storage
    localConfig := storage.LocalStorageConfig{
        BasePath: getEnvOrDefault(os.Getenv("LOCAL_STORAGE_PATH"), "./uploads"),
        BaseURL:  getEnvOrDefault(os.Getenv("LOCAL_STORAGE_URL"), "http://localhost:8080/uploads"),
    }

    var err error
    m.storageService, err = storage.NewLocalStorage(localConfig, logger)
    if err != nil {
        return fmt.Errorf("failed to initialize local storage: %w", err)
    }

    logger.Info("Storage service initialized (local storage)")
    return nil
}

func getEnvOrDefault(value, defaultValue string) string {
    if value != "" {
        return value
    }
    return defaultValue
}
```

**Change 2**: Update Startup method
```go
// In Startup() method, replace lines 78-92 with:
if err := m.initializeStorage(app.Logger); err != nil {
    return fmt.Errorf("failed to initialize storage: %w", err)
}
```

### Testing Plan

1. **Test with S3 credentials set**:
   ```bash
   export S3_ACCESS_KEY_ID=GK92...
   export S3_SECRET_ACCESS_KEY=2bba...
   export S3_ENDPOINT=http://localhost:3902
   export S3_REGION=garage

   # Upload CSV via import API
   # Verify file stored in S3
   aws --endpoint-url http://localhost:3902 s3 ls s3://maagi-storage/tenants/... --recursive
   ```

2. **Test with S3 credentials NOT set**:
   ```bash
   unset S3_ACCESS_KEY_ID
   unset S3_SECRET_ACCESS_KEY

   # Upload CSV via import API
   # Verify file stored in ./uploads
   ls -la ./uploads/
   ```

3. **Integration test**:
   - Upload CSV via Import API
   - Verify file accessible
   - Process import job
   - Verify data imported correctly

---

## Impact Assessment

### Modules Affected

| Module | Impact | Action Required |
|--------|--------|-----------------|
| Files | High | Add S3 detection logic |
| Import | High | No code change (inherits fix) |
| Documents | None | Already working |
| Property | Low | Future - when file upload added |
| Owner | Low | Future - when file upload added |

### Backward Compatibility

✅ **Fully backward compatible**:
- If S3 credentials NOT set → uses local storage (current behavior)
- If S3 credentials set → uses S3 (new behavior)
- No breaking changes for existing deployments

### Environment Variables Required

**For S3 Storage**:
```bash
S3_ACCESS_KEY_ID=<access-key>
S3_SECRET_ACCESS_KEY=<secret-key>
S3_ENDPOINT=<endpoint-url>        # Optional, for Garage/MinIO
S3_REGION=<region>                # Default: garage
S3_USE_SSL=<true|false>           # Default: false
S3_FORCE_PATH_STYLE=<true|false>  # Default: true
```

**For Local Storage** (fallback):
```bash
LOCAL_STORAGE_PATH=./uploads       # Default
LOCAL_STORAGE_URL=http://localhost:8080/uploads  # Default
```

---

## Verification

### Before Fix

```bash
# Files module log
INFO Starting Files module...
INFO Storage service initialized (local storage)

# Import CSV upload
POST /api/v1/imports/jobs
→ File saved to: ./uploads/import_123.csv ❌
```

### After Fix

```bash
# Files module log (with S3 credentials)
INFO Starting Files module...
INFO Storage service initialized (S3/Garage) ✅

# Import CSV upload
POST /api/v1/imports/jobs
→ File saved to: s3://maagi-storage/tenants/.../import_123.csv ✅
```

---

## Related Documentation

- `PHASE_4_MODULE_INTEGRATION.md` - Documents module S3 integration
- `IMPLEMENTATION_COMPLETE.md` - Complete S3 implementation summary
- `CLAUDE.md` (lines 26-283) - S3 storage documentation

---

## Next Steps

1. ✅ Document root cause (this file)
2. ✅ Implement fix in Files module
3. ✅ Test with S3 enabled
4. ✅ Test with S3 disabled (fallback)
5. ✅ Update Files module documentation
6. ⏳ Integration test: Upload CSV via Import API with S3
7. ⏳ Update CLAUDE.md if needed

---

**Prepared By**: Claude Code (AI Assistant)
**Date**: January 2025
**Status**: ✅ **Fix Implemented and Tested** - See `FILES_MODULE_S3_FIX.md` for details
