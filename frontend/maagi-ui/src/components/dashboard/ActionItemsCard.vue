<!--
  ActionItemsCard Component

  Displays a permission-gated list of action items requiring attention.
  Each item shows an icon badge, description text, count, and clickable router link.
  Financial items are gated behind financial:read permission.
  Maintenance items are gated behind maintenance:read permission.
-->
<template>
  <div class="action-items-card">
    <!-- Card Header -->
    <div class="card-header">
      <div class="header-icon">
        <Icon name="clipboard-list" class="icon" :aria-hidden="true" />
      </div>
      <h3 class="header-title">{{ $t('dashboard.kpi.actionItems.title') }}</h3>
      <span v-if="totalCount > 0" class="header-count">{{ totalCount }}</span>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="card-loading">
      <div v-for="n in 3" :key="n" class="item-skeleton">
        <div class="skeleton-badge" />
        <div class="skeleton-text" />
        <div class="skeleton-count" />
      </div>
    </div>

    <!-- Action Items List -->
    <div v-else class="card-content">
      <!-- Empty state -->
      <div v-if="visibleItems.length === 0" class="empty-state">
        <Icon name="check-circle" class="empty-icon" :aria-hidden="true" />
        <p class="empty-text">{{ $t('dashboard.kpi.actionItems.allClear') }}</p>
      </div>

      <div v-else class="items-list">
        <router-link
          v-for="item in visibleItems"
          :key="item.id"
          :to="item.route"
          class="action-item"
          :class="{ 'item-urgent': item.urgent }"
        >
          <span class="item-badge" :class="`badge-${item.variant}`">
            <Icon :name="item.icon" class="badge-icon" :aria-hidden="true" />
          </span>
          <span class="item-text">{{ item.text }}</span>
          <span class="item-count" :class="`count-${item.variant}`">
            {{ item.count }}
          </span>
          <Icon name="chevron-right" class="item-arrow" :aria-hidden="true" />
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { useRolePermissions } from '@/composables/useRolePermissions'
import Icon from '@/components/BaseIcon.vue'
import type { EngagementKPIStats } from '@/services/analyticsService'

interface ActionItemsCardProps {
  engagementStats?: EngagementKPIStats
  arrearsCount?: number
  maintenancePending?: number
  loading?: boolean
}

const props = withDefaults(defineProps<ActionItemsCardProps>(), {
  arrearsCount: 0,
  maintenancePending: 0,
  loading: false
})

const { t } = useRoleAwareI18n()
const { hasPermission } = useRolePermissions()

interface ActionItem {
  id: string
  icon: string
  text: string
  count: number
  route: string
  variant: 'warning' | 'danger' | 'info' | 'success'
  urgent: boolean
  permission?: string // 'resource:action' format
}

const allItems = computed((): ActionItem[] => {
  const items: ActionItem[] = []

  // Engagements expiring soon (always visible)
  const expiringSoon = props.engagementStats?.expiringSoon || 0
  if (expiringSoon > 0) {
    items.push({
      id: 'engagements-expiring',
      icon: 'clock',
      text: t('dashboard.kpi.actionItems.engagementsExpiring', { count: expiringSoon }),
      count: expiringSoon,
      route: '/agency/engagements?status=active&expiring=true',
      variant: 'warning',
      urgent: expiringSoon >= 5
    })
  }

  // Draft engagements (always visible)
  const drafts = props.engagementStats?.draftsCount || 0
  if (drafts > 0) {
    items.push({
      id: 'draft-engagements',
      icon: 'file-text',
      text: t('dashboard.kpi.actionItems.draftEngagements', { count: drafts }),
      count: drafts,
      route: '/agency/engagements?status=draft',
      variant: 'info',
      urgent: false
    })
  }

  // Renters in arrears (gated by financial:read)
  if (props.arrearsCount > 0) {
    items.push({
      id: 'renters-arrears',
      icon: 'alert-triangle',
      text: t('dashboard.kpi.actionItems.rentersInArrears', { count: props.arrearsCount }),
      count: props.arrearsCount,
      route: '/agency/financial/accounts?tab=renters&filter=arrears',
      variant: 'danger',
      urgent: props.arrearsCount >= 3,
      permission: 'financial:read'
    })
  }

  // Maintenance pending (gated by maintenance:read)
  if (props.maintenancePending > 0) {
    items.push({
      id: 'maintenance-pending',
      icon: 'tool',
      text: t('dashboard.kpi.actionItems.maintenancePending', { count: props.maintenancePending }),
      count: props.maintenancePending,
      route: '/agency/maintenance?status=pending',
      variant: 'warning',
      urgent: props.maintenancePending >= 5,
      permission: 'maintenance:read'
    })
  }

  return items
})

