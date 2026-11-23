<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useFeatureFlagsStore } from '@/stores/featureFlags'
import {
  insightsApi,
  type RevenueStats,
  type RevenueTimeSeriesPoint,
  type KpiDashboard,
} from '@/services/insightsApi'
import PageHeader from '@/components/ui/PageHeader.vue'
import {
  Wallet,
  ArrowUpRight,
  ArrowDownRight,
  LayoutDashboard,
  Building2,
  Landmark,
  Receipt,
  Lock,
  Download,
  ChevronRight,
  TrendingUp,
  TrendingDown,
  Wrench,
} from 'lucide-vue-next'
import { Line } from 'vue-chartjs'
import {
  Chart as ChartJS,
  LineElement,
  PointElement,
  CategoryScale,
  LinearScale,
  Filler,
  Tooltip as ChartTooltip,
} from 'chart.js'

ChartJS.register(LineElement, PointElement, CategoryScale, LinearScale, Filler, ChartTooltip)

const router = useRouter()

const breadcrumbs = computed(() => [
  { label: t('features.reports.title', 'Reports'), path: '' },
])
const { t } = useTranslation()
const { isDenied, record403Permission } = useRolePermissions()
const featureFlags = useFeatureFlagsStore()

type PeriodKey = 'month' | '30d' | '3m' | 'year'
const periodOptions: { value: PeriodKey; labelKey: string; fallback: string }[] = [
  { value: 'month', labelKey: 'features.reports.period.thisMonth', fallback: 'This month' },
  { value: '30d', labelKey: 'features.reports.period.last30d', fallback: 'Last 30 days' },
  { value: '3m', labelKey: 'features.reports.period.last3m', fallback: 'Last 3 months' },
  { value: 'year', labelKey: 'features.reports.period.thisYear', fallback: 'This year' },
]

const selectedPeriod = ref<PeriodKey>('30d')
const revenueStats = ref<RevenueStats | null>(null)
const timeSeriesData = ref<RevenueTimeSeriesPoint[]>([])
const loading = ref(true)
const kpiDashboard = ref<KpiDashboard | null>(null)
const kpiLoading = ref(true)

function getDateRange(period: PeriodKey): { from: Date; to: Date } {
  const to = new Date()
  const from = new Date()
  switch (period) {
    case 'month':
      from.setDate(1)
      from.setHours(0, 0, 0, 0)
      break
    case '30d':
      from.setDate(to.getDate() - 30)
      break
    case '3m':
      from.setMonth(to.getMonth() - 3)
      break
    case 'year':
      from.setMonth(0, 1)
      from.setHours(0, 0, 0, 0)
      break
  }
  return { from, to }
}

function getTimeSeriesInterval(period: PeriodKey): 'day' | 'week' | 'month' | 'quarter' {
  if (period === 'month' || period === '30d') return 'week'
  if (period === '3m') return 'month'
  return 'month'
}

async function load() {
  loading.value = true
  try {
    const range = getDateRange(selectedPeriod.value)
    const interval = getTimeSeriesInterval(selectedPeriod.value)
    const [stats, series] = await Promise.all([
      insightsApi.getRevenueStats(range.from, range.to),
      insightsApi.getRevenueTimeSeries(range.from, range.to, interval),
    ])
    revenueStats.value = stats ?? null
    timeSeriesData.value = series ?? []
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) {
      record403Permission('financial:read')
    }
    revenueStats.value = null
    timeSeriesData.value = []
  } finally {
    loading.value = false
  }
}

async function loadKpi() {
  kpiLoading.value = true
  try {
    const data = await insightsApi.getKpiDashboard()
    kpiDashboard.value = data ?? null
  } catch {
    kpiDashboard.value = null
  } finally {
    kpiLoading.value = false
  }
}

onMounted(() => {
  Promise.all([load(), loadKpi()])
})
watch(selectedPeriod, load)

const periodLabel = computed(() => {
  const opt = periodOptions.find((p) => p.value === selectedPeriod.value)
  return opt ? t(opt.labelKey, opt.fallback) : selectedPeriod.value
})

function formatCurrency(amount: number | undefined, currency?: string): string {
  if (amount == null) return '—'
  const cur = currency ?? 'XOF'
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (cur === 'XOF' || cur === 'XAF') ? `${f} FCFA` : `${f} ${cur}`
}

