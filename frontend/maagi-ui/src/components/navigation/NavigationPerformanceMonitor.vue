<template>
  <div class="performance-monitor">
    <div class="monitor-header">
      <h3 class="monitor-title">{{ $t('navigation.performance.title') }}</h3>
      <button
        @click="toggleDetails"
        class="toggle-button"
        :aria-expanded="showDetails"
      >
        <ChevronDownIcon
          class="toggle-icon"
          :class="{ 'rotate-180': showDetails }"
        />
      </button>
    </div>

    <!-- Quick Stats -->
    <div class="quick-stats">
      <div class="stat-item">
        <div class="stat-value" :class="getScoreColor(stats.performanceScore)">
          {{ stats.performanceScore }}
        </div>
        <div class="stat-label">{{ $t('navigation.performance.score') }}</div>
      </div>

      <div class="stat-item">
        <div class="stat-value text-blue-600">
          {{ stats.cacheSize }}
        </div>
        <div class="stat-label">{{ $t('navigation.performance.cacheEntries') }}</div>
      </div>

      <div class="stat-item">
        <div class="stat-value text-green-600">
          {{ Math.round(cacheHitRate) }}%
        </div>
        <div class="stat-label">{{ $t('navigation.performance.cacheHitRate') }}</div>
      </div>
    </div>

    <!-- Detailed Stats -->
    <Transition
      enter-active-class="transition-all duration-300"
      enter-from-class="opacity-0 max-h-0"
      enter-to-class="opacity-100 max-h-96"
      leave-active-class="transition-all duration-200"
      leave-from-class="opacity-100 max-h-96"
      leave-to-class="opacity-0 max-h-0"
    >
      <div v-if="showDetails" class="detailed-stats">
        <div class="stats-grid">
          <div class="stat-card">
            <div class="card-header">
              <ClockIcon class="card-icon" />
              <span class="card-title">{{ $t('navigation.performance.loadTime') }}</span>
            </div>
            <div class="card-value">{{ averageLoadTime }}ms</div>
            <div class="card-trend" :class="getLoadTimeTrend()">
              {{ getLoadTimeTrendText() }}
            </div>
          </div>

          <div class="stat-card">
            <div class="card-header">
              <ArrowPathIcon class="card-icon" />
              <span class="card-title">{{ $t('navigation.performance.totalNavigations') }}</span>
            </div>
            <div class="card-value">{{ stats.totalNavigations }}</div>
            <div class="card-trend text-gray-500">
              {{ $t('navigation.performance.sinceStart') }}
            </div>
          </div>

          <div class="stat-card">
            <div class="card-header">
              <ExclamationTriangleIcon class="card-icon" />
              <span class="card-title">{{ $t('navigation.performance.errorRate') }}</span>
            </div>
            <div class="card-value" :class="getErrorRateColor()">
              {{ Math.round(errorRate * 100) }}%
            </div>
            <div class="card-trend" :class="getErrorRateColor()">
              {{ getErrorRateText() }}
            </div>
          </div>

          <div class="stat-card">
            <div class="card-header">
              <ServerIcon class="card-icon" />
              <span class="card-title">{{ $t('navigation.performance.memoryUsage') }}</span>
            </div>
            <div class="card-value">{{ formatMemoryUsage() }}</div>
            <div class="card-trend text-gray-500">
              {{ $t('navigation.performance.estimated') }}
            </div>
          </div>
        </div>

        <!-- Performance Actions -->
        <div class="performance-actions">
          <button
            @click="clearCache"
            class="action-button secondary"
            :disabled="stats.cacheSize === 0"
          >
            <TrashIcon class="button-icon" />
            {{ $t('navigation.performance.clearCache') }}
          </button>

          <button
            @click="optimizePerformance"
            class="action-button primary"
          >
            <BoltIcon class="button-icon" />
            {{ $t('navigation.performance.optimize') }}
          </button>

          <button
            @click="exportMetrics"
            class="action-button secondary"
          >
            <ArrowDownTrayIcon class="button-icon" />
            {{ $t('navigation.performance.export') }}
          </button>
        </div>

        <!-- Performance Tips -->
        <div v-if="performanceTips.length > 0" class="performance-tips">
          <h4 class="tips-title">{{ $t('navigation.performance.tips') }}</h4>
          <ul class="tips-list">
            <li
              v-for="tip in performanceTips"
              :key="tip.id"
              class="tip-item"
              :class="tip.severity"
            >
              <component :is="tip.icon" class="tip-icon" />
              <span class="tip-text">{{ $t(tip.messageKey) }}</span>
            </li>
          </ul>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ChevronDownIcon,
  ClockIcon,
  ArrowPathIcon,
  ExclamationTriangleIcon,
  ServerIcon,
  TrashIcon,
  BoltIcon,
  ArrowDownTrayIcon,
  LightBulbIcon,
  InformationCircleIcon
} from '@heroicons/vue/24/outline'

