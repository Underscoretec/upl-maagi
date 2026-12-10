/**
 * Unit Tests for useDashboardRealtimeKPIs Composable
 * Tests real-time KPI updates via WebSocket
 *
 * Created: 2025-11-03
 */

import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import type {
  OwnerCountUpdate,
  PropertyCountUpdate,
  RenterCountUpdate,
  MaintenanceCountUpdate,
  RevenueUpdate
} from '../useDashboardRealtimeKPIs'

// Re-imported fresh for every test: the composable keeps module-level singleton state
let useDashboardRealtimeKPIs: typeof import('../useDashboardRealtimeKPIs').useDashboardRealtimeKPIs

// Store reference to current mock WebSocket instance
let currentMockWs: MockWebSocket | null = null

// Mock WebSocket
class MockWebSocket {
  static OPEN = 1
  static CONNECTING = 0
  static CLOSING = 2
  static CLOSED = 3

  readyState: number = MockWebSocket.CONNECTING
  url: string
  onopen: ((event: Event) => void) | null = null
  onmessage: ((event: MessageEvent) => void) | null = null
  onerror: ((event: Event) => void) | null = null
  onclose: ((event: CloseEvent) => void) | null = null

  constructor(url: string) {
    this.url = url
    currentMockWs = this // Store reference for testing

    // Simulate async connection
    setTimeout(() => {
      this.readyState = MockWebSocket.OPEN
      if (this.onopen) {
        this.onopen(new Event('open'))
      }
    }, 10)
  }

  send(data: string) {
    // Mock send - no-op in tests
  }

  close() {
    this.readyState = MockWebSocket.CLOSED
    if (this.onclose) {
      this.onclose(new CloseEvent('close', { code: 1000, wasClean: true }))
    }
  }

  // Test helper: simulate receiving a message
  simulateMessage(data: any) {
    if (this.onmessage) {
      this.onmessage(new MessageEvent('message', { data: JSON.stringify(data) }))
    }
  }
}

// Mock auth store
vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({
    token: 'mock-token-12345'
  })
}))

// Mock global WebSocket
global.WebSocket = MockWebSocket as any

