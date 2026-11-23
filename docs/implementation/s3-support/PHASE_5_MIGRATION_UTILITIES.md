# Phase 5: Migration Utilities - Complete Guide

## Overview
Comprehensive migration utilities for transferring files from local storage to S3-compatible storage (Garage/AWS S3) with parallel processing, integrity verification, and resume capability.

## Features

### Core Capabilities
- ✅ **Parallel Processing**: Configurable worker pool for concurrent uploads
- ✅ **Progress Tracking**: Real-time progress monitoring with ETA
- ✅ **Resume Support**: Save/restore migration state for interrupted migrations
- ✅ **Integrity Verification**: MD5 checksum validation
- ✅ **Filtering**: Tenant, category, date, and pattern-based filtering
- ✅ **Dry Run Mode**: Preview migration without actual file transfer
- ✅ **Error Handling**: Retry logic with detailed error reporting
- ✅ **State Persistence**: JSON-based state file for tracking

### Architecture Components

```
internal/modules/files/infrastructure/migration/
├── config.go          # Migration configuration and validation
├── file_info.go       # File discovery and metadata
├── state.go           # Progress tracking and persistence
└── migrator.go        # Core migration engine with workers

cmd/migrate/
└── main.go            # CLI tool for running migrations
```

## Migration Workflow

### 1. File Discovery
```go
// Discovers files matching criteria
discoverer := NewFileDiscoverer(config)
files, err := discoverer.DiscoverFiles()
```

**Discovery Features**:
- Walks directory tree recursively
- Applies filters (patterns, dates, tenant, category)
- Extracts metadata from path structure
- Calculates MD5 checksums (optional)
- Generates destination paths

### 2. State Initialization
```go
// Creates migration state for tracking
state := NewMigrationState(files, config)
```

**State Tracking**:
- Total files and bytes
- Processed/success/failed counts
- Per-file status and error messages
- Progress percentage and ETA
- Resume capability

### 3. Parallel Migration
```go
// Migrates files with worker pool
migrator := NewMigrator(config, logger)
err := migrator.Migrate(ctx)
```

**Worker Pool**:
- Configurable number of workers (default: 5)
- Work queue with batching
- Graceful shutdown on interruption
- Periodic state saving

### 4. Integrity Verification
```go
// Verifies file integrity after upload
if config.VerifyChecksums {
    // Compare MD5 checksums
    // Log mismatches
}
```

## CLI Tool Usage

### Installation
```bash
# Build the migration tool
go build -o bin/file-migrate ./cmd/file-migrate

# Or run directly
go run ./cmd/file-migrate [flags]
```

### Basic Usage

#### Migrate Local Files to S3
```bash
./bin/file-migrate \
  -source-type=local \
  -source-path=./uploads/documents \
  -dest-type=s3 \
  -dest-bucket=maagi-documents \
  -dest-endpoint=http://localhost:3902 \
  -dest-access-key=$S3_ACCESS_KEY_ID \
  -dest-secret-key=$S3_SECRET_ACCESS_KEY \
  -dest-region=garage
```

#### Using Environment Variables
```bash
# Set S3 credentials in environment
export S3_ACCESS_KEY_ID=GK92f9df95c81d9e68a5eec0cf
export S3_SECRET_ACCESS_KEY=2bba9a13414ba4af7a0215d3d9790cf1667d065be89d27f804c0cafdb91cdb4c
export S3_ENDPOINT=http://localhost:3902
export S3_REGION=garage

# Run migration
./bin/file-migrate \
  -source-type=local \
  -source-path=./uploads \
  -dest-type=s3 \
  -dest-bucket=maagi-documents
```

### Advanced Options

#### Dry Run (Preview)
```bash
./bin/file-migrate \
  -source-path=./uploads \
  -dest-bucket=maagi-documents \
  -dry-run
```

