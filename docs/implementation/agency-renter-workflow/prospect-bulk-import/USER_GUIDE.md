# Prospect Bulk Import Guide

## Overview

The prospect bulk import feature allows agencies to efficiently import large numbers of rental prospects from CSV files. This is particularly useful when:

- **Migrating from legacy systems**: Transfer existing leads to MAAGI
- **Event lead capture**: Import prospects collected at real estate events
- **Third-party lead sources**: Bulk import leads from advertising campaigns or lead generation services
- **Partner referrals**: Import prospect lists from partner agencies or brokers

## Features

- **CSV-based import**: Simple, widely-supported format
- **Duplicate detection**: Automatically detects prospects with existing emails
- **Validation**: Pre-import validation to catch errors before processing
- **Progress tracking**: Real-time progress updates via WebSocket
- **Error reporting**: Detailed error messages for failed records
- **Batch processing**: Handles large files efficiently
- **Skip/Update strategies**: Configure how to handle duplicates

## Quick Start

### 1. Download CSV Template

```bash
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/imports/templates/prospects \
  -o prospects_template.csv
```

### 2. Prepare Your CSV File

**Required Columns:**
- `email` - Prospect's email address (must be unique)
- `first_name` - Prospect's first name
- `last_name` - Prospect's last name

**Optional Columns:**
- `phone_number` - Contact phone in international format (+country code)
- `prospect_salutation` - Title: `M.`, `Mme`, `Mlle`, `Dr`, `Me`, `Pr` (`Mr`, `Mrs`, `Miss` also accepted; case and accents ignored). An unknown value is left empty with a row warning; the row is still imported. The title is copied to the renter when the prospect converts and printed on the proforma.
- `source` - How prospect found you: `website`, `agent`, `referral`, `walk_in`, `social_media`, `advertisement`, `unknown`
- `interested_properties` - UUID(s) of properties they're interested in (pipe-separated for multiple: `uuid1|uuid2`)
- `tags` - Categorization tags (comma-separated: `urgent,qualified,vip`)
- `notes` - Additional information about the prospect

### 3. Upload and Create Import Job

```bash
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@prospects.csv" \
  -F "job_type=prospects" \
  -F "batch_size=100" \
  -F "skip_duplicates=true" \
  http://localhost:8080/api/v1/imports/jobs
```

**Response:**
```json
{
  "id": "job-uuid",
  "job_type": "prospects",
  "status": "pending",
  "file_name": "prospects.csv",
  "total_records": 500,
  "created_at": "2025-10-31T10:00:00Z"
}
```

### 4. Start Processing

```bash
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/imports/jobs/job-uuid/process
```

### 5. Monitor Progress

#### Via API Polling
```bash
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/imports/jobs/job-uuid
```

#### Via WebSocket (Real-time)
```javascript
const ws = new WebSocket(
  `ws://localhost:8080/api/v1/imports/progress/job-uuid`,
  { headers: { 'Authorization': `Bearer ${token}` } }
);

