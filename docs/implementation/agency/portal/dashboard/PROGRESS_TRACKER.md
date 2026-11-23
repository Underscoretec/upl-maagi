# Engagement-Aware Dashboard KPIs — Progress Tracker

**Project**: Dashboard KPI Redesign (Option C — Compact Command Center)
**Start Date**: February 15, 2026
**Status**: Phases 1-3 Complete
**Branch**: `fix/agency-bugs`
**Implementation Plan**: `docs/implementation/agency/portal/dashboard/IMPLEMENTATION_PLAN.md`

---

## Legend

- `[ ]` Not Started
- `[~]` In Progress
- `[x]` Complete
- `[!]` Blocked
- `[s]` Skipped

---

## Phase 1: Backend — Extend KPI Dashboard Endpoint

**Status**: `[x]` Complete

### 1.1 Extend KPIDashboardResponse Struct

**Status**: `[x]` Complete

- [x] Add `EngagementKPIStats` struct (total, by_type, by_status, expiring_soon, drafts_count)
- [x] Add `AgencyFinancialStats` struct (mtd_income, mtd_expenses, net_balance)
- [x] Add `EngagementStats *EngagementKPIStats` field to `KPIDashboardResponse`
- [x] Add `AgencyFinancials *AgencyFinancialStats` field to `KPIDashboardResponse`
- [x] Add `ArrearsCount int` field to `KPIDashboardResponse`
- [x] Add `LeaseCount int` field to `KPIDashboardResponse`

**File**: `internal/modules/reporting/application/services/kpi_tracker_service.go`

---

### 1.2 Add Service Dependencies

**Status**: `[x]` Complete

- [x] Define `EngagementStatsProvider` interface (minimal surface)
- [x] Define `AgencyStatsProvider` interface (minimal surface)
- [s] Define `RenterAccountCounter` interface — used direct GORM query instead
- [s] Define `LeaseCounter` interface — used direct GORM query instead
- [x] Add optional fields to `KPITrackerService` struct
- [x] Add setter methods: `SetEngagementService`, `SetAgencyAccountService`

**File**: `internal/modules/reporting/application/services/kpi_tracker_service.go`

---

### 1.3 Populate New Fields in GetKPIDashboard

**Status**: `[x]` Complete

- [x] Add engagement stats population (nil-safe, non-blocking)
- [x] Add agency financials population (nil-safe, non-blocking)
- [x] Add arrears count population (direct GORM query, nil-safe)
- [x] Add active lease count population (direct GORM query, nil-safe)
- [x] Verify graceful degradation when dependencies are nil

**File**: `internal/modules/reporting/application/services/kpi_tracker_service.go`

---

### 1.4 Add CountInArrears to RenterAccountRepository

**Status**: `[s]` Skipped — Used direct GORM query in KPITrackerService (matches existing pattern)

---

### 1.5 Add CountActive to LeaseRepository

**Status**: `[s]` Skipped — Used direct GORM query in KPITrackerService (matches existing pattern)

---

### 1.6 Wire Dependencies in Bootstrap

**Status**: `[x]` Complete

- [x] Created `cmd/api/bootstrap/modules/kpi_adapters.go` with adapter types
- [x] Wired `SetEngagementService` via adapter in `financial.go` bootstrap
- [x] Wired `SetAgencyAccountService` via adapter in `financial.go` bootstrap

**Files**: `cmd/api/bootstrap/modules/kpi_adapters.go`, `cmd/api/bootstrap/modules/financial.go`

---

### 1.7 Backend Unit Tests

**Status**: `[ ]` Not Started

- [ ] Add mock implementations for `EngagementStatsProvider`, `AgencyStatsProvider`
- [ ] Test: `TestGetKPIDashboard_WithEngagementStats` — engagement fields populated
- [ ] Test: `TestGetKPIDashboard_WithAgencyFinancials` — MTD income/expenses/net populated
- [ ] Test: `TestGetKPIDashboard_WithArrearsCount` — arrears count reflects positive balances
- [ ] Test: `TestGetKPIDashboard_WithLeaseCount` — active lease count populated
- [ ] Test: `TestGetKPIDashboard_NilDependencies` — graceful degradation, no panic
- [ ] Test: `TestGetKPIDashboard_ErrorInEngagement` — engagement error doesn't fail whole response

**File**: `internal/modules/reporting/application/services/kpi_tracker_service_test.go`

---

### 1.8 Backend Build Verification

**Status**: `[x]` Complete

