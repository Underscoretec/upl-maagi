# MAAGI Storage

## S3 Storage Implementation

### Overview

MAAGI implements production-ready S3-compatible storage for documents, property images, and files. The system supports multiple storage backends with automatic fallback and comprehensive security features.

### Supported Storage Backends

**AWS S3** (Production)

- Full AWS S3 support with encryption, versioning, lifecycle policies
- CloudWatch monitoring and metrics
- Cross-region replication for disaster recovery

**Garage** (Development/Self-Hosted)

- S3-compatible self-hosted storage
- Lightweight alternative for development
- Default for local development environment

**MinIO** (Alternative S3-Compatible)

- High-performance S3-compatible storage
- On-premises deployment option

**Local Filesystem** (Fallback)

- Development fallback when S3 unavailable
- Automatic detection and configuration

### Storage Path Structure

All files are organized with tenant isolation and temporal organization:

```
s3://bucket/tenants/{tenant_id}/{category}/{year}/{month}/{day}/{hash}_{filename}.ext

Example:
s3://maagi-documents/tenants/550e8400-e29b-41d4-a716-446655440001/documents/2025/01/15/a3f2d8e1_invoice-001.pdf
```

**Benefits**:

- Tenant isolation at path level
- Easy backup/restore by tenant
- Temporal organization for lifecycle policies
- Collision prevention with MD5 hash prefix

### Configuration

#### Development (Garage)

```bash
# .env.local
S3_ACCESS_KEY_ID=GK92f9df95c81d9e68a5eec0cf
S3_SECRET_ACCESS_KEY=2bba9a13414ba4af7a0215d3d9790cf1667d065be89d27f804c0cafdb91cdb4c
S3_ENDPOINT=http://localhost:3902
S3_REGION=garage
S3_USE_SSL=false
S3_FORCE_PATH_STYLE=true
S3_BUCKET_DOCUMENTS=maagi-storage
```

#### Production (AWS S3)

```bash
# .env.production
S3_ACCESS_KEY_ID=AKIAXXXXXXXXXXXXXXXX
S3_SECRET_ACCESS_KEY=xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
S3_REGION=us-east-1
S3_USE_SSL=true
S3_BUCKET_DOCUMENTS=maagi-documents-prod
S3_BUCKET_PROPERTIES=maagi-property-images-prod
```

#### Automatic Storage Detection

The application automatically selects the appropriate storage backend:

1. If `S3_ACCESS_KEY_ID` and `S3_SECRET_ACCESS_KEY` are set → Use S3/Garage/MinIO
2. Otherwise → Fall back to local filesystem storage

### Essential S3 Commands

```bash
# Run S3 integration tests
./scripts/test-s3-integration.sh

# Or manually with credentials
export S3_ACCESS_KEY_ID=GK92...
export S3_SECRET_ACCESS_KEY=2bba...
export S3_ENDPOINT=http://localhost:3902
export S3_REGION=garage
go test -v ./internal/modules/documents/...

# Build migration tool
go build -o bin/file-migrate ./cmd/file-migrate

# Migrate files to S3 (Development/Garage)
./bin/file-migrate \
  -source-path=./uploads \
  -dest-bucket=maagi-storage \
  -dest-endpoint=http://localhost:3902 \
  -dest-region=garage \
  -dest-access-key=$S3_ACCESS_KEY_ID \
  -dest-secret-key=$S3_SECRET_ACCESS_KEY \
  -dest-use-ssl=false \
  -workers=10

# Migrate to AWS S3 (Production)
./bin/file-migrate \
  -source-path=/var/maagi/uploads \
  -dest-bucket=maagi-documents-prod \
  -dest-region=us-east-1 \
  -dest-access-key=$S3_ACCESS_KEY_ID \
  -dest-secret-key=$S3_SECRET_ACCESS_KEY \
  -dest-use-ssl=true \
  -workers=20 \
  -verify-checksums=true

# Check S3 storage health
curl http://localhost:8080/health/storage

# List files in Garage bucket
aws --endpoint-url http://localhost:3902 s3 ls s3://maagi-storage --recursive

# List files in AWS S3
aws s3 ls s3://maagi-documents-prod --recursive
```

### Security Features

**Multi-Tenant Isolation**

- Path-based isolation: Files stored in tenant-specific directories
- Metadata validation: Tenant ID stored in S3 object metadata
- Access validation: `ValidateTenantAccess()` on every file operation
- Cross-tenant protection: Automatic denial of unauthorized access

**Encryption**

