<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white shadow">
      <div class="px-4 sm:px-6 lg:px-8">
        <div class="flex items-center justify-between h-16">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <ChartBarIcon class="h-8 w-8 text-primary-600" />
            </div>
            <div class="ml-4">
              <div class="text-lg font-medium text-gray-900">
                {{ $t('tenant.analytics.title') }}
              </div>
              <div class="text-sm text-gray-500">
                {{ $t('tenant.analytics.subtitle') }}
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-4">
            <!-- Time Range Selector -->
            <select
              v-model="selectedTimeRange"
              @change="handleTimeRangeChange"
              class="rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
            >
              <option value="7d">{{ $t('tenant.analytics.timeRange.last7Days') }}</option>
              <option value="30d">{{ $t('tenant.analytics.timeRange.last30Days') }}</option>
              <option value="90d">{{ $t('tenant.analytics.timeRange.last90Days') }}</option>
              <option value="1y">{{ $t('tenant.analytics.timeRange.lastYear') }}</option>
            </select>

            <!-- Export Button -->
            <button
              @click="exportReport"
              :disabled="loading"
              class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
            >
              <ArrowDownTrayIcon class="-ml-1 mr-2 h-4 w-4" />
              {{ $t('tenant.analytics.actions.export') }}
            </button>

            <!-- Refresh Button -->
            <button
              @click="refreshData"
              :disabled="loading"
              class="inline-flex items-center p-2 border border-gray-300 rounded-md shadow-sm bg-white text-sm font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              <ArrowPathIcon
                class="h-4 w-4"
                :class="{ 'animate-spin': loading }"
              />
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto py-6 sm:px-6 lg:px-8">
      <!-- Loading State -->
      <div v-if="loading && !analyticsData" class="text-center py-12">
        <div class="inline-flex items-center">
          <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-primary-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
          <span class="text-sm text-gray-600">{{ $t('tenant.analytics.loading') }}</span>
        </div>
      </div>

      <!-- Analytics Content -->
      <div v-else class="space-y-6">
        <!-- Key Metrics Row -->
        <div class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
          <div
            v-for="metric in keyMetrics"
            :key="metric.key"
            class="bg-white overflow-hidden shadow rounded-lg"
          >
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0">
                  <component
                    :is="metric.icon"
                    class="h-6 w-6"
                    :class="metric.iconColor"
                  />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 truncate">
                      {{ metric.label }}
                    </dt>
                    <dd>
                      <div class="text-lg font-medium text-gray-900">
                        {{ metric.value }}
                      </div>
                    </dd>
                  </dl>
                </div>
              </div>
            </div>
            <div class="bg-gray-50 px-5 py-3">
              <div class="text-sm">
                <span
                  class="font-medium"
                  :class="{
                    'text-green-600': metric.changeType === 'increase',
                    'text-red-600': metric.changeType === 'decrease',
                    'text-gray-500': metric.changeType === 'neutral'
                  }"
                >
                  {{ metric.change }}
                </span>
                <span class="text-gray-500 ml-1">{{ $t('tenant.analytics.comparedTo') }} {{ timeRangeLabel }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Charts Row -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <!-- Tenant Growth Chart -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-4 py-5 sm:px-6 border-b border-gray-200">
              <h3 class="text-lg leading-6 font-medium text-gray-900">
                {{ $t('tenant.analytics.charts.tenantGrowth.title') }}
              </h3>
              <p class="mt-1 text-sm text-gray-500">
                {{ $t('tenant.analytics.charts.tenantGrowth.description') }}
              </p>
            </div>
            <div class="p-6">
              <TenantGrowthChart
                :data="analyticsData?.tenantGrowth || []"
                :time-range="selectedTimeRange"
                :loading="loading"
              />
            </div>
          </div>

          <!-- Health Score Distribution -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-4 py-5 sm:px-6 border-b border-gray-200">
              <h3 class="text-lg leading-6 font-medium text-gray-900">
                {{ $t('tenant.analytics.charts.healthDistribution.title') }}
              </h3>
              <p class="mt-1 text-sm text-gray-500">
                {{ $t('tenant.analytics.charts.healthDistribution.description') }}
              </p>
            </div>
            <div class="p-6">
              <HealthDistributionChart
                :data="analyticsData?.healthDistribution || []"
                :loading="loading"
              />
            </div>
          </div>
        </div>

        <!-- Usage Statistics Row -->
        <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <!-- Resource Usage -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-4 py-5 sm:px-6 border-b border-gray-200">
              <h3 class="text-lg leading-6 font-medium text-gray-900">
                {{ $t('tenant.analytics.charts.resourceUsage.title') }}
              </h3>
            </div>
            <div class="p-6">
              <ResourceUsageChart
                :data="analyticsData?.resourceUsage || []"
                :loading="loading"
              />
            </div>
          </div>

          <!-- Plan Distribution -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-4 py-5 sm:px-6 border-b border-gray-200">
              <h3 class="text-lg leading-6 font-medium text-gray-900">
                {{ $t('tenant.analytics.charts.planDistribution.title') }}
              </h3>
            </div>
            <div class="p-6">
              <PlanDistributionChart
                :data="analyticsData?.planDistribution || []"
                :loading="loading"
              />
            </div>
          </div>

          <!-- Activity Heatmap -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-4 py-5 sm:px-6 border-b border-gray-200">
              <h3 class="text-lg leading-6 font-medium text-gray-900">
                {{ $t('tenant.analytics.charts.activityHeatmap.title') }}
              </h3>
            </div>
            <div class="p-6">
              <ActivityHeatmapChart
                :data="analyticsData?.activityHeatmap || []"
                :loading="loading"
              />
            </div>
          </div>
        </div>

        <!-- Detailed Analytics Tables -->
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <!-- Top Performing Tenants -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-4 py-5 sm:px-6 border-b border-gray-200">
              <div class="flex items-center justify-between">
                <h3 class="text-lg leading-6 font-medium text-gray-900">
                  {{ $t('tenant.analytics.tables.topPerforming.title') }}
                </h3>
                <button
                  @click="viewAllTenants"
                  class="text-sm font-medium text-primary-600 hover:text-primary-500"
                >
                  {{ $t('common.viewAll') }}
                </button>
              </div>
            </div>
            <div class="overflow-hidden">
              <table class="min-w-full divide-y divide-gray-200">
                <thead class="bg-gray-50">
                  <tr>
                    <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ $t('tenant.list.columns.organization') }}
                    </th>
                    <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ $t('tenant.analytics.tables.score') }}
                    </th>
                    <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ $t('tenant.analytics.tables.users') }}
                    </th>
                  </tr>
                </thead>
                <tbody class="bg-white divide-y divide-gray-200">
                  <tr
                    v-for="tenant in topPerformingTenants"
                    :key="tenant.id"
                    class="hover:bg-gray-50"
                  >
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="flex items-center">
                        <div class="flex-shrink-0 h-8 w-8">
                          <div class="h-8 w-8 rounded-full bg-primary-100 flex items-center justify-center">
                            <span class="text-xs font-medium text-primary-700">
                              {{ tenant.name.charAt(0).toUpperCase() }}
                            </span>
                          </div>
                        </div>
                        <div class="ml-4">
                          <div class="text-sm font-medium text-gray-900">
                            {{ tenant.name }}
                          </div>
                          <div class="text-sm text-gray-500">
                            {{ tenant.domain }}.maagi.com
                          </div>
                        </div>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="flex items-center">
                        <div class="text-sm text-gray-900">
                          {{ Math.round(tenant.healthScore) }}%
                        </div>
                        <div class="ml-2 w-16 bg-gray-200 rounded-full h-2">
                          <div
                            class="h-2 rounded-full"
                            :class="getHealthScoreColor(tenant.healthScore)"
                            :style="{ width: `${tenant.healthScore}%` }"
                          ></div>
                        </div>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                      {{ tenant.activeUsers }}/{{ tenant.maxUsers }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Recent Activity -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-4 py-5 sm:px-6 border-b border-gray-200">
              <h3 class="text-lg leading-6 font-medium text-gray-900">
                {{ $t('tenant.analytics.tables.recentActivity.title') }}
              </h3>
            </div>
            <div class="p-6">
              <div class="flow-root">
                <ul role="list" class="-mb-8">
                  <li
                    v-for="(activity, activityIdx) in recentActivities"
                    :key="activity.id"
                  >
                    <div class="relative pb-8">
                      <span
                        v-if="activityIdx !== recentActivities.length - 1"
                        class="absolute top-4 left-4 -ml-px h-full w-0.5 bg-gray-200"
                        aria-hidden="true"
                      />
                      <div class="relative flex space-x-3">
                        <div>
                          <span
                            class="h-8 w-8 rounded-full flex items-center justify-center ring-8 ring-white"
                            :class="getActivityTypeColor(activity.type)"
                          >
                            <component
                              :is="getActivityIcon(activity.type)"
                              class="h-4 w-4 text-white"
                            />
                          </span>
                        </div>
                        <div class="min-w-0 flex-1 pt-1.5 flex justify-between space-x-4">
                          <div>
                            <p class="text-sm text-gray-500">
                              {{ activity.description }}
                              <span class="font-medium text-gray-900">{{ activity.tenantName }}</span>
                            </p>
                          </div>
                          <div class="text-right text-sm whitespace-nowrap text-gray-500">
                            <time :datetime="activity.timestamp">
                              {{ formatRelativeTime(activity.timestamp) }}
                            </time>
                          </div>
                        </div>
                      </div>
                    </div>
                  </li>
                </ul>
              </div>
            </div>
          </div>
        </div>

        <!-- Alerts and Issues -->
        <div v-if="systemAlerts.length > 0" class="bg-white shadow rounded-lg">
          <div class="px-4 py-5 sm:px-6 border-b border-gray-200">
            <h3 class="text-lg leading-6 font-medium text-gray-900">
              {{ $t('tenant.analytics.alerts.title') }}
            </h3>
          </div>
          <div class="p-6">
            <div class="space-y-3">
              <div
                v-for="alert in systemAlerts"
                :key="alert.id"
                class="flex items-start space-x-3 p-4 rounded-lg"
                :class="getAlertBackgroundClass(alert.severity)"
              >
                <div class="flex-shrink-0">
                  <component
                    :is="getAlertIcon(alert.severity)"
                    class="h-5 w-5"
                    :class="getAlertIconClass(alert.severity)"
                  />
                </div>
                <div class="min-w-0 flex-1">
                  <p class="text-sm font-medium" :class="getAlertTextClass(alert.severity)">
                    {{ alert.title }}
                  </p>
                  <p class="mt-1 text-sm" :class="getAlertDescriptionClass(alert.severity)">
                    {{ alert.description }}
                  </p>
                  <div class="mt-2 flex items-center space-x-4">
                    <span class="text-xs" :class="getAlertDescriptionClass(alert.severity)">
                      {{ formatRelativeTime(alert.timestamp) }}
                    </span>
                    <button
                      @click="acknowledgeAlert(alert.id)"
                      class="text-xs font-medium underline"
                      :class="getAlertActionClass(alert.severity)"
                    >
                      {{ $t('tenant.analytics.alerts.acknowledge') }}
                    </button>
                  </div>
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
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  ChartBarIcon,
  ArrowDownTrayIcon,
  ArrowPathIcon,
  UsersIcon,
  ServerIcon,
  HeartIcon,
  CursorArrowRaysIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon,
  XCircleIcon,
  PlusIcon,
  ClockIcon,
  CogIcon
} from '@heroicons/vue/24/outline'
import TenantGrowthChart from '../components/analytics/TenantGrowthChart.vue'
import HealthDistributionChart from '../components/analytics/HealthDistributionChart.vue'
import ResourceUsageChart from '../components/analytics/ResourceUsageChart.vue'
import PlanDistributionChart from '../components/analytics/PlanDistributionChart.vue'
import ActivityHeatmapChart from '../components/analytics/ActivityHeatmapChart.vue'
import { useTenantAnalyticsService } from '../composables/useTenantAnalyticsService'

