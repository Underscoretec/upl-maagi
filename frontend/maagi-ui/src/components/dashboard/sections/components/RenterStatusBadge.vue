<template>
  <span
    :class="badgeClasses"
    :title="statusDescription"
    :aria-label="statusDescription"
  >
    <span
      v-if="showIcon"
      class="status-indicator"
      :class="indicatorClasses"
      :aria-hidden="true"
    />
    <span class="badge-text">{{ statusLabel }}</span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'

interface Props {
  status: 'pending' | 'approved' | 'active' | 'suspended' | 'terminated' | 'rejected'
  size?: 'xs' | 'sm' | 'md' | 'lg'
  showIcon?: boolean
  variant?: 'default' | 'compact' | 'minimal'
}

const props = withDefaults(defineProps<Props>(), {
  size: 'sm',
  showIcon: true,
  variant: 'default'
})

const { t } = useRoleAwareI18n()

const statusConfig = computed(() => {
  const configs = {
    pending: {
      labelKey: 'renters.status.pending',
      descriptionKey: 'renters.status.pendingDescription',
      color: 'yellow',
      bgColor: 'bg-yellow-100',
      textColor: 'text-yellow-800',
      borderColor: 'border-yellow-200',
      indicatorColor: 'bg-yellow-500'
    },
    approved: {
      labelKey: 'renters.status.approved',
      descriptionKey: 'renters.status.approvedDescription',
      color: 'green',
      bgColor: 'bg-green-100',
      textColor: 'text-green-800',
      borderColor: 'border-green-200',
      indicatorColor: 'bg-green-500'
    },
    active: {
      labelKey: 'renters.status.active',
      descriptionKey: 'renters.status.activeDescription',
      color: 'blue',
      bgColor: 'bg-blue-100',
      textColor: 'text-blue-800',
      borderColor: 'border-blue-200',
      indicatorColor: 'bg-blue-500'
    },
    suspended: {
      labelKey: 'renters.status.suspended',
      descriptionKey: 'renters.status.suspendedDescription',
      color: 'orange',
      bgColor: 'bg-orange-100',
      textColor: 'text-orange-800',
      borderColor: 'border-orange-200',
      indicatorColor: 'bg-orange-500'
    },
    terminated: {
      labelKey: 'renters.status.terminated',
      descriptionKey: 'renters.status.terminatedDescription',
      color: 'red',
      bgColor: 'bg-red-100',
      textColor: 'text-red-800',
      borderColor: 'border-red-200',
      indicatorColor: 'bg-red-500'
    },
    rejected: {
      labelKey: 'renters.status.rejected',
      descriptionKey: 'renters.status.rejectedDescription',
      color: 'gray',
      bgColor: 'bg-gray-100',
      textColor: 'text-gray-800',
      borderColor: 'border-gray-200',
      indicatorColor: 'bg-gray-500'
    }
  }
  return configs[props.status]
})

const statusLabel = computed(() => t(statusConfig.value.labelKey))
const statusDescription = computed(() => t(statusConfig.value.descriptionKey))

const badgeClasses = computed(() => {
  const config = statusConfig.value
  const baseClasses = [
    'inline-flex items-center font-medium rounded-full transition-colors'
  ]

  // Size classes
  const sizeClasses = {
    xs: 'px-2 py-0.5 text-xs',
    sm: 'px-2.5 py-0.5 text-xs',
    md: 'px-3 py-1 text-sm',
    lg: 'px-4 py-1 text-base'
  }

  // Variant classes
  const variantClasses = {
    default: [config.bgColor, config.textColor, 'border', config.borderColor],
    compact: [config.bgColor, config.textColor],
    minimal: [config.textColor, 'bg-transparent']
  }

  return [
    ...baseClasses,
    sizeClasses[props.size],
    ...variantClasses[props.variant]
  ]
})

const indicatorClasses = computed(() => {
  const config = statusConfig.value
  const baseClasses = ['rounded-full', config.indicatorColor]

  const sizeClasses = {
    xs: 'h-1.5 w-1.5 mr-1',
    sm: 'h-2 w-2 mr-1.5',
    md: 'h-2.5 w-2.5 mr-2',
    lg: 'h-3 w-3 mr-2'
  }

  return [
    ...baseClasses,
    sizeClasses[props.size]
  ]
})
</script>

<style scoped>
.status-indicator {
  flex-shrink: 0;
}

.badge-text {
  white-space: nowrap;
}

/* Pulse animation for active status */
.bg-blue-500 {
  animation: pulse 2s cubic-bezier(0.4, 0, 0.6, 1) infinite;
}

@keyframes pulse {
  0%, 100% {
    opacity: 1;
  }
  50% {
    opacity: .8;
  }
}

/* High contrast mode support */
@media (prefers-contrast: high) {
  .inline-flex {
    border-width: 2px;
  }
}

/* Reduced motion support */
@media (prefers-reduced-motion: reduce) {
  .transition-colors,
  .bg-blue-500 {
    animation: none;
    transition: none;
  }
}
</style>