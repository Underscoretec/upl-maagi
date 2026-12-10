# Bulk Import Field Reference

**Version**: 1.0
**Last Updated**: December 23, 2025
**Related**: [Multi-Unit Property Data Model](./MULTI_UNIT_PROPERTY_DATA_MODEL.md)

---

## Table of Contents

1. [Overview](#overview)
2. [Field Requirement Legend](#field-requirement-legend)
3. [Owner Import Template](#owner-import-template)
4. [Properties with Units Import Template](#properties-with-units-import-template)
5. [Leases with Renters Import Template](#leases-with-renters-import-template)
6. [Standalone Templates](#standalone-templates)
   - [Renters Only Template](#renters-only-template)
   - [Leases Only Template](#leases-only-template)
   - [Properties Only Template](#properties-only-template)
   - [Units Only Template](#units-only-template)
7. [Validation Rules](#validation-rules)
8. [Lookup Logic](#lookup-logic)
9. [Data Type Reference](#data-type-reference)

---

## Overview

This document provides comprehensive field references for all bulk import templates in MAAGI. It serves as the authoritative reference for:

- Field names and data types
- Mandatory, conditional, and optional field requirements
- Validation rules
- Example values

### Import Order

```
Step 1: Import Owners
   └─ Creates owner records (individuals and companies)

Step 2: Import Properties with Units (Combined)
   └─ Creates properties with their units in a single pass

Step 3: Import Leases with Renters (Combined)
   └─ Creates renters (if new) and leases in a single pass
```

---

## Field Requirement Legend

| Symbol | Meaning | Description |
|--------|---------|-------------|
| **M** | Mandatory | Field is always required |
| **C** | Conditional | Required based on other field values |
| **O** | Optional | Not required, but recommended when available |
| **D** | Derived | Automatically populated if not provided |

---

## Owner Import Template

### Overview

Imports property owner profiles. Owners can be individuals or legal entities (companies, trusts, partnerships, joint tenancies).

### Owner Types

| Type | Description | Required Fields |
|------|-------------|-----------------|
| `individual` (default) | Natural person | `first_name`, `last_name`, (`email` OR `phone`) |
| `company` | Registered company | `company_name`, (`email` OR `phone`) |
| `trust` | Trust entity | `company_name`, (`email` OR `phone`) |
| `partnership` | Business partnership | `company_name`, (`email` OR `phone`) |
| `joint_tenancy` | Joint tenancy / Succession (French: "Indivision") | `company_name`, (`email` OR `phone`), `manager_name` (recommended) |

### Owner Identification Rules

The system handles two common data quality scenarios:

#### Scenario 1: Missing Email (Phone Only)

When `email` is empty but `phone` is provided, the system generates a synthetic email:

| Input | Generated Email | Notes |
|-------|-----------------|-------|
| Phone only (individual) | `kouadio.konan.a1b2c3@import.maagi.local` | Based on name + phone hash |
| Phone only (no name) | `phone.2250700000005@import.maagi.local` | Based on normalized phone |

**Import behavior**: Record is accepted. A synthetic email is generated for internal use. The `phone` field is preserved and can be used for lookups.

#### Scenario 2: Multiple Companies with Same Contact Email

When multiple company-type owners share the same contact email (e.g., managed by the same property manager):

| Company | Input Email | Stored Email | Original Email |
|---------|-------------|--------------|----------------|
| First import | `contact@gestionnaire.ci` | `contact@gestionnaire.ci` | NULL |
| Second import | `contact@gestionnaire.ci` | `alpha-sarl@owners.maagi.local` | `contact@gestionnaire.ci` |
| Third import | `contact@gestionnaire.ci` | `beta-trust@owners.maagi.local` | `contact@gestionnaire.ci` |

**Import behavior**: First use of an email is stored as-is. Subsequent uses for non-individual owners generate a unique synthetic email based on `company_name`. The original shared email is preserved in `original_email` for reference.

> **Note**: For `individual` owners, duplicate emails are rejected (each person must have a unique email).

### Field Reference

#### Core Identification Fields

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `owner_type` | Owner Type | O | string | Type: individual, company, trust, partnership, joint_tenancy (default: individual) | `individual` |
| `first_name` | First Name | C | string | Owner's first name (required for individual) | `Kouadio` |
| `last_name` | Last Name | C | string | Owner's last name (required for individual) | `Konan` |
| `company_name` | Company Name | C | string | Legal/entity name (required for non-individual types) | `Immobilière du Sud SARL` |
| `manager_name` | Manager Name | C | string | Manager/representative name (recommended for joint_tenancy) | `Amadou Diallo` |
| `owner_salutation` | Owner Title | O | string | Title of the owner when a person: M., Mme, Mlle, Dr, Me, Pr (Mr, Mrs, Miss accepted). Ignored with a warning for a represented owner. | `M.` |
| `owner_manager_salutation` | Manager Title | O | string | Title of the manager (`manager_name`). Ignored with a warning when there is no manager name. | `Mme` |
| `email` | Email | C | email | Email address - **at least one of `email` or `phone` required** | `kouadio@example.com` |
| `phone` | Phone | C | string | Primary phone number - **at least one of `email` or `phone` required** | `+225 07 00 00 01` |
| `secondary_phone` | Secondary Phone | O | string | Alternative phone number | `+225 27 00 00 01` |

#### System-Generated Fields (Output Only)

These fields are set by the system during import and returned in API responses:

| Field Name | Type | Description |
|------------|------|-------------|
| `original_email` | string | Original email before deduplication (if email was modified) |
| `email_is_synthetic` | boolean | `true` if email was auto-generated (missing or deduplicated) |

#### Identity Documents (encrypted at rest)

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `passport_number` | Passport Number | O | string | Passport number (encrypted) | `AB1234567` |
| `national_id` | National ID | O | string | National ID number (encrypted) | `CI123456789` |
| `tax_id` | Tax ID | O | string | Tax identification number (encrypted) | `TAX-123456789` |

#### Address Information

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `address_street` | Street Address | O | string | Street address | `123 Boulevard de la République` |
| `address_city` | City | O | string | City | `Abidjan` |
| `address_country` | Country | O | string | Country | `Côte d'Ivoire` |
| `address_postal_code` | Postal Code | O | string | Postal/ZIP code | `01 BP 1234` |

### Conditional Requirements

#### Contact Information (At Least One Required)
- `email` OR `phone` - **At least one must be provided**
- If both are missing, the import will fail

#### For Individual Owners (`owner_type = individual` or empty)
- `first_name` - **Required**
- `last_name` - **Required**
- Duplicate `email` values are **rejected** (each individual must have unique email)

#### For Non-Individual Owners (`owner_type` = `company`, `trust`, `partnership`, or `joint_tenancy`)
- `company_name` - **Required**
- `manager_name` - **Recommended** for `joint_tenancy` (primary contact/representative)
- Duplicate `email` values are **allowed** (system auto-generates unique internal email)

### Sample CSV

```csv
owner_type,first_name,last_name,company_name,manager_name,email,phone,secondary_phone,address_street,address_city,address_country,passport_number,national_id,tax_id
individual,Kouadio,Konan,,,kouadio@example.com,+225 07 00 00 01,,123 Rue des Jardins,Abidjan,Côte d'Ivoire,,CI123456789,
company,,,Immobilière du Sud SARL,Aya Touré,contact@immosud.ci,+225 27 00 00 01,+225 27 00 00 02,456 Boulevard Latrille,Abidjan,Côte d'Ivoire,,,EIN-12-3456789
individual,Aminata,Coulibaly,,,aminata@gmail.com,+225 07 00 00 03,,,,Côte d'Ivoire,P12345678,,
trust,,,Trust Familial Koné,Jean Koné,trust@kone-family.ci,+225 05 00 00 01,,15 Avenue de la Paix,Abidjan,Côte d'Ivoire,,,
partnership,,,Diallo & Associés,Moussa Diallo,contact@diallo-assoc.ci,+225 27 00 00 05,,100 Rue du Commerce,Abidjan,Côte d'Ivoire,,,NINEA-987654321
joint_tenancy,,,Indivision Succession Bamba,Sophie Bamba (Représentante),indivision@example.ci,+225 07 00 00 06,+225 33 00 00 06,25 Rue de la République,Bouaké,Côte d'Ivoire,,SN-1234567890,
individual,Mamadou,Traoré,,,,+225 07 00 00 07,,50 Rue du Port,Abidjan,Côte d'Ivoire,,,
company,,,Alpha Investments SARL,Fatou Diop,contact@immosud.ci,+225 27 00 00 08,,,Abidjan,Côte d'Ivoire,,,NINEA-111222333
company,,,Beta Holdings SA,Ibrahima Sow,contact@immosud.ci,+225 27 00 00 09,,,Abidjan,Côte d'Ivoire,,,NINEA-444555666
```

#### Sample CSV Scenarios Explained

| Row | Scenario | Result |
|-----|----------|--------|
| 1 | Individual with email + phone | Normal import |
| 2 | Company with unique email | Normal import |
| 3 | Individual with email only | Normal import |
| 4-6 | Various entity types | Normal import |
| 7 | **Individual with phone only (no email)** | Email generated: `mamadou.traore.xxxxxx@import.maagi.local` |
| 8 | **Company reusing email from row 2** | Email generated: `alpha-investments-sarl@owners.maagi.local`, `original_email` = `contact@immosud.ci` |
| 9 | **Another company reusing same email** | Email generated: `beta-holdings-sa@owners.maagi.local`, `original_email` = `contact@immosud.ci` |

---

## Properties with Units Import Template

### Overview

The **primary import format** for properties. Creates properties and their units in a single pass. Supports the **flexible address model** for West African markets.

### Multi-Unit vs Single-Unit

| Scenario | `is_multi_unit` | Units | `unit_number` Column |
|----------|-----------------|-------|---------------------|
| Apartment building | `true` | Multiple rows per property | Required for each unit |
| Condo | `true` | Multiple rows per property | Required for each unit |
| Villa (standalone) | `false` | N/A | Leave empty |
| House with basement apt | `true` | 2 rows (MAIN + BASEMENT) | Required |
| Commercial building | `true` | Multiple rows | Required for each unit |

### Field Reference

#### Property Identification (Header Row)

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `property_title` | Property Title | **M** | string | Name/title of the property | `Résidence Les Palmiers` |
| `property_code` | Property Code | O | string | Unique code (auto-generated if empty) | `PROP-001` |
| `property_type` | Property Type | **M** | string | See property types below | `building` |
| `is_multi_unit` | Multi-Unit | **M** | boolean | true/false | `true` |
| `ownership_model` | Ownership Model | O | string | single_owner, co_ownership, unit_ownership | `single_owner` |
| `total_area` | Total Area | O | number | Total property area in m² | `2000` |
| `year_built` | Year Built | O | integer | Construction year | `2015` |
| `description` | Description | O | text | Property description | `Modern apartment building` |

**Property Types**: `building`, `house`, `villa`, `commercial`, `office`, `warehouse`, `retail`, `land`, `concession`, `venue`

#### Property Location - Core (At Least One Group Required)

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `country` | Country | **M** | string | Country name | `Côte d'Ivoire` |

##### Option 1: Street Address

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `address_street` | Street Address | C | string | Street name and number | `123 Rue de la République` |
| `city` | City | C | string | City name | `Abidjan` |

##### Option 2: Administrative Location

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `region` | Region | O | string | Region/state | `Lagunes` |
| `department` | Department | O | string | Department (sub-region) | `Abidjan` |
| `municipality` | Municipality | C | string | Commune | `Cocody` |
| `district` | District | O | string | Arrondissement | `Plateau` |
| `neighborhood` | Neighborhood | O | string | Quartier | `Riviera 3` |
| `estate` | Estate | O | string | Lotissement/Cité | `Cité des Arts` |

##### Option 3: Cadastral Reference

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `lot_number` | Lot Number | C | string | Cadastral lot | `123` |
| `section` | Section | O | string | Cadastral section | `A` |
| `parcel` | Parcel | O | string | Parcel number | `456` |
| `block` | Block | O | string | Block/Ilot | `B12` |
| `cadastral_reference` | Cadastral Ref | C | string | Full cadastral reference | `TF 1234/AB` |
| `land_registry_ref` | Land Registry | O | string | Land registry reference | `NICAD-2024-001234` |

##### Option 4: GPS Coordinates

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `latitude` | Latitude | C | decimal | GPS latitude | `5.3600` |
| `longitude` | Longitude | C | decimal | GPS longitude | `-4.0083` |
| `plus_code` | Plus Code | O | string | Google Plus Code | `9F6H+8R Abidjan` |

##### Option 5: Description

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `address_description` | Location Description | C | text | Free-form description | `Face à l'hôtel Ivoire` |

#### Property Ownership

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `property_owner_email` | Owner Email | C | email | Property owner lookup (required unless `unit_ownership`) | `owner@example.com` |
| `property_owner_percentage` | Ownership % | O | decimal | Ownership percentage (for co-ownership) | `60.00` |

#### Unit Fields (for multi-unit properties)

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `unit_number` | Unit Number | C | string | Unique within property | `A1`, `101`, `G-A` |
| `unit_type` | Unit Type | C | string | See unit types below | `apartment` |
| `floor` | Floor | O | integer | Floor level (0=ground, -1=basement) | `1` |
| `unit_bedrooms` | Bedrooms | O | integer | Number of bedrooms | `2` |
| `unit_bathrooms` | Bathrooms | O | integer | Number of bathrooms | `1` |
| `unit_area` | Unit Area | O | number | Unit area in m² | `85` |
| `unit_status` | Status | O | string | See unit status below | `available` |
| `unit_owner_email` | Unit Owner | C | email | For condos (unit_ownership model) | `unit.owner@example.com` |
| `unit_furnishing` | Furnishing | O | string | unfurnished, semi_furnished, furnished | `unfurnished` |

**Unit Types**: `apartment`, `studio`, `penthouse`, `loft`, `duplex`, `retail`, `office`, `warehouse`, `parking`, `storage`, `commercial`

**Unit Status**: `available`, `rented`, `owner_occupied`, `maintenance`, `renovation`, `reserved`, `inactive`

### Address Validation Rules

A property location is **valid** if ANY of the following conditions are met:

1. `address_street` is provided
2. `cadastral_reference` is provided
3. (`lot_number` OR `parcel`) AND `municipality` are provided
4. `latitude` AND `longitude` are provided
5. `address_description` AND (`city` OR `municipality`) are provided

### Sample CSVs

#### Example 1: Building with Street Address

```csv
property_title,property_type,country,city,address_street,is_multi_unit,ownership_model,property_owner_email,unit_number,unit_type,floor,unit_bedrooms,unit_bathrooms,unit_area,unit_status
Résidence Les Palmiers,building,Côte d'Ivoire,Abidjan,123 Rue de la République,true,single_owner,landlord@example.com,A1,apartment,1,2,1,85,available
Résidence Les Palmiers,building,Côte d'Ivoire,Abidjan,123 Rue de la République,true,single_owner,landlord@example.com,A2,apartment,1,2,1,85,rented
Résidence Les Palmiers,building,Côte d'Ivoire,Abidjan,123 Rue de la République,true,single_owner,landlord@example.com,B1,apartment,2,3,2,110,available
```

#### Example 2: Condo with Cadastral Reference

```csv
property_title,property_type,country,municipality,neighborhood,lot_number,section,cadastral_reference,is_multi_unit,ownership_model,unit_number,unit_type,floor,unit_bedrooms,unit_area,unit_status,unit_owner_email
Résidence Ocean View,building,Côte d'Ivoire,Cocody,Riviera 3,45,B,TF 1234/AB,true,unit_ownership,101,apartment,1,3,100,owner_occupied,owner1@example.com
Résidence Ocean View,building,Côte d'Ivoire,Cocody,Riviera 3,45,B,TF 1234/AB,true,unit_ownership,102,apartment,1,3,100,rented,owner2@example.com
Résidence Ocean View,building,Côte d'Ivoire,Cocody,Riviera 3,45,B,TF 1234/AB,true,unit_ownership,201,penthouse,2,4,200,available,owner3@example.com
```

#### Example 3: Single-Unit Villa with GPS

```csv
property_title,property_type,country,city,address_description,latitude,longitude,is_multi_unit,ownership_model,property_owner_email,total_area
Villa Bord de Mer,villa,Côte d'Ivoire,Assinie,Face à l'hôtel Afrikland,5.1234,-3.4567,false,single_owner,owner@example.com,350
```

---

## Leases with Renters Import Template

### Overview

The **primary import format** for active rentals. Creates renters (if not existing) and their leases in a single pass. Links to existing properties and units.

### Renter Types

| Type | Description | Required Renter Fields |
|------|-------------|----------------------|
| `individual` (default) | Natural person | `renter_first_name`, `renter_last_name`, `renter_phone` |
| `company` | Registered company | `renter_company_name`, `renter_phone` |
| `association` | Non-profit organization | `renter_company_name`, `renter_phone` |
| `government` | Government entity | `renter_company_name`, `renter_phone` |

### Field Reference

#### Property/Unit Reference

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `property_code` | Property Code | **M** | string | Property identifier | `PROP-001` |
| `unit_number` | Unit Number | C | string | Required for multi-unit properties | `A1` |

#### Renter Identification

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `renter_type` | Renter Type | O | string | individual, company, association, government | `individual` |
| `renter_email` | Email | O | email | For lookup or creation | `tenant@example.com` |
| `renter_phone` | Phone | **M** | string | Primary identifier (always required) | `+225 07 00 00 01` |

#### Renter - Individual Fields

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `renter_first_name` | First Name | C | string | Required for individuals | `Amadou` |
| `renter_last_name` | Last Name | C | string | Required for individuals | `Diallo` |
| `renter_date_of_birth` | Date of Birth | O | date | YYYY-MM-DD | `1985-03-15` |

#### Renter - Company Fields

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `renter_company_name` | Company Name | C | string | Required for company types | `Tech Solutions SARL` |
| `renter_registration_number` | Registration Number | O | string | RCCM/company registration | `CI-ABJ-2020-B-12345` |
| `renter_contact_person` | Contact Person | O | string | Who to ask for | `Fatou Sow` |
| `renter_salutation` | Renter Title | O | string | Title of the renter when a person, or of the contact person when a company: M., Mme, Mlle, Dr, Me, Pr (Mr, Mrs, Miss accepted) | `Mme` |

#### Renter - Identity Documents

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `renter_id_type` | ID Type | O | string | passport, national_id, driver_license, voter_card | `national_id` |
| `renter_id_number` | ID Number | O | string | Document number (encrypted) | `CI123456789` |

#### Renter - Contact Information

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `renter_secondary_phone` | Secondary Phone | O | string | Alternative phone | `+225 27 00 00 01` |

#### Renter - Employment Information (individuals)

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `renter_employer_name` | Employer | O | string | Employer name | `Orange Côte d'Ivoire` |
| `renter_job_title` | Job Title | O | string | Current position | `Software Engineer` |
| `renter_monthly_income` | Monthly Income | O | integer | Income in minor units | `500000` |
| `renter_income_currency` | Income Currency | O | string | Default: XOF | `XOF` |

#### Renter - Emergency Contact

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `renter_emergency_contact_name` | Emergency Contact | O | string | Contact person name | `Marie Diallo` |
| `renter_emergency_contact_phone` | Emergency Phone | O | string | Contact phone | `+225 07 00 00 02` |
| `renter_emergency_contact_relationship` | Relationship | O | string | spouse, parent, sibling, child, friend, colleague, other | `spouse` |

#### Lease Financial Terms

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `monthly_rent` | Monthly Rent | **M** | number | Rent amount in minor units | `350000` |
| `security_deposit` | Security Deposit | **M** | number | Deposit amount | `700000` |
| `currency` | Currency | O | string | Default: XOF | `XOF` |

#### Lease Dates

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `start_date` | Start Date | **M** | date | YYYY-MM-DD | `2025-01-01` |
| `end_date` | End Date | **M** | date | YYYY-MM-DD | `2025-12-31` |
| `payment_day` | Payment Day | O | integer | Day of month (1-28), default: 1 | `5` |

#### Lease Fees

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `one_time_fees` | One-Time Fees | O | string | Format: `name:amount:refundable` | `Key Deposit:20000:true` |
| `recurring_fees` | Recurring Fees | O | string | Format: `name:amount:frequency` | `Maintenance:10000:monthly` |

**Fee Formats**:
- One-time: `Name:Amount:Refundable;Name2:Amount2:Refundable2`
  - Example: `Application Fee:50000:false;Key Deposit:20000:true`
- Recurring: `Name:Amount:Frequency;Name2:Amount2:Frequency2`
  - Frequencies: `monthly`, `quarterly`, `annually`
  - Example: `Maintenance:25000:monthly;Garbage:10000:monthly`

#### Lease Terms

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `utilities_included` | Utilities Included | O | string | Comma-separated list | `water,electricity` |
| `pets_allowed` | Pets Allowed | O | boolean | true/false | `false` |

### Conditional Requirements

#### For Individual Renters (`renter_type = individual` or empty)
- `renter_first_name` - **Required**
- `renter_last_name` - **Required**
- `renter_phone` - **Required**

#### For Company Renters (`renter_type` = `company`, `association`, or `government`)
- `renter_company_name` - **Required**
- `renter_phone` - **Required**

#### For Multi-Unit Properties
- `unit_number` - **Required** (references existing unit)

### Renter Lookup Logic

When processing a lease import row:

1. **Lookup existing renter** using:
   - First: `renter_phone` (primary identifier)
   - Then: `renter_email` (if provided)
2. **If found**: Use existing renter, update non-empty fields
3. **If not found**: Create new renter with provided fields

### Sample CSV

```csv
property_code,unit_number,renter_type,renter_first_name,renter_last_name,renter_company_name,renter_phone,renter_email,renter_id_type,renter_id_number,monthly_rent,security_deposit,currency,start_date,end_date,payment_day,one_time_fees,recurring_fees
PROP-001,A1,individual,Amadou,Diallo,,+225 07 00 00 01,amadou@example.com,national_id,CI123456789,350000,700000,XOF,2025-01-01,2025-12-31,1,Key Deposit:20000:true,Maintenance:10000:monthly
PROP-001,A2,individual,Marie,Kouassi,,+225 07 00 00 02,marie@example.com,,,380000,760000,XOF,2025-02-01,2026-01-31,5,,
PROP-001,B1,company,,,Tech Solutions SARL,+225 27 00 00 03,contact@techsol.ci,,,550000,1100000,XOF,2025-01-01,2026-12-31,1,,
CONDO-001,102,individual,Jean,Aka,,+225 07 00 00 04,jean@example.com,passport,P12345678,500000,1000000,XOF,2025-01-01,2025-12-31,1,,
VILLA-001,,individual,Sophie,Bamba,,+225 07 00 00 05,sophie@example.com,,,800000,1600000,XOF,2025-03-01,2026-02-28,1,,
```

---

## Standalone Templates

These templates are alternatives to the combined formats, useful for specific scenarios.

### Renters Only Template

Use when you need to pre-import renters before creating leases.

#### Field Reference

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `renter_type` | Renter Type | O | string | individual, company, association, government | `individual` |
| `first_name` | First Name | C | string | Required for individuals | `Amadou` |
| `last_name` | Last Name | C | string | Required for individuals | `Diallo` |
| `company_name` | Company Name | C | string | Required for company types | `Tech SARL` |
| `registration_number` | Registration No. | O | string | Company registration | `CI-ABJ-2020-B-12345` |
| `contact_person_name` | Contact Person | O | string | For companies | `Fatou Sow` |
| `phone` | Phone | **M** | string | Primary identifier | `+225 07 00 00 01` |
| `email` | Email | O | email | Email address | `amadou@example.com` |
| `secondary_phone` | Secondary Phone | O | string | Alternative phone | `+225 27 00 00 01` |
| `date_of_birth` | Date of Birth | O | date | YYYY-MM-DD | `1985-03-15` |
| `id_type` | ID Type | O | string | passport, national_id, driver_license, voter_card | `national_id` |
| `id_number` | ID Number | O | string | Document number (encrypted) | `CI123456789` |
| `employer_name` | Employer | O | string | Current employer | `Sonatel` |
| `job_title` | Job Title | O | string | Current position | `Engineer` |
| `monthly_income` | Monthly Income | O | integer | In minor units | `500000` |
| `income_currency` | Currency | O | string | Default: XOF | `XOF` |
| `emergency_contact_name` | Emergency Contact | O | string | Contact name | `Marie Diallo` |
| `emergency_contact_phone` | Emergency Phone | O | string | Contact phone | `+225 07 00 00 02` |
| `emergency_contact_relationship` | Relationship | O | string | spouse, parent, sibling, etc. | `spouse` |

### Leases Only Template

Use when renters already exist in the system.

#### Field Reference

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `property_id` | Property ID | C | uuid | Property UUID (OR property_code) | `550e8400-...` |
| `property_code` | Property Code | C | string | Property code (OR property_id) | `PROP-001` |
| `unit_id` | Unit ID | C | uuid | Unit UUID | `550e8400-...` |
| `unit_number` | Unit Number | C | string | Unit number (for multi-unit) | `A1` |
| `renter_id` | Renter ID | C | uuid | Renter UUID | `550e8400-...` |
| `renter_email` | Renter Email | C | email | Renter lookup | `tenant@example.com` |
| `renter_phone` | Renter Phone | C | string | Renter lookup | `+225 07 00 00 01` |
| `owner_id` | Owner ID | D | uuid | Derived from property if empty | `550e8400-...` |
| `monthly_rent` | Monthly Rent | **M** | number | Rent amount | `350000` |
| `security_deposit` | Security Deposit | **M** | number | Deposit amount | `700000` |
| `currency` | Currency | O | string | Default: XOF | `XOF` |
| `start_date` | Start Date | **M** | date | YYYY-MM-DD | `2025-01-01` |
| `end_date` | End Date | **M** | date | YYYY-MM-DD | `2025-12-31` |
| `payment_day` | Payment Day | O | integer | Day of month (1-28) | `1` |
| `one_time_fees` | One-Time Fees | O | string | Format: name:amount:refundable | `Key Deposit:20000:true` |
| `recurring_fees` | Recurring Fees | O | string | Format: name:amount:frequency | `Maintenance:10000:monthly` |
| `utilities_included` | Utilities | O | string | Comma-separated | `water,electricity` |
| `pets_allowed` | Pets Allowed | O | boolean | true/false | `false` |

### Properties Only Template

Use for simple single-unit properties without the combined format.

#### Field Reference

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `title` | Title | **M** | string | Property name | `Villa Bord de Mer` |
| `property_type` | Property Type | **M** | string | See property types | `villa` |
| `owner_email` | Owner Email | **M** | email | Owner lookup | `owner@example.com` |
| `is_multi_unit` | Multi-Unit | O | boolean | Default: false | `false` |
| `ownership_model` | Ownership | O | string | Default: single_owner | `single_owner` |
| `country` | Country | **M** | string | Country | `Côte d'Ivoire` |
| `city` | City | C | string | City | `Abidjan` |
| `address_street` | Street | C | string | Street address | `123 Rue X` |
| *(All other location fields from Properties with Units template)* |
| `bedrooms` | Bedrooms | O | integer | Number of bedrooms | `4` |
| `bathrooms` | Bathrooms | O | integer | Number of bathrooms | `3` |
| `total_area` | Total Area | O | number | Area in m² | `350` |
| `year_built` | Year Built | O | integer | Construction year | `2015` |
| `description` | Description | O | text | Property description | `Beautiful villa` |

### Units Only Template

Use to add units to existing properties.

#### Field Reference

| Field Name | Display Name | Req | Type | Description | Example |
|------------|--------------|-----|------|-------------|---------|
| `property_code` | Property Code | **M** | string | Existing property | `PROP-001` |
| `unit_number` | Unit Number | **M** | string | Unique within property | `C1` |
| `unit_type` | Unit Type | **M** | string | See unit types | `apartment` |
| `floor_number` | Floor | O | integer | Floor level | `3` |
| `bedrooms` | Bedrooms | O | integer | Number of bedrooms | `2` |
| `bathrooms` | Bathrooms | O | integer | Number of bathrooms | `1` |
| `total_area` | Area | O | number | Unit area in m² | `85` |
| `status` | Status | O | string | See unit status | `available` |
| `owner_email` | Owner Email | O | email | For condo units | `owner@example.com` |
| `furnishing` | Furnishing | O | string | unfurnished, semi_furnished, furnished | `unfurnished` |
| `has_balcony` | Has Balcony | O | boolean | true/false | `true` |
| `has_parking` | Has Parking | O | boolean | true/false | `false` |
| `parking_spaces` | Parking Spaces | O | integer | Number of spots | `1` |
| `market_rent` | Market Rent | O | number | Expected rent | `350000` |

---

## Validation Rules

### Phone Number Formats

Supported Côte d'Ivoire phone formats:

| Format | Pattern | Example |
|--------|---------|---------|
| International | `+225 XX XX XX XX` | `+225 07 00 00 01` |
| International (no spaces) | `+225XXXXXXXXXX` | `+2250700000001` |
| Local mobile | `0X XX XX XX XX` | `07 00 00 01` |

Mobile prefixes: `01`, `05`, `07`, `25`, `27`, `57`, `77`
Landline prefixes: `20`, `21`, `22`, `23`, `24`, `30`, `31`, `32`, `33`, `34`

### Email Validation

- Standard RFC 5322 format
- **Owners**:
  - For `individual` owners: Must be unique within tenant (duplicates rejected)
  - For non-individual owners (`company`, `trust`, `partnership`, `joint_tenancy`): Duplicates allowed (system auto-generates unique email)
  - If email is missing but phone is provided: Synthetic email is generated
- **Renters**: Email is optional; `phone` is the primary identifier

### Date Formats

| Format | Example | Description |
|--------|---------|-------------|
| ISO 8601 | `2025-01-15` | Preferred format |
| European | `15/01/2025` | Accepted |
| Slash (US) | `01/15/2025` | Accepted |

### Currency

Default currency: `XOF` (West African CFA Franc)

Supported: `XOF`, `EUR`, `USD`, `GBP`, `NGN`, `GHS`

### Amounts

All monetary amounts are in **minor units** (no decimals):
- `350000` = 350,000 XOF
- `50000` = 50,000 XOF

---

## Lookup Logic

### Property Lookup Priority

1. `property_id` - Direct UUID (highest priority)
2. `property_code` - Human-readable code

### Renter Lookup Priority

1. `renter_id` - Direct UUID
2. `renter_phone` - Phone-based lookup (primary identifier)
3. `renter_email` - Email-based lookup

### Owner Lookup

1. `owner_id` - Direct UUID (highest priority)
2. `owner_email` - Email-based lookup (checks both `email` and `original_email` fields)
3. `owner_phone` - Phone-based lookup (fallback for owners without email)

### Unit Lookup

1. `unit_id` - Direct UUID
2. `property_code` + `unit_number` - Combined lookup

---

## Data Type Reference

| Type | Description | Example |
|------|-------------|---------|
| `string` | Text value | `Amadou` |
| `email` | Valid email address | `user@example.com` |
| `uuid` | UUID v4 format | `550e8400-e29b-41d4-a716-446655440000` |
| `integer` | Whole number | `350000` |
| `number` | Decimal allowed | `85.5` |
| `decimal` | High precision decimal | `60.00` |
| `date` | Date in YYYY-MM-DD | `2025-01-15` |
| `boolean` | true or false | `true` |
| `text` | Long text field | `Description text...` |

---

## Change History

| Date | Version | Changes |
|------|---------|---------|
| 2025-12-23 | 1.0 | Initial comprehensive field reference document |
| 2025-12-23 | 1.1 | Updated owner types to match implementation (individual, company, trust, partnership, joint_tenancy). Added owner identification rules for handling missing emails and duplicate company emails. Added `original_email` and `email_is_synthetic` system fields. |

---

**See Also**:
- [Multi-Unit Property Data Model](./MULTI_UNIT_PROPERTY_DATA_MODEL.md) - Architecture proposal
- [Property Import Flexible Address](./PROPERTY_IMPORT_FLEXIBLE_ADDRESS.md) - Address model details
- [Renter Template Fields Reference](../../implementation/refactoring/bulk-import/renters/TEMPLATE_FIELDS_REFERENCE.md) - Original renter reference
