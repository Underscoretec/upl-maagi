<script setup lang="ts">
import { computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import VueApexCharts from 'vue3-apexcharts'
import type { RevenueInsightDay } from '@/utils/rentRevenueInsightSeries'
import { revenueInsightHasNonZero } from '@/utils/rentRevenueInsightSeries'

const props = withDefaults(
  defineProps<{
    points: RevenueInsightDay[]
    currency?: string
    loading?: boolean
  }>(),
  { currency: 'XOF', loading: false },
)

const { t } = useTranslation()

function formatShortAmount(amount: number): string {
  if (amount >= 1_000_000) return `${(amount / 1_000_000).toFixed(1)}M`
  if (amount >= 1_000) return `${(amount / 1_000).toFixed(0)}K`
  return String(Math.round(amount))
}

function formatCurrency(amount: number): string {
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return props.currency === 'XOF' || props.currency === 'XAF'
    ? `${f} FCFA`
    : `${f} ${props.currency}`
}

function labelForDate(isoDate: string): string {
  try {
    const d = new Date(`${isoDate}T12:00:00`)
    return d.toLocaleDateString(undefined, { month: 'short', day: 'numeric' })
  } catch {
    return isoDate
  }
}

const hasData = computed(() => revenueInsightHasNonZero(props.points))

// Series colors — distinct so each line reads clearly
const COLORS = {
  billed: '#6366F1',      // indigo — total charged
  paid: '#2563EB',        // primary blue — collected
  outstanding: '#F97316', // orange — still owed
  refunds: '#94A3B8',     // zinc — refunded
}

const series = computed(() => {
  const pts = props.points
  if (!pts.length) return []

  const seriesLabels = {
    billed:      t('features.dashboard.revenueInsight.series.billed', 'Total Billed'),
    paid:        t('features.dashboard.revenueInsight.series.paid', 'Paid'),
    outstanding: t('features.dashboard.revenueInsight.series.outstanding', 'Outstanding'),
    refunds:     t('features.dashboard.revenueInsight.series.refunds', 'Refunds'),
  }

  const refudsMax = Math.max(...pts.map((p) => p.refunds))

  const all = [
    { name: seriesLabels.billed,      data: pts.map((p) => p.billed) },
    { name: seriesLabels.paid,        data: pts.map((p) => p.paid) },
    { name: seriesLabels.outstanding, data: pts.map((p) => p.outstanding) },
    // Only include refunds series if there is any refund data
    ...(refudsMax > 0
      ? [{ name: seriesLabels.refunds, data: pts.map((p) => p.refunds) }]
      : []),
  ]
  return all
})

const categories = computed(() => props.points.map((p) => labelForDate(p.date)))

const colorsForSeries = computed(() => {
  const refudsMax = Math.max(...(props.points.map((p) => p.refunds).length ? props.points.map((p) => p.refunds) : [0]))
  return [
    COLORS.billed,
    COLORS.paid,
    COLORS.outstanding,
    ...(refudsMax > 0 ? [COLORS.refunds] : []),
  ]
})

const chartOptions = computed(() => ({
  chart: {
    type: 'area' as const,
    height: '100%',
    toolbar: { show: false },
    zoom: { enabled: false },
    fontFamily: 'Inter, ui-sans-serif, system-ui, sans-serif',
    background: 'transparent',
    animations: {
      enabled: true,
      easing: 'easeinout',
      speed: 500,
      animateGradually: { enabled: true, delay: 80 },
    },
    sparkline: { enabled: false },
  },
  colors: colorsForSeries.value,
  stroke: {
    curve: 'smooth' as const,
    width: 2.5,
  },
  fill: {
    type: 'gradient',
    gradient: {
      type: 'vertical',
      shadeIntensity: 0,
      opacityFrom: 0.22,
      opacityTo: 0.0,
      stops: [0, 85, 100],
    },
  },
  dataLabels: { enabled: false },
  markers: {
    size: 0,
    hover: { size: 5, sizeOffset: 2 },
    strokeWidth: 2,
    strokeColors: '#fff',
  },
  grid: {
    borderColor: 'rgba(148, 163, 184, 0.07)',
    strokeDashArray: 4,
    xaxis: { lines: { show: false } },
    yaxis: { lines: { show: true } },
    padding: { top: 4, right: 4, bottom: 0, left: 4 },
  },
  xaxis: {
    categories: categories.value,
    axisBorder: { show: false },
    axisTicks: { show: false },
    labels: {
      style: { colors: '#94A3B8', fontSize: '10px', fontWeight: '500' },
      rotate: 0,
      hideOverlappingLabels: true,
    },
    tooltip: { enabled: false },
    crosshairs: {
      show: true,
      stroke: { color: '#E2E8F0', width: 1, dashArray: 4 },
    },
  },
  yaxis: {
    labels: {
      formatter: (v: number) => formatShortAmount(v),
      style: { colors: '#94A3B8', fontSize: '10px' },
      offsetX: -4,
    },
    min: 0,
  },
  tooltip: {
    shared: true,
    intersect: false,
    theme: 'dark',
    style: { fontSize: '12px', fontFamily: 'Inter, ui-sans-serif, sans-serif' },
    x: { show: true },
    y: {
      formatter: (v: number) => formatCurrency(v),
    },
  },
  legend: { show: false },
}))
</script>

<template>
  <div class="relative w-full min-h-[280px] md:min-h-[320px]">
    <!-- Loading spinner -->
    <div v-if="loading" class="absolute inset-0 flex items-center justify-center rounded-2xl bg-zinc-50/60">
      <div class="h-8 w-8 rounded-full border-2 border-primary border-t-transparent animate-spin" aria-hidden="true" />
    </div>

    <!-- Empty state -->
    <div
      v-else-if="!hasData"
      class="flex flex-col items-center justify-center min-h-[280px] rounded-2xl border border-dashed border-zinc-200 bg-zinc-50/40 px-6 text-center"
    >
      <p class="text-sm font-semibold text-zinc-400">
        {{ t('features.dashboard.revenueInsight.empty', 'No rent payments in this period to chart yet.') }}
      </p>
      <p class="text-xs text-zinc-400/70 mt-2 max-w-md">
        {{ t('features.dashboard.revenueInsight.emptyHint', 'Totals are grouped by each payment due date for the last ~30 days.') }}
      </p>
    </div>

    <!-- Chart -->
    <div v-else class="w-full" style="height: 300px;">
      <VueApexCharts
        type="area"
        height="300"
        :options="chartOptions"
        :series="series"
      />
    </div>
  </div>
</template>
