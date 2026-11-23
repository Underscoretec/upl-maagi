<!--
  Platform Analytics Dashboard Component

  Comprehensive analytics overview for MAAGI platform administrators.
  Displays growth metrics, tenant distribution, usage statistics, and platform trends.

  Features:
  - Real-time data updates with configurable refresh intervals
  - Period selection (7d, 30d, 90d, 1y)
  - Export functionality (JSON, CSV)
  - Responsive grid layout
  - Loading states and error handling
  - Role-based access control
-->
<template>
  <div class="platform-analytics-dashboard">
    <!-- Dashboard Header -->
    <div class="dashboard-header mb-6 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-gray-900 dark:text-white">
          {{ tr('analytics.platform.title') }}
        </h1>
        <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">
          {{ tr('analytics.platform.subtitle') }}
        </p>
      </div>

      <!-- Header Actions -->
      <div class="flex flex-wrap items-center gap-3">
        <!-- Period Selector -->
        <div class="flex items-center gap-2">
          <label for="period-select" class="text-sm font-medium text-gray-700 dark:text-gray-300">
            {{ tr('analytics.period') }}:
          </label>
          <select
            id="period-select"
            v-model="selectedPeriod"
            class="rounded-md border-gray-300 text-sm focus:border-blue-500 focus:ring-blue-500 dark:bg-gray-700 dark:border-gray-600 dark:text-white"
            :disabled="isLoading"
            @change="loadAnalytics"
          >
            <option value="7d">{{ tr('analytics.periods.7d') }}</option>
            <option value="30d">{{ tr('analytics.periods.30d') }}</option>
            <option value="90d">{{ tr('analytics.periods.90d') }}</option>
            <option value="1y">{{ tr('analytics.periods.1y') }}</option>
          </select>
        </div>

        <!-- Auto-refresh Toggle -->
        <button
          type="button"
          :class="[
            'inline-flex items-center gap-2 px-3 py-2 text-sm font-medium rounded-md transition-colors',
            autoRefresh
              ? 'bg-green-100 text-green-800 hover:bg-green-200 dark:bg-green-900 dark:text-green-200'
              : 'bg-gray-100 text-gray-700 hover:bg-gray-200 dark:bg-gray-700 dark:text-gray-300'
          ]"
          :disabled="isLoading"
          @click="toggleAutoRefresh"
          :aria-pressed="autoRefresh"
          :aria-label="tr('analytics.autoRefresh')"
        >
          <Icon :name="autoRefresh ? 'check-circle' : 'clock'" size="sm" />
          <span>{{ tr('analytics.autoRefresh') }}</span>
        </button>

        <!-- Manual Refresh -->
        <button
          type="button"
          class="inline-flex items-center gap-2 px-3 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 dark:bg-gray-800 dark:text-gray-300 dark:border-gray-600 dark:hover:bg-gray-700"
          :disabled="isLoading"
          @click="loadAnalytics"
          :aria-label="tr('actions.refresh')"
        >
          <Icon :name="isLoading ? 'refresh-cw' : 'refresh-cw'" size="sm" :class="{ 'animate-spin': isLoading }" />
          <span>{{ tr('actions.refresh') }}</span>
        </button>

        <!-- Export Button -->
        <button
          type="button"
          class="inline-flex items-center gap-2 px-3 py-2 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-700 dark:bg-blue-700 dark:hover:bg-blue-600"
          :disabled="isLoading || !analyticsData"
          @click="showExportModal = true"
          :aria-label="tr('actions.export')"
        >
          <Icon name="download" size="sm" />
          <span>{{ tr('actions.export') }}</span>
        </button>
      </div>
    </div>

    <!-- Error State -->
    <div
      v-if="error && !isLoading"
      class="mb-6 p-4 bg-red-50 border border-red-200 rounded-lg dark:bg-red-900/20 dark:border-red-800"
      role="alert"
    >
      <div class="flex items-start gap-3">
        <Icon name="alert-triangle" size="md" class="text-red-600 dark:text-red-400 flex-shrink-0 mt-0.5" />
        <div class="flex-1">
          <h3 class="text-sm font-medium text-red-800 dark:text-red-200">
            {{ tr('errors.loadFailed') }}
          </h3>
          <p class="mt-1 text-sm text-red-700 dark:text-red-300">{{ error }}</p>
          <button
            type="button"
            class="mt-2 text-sm font-medium text-red-600 hover:text-red-800 dark:text-red-400 dark:hover:text-red-300"
            @click="loadAnalytics"
          >
            {{ tr('actions.retry') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading && !analyticsData" class="space-y-6">
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div v-for="i in 4" :key="i" class="bg-white dark:bg-gray-800 rounded-lg shadow p-6 animate-pulse">
          <div class="h-4 bg-gray-200 dark:bg-gray-700 rounded w-1/2 mb-4"></div>
          <div class="h-8 bg-gray-200 dark:bg-gray-700 rounded w-3/4"></div>
        </div>
      </div>
    </div>

    <!-- Analytics Content -->
    <div v-else-if="analyticsData" class="space-y-6">
      <!-- Overview Cards Section -->
      <section aria-labelledby="overview-heading">
        <h2 id="overview-heading" class="sr-only">{{ tr('analytics.overview.title') }}</h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          <!-- Total Tenants -->
          <div class="bg-white dark:bg-gray-800 rounded-lg shadow p-6">
            <div class="flex items-center justify-between">
              <div class="flex-1">
                <p class="text-sm font-medium text-gray-600 dark:text-gray-400">
                  {{ tr('analytics.metrics.totalTenants') }}
                </p>
                <p class="mt-2 text-3xl font-bold text-gray-900 dark:text-white">
                  {{ formatNumber(analyticsData.platform_trends?.average_score || 0) }}
                </p>
              </div>
              <div class="p-3 bg-blue-100 dark:bg-blue-900 rounded-lg">
                <Icon name="building" size="lg" class="text-blue-600 dark:text-blue-300" />
              </div>
            </div>
            <div v-if="analyticsData.growth_metrics" class="mt-4 flex items-center gap-2">
              <Icon
                :name="(analyticsData.growth_metrics.tenant_growth.growth_rate || 0) >= 0 ? 'trending-up' : 'trending-down'"
                size="sm"
                :class="(analyticsData.growth_metrics.tenant_growth.growth_rate || 0) >= 0 ? 'text-green-600' : 'text-red-600'"
              />
              <span
                :class="[
                  'text-sm font-medium',
                  (analyticsData.growth_metrics.tenant_growth.growth_rate || 0) >= 0 ? 'text-green-600' : 'text-red-600'
                ]"
              >
                {{ formatPercentage(analyticsData.growth_metrics.tenant_growth.growth_rate || 0) }}
              </span>
              <span class="text-sm text-gray-600 dark:text-gray-400">
                {{ tr('analytics.vsLastPeriod') }}
              </span>
            </div>
          </div>

          <!-- Active Users -->
          <div class="bg-white dark:bg-gray-800 rounded-lg shadow p-6">
            <div class="flex items-center justify-between">
              <div class="flex-1">
                <p class="text-sm font-medium text-gray-600 dark:text-gray-400">
                  {{ tr('analytics.metrics.activeUsers') }}
                </p>
                <p class="mt-2 text-3xl font-bold text-gray-900 dark:text-white">
                  {{ formatNumber(analyticsData.usage_statistics?.active_users?.monthly_average || 0) }}
                </p>
              </div>
              <div class="p-3 bg-green-100 dark:bg-green-900 rounded-lg">
                <Icon name="users" size="lg" class="text-green-600 dark:text-green-300" />
              </div>
            </div>
            <div v-if="analyticsData.growth_metrics" class="mt-4 flex items-center gap-2">
              <Icon
                :name="(analyticsData.growth_metrics.user_growth.growth_rate || 0) >= 0 ? 'trending-up' : 'trending-down'"
                size="sm"
                :class="(analyticsData.growth_metrics.user_growth.growth_rate || 0) >= 0 ? 'text-green-600' : 'text-red-600'"
              />
              <span
                :class="[
                  'text-sm font-medium',
                  (analyticsData.growth_metrics.user_growth.growth_rate || 0) >= 0 ? 'text-green-600' : 'text-red-600'
                ]"
              >
                {{ formatPercentage(analyticsData.growth_metrics.user_growth.growth_rate || 0) }}
              </span>
              <span class="text-sm text-gray-600 dark:text-gray-400">
                {{ tr('analytics.vsLastPeriod') }}
              </span>
            </div>
          </div>

          <!-- Total Properties -->
          <div class="bg-white dark:bg-gray-800 rounded-lg shadow p-6">
            <div class="flex items-center justify-between">
              <div class="flex-1">
                <p class="text-sm font-medium text-gray-600 dark:text-gray-400">
                  {{ tr('analytics.metrics.totalProperties') }}
                </p>
                <p class="mt-2 text-3xl font-bold text-gray-900 dark:text-white">
                  {{ formatNumber(analyticsData.usage_statistics?.properties?.total_count || 0) }}
                </p>
              </div>
              <div class="p-3 bg-purple-100 dark:bg-purple-900 rounded-lg">
                <Icon name="building-storefront" size="lg" class="text-purple-600 dark:text-purple-300" />
              </div>
            </div>
            <div v-if="analyticsData.growth_metrics" class="mt-4 flex items-center gap-2">
              <Icon
                :name="(analyticsData.growth_metrics.property_growth.growth_rate || 0) >= 0 ? 'trending-up' : 'trending-down'"
                size="sm"
                :class="(analyticsData.growth_metrics.property_growth.growth_rate || 0) >= 0 ? 'text-green-600' : 'text-red-600'"
              />
              <span
                :class="[
                  'text-sm font-medium',
                  (analyticsData.growth_metrics.property_growth.growth_rate || 0) >= 0 ? 'text-green-600' : 'text-red-600'
                ]"
              >
                {{ formatPercentage(analyticsData.growth_metrics.property_growth.growth_rate || 0) }}
              </span>
              <span class="text-sm text-gray-600 dark:text-gray-400">
                {{ tr('analytics.vsLastPeriod') }}
              </span>
            </div>
          </div>

          <!-- Active Leases -->
          <div class="bg-white dark:bg-gray-800 rounded-lg shadow p-6">
            <div class="flex items-center justify-between">
              <div class="flex-1">
                <p class="text-sm font-medium text-gray-600 dark:text-gray-400">
                  {{ tr('analytics.metrics.activeLeases') }}
                </p>
                <p class="mt-2 text-3xl font-bold text-gray-900 dark:text-white">
                  {{ formatNumber(analyticsData.usage_statistics?.leases?.active_count || 0) }}
                </p>
              </div>
              <div class="p-3 bg-yellow-100 dark:bg-yellow-900 rounded-lg">
                <Icon name="document-text" size="lg" class="text-yellow-600 dark:text-yellow-300" />
              </div>
            </div>
            <div class="mt-4">
              <p class="text-sm text-gray-600 dark:text-gray-400">
                {{ formatNumber(analyticsData.usage_statistics?.leases?.average_per_tenant || 0) }}
                {{ tr('analytics.metrics.avgPerTenant') }}
              </p>
            </div>
          </div>
        </div>
      </section>

      <!-- Growth Metrics Section -->
      <section v-if="analyticsData.growth_metrics" aria-labelledby="growth-heading">
        <GrowthMetricsCard :growth-metrics="analyticsData.growth_metrics" :period="selectedPeriod" />
      </section>

      <!-- Distribution and Usage Section -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <!-- Tenant Distribution -->
        <section v-if="analyticsData.tenant_distribution" aria-labelledby="distribution-heading">
          <TenantDistributionChart :distribution="analyticsData.tenant_distribution" />
        </section>

        <!-- Usage Statistics -->
        <section v-if="analyticsData.usage_statistics" aria-labelledby="usage-heading">
          <UsageStatisticsPanel :usage-stats="analyticsData.usage_statistics" />
        </section>
      </div>

      <!-- Platform Trends Summary -->
      <section v-if="analyticsData.platform_trends" aria-labelledby="trends-heading" class="bg-white dark:bg-gray-800 rounded-lg shadow p-6">
        <h2 id="trends-heading" class="text-lg font-semibold text-gray-900 dark:text-white mb-4">
          {{ tr('analytics.platformTrends.title') }}
        </h2>
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-5 gap-4">
          <!-- Performance -->
          <div class="text-center p-4 bg-gray-50 dark:bg-gray-700 rounded-lg">
            <p class="text-sm font-medium text-gray-600 dark:text-gray-400">
              {{ tr('analytics.dimensions.performance') }}
            </p>
            <p class="mt-2 text-2xl font-bold text-gray-900 dark:text-white">
              {{ formatScore(analyticsData.platform_trends.dimensional_averages?.performance || 0) }}
            </p>
          </div>
          <!-- Resources -->
          <div class="text-center p-4 bg-gray-50 dark:bg-gray-700 rounded-lg">
            <p class="text-sm font-medium text-gray-600 dark:text-gray-400">
              {{ tr('analytics.dimensions.resources') }}
            </p>
            <p class="mt-2 text-2xl font-bold text-gray-900 dark:text-white">
              {{ formatScore(analyticsData.platform_trends.dimensional_averages?.resources || 0) }}
            </p>
          </div>
          <!-- Activity -->
          <div class="text-center p-4 bg-gray-50 dark:bg-gray-700 rounded-lg">
            <p class="text-sm font-medium text-gray-600 dark:text-gray-400">
              {{ tr('analytics.dimensions.activity') }}
            </p>
            <p class="mt-2 text-2xl font-bold text-gray-900 dark:text-white">
              {{ formatScore(analyticsData.platform_trends.dimensional_averages?.activity || 0) }}
            </p>
          </div>
          <!-- Security -->
          <div class="text-center p-4 bg-gray-50 dark:bg-gray-700 rounded-lg">
            <p class="text-sm font-medium text-gray-600 dark:text-gray-400">
              {{ tr('analytics.dimensions.security') }}
            </p>
            <p class="mt-2 text-2xl font-bold text-gray-900 dark:text-white">
              {{ formatScore(analyticsData.platform_trends.dimensional_averages?.security || 0) }}
            </p>
          </div>
          <!-- Business -->
          <div class="text-center p-4 bg-gray-50 dark:bg-gray-700 rounded-lg">
            <p class="text-sm font-medium text-gray-600 dark:text-gray-400">
              {{ tr('analytics.dimensions.business') }}
            </p>
            <p class="mt-2 text-2xl font-bold text-gray-900 dark:text-white">
              {{ formatScore(analyticsData.platform_trends.dimensional_averages?.business || 0) }}
            </p>
          </div>
        </div>
      </section>

      <!-- Last Updated -->
      <div class="text-sm text-gray-500 dark:text-gray-400 text-right">
        {{ tr('analytics.lastUpdated') }}: {{ formatDateTime(lastUpdated) }}
      </div>
    </div>

    <!-- Export Modal -->
    <AnalyticsExportModal
      v-if="showExportModal && analyticsData"
      :analytics-data="analyticsData"
      :period="selectedPeriod"
      @close="showExportModal = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { healthApi } from '@/services/healthApi'
