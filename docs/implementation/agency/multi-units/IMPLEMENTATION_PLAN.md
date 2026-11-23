# Multi-Unit Property Model Implementation Plan

**Created**: 2025-12-23
**Status**: Complete
**Related Proposal**: [MULTI_UNIT_PROPERTY_DATA_MODEL.md](../../../../proposals/refactor/bulk-import/MULTI_UNIT_PROPERTY_DATA_MODEL.md)

---

## Overview

This implementation adds support for multi-unit properties (apartment buildings, condos, mixed-use) and improves owner identification for bulk imports.

### Goals

1. **Unit Entity**: Create a child entity of Property to represent individual rentable units
2. **Multi-Unit Properties**: Support buildings with multiple apartments/units
3. **Condo Ownership**: Support unit-level ownership (different owner per unit)
4. **Owner Identification**: Handle missing emails and duplicate company emails
5. **Bulk Import**: Create combined import processors for Properties+Units and Leases+Renters

---

## Phase 1: Database Migration

### File: `20251223000001_multi_unit_property_model.sql`

Creates the following schema changes:

#### New Table: `property.units`
```sql
CREATE TABLE property.units (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    property_id UUID NOT NULL REFERENCES property.properties(id) ON DELETE CASCADE,
    unit_number VARCHAR(50) NOT NULL,
    unit_type VARCHAR(50) NOT NULL,
    floor_number INTEGER,
    total_area DECIMAL(10, 2),
    bedrooms INTEGER DEFAULT 0,
    bathrooms INTEGER DEFAULT 0,
    status VARCHAR(50) DEFAULT 'available',
    owner_id UUID,  -- For condo unit-level ownership
    furnishing VARCHAR(50) DEFAULT 'unfurnished',
    market_rent JSONB,
    features JSONB DEFAULT '{}',
    created_by UUID NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    version INTEGER DEFAULT 0,
    UNIQUE(property_id, unit_number)
);
```

#### Property Table Updates
- `is_multi_unit BOOLEAN DEFAULT false`
- `total_units INTEGER`
- `ownership_model VARCHAR(50) DEFAULT 'single_owner'`

#### Lease Table Updates
- `unit_id UUID` (nullable FK to property.units)

#### Owner Table Updates
- `original_email VARCHAR(255)`
- `email_is_synthetic BOOLEAN DEFAULT false`

---

## Phase 2: Domain Layer

### 2.1 Unit Entity

**File**: `internal/modules/property/domain/unit.go`

```go
type Unit struct {
    domain.Entity
    TenantID    domain.ID
    PropertyID  domain.ID
    UnitNumber  string
    UnitType    UnitType
    FloorNumber *int
    TotalArea   *float64
    Bedrooms    int
    Bathrooms   int
    Status      UnitStatus
    OwnerID     *domain.ID  // For condos
    Furnishing  FurnishingType
    MarketRent  *domain.Money
    Features    datatypes.JSON
    CreatedBy   domain.ID
}
```

**Enums**:
- `UnitType`: apartment, studio, penthouse, loft, duplex, retail, office, warehouse, parking, storage
- `UnitStatus`: available, rented, owner_occupied, maintenance, renovation, reserved, inactive

### 2.2 Property Entity Updates