#### Custom Workers and Batch Size
```bash
./bin/file-migrate \
  -source-path=./uploads \
  -dest-bucket=maagi-documents \
  -workers=10 \
  -batch-size=200
```

#### Filter by Tenant
```bash
./bin/file-migrate \
  -source-path=./uploads \
  -dest-bucket=maagi-documents \
  -tenant=550e8400-e29b-41d4-a716-446655440001
```

#### Filter by File Patterns
```bash
./bin/file-migrate \
  -source-path=./uploads \
  -dest-bucket=maagi-documents \
  -patterns="*.pdf,*.jpg,*.png"
```

#### Delete Source After Migration
```bash
./bin/file-migrate \
  -source-path=./uploads \
  -dest-bucket=maagi-documents \
  -delete-after
```

⚠️ **Warning**: Use `-delete-after` with caution! Files are deleted after successful upload.

#### Resume Interrupted Migration
```bash
# Initial migration (interrupted)
./bin/file-migrate \
  -source-path=./uploads \
  -dest-bucket=maagi-documents \
  -state-file=./migration-state.json

# Resume from saved state
./bin/file-migrate \
  -resume=./migration-state.json
```

### Command-Line Flags Reference

#### Source Configuration
```
-source-type        Source storage type (local, s3, minio) [default: local]
-source-path        Source path (for local) or bucket (for s3/minio)
-source-endpoint    Source S3 endpoint (for s3/minio)
-source-access-key  Source access key (for s3/minio)
-source-secret-key  Source secret key (for s3/minio)
```

#### Destination Configuration
```
-dest-type          Destination storage type (s3, minio) [default: s3]
-dest-bucket        Destination bucket [required]
-dest-endpoint      Destination S3 endpoint
-dest-access-key    Destination access key [required]
-dest-secret-key    Destination secret key [required]
-dest-region        Destination region [default: garage]
-dest-use-ssl       Use SSL for destination [default: false]
```

#### Migration Settings
```
-workers            Number of parallel workers [default: 5]
-batch-size         Batch size for processing [default: 100]
-verify-checksums   Verify file integrity with checksums [default: true]
-delete-after       Delete source files after successful migration [default: false]
-dry-run            Perform a dry run without actually migrating [default: false]
-resume             Resume from previous migration state file
-state-file         File to save migration state [default: ./migration-state.json]
-timeout            Timeout per file upload [default: 5m]
-verbose            Verbose output [default: false]
```

#### Filtering Options
```
-tenant             Filter by tenant ID
-category           Filter by category
-patterns           File patterns to include (comma-separated, e.g., '*.pdf,*.jpg')
```

## Migration State File

### Format
```json
{
  "started_at": "2025-11-15T10:00:00Z",
  "updated_at": "2025-11-15T10:05:30Z",
  "completed_at": "2025-11-15T10:10:00Z",
  "total_files": 1000,
  "processed_files": 1000,
  "success_files": 995,
  "failed_files": 5,
  "skipped_files": 0,
  "total_bytes": 5242880000,
  "processed_bytes": 5242880000,
  "files": {
    "/path/to/file1.pdf": {
      "source_path": "/path/to/file1.pdf",
      "dest_path": "tenants/550e8400.../documents/2025/11/15/file1.pdf",
      "size": 524288,
      "md5_checksum": "a8b9c7d6e5f4g3h2i1j0k9l8m7n6o5p4",
      "migration_status": "completed",
      "attempt_count": 1,
      "migrated_at": "2025-11-15T10:05:15Z"
    }
  },
  "config": { ... }
}
```

### State Management

**Automatic Saving**:
- Initial state saved before migration starts
- Periodic saves every 10 files
- Final state saved on completion
- Saved on graceful shutdown (Ctrl+C)

**Resume Logic**:
- Loads previous state file
- Identifies pending/failed files
- Retries failed files (up to 3 attempts)
- Continues from last checkpoint

## Example Workflows

### Workflow 1: Initial Local to S3 Migration

