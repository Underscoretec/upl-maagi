# Realtime Dashboard KPIs Proposal

**Status**: Draft
**Created**: 2025-11-03
**Author**: Claude Code
**Category**: Agency Portal Enhancement

## Executive Summary

Transform the Agency Dashboard from a static, request-response model to a dynamic, realtime system that leverages the existing WebSocket/SSE hub infrastructure. This enhancement will provide instant KPI updates when backend data changes, significantly improving user experience and operational awareness.

## Current State Analysis

### Dashboard Implementation (`DashboardView.vue`)

**Current KPIs Displayed:**
1. **Property Owners** (Priority KPI)
   - Count: `totalOwnersCount`
   - Source: `ownerStore.totalOwners`
   - Subtext: Properties managed count

2. **Total Properties**
   - Count: `totalPropertiesCount`
   - Source: Computed from `ownerStore.owners` and `propertyStore.totalProperties`

3. **Active Renters**
   - Count: `activeRentersCount`
   - Source: `leaseApi.getLeaseStatistics()`

4. **Maintenance Requests**
   - Count: `maintenanceRequestsCount`
   - Source: Placeholder (static value of 3)

5. **Monthly Revenue**
   - Amount: `monthlyRevenue`
   - Source: `financialApi.getInvoiceStatistics()`

**Current Data Flow:**
```
Component Mount → API Calls → Store Updates → Reactive Display
         ↓
   fetchDashboardStats()
         ↓
   Promise.all([leaseStats, invoiceStats])
```

**Problems:**
- ❌ Static data - requires manual refresh
- ❌ Stale information - user doesn't know when data changes
- ❌ No real-time awareness - missed critical events
- ❌ Poor UX - users must refresh page to see updates
- ❌ Inconsistent state - multiple users see different data

### Existing WebSocket Infrastructure

**Available Foundation (`useBulkImportRealtime.ts`):**
- ✅ Singleton WebSocket service with global connection
- ✅ Topic-based subscription model (NATS integration)
- ✅ Event normalization and message parsing
- ✅ Automatic reconnection with backoff (max 5 attempts)
- ✅ Connection state management (`isConnected`)
- ✅ Multi-listener support (job-specific + global)
- ✅ Already proven with bulk import notifications

**Current Topics:**
- `import.job.status_changed`
- `import.job.completed`
- `shared.bulk_import.status_changed` (legacy)

## Proposed Solution

### 1. Backend: KPI Event Publishing System

#### 1.1 New Domain Events

Create domain events for each KPI change:

```go
// internal/shared/domain/kpi_events.go
package domain

import "time"

// KPI Event Types
const (
    EventKPIOwnerCountChanged      = "kpi.owner.count_changed"
    EventKPIPropertyCountChanged   = "kpi.property.count_changed"
    EventKPIRenterCountChanged     = "kpi.renter.count_changed"
    EventKPIMaintenanceCountChanged = "kpi.maintenance.count_changed"
    EventKPIRevenueChanged         = "kpi.revenue.changed"
)

// OwnerCountChangedEvent represents a change in owner count
type OwnerCountChangedEvent struct {
    BaseEvent
    TenantID        ID     `json:"tenant_id"`
    OldCount        int    `json:"old_count"`
    NewCount        int    `json:"new_count"`
    PropertiesCount int    `json:"properties_count"`
    ChangeReason    string `json:"change_reason"` // "created", "deleted", "activated", "deactivated"
}

// PropertyCountChangedEvent represents a change in property count
type PropertyCountChangedEvent struct {
    BaseEvent
    TenantID     ID     `json:"tenant_id"`
    OldCount     int    `json:"old_count"`
    NewCount     int    `json:"new_count"`
    OwnerID      *ID    `json:"owner_id,omitempty"`
    ChangeReason string `json:"change_reason"` // "created", "deleted", "assigned", "unassigned"
}

// RenterCountChangedEvent represents a change in active renter count
type RenterCountChangedEvent struct {
    BaseEvent
    TenantID     ID     `json:"tenant_id"` // Organization tenant, not renter
    OldCount     int    `json:"old_count"`
    NewCount     int    `json:"new_count"`
    PropertyID   *ID    `json:"property_id,omitempty"`
    ChangeReason string `json:"change_reason"` // "lease_created", "lease_terminated", "lease_activated"
}

// MaintenanceCountChangedEvent represents a change in maintenance requests
type MaintenanceCountChangedEvent struct {
    BaseEvent
    TenantID     ID     `json:"tenant_id"`
    OldCount     int    `json:"old_count"`
    NewCount     int    `json:"new_count"`
    Status       string `json:"status"` // "pending", "in_progress", "completed"
    ChangeReason string `json:"change_reason"` // "created", "status_changed", "completed"
}

// RevenueChangedEvent represents a change in monthly revenue
type RevenueChangedEvent struct {
    BaseEvent
    TenantID       ID      `json:"tenant_id"`
    OldRevenue     Money   `json:"old_revenue"`
    NewRevenue     Money   `json:"new_revenue"`
    Month          string  `json:"month"` // "2025-11"
    ChangeReason   string  `json:"change_reason"` // "invoice_created", "payment_received", "invoice_cancelled"
    InvoiceID      *ID     `json:"invoice_id,omitempty"`
}
```