Add to existing Property struct:
```go
IsMultiUnit    bool           `json:"is_multi_unit" gorm:"default:false"`
TotalUnits     *int           `json:"total_units,omitempty"`
OwnershipModel OwnershipModel `json:"ownership_model" gorm:"default:'single_owner'"`
Units          []Unit         `json:"units,omitempty" gorm:"foreignKey:PropertyID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
```

### 2.3 Owner Entity Updates

Add to existing Owner struct:
```go
OriginalEmail    string `json:"original_email,omitempty" gorm:"column:original_email"`
EmailIsSynthetic bool   `json:"email_is_synthetic" gorm:"column:email_is_synthetic;default:false"`
```

### 2.4 Lease Entity Updates

Add to existing Lease struct:
```go
UnitID *domain.ID `json:"unit_id,omitempty" gorm:"type:uuid;index"`
Unit   *Unit      `json:"unit,omitempty" gorm:"foreignKey:UnitID"`
```

---

## Phase 3: Repository Layer

### 3.1 Unit Repository Interface

**File**: `internal/modules/property/domain/unit_repository.go`

```go
type UnitRepository interface {
    Save(ctx context.Context, unit *Unit) error
    FindByID(ctx context.Context, id domain.ID) (*Unit, error)
    FindByPropertyID(ctx context.Context, propertyID domain.ID) ([]Unit, error)
    FindByPropertyAndNumber(ctx context.Context, propertyID domain.ID, unitNumber string) (*Unit, error)
    FindAvailableByPropertyID(ctx context.Context, propertyID domain.ID) ([]Unit, error)
    UpdateStatus(ctx context.Context, unitID domain.ID, status UnitStatus) error
    Delete(ctx context.Context, id domain.ID) error
    CountByPropertyID(ctx context.Context, propertyID domain.ID) (int64, error)
}
```

### 3.2 Owner Repository Updates

Add methods:
```go
FindByPhone(ctx context.Context, tenantID domain.ID, phone string) (*Owner, error)
FindByEmailOrOriginalEmail(ctx context.Context, tenantID domain.ID, email string) (*Owner, error)
```

---

## Phase 4: Application Services

### 4.1 Unit Service

**File**: `internal/modules/property/application/services/unit_service.go`

Key methods:
- `CreateUnit(ctx, request, tenantID, userID) (*UnitResponse, error)`
- `UpdateUnit(ctx, unitID, request, userID) (*UnitResponse, error)`
- `DeleteUnit(ctx, unitID, userID) error`
- `GetUnitsByProperty(ctx, propertyID) ([]UnitResponse, error)`
- `UpdateUnitStatus(ctx, unitID, status, userID) error`

### 4.2 Owner Service Updates

Add synthetic email logic:
```go
func (s *OwnerService) generateSyntheticEmail(phone, firstName, lastName, companyName string) string
func (s *OwnerService) isEmailDuplicateForNonIndividual(ctx, email, tenantID string) bool
```

---

## Phase 5: Import Processors

### 5.1 Owner Import Processor Updates

Changes:
- Validation: `email` OR `phone` required (not just email)
- Generate synthetic email when email is missing
- Allow duplicate emails for non-individual owners (generate unique synthetic)
- Set `original_email` and `email_is_synthetic` flags

### 5.2 PropertyWithUnits Import Processor (New)

**File**: `internal/modules/import/infrastructure/processors/property_with_units_import_processor.go`

Features:
- Group CSV rows by property (property_code or title+address)
- Create property on first row
- Create units on subsequent rows
- Handle ownership models (single_owner, unit_ownership)

### 5.3 Lease Import Processor Updates

Changes:
- Add `unit_number` field to template
- Resolve unit by `property_code + unit_number`
- Set `unit_id` on lease
- Update unit status to "rented"

---

## Phase 6: HTTP Handlers

### Unit Endpoints

The API provides **two complementary access patterns** for units:

#### Nested Routes (Property-Scoped)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/properties/:id/units` | Create unit for property |
| GET | `/api/v1/properties/:id/units` | List all units for property |
| GET | `/api/v1/properties/:id/units/available` | List available units |
| GET | `/api/v1/properties/:id/units/statistics` | Get unit statistics |

#### Standalone Routes (Direct Access)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/units/:unitId` | Get unit by ID |
| PUT | `/api/v1/units/:unitId` | Update unit |
| DELETE | `/api/v1/units/:unitId` | Delete unit |
| PATCH | `/api/v1/units/:unitId/status` | Update unit status |

### API Design Rationale

#### Why Two Route Patterns?

The dual-route pattern follows RESTful best practices for parent-child resources:

**1. Operational Efficiency**

Once a unit ID is known (e.g., from a list view), clients shouldn't need the parent property ID to operate on it:
```
PUT /api/v1/units/abc123          ✅ Direct access
PUT /api/v1/properties/xyz/units/abc123  ❌ Requires property lookup
```

**2. Reduced Client Complexity**

Frontend applications store unit IDs in component state. Requiring property ID for every operation forces either:
- Storing property-unit ID pairs everywhere
- Making extra API calls to resolve property ID

**3. RESTful Resource Identity**

Units have globally unique UUIDs. The standalone routes acknowledge that units are first-class entities with independent identity, not just sub-resources.

**4. Use Case Alignment**

| Use Case | Best Route |
|----------|------------|
| "Show all units in Building A" | `GET /properties/:id/units` |
| "Create a new unit in Building A" | `POST /properties/:id/units` |
| "Update unit 101's details" | `PUT /units/:unitId` |
| "Mark unit 101 as rented" | `PATCH /units/:unitId/status` |
| "Delete unit 101" | `DELETE /units/:unitId` |

**5. Industry Standard Pattern**

This mirrors patterns in major APIs (AWS, Stripe, GitHub) where resources have both contextual (nested) and direct access paths.

#### Security Considerations

The service layer validates tenant isolation regardless of which route is used:
- All operations verify the unit belongs to a property within the user's tenant
- Authorization checks are performed at the service layer, not the routing layer
- The route pattern is for ergonomics, not security

#### When to Use Each Pattern

