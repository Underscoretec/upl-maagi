# Prospect Bulk Import - Implementation Summary

## Overview

This document outlines the implementation of bulk CSV import functionality for rental prospects in the MAAGI system.

## What Was Created

### 1. Bulk Import Service (`prospect_bulk_import_service.go`)

**Location**: `/Users/seby/Projects/MAAGI/internal/modules/rental/application/import_services/prospect_bulk_import_service.go`

**Purpose**: Handles the business logic for importing prospects from CSV files

**Key Components**:

- `ProspectBulkImportService`: Main service struct
- `ImportProspect()`: Processes a single prospect record
- `validateRecord()`: Validates required fields and business rules
- `convertToCreateCommand()`: Converts CSV record to domain command
- `ProspectImportRecord`: CSV record structure with field mappings
- `GetProspectCSVHeaders()`: Returns CSV column headers
- `GetProspectCSVTemplate()`: Generates sample CSV template

**Features**:
- Email duplicate detection
- Field validation (email format, phone format, source values)
- Property UUID validation
- Tag and multi-property support
- Detailed error reporting with row numbers
- Integration with existing prospect domain commands

### 2. Comprehensive User Guide

**Location**: `/Users/seby/Projects/MAAGI/docs/features/PROSPECT_BULK_IMPORT_GUIDE.md`

**Contents**:
- Quick start guide with cURL examples
- Detailed CSV field specifications
- Import configuration options
- Validation rules and error handling
- Import lifecycle and status flow
- Progress tracking (API polling and WebSocket)
- Best practices for different use cases
- Troubleshooting guide
- Complete API reference

**Use Cases Covered**:
1. Lead import from real estate events
2. Migration from legacy CRM systems
3. Social media campaign imports
4. Partner agency referrals

### 3. Sample CSV Template

**Location**: `/Users/seby/Projects/MAAGI/docs/examples/prospect-import-sample.csv`

**Sample Data Includes**:
- 8 diverse prospect examples
- Various sources (website, agent, social_media, referral, walk_in, advertisement)
- Different tag combinations (urgent, qualified, vip, etc.)
- Single and multiple property interests
- International phone number formats
- Realistic notes and scenarios

## What Already Exists (Infrastructure)

### Database Schema

**Table**: `rental.bulk_import_jobs` (created by migration `20250913000004`)

**Job Types Enum** includes:
```sql
CREATE TYPE rental.bulk_import_job_type AS ENUM (
    'prospect_import',           -- ✅ Already defined!
    'existing_renter_import',
    'prospect_status_update',
    'renter_data_migration',
    'validation_report'
);
```

**Key Fields**:
- Progress tracking (total_records, processed_records, success_count, error_count)
- Status management (pending, processing, completed, failed, cancelled)
- Error reporting (validation_errors, processing_errors as JSONB)
- Timing and estimates (started_at, completed_at, estimated_completion)
- Configuration (batch_size, skip_duplicates, validate_only)

**Supporting Tables**:
- `rental.bulk_import_records`: Per-record tracking with detailed status
- `rental.bulk_import_validation_reports`: Validation reports

**Functions**:
- `rental.update_bulk_import_progress()`: Auto-updates job progress
- `rental.cleanup_old_import_jobs()`: Cleanup utility

### Core Infrastructure

**Bulk Import Service** (`internal/shared/application/bulk_import_service.go`):
- Already handles owners, properties, and renters
- Framework ready for prospects
- File upload handling
- Progress tracking
- WebSocket notifications
- Error aggregation

**API Endpoints** (`/api/v1/imports`):
- `POST /jobs` - Create import job
- `GET /jobs` - List jobs
- `GET /jobs/{id}` - Get job status
- `POST /jobs/{id}/process` - Start processing
- `POST /jobs/{id}/cancel` - Cancel job
- `GET /templates/{type}` - Download CSV template
- `ws://.../ imports/progress/{id}` - WebSocket progress

## Integration Steps Required

To complete the prospect bulk import feature, you need to:

### Step 1: Wire the Service

Update `/Users/seby/Projects/MAAGI/internal/shared/presentation/routes/bulk_import_routes.go`:

