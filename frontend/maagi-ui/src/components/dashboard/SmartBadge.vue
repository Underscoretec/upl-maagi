<!--
  SmartBadge Component
  
  Intelligent badge component for real-time notifications with role-based
  visibility and adaptive behavior. Supports multiple variants, animations,
  and real-time updates with performance optimization.
-->
<template>
  <SmartRoleWrapper
    component="span"
    :adaptive-classes="true"
    :adaptive-props="true"
    performance-mode="aggressive"
    :requires-permissions="config.permissions"
    :requires-roles="config.requiredRoles"
    class="smart-badge"
    @role-adapted="onRoleAdapted"
  >
    <span
      v-if="shouldShowBadge"
      class="badge-container"
      :class="badgeClasses"
      :role="config.clickable ? 'button' : 'status'"
      :tabindex="config.clickable ? 0 : -1"
      :aria-label="badgeAriaLabel"
      :title="badgeTitle"
      @click="handleBadgeClick"
      @keydown="handleKeyDown"
    >
      <!-- Icon (if present) -->
      <Icon
        v-if="config.icon && showIcon"
        :name="config.icon"
        :class="iconClasses"
        :aria-hidden="true"
      />
      
      <!-- Count or Text Content -->
      <span
        v-if="displayText"
        class="badge-content"
        :class="contentClasses"
      >
        {{ displayText }}
      </span>
      
      <!-- Pulse Animation (for real-time updates) -->
      <span
        v-if="showPulse"
        class="badge-pulse"
        :class="pulseClasses"
      />
      
      <!-- Loading Indicator -->
      <div
        v-if="config.loading"
        class="badge-loading"
        :aria-label="$t('common.loading')"
      >
        <div class="loading-spinner" />
      </div>
    </span>
  </SmartRoleWrapper>
</template>

<script setup lang="ts">
import { computed, ref, watch, onMounted, onUnmounted } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { useUserContext } from '@/composables/useUserContext'
import SmartRoleWrapper from '@/components/SmartRoleWrapper.vue'
import Icon from '@/components/BaseIcon.vue'
import type { 
  BadgeConfig, 
  RoleAdaptationConfig 
} from '@/types/smartRoleWrapper'

// Props
interface SmartBadgeProps {
  config: BadgeConfig
  size?: 'xs' | 'sm' | 'md' | 'lg'
  maxCount?: number
  showZero?: boolean
  animate?: boolean
  realTimeUpdates?: boolean
}

const props = withDefaults(defineProps<SmartBadgeProps>(), {
  size: 'md',
  maxCount: 99,
  showZero: false,
  animate: true,
  realTimeUpdates: true
})

// Emits
interface SmartBadgeEmits {
  'badge-clicked': [badgeId: string, event: MouseEvent]
  'count-updated': [count: number]
  'visibility-changed': [visible: boolean]
}

const emit = defineEmits<SmartBadgeEmits>()

// Composables
const { t } = useRoleAwareI18n()
const { uiProfile } = useUserContext()

// Reactive state
const lastCount = ref(props.config.count || 0)
const showPulse = ref(false)
const pulseTimeout = ref<number | null>(null)

// Computed properties
const shouldShowBadge = computed(() => {
  if (props.config.hidden) return false
  if (!props.showZero && (props.config.count === 0 || props.config.count == null)) return false
  if (props.config.hideWhenEmpty && (!props.config.text && !props.config.count)) return false
  return true
})

const displayText = computed(() => {
  if (props.config.text) return props.config.text
  
  if (props.config.count != null) {
    if (props.config.count > props.maxCount) {
      return `${props.maxCount}+`
    }
    return props.config.count.toString()
  }
  
  return ''
})

const badgeClasses = computed(() => {
  const classes = ['badge-base']
  
  // Size classes
  classes.push(`badge-${props.size}`)
  
  // Variant classes
  if (props.config.variant) {
    classes.push(`badge-${props.config.variant}`)
  } else {
    classes.push('badge-default')
  }
  
  // State classes
  if (props.config.clickable) {
    classes.push('badge-clickable')
  }
  
  if (props.config.loading) {
    classes.push('badge-loading-state')
  }
  
  if (props.animate && showPulse.value) {
    classes.push('badge-animated')
  }
  
  // Priority classes
  if (props.config.priority) {
    classes.push(`badge-priority-${props.config.priority}`)
  }
  
  // UI Profile specific classes
  if (uiProfile.value) {
    classes.push(`badge-profile-${uiProfile.value.toLowerCase()}`)
  }
  
  return classes
})

