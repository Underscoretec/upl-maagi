# Lease Information UI Proposals for Agency Dashboard

**Date**: January 13, 2026
**Author**: Claude Code
**Status**: Proposal
**Version**: 1.0

## Executive Summary

This document presents three distinct UI approaches for presenting lease information in the agency dashboard with full bidirectional entity navigation between Renters ↔ Leases ↔ Units ↔ Properties. All proposals support the 83 existing leases in the database and leverage existing backend APIs.

## Context

### Current State
- **Backend APIs Available**:
  - `GET /api/v1/leases` - List all leases with filtering
  - `GET /api/v1/leases/active` - Active leases only
  - `GET /api/v1/leases/:id` - Single lease detail
- **Database**: 83 leases with property, unit, and renter associations
- **Frontend Gaps**:
  - No dedicated "all leases" view
  - PropertyUnitsTab shows units but no lease/renter info
  - PropertyRentersTab has placeholder content
  - No lease navigation from renter views

### Data Structure
```typescript
interface Lease {
  id: string
  propertyId: string
  propertyName?: string
  propertyAddress?: string
  unitId?: string              // For multi-unit properties
  unitNumber?: string          // e.g., "Apt 2B"
  renterId?: string            // Primary renter
  renterName?: string
  renterEmail?: string
  startDate: string
  endDate: string
  rentAmount: number
  securityDeposit: number
  status: LeaseStatus          // draft, pending_approval, active, expiring_soon, expired, terminated
  type: LeaseType              // residential, commercial, short_term, etc.
  parties?: LeaseParty[]       // Co-renters, guarantors
}
```

## Critical Requirement: Full Entity Navigation

All solutions MUST support seamless bidirectional navigation:

```
┌─────────┐     ┌─────────┐     ┌─────────┐     ┌────────────┐
│ Renter  │────▶│  Lease  │────▶│  Unit   │────▶│  Property  │
│ Detail  │◀────│ Detail  │◀────│  Card   │◀────│   Detail   │
└─────────┘     └─────────┘     └─────────┘     └────────────┘
```

**Navigation Examples**:
1. **From Renter**: View renter → See their lease(s) → Click lease → View lease details → Navigate to unit → Navigate to property
2. **From Property**: View property → See units → See lease on unit → Click to view lease → Navigate to renter
3. **From Unit**: View unit card → See current lease badge → Click to view lease → Navigate to renter or property
4. **From Lease**: View lease → Navigate to property/unit hierarchy OR navigate down to renter details

---

## Approach 1: Dedicated Lease Management Page (Hub Model)

### Overview
Create a centralized "Leases" section as a primary navigation item in the agency dashboard, serving as the hub for all lease-related operations.

### Layout Description

```
┌──────────────────────────────────────────────────────────────┐
│  Agency Dashboard → Leases                                    │
├──────────────────────────────────────────────────────────────┤
│                                                                │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │ Statistics Cards                                          │ │
│  ├────────────┬────────────┬────────────┬────────────┬─────┤ │
│  │ Total: 83  │ Active: 67 │ Expiring: 8│ Draft: 5   │ ... │ │
│  └────────────┴────────────┴────────────┴────────────┴─────┘ │
│                                                                │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │ Filters & Search                                         │ │
│  │ [Status ▼] [Type ▼] [Property ▼] [Renter ▼] [Search...] │ │
│  └─────────────────────────────────────────────────────────┘ │
│                                                                │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │ Lease List (Table/Card View Toggle)                      │ │
│  ├───────────────────────────────────────────────────────────┤
│  │ ⚡ LSE-20260101-12345        [Active] [Residential]       │
│  │   🏠 Property: Downtown Loft A → 📍 Unit 2B               │
│  │   👤 Renter: John Smith → john@example.com                │
│  │   💰 $2,500/month | 📅 Jan 1, 2026 - Dec 31, 2026        │
│  │   [View Details] [View Property] [View Renter]            │
│  ├───────────────────────────────────────────────────────────┤
│  │ ⚡ LSE-20251215-67890        [Expiring Soon] [Commercial] │
│  │   🏠 Property: Office Tower → 📍 Suite 305                │
│  │   👤 Renter: Tech Startup Inc → contact@tech.com         │
│  │   💰 $4,200/month | 📅 Dec 15, 2025 - Feb 15, 2026       │
│  │   ⚠️ Expires in 32 days                                   │
│  │   [View Details] [Renew] [View Property] [View Renter]   │
│  └───────────────────────────────────────────────────────────┘
│                                                                │
│  Pagination: [< 1 2 3 ... 9 >]                               │
└──────────────────────────────────────────────────────────────┘
```

### Navigation Flow Diagram

