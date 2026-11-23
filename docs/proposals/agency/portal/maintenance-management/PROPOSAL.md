# Agency Portal: Maintenance Request Management

**Author:** Claude
**Date:** November 30, 2025
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §C).
**Priority:** High

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft"). Evidence: `internal/modules/maintenance/` (requests/work-orders/contractors) + `features/maintenance/` (note: 3 sub-handlers shelved as `.go.bak`). Tracked in docs/BACKLOG.md §C. |

---

## 1. Executive Summary

This proposal outlines the implementation of a comprehensive Maintenance Request Management system for the agency admin portal. While renters can currently submit and track maintenance requests through their portal, agencies lack the tools to efficiently manage, assign, and track these requests. This feature will enable property managers and agency staff to handle maintenance workflows end-to-end.

---

## 2. Current State Analysis

### 2.1 Existing Renter Portal Features
The renter portal already has comprehensive maintenance functionality:

| Feature | Status | Location |
|---------|--------|----------|
| Submit maintenance requests | ✅ Implemented | `RenterMaintenanceRequestView.vue` |
| View request status | ✅ Implemented | `RenterMaintenanceDetailView.vue` |
| Track request history | ✅ Implemented | `RenterMaintenanceHistoryView.vue` |
| Maintenance dashboard | ✅ Implemented | `RenterMaintenanceDashboardView.vue` |
| Add communications to request | ✅ Implemented | Via composable |
| Rate completed work | ✅ Implemented | After completion |
| Upload attachments | ✅ Implemented | Multipart form-data |

### 2.2 Backend Capabilities
The backend maintenance module is **well-developed** with:

- **Domain Model**: `MaintenanceRequest` aggregate with full lifecycle
- **Services**: Request handling, work orders, contractor management, reporting
- **Repository**: Full CRUD with search/filter capabilities
- **API Endpoints**: Comprehensive REST API for all operations

**Key Backend Endpoints (Already Available):**
```
POST   /maintenance/requests                    # Create request
GET    /maintenance/requests                    # List requests (paginated)
GET    /maintenance/requests/{id}               # Get single request
PUT    /maintenance/requests/{id}               # Update request
POST   /maintenance/requests/{id}/approve       # Approve request
POST   /maintenance/requests/{id}/reject        # Reject request
POST   /maintenance/requests/{id}/assign        # Assign to worker
POST   /maintenance/requests/{id}/complete      # Mark completed
POST   /maintenance/requests/{id}/cancel        # Cancel request
POST   /maintenance/requests/search             # Search/filter requests
GET    /maintenance/requests/overdue            # Overdue requests
GET    /maintenance/requests/emergency          # Emergency requests
```

### 2.3 Gap Analysis
| Capability | Renter Portal | Agency Portal | Backend |
|------------|---------------|---------------|---------|
| View all requests | ❌ (own only) | ❌ Missing | ✅ Ready |
| Manage requests | ❌ | ❌ Missing | ✅ Ready |
| Assign contractors | ❌ | ❌ Missing | ✅ Ready |
| Approve/Reject | ❌ | ❌ Missing | ✅ Ready |
| Work order management | ❌ | ❌ Missing | ✅ Ready |
| Analytics/Reporting | ❌ | ❌ Missing | ✅ Ready |
| Contractor management | ❌ | ❌ Missing | ✅ Ready |

---

## 3. Proposed Solution

### 3.1 Feature Overview

Create an **Agency Maintenance Module** with the following views:

```
/agency/maintenance/
├── dashboard                    # Overview with KPIs
├── requests                     # All requests list with filters
├── requests/:id                 # Request detail with actions
├── work-orders                  # Work order management
├── contractors                  # Contractor management
├── preventive                   # Preventive maintenance schedules
└── reports                      # Analytics and reporting
```

### 3.2 Core Views

#### 3.2.1 Maintenance Dashboard (`MaintenanceDashboardView.vue`)

**Purpose:** High-level overview of maintenance operations

**Components:**
- **KPI Cards:**
  - Open Requests (total, by priority)
  - In Progress
  - Completed This Month
  - Average Resolution Time
  - Emergency Requests (highlighted)
  - Overdue Requests (highlighted)

- **Quick Actions:**
  - Create Request (on behalf of renter)
  - View Emergency Requests
  - View Overdue Requests
  - Process Pending Approvals