const iconClasses = computed(() => {
  const classes = []
  
  switch (props.size) {
    case 'xs':
      classes.push('w-2 h-2')
      break
    case 'sm':
      classes.push('w-3 h-3')
      break
    case 'md':
      classes.push('w-4 h-4')
      break
    case 'lg':
      classes.push('w-5 h-5')
      break
  }
  
  return classes
})

const contentClasses = computed(() => {
  const classes = []
  
  if (props.config.icon && displayText.value) {
    classes.push('ml-1')
  }
  
  return classes
})

const pulseClasses = computed(() => {
  const classes = ['pulse-ring']
  
  if (props.config.variant) {
    classes.push(`pulse-${props.config.variant}`)
  }
  
  return classes
})

const showIcon = computed(() => {
  // Hide icon in xs size if there's text content
  if (props.size === 'xs' && displayText.value) return false
  return true
})

const badgeAriaLabel = computed(() => {
  if (props.config.ariaLabel) return t(props.config.ariaLabel)
  
  if (props.config.count != null) {
    const countText = props.config.count > props.maxCount 
      ? t('common.countExceeded', { max: props.maxCount })
      : t('common.count', { count: props.config.count })
    
    return props.config.labelKey 
      ? `${t(props.config.labelKey)}: ${countText}`
      : countText
  }
  
  if (props.config.text && props.config.labelKey) {
    return `${t(props.config.labelKey)}: ${props.config.text}`
  }
  
  return props.config.labelKey ? t(props.config.labelKey) : ''
})

const badgeTitle = computed(() => {
  if (props.config.tooltip) return t(props.config.tooltip)
  return badgeAriaLabel.value
})

// Methods
const handleBadgeClick = (event: MouseEvent) => {
  if (!props.config.clickable || props.config.loading) return
  
  event.preventDefault()
  event.stopPropagation()
  
  emit('badge-clicked', props.config.id || 'unknown', event)
}

const handleKeyDown = (event: KeyboardEvent) => {
  if (!props.config.clickable) return
  
  if (event.key === 'Enter' || event.key === ' ') {
    event.preventDefault()
    const mockEvent = new MouseEvent('click', {
      bubbles: true,
      cancelable: true,
      view: window
    })
    handleBadgeClick(mockEvent)
  }
}

const triggerPulseAnimation = () => {
  if (!props.animate) return
  
  showPulse.value = true
  
  if (pulseTimeout.value) {
    clearTimeout(pulseTimeout.value)
  }
  
  pulseTimeout.value = window.setTimeout(() => {
    showPulse.value = false
    pulseTimeout.value = null
  }, 1000)
}

const onRoleAdapted = (config: RoleAdaptationConfig) => {
  console.log('SmartBadge adapted for role:', config.roleContext.primaryRole.slug)
}

// Watchers
watch(() => props.config.count, (newCount, oldCount) => {
  if (newCount !== oldCount && props.realTimeUpdates) {
    triggerPulseAnimation()
    emit('count-updated', newCount || 0)
  }
  lastCount.value = newCount || 0
})

watch(() => shouldShowBadge.value, (visible) => {
  emit('visibility-changed', visible)
})

// Lifecycle
onMounted(() => {
  // Initialize real-time updates if enabled
  if (props.realTimeUpdates && props.config.updateInterval) {
    // This would integrate with a real-time service
    console.log(`SmartBadge ${props.config.id} ready for real-time updates`)
  }
})

onUnmounted(() => {
  if (pulseTimeout.value) {
    clearTimeout(pulseTimeout.value)
  }
})
</script>

<style scoped>
.smart-badge {
  @apply inline-block;
}

/* Base Badge Styles */
.badge-container {
  @apply inline-flex items-center justify-center font-medium rounded-full;
  @apply transition-all duration-200 ease-in-out;
}

.badge-container.badge-clickable {
  @apply cursor-pointer hover:scale-105 focus:outline-none focus:ring-2 focus:ring-offset-1;
}

.badge-container.badge-loading-state {
  @apply opacity-75;
}

/* Size Variants */
.badge-xs {
  @apply px-1 py-0.5 text-xs min-w-4 h-4;
}

.badge-sm {
  @apply px-1.5 py-0.5 text-xs min-w-5 h-5;
}

