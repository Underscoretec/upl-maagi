<template>
  <div class="bg-white rounded-lg border overflow-hidden mb-6">
    <!-- Card Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 px-5 py-4 border-b bg-gray-50">
      <div class="flex items-center gap-2">
        <div class="p-1.5 bg-primary-100 rounded-md">
          <ChartBarIcon class="h-5 w-5 text-primary-600" aria-hidden="true" />
        </div>
        <h2 class="text-base font-semibold text-gray-900">{{ t('leases.paymentSummary.title') }}</h2>
      </div>

      <!-- Period Selector -->
      <div class="flex flex-wrap items-center gap-2" role="group" :aria-label="t('leases.paymentSummary.period')">
        <span class="text-xs text-gray-500 font-medium">{{ t('leases.paymentSummary.period') }}:</span>
        <div class="flex items-center gap-1">
          <input
            v-model="localFrom"
            type="date"
            class="rounded border-gray-300 text-xs py-1 px-2 focus:ring-primary-500 focus:border-primary-500"
            :aria-label="t('leases.paymentSummary.period') + ' from'"
            @change="onPeriodChange"
          />
          <span class="text-gray-400 text-xs">—</span>
          <input
            v-model="localTo"
            type="date"
            class="rounded border-gray-300 text-xs py-1 px-2 focus:ring-primary-500 focus:border-primary-500"
            :aria-label="t('leases.paymentSummary.period') + ' to'"
            @change="onPeriodChange"
          />
        </div>
      </div>
    </div>

    <!-- Loading skeleton -->
    <div v-if="isLoading" class="p-5 space-y-4 animate-pulse" aria-busy="true" :aria-label="t('common.loading')">
      <div class="h-8 bg-gray-200 rounded w-40"></div>
      <div class="grid grid-cols-3 gap-3">
        <div class="h-16 bg-gray-100 rounded"></div>
        <div class="h-16 bg-gray-100 rounded"></div>
        <div class="h-16 bg-gray-100 rounded"></div>
      </div>
      <div class="h-4 bg-gray-200 rounded w-full"></div>
    </div>

    <!-- Error state -->
    <div v-else-if="fetchError" class="p-5 flex items-center gap-3 text-sm text-red-600">
      <ExclamationTriangleIcon class="h-5 w-5 flex-shrink-0" aria-hidden="true" />
      <span>{{ fetchError }}</span>
      <button
        class="ml-auto text-xs underline hover:no-underline focus:outline-none"
        @click="fetchSummary"
      >{{ t('common.retry') }}</button>
    </div>

    <!-- Summary content -->
    <div v-else-if="summary" class="p-5 space-y-5">
      <!-- Outstanding amount + sub-items -->
      <div class="flex flex-col sm:flex-row sm:items-start gap-5">
        <!-- Total Outstanding block -->
        <div class="flex-1">
          <p class="text-xs font-medium text-gray-500 uppercase tracking-wide mb-1">
            {{ t('leases.paymentSummary.totalOutstanding') }}
          </p>
          <p
            class="text-3xl font-bold"
            :class="outstandingColorClass"
          >
            {{ formatMoney(summary.total_outstanding, summary.currency) }}
          </p>
          <p class="mt-1 text-xs" :class="outstandingColorClass">
            {{ outstandingLabel }}
          </p>
        </div>

        <!-- Sub-items: Arrears / Current / Penalties -->
        <div class="flex flex-col sm:items-end gap-1.5 text-sm min-w-max">
          <div class="flex items-center justify-between sm:justify-end gap-3">
            <span class="text-gray-500">{{ t('leases.paymentSummary.arrears') }}</span>
            <span class="font-medium text-red-600">
              {{ formatMoney(summary.total_arrears, summary.currency) }}
            </span>
          </div>
          <div v-if="summary.breakdown" class="flex items-center justify-between sm:justify-end gap-3">
            <span class="text-gray-500">{{ t('leases.paymentSummary.currentMonth') }}</span>
            <span class="font-medium text-gray-800">
              {{ formatMoney(summary.breakdown.total_monthly, summary.currency) }}
            </span>
          </div>
          <div class="flex items-center justify-between sm:justify-end gap-3">
            <span class="text-gray-500">{{ t('leases.paymentSummary.penalties') }}</span>
            <span class="font-medium" :class="summary.total_penalties > 0 ? 'text-orange-600' : 'text-gray-400'">
              {{ formatMoney(summary.total_penalties, summary.currency) }}
            </span>
          </div>
        </div>
      </div>

      <!-- Collection rate progress bar -->
      <div>
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-xs font-medium text-gray-600">{{ t('leases.paymentSummary.collectionRate') }}</span>
          <span class="text-xs font-bold" :class="collectionRateColorClass">
            {{ summary.collection_rate.toFixed(1) }}%
          </span>
        </div>
        <div
          class="w-full bg-gray-200 rounded-full h-2"
          role="progressbar"
          :aria-valuenow="summary.collection_rate"
          aria-valuemin="0"
          aria-valuemax="100"
          :aria-label="t('leases.paymentSummary.collectionRate')"
        >
          <div
            class="h-2 rounded-full transition-all duration-500"
            :class="collectionRateBarClass"
            :style="{ width: `${Math.min(summary.collection_rate, 100)}%` }"
          ></div>
        </div>
        <div class="flex justify-between text-xs text-gray-400 mt-0.5">
          <span>0%</span>
          <span>100%</span>
        </div>
      </div>

      <!-- Stats row -->
      <div class="grid grid-cols-3 gap-3">
        <div class="rounded-lg bg-gray-50 border p-3 text-center">
          <p class="text-lg font-bold text-gray-900">
            {{ summary.payments_received }}<span class="text-gray-400 font-normal text-sm"> / {{ summary.payments_expected }}</span>
          </p>
          <p class="text-xs text-gray-500 mt-0.5">{{ t('leases.paymentSummary.paymentsReceived') }}</p>
        </div>
        <div class="rounded-lg bg-gray-50 border p-3 text-center">
          <p class="text-lg font-bold" :class="summary.payments_overdue > 0 ? 'text-red-600' : 'text-gray-900'">
            {{ summary.payments_overdue }}
          </p>
          <p class="text-xs text-gray-500 mt-0.5">{{ t('leases.paymentSummary.paymentsOverdue') }}</p>
        </div>
        <div class="rounded-lg bg-gray-50 border p-3 text-center">
          <p class="text-lg font-bold text-green-600">
            {{ formatMoney(summary.total_paid, summary.currency) }}
          </p>
          <p class="text-xs text-gray-500 mt-0.5">{{ t('leases.paymentSummary.collected') }}</p>
        </div>
      </div>

      <!-- Monthly breakdown (collapsible) -->
      <div v-if="summary.breakdown" class="border rounded-lg overflow-hidden">
        <button
          class="w-full flex items-center justify-between px-4 py-3 text-sm font-medium text-gray-700 bg-gray-50 hover:bg-gray-100 focus:outline-none focus:ring-2 focus:ring-inset focus:ring-primary-500"
          :aria-expanded="showBreakdown"
          aria-controls="payment-summary-breakdown"
          @click="showBreakdown = !showBreakdown"
        >
          <span>{{ t('leases.paymentSummary.monthlyTotal') }}: {{ formatMoney(summary.breakdown.total_monthly, summary.currency) }}</span>
          <ChevronDownIcon
            class="h-4 w-4 text-gray-400 transition-transform duration-200"
            :class="showBreakdown ? 'rotate-180' : ''"
            aria-hidden="true"
          />
        </button>
        <div
          v-show="showBreakdown"
          id="payment-summary-breakdown"
          class="divide-y divide-gray-100"
        >
          <div class="flex justify-between items-center px-4 py-2.5 text-sm">
            <span class="text-gray-600">{{ t('leases.paymentSummary.baseRent') }}</span>
            <span class="font-medium text-gray-900">{{ formatMoney(summary.breakdown.base_rent, summary.currency) }}</span>
          </div>
          <div class="flex justify-between items-center px-4 py-2.5 text-sm">
            <span class="text-gray-600">{{ t('leases.paymentSummary.recurringCharges') }}</span>
            <span class="font-medium text-gray-900">{{ formatMoney(summary.breakdown.recurring_charges, summary.currency) }}</span>
          </div>
          <!-- Individual charges if present -->
          <template v-if="summary.breakdown.charges && summary.breakdown.charges.length > 0">
            <div
              v-for="charge in summary.breakdown.charges"
              :key="charge.name"
              class="flex justify-between items-center px-6 py-2 text-xs text-gray-500"
            >
              <span class="flex items-center gap-1">
                <span class="w-1 h-1 bg-gray-300 rounded-full inline-block" aria-hidden="true"></span>
                {{ charge.name }}
              </span>
              <span>{{ formatMoney(charge.amount, summary.currency) }}</span>
            </div>
          </template>
        </div>
      </div>
    </div>

    <!-- Empty state (no data yet but no error) -->
    <div v-else class="p-5 text-center text-sm text-gray-400">
      <ChartBarIcon class="h-8 w-8 mx-auto mb-2 text-gray-300" aria-hidden="true" />
      <p>{{ t('common.noData') }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ChartBarIcon,
  ChevronDownIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { leaseApi } from '@/services/leaseApi'
import { formatMoney } from '@/utils/currency'
import type { LeasePaymentSummary } from '@/types/lease'

// ── Props ──────────────────────────────────────────────────────────────────
const props = defineProps<{
  leaseId: string
  /** Lease start date (YYYY-MM-DD) used as default period start */
  leaseStartDate?: string
  /** Lease end date   (YYYY-MM-DD) used as default period end */
  leaseEndDate?: string
}>()

// ── i18n ──────────────────────────────────────────────────────────────────
const { t } = useI18n()

// ── State ─────────────────────────────────────────────────────────────────
const summary = ref<LeasePaymentSummary | null>(null)
const isLoading = ref(false)
const fetchError = ref<string | null>(null)
const showBreakdown = ref(false)

// Period defaults: full lease period if provided, otherwise current year
function defaultFrom(): string {
  if (props.leaseStartDate) return props.leaseStartDate.slice(0, 10)
  return `${new Date().getFullYear()}-01-01`
}

function defaultTo(): string {
  if (props.leaseEndDate) return props.leaseEndDate.slice(0, 10)
  return `${new Date().getFullYear()}-12-31`
}

const localFrom = ref(defaultFrom())
const localTo = ref(defaultTo())

// ── Fetch ──────────────────────────────────────────────────────────────────
async function fetchSummary() {
  if (!props.leaseId) return
  isLoading.value = true
  fetchError.value = null
  try {
    summary.value = await leaseApi.getLeasePaymentSummary(props.leaseId, localFrom.value, localTo.value)
  } catch (err: any) {
    fetchError.value = err?.response?.data?.message || err?.message || t('leases.errors.fetchOneFailed')
    summary.value = null
  } finally {
    isLoading.value = false
  }
}

function onPeriodChange() {
  if (localFrom.value && localTo.value && localFrom.value <= localTo.value) {
    fetchSummary()
  }
}

// Re-fetch when leaseId changes (e.g. navigating between leases)
watch(() => props.leaseId, (id) => {
  if (id) {
    localFrom.value = defaultFrom()
    localTo.value = defaultTo()
    fetchSummary()
  }
})

onMounted(() => {
  fetchSummary()
})

// ── Computed display helpers ───────────────────────────────────────────────

/**
 * Two months of rent is the threshold to go from yellow to red.
 * We compare total_outstanding against twice the monthly total.
 */
const outstandingColorClass = computed(() => {
  if (!summary.value) return 'text-gray-900'
  const outstanding = summary.value.total_outstanding
  if (outstanding <= 0) return 'text-green-600'
  const monthlyTotal = summary.value.breakdown?.total_monthly ?? 0
  if (monthlyTotal > 0 && outstanding >= monthlyTotal * 2) return 'text-red-600'
  return 'text-yellow-600'
})

const outstandingLabel = computed(() => {
  if (!summary.value) return ''
  const outstanding = summary.value.total_outstanding
  if (outstanding <= 0) return t('leases.paymentSummary.allPaid')
  return `${summary.value.payments_overdue} ${t('leases.paymentSummary.paymentsOverdue').toLowerCase()}`
})

const collectionRateColorClass = computed(() => {
  if (!summary.value) return 'text-gray-600'
  const rate = summary.value.collection_rate
  if (rate >= 90) return 'text-green-600'
  if (rate >= 70) return 'text-yellow-600'
  return 'text-red-600'
})

const collectionRateBarClass = computed(() => {
  if (!summary.value) return 'bg-gray-400'
  const rate = summary.value.collection_rate
  if (rate >= 90) return 'bg-green-500'
  if (rate >= 70) return 'bg-yellow-400'
  return 'bg-red-500'
})
</script>