```go
import (
    prospectImportServices "maagi/internal/modules/rental/application/import_services"
    rentalDomain "maagi/internal/modules/rental/domain"
)

func SetupBulkImportRoutes(
    router *gin.Engine,
    db *gorm.DB,
    authMiddle *authMiddleware.AuthMiddleware,
    propertyRepo propertyInterfaces.PropertyRepository,
    ownerRepo ownerApplication.OwnerRepository,
    bankRepo ownerApplication.BankAccountRepository,
    renterService *rentalServices.RenterProfileService,
    prospectRepo rentalDomain.ProspectRepository,  // ADD THIS
    fileService *fileServices.FileService,
) {
    // ... existing code ...

    // Create prospect bulk import service
    prospectBulkImportService := prospectImportServices.NewProspectBulkImportService(prospectRepo)

    // Update bulk import service to include prospects
    bulkImportService := application.NewBulkImportService(
        ownerBulkImportService,
        propertyImportService,
        renterBulkImportService,
        prospectBulkImportService,  // ADD THIS
        bulkImportRepo,
        fileServiceAdapter,
    )

    // ... rest of code ...
}
```

### Step 2: Update Bulk Import Service Interface

Update `/Users/seby/Projects/MAAGI/internal/shared/application/bulk_import_service.go`:

Add prospect bulk import service parameter and implement `ProcessProspectImport()` method similar to existing `ProcessRenterImport()`.

### Step 3: Update Handler

Update `/Users/seby/Projects/MAAGI/internal/shared/presentation/handlers/bulk_import_handler.go`:

Add handling for `job_type="prospects"` in the file upload and processing endpoints.

### Step 4: Register Repository Dependency

Update the module bootstrap file (likely `/Users/seby/Projects/MAAGI/cmd/api/bootstrap/modules/rental.go`):

Ensure `ProspectRepository` is passed to the routes setup.

### Step 5: Add Template Endpoint

Update the template download handler to serve prospect CSV template:

```go
case "prospects":
    headers := import_services.GetProspectCSVHeaders()
    template := import_services.GetProspectCSVTemplate()
    // Return CSV file
```

## CSV File Format

### Required Fields

| Column | Type | Description | Example |
|--------|------|-------------|---------|
| `email` | string | Prospect's email (unique) | john.doe@example.com |
| `first_name` | string | First name | John |
| `last_name` | string | Last name | Doe |

### Optional Fields

| Column | Type | Description | Example |
|--------|------|-------------|---------|
| `phone_number` | string | International format | +1234567890 |
| `prospect_salutation` | string | Title (M., Mme, Mlle, Dr, Me, Pr); unknown value left empty with a row warning | Mme |
| `source` | enum | Lead source | website, agent, referral, walk_in, social_media, advertisement, unknown |
| `interested_properties` | UUIDs | Property IDs (pipe-separated) | uuid1\|uuid2\|uuid3 |
| `tags` | strings | Tags (comma-separated) | urgent,qualified,vip |
| `notes` | text | Additional information | "Looking for 3BR near school" |

## Usage Example

### 1. Prepare CSV File

```csv
email,first_name,last_name,phone_number,source,interested_properties,tags,notes
john.doe@example.com,John,Doe,+1234567890,website,550e8400-e29b-41d4-a716-446655440401,"urgent,qualified","Interested in 3BR"
jane.smith@example.com,Jane,Smith,+2211234567,agent,,"vip","Referred by tenant"
```

### 2. Upload and Create Job

```bash
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@prospects.csv" \
  -F "job_type=prospects" \
  -F "batch_size=100" \
  -F "skip_duplicates=true" \
  http://localhost:8080/api/v1/imports/jobs
```

### 3. Start Processing

```bash
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/imports/jobs/{job_id}/process
```

### 4. Monitor Progress

```bash
# Via API
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/imports/jobs/{job_id}

# Via WebSocket
wscat -c "ws://localhost:8080/api/v1/imports/progress/{job_id}" \
  -H "Authorization: Bearer $TOKEN"
```

## Validation Rules

### Pre-Import Validation

1. **File Format**
   - Valid CSV with headers
   - UTF-8 encoding
   - Max size: 50MB
   - Max records: 50,000

2. **Required Fields**
   - Email (valid format)
   - First name (not empty)
   - Last name (not empty)

3. **Optional Field Validation**
   - Phone: Valid international format
   - Source: Must be one of allowed enum values
   - Properties: Valid UUID format and exists in database
   - Tags: String array

### Record-Level Validation

Each record is validated for:

- Email uniqueness (unless `skip_duplicates=true`)
- Email format (RFC 5322 compliant)
- Phone format (international with + prefix)
- Source enum validation
- Property UUID existence check

## Error Handling

### Error Types

1. **Validation Errors**: Invalid data format or missing required fields
2. **Processing Errors**: Database errors, constraint violations
3. **Duplicate Errors**: Email already exists in system

