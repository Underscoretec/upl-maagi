# Proposal: Tax-Only Property Management

**Author:** Claude
**Date:** February 11, 2026
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §C).
**Priority:** Medium

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft"). Evidence: `engagement` module `EngagementTypeTax` + migrations `20260213000001…`. Tracked in docs/BACKLOG.md §C. |

## 1. Executive Summary

Some property owners engage an agency exclusively for **property tax management** — not for rental, maintenance, or financial management. Today, MAAGI requires a full property record with rental-oriented fields (bedrooms, bathrooms, listing status, units) to manage taxes. This proposal presents **three alternative approaches** for introducing tax-only property management, each with different trade-offs regarding model changes, migration complexity, and future flexibility.

---

## 2. Current State

### 2.1 The Three Property Management Types

An agency can manage properties for three distinct purposes. Today, MAAGI's data model is primarily designed around the **For Rent** flow, with partial support for **For Sale** and no dedicated support for **Tax Only**:

| Management Type | Purpose | Current Support | Entity Chain Used |
|----------------|---------|----------------|-------------------|
| **For Rent** | Rental management, tenant placement, rent collection | Full | Owner → Property → Unit → Lease → Renter → RenterAccount |
| **For Sale** | Sales listing, viewings, offers, closing | Partial (listings exist, no closing workflow) | Owner → Property → SalesListing → SalesOffer |
| **Tax Only** | Property tax declarations, assessments, compliance | None (requires full property record) | Owner → Property → TaxAccount (but forces unused rental structure) |

### 2.2 The Existing Hierarchy: Owner → Property → Unit → Lease → Renter

The core data model follows a strict hierarchy designed around rental management:

```
Owner (owner.owners)
│
├─ PropertyOwner (owner.property_owners)          ← join table (supports co-ownership)
│  ├─ OwnershipType: full, joint, partial, tenant_in_common
│  ├─ OwnershipPercentage: 0-100%
│  └─ IsPrimary: boolean
│
├─ OwnerAccount (financial.owner_accounts)        ← ONE per owner, spans all properties
│  ├─ Balance: what agency owes owner
│  ├─ CommissionType/Rate
│  └─ Status: active → pending_payout → payout_processing → ...
│
└─ Property (property.properties)
   ├─ PropertyType: apartment, house, building, land, commercial, ...
   ├─ PropertyStatus: available | partially_rented | fully_rented | sold | terminated | ...
   ├─ Characteristics: bedrooms, bathrooms, area, floors, parking
   ├─ Financial: purchase_price, current_value (monthly rent)
   ├─ Cadastral: lot_number, section, parcel, land_registry_ref
   │
   ├─ RentalListing (property.rental_listings)    ← FOR RENT path
   │  ├─ Status: draft → active → rented | expired | withdrawn
   │  ├─ MonthlyRent, SecurityDeposit
   │  ├─ MinLeaseTerm, MaxLeaseTerm
   │  └─ RentalApplication[] (property.rental_applications)
   │
   ├─ SalesListing (property.sales_listings)      ← FOR SALE path
   │  ├─ Status: draft → active → sold | expired | withdrawn
   │  ├─ Price, CommissionRate, MinimumOffer
   │  └─ SalesOffer[] (property.sales_offers)
   │
   ├─ TaxAccount (tax.tax_accounts)               ← TAX path (requires PropertyID FK)
   │  ├─ TaxIdentifier, Country, Jurisdiction
   │  ├─ CurrentAssessment, YearlyTaxAmount
   │  ├─ PropertyAssessments[], TaxPayments[], TaxDeclarations[]
   │  └─ ComplianceScore, IsCompliant
   │
   └─ Unit (property.units)                       ← "Everything is a Unit" model
      ├─ UnitNumber, UnitType, FloorNumber
      ├─ Status: available | rented | reserved | maintenance | inactive
      ├─ MarketRent (domain.Money)
      ├─ Bedrooms, Bathrooms, TotalArea
      │
      └─ Lease (rental.leases)                    ← one active lease per unit at a time
         ├─ LeaseNumber (e.g., "LSE-20250212-abc123")
         ├─ Status: draft → pending → active → terminated | renewed | cancelled
         ├─ MonthlyRent, SecurityDeposit
         ├─ StartDate, EndDate, SignedDate
         ├─ LeaseTerms (renewal, termination notice, late fees)
         │
         └─ Renter (rental.renters)
            ├─ RenterType: individual, company, association
            ├─ Status: active | inactive | suspended | blacklisted | former
            ├─ VerificationStatus, BackgroundCheckStatus
            │
            └─ RenterAccount (financial.renter_accounts)  ← ONE per renter per lease
               ├─ Balance: what renter owes agency
               ├─ SecurityDepositHeld
               └─ Status: current → in_arrears → settling → settled
```

#### How Each Management Type Uses This Hierarchy

**For Rent** (fully supported):
```
Owner → PropertyOwner → Property → Unit(s) → Lease → Renter
                                                         ↓
                         OwnerAccount ← commissions ← RenterAccount (rent collection)
                                                         ↓
                         RentalListing ← applications ← PropertyViewing
```
- Property status is **automatically calculated** from unit occupancy (`available` → `partially_rented` → `fully_rented`)
- Units drive the lifecycle: `available` → `rented` (on lease activation) → `available` (on lease termination)
- Financial accounts track the money flow: Renter pays → Agency collects → Agency pays Owner (minus commission)

**For Sale** (partially supported):
```
Owner → PropertyOwner → Property → SalesListing → SalesOffer
                                                      ↓
                                              PropertyViewing
```
- Property status set to `sold` when sale completes (manual)
- No closing workflow, no financial transaction tracking for sales
- SalesListing and SalesOffer entities exist but the full sales pipeline is incomplete
- **No overlap with rental hierarchy**: a property can have both active rental listings and sales listings simultaneously

**Tax Only** (not supported — this proposal):
```
Owner → PropertyOwner → Property → TaxAccount → TaxDeclarations, Assessments, Payments
                            ↑
                    PROBLEM: Full property record required
                    but Units, Listings, Characteristics are irrelevant
```
- Today, to manage taxes for a property, you must create a full `property.properties` record
- This forces the creation of unused rental infrastructure (unit slots, status management, listing capacity)
- Tax-only properties appear in rental dashboards and inflate occupancy statistics
- No way to distinguish "we manage this property for rent" from "we only do tax paperwork"

### 2.3 Property Domain Model

Every property in MAAGI is a full-fledged entity in `property.properties`:

```go
type Property struct {
    // Always required
    Title, City, Country     string
    PropertyType             PropertyType   // apartment, house, commercial, land, ...
    PropertyStatus           PropertyStatus // available, partially_rented, fully_rented, ...
    OwnerID                  domain.ID

    // Rental-oriented fields (irrelevant for tax-only)
    IsMultiUnit              bool
    Units                    []Unit
    Characteristics          PropertyCharacteristics // bedrooms, bathrooms, area
    CurrentValue             *domain.Money           // monthly rent
    SalesListings            []SalesListing
    RentalListings           []RentalListing
    MaintenanceRequests      []MaintenanceRequest

    // Relevant for tax-only
    LegalInfo                PropertyLegalInfo       // title_deed_number, tax_id, zoning
    PurchasePrice            *domain.Money           // acquisition cost
    // Cadastral: lot_number, section, parcel, block, land_registry_ref
}
```

**Property statuses** are rental-centric: `available`, `partially_rented`, `fully_rented`, `rented`, `sold`, `under_construction`, `maintenance`, `terminated`, `inactive`.

**Property types**: `residential`, `apartment`, `house`, `villa`, `studio`, `building`, `concession`, `commercial`, `land`, `office`, `warehouse`, `retail`, `venue`.

### 2.4 Tax Domain Models

The tax module already supports per-owner and per-property tax tracking:

**Owner-level**: `PropertyTaxAccount` (in `tax.property_tax_accounts`)
- Links to an **owner** (not a property)
- Stores encrypted NCC / tax identifier
- Tracks `CurrentManagementType`: `agency`, `self`, `other`
- One owner can have multiple accounts per jurisdiction

**Property-level**: `TaxAccount` (in `tax.tax_accounts`)
- Links to a **property** AND an **owner**
- Stores detailed tax data: assessments, payments, declarations, installments
- Has a `PropertyManagerID` for access control
- Requires a valid `PropertyID` (foreign key constraint)

### 2.5 Owner Domain

The Owner entity has relevant fields:

```go
type Owner struct {
    TaxManagementPreference string  // "owner", "agency", "exempt"
    Properties              []PropertyOwner  // join table with ownership details
}
```

### 2.6 Management Agreements

Agreements define the scope of services:

```go
type ManagementAgreement struct {
    PropertyScope     PropertyScope    // all_current, all_future, specific, portfolio
    AgreementType     AgreementType    // standard, exclusive, non_exclusive, custom
    ServicesIncluded  JSONB            // flexible service list (not enforced)
    PropertyIDs       []domain.ID      // specific properties covered
}
```

### 2.7 Current Limitations

| Area | Current State | Gap |
|------|--------------|-----|
| Property creation | Requires full property details (location, type, characteristics) | Too heavy for tax-only registration |
| Property status | Rental-centric (`available`, `rented`, etc.) | No "tax-only" or "non-managed" status |
| Tax accounts | `TaxAccount.PropertyID` is required (FK constraint) | Cannot track taxes without a property record |
| Management scope | `ServicesIncluded` is JSONB but not enforced | No system-level service scoping |
| UI | Property views show rental stats, listings, units | Confusing for tax-only properties |
| Import | Legacy combo import creates full property records | No lightweight tax-only import path |
| For Sale | SalesListing/SalesOffer exist | No closing workflow, no sale financial tracking |
| Hierarchy clarity | Everything flows through the same Property entity | No way to distinguish management purpose per property |

---

## 3. Alternative Proposals

### Alternative A: Management Scope on Property (Minimal Change)

**Concept**: Add a `ManagementScope` field to the Property entity to classify what services the agency provides for each property. Tax-only properties are created as regular properties but flagged with a restricted scope.

#### 3.1A Model Changes

**Property entity** — add one field:

```go
type ManagementScope string

const (
    ManagementScopeFull    ManagementScope = "full"      // Rental + financial + tax + maintenance
    ManagementScopeTaxOnly ManagementScope = "tax_only"  // Tax management only
    ManagementScopeRental  ManagementScope = "rental"    // Rental + financial only
    ManagementScopeCustom  ManagementScope = "custom"    // Defined by agreement
)

type Property struct {
    // ... existing fields ...
    ManagementScope ManagementScope `json:"management_scope" gorm:"column:management_scope;default:'full'"`
}
```

**New property status**:

```go
PropertyStatusTaxOnly PropertyStatus = "tax_only" // Managed for tax purposes only
```

#### 3.2A Database Migration

```sql
-- Add management_scope column to properties
ALTER TABLE property.properties
ADD COLUMN IF NOT EXISTS management_scope VARCHAR(20) DEFAULT 'full';

-- Set existing properties to 'full' management
UPDATE property.properties SET management_scope = 'full' WHERE management_scope IS NULL;

-- Add index for filtering
CREATE INDEX IF NOT EXISTS idx_properties_management_scope
ON property.properties(management_scope);

COMMENT ON COLUMN property.properties.management_scope IS
    'Scope of agency management: full, tax_only, rental, custom';
```

#### 3.3A Backend Changes

1. **Property creation**: Allow minimal property creation when `management_scope = tax_only`:
   - Required fields: `title`, `city`, `country`, `property_type`, `owner_id`
   - Optional: Everything else (bedrooms, bathrooms, area become optional)
   - Auto-set `property_status = tax_only`

2. **Validation relaxation**: Skip rental-specific validation for tax-only properties:
   - No unit requirements
   - No listing validation
   - No occupancy calculations

3. **Query filtering**: Add `management_scope` filter to property list endpoints:
   - `GET /api/v1/properties?management_scope=tax_only`
   - Owner stats exclude `tax_only` properties from rental metrics

