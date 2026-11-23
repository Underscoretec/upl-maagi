<template>
  <div class="card">
    <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
      <div class="flex items-center gap-3">
        <div class="p-2 bg-indigo-100 rounded-lg">
          <BanknotesIcon class="h-6 w-6 text-indigo-600" />
        </div>
        <div>
          <h3 class="text-lg font-medium text-gray-900">
            {{ t('dashboard.phase11.expensesSummary.title') }}
          </h3>
          <p class="text-sm text-gray-500">
            {{ t('dashboard.phase11.expensesSummary.subtitle') }}
          </p>
        </div>
      </div>
    </div>

    <div class="p-6">
      <!-- Loading -->
      <div v-if="isLoading" class="space-y-4">
        <div v-for="i in 4" :key="i" class="animate-pulse">
          <div class="bg-gray-200 h-4 w-1/2 rounded mb-2"></div>
          <div class="bg-gray-200 h-8 w-1/3 rounded"></div>
        </div>
      </div>

      <!-- Error -->
      <div v-else-if="error" class="text-center py-8">
        <ExclamationCircleIcon class="h-10 w-10 text-red-400 mx-auto mb-2" />
        <p class="text-sm text-red-600">{{ t('dashboard.phase11.expensesSummary.errorLoading') }}</p>
      </div>

      <!-- No Data -->
      <div v-else-if="!stats" class="text-center py-8">
        <BanknotesIcon class="h-10 w-10 text-gray-300 mx-auto mb-2" />
        <p class="text-sm text-gray-500">{{ t('dashboard.phase11.expensesSummary.noData') }}</p>
      </div>

      <!-- Content -->
      <div v-else class="space-y-6">
        <!-- KPI grid -->
        <div class="grid grid-cols-2 gap-4">
          <div class="bg-indigo-50 rounded-lg p-4">
            <p class="text-xs font-medium text-indigo-600 uppercase tracking-wide">
              {{ t('dashboard.phase11.expensesSummary.totalExpenses') }}
            </p>
            <p class="mt-1 text-2xl font-bold text-indigo-900">
              {{ formatMoney(totalAmount) }}
            </p>
            <p class="text-xs text-indigo-500 mt-0.5">{{ stats.total_count }} {{ t('expenses.items', stats.total_count) }}</p>
          </div>

          <div class="bg-amber-50 rounded-lg p-4">
            <p class="text-xs font-medium text-amber-600 uppercase tracking-wide">
              {{ t('dashboard.phase11.expensesSummary.pendingApproval') }}
            </p>
            <p class="mt-1 text-2xl font-bold text-amber-900">
              {{ formatMoney(stats.pending_approval_amount) }}
            </p>
            <p class="text-xs text-amber-500 mt-0.5">{{ stats.pending_approval_count }} {{ t('expenses.items', stats.pending_approval_count) }}</p>
          </div>

          <div class="bg-green-50 rounded-lg p-4">
            <p class="text-xs font-medium text-green-600 uppercase tracking-wide">
              {{ t('dashboard.phase11.expensesSummary.approvedExpenses') }}
            </p>
            <p class="mt-1 text-2xl font-bold text-green-900">
              {{ formatMoney(stats.total_amount_by_status?.approved) }}
            </p>
          </div>

          <div class="bg-blue-50 rounded-lg p-4">
            <p class="text-xs font-medium text-blue-600 uppercase tracking-wide">
              {{ t('dashboard.phase11.expensesSummary.paidExpenses') }}
            </p>
            <p class="mt-1 text-2xl font-bold text-blue-900">
              {{ formatMoney(stats.total_amount_by_status?.paid) }}
            </p>
          </div>
        </div>

        <!-- Monthly trend (last 6 months) -->
        <div v-if="stats.monthly_trend?.length">
          <p class="text-xs font-medium text-gray-500 uppercase tracking-wide mb-3">Monthly Trend</p>
          <div class="space-y-2">
            <div
              v-for="point in recentTrend"
              :key="point.month"
              class="flex items-center gap-3"
            >
              <span class="text-xs text-gray-500 w-16 flex-shrink-0">{{ point.month }}</span>
              <div class="flex-1 bg-gray-100 rounded-full h-2 relative">
                <div
                  class="bg-indigo-500 h-2 rounded-full transition-all"
                  :style="{ width: `${trendBarWidth(point.total_amount.amount_major)}%` }"
                />
              </div>
              <span class="text-xs font-medium text-gray-700 w-24 text-right flex-shrink-0">
                {{ formatMoney(point.total_amount) }}
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { BanknotesIcon, ExclamationCircleIcon } from '@heroicons/vue/24/outline'
import { expensesApiClient } from '@/features/expenses/services/expenseApi'
import type { ExpenseStatisticsResponse, MoneyResponseDTO } from '@/features/expenses/types/expense'
import { formatMoney as sharedFormatMoney } from '@/utils/currency'

const { t } = useI18n()

const stats = ref<ExpenseStatisticsResponse | null>(null)
const isLoading = ref(false)
const error = ref<string | null>(null)

const totalAmount = computed<MoneyResponseDTO | undefined>(() => {
  if (!stats.value) return undefined
  // Sum all non-voided status amounts using amount_major (already currency-aware from backend)
  const byStatus = stats.value.total_amount_by_status
  if (!byStatus) return stats.value.pending_approval_amount
  let totalMinor = 0
  let totalMajor = 0
  let currency = 'XOF'
  for (const [status, money] of Object.entries(byStatus)) {
    if (status !== 'voided') {
      totalMinor += money.amount
      totalMajor += money.amount_major
      currency = money.currency
    }
  }
  return { amount: totalMinor, amount_major: totalMajor, currency }
})

const recentTrend = computed(() => {
  if (!stats.value?.monthly_trend) return []
  return stats.value.monthly_trend.slice(-6)
})

const maxTrendAmount = computed(() => {
  if (!recentTrend.value.length) return 1
  return Math.max(...recentTrend.value.map(p => p.total_amount.amount_major), 1)
})

function trendBarWidth(amount: number): number {
  return Math.round((amount / maxTrendAmount.value) * 100)
}

function formatMoney(money: MoneyResponseDTO | null | undefined): string {
  if (!money) return '—'
  // Shared util respects ISO 4217 exponent and emits the localized symbol
  // (e.g. "0 F CFA" for XOF) instead of the raw currency code.
  return sharedFormatMoney(money.amount_major, money.currency)
}

async function load(): Promise<void> {
  isLoading.value = true
  error.value = null
  try {
    stats.value = await expensesApiClient.getStatistics()
  } catch (e) {
    error.value = String(e)
  } finally {
    isLoading.value = false
  }
}

onMounted(load)
</script>
