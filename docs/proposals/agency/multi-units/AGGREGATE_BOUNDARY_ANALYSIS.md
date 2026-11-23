# Aggregate Boundary Analysis: Unit as Aggregate Root

This document analyzes a proposed DDD aggregate model that promotes Unit to an Aggregate Root, separating it from the Property aggregate. It covers both **rental** and **sales** workflows.

---

## Version History

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2024-12-28 | Claude | Initial proposal with rental flow analysis |
| 1.1 | 2024-12-28 | Claude | Added sales support (Buyer, SalesContract, Unit status extensions) |
| 1.2 | 2024-12-28 | Claude | Replaced forSale/forRent flags with Listing-based availability; Added maintenance module impact; Added tenant/lease workflows (UI + bulk import) |
| 1.3 | 2024-12-28 | Claude | Added detailed lease→renter workflow ordering analysis; Orphan prevention strategies; Current API payloads and required changes |
| 1.4 | 2024-12-28 | Claude | Refactored event-driven workflow to leverage existing outbox/inbox pattern and async import infrastructure |
| 1.5 | 2024-12-28 | Claude | Added end-to-end UI workflow mockups (Section 14) for villa and multi-unit scenarios with API calls and events; Added comprehensive bulk import workflows (Section 15) showing CSV templates, APIs, and events for all entity types |
| 1.6 | 2024-12-28 | Claude | Fixed API endpoints: `/api/v1/rental/leases` and `/api/v1/rental/renters`; Changed units endpoint to bulk POST by default; Moved portal invitation from renter creation to lease activation |

---

## Key Principles (Proposed)

### Core Entities

| Principle | Definition |
|-----------|------------|
| **Property** | The physical asset (building, house, duplex, complex) |
| **Unit** | The transactable entity (can be rented OR sold) |
| **Listing** | Marketing wrapper (SalesListing or RentalListing) |

### Rental Flow

| Principle | Definition |
|-----------|------------|
| **Lease** | Time-bound occupancy agreement between Unit and Renter(s) |
| **Renter** | Individual or company that occupies a unit |
| **Vacancy** | A Unit without an active lease |

### Sales Flow

| Principle | Definition |
|-----------|------------|
| **SalesContract** | Ownership transfer agreement between Unit and Buyer(s) |
| **Buyer** | Individual or company acquiring ownership of a unit |
| **Availability** | A Unit without a pending/completed sale |

---

## 1. Proposed Aggregate Model

### Property Aggregate

```go
type Property struct {
    id           PropertyID
    tenantID     TenantID
    ownerID      OwnerID

    name         string
    propertyType PropertyType
    address      Address
    timezone     string
}
```

**Key Design Decision:** Property does NOT own units directly. Units reference property by ID.

**Benefits:**
- Avoids large aggregate loads
- Property operations don't lock units
- Clean separation of concerns

---

### Unit Aggregate

```go
type Unit struct {
    id         UnitID
    tenantID   TenantID
    propertyID PropertyID

    unitNumber string
    rent       Money
    status     UnitStatus
}

func (u *Unit) MarkOccupied() error {
    if u.status != Vacant {
        return errors.New("unit not vacant")
    }
    u.status = Occupied
    return nil
}

func (u *Unit) Vacate() {
    u.status = Vacant
}
```

**Responsibility:**
- Rentable characteristics
- Vacancy state management
- Enforces "can this unit be leased?" invariant

---

### Lease Aggregate

```go
type Lease struct {
    id        LeaseID
    tenantID  TenantID
    unitID    UnitID

    renters   []RenterID
    startDate time.Time
    endDate   *time.Time
    rent      Money
    status    LeaseStatus
}

func (l *Lease) Activate() error {
    if l.status != Draft {
        return errors.New("lease not in draft")
    }
    l.status = Active
    return nil
}

func (l *Lease) Terminate(date time.Time) {
    l.endDate = &date
    l.status = Terminated
}
```

**Responsibility:**
- Occupancy management
- Rent terms
- Billing anchor
- Lifecycle events

---

### Renter Aggregate

```go
type Renter struct {
    id       RenterID
    tenantID TenantID

    name     string
    email    string
    phone    string
}
```

**Responsibility:**
- Identity
- Contact information

---

## 2. Analysis of Proposed Model

### 2.1 Property Aggregate Assessment

| Principle | Evaluation | Notes |
|-----------|------------|-------|
| Single Responsibility | ✅ Pass | Physical asset identity only |
| Aggregate Size | ✅ Pass | Small, fast to load |
| Invariant Protection | ✅ Pass | Address/owner consistency |
| Concurrency | ✅ Pass | No contention with unit operations |

**Missing Fields (from current implementation):**

| Field | Purpose | Recommendation |
|-------|---------|----------------|
| `manager_id` | Property manager assignment | Add |
| `is_multi_unit` | Multi-unit flag | Add |
| `ownership_model` | single_owner, co_ownership, unit_ownership | Add |

---

### 2.2 Unit Aggregate Assessment

| Principle | Evaluation | Notes |
|-----------|------------|-------|
| Single Responsibility | ✅ Pass | Rentable space characteristics |
| Business Rules | ✅ Pass | `MarkOccupied()` enforces vacancy check |
| Independence | ✅ Pass | Can be modified without loading Property |
| Concurrency | ✅ Pass | Unit operations don't lock Property |

**Concerns:**

1. **Unit-Property Consistency**: Who ensures unit numbers are unique within a property?
2. **Orphan Prevention**: What prevents deleting a Property with active units?

**Solution - Domain Service:**

```go
type UnitCreationService struct {
    unitRepo     UnitRepository
    propertyRepo PropertyRepository
}

func (s *UnitCreationService) CreateUnit(propertyID PropertyID, unitNumber string) (*Unit, error) {
    // 1. Verify property exists
    property, err := s.propertyRepo.GetByID(propertyID)
    if err != nil {
        return nil, ErrPropertyNotFound
    }

    // 2. Check uniqueness within property
    exists, err := s.unitRepo.ExistsByPropertyAndNumber(propertyID, unitNumber)
    if exists {
        return nil, ErrDuplicateUnitNumber
    }

    // 3. Create unit
    return NewUnit(propertyID, unitNumber), nil
}
```

**Missing Fields (from current implementation):**

| Field | Purpose | Recommendation |
|-------|---------|----------------|
| `owner_id` | Unit-level ownership (condo model) | Add |
| `unit_type` | apartment, studio, retail, etc. | Add |
| `floor_number` | Physical location | Add |
| `area` | Square footage/meters | Add |
| `bedrooms` | Room count | Add |
| `bathrooms` | Room count | Add |
| `market_rent` | Market rental rate | Add |
| `features` | Amenities, characteristics | Add |

---

### 2.3 Lease Aggregate Assessment

| Principle | Evaluation | Notes |
|-----------|------------|-------|
| Central Occupancy Control | ✅ Pass | Lease is the "binding contract" |
| Multi-Renter Support | ✅ Pass | Co-tenants supported natively |
| Clean Status Management | ✅ Pass | Draft → Active → Terminated |

**Concerns:**

#### Concern 1: Renter Roles Missing

The `renters []RenterID` doesn't distinguish between primary tenant, co-tenant, and guarantor.

**Solution:**

```go
type LeaseParty struct {
    RenterID              RenterID
    Role                  PartyRole  // primary, co_renter, guarantor
    IsFinanciallyResponsible bool
    JoinedAt              time.Time
    LeftAt                *time.Time
}

type Lease struct {
    id        LeaseID
    tenantID  TenantID
    unitID    UnitID

    parties   []LeaseParty  // Instead of []RenterID
    startDate time.Time
    endDate   *time.Time
    rent      Money
    status    LeaseStatus
}
```

#### Concern 2: Cross-Aggregate Coordination

Activating a lease must mark unit as occupied. Who coordinates this?

**Problem:**
```go
func (l *Lease) Activate() error {
    if l.status != Draft {
        return errors.New("lease not in draft")
    }
    l.status = Active
    // But who calls unit.MarkOccupied()?
    return nil
}
```

**Solution - Domain Service:**

```go
type LeaseActivationService struct {
    leaseRepo LeaseRepository
    unitRepo  UnitRepository
    eventBus  EventBus
}

func (s *LeaseActivationService) ActivateLease(leaseID LeaseID) error {
    lease, _ := s.leaseRepo.GetByID(leaseID)
    unit, _ := s.unitRepo.GetByID(lease.UnitID)

    // Cross-aggregate coordination
    if err := unit.MarkOccupied(); err != nil {
        return err  // Unit not vacant
    }

    if err := lease.Activate(); err != nil {
        return err
    }

    // Persist both (in transaction)
    s.unitRepo.Save(unit)
    s.leaseRepo.Save(lease)

    // Publish event for other systems
    s.eventBus.Publish(LeaseActivatedEvent{
        LeaseID: lease.ID,
        UnitID:  unit.ID,
    })

    return nil
}
```

---

### 2.4 Renter Aggregate Assessment

| Principle | Evaluation | Notes |
|-----------|------------|-------|
| Identity Management | ✅ Pass | Basic identity fields |
| Simplicity | ✅ Pass | Minimal model |

**Critical Issue: TOO MINIMAL**

The proposed Renter model lacks essential fields for a real property management system:

| Missing Category | Fields | Business Need |
|------------------|--------|---------------|
| Type | `renter_type` | Individual vs Company vs Government |
| Employment | status, employer, job title, years | Vetting/screening |
| Financial | income, credit score, bank | Credit qualification |
| Compliance | encrypted passport, national ID | KYC requirements |
| Verification | status, documents | Identity verification |
| Portal | user_id, invitation_status | Self-service access |

**Recommendation:** Keep the rich Renter model from current implementation.

---

## 3. Consistency & Invariant Analysis

### Business Invariants

| Invariant | Responsible Aggregate | Enforcement Mechanism |
|-----------|----------------------|----------------------|
| Unit belongs to valid Property | Unit (via PropertyID) | Domain Service at creation |
| Unit number unique within Property | Unit | Repository query + Domain Service |
| Only vacant units can be leased | Unit | `MarkOccupied()` guard |
| Lease must have at least one renter | Lease | `Activate()` validation |
| Active lease → Unit occupied | Cross-aggregate | Domain Service / Saga |
| Terminated lease → Unit vacant | Cross-aggregate | Domain Service / Event |

### Cross-Aggregate Consistency Pattern

```
┌─────────────────────────────────────────────────────────────────────┐
│                    LEASE ACTIVATION FLOW                            │
├─────────────────────────────────────────────────────────────────────┤
│                                                                     │
│  Client                                                             │
│    │                                                                │
│    ▼                                                                │
│  LeaseActivationService                                             │
│    │                                                                │
│    ├──► Load Lease (Draft status)                                   │
│    │                                                                │
│    ├──► Load Unit                                                   │
│    │     └── Check: status == Vacant?                               │
│    │                                                                │
│    ├──► Unit.MarkOccupied()    ─┐                                   │
│    │                            │ Same transaction                  │
│    ├──► Lease.Activate()       ─┘                                   │
│    │                                                                │
│    ├──► Save Unit                                                   │
│    ├──► Save Lease                                                  │
│    │                                                                │
│    └──► Publish LeaseActivatedEvent                                 │
│              │                                                      │
│              ├──► NotificationHandler (send welcome)                │
│              ├──► BillingHandler (create schedule)                  │
│              └──► AnalyticsHandler (update occupancy)               │
│                                                                     │
└─────────────────────────────────────────────────────────────────────┘
```

### Transaction Boundary Options

| Option | Pros | Cons | Recommendation |
|--------|------|------|----------------|
| Single Transaction | Strong consistency | Couples aggregates | Use for Lease↔Unit |
| Eventual Consistency | True aggregate independence | Complex failure handling | Use for notifications |
| Saga Pattern | Compensating actions | More infrastructure | Future consideration |

---

## 4. Comparison: Current vs Proposed

| Aspect | Current Implementation | Proposed Model | Winner |
|--------|----------------------|----------------|--------|
| Unit Loading | Must load Property aggregate | Load Unit directly | **Proposed** |
| Property Operations | May lock many units | Only affects Property | **Proposed** |
| Cascade Deletes | GORM handles via FK | Need explicit handling | Current |
| Unit Uniqueness | Implicit (same aggregate) | Needs Domain Service | Current |
| Multi-Renter | Not supported | `renters []RenterID` | **Proposed** |
| Renter Richness | Full vetting data | Minimal (name/email/phone) | Current |
| Query Complexity | Preload Units with Property | Separate queries | Depends |

### Performance Implications

**Current (Unit as Child Entity):**
```go
// Loading property with 100 units loads all units
property, _ := repo.GetPropertyWithUnits(propertyID)
// Even if you only need property metadata
```

**Proposed (Unit as Aggregate Root):**
```go
// Load only what you need
property, _ := propertyRepo.GetByID(propertyID)
// Units loaded separately when needed
units, _ := unitRepo.GetByPropertyID(propertyID)
```

**Verdict:** Proposed is better for large properties (buildings with 50+ units).

---

## 5. Recommendations

### Accept with Modifications

| Proposal Element | Recommendation | Rationale |
|------------------|----------------|-----------|
| Unit as Aggregate Root | ✅ **Accept** | Better performance, cleaner boundaries |
| Property without Units[] | ✅ **Accept** | Avoids large aggregate loads |
| Lease with `renters []RenterID` | ⚠️ **Modify** | Change to `parties []LeaseParty` for roles |
| Minimal Renter | ❌ **Reject** | Keep rich model for vetting/compliance |
| Vacancy at Unit level | ✅ **Accept** | Correct responsibility assignment |

---

## 6. Enhanced Model (Recommended)

### Property Aggregate (Enhanced)

```go
type Property struct {
    id             PropertyID
    tenantID       TenantID
    ownerID        OwnerID
    managerID      *UserID           // Added: property manager

    name           string
    propertyType   PropertyType
    address        Address
    timezone       string

    isMultiUnit    bool              // Added: flag for multi-unit
    ownershipModel OwnershipModel    // Added: single_owner, unit_ownership
}
```

### Unit Aggregate (Enhanced)

```go
type Unit struct {
    id          UnitID
    tenantID    TenantID
    propertyID  PropertyID
    ownerID     *OwnerID            // Added: for condo model

    unitNumber  string
    unitType    UnitType            // Added: apartment, studio, retail
    status      UnitStatus

    // Physical characteristics (from current impl)
    floorNumber int
    area        Decimal
    bedrooms    int
    bathrooms   int

    marketRent  Money
    features    map[string]any
}

func (u *Unit) MarkOccupied() error {
    if u.status != Vacant {
        return ErrUnitNotVacant
    }
    u.status = Occupied
    u.AddEvent(NewUnitOccupiedEvent(u.id))
    return nil
}

func (u *Unit) Vacate() {
    u.status = Vacant
    u.AddEvent(NewUnitVacatedEvent(u.id))
}

func (u *Unit) SetOwner(ownerID OwnerID) {
    u.ownerID = &ownerID
    u.AddEvent(NewUnitOwnershipAssignedEvent(u.id, ownerID))
}
```

### Lease Aggregate (Enhanced)

```go
type Lease struct {
    id        LeaseID
    tenantID  TenantID
    unitID    UnitID

    parties   []LeaseParty          // Modified: with roles
    startDate time.Time
    endDate   *time.Time
    rent      Money
    status    LeaseStatus

    // Additional fields from current impl
    securityDeposit Money
    leaseTerms      map[string]any
    contractURL     string
}

type LeaseParty struct {
    RenterID                 RenterID
    Role                     PartyRole  // primary, co_renter, guarantor
    IsFinanciallyResponsible bool
    JoinedAt                 time.Time
    LeftAt                   *time.Time
}

type PartyRole string

const (
    PartyRolePrimary   PartyRole = "primary"
    PartyRoleCoRenter  PartyRole = "co_renter"
    PartyRoleGuarantor PartyRole = "guarantor"
)

func (l *Lease) AddParty(renterID RenterID, role PartyRole, financially bool) error {
    // Check for duplicates
    for _, p := range l.parties {
        if p.RenterID == renterID {
            return ErrRenterAlreadyOnLease
        }
    }

    l.parties = append(l.parties, LeaseParty{
        RenterID:                 renterID,
        Role:                     role,
        IsFinanciallyResponsible: financially,
        JoinedAt:                 time.Now(),
    })

    l.AddEvent(NewLeasePartyAddedEvent(l.id, renterID, role))
    return nil
}

func (l *Lease) Activate() error {
    if l.status != Draft {
        return ErrLeaseNotDraft
    }
    if len(l.parties) == 0 {
        return ErrNoRentersOnLease
    }

    l.status = Active
    l.AddEvent(NewLeaseActivatedEvent(l.id, l.unitID))
    return nil
}

func (l *Lease) Terminate(date time.Time, reason string) {
    l.endDate = &date
    l.status = Terminated
    l.AddEvent(NewLeaseTerminatedEvent(l.id, reason, date))
}
```

### Renter Aggregate (Keep Current Rich Model)

```go
type Renter struct {
    id          RenterID
    tenantID    TenantID
    renterType  RenterType          // individual, company, etc.

    // Identity
    firstName   string
    lastName    string
    email       string
    phone       string

    // Employment (for vetting)
    employmentStatus  string
    employerName      string
    jobTitle          string
    monthlyIncome     Money

    // Financial
    creditScore *int
    bankName    string

    // Compliance (encrypted)
    passportEncrypted   []byte
    nationalIDEncrypted []byte
    verificationStatus  VerificationStatus

    // Portal access
    userID           *UserID
    invitationStatus InvitationStatus
}
```

---

## 7. Required Domain Services

```go
// 1. Unit Creation Service (enforce uniqueness)
type UnitService interface {
    CreateUnit(ctx context.Context, propertyID PropertyID, req CreateUnitRequest) (*Unit, error)
    // Validates: property exists, unit number unique within property
}

// 2. Lease Activation Service (cross-aggregate coordination)
type LeaseActivationService interface {
    ActivateLease(ctx context.Context, leaseID LeaseID) error
    // Coordinates: Unit.MarkOccupied() + Lease.Activate()
}

// 3. Lease Termination Service
type LeaseTerminationService interface {
    TerminateLease(ctx context.Context, leaseID LeaseID, reason string, date time.Time) error
    // Coordinates: Lease.Terminate() + Unit.Vacate()
}

// 4. Property Deletion Service (orphan prevention)
type PropertyDeletionService interface {
    DeleteProperty(ctx context.Context, propertyID PropertyID) error
    // Validates: no active units/leases before deletion
}
```

---

## 8. Migration Path

### Phase 1: Database Schema Changes

```sql
-- 1. Add unit-level ownership (for condo model)
ALTER TABLE property.units
ADD COLUMN IF NOT EXISTS owner_id UUID REFERENCES owner.owners(id);

-- 2. Create lease_parties table
CREATE TABLE rental.lease_parties (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    lease_id UUID NOT NULL REFERENCES rental.leases(id) ON DELETE CASCADE,
    renter_id UUID NOT NULL REFERENCES rental.renters(id),
    party_role VARCHAR(20) NOT NULL CHECK (party_role IN ('primary', 'co_renter', 'guarantor')),
    is_financially_responsible BOOLEAN DEFAULT false,
    joined_at TIMESTAMP NOT NULL DEFAULT NOW(),
    left_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    created_by UUID,
    updated_at TIMESTAMP,
    updated_by UUID,
    UNIQUE (lease_id, renter_id)
);

-- 3. Create index for performance
CREATE INDEX idx_lease_parties_lease_id ON rental.lease_parties(lease_id);
CREATE INDEX idx_lease_parties_renter_id ON rental.lease_parties(renter_id);

-- 4. Migrate existing lease-renter relationships
INSERT INTO rental.lease_parties (
    tenant_id, lease_id, renter_id, party_role,
    is_financially_responsible, joined_at, created_at
)
SELECT
    tenant_id, id, renter_id, 'primary',
    true, created_at, NOW()
FROM rental.leases
WHERE renter_id IS NOT NULL;

-- 5. Make renter_id nullable on leases (backward compatibility)
ALTER TABLE rental.leases ALTER COLUMN renter_id DROP NOT NULL;

-- 6. Add comment for deprecation
COMMENT ON COLUMN rental.leases.renter_id IS
    'DEPRECATED: Use lease_parties table. Kept for backward compatibility.';
```

### Phase 2: Domain Layer Changes

1. Create `LeaseParty` value object/entity
2. Update `Lease` aggregate to manage parties collection
3. Create `UnitService` for unit creation with validation
4. Create `LeaseActivationService` for cross-aggregate coordination
5. Add unit-specific domain events

### Phase 3: Repository Layer Changes

1. Create `LeasePartyRepository` (or embed in LeaseRepository)
2. Update `UnitRepository` to work independently of Property
3. Add `ExistsByPropertyAndNumber` method to UnitRepository

### Phase 4: API Layer Changes

1. Add endpoints for lease party management
2. Update lease creation to support draft mode (no renter required)
3. Add validation endpoint before activation
4. Update lease response DTOs to include parties

### Phase 5: Frontend Changes

1. Update lease forms to support multiple renters
2. Add party role selection (primary, co-renter, guarantor)
3. Show all parties on lease details view
4. Add guarantor management UI

---

## 9. Summary

| Principle | Assessment | Action |
|-----------|------------|--------|
| "Property = physical asset" | ✅ Correct | Accept lean Property aggregate |
| "Unit = rentable entity" | ✅ Correct | Promote Unit to Aggregate Root |
| "Lease = Unit ↔ Renter relationship" | ⚠️ Partial | Enhance to Unit ↔ Parties (with roles) |
| "Vacancy = Unit without active lease" | ✅ Correct | Unit.status responsibility |
| "Property doesn't own units" | ✅ Correct | Better performance, independence |

**Conclusion:** The proposed model is architecturally sound and superior to the current implementation for aggregate boundaries. Adopt with the following modifications:

1. **Enhance Lease** with `LeaseParty` structure (roles, financial responsibility)
2. **Keep Renter** richness from current implementation (vetting, compliance)
3. **Add Domain Services** for cross-aggregate coordination
4. **Preserve** physical characteristics on Unit from current implementation
5. **Add Events** for unit lifecycle (created, occupied, vacated, ownership assigned)

This approach provides lean aggregates with proper business rule enforcement while supporting co-tenancy, guarantors, and the condo ownership model.

---

## 10. Sales Support Extension

The original proposal focuses on rentals. This section extends the model to support property sales.

### 10.1 Sales vs Rental: Parallel Structures

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    TRANSACTION MODEL COMPARISON                          │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  RENTAL FLOW                        SALES FLOW                           │
│  ───────────                        ──────────                           │
│                                                                          │
│  RentalListing                      SalesListing                         │
│       │                                  │                               │
│       ▼                                  ▼                               │
│  RentalApplication                  SalesOffer                           │
│       │                                  │                               │
│       ▼                                  ▼                               │
│  ┌─────────┐                        ┌─────────────┐                      │
│  │  Lease  │ ◄── Unit ──►           │SalesContract│                      │
│  └────┬────┘                        └──────┬──────┘                      │
│       │                                    │                             │
│       ▼                                    ▼                             │
│    Renter                               Buyer                            │
│  (occupies)                          (owns unit)                         │
│                                                                          │
│  Unit.status = Occupied             Unit.owner_id = Buyer                │
│                                     (ownership transfer)                 │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### 10.2 Key Difference: Ownership vs Occupancy

| Aspect | Rental (Lease) | Sale (SalesContract) |
|--------|---------------|---------------------|
| **Outcome** | Occupancy rights | Ownership transfer |
| **Duration** | Time-bound | Permanent |
| **Unit Change** | `status = Occupied` | `owner_id = Buyer` |
| **Reversibility** | Lease ends → Vacant | Ownership permanent |
| **Party** | Renter | Buyer |

---

### 10.3 Buyer Aggregate

The **Buyer** aggregate is the sales equivalent of **Renter**.

```go
type Buyer struct {
    domain.AggregateRoot

    // Identity
    buyerType   BuyerType   // individual, company, trust, investment_fund
    firstName   string
    lastName    string
    companyName string      // For non-individual buyers
    email       string
    phone       string

    // Financial Qualification
    preApprovalStatus   PreApprovalStatus  // none, pending, approved, expired
    preApprovalAmount   *Money
    preApprovalExpiry   *time.Time
    preApprovalLender   string
    proofOfFunds        bool

    // Legal/Compliance
    passportEncrypted   []byte
    nationalIDEncrypted []byte
    taxIDEncrypted      []byte
    verificationStatus  VerificationStatus

    // Agent Relationship
    representedBy       *AgentID    // Buyer's agent (if any)

    // Portal Access
    userID              *UserID
    invitationStatus    InvitationStatus
}

type BuyerType string

const (
    BuyerTypeIndividual     BuyerType = "individual"
    BuyerTypeCompany        BuyerType = "company"
    BuyerTypeTrust          BuyerType = "trust"
    BuyerTypeInvestmentFund BuyerType = "investment_fund"
    BuyerTypeJointBuyers    BuyerType = "joint_buyers"
)

type PreApprovalStatus string

const (
    PreApprovalNone     PreApprovalStatus = "none"
    PreApprovalPending  PreApprovalStatus = "pending"
    PreApprovalApproved PreApprovalStatus = "approved"
    PreApprovalExpired  PreApprovalStatus = "expired"
)
```

