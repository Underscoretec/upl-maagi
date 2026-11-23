# Renter Portal UX Redesign — Two Alternative Proposals

**Date**: 2026-03-29
**Branch**: `fix/agency-bugs`
**Status**: Draft — awaiting review
**Related**: `docs/proposals/renter/me-pattern-api.md` (original `/me` API proposal, now implemented)

---

## Current State & Problems

### What exists today

The renter portal has a working `/me` API layer (profile, dashboard, leases, payments, maintenance, messages) and a frontend with ~15 views covering payment, maintenance, messaging, lease management, and notifications. The dashboard uses a single `getMyHome()` API call with SSE real-time updates.

### UX problems identified

| # | Problem | Impact |
|---|---------|--------|
| 1 | **Property-centric navigation** — the dashboard lists properties when the renter's relationship is with their **lease/unit**, not the property itself. A renter in Unit 3B of "Villa Moderne" cares about "my apartment", not the property entity. | Confusing mental model; irrelevant for multi-unit buildings |
| 2 | **Generated invoices are invisible** — rent payment invoices exist in `financial.invoices` (with `renter_id` FK) and documents in `documents_management.documents`, but neither surface anywhere in the renter portal. | Renter cannot download receipts or proof-of-payment for tax/admin purposes |
| 3 | **Fragmented payment flow** — 5 separate payment views (dashboard, history, methods, balance, pay rent) with overlapping data and inconsistent fetching strategies. Some use `paymentApi`, some use `renterService.getMyPayments()`. | Confusing navigation; user loses context switching between views |
| 4 | **Maintenance uses property-level scope** — requests are shown/created at the property level, but the renter occupies a specific unit. Multi-tenant buildings need unit-level scoping. | Maintenance for Unit 1A shows in Unit 3B's renter view |
| 5 | **No document hub** — lease contracts (`contract_url`), invoices, payment receipts, and agency documents are scattered or inaccessible. The owner portal has a full documents section; the renter portal has none. | Renter cannot find their lease agreement or download invoices |
| 6 | **Dashboard KPIs are property-oriented** — "Total Properties" count is meaningless for a renter (usually 1). The KPIs should reflect what matters: upcoming rent, lease expiry, maintenance status. | Wasted screen real estate; doesn't communicate urgency |
| 7 | **Mock data remnants** — several views still fall back to hardcoded mock data when API calls fail, giving a false sense of functionality. | Misleading UX; masks real bugs |

---

## Shared Design Principles (both proposals)

1. **Lease-first, not property-first** — the primary entity is the renter's lease (which links to a unit in a property). Navigation, KPIs, and data scoping all pivot on the lease.
2. **Invoice visibility** — generated invoices and payment receipts must be accessible from a unified documents section and from inline payment rows.
3. **Unit-level scoping** — maintenance requests, payment history, and documents filter by the renter's unit, not just the property.
4. **Single source of truth** — all data flows through the `/me` API endpoints. No parallel fetching from `paymentApi`, `leaseApi`, or `maintenanceApi` in renter portal views.
5. **Progressive disclosure** — dashboard shows summary KPIs; drill-down views show full data with filters.

---

## Proposal A: "Lease Hub" — Lease-Centric Single-Page Dashboard

### Philosophy

Every renter interaction revolves around their lease. The dashboard is a single scrollable page organized around lease cards. Each lease card is an expandable hub showing payments, maintenance, and documents for that specific lease/unit. Renters with one lease see a clean, focused view. Renters with multiple leases (rare but supported) see a card per lease.

### Navigation Structure

```
┌─────────────────────────────┐
│  MAAGI — Renter Portal      │
├─────────────────────────────┤
│  🏠 My Home                 │  ← Single-page dashboard (default)
│  📄 Documents & Invoices    │  ← Unified document hub
│  🔧 Maintenance             │  ← Request list + create
│  💬 Messages                │  ← Agency communication
│  👤 Profile & Settings      │  ← Account management
└─────────────────────────────┘
```

