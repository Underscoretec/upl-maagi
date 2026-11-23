# Tenant Context Flow in File Upload System

## Overview

This document explains how tenant context flows through the MAAGI file upload system to ensure proper security isolation and access control.

## Tenant Context Flow Architecture

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   HTTP Request  │    │   Authentication │    │  Authorization  │
│   + JWT Token   │───►│    Middleware    │───►│   & Validation  │
└─────────────────┘    └──────────────────┘    └─────────────────┘
                                │                        │
                                ▼                        ▼
                        ┌──────────────────┐    ┌─────────────────┐
                        │   User Claims    │    │  Tenant Context │
                        │   Extraction     │    │   Validation    │
                        └──────────────────┘    └─────────────────┘
                                │                        │
                                ▼                        ▼
                        ┌──────────────────┐    ┌─────────────────┐
                        │  File Service    │    │   Repository    │
                        │     Layer        │───►│     Layer       │
                        └──────────────────┘    └─────────────────┘
                                                         │
                                                         ▼
                                                ┌─────────────────┐
                                                │    Database     │
                                                │   (Row Level    │
                                                │   Security)     │
                                                └─────────────────┘
```

## 1. Request Entry Point

### JWT Token Structure
```json
{
  "sub": "user_uuid",
  "tenant_id": "tenant_uuid", 
  "email": "user@example.com",
  "roles": ["user", "agent"],
  "iat": 1640995200,
  "exp": 1640998800
}
```

### Authentication Middleware
```go
func AuthenticationMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := extractBearerToken(c)
        claims, err := validateJWT(token)
        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
            c.Abort()
            return
        }
        
        // Store user claims in context
        c.Set("user_claims", claims)
        c.Next()
    }
}
```

## 2. User Claims Extraction

### Secure Handler Implementation
```go
func (h *SecureFileServingHandler) ServeFile(c *gin.Context) {
    // STEP 1: Extract authenticated user context
    userClaims := h.getUserClaimsFromContext(c)
    if userClaims == nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
        return
    }
    
    // userClaims contains:
    // - UserID: domain.ID
    // - TenantID: domain.ID  ← CRITICAL for isolation
    // - Email: string
    // - Roles: []string
}
```

## 3. Multi-Layer Security Validation

### Layer 1: File Service Security Validation
```go
func (h *SecureFileServingHandler) getFileWithSecurity(ctx context.Context, fileID domain.ID, userClaims *UserClaims) (*fileDomain.File, error) {
    // Get file metadata first
    file, err := h.fileService.GetFile(ctx, fileID)
    if err != nil {
        return nil, err
    }

    // LAYER 1: CRITICAL - Validate tenant isolation
    if file.TenantID != userClaims.TenantID {
        // Log security violation
        h.logSecurityViolation("cross_tenant_access_attempt", userClaims, file, "")
        return nil, domain.NewNotFoundError("file", fileID.String()) // Don't reveal existence
    }

    // LAYER 2: Validate user access permissions
    if !h.canUserAccessFile(userClaims, file) {
        return nil, domain.NewAuthorizationError("file_access", "read", userClaims.Roles, "insufficient permissions")
    }

    return file, nil
}
```

### Layer 2: Repository Layer Tenant Filtering
```go
// All repository methods filter by tenant ID
func (r *FileRepository) GetByEntity(ctx context.Context, entityType string, entityID, tenantID domain.ID) ([]*domain.File, error) {
    var files []*domain.File
    
    // SQL Query with tenant filtering
    query := `
        SELECT * FROM files 
        WHERE tenant_id = ? 
          AND entity_type = ? 
          AND entity_id = ? 
          AND file_status = 'active'
    `
    
    err := r.db.Where(query, tenantID, entityType, entityID).Find(&files).Error
    return files, err
}
```

### Layer 3: Database Row Level Security (Optional)
```sql
-- Enable RLS on files table
ALTER TABLE files ENABLE ROW LEVEL SECURITY;

-- Policy: Users can only access files from their tenant
CREATE POLICY tenant_isolation ON files
    FOR ALL
    TO application_role
    USING (tenant_id = current_setting('app.current_tenant_id')::uuid);
