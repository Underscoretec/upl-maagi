# Maintenance Request KPI Tracking Proposal

**Date:** 2025-01-06
**Author:** Claude Code
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §C).
**Related:** WebSocket Consolidation Implementation

---

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Proposal"). Evidence: `kpi_maintenance_subscriber.go` + `kpi_tracker_service.go` + `MaintenanceKPICards.vue` + `useDashboardRealtimeKPIs.v2.ts`. Tracked in docs/BACKLOG.md §C. |

---

## Executive Summary

This proposal outlines the implementation of real-time KPI tracking for maintenance requests in the MAAGI system. Currently, property owner and property count KPIs update in real-time on the agency dashboard, but maintenance request counts remain static. This proposal bridges that gap by implementing event-driven KPI tracking for maintenance work orders.

## Problem Statement

### Current State
- ✅ **Property Owners KPI**: Updates in real-time when owners are created/updated
- ✅ **Properties KPI**: Updates in real-time when properties are created/updated
- ❌ **Maintenance Requests KPI**: Does NOT update in real-time when work orders are created/updated
- ❌ **Dashboard shows stale data**: Agency managers must refresh to see current maintenance counts

### Impact
- Agency managers cannot see up-to-date maintenance request counts
- Dashboard appears unresponsive when renters submit maintenance requests
- Inconsistent user experience across dashboard KPIs
- Reduced operational efficiency for maintenance management

---

## Maintenance Request Flow

### 1. Renter Submits Maintenance Request

**User Journey:**
1. Renter logs into RENTER_PORTAL
2. Navigates to "Maintenance" section
3. Submits maintenance request form with:
   - Title, Description
   - Category (plumbing, electrical, appliance, etc.)
   - Priority (low, medium, high, emergency)
   - Location within property
   - Photos (optional)

**API Endpoint:**
```http
POST /api/v1/maintenance/requests
Authorization: Bearer {renter_jwt_token}
Content-Type: application/json

{
  "property_id": "uuid",
  "title": "Leaking kitchen faucet",
  "description": "The kitchen faucet has been dripping constantly for 2 days",
  "category": "plumbing",
  "priority": "medium",
  "location": "Kitchen",
  "preferred_date": "2025-01-10T09:00:00Z",
  "access_instructions": "Keys with building manager",
  "contact_phone": "+1234567890",
  "image_urls": ["https://..."]
}
```

**Response:**
```json
{
  "id": "request-uuid",
  "work_order_number": "WO-2025-001234",
  "status": "pending",
  "created_at": "2025-01-06T10:30:00Z"
}
```

### 2. Backend Processing

**Current Implementation:**
```go
// internal/modules/maintenance/application/services/maintenance_request_service.go
func (s *MaintenanceRequestService) CreateMaintenanceRequest(ctx context.Context, req *CreateMaintenanceRequestDTO) (*MaintenanceRequest, error) {
    // 1. Validate request
    // 2. Create maintenance request entity
    maintenanceRequest := domain.NewMaintenanceRequest(...)

    // 3. Save to database
    err := s.maintenanceRequestRepo.Create(ctx, maintenanceRequest)

    // 4. Create associated work order
    workOrder := domain.NewWorkOrder(...)
    workOrder.Status = domain.WorkOrderStatusPending  // ← Initial status
    err = s.workOrderRepo.Create(ctx, workOrder)

    // 5. ❌ NO KPI TRACKING HERE - This is what we need to add!

    // 6. Publish domain event (if event bus available)
    // s.eventPublisher.Publish(NewMaintenanceRequestCreatedEvent(...))

    return maintenanceRequest, nil
}
```

### 3. Work Order Status Lifecycle

**Status Flow:**
```
pending → assigned → in_progress → completed
         ↘ cancelled
```

**Status Definitions:**
- **pending**: Work order created, awaiting assignment
- **assigned**: Contractor assigned, waiting to start
- **in_progress**: Work actively being performed
- **completed**: Work finished successfully
- **cancelled**: Request cancelled before completion

### 4. Agency Dashboard Display

**Current Dashboard View:**
```
┌─────────────────────────────┐
│  Maintenance Requests       │
│         3                    │  ← Static count (placeholder)
│  Pending & In Progress      │
└─────────────────────────────┘
```

**Proposed Real-Time View:**
```
┌─────────────────────────────┐
│  Maintenance Requests       │
│         8                    │  ← Real-time count (pending + in_progress)
│  Pending (5) | Active (3)   │  ← Breakdown by status
│  ✓ Updates live via WebSocket
└─────────────────────────────┘
```

