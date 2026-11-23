# MAAGI File Upload System - Integration Guide

## Overview

The MAAGI File Upload System provides a comprehensive, production-ready file management solution with multi-tenant security, image processing, CDN integration, and enterprise-grade features.

## 🚀 Quick Start

### 1. Database Setup

Run the database migration to create the files table:

```bash
# Execute the SQL migration
psql -U maagi_user -d maagi_db -f scripts/sql-seeds/10-create-files-table.sql
```

### 2. Environment Configuration

Copy the environment template and configure your settings:

```bash
cp configs/.env.example .env
# Edit .env with your actual configuration values
```

### 3. Start Services

For development:
```bash
# Start with local file storage
docker-compose up -d postgres redis

# Run the application
go run cmd/api/main.go
```

For production:
```bash
# Start all services including MinIO, monitoring
docker-compose -f docker-compose.production.yml up -d
```

## 🏗️ Architecture Overview

```mermaid
graph TB
    Client[Client Application] --> Auth[Auth Middleware]
    Auth --> FileHandler[File Handler]
    Auth --> SecureHandler[Secure File Handler]
    
    FileHandler --> FileService[File Service]
    SecureHandler --> FileService
    
    FileService --> Storage[Storage Service]
    FileService --> ImageProc[Image Processing]
    FileService --> Validation[File Validation]
    
    Storage --> Local[Local Storage]
    Storage --> MinIO[MinIO Storage]
    Storage --> S3[AWS S3 Storage]
    
    SecureHandler --> CDN[CDN Manager]
    CDN --> Cloudflare[Cloudflare]
    CDN --> CloudFront[AWS CloudFront]
```

## 🔐 Security Features

### Multi-Tenant Isolation

Every file operation validates tenant context:

```go
// Example: Secure file access
userClaims := middleware.GetUserClaimsFromContext(c)
file, err := secureHandler.getFileWithSecurity(ctx, fileID, userClaims)
```

### Row-Level Security (RLS)

Database-level tenant isolation:

```sql
-- Set tenant context before operations
SELECT set_current_tenant('tenant-uuid-here');

-- All queries automatically filter by tenant
SELECT * FROM files WHERE file_status = 'active';
```

### Access Control Matrix

| User Role | Same Tenant | Different Tenant | Public Files | Private Files |
|-----------|-------------|------------------|--------------|---------------|
| **Admin** | ✅ Full Access | ❌ No Access | ✅ Yes | ✅ Yes |
| **Agent** | ✅ Most Files | ❌ No Access | ✅ Yes | ✅ Limited |
| **User**  | ✅ Own + Public | ❌ No Access | ✅ Yes | ✅ Own Only |

## 📁 File Storage Options

### Local Storage (Development)

```yaml
file_storage:
  provider: "local"
  local:
    base_path: "./storage"
    url_base: "http://localhost:8080/storage"
```

### MinIO (Self-Hosted)

```yaml
file_storage:
  provider: "minio"
  minio:
    endpoint: "localhost:9000"
    bucket: "maagi-files"
    access_key: "minioadmin"
    secret_key: "minioadmin"
```

### AWS S3 (Production)

```yaml
file_storage:
  provider: "s3"
  s3:
    region: "us-east-1"
    bucket: "maagi-files-production"
    access_key: "${AWS_ACCESS_KEY_ID}"
    secret_key: "${AWS_SECRET_ACCESS_KEY}"
```

## 🖼️ Image Processing

Automatic thumbnail generation and optimization:

```yaml
image_processing:
  enabled: true
  thumbnail_sizes: [150, 300, 600, 1200]
  quality: 85
  max_dimension: 4096
  format: "webp"
```

## 🚀 CDN Integration

### Cloudflare

```yaml
cdn:
  enabled: true
  provider: "cloudflare"
  cloudflare:
    zone_id: "${CLOUDFLARE_ZONE_ID}"
    api_token: "${CLOUDFLARE_API_TOKEN}"
    domain: "cdn.maagi.com"
```

### AWS CloudFront

```yaml
cdn:
  enabled: true
  provider: "cloudfront"
  cloudfront:
    distribution_id: "${CLOUDFRONT_DISTRIBUTION_ID}"
    domain: "cdn.maagi.com"
```

## 🔌 API Endpoints

### File Management

```http
# Upload file
POST /api/v1/files
Authorization: Bearer <token>
Content-Type: multipart/form-data

# Get file metadata
GET /api/v1/files/{fileId}
Authorization: Bearer <token>

# Delete file
DELETE /api/v1/files/{fileId}
Authorization: Bearer <token>
```

### Secure File Serving

