<template>
  <span
    v-if="shouldShowBadge"
    :class="badgeClasses"
    :aria-label="badgeAriaLabel"
    :data-testid="`badge-${type}-${section}`"
  >
    {{ displayValue }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

interface Props {
  count?: number
  type: 'count' | 'status' | 'priority' | 'enhanced' | 'new' | 'urgent'
  section: string
  threshold?: number
  maxDisplay?: number
  animate?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  count: 0,
  threshold: 0,
  maxDisplay: 99,
  animate: true
})

const { t } = useI18n()

const shouldShowBadge = computed(() => {
  if (props.type === 'count') {
    return props.count >= props.threshold
  }
  return true
})

const displayValue = computed(() => {
  switch (props.type) {
    case 'count':
      return props.count > props.maxDisplay
        ? `${props.maxDisplay}+`
        : props.count.toString()
    case 'enhanced':
      return t('navigation.badges.enhanced')
    case 'new':
      return t('navigation.badges.new')
    case 'urgent':
      return t('navigation.badges.urgent')
    case 'status':
      return t(`navigation.badges.${props.section}Status`)
    case 'priority':
      return t(`navigation.badges.${props.section}Priority`)
    default:
      return ''
  }
})

const badgeClasses = computed(() => [
  'inline-flex items-center justify-center',
  'min-w-[1.5rem] h-6 px-1.5',
  'text-xs font-medium rounded-full',
  'transition-all duration-300 ease-in-out',
  props.animate && 'animate-pulse-subtle',
  // Color variants based on type
  {
    'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200': props.type === 'count',
    'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200': props.type === 'enhanced',
    'bg-orange-100 text-orange-800 dark:bg-orange-900 dark:text-orange-200': props.type === 'new',
    'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200': props.type === 'urgent',
    'bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200': props.type === 'priority',
    'bg-gray-100 text-gray-800 dark:bg-gray-900 dark:text-gray-200': props.type === 'status'
  }
])

const badgeAriaLabel = computed(() => {
  if (props.type === 'count') {
    return t('navigation.badges.pending', { count: props.count })
  }
  return t(`navigation.badges.${props.type}`)
})
</script>

<style scoped>
@keyframes pulse-subtle {
  0%, 100% {
    transform: scale(1);
  }
  50% {
    transform: scale(1.05);
  }
}

.animate-pulse-subtle {
  animation: pulse-subtle 2s ease-in-out infinite;
}
</style>