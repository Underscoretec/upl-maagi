# Bulk Import Template Fields Reference

This document provides a comprehensive reference for the mandatory and optional fields in the **Renter** and **Lease** import templates.

---

## Table of Contents

1. [Renter Import Template](#renter-import-template)
2. [Lease Import Template](#lease-import-template)
3. [Validation Rules](#validation-rules)
4. [Lookup Logic](#lookup-logic)

---

## Renter Import Template

### Overview

The Renter import template allows bulk importing of renter (tenant) profiles. It supports both **individual** renters and **company/legal entity** renters. Phone number is required as the primary identifier, while email is optional.

### Renter Types

The template supports four renter types:

| Type | Description | Required Fields |
|------|-------------|-----------------|
| `individual` (default) | Natural person | `first_name`, `last_name`, `phone` |
| `company` | Registered company | `company_name`, `phone` |
| `association` | Non-profit organization | `company_name`, `phone` |
| `government` | Government entity | `company_name`, `phone` |

### Field Reference

| Field Name | Display Name | Required | Data Type | Description | Example |
|------------|--------------|----------|-----------|-------------|---------|
| `renter_type` | Renter Type | No | string | Type: individual, company, association, government (default: individual) | `individual` |
| `first_name` | First Name | Conditional* | string | Renter's first name (required for individual) | `Amadou` |
| `last_name` | Last Name | Conditional* | string | Renter's last name (required for individual) | `Diallo` |
| `company_name` | Company Name | Conditional** | string | Legal or trading name (required for company types) | `Senegal Tech SARL` |
| `registration_number` | Registration Number | No | string | Company registration/NINEA number | `SN12345678901234` |
| `contact_person_name` | Contact Person | No | string | Who to ask for when calling | `Fatou Sow` |
| `renter_salutation` | Renter Title | No | string | Title of the renter, or of the contact person for a company: M., Mme, Mlle, Dr, Me, Pr. An unknown value is left empty with a warning. | `Mme` |
| `phone` | Phone Number | **Yes** | string | Primary phone number (Senegalese format) | `+221771234567` |
| `email` | Email | No | email | Email address (optional) | `amadou@example.com` |
| `secondary_phone` | Secondary Phone | No | string | Alternative phone number | `+221338001234` |
| `date_of_birth` | Date of Birth | No | date | Date of birth (YYYY-MM-DD) | `1985-03-15` |
| `id_type` | ID Type | No | string | Type of government ID | `national_id` |
| `id_number` | ID Number | No | string | Government ID number (encrypted) | `SN123456789` |
| `employer_name` | Employer Name | No | string | Current employer name | `Sonatel` |
| `job_title` | Job Title | No | string | Current job title | `Software Engineer` |
| `monthly_income` | Monthly Income | No | integer | Monthly income in minor units | `500000` |
| `income_currency` | Income Currency | No | string | Currency code (default: XOF) | `XOF` |
| `emergency_contact_name` | Emergency Contact Name | No | string | Emergency contact person | `Fatou Diallo` |
| `emergency_contact_phone` | Emergency Contact Phone | No | string | Emergency contact phone | `+221771234568` |
| `emergency_contact_relationship` | Emergency Contact Relationship | No | string | Relationship to renter | `spouse` |

### Conditional Requirements

#### * Individual Renters
For `renter_type = individual` (or if omitted):
- `first_name` - **Required**
- `last_name` - **Required**

#### ** Company Renters
For `renter_type` = `company`, `association`, or `government`:
- `company_name` - **Required**

### Mandatory Fields Summary

| Field | Reason |
|-------|--------|
| `phone` | Primary identifier (always required) |
| `first_name` + `last_name` | Required for individual renters |
| `company_name` | Required for company/association/government renters |

### Optional Fields by Category

#### Company Information (for company types)
- `registration_number` - NINEA or company registration number
- `contact_person_name` - Name of person to ask for when calling

#### Contact Information
- `email` - Optional because some renters may not have email
- `secondary_phone` - Alternative contact number

#### Personal Information (primarily for individuals)
- `date_of_birth` - For age verification and records

#### Identity Documents
- `id_type` - Allowed values: `passport`, `national_id`, `driver_license`, `voter_card`, `other`
- `id_number` - Encrypted at rest for security

#### Employment Information (primarily for individuals)
- `employer_name` - For income verification
- `job_title` - For employment records
- `monthly_income` - In minor currency units (e.g., 500000 = 5,000.00 XOF)
- `income_currency` - Defaults to XOF if not specified

#### Emergency Contact
- `emergency_contact_name`
- `emergency_contact_phone`
- `emergency_contact_relationship` - Allowed values: `spouse`, `parent`, `sibling`, `child`, `friend`, `colleague`, `other`

### Sample CSV

```csv
renter_type,first_name,last_name,company_name,registration_number,contact_person_name,phone,email,date_of_birth,id_type,id_number,employer_name,job_title,monthly_income,income_currency,emergency_contact_name,emergency_contact_phone,emergency_contact_relationship
individual,Amadou,Diallo,,,,+221771234567,amadou@example.com,1985-03-15,national_id,SN123456789,Sonatel,Software Engineer,500000,XOF,Fatou Diallo,+221771234568,spouse
company,,,Senegal Tech Solutions SARL,SN12345678901234,Fatou Sow,+221338001234,info@sentech.sn,,,,,,,,,
individual,Moussa,Ndiaye,,,,771234567,moussa@gmail.com,1990-06-20,passport,P12345678,,,,,,,
association,,,Association des Locataires,ASC-2024-001,Moussa Ndiaye,+221776655443,contact@alp.sn,,,,,,,,,
```

---

## Lease Import Template

### Overview

The Lease import template allows bulk importing of lease agreements. It supports flexible property and renter identification through multiple lookup options.

### Field Reference

| Field Name | Display Name | Required | Data Type | Description | Example |
|------------|--------------|----------|-----------|-------------|---------|
| `property_id` | Property ID | Conditional* | uuid | Property UUID | `550e8400-e29b-41d4-...` |
| `property_code` | Property Code | Conditional* | string | Human-readable property code | `ABC12-XY345-K` |
| `renter_id` | Renter ID | Conditional** | uuid | Renter UUID | `550e8400-e29b-41d4-...` |
| `renter_email` | Renter Email | Conditional** | email | Renter email for lookup | `amadou@example.com` |
| `renter_phone` | Renter Phone | Conditional** | string | Renter phone for lookup | `+221771234567` |
| `owner_id` | Owner ID | No*** | uuid | Property owner UUID (derived from property if not provided) | `550e8400-e29b-41d4-...` |
| `monthly_rent` | Monthly Rent | **Yes** | number | Monthly rent amount | `500000` |
| `security_deposit` | Security Deposit | **Yes** | number | Security deposit amount | `1000000` |
| `currency` | Currency | No | string | Currency code (default: XOF) | `XOF` |
| `start_date` | Start Date | **Yes** | date | Lease start date (YYYY-MM-DD) | `2024-01-01` |
| `end_date` | End Date | **Yes** | date | Lease end date (YYYY-MM-DD) | `2024-12-31` |
| `payment_day` | Payment Day | No | number | Day of month rent is due (1-28) | `1` |
| `one_time_fees` | One-Time Fees | No | string | Formatted fee string | `Application Fee:50000:false` |
| `recurring_fees` | Recurring Fees | No | string | Formatted fee string | `Maintenance:25000:monthly` |
| `utilities_included` | Utilities Included | No | string | Comma-separated list | `water,electricity` |
| `pets_allowed` | Pets Allowed | No | boolean | Whether pets are allowed | `false` |

### Conditional Requirements

#### * Property Identification (one required)
At least ONE of the following must be provided:
- `property_id` - Direct UUID reference
- `property_code` - Human-readable code for lookup

#### ** Renter Identification (one required)
At least ONE of the following must be provided:
- `renter_id` - Direct UUID reference
- `renter_email` - Email address for lookup
- `renter_phone` - Phone number for lookup

#### *** Owner Identification (optional - derived from property)
The `owner_id` field is **optional**. If not provided, it will be automatically derived from the property's owner:
- When using `property_code`: Owner is automatically resolved from the property lookup
- When using `property_id`: Owner can be resolved if the property service is configured
- **Explicit override**: You can still provide `owner_id` to override the property's owner (useful for property management scenarios where the landlord differs from the property owner)

### Mandatory Fields Summary

| Field | Reason |
|-------|--------|
| `property_id` OR `property_code` | To identify the property being leased |
| `renter_id` OR `renter_email` OR `renter_phone` | To identify the renter |
| `monthly_rent` | Core lease financial term |
| `security_deposit` | Required financial term |
| `start_date` | Lease period start |
| `end_date` | Lease period end |

> **Note**: `owner_id` is no longer mandatory. It will be automatically derived from the property if not provided.

### Optional Fields by Category

#### Financial
- `currency` - Defaults to XOF
- `payment_day` - Defaults to 1 (1st of month)

#### Fees
- `one_time_fees` - Format: `name:amount:refundable;name:amount:refundable`
  - Example: `Application Fee:50000:false;Key Deposit:20000:true`
- `recurring_fees` - Format: `name:amount:frequency;name:amount:frequency`
  - Frequency values: `monthly`, `quarterly`, `annually`
  - Example: `Maintenance:25000:monthly;Garbage:10000:monthly`

#### Lease Terms
- `utilities_included` - Comma-separated: `water,electricity,gas,internet`
- `pets_allowed` - Boolean: `true` or `false`

### Sample CSV

```csv
property_id,property_code,renter_id,renter_email,renter_phone,owner_id,monthly_rent,security_deposit,currency,start_date,end_date,payment_day,one_time_fees,recurring_fees,utilities_included,pets_allowed
,ABC12-XY345-K,,amadou@example.com,,,500000,1000000,XOF,2024-01-01,2024-12-31,1,Application Fee:50000:false;Key Deposit:20000:true,Maintenance:25000:monthly,"water,electricity",false
550e8400-e29b-41d4-a716-446655440003,,,fatou@example.com,,550e8400-e29b-41d4-a716-446655440005,350000,700000,XOF,2024-03-01,2025-02-28,5,,,true
,XYZ99-AB123-M,,,+221778765432,,450000,900000,XOF,2024-06-01,2025-05-31,1,Key Deposit:15000:true,Garbage:10000:monthly,,false
```

> **Note**: In the first and third rows, `owner_id` is empty - it will be automatically derived from the property.
> In the second row, `owner_id` is explicitly provided (useful when the landlord differs from the property owner).

---

## Validation Rules

### Renter Template Validation

| Field | Validation Rules |
|-------|------------------|
| `first_name` | Required, non-empty string |
| `last_name` | Required, non-empty string |
| `phone` | Required, Senegalese format: `+221XXXXXXXXX` or `7XXXXXXXX` or `3XXXXXXXX` |
| `email` | If provided, must be valid email format |
| `date_of_birth` | If provided, must be `YYYY-MM-DD` format |
| `id_type` | If provided, must be one of allowed values |
| `monthly_income` | If provided, must be non-negative integer |
| `emergency_contact_relationship` | If provided, must be one of allowed values |

### Lease Template Validation

| Field | Validation Rules |
|-------|------------------|
| `property_id` | If provided, must be valid UUID |
| `property_code` | If provided, must exist in system |
| `renter_id` | If provided, must be valid UUID |
| `renter_email` | If provided, must be valid email and exist in system |
| `renter_phone` | If provided, must be valid international format and exist in system |
| `owner_id` | Optional; if provided, must be valid UUID. If not provided, derived from property |
| `monthly_rent` | Required, must be positive number |
| `security_deposit` | Required, must be non-negative number |
| `start_date` | Required, must be `YYYY-MM-DD` format |
| `end_date` | Required, must be `YYYY-MM-DD` format and after `start_date` |
| `payment_day` | If provided, must be 1-28 |
| `one_time_fees` | If provided, must match format `name:amount:refundable` |
| `recurring_fees` | If provided, must match format `name:amount:frequency` |

---

## Lookup Logic

### Property Lookup Priority (Lease Import)

When resolving property from the import record:

1. **`property_id`** - Direct UUID lookup (highest priority)
2. **`property_code`** - Human-readable code lookup

If `property_id` is provided and valid, it takes precedence over `property_code`.

### Renter Lookup Priority (Lease Import)

When resolving renter from the import record:

1. **`renter_id`** - Direct UUID lookup (highest priority)
2. **`renter_email`** - Email-based lookup
3. **`renter_phone`** - Phone-based lookup

The system attempts lookups in this order and uses the first successful match.

### Phone Number Formats

Supported Senegalese phone formats:
- International: `+221XXXXXXXXX` (13 characters)
- Local mobile: `7XXXXXXXX` (9 digits starting with 7)
- Local landline: `3XXXXXXXX` (9 digits starting with 3)

---

## Best Practices

### For Renter Import

1. **Always provide phone number** - It's the primary identifier
2. **Include email when available** - Enables email-based lease linking
3. **Use consistent phone format** - Preferably international format `+221...`
4. **Validate ID numbers** - Ensure they match the ID type

### For Lease Import

1. **Use property_code for readability** - Easier than UUIDs in spreadsheets
2. **Import renters first** - Ensure renter records exist before lease import
3. **Use renter_email for linking** - Most reliable when renters have email
4. **Use renter_phone as fallback** - For renters without email addresses
5. **Validate dates** - Ensure end_date is after start_date

### Import Order Recommendation

For a complete data migration:

1. **Import Owners** - Property owners must exist first
2. **Import Properties** - Link to owners
3. **Import Renters** - Create renter profiles
4. **Import Leases** - Link properties, owners, and renters

---

## Change History

| Date | Version | Changes |
|------|---------|---------|
| 2025-12-20 | 1.0 | Initial documentation |
| 2025-12-20 | 1.1 | Removed deprecated `tenant_user_id`, added `property_code`, renamed `landlord_id` to `owner_id` |
| 2025-12-21 | 1.2 | Made `owner_id` optional - now derived from property when not provided |
