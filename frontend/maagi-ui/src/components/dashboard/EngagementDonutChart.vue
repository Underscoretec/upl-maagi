<!--
  EngagementDonutChart Component

  Displays a donut chart showing engagement type breakdown (rental, tax, sales)
  with a status bar below showing Active / Paused / Draft / Closed counts.
  Uses CSS conic-gradient for the donut chart.
-->
<template>
  <div class="engagement-donut-card">
    <!-- Card Header -->
    <div class="card-header">
      <div class="header-icon">
        <Icon name="pie-chart" class="icon" :aria-hidden="true" />
      </div>
      <h3 class="header-title">{{ $t('dashboard.kpi.engagements.title') }}</h3>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="card-loading">
      <div class="donut-skeleton" />
      <div class="legend-skeleton">
        <div v-for="n in 3" :key="n" class="legend-item-skeleton">
          <div class="legend-dot-skeleton" />
          <div class="legend-text-skeleton" />
        </div>
      </div>
    </div>

    <!-- Chart Content -->
    <div v-else class="card-content">
      <!-- Empty State -->
      <div v-if="total === 0" class="empty-state">
        <Icon name="inbox" class="empty-icon" :aria-hidden="true" />
        <p class="empty-text">{{ $t('dashboard.kpi.engagements.empty') }}</p>
      </div>

      <template v-else>
        <!-- Donut Chart + Legend -->
        <div class="chart-container">
          <!-- Donut -->
          <div
            class="donut"
            :style="donutStyle"
            role="img"
            :aria-label="donutAriaLabel"
          >
            <div class="donut-center">
              <span class="donut-total">{{ total }}</span>
              <span class="donut-label">{{ $t('dashboard.kpi.engagements.totalLabel') }}</span>
            </div>
          </div>

          <!-- Legend -->
          <div class="chart-legend">
            <div
              v-for="item in legendItems"
              :key="item.type"
              class="legend-item"
            >
              <span class="legend-dot" :style="{ backgroundColor: item.color }" />
              <span class="legend-type">{{ item.label }}</span>
              <span class="legend-count">{{ item.count }}</span>
              <span class="legend-pct">{{ item.percentage }}%</span>
            </div>
          </div>
        </div>

        <!-- Status Bar -->
        <div class="status-bar">
          <div
            v-for="status in statusItems"
            :key="status.key"
            class="status-item"
          >
            <span class="status-dot" :class="`dot-${status.key}`" />
            <span class="status-label">{{ status.label }}</span>
            <span class="status-count">{{ status.count }}</span>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import Icon from '@/components/BaseIcon.vue'
import type { EngagementKPIStats } from '@/services/analyticsService'

interface EngagementDonutChartProps {
  data?: EngagementKPIStats
  loading?: boolean
}

const props = withDefaults(defineProps<EngagementDonutChartProps>(), {
  loading: false
})

const { t } = useRoleAwareI18n()

const TYPE_COLORS: Record<string, string> = {
  rental: '#3B82F6',     // blue-500
  tax: '#F59E0B',        // amber-500
  sales: '#10B981',      // emerald-500
  other: '#8B5CF6'       // violet-500
}

const TYPE_LABELS: Record<string, string> = {
  rental: 'dashboard.kpi.engagements.types.rental',
  tax: 'dashboard.kpi.engagements.types.tax',
  sales: 'dashboard.kpi.engagements.types.sales',
  other: 'dashboard.kpi.engagements.types.other'
}

const total = computed(() => props.data?.total || 0)

const legendItems = computed(() => {
  if (!props.data?.byType) return []

  const entries = Object.entries(props.data.byType)
  return entries.map(([type, count]) => ({
    type,
    label: t(TYPE_LABELS[type] || `dashboard.kpi.engagements.types.${type}`),
    count,
    color: TYPE_COLORS[type] || '#6B7280',
    percentage: total.value > 0 ? Math.round((count / total.value) * 100) : 0
  }))
})

const donutStyle = computed(() => {
  if (!legendItems.value.length || total.value === 0) {
    return { background: '#E5E7EB' }
  }

  const segments: string[] = []
  let cumulative = 0

  for (const item of legendItems.value) {
    const pct = (item.count / total.value) * 100
    segments.push(`${item.color} ${cumulative}% ${cumulative + pct}%`)
    cumulative += pct
  }

  // Fill remaining if any rounding gap
  if (cumulative < 100) {
    const lastColor = legendItems.value[legendItems.value.length - 1]?.color || '#E5E7EB'
    segments.push(`${lastColor} ${cumulative}% 100%`)
  }

  return {
    background: `conic-gradient(${segments.join(', ')})`
  }
})

