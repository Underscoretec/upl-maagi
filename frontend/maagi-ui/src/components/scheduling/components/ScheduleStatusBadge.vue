<template>
  <span
    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
    :class="statusClasses"
  >
    <svg
      v-if="showWarningIcon"
      class="w-3 h-3 mr-1"
      fill="currentColor"
      viewBox="0 0 20 20"
    >
      <path
        fill-rule="evenodd"
        d="M8.257 3.099c.765-1.36 2.722-1.36 3.486 0l5.58 9.92c.75 1.334-.213 2.98-1.742 2.98H4.42c-1.53 0-2.493-1.646-1.743-2.98l5.58-9.92zM11 13a1 1 0 11-2 0 1 1 0 012 0zm-1-8a1 1 0 00-1 1v3a1 1 0 002 0V6a1 1 0 00-1-1z"
        clip-rule="evenodd"
      />
    </svg>
    {{ statusLabel }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { ScheduleStatus } from '@/types/scheduling/schedule.types'

interface Props {
  status: ScheduleStatus
  consecutiveFailures?: number
}

const props = withDefaults(defineProps<Props>(), {
  consecutiveFailures: 0,
})

const showWarningIcon = computed(() => {
  return props.consecutiveFailures > 0
})

const statusLabel = computed(() => {
  if (props.consecutiveFailures > 0) {
    return `${capitalize(props.status)} (${props.consecutiveFailures} failures)`
  }
  return capitalize(props.status)
})

const statusClasses = computed(() => {
  // Show warning state if there are failures, even if status is active
  if (props.consecutiveFailures > 0) {
    return 'bg-red-100 text-red-800'
  }

  switch (props.status) {
    case 'active':
      return 'bg-green-100 text-green-800'
    case 'paused':
      return 'bg-yellow-100 text-yellow-800'
    case 'completed':
      return 'bg-blue-100 text-blue-800'
    case 'cancelled':
      return 'bg-gray-100 text-gray-800'
    default:
      return 'bg-gray-100 text-gray-800'
  }
})

function capitalize(str: string): string {
  return str.charAt(0).toUpperCase() + str.slice(1)
}
</script>
