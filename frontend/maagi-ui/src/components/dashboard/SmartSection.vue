<!--
  SmartSection Component
  
  Universal section wrapper component with SmartRoleWrapper integration,
  performance monitoring, and adaptive behavior. Serves as the foundation
  for all dashboard section components.
-->
<template>
  <SmartRoleWrapper
    component="section"
    :adaptive-classes="true"
    :adaptive-props="true"
    layout-mode="dashboard"
    performance-mode="optimized"
    :requires-permissions="permissions"
    :requires-roles="requiredRoles"
    :requires-ui-profiles="requiredUIProfiles"
    class="smart-section"
    :class="sectionClasses"
    :aria-label="sectionAriaLabel"
    @role-adapted="onRoleAdapted"
    @performance-update="onPerformanceUpdate"
  >
    <!-- Section Header -->
    <header
      v-if="showHeader"
      class="section-header"
      :class="headerClasses"
    >
      <!-- Title and Icon -->
      <div class="header-title-group">
        <Icon
          v-if="icon"
          :name="icon"
          class="section-icon"
          :class="iconClasses"
          :aria-hidden="true"
        />
        <h2 class="section-title" :class="titleClasses">
          {{ title || $t(titleKey || 'common.untitled') }}
        </h2>
        
        <!-- Section Badge -->
        <SmartBadge
          v-if="badge"
          :config="badge"
          class="section-badge"
          @badge-clicked="onBadgeClick"
          @count-updated="onBadgeUpdate"
        />
      </div>

      <!-- Header Actions -->
      <div
        v-if="showActions || $slots.actions"
        class="header-actions"
      >
        <!-- Default Actions -->
        <div v-if="showActions" class="default-actions">
          <!-- Refresh Button -->
          <button
            v-if="refreshable"
            type="button"
            class="action-btn refresh-btn"
            :disabled="loading || refreshing"
            :aria-label="$t('common.actions.refresh')"
            @click="handleRefresh"
          >
            <Icon
              name="refresh-cw"
              class="action-icon"
              :class="{ 'animate-spin': refreshing }"
              :aria-hidden="true"
            />
          </button>

          <!-- Settings Button -->
          <button
            v-if="configurable"
            type="button"
            class="action-btn settings-btn"
            :aria-label="$t('common.actions.settings')"
            @click="handleSettings"
          >
            <Icon name="settings" class="action-icon" :aria-hidden="true" />
          </button>

          <!-- Expand/Collapse Button -->
          <button
            v-if="collapsible"
            type="button"
            class="action-btn collapse-btn"
            :aria-label="isCollapsed ? $t('common.actions.expand') : $t('common.actions.collapse')"
            @click="toggleCollapse"
          >
            <Icon
              :name="isCollapsed ? 'chevron-down' : 'chevron-up'"
              class="action-icon"
              :aria-hidden="true"
            />
          </button>
        </div>

        <!-- Custom Actions Slot -->
        <div v-if="$slots.actions" class="custom-actions">
          <slot name="actions" />
        </div>
      </div>
    </header>

    <!-- Section Content -->
    <div
      class="section-content"
      :class="contentClasses"
      :aria-hidden="isCollapsed"
    >
      <!-- Loading State -->
      <div
        v-if="loading"
        class="section-loading"
        :aria-label="$t('common.loading')"
      >
        <div class="loading-spinner" />
        <p class="loading-text">
          {{ loadingText || $t('common.loadingData') }}
        </p>
      </div>

      <!-- Error State -->
      <div
        v-else-if="error"
        class="section-error"
        role="alert"
      >
        <Icon name="alert-triangle" class="error-icon" />
        <div class="error-content">
          <h3 class="error-title">{{ $t('common.error.title') }}</h3>
          <p class="error-message">
            {{ error.message || $t('common.error.generic') }}
          </p>
          <button
            v-if="retryable"
            type="button"
            class="error-retry-btn"
            @click="handleRetry"
          >
            {{ $t('common.actions.retry') }}
          </button>
        </div>
      </div>

      <!-- Empty State -->
      <div
        v-else-if="isEmpty && !loading"
        class="section-empty"
      >
        <Icon
          :name="emptyIcon || 'inbox'"
          class="empty-icon"
          :aria-hidden="true"
        />
        <div class="empty-content">
          <h3 class="empty-title">
            {{ emptyTitle || $t('common.empty.title') }}
          </h3>
          <p class="empty-message">
            {{ emptyMessage || $t('common.empty.message') }}
          </p>
          <button
            v-if="emptyAction"
            type="button"
            class="empty-action-btn"
            @click="handleEmptyAction"
          >
            <Icon :name="emptyActionIcon || 'plus'" class="w-4 h-4 mr-2" />
            {{ emptyAction }}
          </button>
        </div>
      </div>

      <!-- Main Content -->
      <div
        v-else
        class="section-main-content"
        :class="{ 'content-collapsed': isCollapsed }"
      >
        <slot />
      </div>
    </div>

    <!-- Section Footer -->
    <footer
      v-if="showFooter || $slots.footer"
      class="section-footer"
      :class="footerClasses"
    >
      <!-- Performance Indicators -->
      <div
        v-if="showPerformance"
        class="footer-performance"
      >
        <span class="performance-label">
          {{ $t('common.performance.loadTime') }}:
        </span>
        <SmartBadge
          :config="{
            id: `${sectionId}-performance`,
            text: `${loadTime}ms`,
            variant: loadTime < 1000 ? 'success' : loadTime < 3000 ? 'warning' : 'danger',
            size: 'sm'
          }"
        />
      </div>

      <!-- Custom Footer Slot -->
      <div v-if="$slots.footer" class="custom-footer">
        <slot name="footer" />
      </div>

      <!-- Last Updated -->
      <div
        v-if="lastUpdated"
        class="footer-timestamp"
      >
        <span class="timestamp-label">
          {{ $t('common.lastUpdated') }}:
        </span>
        <time
          :datetime="lastUpdated.toISOString()"
          class="timestamp-value"
          :title="formatTimestamp(lastUpdated, 'full')"
        >
          {{ formatTimestamp(lastUpdated, 'relative') }}
        </time>
      </div>
    </footer>
  </SmartRoleWrapper>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { useUserContext } from '@/composables/useUserContext'