4. **Tax account creation**: Works unchanged — `PropertyID` exists since we still create a property record.

#### 3.4A Frontend Changes

1. **Property creation form**: Add "Management Type" selector:
   - "Full Management" (default) — shows all fields
   - "Tax Only" — hides rental fields, shows tax-relevant fields

2. **Property list**: Add scope filter, show scope badge on cards

3. **Property detail**: Conditionally hide rental tabs (units, leases, maintenance) for tax-only properties

4. **Owner stats**: Exclude `tax_only` properties from rental-related stats (occupancy, monthly revenue)

#### 3.5A Hierarchy Per Management Type

Under Alternative A, the Property entity carries a `ManagementScope` flag. The hierarchy stays the same but different branches activate depending on scope:

```
Owner
└─ Property (management_scope = "full")           ← FOR RENT + FOR SALE + TAX
   ├─ Unit → Lease → Renter → RenterAccount       ✅ Active
   ├─ RentalListing → RentalApplication            ✅ Active
   ├─ SalesListing → SalesOffer                    ✅ Active
   ├─ TaxAccount → Assessments, Declarations       ✅ Active
   ├─ MaintenanceRequest                            ✅ Active
   └─ OwnerAccount (commissions from rent)          ✅ Active

Owner
└─ Property (management_scope = "rental")          ← FOR RENT only
   ├─ Unit → Lease → Renter → RenterAccount       ✅ Active
   ├─ RentalListing → RentalApplication            ✅ Active
   ├─ SalesListing → SalesOffer                    ❌ Blocked by scope
   ├─ TaxAccount                                    ❌ Blocked by scope
   ├─ MaintenanceRequest                            ✅ Active
   └─ OwnerAccount (commissions from rent)          ✅ Active

Owner
└─ Property (management_scope = "tax_only")        ← TAX ONLY
   ├─ Unit → Lease → Renter → RenterAccount       ❌ Blocked by scope (no units created)
   ├─ RentalListing                                 ❌ Blocked by scope
   ├─ SalesListing                                  ❌ Blocked by scope
   ├─ TaxAccount → Assessments, Declarations       ✅ Active
   ├─ MaintenanceRequest                            ❌ Blocked by scope
   └─ OwnerAccount                                  ⚠️ Optional (no commissions, but may track tax fees)
```

**Key point**: The `Property` record still exists in `property.properties` for all three types. The `management_scope` field acts as a guard — the backend validates operations against the scope and the frontend hides irrelevant UI sections. The FK chain `Property → TaxAccount` works unchanged because a property record always exists.

**Property status behavior per scope**:
- `full` / `rental`: Status auto-calculated from unit occupancy (`available` → `partially_rented` → `fully_rented`)
- `tax_only`: Status fixed to `tax_only` — no unit-based recalculation

#### 3.6A Pros and Cons

| Pros | Cons |
|------|------|
| Minimal schema change (1 column) | Still creates full property records (table bloat) |
| All existing FK relationships work unchanged | `PropertyStatus = tax_only` is a hybrid concern (mixes status with scope) |
| Tax module needs zero changes | Nullable rental fields may cause confusion |
| Easy migration for existing data | No clean separation between managed/unmanaged data |
| Simple to implement and test | `ManagementScope` lives on property but logically belongs to the relationship |
| Consistent hierarchy for all 3 types | Scope enforcement is application-level, not database-level |

**Implementation Effort**: ~2-3 days

---

### Alternative B: Service-Based Management Agreement (Agreement-Centric)

**Concept**: Leverage the existing `ManagementAgreement` model to define service scope. Properties remain unchanged; the **agreement** controls what services are provided. A tax-only owner has a management agreement with `ServicesIncluded = ["tax"]`.

#### 3.1B Model Changes

**Management Agreement** — formalize `ServicesIncluded` with a typed enum:

```go
type ServiceType string

const (
    ServiceTypeRentalManagement    ServiceType = "rental_management"
    ServiceTypeFinancialManagement ServiceType = "financial_management"
    ServiceTypeTaxManagement       ServiceType = "tax_management"
    ServiceTypeMaintenanceManagement ServiceType = "maintenance_management"
    ServiceTypeSalesManagement     ServiceType = "sales_management"
    ServiceTypeLegalManagement     ServiceType = "legal_management"
)

type ManagementAgreement struct {
    // ... existing fields ...

    // Formalized service scope (replaces free-form JSONB)
    ServiceTypes []ServiceType `json:"service_types" gorm:"column:service_types;type:text[]"`
}
```

**Owner entity** — add management classification:

```go
type Owner struct {
    // ... existing fields ...
    ManagementClassification string `json:"management_classification" gorm:"column:management_classification;default:'full'"`
    // Values: "full", "tax_only", "rental_only", "custom"
}
```

#### 3.2B Database Migration

```sql
-- Add service_types array column to management_agreements
ALTER TABLE owner.management_agreements
ADD COLUMN IF NOT EXISTS service_types TEXT[] DEFAULT ARRAY['rental_management', 'financial_management', 'tax_management', 'maintenance_management']::TEXT[];

-- Add management classification to owners
ALTER TABLE owner.owners
ADD COLUMN IF NOT EXISTS management_classification VARCHAR(20) DEFAULT 'full';

-- Index for filtering owners by classification
CREATE INDEX IF NOT EXISTS idx_owners_management_classification
ON owner.owners(management_classification);

-- Backfill: all existing owners are 'full' management
UPDATE owner.owners SET management_classification = 'full' WHERE management_classification IS NULL;
```

#### 3.3B Backend Changes

1. **Agreement-driven access control**: When processing any operation, check the active agreement's `ServiceTypes`:
   - Rental operations → requires `rental_management` in `ServiceTypes`
   - Financial operations → requires `financial_management`
   - Tax operations → requires `tax_management`
   - Maintenance operations → requires `maintenance_management`

2. **Owner classification**: Derive from agreement or set explicitly:
   - If agreement has only `tax_management` → owner is `tax_only`
   - Used for UI filtering and stats calculations

3. **Property creation for tax-only owners**: Still create a property record, but:
   - Skip rental-specific validations
   - Set `PropertyStatus = available` (no special status needed)
   - Agreement scope controls visibility, not property status

4. **Stats calculation**: Use owner's `ManagementClassification` or agreement's `ServiceTypes` to determine which stats to compute.

5. **New endpoint**: `GET /api/v1/owners?classification=tax_only` to list tax-only owners.

#### 3.4B Frontend Changes

1. **Owner creation/edit**: Add "Services" multi-select:
   - Rental Management, Financial Management, Tax Management, Maintenance, etc.
   - Pre-set "Tax Only" profile that selects only Tax Management

2. **Agreement creation**: Show service checkboxes prominently

3. **Owner detail**: Conditionally show/hide module tabs based on agreement services:
   - Tax-only owner → show only Properties (simplified) and Tax tabs
   - Full management → show all tabs

4. **Owner list**: Badge showing management type (Full, Tax Only, Custom)

5. **Property views for tax-only owners**: Hide rental, financial, and maintenance sections

#### 3.5B Hierarchy Per Management Type

Under Alternative B, the `ManagementAgreement` defines which services are active. The hierarchy remains identical, but the agreement's `ServiceTypes` array controls which branches are operational:

```
Owner (management_classification = "full")
├─ ManagementAgreement
│  └─ ServiceTypes: [rental, financial, tax, maintenance, sales]
│
└─ Property
   ├─ Unit → Lease → Renter → RenterAccount       ✅ rental_management in agreement
   ├─ RentalListing → RentalApplication            ✅ rental_management in agreement
   ├─ SalesListing → SalesOffer                    ✅ sales_management in agreement
   ├─ TaxAccount → Assessments, Declarations       ✅ tax_management in agreement
   ├─ MaintenanceRequest                            ✅ maintenance_management in agreement
   └─ OwnerAccount                                  ✅ financial_management in agreement

Owner (management_classification = "tax_only")
├─ ManagementAgreement
│  └─ ServiceTypes: [tax]
│
└─ Property
   ├─ Unit → Lease → Renter → RenterAccount       ❌ rental_management NOT in agreement
   ├─ RentalListing                                 ❌ rental_management NOT in agreement
   ├─ SalesListing                                  ❌ sales_management NOT in agreement
   ├─ TaxAccount → Assessments, Declarations       ✅ tax_management in agreement
   ├─ MaintenanceRequest                            ❌ maintenance_management NOT in agreement
   └─ OwnerAccount                                  ❌ financial_management NOT in agreement
```

**Mixed portfolio support** — the key advantage of this approach. A single owner can have different agreements for different properties:

```
Owner (management_classification = "custom")
├─ ManagementAgreement #1 (PropertyScope: specific, PropertyIDs: [Prop-A, Prop-B])
│  └─ ServiceTypes: [rental, financial, tax, maintenance]
│
├─ ManagementAgreement #2 (PropertyScope: specific, PropertyIDs: [Prop-C])
│  └─ ServiceTypes: [tax]
│
├─ Property A (full management via Agreement #1)
│  └─ Unit → Lease → Renter → RenterAccount       ✅
│
├─ Property B (full management via Agreement #1)
│  └─ Unit → Lease → Renter → RenterAccount       ✅
│
└─ Property C (tax only via Agreement #2)
   └─ TaxAccount → Assessments, Declarations       ✅ (no units, no leases)
```

**Property status behavior**: Property status is always calculated from units regardless of agreement. For tax-only properties (no units), it remains `available`. The agreement controls which operations are allowed, not the property status.

**Service enforcement flow**:
```
User action (e.g., "Create Lease for Property C")
  → Find active ManagementAgreement covering Property C
  → Check: does agreement include "rental_management"?
  → NO → Reject operation with clear error message
```

#### 3.6B Pros and Cons

| Pros | Cons |
|------|------|
| Builds on existing agreement model — natural fit | Requires agreement to exist before service scoping works |
| Explicit, auditable service contracts | More complex queries (join with agreements to check services) |
| Supports mixed portfolios (some properties full, some tax-only) | Agreement management adds UX complexity |
| Clean separation: property data vs. service scope | Derived `ManagementClassification` may get out of sync with agreement |
| Future-proof: easy to add new service types | More backend changes across multiple modules |
| Per-property granularity through agreement scope | Need to handle properties not covered by any agreement |

**Implementation Effort**: ~4-5 days

---

### Alternative C: Lightweight Tax Property Entity (Separate Entity)

**Concept**: Introduce a new `TaxProperty` entity in the tax module — a lightweight record containing only the fields needed for tax management. This is a separate entity from the full `Property` in the property module. The `TaxAccount` can reference either a full property or a tax-only property.

#### 3.1C Model Changes

**New entity** in the tax module:

```go
// TaxProperty represents a lightweight property record used exclusively for tax management.
// It stores only the information needed for tax declarations, assessments, and compliance.
type TaxProperty struct {
    domain.AggregateRoot

    // Owner relationship
    OwnerID   domain.ID `json:"owner_id" gorm:"type:uuid;not null;index"`

    // Basic identification
    Title       string `json:"title" gorm:"not null"`
    Description string `json:"description"`

    // Property classification (for tax purposes)
    PropertyType    string `json:"property_type" gorm:"not null"` // residential, commercial, land, etc.
    PropertySubType string `json:"property_sub_type"`              // apartment, house, office, etc.
    UsageType       string `json:"usage_type"`                     // owner_occupied, rented, vacant, mixed

    // Location (for jurisdiction determination)
    City         string `json:"city" gorm:"not null"`
    Region       string `json:"region"`
    Country      string `json:"country" gorm:"not null;default:'CI'"`
    Municipality string `json:"municipality"`
    District     string `json:"district"`

    // Cadastral data (critical for tax declarations)
    LotNumber       string `json:"lot_number"`
    Section         string `json:"section"`
    Parcel          string `json:"parcel"`
    LandRegistryRef string `json:"land_registry_ref"`

    // Valuation (for tax assessment)
    DeclaredValue  *domain.Money `json:"declared_value" gorm:"type:jsonb"`
    AssessedValue  *domain.Money `json:"assessed_value" gorm:"type:jsonb"`
    LandArea       *float64      `json:"land_area"`       // in m²
    BuiltArea      *float64      `json:"built_area"`      // in m²

    // Status
    Status string `json:"status" gorm:"default:'active'"` // active, sold, demolished, transferred

    // Link to full property (optional — null for tax-only properties)
    LinkedPropertyID *domain.ID `json:"linked_property_id" gorm:"type:uuid;index"`
}
```