const { t } = useI18n()
const router = useRouter()

// State
const selectedTimeRange = ref('30d')
const loading = ref(false)

// Service
const {
  analyticsData,
  keyMetrics,
  topPerformingTenants,
  recentActivities,
  systemAlerts,
  fetchAnalyticsData,
  exportAnalyticsReport,
  acknowledgeAlert: acknowledgeSystemAlert
} = useTenantAnalyticsService()

// Computed
const timeRangeLabel = computed(() => {
  const labels = {
    '7d': t('tenant.analytics.timeRange.previousWeek'),
    '30d': t('tenant.analytics.timeRange.previousMonth'),
    '90d': t('tenant.analytics.timeRange.previous3Months'),
    '1y': t('tenant.analytics.timeRange.previousYear')
  }
  return labels[selectedTimeRange.value as keyof typeof labels]
})

// Methods
const handleTimeRangeChange = async () => {
  await refreshData()
}

const refreshData = async () => {
  loading.value = true
  try {
    await fetchAnalyticsData(selectedTimeRange.value)
  } finally {
    loading.value = false
  }
}

const exportReport = async () => {
  try {
    await exportAnalyticsReport(selectedTimeRange.value)
  } catch (error) {
    console.error('Export failed:', error)
  }
}

const viewAllTenants = () => {
  router.push({ name: 'tenant-operations-center' })
}

