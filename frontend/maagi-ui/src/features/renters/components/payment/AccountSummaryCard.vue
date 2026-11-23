<template>
  <div class="account-summary-card bg-white rounded-lg shadow border overflow-hidden">
    <!-- Card Header -->
    <div class="px-6 py-4 border-b border-gray-200">
      <h3 class="text-base font-semibold text-gray-900">{{ $t('renter.accountSummary.title') }}</h3>
    </div>

    <!-- Total Outstanding (main figure) -->
    <div
      class="px-6 py-5 flex items-center justify-between"
      :class="totalOutstandingBg"
    >
      <div>
        <p class="text-xs font-medium uppercase tracking-wide" :class="totalOutstandingLabelColor">
          {{ $t('renter.accountSummary.totalOutstanding') }}
        </p>
        <p class="mt-1 text-3xl font-bold" :class="totalOutstandingValueColor">
          {{ formatCurrency(accountSummary.total_outstanding, accountSummary.currency) }}
        </p>
        <p
          v-if="accountSummary.total_outstanding === 0"
          class="mt-1 text-sm text-green-700 flex items-center gap-1"
        >
          <CheckCircleIcon class="h-4 w-4" />
          {{ $t('renter.accountSummary.noOutstanding') }}
        </p>
      </div>
      <div
        class="p-3 rounded-full"
        :class="totalOutstandingIconBg"
        aria-hidden="true"
      >
        <component :is="statusIcon" class="h-7 w-7" :class="totalOutstandingIconColor" />
      </div>
    </div>

    <!-- Breakdown rows -->
    <dl class="divide-y divide-gray-100">
      <!-- Current Month Due / Paid -->
      <div class="px-6 py-4 grid grid-cols-1 sm:grid-cols-3 gap-y-2 sm:gap-y-0">
        <dt class="text-sm font-medium text-gray-600 self-center">
          {{ $t('renter.accountSummary.currentMonth') }}
        </dt>
        <dd class="text-sm text-gray-900 sm:col-span-2">
          <div class="flex flex-wrap gap-x-6 gap-y-1">
            <span>
              <span class="text-xs text-gray-500 mr-1">{{ $t('renter.accountSummary.due') }}:</span>
              <span class="font-medium">{{ formatCurrency(accountSummary.current_month_due, accountSummary.currency) }}</span>
            </span>
            <span>
              <span class="text-xs text-gray-500 mr-1">{{ $t('renter.accountSummary.paid') }}:</span>
              <span
                class="font-medium"
                :class="accountSummary.current_month_paid >= accountSummary.current_month_due ? 'text-green-700' : 'text-gray-900'"
              >
                {{ formatCurrency(accountSummary.current_month_paid, accountSummary.currency) }}
              </span>
            </span>
          </div>
        </dd>
      </div>

      <!-- Arrears -->
      <div
        v-if="accountSummary.arrears_count > 0"
        class="px-6 py-4 grid grid-cols-1 sm:grid-cols-3 gap-y-2 sm:gap-y-0"
      >
        <dt class="text-sm font-medium text-gray-600 self-start">
          {{ $t('renter.accountSummary.arrears') }}
        </dt>
        <dd class="text-sm sm:col-span-2">
          <div class="flex items-start justify-between gap-4">
            <div>
              <p class="font-semibold text-red-700">
                {{ formatCurrency(accountSummary.total_arrears, accountSummary.currency) }}
              </p>
              <p class="text-xs text-gray-500 mt-0.5">
                {{ $t('renter.accountSummary.arrearsCount', { count: accountSummary.arrears_count }) }}
              </p>
              <p
                v-if="accountSummary.oldest_arrears_date"
                class="text-xs text-gray-400 mt-0.5"
              >
                {{ $t('renter.accountSummary.oldestArrears', { date: formatDate(accountSummary.oldest_arrears_date) }) }}
              </p>
            </div>
            <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-red-100 text-red-800 whitespace-nowrap flex-shrink-0">
              {{ accountSummary.arrears_count }}x
            </span>
          </div>
        </dd>
      </div>

      <!-- Penalties -->
      <div
        v-if="accountSummary.penalties_count > 0"
        class="px-6 py-4 grid grid-cols-1 sm:grid-cols-3 gap-y-2 sm:gap-y-0"
      >
        <dt class="text-sm font-medium text-gray-600 self-start">
          {{ $t('renter.accountSummary.penalties') }}
        </dt>
        <dd class="text-sm sm:col-span-2">
          <div class="flex items-start justify-between gap-4">
            <div>
              <p class="font-semibold text-orange-700">
                {{ formatCurrency(accountSummary.total_penalties, accountSummary.currency) }}
              </p>
              <p class="text-xs text-gray-500 mt-0.5">
                {{ $t('renter.accountSummary.penaltiesCount', { count: accountSummary.penalties_count }) }}
              </p>
            </div>
            <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-orange-100 text-orange-800 whitespace-nowrap flex-shrink-0">
              {{ accountSummary.penalties_count }}x
            </span>
          </div>
        </dd>
      </div>
    </dl>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { CheckCircleIcon, ExclamationCircleIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import { formatCalendarDate } from '@/utils/date'
import type { AccountSummary } from '@/types/payments'

interface Props {
  accountSummary: AccountSummary
}

const props = defineProps<Props>()

// Severity: 0 = up to date (green), 1 = one month behind (yellow), 2+ = serious (red)
const severityLevel = computed(() => {
  if (props.accountSummary.total_outstanding === 0) return 0
  if (props.accountSummary.arrears_count <= 1 && props.accountSummary.total_outstanding <= props.accountSummary.current_month_due) return 1
  return 2
})

const statusIcon = computed(() => {
  if (severityLevel.value === 0) return CheckCircleIcon
  if (severityLevel.value === 1) return ExclamationTriangleIcon
  return ExclamationCircleIcon
})

const totalOutstandingBg = computed(() => {
  if (severityLevel.value === 0) return 'bg-green-50'
  if (severityLevel.value === 1) return 'bg-yellow-50'
  return 'bg-red-50'
})

const totalOutstandingLabelColor = computed(() => {
  if (severityLevel.value === 0) return 'text-green-600'
  if (severityLevel.value === 1) return 'text-yellow-700'
  return 'text-red-700'
})

const totalOutstandingValueColor = computed(() => {
  if (severityLevel.value === 0) return 'text-green-800'
  if (severityLevel.value === 1) return 'text-yellow-800'
  return 'text-red-800'
})

const totalOutstandingIconBg = computed(() => {
  if (severityLevel.value === 0) return 'bg-green-100'
  if (severityLevel.value === 1) return 'bg-yellow-100'
  return 'bg-red-100'
})

const totalOutstandingIconColor = computed(() => {
  if (severityLevel.value === 0) return 'text-green-600'
  if (severityLevel.value === 1) return 'text-yellow-600'
  return 'text-red-600'
})

const formatCurrency = (amount: number, currency: string) => {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

const formatDate = (dateString: string) => {
  if (!dateString) return ''
  return formatCalendarDate(dateString, { format: { month: 'short', day: 'numeric', year: 'numeric' } })
}
</script>