- **Charts:**
  - Requests by Category (pie chart)
  - Requests by Status (bar chart)
  - Resolution Time Trend (line chart)
  - Requests by Property (table)

- **Recent Activity Feed:**
  - Latest status changes
  - New submissions
  - Completed work

#### 3.2.2 Request List View (`MaintenanceRequestListView.vue`)

**Purpose:** Comprehensive list with filtering and bulk actions

**Features:**
- **Advanced Filters:**
  - Status (multi-select)
  - Priority (multi-select)
  - Category (multi-select)
  - Property (searchable dropdown)
  - Assigned To (staff/contractor)
  - Date Range (submitted, due)
  - Overdue Only (toggle)

- **List Columns:**
  - ID / Reference Number
  - Property (name, address)
  - Renter (name)
  - Title / Description preview
  - Category
  - Priority (color-coded)
  - Status (badge)
  - Submitted Date
  - Assigned To
  - Actions

- **Bulk Actions:**
  - Assign to Contractor
  - Change Priority
  - Export Selected
  - Mark as Completed

- **Views:**
  - Table View (default)
  - Kanban View (by status)
  - Calendar View (by due date)

#### 3.2.3 Request Detail View (`MaintenanceRequestDetailView.vue`)

**Purpose:** Full request details with all management actions

**Sections:**

1. **Header:**
   - Request ID, Status Badge, Priority Badge
   - Quick Actions: Approve, Reject, Assign, Complete, Cancel

2. **Request Information:**
   - Title, Description
   - Category, Urgency
   - Requested Date, Preferred Time Slot
   - Location within property
   - Access instructions

3. **Property & Renter Info:**
   - Property details (link to property page)
   - Renter contact information
   - Lease status

4. **Status Timeline:**
   - Visual timeline of all status changes
   - Who changed, when, notes

5. **Assignment Panel:**
   - Current assignee
   - Assign/Reassign button
   - Contractor selection modal
   - Internal staff selection

6. **Cost & Approval:**
   - Estimated cost
   - Approval required flag
   - Approval history
   - Actual cost (post-completion)

7. **Attachments:**
   - Before images (from renter)
   - After images (from contractor)
   - Documents (invoices, receipts)
   - Upload capability

8. **Communication Thread:**
   - All messages between parties
   - Add new message
   - Internal notes (agency-only)

9. **Work Order Link:**
   - Associated work order (if created)
   - Create work order button

#### 3.2.4 Contractor Management (`ContractorManagementView.vue`)

**Purpose:** Manage contractor database

**Features:**
- Contractor list with search/filter
- Add new contractor
- Edit contractor details
- View contractor performance metrics
- Contractor availability calendar
- Service categories mapping
- Rating history

---

## 4. Technical Implementation

### 4.1 Frontend Structure

```
frontend/maagi-ui/src/features/maintenance/
├── views/
│   ├── MaintenanceDashboardView.vue
│   ├── MaintenanceRequestListView.vue
│   ├── MaintenanceRequestDetailView.vue
│   ├── WorkOrderListView.vue
│   ├── ContractorManagementView.vue
│   ├── PreventiveMaintenanceView.vue
│   └── MaintenanceReportsView.vue
├── components/
│   ├── dashboard/
│   │   ├── MaintenanceKPICards.vue
│   │   ├── MaintenanceCharts.vue
│   │   └── RecentActivityFeed.vue
│   ├── requests/
│   │   ├── RequestFilters.vue
│   │   ├── RequestTable.vue
│   │   ├── RequestKanban.vue
│   │   ├── RequestCard.vue
│   │   └── RequestTimeline.vue
│   ├── assignment/
│   │   ├── AssignmentModal.vue
│   │   ├── ContractorSelector.vue
│   │   └── StaffSelector.vue
│   ├── actions/
│   │   ├── ApproveRejectModal.vue
│   │   ├── CompleteRequestModal.vue
│   │   └── CancelRequestModal.vue
│   └── communication/
│       ├── RequestCommunication.vue
│       └── InternalNotesPanel.vue
├── services/
│   └── maintenanceAgencyApi.ts
├── composables/
│   └── useMaintenanceAgency.ts
└── types/
    └── maintenanceAgency.ts
```

### 4.2 API Service (`maintenanceAgencyApi.ts`)

