# Lease Import Template Analysis

**Date**: 2024-12-20
**Status**: Analysis Complete
**Template**: `maagi-leases-template-1220.csv`

## Overview

This document analyzes the current lease import template, explains the purpose of each field, and identifies issues with the current implementation that need to be addressed.

## Template Fields Analysis

### CSV Header
```csv
property_id,tenant_user_id,landlord_id,monthly_rent,security_deposit,currency,start_date,end_date,payment_day,one_time_fees,recurring_fees,utilities_included,pets_allowed
```

---

## Field Definitions

### Required Fields

| Field | Type | Description | Example | Notes |
|-------|------|-------------|---------|-------|
| `property_id` | UUID | ID of the property being leased | `550e8400-e29b-41d4-a716-446655440000` | Must reference an existing property in the system |
| `tenant_user_id` | UUID | **DEPRECATED** - ID of the renter/tenant | `550e8400-e29b-41d4-a716-446655440001` | See "Critical Issues" section below |
| `landlord_id` | UUID | ID of the property owner | `550e8400-e29b-41d4-a716-446655440002` | References the Owner entity (not User) |
| `monthly_rent` | Integer | Monthly rent amount in minor units (cents/centimes) | `500000` | 500000 XOF = 5,000.00 XOF |
| `security_deposit` | Integer | Security deposit amount in minor units | `1000000` | 1000000 XOF = 10,000.00 XOF |
| `start_date` | Date | Lease start date | `2024-01-01` | Format: YYYY-MM-DD |
| `end_date` | Date | Lease end date | `2024-12-31` | Must be after start_date |

### Optional Fields

| Field | Type | Default | Description | Example |
|-------|------|---------|-------------|---------|
| `currency` | String | `XOF` | Currency code (ISO 4217) | `XOF`, `EUR`, `USD` |
| `payment_day` | Integer | `1` | Day of month rent is due (1-28) | `1`, `15` |
| `one_time_fees` | String | Empty | One-time fees (see format below) | `Application Fee:50000:false` |
| `recurring_fees` | String | Empty | Recurring fees (see format below) | `Maintenance:25000:monthly` |
| `utilities_included` | String | Empty | Comma-separated list of utilities | `water,electricity` |
| `pets_allowed` | Boolean | `false` | Whether pets are allowed | `true`, `false`, `1`, `0` |

---

## Field Format Details

### One-Time Fees Format
```
name:amount:refundable;name:amount:refundable
```

**Components:**
- `name`: Fee name (string, required)
- `amount`: Amount in minor units (integer, required)
- `refundable`: Whether fee is refundable (boolean: `true`/`false`/`1`/`0`, optional - defaults to `false`)

**Examples:**
```
Application Fee:50000:false
Key Deposit:20000:true
Application Fee:50000:false;Key Deposit:20000:true
```

### Recurring Fees Format
```
name:amount:frequency;name:amount:frequency
```

**Components:**
- `name`: Fee name (string, required)
- `amount`: Amount in minor units (integer, required)
- `frequency`: Payment frequency (required) - one of:
  - `monthly`
  - `quarterly`
  - `annually`

**Examples:**
```
Maintenance:25000:monthly
Garbage:10000:monthly
Maintenance:25000:monthly;Garbage:10000:monthly;Parking:100000:quarterly
```

---

## Critical Issues with Current Implementation

### Issue 1: `tenant_user_id` Field Confusion

**Problem**: The field name `tenant_user_id` is confusing and technically incorrect.

**Current Implementation** (from `lease_import_processor.go`):
```go
{
    Name:        "tenant_user_id",
    DisplayName: "Tenant User ID",
    Required:    true,
    DataType:    "uuid",
    Description: "ID of the tenant user",
}
```

**Reality**: This field should reference a **Renter** entity, not a User. Looking at `CreateLeaseRequest`:
```go
type CreateLeaseRequest struct {
    RenterID     domain.ID `json:"renter_id" binding:"required"` // ID of the renter (from renters table)
    TenantUserID domain.ID `json:"tenant_user_id"`               // Deprecated: Use renter_id instead
}
```