```
┌──────────────────────────────────────────────────────────────┐
│                    Lease Hub (Central)                        │
│                                                                │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │ Lease Detail View                                        │ │
│  │                                                           │ │
│  │  Header:                                                  │ │
│  │  ┌─────────────────────────────────────────────────────┐ │ │
│  │  │ [← Back] LSE-20260101-12345            [Edit] [⋮]   │ │ │
│  │  └─────────────────────────────────────────────────────┘ │ │
│  │                                                           │ │
│  │  Navigation Breadcrumbs:                                  │ │
│  │  ┌─────────────────────────────────────────────────────┐ │ │
│  │  │ 🏠 Downtown Loft A > 📍 Unit 2B > 👤 John Smith     │ │ │
│  │  │ [Click property] [Click unit] [Click renter]         │ │ │
│  │  └─────────────────────────────────────────────────────┘ │ │
│  │                                                           │ │
│  │  Quick Actions:                                           │ │
│  │  ┌──────────────────────────────────────────────────┐   │ │
│  │  │ [🏠 View Property Detail] [📍 View Unit]         │   │ │
│  │  │ [👤 View Renter Profile] [📄 View Documents]     │   │ │
│  │  └──────────────────────────────────────────────────┘   │ │
│  │                                                           │ │
│  │  Tabs: [Overview] [Payments] [Documents] [History]       │ │
│  │                                                           │ │
│  └─────────────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────────┘
         │                    │                    │
         ▼                    ▼                    ▼
┌────────────────┐   ┌────────────────┐   ┌────────────────┐
│ Property Detail│   │  Unit Detail   │   │ Renter Detail  │
│  (with leases) │   │ (with lease)   │   │ (with leases)  │
└────────────────┘   └────────────────┘   └────────────────┘
```

### Component Structure

```typescript
// New Components
src/features/leases/
├── views/
│   ├── LeaseListView.vue              // Main lease hub page
│   ├── LeaseDetailView.vue            // Detailed lease view
│   └── LeaseCreateView.vue            // Create new lease
├── components/
│   ├── LeaseCard.vue                  // Individual lease card
│   ├── LeaseTable.vue                 // Tabular lease list
│   ├── LeaseFilters.vue               // Filtering component
│   ├── LeaseStatistics.vue            // Stats dashboard
│   ├── LeaseStatusBadge.vue           // Status indicator
│   ├── LeaseNavigationBreadcrumb.vue  // Entity navigation
│   ├── LeaseQuickActions.vue          // Quick nav buttons
│   └── forms/
│       ├── LeaseBasicForm.vue
│       ├── LeaseTermsForm.vue
│       └── LeasePartyForm.vue
├── composables/
│   ├── useLease.ts                    // Lease CRUD operations
│   ├── useLeaseNavigation.ts          // Navigation helpers
│   └── useLeaseFilters.ts             // Filter management

// Enhanced Existing Components
src/features/properties/
└── components/
    └── tabs/
        ├── PropertyUnitsTab.vue       // Add lease info to units
        └── PropertyRentersTab.vue     // Show lease associations

src/features/renters/
└── views/
    └── RenterDetailView.vue           // Add lease section
```

### Routes

```typescript
// New routes in router/index.ts
{
  path: '/agency/leases',
  name: 'agency-leases',
  component: () => import('@/features/leases/views/LeaseListView.vue'),
  meta: {
    title: 'Lease Management',
    requiresAuth: true,
    uiProfile: 'AGENCY_DASHBOARD'
  }
},
{
  path: '/agency/leases/:id',
  name: 'lease-detail',
  component: () => import('@/features/leases/views/LeaseDetailView.vue'),
  meta: {
    title: 'Lease Details',
    requiresAuth: true
  }
},
{
  path: '/agency/leases/create',
  name: 'lease-create',
  component: () => import('@/features/leases/views/LeaseCreateView.vue'),
  meta: {
    title: 'Create Lease',
    requiresAuth: true
  }
}
```

### Navigation Implementation Example

```typescript
// useLease Navigation.ts
import { useRouter } from 'vue-router'
import type { Lease } from '@/types/lease'

export function useLeaseNavigation() {
  const router = useRouter()

  // Navigate to entities from lease
  const navigateToProperty = (lease: Lease) => {
    router.push({
      name: 'properties-detail',
      params: { id: lease.propertyId }
    })
  }

  const navigateToUnit = (lease: Lease) => {
    if (!lease.unitId) return
    router.push({
      name: 'properties-detail',
      params: { id: lease.propertyId },
      query: { tab: 'units', unit: lease.unitId }
    })
  }

  const navigateToRenter = (lease: Lease) => {
    if (!lease.renterId) return
    router.push({
      name: 'renters-detail',
      params: { id: lease.renterId }
    })
  }

  // Navigate to lease from other entities
  const navigateToLease = (leaseId: string) => {
    router.push({
      name: 'lease-detail',
      params: { id: leaseId }
    })
  }

  return {
    navigateToProperty,
    navigateToUnit,
    navigateToRenter,
    navigateToLease
  }
}
```

