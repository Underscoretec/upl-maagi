<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter, RouterLink } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import VueApexCharts from 'vue3-apexcharts'
import { useFormatting } from '@/composables/useFormatting'
import { useAuthStore } from '@/stores/auth'
import { ownerApi } from '@/services/ownerApi'
import { propertyApi } from '@/services/propertyApi'
import { documentApi } from '@/services/documentApi'
import type { Owner } from '@/types/owner'
import type { Property } from '@/types'
import { PropertyStatus } from '@/types/property'
import {
  Home,
  Wrench,
  Receipt,
  FileBarChart,
  TrendingUp,
  Eye,
  ChevronLeft,
  ChevronRight,
  AlertTriangle,
  MessageSquare,
  Handshake,
  Activity,
  CreditCard,
} from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import PageHeader from '@/components/ui/PageHeader.vue'

const router = useRouter()
const { t } = useTranslation()
const { date } = useFormatting()
const authStore = useAuthStore()

const owner = ref<Owner | null>(null)
const properties = ref<Property[]>([])
/** Full list for stats (rented/available) and lease/maintenance filtering; fetched once with high limit */
const allPropertiesForStats = ref<Property[]>([])
const totalPropertiesCount = ref(0)
const propertiesCurrentPage = ref(1)
const propertiesPageSize = ref(6)
const isLoadingProperties = ref(false)
type OwnerMaintenanceItem = {
  id: string
  title: string
  status: string
  priority: string
  property_name?: string
  requested_date?: string
}
const maintenanceRequests = ref<OwnerMaintenanceItem[]>([])
const maintenanceAccessible = ref(false)
const financialSummary = ref<any>(null)
const financialAccessible = ref(false)
const statements = ref<{ id: string; statement_number?: string; title?: string; status?: string; issued_date?: string }[]>([])
const isLoading = ref(true)

// New: backend data sources
type AnalyticsData = {
  revenue_trend: Array<{ month: string; value: number }>
  occupancy_trend: Array<{ month: string; value: number }>
  total_properties: number
  total_units: number
  occupied_units: number
  available_units: number
  occupancy_rate: number
  monthly_revenue: number
  collection_rate: number
  currency?: string
}
const analytics = ref<AnalyticsData | null>(null)
const analyticsAccessible = ref(false)

type ActivityItem = {
  id: string
  activity_type?: string
  activity_title?: string
  activity_description?: string
  severity?: string
  created_at?: string
}
const recentActivities = ref<ActivityItem[]>([])
const urgentActivities = ref<ActivityItem[]>([])

type EngagementItem = {
  id: string
  engagement_type?: string
  status?: string
  start_date?: string
  end_date?: string
  fee_type?: string
  fee_value?: number
  properties_count?: number
}
const engagements = ref<EngagementItem[]>([])

type OverduePaymentItem = {
  id?: string
  amount?: number | { amount: number; currency: string }
  due_date?: string
  property_name?: string
  tenant_name?: string
  days_overdue?: number
}
const overduePayments = ref<OverduePaymentItem[]>([])
const unreadMessages = ref(0)

const breadcrumbItems = computed(() => [
  { label: t('owner.dashboard.title', 'My Dashboard') }
])

// Computed owner name (from owner record or auth user)
const ownerName = computed(() => {
  if (!owner.value) {
    const u = authStore.user
    if (u?.firstName != null || u?.lastName != null) return [u?.firstName, u?.lastName].filter(Boolean).join(' ') || ''
    if ((u as any)?.first_name != null || (u as any)?.last_name != null) return [(u as any).first_name, (u as any).last_name].filter(Boolean).join(' ') || ''
    return u?.email ?? ''
  }
  if (owner.value.owner_type === 'company' && owner.value.company_name) return owner.value.company_name
  return `${owner.value.first_name} ${owner.value.last_name}`
})

// Computed stats: total from API; rented/available from full stats list
const stats = computed(() => {
  const totalProperties = totalPropertiesCount.value
  const rentedProperties = allPropertiesForStats.value.filter(
    (p) => p.property_status === PropertyStatus.RENTED || (p.property_status && String(p.property_status).toLowerCase() === 'rented')
  ).length
  const availableProperties = allPropertiesForStats.value.filter(
    (p) => p.property_status === PropertyStatus.AVAILABLE || (p.property_status && String(p.property_status).toLowerCase() === 'available')
  ).length
  const totalRevenue =
    financialSummary.value?.total_revenue ??
    financialSummary.value?.income?.total?.amount ??
    0
  const pendingPayments =
    financialSummary.value?.pending ??
    financialSummary.value?.expenses?.total?.amount ??
    0

  return {
    totalProperties,
    rentedProperties,
    availableProperties,
    totalRevenue,
    pendingPayments,
  }
})

const propertiesTotalPages = computed(() =>
  Math.max(1, Math.ceil(totalPropertiesCount.value / propertiesPageSize.value))
)

const goToPropertiesPage = (page: number) => {
  const p = Math.max(1, Math.min(page, propertiesTotalPages.value))
  if (p !== propertiesCurrentPage.value) propertiesCurrentPage.value = p
}

function getPropertiesPageNumbers(): (number | string)[] {
  const total = propertiesTotalPages.value
  const current = propertiesCurrentPage.value
  if (total <= 7) {
    return Array.from({ length: total }, (_, i) => i + 1)
  }
  if (current <= 4) {
    return [1, 2, 3, 4, 5, '…', total]
  }
  if (current >= total - 3) {
    return [1, '…', total - 4, total - 3, total - 2, total - 1, total]
  }
  return [1, '…', current - 1, current, current + 1, '…', total]
}

async function fetchPropertiesPage(ownerId: string) {
  isLoadingProperties.value = true
  try {
    const response = await propertyApi.getPropertiesByOwner(
      ownerId,
      propertiesCurrentPage.value,
      propertiesPageSize.value
    )
    properties.value = response.data?.properties ?? []
    totalPropertiesCount.value = response.data?.total ?? 0
  } catch (error) {
    console.error('Failed to load properties page:', error)
    properties.value = []
    totalPropertiesCount.value = 0
  } finally {
    isLoadingProperties.value = false
  }
}

