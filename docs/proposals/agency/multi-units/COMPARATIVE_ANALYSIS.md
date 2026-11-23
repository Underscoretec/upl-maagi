# Comparative Analysis: Proposal vs Current Implementation

This document provides a detailed comparison between the conceptual domain model proposed in `property_management_saas_domain_model_events_dashboards.md` and the actual implementation documented in `docs/design/core-entity-data-model.md`.

---

## Executive Summary

| Aspect | Proposal | Current Implementation | Gap Severity |
|--------|----------|----------------------|--------------|
| Lease-Renter Relationship | Many-to-Many via join table | One-to-One FK | **HIGH** |
| Lease Lifecycle | Draft → Attach Renters → Activate | Created with Renter | **MEDIUM** |
| Property Ownership | Nullable owner_id | Required owner_id | **LOW** |
| Multi-Tenancy | Not specified | Core architecture | **N/A** (impl. advantage) |
| Renter Data Model | Minimal (identity only) | Rich (financial, employment, verification) | **N/A** (impl. advantage) |
| Unit Data Model | Minimal | Rich (physical characteristics) | **N/A** (impl. advantage) |
| Co-Tenancy Support | Full (roles: primary, co-renter, guarantor) | None | **HIGH** |
| Dashboard Perspectives | Explicitly defined | Implicit via UI profiles | **LOW** |

---

## 1. Lease-Renter Relationship

### Proposal Model

```sql
leases (
  id UUID PRIMARY KEY,
  unit_id UUID,
  start_date DATE,
  end_date DATE,
  status TEXT  -- draft, pending, active, etc.
);

lease_renters (
  lease_id UUID,
  renter_id UUID,
  role TEXT,  -- 'primary', 'co_renter', 'guarantor'
  PRIMARY KEY (lease_id, renter_id)
);
```

**Key Characteristics:**
- Lease can exist without any renters (draft state)
- Multiple renters can be attached to a single lease
- Each renter has a role (primary, co-renter, guarantor)
- Supports corporate leases (company as renter)
- Supports replacements during lease term

### Current Implementation

```go
type Lease struct {
    PropertyID  domain.ID  // Required
    UnitID      *domain.ID // Optional
    RenterID    domain.ID  // Required - single renter
    LandlordID  domain.ID  // Required
    Status      LeaseStatus
    // ...
}
```

**Key Characteristics:**
- Lease requires a renter from creation
- Single renter per lease (1:1 relationship)
- No support for co-tenants or guarantors
- Replacements require new lease creation

### Gap Analysis

| Feature | Proposal | Current | Impact |
|---------|----------|---------|--------|
| Draft leases without renter | ✅ Yes | ❌ No | Medium - limits workflow flexibility |
| Multiple renters per lease | ✅ Yes | ❌ No | High - no co-tenancy |
| Renter roles (guarantor) | ✅ Yes | ❌ No | High - missing guarantor tracking |
| Corporate leases | ✅ Yes | ✅ Partial | Low - via renter_type='company' |
| Renter replacement | ✅ Yes | ❌ No | Medium - requires new lease |

### Pros/Cons

**Proposal Approach:**
| Pros | Cons |
|------|------|
| Flexible lease drafting | More complex data model |
| Full co-tenancy support | Additional join table |
| Supports guarantors | More validation logic needed |
| Allows renter replacements | Migration complexity |
| Better corporate lease handling | |

**Current Implementation:**
| Pros | Cons |
|------|------|
| Simpler data model | No co-tenancy support |
| Easier to understand | Cannot have draft leases |
| Fewer joins in queries | Renter replacement creates new lease |
| Already in production | Missing guarantor tracking |

### Recommendation

**Priority: HIGH**

Implement `lease_renters` join table to support:
1. Co-tenants with defined roles
2. Guarantors linked to leases
3. Draft lease workflow
4. Renter replacement without new lease

---

## 2. Lease Lifecycle

### Proposal Lifecycle

```
1. Create Lease (draft, no renters)
2. Create or identify renter(s)
3. Attach renters to lease (with roles)
4. Validate lease (at least one renter, unit available)
5. Activate lease
```

**Status Flow:**
```
draft → pending → active → {expired | terminated | renewed}
draft → cancelled
pending → cancelled
```

### Current Lifecycle

```
1. Create Lease with renter_id (must have renter)
2. Lease starts as draft
3. Sign lease
4. Activate lease
```