**Buyer vs Renter Comparison:**

| Field Category | Renter | Buyer |
|---------------|--------|-------|
| Employment/Income | Detailed (for rental qualification) | Less relevant |
| Pre-approval | N/A | Critical (mortgage pre-approval) |
| Proof of Funds | N/A | Required for cash buyers |
| Credit History | Monthly rent affordability | Mortgage qualification |
| References | Previous landlords | N/A |

---

### 10.4 SalesContract Aggregate

The **SalesContract** aggregate is the sales equivalent of **Lease**.

```go
type SalesContract struct {
    domain.AggregateRoot

    // Core References
    unitID        UnitID              // Unit being sold
    listingID     *SalesListingID     // Optional: originating listing

    // Parties
    parties       []SalesParty        // Buyers (can be multiple for joint purchase)
    sellerID      OwnerID             // Current owner (seller)

    // Financial Terms
    purchasePrice Money
    earnestMoney  Money               // Good faith deposit
    downPayment   Money
    financingType FinancingType       // cash, mortgage, seller_financing

    // Timeline
    contractDate    time.Time
    closingDate     *time.Time        // Scheduled closing
    actualCloseDate *time.Time        // When ownership transferred

    // Contingencies
    contingencies []Contingency

    // Status
    status        SalesContractStatus

    // Documents
    contractURL       string
    signedContractURL string
    deedURL           string
}

type SalesParty struct {
    BuyerID             BuyerID
    Role                SalesPartyRole  // primary_buyer, co_buyer, representative
    OwnershipPercentage float64         // For joint purchases (e.g., 50/50)
    SignedAt            *time.Time
}

type SalesPartyRole string

const (
    SalesPartyPrimaryBuyer  SalesPartyRole = "primary_buyer"
    SalesPartyCoBuyer       SalesPartyRole = "co_buyer"
    SalesPartyRepresentative SalesPartyRole = "representative"  // Attorney, POA
)

type SalesContractStatus string

const (
    SalesContractDraft        SalesContractStatus = "draft"
    SalesContractPending      SalesContractStatus = "pending"      // Awaiting signatures
    SalesContractActive       SalesContractStatus = "active"       // All signed, contingencies in progress
    SalesContractContingency  SalesContractStatus = "contingency"  // Blocked on contingency
    SalesContractCleared      SalesContractStatus = "cleared"      // Ready to close
    SalesContractClosed       SalesContractStatus = "closed"       // Ownership transferred
    SalesContractCancelled    SalesContractStatus = "cancelled"
    SalesContractExpired      SalesContractStatus = "expired"
)

type FinancingType string

const (
    FinancingCash           FinancingType = "cash"
    FinancingMortgage       FinancingType = "mortgage"
    FinancingSellerFinance  FinancingType = "seller_financing"
    FinancingAssumedLoan    FinancingType = "assumed_loan"
)

type Contingency struct {
    Type        ContingencyType
    Status      ContingencyStatus
    DueDate     time.Time
    ClearedAt   *time.Time
    WaivedAt    *time.Time
    Notes       string
}

type ContingencyType string

const (
    ContingencyInspection   ContingencyType = "inspection"
    ContingencyAppraisal    ContingencyType = "appraisal"
    ContingencyFinancing    ContingencyType = "financing"
    ContingencyTitle        ContingencyType = "title"
    ContingencySaleOfHome   ContingencyType = "sale_of_home"
)

type ContingencyStatus string

const (
    ContingencyPending  ContingencyStatus = "pending"
    ContingencyCleared  ContingencyStatus = "cleared"
    ContingencyWaived   ContingencyStatus = "waived"
    ContingencyFailed   ContingencyStatus = "failed"
)
```

**SalesContract Methods:**

```go
func (c *SalesContract) AddBuyer(buyerID BuyerID, role SalesPartyRole, ownership float64) error {
    // Validate ownership percentages sum to 100
    total := ownership
    for _, p := range c.parties {
        total += p.OwnershipPercentage
    }
    if total > 100 {
        return ErrOwnershipExceeds100Percent
    }

    c.parties = append(c.parties, SalesParty{
        BuyerID:             buyerID,
        Role:                role,
        OwnershipPercentage: ownership,
    })
    c.AddEvent(NewSalesBuyerAddedEvent(c.id, buyerID, role))
    return nil
}

func (c *SalesContract) Activate() error {
    if c.status != SalesContractPending {
        return ErrContractNotPending
    }
    if len(c.parties) == 0 {
        return ErrNoBuyersOnContract
    }

    // Check all parties have signed
    for _, p := range c.parties {
        if p.SignedAt == nil {
            return ErrNotAllPartiesSigned
        }
    }

    c.status = SalesContractActive
    c.AddEvent(NewSalesContractActivatedEvent(c.id, c.unitID))
    return nil
}

func (c *SalesContract) ClearContingency(contingencyType ContingencyType) error {
    for i, cont := range c.contingencies {
        if cont.Type == contingencyType {
            now := time.Now()
            c.contingencies[i].Status = ContingencyCleared
            c.contingencies[i].ClearedAt = &now
            c.AddEvent(NewContingencyClearedEvent(c.id, contingencyType))

            // Check if all contingencies cleared
            c.checkAllContingenciesCleared()
            return nil
        }
    }
    return ErrContingencyNotFound
}

func (c *SalesContract) Close(closingDate time.Time) error {
    if c.status != SalesContractCleared {
        return ErrContractNotCleared
    }

    c.actualCloseDate = &closingDate
    c.status = SalesContractClosed
    c.AddEvent(NewSalesContractClosedEvent(c.id, c.unitID, c.parties))
    return nil
}
```

---

### 10.5 Updated Unit Status Model

#### Problem with Boolean Flags

The initial proposal used two boolean flags:
```go
// PROBLEMATIC - DO NOT USE
forSale  bool  // Is unit available for sale?
forRent  bool  // Is unit available for rent?
```

**Issues with this approach:**
| State | forSale | forRent | Problem |
|-------|---------|---------|---------|
| Both true | true | true | Ambiguous: which takes priority? |
| Both false | false | false | Invalid: unit is neither available? |
| Conflicting | true | true | Can't be rented AND sold simultaneously |
| No validation | - | - | Easy to create inconsistent states |

#### Better Approach: Listing-Based Availability

**Principle:** The Unit aggregate should only track its **operational state**. Marketing availability is the responsibility of the **Listing aggregates**.

```
┌─────────────────────────────────────────────────────────────────────────┐
│                 AVAILABILITY DETERMINED BY LISTINGS                      │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  Unit (Operational State)          Listing (Marketing Intent)            │
│  ─────────────────────────         ───────────────────────────           │
│  status: UnitStatus                                                      │
│    - available                     RentalListing (status=active)         │
│    - occupied                        → Unit is available for rent        │
│    - under_contract                                                      │
│    - maintenance                   SalesListing (status=active)          │
│    - owner_occupied                  → Unit is available for sale        │
│    - inactive                                                            │
│                                    Both listings active?                 │
│  No forSale/forRent flags!           → Unit available for both           │
│                                                                          │
│  Availability = f(Listings)        No active listings?                   │
│                                      → Unit not marketed                 │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

#### Unit Status (Operational States Only)

```go
type UnitStatus string

const (
    // Core Operational States
    UnitStatusAvailable     UnitStatus = "available"      // No active lease or contract
    UnitStatusOccupied      UnitStatus = "occupied"       // Active lease (rented)
    UnitStatusUnderContract UnitStatus = "under_contract" // Sale in progress

    // Owner States
    UnitStatusOwnerOccupied UnitStatus = "owner_occupied" // Owner living in unit

    // Maintenance States
    UnitStatusMaintenance   UnitStatus = "maintenance"    // Under repair
    UnitStatusRenovation    UnitStatus = "renovation"     // Major renovation

    // Administrative States
    UnitStatusReserved      UnitStatus = "reserved"       // Held for specific purpose
    UnitStatusInactive      UnitStatus = "inactive"       // Decommissioned
)

// Unit struct - NO availability flags
type Unit struct {
    domain.AggregateRoot

    propertyID  PropertyID
    ownerID     *OwnerID            // For condo model

    unitNumber  string
    unitType    UnitType
    status      UnitStatus          // Operational state only

    // Physical characteristics
    floorNumber int
    area        Decimal
    bedrooms    int
    bathrooms   int
    marketRent  Money
    features    map[string]any

    // Active transaction references (derived from Lease/SalesContract)
    activeLeaseID    *LeaseID         // Current active lease
    activeContractID *SalesContractID // Current sales contract (if under_contract)
}
```

#### Availability Query Service

Since availability is determined by Listings, use a query service:

```go
type UnitAvailabilityService interface {
    // Query availability based on active listings
    IsAvailableForRent(ctx context.Context, unitID UnitID) (bool, error)
    IsAvailableForSale(ctx context.Context, unitID UnitID) (bool, error)
    GetAvailability(ctx context.Context, unitID UnitID) (*UnitAvailability, error)
}

type UnitAvailability struct {
    UnitID           UnitID
    OperationalStatus UnitStatus

    // Derived from Listing aggregates
    ForRent          bool
    ForSale          bool
    RentalListingID  *RentalListingID
    SalesListingID   *SalesListingID

    // Pricing (from active listings)
    AskingRent       *Money
    AskingPrice      *Money
}

// Implementation
func (s *unitAvailabilityService) GetAvailability(ctx context.Context, unitID UnitID) (*UnitAvailability, error) {
    unit, err := s.unitRepo.GetByID(ctx, unitID)
    if err != nil {
        return nil, err
    }

    // Check for active rental listing
    rentalListing, _ := s.rentalListingRepo.FindActiveByUnitID(ctx, unitID)

    // Check for active sales listing
    salesListing, _ := s.salesListingRepo.FindActiveByUnitID(ctx, unitID)

    return &UnitAvailability{
        UnitID:            unitID,
        OperationalStatus: unit.Status,
        ForRent:           rentalListing != nil,
        ForSale:           salesListing != nil,
        RentalListingID:   getListingID(rentalListing),
        SalesListingID:    getListingID(salesListing),
        AskingRent:        getRent(rentalListing),
        AskingPrice:       getPrice(salesListing),
    }, nil
}
```

#### Unit State Transitions

```go
func (u *Unit) MarkOccupied(leaseID LeaseID) error {
    if u.status != UnitStatusAvailable {
        return ErrUnitNotAvailable
    }
    u.status = UnitStatusOccupied
    u.activeLeaseID = &leaseID
    u.AddEvent(NewUnitOccupiedEvent(u.id, leaseID))
    return nil
}

func (u *Unit) Vacate() error {
    if u.status != UnitStatusOccupied {
        return ErrUnitNotOccupied
    }
    u.status = UnitStatusAvailable
    u.activeLeaseID = nil
    u.AddEvent(NewUnitVacatedEvent(u.id))
    return nil
}

func (u *Unit) MarkUnderContract(contractID SalesContractID) error {
    if u.status == UnitStatusOccupied {
        // Allow sale of occupied unit (tenant has rights until lease ends)
        // But track the pending sale
    }
    if u.status == UnitStatusUnderContract {
        return ErrAlreadyUnderContract
    }

    u.status = UnitStatusUnderContract
    u.activeContractID = &contractID
    u.AddEvent(NewUnitUnderContractEvent(u.id, contractID))
    return nil
}

func (u *Unit) CompleteOwnershipTransfer(newOwnerID OwnerID) error {
    if u.status != UnitStatusUnderContract {
        return ErrNoActiveContract
    }

    previousOwner := u.ownerID
    u.ownerID = &newOwnerID
    u.status = UnitStatusAvailable  // New owner decides what to do
    u.activeContractID = nil
    u.AddEvent(NewUnitOwnershipTransferredEvent(u.id, *previousOwner, newOwnerID))
    return nil
}

func (u *Unit) CancelSaleContract() error {
    if u.status != UnitStatusUnderContract {
        return ErrNoActiveContract
    }
    u.status = UnitStatusAvailable
    u.activeContractID = nil
    u.AddEvent(NewUnitSaleCancelledEvent(u.id))
    return nil
}
```

#### Benefits of Listing-Based Availability

| Benefit | Description |
|---------|-------------|
| **Single Source of Truth** | Listings determine availability, no duplicate state |
| **No Invalid States** | Can't have conflicting forSale/forRent flags |
| **Clean DDD Boundaries** | Unit = operational, Listing = marketing |
| **Flexible Marketing** | Same unit can have both rental AND sales listings |
| **Rich Context** | Listings contain pricing, terms, not just boolean |
| **Audit Trail** | Listing history shows marketing decisions |

---

### 10.6 Listing Aggregates (Already in Current Implementation)

The current implementation already has `SalesListing` and `RentalListing`. They serve as marketing wrappers:

```go
// SalesListing - Marketing layer for sales
type SalesListing struct {
    domain.AggregateRoot

    propertyID      PropertyID      // Can list whole property
    unitID          *UnitID         // Or specific unit (for condos)

    price           Money
    minimumOffer    *Money
    commissionRate  float64

    status          ListingStatus   // draft, active, paused, sold, withdrawn
    listedBy        UserID
    listedAt        time.Time
    expiresAt       *time.Time

    // Marketing
    description     string
    contactInfo     ContactInfo
    viewingRules    ViewingRules

    // Statistics
    viewCount       int
    inquiryCount    int

    // Child entities
    offers          []SalesOffer
}

// RentalListing - Marketing layer for rentals
type RentalListing struct {
    domain.AggregateRoot

    propertyID      PropertyID
    unitID          *UnitID

    monthlyRent     Money
    securityDeposit Money
    minLeaseTerm    int  // months
    maxLeaseTerm    int

    status          ListingStatus
    listedBy        UserID
    listedAt        time.Time

    // Terms
    petsAllowed     bool
    smokingAllowed  bool
    utilitiesIncluded []string

    // Child entities
    applications    []RentalApplication
}
```

**Listing → Contract Flow:**

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    LISTING TO CONTRACT FLOW                              │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  SALES FLOW                                                              │
│  ──────────                                                              │
│                                                                          │
│  SalesListing (Active)                                                   │
│       │                                                                  │
│       ├──► SalesOffer 1 (Rejected)                                       │
│       ├──► SalesOffer 2 (Countered → Accepted)                           │
│       │         │                                                        │
│       │         ▼                                                        │
│       │    SalesContract (Created from accepted offer)                   │
│       │         │                                                        │
│       │         ├──► Contingencies (Inspection, Financing, etc.)         │
│       │         │                                                        │
│       │         ▼                                                        │
│       │    SalesContract.Close()                                         │
│       │         │                                                        │
│       ▼         ▼                                                        │
│  SalesListing.status = Sold    Unit.CompleteOwnershipTransfer()          │
│                                                                          │
│  RENTAL FLOW                                                             │
│  ───────────                                                             │
│                                                                          │
│  RentalListing (Active)                                                  │
│       │                                                                  │
│       ├──► RentalApplication 1 (Rejected)                                │
│       ├──► RentalApplication 2 (Approved)                                │
│       │         │                                                        │
│       │         ▼                                                        │
│       │    Lease (Created from approved application)                     │
│       │         │                                                        │
│       │         ▼                                                        │
│       │    Lease.Activate()                                              │
│       │         │                                                        │
│       ▼         ▼                                                        │
│  RentalListing.status = Rented    Unit.MarkOccupied()                    │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

### 10.7 Domain Services for Sales

```go
// SalesContract Activation Service
type SalesContractActivationService interface {
    ActivateContract(ctx context.Context, contractID SalesContractID) error
    // Coordinates: Unit.MarkUnderContract() + SalesContract.Activate()
    // Deactivates SalesListing
}

// Sales Closing Service
type SalesClosingService interface {
    CloseContract(ctx context.Context, contractID SalesContractID, closingDate time.Time) error
    // Coordinates:
    // 1. SalesContract.Close()
    // 2. Unit.CompleteOwnershipTransfer(buyerID)
    // 3. Update Property.ownerID if single-unit property
    // 4. Mark SalesListing as Sold
    // 5. Publish OwnershipTransferredEvent
}

// Sales Cancellation Service
type SalesCancellationService interface {
    CancelContract(ctx context.Context, contractID SalesContractID, reason string) error
    // Coordinates:
    // 1. SalesContract.Cancel()
    // 2. Unit.CancelSale() → status back to Available/ForSale
    // 3. Optionally reactivate SalesListing
}
```

**Sales Closing Flow:**

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    SALES CLOSING FLOW                                    │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  Client                                                                  │
│    │                                                                     │
│    ▼                                                                     │
│  SalesClosingService.CloseContract(contractID, closingDate)              │
│    │                                                                     │
│    ├──► Load SalesContract                                               │
│    │     └── Verify: status == Cleared                                   │
│    │                                                                     │
│    ├──► Load Unit                                                        │
│    │     └── Verify: status == UnderContract                             │
│    │                                                                     │
│    ├──► SalesContract.Close(closingDate) ─┐                              │
│    │                                      │                              │
│    ├──► Unit.CompleteOwnershipTransfer() ─┤ Same transaction             │
│    │    (sets unit.owner_id = buyer)      │                              │
│    │                                      │                              │
│    ├──► Update Property owner (if needed) ┘                              │
│    │                                                                     │
│    ├──► Save all entities                                                │
│    │                                                                     │
│    └──► Publish SalesContractClosedEvent                                 │
│              │                                                           │
│              ├──► NotificationHandler (notify parties)                   │
│              ├──► FinancialHandler (process commission)                  │
│              ├──► DocumentHandler (generate deed)                        │
│              └──► TaxHandler (update tax records)                        │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

### 10.8 Domain Events for Sales

```go
// Listing Events
type UnitListedForSaleEvent struct {
    UnitID    UnitID
    ListingID SalesListingID
    Price     Money
}

// Contract Events
type SalesContractCreatedEvent struct {
    ContractID    SalesContractID
    UnitID        UnitID
    ListingID     *SalesListingID
    PurchasePrice Money
    BuyerIDs      []BuyerID
}

type SalesBuyerAddedEvent struct {
    ContractID BuyerID
    BuyerID    BuyerID
    Role       SalesPartyRole
}

type SalesContractActivatedEvent struct {
    ContractID SalesContractID
    UnitID     UnitID
}

type ContingencyClearedEvent struct {
    ContractID      SalesContractID
    ContingencyType ContingencyType
}

type ContingencyFailedEvent struct {
    ContractID      SalesContractID
    ContingencyType ContingencyType
    Reason          string
}

type SalesContractClosedEvent struct {
    ContractID    SalesContractID
    UnitID        UnitID
    NewOwnerID    OwnerID   // May be new Owner created from Buyer
    PreviousOwner OwnerID
    ClosingDate   time.Time
    SalePrice     Money
}

type SalesContractCancelledEvent struct {
    ContractID SalesContractID
    UnitID     UnitID
    Reason     string
}

// Unit Events
type UnitUnderContractEvent struct {
    UnitID     UnitID
    ContractID SalesContractID
}

type UnitOwnershipTransferredEvent struct {
    UnitID        UnitID
    PreviousOwner OwnerID
    NewOwner      OwnerID
    ContractID    SalesContractID
}

type UnitSaleCancelledEvent struct {
    UnitID     UnitID
    ContractID SalesContractID
    Reason     string
}
```

---

### 10.9 Complete Aggregate Map (Rental + Sales)

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    COMPLETE AGGREGATE MAP                                │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  ┌──────────────────────────────────────────────────────────────────┐   │
│  │                      PROPERTY CONTEXT                             │   │
│  │                                                                   │   │
│  │  Property (AR)              Unit (AR)                             │   │
│  │  ├─ ownerID                 ├─ propertyID                         │   │
│  │  ├─ managerID               ├─ ownerID (condo)                    │   │
│  │  ├─ address                 ├─ status (operational)               │   │
│  │  └─ isMultiUnit             ├─ activeLeaseID                      │   │
│  │                             ├─ activeContractID                   │   │
│  │                             └─ physical characteristics           │   │
│  └──────────────────────────────────────────────────────────────────┘   │
│                                    │                                     │
│                    ┌───────────────┴───────────────┐                     │
│                    │                               │                     │
│                    ▼                               ▼                     │
│  ┌─────────────────────────────┐   ┌─────────────────────────────┐      │
│  │      RENTAL CONTEXT         │   │       SALES CONTEXT          │      │
│  │                             │   │                              │      │
│  │  RentalListing (AR)         │   │  SalesListing (AR)           │      │
│  │  ├─ unitID                  │   │  ├─ unitID                   │      │
│  │  ├─ monthlyRent             │   │  ├─ price                    │      │
│  │  └─ applications[]          │   │  └─ offers[]                 │      │
│  │                             │   │                              │      │
│  │  Lease (AR)                 │   │  SalesContract (AR)          │      │
│  │  ├─ unitID                  │   │  ├─ unitID                   │      │
│  │  ├─ parties[] (renters)     │   │  ├─ parties[] (buyers)       │      │
│  │  ├─ rent                    │   │  ├─ purchasePrice            │      │
│  │  └─ status                  │   │  ├─ contingencies[]          │      │
│  │                             │   │  └─ status                   │      │
│  │  Renter (AR)                │   │                              │      │
│  │  ├─ identity                │   │  Buyer (AR)                  │      │
│  │  ├─ employment              │   │  ├─ identity                 │      │
│  │  ├─ financial               │   │  ├─ preApproval              │      │
│  │  └─ verification            │   │  ├─ proofOfFunds             │      │
│  │                             │   │  └─ verification             │      │
│  └─────────────────────────────┘   └─────────────────────────────┘      │
│                                                                          │
│  Legend: AR = Aggregate Root                                             │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

### 10.10 Updated Migration Path (Including Sales)

Add to Phase 1 migrations:

```sql
-- Create buyers table (parallel to renters)
CREATE TABLE sales.buyers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,

    -- Identity
    buyer_type VARCHAR(30) NOT NULL CHECK (buyer_type IN ('individual', 'company', 'trust', 'investment_fund', 'joint_buyers')),
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    company_name VARCHAR(200),
    email VARCHAR(255) NOT NULL,
    phone VARCHAR(50),

    -- Financial Qualification
    pre_approval_status VARCHAR(20) DEFAULT 'none',
    pre_approval_amount JSONB,
    pre_approval_expiry TIMESTAMP,
    pre_approval_lender VARCHAR(200),
    proof_of_funds BOOLEAN DEFAULT false,

    -- Compliance (encrypted)
    passport_encrypted BYTEA,
    national_id_encrypted BYTEA,
    tax_id_encrypted BYTEA,
    identity_key_version INT DEFAULT 1,
    verification_status VARCHAR(20) DEFAULT 'pending',

    -- Agent
    represented_by UUID,

    -- Portal
    user_id UUID REFERENCES user_management.users(id),
    invitation_status VARCHAR(20) DEFAULT 'none',

    -- Audit
    created_at TIMESTAMP DEFAULT NOW(),
    created_by UUID,
    updated_at TIMESTAMP,
    updated_by UUID
);

-- Create sales_contracts table (parallel to leases)
CREATE TABLE sales.sales_contracts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,

    -- References
    unit_id UUID NOT NULL REFERENCES property.units(id),
    listing_id UUID REFERENCES property.sales_listings(id),
    seller_id UUID NOT NULL REFERENCES owner.owners(id),

    -- Financial Terms
    purchase_price JSONB NOT NULL,
    earnest_money JSONB,
    down_payment JSONB,
    financing_type VARCHAR(30) NOT NULL CHECK (financing_type IN ('cash', 'mortgage', 'seller_financing', 'assumed_loan')),

    -- Timeline
    contract_date TIMESTAMP NOT NULL,
    closing_date TIMESTAMP,
    actual_close_date TIMESTAMP,

    -- Contingencies (JSONB array)
    contingencies JSONB DEFAULT '[]',

    -- Status
    status VARCHAR(30) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'pending', 'active', 'contingency', 'cleared', 'closed', 'cancelled', 'expired')),

    -- Documents
    contract_url VARCHAR(500),
    signed_contract_url VARCHAR(500),
    deed_url VARCHAR(500),

    -- Audit
    created_at TIMESTAMP DEFAULT NOW(),
    created_by UUID,
    updated_at TIMESTAMP,
    updated_by UUID
);

-- Create sales_contract_parties table (parallel to lease_parties)
CREATE TABLE sales.sales_contract_parties (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    contract_id UUID NOT NULL REFERENCES sales.sales_contracts(id) ON DELETE CASCADE,
    buyer_id UUID NOT NULL REFERENCES sales.buyers(id),
    party_role VARCHAR(30) NOT NULL CHECK (party_role IN ('primary_buyer', 'co_buyer', 'representative')),
    ownership_percentage DECIMAL(5,2) NOT NULL DEFAULT 100.00,
    signed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE (contract_id, buyer_id)
);

-- Add transaction tracking columns to units (NO availability flags)
-- Availability is determined by active Listings, not by unit columns
ALTER TABLE property.units
ADD COLUMN IF NOT EXISTS active_lease_id UUID REFERENCES rental.leases(id),
ADD COLUMN IF NOT EXISTS active_contract_id UUID REFERENCES sales.sales_contracts(id);

-- Note: forSale/forRent flags intentionally NOT added
-- Availability is derived from RentalListing and SalesListing aggregates

