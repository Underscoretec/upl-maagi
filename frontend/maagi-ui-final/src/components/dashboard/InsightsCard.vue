<script setup lang="ts">
/**
 * Home dashboard Revenue Insights — tabs: Overview, Trends, Status, Leases (~30d rent payments).
 */
import { ref, computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { RouterLink } from 'vue-router'
import { Doughnut } from 'vue-chartjs'
import { Chart as ChartJS, ArcElement, Tooltip, Legend } from 'chart.js'
import type { ChartData } from 'chart.js'
import RevenueInsightChart from '@/components/dashboard/RevenueInsightChart.vue'
import type { RevenueInsightDay } from '@/utils/rentRevenueInsightSeries'
import type { RentPayment } from '@/services/rentalPaymentApi'
import {
  computeInsightOverview,
  computeStatusBreakdown,
  computeLeaseBreakdown,
} from '@/utils/rentPaymentInsightAggregates'

ChartJS.register(ArcElement, Tooltip, Legend)

type InsightTab = 'overview' | 'trends' | 'status' | 'leases'

const props = withDefaults(
  defineProps<{
    points?: RevenueInsightDay[]
    payments?: RentPayment[]
    currency?: string
    loading?: boolean
  }>(),
  {
    points: () => [],
    payments: () => [],
    currency: 'XOF',
    loading: false,
  },
)

const { t } = useTranslation()
/** Default to Trends (line chart) on load; Overview KPIs are one tab away. */
const activeTab = ref<InsightTab>('trends')

const tabs: { id: InsightTab; labelKey: string; fallback: string }[] = [
  { id: 'overview', labelKey: 'features.dashboard.revenueInsight.tabs.overview', fallback: 'Overview' },
  { id: 'trends', labelKey: 'features.dashboard.revenueInsight.tabs.trends', fallback: 'Trends' },
  { id: 'status', labelKey: 'features.dashboard.revenueInsight.tabs.status', fallback: 'Status' },
  { id: 'leases', labelKey: 'features.dashboard.revenueInsight.tabs.leases', fallback: 'Leases' },
]

function formatCurrency(amount: number): string {
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (props.currency === 'XOF' || props.currency === 'XAF') ? `${f} FCFA` : `${f} ${props.currency}`
}

const overview = computed(() => computeInsightOverview(props.payments ?? []))
const statusRows = computed(() => computeStatusBreakdown(props.payments ?? []))
const leaseRows = computed(() => computeLeaseBreakdown(props.payments ?? [], 10))

const hasPayments = computed(() => (props.payments?.length ?? 0) > 0)

const STATUS_COLORS: Record<string, string> = {
  paid: '#2563EB',
  partial: '#2563eb',
  pending: '#d97706',
  overdue: '#e11d48',
  refunded: '#8b5cf6',
  cancelled: '#94a3b8',
  failed: '#dc2626',
}

function statusColor(status: string): string {
  return STATUS_COLORS[status] ?? '#64748b'
}

const statusChartMode = computed<'billed' | 'count'>(() => {
  const rows = statusRows.value
  const sumBilled = rows.reduce((s, r) => s + r.billed, 0)
  return sumBilled > 0 ? 'billed' : 'count'
})

const statusChartData = computed((): ChartData<'doughnut'> => {
  const rows = statusRows.value.filter((r) => r.count > 0)
  if (!rows.length) {
    return { labels: [], datasets: [] }
  }
  const mode = statusChartMode.value
  const labels = rows.map(
    (r) =>
      `${t(`rentPayments.statuses.${r.status}`, r.status)} (${r.count})`,
  )
  const data = mode === 'billed' ? rows.map((r) => r.billed) : rows.map((r) => r.count)
  const backgroundColor = rows.map((r) => statusColor(r.status))
  return {
    labels,
    datasets: [
      {
        data,
        backgroundColor,
        borderWidth: 2,
        borderColor: '#ffffff',
      },
    ],
  }
})

const doughnutOptions = computed(() => {
  const mode = statusChartMode.value
  return {
    responsive: true,
    maintainAspectRatio: false,
    cutout: '58%',
    plugins: {
      legend: {
        position: 'bottom' as const,
        labels: {
          boxWidth: 10,
          padding: 12,
          font: { size: 10 },
          color: '#64748b',
        },
      },
      tooltip: {
        backgroundColor: 'rgba(24, 24, 27, 0.92)',
        titleColor: '#fafafa',
        bodyColor: '#fafafa',
        borderColor: 'rgba(63, 63, 70, 0.2)',
        borderWidth: 1,
        cornerRadius: 8,
        padding: 12,
        callbacks: {
          label(ctx: { parsed?: number; label?: string }) {
            const v = ctx.parsed ?? 0
            if (mode === 'billed') {
              return `${ctx.label ?? ''}: ${formatCurrency(v)}`
            }
            return `${ctx.label ?? ''}: ${v} ${t('features.dashboard.revenueInsight.paymentsUnit', 'payments')}`
          },
        },
      },
    },
  }
})

const statusChartHasData = computed(() => (statusChartData.value.datasets[0]?.data?.length ?? 0) > 0)
</script>

<template>
  <div class="h-full flex flex-col overflow-hidden p-5 sm:p-8">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-3 mb-5 sm:mb-6 shrink-0">
      <div>
        <h2 class="text-base sm:text-lg font-semibold text-zinc-900 tracking-tight">
          {{ t('features.dashboard.insights.title', 'Revenue Insights') }}
        </h2>
        <p class="text-xs sm:text-sm font-medium text-zinc-400 mt-0.5">
          {{ t('features.dashboard.revenueInsight.subtitle', 'Rent payments by due date (~30 days).') }}
        </p>
      </div>

      <div class="flex bg-zinc-50 p-1 rounded-xl border border-zinc-100 items-center flex-wrap gap-0.5 shrink-0" role="tablist">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          type="button"
          role="tab"
          :aria-selected="activeTab === tab.id"
          class="px-3 sm:px-4 py-1.5 text-[10px] sm:text-[11px] font-semibold uppercase tracking-wider transition-all rounded-lg"
          :class="
            activeTab === tab.id
              ? 'bg-white text-primary shadow-sm'
              : 'text-zinc-400 hover:text-zinc-600'
          "
          @click="activeTab = tab.id"
        >
          {{ t(tab.labelKey, tab.fallback) }}
        </button>
      </div>
    </div>

    <!-- Rent payments link -->
    <RouterLink
      :to="{ name: 'rent-payments' }"
      class="text-[10px] sm:text-xs font-medium text-primary hover:text-primary-700 transition-colors mb-4 self-end -mt-2"
    >
      {{ t('features.dashboard.revenueInsight.viewRentPayments', 'Rent Payments') }} →
    </RouterLink>

    <!-- Content area -->
    <div class="flex-1 min-h-0 relative" style="min-height: 280px;">
      <div v-if="loading" class="absolute inset-0 flex items-center justify-center rounded-2xl bg-zinc-50/80">
        <div class="h-8 w-8 rounded-full border-2 border-primary border-t-transparent animate-spin" aria-hidden="true" />
      </div>

      <Transition v-else name="insight-fade" mode="out-in">
        <!-- Overview -->
        <div v-if="activeTab === 'overview'" key="overview" class="flex flex-col gap-6 h-full">
          <template v-if="hasPayments">
            <!-- Top: KPI row -->
            <div class="grid grid-cols-3 gap-2 sm:gap-3">
              <div class="rounded-xl bg-zinc-50 border border-zinc-100 p-3 sm:p-4">
                <p class="text-[9px] sm:text-[10px] font-medium text-zinc-400 uppercase tracking-wider mb-1">{{ t('features.dashboard.revenueInsight.overview.billed', 'Total Billed') }}</p>
                <p class="text-sm sm:text-lg font-semibold tabular-nums text-zinc-900 truncate">{{ formatCurrency(overview.totalBilled) }}</p>
              </div>
              <div class="rounded-xl bg-primary-50 border border-primary-100 p-3 sm:p-4">
                <p class="text-[9px] sm:text-[10px] font-medium text-primary uppercase tracking-wider mb-1">{{ t('features.dashboard.revenueInsight.overview.paid', 'Collected') }}</p>
                <p class="text-sm sm:text-lg font-semibold tabular-nums text-primary-700 truncate">{{ formatCurrency(overview.totalPaid) }}</p>
              </div>
              <div class="rounded-xl bg-rose-50 border border-rose-100 p-3 sm:p-4">
                <p class="text-[9px] sm:text-[10px] font-medium text-rose-600 uppercase tracking-wider mb-1">{{ t('features.dashboard.revenueInsight.overview.outstanding', 'Outstanding') }}</p>
                <p class="text-sm sm:text-lg font-semibold tabular-nums text-rose-700 truncate">{{ formatCurrency(overview.outstanding) }}</p>
              </div>
            </div>

            <!-- Middle: Collection rate -->
            <div class="rounded-xl bg-zinc-50 border border-zinc-100 p-4">
              <div class="flex items-center justify-between mb-2">
                <span class="text-xs font-medium text-zinc-600">{{ t('features.dashboard.revenueInsight.overview.collectionRate', 'Collection Rate') }}</span>
                <span class="text-lg sm:text-xl font-semibold tabular-nums text-zinc-900">{{ overview.collectionRate }}%</span>
              </div>
              <div class="w-full h-2 bg-zinc-200 rounded-full overflow-hidden">
                <div
                  class="h-full rounded-full transition-all duration-700 ease-out"
                  :class="overview.collectionRate >= 80 ? 'bg-primary' : overview.collectionRate >= 50 ? 'bg-amber-500' : 'bg-rose-500'"
                  :style="{ width: `${Math.min(100, Math.max(0, overview.collectionRate))}%` }"
                />
              </div>
              <div class="flex justify-between mt-1.5 text-[10px] text-zinc-400">
                <span>0%</span>
                <span>{{ t('features.dashboard.revenueInsight.overview.target', 'Target: 100%') }}</span>
              </div>
            </div>

            <!-- Bottom: Breakdown -->
            <div class="flex-1 space-y-3">
              <p class="text-[10px] sm:text-xs font-medium text-zinc-400 uppercase tracking-wider">{{ t('features.dashboard.revenueInsight.overview.breakdown', 'Revenue Breakdown') }}</p>
              <div class="flex items-center gap-3">
                <span class="text-[10px] sm:text-xs font-medium text-zinc-500 w-16 sm:w-20 shrink-0 truncate">{{ t('features.dashboard.revenueInsight.overview.billed', 'Billed') }}</span>
                <div class="flex-1 h-5 bg-zinc-100 rounded-lg overflow-hidden">
                  <div class="h-full bg-zinc-400 rounded-lg transition-all duration-500" style="width: 100%"></div>
                </div>
                <span class="text-[10px] sm:text-xs font-medium text-zinc-900 tabular-nums shrink-0 truncate">{{ formatCurrency(overview.totalBilled) }}</span>
              </div>
              <div class="flex items-center gap-3">
                <span class="text-[10px] sm:text-xs font-medium text-zinc-500 w-16 sm:w-20 shrink-0 truncate">{{ t('features.dashboard.revenueInsight.overview.paid', 'Collected') }}</span>
                <div class="flex-1 h-5 bg-zinc-100 rounded-lg overflow-hidden">
                  <div
                    class="h-full bg-primary-500 rounded-lg transition-all duration-500"
                    :style="{ width: overview.totalBilled > 0 ? `${(overview.totalPaid / overview.totalBilled) * 100}%` : '0%' }"
                  ></div>
                </div>
                <span class="text-[10px] sm:text-xs font-medium text-primary-700 tabular-nums shrink-0 truncate">{{ formatCurrency(overview.totalPaid) }}</span>
              </div>
              <div class="flex items-center gap-3">
                <span class="text-[10px] sm:text-xs font-medium text-zinc-500 w-16 sm:w-20 shrink-0 truncate">{{ t('features.dashboard.revenueInsight.overview.outstanding', 'Unpaid') }}</span>
                <div class="flex-1 h-5 bg-zinc-100 rounded-lg overflow-hidden">
                  <div
                    class="h-full bg-rose-400 rounded-lg transition-all duration-500"
                    :style="{ width: overview.totalBilled > 0 ? `${(overview.outstanding / overview.totalBilled) * 100}%` : '0%' }"
                  ></div>
                </div>
                <span class="text-[10px] sm:text-xs font-medium text-rose-700 tabular-nums shrink-0 truncate">{{ formatCurrency(overview.outstanding) }}</span>
              </div>
              <!-- Refunds bar (only if > 0) -->
              <div v-if="overview.refunds > 0" class="flex items-center gap-3">
                <span class="text-[10px] sm:text-xs font-medium text-zinc-500 w-16 sm:w-20 shrink-0 truncate">{{ t('features.dashboard.revenueInsight.overview.refunds', 'Refunds') }}</span>
                <div class="flex-1 h-5 bg-zinc-100 rounded-lg overflow-hidden">
                  <div
                    class="h-full bg-zinc-400 rounded-lg transition-all duration-500"
                    :style="{ width: overview.totalBilled > 0 ? `${(overview.refunds / overview.totalBilled) * 100}%` : '0%' }"
                  ></div>
                </div>
                <span class="text-[10px] sm:text-xs font-medium text-zinc-700 tabular-nums shrink-0 truncate">{{ formatCurrency(overview.refunds) }}</span>
              </div>
            </div>

            <p class="text-[11px] text-zinc-400">
              {{ t('features.dashboard.revenueInsight.overview.hint', 'Based on rent payments with due dates in the last ~30 days.') }}
            </p>
          </template>
          <div v-else class="flex-1 flex flex-col items-center justify-center text-center text-sm text-zinc-500">
            {{ t('features.dashboard.revenueInsight.empty', 'No rent payments in this period to chart yet.') }}
          </div>
        </div>

        <!-- Trends -->
        <div v-else-if="activeTab === 'trends'" key="trends" class="h-full min-h-[260px]">
          <RevenueInsightChart :points="points" :currency="currency" :loading="false" />
        </div>

        <!-- Status -->
        <div v-else-if="activeTab === 'status'" key="status" class="space-y-4">
          <template v-if="hasPayments && statusChartHasData">
            <div class="h-[260px] md:h-[280px] w-full max-w-md mx-auto">
              <Doughnut :data="statusChartData" :options="doughnutOptions" />
            </div>
            <p class="text-[11px] text-center text-zinc-400">
              {{ t('features.dashboard.revenueInsight.statusHint', 'Slice size = sum of amount due per status. Label shows payment count.') }}
            </p>
          </template>
          <div v-else class="flex flex-col items-center justify-center py-12 text-center text-sm text-zinc-500">
            {{ t('features.dashboard.revenueInsight.statusEmpty', 'No status breakdown for this period.') }}
          </div>
        </div>

        <!-- Leases -->
        <div v-else key="leases" class="space-y-3">
          <template v-if="hasPayments && leaseRows.length">
            <div class="space-y-2 max-h-[360px] overflow-y-auto">
              <div
                v-for="(row, idx) in leaseRows"
                :key="row.leaseId"
                class="flex items-center gap-3 p-3 sm:p-4 rounded-xl bg-zinc-50 border border-zinc-100"
              >
                <!-- Rank -->
                <div class="w-7 h-7 rounded-lg bg-white border border-zinc-200 flex items-center justify-center shrink-0">
                  <span class="text-[10px] font-semibold text-zinc-500">{{ idx + 1 }}</span>
                </div>
                <!-- Info -->
                <div class="flex-1 min-w-0">
                  <div class="flex items-center gap-2">
                    <span class="text-xs font-mono text-zinc-500 truncate">{{ row.leaseId.slice(0, 8) }}…</span>
                    <span class="text-[10px] text-zinc-400">{{ row.count }} {{ t('features.dashboard.revenueInsight.leases.payments', 'pmt(s)') }}</span>
                  </div>
                  <!-- Progress bar -->
                  <div class="mt-1.5 h-1.5 bg-zinc-200 rounded-full overflow-hidden">
                    <div class="h-full bg-primary rounded-full transition-all duration-500" :style="{ width: row.billed > 0 ? `${(row.paid / row.billed) * 100}%` : '0%' }" />
                  </div>
                </div>
                <!-- Amounts -->
                <div class="text-right shrink-0">
                  <p class="text-xs font-semibold text-zinc-900 tabular-nums">{{ formatCurrency(row.billed) }}</p>
                  <p v-if="row.outstanding > 0" class="text-[10px] text-rose-600 tabular-nums">-{{ formatCurrency(row.outstanding) }}</p>
                  <p v-else class="text-[10px] text-primary tabular-nums">{{ t('features.dashboard.revenueInsight.leases.fullyPaid', 'Paid') }}</p>
                </div>
              </div>
            </div>
            <p class="text-[10px] text-zinc-400">
              {{ t('features.dashboard.revenueInsight.leases.hint', 'Top leases by billed amount in this period.') }}
            </p>
          </template>
          <div v-else class="flex flex-col items-center justify-center py-12 text-center text-sm text-zinc-500">
            {{ t('features.dashboard.revenueInsight.leasesEmpty', 'No lease breakdown for this period.') }}
          </div>
        </div>
      </Transition>
    </div>

    <!-- Bottom legend (visible on Trends tab) -->
    <div v-if="activeTab === 'trends' && hasPayments" class="mt-8 flex flex-wrap justify-center gap-8 border-t border-zinc-50 pt-8 shrink-0">
      <div class="flex items-center gap-3">
        <div class="w-2.5 h-2.5 rounded-full bg-primary shadow-[0_0_8px_rgba(37,99,235,0.4)]"></div>
        <span class="text-xs font-bold text-zinc-700">{{ t('features.dashboard.revenueInsight.overview.billed', 'Total Billed') }}</span>
        <span class="text-xs font-medium text-zinc-400">{{ formatCurrency(overview.totalBilled) }}</span>
      </div>
      <div class="flex items-center gap-3">
        <div class="w-2.5 h-2.5 rounded-full bg-primary-500"></div>
        <span class="text-xs font-bold text-zinc-700">{{ t('features.dashboard.revenueInsight.overview.paid', 'Paid') }}</span>
        <span class="text-xs font-medium text-zinc-400">{{ formatCurrency(overview.totalPaid) }}</span>
      </div>
      <div class="flex items-center gap-3">
        <div class="w-2.5 h-2.5 rounded-full bg-rose-500"></div>
        <span class="text-xs font-bold text-zinc-700">{{ t('features.dashboard.revenueInsight.overview.outstanding', 'Outstanding') }}</span>
        <span class="text-xs font-medium text-zinc-400">{{ formatCurrency(overview.outstanding) }}</span>
      </div>
      <div class="flex items-center gap-3">
        <div class="w-2.5 h-2.5 rounded-full bg-zinc-400"></div>
        <span class="text-xs font-bold text-zinc-700">{{ t('features.dashboard.revenueInsight.overview.refunds', 'Refunds') }}</span>
        <span class="text-xs font-medium text-zinc-400">{{ formatCurrency(overview.refunds) }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.insight-fade-enter-active,
.insight-fade-leave-active {
  transition: opacity 0.18s ease;
}
.insight-fade-enter-from,
.insight-fade-leave-to {
  opacity: 0;
}
</style>
