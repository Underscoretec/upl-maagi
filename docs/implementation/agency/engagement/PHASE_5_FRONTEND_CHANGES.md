# Phase 5: Engagement Frontend — Proposed Changes

**Date:** February 13, 2026
**Status:** Awaiting Approval
**Depends on:** Phase 5a (Standalone CRUD UI — completed), Tax-Only Proposal Section 6.12

---

## 1. Summary of Proposed Changes

Three categories of changes are proposed:

| # | Change | Scope | Risk |
|---|--------|-------|------|
| A | Move "Engagements" out of Leasing in sidebar | Navigation only | Low |
| B | Fix detail view UUIDs + add owner column back to table | Already done (code committed) | None |
| C | Property Detail: Engagement-aware tabs (from Tax Proposal 6.12) | PropertyDetailView + new tab component | Medium |

---

## 2. Change A: Sidebar Navigation Placement

### Problem

Engagements are currently nested under **Leasing**, but an engagement can be of type `rental`, `sales`, or `tax`. Placing it under Leasing implies engagements are rental-only.

### Recommendation: Move to **Portfolio** section

**Rationale:** An engagement represents the formal mandate between the agency and a property owner. It is a portfolio-level concept — it defines *what services* the agency provides for each property. This sits naturally alongside Owners, Properties, and Sales Listings.

```
Portfolio
  ├─ Property Owners
  ├─ Properties
  ├─ Engagements        ← moved here
  └─ Sales Listings
```

**Alternative considered: Top-level item** — Adding a standalone "Mandates" or "Engagements" section at the same level as Portfolio/Leasing/Finance. Rejected because it would add visual clutter for a concept that's closely tied to the property-owner relationship, which lives in Portfolio.

### Files to modify

- `StableEnhancedNavigation.vue` — move `<router-link>` from Leasing to Portfolio section
- `AdaptiveNavigation.vue` — move subsection config from `leasing` group to `portfolio` group

---

## 3. Change B: Human-Readable Names (Already Done)

### What was done

- **Backend:** `EngagementRepository.List()` and `FindByID()` now JOIN `property.properties` and `owner.owners` to return `property_title` and `owner_name` in the API response.
- **Frontend types:** Added `property_title` and `owner_name` optional fields to `Engagement` interface.
- **Table:** Displays property title and owner name (falls back to truncated UUID if names unavailable).
- **Detail view:** Property card and Owner card now show names instead of UUIDs.

No further action needed — already committed.

---

## 4. Change C: Property Detail — Engagement-Driven Tabs (from Tax Proposal 6.12)

### Current State

The Property Detail page has 7 **static, module-driven** tabs:

```
[ Overview ] [ Units ] [ Leases ] [ Financials ] [ Renters ] [ Maintenance ] [ Documents ]
```

Every property shows all 7 tabs regardless of what the agency actually manages for that property.

### Target State (from Tax Proposal 6.12.1)

The tabs become **engagement-driven**. Each engagement that exists for a property becomes a tab:

```
Property: Residence Keur Gorgui
[ Overview ] [ Rental ] [ Tax ]
```

Or for a property with all three engagement types:

```
Property: 123 Avenue Bourguiba
[ Overview ] [ Rental ] [ Tax ] [ Sales ] [ Documents ]
```

**Tabs are the engagements themselves**, not a wrapper around them.

### What Each Engagement Tab Contains

The existing module-driven tabs get **redistributed** into their respective engagement tab:

#### Rental Tab (replaces: Units, Leases, Renters, Maintenance, partial Financials)

