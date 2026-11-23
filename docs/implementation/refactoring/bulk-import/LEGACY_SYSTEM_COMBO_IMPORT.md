# Legacy System Combo Import Guide

## Overview

This document provides recommendations for importing property owners, properties with units, leases, and renters from a legacy system using a single combo file. The approach leverages MAAGI's existing import infrastructure while addressing the challenges of importing interconnected data.

## Executive Summary

### Recommended Approach: **Phased Single-File Import**

Import all data from a single CSV file processed in dependency order:

```
Single CSV File → Parse → Phase 1: Owners → Phase 2: Properties/Units → Phase 3: Renters → Phase 4: Leases
```

This approach:
- Maintains referential integrity through processing order
- Allows cross-referencing via free-form legacy identifiers (`legacy_owner_id`, `legacy_property_id`, `renter_phone`)
- Supports atomic rollback on failure
- Leverages existing lookup mechanisms
- Supports historical data import (expired leases, past renters)

---

## Architecture Options

### Option A: Single Combo Processor (Recommended)

Create a new `LegacyComboImportProcessor` that processes a denormalized CSV where each row contains all entity data.

**Pros:**
- Single file upload
- Atomic transaction support
- Clear error attribution per row
- Familiar CSV workflow for users

**Cons:**
- Data redundancy in CSV (owner repeated per property)
- Larger file sizes
- Complex validation logic

### Option B: Multi-Sheet Excel Import

Use an Excel file with separate sheets for each entity type.

**Pros:**
- Normalized data (no redundancy)
- Clearer data separation
- Easier manual editing

**Cons:**
- Requires Excel parsing library
- More complex file handling
- Cross-sheet reference validation needed

### Option C: Sequential API Calls with Mapping File

Import entities in order, maintaining a mapping file between legacy and MAAGI IDs.

**Pros:**
- Uses existing processors unchanged
- Simplest implementation

**Cons:**
- Multiple file uploads required
- Manual mapping maintenance
- Higher risk of partial failures

---

## Recommended Implementation: Combo CSV Processor

### CSV Structure

The combo CSV uses a **denormalized structure** where each row can represent different entity types based on what fields are populated:

| Row Type | Description | Required Fields |
|----------|-------------|-----------------|
| **Owner-only** | Creates owner without property | `legacy_owner_id`, owner fields, no property/lease fields |
| **Property-only** | Creates property without lease | `legacy_owner_id`, `legacy_property_id`, property fields, no lease fields |
| **Renter-only** | Creates renter without lease | `renter_phone`, renter fields, no lease fields |
| **Full lease** | Creates all entities with lease | All fields including lease dates and rent |
| **Historical lease** | Past lease record | All fields with `lease_status` = `expired`/`terminated` |

```csv
# Row = Flexible entity data - not all fields required
legacy_owner_id,owner_type,owner_first_name,owner_last_name,owner_company_name,owner_email,owner_phone,...,legacy_property_id,property_title,property_type,...,unit_number,unit_type,...,renter_phone,renter_first_name,renter_last_name,...,lease_start_date,lease_end_date,monthly_rent,...
```

### Processing Order

```
1. Extract unique owners → Create/lookup owners → Cache legacy_owner_id → MAAGI ID mapping
2. Extract unique properties → Create properties with owner references → Cache legacy_property_id mapping
3. Extract unique units per property → Create units → Cache unit mapping
4. Extract unique renters → Create/lookup renters (can exist without leases) → Cache renter_phone mapping
5. Create leases with all resolved references (including historical leases)
```

---

## Complete Field Reference

### 1. Owner Fields

