<!--
  Tenant Distribution Chart Component

  Displays tenant distribution using interactive pie/donut charts.
  Supports multiple distribution types: health status, size, activity level.
-->
<template>
  <div class="tenant-distribution-chart bg-white dark:bg-gray-800 rounded-lg shadow">
    <div class="p-6">
      <!-- Header with Type Selector -->
      <div class="flex items-center justify-between mb-6">
        <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
          {{ tr('analytics.distribution.title') }}
        </h2>
        <div class="flex items-center gap-2">
          <label for="distribution-type" class="sr-only">{{ tr('analytics.distribution.type') }}</label>
          <select
            id="distribution-type"
            v-model="selectedType"
            class="text-sm rounded-md border-gray-300 focus:border-blue-500 focus:ring-blue-500 dark:bg-gray-700 dark:border-gray-600 dark:text-white"
          >
            <option value="health">{{ tr('analytics.distribution.byHealth') }}</option>
            <option value="size">{{ tr('analytics.distribution.bySize') }}</option>
            <option value="activity">{{ tr('analytics.distribution.byActivity') }}</option>
          </select>
        </div>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <!-- Chart -->
        <div class="flex items-center justify-center">
          <div class="relative w-64 h-64">
            <svg
              viewBox="0 0 200 200"
              class="w-full h-full transform -rotate-90"
              role="img"
              :aria-label="tr('analytics.distribution.chartLabel', { type: selectedType })"
            >
              <!-- Donut segments -->
              <g v-for="(segment, index) in chartSegments" :key="segment.label">
                <path
                  :d="segment.path"
                  :fill="segment.color"
                  :class="[
                    'transition-opacity cursor-pointer',
                    hoveredSegment === segment.label ? 'opacity-100' : 'opacity-90'
                  ]"
                  @mouseenter="hoveredSegment = segment.label"
                  @mouseleave="hoveredSegment = null"
                  @click="toggleSegment(segment.label)"
                >
                  <title>{{ segment.label }}: {{ segment.value }} ({{ segment.percentage }}%)</title>
                </path>
              </g>

              <!-- Center circle for donut effect -->
              <circle
                cx="100"
                cy="100"
                r="50"
                fill="white"
                class="dark:fill-gray-800"
              />

              <!-- Center text -->
              <text
                x="100"
                y="95"
                text-anchor="middle"
                class="text-2xl font-bold fill-gray-900 dark:fill-white transform rotate-90"
                style="transform-origin: center"
              >
                {{ totalCount }}
              </text>
              <text
                x="100"
                y="110"
                text-anchor="middle"
                class="text-xs fill-gray-600 dark:fill-gray-400 transform rotate-90"
                style="transform-origin: center"
              >
                {{ tr('analytics.distribution.total') }}
              </text>
            </svg>

            <!-- Tooltip -->
            <div
              v-if="hoveredSegment"
              class="absolute top-1/2 left-1/2 transform -translate-x-1/2 -translate-y-1/2 pointer-events-none"
            >
              <div class="bg-gray-900 text-white text-xs rounded px-2 py-1 shadow-lg">
                {{ hoveredSegment }}
              </div>
            </div>
          </div>
        </div>

        <!-- Legend -->
        <div class="flex flex-col justify-center space-y-3">
          <div
            v-for="segment in chartSegments"
            :key="segment.label"
            class="flex items-center justify-between p-3 rounded-lg transition-colors cursor-pointer"
            :class="[
              hoveredSegment === segment.label || activeSegments.includes(segment.label)
                ? 'bg-gray-100 dark:bg-gray-700'
                : 'hover:bg-gray-50 dark:hover:bg-gray-750'
            ]"
            @mouseenter="hoveredSegment = segment.label"
            @mouseleave="hoveredSegment = null"
            @click="toggleSegment(segment.label)"
          >
            <div class="flex items-center gap-3">
              <div
                class="w-4 h-4 rounded-full flex-shrink-0"
                :style="{ backgroundColor: segment.color }"
                :aria-hidden="true"
              ></div>
              <span class="text-sm font-medium text-gray-900 dark:text-white">
                {{ segment.label }}
              </span>
            </div>
            <div class="flex items-center gap-3">
              <span class="text-sm font-medium text-gray-900 dark:text-white">
                {{ segment.value }}
              </span>
              <span class="text-xs text-gray-600 dark:text-gray-400 w-12 text-right">
                {{ segment.percentage.toFixed(1) }}%
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import type { TenantDistribution } from '@/services/healthApi'