5 top-level items instead of today's ~12 sidebar items. Payments are **not** a separate section — they live inside each lease card on the dashboard.

### Dashboard Layout: "My Home"

```
┌──────────────────────────────────────────────────────────┐
│  Good morning, John                        [🔔 3] [JR]  │
├──────────────────────────────────────────────────────────┤
│                                                          │
│  ┌─── Urgency Banner (conditional) ───────────────────┐  │
│  │ ⚠️  Rent of 350,000 XOF is due in 3 days          │  │
│  │     [Pay Now]                                      │  │
│  └────────────────────────────────────────────────────┘  │
│                                                          │
│  ┌─── KPI Strip ─────────────────────────────────────┐  │
│  │ Next Payment  │ Lease Expires │ Active Maint. │ Msgs│  │
│  │ 350K XOF      │ 9 months      │ 2 open        │ 3  │  │
│  │ Due Apr 1     │ Dec 31, 2026  │               │    │  │
│  └────────────────────────────────────────────────────┘  │
│                                                          │
│  ═══ MY LEASES ══════════════════════════════════════    │
│                                                          │
│  ┌─── Lease Card: LEASE-2024-001 ────────────────────┐  │
│  │                                                    │  │
│  │  Villa Moderne à Almadies — Unit TST03-DEMO3-X    │  │
│  │  Rue de la Corniche Ouest                         │  │
│  │  Status: Active │ 350,000 XOF/mo │ Due: 1st      │  │
│  │  Period: Jan 1, 2024 → Dec 31, 2024              │  │
│  │                                                    │  │
│  │  [💳 Payments] [🔧 Maintenance] [📄 Lease Doc]    │  │
│  │                                                    │  │
│  │  ┌─ Recent Payments (expanded by default) ──────┐ │  │
│  │  │  Sep 2024  350,000 XOF  ✅ Paid  [Receipt]  │ │  │
│  │  │  Feb 2024  350,000 XOF  ✅ Paid  [Receipt]  │ │  │
│  │  │  Jan 2024  350,000 XOF  ✅ Paid  [Receipt]  │ │  │
│  │  │                    [View All Payments →]      │ │  │
│  │  └──────────────────────────────────────────────┘ │  │
│  │                                                    │  │
│  │  ┌─ Active Maintenance (collapsed) ─────────────┐ │  │
│  │  │  2 open requests                [Expand ▼]   │ │  │
│  │  └──────────────────────────────────────────────┘ │  │
│  └────────────────────────────────────────────────────┘  │
│                                                          │
│  ═══ RECENT ACTIVITY ════════════════════════════════    │
│  │ Payment received — Sep 2024 ................. 2d ago │
│  │ Maintenance approved — AC broken ............ 5d ago │
│  │ New message from Property Manager ......... 1w ago  │
│                                                          │
└──────────────────────────────────────────────────────────┘
```

### Documents & Invoices View

A unified document hub that aggregates:

| Source | Document Type | How It Arrives |
|--------|--------------|----------------|
| `rental.leases.contract_url` | Lease agreement PDF | Pre-signed S3 URL |
| `financial.invoices` (where `renter_id` matches) | Rent invoices | Generated monthly |
| `rental.rent_payments.receipt_url` | Payment receipts | Generated on payment |
| `documents_management.documents` (entity_ref = renter) | Agency documents | Uploaded by agency |
| `files.files` (entity_type = 'renter') | Uploaded files | Renter or agency uploads |