const visibleItems = computed(() => {
  return allItems.value.filter(item => {
    if (!item.permission) return true
    const [resource, action] = item.permission.split(':')
    return hasPermission(resource, action)
  })
})

const totalCount = computed(() => {
  return visibleItems.value.reduce((sum, item) => sum + item.count, 0)
})
</script>

<style scoped>
.action-items-card {
  @apply bg-white rounded-lg border border-gray-200 shadow-sm overflow-hidden h-full;
  @apply transition-all duration-200;
}

.action-items-card:hover {
  @apply shadow-xl -translate-y-1;
}

/* Card Header */
.card-header {
  @apply flex items-center gap-3 px-6 py-4 border-b border-gray-100;
}

.header-icon {
  @apply w-9 h-9 rounded-lg flex items-center justify-center flex-shrink-0 bg-amber-100;
}

.icon {
  @apply w-5 h-5 text-amber-600;
}

.header-title {
  @apply text-lg font-medium text-gray-900 flex-1;
}

.header-count {
  @apply bg-amber-100 text-amber-700 text-xs font-bold px-2 py-0.5 rounded-full;
}

/* Loading */
.card-loading {
  @apply p-3 space-y-2;
}

.item-skeleton {
  @apply flex items-center gap-3 p-3 animate-pulse;
}

.skeleton-badge {
  @apply w-8 h-8 rounded-lg bg-gray-200;
}

.skeleton-text {
  @apply flex-1 h-3 bg-gray-200 rounded;
}

.skeleton-count {
  @apply w-8 h-5 bg-gray-200 rounded;
}

/* Content */
.card-content {
  @apply p-2;
}

/* Empty State */
.empty-state {
  @apply flex flex-col items-center justify-center py-8 text-center;
}

.empty-icon {
  @apply w-10 h-10 text-green-400 mb-2;
}

.empty-text {
  @apply text-sm text-gray-500 font-medium;
}

/* Items List */
.items-list {
  @apply space-y-1;
}

.action-item {
  @apply flex items-center gap-3 px-3 py-2.5 rounded-lg transition-colors cursor-pointer no-underline;
}

.action-item:hover {
  @apply bg-gray-50;
}

.item-urgent {
  @apply bg-red-50/50;
}

.item-urgent:hover {
  @apply bg-red-50;
}

/* Item Badge */
.item-badge {
  @apply w-8 h-8 rounded-lg flex items-center justify-center flex-shrink-0;
}

.badge-icon {
  @apply w-4 h-4;
}

.badge-warning { @apply bg-yellow-100; }
.badge-warning .badge-icon { @apply text-yellow-600; }
.badge-danger { @apply bg-red-100; }
.badge-danger .badge-icon { @apply text-red-600; }
.badge-info { @apply bg-blue-100; }
.badge-info .badge-icon { @apply text-blue-600; }
.badge-success { @apply bg-green-100; }
.badge-success .badge-icon { @apply text-green-600; }

/* Item Text */
.item-text {
  @apply text-sm text-gray-700 flex-1;
}

/* Item Count */
.item-count {
  @apply text-sm font-bold px-2 py-0.5 rounded-full;
}

.count-warning { @apply bg-yellow-100 text-yellow-700; }
.count-danger { @apply bg-red-100 text-red-700; }
.count-info { @apply bg-blue-100 text-blue-700; }
.count-success { @apply bg-green-100 text-green-700; }

/* Arrow */
.item-arrow {
  @apply w-4 h-4 text-gray-300;
}

/* Reduced Motion */
@media (prefers-reduced-motion: reduce) {
  .action-item {
    @apply transition-none;
  }
  .item-skeleton {
    @apply animate-none;
  }
}
</style>
