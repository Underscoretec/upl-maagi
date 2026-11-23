# S3 Storage Implementation Plan with Garage

## Executive Summary

This document outlines the comprehensive implementation plan for integrating S3-compatible object storage using Garage (https://garagehq.deuxfleurs.fr/) into the MAAGI real estate management system. The plan covers migration from the current file storage implementation to a robust, scalable S3-based solution suitable for development, staging, and production environments.

## Table of Contents

1. [Current State Analysis](#current-state-analysis)
2. [Garage S3 Overview](#garage-s3-overview)
3. [Architecture Design](#architecture-design)
4. [Implementation Phases](#implementation-phases)
5. [Configuration Management](#configuration-management)
6. [Testing Strategy](#testing-strategy)
7. [Migration Plan](#migration-plan)
8. [Rollback Strategy](#rollback-strategy)
9. [Monitoring and Observability](#monitoring-and-observability)
10. [Success Criteria](#success-criteria)

---

## Current State Analysis

### Existing Implementation

**Location**: `/internal/modules/files/infrastructure/storage/`

**Current Storage Implementations**:
1. **S3Storage** (`s3_storage.go`) - AWS S3 SDK v1 implementation
   - ✅ Already supports S3-compatible services (MinIO, Garage)
   - ✅ Tenant-aware path structure
   - ✅ Pre-signed URL generation
   - ✅ Metadata support
   - ✅ Security validation

2. **MinIOStorage** (`minio_storage.go`) - MinIO-specific implementation (if exists)

**Modules Using File Storage**:
- **Documents Module**: PDF generation, template storage
- **Files Module**: General file uploads, property documents
- **Property Module**: Property images, documents
- **Invoice Module**: PDF invoice generation
- **Rental Module**: Lease documents, contracts

### Current Gaps

1. ❌ **No Local S3 in Development**: Developers rely on external S3/MinIO or local filesystem
2. ❌ **Configuration Complexity**: Multiple storage backends with different configurations
3. ❌ **Testing Challenges**: Difficult to test S3 functionality locally
4. ❌ **Production Readiness**: Need lightweight S3-compatible solution for production

---

## Garage S3 Overview

### What is Garage?

**Garage** is a lightweight, self-hosted, S3-compatible object storage server designed for geo-distributed deployments.

**Key Features**:
- ✅ **S3-Compatible**: Full AWS S3 API compatibility
- ✅ **Lightweight**: Written in Rust, minimal resource usage
- ✅ **Geo-Replication**: Built-in multi-datacenter replication
- ✅ **Self-Hosted**: No vendor lock-in, complete data control
- ✅ **Easy Setup**: Single binary, minimal configuration
- ✅ **Development Friendly**: Perfect for local development with single-node mode

**Official Documentation**: https://garagehq.deuxfleurs.fr/

### Why Garage for MAAGI?

1. **Development**: Lightweight, easy local setup, perfect for docker-compose
2. **Production**: Self-hosted, no AWS costs, full S3 compatibility
3. **Scalability**: Can scale from single node to geo-distributed cluster
4. **Compatibility**: Works with existing S3Storage implementation (no code changes)
5. **Privacy**: Self-hosted, data stays in Senegal/Africa for compliance

---

## Architecture Design

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    MAAGI Application                         │
│  ┌────────────┐  ┌────────────┐  ┌────────────┐            │
│  │ Documents  │  │   Files    │  │  Property  │            │
│  │  Module    │  │  Module    │  │  Module    │            │
│  └─────┬──────┘  └─────┬──────┘  └─────┬──────┘            │
│        │                │                │                   │
│        └────────────────┴────────────────┘                   │
│                         │                                    │
│              ┌──────────▼──────────┐                        │
│              │  StorageService     │                        │
│              │   Interface         │                        │
│              └──────────┬──────────┘                        │
│                         │                                    │
│              ┌──────────▼──────────┐                        │
│              │    S3Storage        │                        │
│              │  (AWS SDK Go v1)    │                        │
│              └──────────┬──────────┘                        │
└────────────────────────┼────────────────────────────────────┘
                         │
                         │ S3 API
                         │
         ┌───────────────┼───────────────┐
         │               │               │
    ┌────▼────┐    ┌────▼────┐    ┌────▼────┐
    │ Garage  │    │  MinIO  │    │  AWS S3 │
    │  (Dev)  │    │ (Stage) │    │  (Prod) │
    └─────────┘    └─────────┘    └─────────┘
```

### Storage Path Structure

**Tenant-Aware Organization**:
```
s3://maagi-storage/
├── tenants/
│   ├── {tenant-id}/
│   │   ├── documents/
│   │   │   ├── 2025/
│   │   │   │   ├── 01/
│   │   │   │   │   ├── {hash}_{invoice-123}.pdf
│   │   │   │   │   └── {hash}_{contract-456}.pdf
│   │   ├── templates/
│   │   │   └── invoice-template-v1.hbs
│   │   ├── properties/
│   │   │   ├── images/
│   │   │   └── documents/
│   │   └── attachments/
│   └── {another-tenant-id}/
└── system/
    ├── default-templates/
    └── assets/
```

### Bucket Strategy

**Option 1: Single Bucket (Recommended for Development)**
- Bucket: `maagi-storage`
- Pros: Simpler configuration, easier development
- Cons: Less granular access control

**Option 2: Multi-Bucket (Recommended for Production)**
- Buckets: `maagi-documents`, `maagi-properties`, `maagi-templates`
- Pros: Better organization, granular permissions
- Cons: More configuration complexity

---

## Implementation Phases

### Phase 1: Garage Setup (Week 1)

**Deliverables**:
- ✅ Garage added to `docker-compose.dev.yml`
- ✅ Garage configuration file created
- ✅ Initialization scripts for buckets and access keys
- ✅ Health checks and monitoring

**Tasks**:
1. [x] Add Garage service to docker-compose
2. [ ] Create Garage initialization script
3. [ ] Configure default buckets
4. [ ] Generate access keys for development
5. [ ] Document Garage admin commands
6. [ ] Test Garage S3 API with AWS CLI

**Files to Create**:
- `docker/scripts/init-garage.sh` - Bucket initialization
- `docker/scripts/garage-admin.sh` - Admin helper script
- `.env.local` - Garage credentials (not committed)

---

### Phase 2: Configuration Update (Week 1-2)

**Deliverables**:
- Updated configuration system for S3 storage
- Environment-specific storage configs
- Backward compatibility maintained

**Tasks**:
1. [ ] Add S3 configuration to `configs/development.yaml`
2. [ ] Add S3 configuration to `configs/production.yaml`
3. [ ] Add S3 configuration to `configs/staging.yaml`
4. [ ] Update `.env.example` with S3 variables
5. [ ] Create S3 configuration struct
6. [ ] Implement configuration loader

**Configuration Structure**:
```yaml
storage:
  type: s3  # or "local" for backward compatibility
  s3:
    region: garage
    endpoint: http://localhost:3902
    access_key_id: ${S3_ACCESS_KEY_ID}
    secret_access_key: ${S3_SECRET_ACCESS_KEY}
    use_ssl: false
    force_path_style: true
    bucket_documents: maagi-documents
    bucket_properties: maagi-properties
    bucket_templates: maagi-templates
    default_bucket: maagi-storage
```

---

### Phase 3: Storage Service Enhancement (Week 2)

**Deliverables**:
- Enhanced S3Storage implementation
- Bucket management utilities
- Improved error handling

**Tasks**:
1. [ ] Review existing `S3Storage` implementation
2. [ ] Add bucket initialization logic
3. [ ] Implement bucket existence checking
4. [ ] Add bucket creation on-demand
5. [ ] Enhance error handling for Garage-specific errors
6. [ ] Add retry logic for transient failures
7. [ ] Implement connection pooling

**Files to Modify**:
- `internal/modules/files/infrastructure/storage/s3_storage.go`

**New Files**:
- `internal/modules/files/infrastructure/storage/bucket_manager.go`
- `internal/modules/files/infrastructure/storage/s3_utils.go`

---

### Phase 4: Module Integration (Week 2-3)

**Deliverables**:
- All modules using S3 storage
- Migration from local filesystem (if applicable)
- Integration tests passing

**Modules to Update**:

#### 4.1 Documents Module
**Location**: `/internal/modules/documents/`

**Changes Required**:
- Update PDF storage path generation
- Use S3 for template storage
- Pre-signed URLs for document download
- Bulk operations for document cleanup

**Files to Modify**:
- `application/services/document_generation_service.go`
- `infrastructure/storage/` (if exists)

#### 4.2 Files Module
**Location**: `/internal/modules/files/`

**Changes Required**:
- Already using S3Storage interface ✅
- Verify all file operations use S3
- Add file migration utilities

#### 4.3 Property Module
**Location**: `/internal/modules/property/`

**Changes Required**:
- Property image uploads to S3
- Property document storage
- Image resize/optimization before upload

**Files to Modify**:
- `presentation/routes/property_file_routes.go`
- Image upload handlers

#### 4.4 Invoice Module
**Location**: `/internal/modules/invoice/`

**Changes Required**:
- PDF invoice storage to S3
- Invoice template caching
- Pre-signed URLs for invoice download

---

### Phase 5: Migration Utilities (Week 3)

**Deliverables**:
- Data migration scripts
- Progress tracking
- Rollback capability

**Tasks**:
1. [ ] Create file migration script (local → S3)
2. [ ] Implement progress tracking and logging
3. [ ] Add verification/validation
4. [ ] Create rollback mechanism
5. [ ] Document migration process
6. [ ] Test with sample data

**New Files**:
- `scripts/migrate-to-s3.go` - Main migration script
- `scripts/verify-s3-migration.go` - Verification script
- `scripts/rollback-s3-migration.go` - Rollback script

**Migration Script Features**:
- Tenant-by-tenant migration
- Checkpointing (resume from failure)
- Parallel upload (configurable workers)
- Integrity verification (MD5 checksums)
- Dry-run mode
- Progress reporting

---

### Phase 6: Testing (Week 3-4)

**Deliverables**:
- Comprehensive test suite
- Integration tests
- Performance benchmarks

**Test Categories**:

#### 6.1 Unit Tests
- S3Storage methods
- Bucket manager
- Path generation
- Tenant isolation

#### 6.2 Integration Tests
- Document generation → S3 storage
- File upload → S3 storage
- Pre-signed URL generation
- Multi-part uploads

#### 6.3 Performance Tests
- Upload throughput
- Download speed
- Concurrent operations
- Large file handling (>100MB)

#### 6.4 Security Tests
- Tenant isolation
- Access control
- Pre-signed URL expiry
- Cross-tenant access prevention

**New Test Files**:
- `internal/modules/files/infrastructure/storage/s3_storage_integration_test.go`
- `internal/modules/documents/infrastructure/s3_integration_test.go`
- `test/performance/s3_storage_benchmark_test.go`

---

### Phase 7: Documentation (Week 4)

**Deliverables**:
- Developer guide
- Operations manual
- Troubleshooting guide

**Documents to Create**:
- `docs/implementation/s3-support/02-DEVELOPER-GUIDE.md`
- `docs/implementation/s3-support/03-OPERATIONS-MANUAL.md`
- `docs/implementation/s3-support/04-TROUBLESHOOTING.md`
- `docs/user-guides/S3-STORAGE-GUIDE.md`

---

### Phase 8: Production Deployment (Week 4-5)

**Deliverables**:
- Production Garage setup
- Monitoring and alerting
- Backup and disaster recovery

**Tasks**:
1. [ ] Set up Garage cluster for production
2. [ ] Configure geo-replication (if applicable)
3. [ ] Set up monitoring (Prometheus/Grafana)
4. [ ] Configure alerting rules
5. [ ] Implement backup strategy
6. [ ] Test disaster recovery
7. [ ] Production deployment checklist

---

## Configuration Management

### Environment Variables

**Development (.env.local)**:
```bash
# Garage S3 Configuration
S3_ENDPOINT=http://localhost:3902
S3_REGION=garage
S3_ACCESS_KEY_ID=garage_access_key_dev
S3_SECRET_ACCESS_KEY=garage_secret_key_dev_change_me
S3_USE_SSL=false
S3_FORCE_PATH_STYLE=true
S3_BUCKET_DOCUMENTS=maagi-documents
S3_BUCKET_PROPERTIES=maagi-properties
S3_BUCKET_TEMPLATES=maagi-templates
S3_DEFAULT_BUCKET=maagi-storage

# Garage Admin
GARAGE_ADMIN_TOKEN=admin_token_change_me_in_production
GARAGE_RPC_SECRET=supersecretgaragerpcsecretkeythatnobodyknows
```

**Production (.env.production)**:
```bash
# Production Garage S3 Configuration
S3_ENDPOINT=https://s3.maagi.example.com
S3_REGION=sn-dakar-1
S3_ACCESS_KEY_ID=${VAULT_S3_ACCESS_KEY}
S3_SECRET_ACCESS_KEY=${VAULT_S3_SECRET_KEY}
S3_USE_SSL=true
S3_FORCE_PATH_STYLE=true
S3_BUCKET_DOCUMENTS=maagi-prod-documents
S3_BUCKET_PROPERTIES=maagi-prod-properties
S3_BUCKET_TEMPLATES=maagi-prod-templates
```

### Application Configuration

**File**: `configs/development.yaml`
```yaml
storage:
  type: s3
  s3:
    region: garage
    endpoint: http://localhost:3902
    use_ssl: false
    force_path_style: true
    buckets:
      documents: maagi-documents
      properties: maagi-properties
      templates: maagi-templates
    default_acl: private
    upload_timeout: 5m
    download_timeout: 5m
    max_retries: 3
    retry_delay: 1s
```

---

## Testing Strategy

### Test Pyramid

```
        ┌─────────────┐
        │   E2E Tests │ - Full workflow tests
        │   (10%)     │
        └─────────────┘
       ┌───────────────┐
       │ Integration   │ - S3 operations with Garage
       │ Tests (30%)   │
       └───────────────┘
      ┌─────────────────┐
      │   Unit Tests    │ - Storage logic, path generation
      │    (60%)        │
      └─────────────────┘
```

### Test Scenarios

#### Scenario 1: Document Upload
```
Given: A tenant wants to upload a PDF document
When: Document is generated and uploaded to S3
Then:
  - File is stored in correct tenant path
  - Metadata includes tenant_id
  - File is retrievable with pre-signed URL
  - Cross-tenant access is denied
```

#### Scenario 2: Large File Upload
```
Given: A property image larger than 100MB
When: File is uploaded using multipart upload
Then:
  - Upload completes successfully
  - File integrity is maintained (MD5 match)
  - Pre-signed URL works for download
```

#### Scenario 3: Concurrent Uploads
```
Given: 100 concurrent file upload requests
When: All uploads are processed
Then:
  - All files are stored successfully
  - No race conditions occur
  - Upload throughput meets SLA (>10MB/s)
```

---

## Migration Plan

### Pre-Migration Checklist

- [ ] Garage service running and healthy
- [ ] Buckets created and configured
- [ ] Access keys generated
- [ ] Migration scripts tested on sample data
- [ ] Backup of existing files created
- [ ] Downtime window scheduled (if needed)
- [ ] Rollback plan documented
- [ ] Team trained on new system

### Migration Steps

#### Step 1: Preparation (T-7 days)
1. Audit existing files
2. Calculate storage requirements
3. Test migration script on staging
4. Document file inventory

#### Step 2: Staging Migration (T-3 days)
1. Run migration on staging environment
2. Verify all files migrated
3. Test application functionality
4. Measure performance

#### Step 3: Production Migration (T-0)
1. **Option A: Zero-Downtime Migration**
   - Enable dual-write mode (local + S3)
   - Migrate existing files in background
   - Switch read path to S3
   - Disable local writes
   - Verify and cleanup

2. **Option B: Scheduled Downtime**
   - Schedule maintenance window (2-4 hours)
   - Stop application
   - Run migration script
   - Verify migration
   - Start application with S3 config
   - Monitor and validate

#### Step 4: Validation (T+1 day)
1. Verify all files accessible
2. Check file counts match
3. Test all file operations
4. Monitor error rates
5. Gather user feedback

#### Step 5: Cleanup (T+7 days)
1. Archive old files
2. Remove migration scripts
3. Update documentation
4. Decommission old storage

---

## Rollback Strategy

### Rollback Triggers

- Migration failure rate >5%
- Critical application errors
- Data integrity issues
- Performance degradation >50%

### Rollback Procedure

#### Immediate Rollback (< 1 hour)
1. Stop application
2. Revert configuration to use local storage
3. Restart application
4. Verify functionality
5. Incident post-mortem

#### Delayed Rollback (1-24 hours)
1. Enable dual-read mode (S3 + local fallback)
2. Copy missing files from backup
3. Gradually restore local storage priority
4. Monitor error rates
5. Full rollback if issues persist

---

## Monitoring and Observability

### Metrics to Track

**Storage Metrics**:
- `storage_upload_duration_seconds` - Upload latency
- `storage_download_duration_seconds` - Download latency
- `storage_upload_size_bytes` - Upload size histogram
- `storage_operations_total{operation, status}` - Operation counters
- `storage_errors_total{operation, error_type}` - Error counters

**Garage-Specific Metrics**:
- Garage exposes Prometheus metrics on `/metrics` endpoint (port 3900)
- `garage_replication_factor` - Replication status
- `garage_api_request_duration_seconds` - API latency
- `garage_block_count` - Number of stored blocks
- `garage_bytes_stored` - Total storage usage

### Alerting Rules

```yaml
# Prometheus alerting rules
groups:
  - name: garage_storage
    rules:
      - alert: HighStorageErrorRate
        expr: rate(storage_errors_total[5m]) > 0.01
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High storage error rate detected"

      - alert: SlowStorageOperations
        expr: histogram_quantile(0.99, storage_upload_duration_seconds) > 30
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "Storage operations are slow (p99 > 30s)"

      - alert: GarageDown
        expr: up{job="garage"} == 0
        for: 2m
        labels:
          severity: critical
        annotations:
          summary: "Garage S3 service is down"
```

### Logging

**Structured Logging Format**:
```json
{
  "timestamp": "2025-01-15T10:30:00Z",
  "level": "info",
  "service": "storage",
  "operation": "upload_file",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
  "file_path": "tenants/.../invoice-123.pdf",
  "size_bytes": 245678,
  "duration_ms": 145,
  "status": "success"
}
```

---

## Success Criteria

### Functional Requirements

- ✅ All file operations work with S3 (upload, download, delete)
- ✅ Tenant isolation maintained
- ✅ Pre-signed URLs work correctly
- ✅ File metadata preserved
- ✅ Large file uploads supported (multipart)

### Performance Requirements

- ✅ Upload latency p99 < 5 seconds (files < 10MB)
- ✅ Download latency p99 < 3 seconds (files < 10MB)
- ✅ Concurrent operations support (>100 concurrent uploads)
- ✅ Storage throughput >50MB/s

### Reliability Requirements

- ✅ Error rate < 0.1%
- ✅ 99.9% uptime for Garage service
- ✅ Data durability: zero file loss
- ✅ Backup and recovery tested

### Security Requirements

- ✅ Tenant isolation enforced
- ✅ Access control working
- ✅ Encryption at rest (if configured)
- ✅ Secure credential management

---

## Timeline

| Phase | Duration | Start | End |
|-------|----------|-------|-----|
| Phase 1: Garage Setup | 3 days | Week 1 | Week 1 |
| Phase 2: Configuration | 3 days | Week 1 | Week 2 |
| Phase 3: Storage Enhancement | 4 days | Week 2 | Week 2 |
| Phase 4: Module Integration | 5 days | Week 2 | Week 3 |
| Phase 5: Migration Utilities | 4 days | Week 3 | Week 3 |
| Phase 6: Testing | 5 days | Week 3 | Week 4 |
| Phase 7: Documentation | 2 days | Week 4 | Week 4 |
| Phase 8: Production Deployment | 3 days | Week 4 | Week 5 |
| **Total** | **29 days (~6 weeks)** | | |

---

## Risk Management

### Identified Risks

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| Garage compatibility issues | High | Low | Test with sample data early |
| Data migration failures | High | Medium | Comprehensive backup, checkpointing |
| Performance degradation | Medium | Medium | Load testing, tuning |
| Developer learning curve | Low | Medium | Documentation, training |
| Production incidents | High | Low | Staged rollout, monitoring |

---

## Next Steps

1. **Immediate** (This Week):
   - [ ] Review and approve this implementation plan
   - [ ] Start Phase 1: Garage setup
   - [ ] Create Garage initialization scripts

2. **Short-term** (Next 2 Weeks):
   - [ ] Complete Phases 2-4
   - [ ] Begin integration testing
   - [ ] Document developer workflows

3. **Medium-term** (Next Month):
   - [ ] Complete all phases
   - [ ] Production deployment
   - [ ] Post-deployment monitoring

---

## Appendix

### A. Garage Resources

- **Official Website**: https://garagehq.deuxfleurs.fr/
- **Documentation**: https://garagehq.deuxfleurs.fr/documentation/
- **GitHub**: https://git.deuxfleurs.fr/Deuxfleurs/garage
- **Community**: Matrix chat, mailing list

### B. AWS S3 SDK Resources

- **AWS SDK for Go V1**: https://docs.aws.amazon.com/sdk-for-go/api/service/s3/
- **S3 API Reference**: https://docs.aws.amazon.com/AmazonS3/latest/API/

### C. Reference Implementations

- **MinIO Integration**: `internal/modules/files/infrastructure/storage/minio_storage.go`
- **S3 Integration**: `internal/modules/files/infrastructure/storage/s3_storage.go`

---

**Document Version**: 1.0
**Last Updated**: 2025-01-15
**Author**: Claude Code
**Status**: Draft - Pending Review
