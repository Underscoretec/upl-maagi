# Multi-Unit Property UX Design Proposal

**Version**: 1.1
**Created**: 2025-12-29
**Updated**: 2025-12-29
**Status**: ✅ Design A Selected - Implementation In Progress

---

## Executive Summary

This document analyzes current UI/UX inconsistencies in the multi-unit property implementation and proposes two alternative design approaches. The key issues identified are:

1. **Rental pricing location inconsistency** - Unclear whether pricing is at property or unit level
2. **Ownership association gaps** - No UI for unit-level ownership despite backend support
3. **Lease-renter association UX** - Missing unit selection and multi-party support in lease creation

---

## Current State Analysis

### Issue 1: Rental Pricing Inconsistency

| Layer | Field | Location | Purpose |
|-------|-------|----------|---------|
| Backend Unit | `MarketRent` | `domain/unit.go:157` | Expected rent for the unit |
| Frontend Unit | `rentAmount` | `types/property.ts:304` | Display rent (matches backend) |
| Backend Lease | `MonthlyRent` | `domain/lease.go:24` | Actual contracted rent |
| Frontend Lease | `rentAmount` | `types/lease.ts:12` | Lease rent amount |
| Backend Property | `Price` | `domain/property.go:55` | Sale price or listing price |
| Frontend Property | `price` | `types/property.ts:11` | Displayed price |

**Problem**: For multi-unit rental properties, the Property `price` field is meaningless. Users need to:
- Set market rent per unit (for advertising)
- Set actual rent per lease (may differ from market rent)

**Current Gap**: `PropertyUnitsForm.vue` doesn't allow setting `rentAmount` per unit.

---

### Issue 2: Ownership Association

**Backend supports three models** (`property.go:162-172`):

```go
OwnershipModelSingleOwner   = "single_owner"   // One owner owns all
OwnershipModelCoOwnership   = "co_ownership"   // Multiple owners share property
OwnershipModelUnitOwnership = "unit_ownership" // Each unit has its own owner (condo)
```

**Frontend types exist** (`property.ts:284-288`):
```typescript
export type OwnershipModel = 'single_owner' | 'co_ownership' | 'unit_ownership'
```

**Problem**: No UI to:
1. Select ownership model during property creation
2. Assign individual owners to units (for condo model)
3. Display unit ownership information

---

### Issue 3: Lease-Renter Association

**Backend supports** (`lease_service.go:43-55`):
```go
type CreateLeaseRequest struct {
    PropertyID  domain.ID  `json:"property_id"`
    UnitID      *domain.ID `json:"unit_id,omitempty"`  // For multi-unit
    RenterID    domain.ID  `json:"renter_id"`
    // ... plus LeaseParty support for co-renters
}
```

**Frontend lease type is missing** (`lease.ts:1-27`):
```typescript
export interface Lease {
  propertyId: string
  tenantId: string      // WRONG: Should be "renterId"
  // MISSING: unitId
  // MISSING: parties (co-renters, guarantors)
}
```

**LeaseCreateModal.vue gaps**:
- No unit dropdown for multi-unit properties
- No interface to add co-renters or guarantors
- Uses "tenant" terminology instead of "renter"

---

## Proposed Designs

### Design A: Unit-Centric Model (Recommended)

**Philosophy**: Units are the primary rentable entities. Properties are containers.

#### Core Principles

1. **Every rentable property has at least one unit**
   - Single-family home = 1 implicit unit
   - Apartment building = N explicit units
   - Mixed-use = N units of different types

2. **Pricing is ALWAYS at unit level**
   - Property `price` = sum of unit values (for sale) or informational
   - Unit `marketRent` = advertised rent
   - Lease `monthlyRent` = contracted rent (may differ)

3. **Ownership follows ownership model**
   - `single_owner`: Property owner owns all units
   - `co_ownership`: Property has multiple co-owners (shared)
   - `unit_ownership`: Each unit has its own owner (condo)