function formatAmountOnly(amount: number | undefined): string {
  if (amount == null) return '—'
  return String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

const chartHasData = computed(
  () => timeSeriesData.value.length > 0 && timeSeriesData.value.some((d) => d.amount > 0),
)

/** Total revenue for the period: from stats or sum of time series when chart has data (e.g. from payments fallback). */
const displayTotalRevenue = computed(() => {
  const s = revenueStats.value
  if (s?.total_revenue != null && s.total_revenue > 0) return s.total_revenue
  if (chartHasData.value) {
    const sum = timeSeriesData.value.reduce((a, d) => a + d.amount, 0)
    if (sum > 0) return sum
  }
  return null
})

/** Display currency: from stats or default XOF. */
const displayCurrency = computed(() => revenueStats.value?.currency ?? 'XOF')

/** Period label for display (e.g. "Last 30 days"). */
const displayPeriodText = computed(() => {
  if (revenueStats.value?.period) return revenueStats.value.period
  return periodLabel.value
})

/** Growth %: from stats or derived from time series (first half vs second half). */
const displayGrowth = computed(() => {
  const s = revenueStats.value
  if (s?.revenue_growth != null && s.revenue_growth !== 0) return s.revenue_growth
  const series = timeSeriesData.value
  if (series.length < 2) return null
  const half = Math.floor(series.length / 2)
  const firstSum = series.slice(0, half).reduce((a, d) => a + d.amount, 0)
  const secondSum = series.slice(half).reduce((a, d) => a + d.amount, 0)
  if (firstSum <= 0) return secondSum > 0 ? 100 : null
  return Math.round(((secondSum - firstSum) / firstSum) * 1000) / 10
})

const hasAnyRevenueToShow = computed(
  () => displayTotalRevenue.value != null && displayTotalRevenue.value > 0,
)

function formatShortAmount(amount: number): string {
  if (amount >= 1_000_000) return `${(amount / 1_000_000).toFixed(1)}M`
  if (amount >= 1_000) return `${(amount / 1_000).toFixed(0)}K`
  return amount.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

function formatFullAmount(amount: number): string {
  return String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

const revenueChartData = computed(() => {
  const points = timeSeriesData.value
  if (!points.length) return { labels: [], datasets: [] }

  const labels = points.map((p) => {
    if (p.period.includes('Q')) return p.period.split('-')[1]
    const parts = p.period.split('-')
    if (parts.length === 2) {
      const monthIdx = parseInt(parts[1] ?? '0', 10) - 1
      const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
      return months[monthIdx] || p.period
    }
    if (parts.length === 3) return `${parts[2]}/${parts[1]}`
    return p.period
  })

  const amounts = points.map((p) => p.amount)

  return {
    labels,
    datasets: [
      {
        data: amounts,
        borderColor: '#1D4ED8',
        backgroundColor: 'rgba(37, 99, 235, 0.08)',
        fill: true,
        tension: 0.4,
        borderWidth: 2.5,
        pointBackgroundColor: '#1D4ED8',
        pointBorderColor: '#fff',
        pointBorderWidth: 2,
        pointRadius: 4,
        pointHoverRadius: 6,
        pointHoverBackgroundColor: '#1D4ED8',
        pointHoverBorderColor: '#fff',
        pointHoverBorderWidth: 2,
      },
    ],
  }
})

const revenueChartOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  interaction: {
    intersect: false,
    mode: 'index' as const,
  },
  plugins: {
    legend: { display: false },
    tooltip: {
      backgroundColor: '#18181b',
      titleFont: { size: 11, weight: '600' as const },
      bodyFont: { size: 12 },
      padding: 10,
      cornerRadius: 8,
      callbacks: {
        label: (ctx: any) => `${formatFullAmount(ctx.raw)} ${displayCurrency.value}`,
      },
    },
  },
  scales: {
    x: {
      grid: { display: false },
      border: { display: false },
      ticks: { color: '#a1a1aa', font: { size: 11 } },
    },
    y: {
      grid: { color: '#f4f4f5', drawBorder: false },
      border: { display: false },
      ticks: {
        color: '#a1a1aa',
        font: { size: 10 },
        callback: (value: number) => formatShortAmount(value),
        maxTicksLimit: 5,
      },
      beginAtZero: true,
    },
  },
}))

function goToDashboard() {
  router.push({ name: 'home' })
}

function goToTaxReports() {
  router.push({ name: 'property-tax-reports' })
}

function goToRentPayments() {
  router.push({ name: 'rent-payments' })
}