```
┌──────────────────────────────────────────────────────────┐
│  Documents & Invoices                                    │
├──────────────────────────────────────────────────────────┤
│  ┌──────┐ ┌──────┐ ┌──────┐ ┌──────┐                   │
│  │ All  │ │Invoices│ │Lease │ │Receipts│                │
│  │ (24) │ │  (12) │ │  (1) │ │  (11) │                 │
│  └──────┘ └──────┘ └──────┘ └──────┘                   │
│                                                          │
│  Filter: [Lease ▼] [Year ▼] [Type ▼]                   │
│                                                          │
│  📄 Rent Invoice — March 2026                           │
│     LEASE-2024-001 │ Villa Moderne │ 350,000 XOF        │
│     Status: Sent │ Due: Mar 1    [View] [Download PDF]  │
│                                                          │
│  📄 Payment Receipt — Feb 2026                          │
│     LEASE-2024-001 │ 350,000 XOF │ Paid Feb 1           │
│     Method: Bank Transfer         [View] [Download PDF]  │
│                                                          │
│  📄 Lease Agreement — LEASE-2024-001                    │
│     Villa Moderne à Almadies │ Signed Jan 1, 2024       │
│     Period: Jan 2024 → Dec 2024   [View] [Download PDF]  │
│                                                          │
│  [← Previous]  Page 1 of 3  [Next →]                   │
└──────────────────────────────────────────────────────────┘
```

### New API Endpoints Required

| Endpoint | Purpose |
|----------|---------|
| `GET /rental/renters/me/documents` | Aggregated documents: invoices + receipts + lease docs + files |
| `GET /rental/renters/me/documents/:id/download` | Pre-signed download URL for any document |
| `GET /rental/renters/me/invoices` | Renter's invoices from `financial.invoices` |

### Backend Changes

1. **`/me/home` response** — restructure `leases` array to include unit details prominently:
   ```json
   {
     "leases": [{
       "lease_id": "...",
       "lease_number": "LEASE-2024-001",
       "unit_number": "TST03-DEMO3-X",
       "unit_type": "apartment",
       "property_name": "Villa Moderne à Almadies",
       "address": "Rue de la Corniche Ouest",
       "floor_number": 3,
       "bedrooms": 2,
       "monthly_rent": 350000,
       "currency": "XOF",
       "payment_day": 1,
       "start_date": "2024-01-01",
       "end_date": "2024-12-31",
       "days_until_expiry": 277,
       "recent_payments": [{ ... }],
       "active_maintenance_count": 2
     }]
   }
   ```
   Each lease carries its own recent payments and maintenance count — the frontend doesn't need separate calls per lease.

2. **New `RenterDocumentRepository`** — queries across `financial.invoices`, `rental.leases`, `rental.rent_payments`, `documents_management.documents`, and `files.files` using the renter's ID + tenant_id.

3. **Maintenance queries** — add `unit_id` filter alongside `property_id`.

### Pros & Cons

| Pros | Cons |
|------|------|
| Minimal navigation — everything reachable in 1-2 clicks | Lease card can get long for renters with many payments |
| Unit-centric mental model matches renter's reality | Collapsible sections add interaction complexity |
| Inline receipts/invoices reduce friction for downloads | Single-page may feel dense on mobile |
| Scales naturally for multi-lease renters | Requires restructuring the `/me/home` API response |

---

## Proposal B: "My Unit" — Unit-Centric Tab Dashboard with Dedicated Sections

### Philosophy

The renter's world is their **unit**. The dashboard is anchored to the currently selected unit (lease), with a tab bar for different concerns (overview, payments, maintenance, documents). Renters with multiple leases switch between them via a selector. Each concern gets a dedicated, focused view with proper filtering and pagination.

### Navigation Structure

```
┌─────────────────────────────────┐
│  MAAGI — Renter Portal          │
├─────────────────────────────────┤
│  🏠 Dashboard                   │  ← Unit overview with tab bar
│  ├── Overview                   │
│  ├── Payments                   │
│  ├── Maintenance                │
│  └── Documents                  │
│  💬 Messages                    │  ← Agency communication
│  🔔 Notifications               │  ← Alerts & announcements
│  👤 Profile                     │  ← Account settings
└─────────────────────────────────┘
```

4 top-level items. The dashboard uses a **tab bar** to switch between sub-views without changing the URL significantly — like the property detail view's tab pattern already in the codebase.

### Dashboard Layout