const acknowledgeAlert = async (alertId: string) => {
  try {
    await acknowledgeSystemAlert(alertId)
  } catch (error) {
    console.error('Failed to acknowledge alert:', error)
  }
}

// Utility methods
const getHealthScoreColor = (score: number) => {
  if (score >= 80) return 'bg-green-500'
  if (score >= 60) return 'bg-yellow-500'
  return 'bg-red-500'
}

const getActivityTypeColor = (type: string) => {
  const colors = {
    created: 'bg-green-500',
    updated: 'bg-blue-500',
    suspended: 'bg-red-500',
    activated: 'bg-green-500',
    alert: 'bg-yellow-500'
  }
  return colors[type as keyof typeof colors] || 'bg-gray-500'
}

const getActivityIcon = (type: string) => {
  const icons = {
    created: PlusIcon,
    updated: CogIcon,
    suspended: XCircleIcon,
    activated: CheckCircleIcon,
    alert: ExclamationTriangleIcon
  }
  return icons[type as keyof typeof icons] || ClockIcon
}

const getAlertBackgroundClass = (severity: string) => {
  const classes = {
    critical: 'bg-red-50 border border-red-200',
    warning: 'bg-yellow-50 border border-yellow-200',
    info: 'bg-blue-50 border border-blue-200'
  }
  return classes[severity as keyof typeof classes] || 'bg-gray-50 border border-gray-200'
}