---

## Proposed Solution

### Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                         RENTER PORTAL                            │
│  (Renter submits maintenance request via web form)              │
└──────────────────────┬───────────────────────────────────────────┘
                       │ POST /api/v1/maintenance/requests
                       ▼
┌─────────────────────────────────────────────────────────────────┐
│                   MAINTENANCE MODULE                             │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │  MaintenanceRequestService.CreateMaintenanceRequest()   │   │
│  │    1. Validate & create maintenance request             │   │
│  │    2. Create work order (status: "pending")             │   │
│  │    3. Save to database                                  │   │
│  │    4. ✨ NEW: Publish WorkOrderCreatedEvent             │   │
│  └────────────────────┬────────────────────────────────────┘   │
└───────────────────────┼─────────────────────────────────────────┘
                        │ Domain Event: WorkOrderCreatedEvent
                        ▼
┌─────────────────────────────────────────────────────────────────┐
│                   EVENT BUS (NATS JetStream)                     │
│  Subject: maintenance.work_order.created                         │
│  Payload: { work_order_id, status: "pending", tenant_id, ... }  │
└────────────────────┬────────────────────────────────────────────┘
                     │ Event Subscription
                     ▼
┌─────────────────────────────────────────────────────────────────┐
│                   REPORTING MODULE                               │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │  KPITrackerEventSubscriber                              │   │
│  │    - Listens to: maintenance.work_order.*               │   │
│  │    - On work_order.created:                             │   │
│  │        kpiTracker.TrackMaintenanceCount(                │   │
│  │          tenantID, "pending", "work_order_created")     │   │
│  │    - On work_order.status_changed:                      │   │
│  │        kpiTracker.TrackMaintenanceCount(...)            │   │
│  └────────────────────┬────────────────────────────────────┘   │
└───────────────────────┼─────────────────────────────────────────┘
                        │
                        ▼
┌─────────────────────────────────────────────────────────────────┐
│               KPITrackerService.TrackMaintenanceCount()          │
│  1. Get cached count for status (e.g., "pending")               │
│  2. Query database for current count                             │
│  3. Compare old vs new count                                     │
│  4. If changed:                                                  │
│     - Publish MaintenanceCountChangedEvent                       │
│     - Update cache                                               │
└────────────────────┬────────────────────────────────────────────┘
                     │ KPI Event: kpi.maintenance.count_changed
                     ▼
┌─────────────────────────────────────────────────────────────────┐
│               WEBSOCKET SERVICE (Real-time)                      │
│  Subject: kpi.maintenance.count_changed                          │
│  Payload: {                                                      │
│    tenant_id, status: "pending",                                 │
│    old_count: 2, new_count: 3, change_reason: "work_order_created"
│  }                                                               │
└────────────────────┬────────────────────────────────────────────┘
                     │ WebSocket Push
                     ▼
┌─────────────────────────────────────────────────────────────────┐
│                   AGENCY DASHBOARD (Frontend)                    │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │  useDashboardRealtimeKPIs.v2.ts                         │   │
│  │    - Subscribed to: kpi.>                               │   │
│  │    - Receives: kpi.maintenance.count_changed            │   │
│  │    - Updates reactive state:                            │   │
│  │        maintenanceCounts.value[status] = new_count      │   │
│  │    - UI updates automatically (Vue reactivity)          │   │
│  └─────────────────────────────────────────────────────────┘   │
│                                                                  │
│  Dashboard Display:                                              │
│    Maintenance Requests: 3 → 8 (updates without refresh) ✓      │
└─────────────────────────────────────────────────────────────────┘
```

### Implementation Components

#### 1. Work Order Domain Events

**New Events (to be published by maintenance module):**

```go
// internal/modules/maintenance/domain/events.go
package domain

const (
    EventWorkOrderCreated      = "maintenance.work_order.created"
    EventWorkOrderStatusChanged = "maintenance.work_order.status_changed"
    EventWorkOrderDeleted      = "maintenance.work_order.deleted"
)

type WorkOrderCreatedEvent struct {
    WorkOrderID   ID        `json:"work_order_id"`
    TenantID      ID        `json:"tenant_id"`
    PropertyID    ID        `json:"property_id"`
    Status        string    `json:"status"` // "pending"
    Priority      string    `json:"priority"`
    Category      string    `json:"category"`
    CreatedBy     ID        `json:"created_by"`
    CreatedAt     time.Time `json:"created_at"`
}