import type { PlatformAnalyticsOverview } from '@/services/healthApi'
import Icon from '@/components/BaseIcon.vue'
import GrowthMetricsCard from './GrowthMetricsCard.vue'
import TenantDistributionChart from './TenantDistributionChart.vue'
import UsageStatisticsPanel from './UsageStatisticsPanel.vue'
import AnalyticsExportModal from './AnalyticsExportModal.vue'
import { formatDateTime as _formatDateTime } from '@/utils/date'

// Composables
const { tr } = useRoleAwareI18n()
const { hasPermission } = useRolePermissions()

// State
const selectedPeriod = ref<string>('30d')
const isLoading = ref<boolean>(false)
const error = ref<string | null>(null)
const analyticsData = ref<PlatformAnalyticsOverview | null>(null)
const lastUpdated = ref<Date>(new Date())
const autoRefresh = ref<boolean>(false)
const showExportModal = ref<boolean>(false)

// Auto-refresh interval (5 minutes)
const REFRESH_INTERVAL = 5 * 60 * 1000
let refreshInterval: ReturnType<typeof setInterval> | null = null

// Computed
const canAccessAnalytics = computed(() => {
  return hasPermission('reports', 'view') || hasPermission('system', 'admin')
})

// Methods
const loadAnalytics = async () => {
  if (!canAccessAnalytics.value) {
    error.value = 'You do not have permission to view analytics'
    return
  }

  isLoading.value = true
  error.value = null

  try {
    analyticsData.value = await healthApi.getPlatformAnalyticsOverview(selectedPeriod.value)
    lastUpdated.value = new Date()

    // Log partial errors if any
    if (analyticsData.value.partial_errors && analyticsData.value.partial_errors.length > 0) {
      console.warn('Analytics loaded with partial errors:', analyticsData.value.partial_errors)
    }
  } catch (err: any) {
    error.value = err.message || 'Failed to load analytics data'
    console.error('Error loading analytics:', err)
  } finally {
    isLoading.value = false
  }
}