import SmartRoleWrapper from '@/components/SmartRoleWrapper.vue'
import SmartBadge from './SmartBadge.vue'
import Icon from '@/components/BaseIcon.vue'
import type { 
  BadgeConfig, 
  RoleAdaptationConfig, 
  PerformanceMetrics 
} from '@/types/smartRoleWrapper'
import type { UIProfile } from '@/types/roles'
import { formatTimestamp as utilFormatTimestamp } from '@/utils/date'

// Props
interface SmartSectionProps {
  sectionId: string
  title?: string
  titleKey?: string
  icon?: string
  loading?: boolean
  loadingText?: string
  error?: Error | null
  isEmpty?: boolean
  emptyTitle?: string
  emptyMessage?: string
  emptyAction?: string
  emptyActionIcon?: string
  emptyIcon?: string
  permissions?: string[]
  requiredRoles?: string[]
  requiredUIProfiles?: UIProfile[]
  badge?: BadgeConfig
  refreshable?: boolean
  retryable?: boolean
  configurable?: boolean
  collapsible?: boolean
  defaultCollapsed?: boolean
  showHeader?: boolean
  showFooter?: boolean
  showActions?: boolean
  showPerformance?: boolean
  variant?: 'default' | 'card' | 'panel' | 'minimal'
  size?: 'sm' | 'md' | 'lg' | 'xl'
  spacing?: 'tight' | 'normal' | 'loose'
  lastUpdated?: Date
}

