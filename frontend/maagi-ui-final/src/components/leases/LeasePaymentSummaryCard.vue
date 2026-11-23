<script setup lang="ts">
/**
 * Agency-side payment performance card for the lease detail Payments tab.
 *
 * Ports the PoC's `LeasePaymentSummaryCard` (Part C-A of Serge's arrears plan).
 * Backed by GET /rental/leases/:id/payment-summary, which returns aggregated
 * arrears, penalties, outstanding, collection rate, and a monthly charges
 * breakdown over a date range.
 */
import { ref, computed, watch, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import {
  CircleDollarSign,
  AlertTriangle,
  ChevronDown,
  RotateCw,
  CheckCircle2,
  Clock3,
  Wallet,
  ShieldCheck,
} from 'lucide-vue-next'
import { leaseApi, type LeasePaymentSummary } from '@/services/leaseApi'
import DatePicker from '@/components/ui/DatePicker.vue'

const props = defineProps<{
  leaseId: string
  /** Lease start date (YYYY-MM-DD or RFC3339) — used as default period start. */
  leaseStartDate?: string
  /** Lease end date — used as default period end. */
  leaseEndDate?: string
}>()

const { t } = useTranslation()

const summary = ref<LeasePaymentSummary | null>(null)
const isLoading = ref(false)
const fetchError = ref<string | null>(null)
const showBreakdown = ref(false)

function defaultFrom(): string {
  if (props.leaseStartDate) return props.leaseStartDate.slice(0, 10)
  return `${new Date().getFullYear()}-01-01`
}

function defaultTo(): string {
  if (props.leaseEndDate) return props.leaseEndDate.slice(0, 10)
  return `${new Date().getFullYear()}-12-31`
}

/** Initialize the period and auto-fix backwards ranges (defends against
 *  leases where end_date < start_date — bad data — or against the user
 *  flipping the inputs). */
function initialPeriod(): { from: string; to: string } {
  const a = defaultFrom()
  const b = defaultTo()
  return a <= b ? { from: a, to: b } : { from: b, to: a }
}

const initial = initialPeriod()
const localFrom = ref(initial.from)
const localTo = ref(initial.to)

async function fetchSummary(): Promise<void> {
  if (!props.leaseId) return
  isLoading.value = true
  fetchError.value = null
  try {
    summary.value = await leaseApi.getLeasePaymentSummary(props.leaseId, localFrom.value, localTo.value)
  } catch (err: unknown) {
    const e = err as { response?: { data?: { message?: string } }; message?: string }
    fetchError.value = e?.response?.data?.message
      || e?.message
      || t('leases.paymentSummary.fetchFailed', 'Could not load payment summary.')
    summary.value = null
  } finally {
    isLoading.value = false
  }
}

function onPeriodChange(): void {
  if (!localFrom.value || !localTo.value) return
  // Auto-swap if the user inverted the range (or bad lease data did).
  if (localFrom.value > localTo.value) {
    const a = localFrom.value
    localFrom.value = localTo.value
    localTo.value = a
    // The watcher will re-trigger; bail out so we don't double-fetch.
    return
  }
  fetchSummary()
}

watch([localFrom, localTo], onPeriodChange)

watch(() => props.leaseId, (id) => {
  if (id) {
    const next = initialPeriod()
    localFrom.value = next.from
    localTo.value = next.to
    fetchSummary()
  }
})

onMounted(() => {
  fetchSummary()
})

/** Allow the parent to force a re-fetch after a payment, refund, or cancel —
 *  the summary's totals/arrears/collection rate would otherwise stay stale
 *  until the page reloads. */
defineExpose({ refresh: fetchSummary })

// ── Display helpers ────────────────────────────────────────────────────────

function formatMoney(amount: number, currency: string): string {
  const cur = currency || 'XOF'
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (cur === 'XOF' || cur === 'XAF') ? `${f} FCFA` : `${f} ${cur}`
}

/** True when the period has no signal of any kind: nothing scheduled, nothing
 *  paid, nothing owed, nothing in arrears or penalties. Drives the friendly
 *  "no activity in this period" state instead of misleading 0.0% / 0/0 stats.
 *  If ANY metric is non-zero (e.g. user has paid even when nothing was scheduled
 *  in this period), we render the full card rather than hiding the data. */
const isInactive = computed(() => {
  const s = summary.value
  if (!s) return false
  return (
    s.payments_expected === 0
    && s.payments_received === 0
    && s.total_outstanding === 0
    && s.total_paid === 0
    && s.total_due === 0
    && s.total_arrears === 0
    && s.total_penalties === 0
  )
})

/** Healthy = caught up: no outstanding balance, no overdue payments. */
const isHealthy = computed(() => {
  const s = summary.value
  return !!s && s.total_outstanding <= 0 && s.payments_overdue === 0
})

/** Two months of rent is the threshold to escalate from amber to red. */
const outstandingTone = computed<'healthy' | 'warn' | 'danger'>(() => {
  const s = summary.value
  if (!s || s.total_outstanding <= 0) return 'healthy'
  const monthlyTotal = s.breakdown?.total_monthly ?? 0
  if (monthlyTotal > 0 && s.total_outstanding >= monthlyTotal * 2) return 'danger'
  return 'warn'
})

const outstandingColorClass = computed(() => {
  if (outstandingTone.value === 'healthy') return 'text-emerald-600 dark:text-emerald-400'
  if (outstandingTone.value === 'danger') return 'text-red-600 dark:text-red-400'
  return 'text-amber-600 dark:text-amber-400'
})

const outstandingLabel = computed(() => {
  const s = summary.value
  if (!s) return ''
  if (s.total_outstanding <= 0) {
    return t('leases.paymentSummary.allPaid', 'All payments up to date')
  }
  return t('leases.paymentSummary.overdueCount', '{{count}} payments overdue', {
    count: s.payments_overdue,
    defaultValue: '{{count}} payments overdue',
  })
})

const collectionRateColorClass = computed(() => {
  if (!summary.value) return 'text-slate-600'
  const rate = summary.value.collection_rate
  if (rate >= 90) return 'text-emerald-600'
  if (rate >= 70) return 'text-amber-600'
  return 'text-red-600'
})

const collectionRateBarClass = computed(() => {
  if (!summary.value) return 'bg-slate-400'
  const rate = summary.value.collection_rate
  if (rate >= 90) return 'bg-emerald-500'
  if (rate >= 70) return 'bg-amber-400'
  return 'bg-red-500'
})

/** "Expected monthly bill: 360 000 FCFA" — built in script to avoid Vue parsing
 *  the inner `{{amount}}` of the i18next default value as a nested interpolation. */
const expectedMonthlyHint = computed<string>(() => {
  const s = summary.value
  if (!s?.breakdown) return ''
  return t('leases.paymentSummary.expectedMonthlyHint', {
    amount: formatMoney(s.breakdown.total_monthly, s.currency),
    defaultValue: 'Expected monthly bill: {{amount}}',
  })
})
</script>

<template>
  <div class="bg-white rounded-3xl border border-zinc-100 shadow-sm overflow-hidden mb-6">
    <!-- Header: title + period -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 px-6 py-5 border-b border-zinc-100">
      <div class="flex items-center gap-3 min-w-0">
        <div class="w-9 h-9 rounded-xl bg-primary-50 text-primary border border-primary-100 flex items-center justify-center shrink-0">
          <CircleDollarSign class="w-4 h-4" :stroke-width="2" />
        </div>
        <div class="min-w-0">
          <h2 class="text-base font-semibold text-zinc-900 leading-tight tracking-tight">
            {{ t('leases.paymentSummary.title', 'Payment summary') }}
          </h2>
          <p class="text-xs text-zinc-400 leading-tight mt-0.5 truncate">
            {{ t('leases.paymentSummary.subtitle', 'Arrears, penalties, and collection performance') }}
          </p>
        </div>
      </div>

      <div
        class="flex items-center gap-2 shrink-0"
        role="group"
        :aria-label="t('leases.paymentSummary.period', 'Period')"
      >
        <span class="text-[10px] font-bold text-zinc-400 uppercase tracking-[0.2em]">
          {{ t('leases.paymentSummary.period', 'Period') }}
        </span>
        <div class="flex items-center gap-1.5">
          <DatePicker
            v-model="localFrom"
            size="sm"
            :placeholder="t('leases.paymentSummary.periodFrom', 'Period from')"
          />
          <span class="text-zinc-300 text-xs">—</span>
          <DatePicker
            v-model="localTo"
            size="sm"
            :placeholder="t('leases.paymentSummary.periodTo', 'Period to')"
          />
        </div>
      </div>
    </div>

    <!-- Loading skeleton -->
    <div
      v-if="isLoading"
      class="px-6 py-6 animate-pulse"
      aria-busy="true"
      :aria-label="t('common.labels.loading', 'Loading...')"
    >
      <div class="h-8 bg-zinc-100 rounded-lg w-48 mb-6" />
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
        <div class="h-16 bg-zinc-50 rounded-xl" />
        <div class="h-16 bg-zinc-50 rounded-xl" />
        <div class="h-16 bg-zinc-50 rounded-xl" />
        <div class="h-16 bg-zinc-50 rounded-xl" />
      </div>
    </div>

    <!-- Error -->
    <div v-else-if="fetchError" class="px-6 py-5 flex items-center gap-3 text-sm text-red-600">
      <AlertTriangle class="h-5 w-5 shrink-0" aria-hidden="true" />
      <span class="flex-1">{{ fetchError }}</span>
      <button
        type="button"
        class="inline-flex items-center gap-1 text-xs underline hover:no-underline focus:outline-none"
        @click="fetchSummary"
      >
        <RotateCw class="h-3 w-3" />
        {{ t('common.buttons.retry', 'Retry') }}
      </button>
    </div>

    <!-- Inactive lease — no scheduled payments yet -->
    <div v-else-if="isInactive" class="px-6 py-8 flex items-center gap-4">
      <div class="w-12 h-12 rounded-2xl bg-zinc-50 border border-zinc-100 text-zinc-400 flex items-center justify-center shrink-0">
        <Clock3 class="h-5 w-5" aria-hidden="true" />
      </div>
      <div class="flex-1 min-w-0">
        <p class="text-sm font-semibold text-zinc-900">
          {{ t('leases.paymentSummary.noActivityTitle', 'No payment activity in this period') }}
        </p>
        <p v-if="expectedMonthlyHint" class="text-xs text-zinc-400 mt-1">
          {{ expectedMonthlyHint }}
        </p>
      </div>
    </div>

    <!-- Summary -->
    <div v-else-if="summary" class="px-6 py-6">
      <!-- KPI strip: 4 columns -->
      <div class="grid grid-cols-2 lg:grid-cols-4 gap-6 lg:gap-8 lg:divide-x lg:divide-zinc-100">
        <!-- Outstanding -->
        <div class="lg:pl-0">
          <p class="text-[10px] font-bold text-zinc-400 uppercase tracking-[0.2em] mb-2">
            {{ t('leases.paymentSummary.totalOutstanding', 'Total outstanding') }}
          </p>
          <div class="flex items-baseline gap-2">
            <p class="text-2xl font-semibold tracking-tight tabular-nums leading-none" :class="outstandingColorClass">
              {{ formatMoney(summary.total_outstanding, summary.currency) }}
            </p>
            <ShieldCheck
              v-if="isHealthy"
              class="h-4 w-4 text-emerald-500 shrink-0"
              aria-hidden="true"
            />
          </div>
          <p class="mt-2 text-xs flex items-center gap-1" :class="isHealthy ? 'text-emerald-600' : 'text-zinc-400'">
            <CheckCircle2 v-if="isHealthy" class="h-3 w-3" aria-hidden="true" />
            <AlertTriangle v-else-if="summary.total_outstanding > 0" class="h-3 w-3 text-amber-500" aria-hidden="true" />
            {{ outstandingLabel }}
          </p>
        </div>

        <!-- Collected -->
        <div class="lg:pl-8">
          <p class="text-[10px] font-bold text-zinc-400 uppercase tracking-[0.2em] mb-2">
            {{ t('leases.paymentSummary.collected', 'Collected') }}
          </p>
          <p class="text-2xl font-semibold tracking-tight tabular-nums leading-none text-emerald-600">
            {{ formatMoney(summary.total_paid, summary.currency) }}
          </p>
          <p v-if="summary.payments_expected > 0" class="mt-2 text-xs text-zinc-400">
            <span class="font-medium text-zinc-600 tabular-nums">{{ summary.payments_received }}</span>
            / {{ summary.payments_expected }} {{ t('leases.paymentSummary.paymentsReceived', 'received').toLowerCase() }}
          </p>
        </div>

        <!-- Overdue -->
        <div class="lg:pl-8">
          <p class="text-[10px] font-bold text-zinc-400 uppercase tracking-[0.2em] mb-2">
            {{ t('leases.paymentSummary.paymentsOverdue', 'Payments overdue') }}
          </p>
          <p class="text-2xl font-semibold tracking-tight tabular-nums leading-none" :class="summary.payments_overdue > 0 ? 'text-red-600' : 'text-zinc-900'">
            {{ summary.payments_overdue }}
          </p>
          <p class="mt-2 text-xs flex items-center gap-1.5">
            <span v-if="summary.total_arrears > 0" class="text-red-600 font-medium tabular-nums">
              {{ formatMoney(summary.total_arrears, summary.currency) }}
            </span>
            <span v-else class="text-zinc-400">{{ t('leases.paymentSummary.arrears', 'Arrears') }}: 0</span>
          </p>
        </div>

        <!-- Collection rate -->
        <div class="lg:pl-8">
          <p class="text-[10px] font-bold text-zinc-400 uppercase tracking-[0.2em] mb-2">
            {{ t('leases.paymentSummary.collectionRate', 'Collection rate') }}
          </p>
          <p
            class="text-2xl font-semibold tracking-tight tabular-nums leading-none"
            :class="summary.payments_expected > 0 ? collectionRateColorClass : 'text-zinc-300'"
          >
            <template v-if="summary.payments_expected > 0">{{ summary.collection_rate.toFixed(1) }}%</template>
            <template v-else>—</template>
          </p>
          <div
            v-if="summary.payments_expected > 0"
            class="mt-2.5 w-full h-1.5 bg-zinc-100 rounded-full overflow-hidden"
            role="progressbar"
            :aria-valuenow="summary.collection_rate"
            aria-valuemin="0"
            aria-valuemax="100"
          >
            <div
              class="h-full rounded-full transition-all duration-700 ease-out"
              :class="collectionRateBarClass"
              :style="{ width: `${Math.min(summary.collection_rate, 100)}%` }"
            />
          </div>
          <p v-else class="mt-2 text-xs text-zinc-400">
            {{ t('leases.paymentSummary.noActivityTitle', 'No payment activity') }}
          </p>
        </div>
      </div>

      <!-- Penalties indicator (only when > 0) -->
      <div v-if="summary.total_penalties > 0" class="mt-6 pt-5 border-t border-zinc-100 flex items-center justify-between">
        <div class="flex items-center gap-2.5">
          <div class="w-7 h-7 rounded-lg bg-amber-50 border border-amber-100 text-amber-600 flex items-center justify-center">
            <AlertTriangle class="w-3.5 h-3.5" />
          </div>
          <span class="text-xs font-medium text-zinc-600">
            {{ t('leases.paymentSummary.penalties', 'Penalties') }}
          </span>
        </div>
        <span class="text-sm font-semibold tabular-nums text-amber-600">
          {{ formatMoney(summary.total_penalties, summary.currency) }}
        </span>
      </div>

      <!-- Monthly breakdown — collapsible -->
      <div v-if="summary.breakdown" class="mt-6 pt-5 border-t border-zinc-100">
        <button
          type="button"
          class="w-full flex items-center justify-between text-left focus:outline-none group"
          :aria-expanded="showBreakdown"
          aria-controls="payment-summary-breakdown"
          @click="showBreakdown = !showBreakdown"
        >
          <div class="flex items-center gap-3">
            <span class="text-[10px] font-bold text-zinc-400 uppercase tracking-[0.2em]">
              {{ t('leases.paymentSummary.monthlyTotal', 'Monthly total') }}
            </span>
            <span class="text-sm font-semibold tabular-nums text-zinc-900">
              {{ formatMoney(summary.breakdown.total_monthly, summary.currency) }}
            </span>
          </div>
          <ChevronDown
            class="h-4 w-4 text-zinc-400 transition-transform duration-200 group-hover:text-zinc-600"
            :class="showBreakdown ? 'rotate-180' : ''"
            aria-hidden="true"
          />
        </button>
        <div
          v-show="showBreakdown"
          id="payment-summary-breakdown"
          class="mt-4 rounded-xl bg-zinc-50/60 border border-zinc-100 divide-y divide-zinc-100"
        >
          <div class="flex justify-between items-center px-4 py-2.5 text-sm">
            <span class="text-zinc-500 text-xs">
              {{ t('leases.paymentSummary.baseRent', 'Base rent') }}
            </span>
            <span class="font-medium text-zinc-900 tabular-nums">
              {{ formatMoney(summary.breakdown.base_rent, summary.currency) }}
            </span>
          </div>
          <div class="flex justify-between items-center px-4 py-2.5 text-sm">
            <span class="text-zinc-500 text-xs">
              {{ t('leases.paymentSummary.recurringCharges', 'Recurring charges') }}
            </span>
            <span class="font-medium text-zinc-900 tabular-nums">
              {{ formatMoney(summary.breakdown.recurring_charges, summary.currency) }}
            </span>
          </div>
          <template v-if="summary.breakdown.charges && summary.breakdown.charges.length > 0">
            <div
              v-for="charge in summary.breakdown.charges"
              :key="charge.name"
              class="flex justify-between items-center px-6 py-2 text-xs text-zinc-500"
            >
              <span class="flex items-center gap-1.5">
                <span class="w-1 h-1 bg-zinc-300 rounded-full inline-block" aria-hidden="true" />
                {{ charge.name }}
              </span>
              <span class="tabular-nums">{{ formatMoney(charge.amount, summary.currency) }}</span>
            </div>
          </template>
        </div>
      </div>
    </div>

    <!-- Empty -->
    <div v-else class="px-6 py-8 text-center">
      <Wallet class="h-7 w-7 mx-auto mb-2 text-zinc-300" aria-hidden="true" />
      <p class="text-sm text-zinc-400">{{ t('common.noData', 'No data available') }}</p>
    </div>
  </div>
</template>
