import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTenantApiService } from '../services/tenantApiService'
import type { TenantHealthMetrics } from '../services/tenantApiService'

interface HealthAlert {
  id: string
  tenantId: string
  tenantName: string
  severity: 'critical' | 'warning' | 'info'
  type: 'performance' | 'security' | 'data_quality' | 'user_engagement'
  title: string
  message: string
  timestamp: string
  acknowledged: boolean
  resolvedAt?: string
}

interface HealthThreshold {
  metric: string
  warning: number
  critical: number
  enabled: boolean
}

interface SystemHealthOverview {
  totalTenants: number
  healthyTenants: number
  warningTenants: number
  criticalTenants: number
  averageHealthScore: number
  trendsLast24h: {
    healthScore: number
    alerts: number
    resolutions: number
  }
}

export function useTenantHealthMonitoring() {
  const { t } = useI18n()
  const tenantApi = useTenantApiService()

  // State
  const healthMetrics = ref<Map<string, TenantHealthMetrics>>(new Map())
  const alerts = ref<HealthAlert[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)
  const lastUpdated = ref<Date | null>(null)

  // Health monitoring configuration
  const thresholds = ref<HealthThreshold[]>([
    {
      metric: 'overallScore',
      warning: 70,
      critical: 50,
      enabled: true
    },
    {
      metric: 'systemPerformance.responseTime',
      warning: 500,
      critical: 1000,
      enabled: true
    },
    {
      metric: 'systemPerformance.errorRate',
      warning: 0.05,
      critical: 0.1,
      enabled: true
    },
    {
      metric: 'systemPerformance.uptime',
      warning: 99.5,
      critical: 99.0,
      enabled: true
    },
    {
      metric: 'userEngagement.activeUsers',
      warning: 5,
      critical: 2,
      enabled: true
    },
    {
      metric: 'security.vulnerabilities',
      warning: 1,
      critical: 3,
      enabled: true
    }
  ])

  // Auto-refresh interval
  let refreshInterval: NodeJS.Timeout | null = null
  const autoRefreshEnabled = ref(true)
  const refreshIntervalMs = ref(30000) // 30 seconds

  // Computed properties
  const systemOverview = computed<SystemHealthOverview>(() => {
    const metrics = Array.from(healthMetrics.value.values())

    if (metrics.length === 0) {
      return {
        totalTenants: 0,
        healthyTenants: 0,
        warningTenants: 0,
        criticalTenants: 0,
        averageHealthScore: 0,
        trendsLast24h: {
          healthScore: 0,
          alerts: 0,
          resolutions: 0
        }
      }
    }

    const totalTenants = metrics.length
    const averageHealthScore = metrics.reduce((sum, m) => sum + m.overallScore, 0) / totalTenants

    // Categorize tenants by health status
    let healthyTenants = 0
    let warningTenants = 0
    let criticalTenants = 0

    metrics.forEach(metric => {
      if (metric.overallScore >= 80) {
        healthyTenants++
      } else if (metric.overallScore >= 60) {
        warningTenants++
      } else {
        criticalTenants++
      }
    })

    // Calculate 24h trends (mock data for now)
    const trendsLast24h = {
      healthScore: (Math.random() - 0.5) * 10, // -5 to +5
      alerts: alerts.value.filter(a =>
        new Date(a.timestamp).getTime() > Date.now() - 24 * 60 * 60 * 1000
      ).length,
      resolutions: alerts.value.filter(a =>
        a.resolvedAt && new Date(a.resolvedAt).getTime() > Date.now() - 24 * 60 * 60 * 1000
      ).length
    }

    return {
      totalTenants,
      healthyTenants,
      warningTenants,
      criticalTenants,
      averageHealthScore: Math.round(averageHealthScore),
      trendsLast24h
    }
  })

  const criticalAlerts = computed(() =>
    alerts.value.filter(alert =>
      alert.severity === 'critical' && !alert.acknowledged && !alert.resolvedAt
    )
  )

  const warningAlerts = computed(() =>
    alerts.value.filter(alert =>
      alert.severity === 'warning' && !alert.acknowledged && !alert.resolvedAt
    )
  )

  const acknowledgedAlerts = computed(() =>
    alerts.value.filter(alert => alert.acknowledged && !alert.resolvedAt)
  )

  const resolvedAlerts = computed(() =>
    alerts.value.filter(alert => alert.resolvedAt)
  )

  const unacknowledgedCount = computed(() =>
    alerts.value.filter(alert => !alert.acknowledged && !alert.resolvedAt).length
  )

  const tenantsWithIssues = computed(() => {
    const metrics = Array.from(healthMetrics.value.values())
    return metrics.filter(metric => metric.overallScore < 80)
  })

  // Methods
  const fetchHealthMetrics = async (tenantIds: string[]) => {
    loading.value = true
    error.value = null

    try {
      const promises = tenantIds.map(async (tenantId) => {
        try {
          const metrics = await tenantApi.getTenantHealthMetrics(tenantId)
          healthMetrics.value.set(tenantId, metrics)

          // Check for new alerts
          await checkAndCreateAlerts(metrics)

          return metrics
        } catch (err) {
          console.error(`Failed to fetch health metrics for tenant ${tenantId}:`, err)
          return null
        }
      })

      await Promise.allSettled(promises)
      lastUpdated.value = new Date()
    } catch (err) {
      error.value = t('tenant.health.errors.fetchFailed')
      console.error('Failed to fetch health metrics:', err)
    } finally {
      loading.value = false
    }
  }

  const checkAndCreateAlerts = async (metrics: TenantHealthMetrics) => {
    const newAlerts: HealthAlert[] = []

    // Check overall health score
    if (thresholds.value.find(t => t.metric === 'overallScore')?.enabled) {
      const threshold = thresholds.value.find(t => t.metric === 'overallScore')!
      if (metrics.overallScore <= threshold.critical) {
        newAlerts.push(createAlert(
          metrics,
          'critical',
          'performance',
          t('tenant.health.alerts.criticalHealth.title'),
          t('tenant.health.alerts.criticalHealth.message', { score: metrics.overallScore })
        ))
      } else if (metrics.overallScore <= threshold.warning) {
        newAlerts.push(createAlert(
          metrics,
          'warning',
          'performance',
          t('tenant.health.alerts.warningHealth.title'),
          t('tenant.health.alerts.warningHealth.message', { score: metrics.overallScore })
        ))
      }
    }

    // Check response time
    if (thresholds.value.find(t => t.metric === 'systemPerformance.responseTime')?.enabled) {
      const threshold = thresholds.value.find(t => t.metric === 'systemPerformance.responseTime')!
      if (metrics.metrics.systemPerformance.responseTime >= threshold.critical) {
        newAlerts.push(createAlert(
          metrics,
          'critical',
          'performance',
          t('tenant.health.alerts.slowResponse.title'),
          t('tenant.health.alerts.slowResponse.message', {
            time: metrics.metrics.systemPerformance.responseTime
          })
        ))
      } else if (metrics.metrics.systemPerformance.responseTime >= threshold.warning) {
        newAlerts.push(createAlert(
          metrics,
          'warning',
          'performance',
          t('tenant.health.alerts.slowResponse.title'),
          t('tenant.health.alerts.slowResponse.message', {
            time: metrics.metrics.systemPerformance.responseTime
          })
        ))
      }
    }

    // Check error rate
    if (thresholds.value.find(t => t.metric === 'systemPerformance.errorRate')?.enabled) {
      const threshold = thresholds.value.find(t => t.metric === 'systemPerformance.errorRate')!
      if (metrics.metrics.systemPerformance.errorRate >= threshold.critical) {
        newAlerts.push(createAlert(
          metrics,
          'critical',
          'performance',
          t('tenant.health.alerts.highErrorRate.title'),
          t('tenant.health.alerts.highErrorRate.message', {
            rate: (metrics.metrics.systemPerformance.errorRate * 100).toFixed(2)
          })
        ))
      }
    }

    // Check security vulnerabilities
    if (thresholds.value.find(t => t.metric === 'security.vulnerabilities')?.enabled) {
      const threshold = thresholds.value.find(t => t.metric === 'security.vulnerabilities')!
      if (metrics.metrics.security.vulnerabilities >= threshold.critical) {
        newAlerts.push(createAlert(
          metrics,
          'critical',
          'security',
          t('tenant.health.alerts.securityVulnerabilities.title'),
          t('tenant.health.alerts.securityVulnerabilities.message', {
            count: metrics.metrics.security.vulnerabilities
          })
        ))
      }
    }

    // Add new alerts (avoid duplicates)
    newAlerts.forEach(newAlert => {
      const existingAlert = alerts.value.find(existing =>
        existing.tenantId === newAlert.tenantId &&
        existing.type === newAlert.type &&
        existing.severity === newAlert.severity &&
        !existing.resolvedAt
      )

      if (!existingAlert) {
        alerts.value.unshift(newAlert)
      }
    })
  }

  const createAlert = (
    metrics: TenantHealthMetrics,
    severity: HealthAlert['severity'],
    type: HealthAlert['type'],
    title: string,
    message: string
  ): HealthAlert => {
    return {
      id: `alert-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`,
      tenantId: metrics.tenantId,
      tenantName: `Tenant ${metrics.tenantId}`, // Would be replaced with actual tenant name
      severity,
      type,
      title,
      message,
      timestamp: new Date().toISOString(),
      acknowledged: false
    }
  }

  const acknowledgeAlert = (alertId: string) => {
    const alert = alerts.value.find(a => a.id === alertId)
    if (alert) {
      alert.acknowledged = true
    }
  }

  const resolveAlert = (alertId: string) => {
    const alert = alerts.value.find(a => a.id === alertId)
    if (alert) {
      alert.resolvedAt = new Date().toISOString()
    }
  }

  const acknowledgeAllAlerts = () => {
    alerts.value.forEach(alert => {
      if (!alert.acknowledged && !alert.resolvedAt) {
        alert.acknowledged = true
      }
    })
  }

  const dismissAlert = (alertId: string) => {
    const index = alerts.value.findIndex(a => a.id === alertId)
    if (index >= 0) {
      alerts.value.splice(index, 1)
    }
  }

  const updateThreshold = (metric: string, updates: Partial<HealthThreshold>) => {
    const threshold = thresholds.value.find(t => t.metric === metric)
    if (threshold) {
      Object.assign(threshold, updates)
    }
  }

  const addCustomThreshold = (threshold: HealthThreshold) => {
    thresholds.value.push(threshold)
  }

  const removeThreshold = (metric: string) => {
    const index = thresholds.value.findIndex(t => t.metric === metric)
    if (index >= 0) {
      thresholds.value.splice(index, 1)
    }
  }

  const getHealthColor = (score: number): string => {
    if (score >= 80) return 'green'
    if (score >= 60) return 'yellow'
    if (score >= 40) return 'orange'
    return 'red'
  }

  const getHealthStatus = (score: number): string => {
    if (score >= 80) return t('tenant.health.status.healthy')
    if (score >= 60) return t('tenant.health.status.warning')
    if (score >= 40) return t('tenant.health.status.degraded')
    return t('tenant.health.status.critical')
  }

  const startAutoRefresh = () => {
    if (autoRefreshEnabled.value && !refreshInterval) {
      refreshInterval = setInterval(() => {
        const tenantIds = Array.from(healthMetrics.value.keys())
        if (tenantIds.length > 0) {
          fetchHealthMetrics(tenantIds)
        }
      }, refreshIntervalMs.value)
    }
  }

  const stopAutoRefresh = () => {
    if (refreshInterval) {
      clearInterval(refreshInterval)
      refreshInterval = null
    }
  }

  const exportHealthReport = async (format: 'json' | 'csv' | 'pdf' = 'json') => {
    const report = {
      generatedAt: new Date().toISOString(),
      systemOverview: systemOverview.value,
      tenantMetrics: Array.from(healthMetrics.value.values()),
      activeAlerts: alerts.value.filter(a => !a.resolvedAt),
      resolvedAlerts: resolvedAlerts.value,
      thresholds: thresholds.value
    }

    if (format === 'json') {
      const blob = new Blob([JSON.stringify(report, null, 2)], { type: 'application/json' })
      const url = URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = `tenant-health-report-${new Date().toISOString().split('T')[0]}.json`
      link.click()
      URL.revokeObjectURL(url)
    }

    return report
  }

  // Lifecycle
  onMounted(() => {
    if (autoRefreshEnabled.value) {
      startAutoRefresh()
    }
  })

  onUnmounted(() => {
    stopAutoRefresh()
  })

  return {
    // State
    healthMetrics,
    alerts,
    loading,
    error,
    lastUpdated,
    thresholds,
    autoRefreshEnabled,
    refreshIntervalMs,

    // Computed
    systemOverview,
    criticalAlerts,
    warningAlerts,
    acknowledgedAlerts,
    resolvedAlerts,
    unacknowledgedCount,
    tenantsWithIssues,

    // Methods
    fetchHealthMetrics,
    acknowledgeAlert,
    resolveAlert,
    acknowledgeAllAlerts,
    dismissAlert,
    updateThreshold,
    addCustomThreshold,
    removeThreshold,
    getHealthColor,
    getHealthStatus,
    startAutoRefresh,
    stopAutoRefresh,
    exportHealthReport
  }
}