#### 1.2 KPI Change Detection Service

```go
// internal/modules/reporting/application/services/kpi_tracker_service.go
package services

type KPITrackerService struct {
    db            *gorm.DB
    eventBus      events.EventBus
    cache         cache.Cache
    logger        domain.Logger
}

// TrackOwnerCount monitors owner count changes
func (s *KPITrackerService) TrackOwnerCount(ctx context.Context, tenantID domain.ID, changeReason string) error {
    // Get cached count
    oldCount := s.cache.GetInt(ctx, fmt.Sprintf("kpi:owners:%s", tenantID))

    // Query current count
    var newCount int64
    err := s.db.Model(&ownerDomain.Owner{}).
        Where("tenant_id = ? AND deleted_at IS NULL", tenantID).
        Count(&newCount).Error
    if err != nil {
        return err
    }

    // Get properties count
    var propertiesCount int64
    s.db.Model(&propertyDomain.Property{}).
        Joins("JOIN user_management.owners ON properties.owner_id = owners.id").
        Where("owners.tenant_id = ?", tenantID).
        Count(&propertiesCount)

    // Publish event if changed
    if int(newCount) != oldCount {
        event := domain.OwnerCountChangedEvent{
            TenantID:        tenantID,
            OldCount:        oldCount,
            NewCount:        int(newCount),
            PropertiesCount: int(propertiesCount),
            ChangeReason:    changeReason,
        }

        s.eventBus.Publish(ctx, domain.EventKPIOwnerCountChanged, event)
        s.cache.Set(ctx, fmt.Sprintf("kpi:owners:%s", tenantID), int(newCount), 0)
    }

    return nil
}

// Similar methods for TrackPropertyCount, TrackRenterCount, TrackMaintenanceCount, TrackRevenue
```

#### 1.3 Integration Points

**Owner Module:**
```go
// After owner creation/deletion/update
func (s *OwnerService) CreateOwner(ctx context.Context, cmd CreateOwnerCommand) (*Owner, error) {
    owner, err := s.repo.Create(ctx, owner)
    if err != nil {
        return nil, err
    }

    // Track KPI change
    go s.kpiTracker.TrackOwnerCount(context.Background(), owner.TenantID, "created")

    return owner, nil
}
```

**Property Module:**
```go
// After property creation/deletion/assignment
func (s *PropertyService) CreateProperty(ctx context.Context, cmd CreatePropertyCommand) (*Property, error) {
    property, err := s.repo.Create(ctx, property)
    if err != nil {
        return nil, err
    }

    // Track KPI changes
    go s.kpiTracker.TrackPropertyCount(context.Background(), property.TenantID, "created")

    return property, nil
}
```

**Lease Module:**
```go
// After lease creation/status change
func (s *LeaseService) CreateLease(ctx context.Context, cmd CreateLeaseCommand) (*Lease, error) {
    lease, err := s.repo.Create(ctx, lease)
    if err != nil {
        return nil, err
    }

    // Track renter count (active renters via leases)
    go s.kpiTracker.TrackRenterCount(context.Background(), lease.TenantID, "lease_created")

    return lease, nil
}
```

**Financial Module:**
```go
// After invoice creation/payment
func (s *InvoiceService) CreateInvoice(ctx context.Context, cmd CreateInvoiceCommand) (*Invoice, error) {
    invoice, err := s.repo.Create(ctx, invoice)
    if err != nil {
        return nil, err
    }

    // Track revenue
    go s.kpiTracker.TrackRevenue(context.Background(), invoice.TenantID, "invoice_created", invoice.ID)

    return invoice, nil
}
```