```
┌─────────────────────────────────────────────────────────┐
│  Rental Engagement            ● Active    Commission: 5% │
├─────────────────────────────────────────────────────────┤
│                                                         │
│  ┌─ Units & Occupancy ─────────────────────────────┐    │
│  │  Unit A1: Occupied (Lease #L-2024-001)          │    │
│  │  Unit A2: Vacant                                │    │
│  │  Unit A3: Occupied (Lease #L-2024-003)          │    │
│  └─────────────────────────────────────────────────┘    │
│                                                         │
│  ┌─ Active Leases ─────────────────────────────────┐    │
│  │  #L-2024-001  Koné Amadou     150,000 XOF/mo   │    │
│  │  #L-2024-003  Diallo Fatou    200,000 XOF/mo   │    │
│  └─────────────────────────────────────────────────┘    │
│                                                         │
│  ┌─ Renters ───────────────────────────────────────┐    │
│  │  Koné Amadou    Active    Since Jan 2024        │    │
│  │  Diallo Fatou   Active    Since Mar 2024        │    │
│  └─────────────────────────────────────────────────┘    │
│                                                         │
│  ┌─ Rent Ledger (filtered to this engagement) ─────┐    │
│  │  Jan 2026: +150,000 (Koné) +200,000 (Diallo)   │    │
│  │  Commission: -17,500                            │    │
│  └─────────────────────────────────────────────────┘    │
│                                                         │
│  ┌─ Maintenance Requests ──────────────────────────┐    │
│  │  #MR-001  Plumbing leak  Unit A1  In Progress   │    │
│  └─────────────────────────────────────────────────┘    │
│                                                         │
└─────────────────────────────────────────────────────────┘
```

#### Tax Tab (replaces: Tax Center content when scoped to this property)

```
┌─────────────────────────────────────────────────────────┐
│  Tax Engagement               ● Active    Commission: 3% │
├─────────────────────────────────────────────────────────┤
│                                                         │
│  ┌─ Tax Account ───────────────────────────────────┐    │
│  │  NCC: NCC-2024-123456                           │    │
│  │  Jurisdiction: Côte d'Ivoire                    │    │
│  │  Management: Agency-managed                     │    │
│  └─────────────────────────────────────────────────┘    │
│                                                         │
│  ┌─ Assessed Value ────────────────────────────────┐    │
│  │  Current: 45,000,000 XOF                        │    │
│  │  Last assessment: 2025                          │    │
│  └─────────────────────────────────────────────────┘    │
│                                                         │
│  ┌─ Tax Payments ──────────────────────────────────┐    │
│  │  2026 Q1: 125,000 XOF  Paid                    │    │
│  │  2026 Q2: 125,000 XOF  Due Mar 31              │    │
│  └─────────────────────────────────────────────────┘    │
│                                                         │
│  ┌─ Filing History ────────────────────────────────┐    │
│  │  2025 Annual: Filed Dec 2025                    │    │
│  │  2024 Annual: Filed Dec 2024                    │    │
│  └─────────────────────────────────────────────────┘    │
│                                                         │
│  ┌─ Agency Service Fees (filtered to this eng.) ───┐    │
│  │  Tax filing fee: 15,000 XOF                     │    │
│  │  Assessment appeal: 25,000 XOF                  │    │
│  └─────────────────────────────────────────────────┘    │
│                                                         │
└─────────────────────────────────────────────────────────┘
```

#### Sales Tab (replaces: Sales Listing content when scoped to this property)

```
┌─────────────────────────────────────────────────────────┐
│  Sales Engagement             ● Active    Commission: 5% │
├─────────────────────────────────────────────────────────┤
│                                                         │
│  ┌─ Listing Details ───────────────────────────────┐    │
│  │  Asking price: 85,000,000 XOF                   │    │
│  │  Listed: Jan 15, 2026                           │    │
│  │  Status: Active                                 │    │
│  └─────────────────────────────────────────────────┘    │
│                                                         │
│  ┌─ Viewings ──────────────────────────────────────┐    │
│  │  Feb 10: M. Traoré — Interested                 │    │
│  │  Feb 05: Mme Bamba — Not interested             │    │
│  └─────────────────────────────────────────────────┘    │
│                                                         │
│  ┌─ Offers ────────────────────────────────────────┐    │
│  │  (none yet)                                     │    │
│  └─────────────────────────────────────────────────┘    │
│                                                         │
└─────────────────────────────────────────────────────────┘
```