const props = withDefaults(defineProps<SmartSectionProps>(), {
  loading: false,
  error: null,
  isEmpty: false,
  refreshable: false,
  retryable: true,
  configurable: false,
  collapsible: false,
  defaultCollapsed: false,
  showHeader: true,
  showFooter: false,
  showActions: true,
  showPerformance: false,
  variant: 'default',
  size: 'md',
  spacing: 'normal'
})

// Emits
interface SmartSectionEmits {
  'refresh-requested': []
  'settings-clicked': []
  'collapsed-changed': [collapsed: boolean]
  'badge-clicked': [badgeId: string]
  'badge-updated': [count: number]
  'empty-action-clicked': []
  'retry-requested': []
  'performance-update': [metrics: PerformanceMetrics]
}

const emit = defineEmits<SmartSectionEmits>()

// Composables
const { t } = useRoleAwareI18n()
const { uiProfile } = useUserContext()

// Reactive state
const isCollapsed = ref(props.defaultCollapsed)
const refreshing = ref(false)
const loadTime = ref(0)
const mountTime = ref(Date.now())

// Computed properties
const sectionAriaLabel = computed(() => {
  const title = props.title || t(props.titleKey || 'common.section')
  return t('common.accessibility.sectionLabel', { title })
})

const sectionClasses = computed(() => {
  const classes = ['smart-section-base']
  
  // Variant classes
  classes.push(`section-${props.variant}`)
  
  // Size classes
  classes.push(`section-${props.size}`)
  
  // Spacing classes
  classes.push(`section-spacing-${props.spacing}`)
  
  // State classes
  if (props.loading) classes.push('section-loading-state')
  if (props.error) classes.push('section-error-state')
  if (props.isEmpty) classes.push('section-empty-state')
  if (isCollapsed.value) classes.push('section-collapsed')
  
  // UI Profile specific classes
  if (uiProfile.value) {
    classes.push(`section-profile-${uiProfile.value.toLowerCase()}`)
  }
  
  return classes
})

const headerClasses = computed(() => {
  const classes = []
  
  if (props.collapsible) classes.push('header-collapsible')
  if (props.badge) classes.push('header-with-badge')
  
  return classes
})

const titleClasses = computed(() => {
  const classes = []
  
  switch (props.size) {
    case 'sm':
      classes.push('text-lg')
      break
    case 'md':
      classes.push('text-xl')
      break
    case 'lg':
      classes.push('text-2xl')
      break
    case 'xl':
      classes.push('text-3xl')
      break
  }
  
  return classes
})

const iconClasses = computed(() => {
  const classes = []
  
  switch (props.size) {
    case 'sm':
      classes.push('w-4 h-4')
      break
    case 'md':
      classes.push('w-5 h-5')
      break
    case 'lg':
      classes.push('w-6 h-6')
      break
    case 'xl':
      classes.push('w-7 h-7')
      break
  }
  
  return classes
})

const contentClasses = computed(() => {
  const classes = []
  
  if (isCollapsed.value) classes.push('content-collapsed')
  if (props.variant === 'card') classes.push('content-card')
  if (props.variant === 'panel') classes.push('content-panel')
  
  return classes
})

const footerClasses = computed(() => {
  const classes = []
  
  if (props.showPerformance) classes.push('footer-with-performance')
  
  return classes
})

// Methods
const handleRefresh = async () => {
  if (refreshing.value) return
  
  refreshing.value = true
  emit('refresh-requested')
  
  // Simulate refresh delay
  setTimeout(() => {
    refreshing.value = false
  }, 1000)
}

const handleSettings = () => {
  emit('settings-clicked')
}

const toggleCollapse = () => {
  isCollapsed.value = !isCollapsed.value
  emit('collapsed-changed', isCollapsed.value)
}

const handleRetry = () => {
  emit('retry-requested')
}

const handleEmptyAction = () => {
  emit('empty-action-clicked')
}

const onBadgeClick = (badgeId: string) => {
  emit('badge-clicked', badgeId)
}

