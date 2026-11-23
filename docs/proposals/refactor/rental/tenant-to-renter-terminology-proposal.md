# Proposal: Comprehensive Rental Module Terminology & Architecture Refactor

**Author**: System
**Date**: 2024-12-16
**Status**: Draft
**Module**: Rental (with cross-module impacts)

---

## Executive Summary

The rental module and related modules have both **terminology inconsistencies** and a **fundamental architectural flaw**:

### Terminology Issues
1. **"Tenant" ambiguity**: Uses "tenant" to refer to renters (people) conflicting with "tenant" (organizations) in multi-tenant SaaS
2. **Redundant naming**: Uses `RenterProfile` when `Renter` is simpler
3. **Duplicate fields**: Has both `UserID` and `TenantUserID` fields for the same concept

### Architectural Flaw (Critical)
4. **Lease and Invoice bypass the Renter entity**: They reference `User.ID` directly instead of `Renter.ID`, making the Renter entity effectively orphaned from the core business relationships

**Scope**: This refactor impacts:
- **Rental module**: 27+ files
- **Invoice module**: 6+ files
- **Maintenance module**: 3+ files
- **Import module**: 1+ files
- **Frontend**: 15+ files
- **Database**: 4+ migrations
- **gRPC/Proto**: 1+ files

---

## Critical Design Flaw Analysis

### Current (Broken) Entity Relationships

```
┌─────────────────────────────────────────────────────────────────┐
│                     CURRENT DESIGN (FLAWED)                     │
└─────────────────────────────────────────────────────────────────┘

    ┌─────────┐         ┌─────────┐         ┌─────────┐
    │  Lease  │         │ Invoice │         │  User   │
    └────┬────┘         └────┬────┘         └────┬────┘
         │                   │                   │
         │ TenantUserID      │ TenantUserID      │ ID
         │ (user account)    │ (user account)    │
         │                   │                   │
         └───────────────────┴───────────────────┘
                             │
                             ▼
                      References User.ID
                      directly (WRONG!)

    ┌──────────────────┐
    │  RenterProfile   │ ◄─── ORPHANED! Nothing references this
    └────────┬─────────┘
             │
             │ UserID ──────► User.ID
             │
             │ Has rich data:
             │ - Employment info
             │ - Monthly income
             │ - Credit score
             │ - References
             │ - Rental history
             │ - Identity documents
             └─────────────────────
```

### Problems with Current Design

| Issue | Impact |
|-------|--------|
| **No FK from Lease to Renter** | Can't enforce referential integrity |
| **No FK from Invoice to Renter** | Renter profile could be deleted while invoices exist |
| **Renter data is orphaned** | Rich renter data (income, employment, credit) not linked to leases |
| **Indirect lookups required** | To get renter info, must query by `user_id` instead of direct join |
| **Reports are complex** | No simple join path from Lease → Renter data |
| **Data inconsistency risk** | User could exist without Renter, or vice versa |

### Correct Entity Relationships

```
┌─────────────────────────────────────────────────────────────────┐
│                    PROPOSED DESIGN (CORRECT)                    │
└─────────────────────────────────────────────────────────────────┘

    ┌─────────┐         ┌─────────┐
    │  Lease  │         │ Invoice │
    └────┬────┘         └────┬────┘
         │                   │
         │ RenterID          │ RenterID
         │ (FK to Renter)    │ (FK to Renter)
         │                   │
         └─────────┬─────────┘
                   │
                   ▼
            ┌──────────┐
            │  Renter  │  ◄─── Central entity for rental relationships
            └────┬─────┘
                 │
                 │ ID (PK) - Referenced by Lease, Invoice
                 │ UserID (FK to User) - For authentication
                 │
                 │ Contains:
                 │ - Personal info (name, email, phone)
                 │ - Employment info
                 │ - Monthly income
                 │ - Credit score
                 │ - References
                 │ - Rental history
                 │ - Identity documents
                 │
                 ▼
            ┌─────────┐
            │  User   │  ◄─── Authentication/login only
            └─────────┘
```

### Benefits of Correct Design

| Benefit | Description |
|---------|-------------|
| **Referential integrity** | FK constraints prevent orphaned data |
| **Direct joins** | `Lease JOIN Renter` instead of lookup by user_id |
| **Clear domain model** | Renter is the core entity for rental business |
| **Simpler queries** | Get renter employment/income directly from lease |
| **Better reports** | Easy aggregation of lease data with renter attributes |
| **Proper DDD** | Renter is an aggregate root properly referenced |

---

## Terminology Mapping

