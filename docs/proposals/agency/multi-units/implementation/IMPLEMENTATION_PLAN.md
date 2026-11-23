# Multi-Unit Property & Event-Driven Improvements Implementation Plan

**Version**: 1.3
**Created**: 2025-12-28
**Updated**: 2026-01-02
**Based On**: AGGREGATE_BOUNDARY_ANALYSIS.md v1.6 (Sections 5-9, 13-15)
**Scope**: Units (as Aggregate Root), Maintenance, Event-Driven Approach, Lease Workflows, Bulk Import
**Deferred**: Sales Workflow, Manager Assignment Business Logic

---

## Executive Summary

This implementation plan addresses specific gaps between the proposed multi-unit property model (AGGREGATE_BOUNDARY_ANALYSIS.md) and the current MAAGI codebase. Through codebase exploration, we discovered that **the majority of the proposed domain model already exists**. This plan focuses on the actual gaps requiring implementation.

---

## 0. Architectural Decision: Lease-to-Rentable-Space Relationship

### 0.1 Problem Statement

The current implementation has leases tied to two different entities:
- `PropertyID` (always required) - links to the property
- `UnitID` (optional) - links to a specific unit for multi-unit properties

This creates inconsistency and complexity in:
- **Querying**: Need to check both `PropertyID` and `UnitID`
- **Business logic**: Conditional handling everywhere
- **Reporting**: Aggregations become complex
- **API design**: Different response structures based on property type

### 0.2 Alternative Approaches Considered

#### Option A: Current Implementation (Dual FK)

```
Lease.PropertyID → Property (always required)
Lease.UnitID     → Unit (optional, for multi-unit)
```

| Pros | Cons |
|------|------|
| Simple for single-family | Inconsistent FK relationships |
| No migration for existing data | Conditional logic in services |
| Direct property access | Complex queries |

#### Option B: Everything is a Unit (RECOMMENDED)

```
Property (1) ──→ (N) Unit ←── (1) Lease
```

**Concept**: Treat all rentable spaces uniformly. Single-family homes, villas, and land parcels get exactly one auto-created unit. Leases always reference a Unit.

| Pros | Cons |
|------|------|
| Single, consistent FK on lease | Auto-create unit for simple properties |
| Uniform queries | Migration needed for existing data |
| No conditional logic | Slight indirection for simple cases |
| Works for ALL property types | |

#### Option C: Rentable Space Abstraction

```
Lease.RentableSpaceID   → rentable_spaces table
Lease.RentableSpaceType → "property" or "unit"
```

| Pros | Cons |
|------|------|
| Clean polymorphism | Additional abstraction layer |
| Extensible | More complex joins |
| | Over-engineered for this use case |

### 0.3 Recommended Approach: Everything is a Unit

**Decision**: Implement Option B - "Everything is a Unit"

This approach provides the cleanest, most consistent model that handles ALL property types uniformly.

#### How Different Property Types Are Handled

| Property Type | IsMultiUnit | Units Created | Unit Type | Lease Links To |
|---------------|-------------|---------------|-----------|----------------|
| **Single-family villa** | `false` | 1 (auto) | `whole_property` | Unit |
| **Apartment building** | `true` | N (manual) | `apartment`, `studio`, etc. | Unit |
| **Condo building** | `true` | N (with owners) | `apartment`, `penthouse`, etc. | Unit |
| **Land parcel** | `false` | 1 (auto) | `land` | Unit |
| **Commercial building** | `true` | N (manual) | `retail`, `office`, `warehouse` | Unit |
| **Parking structure** | `true` | N (manual) | `parking` | Unit |
| **Mixed-use** | `true` | N (manual) | Various types | Unit |

#### Land and Special Property Types

The "Everything is a Unit" approach elegantly handles land and other non-traditional property types:

**Land Parcels**:
```
Property (Land)
  └── Unit (type: "land", number: "PARCEL-001" or property code)
        └── Lease (agricultural, parking lot, storage yard, etc.)
```

**Benefits for Land**:
- Land can be subdivided into multiple leasable parcels (units)
- Each parcel can have different lease terms
- Supports agricultural land with multiple tenant farmers
- Works for parking lots divided into spaces
- Handles storage yards with designated areas

**New Unit Types to Support**:
```go
const (
    // Existing types
    UnitTypeApartment  UnitType = "apartment"
    UnitTypeStudio     UnitType = "studio"
    // ...

    // New types for comprehensive coverage
    UnitTypeWholeProperty UnitType = "whole_property"  // For single-family, villas
    UnitTypeLand          UnitType = "land"            // For land parcels
    UnitTypeLandParcel    UnitType = "land_parcel"     // For subdivided land
    UnitTypeParkingSpace  UnitType = "parking_space"   // Individual parking spots
    UnitTypeStorageUnit   UnitType = "storage_unit"    // Storage facility units
    UnitTypeAgricultural  UnitType = "agricultural"    // Farm plots
)
```

### 0.4 Implementation: Auto-Unit Creation

When a property is created with `IsMultiUnit = false`, automatically create a single unit:

```go
// internal/modules/property/application/services/property_service.go

func (s *PropertyService) CreateProperty(ctx context.Context, req CreatePropertyRequest, tenantID, userID domain.ID) (*Property, error) {
    // ... create property ...

    // Auto-create unit for non-multi-unit properties
    if !property.IsMultiUnit {
        unitType := determineDefaultUnitType(property.PropertyType)
        unitNumber := property.PropertyCode // or "MAIN"

        unit, err := s.unitService.CreateUnit(ctx, CreateUnitRequest{
            PropertyID: property.ID,
            UnitNumber: unitNumber,
            UnitType:   unitType,
            Status:     UnitStatusAvailable,
            // Copy relevant characteristics from property
            TotalArea:  property.Characteristics.TotalArea,
            Bedrooms:   property.Characteristics.Bedrooms,
            Bathrooms:  property.Characteristics.Bathrooms,
        }, tenantID, userID)

        if err != nil {
            return nil, fmt.Errorf("failed to create default unit: %w", err)
        }

        property.Units = []Unit{*unit}
        property.TotalUnits = intPtr(1)
    }

    return property, nil
}

func determineDefaultUnitType(propertyType PropertyType) UnitType {
    switch propertyType {
    case PropertyTypeLand:
        return UnitTypeLand
    case PropertyTypeParking:
        return UnitTypeParkingSpace
    case PropertyTypeStorage:
        return UnitTypeStorageUnit
    case PropertyTypeAgricultural:
        return UnitTypeAgricultural
    default:
        return UnitTypeWholeProperty
    }
}
```

### 0.5 Lease Model Simplification

With "Everything is a Unit", the Lease model becomes simpler:

```go
// BEFORE (Current - Dual FK)
type Lease struct {
    PropertyID domain.ID  `json:"property_id" gorm:"type:uuid;not null;index"`
    UnitID     *domain.ID `json:"unit_id,omitempty" gorm:"type:uuid;index"`
    // ...
}

// AFTER (Simplified - Unit Only)
type Lease struct {
    UnitID   domain.ID  `json:"unit_id" gorm:"type:uuid;not null;index"`
    RenterID *domain.ID `json:"renter_id,omitempty" gorm:"type:uuid;index"`
    // PropertyID is derived via Unit.PropertyID when needed
    // ...
}
```

**Query Changes**:
```go
// BEFORE: Complex conditional queries
func (r *LeaseRepository) FindByProperty(ctx context.Context, propertyID domain.ID) ([]*Lease, error) {
    var leases []*Lease
    err := r.db.Where("property_id = ?", propertyID).
        Or("unit_id IN (SELECT id FROM property.units WHERE property_id = ?)", propertyID).
        Find(&leases).Error
    return leases, err
}

// AFTER: Simple, consistent queries
func (r *LeaseRepository) FindByProperty(ctx context.Context, propertyID domain.ID) ([]*Lease, error) {
    var leases []*Lease
    err := r.db.Joins("JOIN property.units ON units.id = leases.unit_id").
        Where("units.property_id = ?", propertyID).
        Find(&leases).Error
    return leases, err
}
```

### 0.6 Migration Strategy

#### Phase 1: Add New Unit Types
```sql
-- Add new unit types for comprehensive coverage
-- (UnitType is stored as varchar, no enum migration needed)
```

#### Phase 2: Create Missing Units for Existing Properties
```sql
-- Create auto-units for properties that don't have any units
INSERT INTO property.units (
    id, tenant_id, property_id, unit_number, unit_type, status,
    total_area, bedrooms, bathrooms, created_at, updated_at, created_by
)
SELECT
    gen_random_uuid(),
    p.tenant_id,
    p.id,
    COALESCE(p.property_code, 'MAIN'),
    CASE
        WHEN p.property_type = 'land' THEN 'land'
        WHEN p.property_type = 'parking' THEN 'parking_space'
        ELSE 'whole_property'
    END,
    'available',
    (p.characteristics->>'total_area')::decimal,
    (p.characteristics->>'bedrooms')::int,
    (p.characteristics->>'bathrooms')::int,
    NOW(),
    NOW(),
    p.created_by
FROM property.properties p
WHERE p.is_multi_unit = false
AND NOT EXISTS (
    SELECT 1 FROM property.units u WHERE u.property_id = p.id
);
```

#### Phase 3: Update Existing Leases
```sql
-- Update leases to reference units instead of properties directly
UPDATE rental.leases l
SET unit_id = (
    SELECT u.id FROM property.units u
    WHERE u.property_id = l.property_id
    LIMIT 1
)
WHERE l.unit_id IS NULL
AND EXISTS (
    SELECT 1 FROM property.units u WHERE u.property_id = l.property_id
);
```

#### Phase 4: Make UnitID Required (After Validation)
```sql
-- Only after confirming all leases have unit_id populated
ALTER TABLE rental.leases
ALTER COLUMN unit_id SET NOT NULL;

-- Optionally drop PropertyID from leases (or keep for denormalization)
-- ALTER TABLE rental.leases DROP COLUMN property_id;
```

### 0.7 API Impact

**Lease Creation API** (backward compatible):

