# Property Bulk Import - Flexible Address Model Proposal

## Overview

This document outlines the current property bulk import format and proposes enhancements to support flexible address formats, particularly cadastral data commonly used in West Africa and other regions where traditional street addresses may not exist.

## Current Property Import Format

### Mandatory Fields (6 required)

| Column | Type | Description | Example |
|--------|------|-------------|---------|
| `title` | string | Property title/name | `Modern 3BR Apartment in Downtown` |
| `property_type` | string | Type of property | `apartment` |
| `owner_id` | UUID | Owner's UUID | `550e8400-e29b-41d4-a716-446655440000` |
| `city` | string | City location | `Dakar` |
| `address_street` | string | Street address | `123 Avenue Bourguiba` |
| `total_area` | number | Area in m² (must be > 0) | `120.5` |

### Optional Fields

| Column | Type | Description | Example |
|--------|------|-------------|---------|
| `description` | string | Property description | `Beautiful modern apartment` |
| `address_district` | string | District/neighborhood area | `Plateau` |
| `address_postal_code` | string | Postal/ZIP code | `10200` |
| `address_country` | string | Country | `Senegal` |
| `region` | string | Region/state | `Dakar Region` |
| `neighborhood` | string | Neighborhood name | `Point E` |
| `bedrooms` | integer | Number of bedrooms | `3` |
| `bathrooms` | integer | Number of bathrooms | `2` |
| `floors` | integer | Number of floors | `1` |
| `parking_spaces` | integer | Parking spaces | `2` |
| `year_built` | integer | Year built (1800-2100) | `2020` |
| `condition` | string | Property condition | `good` |
| `furnishing` | string | Furnishing status | `unfurnished` |

### Allowed Values

- **property_type**: `residential`, `apartment`, `house`, `commercial`, `land`, `office`, `warehouse`, `retail`
- **condition**: `excellent`, `good`, `fair`, `poor`, `renovation_needed`
- **furnishing**: `unfurnished`, `semi_furnished`, `fully_furnished`

### Sample CSV (Current Format)

```csv
title,property_type,owner_id,city,address_street,total_area,description,bedrooms,bathrooms,condition,furnishing
Modern 3BR Apartment,apartment,550e8400-e29b-41d4-a716-446655440000,Dakar,123 Avenue Bourguiba,120.5,Beautiful modern apartment,3,2,excellent,semi_furnished
Commercial Office Space,office,550e8400-e29b-41d4-a716-446655440001,Dakar,456 Rue de la République,250,,,good,
```

---

## Problem Statement

### West African Address Challenges

In West Africa (Senegal, Ivory Coast, Mali, etc.) and many other developing regions, properties often lack traditional street addresses. Instead, properties are identified using **cadastral references**:

1. **No Street Numbers**: Many areas don't have numbered streets
2. **Cadastral System**: Properties are identified by lot, parcel, and section numbers
3. **Administrative Hierarchy**: Different from Western models (commune, quartier, etc.)
4. **Mixed Systems**: Urban areas may have street addresses while peri-urban/rural areas use cadastral

### Current Limitations

1. `address_street` is **mandatory** but may not exist for many properties
2. No support for cadastral identifiers (lot, parcel, section)
3. Fixed address hierarchy doesn't match local administrative divisions
4. Forces users to enter placeholder data or skip valid properties

---

## Proposed Solution: Unified Flexible Address Model

### Design Principles

1. **Platform Flexibility**: Support multiple address formats without schema changes
2. **Country Agnostic**: Work across different administrative systems
3. **Backward Compatible**: Existing imports should continue to work
4. **Data Quality**: Maintain ability to validate and geocode when possible

### Proposed Address Fields

#### Core Location (At least one required)

| Field | Type | Description | Example |
|-------|------|-------------|---------|
| `address_street` | string | Street address (if available) | `123 Avenue Bourguiba` |
| `address_description` | string | Free-form location description | `Near Marché Sandaga, behind the mosque` |
| `cadastral_reference` | string | Full cadastral reference | `TF 1234/DK` |

#### Administrative Hierarchy (Flexible)

