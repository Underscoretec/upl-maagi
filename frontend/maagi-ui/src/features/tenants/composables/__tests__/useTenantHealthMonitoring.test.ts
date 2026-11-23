import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useTenantHealthMonitoring } from '../useTenantHealthMonitoring'
import { useTenantApiService } from '../../services/tenantApiService'

// Mock the tenant API service
vi.mock('../../services/tenantApiService', () => ({
  useTenantApiService: vi.fn(() => ({
    getTenantHealthMetrics: vi.fn()
  }))
}))

// Mock vue-i18n
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, params?: any) => {
      const translations: Record<string, string> = {
        'tenant.health.errors.fetchFailed': 'Failed to fetch health metrics',
        'tenant.health.alerts.criticalHealth.title': 'Critical Tenant Health',
        'tenant.health.alerts.criticalHealth.message': 'Health score dropped to {score}% - immediate action required',
        'tenant.health.alerts.warningHealth.title': 'Tenant Health Warning',
        'tenant.health.alerts.warningHealth.message': 'Health score is {score}% - monitoring recommended',
        'tenant.health.alerts.slowResponse.title': 'Slow Response Time',
        'tenant.health.alerts.slowResponse.message': 'Average response time is {time}ms',
        'tenant.health.alerts.highErrorRate.title': 'High Error Rate',
        'tenant.health.alerts.highErrorRate.message': 'Error rate reached {rate}%',
        'tenant.health.alerts.securityVulnerabilities.title': 'Security Vulnerabilities',
        'tenant.health.alerts.securityVulnerabilities.message': '{count} security vulnerability(s) detected',
        'tenant.health.status.healthy': 'Healthy',
        'tenant.health.status.warning': 'Warning',
        'tenant.health.status.degraded': 'Degraded',
        'tenant.health.status.critical': 'Critical'
      }

      let result = translations[key] || key
      if (params) {
        Object.keys(params).forEach(param => {
          result = result.replace(`{${param}}`, params[param])
        })
      }
      return result
    }
  })
}))

// Mock DOM methods for export functionality
Object.assign(global, {
  URL: {
    createObjectURL: vi.fn(() => 'mock-url'),
    revokeObjectURL: vi.fn()
  },
  Blob: vi.fn(() => ({ type: 'application/json' }))
})

Object.defineProperty(document, 'createElement', {
  writable: true,
  value: vi.fn(() => ({
    href: '',
    download: '',
    click: vi.fn()
  }))
})