```json
// Option 1: Specify unit directly (preferred)
POST /api/v1/rental/leases
{
  "unit_id": "uuid",
  "renter_id": "uuid",
  "monthly_rent": { "amount": 150000, "currency": "XOF" },
  ...
}

// Option 2: Specify property (system resolves to unit)
POST /api/v1/rental/leases
{
  "property_id": "uuid",  // System finds the single unit for this property
  "renter_id": "uuid",
  "monthly_rent": { "amount": 150000, "currency": "XOF" },
  ...
}
```

**Service Layer Resolution**:
```go
func (s *LeaseService) CreateLease(ctx context.Context, req CreateLeaseRequest, ...) (*Lease, error) {
    var unitID domain.ID

    if req.UnitID != nil && !req.UnitID.IsZero() {
        unitID = *req.UnitID
    } else if req.PropertyID != nil && !req.PropertyID.IsZero() {
        // Resolve property to its default unit
        units, err := s.unitRepo.FindByPropertyID(ctx, *req.PropertyID, tenantID)
        if err != nil || len(units) == 0 {
            return nil, errors.New("property has no units")
        }
        if len(units) > 1 {
            return nil, errors.New("multi-unit property requires explicit unit_id")
        }
        unitID = units[0].ID
    } else {
        return nil, errors.New("either unit_id or property_id is required")
    }

    // Create lease with resolved unitID
    lease, err := rentalDomain.NewLease(unitID, renterIDPtr, ...)
}
```

### 0.8 Decision Summary

| Aspect | Decision |
|--------|----------|
| **Approach** | Everything is a Unit |
| **Land support** | Yes, via `land` unit type |
| **Single-family support** | Yes, via auto-created `whole_property` unit |
| **Multi-unit support** | Yes, via manually created units |
| **Lease FK** | `unit_id` only (required) |
| **Backward compatibility** | Yes, via property-to-unit resolution |
| **Migration** | Phased, with data backfill |

---

## 1. Current Implementation Status

### 1.1 What Already Exists (No Changes Needed)

| Component | Status | Location |
|-----------|--------|----------|
| **Property.ManagerID** | Field exists | `internal/modules/property/domain/property.go` |
| **Property.IsMultiUnit** | Field exists | `internal/modules/property/domain/property.go` |
| **Property.OwnershipModel** | Field exists | `internal/modules/property/domain/property.go` |
| **Property.Units** | Relationship exists | `internal/modules/property/domain/property.go` |
| **Unit Domain Model** | Complete | `internal/modules/property/domain/unit.go` |
| **Unit Statuses** | All 7 statuses defined | available, rented, owner_occupied, maintenance, renovation, reserved, inactive |
| **Unit Types** | Full enumeration | apartment, studio, penthouse, loft, duplex, retail, office, warehouse, parking, storage, commercial |
| **Maintenance Module** | Comprehensive (815+ lines) | `internal/modules/maintenance/domain/maintenance_request.go` |
| **Maintenance Events** | 40+ event types | `internal/modules/maintenance/domain/events.go` |
| **Event Infrastructure** | Complete outbox/inbox pattern | `internal/shared/infrastructure/messaging/outbox/` |
| **Lease Domain Model** | Complete | `internal/modules/rental/domain/lease.go` |
| **LeaseParty Model** | M:M with roles | primary, co_renter, guarantor |

### 1.2 Gaps Requiring Implementation

| Gap | Priority | Effort | Source Section |
|-----|----------|--------|----------------|
| **Unit as Aggregate Root** | High | Medium | §5-6 |
| Unit Domain Events & Event Publishing | High | Medium | §13.10 |
| Bulk Units Creation Endpoint | High | Medium | §14.3 |
| UnitCreationService (Domain Service) | High | Low | §5 |
| Cross-Aggregate Coordination (Lease↔Unit) | High | Medium | §6-7 |
| Lease Draft Mode & LeaseParty Endpoints | High | Medium | §12.11 |
| Lease Validation Endpoint | Medium | Low | §12.11.3 |
| Renter Status Tracking | Medium | Medium | §12.9 |
| Maintenance Unit Linkage | High | Medium | §4 |
| PropertyWithUnitsImportProcessor | High | High | §15.4 |
| LeaseOnboardingImportProcessor | Medium | High | §13.4 |
| Cross-Aggregate Event Handlers | Medium | Medium | §13.6 |

---

## 2. Unit as Aggregate Root (Key Architectural Change)

### 2.1 Proposal Overview

The AGGREGATE_BOUNDARY_ANALYSIS.md proposes promoting **Unit from Entity to Aggregate Root**. This is the core architectural change that enables:

- Independent Unit lifecycle management
- Unit-specific domain events
- Cross-aggregate coordination via events
- Scalable multi-unit property operations

### 2.2 Current Implementation vs Proposed Model

| Aspect | Current Implementation | Proposed Model |
|--------|----------------------|----------------|
| **Unit Type** | Entity (child of Property) | **Aggregate Root** |
| **Event Publishing** | No domain events | Publishes lifecycle events |
| **Status Methods** | Basic setters exist | Guard methods with validation |
| **Cross-Aggregate** | Direct coupling | Event-driven coordination |
| **Creation** | Via Property service | Via dedicated UnitCreationService |

### 2.3 What Already Exists (Foundation)

The current Unit model at `internal/modules/property/domain/unit.go` already has:

```go
// Existing domain methods
func (u *Unit) MarkAsRented(updatedBy domain.ID) error
func (u *Unit) MarkAsAvailable(updatedBy domain.ID) error
func (u *Unit) MarkAsOwnerOccupied(updatedBy domain.ID) error
func (u *Unit) MarkUnderMaintenance(updatedBy domain.ID) error
func (u *Unit) IsAvailable() bool
func (u *Unit) IsRented() bool
func (u *Unit) SetOwner(ownerID domain.ID, updatedBy domain.ID)
func (u *Unit) Validate() error
```

### 2.4 Gaps to Implement

#### Gap 1: Promote Unit to AggregateRoot

**Current**: Unit is a plain struct
**Required**: Unit extends `domain.AggregateRoot` for event publishing

```go
// BEFORE
type Unit struct {
    ID        domain.ID `json:"id" gorm:"type:uuid;primary_key"`
    // ... fields
}

// AFTER
type Unit struct {
    domain.AggregateRoot  // Embeds ID, events collection, AddEvent() method
    // ... fields
}
```

#### Gap 2: Guard Methods with State Validation

**Current**: `MarkAsRented()` sets status without validation
**Required**: Validate state transitions before allowing them

```go
// PROPOSED: Add guard validation
func (u *Unit) MarkOccupied(leaseID domain.ID, updatedBy domain.ID) error {
    if u.Status != UnitStatusAvailable && u.Status != UnitStatusReserved {
        return fmt.Errorf("cannot mark unit as occupied: current status is %s", u.Status)
    }
    u.Status = UnitStatusRented
    u.UpdatedBy = &updatedBy
    u.UpdatedAt = time.Now()
    u.Version++
    u.AddEvent(NewUnitOccupiedEvent(u.ID, u.PropertyID, leaseID, updatedBy))
    return nil
}

func (u *Unit) Vacate(leaseID domain.ID, updatedBy domain.ID) error {
    if u.Status != UnitStatusRented {
        return fmt.Errorf("cannot vacate unit: current status is %s", u.Status)
    }
    u.Status = UnitStatusAvailable
    u.UpdatedBy = &updatedBy
    u.UpdatedAt = time.Now()
    u.Version++
    u.AddEvent(NewUnitVacatedEvent(u.ID, u.PropertyID, leaseID, updatedBy))
    return nil
}
```

#### Gap 3: UnitCreationService (Domain Service)

**Purpose**: Enforce cross-aggregate invariants at unit creation

```go
// internal/modules/property/domain/services/unit_creation_service.go
type UnitCreationService struct {
    unitRepo     UnitRepository
    propertyRepo PropertyRepository
}

func (s *UnitCreationService) CreateUnit(
    ctx context.Context,
    tenantID domain.ID,
    propertyID domain.ID,
    unitNumber string,
    unitType UnitType,
    createdBy domain.ID,
) (*Unit, error) {
    // 1. Verify property exists
    property, err := s.propertyRepo.FindByID(ctx, tenantID, propertyID)
    if err != nil {
        return nil, fmt.Errorf("property not found: %w", err)
    }

    // 2. Check unit number uniqueness within property
    exists, err := s.unitRepo.ExistsByPropertyAndNumber(ctx, tenantID, propertyID, unitNumber)
    if err != nil {
        return nil, err
    }
    if exists {
        return nil, fmt.Errorf("unit number %s already exists in property", unitNumber)
    }

    // 3. Create unit with event
    unit := NewUnit(tenantID, propertyID, unitNumber, unitType, createdBy)
    unit.AddEvent(NewUnitCreatedEvent(unit.ID, propertyID, unitNumber, unitType))

    return unit, nil
}
```

#### Gap 4: Cross-Aggregate Coordination (LeaseActivationService)

**Purpose**: Coordinate state changes across Lease and Unit aggregates

```go
// internal/modules/rental/domain/services/lease_activation_service.go
type LeaseActivationService struct {
    leaseRepo LeaseRepository
    unitRepo  UnitRepository
    eventBus  EventPublisher
}

func (s *LeaseActivationService) ActivateLease(
    ctx context.Context,
    leaseID domain.ID,
    activatedBy domain.ID,
    sendPortalInvite bool,
) error {
    // 1. Load lease
    lease, err := s.leaseRepo.FindByID(ctx, leaseID)
    if err != nil {
        return err
    }

    // 2. Load unit (if multi-unit property)
    if lease.UnitID != nil {
        unit, err := s.unitRepo.FindByID(ctx, *lease.UnitID)
        if err != nil {
            return err
        }

        // 3. Cross-aggregate coordination: mark unit occupied
        if err := unit.MarkOccupied(leaseID, activatedBy); err != nil {
            return fmt.Errorf("cannot activate lease: %w", err)
        }

        // Save unit (within same transaction)
        if err := s.unitRepo.Save(ctx, unit); err != nil {
            return err
        }
    }

    // 4. Activate lease
    if err := lease.Activate(activatedBy); err != nil {
        return err
    }

    // 5. Save lease
    if err := s.leaseRepo.Save(ctx, lease); err != nil {
        return err
    }

    // 6. Publish events (from both aggregates)
    // Events are collected in the aggregates and published via outbox

    return nil
}
```

