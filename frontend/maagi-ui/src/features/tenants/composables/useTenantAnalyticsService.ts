import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'

export interface AnalyticsData {
  tenantGrowth: Array<{
    date: string
    total: number
    active: number
    new: number
  }>
  healthDistribution: Array<{
    range: string
    count: number
    percentage: number
  }>
  resourceUsage: Array<{
    resource: string
    used: number
    total: number
    percentage: number
  }>
  planDistribution: Array<{
    plan: string
    count: number
    percentage: number
    revenue: number
  }>
  activityHeatmap: Array<{
    hour: number
    day: number
    activity: number
  }>
}

export interface KeyMetric {
  key: string
  label: string
  value: string
  change: string
  changeType: 'increase' | 'decrease' | 'neutral'
  icon: any
  iconColor: string
}

export interface TopPerformingTenant {
  id: string
  name: string
  domain: string
  healthScore: number
  activeUsers: number
  maxUsers: number
}

export interface RecentActivity {
  id: string
  type: 'created' | 'updated' | 'suspended' | 'activated' | 'alert'
  description: string
  tenantName: string
  timestamp: string
}

export interface SystemAlert {
  id: string
  severity: 'critical' | 'warning' | 'info'
  title: string
  description: string
  timestamp: string
  acknowledged: boolean
}