type WorkOrderStatusChangedEvent struct {
    WorkOrderID   ID        `json:"work_order_id"`
    TenantID      ID        `json:"tenant_id"`
    OldStatus     string    `json:"old_status"`
    NewStatus     string    `json:"new_status"`
    ChangedBy     ID        `json:"changed_by"`
    ChangedAt     time.Time `json:"changed_at"`
    ChangeReason  string    `json:"change_reason"`
}
```

#### 2. KPI Tracker Event Subscriber

**New Subscriber:**

```go
// internal/modules/reporting/infrastructure/subscribers/kpi_maintenance_subscriber.go
package subscribers

type KPIMaintenanceSubscriber struct {
    eventBus       domain.EventBus
    kpiTracker     *services.KPITrackerService
}

func NewKPIMaintenanceSubscriber(
    eventBus domain.EventBus,
    kpiTracker *services.KPITrackerService,
) *KPIMaintenanceSubscriber {
    return &KPIMaintenanceSubscriber{
        eventBus:   eventBus,
        kpiTracker: kpiTracker,
    }
}

func (s *KPIMaintenanceSubscriber) Subscribe(ctx context.Context) error {
    // Subscribe to work order created events
    err := s.eventBus.Subscribe(ctx, "maintenance.work_order.created", s.handleWorkOrderCreated)
    if err != nil {
        return err
    }

    // Subscribe to work order status changed events
    err = s.eventBus.Subscribe(ctx, "maintenance.work_order.status_changed", s.handleWorkOrderStatusChanged)
    if err != nil {
        return err
    }

    // Subscribe to work order deleted events
    err = s.eventBus.Subscribe(ctx, "maintenance.work_order.deleted", s.handleWorkOrderDeleted)
    if err != nil {
        return err
    }

    return nil
}

func (s *KPIMaintenanceSubscriber) handleWorkOrderCreated(ctx context.Context, event domain.Event) error {
    workOrderEvent, ok := event.GetPayload().(maintenanceDomain.WorkOrderCreatedEvent)
    if !ok {
        return fmt.Errorf("invalid event payload type")
    }

    // Track maintenance count for the new work order status
    return s.kpiTracker.TrackMaintenanceCount(
        ctx,
        workOrderEvent.TenantID,
        workOrderEvent.Status, // "pending"
        "work_order_created",
    )
}

func (s *KPIMaintenanceSubscriber) handleWorkOrderStatusChanged(ctx context.Context, event domain.Event) error {
    workOrderEvent, ok := event.GetPayload().(maintenanceDomain.WorkOrderStatusChangedEvent)
    if !ok {
        return fmt.Errorf("invalid event payload type")
    }

    // Track counts for both old and new statuses
    // This ensures accurate counts when work orders transition between statuses

    // Track old status (count should decrease)
    err := s.kpiTracker.TrackMaintenanceCount(
        ctx,
        workOrderEvent.TenantID,
        workOrderEvent.OldStatus,
        "work_order_status_changed",
    )
    if err != nil {
        return err
    }

    // Track new status (count should increase)
    return s.kpiTracker.TrackMaintenanceCount(
        ctx,
        workOrderEvent.TenantID,
        workOrderEvent.NewStatus,
        "work_order_status_changed",
    )
}

func (s *KPIMaintenanceSubscriber) handleWorkOrderDeleted(ctx context.Context, event domain.Event) error {
    // Implementation for work order deletion
    // Decrements count for the status the work order was in
}
```

#### 3. Frontend Integration (Already Complete)

The frontend is **already implemented** and ready to receive maintenance KPI updates:

```typescript
// frontend/maagi-ui/src/composables/useDashboardRealtimeKPIs.v2.ts

// ✅ Already subscribed to 'kpi.>' which includes maintenance events
const unsubscribe = subscribe('kpi.>', (topic, data) => {
  // Extract payload (backend wraps in event structure)
  const actualData = data && typeof data === 'object' && 'payload' in data
    ? data.payload
    : data

  // Route to specific handler
  switch (topic) {
    case 'kpi.maintenance.count_changed':  // ✅ Already has handler
      handleMaintenanceCountUpdate(topic, actualData)
      break
    // ... other KPI handlers
  }
})