4. **Leases are ALWAYS linked to units**
   - For single-unit properties, auto-select the implicit unit
   - For multi-unit, user must select unit

#### UI Flow Changes

**Property Creation Wizard (Modified Steps)**:

```
Step 1: Basics
  - Property type, address, description
  - NEW: "Is this a multi-unit property?" toggle

Step 2: Ownership Model (NEW)
  - If multi-unit: Select ownership model
    - Single Owner (default)
    - Co-Ownership (add co-owners)
    - Unit Ownership (condo - owners per unit)

Step 3: Units
  - If single-unit: Auto-create one unit from property specs
  - If multi-unit: Add units with:
    - Unit number, type, floor
    - Bedrooms, bathrooms, area
    - NEW: Market rent
    - NEW: Owner (if unit_ownership model)

Step 4: Financials (Simplified)
  - Show summary of all unit rents
  - Property-level costs (insurance, taxes)

Step 5: Review
```

**Lease Creation Modal (Modified)**:

```
Step 1: Select Property
  - Property dropdown

Step 2: Select Unit (NEW - conditional)
  - If multi-unit property selected:
    - Show available units with:
      - Unit number, type
      - Bedrooms, bathrooms
      - Market rent (pre-fills lease rent)
      - Current status (must be "available")
  - If single-unit: Auto-select, show unit details

Step 3: Select Renter(s) (Enhanced)
  - Primary renter selection (required)
    - Search by name, email, phone
    - Or create new renter inline
  - NEW: Add Additional Parties (optional)
    - Co-renter (shared responsibility)
    - Occupant (lives there, not on lease)
    - Guarantor (financial backup)
    - Co-signer (signs but doesn't live there)

Step 4: Lease Terms
  - Rent amount (pre-filled from unit market rent)
  - Start/end dates
  - Security deposit
  - Other terms

Step 5: Review & Create
```

#### Data Model Changes (Frontend Types)

```typescript
// types/lease.ts - UPDATED
export interface Lease {
  id: string
  propertyId: string
  unitId: string           // ADDED: Required for all leases
  renterId: string         // RENAMED: from tenantId
  landlordId: string       // ADDED
  parties?: LeaseParty[]   // ADDED: Co-renters, guarantors
  // ... rest unchanged
}

export interface LeaseParty {
  id: string
  leaseId: string
  renterId: string
  renterName?: string
  renterEmail?: string
  role: PartyRole
  isPrimary: boolean
  isFinanciallyResponsible: boolean
  isOccupant: boolean
  addedAt: string
}

export type PartyRole =
  | 'primary_renter'
  | 'co_renter'
  | 'occupant'
  | 'guarantor'
  | 'cosigner'
  | 'authorized_agent'

// types/property.ts - UPDATED
export interface Unit {
  // ... existing fields
  marketRent: MoneyAmount    // RENAMED: from rentAmount (clarity)
  ownerId?: string           // Already exists, ensure UI support
  ownerName?: string         // ADDED: for display
}

export interface MoneyAmount {
  amount: number
  currency: string
}
```

#### Advantages

- **Consistent model**: All leases reference units
- **Clear pricing hierarchy**: Unit market rent -> Lease actual rent
- **Flexible ownership**: Supports all ownership models cleanly
- **Scalable**: Works for 1 unit to 1000 units

#### Disadvantages

- **Migration complexity**: Existing single-unit properties need implicit unit creation
- **Slightly more steps**: Single-property owners see unit step (can be minimized)

---

### Design B: Progressive Disclosure Model

**Philosophy**: Keep it simple for simple cases, enable complexity when needed.

#### Core Principles

1. **Single-unit properties behave like today**
   - No unit concept exposed
   - Pricing at property level
   - Lease links directly to property

2. **Multi-unit properties unlock additional features**
   - Unit management appears only when `isMultiUnit = true`
   - Ownership model selector only for multi-unit
   - Unit selection in lease only for multi-unit