interface PerformanceStats {
  performanceScore: number
  cacheSize: number
  totalNavigations: number
  hasActiveSection: boolean
  visibleSections: number
  expandedSections: number
}

interface Props {
  stats: PerformanceStats
  cacheHitRate?: number
  averageLoadTime?: number
  errorRate?: number
}

const props = withDefaults(defineProps<Props>(), {
  cacheHitRate: 0,
  averageLoadTime: 0,
  errorRate: 0
})

const emit = defineEmits<{
  clearCache: []
  optimize: []
  exportMetrics: []
}>()

const { t } = useI18n()
const showDetails = ref(false)

// Computed properties
const cacheHitRate = computed(() => props.cacheHitRate)
const averageLoadTime = computed(() => Math.round(props.averageLoadTime))
const errorRate = computed(() => props.errorRate)

const performanceTips = computed(() => {
  const tips = []

  if (props.stats.performanceScore < 60) {
    tips.push({
      id: 'low-score',
      messageKey: 'navigation.performance.tips.lowScore',
      icon: 'ExclamationTriangleIcon',
      severity: 'warning'
    })
  }

  if (cacheHitRate.value < 70) {
    tips.push({
      id: 'low-cache',
      messageKey: 'navigation.performance.tips.lowCacheHitRate',
      icon: 'InformationCircleIcon',
      severity: 'info'
    })
  }

  if (averageLoadTime.value > 500) {
    tips.push({
      id: 'slow-load',
      messageKey: 'navigation.performance.tips.slowLoad',
      icon: 'ClockIcon',
      severity: 'warning'
    })
  }

  if (errorRate.value > 0.1) {
    tips.push({
      id: 'high-errors',
      messageKey: 'navigation.performance.tips.highErrorRate',
      icon: 'ExclamationTriangleIcon',
      severity: 'error'
    })
  }

  if (props.stats.cacheSize > 100) {
    tips.push({
      id: 'large-cache',
      messageKey: 'navigation.performance.tips.largeCache',
      icon: 'LightBulbIcon',
      severity: 'info'
    })
  }

  return tips
})

// Methods
const toggleDetails = () => {
  showDetails.value = !showDetails.value
}

const getScoreColor = (score: number) => {
  if (score >= 80) return 'text-green-600'
  if (score >= 60) return 'text-yellow-600'
  return 'text-red-600'
}

const getErrorRateColor = () => {
  if (errorRate.value === 0) return 'text-green-600'
  if (errorRate.value < 0.05) return 'text-yellow-600'
  return 'text-red-600'
}

const getLoadTimeTrend = () => {
  if (averageLoadTime.value < 200) return 'text-green-600'
  if (averageLoadTime.value < 500) return 'text-yellow-600'
  return 'text-red-600'
}

const getLoadTimeTrendText = () => {
  if (averageLoadTime.value < 200) return t('navigation.performance.excellent')
  if (averageLoadTime.value < 500) return t('navigation.performance.good')
  return t('navigation.performance.needsImprovement')
}

const getErrorRateText = () => {
  if (errorRate.value === 0) return t('navigation.performance.noErrors')
  if (errorRate.value < 0.05) return t('navigation.performance.fewErrors')
  return t('navigation.performance.manyErrors')
}