**The service already marks `TenantUserID` as deprecated** and has a compatibility method:
```go
func (r *CreateLeaseRequest) GetRenterID() domain.ID {
    if !r.RenterID.IsZero() {
        return r.RenterID
    }
    return r.TenantUserID // Fallback for backward compatibility
}
```

**Recommendation**:
1. Rename the CSV field from `tenant_user_id` to `renter_id`
2. Keep backward compatibility by accepting both field names during import
3. Update template documentation to use `renter_id`

### Issue 2: `landlord_id` Field Semantics

**Problem**: The field is named `landlord_id` but it's ambiguous whether this refers to:
- An **Owner** entity ID (from the owners module)
- A **User** entity ID (from the user management module)

**Current Implementation** (from `lease.go`):
```go
LandlordID domain.ID `json:"landlord_id" gorm:"type:uuid;not null;index"` // User ID of the landlord
```

**The comment says "User ID"** but in practice, this typically references the **Owner** who owns the property.

**Recommendation**:
1. Clarify the relationship - should this be `owner_id` (FK to owners table)?
2. If it must be a User ID, should the system auto-resolve from the property's owner?
3. Consider making this optional and deriving from the property's owner relationship

### Issue 3: No Validation Against Existing Entities

**Problem**: The current import processor validates UUID format but does NOT verify that:
- The `property_id` exists in the database
- The `tenant_user_id` / `renter_id` exists
- The `landlord_id` / `owner_id` exists
- The property is available for leasing (not already leased)

**Current Validation** (from `lease_import_processor.go`):
```go
// Only validates UUID format, not existence
if _, err := domain.ParseID(value); err != nil {
    errors = append(errors, importDomain.ValidationError{...})
}
```

**Recommendation**:
Add entity existence validation in `PreProcess` or `ValidateRecord`:
```go
// Check property exists
property, err := propertyService.GetByID(ctx, propertyID)
if err != nil {
    return ValidationError{Field: "property_id", Message: "Property not found"}
}

// Check renter exists
renter, err := renterService.GetByID(ctx, renterID)
if err != nil {
    return ValidationError{Field: "renter_id", Message: "Renter not found"}
}
```

---

## Entity Relationships

```
┌─────────────────┐     ┌─────────────────┐
│    Property     │     │     Owner       │
│  (property_id)  │────▶│   (owner_id)    │
└────────┬────────┘     └─────────────────┘
         │                      ▲
         │                      │
         ▼                      │ landlord_id should reference
┌─────────────────┐             │
│     Lease       │─────────────┘
│   (lease_id)    │
└────────┬────────┘
         │
         │ renter_id (currently tenant_user_id)
         ▼
┌─────────────────┐     ┌─────────────────┐
│     Renter      │────▶│      User       │
│   (renter_id)   │     │   (user_id)     │
└─────────────────┘     └─────────────────┘
```

---

## Recommended Template Changes

### Current Template (Confusing)
```csv
property_id,tenant_user_id,landlord_id,monthly_rent,...
```

### Proposed Template (Clear)
```csv
property_id,renter_id,owner_id,monthly_rent,...
```

Or with alternative lookup methods:
```csv
property_id,renter_email,owner_email,monthly_rent,...
```

---

## Implementation Recommendations

### Phase 1: Immediate Fixes

1. **Update field descriptions** in `GetTemplate()` to clarify:
   - `tenant_user_id` = ID from the `renters` table (not users)
   - `landlord_id` = ID from the `owners` table (not users)

2. **Add entity existence validation** before processing

3. **Improve error messages** to guide users on where to find these IDs

### Phase 2: Template Improvements

1. **Support alternative identifiers**:
   - Allow `renter_email` as lookup key
   - Allow `owner_email` as lookup key
   - Allow `property_code` as lookup key (human-readable)