```
┌──────────────────────────────────────────────────────────┐
│  ┌─ Unit Selector (only if multiple leases) ──────────┐ │
│  │  🏢 Villa Moderne — Unit TST03-DEMO3-X        [▼]  │ │
│  └────────────────────────────────────────────────────┘ │
│                                                          │
│  ┌─── Lease Summary Card ────────────────────────────┐  │
│  │  LEASE-2024-001 │ Active                          │  │
│  │  Villa Moderne à Almadies                         │  │
│  │  Unit TST03-DEMO3-X │ Floor 3 │ 2BR              │  │
│  │  Rue de la Corniche Ouest, Dakar                  │  │
│  │  Period: Jan 1, 2024 → Dec 31, 2024              │  │
│  │  Monthly Rent: 350,000 XOF │ Due: 1st of month   │  │
│  │                                                    │  │
│  │  ┌──────┐  ┌───────┐  ┌──────────┐  ┌─────────┐ │  │
│  │  │ Rent │  │Balance│  │Maint.    │  │ Lease   │ │  │
│  │  │350K  │  │  0    │  │2 active  │  │9 mo left│ │  │
│  │  │XOF/mo│  │XOF    │  │requests  │  │to expiry│ │  │
│  │  └──────┘  └───────┘  └──────────┘  └─────────┘ │  │
│  └────────────────────────────────────────────────────┘  │
│                                                          │
│  ┌─────────────────────────────────────────────────────┐ │
│  │ [Overview]  [Payments]  [Maintenance]  [Documents]  │ │
│  └─────────────────────────────────────────────────────┘ │
│                                                          │
│  ═══ Tab Content Area ═══════════════════════════════    │
│  (see below for each tab)                                │
└──────────────────────────────────────────────────────────┘
```

### Tab: Overview (default)

```
┌──────────────────────────────────────────────────────────┐
│  ┌─ Next Payment ────────────────────┐  ┌─ Quick ────┐  │
│  │  350,000 XOF due Apr 1, 2026     │  │ [Pay Rent] │  │
│  │  ⚠️ 3 days remaining             │  │ [Report    │  │
│  │  [Pay Now →]                      │  │  Issue]    │  │
│  └───────────────────────────────────┘  │ [Contact   │  │
│                                          │  Agency]   │  │
│  ┌─ Recent Payments ────────────────┐  │ [View      │  │
│  │  Mar 2026  350K XOF  ✅ Paid     │  │  Lease]    │  │
│  │  Feb 2026  350K XOF  ✅ Paid     │  └────────────┘  │
│  │  Jan 2026  350K XOF  ✅ Paid     │                   │
│  │         [View All Payments →]     │                   │
│  └───────────────────────────────────┘                   │
│                                                          │
│  ┌─ Active Maintenance ─────────────────────────────┐   │
│  │  AC broken │ HVAC │ High │ Submitted │ Feb 9     │   │
│  │  Security cameras │ Security │ Med │ Approved    │   │
│  │                [View All Maintenance →]            │   │
│  └───────────────────────────────────────────────────┘   │
│                                                          │
│  ┌─ Recent Messages ────────────────────────────────┐   │
│  │  Property Manager — Renter Message 201 │ Dec 9   │   │
│  │  Property Manager — Direct message     │ Dec 7   │   │
│  │                    [View All Messages →]           │   │
│  └───────────────────────────────────────────────────┘   │
└──────────────────────────────────────────────────────────┘
```

### Tab: Payments

Full payment history for the selected lease, with inline invoice/receipt access.