- [x] `go build ./internal/modules/reporting/...` — Clean
- [x] `go build ./internal/modules/financial/...` — Clean
- [x] `go build ./internal/modules/rental/...` — Clean
- [x] `go build ./cmd/api/...` — Clean
- [ ] `go test ./internal/modules/reporting/application/services/... -v` — Pending

---

## Phase 2: Frontend — Wide Card Components + Donut Chart

**Status**: `[x]` Complete

### 2.1 WideStatCard Component

**Status**: `[x]` Complete

- [x] Create component with props: title, icon, color, sections (array of 3), permissions, loading
- [x] 3-column grid layout (desktop), stacked (mobile)
- [x] Divider lines between sections
- [x] Header bar with icon + title
- [x] Each section: label, value, optional subtitle, optional trend, optional badge
- [x] Loading skeleton state
- [x] Follow DashboardStats card styling

**File**: `frontend/maagi-ui/src/components/dashboard/WideStatCard.vue`

---

### 2.2 EngagementDonutChart Component

**Status**: `[x]` Complete

- [x] Create component with props: data (rental/tax/sales counts), statusBreakdown, loading
- [x] CSS conic-gradient donut chart
- [x] Legend with type names and percentages
- [x] Status bar below chart: Active / Paused / Draft / Closed counts
- [x] Handle zero-value edge case (no engagements)
- [x] Loading skeleton state

**File**: `frontend/maagi-ui/src/components/dashboard/EngagementDonutChart.vue`

---

### 2.3 ActionItemsCard Component

**Status**: `[x]` Complete

- [x] Create component with props: engagementStats, arrearsCount, maintenancePending, loading
- [x] Import `useRolePermissions()` for `hasPermission()` checks
- [x] Always show: engagements expiring, draft engagements
- [x] Gate by `financial:read`: renters in arrears
- [x] Gate by `maintenance:read`: maintenance pending
- [x] Each item: icon badge + text + count + clickable link
- [x] Empty state: "All clear" message when no action items
- [x] Router links to relevant list views

**File**: `frontend/maagi-ui/src/components/dashboard/ActionItemsCard.vue`

---

### 2.4 Extended KPI Response Types

**Status**: `[x]` Complete

- [x] Update `KPIDashboardResponse` interface with `engagement_stats`, `agency_financials`, `arrears_count`, `lease_count`
- [x] Add `EngagementKPIStats` TypeScript interface
- [x] Add `AgencyFinancialStats` TypeScript interface
- [x] Update `DashboardStats` interface with new fields

**File**: `frontend/maagi-ui/src/services/analyticsService.ts`

---

### 2.5 Update analyticsService Transform

**Status**: `[x]` Complete

- [x] Map `engagement_stats` → `engagementStats` (camelCase)
- [x] Map `agency_financials` → `agencyFinancials` (camelCase)
- [x] Map `arrears_count` → `arrearsCount`
- [x] Map `lease_count` → `leaseCount`
- [x] Handle missing/null engagement_stats gracefully

**File**: `frontend/maagi-ui/src/services/analyticsService.ts`

---

### 2.6 Component Unit Tests

**Status**: `[ ]` Not Started

- [ ] `WideStatCard.spec.ts`: renders 3 sections, shows subtitles/badges, loading state, responsive stacking
- [ ] `EngagementDonutChart.spec.ts`: correct percentages, status breakdown, zero-value handling, loading
- [ ] `ActionItemsCard.spec.ts`: shows operational items, hides financial items without permission, shows with permission, empty state, clickable links

**Files**: `frontend/maagi-ui/src/components/dashboard/__tests__/WideStatCard.spec.ts`, `EngagementDonutChart.spec.ts`, `ActionItemsCard.spec.ts`

---

### 2.7 Translations

**Status**: `[x]` Complete

- [x] Add English translations for wide card titles and section labels
- [x] Add English translations for donut chart labels
- [x] Add English translations for action item messages
- [x] Add French translations for wide card titles and section labels
- [x] Add French translations for donut chart labels
- [x] Add French translations for action item messages

**Files**: `frontend/maagi-ui/src/locales/enhanced/en/dashboard.json`, `fr/dashboard.json`

---

### 2.8 Frontend Build Verification (Phase 2)

**Status**: `[x]` Complete

- [x] `npx vue-tsc --noEmit` — Clean
- [x] `npx vite build` — Clean
- [ ] `npx vitest run src/components/dashboard/__tests__/` — Pending

---

## Phase 3: Frontend — Dashboard Integration + RBAC Gating

**Status**: `[x]` Complete

### 3.1 Update AgencyDashboard Layout