| Current Term | Context | Refers To | Proposed Term |
|--------------|---------|-----------|---------------|
| `tenant_id` | All modules | Organization (agency) | **Keep as-is** |
| `TenantID` | Go structs | Organization (agency) | **Keep as-is** |
| `tenant_user_id` | Lease, Invoice | User account ID | `renter_id` (FK to Renter) |
| `TenantUserID` | Go structs | User account ID | `RenterID` (FK to Renter) |
| `tenant_profiles` | JSON response | List of renters | `renters` |
| `tenant_profile` | JSON response | Single renter | `renter` |
| `RenterProfile` | Go struct | Renter entity | `Renter` |
| `renter_profiles` | DB table | Renters table | `renters` |
| `tenant_references` | DB column | Renter's references | `references` |
| `TenantResponsibilities` | Lease terms | Renter's duties | `RenterResponsibilities` |

---

## Proposed Changes Summary

### Entity Relationship Changes (Critical)

| Entity | Current Field | Current References | Proposed Field | Proposed References |
|--------|---------------|-------------------|----------------|---------------------|
| **Lease** | `TenantUserID` | `User.ID` | `RenterID` | `Renter.ID` |
| **Invoice** | `TenantUserID` | `User.ID` | `RenterID` | `Renter.ID` |
| **Renter** | `UserID` + `TenantUserID` (duplicate) | `User.ID` | `UserID` only | `User.ID` |

### Naming Convention Changes

| Category | Current | Proposed |
|----------|---------|----------|
| **Entity** | `RenterProfile` | `Renter` |
| **Table** | `rental.renter_profiles` | `rental.renters` |
| **API Endpoint** | `/rental/renter-profiles` | `/rental/renters` |
| **API Response Key** | `tenant_profiles` / `tenant_profile` | `renters` / `renter` |
| **Lease Field** | `TenantUserID` | `RenterID` |
| **Lease DB Column** | `tenant_id_ref` | `renter_id` |
| **Lease JSON** | `tenant_user_id` | `renter_id` |
| **Invoice Field** | `TenantUserID` | `RenterID` |
| **Invoice DB Column** | `tenant_user_id` | `renter_id` |
| **Invoice JSON** | `tenant_user_id` | `renter_id` |
| **Renter DB Column** | `tenant_user_id` | Remove (keep only `user_id`) |
| **Renter DB Column** | `tenant_references` | `references` |
| **Lease Terms** | `TenantResponsibilities` | `RenterResponsibilities` |

---

## Detailed Impact Analysis

### 1. Rental Module - Domain Layer

#### lease.go - **Critical Change**

```go
// BEFORE - References User directly (WRONG)
type Lease struct {
    domain.AggregateRoot
    PropertyID     domain.ID `json:"property_id" gorm:"type:uuid;not null;index"`
    TenantUserID   domain.ID `json:"tenant_user_id" gorm:"column:tenant_id_ref;type:uuid;not null;index"` // User ID
    LandlordID     domain.ID `json:"landlord_id" gorm:"type:uuid;not null;index"`
    // ...
}

func NewLease(
    propertyID, tenantUserID, landlordID, tenantOrgID, createdBy domain.ID,
    // ...
) (*Lease, error) {
    lease := &Lease{
        TenantUserID: tenantUserID,  // Passing User ID
        // ...
    }
}

// AFTER - References Renter entity (CORRECT)
type Lease struct {
    domain.AggregateRoot
    PropertyID domain.ID `json:"property_id" gorm:"type:uuid;not null;index"`
    RenterID   domain.ID `json:"renter_id" gorm:"column:renter_id;type:uuid;not null;index"` // FK to Renter
    LandlordID domain.ID `json:"landlord_id" gorm:"type:uuid;not null;index"`

    // Optional: Eager-loaded relationship for convenience
    Renter *Renter `json:"renter,omitempty" gorm:"foreignKey:RenterID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
    // ...
}

func NewLease(
    propertyID, renterID, landlordID, tenantOrgID, createdBy domain.ID,
    // ...
) (*Lease, error) {
    lease := &Lease{
        RenterID: renterID,  // Passing Renter ID (not User ID)
        // ...
    }
}
```

#### renter_profile.go → renter.go

```go
// BEFORE - Has duplicate fields
type RenterProfile struct {
    domain.AggregateRoot
    UserID       domain.ID `json:"user_id" gorm:"type:uuid;not null;index"`
    TenantUserID domain.ID `json:"-" gorm:"column:tenant_user_id;type:uuid;not null;index"` // DUPLICATE!
    References   ReferenceSlice `json:"references" gorm:"column:tenant_references;type:jsonb"`
    // ...
}
func (RenterProfile) TableName() string { return "rental.renter_profiles" }

