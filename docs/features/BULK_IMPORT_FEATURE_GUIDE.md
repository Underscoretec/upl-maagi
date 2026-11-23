# Bulk Import Feature Documentation

## Overview

The bulk import feature allows agencies to efficiently migrate customer assets from their old systems to the MAAGI platform. This feature supports importing Property Owners, Properties, and Renters through CSV files with comprehensive validation, progress tracking, and error reporting.

## Supported Import Types

### 1. Property Owners
- **Individual owners**: Private property owners with personal information
- **Corporate owners**: Companies or organizations that own properties
- **Bank account information**: Optional primary bank account for each owner

### 2. Properties
- **Residential properties**: Houses, apartments, condos
- **Commercial properties**: Offices, retail spaces, warehouses
- **Comprehensive characteristics**: Area, bedrooms, bathrooms, features, utilities
- **Financial information**: Purchase price, current value
- **Legal information**: Title deeds, ownership details

### 3. Renters
- **Personal information**: Contact details, identification
- **Employment details**: Job information, income
- **Financial profile**: Credit score, bank information
- **Rental preferences**: Budget, location preferences, requirements
- **Emergency contacts**: Family or friend contacts

## API Endpoints

### Base URL
```
/api/v1/imports
```

### Authentication
All endpoints require authentication via JWT token in the Authorization header:
```
Authorization: Bearer <jwt_token>
```

### Endpoints

#### 1. Create Import Job
```http
POST /jobs
Content-Type: multipart/form-data
```

**Form Parameters:**
- `file` (required): CSV file to import
- `job_type` (required): Import type (`owners`, `properties`, `renters`)
- `skip_duplicates` (boolean): Skip duplicate records
- `update_existing` (boolean): Update existing records
- `validate_only` (boolean): Only validate, don't import
- `batch_size` (integer): Number of records to process in each batch (default: 100)
- `continue_on_error` (boolean): Continue processing on validation errors
- `duplicate_strategy` (string): How to handle duplicates (`skip`, `update`, `error`)

**Response:**
```json
{
  "id": "uuid",
  "job_type": "owners",
  "status": "pending",
  "file_name": "owners.csv",
  "total_records": 0,
  "created_at": "2024-01-01T00:00:00Z"
}
```

#### 2. List Import Jobs
```http
GET /jobs?limit=20&offset=0
```

**Query Parameters:**
- `limit` (integer): Number of jobs to return (default: 20)
- `offset` (integer): Number of jobs to skip (default: 0)

**Response:**
```json
{
  "jobs": [...],
  "total": 150,
  "limit": 20,
  "offset": 0
}
```

#### 3. Get Import Job
```http
GET /jobs/{job_id}
```

**Response:**
```json
{
  "id": "uuid",
  "job_type": "owners",
  "status": "completed",
  "file_name": "owners.csv",
  "total_records": 100,
  "processed_count": 100,
  "success_count": 95,
  "error_count": 5,
  "skipped_count": 0,
  "progress": 100.0,
  "started_at": "2024-01-01T00:00:00Z",
  "completed_at": "2024-01-01T00:05:00Z",
  "summary": {
    "owners_created": 95,
    "owners_updated": 0,
    "validation_errors": 5,
    "duplicates_found": 0
  },
  "error_summary": [...]
}
```

#### 4. Validate Import Job
```http
POST /jobs/{job_id}/validate
```

Validates the CSV file without importing the data.

#### 5. Process Import Job
```http
POST /jobs/{job_id}/process
```

Starts processing the import job asynchronously.

**Response:**
```json
{
  "message": "Import job processing started",
  "job_id": "uuid"
}
```

#### 6. Cancel Import Job
```http
POST /jobs/{job_id}/cancel
```

Cancels a pending or processing import job.

#### 7. Get CSV Template
```http
GET /templates/{type}
```

**Parameters:**
- `type`: Import type (`owners`, `properties`, `renters`)

Downloads a CSV template with headers and sample data.

## Real-time Progress Tracking

### WebSocket Endpoint
```
ws://localhost:8080/api/v1/imports/progress/{job_id}
```

### Connection Requirements
- Valid JWT token in connection headers
- User must have access to the specified job