// Resolve owner id from /owners/me/home (owner_profile.id) so document list uses same owner as backend; fallback metadata.owner_id or user.id.
const loadOwnerData = async () => {
  isLoading.value = true
  statements.value = []
  try {
    const u = authStore.user
    if (!u?.id) return

    // Probe /me/home — when this succeeds, the user's auth account is properly linked
    // to an owner profile and we can call the rest of the /me/* endpoints. When it
    // fails, we fall back to email-based owner lookup and skip the /me/* endpoints
    // entirely so we don't generate noisy 404s.
    let ownerId: string
    let mePortalLinked = false
    try {
      const home = await ownerApi.getMyHome()
      ownerId = (home?.owner_profile as { id?: string } | undefined)?.id ?? ''
      mePortalLinked = Boolean(ownerId)
    } catch {
      ownerId = ''
      mePortalLinked = false
    }
    // Fallback: search owners list by email to find the real owner record
    if (!ownerId && u.email) {
      try {
        const { owners } = await ownerApi.getOwners({ search: u.email, page: 1, page_size: 10 })
        const match = owners.find(
          (o: Owner) => (o.email || '').toLowerCase() === u.email!.toLowerCase(),
        )
        if (match) ownerId = match.id
      } catch {
        // owners list not available
      }
    }
    if (!ownerId) {
      const meta = u.metadata as { owner_id?: string } | undefined
      ownerId = meta?.owner_id ?? u.id
    }

    owner.value = {
      id: ownerId,
      first_name: u.firstName ?? '',
      last_name: u.lastName ?? '',
      email: u.email ?? '',
      owner_type: 'individual',
      status: 'active',
    } as Owner

    // Stats and lease/maintenance: one fetch with high limit for counts and property IDs.
    try {
      const statsResponse = await propertyApi.getPropertiesByOwner(ownerId, 1, 500)
      allPropertiesForStats.value = statsResponse.data?.properties ?? []
    } catch (error) {
      console.error('Failed to load properties for stats:', error)
      allPropertiesForStats.value = []
    }

    // Paginated properties for the grid
    await fetchPropertiesPage(ownerId)

    // /me/* endpoints all require the auth user to be linked to an owner record.
    // If /me/home failed (mePortalLinked === false), skip them silently — calling
    // them would just produce 404 "owner not found" noise. The legacy fallback path
    // still loads properties and statements, so the dashboard renders gracefully.
    if (mePortalLinked) {
      try {
        const ownerRequests = await ownerApi.getMyMaintenance({ limit: 10 })
        maintenanceRequests.value = ownerRequests.map((r) => ({
          id: String(r.id ?? ''),
          title: String(r.title ?? ''),
          status: String(r.status ?? 'pending'),
          priority: String(r.priority ?? 'medium'),
          property_name: r.property_name ? String(r.property_name) : undefined,
          requested_date: r.requested_date ? String(r.requested_date) : undefined,
        }))
        maintenanceAccessible.value = true
      } catch (_) {
        maintenanceRequests.value = []
        maintenanceAccessible.value = false
      }

      try {
        analytics.value = await ownerApi.getMyAnalytics()
        analyticsAccessible.value = true
      } catch (_) {
        analytics.value = null
        analyticsAccessible.value = false
      }

      try {
        const recent = await ownerApi.getMyRecentActivities(8)
        recentActivities.value = recent.map((a) => ({
          id: String(a.id ?? ''),
          activity_type: a.activity_type ? String(a.activity_type) : undefined,
          activity_title: a.activity_title ? String(a.activity_title) : undefined,
          activity_description: a.activity_description ? String(a.activity_description) : undefined,
          severity: a.severity ? String(a.severity) : undefined,
          created_at: a.created_at ? String(a.created_at) : undefined,
        }))
      } catch (_) {
        recentActivities.value = []
      }

      try {
        const urgent = await ownerApi.getMyUrgentActivities()
        urgentActivities.value = urgent.map((a) => ({
          id: String(a.id ?? ''),
          activity_type: a.activity_type ? String(a.activity_type) : undefined,
          activity_title: a.activity_title ? String(a.activity_title) : undefined,
          activity_description: a.activity_description ? String(a.activity_description) : undefined,
          severity: a.severity ? String(a.severity) : undefined,
          created_at: a.created_at ? String(a.created_at) : undefined,
        }))
      } catch (_) {
        urgentActivities.value = []
      }

      try {
        const eng = await ownerApi.getMyEngagements()
        engagements.value = eng.map((e) => ({
          id: String(e.id ?? ''),
          engagement_type: e.engagement_type ? String(e.engagement_type) : undefined,
          status: e.status ? String(e.status) : undefined,
          start_date: e.start_date ? String(e.start_date) : undefined,
          end_date: e.end_date ? String(e.end_date) : undefined,
          fee_type: e.fee_type ? String(e.fee_type) : undefined,
          fee_value: typeof e.fee_value === 'number' ? e.fee_value : undefined,
          properties_count: typeof e.properties_count === 'number' ? e.properties_count : undefined,
        }))
      } catch (_) {
        engagements.value = []
      }

      try {
        const overdue = await ownerApi.getMyOverduePayments()
        overduePayments.value = overdue.map((p) => ({
          id: p.id ? String(p.id) : undefined,
          amount: p.amount as OverduePaymentItem['amount'],
          due_date: p.due_date ? String(p.due_date) : undefined,
          property_name: p.property_name ? String(p.property_name) : undefined,
          tenant_name: p.tenant_name ? String(p.tenant_name) : undefined,
          days_overdue: typeof p.days_overdue === 'number' ? p.days_overdue : undefined,
        }))
      } catch (_) {
        overduePayments.value = []
      }

      try {
        unreadMessages.value = await ownerApi.getMyUnreadMessageCount()
      } catch (_) {
        unreadMessages.value = 0
      }
    }

    // Financial summary and statements: use document API (same as Owner Financial page)
    try {
      financialSummary.value = await ownerApi.getFinancialSummary(ownerId)
      financialAccessible.value = true
    } catch (_) {
      financialAccessible.value = false
    }
    try {
      const docResp = await documentApi.listDocuments({
        document_type: 'statement',
        related_entity: `owner:${ownerId}`,
        limit: 20,
        offset: 0,
        sort_by: 'created_at',
        sort_order: 'desc',
      })
      const docs = docResp.documents ?? []
      statements.value = docs.map((d: { id?: string; document_id?: string; document_number?: string; number?: string; title?: string; status?: string; created_at?: string; generated_at?: string }) => ({
        id: d.id ?? d.document_id ?? '',
        statement_number: d.document_number ?? d.number,
        title: d.title,
        status: d.status,
        issued_date: d.created_at ?? d.generated_at,
      }))
    } catch (_) {
      statements.value = []
    }
  } catch (error) {
    console.error('Failed to load owner data:', error)
  } finally {
    isLoading.value = false
  }
}