3. **Pricing adapts to property type**
   - Single-unit: Property `price` is the rent/sale price
   - Multi-unit: Property `price` is informational, unit `marketRent` is actual

4. **Leases adapt to property type**
   - Single-unit: `unitId` is null, lease links to property
   - Multi-unit: `unitId` required, lease links to unit

#### UI Flow Changes

**Property Creation Wizard**:

```
Step 1: Basics
  - Property type, address, description
  - "Property Style" selector:
    - Single Unit (house, apartment, etc.)
    - Multi-Unit Building (apartments, condos)
    - Mixed-Use (commercial + residential)

Step 2: Details (Conditional)
  - If Single Unit:
    - Bedrooms, bathrooms, area
    - Rental price (or sale price)
    - Owner selection

  - If Multi-Unit:
    - Building-level details (total floors, common areas)
    - Ownership model selector
    - Owner(s) based on model

Step 3: Units (Multi-Unit Only)
  - Add units with all details including market rent
  - If unit_ownership: Assign owner per unit

Step 4: Review
```

**Lease Creation Modal**:

```
Step 1: Select Property
  - Property dropdown
  - Show property type indicator (single/multi)

Step 2: Select Unit (Multi-Unit Properties Only)
  - Appears only if selected property is multi-unit
  - List available units

Step 3: Select Tenant (Simplified Term)
  - Single tenant selector
  - "Add more people to this lease" expandable section
    - Opens party management interface

Step 4: Terms
  - Rent (pre-filled from property or unit)
  - Dates, deposit, etc.
```

#### Data Model Changes (Frontend Types)

```typescript
// types/lease.ts - UPDATED (backward compatible)
export interface Lease {
  id: string
  propertyId: string
  unitId?: string          // ADDED: Optional (null for single-unit)
  tenantId: string         // KEEP: backward compatible
  renterId?: string        // ADDED: alias for tenantId (preferred)
  parties?: LeaseParty[]   // ADDED: Optional
  // ... rest unchanged
}

// types/property.ts - UPDATED
export interface Property {
  // ... existing fields
  isMultiUnit: boolean     // Already exists
  ownershipModel?: OwnershipModel  // Already exists
  units?: Unit[]           // ADDED: Embedded units for convenience
}

export interface Unit {
  // ... existing fields
  rentAmount?: number      // KEEP: existing name
  currency?: string
  ownerId?: string
}
```

#### Advantages

- **Backward compatible**: Existing single-unit workflows unchanged
- **Lower learning curve**: Simple properties stay simple
- **Gradual adoption**: Users can upgrade to multi-unit when ready

#### Disadvantages

- **Dual code paths**: More conditional logic in UI
- **Inconsistent model**: Single-unit and multi-unit behave differently
- **Technical debt**: Two patterns to maintain

---

## Comparison Matrix

| Aspect | Design A (Unit-Centric) | Design B (Progressive) |
|--------|------------------------|------------------------|
| **Consistency** | High - One model for all | Medium - Two models |
| **Simplicity (single-unit)** | Medium - Extra step | High - Same as today |
| **Scalability** | High - Same model scales | Medium - May diverge |
| **Migration effort** | Medium - Create implicit units | Low - Minimal changes |
| **Maintenance** | Lower - One code path | Higher - Conditional logic |
| **User mental model** | Clear - Units are rentable | Mixed - Property vs unit |

---

## Lease-Renter Association UI Flows

### Current Flow (Problematic)

```
1. User clicks "Create Lease"
2. Modal opens with:
   - Property dropdown (required)
   - Tenant search (uses wrong ID)
   - Date pickers
   - Rent amount (manual entry)
3. No unit selection for multi-unit properties
4. No way to add co-renters or guarantors
5. Submit creates lease
```

### Proposed Flow (Design A)

