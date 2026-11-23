<template>
  <div class="maintenance-dashboard min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white shadow-sm border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="py-4">
          <div class="flex items-center justify-between">
            <div>
              <h1 class="text-2xl font-bold text-gray-900">
                {{ $t('maintenance.agency.dashboard.title') }}
              </h1>
              <p class="mt-1 text-sm text-gray-500">
                {{ $t('maintenance.agency.dashboard.subtitle') }}
              </p>
            </div>
            <div class="flex items-center space-x-3">
              <!-- Real-time Status Indicator -->
              <div
                v-if="isRealtimeEnabled"
                class="flex items-center text-xs"
                :class="wsConnected ? 'text-green-600' : 'text-yellow-600'"
              >
                <span class="relative flex h-2 w-2 mr-1.5">
                  <span
                    v-if="wsConnected"
                    class="animate-ping absolute inline-flex h-full w-full rounded-full bg-green-400 opacity-75"
                  ></span>
                  <span
                    class="relative inline-flex rounded-full h-2 w-2"
                    :class="wsConnected ? 'bg-green-500' : 'bg-yellow-500'"
                  ></span>
                </span>
                {{ wsConnected ? 'Live' : 'Polling' }}
              </div>

              <!-- Refresh Button -->
              <button
                @click="refreshData"
                :disabled="loading || dashboardLoading"
                class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
              >
                <ArrowPathIcon class="h-4 w-4 mr-2" :class="{ 'animate-spin': dashboardLoading }" />
                {{ $t('common.refresh') }}
              </button>

              <!-- Create Request Button -->
              <router-link
                :to="{ name: 'agency-maintenance-request-create' }"
                class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
              >
                <PlusIcon class="h-4 w-4 mr-2" />
                {{ $t('maintenance.agency.dashboard.quickActions.createRequest') }}
              </router-link>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Alert Banners -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-4">
      <!-- Emergency Alert -->
      <div
        v-if="hasEmergencies"
        class="bg-red-50 border-l-4 border-red-400 p-4 mb-4 rounded-r-md"
      >
        <div class="flex items-center">
          <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
          <div class="ml-3 flex-1">
            <p class="text-sm font-medium text-red-800">
              {{ $t('maintenance.agency.alerts.emergencyTitle') }}
            </p>
            <p class="text-sm text-red-700">
              {{ $t('maintenance.agency.alerts.emergencyMessage', { count: emergencyRequests.length }) }}
            </p>
          </div>
          <router-link
            to="/agency/maintenance/requests?urgency=emergency"
            class="ml-4 text-sm font-medium text-red-800 hover:text-red-900"
          >
            {{ $t('maintenance.agency.dashboard.quickActions.viewEmergencies') }} &rarr;
          </router-link>
        </div>
      </div>

      <!-- Overdue Alert -->
      <div
        v-if="hasOverdue"
        class="bg-yellow-50 border-l-4 border-yellow-400 p-4 mb-4 rounded-r-md"
      >
        <div class="flex items-center">
          <ClockIcon class="h-5 w-5 text-yellow-400" />
          <div class="ml-3 flex-1">
            <p class="text-sm font-medium text-yellow-800">
              {{ $t('maintenance.agency.alerts.overdueTitle') }}
            </p>
            <p class="text-sm text-yellow-700">
              {{ $t('maintenance.agency.alerts.overdueMessage', { count: overdueRequests.length }) }}
            </p>
          </div>
          <router-link
            to="/agency/maintenance/requests?isOverdue=true"
            class="ml-4 text-sm font-medium text-yellow-800 hover:text-yellow-900"
          >
            {{ $t('maintenance.agency.dashboard.quickActions.viewOverdue') }} &rarr;
          </router-link>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
      <!-- Loading State -->
      <div v-if="dashboardLoading && !dashboardStats" class="flex items-center justify-center py-12">
        <div class="flex items-center space-x-2">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-blue-600"></div>
          <span class="text-gray-600">{{ $t('common.loading') }}</span>
        </div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="bg-red-50 border border-red-200 rounded-md p-4 mb-6">
        <div class="flex">
          <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
          <div class="ml-3">
            <h3 class="text-sm font-medium text-red-800">
              {{ $t('errors.loadingError') }}
            </h3>
            <p class="mt-1 text-sm text-red-700">{{ error.message }}</p>
            <div class="mt-3">
              <button
                @click="refreshData"
                class="inline-flex items-center px-3 py-1 border border-transparent text-xs font-medium rounded text-red-700 bg-red-100 hover:bg-red-200 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500"
              >
                {{ $t('actions.retry') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Dashboard Content -->
      <div v-else class="space-y-6">
        <!-- KPI Cards -->
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          <!-- Open Requests -->
          <div class="bg-white overflow-hidden shadow rounded-lg hover:shadow-md transition-shadow">
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0 bg-blue-100 rounded-md p-3">
                  <InboxIcon class="h-6 w-6 text-blue-600" />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 truncate">
                      {{ $t('maintenance.agency.dashboard.kpis.openRequests') }}
                    </dt>
                    <dd class="text-2xl font-semibold text-gray-900">
                      {{ dashboardStats?.openRequests || 0 }}
                    </dd>
                  </dl>
                </div>
              </div>
            </div>
            <div class="bg-gray-50 px-5 py-3">
              <router-link
                to="/agency/maintenance/requests?status=submitted,acknowledged,assigned"
                class="text-sm text-blue-600 hover:text-blue-800"
              >
                {{ $t('common.viewAll') }} &rarr;
              </router-link>
            </div>
          </div>

          <!-- In Progress -->
          <div class="bg-white overflow-hidden shadow rounded-lg hover:shadow-md transition-shadow">
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0 bg-yellow-100 rounded-md p-3">
                  <WrenchScrewdriverIcon class="h-6 w-6 text-yellow-600" />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 truncate">
                      {{ $t('maintenance.agency.dashboard.kpis.inProgress') }}
                    </dt>
                    <dd class="text-2xl font-semibold text-gray-900">
                      {{ dashboardStats?.inProgressRequests || 0 }}
                    </dd>
                  </dl>
                </div>
              </div>
            </div>
            <div class="bg-gray-50 px-5 py-3">
              <router-link
                to="/agency/maintenance/requests?status=in_progress"
                class="text-sm text-yellow-600 hover:text-yellow-800"
              >
                {{ $t('common.viewAll') }} &rarr;
              </router-link>
            </div>
          </div>

          <!-- Completed This Month -->
          <div class="bg-white overflow-hidden shadow rounded-lg hover:shadow-md transition-shadow">
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0 bg-green-100 rounded-md p-3">
                  <CheckCircleIcon class="h-6 w-6 text-green-600" />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 truncate">
                      {{ $t('maintenance.agency.dashboard.kpis.completedThisMonth') }}
                    </dt>
                    <dd class="text-2xl font-semibold text-gray-900">
                      {{ dashboardStats?.completedThisMonth || 0 }}
                    </dd>
                  </dl>
                </div>
              </div>
            </div>
            <div class="bg-gray-50 px-5 py-3">
              <router-link
                to="/agency/maintenance/requests?status=completed"
                class="text-sm text-green-600 hover:text-green-800"
              >
                {{ $t('common.viewAll') }} &rarr;
              </router-link>
            </div>
          </div>

          <!-- Average Resolution Time -->
          <div class="bg-white overflow-hidden shadow rounded-lg hover:shadow-md transition-shadow">
            <div class="p-5">
              <div class="flex items-center">
                <div class="flex-shrink-0 bg-purple-100 rounded-md p-3">
                  <ClockIcon class="h-6 w-6 text-purple-600" />
                </div>
                <div class="ml-5 w-0 flex-1">
                  <dl>
                    <dt class="text-sm font-medium text-gray-500 truncate">
                      {{ $t('maintenance.agency.dashboard.kpis.averageResolutionTime') }}
                    </dt>
                    <dd class="text-2xl font-semibold text-gray-900">
                      {{ formatHours(dashboardStats?.averageResolutionTimeHours) }}
                    </dd>
                  </dl>
                </div>
              </div>
            </div>
            <div class="bg-gray-50 px-5 py-3">
              <span class="text-sm text-gray-500">
                {{ $t('maintenance.agency.dashboard.kpis.satisfactionRating') }}:
                <span class="font-medium">{{ dashboardStats?.averageSatisfactionRating?.toFixed(1) || 'N/A' }}</span>
                <StarIcon v-if="dashboardStats?.averageSatisfactionRating" class="inline-block h-4 w-4 text-yellow-400 ml-1" />
              </span>
            </div>
          </div>
        </div>

        <!-- Second Row: Quick Actions + Pending Approval -->
        <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <!-- Quick Actions -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-5 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ $t('maintenance.agency.dashboard.quickActions.title') }}
              </h3>
            </div>
            <div class="p-5 space-y-3">
              <router-link
                to="/agency/maintenance/requests?urgency=emergency"
                class="flex items-center p-3 bg-red-50 rounded-lg hover:bg-red-100 transition-colors"
              >
                <ExclamationTriangleIcon class="h-5 w-5 text-red-600" />
                <span class="ml-3 text-sm font-medium text-red-900">
                  {{ $t('maintenance.agency.dashboard.quickActions.viewEmergencies') }}
                </span>
                <span
                  v-if="emergencyRequests.length > 0"
                  class="ml-auto bg-red-600 text-white text-xs font-bold px-2 py-1 rounded-full"
                >
                  {{ emergencyRequests.length }}
                </span>
              </router-link>

              <router-link
                to="/agency/maintenance/requests?isOverdue=true"
                class="flex items-center p-3 bg-yellow-50 rounded-lg hover:bg-yellow-100 transition-colors"
              >
                <ClockIcon class="h-5 w-5 text-yellow-600" />
                <span class="ml-3 text-sm font-medium text-yellow-900">
                  {{ $t('maintenance.agency.dashboard.quickActions.viewOverdue') }}
                </span>
                <span
                  v-if="overdueRequests.length > 0"
                  class="ml-auto bg-yellow-600 text-white text-xs font-bold px-2 py-1 rounded-full"
                >
                  {{ overdueRequests.length }}
                </span>
              </router-link>

              <router-link
                to="/agency/maintenance/requests?status=submitted"
                class="flex items-center p-3 bg-blue-50 rounded-lg hover:bg-blue-100 transition-colors"
              >
                <ClipboardDocumentCheckIcon class="h-5 w-5 text-blue-600" />
                <span class="ml-3 text-sm font-medium text-blue-900">
                  {{ $t('maintenance.agency.dashboard.quickActions.processApprovals') }}
                </span>
                <span
                  v-if="dashboardStats?.pendingApproval"
                  class="ml-auto bg-blue-600 text-white text-xs font-bold px-2 py-1 rounded-full"
                >
                  {{ dashboardStats.pendingApproval }}
                </span>
              </router-link>

              <router-link
                to="/agency/maintenance/contractors"
                class="flex items-center p-3 bg-gray-50 rounded-lg hover:bg-gray-100 transition-colors"
              >
                <UserGroupIcon class="h-5 w-5 text-gray-600" />
                <span class="ml-3 text-sm font-medium text-gray-900">
                  {{ $t('maintenance.agency.contractor.title') }}
                </span>
              </router-link>
            </div>
          </div>

          <!-- Requests by Category -->
          <div class="bg-white shadow rounded-lg lg:col-span-2">
            <div class="px-5 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ $t('maintenance.agency.dashboard.charts.byCategory') }}
              </h3>
            </div>
            <div class="p-5">
              <div v-if="dashboardStats?.requestsByCategory?.length" class="space-y-3">
                <div
                  v-for="item in dashboardStats.requestsByCategory"
                  :key="item.category"
                  class="flex items-center"
                >
                  <div class="w-24 text-sm text-gray-600 capitalize">
                    {{ $t(`maintenance.${item.category}`) }}
                  </div>
                  <div class="flex-1 mx-4">
                    <div class="bg-gray-200 rounded-full h-2">
                      <div
                        class="bg-blue-600 rounded-full h-2 transition-all duration-300"
                        :style="{ width: `${item.percentage}%` }"
                      ></div>
                    </div>
                  </div>
                  <div class="w-16 text-sm text-gray-900 text-right font-medium">
                    {{ item.count }} ({{ item.percentage.toFixed(0) }}%)
                  </div>
                </div>
              </div>
              <div v-else class="text-center text-gray-500 py-8">
                {{ $t('common.noData') }}
              </div>
            </div>
          </div>
        </div>

        <!-- Recent Activity -->
        <div class="bg-white shadow rounded-lg">
          <div class="px-5 py-4 border-b border-gray-200 flex items-center justify-between">
            <h3 class="text-lg font-medium text-gray-900">
              {{ $t('maintenance.agency.dashboard.recentActivity.title') }}
            </h3>
            <router-link
              to="/agency/maintenance/requests"
              class="text-sm text-blue-600 hover:text-blue-800"
            >
              {{ $t('maintenance.agency.dashboard.recentActivity.viewAll') }} &rarr;
            </router-link>
          </div>
          <div class="divide-y divide-gray-200">
            <div
              v-for="activity in recentActivity.slice(0, 5)"
              :key="activity.id"
              class="px-5 py-4 hover:bg-gray-50 transition-colors"
            >
              <div class="flex items-start">
                <div
                  class="flex-shrink-0 w-8 h-8 rounded-full flex items-center justify-center"
                  :class="getActivityIconClass(activity.activityType)"
                >
                  <component :is="getActivityIcon(activity.activityType)" class="h-4 w-4" />
                </div>
                <div class="ml-3 flex-1 min-w-0">
                  <p class="text-sm font-medium text-gray-900">
                    {{ activity.requestTitle }}
                  </p>
                  <p class="text-sm text-gray-500">
                    {{ activity.description }}
                  </p>
                  <p class="text-xs text-gray-400 mt-1">
                    {{ activity.propertyName }} &bull; {{ formatRelativeTime(activity.performedAt) }}
                  </p>
                </div>
                <router-link
                  :to="`/agency/maintenance/requests/${activity.requestId}`"
                  class="ml-4 text-sm text-blue-600 hover:text-blue-800"
                >
                  {{ $t('maintenance.agency.actions.view') }}
                </router-link>
              </div>
            </div>
            <div v-if="!recentActivity.length" class="px-5 py-8 text-center text-gray-500">
              {{ $t('common.noRecentActivity') }}
            </div>
          </div>
        </div>

        <!-- Properties with Most Requests -->
        <div v-if="dashboardStats?.requestsByProperty?.length" class="bg-white shadow rounded-lg">
          <div class="px-5 py-4 border-b border-gray-200">
            <h3 class="text-lg font-medium text-gray-900">
              {{ $t('maintenance.agency.dashboard.charts.byProperty') }}
            </h3>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200">
              <thead class="bg-gray-50">
                <tr>
                  <th class="px-5 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('property.property') }}
                  </th>
                  <th class="px-5 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('maintenance.requests') }}
                  </th>
                  <th class="px-5 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('maintenance.agency.dashboard.kpis.openRequests') }}
                  </th>
                  <th class="px-5 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ $t('maintenance.agency.dashboard.kpis.overdueRequests') }}
                  </th>
                </tr>
              </thead>
              <tbody class="bg-white divide-y divide-gray-200">
                <tr
                  v-for="property in dashboardStats.requestsByProperty"
                  :key="property.propertyId"
                  class="hover:bg-gray-50"
                >
                  <td class="px-5 py-4 whitespace-nowrap">
                    <div class="text-sm font-medium text-gray-900">{{ property.propertyName }}</div>
                    <div class="text-xs text-gray-500">{{ property.propertyAddress }}</div>
                  </td>
                  <td class="px-5 py-4 whitespace-nowrap text-right text-sm text-gray-900">
                    {{ property.requestCount }}
                  </td>
                  <td class="px-5 py-4 whitespace-nowrap text-right text-sm">
                    <span :class="property.openCount > 0 ? 'text-blue-600 font-medium' : 'text-gray-500'">
                      {{ property.openCount }}
                    </span>
                  </td>
                  <td class="px-5 py-4 whitespace-nowrap text-right text-sm">
                    <span :class="property.overdueCount > 0 ? 'text-red-600 font-medium' : 'text-gray-500'">
                      {{ property.overdueCount }}
                    </span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useSSE } from '@/composables/useSSE'