const onBadgeUpdate = (count: number) => {
  emit('badge-updated', count)
}

const onRoleAdapted = (config: RoleAdaptationConfig) => {
  console.log(`SmartSection ${props.sectionId} adapted for role:`, config.roleContext.primaryRole.slug)
}

const onPerformanceUpdate = (metrics: PerformanceMetrics) => {
  loadTime.value = Math.round(metrics.renderTime || 0)
  emit('performance-update', metrics)
}

const formatTimestamp = (date: Date, format: 'relative' | 'full') => {
  if (format === 'full') {
    return utilFormatTimestamp(date, { format: { year: 'numeric', month: 'long', day: 'numeric', hour: '2-digit', minute: '2-digit', second: '2-digit' } })
  }
  
  // Relative format
  const now = Date.now()
  const diffMs = now - date.getTime()
  const diffMinutes = Math.floor(diffMs / 60000)
  
  if (diffMinutes < 1) return t('common.time.justNow')
  if (diffMinutes < 60) return t('common.time.minutesAgo', { count: diffMinutes })
  
  const diffHours = Math.floor(diffMinutes / 60)
  if (diffHours < 24) return t('common.time.hoursAgo', { count: diffHours })
  
  const diffDays = Math.floor(diffHours / 24)
  return t('common.time.daysAgo', { count: diffDays })
}

// Watch for collapse changes
watch(() => props.defaultCollapsed, (newValue) => {
  isCollapsed.value = newValue
})

// Track performance
onMounted(() => {
  const renderTime = Date.now() - mountTime.value
  loadTime.value = renderTime
})
</script>

<style scoped>
.smart-section {
  @apply w-full;
}

/* Base Section Styles */
.smart-section-base {
  @apply bg-white rounded-lg shadow-sm border border-gray-200;
}

/* Variant Styles */
.section-card {
  @apply shadow-md;
}

.section-panel {
  @apply border-2 border-gray-300;
}

.section-minimal {
  @apply shadow-none border-none bg-transparent;
}

/* Size Styles */
.section-sm {
  @apply text-sm;
}

.section-md {
  @apply text-base;
}

.section-lg {
  @apply text-lg;
}

.section-xl {
  @apply text-xl;
}

/* Spacing Styles */
.section-spacing-tight {
  --section-padding: 0.75rem;
}

.section-spacing-normal {
  --section-padding: 1rem;
}

.section-spacing-loose {
  --section-padding: 1.5rem;
}

/* Section Header */
.section-header {
  @apply flex items-center justify-between p-4 border-b border-gray-200;
  padding: var(--section-padding);
  border-bottom-width: 1px;
}

.header-title-group {
  @apply flex items-center space-x-3;
}

.section-icon {
  @apply text-gray-600;
}

.section-title {
  @apply font-semibold text-gray-900;
}

.section-badge {
  @apply ml-2;
}

.header-actions {
  @apply flex items-center space-x-2;
}

.default-actions {
  @apply flex items-center space-x-1;
}

.action-btn {
  @apply p-2 text-gray-500 hover:text-gray-700 hover:bg-gray-100 rounded-md transition-colors;
  @apply focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-1;
  @apply disabled:opacity-50 disabled:cursor-not-allowed;
}

.action-icon {
  @apply w-4 h-4;
}

.custom-actions {
  @apply flex items-center space-x-2 ml-2;
}

/* Section Content */
.section-content {
  padding: var(--section-padding);
  @apply transition-all duration-200 ease-in-out;
}

.content-collapsed {
  @apply h-0 overflow-hidden;
  padding-top: 0;
  padding-bottom: 0;
}

.content-card {
  @apply bg-gray-50 rounded-md;
}

.content-panel {
  @apply bg-blue-50;
}

/* Loading State */
.section-loading {
  @apply flex flex-col items-center justify-center py-12 text-center;
}

.loading-spinner {
  @apply w-8 h-8 border-4 border-blue-600 border-t-transparent rounded-full animate-spin mb-4;
}