2. **Add field aliases** for backward compatibility:
   ```go
   // Accept both old and new field names
   renterID := record["renter_id"]
   if renterID == "" {
       renterID = record["tenant_user_id"] // Backward compatibility
   }
   ```

3. **Auto-derive landlord from property** (optional):
   - If `owner_id`/`landlord_id` is empty, derive from property's owner

### Phase 3: Workflow Integration

1. **Pre-requisite validation**:
   - Renter must exist (import renters first)
   - Property must exist and be available
   - Owner must exist

2. **Import ordering documentation**:
   ```
   Recommended Import Order:
   1. Owners (creates owner_id references)
   2. Properties (creates property_id references, links to owners)
   3. Renters (creates renter_id references)
   4. Leases (links properties, renters, and owners)
   ```

---

## Sample Import File

### Using UUIDs (Current Approach)
```csv
property_id,tenant_user_id,landlord_id,monthly_rent,security_deposit,currency,start_date,end_date,payment_day,one_time_fees,recurring_fees,utilities_included,pets_allowed
550e8400-e29b-41d4-a716-446655440000,550e8400-e29b-41d4-a716-446655440001,550e8400-e29b-41d4-a716-446655440002,500000,1000000,XOF,2024-01-01,2024-12-31,1,Application Fee:50000:false;Key Deposit:20000:true,Maintenance:25000:monthly,"water,electricity",false
```

### Proposed Alternative (Using Email Lookups)
```csv
property_code,renter_email,owner_email,monthly_rent,security_deposit,currency,start_date,end_date,payment_day
PROP-001,renter@example.com,owner@example.com,500000,1000000,XOF,2024-01-01,2024-12-31,1
```

---

## Validation Rules Summary

| Field | Required | Validation |
|-------|----------|------------|
| `property_id` | Yes | Valid UUID, property must exist, property not already leased |
| `tenant_user_id`/`renter_id` | Yes | Valid UUID, renter must exist |
| `landlord_id`/`owner_id` | Yes | Valid UUID, owner must exist |
| `monthly_rent` | Yes | Positive integer |
| `security_deposit` | Yes | Non-negative integer |
| `currency` | No | Valid ISO 4217 code (default: XOF) |
| `start_date` | Yes | Valid date (YYYY-MM-DD) |
| `end_date` | Yes | Valid date (YYYY-MM-DD), must be after start_date |
| `payment_day` | No | Integer 1-28 (default: 1) |
| `one_time_fees` | No | Valid format: `name:amount:refundable;...` |
| `recurring_fees` | No | Valid format: `name:amount:frequency;...` |
| `utilities_included` | No | Comma-separated strings |
| `pets_allowed` | No | Boolean (default: false) |

---

## Renter Import: Separate vs Combined with Lease

Currently, the Bulk Import Wizard only supports importing:
1. Property Owners
2. Properties
3. Lease Agreements

**There is no option to import Renters separately.** This raises the question: should renter data be imported separately or combined with the lease import?

### Option 1: Keep Separate (Recommended)

Import renters as a separate entity type before importing leases.

**Pros:**
| Benefit | Description |
|---------|-------------|
| **Clear data ownership** | Renter entity owns personal data (contact, emergency contacts, employment) independent of lease |
| **One renter, multiple leases** | A renter can have historical leases, renewals, or move to different properties |
| **Reusable data** | Same renter can be linked to multiple lease imports without data duplication |
| **Cleaner validation** | Each entity validates independently; errors are easier to diagnose |
| **Follows DDD principles** | Renters are an aggregate root, not a subordinate of Lease |
| **Existing prospects workflow** | Prospects become renters; import supports this workflow |
| **Entity lifecycle** | Renters have their own status (active, inactive, screening) independent of lease |

**Cons:**
| Drawback | Description |
|----------|-------------|
| **Two-step import** | Users must import renters first, then leases (adds friction) |
| **ID management** | Users need to track renter IDs to reference in lease import |
| **More complex for simple cases** | If importing a single lease, separate import is overkill |

