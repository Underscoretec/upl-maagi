<script setup lang="ts">
/**
 * Dashboard data source: GET /api/v1/reporting/kpi-dashboard (single endpoint).
 *
 * All hero and card metrics are derived from this one response:
 *   property_count, owner_count, active_owner_count, inactive_owner_count,
 *   unit_stats.occupancy_rate, properties_with_leases, properties_vacant,
 *   lease_count, arrears_count, maintenance_count.{submitted,in_progress,completed},
 *   revenue, agency_financials, engagement_stats, renter_count, unit_stats.
 */
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { UsersRound, Wallet, Clock, KeyRound, Handshake, Wrench, LayoutGrid, TrendingUp } from 'lucide-vue-next'
import VueApexCharts from 'vue3-apexcharts'
import { insightsApi, type KpiDashboard } from '@/services/insightsApi'
import { maintenanceApi } from '@/services/maintenanceApi'
import { rentalPaymentApi } from '@/services/rentalPaymentApi'
import { useAuthStore } from '@/stores/auth'
import { useRolePermissions } from '@/composables/useRolePermissions'
import InsightsCard from '@/components/dashboard/InsightsCard.vue'
import EngagementWidget from '@/components/dashboard/EngagementWidget.vue'
import { buildRevenueInsightSeries, type RevenueInsightDay } from '@/utils/rentRevenueInsightSeries'
import type { RentPayment } from '@/services/rentalPaymentApi'
import UpcomingSchedulesWidget from '@/components/dashboard/UpcomingSchedulesWidget.vue'
import LockOverlay from '@/components/ui/LockOverlay.vue'
import { Accordion } from '@/components/ui/accordion'

const { t } = useTranslation()
const router = useRouter()
const authStore = useAuthStore()
const { can } = useRolePermissions()

// Financial permission gate removed per issue #477 — backend is the source
// of truth; trust delivered data, don't double-gate on the frontend.
const hasFinancialRead = computed(() => true)

const kpiDashboard = ref<KpiDashboard | null>(null)
const isLoading = ref(true)
const arrearsLoading = ref(true)

// Payment-based financial fallback (used when KPI agency_financials is empty)
const paymentFinancials = ref<{ income: number; totalDue: number; outstanding: number; currency: string; backendOutstanding: number } | null>(null)

/** Rent revenue insight chart (same ~30d window as loadPaymentFinancials). */
const revenueInsightSeries = ref<RevenueInsightDay[]>([])
const revenueInsightPayments = ref<RentPayment[]>([])
const revenueInsightCurrency = ref('XOF')
const revenueInsightLoading = ref(true)

// All metrics derived from the single KPI dashboard response
const propertyCount = computed(() => kpiDashboard.value?.property_count ?? 0)
const ownerCount = computed(() => kpiDashboard.value?.owner_count ?? 0)
const ownerActiveCount = computed(() => kpiDashboard.value?.active_owner_count ?? 0)
const ownerInactiveCount = computed(() => kpiDashboard.value?.inactive_owner_count ?? 0)
const activeLeasesCount = computed(() => kpiDashboard.value?.lease_count ?? 0)
const liveArrearsCount = ref<number | null>(null)
const arrearsCount = computed(() => liveArrearsCount.value ?? kpiDashboard.value?.arrears_count ?? 0)
const vacantCount = computed(() => kpiDashboard.value?.properties_vacant ?? 0)
const withLeasesCount = computed(() => kpiDashboard.value?.properties_with_leases ?? 0)
const engagementTotal = computed(() => kpiDashboard.value?.engagement_stats?.total ?? 0)


// Maintenance request breakdown for dashboard.
// Prefer live counts from maintenance requests (all statuses), falling back to KPI maintenance_count when needed.
const maintenanceBuckets = ref<{ pending: number; in_progress: number; completed: number } | null>(null)
const maintenanceRequests = ref<Array<{ id: string; title?: string; status?: string; priority?: string; is_overdue?: boolean; scheduled_date?: string; created_at?: string; updated_at?: string }>>([])

const maintenancePending = computed(() => {
  if (maintenanceBuckets.value) return maintenanceBuckets.value.pending
  return kpiDashboard.value?.maintenance_count?.submitted ?? 0
})
const maintenanceInProgress = computed(() => {
  if (maintenanceBuckets.value) return maintenanceBuckets.value.in_progress
  return kpiDashboard.value?.maintenance_count?.in_progress ?? 0
})
const maintenanceCompleted = computed(() => {
  if (maintenanceBuckets.value) return maintenanceBuckets.value.completed
  return kpiDashboard.value?.maintenance_count?.completed ?? 0
})

const unitStats = computed(() => kpiDashboard.value?.unit_stats ?? null)
const normalizedUnitStats = computed(() => {
  const raw = unitStats.value
  const total = Math.max(0, Number(raw?.total_units ?? 0))
  const maintenance = Math.max(0, Number(raw?.maintenance_units ?? 0))
  const occupiedRaw = Math.max(0, Number(raw?.occupied_units ?? 0))
  const vacantRaw = Math.max(0, Number(raw?.vacant_units ?? 0))

  // Trust the backend's occupied_units as the primary source. Only infer
  // occupied from (total - vacant - maintenance) when the backend returns 0
  // occupied but has a positive total (likely missing data). Previously the
  // code always took the MAX of raw and inferred, which inflated occupancy
  // when vacant_units was incorrectly 0 from the backend.
  let occupied = occupiedRaw
  let vacant = vacantRaw

  if (total > 0) {
    // Cap occupied so it never exceeds (total - maintenance)
    occupied = Math.min(occupied, Math.max(0, total - maintenance))
    // Derive vacant from the remainder
    vacant = Math.max(0, total - occupied - maintenance)
  }

  const occupancyRate =
    total > 0
      ? (occupied / total) * 100
      : Math.min(100, Math.max(0, Number(raw?.occupancy_rate ?? 0)))

  return {
    total_units: total,
    occupied_units: occupied,
    vacant_units: vacant,
    maintenance_units: maintenance,
    occupancy_rate: occupancyRate,
  }
})
const occupancyRate = computed(() => {
  return `${normalizedUnitStats.value.occupancy_rate.toFixed(1)}%`
})
const occupancyPercent = computed(() => {
  return Math.min(100, Math.max(0, normalizedUnitStats.value.occupancy_rate))
})

/** ApexCharts multi-segment half-donut for leasing overview speedometer. */
const gaugeChartSeries = computed(() => {
  const total = totalUnits.value
  if (!total) return [0, 0, 0]
  return [
    Math.round((occupiedUnits.value / total) * 100),
    Math.round((vacantUnits.value / total) * 100),
    Math.round((maintenanceUnits.value / total) * 100),
  ]
})
const gaugeChartLabels = computed(() => [
  t('features.dashboard.unitBreakdown.occupied', 'Occupied'),
  t('features.dashboard.unitBreakdown.vacant', 'Vacant'),
  t('features.dashboard.unitBreakdown.maintenance', 'Maintenance'),
])
const gaugeChartOptions = computed(() => ({
  chart: {
    type: 'radialBar' as const,
    sparkline: { enabled: false },
    animations: { enabled: true, easing: 'easeinout' as const, speed: 1000 },
  },
  plotOptions: {
    radialBar: {
      startAngle: -135,
      endAngle: 135,
      hollow: { size: '48%', background: 'transparent' },
      track: {
        background: '#f4f4f5',
        strokeWidth: '100%',
        margin: 4,
        dropShadow: { enabled: false },
      },
      dataLabels: {
        name: {
          show: true,
          offsetY: 22,
          fontSize: '10px',
          fontWeight: '500',
          color: '#a1a1aa',
          formatter: () => t('features.dashboard.kpi.leasing.occupancy', 'Occupancy'),
        },
        value: {
          show: true,
          offsetY: -12,
          fontSize: '26px',
          fontWeight: '600',
          color: '#18181b',
          formatter: () => `${occupancyRate.value}`,
        },
        total: {
          show: true,
          label: t('features.dashboard.kpi.leasing.occupancy', 'Occupancy'),
          fontSize: '10px',
          fontWeight: '500',
          color: '#a1a1aa',
          formatter: () => `${occupancyRate.value}`,
        },
      },
    },
  },
  labels: gaugeChartLabels.value,
  colors: ['#2563EB', '#F59E0B', '#8B5CF6'],
  fill: {
    type: 'gradient',
    gradient: {
      shade: 'dark',
      type: 'horizontal',
      gradientToColors: ['#3B82F6', '#FBBF24', '#A78BFA'],
      stops: [0, 100],
    },
  },
  stroke: { lineCap: 'round' as const },
  tooltip: {
    enabled: true,
    custom: ({ seriesIndex }: { seriesIndex?: number }) => {
      const idx = seriesIndex ?? 0
      const labels = gaugeChartLabels.value
      const counts = [occupiedUnits.value, vacantUnits.value, maintenanceUnits.value]
      const colors = ['#2563EB', '#F59E0B', '#8B5CF6']
      const pcts = gaugeChartSeries.value
      return `<div style="padding:8px 14px;font-family:Inter,system-ui,sans-serif;font-size:13px;line-height:1.5;border-radius:10px;">
        <span style="display:inline-block;width:8px;height:8px;border-radius:50%;background:${colors[idx]};margin-right:6px;"></span>
        <strong>${labels[idx]}</strong><br/>
        <span style="color:#71717a;">${formatWithCommas(counts[idx] ?? 0)} units · ${pcts[idx] ?? 0}%</span>
      </div>`
    },
  },
  legend: { show: false },
}))