```typescript
// Agency-specific maintenance API service
class MaintenanceAgencyApi {
  private baseUrl = '/api/v1/maintenance';

  // Dashboard
  async getDashboardStats(): Promise<MaintenanceDashboardStats>;
  async getRecentActivity(): Promise<MaintenanceActivity[]>;

  // Requests
  async getRequests(filters: RequestFilters): Promise<PaginatedResponse<MaintenanceRequest>>;
  async getRequest(id: string): Promise<MaintenanceRequest>;
  async createRequest(data: CreateRequestData): Promise<MaintenanceRequest>;
  async updateRequest(id: string, data: UpdateRequestData): Promise<MaintenanceRequest>;

  // Actions
  async approveRequest(id: string, notes?: string): Promise<MaintenanceRequest>;
  async rejectRequest(id: string, reason: string): Promise<MaintenanceRequest>;
  async assignRequest(id: string, assigneeId: string, type: 'staff' | 'contractor'): Promise<MaintenanceRequest>;
  async completeRequest(id: string, data: CompletionData): Promise<MaintenanceRequest>;
  async cancelRequest(id: string, reason: string): Promise<MaintenanceRequest>;

  // Search
  async searchRequests(criteria: SearchCriteria): Promise<PaginatedResponse<MaintenanceRequest>>;
  async getOverdueRequests(): Promise<MaintenanceRequest[]>;
  async getEmergencyRequests(): Promise<MaintenanceRequest[]>;

  // Contractors
  async getContractors(filters?: ContractorFilters): Promise<Contractor[]>;
  async getContractor(id: string): Promise<Contractor>;
  async createContractor(data: CreateContractorData): Promise<Contractor>;
  async updateContractor(id: string, data: UpdateContractorData): Promise<Contractor>;

  // Work Orders
  async createWorkOrder(requestId: string, data: WorkOrderData): Promise<WorkOrder>;
  async getWorkOrders(filters?: WorkOrderFilters): Promise<PaginatedResponse<WorkOrder>>;

  // Reporting
  async getMaintenanceReport(params: ReportParams): Promise<MaintenanceReport>;
}
```

### 4.3 Composable (`useMaintenanceAgency.ts`)

```typescript
export function useMaintenanceAgency() {
  // State
  const requests = ref<MaintenanceRequest[]>([]);
  const selectedRequest = ref<MaintenanceRequest | null>(null);
  const dashboardStats = ref<DashboardStats | null>(null);
  const isLoading = ref(false);
  const error = ref<string | null>(null);

  // Computed
  const pendingRequests = computed(() => requests.value.filter(r => r.status === 'submitted'));
  const emergencyRequests = computed(() => requests.value.filter(r => r.priority === 'urgent'));
  const overdueRequests = computed(() => /* logic */);
  const requestsByStatus = computed(() => /* grouped */);

  // Actions
  async function fetchRequests(filters?: RequestFilters);
  async function fetchRequest(id: string);
  async function approveRequest(id: string, notes?: string);
  async function rejectRequest(id: string, reason: string);
  async function assignRequest(id: string, assigneeId: string, type: 'staff' | 'contractor');
  async function completeRequest(id: string, data: CompletionData);
  async function cancelRequest(id: string, reason: string);
  async function fetchDashboardStats();

  // Auto-refresh
  const { pause, resume } = useIntervalFn(fetchRequests, 60000); // 1 minute

  return {
    // State
    requests, selectedRequest, dashboardStats, isLoading, error,
    // Computed
    pendingRequests, emergencyRequests, overdueRequests, requestsByStatus,
    // Actions
    fetchRequests, fetchRequest, approveRequest, rejectRequest,
    assignRequest, completeRequest, cancelRequest, fetchDashboardStats,
    // Polling control
    pausePolling: pause, resumePolling: resume
  };
}
```

### 4.4 Route Configuration

```typescript
// Add to agency routes
{
  path: '/maintenance',
  name: 'maintenance',
  meta: { requiresAuth: true, roles: ['agency_admin', 'property_manager', 'maintenance_manager'] },
  children: [
    { path: '', redirect: 'dashboard' },
    { path: 'dashboard', name: 'maintenance-dashboard', component: MaintenanceDashboardView },
    { path: 'requests', name: 'maintenance-requests', component: MaintenanceRequestListView },
    { path: 'requests/:id', name: 'maintenance-request-detail', component: MaintenanceRequestDetailView },
    { path: 'work-orders', name: 'work-orders', component: WorkOrderListView },
    { path: 'contractors', name: 'contractors', component: ContractorManagementView },
    { path: 'preventive', name: 'preventive-maintenance', component: PreventiveMaintenanceView },
    { path: 'reports', name: 'maintenance-reports', component: MaintenanceReportsView }
  ]
}
```