```

## 4. Access Control Matrix

### Tenant Isolation Rules

| User Role | Same Tenant | Different Tenant | Public Files | Private Files |
|-----------|-------------|------------------|--------------|---------------|
| **Admin** | ✅ All Access | ❌ No Access | ✅ Yes | ✅ Yes |
| **Agent** | ✅ Most Files | ❌ No Access | ✅ Yes | ✅ Limited |
| **User**  | ✅ Own + Public | ❌ No Access | ✅ Yes | ✅ Own Only |

### Implementation
```go
func (h *SecureFileServingHandler) canUserAccessFile(userClaims *UserClaims, file *fileDomain.File) bool {
    // 1. CRITICAL: Tenant isolation - users can only access files from their tenant
    if file.TenantID != userClaims.TenantID {
        return false
    }

    // 2. Public files - accessible to all users in the same tenant
    if file.IsPublic {
        return true
    }

    // 3. File owner - always has access to their own files
    if file.UploadedBy == userClaims.UserID {
        return true
    }

    // 4. Admin role - can access all files in their tenant
    if userClaims.HasRole("admin") {
        return true
    }

    // 5. Agent role - can access most files in their tenant
    if userClaims.HasRole("agent") {
        return h.canAgentAccessFile(userClaims, file)
    }

    // 6. Entity-specific access validation
    if file.EntityType != nil && file.EntityID != nil {
        return h.canUserAccessEntity(userClaims, *file.EntityType, *file.EntityID)
    }

    // 7. Default: deny access
    return false
}
```

## 5. Entity-Level Access Control

### Property Files
```go
func (h *SecureFileServingHandler) canUserAccessProperty(userClaims *UserClaims, propertyID domain.ID) bool {
    // Query property service to check ownership/access
    property, err := h.propertyService.GetProperty(context.Background(), propertyID, userClaims.TenantID)
    if err != nil {
        return false
    }
    
    // Property owner has access
    if property.OwnerID == userClaims.UserID {
        return true
    }
    
    // Agents/admins have access to tenant properties
    if userClaims.HasRole("admin") || userClaims.HasRole("agent") {
        return true
    }
    
    // Check if user has been granted specific property access
    return h.propertyService.HasUserAccess(context.Background(), propertyID, userClaims.UserID, userClaims.TenantID)
}
```

## 6. Security Logging and Monitoring

### Security Violation Logging
```go
func (h *SecureFileServingHandler) logSecurityViolation(violation string, userClaims *UserClaims, file *fileDomain.File, additionalInfo string) {
    if h.logger != nil {
        h.logger.Error("SECURITY VIOLATION: "+violation,
            domain.Field{Key: "violation_type", Value: violation},
            domain.Field{Key: "user_id", Value: userClaims.UserID.String()},
            domain.Field{Key: "user_tenant_id", Value: userClaims.TenantID.String()},
            domain.Field{Key: "attempted_file_id", Value: file.ID.String()},
            domain.Field{Key: "attempted_file_tenant_id", Value: file.TenantID.String()},
            domain.Field{Key: "client_ip", Value: c.ClientIP()},
            domain.Field{Key: "user_agent", Value: c.Request.UserAgent()},
            domain.Field{Key: "timestamp", Value: time.Now().UTC()},
            domain.Field{Key: "additional_info", Value: additionalInfo})
    }
}
```

### Access Logging
```go
func (h *SecureFileServingHandler) logFileAccess(userClaims *UserClaims, file *fileDomain.File, action string, clientIP string) {
    if h.logger != nil {
        h.logger.Info("File access", 
            domain.Field{Key: "action", Value: action},
            domain.Field{Key: "user_id", Value: userClaims.UserID.String()},
            domain.Field{Key: "tenant_id", Value: userClaims.TenantID.String()},
            domain.Field{Key: "file_id", Value: file.ID.String()},
            domain.Field{Key: "file_tenant_id", Value: file.TenantID.String()},
            domain.Field{Key: "file_category", Value: string(file.FileCategory)},
            domain.Field{Key: "is_public", Value: file.IsPublic},
            domain.Field{Key: "client_ip", Value: clientIP})
    }
}
```

## 7. File Upload Security

### Upload Process with Tenant Context
```go
func (h *PropertyFileHandler) UploadPropertyImage(c *gin.Context) {
    // Extract user claims
    userClaims := middleware.GetUserClaimsFromContext(c)
    if userClaims == nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
        return
    }

    // Validate property belongs to user's tenant
    property, err := h.propertyService.GetProperty(c.Request.Context(), propertyID, userClaims.TenantID)
    if err != nil {
        // Property not found or not in user's tenant
        c.JSON(http.StatusNotFound, gin.H{"error": "property not found"})
        return
    }

    // Upload file with tenant context
    uploadReq := services.UploadFileRequest{
        // ... other fields
        UploadedBy:   userClaims.UserID,    // File owner
        TenantID:     userClaims.TenantID,  // CRITICAL: Tenant isolation
        EntityType:   "property",
        EntityID:     &propertyID,
    }

    result, err := h.fileService.UploadFile(c.Request.Context(), uploadReq)
    // File is now permanently associated with the tenant
}
```

## 8. Signed URL Security

### Tenant-Aware Signed URLs
```go
func (h *SecureFileServingHandler) generateSecureSignedURL(ctx context.Context, file *fileDomain.File, expiry time.Duration, userClaims *UserClaims) (string, error) {
    // Generate base signed URL
    baseURL, err := h.fileService.GetFileURL(ctx, file.ID, expiry)
    if err != nil {
        return "", err
    }

    // Embed tenant context in the URL for additional security
    tenantToken := h.generateTenantToken(file.ID, userClaims.TenantID, userClaims.UserID, expiry)
    
    separator := "&"
    if !strings.Contains(baseURL, "?") {
        separator = "?"
    }
    
    return fmt.Sprintf("%s%stenant_token=%s", baseURL, separator, tenantToken), nil
}
```

## 9. Critical Security Checkpoints

### ✅ Properly Implemented
1. **File Domain Model**: Every file has required `TenantID` field
2. **Repository Layer**: All queries filter by tenant ID
3. **Upload Process**: Files created with authenticated user's tenant context
4. **Database Indexes**: Optimized for tenant-scoped queries

### ❌ Security Gaps (Fixed)
1. **File Serving Handlers**: Added tenant validation to all endpoints
2. **File Service Methods**: Updated to require and validate tenant context  
3. **Access Control**: Implemented comprehensive role-based access matrix
4. **Security Logging**: Added violation tracking and access monitoring

## 10. Testing Tenant Security

### Comprehensive Test Coverage
```go
func TestTenantIsolation_CrossTenantAccessDenied(t *testing.T) {
    // User from Tenant A tries to access file from Tenant B - should fail
    // Admin from Tenant A tries to access file from Tenant B - should fail  
    // Public files still respect tenant boundaries
}

