import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { useRealTimeMetrics } from '../realTimeMetricsService'

// Mock the tenant API service
vi.mock('../tenantApiService', () => ({
  useTenantApiService: vi.fn(() => ({}))
}))

describe('useRealTimeMetrics', () => {
  let realTimeMetrics: ReturnType<typeof useRealTimeMetrics>

  beforeEach(() => {
    vi.clearAllMocks()
    vi.useFakeTimers()
    realTimeMetrics = useRealTimeMetrics()
  })

  afterEach(() => {
    vi.restoreAllMocks()
    vi.useRealTimers()
    // Cleanup any active connections
    realTimeMetrics.disconnect()
  })

  it('should initialize with default state', () => {
    const connectionStatus = realTimeMetrics.getConnectionStatus()

    expect(connectionStatus.connected).toBe(false)
    expect(connectionStatus.lastUpdate).toBe(null)
    expect(connectionStatus.retries).toBe(0)
  })

  it('should connect and set connected status', () => {
    realTimeMetrics.connect()

    const connectionStatus = realTimeMetrics.getConnectionStatus()
    expect(connectionStatus.connected).toBe(true)
    expect(connectionStatus.retries).toBe(0)
  })

  it('should not connect if already connected', () => {
    const consoleSpy = vi.spyOn(console, 'log').mockImplementation(() => {})

    realTimeMetrics.connect()
    realTimeMetrics.connect() // Second call should be ignored

    const connectingLogs = consoleSpy.mock.calls.filter(
      ([msg]) => msg === '🔌 Connecting to real-time metrics service...'
    )
    expect(connectingLogs).toHaveLength(1)
  })

  it('should disconnect and clear connection status', () => {
    realTimeMetrics.connect()
    realTimeMetrics.disconnect()

    const connectionStatus = realTimeMetrics.getConnectionStatus()
    expect(connectionStatus.connected).toBe(false)
  })

  it('should not disconnect if not connected', () => {
    const consoleSpy = vi.spyOn(console, 'log').mockImplementation(() => {})

    realTimeMetrics.disconnect() // Should not log anything

    expect(consoleSpy).not.toHaveBeenCalled()
  })

  it('should subscribe to metric updates', () => {
    const mockCallback = vi.fn()

    const unsubscribe = realTimeMetrics.subscribe('system_performance', mockCallback)

    expect(typeof unsubscribe).toBe('function')
  })

  it('should unsubscribe from metric updates', () => {
    const mockCallback = vi.fn()

    const unsubscribe = realTimeMetrics.subscribe('system_performance', mockCallback)
    unsubscribe()

    // Should not call callback after unsubscribe
    realTimeMetrics.connect()
    expect(mockCallback).not.toHaveBeenCalled()
  })

  it('should initialize system performance with default values', () => {
    const systemPerformance = realTimeMetrics.systemPerformance

    expect(systemPerformance).toMatchObject({
      response_time: expect.any(Number),
      uptime: expect.any(Number),
      error_rate: expect.any(Number),
      throughput: expect.any(Number),
      user_satisfaction: expect.any(Number),
      active_sessions: expect.any(Number)
    })
  })

  it('should initialize user activity with default values', () => {
    const userActivity = realTimeMetrics.userActivity

    expect(userActivity).toMatchObject({
      active_users: expect.any(Number),
      new_logins: expect.any(Number),
      tenant_switches: expect.any(Number),
      api_calls: expect.any(Number)
    })
  })

  it('should get tenant health for specific tenant', () => {
    realTimeMetrics.connect()

    const tenantHealth = realTimeMetrics.getTenantHealth('1')

    expect(tenantHealth).toMatchObject({
      tenant_id: '1',
      health_score: expect.any(Number),
      metrics: {
        performance: expect.any(Number),
        resources: expect.any(Number),
        user_activity: expect.any(Number),
        security: expect.any(Number),
        support: expect.any(Number)
      }
    })
  })

  it('should return null for non-existent tenant health', () => {
    const tenantHealth = realTimeMetrics.getTenantHealth('non-existent')

    expect(tenantHealth).toBe(null)
  })

  it('should get all tenant health metrics', () => {
    realTimeMetrics.connect()

    const allTenantHealth = realTimeMetrics.getAllTenantHealth()

    expect(Array.isArray(allTenantHealth)).toBe(true)
    expect(allTenantHealth.length).toBe(4) // Mock data has 4 tenants
    expect(allTenantHealth[0]).toMatchObject({
      tenant_id: expect.any(String),
      health_score: expect.any(Number),
      metrics: expect.any(Object)
    })
  })

  it('should start periodic updates when connected', () => {
    const consoleSpy = vi.spyOn(console, 'log').mockImplementation(() => {})

    realTimeMetrics.connect()

    // Fast-forward time to trigger periodic update
    vi.advanceTimersByTime(5000)

    expect(consoleSpy).toHaveBeenCalledWith(
      expect.stringContaining('📊 Metrics updated at'),
      expect.any(String)
    )
  })

  it('should call subscribers on metric updates', () => {
    const systemCallback = vi.fn()
    const tenantCallback = vi.fn()

    realTimeMetrics.subscribe('system_performance', systemCallback)
    realTimeMetrics.subscribe('tenant_health', tenantCallback)
    realTimeMetrics.connect()

    // Fast-forward time to trigger update
    vi.advanceTimersByTime(5000)

    expect(systemCallback).toHaveBeenCalled()
    expect(tenantCallback).toHaveBeenCalled()
  })

  it('should handle connection errors gracefully', () => {
    const consoleWarnSpy = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {})

    vi.spyOn(console, 'log').mockImplementation(() => {})

    realTimeMetrics.connect()

    // Force an exception in the update cycle
    vi.spyOn(Math, 'random').mockImplementation(() => {
      throw new Error('boom')
    })

    // Trigger a failed update, then let the backoff retries exhaust
    vi.advanceTimersByTime(5000)
    expect(consoleErrorSpy).toHaveBeenCalledWith(
      'Failed to simulate metric updates:',
      expect.any(Error)
    )
    expect(consoleWarnSpy).toHaveBeenCalledWith(expect.stringContaining('Connection error, retry 1/5'))

    vi.advanceTimersByTime(5 * 30000)

    // After max retries, the service disconnects itself
    expect(consoleErrorSpy).toHaveBeenCalledWith(expect.stringContaining('Max connection retries reached'))
    expect(realTimeMetrics.getConnectionStatus().connected).toBe(false)
  })

  it('should update metrics with random variations', () => {
    realTimeMetrics.connect()

    // Trigger update
    vi.advanceTimersByTime(5000)

    const updatedSystemPerformance = realTimeMetrics.systemPerformance

    // Values should have changed (with random variations)
    // We can't predict exact values, but they should be within reasonable ranges
    expect(updatedSystemPerformance.response_time).toBeGreaterThan(0)
    expect(updatedSystemPerformance.response_time).toBeLessThan(1000)
    expect(updatedSystemPerformance.uptime).toBeGreaterThanOrEqual(99)
    expect(updatedSystemPerformance.uptime).toBeLessThanOrEqual(100)
  })

  it('should calculate tenant health scores correctly', () => {
    realTimeMetrics.connect()

    // Initial mock data is seeded; scores are recalculated on each update cycle
    vi.advanceTimersByTime(5000)

    const tenantHealth = realTimeMetrics.getTenantHealth('1')

    expect(tenantHealth).not.toBeNull()
    if (tenantHealth) {
      const { metrics } = tenantHealth
      const expectedScore = Math.round(
        metrics.performance * 0.4 +
        metrics.resources * 0.25 +
        metrics.user_activity * 0.2 +
        metrics.security * 0.1 +
        metrics.support * 0.05
      )

      expect(tenantHealth.health_score).toBe(expectedScore)
    }
  })

  it('should handle global metric listeners', () => {
    const globalCallback = vi.fn()

    realTimeMetrics.subscribe('*', globalCallback)
    realTimeMetrics.connect()

    // Trigger update
    vi.advanceTimersByTime(5000)

    // Global listener should receive all metric updates
    expect(globalCallback).toHaveBeenCalledWith(
      expect.objectContaining({
        type: expect.any(String),
        data: expect.any(Object),
        timestamp: expect.any(Number)
      })
    )
  })

  it('should clean up properly on disconnect', () => {
    realTimeMetrics.connect()

    const connectionStatus = realTimeMetrics.getConnectionStatus()
    expect(connectionStatus.connected).toBe(true)

    realTimeMetrics.disconnect()

    const disconnectedStatus = realTimeMetrics.getConnectionStatus()
    expect(disconnectedStatus.connected).toBe(false)

    // Should not trigger updates after disconnect
    const consoleSpy = vi.spyOn(console, 'log').mockImplementation(() => {})
    vi.advanceTimersByTime(10000)

    expect(consoleSpy).not.toHaveBeenCalledWith(
      expect.stringContaining('📊 Metrics updated at')
    )
  })
})