// AFTER - Clean single field
type Renter struct {
    domain.AggregateRoot
    UserID     domain.ID      `json:"user_id" gorm:"column:user_id;type:uuid;not null;index;uniqueIndex:idx_renter_user_tenant"`
    References ReferenceSlice `json:"references" gorm:"column:references;type:jsonb"`

    // Optional: Eager-loaded relationship
    User *userDomain.User `json:"user,omitempty" gorm:"foreignKey:UserID"`
    // ...
}
func (Renter) TableName() string { return "rental.renters" }
```

#### lease_terms.go

```go
// BEFORE
type RentalConditions struct {
    TenantResponsibilities []string `json:"tenant_responsibilities"`
}

// AFTER
type RentalConditions struct {
    RenterResponsibilities []string `json:"renter_responsibilities"`
}
```

#### events.go

```go
// BEFORE
type LeaseCreatedEvent struct {
    LeaseID       domain.ID `json:"lease_id"`
    TenantOrgID   domain.ID `json:"tenant_org_id"`   // Organization - KEEP
    TenantUserID  domain.ID `json:"tenant_user_id"`  // User ID - CHANGE
    PropertyID    domain.ID `json:"property_id"`
}

// AFTER
type LeaseCreatedEvent struct {
    LeaseID     domain.ID `json:"lease_id"`
    TenantOrgID domain.ID `json:"tenant_org_id"`  // Organization - KEEP
    RenterID    domain.ID `json:"renter_id"`      // Renter ID (not User ID)
    PropertyID  domain.ID `json:"property_id"`
}
```

#### repositories.go

```go
// BEFORE
type LeaseSearchCriteria struct {
    TenantID     domain.ID  `json:"tenant_id"`       // Org - KEEP
    TenantUserID *domain.ID `json:"tenant_user_id"`  // User - CHANGE
    PropertyID   *domain.ID `json:"property_id"`
}

// AFTER
type LeaseSearchCriteria struct {
    TenantID   domain.ID  `json:"tenant_id"`   // Org - KEEP
    RenterID   *domain.ID `json:"renter_id"`   // Renter entity ID
    PropertyID *domain.ID `json:"property_id"`
}
```

### 2. Invoice Module - Domain Layer

#### invoice.go - **Critical Change**

```go
// BEFORE - References User directly (WRONG)
type Invoice struct {
    domain.AggregateRoot
    LeaseID      domain.ID `json:"lease_id" gorm:"type:uuid;not null;index"`
    PropertyID   domain.ID `json:"property_id" gorm:"type:uuid;not null;index"`
    TenantUserID domain.ID `json:"tenant_user_id" gorm:"type:uuid;not null;index"` // User ID
    LandlordID   domain.ID `json:"landlord_id" gorm:"type:uuid;not null;index"`
    // ...
}

// AFTER - References Renter entity (CORRECT)
type Invoice struct {
    domain.AggregateRoot
    LeaseID    domain.ID `json:"lease_id" gorm:"type:uuid;not null;index"`
    PropertyID domain.ID `json:"property_id" gorm:"type:uuid;not null;index"`
    RenterID   domain.ID `json:"renter_id" gorm:"column:renter_id;type:uuid;not null;index"` // FK to Renter
    LandlordID domain.ID `json:"landlord_id" gorm:"type:uuid;not null;index"`

    // Optional: Eager-loaded relationship
    Renter *rentalDomain.Renter `json:"renter,omitempty" gorm:"foreignKey:RenterID"`
    // ...
}
```

#### events.go

```go
// BEFORE
type InvoiceCreatedEvent struct {
    InvoiceID    domain.ID `json:"invoice_id"`
    TenantUserID domain.ID `json:"tenant_user_id"` // User ID
}

// AFTER
type InvoiceCreatedEvent struct {
    InvoiceID domain.ID `json:"invoice_id"`
    RenterID  domain.ID `json:"renter_id"` // Renter entity ID
}
```

### 3. Application Layer Changes

#### lease_service.go

```go
// BEFORE
type CreateLeaseRequest struct {
    PropertyID       domain.ID `json:"property_id" binding:"required"`
    TenantUserID     domain.ID `json:"tenant_user_id" binding:"required"` // User ID
    LandlordID       domain.ID `json:"landlord_id" binding:"required"`
    // ...
}