### Pros
- ✅ **Clear Information Architecture**: Single source of truth for all leases
- ✅ **Scalability**: Handles 83+ leases efficiently with pagination
- ✅ **Advanced Filtering**: Multiple filter criteria for complex queries
- ✅ **Full Navigation**: Explicit navigation buttons to all related entities
- ✅ **Bulk Operations**: Easy to add bulk actions (export, mass renewal, etc.)
- ✅ **User Familiarity**: Follows standard ERP/CRM patterns
- ✅ **Analytics Ready**: Statistics dashboard provides insights
- ✅ **Permission Control**: Easy to gate access at page level

### Cons
- ⚠️ **Extra Navigation Step**: Users must go to dedicated page vs. inline views
- ⚠️ **Development Effort**: Requires new views and comprehensive components
- ⚠️ **Menu Clutter**: Adds another top-level navigation item
- ⚠️ **Context Switching**: Moving between pages may feel disjointed

### Implementation Complexity
**Medium-High** (6-8 days)
- 2 days: Core lease list and detail views
- 1 day: Create/edit forms
- 1 day: Filters and statistics
- 2 days: Navigation integration across entities
- 1 day: Responsive design and testing

---

## Approach 2: Contextual Tabs with Lease Modal (Integrated Model)

### Overview
Integrate lease information directly into existing property and renter views using enhanced tabs, with a reusable modal for lease details. No dedicated lease page required.

### Layout Description

#### Property Detail View - Enhanced Renters Tab

```
┌──────────────────────────────────────────────────────────────┐
│  Property: Downtown Loft A                                    │
├──────────────────────────────────────────────────────────────┤
│  Tabs: [Overview] [Units] → [Leases & Renters] ← [Documents] │
├──────────────────────────────────────────────────────────────┤
│                                                                │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │ Active Leases (3)                                        │ │
│  ├─────────────────────────────────────────────────────────┤ │
│  │ ┌─────────────────────────────────────────────────────┐ │ │
│  │ │ 📍 Unit 2B                      [Active] [Expires...] │ │ │
│  │ │ ⚡ LSE-20260101-12345                                  │ │ │
│  │ │ 👤 John Smith (john@example.com)                     │ │ │
│  │ │ 💰 $2,500/month | 📅 Jan 1 - Dec 31, 2026            │ │ │
│  │ │ [View Lease] [View Renter] [Contact]                 │ │ │
│  │ └─────────────────────────────────────────────────────┘ │ │
│  │ ┌─────────────────────────────────────────────────────┐ │ │
│  │ │ 📍 Unit 3A                      [Expiring Soon]       │ │ │
│  │ │ ⚡ LSE-20251201-67890           ⚠️ 45 days left       │ │ │
│  │ │ 👤 Jane Doe (jane@example.com)                       │ │ │
│  │ │ 💰 $2,800/month | 📅 Dec 1, 2025 - Mar 1, 2026       │ │ │
│  │ │ [View Lease] [Renew] [View Renter]                   │ │ │
│  │ └─────────────────────────────────────────────────────┘ │ │
│  └─────────────────────────────────────────────────────────┘ │
│                                                                │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │ Vacant Units (1)                                         │ │
│  ├─────────────────────────────────────────────────────────┤ │
│  │ 📍 Unit 1C         [Available]    [+ Create Lease]      │ │
│  └─────────────────────────────────────────────────────────┘ │
│                                                                │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │ Lease History (2)                                        │ │
│  │ [Show Previous Leases ▼]                                 │ │
│  └─────────────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────────┘
```

#### Renter Detail View - Enhanced Lease Section

```
┌──────────────────────────────────────────────────────────────┐
│  Renter: John Smith (john@example.com)                        │
├──────────────────────────────────────────────────────────────┤
│  [Profile] [Contact] [Documents] [Payment History]            │
├──────────────────────────────────────────────────────────────┤
│                                                                │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │ Current Lease                                            │ │
│  ├─────────────────────────────────────────────────────────┤ │
│  │ ⚡ LSE-20260101-12345                    [Active]        │ │
│  │ 🏠 Property: Downtown Loft A → 📍 Unit 2B              │ │
│  │ 💰 $2,500/month | 📅 Jan 1 - Dec 31, 2026               │ │
│  │                                                           │ │
│  │ [View Full Lease] [View Property] [View Unit]           │ │
│  └─────────────────────────────────────────────────────────┘ │
│                                                                │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │ Lease History (2 previous)         [View All ▼]         │ │
│  │ • LSE-20250101-11111 (Expired)     [View Details]       │ │
│  │ • LSE-20240101-00001 (Completed)   [View Details]       │ │
│  └─────────────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────────┘
```