func TestRoleBasedAccess(t *testing.T) {
    // Property owner can access property files
    // Property agent can access property files
    // Regular user cannot access others' property files
    // Admin can access all tenant files (but not cross-tenant)
}
```

## 11. Monitoring and Alerting

### Security Metrics to Monitor
- Cross-tenant access attempts (should always be 0)
- Failed authentication attempts per tenant
- Unusual file access patterns
- Files accessed without proper permissions

### Alert Conditions
```yaml
# Zero tolerance for cross-tenant access
- alert: CrossTenantFileAccess
  expr: security_violations{type="cross_tenant_access_attempt"} > 0
  for: 0m
  labels:
    severity: critical
  annotations:
    summary: "CRITICAL: Cross-tenant file access attempt detected"

# High number of access denials per user
- alert: SuspiciousFileAccess  
  expr: file_access_denied_per_user_5m > 10
  for: 2m
  labels:
    severity: warning
  annotations:
    summary: "Suspicious file access pattern detected"
```

## Conclusion

The tenant context flows through multiple security layers:

1. **Authentication**: JWT token validation extracts user and tenant context
2. **Handler Layer**: Validates tenant access before processing requests  
3. **Service Layer**: Enforces business rules with tenant context
4. **Repository Layer**: Filters all database queries by tenant ID
5. **Database Layer**: Optional row-level security for additional protection

This multi-layered approach ensures that tenant isolation is maintained at every level, preventing data leaks and unauthorized access across tenant boundaries.