# Property Management SaaS – Complete Domain, DDD & Event Model

This document consolidates the **entire design discussion** for a modern, multi-tenant **Property Management SaaS**, covering:

- Ownership and property hierarchies
- Units, leases, renters
- Condominiums and mixed ownership
- Maintenance and work orders
- Agency, owner, and renter dashboards
- Event-driven lifecycle (DDD + EDA)
- Mermaid mind map diagram

---

## 1. Core Domain Hierarchy (Conceptual)

```
Owner
  → Property
    → Unit
      → Lease
        → Renter
```

### Important Clarification
This hierarchy is **structural**, not temporal.

- A **Lease** can exist before a renter is attached
- A **Renter never belongs directly to a Property or Unit**
- The **Lease** is the aggregate root that binds renters to space

---

## 2. Ownership Models

### 2.1 Rental Building (Single Owner)
- Owner → Property
- Units inherit ownership from property

### 2.2 Condominium (Per-Unit Ownership)
- Property has no single owner
- Each Unit has its own owner
- HOA may own common areas

### 2.3 Single-Family Home / Villa
- Property with exactly one unit
- Ownership can exist at property or unit level

### 2.4 Mixed-Use Properties
- Units classified by use:
  - Residential
  - Commercial
  - Storage

---

## 3. Aggregates & Responsibilities (DDD)

| Aggregate | Responsibility |
|--------|---------------|
| Owner | Asset ownership |
| Property | Physical grouping |
| Unit | Rentable space |
| Lease | Time-bound occupancy |
| Renter | Identity |
| Work Order | Maintenance execution |

Only the **Lease** aggregate is allowed to associate renters with units.

---

## 4. Lease Lifecycle (Key Insight)

### Correct Pattern
1. Create Lease (draft, no renters)
2. Create or identify renter(s)
3. Attach renters to lease
4. Validate lease
5. Activate lease

### Why
- Supports co-tenants
- Supports replacements
- Supports corporate leases
- Prevents invalid states

---

## 5. SQL Schema (Core Tables)

```sql
owners (
  id UUID PRIMARY KEY,
  type TEXT,
  name TEXT
);

properties (
  id UUID PRIMARY KEY,
  owner_id UUID NULL,
  type TEXT
);

units (
  id UUID PRIMARY KEY,
  property_id UUID,
  owner_id UUID NULL,
  unit_type TEXT
);

leases (
  id UUID PRIMARY KEY,
  unit_id UUID,
  start_date DATE,
  end_date DATE,
  status TEXT
);

renters (
  id UUID PRIMARY KEY,
  name TEXT,
  email TEXT
);

lease_renters (
  lease_id UUID,
  renter_id UUID,
  role TEXT,
  PRIMARY KEY (lease_id, renter_id)
);
```

---

## 6. Agency Dashboard (Manager View)

### Key Capabilities
- View managed properties and units
- View owners and their assets
- See occupancy, vacancies, alerts
- Manage leases and maintenance

### Owners as First-Class Citizens

| Owner | Assets | Units | Occupancy |
|------|--------|-------|-----------|
| Alice Wong | Condo Units | 2 | 100% |
| Jane Holdings LLC | Apartment | 24 | 79% |

---

## 7. Owner Dashboards

### 7.1 Single-Unit Owner

Focus:
- One unit
- Lease status
- Rent collected
- Maintenance approvals

### 7.2 Multi-Unit Owner

Focus:
- Unit table
- Vacancy
- Rent roll
- Expenses & NOI

Owners **never manage renters directly** — they see leases and performance.

---

## 8. Renter Dashboard

### Renter Perspective
- Current lease
- Payment ledger
- Maintenance requests

Renters **only see what their lease grants access to**.

---

## 9. Maintenance & Work Orders

### Work Order Types
- Unit-level (paid by owner)
- Common-area (HOA or shared)

### Lifecycle
1. Request created
2. Assigned to unit or common area
3. Approved (if required)
4. Completed
5. Cost allocated

---

## 10. Event-Driven Lifecycle (DDD + EDA)

### Key Principle
All state changes emit **business events**, never technical ones.

---

## 11. Complete Event Mind Map (Mermaid)

```mermaid
mindmap
  root((Owner Registered))
    Owner Profile Completed
      Owner Type Determined
        Individual
        Company
        HOA
      Owner Compliance Verified

    Agency Management Agreement Signed
      Owner Assigned to Agency

    Property Registered
      Property Classified
        Single Family
        Multi-Unit
        Condominium
        Mixed-Use

      Property Ownership Assigned
        Owner to Property
        HOA Assigned

      Units Imported or Created
        Unit Created
          Unit Type Set
            Residential
            Commercial
            Storage
          Unit Use Defined
            Long-Term
            Short-Term

        Unit Ownership Assigned
          Condo Unit Owner Assigned
          Inherit Property Owner

        Unit Activated

      Property Activated

    Leasing Prepared
      Unit Listed
        Availability Set
        Asking Rent Defined

      Lease Draft Created
        Lease Dates Defined
        Lease Type Set
          Long-Term
          Short-Term
        Lease Status Draft

    Renter Onboarding
      Renter Created
        Individual Renter
        Company Renter

      Renter Verified
        Identity Verified
        Screening Completed

      Renter Linked to Lease
        Lease Party Added
          Primary Renter
          Co-Renter
          Guarantor

        Lease Validation Performed
          At Least One Renter
          Unit Availability Confirmed
          Ownership Verified

    Lease Activated
      Lease Status Active
      Unit Status Occupied
      Rent Schedule Generated
      Ledger Opened
      Notifications Sent
        Owner Notified
        Renter Notified
        Agency Notified
```

---

## 12. Final Mental Model (TL;DR)

> Owners own assets.
> Agencies manage portfolios.
> Units are rentable spaces.
> Leases create occupancy context.
> Renters join leases.

This model scales cleanly across:
- Villas
- Apartments
- Condominiums
- Mixed-use
- Short-term & long-term rentals

---

## 13. Next Possible Extensions

- HOA dashboards
- Accounting & trust ledgers
- Lease transfers & replacements
- Subleases and guarantors
- Event payload schemas
- Saga / process managers

---

**End of document**

