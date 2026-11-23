<template>
  <div class="min-h-screen bg-gray-50" data-testid="system-overview">
    <!-- Header -->
    <div class="bg-white shadow-sm border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between items-center py-6">
          <div>
            <h1 class="text-2xl font-bold text-gray-900">
              {{ $t('navigation.systemOverview') }}
            </h1>
            <p class="mt-1 text-sm text-gray-600">
              {{ $t('admin.systemOverview.subtitle') }}
            </p>
          </div>
          <div class="flex items-center space-x-4">
            <!-- Last Updated Indicator -->
            <div v-if="lastUpdated && !error" class="text-xs text-gray-500">
              {{ $t('admin.systemOverview.lastUpdated') }}: {{ formatTime(lastUpdated.toISOString()) }}
            </div>

            <!-- Error Indicator -->
            <div v-if="error" class="flex items-center text-xs text-red-600">
              <ExclamationCircleIcon class="h-4 w-4 mr-1" />
              {{ error }}
            </div>

            <button
              @click="refreshData"
              class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors duration-200"
              :disabled="loading"
            >
              <ArrowPathIcon class="h-4 w-4 mr-2" :class="{ 'animate-spin': loading }" />
              {{ $t('common.actions.refresh') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- Loading State -->
      <div v-if="loading && !systemStats.totalOrganizations" class="space-y-6">
        <div class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4 mb-8">
          <div v-for="i in 4" :key="i" class="bg-white overflow-hidden shadow rounded-lg">
            <div class="p-5">
              <div class="animate-pulse flex items-center">
                <div class="flex-shrink-0">
                  <div class="h-6 w-6 bg-gray-200 rounded"></div>
                </div>
                <div class="ml-5 flex-1">
                  <div class="h-4 bg-gray-200 rounded w-3/4 mb-2"></div>
                  <div class="h-6 bg-gray-200 rounded w-1/2"></div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- System Stats Grid -->
      <div v-else class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4 mb-8">
        <!-- Total Organizations -->
        <div class="bg-white overflow-hidden shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <BuildingOfficeIcon class="h-6 w-6 text-gray-400" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 truncate">
                    {{ $t('admin.systemOverview.stats.totalOrganizations') }}
                  </dt>
                  <dd class="text-lg font-medium text-gray-900">
                    {{ systemStats.totalOrganizations }}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <!-- Total Users -->
        <div class="bg-white overflow-hidden shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <UsersIcon class="h-6 w-6 text-gray-400" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 truncate">
                    {{ $t('admin.systemOverview.stats.totalUsers') }}
                  </dt>
                  <dd class="text-lg font-medium text-gray-900">
                    {{ systemStats.totalUsers }}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <!-- Active Sessions -->
        <div class="bg-white overflow-hidden shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <GlobeAltIcon class="h-6 w-6 text-gray-400" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 truncate">
                    {{ $t('admin.systemOverview.stats.activeSessions') }}
                  </dt>
                  <dd class="text-lg font-medium text-gray-900">
                    {{ systemStats.activeSessions }}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <!-- System Health -->
        <div class="bg-white overflow-hidden shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <HeartIcon class="h-6 w-6" :class="getHealthIconClass(systemStats.systemHealth)" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 truncate">
                    {{ $t('admin.systemOverview.stats.systemHealth') }}
                  </dt>
                  <dd class="text-lg font-medium" :class="getHealthTextClass(systemStats.systemHealth)">
                    {{ $t(`admin.systemOverview.health.${systemStats.systemHealth}`) }}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Charts Row -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-8 mb-8">
        <!-- User Growth Chart -->
        <div class="bg-white shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
          <div class="px-4 py-5 sm:p-6">
            <h3 class="text-lg leading-6 font-medium text-gray-900 mb-4">
              {{ $t('admin.systemOverview.charts.userGrowth') }}
            </h3>
            <div class="h-64 flex items-center justify-center bg-gray-50 rounded-lg">
              <ChartBarIcon class="h-16 w-16 text-gray-300" />
              <span class="ml-4 text-gray-500">{{ $t('admin.systemOverview.charts.placeholder') }}</span>
            </div>
          </div>
        </div>

        <!-- System Performance -->
        <div class="bg-white shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
          <div class="px-4 py-5 sm:p-6">
            <h3 class="text-lg leading-6 font-medium text-gray-900 mb-4">
              {{ $t('admin.systemOverview.charts.systemPerformance') }}
            </h3>
            <div class="space-y-4">
              <!-- CPU Usage -->
              <div>
                <div class="flex justify-between text-sm text-gray-600">
                  <span>{{ $t('admin.systemOverview.performance.cpu') }}</span>
                  <span>{{ systemStats.performance.cpu }}%</span>
                </div>
                <div class="mt-1 w-full bg-gray-200 rounded-full h-2">
                  <div
                    class="h-2 rounded-full transition-all duration-300"
                    :class="getPerformanceBarClass(systemStats.performance.cpu)"
                    :style="{ width: `${systemStats.performance.cpu}%` }"
                  ></div>
                </div>
              </div>

              <!-- Memory Usage -->
              <div>
                <div class="flex justify-between text-sm text-gray-600">
                  <span>{{ $t('admin.systemOverview.performance.memory') }}</span>
                  <span>{{ systemStats.performance.memory }}%</span>
                </div>
                <div class="mt-1 w-full bg-gray-200 rounded-full h-2">
                  <div
                    class="h-2 rounded-full transition-all duration-300"
                    :class="getPerformanceBarClass(systemStats.performance.memory)"
                    :style="{ width: `${systemStats.performance.memory}%` }"
                  ></div>
                </div>
              </div>

              <!-- Database -->
              <div>
                <div class="flex justify-between text-sm text-gray-600">
                  <span>{{ $t('admin.systemOverview.performance.database') }}</span>
                  <span>{{ systemStats.performance.database }}%</span>
                </div>
                <div class="mt-1 w-full bg-gray-200 rounded-full h-2">
                  <div
                    class="h-2 rounded-full transition-all duration-300"
                    :class="getPerformanceBarClass(systemStats.performance.database)"
                    :style="{ width: `${systemStats.performance.database}%` }"
                  ></div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Recent Activity and System Alerts -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
        <!-- Recent Activity -->
        <div class="bg-white shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
          <div class="px-4 py-5 sm:p-6">
            <h3 class="text-lg leading-6 font-medium text-gray-900 mb-4">
              {{ $t('admin.systemOverview.recentActivity.title') }}
            </h3>
            <div class="space-y-3">
              <div v-for="activity in recentActivities" :key="activity.id" class="flex items-start space-x-3">
                <div class="flex-shrink-0">
                  <div class="w-2 h-2 bg-primary-500 rounded-full mt-2"></div>
                </div>
                <div class="flex-1 min-w-0">
                  <p class="text-sm text-gray-900">{{ activity.description }}</p>
                  <p class="text-xs text-gray-500">{{ formatTime(activity.timestamp) }}</p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- System Alerts -->
        <div class="bg-white shadow-md rounded-lg transition-shadow duration-300 hover:shadow-lg">
          <div class="px-4 py-5 sm:p-6">
            <h3 class="text-lg leading-6 font-medium text-gray-900 mb-4">
              {{ $t('admin.systemOverview.systemAlerts.title') }}
            </h3>
            <div v-if="systemAlerts.length === 0" class="text-center py-4">
              <CheckCircleIcon class="mx-auto h-8 w-8 text-green-400" />
              <p class="mt-2 text-sm text-gray-500">
                {{ $t('admin.systemOverview.systemAlerts.noAlerts') }}
              </p>
            </div>
            <div v-else class="space-y-3">
              <div
                v-for="alert in systemAlerts"
                :key="alert.id"
                class="flex items-start space-x-3 p-3 rounded-lg"
                :class="getAlertBgClass(alert.severity)"
              >
                <div class="flex-shrink-0">
                  <component :is="getAlertIcon(alert.severity)" class="h-5 w-5" :class="getAlertIconClass(alert.severity)" />
                </div>
                <div class="flex-1 min-w-0">
                  <p class="text-sm font-medium text-gray-900">{{ alert.title }}</p>
                  <p class="text-xs text-gray-500">{{ alert.message }}</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  BuildingOfficeIcon,
  UsersIcon,
  GlobeAltIcon,
  HeartIcon,
  ChartBarIcon,
  ArrowPathIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon,
  XCircleIcon,
  ExclamationCircleIcon
} from '@heroicons/vue/24/outline'
import { useSystemStats, type SystemStats, type SystemActivity, type SystemAlert } from '@/features/admin/services/systemStatsService'
import { useRealTimeMetrics } from '@/features/tenants/services/realTimeMetricsService'

const { t } = useI18n()
const systemStatsService = useSystemStats()
const realTimeMetrics = useRealTimeMetrics()

// Reactive state
const loading = ref(false)
const error = ref<string | null>(null)
const lastUpdated = ref<Date | null>(null)
const systemStats = ref<SystemStats>({
  totalOrganizations: 0,
  totalUsers: 0,
  activeSessions: 0,
  systemHealth: 'healthy',
  performance: {
    cpu: 0,
    memory: 0,
    database: 0
  }
})

const recentActivities = ref<SystemActivity[]>([])
const systemAlerts = ref<SystemAlert[]>([])

// Real-time metrics subscription
let unsubscribeFromMetrics: (() => void) | null = null

// Methods
const loadSystemData = async () => {
  loading.value = true
  error.value = null

  try {
    // Load all system data in parallel
    const [stats, activities, alerts] = await Promise.all([
      systemStatsService.getSystemStats(),
      systemStatsService.getRecentActivities(),
      systemStatsService.getSystemAlerts()
    ])

    systemStats.value = stats
    recentActivities.value = activities
    systemAlerts.value = alerts
    lastUpdated.value = new Date()

    console.log('✅ System data loaded successfully')
  } catch (err: any) {
    error.value = err.message || 'Failed to load system data'
    console.error('❌ Failed to load system data:', err)
  } finally {
    loading.value = false
  }
}

const refreshData = async () => {
  loading.value = true
  error.value = null

  try {
    // Force refresh from backend
    const [stats, activities, alerts] = await Promise.all([
      systemStatsService.refreshSystemStats(),
      systemStatsService.getRecentActivities(),
      systemStatsService.getSystemAlerts()
    ])

    systemStats.value = stats
    recentActivities.value = activities
    systemAlerts.value = alerts
    lastUpdated.value = new Date()

    console.log('🔄 System data refreshed successfully')
  } catch (err: any) {
    error.value = err.message || 'Failed to refresh system data'
    console.error('❌ Failed to refresh system data:', err)
  } finally {
    loading.value = false
  }
}

const subscribeToRealTimeUpdates = () => {
  // Connect to real-time metrics
  realTimeMetrics.connect()

  // Subscribe to system performance updates
  unsubscribeFromMetrics = realTimeMetrics.subscribe('system_performance', (update) => {
    console.log('📊 Real-time system performance update:', update.data)

    // Update performance metrics with real-time data
    if (update.data && systemStats.value) {
      systemStats.value.performance.cpu = Math.round(update.data.response_time / 10)
      systemStats.value.performance.memory = Math.round(update.data.throughput / 50)
      systemStats.value.performance.database = Math.round(100 - update.data.error_rate * 1000)
      systemStats.value.activeSessions = update.data.active_sessions || systemStats.value.activeSessions

      // Update system health based on performance
      const avgPerformance = (
        systemStats.value.performance.cpu +
        systemStats.value.performance.memory +
        systemStats.value.performance.database
      ) / 3

      if (avgPerformance >= 80) {
        systemStats.value.systemHealth = 'healthy'
      } else if (avgPerformance >= 60) {
        systemStats.value.systemHealth = 'warning'
      } else {
        systemStats.value.systemHealth = 'critical'
      }

      lastUpdated.value = new Date()
    }
  })
}

const getHealthIconClass = (health: string): string => {
  const classes = {
    healthy: 'text-green-500',
    warning: 'text-yellow-500',
    critical: 'text-red-500'
  }
  return classes[health as keyof typeof classes] || 'text-gray-400'
}

const getHealthTextClass = (health: string): string => {
  const classes = {
    healthy: 'text-green-600',
    warning: 'text-yellow-600',
    critical: 'text-red-600'
  }
  return classes[health as keyof typeof classes] || 'text-gray-600'
}

const getPerformanceBarClass = (value: number): string => {
  if (value >= 80) return 'bg-red-500'
  if (value >= 60) return 'bg-yellow-500'
  return 'bg-green-500'
}

const getAlertBgClass = (severity: string): string => {
  const classes = {
    info: 'bg-blue-50',
    warning: 'bg-yellow-50',
    critical: 'bg-red-50'
  }
  return classes[severity as keyof typeof classes] || 'bg-gray-50'
}

const getAlertIconClass = (severity: string): string => {
  const classes = {
    info: 'text-blue-400',
    warning: 'text-yellow-400',
    critical: 'text-red-400'
  }
  return classes[severity as keyof typeof classes] || 'text-gray-400'
}

const getAlertIcon = (severity: string) => {
  const icons = {
    info: CheckCircleIcon,
    warning: ExclamationTriangleIcon,
    critical: XCircleIcon
  }
  return icons[severity as keyof typeof icons] || CheckCircleIcon
}

const formatTime = (timestamp: string): string => {
  return new Date(timestamp).toLocaleString()
}

// Lifecycle
onMounted(async () => {
  await loadSystemData()
  subscribeToRealTimeUpdates()
})

onUnmounted(() => {
  // Clean up real-time subscriptions
  if (unsubscribeFromMetrics) {
    unsubscribeFromMetrics()
  }
  realTimeMetrics.disconnect()
})
</script>