### Can this be done without ripping apart PropertyDetailView?

**Yes.** The approach is a **tab source swap**, not a rewrite:

1. The existing tab infrastructure (tab bar + content area) stays identical
2. The `tabs` array changes from static to **computed** — built dynamically from the property's engagements
3. The existing tab components (`PropertyLeasesTab`, `PropertyUnitsTab`, etc.) are **reused as-is** inside engagement tabs
4. The `Overview` and `Documents` tabs remain standalone (not engagement-scoped)

#### How the tab array changes

**Before (static):**
```typescript
const tabs = [
  { id: 'overview', label: '...', icon: InformationCircleIcon },
  { id: 'units', label: '...', icon: BuildingOfficeIcon },
  { id: 'leases', label: '...', icon: DocumentTextIcon },
  { id: 'financials', label: '...', icon: CurrencyDollarIcon },
  { id: 'renters', label: '...', icon: UserGroupIcon },
  { id: 'maintenance', label: '...', icon: WrenchScrewdriverIcon },
  { id: 'documents', label: '...', icon: DocumentTextIcon }
]
```

**After (dynamic):**
```typescript
const tabs = computed(() => {
  const staticTabs = [
    { id: 'overview', label: 'Overview', icon: InformationCircleIcon }
  ]

  // Dynamic engagement tabs — one per engagement that exists for this property
  const engagementTabs = propertyEngagements.value.map(eng => ({
    id: `engagement-${eng.engagement_type}`,
    label: formatEngagementTabLabel(eng),   // "Rental", "Tax", "Sales"
    icon: engagementTypeIcon(eng),          // HomeIcon, BuildingLibraryIcon, CurrencyDollarIcon
    engagement: eng,                        // pass engagement data to tab content
    statusBadge: eng.status                 // shown as badge on tab
  }))

  const endTabs = [
    { id: 'documents', label: 'Documents', icon: DocumentTextIcon }
  ]

  return [...staticTabs, ...engagementTabs, ...endTabs]
})
```

#### How the tab content renders

Each engagement tab renders the appropriate existing sub-components:

```vue
<!-- Tab Content -->
<div class="p-6">
  <PropertyOverviewTab v-if="activeTab === 'overview'" :property="property" />

  <!-- Engagement tabs: render the right content per type -->
  <PropertyRentalEngagementTab
    v-else-if="activeTab === 'engagement-rental'"
    :property="property"
    :engagement="activeEngagement"
  />
  <PropertyTaxEngagementTab
    v-else-if="activeTab === 'engagement-tax'"
    :property="property"
    :engagement="activeEngagement"
  />
  <PropertySalesEngagementTab
    v-else-if="activeTab === 'engagement-sales'"
    :property="property"
    :engagement="activeEngagement"
  />

  <PropertyDocumentsTab v-else-if="activeTab === 'documents'" :property="property" />
</div>
```

The **Rental** engagement tab internally composes the existing components:

```vue
<!-- PropertyRentalEngagementTab.vue -->
<template>
  <div class="space-y-6">
    <!-- Engagement header with status + commission -->
    <EngagementHeader :engagement="engagement" />

    <!-- Reuse existing tab components, scoped to this engagement -->
    <PropertyUnitsTab :property="property" />
    <PropertyLeasesTab :property="property" :engagement-id="engagement.id" />
    <PropertyRentersTab :property="property" />
    <PropertyFinancialsTab :property="property" :engagement-id="engagement.id" />
    <PropertyMaintenanceTab :property="property" />
  </div>
</template>
```

The key insight: the existing tab components render as **sections within** the engagement tab, not as separate tabs. No wrapper layer — the engagement IS the tab.

### Implementation Plan