#### 1.4 NATS Topic Configuration

Add new topics to the realtime hub:

```go
// internal/modules/realtime/hub/topics.go
const (
    // KPI Topics
    TopicKPIOwnerCount      = "kpi.owner.count_changed"
    TopicKPIPropertyCount   = "kpi.property.count_changed"
    TopicKPIRenterCount     = "kpi.renter.count_changed"
    TopicKPIMaintenance     = "kpi.maintenance.count_changed"
    TopicKPIRevenue         = "kpi.revenue.changed"

    // Wildcard for all KPI events
    TopicKPIAll            = "kpi.>"
)
```

### 2. Frontend: Realtime Dashboard Updates

#### 2.1 New Composable: `useDashboardRealtime`

```typescript
// frontend/maagi-ui/src/composables/useDashboardRealtime.ts
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useAuthStore } from '@/stores/auth'

interface KPIUpdateEvent {
  kpi_type: 'owner' | 'property' | 'renter' | 'maintenance' | 'revenue'
  tenant_id: string  // Organization tenant ID, not renter
  old_count?: number
  new_count?: number
  old_revenue?: { amount: number; currency: string }
  new_revenue?: { amount: number; currency: string }
  properties_count?: number
  change_reason: string
  timestamp: number
}

interface WebSocketMessage {
  id: string
  type: 'event'
  topic: string
  timestamp: number
  data: KPIUpdateEvent
  metadata: {
    source: string
    priority: string
  }
}

// Singleton WebSocket connection
let ws: WebSocket | null = null
let isConnected = ref(false)
let reconnectAttempts = ref(0)
const maxReconnectAttempts = 5
const reconnectDelay = 3000

// KPI state
const kpiState = ref({
  ownerCount: 0,
  propertyCount: 0,
  renterCount: 0,
  maintenanceCount: 0,
  monthlyRevenue: 0
})

// Listeners for KPI changes
const listeners = new Map<string, Set<(update: KPIUpdateEvent) => void>>()

/**
 * Composable for realtime dashboard KPI updates via WebSocket
 */
export function useDashboardRealtime() {
  const authStore = useAuthStore()

  /**
   * Subscribe to KPI topics after WebSocket connection
   */
  const subscribeToKPITopics = () => {
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      console.warn('[DashboardRealtime] Cannot subscribe - WebSocket not open')
      return
    }

    const topics = [
      'kpi.>',  // Subscribe to all KPI events using wildcard
    ]

    topics.forEach(topic => {
      const subscribeMessage = {
        type: 'subscribe',
        topic: topic
      }

      ws.send(JSON.stringify(subscribeMessage))
      console.log(`[DashboardRealtime] ✅ Subscribed to topic: ${topic}`)
    })
  }

  /**
   * Connect to WebSocket server
   */
  const connect = () => {
    const token = authStore.token
    if (!token) {
      console.warn('[DashboardRealtime] No auth token available')
      return
    }

    const isDevelopment = import.meta.env.DEV
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'

    let wsUrl: string
    if (isDevelopment) {
      wsUrl = `ws://localhost:8080/ws?token=${encodeURIComponent(token)}`
    } else {
      wsUrl = `${protocol}//${window.location.host}/ws?token=${encodeURIComponent(token)}`
    }

    console.log('[DashboardRealtime] Connecting to WebSocket')

    if (ws) {
      console.log('[DashboardRealtime] WebSocket already connected')
      return
    }

    try {
      ws = new WebSocket(wsUrl)

      ws.onopen = () => {
        console.log('✅ [DashboardRealtime] WebSocket connected')
        isConnected.value = true
        reconnectAttempts.value = 0
        subscribeToKPITopics()
      }

      ws.onmessage = (event) => {
        try {
          const message: WebSocketMessage = JSON.parse(event.data)

          // Filter for KPI events
          if (message.type === 'event' && message.topic.startsWith('kpi.')) {
            console.log('✅ [DashboardRealtime] Received KPI update:', message)
            handleKPIUpdate(message.data)
          }
        } catch (error) {
          console.error('[DashboardRealtime] Error parsing message:', error)
        }
      }

      ws.onerror = (error) => {
        console.error('❌ [DashboardRealtime] WebSocket error:', error)
      }

      ws.onclose = (event) => {
        console.log('⚠️  [DashboardRealtime] WebSocket disconnected')
        isConnected.value = false
        ws = null

        // Attempt to reconnect
        if (reconnectAttempts.value < maxReconnectAttempts) {
          reconnectAttempts.value++
          console.log(`[DashboardRealtime] Reconnecting... (${reconnectAttempts.value}/${maxReconnectAttempts})`)
          setTimeout(connect, reconnectDelay)
        }
      }
    } catch (error) {
      console.error('[DashboardRealtime] Failed to create WebSocket:', error)
    }
  }

  /**
   * Disconnect from WebSocket server
   */
  const disconnect = () => {
    if (ws) {
      ws.close()
      ws = null
    }
    isConnected.value = false
  }

  /**
   * Handle incoming KPI update
   */
  const handleKPIUpdate = (update: KPIUpdateEvent) => {
    console.log('[DashboardRealtime] Processing KPI update:', update)

    // Update state based on KPI type
    switch (update.kpi_type) {
      case 'owner':
        if (update.new_count !== undefined) {
          kpiState.value.ownerCount = update.new_count
          if (update.properties_count !== undefined) {
            kpiState.value.propertyCount = update.properties_count
          }
        }
        break

      case 'property':
        if (update.new_count !== undefined) {
          kpiState.value.propertyCount = update.new_count
        }
        break

      case 'renter':
        if (update.new_count !== undefined) {
          kpiState.value.renterCount = update.new_count
        }
        break

      case 'maintenance':
        if (update.new_count !== undefined) {
          kpiState.value.maintenanceCount = update.new_count
        }
        break

      case 'revenue':
        if (update.new_revenue) {
          kpiState.value.monthlyRevenue = update.new_revenue.amount
        }
        break
    }

    // Notify listeners
    const kpiListeners = listeners.get(update.kpi_type)
    if (kpiListeners) {
      kpiListeners.forEach(callback => {
        try {
          callback(update)
        } catch (error) {
          console.error('[DashboardRealtime] Error in listener callback:', error)
        }
      })
    }

    // Notify global listeners
    const globalListeners = listeners.get('*')
    if (globalListeners) {
      globalListeners.forEach(callback => {
        try {
          callback(update)
        } catch (error) {
          console.error('[DashboardRealtime] Error in global listener:', error)
        }
      })
    }
  }

  /**
   * Subscribe to KPI updates
   * @param kpiType - KPI type to listen for, or '*' for all
   * @param callback - Function to call when updates are received
   * @returns Unsubscribe function
   */
  const subscribe = (kpiType: string, callback: (update: KPIUpdateEvent) => void) => {
    if (!listeners.has(kpiType)) {
      listeners.set(kpiType, new Set())
    }
    listeners.get(kpiType)!.add(callback)

    return () => {
      const callbacks = listeners.get(kpiType)
      if (callbacks) {
        callbacks.delete(callback)
        if (callbacks.size === 0) {
          listeners.delete(kpiType)
        }
      }
    }
  }

  return {
    // Connection state
    isConnected,
    reconnectAttempts,

    // Methods
    connect,
    disconnect,
    subscribe,

    // Reactive KPI state
    kpiState
  }
}

