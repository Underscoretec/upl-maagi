<template>
  <div class="relative">
    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center h-64">
      <div class="text-center">
        <svg class="animate-spin h-8 w-8 text-primary-600 mx-auto" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
        </svg>
        <p class="mt-2 text-sm text-gray-500">{{ $t('tenant.analytics.loading') }}</p>
      </div>
    </div>

    <!-- Chart Content -->
    <div v-else class="space-y-4">
      <!-- Legend -->
      <div class="flex items-center justify-center space-x-6">
        <div class="flex items-center">
          <div class="w-3 h-3 bg-blue-500 rounded-full mr-2"></div>
          <span class="text-sm text-gray-600">{{ $t('tenant.analytics.charts.tenantGrowth.total') }}</span>
        </div>
        <div class="flex items-center">
          <div class="w-3 h-3 bg-green-500 rounded-full mr-2"></div>
          <span class="text-sm text-gray-600">{{ $t('tenant.analytics.charts.tenantGrowth.active') }}</span>
        </div>
        <div class="flex items-center">
          <div class="w-3 h-3 bg-purple-500 rounded-full mr-2"></div>
          <span class="text-sm text-gray-600">{{ $t('tenant.analytics.charts.tenantGrowth.new') }}</span>
        </div>
      </div>

      <!-- Simplified Chart Visualization -->
      <div class="h-64">
        <svg
          :width="chartWidth"
          :height="chartHeight"
          class="w-full h-full"
          viewBox="0 0 800 300"
          preserveAspectRatio="xMidYMid meet"
        >
          <!-- Grid lines -->
          <defs>
            <pattern id="grid" width="40" height="30" patternUnits="userSpaceOnUse">
              <path d="M 40 0 L 0 0 0 30" fill="none" stroke="#f3f4f6" stroke-width="1"/>
            </pattern>
          </defs>
          <rect width="100%" height="100%" fill="url(#grid)" />

          <!-- Y-axis labels -->
          <g v-for="(tick, index) in yAxisTicks" :key="`y-${index}`">
            <text
              :x="50"
              :y="280 - (tick.value / maxValue) * 240"
              class="text-xs fill-gray-500"
              text-anchor="end"
              dominant-baseline="middle"
            >
              {{ tick.label }}
            </text>
          </g>

          <!-- X-axis labels -->
          <g v-for="(point, index) in displayData" :key="`x-${index}`">
            <text
              v-if="index % labelInterval === 0"
              :x="80 + (index * (680 / (displayData.length - 1)))"
              y="295"
              class="text-xs fill-gray-500"
              text-anchor="middle"
            >
              {{ formatDate(point.date) }}
            </text>
          </g>

          <!-- Data lines -->
          <!-- Total tenants line -->
          <polyline
            :points="totalLinePoints"
            fill="none"
            stroke="#3b82f6"
            stroke-width="2"
            class="drop-shadow-sm"
          />

          <!-- Active tenants line -->
          <polyline
            :points="activeLinePoints"
            fill="none"
            stroke="#10b981"
            stroke-width="2"
            class="drop-shadow-sm"
          />

          <!-- New tenants bars -->
          <g v-for="(point, index) in displayData" :key="`bar-${index}`">
            <rect
              :x="75 + (index * (680 / (displayData.length - 1)))"
              :y="280 - (point.new / maxValue) * 240"
              width="10"
              :height="(point.new / maxValue) * 240"
              fill="#8b5cf6"
              opacity="0.7"
              class="drop-shadow-sm"
            />
          </g>

          <!-- Data points -->
          <g v-for="(point, index) in displayData" :key="`point-${index}`">
            <!-- Total tenants point -->
            <circle
              :cx="80 + (index * (680 / (displayData.length - 1)))"
              :cy="280 - (point.total / maxValue) * 240"
              r="3"
              fill="#3b82f6"
              class="drop-shadow-sm cursor-pointer hover:r-4 transition-all"
              @mouseenter="showTooltip($event, point, 'total')"
              @mouseleave="hideTooltip"
            />

            <!-- Active tenants point -->
            <circle
              :cx="80 + (index * (680 / (displayData.length - 1)))"
              :cy="280 - (point.active / maxValue) * 240"
              r="3"
              fill="#10b981"
              class="drop-shadow-sm cursor-pointer hover:r-4 transition-all"
              @mouseenter="showTooltip($event, point, 'active')"
              @mouseleave="hideTooltip"
            />
          </g>
        </svg>
      </div>

      <!-- Summary Stats -->
      <div class="grid grid-cols-3 gap-4 pt-4 border-t border-gray-200">
        <div class="text-center">
          <div class="text-lg font-semibold text-blue-600">{{ totalGrowth }}%</div>
          <div class="text-xs text-gray-500">{{ $t('tenant.analytics.charts.tenantGrowth.totalGrowth') }}</div>
        </div>
        <div class="text-center">
          <div class="text-lg font-semibold text-green-600">{{ activeRate }}%</div>
          <div class="text-xs text-gray-500">{{ $t('tenant.analytics.charts.tenantGrowth.activeRate') }}</div>
        </div>
        <div class="text-center">
          <div class="text-lg font-semibold text-purple-600">{{ averageNew }}</div>
          <div class="text-xs text-gray-500">{{ $t('tenant.analytics.charts.tenantGrowth.avgNew') }}</div>
        </div>
      </div>
    </div>

    <!-- Tooltip -->
    <div
      v-if="tooltip.show"
      :style="{ left: tooltip.x + 'px', top: tooltip.y + 'px' }"
      class="absolute z-10 bg-gray-900 text-white text-xs rounded px-2 py-1 pointer-events-none transform -translate-x-1/2 -translate-y-full -mt-2"
    >
      <div class="font-medium">{{ formatDate(tooltip.data?.date) }}</div>
      <div>{{ tooltip.metric }}: {{ tooltip.data?.[tooltip.type] }}</div>
      <div class="absolute bottom-0 left-1/2 transform -translate-x-1/2 translate-y-full">
        <div class="w-0 h-0 border-l-4 border-r-4 border-t-4 border-transparent border-t-gray-900"></div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'

