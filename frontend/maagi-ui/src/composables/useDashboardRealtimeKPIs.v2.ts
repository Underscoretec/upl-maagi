/**
 * Dashboard KPI Real-Time Updates Composable (v2 - Consolidated)
 *
 * Provides real-time dashboard KPI updates using the unified WebSocket service.
 * This is a backward-compatible migration from the standalone WebSocket implementation.
 *
 * Features:
 * - Uses unified WebSocket service (single shared connection)
 * - Topic-based subscriptions for KPI events
 * - Reactive state for all dashboard metrics
 * - Automatic cleanup on component unmount
 *
 * Migration: Replaces useDashboardRealtimeKPIs.ts
 * Created: 2025-01-05
 * Part of WebSocket Consolidation Implementation
 */

import { ref, computed, onMounted, onUnmounted, type Ref } from 'vue'
import { getDefaultCurrency } from '@/utils/currency'
import {
  connect,
  disconnect,
  subscribe,
  getConnectionState,
  ConnectionState,
  type MessageHandler,
  type UnsubscribeFunction
} from '@/services/websocket.service'

// ===== KPI Event Interfaces =====

interface Money {
  amount: number
  currency: string
}

interface OwnerCountUpdate {
  tenant_id: string
  old_count: number
  new_count: number
  properties_count: number
  change_reason: string
  created_at: string
}

interface PropertyCountUpdate {
  tenant_id: string
  old_count: number
  new_count: number
  owner_id?: string
  change_reason: string
  created_at: string
}

interface RenterCountUpdate {
  tenant_id: string
  old_count: number
  new_count: number
  property_id?: string
  change_reason: string
  created_at: string
}

interface MaintenanceCountUpdate {
  tenant_id: string
  old_count: number
  new_count: number
  status: string  // "pending", "in_progress", "completed"
  change_reason: string
  created_at: string
}

interface RevenueUpdate {
  tenant_id: string
  old_revenue: Money
  new_revenue: Money
  month: string  // "2025-03"
  invoice_id?: string
  change_reason: string
  created_at: string
}

interface LeaseStatsUpdate {
  tenant_id: string
  total_leases: number
  active_leases: number
  draft_leases: number
  expiring_leases: number
  expired_leases: number
  terminated_leases: number
  total_monthly_rent: number
  average_rent: number
  occupancy_rate: number
  renewal_rate: number
  change_reason: string
  created_at: string
}

type KPIUpdate =
  | OwnerCountUpdate
  | PropertyCountUpdate
  | RenterCountUpdate
  | MaintenanceCountUpdate
  | RevenueUpdate
  | LeaseStatsUpdate

// ===== Reactive KPI State =====

// Shared state across all component instances
const ownerCount = ref<number>(0)
const propertyCount = ref<number>(0)
const renterCount = ref<number>(0)
const maintenanceCounts = ref<{
  submitted: number
  in_progress: number
  completed: number
}>({
  submitted: 0,
  in_progress: 0,
  completed: 0
})
const monthlyRevenue = ref<Money>({ amount: 0, currency: getDefaultCurrency() })

// Lease statistics state
const leaseStats = ref<{
  totalLeases: number
  activeLeases: number
  draftLeases: number
  expiringLeases: number
  expiredLeases: number
  terminatedLeases: number
  totalMonthlyRent: number
  averageRent: number
  occupancyRate: number
  renewalRate: number
}>({
  totalLeases: 0,
  activeLeases: 0,
  draftLeases: 0,
  expiringLeases: 0,
  expiredLeases: 0,
  terminatedLeases: 0,
  totalMonthlyRent: 0,
  averageRent: 0,
  occupancyRate: 0,
  renewalRate: 0
})

// Track active subscriptions for cleanup
const activeUnsubscribers: UnsubscribeFunction[] = []

/**
 * Composable for handling dashboard KPI real-time updates via unified WebSocket
 *
 * Listens to KPI topics:
 *   - "kpi.owner.count_changed"
 *   - "kpi.property.count_changed"
 *   - "kpi.renter.count_changed"
 *   - "kpi.maintenance.count_changed"
 *   - "kpi.revenue.changed"
 *
 * Provides reactive state for dashboard metrics
 *
 * Updated: 2025-01-05 (Migrated to unified WebSocket service)
 */