### 2.5 Implementation Tasks

| Task | Priority | File |
|------|----------|------|
| Promote Unit to AggregateRoot | High | `unit.go` |
| Add guard methods with validation | High | `unit.go` |
| Add unit domain events | High | `unit_events.go` |
| Create UnitCreationService | High | `services/unit_creation_service.go` |
| Update LeaseActivationService | High | `services/lease_activation_service.go` |
| Configure NATS streams for unit events | Medium | `configs/events/` |
| Update unit repository to publish events | Medium | `unit_repository.go` |

---

## 3. Units Module Improvements

### 3.1 Gap: Bulk Units Creation Endpoint

**Current State**: Individual unit creation only
**Required**: Bulk creation with transaction support

**API Design** (from AGGREGATE_BOUNDARY_ANALYSIS.md):
```
POST /api/v1/properties/{property_id}/units
Content-Type: application/json

{
  "units": [
    {
      "unit_number": "A201",
      "unit_type": "penthouse",
      "floor": 2,
      "bedrooms": 3,
      "bathrooms": 2,
      "area": 180.5,
      "status": "available",
      "furnishing": "furnished"
    },
    {
      "unit_number": "A202",
      "unit_type": "apartment",
      "floor": 2,
      "bedrooms": 2,
      "bathrooms": 1,
      "area": 95.0,
      "status": "available",
      "furnishing": "unfurnished"
    }
  ]
}
```

**Implementation Tasks**:
1. Create `BulkCreateUnitsRequest` DTO
2. Add `CreateBulkUnits()` method to UnitService
3. Add bulk creation handler in unit_handler.go
4. Register route: `POST /api/v1/properties/:propertyId/units`
5. Update Property.TotalUnits after bulk creation
6. Emit `unit.created` events for each unit

### 3.2 Gap: Unit Domain Events

**Current State**: Verify if unit events are defined and published
**Required**: Events for unit lifecycle

**Events to Verify/Add**:
```go
// Unit lifecycle events
type UnitCreatedEvent struct {
    UnitID      string
    PropertyID  string
    UnitNumber  string
    UnitType    string
    Status      string
}

type UnitStatusChangedEvent struct {
    UnitID      string
    PropertyID  string
    OldStatus   string
    NewStatus   string
    Reason      string
}

type UnitUpdatedEvent struct {
    UnitID     string
    PropertyID string
    Changes    map[string]interface{}
}
```

**Implementation Tasks**:
1. Review `internal/modules/property/domain/events.go` for existing unit events
2. Add missing event types if needed
3. Ensure events are published in unit domain methods
4. Configure NATS streams for unit events

---

## 4. Maintenance Module Improvements

### 4.1 Gap: Unit Linkage for Multi-Unit Properties

**Current State**: Maintenance requests linked to Property only
**Required**: Optional linkage to specific Unit

**Schema Change**:
```sql
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS unit_id UUID REFERENCES property.units(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_unit_id
ON maintenance.maintenance_requests(unit_id);
```

**Domain Model Update**:
```go
// internal/modules/maintenance/domain/maintenance_request.go
type MaintenanceRequest struct {
    // ... existing fields
    UnitID *domain.ID `json:"unit_id,omitempty"`
    Unit   *Unit      `json:"-" gorm:"foreignKey:UnitID"`
}
```

**Implementation Tasks**:
1. Create migration for `unit_id` column
2. Update MaintenanceRequest domain model
3. Update repository queries to optionally filter by unit
4. Update API request/response DTOs
5. Update frontend MaintenanceRequestForm to select unit

### 4.2 Gap: Location Type Classification

**Current State**: Free-form location description
**Required**: Structured location type for cost allocation

**Domain Enhancement**:
```go
type MaintenanceLocationType string

const (
    LocationTypeUnit          MaintenanceLocationType = "unit"
    LocationTypeCommonArea    MaintenanceLocationType = "common_area"
    LocationTypeExterior      MaintenanceLocationType = "exterior"
    LocationTypeBuildingSystem MaintenanceLocationType = "building_system"
)
```

**Schema Change**:
```sql
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS location_type VARCHAR(50) DEFAULT 'unit';
```

### 4.3 Gap: Cost Allocation

**Current State**: All costs assumed to be owner responsibility
**Required**: Configurable cost allocation

**Domain Enhancement**:
```go
type CostAllocation string

const (
    CostAllocationOwner  CostAllocation = "owner"
    CostAllocationTenant CostAllocation = "tenant"
    CostAllocationShared CostAllocation = "shared"
    CostAllocationHOA    CostAllocation = "hoa"
)
```

**Schema Change**:
```sql
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS cost_allocation VARCHAR(50) DEFAULT 'owner';
```

**Implementation Tasks**:
1. Create migration for location_type and cost_allocation columns
2. Add domain types and validation
3. Update CreateMaintenanceRequest and UpdateMaintenanceRequest DTOs
4. Update repository and service layers
5. Update API handlers
6. Update frontend form with location type and cost allocation dropdowns

---

## 5. Lease Workflow Improvements (Section 12.11)

### 5.1 Lease Draft Mode Support

**Current State**: Lease requires renter_id at creation
**Required**: Support for draft leases without renters (for pre-marketing)

#### Dual Pathway Support

```
PATHWAY A: Renter First (Traditional - Current)
──────────────────────────────────────────────
  1. Create Renter Profile → 2. Verify Renter → 3. Create Lease with renter_id

PATHWAY B: Lease First (Draft Mode - NEW)
─────────────────────────────────────────
  1. Create Draft Lease (no renters) → 2. Find/Create Renter → 3. Attach LeaseParty → 4. Activate
```

#### Modified Create Lease Request

```json
POST /api/v1/rental/leases
{
  "property_id": "uuid (required)",
  "unit_id": "uuid (optional - for multi-unit)",
  "landlord_id": "uuid (required)",

  // NEW: parties array replaces single renter_id (can be empty for draft)
  "parties": [
    {
      "renter_id": "uuid",
      "role": "primary | co_renter | guarantor",
      "is_financially_responsible": true
    }
  ],

  // NEW: Explicit status for draft mode
  "status": "draft | pending",  // default: "draft" if no parties

  // DEPRECATED: Single renter (kept for backward compatibility)
  "renter_id": "uuid (optional)",

  "monthly_rent": { "amount": 150000, "currency": "XOF" },
  "security_deposit": { "amount": 300000, "currency": "XOF" },
  "start_date": "2025-01-01",
  "end_date": "2025-12-31"
}
```

### 5.2 LeaseParty Endpoints (NEW)

```
# Add party to lease (for draft leases)
POST /api/v1/rental/leases/:lease_id/parties
{
  "renter_id": "uuid (required)",
  "role": "primary | co_renter | guarantor (required)",
  "is_financially_responsible": true
}

# List parties on a lease
GET /api/v1/rental/leases/:lease_id/parties

# Remove party from lease (only for draft/pending leases)
DELETE /api/v1/rental/leases/:lease_id/parties/:party_id

# Update party role
PATCH /api/v1/rental/leases/:lease_id/parties/:party_id
{
  "role": "co_renter",
  "is_financially_responsible": false
}
```

### 5.3 Lease Validation Endpoint (NEW)

```
POST /api/v1/rental/leases/:lease_id/validate

Response (validation errors):
{
  "success": true,
  "data": {
    "is_valid": false,
    "can_activate": false,
    "errors": [
      { "code": "NO_PRIMARY_RENTER", "message": "Lease must have at least one primary renter" },
      { "code": "RENTER_NOT_VERIFIED", "message": "Renter John Doe is not verified" }
    ],
    "warnings": [
      { "code": "RENT_BELOW_MARKET", "message": "Monthly rent is 33% below market rate" }
    ]
  }
}
```

### 5.4 Lease Lifecycle State Machine

```
  ┌───────────┐
  │   DRAFT   │ ← CreateLease(parties: [])
  └─────┬─────┘
        │ AddParty(renter, role)
        ▼
  ┌───────────┐
  │  PENDING  │ ← At least one renter attached
  └─────┬─────┘
        │ ValidateLease() + SignLease()
        ▼
  ┌───────────┐
  │  SIGNED   │ ← Contract signed by all parties
  └─────┬─────┘
        │ ActivateLease() (marks unit as occupied)
        ▼
  ┌───────────┐
  │  ACTIVE   │ → Unit is occupied
  └─────┬─────┘
        │
        ├──► TERMINATED (early end)
        ├──► EXPIRED (natural end)
        └──► RENEWED (new lease)
```

### 5.5 Implementation Tasks

| Task | Priority | File |
|------|----------|------|
| Update CreateLeaseRequest to support parties array | High | `lease_service.go` |
| Add backward compatibility for renter_id | High | `lease_service.go` |
| Implement LeaseParty endpoints | High | `lease_handler.go` |
| Add lease validation endpoint | Medium | `lease_handler.go` |
| Update Lease.Activate() with validation | High | `lease.go` |
| Add LeasePartyAddedEvent, LeasePartyRemovedEvent | Medium | `events.go` |

---

## 6. Renter Lifecycle & Status Tracking (Section 12.9)

### 6.1 Existing Implementation Analysis

The current implementation uses a **dual-entity architecture** separating pre-lease prospects from post-approval renters:

#### Existing Entity Structure

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    EXISTING DUAL-ENTITY ARCHITECTURE                         │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │  PROSPECT ENTITY (rental.prospects)                                  │    │
│  │  ─────────────────────────────────                                   │    │
│  │  Purpose: Pre-lease lifecycle management                             │    │
│  │                                                                      │    │
│  │  ProspectStatus:                                                     │    │
│  │    prospect → applicant → in_vetting → approved → renter             │    │
│  │                                           ↓                          │    │
│  │                                       rejected                       │    │
│  │                                           ↓                          │    │
│  │                                     former_renter                    │    │
│  │                                                                      │    │
│  │  Key Fields:                                                         │    │
│  │    - Status, StatusHistory                                           │    │
│  │    - ApplicationSubmittedAt, VettingStartedAt, ApprovedAt            │    │
│  │    - RenterProfileID (link to converted renter)                      │    │
│  │    - ConsentCreditCheck, Documents, Employment                       │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                          │                                                   │
│                          │ ConvertToRenter() on approval                     │
│                          ▼                                                   │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │  RENTER ENTITY (rental.renters)                                      │    │
│  │  ──────────────────────────────                                      │    │
│  │  Purpose: Post-approval tenant management                            │    │
│  │                                                                      │    │
│  │  RenterStatus:                                                       │    │
│  │    active ←→ inactive ←→ suspended → blacklisted (terminal)          │    │
│  │       ↑          ↑           ↑                                       │    │
│  │       └──────────┴───────────┴──── former                            │    │
│  │                                                                      │    │
│  │  Additional Status Fields:                                           │    │
│  │    - VerificationStatus: pending, verified, rejected, incomplete     │    │
│  │    - InvitationStatus: none, pending, accepted, expired, cancelled   │    │
│  │    - IDVerificationStatus: pending, verified, rejected, expired      │    │
│  │                                                                      │    │
│  │  Key Fields:                                                         │    │
│  │    - ProspectID (link to originating prospect)                       │    │
│  │    - ConvertedFromProspect, ConversionDate                           │    │
│  │    - StatusHistory (audit trail)                                     │    │
│  │    - UserID (portal access link)                                     │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

#### Current Status Enums (Already Implemented)

**ProspectStatus** (`domain/prospect.go:87-95`):
```go
const (
    ProspectStatusProspect     ProspectStatus = "prospect"      // Initial interest
    ProspectStatusApplicant    ProspectStatus = "applicant"     // Formal application
    ProspectStatusInVetting    ProspectStatus = "in_vetting"    // Undergoing vetting
    ProspectStatusApproved     ProspectStatus = "approved"      // Passed vetting
    ProspectStatusRenter       ProspectStatus = "renter"        // Active lease holder
    ProspectStatusFormerRenter ProspectStatus = "former_renter" // Lease ended
    ProspectStatusRejected     ProspectStatus = "rejected"      // Failed vetting
)
```

**RenterStatus** (`domain/renter.go:209-218`):
```go
const (
    RenterStatusActive      RenterStatus = "active"      // Currently renting
    RenterStatusInactive    RenterStatus = "inactive"    // Not currently renting
    RenterStatusSuspended   RenterStatus = "suspended"   // Temporarily suspended
    RenterStatusBlacklisted RenterStatus = "blacklisted" // Permanently blocked
    RenterStatusFormer      RenterStatus = "former"      // Previously rented
)
```

### 6.2 Original Proposal vs Existing Implementation

The original AGGREGATE_BOUNDARY_ANALYSIS.md proposed adding a "prospect" status to RenterStatus:

| Original Proposal | Existing Implementation | Conflict |
|-------------------|------------------------|----------|
| `RenterStatusProspect = "prospect"` | **Prospect is a separate entity** | "prospect" already tracked in `rental.prospects` |
| `RenterStatusPrevious = "previous"` | `RenterStatusFormer = "former"` | Same concept, different name |
| Add `status` column to renters | **Column already exists** | Already has `status VARCHAR(50) DEFAULT 'active'` |

### 6.3 Comparison: Dual-Entity vs Single-Entity Approach

#### Option A: Keep Existing Dual-Entity Architecture (RECOMMENDED)

**Pros:**
| Benefit | Explanation |
|---------|-------------|
| **Separation of Concerns** | Prospect lifecycle (vetting, approval) is clearly separated from Renter lifecycle (leasing, payments) |
| **Complete Audit Trail** | ProspectID links back to originating prospect; full history preserved |
| **Multiple Renter Profiles** | One prospect can become multiple renters (different properties/agencies) |
| **Existing Investment** | Fully implemented with status transitions, events, history tracking |
| **Data Isolation** | PII handling differs: prospects may have less verified data |
| **Compliance** | GDPR: different retention rules for prospects vs tenants |
| **Vetting Workflow** | Rich vetting workflow with in_vetting status, document checks |

**Cons:**
| Drawback | Explanation |
|----------|-------------|
| **Complexity** | Two entities to manage instead of one |
| **Bulk Import** | Importing renters directly bypasses prospect workflow |
| **Direct Renter Creation** | Agency staff can create renters without prospect (auto-verified) |

#### Option B: Unified Single-Entity Approach (NOT RECOMMENDED)

**Pros:**
| Benefit | Explanation |
|---------|-------------|
| **Simpler Model** | Single entity tracks full lifecycle |
| **Easier Queries** | No joins needed to get full history |
| **Bulk Import Friendly** | Import directly to "prospect" status |

**Cons:**
| Drawback | Explanation |
|----------|-------------|
| **Significant Refactoring** | Would require migration of existing prospect data |
| **Lost Separation** | Vetting data mixed with rental data |
| **Breaking Changes** | All prospect APIs would need redesign |
| **Lost Flexibility** | Can't have prospect without renter intent |
| **Compliance Risk** | Different data retention requirements harder to enforce |

### 6.4 Recommendation: Enhance Existing Architecture

**Keep the dual-entity approach** but enhance event-driven synchronization:

#### Gap: Lease-Driven Renter Status Sync

Currently, renter status changes are manual. We should add automatic status sync based on lease events:

```go
// Event handler: Sync renter status when lease is activated
func (h *RenterStatusEventHandler) HandleLeaseActivated(ctx context.Context, event LeaseActivatedEvent) error {
    for _, renterID := range event.RenterIDs {
        renter, _ := h.renterRepo.GetByID(ctx, renterID)

        // Only update if not already active
        if renter.Status != RenterStatusActive {
            if err := renter.ChangeStatus(RenterStatusActive, event.ActivatedBy, "Lease activated"); err != nil {
                return err
            }
            h.renterRepo.Save(ctx, renter)
        }
    }
    return nil
}

// Event handler: Sync renter status when lease is terminated
func (h *RenterStatusEventHandler) HandleLeaseTerminated(ctx context.Context, event LeaseTerminatedEvent) error {
    for _, renterID := range event.RenterIDs {
        renter, _ := h.renterRepo.GetByID(ctx, renterID)

        // Check if renter has other active leases
        activeLeases, _ := h.leaseRepo.FindActiveByRenter(ctx, renterID)
        if len(activeLeases) == 0 {
            // No more active leases - mark as former
            if err := renter.ChangeStatus(RenterStatusFormer, event.TerminatedBy, "Last lease terminated"); err != nil {
                return err
            }
            h.renterRepo.Save(ctx, renter)
        }
    }
    return nil
}
```

#### Gap: Prospect Status Sync

Update prospect status when renter's lease ends:

```go
// Event handler: Sync prospect status when all leases terminated
func (h *ProspectStatusEventHandler) HandleRenterBecameFormer(ctx context.Context, event RenterStatusChangedEvent) error {
    if event.NewStatus != string(RenterStatusFormer) {
        return nil
    }

    renter, _ := h.renterRepo.GetByID(ctx, event.RenterID)
    if renter.ProspectID == nil {
        return nil // Renter created directly, no prospect
    }

    prospect, _ := h.prospectRepo.GetByID(ctx, *renter.ProspectID)
    if prospect.Status == ProspectStatusRenter {
        prospect.TransitionToFormerRenter()
        h.prospectRepo.Save(ctx, prospect)
    }
    return nil
}
```

### 6.5 Schema Enhancement: Last Lease Tracking

Add `last_lease_end_date` to support retention policies:

```sql
-- Migration: Add last_lease_end_date for retention tracking
ALTER TABLE rental.renters
ADD COLUMN IF NOT EXISTS last_lease_end_date TIMESTAMP NULL;

COMMENT ON COLUMN rental.renters.last_lease_end_date IS
  'Timestamp of most recent lease termination - used for retention policies';

-- Create index for retention queries
CREATE INDEX IF NOT EXISTS idx_renters_last_lease_end_date
ON rental.renters(last_lease_end_date)
WHERE status = 'former';
```

### 6.6 Orphan Prevention with Existing Architecture

| Scenario | Current Handling | Enhancement |
|----------|------------------|-------------|
| Prospect never converts | Prospect stays in `prospect` status | Add retention cleanup job |
| Renter created directly (no prospect) | `ProspectID = NULL` | Allowed for agency direct creation |
| Lease terminated | Manual status change | **Add event handler** to auto-set `former` |
| Multiple leases | No automatic tracking | **Add event handler** to track active lease count |
| Long-inactive renter | No automatic handling | Add `last_lease_end_date` + retention policy |
| Bulk import renters | Created as `active` | Import as `inactive` until lease attached |

### 6.7 Implementation Tasks (Revised)

| Task | Priority | File | Notes |
|------|----------|------|-------|
| Create RenterStatusEventHandler | High | `handlers/renter_status_event_handler.go` | Sync status on lease events |
| Create ProspectStatusEventHandler | Medium | `handlers/prospect_status_event_handler.go` | Sync prospect on renter changes |
| Add `last_lease_end_date` column | Medium | Migration | For retention tracking |
| Subscribe handlers to lease events | High | Bootstrap | `lease.activated`, `lease.terminated` |
| Update bulk import to set `inactive` | Low | Import processor | Changed from proposal's "prospect" |

### 6.8 Decision Summary

| Aspect | Original Proposal | Revised Recommendation |
|--------|-------------------|------------------------|
| "prospect" as RenterStatus | **Rejected** | Keep Prospect as separate entity |
| "previous" as RenterStatus | **Rejected** | Use existing `former` status |
| Add status column | **Not needed** | Column already exists |
| Event-driven sync | **Accepted** | Add handlers for lease events |
| `last_lease_end_date` | **Accepted** | Add for retention tracking |

---

## 7. Event-Driven Approach Improvements (Section 13)