**Status Flow:**
```
draft → pending → active → {expired | terminated | renewed}
draft → cancelled
pending → cancelled
```

### Gap Analysis

| Phase | Proposal | Current | Gap |
|-------|----------|---------|-----|
| Creation | No renter required | Renter required | Yes |
| Renter attachment | Separate step | At creation | Yes |
| Validation | Explicit step | Implicit | Minor |
| Status transitions | Same | Same | None |

### Pros/Cons

**Proposal Approach:**
| Pros | Cons |
|------|------|
| Prepare lease before finding renter | Additional workflow steps |
| Attach multiple renters over time | More UI complexity |
| Clear separation of concerns | Training required |
| Better audit trail | |

**Current Implementation:**
| Pros | Cons |
|------|------|
| Simpler workflow | Cannot prepare lease in advance |
| Fewer steps to active lease | Single renter assumption |
| Easier for single-renter scenarios | Less flexible |

### Recommendation

**Priority: MEDIUM**

Modify lease creation to:
1. Make `renter_id` nullable for draft status
2. Add validation before activation (must have at least one renter)
3. Consider separate endpoint for renter attachment

---

## 3. Property-Owner Relationship

### Proposal Model

```sql
properties (
  id UUID PRIMARY KEY,
  owner_id UUID NULL,  -- Nullable for condos
  type TEXT
);
```

**Rationale:** In condominium properties, the building itself has no single owner; each unit has its own owner.

### Current Implementation

```go
type Property struct {
    OwnerID domain.ID `gorm:"not null"` // Required
    // ...
}
```

**Rationale:** Every property must have an owner (individual, company, or HOA).

### Gap Analysis

| Scenario | Proposal | Current | Compatibility |
|----------|----------|---------|---------------|
| Single owner building | Owner at property level | Same | ✅ |
| Condominium | No property owner | Property owner required | ⚠️ |
| HOA-managed building | HOA as implicit owner | HOA as explicit owner | ✅ |

### Pros/Cons

**Proposal Approach (Nullable owner_id):**
| Pros | Cons |
|------|------|
| Cleaner condo model | Queries more complex |
| No "fake" owner needed | Null checks everywhere |
| Conceptually accurate | Reporting complications |

**Current Implementation (Required owner_id):**
| Pros | Cons |
|------|------|
| Simpler queries | HOA/Building manager as "owner" |
| Always know who to contact | Conceptual impurity |
| Consistent data model | May confuse condo owners |
| Works for all scenarios | |

### Recommendation

**Priority: LOW**

Keep current approach. The requirement for `owner_id` works well:
- For condos, the HOA or building manager is the property owner
- Individual unit owners are tracked via `unit.owner_id` in `unit_ownership` model
- Simplifies queries and reporting

---

## 4. Multi-Tenancy Architecture

### Proposal Model

**Not explicitly addressed.** The proposal focuses on domain concepts without discussing tenant isolation.

### Current Implementation

```go
type Entity struct {
    ID        domain.ID
    TenantID  domain.ID  // Multi-tenancy isolation on ALL entities
    CreatedAt time.Time
    UpdatedAt time.Time
    // ...
}
```

**Every query filters by tenant:**
```sql
SELECT * FROM property.properties WHERE tenant_id = ? AND ...;
```

### Gap Analysis

| Feature | Proposal | Current | Notes |
|---------|----------|---------|-------|
| Tenant isolation | Not specified | Full implementation | Current is superior |
| Cross-tenant queries | N/A | Prevented by design | |
| Tenant-specific config | N/A | Supported | |

### Assessment

**Current implementation is more complete.** This is not a gap but an advantage of the actual implementation. The proposal would need to add `tenant_id` to all tables for a real SaaS platform.

---

## 5. Renter Data Model

### Proposal Model

```sql
renters (
  id UUID PRIMARY KEY,
  name TEXT,
  email TEXT
);
```

Minimal identity-focused model.

### Current Implementation

```go
type Renter struct {
    // Identity
    FirstName, LastName, Email, Phone string
    RenterType string  // individual, company, association, government

    // Employment (for vetting)
    EmploymentStatus, EmployerName, JobTitle string
    MonthlyIncomeAmount decimal

    // Verification
    PassportNumberEncrypted, NationalIDEncrypted []byte
    IDVerificationStatus string

    // Financial
    CreditScore int
    BankName string

    // References
    References JSONB

    // Portal access
    UserID *UUID
    InvitationStatus string
}
```

