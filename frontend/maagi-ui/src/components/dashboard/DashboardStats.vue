<!--
  DashboardStats Component
  
  Performance overview component displaying key metrics and statistics
  with role-based filtering, real-time updates, and interactive behavior.
-->
<template>
  <SmartRoleWrapper
    component="section"
    :adaptive-classes="true"
    :adaptive-props="true"
    layout-mode="dashboard"
    performance-mode="optimized"
    class="dashboard-stats"
    :aria-label="$t('dashboard.stats.sectionLabel')"
    @role-adapted="onRoleAdapted"
  >
    <!-- Stats Container -->
    <div class="stats-container" :class="containerClasses">
      <!-- Loading State -->
      <div
        v-if="loading"
        class="stats-loading"
        :aria-label="$t('common.loading')"
      >
        <div
          v-for="n in 4"
          :key="n"
          class="stat-skeleton"
        >
          <div class="skeleton-icon" />
          <div class="skeleton-content">
            <div class="skeleton-value" />
            <div class="skeleton-label" />
          </div>
        </div>
      </div>

      <!-- Stats Grid -->
      <div
        v-else
        class="stats-grid"
        :class="gridClasses"
      >
        <div
          v-for="stat in visibleStats"
          :key="stat.id"
          class="stat-card"
          :class="getStatCardClasses(stat)"
          :tabindex="stat.clickable !== false ? 0 : -1"
          role="button"
          :aria-label="getStatAriaLabel(stat)"
          @click="handleStatClick(stat)"
          @keydown="handleStatKeydown(stat, $event)"
        >
          <!-- Stat Icon -->
          <div class="stat-icon-container" :class="`icon-${stat.color}`">
            <Icon
              :name="stat.icon"
              class="stat-icon"
              :aria-hidden="true"
            />
          </div>

          <!-- Stat Content -->
          <div class="stat-content">
            <!-- Stat Value -->
            <div class="stat-value" :class="`value-${stat.color}`">
              {{ formatStatValue(stat.value) }}
            </div>

            <!-- Stat Label -->
            <div class="stat-label">
              {{ $t(stat.labelKey) }}
            </div>

            <!-- Stat Trend -->
            <div
              v-if="stat.trend && showTrends"
              class="stat-trend"
              :class="getTrendClasses(stat.trend)"
            >
              <Icon
                :name="getTrendIcon(stat.trend)"
                class="trend-icon"
                :aria-hidden="true"
              />
              <span class="trend-value">{{ stat.trend }}</span>
            </div>

            <!-- Stat Badge -->
            <SmartBadge
              v-if="stat.badge"
              :config="stat.badge"
              class="stat-badge"
              size="sm"
              @badge-clicked="handleBadgeClick"
            />
          </div>

          <!-- Stat Actions -->
          <div
            v-if="stat.actions && showActions"
            class="stat-actions"
          >
            <button
              v-for="action in stat.actions"
              :key="action.id"
              type="button"
              class="stat-action-btn"
              :aria-label="$t(action.labelKey)"
              @click.stop="executeStatAction(stat, action)"
            >
              <Icon :name="action.icon" class="w-4 h-4" />
            </button>
          </div>

          <!-- Stat Sparkline -->
          <div
            v-if="stat.sparkline && showSparklines"
            class="stat-sparkline"
            :aria-label="$t('dashboard.stats.sparkline', { label: $t(stat.labelKey) })"
          >
            <!-- Simple sparkline representation -->
            <svg
              class="sparkline-svg"
              viewBox="0 0 100 20"
              preserveAspectRatio="none"
            >
              <polyline
                :points="generateSparklinePoints(stat.sparkline)"
                class="sparkline-path"
                :class="`sparkline-${stat.color}`"
              />
            </svg>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div
        v-if="!loading && visibleStats.length === 0"
        class="stats-empty"
      >
        <Icon name="bar-chart" class="empty-icon" />
        <h3 class="empty-title">{{ $t('dashboard.stats.empty.title') }}</h3>
        <p class="empty-message">{{ $t('dashboard.stats.empty.message') }}</p>
      </div>
    </div>

    <!-- Stats Footer -->
    <div
      v-if="showFooter"
      class="stats-footer"
    >
      <!-- Refresh Controls -->
      <div class="footer-controls">
        <button
          type="button"
          class="control-btn"
          :disabled="loading || refreshing"
          :aria-label="$t('common.actions.refresh')"
          @click="handleRefresh"
        >
          <Icon
            name="refresh-cw"
            class="control-icon"
            :class="{ 'animate-spin': refreshing }"
          />
          <span class="control-label">{{ $t('common.actions.refresh') }}</span>
        </button>

        <!-- Auto Refresh Toggle -->
        <label class="auto-refresh-toggle">
          <input
            v-model="autoRefreshEnabled"
            type="checkbox"
            class="toggle-input"
            @change="handleAutoRefreshToggle"
          />
          <span class="toggle-slider" />
          <span class="toggle-label">{{ $t('dashboard.stats.autoRefresh') }}</span>
        </label>
      </div>

      <!-- Last Updated -->
      <div
        v-if="lastUpdated"
        class="footer-timestamp"
      >
        <Icon name="clock" class="timestamp-icon" />
        <span class="timestamp-text">
          {{ $t('common.lastUpdated') }}:
          <time :datetime="lastUpdated.toISOString()">
            {{ formatLastUpdated(lastUpdated) }}
          </time>
        </span>
      </div>
    </div>
  </SmartRoleWrapper>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { useUserContext } from '@/composables/useUserContext'