describe('useDashboardRealtimeKPIs', () => {
  beforeEach(async () => {
    vi.clearAllMocks()
    currentMockWs = null

    // Reset the module to clear singleton state between tests
    vi.resetModules()
    ;({ useDashboardRealtimeKPIs } = await import('../useDashboardRealtimeKPIs'))
  })

  afterEach(() => {
    vi.restoreAllMocks()
    if (currentMockWs) {
      currentMockWs.close()
    }
  })

  describe('Initialization', () => {
    it('should initialize with default KPI state', () => {
      const {
        ownerCount,
        propertyCount,
        renterCount,
        maintenanceCounts,
        monthlyRevenue,
        isConnected
      } = useDashboardRealtimeKPIs()

      expect(ownerCount.value).toBe(0)
      expect(propertyCount.value).toBe(0)
      expect(renterCount.value).toBe(0)
      expect(maintenanceCounts.value).toEqual({
        submitted: 0,
        in_progress: 0,
        completed: 0
      })
      expect(monthlyRevenue.value).toEqual({ amount: 0, currency: 'XOF' })
      expect(isConnected.value).toBe(false)
    })

    it('should provide connection methods', () => {
      const { connect, disconnect, subscribe } = useDashboardRealtimeKPIs()

      expect(typeof connect).toBe('function')
      expect(typeof disconnect).toBe('function')
      expect(typeof subscribe).toBe('function')
    })
  })

  describe('Owner Count Updates', () => {
    it('should update owner count when event received', async () => {
      const { ownerCount } = useDashboardRealtimeKPIs()

      await vi.waitFor(() => {
        expect(currentMockWs).not.toBeNull()
        expect(currentMockWs?.readyState).toBe(MockWebSocket.OPEN)
      })

      const ownerUpdate: OwnerCountUpdate = {
        tenant_id: '550e8400-e29b-41d4-a716-446655440001',
        old_count: 5,
        new_count: 6,
        properties_count: 15,
        change_reason: 'created',
        created_at: new Date().toISOString()
      }

      currentMockWs!.simulateMessage({
        id: 'event-123',
        type: 'event',
        topic: 'kpi.owner.count_changed',
        timestamp: Date.now(),
        data: ownerUpdate,
        metadata: { source: 'kpi-tracker', priority: 'normal' }
      })

      await vi.waitFor(() => {
        expect(ownerCount.value).toBe(6)
      })
    })

    it('should notify listeners on owner count change', async () => {
      const { subscribe } = useDashboardRealtimeKPIs()
      const mockCallback = vi.fn()

      const unsubscribe = subscribe('owner_count', mockCallback)

      await vi.waitFor(() => {
        expect(currentMockWs!.readyState).toBe(MockWebSocket.OPEN)
      })

      const ownerUpdate: OwnerCountUpdate = {
        tenant_id: '550e8400-e29b-41d4-a716-446655440001',
        old_count: 5,
        new_count: 6,
        properties_count: 15,
        change_reason: 'created',
        created_at: new Date().toISOString()
      }

      currentMockWs!.simulateMessage({
        id: 'event-123',
        type: 'event',
        topic: 'kpi.owner.count_changed',
        timestamp: Date.now(),
        data: ownerUpdate,
        metadata: { source: 'kpi-tracker', priority: 'normal' }
      })

      await vi.waitFor(() => {
        expect(mockCallback).toHaveBeenCalledWith(ownerUpdate)
      })

      unsubscribe()
    })
  })

  describe('Property Count Updates', () => {
    it('should update property count when event received', async () => {
      const { propertyCount } = useDashboardRealtimeKPIs()

      await vi.waitFor(() => {
        expect(currentMockWs!.readyState).toBe(MockWebSocket.OPEN)
      })

      const propertyUpdate: PropertyCountUpdate = {
        tenant_id: '550e8400-e29b-41d4-a716-446655440001',
        old_count: 10,
        new_count: 11,
        change_reason: 'created',
        created_at: new Date().toISOString()
      }

      currentMockWs!.simulateMessage({
        id: 'event-124',
        type: 'event',
        topic: 'kpi.property.count_changed',
        timestamp: Date.now(),
        data: propertyUpdate,
        metadata: { source: 'kpi-tracker', priority: 'normal' }
      })

      await vi.waitFor(() => {
        expect(propertyCount.value).toBe(11)
      })
    })
  })

  describe('Renter Count Updates', () => {
    it('should update renter count when event received', async () => {
      const { renterCount } = useDashboardRealtimeKPIs()

      await vi.waitFor(() => {
        expect(currentMockWs!.readyState).toBe(MockWebSocket.OPEN)
      })

      const renterUpdate: RenterCountUpdate = {
        tenant_id: '550e8400-e29b-41d4-a716-446655440001',
        old_count: 8,
        new_count: 9,
        change_reason: 'lease_activated',
        created_at: new Date().toISOString()
      }

      currentMockWs!.simulateMessage({
        id: 'event-125',
        type: 'event',
        topic: 'kpi.renter.count_changed',
        timestamp: Date.now(),
        data: renterUpdate,
        metadata: { source: 'kpi-tracker', priority: 'normal' }
      })

      await vi.waitFor(() => {
        expect(renterCount.value).toBe(9)
      })
    })
  })

  describe('Maintenance Count Updates', () => {
    it('should update maintenance submitted count', async () => {
      const { maintenanceCounts } = useDashboardRealtimeKPIs()

      await vi.waitFor(() => {
        expect(currentMockWs!.readyState).toBe(MockWebSocket.OPEN)
      })

      const maintenanceUpdate: MaintenanceCountUpdate = {
        tenant_id: '550e8400-e29b-41d4-a716-446655440001',
        old_count: 3,
        new_count: 4,
        status: 'submitted',
        change_reason: 'work_order_created',
        created_at: new Date().toISOString()
      }

      currentMockWs!.simulateMessage({
        id: 'event-126',
        type: 'event',
        topic: 'kpi.maintenance.count_changed',
        timestamp: Date.now(),
        data: maintenanceUpdate,
        metadata: { source: 'kpi-tracker', priority: 'normal' }
      })

      await vi.waitFor(() => {
        expect(maintenanceCounts.value.submitted).toBe(4)
      })
    })

    it('should update maintenance in_progress count', async () => {
      const { maintenanceCounts } = useDashboardRealtimeKPIs()

      await vi.waitFor(() => {
        expect(currentMockWs!.readyState).toBe(MockWebSocket.OPEN)
      })

      const maintenanceUpdate: MaintenanceCountUpdate = {
        tenant_id: '550e8400-e29b-41d4-a716-446655440001',
        old_count: 2,
        new_count: 3,
        status: 'in_progress',
        change_reason: 'work_order_started',
        created_at: new Date().toISOString()
      }

      currentMockWs!.simulateMessage({
        id: 'event-127',
        type: 'event',
        topic: 'kpi.maintenance.count_changed',
        timestamp: Date.now(),
        data: maintenanceUpdate,
        metadata: { source: 'kpi-tracker', priority: 'normal' }
      })

      await vi.waitFor(() => {
        expect(maintenanceCounts.value.in_progress).toBe(3)
      })
    })

    it('should update maintenance completed count', async () => {
      const { maintenanceCounts } = useDashboardRealtimeKPIs()

      await vi.waitFor(() => {
        expect(currentMockWs!.readyState).toBe(MockWebSocket.OPEN)
      })

      const maintenanceUpdate: MaintenanceCountUpdate = {
        tenant_id: '550e8400-e29b-41d4-a716-446655440001',
        old_count: 10,
        new_count: 11,
        status: 'completed',
        change_reason: 'work_order_completed',
        created_at: new Date().toISOString()
      }

      currentMockWs!.simulateMessage({
        id: 'event-128',
        type: 'event',
        topic: 'kpi.maintenance.count_changed',
        timestamp: Date.now(),
        data: maintenanceUpdate,
        metadata: { source: 'kpi-tracker', priority: 'normal' }
      })

      await vi.waitFor(() => {
        expect(maintenanceCounts.value.completed).toBe(11)
      })
    })
  })

  describe('Revenue Updates', () => {
    it('should update monthly revenue when event received', async () => {
      const { monthlyRevenue } = useDashboardRealtimeKPIs()

      await vi.waitFor(() => {
        expect(currentMockWs!.readyState).toBe(MockWebSocket.OPEN)
      })

      const revenueUpdate: RevenueUpdate = {
        tenant_id: '550e8400-e29b-41d4-a716-446655440001',
        old_revenue: { amount: 5000000, currency: 'XOF' },
        new_revenue: { amount: 5500000, currency: 'XOF' },
        month: '2025-03',
        change_reason: 'invoice_paid',
        created_at: new Date().toISOString()
      }

      currentMockWs!.simulateMessage({
        id: 'event-129',
        type: 'event',
        topic: 'kpi.revenue.changed',
        timestamp: Date.now(),
        data: revenueUpdate,
        metadata: { source: 'kpi-tracker', priority: 'normal' }
      })

      await vi.waitFor(() => {
        expect(monthlyRevenue.value.amount).toBe(5500000)
        expect(monthlyRevenue.value.currency).toBe('XOF')
      })
    })
  })

  describe('Listener Subscriptions', () => {
    it('should allow subscribing to specific KPI types', async () => {
      const { subscribe } = useDashboardRealtimeKPIs()
      const ownerCallback = vi.fn()
      const propertyCallback = vi.fn()

      subscribe('owner_count', ownerCallback)
      subscribe('property_count', propertyCallback)

      await vi.waitFor(() => {
        expect(currentMockWs!.readyState).toBe(MockWebSocket.OPEN)
      })

      // Trigger owner count update
      currentMockWs!.simulateMessage({
        id: 'event-130',
        type: 'event',
        topic: 'kpi.owner.count_changed',
        timestamp: Date.now(),
        data: {
          tenant_id: '550e8400-e29b-41d4-a716-446655440001',
          old_count: 5,
          new_count: 6,
          properties_count: 15,
          change_reason: 'created',
          created_at: new Date().toISOString()
        },
        metadata: { source: 'kpi-tracker', priority: 'normal' }
      })

      await vi.waitFor(() => {
        expect(ownerCallback).toHaveBeenCalledTimes(1)
        expect(propertyCallback).not.toHaveBeenCalled()
      })
    })

    it('should support global listeners with wildcard', async () => {
      const { subscribe } = useDashboardRealtimeKPIs()
      const globalCallback = vi.fn()

      subscribe('*', globalCallback)

      await vi.waitFor(() => {
        expect(currentMockWs!.readyState).toBe(MockWebSocket.OPEN)
      })

      // Trigger multiple KPI updates
      currentMockWs!.simulateMessage({
        id: 'event-131',
        type: 'event',
        topic: 'kpi.owner.count_changed',
        timestamp: Date.now(),
        data: {
          tenant_id: '550e8400-e29b-41d4-a716-446655440001',
          old_count: 5,
          new_count: 6,
          properties_count: 15,
          change_reason: 'created',
          created_at: new Date().toISOString()
        },
        metadata: { source: 'kpi-tracker', priority: 'normal' }
      })

      currentMockWs!.simulateMessage({
        id: 'event-132',
        type: 'event',
        topic: 'kpi.property.count_changed',
        timestamp: Date.now(),
        data: {
          tenant_id: '550e8400-e29b-41d4-a716-446655440001',
          old_count: 10,
          new_count: 11,
          change_reason: 'created',
          created_at: new Date().toISOString()
        },
        metadata: { source: 'kpi-tracker', priority: 'normal' }
      })

      await vi.waitFor(() => {
        expect(globalCallback).toHaveBeenCalledTimes(2)
      })
    })

    it('should allow unsubscribing from listeners', async () => {
      const { subscribe } = useDashboardRealtimeKPIs()
      const callback = vi.fn()

      const unsubscribe = subscribe('owner_count', callback)

      await vi.waitFor(() => {
        expect(currentMockWs!.readyState).toBe(MockWebSocket.OPEN)
      })

      // Trigger update
      currentMockWs!.simulateMessage({
        id: 'event-133',
        type: 'event',
        topic: 'kpi.owner.count_changed',
        timestamp: Date.now(),
        data: {
          tenant_id: '550e8400-e29b-41d4-a716-446655440001',
          old_count: 5,
          new_count: 6,
          properties_count: 15,
          change_reason: 'created',
          created_at: new Date().toISOString()
        },
        metadata: { source: 'kpi-tracker', priority: 'normal' }
      })

      await vi.waitFor(() => {
        expect(callback).toHaveBeenCalledTimes(1)
      })

      // Unsubscribe and trigger again
      unsubscribe()

      currentMockWs!.simulateMessage({
        id: 'event-134',
        type: 'event',
        topic: 'kpi.owner.count_changed',
        timestamp: Date.now(),
        data: {
          tenant_id: '550e8400-e29b-41d4-a716-446655440001',
          old_count: 6,
          new_count: 7,
          properties_count: 15,
          change_reason: 'created',
          created_at: new Date().toISOString()
        },
        metadata: { source: 'kpi-tracker', priority: 'normal' }
      })

      // Callback should not be called again
      await new Promise(resolve => setTimeout(resolve, 50))
      expect(callback).toHaveBeenCalledTimes(1)
    })
  })

  describe('WebSocket Connection Management', () => {
    it('should handle connection state', async () => {
      const { isConnected } = useDashboardRealtimeKPIs()

      expect(isConnected.value).toBe(false)

      await vi.waitFor(() => {
        expect(isConnected.value).toBe(true)
      })
    })

    it('should handle disconnection', async () => {
      const { isConnected, disconnect } = useDashboardRealtimeKPIs()

      await vi.waitFor(() => {
        expect(isConnected.value).toBe(true)
      })

      disconnect()

      await vi.waitFor(() => {
        expect(isConnected.value).toBe(false)
      })
    })
  })

  describe('Error Handling', () => {
    it('should handle malformed WebSocket messages gracefully', async () => {
      const { ownerCount } = useDashboardRealtimeKPIs()
      const consoleSpy = vi.spyOn(console, 'error').mockImplementation(() => {})

      await vi.waitFor(() => {
        expect(currentMockWs!.readyState).toBe(MockWebSocket.OPEN)
      })

      // Send malformed JSON
      if (currentMockWs!.onmessage) {
        currentMockWs!.onmessage(new MessageEvent('message', { data: 'not-valid-json' }))
      }

      // Should log error but not crash
      expect(consoleSpy).toHaveBeenCalled()
      expect(ownerCount.value).toBe(0) // State should remain unchanged

      consoleSpy.mockRestore()
    })

    it('should handle unknown KPI topics', async () => {
      useDashboardRealtimeKPIs()
      const consoleWarnSpy = vi.spyOn(console, 'warn').mockImplementation(() => {})

      await vi.waitFor(() => {
        expect(currentMockWs!.readyState).toBe(MockWebSocket.OPEN)
      })

      currentMockWs!.simulateMessage({
        id: 'event-999',
        type: 'event',
        topic: 'kpi.unknown.topic',
        timestamp: Date.now(),
        data: { some: 'data' },
        metadata: { source: 'kpi-tracker', priority: 'normal' }
      })

      await vi.waitFor(() => {
        expect(consoleWarnSpy).toHaveBeenCalledWith(
          expect.stringContaining('Unknown KPI topic'),
          expect.any(String)
        )
      })

      consoleWarnSpy.mockRestore()
    })

    it('should handle listener callback errors', async () => {
      const { subscribe } = useDashboardRealtimeKPIs()
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {})

      const faultyCallback = vi.fn(() => {
        throw new Error('Callback error')
      })

      subscribe('owner_count', faultyCallback)

      await vi.waitFor(() => {
        expect(currentMockWs!.readyState).toBe(MockWebSocket.OPEN)
      })

      currentMockWs!.simulateMessage({
        id: 'event-135',
        type: 'event',
        topic: 'kpi.owner.count_changed',
        timestamp: Date.now(),
        data: {
          tenant_id: '550e8400-e29b-41d4-a716-446655440001',
          old_count: 5,
          new_count: 6,
          properties_count: 15,
          change_reason: 'created',
          created_at: new Date().toISOString()
        },
        metadata: { source: 'kpi-tracker', priority: 'normal' }
      })

      await vi.waitFor(() => {
        expect(faultyCallback).toHaveBeenCalled()
        expect(consoleErrorSpy).toHaveBeenCalled()
      })

      consoleErrorSpy.mockRestore()
    })
  })
})