### Gap Analysis

| Data Category | Proposal | Current | Assessment |
|---------------|----------|---------|------------|
| Basic identity | ✅ | ✅ | Both cover |
| Employment info | ❌ | ✅ | Current superior |
| Financial vetting | ❌ | ✅ | Current superior |
| ID verification | ❌ | ✅ | Current superior |
| Portal access | ❌ | ✅ | Current superior |
| Encrypted PII | ❌ | ✅ | Current superior |

### Assessment

**Current implementation is significantly more complete.** The proposal's minimal model is conceptual; the actual implementation properly handles:
- Tenant vetting/screening
- Financial qualification
- Identity verification
- Compliance (encrypted PII)
- Self-service portal integration

---

## 6. Unit Data Model

### Proposal Model

```sql
units (
  id UUID PRIMARY KEY,
  property_id UUID,
  owner_id UUID NULL,
  unit_type TEXT
);
```

### Current Implementation

```go
type Unit struct {
    PropertyID  domain.ID  // Required
    OwnerID     *domain.ID // For unit_ownership model
    UnitNumber  string     // "A1", "101"
    UnitType    UnitType   // apartment, studio, retail, etc.
    Status      UnitStatus // available, rented, maintenance, etc.

    // Physical
    FloorNumber int
    TotalArea   decimal
    Bedrooms    int
    Bathrooms   int
    Furnishing  string

    // Financial
    MarketRent Money

    // Flexible
    Features    JSONB
    Description string
}
```

### Gap Analysis

| Feature | Proposal | Current | Assessment |
|---------|----------|---------|------------|
| Core identity | ✅ | ✅ | Both cover |
| Physical characteristics | ❌ | ✅ | Current superior |
| Status tracking | ❌ | ✅ | Current superior |
| Market rent | ❌ | ✅ | Current superior |
| Flexible features | ❌ | ✅ | Current superior |

### Assessment

**Current implementation is more complete.** The proposal's minimal schema would require extension for real-world use.

---

## 7. Co-Tenancy and Guarantor Support

### Proposal Model

Fully supported via `lease_renters` join table:

```sql
lease_renters (
  lease_id UUID,
  renter_id UUID,
  role TEXT,  -- 'primary', 'co_renter', 'guarantor'
  PRIMARY KEY (lease_id, renter_id)
);
```

**Supported scenarios:**
- Single tenant (one row, role='primary')
- Married couple (two rows, both 'co_renter' or one 'primary')
- Roommates (multiple rows with defined roles)
- Guarantor (additional row with role='guarantor')
- Corporate lease with multiple contacts

### Current Implementation

**Not supported.** Single `renter_id` FK on lease.

### Gap Analysis

| Scenario | Proposal | Current | Business Impact |
|----------|----------|---------|-----------------|
| Single tenant | ✅ | ✅ | None |
| Married couple | ✅ | ❌ | Medium - tracking issue |
| Roommates | ✅ | ❌ | High - common scenario |
| Guarantor | ✅ | ❌ | High - risk management |
| Corporate contacts | ✅ | ❌ | Medium - communication |

### Recommendation

**Priority: HIGH**

Implement `lease_parties` or `lease_renters` table:

```sql
CREATE TABLE rental.lease_parties (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    lease_id UUID NOT NULL REFERENCES rental.leases(id),
    renter_id UUID NOT NULL REFERENCES rental.renters(id),
    party_role TEXT NOT NULL CHECK (party_role IN ('primary', 'co_renter', 'guarantor', 'corporate_contact')),
    is_financially_responsible BOOLEAN DEFAULT false,
    start_date DATE,
    end_date DATE,
    created_at TIMESTAMP,
    created_by UUID,
    UNIQUE (lease_id, renter_id)
);
```

---

## 8. Aggregate Boundaries

### Proposal Model

```
| Aggregate | Responsibility |
|-----------|---------------|
| Owner     | Asset ownership |
| Property  | Physical grouping |
| Unit      | Rentable space |
| Lease     | Time-bound occupancy |
| Renter    | Identity |
| WorkOrder | Maintenance execution |
```

**Unit as Aggregate Root:** In the proposal, Unit appears to be its own aggregate root.

### Current Implementation