**Modify TaxAccount** to support polymorphic property reference:

```go
type TaxAccount struct {
    // ... existing fields ...

    // Polymorphic property reference
    PropertyID      domain.ID  `json:"property_id" gorm:"type:uuid;index"`          // Keep for backward compat
    TaxPropertyID   *domain.ID `json:"tax_property_id" gorm:"type:uuid;index"`      // New: tax-only property
    PropertySource  string     `json:"property_source" gorm:"default:'property'"`    // "property" or "tax_property"
}
```

#### 3.2C Database Migration

```sql
-- Create tax_properties table
CREATE TABLE IF NOT EXISTS tax.tax_properties (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id),
    created_by UUID NOT NULL,
    updated_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    version INTEGER DEFAULT 0,

    -- Owner relationship
    owner_id UUID NOT NULL REFERENCES owner.owners(id),

    -- Identification
    title VARCHAR(255) NOT NULL,
    description TEXT,
    property_type VARCHAR(50) NOT NULL,
    property_sub_type VARCHAR(50),
    usage_type VARCHAR(50),

    -- Location
    city VARCHAR(100) NOT NULL,
    region VARCHAR(100),
    country VARCHAR(10) NOT NULL DEFAULT 'CI',
    municipality VARCHAR(100),
    district VARCHAR(100),

    -- Cadastral
    lot_number VARCHAR(50),
    section VARCHAR(50),
    parcel VARCHAR(50),
    land_registry_ref VARCHAR(100),

    -- Valuation
    declared_value JSONB,
    assessed_value JSONB,
    land_area DECIMAL(12,2),
    built_area DECIMAL(12,2),

    -- Status
    status VARCHAR(20) DEFAULT 'active',

    -- Link to full property (null for tax-only)
    linked_property_id UUID REFERENCES property.properties(id) ON DELETE SET NULL
);

-- Enable RLS
ALTER TABLE tax.tax_properties ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.tax_properties FORCE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON tax.tax_properties
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_tax_properties_tenant ON tax.tax_properties(tenant_id);
CREATE INDEX IF NOT EXISTS idx_tax_properties_owner ON tax.tax_properties(owner_id);
CREATE INDEX IF NOT EXISTS idx_tax_properties_linked ON tax.tax_properties(linked_property_id);

-- Add polymorphic reference to tax_accounts
ALTER TABLE tax.tax_accounts
ADD COLUMN IF NOT EXISTS tax_property_id UUID REFERENCES tax.tax_properties(id) ON DELETE SET NULL,
ADD COLUMN IF NOT EXISTS property_source VARCHAR(20) DEFAULT 'property';

-- Make property_id nullable (for tax-only properties that use tax_property_id instead)
ALTER TABLE tax.tax_accounts ALTER COLUMN property_id DROP NOT NULL;

-- Add constraint: either property_id or tax_property_id must be set
ALTER TABLE tax.tax_accounts
ADD CONSTRAINT chk_property_reference
CHECK (property_id IS NOT NULL OR tax_property_id IS NOT NULL);
```

#### 3.3C Backend Changes

1. **New CRUD endpoints** for TaxProperty:
   - `POST /api/v1/tax/properties` — create tax-only property
   - `GET /api/v1/tax/properties` — list tax properties (with owner filter)
   - `GET /api/v1/tax/properties/:id` — get tax property details
   - `PATCH /api/v1/tax/properties/:id` — update tax property
   - `DELETE /api/v1/tax/properties/:id` — soft-delete

2. **TaxAccount creation**: Support both property sources:
   - If `property_source = "property"` → use `PropertyID` (existing behavior)
   - If `property_source = "tax_property"` → use `TaxPropertyID`

3. **Auto-linking**: When a full property is created for an owner who has a matching tax property (same lot/location), offer to link them.

4. **Tax declarations**: Resolve property details from the correct source based on `PropertySource`.

5. **Owner stats**: Tax properties contribute to "properties managed for tax" count, not rental stats.

#### 3.4C Frontend Changes

1. **New "Tax Properties" section** under Tax module:
   - Simplified creation form (title, location, cadastral, valuation)
   - List view with tax-relevant columns

2. **Owner detail**: New "Tax Properties" tab showing lightweight records

3. **Tax dashboard**: Unified view showing both full properties and tax-only properties

4. **Import**: New import template for tax-only properties (fewer fields)

#### 3.5C Hierarchy Per Management Type

Under Alternative C, tax-only properties live in a **separate entity** (`tax.tax_properties`) that sits outside the standard hierarchy. Fully managed properties use the existing chain unchanged:

```
STANDARD HIERARCHY (For Rent / For Sale — unchanged):

Owner
└─ Property (property.properties)
   ├─ Unit → Lease → Renter → RenterAccount       ✅ Full rental chain
   ├─ RentalListing → RentalApplication            ✅ Rental marketing
   ├─ SalesListing → SalesOffer                    ✅ Sales marketing
   ├─ TaxAccount (property_source = "property")    ✅ Tax via PropertyID FK
   ├─ MaintenanceRequest                            ✅ Maintenance
   └─ OwnerAccount                                  ✅ Financial

TAX-ONLY HIERARCHY (separate path):

Owner
└─ TaxProperty (tax.tax_properties)                ← NEW lightweight entity
   ├─ Title, City, Country, PropertyType            Minimal identification
   ├─ Cadastral: lot_number, section, parcel        For tax declarations
   ├─ DeclaredValue, AssessedValue                  For tax assessment
   ├─ LandArea, BuiltArea                           For tax calculations
   ├─ LinkedPropertyID → Property (optional)        Bridge to full property if upgraded
   │
   └─ TaxAccount (property_source = "tax_property") ✅ Tax via TaxPropertyID FK
      └─ Assessments, Declarations, Payments        Full tax management
```

**No Units, no Leases, no Listings** — the `TaxProperty` entity deliberately excludes the entire `Unit → Lease → Renter` chain. It cannot participate in rental or sales operations by design (no FK path exists).

**Upgrade path** — when a tax-only property becomes fully managed:

```
BEFORE (tax-only):
Owner → TaxProperty (lot_number: "ABC-123") → TaxAccount

UPGRADE ACTION:
1. Create full Property from TaxProperty data (copy location, cadastral, valuation)
2. Set TaxProperty.LinkedPropertyID = new Property.ID
3. Migrate TaxAccount: set property_id = new Property.ID, property_source = "property"

AFTER (full management):
Owner → Property (lot_number: "ABC-123")
         ├─ Unit → Lease → Renter              ✅ Now available
         ├─ TaxAccount (migrated from TaxProperty)
         └─ TaxProperty (linked, read-only historical reference)
```

**Owner stats separation**:
```
Owner Detail View:
├─ Managed Properties (from property.properties)
│  ├─ Total: 5
│  ├─ Occupancy: 80%
│  ├─ Monthly Revenue: 750,000 XOF
│  └─ For Rent: 4, For Sale: 1
│
└─ Tax-Only Properties (from tax.tax_properties)
   ├─ Total: 3
   ├─ Total Declared Value: 45,000,000 XOF
   └─ Compliance: 2 compliant, 1 pending assessment
```

#### 3.6C Pros and Cons

| Pros | Cons |
|------|------|
| Clean domain separation — tax properties are a distinct concept | New entity, new table, new endpoints — more code |
| No pollution of property module with tax-only concerns | Polymorphic references add query complexity |
| Lightweight record — only tax-relevant fields | Risk of data duplication if a property later becomes fully managed |
| Tax module remains self-contained | Two "property" concepts may confuse users |
| Easy to evolve independently from property module | Requires linking/unlinking logic when ownership scope changes |
| Import is simpler (fewer required fields) | Need to maintain two property UIs |
| Impossible to accidentally create leases/units for tax-only | Upgrade path requires data migration |

**Implementation Effort**: ~6-8 days

---

## 4. How the Three Management Types Align

### 4.1 Entity Usage Per Management Type

The table below shows which entities in the hierarchy are used by each management type, and how each alternative handles them:

| Entity | For Rent | For Sale | Tax Only (Alt A) | Tax Only (Alt B) | Tax Only (Alt C) |
|--------|----------|----------|-------------------|-------------------|-------------------|
| **Owner** | Required | Required | Required | Required | Required |
| **PropertyOwner** | Required | Required | Required | Required | Not used (owner_id on TaxProperty) |
| **Property** | Required | Required | Required (with scope flag) | Required (scope from agreement) | Not used (TaxProperty instead) |
| **Unit** | Required (at least 1) | Optional | Not created | Not created | N/A (no Property) |
| **Lease** | Required (active) | N/A | N/A | N/A | N/A |
| **Renter** | Required (per lease) | N/A | N/A | N/A | N/A |
| **RentalListing** | Optional | N/A | Blocked | Blocked | N/A |
| **SalesListing** | N/A | Optional | Blocked | Blocked | N/A |
| **RenterAccount** | 1 per lease | N/A | N/A | N/A | N/A |
| **OwnerAccount** | 1 per owner | Optional | Optional | Depends on agreement | Optional |
| **TaxAccount** | Optional | Optional | Required | Required | Required (via TaxPropertyID) |
| **ManagementAgreement** | Optional | Optional | Optional | Required | Optional |

### 4.2 Status Lifecycle Per Management Type

| Property Status | For Rent | For Sale | Tax Only |
|----------------|----------|----------|----------|
| `available` | All units available | Listed but not sold | N/A (Alt A uses `tax_only`) |
| `partially_rented` | Some units occupied | N/A | N/A |
| `fully_rented` | All units occupied | N/A | N/A |
| `sold` | N/A | Sale completed | N/A |
| `under_construction` | Being built | Being built | N/A |
| `maintenance` | Temporary unavailable | N/A | N/A |
| `terminated` | Management ended | Management ended | Management ended |
| `inactive` | Soft deleted | Soft deleted | Soft deleted |
| `tax_only` (new) | N/A | N/A | Alt A only — fixed status |

### 4.3 Financial Flow Per Management Type

```
FOR RENT:
  Renter → pays rent → RenterAccount → agency collects commission → OwnerAccount → pays owner
  Flow: RenterAccount.balance ↓ → OwnerAccount.balance ↑ (minus commission)

FOR SALE:
  Buyer → pays purchase price → (not modeled in current system)
  Future: SalesTransaction → agency collects commission → OwnerAccount
  Currently: Manual process, no financial entity chain

TAX ONLY:
  Owner → pays tax → TaxAccount records payment → TaxDeclaration filed
  No rent collection, no commission, no RenterAccount
  OwnerAccount may optionally track agency fees for tax management services
```

### 4.4 Import Implications Per Management Type

| Import Field | For Rent | For Sale | Tax Only |
|-------------|----------|----------|----------|
| owner_* (name, email, phone) | Required | Required | Required |
| property_title | Required | Required | Required |
| property_type | Required | Required | Required |
| city, country | Required | Required | Required |
| bedrooms, bathrooms, area | Required | Optional | Not needed |
| unit_number, unit_type | Required | Optional | Not needed |
| lease_*, rent_amount | Required | N/A | N/A |
| renter_* (name, email) | Required | N/A | N/A |
| sale_price | N/A | Required | N/A |
| lot_number, section, parcel | Optional | Optional | Required |
| declared_value, assessed_value | Optional | Optional | Required |
| tax_identifier, jurisdiction | Optional | Optional | Required |

---

