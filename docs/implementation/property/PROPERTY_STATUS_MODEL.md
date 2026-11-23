# Property Status Model

## Overview

Properties in MAAGI have a status field that indicates their current rental/availability state. For multi-unit properties, rental statuses are **automatically calculated** based on the occupancy of their units. This document describes the status model, validation rules, and how it integrates with bulk imports.

## Property Status Values

### Rental Statuses (Automatically Calculated for Multi-Unit Properties)

| Status | Description | Automatic Calculation |
|--------|-------------|----------------------|
| `available` | All units are available for rent | All rentable units have status `available` or `reserved` |
| `partially_rented` | Some units rented, some available | Mix of occupied and available units |
| `fully_rented` | All units are occupied | All rentable units have status `rented`, `reserved`, or `owner_occupied` |
| `rented` | **Legacy** - Maps to `fully_rented` | Deprecated, kept for backward compatibility |

### Non-Rental Statuses (Manually Set)

| Status | Description | Valid Transitions |
|--------|-------------|-------------------|
| `sold` | Property has been sold, no longer managed | Cannot transition to rental statuses |
| `under_construction` | Property is being built or undergoing major renovation | Can transition to rental statuses when complete |
| `maintenance` | Temporary maintenance, units unavailable | Can transition to rental statuses when resolved |
| `inactive` | Soft-deleted, hidden from queries | Must be reactivated before changing rental status |

## Status Calculation Logic

For multi-unit properties, the property status is automatically recalculated when unit statuses change:

```go
// Pseudocode for status calculation
func CalculatePropertyStatus(units []Unit) PropertyStatus {
    totalRentable := 0
    occupied := 0

    for _, unit := range units {
        if unit.Status == "inactive" {
            continue  // Skip inactive units
        }
        totalRentable++

        if unit.Status in ["rented", "reserved", "owner_occupied"] {
            occupied++
        }
    }

    if totalRentable == 0 || occupied == 0 {
        return "available"
    } else if occupied == totalRentable {
        return "fully_rented"
    } else {
        return "partially_rented"
    }
}
```

## Status Transition Rules

### Valid Transitions

| From Status | Valid To Statuses |
|-------------|-------------------|
| `available` | All statuses |
| `partially_rented` | All statuses except `sold` directly (must terminate leases first) |
| `fully_rented` | All statuses except `sold` directly (must terminate leases first) |
| `sold` | `inactive` only |
| `under_construction` | All statuses |
| `maintenance` | All statuses |
| `inactive` | Must reactivate (set to `available`) before changing to rental statuses |

### Invalid Combinations (Enforced)

1. **Sold + Rented Units**: A sold property cannot have units with `rented` status
2. **Inactive + Rented Units**: An inactive property cannot have units with `rented` status
3. **Occupancy → Sold**: Properties with active leases (partially_rented/fully_rented) cannot be directly sold; all leases must be terminated first

## Event-Driven Status Updates

Property status is automatically updated when the following unit events occur:

| Event | Handler | Description |
|-------|---------|-------------|
| `property.unit.status_changed` | `PropertyStatusEventHandler` | Recalculates property status |
| `property.unit.occupied` | `PropertyStatusEventHandler` | Recalculates when unit becomes occupied |
| `property.unit.vacated` | `PropertyStatusEventHandler` | Recalculates when unit becomes vacant |

### Event Flow Example

```
1. Lease Activated
   ↓
2. rental.lease.activated event published
   ↓
3. UnitStatusEventHandler updates unit status to "rented"
   ↓
4. property.unit.occupied event published
   ↓
5. PropertyStatusEventHandler recalculates property status
   ↓
6. Property status updated (e.g., available → partially_rented)
```

## Bulk Import Behavior

### Property Import (CSV)

When importing properties via CSV, the following status rules apply:

1. **Default Status**: Properties are created with `available` status by default
2. **Allowed Status Values**: `available`, `partially_rented`, `fully_rented`, `rented`, `sold`, `under_construction`, `maintenance`, `inactive`
3. **Automatic Recalculation**: For multi-unit properties, rental statuses will be automatically recalculated when units are subsequently imported or modified

### Property with Units Import (CSV)