const formatCurrency = (amount: number, currency: string = 'XOF') => {
  if (currency === 'XOF') {
    return String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  }
  const cur = currency || 'USD'
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (cur === 'XOF' || cur === 'XAF') ? `${f} FCFA` : `${f} ${cur}`
}

// Format short amount for chart axis
const formatShortAmount = (amount: number): string => {
  if (amount >= 1_000_000) return `${(amount / 1_000_000).toFixed(1)}M`
  if (amount >= 1_000) return `${(amount / 1_000).toFixed(0)}K`
  return String(Math.round(amount))
}

// Format YYYY-MM month label to short readable string
const formatMonthLabel = (ym: string): string => {
  try {
    const [y, m] = ym.split('-')
    const dt = new Date(Number(y), Number(m) - 1, 1)
    return dt.toLocaleDateString(undefined, { month: 'short' })
  } catch {
    return ym
  }
}

// Severity → color for activity dots
const severityColor = (sev?: string): string => {
  switch ((sev || '').toLowerCase()) {
    case 'error': return 'bg-rose-500'
    case 'warning': return 'bg-amber-500'
    case 'success': return 'bg-emerald-500'
    default: return 'bg-primary'
  }
}

// Engagement fee display: "10% commission" or "50,000 / month"
const engagementFee = (e: EngagementItem): string => {
  if (e.fee_value == null) return ''
  if (e.fee_type === 'percentage') return `${e.fee_value}%`
  return formatCurrency(e.fee_value)
}

// Chart: revenue + occupancy 6-month dual series
const hasChartData = computed(() => {
  if (!analytics.value) return false
  const r = analytics.value.revenue_trend ?? []
  const o = analytics.value.occupancy_trend ?? []
  return r.length > 0 || o.length > 0
})

const chartCategories = computed(() => {
  const points = analytics.value?.revenue_trend ?? analytics.value?.occupancy_trend ?? []
  return points.map((p) => formatMonthLabel(p.month))
})

const chartSeries = computed(() => {
  if (!analytics.value) return []
  return [
    {
      name: t('owner.dashboard.revenue', 'Revenue'),
      type: 'area',
      data: (analytics.value.revenue_trend ?? []).map((p) => p.value),
    },
    {
      name: t('owner.dashboard.occupancy', 'Occupancy %'),
      type: 'line',
      data: (analytics.value.occupancy_trend ?? []).map((p) => p.value),
    },
  ]
})

const chartCurrency = computed(() => analytics.value?.currency || 'XOF')

const chartOptions = computed(() => ({
  chart: {
    type: 'line' as const,
    height: '100%',
    toolbar: { show: false },
    zoom: { enabled: false },
    fontFamily: 'Inter, ui-sans-serif, system-ui, sans-serif',
    background: 'transparent',
  },
  colors: ['#533afd', '#22c55e'],
  stroke: { curve: 'smooth' as const, width: [2.5, 2.5] },
  fill: {
    type: ['gradient', 'solid'],
    gradient: {
      type: 'vertical',
      shadeIntensity: 0,
      opacityFrom: 0.22,
      opacityTo: 0,
      stops: [0, 90, 100],
    },
  },
  dataLabels: { enabled: false },
  markers: { size: 0, hover: { size: 5 } },
  grid: {
    borderColor: 'rgba(148, 163, 184, 0.07)',
    strokeDashArray: 4,
    xaxis: { lines: { show: false } },
    yaxis: { lines: { show: true } },
  },
  xaxis: {
    categories: chartCategories.value,
    axisBorder: { show: false },
    axisTicks: { show: false },
    labels: { style: { colors: '#94A3B8', fontSize: '11px', fontWeight: '500' } },
  },
  yaxis: [
    {
      seriesName: t('owner.dashboard.revenue', 'Revenue'),
      labels: {
        formatter: (v: number) => formatShortAmount(v),
        style: { colors: '#94A3B8', fontSize: '10px' },
      },
      min: 0,
    },
    {
      opposite: true,
      seriesName: t('owner.dashboard.occupancy', 'Occupancy %'),
      labels: {
        formatter: (v: number) => `${Math.round(v)}%`,
        style: { colors: '#94A3B8', fontSize: '10px' },
      },
      min: 0,
      max: 100,
    },
  ],
  tooltip: {
    shared: true,
    intersect: false,
    theme: 'dark',
    y: {
      formatter: (v: number, { seriesIndex }: { seriesIndex: number }) =>
        seriesIndex === 0 ? formatCurrency(v, chartCurrency.value) : `${Math.round(v)}%`,
    },
  },
  legend: {
    show: true,
    position: 'top' as const,
    horizontalAlign: 'right' as const,
    fontSize: '12px',
    fontFamily: 'Inter, ui-sans-serif, system-ui, sans-serif',
    markers: { size: 6, strokeWidth: 0 },
  },
}))