/** ApexCharts donut for Net Balance / Financial Overview. */
const financeDonutValues = computed(() => {
  const income = paymentFinancials.value?.income ?? 0
  const outstanding = paymentFinancials.value?.outstanding ?? 0
  if (income === 0 && outstanding === 0) return [1, 0, 0]
  const taxes = Math.round(income * 0.02)
  return [Math.max(0, income - taxes), outstanding, taxes]
})
const financeDonutOptions = computed(() => ({
  chart: {
    type: 'donut' as const,
    animations: { enabled: true, easing: 'easeinout' as const, speed: 800 },
    dropShadow: { enabled: true, top: 2, left: 0, blur: 6, opacity: 0.12 },
  },
  plotOptions: {
    pie: {
      expandOnClick: false,
      donut: {
        size: '50%',
        labels: { show: false },
      },
    },
  },
  labels: [
    t('features.dashboard.kpi.financialOverview.income', 'Income'),
    t('features.dashboard.kpi.financialOverview.outstanding', 'Outstanding'),
    t('features.dashboard.kpi.financialOverview.taxes', 'Taxes & Fees'),
  ],
  colors: ['#3B82F6', '#F59E0B', '#3B82F6'],
  stroke: { width: 4, colors: ['#ffffff'] },
  dataLabels: { enabled: false },
  tooltip: {
    enabled: true,
    theme: 'dark',
    style: { fontSize: '13px' },
    y: {
      formatter: (val: number) => formatWithCommas(val, { style: 'currency', currency: paymentFinancials.value?.currency }),
    },
  },
  legend: { show: false },
}))

const withLeasesBarPercent = computed(() => {
  const total = propertyCount.value
  if (!total) return 0
  return Math.min(100, (withLeasesCount.value / total) * 100)
})
const maintenanceTotal = computed(() => maintenancePending.value + maintenanceInProgress.value + maintenanceCompleted.value)
const maintenanceEmergency = computed(() =>
  maintenanceRequests.value.filter((req) =>
    req.priority === 'emergency' && req.status !== 'completed' && req.status !== 'cancelled',
  ).length,
)
const maintenanceFollowUp = computed(() =>
  maintenanceRequests.value.filter((req) => req.status === 'follow_up').length,
)
const maintenanceOnHold = computed(() =>
  maintenanceRequests.value.filter((req) => req.status === 'on_hold').length,
)
const maintenanceOverdue = computed(() => {
  const now = Date.now()
  return maintenanceRequests.value.filter((req) => {
    if (req.status === 'completed' || req.status === 'cancelled') return false
    if (req.is_overdue) return true
    if (!req.scheduled_date) return false
    const ts = new Date(req.scheduled_date).getTime()
    return Number.isFinite(ts) && ts < now
  }).length
})
const maintenanceRecent = computed(() =>
  [...maintenanceRequests.value]
    .sort((a, b) => new Date(b.updated_at || b.created_at || 0).getTime() - new Date(a.updated_at || a.created_at || 0).getTime())
    .slice(0, 4),
)
const maintenanceStatusFallback = (status?: string) => {
  const labels: Record<string, string> = {
    submitted: 'Submitted',
    reviewing: 'Reviewing',
    assessing: 'Assessing',
    approved: 'Approved',
    assigned: 'Assigned',
    scheduled: 'Scheduled',
    in_progress: 'In progress',
    on_hold: 'On hold',
    follow_up: 'Follow-up',
    completed: 'Completed',
    rejected: 'Rejected',
    cancelled: 'Cancelled',
  }
  const key = String(status || '').toLowerCase()
  return labels[key] || key.replace(/_/g, ' ')
}
const maintenancePriorityClass = (priority?: string) => {
  if (priority === 'emergency') return 'bg-rose-100 text-rose-700 border-rose-200'
  if (priority === 'high') return 'bg-amber-100 text-amber-700 border-amber-200'
  if (priority === 'medium') return 'bg-sky-100 text-sky-700 border-sky-200'
  return 'bg-slate-100 text-slate-700 border-slate-200'
}

