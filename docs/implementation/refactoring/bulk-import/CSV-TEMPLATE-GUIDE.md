# CSV Import Templates Guide

**Version**: 1.0
**Last Updated**: 2025-11-02
**Status**: Production Ready

---

## Overview

This guide provides CSV template specifications for bulk importing entities into the MAAGI system. Each entity type has specific required and optional fields with validation rules.

## General CSV Requirements

### File Format
- **Encoding**: UTF-8
- **Delimiter**: Comma (`,`)
- **Line Ending**: LF (`\n`) or CRLF (`\r\n`)
- **Header Row**: Required (first row must contain field names)
- **Max File Size**: 10MB
- **Max Rows**: Unlimited (processed in batches of 100)

### Field Rules
- **Required fields**: Must not be empty
- **Optional fields**: Can be empty or omitted
- **Email fields**: Must contain `@` and `.`
- **UUID fields**: Must be valid UUID format
- **Numeric fields**: Must be valid numbers
- **Enum fields**: Must match allowed values exactly (case-sensitive)

### Import Options
- **skip_duplicates**: Skip records that already exist (default: `false`)
- **continue_on_error**: Continue processing even if some records fail (default: `true`)
- **validate_only**: Only validate records without creating them (default: `false`)

---

## 1. Prospect Import Template

### Description
Import rental prospects with contact information and preferences.

### CSV Template

```csv
email,first_name,last_name,phone_number,source,interested_properties,tags,notes
john.doe@example.com,John,Doe,+1-555-0123,website,,"urgent,high-priority",Looking for 2-bedroom apartment
jane.smith@example.com,Jane,Smith,+1-555-0456,referral,,,
bob.jones@example.com,Bob,Jones,,walk_in,,,First-time renter
```

### Field Specifications

| Field | Type | Required | Description | Example | Validation |
|-------|------|----------|-------------|---------|------------|
| `email` | email | ✅ Yes | Prospect's email address | `john.doe@example.com` | Must be valid email format |
| `first_name` | string | ✅ Yes | Prospect's first name | `John` | Cannot be empty |
| `last_name` | string | ✅ Yes | Prospect's last name | `Doe` | Cannot be empty |
| `phone_number` | string | ❌ No | Phone number with country code | `+1-555-0123` | None |
| `source` | enum | ❌ No | How prospect found us | `website` | See allowed values below |
| `interested_properties` | string | ❌ No | Comma-separated property UUIDs | `uuid1,uuid2` | Valid UUIDs |
| `tags` | string | ❌ No | Comma-separated tags | `urgent,vip` | None |
| `notes` | string | ❌ No | Additional notes | `Looking for...` | None |

### Allowed Values for `source`
- `website` - Found through website
- `agent` - Referred by agent
- `referral` - Word of mouth
- `walk_in` - Walk-in customer
- `social_media` - Social media platforms
- `advertisement` - Paid advertising
- `unknown` - Unknown source (default)

### Example API Call

```bash
curl -X POST http://localhost:8080/api/v1/imports/jobs \
  -H "Authorization: Bearer $TOKEN" \
  -F "type=prospects" \
  -F "file=@prospects.csv" \
  -F "skip_duplicates=true" \
  -F "continue_on_error=true"
```

---

## 2. Owner Import Template

### Description
Import property owners with contact and organizational information. Supports multiple owner types: individuals, companies, trusts, and partnerships.

### CSV Template

```csv
email,first_name,last_name,owner_type,company_name,manager_name,phone,address_street,address_city,address_postal_code,address_country
john.owner@example.com,John,Smith,individual,,,+1-555-0123,123 Main Street,New York,10001,USA
company@holdings.com,,,company,ABC Property Holdings Inc.,Jane Manager,+1-555-0456,456 Corporate Blvd,Boston,02101,USA
trust@example.com,,,trust,Smith Family Trust,,+1-555-0789,789 Trust Lane,Chicago,60601,USA
```

### Field Specifications

| Field | Type | Required | Description | Example | Validation |
|-------|------|----------|-------------|---------|------------|
| `email` | email | ✅ Yes | Owner's email address | `john@example.com` | Must be valid email |
| `first_name` | string | ⚠️ Conditional | First name (required for individuals) | `John` | Required if `owner_type=individual` |
| `last_name` | string | ⚠️ Conditional | Last name (required for individuals) | `Smith` | Required if `owner_type=individual` |
| `owner_type` | enum | ❌ No | Type of ownership | `individual` | See allowed values below (default: `individual`) |
| `company_name` | string | ⚠️ Conditional | Company/org name (required for non-individuals) | `ABC Holdings` | Required if `owner_type` is not `individual` |
| `manager_name` | string | ❌ No | Manager or contact person | `Jane Doe` | None |
| `phone` | string | ❌ No | Phone number | `+1-555-0123` | None |
| `address_street` | string | ❌ No | Street address | `123 Main St` | None |
| `address_city` | string | ❌ No | City | `New York` | None |
| `address_postal_code` | string | ❌ No | Postal/ZIP code | `10001` | None |
| `address_country` | string | ❌ No | Country | `USA` | None |