import { useRolePermissions } from '@/composables/useRolePermissions'
import SmartRoleWrapper from '@/components/SmartRoleWrapper.vue'
import SmartBadge from './SmartBadge.vue'
import Icon from '@/components/BaseIcon.vue'
import type { BadgeConfig, RoleAdaptationConfig } from '@/types/smartRoleWrapper'
import { formatTimestamp } from '@/utils/date'

// Stat interface
interface DashboardStat {
  id: string
  labelKey: string
  value: string | number
  trend?: string
  icon: string
  color: 'blue' | 'green' | 'yellow' | 'red' | 'purple' | 'gray'
  clickable?: boolean
  permissions?: string[]
  badge?: BadgeConfig
  actions?: StatAction[]
  sparkline?: number[]
  priority?: number
}

interface StatAction {
  id: string
  labelKey: string
  icon: string
  action: () => void
}

// Props
interface DashboardStatsProps {
  stats: DashboardStat[]
  loading?: boolean
  showTrends?: boolean
  showActions?: boolean
  showSparklines?: boolean
  showFooter?: boolean
  autoRefresh?: boolean
  refreshInterval?: number
  layout?: 'grid' | 'list' | 'compact'
  columns?: 2 | 3 | 4 | 6
}

const props = withDefaults(defineProps<DashboardStatsProps>(), {
  loading: false,
  showTrends: true,
  showActions: true,
  showSparklines: false,
  showFooter: true,
  autoRefresh: false,
  refreshInterval: 30000,
  layout: 'grid',
  columns: 4
})

// Emits
interface DashboardStatsEmits {
  'stat-clicked': [statId: string]
  'refresh-requested': []
  'action-executed': [statId: string, actionId: string]
}

const emit = defineEmits<DashboardStatsEmits>()

// Composables
const { t } = useRoleAwareI18n()
const { isMobile, isTablet } = useUserContext()
const { hasAnyPermission } = useRolePermissions()

// Reactive state
const refreshing = ref(false)
const autoRefreshEnabled = ref(props.autoRefresh)
const lastUpdated = ref<Date | null>(null)
let autoRefreshInterval: number | null = null

// Computed properties
const containerClasses = computed(() => {
  const classes = []
  
  if (props.loading) classes.push('container-loading')
  if (props.layout) classes.push(`layout-${props.layout}`)
  
  return classes
})

const gridClasses = computed(() => {
  const classes = []
  
  // Responsive columns
  if (isMobile.value) {
    classes.push('grid-cols-1')
  } else if (isTablet.value) {
    classes.push('grid-cols-2')
  } else {
    switch (props.columns) {
      case 2:
        classes.push('grid-cols-2')
        break
      case 3:
        classes.push('grid-cols-3')
        break
      case 4:
        classes.push('grid-cols-4')
        break
      case 6:
        classes.push('grid-cols-6')
        break
      default:
        classes.push('grid-cols-4')
    }
  }
  
  return classes
})

const visibleStats = computed(() => {
  return props.stats
    .filter(stat => {
      // Filter by permissions
      if (stat.permissions?.length) {
        return hasAnyPermission(stat.permissions)
      }
      return true
    })
    .sort((a, b) => (a.priority || 0) - (b.priority || 0))
})

// Methods
const formatStatValue = (value: string | number): string => {
  if (typeof value === 'string') return value
  
  // Format numbers with appropriate localization
  if (value >= 1000000) {
    return `${(value / 1000000).toFixed(1)}M`
  } else if (value >= 1000) {
    return `${(value / 1000).toFixed(1)}K`
  }
  
  return value.toString()
}