## 5. Comparison Matrix

| Criterion | Alternative A (Scope Flag) | Alternative B (Agreement-Centric) | Alternative C (Separate Entity) |
|-----------|---------------------------|----------------------------------|-------------------------------|
| **Schema changes** | 1 column on `properties` | 1 column on `agreements`, 1 on `owners` | New table + 2 columns on `tax_accounts` |
| **Code changes** | Property module only | Owner + agreement + cross-module | Tax module + property module |
| **Migration risk** | Very low | Low | Medium |
| **Domain purity** | Low — mixes scope into property | Medium — scope on agreement is natural | High — clean separation of concerns |
| **Hierarchy impact** | Same hierarchy, scope-gated | Same hierarchy, agreement-gated | Parallel hierarchy for tax-only |
| **Mixed portfolios** | Per-property scope | Per-agreement service list | Per-property (different entity types) |
| **For Rent alignment** | Unchanged | Unchanged | Unchanged |
| **For Sale alignment** | Unchanged | Can add `sales_management` service type | Unchanged |
| **Future extensibility** | Limited — scope enum grows | High — add new service types freely | High — evolve tax entity independently |
| **UI complexity** | Low — conditional field hiding | Medium — agreement-driven visibility | Medium — separate views for tax properties |
| **Query performance** | Fast — single table filter | Slower — requires agreement joins | Fast — separate indexed table |
| **Data consistency** | Risk of unused nullable fields | Agreement-property sync needed | Risk of duplicate data when linked |
| **Import support** | Same template, fewer required fields | Same template + agreement creation | New import template |
| **Effort** | ~2-3 days | ~4-5 days | ~6-8 days |

---

## 6. Target Architecture: The Engagement Pattern (Deep Dive)

The three alternatives above are pragmatic solutions within the existing model. However, the underlying tension they address points to a deeper architectural insight:

> **A property does not have one purpose — it has multiple possible agency engagements over time.**

Today, MAAGI conflates the **physical asset** (Property) with the **business context** (why the agency manages it). Rental fields, sales listings, tax accounts, and maintenance requests all hang directly off the Property entity. This works for single-purpose properties but creates friction when:
- A property is managed for tax only (forces unused rental infrastructure)
- A property transitions from rental to sale (status is overloaded)
- A property has concurrent purposes (rental + tax management)
- Different agency staff handle different aspects (leasing agent vs. tax specialist)

This section provides a comprehensive architectural specification for the Engagement pattern, including its impact on the recently added financial ledger (`OwnerAccount`, `RenterAccount`, `LedgerEntry`) and the legacy combo import processor.

### 6.1 The Engagement Concept

The cleanest long-term model separates three orthogonal concerns:

```
1. ASSET STRUCTURE (what exists)       → Property, Units, Ownership
2. ENGAGEMENTS (why agency is involved) → RentalEngagement, SalesEngagement, TaxEngagement
3. PEOPLE & CONTRACTS (who & terms)     → Lease, Renter, Accounts
```

An **Engagement** is a first-class aggregate root representing the contractual boundary between the agency and a property for a specific purpose:

```
Engagement (Aggregate Root)
 ├── id
 ├── propertyId           ← links to the physical asset
 ├── agencyId             ← which agency (multi-agency support)
 ├── engagementType       ← RENTAL | SALES | TAX
 ├── status               ← ACTIVE | PAUSED | CLOSED
 ├── startDate, endDate   ← temporal scoping
 └── Accounts[]           ← engagement-scoped financials
```

With concrete subtypes:

```
RentalEngagement              SalesEngagement              TaxManagementEngagement
 ├── UnitsInScope              ├── Listing                  ├── Jurisdiction
 ├── LeasingPolicy             ├── Offers                   ├── TaxAccountNumber
 ├── Lease[]                   ├── Buyer                    ├── AssessmentValue
 │    └── Renter               ├── CommissionRules          ├── PaymentSchedule
 ├── RenterAccount[]           └── EscrowAccount            └── Filings[]
 └── OwnerAccount
```

### 6.2 Engagement Entity: Full Definition

The Engagement aggregate root follows the same DDD patterns used throughout MAAGI (e.g., `AggregateRoot` base, `sharedDomain.ID`, `domain.DomainEvent`):

```go
// EngagementType represents the purpose of the agency's involvement with a property.
type EngagementType string

const (
    EngagementTypeRental EngagementType = "RENTAL"
    EngagementTypeSales  EngagementType = "SALES"
    EngagementTypeTax    EngagementType = "TAX"
)

// EngagementStatus represents the lifecycle state of an engagement.
type EngagementStatus string

const (
    EngagementStatusDraft  EngagementStatus = "draft"
    EngagementStatusActive EngagementStatus = "active"
    EngagementStatusPaused EngagementStatus = "paused"
    EngagementStatusClosed EngagementStatus = "closed"
)

// Engagement is the aggregate root for a property-agency service relationship.
type Engagement struct {
    sharedDomain.AggregateRoot

    // Core identity
    PropertyID  sharedDomain.ID  `gorm:"type:uuid;not null;index"`
    AgencyID    sharedDomain.ID  `gorm:"type:uuid;not null;index"`
    TenantID    sharedDomain.ID  `gorm:"type:uuid;not null;index"`

    // Engagement classification
    EngagementType EngagementType   `gorm:"not null;size:20"`
    Status         EngagementStatus `gorm:"not null;default:'draft';size:20"`

    // Temporal scope
    StartDate time.Time  `gorm:"not null"`
    EndDate   *time.Time

    // Financial terms (flow from ManagementAgreement)
    CommissionType string  `gorm:"size:20"` // percentage, fixed, hybrid
    CommissionRate float64 `gorm:"type:numeric(5,2)"`

    // Link to the legal agreement backing this engagement
    AgreementID *sharedDomain.ID `gorm:"type:uuid;index"`

    // Type-specific fields (avoids per-type tables in v1)
    Metadata datatypes.JSON `gorm:"type:jsonb"`

    Notes string
}
```

**Status transitions:**

```
draft → active → paused → active   (can toggle pause/resume)
                        → closed   (final state)
draft → active → closed             (direct close)
draft → closed                      (cancelled before activation)
```

**Domain events:**

| Event | Emitted When |
|-------|-------------|
| `EngagementCreatedEvent` | New engagement created in `draft` status |
| `EngagementActivatedEvent` | Status transitions to `active` |
| `EngagementPausedEvent` | Status transitions to `paused` |
| `EngagementClosedEvent` | Status transitions to `closed` |

**Invariants:**

1. **One active per type per property**: Only one engagement of a given type can be `active` for the same `property_id` at any time. Enforced by unique partial index: `UNIQUE (property_id, engagement_type) WHERE status = 'active'`.
2. **Closing a Rental engagement**: Requires no active leases under this engagement.
3. **Closing a Sales engagement**: Requires no open offers under this engagement.
4. **Closing a Tax engagement**: Requires no upcoming payment deadlines within 30 days.

**Table name:** `engagement.engagements`

### 6.3 How This Changes the Hierarchy

**Current model** (asset and business context merged):
```
Owner → Property → Unit → Lease → Renter
                 → RentalListing
                 → SalesListing
                 → TaxAccount
                 → MaintenanceRequest
```

**Engagement model** (separated concerns):
```
Owner  ←→  Ownership  ←→  Property  ←→  Engagement  ←→  Lease  ←→  Renter
                                          ↓
                                    OwnerAccount / RenterAccount
```

A single property can have **multiple concurrent engagements**:

```
Property: 123 Main St
 ├── RentalEngagement (ACTIVE)     ← units, leases, rent collection
 │    └── Lease → Renter → RenterAccount
 ├── TaxEngagement (ACTIVE)        ← tax declarations, assessments
 │    └── TaxAccount → Filings, Payments
 └── SalesEngagement (PAUSED)      ← listing prepared but not live
      └── SalesListing → Offers
```

**Per-management-type hierarchy (explicit):**

Rental engagement hierarchy:
```
Property ← Engagement(RENTAL) ← Lease ← Renter
                ↓                  ↓
          OwnerAccount      RenterAccount
                ↓                  ↓
          LedgerEntry[]     LedgerEntry[]
```

Sales engagement hierarchy:
```
Property ← Engagement(SALES) ← SalesListing ← SalesOffer
                ↓
          EscrowAccount (future)
```

Tax engagement hierarchy:
```
Property ← Engagement(TAX) ← PropertyTaxAccount
                ↓               ↓
          OwnerAccount     TaxFilings, TaxPayments
          (service fees)
```

### 6.4 Complete Entity Impact Matrix

This matrix shows every existing entity and what changes under the Engagement model:

| Entity | Current FK | Change Needed | Migration Strategy |
|--------|-----------|---------------|-------------------|
| `rental.leases` | `property_id` | Add `engagement_id` (NOT NULL for new records, backfill existing) | Create one `RentalEngagement` per property that has active leases |
| `financial.renter_accounts` | `lease_id`, `property_id` | Add `engagement_id` (nullable) | Derive from the parent lease's `engagement_id` |
| `financial.owner_accounts` | `owner_id` (1 per owner, see unique constraint) | **Keep as-is** (Option B — see 6.5) | No structural change |
| `financial.ledger_entries` | `account_id`, `property_id` (optional) | Add `engagement_id` (nullable, following `WithProperty()` pattern) | Backfill from account's engagement context |
| `property.rental_listings` | `property_id` | Add `engagement_id` | Create `RentalEngagement` per property with active listing |
| `property.sales_listings` | `property_id` | Add `engagement_id` | Create `SalesEngagement` per property with active listing |
| `tax.tax_accounts` | `property_id` (unique with `(tenant_id, property_id)`) | Add `engagement_id` | Create `TaxEngagement` per property with tax account |
| `tax.property_tax_accounts` | `owner_id` (unique with `(tenant_id, owner_id, jurisdiction_code)`) | **No change** (owner-level registration, not property-scoped) | None — see note below |
| `maintenance.maintenance_requests` | `property_id` | Add `engagement_id` (nullable) | Backfill from property's active `RentalEngagement` |
| `property.properties` | N/A (aggregate root) | Add `management_scope` enum (see 6.5.6) | Default existing to `full_management` |
| `property.units` | `property_id` | **No change** (units are physical, not engagement-scoped) | None |
| `rental.renters` | `tenant_id` | **No change** (renters connect via leases) | None |
| `owner.owners` | `tenant_id` | **No change** (owners connect via ownership) | None |
| `owner.management_agreements` | `owner_id`, `property_ids[]` | Becomes the legal backing of engagements (see 6.10) | Each agreement + property + service type → one Engagement |

> **Note on `tax.property_tax_accounts` vs `tax.tax_accounts`**: These are distinct entities at different levels:
> - `tax.property_tax_accounts` is **owner-level** — one per owner per jurisdiction, stores the encrypted NCC/Tax ID. No `property_id` column. Unchanged by the Engagement model.
> - `tax.tax_accounts` is **property-level** — one per property per tenant, stores assessments, payment schedules, compliance data. Has `property_id`. Gets `engagement_id` to link to the `TaxEngagement`.

### 6.5 Financial Ledger Impact

This is the most critical integration point. The financial ledger was recently introduced with three entities: `OwnerAccount`, `RenterAccount`, and `LedgerEntry`. Here is the detailed impact analysis.

#### 6.5.1 OwnerAccount — Two Options

**Current shape** (from `internal/modules/financial/domain/owner_account.go`):
- One `OwnerAccount` per owner (unique on `owner_id` where `closed_at IS NULL`)
- Carries `CommissionType` and `CommissionRate` (percentage, fixed, tiered)
- Running `Balance` (positive = agency owes owner)
- Status lifecycle: `active → pending_payout → payout_processing → suspended → closed`

**Option A (breaking): Per-engagement OwnerAccount**

Split into one `OwnerAccount` per engagement. Each `RentalEngagement` and `TaxEngagement` gets its own account.