-- Create indexes
CREATE INDEX idx_buyers_tenant ON sales.buyers(tenant_id);
CREATE INDEX idx_buyers_email ON sales.buyers(email);
CREATE INDEX idx_sales_contracts_unit ON sales.sales_contracts(unit_id);
CREATE INDEX idx_sales_contracts_status ON sales.sales_contracts(status);
CREATE INDEX idx_sales_contract_parties_contract ON sales.sales_contract_parties(contract_id);
```

---

### 10.11 Summary: Sales Extension

| Component | Description | Status |
|-----------|-------------|--------|
| **Buyer Aggregate** | New aggregate for property buyers | Proposed |
| **SalesContract Aggregate** | Ownership transfer agreement | Proposed |
| **Listing-Based Availability** | No flags on Unit; Listings determine availability | Proposed |
| **Unit Status (Operational)** | available, occupied, under_contract, maintenance, etc. | Proposed |
| **UnitAvailabilityService** | Query service to derive availability from Listings | Proposed |
| **SalesListing** | Already exists | Current |
| **SalesOffer** | Already exists | Current |
| **Domain Events** | Sales-specific events | Proposed |
| **Domain Services** | Activation, Closing, Cancellation | Proposed |

**Key Insight:** The model now supports:
1. **Rental-only units** (apartments in rental buildings)
2. **Sale-only units** (condos being sold)
3. **Dual-purpose units** (can be rented OR sold based on active listings)
4. **Mixed properties** (some units for rent, others for sale)

---

## 11. Maintenance Module Impact

With Unit as a separate aggregate, maintenance requests must be updated to reference units directly for multi-unit properties.

### 11.1 Current Maintenance Model

```go
// Current: Maintenance at property level only
type MaintenanceRequest struct {
    PropertyID    PropertyID  // Always required
    // No UnitID reference
}
```

### 11.2 Updated Maintenance Model

```go
type MaintenanceRequest struct {
    domain.AggregateRoot

    // Location Reference
    propertyID    PropertyID           // Required: which property
    unitID        *UnitID              // Optional: specific unit (null for common areas)
    locationType  MaintenanceLocation  // unit, common_area, exterior, building_system

    // Request Details
    category      MaintenanceCategory
    priority      MaintenancePriority
    status        MaintenanceStatus
    title         string
    description   string

    // Requestor
    requestorID   RequestorID          // Renter, Owner, or Staff
    requestorType RequestorType        // renter, owner, property_manager, system

    // Cost Allocation
    costAllocation CostAllocation      // owner, tenant, shared, hoa
    estimatedCost  *Money
    actualCost     *Money

    // ... other fields
}

type MaintenanceLocation string

const (
    MaintenanceLocationUnit         MaintenanceLocation = "unit"          // Inside specific unit
    MaintenanceLocationCommonArea   MaintenanceLocation = "common_area"   // Hallways, lobby, etc.
    MaintenanceLocationExterior     MaintenanceLocation = "exterior"      // Parking, grounds
    MaintenanceLocationBuildingSystem MaintenanceLocation = "building_system" // HVAC, elevator
)

type CostAllocation string

const (
    CostAllocationOwner   CostAllocation = "owner"    // Unit owner pays
    CostAllocationTenant  CostAllocation = "tenant"   // Renter pays (if responsible)
    CostAllocationShared  CostAllocation = "shared"   // Split between parties
    CostAllocationHOA     CostAllocation = "hoa"      // Building/HOA pays
)
```

### 11.3 Maintenance Request Location Logic

```
┌─────────────────────────────────────────────────────────────────────────┐
│                 MAINTENANCE REQUEST LOCATION LOGIC                       │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  Single-Unit Property (house, villa):                                    │
│  ────────────────────────────────────                                    │
│    PropertyID = required                                                 │
│    UnitID = null (implicit single unit)                                  │
│    LocationType = unit | exterior                                        │
│                                                                          │
│  Multi-Unit Property (apartment building):                               │
│  ─────────────────────────────────────────                               │
│    PropertyID = required                                                 │
│    UnitID = required for unit-specific issues                            │
│    UnitID = null for common areas                                        │
│    LocationType = unit | common_area | exterior | building_system        │
│                                                                          │
│  Examples:                                                               │
│  ─────────                                                               │
│    "Leaky faucet in Unit 101"                                            │
│      → PropertyID=X, UnitID=101, LocationType=unit                       │
│                                                                          │
│    "Elevator broken"                                                     │
│      → PropertyID=X, UnitID=null, LocationType=building_system           │
│                                                                          │
│    "Hallway light out on floor 3"                                        │
│      → PropertyID=X, UnitID=null, LocationType=common_area               │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### 11.4 Cost Allocation by Location

| Location Type | Default Cost Allocation | Rationale |
|---------------|------------------------|-----------|
| **Unit (single owner)** | Owner | Owner responsible for their unit |
| **Unit (condo)** | Unit's owner | Specific unit owner pays |
| **Common Area** | HOA / Building | Shared responsibility |
| **Building System** | HOA / Building | Shared infrastructure |
| **Exterior** | HOA / Building | Common grounds |

### 11.5 Maintenance Events Update

```go
// Updated events to include unit reference
type MaintenanceRequestCreatedEvent struct {
    RequestID     MaintenanceRequestID
    PropertyID    PropertyID
    UnitID        *UnitID               // New: unit reference
    LocationType  MaintenanceLocation   // New: location type
    RequestorID   RequestorID
    Category      MaintenanceCategory
    Priority      MaintenancePriority
}

type MaintenanceRequestCompletedEvent struct {
    RequestID     MaintenanceRequestID
    PropertyID    PropertyID
    UnitID        *UnitID
    ActualCost    Money
    CostAllocation CostAllocation       // New: who pays
}
```

### 11.6 Renter Maintenance Request Flow

```
┌─────────────────────────────────────────────────────────────────────────┐
│                 RENTER MAINTENANCE REQUEST FLOW                          │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  Renter (via Portal)                                                     │
│    │                                                                     │
│    ├──► "Report Issue" button                                            │
│    │                                                                     │
│    ├──► System automatically determines:                                 │
│    │     - PropertyID (from active lease)                                │
│    │     - UnitID (from active lease)                                    │
│    │     - RequestorID = RenterID                                        │
│    │     - RequestorType = renter                                        │
│    │                                                                     │
│    ├──► Renter provides:                                                 │
│    │     - Category (plumbing, electrical, etc.)                         │
│    │     - Description                                                   │
│    │     - Photos                                                        │
│    │     - Preferred access times                                        │
│    │                                                                     │
│    └──► MaintenanceRequest created with:                                 │
│          PropertyID, UnitID, RequestorID, Category, Description          │
│                                                                          │
│  Property Manager receives notification                                  │
│    │                                                                     │
│    └──► Assigns to vendor, schedules work                                │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### 11.7 Migration for Maintenance

```sql
-- Add unit reference to maintenance requests
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS unit_id UUID REFERENCES property.units(id),
ADD COLUMN IF NOT EXISTS location_type VARCHAR(30) DEFAULT 'unit',
ADD COLUMN IF NOT EXISTS cost_allocation VARCHAR(20) DEFAULT 'owner';

-- Add constraint for location type
ALTER TABLE maintenance.maintenance_requests
ADD CONSTRAINT chk_location_type CHECK (
    location_type IN ('unit', 'common_area', 'exterior', 'building_system')
);

-- Add constraint for cost allocation
ALTER TABLE maintenance.maintenance_requests
ADD CONSTRAINT chk_cost_allocation CHECK (
    cost_allocation IN ('owner', 'tenant', 'shared', 'hoa')
);

-- Create index for unit-based queries
CREATE INDEX idx_maintenance_requests_unit ON maintenance.maintenance_requests(unit_id);

-- Migrate existing requests (assume single-unit properties, location=unit)
UPDATE maintenance.maintenance_requests
SET location_type = 'unit'
WHERE location_type IS NULL;
```

---

## 12. Tenant and Lease Workflow

This section documents the workflows for adding tenants (renters) and leases, both through the UI and via bulk import.

### 12.1 Workflow Overview

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    TENANT/LEASE CREATION PATHWAYS                        │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  ┌─────────────────────────┐    ┌─────────────────────────┐             │
│  │     UI WORKFLOW         │    │    BULK IMPORT          │             │
│  │   (Single entities)     │    │   (Multiple entities)   │             │
│  └───────────┬─────────────┘    └───────────┬─────────────┘             │
│              │                              │                            │
│              ▼                              ▼                            │
│  ┌─────────────────────────┐    ┌─────────────────────────┐             │
│  │ Manual data entry       │    │ CSV/Excel upload        │             │
│  │ Step-by-step wizard     │    │ Template-based          │             │
│  │ Real-time validation    │    │ Batch validation        │             │
│  │ Immediate feedback      │    │ Error report            │             │
│  └───────────┬─────────────┘    └───────────┬─────────────┘             │
│              │                              │                            │
│              └──────────────┬───────────────┘                            │
│                             ▼                                            │
│                   ┌─────────────────────────┐                            │
│                   │   Domain Layer          │                            │
│                   │   - Renter Aggregate    │                            │
│                   │   - Lease Aggregate     │                            │
│                   │   - Unit Aggregate      │                            │
│                   └─────────────────────────┘                            │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### 12.2 UI Workflow: Add Renter

#### Step 1: Renter Creation

```
┌─────────────────────────────────────────────────────────────────────────┐
│                     ADD RENTER - STEP 1: BASIC INFO                      │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  Renter Type: [Individual ▼]                                             │
│                                                                          │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │ First Name*: [________________]  Last Name*: [________________] │    │
│  │ Email*:      [________________________________]                 │    │
│  │ Phone*:      [________________]  Secondary:   [________________]│    │
│  │ Date of Birth: [____/____/____]                                 │    │
│  └─────────────────────────────────────────────────────────────────┘    │
│                                                                          │
│  (* = Required)                                                          │
│                                                                          │
│                                    [Cancel]  [Next: Employment →]        │
└─────────────────────────────────────────────────────────────────────────┘
```

#### Step 2: Employment & Financial (for vetting)

```
┌─────────────────────────────────────────────────────────────────────────┐
│                  ADD RENTER - STEP 2: EMPLOYMENT                         │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  Employment Status: [Employed ▼]                                         │
│                                                                          │
│  Employer Name:     [________________________________]                   │
│  Job Title:         [________________________________]                   │
│  Years Employed:    [____]                                               │
│  Monthly Income:    [________________] XOF                               │
│                                                                          │
│  ☐ Income Verified                                                       │
│                                                                          │
│                                    [← Back]  [Next: Verification →]      │
└─────────────────────────────────────────────────────────────────────────┘
```

#### Step 3: Verification & Documents

```
┌─────────────────────────────────────────────────────────────────────────┐
│                  ADD RENTER - STEP 3: VERIFICATION                       │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  Identity Documents:                                                     │
│  ┌──────────────────────────────────────────────────────────────────┐   │
│  │ National ID:  [________________]   [Upload Scan]                 │   │
│  │ Passport:     [________________]   [Upload Scan]                 │   │
│  └──────────────────────────────────────────────────────────────────┘   │
│                                                                          │
│  References (optional):                                                  │
│  ┌──────────────────────────────────────────────────────────────────┐   │
│  │ Reference 1: [Name] [Phone] [Relationship]          [+ Add More] │   │
│  └──────────────────────────────────────────────────────────────────┘   │
│                                                                          │
│  ☐ Send portal invitation to renter                                     │
│                                                                          │
│                                    [← Back]  [Create Renter]             │
└─────────────────────────────────────────────────────────────────────────┘
```

### 12.3 UI Workflow: Create Lease

#### Option A: From Available Unit

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    CREATE LEASE - FROM UNIT                              │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  Property: Sunrise Apartments                                            │
│  Unit: 101 (2BR/1BA, 75m²)                                               │
│  Status: Available ✓                                                     │
│  Market Rent: 150,000 XOF/month                                          │
│                                                                          │
│  ─────────────────────────────────────────────────────────────────────   │
│                                                                          │
│  STEP 1: Select or Create Renter                                         │
│                                                                          │
│  ○ Search existing renter: [________________] [Search]                   │
│  ○ Create new renter: [+ New Renter]                                     │
│                                                                          │
│  Selected: John Doe (john.doe@email.com) ✓                               │
│                                                                          │
│  Additional Parties:                                                     │
│  ┌────────────────────────────────────────────────────────────────┐     │
│  │ [+ Add Co-Renter]  [+ Add Guarantor]                           │     │
│  └────────────────────────────────────────────────────────────────┘     │
│                                                                          │
│                                    [Cancel]  [Next: Terms →]             │
└─────────────────────────────────────────────────────────────────────────┘
```

#### Option B: From Renter Profile

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    CREATE LEASE - FROM RENTER                            │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  Renter: John Doe                                                        │
│  Status: Verified ✓                                                      │
│                                                                          │
│  ─────────────────────────────────────────────────────────────────────   │
│                                                                          │
│  STEP 1: Select Unit                                                     │
│                                                                          │
│  Available Units:                                                        │
│  ┌────────────────────────────────────────────────────────────────┐     │
│  │ ○ Sunrise Apartments - Unit 101 (2BR, 150,000 XOF)            │     │
│  │ ○ Sunrise Apartments - Unit 205 (3BR, 200,000 XOF)            │     │
│  │ ○ Ocean View Condo - Unit 12A (1BR, 100,000 XOF)              │     │
│  └────────────────────────────────────────────────────────────────┘     │
│                                                                          │
│  Filter: [Property ▼] [Unit Type ▼] [Price Range ▼]                      │
│                                                                          │
│                                    [Cancel]  [Next: Terms →]             │
└─────────────────────────────────────────────────────────────────────────┘
```

#### Lease Terms Step

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    CREATE LEASE - STEP 2: TERMS                          │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  Lease Period:                                                           │
│  Start Date*:  [____/____/____]     End Date*:  [____/____/____]         │
│  Duration:     12 months (calculated)                                    │
│                                                                          │
│  Financial Terms:                                                        │
│  Monthly Rent*:     [150,000    ] XOF  (Market: 150,000)                 │
│  Security Deposit*: [300,000    ] XOF  (Suggested: 2 months)             │
│                                                                          │
│  Payment Terms:                                                          │
│  Due Day:           [1st ▼] of each month                                │
│  Grace Period:      [5  ] days                                           │
│  Late Fee:          [5  ]% after grace period                            │
│                                                                          │
│  Move-in Date:      [____/____/____]                                     │
│                                                                          │
│                                    [← Back]  [Next: Review →]            │
└─────────────────────────────────────────────────────────────────────────┘
```

#### Review & Create

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    CREATE LEASE - STEP 3: REVIEW                         │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  LEASE SUMMARY                                                           │
│  ═══════════════════════════════════════════════════════════════════    │
│                                                                          │
│  Property:    Sunrise Apartments                                         │
│  Unit:        101 (2BR/1BA, 75m²)                                        │
│                                                                          │
│  Primary Renter:  John Doe (john.doe@email.com)                          │
│  Co-Renters:      Jane Doe (co-renter)                                   │
│  Guarantor:       Robert Smith                                           │
│                                                                          │
│  Period:      Jan 1, 2025 → Dec 31, 2025 (12 months)                     │
│  Monthly Rent: 150,000 XOF                                               │
│  Deposit:      300,000 XOF                                               │
│                                                                          │
│  Move-in Cost:                                                           │
│    First Month:       150,000 XOF                                        │
│    Security Deposit:  300,000 XOF                                        │
│    ────────────────────────────                                          │
│    Total Due:         450,000 XOF                                        │
│                                                                          │
│  ☐ Generate lease contract PDF                                           │
│  ☐ Send contract to renter for e-signature                               │
│  ☐ Create as draft (finalize later)                                      │
│                                                                          │
│                                    [← Back]  [Create Lease]              │
└─────────────────────────────────────────────────────────────────────────┘
```

### 12.4 Bulk Import: Renters

#### CSV Template

```csv
# renters_import_template.csv
renter_type,first_name,last_name,company_name,email,phone,secondary_phone,date_of_birth,employment_status,employer_name,job_title,monthly_income,national_id,passport_number,send_portal_invite
individual,John,Doe,,john.doe@email.com,+2250701234567,,1985-03-15,employed,Acme Corp,Manager,500000,CI123456789,,yes
individual,Jane,Smith,,jane.smith@email.com,+2250709876543,+2250701111111,1990-07-22,employed,Tech Ltd,Developer,400000,,P12345678,no
company,,,ABC Holdings,contact@abcholdings.com,+2250705555555,,,,,,,,CI987654321,yes
```

#### Import Validation Rules

| Field | Required | Validation |
|-------|----------|------------|
| `renter_type` | Yes | individual, company, association, government |
| `first_name` | If individual | Non-empty string |
| `last_name` | If individual | Non-empty string |
| `company_name` | If not individual | Non-empty string |
| `email` | Yes | Valid email, unique per tenant |
| `phone` | Yes | Valid phone format |
| `monthly_income` | No | Positive number |
| `national_id` | No | Valid format (will be encrypted) |
| `send_portal_invite` | No | yes/no |

#### Import Process

```go
type RenterImportProcessor struct {
    renterService RenterService
    validator     ImportValidator
}

func (p *RenterImportProcessor) ProcessRow(row ImportRow) (*ImportResult, error) {
    // 1. Validate required fields
    if err := p.validator.ValidateRenterRow(row); err != nil {
        return &ImportResult{Status: "error", Error: err.Error()}, nil
    }

    // 2. Check for duplicates (by email within tenant)
    existing, _ := p.renterService.FindByEmail(ctx, row.Email, tenantID)
    if existing != nil {
        return &ImportResult{Status: "skipped", Reason: "email already exists"}, nil
    }

    // 3. Create renter
    renter, err := p.renterService.CreateRenter(ctx, CreateRenterRequest{
        RenterType:   row.RenterType,
        FirstName:    row.FirstName,
        LastName:     row.LastName,
        CompanyName:  row.CompanyName,
        Email:        row.Email,
        Phone:        row.Phone,
        // ... other fields
    })
    if err != nil {
        return &ImportResult{Status: "error", Error: err.Error()}, nil
    }

    // 4. Send portal invite if requested
    if row.SendPortalInvite == "yes" {
        p.renterService.SendPortalInvitation(ctx, renter.ID)
    }

    return &ImportResult{Status: "success", RenterID: renter.ID}, nil
}
```

### 12.5 Bulk Import: Leases

#### CSV Template

```csv
# leases_import_template.csv
property_code,unit_number,renter_email,start_date,end_date,monthly_rent,security_deposit,move_in_date,co_renter_email,guarantor_email,status
PROP-001,101,john.doe@email.com,2025-01-01,2025-12-31,150000,300000,2025-01-01,jane.doe@email.com,,active
PROP-001,102,tenant@company.com,2025-02-01,2026-01-31,180000,360000,2025-02-01,,,draft
PROP-002,A1,single@tenant.com,2025-01-15,2026-01-14,100000,200000,2025-01-15,,guarantor@email.com,pending
```

#### Import Validation Rules

| Field | Required | Validation |
|-------|----------|------------|
| `property_code` | Yes | Must exist in system |
| `unit_number` | No | Required for multi-unit properties |
| `renter_email` | Yes | Must exist as renter |
| `start_date` | Yes | Valid date, not in past |
| `end_date` | Yes | Valid date, after start_date |
| `monthly_rent` | Yes | Positive number |
| `security_deposit` | Yes | Positive number |
| `co_renter_email` | No | Must exist as renter |
| `guarantor_email` | No | Must exist as renter |
| `status` | No | draft, pending, active (default: draft) |

#### Import Process

```go
type LeaseImportProcessor struct {
    leaseService    LeaseService
    propertyService PropertyService
    renterService   RenterService
    unitService     UnitService
}

func (p *LeaseImportProcessor) ProcessRow(row ImportRow) (*ImportResult, error) {
    // 1. Resolve property
    property, err := p.propertyService.FindByCode(ctx, row.PropertyCode, tenantID)
    if err != nil {
        return &ImportResult{Status: "error", Error: "property not found"}, nil
    }

    // 2. Resolve unit (for multi-unit properties)
    var unitID *UnitID
    if property.IsMultiUnit {
        if row.UnitNumber == "" {
            return &ImportResult{Status: "error", Error: "unit_number required for multi-unit property"}, nil
        }
        unit, err := p.unitService.FindByPropertyAndNumber(ctx, property.ID, row.UnitNumber)
        if err != nil {
            return &ImportResult{Status: "error", Error: "unit not found"}, nil
        }
        if unit.Status != UnitStatusAvailable {
            return &ImportResult{Status: "error", Error: "unit not available"}, nil
        }
        unitID = &unit.ID
    }

    // 3. Resolve primary renter
    renter, err := p.renterService.FindByEmail(ctx, row.RenterEmail, tenantID)
    if err != nil {
        return &ImportResult{Status: "error", Error: "renter not found"}, nil
    }

    // 4. Resolve co-renter (optional)
    var parties []LeaseParty
    parties = append(parties, LeaseParty{RenterID: renter.ID, Role: PartyRolePrimary})

    if row.CoRenterEmail != "" {
        coRenter, err := p.renterService.FindByEmail(ctx, row.CoRenterEmail, tenantID)
        if err != nil {
            return &ImportResult{Status: "error", Error: "co-renter not found"}, nil
        }
        parties = append(parties, LeaseParty{RenterID: coRenter.ID, Role: PartyRoleCoRenter})
    }

    if row.GuarantorEmail != "" {
        guarantor, err := p.renterService.FindByEmail(ctx, row.GuarantorEmail, tenantID)
        if err != nil {
            return &ImportResult{Status: "error", Error: "guarantor not found"}, nil
        }
        parties = append(parties, LeaseParty{RenterID: guarantor.ID, Role: PartyRoleGuarantor})
    }

    // 5. Create lease
    lease, err := p.leaseService.CreateLease(ctx, CreateLeaseRequest{
        PropertyID:      property.ID,
        UnitID:          unitID,
        Parties:         parties,
        StartDate:       row.StartDate,
        EndDate:         row.EndDate,
        MonthlyRent:     row.MonthlyRent,
        SecurityDeposit: row.SecurityDeposit,
        MoveInDate:      row.MoveInDate,
        Status:          row.Status,
    })
    if err != nil {
        return &ImportResult{Status: "error", Error: err.Error()}, nil
    }

    // 6. If status is "active", activate the lease (marks unit as occupied)
    if row.Status == "active" {
        p.leaseService.ActivateLease(ctx, lease.ID)
    }

    return &ImportResult{Status: "success", LeaseID: lease.ID}, nil
}
```

### 12.6 Combined Import: Property + Units + Leases

For initial onboarding, support importing everything together:

```csv
# combined_import_template.csv
property_code,property_title,property_type,address,city,unit_number,unit_type,bedrooms,renter_first_name,renter_last_name,renter_email,renter_phone,lease_start,lease_end,monthly_rent,security_deposit
PROP-001,Sunrise Apartments,building,"123 Main St",Abidjan,101,apartment,2,John,Doe,john@email.com,+225070123,2025-01-01,2025-12-31,150000,300000
PROP-001,Sunrise Apartments,building,"123 Main St",Abidjan,102,apartment,3,Jane,Smith,jane@email.com,+225070456,2025-02-01,2026-01-31,180000,360000
PROP-001,Sunrise Apartments,building,"123 Main St",Abidjan,103,apartment,1,,,,,,,
PROP-002,Beach Villa,house,"456 Ocean Ave",Grand-Bassam,,,,Alice,Wong,alice@email.com,+225070789,2025-01-15,2026-01-14,250000,500000
```

**Import Logic:**
1. Group rows by property_code
2. Create/update property (first row in group)
3. Create/update units (from unit_number column)
4. Create/update renters (if renter_email provided)
5. Create leases (linking property/unit to renter)

### 12.7 Import Error Handling

```go
type ImportReport struct {
    TotalRows     int
    Successful    int
    Skipped       int
    Failed        int
    Results       []ImportRowResult
}

type ImportRowResult struct {
    RowNumber   int
    Status      string  // success, skipped, error
    EntityType  string  // property, unit, renter, lease
    EntityID    *ID
    Error       string
    Warnings    []string
}
```

**Error Report Example:**

```
IMPORT REPORT
═════════════════════════════════════════════════════════════
Total Rows: 50
Successful: 45
Skipped: 2
Failed: 3

ERRORS:
─────────────────────────────────────────────────────────────
Row 12: ERROR - renter email "invalid@" is not valid
Row 28: ERROR - property code "PROP-999" not found
Row 35: ERROR - unit 101 not available (currently rented)

WARNINGS:
─────────────────────────────────────────────────────────────
Row 5: WARNING - monthly rent 50000 below market rate (150000)
Row 22: WARNING - lease duration 3 months below minimum (12)

