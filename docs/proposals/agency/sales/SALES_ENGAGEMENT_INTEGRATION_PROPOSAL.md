# Proposal: Sales Engagement Integration — Remove Sidebar "Sales Listings", Integrate Into Engagement Workflow

## Date: 2026-02-14
## Status: Draft
## Author: Claude Code (with Seby)

---

## 1. Executive Summary

With the engagement module now fully operational, the standalone "Sales Listings" sidebar entry (pointing to Phase 4 placeholder views) is redundant and creates a confusing split in the user's mental model. This proposal recommends removing the "Sales Listings" nav item and integrating all sales workflow into the existing engagement system — mirroring how the rental engagement already serves as the container for leases, financials, and maintenance.

**Key insight:** The rental engagement workflow is already the proven pattern. A rental engagement is the parent entity that contains leases, renter accounts, ledger entries, and maintenance requests. The sales engagement should follow the same architecture: a sales engagement is the parent entity that contains listing details, viewings, and offers.

---

## 2. Current State Analysis

### 2.1 What Exists Today

| Component | Rental | Sales |
|-----------|--------|-------|
| **Engagement CRUD** | Fully operational | Fully operational |
| **Engagement lifecycle** | draft/active/paused/closed | draft/active/paused/closed |
| **Property detail tab** | `PropertyRentalEngagementTab.vue` with 5 working sub-tabs (Units, Leases, Renters, Financials, Maintenance) | `PropertySalesEngagementTab.vue` with 3 placeholder sub-tabs (Listing Details, Viewings, Offers) |
| **Downstream entities** | Leases, renter accounts, ledger entries, maintenance requests — all linked via `engagement_id` FK | None implemented |
| **Sidebar nav** | Accessed via Engagements (shared) | "Sales Listings" points to placeholder `SalesPipelineView.vue` |
| **Dedicated views** | None needed — lives under Engagements | `SalesPipelineView.vue` (placeholder), `LeadManagementView.vue` (placeholder) |
| **Backend API** | Full engagement API + lease/financial APIs with `engagement_id` | Engagement API only — no listing/viewing/offer APIs |

### 2.2 "Sales Listings" Is Entirely Placeholder

The sidebar "Sales Listings" link routes to `SalesPipelineView.vue` which displays:
```
Sales Pipeline - Phase 4 Coming Soon
```

There is no:
- Sales listing data model or API
- Listing creation form
- Pipeline visualization
- Lead management functionality

### 2.3 The Rental Pattern Is Already Proven

The rental engagement workflow demonstrates the architecture we should follow:

```
RENTAL ENGAGEMENT (the mandate)
    │
    ├── Commission rate, dates, status lifecycle
    │
    └── DOWNSTREAM ENTITIES (linked via engagement_id FK)
            ├── Leases (rental.leases.engagement_id)
            ├── Renter Accounts (financial.renter_accounts.engagement_id)
            ├── Ledger Entries (financial.ledger_entries.engagement_id)
            └── Maintenance Requests (maintenance.maintenance_requests.engagement_id)
```

The property detail view dynamically creates tabs per active engagement type. The `PropertyRentalEngagementTab.vue` shows an engagement header + nested sub-tabs for each downstream entity.

---

## 3. Proposed Architecture: Sales Mirrors Rental

### 3.1 Structural Comparison

```
RENTAL ENGAGEMENT                          SALES ENGAGEMENT
─────────────────                          ─────────────────
Mandate: "Agency manages rental            Mandate: "Agency manages sale
          for this property"                         of this property"

Downstream entities:                       Downstream entities:
  ├── Lease           (contract)             ├── Listing         (advertisement)
  ├── Renter Account  (financial)            ├── Viewing         (scheduled visit)
  ├── Ledger Entry    (transaction)          ├── Offer           (purchase bid)
  └── Maintenance     (operations)           └── Transaction     (sale completion)

Property detail tab:                       Property detail tab:
  PropertyRentalEngagementTab                PropertySalesEngagementTab
    ├── Units sub-tab                          ├── Listing Details sub-tab
    ├── Leases sub-tab                         ├── Viewings sub-tab
    ├── Renters sub-tab                        └── Offers sub-tab
    ├── Financials sub-tab
    └── Maintenance sub-tab

Lifecycle mapping:                         Lifecycle mapping:
  draft    → preparing lease docs            draft    → preparing listing
  active   → lease is running                active   → listing is live/published
  paused   → temporarily suspended           paused   → temporarily off-market
  closed   → lease terminated/expired        closed   → sold or withdrawn
```

