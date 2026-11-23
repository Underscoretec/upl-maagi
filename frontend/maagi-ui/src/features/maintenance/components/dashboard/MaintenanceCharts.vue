<template>
  <div class="maintenance-charts grid grid-cols-1 lg:grid-cols-2 gap-6">
    <!-- Requests by Category -->
    <div class="bg-white rounded-lg shadow">
      <div class="px-5 py-4 border-b border-gray-200">
        <h3 class="text-sm font-medium text-gray-900">
          {{ $t('maintenance.agency.dashboard.charts.byCategory') }}
        </h3>
      </div>
      <div class="p-5">
        <div v-if="loading" class="h-48 flex items-center justify-center">
          <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
        </div>
        <div v-else class="space-y-3">
          <div
            v-for="item in categoryData"
            :key="item.category"
            class="flex items-center"
          >
            <div class="w-24 text-sm text-gray-600 truncate">
              {{ $t(`maintenance.${item.category}`) }}
            </div>
            <div class="flex-1 mx-3">
              <div class="h-4 bg-gray-100 rounded-full overflow-hidden">
                <div
                  class="h-full rounded-full transition-all duration-500"
                  :class="getCategoryColor(item.category)"
                  :style="{ width: `${item.percentage}%` }"
                ></div>
              </div>
            </div>
            <div class="w-12 text-right text-sm font-medium text-gray-900">
              {{ item.count }}
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Requests by Status -->
    <div class="bg-white rounded-lg shadow">
      <div class="px-5 py-4 border-b border-gray-200">
        <h3 class="text-sm font-medium text-gray-900">
          {{ $t('maintenance.agency.dashboard.charts.byStatus') }}
        </h3>
      </div>
      <div class="p-5">
        <div v-if="loading" class="h-48 flex items-center justify-center">
          <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
        </div>
        <div v-else>
          <!-- Donut chart representation -->
          <div class="flex items-center">
            <div class="relative w-32 h-32">
              <svg viewBox="0 0 100 100" class="transform -rotate-90">
                <circle
                  v-for="(segment, index) in statusSegments"
                  :key="segment.status"
                  :r="40"
                  cx="50"
                  cy="50"
                  fill="none"
                  :stroke="segment.color"
                  stroke-width="20"
                  :stroke-dasharray="`${segment.length} ${251.2 - segment.length}`"
                  :stroke-dashoffset="-segment.offset"
                  class="transition-all duration-500"
                />
              </svg>
              <div class="absolute inset-0 flex items-center justify-center">
                <div class="text-center">
                  <div class="text-2xl font-bold text-gray-900">{{ totalRequests }}</div>
                  <div class="text-xs text-gray-500">{{ $t('common.total') }}</div>
                </div>
              </div>
            </div>
            <div class="ml-6 flex-1 space-y-2">
              <div
                v-for="item in statusData"
                :key="item.status"
                class="flex items-center text-sm"
              >
                <span
                  class="w-3 h-3 rounded-full mr-2 flex-shrink-0"
                  :class="getStatusDotColor(item.status)"
                ></span>
                <span class="text-gray-600 flex-1">{{ $t(`maintenance.agency.status.${item.status}`) }}</span>
                <span class="font-medium text-gray-900">{{ item.count }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Requests by Priority -->
    <div class="bg-white rounded-lg shadow">
      <div class="px-5 py-4 border-b border-gray-200">
        <h3 class="text-sm font-medium text-gray-900">
          {{ $t('maintenance.agency.dashboard.charts.byPriority') }}
        </h3>
      </div>
      <div class="p-5">
        <div v-if="loading" class="h-32 flex items-center justify-center">
          <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
        </div>
        <div v-else class="grid grid-cols-4 gap-4">
          <div
            v-for="item in priorityData"
            :key="item.priority"
            class="text-center"
          >
            <div
              class="mx-auto w-12 h-12 rounded-full flex items-center justify-center text-lg font-bold"
              :class="getPriorityBgColor(item.priority)"
            >
              {{ item.count }}
            </div>
            <p class="mt-2 text-xs text-gray-600 capitalize">
              {{ $t(`maintenance.${item.priority}`) }}
            </p>
          </div>
        </div>
      </div>
    </div>

    <!-- Trend Chart (Weekly) -->
    <div class="bg-white rounded-lg shadow">
      <div class="px-5 py-4 border-b border-gray-200">
        <h3 class="text-sm font-medium text-gray-900">
          {{ $t('maintenance.agency.dashboard.charts.trends') }}
        </h3>
      </div>
      <div class="p-5">
        <div v-if="loading" class="h-32 flex items-center justify-center">
          <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
        </div>
        <div v-else class="h-32">
          <!-- Simple bar chart for weekly trends -->
          <div class="flex items-end justify-between h-full space-x-2">
            <div
              v-for="(day, index) in weeklyTrend"
              :key="index"
              class="flex-1 flex flex-col items-center"
            >
              <div
                class="w-full bg-blue-500 rounded-t transition-all duration-500"
                :style="{ height: `${(day.count / maxWeeklyCount) * 100}%`, minHeight: day.count > 0 ? '8px' : '0' }"
              ></div>
              <span class="mt-2 text-xs text-gray-500">{{ day.label }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

export interface CategoryDataItem {
  category: string
  count: number
  percentage: number
}

export interface StatusDataItem {
  status: string
  count: number
}

export interface PriorityDataItem {
  priority: string
  count: number
}

export interface WeeklyTrendItem {
  label: string
  count: number
}

const props = withDefaults(
  defineProps<{
    categoryData: CategoryDataItem[]
    statusData: StatusDataItem[]
    priorityData: PriorityDataItem[]
    weeklyTrend: WeeklyTrendItem[]
    loading?: boolean
  }>(),
  {
    loading: false
  }
)

const totalRequests = computed(() => {
  return props.statusData.reduce((sum, item) => sum + item.count, 0)
})

const maxWeeklyCount = computed(() => {
  return Math.max(...props.weeklyTrend.map(d => d.count), 1)
})

const statusSegments = computed(() => {
  const total = totalRequests.value || 1
  const circumference = 2 * Math.PI * 40 // 251.2

  let offset = 0
  return props.statusData.map(item => {
    const length = (item.count / total) * circumference
    const segment = {
      status: item.status,
      length,
      offset,
      color: getStatusColor(item.status)
    }
    offset += length
    return segment
  })
})

function getCategoryColor(category: string): string {
  const colors: Record<string, string> = {
    plumbing: 'bg-blue-500',
    electrical: 'bg-yellow-500',
    hvac: 'bg-green-500',
    appliance: 'bg-purple-500',
    carpentry: 'bg-orange-500',
    painting: 'bg-pink-500',
    cleaning: 'bg-cyan-500',
    landscaping: 'bg-lime-500',
    pest: 'bg-red-500',
    security: 'bg-gray-500',
    flooring: 'bg-amber-500',
    roofing: 'bg-indigo-500',
    general: 'bg-slate-500',
    other: 'bg-gray-400'
  }
  return colors[category] || 'bg-gray-500'
}

function getStatusColor(status: string): string {
  const colors: Record<string, string> = {
    submitted: '#3B82F6', // blue
    acknowledged: '#6366F1', // indigo
    assigned: '#8B5CF6', // purple
    in_progress: '#EAB308', // yellow
    waiting_parts: '#F97316', // orange
    waiting_approval: '#EC4899', // pink
    completed: '#22C55E', // green
    closed: '#6B7280', // gray
    cancelled: '#EF4444', // red
    on_hold: '#9CA3AF' // gray-400
  }
  return colors[status] || '#6B7280'
}

function getStatusDotColor(status: string): string {
  const colors: Record<string, string> = {
    submitted: 'bg-blue-500',
    acknowledged: 'bg-indigo-500',
    assigned: 'bg-purple-500',
    in_progress: 'bg-yellow-500',
    waiting_parts: 'bg-orange-500',
    waiting_approval: 'bg-pink-500',
    completed: 'bg-green-500',
    closed: 'bg-gray-500',
    cancelled: 'bg-red-500',
    on_hold: 'bg-gray-400'
  }
  return colors[status] || 'bg-gray-500'
}

function getPriorityBgColor(priority: string): string {
  const colors: Record<string, string> = {
    urgent: 'bg-red-100 text-red-700',
    high: 'bg-orange-100 text-orange-700',
    medium: 'bg-yellow-100 text-yellow-700',
    low: 'bg-green-100 text-green-700'
  }
  return colors[priority] || 'bg-gray-100 text-gray-700'
}
</script>