```
1. User clicks "Create Lease"
2. Step 1 - Property:
   - Property dropdown
   - If multi-unit: Show unit count badge

3. Step 2 - Unit (if multi-unit):
   - Grid/list of available units
   - Each unit shows: Number, Type, Beds/Baths, Market Rent
   - Click to select, highlights selected
   - "No available units" message if all rented

4. Step 3 - Renters:
   - Primary Renter (required):
     - Search existing renters
     - Or "+ Create New Renter" button
   - Additional Parties (expandable):
     - "+ Add Co-Renter"
     - "+ Add Guarantor"
     - "+ Add Occupant"
     - Each opens a mini-form with role selector

5. Step 4 - Terms:
   - Rent amount (pre-filled from unit market rent)
   - Can adjust up/down
   - Start/End dates
   - Security deposit
   - Payment day

6. Step 5 - Review:
   - Summary card showing:
     - Property + Unit
     - All parties with roles
     - Financial summary
   - "Create Lease" button
```

### Proposed Flow (Design B)

```
1. User clicks "Create Lease"
2. Modal opens (single page, sections expand as needed):

   Section A - Property:
   - Property dropdown
   - IF multi-unit selected:
     - Unit dropdown appears below
     - Shows only "available" units

   Section B - Tenant:
   - Primary tenant search
   - "Add more people?" link (collapsed by default)
     - Expands to show party management

   Section C - Terms:
   - Rent amount (pre-filled)
   - Dates
   - Deposit

3. "Create Lease" button at bottom
```

---

## Recommendation

**Design A (Unit-Centric)** is recommended for the following reasons:

1. **Architectural clarity**: One consistent model reduces bugs and confusion
2. **Future-proof**: Handles growth from single-family to large portfolios
3. **Cleaner codebase**: Single code path instead of conditionals everywhere
4. **Better data model**: Aligns frontend with backend which already uses unit-centric model

The migration cost is acceptable:
- Existing single-unit properties get an auto-created "primary" unit
- UI can minimize unit step for single-unit properties (auto-select)
- Terminology change (tenant -> renter) can be gradual

---

## Next Steps

1. ✅ **Review this proposal** with stakeholders
2. ✅ **Choose a design** (A or B) - **Design A selected**
3. ✅ **Update frontend types** to match backend (especially lease.ts)
4. ✅ **Implement unit selection** in LeaseCreateModal
5. ✅ **Implement party management** UI
6. ⏳ **Add ownership model** selector to property wizard
7. ✅ **Add market rent** field to unit form
8. ⏳ **Test end-to-end** flows

---

## Appendix: Type Alignment Checklist

### Frontend -> Backend Mapping Required

| Frontend Type | Field | Backend Field | Status |
|--------------|-------|---------------|--------|
| Lease | `tenantId` | `RenterID` | ✅ ADDED `renterId` (kept tenantId for isolation) |
| Lease | - | `UnitID` | ✅ ADDED `unitId` |
| Lease | - | `LandlordID` | ✅ ADDED `landlordId` |
| Lease | - | `Parties` | ✅ ADDED `parties: LeaseParty[]` |
| Unit | `rentAmount` | `MarketRent` | ✅ ADDED `marketRent: MoneyAmount` |
| CreateLeaseRequest | `tenantId` | `RenterID` | ✅ ADDED `renterId` |
| CreateLeaseRequest | - | `UnitID` | ✅ ADDED `unitId` |

### API Endpoints to Verify

- `POST /api/v1/rental/leases` - Ensure accepts `unit_id` and `parties`
- `GET /api/v1/rental/leases/:id/parties` - Party listing
- `POST /api/v1/rental/leases/:id/parties` - Add party
- `DELETE /api/v1/rental/leases/:id/parties/:partyId` - Remove party

---

## Implementation Notes (Design A Selected)

### Decision: 2025-12-29

**Design A (Unit-Centric Model)** was selected for implementation.

**User Feedback**: Careful distinction between `tenantId` (multi-tenancy isolation - agency ID) and `renterId` (person renting the property). Both fields are kept where appropriate:
- `tenantId` - Required for multi-tenancy isolation (do not rename/remove)
- `renterId` - New preferred field for the person renting (added alongside)