| Field | Type | Description | Example |
|-------|------|-------------|---------|
| `country` | string | Country (**mandatory**) | `Senegal` |
| `region` | string | Region/State/Province | `Dakar` |
| `department` | string | Department (sub-region) | `Dakar` |
| `municipality` | string | Municipality/Commune | `Dakar-Plateau` |
| `city` | string | City/Town | `Dakar` |
| `district` | string | District/Arrondissement | `Plateau` |
| `neighborhood` | string | Neighborhood/Quartier | `Point E` |
| `estate` | string | Estate/Lotissement/Cité | `Cité Keur Gorgui` |

#### Cadastral Data (For land registry)

| Field | Type | Description | Example |
|-------|------|-------------|---------|
| `lot_number` | string | Lot number | `123` |
| `section` | string | Section identifier | `A` |
| `parcel` | string | Parcel number | `456` |
| `block` | string | Block/Ilot | `B12` |
| `title_deed_ref` | string | Title deed reference | `TF 1234/DK` |
| `land_registry_ref` | string | Land registry reference | `NICAD-2024-001234` |

#### Geolocation (Optional but valuable)

| Field | Type | Description | Example |
|-------|------|-------------|---------|
| `latitude` | number | GPS latitude | `14.6937` |
| `longitude` | number | GPS longitude | `-17.4441` |
| `plus_code` | string | Google Plus Code | `7FXJ+8R Dakar` |
| `what3words` | string | What3Words address | `///focused.chess.palace` |

### Validation Rules (Proposed)

```
VALID if ANY of the following conditions are met:
1. address_street is provided
2. cadastral_reference is provided
3. (lot_number OR parcel) AND municipality are provided
4. latitude AND longitude are provided
5. address_description AND (city OR municipality) are provided
```

### Sample CSV (Proposed Flexible Format)

```csv
title,property_type,owner_id,total_area,city,municipality,neighborhood,lot_number,section,parcel,cadastral_reference,address_description,latitude,longitude
Villa Moderne,house,550e8400-e29b-41d4-a716-446655440000,350,Dakar,Dakar-Plateau,Almadies,123,A,456,TF 1234/DK,,14.7477,-17.5197
Terrain Constructible,land,550e8400-e29b-41d4-a716-446655440001,1000,Thiès,Thiès-Nord,Mbour2,789,C,012,,Près du nouveau marché,14.7892,-16.9262
Appartement Centre,apartment,550e8400-e29b-41d4-a716-446655440002,85,Dakar,,,,,,,15 Rue Félix Faure,14.6683,-17.4381
```

---

## Proposed CSV Field Reference (Mandatory vs Optional)

### Field Classification Table

| Field | Status | Category | Validation | Notes |
|-------|--------|----------|------------|-------|
| `title` | **Mandatory** | Core | Non-empty string | Property title/name |
| `property_type` | **Mandatory** | Core | Must be valid type | See allowed values below |
| `owner_id` | **Mandatory** | Core | Valid UUID | Must reference existing owner |
| `total_area` | **Mandatory** | Core | Number > 0 | Area in square meters |
| `city` | **Conditional** | Location | Required if no municipality | City or municipality needed |
| `municipality` | **Conditional** | Location | Required if no city | Alternative to city |
| `address_street` | **Conditional** | Location | See validation rules | One location identifier required |
| `address_description` | **Conditional** | Location | See validation rules | Free-form alternative to street |
| `cadastral_reference` | **Conditional** | Location | See validation rules | Full cadastral reference (e.g., TF 1234/DK) |
| `lot_number` | **Conditional** | Cadastral | Requires municipality | Part of cadastral identification |
| `parcel` | **Conditional** | Cadastral | Works with lot_number | Part of cadastral identification |
| `latitude` | **Conditional** | Geolocation | Requires longitude | GPS coordinates |
| `longitude` | **Conditional** | Geolocation | Requires latitude | GPS coordinates |
| `country` | **Mandatory** | Location | Non-empty string | Country name (no default) |
| `region` | Optional | Location | None | Region/State/Province |
| `department` | Optional | Location | None | Department (sub-region) |
| `district` | Optional | Location | None | District/Arrondissement |
| `neighborhood` | Optional | Location | None | Neighborhood/Quartier |
| `estate` | Optional | Location | None | Estate/Lotissement/Cité |
| `section` | Optional | Cadastral | None | Section identifier |
| `block` | Optional | Cadastral | None | Block/Ilot number |
| `title_deed_ref` | Optional | Cadastral | None | Title deed reference |
| `land_registry_ref` | Optional | Cadastral | None | Land registry reference (e.g., NICAD) |
| `plus_code` | Optional | Geolocation | None | Google Plus Code |
| `what3words` | Optional | Geolocation | None | What3Words address |
| `metadata` | Optional | Extensibility | Valid JSON | Catch-all for additional data not fitting standard fields |
| `description` | Optional | Property | None | Property description |
| `bedrooms` | Optional | Property | Integer ≥ 0 | Number of bedrooms |
| `bathrooms` | Optional | Property | Integer ≥ 0 | Number of bathrooms |
| `floors` | Optional | Property | Integer ≥ 0 | Number of floors |
| `parking_spaces` | Optional | Property | Integer ≥ 0 | Parking spaces available |
| `year_built` | Optional | Property | 1800-2100 | Year of construction |
| `condition` | Optional | Property | Must be valid value | Property condition |
| `furnishing` | Optional | Property | Must be valid value | Furnishing status |

