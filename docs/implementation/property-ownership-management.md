# Property Ownership Management

## Overview

The `owner.property_owners` table is the junction table that links properties to their owners. This document explains how this table gets populated and maintained in the MAAGI system.

## Current State

### Existing Infrastructure

1. **Database Table**: `owner.property_owners`
   - Location: `owner` schema
   - Purpose: Many-to-many relationship between owners and properties
   - Supports: Multiple owners per property, percentage-based ownership

2. **Repository**: `PropertyOwnerRepository`
   - Location: `internal/modules/owner/infrastructure/repositories/property_owner_repository.go`
   - Methods: Create, Update, Delete, FindByProperty, FindByOwner, etc.

3. **Domain Entity**: `PropertyOwner`
   - Tracks ownership percentage, acquisition date, active status
   - Supports primary owner designation

### Current Gap

**The property creation flow does NOT automatically create `property_owners` records.**

When a property is created via `PropertyService.CreateProperty()`:
- Property is saved with an `OwnerID` field
- `property_owners` table is NOT populated
- Owner portal queries fail because they rely on `property_owners` table

## Recommended Implementation Approaches

### Approach 1: Event-Driven (Recommended for Production)

**When**: Property is created or ownership changes
**How**: Use domain events to trigger ownership record creation

#### Implementation Steps:

1. **Enhance PropertyRegistered Event Handler**
   ```go
   // File: internal/modules/property/infrastructure/events/property_event_handlers.go

   type PropertyRegisteredHandler struct {
       logger domain.Logger
       propertyOwnerRepo interfaces.PropertyOwnerRepository
   }

   func (h *PropertyRegisteredHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
       // Extract property details from event
       propertyID := event.GetAggregateID()
       payload := event.GetPayload()

       // Create initial property ownership record
       ownership := &ownerDomain.PropertyOwner{
           ID: domain.NewID(),
           TenantID: event.GetTenantID(),
           PropertyID: propertyID,
           OwnerID: payload.OwnerID, // from event payload
           OwnershipPercentage: 100.0, // default full ownership
           IsPrimaryOwner: true,
           IsActive: true,
           AcquisitionDate: time.Now(),
           CreatedBy: payload.CreatedBy,
       }

       return h.propertyOwnerRepo.Create(ctx, ownership)
   }
   ```

2. **Update Property Service to Emit Events**
   ```go
   // Ensure PropertyRegistered event includes owner information
   property.AddEvent(domain.NewPropertyRegisteredEvent(
       property.ID,
       property.TenantID,
       property.OwnerID, // ← Include this
       property.CreatedBy,
   ))
   ```

**Pros**:
- Decoupled, follows DDD principles
- Easy to add additional logic (notifications, audit logs)
- Scalable for multiple ownership scenarios

**Cons**:
- Requires event bus to be working
- Slightly more complex to trace

### Approach 2: Direct Creation in Service (Simpler for MVP)

**When**: Immediately after property creation
**How**: Call PropertyOwnerRepository directly from PropertyService

#### Implementation:

```go
// File: internal/modules/property/application/services/property_service.go

type PropertyService struct {
    propertyRepo      propertyDomain.PropertyRepository
    propertyOwnerRepo ownerInterfaces.PropertyOwnerRepository // ← Add this
    propertyCodeService *PropertyCodeService
    eventBus          domain.EventBus
}

func (s *PropertyService) CreateProperty(ctx context.Context, req CreatePropertyRequest, createdBy, tenantID domain.ID) (*PropertyResponse, error) {
    // ... existing property creation code ...

    // Save property
    if err := s.propertyRepo.Create(ctx, property); err != nil {
        return nil, fmt.Errorf("failed to save property: %w", err)
    }

    // Create initial ownership record
    ownership := &ownerDomain.PropertyOwner{
        ID: domain.NewID(),
        TenantID: tenantID,
        PropertyID: property.ID,
        OwnerID: req.OwnerID,
        OwnershipPercentage: 100.0, // Default full ownership
        IsPrimaryOwner: true,
        IsActive: true,
        AcquisitionDate: time.Now(),
        CreatedBy: createdBy,
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }

    if err := s.propertyOwnerRepo.Create(ctx, ownership); err != nil {
        // Property was created but ownership failed
        // Consider rollback or compensating transaction
        return nil, fmt.Errorf("failed to create property ownership: %w", err)
    }

    return &PropertyResponse{Property: property}, nil
}
```

