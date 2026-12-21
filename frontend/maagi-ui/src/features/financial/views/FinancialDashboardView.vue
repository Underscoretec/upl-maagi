<template>
  <div class="p-6">
    <div class="mb-8">
      <h1 class="text-2xl font-bold text-gray-900">{{ $t('financial.dashboard.title') }}</h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ $t('financial.dashboard.subtitle') }}
      </p>
    </div>

    <!-- Period picker — clickable chip → preset dropdown. -->
    <div class="flex items-center justify-between mb-4">
      <div class="relative" v-click-outside="closePicker">
        <button
          type="button"
          class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-medium bg-gray-100 text-gray-700 hover:bg-gray-200 focus:outline-none focus:ring-2 focus:ring-blue-500"
          @click="pickerOpen = !pickerOpen"
        >
          <svg class="h-3.5 w-3.5 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
          </svg>
          <span>{{ chipLabel }}</span>
          <svg class="h-3 w-3 text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
          </svg>
        </button>

        <div
          v-if="pickerOpen"
          class="absolute z-10 mt-1 w-48 bg-white border border-gray-200 rounded-md shadow-lg py-1"
          role="menu"
        >
          <button
            v-for="opt in periodOptions"
            :key="opt.key"
            type="button"
            class="w-full text-left px-3 py-1.5 text-xs text-gray-900 hover:bg-gray-50 hover:text-gray-900"
            :class="{ 'bg-blue-50 text-blue-700 font-medium': selectedPreset === opt.key }"
            @click="selectPreset(opt.key)"
          >
            {{ opt.label }}
          </button>
        </div>
      </div>
    </div>

    <!-- Empty-period banner: shown when has_data=false and all_time_fallback is present -->
    <div
      v-if="showEmptyBanner"
      class="mb-6 bg-amber-50 border border-amber-200 rounded-lg p-4 flex items-center justify-between"
    >
      <span class="text-sm text-amber-800">
        {{ $t('financial.dashboard.kpi.noDataForPeriod') }}
      </span>
      <button
        class="ml-4 text-sm font-medium text-amber-700 underline hover:text-amber-900"
        @click="switchToAllTime"
      >
        {{ $t('financial.dashboard.kpi.viewAllTime') }}
      </button>
    </div>

    <!-- Financial KPI Cards (P0b — canonical source: financial.transactions) -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-6 mb-8">
      <!-- Total Rent Collected -->
      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <CurrencyDollarIcon class="h-8 w-8 text-green-600" />
          </div>
          <div class="ml-4 min-w-0 flex-1">
            <p class="text-sm font-medium text-gray-500">{{ $t('financial.dashboard.kpi.totalRentCollected') }}</p>
            <p class="text-lg font-semibold text-gray-900 truncate" :title="formattedRentCollected">{{ formattedRentCollected }}</p>
          </div>
        </div>
      </div>

      <!-- Total Commissions -->
      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <CalculatorIcon class="h-8 w-8 text-purple-600" />
          </div>
          <div class="ml-4 min-w-0 flex-1">
            <p class="text-sm font-medium text-gray-500">{{ $t('financial.dashboard.kpi.totalCommissions') }}</p>
            <p class="text-lg font-semibold text-gray-900 truncate" :title="formattedCommissions">{{ formattedCommissions }}</p>
          </div>
        </div>
      </div>

      <!-- Total Fees (agency fee revenue, distinct from commission) -->
      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <ReceiptPercentIcon class="h-8 w-8 text-indigo-600" />
          </div>
          <div class="ml-4 min-w-0 flex-1">
            <p class="text-sm font-medium text-gray-500">{{ $t('financial.dashboard.kpi.totalFees') }}</p>
            <p class="text-lg font-semibold text-gray-900 truncate" :title="formattedFees">{{ formattedFees }}</p>
          </div>
        </div>
      </div>

      <!-- Total Expenses -->
      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <DocumentTextIcon class="h-8 w-8 text-red-500" />
          </div>
          <div class="ml-4 min-w-0 flex-1">
            <p class="text-sm font-medium text-gray-500">{{ $t('financial.dashboard.kpi.totalExpenses') }}</p>
            <p class="text-lg font-semibold text-gray-900 truncate" :title="formattedExpenses">{{ formattedExpenses }}</p>
          </div>
        </div>
      </div>

      <!-- Net Revenue -->
      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <BanknotesIcon class="h-8 w-8 text-yellow-600" />
          </div>
          <div class="ml-4 min-w-0 flex-1">
            <p class="text-sm font-medium text-gray-500">{{ $t('financial.dashboard.kpi.netRevenue') }}</p>
            <p class="text-lg font-semibold text-gray-900 truncate" :class="netRevenueClass" :title="formattedNetRevenue">{{ formattedNetRevenue }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Phase 11 — Expense reporting cards -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6 mb-8">
      <ExpensesSummaryCard />
      <VendorPayablesCard />
      <AdvanceExposureCard />
    </div>

    <!-- Quick Navigation Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
      <router-link
        :to="{ name: 'owner-payments' }"
        class="block bg-white rounded-lg shadow p-6 hover:shadow-lg transition-shadow"
      >
        <CurrencyDollarIcon class="h-12 w-12 text-green-600 mb-4" />
        <h3 class="text-lg font-medium text-gray-900">{{ $t('financial.sections.ownerPayments') }}</h3>
        <p class="mt-2 text-sm text-gray-500">
          {{ $t('financial.sections.ownerPaymentsDesc') }}
        </p>
      </router-link>

      <router-link
        :to="{ name: 'financial-statements' }"
        class="block bg-white rounded-lg shadow p-6 hover:shadow-lg transition-shadow"
      >
        <DocumentTextIcon class="h-12 w-12 text-blue-600 mb-4" />
        <h3 class="text-lg font-medium text-gray-900">{{ $t('financial.sections.financialStatements') }}</h3>
        <p class="mt-2 text-sm text-gray-500">
          {{ $t('financial.sections.financialStatementsDesc') }}
        </p>
      </router-link>

      <router-link
        :to="{ name: 'agency-configuration', query: { section: 'billing', sub: 'commissions' } }"
        class="block bg-white rounded-lg shadow p-6 hover:shadow-lg transition-shadow"
      >
        <CalculatorIcon class="h-12 w-12 text-purple-600 mb-4" />
        <h3 class="text-lg font-medium text-gray-900">{{ $t('financial.sections.commissionRules') }}</h3>
        <p class="mt-2 text-sm text-gray-500">
          {{ $t('financial.sections.commissionRulesDesc') }}
        </p>
      </router-link>

      <router-link
        :to="{ name: 'transfer-orders' }"
        class="block bg-white rounded-lg shadow p-6 hover:shadow-lg transition-shadow"
      >
        <BanknotesIcon class="h-12 w-12 text-yellow-600 mb-4" />
        <h3 class="text-lg font-medium text-gray-900">{{ $t('financial.sections.transferOrders') }}</h3>
        <p class="mt-2 text-sm text-gray-500">
          {{ $t('financial.sections.transferOrdersDesc') }}
        </p>
      </router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, type DirectiveBinding } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  CurrencyDollarIcon,
  DocumentTextIcon,
  CalculatorIcon,
  ReceiptPercentIcon,
  BanknotesIcon
} from '@heroicons/vue/24/outline'
import { useOwnerFinancialStore } from '@/stores/ownerFinancial'
import { formatMoney, getDefaultCurrency } from '@/utils/currency'
import ExpensesSummaryCard from '@/features/dashboard/components/widgets/ExpensesSummaryCard.vue'
import VendorPayablesCard from '@/features/dashboard/components/widgets/VendorPayablesCard.vue'
import AdvanceExposureCard from '@/features/dashboard/components/widgets/AdvanceExposureCard.vue'