// ✅ Handler already exists and updates reactive state
const handleMaintenanceCountUpdate: MessageHandler<MaintenanceCountUpdate> = (topic, data) => {
  console.log('[DashboardRealtimeKPIs] Maintenance count update:', data)

  // Update the specific status count
  const status = data.status as keyof typeof maintenanceCounts.value
  if (status in maintenanceCounts.value) {
    maintenanceCounts.value[status] = data.new_count  // Vue reactivity ✓
  }
}

// ✅ Reactive state exposed to components
return {
  maintenanceCounts,  // { pending: 5, in_progress: 3, completed: 20 }
  // ... other KPI state
}
```

**Dashboard Component Usage:**
```vue
<template>
  <div class="card">
    <h3>Maintenance Requests</h3>
    <div class="count">
      {{ maintenanceRequestsCount }}  <!-- Auto-updates via WebSocket -->
    </div>
    <p class="breakdown">
      Pending ({{ maintenanceCounts.pending }}) |
      Active ({{ maintenanceCounts.in_progress }})
    </p>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useDashboardRealtimeKPIs } from '@/composables/useDashboardRealtimeKPIs.v2'

const { maintenanceCounts } = useDashboardRealtimeKPIs()

// Dashboard shows pending + in_progress as "active" requests
const maintenanceRequestsCount = computed(() =>
  maintenanceCounts.value.pending + maintenanceCounts.value.in_progress
)
</script>
```

---

## API Specifications

### Maintenance Request Endpoints

#### Create Maintenance Request (Renter)
```http
POST /api/v1/maintenance/requests
Authorization: Bearer {renter_jwt}
```

**Request Body:**
```json
{
  "property_id": "uuid",
  "title": "string (required)",
  "description": "string (required)",
  "category": "plumbing|electrical|appliance|hvac|structural|pest|landscaping|security|other",
  "priority": "low|medium|high|emergency",
  "location": "string",
  "preferred_date": "ISO8601 datetime",
  "access_instructions": "string",
  "contact_person": "string",
  "contact_phone": "string",
  "image_urls": ["url1", "url2"]
}
```

**Response:** 201 Created
```json
{
  "id": "uuid",
  "work_order_number": "WO-2025-001234",
  "status": "pending",
  "estimated_response_time": "2-4 hours",
  "created_at": "ISO8601 datetime"
}
```

#### Update Work Order Status (Agency)
```http
POST /api/v1/maintenance/work-orders/{id}/start
Authorization: Bearer {agency_jwt}
```

**Response:** 200 OK
```json
{
  "id": "uuid",
  "status": "in_progress",
  "actual_start_date": "ISO8601 datetime",
  "updated_at": "ISO8601 datetime"
}
```

**Triggers:**
1. Domain Event: `maintenance.work_order.status_changed`
2. KPI Tracking: Updates counts for "pending" (-1) and "in_progress" (+1)
3. WebSocket Push: `kpi.maintenance.count_changed` events (x2, one per status)
4. Dashboard Update: Real-time UI refresh

---

## Implementation Plan

### Phase 1: Backend Event Publishing (Maintenance Module)
**Duration:** 2 hours
**Files Modified:**
- `internal/modules/maintenance/domain/events.go` (create)
- `internal/modules/maintenance/application/services/maintenance_request_service.go` (modify)
- `internal/modules/maintenance/application/services/work_order_service.go` (modify)

**Tasks:**
1. Define `WorkOrderCreatedEvent`, `WorkOrderStatusChangedEvent`, `WorkOrderDeletedEvent`
2. Publish events in `CreateMaintenanceRequest()` after work order creation
3. Publish events in status change methods (`StartWorkOrder()`, `CompleteWorkOrder()`, etc.)
4. Add unit tests for event publishing

### Phase 2: KPI Event Subscriber (Reporting Module)
**Duration:** 1.5 hours
**Files Modified:**
- `internal/modules/reporting/infrastructure/subscribers/kpi_maintenance_subscriber.go` (create)
- `internal/modules/reporting/infrastructure/wire.go` (modify)

**Tasks:**
1. Create `KPIMaintenanceSubscriber` with event handlers
2. Subscribe to `maintenance.work_order.*` events
3. Call `kpiTracker.TrackMaintenanceCount()` on events
4. Register subscriber in dependency injection
5. Add integration tests

### Phase 3: Testing & Validation
**Duration:** 1 hour
**Tasks:**
1. Manual testing:
   - Create maintenance request as renter
   - Verify work order created with status "pending"
   - Check agency dashboard updates immediately
   - Update work order status to "in_progress"
   - Verify dashboard reflects both status changes
2. Integration tests for event flow
3. Load testing with concurrent requests
4. Verify WebSocket message delivery

### Phase 4: Documentation
**Duration:** 0.5 hours
**Tasks:**
1. Update API documentation
2. Document event flow diagrams
3. Update dashboard user guide
4. Add troubleshooting section

---

## Success Criteria

### Functional Requirements
- ✅ Renter can submit maintenance request via API
- ✅ Work order created automatically with status "pending"
- ✅ KPI event published when work order created
- ✅ Dashboard maintenance count increases in real-time (no refresh needed)
- ✅ Status changes reflect immediately on dashboard
- ✅ Counts accurate across all statuses (pending, in_progress, completed)

### Non-Functional Requirements
- ⏱️ **Latency**: KPI update appears on dashboard within 500ms of work order creation
- 📊 **Accuracy**: Counts match database queries with 100% consistency
- 🔄 **Reliability**: No missed events under normal load (< 100 req/sec)
- 🛡️ **Security**: Multi-tenant isolation maintained (users only see their tenant's data)

---

## Risk Assessment

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Event publishing fails | Low | High | Add retry logic with exponential backoff |
| KPI count drift from DB | Medium | Medium | Add periodic reconciliation job (hourly) |
| WebSocket connection loss | Medium | Low | Frontend auto-reconnects, resyncs state |
| Performance degradation | Low | Medium | Cache KPI counts in Redis, invalidate on change |
| Multiple status changes race | Low | High | Use database transactions, optimistic locking |

---

## Testing Strategy

### Unit Tests
```go
// Test event publishing
func TestCreateMaintenanceRequest_PublishesWorkOrderCreatedEvent(t *testing.T) {
    // Arrange
    mockEventBus := mocks.NewMockEventBus()
    service := NewMaintenanceRequestService(..., mockEventBus)

    // Act
    _, err := service.CreateMaintenanceRequest(ctx, request)

    // Assert
    assert.NoError(t, err)
    assert.True(t, mockEventBus.EventPublished("maintenance.work_order.created"))
}