```
┌──────────────────────────────────────────────────────────┐
│  Payments — LEASE-2024-001                               │
│                                                          │
│  Filter: [Status ▼] [Year ▼]                [Export CSV]│
│                                                          │
│  ┌────────┬──────────┬──────────┬────────┬───────────┐  │
│  │ Period │ Due Date │ Amount   │ Status │ Actions   │  │
│  ├────────┼──────────┼──────────┼────────┼───────────┤  │
│  │ Sep 24 │ Sep 1    │ 350K XOF │ ✅ Paid│ 📄 Receipt│  │
│  │ Feb 24 │ Feb 1    │ 350K XOF │ ✅ Paid│ 📄 Receipt│  │
│  │ Jan 24 │ Jan 1    │ 350K XOF │ ✅ Paid│ 📄 Receipt│  │
│  └────────┴──────────┴──────────┴────────┴───────────┘  │
│                                                          │
│  [← Previous]  Page 1 of 1  [Next →]                   │
└──────────────────────────────────────────────────────────┘
```

Each row has a **Receipt** action that fetches the invoice/receipt PDF from the documents API.

### Tab: Maintenance

Maintenance requests scoped to this lease's unit.

```
┌──────────────────────────────────────────────────────────┐
│  Maintenance — Unit TST03-DEMO3-X        [+ New Request]│
│                                                          │
│  Filter: [Status ▼] [Category ▼] [Priority ▼]          │
│                                                          │
│  ┌──────────────────────────────────────────────────┐   │
│  │ AC broken                          [Submitted]   │   │
│  │ HVAC │ High │ Feb 9, 2026 │ Overdue              │   │
│  │                                     [Details →]   │   │
│  ├──────────────────────────────────────────────────┤   │
│  │ Security cameras not working        [Approved]    │   │
│  │ Security │ Medium │ Nov 8, 2025 │ Overdue         │   │
│  │                                     [Details →]   │   │
│  └──────────────────────────────────────────────────┘   │
│                                                          │
│  Stats: 37 total │ 33 submitted │ 2 approved │ 1 in-progress │
└──────────────────────────────────────────────────────────┘
```

### Tab: Documents

All documents related to this lease: the lease agreement, invoices, receipts, and agency-uploaded files.

```
┌──────────────────────────────────────────────────────────┐
│  Documents — LEASE-2024-001                              │
│                                                          │
│  [All] [Invoices (12)] [Receipts (11)] [Lease (1)]     │
│                                                          │
│  📄 Lease Agreement — Signed Jan 1, 2024                │
│     Villa Moderne à Almadies    [View] [Download PDF]   │
│                                                          │
│  📄 Rent Invoice — March 2026                           │
│     350,000 XOF │ Due Mar 1     [View] [Download PDF]   │
│                                                          │
│  📄 Payment Receipt — Feb 2026                          │
│     350,000 XOF │ Paid Feb 1    [View] [Download PDF]   │
│                                                          │
│  [← Previous]  Page 1 of 3  [Next →]                   │
└──────────────────────────────────────────────────────────┘
```

### New API Endpoints Required

| Endpoint | Purpose |
|----------|---------|
| `GET /rental/renters/me/documents` | Unified documents for renter (all leases) |
| `GET /rental/renters/me/documents?lease_id=...` | Documents filtered to a specific lease |
| `GET /rental/renters/me/documents/:id/download` | Pre-signed download URL |
| `GET /rental/renters/me/invoices` | Invoices from `financial.invoices` |
| `GET /rental/renters/me/leases/:id` | Single lease detail with unit info |

### Backend Changes

1. **`/me/home` response** — add unit details to lease objects:
   ```json
   {
     "leases": [{
       "lease_id": "...",
       "lease_number": "LEASE-2024-001",
       "unit_id": "...",
       "unit_number": "TST03-DEMO3-X",
       "unit_type": "apartment",
       "floor_number": 3,
       "bedrooms": 2,
       "bathrooms": 1,
       "total_area": 85.0,
       "property_id": "...",
       "property_name": "Villa Moderne à Almadies",
       "address": "Rue de la Corniche Ouest",
       "monthly_rent": 350000,
       "currency": "XOF",
       "payment_day": 1,
       "start_date": "2024-01-01",
       "end_date": "2024-12-31",
       "days_until_expiry": 277,
       "auto_renew": false
     }]
   }
   ```

