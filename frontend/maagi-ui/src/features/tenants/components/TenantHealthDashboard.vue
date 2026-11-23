<template>
  <div class="space-y-6" data-testid="tenant-health-dashboard">
    <!-- Health Overview Cards -->
    <div class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
      <!-- Total Tenants -->
      <div class="bg-white overflow-hidden shadow rounded-lg">
        <div class="p-5">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <BuildingOfficeIcon class="h-6 w-6 text-gray-400" />
            </div>
            <div class="ml-5 w-0 flex-1">
              <dl>
                <dt class="text-sm font-medium text-gray-500 truncate">
                  {{ $t('tenant.health.overview.totalTenants') }}
                </dt>
                <dd class="text-lg font-medium text-gray-900">
                  {{ systemOverview.totalTenants }}
                </dd>
              </dl>
            </div>
          </div>
        </div>
      </div>

      <!-- Healthy Tenants -->
      <div class="bg-white overflow-hidden shadow rounded-lg">
        <div class="p-5">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <CheckCircleIcon class="h-6 w-6 text-green-400" />
            </div>
            <div class="ml-5 w-0 flex-1">
              <dl>
                <dt class="text-sm font-medium text-gray-500 truncate">
                  {{ $t('tenant.health.overview.healthyTenants') }}
                </dt>
                <dd class="flex items-baseline">
                  <div class="text-lg font-medium text-gray-900">
                    {{ systemOverview.healthyTenants }}
                  </div>
                  <div class="ml-2 flex items-baseline text-sm font-semibold text-green-600">
                    {{ healthyPercentage }}%
                  </div>
                </dd>
              </dl>
            </div>
          </div>
        </div>
      </div>

      <!-- Warning Tenants -->
      <div class="bg-white overflow-hidden shadow rounded-lg">
        <div class="p-5">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <ExclamationTriangleIcon class="h-6 w-6 text-yellow-400" />
            </div>
            <div class="ml-5 w-0 flex-1">
              <dl>
                <dt class="text-sm font-medium text-gray-500 truncate">
                  {{ $t('tenant.health.overview.warningTenants') }}
                </dt>
                <dd class="flex items-baseline">
                  <div class="text-lg font-medium text-gray-900">
                    {{ systemOverview.warningTenants }}
                  </div>
                  <div class="ml-2 flex items-baseline text-sm font-semibold text-yellow-600">
                    {{ warningPercentage }}%
                  </div>
                </dd>
              </dl>
            </div>
          </div>
        </div>
      </div>

      <!-- Critical Tenants -->
      <div class="bg-white overflow-hidden shadow rounded-lg">
        <div class="p-5">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <XCircleIcon class="h-6 w-6 text-red-400" />
            </div>
            <div class="ml-5 w-0 flex-1">
              <dl>
                <dt class="text-sm font-medium text-gray-500 truncate">
                  {{ $t('tenant.health.overview.criticalTenants') }}
                </dt>
                <dd class="flex items-baseline">
                  <div class="text-lg font-medium text-gray-900">
                    {{ systemOverview.criticalTenants }}
                  </div>
                  <div class="ml-2 flex items-baseline text-sm font-semibold text-red-600">
                    {{ criticalPercentage }}%
                  </div>
                </dd>
              </dl>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Average Health Score -->
    <div class="bg-white shadow rounded-lg">
      <div class="px-4 py-5 sm:p-6">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-lg leading-6 font-medium text-gray-900">
              {{ $t('tenant.health.overview.averageHealthScore') }}
            </h3>
            <p class="mt-2 max-w-4xl text-sm text-gray-500">
              {{ $t('tenant.health.overview.averageHealthScoreDescription') }}
            </p>
          </div>
          <div class="flex items-center">
            <div class="text-3xl font-bold" :class="getScoreColorClass(systemOverview.averageHealthScore)">
              {{ systemOverview.averageHealthScore }}%
            </div>
            <div class="ml-4">
              <div
                class="w-16 h-16 rounded-full flex items-center justify-center"
                :class="getScoreBgClass(systemOverview.averageHealthScore)"
              >
                <component
                  :is="getScoreIcon(systemOverview.averageHealthScore)"
                  class="h-8 w-8"
                  :class="getScoreColorClass(systemOverview.averageHealthScore)"
                />
              </div>
            </div>
          </div>
        </div>

        <!-- Health Score Trend -->
        <div class="mt-4">
          <div class="flex items-center text-sm">
            <span class="text-gray-500">{{ $t('tenant.health.overview.trend24h') }}:</span>
            <span
              :class="[
                'ml-2 flex items-center',
                systemOverview.trendsLast24h.healthScore >= 0 ? 'text-green-600' : 'text-red-600'
              ]"
            >
              <component
                :is="systemOverview.trendsLast24h.healthScore >= 0 ? ChevronUpIcon : ChevronDownIcon"
                class="h-4 w-4 mr-1"
              />
              {{ Math.abs(systemOverview.trendsLast24h.healthScore).toFixed(1) }}%
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- Active Alerts -->
    <div class="bg-white shadow rounded-lg">
      <div class="px-4 py-5 sm:p-6">
        <div class="flex items-center justify-between mb-4">
          <h3 class="text-lg leading-6 font-medium text-gray-900">
            {{ $t('tenant.health.alerts.activeAlerts') }}
            <span
              v-if="unacknowledgedCount > 0"
              class="ml-2 inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-red-100 text-red-800"
            >
              {{ unacknowledgedCount }}
            </span>
          </h3>
          <div class="flex space-x-2">
            <button
              v-if="unacknowledgedCount > 0"
              @click="acknowledgeAllAlerts"
              class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
              data-testid="acknowledge-all-button"
            >
              <CheckIcon class="h-4 w-4 mr-2" />
              {{ $t('tenant.health.alerts.acknowledgeAll') }}
            </button>
            <button
              @click="exportHealthReport('json')"
              class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
              data-testid="export-report-button"
            >
              <ArrowDownTrayIcon class="h-4 w-4 mr-2" />
              {{ $t('tenant.health.alerts.exportReport') }}
            </button>
          </div>
        </div>

        <!-- Alerts List -->
        <div v-if="alerts.length === 0" class="text-center py-8">
          <CheckCircleIcon class="mx-auto h-12 w-12 text-green-400" />
          <h3 class="mt-2 text-sm font-medium text-gray-900">
            {{ $t('tenant.health.alerts.noAlerts') }}
          </h3>
          <p class="mt-1 text-sm text-gray-500">
            {{ $t('tenant.health.alerts.noAlertsDescription') }}
          </p>
        </div>

        <div v-else class="space-y-3">
          <div
            v-for="alert in displayedAlerts"
            :key="alert.id"
            :class="[
              'border rounded-lg p-4',
              getAlertBorderClass(alert.severity),
              alert.acknowledged ? 'opacity-60' : ''
            ]"
            :data-testid="`alert-${alert.id}`"
          >
            <div class="flex items-start justify-between">
              <div class="flex items-start space-x-3">
                <div class="flex-shrink-0">
                  <component
                    :is="getAlertIcon(alert.severity)"
                    :class="[
                      'h-5 w-5',
                      getAlertIconClass(alert.severity)
                    ]"
                  />
                </div>
                <div class="flex-1 min-w-0">
                  <div class="flex items-center space-x-2">
                    <p class="text-sm font-medium text-gray-900">
                      {{ alert.title }}
                    </p>
                    <span
                      :class="[
                        'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                        getAlertBadgeClass(alert.severity)
                      ]"
                    >
                      {{ $t(`tenant.health.alerts.severity.${alert.severity}`) }}
                    </span>
                    <span class="text-xs text-gray-500">
                      {{ formatTime(alert.timestamp) }}
                    </span>
                  </div>
                  <p class="mt-1 text-sm text-gray-500">
                    {{ alert.message }}
                  </p>
                  <p class="mt-1 text-xs text-gray-400">
                    {{ $t('tenant.health.alerts.tenant') }}: {{ alert.tenantName }}
                  </p>
                </div>
              </div>
              <div class="flex items-center space-x-2">
                <button
                  v-if="!alert.acknowledged && !alert.resolvedAt"
                  @click="acknowledgeAlert(alert.id)"
                  class="text-xs text-blue-600 hover:text-blue-500"
                  :data-testid="`acknowledge-${alert.id}`"
                >
                  {{ $t('tenant.health.alerts.acknowledge') }}
                </button>
                <button
                  v-if="!alert.resolvedAt"
                  @click="resolveAlert(alert.id)"
                  class="text-xs text-green-600 hover:text-green-500"
                  :data-testid="`resolve-${alert.id}`"
                >
                  {{ $t('tenant.health.alerts.resolve') }}
                </button>
                <button
                  @click="dismissAlert(alert.id)"
                  class="text-xs text-gray-400 hover:text-gray-500"
                  :data-testid="`dismiss-${alert.id}`"
                >
                  {{ $t('tenant.health.alerts.dismiss') }}
                </button>
              </div>
            </div>
          </div>

          <!-- Show More/Less -->
          <div v-if="alerts.length > 5" class="text-center">
            <button
              @click="showAllAlerts = !showAllAlerts"
              class="text-sm text-primary-600 hover:text-primary-500"
              data-testid="show-more-alerts"
            >
              {{ showAllAlerts
                ? $t('tenant.health.alerts.showLess')
                : $t('tenant.health.alerts.showMore', { count: alerts.length - 5 })
              }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Last Updated -->
    <div class="text-center text-sm text-gray-500">
      {{ $t('tenant.health.lastUpdated') }}:
      {{ lastUpdated ? formatTime(lastUpdated.toISOString()) : $t('common.never') }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  BuildingOfficeIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon,
  XCircleIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  CheckIcon,
  ArrowDownTrayIcon,
  ShieldExclamationIcon,
  ClockIcon
} from '@heroicons/vue/24/outline'
import { useTenantHealthMonitoring } from '../composables/useTenantHealthMonitoring'

const { t } = useI18n()
const {
  systemOverview,
  alerts,
  unacknowledgedCount,
  lastUpdated,
  acknowledgeAlert,
  resolveAlert,
  acknowledgeAllAlerts,
  dismissAlert,
  exportHealthReport
} = useTenantHealthMonitoring()

// Local state
const showAllAlerts = ref(false)

// Computed properties
const healthyPercentage = computed(() => {
  if (systemOverview.value.totalTenants === 0) return 0
  return Math.round((systemOverview.value.healthyTenants / systemOverview.value.totalTenants) * 100)
})

const warningPercentage = computed(() => {
  if (systemOverview.value.totalTenants === 0) return 0
  return Math.round((systemOverview.value.warningTenants / systemOverview.value.totalTenants) * 100)
})

const criticalPercentage = computed(() => {
  if (systemOverview.value.totalTenants === 0) return 0
  return Math.round((systemOverview.value.criticalTenants / systemOverview.value.totalTenants) * 100)
})

const displayedAlerts = computed(() => {
  const sortedAlerts = [...alerts.value].sort((a, b) => {
    // Sort by severity first, then by timestamp
    const severityOrder = { critical: 3, warning: 2, info: 1 }
    const severityDiff = severityOrder[b.severity] - severityOrder[a.severity]
    if (severityDiff !== 0) return severityDiff

    return new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime()
  })

  return showAllAlerts.value ? sortedAlerts : sortedAlerts.slice(0, 5)
})

// Methods
const getScoreColorClass = (score: number): string => {
  if (score >= 80) return 'text-green-600'
  if (score >= 60) return 'text-yellow-600'
  if (score >= 40) return 'text-orange-600'
  return 'text-red-600'
}

const getScoreBgClass = (score: number): string => {
  if (score >= 80) return 'bg-green-100'
  if (score >= 60) return 'bg-yellow-100'
  if (score >= 40) return 'bg-orange-100'
  return 'bg-red-100'
}

const getScoreIcon = (score: number) => {
  if (score >= 80) return CheckCircleIcon
  if (score >= 60) return ExclamationTriangleIcon
  if (score >= 40) return ClockIcon
  return XCircleIcon
}

const getAlertBorderClass = (severity: string): string => {
  const classes = {
    critical: 'border-red-200 bg-red-50',
    warning: 'border-yellow-200 bg-yellow-50',
    info: 'border-blue-200 bg-blue-50'
  }
  return classes[severity as keyof typeof classes] || 'border-gray-200 bg-gray-50'
}

const getAlertIconClass = (severity: string): string => {
  const classes = {
    critical: 'text-red-400',
    warning: 'text-yellow-400',
    info: 'text-blue-400'
  }
  return classes[severity as keyof typeof classes] || 'text-gray-400'
}

const getAlertBadgeClass = (severity: string): string => {
  const classes = {
    critical: 'bg-red-100 text-red-800',
    warning: 'bg-yellow-100 text-yellow-800',
    info: 'bg-blue-100 text-blue-800'
  }
  return classes[severity as keyof typeof classes] || 'bg-gray-100 text-gray-800'
}

const getAlertIcon = (severity: string) => {
  const icons = {
    critical: XCircleIcon,
    warning: ExclamationTriangleIcon,
    info: CheckCircleIcon
  }
  return icons[severity as keyof typeof icons] || CheckCircleIcon
}

const formatTime = (timestamp: string): string => {
  return new Date(timestamp).toLocaleString()
}
</script>