```
Property Aggregate:
├── Property (Aggregate Root)
│   ├── Unit (Child Entity)
│   ├── PropertyImage (Child Entity)
│   └── PropertyDocument (Child Entity)

Lease Aggregate:
├── Lease (Aggregate Root)
│   └── RentPayment (Child Entity)
```

**Unit as Child Entity:** Unit is part of the Property aggregate, not its own aggregate root.

### Gap Analysis

| Entity | Proposal Boundary | Current Boundary | Notes |
|--------|------------------|------------------|-------|
| Property | Aggregate Root | Aggregate Root | Same |
| Unit | Aggregate Root | Child of Property | Different |
| Lease | Aggregate Root | Aggregate Root | Same |
| Renter | Aggregate Root | Aggregate Root | Same |

### Pros/Cons

**Unit as Aggregate Root (Proposal):**
| Pros | Cons |
|------|------|
| Unit can be managed independently | More aggregates to coordinate |
| Unit ownership changes don't affect property | Consistency across unit-property harder |
| Cleaner for condo model | More complex transactions |

**Unit as Child Entity (Current):**
| Pros | Cons |
|------|------|
| Property+Units changed atomically | Unit updates require property lock |
| Simpler consistency model | Less independence for units |
| Fewer aggregates to manage | |
| Works well with GORM cascades | |

### Recommendation

**Priority: LOW**

Keep current model. Unit as child entity of Property works well because:
1. Units are created/deleted with property context
2. Property-level operations often affect all units
3. GORM cascade operations work correctly
4. Unit ownership changes (condo) are infrequent

---

## 9. Dashboard Perspectives

### Proposal Model

Explicitly defines three dashboard perspectives:

**Agency Dashboard:**
- View managed properties and units
- View owners and their assets
- See occupancy, vacancies, alerts
- Manage leases and maintenance

**Owner Dashboard (Single-Unit):**
- One unit focus
- Lease status
- Rent collected
- Maintenance approvals

**Owner Dashboard (Multi-Unit):**
- Unit table
- Vacancy rates
- Rent roll
- Expenses & NOI

**Renter Dashboard:**
- Current lease
- Payment ledger
- Maintenance requests

### Current Implementation

Dashboard perspectives are implicit in the UI Profile system:

```typescript
enum UIProfile {
  ADMIN_DASHBOARD,      // System administration
  AGENCY_DASHBOARD,     // Agency management
  PROPERTY_DASHBOARD,   // Property operations
  FINANCIAL_DASHBOARD,  // Financial oversight
  OWNER_PORTAL,         // Property owner interface
  VENDOR_PORTAL,        // Service provider workbench
  RENTER_PORTAL,        // Tenant self-service
}
```

### Gap Analysis

| Dashboard | Proposal | Current | Coverage |
|-----------|----------|---------|----------|
| Agency | ✅ Detailed | AGENCY_DASHBOARD | Aligned |
| Single-Unit Owner | ✅ Specific | OWNER_PORTAL | Needs differentiation |
| Multi-Unit Owner | ✅ Specific | OWNER_PORTAL | Needs differentiation |
| Renter | ✅ Detailed | RENTER_PORTAL | Aligned |
| Property Manager | ❌ Not specified | PROPERTY_DASHBOARD | Current has more |
| Finance | ❌ Not specified | FINANCIAL_DASHBOARD | Current has more |

### Recommendation

**Priority: LOW**

Current implementation actually has MORE dashboard perspectives. Consider:
1. Adding UI differentiation for single vs multi-unit owners within OWNER_PORTAL
2. Documenting dashboard capabilities per UI profile

---

## 10. Domain Events

### Proposal Model

Conceptual event mind map covering lifecycle events:

```
Owner Registered
├── Owner Profile Completed
├── Agency Management Agreement Signed
├── Property Registered
│   ├── Property Classified
│   ├── Units Created
│   └── Property Activated
├── Leasing Prepared
│   ├── Unit Listed
│   └── Lease Draft Created
├── Renter Onboarding
│   ├── Renter Created
│   ├── Renter Verified
│   └── Renter Linked to Lease
└── Lease Activated
```

### Current Implementation

60+ implemented domain events with specific payloads:

```go
// Examples
LeaseCreatedEvent{LeaseID, PropertyID, RenterID, MonthlyRent}
LeaseActivatedEvent{LeaseID, PropertyID, ActivatedBy}
PropertyRegisteredEvent{PropertyID, Title, PropertyType, OwnerID}
RenterLinkedToLeaseEvent // NOT IMPLEMENTED
```