**Pros**:
- Simpler to understand and debug
- Immediate consistency
- No dependency on event bus

**Cons**:
- Couples property and owner modules
- Less flexible for complex workflows
- Harder to extend with additional logic

### Approach 3: Database Trigger (Not Recommended)

Create a PostgreSQL trigger on `property.properties` to auto-create ownership records.

**Pros**: Guaranteed consistency

**Cons**:
- Logic in database, harder to test/maintain
- Goes against DDD principles
- Difficult to customize per use case

## Additional Operations Needed

### 1. Bulk Property Assignment API

For agency staff to assign properties to owners:

```go
// POST /api/v1/properties/{id}/owners
type AssignPropertyOwnerRequest struct {
    OwnerID             domain.ID `json:"owner_id"`
    OwnershipPercentage float64   `json:"ownership_percentage"`
    IsPrimaryOwner      bool      `json:"is_primary_owner"`
    AcquisitionDate     time.Time `json:"acquisition_date"`
}
```

### 2. Ownership Transfer API

For transferring property ownership:

```go
// PUT /api/v1/properties/{id}/ownership/transfer
type TransferOwnershipRequest struct {
    NewOwnerID      domain.ID `json:"new_owner_id"`
    TransferDate    time.Time `json:"transfer_date"`
    TransferReason  string    `json:"transfer_reason"`
}
```

### 3. Multi-Owner Support API

For properties with multiple owners:

```go
// POST /api/v1/properties/{id}/owners/add
type AddOwnerRequest struct {
    OwnerID             domain.ID `json:"owner_id"`
    OwnershipPercentage float64   `json:"ownership_percentage"` // Must not exceed 100% total
}
```

## Migration Strategy

### For Existing Properties

Use the migration script approach (like we did):

```sql
-- Create ownership records for existing properties
INSERT INTO owner.property_owners (
    id, tenant_id, owner_id, property_id,
    ownership_percentage, is_primary_owner, is_active,
    acquisition_date, created_at, updated_at, created_by
)
SELECT
    uuid_generate_v4(),
    p.tenant_id,
    p.owner_id,
    p.id,
    100.0, -- Full ownership
    true,  -- Primary owner
    true,  -- Active
    p.created_at, -- Use property creation date
    NOW(),
    NOW(),
    p.created_by
FROM property.properties p
LEFT JOIN owner.property_owners po ON po.property_id = p.id AND po.tenant_id = p.tenant_id
WHERE po.id IS NULL -- Only create if doesn't exist
  AND p.owner_id IS NOT NULL;
```

## Testing Considerations

1. **Unit Tests**: Mock PropertyOwnerRepository in PropertyService tests
2. **Integration Tests**: Verify property creation creates ownership record
3. **E2E Tests**: Test full property creation workflow through API
4. **Edge Cases**:
   - Property created with invalid owner ID
   - Multiple owners with percentages > 100%
   - Owner record doesn't exist yet
   - Concurrent ownership updates

## Recommendation

**For immediate implementation**: Use **Approach 2 (Direct Creation in Service)**
- Fastest to implement
- Easiest to test
- Solves the immediate problem

**For production refinement**: Migrate to **Approach 1 (Event-Driven)**
- Better architecture
- More flexible
- Easier to add features like notifications, audit logs, etc.

## Action Items

1. ✅ Create migration to populate existing property_owners records
2. ⏳ Add PropertyOwnerRepository to PropertyService dependencies
3. ⏳ Update CreateProperty to create ownership record
4. ⏳ Add integration tests for ownership creation
5. ⏳ Create API endpoints for ownership management
6. ⏳ Document ownership workflow in API documentation

## Related Files

- `internal/modules/owner/infrastructure/repositories/property_owner_repository.go`
- `internal/modules/property/application/services/property_service.go`
- `internal/modules/property/infrastructure/events/property_event_handlers.go`
- `internal/infrastructure/database/migrations/20251023000002_seed_owner_property_mappings.sql`
