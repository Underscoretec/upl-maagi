<template>
  <span
    :class="badgeClasses"
    :title="stageDescription"
    :aria-label="stageDescription"
  >
    <component
      :is="stageIcon"
      class="badge-icon"
      :class="iconClasses"
      :aria-hidden="true"
    />
    <span class="badge-text">{{ stageLabel }}</span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import {
  ClipboardDocumentListIcon,
  UserPlusIcon,
  UserGroupIcon,
  UserMinusIcon
} from '@heroicons/vue/24/outline'

interface Props {
  stage: 'screening' | 'onboarding' | 'active' | 'offboarding'
  size?: 'xs' | 'sm' | 'md' | 'lg'
  showIcon?: boolean
  showText?: boolean
  variant?: 'default' | 'compact' | 'minimal'
}

const props = withDefaults(defineProps<Props>(), {
  size: 'sm',
  showIcon: true,
  showText: true,
  variant: 'default'
})

const { t } = useRoleAwareI18n()

const stageConfig = computed(() => {
  const configs = {
    screening: {
      icon: ClipboardDocumentListIcon,
      labelKey: 'renters.lifecycle.screening',
      descriptionKey: 'renters.lifecycle.screeningDescription',
      color: 'yellow',
      bgColor: 'bg-yellow-100',
      textColor: 'text-yellow-800',
      borderColor: 'border-yellow-200'
    },
    onboarding: {
      icon: UserPlusIcon,
      labelKey: 'renters.lifecycle.onboarding',
      descriptionKey: 'renters.lifecycle.onboardingDescription',
      color: 'blue',
      bgColor: 'bg-blue-100',
      textColor: 'text-blue-800',
      borderColor: 'border-blue-200'
    },
    active: {
      icon: UserGroupIcon,
      labelKey: 'renters.lifecycle.active',
      descriptionKey: 'renters.lifecycle.activeDescription',
      color: 'green',
      bgColor: 'bg-green-100',
      textColor: 'text-green-800',
      borderColor: 'border-green-200'
    },
    offboarding: {
      icon: UserMinusIcon,
      labelKey: 'renters.lifecycle.offboarding',
      descriptionKey: 'renters.lifecycle.offboardingDescription',
      color: 'gray',
      bgColor: 'bg-gray-100',
      textColor: 'text-gray-800',
      borderColor: 'border-gray-200'
    }
  }
  return configs[props.stage]
})

const stageIcon = computed(() => stageConfig.value.icon)
const stageLabel = computed(() => t(stageConfig.value.labelKey))
const stageDescription = computed(() => t(stageConfig.value.descriptionKey))

const badgeClasses = computed(() => {
  const config = stageConfig.value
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

const iconClasses = computed(() => {
  const sizeClasses = {
    xs: 'h-3 w-3',
    sm: 'h-3.5 w-3.5',
    md: 'h-4 w-4',
    lg: 'h-5 w-5'
  }

  const spacing = props.showText && props.showIcon ? {
    xs: 'mr-1',
    sm: 'mr-1',
    md: 'mr-1.5',
    lg: 'mr-2'
  } : {}

  return [
    sizeClasses[props.size],
    spacing[props.size] || ''
  ]
})
</script>

<style scoped>
.badge-icon {
  flex-shrink: 0;
}

.badge-text {
  white-space: nowrap;
}

/* High contrast mode support */
@media (prefers-contrast: high) {
  .inline-flex {
    border-width: 2px;
  }
}

/* Reduced motion support */
@media (prefers-reduced-motion: reduce) {
  .transition-colors {
    transition: none;
  }
}
</style>