const store = useOwnerFinancialStore()
const { t } = useI18n()

// ── Period picker ────────────────────────────────────────────────────────────
// Local-only directive: close the dropdown when clicking anywhere outside.
const vClickOutside = {
  mounted(el: HTMLElement, binding: DirectiveBinding<() => void>) {
    const handler = (e: MouseEvent) => {
      if (!el.contains(e.target as Node)) binding.value()
    }
    ;(el as HTMLElement & { _coh?: (e: MouseEvent) => void })._coh = handler
    document.addEventListener('click', handler)
  },
  unmounted(el: HTMLElement) {
    const h = (el as HTMLElement & { _coh?: (e: MouseEvent) => void })._coh
    if (h) document.removeEventListener('click', h)
  },
}

type PresetKey = 'all_time' | 'this_month' | 'last_month' | 'this_year'

const pickerOpen = ref(false)
const selectedPreset = ref<PresetKey>('all_time')

const periodOptions = computed<{ key: PresetKey; label: string }[]>(() => [
  { key: 'all_time',   label: t('financial.dashboard.kpi.preset.allTime') },
  { key: 'this_month', label: t('financial.dashboard.kpi.preset.thisMonth') },
  { key: 'last_month', label: t('financial.dashboard.kpi.preset.lastMonth') },
  { key: 'this_year',  label: t('financial.dashboard.kpi.preset.thisYear') },
])