### 7.1 Problem: Too Many API Calls

The synchronous approach requires 5-7 API calls per lease onboarding:

```
Client → POST /rental/renters → POST /rental/renters/:id/employment → POST /rental/renters/:id/verify
       → POST /rental/leases → POST /rental/leases/:id/sign → POST /rental/leases/:id/activate
```

**Two Solutions**:
1. **Event-Driven API** (for single operations via standard UI) - Server orchestrates via domain events
2. **Async Bulk Import** (for bulk operations via CSV) - Covered in Section 8

---

### 7.2 Solution: Event-Driven API Orchestration

Instead of requiring the client to make sequential API calls, the server publishes domain events and **event handlers orchestrate the workflow automatically**.

#### Approach: Orchestration Flags on API Endpoints

Add optional orchestration flags to existing endpoints:

```
POST /api/v1/rental/renters
{
  "first_name": "John",
  "last_name": "Doe",
  "email": "john@example.com",
  "phone": "+2250701234567",

  // Orchestration flags (NEW)
  "auto_verify": true,           // Automatically verify after creation
  "create_lease": {              // Optionally create lease in same request
    "property_id": "uuid",
    "unit_id": "uuid",
    "monthly_rent": { "amount": 150000, "currency": "XOF" },
    "start_date": "2025-01-01",
    "end_date": "2025-12-31",
    "auto_activate": true,       // Automatically activate lease
    "send_portal_invite": true   // Send portal invite on activation
  }
}
```

**Response**:
```json
{
  "success": true,
  "data": {
    "renter": {
      "id": "renter-uuid",
      "verification_status": "verified",  // Already verified
      "status": "active"                   // Already active (has lease)
    },
    "lease": {
      "id": "lease-uuid",
      "status": "active",                  // Already activated
      "unit": { "id": "unit-uuid", "status": "rented" }
    },
    "events_triggered": [
      "renter.created",
      "renter.verified",
      "lease.created",
      "unit.status_changed",
      "lease.activated",
      "renter.portal_invite_sent"
    ]
  }
}
```

#### Alternative: Separate Endpoints with Orchestration

For cleaner separation, use action endpoints with orchestration:

```
# Create renter with auto-verify
POST /api/v1/rental/renters
{
  "first_name": "John",
  "last_name": "Doe",
  "email": "john@example.com",
  "auto_verify": true
}
→ Events: renter.created, renter.verified

# Create and activate lease in one call
POST /api/v1/rental/leases
{
  "property_id": "uuid",
  "unit_id": "uuid",
  "parties": [{ "renter_id": "uuid", "role": "primary" }],
  "monthly_rent": { "amount": 150000, "currency": "XOF" },
  "start_date": "2025-01-01",
  "end_date": "2025-12-31",

  // Orchestration flags
  "auto_activate": true,        // Skip draft/pending, go straight to active
  "send_portal_invite": true    // Send invite to all parties on activation
}
→ Events: lease.created, unit.status_changed (reserved→rented),
          lease.activated, renter.portal_invite_sent
```

### 7.3 Event-Driven Orchestration Flow

```
┌─────────────────────────────────────────────────────────────────────────────┐
│     EVENT-DRIVEN API ORCHESTRATION (Single Operations via UI)                │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Option A: Combined Renter + Lease Creation (1 API call)                     │
│  ─────────────────────────────────────────────────────────                   │
│                                                                              │
│  Client                                                                      │
│    │                                                                         │
│    └──► POST /api/v1/rental/renters                                          │
│         { ..., auto_verify: true, create_lease: { auto_activate: true } }    │
│              │                                                               │
│              ▼                                                               │
│    ┌─────────────────────────────────────────────────────────────────┐      │
│    │              RenterService.CreateRenter()                        │      │
│    │                                                                  │      │
│    │  1. Create renter profile                                       │      │
│    │  2. renter.AddEvent(RenterCreatedEvent)                         │      │
│    │                                                                  │      │
│    │  3. if auto_verify:                                             │      │
│    │       renter.Verify()                                           │      │
│    │       renter.AddEvent(RenterVerifiedEvent)                      │      │
│    │                                                                  │      │
│    │  4. if create_lease:                                            │      │
│    │       lease = LeaseService.CreateLease(create_lease)            │      │
│    │       lease.AddEvent(LeaseCreatedEvent)                         │      │
│    │                                                                  │      │
│    │       if auto_activate && lease.CanActivate():                  │      │
│    │         unit.MarkOccupied(leaseID)                              │      │
│    │         unit.AddEvent(UnitStatusChangedEvent)                   │      │
│    │         lease.Activate()                                        │      │
│    │         lease.AddEvent(LeaseActivatedEvent)                     │      │
│    │                                                                  │      │
│    │  5. Save all aggregates (single transaction)                    │      │
│    │  6. Events written to outbox (transactional)                    │      │
│    │  7. Return response immediately                                 │      │
│    └─────────────────────────────────────────────────────────────────┘      │
│              │                                                               │
│    Response: HTTP 201 Created                                                │
│    { renter: {...}, lease: {...}, events_triggered: [...] }                  │
│              │                                                               │
│              ▼ (Async - PostgreSQL LISTEN/NOTIFY)                            │
│                                                                              │
│    ┌─────────────────────────────────────────────────────────────────┐      │
│    │    messaging.event_outbox                                        │      │
│    │    ─────────────────────────                                     │      │
│    │    Events queued:                                                │      │
│    │      1. renter.created                                          │      │
│    │      2. renter.verified                                         │      │
│    │      3. lease.created                                           │      │
│    │      4. unit.status_changed                                     │      │
│    │      5. lease.activated                                         │      │
│    └─────────────────────────────────────────────────────────────────┘      │
│              │                                                               │
│              │ pg_notify → OutboxListener → NATS JetStream                   │
│              ▼                                                               │
│    ┌─────────────────────────────────────────────────────────────────┐      │
│    │    Event Handlers (Async, via Inbox Pattern)                     │      │
│    │                                                                  │      │
│    │  lease.activated:                                               │      │
│    │    → RenterStatusHandler: renter.status = "active"              │      │
│    │    → RentScheduleHandler: generate rent schedule                │      │
│    │    → LedgerHandler: open rent ledger                            │      │
│    │    → PortalInviteHandler: send portal invite (if enabled)       │      │
│    │    → NotificationHandler: notify owner                          │      │
│    │                                                                  │      │
│    │  unit.status_changed:                                           │      │
│    │    → PropertyMetricsHandler: update occupancy stats             │      │
│    │                                                                  │      │
│    └─────────────────────────────────────────────────────────────────┘      │
│                                                                              │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  Option B: Sequential API Calls with Event Orchestration (2 API calls)       │
│  ────────────────────────────────────────────────────────────────────        │
│                                                                              │
│  Client                                                                      │
│    │                                                                         │
│    ├──► POST /api/v1/rental/renters { ..., auto_verify: true }               │
│    │         → renter.created, renter.verified                               │
│    │         → Response: { renter: { id, status: "verified" } }              │
│    │                                                                         │
│    └──► POST /api/v1/rental/leases { ..., auto_activate: true }              │
│              → lease.created, unit.status_changed, lease.activated           │
│              → Handlers: RentSchedule, Ledger, PortalInvite, Notification    │
│              → Response: { lease: { id, status: "active" } }                 │
│                                                                              │
│  Total: 2 API calls (down from 5-7)                                          │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 7.4 API Call Comparison

| Workflow | Current Approach | Event-Driven API | Reduction |
|----------|------------------|------------------|-----------|
| Single renter + lease | 5-7 API calls | **1-2 API calls** | 70-85% |
| With verification | 6-8 API calls | **1-2 API calls** | 75-87% |
| With portal invite | 7-9 API calls | **1-2 API calls** | 78-88% |

### 7.5 Orchestration Flags Summary

| Endpoint | Flag | Effect |
|----------|------|--------|
| `POST /rental/renters` | `auto_verify: true` | Verify renter immediately, emit `renter.verified` |
| `POST /rental/renters` | `create_lease: {...}` | Create lease in same transaction |
| `POST /rental/leases` | `auto_activate: true` | Activate immediately (if valid), emit `lease.activated` |
| `POST /rental/leases` | `send_portal_invite: true` | Send invite on activation, emit `renter.portal_invite_sent` |
| `POST /rental/leases/:id/activate` | `send_portal_invite: true` | Send invite to all parties |

### 7.6 Implementation: Service Layer Changes

```go
// File: internal/modules/rental/application/services/renter_service.go

type CreateRenterRequest struct {
    // ... existing fields

    // Orchestration flags
    AutoVerify  bool                `json:"auto_verify"`
    CreateLease *CreateLeaseRequest `json:"create_lease,omitempty"`
}

func (s *RenterService) CreateRenter(ctx context.Context, req CreateRenterRequest, tenantID, userID domain.ID) (*CreateRenterResponse, error) {
    // Start transaction
    tx := s.db.Begin()
    defer tx.Rollback()

    // 1. Create renter
    renter := domain.NewRenter(req.FirstName, req.LastName, req.Email, ...)
    renter.AddEvent(NewRenterCreatedEvent(renter))

    // 2. Auto-verify if requested
    if req.AutoVerify {
        if err := renter.Verify(userID); err != nil {
            return nil, err
        }
        renter.AddEvent(NewRenterVerifiedEvent(renter, userID))
    }

    // 3. Save renter
    if err := s.renterRepo.Save(ctx, tx, renter); err != nil {
        return nil, err
    }

    var lease *domain.Lease

    // 4. Create lease if requested
    if req.CreateLease != nil {
        req.CreateLease.Parties = []LeasePartyRequest{{
            RenterID: renter.ID,
            Role:     "primary",
        }}

        lease, err = s.leaseService.CreateLeaseInTx(ctx, tx, *req.CreateLease, tenantID, userID)
        if err != nil {
            return nil, err
        }
    }

    // 5. Publish events via outbox (transactional)
    for _, event := range renter.Events() {
        s.outbox.QueueEvent(ctx, tx, event)
    }
    if lease != nil {
        for _, event := range lease.Events() {
            s.outbox.QueueEvent(ctx, tx, event)
        }
    }

    // 6. Commit transaction
    if err := tx.Commit().Error; err != nil {
        return nil, err
    }

    return &CreateRenterResponse{
        Renter:          renter,
        Lease:           lease,
        EventsTriggered: collectEventTypes(renter, lease),
    }, nil
}
```

```go
// File: internal/modules/rental/application/services/lease_service.go

