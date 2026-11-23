# Tenant Security Analysis for File Upload System

## Current State Analysis

### ✅ **Properly Implemented Tenant Security**

1. **File Domain Model** (`internal/modules/files/domain/file.go:44`)
   ```go
   TenantID domain.ID `json:"tenant_id" gorm:"type:uuid;not null;index"`
   ```
   - Every file has a required `TenantID` field with database index for performance
   - Properly typed as UUID for strong tenant identification

2. **Repository Layer** (`internal/modules/files/application/services/mock_file_repository.go`)
   - **All repository methods properly filter by TenantID**:
     ```go
     // GetByEntity
     if file.TenantID == tenantID && file.EntityType != nil && *file.EntityType == entityType
     
     // GetByCategory  
     if file.TenantID == tenantID && file.FileCategory == category
     
     // GetByUploader
     if file.TenantID == tenantID && file.UploadedBy == uploaderID
     
     // ListByTenant
     if file.TenantID == tenantID && file.FileStatus == domain.FileStatusActive
     
     // GetUsageStatsByTenant
     if file.TenantID == tenantID && file.FileStatus == domain.FileStatusActive
     ```

3. **File Upload Process** 
   - Files are created with the authenticated user's `TenantID`
   - Storage metadata includes tenant context for additional security

4. **Property File Handlers** (`internal/modules/property/presentation/handlers/property_file_handler.go`)
   - Property access is validated against user's tenant context
   - Files are associated with properties within the same tenant

### ❌ **Critical Security Gaps Identified**

1. **File Serving Handlers** (`internal/modules/files/presentation/handlers/file_serving_handler.go`)
   ```go
   // VULNERABILITY: No tenant validation!
   file, err := h.fileService.GetFile(c.Request.Context(), id)
   ```
   
   **Issues:**
   - `GetFile()` service method doesn't validate tenant context
   - Any authenticated user can access files from any tenant
   - Signed URL generation bypasses tenant security
   - Public file serving doesn't validate tenant ownership

2. **File Service Layer** (`internal/modules/files/application/services/file_service.go`)
   ```go
   // VULNERABILITY: No tenant context required
   func (s *FileService) GetFile(ctx context.Context, fileID sharedDomain.ID) (*domain.File, error)
   func (s *FileService) DownloadFile(ctx context.Context, fileID sharedDomain.ID) (io.ReadCloser, error)
   func (s *FileService) GetFileURL(ctx context.Context, fileID sharedDomain.ID, expiry time.Duration) (string, error)
   ```

## Required Security Enhancements

### 1. **Update File Service Interface**

**Current (Insecure):**
```go
func (s *FileService) GetFile(ctx context.Context, fileID sharedDomain.ID) (*domain.File, error)
```

**Required (Secure):**
```go
func (s *FileService) GetFile(ctx context.Context, fileID, tenantID sharedDomain.ID) (*domain.File, error)
func (s *FileService) GetFileWithTenantValidation(ctx context.Context, fileID, tenantID, userID sharedDomain.ID) (*domain.File, error)
```

### 2. **Enhanced Repository Validation**

**Add tenant-aware file retrieval:**
```go
// GetByIDWithTenant ensures file belongs to specified tenant
func (r *FileRepository) GetByIDWithTenant(ctx context.Context, fileID, tenantID domain.ID) (*domain.File, error) {
    file, err := r.GetByID(ctx, fileID)
    if err != nil {
        return nil, err
    }
    
    if file.TenantID != tenantID {
        return nil, domain.NewNotFoundError("file", fileID.String()) // Don't reveal existence
    }
    
    return file, nil
}
```

### 3. **Secure File Serving Handlers**

**Enhanced with tenant validation:**
```go
func (h *FileServingHandler) ServeFile(c *gin.Context) {
    // Extract authenticated user context
    userClaims := middleware.GetUserClaimsFromContext(c)
    if userClaims == nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
        return
    }

    fileID := c.Param("fileId")
    id, err := domain.ParseID(fileID)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid file ID"})
        return
    }

    // SECURE: Get file with tenant validation
    file, err := h.fileService.GetFileWithTenantValidation(c.Request.Context(), id, userClaims.TenantID, userClaims.UserID)
    if err != nil {
        if _, ok := err.(*domain.NotFoundError); ok {
            c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
            return
        }
        h.logError("Failed to get file", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve file"})
        return
    }

    // Additional access validation
    if !h.canUserAccessFile(userClaims, file) {
        c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
        return
    }

    // Continue with file serving logic...
}
```

