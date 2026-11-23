<template>
  <span
    v-if="shouldShow"
    class="inline-flex items-center justify-center text-xs font-semibold rounded-full transition-all duration-200"
    :class="[
      sizeClasses,
      colorClasses,
      priorityClasses,
      pulsingClasses
    ]"
    :aria-label="ariaLabel"
    :aria-live="priority === 'urgent' ? 'assertive' : 'polite'"
    role="status"
  >
    {{ displayContent }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

interface Props {
  content?: string | number | null
  color?: 'red' | 'yellow' | 'blue' | 'green' | 'purple' | 'orange' | 'gray'
  priority?: 'urgent' | 'high' | 'medium' | 'low'
  size?: 'sm' | 'md' | 'lg'
  pulsing?: boolean
  maxCount?: number
}

const props = withDefaults(defineProps<Props>(), {
  content: null,
  color: 'blue',
  priority: 'medium',
  size: 'sm',
  pulsing: false,
  maxCount: 99
})

const { t } = useI18n()

// Computed properties
const shouldShow = computed(() => {
  if (props.content === null || props.content === undefined) return false
  if (typeof props.content === 'number' && props.content <= 0) return false
  if (typeof props.content === 'string' && props.content.trim() === '') return false
  return true
})

const displayContent = computed(() => {
  if (typeof props.content === 'number') {
    return props.content > props.maxCount ? `${props.maxCount}+` : props.content.toString()
  }
  return props.content
})

const sizeClasses = computed(() => {
  switch (props.size) {
    case 'sm':
      return 'h-4 w-4 min-w-[16px] text-[10px]'
    case 'md':
      return 'h-5 w-5 min-w-[20px] text-xs'
    case 'lg':
      return 'h-6 w-6 min-w-[24px] text-sm'
    default:
      return 'h-4 w-4 min-w-[16px] text-[10px]'
  }
})

const colorClasses = computed(() => {
  switch (props.color) {
    case 'red':
      return 'bg-red-100 text-red-800 ring-red-600/20'
    case 'yellow':
      return 'bg-yellow-100 text-yellow-800 ring-yellow-600/20'
    case 'blue':
      return 'bg-blue-100 text-blue-800 ring-blue-600/20'
    case 'green':
      return 'bg-green-100 text-green-800 ring-green-600/20'
    case 'purple':
      return 'bg-purple-100 text-purple-800 ring-purple-600/20'
    case 'orange':
      return 'bg-orange-100 text-orange-800 ring-orange-600/20'
    case 'gray':
      return 'bg-gray-100 text-gray-800 ring-gray-600/20'
    default:
      return 'bg-blue-100 text-blue-800 ring-blue-600/20'
  }
})

const priorityClasses = computed(() => {
  switch (props.priority) {
    case 'urgent':
      return 'ring-2 ring-red-500 ring-offset-1'
    case 'high':
      return 'ring-1 ring-blue-400'
    case 'medium':
    case 'low':
    default:
      return ''
  }
})

const pulsingClasses = computed(() => {
  if (props.pulsing || props.priority === 'urgent') {
    return 'animate-pulse'
  }
  return ''
})

const ariaLabel = computed(() => {
  let label = ''
  
  if (typeof props.content === 'number') {
    const count = props.content > props.maxCount ? `${props.maxCount}+` : props.content
    const itemText = props.content === 1 ? t('common.accessibility.item') : t('common.accessibility.items')
    label = `${count} ${itemText}`
  } else {
    label = props.content as string
  }
  
  // Add priority context for screen readers
  if (props.priority === 'urgent') {
    label += ` - ${t('common.accessibility.urgentAttentionRequired')}`
  } else if (props.priority === 'high') {
    label += ` - ${t('common.accessibility.highPriority')}`
  }
  
  return label
})
</script>

<style scoped>
/* Custom pulse animation for urgent badges */
@keyframes urgent-pulse {
  0%, 100% {
    opacity: 1;
    transform: scale(1);
  }
  50% {
    opacity: 0.8;
    transform: scale(1.05);
  }
}

.animate-pulse {
  animation: urgent-pulse 1.5s ease-in-out infinite;
}
</style>