### Allowed Values for `owner_type`
- `individual` - Individual person (default)
- `company` - Corporation or LLC
- `trust` - Trust fund or estate
- `partnership` - Business partnership

### Conditional Validation Rules
- **If `owner_type = individual`**: `first_name` and `last_name` are required
- **If `owner_type = company|trust|partnership`**: `company_name` is required
- **Default behavior**: If `owner_type` is not specified, defaults to `individual`

### Example API Call

```bash
curl -X POST http://localhost:8080/api/v1/imports/jobs \
  -H "Authorization: Bearer $TOKEN" \
  -F "type=owners" \
  -F "file=@owners.csv" \
  -F "skip_duplicates=true"
```

---

## 3. Property Import Template

### Description
Import properties with detailed information including address, characteristics, and ownership. This is the most complex import template with extensive validation.

### CSV Template

```csv
title,property_type,owner_id,city,address_street,address_neighborhood,address_postal_code,address_country,total_area,bedrooms,bathrooms,floors,year_built,parking_spaces,has_garden,has_pool,condition,furnishing,description,available_date
Modern Apartment,apartment,550e8400-e29b-41d4-a716-446655440000,Dakar,Avenue des Almadies 123,Almadies,12000,Senegal,120,3,2,1,2020,2,false,true,excellent,furnished,Luxury apartment with ocean view,2025-01-01
Family House,house,550e8400-e29b-41d4-a716-446655440001,Dakar,Rue de la République 456,Plateau,11000,Senegal,250,4,3,2,2018,3,true,false,good,unfurnished,Spacious family home,2025-02-01
Office Space,office,550e8400-e29b-41d4-a716-446655440002,Dakar,Boulevard du Centenaire 789,Centre-Ville,10000,Senegal,300,,,,2019,5,false,false,excellent,unfurnished,Modern office space,2025-03-01
```

### Field Specifications

| Field | Type | Required | Description | Example | Validation |
|-------|------|----------|-------------|---------|------------|
| `title` | string | ✅ Yes | Property title/name | `Modern Apartment` | Cannot be empty |
| `property_type` | enum | ✅ Yes | Type of property | `apartment` | See allowed values below |
| `owner_id` | UUID | ✅ Yes | Owner's UUID | `550e8400-...` | Must be valid UUID format |
| `city` | string | ✅ Yes | City location | `Dakar` | Cannot be empty |
| `address_street` | string | ✅ Yes | Street address | `123 Main St` | Cannot be empty |
| `total_area` | number | ✅ Yes | Total area in m² | `120` | Must be > 0 |
| `address_neighborhood` | string | ❌ No | Neighborhood/district | `Almadies` | None |
| `address_postal_code` | string | ❌ No | Postal code | `12000` | None |
| `address_country` | string | ❌ No | Country | `Senegal` | Defaults to Senegal |
| `bedrooms` | integer | ❌ No | Number of bedrooms | `3` | Must be ≥ 0 |
| `bathrooms` | integer | ❌ No | Number of bathrooms | `2` | Must be ≥ 0 |
| `floors` | integer | ❌ No | Number of floors | `2` | Must be ≥ 0 |
| `year_built` | integer | ❌ No | Year of construction | `2020` | Must be 1800-2100 |
| `parking_spaces` | integer | ❌ No | Number of parking spaces | `2` | Must be ≥ 0 |
| `has_garden` | boolean | ❌ No | Has garden/yard | `true` | `true` or `false` |
| `has_pool` | boolean | ❌ No | Has swimming pool | `false` | `true` or `false` |
| `condition` | enum | ❌ No | Property condition | `excellent` | See allowed values below |
| `furnishing` | enum | ❌ No | Furnishing status | `furnished` | See allowed values below |
| `description` | string | ❌ No | Detailed description | `Luxury...` | None |
| `available_date` | date | ❌ No | Availability date | `2025-01-01` | Format: YYYY-MM-DD |

### Allowed Values for `property_type`
- `apartment` - Apartment/flat
- `house` - Detached house
- `villa` - Villa
- `townhouse` - Townhouse/row house
- `studio` - Studio apartment
- `duplex` - Duplex
- `penthouse` - Penthouse
- `office` - Office space
- `retail` - Retail space
- `warehouse` - Warehouse
- `land` - Land plot
- `other` - Other type

### Allowed Values for `condition`
- `excellent` - Excellent condition
- `good` - Good condition
- `fair` - Fair condition
- `needs_renovation` - Needs renovation