export type { KPIUpdateEvent, WebSocketMessage }
```

#### 2.2 Enhanced Dashboard Component

```vue
<!-- DashboardView.vue - Enhanced with realtime updates -->
<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted, watch } from 'vue'
import { useDashboardRealtime } from '@/composables/useDashboardRealtime'
import { useToast } from '@/composables/useToast'
import type { KPIUpdateEvent } from '@/composables/useDashboardRealtime'

// ... existing imports

const toast = useToast()
const { connect, subscribe, isConnected, kpiState } = useDashboardRealtime()

// Reactive KPI values from WebSocket
const realtimeOwnerCount = computed(() => kpiState.value.ownerCount)
const realtimePropertyCount = computed(() => kpiState.value.propertyCount)
const realtimeRenterCount = computed(() => kpiState.value.renterCount)
const realtimeMaintenanceCount = computed(() => kpiState.value.maintenanceCount)
const realtimeRevenue = computed(() => kpiState.value.monthlyRevenue)

// Use realtime data if available, fallback to API data
const displayOwnerCount = computed(() =>
  realtimeOwnerCount.value || totalOwnersCount.value
)

const displayPropertyCount = computed(() =>
  realtimePropertyCount.value || totalPropertiesCount.value
)

const displayRenterCount = computed(() =>
  realtimeRenterCount.value || activeRentersCount.value
)