// Test KPI tracking
func TestKPIMaintenanceSubscriber_HandlesWorkOrderCreated(t *testing.T) {
    // Arrange
    mockKPITracker := mocks.NewMockKPITracker()
    subscriber := NewKPIMaintenanceSubscriber(..., mockKPITracker)

    event := domain.WorkOrderCreatedEvent{
        TenantID: tenantID,
        Status:   "pending",
    }

    // Act
    err := subscriber.handleWorkOrderCreated(ctx, event)

    // Assert
    assert.NoError(t, err)
    mockKPITracker.AssertCalled(t, "TrackMaintenanceCount", tenantID, "pending", "work_order_created")
}
```

### Integration Tests
```go
// Test full event flow
func TestMaintenanceKPITracking_EndToEnd(t *testing.T) {
    // 1. Create maintenance request
    request := createTestMaintenanceRequest()
    maintenanceReq, err := maintenanceService.CreateMaintenanceRequest(ctx, request)
    assert.NoError(t, err)

    // 2. Wait for event processing
    time.Sleep(100 * time.Millisecond)

    // 3. Verify KPI updated
    kpis := kpiTracker.GetKPIDashboard(ctx, tenantID)
    assert.Equal(t, 1, kpis.MaintenanceCount["pending"])

    // 4. Change work order status
    err = workOrderService.StartWorkOrder(ctx, maintenanceReq.WorkOrderID)
    assert.NoError(t, err)

    // 5. Wait for event processing
    time.Sleep(100 * time.Millisecond)

    // 6. Verify counts updated
    kpis = kpiTracker.GetKPIDashboard(ctx, tenantID)
    assert.Equal(t, 0, kpis.MaintenanceCount["pending"])
    assert.Equal(t, 1, kpis.MaintenanceCount["in_progress"])
}
```

### Frontend Tests
```typescript
// Test WebSocket message handling
describe('useDashboardRealtimeKPIs', () => {
  it('updates maintenance count when KPI event received', async () => {
    const { maintenanceCounts } = useDashboardRealtimeKPIs()

    // Simulate WebSocket message
    const message = {
      topic: 'kpi.maintenance.count_changed',
      data: {
        payload: {
          tenant_id: 'test-tenant',
          status: 'pending',
          old_count: 2,
          new_count: 3,
          change_reason: 'work_order_created'
        }
      }
    }

    // Trigger message handler
    await simulateWebSocketMessage(message)

    // Verify reactive state updated
    expect(maintenanceCounts.value.pending).toBe(3)
  })
})
```

---

## Performance Considerations

### Caching Strategy
```
┌─────────────────────────────────────────────────────┐
│  Redis Cache (TTL: 24 hours)                       │
│  Key: kpi:maintenance:{tenant_id}:{status}         │
│  Value: count (integer)                             │
│  Invalidation: On KPI event                         │
└─────────────────────────────────────────────────────┘
```

**Benefits:**
- Reduces database queries for count calculations
- Supports high-frequency KPI checks
- Automatic expiry prevents stale data

### Database Indexes
```sql
-- Ensure fast count queries
CREATE INDEX idx_work_orders_tenant_status
ON maintenance_management.work_orders(tenant_id, status);

