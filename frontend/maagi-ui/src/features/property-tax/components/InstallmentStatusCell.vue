<template>
  <div class="flex flex-col items-center">
    <!-- Status Badge -->
    <span
      :class="statusClasses"
      class="inline-flex items-center justify-center px-2 py-0.5 rounded text-xs font-medium min-w-[60px]"
    >
      <component :is="statusIcon" class="h-3 w-3 mr-1" v-if="statusIcon" />
      {{ statusLabel }}
    </span>

    <!-- Amount (if applicable) -->
    <span v-if="showAmount" class="text-xs text-gray-500 mt-1">
      {{ formattedAmount }}
    </span>

    <!-- Penalty indicator -->
    <span v-if="hasPenalty" class="text-xs text-red-600 mt-0.5">
      +{{ formatMoney(penaltyAmount) }}*
    </span>

    <!-- Legal indicator -->
    <ScaleIcon v-if="hasLegalProceeding" class="h-4 w-4 text-amber-600 mt-1" :title="t('propertyTax.status.legal')" />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatMoney } from '@/utils/currency'
import {
  CheckIcon,
  ClockIcon,
  ExclamationTriangleIcon,
  ScaleIcon
} from '@heroicons/vue/24/outline'

interface TaxInstallment {
  id?: string
  quarter?: number
  due_date?: string
  amount?: { amount: number; currency: string }
  paid_amount?: { amount: number; currency: string }
  penalty_amount?: { amount: number; currency: string }
  status?: string
  has_legal_proceeding?: boolean
}

const props = defineProps<{
  installment?: TaxInstallment | null
  quarter: number
  quarterlyAmount?: number | { amount: number; currency: string }
}>()

const { t } = useI18n()

// Quarter due dates
const quarterDueDates: Record<number, { month: number; day: number }> = {
  1: { month: 2, day: 15 },  // March 15 (month is 0-indexed)
  2: { month: 5, day: 15 },  // June 15
  3: { month: 8, day: 15 },  // September 15
  4: { month: 11, day: 15 } // December 15
}

// Computed
const status = computed(() => {
  if (!props.installment) {
    return getStatusFromDueDate()
  }

  // If installment has explicit status, use it
  if (props.installment.status) {
    return props.installment.status
  }

  // Calculate status from amounts
  const paidAmount = props.installment.paid_amount?.amount || 0
  const targetAmount = props.installment.amount?.amount || 0
  const dueDate = props.installment.due_date ? new Date(props.installment.due_date) : getQuarterDueDate()
  const now = new Date()

  if (paidAmount >= targetAmount && targetAmount > 0) {
    return 'paid'
  }

  if (dueDate < now) {
    return paidAmount > 0 ? 'partial_overdue' : 'overdue'
  }

  if (paidAmount > 0) {
    return 'partial'
  }

  // Check if upcoming (within 30 days)
  const daysUntilDue = Math.ceil((dueDate.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))
  if (daysUntilDue <= 30) {
    return 'due'
  }

  return 'future'
})

function getStatusFromDueDate(): string {
  const now = new Date()
  const currentYear = now.getFullYear()
  const dueDate = getQuarterDueDate(currentYear)

  if (dueDate < now) {
    return 'overdue'
  }

  const daysUntilDue = Math.ceil((dueDate.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))
  if (daysUntilDue <= 30) {
    return 'due'
  }

  return 'future'
}

function getQuarterDueDate(year?: number): Date {
  const y = year || new Date().getFullYear()
  const { month, day } = quarterDueDates[props.quarter]
  return new Date(y, month, day)
}

const statusClasses = computed(() => {
  const baseClasses = {
    paid: 'bg-green-100 text-green-800',
    partial: 'bg-blue-100 text-blue-800',
    partial_overdue: 'bg-orange-100 text-orange-800',
    due: 'bg-yellow-100 text-yellow-800',
    overdue: 'bg-red-100 text-red-800',
    arrears: 'bg-orange-100 text-orange-800',
    future: 'bg-gray-100 text-gray-500'
  }
  return baseClasses[status.value as keyof typeof baseClasses] || baseClasses.future
})

const statusIcon = computed(() => {
  const icons: Record<string, any> = {
    paid: CheckIcon,
    partial: ClockIcon,
    partial_overdue: ExclamationTriangleIcon,
    due: ClockIcon,
    overdue: ExclamationTriangleIcon,
    arrears: ExclamationTriangleIcon,
    future: null
  }
  return icons[status.value] || null
})

const statusLabel = computed(() => {
  const labels: Record<string, string> = {
    paid: t('propertyTax.installmentStatus.paid'),
    partial: t('propertyTax.installmentStatus.partial'),
    partial_overdue: t('propertyTax.installmentStatus.late'),
    due: t('propertyTax.installmentStatus.due'),
    overdue: t('propertyTax.installmentStatus.late'),
    arrears: t('propertyTax.installmentStatus.arrears'),
    future: t('propertyTax.installmentStatus.future')
  }
  return labels[status.value] || '-'
})

const showAmount = computed(() => {
  return status.value !== 'future' && (props.installment?.paid_amount?.amount || props.quarterlyAmount)
})

const formattedAmount = computed(() => {
  if (status.value === 'paid') {
    const amount = props.installment?.amount?.amount || getQuarterlyAmount()
    return formatMoney(amount)
  }

  if (props.installment?.paid_amount?.amount) {
    return formatMoney(props.installment.paid_amount.amount)
  }

  if (status.value === 'due' || status.value === 'overdue') {
    return formatMoney(getQuarterlyAmount())
  }

  return ''
})

const hasPenalty = computed(() => {
  return (props.installment?.penalty_amount?.amount || 0) > 0
})

const penaltyAmount = computed(() => {
  return props.installment?.penalty_amount?.amount || 0
})

const hasLegalProceeding = computed(() => {
  return props.installment?.has_legal_proceeding || false
})

function getQuarterlyAmount(): number {
  if (!props.quarterlyAmount) return 0
  if (typeof props.quarterlyAmount === 'object') {
    return props.quarterlyAmount.amount
  }
  // XOF (CFA Franc) doesn't use cents - amounts are stored as whole numbers
  return props.quarterlyAmount
}

// formatMoney imported from @/utils/currency
</script>
