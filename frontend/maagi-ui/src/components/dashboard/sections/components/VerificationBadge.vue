<template>
  <span :class="badgeClasses">
    <component :is="iconComponent" v-if="iconComponent" :class="iconClasses" />
    {{ displayText }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import type { VerificationStatus } from '@/types/owner'
import {
  CheckCircleIcon,
  ClockIcon,
  XCircleIcon
} from '@heroicons/vue/20/solid'

interface Props {
  status: VerificationStatus
  size?: 'sm' | 'md' | 'lg'
  showIcon?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  size: 'md',
  showIcon: true
})

const { t } = useRoleAwareI18n()

const displayText = computed(() => {
  switch (props.status) {
    case 'verified':
      return t('common.verification.verified')
    case 'pending':
      return t('common.verification.pending')
    case 'rejected':
      return t('common.verification.rejected')
    default:
      return props.status
  }
})

const iconComponent = computed(() => {
  if (!props.showIcon) return null
  
  switch (props.status) {
    case 'verified':
      return CheckCircleIcon
    case 'pending':
      return ClockIcon
    case 'rejected':
      return XCircleIcon
    default:
      return null
  }
})

const iconClasses = computed(() => {
  const sizeClasses = {
    sm: 'h-3 w-3',
    md: 'h-4 w-4',
    lg: 'h-5 w-5'
  }[props.size]
  
  return `${sizeClasses} mr-1`
})

const badgeClasses = computed(() => {
  const baseClasses = 'inline-flex items-center rounded-full font-medium'
  
  // Size classes
  const sizeClasses = {
    sm: 'px-2 py-0.5 text-xs',
    md: 'px-2.5 py-1 text-xs',
    lg: 'px-3 py-1.5 text-sm'
  }[props.size]

  // Color classes based on verification status
  const colorClasses = {
    verified: 'bg-green-100 text-green-800',
    pending: 'bg-yellow-100 text-yellow-800',
    rejected: 'bg-red-100 text-red-800'
  }[props.status]

  return `${baseClasses} ${sizeClasses} ${colorClasses}`
})
</script>