export function useDashboardRealtimeKPIs() {
  console.log('🎯 [DashboardRealtimeKPIs] COMPOSABLE CALLED - Function executing!')
  /**
   * Handle owner count updates
   */
  const handleOwnerCountUpdate: MessageHandler<OwnerCountUpdate> = (topic, data) => {
    console.log('[DashboardRealtimeKPIs] Owner count update:', data)
    console.log('[DashboardRealtimeKPIs] BEFORE update - ownerCount.value:', ownerCount.value)
    console.log('[DashboardRealtimeKPIs] Setting ownerCount to:', data.new_count)
    ownerCount.value = data.new_count
    console.log('[DashboardRealtimeKPIs] AFTER update - ownerCount.value:', ownerCount.value)
  }

  /**
   * Handle property count updates
   */
  const handlePropertyCountUpdate: MessageHandler<PropertyCountUpdate> = (topic, data) => {
    console.log('[DashboardRealtimeKPIs] Property count update:', data)
    propertyCount.value = data.new_count
  }

  /**
   * Handle renter count updates
   */
  const handleRenterCountUpdate: MessageHandler<RenterCountUpdate> = (topic, data) => {
    console.log('[DashboardRealtimeKPIs] Renter count update:', data)
    renterCount.value = data.new_count
  }

  /**
   * Handle maintenance count updates
   */
  const handleMaintenanceCountUpdate: MessageHandler<MaintenanceCountUpdate> = (topic, data) => {
    console.log('🔧 [DashboardRealtimeKPIs] Maintenance count update received:', {
      topic,
      status: data.status,
      old_count: data.old_count,
      new_count: data.new_count,
      change_reason: data.change_reason
    })

    // Update the specific status count
    const status = data.status as keyof typeof maintenanceCounts.value
    if (status in maintenanceCounts.value) {
      const oldValue = maintenanceCounts.value[status]
      maintenanceCounts.value[status] = data.new_count
      console.log(`✅ [DashboardRealtimeKPIs] Updated ${status}: ${oldValue} → ${data.new_count}`)
    } else {
      console.warn(`⚠️ [DashboardRealtimeKPIs] Unknown status: ${status}`)
    }

    console.log('📊 [DashboardRealtimeKPIs] Current maintenance counts:', {
      submitted: maintenanceCounts.value.submitted,
      in_progress: maintenanceCounts.value.in_progress,
      completed: maintenanceCounts.value.completed,
      total: maintenanceCounts.value.submitted + maintenanceCounts.value.in_progress
    })
  }

  /**
   * Handle revenue updates
   */
  const handleRevenueUpdate: MessageHandler<RevenueUpdate> = (topic, data) => {
    console.log('[DashboardRealtimeKPIs] Revenue update:', data)
    monthlyRevenue.value = data.new_revenue
  }

  /**
   * Handle lease stats updates
   */
  const handleLeaseStatsUpdate: MessageHandler<LeaseStatsUpdate> = (topic, data) => {
    console.log('📋 [DashboardRealtimeKPIs] Lease stats update:', data)
    leaseStats.value = {
      totalLeases: data.total_leases,
      activeLeases: data.active_leases,
      draftLeases: data.draft_leases,
      expiringLeases: data.expiring_leases,
      expiredLeases: data.expired_leases,
      terminatedLeases: data.terminated_leases,
      totalMonthlyRent: data.total_monthly_rent,
      averageRent: data.average_rent,
      occupancyRate: data.occupancy_rate,
      renewalRate: data.renewal_rate
    }
  }

  /**
   * Connect to WebSocket and subscribe to KPI topics
   */
  const connectAndSubscribe = () => {
    console.log('🔌 [DashboardRealtimeKPIs] Connecting to WebSocket and subscribing to KPI topics...')

    // Connect to WebSocket (idempotent - won't reconnect if already connected)
    connect({ debug: true, autoReconnect: true })

    // Subscribe to all KPI topics using wildcard pattern
    // This matches: kpi.owner.count_changed, kpi.property.count_changed, etc.
    const unsubscribe = subscribe('kpi.>', (topic, data) => {
      console.log('🔍 [DashboardRealtimeKPIs] Subscription callback received:', {
        topic,
        dataType: typeof data,
        dataKeys: data ? Object.keys(data) : 'null',
        hasNewCount: data && 'new_count' in data,
        hasPayload: data && 'payload' in data,
        rawData: data
      })

      // Extract payload if data is wrapped in event structure
      // Backend sends: { payload: { new_count, old_count, ... }, event_type, ... }
      const actualData = data && typeof data === 'object' && 'payload' in data
        ? data.payload
        : data

      console.log('📦 [DashboardRealtimeKPIs] Extracted payload:', actualData)

      // Route to specific handler based on topic
      switch (topic) {
        case 'kpi.owner.count_changed':
          console.log('👥 [DashboardRealtimeKPIs] Routing to owner count handler')
          handleOwnerCountUpdate(topic, actualData)
          break
        case 'kpi.property.count_changed':
          console.log('🏢 [DashboardRealtimeKPIs] Routing to property count handler')
          handlePropertyCountUpdate(topic, actualData)
          break
        case 'kpi.renter.count_changed':
          console.log('🏠 [DashboardRealtimeKPIs] Routing to renter count handler')
          handleRenterCountUpdate(topic, actualData)
          break
        case 'kpi.maintenance.count_changed':
          console.log('🔧 [DashboardRealtimeKPIs] Routing to maintenance count handler')
          handleMaintenanceCountUpdate(topic, actualData)
          break
        case 'kpi.revenue.changed':
          console.log('💰 [DashboardRealtimeKPIs] Routing to revenue handler')
          handleRevenueUpdate(topic, actualData)
          break
        case 'kpi.lease.stats_changed':
          console.log('📋 [DashboardRealtimeKPIs] Routing to lease stats handler')
          handleLeaseStatsUpdate(topic, actualData)
          break
        default:
          console.warn(`⚠️ [DashboardRealtimeKPIs] Unknown KPI topic: ${topic}`)
      }
    })

    activeUnsubscribers.push(unsubscribe)

    console.log('✅ [DashboardRealtimeKPIs] Subscribed to KPI topics (kpi.>)')
  }

  // Auto-connect on first use, but delay to ensure auth token is available
  // Use onMounted to ensure auth store is initialized
  onMounted(() => {
    console.log('[DashboardRealtimeKPIs] onMounted - Starting connection')
    connectAndSubscribe()
  })

  // Cleanup on component unmount
  onUnmounted(() => {
    // Unsubscribe from topics
    activeUnsubscribers.forEach(unsub => unsub())
    activeUnsubscribers.length = 0

    console.log('[DashboardRealtimeKPIs] Unsubscribed from KPI topics')

    // Note: We don't disconnect the WebSocket here because it's shared
    // The unified service maintains the connection for other features
  })

  // Computed connection state
  const connectionState = getConnectionState()
  const isConnected = computed(() => {
    const connected = connectionState.value === ConnectionState.CONNECTED
    console.log('[DashboardRealtimeKPIs] isConnected computed evaluated:', connected, 'connectionState:', connectionState.value)
    return connected
  })
  const reconnectAttempts = ref(0) // Kept for backward compatibility

  // Log connection status for debugging
  console.log('[DashboardRealtimeKPIs] Composable initialized:', {
    isConnected: isConnected.value,
    connectionState: connectionState.value,
    ownerCount: ownerCount.value,
    propertyCount: propertyCount.value
  })

  return {
    // Connection state
    isConnected,
    reconnectAttempts,

    // KPI state
    ownerCount,
    propertyCount,
    renterCount,
    maintenanceCounts,
    monthlyRevenue,
    leaseStats,

    // Methods (for backward compatibility)
    connect: connectAndSubscribe,
    disconnect: () => {
      // Just unsubscribe, don't actually disconnect
      activeUnsubscribers.forEach(unsub => unsub())
      activeUnsubscribers.length = 0
    },

    // Subscribe method for backward compatibility
    subscribe: (topic: string, handler: any) => subscribe(topic, handler)
  }
}