const donutAriaLabel = computed(() => {
  if (total.value === 0) return t('dashboard.kpi.engagements.empty')
  const parts = legendItems.value.map(i => `${i.label}: ${i.count} (${i.percentage}%)`)
  return `${t('dashboard.kpi.engagements.title')}: ${parts.join(', ')}`
})

const statusItems = computed(() => {
  const byStatus = props.data?.byStatus || {}
  const statuses = [
    { key: 'active', label: t('dashboard.kpi.engagements.statuses.active') },
    { key: 'paused', label: t('dashboard.kpi.engagements.statuses.paused') },
    { key: 'draft', label: t('dashboard.kpi.engagements.statuses.draft') },
    { key: 'closed', label: t('dashboard.kpi.engagements.statuses.closed') }
  ]

  return statuses.map(s => ({
    ...s,
    count: byStatus[s.key] || 0
  }))
})
</script>

<style scoped>
.engagement-donut-card {
  @apply bg-white rounded-lg border border-gray-200 shadow-sm overflow-hidden h-full;
  @apply transition-all duration-200;
}

.engagement-donut-card:hover {
  @apply shadow-xl -translate-y-1;
}

/* Card Header */
.card-header {
  @apply flex items-center gap-3 px-6 py-4 border-b border-gray-100;
}

.header-icon {
  @apply w-9 h-9 rounded-lg flex items-center justify-center flex-shrink-0 bg-indigo-100;
}

.icon {
  @apply w-5 h-5 text-indigo-600;
}

.header-title {
  @apply text-lg font-medium text-gray-900 flex-1;
}

.header-total {
  @apply text-lg font-bold text-indigo-600;
}

/* Loading */
.card-loading {
  @apply flex items-center gap-6 p-5;
}

.donut-skeleton {
  @apply w-24 h-24 rounded-full bg-gray-200 animate-pulse flex-shrink-0;
}

.legend-skeleton {
  @apply flex-1 space-y-3;
}

.legend-item-skeleton {
  @apply flex items-center gap-2 animate-pulse;
}

.legend-dot-skeleton {
  @apply w-3 h-3 rounded-full bg-gray-200;
}

.legend-text-skeleton {
  @apply h-3 w-24 bg-gray-200 rounded;
}

/* Content */
.card-content {
  @apply p-5;
}

/* Empty State */
.empty-state {
  @apply flex flex-col items-center justify-center py-6 text-center;
}

.empty-icon {
  @apply w-10 h-10 text-gray-300 mb-2;
}

.empty-text {
  @apply text-sm text-gray-400;
}

/* Chart Container */
.chart-container {
  @apply flex items-center gap-6;
}

/* Donut Chart */
.donut {
  @apply w-28 h-28 rounded-full flex-shrink-0 relative;
}

.donut-center {
  @apply absolute inset-3 bg-white rounded-full flex flex-col items-center justify-center;
}

.donut-total {
  @apply text-xl font-bold text-gray-800;
}

.donut-label {
  @apply text-[10px] text-gray-400 uppercase tracking-wide;
}

/* Legend */
.chart-legend {
  @apply flex-1 space-y-2;
}

.legend-item {
  @apply flex items-center gap-2 text-sm;
}

.legend-dot {
  @apply w-2.5 h-2.5 rounded-full flex-shrink-0;
}

.legend-type {
  @apply text-gray-600 flex-1;
}

.legend-count {
  @apply font-semibold text-gray-800;
}

.legend-pct {
  @apply text-xs text-gray-400 w-8 text-right;
}

/* Status Bar */
.status-bar {
  @apply flex items-center justify-between mt-4 pt-4 border-t border-gray-100;
}

.status-item {
  @apply flex items-center gap-1.5 text-xs;
}

.status-dot {
  @apply w-2 h-2 rounded-full;
}

.dot-active { @apply bg-green-500; }
.dot-paused { @apply bg-yellow-500; }
.dot-draft { @apply bg-gray-400; }
.dot-closed { @apply bg-red-400; }

.status-label {
  @apply text-gray-500;
}

.status-count {
  @apply font-semibold text-gray-700;
}

/* Responsive */
@media (max-width: 640px) {
  .chart-container {
    @apply flex-col;
  }

  .donut {
    @apply w-24 h-24;
  }

  .status-bar {
    @apply flex-wrap gap-3;
  }
}

/* Reduced Motion */
@media (prefers-reduced-motion: reduce) {
  .donut-skeleton,
  .legend-item-skeleton {
    @apply animate-none;
  }
}
</style>