| Field | Type | Requirement | Description | Validation |
|-------|------|-------------|-------------|------------|
| `legacy_owner_id` | string | **Mandatory** | Free-form unique identifier from the legacy system for cross-referencing within the import file. Can be any format: numbers, codes, UUIDs, etc. | Max 255 chars, unique within file |
| `owner_type` | enum | Optional | Owner classification | `individual`, `company`, `trust`, `partnership`, `joint_tenancy`. Default: `individual` |
| `owner_first_name` | string | Conditional | First name | Required if `owner_type` = `individual` |
| `owner_last_name` | string | Conditional | Last name | Required if `owner_type` = `individual` |
| `owner_company_name` | string | Conditional | Company/organization name | Required if `owner_type` != `individual` |
| `owner_manager_name` | string | Optional | Contact person for companies | Recommended for non-individual owners |
| `owner_email` | string | Conditional | Email address | Required if `owner_phone` not provided. Valid email format |
| `owner_phone` | string | Conditional | Primary phone | Required if `owner_email` not provided. Min 6 digits |
| `owner_secondary_phone` | string | Optional | Alternative phone | Same format as primary |
| `owner_address_street` | string | Optional | Street address | Free text |
| `owner_address_city` | string | Optional | City | Free text |
| `owner_address_postal_code` | string | Optional | Postal/ZIP code | Free text |
| `owner_address_country` | string | Optional | Country | ISO country code or full name |
| `owner_status` | enum | Optional | Account status | `active`, `inactive`. Default: `active` |
| `owner_passport_number` | string | Optional | Passport number | Encrypted at rest |
| `owner_national_id` | string | Optional | National ID number | Encrypted at rest |
| `owner_tax_id` | string | Optional | Tax identification number | Encrypted at rest |
| `owner_property_tax_account` | string | Optional | Property tax account number | Creates PropertyTaxAccount if provided |
| `owner_property_tax_jurisdiction` | string | Optional | Tax jurisdiction code | Default: `CI` (Côte d'Ivoire) |
| `owner_property_tax_center` | string | Optional | Tax center/office | Free text |

#### Owner Validation Rules

1. **Contact requirement**: Either `owner_email` OR `owner_phone` must be provided
2. **Type-specific names**:
   - Individual: `owner_first_name` + `owner_last_name` required
   - Company/Trust/Partnership: `owner_company_name` required
3. **Duplicate detection**:
   - By phone + name combination (individuals)
   - By phone + company name (companies)
   - By email (if provided)

---

### 2. Property Fields

| Field | Type | Requirement | Description | Validation |
|-------|------|-------------|-------------|------------|
| `legacy_property_id` | string | **Mandatory** | Free-form unique identifier from the legacy system for cross-referencing within the import file. Can be any format used by the source system. | Max 255 chars, unique within file |
| `property_title` | string | **Mandatory** | Property name/title | Min 3 characters |
| `property_type` | enum | **Mandatory** | Property classification | See property types below |
| `property_status` | enum | Optional | Current status | `available`, `partially_rented`, `fully_rented`, `sold`, `under_construction`, `maintenance`, `inactive`. Default: `available` |
| `property_is_multi_unit` | boolean | Optional | Multi-unit flag | Auto-set `true` for building/concession types |
| `property_ownership_model` | enum | Optional | Ownership structure | `single_owner`, `co_ownership`, `unit_ownership`. Default: `single_owner` |
| `property_description` | string | Optional | Property description | Free text |
| **Location Fields** |||||
| `property_address_street` | string | Conditional | Street address | Required if no other location identifier |
| `property_city` | string | **Mandatory** | City | Required |
| `property_country` | string | **Mandatory** | Country | Required |
| `property_region` | string | Optional | Region/state | Free text |
| `property_district` | string | Optional | District/neighborhood | Free text |
| `property_postal_code` | string | Optional | Postal code | Free text |
| `property_neighborhood` | string | Optional | Neighborhood name | Free text |
| **Cadastral Fields** |||||
| `property_lot_number` | string | Conditional | Cadastral lot | Alternative location identifier |
| `property_section` | string | Optional | Cadastral section | Free text |
| `property_parcel` | string | Optional | Cadastral parcel | Free text |
| `property_block` | string | Optional | Cadastral block/ilot | Free text |
| `property_cadastral_reference` | string | Conditional | Full cadastral ref | Alternative location identifier |
| `property_land_registry_ref` | string | Optional | Land registry reference | Free text |
| **Alternative Location** |||||
| `property_municipality` | string | Optional | Municipality/Commune | Free text |
| `property_department` | string | Optional | Department | Free text |
| `property_latitude` | decimal | Conditional | GPS latitude | -90 to 90, alternative location |
| `property_longitude` | decimal | Conditional | GPS longitude | -180 to 180, requires latitude |
| `property_plus_code` | string | Optional | Google Plus Code | Free text |
| `property_what3words` | string | Optional | What3Words address | Free text |
| `property_address_description` | string | Conditional | Location description | Alternative location identifier |
| **Characteristics** |||||
| `property_total_area` | decimal | Optional | Total area (m²) | >= 0 |
| `property_bedrooms` | integer | Optional | Number of bedrooms | >= 0 |
| `property_bathrooms` | integer | Optional | Number of bathrooms | >= 0 |
| `property_floors` | integer | Optional | Number of floors | >= 0 |
| `property_parking_spaces` | integer | Optional | Parking spaces | >= 0 |
| `property_year_built` | integer | Optional | Construction year | 1800-2100 |
| `property_condition` | enum | Optional | Physical condition | `excellent`, `good`, `fair`, `poor`, `renovation_needed` |
| `property_furnishing` | enum | Optional | Furnishing status | `unfurnished`, `semi_furnished`, `fully_furnished` |

#### Property Types

| Value | Description |
|-------|-------------|
| `residential` | General residential |
| `apartment` | Apartment unit |
| `studio` | Studio apartment |
| `house` | Single-family house |
| `villa` | Villa/luxury home |
| `building` | Multi-unit building (auto multi-unit) |
| `concession` | Concession/compound (auto multi-unit) |
| `commercial` | Commercial property |
| `land` | Vacant land |
| `office` | Office space |
| `warehouse` | Warehouse/storage |
| `retail` | Retail space |
| `venue` | Event venue |

#### Location Validation Rules

At least ONE of these must be provided:
1. `property_address_street` (street address)
2. `property_cadastral_reference` (full cadastral)
3. `property_lot_number` + (`property_municipality` OR `property_district`)
4. `property_latitude` + `property_longitude` (GPS coordinates)
5. `property_address_description` + (`property_city` OR `property_municipality`)

---

### 3. Unit Fields

| Field | Type | Requirement | Description | Validation |
|-------|------|-------------|-------------|------------|
| `unit_number` | string | **Mandatory*** | Unit identifier within property | Unique per property. Examples: `A1`, `101`, `G-A` |
| `unit_type` | enum | **Mandatory*** | Unit classification | See unit types below |
| `unit_status` | enum | Optional | Current status | `available`, `rented`, `owner_occupied`, `maintenance`, `renovation`, `reserved`, `inactive`. Default: `available` |
| `unit_floor` | integer | Optional | Floor number | 0 = ground, negative for basement |
| `unit_bedrooms` | integer | Optional | Number of bedrooms | >= 0 |
| `unit_bathrooms` | integer | Optional | Number of bathrooms | >= 0 |
| `unit_total_area` | decimal | Optional | Unit area (m²) | >= 0 |
| `unit_furnishing` | enum | Optional | Furnishing status | `unfurnished`, `partially_furnished`, `furnished` |
| `unit_market_rent` | integer | Optional | Expected rent (minor units) | >= 0, e.g., 15000000 = 150,000 XOF |
| `unit_currency` | string | Optional | Rent currency | ISO currency code. Default: `XOF` |
| `unit_description` | string | Optional | Unit description | Free text |
| `unit_legacy_owner_id` | string | Optional | Unit owner (condo model) | For `unit_ownership` model, references `legacy_owner_id` |

*\* Required for multi-unit properties. For single-unit properties, a default "whole_property" unit is auto-created.*

#### Unit Types

| Value | Description |
|-------|-------------|
| `apartment` | Standard apartment |
| `studio` | Studio/efficiency |
| `penthouse` | Penthouse unit |
| `loft` | Loft apartment |
| `duplex` | Duplex unit |
| `retail` | Retail space |
| `office` | Office unit |
| `warehouse` | Warehouse unit |
| `parking` | Parking space |
| `storage` | Storage unit |
| `commercial` | Commercial unit |
| `whole_property` | Entire property (single-unit) |
| `land` | Land parcel |

---

### 4. Renter Fields

| Field | Type | Requirement | Description | Validation |
|-------|------|-------------|-------------|------------|
| `renter_phone` | string | **Mandatory** | Primary phone (unique identifier) | Min 6 digits, international or local format |
| `renter_type` | enum | Optional | Renter classification | `individual`, `company`, `association`, `government`. Default: `individual` |
| `renter_first_name` | string | Conditional | First name | Required if `renter_type` = `individual` |
| `renter_last_name` | string | Conditional | Last name | Required if `renter_type` = `individual` |
| `renter_company_name` | string | Conditional | Company name | Required if `renter_type` != `individual` |
| `renter_registration_number` | string | Optional | Business registration (NINEA) | Free text |
| `renter_contact_person` | string | Optional | Contact person for companies | Free text |
| `renter_email` | string | Optional | Email address | Valid email format, auto-generated if missing |
| `renter_secondary_phone` | string | Optional | Alternative phone | Same format as primary |
| `renter_date_of_birth` | date | Optional | Date of birth | `YYYY-MM-DD` format |
| `renter_id_type` | enum | Optional | ID document type | `passport`, `national_id`, `driver_license`, `voter_card`, `other` |
| `renter_id_number` | string | Optional | ID document number | Encrypted at rest |
| **Employment** |||||
| `renter_employer_name` | string | Optional | Current employer | Free text |
| `renter_job_title` | string | Optional | Job title | Free text |
| `renter_monthly_income` | integer | Optional | Monthly income (minor units) | >= 0 |
| `renter_income_currency` | string | Optional | Income currency | Default: `XOF` |
| **Emergency Contact** |||||
| `renter_emergency_contact_name` | string | Optional | Emergency contact name | Free text |
| `renter_emergency_contact_phone` | string | Optional | Emergency contact phone | Valid phone format |
| `renter_emergency_contact_relationship` | enum | Optional | Relationship | `spouse`, `parent`, `sibling`, `child`, `friend`, `other` |

#### Renters Without Leases

**Important**: Renters CAN be created without an associated lease. This supports several use cases:

- **Prospect tracking**: Import potential renters who haven't signed a lease yet
- **Historical records**: Import past renters whose lease data may be incomplete
- **Renter pool**: Build a database of known renters before assigning units

To create a renter-only record, include renter fields but leave all lease fields empty (no `lease_start_date`, `lease_end_date`, or `lease_monthly_rent`).

#### Renter Validation Rules

1. **Phone required**: Always mandatory, used as primary lookup key
2. **Type-specific names**:
   - Individual: `renter_first_name` + `renter_last_name` required
   - Company/Association/Government: `renter_company_name` required
3. **Duplicate detection**: By phone number first, then by email
4. **Email generation**: If not provided, generated as `{phone}@imported.local`
5. **Lease independence**: Renter records are created independently of lease records

---

### 5. Lease Fields

| Field | Type | Requirement | Description | Validation |
|-------|------|-------------|-------------|------------|
| `lease_start_date` | date | **Mandatory** | Lease start date | `YYYY-MM-DD` format |
| `lease_end_date` | date | **Mandatory** | Lease end date | `YYYY-MM-DD`, must be after start_date |
| `lease_monthly_rent` | integer | **Mandatory** | Monthly rent (minor units) | > 0, e.g., 50000000 = 500,000 XOF |
| `lease_currency` | string | Optional | Rent currency | ISO code. Default: `XOF` |
| `lease_security_deposit` | integer | Optional | Security deposit (minor units) | >= 0. Default: 0 |
| `lease_payment_day` | integer | Optional | Monthly payment due day | 1-28. Default: 1 |
| `lease_status` | enum | Optional | Current lease status | `draft`, `pending`, `active`, `expired`, `terminated`, `renewed`, `cancelled`. Default: `active` |
| **Fees** |||||
| `lease_one_time_fees` | string | Optional | One-time fees | Format: `name:amount:refundable;...` |
| `lease_recurring_fees` | string | Optional | Recurring fees | Format: `name:amount:frequency;...` |
| `lease_utilities_included` | string | Optional | Included utilities | Comma-separated: `water,electricity,internet` |
| `lease_pets_allowed` | boolean | Optional | Pet policy | `true`, `false`. Default: `false` |
| **Terms** |||||
| `lease_auto_renewal` | boolean | Optional | Auto-renew flag | `true`, `false`. Default: `false` |
| `lease_notice_period_days` | integer | Optional | Notice period | >= 0 days |
| `lease_rent_increase_percent` | decimal | Optional | Annual increase % | >= 0 |
| `lease_late_fee` | integer | Optional | Late fee amount | Minor units |
| `lease_grace_period_days` | integer | Optional | Grace period | >= 0 days |
| **Legacy Reference** |||||
| `legacy_lease_id` | string | Optional | Original system lease ID | Stored in metadata for reference |
| `legacy_contract_number` | string | Optional | Original contract number | Stored in metadata |

#### Fee Format Examples

**One-Time Fees** (`name:amount:refundable`):
```
Application Fee:500000:false;Key Deposit:200000:true;Move-in Cleaning:150000:false
```

**Recurring Fees** (`name:amount:frequency`):
```
Maintenance:250000:monthly;Garbage Collection:100000:monthly;Security:500000:quarterly
```

**Utilities Included**:
```
water,electricity,internet,trash
```

---

## Importing Historical Data

### Historical Renter Records by Unit

To maintain a complete rental history for each unit, import all past leases with appropriate status values. This enables:

- **Rental history reports**: Track all renters who have occupied a unit
- **Revenue analysis**: Historical rent amounts and occupancy periods
- **Reference checking**: Previous tenant information for verification

### Historical Lease Statuses

| Status | Use Case | Description |
|--------|----------|-------------|
| `expired` | Past leases | Lease ended naturally at end date |
| `terminated` | Early terminations | Lease ended before natural expiry |
| `renewed` | Replaced leases | Lease was renewed (link to new lease via metadata) |
| `cancelled` | Never activated | Lease was cancelled before occupancy |

### Importing Multiple Historical Leases for One Unit

Each historical lease should be a separate row in the CSV. The same unit can have multiple leases from different time periods:

```csv
# Same unit (A101) with 3 different renters over time
legacy_owner_id,legacy_property_id,unit_number,renter_phone,lease_start_date,lease_end_date,lease_monthly_rent,lease_status
OWNER-123,PROP-456,A101,+221771111111,2020-01-01,2021-12-31,35000000,expired
OWNER-123,PROP-456,A101,+221772222222,2022-01-01,2023-06-30,40000000,terminated
OWNER-123,PROP-456,A101,+221773333333,2023-08-01,2024-07-31,45000000,active
```

### Historical Data Processing Rules

1. **Chronological order not required**: The processor handles leases in any order
2. **Date overlap validation**: Historical leases (expired/terminated) may overlap in time (data quality issue from legacy)
3. **Active lease validation**: Only ONE active lease per unit is enforced
4. **Unit status calculation**: Based on current active leases only (historical leases don't affect unit status)
5. **Renter association**: Each renter is linked to their lease(s), preserving the full rental history

### Historical Renter Data

When importing historical leases, the associated renter data is preserved:

- Renter profile created/updated with the imported data
- Lease record links renter to unit for the historical period
- Employment and emergency contact data reflects what was known at lease time (can be updated in metadata)

### Legacy Reference Fields

Use these fields to maintain traceability to the original system:

| Field | Purpose |
|-------|---------|
| `legacy_lease_id` | Original lease ID from legacy system |
| `legacy_contract_number` | Original contract/agreement number |
| `legacy_owner_id` | Original owner ID (used for cross-referencing) |
| `legacy_property_id` | Original property ID (used for cross-referencing) |

These values are stored in the entity metadata and can be queried later for reconciliation.

---

## Sample CSV Format

### Full Import with Active Leases

```csv
legacy_owner_id,owner_type,owner_first_name,owner_last_name,owner_company_name,owner_email,owner_phone,legacy_property_id,property_title,property_type,property_address_street,property_city,property_country,unit_number,unit_type,unit_bedrooms,unit_bathrooms,unit_market_rent,renter_phone,renter_type,renter_first_name,renter_last_name,renter_email,lease_start_date,lease_end_date,lease_monthly_rent,lease_security_deposit,lease_status
OWN-2019-001,individual,Amadou,Diallo,,amadou@example.com,+221771234567,BLD-DAKAR-45,Residence Keur Gorgui,building,123 Avenue Bourguiba,Dakar,Senegal,A101,apartment,3,2,50000000,+221777654321,individual,Fatou,Ndiaye,fatou@example.com,2024-01-01,2024-12-31,45000000,90000000,active
OWN-2019-001,individual,Amadou,Diallo,,amadou@example.com,+221771234567,BLD-DAKAR-45,Residence Keur Gorgui,building,123 Avenue Bourguiba,Dakar,Senegal,A102,studio,1,1,25000000,+221776543210,individual,Moussa,Fall,moussa@example.com,2024-02-01,2025-01-31,22000000,44000000,active
12345,company,,,SARL Immobiliere ABC,contact@abc-immo.sn,+221338889999,COMM/PE/2020,Centre Commercial Point E,commercial,45 Rue de Thiong,Dakar,Senegal,B-01,retail,0,1,150000000,+221771112233,company,,,Boutique Mode SARL,boutique@mode.sn,2024-03-01,2027-02-28,140000000,280000000,active
```

### Historical Leases for Unit Rental History

```csv
legacy_owner_id,owner_type,owner_first_name,owner_last_name,owner_company_name,owner_email,owner_phone,legacy_property_id,property_title,property_type,property_address_street,property_city,property_country,unit_number,unit_type,unit_bedrooms,unit_bathrooms,unit_market_rent,renter_phone,renter_type,renter_first_name,renter_last_name,renter_email,lease_start_date,lease_end_date,lease_monthly_rent,lease_security_deposit,lease_status,legacy_lease_id
# Historical lease 1 - Expired (past renter)
OWN-2019-001,individual,Amadou,Diallo,,amadou@example.com,+221771234567,BLD-DAKAR-45,Residence Keur Gorgui,building,123 Avenue Bourguiba,Dakar,Senegal,A101,apartment,3,2,50000000,+221770001111,individual,Ibrahim,Sow,ibrahim@example.com,2020-01-01,2021-12-31,35000000,70000000,expired,LEASE-2020-001
# Historical lease 2 - Terminated early (past renter)
OWN-2019-001,individual,Amadou,Diallo,,amadou@example.com,+221771234567,BLD-DAKAR-45,Residence Keur Gorgui,building,123 Avenue Bourguiba,Dakar,Senegal,A101,apartment,3,2,50000000,+221770002222,individual,Aminata,Ba,aminata@example.com,2022-01-01,2023-06-30,40000000,80000000,terminated,LEASE-2022-015
# Current active lease
OWN-2019-001,individual,Amadou,Diallo,,amadou@example.com,+221771234567,BLD-DAKAR-45,Residence Keur Gorgui,building,123 Avenue Bourguiba,Dakar,Senegal,A101,apartment,3,2,50000000,+221777654321,individual,Fatou,Ndiaye,fatou@example.com,2024-01-01,2024-12-31,45000000,90000000,active,LEASE-2024-003
```

### Renter-Only Records (No Lease)

```csv
legacy_owner_id,owner_type,owner_first_name,owner_last_name,owner_company_name,owner_email,owner_phone,legacy_property_id,property_title,property_type,property_address_street,property_city,property_country,unit_number,unit_type,unit_bedrooms,unit_bathrooms,unit_market_rent,renter_phone,renter_type,renter_first_name,renter_last_name,renter_email,lease_start_date,lease_end_date,lease_monthly_rent,lease_security_deposit,lease_status
# Renter without lease (prospect or historical record with incomplete data)
,,,,,,,,,,,,,,,,,,+221779998888,individual,Oumar,Diop,oumar@example.com,,,,,
,,,,,,,,,,,,,,,,,,+221779997777,company,,,Societe Commerce SARL,commerce@example.com,,,,,
```

### Owner-Only and Property-Only Records

```csv
legacy_owner_id,owner_type,owner_first_name,owner_last_name,owner_company_name,owner_email,owner_phone,legacy_property_id,property_title,property_type,property_address_street,property_city,property_country,unit_number,unit_type,unit_bedrooms,unit_bathrooms,unit_market_rent,renter_phone,renter_type,renter_first_name,renter_last_name,renter_email,lease_start_date,lease_end_date,lease_monthly_rent,lease_security_deposit,lease_status
# Owner only (no property yet)
OWN-PENDING-001,individual,Khady,Mbaye,,khady@example.com,+221771119999,,,,,,,,,,,,,,,,,,,
# Property with vacant unit (no renter/lease)
OWN-2019-001,individual,Amadou,Diallo,,amadou@example.com,+221771234567,BLD-DAKAR-45,Residence Keur Gorgui,building,123 Avenue Bourguiba,Dakar,Senegal,A103,studio,1,1,28000000,,,,,,,,,
```

---

## Processing Algorithm

### Phase 1: Parse and Validate

```
1. Parse CSV file
2. Determine row type based on populated fields:
   - Owner-only: has legacy_owner_id, no legacy_property_id
   - Property-only: has legacy_property_id, no renter_phone or lease dates
   - Renter-only: has renter_phone, no lease dates
   - Full lease: has lease dates and rent
   - Historical lease: has lease dates with status = expired/terminated
3. For each row:
   a. Validate mandatory fields for the determined row type
   b. Validate field formats (dates, emails, phones)
   c. Validate enum values
   d. Check conditional requirements
   e. Collect validation errors
4. If any validation errors, abort with detailed report
```

### Phase 2: Extract Unique Entities

```
1. Extract unique owners (by legacy_owner_id)
2. Extract unique properties (by legacy_property_id)
3. Extract unique units (by legacy_property_id + unit_number)
4. Extract unique renters (by renter_phone) - includes renters without leases
5. Build dependency graph
```

### Phase 3: Create Owners

```
For each unique owner:
1. Check if exists by phone/email
2. If exists:
   a. Verify data matches (warn on conflicts)
   b. Use existing ID
3. If not exists:
   a. Create new owner
   b. Store legacy_owner_id in metadata for traceability
   c. Cache legacy_owner_id → MAAGI ID mapping
```

### Phase 4: Create Properties and Units

```
For each unique property:
1. Resolve legacy_owner_id to owner ID
2. Check if property exists (by legacy ID in metadata or address)
3. Create or update property
4. Store legacy_property_id in metadata
5. For each unit in property:
   a. Create unit with resolved property ID
   b. Store unit mapping
```

### Phase 5: Create Renters

```
For each unique renter (regardless of lease presence):
1. Check if exists by phone, then email
2. If exists, use existing ID
3. If not exists, create new renter
4. Store renter_phone → ID mapping
NOTE: Renters are created independently of leases. A renter
      record with no lease data is valid and will be created.
```

### Phase 6: Create Leases (Active and Historical)

```
For each row with lease data:
1. Resolve legacy_property_id → property ID
2. Resolve unit_number → unit ID (if multi-unit)
3. Resolve renter_phone → renter ID
4. Resolve legacy_owner_id → owner ID
5. Create lease with all resolved references
6. Store legacy_lease_id in metadata if provided
7. For ACTIVE leases only:
   a. Mark unit as rented
   b. Update property status (recalculate from units)
8. For HISTORICAL leases (expired/terminated):
   a. Create lease record with historical status
   b. Do NOT update unit status (historical data only)
```

---

## Error Handling

### Validation Errors (Pre-Import)

| Error Code | Description | Resolution |
|------------|-------------|------------|
| `MISSING_REQUIRED` | Required field missing | Add missing value |
| `INVALID_FORMAT` | Invalid field format | Fix format (date, email, phone) |
| `INVALID_ENUM` | Invalid enum value | Use allowed value |
| `CONDITIONAL_MISSING` | Conditional requirement not met | Add required dependent field |
| `DUPLICATE_KEY` | Duplicate unique identifier | Ensure unique codes |

### Processing Errors (During Import)

| Error Code | Description | Resolution |
|------------|-------------|------------|
| `OWNER_NOT_FOUND` | Referenced owner doesn't exist | Check `legacy_owner_id` spelling |
| `PROPERTY_NOT_FOUND` | Referenced property doesn't exist | Check `legacy_property_id` |
| `RENTER_NOT_FOUND` | Renter lookup failed | Check phone number |
| `UNIT_NOT_FOUND` | Unit doesn't exist in property | Check unit_number |
| `DATE_CONFLICT` | Lease dates conflict with existing active lease | Adjust dates or set one lease as `expired`/`terminated` |
| `DUPLICATE_ACTIVE_LEASE` | Multiple active leases for same unit | Only one lease per unit can be `active` |
| `HISTORICAL_OVERLAP` | Historical leases have date overlaps | Warning only (data quality issue from legacy) |

---

## Implementation Recommendations

### 1. Create New Combo Processor

Create `/internal/modules/import/infrastructure/processors/legacy_combo_import_processor.go`:

```go
type LegacyComboImportProcessor struct {
    ownerService    *ownerServices.OwnerService
    propertyService *propertyServices.PropertyService
    unitService     *propertyServices.UnitService
    renterService   *renterServices.RenterProfileService
    leaseService    *leaseServices.LeaseService

    // Caches for cross-referencing (legacy IDs are free-form strings)
    ownerCache    map[string]domain.ID  // legacy_owner_id → MAAGI ID
    propertyCache map[string]domain.ID  // legacy_property_id → MAAGI ID
    unitCache     map[string]domain.ID  // legacy_property_id:unit_number → MAAGI ID
    renterCache   map[string]domain.ID  // renter_phone → MAAGI ID
}
```

### 2. Add Validation Mode

Always run validation-only pass first:

```go
options := ProcessOptions{
    ValidateOnly:    true,
    ContinueOnError: true,  // Collect all errors
}
```

### 3. Support Dry Run

Allow full processing without committing:

```go
options := ProcessOptions{
    DryRun: true,  // Process but rollback
}
```

### 4. Provide Progress Tracking

Emit progress events for UI:

```go
type ImportProgress struct {
    Phase        string // "owners", "properties", "units", "renters", "leases"
    Total        int
    Processed    int
    Successful   int
    Failed       int
    CurrentItem  string
}
```

### 5. Generate Import Report

After import, generate detailed report:

```json
{
  "summary": {
    "owners_created": 15,
    "owners_existing": 3,
    "properties_created": 25,
    "units_created": 120,
    "renters_created": 95,
    "renters_existing": 12,
    "renters_without_lease": 8,
    "leases_active_created": 87,
    "leases_historical_created": 156
  },
  "warnings": [
    {"row": 45, "field": "owner_email", "message": "Email differs from existing owner"},
    {"row": 78, "field": "lease_dates", "message": "Historical lease overlaps with another historical lease for same unit"}
  ],
  "errors": [],
  "mappings": {
    "owners": {"OWN-2019-001": "uuid-xxx", "12345": "uuid-aaa", ...},
    "properties": {"BLD-DAKAR-45": "uuid-yyy", "COMM/PE/2020": "uuid-bbb", ...}
  }
}
```

---

## Migration Checklist

### Data Preparation
- [ ] Export data from legacy system in CSV format
- [ ] Map legacy fields to MAAGI field names
- [ ] Preserve original legacy IDs as `legacy_owner_id`, `legacy_property_id`, `legacy_lease_id`
- [ ] Validate phone number formats (add country code if missing)
- [ ] Convert amounts to minor units (multiply by 100)
- [ ] Convert dates to `YYYY-MM-DD` format
- [ ] Set appropriate `lease_status` for historical records (`expired`, `terminated`)

### Historical Data Preparation
- [ ] Identify all historical leases per unit
- [ ] Ensure date ranges are documented (even if approximate)
- [ ] Set correct status for each historical lease
- [ ] Include renter data for historical periods (even if incomplete)

### Import Execution
- [ ] Run validation-only import to identify issues
- [ ] Fix all validation errors
- [ ] Review warnings (especially historical date overlaps)
- [ ] Run dry-run import to verify processing
- [ ] Execute actual import
- [ ] Verify imported data in MAAGI UI
- [ ] Verify rental history shows correctly for units
- [ ] Archive import file and mapping report

---

## Related Documentation

- [Property Status Model](../../property/PROPERTY_STATUS_MODEL.md)
- [Bulk Import API](../../../../api/import/README.md)
- [Owner Import Processor](../../../../internal/modules/import/infrastructure/processors/owner_import_processor.go)
- [Lease Import Processor](../../../../internal/modules/import/infrastructure/processors/lease_import_processor.go)