import { formatCalendarDate } from '@/utils/date'
import {
  PlusIcon,
  ArrowPathIcon,
  InboxIcon,
  WrenchScrewdriverIcon,
  CheckCircleIcon,
  ClockIcon,
  StarIcon,
  ExclamationTriangleIcon,
  ClipboardDocumentCheckIcon,
  UserGroupIcon,
  DocumentTextIcon,
  UserIcon,
  BellIcon
} from '@heroicons/vue/24/outline'
import { useMaintenanceAgency } from '../composables/useMaintenanceAgency'
import type { MaintenanceActivityType } from '../types/maintenance'

// Composable
const {
  dashboardStats,
  recentActivity,
  emergencyRequests,
  overdueRequests,
  loading,
  dashboardLoading,
  error,
  hasEmergencies,
  hasOverdue,
  fetchDashboardData,
  resumePolling,
  pausePolling,
  // Real-time WebSocket
  wsConnected,
  connectWebSocket,
  setupRealtimeUpdates,
  cleanupRealtimeUpdates
} = useMaintenanceAgency()

// Real-time connection state
const isRealtimeEnabled = ref(false)

// Lifecycle
// Live: a new or updated maintenance request (e.g. a renter submitting from the portal) arrives over
// SSE (/api/v1/realtime/sse/maintenance, event maintenance_update); refetch, debounced.
let sseRefetchTimer: ReturnType<typeof setTimeout> | null = null
useSSE({
  endpoint: 'maintenance',
  events: ['maintenance_update'],
  onEvent: () => {
    if (sseRefetchTimer) clearTimeout(sseRefetchTimer)
    sseRefetchTimer = setTimeout(() => { void fetchDashboardData() }, 800)
  },
})
onUnmounted(() => {
  if (sseRefetchTimer) clearTimeout(sseRefetchTimer)
})