#### Lease Detail Modal (Reusable)

```
┌──────────────────────────────────────────────────────────────┐
│  Lease Details                                          [✕]   │
├──────────────────────────────────────────────────────────────┤
│                                                                │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │ Navigation Breadcrumb                                    │ │
│  │ 🏠 Downtown Loft A > 📍 Unit 2B > 👤 John Smith         │ │
│  │ [View Property] [View Unit] [View Renter Profile]       │ │
│  └─────────────────────────────────────────────────────────┘ │
│                                                                │
│  ⚡ LSE-20260101-12345                                        │
│  [Active] [Residential] [Auto-Renew: Yes]                    │
│                                                                │
│  ┌──────────────┬──────────────┬──────────────┐             │
│  │ Start Date   │ End Date     │ Monthly Rent │             │
│  │ Jan 1, 2026  │ Dec 31, 2026 │ $2,500       │             │
│  └──────────────┴──────────────┴──────────────┘             │
│                                                                │
│  Tabs: [Terms] [Payments] [Parties] [Documents] [History]    │
│                                                                │
│  [Content based on selected tab...]                           │
│                                                                │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │ Actions:                                                 │ │
│  │ [Edit Lease] [Renew] [Terminate] [Export PDF]           │ │
│  └─────────────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────────┘
```

### Navigation Flow Diagram

```
┌────────────────┐          ┌────────────────┐
│ Property View  │          │  Renter View   │
│                │          │                │
│ [Leases Tab]   │          │ [Lease Card]   │
└───────┬────────┘          └───────┬────────┘
        │                           │
        └─────────┬─────────────────┘
                  ▼
          ┌────────────────┐
          │  Lease Modal   │
          │  (Overlay)     │
          │                │
          │ [🏠 Property]  │──────▶ Property Detail
          │ [📍 Unit]      │──────▶ Unit (scrolls to unit in property)
          │ [👤 Renter]    │──────▶ Renter Detail
          └────────────────┘
```

### Component Structure

```typescript
// New Components
src/features/leases/
├── components/
│   ├── LeaseDetailModal.vue           // Reusable modal
│   ├── LeaseCard.vue                  // Compact lease card
│   ├── LeaseListSection.vue           // List of leases
│   ├── LeaseNavigationBreadcrumb.vue  // Entity breadcrumb
│   ├── LeaseQuickStats.vue            // Mini statistics
│   └── forms/
│       └── LeaseQuickCreateForm.vue   // Inline create form

// Enhanced Components
src/features/properties/
└── components/
    └── tabs/
        └── PropertyLeasesRentersTab.vue  // Combined leases + renters

src/features/renters/
├── components/
│   └── RenterLeaseSection.vue         // Lease info card
└── views/
    └── RenterDetailView.vue           // Enhanced with leases
```

### Routes
```typescript
// No new top-level routes needed
// Uses query parameters for modal state
// Example: /properties/123?lease=abc-def (opens lease modal)
```

### Pros
- ✅ **Contextual Discovery**: Lease info appears where it's relevant
- ✅ **Reduced Navigation**: Users stay in their current context
- ✅ **No Menu Clutter**: No new top-level navigation item
- ✅ **Faster Access**: One click to see lease from property/renter
- ✅ **Reusable Modal**: Single LeaseDetailModal used everywhere
- ✅ **Responsive**: Modal works well on mobile

### Cons
- ⚠️ **Limited Filtering**: Harder to search across all leases
- ⚠️ **No Global View**: No single page showing all leases
- ⚠️ **Discovery Issues**: Users may not find lease features easily
- ⚠️ **Bulk Operations**: Difficult to perform actions on multiple leases
- ⚠️ **Analytics**: No dedicated stats dashboard
- ⚠️ **URL Sharing**: Modal state harder to deep-link

### Implementation Complexity
**Medium** (4-6 days)
- 2 days: Lease detail modal and card components
- 1 day: Enhance PropertyLeasesRentersTab
- 1 day: Enhance RenterDetailView with lease section
- 1 day: Navigation integration and breadcrumbs
- 1 day: Testing and responsive design

---

## Approach 3: Hybrid Dashboard Widgets (Dashboard-Centric Model)

### Overview
Add lease widgets to the main agency dashboard for at-a-glance monitoring, with drill-down capabilities to both dedicated lease views and contextual integrations.

