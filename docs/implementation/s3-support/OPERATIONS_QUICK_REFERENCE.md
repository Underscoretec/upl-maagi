# S3 Storage - Operations Quick Reference

Quick reference guide for day-to-day operations of the MAAGI S3 storage system.

---

## Environment Setup

### Development (Garage)
```bash
export S3_ACCESS_KEY_ID=GK92f9df95c81d9e68a5eec0cf
export S3_SECRET_ACCESS_KEY=2bba9a13414ba4af7a0215d3d9790cf1667d065be89d27f804c0cafdb91cdb4c
export S3_ENDPOINT=http://localhost:3902
export S3_REGION=garage
export S3_USE_SSL=false
export S3_BUCKET_DOCUMENTS=maagi-documents-test
```

### Production (AWS S3)
```bash
export S3_ACCESS_KEY_ID=AKIAXXXXXXXXXXXXXXXX
export S3_SECRET_ACCESS_KEY=xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
export S3_REGION=us-east-1
export S3_USE_SSL=true
export S3_BUCKET_DOCUMENTS=maagi-documents-prod
```

---

## Common Operations

### Start Application with S3
```bash
# Development (Garage)
make run-local

# Production
./bin/maagi-api
```

### Run Tests
```bash
# All S3 integration tests
./scripts/test-s3-integration.sh

# Or manually
export S3_ACCESS_KEY_ID=GK92...
export S3_SECRET_ACCESS_KEY=2bba...
export S3_ENDPOINT=http://localhost:3902
export S3_REGION=garage
go test -v ./internal/modules/documents/infrastructure
```

### Check Storage Health
```bash
# Application health endpoint
curl http://localhost:8080/health/storage

# AWS S3 bucket access
aws s3 ls s3://maagi-documents-prod --region us-east-1

# Garage bucket access
aws --endpoint-url http://localhost:3902 s3 ls s3://maagi-documents-test
```

---

## File Migration

### Quick Migration (Development)
```bash
./bin/file-migrate \
  -source-path=./uploads \
  -dest-bucket=maagi-documents-test \
  -dest-endpoint=http://localhost:3902 \
  -dest-region=garage \
  -dest-access-key=$S3_ACCESS_KEY_ID \
  -dest-secret-key=$S3_SECRET_ACCESS_KEY \
  -dest-use-ssl=false \
  -workers=10
```

### Production Migration
```bash
# Dry run first
./bin/file-migrate \
  -source-path=/var/maagi/uploads \
  -dest-bucket=maagi-documents-prod \
  -dest-region=us-east-1 \
  -dest-access-key=$S3_ACCESS_KEY_ID \
  -dest-secret-key=$S3_SECRET_ACCESS_KEY \
  -dest-use-ssl=true \
  -dry-run

# Actual migration
./bin/file-migrate \
  -source-path=/var/maagi/uploads \
  -dest-bucket=maagi-documents-prod \
  -dest-region=us-east-1 \
  -dest-access-key=$S3_ACCESS_KEY_ID \
  -dest-secret-key=$S3_SECRET_ACCESS_KEY \
  -dest-use-ssl=true \
  -workers=20 \
  -verify-checksums=true \
  -state-file=/var/maagi/migration-state.json
```

### Resume Failed Migration
```bash
./bin/file-migrate \
  -state-file=/var/maagi/migration-state.json \
  -resume
```

---

## Troubleshooting

### Check Credentials
```bash
# Verify AWS credentials
aws sts get-caller-identity

# Test bucket access
aws s3 ls s3://maagi-documents-prod
```

### View Application Logs
```bash
# Check for S3 errors
tail -f /var/log/maagi/app.log | grep -i "s3\|storage"

# Docker/Podman logs
podman logs maagi-api | grep -i "s3\|storage"
```

### Check S3 Connectivity
```bash
# AWS S3
curl -I https://s3.us-east-1.amazonaws.com

# Garage
curl -I http://localhost:3902
```

### View Migration Status
```bash
cat /var/maagi/migration-state.json | jq '{
  total: .total_files,
  success: .success_files,
  failed: .failed_files,
  in_progress: .in_progress_files
}'
```

---

## Monitoring

### CloudWatch Metrics (AWS)
```bash
# Request count
aws cloudwatch get-metric-statistics \
  --namespace AWS/S3 \
  --metric-name AllRequests \
  --dimensions Name=BucketName,Value=maagi-documents-prod \
  --start-time $(date -u -d '1 hour ago' +%Y-%m-%dT%H:%M:%S) \
  --end-time $(date -u +%Y-%m-%dT%H:%M:%S) \
  --period 300 \
  --statistics Sum

# Error rate
aws cloudwatch get-metric-statistics \
  --namespace AWS/S3 \
  --metric-name 4xxErrors \
  --dimensions Name=BucketName,Value=maagi-documents-prod \
  --start-time $(date -u -d '1 hour ago' +%Y-%m-%dT%H:%M:%S) \
  --end-time $(date -u +%Y-%m-%dT%H:%M:%S) \
  --period 300 \
  --statistics Sum
```

