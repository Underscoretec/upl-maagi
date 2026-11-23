# Engagement-Aware Dashboard KPIs — Implementation Plan

**Date**: February 15, 2026
**Status**: Not Started
**Approach**: Extend existing KPI endpoint + new wide card components with RBAC gating
**Branch**: `fix/agency-bugs`
**Proposal**: `docs/proposals/agency/portal/dashboard/engagement-aware-dashboard-kpis.md`

---

## Table of Contents

1. [Overview](#overview)
2. [Architecture Summary](#architecture-summary)
3. [Phase 1: Backend — Extend KPI Dashboard Endpoint](#phase-1-backend--extend-kpi-dashboard-endpoint)
4. [Phase 2: Frontend — Wide Card Components + Donut Chart](#phase-2-frontend--wide-card-components--donut-chart)
5. [Phase 3: Frontend — Dashboard Integration + RBAC Gating](#phase-3-frontend--dashboard-integration--rbac-gating)
6. [Phase 4: Testing](#phase-4-testing)
7. [Critical Files Reference](#critical-files-reference)
8. [Verification](#verification)

---

## Overview

The agency dashboard currently shows 6 flat KPI cards (owners, properties, units, renters, maintenance, revenue) with no engagement visibility, misleading revenue figures, and no actionable urgency indicators. With the Engagement, Account Ledger, and Sales modules now complete, the dashboard needs to surface this data.

**Option C (Compact Command Center)** was selected. It replaces the current 6 cards with 6 new cards using a multi-section wide card layout:

- **Row 1** — 3 wide cards: Portfolio, Leasing, Revenue Pulse
- **Row 2** — 3 standard cards: Engagement Mix (donut), Maintenance, Action Items

**Key architectural decisions**:
- Extend the existing `KPIDashboardResponse` with engagement + financial stats (single API round-trip)
- No new backend endpoints — compose from existing service methods in the KPI tracker
- Wide cards use a new `WideStatCard.vue` component with 3-column internal layout
- `EngagementDonutChart.vue` uses existing chart dependencies (no new library)
- RBAC gating at card-level via existing `permissions` array on stat objects
- RBAC gating at line-level within `ActionItemsCard.vue` using `hasPermission()`
- All new code has unit tests; E2E tests cover role-based visibility

---

## Architecture Summary

### Data Flow (Current → Extended)

```
Current:
  KPITrackerService.GetKPIDashboard()
    → owners (active/inactive)
    → properties (with leases/vacant)
    → renters
    → maintenance (by status)
    → revenue (monthly)
    → unit stats (occupied/vacant/maintenance/rate)

Extended (new fields):
  KPITrackerService.GetKPIDashboard()
    → ... all current fields ...
    → engagement_stats: { total, by_type, by_status, expiring_soon, drafts_count }
    → agency_financials: { mtd_income, mtd_expenses, net_balance }
    → arrears_count: int
    → lease_count: int
```

### Frontend Component Hierarchy

```
AgencyDashboard.vue
├── Row 1 (wide cards)
│   ├── WideStatCard.vue  — Portfolio (owners, properties/occupancy, engagements)
│   ├── WideStatCard.vue  — Leasing (renters, leases, arrears)        [leases:read]
│   └── WideStatCard.vue  — Revenue Pulse (income, expenses, net)     [financial:read]
├── Row 2 (standard cards)
│   ├── EngagementDonutChart.vue — Engagement Mix (rental/tax/sales donut)
│   ├── DashboardStats card     — Maintenance (existing pattern)
│   └── ActionItemsCard.vue     — Action Items (permission-gated lines)
└── Row 3 — Recent Activity + Quick Actions (unchanged)
```

### Module Structure (Extensions)

```
internal/modules/reporting/
├── application/services/
│   └── kpi_tracker_service.go     # MODIFY: Add engagement + financial stats to response
└── application/services/
    └── kpi_tracker_service_test.go # MODIFY: Test new response fields

frontend/maagi-ui/src/
├── components/dashboard/
│   ├── AgencyDashboard.vue        # MODIFY: Replace stat card definitions
│   ├── DashboardStats.vue         # Existing (unchanged — already supports permissions)
│   ├── WideStatCard.vue           # NEW: 3-section wide card component
│   ├── EngagementDonutChart.vue   # NEW: Donut chart for engagement mix
│   └── ActionItemsCard.vue        # NEW: Permission-gated badge list
├── services/
│   └── analyticsService.ts        # MODIFY: Parse new KPI fields
├── composables/
│   └── useDashboardRealtimeKPIs.ts # MODIFY: Map new WebSocket events
├── composables/__tests__/
│   └── useDashboardRealtimeKPIs.spec.ts # MODIFY: Test new events
├── components/dashboard/__tests__/
│   ├── WideStatCard.spec.ts       # NEW: Unit tests
│   ├── EngagementDonutChart.spec.ts # NEW: Unit tests
│   └── ActionItemsCard.spec.ts    # NEW: Unit tests
└── locales/enhanced/
    ├── en/dashboard.json          # MODIFY: New card labels
    └── fr/dashboard.json          # MODIFY: French translations
```

---

## Phase 1: Backend — Extend KPI Dashboard Endpoint

**Goal**: Add engagement stats, agency financial stats, arrears count, and lease count to the existing `KPIDashboardResponse` so the frontend gets all data in a single API call.

### 1.1 Extend KPIDashboardResponse Struct

**Modify**: `internal/modules/reporting/application/services/kpi_tracker_service.go`

Add new fields to `KPIDashboardResponse`:

```go
type KPIDashboardResponse struct {
    // ... existing fields ...
    OwnerCount           int            `json:"owner_count"`
    ActiveOwnerCount     int            `json:"active_owner_count"`
    InactiveOwnerCount   int            `json:"inactive_owner_count"`
    PropertyCount        int            `json:"property_count"`
    PropertiesWithLeases int            `json:"properties_with_leases"`
    PropertiesVacant     int            `json:"properties_vacant"`
    RenterCount          int            `json:"renter_count"`
    MaintenanceCount     map[string]int `json:"maintenance_count"`
    Revenue              domain.Money   `json:"revenue"`
    UnitStats            UnitStatistics `json:"unit_stats"`
    LastUpdated          time.Time      `json:"last_updated"`

    // NEW: Engagement stats
    EngagementStats *EngagementKPIStats `json:"engagement_stats,omitempty"`

    // NEW: Agency financial stats
    AgencyFinancials *AgencyFinancialStats `json:"agency_financials,omitempty"`

    // NEW: Operational counts
    ArrearsCount int `json:"arrears_count"`
    LeaseCount   int `json:"lease_count"`
}

type EngagementKPIStats struct {
    Total       int64            `json:"total"`
    ByType      map[string]int64 `json:"by_type"`       // management, sales, maintenance
    ByStatus    map[string]int64 `json:"by_status"`     // draft, active, paused, closed
    ExpiringSoon int64           `json:"expiring_soon"`
    DraftsCount  int64           `json:"drafts_count"`
}

type AgencyFinancialStats struct {
    MTDIncome   domain.Money `json:"mtd_income"`
    MTDExpenses domain.Money `json:"mtd_expenses"`
    NetBalance  domain.Money `json:"net_balance"`
}
```

### 1.2 Add Service Dependencies

**Modify**: `internal/modules/reporting/application/services/kpi_tracker_service.go`

Add optional dependencies to `KPITrackerService` for engagement and financial data. Use setter injection (same pattern as triple-entry commission) so the service remains backward-compatible:

```go
type KPITrackerService struct {
    // ... existing fields ...
    engagementService EngagementStatsProvider  // NEW: optional
    agencyAccountService AgencyStatsProvider   // NEW: optional
    renterAccountRepo RenterAccountCounter     // NEW: optional
    leaseRepo         LeaseCounter             // NEW: optional
}

// Interfaces for dependency injection (minimal surface)
type EngagementStatsProvider interface {
    GetStatistics(ctx context.Context, tenantID domain.ID) (*EngagementStatisticsResponse, error)
}

type AgencyStatsProvider interface {
    GetStats(ctx context.Context, tenantID domain.ID) (*AgencyStatsResponse, error)
}

type RenterAccountCounter interface {
    CountInArrears(ctx context.Context, tenantID domain.ID) (int, error)
}

type LeaseCounter interface {
    CountActive(ctx context.Context, tenantID domain.ID) (int, error)
}
```

Add setter methods:

```go
func (s *KPITrackerService) SetEngagementService(svc EngagementStatsProvider) { s.engagementService = svc }
func (s *KPITrackerService) SetAgencyAccountService(svc AgencyStatsProvider) { s.agencyAccountService = svc }
func (s *KPITrackerService) SetRenterAccountRepo(repo RenterAccountCounter) { s.renterAccountRepo = repo }
func (s *KPITrackerService) SetLeaseRepo(repo LeaseCounter) { s.leaseRepo = repo }
```

### 1.3 Populate New Fields in GetKPIDashboard

**Modify**: `internal/modules/reporting/application/services/kpi_tracker_service.go`

At the end of `GetKPIDashboard()`, after existing queries, add non-blocking calls to populate new fields. Each call is wrapped in a nil-check so the service degrades gracefully if a dependency isn't wired:

```go
// Engagement stats (non-blocking, nil-safe)
if s.engagementService != nil {
    if engStats, err := s.engagementService.GetStatistics(ctx, tenantID); err == nil {
        response.EngagementStats = &EngagementKPIStats{
            Total:        engStats.Total,
            ByType:       engStats.ByType,
            ByStatus:     engStats.ByStatus,
            ExpiringSoon: engStats.ExpiringSoon,
            DraftsCount:  engStats.DraftsCount,
        }
    }
}

// Agency financials (non-blocking, nil-safe)
if s.agencyAccountService != nil {
    if agencyStats, err := s.agencyAccountService.GetStats(ctx, tenantID); err == nil {
        response.AgencyFinancials = &AgencyFinancialStats{
            MTDIncome:   agencyStats.MTDIncome,
            MTDExpenses: agencyStats.MTDExpenses,
            NetBalance:  agencyStats.NetBalance,
        }
    }
}

// Arrears count (non-blocking, nil-safe)
if s.renterAccountRepo != nil {
    if count, err := s.renterAccountRepo.CountInArrears(ctx, tenantID); err == nil {
        response.ArrearsCount = count
    }
}

// Active lease count (non-blocking, nil-safe)
if s.leaseRepo != nil {
    if count, err := s.leaseRepo.CountActive(ctx, tenantID); err == nil {
        response.LeaseCount = count
    }
}
```

### 1.4 Add CountInArrears to RenterAccountRepository

**Modify**: `internal/modules/financial/domain/account_repositories.go`

Add method to `RenterAccountRepository` interface:

```go
CountInArrears(ctx context.Context, tenantID sharedDomain.ID) (int, error)
```

**Modify**: `internal/modules/financial/infrastructure/repositories/renter_account_repository.go`

Implement with a simple query counting accounts where balance amount > 0:

```go
func (r *RenterAccountRepository) CountInArrears(ctx context.Context, tenantID sharedDomain.ID) (int, error) {
    var count int64
    err := r.db.WithContext(ctx).
        Model(&domain.RenterAccount{}).
        Where("tenant_id = ?", tenantID).
        Where("status = ?", "active").
        Where("(balance->>'amount')::numeric > 0").
        Count(&count).Error
    return int(count), err
}
```

### 1.5 Add CountActive to LeaseRepository

**Modify**: `internal/modules/rental/domain/repositories.go`

Add method to `LeaseRepository` interface:

```go
CountActive(ctx context.Context, tenantID domain.ID) (int, error)
```

**Modify**: `internal/modules/rental/infrastructure/repositories/lease_repository.go`

```go
func (r *LeaseRepository) CountActive(ctx context.Context, tenantID domain.ID) (int, error) {
    var count int64
    err := r.db.WithContext(ctx).
        Model(&rentalDomain.Lease{}).
        Where("tenant_id = ? AND status = ?", tenantID, "active").
        Count(&count).Error
    return int(count), err
}
```

### 1.6 Wire Dependencies in Bootstrap

**Modify**: `cmd/api/bootstrap/modules/reporting.go` (or wherever ReportingModule is bootstrapped)

After creating `KPITrackerService`, call the setters:

```go
kpiService.SetEngagementService(engagementService)
kpiService.SetAgencyAccountService(agencyAccountService)
kpiService.SetRenterAccountRepo(renterAccountRepo)
kpiService.SetLeaseRepo(leaseRepo)
```

### 1.7 Backend Unit Tests

**Modify**: `internal/modules/reporting/application/services/kpi_tracker_service_test.go`

Add test cases:

| Test | Asserts |
|------|---------|
| `TestGetKPIDashboard_WithEngagementStats` | Engagement fields populated when service is wired |
| `TestGetKPIDashboard_WithAgencyFinancials` | MTD income/expenses/net populated correctly |
| `TestGetKPIDashboard_WithArrearsCount` | Arrears count reflects renter accounts with positive balance |
| `TestGetKPIDashboard_WithLeaseCount` | Active lease count populated |
| `TestGetKPIDashboard_NilDependencies` | Graceful degradation — new fields are nil/zero when dependencies aren't set |
| `TestGetKPIDashboard_ErrorInEngagement` | Engagement error doesn't fail the whole response |

**Create**: `internal/modules/financial/infrastructure/repositories/renter_account_repository_test.go` (if not exists)

| Test | Asserts |
|------|---------|
| `TestCountInArrears_NoAccounts` | Returns 0 |
| `TestCountInArrears_MixedBalances` | Only counts accounts with balance > 0 |

---

## Phase 2: Frontend — Wide Card Components + Donut Chart

**Goal**: Create the new UI components needed for Option C layout. No dashboard integration yet — components are built and tested in isolation.

### 2.1 WideStatCard Component

**Create**: `frontend/maagi-ui/src/components/dashboard/WideStatCard.vue`

A 3-section card component for the wide cards in Row 1:

```typescript
interface WideStatCardProps {
  title: string                          // Card title (e.g., "Portfolio")
  icon: string                          // Card icon name
  color: 'blue' | 'green' | 'purple' | 'yellow' | 'red' | 'gray'
  sections: WideStatSection[]           // Exactly 3 sections
  permissions?: string[]                // RBAC gate (card-level)
  clickable?: boolean
  loading?: boolean
}

interface WideStatSection {
  label: string                         // Section label (e.g., "Owners")
  value: string | number                // Primary value (e.g., "112")
  subtitle?: string                     // Optional sub-text (e.g., "71.6% occupancy")
  trend?: string                        // Optional trend (e.g., "+5%")
  badge?: { text: string; color: string } // Optional badge (e.g., "3 expiring")
}
```

Layout: Horizontal 3-column grid on desktop, stacked on mobile. Divider lines between sections. Card title + icon in a header bar above the sections.

**Pattern**: Follow `DashboardStats.vue` card styling (rounded-lg, shadow-sm, white bg, hover state).

### 2.2 EngagementDonutChart Component

**Create**: `frontend/maagi-ui/src/components/dashboard/EngagementDonutChart.vue`

A card containing a donut chart showing engagement type distribution:

```typescript
interface EngagementDonutChartProps {
  data: {
    rental: number
    tax: number
    sales: number
  }
  statusBreakdown: {
    active: number
    paused: number
    draft: number
    closed: number
  }
  loading?: boolean
}
```

Layout: Donut chart (left/top) with legend showing type percentages. Below the chart, a status bar showing Active/Paused/Draft/Closed counts.

Implementation: Use CSS-based donut (conic-gradient) or lightweight SVG. Avoid importing a heavy charting library. The existing sparkline patterns in `DashboardStats.vue` show inline SVG is acceptable.

### 2.3 ActionItemsCard Component

**Create**: `frontend/maagi-ui/src/components/dashboard/ActionItemsCard.vue`

A card with a badge list of actionable items, gated by permissions:

```typescript
interface ActionItemsCardProps {
  engagementStats: {
    expiringSoon: number
    draftsCount: number
  }
  arrearsCount: number
  maintenancePending: number
  loading?: boolean
}
```

Internal logic uses `hasPermission()` from `useRolePermissions()` to filter which items are shown:

- "X engagements expiring within 30 days" — always visible
- "X draft engagements to activate" — always visible
- "X renters in arrears" — requires `financial:read`
- "X maintenance requests pending" — requires `maintenance:read`

Each item is a clickable badge/link that navigates to the relevant list view.

### 2.4 TypeScript Types for Extended KPI Response

**Modify**: `frontend/maagi-ui/src/services/analyticsService.ts`

Update `KPIDashboardResponse` interface:

```typescript
interface KPIDashboardResponse {
  // ... existing fields ...
  engagement_stats?: {
    total: number
    by_type: Record<string, number>
    by_status: Record<string, number>
    expiring_soon: number
    drafts_count: number
  }
  agency_financials?: {
    mtd_income: { amount: number; currency: string }
    mtd_expenses: { amount: number; currency: string }
    net_balance: { amount: number; currency: string }
  }
  arrears_count: number
  lease_count: number
}
```

### 2.5 Update analyticsService Transform

**Modify**: `frontend/maagi-ui/src/services/analyticsService.ts`

Update `getDashboardStats()` to map the new fields into the dashboard state:

```typescript
interface DashboardStats {
  // ... existing fields ...
  engagementStats?: {
    total: number
    byType: Record<string, number>
    byStatus: Record<string, number>
    expiringSoon: number
    draftsCount: number
  }
  agencyFinancials?: {
    mtdIncome: number
    mtdExpenses: number
    netBalance: number
    currency: string
  }
  arrearsCount: number
  leaseCount: number
}
```

### 2.6 Component Unit Tests

**Create**: `frontend/maagi-ui/src/components/dashboard/__tests__/WideStatCard.spec.ts`

| Test | Asserts |
|------|---------|
| renders 3 sections with labels and values | DOM structure |
| shows subtitle when provided | Optional field rendering |
| shows badge when provided | Badge rendering |
| shows loading skeleton when loading=true | Loading state |
| responsive: stacks on mobile viewport | CSS responsive behavior |

**Create**: `frontend/maagi-ui/src/components/dashboard/__tests__/EngagementDonutChart.spec.ts`

| Test | Asserts |
|------|---------|
| renders donut with correct percentages | SVG/CSS proportions |
| renders status breakdown below chart | Status counts displayed |
| handles zero values gracefully | No division by zero |
| shows loading state | Skeleton placeholder |

**Create**: `frontend/maagi-ui/src/components/dashboard/__tests__/ActionItemsCard.spec.ts`

| Test | Asserts |
|------|---------|
| shows engagement items for all users | Expiring + drafts always visible |
| hides arrears item without financial:read | Permission gating works |
| shows arrears item with financial:read | Permission gating works |
| hides maintenance item without maintenance:read | Permission gating |
| shows empty state when no action items | Friendly "all clear" message |
| items are clickable links | Router navigation |

### 2.7 Translations

**Modify**: `frontend/maagi-ui/src/locales/enhanced/en/dashboard.json`
**Modify**: `frontend/maagi-ui/src/locales/enhanced/fr/dashboard.json`

Add keys for:
- Wide card titles: portfolio, leasing, revenuePulse
- Section labels: owners, properties, occupancy, engagements, expiring, renters, leases, arrears, mtdIncome, mtdExpenses, netBalance
- Donut chart: engagementMix, rental, tax, sales, active, paused, draft, closed
- Action items: actionItems, engagementsExpiring, draftsToActivate, rentersInArrears, maintenancePending, allClear

---

## Phase 3: Frontend — Dashboard Integration + RBAC Gating

**Goal**: Replace the current dashboard stats with the new Option C layout. Wire RBAC permission gates. Update WebSocket handlers for real-time updates.

### 3.1 Update AgencyDashboard Stat Definitions

**Modify**: `frontend/maagi-ui/src/components/dashboard/AgencyDashboard.vue`

Replace the current 4-stat array with the new 6-card Option C layout. The dashboard section renders:

**Row 1** — Wide cards (use `WideStatCard`):
1. **Portfolio** — Owners / Properties (occupancy%) / Engagements (X expiring)
2. **Leasing** — Active Renters / Leases / Arrears — `permissions: ['leases:read']`
3. **Revenue Pulse** — MTD Income / MTD Expenses / Net — `permissions: ['financial:read']`

**Row 2** — Standard cards:
4. **Engagement Mix** — `EngagementDonutChart` component
5. **Maintenance** — Existing pattern (awaiting/in progress/completed)
6. **Action Items** — `ActionItemsCard` component

The template replaces the single `<DashboardStats :stats="dashboardStats" />` with a custom grid layout using the new components.

### 3.2 Wire KPI Data to New Cards

**Modify**: `frontend/maagi-ui/src/components/dashboard/AgencyDashboard.vue`

Update `loadDashboardData()` to map `AnalyticsService.getDashboardStats()` response to the new card props:

```typescript
// Portfolio card
portfolioSections.value = [
  { label: t('dashboard.kpi.owners'), value: stats.totalOwners },
  { label: t('dashboard.kpi.properties'), value: stats.totalProperties, subtitle: `${stats.occupancyRate}% ${t('dashboard.kpi.occupancy')}` },
  { label: t('dashboard.kpi.engagements'), value: stats.engagementStats?.total || 0, badge: expiringSoonBadge }
]

// Leasing card
leasingSections.value = [
  { label: t('dashboard.kpi.renters'), value: stats.activeRenters },
  { label: t('dashboard.kpi.leases'), value: stats.leaseCount },
  { label: t('dashboard.kpi.arrears'), value: stats.arrearsCount, subtitle: t('dashboard.kpi.accounts') }
]

// Revenue Pulse card
revenueSections.value = [
  { label: t('dashboard.kpi.mtdIncome'), value: formatCurrency(stats.agencyFinancials?.mtdIncome) },
  { label: t('dashboard.kpi.mtdExpenses'), value: formatCurrency(stats.agencyFinancials?.mtdExpenses) },
  { label: t('dashboard.kpi.netBalance'), value: formatCurrency(stats.agencyFinancials?.netBalance) }
]
```

### 3.3 Update WebSocket Real-Time Handlers

**Modify**: `frontend/maagi-ui/src/composables/useDashboardRealtimeKPIs.ts`

Add handlers for new WebSocket events (if/when the backend publishes them):

- `kpi.engagement.count_changed` → update engagement total/by_type
- `kpi.financial.revenue_changed` → update MTD income/expenses/net

For now, engagement and financial data refresh on page load only (no WebSocket events exist yet). The composable structure should be prepared for future real-time support.

### 3.4 Permission-Gated Card Visibility

The grid layout in `AgencyDashboard.vue` wraps each card in a `v-if` check:

```vue
<!-- Revenue Pulse — financial:read only -->
<WideStatCard
  v-if="hasPermission('financial', 'read')"
  :sections="revenueSections"
  ...
/>
```

The grid uses CSS classes that adapt columns based on visible card count.

### 3.5 Responsive Layout

Row 1 (wide cards): `grid-cols-1 md:grid-cols-2 lg:grid-cols-3` — stacks on mobile, 2-col on tablet, 3-col on desktop. When Revenue Pulse is hidden (no `financial:read`), the remaining 2 cards expand to fill the row.

Row 2 (standard cards): Same responsive pattern.

---

## Phase 4: Testing

**Goal**: Ensure all new code has proper test coverage at unit, integration, and E2E levels.

### 4.1 Backend Unit Tests

**Modify**: `internal/modules/reporting/application/services/kpi_tracker_service_test.go`

Add mock implementations for the new interfaces (`EngagementStatsProvider`, `AgencyStatsProvider`, `RenterAccountCounter`, `LeaseCounter`) and test:

1. Full response with all new fields populated
2. Graceful nil-dependency handling (no panic, fields are zero/nil)
3. Error in engagement service doesn't fail the whole response
4. Error in agency service doesn't fail the whole response

### 4.2 Frontend Unit Tests

Tests created in Phase 2 (2.6) cover component isolation. Additional tests:

**Modify**: `frontend/maagi-ui/src/composables/__tests__/useDashboardRealtimeKPIs.spec.ts`

| Test | Asserts |
|------|---------|
| new engagement KPI event updates state | `engagementStats` ref updated |
| new financial KPI event updates state | `agencyFinancials` ref updated |

### 4.3 Frontend E2E Tests

**Create**: `frontend/maagi-ui/tests/e2e/agency/dashboard-kpis.spec.ts`

Test scenarios:

| Scenario | Login As | Asserts |
|----------|----------|---------|
| Agency admin sees all 6 cards | `admin@maagi-demo.com` | Portfolio, Leasing, Revenue Pulse, Engagement Mix, Maintenance, Action Items all visible |
| Finance manager sees Revenue Pulse | `finance@maagi-demo.com` | Revenue Pulse card is present |
| Property manager does NOT see Revenue Pulse | `property@maagi-demo.com` | Revenue Pulse card is absent, other 5 cards present |
| Action Items hides financial items for non-financial users | `property@maagi-demo.com` | "renters in arrears" line is hidden |
| Wide cards are responsive | viewport resize | Cards stack on mobile, 3-col on desktop |
| Dashboard loads without errors | `admin@maagi-demo.com` | No console errors, all cards populated |

---

## Critical Files Reference

### New Files

| File | Phase | Purpose |
|------|-------|---------|
| `components/dashboard/WideStatCard.vue` | 2 | 3-section wide card component |
| `components/dashboard/EngagementDonutChart.vue` | 2 | Donut chart for engagement type mix |
| `components/dashboard/ActionItemsCard.vue` | 2 | Permission-gated action items badge list |
| `components/dashboard/__tests__/WideStatCard.spec.ts` | 2 | Unit tests for wide card |
| `components/dashboard/__tests__/EngagementDonutChart.spec.ts` | 2 | Unit tests for donut chart |
| `components/dashboard/__tests__/ActionItemsCard.spec.ts` | 2 | Unit tests for action items |
| `tests/e2e/agency/dashboard-kpis.spec.ts` | 4 | E2E tests for dashboard KPIs |

### Modified Files

| File | Phase | Change |
|------|-------|--------|
| `reporting/application/services/kpi_tracker_service.go` | 1 | Extended response struct + new field population |
| `reporting/application/services/kpi_tracker_service_test.go` | 1, 4 | New test cases for extended response |
| `financial/domain/account_repositories.go` | 1 | `CountInArrears` on RenterAccountRepository |
| `financial/infrastructure/repositories/renter_account_repository.go` | 1 | `CountInArrears` implementation |
| `rental/domain/repositories.go` | 1 | `CountActive` on LeaseRepository |
| `rental/infrastructure/repositories/lease_repository.go` | 1 | `CountActive` implementation |
| `cmd/api/bootstrap/modules/reporting.go` | 1 | Wire new dependencies |
| `services/analyticsService.ts` | 2 | Extended response types + transform |
| `components/dashboard/AgencyDashboard.vue` | 3 | New card layout + data wiring |
| `composables/useDashboardRealtimeKPIs.ts` | 3 | Prepare for new WebSocket events |
| `composables/__tests__/useDashboardRealtimeKPIs.spec.ts` | 4 | Test new event handlers |
| `locales/enhanced/en/dashboard.json` | 2 | New card label translations |
| `locales/enhanced/fr/dashboard.json` | 2 | French translations |

### Key Patterns Reused

| Pattern | Reference File |
|---------|---------------|
| Stat card with permissions array | `DashboardStats.vue` lines 322-332 |
| Permission checking | `useRolePermissions.ts` — `hasPermission()`, `hasAnyPermission()` |
| KPI response transform | `analyticsService.ts` — `getDashboardStats()` |
| WebSocket KPI events | `useDashboardRealtimeKPIs.ts` — event handlers |
| Card styling | `DashboardStats.vue` — card CSS classes |
| Inline SVG chart | `DashboardStats.vue` — sparkline pattern |
| Setter injection (backend) | `ledger_service.go` — `SetAgencyAccountRepo()` |

---

## Verification

### Per-Phase

```bash
# Phase 1: Backend build + tests
go build ./internal/modules/reporting/... && go build ./cmd/api/...
go test ./internal/modules/reporting/application/services/... -v -run TestGetKPIDashboard

# Phase 2: Frontend type-check + build
cd frontend/maagi-ui && npx vue-tsc --noEmit && npx vite build

# Phase 2: Component unit tests
cd frontend/maagi-ui && npx vitest run src/components/dashboard/__tests__/

# Phase 3: Full frontend build
cd frontend/maagi-ui && npx vue-tsc --noEmit && npx vite build

# Phase 4: Full test suite
go test ./internal/modules/reporting/... -v
cd frontend/maagi-ui && npx vitest run
cd frontend/maagi-ui && npx playwright test tests/e2e/agency/dashboard-kpis.spec.ts
```

### Integration Testing

```bash
# Verify extended KPI response
curl localhost:8080/api/v1/reporting/kpi-dashboard \
  -H "Authorization: Bearer $TOKEN" | jq '.data.engagement_stats, .data.agency_financials, .data.arrears_count'

# Verify response includes engagement breakdown
curl localhost:8080/api/v1/reporting/kpi-dashboard \
  -H "Authorization: Bearer $TOKEN" | jq '.data.engagement_stats.by_type'

# Verify financial stats
curl localhost:8080/api/v1/reporting/kpi-dashboard \
  -H "Authorization: Bearer $TOKEN" | jq '.data.agency_financials'
```
