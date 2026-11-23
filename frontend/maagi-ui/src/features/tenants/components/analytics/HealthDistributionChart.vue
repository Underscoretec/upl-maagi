<template>
  <div class="relative">
    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center h-48">
      <div class="text-center">
        <svg class="animate-spin h-6 w-6 text-primary-600 mx-auto" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
        </svg>
        <p class="mt-2 text-xs text-gray-500">{{ $t('tenant.analytics.loading') }}</p>
      </div>
    </div>

    <!-- Chart Content -->
    <div v-else class="space-y-4">
      <!-- Donut Chart -->
      <div class="flex justify-center">
        <svg width="200" height="200" viewBox="0 0 200 200" class="transform -rotate-90">
          <circle
            cx="100"
            cy="100"
            r="80"
            fill="none"
            stroke="#f3f4f6"
            stroke-width="20"
          />
          <!-- Data segments -->
          <circle
            v-for="(segment, index) in chartSegments"
            :key="index"
            cx="100"
            cy="100"
            r="80"
            fill="none"
            :stroke="segment.color"
            stroke-width="20"
            :stroke-dasharray="segment.dashArray"
            :stroke-dashoffset="segment.dashOffset"
            class="transition-all duration-300 hover:stroke-width-24 cursor-pointer"
            @mouseenter="showSegmentTooltip($event, segment)"
            @mouseleave="hideTooltip"
          />
          <!-- Center text -->
          <text
            x="100"
            y="95"
            text-anchor="middle"
            class="text-lg font-semibold fill-gray-900 transform rotate-90"
            style="transform-origin: 100px 100px;"
          >
            {{ totalTenants }}
          </text>
          <text
            x="100"
            y="110"
            text-anchor="middle"
            class="text-xs fill-gray-500 transform rotate-90"
            style="transform-origin: 100px 100px;"
          >
            {{ $t('tenant.analytics.charts.healthDistribution.total') }}
          </text>
        </svg>
      </div>

      <!-- Legend -->
      <div class="space-y-2">
        <div
          v-for="item in data"
          :key="item.range"
          class="flex items-center justify-between py-2 px-3 rounded-lg hover:bg-gray-50 cursor-pointer"
          @mouseenter="highlightSegment(item.range)"
          @mouseleave="clearHighlight"
        >
          <div class="flex items-center">
            <div
              class="w-3 h-3 rounded-full mr-3"
              :style="{ backgroundColor: getColorForRange(item.range) }"
            ></div>
            <span class="text-sm font-medium text-gray-900">{{ item.range }}</span>
          </div>
          <div class="text-right">
            <div class="text-sm font-semibold text-gray-900">{{ item.count }}</div>
            <div class="text-xs text-gray-500">{{ item.percentage.toFixed(1) }}%</div>
          </div>
        </div>
      </div>

      <!-- Summary -->
      <div class="pt-4 border-t border-gray-200">
        <div class="grid grid-cols-2 gap-4">
          <div class="text-center">
            <div class="text-lg font-semibold text-green-600">{{ healthyPercentage }}%</div>
            <div class="text-xs text-gray-500">{{ $t('tenant.analytics.charts.healthDistribution.healthy') }}</div>
          </div>
          <div class="text-center">
            <div class="text-lg font-semibold text-yellow-600">{{ averageScore }}</div>
            <div class="text-xs text-gray-500">{{ $t('tenant.analytics.charts.healthDistribution.avgScore') }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Tooltip -->
    <div
      v-if="tooltip.show"
      :style="{ left: tooltip.x + 'px', top: tooltip.y + 'px' }"
      class="absolute z-10 bg-gray-900 text-white text-xs rounded px-3 py-2 pointer-events-none transform -translate-x-1/2 -translate-y-full -mt-2"
    >
      <div class="font-medium">{{ tooltip.range }}</div>
      <div>{{ $t('tenant.analytics.charts.healthDistribution.tenants') }}: {{ tooltip.count }}</div>
      <div>{{ $t('tenant.analytics.charts.healthDistribution.percentage') }}: {{ tooltip.percentage }}%</div>
      <div class="absolute bottom-0 left-1/2 transform -translate-x-1/2 translate-y-full">
        <div class="w-0 h-0 border-l-4 border-r-4 border-t-4 border-transparent border-t-gray-900"></div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

interface HealthDistributionData {
  range: string
  count: number
  percentage: number
}

interface Props {
  data: HealthDistributionData[]
  loading: boolean
}

const props = defineProps<Props>()
const { t } = useI18n()

// Colors for health ranges
const healthColors = {
  '90-100%': '#10b981', // green-500
  '80-89%': '#84cc16',  // lime-500
  '70-79%': '#eab308',  // yellow-500
  '60-69%': '#f97316',  // orange-500
  '0-59%': '#ef4444'    // red-500
}

// Tooltip state
const tooltip = ref({
  show: false,
  x: 0,
  y: 0,
  range: '',
  count: 0,
  percentage: 0
})

const highlightedSegment = ref<string | null>(null)

// Computed properties
const totalTenants = computed(() => {
  return props.data.reduce((sum, item) => sum + item.count, 0)
})

const chartSegments = computed(() => {
  const circumference = 2 * Math.PI * 80 // radius = 80
  let currentOffset = 0

  return props.data.map(item => {
    const segmentLength = (item.percentage / 100) * circumference
    const dashArray = `${segmentLength} ${circumference - segmentLength}`
    const dashOffset = -currentOffset

    currentOffset += segmentLength

    return {
      ...item,
      color: getColorForRange(item.range),
      dashArray,
      dashOffset
    }
  })
})

const healthyPercentage = computed(() => {
  const healthyRanges = ['90-100%', '80-89%']
  const healthyCount = props.data
    .filter(item => healthyRanges.includes(item.range))
    .reduce((sum, item) => sum + item.count, 0)

  return totalTenants.value > 0 ? Math.round((healthyCount / totalTenants.value) * 100) : 0
})

const averageScore = computed(() => {
  // Calculate weighted average based on range midpoints
  const weightedSum = props.data.reduce((sum, item) => {
    const midpoint = getRangeMidpoint(item.range)
    return sum + (midpoint * item.count)
  }, 0)

  return totalTenants.value > 0 ? Math.round(weightedSum / totalTenants.value) : 0
})

// Methods
const getColorForRange = (range: string): string => {
  return healthColors[range as keyof typeof healthColors] || '#6b7280'
}

const getRangeMidpoint = (range: string): number => {
  const midpoints = {
    '90-100%': 95,
    '80-89%': 84.5,
    '70-79%': 74.5,
    '60-69%': 64.5,
    '0-59%': 30
  }
  return midpoints[range as keyof typeof midpoints] || 50
}

const showSegmentTooltip = (event: MouseEvent, segment: any) => {
  const rect = (event.target as Element).getBoundingClientRect()
  const container = (event.target as Element).closest('.relative')?.getBoundingClientRect()

  if (container) {
    tooltip.value = {
      show: true,
      x: rect.left - container.left + rect.width / 2,
      y: rect.top - container.top,
      range: segment.range,
      count: segment.count,
      percentage: segment.percentage
    }
  }
}

const hideTooltip = () => {
  tooltip.value.show = false
}

const highlightSegment = (range: string) => {
  highlightedSegment.value = range
}

const clearHighlight = () => {
  highlightedSegment.value = null
}
</script>