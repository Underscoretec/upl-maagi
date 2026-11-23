<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { RouterLink } from 'vue-router'
import { Home, Receipt, TrendingUp, Clock } from 'lucide-vue-next'
import { engagementApi } from '@/services/engagementApi'
import { Doughnut } from 'vue-chartjs'
import { Chart as ChartJS, ArcElement, Tooltip, Legend } from 'chart.js'

ChartJS.register(ArcElement, Tooltip, Legend)

const { t } = useTranslation()
const router = useRouter()

const stats = ref({
  total: 0,
  by_status: {} as Record<string, number>,
  by_type: {} as Record<string, number>,
  expiring_soon: 0,
  drafts_count: 0,
})
const isLoading = ref(true)

onMounted(async () => {
  isLoading.value = true
  try {
    const data = await engagementApi.getStatistics()
    stats.value = {
      total: data.total ?? 0,
      by_status: data.by_status ?? {},
      by_type: data.by_type ?? {},
      expiring_soon: data.expiring_soon ?? 0,
      drafts_count: data.drafts_count ?? 0,
    }
  } catch {
    stats.value = { total: 0, by_status: {}, by_type: {}, expiring_soon: 0, drafts_count: 0 }
  } finally {
    isLoading.value = false
  }
})

const active = () => Number(stats.value.by_status.active ?? stats.value.by_status.Active ?? 0)
const draft = () => Number(stats.value.drafts_count ?? stats.value.by_status.draft ?? stats.value.by_status.Draft ?? 0)
const paused = () => Number(stats.value.by_status.paused ?? stats.value.by_status.Paused ?? 0)
const closed = () => Number(stats.value.by_status.closed ?? stats.value.by_status.Closed ?? 0)
const typeCount = (matcher: RegExp) => {
  const byType = stats.value.by_type || {}
  const direct = Object.entries(byType).find(([k]) => matcher.test(String(k).toLowerCase()))
  return Number(direct?.[1] ?? 0)
}
const rental = () => typeCount(/rent|lease/)
const sales = () => typeCount(/sale/)
const tax = () => typeCount(/tax/)

// Modern status palette — matches the blue design system.
const STATUS_COLORS = ['#3B82F6', '#3B82F6', '#F59E0B', '#A1A1AA'] as const

const statusLegendRows = computed(() => [
  { key: 'active' as const, count: active(), color: STATUS_COLORS[0] },
  { key: 'draft' as const, count: draft(), color: STATUS_COLORS[1] },
  { key: 'paused' as const, count: paused(), color: STATUS_COLORS[2] },
  { key: 'closed' as const, count: closed(), color: STATUS_COLORS[3] },
])

const statusSegments = computed(() => {
  const rows = statusLegendRows.value
  const total = rows.reduce((sum, row) => sum + row.count, 0)
  if (!total) return rows.map((row) => ({ ...row, percent: 0 }))
  return rows.map((row) => ({ ...row, percent: (row.count / total) * 100 }))
})

const statusTotal = computed(() =>
  statusLegendRows.value.reduce((sum, row) => sum + row.count, 0),
)
const activeRate = computed(() => {
  const total = statusTotal.value
  if (!total) return 0
  return Math.round((active() / total) * 100)
})

const typeChartData = computed(() => {
  const a = active()
  const d = draft()
  const p = paused()
  const c = closed()
  const total = a + d + p + c
  if (total === 0) {
    return {
      labels: ['No data'],
      datasets: [{ data: [1], backgroundColor: ['#e5e7eb'], borderWidth: 0 }],
    }
  }
  // Use deep teal for "Draft", else fallback to previous
  const values = [a, d, p, c]
  const colors: string[] = [STATUS_COLORS[0], STATUS_COLORS[1], STATUS_COLORS[2], STATUS_COLORS[3]]
  const filteredData: number[] = []
  const filteredColors: string[] = []
  values.forEach((v, i) => {
    if (v > 0) {
      filteredData.push(v)
      filteredColors.push(colors[i]!)
    }
  })
  return {
    labels: ['Active', 'Draft', 'Paused', 'Closed'],
    datasets: [{
      data: filteredData,
      backgroundColor: filteredColors,
      borderWidth: 0,
    }],
  }
})