type CreateLeaseRequest struct {
    // ... existing fields

    // Orchestration flags
    AutoActivate      bool `json:"auto_activate"`
    SendPortalInvite  bool `json:"send_portal_invite"`
}

func (s *LeaseService) CreateLease(ctx context.Context, req CreateLeaseRequest, tenantID, userID domain.ID) (*Lease, error) {
    tx := s.db.Begin()
    defer tx.Rollback()

    // 1. Create lease
    lease := domain.NewLease(req.PropertyID, req.UnitID, ...)
    for _, party := range req.Parties {
        lease.AddParty(party.RenterID, party.Role)
    }
    lease.AddEvent(NewLeaseCreatedEvent(lease))

    // 2. Handle unit reservation (for multi-unit)
    if req.UnitID != nil {
        unit, _ := s.unitRepo.FindByID(ctx, *req.UnitID)
        if err := unit.Reserve(lease.ID, userID); err != nil {
            return nil, err
        }
        unit.AddEvent(NewUnitStatusChangedEvent(unit, "available", "reserved", lease.ID))
        s.unitRepo.Save(ctx, tx, unit)
    }

    // 3. Auto-activate if requested and valid
    if req.AutoActivate {
        if err := lease.Validate(); err != nil {
            return nil, fmt.Errorf("cannot auto-activate: %w", err)
        }

        // Mark unit as occupied
        if req.UnitID != nil {
            unit, _ := s.unitRepo.FindByID(ctx, *req.UnitID)
            unit.MarkOccupied(lease.ID, userID)
            unit.AddEvent(NewUnitStatusChangedEvent(unit, "reserved", "rented", lease.ID))
            s.unitRepo.Save(ctx, tx, unit)
        }

        lease.Activate(userID)
        lease.AddEvent(NewLeaseActivatedEvent(lease, req.SendPortalInvite))
    }

    // 4. Save and publish events
    s.leaseRepo.Save(ctx, tx, lease)
    for _, event := range lease.Events() {
        s.outbox.QueueEvent(ctx, tx, event)
    }

    tx.Commit()
    return lease, nil
}
```

### 7.7 Existing Infrastructure (Already Implemented)

| Component | Location | Purpose |
|-----------|----------|---------|
| **Outbox Pattern** | `internal/shared/infrastructure/messaging/outbox/` | Transactional event publishing |
| **Inbox Pattern** | `internal/shared/infrastructure/messaging/inbox/` | Idempotent event processing |
| **Async Import** | `internal/modules/import/` | Async job processing with progress tracking |
| **NATS JetStream** | `internal/shared/infrastructure/events/` | Durable event streaming |

### 7.8 Domain Events Analysis

#### Events Already Implemented (rental/domain/events.go)

| Event | Event Name | Status | Notes |
|-------|------------|--------|-------|
| `LeaseCreatedEvent` | `rental.lease.created` | **EXISTS** | Missing `UnitID` - needs enhancement |
| `LeaseActivatedEvent` | `rental.lease.activated` | **EXISTS** | Missing `UnitID`, `RenterIDs` - needs enhancement |
| `LeaseSignedEvent` | `rental.lease.signed` | **EXISTS** | No changes needed |
| `LeaseTerminatedEvent` | `rental.lease.terminated` | **EXISTS** | Missing `RenterIDs` - needs enhancement |
| `LeaseRenewedEvent` | `rental.lease.renewed` | **EXISTS** | No changes needed |
| `RenterActivatedEvent` | `rental.renter.activated` | **EXISTS** | For prospect→renter conversion |
| `ProspectCreatedEvent` | `rental.prospect.created` | **EXISTS** | No changes needed |
| `ProspectApprovedEvent` | `rental.prospect.approved` | **EXISTS** | No changes needed |
| `PropertyStatusChangedEvent` | `rental.property.status_changed` | **EXISTS** | No changes needed |

#### Events Already Implemented (property/domain/events.go)

| Event | Event Name | Status | Notes |
|-------|------------|--------|-------|
| `PropertyRegisteredEvent` | `property.registered` | **EXISTS** | No changes needed |
| `PropertyStatusChangedEvent` | `property.status_changed` | **EXISTS** | No changes needed |

#### Events Requiring Enhancement

```go
// File: internal/modules/rental/domain/events.go

// ENHANCE: Add UnitID for multi-unit support
type LeaseCreatedEvent struct {
    LeaseID     domain.ID    `json:"lease_id"`
    PropertyID  domain.ID    `json:"property_id"`
    TenantID    domain.ID    `json:"tenant_id"`
    RenterID    domain.ID    `json:"renter_id"`
    LandlordID  domain.ID    `json:"landlord_id"`
    UnitID      *domain.ID   `json:"unit_id,omitempty"`      // NEW: for multi-unit
    Parties     []LeaseParty `json:"parties,omitempty"`      // NEW: for multi-party leases
    StartDate   time.Time    `json:"start_date"`
    EndDate     time.Time    `json:"end_date"`
    MonthlyRent domain.Money `json:"monthly_rent"`
    CreatedBy   domain.ID    `json:"created_by"`
    CreatedAt   time.Time    `json:"created_at"`
}

// ENHANCE: Add UnitID and RenterIDs for cross-aggregate coordination
type LeaseActivatedEvent struct {
    LeaseID         domain.ID   `json:"lease_id"`
    PropertyID      domain.ID   `json:"property_id"`
    TenantID        domain.ID   `json:"tenant_id"`
    UnitID          *domain.ID  `json:"unit_id,omitempty"`      // NEW: for unit status sync
    RenterIDs       []domain.ID `json:"renter_ids"`             // NEW: for renter status sync
    SendPortalInvite bool       `json:"send_portal_invite"`     // NEW: for portal invite handler
    ActivatedBy     domain.ID   `json:"activated_by"`
    ActivatedAt     time.Time   `json:"activated_at"`
}

// ENHANCE: Add RenterIDs for renter status sync
type LeaseTerminatedEvent struct {
    LeaseID           domain.ID   `json:"lease_id"`
    PropertyID        domain.ID   `json:"property_id"`
    TenantID          domain.ID   `json:"tenant_id"`
    UnitID            *domain.ID  `json:"unit_id,omitempty"`    // NEW: for unit status sync
    RenterIDs         []domain.ID `json:"renter_ids"`           // NEW: for renter status sync
    TerminationReason string      `json:"termination_reason"`
    TerminationDate   time.Time   `json:"termination_date"`
    TerminatedBy      domain.ID   `json:"terminated_by"`
    TerminatedAt      time.Time   `json:"terminated_at"`
}
```

#### Events to Create (New)

```go
// File: internal/modules/rental/domain/events.go

// NEW: For direct renter creation (not via prospect conversion)
type RenterCreatedEvent struct {
    RenterID    domain.ID `json:"renter_id"`
    TenantID    domain.ID `json:"tenant_id"`
    RenterType  string    `json:"renter_type"`  // individual, company
    Email       string    `json:"email"`
    DisplayName string    `json:"display_name"`
    CreatedBy   domain.ID `json:"created_by"`
    CreatedAt   time.Time `json:"created_at"`
}

// NEW: For tracking verification status changes
type RenterVerifiedEvent struct {
    RenterID   domain.ID `json:"renter_id"`
    TenantID   domain.ID `json:"tenant_id"`
    VerifiedBy domain.ID `json:"verified_by"`
    VerifiedAt time.Time `json:"verified_at"`
}

// NEW: For tracking renter status changes (active, former, etc.)
type RenterStatusChangedEvent struct {
    RenterID  domain.ID `json:"renter_id"`
    TenantID  domain.ID `json:"tenant_id"`
    OldStatus string    `json:"old_status"`
    NewStatus string    `json:"new_status"`
    Reason    string    `json:"reason"`
    ChangedBy domain.ID `json:"changed_by"`
    ChangedAt time.Time `json:"changed_at"`
}

// NEW: For LeaseParty workflow
type LeasePartyAddedEvent struct {
    LeaseID   domain.ID `json:"lease_id"`
    TenantID  domain.ID `json:"tenant_id"`
    PartyID   domain.ID `json:"party_id"`
    RenterID  domain.ID `json:"renter_id"`
    Role      string    `json:"role"`  // primary, co_renter, guarantor
    AddedBy   domain.ID `json:"added_by"`
    AddedAt   time.Time `json:"added_at"`
}

// NEW: For LeaseParty workflow
type LeasePartyRemovedEvent struct {
    LeaseID   domain.ID `json:"lease_id"`
    TenantID  domain.ID `json:"tenant_id"`
    PartyID   domain.ID `json:"party_id"`
    RenterID  domain.ID `json:"renter_id"`
    RemovedBy domain.ID `json:"removed_by"`
    RemovedAt time.Time `json:"removed_at"`
}
```

```go
// File: internal/modules/property/domain/unit_events.go (NEW FILE)

// NEW: For unit creation tracking
type UnitCreatedEvent struct {
    UnitID     domain.ID `json:"unit_id"`
    PropertyID domain.ID `json:"property_id"`
    TenantID   domain.ID `json:"tenant_id"`
    UnitNumber string    `json:"unit_number"`
    UnitType   string    `json:"unit_type"`
    Status     string    `json:"status"`
    CreatedBy  domain.ID `json:"created_by"`
    CreatedAt  time.Time `json:"created_at"`
}

// NEW: For lease activation → unit occupied
type UnitOccupiedEvent struct {
    UnitID     domain.ID `json:"unit_id"`
    PropertyID domain.ID `json:"property_id"`
    TenantID   domain.ID `json:"tenant_id"`
    LeaseID    domain.ID `json:"lease_id"`
    OccupiedBy domain.ID `json:"occupied_by"`  // User who triggered
    OccupiedAt time.Time `json:"occupied_at"`
}

