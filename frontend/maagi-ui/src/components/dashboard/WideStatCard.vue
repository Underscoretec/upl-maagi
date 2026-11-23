<!--
  WideStatCard Component

  A wide stat card for the agency dashboard.
  Supports horizontal (3-col) and vertical (stacked) layout variants.
  Each section displays a label, value, optional subtitle, and optional trend.
  Sections can optionally be clickable via a route property.
  Supports loading skeletons and permission-based visibility.
-->
<template>
  <div
    v-if="isVisible"
    class="wide-stat-card"
    :class="{ 'card-loading': loading }"
    :aria-label="title"
  >
    <!-- Card Header -->
    <div class="card-header">
      <div class="header-icon" :class="`icon-${color}`">
        <Icon :name="icon" class="header-icon-svg" :aria-hidden="true" />
      </div>
      <h3 class="header-title">{{ title }}</h3>
    </div>

    <!-- Loading Skeleton -->
    <div v-if="loading" class="card-body-loading" :class="{ 'layout-vertical': layout === 'vertical' }">
      <div
        v-for="n in sections.length || 3"
        :key="n"
        class="section-skeleton"
      >
        <div class="skeleton-value" />
        <div class="skeleton-label" />
        <div class="skeleton-subtitle" />
      </div>
    </div>

    <!-- Card Body -->
    <div v-else class="card-body" :class="{ 'layout-vertical': layout === 'vertical' }">
      <component
        v-for="(section, index) in sections"
        :is="section.route ? 'router-link' : 'div'"
        :key="section.id || index"
        :to="section.route || undefined"
        class="card-section"
        :class="[
          { 'section-border': index > 0 && layout !== 'vertical' },
          { 'section-clickable': !!section.route }
        ]"
      >
        <div class="section-value" :class="`value-${color}`">
          {{ section.value }}
        </div>
        <div class="section-label">
          {{ section.label }}
        </div>
        <div v-if="section.subtitle" class="section-subtitle">
          {{ section.subtitle }}
        </div>
        <div
          v-if="section.trend"
          class="section-trend"
          :class="getTrendClass(section.trend)"
        >
          <Icon
            :name="section.trend.startsWith('+') ? 'trending-up' : section.trend.startsWith('-') ? 'trending-down' : 'minus'"
            class="trend-icon"
            :aria-hidden="true"
          />
          <span>{{ section.trend }}</span>
        </div>
        <span
          v-if="section.badge"
          class="section-badge"
          :class="`badge-${section.badge.variant || 'info'}`"
        >
          {{ section.badge.text }}
        </span>
      </component>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRolePermissions } from '@/composables/useRolePermissions'
import Icon from '@/components/BaseIcon.vue'

export interface WideStatSection {
  id?: string
  label: string
  value: string | number
  subtitle?: string
  trend?: string
  route?: string | Record<string, unknown>
  badge?: {
    text: string
    variant?: 'success' | 'warning' | 'danger' | 'info'
  }
}

interface WideStatCardProps {
  title: string
  icon: string
  color: 'blue' | 'green' | 'yellow' | 'red' | 'purple' | 'gray' | 'indigo' | 'emerald'
  sections: WideStatSection[]
  loading?: boolean
  permissions?: string[]
  layout?: 'horizontal' | 'vertical'
}

const props = withDefaults(defineProps<WideStatCardProps>(), {
  loading: false,
  permissions: () => [],
  layout: 'horizontal'
})

const { hasAnyPermission } = useRolePermissions()

const isVisible = computed(() => {
  if (!props.permissions || props.permissions.length === 0) return true
  return props.permissions.some(p => hasAnyPermission(p))
})

const getTrendClass = (trend: string): string => {
  if (trend.startsWith('+')) return 'trend-positive'
  if (trend.startsWith('-')) return 'trend-negative'
  return 'trend-neutral'
}
</script>

<style scoped>
.wide-stat-card {
  @apply bg-white rounded-lg border border-gray-200 shadow-sm overflow-hidden h-full;
  @apply transition-all duration-200;
}

.wide-stat-card:hover {
  @apply shadow-xl -translate-y-1;
}

/* Card Header */
.card-header {
  @apply flex items-center gap-3 px-6 py-4 border-b border-gray-100;
}

.header-icon {
  @apply w-9 h-9 rounded-lg flex items-center justify-center flex-shrink-0;
}

.header-icon-svg {
  @apply w-5 h-5;
}

.header-title {
  @apply text-lg font-medium text-gray-900 truncate;
}