| Aspect | Impact |
|--------|--------|
| Unique constraint | Changes from `(owner_id) WHERE closed_at IS NULL` to `(owner_id, engagement_id) WHERE closed_at IS NULL` |
| Commission rate | Moves to account level (one rate per engagement) |
| Balance | Per-engagement balance — harder to get "total owed to owner" |
| UI | Requires multi-account view on owner detail page |
| Settlement | Each engagement settles independently |
| Owner statement | Per-engagement statements are natural, but consolidated view needs aggregation |
| OwnerAccount creation | Must happen when engagement is created, not when owner is created |

**Option B (recommended, non-breaking): Keep 1 OwnerAccount per owner**

Keep the current 1:1 `OwnerAccount` ↔ `Owner` relationship. Add `engagement_id` to `LedgerEntry` instead. Per-engagement reporting becomes a **ledger query filter**, not a structural change.

| Aspect | Impact |
|--------|--------|
| Unique constraint | **Unchanged** |
| Commission rate | Moves from `OwnerAccount.CommissionRate` to `Engagement.CommissionRate`. The account becomes a settlement container, not a rate holder. |
| Balance | Single balance per owner — unchanged |
| UI | Existing owner account UI works unchanged. Add engagement filter to ledger view. |
| Settlement | Same settlement flow, but entries can be grouped/filtered by engagement |
| Owner statement | Can generate per-engagement statements by filtering `LedgerEntry.engagement_id` |
| OwnerAccount creation | **Unchanged** — still created on owner onboarding |

**Recommendation:** Option B. It avoids breaking the existing unique constraint, keeps OwnerAccount creation simple, and achieves per-engagement financial visibility through the ledger layer.

#### 6.5.2 RenterAccount

**Current shape** (from `internal/modules/financial/domain/renter_account.go`):
- One `RenterAccount` per renter per lease (`unique(renter_id, lease_id)`)
- Carries `LeaseID`, `PropertyID`, `UnitID`, `OwnerID`
- Running `Balance` (positive = renter owes agency)
- Status lifecycle: `current → in_arrears → settling → awaiting_payment/awaiting_refund → settled/written_off`

**Impact:**
- Add nullable `engagement_id` FK
- Value is **derived** from the parent lease's `engagement_id` — no independent lookup needed
- No structural break — existing unique constraint on `(renter_id, lease_id)` is unchanged
- `CreateRenterAccountRequest` gains `EngagementID *sharedDomain.ID` field

#### 6.5.3 LedgerEntry

**Current shape** (from `internal/modules/financial/domain/ledger_entry.go`):
- Immutable append-only entries with `AccountID`, `AccountType`, `EntryType`
- Optional `PropertyID` set via builder: `WithProperty(propertyID sharedDomain.ID) *LedgerEntry`
- Double-entry linked via `CounterpartyAccountID` and shared `TransactionID`

**Changes:**

Add a new optional field and builder method following the existing pattern:

```go
// In LedgerEntry struct (after PropertyID field at line ~35):
EngagementID *sharedDomain.ID `gorm:"type:uuid;index"` // engagement context

// New builder method (after WithProperty at line ~137):
// WithEngagement sets the engagement context on this entry.
func (e *LedgerEntry) WithEngagement(engagementID sharedDomain.ID) *LedgerEntry {
    e.EngagementID = &engagementID
    return e
}
```

This follows the exact same pattern as the existing `WithProperty()`, `WithSource()`, `WithCounterparty()`, and `WithNotes()` builder methods.

#### 6.5.4 PostRentPaymentDoubleEntry Changes

**Current request struct** (from `internal/modules/financial/application/services/ledger_service.go:248-258`):
```go
type PostRentPaymentDoubleEntryRequest struct {
    RenterAccountID sharedDomain.ID
    OwnerAccountID  sharedDomain.ID
    PaymentAmount   sharedDomain.Money
    CommissionRate  float64
    PropertyID      *sharedDomain.ID   // optional context
    SourceType      string
    SourceID        *sharedDomain.ID
    OccurredAt      time.Time
    Description     string
}
```

**New field:**
```go
EngagementID *sharedDomain.ID `json:"engagement_id,omitempty"` // same pattern as PropertyID
```

**Changes to the function body** (currently at lines 266-424):

Both the renter payment entry and owner credit entry get tagged with `engagement_id`:

```go
// After the existing PropertyID block (~line 340-342):
if req.EngagementID != nil {
    renterEntry.WithEngagement(*req.EngagementID)
}

// After the existing PropertyID block (~line 370-372):
if req.EngagementID != nil {
    ownerEntry.WithEngagement(*req.EngagementID)
}
```

**Commission rate source:** Currently from `req.CommissionRate` (which comes from `ownerAccount.CommissionRate` at the caller). Under the Engagement model, this value would come from `Engagement.CommissionRate` instead, making commission rates engagement-specific. The `PostRentPaymentDoubleEntry` function itself doesn't change — the caller passes the right rate.

#### 6.5.5 Impact on Existing Financial Features

| Feature | Current Behavior | With Engagement | Breaking? |
|---------|-----------------|-----------------|-----------|
| Account Ledger UI | Lists all entries for an account | Add engagement filter/grouping to ledger view | No (additive) |
| Owner statements | All entries for one OwnerAccount | Can generate per-engagement statements by filtering `engagement_id` | No (additive) |
| Renter settlement | Already lease-scoped via `RenterAccount.LeaseID` | `engagement_id` is additional metadata, no logic change | No |
| Commission calculation | `OwnerAccount.CommissionRate` | `Engagement.CommissionRate` (caller passes to `PostRentPaymentDoubleEntry`) | Minor (rate source changes) |
| Tax service fee posting | Not yet implemented | New `PostTaxServiceFeeEntry` using `TaxEngagement.engagement_id` | New feature |

#### 6.5.6 Property Domain Object Impact

The `Property` entity (`internal/modules/property/domain/property.go`) is currently **heavily rental-oriented**. The Engagement model requires decoupling rental assumptions from the core property record.

**Rental-specific elements on Property today:**

| Element | Type | Rental-Specific? | Engagement Model Change |
|---------|------|-----------------|------------------------|
| `PropertyStatus` enum | `available`, `partially_rented`, `fully_rented`, `rented` | Yes — derived from unit occupancy | Becomes a **projection** derived from active engagements, not stored directly |
| `PropertyStatus` enum | `sold`, `under_construction`, `maintenance`, `terminated`, `inactive` | No — asset lifecycle | Keep on Property (these describe the physical asset) |
| `RecalculateStatusFromUnits()` | Method | Yes — recalculates status from unit occupancy | Moves to `RentalEngagement` logic. Property.PropertyStatus becomes: `active` (has engagements), `inactive`, `under_construction` |
| `CanBeRented()` | Method | Yes | Moves to RentalEngagement (check: does property have an active RentalEngagement?) |
| `IsMultiUnit`, `TotalUnits` | Fields | Rental-oriented but physically descriptive | Keep on Property (physical attribute, not management-specific) |
| `Characteristics` (Bedrooms, Bathrooms, Furnishing) | Embedded struct | Rental-oriented but physically descriptive | Keep on Property (physical attributes useful for both rental listings and tax valuation) |
| `RentalListings`, `SalesListings` | GORM relationships | Yes — directly loaded with Property | Move to engagement-scoped queries. Property no longer eager-loads these. |
| `MaintenanceRequests` | GORM relationship | Yes — loaded with Property | Move to engagement-scoped queries |
| `OwnerID`, `ManagerID` | FK fields | No — ownership is asset-level | Keep on Property |

**New field on Property:**

```go
// ManagementScope indicates the primary management purpose for this property.
// This is a pragmatic field for Phase 1 (Alternative A) that also serves
// as a hint for engagement creation in Phase 3.
type ManagementScope string

const (
    ManagementScopeFull    ManagementScope = "full_management"  // Rental + financial + tax + maintenance
    ManagementScopeRental  ManagementScope = "rental"           // Rental management only
    ManagementScopeTaxOnly ManagementScope = "tax_only"         // Tax management only
    ManagementScopeSales   ManagementScope = "sales"            // Sales management only
    ManagementScopeCustom  ManagementScope = "custom"           // Custom scope (defined by agreement)
)

// On Property struct:
ManagementScope ManagementScope `json:"management_scope" gorm:"size:30;default:'full_management'"`
```

**PropertyStatus simplification under Engagement model:**

Current (rental-centric):
```
available → partially_rented → fully_rented
                              → sold / terminated / inactive
```

Proposed (engagement-aware):
```
active            → Property has at least one active engagement
under_construction → Physical state, no engagements expected
maintenance       → Temporary physical unavailability
inactive          → Soft delete / decommissioned
```

The rental-specific statuses (`available`, `partially_rented`, `fully_rented`) move to the `RentalEngagement` level, where `RecalculateStatusFromUnits()` continues to work but scoped to the engagement rather than the property.

**Key principle**: Property describes **what exists physically**. Engagement describes **why the agency is involved**. Fields that describe the physical asset (bedrooms, area, GPS, legal info) stay on Property. Fields that describe management context (rental status, listing state, maintenance scope) move to or derive from Engagements.

### 6.6 Legacy Combo Import Processor Impact

The legacy combo import processor (`internal/modules/import/infrastructure/processors/legacy_combo_import_processor.go`) is the primary bulk data ingestion path. Here is the detailed impact analysis.

#### 6.6.1 Current Import Flow

The `processFullLease` method (lines 1610-1755) executes these phases:

```
Phase 1: ensureOwnerExists()        → Owner + PropertyTaxAccount (owner-level) + OwnerAccount
           ├── Creates Owner via ownerService.CreateOwner()
           ├── Creates PropertyTaxAccount if owner_tax_id present (non-blocking)
           │     → Owner-level entity: unique(tenant_id, owner_id, jurisdiction_code)
           │     → Stores encrypted NCC/Tax ID per owner per jurisdiction
           │     → NOT property-scoped (no property_id on this table)
           └── Creates OwnerAccount via ownerAccountService.OpenAccount() (non-blocking)

Phase 2: ensurePropertyAndUnitExist() → Property + Unit
           ├── Creates Property via propertyService.CreateProperty()
           └── Creates Unit via unitService.CreateUnit() (if unit_number present)

Phase 3: ensureRenterExists()        → Renter
           └── Creates Renter via renterService.CreateProfile()

Phase 4: trackRenterLeaseStatus()    → Tracks active vs. historical for PostProcess

Phase 5: createLease()               → Lease
           └── Creates Lease via leaseService.CreateLease()

Phase 6: createRenterAccount()       → RenterAccount (non-blocking)
           ├── Creates RenterAccount via renterAccountService.CreateRenterAccount()
           └── For terminated/expired leases: InitiateSettlement + CompleteSettlement
```

> **Important: PropertyTaxAccount is owner-level, not property-level.**
> The `tax.property_tax_accounts` table stores the owner's NCC/Tax ID per jurisdiction (e.g., one NCC for Côte d'Ivoire). It does NOT have a `property_id` column. The property-level tax entity is `tax.tax_accounts`, which is NOT created during the combo import. This distinction matters for engagement scoping:
> - `PropertyTaxAccount` (owner-level) → not engagement-scoped
> - `tax.tax_accounts` (property-level) → gets `engagement_id` FK to `TaxEngagement`

#### 6.6.2 New Import Flow with Engagement

```
Phase 1:   ensureOwnerExists()         → Owner + PropertyTaxAccount (owner-level) + OwnerAccount
                                          (UNCHANGED — PropertyTaxAccount remains owner-scoped)

Phase 2:   ensurePropertyAndUnitExist() → Property + Unit
                                          (UNCHANGED)

Phase 2.5: ensureEngagementExists()     → NEW: RentalEngagement + TaxEngagement
             ├── Creates RentalEngagement for all properties (since we're in processFullLease)
             ├── Creates TaxEngagement if owner has a PropertyTaxAccount
             │     → Checks ownerAccountCache to determine if owner has tax registration
             └── Uses cache for idempotency

Phase 3:   ensureRenterExists()         → Renter (UNCHANGED)

Phase 4:   trackRenterLeaseStatus()     → (UNCHANGED)

Phase 5:   createLease()                → Lease (now with engagement_id)
             └── CreateLeaseRequest gains EngagementID field

Phase 6:   createRenterAccount()        → RenterAccount (now with engagement_id)
             └── CreateRenterAccountRequest gains EngagementID field
```