---

## 5. User Stories

### 5.1 Property Manager
- As a property manager, I want to see all maintenance requests across my properties so I can prioritize work
- As a property manager, I want to assign requests to contractors so work can begin
- As a property manager, I want to approve cost estimates before work proceeds
- As a property manager, I want to track overdue requests so nothing falls through the cracks

### 5.2 Maintenance Manager
- As a maintenance manager, I want to view emergency requests immediately so I can respond quickly
- As a maintenance manager, I want to manage contractor assignments based on availability and expertise
- As a maintenance manager, I want to track resolution times so I can improve service

### 5.3 Agency Admin
- As an agency admin, I want maintenance analytics so I can measure operational efficiency
- As an agency admin, I want to see maintenance costs by property/owner for financial reporting

---

## 6. Implementation Phases

### Phase 1: Core Request Management (Week 1-2)
- [ ] Dashboard view with KPIs
- [ ] Request list view with filters
- [ ] Request detail view
- [ ] Basic actions (approve, reject, assign, complete)
- [ ] API service and composable

### Phase 2: Enhanced Features (Week 3)
- [ ] Kanban view for requests
- [ ] Bulk actions
- [ ] Communication thread
- [ ] Internal notes

### Phase 3: Contractor Management (Week 4)
- [ ] Contractor list and detail views
- [ ] Contractor performance metrics
- [ ] Smart assignment suggestions

### Phase 4: Advanced Features (Week 5)
- [ ] Work order management
- [ ] Preventive maintenance schedules
- [ ] Reports and analytics

---

## 7. Navigation Integration

Add to agency sidebar navigation:

```typescript
{
  label: 'Maintenance',
  icon: WrenchScrewdriverIcon,
  children: [
    { label: 'Dashboard', path: '/maintenance/dashboard' },
    { label: 'Requests', path: '/maintenance/requests', badge: pendingCount },
    { label: 'Work Orders', path: '/maintenance/work-orders' },
    { label: 'Contractors', path: '/maintenance/contractors' },
    { label: 'Preventive', path: '/maintenance/preventive' },
    { label: 'Reports', path: '/maintenance/reports' }
  ]
}
```

---

## 8. Permissions & Access Control

| Action | Agency Admin | Property Manager | Maintenance Manager | Staff |
|--------|--------------|------------------|---------------------|-------|
| View all requests | ✅ | ✅ (assigned properties) | ✅ | ✅ (assigned) |
| Create request | ✅ | ✅ | ✅ | ❌ |
| Approve request | ✅ | ✅ | ❌ | ❌ |
| Reject request | ✅ | ✅ | ❌ | ❌ |
| Assign request | ✅ | ✅ | ✅ | ❌ |
| Complete request | ✅ | ✅ | ✅ | ✅ |
| Manage contractors | ✅ | ❌ | ✅ | ❌ |
| View reports | ✅ | ✅ | ✅ | ❌ |

---

## 9. Success Metrics

- **Operational:**
  - Average resolution time reduced by 20%
  - 100% of emergency requests acknowledged within 1 hour
  - Zero requests unassigned for >24 hours

- **User Adoption:**
  - 90% of requests managed through portal (vs. phone/email)
  - All property managers using dashboard daily

---

## 10. Dependencies

- Backend maintenance module (✅ Ready)
- Authentication & authorization middleware (✅ Ready)
- Property module integration (✅ Ready)
- Contractor module (✅ Ready)
- File upload service (✅ Ready)

---

## 11. Risks & Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| Large request volumes | Performance | Pagination, lazy loading, caching |
| Real-time updates needed | UX | WebSocket or polling with configurable intervals |
| Complex filtering | UX | Save filter presets, URL state persistence |
| Mobile usage | Accessibility | Responsive design, mobile-first components |

---

## 12. Open Questions

1. Should agencies be able to create requests on behalf of renters?
2. What notification channels for urgent requests (email, SMS, push)?
3. Integration with external contractor management systems?
4. SLA tracking and escalation rules?

---

## 13. References

- Renter maintenance implementation: `frontend/maagi-ui/src/features/renters/views/RenterMaintenance*.vue`
- Backend maintenance module: `internal/modules/maintenance/`
- Maintenance API: `internal/modules/maintenance/presentation/routes/maintenance_routes.go`