// NEW: For lease termination → unit available
type UnitVacatedEvent struct {
    UnitID     domain.ID `json:"unit_id"`
    PropertyID domain.ID `json:"property_id"`
    TenantID   domain.ID `json:"tenant_id"`
    LeaseID    domain.ID `json:"lease_id"`
    VacatedBy  domain.ID `json:"vacated_by"`
    VacatedAt  time.Time `json:"vacated_at"`
}

// NEW: For any unit status change
type UnitStatusChangedEvent struct {
    UnitID     domain.ID  `json:"unit_id"`
    PropertyID domain.ID  `json:"property_id"`
    TenantID   domain.ID  `json:"tenant_id"`
    OldStatus  string     `json:"old_status"`
    NewStatus  string     `json:"new_status"`
    LeaseID    *domain.ID `json:"lease_id,omitempty"`  // If status change is lease-related
    Reason     string     `json:"reason"`
    ChangedBy  domain.ID  `json:"changed_by"`
    ChangedAt  time.Time  `json:"changed_at"`
}
```

#### Events Summary

| Category | Event | Status | Action |
|----------|-------|--------|--------|
| **Lease** | LeaseCreatedEvent | EXISTS | Enhance: add `UnitID`, `Parties` |
| **Lease** | LeaseActivatedEvent | EXISTS | Enhance: add `UnitID`, `RenterIDs`, `SendPortalInvite` |
| **Lease** | LeaseTerminatedEvent | EXISTS | Enhance: add `UnitID`, `RenterIDs` |
| **Lease** | LeasePartyAddedEvent | NEW | Create |
| **Lease** | LeasePartyRemovedEvent | NEW | Create |
| **Renter** | RenterActivatedEvent | EXISTS | No changes (prospect→renter) |
| **Renter** | RenterCreatedEvent | NEW | Create (direct renter creation) |
| **Renter** | RenterVerifiedEvent | NEW | Create |
| **Renter** | RenterStatusChangedEvent | NEW | Create |
| **Unit** | UnitCreatedEvent | NEW | Create (new file) |
| **Unit** | UnitOccupiedEvent | NEW | Create |
| **Unit** | UnitVacatedEvent | NEW | Create |
| **Unit** | UnitStatusChangedEvent | NEW | Create |

### 7.9 Cross-Aggregate Event Handlers

| Event | Handler | Action |
|-------|---------|--------|
| `rental.lease.activated` | UnitStatusHandler | Update unit status to `rented` |
| `rental.lease.activated` | RenterStatusHandler | Update renter status to `active` |
| `rental.lease.activated` | PortalInviteHandler | Send portal invitation (if `SendPortalInvite=true`) |
| `rental.lease.terminated` | UnitStatusHandler | Update unit status to `available` |
| `rental.lease.terminated` | RenterStatusHandler | Update renter status to `former` (if no other active leases) |
| `rental.lease.terminated` | ProspectStatusHandler | Update prospect status to `former_renter` |
| `rental.lease.created` | DocumentGenerationHandler | Generate draft lease document |
| `property.unit.created` | PropertyStatsHandler | Update property.total_units counter |
| `property.unit.status_changed` | PropertyMetricsHandler | Update property vacancy metrics |
| `rental.renter.status_changed` | AuditHandler | Log status change for compliance |
| `maintenance.request.created` | NotificationHandler | Notify property manager |

### 7.10 Event Handler Implementation Pattern

```go
// File: internal/modules/property/application/handlers/unit_status_event_handler.go

type UnitStatusEventHandler struct {
    inboxStore  *inbox.InboxStore
    unitRepo    UnitRepository
    logger      domain.Logger
}

func (h *UnitStatusEventHandler) HandleLeaseActivated(ctx context.Context, msg *nats.Msg) error {
    var event LeaseActivatedEvent
    if err := json.Unmarshal(msg.Data, &event); err != nil {
        return err
    }

    // Inbox pattern: idempotent processing
    return h.inboxStore.ProcessIdempotent(
        ctx,
        event.TenantID.String(),
        msg.Header.Get("Nats-Msg-Id"),
        "UnitStatusEventHandler",
        "rental.lease.activated",
        msg.Data,
        func(ctx context.Context) error {
            if event.UnitID == nil {
                return nil // Single-unit property, no unit to update
            }

            unit, err := h.unitRepo.FindByID(ctx, *event.UnitID)
            if err != nil {
                return err
            }

            if err := unit.MarkOccupied(event.LeaseID, domain.ID{}); err != nil {
                return err
            }

            return h.unitRepo.Save(ctx, unit)
        },
    )
}
```

### 7.11 Complete Event Flow Summary

```
VILLA (Single-Unit):
  POST /owners           → owner.created
  POST /properties       → property.created
  POST /rental/renters   → renter.created, renter.verified
  POST /rental/leases    → lease.created
  POST /leases/:id/activate → lease.activated, property.status_changed, renter.portal_invite_sent

MULTI-UNIT (Apartment):
  POST /owners           → owner.created
  POST /properties       → property.created
  POST /properties/:id/units → unit.created (×N)
  POST /rental/renters   → renter.created, renter.verified
  POST /rental/leases    → lease.created, unit.status_changed (reserved)
  POST /leases/:id/activate → lease.activated, unit.status_changed (rented), renter.portal_invite_sent
```

### 7.12 Implementation Tasks

| Task | Priority | File |
|------|----------|------|
| Add domain events to rental module | High | `events.go` |
| Add domain events to property module | High | `unit_events.go` |
| Create UnitStatusEventHandler | High | `handlers/unit_status_event_handler.go` |
| Create RenterStatusEventHandler | Medium | `handlers/renter_status_event_handler.go` |
| Create PortalInviteEventHandler | Medium | `handlers/portal_invite_handler.go` |
| Subscribe handlers to NATS streams | High | Bootstrap |
| Configure event streams in event_streams.json | Medium | `configs/events/` |

---

## 8. Bulk Import Workflows (Section 15)

### 8.1 Import Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────────┐
│                         AVAILABLE IMPORT TYPES                           │
├───────────────┬──────────────────────────────────────────────────────────┤
│ Entity Type   │ Description                                              │
├───────────────┼──────────────────────────────────────────────────────────┤
│ owner         │ Property owners (individuals, companies, trusts)         │
│ property      │ Single-unit properties (villas, houses)                  │
│ property_with_units │ Multi-unit properties with units (apartments)      │
│ renter        │ Renter profiles (individuals, companies)                 │
│ lease         │ Lease agreements (links property/unit to renter)         │
│ lease_onboarding │ Combined renter + lease creation (NEW)                │
└───────────────┴──────────────────────────────────────────────────────────┘

RECOMMENDED IMPORT ORDER:
  Owners → Properties → Units (if multi) → Renters → Leases

OR combined import:
  Owners → property_with_units → lease_onboarding
```

### 8.2 PropertyWithUnitsImportProcessor (NEW)

**Purpose**: Import multi-unit properties with all their units in a single CSV

#### CSV Template

```csv
property_title,property_type,owner_id,property_street,property_city,property_country,unit_number,unit_type,floor_number,bedrooms,bathrooms,total_area,market_rent_amount,unit_status
Résidence Les Palmiers,apartment,550e8400-...,Avenue Houphouët-Boigny,Abidjan,CI,A101,apartment,1,2,1,75,200000,available
Résidence Les Palmiers,apartment,550e8400-...,Avenue Houphouët-Boigny,Abidjan,CI,A102,apartment,1,3,2,95,280000,available
Résidence Les Palmiers,apartment,550e8400-...,Avenue Houphouët-Boigny,Abidjan,CI,A201,penthouse,2,4,3,150,450000,available
Immeuble Cocody,apartment,660e8400-...,Rue des Fleurs 10,Abidjan,CI,B101,studio,1,0,1,35,120000,available
```

**Key Points**:
- Each row = one unit
- Properties grouped by `property_title` + `property_street` + `property_city`
- First occurrence creates the property record
- Subsequent rows with same property add units

#### Implementation

```go
// File: internal/modules/import/infrastructure/processors/property_with_units_import_processor.go

type PropertyWithUnitsImportProcessor struct {
    propertyService *PropertyService
    unitService     *UnitService
    outboxStore     *outbox.OutboxStore
    logger          domain.Logger
}

func (p *PropertyWithUnitsImportProcessor) ProcessBatch(
    ctx context.Context,
    records []map[string]string,
    tenantID, userID domain.ID,
) (*importDomain.BatchResult, error) {
    // Group rows by property key
    propertyGroups := p.groupByProperty(records)

    for propertyKey, rows := range propertyGroups {
        // 1. Create property from first row
        property, err := p.createProperty(ctx, rows[0], tenantID, userID)
        if err != nil {
            continue // Log error, continue with next property
        }

        // 2. Create units for all rows
        units := make([]CreateUnitRequest, len(rows))
        for i, row := range rows {
            units[i] = p.rowToUnitRequest(row)
        }

        // 3. Bulk create units
        if _, err := p.unitService.CreateBulkUnits(ctx, property.ID, units, tenantID, userID); err != nil {
            continue
        }

        // 4. Queue events via outbox
        p.queuePropertyCreatedEvent(ctx, property, tenantID)
        for _, unit := range units {
            p.queueUnitCreatedEvent(ctx, unit, property.ID, tenantID)
        }
    }

    return result, nil
}
```

### 8.3 LeaseOnboardingImportProcessor (NEW)

**Purpose**: Create renters and leases in a single import, reducing API calls by 85-99%

#### API Call Comparison

| Workflow | Synchronous Approach | Async Import | Reduction |
|----------|---------------------|--------------|-----------|
| Single renter + lease | 5-7 API calls | **1 API call** | 85% |
| 10 renters + leases | 50-70 API calls | **1 API call** | 98% |
| 100 renters + leases | 500-700 API calls | **1 API call** | 99%+ |

#### CSV Template