### Layout Description

#### Enhanced Agency Dashboard

```
┌──────────────────────────────────────────────────────────────┐
│  Agency Dashboard                             [Last 30 days ▼]│
├──────────────────────────────────────────────────────────────┤
│                                                                │
│  ┌────────────┬────────────┬────────────┬────────────┐       │
│  │ Revenue    │ Properties │ Active     │ Occupancy  │       │
│  │ $206,500   │ 42         │ Renters 67 │ 89.3%      │       │
│  └────────────┴────────────┴────────────┴────────────┘       │
│                                                                │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │ 📊 Lease Overview                    [View All Leases →]│ │
│  ├─────────────────────────────────────────────────────────┤ │
│  │ ┌──────────┬──────────┬──────────┬──────────┐          │ │
│  │ │ Active   │ Expiring │ Expired  │ Draft    │          │ │
│  │ │ 67       │ 8        │ 3        │ 5        │          │ │
│  │ └──────────┴──────────┴──────────┴──────────┘          │ │
│  │                                                           │ │
│  │ Recent Activity:                                         │ │
│  │ • Lease LSE-001 renewed (Downtown Loft A - Unit 2B)     │ │
│  │ • New lease LSE-083 created (Office Tower - Suite 305)  │ │
│  │ • Lease LSE-042 expires in 7 days ⚠️                    │ │
│  └─────────────────────────────────────────────────────────┘ │
│                                                                │
│  ┌─────────────────────────────┬─────────────────────────────┐
│  │ ⚠️ Expiring Soon (8)        │ 📅 Recent Renewals (5)      │
│  ├─────────────────────────────┼─────────────────────────────┤
│  │ LSE-042                     │ LSE-001                     │
│  │ Office Suite 305            │ Downtown Loft A - Unit 2B   │
│  │ 7 days [Renew] [View]       │ Renewed: Jan 5, 2026 [View] │
│  │                             │                             │
│  │ LSE-058                     │ LSE-015                     │
│  │ Retail Space A              │ Suburban House 123          │
│  │ 15 days [Remind] [View]     │ Renewed: Jan 3, 2026 [View] │
│  │                             │                             │
│  │ [View All →]                │ [View All →]                │
│  └─────────────────────────────┴─────────────────────────────┘
│                                                                │
│  [Existing dashboard widgets...]                              │
└──────────────────────────────────────────────────────────────┘
```

#### Quick Lease Detail Drawer (Slide-out)

```
                                        ┌────────────────────────┐
                                        │ Lease: LSE-042     [✕] │
                                        ├────────────────────────┤
                                        │                        │
                                        │ 🏠 Office Tower        │
                                        │ 📍 Suite 305           │
                                        │ 👤 Tech Startup Inc    │
                                        │                        │
                                        │ [Active] [Commercial]  │
                                        │                        │
                                        │ Status: Expiring Soon  │
                                        │ ⚠️ 7 days remaining    │
                                        │                        │
                                        │ 💰 $4,200/month        │
                                        │ 📅 Feb 15, 2024 -      │
                                        │    Feb 15, 2026        │
                                        │                        │
                                        │ Quick Actions:         │
                                        │ [📄 Full Details]      │
                                        │ [🏠 View Property]     │
                                        │ [👤 View Renter]       │
                                        │ [✉️ Send Renewal]      │
                                        │ [🔄 Renew Now]         │
                                        │                        │
                                        │ Tabs:                  │
                                        │ [Info] [Payments]      │
                                        │ [Docs] [Activity]      │
                                        │                        │
                                        │ [Content...]           │
                                        └────────────────────────┘
```

### Navigation Flow Diagram

```
┌────────────────────────────────────────────────────────────┐
│                     Agency Dashboard                        │
│                                                             │
│  ┌─────────────┐         ┌─────────────┐                  │
│  │ Lease Stats │         │ Expiring    │                  │
│  │ Widget      │         │ Soon Widget │                  │
│  └──────┬──────┘         └──────┬──────┘                  │
│         │                       │                          │
└─────────┼───────────────────────┼──────────────────────────┘
          │                       │
          │                       ▼
          │              ┌─────────────────┐
          │              │ Quick Drawer    │
          │              │ (Slide-out)     │
          │              │                 │
          │              │ [Full Details]  │─────┐
          │              │ [Property]      │────┐│
          │              │ [Renter]        │───┐││
          │              └─────────────────┘   │││
          │                                    │││
          └────────────────┐                   │││
                           ▼                   │││
                  ┌──────────────────┐         │││
                  │ All Leases Page  │◀────────┘││
                  │ (Full Featured)  │          ││
                  └──────────────────┘          ││
                           │                    ││
                           │                    ││
                  ┌────────┴─────────┐          ││
                  ▼                  ▼          ││
          ┌──────────────┐   ┌──────────────┐  ││
          │ Property View│   │ Renter View  │◀─┘│
          │ (with leases)│   │ (with leases)│◀──┘
          └──────────────┘   └──────────────┘
```

