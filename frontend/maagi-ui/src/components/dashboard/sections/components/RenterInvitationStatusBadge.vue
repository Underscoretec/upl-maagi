<template>
  <span
    :class="badgeClasses"
    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
  >
    <component
      v-if="showIcon"
      :is="icon"
      class="w-3.5 h-3.5 mr-1"
      aria-hidden="true"
    />
    {{ label }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import {
  EnvelopeIcon,
  CheckCircleIcon,
  XCircleIcon,
  ClockIcon,
  MinusCircleIcon
} from '@heroicons/vue/24/outline'
import type { InvitationStatus } from '@/types/renter'

interface Props {
  status: InvitationStatus
  showIcon?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  showIcon: true
})

const { t } = useRoleAwareI18n()

// Compute badge styling and content
const badgeClasses = computed(() => {
  switch (props.status) {
    case 'pending':
      return 'bg-yellow-100 text-yellow-800 border border-yellow-200'
    case 'accepted':
      return 'bg-green-100 text-green-800 border border-green-200'
    case 'expired':
      return 'bg-red-100 text-red-800 border border-red-200'
    case 'cancelled':
      return 'bg-gray-100 text-gray-800 border border-gray-200'
    case 'none':
    default:
      return 'bg-gray-100 text-gray-600 border border-gray-200'
  }
})

const icon = computed(() => {
  switch (props.status) {
    case 'pending':
      return ClockIcon
    case 'accepted':
      return CheckCircleIcon
    case 'expired':
      return XCircleIcon
    case 'cancelled':
      return MinusCircleIcon
    case 'none':
    default:
      return EnvelopeIcon
  }
})

const label = computed(() => {
  return t(`renter.invitationStatus.${props.status}`)
})
</script>

<style scoped>
/* Ensure consistent sizing across different states */
span {
  white-space: nowrap;
}

/* Improve readability in high contrast mode */
@media (prefers-contrast: high) {
  span {
    border-width: 2px;
  }
}
</style>
