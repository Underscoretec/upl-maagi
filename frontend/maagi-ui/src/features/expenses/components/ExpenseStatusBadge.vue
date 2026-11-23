<template>
  <span
    :class="['inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-medium', colorClass]"
    :aria-label="ariaLabel"
    role="status"
  >
    <component :is="icon" class="h-3 w-3 shrink-0" aria-hidden="true" />
    {{ label }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  PencilIcon,
  ClockIcon,
  CheckCircleIcon,
  XCircleIcon,
  CurrencyDollarIcon,
  NoSymbolIcon,
} from '@heroicons/vue/24/outline'
import type { ExpenseStatus } from '../types/expense'

const props = defineProps<{
  status: ExpenseStatus
}>()

const { t } = useI18n()

const config = computed(() => {
  switch (props.status) {
    case 'draft':
      return { color: 'bg-gray-100 text-gray-700', icon: PencilIcon }
    case 'pending_approval':
      return { color: 'bg-amber-100 text-amber-800', icon: ClockIcon }
    case 'approved':
      return { color: 'bg-green-100 text-green-800', icon: CheckCircleIcon }
    case 'rejected':
      return { color: 'bg-red-100 text-red-800', icon: XCircleIcon }
    case 'paid':
      return { color: 'bg-blue-100 text-blue-800', icon: CurrencyDollarIcon }
    case 'voided':
      return { color: 'bg-gray-200 text-gray-500', icon: NoSymbolIcon }
    default:
      return { color: 'bg-gray-100 text-gray-600', icon: PencilIcon }
  }
})

const colorClass = computed(() => config.value.color)
const icon = computed(() => config.value.icon)
const label = computed(() => t(`expenses.status.${props.status}`))
const ariaLabel = computed(() => t('expenses.statusAriaLabel', { status: label.value }))
</script>