const formatDate = (dateString?: string) => {
  if (!dateString) return t('common.notAvailable', 'N/A')
  return date(dateString)
}

// Status pill: primary for most states; green only for Active/Paid (rented)
const getPropertyStatusBadge = (status: string) => {
  const normalized = (status || '').toLowerCase()
  if (normalized === 'rented') return 'bg-green-100 text-green-700'
  return 'bg-primary-100 text-primary-700'
}

const getPropertyStatusText = (status: string) => {
  const statusMap: Record<string, string> = {
    'available': t('common.available', 'Available'),
    'rented': t('common.rented', 'Rented'),
    'maintenance': t('common.maintenance', 'Maintenance'),
    'sold': t('common.sold', 'Sold'),
  }
  return statusMap[status] || status
}

const getStatusBadgeClass = (status: string) => {
  const statusClasses = {
    pending: 'bg-zinc-100 text-zinc-500',
    approved: 'bg-primary-100 text-primary-700 dark:bg-primary-700 dark:text-primary-300',
    rejected: 'bg-destructive/10 text-destructive',
    assigned: 'bg-primary/10 text-primary',
    in_progress: 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900 dark:text-yellow-300',
    completed: 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300',
    cancelled: 'bg-zinc-100 text-zinc-500',
  }
  return statusClasses[status as keyof typeof statusClasses] || statusClasses.pending
}

const viewProperty = (id: string) => {
  router.push(`/owner-property/${id}`)
}

const viewFinancial = () => {
  router.push('/owner-financial')
}

const viewMaintenanceRequest = (id: string) => {
  router.push(`/maintenance/requests/${id}`)
}

watch(propertiesCurrentPage, () => {
  if (owner.value) fetchPropertiesPage(owner.value.id)
})

onMounted(() => {
  loadOwnerData()
})
</script>

