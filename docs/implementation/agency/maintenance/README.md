# Agency Maintenance Management - Frontend Module

**Version:** 1.0.0
**Last Updated:** November 30, 2025
**Status:** Production Ready

---

## Overview

The Agency Maintenance Management module provides a comprehensive frontend interface for property managers and agency staff to handle maintenance workflows. Built with Vue 3 Composition API and TypeScript, it follows the MAAGI project's unified role-based architecture.

### Key Features

- **Dashboard View**: Real-time KPIs, emergency alerts, recent activity feed
- **Request List**: Paginated list with advanced filtering, search, and sorting
- **Request Detail**: Full request details with status timeline and action modals
- **Workflow Actions**: Approve, reject, assign contractor, and complete requests
- **Performance Optimized**: Debounced search, throttled polling, lazy loading

### Architecture

```
src/features/maintenance/
├── views/                          # Page-level components
│   ├── MaintenanceDashboardView.vue
│   ├── MaintenanceRequestListView.vue
│   └── MaintenanceRequestDetailView.vue
├── components/
│   ├── dashboard/                  # Dashboard widgets
│   │   ├── MaintenanceKPICards.vue
│   │   ├── MaintenanceCharts.vue
│   │   ├── RecentActivityFeed.vue
│   │   └── EmergencyRequestsPanel.vue
│   ├── requests/                   # Request list components
│   │   ├── RequestFilters.vue
│   │   ├── RequestTable.vue
│   │   ├── RequestCard.vue
│   │   └── RequestStatusTimeline.vue
│   └── actions/                    # Workflow modals
│       ├── ApproveRejectModal.vue
│       ├── AssignContractorModal.vue
│       └── CompleteRequestModal.vue
├── composables/
│   └── useMaintenanceAgency.ts     # State management
├── services/
│   └── maintenanceAgencyApi.ts     # API integration
└── types/
    └── maintenance.ts              # TypeScript definitions
```

---

## Table of Contents

