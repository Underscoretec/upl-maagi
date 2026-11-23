# Phase 7: Production Documentation

## Overview
Complete documentation for deploying and operating the S3 storage implementation in production environments. This guide covers AWS S3 setup, monitoring, security, and operational procedures.

## Table of Contents
1. [Production Prerequisites](#production-prerequisites)
2. [AWS S3 Configuration](#aws-s3-configuration)
3. [Environment Variables](#environment-variables)
4. [Security Configuration](#security-configuration)
5. [Monitoring & Alerts](#monitoring--alerts)
6. [Backup & Disaster Recovery](#backup--disaster-recovery)
7. [Migration to Production](#migration-to-production)
8. [Troubleshooting Guide](#troubleshooting-guide)
9. [Performance Tuning](#performance-tuning)

---

## Production Prerequisites

### AWS Account Setup
- [ ] AWS Account with appropriate billing setup
- [ ] IAM user with programmatic access
- [ ] S3 service access enabled
- [ ] CloudWatch access for monitoring
- [ ] Cost allocation tags configured

### Infrastructure Requirements
- [ ] PostgreSQL database with migration schema applied
- [ ] Application servers with network access to S3
- [ ] SSL/TLS certificates for secure communication
- [ ] Backup storage for disaster recovery
- [ ] Monitoring infrastructure (Prometheus/Grafana)

### Network Configuration
- [ ] Outbound HTTPS (443) access to AWS S3 endpoints
- [ ] VPC endpoints configured (optional, for private connectivity)
- [ ] DNS resolution for AWS services
- [ ] Firewall rules allowing S3 traffic

---

## AWS S3 Configuration

### 1. Create S3 Buckets

#### Document Storage Bucket
```bash
# Using AWS CLI
aws s3 mb s3://maagi-documents-prod --region us-east-1

# Configure bucket versioning
aws s3api put-bucket-versioning \
  --bucket maagi-documents-prod \
  --versioning-configuration Status=Enabled

# Enable encryption
aws s3api put-bucket-encryption \
  --bucket maagi-documents-prod \
  --server-side-encryption-configuration '{
    "Rules": [{
      "ApplyServerSideEncryptionByDefault": {
        "SSEAlgorithm": "AES256"
      },
      "BucketKeyEnabled": true
    }]
  }'

# Configure lifecycle rules
aws s3api put-bucket-lifecycle-configuration \
  --bucket maagi-documents-prod \
  --lifecycle-configuration file://lifecycle-config.json
```

**lifecycle-config.json**:
```json
{
  "Rules": [
    {
      "Id": "ArchiveOldDocuments",
      "Status": "Enabled",
      "Filter": {
        "Prefix": "tenants/"
      },
      "Transitions": [
        {
          "Days": 90,
          "StorageClass": "STANDARD_IA"
        },
        {
          "Days": 365,
          "StorageClass": "GLACIER"
        }
      ]
    },
    {
      "Id": "DeleteIncompleteUploads",
      "Status": "Enabled",
      "Filter": {},
      "AbortIncompleteMultipartUpload": {
        "DaysAfterInitiation": 7
      }
    }
  ]
}
```

#### Property Images Bucket
```bash
aws s3 mb s3://maagi-property-images-prod --region us-east-1

# Same configuration as documents bucket
# Apply versioning, encryption, lifecycle rules
```

### 2. IAM User and Policy

#### Create IAM User
```bash
aws iam create-user --user-name maagi-s3-app

# Create access key
aws iam create-access-key --user-name maagi-s3-app > s3-credentials.json

# IMPORTANT: Save credentials securely
cat s3-credentials.json | jq '{AccessKeyId, SecretAccessKey}'
```

#### IAM Policy (maagi-s3-policy.json)
```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DocumentsBucketAccess",
      "Effect": "Allow",
      "Action": [
        "s3:PutObject",
        "s3:GetObject",
        "s3:DeleteObject",
        "s3:ListBucket",
        "s3:GetObjectVersion",
        "s3:DeleteObjectVersion"
      ],
      "Resource": [
        "arn:aws:s3:::maagi-documents-prod",
        "arn:aws:s3:::maagi-documents-prod/*"
      ]
    },
    {
      "Sid": "PropertyImagesBucketAccess",
      "Effect": "Allow",
      "Action": [
        "s3:PutObject",
        "s3:GetObject",
        "s3:DeleteObject",
        "s3:ListBucket",
        "s3:GetObjectVersion"
      ],
      "Resource": [
        "arn:aws:s3:::maagi-property-images-prod",
        "arn:aws:s3:::maagi-property-images-prod/*"
      ]
    },
    {
      "Sid": "GeneratePresignedURLs",
      "Effect": "Allow",
      "Action": [
        "s3:GetObject"
      ],
      "Resource": [
        "arn:aws:s3:::maagi-documents-prod/*",
        "arn:aws:s3:::maagi-property-images-prod/*"
      ]
    }
  ]
}
```

#### Attach Policy
```bash
aws iam put-user-policy \
  --user-name maagi-s3-app \
  --policy-name MaagiS3Access \
  --policy-document file://maagi-s3-policy.json
```

### 3. Bucket Policies

#### Block Public Access (Required)
```bash
aws s3api put-public-access-block \
  --bucket maagi-documents-prod \
  --public-access-block-configuration \
    "BlockPublicAcls=true,IgnorePublicAcls=true,BlockPublicPolicy=true,RestrictPublicBuckets=true"

aws s3api put-public-access-block \
  --bucket maagi-property-images-prod \
  --public-access-block-configuration \
    "BlockPublicAcls=true,IgnorePublicAcls=true,BlockPublicPolicy=true,RestrictPublicBuckets=true"
```

#### Bucket Policy for Secure Access
```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "EnforceSSLOnly",
      "Effect": "Deny",
      "Principal": "*",
      "Action": "s3:*",
      "Resource": [
        "arn:aws:s3:::maagi-documents-prod",
        "arn:aws:s3:::maagi-documents-prod/*"
      ],
      "Condition": {
        "Bool": {
          "aws:SecureTransport": "false"
        }
      }
    }
  ]
}
```

Apply bucket policy:
```bash
aws s3api put-bucket-policy \
  --bucket maagi-documents-prod \
  --policy file://bucket-policy.json
```

### 4. CORS Configuration (If Required)

**cors-config.json**:
```json
{
  "CORSRules": [
    {
      "AllowedOrigins": ["https://maagi.yourcompany.com"],
      "AllowedMethods": ["GET", "PUT", "POST"],
      "AllowedHeaders": ["*"],
      "ExposeHeaders": ["ETag"],
      "MaxAgeSeconds": 3600
    }
  ]
}
```

Apply CORS:
```bash
aws s3api put-bucket-cors \
  --bucket maagi-documents-prod \
  --cors-configuration file://cors-config.json
```

---

## Environment Variables

### Production Environment Configuration

Create `.env.production`:
```bash
# S3 Configuration
S3_ACCESS_KEY_ID=AKIAXXXXXXXXXXXXXXXX
S3_SECRET_ACCESS_KEY=xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
S3_REGION=us-east-1
S3_USE_SSL=true
S3_FORCE_PATH_STYLE=false

# Bucket Names
S3_BUCKET_DOCUMENTS=maagi-documents-prod
S3_BUCKET_PROPERTIES=maagi-property-images-prod
S3_BUCKET_GENERAL=maagi-files-prod

# Optional: S3 Endpoint (leave empty for AWS S3)
# S3_ENDPOINT=

# Storage Settings
S3_VERIFY_CHECKSUMS=true
S3_MAX_RETRIES=3
S3_RETRY_DELAY=1s

# Performance Tuning
S3_UPLOAD_CONCURRENCY=5
S3_DOWNLOAD_CONCURRENCY=5
S3_MULTIPART_THRESHOLD=5242880  # 5MB
S3_PART_SIZE=5242880            # 5MB

# Security
S3_PRESIGNED_URL_EXPIRY=3600    # 1 hour in seconds
```

### Kubernetes Secret (Example)
```yaml
apiVersion: v1
kind: Secret
metadata:
  name: maagi-s3-credentials
  namespace: maagi-production
type: Opaque
stringData:
  S3_ACCESS_KEY_ID: "AKIAXXXXXXXXXXXXXXXX"
  S3_SECRET_ACCESS_KEY: "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
  S3_REGION: "us-east-1"
  S3_BUCKET_DOCUMENTS: "maagi-documents-prod"
  S3_BUCKET_PROPERTIES: "maagi-property-images-prod"
```

### Docker Compose (Example)
```yaml
version: '3.8'
services:
  maagi-api:
    image: maagi/api:latest
    environment:
      - S3_ACCESS_KEY_ID=${S3_ACCESS_KEY_ID}
      - S3_SECRET_ACCESS_KEY=${S3_SECRET_ACCESS_KEY}
      - S3_REGION=us-east-1
      - S3_BUCKET_DOCUMENTS=maagi-documents-prod
      - S3_USE_SSL=true
    env_file:
      - .env.production
```

---

## Security Configuration

### 1. Encryption at Rest

#### S3 Server-Side Encryption (SSE-S3)
```bash
# Enable default encryption with AES-256
aws s3api put-bucket-encryption \
  --bucket maagi-documents-prod \
  --server-side-encryption-configuration '{
    "Rules": [{
      "ApplyServerSideEncryptionByDefault": {
        "SSEAlgorithm": "AES256"
      },
      "BucketKeyEnabled": true
    }]
  }'
```

#### S3 Server-Side Encryption with KMS (SSE-KMS)
```bash
# Create KMS key
aws kms create-key \
  --description "MAAGI S3 Encryption Key" \
  --key-policy file://kms-policy.json

# Enable encryption with KMS
aws s3api put-bucket-encryption \
  --bucket maagi-documents-prod \
  --server-side-encryption-configuration '{
    "Rules": [{
      "ApplyServerSideEncryptionByDefault": {
        "SSEAlgorithm": "aws:kms",
        "KMSMasterKeyID": "arn:aws:kms:us-east-1:ACCOUNT-ID:key/KEY-ID"
      },
      "BucketKeyEnabled": true
    }]
  }'
```

### 2. Encryption in Transit

All S3 communication uses HTTPS (TLS 1.2+):
```go
// Enforced in S3Storage configuration
s3Config := storage.S3Config{
    UseSSL: true,  // Always true in production
    // ...
}
```

### 3. Access Logging

Enable S3 access logging:
```bash
# Create logging bucket
aws s3 mb s3://maagi-s3-logs-prod

# Enable logging
aws s3api put-bucket-logging \
  --bucket maagi-documents-prod \
  --bucket-logging-status '{
    "LoggingEnabled": {
      "TargetBucket": "maagi-s3-logs-prod",
      "TargetPrefix": "documents-access-logs/"
    }
  }'
```

### 4. Tenant Isolation Validation

The S3 implementation enforces tenant isolation at multiple levels:

#### Path-Based Isolation
```
s3://bucket/tenants/{tenant_id}/{category}/{year}/{month}/{day}/{hash}_{filename}
```

#### Metadata-Based Isolation
```go
// All uploads include tenant metadata
metadata["tenant-id"] = tenantID
metadata["uploaded-by"] = userID
```

#### Validation on Access
```go
// ValidateTenantAccess ensures cross-tenant access is blocked
err := storageService.ValidateTenantAccess(ctx, storagePath, requestingTenantID)
```

---

## Monitoring & Alerts

### 1. CloudWatch Metrics

#### Enable S3 Request Metrics
```bash
aws s3api put-bucket-metrics-configuration \
  --bucket maagi-documents-prod \
  --id EntireBucket \
  --metrics-configuration '{
    "Id": "EntireBucket",
    "Filter": {
      "Prefix": ""
    }
  }'
```

#### Key Metrics to Monitor
- **BucketSizeBytes**: Total bucket size
- **NumberOfObjects**: Total object count
- **AllRequests**: Total API requests
- **GetRequests**: Download operations
- **PutRequests**: Upload operations
- **4xxErrors**: Client errors (permissions, not found)
- **5xxErrors**: Server errors
- **FirstByteLatency**: Time to first byte
- **TotalRequestLatency**: Complete request time

### 2. CloudWatch Alarms

#### High Error Rate Alarm
```bash
aws cloudwatch put-metric-alarm \
  --alarm-name maagi-s3-high-error-rate \
  --alarm-description "Alert when S3 error rate exceeds threshold" \
  --metric-name 4xxErrors \
  --namespace AWS/S3 \
  --statistic Sum \
  --period 300 \
  --threshold 100 \
  --comparison-operator GreaterThanThreshold \
  --evaluation-periods 2 \
  --dimensions Name=BucketName,Value=maagi-documents-prod
```

#### Storage Growth Alarm
```bash
aws cloudwatch put-metric-alarm \
  --alarm-name maagi-s3-storage-growth \
  --alarm-description "Alert on rapid storage growth" \
  --metric-name BucketSizeBytes \
  --namespace AWS/S3 \
  --statistic Average \
  --period 86400 \
  --threshold 107374182400  # 100GB
  --comparison-operator GreaterThanThreshold \
  --evaluation-periods 1 \
  --dimensions Name=BucketName,Value=maagi-documents-prod Name=StorageType,Value=StandardStorage
```

### 3. Application Metrics

#### Prometheus Metrics (Already Implemented)
```go
// Metrics exposed by the application
s3_upload_duration_seconds{bucket="maagi-documents-prod"}
s3_download_duration_seconds{bucket="maagi-documents-prod"}
s3_operation_errors_total{operation="upload",bucket="maagi-documents-prod"}
s3_presigned_url_generation_total{bucket="maagi-documents-prod"}
```

#### Grafana Dashboard
```json
{
  "dashboard": {
    "title": "MAAGI S3 Operations",
    "panels": [
      {
        "title": "Upload Success Rate",
        "targets": [{
          "expr": "rate(s3_upload_duration_seconds_count[5m])"
        }]
      },
      {
        "title": "Average Upload Duration",
        "targets": [{
          "expr": "histogram_quantile(0.95, rate(s3_upload_duration_seconds_bucket[5m]))"
        }]
      },
      {
        "title": "Error Rate by Operation",
        "targets": [{
          "expr": "rate(s3_operation_errors_total[5m])"
        }]
      }
    ]
  }
}
```

### 4. Health Checks

#### Application Health Endpoint
```go
// GET /health/storage
{
  "status": "healthy",
  "checks": {
    "s3_connectivity": "ok",
    "bucket_access": "ok",
    "last_upload": "2025-01-15T10:30:00Z"
  }
}
```

#### Monitoring Script
```bash
#!/bin/bash
# scripts/monitor-s3-health.sh

# Test S3 connectivity
aws s3 ls s3://maagi-documents-prod --region us-east-1 > /dev/null 2>&1
if [ $? -eq 0 ]; then
  echo "✅ S3 connectivity: OK"
else
  echo "❌ S3 connectivity: FAILED"
  # Send alert
fi

# Check bucket size
SIZE=$(aws s3api list-objects-v2 --bucket maagi-documents-prod \
  --query 'sum(Contents[].Size)' --output text)
echo "Bucket size: $SIZE bytes"

# Check recent uploads
RECENT=$(aws s3api list-objects-v2 --bucket maagi-documents-prod \
  --query 'sort_by(Contents,&LastModified)[-1].LastModified' --output text)
echo "Most recent upload: $RECENT"
```

---

## Backup & Disaster Recovery

### 1. Versioning (Already Enabled)
```bash
# Verify versioning is enabled
aws s3api get-bucket-versioning --bucket maagi-documents-prod
```

### 2. Cross-Region Replication

#### Create Replication Bucket
```bash
aws s3 mb s3://maagi-documents-backup --region us-west-2
```

#### Configure Replication
```json
{
  "Role": "arn:aws:iam::ACCOUNT-ID:role/s3-replication-role",
  "Rules": [
    {
      "Status": "Enabled",
      "Priority": 1,
      "DeleteMarkerReplication": { "Status": "Enabled" },
      "Filter": { "Prefix": "" },
      "Destination": {
        "Bucket": "arn:aws:s3:::maagi-documents-backup",
        "ReplicationTime": {
          "Status": "Enabled",
          "Time": { "Minutes": 15 }
        },
        "Metrics": {
          "Status": "Enabled",
          "EventThreshold": { "Minutes": 15 }
        }
      }
    }
  ]
}
```

### 3. Point-in-Time Recovery

With versioning enabled, recovery to any point:
```bash
# List all versions of a file
aws s3api list-object-versions \
  --bucket maagi-documents-prod \
  --prefix tenants/TENANT-ID/documents/

# Restore specific version
aws s3api get-object \
  --bucket maagi-documents-prod \
  --key tenants/TENANT-ID/documents/file.pdf \
  --version-id VERSION-ID \
  file-restored.pdf
```

### 4. Backup Strategy

#### Daily Metadata Backup
```bash
#!/bin/bash
# scripts/backup-s3-metadata.sh

BACKUP_DATE=$(date +%Y%m%d)
BACKUP_FILE="s3-inventory-${BACKUP_DATE}.json"

# Export S3 inventory
aws s3api list-objects-v2 \
  --bucket maagi-documents-prod \
  --output json > "$BACKUP_FILE"

# Upload to backup bucket
aws s3 cp "$BACKUP_FILE" s3://maagi-backups/metadata/

echo "Metadata backup completed: $BACKUP_FILE"
```

#### Database Backup Integration
```sql
-- Backup document references
COPY (
  SELECT
    id,
    document_number,
    storage_path,
    file_size,
    created_at
  FROM documents.documents
) TO '/tmp/document-references.csv' WITH CSV HEADER;
```

---

## Migration to Production

### Pre-Migration Checklist
- [ ] AWS S3 buckets created and configured
- [ ] IAM credentials generated and tested
- [ ] Environment variables configured
- [ ] Migration tool compiled: `go build -o bin/file-migrate ./cmd/file-migrate`
- [ ] Test migration with small dataset
- [ ] Production database backup completed
- [ ] Maintenance window scheduled
- [ ] Rollback plan documented

### Migration Steps

#### 1. Dry Run
```bash
./bin/file-migrate \
  -source-type=local \
  -source-path=/var/maagi/uploads \
  -dest-type=s3 \
  -dest-bucket=maagi-documents-prod \
  -dest-region=us-east-1 \
  -dest-access-key=$S3_ACCESS_KEY_ID \
  -dest-secret-key=$S3_SECRET_ACCESS_KEY \
  -dest-use-ssl=true \
  -workers=10 \
  -verify-checksums=true \
  -dry-run
```

#### 2. Pilot Migration (Single Tenant)
```bash
# Migrate one tenant's data
./bin/file-migrate \
  -source-type=local \
  -source-path=/var/maagi/uploads/tenants/550e8400-e29b-41d4-a716-446655440001 \
  -dest-type=s3 \
  -dest-bucket=maagi-documents-prod \
  -dest-region=us-east-1 \
  -dest-access-key=$S3_ACCESS_KEY_ID \
  -dest-secret-key=$S3_SECRET_ACCESS_KEY \
  -dest-use-ssl=true \
  -workers=5 \
  -verify-checksums=true
```

#### 3. Verify Pilot Migration
```bash
# Check uploaded files
aws s3 ls s3://maagi-documents-prod/tenants/550e8400-e29b-41d4-a716-446655440001/ --recursive

# Verify file count matches
LOCAL_COUNT=$(find /var/maagi/uploads/tenants/550e8400-e29b-41d4-a716-446655440001 -type f | wc -l)
S3_COUNT=$(aws s3 ls s3://maagi-documents-prod/tenants/550e8400-e29b-41d4-a716-446655440001/ --recursive | wc -l)
echo "Local: $LOCAL_COUNT, S3: $S3_COUNT"
```

#### 4. Full Migration
```bash
# Run complete migration
./bin/file-migrate \
  -source-type=local \
  -source-path=/var/maagi/uploads \
  -dest-type=s3 \
  -dest-bucket=maagi-documents-prod \
  -dest-region=us-east-1 \
  -dest-access-key=$S3_ACCESS_KEY_ID \
  -dest-secret-key=$S3_SECRET_ACCESS_KEY \
  -dest-use-ssl=true \
  -workers=20 \
  -verify-checksums=true \
  -batch-size=1000 \
  -state-file=/var/maagi/migration-state.json
```

#### 5. Update Application Configuration
```bash
# Update environment variables
export S3_ACCESS_KEY_ID=AKIAXXXXXXXXXXXXXXXX
export S3_SECRET_ACCESS_KEY=xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
export S3_REGION=us-east-1
export S3_BUCKET_DOCUMENTS=maagi-documents-prod
export S3_USE_SSL=true

# Restart application
systemctl restart maagi-api
```

#### 6. Verification
```bash
# Test document upload via API
curl -X POST http://localhost:8080/api/v1/documents/generate \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "tenant_id": "550e8400-e29b-41d4-a716-446655440001",
    "document_type": "invoice",
    "template_id": "ce2eef7a-0196-4608-a242-769b43eaf5bf",
    "data": {...}
  }'

# Verify file in S3
aws s3 ls s3://maagi-documents-prod/tenants/550e8400-e29b-41d4-a716-446655440001/documents/ --recursive | tail -5
```

### Post-Migration Tasks
- [ ] Verify all tenants' files migrated successfully
- [ ] Update database storage_path references if needed
- [ ] Run application health checks
- [ ] Monitor error logs for S3-related issues
- [ ] Archive local files (do not delete immediately)
- [ ] Document migration completion time and statistics
- [ ] Update runbooks with new S3 operations

---

## Troubleshooting Guide

### Issue 1: Access Denied Errors

**Symptoms**:
```
AccessDenied: Access Denied
status code: 403
```

**Possible Causes**:
1. Incorrect IAM credentials
2. Missing IAM permissions
3. Bucket policy restrictions
4. Cross-region access issues

**Solutions**:
```bash
# Verify credentials
aws sts get-caller-identity

# Test bucket access
aws s3 ls s3://maagi-documents-prod

# Check IAM user permissions
aws iam list-user-policies --user-name maagi-s3-app
aws iam get-user-policy --user-name maagi-s3-app --policy-name MaagiS3Access

# Verify bucket policy
aws s3api get-bucket-policy --bucket maagi-documents-prod
```

### Issue 2: Slow Upload/Download Performance

**Symptoms**:
- Uploads taking longer than expected
- Timeouts during large file transfers

**Solutions**:
```bash
# Increase timeout in application config
S3_REQUEST_TIMEOUT=300s  # 5 minutes

# Increase part size for multipart uploads
S3_MULTIPART_THRESHOLD=10485760  # 10MB
S3_PART_SIZE=10485760            # 10MB

# Increase worker concurrency
S3_UPLOAD_CONCURRENCY=10
S3_DOWNLOAD_CONCURRENCY=10
```

**Check network connectivity**:
```bash
# Test S3 endpoint latency
time aws s3 ls s3://maagi-documents-prod

# Check DNS resolution
nslookup s3.us-east-1.amazonaws.com
```

### Issue 3: Checksum Mismatch Warnings

**Symptoms**:
```
WARNING: Checksum mismatch for large file upload
```

**Cause**: Multipart uploads use different ETag calculation

**Solution**:
- This is expected behavior for files uploaded using multipart upload (>5MB)
- Verification is still performed during upload
- Can be safely ignored or disable checksum verification for large files

### Issue 4: Migration Failures

**Symptoms**:
- Migration stops unexpectedly
- Some files not migrated

**Solutions**:
```bash
# Resume migration using state file
./bin/file-migrate \
  -state-file=/var/maagi/migration-state.json \
  -resume

# Check migration state
cat /var/maagi/migration-state.json | jq '{total: .total_files, success: .success_files, failed: .failed_files}'

# Retry failed files only
./bin/file-migrate \
  -state-file=/var/maagi/migration-state.json \
  -retry-failed
```

### Issue 5: High S3 Costs

**Symptoms**:
- Unexpected AWS bill increases
- High number of S3 requests

**Investigation**:
```bash
# Check request metrics
aws cloudwatch get-metric-statistics \
  --namespace AWS/S3 \
  --metric-name AllRequests \
  --dimensions Name=BucketName,Value=maagi-documents-prod \
  --start-time 2025-01-01T00:00:00Z \
  --end-time 2025-01-31T23:59:59Z \
  --period 86400 \
  --statistics Sum

# Check storage class distribution
aws s3api list-objects-v2 \
  --bucket maagi-documents-prod \
  --query 'Contents[].{Key:Key,StorageClass:StorageClass,Size:Size}' \
  --output table
```

**Optimization**:
- Review lifecycle policies
- Implement object caching
- Use CloudFront for frequently accessed files
- Enable S3 Intelligent-Tiering

---

## Performance Tuning

### 1. Connection Pooling
```go
// internal/modules/files/infrastructure/storage/s3_storage.go
sess, err := session.NewSession(&aws.Config{
    Region: aws.String(config.Region),
    MaxRetries: aws.Int(3),
    HTTPClient: &http.Client{
        Transport: &http.Transport{
            MaxIdleConns:        100,
            MaxIdleConnsPerHost: 100,
            IdleConnTimeout:     90 * time.Second,
        },
        Timeout: 30 * time.Second,
    },
})
```

### 2. Multipart Upload Tuning
```bash
# For large documents (>100MB), increase part size
S3_MULTIPART_THRESHOLD=104857600  # 100MB
S3_PART_SIZE=20971520             # 20MB parts
S3_MAX_UPLOAD_PARTS=1000          # Maximum parts
```

### 3. Caching Pre-signed URLs
```go
// Cache pre-signed URLs to reduce generation overhead
type URLCache struct {
    urls sync.Map  // thread-safe cache
    ttl  time.Duration
}

func (c *URLCache) GetOrGenerate(key string, generator func() (string, error)) (string, error) {
    if cached, ok := c.urls.Load(key); ok {
        return cached.(string), nil
    }

    url, err := generator()
    if err == nil {
        c.urls.Store(key, url)
        time.AfterFunc(c.ttl, func() { c.urls.Delete(key) })
    }
    return url, err
}
```

### 4. Request Rate Limiting
```go
// Implement rate limiting to avoid S3 throttling
import "golang.org/x/time/rate"

type S3Storage struct {
    limiter *rate.Limiter
    // ...
}

func NewS3Storage(config S3Config) *S3Storage {
    return &S3Storage{
        limiter: rate.NewLimiter(rate.Limit(3500), 100),  // 3500 req/s, burst 100
        // ...
    }
}

func (s *S3Storage) UploadFile(ctx context.Context, req UploadRequest) (*UploadResult, error) {
    if err := s.limiter.Wait(ctx); err != nil {
        return nil, err
    }
    // ... upload logic
}
```

### 5. Monitoring Performance
```bash
# CloudWatch Insights query for performance analysis
aws logs insights --log-group-name /aws/s3/maagi-documents-prod \
  --start-time $(date -u -d '1 hour ago' +%s) \
  --end-time $(date -u +%s) \
  --query-string '
    fields @timestamp, operation, @duration
    | filter operation = "PUT" or operation = "GET"
    | stats avg(@duration) as avg_duration,
             max(@duration) as max_duration,
             count() as request_count by operation
  '
```

---

## Production Deployment Checklist

### Pre-Deployment
- [ ] AWS S3 buckets created and configured
- [ ] IAM user and policies configured
- [ ] Encryption enabled (SSE-S3 or SSE-KMS)
- [ ] Versioning enabled on all buckets
- [ ] Lifecycle policies configured
- [ ] Access logging enabled
- [ ] CloudWatch alarms configured
- [ ] Backup and replication configured
- [ ] Environment variables set
- [ ] Application tested with production S3

### Deployment
- [ ] Database migration completed
- [ ] File migration completed and verified
- [ ] Application configuration updated
- [ ] Health checks passing
- [ ] Monitoring dashboards operational
- [ ] Error logs reviewed

### Post-Deployment
- [ ] Monitor S3 metrics for 24 hours
- [ ] Verify all file operations working
- [ ] Check error rates and latencies
- [ ] Review AWS costs
- [ ] Update documentation with production details
- [ ] Archive local files (retain for 30 days)
- [ ] Conduct post-deployment review

---

## Cost Optimization

### Estimated Monthly Costs (Example)

#### Scenario: 1000 tenants, 50GB documents
- **Storage (Standard)**: 50GB × $0.023/GB = $1.15
- **Storage (IA after 90 days)**: 30GB × $0.0125/GB = $0.38
- **Requests (PUT)**: 100,000 × $0.005/1000 = $0.50
- **Requests (GET)**: 500,000 × $0.0004/1000 = $0.20
- **Data Transfer Out**: 10GB × $0.09/GB = $0.90
- **Total**: ~$3.13/month

### Optimization Strategies
1. **Lifecycle Policies**: Move to IA/Glacier after 90/365 days
2. **Intelligent-Tiering**: Automatic cost optimization
3. **CloudFront**: Reduce data transfer costs
4. **Request Optimization**: Batch operations, caching
5. **Compression**: Compress files before upload (if applicable)

---

## Summary

Phase 7 provides comprehensive production documentation covering:
- ✅ AWS S3 bucket setup and configuration
- ✅ IAM security and permissions
- ✅ Environment variable management
- ✅ Encryption and security best practices
- ✅ Monitoring and alerting setup
- ✅ Backup and disaster recovery
- ✅ Production migration procedures
- ✅ Troubleshooting guide
- ✅ Performance tuning recommendations
- ✅ Cost optimization strategies

**Status**: Production deployment ready ✅

The S3 implementation is now fully documented and ready for production deployment to AWS S3.