describe('useTenantHealthMonitoring', () => {
  let mockTenantApi: any

  beforeEach(() => {
    setActivePinia(createPinia())
    mockTenantApi = {
      getTenantHealthMetrics: vi.fn()
    }
    vi.mocked(useTenantApiService).mockReturnValue(mockTenantApi)
    vi.clearAllTimers()
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.clearAllMocks()
    vi.useRealTimers()
  })

  it('should initialize with default state', () => {
    const {
      healthMetrics,
      alerts,
      loading,
      error,
      lastUpdated,
      systemOverview,
      unacknowledgedCount,
      autoRefreshEnabled,
      refreshIntervalMs
    } = useTenantHealthMonitoring()

    expect(healthMetrics.value.size).toBe(0)
    expect(alerts.value).toEqual([])
    expect(loading.value).toBe(false)
    expect(error.value).toBeNull()
    expect(lastUpdated.value).toBeNull()
    expect(systemOverview.value.totalTenants).toBe(0)
    expect(unacknowledgedCount.value).toBe(0)
    expect(autoRefreshEnabled.value).toBe(true)
    expect(refreshIntervalMs.value).toBe(30000)
  })

  it('should fetch health metrics successfully', async () => {
    const mockMetrics = {
      tenantId: 'tenant-1',
      overallScore: 85,
      metrics: {
        systemPerformance: {
          responseTime: 250,
          uptime: 99.9,
          errorRate: 0.01,
          throughput: 1000
        },
        userEngagement: {
          activeUsers: 50,
          sessionDuration: 1800,
          pageViews: 5000
        },
        dataQuality: {
          completeness: 95,
          accuracy: 98,
          consistency: 92
        },
        security: {
          vulnerabilities: 0,
          lastScan: '2024-01-01T00:00:00Z',
          complianceScore: 95
        }
      },
      lastUpdated: new Date().toISOString()
    }

    mockTenantApi.getTenantHealthMetrics.mockResolvedValue(mockMetrics)

    const { fetchHealthMetrics, healthMetrics, loading, error, lastUpdated } = useTenantHealthMonitoring()

    const promise = fetchHealthMetrics(['tenant-1'])
    expect(loading.value).toBe(true)

    await promise

    expect(loading.value).toBe(false)
    expect(error.value).toBeNull()
    expect(healthMetrics.value.get('tenant-1')).toEqual(mockMetrics)
    expect(lastUpdated.value).toBeInstanceOf(Date)
    expect(mockTenantApi.getTenantHealthMetrics).toHaveBeenCalledWith('tenant-1')
  })

  it('should handle fetch errors gracefully', async () => {
    mockTenantApi.getTenantHealthMetrics.mockRejectedValue(new Error('Network error'))

    const { fetchHealthMetrics, loading, error, healthMetrics } = useTenantHealthMonitoring()

    await fetchHealthMetrics(['tenant-1'])

    expect(loading.value).toBe(false)
    // Individual tenant errors are logged but don't set global error
    // The tenant just won't be added to healthMetrics
    expect(healthMetrics.value.has('tenant-1')).toBe(false)
    // Global error is only set for overall fetch failures, not individual tenant failures
    expect(error.value).toBeNull()
  })

  it('should calculate system overview correctly', async () => {
    const mockMetrics1 = {
      tenantId: 'tenant-1',
      overallScore: 85,
      metrics: {
        systemPerformance: { responseTime: 250, uptime: 99.9, errorRate: 0.01, throughput: 1000 },
        userEngagement: { activeUsers: 50, sessionDuration: 1800, pageViews: 5000 },
        dataQuality: { completeness: 95, accuracy: 98, consistency: 92 },
        security: { vulnerabilities: 0, lastScan: '2024-01-01T00:00:00Z', complianceScore: 95 }
      },
      lastUpdated: new Date().toISOString()
    }

    const mockMetrics2 = {
      tenantId: 'tenant-2',
      overallScore: 65,
      metrics: {
        systemPerformance: { responseTime: 350, uptime: 99.5, errorRate: 0.03, throughput: 800 },
        userEngagement: { activeUsers: 30, sessionDuration: 1200, pageViews: 3000 },
        dataQuality: { completeness: 88, accuracy: 90, consistency: 85 },
        security: { vulnerabilities: 1, lastScan: '2024-01-01T00:00:00Z', complianceScore: 88 }
      },
      lastUpdated: new Date().toISOString()
    }

    const mockMetrics3 = {
      tenantId: 'tenant-3',
      overallScore: 45,
      metrics: {
        systemPerformance: { responseTime: 800, uptime: 98.0, errorRate: 0.08, throughput: 400 },
        userEngagement: { activeUsers: 10, sessionDuration: 600, pageViews: 1000 },
        dataQuality: { completeness: 70, accuracy: 75, consistency: 65 },
        security: { vulnerabilities: 3, lastScan: '2024-01-01T00:00:00Z', complianceScore: 65 }
      },
      lastUpdated: new Date().toISOString()
    }

    mockTenantApi.getTenantHealthMetrics
      .mockResolvedValueOnce(mockMetrics1)
      .mockResolvedValueOnce(mockMetrics2)
      .mockResolvedValueOnce(mockMetrics3)

    const { fetchHealthMetrics, systemOverview } = useTenantHealthMonitoring()

    await fetchHealthMetrics(['tenant-1', 'tenant-2', 'tenant-3'])

    expect(systemOverview.value.totalTenants).toBe(3)
    expect(systemOverview.value.healthyTenants).toBe(1) // score >= 80
    expect(systemOverview.value.warningTenants).toBe(1) // score 60-79
    expect(systemOverview.value.criticalTenants).toBe(1) // score < 60
    expect(systemOverview.value.averageHealthScore).toBe(65) // (85 + 65 + 45) / 3 = 65
  })

  it('should create alerts based on thresholds', async () => {
    const mockMetrics = {
      tenantId: 'tenant-1',
      overallScore: 45, // Below critical threshold (50)
      metrics: {
        systemPerformance: {
          responseTime: 1200, // Above critical threshold (1000)
          uptime: 99.9,
          errorRate: 0.12, // Above critical threshold (0.1)
          throughput: 1000
        },
        userEngagement: {
          activeUsers: 1, // Below critical threshold (2)
          sessionDuration: 1800,
          pageViews: 5000
        },
        dataQuality: {
          completeness: 95,
          accuracy: 98,
          consistency: 92
        },
        security: {
          vulnerabilities: 5, // Above critical threshold (3)
          lastScan: '2024-01-01T00:00:00Z',
          complianceScore: 95
        }
      },
      lastUpdated: new Date().toISOString()
    }

    mockTenantApi.getTenantHealthMetrics.mockResolvedValue(mockMetrics)

    const { fetchHealthMetrics, alerts, criticalAlerts } = useTenantHealthMonitoring()

    await fetchHealthMetrics(['tenant-1'])

    expect(alerts.value.length).toBeGreaterThan(0)
    expect(criticalAlerts.value.length).toBeGreaterThan(0)

    // Check if critical health alert was created
    const criticalHealthAlert = alerts.value.find(alert =>
      alert.type === 'performance' && alert.severity === 'critical'
    )
    expect(criticalHealthAlert).toBeDefined()
    expect(criticalHealthAlert?.title).toBe('Critical Tenant Health')
  })

  it('should acknowledge alerts correctly', async () => {
    const mockMetrics = {
      tenantId: 'tenant-1',
      overallScore: 45,
      metrics: {
        systemPerformance: { responseTime: 250, uptime: 99.9, errorRate: 0.01, throughput: 1000 },
        userEngagement: { activeUsers: 50, sessionDuration: 1800, pageViews: 5000 },
        dataQuality: { completeness: 95, accuracy: 98, consistency: 92 },
        security: { vulnerabilities: 0, lastScan: '2024-01-01T00:00:00Z', complianceScore: 95 }
      },
      lastUpdated: new Date().toISOString()
    }

    mockTenantApi.getTenantHealthMetrics.mockResolvedValue(mockMetrics)

    const { fetchHealthMetrics, alerts, acknowledgeAlert, unacknowledgedCount } = useTenantHealthMonitoring()

    await fetchHealthMetrics(['tenant-1'])

    const initialUnacknowledged = unacknowledgedCount.value
    const firstAlert = alerts.value[0]

    if (firstAlert) {
      acknowledgeAlert(firstAlert.id)
      expect(firstAlert.acknowledged).toBe(true)
      expect(unacknowledgedCount.value).toBeLessThan(initialUnacknowledged)
    }
  })

  it('should resolve alerts correctly', async () => {
    const mockMetrics = {
      tenantId: 'tenant-1',
      overallScore: 45,
      metrics: {
        systemPerformance: { responseTime: 250, uptime: 99.9, errorRate: 0.01, throughput: 1000 },
        userEngagement: { activeUsers: 50, sessionDuration: 1800, pageViews: 5000 },
        dataQuality: { completeness: 95, accuracy: 98, consistency: 92 },
        security: { vulnerabilities: 0, lastScan: '2024-01-01T00:00:00Z', complianceScore: 95 }
      },
      lastUpdated: new Date().toISOString()
    }

    mockTenantApi.getTenantHealthMetrics.mockResolvedValue(mockMetrics)

    const { fetchHealthMetrics, alerts, resolveAlert, resolvedAlerts } = useTenantHealthMonitoring()

    await fetchHealthMetrics(['tenant-1'])

    const firstAlert = alerts.value[0]

    if (firstAlert) {
      const initialResolvedCount = resolvedAlerts.value.length
      resolveAlert(firstAlert.id)

      expect(firstAlert.resolvedAt).toBeDefined()
      expect(resolvedAlerts.value.length).toBe(initialResolvedCount + 1)
    }
  })

  it('should acknowledge all alerts', async () => {
    const mockMetrics = {
      tenantId: 'tenant-1',
      overallScore: 45,
      metrics: {
        systemPerformance: { responseTime: 1200, uptime: 99.9, errorRate: 0.12, throughput: 1000 },
        userEngagement: { activeUsers: 1, sessionDuration: 1800, pageViews: 5000 },
        dataQuality: { completeness: 95, accuracy: 98, consistency: 92 },
        security: { vulnerabilities: 5, lastScan: '2024-01-01T00:00:00Z', complianceScore: 95 }
      },
      lastUpdated: new Date().toISOString()
    }

    mockTenantApi.getTenantHealthMetrics.mockResolvedValue(mockMetrics)

    const { fetchHealthMetrics, acknowledgeAllAlerts, unacknowledgedCount } = useTenantHealthMonitoring()

    await fetchHealthMetrics(['tenant-1'])

    acknowledgeAllAlerts()
    expect(unacknowledgedCount.value).toBe(0)
  })

  it('should dismiss alerts correctly', async () => {
    const mockMetrics = {
      tenantId: 'tenant-1',
      overallScore: 45,
      metrics: {
        systemPerformance: { responseTime: 250, uptime: 99.9, errorRate: 0.01, throughput: 1000 },
        userEngagement: { activeUsers: 50, sessionDuration: 1800, pageViews: 5000 },
        dataQuality: { completeness: 95, accuracy: 98, consistency: 92 },
        security: { vulnerabilities: 0, lastScan: '2024-01-01T00:00:00Z', complianceScore: 95 }
      },
      lastUpdated: new Date().toISOString()
    }

    mockTenantApi.getTenantHealthMetrics.mockResolvedValue(mockMetrics)

    const { fetchHealthMetrics, alerts, dismissAlert } = useTenantHealthMonitoring()

    await fetchHealthMetrics(['tenant-1'])

    const initialAlertCount = alerts.value.length
    const firstAlert = alerts.value[0]

    if (firstAlert) {
      dismissAlert(firstAlert.id)
      expect(alerts.value.length).toBe(initialAlertCount - 1)
      expect(alerts.value.find(a => a.id === firstAlert.id)).toBeUndefined()
    }
  })

  it('should update thresholds correctly', () => {
    const { thresholds, updateThreshold } = useTenantHealthMonitoring()

    const originalThreshold = thresholds.value.find(t => t.metric === 'overallScore')
    expect(originalThreshold?.warning).toBe(70)

    updateThreshold('overallScore', { warning: 75 })

    const updatedThreshold = thresholds.value.find(t => t.metric === 'overallScore')
    expect(updatedThreshold?.warning).toBe(75)
  })

  it('should add custom thresholds', () => {
    const { thresholds, addCustomThreshold } = useTenantHealthMonitoring()

    const initialCount = thresholds.value.length
    addCustomThreshold({
      metric: 'customMetric',
      warning: 50,
      critical: 25,
      enabled: true
    })

    expect(thresholds.value.length).toBe(initialCount + 1)
    expect(thresholds.value.find(t => t.metric === 'customMetric')).toBeDefined()
  })

  it('should remove thresholds', () => {
    const { thresholds, removeThreshold } = useTenantHealthMonitoring()

    const initialCount = thresholds.value.length
    removeThreshold('overallScore')

    expect(thresholds.value.length).toBe(initialCount - 1)
    expect(thresholds.value.find(t => t.metric === 'overallScore')).toBeUndefined()
  })

  it('should get correct health color and status', () => {
    const { getHealthColor, getHealthStatus } = useTenantHealthMonitoring()

    expect(getHealthColor(85)).toBe('green')
    expect(getHealthColor(65)).toBe('yellow')
    expect(getHealthColor(45)).toBe('orange')
    expect(getHealthColor(25)).toBe('red')

    expect(getHealthStatus(85)).toBe('Healthy')
    expect(getHealthStatus(65)).toBe('Warning')
    expect(getHealthStatus(45)).toBe('Degraded')
    expect(getHealthStatus(25)).toBe('Critical')
  })

  it('should export health report correctly', async () => {
    const mockMetrics = {
      tenantId: 'tenant-1',
      overallScore: 85,
      metrics: {
        systemPerformance: { responseTime: 250, uptime: 99.9, errorRate: 0.01, throughput: 1000 },
        userEngagement: { activeUsers: 50, sessionDuration: 1800, pageViews: 5000 },
        dataQuality: { completeness: 95, accuracy: 98, consistency: 92 },
        security: { vulnerabilities: 0, lastScan: '2024-01-01T00:00:00Z', complianceScore: 95 }
      },
      lastUpdated: new Date().toISOString()
    }

    mockTenantApi.getTenantHealthMetrics.mockResolvedValue(mockMetrics)

    const { fetchHealthMetrics, exportHealthReport } = useTenantHealthMonitoring()

    await fetchHealthMetrics(['tenant-1'])

    const report = await exportHealthReport('json')

    expect(report).toHaveProperty('generatedAt')
    expect(report).toHaveProperty('systemOverview')
    expect(report).toHaveProperty('tenantMetrics')
    expect(report).toHaveProperty('activeAlerts')
    expect(report).toHaveProperty('thresholds')
    expect(report.tenantMetrics).toHaveLength(1)
  })

  it('should handle auto-refresh correctly', async () => {
    const mockMetrics = {
      tenantId: 'tenant-1',
      overallScore: 85,
      metrics: {
        systemPerformance: { responseTime: 250, uptime: 99.9, errorRate: 0.01, throughput: 1000 },
        userEngagement: { activeUsers: 50, sessionDuration: 1800, pageViews: 5000 },
        dataQuality: { completeness: 95, accuracy: 98, consistency: 92 },
        security: { vulnerabilities: 0, lastScan: '2024-01-01T00:00:00Z', complianceScore: 95 }
      },
      lastUpdated: new Date().toISOString()
    }

    mockTenantApi.getTenantHealthMetrics.mockResolvedValue(mockMetrics)

    const {
      fetchHealthMetrics,
      startAutoRefresh,
      stopAutoRefresh,
      refreshIntervalMs
    } = useTenantHealthMonitoring()

    // First fetch to populate health metrics
    await fetchHealthMetrics(['tenant-1'])

    // Start auto-refresh
    startAutoRefresh()

    // Fast-forward time by the refresh interval
    vi.advanceTimersByTime(refreshIntervalMs.value)

    // Verify that fetch was called again due to auto-refresh
    expect(mockTenantApi.getTenantHealthMetrics).toHaveBeenCalledTimes(2)

    // Stop auto-refresh
    stopAutoRefresh()

    // Fast-forward time again
    vi.advanceTimersByTime(refreshIntervalMs.value)

    // Verify that fetch was not called again after stopping auto-refresh
    expect(mockTenantApi.getTenantHealthMetrics).toHaveBeenCalledTimes(2)
  })

  it('should prevent duplicate alerts for same issue', async () => {
    const mockMetrics = {
      tenantId: 'tenant-1',
      overallScore: 45, // Critical threshold
      metrics: {
        systemPerformance: { responseTime: 250, uptime: 99.9, errorRate: 0.01, throughput: 1000 },
        userEngagement: { activeUsers: 50, sessionDuration: 1800, pageViews: 5000 },
        dataQuality: { completeness: 95, accuracy: 98, consistency: 92 },
        security: { vulnerabilities: 0, lastScan: '2024-01-01T00:00:00Z', complianceScore: 95 }
      },
      lastUpdated: new Date().toISOString()
    }

    mockTenantApi.getTenantHealthMetrics.mockResolvedValue(mockMetrics)

    const { fetchHealthMetrics, alerts } = useTenantHealthMonitoring()

    // First fetch - should create alerts
    await fetchHealthMetrics(['tenant-1'])
    const alertCountAfterFirst = alerts.value.length

    // Second fetch with same data - should not create duplicate alerts
    await fetchHealthMetrics(['tenant-1'])
    const alertCountAfterSecond = alerts.value.length

    expect(alertCountAfterSecond).toBe(alertCountAfterFirst)
  })
})