### Conditional Field Logic

A property import row is **valid** if it has:
1. All 5 mandatory fields (`title`, `property_type`, `owner_id`, `total_area`, `country`)
2. At least one valid location identifier (see validation rules above)
3. Either `city` OR `municipality` (at minimum)

### Multiple Address Formats

Properties can include **multiple address formats simultaneously**. For example, a property can have:
- A street address (`address_street`)
- Cadastral data (`lot_number`, `section`, `parcel`)
- GPS coordinates (`latitude`, `longitude`)
- A descriptive location (`address_description`)

This provides flexibility for data entry and improves searchability. All provided address information is stored and can be used for different purposes (display, search, mapping, legal documentation).

### Metadata Field (Catch-All)

The `metadata` field accepts valid JSON and serves as a catch-all for any import data that doesn't fit the standard columns. This is useful for:
- Country-specific fields not yet standardized
- Legacy data with non-standard attributes
- Custom client fields during migration

**Example usage in CSV:**
```csv
title,property_type,owner_id,total_area,country,city,metadata
Villa Test,house,550e8400-...,200,Senegal,Dakar,"{""custom_ref"": ""ABC-123"", ""old_system_id"": ""12345""}"
```

**Note:** JSON in CSV must be properly escaped (double quotes inside become `""`).

---

## Implementation Approach

### Phase 1: Database Model Update

#### Current Schema (property.properties)

The following address-related fields already exist:

| Column | Type | Constraint | Notes |
|--------|------|------------|-------|
| `address` | JSONB | - | Stores street/district in JSON format |
| `neighborhood` | VARCHAR(255) | - | Neighborhood name |
| `city` | VARCHAR(255) | NOT NULL | City name |
| `region` | VARCHAR(255) | - | Region/state |
| `country` | VARCHAR(100) | DEFAULT 'Senegal' | **Needs update: remove default, make NOT NULL** |
| `latitude` | DECIMAL(10, 8) | - | GPS latitude |
| `longitude` | DECIMAL(11, 8) | - | GPS longitude |
| `legal_cadastral_reference` | VARCHAR(255) | - | Already exists for cadastral data |

#### Required Schema Changes

**1. Modify existing column:**
```sql
-- Step 1: Update any NULL country values to a placeholder (data cleanup required)
UPDATE property.properties
SET country = 'Unknown'
WHERE country IS NULL;

-- Step 2: Remove default and add NOT NULL constraint
ALTER TABLE property.properties
ALTER COLUMN country DROP DEFAULT,
ALTER COLUMN country SET NOT NULL;
```