<template>
  <div class="bg-zinc-50 text-zinc-900">
    <div class="max-w-[1920px] mx-auto space-y-8">

      <!-- Loading State -->
      <div v-if="isLoading" class="flex items-center justify-center min-h-[60vh]">
        <div class="animate-spin rounded-full h-12 w-12 border-4 border-zinc-200 border-t-primary-500" />
      </div>

      <!-- Dashboard Content -->
      <template v-else>
        <PageHeader
          :title="t('owner.dashboard.title', 'My Dashboard')"
          :description="ownerName ? `${t('owner.dashboard.welcome', 'Welcome back')}, ${ownerName}!` : t('owner.dashboard.welcome', 'Welcome back') + '!'"
          :breadcrumbs="[{ label: t('owner.dashboard.title', 'My Dashboard') }]"
        >
          <template #actions>
            <div class="flex items-center gap-6 text-sm text-zinc-500">
              <span>{{ stats.totalProperties }} {{ t('owner.dashboard.properties', 'properties') }}</span>
              <span class="font-medium text-zinc-900 tabular-nums">{{ formatCurrency(stats.totalRevenue) }}</span>
            </div>
          </template>
        </PageHeader>

        <!-- Stats Row: executive cards like HomePage Portfolio/Leasing/Revenue Pulse -->
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
          <!-- Total Properties -->
          <div class="bg-white rounded-3xl border border-zinc-100 p-8">
            <div class="flex items-end justify-between mb-6">
              <div>
                <p class="text-[10px] font-bold text-zinc-400 uppercase tracking-[0.2em] mb-1">{{ t('owner.dashboard.totalProperties', 'Total Properties') }}</p>
                <h3 class="text-4xl font-bold text-zinc-900">{{ stats.totalProperties }}</h3>
              </div>
              <div class="w-12 h-12 bg-zinc-50 rounded-2xl flex items-center justify-center border border-zinc-100 text-primary">
                <Home class="w-6 h-6" />
              </div>
            </div>
            <p v-if="stats.totalProperties > 0" class="text-xs text-zinc-400">{{ t('owner.dashboard.acrossPortfolio', 'Across your portfolio') }}</p>
          </div>

          <!-- Rented -->
          <div class="bg-white rounded-3xl border border-zinc-100 p-8">
            <div class="flex items-end justify-between mb-6">
              <div>
                <p class="text-[10px] font-bold text-zinc-400 uppercase tracking-[0.2em] mb-1">{{ t('owner.dashboard.rentedProperties', 'Rented') }}</p>
                <h3 class="text-4xl font-bold text-zinc-900">{{ stats.rentedProperties }}</h3>
              </div>
              <div class="w-12 h-12 bg-zinc-50 rounded-2xl flex items-center justify-center border border-zinc-100 text-primary">
                <Receipt class="w-6 h-6" />
              </div>
            </div>
            <p v-if="stats.totalProperties > 0" class="text-xs text-zinc-400">{{ Math.round((stats.rentedProperties / stats.totalProperties) * 100) }}% {{ t('owner.dashboard.occupied', 'occupied') }}</p>
          </div>

          <!-- Available -->
          <div class="bg-white rounded-3xl border border-zinc-100 p-8">
            <div class="flex items-end justify-between mb-6">
              <div>
                <p class="text-[10px] font-bold text-zinc-400 uppercase tracking-[0.2em] mb-1">{{ t('owner.dashboard.availableProperties', 'Available') }}</p>
                <h3 class="text-4xl font-bold text-zinc-900">{{ stats.availableProperties }}</h3>
              </div>
              <div class="w-12 h-12 bg-zinc-50 rounded-2xl flex items-center justify-center border border-zinc-100 text-primary">
                <Home class="w-6 h-6" />
              </div>
            </div>
            <p v-if="stats.totalProperties > 0" class="text-xs text-zinc-400">{{ Math.round((stats.availableProperties / stats.totalProperties) * 100) }}% {{ t('owner.dashboard.available', 'available') }}</p>
          </div>

          <!-- Total Revenue -->
          <div class="bg-white rounded-3xl border border-zinc-100 p-8">
            <div class="flex items-end justify-between mb-6">
              <div>
                <p class="text-[10px] font-bold text-zinc-400 uppercase tracking-[0.2em] mb-1">{{ t('owner.dashboard.totalRevenue', 'Total Revenue') }}</p>
                <h3 class="text-3xl font-bold text-zinc-900 tracking-tighter truncate">{{ formatCurrency(stats.totalRevenue) }}</h3>
              </div>
              <div class="w-12 h-12 bg-zinc-50 rounded-2xl flex items-center justify-center border border-zinc-100 text-primary">
                <TrendingUp class="w-6 h-6" />
              </div>
            </div>
            <p v-if="stats.pendingPayments > 0" class="text-xs text-amber-600">{{ formatCurrency(stats.pendingPayments) }} {{ t('owner.dashboard.pending', 'pending') }}</p>
          </div>
        </div>

        <!-- Urgent items banner: red alert if anything needs attention -->
        <div
          v-if="urgentActivities.length > 0"
          class="bg-rose-50 border border-rose-200 rounded-3xl p-6 flex items-start gap-4"
        >
          <div class="w-10 h-10 rounded-2xl bg-rose-100 text-rose-600 flex items-center justify-center shrink-0">
            <AlertTriangle class="w-5 h-5" />
          </div>
          <div class="flex-1 min-w-0">
            <h3 class="text-sm font-bold text-rose-900 uppercase tracking-wider mb-2">
              {{ t('owner.dashboard.needsAttention', 'Needs your attention') }} · {{ urgentActivities.length }}
            </h3>
            <ul class="space-y-1.5">
              <li v-for="a in urgentActivities.slice(0, 3)" :key="a.id" class="text-sm text-rose-800">
                <span class="font-semibold">{{ a.activity_title || t('owner.dashboard.urgentItem', 'Urgent item') }}</span>
                <span v-if="a.activity_description" class="text-rose-700"> — {{ a.activity_description }}</span>
              </li>
            </ul>
          </div>
        </div>

        <!-- Revenue & Occupancy trend chart -->
        <div v-if="analyticsAccessible" class="bg-white rounded-3xl border border-zinc-100 p-8">
          <div class="flex items-center justify-between mb-6">
            <div>
              <h2 class="text-xl font-extrabold tracking-tight text-zinc-900">
                {{ t('owner.dashboard.performanceTrend', 'Performance Trend') }}
              </h2>
              <p class="text-xs text-zinc-500 mt-1">
                {{ t('owner.dashboard.last6Months', 'Last 6 months · revenue and occupancy') }}
              </p>
            </div>
            <div v-if="analytics" class="flex items-center gap-6">
              <div class="text-right">
                <p class="text-[10px] font-bold text-zinc-400 uppercase tracking-[0.15em]">{{ t('owner.dashboard.collectionRate', 'Collection rate') }}</p>
                <p class="text-lg font-bold text-zinc-900 tabular-nums">{{ Math.round(analytics.collection_rate ?? 0) }}%</p>
              </div>
              <div class="text-right">
                <p class="text-[10px] font-bold text-zinc-400 uppercase tracking-[0.15em]">{{ t('owner.dashboard.occupancyRate', 'Occupancy rate') }}</p>
                <p class="text-lg font-bold text-zinc-900 tabular-nums">{{ Math.round(analytics.occupancy_rate ?? 0) }}%</p>
              </div>
            </div>
          </div>
          <div v-if="hasChartData" class="w-full" style="height: 320px;">
            <VueApexCharts
              type="line"
              height="320"
              :options="chartOptions"
              :series="chartSeries"
            />
          </div>
          <div
            v-else
            class="flex flex-col items-center justify-center min-h-[200px] rounded-2xl border border-dashed border-zinc-200 bg-zinc-50/40 text-center px-6"
          >
            <p class="text-sm font-semibold text-zinc-400">
              {{ t('owner.dashboard.noTrendData', 'No trend data yet — your chart will appear once payments start coming in.') }}
            </p>
          </div>
        </div>

        <!-- Two-column row: Recent activity + Engagements -->
        <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <!-- Recent activity timeline (2 cols) -->
          <div class="lg:col-span-2 bg-white rounded-3xl border border-zinc-100 p-8">
            <div class="flex items-center justify-between mb-6">
              <div class="flex items-center gap-3">
                <Activity class="w-5 h-5 text-primary" />
                <h2 class="text-lg font-extrabold tracking-tight text-zinc-900">
                  {{ t('owner.dashboard.recentActivity', 'Recent Activity') }}
                </h2>
              </div>
            </div>
            <ul v-if="recentActivities.length > 0" class="space-y-4">
              <li v-for="a in recentActivities" :key="a.id" class="flex items-start gap-4">
                <span :class="['mt-1.5 w-2 h-2 rounded-full shrink-0', severityColor(a.severity)]" aria-hidden="true" />
                <div class="flex-1 min-w-0">
                  <p class="text-sm font-bold text-zinc-900">{{ a.activity_title || t('owner.dashboard.activity', 'Activity') }}</p>
                  <p v-if="a.activity_description" class="text-xs text-zinc-500 mt-0.5">{{ a.activity_description }}</p>
                  <p v-if="a.created_at" class="text-[10px] font-bold text-zinc-400 uppercase tracking-wider mt-1">
                    {{ formatDate(a.created_at) }}
                  </p>
                </div>
              </li>
            </ul>
            <div v-else class="text-center py-12 rounded-2xl border border-dashed border-zinc-200">
              <Activity class="w-12 h-12 text-zinc-300 mx-auto mb-3" />
              <p class="text-sm text-zinc-500">{{ t('owner.dashboard.noActivity', 'No recent activity') }}</p>
            </div>
          </div>

          <!-- Engagements + Messages summary (1 col) -->
          <div class="space-y-6">
            <!-- Active engagements card -->
            <div class="bg-white rounded-3xl border border-zinc-100 p-6">
              <div class="flex items-center gap-3 mb-4">
                <Handshake class="w-5 h-5 text-primary" />
                <h3 class="text-sm font-extrabold tracking-tight text-zinc-900 uppercase">
                  {{ t('owner.dashboard.activeAgreements', 'Active Agreements') }}
                </h3>
              </div>
              <ul v-if="engagements.length > 0" class="space-y-3">
                <li v-for="e in engagements.slice(0, 3)" :key="e.id" class="text-sm">
                  <p class="font-bold text-zinc-900 capitalize">{{ e.engagement_type || t('owner.dashboard.management', 'Management') }}</p>
                  <p class="text-xs text-zinc-500 mt-0.5">
                    <span v-if="e.fee_value != null">{{ engagementFee(e) }}</span>
                    <span v-if="e.properties_count != null"> · {{ e.properties_count }} {{ e.properties_count === 1 ? t('owner.dashboard.property', 'property') : t('owner.dashboard.properties', 'properties') }}</span>
                  </p>
                </li>
              </ul>
              <p v-else class="text-xs text-zinc-400">{{ t('owner.dashboard.noAgreements', 'No active agreements') }}</p>
            </div>

            <!-- Messages summary -->
            <div class="bg-white rounded-3xl border border-zinc-100 p-6">
              <div class="flex items-center gap-3 mb-4">
                <MessageSquare class="w-5 h-5 text-primary" />
                <h3 class="text-sm font-extrabold tracking-tight text-zinc-900 uppercase">
                  {{ t('owner.dashboard.agencyMessages', 'Agency Messages') }}
                </h3>
              </div>
              <p v-if="unreadMessages > 0" class="text-2xl font-bold text-primary tabular-nums">
                {{ unreadMessages }}
                <span class="text-xs font-bold text-zinc-500 uppercase tracking-wider ml-2">{{ t('owner.dashboard.unread', 'unread') }}</span>
              </p>
              <p v-else class="text-xs text-zinc-400">{{ t('owner.dashboard.allCaughtUp', 'All caught up') }}</p>
            </div>
          </div>
        </div>

        <!-- Overdue payments alert -->
        <div
          v-if="overduePayments.length > 0"
          class="bg-amber-50/80 rounded-3xl p-8 border border-amber-200"
        >
          <div class="flex items-center gap-3 mb-6">
            <CreditCard class="w-5 h-5 text-amber-700" />
            <h3 class="text-lg font-extrabold tracking-tight text-amber-900">
              {{ t('owner.dashboard.overduePayments', 'Overdue Payments') }} · {{ overduePayments.length }}
            </h3>
          </div>
          <ul class="space-y-3">
            <li
              v-for="(p, idx) in overduePayments.slice(0, 5)"
              :key="p.id || idx"
              class="flex items-center justify-between bg-white/60 rounded-2xl py-3 px-4 border border-amber-100"
            >
              <div class="min-w-0">
                <p class="text-sm font-bold text-zinc-900">
                  {{ p.tenant_name || t('owner.dashboard.tenant', 'Tenant') }}
                  <span v-if="p.property_name" class="text-zinc-500 font-normal"> · {{ p.property_name }}</span>
                </p>
                <p v-if="p.days_overdue != null" class="text-[10px] font-bold text-amber-700 uppercase tracking-wider mt-0.5">
                  {{ p.days_overdue }} {{ t('owner.dashboard.daysLate', 'days late') }}
                </p>
              </div>
              <p class="text-sm font-bold text-amber-700 tabular-nums shrink-0 ml-4">
                {{
                  typeof p.amount === 'number'
                    ? formatCurrency(p.amount)
                    : p.amount && typeof p.amount === 'object'
                      ? formatCurrency(p.amount.amount, p.amount.currency)
                      : ''
                }}
              </p>
            </li>
          </ul>
        </div>

        <!-- Properties Section: executive style -->
        <div>
          <div class="flex items-center justify-between mb-6 px-2">
            <div class="flex items-center gap-3">
              <div class="w-px h-5 bg-zinc-200 rounded-full" aria-hidden="true" />
              <h2 class="text-xl font-extrabold tracking-tight text-zinc-900">
                {{ t('owner.dashboard.myProperties', 'My Properties') }}
              </h2>
              <span class="text-sm font-bold text-zinc-500 tabular-nums">
                ({{ totalPropertiesCount }} {{ totalPropertiesCount === 1 ? t('owner.dashboard.property', 'property') : t('owner.dashboard.properties', 'properties') }})
              </span>
            </div>
            <RouterLink
              v-if="totalPropertiesCount > 0"
              to="/properties"
              class="text-xs font-bold text-primary uppercase tracking-widest hover:text-primary-700"
            >
              {{ t('common.seeAll', 'See all') }}
            </RouterLink>
          </div>

          <div v-if="isLoadingProperties" class="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <div
              v-for="i in propertiesPageSize"
              :key="'skeleton-' + i"
              class="bg-white border border-zinc-100 rounded-3xl overflow-hidden min-h-[220px] animate-pulse"
            >
              <div class="p-8 space-y-3">
                <div class="h-5 bg-zinc-100 rounded w-3/4" />
                <div class="h-3 bg-zinc-100 rounded w-1/2" />
                <div class="h-4 bg-zinc-100 rounded w-full" />
                <div class="h-10 bg-zinc-100 rounded-2xl w-24 mt-6" />
              </div>
            </div>
          </div>
          <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <div
              v-for="property in properties"
              :key="property.id"
              class="bg-white border border-zinc-100 rounded-3xl overflow-hidden flex flex-col min-h-[220px] hover:bg-zinc-50/50 transition-colors cursor-pointer"
              @click="viewProperty(property.id)"
            >
              <div class="p-8 flex flex-col flex-1">
                <div class="flex items-start justify-between gap-3 mb-2">
                  <h3 class="text-base font-bold text-zinc-900 leading-tight">
                    {{ property.title }}
                  </h3>
                  <span
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-[10px] font-bold uppercase shrink-0"
                    :class="getPropertyStatusBadge(property.property_status)"
                  >
                    {{ getPropertyStatusText(property.property_status) }}
                  </span>
                </div>
                <p v-if="property.address" class="text-xs text-zinc-500 mb-3">
                  {{ property.address.street }}, {{ property.address.city }}
                </p>
                <p class="text-[10px] font-bold text-zinc-400 uppercase mb-4">
                  {{ property.characteristics?.bedrooms ?? 0 }} {{ t('common.bedrooms', 'Bedrooms') }} · {{ property.characteristics?.bathrooms ?? 0 }} {{ t('common.bathrooms', 'Bathrooms') }}
                </p>
                <div class="mt-auto pt-6 border-t border-zinc-50">
                  <button
                    type="button"
                    class="w-full py-3 bg-zinc-900 text-white rounded-2xl text-xs font-bold uppercase tracking-widest hover:bg-zinc-800 transition-colors flex items-center justify-center gap-2"
                    @click.stop="viewProperty(property.id)"
                  >
                    <Eye class="h-3.5 w-3.5" />
                    {{ t('common.view', 'View') }}
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- Pagination -->
          <div
            v-if="!isLoadingProperties && totalPropertiesCount > 0 && propertiesTotalPages > 1"
            class="flex items-center justify-between mt-6 py-4 border-t border-zinc-200"
          >
            <p class="text-sm text-zinc-500 font-sans tabular-nums">
              {{ t('features.properties.pagination.showing', 'Showing') }}
              <span class="font-medium text-zinc-900">
                {{ (propertiesCurrentPage - 1) * propertiesPageSize + 1 }}–
                {{ Math.min(propertiesCurrentPage * propertiesPageSize, totalPropertiesCount) }}
              </span>
              {{ t('features.properties.pagination.of', 'of') }}
              <span class="font-medium text-zinc-900">{{ totalPropertiesCount }}</span>
            </p>
            <div class="flex items-center gap-2">
              <button
                type="button"
                :disabled="propertiesCurrentPage === 1"
                class="p-2 rounded-lg border border-zinc-200 text-zinc-500 hover:bg-primary-50 hover:text-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                :aria-label="$t('common.previousPage')"
                @click="goToPropertiesPage(propertiesCurrentPage - 1)"
              >
                <ChevronLeft class="h-4 w-4" />
              </button>
              <template v-for="(page, idx) in getPropertiesPageNumbers()" :key="typeof page === 'number' ? page : 'ellipsis-' + idx">
                <button
                  v-if="typeof page === 'number'"
                  type="button"
                  :class="[
                    'min-w-9 px-3 py-1.5 text-sm font-medium rounded-lg transition-colors tabular-nums',
                    propertiesCurrentPage === page
                      ? 'bg-primary text-primary-foreground'
                      : 'border border-zinc-200 text-zinc-500 hover:bg-primary-50 hover:text-primary-700',
                  ]"
                  @click="goToPropertiesPage(page)"
                >
                  {{ page }}
                </button>
                <span v-else class="px-2 py-1.5 text-sm text-zinc-500" aria-hidden="true">…</span>
              </template>
              <button
                type="button"
                :disabled="propertiesCurrentPage === propertiesTotalPages"
                class="p-2 rounded-lg border border-zinc-200 text-zinc-500 hover:bg-primary-50 hover:text-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                :aria-label="$t('common.nextPage')"
                @click="goToPropertiesPage(propertiesCurrentPage + 1)"
              >
                <ChevronRight class="h-4 w-4" />
              </button>
            </div>
          </div>

          <!-- Empty State -->
          <div v-if="!isLoading && !isLoadingProperties && totalPropertiesCount === 0" class="text-center py-16 bg-white border border-zinc-100 rounded-3xl">
            <Home class="w-16 h-16 text-zinc-300 mx-auto mb-4" />
            <h3 class="text-xl font-bold text-zinc-900 mb-2">{{ t('owner.dashboard.noProperties', 'No Properties') }}</h3>
            <p class="text-sm text-zinc-500 mb-2">{{ t('owner.dashboard.noPropertiesDescription', 'You don\'t have any properties registered yet.') }}</p>
            <p class="text-xs text-zinc-400">{{ t('owner.dashboard.linkAccountHint', 'If you expect to see your properties here, your account may not be linked to an owner profile yet. Contact your agency to get access.') }}</p>
          </div>
        </div>

        <!-- Financial Summary: executive style like HomePage Revenue Pulse (only if accessible) -->
        <template v-if="financialAccessible">
        <div class="bg-white border border-zinc-200 rounded-3xl overflow-hidden">
          <div class="px-8 py-6 border-b border-zinc-100 bg-zinc-50/50 flex justify-between items-center">
            <div class="flex items-center gap-3">
              <div class="w-px h-5 bg-zinc-200 rounded-full" aria-hidden="true" />
              <h2 class="text-xl font-extrabold tracking-tight text-zinc-900">
                {{ t('owner.dashboard.financialSummary', 'Financial Summary') }}
              </h2>
            </div>
            <Button
              v-if="owner"
              variant="outline"
              size="sm"
              class="border-zinc-200 text-zinc-700 hover:bg-zinc-100 font-bold text-xs uppercase tracking-wider"
              @click="viewFinancial"
            >
              {{ t('owner.dashboard.viewFinancial', 'View Financial Details') }}
            </Button>
          </div>
          <div class="p-8">
            <div v-if="financialSummary" class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
              <div class="bg-zinc-50 rounded-2xl p-6">
                <p class="text-[10px] font-bold text-zinc-400 uppercase tracking-[0.2em] mb-2">{{ t('owner.dashboard.totalRevenue', 'Total Revenue') }}</p>
                <p class="text-2xl font-bold text-zinc-900 tabular-nums">{{ formatCurrency(financialSummary.total_revenue || 0) }}</p>
              </div>
              <div class="bg-amber-50/80 rounded-2xl p-6">
                <p class="text-[10px] font-bold text-zinc-400 uppercase tracking-[0.2em] mb-2">{{ t('owner.dashboard.pendingPayments', 'Pending Payments') }}</p>
                <p class="text-2xl font-bold text-amber-700 tabular-nums">{{ formatCurrency(financialSummary.pending || 0) }}</p>
              </div>
              <div class="bg-primary-50/80 rounded-2xl p-6">
                <p class="text-[10px] font-bold text-zinc-400 uppercase tracking-[0.2em] mb-2">{{ t('owner.dashboard.netIncome', 'Net Income') }}</p>
                <p class="text-2xl font-bold text-primary-700 tabular-nums">{{ formatCurrency(financialSummary.net_income || 0) }}</p>
              </div>
            </div>
            <div v-else-if="statements.length === 0" class="text-center py-12 rounded-2xl border border-dashed border-zinc-200">
              <FileBarChart class="w-16 h-16 text-zinc-300 mx-auto mb-4" />
              <p class="text-sm text-zinc-500">{{ t('owner.dashboard.noFinancialData', 'No financial data available') }}</p>
            </div>
            <div class="pt-6 border-t border-zinc-100">
              <p class="text-[10px] font-bold text-zinc-500 uppercase tracking-wider mb-3">{{ t('owner.dashboard.financialStatements', 'Financial statements') }} · {{ statements.length }} {{ statements.length === 1 ? t('owner.dashboard.statement', 'statement') : t('owner.dashboard.statements', 'statements') }}</p>
              <ul v-if="statements.length > 0" class="space-y-3">
                <li
                  v-for="stmt in statements"
                  :key="stmt.id"
                  class="flex items-center justify-between py-3 px-4 rounded-2xl border border-zinc-100 bg-zinc-50/50"
                >
                  <div class="min-w-0">
                    <span class="text-sm font-bold text-zinc-900">{{ stmt.statement_number || stmt.id }}</span>
                    <span v-if="stmt.title" class="text-sm text-zinc-500 ml-2">— {{ stmt.title }}</span>
                    <p v-if="stmt.issued_date" class="text-[10px] text-zinc-400 mt-0.5">{{ formatDate(stmt.issued_date) }}</p>
                  </div>
                  <RouterLink
                    :to="`/owner-document/${stmt.id}`"
                    class="text-xs font-bold text-primary uppercase tracking-wider shrink-0 ml-2"
                  >
                    {{ t('common.view', 'View') }}
                  </RouterLink>
                </li>
              </ul>
              <Button
                variant="outline"
                size="sm"
                class="mt-4 border-zinc-200 text-zinc-700 hover:bg-zinc-100 font-bold text-xs uppercase"
                @click="viewFinancial"
              >
                {{ t('owner.dashboard.viewFinancial', 'View Financial Details') }}
              </Button>
            </div>
          </div>
        </div>
        </template>

        <!-- Maintenance Requests: only show if accessible -->
        <template v-if="maintenanceAccessible">
        <div class="bg-primary-50/30 rounded-3xl p-8 border border-primary-100">
          <h3 class="text-2xl font-bold tracking-tight text-zinc-900 mb-8">{{ t('owner.dashboard.maintenanceRequests', 'Maintenance Requests') }}</h3>
          <div class="space-y-6">
            <div v-if="maintenanceRequests.length === 0" class="text-center py-12 rounded-2xl bg-white/60 border border-primary-100">
              <Wrench class="w-16 h-16 text-zinc-400 mx-auto mb-4" />
              <p class="text-sm font-bold text-zinc-600">{{ t('owner.dashboard.noMaintenanceRequests', 'No maintenance requests') }}</p>
            </div>
            <template v-else>
              <button
                v-for="request in maintenanceRequests"
                :key="request.id"
                type="button"
                class="w-full flex items-center justify-between p-5 bg-white rounded-2xl border border-primary-100 hover:bg-white/80 transition-colors text-left"
                @click="viewMaintenanceRequest(request.id)"
              >
                <div class="flex items-center gap-4 min-w-0">
                  <div
                    class="w-12 h-12 rounded-xl flex items-center justify-center shrink-0"
                    :class="request.priority === 'emergency' ? 'bg-rose-100 text-rose-600' : request.priority === 'high' ? 'bg-amber-100 text-amber-600' : 'bg-primary-100 text-primary'"
                  >
                    <Wrench class="w-6 h-6" />
                  </div>
                  <div class="min-w-0">
                    <p class="font-extrabold text-zinc-700 truncate">{{ request.title }}</p>
                    <p class="text-[10px] font-bold text-zinc-500 uppercase mt-0.5">{{ formatDate(request.requested_date) }} · {{ t(`maintenance.status.${request.status}`, request.status) }}</p>
                  </div>
                </div>
                <span
                  :class="[
                    'px-2.5 py-1 rounded-full text-[10px] font-bold uppercase shrink-0',
                    request.priority === 'emergency' ? 'bg-rose-100 text-rose-700' : request.priority === 'high' ? 'bg-amber-100 text-amber-700' : 'bg-zinc-100 text-zinc-600',
                  ]"
                >
                  {{ t(`maintenance.priority.${request.priority}`, request.priority) }}
                </span>
              </button>
              <div class="text-center pt-2">
                <button
                  type="button"
                  @click="router.push('/maintenance/requests')"
                  class="text-xs font-bold text-primary uppercase tracking-widest hover:text-primary-700"
                >
                  {{ t('owner.dashboard.viewAllRequests', 'View All Requests') }}
                </button>
              </div>
            </template>
          </div>
        </div>
        </template>
      </template>
    </div>
  </div>
</template>