### Completed Implementation

#### 1. Type Updates (`frontend/maagi-ui/src/types/`)

**lease.ts** - Updated with:
- ✅ `unitId?: string` - Unit reference for multi-unit properties
- ✅ `unitNumber?: string` - Display convenience
- ✅ `renterId?: string` - New preferred field for renter
- ✅ `renterName?, renterEmail?, renterPhone?` - Renter display fields
- ✅ `landlordId?: string, landlordName?: string` - Landlord reference
- ✅ `parties?: LeaseParty[]` - Multi-party support
- ✅ `sendPortalInvite?: boolean` - Portal invite option
- ✅ `LeaseParty` interface with full role support
- ✅ `PartyRole` type: primary_renter, co_renter, occupant, guarantor, cosigner, authorized_agent
- ✅ `AddLeasePartyRequest` and `UpdateLeasePartyRequest` interfaces
- ✅ Deprecation comments on legacy `tenantId`, `tenantName`, etc.

**property.ts** - Updated with:
- ✅ `MoneyAmount` interface: `{ amount: number, currency: string }`
- ✅ `Unit.marketRent?: MoneyAmount` - New preferred field for market rent
- ✅ `Unit.rentAmount?, currency?` marked as deprecated
- ✅ `Unit.currentLeaseId?, currentRenterId?, currentRenterName?` - Occupancy info
- ✅ `Unit.ownerId?, ownerName?` - Unit ownership support
- ✅ `CreateUnitRequest.marketRent?: MoneyAmount` - New field

#### 2. LeaseCreateModal (`src/components/leases/LeaseCreateModal.vue`)

- ✅ Dynamic step calculation based on property type (multi-unit adds unit selection step)
- ✅ Unit selection step with available units display
- ✅ Multi-party management UI (add co-renters, guarantors, etc.)
- ✅ Portal invite toggle
- ✅ Market rent pre-fill from selected unit
- ✅ Renter interface (distinct from multi-tenancy tenant)
- ✅ Form data includes: `unitId`, `renterId`, `landlordId`, `parties`, `sendPortalInvite`

#### 3. PropertyUnitsForm (`src/features/properties/components/forms/PropertyUnitsForm.vue`)

- ✅ Market rent field with amount and currency
- ✅ `marketRent: MoneyAmount` structure
- ✅ Currency selector (XOF, USD, EUR)
- ✅ Display market rent in unit list with green highlight
- ✅ `formatCurrency()` helper function

#### 4. PropertyUnitsTab (`src/features/properties/components/tabs/PropertyUnitsTab.vue`)

- ✅ Display market rent with fallback to legacy rentAmount
- ✅ Form uses `marketRent` object for create/edit
- ✅ Computed properties for v-model binding (marketRentAmount, marketRentCurrency)
- ✅ Backward compatibility with legacy rentAmount/currency

#### 5. i18n Translations

**English (`src/locales/enhanced/en/`):**
- ✅ `leases.json`: selectUnit, renters, primaryRenter, additionalParties, addParty, portalInvite, sendPortalInvite, parties.*
- ✅ `properties.json`: units.marketRent, units.marketRentDescription

**French (`src/locales/enhanced/fr/`):**
- ✅ `leases.json`: Full French translations for all new lease keys
- ✅ `properties.json`: units.marketRent, units.marketRentDescription

### Remaining Work

1. **Backend API verification** - Ensure endpoints accept new fields
2. **Ownership model UI** - Add selector to PropertyCreationWizard
3. **Unit owner assignment** - UI for condo-style ownership
4. **E2E testing** - Test complete flows with multi-unit properties
5. **Data migration** - Create implicit units for existing single-unit properties

### Technical Notes

- TypeScript check passes with no errors
- Backward compatibility maintained:
  - Legacy `tenantId` kept for multi-tenancy isolation
  - Legacy `rentAmount/currency` supported with fallback
- All changes follow existing patterns in codebase
