<!--
  HealthTrendChart Component

  Line chart displaying health score trends over time with
  multi-dimensional data, selectable time periods, and interactive tooltips.
-->
<template>
  <div
    class="health-trend-chart"
    role="region"
    :aria-label="tr('health.trends.chartLabel')"
  >
    <!-- Chart Header -->
    <div class="chart-header">
      <div class="header-content">
        <h3 class="chart-title">{{ tr('health.trends.title') }}</h3>
        <p class="chart-subtitle">{{ tr('health.trends.subtitle') }}</p>
      </div>

      <!-- Period Selector -->
      <div class="period-selector" role="group" :aria-label="tr('health.trends.periodSelector')">
        <button
          v-for="periodOption in periodOptions"
          :key="periodOption.value"
          type="button"
          class="period-button"
          :class="{ 'period-active': period === periodOption.value }"
          :aria-pressed="period === periodOption.value"
          @click="handlePeriodChange(periodOption.value)"
        >
          {{ tr(periodOption.labelKey) }}
        </button>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="loading-container" :aria-label="tr('common.loading')">
      <div class="skeleton-chart">
        <div class="skeleton-axes" />
        <div class="skeleton-line" />
        <div class="skeleton-line skeleton-line-2" />
        <div class="skeleton-line skeleton-line-3" />
      </div>
      <div class="skeleton-legend">
        <div v-for="n in 5" :key="n" class="skeleton-legend-item" />
      </div>
    </div>

    <!-- Chart Content -->
    <div v-else-if="chartData.length > 0" class="chart-content">
      <!-- SVG Chart -->
      <div class="chart-container" ref="chartContainer">
        <svg
          class="trend-chart-svg"
          :viewBox="`0 0 ${chartWidth} ${chartHeight}`"
          preserveAspectRatio="xMidYMid meet"
          role="img"
          :aria-label="tr('health.trends.chartDescription')"
        >
          <!-- Grid Lines -->
          <g class="grid-lines">
            <line
              v-for="i in 5"
              :key="`grid-${i}`"
              :x1="padding.left"
              :y1="padding.top + ((chartHeight - padding.top - padding.bottom) / 4) * (i - 1)"
              :x2="chartWidth - padding.right"
              :y2="padding.top + ((chartHeight - padding.top - padding.bottom) / 4) * (i - 1)"
              class="grid-line"
            />
          </g>

          <!-- Y-axis Labels -->
          <g class="y-axis">
            <text
              v-for="i in 5"
              :key="`y-label-${i}`"
              :x="padding.left - 10"
              :y="padding.top + ((chartHeight - padding.top - padding.bottom) / 4) * (i - 1) + 5"
              class="axis-label"
              text-anchor="end"
            >
              {{ 100 - ((i - 1) * 25) }}
            </text>
          </g>

          <!-- Trend Lines -->
          <g class="trend-lines">
            <path
              v-for="dimension in visibleDimensions"
              :key="dimension.key"
              :d="generateLinePath(dimension.key)"
              :class="['trend-line', `line-${dimension.color}`]"
              fill="none"
              :stroke-width="dimension.visible ? 2 : 0"
              @mouseenter="handleLineHover(dimension.key)"
              @mouseleave="handleLineLeave"
            />
          </g>

          <!-- Data Points -->
          <g class="data-points">
            <circle
              v-for="(point, index) in hoveredPoints"
              :key="`point-${index}`"
              :cx="point.x"
              :cy="point.y"
              :r="4"
              :class="`point-${point.color}`"
              @mouseenter="showTooltip(point, $event)"
              @mouseleave="hideTooltip"
            />
          </g>

          <!-- Hover Line -->
          <line
            v-if="hoverX !== null"
            :x1="hoverX"
            :y1="padding.top"
            :x2="hoverX"
            :y2="chartHeight - padding.bottom"
            class="hover-line"
          />
        </svg>

        <!-- Tooltip -->
        <div
          v-if="tooltip.visible"
          class="chart-tooltip"
          :style="{ left: `${tooltip.x}px`, top: `${tooltip.y}px` }"
          role="tooltip"
        >
          <div class="tooltip-header">
            <Icon :name="tooltip.dimension.icon" class="tooltip-icon" aria-hidden="true" />
            <span class="tooltip-title">{{ tr(tooltip.dimension.labelKey) }}</span>
          </div>
          <div class="tooltip-value">
            <span class="tooltip-score">{{ Math.round(tooltip.value) }}</span>
            <span class="tooltip-date">{{ formatTooltipDate(tooltip.timestamp) }}</span>
          </div>
        </div>
      </div>

      <!-- Legend -->
      <div class="chart-legend" role="group" :aria-label="tr('health.trends.legend')">
        <button
          v-for="dimension in dimensions"
          :key="dimension.key"
          type="button"
          class="legend-item"
          :class="{ 'legend-inactive': !dimension.visible }"
          :aria-pressed="dimension.visible"
          @click="toggleDimension(dimension.key)"
        >
          <span class="legend-indicator" :class="`bg-${dimension.color}`" />
          <Icon :name="dimension.icon" class="legend-icon" aria-hidden="true" />
          <span class="legend-label">{{ tr(dimension.labelKey) }}</span>
        </button>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else class="empty-state">
      <Icon name="bar-chart" class="empty-icon" aria-hidden="true" />
      <h4 class="empty-title">{{ tr('health.trends.empty.title') }}</h4>
      <p class="empty-message">{{ tr('health.trends.empty.message') }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import Icon from '@/components/BaseIcon.vue'
import type { HealthTrendDataPoint } from '@/services/healthApi'
import { formatTimestamp } from '@/utils/date'

// Props
interface HealthTrendChartProps {
  trendData: HealthTrendDataPoint[]
  period?: string
  loading?: boolean
}

const props = withDefaults(defineProps<HealthTrendChartProps>(), {
  period: '7d',
  loading: false
})

// Emits
interface HealthTrendChartEmits {
  'period-changed': [period: string]
  'dimension-selected': [dimension: string]
}

const emit = defineEmits<HealthTrendChartEmits>()

// Composables
const { tr } = useRoleAwareI18n()

// Chart configuration
const chartWidth = 800
const chartHeight = 400
const padding = { top: 20, right: 20, bottom: 40, left: 50 }

// Period options
const periodOptions = [
  { value: '24h', labelKey: 'health.trends.period.24h' },
  { value: '7d', labelKey: 'health.trends.period.7d' },
  { value: '30d', labelKey: 'health.trends.period.30d' },
  { value: '90d', labelKey: 'health.trends.period.90d' }
]

// Dimension configuration
interface DimensionConfig {
  key: string
  labelKey: string
  icon: string
  color: string
  visible: boolean
}

const dimensions = ref<DimensionConfig[]>([
  {
    key: 'overall_score',
    labelKey: 'health.dimensions.overall',
    icon: 'chart-pie',
    color: 'blue',
    visible: true
  },
  {
    key: 'performance_score',
    labelKey: 'health.dimensions.performance',
    icon: 'bolt',
    color: 'purple',
    visible: true
  },
  {
    key: 'resource_score',
    labelKey: 'health.dimensions.resources',
    icon: 'server',
    color: 'green',
    visible: true
  },
  {
    key: 'activity_score',
    labelKey: 'health.dimensions.activity',
    icon: 'activity',
    color: 'yellow',
    visible: true
  },
  {
    key: 'security_score',
    labelKey: 'health.dimensions.security',
    icon: 'shield',
    color: 'red',
    visible: false
  }
])

// Reactive state
const chartContainer = ref<HTMLDivElement | null>(null)
const hoverX = ref<number | null>(null)
const hoveredDimension = ref<string | null>(null)
const tooltip = ref({
  visible: false,
  x: 0,
  y: 0,
  value: 0,
  timestamp: '',
  dimension: dimensions.value[0]
})

// Computed properties
const chartData = computed(() => props.trendData)

const visibleDimensions = computed(() =>
  dimensions.value.filter(d => d.visible)
)

const hoveredPoints = computed(() => {
  if (hoverX.value === null || !chartData.value.length) return []

  const points: Array<{ x: number; y: number; color: string }> = []
  const xScale = (chartWidth - padding.left - padding.right) / (chartData.value.length - 1)
  const index = Math.round((hoverX.value - padding.left) / xScale)

  if (index >= 0 && index < chartData.value.length) {
    const dataPoint = chartData.value[index]
    visibleDimensions.value.forEach(dimension => {
      const value = dataPoint[dimension.key as keyof HealthTrendDataPoint] as number
      const y = padding.top + (chartHeight - padding.top - padding.bottom) * (1 - value / 100)
      points.push({
        x: padding.left + index * xScale,
        y,
        color: dimension.color
      })
    })
  }

  return points
})

// Methods
const generateLinePath = (dimensionKey: string): string => {
  if (!chartData.value.length) return ''

  const xScale = (chartWidth - padding.left - padding.right) / (chartData.value.length - 1)
  const yScale = chartHeight - padding.top - padding.bottom

  const points = chartData.value.map((point, index) => {
    const value = point[dimensionKey as keyof HealthTrendDataPoint] as number
    const x = padding.left + index * xScale
    const y = padding.top + yScale * (1 - value / 100)
    return { x, y }
  })

  let path = `M ${points[0].x} ${points[0].y}`
  for (let i = 1; i < points.length; i++) {
    path += ` L ${points[i].x} ${points[i].y}`
  }

  return path
}

const toggleDimension = (dimensionKey: string) => {
  const dimension = dimensions.value.find(d => d.key === dimensionKey)
  if (dimension) {
    dimension.visible = !dimension.visible
    emit('dimension-selected', dimensionKey)
  }
}

const handlePeriodChange = (newPeriod: string) => {
  emit('period-changed', newPeriod)
}

const handleLineHover = (dimensionKey: string) => {
  hoveredDimension.value = dimensionKey
}

const handleLineLeave = () => {
  hoveredDimension.value = null
}

const showTooltip = (point: { x: number; y: number; color: string }, event: MouseEvent) => {
  const xScale = (chartWidth - padding.left - padding.right) / (chartData.value.length - 1)
  const index = Math.round((point.x - padding.left) / xScale)

  if (index >= 0 && index < chartData.value.length) {
    const dataPoint = chartData.value[index]
    const dimension = dimensions.value.find(d => d.color === point.color)

    if (dimension) {
      const value = dataPoint[dimension.key as keyof HealthTrendDataPoint] as number
      tooltip.value = {
        visible: true,
        x: point.x,
        y: point.y - 60,
        value,
        timestamp: dataPoint.timestamp,
        dimension
      }
    }
  }
}

const hideTooltip = () => {
  tooltip.value.visible = false
}

const formatTooltipDate = (timestamp: string): string => {
  return formatTimestamp(timestamp, { format: { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' } })
}

// Handle mouse move for hover line
const handleMouseMove = (event: MouseEvent) => {
  if (!chartContainer.value) return

  const rect = chartContainer.value.getBoundingClientRect()
  const x = event.clientX - rect.left
  const scaledX = (x / rect.width) * chartWidth

  if (scaledX >= padding.left && scaledX <= chartWidth - padding.right) {
    hoverX.value = scaledX
  } else {
    hoverX.value = null
  }
}

const handleMouseLeave = () => {
  hoverX.value = null
  hideTooltip()
}

// Lifecycle
onMounted(() => {
  if (chartContainer.value) {
    chartContainer.value.addEventListener('mousemove', handleMouseMove)
    chartContainer.value.addEventListener('mouseleave', handleMouseLeave)
  }
})

onUnmounted(() => {
  if (chartContainer.value) {
    chartContainer.value.removeEventListener('mousemove', handleMouseMove)
    chartContainer.value.removeEventListener('mouseleave', handleMouseLeave)
  }
})
</script>

<style scoped>
.health-trend-chart {
  @apply bg-white rounded-lg border border-gray-200 shadow-sm overflow-hidden;
}

/* Chart Header */
.chart-header {
  @apply flex items-start justify-between p-6 border-b border-gray-200;
}

.header-content {
  @apply flex-1;
}

.chart-title {
  @apply text-xl font-bold text-gray-900 mb-1;
}

.chart-subtitle {
  @apply text-sm text-gray-600;
}

/* Period Selector */
.period-selector {
  @apply flex space-x-2;
}

.period-button {
  @apply px-3 py-1.5 text-sm font-medium text-gray-600 bg-white border border-gray-300 rounded-md;
  @apply hover:bg-gray-50 hover:border-gray-400 transition-colors;
  @apply focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-1;
}

.period-active {
  @apply bg-blue-600 text-white border-blue-600 hover:bg-blue-700 hover:border-blue-700;
}

/* Loading State */
.loading-container {
  @apply p-6 space-y-4 animate-pulse;
}

.skeleton-chart {
  @apply relative h-64 bg-gray-100 rounded;
}

.skeleton-axes {
  @apply absolute inset-0 border-l-2 border-b-2 border-gray-300;
}

.skeleton-line {
  @apply absolute left-0 right-0 h-0.5 bg-gray-300;
  top: 25%;
}

.skeleton-line-2 {
  top: 50%;
}

.skeleton-line-3 {
  top: 75%;
}

.skeleton-legend {
  @apply flex flex-wrap gap-3;
}

.skeleton-legend-item {
  @apply h-6 w-24 bg-gray-300 rounded;
}

/* Chart Content */
.chart-content {
  @apply p-6 space-y-4;
}

.chart-container {
  @apply relative w-full;
}

.trend-chart-svg {
  @apply w-full h-auto;
}

/* Grid and Axes */
.grid-line {
  @apply stroke-gray-200 stroke-1;
}

.axis-label {
  @apply fill-gray-500 text-xs;
}

/* Trend Lines */
.trend-line {
  @apply transition-all duration-300;
}

.line-blue {
  @apply stroke-blue-500;
}

.line-purple {
  @apply stroke-purple-500;
}

.line-green {
  @apply stroke-green-500;
}

.line-yellow {
  @apply stroke-yellow-500;
}

.line-red {
  @apply stroke-red-500;
}

.trend-line:hover {
  @apply stroke-current opacity-100;
  stroke-width: 3;
}

/* Data Points */
.point-blue {
  @apply fill-blue-500 stroke-white stroke-1;
}

.point-purple {
  @apply fill-purple-500 stroke-white stroke-1;
}

.point-green {
  @apply fill-green-500 stroke-white stroke-1;
}

.point-yellow {
  @apply fill-yellow-500 stroke-white stroke-1;
}

.point-red {
  @apply fill-red-500 stroke-white stroke-1;
}

/* Hover Line */
.hover-line {
  stroke: rgb(156, 163, 175); /* gray-400 */
  stroke-width: 1;
  stroke-dasharray: 4, 4;
}

/* Tooltip */
.chart-tooltip {
  @apply absolute z-10 px-3 py-2 bg-gray-900 text-white rounded-lg shadow-lg;
  @apply pointer-events-none;
  transform: translateX(-50%);
}

.chart-tooltip::after {
  content: '';
  @apply absolute left-1/2 bottom-0 transform -translate-x-1/2 translate-y-full;
  @apply border-4 border-transparent border-t-gray-900;
}

.tooltip-header {
  @apply flex items-center space-x-2 mb-1;
}

.tooltip-icon {
  @apply w-4 h-4;
}

.tooltip-title {
  @apply text-sm font-semibold;
}

.tooltip-value {
  @apply flex flex-col;
}

.tooltip-score {
  @apply text-lg font-bold;
}

.tooltip-date {
  @apply text-xs text-gray-300;
}

/* Legend */
.chart-legend {
  @apply flex flex-wrap gap-4 pt-4 border-t border-gray-200;
}

.legend-item {
  @apply flex items-center space-x-2 px-3 py-1.5 rounded-md;
  @apply hover:bg-gray-100 transition-colors;
  @apply focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-1;
}

.legend-inactive {
  @apply opacity-40;
}

.legend-indicator {
  @apply w-3 h-3 rounded-full;
}

.bg-blue {
  @apply bg-blue-500;
}

.bg-purple {
  @apply bg-purple-500;
}

.bg-green {
  @apply bg-green-500;
}

.bg-yellow {
  @apply bg-yellow-500;
}

.bg-red {
  @apply bg-red-500;
}

.legend-icon {
  @apply w-4 h-4 text-gray-600;
}

.legend-label {
  @apply text-sm font-medium text-gray-700;
}

/* Empty State */
.empty-state {
  @apply flex flex-col items-center justify-center py-12 text-center;
}

.empty-icon {
  @apply w-16 h-16 text-gray-400 mb-4;
}

.empty-title {
  @apply text-lg font-semibold text-gray-900 mb-2;
}

.empty-message {
  @apply text-gray-600;
}

/* Responsive Adjustments */
@media (max-width: 640px) {
  .chart-header {
    @apply flex-col space-y-3;
  }

  .period-selector {
    @apply w-full grid grid-cols-2 gap-2;
  }

  .period-button {
    @apply w-full;
  }

  .chart-legend {
    @apply grid grid-cols-2 gap-2;
  }

  .legend-item {
    @apply w-full justify-start;
  }
}

/* Accessibility */
@media (prefers-reduced-motion: reduce) {
  .trend-line,
  .period-button,
  .legend-item {
    @apply transition-none;
  }
}

@media (prefers-contrast: high) {
  .health-trend-chart {
    @apply border-2 border-black;
  }

  .grid-line {
    @apply stroke-black stroke-2;
  }
}
</style>