When importing multi-unit properties with their units:

1. **Property Status**: Initially set to `available`
2. **Unit Status**: Each unit can have its own status (`available`, `rented`, `owner_occupied`, `maintenance`, `renovation`, `reserved`, `inactive`)
3. **Automatic Calculation**: After import completes, the property status will be automatically calculated based on unit occupancy

### Recommended Import Workflow

1. **Import Properties First**: Import base properties (status will be `available`)
2. **Import Units**: Import units with their individual statuses
3. **Status Auto-Updates**: Property status will be automatically recalculated based on unit occupancy
4. **Manual Override**: For non-rental statuses (`sold`, `under_construction`, `maintenance`, `inactive`), update via API after import if needed

### Example CSV for Property with Units

```csv
property_title,property_type,owner_code,property_street,property_city,property_country,unit_number,unit_type,unit_status,bedrooms,bathrooms,market_rent_amount
Sunset Apartments,apartment,P-A3B5C,123 Main St,Dakar,Senegal,A101,apartment,available,2,1,150000
Sunset Apartments,apartment,P-A3B5C,123 Main St,Dakar,Senegal,A102,apartment,rented,1,1,100000
Sunset Apartments,apartment,P-A3B5C,123 Main St,Dakar,Senegal,A103,apartment,available,3,2,200000
```

After this import:
- Property "Sunset Apartments" will have status `partially_rented` (1 of 3 units rented)
- Units A101, A103 have status `available`
- Unit A102 has status `rented`

## API Endpoints

### Change Property Status

```http
PATCH /api/v1/properties/{id}/status
Content-Type: application/json

{
    "status": "maintenance",
    "reason": "Scheduled repairs"
}
```

**Validation Rules:**
- Cannot change from occupancy status to `sold` directly
- Cannot change `inactive` property to rental status (must reactivate first)
- Reason is optional but recommended for audit trail

### Recalculate Property Status (Manual)

If needed, property status can be manually recalculated:

```http
POST /api/v1/properties/{id}/recalculate-status
```

This will recalculate based on current unit statuses and emit appropriate events.

## Database Schema

```sql
-- Property status stored in property table
ALTER TYPE property.property_status ADD VALUE 'partially_rented' AFTER 'available';
ALTER TYPE property.property_status ADD VALUE 'fully_rented' AFTER 'partially_rented';

-- Note: 'rented' is kept for backward compatibility but deprecated
```

## Migration Notes

### Existing Properties

For existing properties with `rented` status:
1. `rented` will continue to work (maps internally to `fully_rented`)
2. New queries should use `fully_rented`
3. Consider running a migration to update existing `rented` → `fully_rented`

### Data Consistency

To ensure data consistency after migration:

```sql
-- Find properties with inconsistent status
SELECT p.id, p.title, p.property_status,
       COUNT(u.id) as total_units,
       COUNT(CASE WHEN u.status = 'rented' THEN 1 END) as rented_units
FROM property.properties p
LEFT JOIN property.units u ON u.property_id = p.id AND u.status != 'inactive'
WHERE p.property_status IN ('available', 'partially_rented', 'fully_rented', 'rented')
GROUP BY p.id, p.title, p.property_status
HAVING (
    (p.property_status = 'available' AND COUNT(CASE WHEN u.status = 'rented' THEN 1 END) > 0)
    OR (p.property_status = 'fully_rented' AND COUNT(CASE WHEN u.status = 'rented' THEN 1 END) < COUNT(u.id))
    OR (p.property_status = 'partially_rented' AND (COUNT(CASE WHEN u.status = 'rented' THEN 1 END) = 0 OR COUNT(CASE WHEN u.status = 'rented' THEN 1 END) = COUNT(u.id)))
);
```

## Related Files

- Domain: `internal/modules/property/domain/property.go`
- Event Handler: `internal/modules/property/application/handlers/property_status_event_handler.go`
- Unit Events: `internal/modules/property/domain/unit_events.go`
- Import Processor: `internal/modules/import/infrastructure/processors/property_import_processor.go`
- Import Processor (with units): `internal/modules/import/infrastructure/processors/property_with_units_import_processor.go`
