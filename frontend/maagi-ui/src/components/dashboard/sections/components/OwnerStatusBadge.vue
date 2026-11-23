<template>
  <span :class="badgeClasses">
    {{ displayText }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import type { OwnerStatus } from '@/types/owner'

interface Props {
  status: OwnerStatus
  size?: 'sm' | 'md' | 'lg'
}

const props = withDefaults(defineProps<Props>(), {
  size: 'md'
})

const { t } = useRoleAwareI18n()

const displayText = computed(() => {
  switch (props.status) {
    case 'active':
      return t('common.status.active')
    case 'inactive':
      return t('common.status.inactive')
    case 'suspended':
      return t('common.status.suspended')
    default:
      return props.status
  }
})

const badgeClasses = computed(() => {
  const baseClasses = 'inline-flex items-center rounded-full font-medium'
  
  // Size classes
  const sizeClasses = {
    sm: 'px-2 py-0.5 text-xs',
    md: 'px-2.5 py-1 text-xs',
    lg: 'px-3 py-1.5 text-sm'
  }[props.size]

  // Color classes based on status
  const colorClasses = {
    active: 'bg-green-100 text-green-800',
    inactive: 'bg-gray-100 text-gray-800',
    suspended: 'bg-red-100 text-red-800'
  }[props.status]

  return `${baseClasses} ${sizeClasses} ${colorClasses}`
})
</script>