### 3.2 Data Flow Comparison

#### Rental: End-to-End User Journey

```
1. Create Property
2. Create Rental Engagement (draft) ← sets commission, dates
3. Activate Engagement
4. Create Lease under engagement ← lease.engagement_id = engagement.id
     └── Select property, unit, renter, terms
     └── Backend links lease to engagement
5. Lease goes active → unit marked occupied
6. Collect rent → ledger entries created with engagement_id
7. Maintenance request → linked to engagement
8. View everything on Property Detail → Rental Engagement Tab
     └── Sub-tabs: Units | Leases | Renters | Financials | Maintenance
```

#### Sales: Proposed End-to-End User Journey

```
1. Create Property
2. Create Sales Engagement (draft) ← sets commission, dates
3. Prepare Listing Details (asking price, description, photos)
     └── Lives on engagement metadata OR dedicated listing table
4. Activate Engagement ← listing goes live/published
5. Schedule Viewings ← viewing.engagement_id = engagement.id
6. Receive Offers ← offer.engagement_id = engagement.id
7. Accept Offer → close engagement (sold)
8. View everything on Property Detail → Sales Engagement Tab
     └── Sub-tabs: Listing Details | Viewings | Offers
```

### 3.3 Key Parallel: Engagement Activation = "Go Live"

In the rental workflow, activating an engagement means the agency is ready to manage rentals. In the sales workflow, activating a sales engagement means **the listing is live** — the property is on the market. This maps perfectly to the existing lifecycle:

| Status | Rental Meaning | Sales Meaning |
|--------|---------------|---------------|
| `draft` | Preparing lease documents | Preparing listing (photos, description, price) |
| `active` | Agency actively managing rentals | Property listed / on the market |
| `paused` | Temporarily not taking new tenants | Temporarily off-market |
| `closed` | Mandate ended | Property sold or listing withdrawn |

---

## 4. Implementation Plan

### Phase 1: Remove Sidebar Entry + Clean Up Placeholders (Immediate)

**Remove:**
- "Sales Listings" link from `StableEnhancedNavigation.vue`
- Routes: `/sales/pipeline`, `/sales/leads` and legacy `/agency/sales/*` routes
- Placeholder views: `SalesPipelineView.vue`, `LeadManagementView.vue`

**No user impact** — these are non-functional placeholders.

### Phase 2: Listing Details on Sales Engagement (Short-term)

**Approach A — Metadata-based (quick, no migration):**
Store listing details in the engagement's existing `metadata` JSONB column:
```json
{
  "listing": {
    "asking_price": 75000000,
    "currency": "XOF",
    "description": "Beautiful 3-bedroom villa...",
    "bedrooms": 3,
    "bathrooms": 2,
    "area_sqm": 180,
    "published": true,
    "published_at": "2026-03-01T10:00:00Z",
    "photos": ["photo1.jpg", "photo2.jpg"]
  }
}
```

**Approach B — Dedicated table (robust, recommended for production):**
```sql
CREATE TABLE engagement.listing_details (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    engagement_id UUID NOT NULL REFERENCES engagement.engagements(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL,
    asking_price DECIMAL(15,2),
    currency VARCHAR(3) DEFAULT 'XOF',
    description TEXT,
    bedrooms INTEGER,
    bathrooms INTEGER,
    area_sqm DECIMAL(10,2),
    published BOOLEAN DEFAULT false,
    published_at TIMESTAMP WITH TIME ZONE,
    photos JSONB DEFAULT '[]',
    features JSONB DEFAULT '[]',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

**Frontend changes:**
- Replace placeholder content in `PropertySalesEngagementTab.vue` "Listing Details" sub-tab with an actual form/display
- Add "Edit Listing" button on the sales engagement detail view
- When engagement status is `draft`, show "Prepare Listing" CTA
- When engagement status is `active`, show listing as published with "Edit" option

### Phase 3: Viewings + Offers (Future — Phase 4 scope)

These follow the same FK pattern as leases do for rental:

```sql
CREATE TABLE engagement.viewings (
    id UUID PRIMARY KEY,
    engagement_id UUID NOT NULL REFERENCES engagement.engagements(id),
    tenant_id UUID NOT NULL,
    visitor_name VARCHAR(255),
    visitor_phone VARCHAR(50),
    scheduled_at TIMESTAMP WITH TIME ZONE,
    status VARCHAR(20) DEFAULT 'scheduled', -- scheduled, completed, cancelled, no_show
    feedback TEXT,
    rating INTEGER CHECK (rating BETWEEN 1 AND 5),
    ...
);