### Component Structure

```typescript
// New Dashboard Components
src/features/dashboard/
└── components/
    └── widgets/
        ├── LeaseOverviewWidget.vue       // Stats and overview
        ├── ExpiringLeasesWidget.vue      // Expiring leases
        ├── RecentRenewalsWidget.vue      // Recent activity
        └── LeaseQuickDrawer.vue          // Slide-out detail

// Full Lease Management (same as Approach 1)
src/features/leases/
├── views/
│   ├── LeaseListView.vue              // Full list page
│   └── LeaseDetailView.vue            // Full detail page
└── components/
    ├── LeaseCard.vue
    ├── LeaseTable.vue
    └── LeaseFilters.vue

// Enhanced Existing (same as Approach 2)
src/features/properties/components/tabs/PropertyLeasesRentersTab.vue
src/features/renters/components/RenterLeaseSection.vue
```

### Routes

```typescript
// Dashboard enhanced with widgets (existing route)
{
  path: '/agency/overview',
  name: 'agency-overview',
  component: () => import('@/features/dashboard/views/DashboardView.vue')
}

// Full lease management pages (from Approach 1)
{
  path: '/agency/leases',
  name: 'agency-leases',
  component: () => import('@/features/leases/views/LeaseListView.vue')
}

{
  path: '/agency/leases/:id',
  name: 'lease-detail',
  component: () => import('@/features/leases/views/LeaseDetailView.vue')
}
```

### Pros
- ✅ **High Visibility**: Lease metrics on main dashboard
- ✅ **Proactive Alerts**: Expiring leases prominently displayed
- ✅ **Quick Actions**: Drawer allows fast operations without full navigation
- ✅ **Best of Both**: Combines dashboard widgets + dedicated pages
- ✅ **Progressive Disclosure**: Light info on dashboard, full details on demand
- ✅ **Executive View**: Perfect for agency managers and administrators
- ✅ **Analytics Focus**: KPIs and trends at dashboard level

### Cons
- ⚠️ **Dashboard Complexity**: Adds multiple widgets to already-busy page
- ⚠️ **Highest Dev Effort**: Requires both approaches 1 + 2 components
- ⚠️ **Performance**: Dashboard may load slower with lease data
- ⚠️ **Maintenance**: More components to maintain long-term
- ⚠️ **Mobile Challenge**: Many widgets may not fit well on small screens

### Implementation Complexity
**High** (8-10 days)
- 2 days: Dashboard widgets (stats, expiring, renewals)
- 1 day: Quick drawer component
- 2 days: Full lease list and detail views (from Approach 1)
- 2 days: Contextual integrations (from Approach 2)
- 2 days: Navigation coordination and state management
- 1 day: Performance optimization and testing

---

## Comparison Matrix

| Criteria                          | Approach 1 (Hub) | Approach 2 (Integrated) | Approach 3 (Hybrid) |
|-----------------------------------|------------------|-------------------------|---------------------|
| **Navigation Clarity**            | ⭐⭐⭐⭐⭐         | ⭐⭐⭐⭐                | ⭐⭐⭐⭐⭐          |
| **Contextual Relevance**          | ⭐⭐⭐           | ⭐⭐⭐⭐⭐              | ⭐⭐⭐⭐           |
| **Filtering & Search**            | ⭐⭐⭐⭐⭐         | ⭐⭐                   | ⭐⭐⭐⭐⭐          |
| **Analytics & Reporting**         | ⭐⭐⭐⭐⭐         | ⭐⭐                   | ⭐⭐⭐⭐⭐          |
| **Bulk Operations**               | ⭐⭐⭐⭐⭐         | ⭐⭐                   | ⭐⭐⭐⭐⭐          |
| **Mobile Experience**             | ⭐⭐⭐⭐          | ⭐⭐⭐⭐⭐              | ⭐⭐⭐            |
| **Development Time**              | ⭐⭐⭐           | ⭐⭐⭐⭐               | ⭐⭐              |
| **Learning Curve**                | ⭐⭐⭐           | ⭐⭐⭐⭐⭐              | ⭐⭐⭐            |
| **Scalability (100+ leases)**    | ⭐⭐⭐⭐⭐         | ⭐⭐⭐                 | ⭐⭐⭐⭐⭐          |
| **Feature Extensibility**         | ⭐⭐⭐⭐⭐         | ⭐⭐⭐                 | ⭐⭐⭐⭐           |