.loading-text {
  @apply text-gray-600;
}

/* Error State */
.section-error {
  @apply flex items-start p-6 bg-red-50 border border-red-200 rounded-lg;
}

.error-icon {
  @apply w-6 h-6 text-red-500 mr-3 mt-0.5;
}

.error-content {
  @apply flex-1;
}

.error-title {
  @apply text-lg font-semibold text-red-800 mb-2;
}

.error-message {
  @apply text-red-700 mb-4;
}

.error-retry-btn {
  @apply px-4 py-2 bg-red-600 text-white rounded-md hover:bg-red-700 transition-colors;
  @apply focus:outline-none focus:ring-2 focus:ring-red-500 focus:ring-offset-1;
}

/* Empty State */
.section-empty {
  @apply flex flex-col items-center justify-center py-12 text-center;
}

.empty-icon {
  @apply w-12 h-12 text-gray-400 mb-4;
}

.empty-content {
  @apply max-w-md;
}

.empty-title {
  @apply text-lg font-semibold text-gray-900 mb-2;
}

.empty-message {
  @apply text-gray-600 mb-6;
}

.empty-action-btn {
  @apply inline-flex items-center px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 transition-colors;
  @apply focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-1;
}

/* Main Content */
.section-main-content {
  @apply transition-all duration-200 ease-in-out;
}

/* Section Footer */
.section-footer {
  @apply flex items-center justify-between px-4 py-3 bg-gray-50 border-t border-gray-200 rounded-b-lg;
  padding-left: var(--section-padding);
  padding-right: var(--section-padding);
}

.footer-performance {
  @apply flex items-center space-x-2 text-sm;
}

.performance-label {
  @apply text-gray-600;
}

.custom-footer {
  @apply flex-1;
}

.footer-timestamp {
  @apply flex items-center space-x-2 text-sm text-gray-500;
}

.timestamp-label {
  @apply font-medium;
}

.timestamp-value {
  @apply text-gray-600;
}

/* State Modifiers */
.section-loading-state {
  @apply opacity-75;
}

.section-error-state {
  @apply border-red-200;
}

.section-empty-state {
  @apply bg-gray-50;
}

.section-collapsed {
  @apply overflow-hidden;
}

.section-collapsed .section-content {
  @apply h-0;
}

/* UI Profile Specific Styles */
.section-profile-admin_dashboard {
  @apply border-purple-200;
}

.section-profile-admin_dashboard .section-header {
  @apply bg-purple-50;
}

.section-profile-agency_dashboard {
  @apply border-blue-200;
}

.section-profile-agency_dashboard .section-header {
  @apply bg-blue-50;
}

.section-profile-financial_dashboard {
  @apply border-green-200;
}

.section-profile-financial_dashboard .section-header {
  @apply bg-green-50;
}

.section-profile-property_dashboard {
  @apply border-orange-200;
}

.section-profile-property_dashboard .section-header {
  @apply bg-orange-50;
}

/* Responsive Adjustments */
@media (max-width: 768px) {
  .section-header {
    @apply flex-col items-start space-y-3;
  }
  
  .header-title-group {
    @apply w-full;
  }
  
  .header-actions {
    @apply w-full justify-end;
  }
  
  .section-footer {
    @apply flex-col items-start space-y-2;
  }
}

/* High Contrast Mode */
@media (prefers-contrast: high) {
  .smart-section-base {
    @apply border-2 border-black;
  }
  
  .section-header {
    @apply border-b-2 border-black;
  }
}

/* Reduced Motion */
@media (prefers-reduced-motion: reduce) {
  .section-content,
  .section-main-content,
  .loading-spinner {
    @apply transition-none animate-none;
  }
}

/* Print Styles */
@media print {
  .header-actions,
  .section-footer {
    @apply hidden;
  }
  
  .smart-section-base {
    @apply shadow-none border border-gray-400;
  }
}
</style>