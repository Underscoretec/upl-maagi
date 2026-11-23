<template>
  <router-link
    :to="to"
    class="navigation-item flex items-center w-full px-3 py-2 text-left rounded-lg transition-all duration-200 group focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2"
    :class="[
      isActive ? 'bg-blue-100 text-blue-900 ring-1 ring-blue-300' : 'text-gray-700 hover:bg-gray-50 hover:text-gray-900',
      priorityClasses,
      disabledClasses
    ]"
    :aria-current="isActive ? 'page' : undefined"
    :aria-disabled="disabled"
    :aria-label="accessibilityLabel"
    role="menuitem"
    tabindex="0"
    @click="handleClick"
    @keydown.enter="handleClick"
    @keydown.space.prevent="handleClick"
  >
    <!-- Icon -->
    <component 
      :is="icon" 
      class="h-4 w-4 mr-3 flex-shrink-0"
      :class="[
        iconColor,
        isActive ? 'text-blue-600' : '',
        disabled ? 'text-gray-300' : ''
      ]"
    />
    
    <!-- Label -->
    <span class="text-sm font-medium flex-1 truncate">
      {{ label }}
    </span>
    
    <!-- Badge -->
    <SmartBadge 
      v-if="badge"
      :content="badge"
      :color="badgeColor"
      :priority="badgePriority"
      :pulsing="badgePulsing"
      :size="badgeSize"
      class="ml-2 flex-shrink-0"
    />
    
    <!-- External Link Indicator -->
    <ArrowTopRightOnSquareIcon 
      v-if="external"
      class="h-3 w-3 text-gray-400 ml-1 flex-shrink-0"
      aria-hidden="true"
      :aria-label="t('common.accessibility.opensInNewWindow')"
    />
    
    <!-- Loading Indicator -->
    <div 
      v-if="loading"
      class="ml-2 flex-shrink-0"
      :aria-label="t('common.accessibility.loading')"
      role="status"
    >
      <div class="animate-spin h-3 w-3 border border-gray-300 border-t-blue-600 rounded-full" aria-hidden="true"></div>
      <span class="sr-only">{{ t('common.accessibility.loading') }}</span>
    </div>
    
    <!-- Keyboard Shortcut -->
    <kbd 
      v-if="shortcut && !isMobile"
      class="hidden group-hover:inline-flex ml-auto px-2 py-1 text-xs font-semibold text-gray-500 bg-gray-100 border border-gray-200 rounded"
    >
      {{ shortcut }}
    </kbd>
  </router-link>
</template>

<script setup lang="ts">
import { computed, inject } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowTopRightOnSquareIcon } from '@heroicons/vue/24/outline'
import SmartBadge from './SmartBadge.vue'

interface Props {
  to: string | object
  icon: any
  label: string
  iconColor?: string
  badge?: string | number | null
  badgeColor?: 'red' | 'yellow' | 'blue' | 'green' | 'purple' | 'orange' | 'gray'
  badgePriority?: 'urgent' | 'high' | 'medium' | 'low'
  badgePulsing?: boolean
  badgeSize?: 'sm' | 'md' | 'lg'
  priority?: 'urgent' | 'high' | 'medium' | 'low'
  disabled?: boolean
  external?: boolean
  loading?: boolean
  shortcut?: string
  onClick?: () => void
}

interface Emits {
  (event: 'click'): void
  (event: 'navigate', to: string | object): void
}

const props = withDefaults(defineProps<Props>(), {
  iconColor: 'text-gray-500',
  badgeColor: 'blue',
  badgePriority: 'medium',
  badgePulsing: false,
  badgeSize: 'sm',
  priority: 'medium',
  disabled: false,
  external: false,
  loading: false
})

const emit = defineEmits<Emits>()
const route = useRoute()
const { t } = useI18n()

// Check for mobile context (could be injected from parent)
const isMobile = inject('isMobile', false)

// Computed properties
const isActive = computed(() => {
  if (typeof props.to === 'string') {
    return route.path === props.to || route.path.startsWith(props.to + '/')
  }
  
  if (typeof props.to === 'object' && props.to && 'name' in props.to) {
    return route.name === props.to.name
  }
  
  return false
})

const accessibilityLabel = computed(() => {
  let label = props.label
  
  if (props.badge && typeof props.badge === 'number' && props.badge > 0) {
    const itemText = props.badge === 1 ? t('common.accessibility.item') : t('common.accessibility.items')
    label += ` (${props.badge} ${itemText})`
  }
  
  if (props.external) {
    label += ` - ${t('common.accessibility.opensInNewWindow')}`
  }
  
  if (props.disabled) {
    label += ` - ${t('common.accessibility.disabled')}`
  }
  
  if (isActive.value) {
    label += ` - ${t('common.accessibility.currentPage')}`
  }
  
  return label
})

const priorityClasses = computed(() => {
  if (props.disabled) return ''
  
  switch (props.priority) {
    case 'urgent':
      return 'ring-2 ring-red-200 bg-red-50 hover:bg-red-100 animate-pulse'
    case 'high':
      return 'ring-1 ring-blue-200 bg-blue-25 hover:bg-blue-50'
    case 'medium':
    case 'low':
    default:
      return ''
  }
})

const disabledClasses = computed(() => {
  return props.disabled 
    ? 'opacity-50 cursor-not-allowed pointer-events-none' 
    : 'cursor-pointer'
})

// Methods
const handleClick = (event: Event) => {
  if (props.disabled) {
    event.preventDefault()
    return
  }
  
  if (props.external) {
    event.preventDefault()
    if (typeof props.to === 'string') {
      window.open(props.to, '_blank', 'noopener,noreferrer')
    }
  }
  
  emit('click')
  emit('navigate', props.to)
  
  if (props.onClick) {
    props.onClick()
  }
}
</script>

<style scoped>
.navigation-item {
  /* Ensure consistent spacing and alignment */
  min-height: 36px;
}

/* Enhanced focus styles for accessibility */
.navigation-item:focus {
  @apply outline-none ring-2 ring-blue-500 ring-offset-2;
}

/* Smooth transitions for all states */
.navigation-item * {
  transition: color 0.2s ease, background-color 0.2s ease, opacity 0.2s ease;
}

/* Priority-based animations */
@keyframes urgent-pulse {
  0%, 100% {
    opacity: 1;
    transform: scale(1);
  }
  50% {
    opacity: 0.9;
    transform: scale(1.02);
  }
}

.animate-pulse {
  animation: urgent-pulse 2s ease-in-out infinite;
}

/* Loading spinner */
@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

.animate-spin {
  animation: spin 1s linear infinite;
}

/* Hover enhancements for keyboard shortcut visibility */
.navigation-item:hover .hidden {
  display: inline-flex !important;
}

/* Mobile-specific adjustments */
@media (max-width: 640px) {
  .navigation-item {
    min-height: 44px; /* Larger touch targets on mobile */
  }
  
  /* Hide keyboard shortcuts on mobile */
  kbd {
    display: none !important;
  }
}
</style>