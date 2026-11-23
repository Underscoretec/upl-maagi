# Multi-Unit Property Data Model Proposal

**Created**: December 23, 2025
**Last Updated**: December 23, 2025
**Status**: 📋 Proposal - Awaiting Review
**Priority**: High
**Related**: Bulk Import Refactoring, Property Management Module

> **📚 Field Reference**: For detailed import template field specifications (mandatory, conditional, optional fields), see the [Bulk Import Field Reference](./BULK_IMPORT_FIELD_REFERENCE.md) appendix.

---

## Version History

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2025-12-23 | Claude | Initial proposal with hierarchical property model (property roles) |
| 2.0 | 2025-12-23 | Claude | Complete rewrite: Introduced separate Unit entity instead of property roles. Cleaner separation of Property (real estate) vs Unit (rentable space) |
| 2.1 | 2025-12-23 | Claude | Revised bulk import order: Combined Properties+Units import and Leases+Renters import. Rationale: Every renter must have a lease, so importing them together is more practical |
| 2.2 | 2025-12-23 | Claude | Integrated flexible address model from PROPERTY_IMPORT_FLEXIBLE_ADDRESS.md. Supports cadastral references, administrative hierarchy, GPS coordinates, and free-form descriptions for West African markets |
| 2.3 | 2025-12-23 | Claude | Added comprehensive renter types (individual, company, association, government) with conditional field requirements. Created separate BULK_IMPORT_FIELD_REFERENCE.md appendix with detailed field tables for all import templates |

---

## Executive Summary

This proposal addresses a critical gap in MAAGI's property data model: the inability to properly represent multi-unit buildings, condominiums, and mixed-use properties. The current flat property model treats all properties identically, making it impossible to accurately model:

1. **Buildings with multiple apartments** - One owner, multiple renters, some vacant units
2. **Condominiums** - One building, multiple unit owners
3. **Mixed-use properties** - Buildings with both residential and commercial units
4. **Single-family homes** - Standalone properties (current model works fine)

This proposal introduces a **separate Unit entity** that represents rentable/ownable spaces within a property, while keeping Property as the primary real estate entity.

---

## Table of Contents

