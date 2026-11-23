<template>
  <div class="maintenance-kpi-cards">
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <!-- Open Requests -->
      <div class="bg-white rounded-lg shadow px-5 py-4 border-l-4 border-blue-500">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium text-gray-500 truncate">
              {{ $t('maintenance.agency.dashboard.kpis.openRequests') }}
            </p>
            <p class="mt-1 text-3xl font-semibold text-gray-900">
              {{ loading ? '...' : stats.openRequests }}
            </p>
          </div>
          <div class="flex-shrink-0">
            <div class="h-12 w-12 bg-blue-100 rounded-full flex items-center justify-center">
              <ClipboardDocumentListIcon class="h-6 w-6 text-blue-600" />
            </div>
          </div>
        </div>
        <div v-if="!loading" class="mt-2">
          <span
            class="text-xs font-medium"
            :class="getTrendClass(stats.openRequestsTrend)"
          >
            <component :is="getTrendIcon(stats.openRequestsTrend)" class="h-3 w-3 inline mr-0.5" />
            {{ formatTrend(stats.openRequestsTrend) }}
          </span>
          <span class="text-xs text-gray-500 ml-1">{{ $t('common.vsLastWeek') }}</span>
        </div>
      </div>

      <!-- In Progress -->
      <div class="bg-white rounded-lg shadow px-5 py-4 border-l-4 border-yellow-500">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium text-gray-500 truncate">
              {{ $t('maintenance.agency.dashboard.kpis.inProgress') }}
            </p>
            <p class="mt-1 text-3xl font-semibold text-gray-900">
              {{ loading ? '...' : stats.inProgress }}
            </p>
          </div>
          <div class="flex-shrink-0">
            <div class="h-12 w-12 bg-yellow-100 rounded-full flex items-center justify-center">
              <WrenchIcon class="h-6 w-6 text-yellow-600" />
            </div>
          </div>
        </div>
        <div v-if="!loading && stats.assignedCount !== undefined" class="mt-2">
          <span class="text-xs text-gray-500">
            {{ stats.assignedCount }} {{ $t('maintenance.agency.status.assigned') }}
          </span>
        </div>
      </div>

      <!-- Completed This Month -->
      <div class="bg-white rounded-lg shadow px-5 py-4 border-l-4 border-green-500">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium text-gray-500 truncate">
              {{ $t('maintenance.agency.dashboard.kpis.completedThisMonth') }}
            </p>
            <p class="mt-1 text-3xl font-semibold text-gray-900">
              {{ loading ? '...' : stats.completedThisMonth }}
            </p>
          </div>
          <div class="flex-shrink-0">
            <div class="h-12 w-12 bg-green-100 rounded-full flex items-center justify-center">
              <CheckCircleIcon class="h-6 w-6 text-green-600" />
            </div>
          </div>
        </div>
        <div v-if="!loading" class="mt-2">
          <span
            class="text-xs font-medium"
            :class="getTrendClass(stats.completedTrend)"
          >
            <component :is="getTrendIcon(stats.completedTrend)" class="h-3 w-3 inline mr-0.5" />
            {{ formatTrend(stats.completedTrend) }}
          </span>
          <span class="text-xs text-gray-500 ml-1">{{ $t('common.vsLastMonth') }}</span>
        </div>
      </div>

      <!-- Average Resolution Time -->
      <div class="bg-white rounded-lg shadow px-5 py-4 border-l-4 border-purple-500">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium text-gray-500 truncate">
              {{ $t('maintenance.agency.dashboard.kpis.averageResolutionTime') }}
            </p>
            <p class="mt-1 text-3xl font-semibold text-gray-900">
              {{ loading ? '...' : formatDuration(stats.averageResolutionTime) }}
            </p>
          </div>
          <div class="flex-shrink-0">
            <div class="h-12 w-12 bg-purple-100 rounded-full flex items-center justify-center">
              <ClockIcon class="h-6 w-6 text-purple-600" />
            </div>
          </div>
        </div>
        <div v-if="!loading" class="mt-2">
          <span
            class="text-xs font-medium"
            :class="getTrendClass(-stats.resolutionTimeTrend)"
          >
            <component :is="getTrendIcon(-stats.resolutionTimeTrend)" class="h-3 w-3 inline mr-0.5" />
            {{ formatTrend(stats.resolutionTimeTrend, true) }}
          </span>
          <span class="text-xs text-gray-500 ml-1">{{ $t('common.vsLastMonth') }}</span>
        </div>
      </div>
    </div>

    <!-- Secondary KPIs (collapsible) -->
    <div v-if="showSecondaryKPIs" class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4 mt-4">
      <!-- Emergency Requests -->
      <div class="bg-white rounded-lg shadow px-5 py-4">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium text-gray-500">
              {{ $t('maintenance.agency.dashboard.kpis.emergencyRequests') }}
            </p>
            <p class="mt-1 text-2xl font-semibold" :class="stats.emergencyRequests > 0 ? 'text-red-600' : 'text-gray-900'">
              {{ stats.emergencyRequests }}
            </p>
          </div>
          <ExclamationTriangleIcon class="h-8 w-8 text-red-500" />
        </div>
      </div>

      <!-- Overdue Requests -->
      <div class="bg-white rounded-lg shadow px-5 py-4">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium text-gray-500">
              {{ $t('maintenance.agency.dashboard.kpis.overdueRequests') }}
            </p>
            <p class="mt-1 text-2xl font-semibold" :class="stats.overdueRequests > 0 ? 'text-orange-600' : 'text-gray-900'">
              {{ stats.overdueRequests }}
            </p>
          </div>
          <ClockIcon class="h-8 w-8 text-orange-500" />
        </div>
      </div>

      <!-- Pending Approval -->
      <div class="bg-white rounded-lg shadow px-5 py-4">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium text-gray-500">
              {{ $t('maintenance.agency.dashboard.kpis.pendingApproval') }}
            </p>
            <p class="mt-1 text-2xl font-semibold text-gray-900">
              {{ stats.pendingApproval }}
            </p>
          </div>
          <DocumentCheckIcon class="h-8 w-8 text-blue-500" />
        </div>
      </div>

      <!-- Satisfaction Rating -->
      <div class="bg-white rounded-lg shadow px-5 py-4">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium text-gray-500">
              {{ $t('maintenance.agency.dashboard.kpis.satisfactionRating') }}
            </p>
            <div class="mt-1 flex items-center">
              <p class="text-2xl font-semibold text-gray-900">{{ stats.satisfactionRating.toFixed(1) }}</p>
              <span class="text-sm text-gray-500 ml-1">/5</span>
              <div class="ml-2 flex">
                <StarIcon
                  v-for="i in 5"
                  :key="i"
                  class="h-4 w-4"
                  :class="i <= Math.round(stats.satisfactionRating) ? 'text-yellow-400 fill-current' : 'text-gray-300'"
                />
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Toggle button -->
    <div class="mt-4 text-center">
      <button
        @click="showSecondaryKPIs = !showSecondaryKPIs"
        class="text-sm text-gray-500 hover:text-gray-700"
      >
        {{ showSecondaryKPIs ? $t('common.showLess') : $t('common.showMore') }}
        <ChevronDownIcon
          class="h-4 w-4 inline ml-1 transition-transform"
          :class="{ 'rotate-180': showSecondaryKPIs }"
        />
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, type Component } from 'vue'
import {
  ClipboardDocumentListIcon,
  WrenchIcon,
  CheckCircleIcon,
  ClockIcon,
  ExclamationTriangleIcon,
  DocumentCheckIcon,
  StarIcon,
  ChevronDownIcon,
  ArrowTrendingUpIcon,
  ArrowTrendingDownIcon,
  MinusIcon
} from '@heroicons/vue/24/outline'
import type { AgencyMaintenanceDashboardStats } from '../../types/maintenance'

const props = withDefaults(
  defineProps<{
    stats: AgencyMaintenanceDashboardStats
    loading?: boolean
  }>(),
  {
    loading: false
  }
)

const showSecondaryKPIs = ref(false)

function getTrendClass(trend: number): string {
  if (trend > 0) return 'text-green-600'
  if (trend < 0) return 'text-red-600'
  return 'text-gray-500'
}

function getTrendIcon(trend: number): Component {
  if (trend > 0) return ArrowTrendingUpIcon
  if (trend < 0) return ArrowTrendingDownIcon
  return MinusIcon
}

function formatTrend(trend: number, inverse = false): string {
  const value = Math.abs(trend)
  const sign = trend > 0 ? '+' : trend < 0 ? '-' : ''
  return `${sign}${value}%`
}

function formatDuration(hours: number): string {
  if (hours < 1) return `${Math.round(hours * 60)}m`
  if (hours < 24) return `${Math.round(hours)}h`
  return `${Math.round(hours / 24)}d`
}
</script>