### Application Metrics
```bash
# Prometheus metrics
curl http://localhost:9090/metrics | grep s3_

# Example metrics:
# s3_upload_duration_seconds
# s3_download_duration_seconds
# s3_operation_errors_total
```

---

## File Operations

### List Files for Tenant
```bash
# AWS S3
aws s3 ls s3://maagi-documents-prod/tenants/550e8400-e29b-41d4-a716-446655440001/ --recursive

# Garage
aws --endpoint-url http://localhost:3902 s3 ls s3://maagi-documents-test/tenants/550e8400-e29b-41d4-a716-446655440001/ --recursive
```

### Download Specific File
```bash
# AWS S3
aws s3 cp s3://maagi-documents-prod/tenants/TENANT-ID/documents/2025/01/15/file.pdf ./

# Garage
aws --endpoint-url http://localhost:3902 s3 cp s3://maagi-documents-test/tenants/TENANT-ID/documents/2025/01/15/file.pdf ./
```

### Check File Exists
```bash
# AWS S3
aws s3 ls s3://maagi-documents-prod/tenants/TENANT-ID/documents/2025/01/15/file.pdf

# Garage
aws --endpoint-url http://localhost:3902 s3 ls s3://maagi-documents-test/tenants/TENANT-ID/documents/2025/01/15/file.pdf
```

### Get Bucket Size
```bash
# AWS S3
aws s3 ls s3://maagi-documents-prod --recursive --summarize | grep "Total Size"

# Garage
aws --endpoint-url http://localhost:3902 s3 ls s3://maagi-documents-test --recursive --summarize | grep "Total Size"
```

---

## Backup & Recovery

### Create Bucket Backup
```bash
# Sync bucket to backup location
aws s3 sync s3://maagi-documents-prod s3://maagi-documents-backup --source-region us-east-1 --region us-west-2
```

### Restore Specific File Version
```bash
# List versions
aws s3api list-object-versions \
  --bucket maagi-documents-prod \
  --prefix tenants/TENANT-ID/documents/file.pdf

# Restore version
aws s3api get-object \
  --bucket maagi-documents-prod \
  --key tenants/TENANT-ID/documents/file.pdf \
  --version-id VERSION-ID \
  file-restored.pdf
```

### Export File Inventory
```bash
# Create inventory JSON
aws s3api list-objects-v2 \
  --bucket maagi-documents-prod \
  --output json > s3-inventory-$(date +%Y%m%d).json
```

---

## Security

### Verify Bucket Encryption
```bash
aws s3api get-bucket-encryption --bucket maagi-documents-prod
```

### Check Bucket Versioning
```bash
aws s3api get-bucket-versioning --bucket maagi-documents-prod
```

### Review Bucket Policy
```bash
aws s3api get-bucket-policy --bucket maagi-documents-prod | jq .Policy | jq .
```

### Check Public Access Block
```bash
aws s3api get-public-access-block --bucket maagi-documents-prod
```

---

## Performance

### Test Upload Speed
```bash
# Create test file
dd if=/dev/zero of=test-5mb.dat bs=1M count=5

# Upload and time
time aws s3 cp test-5mb.dat s3://maagi-documents-prod/test/

# Clean up
aws s3 rm s3://maagi-documents-prod/test/test-5mb.dat
rm test-5mb.dat
```

### Monitor Request Latency
```bash
# First byte latency
aws cloudwatch get-metric-statistics \
  --namespace AWS/S3 \
  --metric-name FirstByteLatency \
  --dimensions Name=BucketName,Value=maagi-documents-prod \
  --start-time $(date -u -d '1 hour ago' +%Y-%m-%dT%H:%M:%S) \
  --end-time $(date -u +%Y-%m-%dT%H:%M:%S) \
  --period 300 \
  --statistics Average
```

---

## Cost Analysis

### Current Month Costs
```bash
# Get S3 costs for current month
aws ce get-cost-and-usage \
  --time-period Start=$(date -u +%Y-%m-01),End=$(date -u +%Y-%m-%d) \
  --granularity MONTHLY \
  --metrics BlendedCost \
  --filter file://filter.json

# filter.json:
{
  "Dimensions": {
    "Key": "SERVICE",
    "Values": ["Amazon Simple Storage Service"]
  }
}
```

