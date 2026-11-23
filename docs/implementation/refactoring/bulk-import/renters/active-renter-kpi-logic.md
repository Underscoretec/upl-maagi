# Active Renter KPI Logic

This document describes how active renters are determined and counted for the agency portal dashboard KPIs.

## Overview

The renter count displayed on the agency dashboard is calculated by counting leases with specific statuses. This count represents the number of active rental agreements, not unique renters.

## Source Code Location

**File**: `internal/modules/reporting/application/services/kpi_tracker_service.go`
**Method**: `GetKPIDashboard()` (lines 385-396)

## Query Logic

```go
s.db.WithContext(ctx).
    Table("rental.leases").
    Where("rental.leases.tenant_id = ?", tenantID.UUID()).
    Where("rental.leases.status IN (?)", []string{"active", "pending"}).
    Count(&renterCount)
```

## Criteria for Counting

A renter is counted in the KPI if they have a lease in the `rental.leases` table meeting these conditions:

1. **`tenant_id`** - Must match the agency's tenant ID (multi-tenant isolation)
2. **`status`** - Must be one of:
   - `"active"` - Lease is currently in effect
   - `"pending"` - Lease is awaiting approval/signature

## Lease Status Reference

| Status | Description | Counted in KPI? |
|--------|-------------|-----------------|
| `draft` | Lease being prepared, not yet finalized | No |
| `pending` | Awaiting approval or signature | **Yes** |
| `active` | Currently in effect | **Yes** |
| `expired` | Past end date | No |
| `terminated` | Ended early (before natural expiration) | No |
| `renewed` | Replaced by a new lease | No |
| `cancelled` | Cancelled before becoming active | No |

## Lease Status Transitions

```
draft -> pending -> active -> expired
                           -> terminated
                           -> renewed

draft -> cancelled
pending -> cancelled
```

### Transition Rules

- **Draft to Pending**: When lease is signed
- **Pending to Active**: When lease is approved and start date is reached
- **Active to Expired**: When end date is passed
- **Active to Terminated**: When lease is ended early
- **Active to Renewed**: When a new lease replaces this one

## Important Considerations

### 1. Count is by Leases, Not Unique Renters

If a single renter has multiple active leases (e.g., renting multiple units), they will be counted multiple times in the KPI.

**Example**:
- Renter A has 2 active leases = counted as 2
- Renter B has 1 active lease = counted as 1
- Total KPI shows: 3

### 2. Requires Rental Module

The query depends on the `rental.leases` table. If the rental module is not initialized or the table doesn't exist, the count defaults to 0 without throwing an error.

### 3. No Date Validation

The current implementation **does not** validate lease dates against the current date. It only checks the `status` field.

**Implications**:
- A lease marked `active` that has passed its `end_date` will still be counted
- A lease marked `pending` that hasn't reached its `start_date` will be counted
- Status management relies on external processes to update statuses appropriately

### 4. Real-time Updates

The KPI tracker also supports real-time updates via the `TrackRenterCount()` method, which:
- Publishes events when renter counts change
- Uses caching to avoid unnecessary database queries
- Can track tenant-wide or property-specific counts

## Database Schema

**Table**: `rental.leases`

Key columns for KPI calculation:
- `id` - Primary key (UUID)
- `tenant_id` - Foreign key to tenant (multi-tenancy)
- `renter_id` - Foreign key to renter entity
- `property_id` - Foreign key to property
- `status` - Lease status (varchar(20))
- `start_date` - Lease start date
- `end_date` - Lease end date

## Potential Improvements

1. **Date-aware counting**: Add date validation to only count leases where:
   ```sql
   start_date <= NOW() AND end_date >= NOW()
   ```

2. **Unique renter counting**: Count distinct `renter_id` values instead of total leases

3. **Expired lease auto-update**: Background job to automatically transition `active` leases to `expired` when `end_date` is passed

## Related Files

- `internal/modules/rental/domain/lease.go` - Lease entity definition
- `internal/modules/rental/domain/lease_status.go` - Status constants and transitions
- `internal/modules/rental/domain/repositories.go` - Repository interfaces
- `internal/modules/reporting/api/handlers/kpi_handler.go` - HTTP handler for KPI endpoint