| Pattern | Use When |
|---------|----------|
| Nested (`/properties/:id/units`) | Creating units, listing by property, property-centric views |
| Standalone (`/units/:unitId`) | Direct operations when unit ID is already known |

---

## Phase 7: Testing

### Unit Tests

| File | Tests | Coverage |
|------|-------|----------|
| `unit_test.go` | 33 | Unit entity validation, type enums, status transitions |
| `unit_service_test.go` | 27 | CRUD operations, authorization, status updates, statistics |
| `owner_import_processor_test.go` | 40+ | Email/phone validation, synthetic emails, duplicate handling |
| `value_objects_test.go` | 10 | EntityType validation including `properties_with_units` |

### Test Results

All multi-unit specific tests pass:

```
=== RUN   TestUnitTestSuite
--- PASS: TestUnitTestSuite (0.00s)  [33 tests]

=== RUN   TestUnitServiceTestSuite
--- PASS: TestUnitServiceTestSuite (0.00s)  [27 tests]

=== RUN   TestOwnerImportProcessor_ValidateRecord
--- PASS: TestOwnerImportProcessor_ValidateRecord (0.00s)  [23 tests]

=== RUN   TestEntityType_IsValid
--- PASS: TestEntityType_IsValid (0.00s)  [8 tests]
```

### Integration Tests

- Full import workflow with multi-unit properties
- Lease creation with unit reference
- Owner import with duplicate handling

---

## Success Criteria

| Criteria | Status |
|----------|--------|
| Build succeeds for modified modules | ✅ Pass |
| Unit domain tests (33 tests) | ✅ Pass |
| Unit service tests (27 tests) | ✅ Pass |
| Owner import processor tests | ✅ Pass |
| Import domain tests (EntityType) | ✅ Pass |
| API endpoints registered | ✅ Complete |

### Verified Capabilities

- ✅ Unit CRUD operations via API
- ✅ Multi-unit property creation with `is_multi_unit` flag
- ✅ Owner import with missing email (synthetic email generation)
- ✅ Owner import with duplicate company emails (unique synthetic)
- ✅ Lease import with `unit_number` field for unit linking
- ✅ PropertyWithUnits bulk import processor

---

## Dependencies

No external dependencies required. Uses existing:
- GORM for database
- Gin for HTTP
- Domain event pattern
- Import processor registry

---

## Risk Mitigation

| Risk | Mitigation |
|------|------------|
| Migration failure | Use `IF NOT EXISTS` for all schema changes |
| Breaking existing imports | Maintain backward compatibility, new fields optional |
| Performance with many units | Add indexes on property_id, unit_number |
| Email uniqueness | Only enforce for individuals, synthetic for others |

---

## Implementation Summary

**Completed**: 2025-12-23

### Files Created

| File | Purpose |
|------|---------|
| `migrations/20251223000001_multi_unit_property_model.sql` | Database schema changes |
| `property/domain/unit.go` | Unit entity with types and status |
| `property/domain/unit_repository.go` | Repository interface |
| `property/infrastructure/repositories/unit_repository.go` | GORM implementation |
| `property/application/services/unit_service.go` | Business logic layer |
| `property/presentation/handlers/unit_handler.go` | HTTP handlers |
| `property/domain/unit_test.go` | Domain tests (33) |
| `property/application/services/unit_service_test.go` | Service tests (27) |
| `import/infrastructure/processors/property_with_units_import_processor.go` | Bulk import processor |

### Files Modified

| File | Changes |
|------|---------|
| `property/domain/property.go` | Added `IsMultiUnit`, `TotalUnits`, `OwnershipModel`, `Units` |
| `rental/domain/lease.go` | Added `UnitID` field |
| `owner/domain/owner.go` | Added `OriginalEmail`, `EmailIsSynthetic` |
| `import/domain/value_objects.go` | Added `EntityTypePropertyWithUnits` |
| `import/infrastructure/processors/owner_import_processor.go` | Synthetic email logic |
| `import/infrastructure/processors/lease_import_processor.go` | Unit resolution support |
| `property/presentation/routes/property_routes.go` | Unit route registration |
| `cmd/api/bootstrap/modules/property.go` | Unit service/handler initialization |
| `cmd/api/bootstrap/modules/import.go` | New processor registration |

### Key Design Decisions

1. **Dual Route Pattern**: Both nested (`/properties/:id/units`) and standalone (`/units/:unitId`) routes for flexibility
2. **Synthetic Email Generation**: Auto-generate emails for owners without email using phone + name
3. **Unit as First-Class Entity**: Units have their own UUIDs and can be accessed directly
4. **Backward Compatible**: All new fields are optional; existing imports continue to work
