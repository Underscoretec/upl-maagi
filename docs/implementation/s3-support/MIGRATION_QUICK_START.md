# Migration Quick Start - Garage S3

## Prerequisites

Make sure you have:
- ✅ Garage running on `http://localhost:3902`
- ✅ S3 credentials set up
- ✅ Bucket `maagi-documents` created in Garage

## Step 1: Set Environment Variables

```bash
export S3_ACCESS_KEY_ID=GK92f9df95c81d9e68a5eec0cf
export S3_SECRET_ACCESS_KEY=2bba9a13414ba4af7a0215d3d9790cf1667d065be89d27f804c0cafdb91cdb4c
export S3_ENDPOINT=http://localhost:3902
export S3_REGION=garage
```

## Step 2: Build Migration Tool

```bash
go build -o bin/file-migrate ./cmd/file-migrate
```

## Step 3: Dry Run (Preview)

```bash
./bin/file-migrate \
  -source-path=uploads/maagi-files \
  -dest-bucket=maagi-documents \
  -dest-endpoint=http://localhost:3902 \
  -dest-region=garage \
  -dest-use-ssl=false \
  -dry-run \
  -verbose
```

**Expected Output**:
```
=== File Migration Tool ===
Migration Configuration:
  Source: local
  Destination: s3
  Workers: 5
  Dry Run: true

Discovered Files Summary:
  Total Files: X
  Total Size: X.XX MB

⚠️  DRY RUN MODE - No files will be migrated
```

## Step 4: Run Actual Migration

### Option A: Using Environment Variables

```bash
./bin/file-migrate \
  -source-path=uploads/maagi-files \
  -dest-bucket=maagi-documents \
  -dest-endpoint=http://localhost:3902 \
  -dest-region=garage \
  -dest-use-ssl=false \
  -workers=5
```

### Option B: All Flags Explicit

```bash
./bin/file-migrate \
  -source-type=local \
  -source-path=uploads/maagi-files \
  -dest-type=s3 \
  -dest-bucket=maagi-documents \
  -dest-endpoint=http://localhost:3902 \
  -dest-access-key=$S3_ACCESS_KEY_ID \
  -dest-secret-key=$S3_SECRET_ACCESS_KEY \
  -dest-region=garage \
  -dest-use-ssl=false \
  -workers=5 \
  -verify-checksums
```

## Important Flags for Garage

**Required**:
- `-dest-endpoint=http://localhost:3902` - **MUST** specify for Garage
- `-dest-region=garage` - Use "garage" as region
- `-dest-use-ssl=false` - Garage uses HTTP locally

**Optional but Recommended**:
- `-workers=5` - Number of parallel uploads (adjust based on file size)
- `-verify-checksums` - Verify integrity (recommended)
- `-state-file=./migration-state.json` - Save progress for resume

## Common Issues

### Error: "no such host maagi-documents.s3.garage.amazonaws.com"

**Problem**: Missing `-dest-endpoint` flag

**Solution**: Always specify the endpoint:
```bash
-dest-endpoint=http://localhost:3902
```

### Error: "connection refused"

**Problem**: Garage not running or wrong port

**Solution**: Check Garage status:
```bash
podman ps | grep garage
# or
curl http://localhost:3902
```

### Files show "unknown" tenant

**Problem**: Path structure doesn't match expected format

**Solution**: The migrator now handles various path formats automatically. Check the dry run output to see how paths will be mapped.

## Progress Monitoring

### During Migration

You'll see real-time progress:
```
Progress: 45.2% (688/1523 files) | Success: 688 | Failed: 0 | Speed: 12.34 MB/s
```

### Check State File

```bash
# View progress
cat migration-state.json | jq '{total: .total_files, processed: .processed_files, success: .success_files, failed: .failed_files}'

# View failed files
cat migration-state.json | jq '.files | to_entries | map(select(.value.migration_status == "failed")) | .[].value'
```

## Resume Interrupted Migration

If migration is interrupted (Ctrl+C or error):

```bash
# Resume from saved state
./bin/file-migrate -resume=./migration-state.json
```

## Verify Migration Success

### Check S3 Files

```bash
# Using AWS CLI with Garage endpoint
AWS_ACCESS_KEY_ID=$S3_ACCESS_KEY_ID \
AWS_SECRET_ACCESS_KEY=$S3_SECRET_ACCESS_KEY \
aws --endpoint-url http://localhost:3902 \
    --region garage \
    s3 ls s3://maagi-documents/tenants/ --recursive | wc -l
```

### Check State File

```bash
cat migration-state.json | jq .completed_at
# Should show completion timestamp
```

## Example: Migrate Specific Files

### Only PDFs

```bash
./bin/file-migrate \
  -source-path=uploads/maagi-files \
  -dest-bucket=maagi-documents \
  -dest-endpoint=http://localhost:3902 \
  -patterns="*.pdf" \
  -verbose
```

### Only Recent Files

```bash
# Files from last 7 days (not yet implemented, but would use)
# -after-date="2025-11-08T00:00:00Z"
```

### Specific Tenant (if paths include tenant ID)

```bash
./bin/file-migrate \
  -source-path=uploads/maagi-files \
  -dest-bucket=maagi-documents \
  -dest-endpoint=http://localhost:3902 \
  -tenant=550e8400-e29b-41d4-a716-446655440001
```

## Performance Tuning

### Small Files (<1MB)

```bash
-workers=10 -batch-size=200
```

### Large Files (>10MB)

```bash
-workers=3 -batch-size=50 -timeout=15m
```

### Maximum Speed (skip checksums - not recommended)

```bash
-workers=20 -verify-checksums=false
```

## Complete Example Session

```bash
# 1. Set credentials
export S3_ACCESS_KEY_ID=GK92f9df95c81d9e68a5eec0cf
export S3_SECRET_ACCESS_KEY=2bba9a13414ba4af7a0215d3d9790cf1667d065be89d27f804c0cafdb91cdb4c

# 2. Build tool
go build -o bin/file-migrate ./cmd/file-migrate

# 3. Dry run
./bin/file-migrate \
  -source-path=uploads/maagi-files \
  -dest-bucket=maagi-documents \
  -dest-endpoint=http://localhost:3902 \
  -dest-region=garage \
  -dest-use-ssl=false \
  -dry-run

# 4. Review output, then run actual migration
./bin/file-migrate \
  -source-path=uploads/maagi-files \
  -dest-bucket=maagi-documents \
  -dest-endpoint=http://localhost:3902 \
  -dest-region=garage \
  -dest-use-ssl=false \
  -workers=5 \
  -verify-checksums

# 5. Verify
cat migration-state.json | jq
```

## Troubleshooting

### Enable Verbose Logging

Add `-verbose` flag to see detailed file-by-file progress:

```bash
./bin/file-migrate ... -verbose
```

### Check What Will Be Migrated

Always run dry run first:

```bash
./bin/file-migrate ... -dry-run -verbose
```

This will show you exactly which files will be migrated and where they'll go in S3.