SKIPPED:
─────────────────────────────────────────────────────────────
Row 8: SKIPPED - renter john@email.com already exists
Row 15: SKIPPED - lease already exists for this unit/period
═════════════════════════════════════════════════════════════
```

### 12.8 Lease → Renter Workflow Ordering

#### The Core Question: Which Comes First?

The fundamental question is whether to create the **Renter first** or the **Lease first**. Both approaches have merits, and the choice affects system design.

#### Current Implementation: Renter First (Required)

The current MAAGI implementation requires the **Renter to exist before creating a Lease**:

```go
// Current CreateLeaseRequest (from lease_service.go)
type CreateLeaseRequest struct {
    PropertyID       domain.ID    `json:"property_id" binding:"required"`
    UnitID           *domain.ID   `json:"unit_id,omitempty"`
    RenterID         domain.ID    `json:"renter_id" binding:"required"`  // ← REQUIRED
    LandlordID       domain.ID    `json:"landlord_id" binding:"required"`
    MonthlyRent      domain.Money `json:"monthly_rent" binding:"required"`
    SecurityDeposit  domain.Money `json:"security_deposit" binding:"required"`
    StartDate        time.Time    `json:"start_date" binding:"required"`
    EndDate          time.Time    `json:"end_date" binding:"required"`
    LeaseTerms       *LeaseTerms  `json:"lease_terms"`
    RentalConditions *RentalConditions `json:"rental_conditions,omitempty"`
}
```

**Key Constraint:** The `renter_id` field is **required** and the service validates that the renter profile exists and is verified before creating the lease.

```go
// Current validation in LeaseService.CreateLease
renterProfile, err := s.renterRepo.GetByIDWithTenant(ctx, renterID, tenantID)
if err != nil {
    return nil, fmt.Errorf("failed to get renter profile: %w", err)
}

if !renterProfile.IsVerified() {
    return nil, errors.New("renter profile must be verified before creating a lease")
}
```

#### Analysis: Renter First vs Lease First

| Approach | Pros | Cons |
|----------|------|------|
| **Renter First (Current)** | Simple validation, no orphans, renter verified | Can't prepare lease before finding tenant |
| **Lease First (Draft)** | Pre-marketing, terms agreed before tenant | Risk of orphan leases, more complex state |
| **Flexible (Proposed)** | Both pathways supported | More implementation work |

#### Proposed Workflow: Support Both Pathways

```
┌─────────────────────────────────────────────────────────────────────────┐
│              PROPOSED: DUAL PATHWAY LEASE CREATION                       │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  PATHWAY A: Renter First (Traditional)                                   │
│  ───────────────────────────────────────                                 │
│                                                                          │
│    1. Create Renter Profile                                              │
│         ↓                                                                │
│    2. Verify Renter (employment, documents)                              │
│         ↓                                                                │
│    3. Create Lease with renter_id                                        │
│         ↓                                                                │
│    4. Sign Lease                                                         │
│         ↓                                                                │
│    5. Activate Lease (marks unit occupied)                               │
│                                                                          │
│  PATHWAY B: Lease First (Draft Mode) - NEW                               │
│  ─────────────────────────────────────────────                           │
│                                                                          │
│    1. Create Draft Lease (no renters)                                    │
│         └── Status: DRAFT                                                │
│         └── parties: []  (empty)                                         │
│         ↓                                                                │
│    2. Negotiate terms (rent, dates, conditions)                          │
│         ↓                                                                │
│    3. Create/Find Renter(s)                                              │
│         ↓                                                                │
│    4. Attach renter(s) to lease as LeaseParty                            │
│         └── POST /rental/leases/{id}/parties                                    │
│         ↓                                                                │
│    5. Validate Lease (check: at least 1 renter attached)                 │
│         ↓                                                                │
│    6. Sign & Activate                                                    │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### 12.9 Orphan Prevention Strategies

An **orphan renter** is a Renter aggregate with no active lease association. This isn't inherently invalid but requires proper handling.

#### Strategy 1: Renter Status Tracking

```go
type RenterStatus string

const (
    RenterStatusProspect   RenterStatus = "prospect"   // Interested, not yet leased
    RenterStatusActive     RenterStatus = "active"     // Has active lease
    RenterStatusPrevious   RenterStatus = "previous"   // Had lease, now terminated
    RenterStatusInactive   RenterStatus = "inactive"   // No lease for extended period
)

type Renter struct {
    // ... existing fields ...
    status           RenterStatus
    lastLeaseEndDate *time.Time
}
```

#### Strategy 2: Soft Deletion with Retention Policy

```go
type RenterRetentionPolicy struct {
    // Auto-archive inactive renters after N months without lease
    InactivityThresholdMonths int  // Default: 24 months

    // Keep verified renters longer (they may return)
    VerifiedRetentionBonus    int  // +12 months for verified renters

    // Never delete renters with historical leases
    PreserveWithLeaseHistory  bool // Default: true
}
```

#### Strategy 3: Lease Validation at Activation

```go
func (l *Lease) Activate() error {
    if l.status != Draft && l.status != Pending {
        return ErrInvalidLeaseTransition
    }

    // CRITICAL: Prevent orphan leases (leases without renters)
    if len(l.parties) == 0 {
        return ErrNoRentersOnLease  // At least one renter required
    }

    // At least one party must be primary
    hasPrimary := false
    for _, p := range l.parties {
        if p.Role == PartyRolePrimary {
            hasPrimary = true
            break
        }
    }
    if !hasPrimary {
        return ErrNoPrimaryRenter
    }

    l.status = Active
    l.AddEvent(NewLeaseActivatedEvent(l.id, l.unitID))
    return nil
}
```

#### Strategy 4: Domain Event for Renter-Lease Sync

```go
// Published when lease is activated
type LeaseActivatedEvent struct {
    LeaseID   LeaseID
    UnitID    UnitID
    RenterIDs []RenterID  // All parties
}

// Handler updates renter status
func (h *RenterEventHandler) HandleLeaseActivated(ctx context.Context, event LeaseActivatedEvent) error {
    for _, renterID := range event.RenterIDs {
        renter, _ := h.renterRepo.GetByID(ctx, renterID)
        renter.MarkActive()  // Updates status to "active"
        h.renterRepo.Save(ctx, renter)
    }
    return nil
}

// Published when lease is terminated
type LeaseTerminatedEvent struct {
    LeaseID   LeaseID
    RenterIDs []RenterID
}

// Handler updates renter status
func (h *RenterEventHandler) HandleLeaseTerminated(ctx context.Context, event LeaseTerminatedEvent) error {
    for _, renterID := range event.RenterIDs {
        renter, _ := h.renterRepo.GetByID(ctx, renterID)
        // Check if renter has other active leases
        activeLeases, _ := h.leaseRepo.FindActiveByRenter(ctx, renterID)
        if len(activeLeases) == 0 {
            renter.MarkPrevious()  // No more active leases
        }
        h.renterRepo.Save(ctx, renter)
    }
    return nil
}
```

#### Orphan Prevention Summary

| Scenario | Prevention Strategy |
|----------|---------------------|
| Renter created but never leased | Status = "prospect", retention policy applies |
| Lease terminated | Status = "previous", preserved for history |
| Multiple leases | Status = "active" if ANY lease active |
| Long-inactive renter | Auto-archive after retention period |
| Bulk import renters | Status = "prospect" until lease attached |

---

### 12.10 Current API Endpoints Reference

This section documents the exact current API endpoints and payloads for the rental module.

#### Renter API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/v1/rental/renters` | Create renter profile |
| `GET` | `/api/v1/rental/renters` | List renter profiles |
| `GET` | `/api/v1/rental/renters/:id` | Get renter by ID |
| `PUT` | `/api/v1/rental/renters/:id` | Update renter profile |
| `DELETE` | `/api/v1/rental/renters/:id` | Delete renter (soft delete) |
| `PUT` | `/api/v1/rental/renters/:id/employment` | Set employment info |
| `PUT` | `/api/v1/rental/renters/:id/financial` | Set financial info |
| `POST` | `/api/v1/rental/renters/:id/rental-history` | Add rental history |
| `POST` | `/api/v1/rental/renters/:id/references` | Add reference |
| `POST` | `/api/v1/rental/renters/:id/documents` | Upload document |
| `POST` | `/api/v1/rental/renters/:id/verify` | Verify renter |
| `POST` | `/api/v1/rental/renters/:id/reject` | Reject renter |
| `GET` | `/api/v1/rental/renters/:id/verify-for-lease` | Check lease qualification |
| `GET` | `/api/v1/rental/renters/pending-verification` | List pending verification |
| `GET` | `/api/v1/rental/renters/verified` | List verified renters |
| `POST` | `/api/v1/rental/renters/search` | Search renters |
| `GET` | `/api/v1/rental/renters/export` | Export renters CSV |
| `POST` | `/api/v1/rental/renters/:id/invite` | Send portal invitation |
| `POST` | `/api/v1/rental/renters/:id/invite/resend` | Resend invitation |
| `DELETE` | `/api/v1/rental/renters/:id/invite` | Cancel invitation |

#### Current Create Renter Request Payload

```json
POST /api/v1/rental/renters
{
  "user_id": "uuid (optional)",
  "renter_type": "individual | company | association | government",

  "first_name": "string (required for individual)",
  "last_name": "string (required for individual)",

  "company_name": "string (required for non-individual)",
  "registration_number": "string (optional)",
  "contact_person_name": "string (optional)",

  "email": "string (required)",
  "phone": "string (required)",
  "secondary_phone": "string (optional)",
  "date_of_birth": "ISO 8601 date (optional)"
}
```

#### Lease API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/v1/rental/leases` | Create lease |
| `GET` | `/api/v1/rental/leases` | List leases |
| `GET` | `/api/v1/rental/leases/:id` | Get lease by ID |
| `PUT` | `/api/v1/rental/leases/:id` | Update lease |
| `POST` | `/api/v1/rental/leases/:id/sign` | Sign lease |
| `POST` | `/api/v1/rental/leases/:id/activate` | Activate lease |
| `POST` | `/api/v1/rental/leases/:id/terminate` | Terminate lease |
| `POST` | `/api/v1/rental/leases/:id/renew` | Renew lease |
| `GET` | `/api/v1/rental/leases/active` | Get active leases |
| `GET` | `/api/v1/rental/leases/expiring` | Get expiring leases |
| `POST` | `/api/v1/rental/leases/search` | Search leases |

#### Current Create Lease Request Payload

```json
POST /api/v1/rental/leases
{
  "property_id": "uuid (required)",
  "unit_id": "uuid (optional - for multi-unit properties)",
  "renter_id": "uuid (required)",
  "landlord_id": "uuid (required)",
  "monthly_rent": {
    "amount": 150000,
    "currency": "XOF"
  },
  "security_deposit": {
    "amount": 300000,
    "currency": "XOF"
  },
  "start_date": "2025-01-01T00:00:00Z",
  "end_date": "2025-12-31T00:00:00Z",
  "lease_terms": {
    "payment_day": 1,
    "grace_period_days": 5,
    "late_fee_percentage": 5,
    "auto_renew": false,
    "renewal_notice_days": 60
  },
  "rental_conditions": {
    "pets_allowed": false,
    "smoking_allowed": false,
    "subletting_allowed": false,
    "max_occupants": 4,
    "utilities_included": ["water"],
    "move_in_fee": { "amount": 50000, "currency": "XOF" },
    "agency_fee": { "amount": 150000, "currency": "XOF" }
  }
}
```

---

### 12.11 Required API Changes for Proposed Workflow

To support the LeaseParty model and draft leases, the following API changes are required:

#### 12.11.1 Modified Create Lease Request

```json
POST /api/v1/rental/leases
{
  "property_id": "uuid (required)",
  "unit_id": "uuid (optional)",
  "landlord_id": "uuid (required)",

  // CHANGED: parties array replaces single renter_id
  // Can be empty for draft leases
  "parties": [
    {
      "renter_id": "uuid",
      "role": "primary | co_renter | guarantor",
      "is_financially_responsible": true
    }
  ],

  // NEW: Explicit status for draft mode
  "status": "draft | pending",  // default: "draft" if no parties, "pending" if parties provided

  "monthly_rent": { "amount": 150000, "currency": "XOF" },
  "security_deposit": { "amount": 300000, "currency": "XOF" },
  "start_date": "2025-01-01T00:00:00Z",
  "end_date": "2025-12-31T00:00:00Z",
  "lease_terms": { ... },
  "rental_conditions": { ... }
}
```

#### 12.11.2 New Lease Party Endpoints

```
# Add party to lease (for draft leases)
POST /api/v1/rental/leases/:lease_id/parties
{
  "renter_id": "uuid (required)",
  "role": "primary | co_renter | guarantor (required)",
  "is_financially_responsible": true
}

Response:
{
  "success": true,
  "message": "Party added to lease",
  "data": {
    "party_id": "uuid",
    "lease_id": "uuid",
    "renter_id": "uuid",
    "role": "primary",
    "is_financially_responsible": true,
    "joined_at": "2025-01-01T00:00:00Z"
  }
}

# List parties on a lease
GET /api/v1/rental/leases/:lease_id/parties

Response:
{
  "success": true,
  "data": {
    "parties": [
      {
        "party_id": "uuid",
        "renter_id": "uuid",
        "renter": {
          "id": "uuid",
          "display_name": "John Doe",
          "email": "john@email.com"
        },
        "role": "primary",
        "is_financially_responsible": true,
        "joined_at": "2025-01-01T00:00:00Z"
      }
    ]
  }
}

# Remove party from lease (only for draft/pending leases)
DELETE /api/v1/rental/leases/:lease_id/parties/:party_id

# Update party role
PATCH /api/v1/rental/leases/:lease_id/parties/:party_id
{
  "role": "co_renter",
  "is_financially_responsible": false
}
```

#### 12.11.3 New Lease Validation Endpoint

```
# Validate lease before activation
POST /api/v1/rental/leases/:lease_id/validate

Response (success):
{
  "success": true,
  "data": {
    "is_valid": true,
    "can_activate": true,
    "warnings": []
  }
}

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
      { "code": "RENT_BELOW_MARKET", "message": "Monthly rent 100,000 XOF is 33% below market rate" }
    ]
  }
}
```

#### 12.11.4 Modified Lease Response

```json
{
  "lease": {
    "id": "uuid",
    "property_id": "uuid",
    "unit_id": "uuid",
    "landlord_id": "uuid",

    // CHANGED: parties array with full details
    "parties": [
      {
        "id": "uuid",
        "renter_id": "uuid",
        "renter": {
          "id": "uuid",
          "renter_type": "individual",
          "display_name": "John Doe",
          "email": "john@email.com",
          "phone": "+2250701234567",
          "verification_status": "verified"
        },
        "role": "primary",
        "is_financially_responsible": true,
        "joined_at": "2025-01-01T00:00:00Z",
        "left_at": null
      },
      {
        "id": "uuid",
        "renter_id": "uuid",
        "renter": {
          "id": "uuid",
          "renter_type": "individual",
          "display_name": "Jane Doe",
          "email": "jane@email.com",
          "verification_status": "verified"
        },
        "role": "co_renter",
        "is_financially_responsible": false,
        "joined_at": "2025-01-01T00:00:00Z"
      }
    ],

    // DEPRECATED but kept for backward compatibility
    "renter_id": "uuid",  // Primary renter ID

    "status": "active",
    "monthly_rent": { "amount": 150000, "currency": "XOF" },
    "security_deposit": { "amount": 300000, "currency": "XOF" },
    "start_date": "2025-01-01T00:00:00Z",
    "end_date": "2025-12-31T00:00:00Z",
    "lease_terms": { ... },
    "rental_conditions": { ... }
  }
}
```

#### 12.11.5 Updated Service Layer

```go
// New CreateLeaseRequest supporting parties
type CreateLeaseRequest struct {
    PropertyID       domain.ID       `json:"property_id" binding:"required"`
    UnitID           *domain.ID      `json:"unit_id,omitempty"`
    LandlordID       domain.ID       `json:"landlord_id" binding:"required"`

    // NEW: Parties array (replaces single renter_id)
    Parties          []LeasePartyRequest `json:"parties,omitempty"`

    // DEPRECATED: Single renter (kept for backward compatibility)
    RenterID         *domain.ID      `json:"renter_id,omitempty"`

    // NEW: Explicit initial status
    InitialStatus    *string         `json:"status,omitempty"`  // "draft" or "pending"

    MonthlyRent      domain.Money    `json:"monthly_rent" binding:"required"`
    SecurityDeposit  domain.Money    `json:"security_deposit" binding:"required"`
    StartDate        time.Time       `json:"start_date" binding:"required"`
    EndDate          time.Time       `json:"end_date" binding:"required"`
    LeaseTerms       *LeaseTerms     `json:"lease_terms,omitempty"`
    RentalConditions *RentalConditions `json:"rental_conditions,omitempty"`
}

type LeasePartyRequest struct {
    RenterID               domain.ID `json:"renter_id" binding:"required"`
    Role                   string    `json:"role" binding:"required"`  // primary, co_renter, guarantor
    IsFinanciallyResponsible bool    `json:"is_financially_responsible"`
}

// CreateLease with backward compatibility
func (s *LeaseService) CreateLease(ctx context.Context, req CreateLeaseRequest, tenantID, createdBy domain.ID) (*LeaseResponse, error) {
    // Handle backward compatibility: single renter_id → parties array
    parties := req.Parties
    if len(parties) == 0 && req.RenterID != nil && !req.RenterID.IsZero() {
        parties = []LeasePartyRequest{{
            RenterID:               *req.RenterID,
            Role:                   "primary",
            IsFinanciallyResponsible: true,
        }}
    }

    // Determine initial status
    status := LeaseStatusDraft
    if req.InitialStatus != nil {
        status = LeaseStatus(*req.InitialStatus)
    } else if len(parties) > 0 {
        status = LeaseStatusPending
    }

    // For non-draft leases, validate renters exist and are verified
    if status != LeaseStatusDraft {
        for _, party := range parties {
            renter, err := s.renterRepo.GetByIDWithTenant(ctx, party.RenterID, tenantID)
            if err != nil {
                return nil, fmt.Errorf("renter %s not found", party.RenterID)
            }
            if !renter.IsVerified() {
                return nil, fmt.Errorf("renter %s must be verified", renter.DisplayName())
            }
        }
    }

    // Create lease with parties
    lease := NewLease(req.PropertyID, req.UnitID, req.LandlordID, status, ...)
    for _, party := range parties {
        lease.AddParty(party.RenterID, PartyRole(party.Role), party.IsFinanciallyResponsible)
    }

    return s.leaseRepo.Save(ctx, lease)
}
```

---

### 12.12 Migration Path for API Changes

#### Phase 1: Database Migration (lease_parties table)

Already documented in Section 8.

#### Phase 2: Backward-Compatible API Release

1. Add `parties` field to CreateLeaseRequest (optional)
2. Keep `renter_id` field working (converted internally to single-party)
3. Add new endpoints: `/leases/:id/parties/*`
4. Update response to include `parties` array

#### Phase 3: Documentation Update

1. Mark `renter_id` as deprecated in API docs
2. Add migration guide for API consumers
3. Update OpenAPI/Swagger specifications

#### Phase 4: Frontend Updates

1. Update lease creation forms to support multiple parties
2. Add party management UI (add/remove co-renters, guarantors)
3. Update lease detail views to show all parties

#### Phase 5: Deprecation (Future)

1. Log warnings when `renter_id` is used
2. Set sunset date for deprecated field
3. Eventually remove `renter_id` from request (breaking change)

---

### 12.13 Complete Workflow State Machine

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    LEASE LIFECYCLE STATE MACHINE                         │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  ┌───────────┐                                                           │
│  │   DRAFT   │ ← CreateLease(parties: [])                                │
│  │           │   No renters attached yet                                 │
│  └─────┬─────┘                                                           │
│        │                                                                 │
│        │ AddParty(renter, role)                                          │
│        │ (one or more)                                                   │
│        ▼                                                                 │
│  ┌───────────┐                                                           │
│  │  PENDING  │ ← CreateLease(parties: [...])                             │
│  │           │   OR Draft + AddParty                                     │
│  │           │   At least one renter attached                            │
│  └─────┬─────┘                                                           │
│        │                                                                 │
│        │ ValidateLease() + SignLease()                                   │
│        │ All renters must be verified                                    │
│        ▼                                                                 │
│  ┌───────────┐                                                           │
│  │  SIGNED   │ Contract signed by all parties                            │
│  │           │                                                           │
│  └─────┬─────┘                                                           │
│        │                                                                 │
│        │ ActivateLease()                                                 │
│        │ (validates: has primary, all verified)                          │
│        │ (marks unit as occupied)                                        │
│        ▼                                                                 │
│  ┌───────────┐                                                           │
│  │  ACTIVE   │ Lease is in effect                                        │
│  │           │ Unit is occupied                                          │
│  └─────┬─────┘                                                           │
│        │                                                                 │
│        ├──────────────┬────────────────┐                                 │
│        │              │                │                                 │
│        ▼              ▼                ▼                                 │
│  ┌───────────┐  ┌───────────┐  ┌────────────┐                            │
│  │ TERMINATED│  │  EXPIRED  │  │  RENEWED   │                            │
│  │           │  │           │  │            │                            │
│  │ Early end │  │ Natural   │  │ New lease  │                            │
│  │ by party  │  │ end date  │  │ created    │                            │
│  └───────────┘  └───────────┘  └────────────┘                            │
│        │              │                                                  │
│        └──────────────┘                                                  │
│                │                                                         │
│                ▼                                                         │
│        Unit.Vacate() called                                              │
│        Renter status → "previous"                                        │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

### 12.14 Summary: Lease → Renter Workflow

| Question | Answer |
|----------|--------|
| **Should lease be created first or renter?** | Both supported. Draft leases can exist without renters. Activation requires at least one verified primary renter. |
| **How to prevent orphan renters?** | Renter status tracking (prospect/active/previous), retention policies, domain events for sync. |
| **What API changes are needed?** | Add `parties` array, new `/parties` endpoints, keep `renter_id` for backward compatibility. |
| **Is a renter without a lease invalid?** | No. Renters can be prospects (pre-lease) or previous (post-lease). Status field tracks this. |

**Recommended Workflow:**

1. **For new tenants**: Create Renter → Verify → Create Lease with renter
2. **For pre-marketing**: Create Draft Lease → Find Tenant → Attach Party → Activate
3. **For co-tenants**: Create Lease with primary → Add additional parties → Activate
4. **For guarantors**: Create Lease → Add primary renter → Add guarantor → Activate

---

## 13. Event-Driven Workflow Orchestration

The synchronous API approach described in Section 12 requires many client-initiated API calls. This section introduces an **event-driven architecture** that leverages the **existing MAAGI infrastructure** to reduce API calls and improve system resilience.

### 13.1 Existing Infrastructure Reference

MAAGI already has production-grade infrastructure for event-driven workflows:

| Component | Location | Purpose |
|-----------|----------|---------|
| **Outbox Pattern** | `internal/shared/infrastructure/messaging/outbox/` | Transactional event publishing |
| **Inbox Pattern** | `internal/shared/infrastructure/messaging/inbox/` | Idempotent event processing |
| **Async Import** | `internal/modules/import/` | Async job processing with progress tracking |
| **NATS JetStream** | `internal/shared/infrastructure/events/` | Durable event streaming |

#### Outbox Table Structure (Existing)

```sql
-- From: internal/infrastructure/database/migrations/20251024000001_create_messaging_schema.sql
CREATE TABLE messaging.event_outbox (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL,
    aggregate_type      VARCHAR(255) NOT NULL,
    aggregate_id        UUID NOT NULL,
    event_type          VARCHAR(255) NOT NULL,
    event_version       INT NOT NULL DEFAULT 1,
    payload             JSONB NOT NULL,
    metadata            JSONB DEFAULT '{}',
    created_at          TIMESTAMP NOT NULL DEFAULT NOW(),
    published_at        TIMESTAMP NULL,      -- NULL until published
    published_attempts  INT NOT NULL DEFAULT 0,
    last_error          TEXT NULL
);
```

#### Inbox Table Structure (Existing)

```sql
-- From: internal/infrastructure/database/migrations/20251024000001_create_messaging_schema.sql
CREATE TABLE messaging.event_inbox (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL,
    message_id      VARCHAR(255) NOT NULL,
    handler_name    VARCHAR(255) NOT NULL,
    event_type      VARCHAR(255) NOT NULL,
    payload         JSONB NOT NULL,
    processed_at    TIMESTAMP NOT NULL DEFAULT NOW(),
    -- Composite unique for idempotency: same message can be handled by multiple handlers
    CONSTRAINT idx_inbox_message_handler UNIQUE (message_id, handler_name)
);
```

#### Async Import Endpoint (Existing)

```
POST /api/v1/imports/jobs  → Returns HTTP 202 immediately
GET  /api/v1/imports/jobs/:id  → Poll for status
```

### 13.2 Problem: Too Many API Calls

#### Current Synchronous Flow (6+ API calls)