```http
# Serve file with security validation
GET /api/v1/secure/files/{fileId}
Authorization: Bearer <token>

# Get thumbnail
GET /api/v1/secure/files/{fileId}/thumbnail
Authorization: Bearer <token>

# Generate signed URL
POST /api/v1/secure/files/{fileId}/signed-url?expires_in=3600
Authorization: Bearer <token>
```

### Property Files

```http
# Upload property image
POST /api/v1/properties/{propertyId}/images
Authorization: Bearer <token>
Content-Type: multipart/form-data

# Upload property document
POST /api/v1/properties/{propertyId}/documents
Authorization: Bearer <token>
Content-Type: multipart/form-data

# Get property images
GET /api/v1/properties/{propertyId}/images
Authorization: Bearer <token>
```

### Public File Access

```http
# Access public files (no authentication required)
GET /api/v1/public/files/path/to/file.jpg
```

## 🧪 Testing

### Unit Tests

```bash
# Test file service
go test ./internal/modules/files/application/services/...

# Test security handlers
go test ./internal/modules/files/presentation/handlers/...

# Test storage implementations
go test ./internal/modules/files/infrastructure/storage/...
```

### Integration Tests

```bash
# Test with PostgreSQL
go test -tags=integration ./internal/modules/files/...

# Test with Podman
./scripts/test-integration-podman.sh
```

### Security Tests

The system includes comprehensive security test suites:

```go
func TestTenantIsolation_CrossTenantAccessDenied(t *testing.T)
func TestRoleBasedAccess_AdminCanAccessAllTenantFiles(t *testing.T)
func TestPublicFileAccess_SameTenantUsersCanAccess(t *testing.T)
```

## 📊 Monitoring

### Health Checks

```http
GET /health        # Application health
GET /ready         # Readiness probe
GET /metrics       # Prometheus metrics
```

### Key Metrics

- File upload success rate
- File access latency
- Storage usage per tenant
- Security violations
- CDN cache hit rates

### Alerts

```yaml
# Zero tolerance for cross-tenant access
- alert: CrossTenantFileAccess
  expr: security_violations{type="cross_tenant_access_attempt"} > 0
  for: 0m
  labels:
    severity: critical
```

## 🛠️ Maintenance

### Database Cleanup

```sql
-- Archive old files (run periodically)
SELECT cleanup_old_files(365); -- Archive files older than 1 year

-- Check storage usage
SELECT * FROM file_usage_stats WHERE tenant_id = 'your-tenant-id';
```

### File System Cleanup

```bash
# Clean up orphaned files (storage files not in database)
go run scripts/cleanup-orphaned-files.go

# Verify file integrity
go run scripts/verify-file-checksums.go
```

## 🚨 Troubleshooting

### Common Issues

1. **File Upload Fails**
   - Check file size limits
   - Verify mime type is allowed
   - Check storage service connectivity

2. **Cross-Tenant Access Error**
   - Verify JWT token has correct tenant_id
   - Check RLS policies are enabled
   - Review security logs

3. **Image Processing Issues**
   - Verify image processing service is running
   - Check disk space for temporary files
   - Review image format support

### Debug Mode

Enable debug logging:

```yaml
logging:
  level: "debug"
  format: "text"
```

## 🔄 Migration Guide

### From Basic File Upload

1. **Database Migration**
   ```bash
   psql -f scripts/sql-seeds/10-create-files-table.sql
   ```

2. **Update Code**
   ```go
   // Old
   fileHandler.GetFile(c)
   
   // New
   secureFileHandler.ServeFile(c) // With tenant validation
   ```

3. **Environment Configuration**
   ```bash
   # Update environment variables
   STORAGE_PROVIDER=s3
   CDN_ENABLED=true
   ```

## 📚 Additional Resources

- [API Reference](./api/file-upload-api.md)
- [Security Analysis](./security/tenant-security-analysis.md)
- [Tenant Context Flow](./security/tenant-context-flow.md)
- [Next Steps Roadmap](./roadmap/next-steps.md)

## ❓ Support

For issues and questions:

1. Check the [troubleshooting guide](#troubleshooting)
2. Review the [security documentation](./security/)
3. Check application logs for detailed error information
4. Verify environment configuration

## 🎯 Production Checklist

Before deploying to production:

- [ ] Database migration completed
- [ ] Environment variables configured
- [ ] SSL certificates installed
- [ ] CDN configured and tested
- [ ] Backup strategy implemented
- [ ] Monitoring dashboards set up
- [ ] Security tests passing
- [ ] Performance tests completed
- [ ] Rate limiting configured
- [ ] File retention policies set