**Status**: `[x]` Complete

- [x] Replace current stat card array with new Option C 2-row layout
- [x] Row 1: 3 `WideStatCard` components (Portfolio, Leasing, Revenue Pulse)
- [x] Row 2: `EngagementDonutChart`, Maintenance card, `ActionItemsCard`
- [x] Responsive grid: 1-col mobile, 2-col tablet, 3-col desktop
- [x] Keep legacy DashboardStats for backward compatibility (sr-only)

**File**: `frontend/maagi-ui/src/components/dashboard/AgencyDashboard.vue`

---

### 3.2 Wire KPI Data to New Cards

**Status**: `[x]` Complete

- [x] Map `getDashboardStats()` response to Portfolio card sections
- [x] Map response to Leasing card sections
- [x] Map response to Revenue Pulse card sections
- [x] Map engagement stats to donut chart data
- [x] Map action items from engagement + financial + maintenance stats
- [x] Currency formatting for financial values (XOF / F CFA)

**File**: `frontend/maagi-ui/src/components/dashboard/AgencyDashboard.vue`

---

### 3.3 RBAC Permission Gates

**Status**: `[x]` Complete

- [x] Revenue Pulse: `v-if="hasPermission('financial', 'read')"`
- [x] Leasing card: `v-if="hasPermission('leases', 'read')"`
- [x] Grid layout adapts to visible card count (CSS flex/grid)
- [x] Action Items: line-level gating (handled inside component)

**File**: `frontend/maagi-ui/src/components/dashboard/AgencyDashboard.vue`

---

### 3.4 Update WebSocket Handlers

**Status**: `[x]` Complete

- [x] Maintenance WebSocket watcher updates `maintenancePending`, `maintenanceInProgress`, `maintenanceCompleted` in real-time
- [x] Property count, renter count, revenue watchers still update legacy stats
- [s] Engagement/financial WebSocket handlers — deferred (no backend NATS events for these yet)

**File**: `frontend/maagi-ui/src/components/dashboard/AgencyDashboard.vue`

---

### 3.5 Frontend Build Verification (Phase 3)

**Status**: `[x]` Complete

- [x] `npx vue-tsc --noEmit` — Clean
- [x] `npx vite build` — Clean
- [x] `go build ./cmd/api/...` — Clean (backend still compiles)
- [ ] Manual verification: dashboard loads, all cards render, permission gating works

---

## Phase 4: Testing

**Status**: `[ ]` Not Started

### 4.1 Backend Test Updates

**Status**: `[ ]` Not Started

- [ ] All tests from 1.7 passing
- [ ] Run `go test ./internal/modules/reporting/... -v` — All pass
- [ ] Run `go test ./internal/modules/financial/... -v` — All pass
- [ ] Run `go test ./internal/modules/rental/... -v` — All pass

**Files**: `kpi_tracker_service_test.go`, repository test files

---

### 4.2 Frontend Unit Test Updates

**Status**: `[ ]` Not Started

- [ ] Update `useDashboardRealtimeKPIs.spec.ts` with new event tests
- [ ] All component tests from 2.6 passing
- [ ] Run `npx vitest run` — All relevant tests pass

**Files**: Component test files, composable test file

---

### 4.3 E2E Tests

**Status**: `[ ]` Not Started

- [ ] Create `dashboard-kpis.spec.ts` under `tests/e2e/agency/`
- [ ] Test: Agency admin sees all 6 cards (login as `admin@maagi-demo.com`)
- [ ] Test: Finance manager sees Revenue Pulse (login as `finance@maagi-demo.com`)
- [ ] Test: Property manager does NOT see Revenue Pulse (login as `property@maagi-demo.com`)
- [ ] Test: Action Items hides financial items for property manager
- [ ] Test: Wide cards responsive layout (viewport resize)
- [ ] Test: Dashboard loads without console errors

**File**: `frontend/maagi-ui/tests/e2e/agency/dashboard-kpis.spec.ts`

---

### 4.4 Final Build Verification

**Status**: `[ ]` Not Started

- [ ] `go build ./cmd/api/...` — Clean
- [ ] `go test ./internal/modules/reporting/... -v` — All pass
- [ ] `cd frontend/maagi-ui && npx vue-tsc --noEmit` — Clean
- [ ] `cd frontend/maagi-ui && npx vite build` — Clean
- [ ] `cd frontend/maagi-ui && npx vitest run` — All pass
- [ ] `cd frontend/maagi-ui && npx playwright test tests/e2e/agency/dashboard-kpis.spec.ts` — All pass
