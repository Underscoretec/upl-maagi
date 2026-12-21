# Legacy Combo Import Processor - Technical Reference

**Source**: `internal/modules/import/infrastructure/processors/legacy_combo_import_processor.go`

This document describes the import logic used by the legacy combo CSV import processor, which ingests owners, properties, units, renters, and leases from a single denormalized CSV file.

---

## Table of Contents

1. [CSV Column Reference](#csv-column-reference)
2. [Row Type Detection](#row-type-detection)
3. [Validation Rules](#validation-rules)
4. [Entity Creation Flow](#entity-creation-flow)
5. [Deduplication Logic](#deduplication-logic)
6. [Synthetic Data Generation](#synthetic-data-generation)
7. [Lease Status Mapping](#lease-status-mapping)
8. [Currency & Amount Handling](#currency--amount-handling)
9. [Error Handling & Fallbacks](#error-handling--fallbacks)

---

## CSV Column Reference

### Owner Fields

| Column | Mandatory | Format | Notes |
|--------|-----------|--------|-------|
| `legacy_owner_id` | **Yes** | string, max 255 | Unique identifier from legacy system. Used as primary dedup key. |
| `owner_email` | **Conditional** | email | Required if `owner_phone` is not provided. |
| `owner_phone` | **Conditional** | phone (6+ digits) | Required if `owner_email` is not provided. |
| `owner_type` | No | string | `individual` (default), `company`, `trust`, `partnership`, `joint_tenancy`. Auto-detected from name fields if empty. |
| `owner_first_name` | **Conditional** | string | Required for `individual` owners (at least first or last name). |
| `owner_last_name` | **Conditional** | string | Required for `individual` owners (at least first or last name). |
| `owner_company_name` | **Conditional** | string | Required for `company`, `trust`, `partnership`, `joint_tenancy` owners. |
| `owner_status` | No | string | `active` (default), `inactive`. |
| `owner_manager_name` | No | string | Property manager name (for companies/trusts). |
| `owner_salutation` | No | string | Title of the owner when a person (M., Mme, Mlle, Dr, Me, Pr). Ignored, with a warning, for a company or other represented owner. |
| `owner_manager_salutation` | No | string | Title of the owner's manager (`owner_manager_name`). Ignored, with a warning, when the row has no manager name. |
| `owner_secondary_phone` | No | string | Alternative phone number. |
| `owner_address_street` | No | string | Street address. |
| `owner_address_city` | No | string | City. |
| `owner_address_postal_code` | No | string | Postal code. |
| `owner_address_country` | No | string | Country. |
| `owner_passport_number` | No | string | Encrypted at rest. |
| `owner_national_id` | No | string | Encrypted at rest. |
| `owner_tax_id` | No | string | NCC (Numero de Compte Contribuable). Creates a `PropertyTaxAccount` linked to the owner. Encrypted at rest. |

### Property Fields

| Column | Mandatory | Format | Notes |
|--------|-----------|--------|-------|
| `legacy_property_id` | **Yes** (for property rows) | string, max 255 | Unique identifier from legacy system. Used as dedup key. |
| `property_title` | No | string | Defaults to `"Property {legacy_property_id}"` if empty. |
| `property_type` | No | string | `residential` (default), `apartment`, `studio`, `house`, `villa`, `building`, `concession`, `commercial`, `land`, `office`, `warehouse`, `retail`, `venue`, `unknown`. |
| `property_city` | **Yes** | string | Required for property rows. |
| `property_country` | **Yes** | string | Required for property rows. |
| `property_status` | No | string | `available`, `partially_rented`, `fully_rented`, `sold`, `maintenance`, `inactive`. |
| `property_is_multi_unit` | No | boolean | Whether property has multiple units. |
| `property_description` | No | string | |
| `property_district` | No | string | |
| `property_postal_code` | No | string | |
| `property_total_area` | No | number | Square meters. |
| `property_bedrooms` | No | number | |
| `property_bathrooms` | No | number | |
| `property_region` | No | string | |
| `property_neighborhood` | No | string | |
| `property_municipality` | No | string | |
| `property_department` | No | string | |
| `property_lot_number` | No | string | Cadastral lot number. |
| `property_section` | No | string | Cadastral section identifier. |
| `property_parcel` | No | string | |
| `property_block` | No | string | |
| `property_cadastral_reference` | No | string | Land certificate number. |
| `property_land_registry_ref` | No | string | |
| `property_latitude` | No | number | GPS coordinate. |
| `property_longitude` | No | number | GPS coordinate. |
| `property_plus_code` | No | string | Google Plus Code. |
| `property_what3words` | No | string | |
| `property_address_description` | No | string | Descriptive location for areas without formal addresses. |

### Unit Fields

| Column | Mandatory | Format | Notes |
|--------|-----------|--------|-------|
| `unit_number` | **Conditional** | string | Required for multi-unit properties. Used as part of dedup key (`{legacy_property_id}:{unit_number}`). |
| `unit_type` | No | string | `apartment`, `studio`, `office`, `retail`, etc. |
| `unit_status` | No | string | `available`, `rented`, `maintenance`, `inactive`. |
| `unit_bedrooms` | No | number | |
| `unit_bathrooms` | No | number | |
| `unit_market_rent` | No | number | Minor units (e.g., 500000 = 500,000 XOF). |
| `unit_total_area` | No | number | Square meters. |
| `unit_description` | No | string | |
| `unit_floor_number` | No | number | 0 for ground floor. |
| `unit_legacy_owner_id` | No | string | For condo units with individual owners. References `legacy_owner_id`. |

### Renter Fields

| Column | Mandatory | Format | Notes |
|--------|-----------|--------|-------|
| `renter_phone` | **Conditional** | phone | Required for active leases. Optional for historical leases if email or name is present. |
| `renter_email` | No | email | Used for lookup if phone is absent. |
| `renter_type` | No | string | `individual` (default), `company`, `association`, `government`. |
| `renter_first_name` | **Conditional** | string | Required for `individual` renters (at least first or last name). |
| `renter_last_name` | **Conditional** | string | Required for `individual` renters (at least first or last name). |
| `renter_company_name` | **Conditional** | string | Required for `company`, `association`, `government` renters. |
| `renter_registration_number` | No | string | Company registration number. |
| `renter_contact_person` | No | string | |
| `renter_salutation` | No | string | Title of the renter when a person, or of the contact person when the renter is a company (M., Mme, Mlle, Dr, Me, Pr). |
| `renter_secondary_phone` | No | string | |
| `renter_date_of_birth` | No | date (YYYY-MM-DD) | |
| `renter_id_type` | No | string | `passport`, `national_id`, `driver_license`, `residence_permit`. |
| `renter_id_number` | No | string | |

### Lease Fields

| Column | Mandatory | Format | Notes |
|--------|-----------|--------|-------|
| `lease_start_date` | **Conditional** | date (YYYY-MM-DD) | Required for active leases. Optional for historical. |
| `lease_end_date` | **Conditional** | date (YYYY-MM-DD) | Required for active leases. Optional for historical. Must be after start date. |
| `lease_monthly_rent` | **Yes** (for lease rows) | integer | Minor units. Must be positive. |
| `lease_security_deposit` | No | integer | Minor units. Must be non-negative. |
| `lease_status` | No | string | `active` (default), `expired`, `terminated`, `cancelled`, `renewed`, `pending`, `draft`. |
| `lease_currency` | No | string | ISO 4217 code. Defaults to `XOF`. |
| `legacy_lease_id` | No | string | Reference only. |
| `lease_payment_day` | No | integer (1-31) | Day of month rent is due. Defaults to 1. |
| `lease_auto_renewal` | No | boolean | `true`/`yes`/`1` for auto-renewal. |
| `lease_utilities_included` | No | string | Comma-separated: `water`, `electricity`, `internet`, `gas`, `trash`. |
| `lease_one_time_fees` | No | string | Format: `fee_name:amount,fee_name:amount`. |
| `lease_recurring_fees` | No | string | Format: `fee_name:amount:frequency`. |

---

## Row Type Detection

Each CSV row is classified into one of these types based on which fields are populated:

```
┌─────────────────────────────────────────────────────────────────┐
│  Has lease data?  (lease_start_date OR lease_monthly_rent)      │
│  Has renter?      (renter_phone/first_name/last_name/company/email) │
│  Has property?    (legacy_property_id)                          │
│  Has owner?       (legacy_owner_id)                             │
│  Is historical?   (status in expired/terminated/cancelled/ended │
│                    /completed/past OR end_date in the past)     │
└─────────────────────────────────────────────────────────────────┘
```

| Row Type | Conditions | Processing |
|----------|-----------|------------|
| **historical** | Has renter + property + lease data, AND is historical | Creates owner, property, unit, renter, lease (with relaxed validation) |
| **full_lease** | Has `lease_start_date` + `lease_end_date` + `lease_monthly_rent`, NOT historical | Creates owner, property, unit, renter, lease |
| **property_only** | Has `legacy_property_id`, no full lease | Creates owner + property + unit (no renter/lease) |
| **owner_only** | Has `legacy_owner_id`, no property or renter | Creates owner only |
| **renter_only** | Has renter data, no property or owner | Creates renter only |
| **unknown** | No identifiable data | Skipped gracefully |

**Important**: `lease_status` alone does NOT trigger lease classification. At least `lease_start_date` or `lease_monthly_rent` must be present to classify a row as having lease data.

---

## Validation Rules

### Owner Validation

**Mandatory:**
- `legacy_owner_id` (max 255 chars)
- At least one contact method: `owner_email` OR `owner_phone`

**Format rules:**
- Email: min 3 chars, max 254, must contain `@` with chars before/after, must have `.` in domain
- Phone: at least 6 digits. If invalid but email exists, the phone is silently cleared (not a validation error)

**Auto-detection of owner_type:**
- If `owner_company_name` present but no first/last name → `company`
- If `owner_first_name` or `owner_last_name` present → `individual`
- If `owner_company_name` present → `company`
- Otherwise → `individual`

**Type-specific requirements:**
- `individual`: At least `owner_first_name` or `owner_last_name`
- `company` / `trust` / `partnership` / `joint_tenancy`: `owner_company_name`

### Property Validation

**Mandatory:**
- `legacy_property_id` (max 255 chars)
- `property_city`
- `property_country`

**Defaults:**
- `property_title` defaults to `"Property {legacy_property_id}"`
- `property_type` defaults to `residential`

### Renter Validation

**Mandatory (active leases):**
- `renter_phone` (10-15 digits international, 8-10 local)
- At least one name: `renter_first_name` or `renter_last_name` (individual), or `renter_company_name` (company)

**Historical lease relaxations:**
- `renter_phone` is optional if email or name is present
- Phone format validation only applied when phone is provided

### Lease Validation

**Mandatory (active leases):**
- `lease_start_date` (YYYY-MM-DD)
- `lease_end_date` (YYYY-MM-DD, must be after start date)
- `lease_monthly_rent` (positive integer, minor units)

**Historical lease relaxations:**
- `lease_start_date` and `lease_end_date` are both optional

**Status validation:**
- Must be one of: `draft`, `pending`, `active`, `expired`, `terminated`, `renewed`, `cancelled`

---

## Entity Creation Flow

For a full lease row, entities are created in strict order. If an entity already exists (via cache), it is reused.

```
1. ensureOwnerExists()
   ├── Check ownerCache[legacy_owner_id]
   ├── Generate synthetic email if needed
   ├── Call CreateOwner service
   ├── On duplicate error → look up by email, reuse existing
   └── Cache result: ownerCache[legacy_owner_id] = ownerID

2. ensurePropertyAndUnitExist(ownerID)
   ├── Check propertyCache[legacy_property_id]
   ├── Create property if not cached
   ├── Link property to owner (PropertyOwner relationship)
   ├── Check unitCache["{property_id}:{unit_number}"]
   ├── Create unit if not cached (auto-creates "Unit 0" for single-unit properties)
   └── Cache results

3. ensureRenterExists()
   ├── Check renterCache[phone] or renterCache["email:{email}"]
   ├── Search by phone, then by email
   ├── Create if not found
   ├── Auto-verify renter profile
   └── Cache result

4. createLease(propertyID, unitID, renterID, ownerID)
   ├── Parse dates (with fallback formats: DD/MM/YYYY, MM/DD/YYYY, YYYY/MM/DD)
   ├── Default missing dates (start → now, end → start + 1 year)
   ├── Map status string → domain status
   ├── Auto-correct: active + past end date → expired
   ├── Call CreateLease service (with SkipVerification for imports)
   └── Return lease ID
```

**Failure isolation**: Each phase is independent. If lease creation fails, the owner, property, unit, and renter remain created.

---

## Deduplication Logic

### Owner Dedup

- **Primary key**: `legacy_owner_id` (in-memory cache)
- **On creation failure** (duplicate email+name or DB unique constraint): looks up existing owner by email and reuses their ID
- **No phone-based dedup**: Different `legacy_owner_id` values are treated as distinct owners even if they share a phone number (handles family members, placeholder phones)

### Property Dedup

- **Primary key**: `legacy_property_id` (in-memory cache)

### Unit Dedup

- **Composite key**: `"{legacy_property_id}:{unit_number}"` (in-memory cache)
- Also checks via `GetUnitByPropertyAndNumber()` service call before creating

### Renter Dedup

- **Primary key**: `renter_phone` or `"email:{renter_email}"` (in-memory cache)
- **Search order**: phone first, then email
- Existing unverified renters are auto-verified on match

---

## Synthetic Data Generation

### Owner Synthetic Email

**When**: `owner_email` is empty AND `owner_phone` is provided.

**Format**: `{identifier}.{phone_digits}@noemail.maagi.io`

Where `identifier` is:
- Individual: `{first_name}.{last_name}` (lowercased)
- Company: `{company_name}` (lowercased, spaces → underscores)
- Fallback: `"owner"`

**Example**: `amadou.diallo.2250701234567@noemail.maagi.io`

### Renter Synthetic Email

**When**: No email provided.

- With phone: `{phone_digits}@imported.local`
- With company name: `{company}_{timestamp}@imported.local`
- With name: `{first}_{last}_{timestamp}@imported.local`
- Fallback: `renter_{timestamp}@imported.local`

### Renter Synthetic Phone

**When**: Historical lease with no phone provided.

**Format**: `+2250000{XXXXXX}` (timestamp-based, range 000000-999999)

---

## Lease Status Mapping

| CSV Value | Domain Status | Notes |
|-----------|--------------|-------|
| `active` | `LeaseStatusActive` | Default when empty |
| `expired` | `LeaseStatusExpired` | |
| `terminated` | `LeaseStatusTerminated` | |
| `cancelled` | `LeaseStatusCancelled` | |
| `renewed` | `LeaseStatusRenewed` | |
| `pending` | `LeaseStatusPending` | |
| `draft` | `LeaseStatusDraft` | |
| _(any other value)_ | `LeaseStatusActive` | |

**Auto-correction**: If status maps to `active` but `lease_end_date` is in the past, the status is automatically corrected to `expired`.

**Import bypass**: The import sets `SkipVerification: true` so that active leases can be created without requiring the renter profile to be verified.

---

## Currency & Amount Handling

- **Default currency**: `XOF` (West African CFA franc) when `lease_currency` is empty
- **Amount format**: Integer in minor units, parsed via `strconv.ParseInt`
  - XOF has exponent 0 (no cents): `500000` = 500,000 XOF
  - For currencies with cents (USD/EUR): `50000` = 500.00 USD
- **Both `lease_monthly_rent` and `lease_security_deposit`** use the same currency from `lease_currency`
- Stored as `domain.Money{Amount: int64, Currency: string}`

---

## Error Handling & Fallbacks

### Validation Errors

- Collected per-row as `ValidationError{Column, Value, Message}`
- If any validation errors exist, the entire row is skipped (no entities created)
- First few failures are logged for debugging

### Creation Error Fallbacks

| Entity | Error Type | Fallback |
|--------|-----------|----------|
| Owner | Duplicate email (app or DB level) | Look up existing owner by email, reuse their ID |
| Owner | Invalid phone + has email | Phone silently cleared, owner created with email only |
| Property | Creation failure | Row fails |
| Renter | Creation failure | Row fails |
| Lease | Duplicate (with `SkipDuplicates` option) | Marked as skipped, not an error |
| Tax Account | Creation failure | Warning logged, owner creation still succeeds |
| Renter verification | Auto-verify failure | Warning logged, renter still created |

### Date Parsing Fallbacks

Primary format: `YYYY-MM-DD`. If parsing fails, tries in order:
1. `DD/MM/YYYY` (European)
2. `MM/DD/YYYY` (American)
3. `YYYY/MM/DD`

If all formats fail and date is required:
- Historical start date → defaults to 1 year ago
- Active start date → defaults to today
- Historical end date → start + 1 year (capped at yesterday)
- Active end date → start + 1 year

### Lease Default Terms

When created via import, leases receive these defaults:
- Payment day: 1 (or from `lease_payment_day`)
- Grace period: 5 days
- Max occupants: 1
- Auto-renewal: false (or from `lease_auto_renewal`)