// Service method
func (s *LeaseService) CreateLease(ctx context.Context, req CreateLeaseRequest, tenantID domain.ID) (*LeaseResponse, error) {
    // BEFORE: Validate user exists
    tenantProfile, err := s.renterRepo.GetByTenantUserID(ctx, req.TenantUserID, tenantID)

    // Create lease with user ID
    lease, err := domain.NewLease(
        req.PropertyID,
        req.TenantUserID,  // Passing User ID
        // ...
    )
}

// AFTER
type CreateLeaseRequest struct {
    PropertyID domain.ID `json:"property_id" binding:"required"`
    RenterID   domain.ID `json:"renter_id" binding:"required"` // Renter entity ID
    LandlordID domain.ID `json:"landlord_id" binding:"required"`
    // ...
}

// Service method
func (s *LeaseService) CreateLease(ctx context.Context, req CreateLeaseRequest, tenantID domain.ID) (*LeaseResponse, error) {
    // AFTER: Validate renter exists
    renter, err := s.renterRepo.GetByID(ctx, req.RenterID, tenantID)
    if err != nil {
        return nil, fmt.Errorf("renter not found: %w", err)
    }

    // Create lease with Renter ID
    lease, err := domain.NewLease(
        req.PropertyID,
        req.RenterID,  // Passing Renter ID (not User ID)
        // ...
    )
}
```

#### invoice_service.go

```go
// BEFORE
func (s *InvoiceService) CreateInvoice(...) {
    invoice := domain.NewInvoice(
        lease.ID,
        lease.PropertyID,
        lease.TenantUserID,  // Gets User ID from lease
        // ...
    )
}

// AFTER
func (s *InvoiceService) CreateInvoice(...) {
    invoice := domain.NewInvoice(
        lease.ID,
        lease.PropertyID,
        lease.RenterID,  // Gets Renter ID from lease
        // ...
    )
}
```

### 4. Repository Layer Changes

#### lease_repository.go

```go
// BEFORE
func (r *LeaseRepositoryImpl) FindByTenantUserID(ctx context.Context, tenantUserID, tenantID domain.ID) ([]*domain.Lease, error) {
    query := r.db.Where("tenant_id_ref = ? AND tenant_id = ?", tenantUserID, tenantID)
    // ...
}

// AFTER
func (r *LeaseRepositoryImpl) FindByRenterID(ctx context.Context, renterID, tenantID domain.ID) ([]*domain.Lease, error) {
    query := r.db.Where("renter_id = ? AND tenant_id = ?", renterID, tenantID)
    // ...
}

// NEW: Preload renter data when needed
func (r *LeaseRepositoryImpl) GetByIDWithRenter(ctx context.Context, id, tenantID domain.ID) (*domain.Lease, error) {
    var lease domain.Lease
    err := r.db.WithContext(ctx).
        Preload("Renter").
        Where("id = ? AND tenant_id = ?", id, tenantID).
        First(&lease).Error
    return &lease, err
}
```

#### renter_repository.go (renamed from renter_profile_repository.go)

```go
// BEFORE
type RenterProfileRepository interface {
    GetByTenantUserID(ctx context.Context, tenantUserID, tenantID domain.ID) (*RenterProfile, error)
    // ...
}

// AFTER
type RenterRepository interface {
    GetByID(ctx context.Context, id, tenantID domain.ID) (*Renter, error)
    GetByUserID(ctx context.Context, userID, tenantID domain.ID) (*Renter, error)
    // ...
}
```

### 5. Maintenance Module Changes

#### rental_integration_service.go

```go
// BEFORE
type LeaseInfo struct {
    TenantUserID domain.ID `json:"tenant_user_id"` // User ID
}

type TenantProfile struct {
    ID    domain.ID
    Name  string
    Email string
}

func (s *Service) GetTenantProfile(ctx context.Context, tenantUserID, tenantID domain.ID) (*TenantProfile, error)

// AFTER
type LeaseInfo struct {
    RenterID domain.ID `json:"renter_id"` // Renter entity ID
}

type RenterInfo struct {
    ID    domain.ID
    Name  string
    Email string
}

func (s *Service) GetRenterInfo(ctx context.Context, renterID, tenantID domain.ID) (*RenterInfo, error)
```

### 6. Import Module Changes

#### lease_import_processor.go

```go
// BEFORE - Import expects user_id
{
    Name:        "tenant_user_id",
    Required:    true,
    Description: "User ID of the tenant",
}

// Processor
tenantUserID, _ := domain.ParseID(record["tenant_user_id"])
req.TenantUserID = tenantUserID

// AFTER - Import expects renter_id
{
    Name:        "renter_id",
    Required:    true,
    Description: "ID of the renter (from renters table)",
}