```bash
# Step 1: Dry run to preview
./bin/file-migrate \
  -source-path=./uploads/documents \
  -dest-bucket=maagi-documents \
  -dry-run \
  -verbose

# Output:
# Migration Configuration:
#   Source: local
#   Destination: s3
#   Workers: 5
#   Dry Run: true
#
# Discovered Files Summary:
#   Total Files: 1,523
#   Total Size: 2,847.32 MB
#
# Would migrate:
#   ./uploads/documents/tenant1/invoice.pdf -> tenants/tenant1/documents/2025/11/15/invoice.pdf
#   ... (1,522 more)

# Step 2: Run actual migration
./bin/file-migrate \
  -source-path=./uploads/documents \
  -dest-bucket=maagi-documents \
  -workers=10 \
  -verify-checksums

# Output:
# Starting migration...
# Progress: 45.2% (688/1523 files) | Success: 688 | Failed: 0 | Speed: 12.34 MB/s
# ...
# ✅ Migration completed successfully!
# Total duration: 3m 45s
```

### Workflow 2: Tenant-Specific Migration

```bash
# Migrate only one tenant's files
./bin/file-migrate \
  -source-path=./uploads \
  -dest-bucket=maagi-documents \
  -tenant=550e8400-e29b-41d4-a716-446655440001 \
  -patterns="*.pdf" \
  -verbose

# Output:
# Discovered Files Summary:
#   Total Files: 234
#   Total Size: 145.67 MB
#   Status Breakdown:
#     pending: 234
#
# [in_progress] ./uploads/tenants/550e8400.../invoice-001.pdf
# [completed] ./uploads/tenants/550e8400.../invoice-001.pdf
# ...
```

### Workflow 3: Resume After Interruption

```bash
# Initial migration (interrupted by Ctrl+C)
./bin/file-migrate \
  -source-path=./uploads \
  -dest-bucket=maagi-documents \
  -state-file=./my-migration.json

# Output:
# Starting migration...
# Progress: 23.4% (356/1523 files) | Success: 356 | Failed: 0
# ^C
# Received interrupt signal. Saving state and shutting down...
# State saved to: ./my-migration.json

# Resume migration
./bin/file-migrate -resume=./my-migration.json

# Output:
# Resuming migration from state file: ./my-migration.json
# Loaded migration state
#   total_files: 1523
#   pending_files: 1167
# Starting migration...
# Progress: 76.5% (1167/1523 files) | Success: 1167 | Failed: 0
# ...
# ✅ Migration completed successfully!
```

### Workflow 4: Verify and Cleanup

```bash
# Step 1: Migrate with verification but don't delete
./bin/file-migrate \
  -source-path=./uploads \
  -dest-bucket=maagi-documents \
  -verify-checksums

# Step 2: After verifying migration success, clean up
./bin/file-migrate \
  -source-path=./uploads \
  -dest-bucket=maagi-documents \
  -delete-after \
  -patterns="*.pdf"
```

## Performance Optimization

### Worker Count Selection

**Small Files (<1MB)**:
```bash
# Use more workers for better throughput
-workers=20
```

**Large Files (>10MB)**:
```bash
# Use fewer workers to avoid memory issues
-workers=3
```

**Recommended Formula**:
```
Workers = min(20, available_cores * 2)
```

### Batch Size Tuning

**High Latency Networks**:
```bash
-batch-size=50  # Smaller batches
```

**Low Latency Networks**:
```bash
-batch-size=200  # Larger batches
```

### Timeout Configuration

**Small Files**:
```bash
-timeout=1m
```

**Large Files (100MB+)**:
```bash
-timeout=15m
```

## Error Handling

### Retry Logic
- Failed files automatically retried up to 3 times
- Exponential backoff between retries
- Failed files marked in state file

### Common Errors

**Error: Connection timeout**
```
Solution: Increase -timeout or reduce -workers
```