1. [Quick Start](#quick-start)
2. [Views](#views)
3. [Components](#components)
4. [Composable](#composable)
5. [API Service](#api-service)
6. [Types](#types)
7. [i18n](#internationalization)
8. [Testing](#testing)
9. [Performance](#performance)

---

## Quick Start

### Prerequisites

- Node.js 18+
- Vue 3.4+
- TypeScript 5+
- Backend maintenance API running

### Accessing the Module

1. Login as an agency user (e.g., `agency@maagi-demo.com`)
2. Navigate to `/agency/maintenance` for the dashboard
3. Use the sidebar navigation under "Maintenance"

### Routes

| Route | View | Description |
|-------|------|-------------|
| `/agency/maintenance` | MaintenanceDashboardView | Dashboard with KPIs |
| `/agency/maintenance/requests` | MaintenanceRequestListView | Paginated request list |
| `/agency/maintenance/requests/:id` | MaintenanceRequestDetailView | Request details |

---

## Views

### MaintenanceDashboardView

The main dashboard provides an overview of maintenance operations.

**Features:**
- KPI cards showing open, in-progress, completed, and overdue requests
- Emergency request alerts with quick actions
- Recent activity feed with real-time updates
- Category breakdown visualization
- Quick action buttons for common tasks

**Usage:**
```vue
<template>
  <MaintenanceDashboardView />
</template>
```

### MaintenanceRequestListView

A comprehensive list view with filtering and pagination.

**Features:**
- Paginated table with configurable page size
- Advanced filters (status, category, priority, date range)
- Full-text search with debouncing (300ms)
- Column sorting (reported date, priority, status)
- Toggle filters for emergency, overdue, unassigned
- URL query parameter synchronization

**Query Parameters:**
```
/agency/maintenance/requests?status=submitted&priority=urgent&search=leak
```

### MaintenanceRequestDetailView

Detailed view of a single maintenance request.

**Features:**
- Complete request information display
- Property and tenant information cards
- Status timeline visualization
- Action modals (approve, reject, assign, complete)
- Image/attachment gallery
- Work order history

---

## Components

### Dashboard Components

#### MaintenanceKPICards

Displays 8 KPI statistics with trend indicators.

```vue
<MaintenanceKPICards
  :stats="dashboardStats"
  :loading="dashboardLoading"
  @kpi-click="navigateToFiltered"
/>
```

**Props:**
| Prop | Type | Description |
|------|------|-------------|
| stats | `AgencyMaintenanceDashboardStats` | Dashboard statistics |
| loading | `boolean` | Loading state |

**Events:**
- `@kpi-click`: Emitted when a KPI card is clicked

#### MaintenanceCharts

Data visualizations for maintenance metrics.

```vue
<MaintenanceCharts
  :stats="dashboardStats"
  :loading="dashboardLoading"
/>
```

**Displays:**
- Category distribution (bar chart)
- Status breakdown (donut chart)
- Priority distribution (circles)
- Weekly trend (bar chart)

#### RecentActivityFeed

Timeline of recent maintenance activities.

```vue
<RecentActivityFeed
  :activities="recentActivity"
  :loading="loading"
  :limit="10"
/>
```

#### EmergencyRequestsPanel

Alert banners for emergency and overdue requests.

```vue
<EmergencyRequestsPanel
  :emergency-requests="emergencyRequests"
  :overdue-requests="overdueRequests"
  @view-request="navigateToRequest"
  @view-all="navigateToFiltered"
/>
```

### Request Components

#### RequestFilters

Advanced filter panel with all filter options.

```vue
<RequestFilters
  v-model="filters"
  @update:filters="fetchRequests"
  @reset="resetFilters"
/>
```

#### RequestStatusTimeline

Visual timeline showing request lifecycle.

```vue
<RequestStatusTimeline
  :request="selectedRequest"
  :history="requestHistory"
/>
```

### Action Modals

#### ApproveRejectModal

Dual-mode modal for approve and reject actions.

```vue
<ApproveRejectModal
  :mode="'approve'"
  :request-id="request.id"
  :visible="showModal"
  @approve="handleApprove"
  @reject="handleReject"
  @close="closeModal"
/>
```

**Props:**
| Prop | Type | Description |
|------|------|-------------|
| mode | `'approve' \| 'reject'` | Modal mode |
| requestId | `string` | Request ID |
| visible | `boolean` | Visibility state |

#### AssignContractorModal

Contractor selection with ratings and availability.

```vue
<AssignContractorModal
  :request-id="request.id"
  :category="request.category"
  :visible="showModal"
  @assign="handleAssign"
  @close="closeModal"
/>
```

#### CompleteRequestModal

Work completion with cost and follow-up options.

```vue
<CompleteRequestModal
  :request-id="request.id"
  :visible="showModal"
  @complete="handleComplete"
  @close="closeModal"
/>
```

---

## Composable

### useMaintenanceAgency

The main composable provides reactive state management for all maintenance operations.

```typescript
import { useMaintenanceAgency } from '@/features/maintenance/composables/useMaintenanceAgency'

const {
  // State (readonly)
  dashboardStats,
  requests,
  selectedRequest,
  pagination,
  filters,
  emergencyRequests,
  overdueRequests,
  contractors,
  loading,
  error,

  // Computed
  openRequestsCount,
  pendingApprovalCount,
  hasEmergencies,
  hasOverdue,
  hasActiveFilters,

  // Actions
  fetchDashboardData,
  fetchRequests,
  fetchRequest,
  debouncedSearch,
  throttledRefresh,

  // Workflow Actions
  approveRequest,
  rejectRequest,
  assignRequest,
  completeRequest,
  cancelRequest,

  // Filter Actions
  setFilters,
  resetFilters,
  setPage,
  setSorting,

  // Polling Control
  pausePolling,
  resumePolling,
  isPollingActive
} = useMaintenanceAgency()
```

### State Properties

| Property | Type | Description |
|----------|------|-------------|
| `dashboardStats` | `Readonly<Ref<AgencyMaintenanceDashboardStats>>` | Dashboard KPIs |
| `requests` | `Readonly<Ref<MaintenanceRequest[]>>` | Current page requests |
| `selectedRequest` | `Readonly<Ref<MaintenanceRequest | null>>` | Selected request details |
| `pagination` | `Readonly<Ref<Pagination>>` | Pagination state |
| `filters` | `Readonly<Ref<AgencyMaintenanceFilters>>` | Active filters |
| `loading` | `Readonly<Ref<boolean>>` | Loading indicator |
| `error` | `Readonly<Ref<MaintenanceApiError | null>>` | Error state |

### Computed Properties

| Property | Type | Description |
|----------|------|-------------|
| `openRequestsCount` | `ComputedRef<number>` | Count of open requests |
| `pendingApprovalCount` | `ComputedRef<number>` | Pending approval count |
| `inProgressCount` | `ComputedRef<number>` | In-progress count |
| `hasEmergencies` | `ComputedRef<boolean>` | Has emergency requests |
| `hasOverdue` | `ComputedRef<boolean>` | Has overdue requests |
| `hasActiveFilters` | `ComputedRef<boolean>` | Filters applied |

### Actions

#### Dashboard Actions

```typescript
// Fetch all dashboard data (stats, activity, alerts)
await fetchDashboardData()

// Fetch only dashboard stats
await fetchDashboardStats()

// Fetch recent activity
await fetchRecentActivity(20) // limit parameter
```

#### Request Actions

```typescript
// Fetch requests with optional filters
await fetchRequests({ status: ['submitted'], priority: ['urgent'] })

// Fetch single request
await fetchRequest('request-id')

// Search with debouncing (300ms)
debouncedSearch('leaking faucet')

// Throttled refresh (5000ms minimum interval)
throttledRefresh()
```

#### Workflow Actions

```typescript
// Approve request
const result = await approveRequest({
  requestId: 'request-id',
  notes: 'Approved for immediate attention',
  priorityOverride: 'urgent'
})

// Reject request
const result = await rejectRequest({
  requestId: 'request-id',
  reason: 'Tenant responsibility per lease',
  suggestedAction: 'Contact tenant directly'
})

// Assign contractor
const result = await assignRequest({
  requestId: 'request-id',
  contractorId: 'contractor-id',
  scheduledDate: '2025-12-01',
  scheduledTimeSlot: 'morning',
  estimatedCost: 150,
  urgentAssignment: false
})

// Complete request
const result = await completeRequest({
  requestId: 'request-id',
  completionNotes: 'Faucet replaced successfully',
  actualCost: 175,
  requiresFollowUp: false
})
```

#### Filter & Pagination

```typescript
// Set filters (resets to page 1)
setFilters({ status: ['submitted', 'acknowledged'] })

// Reset all filters
resetFilters()

// Navigate pages
setPage(2)

// Change page size
setPageSize(25)

// Set sorting
setSorting('reportedDate', 'desc')
```

#### Polling Control

```typescript
// Auto-refresh every 60 seconds
resumePolling()

// Pause auto-refresh
pausePolling()

// Check polling state
console.log(isPollingActive.value)
```

---

## API Service

### maintenanceAgencyApi

The API service handles all HTTP requests to the backend.

```typescript
import { maintenanceAgencyApi } from '@/features/maintenance/services/maintenanceAgencyApi'
```

### Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/agency/maintenance/dashboard` | Dashboard stats |
| GET | `/api/v1/agency/maintenance/requests` | List requests |
| GET | `/api/v1/agency/maintenance/requests/:id` | Get request |
| POST | `/api/v1/agency/maintenance/requests/:id/approve` | Approve |
| POST | `/api/v1/agency/maintenance/requests/:id/reject` | Reject |
| POST | `/api/v1/agency/maintenance/requests/:id/assign` | Assign |
| POST | `/api/v1/agency/maintenance/requests/:id/complete` | Complete |
| GET | `/api/v1/agency/maintenance/contractors` | List contractors |
| GET | `/api/v1/agency/maintenance/emergency` | Emergency requests |
| GET | `/api/v1/agency/maintenance/overdue` | Overdue requests |

### Mock Fallback

The service includes mock data fallback for development:

```typescript
// Enable mock mode (automatic when backend unavailable)
maintenanceAgencyApi.setMockMode(true)
```

---

## Types

### Core Types

```typescript
// Request status enum
type MaintenanceStatus =
  | 'submitted'
  | 'acknowledged'
  | 'assigned'
  | 'in_progress'
  | 'waiting_parts'
  | 'waiting_approval'
  | 'completed'
  | 'cancelled'

// Request category enum
type MaintenanceCategory =
  | 'plumbing'
  | 'electrical'
  | 'hvac'
  | 'appliances'
  | 'structural'
  | 'pest_control'
  | 'landscaping'
  | 'cleaning'
  | 'security'
  | 'other'

// Priority levels
type MaintenancePriority = 'low' | 'medium' | 'high' | 'urgent'
```

### Request Interface

```typescript
interface MaintenanceRequest {
  id: string
  tenantId: string
  propertyId: string
  title: string
  description: string
  category: MaintenanceCategory
  priority: MaintenancePriority
  status: MaintenanceStatus
  isEmergency: boolean
  reportedDate: string
  preferredDate?: string
  images?: string[]
  assignedContractorId?: string
  resolvedDate?: string
  resolutionNotes?: string
  actualCost?: number
  property?: PropertyInfo
  tenant?: TenantInfo
  contractor?: ContractorInfo
}
```

### Filter Interface

```typescript
interface AgencyMaintenanceFilters {
  page?: number
  limit?: number
  status?: MaintenanceStatus[] | string | string[]
  category?: MaintenanceCategory[] | string | string[]
  priority?: MaintenancePriority[] | string | string[]
  propertyId?: string
  contractorId?: string
  isEmergency?: boolean
  isOverdue?: boolean
  search?: string
  dateFrom?: string
  dateTo?: string
  sortBy?: 'reportedDate' | 'priority' | 'status' | 'category'
  sortOrder?: 'asc' | 'desc'
}
```

### Payload Interfaces

```typescript
interface ApproveRequestPayload {
  requestId: string
  notes?: string
  priorityOverride?: MaintenancePriority
}

interface RejectRequestPayload {
  requestId: string
  reason: string
  suggestedAction?: string
}

interface AssignRequestPayload {
  requestId: string
  contractorId: string
  scheduledDate?: string
  scheduledTimeSlot?: string
  estimatedCost?: number
  urgentAssignment?: boolean
  notes?: string
}

interface CompleteRequestPayload {
  requestId: string
  completionNotes: string
  actualCost?: number
  afterImages?: string[]
  requiresFollowUp?: boolean
  followUpNotes?: string
  resolutionType?: string
  satisfactionRating?: number
}
```

---

## Internationalization

The module supports English and French translations.

### Translation Keys

```
maintenance.dashboard.title
maintenance.dashboard.openRequests
maintenance.dashboard.inProgress
maintenance.dashboard.completed
maintenance.dashboard.overdue
maintenance.dashboard.avgResolutionTime
maintenance.dashboard.emergencyAlert
maintenance.dashboard.overdueAlert

maintenance.requests.title
maintenance.requests.search
maintenance.requests.filters
maintenance.requests.noResults
maintenance.requests.table.id
maintenance.requests.table.property
maintenance.requests.table.category
maintenance.requests.table.priority
maintenance.requests.table.status
maintenance.requests.table.reportedDate

maintenance.actions.approve
maintenance.actions.reject
maintenance.actions.assign
maintenance.actions.complete
maintenance.actions.cancel

maintenance.status.submitted
maintenance.status.acknowledged
maintenance.status.assigned
maintenance.status.in_progress
maintenance.status.completed
maintenance.status.cancelled

maintenance.priority.low
maintenance.priority.medium
maintenance.priority.high
maintenance.priority.urgent

maintenance.category.plumbing
maintenance.category.electrical
maintenance.category.hvac
maintenance.category.appliances
...
```

### Usage

```vue
<template>
  <h1>{{ t('maintenance.dashboard.title') }}</h1>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
const { t } = useI18n()
</script>
```

---

## Testing

### Unit Tests

```bash
# Run maintenance unit tests
npm run test:unit -- --filter="maintenance"
```

### E2E Tests

```bash
# Run maintenance E2E tests
npx playwright test tests/e2e/agency/maintenance-dashboard.spec.ts
npx playwright test tests/e2e/agency/maintenance-workflow.spec.ts
```

### Test Coverage

| Area | Coverage |
|------|----------|
| Dashboard View | Dashboard KPIs, alerts, navigation |
| Request List | Filters, search, pagination, sorting |
| Request Detail | Actions, timeline, modals |
| Accessibility | WCAG 2.1 AA compliance |
| Responsive | Mobile (375px), Tablet (768px) |

### Test Files

```
tests/e2e/agency/
├── maintenance-dashboard.spec.ts  # Dashboard & list tests
└── maintenance-workflow.spec.ts   # Workflow action tests
```

---

## Performance

### Optimizations Implemented

1. **Debounced Search (300ms)**
   - Prevents excessive API calls during typing
   - Minimum 2 characters to trigger search

2. **Throttled Refresh (5000ms)**
   - Prevents overwhelming the server with poll updates
   - Ensures minimum interval between refreshes

3. **Auto-Polling (60s interval)**
   - Background refresh for real-time updates
   - Pauses when tab is not visible

4. **Pagination**
   - Default page size: 10 items
   - Configurable: 10, 25, 50, 100

5. **Lazy Loading**
   - Components loaded on-demand
   - Route-level code splitting

### Performance Metrics

| Metric | Target | Actual |
|--------|--------|--------|
| Dashboard Load | < 3s | ~2s |
| List Load | < 2s | ~1.5s |
| Search Response | < 500ms | ~300ms |
| Action Response | < 1s | ~500ms |

---

## Troubleshooting

### Common Issues

**1. Dashboard shows no data**
- Check backend connectivity
- Verify authentication token
- Check browser console for API errors

**2. Filters not working**
- Ensure URL parameters are properly encoded
- Check filter types match expected values
- Clear browser cache if using stale query params

**3. Modal not opening**
- Verify the request has a valid status for the action
- Check permission guards for the current user role

**4. Polling not updating**
- Check `isPollingActive` value
- Verify network connectivity
- Ensure tab is in foreground (polling pauses in background)

### Debug Mode

```typescript
// Enable debug logging
localStorage.setItem('maintenance_debug', 'true')

// Check current state
const maintenance = useMaintenanceAgency()
console.log('State:', {
  requests: maintenance.requests.value,
  filters: maintenance.filters.value,
  pagination: maintenance.pagination.value
})
```

---

## Related Documentation

- [Backend Maintenance Module](../../../maintenance/README.md)
- [API Reference](../../../maintenance/api-reference.md)
- [MAAGI Frontend Architecture](../../frontend/README.md)
- [Role-Based Access Control](../../../architecture/user-management-architecture.md)

---

## Changelog

### v1.0.0 (November 30, 2025)
- Initial release
- Dashboard view with KPIs and charts
- Request list with filters and pagination
- Request detail with action modals
- E2E test coverage
- Performance optimizations (debounced search, throttled refresh)
- i18n support (English/French)