const getStatCardClasses = (stat: DashboardStat): string[] => {
  const classes = ['stat-card-base']
  
  if (stat.clickable !== false) {
    classes.push('stat-clickable')
  }
  
  classes.push(`stat-${stat.color}`)
  
  return classes
}

const getStatAriaLabel = (stat: DashboardStat): string => {
  const label = t(stat.labelKey)
  const value = formatStatValue(stat.value)
  let ariaLabel = t('dashboard.stats.statValue', { label, value })
  
  if (stat.trend) {
    const trendText = getTrendText(stat.trend)
    ariaLabel += `. ${trendText}`
  }
  
  return ariaLabel
}

const getTrendClasses = (trend: string): string[] => {
  const classes = ['trend-base']
  
  if (trend.startsWith('+')) {
    classes.push('trend-positive')
  } else if (trend.startsWith('-')) {
    classes.push('trend-negative')
  } else {
    classes.push('trend-neutral')
  }
  
  return classes
}

const getTrendIcon = (trend: string): string => {
  if (trend.startsWith('+')) return 'trending-up'
  if (trend.startsWith('-')) return 'trending-down'
  return 'minus'
}

const getTrendText = (trend: string): string => {
  if (trend.startsWith('+')) {
    return t('dashboard.stats.trendUp', { value: trend.substring(1) })
  } else if (trend.startsWith('-')) {
    return t('dashboard.stats.trendDown', { value: trend.substring(1) })
  }
  return t('dashboard.stats.trendNeutral', { value: trend })
}

const generateSparklinePoints = (data: number[]): string => {
  if (!data || data.length === 0) return ''
  
  const max = Math.max(...data)
  const min = Math.min(...data)
  const range = max - min
  
  return data
    .map((value, index) => {
      const x = (index / (data.length - 1)) * 100
      const y = range === 0 ? 10 : 20 - ((value - min) / range) * 20
      return `${x},${y}`
    })
    .join(' ')
}

const handleStatClick = (stat: DashboardStat) => {
  if (stat.clickable === false) return
  emit('stat-clicked', stat.id)
}

const handleStatKeydown = (stat: DashboardStat, event: KeyboardEvent) => {
  if (stat.clickable === false) return
  if (event.key === 'Enter' || event.key === ' ') {
    event.preventDefault()
    handleStatClick(stat)
  }
}

const handleBadgeClick = (badgeId: string) => {
  console.log('Stat badge clicked:', badgeId)
}

const executeStatAction = (stat: DashboardStat, action: StatAction) => {
  action.action()
  emit('action-executed', stat.id, action.id)
}

const handleRefresh = async () => {
  if (refreshing.value) return
  
  refreshing.value = true
  emit('refresh-requested')
  
  // Update timestamp
  lastUpdated.value = new Date()
  
  // Simulate refresh delay
  setTimeout(() => {
    refreshing.value = false
  }, 1000)
}

const handleAutoRefreshToggle = () => {
  if (autoRefreshEnabled.value) {
    startAutoRefresh()
  } else {
    stopAutoRefresh()
  }
}

const startAutoRefresh = () => {
  if (autoRefreshInterval) clearInterval(autoRefreshInterval)
  
  autoRefreshInterval = window.setInterval(() => {
    if (!refreshing.value) {
      handleRefresh()
    }
  }, props.refreshInterval)
}

const stopAutoRefresh = () => {
  if (autoRefreshInterval) {
    clearInterval(autoRefreshInterval)
    autoRefreshInterval = null
  }
}