// Processor
renterID, _ := domain.ParseID(record["renter_id"])
req.RenterID = renterID
```

---

## Database Migrations

### Migration 1: Rename renter_profiles to renters

**File**: `20251217000001_rename_renter_profiles_to_renters.sql`

```sql
-- +goose Up
-- Migration: Rename renter_profiles to renters and clean up columns
-- Purpose: Simplify naming, remove duplicate columns

-- Step 1: Rename table
ALTER TABLE rental.renter_profiles RENAME TO renters;

-- Step 2: Remove duplicate tenant_user_id column (user_id already exists)
ALTER TABLE rental.renters DROP COLUMN IF EXISTS tenant_user_id;

-- Step 3: Rename tenant_references to references
ALTER TABLE rental.renters RENAME COLUMN tenant_references TO references;

-- Step 4: Recreate indexes with new names
DROP INDEX IF EXISTS rental.idx_renter_profiles_tenant;
DROP INDEX IF EXISTS rental.idx_renter_profiles_email;
DROP INDEX IF EXISTS rental.idx_renter_profiles_status;
DROP INDEX IF EXISTS rental.idx_renter_profiles_tenant_user;

CREATE INDEX idx_renters_tenant_id ON rental.renters(tenant_id);
CREATE INDEX idx_renters_user_id ON rental.renters(user_id);
CREATE INDEX idx_renters_email ON rental.renters(email);
CREATE INDEX idx_renters_status ON rental.renters(status);

-- Step 5: Add unique constraint to prevent duplicate renters per user per tenant
CREATE UNIQUE INDEX idx_renter_user_tenant ON rental.renters(user_id, tenant_id);

-- Step 6: Add comments
COMMENT ON TABLE rental.renters IS 'Renters - people who rent properties (not tenant organizations)';
COMMENT ON COLUMN rental.renters.id IS 'Primary key - referenced by leases and invoices';
COMMENT ON COLUMN rental.renters.user_id IS 'FK to user account for authentication';
COMMENT ON COLUMN rental.renters.tenant_id IS 'FK to tenant organization (agency)';

-- +goose Down
DROP INDEX IF EXISTS rental.idx_renter_user_tenant;
ALTER TABLE rental.renters ADD COLUMN IF NOT EXISTS tenant_user_id UUID;
UPDATE rental.renters SET tenant_user_id = user_id;
ALTER TABLE rental.renters RENAME COLUMN references TO tenant_references;
ALTER TABLE rental.renters RENAME TO renter_profiles;
```

### Migration 2: Change lease to reference renter_id (Critical)

**File**: `20251217000002_lease_reference_renter_id.sql`

```sql
-- +goose Up
-- Migration: Change lease.tenant_id_ref to lease.renter_id
-- Purpose: Fix architectural flaw - lease should reference Renter, not User
-- CRITICAL: This changes the FK relationship

-- Step 1: Add new renter_id column
ALTER TABLE rental.leases ADD COLUMN renter_id UUID;

-- Step 2: Populate renter_id by looking up renter from user_id
-- This maps existing tenant_id_ref (user_id) to the corresponding renter.id
UPDATE rental.leases l
SET renter_id = r.id
FROM rental.renters r
WHERE l.tenant_id_ref = r.user_id
  AND l.tenant_id = r.tenant_id;

-- Step 3: Handle any leases where renter doesn't exist (create placeholder or fail)
-- Option A: Fail if any leases have no matching renter
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM rental.leases WHERE renter_id IS NULL) THEN
        RAISE EXCEPTION 'Some leases have no matching renter. Please create renter profiles first.';
    END IF;
END $$;

-- Step 4: Make renter_id NOT NULL and add FK constraint
ALTER TABLE rental.leases ALTER COLUMN renter_id SET NOT NULL;

ALTER TABLE rental.leases
ADD CONSTRAINT fk_leases_renter
FOREIGN KEY (renter_id) REFERENCES rental.renters(id)
ON UPDATE CASCADE ON DELETE RESTRICT;

-- Step 5: Drop old column
ALTER TABLE rental.leases DROP COLUMN tenant_id_ref;

-- Step 6: Create index on new column
CREATE INDEX idx_leases_renter_id ON rental.leases(renter_id);

-- Step 7: Add comment
COMMENT ON COLUMN rental.leases.renter_id IS 'FK to renter - the person leasing the property';

-- +goose Down
ALTER TABLE rental.leases ADD COLUMN tenant_id_ref UUID;

UPDATE rental.leases l
SET tenant_id_ref = r.user_id
FROM rental.renters r
WHERE l.renter_id = r.id;