/** Export current revenue report data as CSV (aligned with maagi-ui Analytics Export). */
function exportRevenueReport() {
  const range = getDateRange(selectedPeriod.value)
  const rows: string[] = [
    'Report,Revenue report',
    `Period,${periodLabel.value}`,
    `From,${range.from.toISOString().split('T')[0]}`,
    `To,${range.to.toISOString().split('T')[0]}`,
    `Total revenue,${displayTotalRevenue.value ?? ''}`,
    `Currency,${displayCurrency.value}`,
    `Growth %,${displayGrowth.value ?? ''}`,
    '',
    'Time series',
    'Period,Amount',
    ...timeSeriesData.value.map((d) => `${d.period},${d.amount}`),
  ]
  if (revenueStats.value?.by_category && Object.keys(revenueStats.value.by_category).length > 0) {
    rows.push('', 'By category', 'Category,Amount')
    for (const [cat, amount] of Object.entries(revenueStats.value.by_category)) {
      rows.push(`${cat},${amount}`)
    }
  }
  const blob = new Blob([rows.join('\n')], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `revenue-report-${range.from.toISOString().slice(0, 10)}-to-${range.to.toISOString().slice(0, 10)}.csv`
  a.click()
  URL.revokeObjectURL(url)
}

// At a glance metrics from KPI (aligned with maagi-ui Property Analytics key metrics)
const atGlanceProperties = computed(() => kpiDashboard.value?.property_count ?? 0)
const normalizedUnitStats = computed(() => {
  const raw = kpiDashboard.value?.unit_stats
  const total = Math.max(0, Number(raw?.total_units ?? 0))
  const maintenance = Math.max(0, Number(raw?.maintenance_units ?? 0))
  const occupiedRaw = Math.max(0, Number(raw?.occupied_units ?? 0))
  const vacantRaw = Math.max(0, Number(raw?.vacant_units ?? 0))

  // Trust the backend's occupied_units as the primary source.
  // Only cap so it never exceeds (total - maintenance).
  let occupied = occupiedRaw
  let vacant = vacantRaw

  if (total > 0) {
    occupied = Math.min(occupied, Math.max(0, total - maintenance))
    vacant = Math.max(0, total - occupied - maintenance)
  }

  const occupancyRate =
    total > 0
      ? (occupied / total) * 100
      : Math.min(100, Math.max(0, Number(raw?.occupancy_rate ?? 0)))

  return { occupancyRate }
})
const atGlanceOccupancy = computed(() => {
  return `${normalizedUnitStats.value.occupancyRate.toFixed(1)}%`
})
const atGlanceRevenue = computed(() => kpiDashboard.value?.revenue?.amount ?? 0)
const atGlanceLeases = computed(() => kpiDashboard.value?.lease_count ?? 0)
const maintenanceCount = computed(() => kpiDashboard.value?.maintenance_count ?? null)
const maintenanceTotal = computed(() => {
  const m = maintenanceCount.value
  if (!m) return 0
  return (m.submitted ?? 0) + (m.in_progress ?? 0) + (m.completed ?? 0)
})
</script>

<template>
  <div class="bg-zinc-50 text-foreground">
    <div class="max-w-[1920px] mx-auto space-y-4 sm:space-y-6">
      <PageHeader
        :title="t('features.reports.title', 'Reports')"
        :description="t('features.reports.subtitle', 'Run and export key reports for your portfolio')"
        :breadcrumbs="breadcrumbs"
      />

      <!-- Hero -->
      <!-- <header
        class="bg-gradient-to-br from-slate-950 via-slate-900 to-zinc-900 rounded-3xl p-8 sm:p-10 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-8 text-white shadow-2xl relative overflow-hidden ring-1 ring-white/10"
      >
        <div class="absolute -top-24 -right-24 w-64 h-64 bg-primary-500 rounded-full mix-blend-screen filter blur-[100px] opacity-20"></div>
        <button
          type="button"
          class="relative z-10 inline-flex items-center gap-2 px-4 py-2 border border-white/15 rounded-lg font-semibold text-xs text-white hover:bg-white/10 transition-colors shrink-0"
          @click="goToDashboard"
        >
          <LayoutDashboard class="w-3.5 h-3.5" />
          {{ t('features.reports.dashboardLink', 'Dashboard & insights') }}
        </button>
      </header> -->

      <!-- At a glance: key metrics in dashboard-style card row -->
      <div>
        <div class="flex items-center gap-3 mb-6 px-2">
          <!-- <div class="w-px h-5 bg-zinc-200 rounded-full" aria-hidden="true" /> -->
          <!-- <h2 class="text-xl font-extrabold tracking-tight text-foreground">
            {{ t('features.reports.atAGlance', 'At a glance') }}
          </h2> -->
        </div>
        <div v-if="kpiLoading" class="grid grid-cols-2 lg:grid-cols-4 gap-6">
          <div v-for="i in 4" :key="i" class="bg-card border border-border rounded-xl shadow-sm p-6 animate-pulse">
            <div class="h-4 w-28 bg-zinc-100 rounded mb-3" />
            <div class="h-10 w-20 bg-zinc-200 rounded" />
          </div>
        </div>
        <div v-else class="grid grid-cols-2 lg:grid-cols-4 gap-6">
          <div class="relative overflow-hidden bg-card border border-border rounded-xl shadow-sm p-6">
            <Building2 aria-hidden="true" class="pointer-events-none select-none absolute -bottom-10 -left-10 w-40 h-40 -rotate-12 text-zinc-400/5" />
            <p class="text-[10px]  text-zinc-400 uppercase mb-2">{{ t('features.reports.metrics.totalProperties', 'Total properties') }}</p>
            <p class="text-4xl font-bold text-zinc-900 tabular-nums">{{ atGlanceProperties }}</p>
          </div>
          <div class="relative overflow-hidden bg-card border border-border rounded-xl shadow-sm p-6">
            <LayoutDashboard aria-hidden="true" class="pointer-events-none select-none absolute -bottom-10 -left-10 w-40 h-40 -rotate-12 text-zinc-400/5" />
            <p class="text-[10px]  text-zinc-400 uppercase mb-2">{{ t('features.reports.metrics.occupancyRate', 'Occupancy rate') }}</p>
            <p class="text-4xl font-bold text-zinc-900 tabular-nums">{{ atGlanceOccupancy }}</p>
          </div>
          <div class="relative overflow-hidden bg-card border border-border rounded-xl shadow-sm p-6">
            <Wallet aria-hidden="true" class="pointer-events-none select-none absolute -bottom-10 -left-10 w-40 h-40 -rotate-12 text-zinc-400/5" />
            <p class="text-[10px]  text-zinc-400 uppercase mb-2">{{ t('features.reports.metrics.revenue', 'Revenue') }}</p>
            <p class="text-4xl font-bold text-zinc-900 tabular-nums truncate">{{ formatCurrency(atGlanceRevenue, kpiDashboard?.revenue?.currency) }}</p>
          </div>
          <div class="relative overflow-hidden bg-card border border-border rounded-xl shadow-sm p-6">
            <Receipt aria-hidden="true" class="pointer-events-none select-none absolute -bottom-10 -left-10 w-40 h-40 -rotate-12 text-zinc-400/5" />
            <p class="text-[10px]  text-zinc-400 uppercase mb-2">{{ t('features.reports.metrics.activeLeases', 'Active leases') }}</p>
            <p class="text-4xl font-bold text-zinc-900 tabular-nums">{{ atGlanceLeases }}</p>
          </div>
        </div>
      </div>

      <!-- Choose a report + Revenue + Maintenance -->
      <div class="grid grid-cols-12 gap-6">
        <!-- Report type cards: executive style like HomePage Portfolio/Leasing/Revenue -->
        <div class="col-span-12">
          <div class="flex items-center gap-3 mb-6 px-2">
            <!-- <div class="w-px h-5 bg-zinc-200 rounded-full" aria-hidden="true" /> -->
            <h2 class="text-xl font-extrabold tracking-tight text-foreground">
              {{ t('features.reports.chooseReport', 'Choose a report') }}
            </h2>
          </div>
          <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-8">
            <!-- Portfolio summary (properties:read) -->
            <div class="relative overflow-hidden flex flex-col min-h-0">
              <div v-if="isDenied('properties:read')" class="absolute inset-0 bg-muted/80 backdrop-blur-[2px] flex flex-col items-center justify-center gap-2 z-10 rounded-xl">
                <Lock class="h-8 w-8 text-muted-foreground" />
                <span class="text-xs font-medium text-muted-foreground text-center px-2">{{ t('features.reports.noAccess', 'You don\'t have access to this report') }}</span>
              </div>
              <button
                type="button"
                class="relative overflow-hidden w-full flex flex-col text-left bg-card border border-border rounded-xl shadow-sm p-6 hover:bg-muted/40 hover:border-primary/30 transition-colors min-h-[180px]"
                @click="goToDashboard"
              >
                <Building2 aria-hidden="true" class="pointer-events-none select-none absolute -bottom-10 -left-10 w-40 h-40 -rotate-12 text-zinc-400/5" />
                <div class="flex items-start justify-between gap-4 mb-4">
                  <div class="min-w-0 flex-1">
                    <p class="text-[10px]  text-zinc-400 uppercase mb-2">{{ t('features.reports.portfolioSummary.title', 'Portfolio summary') }}</p>
                    <p class="text-xs text-zinc-500 leading-snug">{{ t('features.reports.portfolioSummary.description', 'Properties, units, and occupancy at a glance') }}</p>
                  </div>
                  <div class="w-12 h-12 bg-zinc-50 rounded-2xl flex items-center justify-center shrink-0 border border-zinc-100 text-primary">
                    <Building2 class="w-6 h-6" />
                  </div>
                </div>
                <span class="inline-flex items-center gap-1 text-zinc-400 text-[10px]  uppercase mt-auto">
                  {{ t('features.reports.dashboardLink', 'Dashboard & insights') }}
                  <ChevronRight class="w-3.5 h-3.5" />
                </span>
              </button>
            </div>

            <!-- Revenue report (financial:read) -->
            <div class="relative overflow-hidden flex flex-col min-h-0">
              <div v-if="false /* financial gate removed — issue #477 */" class="absolute inset-0 bg-muted/80 backdrop-blur-[2px] flex flex-col items-center justify-center gap-2 z-10 rounded-xl">
                <Lock class="h-8 w-8 text-muted-foreground" />
                <span class="text-xs font-medium text-muted-foreground text-center px-2">{{ t('features.reports.noAccess', 'You don\'t have access to this report') }}</span>
              </div>
              <a
                href="#revenue-report"
                class="relative overflow-hidden flex flex-col text-left bg-card border border-border rounded-xl shadow-sm p-6 hover:bg-zinc-50/50 transition-colors no-underline min-h-[180px]"
              >
                <Wallet aria-hidden="true" class="pointer-events-none select-none absolute -bottom-10 -left-10 w-40 h-40 -rotate-12 text-zinc-400/5" />
                <div class="flex items-start justify-between gap-4 mb-4">
                  <div class="min-w-0 flex-1">
                    <p class="text-[10px]  text-zinc-400 uppercase mb-2">{{ t('features.reports.revenueReport.title', 'Revenue report') }}</p>
                    <p class="text-xs text-zinc-500 leading-snug">{{ t('features.reports.revenueReport.description', 'Revenue by period with chart and breakdown') }}</p>
                  </div>
                  <div class="w-12 h-12 bg-zinc-50 rounded-2xl flex items-center justify-center shrink-0 border border-zinc-100 text-primary">
                    <Wallet class="w-6 h-6" />
                  </div>
                </div>
                <span class="inline-flex items-center gap-1 text-primary text-[10px]  uppercase mt-auto">
                  {{ t('features.reports.revenueSection.title', 'Revenue report') }}
                  <ChevronRight class="w-3.5 h-3.5" />
                </span>
              </a>
            </div>

            <!-- Tax reports (tax:read) — hidden when tax module flag is off -->
            <div v-if="featureFlags.taxModuleEnabled" class="relative overflow-hidden flex flex-col min-h-0">
              <div v-if="isDenied('tax:read')" class="absolute inset-0 bg-muted/80 backdrop-blur-[2px] flex flex-col items-center justify-center gap-2 z-10 rounded-xl">
                <Lock class="h-8 w-8 text-muted-foreground" />
                <span class="text-xs font-medium text-muted-foreground text-center px-2">{{ t('features.reports.noAccess', 'You don\'t have access to this report') }}</span>
              </div>
              <button
                type="button"
                class="relative overflow-hidden w-full flex flex-col text-left bg-card border border-border rounded-xl shadow-sm p-6 hover:bg-muted/40 hover:border-primary/30 transition-colors min-h-[180px]"
                @click="goToTaxReports"
              >
                <Landmark aria-hidden="true" class="pointer-events-none select-none absolute -bottom-10 -left-10 w-40 h-40 -rotate-12 text-zinc-400/5" />
                <div class="flex items-start justify-between gap-4 mb-4">
                  <div class="min-w-0 flex-1">
                    <p class="text-[10px]  text-zinc-400 uppercase mb-2">{{ t('features.reports.taxReports.title', 'Tax reports') }}</p>
                    <p class="text-xs text-zinc-500 leading-snug">{{ t('features.reports.taxReports.description', 'Collection, delinquency, and payment trends') }}</p>
                  </div>
                  <div class="w-12 h-12 bg-zinc-50 rounded-2xl flex items-center justify-center shrink-0 border border-zinc-100 text-primary">
                    <Landmark class="w-6 h-6" />
                  </div>
                </div>
                <span class="inline-flex items-center gap-1 text-zinc-400 text-[10px] font-bold uppercase tracking-widest mt-auto">
                  {{ t('common.view', 'View') }}
                  <ChevronRight class="w-3.5 h-3.5" />
                </span>
              </button>
            </div>

            <!-- Rent roll & arrears (financial:read) -->
            <div class="relative overflow-hidden flex flex-col min-h-0">
              <div v-if="false /* financial gate removed — issue #477 */" class="absolute inset-0 bg-muted/80 backdrop-blur-[2px] flex flex-col items-center justify-center gap-2 z-10 rounded-xl">
                <Lock class="h-8 w-8 text-muted-foreground" />
                <span class="text-xs font-medium text-muted-foreground text-center px-2">{{ t('features.reports.noAccess', 'You don\'t have access to this report') }}</span>
              </div>
              <button
                type="button"
                class="relative overflow-hidden w-full flex flex-col text-left bg-card border border-border rounded-xl shadow-sm p-6 hover:bg-muted/40 hover:border-primary/30 transition-colors min-h-[180px]"
                @click="goToRentPayments"
              >
                <Receipt aria-hidden="true" class="pointer-events-none select-none absolute -bottom-10 -left-10 w-40 h-40 -rotate-12 text-zinc-400/5" />
                <div class="flex items-start justify-between gap-4 mb-4">
                  <div class="min-w-0 flex-1">
                    <p class="text-[10px]  text-zinc-400 uppercase mb-2">{{ t('features.reports.rentArrears.title', 'Rent roll & arrears') }}</p>
                    <p class="text-xs text-zinc-500 leading-snug">{{ t('features.reports.rentArrears.description', 'Rent payments and overdue amounts') }}</p>
                  </div>
                  <div class="w-12 h-12 bg-zinc-50 rounded-2xl flex items-center justify-center shrink-0 border border-zinc-100 text-primary">
                    <Receipt class="w-6 h-6" />
                  </div>
                </div>
                <span class="inline-flex items-center gap-1 text-zinc-400 text-[10px]  uppercase mt-auto">
                  {{ t('common.view', 'View') }}
                  <ChevronRight class="w-3.5 h-3.5" />
                </span>
              </button>
            </div>
          </div>
        </div>

        <!-- Revenue report section: dashboard-style card block -->
        <div id="revenue-report" class="col-span-12 relative overflow-hidden">
          <div class="flex flex-wrap items-center justify-between gap-4 mb-6 px-2">
            <div class="flex items-center gap-3">
              <div class="w-px h-5 bg-zinc-200 rounded-full" aria-hidden="true" />
              <h2 class="text-xl font-extrabold tracking-tight text-foreground">
                {{ t('features.reports.revenueSection.title', 'Revenue report') }}
              </h2>
            </div>
            <div class="flex flex-wrap items-center gap-3">
              <select
                v-model="selectedPeriod"
                class="rounded-2xl border border-zinc-200 bg-card px-4 py-2.5 text-sm font-bold text-zinc-700 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20/20"
              >
                <option v-for="opt in periodOptions" :key="opt.value" :value="opt.value">
                  {{ t(opt.labelKey, opt.fallback) }}
                </option>
              </select>
              <button
                type="button"
                class="inline-flex items-center gap-2 px-4 py-2.5 rounded-2xl border border-zinc-200 bg-card text-[10px]  uppercase text-zinc-700 hover:bg-zinc-50 transition-colors"
                @click="exportRevenueReport"
              >
                <Download class="w-4 h-4" />
                {{ t('features.reports.export', 'Export') }}
              </button>
            </div>
          </div>
          <div v-if="false /* financial gate removed — issue #477 */" class="absolute inset-0 bg-muted/80 backdrop-blur-[2px] flex flex-col items-center justify-center gap-3 z-10 min-h-[320px] rounded-xl">
            <Lock class="h-10 w-10 text-muted-foreground" />
            <span class="text-sm font-medium text-muted-foreground text-center px-4">{{ t('features.reports.noAccess', 'You don\'t have access to this report') }}</span>
          </div>
          <div class="grid grid-cols-12 gap-8">
            <!-- Revenue summary -->
            <div class="relative overflow-hidden col-span-12 lg:col-span-4 bg-card border border-border rounded-xl shadow-sm p-6">
              <Wallet aria-hidden="true" class="pointer-events-none select-none absolute -bottom-10 -left-10 w-40 h-40 -rotate-12 text-zinc-400/5" />
              <div class="bg-zinc-50 dark:bg-zinc-800/50 rounded-2xl p-6 mb-6">
                <p class="text-[10px]  text-zinc-400 uppercase mb-1">{{ t('features.reports.revenueSection.revenueLabel', 'Revenue') }} ({{ periodLabel }})</p>
                <div v-if="loading" class="animate-pulse">
                  <div class="h-9 w-32 bg-zinc-200 rounded mb-2" />
                  <div class="h-4 w-24 bg-zinc-100 rounded" />
                </div>
                <template v-else-if="hasAnyRevenueToShow">
                  <p class="text-2xl font-bold text-zinc-900 dark:text-zinc-100 tracking-tight tabular-nums">
                    {{ formatFullAmount(displayTotalRevenue!) }}
                    <span class="text-sm font-medium text-zinc-400 ml-1">{{ displayCurrency }}</span>
                  </p>
                  <div
                    v-if="displayGrowth != null && displayGrowth !== 0"
                    :class="[
                      'inline-flex items-center gap-1 mt-2 px-2.5 py-1 rounded-full text-xs font-semibold',
                      displayGrowth > 0
                        ? 'bg-primary-50 text-primary-700 dark:bg-primary-700/30 dark:text-primary-400'
                        : 'bg-red-50 text-red-700 dark:bg-red-900/30 dark:text-red-400',
                    ]"
                  >
                    <component :is="displayGrowth > 0 ? TrendingUp : TrendingDown" class="w-3.5 h-3.5" />
                    {{ displayGrowth > 0 ? '+' : '' }}{{ displayGrowth }}%
                  </div>
                </template>
                <template v-else>
                  <div class="flex items-center gap-3 mt-1">
                    <div class="w-10 h-10 rounded-xl bg-zinc-100 flex items-center justify-center">
                      <Wallet class="w-5 h-5 text-zinc-300" />
                    </div>
                    <div>
                      <p class="text-sm font-medium text-zinc-500">{{ t('features.reports.revenueSection.noRevenue', 'No revenue yet') }}</p>
                      <p class="text-[11px] text-zinc-400 mt-0.5">
                        {{ t('features.reports.revenueSection.noRevenueHint', 'Record a rental payment or mark an invoice as paid to see revenue here.') }}
                      </p>
                    </div>
                  </div>
                </template>
              </div>

              <!-- Period breakdown from time series -->
              <div v-if="!loading && chartHasData" class="space-y-2">
                <p class="text-[10px]  text-zinc-400 uppercase mb-2">{{ t('features.reports.revenueSection.breakdown', 'Breakdown') }}</p>
                <div
                  v-for="point in timeSeriesData"
                  :key="point.period"
                  class="flex items-center justify-between py-1.5 border-b border-zinc-50 dark:border-zinc-700/50 last:border-0"
                >
                  <span class="text-xs font-medium text-zinc-500">{{ point.period }}</span>
                  <span class="text-xs font-bold text-zinc-900 dark:text-zinc-100 tabular-nums">{{ formatAmountOnly(point.amount) }}</span>
                </div>
              </div>
            </div>

            <!-- Revenue over time chart -->
            <div class="relative overflow-hidden col-span-12 lg:col-span-8 bg-card border border-border rounded-xl shadow-sm p-6">
              <TrendingUp aria-hidden="true" class="pointer-events-none select-none absolute -bottom-10 -left-10 w-40 h-40 -rotate-12 text-zinc-400/5" />
              <p class="text-[10px]  text-zinc-400 uppercase mb-4">{{ t('features.reports.revenueSection.revenueOverTime', 'Revenue over time') }}</p>
              <div v-if="loading" class="h-[280px] flex items-center justify-center">
                <div class="animate-pulse w-full h-full bg-zinc-100 dark:bg-zinc-800 rounded-2xl" />
              </div>
              <div v-else-if="chartHasData" class="h-[280px]">
                <Line
                  :data="revenueChartData as any"
                  :options="revenueChartOptions as any"
                  style="height: 100%; width: 100%"
                />
              </div>
              <div
                v-else
                class="h-[280px] flex flex-col items-center justify-center rounded-2xl bg-zinc-50/50"
              >
                <div class="w-14 h-14 rounded-2xl bg-zinc-100 flex items-center justify-center mb-4">
                  <TrendingUp class="w-6 h-6 text-zinc-300" />
                </div>
                <p class="text-zinc-600 text-sm font-medium text-center">
                  {{ t('features.reports.revenueSection.chartNoData', 'No revenue data for this period') }}
                </p>
                <p class="text-xs text-zinc-400 mt-1.5 text-center max-w-xs">
                  {{ t('features.reports.revenueSection.chartNoDataHint', 'Create a lease, generate an invoice, and record a payment to start tracking revenue.') }}
                </p>
              </div>
            </div>

            <!-- Revenue by category: executive list -->
            <div
              v-if="revenueStats?.by_category && Object.keys(revenueStats.by_category).length > 0 && !loading"
              class="relative overflow-hidden col-span-12 bg-card border border-border rounded-xl shadow-sm p-6"
            >
              <Landmark aria-hidden="true" class="pointer-events-none select-none absolute -bottom-10 -left-10 w-40 h-40 -rotate-12 text-zinc-400/5" />
              <p class="text-[10px]  text-zinc-400 uppercase mb-4">{{ t('features.reports.revenueSection.revenueByCategory', 'Revenue by category') }}</p>
              <ul class="space-y-3">
                <li
                  v-for="(amount, category) in revenueStats.by_category"
                  :key="category"
                  class="flex justify-between items-center py-2 border-b border-zinc-50 last:border-0"
                >
                  <span class="capitalize text-sm font-bold text-zinc-500">{{ category }}</span>
                  <span class="text-sm font-bold text-zinc-900 tabular-nums">{{ formatAmountOnly(amount) }}</span>
                </li>
              </ul>
            </div>
          </div>
        </div>

        <!-- Maintenance overview (aligned with maagi-ui Property Analytics) -->
        <div class="col-span-12">
          <div class="flex items-center gap-3 mb-6 px-2">
            <div class="w-px h-5 bg-zinc-200 rounded-full" aria-hidden="true" />
            <h2 class="text-xl font-extrabold tracking-tight text-foreground">
              {{ t('features.reports.maintenanceOverview', 'Maintenance overview') }}
            </h2>
          </div>
          <div v-if="kpiLoading" class="bg-card border border-border rounded-xl shadow-sm p-6 animate-pulse">
            <div class="h-4 w-40 bg-zinc-100 rounded mb-4" />
            <div class="grid grid-cols-3 gap-4">
              <div v-for="i in 3" :key="i" class="h-16 bg-zinc-100 rounded-2xl" />
            </div>
          </div>
          <div v-else class="relative overflow-hidden bg-card border border-border rounded-xl shadow-sm p-6">
            <Wrench aria-hidden="true" class="pointer-events-none select-none absolute -bottom-10 -left-10 w-40 h-40 -rotate-12 text-black/5" />
            <p class="text-[10px] font-bold text-zinc-400 uppercase tracking-[0.2em] mb-4">{{ t('features.reports.maintenanceSubtitle', 'Requests by stage') }}</p>
            <div v-if="maintenanceTotal === 0" class="text-sm text-zinc-500 py-4">
              {{ t('features.reports.maintenanceNoData', 'No maintenance requests') }}
            </div>
            <div v-else class="grid grid-cols-1 sm:grid-cols-3 gap-6">
              <div class="bg-zinc-50 rounded-2xl p-5 border border-zinc-100">
                <p class="text-xs font-bold text-zinc-500 uppercase tracking-wider mb-1">{{ t('features.dashboard.maintenanceSubmitted', 'Submitted') }}</p>
                <p class="text-2xl font-bold text-zinc-900 tabular-nums">{{ maintenanceCount?.submitted ?? 0 }}</p>
              </div>
              <div class="bg-zinc-50 rounded-2xl p-5 border border-zinc-100">
                <p class="text-xs font-bold text-zinc-500 uppercase tracking-wider mb-1">{{ t('features.dashboard.maintenanceInProgress', 'In progress') }}</p>
                <p class="text-2xl font-bold text-primary tabular-nums">{{ maintenanceCount?.in_progress ?? 0 }}</p>
              </div>
              <div class="bg-zinc-50 rounded-2xl p-5 border border-zinc-100">
                <p class="text-xs font-bold text-zinc-500 uppercase tracking-wider mb-1">{{ t('features.dashboard.maintenanceCompleted', 'Resolved') }}</p>
                <p class="text-2xl font-bold text-primary tabular-nums">{{ maintenanceCount?.completed ?? 0 }}</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