### Progress Messages
```json
{
  "type": "progress",
  "job_id": "uuid",
  "status": "processing",
  "progress": 45.5,
  "message": "Processing records... (455/1000)",
  "timestamp": "2024-01-01T00:02:30Z",
  "data": {
    "total_records": 1000,
    "processed_count": 455,
    "success_count": 450,
    "error_count": 5,
    "skipped_count": 0,
    "estimated_completion": "2024-01-01T00:05:00Z"
  }
}
```

### Completion Messages
```json
{
  "type": "completed",
  "job_id": "uuid",
  "status": "completed",
  "progress": 100.0,
  "message": "Import completed: 950 successful, 50 errors, 0 skipped",
  "timestamp": "2024-01-01T00:05:00Z",
  "data": {
    "total_records": 1000,
    "success_count": 950,
    "error_count": 50,
    "skipped_count": 0,
    "summary": {...},
    "error_summary": [...]
  }
}
```

## CSV File Formats

### Property Owners CSV Format

#### Required Fields
- `owner_type`: "individual" or "corporate"
- `email`: Valid email address (unique identifier)
- For individuals: `first_name`, `last_name`
- For corporations: `company_name`

#### Optional Fields
- Personal information: `phone`, `profession`, `nationality`, `date_of_birth`, `place_of_birth`
- Address: `address_street`, `address_city`, `address_postal_code`, `address_country`
- Financial: `tax_management_preference`, `default_commission_type`, `default_commission_value`
- Banking: `bank_name`, `account_number`, `account_holder_name`, `iban`
- Other: `status`, `notes`

#### Sample CSV
```csv
owner_type,first_name,last_name,company_name,email,phone,status
individual,John,Doe,,john.doe@example.com,+221771234567,active
corporate,,,ACME Properties,info@acmeproperties.sn,+221338901234,active
```

### Properties CSV Format

#### Required Fields
- `title`: Property title
- `property_type`: house, apartment, condo, commercial, land, warehouse, office, retail, mixed_use
- `owner_email`: Email of the property owner (must exist in system)
- `address_street`, `address_city`: Location information
- `total_area`: Total area in square meters
- `bedrooms`, `bathrooms`: Number of rooms

#### Optional Fields
- Description, status, neighborhood, GPS coordinates
- Physical characteristics: living area, land area, floors, parking spaces, year built, condition, furnishing
- Features: garden, pool, balcony, terrace, elevator, security, etc.
- Utilities: electricity, water, gas, internet availability
- Financial: purchase price, current value with currency
- Legal: title deed number, ownership type, tax ID

#### Sample CSV
```csv
title,property_type,owner_email,address_street,address_city,total_area,bedrooms,bathrooms
Modern 3BR Apartment,apartment,john.doe@example.com,456 Avenue Hassan II,Dakar,120.5,3,2
Family House,house,john.doe@example.com,789 Route des Almadies,Dakar,200.0,4,3
```

### Renters CSV Format

#### Required Fields
- `first_name`, `last_name`: Renter's name
- `email`: Valid email address (unique identifier)
- `phone`: Contact phone number

#### Optional Fields
- Personal: `date_of_birth`, `government_id`, `government_id_type`
- Emergency contact: name, relationship, phone, email
- Employment: employer, job title, employment type, monthly income, currency
- Financial: credit score, bank information
- Preferences: max rent, preferred areas, minimum bedrooms/bathrooms, requirements
- Status information and notes

#### Sample CSV
```csv
first_name,last_name,email,phone,monthly_income,max_rent,preferred_areas
Jane,Smith,jane.smith@example.com,+221771234568,800000,300000,"Plateau,Almadies"
Ousmane,Ba,ousmane.ba@gmail.com,+221771234571,1200000,400000,"Mermoz,Point E"
```

## Error Handling and Validation

### Validation Rules

#### Owner Validation
- Email format and uniqueness
- Owner type validation (individual/corporate)
- Required fields based on owner type
- Date format validation (YYYY-MM-DD)
- Phone number format
- Commission value numeric validation

#### Property Validation
- Property type validation
- Owner email must exist in system
- Numeric validations (area, room counts)
- GPS coordinates range validation (-90 to 90 for latitude, -180 to 180 for longitude)
- Boolean field validation for features

#### Renter Validation
- Email format and uniqueness
- Required personal information
- Date format validation
- Credit score range (300-850)
- Numeric validations (income, rent amounts)
- Emergency contact email format