// Props
interface Props {
  distribution: TenantDistribution
}

const props = defineProps<Props>()

// Composables
const { tr } = useRoleAwareI18n()

// State
const selectedType = ref<'health' | 'size' | 'activity'>('health')
const hoveredSegment = ref<string | null>(null)
const activeSegments = ref<string[]>([])

// Color schemes for different distribution types
const colorSchemes = {
  health: {
    healthy: '#10b981',
    warning: '#f59e0b',
    critical: '#ef4444',
    inactive: '#6b7280'
  },
  size: {
    small: '#3b82f6',
    medium: '#8b5cf6',
    large: '#ec4899',
    enterprise: '#f97316'
  },
  activity: {
    high: '#10b981',
    medium: '#3b82f6',
    low: '#f59e0b',
    inactive: '#6b7280'
  }
}

// Computed
const currentData = computed(() => {
  switch (selectedType.value) {
    case 'health':
      return props.distribution.by_health_status
    case 'size':
      return props.distribution.by_size
    case 'activity':
      return props.distribution.by_activity_level
    default:
      return props.distribution.by_health_status
  }
})

const totalCount = computed(() => {
  return Object.values(currentData.value).reduce((sum, count) => sum + count, 0)
})

const chartSegments = computed(() => {
  const data = currentData.value
  const total = totalCount.value
  const colors = colorSchemes[selectedType.value]

  let currentAngle = 0
  const segments: Array<{
    label: string
    value: number
    percentage: number
    color: string
    path: string
  }> = []

  Object.entries(data).forEach(([key, value]) => {
    const percentage = total > 0 ? (value / total) * 100 : 0
    const angle = (percentage / 100) * 360

    if (value > 0) {
      segments.push({
        label: formatLabel(key),
        value,
        percentage,
        color: colors[key as keyof typeof colors] || '#6b7280',
        path: createArcPath(100, 100, 70, 50, currentAngle, currentAngle + angle)
      })

      currentAngle += angle
    }
  })

  return segments
})

// Methods
const formatLabel = (key: string): string => {
  return key
    .split('_')
    .map(word => word.charAt(0).toUpperCase() + word.slice(1))
    .join(' ')
}

const toggleSegment = (label: string) => {
  const index = activeSegments.value.indexOf(label)
  if (index > -1) {
    activeSegments.value.splice(index, 1)
  } else {
    activeSegments.value.push(label)
  }
}

/**
 * Create SVG arc path for donut chart segment
 */
const createArcPath = (
  cx: number,
  cy: number,
  outerRadius: number,
  innerRadius: number,
  startAngle: number,
  endAngle: number
): string => {
  const startRadians = (startAngle * Math.PI) / 180
  const endRadians = (endAngle * Math.PI) / 180

  const outerStartX = cx + outerRadius * Math.cos(startRadians)
  const outerStartY = cy + outerRadius * Math.sin(startRadians)
  const outerEndX = cx + outerRadius * Math.cos(endRadians)
  const outerEndY = cy + outerRadius * Math.sin(endRadians)

  const innerStartX = cx + innerRadius * Math.cos(startRadians)
  const innerStartY = cy + innerRadius * Math.sin(startRadians)
  const innerEndX = cx + innerRadius * Math.cos(endRadians)
  const innerEndY = cy + innerRadius * Math.sin(endRadians)

  const largeArcFlag = endAngle - startAngle > 180 ? 1 : 0

  return [
    `M ${outerStartX} ${outerStartY}`,
    `A ${outerRadius} ${outerRadius} 0 ${largeArcFlag} 1 ${outerEndX} ${outerEndY}`,
    `L ${innerEndX} ${innerEndY}`,
    `A ${innerRadius} ${innerRadius} 0 ${largeArcFlag} 0 ${innerStartX} ${innerStartY}`,
    'Z'
  ].join(' ')
}
</script>

<style scoped>
/* Smooth transitions for chart segments */
path {
  transition: opacity 0.2s ease-in-out;
}

/* Legend item hover effect */
.cursor-pointer:hover {
  @apply transform transition-transform duration-200;
}
</style>