```
┌─────────────────────────────────────────────────────────────────────────┐
│           SYNCHRONOUS WORKFLOW - CLIENT MAKES MANY CALLS                 │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  Client                                                                  │
│    │                                                                     │
│    ├──► POST /rental/renters                 (1) Create renter                  │
│    │         wait...                                                     │
│    ├──► POST /rental/renters/:id/employment  (2) Set employment                 │
│    │         wait...                                                     │
│    ├──► POST /rental/renters/:id/documents   (3) Upload documents               │
│    │         wait...                                                     │
│    ├──► POST /rental/renters/:id/verify      (4) Verify renter                  │
│    │         wait...                                                     │
│    ├──► POST /rental/leases                  (5) Create lease                   │
│    │         wait...                                                     │
│    ├──► POST /rental/leases/:id/sign         (6) Sign lease                     │
│    │         wait...                                                     │
│    └──► POST /rental/leases/:id/activate     (7) Activate lease                 │
│                                                                          │
│  Problems:                                                               │
│  - 7 synchronous API calls, each blocking                                │
│  - Client must orchestrate the workflow                                  │
│  - No retry/recovery if client disconnects mid-workflow                  │
│  - Tight coupling between client and server logic                        │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### 13.3 Solution: Leverage Existing Async Import Infrastructure

Instead of creating new infrastructure, **extend the existing import module** to support lease onboarding:

```
┌─────────────────────────────────────────────────────────────────────────┐
│     REUSE EXISTING IMPORT INFRASTRUCTURE FOR LEASE ONBOARDING            │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  Client                                                                  │
│    │                                                                     │
│    └──► POST /api/v1/imports/jobs                                        │
│         Content-Type: multipart/form-data                                │
│         entity_type: "lease_onboarding"                                  │
│         file: onboarding.csv                                             │
│              │                                                           │
│              ▼                                                           │
│    ┌─────────────────────────────────────────────────────────────┐      │
│    │              ImportHandlerV2 (Existing)                      │      │
│    │                                                              │      │
│    │  1. Extract tenant/user from JWT                            │      │
│    │  2. Validate file (max 10MB)                                │      │
│    │  3. Parse CSV, count rows                                   │      │
│    │  4. Upload to storage                                       │      │
│    │  5. Create ImportJob via Orchestrator                       │      │
│    │  6. Return HTTP 202 immediately                             │      │
│    └──────────────────────────────────────────────────────────────┘      │
│              │                                                           │
│    Response: │  HTTP 202 Accepted                                        │
│    {         │                                                           │
│      "job": {                                                            │
│        "id": "uuid",                                                     │
│        "type": "lease_onboarding",                                       │
│        "status": "pending",                                              │
│        "total_rows": 50                                                  │
│      },                                                                  │
│      "polling_url": "/api/v1/imports/jobs/{id}"                          │
│    }         │                                                           │
│              │                                                           │
│              ▼ (Outbox Pattern - PostgreSQL LISTEN/NOTIFY)               │
│                                                                          │
│    ┌─────────────────────────────────────────────────────────────┐      │
│    │    messaging.event_outbox (Transactional)                    │      │
│    │    ┌───────────────────────────────────────────────────────┐│      │
│    │    │ INSERT: ImportJobCreatedEvent                         ││      │
│    │    │   job_id, tenant_id, file_id, entity_type             ││      │
│    │    └───────────────────────────────────────────────────────┘│      │
│    └──────────────────────────────────────────────────────────────┘      │
│              │                                                           │
│              │ pg_notify('outbox_events', ...)                           │
│              ▼                                                           │
│    ┌─────────────────────────────────────────────────────────────┐      │
│    │    OutboxListener → NATS JetStream                           │      │
│    │    Publishes: import.job.created                             │      │
│    └──────────────────────────────────────────────────────────────┘      │
│              │                                                           │
│              ▼                                                           │
│    ┌─────────────────────────────────────────────────────────────┐      │
│    │    ImportJobEventHandler (Background Goroutine)              │      │
│    │                                                              │      │
│    │  inbox.ProcessIdempotent(messageID, "lease-onboarding") {   │      │
│    │    orchestrator.ProcessImportJob(jobID, tenantID, fileID)   │      │
│    │  }                                                           │      │
│    └──────────────────────────────────────────────────────────────┘      │
│              │                                                           │
│              ▼                                                           │
│    ┌─────────────────────────────────────────────────────────────┐      │
│    │    LeaseOnboardingImportProcessor (NEW)                      │      │
│    │                                                              │      │
│    │  For each CSV row:                                          │      │
│    │    1. ValidateRecord()                                      │      │
│    │    2. ProcessRecord() → Creates renter + lease              │      │
│    │    3. Update progress every 100 records                     │      │
│    │    4. Publish domain events via outbox                      │      │
│    │                                                              │      │
│    └──────────────────────────────────────────────────────────────┘      │
│              │                                                           │
│              ▼                                                           │
│    ┌─────────────────────────────────────────────────────────────┐      │
│    │    Event Handlers (via Inbox Pattern - Idempotent)           │      │
│    │                                                              │      │
│    │  RenterCreatedEvent → NotificationHandler                   │      │
│    │  LeaseCreatedEvent  → BillingHandler, UnitHandler           │      │
│    │  ImportJobCompleted → ReportHandler, WebSocket              │      │
│    │                                                              │      │
│    └──────────────────────────────────────────────────────────────┘      │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### 13.4 New Import Processor: LeaseOnboardingImportProcessor

Following the existing `ImportProcessor` interface pattern:

```go
// File: internal/modules/import/infrastructure/processors/lease_onboarding_import_processor.go

package processors

import (
    "context"
    "fmt"

    importDomain "maagi/internal/modules/import/domain"
    rentalServices "maagi/internal/modules/rental/application/services"
    "maagi/internal/shared/domain"
    "maagi/internal/shared/infrastructure/messaging/outbox"
)

type LeaseOnboardingImportProcessor struct {
    renterService   *rentalServices.RenterProfileService
    leaseService    *rentalServices.LeaseService
    unitService     UnitService
    outboxStore     *outbox.OutboxStore
    logger          domain.Logger
}

func NewLeaseOnboardingImportProcessor(
    renterService *rentalServices.RenterProfileService,
    leaseService *rentalServices.LeaseService,
    unitService UnitService,
    outboxStore *outbox.OutboxStore,
    logger domain.Logger,
) *LeaseOnboardingImportProcessor {
    return &LeaseOnboardingImportProcessor{
        renterService: renterService,
        leaseService:  leaseService,
        unitService:   unitService,
        outboxStore:   outboxStore,
        logger:        logger,
    }
}

func (p *LeaseOnboardingImportProcessor) GetEntityType() importDomain.EntityType {
    return "lease_onboarding"
}

func (p *LeaseOnboardingImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
    return &importDomain.ProcessorTemplate{
        EntityType:  "lease_onboarding",
        DisplayName: "Lease Onboarding (Renter + Lease)",
        Description: "Import renters and create leases in a single operation",
        Fields: []importDomain.TemplateField{
            // Renter fields
            {Name: "renter_type", DisplayName: "Renter Type", Required: false, DataType: "enum",
                Description: "individual, company, association, government", Example: "individual"},
            {Name: "first_name", DisplayName: "First Name", Required: true, DataType: "string",
                Description: "Renter's first name (for individual)", Example: "John"},
            {Name: "last_name", DisplayName: "Last Name", Required: true, DataType: "string",
                Description: "Renter's last name (for individual)", Example: "Doe"},
            {Name: "company_name", DisplayName: "Company Name", Required: false, DataType: "string",
                Description: "Company name (for non-individual)", Example: "ACME Corp"},
            {Name: "email", DisplayName: "Email", Required: true, DataType: "email",
                Description: "Contact email", Example: "john@example.com"},
            {Name: "phone", DisplayName: "Phone", Required: true, DataType: "phone",
                Description: "Contact phone", Example: "+2250701234567"},

            // Lease fields
            {Name: "property_code", DisplayName: "Property Code", Required: true, DataType: "string",
                Description: "Property identifier", Example: "PROP-001"},
            {Name: "unit_number", DisplayName: "Unit Number", Required: false, DataType: "string",
                Description: "Unit number (for multi-unit)", Example: "A101"},
            {Name: "monthly_rent", DisplayName: "Monthly Rent", Required: true, DataType: "money",
                Description: "Monthly rent amount", Example: "150000"},
            {Name: "currency", DisplayName: "Currency", Required: false, DataType: "string",
                Description: "Currency code", Example: "XOF"},
            {Name: "security_deposit", DisplayName: "Security Deposit", Required: true, DataType: "money",
                Description: "Security deposit", Example: "300000"},
            {Name: "start_date", DisplayName: "Start Date", Required: true, DataType: "date",
                Description: "Lease start date", Example: "2025-01-01"},
            {Name: "end_date", DisplayName: "End Date", Required: true, DataType: "date",
                Description: "Lease end date", Example: "2025-12-31"},

            // Options
            {Name: "auto_verify", DisplayName: "Auto Verify", Required: false, DataType: "boolean",
                Description: "Auto-verify renter", Example: "true"},
            {Name: "send_invite", DisplayName: "Send Invite", Required: false, DataType: "boolean",
                Description: "Send portal invitation", Example: "true"},
            {Name: "party_role", DisplayName: "Party Role", Required: false, DataType: "enum",
                Description: "primary, co_renter, guarantor", Example: "primary"},
        },
        SampleData: []map[string]string{
            {
                "first_name": "John", "last_name": "Doe", "email": "john@example.com",
                "phone": "+2250701234567", "property_code": "PROP-001", "unit_number": "A101",
                "monthly_rent": "150000", "security_deposit": "300000",
                "start_date": "2025-01-01", "end_date": "2025-12-31",
            },
        },
    }
}

func (p *LeaseOnboardingImportProcessor) ValidateRecord(
    ctx context.Context,
    record map[string]string,
) []importDomain.ValidationError {
    var errors []importDomain.ValidationError

    // Required field validation
    requiredFields := []string{"first_name", "last_name", "email", "phone",
        "property_code", "monthly_rent", "security_deposit", "start_date", "end_date"}

    for _, field := range requiredFields {
        if record[field] == "" {
            errors = append(errors, importDomain.ValidationError{
                Field:   field,
                Message: fmt.Sprintf("%s is required", field),
            })
        }
    }

    // Email format validation
    if record["email"] != "" && !isValidEmail(record["email"]) {
        errors = append(errors, importDomain.ValidationError{
            Field:   "email",
            Message: "Invalid email format",
        })
    }

    // Date validation
    if record["start_date"] != "" && record["end_date"] != "" {
        startDate, err1 := parseDate(record["start_date"])
        endDate, err2 := parseDate(record["end_date"])
        if err1 == nil && err2 == nil && !endDate.After(startDate) {
            errors = append(errors, importDomain.ValidationError{
                Field:   "end_date",
                Message: "End date must be after start date",
            })
        }
    }

    return errors
}

func (p *LeaseOnboardingImportProcessor) ProcessRecord(
    ctx context.Context,
    record map[string]string,
    tenantID, userID domain.ID,
    options map[string]interface{},
) (*importDomain.ProcessResult, error) {

    // Use database transaction for atomicity
    return p.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

        // Step 1: Create or find renter
        renter, renterAction, err := p.findOrCreateRenter(ctx, tx, record, tenantID, userID)
        if err != nil {
            return &importDomain.ProcessResult{
                Success: false,
                Action:  "failed",
                ProcessingErrors: []string{fmt.Sprintf("Renter creation failed: %v", err)},
            }, nil
        }

        // Step 2: Auto-verify if requested
        if record["auto_verify"] == "true" && !renter.IsVerified() {
            if err := p.renterService.AutoVerify(ctx, tx, renter.ID, userID); err != nil {
                p.logger.Warn("Auto-verify failed", "renter_id", renter.ID, "error", err)
            }
        }

        // Step 3: Resolve property and unit
        property, unit, err := p.resolvePropertyAndUnit(ctx, record, tenantID)
        if err != nil {
            return &importDomain.ProcessResult{
                Success: false,
                Action:  "failed",
                ProcessingErrors: []string{fmt.Sprintf("Property/Unit resolution failed: %v", err)},
            }, nil
        }

        // Step 4: Create lease with party
        lease, err := p.createLeaseWithParty(ctx, tx, record, property, unit, renter, tenantID, userID)
        if err != nil {
            return &importDomain.ProcessResult{
                Success: false,
                Action:  "failed",
                ProcessingErrors: []string{fmt.Sprintf("Lease creation failed: %v", err)},
            }, nil
        }

        // Step 5: Queue domain events to outbox (same transaction)
        if err := p.queueDomainEvents(ctx, tx, renter, lease, tenantID); err != nil {
            return nil, err // Rollback transaction
        }

        // Step 6: Send portal invite if requested
        if record["send_invite"] == "true" {
            // Queue invite event (will be processed async)
            p.queueInviteEvent(ctx, tx, renter.ID, tenantID)
        }

        return &importDomain.ProcessResult{
            Success:  true,
            Action:   fmt.Sprintf("renter_%s_lease_created", renterAction),
            EntityID: &lease.ID,
            Metadata: map[string]interface{}{
                "renter_id":     renter.ID.String(),
                "renter_action": renterAction,
                "lease_id":      lease.ID.String(),
            },
        }, nil
    })
}

// Queue events to outbox for async processing
func (p *LeaseOnboardingImportProcessor) queueDomainEvents(
    ctx context.Context,
    tx *gorm.DB,
    renter *Renter,
    lease *Lease,
    tenantID domain.ID,
) error {
    // RenterCreatedEvent (triggers notifications)
    renterEvent := RenterCreatedEvent{
        RenterID:    renter.ID,
        TenantID:    tenantID,
        RenterType:  renter.RenterType,
        Email:       renter.Email,
        DisplayName: renter.DisplayName(),
    }
    if err := p.outboxStore.SaveEvent(ctx, tx, renterEvent); err != nil {
        return err
    }

    // LeaseCreatedEvent (triggers billing setup, unit reservation)
    leaseEvent := LeaseCreatedEvent{
        LeaseID:    lease.ID,
        TenantID:   tenantID,
        PropertyID: lease.PropertyID,
        UnitID:     lease.UnitID,
        Parties:    lease.GetPartyInfo(),
        MonthlyRent: lease.MonthlyRent,
        StartDate:  lease.StartDate,
    }
    if err := p.outboxStore.SaveEvent(ctx, tx, leaseEvent); err != nil {
        return err
    }

    return nil
}

func (p *LeaseOnboardingImportProcessor) PreProcess(
    ctx context.Context,
    job *importDomain.ImportJob,
) error {
    p.logger.Info("Starting lease onboarding import",
        "job_id", job.ID,
        "total_rows", job.TotalRecords)
    return nil
}

func (p *LeaseOnboardingImportProcessor) PostProcess(
    ctx context.Context,
    job *importDomain.ImportJob,
    results *importDomain.ImportResults,
) error {
    p.logger.Info("Lease onboarding import completed",
        "job_id", job.ID,
        "successful", results.SuccessfulRecords,
        "failed", results.FailedRecords)

    // Queue completion event
    return p.outboxStore.SaveEvent(ctx, nil, ImportJobCompletedEvent{
        JobID:      job.ID,
        TenantID:   job.TenantID,
        Successful: results.SuccessfulRecords,
        Failed:     results.FailedRecords,
        Duration:   job.GetDuration(),
    })
}

func (p *LeaseOnboardingImportProcessor) SupportsOperation(operation string) bool {
    return operation == "create" || operation == "upsert"
}
```

### 13.5 Register Processor in Bootstrap

```go
// File: cmd/api/bootstrap/modules/import.go (add to existing)

// Phase 3: Register Entity Processors
// ... existing processors ...

// NEW: Register Lease Onboarding processor
leaseOnboardingProcessor := processors.NewLeaseOnboardingImportProcessor(
    renterService,
    leaseService,
    unitService,
    outboxStore,
    logger,
)
processorRegistry.Register("lease_onboarding", leaseOnboardingProcessor)
```

### 13.6 Event Handlers Using Inbox Pattern

```go
// File: internal/modules/rental/application/handlers/lease_event_handlers.go

type LeaseCreatedEventHandler struct {
    inboxStore          *inbox.InboxStore
    notificationService NotificationService
    billingService      BillingService
    unitService         UnitService
    logger              domain.Logger
}

func (h *LeaseCreatedEventHandler) Handle(ctx context.Context, msg *nats.Msg) error {
    var event LeaseCreatedEvent
    if err := json.Unmarshal(msg.Data, &event); err != nil {
        return err
    }

    // Inbox pattern: idempotent processing
    return h.inboxStore.ProcessIdempotent(
        ctx,
        event.TenantID.String(),
        msg.Header.Get("Nats-Msg-Id"),   // Unique message ID
        "LeaseCreatedEventHandler",       // Handler name
        "rental.lease.created",           // Event type
        msg.Data,
        func(ctx context.Context) error {
            // 1. Send notifications (parallel)
            go h.notificationService.SendLeaseCreatedNotifications(ctx, event)

            // 2. Reserve unit if specified
            if event.UnitID != nil {
                if err := h.unitService.MarkReserved(ctx, *event.UnitID, event.LeaseID); err != nil {
                    h.logger.Warn("Failed to reserve unit", "unit_id", event.UnitID, "error", err)
                }
            }

            // 3. Prepare billing template
            if err := h.billingService.PrepareLeaseTemplate(ctx, event.LeaseID); err != nil {
                h.logger.Warn("Failed to prepare billing", "lease_id", event.LeaseID, "error", err)
            }

            return nil
        },
    )
}
```

### 13.7 Complete Flow with Existing Infrastructure

```
┌─────────────────────────────────────────────────────────────────────────┐
│                 COMPLETE ASYNC ONBOARDING FLOW                           │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  ┌─────────┐          ┌──────────────────┐         ┌─────────────────┐  │
│  │ Frontend│          │   API Server     │         │   PostgreSQL    │  │
│  └────┬────┘          └────────┬─────────┘         └────────┬────────┘  │
│       │                        │                            │            │
│       │ POST /imports/jobs     │                            │            │
│       │ (CSV file)             │                            │            │
│       │───────────────────────►│                            │            │
│       │                        │                            │            │
│       │                        │ BEGIN TRANSACTION          │            │
│       │                        │───────────────────────────►│            │
│       │                        │                            │            │
│       │                        │ INSERT import_jobs         │            │
│       │                        │───────────────────────────►│            │
│       │                        │                            │            │
│       │                        │ INSERT event_outbox        │            │
│       │                        │ (ImportJobCreatedEvent)    │            │
│       │                        │───────────────────────────►│            │
│       │                        │                            │            │
│       │                        │ COMMIT                     │            │
│       │                        │───────────────────────────►│            │
│       │                        │                            │            │
│       │◄──────────────────────│                            │            │
│       │ HTTP 202 + job_id      │                            │            │
│       │                        │                            │            │
│  (User continues working)      │                            │            │
│       │                        │                            │            │
│       │                        │   ┌──────────────────────┐ │            │
│       │                        │   │  OutboxListener      │ │            │
│       │                        │   │  (LISTEN/NOTIFY)     │ │            │
│       │                        │   └──────────┬───────────┘ │            │
│       │                        │              │             │            │
│       │                        │              │ pg_notify   │            │
│       │                        │              │◄────────────│            │
│       │                        │              │             │            │
│       │                        │              ▼             │            │
│       │                        │   ┌──────────────────────┐ │            │
│       │                        │   │  OutboxProcessor     │ │            │
│       │                        │   │  Fetch + Publish     │ │            │
│       │                        │   └──────────┬───────────┘ │            │
│       │                        │              │             │            │
│       │                        │              │ NATS Publish│            │
│       │                        │              ▼             │            │
│       │                        │   ┌──────────────────────┐ │            │
│       │                        │   │  NATS JetStream      │ │            │
│       │                        │   │  import.job.created  │ │            │
│       │                        │   └──────────┬───────────┘ │            │
│       │                        │              │             │            │
│       │                        │              │ Mark as     │            │
│       │                        │              │ published   │            │
│       │                        │              │────────────►│            │
│       │                        │              │             │            │
│       │                        │              ▼             │            │
│       │                        │   ┌──────────────────────┐ │            │
│       │                        │   │ImportJobEventHandler │ │            │
│       │                        │   │  (Background)        │ │            │
│       │                        │   └──────────┬───────────┘ │            │
│       │                        │              │             │            │
│       │                        │   ┌──────────▼───────────┐ │            │
│       │                        │   │ Inbox.ProcessIdempotent            │
│       │                        │   │ (check event_inbox)  │ │            │
│       │                        │   └──────────┬───────────┘ │            │
│       │                        │              │             │            │
│       │                        │   ┌──────────▼───────────┐ │            │
│       │                        │   │LeaseOnboardingProcessor            │
│       │                        │   │  - CreateRenter      │ │            │
│       │                        │   │  - CreateLease       │ │            │
│       │                        │   │  - Queue events      │ │            │
│       │                        │   └──────────┬───────────┘ │            │
│       │                        │              │             │            │
│       │     WebSocket update   │◄─────────────┘             │            │
│       │◄───────────────────────│                            │            │
│       │  {"status":"completed"}│                            │            │
│       │                        │                            │            │
└─────────────────────────────────────────────────────────────────────────┘
```

### 13.8 API Call Comparison

| Workflow | Synchronous Approach | Async Import Approach | Reduction |
|----------|---------------------|----------------------|-----------|
| **Single renter + lease** | 5-7 API calls | **1 API call** (CSV with 1 row) | 85% |
| **10 renters + leases** | 50-70 API calls | **1 API call** | 98% |
| **100 renters + leases** | 500-700 API calls | **1 API call** | 99%+ |
| **Bulk import 1000** | 5000-7000 API calls | **1 API call** | 99.9% |

### 13.9 Existing Infrastructure Benefits

| Feature | Existing Infrastructure | Benefit |
|---------|------------------------|---------|
| **Transactional Outbox** | `messaging.event_outbox` | No lost events on crash |
| **PostgreSQL LISTEN/NOTIFY** | `outbox_events_notify` trigger | <100ms event delivery |
| **Inbox Idempotency** | `messaging.event_inbox` | Exactly-once processing |
| **Job Progress Tracking** | `ImportJob.UpdateProgress()` | Real-time progress |
| **WebSocket Updates** | `RealtimeNotifier` | Live client notifications |
| **CSV Template System** | `ProcessorTemplate` | Self-documenting imports |
| **Error Reporting** | `ProcessResult.ProcessingErrors` | Detailed failure info |
| **Retry with Backoff** | `OutboxProcessor.MaxRetries` | Automatic recovery |

### 13.10 Domain Events (Using Outbox)

All domain events are saved to `messaging.event_outbox` in the same transaction as entity changes:

```go
// Renter events
type RenterCreatedEvent struct {
    EventBase
    RenterID    domain.ID `json:"renter_id"`
    TenantID    domain.ID `json:"tenant_id"`
    RenterType  string    `json:"renter_type"`
    Email       string    `json:"email"`
    DisplayName string    `json:"display_name"`
}

type RenterVerifiedEvent struct {
    EventBase
    RenterID   domain.ID   `json:"renter_id"`
    TenantID   domain.ID   `json:"tenant_id"`
    VerifiedBy domain.ID   `json:"verified_by"`
}

// Lease events
type LeaseCreatedEvent struct {
    EventBase
    LeaseID     domain.ID        `json:"lease_id"`
    TenantID    domain.ID        `json:"tenant_id"`
    PropertyID  domain.ID        `json:"property_id"`
    UnitID      *domain.ID       `json:"unit_id,omitempty"`
    Parties     []LeasePartyInfo `json:"parties"`
    MonthlyRent domain.Money     `json:"monthly_rent"`
    StartDate   time.Time        `json:"start_date"`
}

type LeaseActivatedEvent struct {
    EventBase
    LeaseID     domain.ID   `json:"lease_id"`
    TenantID    domain.ID   `json:"tenant_id"`
    UnitID      *domain.ID  `json:"unit_id,omitempty"`
    RenterIDs   []domain.ID `json:"renter_ids"`
    ActivatedAt time.Time   `json:"activated_at"`
}

// Unit events
type UnitOccupiedEvent struct {
    EventBase
    UnitID     domain.ID `json:"unit_id"`
    TenantID   domain.ID `json:"tenant_id"`
    LeaseID    domain.ID `json:"lease_id"`
    OccupiedAt time.Time `json:"occupied_at"`
}
```

### 13.11 CSV Template for Lease Onboarding

```csv
renter_type,first_name,last_name,company_name,email,phone,property_code,unit_number,monthly_rent,currency,security_deposit,start_date,end_date,auto_verify,send_invite,party_role
individual,John,Doe,,john@example.com,+2250701234567,PROP-001,A101,150000,XOF,300000,2025-01-01,2025-12-31,true,true,primary
individual,Jane,Doe,,jane@example.com,+2250701234568,PROP-001,A101,150000,XOF,300000,2025-01-01,2025-12-31,true,true,co_renter
company,,,"ACME Corp",contact@acme.com,+2250707654321,PROP-002,,500000,XOF,1000000,2025-02-01,2026-01-31,false,false,primary
```

### 13.12 Summary

| Question | Answer |
|----------|--------|
| **How to reduce API calls?** | Use existing `POST /api/v1/imports/jobs` with `entity_type: "lease_onboarding"` |
| **How are events published?** | Via existing transactional outbox pattern with PostgreSQL LISTEN/NOTIFY |
| **How is idempotency ensured?** | Via existing inbox pattern with `(message_id, handler_name)` unique constraint |
| **What's the latency?** | <100ms from commit to NATS publish (LISTEN/NOTIFY) |
| **How to track progress?** | Poll `GET /api/v1/imports/jobs/:id` or WebSocket subscription |
| **What's new?** | Only `LeaseOnboardingImportProcessor` + register in bootstrap |

### 13.13 Implementation Checklist