const chipLabel = computed(() => {
  const opt = periodOptions.value.find(o => o.key === selectedPreset.value)
  return opt?.label ?? t('financial.dashboard.kpi.loading')
})

function closePicker(): void {
  pickerOpen.value = false
}

async function selectPreset(key: PresetKey): Promise<void> {
  selectedPreset.value = key
  pickerOpen.value = false
  const now = new Date()
  switch (key) {
    case 'all_time':
      await store.fetchFinancialDashboardKPI({ allTime: true })
      break
    case 'this_month':
      await store.fetchFinancialDashboardKPI({ year: now.getFullYear(), month: now.getMonth() + 1 })
      break
    case 'last_month': {
      const d = new Date(now.getFullYear(), now.getMonth() - 1, 1)
      await store.fetchFinancialDashboardKPI({ year: d.getFullYear(), month: d.getMonth() + 1 })
      break
    }
    case 'this_year': {
      const from = `${now.getFullYear()}-01-01`
      const to   = `${now.getFullYear()}-12-31`
      await store.fetchFinancialDashboardKPI({ dateFrom: from, dateTo: to })
      break
    }
  }
}

// ── KPI source: financialDashboardKPI (P0b canonical) ────────────────────────
// When the current period has no data the backend embeds an all_time_fallback.
// Display the fallback values so the page is never all-zeros.
const dashboardKPI = computed(() => {
  const kpi = store.financialDashboardKPI
  if (!kpi) return null
  // If the period returned no data but the fallback has data, show fallback.
  if (!kpi.has_data && kpi.all_time_fallback?.has_data) {
    return kpi.all_time_fallback
  }
  return kpi
})

// Show the banner only when has_data=false (period is empty) AND a fallback exists.
const showEmptyBanner = computed(() => {
  const kpi = store.financialDashboardKPI
  return kpi !== null && !kpi.has_data && !!kpi.all_time_fallback
})

// ── Money formatting ─────────────────────────────────────────────────────────
function fmtMoney(amount: number, currency: string): string {
  return formatMoney(amount, currency)
}

const formattedRentCollected = computed(() => {
  const kpi = dashboardKPI.value
  if (!kpi) return formatMoney(0, getDefaultCurrency())
  return fmtMoney(kpi.total_rent_collected.amount, kpi.total_rent_collected.currency)
})

const formattedCommissions = computed(() => {
  const kpi = dashboardKPI.value
  if (!kpi) return formatMoney(0, getDefaultCurrency())
  return fmtMoney(kpi.total_commissions.amount, kpi.total_commissions.currency)
})

const formattedFees = computed(() => {
  const kpi = dashboardKPI.value
  if (!kpi) return formatMoney(0, getDefaultCurrency())
  return fmtMoney(kpi.total_fees.amount, kpi.total_fees.currency)
})

const formattedExpenses = computed(() => {
  const kpi = dashboardKPI.value
  if (!kpi) return formatMoney(0, getDefaultCurrency())
  return fmtMoney(kpi.total_expenses.amount, kpi.total_expenses.currency)
})

const formattedNetRevenue = computed(() => {
  const kpi = dashboardKPI.value
  if (!kpi) return formatMoney(0, getDefaultCurrency())
  return fmtMoney(kpi.net_revenue.amount, kpi.net_revenue.currency)
})

const netRevenueClass = computed(() => {
  const kpi = dashboardKPI.value
  if (!kpi) return ''
  return kpi.net_revenue.amount >= 0 ? 'text-green-700' : 'text-red-600'
})

// ── Period controls ───────────────────────────────────────────────────────────
async function switchToAllTime(): Promise<void> {
  // Re-route through selectPreset so the chip label stays in sync.
  await selectPreset('all_time')
}

// ── Lifecycle: default to ALL-TIME (Option b chosen 2026-05-22) ──────────────
// Aperçu Financier is the executive snapshot — most agencies want to see total
// trust position at a glance, not a "no data for this period" alert. The user
// can narrow with the period selector once it's wired.
onMounted(async () => {
  try {
    await store.fetchFinancialDashboardKPI({ allTime: true })
  } catch {
    // Non-critical — dashboard still renders with zero values.
  }
})
</script>