### Storage Class Distribution
```bash
aws s3api list-objects-v2 \
  --bucket maagi-documents-prod \
  --query 'Contents[].{Key:Key,StorageClass:StorageClass,Size:Size}' \
  --output table | head -20
```

---

## Emergency Procedures

### Rollback to Local Storage
```bash
# 1. Stop application
systemctl stop maagi-api

# 2. Update environment
unset S3_ACCESS_KEY_ID
unset S3_SECRET_ACCESS_KEY
export LOCAL_STORAGE_PATH=/var/maagi/uploads
export LOCAL_STORAGE_URL=http://localhost:8080/uploads

# 3. Restart application
systemctl start maagi-api
```

### Disable S3 Integration
```bash
# Remove S3 environment variables
unset S3_ACCESS_KEY_ID
unset S3_SECRET_ACCESS_KEY
unset S3_ENDPOINT
unset S3_REGION
unset S3_BUCKET_DOCUMENTS

# Application will fall back to local storage
systemctl restart maagi-api
```

### Emergency File Recovery
```bash
# If file is deleted, restore from version
aws s3api list-object-versions \
  --bucket maagi-documents-prod \
  --prefix tenants/TENANT-ID/documents/deleted-file.pdf

# Restore latest version
aws s3api get-object \
  --bucket maagi-documents-prod \
  --key tenants/TENANT-ID/documents/deleted-file.pdf \
  --version-id $(aws s3api list-object-versions --bucket maagi-documents-prod --prefix tenants/TENANT-ID/documents/deleted-file.pdf --query 'Versions[0].VersionId' --output text) \
  recovered-file.pdf
```

---

## Useful Scripts

### Daily Health Check
```bash
#!/bin/bash
# scripts/s3-daily-health.sh

echo "=== S3 Health Check $(date) ==="

# Check connectivity
if aws s3 ls s3://maagi-documents-prod > /dev/null 2>&1; then
  echo "✅ S3 connectivity: OK"
else
  echo "❌ S3 connectivity: FAILED"
fi

# Check bucket size
SIZE=$(aws s3api list-objects-v2 --bucket maagi-documents-prod \
  --query 'sum(Contents[].Size)' --output text)
SIZE_GB=$(echo "scale=2; $SIZE / 1073741824" | bc)
echo "Storage size: ${SIZE_GB}GB"

# Check error rate
ERRORS=$(aws cloudwatch get-metric-statistics \
  --namespace AWS/S3 \
  --metric-name 4xxErrors \
  --dimensions Name=BucketName,Value=maagi-documents-prod \
  --start-time $(date -u -d '1 hour ago' +%Y-%m-%dT%H:%M:%S) \
  --end-time $(date -u +%Y-%m-%dT%H:%M:%S) \
  --period 3600 \
  --statistics Sum \
  --query 'Datapoints[0].Sum' \
  --output text)

if [ "$ERRORS" == "0" ] || [ "$ERRORS" == "None" ]; then
  echo "✅ Error rate: OK (0 errors)"
else
  echo "⚠️ Error rate: $ERRORS errors in last hour"
fi

# Recent uploads
RECENT=$(aws s3api list-objects-v2 --bucket maagi-documents-prod \
  --query 'sort_by(Contents,&LastModified)[-1].LastModified' --output text)
echo "Most recent upload: $RECENT"
```

### Cleanup Old Test Files
```bash
#!/bin/bash
# scripts/cleanup-test-files.sh

# Delete test files older than 7 days from test bucket
aws s3api list-objects-v2 \
  --bucket maagi-documents-test \
  --query "Contents[?LastModified<='$(date -u -d '7 days ago' +%Y-%m-%dT%H:%M:%S)'].Key" \
  --output text | xargs -I {} aws s3 rm s3://maagi-documents-test/{}

echo "Cleanup complete"
```

---

## Contacts & Escalation

### Development Team
- **Primary**: Development team lead
- **Backup**: Senior backend engineer

### Infrastructure Team
- **AWS Support**: Enterprise support plan
- **Internal**: Cloud infrastructure team

### Escalation Path
1. Check application logs
2. Verify S3 connectivity and credentials
3. Review CloudWatch metrics and alarms
4. Contact development team
5. Engage AWS support if needed

---

## Quick Links

- **Full Documentation**: `docs/implementation/s3-support/`
- **Phase 7 Guide**: `PHASE_7_PRODUCTION_DOCUMENTATION.md`
- **Testing Guide**: `PHASE_6_TESTING_VALIDATION.md`
- **Migration Guide**: `MIGRATION_QUICK_START.md`
- **Implementation Summary**: `IMPLEMENTATION_COMPLETE.md`

---

**Last Updated**: January 2025
**Maintained By**: Development Team