- [ ] Create `LeaseOnboardingImportProcessor` following existing processor pattern
- [ ] Register processor in `cmd/api/bootstrap/modules/import.go`
- [ ] Add domain events to `internal/modules/rental/domain/events.go`
- [ ] Create event handlers in `internal/modules/rental/application/handlers/`
- [ ] Subscribe handlers in bootstrap (NATS consumers)
- [ ] Add CSV template to frontend `src/assets/templates/`
- [ ] Update frontend import component to support new entity type

---

## 14. End-to-End UI Workflow: Owner to Lease

This section provides UI mockups showing the complete workflow from registering an owner to creating a lease, covering both **villa (single-unit)** and **multi-unit (apartment building)** scenarios. Each step shows the UI screen, API call, and domain events triggered.

### 14.1 Workflow Overview

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                    OWNER-TO-LEASE WORKFLOW COMPARISON                            │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  VILLA (Single-Unit)                    MULTI-UNIT (Apartment Building)          │
│  ─────────────────────                  ─────────────────────────────            │
│                                                                                  │
│  ┌─────────────────────┐                ┌─────────────────────┐                  │
│  │ 1. Register Owner   │                │ 1. Register Owner   │                  │
│  └──────────┬──────────┘                └──────────┬──────────┘                  │
│             │                                      │                             │
│             ▼                                      ▼                             │
│  ┌─────────────────────┐                ┌─────────────────────┐                  │
│  │ 2. Create Property  │                │ 2. Create Property  │                  │
│  │    (is_multi=false) │                │    (is_multi=true)  │                  │
│  └──────────┬──────────┘                └──────────┬──────────┘                  │
│             │                                      │                             │
│             │                                      ▼                             │
│             │                           ┌─────────────────────┐                  │
│             │                           │ 3. Add Units        │                  │
│             │                           │    (A101, A102...)  │                  │
│             │                           └──────────┬──────────┘                  │
│             │                                      │                             │
│             ▼                                      ▼                             │
│  ┌─────────────────────┐                ┌─────────────────────┐                  │
│  │ 3. Register Renter  │                │ 4. Register Renter  │                  │
│  └──────────┬──────────┘                └──────────┬──────────┘                  │
│             │                                      │                             │
│             ▼                                      ▼                             │
│  ┌─────────────────────┐                ┌─────────────────────┐                  │
│  │ 4. Create Lease     │                │ 5. Create Lease     │                  │
│  │    (property_id)    │                │    (unit_id)        │                  │
│  └──────────┬──────────┘                └──────────┬──────────┘                  │
│             │                                      │                             │
│             ▼                                      ▼                             │
│  ┌─────────────────────┐                ┌─────────────────────┐                  │
│  │ 5. Activate Lease   │                │ 6. Activate Lease   │                  │
│  └─────────────────────┘                └─────────────────────┘                  │
│                                                                                  │
│  Total Steps: 5                         Total Steps: 6                           │
│  API Calls: 5                           API Calls: 6+                            │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

### 14.2 Scenario A: Villa (Single-Unit Property)