#### 6.6.3 New `ensureEngagementExists()` Method

```go
// ensureEngagementExists creates or retrieves engagements for a property.
// Called after property creation, before lease creation.
func (p *LegacyComboImportProcessor) ensureEngagementExists(
    ctx context.Context,
    propertyID, ownerID, tenantID, userID sharedDomain.ID,
    hasTaxAccount bool,
) (rentalEngagementID sharedDomain.ID, taxEngagementID *sharedDomain.ID, err error) {

    // --- Rental Engagement (always created for lease imports) ---
    cacheKey := fmt.Sprintf("%s:%s:RENTAL", ownerID.String(), propertyID.String())
    p.cacheMutex.RLock()
    if id, ok := p.engagementCache[cacheKey]; ok {
        p.cacheMutex.RUnlock()
        rentalEngagementID = id
    } else {
        p.cacheMutex.RUnlock()
        // Check if engagement already exists in DB
        existing, _ := p.engagementService.GetByPropertyAndType(ctx, propertyID, "RENTAL", tenantID)
        if existing != nil {
            rentalEngagementID = existing.ID
        } else {
            resp, createErr := p.engagementService.CreateEngagement(ctx, CreateEngagementRequest{
                PropertyID:     propertyID,
                EngagementType: "RENTAL",
                Status:         "active",
                StartDate:      time.Now(),
            }, tenantID, userID)
            if createErr != nil {
                return sharedDomain.ID{}, nil, fmt.Errorf("rental engagement creation failed: %w", createErr)
            }
            rentalEngagementID = resp.ID
        }
        p.cacheMutex.Lock()
        p.engagementCache[cacheKey] = rentalEngagementID
        p.cacheMutex.Unlock()
    }

    // --- Tax Engagement (only if owner has a PropertyTaxAccount registration) ---
    // hasTaxAccount is determined by checking if the ownerID was seen during
    // Phase 1 with an owner_tax_id field. The processor tracks this via:
    //   ownerHasTaxAccount map[sharedDomain.ID]bool  (new field on processor)
    if hasTaxAccount {
        taxCacheKey := fmt.Sprintf("%s:%s:TAX", ownerID.String(), propertyID.String())
        p.cacheMutex.RLock()
        if id, ok := p.engagementCache[taxCacheKey]; ok {
            p.cacheMutex.RUnlock()
            taxEngagementID = &id
        } else {
            p.cacheMutex.RUnlock()
            existing, _ := p.engagementService.GetByPropertyAndType(ctx, propertyID, "TAX", tenantID)
            if existing != nil {
                taxEngagementID = &existing.ID
            } else {
                resp, createErr := p.engagementService.CreateEngagement(ctx, CreateEngagementRequest{
                    PropertyID:     propertyID,
                    EngagementType: "TAX",
                    Status:         "active",
                    StartDate:      time.Now(),
                }, tenantID, userID)
                if createErr != nil {
                    // Non-blocking: log warning, same pattern as PropertyTaxAccount creation
                    fmt.Printf("[LegacyComboImport] Warning: failed to create TaxEngagement for property %s: %v\n",
                        propertyID, createErr)
                } else {
                    taxEngagementID = &resp.ID
                }
            }
            if taxEngagementID != nil {
                p.cacheMutex.Lock()
                p.engagementCache[taxCacheKey] = *taxEngagementID
                p.cacheMutex.Unlock()
            }
        }
    }

    return rentalEngagementID, taxEngagementID, nil
}
```

#### 6.6.4 New Service Dependency on Processor Struct

The `LegacyComboImportProcessor` struct (currently at lines 54-86) gains:

```go
// New field on the processor struct:
engagementService EngagementService

// New cache:
engagementCache map[string]sharedDomain.ID // "ownerID:propertyID:TYPE" → engagement ID
```

**Required interface:**
```go
type EngagementService interface {
    CreateEngagement(ctx context.Context, req CreateEngagementRequest, tenantID, userID sharedDomain.ID) (*EngagementResponse, error)
    GetByPropertyAndType(ctx context.Context, propertyID sharedDomain.ID, engagementType string, tenantID sharedDomain.ID) (*EngagementResponse, error)
}
```

#### 6.6.5 Changes to Existing Request Structs

| Request Struct | Module | New Field | Required? |
|---------------|--------|-----------|-----------|
| `CreateLeaseRequest` | rental | `EngagementID sharedDomain.ID` | Yes (for new records) |
| `CreateRenterAccountRequest` | financial | `EngagementID *sharedDomain.ID` | No (nullable, derived from lease) |
| `CreatePropertyTaxAccountRequest` | tax | `EngagementID *sharedDomain.ID` | No (nullable, can be linked later) |

#### 6.6.6 Tax-Only Property Import

Today the combo import only supports `processFullLease` (which requires renter + lease data). A **tax-only property import** would need a new row type that runs a subset of the existing phases:

**New `RowTypeTaxProperty`** (to be added to the `RowType` enum alongside existing `RowTypeOwnerOnly`, `RowTypePropertyOnly`, `RowTypeFullLease`, etc.):

```
processTaxProperty()
  Phase 1:   ensureOwnerExists()         → Owner + PropertyTaxAccount + OwnerAccount
               ├── Same as full lease flow
               ├── PropertyTaxAccount created from owner_tax_id (non-blocking)
               └── OwnerAccount created (non-blocking)

  Phase 2:   ensurePropertyAndUnitExist() → Property (with management_scope = tax_only)
               ├── Creates Property with ManagementScope = "tax_only"
               └── NO unit creation (tax-only properties don't need units)

  Phase 2.5: ensureEngagementExists()     → TaxEngagement only (NO RentalEngagement)
               └── Creates TaxEngagement if owner has PropertyTaxAccount

  (Phases 3-6 skipped: no renter, no lease, no renter account)
```

**Row type detection logic** (in `classifyRow()`):

A row is classified as `RowTypeTaxProperty` when:
- `owner_*` fields are present (owner_email or owner_phone)
- `property_*` fields are present (property title, city, country)
- `owner_tax_id` is present
- `renter_*` fields are **absent** (no renter_phone, no renter_first_name)
- `lease_*` fields are **absent** (no lease_start_date, no lease_rent_amount)

**CSV template for tax-only import:**

| Column | Required | Description |
|--------|----------|-------------|
| `legacy_owner_id` | Yes | Unique owner identifier in source system |
| `owner_first_name` | Yes | Owner first name |
| `owner_last_name` | Yes | Owner last name |
| `owner_email` | No | Owner email (synthetic generated if absent) |
| `owner_phone` | Yes | Owner phone number |
| `owner_tax_id` | Yes | NCC / Tax ID (triggers PropertyTaxAccount creation) |
| `legacy_property_id` | Yes | Unique property identifier in source system |
| `property_title` | Yes | Property title/name |
| `property_city` | Yes | City |
| `property_country` | Yes | Country |
| `property_type` | No | residential, commercial, land, etc. (default: residential) |
| `property_address_*` | No | Address fields |
| `property_cadastral_*` | No | Cadastral data (lot_number, section, parcel, block) |
| `property_declared_value` | No | Declared value for tax assessment |

This template is a strict subset of the existing combo import template. The importer auto-detects the row type, so agencies can mix full lease rows and tax-only rows in the same CSV file.

### 6.7 New Module Structure: `engagement`

The Engagement module follows MAAGI's standard DDD conventions:

```
internal/modules/engagement/
├── domain/
│   ├── engagement.go          # Aggregate root (struct from 6.2)
│   ├── engagement_type.go     # RENTAL, SALES, TAX type enum + validation
│   ├── engagement_status.go   # Status enum + transition rules
│   ├── events.go              # EngagementCreatedEvent, EngagementActivatedEvent, etc.
│   └── repositories.go        # EngagementRepository interface
├── application/
│   └── services/
│       └── engagement_service.go  # CreateEngagement, ActivateEngagement,
│                                  # PauseEngagement, CloseEngagement,
│                                  # GetByPropertyAndType, ListByProperty
├── infrastructure/
│   └── repositories/
│       └── engagement_repository.go  # GORM implementation against engagement.engagements
└── interfaces/
    └── http/
        └── engagement_handler.go  # REST endpoints (see 6.11)
```

**Design decisions:**

- **Single table, not per-type tables**: Use a single `engagement.engagements` table with a `metadata` JSONB column for type-specific fields. This avoids the overhead of per-type tables in v1 while keeping the door open for splitting later.
- **No separate `RentalEngagement` / `TaxEngagement` Go types in v1**: Use the base `Engagement` struct with `EngagementType` discriminator. Type-specific logic lives in the service layer (e.g., "closing a RENTAL engagement requires no active leases").
- **Schema**: Own `engagement` PostgreSQL schema, consistent with the schema-per-module pattern (`user_management`, `property_management`, `rental_management`, `financial_management`, etc.).

### 6.8 Database Migration Design

The migration consists of five logical steps, all in a single migration file:

```sql
-- +goose Up
-- +goose StatementBegin
-- Migration: Add engagement schema and entity
-- Purpose: Introduce the Engagement aggregate for multi-purpose property management
-- Date: YYYY-MM-DD

-- =============================================================================
-- STEP 1: Create engagement schema
-- =============================================================================
CREATE SCHEMA IF NOT EXISTS engagement;

-- =============================================================================
-- STEP 2: Create engagements table
-- =============================================================================
CREATE TABLE IF NOT EXISTS engagement.engagements (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by      UUID,
    updated_by      UUID,
    version         INTEGER NOT NULL DEFAULT 1,

    -- Core identity
    property_id     UUID NOT NULL,
    agency_id       UUID NOT NULL,
    engagement_type VARCHAR(20) NOT NULL,  -- RENTAL, SALES, TAX
    status          VARCHAR(20) NOT NULL DEFAULT 'draft',

    -- Temporal scope
    start_date      TIMESTAMPTZ NOT NULL,
    end_date        TIMESTAMPTZ,

    -- Financial terms (from ManagementAgreement)
    commission_type VARCHAR(20),
    commission_rate NUMERIC(5,2),

    -- Legal backing
    agreement_id    UUID,

    -- Type-specific extension
    metadata        JSONB DEFAULT '{}',
    notes           TEXT,

    -- Soft delete
    deleted_at      TIMESTAMPTZ
);

-- Only one active engagement per type per property
CREATE UNIQUE INDEX IF NOT EXISTS idx_engagement_active_unique
    ON engagement.engagements (property_id, engagement_type)
    WHERE status = 'active' AND deleted_at IS NULL;

-- Query indexes
CREATE INDEX IF NOT EXISTS idx_engagement_property ON engagement.engagements (property_id);
CREATE INDEX IF NOT EXISTS idx_engagement_tenant ON engagement.engagements (tenant_id);
CREATE INDEX IF NOT EXISTS idx_engagement_type_status ON engagement.engagements (engagement_type, status);
CREATE INDEX IF NOT EXISTS idx_engagement_agreement ON engagement.engagements (agreement_id) WHERE agreement_id IS NOT NULL;

COMMENT ON TABLE engagement.engagements IS 'Represents a specific agency service (rental, sales, tax) for a property';
COMMENT ON COLUMN engagement.engagements.engagement_type IS 'RENTAL, SALES, or TAX';
COMMENT ON COLUMN engagement.engagements.status IS 'draft, active, paused, or closed';

-- =============================================================================
-- STEP 3: Add engagement_id FK to existing tables (all nullable for migration)
-- =============================================================================

-- rental.leases
ALTER TABLE rental.leases
    ADD COLUMN IF NOT EXISTS engagement_id UUID;
CREATE INDEX IF NOT EXISTS idx_leases_engagement ON rental.leases (engagement_id)
    WHERE engagement_id IS NOT NULL;

-- financial.renter_accounts
ALTER TABLE financial.renter_accounts
    ADD COLUMN IF NOT EXISTS engagement_id UUID;
CREATE INDEX IF NOT EXISTS idx_renter_accounts_engagement ON financial.renter_accounts (engagement_id)
    WHERE engagement_id IS NOT NULL;

-- financial.ledger_entries
ALTER TABLE financial.ledger_entries
    ADD COLUMN IF NOT EXISTS engagement_id UUID;
CREATE INDEX IF NOT EXISTS idx_ledger_entries_engagement ON financial.ledger_entries (engagement_id)
    WHERE engagement_id IS NOT NULL;

-- property.rental_listings
ALTER TABLE property.rental_listings
    ADD COLUMN IF NOT EXISTS engagement_id UUID;

-- property.sales_listings
ALTER TABLE property.sales_listings
    ADD COLUMN IF NOT EXISTS engagement_id UUID;

-- tax.tax_accounts (property-level tax entity — NOT tax.property_tax_accounts which is owner-level)
ALTER TABLE tax.tax_accounts
    ADD COLUMN IF NOT EXISTS engagement_id UUID;
CREATE INDEX IF NOT EXISTS idx_tax_accounts_engagement ON tax.tax_accounts (engagement_id)
    WHERE engagement_id IS NOT NULL;

-- maintenance.maintenance_requests
ALTER TABLE maintenance.maintenance_requests
    ADD COLUMN IF NOT EXISTS engagement_id UUID;

-- property.properties (add management_scope for Phase 1 compatibility)
ALTER TABLE property.properties
    ADD COLUMN IF NOT EXISTS management_scope VARCHAR(30) DEFAULT 'full_management';

-- =============================================================================
-- STEP 4: Data backfill — auto-create engagements from existing data
-- =============================================================================

-- Create a RentalEngagement for each property that has leases
INSERT INTO engagement.engagements (tenant_id, property_id, agency_id, engagement_type, status, start_date, created_by)
SELECT DISTINCT
    l.tenant_id,
    l.property_id,
    l.tenant_id,          -- agency_id defaults to tenant in single-agency model
    'RENTAL',
    'active',
    COALESCE(MIN(l.start_date), NOW()),
    '00000000-0000-0000-0000-000000000000'  -- system migration user
FROM rental.leases l
WHERE l.deleted_at IS NULL
GROUP BY l.tenant_id, l.property_id
ON CONFLICT DO NOTHING;

-- Create a TaxEngagement for each property that has a property-level tax account
-- Note: uses tax.tax_accounts (property-level), NOT tax.property_tax_accounts (owner-level)
INSERT INTO engagement.engagements (tenant_id, property_id, agency_id, engagement_type, status, start_date, created_by)
SELECT DISTINCT
    ta.tenant_id,
    ta.property_id,
    ta.tenant_id,
    'TAX',
    'active',
    COALESCE(ta.created_at, NOW()),
    '00000000-0000-0000-0000-000000000000'
FROM tax.tax_accounts ta
WHERE ta.deleted_at IS NULL
ON CONFLICT DO NOTHING;

-- =============================================================================
-- STEP 5: Backfill engagement_id on existing records
-- =============================================================================

-- Backfill leases
UPDATE rental.leases l
SET engagement_id = e.id
FROM engagement.engagements e
WHERE e.property_id = l.property_id
  AND e.tenant_id = l.tenant_id
  AND e.engagement_type = 'RENTAL'
  AND e.status = 'active'
  AND l.engagement_id IS NULL;

-- Backfill renter accounts (via lease)
UPDATE financial.renter_accounts ra
SET engagement_id = l.engagement_id
FROM rental.leases l
WHERE l.id = ra.lease_id
  AND l.engagement_id IS NOT NULL
  AND ra.engagement_id IS NULL;

-- Backfill property-level tax accounts
UPDATE tax.tax_accounts ta
SET engagement_id = e.id
FROM engagement.engagements e
WHERE e.property_id = ta.property_id
  AND e.tenant_id = ta.tenant_id
  AND e.engagement_type = 'TAX'
  AND e.status = 'active'
  AND ta.engagement_id IS NULL;

-- Backfill maintenance requests (from property's active rental engagement)
UPDATE maintenance.maintenance_requests mr
SET engagement_id = e.id
FROM engagement.engagements e
WHERE e.property_id = mr.property_id
  AND e.tenant_id = mr.tenant_id
  AND e.engagement_type = 'RENTAL'
  AND e.status = 'active'
  AND mr.engagement_id IS NULL;

-- Note: ledger_entries are NOT backfilled by default (too many records, too complex to infer).
-- Entries posted after this migration will carry engagement_id.
-- Historical entries can be backfilled via a separate data migration script if needed.

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove management_scope from properties
ALTER TABLE property.properties DROP COLUMN IF EXISTS management_scope;

-- Remove engagement_id from all tables
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS engagement_id;
ALTER TABLE tax.tax_accounts DROP COLUMN IF EXISTS engagement_id;
ALTER TABLE property.sales_listings DROP COLUMN IF EXISTS engagement_id;
ALTER TABLE property.rental_listings DROP COLUMN IF EXISTS engagement_id;
ALTER TABLE financial.ledger_entries DROP COLUMN IF EXISTS engagement_id;
ALTER TABLE financial.renter_accounts DROP COLUMN IF EXISTS engagement_id;
ALTER TABLE rental.leases DROP COLUMN IF EXISTS engagement_id;

-- Drop engagement table and schema
DROP TABLE IF EXISTS engagement.engagements CASCADE;
DROP SCHEMA IF EXISTS engagement;

-- +goose StatementEnd
```

### 6.9 Cross-Module Service Changes

Changes required in each existing module's service layer:

| Service | Method | Change |
|---------|--------|--------|
| `LeaseService.CreateLease()` | Accept `EngagementID`, validate engagement is `RENTAL` type and `active` status | Validate engagement exists and matches property |
| `RenterAccountService.CreateRenterAccount()` | Accept `EngagementID`, pass through to domain entity | Derived from lease's engagement, stored for query convenience |
| `LedgerService.PostRentPaymentDoubleEntry()` | Accept `EngagementID`, call `WithEngagement()` on both entries | Follows existing `PropertyID` pattern exactly |
| `OwnerAccountService.OpenAccount()` | **Unchanged** (Option B keeps 1-per-owner model) | No change needed |
| `PropertyTaxAccountService.CreateAccount()` | **Unchanged** — owner-level entity, not engagement-scoped | Owner-level registration (NCC/Tax ID) is independent of engagements |
| `TaxAccountService` (property-level) | Accept optional `EngagementID` for tax engagement reference | Links property-level `tax.tax_accounts` to `TaxEngagement` |
| `MaintenanceRequestService.CreateRequest()` | Accept optional `EngagementID` for scoping | Defaults to property's active `RentalEngagement` if not provided |
| `RentalListingService.CreateListing()` | Accept `EngagementID`, validate engagement is `RENTAL` | Links listing to rental engagement |
| `SalesListingService.CreateListing()` | Accept `EngagementID`, validate engagement is `SALES` | Links listing to sales engagement |

**Validation pattern** (common across services):
```go
// Example: in LeaseService.CreateLease()
if req.EngagementID != (sharedDomain.ID{}) {
    engagement, err := s.engagementRepo.GetByID(ctx, req.EngagementID, tenantID)
    if err != nil {
        return nil, fmt.Errorf("engagement not found: %w", err)
    }
    if engagement.EngagementType != domain.EngagementTypeRental {
        return nil, sharedDomain.NewDomainError("invalid_engagement_type",
            "Lease can only be created under a RENTAL engagement")
    }
    if engagement.Status != domain.EngagementStatusActive {
        return nil, sharedDomain.NewDomainError("engagement_not_active",
            "Engagement must be active to create a lease")
    }
}
```

### 6.10 ManagementAgreement vs. Engagement Relationship

These two entities serve distinct purposes and must not be confused:

| Aspect | ManagementAgreement | Engagement |
|--------|-------------------|------------|
| **Nature** | Legal document | Operational entity |
| **Purpose** | Defines what services, what terms, what fee percentages | Active execution of a specific service for a specific property |
| **Scope** | One agreement can cover multiple properties and multiple service types | One engagement = one property + one service type |
| **Lifecycle** | `draft → pending_signature → active → expired/terminated` | `draft → active → paused/closed` |
| **Fields** | `ServicesIncluded` (JSONB), `PropertyScope`, `PropertyIDs[]`, commission rates | `EngagementType` (single), `PropertyID` (single), inherited commission rate |

**Relationship: One-to-Many**

One `ManagementAgreement` with `PropertyScope = all_current` and `ServicesIncluded = ["rental", "tax"]` covering 3 properties produces **6 Engagements**:

```
ManagementAgreement (owner: Jean, scope: all_current, services: [rental, tax])
 ├── Property A → RentalEngagement(ACTIVE) + TaxEngagement(ACTIVE)
 ├── Property B → RentalEngagement(ACTIVE) + TaxEngagement(ACTIVE)
 └── Property C → RentalEngagement(ACTIVE) + TaxEngagement(ACTIVE)
```

**How financial terms flow:**

```
ManagementAgreement
  ├── ManagementFeePercentage: 5%     ─→ Engagement.CommissionRate = 5%
  ├── LettingCommissionPercentage: 8%  ─→ RentalEngagement metadata
  └── SaleCommissionPercentage: 3%     ─→ SalesEngagement metadata

Engagement.CommissionRate ─→ PostRentPaymentDoubleEntryRequest.CommissionRate
                          ─→ LedgerEntry (recorded on each posted entry)
```

**Lifecycle independence:**
- An agreement can be `active` while some of its engagements are `paused` (e.g., property temporarily vacant)
- An agreement can be `expired` while engagements remain `active` if a renewal is pending
- Closing an engagement does not close the agreement (other engagements may still be active)
- Terminating an agreement should trigger closing of all its engagements

### 6.11 API Endpoints

REST API for the engagement module, following MAAGI's API guidelines:

```
POST   /api/v1/properties/{propertyId}/engagements
       Create a new engagement for a property.
       Body: { engagementType, startDate, commissionRate?, agreementId?, metadata? }
       Returns: 201 with engagement detail

GET    /api/v1/properties/{propertyId}/engagements
       List all engagements for a property (optionally filter by status/type).
       Query: ?status=active&type=RENTAL
       Returns: 200 with engagement list

GET    /api/v1/engagements/{id}
       Get engagement detail including related entities summary.
       Returns: 200 with engagement detail + counts (leases, accounts, etc.)

PATCH  /api/v1/engagements/{id}
       Update engagement fields (dates, commission rate, metadata, notes).
       Body: { endDate?, commissionRate?, metadata?, notes? }
       Returns: 200 with updated engagement

POST   /api/v1/engagements/{id}/activate
       Transition engagement from draft to active.
       Returns: 200 with updated engagement

POST   /api/v1/engagements/{id}/pause
       Transition engagement from active to paused.
       Body: { reason? }
       Returns: 200 with updated engagement

POST   /api/v1/engagements/{id}/resume
       Transition engagement from paused to active.
       Returns: 200 with updated engagement

POST   /api/v1/engagements/{id}/close
       Close an engagement (validates no active leases/offers).
       Body: { reason?, effectiveDate? }
       Returns: 200 with updated engagement

GET    /api/v1/engagements
       Query engagements across properties.
       Query: ?type=RENTAL&status=ACTIVE&ownerId=...&page=1&pageSize=20
       Returns: 200 with paginated engagement list
```

All endpoints follow MAAGI API conventions:
- `presentation.SendSuccessResponse()` / `presentation.SendErrorResponse()` for response wrapping
- Tenant context extracted from JWT
- Permission checks: `engagements:read`, `engagements:write`, `engagements:close`