CREATE TABLE engagement.offers (
    id UUID PRIMARY KEY,
    engagement_id UUID NOT NULL REFERENCES engagement.engagements(id),
    tenant_id UUID NOT NULL,
    buyer_name VARCHAR(255),
    offer_amount DECIMAL(15,2),
    currency VARCHAR(3) DEFAULT 'XOF',
    status VARCHAR(20) DEFAULT 'pending', -- pending, accepted, rejected, countered, withdrawn
    submitted_at TIMESTAMP WITH TIME ZONE,
    expires_at TIMESTAMP WITH TIME ZONE,
    notes TEXT,
    ...
);
```

---

## 5. UI Integration Points

### 5.1 Engagement List View — Already Works

Users filter by type "Sales" to see all sales engagements. The existing filter bar with type dropdown and preset chips handles this natively. The stats dashboard already shows the "Sales" count.

### 5.2 Engagement Detail View — Type-Aware Enhancement

When viewing a sales-type engagement, the detail view shows sales-specific content:

```
┌──────────────────────────────────────────────────────┐
│  Sales Engagement: Villa duplex                       │
│  [Active] [Sales]              [Pause] [Edit] [Close] │
│                                                        │
│  Property: Villa duplex, Cocody, Abidjan    → View    │
│  Owner: N'Dri Helene Kouassi                → View    │
│                                                        │
│  ┌──────────┬───────────┬──────────┬─────────┐        │
│  │ Overview │ Listing   │ Viewings │ Offers  │        │
│  └──────────┴───────────┴──────────┴─────────┘        │
│                                                        │
│  [Currently: Overview tab — same as today]             │
│  Engagement Type: Sales                                │
│  Commission: 3%                                        │
│  Start: 2026-03-01  End: 2027-02-28                   │
│  Notes: Exclusive sales mandate                        │
└──────────────────────────────────────────────────────┘
```

For rental-type engagements, no tabs needed — the detail view stays as-is (the nested sub-tabs already live on the property detail page via `PropertyRentalEngagementTab`).

### 5.3 Property Detail View — Already Has the Tab

`PropertyDetailView.vue` dynamically creates engagement tabs. When a property has an active sales engagement, `PropertySalesEngagementTab.vue` already renders with its sub-tabs. Phase 2 just replaces the placeholder content with real forms.

### 5.4 Create Engagement Flow — Already Handles Sales

The engagement creation form already supports `engagement_type: 'sales'`. When a user creates a sales engagement, they select the property, the type dropdown shows "Sales" (if no sales engagement exists yet), and the engagement is created in draft status. The rich property dropdown and auto-derived owner work identically for all types.

---

## 6. What NOT to Change

- **Engagement list/detail/create/edit views** — These are type-agnostic and already work for sales
- **Engagement statistics** — Already counts sales engagements
- **Property detail dynamic tabs** — Already renders sales engagement tab
- **Engagement lifecycle (activate/pause/close)** — Same state machine for all types
- **Backend engagement API** — Type-agnostic, no changes needed for Phase 1

---

## 7. Risk Assessment

| Risk | Likelihood | Impact | Mitigation |
|------|-----------|--------|------------|
| Users look for "Sales Listings" in nav | Low | Low | It was a non-functional placeholder; no one is using it |
| Need a dedicated sales listing entity later | Medium | Low | Metadata approach (Phase 2A) can be migrated to dedicated table (Phase 2B) without changing the engagement model |
| Sales workflow diverges significantly from rental | Low | Medium | The engagement lifecycle (draft/active/paused/closed) maps naturally to listing states; sub-tabs handle domain-specific content |

---

## 8. Summary: Why This Works

1. **Proven pattern** — Rental engagements already demonstrate this architecture with 5 working sub-tabs on the property detail view
2. **Zero disruption** — "Sales Listings" is a placeholder with no users, no data, no functionality
3. **Single navigation path** — Users go to Engagements, filter by type, everything is there
4. **Engagement as mandate** — A listing only exists because there's a sales mandate. Making the engagement the parent enforces this invariant
5. **Consistent lifecycle** — draft/active/paused/closed maps perfectly to listing preparation/live/off-market/sold
6. **Already wired** — `PropertySalesEngagementTab.vue` exists with sub-tab skeleton; `PropertyDetailView.vue` dynamically creates tabs from active engagements; the engagement creation form already supports sales type