### Option 2: Combined Import (Renter + Lease in One)

Include renter data directly in the lease import CSV.

**Pros:**
| Benefit | Description |
|---------|-------------|
| **Single import step** | Convenient for initial data migration |
| **Less ID management** | No need to track renter IDs separately |
| **Simpler for basic cases** | Quick onboarding for small portfolios |

**Cons:**
| Drawback | Description |
|----------|-------------|
| **Data duplication** | Same renter's data repeated if they have multiple leases |
| **Complex CSV** | Many more columns (renter personal info + lease terms + fees) |
| **Harder error handling** | Which part failed - renter creation or lease creation? |
| **Lost relationships** | Can't easily link same renter across imports |
| **Breaks DDD** | Conflates two separate aggregates into one import |
| **Inflexible** | Can't import renters who don't have active leases yet (prospects who became renters) |

### Option 3: Hybrid Approach (Best of Both)

Support both modes:
1. **Reference mode**: Lease CSV references existing `renter_id` (current behavior)
2. **Inline mode**: Lease CSV includes renter fields; system creates/matches renter automatically

**Pros:**
| Benefit | Description |
|---------|-------------|
| **Flexibility** | Users choose based on their data situation |
| **Backward compatible** | Existing CSV format still works |
| **Auto-matching** | Can match existing renters by email to avoid duplicates |
| **Best migration path** | Complex portfolios use reference mode; simple ones use inline |

**Cons:**
| Drawback | Description |
|----------|-------------|
| **Implementation complexity** | More logic in processor |
| **Ambiguous behavior** | What if inline data conflicts with existing renter? |
| **Template confusion** | Two different CSV formats for same entity type |

---

## Recommendation

**Implement Option 1 (Separate Renter Import)** with these enhancements:

1. **Add "Renters" to Bulk Import Wizard** as a fourth import type
2. **Update lease import to use `renter_id` or `renter_email`** as lookup
3. **Document the import order**: Owners → Properties → Renters → Leases
4. **Auto-lookup by email**: If `renter_email` is provided instead of `renter_id`, lookup existing renter

### Proposed Import Order

```
┌─────────────────────────────────────────────────────────────┐
│                    Import Workflow                          │
├─────────────────────────────────────────────────────────────┤
│  Step 1: Import Owners                                      │
│  ├── Creates owner_id references                            │
│  └── Links to: owner_email (unique)                         │
│                                                              │
│  Step 2: Import Properties                                   │
│  ├── Creates property_id references                         │
│  ├── Links to: owner_id (from step 1)                       │
│  └── Can use: owner_email for lookup                        │
│                                                              │
│  Step 3: Import Renters                                      │
│  ├── Creates renter_id references                           │
│  └── Links to: renter_email (unique)                        │
│                                                              │
│  Step 4: Import Leases                                       │
│  ├── Links to: property_id (from step 2)                    │
│  ├── Links to: renter_id or renter_email (from step 3)      │
│  └── Links to: owner_id or owner_email (from step 1)        │
└─────────────────────────────────────────────────────────────┘
```

### Renter Import Template (Proposed)

| Field | Required | Description |
|-------|----------|-------------|
| `email` | Yes | Unique identifier |
| `first_name` | Yes | First name |
| `last_name` | Yes | Last name |
| `phone` | No | Primary phone |
| `date_of_birth` | No | DOB for verification |
| `id_type` | No | Government ID type |
| `id_number` | No | Government ID number (encrypted) |
| `employer_name` | No | Current employer |
| `monthly_income` | No | Monthly income for screening |
| `emergency_contact_name` | No | Emergency contact |
| `emergency_contact_phone` | No | Emergency contact phone |

---

## Related Documentation

- [Bulk Import Refactoring Proposal](./bulk-import-refactoring-proposal.md)
- [Property Import with Flexible Address](./PROPERTY_IMPORT_FLEXIBLE_ADDRESS.md)
- [Event-Driven Processing](./event-driven-processing.md)