2. **New `RenterDocumentRepository`** — same as Proposal A.

3. **Maintenance endpoint** — accept `unit_id` filter in addition to `property_id`:
   ```
   GET /rental/renters/me/maintenance?unit_id=...&status=...
   ```

4. **Payments endpoint** — accept `lease_id` filter (already supported).

### Pros & Cons

| Pros | Cons |
|------|------|
| Clean separation of concerns via tabs | Requires unit selector UI for multi-lease renters |
| Familiar tab pattern (already used in property detail view) | Tab navigation adds one click vs. Proposal A's inline approach |
| Each tab can have proper pagination/filtering | More API calls (one per tab switch) unless prefetched |
| Documents tab makes invoices immediately discoverable | Slightly more complex router setup (tab state in URL) |
| Unit-centric language ("My Unit") feels personal | Unit selector is unnecessary overhead for single-lease renters |

---

## Side-by-Side Comparison

| Dimension | Proposal A: "Lease Hub" | Proposal B: "My Unit" |
|-----------|------------------------|----------------------|
| **Primary entity** | Lease card (expandable) | Selected unit (tab bar) |
| **Navigation depth** | 1 level (flat) | 2 levels (nav + tabs) |
| **Sidebar items** | 5 | 4 |
| **Multi-lease handling** | Stacked cards | Unit selector dropdown |
| **Payment access** | Inline in lease card | Dedicated tab |
| **Invoice/receipt access** | Dedicated "Documents" page | Tab within dashboard |
| **Maintenance** | Dedicated page | Tab within dashboard |
| **API changes** | Moderate (enriched `/me/home` + new `/me/documents`) | Moderate (same + unit filter support) |
| **Mobile friendliness** | Scrollable cards (good) | Tab bar can overflow (needs swipe) |
| **Best for** | Renters who want a quick overview | Renters who want deep control per unit |
| **Closest analogy** | Banking app home screen | Airbnb trip detail page |

---

## Shared: Invoice Visibility Implementation

Both proposals require the same backend work to surface invoices:

### New Backend Endpoint: `GET /rental/renters/me/documents`

**Query parameters:**
- `lease_id` (optional) — filter by lease
- `type` (optional) — `invoice`, `receipt`, `lease_agreement`, `agency_document`
- `page`, `limit` — pagination

**Aggregation query** (simplified):

```sql
-- Invoices from financial schema
SELECT
    i.id::text AS document_id,
    'invoice' AS document_type,
    CONCAT('Rent Invoice — ', TO_CHAR(i.issued_at, 'Month YYYY')) AS title,
    i.total_amount AS amount,
    i.currency,
    i.status,
    i.issued_at AS document_date,
    i.lease_id::text,
    l.lease_number
FROM financial.invoices i
JOIN rental.leases l ON l.id = i.lease_id
WHERE i.renter_id = ?
  AND i.tenant_id = ?

UNION ALL

-- Payment receipts
SELECT
    rp.id::text,
    'receipt',
    CONCAT('Payment Receipt — ', TO_CHAR(rp.payment_date, 'Month YYYY')),
    rp.paid_amount,
    COALESCE(rp.amount_due->>'currency', 'XOF'),
    'generated',
    rp.payment_date,
    rp.lease_id::text,
    l.lease_number
FROM rental.rent_payments rp
JOIN rental.leases l ON l.id = rp.lease_id
WHERE l.renter_id = ?
  AND l.tenant_id = ?
  AND rp.receipt_url IS NOT NULL

UNION ALL

-- Lease agreements
SELECT
    l.id::text,
    'lease_agreement',
    CONCAT('Lease Agreement — ', l.lease_number),
    NULL,
    NULL,
    'signed',
    l.signed_at,
    l.id::text,
    l.lease_number
FROM rental.leases l
WHERE l.renter_id = ?
  AND l.tenant_id = ?
  AND l.contract_url IS NOT NULL

ORDER BY document_date DESC
LIMIT ? OFFSET ?
```