#### Step 1: Register Owner

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  MAAGI Property Management                                    [User: Admin ▼]   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  ◄ Back to Owners                                                               │
│                                                                                  │
│  ┌───────────────────────────────────────────────────────────────────────────┐  │
│  │                       REGISTER NEW OWNER                                   │  │
│  ├───────────────────────────────────────────────────────────────────────────┤  │
│  │                                                                           │  │
│  │  Owner Type:  ● Individual  ○ Company  ○ Trust  ○ Partnership            │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────┐  ┌─────────────────────────────┐        │  │
│  │  │ First Name *                │  │ Last Name *                 │        │  │
│  │  │ [Marie                    ] │  │ [Dupont                   ] │        │  │
│  │  └─────────────────────────────┘  └─────────────────────────────┘        │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────┐  ┌─────────────────────────────┐        │  │
│  │  │ Email *                     │  │ Phone *                     │        │  │
│  │  │ [marie.dupont@gmail.com   ] │  │ [+225 07 01 23 45 67      ] │        │  │
│  │  └─────────────────────────────┘  └─────────────────────────────┘        │  │
│  │                                                                           │  │
│  │  ┌───────────────────────────────────────────────────────────────────┐   │  │
│  │  │ Address                                                            │   │  │
│  │  │ [Villa 123, Rue des Jardins, Cocody, Abidjan, Côte d'Ivoire     ] │   │  │
│  │  └───────────────────────────────────────────────────────────────────┘   │  │
│  │                                                                           │  │
│  │                                              [Cancel]  [Save Owner ►]    │  │
│  │                                                                           │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── API Call ────────────────────────────────────────────────────────────────────┐
│ POST /api/v1/owners                                                             │
│ Authorization: Bearer <jwt>                                                     │
│ Content-Type: application/json                                                  │
│                                                                                 │
│ {                                                                               │
│   "owner_type": "individual",                                                   │
│   "first_name": "Marie",                                                        │
│   "last_name": "Dupont",                                                        │
│   "email": "marie.dupont@gmail.com",                                            │
│   "phone": "+22507012345 67"                                                    │
│ }                                                                               │
│                                                                                 │
│ Response: 201 Created                                                           │
│ {                                                                               │
│   "success": true,                                                              │
│   "data": {                                                                     │
│     "id": "owner-uuid-1234",                                                    │
│     "owner_type": "individual",                                                 │
│     "first_name": "Marie",                                                      │
│     "last_name": "Dupont",                                                      │
│     "status": "pending_verification"                                            │
│   }                                                                             │
│ }                                                                               │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── Domain Events ───────────────────────────────────────────────────────────────┐
│                                                                                 │
│  Event: owner.created                                                           │
│  ─────────────────────                                                          │
│  {                                                                              │
│    "event_type": "owner.created",                                               │
│    "aggregate_type": "Owner",                                                   │
│    "aggregate_id": "owner-uuid-1234",                                           │
│    "tenant_id": "tenant-uuid",                                                  │
│    "payload": {                                                                 │
│      "owner_id": "owner-uuid-1234",                                             │
│      "owner_type": "individual",                                                │
│      "email": "marie.dupont@gmail.com"                                          │
│    }                                                                            │
│  }                                                                              │
│                                                                                 │
│  Handlers Triggered:                                                            │
│  ├─► NotificationHandler → Send welcome email                                   │
│  └─► AuditHandler → Log owner creation                                          │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

#### Step 2: Create Property (Villa)

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  MAAGI Property Management                                    [User: Admin ▼]   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  ◄ Back to Properties                                                           │
│                                                                                  │
│  ┌───────────────────────────────────────────────────────────────────────────┐  │
│  │                       CREATE NEW PROPERTY                                  │  │
│  ├───────────────────────────────────────────────────────────────────────────┤  │
│  │                                                                           │  │
│  │  Property Type:  ● Villa/House  ○ Apartment Building  ○ Commercial       │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐     │  │
│  │  │ Property Title *                                                 │     │  │
│  │  │ [Villa Palmier - Cocody                                        ] │     │  │
│  │  └─────────────────────────────────────────────────────────────────┘     │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────┐  ┌─────────────────────────────┐        │  │
│  │  │ Owner *                     │  │ Status                      │        │  │
│  │  │ [Marie Dupont          ▼]   │  │ [Available             ▼]   │        │  │
│  │  └─────────────────────────────┘  └─────────────────────────────┘        │  │
│  │                                                                           │  │
│  │  ─────────────────────── Address ────────────────────────────           │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────┐  ┌─────────────────────────────┐        │  │
│  │  │ Street *                    │  │ City *                      │        │  │
│  │  │ [Rue des Jardins, Villa 45] │  │ [Abidjan                  ] │        │  │
│  │  └─────────────────────────────┘  └─────────────────────────────┘        │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────┐  ┌─────────────────────────────┐        │  │
│  │  │ District                    │  │ Country *                   │        │  │
│  │  │ [Cocody                   ] │  │ [Côte d'Ivoire         ▼]   │        │  │
│  │  └─────────────────────────────┘  └─────────────────────────────┘        │  │
│  │                                                                           │  │
│  │  ─────────────────────── Details ────────────────────────────           │  │
│  │                                                                           │  │
│  │  ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────────┐         │  │
│  │  │ Bedrooms   │ │ Bathrooms  │ │ Area (m²)  │ │ Monthly Rent   │         │  │
│  │  │ [4       ] │ │ [3       ] │ │ [250     ] │ │ [500,000 XOF ] │         │  │
│  │  └────────────┘ └────────────┘ └────────────┘ └────────────────┘         │  │
│  │                                                                           │  │
│  │  ☐ This is a multi-unit property (apartment building, duplex, etc.)      │  │
│  │                                                                           │  │
│  │                                              [Cancel]  [Create Property]  │  │
│  │                                                                           │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── API Call ────────────────────────────────────────────────────────────────────┐
│ POST /api/v1/properties                                                         │
│ Authorization: Bearer <jwt>                                                     │
│                                                                                 │
│ {                                                                               │
│   "title": "Villa Palmier - Cocody",                                            │
│   "property_type": "villa",                                                     │
│   "owner_id": "owner-uuid-1234",                                                │
│   "is_multi_unit": false,                                                       │
│   "address": {                                                                  │
│     "street": "Rue des Jardins, Villa 45",                                      │
│     "city": "Abidjan",                                                          │
│     "district": "Cocody",                                                       │
│     "country": "CI"                                                             │
│   },                                                                            │
│   "bedrooms": 4,                                                                │
│   "bathrooms": 3,                                                               │
│   "total_area": 250,                                                            │
│   "market_rent": { "amount": 500000, "currency": "XOF" }                        │
│ }                                                                               │
│                                                                                 │
│ Response: 201 Created                                                           │
│ {                                                                               │
│   "success": true,                                                              │
│   "data": {                                                                     │
│     "id": "property-uuid-5678",                                                 │
│     "property_code": "VIL-COC-001",                                             │
│     "is_multi_unit": false,                                                     │
│     "status": "available"                                                       │
│   }                                                                             │
│ }                                                                               │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── Domain Events ───────────────────────────────────────────────────────────────┐
│                                                                                 │
│  Event: property.created                                                        │
│  ─────────────────────                                                          │
│  {                                                                              │
│    "event_type": "property.created",                                            │
│    "aggregate_type": "Property",                                                │
│    "aggregate_id": "property-uuid-5678",                                        │
│    "payload": {                                                                 │
│      "property_id": "property-uuid-5678",                                       │
│      "owner_id": "owner-uuid-1234",                                             │
│      "property_type": "villa",                                                  │
│      "is_multi_unit": false                                                     │
│    }                                                                            │
│  }                                                                              │
│                                                                                 │
│  Handlers Triggered:                                                            │
│  ├─► OwnerNotificationHandler → Notify owner of new property                    │
│  ├─► PropertyCodeHandler → Generate property code                               │
│  └─► SearchIndexHandler → Index for search                                      │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

#### Step 3: Register Renter

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  MAAGI Property Management                                    [User: Admin ▼]   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  ◄ Back to Renters                                                              │
│                                                                                  │
│  ┌───────────────────────────────────────────────────────────────────────────┐  │
│  │                       REGISTER NEW RENTER                                  │  │
│  ├───────────────────────────────────────────────────────────────────────────┤  │
│  │                                                                           │  │
│  │  Renter Type:  ● Individual  ○ Company  ○ Association  ○ Government      │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────┐  ┌─────────────────────────────┐        │  │
│  │  │ First Name *                │  │ Last Name *                 │        │  │
│  │  │ [Amadou                   ] │  │ [Koné                     ] │        │  │
│  │  └─────────────────────────────┘  └─────────────────────────────┘        │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────┐  ┌─────────────────────────────┐        │  │
│  │  │ Email                       │  │ Phone *                     │        │  │
│  │  │ [amadou.kone@email.com    ] │  │ [+225 07 89 12 34 56      ] │        │  │
│  │  └─────────────────────────────┘  └─────────────────────────────┘        │  │
│  │                                                                           │  │
│  │  ─────────────────────── Employment (Optional) ──────────────────────    │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────┐  ┌─────────────────────────────┐        │  │
│  │  │ Employer Name               │  │ Job Title                   │        │  │
│  │  │ [Orange Côte d'Ivoire     ] │  │ [Software Engineer        ] │        │  │
│  │  └─────────────────────────────┘  └─────────────────────────────┘        │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────┐                                         │  │
│  │  │ Monthly Income              │                                         │  │
│  │  │ [800,000 XOF              ] │                                         │  │
│  │  └─────────────────────────────┘                                         │  │
│  │                                                                           │  │
│  │  ☑ Auto-verify renter profile                                            │  │
│  │                                                                           │  │
│  │  ℹ️  Portal invitation will be sent when the lease is activated           │  │
│  │                                                                           │  │
│  │                                              [Cancel]  [Register Renter]  │  │
│  │                                                                           │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── API Call ────────────────────────────────────────────────────────────────────┐
│ POST /api/v1/rental/renters                                                            │
│ Authorization: Bearer <jwt>                                                     │
│                                                                                 │
│ {                                                                               │
│   "renter_type": "individual",                                                  │
│   "first_name": "Amadou",                                                       │
│   "last_name": "Koné",                                                          │
│   "email": "amadou.kone@email.com",                                             │
│   "phone": "+22507891234 56",                                                   │
│   "employment": {                                                               │
│     "employer_name": "Orange Côte d'Ivoire",                                    │
│     "job_title": "Software Engineer",                                           │
│     "monthly_income": { "amount": 800000, "currency": "XOF" }                   │
│   },                                                                            │
│   "auto_verify": true                                                           │
│ }                                                                               │
│                                                                                 │
│ Response: 201 Created                                                           │
│ {                                                                               │
│   "success": true,                                                              │
│   "data": {                                                                     │
│     "id": "renter-uuid-9012",                                                   │
│     "status": "verified"                                                        │
│   }                                                                             │
│ }                                                                               │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── Domain Events ───────────────────────────────────────────────────────────────┐
│                                                                                 │
│  Event 1: renter.created                                                        │
│  ─────────────────────                                                          │
│  {                                                                              │
│    "event_type": "renter.created",                                              │
│    "aggregate_id": "renter-uuid-9012",                                          │
│    "payload": { "renter_id": "...", "renter_type": "individual" }               │
│  }                                                                              │
│                                                                                 │
│  Event 2: renter.verified (if auto_verify=true)                                 │
│  ─────────────────────────                                                      │
│  {                                                                              │
│    "event_type": "renter.verified",                                             │
│    "aggregate_id": "renter-uuid-9012",                                          │
│    "payload": { "verification_method": "auto", "verified_by": "admin-uuid" }    │
│  }                                                                              │
│                                                                                 │
│  Note: Portal invitation is NOT sent at renter creation.                        │
│  It will be triggered when the lease is activated.                              │
│                                                                                 │
│  Handlers Triggered:                                                            │
│  ├─► NotificationHandler → Send verification confirmation                       │
│  └─► AuditHandler → Log renter creation                                         │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

#### Step 4: Create Lease (Villa - No Unit Selection)

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  MAAGI Property Management                                    [User: Admin ▼]   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  ◄ Back to Leases                                                               │
│                                                                                  │
│  ┌───────────────────────────────────────────────────────────────────────────┐  │
│  │                          CREATE NEW LEASE                                  │  │
│  ├───────────────────────────────────────────────────────────────────────────┤  │
│  │                                                                           │  │
│  │  ─────────────────────── Property Selection ─────────────────────────    │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐     │  │
│  │  │ Property *                                                       │     │  │
│  │  │ [Villa Palmier - Cocody (VIL-COC-001)                      ▼]   │     │  │
│  │  └─────────────────────────────────────────────────────────────────┘     │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐     │  │
│  │  │ ℹ️  Single-unit property - no unit selection required            │     │  │
│  │  │     4 bedrooms • 3 bathrooms • 250 m²                            │     │  │
│  │  └─────────────────────────────────────────────────────────────────┘     │  │
│  │                                                                           │  │
│  │  ─────────────────────── Renter Selection ───────────────────────────    │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐     │  │
│  │  │ Primary Renter *                                                 │     │  │
│  │  │ [Amadou Koné (amadou.kone@email.com)                       ▼]   │     │  │
│  │  └─────────────────────────────────────────────────────────────────┘     │  │
│  │                                                                           │  │
│  │  [+ Add Co-Renter]  [+ Add Guarantor]                                    │  │
│  │                                                                           │  │
│  │  ─────────────────────── Lease Terms ────────────────────────────────    │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────┐  ┌─────────────────────────────┐        │  │
│  │  │ Start Date *                │  │ End Date *                  │        │  │
│  │  │ [2025-02-01              📅] │  │ [2026-01-31              📅] │        │  │
│  │  └─────────────────────────────┘  └─────────────────────────────┘        │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────┐  ┌─────────────────────────────┐        │  │
│  │  │ Monthly Rent *              │  │ Security Deposit *          │        │  │
│  │  │ [500,000 XOF              ] │  │ [1,000,000 XOF            ] │        │  │
│  │  └─────────────────────────────┘  └─────────────────────────────┘        │  │
│  │                                                                           │  │
│  │  ☑ Create as draft (requires manual activation)                          │  │
│  │  ☐ Activate immediately upon creation                                    │  │
│  │                                                                           │  │
│  │                                              [Cancel]  [Create Lease]     │  │
│  │                                                                           │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── API Call ────────────────────────────────────────────────────────────────────┐
│ POST /api/v1/rental/leases                                                             │
│ Authorization: Bearer <jwt>                                                     │
│                                                                                 │
│ {                                                                               │
│   "property_id": "property-uuid-5678",                                          │
│   "unit_id": null,  ◄─── NULL for single-unit properties                        │
│   "parties": [                                                                  │
│     {                                                                           │
│       "renter_id": "renter-uuid-9012",                                          │
│       "role": "primary"                                                         │
│     }                                                                           │
│   ],                                                                            │
│   "start_date": "2025-02-01",                                                   │
│   "end_date": "2026-01-31",                                                     │
│   "monthly_rent": { "amount": 500000, "currency": "XOF" },                      │
│   "security_deposit": { "amount": 1000000, "currency": "XOF" },                 │
│   "status": "draft"                                                             │
│ }                                                                               │
│                                                                                 │
│ Response: 201 Created                                                           │
│ {                                                                               │
│   "success": true,                                                              │
│   "data": {                                                                     │
│     "id": "lease-uuid-3456",                                                    │
│     "lease_code": "LSE-2025-001",                                               │
│     "status": "draft",                                                          │
│     "property": { "id": "property-uuid-5678", "title": "Villa Palmier" }        │
│   }                                                                             │
│ }                                                                               │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── Domain Events ───────────────────────────────────────────────────────────────┐
│                                                                                 │
│  Event: lease.created                                                           │
│  ────────────────────                                                           │
│  {                                                                              │
│    "event_type": "lease.created",                                               │
│    "aggregate_type": "Lease",                                                   │
│    "aggregate_id": "lease-uuid-3456",                                           │
│    "payload": {                                                                 │
│      "lease_id": "lease-uuid-3456",                                             │
│      "property_id": "property-uuid-5678",                                       │
│      "unit_id": null,                                                           │
│      "renter_ids": ["renter-uuid-9012"],                                        │
│      "status": "draft",                                                         │
│      "monthly_rent": 500000,                                                    │
│      "currency": "XOF"                                                          │
│    }                                                                            │
│  }                                                                              │
│                                                                                 │
│  Handlers Triggered:                                                            │
│  ├─► DocumentGenerationHandler → Generate draft lease document                  │
│  ├─► NotificationHandler → Notify owner of pending lease                        │
│  └─► AuditHandler → Log lease creation                                          │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

#### Step 5: Activate Lease

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  MAAGI Property Management                                    [User: Admin ▼]   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  ◄ Back to Leases                                                               │
│                                                                                  │
│  ┌───────────────────────────────────────────────────────────────────────────┐  │
│  │  LEASE DETAILS                                            Status: DRAFT   │  │
│  ├───────────────────────────────────────────────────────────────────────────┤  │
│  │                                                                           │  │
│  │  Lease Code: LSE-2025-001                                                 │  │
│  │  Property: Villa Palmier - Cocody (VIL-COC-001)                           │  │
│  │  Owner: Marie Dupont                                                      │  │
│  │  Renter: Amadou Koné (Primary)                                            │  │
│  │                                                                           │  │
│  │  Period: Feb 1, 2025 → Jan 31, 2026 (12 months)                           │  │
│  │  Monthly Rent: 500,000 XOF                                                │  │
│  │  Security Deposit: 1,000,000 XOF                                          │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐     │  │
│  │  │ ⚠️  ACTIVATION CHECKLIST                                         │     │  │
│  │  │                                                                  │     │  │
│  │  │  ☑ Renter verified                                              │     │  │
│  │  │  ☑ Security deposit received                                    │     │  │
│  │  │  ☑ Lease document signed                                        │     │  │
│  │  │  ☑ Property available                                           │     │  │
│  │  │                                                                  │     │  │
│  │  │  All requirements met. Ready to activate.                       │     │  │
│  │  └─────────────────────────────────────────────────────────────────┘     │  │
│  │                                                                           │  │
│  │                        [Edit Lease]  [Cancel Lease]  [✓ Activate Lease]   │  │
│  │                                                                           │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── API Call ────────────────────────────────────────────────────────────────────┐
│ POST /api/v1/rental/leases/lease-uuid-3456/activate                                    │
│ Authorization: Bearer <jwt>                                                     │
│                                                                                 │
│ {                                                                               │
│   "activation_date": "2025-02-01",                                              │
│   "security_deposit_received": true,                                            │
│   "first_rent_due_date": "2025-02-05",                                          │
│   "send_portal_invite": true  ◄─── Send invite on activation                    │
│ }                                                                               │
│                                                                                 │
│ Response: 200 OK                                                                │
│ {                                                                               │
│   "success": true,                                                              │
│   "data": {                                                                     │
│     "id": "lease-uuid-3456",                                                    │
│     "status": "active",                                                         │
│     "activated_at": "2025-01-28T10:30:00Z",                                     │
│     "portal_invites_sent": true                                                 │
│   }                                                                             │
│ }                                                                               │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── Domain Events ───────────────────────────────────────────────────────────────┐
│                                                                                 │
│  Event 1: lease.activated                                                       │
│  ────────────────────────                                                       │
│  {                                                                              │
│    "event_type": "lease.activated",                                             │
│    "aggregate_id": "lease-uuid-3456",                                           │
│    "payload": {                                                                 │
│      "lease_id": "lease-uuid-3456",                                             │
│      "property_id": "property-uuid-5678",                                       │
│      "activated_at": "2025-02-01T00:00:00Z"                                     │
│    }                                                                            │
│  }                                                                              │
│                                                                                 │
│  Event 2: property.status_changed (for single-unit)                             │
│  ──────────────────────────────────                                             │
│  {                                                                              │
│    "event_type": "property.status_changed",                                     │
│    "aggregate_id": "property-uuid-5678",                                        │
│    "payload": {                                                                 │
│      "property_id": "property-uuid-5678",                                       │
│      "previous_status": "available",                                            │
│      "new_status": "rented",                                                    │
│      "lease_id": "lease-uuid-3456"                                              │
│    }                                                                            │
│  }                                                                              │
│                                                                                 │
│  Event 3: renter.portal_invite_sent (for each renter, if send_portal_invite)    │
│  ────────────────────────────────────────────────────────────────────────────   │
│  {                                                                              │
│    "event_type": "renter.portal_invite_sent",                                   │
│    "aggregate_id": "renter-uuid-9012",                                          │
│    "payload": {                                                                 │
│      "renter_id": "renter-uuid-9012",                                           │
│      "lease_id": "lease-uuid-3456",                                             │
│      "email": "amadou.kone@email.com",                                          │
│      "invite_token": "..."                                                      │
│    }                                                                            │
│  }                                                                              │
│                                                                                 │
│  Handlers Triggered:                                                            │
│  ├─► RentScheduleHandler → Generate rent payment schedule                       │
│  ├─► PropertyStatusHandler → Mark property as rented                            │
│  ├─► NotificationHandler → Notify owner + renter of activation                  │
│  ├─► PortalInviteHandler → Send portal invitation emails to renters             │
│  ├─► UserProvisioningHandler → Create portal user accounts                      │
│  ├─► DocumentHandler → Generate final lease + move-in docs                      │
│  └─► LedgerHandler → Open rent ledger for tenant                                │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

### 14.3 Scenario B: Multi-Unit Property (Apartment Building)

#### Step 1-2: Register Owner + Create Property (Same as Villa)

The owner registration is identical. Property creation differs with `is_multi_unit: true`.

```
┌─── API Call (Property Creation - Multi-Unit) ───────────────────────────────────┐
│ POST /api/v1/properties                                                         │
│                                                                                 │
│ {                                                                               │
│   "title": "Résidence Les Palmiers",                                            │
│   "property_type": "apartment",                                                 │
│   "owner_id": "owner-uuid-1234",                                                │
│   "is_multi_unit": true,  ◄─── Multi-unit flag                                  │
│   "ownership_model": "single_owner",  ◄─── All units owned by same person       │
│   "address": {                                                                  │
│     "street": "Avenue Houphouët-Boigny, Immeuble A",                            │
│     "city": "Abidjan",                                                          │
│     "district": "Plateau",                                                      │
│     "country": "CI"                                                             │
│   }                                                                             │
│ }                                                                               │
│                                                                                 │
│ Response: 201 Created                                                           │
│ {                                                                               │
│   "success": true,                                                              │
│   "data": {                                                                     │
│     "id": "property-uuid-7890",                                                 │
│     "property_code": "APT-PLT-001",                                             │
│     "is_multi_unit": true,                                                      │
│     "total_units": 0  ◄─── No units yet                                         │
│   }                                                                             │
│ }                                                                               │
└─────────────────────────────────────────────────────────────────────────────────┘
```

#### Step 3: Add Units to Property

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  MAAGI Property Management                                    [User: Admin ▼]   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  Property: Résidence Les Palmiers (APT-PLT-001)                                 │
│                                                                                  │
│  ┌───────────────────────────────────────────────────────────────────────────┐  │
│  │                            MANAGE UNITS                                    │  │
│  ├───────────────────────────────────────────────────────────────────────────┤  │
│  │                                                                           │  │
│  │  Units (3 total)                                              [+ Add Unit]│  │
│  │                                                                           │  │
│  │  ┌───────────────────────────────────────────────────────────────────┐   │  │
│  │  │ Unit    │ Type      │ Floor │ Beds │ Baths │ Area   │ Status     │   │  │
│  │  ├─────────┼───────────┼───────┼──────┼───────┼────────┼────────────┤   │  │
│  │  │ A101    │ Apartment │ 1     │ 2    │ 1     │ 75 m²  │ Available  │   │  │
│  │  │ A102    │ Apartment │ 1     │ 3    │ 2     │ 95 m²  │ Available  │   │  │
│  │  │ A201    │ Penthouse │ 2     │ 4    │ 3     │ 150 m² │ Available  │   │  │
│  │  └───────────────────────────────────────────────────────────────────┘   │  │
│  │                                                                           │  │
│  │  ─────────────────────── Add New Unit ───────────────────────────────    │  │
│  │                                                                           │  │
│  │  ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────────────┐     │  │
│  │  │ Unit # *   │ │ Type *     │ │ Floor      │ │ Status             │     │  │
│  │  │ [A202    ] │ │ [Apt   ▼]  │ │ [2       ] │ │ [Available     ▼]  │     │  │
│  │  └────────────┘ └────────────┘ └────────────┘ └────────────────────┘     │  │
│  │                                                                           │  │
│  │  ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────────────┐     │  │
│  │  │ Bedrooms   │ │ Bathrooms  │ │ Area (m²)  │ │ Market Rent        │     │  │
│  │  │ [2       ] │ │ [1       ] │ │ [80      ] │ │ [250,000 XOF     ] │     │  │
│  │  └────────────┘ └────────────┘ └────────────┘ └────────────────────┘     │  │
│  │                                                                           │  │
│  │                                                          [Add Unit ►]    │  │
│  │                                                                           │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── API Call (Bulk Create Units) ────────────────────────────────────────────────┐
│ POST /api/v1/properties/property-uuid-7890/units                                │
│ Authorization: Bearer <jwt>                                                     │
│                                                                                 │
│ {                                                                               │
│   "units": [  ◄─── Array of units for bulk creation                             │
│     {                                                                           │
│       "unit_number": "A201",                                                    │
│       "unit_type": "penthouse",                                                 │
│       "floor_number": 2,                                                        │
│       "bedrooms": 4,                                                            │
│       "bathrooms": 3,                                                           │
│       "total_area": 150,                                                        │
│       "status": "available",                                                    │
│       "market_rent": { "amount": 450000, "currency": "XOF" }                    │
│     },                                                                          │
│     {                                                                           │
│       "unit_number": "A202",                                                    │
│       "unit_type": "apartment",                                                 │
│       "floor_number": 2,                                                        │
│       "bedrooms": 2,                                                            │
│       "bathrooms": 1,                                                           │
│       "total_area": 80,                                                         │
│       "status": "available",                                                    │
│       "market_rent": { "amount": 250000, "currency": "XOF" }                    │
│     }                                                                           │
│   ]                                                                             │
│ }                                                                               │
│                                                                                 │
│ Response: 201 Created                                                           │
│ {                                                                               │
│   "success": true,                                                              │
│   "data": {                                                                     │
│     "created_count": 2,                                                         │
│     "units": [                                                                  │
│       { "id": "unit-uuid-1111", "unit_number": "A201", "status": "available" }, │
│       { "id": "unit-uuid-2222", "unit_number": "A202", "status": "available" }  │
│     ]                                                                           │
│   }                                                                             │
│ }                                                                               │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── Domain Events ───────────────────────────────────────────────────────────────┐
│                                                                                 │
│  Event: unit.created (emitted for EACH unit in the batch)                       │
│  ───────────────────                                                            │
│  {                                                                              │
│    "event_type": "unit.created",                                                │
│    "aggregate_type": "Unit",                                                    │
│    "aggregate_id": "unit-uuid-1111",                                            │
│    "payload": {                                                                 │
│      "unit_id": "unit-uuid-1111",                                               │
│      "property_id": "property-uuid-7890",                                       │
│      "unit_number": "A201",                                                     │
│      "unit_type": "penthouse"                                                   │
│    }                                                                            │
│  }                                                                              │
│                                                                                 │
│  (Repeated for each unit: A201, A202, etc.)                                     │
│                                                                                 │
│  Handlers Triggered (per unit):                                                 │
│  ├─► PropertyStatsHandler → Update property.total_units counter                 │
│  ├─► SearchIndexHandler → Index unit for search                                 │
│  └─► AuditHandler → Log unit creation                                           │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

#### Step 4: Register Renter (Same as Villa)

Identical to the villa workflow.

#### Step 5: Create Lease (Multi-Unit - Unit Selection Required)

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  MAAGI Property Management                                    [User: Admin ▼]   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  ◄ Back to Leases                                                               │
│                                                                                  │
│  ┌───────────────────────────────────────────────────────────────────────────┐  │
│  │                          CREATE NEW LEASE                                  │  │
│  ├───────────────────────────────────────────────────────────────────────────┤  │
│  │                                                                           │  │
│  │  ─────────────────────── Property & Unit Selection ──────────────────    │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐     │  │
│  │  │ Property *                                                       │     │  │
│  │  │ [Résidence Les Palmiers (APT-PLT-001)                      ▼]   │     │  │
│  │  └─────────────────────────────────────────────────────────────────┘     │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐     │  │
│  │  │ Unit * (Required for multi-unit properties)                      │     │  │
│  │  │ ┌───────────────────────────────────────────────────────────┐   │     │  │
│  │  │ │  ○ A101 - 2 bed/1 bath - 75m² - Available - 200,000 XOF   │   │     │  │
│  │  │ │  ● A102 - 3 bed/2 bath - 95m² - Available - 280,000 XOF  ◄│   │     │  │
│  │  │ │  ○ A201 - 4 bed/3 bath - 150m² - Available - 450,000 XOF  │   │     │  │
│  │  │ │  ○ A202 - 2 bed/1 bath - 80m² - Available - 250,000 XOF   │   │     │  │
│  │  │ └───────────────────────────────────────────────────────────┘   │     │  │
│  │  └─────────────────────────────────────────────────────────────────┘     │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐     │  │
│  │  │ ℹ️  Selected: Unit A102                                          │     │  │
│  │  │     3 bedrooms • 2 bathrooms • 95 m² • Floor 1                   │     │  │
│  │  │     Market rent: 280,000 XOF/month                               │     │  │
│  │  └─────────────────────────────────────────────────────────────────┘     │  │
│  │                                                                           │  │
│  │  ─────────────────────── Renter Selection ───────────────────────────    │  │
│  │  (Same as villa workflow)                                                 │  │
│  │                                                                           │  │
│  │  ─────────────────────── Lease Terms ────────────────────────────────    │  │
│  │                                                                           │  │
│  │  ┌─────────────────────────────┐  ┌─────────────────────────────┐        │  │
│  │  │ Monthly Rent *              │  │ Security Deposit *          │        │  │
│  │  │ [280,000 XOF              ] │  │ [560,000 XOF              ] │        │  │
│  │  └─────────────────────────────┘  └─────────────────────────────┘        │  │
│  │                         ▲                                                 │  │
│  │                         └── Pre-filled from unit's market rent           │  │
│  │                                                                           │  │
│  │                                              [Cancel]  [Create Lease]     │  │
│  │                                                                           │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── API Call ────────────────────────────────────────────────────────────────────┐
│ POST /api/v1/rental/leases                                                             │
│ Authorization: Bearer <jwt>                                                     │
│                                                                                 │
│ {                                                                               │
│   "property_id": "property-uuid-7890",                                          │
│   "unit_id": "unit-uuid-a102",  ◄─── REQUIRED for multi-unit                    │
│   "parties": [                                                                  │
│     {                                                                           │
│       "renter_id": "renter-uuid-9012",                                          │
│       "role": "primary"                                                         │
│     }                                                                           │
│   ],                                                                            │
│   "start_date": "2025-02-01",                                                   │
│   "end_date": "2026-01-31",                                                     │
│   "monthly_rent": { "amount": 280000, "currency": "XOF" },                      │
│   "security_deposit": { "amount": 560000, "currency": "XOF" },                  │
│   "status": "draft"                                                             │
│ }                                                                               │
│                                                                                 │
│ Response: 201 Created                                                           │
│ {                                                                               │
│   "success": true,                                                              │
│   "data": {                                                                     │
│     "id": "lease-uuid-7890",                                                    │
│     "lease_code": "LSE-2025-002",                                               │
│     "status": "draft",                                                          │
│     "property": { "id": "property-uuid-7890", "title": "Résidence Les Palmiers" },
│     "unit": { "id": "unit-uuid-a102", "unit_number": "A102" }                   │
│   }                                                                             │
│ }                                                                               │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── Domain Events ───────────────────────────────────────────────────────────────┐
│                                                                                 │
│  Event: lease.created                                                           │
│  ────────────────────                                                           │
│  {                                                                              │
│    "event_type": "lease.created",                                               │
│    "aggregate_id": "lease-uuid-7890",                                           │
│    "payload": {                                                                 │
│      "lease_id": "lease-uuid-7890",                                             │
│      "property_id": "property-uuid-7890",                                       │
│      "unit_id": "unit-uuid-a102",  ◄─── Unit reference included                 │
│      "renter_ids": ["renter-uuid-9012"],                                        │
│      "status": "draft"                                                          │
│    }                                                                            │
│  }                                                                              │
│                                                                                 │
│  Event: unit.reserved (status change to prevent double-booking)                 │
│  ───────────────────                                                            │
│  {                                                                              │
│    "event_type": "unit.status_changed",                                         │
│    "aggregate_id": "unit-uuid-a102",                                            │
│    "payload": {                                                                 │
│      "previous_status": "available",                                            │
│      "new_status": "reserved",                                                  │
│      "lease_id": "lease-uuid-7890"                                              │
│    }                                                                            │
│  }                                                                              │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

#### Step 6: Activate Lease (Multi-Unit)

```
┌─── API Call ────────────────────────────────────────────────────────────────────┐
│ POST /api/v1/rental/leases/lease-uuid-7890/activate                                    │
│ Authorization: Bearer <jwt>                                                     │
│                                                                                 │
│ {                                                                               │
│   "activation_date": "2025-02-01",                                              │
│   "security_deposit_received": true                                             │
│ }                                                                               │
│                                                                                 │
│ Response: 200 OK                                                                │
│ { "success": true, "data": { "id": "lease-uuid-7890", "status": "active" } }    │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── Domain Events ───────────────────────────────────────────────────────────────┐
│                                                                                 │
│  Event 1: lease.activated                                                       │
│  ────────────────────────                                                       │
│  { "event_type": "lease.activated", "aggregate_id": "lease-uuid-7890", ... }    │
│                                                                                 │
│  Event 2: unit.occupied (instead of property.status_changed)                    │
│  ────────────────────────                                                       │
│  {                                                                              │
│    "event_type": "unit.status_changed",                                         │
│    "aggregate_id": "unit-uuid-a102",                                            │
│    "payload": {                                                                 │
│      "previous_status": "reserved",                                             │
│      "new_status": "rented",  ◄─── Unit status, not property                    │
│      "lease_id": "lease-uuid-7890"                                              │
│    }                                                                            │
│  }                                                                              │
│                                                                                 │
│  Handlers Triggered:                                                            │
│  ├─► RentScheduleHandler → Generate rent schedule                               │
│  ├─► UnitStatusHandler → Mark unit A102 as rented                               │
│  ├─► PropertyOccupancyHandler → Update property occupancy stats                 │
│  ├─► NotificationHandler → Notify owner + renter                                │
│  └─► LedgerHandler → Open rent ledger                                           │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

### 14.4 Complete Event Flow Summary

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                    COMPLETE EVENT FLOW: OWNER TO ACTIVE LEASE                    │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  VILLA (Single-Unit)                                                            │
│  ─────────────────────                                                           │
│                                                                                  │
│  API: POST /owners                                                               │
│    └─► Event: owner.created                                                     │
│          └─► NotificationHandler, AuditHandler                                  │
│                                                                                  │
│  API: POST /properties                                                           │
│    └─► Event: property.created                                                  │
│          └─► PropertyCodeHandler, SearchIndexHandler                            │
│                                                                                  │
│  API: POST /rental/renters                                                      │
│    ├─► Event: renter.created                                                    │
│    └─► Event: renter.verified (if auto_verify)                                  │
│          └─► NotificationHandler, AuditHandler                                  │
│                                                                                  │
│  API: POST /rental/leases                                                       │
│    └─► Event: lease.created                                                     │
│          └─► DocumentGenerationHandler, NotificationHandler                     │
│                                                                                  │
│  API: POST /rental/leases/:id/activate                                          │
│    ├─► Event: lease.activated                                                   │
│    ├─► Event: property.status_changed (available → rented)                      │
│    └─► Event: renter.portal_invite_sent (for each renter, if send_portal_invite)│
│          └─► RentScheduleHandler, LedgerHandler, PortalInviteHandler            │
│                                                                                  │
│  Total Events: 5-7                                                              │
│                                                                                  │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  MULTI-UNIT (Apartment)                                                         │
│  ───────────────────────                                                         │
│                                                                                  │
│  API: POST /owners                                                               │
│    └─► Event: owner.created                                                     │
│                                                                                  │
│  API: POST /properties (is_multi_unit=true)                                      │
│    └─► Event: property.created                                                  │
│                                                                                  │
│  API: POST /properties/:id/units (bulk - array of units)                        │
│    └─► Event: unit.created (×N for each unit)                                   │
│          └─► PropertyStatsHandler → update total_units                          │
│                                                                                  │
│  API: POST /rental/renters                                                      │
│    ├─► Event: renter.created                                                    │
│    └─► Event: renter.verified (if auto_verify)                                  │
│                                                                                  │
│  API: POST /rental/leases (with unit_id)                                        │
│    ├─► Event: lease.created                                                     │
│    └─► Event: unit.status_changed (available → reserved)                        │
│                                                                                  │
│  API: POST /rental/leases/:id/activate                                          │
│    ├─► Event: lease.activated                                                   │
│    ├─► Event: unit.status_changed (reserved → rented)                           │
│    └─► Event: renter.portal_invite_sent (for each renter, if send_portal_invite)│
│          └─► PropertyOccupancyHandler, PortalInviteHandler                      │
│                                                                                  │
│  Total Events: 6-8 + (N × unit.created)                                        │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

## 15. Bulk Import Workflows

This section details how bulk imports work for each entity type: **Owners**, **Properties**, **Units**, **Renters**, and **Leases**. Each section shows the CSV template, API calls, and domain events.

### 15.1 Bulk Import Overview

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                          BULK IMPORT ARCHITECTURE                                │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  ┌─────────────────────────────────────────────────────────────────────────┐    │
│  │                         AVAILABLE IMPORT TYPES                           │    │
│  ├───────────────┬────────────────────────────────────────────────────────┤    │
│  │ Entity Type   │ Description                                             │    │
│  ├───────────────┼────────────────────────────────────────────────────────┤    │
│  │ owner         │ Property owners (individuals, companies, trusts)        │    │
│  │ property      │ Single-unit properties (villas, houses)                 │    │
│  │ property_with_units │ Multi-unit properties with units (apartments)     │    │
│  │ renter        │ Renter profiles (individuals, companies)                │    │
│  │ lease         │ Lease agreements (links property/unit to renter)        │    │
│  │ lease_onboarding │ Combined renter + lease creation (proposed)          │    │
│  └───────────────┴────────────────────────────────────────────────────────┘    │
│                                                                                  │
│  ┌─────────────────────────────────────────────────────────────────────────┐    │
│  │                         RECOMMENDED IMPORT ORDER                          │    │
│  └─────────────────────────────────────────────────────────────────────────┘    │
│                                                                                  │
│      ┌─────────┐     ┌─────────────┐     ┌─────────┐     ┌─────────┐           │
│      │ Owners  │────►│ Properties  │────►│ Renters │────►│ Leases  │           │
│      └─────────┘     └──────┬──────┘     └─────────┘     └─────────┘           │
│                             │                                                   │
│                             ▼                                                   │
│                      ┌─────────────┐                                           │
│                      │    Units    │                                           │
│                      │ (if multi)  │                                           │
│                      └─────────────┘                                           │
│                                                                                  │
│  OR use combined import:                                                        │
│                                                                                  │
│      ┌─────────┐     ┌─────────────────────┐     ┌──────────────────┐          │
│      │ Owners  │────►│ property_with_units │────►│ lease_onboarding │          │
│      └─────────┘     └─────────────────────┘     └──────────────────┘          │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

### 15.2 Owner Import

#### CSV Template

```csv
email,first_name,last_name,owner_type,company_name,phone,address,tax_id
marie.dupont@gmail.com,Marie,Dupont,individual,,+22507012345 67,"Villa 123, Cocody, Abidjan",
,Jean,Martin,individual,,+22507234567 89,"Apt 5, Plateau, Abidjan",
info@holdings-ci.com,,,company,Holdings CI SARL,+22521234567,"Tour A, Plateau",CI123456789
admin@properties.com,,,company,Abidjan Properties SA,+22520123456,"Immeuble B, Zone 4",CI987654321
```

**Key Points:**
- Email OR phone required (not both)
- If email is missing, synthetic email generated: `{hash}@noemail.maagi.io`
- `owner_type`: individual, company, trust, partnership, joint_tenancy

#### UI Screen

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  MAAGI Property Management                                    [User: Admin ▼]   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  Bulk Import > Owners                                                           │
│                                                                                  │
│  ┌───────────────────────────────────────────────────────────────────────────┐  │
│  │                         IMPORT OWNERS                                      │  │
│  ├───────────────────────────────────────────────────────────────────────────┤  │
│  │                                                                           │  │
│  │  Step 1: Download Template                                                │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐     │  │
│  │  │  📄 owners_template.csv                        [Download CSV]   │     │  │
│  │  └─────────────────────────────────────────────────────────────────┘     │  │
│  │                                                                           │  │
│  │  Step 2: Upload Completed File                                            │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐     │  │
│  │  │                                                                  │     │  │
│  │  │     ┌───────────────────────────────────────────┐               │     │  │
│  │  │     │  📁 Drag and drop CSV file here           │               │     │  │
│  │  │     │     or click to browse                    │               │     │  │
│  │  │     │                                           │               │     │  │
│  │  │     │  owners_import_jan2025.csv  ✓ Uploaded   │               │     │  │
│  │  │     │  4 rows detected                          │               │     │  │
│  │  │     └───────────────────────────────────────────┘               │     │  │
│  │  │                                                                  │     │  │
│  │  └─────────────────────────────────────────────────────────────────┘     │  │
│  │                                                                           │  │
│  │  Step 3: Configure Options                                                │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐     │  │
│  │  │  ☑ Skip duplicate records (match by email or phone)            │     │  │
│  │  │  ☑ Generate synthetic email for records without email          │     │  │
│  │  │  ☐ Send welcome email to new owners                            │     │  │
│  │  └─────────────────────────────────────────────────────────────────┘     │  │
│  │                                                                           │  │
│  │                                              [Cancel]  [Start Import ►]   │  │
│  │                                                                           │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

#### API & Events

```
┌─── API Call ────────────────────────────────────────────────────────────────────┐
│ POST /api/v1/imports/jobs                                                       │
│ Authorization: Bearer <jwt>                                                     │
│ Content-Type: multipart/form-data                                               │
│                                                                                 │
│ Form Data:                                                                      │
│   entity_type: "owner"                                                          │
│   file: owners_import_jan2025.csv                                               │
│   options: {"skip_duplicates": true, "generate_synthetic_email": true}          │
│                                                                                 │
│ Response: 202 Accepted                                                          │
│ {                                                                               │
│   "success": true,                                                              │
│   "data": {                                                                     │
│     "job_id": "import-job-uuid-1111",                                           │
│     "entity_type": "owner",                                                     │
│     "status": "pending",                                                        │
│     "total_rows": 4,                                                            │
│     "polling_url": "/api/v1/imports/jobs/import-job-uuid-1111"                  │
│   }                                                                             │
│ }                                                                               │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── Events Generated (Per Record) ───────────────────────────────────────────────┐
│                                                                                 │
│  For each CSV row:                                                              │
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │ Event: owner.created                                                    │   │
│  │ {                                                                       │   │
│  │   "event_type": "owner.created",                                        │   │
│  │   "aggregate_type": "Owner",                                            │   │
│  │   "aggregate_id": "owner-uuid-xxxx",                                    │   │
│  │   "payload": {                                                          │   │
│  │     "owner_id": "owner-uuid-xxxx",                                      │   │
│  │     "owner_type": "individual",                                         │   │
│  │     "email": "marie.dupont@gmail.com",                                  │   │
│  │     "email_is_synthetic": false,                                        │   │
│  │     "source": "bulk_import",                                            │   │
│  │     "import_job_id": "import-job-uuid-1111"                             │   │
│  │   }                                                                     │   │
│  │ }                                                                       │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                                                                 │
│  If record has missing email (synthetic generated):                             │
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │ Event: owner.created                                                    │   │
│  │ {                                                                       │   │
│  │   "payload": {                                                          │   │
│  │     "email": "a1b2c3d4@noemail.maagi.io",  ◄─── Synthetic               │   │
│  │     "email_is_synthetic": true,                                         │   │
│  │     "original_phone": "+22507234567 89"                                 │   │
│  │   }                                                                     │   │
│  │ }                                                                       │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                                                                 │
│  After job completion:                                                          │
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │ Event: import.job_completed                                             │   │
│  │ {                                                                       │   │
│  │   "event_type": "import.job_completed",                                 │   │
│  │   "payload": {                                                          │   │
│  │     "job_id": "import-job-uuid-1111",                                   │   │
│  │     "entity_type": "owner",                                             │   │
│  │     "total_processed": 4,                                               │   │
│  │     "successful": 3,                                                    │   │
│  │     "failed": 0,                                                        │   │
│  │     "skipped": 1  ◄─── Duplicate                                        │   │
│  │   }                                                                     │   │
│  │ }                                                                       │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

### 15.3 Property Import (Single-Unit)

#### CSV Template

```csv
title,property_type,owner_email,street,city,district,country,bedrooms,bathrooms,total_area,market_rent,currency
Villa Palmier,villa,marie.dupont@gmail.com,"Rue des Jardins 45",Abidjan,Cocody,CI,4,3,250,500000,XOF
Maison Blanche,house,jean.martin@email.com,"Avenue du Port 12",Dakar,Plateau,SN,3,2,180,400000,XOF
Duplex Riviera,duplex,info@holdings-ci.com,"Bd de la Corniche",Abidjan,Riviera,CI,5,4,320,750000,XOF
```

**Key Points:**
- `owner_email` must match existing owner or owner_id can be used
- `property_type`: villa, house, duplex, townhouse
- Single-unit properties only (no units array)

#### API & Events

```
┌─── API Call ────────────────────────────────────────────────────────────────────┐
│ POST /api/v1/imports/jobs                                                       │
│ Content-Type: multipart/form-data                                               │
│                                                                                 │
│ Form Data:                                                                      │
│   entity_type: "property"                                                       │
│   file: properties_single_unit.csv                                              │
│                                                                                 │
│ Response: 202 Accepted                                                          │
│ { "data": { "job_id": "import-job-uuid-2222", "total_rows": 3 } }               │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── Events Per Record ───────────────────────────────────────────────────────────┐
│                                                                                 │
│  Event: property.created                                                        │
│  {                                                                              │
│    "event_type": "property.created",                                            │
│    "aggregate_id": "property-uuid-xxxx",                                        │
│    "payload": {                                                                 │
│      "property_id": "property-uuid-xxxx",                                       │
│      "property_code": "VIL-COC-001",                                            │
│      "owner_id": "owner-uuid-1234",                                             │
│      "property_type": "villa",                                                  │
│      "is_multi_unit": false,                                                    │
│      "source": "bulk_import"                                                    │
│    }                                                                            │
│  }                                                                              │
│                                                                                 │
│  Handlers: PropertyCodeHandler, SearchIndexHandler, OwnerNotificationHandler   │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

### 15.4 Property With Units Import (Multi-Unit)

#### CSV Template

```csv
property_title,property_type,owner_id,property_street,property_city,property_country,unit_number,unit_type,floor_number,bedrooms,bathrooms,total_area,market_rent_amount,unit_status
Résidence Les Palmiers,apartment,550e8400-e29b-41d4-a716-446655440000,"Avenue Houphouët-Boigny",Abidjan,CI,A101,apartment,1,2,1,75,200000,available
Résidence Les Palmiers,apartment,550e8400-e29b-41d4-a716-446655440000,"Avenue Houphouët-Boigny",Abidjan,CI,A102,apartment,1,3,2,95,280000,available
Résidence Les Palmiers,apartment,550e8400-e29b-41d4-a716-446655440000,"Avenue Houphouët-Boigny",Abidjan,CI,A201,penthouse,2,4,3,150,450000,available
Résidence Les Palmiers,apartment,550e8400-e29b-41d4-a716-446655440000,"Avenue Houphouët-Boigny",Abidjan,CI,A202,apartment,2,2,1,80,250000,rented
Immeuble Cocody,apartment,660e8400-e29b-41d4-a716-446655440001,"Rue des Fleurs 10",Abidjan,CI,B101,studio,1,0,1,35,120000,available
Immeuble Cocody,apartment,660e8400-e29b-41d4-a716-446655440001,"Rue des Fleurs 10",Abidjan,CI,B102,apartment,1,1,1,55,180000,available
```

**Key Points:**
- Each row = one unit
- Properties grouped by `property_title` + `property_street` + `property_city`
- First occurrence of property creates the property record
- Subsequent rows with same property add units

#### UI Screen

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  MAAGI Property Management                                    [User: Admin ▼]   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  Bulk Import > Multi-Unit Properties                                            │
│                                                                                  │
│  ┌───────────────────────────────────────────────────────────────────────────┐  │
│  │                     IMPORT MULTI-UNIT PROPERTIES                           │  │
│  ├───────────────────────────────────────────────────────────────────────────┤  │
│  │                                                                           │  │
│  │  ℹ️  This import type creates properties AND their units from a single     │  │
│  │      CSV file. Units are grouped by property title and address.           │  │
│  │                                                                           │  │
│  │  Step 1: Download Template                                                │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐     │  │
│  │  │  📄 property_with_units_template.csv           [Download CSV]   │     │  │
│  │  └─────────────────────────────────────────────────────────────────┘     │  │
│  │                                                                           │  │
│  │  Step 2: Upload File                                                      │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐     │  │
│  │  │  buildings_q1_2025.csv  ✓ Uploaded                              │     │  │
│  │  │  6 rows detected → 2 properties, 6 units                        │     │  │
│  │  └─────────────────────────────────────────────────────────────────┘     │  │
│  │                                                                           │  │
│  │  Preview:                                                                 │  │
│  │  ┌───────────────────────────────────────────────────────────────────┐   │  │
│  │  │ Property                    │ Units │ Owner                       │   │  │
│  │  ├─────────────────────────────┼───────┼─────────────────────────────┤   │  │
│  │  │ Résidence Les Palmiers      │ 4     │ Marie Dupont               │   │  │
│  │  │ Immeuble Cocody             │ 2     │ Holdings CI SARL           │   │  │
│  │  └───────────────────────────────────────────────────────────────────┘   │  │
│  │                                                                           │  │
│  │                                              [Cancel]  [Start Import ►]   │  │
│  │                                                                           │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

#### API & Events

```
┌─── API Call ────────────────────────────────────────────────────────────────────┐
│ POST /api/v1/imports/jobs                                                       │
│ Content-Type: multipart/form-data                                               │
│                                                                                 │
│ Form Data:                                                                      │
│   entity_type: "property_with_units"                                            │
│   file: buildings_q1_2025.csv                                                   │
│                                                                                 │
│ Response: 202 Accepted                                                          │
│ {                                                                               │
│   "data": {                                                                     │
│     "job_id": "import-job-uuid-3333",                                           │
│     "total_rows": 6,                                                            │
│     "estimated_properties": 2,                                                  │
│     "estimated_units": 6                                                        │
│   }                                                                             │
│ }                                                                               │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── Events Generated ────────────────────────────────────────────────────────────┐
│                                                                                 │
│  Processing order: Group by property, create property first, then units        │
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │ Event 1: property.created (Résidence Les Palmiers)                      │   │
│  │ {                                                                       │   │
│  │   "event_type": "property.created",                                     │   │
│  │   "aggregate_id": "property-uuid-aaaa",                                 │   │
│  │   "payload": {                                                          │   │
│  │     "property_id": "property-uuid-aaaa",                                │   │
│  │     "title": "Résidence Les Palmiers",                                  │   │
│  │     "is_multi_unit": true,                                              │   │
│  │     "ownership_model": "single_owner"                                   │   │
│  │   }                                                                     │   │
│  │ }                                                                       │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │ Event 2: unit.created (A101)                                            │   │
│  │ { "aggregate_id": "unit-uuid-1", "payload": { "unit_number": "A101" } } │   │
│  │                                                                         │   │
│  │ Event 3: unit.created (A102)                                            │   │
│  │ { "aggregate_id": "unit-uuid-2", "payload": { "unit_number": "A102" } } │   │
│  │                                                                         │   │
│  │ Event 4: unit.created (A201)                                            │   │
│  │ { "aggregate_id": "unit-uuid-3", "payload": { "unit_number": "A201" } } │   │
│  │                                                                         │   │
│  │ Event 5: unit.created (A202)                                            │   │
│  │ { "aggregate_id": "unit-uuid-4", "payload": { "unit_number": "A202" } } │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │ Event 6: property.created (Immeuble Cocody)                             │   │
│  │ ...                                                                     │   │
│  │                                                                         │   │
│  │ Event 7-8: unit.created (B101, B102)                                    │   │
│  │ ...                                                                     │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │ Event 9: import.job_completed                                           │   │
│  │ {                                                                       │   │
│  │   "payload": {                                                          │   │
│  │     "job_id": "import-job-uuid-3333",                                   │   │
│  │     "entity_type": "property_with_units",                               │   │
│  │     "properties_created": 2,                                            │   │
│  │     "units_created": 6,                                                 │   │
│  │     "total_rows_processed": 6                                           │   │
│  │   }                                                                     │   │
│  │ }                                                                       │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                                                                 │
│  Handlers:                                                                      │
│  ├─► PropertyCodeHandler → Generate property codes                              │
│  ├─► PropertyStatsHandler → Update total_units count after each unit           │
│  ├─► SearchIndexHandler → Index properties and units                            │
│  └─► OwnerNotificationHandler → Notify owners of new properties                 │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

### 15.5 Renter Import

#### CSV Template

```csv
renter_type,first_name,last_name,company_name,phone,email,id_type,id_number,employer_name,monthly_income
individual,Amadou,Koné,,+22507891234 56,amadou.kone@email.com,national_id,CI12345678,Orange CI,800000
individual,Fatou,Diallo,,+22507654321 00,fatou.diallo@email.com,passport,SN87654321,Sonatel,650000
company,,,ACME Consulting SARL,+22521234567,contact@acme-ci.com,,,ACME Consulting SARL,0
individual,Moussa,Traoré,,+22507111222 33,,,voter_card,ML11223344,Self-employed,400000
```

**Key Points:**
- Phone is always required
- Email is optional (common in West Africa)
- For companies: `company_name` required, `first_name`/`last_name` not needed
- Employment info optional but helps with screening

#### API & Events

```
┌─── API Call ────────────────────────────────────────────────────────────────────┐
│ POST /api/v1/imports/jobs                                                       │
│ Content-Type: multipart/form-data                                               │
│                                                                                 │
│ Form Data:                                                                      │
│   entity_type: "renter"                                                         │
│   file: renters_batch.csv                                                       │
│   options: {"auto_verify": false}                                               │
│                                                                                 │
│ Response: 202 Accepted                                                          │
│ { "data": { "job_id": "import-job-uuid-4444", "total_rows": 4 } }               │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── Events Per Record ───────────────────────────────────────────────────────────┐
│                                                                                 │
│  Event: renter.created                                                          │
│  {                                                                              │
│    "event_type": "renter.created",                                              │
│    "aggregate_id": "renter-uuid-xxxx",                                          │
│    "payload": {                                                                 │
│      "renter_id": "renter-uuid-xxxx",                                           │
│      "renter_type": "individual",                                               │
│      "phone": "+22507891234 56",                                                │
│      "has_email": true,                                                         │
│      "has_employment_info": true,                                               │
│      "source": "bulk_import"                                                    │
│    }                                                                            │
│  }                                                                              │
│                                                                                 │
│  If auto_verify=true:                                                           │
│  Event: renter.verified                                                         │
│  { "event_type": "renter.verified", "payload": { "method": "auto_import" } }    │
│                                                                                 │
│  Note: Portal invitation is NOT sent at renter import.                          │
│  It will be triggered when the lease is activated.                              │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

### 15.6 Lease Import

#### CSV Template

```csv
property_code,unit_number,renter_email,renter_phone,monthly_rent,security_deposit,currency,start_date,end_date,status
VIL-COC-001,,amadou.kone@email.com,,500000,1000000,XOF,2025-02-01,2026-01-31,active
APT-PLT-001,A101,fatou.diallo@email.com,,200000,400000,XOF,2025-01-15,2026-01-14,active
APT-PLT-001,A102,,+22507111222 33,280000,560000,XOF,2025-03-01,2026-02-28,draft
APT-PLT-001,A201,contact@acme-ci.com,,450000,900000,XOF,2025-02-15,2026-02-14,active
```

**Key Points:**
- `property_code` identifies property (or use `property_id`)
- `unit_number` required for multi-unit, empty for single-unit
- Renter lookup by `renter_email` OR `renter_phone`
- `status`: draft, active

#### UI Screen

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│  MAAGI Property Management                                    [User: Admin ▼]   │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  Bulk Import > Leases                                                           │
│                                                                                  │
│  ┌───────────────────────────────────────────────────────────────────────────┐  │
│  │                          IMPORT LEASES                                     │  │
│  ├───────────────────────────────────────────────────────────────────────────┤  │
│  │                                                                           │  │
│  │  ⚠️  Prerequisites:                                                        │  │
│  │     • Properties must already exist                                       │  │
│  │     • Units must already exist (for multi-unit properties)                │  │
│  │     • Renters must already exist (matched by email or phone)              │  │
│  │                                                                           │  │
│  │  Step 1: Download Template                                                │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐     │  │
│  │  │  📄 leases_template.csv                        [Download CSV]   │     │  │
│  │  └─────────────────────────────────────────────────────────────────┘     │  │
│  │                                                                           │  │
│  │  Step 2: Upload File                                                      │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐     │  │
│  │  │  leases_q1_2025.csv  ✓ Uploaded                                 │     │  │
│  │  │  4 rows detected                                                │     │  │
│  │  └─────────────────────────────────────────────────────────────────┘     │  │
│  │                                                                           │  │
│  │  Validation Results:                                                      │  │
│  │  ┌───────────────────────────────────────────────────────────────────┐   │  │
│  │  │ Row │ Property      │ Unit  │ Renter          │ Status          │   │  │
│  │  ├─────┼───────────────┼───────┼─────────────────┼─────────────────┤   │  │
│  │  │ 1   │ VIL-COC-001 ✓ │ -     │ amadou.kone ✓  │ Ready           │   │  │
│  │  │ 2   │ APT-PLT-001 ✓ │ A101 ✓│ fatou.diallo ✓ │ Ready           │   │  │
│  │  │ 3   │ APT-PLT-001 ✓ │ A102 ✓│ +22507111... ✓ │ Ready           │   │  │
│  │  │ 4   │ APT-PLT-001 ✓ │ A201 ✓│ contact@acme ✓ │ Ready           │   │  │
│  │  └───────────────────────────────────────────────────────────────────┘   │  │
│  │                                                                           │  │
│  │  Options:                                                                 │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐     │  │
│  │  │  ☑ Auto-activate leases with status="active"                   │     │  │
│  │  │  ☑ Update unit status to "rented" for active leases            │     │  │
│  │  │  ☑ Send portal invitation to renters (on activation)           │     │  │
│  │  │  ☐ Send notification to owners                                 │     │  │
│  │  └─────────────────────────────────────────────────────────────────┘     │  │
│  │                                                                           │  │
│  │                                              [Cancel]  [Start Import ►]   │  │
│  │                                                                           │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

#### API & Events

```
┌─── API Call ────────────────────────────────────────────────────────────────────┐
│ POST /api/v1/imports/jobs                                                       │
│ Content-Type: multipart/form-data                                               │
│                                                                                 │
│ Form Data:                                                                      │
│   entity_type: "lease"                                                          │
│   file: leases_q1_2025.csv                                                      │
│   options: {                                                                    │
│     "auto_activate": true,                                                      │
│     "update_unit_status": true,                                                 │
│     "send_portal_invite": true,  ◄─── Send invite when lease activates          │
│     "send_owner_notification": false                                            │
│   }                                                                             │
│                                                                                 │
│ Response: 202 Accepted                                                          │
│ { "data": { "job_id": "import-job-uuid-5555", "total_rows": 4 } }               │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── Events Per Record ───────────────────────────────────────────────────────────┐
│                                                                                 │
│  For each row, the processor:                                                   │
│  1. Resolves property by code                                                   │
│  2. Resolves unit by number (if multi-unit)                                     │
│  3. Resolves renter by email or phone                                           │
│  4. Creates lease with party                                                    │
│  5. Activates if status=active and auto_activate=true                           │
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │ Event 1: lease.created                                                  │   │
│  │ {                                                                       │   │
│  │   "event_type": "lease.created",                                        │   │
│  │   "aggregate_id": "lease-uuid-xxxx",                                    │   │
│  │   "payload": {                                                          │   │
│  │     "lease_id": "lease-uuid-xxxx",                                      │   │
│  │     "property_id": "property-uuid-5678",                                │   │
│  │     "unit_id": "unit-uuid-a101",  ◄─── Present for multi-unit           │   │
│  │     "renter_ids": ["renter-uuid-9012"],                                 │   │
│  │     "monthly_rent": 200000,                                             │   │
│  │     "status": "draft",                                                  │   │
│  │     "source": "bulk_import"                                             │   │
│  │   }                                                                     │   │
│  │ }                                                                       │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                                                                 │
│  If auto_activate=true and CSV status=active:                                   │
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │ Event 2: lease.activated                                                │   │
│  │ {                                                                       │   │
│  │   "event_type": "lease.activated",                                      │   │
│  │   "aggregate_id": "lease-uuid-xxxx",                                    │   │
│  │   "payload": {                                                          │   │
│  │     "lease_id": "lease-uuid-xxxx",                                      │   │
│  │     "activated_at": "2025-01-28T10:30:00Z"                              │   │
│  │   }                                                                     │   │
│  │ }                                                                       │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                                                                 │
│  If update_unit_status=true (for multi-unit):                                   │
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │ Event 3: unit.status_changed                                            │   │
│  │ {                                                                       │   │
│  │   "event_type": "unit.status_changed",                                  │   │
│  │   "aggregate_id": "unit-uuid-a101",                                     │   │
│  │   "payload": {                                                          │   │
│  │     "previous_status": "available",                                     │   │
│  │     "new_status": "rented",                                             │   │
│  │     "lease_id": "lease-uuid-xxxx"                                       │   │
│  │   }                                                                     │   │
│  │ }                                                                       │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                                                                 │
│  If send_portal_invite=true (on lease activation):                              │
│                                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────────┐   │
│  │ Event 4: renter.portal_invite_sent                                      │   │
│  │ {                                                                       │   │
│  │   "event_type": "renter.portal_invite_sent",                            │   │
│  │   "aggregate_id": "renter-uuid-9012",                                   │   │
│  │   "payload": {                                                          │   │
│  │     "renter_id": "renter-uuid-9012",                                    │   │
│  │     "lease_id": "lease-uuid-xxxx",                                      │   │
│  │     "email": "amadou.kone@email.com",                                   │   │
│  │     "invite_token": "..."                                               │   │
│  │   }                                                                     │   │
│  │ }                                                                       │   │
│  └─────────────────────────────────────────────────────────────────────────┘   │
│                                                                                 │
│  Handlers:                                                                      │
│  ├─► RentScheduleHandler → Generate payment schedule                            │
│  ├─► UnitStatusHandler → Update unit status (multi-unit)                        │
│  ├─► PropertyStatusHandler → Update property status (single-unit)               │
│  ├─► PortalInviteHandler → Send portal invitation to renters                    │
│  ├─► UserProvisioningHandler → Create portal user accounts                      │
│  ├─► LedgerHandler → Open rent ledger                                           │
│  └─► NotificationHandler → Notify owner (if enabled)                          │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

### 15.7 Lease Onboarding Import (Combined Renter + Lease)

This is the proposed combined import from Section 13 that creates both renter and lease in a single row.

#### CSV Template

```csv
renter_type,first_name,last_name,email,phone,property_code,unit_number,monthly_rent,security_deposit,currency,start_date,end_date,auto_verify,send_invite,party_role
individual,Kofi,Mensah,kofi.mensah@email.com,+233201234567,APT-PLT-001,A103,220000,440000,XOF,2025-03-01,2026-02-28,true,true,primary
individual,Ama,Asante,ama.asante@email.com,+233207654321,APT-PLT-001,A103,220000,440000,XOF,2025-03-01,2026-02-28,true,true,co_renter
individual,Kwame,Owusu,,+233209876543,VIL-RIV-002,,350000,700000,XOF,2025-04-01,2026-03-31,true,false,primary
company,,,contact@gh-corp.com,+233302123456,APT-COC-003,B201,400000,800000,XOF,2025-03-15,2026-03-14,true,true,primary
```

**Key Points:**
- Single CSV creates both renter and lease
- Multiple rows with same property+unit+dates = co-renters on same lease
- `party_role`: primary, co_renter, guarantor
- Reduces API calls from 5-7 to 1

#### API & Events

```
┌─── API Call ────────────────────────────────────────────────────────────────────┐
│ POST /api/v1/imports/jobs                                                       │
│ Content-Type: multipart/form-data                                               │
│                                                                                 │
│ Form Data:                                                                      │
│   entity_type: "lease_onboarding"  ◄─── New entity type                         │
│   file: onboarding_batch.csv                                                    │
│   options: {                                                                    │
│     "activate_on_import": true,                                                 │
│     "update_unit_status": true,                                                 │
│     "send_portal_invite": true  ◄─── Sent only when lease is activated          │
│   }                                                                             │
│                                                                                 │
│ Response: 202 Accepted                                                          │
│ {                                                                               │
│   "data": {                                                                     │
│     "job_id": "import-job-uuid-6666",                                           │
│     "total_rows": 4,                                                            │
│     "estimated_renters": 4,                                                     │
│     "estimated_leases": 3  ◄─── Rows 1-2 = same lease (co-renters)              │
│   }                                                                             │
│ }                                                                               │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── Processing Logic ────────────────────────────────────────────────────────────┐
│                                                                                 │
│  Row 1 (Kofi Mensah - APT-PLT-001, A103):                                       │
│    1. Create renter "Kofi Mensah"                                               │
│    2. Auto-verify (from CSV column)                                             │
│    3. Create lease for unit A103                                                │
│    4. Add Kofi as primary party                                                 │
│                                                                                 │
│  Row 2 (Ama Asante - APT-PLT-001, A103, same dates):                            │
│    1. Create renter "Ama Asante"                                                │
│    2. Auto-verify                                                               │
│    3. Find existing lease (same unit + dates) ◄─── Key logic                    │
│    4. Add Ama as co_renter party to existing lease                              │
│                                                                                 │
│  Row 3 (Kwame Owusu - VIL-RIV-002):                                             │
│    1. Create renter                                                             │
│    2. Create lease (single-unit, no unit_number)                                │
│    3. Add as primary                                                            │
│                                                                                 │
│  Row 4 (GH Corp - APT-COC-003, B201):                                           │
│    1. Create company renter                                                     │
│    2. Create lease                                                              │
│    3. Add as primary                                                            │
│                                                                                 │
│  Note: Portal invites are sent AFTER lease activation, not during creation.                                                            │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─── Events Generated ────────────────────────────────────────────────────────────┐
│                                                                                 │
│  Row 1 Events:                                                                  │
│  ├─► renter.created (Kofi)                                                      │
│  ├─► renter.verified                                                            │
│  ├─► lease.created (A103)                                                       │
│  └─► lease.party_added (Kofi as primary)                                        │
│                                                                                 │
│  Row 2 Events:                                                                  │
│  ├─► renter.created (Ama)                                                       │
│  ├─► renter.verified                                                            │
│  └─► lease.party_added (Ama as co_renter to existing lease)                     │
│                                                                                 │
│  Row 3 Events:                                                                  │
│  ├─► renter.created (Kwame)                                                     │
│  ├─► renter.verified                                                            │
│  ├─► lease.created (VIL-RIV-002)                                                │
│  └─► lease.party_added                                                          │
│                                                                                 │
│  Row 4 Events:                                                                  │
│  ├─► renter.created (GH Corp)                                                   │
│  ├─► renter.verified                                                            │
│  ├─► lease.created (B201)                                                       │
│  └─► lease.party_added                                                          │
│                                                                                 │
│  If activate_on_import=true:                                                    │
│  ├─► lease.activated (×3 leases)                                                │
│  └─► unit.status_changed (×3 units → rented)                                    │
│                                                                                 │
│  If send_portal_invite=true (triggered by lease.activated event):               │
│  └─► renter.portal_invite_sent (for each renter with email)                     │
│                                                                                 │
│  Final summary:                                                                 │
│  ├─► import.job_completed                                                       │
│  │   {                                                                          │
│  │     "renters_created": 4,                                                    │
│  │     "leases_created": 3,                                                     │
│  │     "parties_added": 4,                                                      │
│  │     "portal_invites_sent": 3  ◄─── Only renters with email                   │
│  │   }                                                                          │
│  └─► PortalInviteHandler processes invite emails via NATS                              │
│                                                                                 │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

### 15.8 Import Workflow Summary

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                    BULK IMPORT ENTITY COMPARISON                                 │
├───────────────────┬─────────────────────────────────────────────────────────────┤
│ Entity Type       │ Key Fields                        │ Events Per Row          │
├───────────────────┼───────────────────────────────────┼─────────────────────────┤
│ owner             │ email, phone, first_name,         │ 1 (owner.created)       │
│                   │ last_name, owner_type             │                         │
├───────────────────┼───────────────────────────────────┼─────────────────────────┤
│ property          │ title, property_type, owner_id,   │ 1 (property.created)    │
│                   │ address, bedrooms, bathrooms      │                         │
├───────────────────┼───────────────────────────────────┼─────────────────────────┤
│ property_with_    │ property_title, unit_number,      │ 1 property.created +    │
│ units             │ unit_type, floor, bedrooms        │ N unit.created          │
├───────────────────┼───────────────────────────────────┼─────────────────────────┤
│ renter            │ phone, email, first_name,         │ 1-3 (created, verified, │
│                   │ last_name, renter_type            │ invite_sent)            │
├───────────────────┼───────────────────────────────────┼─────────────────────────┤
│ lease             │ property_code, unit_number,       │ 2-3 (created, activated,│
│                   │ renter_email, monthly_rent        │ unit_status_changed)    │
├───────────────────┼───────────────────────────────────┼─────────────────────────┤
│ lease_onboarding  │ All renter + lease fields         │ 4-6 (renter.created,    │
│ (proposed)        │ in one row                        │ verified, lease.created,│
│                   │                                   │ party_added, activated) │
└───────────────────┴───────────────────────────────────┴─────────────────────────┘

┌─────────────────────────────────────────────────────────────────────────────────┐
│                    RECOMMENDED IMPORT SEQUENCES                                  │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  Option 1: Sequential (Traditional)                                             │
│  ───────────────────────────────────                                             │
│                                                                                  │
│    1. Import owners           → owner.created events                            │
│    2. Import properties       → property.created events                         │
│    3. Import units (if multi) → unit.created events                             │
│    4. Import renters          → renter.created events                           │
│    5. Import leases           → lease.created, activated events                 │
│                                                                                  │
│    Total: 5 import jobs, entities linked by email/phone/code lookups            │
│                                                                                  │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  Option 2: Combined (Recommended for new portfolios)                            │
│  ────────────────────────────────────────────────────                            │
│                                                                                  │
│    1. Import owners               → owner.created events                        │
│    2. Import property_with_units  → property.created + unit.created events      │
│    3. Import lease_onboarding     → renter + lease + party events               │
│                                                                                  │
│    Total: 3 import jobs, fewer lookups, atomic renter+lease creation            │
│                                                                                  │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  Import Progress Tracking                                                        │
│  ────────────────────────                                                        │
│                                                                                  │
│    Poll: GET /api/v1/imports/jobs/{job_id}                                       │
│                                                                                  │
│    Response:                                                                     │
│    {                                                                             │
│      "job_id": "import-job-uuid-xxxx",                                           │
│      "status": "processing",                                                     │
│      "progress": {                                                               │
│        "total_rows": 100,                                                        │
│        "processed": 45,                                                          │
│        "successful": 43,                                                         │
│        "failed": 2,                                                              │
│        "skipped": 0                                                              │
│      },                                                                          │
│      "errors": [                                                                 │
│        { "row": 12, "field": "email", "message": "Invalid email format" },       │
│        { "row": 38, "field": "property_code", "message": "Property not found" }  │
│      ]                                                                           │
│    }                                                                             │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘
```