**2. Add new columns for flexible address model:**
```sql
-- Administrative hierarchy
ALTER TABLE property.properties
ADD COLUMN IF NOT EXISTS municipality VARCHAR(255),
ADD COLUMN IF NOT EXISTS department VARCHAR(255),
ADD COLUMN IF NOT EXISTS district VARCHAR(255),
ADD COLUMN IF NOT EXISTS estate VARCHAR(255);

-- Cadastral data (lot/parcel/section/block)
ALTER TABLE property.properties
ADD COLUMN IF NOT EXISTS lot_number VARCHAR(50),
ADD COLUMN IF NOT EXISTS section VARCHAR(50),
ADD COLUMN IF NOT EXISTS parcel VARCHAR(50),
ADD COLUMN IF NOT EXISTS block VARCHAR(50),
ADD COLUMN IF NOT EXISTS land_registry_ref VARCHAR(255);

-- Alternative location identifiers
ALTER TABLE property.properties
ADD COLUMN IF NOT EXISTS address_description TEXT,
ADD COLUMN IF NOT EXISTS plus_code VARCHAR(50),
ADD COLUMN IF NOT EXISTS what3words VARCHAR(100);

-- Flexible location data storage (for extensibility)
ALTER TABLE property.properties
ADD COLUMN IF NOT EXISTS location_data JSONB DEFAULT '{}';

-- Catch-all metadata for import data not fitting standard fields
ALTER TABLE property.properties
ADD COLUMN IF NOT EXISTS import_metadata JSONB DEFAULT '{}';
```

**3. Add indexes for efficient queries:**
```sql
-- Index for cadastral reference lookups (already have legal_cadastral_reference)
CREATE INDEX IF NOT EXISTS idx_properties_lot_section_parcel
ON property.properties(lot_number, section, parcel)
WHERE lot_number IS NOT NULL;

-- Index for municipality lookups
CREATE INDEX IF NOT EXISTS idx_properties_municipality
ON property.properties(municipality)
WHERE municipality IS NOT NULL;

-- Index for country filtering
CREATE INDEX IF NOT EXISTS idx_properties_country
ON property.properties(country);
```

**4. Add column comments:**
```sql
COMMENT ON COLUMN property.properties.municipality IS 'Municipality/Commune - administrative division';
COMMENT ON COLUMN property.properties.department IS 'Department - sub-region administrative division';
COMMENT ON COLUMN property.properties.lot_number IS 'Cadastral lot number';
COMMENT ON COLUMN property.properties.section IS 'Cadastral section identifier';
COMMENT ON COLUMN property.properties.parcel IS 'Cadastral parcel number';
COMMENT ON COLUMN property.properties.block IS 'Cadastral block/ilot number';
COMMENT ON COLUMN property.properties.land_registry_ref IS 'Land registry reference (e.g., NICAD)';
COMMENT ON COLUMN property.properties.address_description IS 'Free-form location description';
COMMENT ON COLUMN property.properties.plus_code IS 'Google Plus Code for location';
COMMENT ON COLUMN property.properties.location_data IS 'Extensible JSON storage for additional location data';
COMMENT ON COLUMN property.properties.import_metadata IS 'Catch-all JSON field for import data not fitting standard columns';
```

#### Summary of Changes

| Change Type | Column | From | To |
|-------------|--------|------|-----|
| **Modify** | `country` | VARCHAR(100) DEFAULT 'Senegal' | VARCHAR(100) NOT NULL |
| **Add** | `municipality` | - | VARCHAR(255) |
| **Add** | `department` | - | VARCHAR(255) |
| **Add** | `district` | - | VARCHAR(255) |
| **Add** | `estate` | - | VARCHAR(255) |
| **Add** | `lot_number` | - | VARCHAR(50) |
| **Add** | `section` | - | VARCHAR(50) |
| **Add** | `parcel` | - | VARCHAR(50) |
| **Add** | `block` | - | VARCHAR(50) |
| **Add** | `land_registry_ref` | - | VARCHAR(255) |
| **Add** | `address_description` | - | TEXT |
| **Add** | `plus_code` | - | VARCHAR(50) |
| **Add** | `what3words` | - | VARCHAR(100) |
| **Add** | `location_data` | - | JSONB DEFAULT '{}' |
| **Add** | `import_metadata` | - | JSONB DEFAULT '{}' |

**Note:** The existing `legal_cadastral_reference` column can continue to be used for the full cadastral reference (e.g., "TF 1234/DK"), while the new `lot_number`, `section`, `parcel`, and `block` columns provide structured storage for individual components.

### Phase 2: Import Processor Update

1. Update `PropertyImportProcessor` to accept new fields
2. Implement flexible validation logic
3. Support both old and new CSV formats (backward compatible)

### Phase 3: Domain Model Update