ALTER TABLE rental.leases DROP CONSTRAINT IF EXISTS fk_leases_renter;
ALTER TABLE rental.leases DROP COLUMN renter_id;
DROP INDEX IF EXISTS rental.idx_leases_renter_id;
```

### Migration 3: Change invoice to reference renter_id (Critical)

**File**: `20251217000003_invoice_reference_renter_id.sql`

```sql
-- +goose Up
-- Migration: Change invoice.tenant_user_id to invoice.renter_id
-- Purpose: Fix architectural flaw - invoice should reference Renter, not User

-- Step 1: Add new renter_id column
ALTER TABLE invoice.invoices ADD COLUMN renter_id UUID;

-- Step 2: Populate renter_id from lease relationship
-- Invoice already has lease_id, so we can get renter_id from there
UPDATE invoice.invoices i
SET renter_id = l.renter_id
FROM rental.leases l
WHERE i.lease_id = l.id;

-- Step 3: For any invoices without lease, lookup by user_id
UPDATE invoice.invoices i
SET renter_id = r.id
FROM rental.renters r
WHERE i.renter_id IS NULL
  AND i.tenant_user_id = r.user_id
  AND i.tenant_id = r.tenant_id;

-- Step 4: Verify no NULL renter_ids
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM invoice.invoices WHERE renter_id IS NULL) THEN
        RAISE EXCEPTION 'Some invoices have no matching renter';
    END IF;
END $$;

-- Step 5: Make renter_id NOT NULL and add FK
ALTER TABLE invoice.invoices ALTER COLUMN renter_id SET NOT NULL;

ALTER TABLE invoice.invoices
ADD CONSTRAINT fk_invoices_renter
FOREIGN KEY (renter_id) REFERENCES rental.renters(id)
ON UPDATE CASCADE ON DELETE RESTRICT;

-- Step 6: Drop old column
ALTER TABLE invoice.invoices DROP COLUMN tenant_user_id;

-- Step 7: Create index
CREATE INDEX idx_invoices_renter_id ON invoice.invoices(renter_id);

COMMENT ON COLUMN invoice.invoices.renter_id IS 'FK to renter - who this invoice is for';

-- +goose Down
ALTER TABLE invoice.invoices ADD COLUMN tenant_user_id UUID;

UPDATE invoice.invoices i
SET tenant_user_id = r.user_id
FROM rental.renters r
WHERE i.renter_id = r.id;

ALTER TABLE invoice.invoices DROP CONSTRAINT IF EXISTS fk_invoices_renter;
ALTER TABLE invoice.invoices DROP COLUMN renter_id;
DROP INDEX IF EXISTS invoice.idx_invoices_renter_id;
```

### Migration 4: Rename lease_terms JSON field

**File**: `20251217000004_rename_tenant_responsibilities.sql`

```sql
-- +goose Up
-- Migration: Rename tenant_responsibilities to renter_responsibilities in JSONB

-- Update the JSONB field in leases.lease_terms
UPDATE rental.leases
SET lease_terms = jsonb_set(
    lease_terms - 'tenant_responsibilities',
    '{renter_responsibilities}',
    COALESCE(lease_terms->'tenant_responsibilities', '[]'::jsonb)
)
WHERE lease_terms ? 'tenant_responsibilities';

-- +goose Down
UPDATE rental.leases
SET lease_terms = jsonb_set(
    lease_terms - 'renter_responsibilities',
    '{tenant_responsibilities}',
    COALESCE(lease_terms->'renter_responsibilities', '[]'::jsonb)
)
WHERE lease_terms ? 'renter_responsibilities';
```

---

## Frontend Changes

### API Request/Response Changes

#### Create Lease - Request

```typescript
// BEFORE
interface CreateLeaseRequest {
  property_id: string
  tenant_user_id: string  // User account ID
  landlord_id: string
  // ...
}

// AFTER
interface CreateLeaseRequest {
  property_id: string
  renter_id: string  // Renter entity ID
  landlord_id: string
  // ...
}
```

#### Lease Response

```typescript
// BEFORE
interface Lease {
  id: string
  property_id: string
  tenant_user_id: string  // User account ID
  landlord_id: string
  // ...
}

// AFTER
interface Lease {
  id: string
  property_id: string
  renter_id: string  // Renter entity ID
  renter?: Renter    // Optional: eagerly loaded renter data
  landlord_id: string
  // ...
}
```

#### List Renters Response

```typescript
// BEFORE
interface RenterProfilesResponse {
  tenant_profiles: RenterProfile[]
  total: number
}