### New Backend Endpoint: `GET /rental/renters/me/documents/:id/download`

Returns a pre-signed S3 URL based on the document type:
- Invoice → generate/fetch PDF from `financial.invoices`
- Receipt → `rental.rent_payments.receipt_url`
- Lease → `rental.leases.contract_url`
- File → `files.files.storage_url` (with pre-signed generation)

### DataAccessMiddleware Update

Add to renter allowed paths:
```go
"/api/v1/rental/renters/me",          // ✅ Already present
"/api/v1/rental/renters/me/documents", // NEW
"/api/v1/rental/renters/me/invoices",  // NEW
```

---

## Shared: Unit-Level Data Enrichment

Both proposals need unit details in lease responses. Current SQL joins `property.properties` but only returns `unit_number`. Enrichment needed:

```sql
-- Add to lease queries
u.unit_type,
u.floor_number,
u.bedrooms,
u.bathrooms,
u.total_area,
u.furnishing
```

And for maintenance creation, the `unit_id` from the renter's lease should be auto-populated (not requiring the renter to know/select it manually).

---

## Recommendation

**Proposal B ("My Unit")** is recommended for MAAGI because:

1. The tab pattern is already implemented in the property detail view — the frontend team is familiar with it.
2. Tab-based navigation keeps the renter on one page while exploring different aspects of their lease, reducing cognitive load.
3. The unit selector gracefully handles the multi-lease edge case without cluttering the default single-lease experience (hide the selector when there's only one lease).
4. Documents tab within the dashboard means invoices are always one click away — not buried in a separate navigation item.
5. Each tab can independently paginate/filter without affecting the others.

However, Proposal A's "urgency banner" pattern (showing overdue/upcoming payments prominently) should be incorporated into Proposal B's overview tab as a priority callout.

---

## Implementation Phases

### Phase 1: Backend — Documents & Unit Enrichment
- [ ] Create `RenterDocumentRepository` with aggregated query
- [ ] Add `GET /rental/renters/me/documents` endpoint + handler
- [ ] Add `GET /rental/renters/me/documents/:id/download` endpoint
- [ ] Enrich lease response with unit details (bedrooms, floor, area, type)
- [ ] Add `unit_id` filter to `/me/maintenance` endpoint
- [ ] Update DataAccessMiddleware for new paths
- [ ] Update OpenAPI spec

### Phase 2: Frontend — Dashboard Restructure
- [ ] Implement lease summary card with unit details
- [ ] Implement tab bar component (Overview, Payments, Maintenance, Documents)
- [ ] Wire Overview tab to `/me/home` with urgency banner
- [ ] Wire Payments tab to `/me/payments?lease_id=...` with receipt links
- [ ] Wire Maintenance tab to `/me/maintenance?unit_id=...`
- [ ] Wire Documents tab to `/me/documents?lease_id=...`
- [ ] Add unit selector for multi-lease renters

### Phase 3: Polish
- [ ] i18n for all new strings (EN + FR)
- [ ] Loading skeletons per tab
- [ ] Mobile-responsive tab bar (swipeable)
- [ ] E2E tests for document download flow
- [ ] Remove legacy payment/maintenance sub-views that are now tabs

---

## Key Files to Modify

| File | Change |
|------|--------|
| `renter_portal_repository.go` | Add document aggregation query, enrich lease with unit fields |
| `renter_portal_handler.go` | Add GetMyDocuments, DownloadDocument handlers |
| `renter_portal_routes.go` | Register `/me/documents` and `/me/documents/:id/download` |
| `renter_portal_service.go` | Add document service methods |
| `data_access.go` | Add new paths to renter allowed list |
| `openapi.yaml` | Add document endpoint specs |
| `renterService.ts` | Add `getMyDocuments()`, `downloadDocument()` methods |
| `RenterDashboardView.vue` | Restructure to tab-based layout |
| `renterService.ts` | Update response type interfaces for unit fields |