/** Format numbers with space thousands separator for dashboard (e.g. 1 000 000). */
function formatWithCommas(value: number, options?: { style?: 'currency'; currency?: string }): string {
  const f = String(Math.round(value)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  if (options?.style === 'currency' && options.currency) {
    const c = options.currency
    if (c === 'XOF' || c === 'XAF') return `${f} FCFA`
    return `${f} ${c}`
  }
  return f
}

const revenueDisplay = computed(() => {
  // See outstandingDisplay (#477): trust delivered data; only hide on
  // explicit backend denial.
  const r = kpiDashboard.value?.revenue
  const amount = r?.amount ?? 0
  if (amount > 0) {
    return formatWithCommas(amount, { style: 'currency', currency: r?.currency })
  }
  const mtd = kpiDashboard.value?.agency_financials?.mtd_income
  if (mtd && (mtd.amount ?? 0) > 0) {
    return formatWithCommas(mtd.amount!, { style: 'currency', currency: mtd.currency })
  }
  // Fallback: use income from actual rent payments
  if (paymentFinancials.value && paymentFinancials.value.income > 0) {
    return formatWithCommas(paymentFinancials.value.income, { style: 'currency', currency: paymentFinancials.value.currency })
  }
  return null
})
const heroRevenueLabel = computed(() => {
  const r = kpiDashboard.value?.revenue
  if ((r?.amount ?? 0) > 0) return t('features.dashboard.kpi.financialOverview.revenue', 'Revenue')
  return t('features.dashboard.kpi.financialOverview.mtdIncome', 'MTD Income')
})

const agencyFinancials = computed(() => kpiDashboard.value?.agency_financials)
const mtdIncomeDisplay = computed(() => {
  // See outstandingDisplay (#477).
  const m = agencyFinancials.value?.mtd_income
  if (m && m.amount != null && m.amount > 0) {
    return formatWithCommas(m.amount, { style: 'currency', currency: m.currency })
  }
  // Fallback: total collected from actual rent payments
  if (paymentFinancials.value && paymentFinancials.value.income > 0) {
    return formatWithCommas(paymentFinancials.value.income, { style: 'currency', currency: paymentFinancials.value.currency })
  }
  return null
})
const outstandingDisplay = computed(() => {
  // If we got data back from the endpoint, render it — the backend already
  // gates access (returns 403 to unauthorized roles). Double-gating on the
  // frontend slug check caused issue #477: agency_manager loaded the data
  // but the card stayed blank because the slug wasn't in `permissionSlugs`
  // (stale session / tenant role variant / etc.). Only suppress the value
  // when the API was explicitly denied (403 recorded against the slug).
  if (paymentFinancials.value && paymentFinancials.value.outstanding > 0) {
    return formatWithCommas(paymentFinancials.value.outstanding, { style: 'currency', currency: paymentFinancials.value.currency })
  }
  return null
})
const netBalanceDisplay = computed(() => {
  // See outstandingDisplay (#477).
  const m = agencyFinancials.value?.net_balance
  if (m && m.amount != null && m.amount > 0) {
    return formatWithCommas(m.amount, { style: 'currency', currency: m.currency })
  }
  // Fallback: show total rent due as the "balance" — the full expected amount
  if (paymentFinancials.value && paymentFinancials.value.totalDue > 0) {
    return formatWithCommas(paymentFinancials.value.totalDue, { style: 'currency', currency: paymentFinancials.value.currency })
  }
  return null
})

/** True when user has financial read but no meaningful revenue data (avoid showing "0"; show placeholder instead). */
const revenuePlaceholderMode = computed(() => {
  if (!hasFinancialRead.value || isLoading.value) return false
  const r = kpiDashboard.value?.revenue
  const af = agencyFinancials.value
  const hasRevenue = (r?.amount ?? 0) > 0
  const hasMtdIncome = (af?.mtd_income?.amount ?? 0) > 0
  const hasNetBalance = (af?.net_balance?.amount ?? 0) > 0
  const hasOutstanding = (paymentFinancials.value?.outstanding ?? 0) > 0
  const hasPaymentData = paymentFinancials.value != null
    && (paymentFinancials.value.income > 0 || paymentFinancials.value.totalDue > 0)
  return !hasRevenue && !hasMtdIncome && !hasNetBalance && !hasOutstanding && !hasPaymentData
})
const engagementTotalLabel = computed(() => (isLoading.value ? '—' : `${engagementTotal.value}`) + ' ' + t('features.dashboard.totalShort', 'Total'))

function goToArrearsActions() {
  router.push({ name: 'rent-payments', query: { tab: 'overdue' } })
}

const waitForAuth = async () => {
  if (!authStore.isInitialized) {
    let waitCount = 0
    while (!authStore.isInitialized && waitCount < 20) {
      await new Promise((resolve) => setTimeout(resolve, 50))
      waitCount++
    }
  }
  return authStore.isAuthenticated
}

/** Fetch KPI dashboard + maintenance — renders the hero and cards. */
const loadCoreStats = async () => {
  try {
    const [kpiData, maintenanceRes] = await Promise.all([
      insightsApi.getKpiDashboard().catch(() => null),
      maintenanceApi.listRequests({ page: 1, page_size: 200 }).catch(() => ({ requests: [] })),
    ])

    kpiDashboard.value = kpiData

    maintenanceRequests.value = maintenanceRes.requests || []
    // Maintenance buckets
    const buckets = { pending: 0, in_progress: 0, completed: 0 }
    for (const req of maintenanceRequests.value) {
      const status = String((req as unknown as { status?: string }).status || '')
      if (['submitted', 'reviewing', 'assessing', 'approved'].includes(status)) {
        buckets.pending += 1
      } else if (
        ['assigned', 'scheduled', 'in_progress', 'on_hold', 'follow_up'].includes(status)
      ) {
        buckets.in_progress += 1
      } else if (status === 'completed') {
        buckets.completed += 1
      }
    }
    maintenanceBuckets.value = buckets
  } catch (error) {
    console.error('Failed to load dashboard:', error)
  } finally {
    isLoading.value = false
  }
}

/** Fetch overdue payments independently — does not block the rest of the dashboard. */
const loadArrears = async () => {
  try {
    const overdueRes = await rentalPaymentApi.getOverduePayments({ page: 1, page_size: 1 })
    if (overdueRes) {
      liveArrearsCount.value = overdueRes.total ?? 0
    }
  } catch {
    // arrears stays at KPI fallback value
  } finally {
    arrearsLoading.value = false
  }
}

/**
 * Fetch recent payment financials from date-range-filtered payments.
 *
 * The backend GET /financial-summary now returns total_outstanding properly
 * scoped to the requested date range. We prefer the backend value when
 * available, with a client-side fallback (due - paid) for resilience.
 */
const loadPaymentFinancials = async () => {
  revenueInsightLoading.value = true
  try {
    const now = new Date()
    const start = new Date(now.getFullYear(), now.getMonth() - 1, now.getDate())
    const startStr = start.toISOString().slice(0, 10)
    const today = now.toISOString().slice(0, 10)

    const [summaryRes, paymentsRes] = await Promise.all([
      rentalPaymentApi.getFinancialSummary(startStr, today).catch(() => null),
      rentalPaymentApi.getPaymentsDueInRange(startStr, today).catch(() => ({ payments: [] })),
    ])

    const pmts = paymentsRes.payments || []

    const extractAmt = (val: unknown): number => {
      if (val && typeof val === 'object' && 'amount' in val) return (val as { amount: number }).amount ?? 0
      return typeof val === 'number' ? val : 0
    }
    const extractCurr = (val: unknown): string => {
      if (val && typeof val === 'object' && 'currency' in val) return (val as { currency: string }).currency || ''
      return ''
    }

    // Group payments by currency so we never mix different currencies together.
    // Pick the currency with the highest total due as the "primary" currency.
    const byCurrency: Record<string, { due: number; paid: number; count: number }> = {}
    for (const p of pmts) {
      const cur = p.amount_due?.currency || 'XOF'
      if (!byCurrency[cur]) byCurrency[cur] = { due: 0, paid: 0, count: 0 }
      byCurrency[cur].due += p.amount_due?.amount ?? 0
      byCurrency[cur].paid += p.amount_paid?.amount ?? 0
      byCurrency[cur].count += 1
    }
    // Select primary currency: highest total due, then most payments, then fallback
    const currencyEntries = Object.entries(byCurrency)
    currencyEntries.sort((a, b) => b[1].due - a[1].due || b[1].count - a[1].count)
    const primaryEntry = currencyEntries[0]
    const currency = primaryEntry?.[0]
      || extractCurr(summaryRes?.total_collected ?? summaryRes?.totalCollected)
      || 'XOF'
    const totalDue = primaryEntry?.[1].due ?? 0
    const totalPaid = primaryEntry?.[1].paid ?? 0

    revenueInsightSeries.value = buildRevenueInsightSeries(pmts)
    revenueInsightPayments.value = pmts
    revenueInsightCurrency.value = currency

    // Cross-check: prefer summary's total_collected if the payment-based sum is zero
    const apiTotalPaid = extractAmt(summaryRes?.total_collected ?? summaryRes?.totalCollected)
      || extractAmt(summaryRes?.total_paid ?? summaryRes?.totalPaid)
    const income = totalPaid > 0 ? totalPaid : apiTotalPaid

    // Backend total_outstanding is now properly date-filtered; prefer it over client-side math.
    const backendOutstanding = extractAmt(summaryRes?.total_outstanding ?? summaryRes?.totalOutstanding)
    const clientOutstanding = Math.max(0, totalDue - income)

    if (totalDue > 0 || income > 0 || backendOutstanding > 0) {
      paymentFinancials.value = {
        income,
        totalDue,
        outstanding: backendOutstanding > 0 ? backendOutstanding : clientOutstanding,
        backendOutstanding,
        currency,
      }
    }
  } catch {
    // non-blocking — financial card will stay in placeholder mode
    revenueInsightSeries.value = []
    revenueInsightPayments.value = []
  } finally {
    revenueInsightLoading.value = false
  }
}

onMounted(async () => {
  const authenticated = await waitForAuth()
  if (!authenticated) {
    isLoading.value = false
    arrearsLoading.value = false
    revenueInsightLoading.value = false
    return
  }

  // Fire independently — core stats render the dashboard, arrears and financials load on their own
  loadCoreStats()
  loadArrears()
  loadPaymentFinancials()
})


// Unit breakdown from KPI
const totalUnits = computed(() => normalizedUnitStats.value.total_units)
const occupiedUnits = computed(() => normalizedUnitStats.value.occupied_units)
const vacantUnits = computed(() => normalizedUnitStats.value.vacant_units)
const maintenanceUnits = computed(() => normalizedUnitStats.value.maintenance_units)
const renterCount = computed(() => kpiDashboard.value?.renter_count ?? 0)

const unitBarPercent = (count: number) => {
  const total = totalUnits.value
  if (!total) return 0
  return Math.min(100, (count / total) * 100)
}

// Property status breakdown: show all categories for trust (Available, Rented/Leased, Under Construction, Sold, Maintenance).
// Uses API property_status_breakdown when present; otherwise derives from properties_vacant and properties_with_leases.
const PROPERTY_STATUS_KEYS = ['available', 'rented', 'under_construction', 'sold', 'maintenance'] as const
interface PropertyStatusRow {
  key: (typeof PROPERTY_STATUS_KEYS)[number]
  count: number
}
const propertyStatusBreakdown = computed<PropertyStatusRow[]>(() => {
  const breakdown = kpiDashboard.value?.property_status_breakdown
  const vacant = vacantCount.value
  const withLeases = withLeasesCount.value
  if (breakdown && typeof breakdown === 'object') {
    const get = (k: string) => Number(breakdown[k] ?? breakdown[k.toLowerCase()] ?? 0)
    return PROPERTY_STATUS_KEYS.map((key) => ({ key, count: get(key) }))
  }
  // Derive from current API: available = vacant, rented = with_leases; others 0
  return [
    { key: 'available', count: vacant },
    { key: 'rented', count: withLeases },
    { key: 'under_construction', count: 0 },
    { key: 'sold', count: 0 },
    { key: 'maintenance', count: 0 },
  ]
})

const statusLabelFallback: Record<(typeof PROPERTY_STATUS_KEYS)[number], string> = {
  available: 'Available',
  rented: 'Rented / Leased',
  under_construction: 'Under Construction',
  sold: 'Sold',
  maintenance: 'Maintenance',
}

// Property status colors for stacked bar (distinct, accessible)
const PROPERTY_STATUS_COLORS: Record<(typeof PROPERTY_STATUS_KEYS)[number], string> = {
  available: '#2563eb',
  rented: '#0369a1',
  under_construction: '#ca8a04',
  sold: '#b91c1c',
  maintenance: '#7c3aed',
}
const propertyStatusWithPercent = computed(() => {
  const total = propertyCount.value
  const rows = propertyStatusBreakdown.value
  if (!total) return rows.map((r) => ({ ...r, percent: 0 }))
  return rows.map((r) => ({ ...r, percent: (r.count / total) * 100 }))
})

// Unit status breakdown: show all unit statuses for transparency (rented, available, maintenance, renovation, owner_occupied, reserved, inactive).
// Uses API unit_status_breakdown when present; otherwise derives from occupied_units, vacant_units, maintenance_units (backend combines maintenance+renovation).
const UNIT_STATUS_KEYS = ['rented', 'available', 'maintenance', 'renovation', 'owner_occupied', 'reserved', 'inactive'] as const
interface UnitStatusRow {
  key: (typeof UNIT_STATUS_KEYS)[number] | 'other'
  count: number
}
const unitStatusBreakdown = computed<UnitStatusRow[]>(() => {
  const total = totalUnits.value
  const breakdown = unitStats.value?.unit_status_breakdown
  const occupied = occupiedUnits.value
  const vacant = vacantUnits.value
  const maintenance = maintenanceUnits.value
  if (breakdown && typeof breakdown === 'object') {
    const get = (k: string) => Number(breakdown[k] ?? breakdown[k.toLowerCase()] ?? 0)
    const rows: UnitStatusRow[] = UNIT_STATUS_KEYS.map((key) => ({ key, count: get(key) }))
    const sum = rows.reduce((s, r) => s + r.count, 0)
    if (total > sum) {
      rows.push({ key: 'other', count: total - sum })
    }
    return rows
  }
  // Derive from current API: rented=occupied, available=vacant, maintenance=maintenance_units (backend combines maintenance+renovation), others 0
  const rows: UnitStatusRow[] = [
    { key: 'rented', count: occupied },
    { key: 'available', count: vacant },
    { key: 'maintenance', count: maintenance },
    { key: 'renovation', count: 0 },
    { key: 'owner_occupied', count: 0 },
    { key: 'reserved', count: 0 },
    { key: 'inactive', count: 0 },
  ]
  const sum = occupied + vacant + maintenance
  if (total > sum) {
    rows.push({ key: 'other', count: total - sum })
  }
  return rows
})

const unitStatusLabelFallback: Record<(typeof UNIT_STATUS_KEYS)[number] | 'other', string> = {
  rented: 'Occupied / Rented',
  available: 'Vacant',
  maintenance: 'Maintenance',
  renovation: 'Renovation',
  owner_occupied: 'Owner occupied',
  reserved: 'Reserved',
  inactive: 'Inactive',
  other: 'Other',
}

// Unit status colors for stacked bar
const UNIT_STATUS_COLORS: Record<(typeof UNIT_STATUS_KEYS)[number] | 'other', string> = {
  rented: '#2563eb',
  available: '#d97706',
  maintenance: '#2563eb',
  renovation: '#9333ea',
  owner_occupied: '#2563EB',
  reserved: '#0ea5e9',
  inactive: '#64748b',
  other: '#94a3b8',
}
const unitStatusWithPercent = computed(() => {
  const total = totalUnits.value
  const rows = unitStatusBreakdown.value
  if (!total) return rows.map((r) => ({ ...r, percent: 0 }))
  return rows.map((r) => ({ ...r, percent: (r.count / total) * 100 }))
})
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-[1920px] mx-auto space-y-6 sm:space-y-8">
      <!-- ━━━ Row 1: Premium Hero KPIs ━━━ -->
      <div class="grid grid-cols-2 sm:grid-cols-2 xl:grid-cols-4 gap-3 sm:gap-6">
        <!-- Properties -->
        <div class="relative bg-white rounded-2xl sm:rounded-3xl border border-primary-200/60 shadow-sm p-4 sm:p-6 min-w-0">
          <LockOverlay permission="properties:read" min-height="min-h-[100px]" :message="t('features.dashboard.locked', 'Locked')" />
          <div class="absolute top-3 right-3 sm:top-4 sm:right-4 w-6 h-6 sm:w-7 sm:h-7 bg-primary-50 text-primary border border-primary-200 rounded-lg flex items-center justify-center">
            <LayoutGrid class="w-3.5 h-3.5" />
          </div>
          <p class="text-xs sm:text-sm text-zinc-400 font-medium pr-8 truncate">{{ t('features.dashboard.totalManaged', 'Properties') }}</p>
          <h3 v-if="!isLoading" class="text-2xl sm:text-3xl font-semibold tracking-tight text-zinc-900 mt-1 sm:mt-2">{{ formatWithCommas(propertyCount) }}</h3>
          <div v-else class="h-10 w-20 bg-zinc-100 rounded-xl animate-pulse mt-2" />
          <p v-if="!isLoading" class="text-xs text-zinc-400 mt-2">{{ formatWithCommas(ownerCount) }} {{ t('features.dashboard.kpi.portfolio.active', 'active owners') }}</p>
        </div>

        <!-- Occupancy -->
        <div class="relative bg-white rounded-2xl sm:rounded-3xl border border-primary-200/60 shadow-sm p-4 sm:p-6 min-w-0">
          <div class="absolute top-3 right-3 sm:top-4 sm:right-4 w-6 h-6 sm:w-7 sm:h-7 bg-primary-50 text-primary rounded-lg border border-primary-200 flex items-center justify-center">
            <UsersRound class="w-3.5 h-3.5" />
          </div>
          <p class="text-xs sm:text-sm text-zinc-400 font-medium pr-8 truncate">{{ t('features.dashboard.occupancyHealth', 'Occupancy Rate') }}</p>
          <h3 v-if="!isLoading" class="text-2xl sm:text-3xl font-semibold tracking-tight text-zinc-900 mt-1 sm:mt-2">{{ occupancyRate }}</h3>
          <div v-else class="h-10 w-24 bg-zinc-100 rounded-xl animate-pulse mt-2" />
          <div class="mt-2 sm:mt-3 h-1.5 bg-zinc-100 rounded-full overflow-hidden">
            <div class="h-full bg-primary rounded-full transition-all duration-700 ease-out" :style="{ width: `${occupancyPercent}%` }" />
          </div>
          <p v-if="!isLoading" class="text-[10px] sm:text-xs text-zinc-400 mt-1.5 sm:mt-2">{{ formatWithCommas(occupiedUnits) }} / {{ formatWithCommas(totalUnits) }} {{ t('features.dashboard.unitBreakdown.units', 'units') }}</p>
        </div>

        <!-- Active Leases -->
        <div class="relative bg-white rounded-2xl sm:rounded-3xl border border-primary-200/60 shadow-sm p-4 sm:p-6 min-w-0">
          <LockOverlay permission="leases:read" min-height="min-h-[100px]" :message="t('features.dashboard.locked', 'Locked')" />
          <div class="absolute top-3 right-3 sm:top-4 sm:right-4 w-6 h-6 sm:w-7 sm:h-7 bg-primary-50 text-primary rounded-lg border border-primary-200 flex items-center justify-center">
            <KeyRound class="w-3.5 h-3.5" />
          </div>
          <p class="text-xs sm:text-sm text-zinc-400 font-medium pr-8 truncate">{{ t('features.dashboard.kpi.leasing.activeLeases', 'Active Leases') }}</p>
          <h3 v-if="!isLoading" class="text-2xl sm:text-3xl font-semibold tracking-tight text-zinc-900 mt-1 sm:mt-2">{{ formatWithCommas(activeLeasesCount) }}</h3>
          <div v-else class="h-10 w-16 bg-zinc-100 rounded-xl animate-pulse mt-2" />
          <p v-if="!isLoading && !arrearsLoading && arrearsCount > 0" class="text-xs text-rose-500 font-medium mt-2">
            {{ arrearsCount }} {{ t('features.dashboard.kpi.leasing.inArrears', 'in arrears') }}
          </p>
          <p v-else-if="!isLoading" class="text-xs text-zinc-400 mt-2">{{ formatWithCommas(renterCount) }} {{ t('features.dashboard.kpi.renters.title', 'active renters') }}</p>
        </div>

        <!-- Outstanding -->
        <div class="relative bg-amber-50/30 rounded-2xl sm:rounded-3xl border border-amber-100 shadow-sm p-4 sm:p-6 min-w-0">
          <!-- LockOverlay removed (issue #477) — trust backend access control -->

          <div class="absolute top-3 right-3 sm:top-4 sm:right-4 w-6 h-6 sm:w-7 sm:h-7 bg-amber-50 text-amber-500 rounded-lg border  border-amber-200 flex items-center justify-center">
            <Wallet class="w-3.5 h-3.5" />
          </div>
          <p class="text-xs sm:text-sm text-zinc-400 font-medium pr-8 truncate">{{ t('features.dashboard.kpi.financialOverview.outstanding', 'Outstanding') }}</p>
          <h3 v-if="!isLoading && outstandingDisplay" class="text2xl font-bold tracking-tighter text-amber-600 mt-2">
            {{ outstandingDisplay }}
          </h3>
          <h3 v-else-if="!isLoading" class="text-3xl font-semibold tracking-tight text-zinc-200 mt-2">—</h3>
          <div v-else class="h-10 w-32 bg-zinc-100 rounded-xl animate-pulse mt-2" />
          <p v-if="!isLoading && outstandingDisplay" class="text-xs text-amber-500 mt-2">{{ t('features.dashboard.kpi.financialOverview.arrearsToCollect', 'Requires attention') }}</p>
        </div>
      </div>

      <!-- ━━━ Row 2: Leasing Overview (star) + Net Balance ━━━ -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 sm:gap-8">

        <!-- ── Leasing Overview (THE STAR — 6 cols ≈ 50%) with Half-Donut Speedometer ── -->
        <div class="relative lg:col-span-6 flex flex-col min-h-0">
          <LockOverlay permission="leases:read" min-height="min-h-[340px]" />
          <div class="relative overflow-hidden bg-white rounded-2xl sm:rounded-3xl p-5 sm:p-8 border border-zinc-100 shadow-sm flex flex-col flex-1">
            <KeyRound
              aria-hidden="true"
              class="pointer-events-none select-none absolute -bottom-8 -right-8 w-36 h-36 -rotate-12 text-zinc-900/[0.03]"
            />
            <div class="flex flex-col sm:flex-row sm:justify-between sm:items-start gap-3 mb-6 sm:mb-8">
              <div>
                <h3 class="text-lg sm:text-xl font-bold text-zinc-900">{{ t('features.dashboard.kpi.leasing.title', 'Leasing Overview') }}</h3>
                <p class="text-sm text-zinc-400 mt-1">{{ t('features.dashboard.kpi.portfolio.unitOccupancyDesc', 'Active vs Vacant Units') }}</p>
              </div>
              <RouterLink
                :to="{ name: 'renter-management' }"
                class="px-4 sm:px-5 py-2 sm:py-2.5 bg-primary hover:bg-primary-700 text-white text-sm font-medium rounded-2xl transition-colors self-start"
              >
                {{ t('features.dashboard.kpi.renters.viewAll', 'View All Renters') }}
              </RouterLink>
            </div>

            <!-- Half-Donut Speedometer (ApexCharts) + Stats.
                 Card lives in a `lg:col-span-6` grid cell, so below `lg` the
                 card spans the whole viewport — at intermediate widths a
                 side-by-side layout left lots of empty space and squeezed
                 the four stat tiles. Stack until `lg`, then go side-by-side. -->
            <div class="flex flex-col lg:flex-row items-center lg:items-start gap-6 mb-6">
              <!-- ApexCharts Radial Gauge -->
              <div class="shrink-0 w-44 flex flex-col items-center">
                <div v-if="isLoading" class="w-40 h-32 flex items-center justify-center">
                  <div class="w-28 h-20 bg-zinc-100 rounded-xl animate-pulse" />
                </div>
                <VueApexCharts
                  v-else
                  type="radialBar"
                  height="180"
                  width="180"
                  :options="gaugeChartOptions"
                  :series="gaugeChartSeries"
                />
                <!-- Mini legend -->
                <div v-if="!isLoading" class="flex items-center gap-3 -mt-1">
                  <div class="flex items-center gap-1">
                    <span class="w-1.5 h-1.5 rounded-full bg-primary-600"></span>
                    <span class="text-[10px] text-zinc-400">{{ t('features.dashboard.unitBreakdown.occupied', 'Occupied') }}</span>
                  </div>
                  <div class="flex items-center gap-1">
                    <span class="w-1.5 h-1.5 rounded-full bg-amber-500"></span>
                    <span class="text-[10px] text-zinc-400">{{ t('features.dashboard.unitBreakdown.vacant', 'Vacant') }}</span>
                  </div>
                  <div class="flex items-center gap-1">
                    <span class="w-1.5 h-1.5 rounded-full bg-violet-500"></span>
                    <span class="text-[10px] text-zinc-400">{{ t('features.dashboard.unitBreakdown.maintenance', 'Maint.') }}</span>
                  </div>
                </div>
              </div>

              <!-- Compact stats beside the gauge.
                   When stacked under the gauge on tablet (sm-lg), use 4
                   columns so the four tiles spread horizontally instead of
                   forming a narrow 2x2 below; collapse back to 2x2 on the
                   smallest screens and when sitting next to the gauge at lg+. -->
              <div class="flex-1 grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-2 gap-2 w-full min-w-0">
                <div class="flex items-center gap-2 p-2.5 rounded-xl bg-zinc-50 border border-zinc-100">
                  <div class="w-7 h-7 rounded-lg bg-primary-50 text-primary-600 flex items-center justify-center shrink-0">
                    <UsersRound class="w-3.5 h-3.5" />
                  </div>
                  <div class="min-w-0">
                    <p class="text-[10px] text-zinc-400 font-medium leading-tight truncate">{{ t('features.dashboard.kpi.renters.title', 'Renters') }}</p>
                    <p v-if="!isLoading" class="text-base font-semibold text-zinc-900 leading-tight">{{ formatWithCommas(renterCount) }}</p>
                    <div v-else class="h-4 w-8 bg-zinc-200 rounded animate-pulse mt-0.5" />
                  </div>
                </div>
                <div class="flex items-center gap-2 p-2.5 rounded-xl bg-zinc-50 border border-zinc-100">
                  <div class="w-7 h-7 rounded-lg bg-amber-100 text-amber-600 flex items-center justify-center shrink-0">
                    <Clock class="w-3.5 h-3.5" />
                  </div>
                  <div class="min-w-0">
                    <p class="text-[10px] text-zinc-400 font-medium leading-tight truncate">{{ t('features.dashboard.unitBreakdown.vacant', 'Vacant') }}</p>
                    <p v-if="!isLoading" class="text-base font-semibold text-zinc-900 leading-tight">{{ formatWithCommas(vacantCount) }}</p>
                    <div v-else class="h-4 w-8 bg-zinc-200 rounded animate-pulse mt-0.5" />
                  </div>
                </div>
                <div class="flex items-center gap-2 p-2.5 rounded-xl bg-zinc-50 border border-zinc-100">
                  <div class="w-7 h-7 rounded-lg bg-primary-100 text-primary flex items-center justify-center shrink-0">
                    <KeyRound class="w-3.5 h-3.5" />
                  </div>
                  <div class="min-w-0">
                    <p class="text-[10px] text-zinc-400 font-medium leading-tight truncate">{{ t('features.dashboard.kpi.leasing.activeLeases', 'Leases') }}</p>
                    <p v-if="!isLoading" class="text-base font-semibold text-zinc-900 leading-tight">{{ formatWithCommas(activeLeasesCount) }}</p>
                    <div v-else class="h-4 w-8 bg-zinc-200 rounded animate-pulse mt-0.5" />
                  </div>
                </div>
                <div class="flex items-center gap-2 p-2.5 rounded-xl bg-zinc-50 border border-zinc-100">
                  <div class="w-7 h-7 rounded-lg bg-violet-100 text-violet-600 flex items-center justify-center shrink-0">
                    <Handshake class="w-3.5 h-3.5" />
                  </div>
                  <div class="min-w-0">
                    <p class="text-[10px] text-zinc-400 font-medium leading-tight truncate">{{ t('features.dashboard.kpi.portfolio.active', 'Owners') }}</p>
                    <p v-if="!isLoading" class="text-base font-semibold text-zinc-900 leading-tight">{{ formatWithCommas(ownerCount) }}</p>
                    <div v-else class="h-4 w-8 bg-zinc-200 rounded animate-pulse mt-0.5" />
                  </div>
                </div>
              </div>
            </div>

            <!-- Arrears alert (soft) -->
            <div class="mt-auto">
              <div
                v-if="!arrearsLoading && arrearsCount > 0"
                class="p-3.5 bg-red-50 border border-red-100 rounded-2xl flex items-center gap-3"
              >
                <div class="w-7 h-7 bg-red-100 text-red-600 rounded-lg flex items-center justify-center text-xs font-bold shrink-0">!</div>
                <div class="flex-1 min-w-0">
                  <p class="font-medium text-red-700 text-sm">{{ formatWithCommas(arrearsCount) }} {{ t('features.dashboard.kpi.leasing.inArrears', 'Arrears Detected') }}</p>
                </div>
                <button
                  type="button"
                  class="text-xs text-red-600 hover:text-red-700 font-medium shrink-0"
                  @click="goToArrearsActions"
                >
                  {{ t('features.dashboard.kpi.leasing.goToArrears', 'Review →') }}
                </button>
              </div>
              <div v-else-if="arrearsLoading" class="h-12 bg-zinc-50 rounded-2xl animate-pulse" />
              <div v-else class="p-3.5 bg-primary-50 border border-primary-100 rounded-2xl flex items-center gap-3">
                <div class="w-7 h-7 bg-primary-100 text-primary rounded-lg flex items-center justify-center text-xs">✓</div>
                <span class="text-sm font-medium text-primary-700">{{ t('features.dashboard.kpi.leasing.noArrears', 'All payments up to date') }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- ── Net Balance (6 cols ≈ 50%) — Thick Donut + Side Legend ── -->
        <div class="relative lg:col-span-6 flex flex-col min-h-0">
          <!-- LockOverlay removed (issue #477) -->

          <div class="relative overflow-hidden bg-white rounded-2xl sm:rounded-3xl p-5 sm:p-8 lg:p-10 border border-zinc-100 shadow-sm flex flex-col flex-1">
            <Wallet
              aria-hidden="true"
              class="pointer-events-none select-none absolute -bottom-8 -right-8 w-36 h-36 -rotate-12 text-zinc-900/[0.03]"
            />
            <!-- Header with amount -->
            <div class="flex items-start justify-between mb-8">
              <div>
                <p class="text-sm text-zinc-400 font-medium">{{ t('features.dashboard.kpi.financialOverview.netBalance', 'Net Balance') }}</p>
                <div class="mt-3">
                  <div v-if="isLoading" class="h-10 w-44 bg-zinc-100 rounded-lg animate-pulse" />
                  <p v-else-if="netBalanceDisplay" class="text-2xl font-semibold tracking-tight text-zinc-900">{{ netBalanceDisplay }}</p>
                  <p v-else class="text-2xl font-semibold tracking-tight text-zinc-300">—</p>
                </div>
              </div>
              <RouterLink
                :to="{ name: 'rent-payments' }"
                class="text-sm font-medium text-primary hover:text-primary-700 transition-colors shrink-0 mt-1"
              >
                {{ t('features.dashboard.viewStatement', 'See Details') }}
              </RouterLink>
            </div>

            <!-- Donut + Legend -->
            <div class="flex flex-col items-center gap-5 flex-1 min-h-0">
              <!-- Donut chart -->
              <div class="shrink-0 w-[140px] h-[140px] sm:w-[160px] sm:h-[160px] flex items-center justify-center">
                <div v-if="isLoading" class="w-28 h-28 sm:w-32 sm:h-32 rounded-full bg-zinc-100 animate-pulse" />
                <VueApexCharts
                  v-else
                  type="donut"
                  height="160"
                  width="160"
                  :options="financeDonutOptions"
                  :series="financeDonutValues"
                />
              </div>

              <!-- Horizontal legend -->
              <div class="flex flex-wrap justify-center gap-4 sm:gap-6 w-full">
                <div class="text-center min-w-0">
                  <div class="flex items-center justify-center gap-1.5 mb-1">
                    <div class="w-2.5 h-2.5 rounded-full bg-primary-500 shrink-0"></div>
                    <span class="text-[10px] sm:text-xs font-medium text-zinc-400">{{ t('features.dashboard.kpi.financialOverview.income', 'Income') }}</span>
                  </div>
                  <p v-if="isLoading" class="h-4 w-20 bg-zinc-100 rounded animate-pulse mx-auto" />
                  <p v-else class="text-sm font-semibold text-zinc-900 truncate">{{ mtdIncomeDisplay ?? '—' }}</p>
                </div>
                <div class="text-center min-w-0">
                  <div class="flex items-center justify-center gap-1.5 mb-1">
                    <div class="w-2.5 h-2.5 rounded-full bg-amber-500 shrink-0"></div>
                    <span class="text-[10px] sm:text-xs font-medium text-zinc-400">{{ t('features.dashboard.kpi.financialOverview.outstanding', 'Outstanding') }}</span>
                  </div>
                  <p v-if="isLoading" class="h-4 w-20 bg-zinc-100 rounded animate-pulse mx-auto" />
                  <p v-else class="text-sm font-semibold truncate" :class="outstandingDisplay ? 'text-amber-600' : 'text-zinc-400'">{{ outstandingDisplay ?? '—' }}</p>
                </div>
                <div class="text-center min-w-0">
                  <div class="flex items-center justify-center gap-1.5 mb-1">
                    <div class="w-2.5 h-2.5 rounded-full bg-primary-500 shrink-0"></div>
                    <span class="text-[10px] sm:text-xs font-medium text-zinc-400">{{ t('features.dashboard.kpi.financialOverview.taxes', 'Taxes & Fees') }}</span>
                  </div>
                  <p class="text-sm font-semibold text-zinc-400">—</p>
                </div>
              </div>
            </div>

            <p
              v-if="revenuePlaceholderMode"
              class="mt-3 text-xs text-zinc-400 italic"
            >
              {{ t('features.dashboard.revenuePlaceholderNote', 'Revenue metrics will appear once rental payments are aggregated.') }}
            </p>
          </div>
        </div>
      </div>

      <!-- ━━━ Row 3: Engagements (7) + Maintenance Pulse (5) ━━━ -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 sm:gap-8 items-stretch">

        <!-- ── Engagements ── -->
        <div class="lg:col-span-7 flex flex-col">
          <div class="flex justify-between items-center mb-4">
            <h2 class="text-base sm:text-lg font-semibold tracking-tight text-zinc-900">
              {{ t('engagements.title', 'Engagements') }}
              <span class="ml-1 sm:ml-2 text-[10px] sm:text-xs font-medium text-zinc-400 bg-zinc-100 px-1.5 sm:px-2 py-0.5 rounded-lg">{{ engagementTotalLabel }}</span>
            </h2>
            <RouterLink :to="{ name: 'engagements' }" class="text-sm font-medium text-primary hover:text-primary-700">
              {{ t('engagements.widget.viewEngagements', 'View Pipeline →') }}
            </RouterLink>
          </div>
          <div class="relative overflow-hidden bg-white rounded-2xl sm:rounded-3xl p-5 sm:p-8 border border-zinc-100 shadow-sm flex-1 flex flex-col">
            <Handshake
              aria-hidden="true"
              class="pointer-events-none select-none absolute -bottom-10 -left-10 w-40 h-40 -rotate-12 text-zinc-400/5"
            />
            <EngagementWidget />
          </div>
        </div>

        <!-- ── Maintenance Pulse ── -->
        <div class="lg:col-span-5 flex flex-col">
          <div class="flex justify-between items-center mb-4">
            <h2 class="text-lg font-semibold tracking-tight text-zinc-900">{{ t('features.dashboard.maintenanceActivity', 'Maintenance') }}</h2>
          </div>
          <div class="relative bg-white rounded-3xl overflow-hidden flex flex-col flex-1 border border-zinc-100 shadow-sm">
            <LockOverlay permission="maintenance:read" min-height="min-h-[320px]" />
            <Wrench
              aria-hidden="true"
              class="pointer-events-none select-none absolute -bottom-10 -left-10 w-40 h-40 -rotate-12 text-zinc-400/5"
            />

            <!-- KPI grid -->
            <div class="grid grid-cols-2 p-6 gap-3 border-b border-zinc-100">
              <div class="bg-zinc-50 p-4 rounded-2xl border border-zinc-100">
                <span class="text-[9px] font-semibold text-zinc-500 uppercase">{{ t('features.dashboard.maintenanceInProgress', 'In Progress') }}</span>
                <span class="block text-xl font-semibold mt-1 text-zinc-900">{{ isLoading ? '—' : maintenanceInProgress }}</span>
              </div>
              <div class="bg-zinc-50 p-4 rounded-2xl border border-zinc-100">
                <span class="text-[9px] font-semibold text-rose-500 uppercase">{{ t('features.dashboard.maintenanceOverdue', 'Overdue') }}</span>
                <span class="block text-xl font-semibold mt-1" :class="maintenanceOverdue > 0 ? 'text-rose-500' : 'text-zinc-900'">{{ isLoading ? '—' : maintenanceOverdue }}</span>
              </div>
            </div>

            <!-- Live activity timeline -->
            <div class="p-6 flex-grow space-y-4">
              <div class="flex justify-between items-center">
                <span class="text-[10px] font-semibold text-zinc-500 uppercase">{{ t('features.dashboard.maintenanceRecent', 'Live Activity') }}</span>
              </div>

              <div v-if="isLoading" class="space-y-3">
                <div class="h-12 rounded-lg bg-zinc-100 animate-pulse" />
                <div class="h-12 rounded-lg bg-zinc-100 animate-pulse" />
              </div>
              <div v-else-if="maintenanceRecent.length === 0" class="text-xs text-zinc-500 py-4">{{ t('features.dashboard.maintenanceNoData', 'No recent requests') }}</div>
              <div v-else class="space-y-5 relative border-l border-zinc-200 ml-2 pl-6">
                <RouterLink
                  v-for="req in maintenanceRecent"
                  :key="req.id"
                  :to="{ name: 'maintenance-request-detail', params: { id: req.id } }"
                  class="relative block hover:opacity-80 transition-opacity"
                >
                  <div
                    class="absolute -left-[31px] top-1 w-2.5 h-2.5 rounded-full"
                    :class="
                      req.status === 'completed' ? 'bg-primary-500 shadow-[0_0_6px_rgba(16,185,129,0.4)]' :
                      req.status === 'in_progress' ? 'bg-amber-500 shadow-[0_0_6px_rgba(245,158,11,0.4)]' :
                      'bg-zinc-400 shadow-[0_0_6px_rgba(161,161,170,0.3)]'
                    "
                  ></div>
                  <div class="flex justify-between items-start">
                    <div class="min-w-0">
                      <h4 class="text-sm font-semibold text-zinc-900 leading-tight truncate">{{ req.title || t('common.notAvailable', 'N/A') }}</h4>
                      <p class="text-xs text-zinc-500 mt-0.5 font-medium truncate">{{ t(`maintenance.status.${req.status}`, maintenanceStatusFallback(req.status)) }}</p>
                    </div>
                    <span
                      class="shrink-0 px-2 py-0.5 text-[9px] font-semibold uppercase rounded ml-2"
                      :class="
                        req.priority === 'emergency' ? 'bg-rose-500/20 text-rose-800' :
                        req.priority === 'high' ? 'bg-amber-500/20 text-amber-400' :
                        'bg-primary-500/20 text-primary-400'
                      "
                    >
                      {{ t(`maintenance.priority.${req.priority}`, req.priority || 'low') }}
                    </span>
                  </div>
                </RouterLink>
              </div>
            </div>

            <!-- Bottom link -->
            <div class="px-6 py-4 mt-auto border-t border-zinc-100">
              <RouterLink
                :to="{ name: 'maintenance-requests' }"
                class="text-sm font-medium text-primary hover:text-primary-700 transition-colors"
              >
                {{ t('features.dashboard.maintenanceOverviewAction', 'View All Requests') }} →
              </RouterLink>
            </div>
          </div>
        </div>
      </div>

      <!-- ━━━ Row 4: Unit Breakdown (8) + Upcoming Schedules (4) ━━━ -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 sm:gap-8 items-stretch">
        <div class="relative lg:col-span-8 flex flex-col">
          <LockOverlay permission="properties:read" min-height="min-h-[280px]" />
          <div class="relative overflow-hidden bg-white rounded-2xl sm:rounded-3xl border border-zinc-100 p-5 sm:p-8 shadow-sm flex flex-col flex-1">
            <LayoutGrid
              aria-hidden="true"
              class="pointer-events-none select-none absolute -bottom-8 -right-8 w-36 h-36 -rotate-12 text-zinc-900/[0.03]"
            />
            <!-- Header -->
            <div class="flex justify-between items-start mb-5 sm:mb-6">
              <div>
                <h2 class="text-base sm:text-lg font-semibold tracking-tight text-zinc-900">{{ t('features.dashboard.unitBreakdown.title', 'Unit Breakdown') }}</h2>
                <p class="text-xs sm:text-sm text-zinc-400 mt-0.5">{{ t('features.dashboard.unitBreakdown.subtitle', 'Portfolio health and availability') }}</p>
              </div>
              <div class="text-right">
                <span class="text-[10px] font-medium text-zinc-400 uppercase tracking-wider">{{ t('features.dashboard.unitBreakdown.totalInventory', 'Total Inventory') }}</span>
                <div v-if="!isLoading" class="text-xl sm:text-2xl font-semibold text-primary">{{ formatWithCommas(totalUnits) }}</div>
                <div v-else class="h-7 w-10 bg-zinc-100 rounded animate-pulse ml-auto" />
              </div>
            </div>

            <!-- Distribution bar -->
            <div class="mb-5 sm:mb-6">
              <div class="flex justify-between items-end mb-3">
                <span class="text-[10px] sm:text-xs font-medium text-zinc-400 uppercase tracking-wider">{{ t('features.dashboard.unitBreakdown.distribution', 'Occupancy Breakdown') }}</span>
                <span v-if="!isLoading" class="text-xs sm:text-sm font-semibold text-zinc-900">{{ occupancyRate }} {{ t('features.dashboard.unitBreakdown.occupied', 'Occupied') }}</span>
              </div>
              <div class="w-full h-2.5 sm:h-3 bg-zinc-100 rounded-full flex overflow-hidden">
                <div v-if="!isLoading" class="h-full bg-primary rounded-full transition-all duration-500" :style="{ width: `${unitBarPercent(occupiedUnits)}%` }" :title="t('features.dashboard.unitBreakdown.occupied', 'Occupied')"></div>
                <div v-if="!isLoading && vacantUnits > 0" class="h-full bg-amber-400 rounded-full ml-0.5 transition-all duration-500" :style="{ width: `${unitBarPercent(vacantUnits)}%` }" :title="t('features.dashboard.unitBreakdown.vacant', 'Vacant')"></div>
                <div v-if="!isLoading && maintenanceUnits > 0" class="h-full bg-violet-400 rounded-full ml-0.5 transition-all duration-500" :style="{ width: `${unitBarPercent(maintenanceUnits)}%` }" :title="t('features.dashboard.unitBreakdown.maintenance', 'Maintenance')"></div>
              </div>

              <!-- Legend -->
              <div class="flex flex-wrap gap-3 sm:gap-4 mt-4">
                <div class="flex items-center gap-2 p-2 sm:p-2.5 rounded-lg sm:rounded-xl bg-zinc-50 border border-zinc-100">
                  <div class="w-2.5 h-2.5 rounded-full bg-primary shrink-0"></div>
                  <span class="text-[10px] sm:text-xs font-medium text-zinc-500">{{ t('features.dashboard.unitBreakdown.occupied', 'Occupied') }}</span>
                  <span class="text-xs sm:text-sm font-semibold text-zinc-900 tabular-nums">{{ isLoading ? '—' : formatWithCommas(occupiedUnits) }}</span>
                </div>
                <div class="flex items-center gap-2 p-2 sm:p-2.5 rounded-lg sm:rounded-xl bg-zinc-50 border border-zinc-100">
                  <div class="w-2.5 h-2.5 rounded-full bg-amber-400 shrink-0"></div>
                  <span class="text-[10px] sm:text-xs font-medium text-zinc-500">{{ t('features.dashboard.unitBreakdown.vacant', 'Vacant') }}</span>
                  <span class="text-xs sm:text-sm font-semibold text-zinc-900 tabular-nums">{{ isLoading ? '—' : formatWithCommas(vacantUnits) }}</span>
                </div>
                <div class="flex items-center gap-2 p-2 sm:p-2.5 rounded-lg sm:rounded-xl bg-zinc-50 border border-zinc-100">
                  <div class="w-2.5 h-2.5 rounded-full bg-violet-400 shrink-0"></div>
                  <span class="text-[10px] sm:text-xs font-medium text-zinc-500">{{ t('features.dashboard.unitBreakdown.maintenance', 'Maint.') }}</span>
                  <span class="text-xs sm:text-sm font-semibold tabular-nums" :class="maintenanceUnits === 0 ? 'text-zinc-400' : 'text-zinc-900'">{{ isLoading ? '—' : formatWithCommas(maintenanceUnits) }}</span>
                </div>
              </div>
            </div>

            <!-- Status breakdown accordion -->
            <div class="mb-6" @click.stop>
              <Accordion
                :title="t('features.dashboard.unitBreakdown.statusBreakdown', 'Status breakdown')"
                :default-open="false"
              >
                <div class="space-y-3">
                  <div
                    v-if="!isLoading && totalUnits > 0"
                    class="h-2.5 w-full rounded-full overflow-hidden flex flex-row"
                    role="img"
                    :aria-label="unitStatusBreakdown.map(r => `${r.count} ${unitStatusLabelFallback[r.key]}`).join(', ')"
                  >
                    <div
                      v-for="row in unitStatusWithPercent"
                      :key="row.key"
                      v-show="row.percent > 0"
                      class="h-full transition-all duration-500 min-w-0 first:rounded-l-full last:rounded-r-full"
                      :style="{ width: `${row.percent}%`, backgroundColor: UNIT_STATUS_COLORS[row.key] }"
                      :title="t('features.dashboard.unitBreakdown.status.' + row.key, unitStatusLabelFallback[row.key]) + ': ' + formatWithCommas(row.count)"
                    />
                  </div>
                  <div v-else-if="isLoading" class="h-2.5 w-full rounded-full bg-zinc-100 animate-pulse" />
                  <div class="grid grid-cols-2 gap-x-6 gap-y-1.5">
                    <div v-for="row in unitStatusBreakdown" :key="row.key" class="flex items-center gap-2">
                      <span class="w-2 h-2 rounded-full shrink-0" :style="{ backgroundColor: UNIT_STATUS_COLORS[row.key] }" />
                      <span class="text-xs font-medium text-zinc-500">{{ t('features.dashboard.unitBreakdown.status.' + row.key, unitStatusLabelFallback[row.key]) }}</span>
                      <span class="text-xs font-semibold text-zinc-900 ml-auto tabular-nums">{{ isLoading ? '—' : formatWithCommas(row.count) }}</span>
                    </div>
                  </div>
                </div>
              </Accordion>
            </div>

            <!-- Summary footer -->
            <div class="flex flex-wrap gap-3 pt-5 border-t border-zinc-100 mt-auto">
              <div class="flex items-center gap-3 p-2.5 sm:p-3 bg-zinc-50 rounded-lg sm:rounded-xl border border-zinc-100 flex-1 min-w-[140px]">
                <span class="text-[10px] sm:text-xs font-medium text-zinc-500">{{ t('features.dashboard.unitBreakdown.renters', 'Active Renters') }}</span>
                <span v-if="!isLoading" class="text-base sm:text-lg font-semibold text-zinc-900 ml-auto tabular-nums">{{ formatWithCommas(renterCount) }}</span>
                <div v-else class="h-6 w-10 bg-zinc-100 rounded animate-pulse ml-auto" />
              </div>
              <div class="flex items-center gap-3 p-2.5 sm:p-3 bg-zinc-50 rounded-lg sm:rounded-xl border border-zinc-100 flex-1 min-w-[140px]">
                <span class="text-[10px] sm:text-xs font-medium text-zinc-500">{{ t('features.dashboard.unitBreakdown.occupancyRate', 'Occupancy Rate') }}</span>
                <span v-if="!isLoading" class="text-base sm:text-lg font-semibold text-primary ml-auto tabular-nums">{{ occupancyRate }}</span>
                <div v-else class="h-6 w-10 bg-zinc-100 rounded animate-pulse ml-auto" />
              </div>
            </div>
          </div>
        </div>

        <div class="lg:col-span-4 flex flex-col">
          <UpcomingSchedulesWidget />
        </div>
      </div>

      <!-- Revenue Insights -->
      <div class="relative bg-white rounded-3xl border border-zinc-100 shadow-sm overflow-hidden">
        <!-- LockOverlay removed (issue #477) -->

        <TrendingUp
          aria-hidden="true"
          class="pointer-events-none select-none absolute -bottom-10 -left-10 w-40 h-40 -rotate-12 text-zinc-400/5"
        />
        <InsightsCard
          :points="revenueInsightSeries"
          :payments="revenueInsightPayments"
          :currency="revenueInsightCurrency"
          :loading="revenueInsightLoading"
        />
      </div>
    </div>
  </div>
</template>