- **At Rest**: AES-256 server-side encryption (SSE-S3 or SSE-KMS)
- **In Transit**: TLS 1.2+ for all S3 communication
- **Pre-signed URLs**: Temporary access with configurable expiration (default 1 hour)

**Access Control**

- Private ACLs by default
- IAM-based access control for AWS S3
- Bucket policies enforcing SSL-only access
- Public access blocked at bucket level

### Key Features

**Concurrent Operations**

- Parallel uploads with configurable worker pools
- Thread-safe operations
- Connection pooling for optimal performance

**Reliability**

- Retry logic with exponential backoff
- Circuit breaker pattern with fallback
- Checksum verification (MD5)
- Multipart upload for large files (>5MB)

**Migration Tool**

- Resume capability with state persistence
- Parallel processing (configurable workers)
- Dry-run mode for testing
- Progress tracking and reporting
- Retry failed files
- Checksum verification

### Implementation Details

**Storage Service Interface**

```go
type StorageService interface {
    UploadFile(ctx, UploadRequest) (*UploadResult, error)
    DownloadFile(ctx, storagePath) (io.ReadCloser, error)
    DeleteFile(ctx, storagePath) error
    GetFileURL(ctx, storagePath, expiry) (string, error)
    ValidateTenantAccess(ctx, storagePath, tenantID) error
    FileExists(ctx, storagePath) (bool, error)
    GetFileInfo(ctx, storagePath) (*FileInfo, error)
}
```

**Implementations**

- `S3Storage`: AWS S3 and S3-compatible (Garage, MinIO)
- `LocalStorage`: Local filesystem for development
- `MinIOStorage`: MinIO-specific optimizations

### Performance Benchmarks

| Operation             | File Size   | Duration   | Throughput |
| --------------------- | ----------- | ---------- | ---------- |
| Upload (small)        | 100 KB      | 8-12 ms    | ~8 MB/s    |
| Upload (large)        | 5 MB        | 120-150 ms | ~35 MB/s   |
| Download (small)      | 100 KB      | 5-8 ms     | ~12 MB/s   |
| Download (large)      | 5 MB        | 80-100 ms  | ~50 MB/s   |
| Concurrent (10 files) | 100 KB each | 45-60 ms   | N/A        |

### Documentation

**Complete Documentation**: `docs/implementation/s3-support/`

**Phase Documentation**:

- `PHASE_1_REQUIREMENTS_DESIGN.md`: Architecture and requirements
- `PHASE_2_CONFIGURATION_SETUP.md`: Environment configuration
- `PHASE_3_STORAGE_SERVICE_ENHANCEMENT.md`: Service implementation
- `PHASE_4_MODULE_INTEGRATION.md`: Module integration
- `PHASE_5_MIGRATION_UTILITIES.md`: Migration tool
- `PHASE_6_TESTING_VALIDATION.md`: Testing and validation
- `PHASE_7_PRODUCTION_DOCUMENTATION.md`: AWS S3 production setup

**Quick References**:

- `IMPLEMENTATION_COMPLETE.md`: Complete implementation summary
- `OPERATIONS_QUICK_REFERENCE.md`: Day-to-day operations
- `MIGRATION_QUICK_START.md`: Quick migration guide
- `TEST_BUCKET_FIX.md`: Test setup and troubleshooting

### Integration with Modules

**Documents Module**

- PDF generation with automatic S3 upload
- Template storage and retrieval
- Document version management

**Property Module** (Future)

- Property image storage
- Document attachments
- Virtual tour media

**Files Module**

- General file upload/download
- Tenant-scoped file management
- Pre-signed URL generation for secure access

### Troubleshooting

**Common Issues**:

1. **Tests failing with bucket errors**

   - Ensure Garage is running: `podman ps | grep garage`
   - Use existing bucket: `export S3_BUCKET_DOCUMENTS=maagi-storage`
   - See `TEST_BUCKET_FIX.md` for details

2. **Access denied errors**

   - Verify credentials: `aws sts get-caller-identity`
   - Check IAM permissions in production
   - Confirm access key has required permissions

3. **Connection timeout**

   - Check S3 endpoint accessibility: `curl http://localhost:3902`
   - Verify network connectivity to AWS S3 in production
   - Increase timeout: `S3_REQUEST_TIMEOUT=300s`

4. **Migration failures**
   - Resume from state file: `./bin/file-migrate -state-file=migration-state.json -resume`
   - Retry failed files: `./bin/file-migrate -state-file=migration-state.json -retry-failed`
   - Check migration logs for specific errors

**For detailed troubleshooting**: See `PHASE_7_PRODUCTION_DOCUMENTATION.md` and `OPERATIONS_QUICK_REFERENCE.md`