const formatLastUpdated = (date: Date): string => {
  const now = Date.now()
  const diffMs = now - date.getTime()
  const diffMinutes = Math.floor(diffMs / 60000)
  
  if (diffMinutes < 1) return t('common.time.justNow')
  if (diffMinutes < 60) return t('common.time.minutesAgo', { count: diffMinutes })
  
  const diffHours = Math.floor(diffMinutes / 60)
  if (diffHours < 24) return t('common.time.hoursAgo', { count: diffHours })
  
  return formatTimestamp(date, { format: { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' } })
}

const onRoleAdapted = (config: RoleAdaptationConfig) => {
  console.log('DashboardStats adapted for role:', config.roleContext.primaryRole.slug)
}

// Lifecycle
onMounted(() => {
  lastUpdated.value = new Date()
  
  if (autoRefreshEnabled.value) {
    startAutoRefresh()
  }
})

onUnmounted(() => {
  stopAutoRefresh()
})

// Watch auto refresh changes
watch(() => props.autoRefresh, (newValue) => {
  autoRefreshEnabled.value = newValue
  if (newValue) {
    startAutoRefresh()
  } else {
    stopAutoRefresh()
  }
})
</script>

<style scoped>
.dashboard-stats {
  @apply w-full;
}

/* Stats Container */
.stats-container {
  @apply relative;
}

.container-loading {
  @apply opacity-75;
}

/* Loading Skeletons */
.stats-loading {
  @apply grid gap-6;
}

.layout-grid .stats-loading {
  @apply grid-cols-1 sm:grid-cols-2 lg:grid-cols-4;
}

.stat-skeleton {
  @apply flex items-center p-6 bg-white rounded-lg border border-gray-200 animate-pulse;
}

.skeleton-icon {
  @apply w-12 h-12 bg-gray-300 rounded-lg mr-4;
}

.skeleton-content {
  @apply flex-1 space-y-2;
}

.skeleton-value {
  @apply h-6 bg-gray-300 rounded w-20;
}

.skeleton-label {
  @apply h-4 bg-gray-200 rounded w-32;
}

/* Stats Grid */
.stats-grid {
  @apply grid gap-6;
}

/* Stat Cards */
.stat-card {
  @apply relative bg-white rounded-lg border border-gray-200 p-6 transition-all duration-200;
}

.stat-card-base {
  @apply shadow-sm hover:shadow-md;
}

.stat-clickable {
  @apply cursor-pointer hover:border-gray-300;
  @apply focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-1;
}

.stat-clickable:hover {
  @apply transform -translate-y-1;
}

/* Stat Colors */
.stat-blue {
  @apply border-l-4 border-l-blue-500;
}

.stat-blue:hover {
  @apply border-l-blue-600;
}

.stat-green {
  @apply border-l-4 border-l-green-500;
}

.stat-green:hover {
  @apply border-l-green-600;
}

.stat-yellow {
  @apply border-l-4 border-l-yellow-500;
}

.stat-yellow:hover {
  @apply border-l-yellow-600;
}

.stat-red {
  @apply border-l-4 border-l-red-500;
}

.stat-red:hover {
  @apply border-l-red-600;
}

.stat-purple {
  @apply border-l-4 border-l-purple-500;
}

.stat-purple:hover {
  @apply border-l-purple-600;
}

.stat-gray {
  @apply border-l-4 border-l-gray-500;
}

.stat-gray:hover {
  @apply border-l-gray-600;
}

/* Stat Icon Container */
.stat-icon-container {
  @apply absolute top-4 right-4 w-12 h-12 rounded-lg flex items-center justify-center;
}

.icon-blue {
  @apply bg-blue-100;
}

.icon-green {
  @apply bg-green-100;
}

.icon-yellow {
  @apply bg-yellow-100;
}

.icon-red {
  @apply bg-red-100;
}

.icon-purple {
  @apply bg-purple-100;
}

.icon-gray {
  @apply bg-gray-100;
}

.stat-icon {
  @apply w-6 h-6;
}

.icon-blue .stat-icon {
  @apply text-blue-600;
}

.icon-green .stat-icon {
  @apply text-green-600;
}

.icon-yellow .stat-icon {
  @apply text-yellow-600;
}

.icon-red .stat-icon {
  @apply text-red-600;
}

.icon-purple .stat-icon {
  @apply text-purple-600;
}

.icon-gray .stat-icon {
  @apply text-gray-600;
}

/* Stat Content */
.stat-content {
  @apply pr-16;
}

.stat-value {
  @apply text-3xl font-bold mb-2;
}

.value-blue {
  @apply text-blue-600;
}

.value-green {
  @apply text-green-600;
}

.value-yellow {
  @apply text-yellow-600;
}

.value-red {
  @apply text-red-600;
}

.value-purple {
  @apply text-purple-600;
}

.value-gray {
  @apply text-gray-600;
}

.stat-label {
  @apply text-sm font-medium text-gray-600 mb-2;
}

.stat-badge {
  @apply mt-2;
}

/* Stat Trends */
.stat-trend {
  @apply flex items-center space-x-1 text-sm font-medium;
}

.trend-positive {
  @apply text-green-600;
}

.trend-negative {
  @apply text-red-600;
}

.trend-neutral {
  @apply text-gray-600;
}

.trend-icon {
  @apply w-4 h-4;
}

.trend-value {
  @apply text-sm;
}

/* Stat Actions */
.stat-actions {
  @apply absolute top-2 right-2 flex space-x-1;
}

.stat-action-btn {
  @apply p-1 text-gray-400 hover:text-gray-600 rounded transition-colors;
  @apply focus:outline-none focus:ring-1 focus:ring-blue-500;
}

/* Stat Sparklines */
.stat-sparkline {
  @apply mt-3 h-8;
}

.sparkline-svg {
  @apply w-full h-full;
}

.sparkline-path {
  @apply fill-none stroke-2;
}

.sparkline-blue {
  @apply stroke-blue-500;
}

.sparkline-green {
  @apply stroke-green-500;
}

.sparkline-yellow {
  @apply stroke-yellow-500;
}

.sparkline-red {
  @apply stroke-red-500;
}

.sparkline-purple {
  @apply stroke-purple-500;
}

.sparkline-gray {
  @apply stroke-gray-500;
}

/* Empty State */
.stats-empty {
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

/* Stats Footer */
.stats-footer {
  @apply flex items-center justify-between mt-6 pt-4 border-t border-gray-200;
}

.footer-controls {
  @apply flex items-center space-x-4;
}

.control-btn {
  @apply flex items-center space-x-2 px-3 py-2 text-sm text-gray-600 hover:text-gray-800 transition-colors;
  @apply focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-1 rounded-md;
  @apply disabled:opacity-50 disabled:cursor-not-allowed;
}

.control-icon {
  @apply w-4 h-4;
}

.control-label {
  @apply font-medium;
}

/* Auto Refresh Toggle */
.auto-refresh-toggle {
  @apply flex items-center space-x-2 cursor-pointer;
}

.toggle-input {
  @apply sr-only;
}

.toggle-slider {
  @apply relative inline-block w-10 h-6 bg-gray-200 rounded-full transition-colors;
  @apply focus-within:ring-2 focus-within:ring-blue-500 focus-within:ring-offset-1;
}

.toggle-slider:before {
  @apply absolute left-1 top-1 w-4 h-4 bg-white rounded-full transition-transform;
  content: '';
}

.toggle-input:checked + .toggle-slider {
  @apply bg-blue-600;
}

.toggle-input:checked + .toggle-slider:before {
  @apply transform translate-x-4;
}

.toggle-label {
  @apply text-sm font-medium text-gray-700;
}

/* Footer Timestamp */
.footer-timestamp {
  @apply flex items-center space-x-2 text-sm text-gray-500;
}

.timestamp-icon {
  @apply w-4 h-4;
}

/* Layout Variants */
.layout-list .stats-grid {
  @apply grid-cols-1 gap-4;
}

.layout-list .stat-card {
  @apply flex items-center p-4;
}

.layout-list .stat-content {
  @apply pr-4;
}

.layout-list .stat-value {
  @apply text-2xl mb-1;
}

.layout-compact .stat-card {
  @apply p-4;
}

.layout-compact .stat-value {
  @apply text-2xl;
}

.layout-compact .stat-icon-container {
  @apply w-10 h-10 top-3 right-3;
}

.layout-compact .stat-icon {
  @apply w-5 h-5;
}

/* Responsive Adjustments */
@media (max-width: 768px) {
  .stats-grid {
    @apply grid-cols-1 gap-4;
  }
  
  .stat-card {
    @apply p-4;
  }
  
  .stat-value {
    @apply text-2xl;
  }
  
  .stats-footer {
    @apply flex-col items-start space-y-4;
  }
  
  .footer-controls {
    @apply w-full justify-between;
  }
}

@media (min-width: 769px) and (max-width: 1024px) {
  .stats-grid {
    @apply grid-cols-2;
  }
}

/* High Contrast Mode */
@media (prefers-contrast: high) {
  .stat-card {
    @apply border-2 border-black;
  }
  
  .stat-clickable:focus {
    @apply ring-4 ring-black;
  }
}

/* Reduced Motion */
@media (prefers-reduced-motion: reduce) {
  .stat-card,
  .stat-skeleton,
  .control-icon {
    @apply transition-none;
  }
  
  .stat-clickable:hover {
    @apply transform-none;
  }
  
  .control-icon {
    @apply animate-none;
  }
}

/* Print Styles */
@media print {
  .stats-footer,
  .stat-actions {
    @apply hidden;
  }
  
  .stat-card {
    @apply shadow-none border border-gray-400;
  }
}
</style>