const getAlertIcon = (severity: string) => {
  const icons = {
    critical: XCircleIcon,
    warning: ExclamationTriangleIcon,
    info: CheckCircleIcon
  }
  return icons[severity as keyof typeof icons] || CheckCircleIcon
}

const getAlertIconClass = (severity: string) => {
  const classes = {
    critical: 'text-red-500',
    warning: 'text-yellow-500',
    info: 'text-blue-500'
  }
  return classes[severity as keyof typeof classes] || 'text-gray-500'
}

const getAlertTextClass = (severity: string) => {
  const classes = {
    critical: 'text-red-800',
    warning: 'text-yellow-800',
    info: 'text-blue-800'
  }
  return classes[severity as keyof typeof classes] || 'text-gray-800'
}

const getAlertDescriptionClass = (severity: string) => {
  const classes = {
    critical: 'text-red-600',
    warning: 'text-yellow-600',
    info: 'text-blue-600'
  }
  return classes[severity as keyof typeof classes] || 'text-gray-600'
}

const getAlertActionClass = (severity: string) => {
  const classes = {
    critical: 'text-red-700 hover:text-red-600',
    warning: 'text-yellow-700 hover:text-yellow-600',
    info: 'text-blue-700 hover:text-blue-600'
  }
  return classes[severity as keyof typeof classes] || 'text-gray-700 hover:text-gray-600'
}

const formatRelativeTime = (timestamp: string) => {
  const now = new Date()
  const time = new Date(timestamp)
  const diffInSeconds = Math.floor((now.getTime() - time.getTime()) / 1000)

  if (diffInSeconds < 60) return t('common.time.now')
  if (diffInSeconds < 3600) return t('common.time.minutesAgo', { minutes: Math.floor(diffInSeconds / 60) })
  if (diffInSeconds < 86400) return t('common.time.hoursAgo', { hours: Math.floor(diffInSeconds / 3600) })
  return t('common.time.daysAgo', { days: Math.floor(diffInSeconds / 86400) })
}

// Auto-refresh every 5 minutes
let refreshInterval: NodeJS.Timeout

onMounted(async () => {
  await refreshData()

  refreshInterval = setInterval(async () => {
    await refreshData()
  }, 300000) // 5 minutes
})

onUnmounted(() => {
  if (refreshInterval) {
    clearInterval(refreshInterval)
  }
})
</script>