ws.onmessage = (event) => {
  const update = JSON.parse(event.data);
  console.log(`Progress: ${update.progress}% - ${update.message}`);
};
```

## CSV File Format

### Basic Example

```csv
email,first_name,last_name,phone_number,source,interested_properties,tags,notes
john.doe@example.com,John,Doe,+1234567890,website,550e8400-e29b-41d4-a716-446655440401,"urgent,qualified","Interested in 3BR apartments"
jane.smith@example.com,Jane,Smith,+2211234567,agent,,"vip","Referred by current tenant"
robert.jones@example.com,Robert,Jones,+33612345678,social_media,550e8400-e29b-41d4-a716-446655440401|550e8400-e29b-41d4-a716-446655440402,"qualified,high-budget","Looking for luxury properties"
```

### Field Specifications

#### email (Required)
- Must be valid email format
- Must be unique across all prospects in your tenant
- Used for duplicate detection

**Examples:**
```
john.doe@example.com
jane_smith123@company.co.uk
```

#### first_name (Required)
- Prospect's given name
- No special validation (allows international characters)

**Examples:**
```
John
Marie-Claire
José
```

#### last_name (Required)
- Prospect's family name
- No special validation (allows international characters)

**Examples:**
```
Doe
van der Berg
O'Connor
```

#### phone_number (Optional)
- International format recommended: `+country_code number`
- Can include spaces, hyphens, or parentheses

**Examples:**
```
+1234567890
+221 77 123 45 67
+33 6 12 34 56 78
```

#### source (Optional)
- Must be one of the predefined values
- Defaults to `unknown` if not provided

**Valid values:**
```
website        - Found through company website
agent          - Contacted by sales agent
referral       - Referred by existing client
walk_in        - Walked into office
social_media   - From social media campaign
advertisement  - From advertising (print, radio, TV)
unknown        - Source not known
```

#### interested_properties (Optional)
- Property UUIDs the prospect is interested in
- Single property: just the UUID
- Multiple properties: separate with pipe `|` character

**Examples:**
```
550e8400-e29b-41d4-a716-446655440401
550e8400-e29b-41d4-a716-446655440401|550e8400-e29b-41d4-a716-446655440402|550e8400-e29b-41d4-a716-446655440403
```

#### tags (Optional)
- Comma-separated list of categorization tags
- Use for grouping, filtering, and workflow automation
- No predefined values - use what makes sense for your business

**Examples:**
```
urgent
qualified,high-budget
vip,returning-client
needs-follow-up,english-speaker
```

#### notes (Optional)
- Free-text field for additional information
- Enclose in quotes if contains commas
- Max length: 5000 characters

**Examples:**
```
"Interested in properties near international school"
"Budget: $2000-$3000/month, 3BR minimum"
"Needs parking space for 2 vehicles"
```

## Import Configuration Options

### batch_size
- **Type**: Integer
- **Default**: 100
- **Range**: 1 - 1000
- **Description**: Number of records to process in each batch
- **Recommendation**:
  - Small files (<1000 records): Use 100-200
  - Large files (>10000 records): Use 500-1000

### skip_duplicates
- **Type**: Boolean
- **Default**: true
- **Description**: Skip records with duplicate emails instead of failing
- **Behavior**:
  - `true`: Duplicate records are skipped, import continues
  - `false`: Duplicate records cause validation errors

### validate_only
- **Type**: Boolean
- **Default**: false
- **Description**: Run validation without creating prospects
- **Use case**: Test your CSV file before actual import

### continue_on_error
- **Type**: Boolean
- **Default**: true
- **Description**: Continue processing after validation errors
- **Behavior**:
  - `true`: Skip invalid records, process valid ones
  - `false`: Stop import on first error

### duplicate_strategy
- **Type**: String
- **Default**: "skip"
- **Values**: `skip`, `update`, `error`
- **Description**: How to handle duplicate prospects
  - `skip`: Skip duplicate records silently
  - `update`: Update existing prospect with new data
  - `error`: Report duplicates as errors

## Validation Rules

### Pre-Import Validation

Before processing begins, the system validates:

1. **File Format**
   - Must be valid CSV with headers
   - UTF-8 encoding required
   - Maximum file size: 50MB
   - Maximum records: 50,000 per import

2. **Required Fields**
   - Email presence and format
   - First name presence
   - Last name presence

3. **Data Types**
   - Email: Valid email format
   - Phone: Valid international phone format
   - Source: Must be one of allowed values
   - Properties: Valid UUID format
   - Tags: String array

4. **Business Rules**
   - Email must be unique (if not using update strategy)
   - Property UUIDs must exist in system
   - Source must be recognized value

### Record-Level Validation

For each record during import:

```javascript
{
  "row": 5,
  "field": "email",
  "message": "Invalid email format",
  "code": "INVALID_EMAIL",
  "value": "not-an-email",
  "severity": "error"
}
```

**Common Validation Errors:**

| Code | Field | Message |
|------|-------|---------|
| `REQUIRED_FIELD` | email, first_name, last_name | Missing required field |
| `INVALID_EMAIL` | email | Invalid email format |
| `DUPLICATE_EMAIL` | email | Email already exists |
| `INVALID_PHONE` | phone_number | Invalid phone format |
| `INVALID_SOURCE` | source | Source not in allowed values |
| `INVALID_UUID` | interested_properties | Property ID not valid UUID |
| `PROPERTY_NOT_FOUND` | interested_properties | Referenced property doesn't exist |

## Import Lifecycle

### Status Flow

```
pending → validating → processing → completed
                ↓           ↓
            failed      failed