#### Phase 1: Wire up dynamic tabs (this change)

| Step | File | Change |
|------|------|--------|
| 1 | `PropertyDetailView.vue` | Replace static `tabs` with computed tabs based on engagements |
| 2 | `PropertyRentalEngagementTab.vue` | **New** — composes existing Units/Leases/Renters/Financials/Maintenance |
| 3 | `PropertyTaxEngagementTab.vue` | **New** — Tax account, payments, filing history sections |
| 4 | `PropertySalesEngagementTab.vue` | **New** — Listing details, viewings, offers sections |
| 5 | `EngagementHeader.vue` | **New** — shared header with status badge, commission, dates |
| 6 | `engagementApi.getByProperty()` | Already exists — used to fetch engagements on mount |

#### Phase 2: Engagement-scoped filtering (follow-up)

Pass `engagement_id` down to existing tab components so they filter their data:
- `PropertyLeasesTab` only shows leases linked to this engagement
- `PropertyFinancialsTab` filters ledger entries by engagement_id
- `PropertyMaintenanceTab` filters maintenance requests by engagement_id

This requires the existing tab components to accept an optional `engagement-id` prop and pass it to their API calls. The backend already has `engagement_id` on leases, renter accounts, and ledger entries (added in migration `20260220000001`).

#### Phase 3: Fallback for properties with no engagements

If a property has zero engagements (legacy data, not yet imported), fall back to the current static tabs so the UI doesn't break:

```typescript
if (propertyEngagements.value.length === 0) {
  // Legacy mode: show all static tabs
  return [overview, units, leases, financials, renters, maintenance, documents]
}
// Engagement mode: show dynamic tabs
return [overview, ...engagementTabs, documents]
```

---

## 5. Files Changed / To Change

### Already Done (Change A — Navigation Move)

| File | Change |
|------|--------|
| `StableEnhancedNavigation.vue` | Moved Engagements from Leasing to Portfolio |
| `AdaptiveNavigation.vue` | Moved engagements subsection from leasing to portfolio group |

### Already Done (Change B — Human-Readable Names)

| File | Change |
|------|--------|
| `engagement/domain/engagement.go` | Added `PropertyTitle`, `OwnerName` transient fields |
| `engagement/application/services/engagement_service.go` | Added fields to DTO + `toResponse()` |
| `engagement/infrastructure/repositories/engagement_repository.go` | JOINs in `List()` and `FindByID()` |
| `frontend/.../types/engagement.ts` | Added `property_title`, `owner_name` |
| `frontend/.../EngagementTable.vue` | Shows names, owner column restored |
| `frontend/.../EngagementDetailView.vue` | Shows names in property/owner cards |

### Pending Approval (Change C — Engagement-Driven Tabs)

| File | Change |
|------|--------|
| `PropertyDetailView.vue` | Static tabs → computed dynamic tabs from engagements |
| `PropertyRentalEngagementTab.vue` | **New** — composes existing sub-components as sections |
| `PropertyTaxEngagementTab.vue` | **New** — tax account, payments, filing history |
| `PropertySalesEngagementTab.vue` | **New** — listing, viewings, offers |
| `EngagementHeader.vue` | **New** — shared engagement status/commission header |
| `locales/enhanced/en/properties.json` | Tab label keys for engagement types |
| `locales/enhanced/fr/properties.json` | French translations |

---

## 6. Verification

After all changes:

1. `/engagements` — table shows property titles and owner names
2. Click an engagement — detail view shows human-readable names
3. Engagements appears under **Portfolio** in sidebar (not Leasing)
4. Property with rental + tax engagements → shows `[ Overview ] [ Rental ] [ Tax ] [ Documents ]`
5. Rental tab → shows Units, Leases, Renters, Financials, Maintenance as sections
6. Tax tab → shows Tax Account, Payments, Filing History as sections
7. Property with no engagements → falls back to all static tabs (legacy mode)