```csv
renter_type,first_name,last_name,company_name,email,phone,property_code,unit_number,monthly_rent,currency,security_deposit,start_date,end_date,auto_verify,send_invite,party_role
individual,John,Doe,,john@example.com,+2250701234567,PROP-001,A101,150000,XOF,300000,2025-01-01,2025-12-31,true,true,primary
individual,Jane,Doe,,jane@example.com,+2250701234568,PROP-001,A101,150000,XOF,300000,2025-01-01,2025-12-31,true,true,co_renter
company,,,"ACME Corp",contact@acme.com,+2250707654321,PROP-002,,500000,XOF,1000000,2025-02-01,2026-01-31,false,false,primary
```

#### Workflow

```
CSV Row →
  1. Resolve/Create Property (by property_code)
  2. Resolve/Create Unit (if multi-unit, by unit_number)
  3. Resolve/Create Renter (by email)
  4. Auto-verify renter (if auto_verify=true)
  5. Create Lease (draft or pending based on parties)
  6. Attach LeaseParty (with role)
  7. Activate Lease (if all renters verified)
  8. Send Portal Invite (if send_invite=true, on activation)
```

#### Implementation Tasks

| Task | Priority | File |
|------|----------|------|
| Create PropertyWithUnitsImportProcessor | High | `processors/` |
| Create LeaseOnboardingImportProcessor | High | `processors/` |
| Implement resolve-or-create for each entity | High | Within processors |
| Add CSV templates to frontend | Medium | `src/assets/templates/` |
| Register processors in bootstrap | High | `import.go` |
| Write processor tests | High | `*_test.go` |

### 8.4 Implementation Checklist (Section 13.13)

- [ ] Create `PropertyWithUnitsImportProcessor` following existing processor pattern
- [ ] Create `LeaseOnboardingImportProcessor` following existing processor pattern
- [ ] Register processors in `cmd/api/bootstrap/modules/import.go`
- [ ] Add domain events to `internal/modules/rental/domain/events.go`
- [ ] Create event handlers in `internal/modules/rental/application/handlers/`
- [ ] Subscribe handlers in bootstrap (NATS consumers)
- [ ] Add CSV templates to frontend `src/assets/templates/`
- [ ] Update frontend import component to support new entity types

---

## 9. Deferred Items

### 9.1 Deferred: Sales Workflow

The following items from AGGREGATE_BOUNDARY_ANALYSIS.md are **deferred to future implementation**:

- Sales pipeline domain model
- Lead management
- Viewing scheduling
- Application processing
- Sales-specific events and handlers
- Sales import processors

**Reason**: Sales workflow represents a distinct bounded context that should be implemented as a separate module with dedicated domain modeling.

### 9.2 Deferred: Manager Assignment Business Logic

The `manager_id` field already exists on the Property model but lacks business logic:

| What Exists | What's Deferred |
|-------------|-----------------|
| `ManagerID *domain.ID` field | Domain methods: `AssignManager()`, `UnassignManager()` |
| Database column | Domain events: `PropertyManagerAssigned`, `PropertyManagerUnassigned` |
| GORM relationship | Repository queries: `FindByManagerID()`, `FindUnassigned()` |
| | API endpoints for manager operations |

**Reason**: Manager assignment is infrastructure-ready but the business workflows around property manager assignment should be planned as part of a dedicated "Property Manager Workflows" phase. The field can be used manually via existing property update APIs until then.

---

## 10. Implementation Phases

### Phase 1: Database Migrations (Foundation)
**Files to Create**:
- `internal/infrastructure/database/migrations/20251228000001_multi_unit_improvements.sql`

**Changes**:
- Add `unit_id` to `maintenance.maintenance_requests`
- Add `location_type` to `maintenance.maintenance_requests`
- Add `cost_allocation` to `maintenance.maintenance_requests`
- Add `last_lease_end_date` to `rental.renters` (status column already exists)
- Add indexes for new columns

### Phase 2: Domain Layer Updates (Unit as Aggregate Root)
**Files to Modify**:
- `internal/modules/property/domain/unit.go` (promote to AggregateRoot, add guard methods)
- `internal/modules/maintenance/domain/maintenance_request.go`
- `internal/modules/property/domain/events.go` (verify/add unit events)
**Files to Create**:
- `internal/modules/property/domain/unit_events.go` (UnitCreated, UnitOccupied, UnitVacated, UnitStatusChanged)
- `internal/modules/property/domain/services/unit_creation_service.go`
- `internal/modules/rental/domain/services/lease_activation_service.go`
- `internal/modules/rental/domain/lease_events.go` (LeaseCreated, LeaseActivated, etc.)

### Phase 3: Lease Workflow Updates
**Files to Modify**:
- `internal/modules/rental/domain/lease.go` (draft mode, validation)
- `internal/modules/rental/application/services/lease_service.go` (parties array support)
- `internal/modules/rental/presentation/handlers/lease_handler.go` (LeaseParty endpoints)

**New Endpoints**:
- `POST /api/v1/rental/leases/:lease_id/parties`
- `GET /api/v1/rental/leases/:lease_id/parties`
- `DELETE /api/v1/rental/leases/:lease_id/parties/:party_id`
- `POST /api/v1/rental/leases/:lease_id/validate`

### Phase 4: Service Layer Updates
**Files to Modify**:
- `internal/modules/property/application/services/unit_service.go` (add bulk creation)
- `internal/modules/maintenance/application/services/maintenance_request_service.go`

### Phase 5: API Layer Updates
**Files to Modify**:
- `internal/modules/property/presentation/handlers/unit_handler.go` (add bulk endpoint)
- `internal/modules/maintenance/presentation/handlers/maintenance_handler.go`

### Phase 6: Event Handlers
**Files to Create**:
- `internal/modules/property/application/handlers/unit_status_event_handler.go`
- `internal/modules/rental/application/handlers/renter_status_event_handler.go`
- `internal/modules/rental/application/handlers/portal_invite_handler.go`

**Files to Modify**:
- `cmd/api/bootstrap/modules/property.go` (register handlers)
- `cmd/api/bootstrap/modules/rental.go` (register handlers)

### Phase 7: Import Processors
**Files to Create**:
- `internal/modules/import/infrastructure/processors/property_with_units_import_processor.go`
- `internal/modules/import/infrastructure/processors/property_with_units_import_processor_test.go`
- `internal/modules/import/infrastructure/processors/lease_onboarding_import_processor.go`
- `internal/modules/import/infrastructure/processors/lease_onboarding_import_processor_test.go`

**Files to Modify**:
- `cmd/api/bootstrap/modules/import.go` (register processors)

### Phase 8: Frontend Updates
**Files to Create/Modify**:
- `src/assets/templates/property_with_units_template.csv`
- `src/assets/templates/lease_onboarding_template.csv`
- Import component updates for new entity types

### Phase 9: Testing
**Files to Create/Modify**:
- Unit tests for all new functionality
- Integration tests for cross-aggregate flows
- E2E tests for bulk import workflow

---

## 11. Success Criteria

1. **All existing tests pass**: `make test` succeeds
2. **New tests pass**: Coverage for all new functionality
3. **Build succeeds**: `make build` completes without errors
4. **Type check passes**: `npx vue-tsc --noEmit` (frontend)
5. **API endpoints functional**: Manual testing confirms endpoints work
6. **Events published**: Verify events appear in NATS streams
7. **Cross-aggregate flows work**: Lease activation updates unit status

---

## 12. Files Summary

### Files to Create
```
# Database
internal/infrastructure/database/migrations/20251228000001_multi_unit_improvements.sql

# Unit as Aggregate Root
internal/modules/property/domain/unit_events.go
internal/modules/property/domain/services/unit_creation_service.go

# Lease Workflow
internal/modules/rental/domain/services/lease_activation_service.go
internal/modules/rental/domain/lease_events.go

# Event Handlers
internal/modules/property/application/handlers/unit_status_event_handler.go
internal/modules/rental/application/handlers/renter_status_event_handler.go
internal/modules/rental/application/handlers/portal_invite_handler.go

# Import Processors
internal/modules/import/infrastructure/processors/property_with_units_import_processor.go
internal/modules/import/infrastructure/processors/property_with_units_import_processor_test.go
internal/modules/import/infrastructure/processors/lease_onboarding_import_processor.go
internal/modules/import/infrastructure/processors/lease_onboarding_import_processor_test.go

# Frontend Templates
frontend/maagi-ui/src/assets/templates/property_with_units_template.csv
frontend/maagi-ui/src/assets/templates/lease_onboarding_template.csv

# Documentation
docs/proposals/agency/multi-units/implementation/PROGRESS_TRACKER.md
```

### Files to Modify
```
# Unit as Aggregate Root
internal/modules/property/domain/unit.go (promote to AggregateRoot, add guard methods)

# Lease Workflow
internal/modules/rental/domain/lease.go (draft mode, validation, parties array)
internal/modules/rental/application/services/lease_service.go (parties support)
internal/modules/rental/presentation/handlers/lease_handler.go (LeaseParty endpoints)

# Maintenance Module
internal/modules/maintenance/domain/maintenance_request.go
internal/modules/maintenance/application/services/maintenance_request_service.go
internal/modules/maintenance/presentation/handlers/maintenance_handler.go

# Property Module
internal/modules/property/application/services/unit_service.go
internal/modules/property/presentation/handlers/unit_handler.go
internal/modules/property/domain/events.go (verify unit events)
internal/modules/property/infrastructure/repositories/unit_repository.go (publish events)

# Bootstrap
cmd/api/bootstrap/modules/property.go
cmd/api/bootstrap/modules/rental.go
cmd/api/bootstrap/modules/import.go

# Event Configuration
configs/events/event_streams.json (add unit/lease event streams)
```

---

## Appendix: Reference Documents

- [AGGREGATE_BOUNDARY_ANALYSIS.md](../AGGREGATE_BOUNDARY_ANALYSIS.md) - Full proposal document
- [COMPARATIVE_ANALYSIS.md](../COMPARATIVE_ANALYSIS.md) - Domain model comparison
- [property_management_saa_s_domain_model_events_dashboards.md](../property_management_saa_s_domain_model_events_dashboards.md) - Domain model overview