### 4. **Access Control Matrix**

```go
func (h *FileServingHandler) canUserAccessFile(userClaims *UserClaims, file *domain.File) bool {
    // 1. Tenant isolation - CRITICAL
    if file.TenantID != userClaims.TenantID {
        return false
    }

    // 2. Public files - accessible to all users in the same tenant
    if file.IsPublic {
        return true
    }

    // 3. File owner - always has access
    if file.UploadedBy == userClaims.UserID {
        return true
    }

    // 4. Admin/Agent roles - can access all tenant files
    if userClaims.HasRole("admin") || userClaims.HasRole("agent") {
        return true
    }

    // 5. Entity-specific access (e.g., property files)
    if file.EntityType != nil && file.EntityID != nil {
        switch *file.EntityType {
        case "property":
            return h.canUserAccessProperty(userClaims, *file.EntityID)
        case "user":
            return *file.EntityID == userClaims.UserID
        }
    }

    return false
}
```

## Implementation Priority

### **CRITICAL - Immediate Fix Required**

1. **Update File Service Methods** - Add tenant validation to all file access methods
2. **Secure File Serving Handlers** - Add tenant context validation
3. **Add Repository Tenant Validation** - Ensure database queries filter by tenant
4. **Update API Documentation** - Document tenant security model

### **HIGH PRIORITY**

1. **Audit Existing File Access** - Review all existing file access points
2. **Add Security Tests** - Test tenant isolation and access controls
3. **Add Logging** - Log all file access attempts for security monitoring
4. **Rate Limiting** - Implement per-tenant rate limiting

## Security Test Cases

### **Tenant Isolation Tests**
```go
func TestTenantIsolation(t *testing.T) {
    // User from Tenant A tries to access file from Tenant B
    // Should return 404 (not 403 to avoid information disclosure)
    
    // User from Tenant A uploads file
    // User from Tenant B tries to access - should fail
    
    // Admin from Tenant A tries to access file from Tenant B - should fail
}
```

### **Role-Based Access Tests**
```go
func TestRoleBasedAccess(t *testing.T) {
    // Property owner can access property files
    // Property agent can access property files  
    // Regular user cannot access others' property files
    // Admin can access all tenant files
}
```

## Database Security

### **Row Level Security (RLS)**
```sql
-- Enable RLS on files table
ALTER TABLE files ENABLE ROW LEVEL SECURITY;

-- Policy: Users can only access files from their tenant
CREATE POLICY tenant_isolation ON files
    FOR ALL
    TO application_role
    USING (tenant_id = current_setting('app.current_tenant_id')::uuid);

-- Policy: Files must be created with current user's tenant
CREATE POLICY tenant_insert ON files
    FOR INSERT
    TO application_role
    WITH CHECK (tenant_id = current_setting('app.current_tenant_id')::uuid);
```

### **Database Indexes for Security**
```sql
-- Compound index for tenant + file operations
CREATE INDEX idx_files_tenant_status ON files(tenant_id, file_status);
CREATE INDEX idx_files_tenant_category ON files(tenant_id, file_category);
CREATE INDEX idx_files_tenant_entity ON files(tenant_id, entity_type, entity_id);
```

## Monitoring and Alerting

### **Security Metrics**
- Cross-tenant access attempts (should be 0)
- Failed file access attempts by user/tenant
- Unusual file access patterns
- File access without proper authentication

### **Alert Conditions**
```go
// Alert if user tries to access files outside their tenant
if attemptedFile.TenantID != userClaims.TenantID {
    securityLogger.Alert("Cross-tenant file access attempt", map[string]interface{}{
        "user_id": userClaims.UserID,
        "user_tenant": userClaims.TenantID, 
        "file_id": attemptedFile.ID,
        "file_tenant": attemptedFile.TenantID,
        "ip_address": c.ClientIP(),
        "user_agent": c.Request.UserAgent(),
    })
}
```

## Conclusion

The file upload system has a **critical security vulnerability** where tenant context is not properly validated in the file serving layer. This allows authenticated users from one tenant to potentially access files from other tenants, which is a serious data breach risk.

**Immediate Action Required:**
1. Fix file serving handlers to validate tenant context
2. Update file service methods to require tenant ID
3. Add comprehensive security tests
4. Implement security monitoring

The repository layer and domain model are properly designed for multi-tenancy, but the API layer needs immediate security hardening.