1. [Problem Statement](#problem-statement)
2. [Proposed Solution: Property + Unit Model](#proposed-solution-property--unit-model)
3. [Property Type Handling](#property-type-handling)
4. [Flexible Address Model](#flexible-address-model)
5. [Data Model Changes](#data-model-changes)
6. [Ownership Model](#ownership-model)
7. [Use Case Coverage](#use-case-coverage)
8. [Bulk Import Changes](#bulk-import-changes)
9. [Migration Strategy](#migration-strategy)
10. [API Changes](#api-changes)
11. [Implementation Plan](#implementation-plan)

---

## Problem Statement

### Current Limitations

#### 1. No Concept of Units

The current model has only `Property` - there's no way to represent subdivisions within a property:

```go
type Property struct {
    ID           domain.ID
    OwnerID      domain.ID  // Single owner
    PropertyType PropertyType
    // ... flat structure
}
```

**Cannot represent**:
- Building with 10 apartments (10 rentable spaces)
- Which specific apartment is rented to whom
- Vacant vs occupied spaces within a building

#### 2. Single Ownership Model

```go
OwnerID domain.ID  // Only ONE owner per property
```

**Cannot represent**:
- Condo where each apartment has a different owner
- Co-ownership scenarios

#### 3. Lease Ambiguity

```go
type Lease struct {
    PropertyID domain.ID  // Which unit in the building?
    RenterID   domain.ID
}
```

If a property is a 10-unit building, a lease references the whole building, not a specific unit.

---

## Proposed Solution: Property + Unit Model

### Core Concept

**Property** represents a physical piece of real estate (land, building, house).
**Unit** represents a rentable/ownable space within a multi-unit property.

```
┌─────────────────────────────────────────────────────────────────┐
│                    Property + Unit Model                         │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ PROPERTY (Real Estate Asset)                                 │ │
│  │                                                               │ │
│  │  • Has physical address                                      │ │
│  │  • Has property type (building, house, land, etc.)           │ │
│  │  • May or may not have units                                 │ │
│  │  • Has owner(s) via property_owners table                    │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                            │                                      │
│                            │ 1:N (optional)                       │
│                            ▼                                      │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ UNIT (Rentable/Ownable Space)                                │ │
│  │                                                               │ │
│  │  • Belongs to a Property                                     │ │
│  │  • Has unit number, floor, type                              │ │
│  │  • Has its own characteristics (area, bedrooms, etc.)        │ │
│  │  • Can have its own owner (condo) or inherit from property   │ │
│  │  • Is what gets leased to a renter                           │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                            │                                      │
│                            │ 1:1                                  │
│                            ▼                                      │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ LEASE (Rental Agreement)                                     │ │
│  │                                                               │ │
│  │  • References a Unit (not Property directly)                 │ │
│  │  • Has renter, terms, payments                               │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
└─────────────────────────────────────────────────────────────────┘
```

### Key Principles

1. **Property is always the real estate asset** - The physical land/building
2. **Unit is the rentable space** - What tenants actually occupy
3. **Leases reference Units, not Properties** - Clear, unambiguous
4. **Properties without units are "single-unit"** - A virtual unit is created for consistency

---

## Property Type Handling

### Property Types (Unchanged)

The existing `PropertyType` enum remains and describes the physical property:

```go
type PropertyType string

const (
    PropertyTypeResidential  PropertyType = "residential"  // Generic residential
    PropertyTypeApartment    PropertyType = "apartment"    // Single apartment (legacy)
    PropertyTypeHouse        PropertyType = "house"        // Single-family home
    PropertyTypeVilla        PropertyType = "villa"        // Standalone villa
    PropertyTypeStudio       PropertyType = "studio"       // Studio (legacy)
    PropertyTypeBuilding     PropertyType = "building"     // Multi-unit building
    PropertyTypeCommercial   PropertyType = "commercial"   // Commercial property
    PropertyTypeOffice       PropertyType = "office"       // Office building
    PropertyTypeWarehouse    PropertyType = "warehouse"    // Warehouse
    PropertyTypeRetail       PropertyType = "retail"       // Retail space
    PropertyTypeLand         PropertyType = "land"         // Vacant land
    PropertyTypeConcession   PropertyType = "concession"   // Land concession
    PropertyTypeVenue        PropertyType = "venue"        // Event venue
)
```

### Unit Types (New)

A new `UnitType` enum describes the type of rentable space:

```go
type UnitType string

const (
    UnitTypeApartment   UnitType = "apartment"    // Residential apartment
    UnitTypeStudio      UnitType = "studio"       // Studio/efficiency
    UnitTypePenthouse   UnitType = "penthouse"    // Top-floor luxury unit
    UnitTypeLoft        UnitType = "loft"         // Loft-style unit
    UnitTypeDuplex      UnitType = "duplex"       // Two-floor unit
    UnitTypeRetail      UnitType = "retail"       // Retail/shop space
    UnitTypeOffice      UnitType = "office"       // Office space
    UnitTypeWarehouse   UnitType = "warehouse"    // Warehouse space
    UnitTypeParking     UnitType = "parking"      // Parking space
    UnitTypeStorage     UnitType = "storage"      // Storage unit
    UnitTypeCommercial  UnitType = "commercial"   // Generic commercial
)
```

### How Different Property Types Are Handled

| Property Type | Has Units? | Unit Handling | Example |
|---------------|------------|---------------|---------|
| `building` | Yes (required) | Multiple units of various types | 10-unit apartment building |
| `house` | Optional | Single implicit unit OR explicit units | House, or house with rental basement |
| `villa` | Optional | Single implicit unit | Standalone villa |
| `commercial` | Yes (typical) | Multiple retail/office units | Shopping center |
| `office` | Yes (typical) | Multiple office units | Office building |
| `warehouse` | Optional | Single or multiple storage units | Warehouse complex |
| `land` | No | N/A - land cannot be subdivided in this model | Vacant plot |
| `retail` | Optional | Single shop or multi-tenant | Single store or strip mall |

### Single-Unit Properties

For properties that don't have explicit units (house, villa, single retail), the system treats them as **single-unit properties**:

```
┌─────────────────────────────────────────────────────────────────┐
│ Option A: Implicit Single Unit (Recommended)                     │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  Property (Villa)                                                │
│  ├── ID: prop-001                                                │
│  ├── Type: villa                                                 │
│  ├── is_multi_unit: false                                        │
│  └── (No units table entry needed)                               │
│                                                                   │
│  Lease                                                           │
│  ├── property_id: prop-001                                       │
│  ├── unit_id: NULL  ← Indicates whole property                   │
│  └── renter_id: renter-xyz                                       │
│                                                                   │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│ Option B: Explicit Single Unit                                   │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  Property (Villa)                 Unit                           │
│  ├── ID: prop-001                 ├── ID: unit-001               │
│  ├── Type: villa      ──────────► ├── property_id: prop-001      │
│  └── is_multi_unit: false         ├── unit_number: "MAIN"        │
│                                   └── unit_type: apartment       │
│                                                                   │
│  Lease                                                           │
│  ├── property_id: prop-001                                       │
│  ├── unit_id: unit-001                                           │
│  └── renter_id: renter-xyz                                       │
│                                                                   │
└─────────────────────────────────────────────────────────────────┘
```

**Recommendation**: Use **Option A** (implicit single unit) for simplicity. The lease can have a nullable `unit_id` - if NULL, the lease applies to the whole property.

---

## Flexible Address Model

> **Reference**: See [PROPERTY_IMPORT_FLEXIBLE_ADDRESS.md](./PROPERTY_IMPORT_FLEXIBLE_ADDRESS.md) for the complete flexible address specification.

### Why Flexible Addressing?

In West Africa (Côte d'Ivoire, Senegal, Mali, etc.) and other developing regions, properties often lack traditional street addresses. Instead, properties are identified using:

1. **Cadastral References**: Lot, parcel, section numbers (e.g., "TF 1234/DK", "Lot 123, Section A")
2. **Administrative Hierarchy**: Commune, quartier, arrondissement (different from Western city/state/zip)
3. **Descriptive Locations**: "Near Marché Sandaga, behind the mosque"
4. **GPS Coordinates**: When no other reference exists

### Address Validation Rules

A property location is **valid** if ANY of the following conditions are met:

```
1. address_street is provided
2. cadastral_reference is provided
3. (lot_number OR parcel) AND municipality are provided
4. latitude AND longitude are provided
5. address_description AND (city OR municipality) are provided
```

This means `address_street` is **NOT mandatory** - alternatives are accepted.

### Address Field Categories

#### Core Location (At Least One Required)

| Field | Description | Example |
|-------|-------------|---------|
| `address_street` | Street address (if available) | `123 Rue de la République` |
| `address_description` | Free-form location description | `Près du marché, derrière la mosquée` |
| `cadastral_reference` | Full cadastral reference | `TF 1234/AB` |

#### Administrative Hierarchy

| Field | Description | Example |
|-------|-------------|---------|
| `country` | Country (**mandatory**) | `Côte d'Ivoire` |
| `region` | Region/State/Province | `Lagunes` |
| `department` | Department (sub-region) | `Abidjan` |
| `municipality` | Municipality/Commune | `Cocody` |
| `city` | City/Town | `Abidjan` |
| `district` | District/Arrondissement | `Plateau` |
| `neighborhood` | Neighborhood/Quartier | `Riviera 3` |
| `estate` | Estate/Lotissement/Cité | `Cité des Arts` |

#### Cadastral Data

| Field | Description | Example |
|-------|-------------|---------|
| `lot_number` | Lot number | `123` |
| `section` | Section identifier | `A` |
| `parcel` | Parcel number | `456` |
| `block` | Block/Ilot | `B12` |
| `title_deed_ref` | Title deed reference | `TF 1234/AB` |
| `land_registry_ref` | Land registry reference | `NICAD-2024-001234` |

#### Geolocation

| Field | Description | Example |
|-------|-------------|---------|
| `latitude` | GPS latitude | `5.3600` |
| `longitude` | GPS longitude | `-4.0083` |
| `plus_code` | Google Plus Code | `9F6H+8R Abidjan` |
| `what3words` | What3Words address | `///focused.chess.palace` |

### Multiple Address Formats

Properties can store **multiple address formats simultaneously**:

```
Property: "Résidence Les Palmiers"
├── Street: "123 Rue de la République"
├── Cadastral: Lot 45, Section B, Parcel 12
├── GPS: 5.3600, -4.0083
└── Description: "Face à la pharmacie du marché"
```

This is additive - more location data enriches the property record.

---

## Data Model Changes

### New Entity: Unit

```go
// Unit represents a rentable/ownable space within a property
type Unit struct {
    // Identity
    ID         domain.ID  `json:"id" gorm:"type:uuid;primaryKey"`
    TenantID   domain.ID  `json:"tenant_id" gorm:"type:uuid;not null;index"`
    PropertyID domain.ID  `json:"property_id" gorm:"type:uuid;not null;index"`

    // Unit Identification
    UnitNumber  string    `json:"unit_number" gorm:"type:varchar(50);not null"`  // "A1", "101", "Ground-A"
    UnitType    UnitType  `json:"unit_type" gorm:"type:varchar(30);not null"`
    FloorNumber *int      `json:"floor_number"`                                   // NULL for ground floor or N/A
    UnitCode    *string   `json:"unit_code" gorm:"type:varchar(50);uniqueIndex"` // Human-readable code

    // Physical Characteristics
    TotalArea      *float64 `json:"total_area"`       // Square meters
    LivingArea     *float64 `json:"living_area"`      // Usable area
    Bedrooms       *int     `json:"bedrooms"`
    Bathrooms      *int     `json:"bathrooms"`
    HasBalcony     bool     `json:"has_balcony" gorm:"default:false"`
    HasTerrace     bool     `json:"has_terrace" gorm:"default:false"`
    HasParking     bool     `json:"has_parking" gorm:"default:false"`
    ParkingSpaces  *int     `json:"parking_spaces"`

    // Furnishing & Condition
    Furnishing Furnishing       `json:"furnishing" gorm:"type:varchar(30)"`
    Condition  PropertyCondition `json:"condition" gorm:"type:varchar(30)"`

    // Status
    Status       UnitStatus `json:"status" gorm:"type:varchar(30);default:'available'"`
    IsActive     bool       `json:"is_active" gorm:"default:true"`

    // Ownership (for condos - unit-level ownership)
    OwnerID *domain.ID `json:"owner_id" gorm:"type:uuid;index"` // NULL = inherits from property

    // Financial
    MarketRent   *domain.Money `json:"market_rent" gorm:"embedded;embeddedPrefix:market_rent_"`
    CurrentValue *domain.Money `json:"current_value" gorm:"embedded;embeddedPrefix:current_value_"`

    // Features (JSONB for flexibility)
    Features domain.JSONMap `json:"features" gorm:"type:jsonb;default:'{}'"`

    // Relationships
    Property *Property `json:"property,omitempty" gorm:"foreignKey:PropertyID"`
    Leases   []Lease   `json:"leases,omitempty" gorm:"foreignKey:UnitID"`

    // Audit
    CreatedAt time.Time  `json:"created_at"`
    UpdatedAt time.Time  `json:"updated_at"`
    CreatedBy *domain.ID `json:"created_by" gorm:"type:uuid"`
    UpdatedBy *domain.ID `json:"updated_by" gorm:"type:uuid"`
}

// UnitStatus represents the current status of a unit
type UnitStatus string

const (
    UnitStatusAvailable     UnitStatus = "available"      // Ready to rent
    UnitStatusRented        UnitStatus = "rented"         // Currently leased
    UnitStatusOwnerOccupied UnitStatus = "owner_occupied" // Owner lives there (condo)
    UnitStatusMaintenance   UnitStatus = "maintenance"    // Under repair
    UnitStatusRenovation    UnitStatus = "renovation"     // Being renovated
    UnitStatusReserved      UnitStatus = "reserved"       // Reserved/pending lease
    UnitStatusInactive      UnitStatus = "inactive"       // Not available
)
```

### Property Entity Changes

```go
type Property struct {
    // Existing fields remain unchanged...
    ID            domain.ID
    TenantID      domain.ID
    Title         string
    Description   string
    PropertyType  PropertyType
    PropertyCode  *string

    // NEW: Multi-unit indicator
    IsMultiUnit   bool `json:"is_multi_unit" gorm:"default:false"`
    TotalUnits    *int `json:"total_units"`  // Expected unit count (for validation)

    // Ownership - now uses property_owners table exclusively
    // OwnerID is kept for backward compatibility but deprecated
    OwnerID *domain.ID `json:"owner_id" gorm:"type:uuid;index"` // Deprecated: use property_owners

    // NEW: Ownership model clarification
    OwnershipModel OwnershipModel `json:"ownership_model" gorm:"type:varchar(30);default:'single_owner'"`

    // Address, characteristics, etc. remain unchanged...
    Address        domain.Address
    City           string
    Country        string
    // ...

    // NEW: Relationship to units
    Units []Unit `json:"units,omitempty" gorm:"foreignKey:PropertyID"`

    // Existing relationships
    SalesListings      []SalesListing
    RentalListings     []RentalListing
    MaintenanceRequests []MaintenanceRequest
}

// OwnershipModel describes how ownership works for this property
type OwnershipModel string

const (
    OwnershipModelSingleOwner    OwnershipModel = "single_owner"    // One owner for entire property
    OwnershipModelCoOwnership    OwnershipModel = "co_ownership"    // Multiple owners share property
    OwnershipModelUnitOwnership  OwnershipModel = "unit_ownership"  // Each unit has different owner (condo)
)
```

### Lease Entity Changes

```go
type Lease struct {
    // Existing fields...
    ID         domain.ID
    TenantID   domain.ID
    PropertyID domain.ID  // Always set - the property

    // NEW: Unit reference (nullable for single-unit properties)
    UnitID *domain.ID `json:"unit_id" gorm:"type:uuid;index"`

    // Rest remains unchanged...
    RenterID       domain.ID
    LandlordID     domain.ID
    MonthlyRent    domain.Money
    SecurityDeposit domain.Money
    StartDate      time.Time
    EndDate        time.Time
    Status         LeaseStatus
    // ...

    // Relationships
    Property *Property `json:"property,omitempty" gorm:"foreignKey:PropertyID"`
    Unit     *Unit     `json:"unit,omitempty" gorm:"foreignKey:UnitID"`
    Renter   *Renter   `json:"renter,omitempty" gorm:"foreignKey:RenterID"`
}
```

### Database Migration

```sql
-- Migration: Add Unit entity and update Property/Lease for multi-unit support
-- Purpose: Enable proper modeling of multi-unit buildings, condos, mixed-use properties
-- Date: 2025-12-23

-- =============================================================================
-- STEP 1: Create Unit table
-- =============================================================================

CREATE TABLE IF NOT EXISTS property.units (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id),
    property_id UUID NOT NULL REFERENCES property.properties(id) ON DELETE CASCADE,

    -- Unit Identification
    unit_number VARCHAR(50) NOT NULL,
    unit_type VARCHAR(30) NOT NULL,
    floor_number INTEGER,
    unit_code VARCHAR(50),

    -- Physical Characteristics
    total_area DECIMAL(10, 2),
    living_area DECIMAL(10, 2),
    bedrooms INTEGER,
    bathrooms INTEGER,
    has_balcony BOOLEAN DEFAULT false,
    has_terrace BOOLEAN DEFAULT false,
    has_parking BOOLEAN DEFAULT false,
    parking_spaces INTEGER,

    -- Furnishing & Condition
    furnishing VARCHAR(30),
    condition VARCHAR(30),

    -- Status
    status VARCHAR(30) DEFAULT 'available',
    is_active BOOLEAN DEFAULT true,

    -- Ownership (for condos)
    owner_id UUID REFERENCES owner.owners(id),

    -- Financial
    market_rent_amount BIGINT,
    market_rent_currency VARCHAR(3) DEFAULT 'XOF',
    current_value_amount BIGINT,
    current_value_currency VARCHAR(3) DEFAULT 'XOF',

    -- Features (JSONB)
    features JSONB DEFAULT '{}',

    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,

    -- Constraints
    CONSTRAINT unique_unit_per_property UNIQUE (property_id, unit_number),
    CONSTRAINT unique_unit_code UNIQUE (tenant_id, unit_code),
    CONSTRAINT chk_unit_type CHECK (unit_type IN (
        'apartment', 'studio', 'penthouse', 'loft', 'duplex',
        'retail', 'office', 'warehouse', 'parking', 'storage', 'commercial'
    )),
    CONSTRAINT chk_unit_status CHECK (status IN (
        'available', 'rented', 'owner_occupied', 'maintenance',
        'renovation', 'reserved', 'inactive'
    ))
);

-- Indexes for performance
CREATE INDEX idx_units_property ON property.units(property_id);
CREATE INDEX idx_units_tenant ON property.units(tenant_id);
CREATE INDEX idx_units_status ON property.units(status) WHERE is_active = true;
CREATE INDEX idx_units_owner ON property.units(owner_id) WHERE owner_id IS NOT NULL;
CREATE INDEX idx_units_type ON property.units(unit_type);

-- Comments
COMMENT ON TABLE property.units IS 'Rentable/ownable spaces within a property';
COMMENT ON COLUMN property.units.unit_number IS 'Unit identifier within property (e.g., A1, 101, Ground-A)';
COMMENT ON COLUMN property.units.owner_id IS 'Unit-specific owner for condos; NULL means ownership inherited from property';

-- =============================================================================
-- STEP 2: Update Property table (multi-unit support)
-- =============================================================================

ALTER TABLE property.properties
ADD COLUMN IF NOT EXISTS is_multi_unit BOOLEAN DEFAULT false,
ADD COLUMN IF NOT EXISTS total_units INTEGER,
ADD COLUMN IF NOT EXISTS ownership_model VARCHAR(30) DEFAULT 'single_owner';

-- Add constraint for ownership model
ALTER TABLE property.properties
ADD CONSTRAINT chk_ownership_model CHECK (ownership_model IN (
    'single_owner', 'co_ownership', 'unit_ownership'
));

-- Comments
COMMENT ON COLUMN property.properties.is_multi_unit IS 'Whether property has multiple rentable units';
COMMENT ON COLUMN property.properties.total_units IS 'Expected number of units (for validation)';
COMMENT ON COLUMN property.properties.ownership_model IS 'How ownership is structured: single_owner, co_ownership, unit_ownership (condo)';

-- =============================================================================
-- STEP 2b: Add Flexible Address columns to Property table
-- Reference: PROPERTY_IMPORT_FLEXIBLE_ADDRESS.md
-- =============================================================================

-- Make country NOT NULL (no default)
ALTER TABLE property.properties
ALTER COLUMN country DROP DEFAULT;

-- If there are NULL values, update them first
UPDATE property.properties SET country = 'Côte d''Ivoire' WHERE country IS NULL;

ALTER TABLE property.properties
ALTER COLUMN country SET NOT NULL;

-- Administrative hierarchy (flexible)
ALTER TABLE property.properties
ADD COLUMN IF NOT EXISTS municipality VARCHAR(255),
ADD COLUMN IF NOT EXISTS department VARCHAR(255),
ADD COLUMN IF NOT EXISTS district VARCHAR(255),
ADD COLUMN IF NOT EXISTS estate VARCHAR(255);

-- Cadastral data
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

-- Extensible location data storage
ALTER TABLE property.properties
ADD COLUMN IF NOT EXISTS location_data JSONB DEFAULT '{}',
ADD COLUMN IF NOT EXISTS import_metadata JSONB DEFAULT '{}';

-- Indexes for flexible address queries
CREATE INDEX IF NOT EXISTS idx_properties_municipality
ON property.properties(municipality) WHERE municipality IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_properties_lot_section_parcel
ON property.properties(lot_number, section, parcel) WHERE lot_number IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_properties_cadastral_ref
ON property.properties(land_registry_ref) WHERE land_registry_ref IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_properties_country
ON property.properties(country);

-- Comments for flexible address columns
COMMENT ON COLUMN property.properties.municipality IS 'Municipality/Commune - administrative division';
COMMENT ON COLUMN property.properties.department IS 'Department - sub-region administrative division';
COMMENT ON COLUMN property.properties.district IS 'District/Arrondissement';
COMMENT ON COLUMN property.properties.estate IS 'Estate/Lotissement/Cité';
COMMENT ON COLUMN property.properties.lot_number IS 'Cadastral lot number';
COMMENT ON COLUMN property.properties.section IS 'Cadastral section identifier';
COMMENT ON COLUMN property.properties.parcel IS 'Cadastral parcel number';
COMMENT ON COLUMN property.properties.block IS 'Cadastral block/ilot number';
COMMENT ON COLUMN property.properties.land_registry_ref IS 'Land registry reference (e.g., NICAD)';
COMMENT ON COLUMN property.properties.address_description IS 'Free-form location description';
COMMENT ON COLUMN property.properties.plus_code IS 'Google Plus Code for location';
COMMENT ON COLUMN property.properties.what3words IS 'What3Words address';
COMMENT ON COLUMN property.properties.location_data IS 'Extensible JSON for additional location data';
COMMENT ON COLUMN property.properties.import_metadata IS 'Catch-all JSON for import data';

-- =============================================================================
-- STEP 3: Update Lease table
-- =============================================================================

ALTER TABLE rental.leases
ADD COLUMN IF NOT EXISTS unit_id UUID REFERENCES property.units(id);

CREATE INDEX idx_leases_unit ON rental.leases(unit_id) WHERE unit_id IS NOT NULL;

COMMENT ON COLUMN rental.leases.unit_id IS 'Specific unit being leased; NULL for single-unit properties';

-- =============================================================================
-- STEP 4: Update existing data
-- =============================================================================

-- Mark existing properties as single-unit
UPDATE property.properties
SET is_multi_unit = false,
    ownership_model = 'single_owner'
WHERE is_multi_unit IS NULL;

-- =============================================================================
-- STEP 5: Add trigger for unit count validation
-- =============================================================================

CREATE OR REPLACE FUNCTION property.validate_unit_count()
RETURNS TRIGGER AS $$
BEGIN
    -- Update unit count on property when units change
    UPDATE property.properties
    SET total_units = (
        SELECT COUNT(*) FROM property.units
        WHERE property_id = COALESCE(NEW.property_id, OLD.property_id)
        AND is_active = true
    )
    WHERE id = COALESCE(NEW.property_id, OLD.property_id);

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_update_unit_count
AFTER INSERT OR UPDATE OR DELETE ON property.units
FOR EACH ROW EXECUTE FUNCTION property.validate_unit_count();
```

---

## Ownership Model

### Three Ownership Patterns

| Model | Description | Property Owner | Unit Owner | Example |
|-------|-------------|----------------|------------|---------|
| `single_owner` | One owner for entire property | Set via `property_owners` | N/A (no units or units inherit) | Villa, single-family home |
| `co_ownership` | Multiple owners share whole property | Multiple in `property_owners` with % | N/A (units inherit) | Joint investment property |
| `unit_ownership` | Each unit has different owner | Optional (HOA/building) | Each unit has `owner_id` | Condominium |

### Ownership Resolution

```go
// GetUnitOwner returns the effective owner of a unit
func (u *Unit) GetEffectiveOwner(ctx context.Context, propertyOwnerRepo PropertyOwnerRepository) (*Owner, error) {
    // If unit has explicit owner, use it (condo scenario)
    if u.OwnerID != nil {
        return ownerRepo.FindByID(ctx, *u.OwnerID)
    }

    // Otherwise, inherit from property
    owners, err := propertyOwnerRepo.GetOwnersForProperty(ctx, u.PropertyID)
    if err != nil {
        return nil, err
    }

    // Return primary owner
    for _, po := range owners {
        if po.IsPrimary {
            return ownerRepo.FindByID(ctx, po.OwnerID)
        }
    }

    // Fallback to first owner
    if len(owners) > 0 {
        return ownerRepo.FindByID(ctx, owners[0].OwnerID)
    }

    return nil, errors.New("no owner found for unit")
}
```

---

## Use Case Coverage

### Use Case 1: Apartment Building (Single Owner)

**Scenario**: Owner has a 10-unit apartment building. 8 units rented, 2 vacant.

```
Property
├── ID: prop-001
├── Title: "Résidence Les Palmiers"
├── Type: building
├── is_multi_unit: true
├── ownership_model: single_owner
├── Address: "123 Rue de la République, Abidjan"
└── total_units: 10

property_owners
└── {owner_id: owner-abc, property_id: prop-001, percentage: 100%, is_primary: true}

Units
├── {id: unit-001, property_id: prop-001, unit_number: "A1", unit_type: apartment,
│    floor: 1, bedrooms: 2, status: rented, owner_id: NULL}
├── {id: unit-002, property_id: prop-001, unit_number: "A2", unit_type: apartment,
│    floor: 1, bedrooms: 2, status: rented, owner_id: NULL}
├── ...
├── {id: unit-009, property_id: prop-001, unit_number: "B4", unit_type: apartment,
│    floor: 2, bedrooms: 3, status: available, owner_id: NULL}
└── {id: unit-010, property_id: prop-001, unit_number: "B5", unit_type: apartment,
     floor: 2, bedrooms: 3, status: available, owner_id: NULL}

Leases
├── {property_id: prop-001, unit_id: unit-001, renter_id: renter-001, status: active}
├── {property_id: prop-001, unit_id: unit-002, renter_id: renter-002, status: active}
└── ...
```

### Use Case 2: Condominium (Multiple Owners)

**Scenario**: 5-unit condo where each unit is owned by a different person.

```
Property
├── ID: prop-002
├── Title: "Résidence Ocean View"
├── Type: building
├── is_multi_unit: true
├── ownership_model: unit_ownership  ← Key difference
├── Address: "456 Boulevard de la Corniche, Abidjan"
└── total_units: 5

property_owners
└── (empty or optional HOA/syndicate)

Units (each with its own owner)
├── {id: unit-101, property_id: prop-002, unit_number: "101", unit_type: apartment,
│    floor: 1, status: owner_occupied, owner_id: owner-1}
├── {id: unit-102, property_id: prop-002, unit_number: "102", unit_type: apartment,
│    floor: 1, status: rented, owner_id: owner-2}
├── {id: unit-103, property_id: prop-002, unit_number: "103", unit_type: penthouse,
│    floor: 2, status: owner_occupied, owner_id: owner-3}
├── {id: unit-104, property_id: prop-002, unit_number: "104", unit_type: apartment,
│    floor: 2, status: available, owner_id: owner-4}
└── {id: unit-105, property_id: prop-002, unit_number: "105", unit_type: apartment,
     floor: 2, status: rented, owner_id: owner-5}

Leases (only for rented units)
├── {property_id: prop-002, unit_id: unit-102, renter_id: renter-x, landlord_id: owner-2}
└── {property_id: prop-002, unit_id: unit-105, renter_id: renter-y, landlord_id: owner-5}
```

### Use Case 3: Mixed-Use Building

**Scenario**: 3-story building with retail on ground floor and apartments above.

```
Property
├── ID: prop-003
├── Title: "Immeuble Commerce & Habitat"
├── Type: building
├── is_multi_unit: true
├── ownership_model: single_owner
├── Address: "789 Avenue Crosson-Duplessis, Abidjan"
└── total_units: 8

property_owners
└── {owner_id: owner-corp, property_id: prop-003, percentage: 100%, is_primary: true}

Units
├── Ground Floor (Commercial)
│   ├── {id: unit-g1, unit_number: "G-A", unit_type: retail, floor: 0,
│   │    total_area: 150, status: rented}
│   └── {id: unit-g2, unit_number: "G-B", unit_type: retail, floor: 0,
│        total_area: 120, status: available}
│
├── First Floor (Residential)
│   ├── {id: unit-1a, unit_number: "1A", unit_type: apartment, floor: 1,
│   │    bedrooms: 2, status: rented}
│   └── {id: unit-1b, unit_number: "1B", unit_type: apartment, floor: 1,
│        bedrooms: 2, status: rented}
│
└── Second Floor (Residential)
    ├── {id: unit-2a, unit_number: "2A", unit_type: apartment, floor: 2,
    │    bedrooms: 3, status: rented}
    └── {id: unit-2b, unit_number: "2B", unit_type: duplex, floor: 2,
         bedrooms: 4, status: available}
```

### Use Case 4: Single-Family Home (Villa)

**Scenario**: Standalone villa owned by one person.

```
Property
├── ID: prop-004
├── Title: "Villa Bord de Mer"
├── Type: villa
├── is_multi_unit: false  ← No units needed
├── ownership_model: single_owner
├── Address: "10 Boulevard des Pêcheurs, Assinie"
├── Bedrooms: 4
├── Bathrooms: 3
└── total_area: 350

property_owners
└── {owner_id: owner-xyz, property_id: prop-004, percentage: 100%, is_primary: true}

Units
└── (none - single unit property)

Lease (if rented)
└── {property_id: prop-004, unit_id: NULL, renter_id: renter-abc}
                            ↑
                    NULL indicates whole property
```

### Use Case 5: House with Rental Basement

**Scenario**: House where owner lives upstairs and rents basement apartment.

```
Property
├── ID: prop-005
├── Title: "Maison avec Studio"
├── Type: house
├── is_multi_unit: true  ← Has units
├── ownership_model: single_owner
└── Address: "25 Rue des Jardins, Cocody"

property_owners
└── {owner_id: owner-abc, property_id: prop-005, percentage: 100%}

Units
├── {id: unit-main, unit_number: "MAIN", unit_type: apartment, floor: 0,
│    bedrooms: 3, status: owner_occupied}
└── {id: unit-basement, unit_number: "BASEMENT", unit_type: studio, floor: -1,
     bedrooms: 1, status: rented}

Lease
└── {property_id: prop-005, unit_id: unit-basement, renter_id: renter-xyz}
```

### Use Case 6: Co-Owned Investment Property

**Scenario**: Two investors jointly own an apartment building 60-40.

```
Property
├── ID: prop-006
├── Title: "Immeuble Investissement Partagé"
├── Type: building
├── is_multi_unit: true
├── ownership_model: co_ownership  ← Multiple owners, shared
└── Address: "100 Boulevard Latrille, Abidjan"

property_owners
├── {owner_id: investor-a, property_id: prop-006, percentage: 60.00, is_primary: true}
└── {owner_id: investor-b, property_id: prop-006, percentage: 40.00, is_primary: false}

Units (all inherit ownership from property)
├── {id: unit-1, unit_number: "101", owner_id: NULL, status: rented}
├── {id: unit-2, unit_number: "102", owner_id: NULL, status: rented}
└── ...
```

### Use Case 7: Commercial Office Building

**Scenario**: Office building with multiple tenants on different floors.

```
Property
├── ID: prop-007
├── Title: "Tour Affaires Plateau"
├── Type: office
├── is_multi_unit: true
├── ownership_model: single_owner
└── Address: "1 Place de la République, Plateau"

property_owners
└── {owner_id: corp-real-estate, property_id: prop-007, percentage: 100%}

Units
├── {id: off-101, unit_number: "101", unit_type: office, floor: 1, total_area: 200}
├── {id: off-102, unit_number: "102", unit_type: office, floor: 1, total_area: 150}
├── {id: off-201, unit_number: "201", unit_type: office, floor: 2, total_area: 500}
├── {id: off-301, unit_number: "301", unit_type: office, floor: 3, total_area: 1000}
└── ...
```

---

## Bulk Import Changes

### Design Rationale: Combined Imports

The bulk import process is optimized around a key insight: **every renter must have a lease**. A renter without a lease doesn't make sense in the context of property management. Similarly, properties and their units are intrinsically linked.

Therefore, we combine related entities in single import files:
- **Properties + Units** → One CSV file per building with all its units
- **Leases + Renters** → One CSV file with lease data that includes inline renter information

This approach:
1. Reduces the number of import steps from 5 to 3
2. Eliminates orphan records (renters without leases)
3. Matches how real-world data is typically organized (spreadsheets with property/tenant info together)
4. Simplifies validation (can validate renter-lease relationship in one pass)

### Import Order (Simplified)

```
┌─────────────────────────────────────────────────────────────────┐
│                    Recommended Import Order                      │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  Step 1: Import Owners                                           │
│  └─ Creates owner records (property owners and condo unit owners)│
│  └─ Required before properties can reference them                │
│                                                                   │
│  Step 2: Import Properties with Units (Combined)                 │
│  └─ Creates property records                                     │
│  └─ Creates unit records for multi-unit properties               │
│  └─ Links to owners via property_owners table                    │
│  └─ Sets unit-level owners for condos                            │
│                                                                   │
│  Step 3: Import Leases with Renters (Combined)                   │
│  └─ Creates renter if not exists (by email lookup)               │
│  └─ Creates lease record                                         │
│  └─ Links lease to property/unit and renter                      │
│  └─ Updates unit status to "rented"                              │
│                                                                   │
└─────────────────────────────────────────────────────────────────┘
```

### Why Not Import Renters Separately?

| Approach | Problem |
|----------|---------|
| Renters first, then Leases | Renter has no lease → orphan renter. What property are they renting? |
| Leases first, then Renters | Lease needs `renter_id` → can't create lease without renter |
| Leases + Renters together | ✅ Create renter inline, immediately create their lease |

The combined approach also handles the common scenario where the same renter data appears in the source spreadsheet alongside lease information.

### CSV Format: Properties with Units (Combined - Recommended)

This is the **primary import format** for properties. It supports the **flexible address model** - you can use street addresses, cadastral references, GPS coordinates, or descriptive locations.

#### Example 1: Street Address (Urban)

```csv
# properties_with_units.csv - Urban properties with street addresses
property_title,property_type,country,city,address_street,is_multi_unit,ownership_model,property_owner_email,unit_number,unit_type,floor,unit_bedrooms,unit_bathrooms,unit_area,unit_status,unit_owner_email
Résidence Les Palmiers,building,Côte d'Ivoire,Abidjan,123 Rue de la République,true,single_owner,landlord@example.com,A1,apartment,1,2,1,85,available,
Résidence Les Palmiers,building,Côte d'Ivoire,Abidjan,123 Rue de la République,true,single_owner,landlord@example.com,A2,apartment,1,2,1,85,available,
Résidence Les Palmiers,building,Côte d'Ivoire,Abidjan,123 Rue de la République,true,single_owner,landlord@example.com,B1,apartment,2,3,2,110,available,
```

#### Example 2: Cadastral Reference (Peri-urban/Rural)

```csv
# properties_with_units.csv - Properties with cadastral references (no street address)
property_title,property_type,country,municipality,neighborhood,lot_number,section,parcel,cadastral_reference,is_multi_unit,ownership_model,property_owner_email,unit_number,unit_type,floor,unit_bedrooms,unit_area,unit_status,unit_owner_email
Résidence Ocean View,building,Côte d'Ivoire,Cocody,Riviera 3,45,B,12,TF 1234/AB,true,unit_ownership,,101,apartment,1,3,100,owner_occupied,owner1@example.com
Résidence Ocean View,building,Côte d'Ivoire,Cocody,Riviera 3,45,B,12,TF 1234/AB,true,unit_ownership,,102,apartment,1,3,100,available,owner2@example.com
Terrain Constructible,land,Côte d'Ivoire,Bingerville,Adjouffou,789,C,56,TF 5678/BG,false,single_owner,owner3@example.com,,,,,,,
```

#### Example 3: GPS Coordinates + Description

```csv
# properties_with_units.csv - Properties identified by GPS and description
property_title,property_type,country,city,address_description,latitude,longitude,is_multi_unit,ownership_model,property_owner_email,unit_number,unit_type,unit_bedrooms,unit_area,unit_status
Villa Bord de Mer,villa,Côte d'Ivoire,Assinie,Face à l'hôtel Afrikland sur la route principale,5.1234,-3.4567,false,single_owner,owner@example.com,,,4,350,available
Entrepôt Zone Industrielle,warehouse,Côte d'Ivoire,Abidjan,Derrière l'usine SOLIBRA zone industrielle Yopougon,5.3456,-4.0123,false,single_owner,corp@example.com,,,,,available
```

#### Example 4: Mixed Addressing (Complete)

```csv
# properties_with_units.csv - Full example with all address options
property_title,property_type,country,region,city,municipality,neighborhood,address_street,address_description,lot_number,section,parcel,cadastral_reference,latitude,longitude,is_multi_unit,ownership_model,property_owner_email,total_area,unit_number,unit_type,floor,unit_bedrooms,unit_bathrooms,unit_area,unit_status,unit_owner_email
Immeuble Commerce & Habitat,building,Côte d'Ivoire,Lagunes,Abidjan,Plateau,,Avenue Crosson-Duplessis,Face au Palais de Justice,123,A,45,TF 9999/PL,5.3200,-4.0200,true,single_owner,corp@example.com,2000,G-A,retail,0,,,150,available,
Immeuble Commerce & Habitat,building,Côte d'Ivoire,Lagunes,Abidjan,Plateau,,Avenue Crosson-Duplessis,Face au Palais de Justice,123,A,45,TF 9999/PL,5.3200,-4.0200,true,single_owner,corp@example.com,2000,G-B,retail,0,,,120,rented,
Immeuble Commerce & Habitat,building,Côte d'Ivoire,Lagunes,Abidjan,Plateau,,Avenue Crosson-Duplessis,Face au Palais de Justice,123,A,45,TF 9999/PL,5.3200,-4.0200,true,single_owner,corp@example.com,2000,1A,apartment,1,2,1,80,rented,
Immeuble Commerce & Habitat,building,Côte d'Ivoire,Lagunes,Abidjan,Plateau,,Avenue Crosson-Duplessis,Face au Palais de Justice,123,A,45,TF 9999/PL,5.3200,-4.0200,true,single_owner,corp@example.com,2000,1B,apartment,1,2,1,80,available,
```

**Import Logic**:
1. Group rows by `property_title` + location key (address OR cadastral OR GPS)
2. First row of each group: Create property record with all address fields
3. For multi-unit properties: Create unit record for each row
4. For single-unit properties (empty `unit_number`): No unit record needed
5. Link owners via `property_owner_email` (property level) or `unit_owner_email` (condo units)

**Property-Level Fields - Core**:
- `property_title`, `property_type`, `country` (mandatory)
- `is_multi_unit`: true/false
- `ownership_model`: single_owner, co_ownership, unit_ownership
- `property_owner_email`: Owner lookup (empty for unit_ownership condos)
- `total_area`: Property total area in m²

**Property-Level Fields - Location (At Least One Required)**:

| Category | Fields | When to Use |
|----------|--------|-------------|
| Street Address | `address_street`, `city` | Urban areas with named streets |
| Administrative | `municipality`, `neighborhood`, `district`, `estate` | All areas |
| Cadastral | `lot_number`, `section`, `parcel`, `cadastral_reference`, `land_registry_ref` | Land registry properties |
| Geolocation | `latitude`, `longitude`, `plus_code` | When no other address available |
| Description | `address_description` | Informal locations |

**Unit-Level Fields** (only for multi-unit properties):
- `unit_number`: Unique within property (e.g., A1, 101, G-A)
- `unit_type`: apartment, studio, retail, office, etc.
- `floor`: Floor number (0 = ground, -1 = basement)
- `unit_bedrooms`, `unit_bathrooms`, `unit_area`
- `unit_status`: available, owner_occupied, maintenance
- `unit_owner_email`: For condo units only

### CSV Format: Leases with Renters (Combined - Recommended)

This is the **primary import format** for active rentals. It supports four renter types with conditional field requirements.

> **Detailed Field Reference**: See [BULK_IMPORT_FIELD_REFERENCE.md](./BULK_IMPORT_FIELD_REFERENCE.md) for complete field specifications.

#### Renter Types

The template supports four renter types with different required fields:

| Type | Description | Required Fields |
|------|-------------|-----------------|
| `individual` (default) | Natural person | `renter_first_name`, `renter_last_name`, `renter_phone` |
| `company` | Registered company | `renter_company_name`, `renter_phone` |
| `association` | Non-profit organization | `renter_company_name`, `renter_phone` |
| `government` | Government entity | `renter_company_name`, `renter_phone` |

**Note**: `renter_phone` is the **primary identifier** and is always required. Email is optional.

#### Example CSV

```csv
# leases_with_renters.csv
property_code,unit_number,renter_type,renter_first_name,renter_last_name,renter_company_name,renter_registration_number,renter_contact_person,renter_phone,renter_email,monthly_rent,security_deposit,currency,start_date,end_date,payment_day
PROP-001,A1,individual,Amadou,Diallo,,,+225 07 00 00 01,amadou@example.com,350000,700000,XOF,2025-01-01,2025-12-31,1
PROP-001,A2,individual,Marie,Kouassi,,,+225 07 00 00 02,marie@example.com,350000,700000,XOF,2025-02-01,2026-01-31,5
PROP-001,B1,company,,,Tech Solutions SARL,CI-ABJ-2020-B-12345,Fatou Sow,+225 27 00 00 03,contact@techsol.ci,550000,1100000,XOF,2025-01-01,2026-12-31,1
PROP-001,B2,association,,,Association des Locataires,ASC-2024-001,Moussa Ndiaye,+225 05 00 00 01,contact@alp.ci,400000,800000,XOF,2025-01-01,2025-12-31,1
PROP-001,B3,government,,,Ministère de l'Éducation,,Jean Koné,+225 20 00 00 01,contact@education.gouv.ci,600000,1200000,XOF,2025-01-01,2026-12-31,1
CONDO-001,102,individual,Jean,Aka,,,+225 07 00 00 04,jean@example.com,500000,1000000,XOF,2025-01-01,2025-12-31,1
VILLA-001,,individual,Sophie,Bamba,,,+225 07 00 00 05,sophie@example.com,800000,1600000,XOF,2025-03-01,2026-02-28,1
```

**Import Logic**:
1. For each row:
   a. Look up property by `property_code`
   b. Look up unit by `property_code` + `unit_number` (if multi-unit)
   c. Find or create renter by `renter_phone` (or `renter_email` if provided)
   d. Create lease linking property, unit (if applicable), and renter
   e. Update unit status to "rented"

**Property/Unit Reference Fields**:
- `property_code`: Reference to property
- `unit_number`: Reference to unit; **empty for single-unit properties**

**Renter Fields** (inline creation):
- `renter_type`: individual, company, association, government (default: individual)
- `renter_phone`: **Primary identifier** (always required)
- `renter_email`: Optional - used for lookup or secondary contact
- `renter_first_name`, `renter_last_name`: Required for individuals
- `renter_company_name`: Required for company/association/government
- `renter_registration_number`: Optional company registration (RCCM/NINEA)
- `renter_contact_person`: Optional contact name for companies

**Lease Fields**:
- `monthly_rent`, `security_deposit`, `currency`
- `start_date`, `end_date`: Lease period
- `payment_day`: Day of month rent is due (1-28)

### CSV Format: Properties Only (Alternative)

For simple single-unit properties without the combined format. Supports flexible addressing:

```csv
# properties.csv - With street addresses
title,property_type,owner_email,is_multi_unit,ownership_model,country,city,address_street,bedrooms,bathrooms,total_area
Villa Bord de Mer,villa,owner@example.com,false,single_owner,Côte d'Ivoire,Assinie,10 Boulevard des Pêcheurs,4,3,350
Maison Cocody,house,owner2@example.com,false,single_owner,Côte d'Ivoire,Abidjan,25 Rue des Jardins,3,2,200

# properties.csv - With cadastral references (no street address)
title,property_type,owner_email,is_multi_unit,ownership_model,country,municipality,neighborhood,lot_number,section,parcel,cadastral_reference,total_area
Terrain Yopougon,land,investor@example.com,false,single_owner,Côte d'Ivoire,Yopougon,Niangon,456,D,78,TF 4567/YP,1500
Villa Riviera,villa,owner3@example.com,false,single_owner,Côte d'Ivoire,Cocody,Riviera Golf,123,A,45,TF 1234/CO,400

# properties.csv - With GPS only
title,property_type,owner_email,is_multi_unit,ownership_model,country,city,address_description,latitude,longitude,total_area
Ferme Agricole,land,farmer@example.com,false,single_owner,Côte d'Ivoire,Yamoussoukro,Route de Bouaké km 15,6.8200,-5.2800,50000
```

### CSV Format: Units Only (Alternative)

For adding units to existing properties:

```csv
# units.csv
property_code,unit_number,unit_type,floor_number,bedrooms,bathrooms,total_area,status,owner_email
PROP-001,C1,apartment,3,2,1,85,available,
PROP-001,C2,apartment,3,2,1,85,available,
CONDO-001,201,penthouse,2,4,3,200,available,newowner@example.com
```

### CSV Format: Leases Only (Alternative)

For creating leases with existing renters:

```csv
# leases.csv
property_code,unit_number,renter_email,monthly_rent,security_deposit,currency,start_date,end_date
PROP-001,A1,existing.tenant@example.com,350000,700000,XOF,2025-01-01,2025-12-31
```

**Note**: Renter must already exist. Use "Leases with Renters" format to create both.

### Unit Import Processor

```go
// UnitImportProcessor handles unit record imports
type UnitImportProcessor struct {
    unitService     UnitService
    propertyService PropertyService
    ownerService    OwnerService
}

func (p *UnitImportProcessor) GetEntityType() string {
    return "units"
}

func (p *UnitImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []ValidationError {
    var errors []ValidationError

    // Required: property reference
    if record["property_code"] == "" && record["property_id"] == "" {
        errors = append(errors, ValidationError{
            Field:   "property_code",
            Message: "Property reference is required",
        })
    }

    // Required: unit number
    if record["unit_number"] == "" {
        errors = append(errors, ValidationError{
            Field:   "unit_number",
            Message: "Unit number is required",
        })
    }

    // Required: unit type
    unitType := record["unit_type"]
    validTypes := []string{"apartment", "studio", "penthouse", "loft", "duplex",
        "retail", "office", "warehouse", "parking", "storage", "commercial"}
    if !contains(validTypes, unitType) {
        errors = append(errors, ValidationError{
            Field:   "unit_type",
            Message: fmt.Sprintf("Invalid unit type. Must be one of: %v", validTypes),
        })
    }

    return errors
}

func (p *UnitImportProcessor) ProcessRecord(
    ctx context.Context,
    record map[string]string,
    options ProcessOptions,
) (*ProcessResult, error) {
    // Resolve property
    property, err := p.resolveProperty(ctx, record, options.TenantID)
    if err != nil {
        return &ProcessResult{
            Success: false,
            ProcessingErrors: []ProcessingError{{
                Code:    "PROPERTY_NOT_FOUND",
                Message: err.Error(),
            }},
        }, nil
    }

    // Validate property is multi-unit
    if !property.IsMultiUnit {
        return &ProcessResult{
            Success: false,
            ProcessingErrors: []ProcessingError{{
                Code:    "NOT_MULTI_UNIT",
                Message: "Property is not marked as multi-unit",
            }},
        }, nil
    }

    // Check for duplicate unit number
    existingUnit, _ := p.unitService.FindByPropertyAndNumber(ctx, property.ID, record["unit_number"])
    if existingUnit != nil {
        if options.SkipDuplicates {
            return &ProcessResult{Success: true, Action: ActionSkipped}, nil
        }
        return &ProcessResult{
            Success: false,
            ProcessingErrors: []ProcessingError{{
                Code:    "DUPLICATE_UNIT",
                Message: fmt.Sprintf("Unit %s already exists in property", record["unit_number"]),
            }},
        }, nil
    }

    // Resolve unit owner (for condos)
    var ownerID *domain.ID
    if ownerEmail := record["owner_email"]; ownerEmail != "" {
        owner, err := p.ownerService.FindByEmail(ctx, ownerEmail, options.TenantID)
        if err != nil {
            return &ProcessResult{
                Success: false,
                ProcessingErrors: []ProcessingError{{
                    Code:    "OWNER_NOT_FOUND",
                    Message: fmt.Sprintf("Owner not found: %s", ownerEmail),
                }},
            }, nil
        }
        ownerID = &owner.ID
    }

    // Create unit
    unit := &CreateUnitRequest{
        PropertyID:  property.ID,
        UnitNumber:  record["unit_number"],
        UnitType:    UnitType(record["unit_type"]),
        FloorNumber: parseIntPtr(record["floor_number"]),
        Bedrooms:    parseIntPtr(record["bedrooms"]),
        Bathrooms:   parseIntPtr(record["bathrooms"]),
        TotalArea:   parseFloatPtr(record["total_area"]),
        Status:      parseUnitStatus(record["status"]),
        OwnerID:     ownerID,
    }

    created, err := p.unitService.CreateUnit(ctx, unit, options.TenantID, options.UserID)
    if err != nil {
        return &ProcessResult{
            Success: false,
            ProcessingErrors: []ProcessingError{{
                Code:    "CREATE_ERROR",
                Message: err.Error(),
            }},
        }, nil
    }

    return &ProcessResult{
        Success:  true,
        Action:   ActionCreated,
        EntityID: &created.ID,
    }, nil
}

func (p *UnitImportProcessor) GetTemplate() *ImportTemplate {
    return &ImportTemplate{
        EntityType: "units",
        Version:    "1.0",
        Columns: []ColumnDefinition{
            {Name: "property_code", Type: "string", Required: true,
             Description: "Property code or ID"},
            {Name: "unit_number", Type: "string", Required: true,
             Description: "Unit identifier (e.g., A1, 101, G-A)"},
            {Name: "unit_type", Type: "string", Required: true,
             Description: "Type: apartment, studio, retail, office, etc."},
            {Name: "floor_number", Type: "integer", Required: false,
             Description: "Floor level (0=ground, -1=basement)"},
            {Name: "bedrooms", Type: "integer", Required: false},
            {Name: "bathrooms", Type: "integer", Required: false},
            {Name: "total_area", Type: "number", Required: false,
             Description: "Area in square meters"},
            {Name: "status", Type: "string", Required: false,
             Description: "available, rented, owner_occupied, maintenance"},
            {Name: "owner_email", Type: "string", Required: false,
             Description: "For condo units: email of unit owner"},
        },
    }
}
```

### Lease with Renter Import Processor (Combined)

```go
// LeaseWithRenterImportProcessor handles combined lease + renter imports
type LeaseWithRenterImportProcessor struct {
    leaseService    LeaseService
    renterService   RenterService
    propertyService PropertyService
    unitService     UnitService
}

func (p *LeaseWithRenterImportProcessor) GetEntityType() string {
    return "leases_with_renters"
}

func (p *LeaseWithRenterImportProcessor) ProcessRecord(
    ctx context.Context,
    record map[string]string,
    options ProcessOptions,
) (*ProcessResult, error) {
    // 1. Resolve property
    property, err := p.propertyService.FindByCode(ctx, record["property_code"], options.TenantID)
    if err != nil {
        return &ProcessResult{
            Success: false,
            ProcessingErrors: []ProcessingError{{
                Code:    "PROPERTY_NOT_FOUND",
                Message: fmt.Sprintf("Property not found: %s", record["property_code"]),
            }},
        }, nil
    }

    // 2. Resolve unit (if multi-unit property)
    var unitID *domain.ID
    if property.IsMultiUnit {
        unitNumber := record["unit_number"]
        if unitNumber == "" {
            return &ProcessResult{
                Success: false,
                ProcessingErrors: []ProcessingError{{
                    Code:    "UNIT_REQUIRED",
                    Message: "Unit number is required for multi-unit properties",
                }},
            }, nil
        }

        unit, err := p.unitService.FindByPropertyAndNumber(ctx, property.ID, unitNumber)
        if err != nil {
            return &ProcessResult{
                Success: false,
                ProcessingErrors: []ProcessingError{{
                    Code:    "UNIT_NOT_FOUND",
                    Message: fmt.Sprintf("Unit %s not found in property", unitNumber),
                }},
            }, nil
        }
        unitID = &unit.ID
    }

    // 3. Find or create renter
    // Primary lookup: phone (always required), fallback: email
    renterPhone := record["renter_phone"]
    renterEmail := record["renter_email"]

    renter, err := p.renterService.FindByPhone(ctx, renterPhone, options.TenantID)
    if err != nil && renterEmail != "" {
        renter, err = p.renterService.FindByEmail(ctx, renterEmail, options.TenantID)
    }

    if err != nil {
        // Renter doesn't exist - create inline
        renterType := parseRenterType(record["renter_type"]) // individual, company, association, government

        createRenter := &CreateRenterRequest{
            Type:               renterType,
            Phone:              renterPhone,
            Email:              renterEmail,
            // Individual fields
            FirstName:          record["renter_first_name"],
            LastName:           record["renter_last_name"],
            // Company fields (for company/association/government types)
            CompanyName:        record["renter_company_name"],
            RegistrationNumber: record["renter_registration_number"],
            ContactPersonName:  record["renter_contact_person"],
        }

        // Validate required fields based on renter type
        if renterType == RenterTypeIndividual {
            if createRenter.FirstName == "" || createRenter.LastName == "" {
                return &ProcessResult{
                    Success: false,
                    ProcessingErrors: []ProcessingError{{
                        Code:    "INVALID_RENTER_DATA",
                        Message: "Individual renters require first_name and last_name",
                    }},
                }, nil
            }
        } else { // company, association, government
            if createRenter.CompanyName == "" {
                return &ProcessResult{
                    Success: false,
                    ProcessingErrors: []ProcessingError{{
                        Code:    "INVALID_RENTER_DATA",
                        Message: fmt.Sprintf("%s renters require company_name", renterType),
                    }},
                }, nil
            }
        }

        renter, err = p.renterService.CreateRenter(ctx, createRenter, options.TenantID, options.UserID)
        if err != nil {
            return &ProcessResult{
                Success: false,
                ProcessingErrors: []ProcessingError{{
                    Code:    "RENTER_CREATE_ERROR",
                    Message: fmt.Sprintf("Failed to create renter: %s", err.Error()),
                }},
            }, nil
        }
    }

    // 4. Create lease
    lease := &CreateLeaseRequest{
        PropertyID:      property.ID,
        UnitID:          unitID,
        RenterID:        renter.ID,
        MonthlyRent:     parseMoney(record["monthly_rent"], record["currency"]),
        SecurityDeposit: parseMoney(record["security_deposit"], record["currency"]),
        StartDate:       parseDate(record["start_date"]),
        EndDate:         parseDate(record["end_date"]),
        PaymentDay:      parseIntOrDefault(record["payment_day"], 1),
    }

    createdLease, err := p.leaseService.CreateLease(ctx, lease, options.TenantID, options.UserID)
    if err != nil {
        return &ProcessResult{
            Success: false,
            ProcessingErrors: []ProcessingError{{
                Code:    "LEASE_CREATE_ERROR",
                Message: err.Error(),
            }},
        }, nil
    }

    // 5. Update unit status to "rented" (if applicable)
    if unitID != nil {
        _ = p.unitService.UpdateStatus(ctx, *unitID, UnitStatusRented, options.UserID)
    }

    return &ProcessResult{
        Success:  true,
        Action:   ActionCreated,
        EntityID: &createdLease.ID,
        Metadata: map[string]interface{}{
            "renter_id":    renter.ID.String(),
            "renter_email": renterEmail,
            "unit_id":      unitID,
        },
    }, nil
}

func (p *LeaseWithRenterImportProcessor) GetTemplate() *ImportTemplate {
    return &ImportTemplate{
        EntityType: "leases_with_renters",
        Version:    "2.0",
        Columns: []ColumnDefinition{
            // Property/Unit reference
            {Name: "property_code", Type: "string", Required: true,
             Description: "Property code"},
            {Name: "unit_number", Type: "string", Required: false,
             Description: "Unit number (required for multi-unit properties, empty for single-unit)"},
            // Renter identification
            {Name: "renter_type", Type: "string", Required: false,
             Description: "individual, company, association, or government (default: individual)"},
            {Name: "renter_phone", Type: "string", Required: true,
             Description: "Primary identifier - always required"},
            {Name: "renter_email", Type: "string", Required: false,
             Description: "Optional email for lookup or contact"},
            // Renter - Individual fields
            {Name: "renter_first_name", Type: "string", Required: false,
             Description: "Required for individual renters"},
            {Name: "renter_last_name", Type: "string", Required: false,
             Description: "Required for individual renters"},
            // Renter - Company fields (for company/association/government types)
            {Name: "renter_company_name", Type: "string", Required: false,
             Description: "Required for company/association/government renters"},
            {Name: "renter_registration_number", Type: "string", Required: false,
             Description: "Company registration (RCCM/NINEA)"},
            {Name: "renter_contact_person", Type: "string", Required: false,
             Description: "Contact person name for company types"},
            // Lease fields
            {Name: "monthly_rent", Type: "number", Required: true,
             Description: "Monthly rent amount"},
            {Name: "security_deposit", Type: "number", Required: true,
             Description: "Security deposit amount"},
            {Name: "currency", Type: "string", Required: false,
             Description: "Currency code (default: XOF)"},
            {Name: "start_date", Type: "date", Required: true,
             Description: "Lease start date (YYYY-MM-DD)"},
            {Name: "end_date", Type: "date", Required: true,
             Description: "Lease end date (YYYY-MM-DD)"},
            {Name: "payment_day", Type: "integer", Required: false,
             Description: "Day of month rent is due (1-28, default: 1)"},
        },
    }
}
```

### Property with Units Import Processor (Combined)

```go
// PropertyWithUnitsImportProcessor handles combined property + units imports
type PropertyWithUnitsImportProcessor struct {
    propertyService PropertyService
    unitService     UnitService
    ownerService    OwnerService
}

func (p *PropertyWithUnitsImportProcessor) GetEntityType() string {
    return "properties_with_units"
}

func (p *PropertyWithUnitsImportProcessor) ProcessBatch(
    ctx context.Context,
    records []map[string]string,
    options ProcessOptions,
) (*BatchProcessResult, error) {
    // Group records by property (using title + address as key)
    propertyGroups := make(map[string][]map[string]string)
    for _, record := range records {
        key := record["property_title"] + "|" + record["property_address"]
        propertyGroups[key] = append(propertyGroups[key], record)
    }

    var results []ProcessResult

    for _, group := range propertyGroups {
        firstRecord := group[0]

        // 1. Create or find property
        property, err := p.createOrFindProperty(ctx, firstRecord, options)
        if err != nil {
            results = append(results, ProcessResult{
                Success: false,
                ProcessingErrors: []ProcessingError{{
                    Code:    "PROPERTY_ERROR",
                    Message: err.Error(),
                }},
            })
            continue
        }

        // 2. Create units for multi-unit properties
        if property.IsMultiUnit {
            for _, unitRecord := range group {
                unitNumber := unitRecord["unit_number"]
                if unitNumber == "" {
                    continue // Skip rows without unit number
                }

                unitResult := p.createUnit(ctx, property.ID, unitRecord, options)
                results = append(results, unitResult)
            }
        }

        results = append(results, ProcessResult{
            Success:  true,
            Action:   ActionCreated,
            EntityID: &property.ID,
        })
    }

    return &BatchProcessResult{Results: results}, nil
}

func (p *PropertyWithUnitsImportProcessor) createOrFindProperty(
    ctx context.Context,
    record map[string]string,
    options ProcessOptions,
) (*Property, error) {
    // Check if property already exists
    existingProperty, _ := p.propertyService.FindByTitleAndAddress(
        ctx, record["property_title"], record["property_address"], options.TenantID)
    if existingProperty != nil {
        return existingProperty, nil
    }

    // Resolve owner
    var ownerID *domain.ID
    if ownerEmail := record["property_owner_email"]; ownerEmail != "" {
        owner, err := p.ownerService.FindByEmail(ctx, ownerEmail, options.TenantID)
        if err != nil {
            return nil, fmt.Errorf("owner not found: %s", ownerEmail)
        }
        ownerID = &owner.ID
    }

    // Create property
    isMultiUnit := parseBool(record["is_multi_unit"])
    createReq := &CreatePropertyRequest{
        Title:          record["property_title"],
        PropertyType:   PropertyType(record["property_type"]),
        Address:        record["property_address"],
        City:           record["city"],
        Country:        record["country"],
        IsMultiUnit:    isMultiUnit,
        OwnershipModel: OwnershipModel(record["ownership_model"]),
        OwnerID:        ownerID,
    }

    return p.propertyService.CreateProperty(ctx, createReq, options.TenantID, options.UserID)
}

func (p *PropertyWithUnitsImportProcessor) createUnit(
    ctx context.Context,
    propertyID domain.ID,
    record map[string]string,
    options ProcessOptions,
) ProcessResult {
    // Check for duplicate
    existingUnit, _ := p.unitService.FindByPropertyAndNumber(ctx, propertyID, record["unit_number"])
    if existingUnit != nil {
        if options.SkipDuplicates {
            return ProcessResult{Success: true, Action: ActionSkipped}
        }
        return ProcessResult{
            Success: false,
            ProcessingErrors: []ProcessingError{{
                Code:    "DUPLICATE_UNIT",
                Message: fmt.Sprintf("Unit %s already exists", record["unit_number"]),
            }},
        }
    }

    // Resolve unit owner (for condos)
    var unitOwnerID *domain.ID
    if ownerEmail := record["unit_owner_email"]; ownerEmail != "" {
        owner, _ := p.ownerService.FindByEmail(ctx, ownerEmail, options.TenantID)
        if owner != nil {
            unitOwnerID = &owner.ID
        }
    }

    unit := &CreateUnitRequest{
        PropertyID:  propertyID,
        UnitNumber:  record["unit_number"],
        UnitType:    UnitType(record["unit_type"]),
        FloorNumber: parseIntPtr(record["floor"]),
        Bedrooms:    parseIntPtr(record["unit_bedrooms"]),
        Bathrooms:   parseIntPtr(record["unit_bathrooms"]),
        TotalArea:   parseFloatPtr(record["unit_area"]),
        Status:      parseUnitStatus(record["unit_status"]),
        OwnerID:     unitOwnerID,
    }

    created, err := p.unitService.CreateUnit(ctx, unit, options.TenantID, options.UserID)
    if err != nil {
        return ProcessResult{
            Success: false,
            ProcessingErrors: []ProcessingError{{Code: "CREATE_ERROR", Message: err.Error()}},
        }
    }

    return ProcessResult{Success: true, Action: ActionCreated, EntityID: &created.ID}
}
```

---

## API Changes

### New Endpoints: Units

```
# Unit Management
POST   /api/v1/properties/:propertyId/units          # Create unit
GET    /api/v1/properties/:propertyId/units          # List units in property
GET    /api/v1/units/:unitId                         # Get unit details
PUT    /api/v1/units/:unitId                         # Update unit
DELETE /api/v1/units/:unitId                         # Delete unit
PATCH  /api/v1/units/:unitId/status                  # Update unit status

# Unit Availability
GET    /api/v1/properties/:propertyId/units/available   # List available units
GET    /api/v1/properties/:propertyId/vacancy-report    # Vacancy statistics
```

### Updated Endpoints

```
# Property listing now includes unit summary
GET /api/v1/properties/:id
Response:
{
  "id": "prop-001",
  "title": "Résidence Les Palmiers",
  "is_multi_unit": true,
  "total_units": 10,
  "units_summary": {
    "total": 10,
    "available": 2,
    "rented": 7,
    "owner_occupied": 0,
    "maintenance": 1
  },
  "units": [...]  // Optional, based on ?include=units
}

# Lease creation accepts unit reference
POST /api/v1/leases
{
  "property_id": "prop-001",
  "unit_id": "unit-001",       // NEW - nullable for single-unit properties
  "renter_id": "renter-xyz",
  "monthly_rent": 350000,
  ...
}
```

---

## Migration Strategy

### Phase 1: Database Schema (Non-Breaking)

1. Create `property.units` table
2. Add new columns to `property.properties`
3. Add `unit_id` column to `rental.leases`
4. All changes are additive - no breaking changes

### Phase 2: Domain & Repository Layer

1. Create Unit entity and repository
2. Add UnitService
3. Update Property entity with `IsMultiUnit` field
4. Update Lease entity with `UnitID` field

### Phase 3: API Layer

1. Add unit CRUD endpoints
2. Update property endpoints to include unit info
3. Update lease endpoints to accept unit reference

### Phase 4: Bulk Import

1. Register UnitImportProcessor
2. Update PropertyImportProcessor for new fields
3. Update LeaseImportProcessor for unit reference
4. Support combined import format

### Phase 5: Frontend

1. Property detail view with units list
2. Unit management UI
3. Lease creation with unit selection
4. Bulk import wizard updates

---

## Implementation Plan

### Week 1: Core Infrastructure

- [ ] Database migration for units table
- [ ] Unit domain entity
- [ ] Unit repository (interface + implementation)
- [ ] Update Property entity
- [ ] Unit tests

### Week 2: Service Layer

- [ ] UnitService implementation
- [ ] Property-Unit relationship handling
- [ ] Ownership resolution for units
- [ ] Update LeaseService for unit reference
- [ ] Integration tests

### Week 3: API & Bulk Import

- [ ] Unit API endpoints
- [ ] Update Property/Lease endpoints
- [ ] UnitImportProcessor
- [ ] Update existing import processors
- [ ] API tests

### Week 4: Frontend & Documentation

- [ ] Unit management UI
- [ ] Property detail with units
- [ ] Bulk import wizard updates
- [ ] API documentation
- [ ] End-to-end testing

---

## Success Criteria

1. **Multi-unit building**: Create building with 10 units, list units, verify counts
2. **Condo ownership**: Each unit has different owner, verify ownership lookup
3. **Mixed-use**: Building with retail + residential units, filter by type
4. **Single-unit property**: Villa without explicit units, lease whole property
5. **Bulk import**: Import building + 50 units from CSV
6. **Lease accuracy**: Lease specific unit, verify unit reference in lease
7. **Backward compatibility**: Existing properties work without changes

---

## Summary: Property Types Quick Reference

| Property Type | Typical is_multi_unit | Units Created | Ownership Model |
|---------------|----------------------|---------------|-----------------|
| `building` | true | Multiple apartments | single_owner or unit_ownership |
| `house` | false (usually) | None or 1-2 | single_owner |
| `villa` | false | None | single_owner |
| `commercial` | true | Multiple retail/office | single_owner |
| `office` | true | Multiple offices | single_owner |
| `warehouse` | false or true | None or multiple storage | single_owner |
| `retail` | false (usually) | None or multiple | single_owner |
| `land` | false | None | single_owner or co_ownership |

---

## References

- [Bulk Import Field Reference](./BULK_IMPORT_FIELD_REFERENCE.md) - **NEW in v2.3** - Comprehensive field tables for all import templates (mandatory, conditional, optional fields)
- [Bulk Import Refactoring Proposal](./bulk-import-refactoring-proposal.md) - Registry-based processor architecture
- [Property Import Flexible Address](./PROPERTY_IMPORT_FLEXIBLE_ADDRESS.md) - **Integrated in v2.2** - Cadastral, GPS, and descriptive address support
- [Lease Import Analysis](./LEASE_IMPORT_ANALYSIS.md) - Lease import requirements
- [Event-Driven Processing](./event-driven-processing.md) - NATS-based async import processing
- [Renter Template Fields Reference](../../implementation/refactoring/bulk-import/renters/TEMPLATE_FIELDS_REFERENCE.md) - Original renter field definitions (implementation)

---

**Next Steps**:
1. Review and approve this proposal
2. Create implementation tickets
3. Begin database migration
4. Coordinate with frontend team

**Approval Required From**:
- [ ] Tech Lead
- [ ] Product Owner
- [ ] Backend Team
- [ ] Frontend Team