/* Icon Colors */
.icon-blue { @apply bg-blue-100; }
.icon-blue .header-icon-svg { @apply text-blue-600; }
.icon-green { @apply bg-green-100; }
.icon-green .header-icon-svg { @apply text-green-600; }
.icon-yellow { @apply bg-yellow-100; }
.icon-yellow .header-icon-svg { @apply text-yellow-600; }
.icon-red { @apply bg-red-100; }
.icon-red .header-icon-svg { @apply text-red-600; }
.icon-purple { @apply bg-purple-100; }
.icon-purple .header-icon-svg { @apply text-purple-600; }
.icon-indigo { @apply bg-indigo-100; }
.icon-indigo .header-icon-svg { @apply text-indigo-600; }
.icon-emerald { @apply bg-emerald-100; }
.icon-emerald .header-icon-svg { @apply text-emerald-600; }
.icon-gray { @apply bg-gray-100; }
.icon-gray .header-icon-svg { @apply text-gray-600; }

/* Card Body — Horizontal (default) */
.card-body {
  @apply grid grid-cols-3 divide-x divide-gray-100;
}

.card-section {
  @apply px-4 py-5 text-center no-underline;
}

.section-clickable {
  @apply cursor-pointer transition-colors;
}

.section-clickable:hover {
  @apply bg-gray-50;
}

/* Card Body — Vertical layout */
.layout-vertical {
  @apply grid-cols-1 divide-x-0 divide-y divide-gray-100;
}

.layout-vertical .card-section {
  @apply flex items-center justify-between text-left px-5 py-3.5;
}

.layout-vertical .section-value {
  @apply text-xl mb-0 order-2;
}

.layout-vertical .section-label {
  @apply order-1 text-sm;
}

.layout-vertical .section-subtitle {
  @apply order-3;
}

/* Section Values */
.section-value {
  @apply text-2xl font-bold mb-1;
}

.value-blue { @apply text-blue-600; }
.value-green { @apply text-green-600; }
.value-yellow { @apply text-yellow-600; }
.value-red { @apply text-red-600; }
.value-purple { @apply text-purple-600; }
.value-indigo { @apply text-indigo-600; }
.value-emerald { @apply text-emerald-600; }
.value-gray { @apply text-gray-600; }

.section-label {
  @apply text-xs font-medium text-gray-500 capitalize;
}

.section-subtitle {
  @apply text-xs text-gray-400 mt-1;
}

/* Trends */
.section-trend {
  @apply flex items-center justify-center gap-1 text-xs font-medium mt-1;
}

.trend-icon {
  @apply w-3 h-3;
}

.trend-positive { @apply text-green-600; }
.trend-negative { @apply text-red-600; }
.trend-neutral { @apply text-gray-500; }

/* Badge */
.section-badge {
  @apply inline-block mt-2 px-2 py-0.5 text-xs font-medium rounded-full;
}

.badge-success { @apply bg-green-100 text-green-700; }
.badge-warning { @apply bg-yellow-100 text-yellow-700; }
.badge-danger { @apply bg-red-100 text-red-700; }
.badge-info { @apply bg-blue-100 text-blue-700; }

/* Loading Skeleton */
.card-body-loading {
  @apply grid grid-cols-3 divide-x divide-gray-100;
}

.card-body-loading.layout-vertical {
  @apply grid-cols-1 divide-x-0 divide-y divide-gray-100;
}

.section-skeleton {
  @apply px-4 py-5 flex flex-col items-center space-y-2 animate-pulse;
}

.layout-vertical .section-skeleton {
  @apply flex-row items-center justify-between px-5 py-3.5 space-y-0 space-x-4;
}

.skeleton-value {
  @apply h-7 w-16 bg-gray-200 rounded;
}

.skeleton-label {
  @apply h-3 w-20 bg-gray-200 rounded;
}

.skeleton-subtitle {
  @apply h-3 w-14 bg-gray-100 rounded;
}

/* Responsive */
@media (max-width: 640px) {
  .card-body:not(.layout-vertical),
  .card-body-loading:not(.layout-vertical) {
    @apply grid-cols-1 divide-x-0 divide-y divide-gray-100;
  }

  .card-body:not(.layout-vertical) .card-section {
    @apply text-left px-5;
  }

  .card-body:not(.layout-vertical) .section-trend {
    @apply justify-start;
  }
}

/* Reduced Motion */
@media (prefers-reduced-motion: reduce) {
  .wide-stat-card {
    @apply transition-none;
  }
  .section-skeleton {
    @apply animate-none;
  }
}
</style>