**Rating Scale**: ⭐ = Poor, ⭐⭐⭐⭐⭐ = Excellent

---

## Recommended Approach: Hybrid Dashboard Widgets (Approach 3)

### Rationale

After analyzing all three approaches, **Approach 3 (Hybrid Dashboard Widgets)** is recommended as the optimal solution for the following reasons:

#### 1. **Executive-First Design**
Agency managers and administrators need immediate visibility into lease health. The dashboard widgets provide:
- At-a-glance metrics (active, expiring, expired leases)
- Proactive alerts for leases requiring attention
- Quick access to critical actions (renewals, reminders)

#### 2. **Complete Feature Set**
The hybrid approach provides the best of both worlds:
- **Dashboard widgets** for monitoring and alerts
- **Dedicated lease management page** for comprehensive filtering and bulk operations
- **Contextual integrations** in property and renter views

#### 3. **Natural User Journeys**
Supports multiple entry points based on user intent:
```
Monitoring workflow:
Dashboard → Quick Drawer → Full Details

Property-focused workflow:
Property Detail → Leases Tab → Lease Detail

Renter-focused workflow:
Renter Detail → Lease Card → Lease Detail

Search workflow:
Dashboard "View All Leases" → Lease List → Lease Detail
```

#### 4. **Scalability & Growth**
- Dashboard widgets can be expanded with more analytics
- Dedicated lease page scales to hundreds of leases
- Contextual views don't clutter as database grows

#### 5. **Full Navigation Support**
Meets the critical requirement for bidirectional navigation:
- All components include breadcrumbs and quick action buttons
- Consistent navigation patterns across entry points
- Deep linking support via URL parameters

### Implementation Phases

**Phase 1: Dashboard Foundation** (3 days)
- Dashboard lease widgets (stats, expiring, renewals)
- Basic navigation from widgets to existing views
- Quick drawer component for preview

**Phase 2: Dedicated Lease Management** (3 days)
- Full lease list view with filtering
- Detailed lease view with tabs
- Create/edit lease forms

**Phase 3: Contextual Integrations** (2 days)
- Enhance PropertyLeasesRentersTab
- Add lease section to RenterDetailView
- Consistent navigation across all views

**Phase 4: Polish & Optimization** (2 days)
- Performance optimization (lazy loading, caching)
- Responsive design testing
- Accessibility audit
- E2E test coverage

**Total: 10 days** for complete implementation

---

## Technical Implementation Notes

### API Integration
All approaches use existing backend APIs:
```typescript
// Lease API endpoints
leaseApi.getLeases(filters)           // GET /api/v1/leases
leaseApi.getLease(id)                 // GET /api/v1/leases/:id
leaseApi.createLease(data)            // POST /api/v1/leases
leaseApi.updateLease(id, updates)     // PATCH /api/v1/leases/:id
```

### State Management
```typescript
// Pinia store for lease state
stores/leaseStore.ts
- leases: Lease[]
- statistics: LeaseStatistics
- filters: LeaseFilters
- selectedLease: Lease | null
- actions: fetchLeases, fetchLeaseById, createLease, updateLease
```

### Navigation Composable
```typescript
// useLeaseNavigation.ts
export function useLeaseNavigation() {
  const router = useRouter()

  return {
    // Navigate from lease to related entities
    toProperty: (lease: Lease) => { /* ... */ },
    toUnit: (lease: Lease) => { /* ... */ },
    toRenter: (lease: Lease) => { /* ... */ },

    // Navigate to lease from other entities
    toLease: (leaseId: string) => { /* ... */ },
    toLeaseList: (filters?: LeaseFilters) => { /* ... */ }
  }
}
```

### i18n Keys Required

Add to `src/locales/enhanced/en/leases.json` and `src/locales/enhanced/fr/leases.json`:

```json
{
  "leases": {
    "title": "Leases",
    "viewAll": "View All Leases",
    "createNew": "Create New Lease",
    "statistics": {
      "total": "Total Leases",
      "active": "Active",
      "expiring": "Expiring Soon",
      "expired": "Expired",
      "draft": "Draft"
    },
    "status": {
      "draft": "Draft",
      "pending_approval": "Pending Approval",
      "active": "Active",
      "expiring_soon": "Expiring Soon",
      "expired": "Expired",
      "terminated": "Terminated"
    },
    "navigation": {
      "viewProperty": "View Property",
      "viewUnit": "View Unit",
      "viewRenter": "View Renter",
      "viewFullDetails": "View Full Details",
      "backToList": "Back to Leases"
    },
    "actions": {
      "renew": "Renew Lease",
      "terminate": "Terminate",
      "edit": "Edit Lease",
      "sendReminder": "Send Reminder",
      "exportPdf": "Export PDF"
    }
  }
}
```