### 6.12 UI Changes

#### 6.12.1 Property Detail Page: Engagement Tabs

The Property detail page becomes **engagement-tab-driven** instead of module-driven:

```
Property: 123 Main St
[ Overview ] [ Rental ] [ Tax ] [ Sale ]    ← tabs are engagements, not modules

─── Rental tab ───                 ─── Tax tab ───
• Engagement status badge          • Engagement status badge
• Units & Occupancy                • Assessed Value
• Active Leases                    • Upcoming Payments
• Rent Ledger (filtered)           • Filing History
• Maintenance                      • Agency Service Fees
```

- Tabs are dynamically shown based on which engagements exist for the property
- Each tab shows its engagement status (`active`, `paused`, `closed`) as a badge
- The "Overview" tab shows the property's physical details and ownership info

#### 6.12.2 Engagement-Aware Navigation

RBAC ties naturally to engagement types:

| Role | Engagement Access |
|------|------------------|
| Leasing agent | Rental engagements only |
| Tax specialist | Tax engagements only |
| Sales agent | Sales engagements only |
| Agency manager | All engagements |
| Owner | Read-only across all their property's engagements |

Navigation menus filter properties by engagement type relevant to the user's role.

#### 6.12.3 Engagement Creation Wizard

When onboarding a new property, the creation flow includes:
1. Property basic info (address, type, ownership)
2. **Service selection**: checkboxes for Rental / Sales / Tax management
3. For each selected service: engagement-specific fields (commission rate, start date)
4. Link to ManagementAgreement (optional, can be created later)

This replaces the current assumption that all properties are rental-managed.

#### 6.12.4 Owner Account Ledger Enhancement

The existing owner account ledger view gains:
- Engagement filter dropdown (All / Rental / Tax / Sales)
- Engagement grouping option for statements
- Per-engagement subtotals in owner statements

### 6.13 Effort, Risk, and Migration Strategy

#### 6.13.1 Phased Implementation Plan

| Phase | Scope | Effort | Dependencies |
|-------|-------|--------|-------------|
| **Phase 1: Core Entity** | `engagement` module (domain, repo, service), migration (steps 1-2), API endpoints | 1-1.5 weeks | None |
| **Phase 2: FK Migration** | Add `engagement_id` to existing tables (step 3), data backfill (steps 4-5) | 1 week | Phase 1 |
| **Phase 3: Service Integration** | Update `LeaseService`, `LedgerService`, `RenterAccountService` to accept/validate `engagement_id` | 1-1.5 weeks | Phase 2 |
| **Phase 4: Import Processor** | Add `ensureEngagementExists()` to `LegacyComboImportProcessor`, update request structs | 0.5-1 week | Phase 3 |
| **Phase 5: Frontend** | Property detail engagement tabs, engagement creation wizard, ledger filters | 2-3 weeks | Phase 3 |
| **Phase 6: Hardening** | Make `engagement_id` NOT NULL on `rental.leases` for new records, add FK constraints | 0.5 week | Phases 4-5 |

**Total estimated effort: 6-8 weeks** (3-4 weeks backend + 2-3 weeks frontend + 1 week testing/hardening)

#### 6.13.2 Risk Matrix

| Risk | Likelihood | Impact | Mitigation |
|------|-----------|--------|------------|
| Data migration corrupts existing records | Low | High | Run backfill in transaction, validate row counts before/after, test on staging dump first |
| Performance degradation from new JOINs | Medium | Medium | All new `engagement_id` columns are indexed, queries use existing patterns |
| Existing API consumers break | Low | High | `engagement_id` is nullable on all existing endpoints (additive, not breaking) |
| Import processor regression | Medium | High | Engagement creation is non-blocking (same pattern as `PropertyTaxAccount`), existing tests cover core flow |
| Commission rate ambiguity during transition | Medium | Low | During migration, `OwnerAccount.CommissionRate` remains authoritative; `Engagement.CommissionRate` is additive until all callers migrate |
| Partial adoption (some records with engagement, some without) | High | Low | By design — `engagement_id` is nullable during transition, all queries handle NULL gracefully |

#### 6.13.3 Backward Compatibility

- All new `engagement_id` columns are **nullable** — existing code continues to work without modification
- No existing unique constraints are changed
- No existing API response shapes change (engagement data is additive)
- The `OwnerAccount` structure is **unchanged** (Option B)
- The import processor's existing phases continue to work; Phase 2.5 is inserted between existing phases

#### 6.13.4 Rollback Strategy

- **Phase 1-2**: Drop `engagement` schema and remove `engagement_id` columns. No data loss — engagement records are new.
- **Phase 3-4**: Revert service changes. Existing records keep their `engagement_id` values (harmless — columns remain nullable).
- **Phase 5**: Revert frontend changes independently.
- **Emergency**: The migration can be reversed with `ALTER TABLE ... DROP COLUMN IF EXISTS engagement_id` on each table, since the column is nullable and non-breaking.

---

## 7. Recommendation

### Immediate Need (unblock tax-only tenants)

**Alternative A** is the fastest path with minimal risk. Adding `management_scope` to properties and a `tax_only` status allows agencies to register properties for tax management without disrupting existing workflows.

### Medium-Term (formalize service scoping)

**Alternative B** evolves the agreement model into explicit service contracts. This is a natural stepping stone toward the Engagement pattern — the `ManagementAgreement` with `ServiceTypes` is conceptually close to an Engagement.

### Long-Term Target Architecture

The **Engagement pattern** (Section 6) should be the strategic target. It cleanly solves not just tax-only properties but also the For Sale gap, concurrent management types, multi-agency support, and engagement-scoped financials. Alternatives A and B are compatible stepping stones:

**Phased approach**:
1. **Phase 1** (now): Implement **Alternative A** — add `management_scope` to Property, unblock tax-only tenants immediately
2. **Phase 2** (next quarter): Implement **Alternative B** — formalize service types on ManagementAgreement, support mixed portfolios
3. **Phase 3** (future): Introduce the **Engagement aggregate** — promote ManagementAgreement + ServiceTypes into a proper Engagement entity, migrate existing relationships under engagement scope
4. **Phase 4** (optional): Consider **Alternative C** only if tax-only properties develop fundamentally different data needs that justify a separate entity

Each phase is independently valuable and backward-compatible with the previous one.

---

## 8. Acceptance Criteria (Common to All Alternatives)

### 8.1 Property Registration
- [ ] Agency can register a property for tax management only
- [ ] Tax-only property creation requires minimal fields (title, location, type, owner)
- [ ] Tax-only properties do not appear in rental dashboards or occupancy stats
- [ ] Tax-only properties appear in tax management views

### 8.2 Tax Account Linking
- [ ] Tax accounts can be created for tax-only properties
- [ ] Tax declarations, assessments, and payments work for tax-only properties
- [ ] Compliance tracking works for tax-only properties

### 8.3 Owner Management
- [ ] Owner detail view clearly distinguishes tax-only vs. fully managed properties
- [ ] Owner property stats exclude tax-only properties from rental metrics
- [ ] Tax-only property count is shown separately

### 8.4 Import Support
- [ ] CSV import supports tax-only property creation
- [ ] Import validates required fields based on management scope

### 8.5 Hierarchy Integrity
- [ ] Tax-only properties cannot have Units, Leases, or Renters created
- [ ] Tax-only properties cannot have RentalListings or SalesListings created
- [ ] For Rent properties continue to follow full Unit → Lease → Renter chain unchanged
- [ ] For Sale properties continue to support SalesListing → SalesOffer unchanged
- [ ] OwnerAccount correctly excludes tax-only properties from commission calculations
- [ ] Property status recalculation skips tax-only properties

### 8.6 UI/UX
- [ ] Clear visual distinction between tax-only and fully managed properties
- [ ] Tax-only property views omit irrelevant rental/maintenance sections
- [ ] Navigation adapts to show relevant options per management scope
- [ ] Owner detail shows separate stats for managed vs. tax-only properties

---

## 9. i18n Translations

### 9.1 English

```json
{
  "managementScope": {
    "label": "Management Scope",
    "full": "Full Management",
    "taxOnly": "Tax Management Only",
    "rental": "Rental Management",
    "custom": "Custom",
    "description": {
      "full": "Rental, financial, tax, and maintenance management",
      "taxOnly": "Property tax declarations, assessments, and compliance only",
      "rental": "Rental and financial management only",
      "custom": "Custom service scope defined by agreement"
    }
  },
  "taxProperty": {
    "title": "Tax Properties",
    "create": "Register Tax Property",
    "cadastral": "Cadastral Information",
    "valuation": "Property Valuation",
    "declaredValue": "Declared Value",
    "assessedValue": "Assessed Value",
    "landArea": "Land Area",
    "builtArea": "Built Area",
    "usageType": "Property Usage",
    "usageTypes": {
      "ownerOccupied": "Owner Occupied",
      "rented": "Rented",
      "vacant": "Vacant",
      "mixed": "Mixed Use"
    }
  }
}
```

### 9.2 French

```json
{
  "managementScope": {
    "label": "Portee de gestion",
    "full": "Gestion complete",
    "taxOnly": "Gestion fiscale uniquement",
    "rental": "Gestion locative",
    "custom": "Personnalise",
    "description": {
      "full": "Gestion locative, financiere, fiscale et maintenance",
      "taxOnly": "Declarations fiscales, evaluations et conformite uniquement",
      "rental": "Gestion locative et financiere uniquement",
      "custom": "Portee de service definie par le mandat"
    }
  },
  "taxProperty": {
    "title": "Biens fiscaux",
    "create": "Enregistrer un bien fiscal",
    "cadastral": "Informations cadastrales",
    "valuation": "Evaluation du bien",
    "declaredValue": "Valeur declaree",
    "assessedValue": "Valeur evaluee",
    "landArea": "Surface du terrain",
    "builtArea": "Surface batie",
    "usageType": "Usage du bien",
    "usageTypes": {
      "ownerOccupied": "Occupe par le proprietaire",
      "rented": "Loue",
      "vacant": "Vacant",
      "mixed": "Usage mixte"
    }
  }
}
```

---

## 10. Security Considerations

- **Permission scoping**: Tax-only properties should be accessible with `tax:read` / `tax:write` permissions, not requiring `properties:write`
- **RLS**: All new tables must have Row-Level Security with tenant isolation policies
- **Data isolation**: Tax-only properties should not leak into rental reports or financial dashboards
- **Audit trail**: All scope changes (tax-only → full management) must be logged

---

## 11. Future Enhancements

### 11.1 Scope Upgrade Path
Allow an owner to upgrade a tax-only property to full management:
- Auto-populate property record from tax property data
- Link tax history to the full property
- Trigger agreement update for expanded services

### 11.2 Multi-Service Agreements
Support agreements that cover different services for different properties within the same portfolio:
- Property A: Full management
- Property B: Tax only
- Property C: Rental + tax (no maintenance)

### 11.3 Tax-Only Import Template
Dedicated CSV import template with tax-specific fields:
- Owner info, property location, cadastral data, declared value
- No bedrooms, bathrooms, rent amount, unit structure

### 11.4 For Sale Closing Workflow
Complete the For Sale management type with:
- Sales transaction entity tracking buyer, price, closing date, and commission
- Financial integration: commission from sale flows into OwnerAccount
- Property status auto-transition: `available` → `sold` on closing
- Document management for sale contracts and title transfers
- This would complete all three management types as first-class citizens

### 11.5 Tax Dashboard Enhancement
Unified tax dashboard showing:
- Tax-only properties alongside fully managed properties
- Compliance status across all property types
- Upcoming declaration deadlines by jurisdiction

### 11.6 Management Type Transitions
Support changing a property's management type over its lifecycle:
- Tax Only → For Rent (owner decides to rent out the property)
- For Rent → For Sale (owner decides to sell)
- For Rent → Tax Only (agency loses rental mandate, keeps tax mandate)
- Each transition should preserve historical data and migrate relevant records
