<!--
  DetailedHealthMetricsCard Component

  Displays multi-dimensional health scores with visual indicators,
  trend data, and color-coded status for tenant health monitoring.
-->
<template>
  <div
    class="health-metrics-card"
    role="region"
    :aria-label="$t('health.metrics.cardLabel', { tenant: tenantName })"
  >
    <!-- Card Header -->
    <div class="card-header">
      <div class="header-content">
        <h3 class="card-title">
          {{ tenantName }}
        </h3>
        <p class="card-subtitle">
          {{ tr('health.metrics.subtitle') }}
        </p>
      </div>
      <div
        v-if="!loading && healthScore"
        class="status-badge"
        :class="statusBadgeClasses"
        :aria-label="tr('health.status.label', { status: healthStatus })"
      >
        <Icon :name="statusIcon" class="status-icon" aria-hidden="true" />
        <span class="status-text">{{ tr(`health.status.${healthStatus}`) }}</span>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="loading-container" :aria-label="tr('common.loading')">
      <div class="skeleton-overall">
        <div class="skeleton-circle" />
        <div class="skeleton-text-lg" />
        <div class="skeleton-text-sm" />
      </div>
      <div class="skeleton-dimensions">
        <div
          v-for="n in 5"
          :key="n"
          class="skeleton-dimension"
        >
          <div class="skeleton-text-md" />
          <div class="skeleton-bar" />
        </div>
      </div>
    </div>

    <!-- Health Metrics Content -->
    <div v-else-if="healthScore" class="metrics-content">
      <!-- Overall Score -->
      <div class="overall-score-section">
        <div
          class="score-circle"
          :class="scoreCircleClasses"
          role="img"
          :aria-label="tr('health.metrics.overallScore', { score: Math.round(healthScore.overall_score) })"
        >
          <svg class="score-ring" viewBox="0 0 120 120">
            <circle
              class="score-ring-background"
              cx="60"
              cy="60"
              r="54"
              fill="none"
              stroke-width="8"
            />
            <circle
              class="score-ring-progress"
              :class="scoreRingProgressClasses"
              cx="60"
              cy="60"
              r="54"
              fill="none"
              stroke-width="8"
              :stroke-dasharray="circumference"
              :stroke-dashoffset="scoreOffset"
              transform="rotate(-90 60 60)"
            />
          </svg>
          <div class="score-content">
            <span class="score-value">{{ Math.round(healthScore.overall_score) }}</span>
            <span class="score-max">/100</span>
          </div>
        </div>

        <div class="score-details">
          <h4 class="score-label">{{ tr('health.metrics.overallHealth') }}</h4>
          <div
            v-if="healthScore.trend_direction"
            class="score-trend"
            :class="trendClasses"
          >
            <Icon :name="trendIcon" class="trend-icon" aria-hidden="true" />
            <span class="trend-text">
              {{ tr(`health.trend.${healthScore.trend_direction}`) }}
            </span>
            <span
              v-if="healthScore.trend_strength"
              class="trend-strength"
            >
              ({{ tr(`health.trend.strength.${healthScore.trend_strength}`) }})
            </span>
          </div>
        </div>
      </div>

      <!-- Dimension Scores -->
      <div class="dimensions-section">
        <h4 class="dimensions-title">{{ tr('health.metrics.dimensions') }}</h4>
        <div class="dimensions-grid">
          <div
            v-for="dimension in dimensions"
            :key="dimension.key"
            class="dimension-item"
            :tabindex="0"
            role="button"
            :aria-label="getDimensionAriaLabel(dimension)"
            @click="handleDimensionClick(dimension.key)"
            @keydown="handleDimensionKeydown(dimension.key, $event)"
          >
            <div class="dimension-header">
              <div class="dimension-info">
                <Icon
                  :name="dimension.icon"
                  :class="`dimension-icon icon-${getDimensionColor(dimension.score)}`"
                  aria-hidden="true"
                />
                <span class="dimension-label">{{ tr(dimension.labelKey) }}</span>
              </div>
              <span
                class="dimension-score"
                :class="`score-${getDimensionColor(dimension.score)}`"
              >
                {{ Math.round(dimension.score) }}
              </span>
            </div>

            <!-- Progress Bar -->
            <div class="dimension-progress">
              <div
                class="progress-bar"
                :class="`bg-${getDimensionColor(dimension.score)}`"
                :style="{ width: `${dimension.score}%` }"
                role="progressbar"
                :aria-valuenow="dimension.score"
                aria-valuemin="0"
                aria-valuemax="100"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- Last Updated -->
      <div class="card-footer">
        <Icon name="clock" class="footer-icon" aria-hidden="true" />
        <span class="footer-text">
          {{ tr('common.lastUpdated') }}:
          <time :datetime="healthScore.calculated_at">
            {{ formatTimestamp(healthScore.calculated_at) }}
          </time>
        </span>
      </div>
    </div>

    <!-- Error State -->
    <div
      v-else
      class="error-state"
      role="alert"
    >
      <Icon name="alert-triangle" class="error-icon" aria-hidden="true" />
      <h4 class="error-title">{{ tr('health.metrics.error.title') }}</h4>
      <p class="error-message">{{ tr('health.metrics.error.message') }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import Icon from '@/components/BaseIcon.vue'
import type { HealthScore } from '@/services/healthApi'
import { formatTimestamp } from '@/utils/date'

// Props
interface DetailedHealthMetricsCardProps {
  healthScore: HealthScore | null
  loading?: boolean
  tenantName?: string
}

const props = withDefaults(defineProps<DetailedHealthMetricsCardProps>(), {
  loading: false,
  tenantName: 'Tenant'
})

// Emits
interface DetailedHealthMetricsCardEmits {
  'dimension-clicked': [dimension: string]
}

const emit = defineEmits<DetailedHealthMetricsCardEmits>()

// Composables
const { tr } = useRoleAwareI18n()

// Dimension configuration
interface DimensionConfig {
  key: string
  labelKey: string
  icon: string
  score: number
}

const dimensions = computed((): DimensionConfig[] => {
  if (!props.healthScore) return []

  return [
    {
      key: 'performance',
      labelKey: 'health.dimensions.performance',
      icon: 'bolt',
      score: props.healthScore.performance_score
    },
    {
      key: 'resources',
      labelKey: 'health.dimensions.resources',
      icon: 'server',
      score: props.healthScore.resource_score
    },
    {
      key: 'activity',
      labelKey: 'health.dimensions.activity',
      icon: 'activity',
      score: props.healthScore.activity_score
    },
    {
      key: 'security',
      labelKey: 'health.dimensions.security',
      icon: 'shield',
      score: props.healthScore.security_score
    },
    {
      key: 'business',
      labelKey: 'health.dimensions.business',
      icon: 'chart-pie',
      score: props.healthScore.business_score
    }
  ]
})

// Health status computation
const healthStatus = computed((): 'healthy' | 'warning' | 'critical' => {
  if (!props.healthScore) return 'warning'

  const score = props.healthScore.overall_score
  if (score >= 75) return 'healthy'
  if (score >= 50) return 'warning'
  return 'critical'
})

// Status badge styling
const statusBadgeClasses = computed(() => ({
  'status-healthy': healthStatus.value === 'healthy',
  'status-warning': healthStatus.value === 'warning',
  'status-critical': healthStatus.value === 'critical'
}))

const statusIcon = computed(() => {
  switch (healthStatus.value) {
    case 'healthy':
      return 'check-circle'
    case 'warning':
      return 'alert-triangle'
    case 'critical':
      return 'x-circle'
    default:
      return 'info'
  }
})

// Score circle calculations
const circumference = 2 * Math.PI * 54 // radius = 54

const scoreOffset = computed(() => {
  if (!props.healthScore) return circumference
  const progress = props.healthScore.overall_score / 100
  return circumference - (progress * circumference)
})

const scoreCircleClasses = computed(() => ({
  'score-healthy': healthStatus.value === 'healthy',
  'score-warning': healthStatus.value === 'warning',
  'score-critical': healthStatus.value === 'critical'
}))

const scoreRingProgressClasses = computed(() => ({
  'ring-healthy': healthStatus.value === 'healthy',
  'ring-warning': healthStatus.value === 'warning',
  'ring-critical': healthStatus.value === 'critical'
}))

// Trend styling
const trendClasses = computed(() => {
  if (!props.healthScore?.trend_direction) return []

  return {
    'trend-improving': props.healthScore.trend_direction === 'improving',
    'trend-stable': props.healthScore.trend_direction === 'stable',
    'trend-declining': props.healthScore.trend_direction === 'declining'
  }
})

const trendIcon = computed(() => {
  if (!props.healthScore?.trend_direction) return 'minus'

  switch (props.healthScore.trend_direction) {
    case 'improving':
      return 'trending-up'
    case 'declining':
      return 'trending-down'
    default:
      return 'minus'
  }
})

// Methods
const getDimensionColor = (score: number): 'green' | 'yellow' | 'red' | 'gray' => {
  if (score >= 75) return 'green'
  if (score >= 50) return 'yellow'
  if (score > 0) return 'red'
  return 'gray'
}

const getDimensionAriaLabel = (dimension: DimensionConfig): string => {
  return tr('health.metrics.dimensionScore', {
    dimension: tr(dimension.labelKey),
    score: Math.round(dimension.score)
  })
}

const formatTimestamp = (timestamp: string): string => {
  const date = new Date(timestamp)
  const now = Date.now()
  const diffMs = now - date.getTime()
  const diffMinutes = Math.floor(diffMs / 60000)

  if (diffMinutes < 1) return tr('common.time.justNow')
  if (diffMinutes < 60) return tr('common.time.minutesAgo', { count: diffMinutes })

  const diffHours = Math.floor(diffMinutes / 60)
  if (diffHours < 24) return tr('common.time.hoursAgo', { count: diffHours })

  return formatTimestamp(date, { format: { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' } })
}

const handleDimensionClick = (dimension: string) => {
  emit('dimension-clicked', dimension)
}

const handleDimensionKeydown = (dimension: string, event: KeyboardEvent) => {
  if (event.key === 'Enter' || event.key === ' ') {
    event.preventDefault()
    handleDimensionClick(dimension)
  }
}
</script>

<style scoped>
.health-metrics-card {
  @apply bg-white rounded-lg border border-gray-200 shadow-sm overflow-hidden;
}

/* Card Header */
.card-header {
  @apply flex items-start justify-between p-6 border-b border-gray-200;
}

.header-content {
  @apply flex-1;
}

.card-title {
  @apply text-xl font-bold text-gray-900 mb-1;
}

.card-subtitle {
  @apply text-sm text-gray-600;
}

.status-badge {
  @apply flex items-center space-x-2 px-3 py-1.5 rounded-full text-sm font-medium;
}

.status-healthy {
  @apply bg-green-100 text-green-800;
}

.status-warning {
  @apply bg-yellow-100 text-yellow-800;
}

.status-critical {
  @apply bg-red-100 text-red-800;
}

.status-icon {
  @apply w-4 h-4;
}

/* Loading State */
.loading-container {
  @apply p-6 space-y-6 animate-pulse;
}

.skeleton-overall {
  @apply flex flex-col items-center space-y-3;
}

.skeleton-circle {
  @apply w-32 h-32 bg-gray-300 rounded-full;
}

.skeleton-text-lg {
  @apply h-6 w-24 bg-gray-300 rounded;
}

.skeleton-text-sm {
  @apply h-4 w-32 bg-gray-200 rounded;
}

.skeleton-dimensions {
  @apply space-y-4;
}

.skeleton-dimension {
  @apply space-y-2;
}

.skeleton-text-md {
  @apply h-5 w-28 bg-gray-300 rounded;
}

.skeleton-bar {
  @apply h-2 w-full bg-gray-200 rounded-full;
}

/* Metrics Content */
.metrics-content {
  @apply p-6 space-y-6;
}

/* Overall Score Section */
.overall-score-section {
  @apply flex flex-col items-center space-y-4 pb-6 border-b border-gray-200;
}

.score-circle {
  @apply relative w-32 h-32;
}

.score-ring {
  @apply w-full h-full transform rotate-0;
}

.score-ring-background {
  @apply stroke-gray-200;
}

.score-ring-progress {
  @apply transition-all duration-1000 ease-out;
}

.ring-healthy {
  @apply stroke-green-500;
}

.ring-warning {
  @apply stroke-yellow-500;
}

.ring-critical {
  @apply stroke-red-500;
}

.score-content {
  @apply absolute inset-0 flex flex-col items-center justify-center;
}

.score-value {
  @apply text-4xl font-bold text-gray-900;
}

.score-max {
  @apply text-sm text-gray-500;
}

.score-details {
  @apply text-center;
}

.score-label {
  @apply text-lg font-semibold text-gray-900 mb-2;
}

.score-trend {
  @apply flex items-center justify-center space-x-1 text-sm;
}

.trend-improving {
  @apply text-green-600;
}

.trend-stable {
  @apply text-gray-600;
}

.trend-declining {
  @apply text-red-600;
}

.trend-icon {
  @apply w-4 h-4;
}

.trend-strength {
  @apply text-gray-500 text-xs;
}

/* Dimensions Section */
.dimensions-section {
  @apply space-y-4;
}

.dimensions-title {
  @apply text-sm font-semibold text-gray-700 uppercase tracking-wider;
}

.dimensions-grid {
  @apply space-y-3;
}

.dimension-item {
  @apply p-4 bg-gray-50 rounded-lg border border-gray-200 cursor-pointer;
  @apply transition-all duration-200 hover:bg-gray-100 hover:border-gray-300;
  @apply focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-1;
}

.dimension-header {
  @apply flex items-center justify-between mb-2;
}

.dimension-info {
  @apply flex items-center space-x-2;
}

.dimension-icon {
  @apply w-5 h-5;
}

.icon-green {
  @apply text-green-600;
}

.icon-yellow {
  @apply text-yellow-600;
}

.icon-red {
  @apply text-red-600;
}

.icon-gray {
  @apply text-gray-400;
}

.dimension-label {
  @apply text-sm font-medium text-gray-700;
}

.dimension-score {
  @apply text-lg font-bold;
}

.score-green {
  @apply text-green-600;
}

.score-yellow {
  @apply text-yellow-600;
}

.score-red {
  @apply text-red-600;
}

.score-gray {
  @apply text-gray-400;
}

/* Dimension Progress Bar */
.dimension-progress {
  @apply w-full h-2 bg-gray-200 rounded-full overflow-hidden;
}

.progress-bar {
  @apply h-full transition-all duration-500 ease-out;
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

.bg-gray {
  @apply bg-gray-300;
}

/* Card Footer */
.card-footer {
  @apply flex items-center space-x-2 pt-4 border-t border-gray-200 text-sm text-gray-500;
}

.footer-icon {
  @apply w-4 h-4;
}

/* Error State */
.error-state {
  @apply flex flex-col items-center justify-center p-12 text-center;
}

.error-icon {
  @apply w-12 h-12 text-red-500 mb-4;
}

.error-title {
  @apply text-lg font-semibold text-gray-900 mb-2;
}

.error-message {
  @apply text-gray-600;
}

/* Responsive Adjustments */
@media (max-width: 640px) {
  .card-header {
    @apply flex-col space-y-3;
  }

  .status-badge {
    @apply self-start;
  }

  .score-circle {
    @apply w-28 h-28;
  }

  .score-value {
    @apply text-3xl;
  }
}

/* Accessibility */
@media (prefers-reduced-motion: reduce) {
  .score-ring-progress,
  .progress-bar,
  .dimension-item {
    @apply transition-none;
  }
}

@media (prefers-contrast: high) {
  .health-metrics-card {
    @apply border-2 border-black;
  }

  .dimension-item:focus {
    @apply ring-4 ring-black;
  }
}
</style>