CREATE INDEX idx_work_orders_created_at
ON maintenance_management.work_orders(created_at DESC);
```

### Event Processing
- **Async Processing**: Events processed in background workers
- **Batch Updates**: Group multiple count updates within 100ms window
- **Circuit Breaker**: Fallback to polling if event bus fails

---

## Rollout Strategy

### Development
1. Implement behind feature flag: `ENABLE_MAINTENANCE_KPI_TRACKING=false`
2. Deploy to dev environment
3. Run automated test suite
4. Manual QA testing

### Staging
1. Enable feature flag: `ENABLE_MAINTENANCE_KPI_TRACKING=true`
2. Monitor event processing logs
3. Verify KPI accuracy vs manual DB queries
4. Load testing with 50 concurrent requests

### Production
1. **Gradual Rollout:**
   - Week 1: Enable for 10% of tenants (canary)
   - Week 2: Enable for 50% of tenants
   - Week 3: Enable for 100% of tenants
2. **Monitoring:**
   - Track event processing latency
   - Monitor WebSocket connection health
   - Alert on KPI count mismatches

### Rollback Plan
If issues detected:
1. Disable feature flag immediately
2. Dashboard falls back to static counts (current behavior)
3. No data loss (events still logged)
4. Fix issues and re-deploy

---

## Future Enhancements

### V2 Features (Post-MVP)
1. **Historical Trends:**
   - Track maintenance request trends over time
   - Show month-over-month comparisons
   - Predict seasonal maintenance spikes

2. **Advanced Filtering:**
   - Filter by category, priority, property
   - Drill-down into specific maintenance types
   - Export filtered data as CSV/PDF

3. **Notifications:**
   - Push notifications when maintenance requests spike
   - Alert agency managers to emergency requests
   - SLA breach warnings (e.g., >24h response time)

4. **Predictive Analytics:**
   - ML model predicting maintenance likelihood
   - Proactive scheduling recommendations
   - Budget forecasting for maintenance costs

---

## Appendix

### Related Documents
- [WebSocket Consolidation Proposal](./websocket-consolidation-proposal.md)
- [WebSocket Consolidation Implementation Progress](../../../implementation/agency/dashboard/websocket-consolidation-progress.md)
- [Real-time KPIs Implementation Guide](../../../implementation/agency/dashboard/realtime-kpis-implementation-guide.md)

### Code References
- **Backend:**
  - Maintenance Routes: `internal/modules/maintenance/presentation/routes/maintenance_routes.go:122`
  - Work Order Domain: `internal/modules/maintenance/domain/work_order.go:12-79`
  - KPI Tracker Service: `internal/modules/reporting/application/services/kpi_tracker_service.go`
  - KPI Events: `internal/shared/domain/kpi_events.go:241-314`

- **Frontend:**
  - Dashboard KPI Composable: `frontend/maagi-ui/src/composables/useDashboardRealtimeKPIs.v2.ts:123-255`
  - WebSocket Service: `frontend/maagi-ui/src/services/websocket.service.ts`
  - Dashboard View: `frontend/maagi-ui/src/features/dashboard/views/DashboardView.vue:86-103`

### Glossary
- **KPI**: Key Performance Indicator - measurable metric for business success
- **Work Order**: Formal request for maintenance work to be performed
- **NATS**: Message broker used for event-driven architecture
- **JetStream**: NATS persistence layer for reliable event delivery
- **WebSocket**: Bidirectional communication protocol for real-time updates
- **Vue Reactivity**: Vue.js system for automatic UI updates when data changes
- **DDD**: Domain-Driven Design - software design approach focused on business domains

---

**Approval Required:** Backend Team Lead, Frontend Team Lead, Product Manager
**Estimated Total Effort:** 5 hours (1 developer)
**Target Completion:** Within 1 sprint