onMounted(async () => {
  await fetchDashboardData()

  // Connect to WebSocket for real-time updates
  connectWebSocket()
  setupRealtimeUpdates()
  isRealtimeEnabled.value = true

  // Fall back to polling if WebSocket is not connected
  if (!wsConnected.value) {
    resumePolling()
  }
})

onUnmounted(() => {
  cleanupRealtimeUpdates()
  pausePolling()
})

// Methods
async function refreshData() {
  await fetchDashboardData()
}

function formatHours(hours: number | undefined): string {
  if (!hours) return 'N/A'
  if (hours < 24) return `${hours.toFixed(0)}h`
  const days = Math.floor(hours / 24)
  const remainingHours = hours % 24
  if (remainingHours === 0) return `${days}d`
  return `${days}d ${remainingHours.toFixed(0)}h`
}

function formatRelativeTime(dateString: string): string {
  const date = new Date(dateString)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMs / 3600000)
  const diffDays = Math.floor(diffMs / 86400000)

  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffHours < 24) return `${diffHours}h ago`
  if (diffDays < 7) return `${diffDays}d ago`
  return formatCalendarDate(date)
}

function getActivityIcon(type: MaintenanceActivityType) {
  const icons: Record<string, any> = {
    request_created: DocumentTextIcon,
    request_approved: CheckCircleIcon,
    request_rejected: ExclamationTriangleIcon,
    request_assigned: UserIcon,
    request_completed: CheckCircleIcon,
    request_cancelled: ExclamationTriangleIcon,
    contractor_assigned: UserGroupIcon,
    status_changed: ArrowPathIcon,
    rating_received: StarIcon,
    default: BellIcon
  }
  return icons[type] || icons.default
}

function getActivityIconClass(type: MaintenanceActivityType): string {
  const classes: Record<string, string> = {
    request_created: 'bg-blue-100 text-blue-600',
    request_approved: 'bg-green-100 text-green-600',
    request_rejected: 'bg-red-100 text-red-600',
    request_assigned: 'bg-purple-100 text-purple-600',
    request_completed: 'bg-green-100 text-green-600',
    request_cancelled: 'bg-gray-100 text-gray-600',
    contractor_assigned: 'bg-purple-100 text-purple-600',
    status_changed: 'bg-yellow-100 text-yellow-600',
    rating_received: 'bg-yellow-100 text-yellow-600',
    default: 'bg-gray-100 text-gray-600'
  }
  return classes[type] || classes.default
}
</script>