**Error: Access denied**
```
Solution: Verify S3 credentials and bucket permissions
```

**Error: Checksum mismatch**
```
Note: May occur with multipart uploads (large files)
Action: Review logs, verify file integrity manually if needed
```

**Error: Disk space full**
```
Solution: Free up space or use -delete-after carefully
```

### Failed Files Report

After migration completion with errors:
```
❌ Migration completed with errors
Failed files:
  [failed] ./uploads/file1.pdf: connection timeout
  [failed] ./uploads/file2.jpg: access denied
  [failed] ./uploads/file3.png: checksum mismatch

State saved to: ./migration-state.json
Resume with: -resume ./migration-state.json
```

## Monitoring and Logging

### Console Output

**Normal Mode**:
```
Progress: 45.2% (688/1523 files) | Success: 688 | Failed: 0 | Speed: 12.34 MB/s
```

**Verbose Mode**:
```
[in_progress] ./uploads/tenant1/invoice.pdf -> tenants/tenant1/documents/2025/11/15/invoice.pdf
[completed] ./uploads/tenant1/invoice.pdf
[in_progress] ./uploads/tenant1/receipt.pdf -> tenants/tenant1/documents/2025/11/15/receipt.pdf
[completed] ./uploads/tenant1/receipt.pdf

Migration Status: In Progress
  Progress: 45.2% (688/1523 files)
  Bytes Progress: 43.8% (1247.34 MB / 2847.32 MB)
  Success: 688 files
  Failed: 0 files
  Skipped: 0 files
  Duration: 2m 15s
  Estimated Time Remaining: 2m 45s
```

### State File Monitoring

```bash
# Watch migration progress
watch -n 1 "cat migration-state.json | jq '.processed_files, .success_files, .failed_files'"

# Check failed files
cat migration-state.json | jq '.files | to_entries | map(select(.value.migration_status == "failed")) | .[].key'
```

## Security Considerations

### Credentials Management
```bash
# Use environment variables instead of command-line flags
export S3_ACCESS_KEY_ID=...
export S3_SECRET_ACCESS_KEY=...

# Credentials won't appear in process list
./bin/file-migrate -source-path=./uploads -dest-bucket=maagi-documents
```

### State File Security
- Contains file paths and metadata
- Store in secure location
- Exclude from version control (.gitignore)
- Delete after migration completion

### Network Security
```bash
# Use SSL in production
-dest-use-ssl=true

# Use VPC endpoints for AWS S3
-dest-endpoint=https://vpce-xxx.s3.us-east-1.vpce.amazonaws.com
```

## Production Deployment

### Pre-Migration Checklist
- [ ] Backup existing data
- [ ] Test with dry run
- [ ] Verify S3 credentials and permissions
- [ ] Check available disk space
- [ ] Estimate migration duration
- [ ] Plan maintenance window
- [ ] Configure monitoring/alerting

### Migration Steps
1. **Dry Run**: Test configuration and estimate
2. **Small Batch**: Migrate subset (100 files)
3. **Verify**: Check uploaded files in S3
4. **Full Migration**: Run complete migration
5. **Verification**: Validate all files migrated
6. **Cleanup**: Remove local files (optional)

### Post-Migration Verification
```bash
# Check S3 bucket contents
aws s3 ls s3://maagi-documents/tenants/ --recursive | wc -l

# Compare with source file count
find ./uploads/documents -type f | wc -l

# Verify state file shows completion
cat migration-state.json | jq '{total: .total_files, success: .success_files, failed: .failed_files}'
```

## Summary

Phase 5 migration utilities provide:
- ✅ Production-ready file migration tool
- ✅ Parallel processing for performance
- ✅ Resume capability for reliability
- ✅ Integrity verification for safety
- ✅ Flexible filtering for targeted migrations
- ✅ Comprehensive error handling
- ✅ Real-time progress monitoring

The migration tool is now ready for transferring files from local storage to S3-compatible storage with confidence and control.