const displayMaintenanceCount = computed(() =>
  realtimeMaintenanceCount.value || maintenanceRequestsCount.value
)

const displayRevenue = computed(() =>
  realtimeRevenue.value || monthlyRevenue.value
)

// Connection indicator
const showRealtimeIndicator = ref(false)

// Handle KPI updates
const handleKPIUpdate = (update: KPIUpdateEvent) => {
  // Show brief indicator that data was updated
  showRealtimeIndicator.value = true
  setTimeout(() => {
    showRealtimeIndicator.value = false
  }, 2000)

  // Optional: Show toast notification for significant changes
  if (update.kpi_type === 'owner' && update.change_reason === 'created') {
    toast.success('New property owner added', 'Dashboard Updated')
  }
}

// Initialize realtime connection
onMounted(async () => {
  // ... existing dashboard initialization

  // Connect to WebSocket after auth is ready
  if (authStore.token) {
    connect()

    // Subscribe to all KPI updates
    const unsubscribe = subscribe('*', handleKPIUpdate)

    // Cleanup on unmount
    onUnmounted(() => {
      unsubscribe()
    })
  }

  // Watch for connection status changes
  watch(isConnected, (connected) => {
    if (connected) {
      console.log('✅ Dashboard realtime updates connected')
    } else {
      console.warn('⚠️  Dashboard realtime updates disconnected')
    }
  })
})
</script>

<template>
  <div class="p-6">
    <!-- Connection Status Indicator -->
    <div
      v-if="isConnected"
      class="mb-4 flex items-center text-sm text-success-600"
    >
      <div class="h-2 w-2 rounded-full bg-success-600 mr-2 animate-pulse"></div>
      <span>Live updates enabled</span>
      <span
        v-if="showRealtimeIndicator"
        class="ml-2 text-xs text-gray-500 animate-pulse"
      >
        (updating...)
      </span>
    </div>

    <!-- Stats Cards - using computed realtime values -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <!-- Property Owners -->
      <div class="card p-6 ring-2 ring-primary-500 transition-all duration-300">
        <!-- ... icon and labels ... -->
        <p class="text-3xl font-bold text-gray-900 mt-1 transition-all duration-300">
          {{ displayOwnerCount }}
        </p>
        <!-- ... -->
      </div>

      <!-- Total Properties -->
      <div class="card p-6 transition-all duration-300">
        <!-- ... -->
        <p class="text-3xl font-bold text-gray-900 mt-1 transition-all duration-300">
          {{ displayPropertyCount }}
        </p>
        <!-- ... -->
      </div>

      <!-- Active Renters -->
      <div class="card p-6 transition-all duration-300">
        <!-- ... -->
        <p class="text-3xl font-bold text-gray-900 mt-1 transition-all duration-300">
          {{ displayRenterCount }}
        </p>
        <!-- ... -->
      </div>

      <!-- Maintenance Requests -->
      <div class="card p-6 transition-all duration-300">
        <!-- ... -->
        <p class="text-3xl font-bold text-gray-900 mt-1 transition-all duration-300">
          {{ displayMaintenanceCount }}
        </p>
        <!-- ... -->
      </div>

      <!-- Monthly Revenue -->
      <div class="card p-6 lg:col-span-2 transition-all duration-300">
        <!-- ... -->
        <p class="text-3xl font-bold text-gray-900 mt-1 transition-all duration-300">
          {{ formatCurrency(displayRevenue) }}
        </p>
        <!-- ... -->
      </div>
    </div>

    <!-- ... rest of dashboard ... -->
  </div>
</template>

<style scoped>
/* Add smooth transition animations for value changes */
.transition-all {
  transition-property: all;
  transition-timing-function: cubic-bezier(0.4, 0, 0.2, 1);
  transition-duration: 300ms;
}

/* Pulse animation for updated values */
@keyframes value-pulse {
  0%, 100% {
    opacity: 1;
    transform: scale(1);
  }
  50% {
    opacity: 0.9;
    transform: scale(1.05);
  }
}