### Gap Analysis

| Event Category | Proposal Events | Current Events | Gap |
|----------------|-----------------|----------------|-----|
| Owner lifecycle | 4 | 4 | Aligned |
| Property lifecycle | 6 | 7 | Aligned |
| Unit lifecycle | 4 | 0 | **Missing** |
| Lease lifecycle | 5 | 4 | Minor gap |
| Renter onboarding | 3 | 2 | Minor gap |
| Maintenance | 2 | 10 | Current superior |
| Financial | 0 | 6 | Current superior |

### Missing Events in Current Implementation

1. `UnitCreatedEvent`
2. `UnitStatusChangedEvent`
3. `UnitOwnershipAssignedEvent`
4. `RenterLinkedToLeaseEvent` (for co-tenancy)
5. `LeaseValidatedEvent`
6. `UnitListedEvent`

### Recommendation

**Priority: MEDIUM**

Add unit-specific events to support:
1. Unit status tracking
2. Occupancy analytics
3. Unit-level notifications

---

## 11. Summary of Recommendations

### High Priority (Implement Soon)

1. **Lease-Renter Many-to-Many Relationship**
   - Create `rental.lease_parties` table
   - Support co-tenants, guarantors
   - Enable draft leases without renters

2. **Co-Tenancy Support**
   - Party roles (primary, co-renter, guarantor)
   - Financial responsibility tracking
   - Communication preferences per party

### Medium Priority (Planned)

3. **Lease Lifecycle Enhancement**
   - Make `renter_id` nullable for draft status
   - Add explicit validation step
   - Support renter replacement

4. **Unit Domain Events**
   - `UnitCreatedEvent`
   - `UnitStatusChangedEvent`
   - `UnitOwnershipAssignedEvent`

### Low Priority (Consider)

5. **Owner Dashboard Differentiation**
   - Single-unit vs multi-unit owner views
   - Portfolio vs unit-level focus

6. **Documentation Alignment**
   - Document dashboard capabilities per UI profile
   - Align event documentation with proposal structure

---

## 12. Migration Path

### Phase 1: Database Changes

```sql
-- 1. Create lease_parties table
CREATE TABLE rental.lease_parties (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    lease_id UUID NOT NULL,
    renter_id UUID NOT NULL,
    party_role TEXT NOT NULL,
    is_financially_responsible BOOLEAN DEFAULT false,
    start_date DATE,
    end_date DATE,
    created_at TIMESTAMP DEFAULT NOW(),
    created_by UUID,
    updated_at TIMESTAMP,
    updated_by UUID,
    CONSTRAINT fk_lease FOREIGN KEY (lease_id) REFERENCES rental.leases(id),
    CONSTRAINT fk_renter FOREIGN KEY (renter_id) REFERENCES rental.renters(id),
    CONSTRAINT uq_lease_renter UNIQUE (lease_id, renter_id)
);

-- 2. Migrate existing data
INSERT INTO rental.lease_parties (tenant_id, lease_id, renter_id, party_role, is_financially_responsible, created_at)
SELECT tenant_id, id, renter_id, 'primary', true, created_at
FROM rental.leases
WHERE renter_id IS NOT NULL;

-- 3. Make renter_id nullable (after migration)
ALTER TABLE rental.leases ALTER COLUMN renter_id DROP NOT NULL;
```

### Phase 2: Domain Layer

1. Create `LeaseParty` entity
2. Update `Lease` aggregate to manage parties
3. Add domain events for party changes

### Phase 3: API Layer

1. Add endpoints for party management
2. Update lease creation to support draft mode
3. Add validation before activation

### Phase 4: Frontend

1. Update lease forms for multiple renters
2. Add guarantor management UI
3. Show all parties on lease details

---

## 13. Conclusion

The proposal provides a more flexible conceptual model, particularly around lease-renter relationships. However, the current implementation is superior in several areas:

**Current Implementation Advantages:**
- Multi-tenancy architecture
- Rich data models (Renter, Unit)
- Comprehensive event catalog
- More dashboard perspectives
- Security (encrypted PII)
- Portal integration

**Proposal Advantages:**
- Co-tenancy model
- Flexible lease lifecycle
- Guarantor support
- Clear aggregate boundaries

**Recommended Approach:** Adopt the lease-renter many-to-many model from the proposal while keeping the richer entity definitions and multi-tenancy architecture from the current implementation.