---

## Accessibility Considerations

All approaches must implement:
- **Keyboard Navigation**: Tab order, focus management, escape to close modals
- **Screen Reader Support**: ARIA labels, live regions for dynamic updates
- **Color Contrast**: WCAG 2.1 AA compliance (4.5:1 for text)
- **Focus Indicators**: Visible focus states on all interactive elements
- **Semantic HTML**: Proper heading hierarchy, landmark regions

---

## Mobile Responsive Design

### Breakpoints
- **Mobile** (< 768px): Stack cards, simplified filters
- **Tablet** (768px - 1024px): Two-column layout
- **Desktop** (> 1024px): Full multi-column layout

### Mobile-Specific Patterns
- **Approach 1**: Table → Card list on mobile
- **Approach 2**: Modal → Full-screen overlay on mobile
- **Approach 3**: Dashboard widgets → Vertical stack on mobile

---

## Performance Optimization

### Lazy Loading
```typescript
// Lazy load lease components
const LeaseListView = defineAsyncComponent(() =>
  import('@/features/leases/views/LeaseListView.vue')
)
```

### Pagination
- Client-side: For < 100 leases
- Server-side: For > 100 leases
- Infinite scroll: For mobile views

### Caching Strategy
```typescript
// Cache lease list for 5 minutes
const { data, isLoading } = useQuery({
  queryKey: ['leases', filters],
  queryFn: () => leaseApi.getLeases(filters),
  staleTime: 5 * 60 * 1000
})
```

---

## Testing Strategy

### Unit Tests
- Navigation composable functions
- Lease card rendering
- Filter logic
- Status badge display

### E2E Tests (Playwright)
```typescript
test('Navigate from property to lease to renter', async ({ page }) => {
  await page.goto('/properties/123')
  await page.click('text=Leases & Renters')
  await page.click('button:has-text("View Lease")')
  await page.click('button:has-text("View Renter")')
  await expect(page).toHaveURL(/\/renters\//)
})
```

---

## Future Enhancements

Regardless of chosen approach, consider these future features:
- **Lease Templates**: Reusable lease agreement templates
- **E-Signatures**: Integrated electronic signature workflow
- **Automated Renewals**: Auto-renewal processing based on terms
- **Rent Escalation**: Automatic rent increase calculations
- **Lease Comparison**: Side-by-side lease comparison tool
- **Analytics Dashboard**: Advanced lease metrics and trends
- **Calendar View**: Visual timeline of lease start/end dates

---

## Appendix A: Alternative Navigation Patterns

### Breadcrumb Navigation
```vue
<nav class="breadcrumb">
  <router-link :to="{ name: 'properties-list' }">Properties</router-link>
  <span>/</span>
  <router-link :to="{ name: 'properties-detail', params: { id: property.id } }">
    {{ property.name }}
  </router-link>
  <span>/</span>
  <span>{{ lease.leaseNumber }}</span>
</nav>
```

### Quick Actions Bar
```vue
<div class="quick-actions">
  <button @click="navigateToProperty">
    <BuildingIcon />
    View Property
  </button>
  <button @click="navigateToUnit">
    <HomeIcon />
    View Unit
  </button>
  <button @click="navigateToRenter">
    <UserIcon />
    View Renter
  </button>
</div>
```

---

## Appendix B: Existing Patterns Reference

### Existing MAAGI Patterns to Follow

1. **Detail Views**: Property and Renter detail views use tabbed interface
2. **List Views**: Table with filters sidebar (Properties list)
3. **Cards**: Property cards with image, status badge, key metrics
4. **Modals**: HeadlessUI Dialog with proper focus management
5. **Navigation**: Vue Router with named routes and route guards
6. **State**: Pinia stores for feature state
7. **API**: Centralized API client with response wrappers

---

## Conclusion

This proposal presents three viable approaches for presenting lease information with full entity navigation in the MAAGI agency dashboard. The **Hybrid Dashboard Widgets approach (Approach 3)** is recommended as it provides:

- Immediate visibility for agency managers
- Comprehensive filtering for power users
- Contextual discovery for property and renter workflows
- Full bidirectional navigation between all entities
- Scalability for growth beyond 83 leases

The phased implementation plan allows for incremental delivery while maintaining the critical requirement of seamless navigation between Renters ↔ Leases ↔ Units ↔ Properties.

---

**Prepared by**: Claude Code
**Date**: January 13, 2026
**Version**: 1.0
**Status**: Ready for Review