### Allowed Values for `furnishing`
- `furnished` - Fully furnished
- `semi_furnished` - Partially furnished
- `unfurnished` - Not furnished

### Example API Call

```bash
curl -X POST http://localhost:8080/api/v1/imports/jobs \
  -H "Authorization: Bearer $TOKEN" \
  -F "type=properties" \
  -F "file=@properties.csv" \
  -F "skip_duplicates=false" \
  -F "continue_on_error=true"
```

---

## Error Handling

### Validation Errors

If records fail validation, they will be skipped with detailed error messages:

```json
{
  "row_number": 3,
  "validation_errors": [
    {
      "column": "email",
      "value": "invalid-email",
      "message": "invalid email format"
    },
    {
      "column": "owner_type",
      "value": "invalid_type",
      "message": "invalid owner_type: invalid_type (must be: individual, company, trust, or partnership)"
    }
  ]
}
```

### Processing Errors

If records fail during processing (e.g., database errors):

```json
{
  "row_number": 5,
  "processing_errors": [
    {
      "code": "duplicate",
      "message": "Prospect with email john@example.com already exists"
    }
  ]
}
```

---

## Monitoring Import Progress

### Polling Job Status

After creating an import job, poll the status endpoint:

```bash
curl http://localhost:8080/api/v1/imports/jobs/{job_id} \
  -H "Authorization: Bearer $TOKEN"
```

Response:
```json
{
  "success": true,
  "data": {
    "job": {
      "id": "uuid",
      "type": "prospects",
      "status": "processing",
      "total_records": 1000,
      "processed_records": 450,
      "successful_records": 445,
      "failed_records": 5,
      "progress_percent": 45.0
    }
  }
}
```

### WebSocket Real-Time Updates

Connect to WebSocket for real-time progress updates:

```javascript
const ws = new WebSocket('ws://localhost:8080/api/v1/ws');
ws.onmessage = (event) => {
  const notification = JSON.parse(event.data);
  if (notification.topic === 'import.job.status_changed') {
    console.log('Progress:', notification.data.progress_percent + '%');
  }
};
```

---

## Best Practices

### 1. Data Preparation
- ✅ Validate data before upload using spreadsheet software
- ✅ Remove duplicate rows
- ✅ Ensure required fields are populated
- ✅ Use consistent formatting (dates, phone numbers)
- ✅ Test with small sample file first

### 2. Import Strategy
- ✅ Start with validate-only mode to check for errors
- ✅ Use skip_duplicates for incremental imports
- ✅ Set continue_on_error=true for large imports
- ✅ Import in order: owners → properties → prospects
- ✅ Keep backup of original CSV files

### 3. Error Resolution
- ✅ Download failed records CSV
- ✅ Fix validation errors
- ✅ Re-import failed records
- ✅ Check logs for processing errors
- ✅ Contact support if issues persist

### 4. Performance Optimization
- ✅ Split large files (>10,000 rows) into smaller batches
- ✅ Avoid importing during peak hours
- ✅ Remove unnecessary optional fields
- ✅ Use proper data types (don't quote numbers)

---

## Troubleshooting

### Common Issues

#### Issue: "Invalid email format"
**Cause**: Email missing `@` or `.`
**Solution**: Ensure all emails have format `user@domain.com`

#### Issue: "Required field missing"
**Cause**: Required field is empty or contains only whitespace
**Solution**: Populate all required fields with valid data

#### Issue: "Invalid UUID format"
**Cause**: Owner ID is not a valid UUID
**Solution**: Use valid UUID format: `550e8400-e29b-41d4-a716-446655440000`

#### Issue: "Duplicate record"
**Cause**: Record with same unique identifier already exists
**Solution**: Use `skip_duplicates=true` or remove duplicate from CSV

#### Issue: "File too large"
**Cause**: CSV file exceeds 10MB limit
**Solution**: Split file into smaller batches

---

## API Reference

### Get Template

Retrieve the template structure for an entity type:

```bash
curl http://localhost:8080/api/v1/imports/templates/prospects \
  -H "Authorization: Bearer $TOKEN"
```

Response includes field specifications, examples, and sample data.

### List Templates

Get all available templates:

```bash
curl http://localhost:8080/api/v1/imports/templates \
  -H "Authorization: Bearer $TOKEN"
```

---

## Support

For additional support:
- **Documentation**: See [IMPLEMENTATION-COMPLETE.md](./IMPLEMENTATION-COMPLETE.md)
- **API Docs**: See [WEBSOCKET-INTEGRATION-GUIDE.md](./WEBSOCKET-INTEGRATION-GUIDE.md)
- **Issues**: Check existing import jobs for error patterns

---

**Version**: 1.0
**Last Updated**: 2025-11-02
**Next Review**: After Phase 2 completion