interface TenantGrowthData {
  date: string
  total: number
  active: number
  new: number
}

interface Props {
  data: TenantGrowthData[]
  timeRange: string
  loading: boolean
}

const props = defineProps<Props>()
const { t } = useI18n()

// Chart dimensions
const chartWidth = 800
const chartHeight = 300

// Tooltip state
const tooltip = ref({
  show: false,
  x: 0,
  y: 0,
  data: null as TenantGrowthData | null,
  type: 'total' as 'total' | 'active' | 'new',
  metric: ''
})

// Computed properties
const displayData = computed(() => {
  if (!props.data || props.data.length === 0) return []

  // Sample data if too many points for display
  const maxPoints = 30
  if (props.data.length <= maxPoints) return props.data

  const step = Math.ceil(props.data.length / maxPoints)
  return props.data.filter((_, index) => index % step === 0)
})

const maxValue = computed(() => {
  if (!displayData.value.length) return 100
  return Math.max(...displayData.value.map(d => Math.max(d.total, d.active, d.new))) * 1.1
})

const yAxisTicks = computed(() => {
  const ticks = []
  const step = maxValue.value / 5
  for (let i = 0; i <= 5; i++) {
    ticks.push({
      value: i * step,
      label: Math.round(i * step).toString()
    })
  }
  return ticks
})

const labelInterval = computed(() => {
  const dataLength = displayData.value.length
  if (dataLength <= 7) return 1
  if (dataLength <= 14) return 2
  if (dataLength <= 30) return 5
  return Math.ceil(dataLength / 6)
})

const totalLinePoints = computed(() => {
  return displayData.value.map((point, index) => {
    const x = 80 + (index * (680 / (displayData.value.length - 1)))
    const y = 280 - (point.total / maxValue.value) * 240
    return `${x},${y}`
  }).join(' ')
})

const activeLinePoints = computed(() => {
  return displayData.value.map((point, index) => {
    const x = 80 + (index * (680 / (displayData.value.length - 1)))
    const y = 280 - (point.active / maxValue.value) * 240
    return `${x},${y}`
  }).join(' ')
})

// Summary calculations
const totalGrowth = computed(() => {
  if (displayData.value.length < 2) return 0
  const first = displayData.value[0].total
  const last = displayData.value[displayData.value.length - 1].total
  return Math.round(((last - first) / first) * 100)
})

const activeRate = computed(() => {
  if (!displayData.value.length) return 0
  const latest = displayData.value[displayData.value.length - 1]
  return Math.round((latest.active / latest.total) * 100)
})

const averageNew = computed(() => {
  if (!displayData.value.length) return 0
  const total = displayData.value.reduce((sum, point) => sum + point.new, 0)
  return Math.round(total / displayData.value.length)
})

// Methods
const formatDate = (dateString: string) => {
  if (props.timeRange === '7d') {
    return formatCalendarDate(dateString, { format: { weekday: 'short' } })
  } else if (props.timeRange === '30d') {
    return formatCalendarDate(dateString, { format: { month: 'short', day: 'numeric' } })
  } else {
    return formatCalendarDate(dateString, { format: { month: 'short', year: '2-digit' } })
  }
}

const showTooltip = (event: MouseEvent, data: TenantGrowthData, type: 'total' | 'active' | 'new') => {
  const rect = (event.target as Element).getBoundingClientRect()
  const container = (event.target as Element).closest('.relative')?.getBoundingClientRect()

  if (container) {
    tooltip.value = {
      show: true,
      x: rect.left - container.left + rect.width / 2,
      y: rect.top - container.top,
      data,
      type,
      metric: type === 'total' ? t('tenant.analytics.charts.tenantGrowth.total') :
               type === 'active' ? t('tenant.analytics.charts.tenantGrowth.active') :
               t('tenant.analytics.charts.tenantGrowth.new')
    }
  }
}

const hideTooltip = () => {
  tooltip.value.show = false
}
</script>