const formatMemoryUsage = () => {
  // Estimate memory usage based on cache size and navigation complexity
  const estimatedKB = props.stats.cacheSize * 0.5 + props.stats.visibleSections * 2
  if (estimatedKB < 1024) {
    return `${Math.round(estimatedKB)}KB`
  }
  return `${(estimatedKB / 1024).toFixed(1)}MB`
}

const clearCache = () => {
  emit('clearCache')
}

const optimizePerformance = () => {
  emit('optimize')
}

const exportMetrics = () => {
  const metrics = {
    timestamp: new Date().toISOString(),
    performanceScore: props.stats.performanceScore,
    cacheHitRate: cacheHitRate.value,
    averageLoadTime: averageLoadTime.value,
    errorRate: errorRate.value,
    cacheSize: props.stats.cacheSize,
    totalNavigations: props.stats.totalNavigations,
    tips: performanceTips.value
  }

  const blob = new Blob([JSON.stringify(metrics, null, 2)], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `navigation-metrics-${Date.now()}.json`
  a.click()
  URL.revokeObjectURL(url)

  emit('exportMetrics')
}
</script>

<style scoped>
.performance-monitor {
  @apply bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700;
  @apply rounded-lg p-4 shadow-sm;
}

.monitor-header {
  @apply flex items-center justify-between mb-3;
}

.monitor-title {
  @apply text-sm font-semibold text-gray-900 dark:text-gray-100;
}

.toggle-button {
  @apply p-1 rounded hover:bg-gray-100 dark:hover:bg-gray-700;
  @apply transition-colors duration-200;
}

.toggle-icon {
  @apply h-4 w-4 transition-transform duration-200;
}

.quick-stats {
  @apply flex space-x-4 mb-3;
}

.stat-item {
  @apply text-center;
}

.stat-value {
  @apply text-lg font-bold;
}

.stat-label {
  @apply text-xs text-gray-500 dark:text-gray-400;
}

.detailed-stats {
  @apply overflow-hidden border-t border-gray-200 dark:border-gray-700 pt-3;
}

.stats-grid {
  @apply grid grid-cols-2 gap-3 mb-4;
}

.stat-card {
  @apply bg-gray-50 dark:bg-gray-700 rounded-lg p-3;
}

.card-header {
  @apply flex items-center gap-2 mb-2;
}

.card-icon {
  @apply h-4 w-4 text-gray-500 dark:text-gray-400;
}

.card-title {
  @apply text-xs font-medium text-gray-700 dark:text-gray-300;
}

.card-value {
  @apply text-lg font-bold text-gray-900 dark:text-gray-100;
}

.card-trend {
  @apply text-xs font-medium;
}

.performance-actions {
  @apply flex flex-wrap gap-2 mb-4;
}

.action-button {
  @apply flex items-center gap-1 px-3 py-1.5 rounded-md;
  @apply text-xs font-medium transition-colors duration-200;
}

.action-button.primary {
  @apply bg-blue-600 text-white hover:bg-blue-700;
}

.action-button.secondary {
  @apply bg-gray-200 text-gray-700 hover:bg-gray-300;
  @apply dark:bg-gray-600 dark:text-gray-200 dark:hover:bg-gray-500;
}

.action-button:disabled {
  @apply opacity-50 cursor-not-allowed;
}

.button-icon {
  @apply h-3 w-3;
}

.performance-tips {
  @apply border-t border-gray-200 dark:border-gray-700 pt-3;
}

.tips-title {
  @apply text-sm font-medium text-gray-900 dark:text-gray-100 mb-2;
}

.tips-list {
  @apply space-y-2;
}

.tip-item {
  @apply flex items-start gap-2 text-xs;
}

.tip-item.warning {
  @apply text-yellow-700 dark:text-yellow-300;
}

.tip-item.error {
  @apply text-red-700 dark:text-red-300;
}

.tip-item.info {
  @apply text-blue-700 dark:text-blue-300;
}

.tip-icon {
  @apply h-3 w-3 mt-0.5 flex-shrink-0;
}

.tip-text {
  @apply leading-4;
}
</style>