### Error Response Format
```json
{
  "row": 5,
  "field": "email",
  "message": "Invalid email format",
  "code": "INVALID_EMAIL",
  "value": "invalid-email",
  "severity": "error"
}
```

### Common Error Codes
- `REQUIRED_FIELD`: Missing required field
- `INVALID_EMAIL`: Invalid email format
- `INVALID_PHONE`: Invalid phone number format
- `INVALID_DATE`: Invalid date format
- `INVALID_NUMBER`: Invalid numeric value
- `INVALID_RANGE`: Value outside valid range
- `INVALID_VALUE`: Invalid value for field
- `DUPLICATE_EMAIL`: Email already exists
- `OWNER_NOT_FOUND`: Referenced owner not found

## Best Practices

### CSV File Preparation
1. **Use UTF-8 encoding** to support international characters
2. **Include headers** as the first row
3. **Escape commas** in text fields with quotes
4. **Use consistent date format** (YYYY-MM-DD)
5. **Validate data** before import to reduce errors
6. **Start with small batches** for testing

### Import Process
1. **Download templates** for correct format
2. **Validate first** before full import
3. **Import owners first**, then properties, then renters
4. **Monitor progress** through WebSocket connection
5. **Review error reports** and fix issues
6. **Use duplicate strategies** appropriately

### Performance Considerations
- Batch size affects memory usage and performance
- Larger files may take longer to process
- WebSocket connections provide real-time updates
- Consider network timeouts for large imports

## Integration Examples

### JavaScript/Frontend Integration
```javascript
// Upload CSV file
const formData = new FormData();
formData.append('file', csvFile);
formData.append('job_type', 'owners');
formData.append('batch_size', '100');

const response = await fetch('/api/v1/imports/jobs', {
  method: 'POST',
  headers: {
    'Authorization': `Bearer ${token}`
  },
  body: formData
});

const job = await response.json();

// Connect to progress WebSocket
const ws = new WebSocket(`ws://localhost:8080/api/v1/imports/progress/${job.id}`, {
  headers: { 'Authorization': `Bearer ${token}` }
});

ws.onmessage = (event) => {
  const update = JSON.parse(event.data);
  console.log(`Progress: ${update.progress}%`);
};

// Start processing
await fetch(`/api/v1/imports/jobs/${job.id}/process`, {
  method: 'POST',
  headers: {
    'Authorization': `Bearer ${token}`
  }
});
```

### cURL Examples
```bash
# Upload and create import job
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@owners.csv" \
  -F "job_type=owners" \
  -F "batch_size=100" \
  http://localhost:8080/api/v1/imports/jobs

# Get job status
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/imports/jobs/job-id

# Start processing
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/imports/jobs/job-id/process

# Download template
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/imports/templates/owners \
  -o owners_template.csv
```

## Migration Workflow

### Recommended Migration Order
1. **Property Owners**: Import all individual and corporate owners first
2. **Properties**: Import properties and link them to owners
3. **Renters**: Import renter profiles for tenant management

### Data Mapping from Legacy Systems
- Map legacy owner IDs to email addresses
- Convert property types to supported values
- Standardize date formats
- Normalize phone number formats
- Convert currency values appropriately

### Post-Import Verification
1. Verify record counts match expectations
2. Check data integrity and relationships
3. Test search and filtering functionality
4. Validate financial calculations
5. Confirm user access and permissions

## Troubleshooting

### Common Issues
- **File encoding problems**: Use UTF-8 encoding
- **Large file timeouts**: Split into smaller files
- **Memory issues**: Reduce batch size
- **Validation errors**: Check data formats
- **Permission errors**: Verify authentication

### Support and Monitoring
- Import job logs are stored for debugging
- Error summaries provide detailed validation information
- WebSocket connections show real-time progress
- Failed jobs can be retried after fixing data

## Security Considerations

### Data Protection
- Files are validated before processing
- User authentication required for all operations
- Tenant isolation ensures data security
- Audit logs track all import activities

### Access Control
- Only authorized users can import data
- Tenant-based data isolation
- Role-based permissions for import operations
- Secure file storage and cleanup

This comprehensive bulk import feature enables agencies to efficiently migrate their customer assets to the MAAGI platform while maintaining data integrity and providing excellent user experience through real-time progress tracking and detailed error reporting.