```go
// FlexibleAddress represents a location that may use different systems
type FlexibleAddress struct {
    // Traditional address
    Street      string `json:"street,omitempty"`
    City        string `json:"city,omitempty"`
    Country     string `json:"country,omitempty"`
    PostalCode  string `json:"postal_code,omitempty"`

    // Administrative hierarchy
    Region       string `json:"region,omitempty"`
    Department   string `json:"department,omitempty"`
    Municipality string `json:"municipality,omitempty"`
    District     string `json:"district,omitempty"`
    Neighborhood string `json:"neighborhood,omitempty"`
    Estate       string `json:"estate,omitempty"`

    // Cadastral data
    CadastralReference string `json:"cadastral_reference,omitempty"`
    LotNumber          string `json:"lot_number,omitempty"`
    Section            string `json:"section,omitempty"`
    Parcel             string `json:"parcel,omitempty"`
    Block              string `json:"block,omitempty"`
    TitleDeedRef       string `json:"title_deed_ref,omitempty"`

    // Geolocation
    Latitude  *float64 `json:"latitude,omitempty"`
    Longitude *float64 `json:"longitude,omitempty"`
    PlusCode  string   `json:"plus_code,omitempty"`

    // Free-form description
    Description string `json:"description,omitempty"`
}

// IsValid checks if the address has sufficient location information
func (a *FlexibleAddress) IsValid() bool {
    return a.Street != "" ||
           a.CadastralReference != "" ||
           (a.LotNumber != "" && a.Municipality != "") ||
           (a.Latitude != nil && a.Longitude != nil) ||
           (a.Description != "" && (a.City != "" || a.Municipality != ""))
}
```

### Phase 4: Frontend Update

1. Update property forms to show relevant fields based on country/context
2. Add smart field suggestions (show cadastral fields for West African countries)
3. Support CSV template download with country-specific fields

---

## Country-Specific Considerations

### Senegal
- Primary: Cadastral (TF - Titre Foncier)
- NICAD (Numéro d'Identification Cadastrale)
- Communes, Quartiers

### Ivory Coast
- Cadastral: Lot, Ilot, Section
- Communes, Sous-préfectures

### Mali
- Similar cadastral system
- Communes, Quartiers

### Nigeria
- Survey numbers
- LGAs (Local Government Areas)
- Plot numbers

### Morocco
- Titre Foncier system
- Similar to Senegalese model

---

## Migration Strategy

1. **No Breaking Changes**: Existing CSV format continues to work
2. **Gradual Adoption**: New fields are optional initially
3. **Data Enrichment**: Allow updating existing properties with cadastral data
4. **Validation Relaxation**: Make `address_street` optional when alternatives exist

---

## Files to Modify

### Backend
- `internal/modules/property/domain/property.go` - Add FlexibleAddress type
- `internal/modules/import/infrastructure/processors/property_import_processor.go` - Update validation
- `internal/infrastructure/database/migrations/` - Add new columns
- `internal/shared/domain/address.go` - Extend Address type

### Frontend
- `src/features/properties/components/PropertyForm.vue` - Add cadastral fields
- `src/features/import/components/PropertyImportModal.vue` - Update template

---

## Design Decisions

### Multiple Address Formats
**Decision**: Supported. Properties can store multiple address formats simultaneously (street, cadastral, GPS, description). This is additive - providing more location data enriches the property record without conflict.

### Geocoding Strategy
**Future Consideration**: For properties with only cadastral references (no GPS coordinates), geocoding can be addressed in future phases through:
- Manual coordinate entry via property edit forms
- Batch geocoding tools for administrative staff
- Integration with mapping services when coordinates are available

No automatic geocoding is required at import time - GPS coordinates are optional and can be added later.

### External API Integration
**Decision**: Not required for initial implementation. The system will store cadastral references as data fields without external validation. Future integrations with national cadastral databases (NICAD, etc.) can be added as needed.

## Open Questions

*No open questions remaining - all design decisions have been finalized.*

### Resolved: Country-Specific Validation
**Decision**: Start with generic validation. Country-specific rules (e.g., Senegal TF format, Nigeria survey number format) will be added based on user feedback and real-world usage patterns.

---

*Document created: 2025-12-20*
*Status: Proposal - Pending Review*