```

### Status Definitions

- **pending**: Job created, waiting to start
- **validating**: CSV file being validated
- **processing**: Creating prospects from valid records
- **completed**: All records processed (may have some errors)
- **failed**: Critical error stopped the import
- **cancelled**: User cancelled the job

### Progress Tracking

Real-time progress includes:

```json
{
  "job_id": "uuid",
  "status": "processing",
  "progress": 45.5,
  "total_records": 1000,
  "processed_count": 455,
  "success_count": 450,
  "error_count": 5,
  "skipped_count": 0,
  "estimated_completion": "2025-10-31T10:15:00Z",
  "message": "Processing records... (455/1000)"
}
```

## Error Handling

### Handling Import Errors

After import completion, retrieve detailed error report:

```bash
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/imports/jobs/job-uuid
```

**Error Summary Response:**
```json
{
  "error_summary": [
    {
      "row": 5,
      "field": "email",
      "message": "Invalid email format",
      "code": "INVALID_EMAIL",
      "value": "not-an-email",
      "severity": "error"
    },
    {
      "row": 12,
      "field": "phone_number",
      "message": "Invalid phone number format",
      "code": "INVALID_PHONE",
      "value": "123",
      "severity": "error"
    }
  ],
  "summary": {
    "prospects_created": 995,
    "validation_errors": 5,
    "duplicates_found": 0
  }
}
```

### Fixing and Re-importing

1. **Download error report**: Identify failed rows
2. **Fix CSV file**: Correct the errors in your source file
3. **Remove successful records**: Only include failed rows in new CSV
4. **Re-import**: Upload corrected CSV as new import job

**Pro Tip**: Keep track of `row` numbers in error report to quickly locate issues in your source file.

## Best Practices

### Before Import

1. **Download and use the template**: Ensures correct column names and format
2. **Test with small batch first**: Import 10-20 records to validate your data
3. **Use validation mode**: Run `validate_only: true` before actual import
4. **Check for duplicates**: Query existing prospects to avoid duplicate emails
5. **Prepare property IDs**: Have property UUIDs ready if linking prospects to properties

### During Import

1. **Monitor progress**: Use WebSocket or API polling for real-time updates
2. **Don't close browser**: For WebSocket connections, keep page open
3. **Large files**: Split into multiple batches of 5000-10000 records
4. **Network stability**: Ensure stable connection for duration of import

### After Import

1. **Review error report**: Check all validation and processing errors
2. **Verify counts**: Ensure expected number of prospects created
3. **Spot check data**: Manually verify a sample of imported prospects
4. **Follow up**: Create tasks for prospects that need immediate attention (tagged as "urgent")
5. **Clean up**: Delete successful import jobs older than 90 days

## Common Use Cases

### Use Case 1: Lead Import from Real Estate Event

**Scenario**: Collected 200 prospect emails at property expo

**Steps:**
1. Export leads from event management system to CSV
2. Map columns to MAAGI format (email, first_name, last_name, phone_number)
3. Add source: `advertisement` or `walk_in`
4. Add tags: `expo-2025`, `warm-lead`
5. Import with `skip_duplicates: true`
6. Assign to sales team for follow-up

### Use Case 2: Migration from Legacy CRM

**Scenario**: Migrating 5000 existing leads from old system

**Steps:**
1. Export all leads from legacy system
2. Transform data to match MAAGI CSV format
3. Include all available data (phone, tags, notes)
4. Use `validate_only: true` for dry run
5. Fix validation errors
6. Import with `duplicate_strategy: skip`
7. Verify all records transferred correctly

### Use Case 3: Social Media Campaign Import

**Scenario**: Lead generation campaign on Facebook yielded 1000 prospects

**Steps:**
1. Download leads CSV from Facebook Lead Ads
2. Map Facebook fields to MAAGI columns
3. Set source: `social_media`
4. Add tags: `facebook-campaign`, `q4-2025`
5. Link to advertised properties via `interested_properties`
6. Import and assign to marketing team

### Use Case 4: Partner Agency Referrals

**Scenario**: Partner agency sending 50 qualified leads monthly

**Steps:**
1. Establish standard CSV format with partner
2. Receive monthly CSV file
3. Add tags: `partner-referral`, `qualified`
4. Set source: `referral`
5. Include partner name in notes
6. Import with high priority for follow-up

## API Reference

### Base URL
```
/api/v1/imports
```

### Create Import Job
```http
POST /jobs
Content-Type: multipart/form-data
```

**Form Fields:**
- `file` (file, required): CSV file
- `job_type` (string, required): Must be `"prospects"`
- `batch_size` (integer): 1-1000, default 100
- `skip_duplicates` (boolean): default true
- `validate_only` (boolean): default false
- `continue_on_error` (boolean): default true
- `duplicate_strategy` (string): "skip"|"update"|"error"

### List Import Jobs
```http
GET /jobs?limit=20&offset=0
```

### Get Import Job
```http
GET /jobs/{job_id}
```

### Start Processing
```http
POST /jobs/{job_id}/process
```

### Cancel Import Job
```http
POST /jobs/{job_id}/cancel
```

### Download CSV Template
```http
GET /templates/prospects
```

### WebSocket Progress
```
ws://localhost:8080/api/v1/imports/progress/{job_id}
```

## Troubleshooting

### File Upload Fails

**Problem**: "File too large" error

**Solution**:
- Split CSV into smaller files (max 50MB)
- Compress CSV before upload
- Use batch imports for very large datasets

---

**Problem**: "Invalid CSV format" error

**Solution**:
- Ensure file is saved as CSV (not Excel .xlsx)
- Use UTF-8 encoding
- Check for missing headers
- Validate CSV structure with online tools

### Validation Errors

**Problem**: Many "INVALID_EMAIL" errors

**Solution**:
- Check email column format
- Remove extra spaces
- Verify email addresses are complete
- Use email validation tool before import

---

**Problem**: "DUPLICATE_EMAIL" errors

**Solution**:
- Set `skip_duplicates: true` to skip existing prospects
- Or set `duplicate_strategy: "update"` to update existing
- Remove duplicates from CSV before import
- Query existing prospects to identify duplicates

### Import Performance

**Problem**: Import is very slow

**Solution**:
- Increase `batch_size` to 500-1000
- Reduce file size if over 10,000 records
- Check database performance
- Run during off-peak hours

---

**Problem**: Import times out

**Solution**:
- Split into smaller batches
- Check network connectivity
- Verify server resources available
- Contact support if persistent

## Support

For additional help:
- **Documentation**: `/docs/features/BULK_IMPORT_FEATURE_GUIDE.md`
- **API Spec**: `/docs/api/bulk-import-module-openapi.yaml`
- **Example Files**: `/docs/examples/prospect-import-sample.csv`

---

**Last Updated**: 2025-10-31
**Version**: 1.0.0
**Module**: Rental/Prospects Bulk Import