.badge-md {
  @apply px-2 py-1 text-sm min-w-6 h-6;
}

.badge-lg {
  @apply px-2.5 py-1 text-sm min-w-7 h-7;
}

/* Color Variants */
.badge-default {
  @apply bg-gray-100 text-gray-800 border border-gray-200;
}

.badge-primary {
  @apply bg-blue-100 text-blue-800 border border-blue-200;
}

.badge-success {
  @apply bg-green-100 text-green-800 border border-green-200;
}

.badge-warning {
  @apply bg-yellow-100 text-yellow-800 border border-yellow-200;
}

.badge-danger {
  @apply bg-red-100 text-red-800 border border-red-200;
}

.badge-info {
  @apply bg-cyan-100 text-cyan-800 border border-cyan-200;
}

/* Solid Variants */
.badge-primary-solid {
  @apply bg-blue-600 text-white;
}

.badge-success-solid {
  @apply bg-green-600 text-white;
}

.badge-warning-solid {
  @apply bg-yellow-600 text-white;
}

.badge-danger-solid {
  @apply bg-red-600 text-white;
}

/* Priority Styles */
.badge-priority-critical {
  @apply ring-2 ring-red-500 ring-opacity-50;
}

.badge-priority-high {
  @apply ring-1 ring-orange-400 ring-opacity-50;
}

/* Clickable States */
.badge-clickable.badge-default:hover {
  @apply bg-gray-200 text-gray-900;
}

.badge-clickable.badge-primary:hover {
  @apply bg-blue-200 text-blue-900;
}

.badge-clickable.badge-success:hover {
  @apply bg-green-200 text-green-900;
}

.badge-clickable.badge-danger:hover {
  @apply bg-red-200 text-red-900;
}

/* Focus States */
.badge-clickable:focus {
  @apply ring-blue-500;
}

/* Badge Content */
.badge-content {
  @apply font-semibold;
}

/* Pulse Animation */
.badge-animated {
  @apply relative;
}

.badge-pulse {
  @apply absolute inset-0 rounded-full animate-ping pointer-events-none;
}

.pulse-ring {
  @apply bg-blue-400 opacity-75;
}

.pulse-primary {
  @apply bg-blue-400;
}

.pulse-success {
  @apply bg-green-400;
}

.pulse-warning {
  @apply bg-yellow-400;
}

.pulse-danger {
  @apply bg-red-400;
}

/* Loading Spinner */
.badge-loading {
  @apply absolute inset-0 flex items-center justify-center;
}

.loading-spinner {
  @apply w-3 h-3 border border-current border-t-transparent rounded-full animate-spin;
}

/* UI Profile Specific Styles */
.badge-profile-admin_dashboard {
  @apply bg-purple-100 text-purple-800 border-purple-200;
}

.badge-profile-agency_dashboard {
  @apply bg-blue-100 text-blue-800 border-blue-200;
}

.badge-profile-financial_dashboard {
  @apply bg-green-100 text-green-800 border-green-200;
}

.badge-profile-property_dashboard {
  @apply bg-orange-100 text-orange-800 border-orange-200;
}

/* Dark Mode Support */
@media (prefers-color-scheme: dark) {
  .badge-default {
    @apply bg-gray-800 text-gray-200 border-gray-700;
  }
  
  .badge-primary {
    @apply bg-blue-900 text-blue-200 border-blue-800;
  }
  
  .badge-success {
    @apply bg-green-900 text-green-200 border-green-800;
  }
  
  .badge-warning {
    @apply bg-yellow-900 text-yellow-200 border-yellow-800;
  }
  
  .badge-danger {
    @apply bg-red-900 text-red-200 border-red-800;
  }
}

/* High Contrast Mode */
@media (prefers-contrast: high) {
  .badge-container {
    @apply border-2 border-black;
  }
  
  .badge-clickable:focus {
    @apply ring-4 ring-black;
  }
}

/* Reduced Motion */
@media (prefers-reduced-motion: reduce) {
  .badge-container,
  .badge-pulse,
  .loading-spinner {
    @apply transition-none animate-none;
  }
  
  .badge-clickable:hover {
    @apply scale-100;
  }
}

/* Print Styles */
@media print {
  .badge-pulse,
  .badge-loading {
    @apply hidden;
  }
  
  .badge-container {
    @apply bg-gray-300 text-black border-black;
  }
}
</style>