### Error Response Format

```json
{
  "row": 5,
  "field": "email",
  "message": "Invalid email format",
  "code": "INVALID_EMAIL",
  "value": "not-an-email",
  "severity": "error"
}
```

### Common Error Codes

- `REQUIRED_FIELD`: Missing required field
- `INVALID_EMAIL`: Invalid email format
- `DUPLICATE_EMAIL`: Email already exists
- `INVALID_PHONE`: Invalid phone format
- `INVALID_SOURCE`: Invalid source value
- `INVALID_UUID`: Invalid property UUID
- `PROPERTY_NOT_FOUND`: Property doesn't exist
- `CONVERSION_ERROR`: Failed to convert CSV to domain object
- `CREATE_ERROR`: Failed to create prospect in database

## Testing Checklist

### Unit Tests

- [ ] Test `validateRecord()` with valid data
- [ ] Test `validateRecord()` with invalid email
- [ ] Test `validateRecord()` with invalid source
- [ ] Test `convertToCreateCommand()` with all fields
- [ ] Test `convertToCreateCommand()` with minimal fields
- [ ] Test duplicate detection logic
- [ ] Test property UUID parsing (single and multiple)
- [ ] Test tag parsing (comma-separated)

### Integration Tests

- [ ] Test complete import workflow (upload → validate → process)
- [ ] Test with sample CSV file
- [ ] Test duplicate handling (skip vs update vs error)
- [ ] Test validation-only mode
- [ ] Test batch processing (100, 500, 1000 records)
- [ ] Test error reporting and recovery
- [ ] Test WebSocket progress updates
- [ ] Test cancellation mid-import

### End-to-End Tests

- [ ] Import 10 prospects from CSV
- [ ] Verify all prospects created in database
- [ ] Test duplicate detection (re-import same file)
- [ ] Import with property references
- [ ] Import with various tags
- [ ] Import with different sources
- [ ] Test large file (10,000+ records)
- [ ] Verify error summary for invalid records

## Performance Considerations

### Batch Size Recommendations

- **Small files** (<1,000 records): `batch_size=100-200`
- **Medium files** (1,000-10,000): `batch_size=500`
- **Large files** (>10,000): `batch_size=1000`

### Database Optimization

- Prospects are created in batches using transactions
- Duplicate detection uses indexed email lookup
- Property validation batched to reduce DB calls
- Progress updates are throttled (every 10 records or 1 second)

### Memory Management

- CSV file streamed, not loaded entirely into memory
- Records processed in configurable batches
- Error accumulation capped at 1000 errors max

## Security Considerations

### Access Control

- Only authenticated users can create import jobs
- Jobs are tenant-scoped (can only import to own tenant)
- File uploads validated for type and size
- CSV content sanitized to prevent injection

### Data Privacy

- Imported prospect data respects tenant isolation
- Email uniqueness checked within tenant scope
- Audit trail maintained (created_by, created_at)
- Failed import files can be auto-deleted after 90 days

## Future Enhancements

Potential improvements for v2:

1. **Field Mapping UI**: Allow users to map custom CSV columns
2. **Auto-deduplication**: Smart merging of duplicate prospects
3. **Enrichment**: Auto-fill missing data from third-party APIs
4. **Scheduled Imports**: Recurring imports from FTP/SFTP sources
5. **Export**: Reverse operation to export prospects to CSV
6. **Templates per Source**: Different CSV formats for different lead sources
7. **Validation Rules UI**: Custom validation rules configuration
8. **Import History**: Track all imports with before/after snapshots

## Related Documentation

- **Prospect API Guide**: `bruno/MAAGI_REST_APIs/MAAGI_REST_APIs/Prospects/README.md`
- **Prospect OpenAPI Spec**: `docs/api/rental-prospects-openapi.yaml`
- **General Bulk Import Guide**: `docs/features/BULK_IMPORT_FEATURE_GUIDE.md`
- **Bulk Import OpenAPI Spec**: `docs/api/bulk-import-module-openapi.yaml`

## Support

For questions or issues:
1. Review the user guide: `docs/features/PROSPECT_BULK_IMPORT_GUIDE.md`
2. Check error codes in the API response
3. Examine detailed error summary after import completion
4. Verify CSV format matches template

---

**Created**: 2025-10-31
**Version**: 1.0.0
**Status**: Implementation guide completed, integration pending
**Module**: Rental/Prospects Bulk Import