// AFTER
interface RentersResponse {
  renters: Renter[]
  total: number
}
```

### Frontend Files to Update

| File | Changes |
|------|---------|
| `services/renterApi.ts` | URL `/renters`, response `renters` |
| `services/leaseApi.ts` | `tenant_user_id` → `renter_id` |
| `services/rentalPaymentApi.ts` | Update field references |
| `views/LeaseManagementPage.vue` | `tenant_user_id` → `renter_id` |
| `views/CreateLeasePage.vue` | Change to select Renter, not User |
| `views/RenterDetailPage.vue` | Update type references |
| `e2e/crud/renters-crud.spec.ts` | Update expectations |

### UI Flow Change

**Before (Creating Lease):**
1. Select Property
2. Select User (from users list) ← Wrong! Users aren't renters
3. Enter lease terms

**After (Creating Lease):**
1. Select Property
2. Select Renter (from renters list) ← Correct!
3. Enter lease terms

---

## API Response Examples

### List Renters

**Before:**
```json
{
  "success": true,
  "data": {
    "tenant_profiles": [
      {
        "id": "renter-uuid",
        "user_id": "user-uuid",
        "tenant_user_id": "user-uuid",
        "first_name": "John"
      }
    ]
  }
}
```

**After:**
```json
{
  "success": true,
  "data": {
    "renters": [
      {
        "id": "renter-uuid",
        "user_id": "user-uuid",
        "first_name": "John"
      }
    ]
  }
}
```

### Get Lease

**Before:**
```json
{
  "id": "lease-uuid",
  "property_id": "property-uuid",
  "tenant_user_id": "user-uuid",
  "landlord_id": "landlord-uuid"
}
```

**After:**
```json
{
  "id": "lease-uuid",
  "property_id": "property-uuid",
  "renter_id": "renter-uuid",
  "renter": {
    "id": "renter-uuid",
    "user_id": "user-uuid",
    "first_name": "John",
    "last_name": "Doe",
    "email": "john@example.com"
  },
  "landlord_id": "landlord-uuid"
}
```

### Create Lease Request

**Before:**
```json
{
  "property_id": "property-uuid",
  "tenant_user_id": "user-uuid",
  "landlord_id": "landlord-uuid",
  "monthly_rent": { "amount": 100000, "currency": "XOF" }
}
```

**After:**
```json
{
  "property_id": "property-uuid",
  "renter_id": "renter-uuid",
  "landlord_id": "landlord-uuid",
  "monthly_rent": { "amount": 100000, "currency": "XOF" }
}
```

---

## Files Summary

### Backend Files to Modify (45+ files)

**Rental Module Domain (7 files):**
- `domain/renter_profile.go` → `domain/renter.go` - Entity rename, remove duplicate field
- `domain/renter_profile_test.go` → `domain/renter_test.go`
- `domain/lease.go` - **Critical**: `TenantUserID` → `RenterID`, add Renter relationship
- `domain/lease_terms.go` - `TenantResponsibilities` → `RenterResponsibilities`
- `domain/events.go` - All `TenantUserID` → `RenterID`
- `domain/repositories.go` - Search criteria updates
- `domain/rent_payment.go` - Check for any tenant references

**Rental Module Application (8 files):**
- `services/renter_profile_service.go` → `services/renter_service.go`
- `services/lease_service.go` - Request/response types, validation
- `services/reminder_service.go` - Variable names
- `services/document_service.go` - Method calls
- `services/integration_service.go` - Field references
- Test files (3+)

**Rental Module Infrastructure (6 files):**
- `repositories/renter_profile_repository.go` → `repositories/renter_repository.go`
- `repositories/lease_repository.go` - Column references, add preload methods
- `repositories/statistics_repository.go`
- `events/event_publisher.go`
- Integration tests

**Rental Module Presentation (4 files):**
- `handlers/renter_profile_handler.go` → `handlers/renter_handler.go`
- `handlers/lease_handler.go`
- `handlers/renter_identity_handler.go`
- `routes/rental_routes.go`

**Invoice Module (6 files):**
- `domain/invoice.go` - **Critical**: `TenantUserID` → `RenterID`
- `domain/repositories.go`
- `domain/events.go`
- `services/invoice_service.go`
- `handlers/types.go`
- `handlers/pdf_event_handler.go`

**Maintenance Module (3 files):**
- `services/rental_integration_service.go`
- `adapters/rental_service_adapter.go`

**Import Module (1 file):**
- `processors/lease_import_processor.go`

**Messaging Module (1 file):**
- `email_notification_adapter.go`

**gRPC (2 files):**
- `proto/rental/v1/activation.proto`
- Regenerate `activation.pb.go`

### Frontend Files to Modify (15+ files)

- `services/renterApi.ts`
- `services/leaseApi.ts`
- `services/rentalPaymentApi.ts`
- `views/LeaseManagementPage.vue`
- `views/CreateLeasePage.vue`
- `views/RenterDetailPage.vue`
- `views/GenerateTerminationPage.vue`
- `e2e/crud/renters-crud.spec.ts`
- Type definitions

### Database Migrations (4 files)

1. `20251217000001_rename_renter_profiles_to_renters.sql`
2. `20251217000002_lease_reference_renter_id.sql` - **Critical**
3. `20251217000003_invoice_reference_renter_id.sql` - **Critical**
4. `20251217000004_rename_tenant_responsibilities.sql`

---

## Migration Strategy

### Phase 1: Create Renter Records (Pre-requisite)

Ensure every user referenced by a lease has a corresponding renter record:

```sql
-- Find leases with users that don't have renter profiles
SELECT DISTINCT l.tenant_id_ref as user_id, l.tenant_id
FROM rental.leases l
LEFT JOIN rental.renters r ON l.tenant_id_ref = r.user_id AND l.tenant_id = r.tenant_id
WHERE r.id IS NULL;

