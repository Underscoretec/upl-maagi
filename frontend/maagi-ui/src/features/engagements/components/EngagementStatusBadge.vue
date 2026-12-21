<template>
  <span
    :class="[
      'inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-medium',
      statusClasses
    ]"
  >
    <component
      v-if="showIcon"
      :is="statusIcon"
      class="h-3.5 w-3.5"
    />
    {{ statusLabel }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  DocumentTextIcon,
  CheckCircleIcon,
  PauseCircleIcon,
  XCircleIcon,
  ClockIcon
} from '@heroicons/vue/24/outline'
import type { EngagementStatus } from '@/types/engagement'
import { STATUS_STYLES } from '../engagementStatusStyles'

const props = withDefaults(defineProps<{
  status: EngagementStatus
  showIcon?: boolean
  size?: 'sm' | 'md' | 'lg'
}>(), {
  showIcon: true,
  size: 'md'
})

const { t } = useI18n()

const statusConfig: Record<EngagementStatus, {
  classes: string
  icon: typeof DocumentTextIcon
}> = {
  draft: {
    classes: 'bg-gray-100 text-gray-700',
    icon: DocumentTextIcon
  },
  scheduled: {
    classes: 'bg-blue-100 text-blue-800',
    icon: ClockIcon
  },
  active: {
    classes: 'bg-green-100 text-green-800',
    icon: CheckCircleIcon
  },
  paused: {
    classes: 'bg-yellow-100 text-yellow-800',
    icon: PauseCircleIcon
  },
  closed: {
    classes: 'bg-red-100 text-red-800',
    icon: XCircleIcon
  }
}

const statusClasses = computed(() => STATUS_STYLES[props.status]?.badge || 'bg-gray-100 text-gray-700')

const statusIcon = computed(() => {
  const config = statusConfig[props.status]
  return config?.icon || DocumentTextIcon
})

const statusLabel = computed(() => {
  return t(`engagements.status.${props.status}`)
})
</script>