.value-updated {
  animation: value-pulse 0.5s ease-in-out;
}
</style>
```

### 3. Advanced Features

#### 3.1 Visual Change Indicators

Add visual feedback when KPIs change:

```typescript
// Track which KPIs recently changed
const recentlyUpdated = ref<Set<string>>(new Set())

const handleKPIUpdate = (update: KPIUpdateEvent) => {
  const kpiId = update.kpi_type
  recentlyUpdated.value.add(kpiId)

  // Remove indicator after 3 seconds
  setTimeout(() => {
    recentlyUpdated.value.delete(kpiId)
  }, 3000)
}
```

```vue
<div
  class="card p-6 transition-all duration-300"
  :class="{ 'ring-2 ring-blue-500': recentlyUpdated.has('owner') }"
>
  <!-- Owner KPI -->
</div>
```

#### 3.2 Trend Indicators

Show trend arrows based on change direction:

```typescript
const kpiTrends = ref<Map<string, 'up' | 'down' | 'neutral'>>(new Map())

const handleKPIUpdate = (update: KPIUpdateEvent) => {
  if (update.old_count !== undefined && update.new_count !== undefined) {
    const trend = update.new_count > update.old_count ? 'up' :
                  update.new_count < update.old_count ? 'down' : 'neutral'
    kpiTrends.value.set(update.kpi_type, trend)
  }
}
```

```vue
<div v-if="kpiTrends.get('owner')" class="flex items-center text-sm mt-1">
  <ArrowUpIcon v-if="kpiTrends.get('owner') === 'up'" class="h-4 w-4 text-success-600" />
  <ArrowDownIcon v-if="kpiTrends.get('owner') === 'down'" class="h-4 w-4 text-error-600" />
  <span class="ml-1 text-gray-500">Updated just now</span>
</div>
```

#### 3.3 Change History Sidebar

Optional panel showing recent KPI changes:

```typescript
interface KPIChange {
  id: string
  kpiType: string
  oldValue: number
  newValue: number
  timestamp: Date
  changeReason: string
}

const recentChanges = ref<KPIChange[]>([])

