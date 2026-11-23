<template>
  <div class="monthly-payment-grid">
    <!-- Monthly Grid Header -->
    <div class="grid grid-cols-12 gap-1 mb-2">
      <div
        v-for="month in 12"
        :key="month"
        class="text-center text-xs font-medium text-gray-500"
      >
        {{ getMonthAbbrev(month) }}
      </div>
    </div>

    <!-- Monthly Payment Cells -->
    <div class="grid grid-cols-12 gap-1">
      <div
        v-for="month in 12"
        :key="month"
        :class="[
          'p-2 rounded text-center text-xs',
          getMonthClass(month)
        ]"
        :title="getMonthTooltip(month)"
      >
        <span v-if="getPaymentAmount(month) > 0">
          {{ formatAmount(getPaymentAmount(month)) }}
        </span>
        <span v-else class="text-gray-400">-</span>
      </div>
    </div>

    <!-- Quarterly Summary -->
    <div v-if="showQuarterlySummary" class="mt-4 grid grid-cols-4 gap-2">
      <div
        v-for="quarter in 4"
        :key="quarter"
        class="p-3 bg-gray-50 rounded-lg"
      >
        <div class="flex items-center justify-between mb-1">
          <span class="text-xs font-medium text-gray-700">Q{{ quarter }}</span>
          <InstallmentStatusBadge
            v-if="installments[quarter - 1]"
            :status="installments[quarter - 1].status"
            :show-icon="false"
          />
        </div>
        <div class="text-sm font-semibold text-gray-900">
          {{ formatAmount(getQuarterTotal(quarter)) }}
        </div>
        <div v-if="installments[quarter - 1]" class="text-xs text-gray-500">
          Due: {{ formatDate(installments[quarter - 1].dueDate) }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import InstallmentStatusBadge from './InstallmentStatusBadge.vue'
import { getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'

interface Payment {
  month: number
  amount: number
  paymentDate?: string
}

interface Installment {
  installmentNumber: number
  dueDate: string
  amount: { amount: number; currency: string }
  paidAmount: { amount: number; currency: string }
  status: 'pending' | 'paid' | 'partial' | 'overdue'
}

interface Props {
  payments?: Payment[]
  installments?: Installment[]
  currency?: string
  showQuarterlySummary?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  payments: () => [],
  installments: () => [],
  currency: getDefaultCurrency(),
  showQuarterlySummary: true
})

const { t, locale } = useI18n()

// Month abbreviations
const monthAbbreviations = {
  en: ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'],
  fr: ['Jan', 'Fév', 'Mar', 'Avr', 'Mai', 'Jun', 'Jul', 'Aoû', 'Sep', 'Oct', 'Nov', 'Déc']
}

function getMonthAbbrev(month: number): string {
  const lang = locale.value.startsWith('fr') ? 'fr' : 'en'
  return monthAbbreviations[lang][month - 1]
}

function getPaymentAmount(month: number): number {
  const payment = props.payments.find(p => p.month === month)
  return payment?.amount || 0
}

function getMonthClass(month: number): string {
  const amount = getPaymentAmount(month)
  const quarter = Math.ceil(month / 3)
  const installment = props.installments[quarter - 1]

  if (amount > 0) {
    return 'bg-green-100 text-green-800 border border-green-200'
  }

  if (installment) {
    const dueDate = new Date(installment.dueDate)
    const now = new Date()

    // Check if this month's quarter is overdue
    if (installment.status === 'overdue' || (dueDate < now && installment.status !== 'paid')) {
      return 'bg-red-50 text-red-700 border border-red-200'
    }
  }

  return 'bg-gray-50 text-gray-600 border border-gray-200'
}

function getMonthTooltip(month: number): string {
  const amount = getPaymentAmount(month)
  const payment = props.payments.find(p => p.month === month)

  if (amount > 0 && payment?.paymentDate) {
    return `Paid: ${formatAmount(amount)} on ${formatDate(payment.paymentDate)}`
  } else if (amount > 0) {
    return `Paid: ${formatAmount(amount)}`
  }

  return 'No payment recorded'
}

function getQuarterTotal(quarter: number): number {
  const startMonth = (quarter - 1) * 3 + 1
  const endMonth = quarter * 3
  let total = 0

  for (let month = startMonth; month <= endMonth; month++) {
    total += getPaymentAmount(month)
  }

  return total
}

function formatAmount(amount: number): string {
  if (amount === 0) return '-'

  return new Intl.NumberFormat(locale.value, {
    style: 'currency',
    currency: props.currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

function formatDate(dateString: string): string {
  const result = formatCalendarDate(dateString, { format: { month: 'short', day: 'numeric' } })
  return result === '-' ? '' : result
}
</script>

<style scoped>
.monthly-payment-grid {
  @apply w-full;
}
</style>