const chartOptions = {
  responsive: true,
  maintainAspectRatio: false,
  cutout: '68%',
  plugins: {
    legend: { display: false },
    tooltip: { callbacks: { label: (ctx: { label: string }) => ctx.label } },
  },
} as any
</script>

<template>
  <div class="flex flex-col gap-5">
    <!-- Stat cards row -->
    <div class="grid grid-cols-3 gap-2 sm:gap-3">
      <div class="p-3 sm:p-3.5 bg-zinc-50 rounded-xl border border-zinc-100">
        <span class="text-[10px] font-medium text-zinc-400 uppercase block mb-1">{{ t('features.dashboard.totalShort', 'Total') }}</span>
        <span v-if="!isLoading" class="text-lg sm:text-xl font-semibold text-zinc-900">{{ stats.total }}</span>
        <div v-else class="h-6 w-10 bg-zinc-200 rounded animate-pulse" />
      </div>
      <div class="p-3 sm:p-3.5 bg-primary-50 rounded-xl border border-primary-100">
        <span class="text-[10px] font-medium text-primary uppercase block mb-1">{{ t('engagements.status.active', 'Active') }}</span>
        <span v-if="!isLoading" class="text-lg sm:text-xl font-semibold text-zinc-900">{{ active() }}</span>
        <div v-else class="h-6 w-10 bg-primary-100 rounded animate-pulse" />
      </div>
      <div class="p-3 sm:p-3.5 bg-amber-50 rounded-xl border border-amber-100">
        <span class="text-[10px] font-medium text-amber-600 uppercase block mb-1">{{ t('engagements.dashboard.expiringSoon', 'Expiring') }}</span>
        <span v-if="!isLoading" class="text-lg sm:text-xl font-semibold text-zinc-900">{{ stats.expiring_soon }}</span>
        <div v-else class="h-6 w-10 bg-amber-100 rounded animate-pulse" />
      </div>
    </div>

    <!-- Chart + Status bar -->
    <div class="flex flex-col sm:flex-row gap-5 items-center">
      <!-- Doughnut chart -->
      <div class="flex flex-col items-center justify-center shrink-0">
        <div class="relative w-28 h-28 sm:w-32 sm:h-32">
          <div v-if="!isLoading" class="w-full h-full">
            <Doughnut :data="typeChartData" :options="chartOptions" />
          </div>
          <div v-else class="w-full h-full flex items-center justify-center">
            <div class="w-20 h-20 rounded-full bg-zinc-100 animate-pulse" />
          </div>
          <div class="absolute inset-0 flex flex-col items-center justify-center pointer-events-none">
            <span v-if="!isLoading" class="text-xl sm:text-2xl font-bold text-zinc-900">{{ activeRate }}%</span>
            <span v-if="!isLoading" class="text-[9px] sm:text-[10px] font-medium text-zinc-400 uppercase tracking-wider">{{ t('engagements.status.active', 'Active') }}</span>
          </div>
        </div>
        <span class="mt-2 text-[10px] sm:text-xs font-medium text-zinc-400">{{ t('engagements.widget.activationRate', 'Activation Rate') }}</span>
      </div>

      <!-- Status distribution -->
      <div class="flex-1 w-full space-y-3">
        <span class="text-[10px] sm:text-xs font-medium text-zinc-400 uppercase tracking-wider">{{ t('engagements.widget.byStatus', 'Status Distribution') }}</span>
        <div class="w-full h-2 sm:h-2.5 bg-zinc-100 rounded-full flex overflow-hidden">
          <div
            v-for="seg in statusSegments"
            :key="seg.key"
            v-show="seg.percent > 0"
            class="h-full transition-all duration-500 first:rounded-l-full last:rounded-r-full"
            :style="{ width: `${seg.percent}%`, backgroundColor: seg.color }"
          />
        </div>
        <div class="flex gap-3 sm:gap-5 flex-wrap">
          <div v-for="row in statusLegendRows" :key="row.key" v-show="row.count > 0" class="flex items-center gap-1.5">
            <div class="w-2 h-2 rounded-full" :style="{ backgroundColor: row.color }"></div>
            <span class="text-[10px] sm:text-xs font-medium text-zinc-600">{{ row.count }} {{ t('engagements.status.' + row.key, row.key) }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Type breakdown cards -->
    <div class="grid grid-cols-3 gap-2 sm:gap-3">
      <button
        type="button"
        class="bg-zinc-50 p-3 sm:p-4 rounded-xl sm:rounded-2xl border border-zinc-100 flex items-center justify-between group hover:border-primary-200 transition-colors cursor-pointer"
        @click.stop="router.push({ name: 'engagements', query: { type: 'rental' } })"
      >
        <div>
          <span class="text-[10px] font-medium text-zinc-400 uppercase block">{{ t('engagements.types.rental', 'Rental') }}</span>
          <span v-if="!isLoading" class="text-base sm:text-lg font-semibold text-zinc-900 mt-0.5 block">{{ rental() }}</span>
          <div v-else class="h-5 w-8 bg-zinc-200 rounded animate-pulse mt-0.5" />
        </div>
        <div class="p-2 bg-primary-100 text-primary rounded-lg group-hover:bg-primary group-hover:text-white transition-colors">
          <Home class="w-3.5 h-3.5" />
        </div>
      </button>
      <button
        type="button"
        class="bg-zinc-50 p-3 sm:p-4 rounded-xl sm:rounded-2xl border border-zinc-100 flex items-center justify-between transition-colors"
        :class="tax() === 0 ? 'opacity-50' : 'cursor-pointer hover:border-sky-200 group'"
        @click.stop="router.push({ name: 'engagements', query: { type: 'tax' } })"
      >
        <div>
          <span class="text-[10px] font-medium text-zinc-400 uppercase block">{{ t('engagements.types.tax', 'Tax') }}</span>
          <span v-if="!isLoading" class="text-base sm:text-lg font-semibold text-zinc-900 mt-0.5 block">{{ tax() }}</span>
          <div v-else class="h-5 w-8 bg-zinc-200 rounded animate-pulse mt-0.5" />
        </div>
        <div class="p-2 rounded-lg" :class="tax() === 0 ? 'bg-zinc-100 text-zinc-400' : 'bg-sky-100 text-sky-600 group-hover:bg-sky-600 group-hover:text-white transition-colors'">
          <Receipt class="w-3.5 h-3.5" />
        </div>
      </button>
      <button
        type="button"
        class="bg-zinc-50 p-3 sm:p-4 rounded-xl sm:rounded-2xl border border-zinc-100 flex items-center justify-between transition-colors"
        :class="sales() === 0 ? 'opacity-50' : 'cursor-pointer hover:border-violet-200 group'"
        @click.stop="router.push({ name: 'engagements', query: { type: 'sales' } })"
      >
        <div>
          <span class="text-[10px] font-medium text-zinc-400 uppercase block">{{ t('engagements.types.sales', 'Sales') }}</span>
          <span v-if="!isLoading" class="text-base sm:text-lg font-semibold text-zinc-900 mt-0.5 block">{{ sales() }}</span>
          <div v-else class="h-5 w-8 bg-zinc-200 rounded animate-pulse mt-0.5" />
        </div>
        <div class="p-2 rounded-lg" :class="sales() === 0 ? 'bg-zinc-100 text-zinc-400' : 'bg-violet-100 text-violet-600 group-hover:bg-violet-600 group-hover:text-white transition-colors'">
          <TrendingUp class="w-3.5 h-3.5" />
        </div>
      </button>
    </div>
  </div>
</template>
