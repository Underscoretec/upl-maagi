<template>
  <span
    :class="[
      'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
      statusClasses
    ]"
  >
    <component
      v-if="showIcon"
      :is="statusIcon"
      class="w-3 h-3 mr-1"
    />
    {{ statusLabel }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  CheckCircleIcon,
  ClockIcon,
  ExclamationTriangleIcon,
  XCircleIcon
} from '@heroicons/vue/24/solid'

type InstallmentStatus = 'pending' | 'paid' | 'partial' | 'overdue'

interface Props {
  status: InstallmentStatus
  showIcon?: boolean
  size?: 'sm' | 'md' | 'lg'
}

const props = withDefaults(defineProps<Props>(), {
  showIcon: true,
  size: 'md'
})

const { t } = useI18n()

const statusClasses = computed(() => {
  const classes = {
    pending: 'bg-yellow-100 text-yellow-800',
    paid: 'bg-green-100 text-green-800',
    partial: 'bg-orange-100 text-orange-800',
    overdue: 'bg-red-100 text-red-800'
  }
  return classes[props.status] || 'bg-gray-100 text-gray-800'
})

const statusIcon = computed(() => {
  const icons = {
    pending: ClockIcon,
    paid: CheckCircleIcon,
    partial: ExclamationTriangleIcon,
    overdue: XCircleIcon
  }
  return icons[props.status] || ClockIcon
})

const statusLabel = computed(() => {
  // Try to get from i18n first, fallback to capitalized status
  try {
    return t(`propertyTax.installment.status.${props.status}`)
  } catch {
    return props.status.charAt(0).toUpperCase() + props.status.slice(1)
  }
})
</script>
