<template>
  <div class="owner-dashboard-view p-6">
    <!-- Header -->
    <div class="mb-8 flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{{ $t('owner.dashboard.title') }}</h1>
        <p class="mt-1 text-sm text-gray-500">
          {{ $t('owner.portal.welcome') }}, {{ userFullName }}
        </p>
      </div>

      <!-- SSE connection indicator -->
      <div class="flex items-center gap-1.5 text-xs font-medium">
        <span
          class="inline-block h-2 w-2 rounded-full"
          :class="isConnected ? 'bg-green-500' : 'bg-gray-400'"
          aria-hidden="true"
        />
        <span :class="isConnected ? 'text-green-700' : 'text-gray-500'">
          {{ isConnected ? $t('owner.dashboard.sseConnected') : $t('owner.dashboard.sseDisconnected') }}
        </span>
      </div>
    </div>

    <!-- Error state -->
    <div
      v-if="dashboardStore.hasError && !dashboardStore.isLoading"
      class="mb-8 rounded-lg border border-red-200 bg-red-50 p-4"
      role="alert"
    >
      <div class="flex items-center gap-3">
        <ExclamationTriangleIcon class="h-5 w-5 flex-shrink-0 text-red-400" aria-hidden="true" />
        <div class="flex-1">
          <p class="text-sm font-medium text-red-800">{{ dashboardStore.error }}</p>
        </div>
        <button
          type="button"
          class="text-sm font-medium text-red-600 hover:text-red-800"
          @click="dashboardStore.initialize()"
        >
          {{ $t('owner.portal.retry') }}
        </button>
      </div>
    </div>

    <!-- KPI Cards -->
    <div class="mb-8 grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5 lg:gap-6">
      <!-- Total Properties -->
      <div
        class="card p-4 lg:p-5 bg-blue-50 border border-blue-200"
        :class="{ 'animate-pulse': dashboardStore.isLoading }"
      >
        <BuildingOfficeIcon class="h-8 w-8 text-blue-600 mb-2" aria-hidden="true" />
        <p class="text-sm font-medium text-gray-500">
          {{ $t('owner.portal.stats.totalProperties') }}
        </p>
        <p class="mt-1 text-2xl font-semibold text-gray-900">
          <template v-if="dashboardStore.isLoading">
            <span class="inline-block h-7 w-10 rounded bg-blue-200" aria-hidden="true" />
          </template>
          <template v-else>{{ dashboardStore.totalProperties }}</template>
        </p>
      </div>

      <!-- Occupancy Rate -->
      <div
        class="card p-4 lg:p-5 bg-teal-50 border border-teal-200"
        :class="{ 'animate-pulse': dashboardStore.isLoading }"
      >
        <ChartBarIcon class="h-8 w-8 text-teal-600 mb-2" aria-hidden="true" />
        <p class="text-sm font-medium text-gray-500">
          {{ $t('owner.dashboard.kpi.occupancyRate') }}
        </p>
        <p class="mt-1 text-2xl font-semibold text-gray-900">
          <template v-if="dashboardStore.isLoading">
            <span class="inline-block h-7 w-14 rounded bg-teal-200" aria-hidden="true" />
          </template>
          <template v-else>{{ occupancyRateDisplay }}</template>
        </p>
      </div>

      <!-- Monthly Revenue -->
      <div
        class="card p-4 lg:p-5 bg-purple-50 border border-purple-200"
        :class="{ 'animate-pulse': dashboardStore.isLoading }"
      >
        <CurrencyDollarIcon class="h-8 w-8 text-purple-600 mb-2" aria-hidden="true" />
        <p class="text-sm font-medium text-gray-500">
          {{ $t('owner.portal.stats.monthlyIncome') }}
        </p>
        <p class="mt-1 text-xl font-semibold text-gray-900 lg:text-2xl">
          <template v-if="dashboardStore.isLoading">
            <span class="inline-block h-7 w-20 rounded bg-purple-200" aria-hidden="true" />
          </template>
          <template v-else>{{ formatMoney(dashboardStore.monthlyRevenue) }}</template>
        </p>
      </div>

      <!-- Net Income -->
      <div
        class="card p-4 lg:p-5 bg-green-50 border border-green-200"
        :class="{ 'animate-pulse': dashboardStore.isLoading }"
      >
        <BanknotesIcon class="h-8 w-8 text-green-600 mb-2" aria-hidden="true" />
        <p class="text-sm font-medium text-gray-500">
          {{ $t('owner.dashboard.kpi.netIncome') }}
        </p>
        <p class="mt-1 text-xl font-semibold text-gray-900 lg:text-2xl">
          <template v-if="dashboardStore.isLoading">
            <span class="inline-block h-7 w-20 rounded bg-green-200" aria-hidden="true" />
          </template>
          <template v-else>{{ formatMoney(dashboardStore.netIncome) }}</template>
        </p>
      </div>

      <!-- Unread Messages — clickable -->
      <button
        type="button"
        class="card p-4 lg:p-5 text-left transition-shadow hover:shadow-md focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500"
        :class="[
          dashboardStore.unreadMessages > 0 ? 'bg-orange-50 border border-orange-200' : 'bg-gray-50',
          { 'animate-pulse': dashboardStore.isLoading }
        ]"
        :aria-label="$t('owner.portal.stats.unreadMessages')"
        @click="navigateToMessages"
      >
        <ChatBubbleLeftIcon
          class="h-8 w-8 mb-2"
          :class="dashboardStore.unreadMessages > 0 ? 'text-orange-600' : 'text-gray-400'"
          aria-hidden="true"
        />
        <p class="text-sm font-medium text-gray-500">
          {{ $t('owner.portal.stats.unreadMessages') }}
        </p>
        <p class="mt-1 text-2xl font-semibold text-gray-900">
          <template v-if="dashboardStore.isLoading">
            <span class="inline-block h-7 w-8 rounded bg-gray-200" aria-hidden="true" />
          </template>
          <template v-else>{{ dashboardStore.unreadMessages }}</template>
        </p>
      </button>
    </div>

    <!-- Revenue & Occupancy Trends -->
    <div
      v-if="!dashboardStore.isLoading && (dashboardStore.revenueTrend.length > 0 || dashboardStore.occupancyTrend.length > 0)"
      class="mb-8 grid grid-cols-1 gap-6 lg:grid-cols-2"
    >
      <!-- Revenue Trend (6 months) — Bar chart with proper scaling -->
      <div v-if="dashboardStore.revenueTrend.length > 0" class="card">
        <div class="border-b border-gray-200 bg-gray-50 px-6 py-4">
          <h2 class="text-lg font-semibold text-gray-900">
            {{ $t('owner.dashboard.charts.revenueTrend') }}
          </h2>
        </div>
        <div class="p-6">
          <!-- Y-axis labels + bars -->
          <div class="flex" style="height: 180px;">
            <!-- Y-axis -->
            <div class="flex flex-col justify-between pr-2 text-right" style="width: 60px;">
              <span class="text-xs text-gray-400">{{ formatCompact(maxRevenue) }}</span>
              <span class="text-xs text-gray-400">{{ formatCompact(maxRevenue / 2) }}</span>
              <span class="text-xs text-gray-400">0</span>
            </div>
            <!-- Bars area -->
            <div class="flex-1 flex items-end gap-2 border-l border-b border-gray-200 pl-2 pb-1">
              <div
                v-for="point in dashboardStore.revenueTrend"
                :key="point.month"
                class="flex flex-1 flex-col items-center gap-1"
                style="height: 100%;"
              >
                <div class="flex-1 flex items-end w-full">
                  <div
                    class="w-full rounded-t bg-purple-500 transition-all duration-300 hover:bg-purple-600"
                    :style="{ height: revenueBarHeight(point.value) + '%', minHeight: point.value > 0 ? '4px' : '0' }"
                    :title="formatMoney(point.value)"
                  />
                </div>
              </div>
            </div>
          </div>
          <!-- X-axis labels -->
          <div class="flex" style="padding-left: 62px;">
            <div
              v-for="point in dashboardStore.revenueTrend"
              :key="point.month + '-label'"
              class="flex-1 text-center"
            >
              <span class="text-xs text-gray-500">{{ formatMonth(point.month) }}</span>
              <br />
              <span class="text-xs font-medium text-gray-700">{{ formatCompact(point.value) }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Occupancy Trend (6 months) — Line chart -->
      <div v-if="dashboardStore.occupancyTrend.length > 0" class="card">
        <div class="border-b border-gray-200 bg-gray-50 px-6 py-4">
          <h2 class="text-lg font-semibold text-gray-900">
            {{ $t('owner.dashboard.charts.occupancyTrend') }}
          </h2>
        </div>
        <div class="p-6">
          <div class="flex" style="height: 180px;">
            <!-- Y-axis -->
            <div class="flex flex-col justify-between pr-2 text-right" style="width: 40px;">
              <span class="text-xs text-gray-400">100%</span>
              <span class="text-xs text-gray-400">75%</span>
              <span class="text-xs text-gray-400">50%</span>
              <span class="text-xs text-gray-400">25%</span>
              <span class="text-xs text-gray-400">0%</span>
            </div>
            <!-- SVG line chart -->
            <div class="flex-1 border-l border-b border-gray-200 relative">
              <!-- Grid lines -->
              <div class="absolute inset-0">
                <div class="absolute w-full border-t border-gray-100" style="top: 0%" />
                <div class="absolute w-full border-t border-gray-100" style="top: 25%" />
                <div class="absolute w-full border-t border-gray-100" style="top: 50%" />
                <div class="absolute w-full border-t border-gray-100" style="top: 75%" />
              </div>
              <svg class="w-full h-full" preserveAspectRatio="none" :viewBox="`0 0 ${(dashboardStore.occupancyTrend.length - 1) * 100 || 100} 100`">
                <!-- Area fill -->
                <polygon
                  :points="occupancyAreaPoints"
                  fill="rgba(20, 184, 166, 0.1)"
                />
                <!-- Line -->
                <polyline
                  :points="occupancyLinePoints"
                  fill="none"
                  stroke="#14b8a6"
                  stroke-width="2"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  vector-effect="non-scaling-stroke"
                />
                <!-- Data points -->
                <circle
                  v-for="(point, i) in dashboardStore.occupancyTrend"
                  :key="point.month + '-dot'"
                  :cx="dashboardStore.occupancyTrend.length === 1 ? 50 : i * 100"
                  :cy="100 - Math.min(point.value, 100)"
                  r="3"
                  fill="#14b8a6"
                  stroke="white"
                  stroke-width="1.5"
                  vector-effect="non-scaling-stroke"
                />
              </svg>
              <!-- Value labels overlaid -->
              <div class="absolute inset-0 flex">
                <div
                  v-for="(point, i) in dashboardStore.occupancyTrend"
                  :key="point.month + '-val'"
                  class="flex-1 relative"
                >
                  <span
                    class="absolute text-xs font-medium text-teal-700 -translate-x-1/2 -translate-y-full"
                    :style="{ left: '50%', bottom: Math.min(point.value, 100) + '%', marginBottom: '6px' }"
                  >
                    {{ Math.round(point.value) }}%
                  </span>
                </div>
              </div>
            </div>
          </div>
          <!-- X-axis labels -->
          <div class="flex" style="padding-left: 42px;">
            <div
              v-for="point in dashboardStore.occupancyTrend"
              :key="point.month + '-xlabel'"
              class="flex-1 text-center pt-1"
            >
              <span class="text-xs text-gray-500">{{ formatMonth(point.month) }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Property Performance Table -->
    <div
      v-if="!dashboardStore.isLoading && dashboardStore.propertyPerformance.length > 0"
      class="card mb-8"
    >
      <div class="border-b border-gray-200 bg-gray-50 px-6 py-4">
        <h2 class="text-lg font-semibold text-gray-900">
          {{ $t('owner.dashboard.propertyPerformance.title') }}
        </h2>
      </div>
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                {{ $t('owner.dashboard.propertyPerformance.property') }}
              </th>
              <th class="px-4 py-3 text-center text-xs font-medium uppercase tracking-wider text-gray-500">
                {{ $t('owner.dashboard.propertyPerformance.units') }}
              </th>
              <th class="px-4 py-3 text-center text-xs font-medium uppercase tracking-wider text-gray-500">
                {{ $t('owner.dashboard.propertyPerformance.occupied') }}
              </th>
              <th class="px-4 py-3 text-right text-xs font-medium uppercase tracking-wider text-gray-500">
                {{ $t('owner.dashboard.propertyPerformance.rent') }}
              </th>
              <th class="px-4 py-3 text-right text-xs font-medium uppercase tracking-wider text-gray-500">
                {{ $t('owner.dashboard.propertyPerformance.collected') }}
              </th>
              <th class="px-4 py-3 text-right text-xs font-medium uppercase tracking-wider text-gray-500">
                {{ $t('owner.dashboard.propertyPerformance.yield') }}
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-200 bg-white">
            <tr v-for="row in dashboardStore.propertyPerformance" :key="row.propertyId">
              <td class="whitespace-nowrap px-6 py-4 text-sm font-medium text-gray-900">
                {{ row.propertyName }}
              </td>
              <td class="whitespace-nowrap px-4 py-4 text-center text-sm text-gray-500">
                {{ row.totalUnits }}
              </td>
              <td class="whitespace-nowrap px-4 py-4 text-center text-sm text-gray-500">
                {{ row.occupiedUnits }}/{{ row.totalUnits }}
                <span class="ml-1 text-xs text-gray-400">{{ Math.round(row.occupancyRate) }}%</span>
              </td>
              <td class="whitespace-nowrap px-4 py-4 text-right text-sm text-gray-700">
                {{ formatMoney(row.monthlyRent) }}
              </td>
              <td class="whitespace-nowrap px-4 py-4 text-right text-sm text-gray-700">
                {{ formatMoney(row.collected) }}
              </td>
              <td class="whitespace-nowrap px-4 py-4 text-right text-sm font-medium"
                :class="row.yield >= 80 ? 'text-green-600' : row.yield >= 50 ? 'text-yellow-600' : 'text-red-600'"
              >
                {{ Math.round(row.yield) }}%
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Main grid: Activity feed + Quick Actions -->
    <div class="grid grid-cols-1 gap-6 lg:grid-cols-3">
      <!-- Activity Feed (spans 2/3) -->
      <div class="card lg:col-span-2">
        <div class="border-b border-gray-200 bg-gray-50 px-6 py-4">
          <h2 class="text-lg font-semibold text-gray-900">
            {{ $t('owner.portal.activitiesTitle') }}
          </h2>
        </div>

        <div class="p-6">
          <!-- Loading skeleton -->
          <div v-if="dashboardStore.isLoading" class="space-y-4" aria-busy="true" aria-label="Loading">
            <div
              v-for="i in 4"
              :key="i"
              class="flex items-start gap-3"
            >
              <span class="mt-0.5 h-8 w-8 flex-shrink-0 animate-pulse rounded-full bg-gray-200" />
              <div class="flex-1 space-y-1.5">
                <span class="block h-4 w-3/4 animate-pulse rounded bg-gray-200" />
                <span class="block h-3 w-1/2 animate-pulse rounded bg-gray-200" />
              </div>
              <span class="h-3 w-12 animate-pulse rounded bg-gray-200" />
            </div>
          </div>

          <!-- Activity timeline -->
          <div
            v-else-if="dashboardStore.recentActivities.length > 0"
            class="flow-root"
          >
            <ul class="-mb-8" role="list">
              <li
                v-for="(activity, index) in dashboardStore.recentActivities.slice(0, 8)"
                :key="activity.id ?? index"
              >
                <div
                  class="relative pb-8"
                  :class="{ 'pb-0': index === Math.min(dashboardStore.recentActivities.length, 8) - 1 }"
                >
                  <span
                    v-if="index < Math.min(dashboardStore.recentActivities.length, 8) - 1"
                    class="absolute left-4 top-4 -ml-px h-full w-0.5 bg-gray-200"
                    aria-hidden="true"
                  />
                  <div class="relative flex space-x-3">
                    <div>
                      <span
                        class="flex h-8 w-8 items-center justify-center rounded-full ring-8 ring-white"
                        :class="getActivityIconBg(activity.severity)"
                      >
                        <component
                          :is="getActivityIcon(activity.activity_type)"
                          class="h-4 w-4 text-white"
                          aria-hidden="true"
                        />
                      </span>
                    </div>
                    <div class="flex min-w-0 flex-1 justify-between space-x-4 pt-1.5">
                      <div class="min-w-0">
                        <p class="text-sm font-medium text-gray-900">
                          {{ activity.activity_title }}
                        </p>
                        <p class="text-sm text-gray-500">{{ activity.activity_description }}</p>
                      </div>
                      <div class="flex-shrink-0 whitespace-nowrap text-right text-xs text-gray-500">
                        {{ formatRelativeTime(activity.created_at) }}
                      </div>
                    </div>
                  </div>
                </div>
              </li>
            </ul>
          </div>

          <!-- Empty state -->
          <div v-else class="py-8 text-center">
            <ClipboardDocumentListIcon class="mx-auto mb-3 h-12 w-12 text-gray-400" aria-hidden="true" />
            <h3 class="mb-1 text-sm font-medium text-gray-900">
              {{ $t('owner.portal.noActivities') }}
            </h3>
            <p class="text-sm text-gray-500">{{ $t('owner.portal.noActivitiesDesc') }}</p>
          </div>
        </div>
      </div>

      <!-- Quick Actions panel -->
      <div class="card">
        <div class="border-b border-gray-200 bg-gray-50 px-6 py-4">
          <h2 class="text-lg font-semibold text-gray-900">
            {{ $t('owner.dashboard.quickActions.title') }}
          </h2>
        </div>

        <div class="p-6">
          <nav class="space-y-2" :aria-label="$t('owner.dashboard.quickActions.title')">
            <!-- Properties -->
            <router-link
              :to="{ name: 'owner-portal-properties' }"
              class="flex items-center gap-3 rounded-lg p-3 text-sm font-medium text-gray-700 transition-colors hover:bg-blue-50 hover:text-blue-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-blue-500"
            >
              <BuildingOfficeIcon class="h-5 w-5 flex-shrink-0 text-blue-600" aria-hidden="true" />
              {{ $t('owner.dashboard.quickActions.viewProperties') }}
              <ChevronRightIcon class="ml-auto h-4 w-4 text-gray-400" aria-hidden="true" />
            </router-link>

            <!-- Finances -->
            <router-link
              :to="{ name: 'owner-portal-payments' }"
              class="flex items-center gap-3 rounded-lg p-3 text-sm font-medium text-gray-700 transition-colors hover:bg-purple-50 hover:text-purple-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-purple-500"
            >
              <CurrencyDollarIcon class="h-5 w-5 flex-shrink-0 text-purple-600" aria-hidden="true" />
              {{ $t('owner.dashboard.quickActions.viewFinances') }}
              <ChevronRightIcon class="ml-auto h-4 w-4 text-gray-400" aria-hidden="true" />
            </router-link>

            <!-- Messages -->
            <button
              type="button"
              class="flex w-full items-center gap-3 rounded-lg p-3 text-sm font-medium text-gray-700 transition-colors hover:bg-orange-50 hover:text-orange-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-orange-500"
              @click="navigateToMessages"
            >
              <ChatBubbleLeftIcon class="h-5 w-5 flex-shrink-0 text-orange-600" aria-hidden="true" />
              {{ $t('owner.dashboard.quickActions.contactAgency') }}
              <ChevronRightIcon class="ml-auto h-4 w-4 text-gray-400" aria-hidden="true" />
            </button>

            <!-- Documents -->
            <router-link
              :to="{ name: 'owner-documents' }"
              class="flex items-center gap-3 rounded-lg p-3 text-sm font-medium text-gray-700 transition-colors hover:bg-green-50 hover:text-green-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-green-500"
            >
              <FolderIcon class="h-5 w-5 flex-shrink-0 text-green-600" aria-hidden="true" />
              {{ $t('owner.dashboard.quickActions.viewDocuments') }}
              <ChevronRightIcon class="ml-auto h-4 w-4 text-gray-400" aria-hidden="true" />
            </router-link>
          </nav>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  BuildingOfficeIcon,
  CurrencyDollarIcon,
  ChatBubbleLeftIcon,
  ExclamationTriangleIcon,
  ClipboardDocumentListIcon,
  FolderIcon,
  ChevronRightIcon,
  BanknotesIcon,
  ChartBarIcon,
  BellIcon,
  WrenchScrewdriverIcon,
  DocumentTextIcon,
  InformationCircleIcon,
  CheckCircleIcon
} from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'
import { useOwnerDashboardStore } from '@/stores/ownerDashboard'
import { useOwnerDashboardSSE } from '@/composables/useOwnerDashboardSSE'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import type { ActivityType, ActivitySeverity } from '@/types/ownerPortal'

const { t } = useI18n()
const router = useRouter()
const authStore = useAuthStore()
const dashboardStore = useOwnerDashboardStore()

// Computed
const userFullName = computed(() => authStore.userFullName || t('owner.portal.welcome'))

const occupancyRateDisplay = computed(() =>
  `${Math.round(dashboardStore.occupancyRate)}%`
)

// SSE — real-time updates
const { isConnected } = useOwnerDashboardSSE((event) => {
  switch (event.type) {
    case 'dashboard-update':
      dashboardStore.applyDashboardUpdate(event.data)
      break
    case 'payment-received':
    case 'maintenance-update':
    case 'message-received':
      dashboardStore.addActivity(event.data)
      break
  }
})

// Activity icon mapping
const getActivityIcon = (type: ActivityType) => {
  const iconMap: Record<ActivityType, unknown> = {
    payment: CurrencyDollarIcon,
    document: FolderIcon,
    message: ChatBubbleLeftIcon,
    maintenance: WrenchScrewdriverIcon,
    lease: DocumentTextIcon,
    property: BuildingOfficeIcon,
    tax: ClipboardDocumentListIcon,
    alert: BellIcon
  }
  return (iconMap[type] as unknown) ?? InformationCircleIcon
}

// Activity icon background colour
const getActivityIconBg = (severity: ActivitySeverity): string => {
  const bgMap: Record<ActivitySeverity, string> = {
    info: 'bg-blue-500',
    warning: 'bg-yellow-500',
    error: 'bg-red-500',
    success: 'bg-green-500'
  }
  return bgMap[severity] ?? 'bg-gray-500'
}

// Relative time formatting
const formatRelativeTime = (dateString: string): string => {
  const date = new Date(dateString)
  const now = new Date()
  const diffInSeconds = Math.floor((now.getTime() - date.getTime()) / 1000)

  if (diffInSeconds < 60) return t('owner.portal.loading') // fallback; replace with i18n key if desired
  if (diffInSeconds < 3600) return `${Math.floor(diffInSeconds / 60)}m`
  if (diffInSeconds < 86400) return `${Math.floor(diffInSeconds / 3600)}h`
  if (diffInSeconds < 604800) return `${Math.floor(diffInSeconds / 86400)}d`

  return formatCalendarDate(date, { format: { month: 'short', day: 'numeric', year: 'numeric' } })
}

// Chart helpers
const maxRevenue = computed(() =>
  Math.max(...dashboardStore.revenueTrend.map(p => p.value), 1)
)
const revenueBarHeight = (value: number): number =>
  Math.round((value / maxRevenue.value) * 100)

// Occupancy line chart points (SVG coordinates)
const occupancyLinePoints = computed(() => {
  const points = dashboardStore.occupancyTrend
  if (points.length === 0) return ''
  if (points.length === 1) return `50,${100 - Math.min(points[0].value, 100)}`
  return points
    .map((p, i) => `${i * 100},${100 - Math.min(p.value, 100)}`)
    .join(' ')
})
const occupancyAreaPoints = computed(() => {
  const points = dashboardStore.occupancyTrend
  if (points.length === 0) return ''
  const maxX = points.length === 1 ? 100 : (points.length - 1) * 100
  const linePoints = points.length === 1
    ? `0,${100 - Math.min(points[0].value, 100)} ${100},${100 - Math.min(points[0].value, 100)}`
    : points.map((p, i) => `${i * 100},${100 - Math.min(p.value, 100)}`).join(' ')
  return `0,100 ${linePoints} ${maxX},100`
})

const formatMonth = (monthStr: string): string => {
  const parts = monthStr.split('-')
  if (parts.length < 2) return monthStr
  const monthNames = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
  return monthNames[parseInt(parts[1], 10) - 1] ?? monthStr
}
const formatCompact = (value: number): string => {
  if (value >= 1_000_000) return `${(value / 1_000_000).toFixed(1)}M`
  if (value >= 1_000) return `${(value / 1_000).toFixed(0)}K`
  return String(Math.round(value))
}

// Navigation helpers
const navigateToMessages = () => {
  router.push({ name: 'owner-messages' })
}

// Initialise store data on mount
onMounted(() => {
  dashboardStore.initialize()
})
</script>