const handleKPIUpdate = (update: KPIUpdateEvent) => {
  recentChanges.value.unshift({
    id: crypto.randomUUID(),
    kpiType: update.kpi_type,
    oldValue: update.old_count || 0,
    newValue: update.new_count || 0,
    timestamp: new Date(),
    changeReason: update.change_reason
  })

  // Keep only last 50 changes
  if (recentChanges.value.length > 50) {
    recentChanges.value = recentChanges.value.slice(0, 50)
  }
}
```

## Implementation Phases

### Phase 1: Foundation (Week 1-2)
- [ ] Backend: Create KPI domain events
- [ ] Backend: Implement `KPITrackerService`
- [ ] Backend: Add NATS topic configuration
- [ ] Frontend: Create `useDashboardRealtime` composable
- [ ] Frontend: Basic WebSocket connection

### Phase 2: Core KPIs (Week 3-4)
- [ ] Integrate Owner count tracking
- [ ] Integrate Property count tracking
- [ ] Integrate Renter count tracking
- [ ] Frontend: Display realtime owner/property/renter counts
- [ ] Testing: Unit tests for event publishing

### Phase 3: Financial KPIs (Week 5)
- [ ] Integrate Revenue tracking
- [ ] Integrate Maintenance request tracking
- [ ] Frontend: Display realtime revenue and maintenance counts
- [ ] Testing: Integration tests for financial events

### Phase 4: Enhanced UX (Week 6-7)
- [ ] Visual change indicators
- [ ] Trend arrows and animations
- [ ] Connection status indicator
- [ ] Optional: Change history sidebar
- [ ] Testing: E2E tests for realtime updates

### Phase 5: Performance & Polish (Week 8)
- [ ] Add caching layer for KPI values
- [ ] Optimize event publishing (debouncing, batching)
- [ ] Connection recovery and error handling
- [ ] Performance testing under load
- [ ] Documentation and user guide

## Technical Considerations

### Performance
- **Event Frequency**: Implement debouncing for high-frequency updates (e.g., 1 update per KPI per 5 seconds)
- **Caching**: Use Redis to cache current KPI values to reduce database queries
- **Batching**: Batch multiple KPI changes in a single WebSocket message
- **Message Size**: Keep messages under 1KB for optimal performance

### Reliability
- **Connection Recovery**: Automatic reconnection with exponential backoff (already implemented)
- **State Synchronization**: Fetch latest KPI values on reconnection
- **Fallback**: Display API data if WebSocket is unavailable
- **Message Ordering**: Use timestamps to handle out-of-order messages

### Security
- **Authorization**: Ensure users only receive KPIs for their tenant
- **Token Refresh**: Handle JWT expiration gracefully
- **Rate Limiting**: Prevent WebSocket abuse with connection limits

### Scalability
- **Horizontal Scaling**: NATS JetStream supports clustering
- **Load Distribution**: Use NATS queue groups for load balancing
- **Message Persistence**: NATS JetStream provides message durability

## Success Metrics

1. **Realtime Accuracy**: KPIs update within 2 seconds of backend change
2. **Connection Stability**: >99% WebSocket uptime
3. **User Engagement**: Reduced manual page refreshes by 80%
4. **Performance**: <50ms latency for WebSocket messages
5. **Reliability**: <1% message loss rate

## Risks & Mitigation

| Risk | Impact | Mitigation |
|------|--------|------------|
| WebSocket connection failures | High | Automatic reconnection, fallback to polling |
| High event frequency overwhelming clients | Medium | Server-side debouncing, client-side throttling |
| Stale data after reconnection | Medium | Sync state on reconnect, timestamp validation |
| Increased backend load | Medium | Caching layer, efficient queries |
| Browser compatibility issues | Low | Use established WebSocket library, progressive enhancement |

## Alternative Approaches Considered

> **Note**: A comprehensive technical assessment comparing SSE vs WebSocket has been completed.
> See **[SSE vs WebSocket Technical Assessment](./sse-vs-websocket-kpi-assessment.md)** for detailed analysis, benchmarks, and recommendations.

### 1. Server-Sent Events (SSE)
**Pros**:
- Simpler HTTP-based protocol
- Built-in automatic reconnection
- Better compatibility through proxies/firewalls
- Native EventSource API in browsers
- Perfect for unidirectional server→client updates
- Lower implementation complexity

**Cons**:
- Unidirectional only (server to client)
- Subscription management requires separate HTTP requests
- Less efficient for high-frequency bidirectional communication

**Decision**: **WebSocket chosen for architectural consistency**

**Rationale**: While SSE would be technically simpler and perfectly suited for KPI updates (which are purely server→client), we chose WebSocket because:
1. **Existing Infrastructure**: The system already has a proven WebSocket implementation (`useBulkImportRealtime.ts`) with singleton pattern, reconnection logic, and topic subscriptions
2. **NATS Integration**: The realtime hub already integrates with NATS JetStream over WebSocket
3. **Unified Pattern**: Developers are familiar with the WebSocket pattern from bulk import
4. **Operational Simplicity**: Maintaining one realtime transport layer instead of two
5. **Future Flexibility**: Can add bidirectional features later (e.g., user actions, live collaboration) without architecture changes

**Note**: For a greenfield project or if starting fresh, SSE would be the recommended choice for dashboard KPIs.

### 2. Polling with Short Intervals
**Pros**: Simple, widely compatible
**Cons**: Inefficient, increased server load, higher latency
**Decision**: Rejected due to poor UX and scalability

### 3. GraphQL Subscriptions
**Pros**: Type-safe, integrated with GraphQL
**Cons**: Additional infrastructure, complexity
**Decision**: Deferred to future consideration

## Conclusion

This proposal leverages the existing WebSocket infrastructure (proven with bulk import notifications) to transform the Agency Dashboard into a dynamic, realtime system. The phased implementation approach allows for incremental delivery and testing, while the technical design ensures scalability, reliability, and excellent user experience.

**Next Steps:**
1. Review and approve proposal
2. Create technical tickets for Phase 1
3. Schedule kickoff meeting with stakeholders
4. Begin implementation

---

**References:**
- Existing WebSocket implementation: `frontend/maagi-ui/src/composables/useBulkImportRealtime.ts`
- Current dashboard: `frontend/maagi-ui/src/features/dashboard/views/DashboardView.vue`
- Realtime hub backend: `internal/modules/realtime/hub/websocket_hub.go`
- NATS JetStream docs: https://docs.nats.io/nats-concepts/jetstream