export function useTenantAnalyticsService() {
  const { t } = useI18n()

  // State
  const analyticsData = ref<AnalyticsData | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  // Computed analytics data
  const keyMetrics = computed<KeyMetric[]>(() => {
    if (!analyticsData.value) return []

    return [
      {
        key: 'totalTenants',
        label: t('tenant.analytics.metrics.totalTenants'),
        value: '142',
        change: '+12.3%',
        changeType: 'increase',
        icon: 'BuildingOfficeIcon',
        iconColor: 'text-blue-600'
      },
      {
        key: 'activeTenants',
        label: t('tenant.analytics.metrics.activeTenants'),
        value: '127',
        change: '+8.1%',
        changeType: 'increase',
        icon: 'CheckCircleIcon',
        iconColor: 'text-green-600'
      },
      {
        key: 'averageHealth',
        label: t('tenant.analytics.metrics.averageHealth'),
        value: '84.2%',
        change: '+2.4%',
        changeType: 'increase',
        icon: 'HeartIcon',
        iconColor: 'text-red-600'
      },
      {
        key: 'totalUsers',
        label: t('tenant.analytics.metrics.totalUsers'),
        value: '3,247',
        change: '+15.6%',
        changeType: 'increase',
        icon: 'UsersIcon',
        iconColor: 'text-purple-600'
      }
    ]
  })

  const topPerformingTenants = computed<TopPerformingTenant[]>(() => [
    {
      id: '1',
      name: 'Agence Immobilière Dakar',
      domain: 'agence-dakar',
      healthScore: 96.5,
      activeUsers: 45,
      maxUsers: 50
    },
    {
      id: '2',
      name: 'Sénégal Properties',
      domain: 'senegal-properties',
      healthScore: 94.2,
      activeUsers: 32,
      maxUsers: 35
    },
    {
      id: '3',
      name: 'West Africa Real Estate',
      domain: 'wa-realestate',
      healthScore: 91.8,
      activeUsers: 28,
      maxUsers: 30
    },
    {
      id: '4',
      name: 'MAAGI Demo Corp',
      domain: 'maagi-demo',
      healthScore: 89.1,
      activeUsers: 18,
      maxUsers: 25
    },
    {
      id: '5',
      name: 'Atlantic Properties',
      domain: 'atlantic-prop',
      healthScore: 87.3,
      activeUsers: 15,
      maxUsers: 20
    }
  ])

  const recentActivities = computed<RecentActivity[]>(() => [
    {
      id: '1',
      type: 'created',
      description: t('tenant.analytics.activities.tenantCreated'),
      tenantName: 'New Africa Properties',
      timestamp: new Date(Date.now() - 1000 * 60 * 15).toISOString() // 15 minutes ago
    },
    {
      id: '2',
      type: 'updated',
      description: t('tenant.analytics.activities.planUpgraded'),
      tenantName: 'Agence Immobilière Dakar',
      timestamp: new Date(Date.now() - 1000 * 60 * 45).toISOString() // 45 minutes ago
    },
    {
      id: '3',
      type: 'alert',
      description: t('tenant.analytics.activities.healthAlert'),
      tenantName: 'Legacy Real Estate',
      timestamp: new Date(Date.now() - 1000 * 60 * 120).toISOString() // 2 hours ago
    },
    {
      id: '4',
      type: 'activated',
      description: t('tenant.analytics.activities.tenantActivated'),
      tenantName: 'Premium Properties Ltd',
      timestamp: new Date(Date.now() - 1000 * 60 * 180).toISOString() // 3 hours ago
    },
    {
      id: '5',
      type: 'suspended',
      description: t('tenant.analytics.activities.tenantSuspended'),
      tenantName: 'Inactive Corp',
      timestamp: new Date(Date.now() - 1000 * 60 * 360).toISOString() // 6 hours ago
    }
  ])

  const systemAlerts = computed<SystemAlert[]>(() => [
    {
      id: '1',
      severity: 'warning',
      title: t('tenant.analytics.alerts.highResourceUsage'),
      description: t('tenant.analytics.alerts.highResourceUsageDesc'),
      timestamp: new Date(Date.now() - 1000 * 60 * 30).toISOString(),
      acknowledged: false
    },
    {
      id: '2',
      severity: 'info',
      title: t('tenant.analytics.alerts.scheduledMaintenance'),
      description: t('tenant.analytics.alerts.scheduledMaintenanceDesc'),
      timestamp: new Date(Date.now() - 1000 * 60 * 120).toISOString(),
      acknowledged: false
    }
  ])

  // Methods
  const fetchAnalyticsData = async (timeRange: string) => {
    loading.value = true
    error.value = null

    try {
      // Simulate API call
      await new Promise(resolve => setTimeout(resolve, 1500))

      // Mock analytics data based on time range
      analyticsData.value = generateMockAnalyticsData(timeRange)
    } catch (err) {
      error.value = t('tenant.analytics.errors.fetchFailed')
      console.error('Failed to fetch analytics data:', err)
    } finally {
      loading.value = false
    }
  }

  const exportAnalyticsReport = async (timeRange: string) => {
    try {
      // Simulate export API call
      await new Promise(resolve => setTimeout(resolve, 2000))

      // Create and download mock CSV file
      const csvContent = generateAnalyticsCSV(timeRange)
      const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
      const link = document.createElement('a')
      const url = URL.createObjectURL(blob)

      link.setAttribute('href', url)
      link.setAttribute('download', `tenant-analytics-${timeRange}-${new Date().toISOString().split('T')[0]}.csv`)
      link.style.visibility = 'hidden'

      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
    } catch (err) {
      console.error('Failed to export analytics report:', err)
      throw err
    }
  }

  const acknowledgeAlert = async (alertId: string) => {
    try {
      // Simulate API call
      await new Promise(resolve => setTimeout(resolve, 500))

      // Update local state (in real app, this would be handled by the API)
      const alertIndex = systemAlerts.value.findIndex(alert => alert.id === alertId)
      if (alertIndex !== -1) {
        systemAlerts.value[alertIndex].acknowledged = true
      }
    } catch (err) {
      console.error('Failed to acknowledge alert:', err)
      throw err
    }
  }

  // Helper functions
  const generateMockAnalyticsData = (timeRange: string): AnalyticsData => {
    const days = timeRange === '7d' ? 7 : timeRange === '30d' ? 30 : timeRange === '90d' ? 90 : 365

    return {
      tenantGrowth: Array.from({ length: days }, (_, i) => {
        const date = new Date()
        date.setDate(date.getDate() - (days - 1 - i))

        return {
          date: date.toISOString().split('T')[0],
          total: 100 + Math.floor(Math.random() * 50) + i,
          active: 85 + Math.floor(Math.random() * 40) + i,
          new: Math.floor(Math.random() * 5)
        }
      }),

      healthDistribution: [
        { range: '90-100%', count: 45, percentage: 31.7 },
        { range: '80-89%', count: 38, percentage: 26.8 },
        { range: '70-79%', count: 32, percentage: 22.5 },
        { range: '60-69%', count: 18, percentage: 12.7 },
        { range: '0-59%', count: 9, percentage: 6.3 }
      ],

      resourceUsage: [
        { resource: 'CPU', used: 68, total: 100, percentage: 68 },
        { resource: 'Memory', used: 73, total: 100, percentage: 73 },
        { resource: 'Storage', used: 45, total: 100, percentage: 45 },
        { resource: 'Bandwidth', used: 82, total: 100, percentage: 82 }
      ],

      planDistribution: [
        { plan: 'Starter', count: 58, percentage: 40.8, revenue: 5800 },
        { plan: 'Professional', count: 52, percentage: 36.6, revenue: 15600 },
        { plan: 'Enterprise', count: 32, percentage: 22.6, revenue: 32000 }
      ],

      activityHeatmap: Array.from({ length: 7 }, (_, day) =>
        Array.from({ length: 24 }, (_, hour) => ({
          hour,
          day,
          activity: Math.floor(Math.random() * 100)
        }))
      ).flat()
    }
  }

  const generateAnalyticsCSV = (timeRange: string): string => {
    const headers = [
      'Metric',
      'Value',
      'Change',
      'Time Range'
    ]

    const rows = keyMetrics.value.map(metric => [
      metric.label,
      metric.value,
      metric.change,
      timeRange
    ])

    const csvRows = [headers, ...rows]
    return csvRows.map(row => row.map(cell => `"${cell}"`).join(',')).join('\n')
  }

  return {
    // State
    analyticsData,
    loading,
    error,

    // Computed
    keyMetrics,
    topPerformingTenants,
    recentActivities,
    systemAlerts,

    // Methods
    fetchAnalyticsData,
    exportAnalyticsReport,
    acknowledgeAlert
  }
}