-- Create missing renter records (manual or scripted)
```

### Phase 2: Backend with Backward Compatibility

1. Add new `RenterID` field alongside old `TenantUserID`
2. Accept both in requests
3. Return both in responses
4. Validate renter exists when `renter_id` provided

### Phase 3: Database Migrations

1. Run renters table migration
2. Run lease migration (populates `renter_id` from lookup)
3. Run invoice migration
4. Run lease_terms migration

### Phase 4: Frontend Update

1. Update to use new endpoints and field names
2. Change lease creation to select Renter instead of User

### Phase 5: Cleanup

1. Remove deprecated fields from backend
2. Remove backward compatibility code
3. Update documentation

---

## Special Considerations

### Keep "tenant" in These Cases

| Item | Reason |
|------|--------|
| `tenant_id` | Organization ID (multi-tenant) |
| `TenantID` in Go | Organization context |
| `c.Get("tenant_id")` | Handler org context |
| `TenantOrgID` in events | Explicitly organization |

### Data Migration Requirements

Before running migrations:
1. **All leases must have corresponding renter records**
2. **All invoices must have corresponding renter records**
3. Backup database before migration

### Foreign Key Constraints

New constraints added:
- `rental.leases.renter_id` → `rental.renters.id` (ON DELETE RESTRICT)
- `invoice.invoices.renter_id` → `rental.renters.id` (ON DELETE RESTRICT)

This prevents:
- Deleting a renter who has active leases
- Deleting a renter who has unpaid invoices

---

## Testing Requirements

### Backend Tests

- [ ] Unit tests: All entity renames
- [ ] Unit tests: FK relationship validation
- [ ] Integration tests: Lease creation with renter_id
- [ ] Integration tests: Invoice creation with renter_id
- [ ] Migration tests: Data integrity after migration

### Frontend Tests

- [ ] Unit tests: Type updates
- [ ] E2E tests: Create lease with renter selection
- [ ] E2E tests: Invoice display with renter info

### Manual Testing

- [ ] Create renter → Create lease → Verify FK
- [ ] List leases with renter data preloaded
- [ ] Generate invoice → Verify renter_id populated
- [ ] Attempt to delete renter with active lease → Should fail

---

## Risk Assessment

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Missing renter records | High | Critical | Pre-migration script to create missing renters |
| FK constraint failures | Medium | High | Test migrations on staging first |
| Breaking API clients | Medium | High | Dual field support during transition |
| Data loss | Low | Critical | Full backup before migration |

---

## Decision Required

- [ ] Approve full refactor (terminology + architecture fix)
- [ ] Approve terminology only (defer architecture fix)
- [ ] Defer entire refactor
- [ ] Reject proposal

---

## Summary of Key Changes

| Area | Before | After |
|------|--------|-------|
| **Lease references** | `User.ID` | `Renter.ID` |
| **Invoice references** | `User.ID` | `Renter.ID` |
| **Entity name** | `RenterProfile` | `Renter` |
| **Table name** | `renter_profiles` | `renters` |
| **API endpoint** | `/renter-profiles` | `/renters` |
| **JSON key** | `tenant_profiles` | `renters` |
| **Lease field** | `tenant_user_id` | `renter_id` |
| **Invoice field** | `tenant_user_id` | `renter_id` |