const toggleAutoRefresh = () => {
  autoRefresh.value = !autoRefresh.value

  if (autoRefresh.value) {
    startAutoRefresh()
  } else {
    stopAutoRefresh()
  }
}

const startAutoRefresh = () => {
  if (refreshInterval) {
    clearInterval(refreshInterval)
  }

  refreshInterval = setInterval(() => {
    loadAnalytics()
  }, REFRESH_INTERVAL)
}

const stopAutoRefresh = () => {
  if (refreshInterval) {
    clearInterval(refreshInterval)
    refreshInterval = null
  }
}

// Formatters
const formatNumber = (value: number): string => {
  return new Intl.NumberFormat('en-US').format(Math.round(value))
}

const formatPercentage = (value: number): string => {
  const formatted = (value * 100).toFixed(1)
  return `${value >= 0 ? '+' : ''}${formatted}%`
}

const formatScore = (value: number): string => {
  return value.toFixed(1)
}

const formatDateTime = (date: Date) => _formatDateTime(date)

// Lifecycle
onMounted(() => {
  loadAnalytics()
})

onUnmounted(() => {
  stopAutoRefresh()
})
</script>

<style scoped>
.platform-analytics-dashboard {
  @apply w-full;
}

/* Ensure accessibility for screen readers */
.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border-width: 0;
}

/* Loading animation */
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.animate-spin {
  animation: spin 1s linear infinite;
}
</style>
