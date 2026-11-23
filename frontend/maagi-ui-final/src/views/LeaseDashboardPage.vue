<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import {
  CheckCircle2,
  ChevronLeft,
  ChevronRight,
  Plus,
  ArrowUpRight,
  Receipt,
  FileSignature,
  HandCoins,
  CircleAlert,
  CalendarClock,
  Download,
  Loader2,
} from 'lucide-vue-next'
import { Skeleton } from '@/components/ui/skeleton'
// Doughnut import + chart.js setup removed — Lifecycle card now shows the
// status legend only (small N made the doughnut redundant).
import { leaseApi, type Lease } from '@/services/leaseApi'
import { rentalPaymentApi, type RentPayment } from '@/services/rentalPaymentApi'
import LockOverlay from '@/components/ui/LockOverlay.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { leaseExportApi } from '@/services/leaseExportApi'
import { useToast } from '@/composables/useToast'

// ChartJS registration removed with the doughnut.

const router = useRouter()
const { t } = useTranslation()
const { record403Permission } = useRolePermissions()

const toast = useToast()

const statsLoading = ref(true)
const expiringLoading = ref(true)
const isExportingLeases = ref(false)

/**
 * Download the agency's lease list as CSV. Includes owner columns and the
 * `legacy_lease_id` column so the file can be edited and re-uploaded via
 * the legacy-payments import wizard.
 */
async function handleDownloadLeases() {
  if (isExportingLeases.value) return
  isExportingLeases.value = true
  try {
    const filename = await leaseExportApi.downloadLeasesCsv({
      activeOnly: true,
      includeOwner: true,
      includeLegacyIds: true,
    })
    toast.success(
      t('leases.dashboard.exportSuccess', 'Downloaded {{filename}}', { filename }),
    )
  } catch (err: any) {
    console.error('Lease export failed:', err)
    const status = err?.response?.status
    if (status === 403) {
      toast.error(
        t(
          'leases.dashboard.exportForbidden',
          'You do not have permission to export leases with legacy IDs. Contact your administrator.',
        ),
      )
    } else {
      toast.error(
        err?.response?.data?.message ||
          err?.message ||
          t('leases.dashboard.exportFailed', 'Failed to download lease list.'),
      )
    }
  } finally {
    isExportingLeases.value = false
  }
}

// Lease counts
const totalLeases = ref(0)
const activeLeases = ref(0)
const pendingLeases = ref(0)
const draftLeases = ref(0)
const expiredLeases = ref(0)
const terminatedLeases = ref(0)
const cancelledLeases = ref(0)
const renewedLeases = ref(0)

// Expiring list
const expiringLeases = ref<Lease[]>([])
const expiringDaysAhead = 30

// Overdue payments (arrears)
const overduePayments = ref<RentPayment[]>([])
const overdueLoading = ref(true)
const overdueTotal = ref(0)

// Rent payments summary (last 30 days)
const paymentSummary = ref<Record<string, unknown>>({})
const paymentSummaryLoading = ref(true)
const paymentRangeDays = 30

/**
 * Fetch all lease data in a single API call — replaces the previous 9 separate requests
 * (8 × page_size=1 status counts + 1 × page_size=100 for expiring).
 * Counts per status are computed client-side from the full response.
 */
const fetchStatsAndExpiring = async () => {
  statsLoading.value = true
  expiringLoading.value = true
  try {
    const { leases, total } = await leaseApi.listLeases({ page: 1, page_size: 500 })
    const all = leases || []

    // Count by status
    const counts: Record<string, number> = {}
    for (const l of all) {
      const s = l.status || 'draft'
      counts[s] = (counts[s] || 0) + 1
    }

    totalLeases.value = total ?? all.length
    activeLeases.value = counts['active'] ?? 0
    pendingLeases.value = counts['pending'] ?? 0
    draftLeases.value = counts['draft'] ?? 0
    expiredLeases.value = counts['expired'] ?? 0
    terminatedLeases.value = counts['terminated'] ?? 0
    cancelledLeases.value = counts['cancelled'] ?? 0
    renewedLeases.value = counts['renewed'] ?? 0

    // Expiring leases (active leases ending within N days)
    const cutoff = new Date()
    cutoff.setDate(cutoff.getDate() + expiringDaysAhead)
    expiringLeases.value = all.filter((l) => {
      if (l.status !== 'active' || !l.end_date) return false
      return new Date(l.end_date) <= cutoff
    })
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('leases:read')
    else console.error('Failed to fetch lease stats:', error)
    expiringLeases.value = []
  } finally {
    statsLoading.value = false
    expiringLoading.value = false
  }
}

const fetchOverdue = async () => {
  overdueLoading.value = true
  try {
    const res = await rentalPaymentApi.getOverduePayments({ page: 1, page_size: 10 })
    overduePayments.value = res?.payments ?? []
    overdueTotal.value = res?.total ?? 0
  } catch {
    overduePayments.value = []
    overdueTotal.value = 0
  } finally {
    overdueLoading.value = false
  }
}

const fetchPaymentSummary = async () => {
  paymentSummaryLoading.value = true
  try {
    const end = new Date()
    const start = new Date()
    start.setDate(end.getDate() - paymentRangeDays)
    const startStr = start.toISOString().slice(0, 10)
    const endStr = end.toISOString().slice(0, 10)
    paymentSummary.value = await rentalPaymentApi.getFinancialSummary(startStr, endStr)
  } catch (error) {
    console.error('Failed to fetch rent payment summary:', error)
    paymentSummary.value = {}
  } finally {
    paymentSummaryLoading.value = false
  }
}

function getOverdueDays(dueDate: string): number {
  const due = new Date(dueDate).getTime()
  return Math.max(0, Math.floor((Date.now() - due) / (24 * 60 * 60 * 1000)))
}

function formatOverdueDays(dueDate: string): string {
  const days = getOverdueDays(dueDate)
  if (days <= 0) return t('leases.dashboard.arrears.today', 'Today')
  return `${days} ${days === 1 ? t('common.day', 'Day') : t('common.days', 'Days')}`
}

function formatPaymentAmount(payment: RentPayment): string {
  const ad = payment.amount_due
  if (!ad) return '—'
  const amount = typeof ad.amount === 'number' ? ad.amount : 0
  const currency = ad.currency || 'XOF'
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (currency === 'XOF' || currency === 'XAF') ? `${f} FCFA` : `${f} ${currency}`
}

function formatWithCommas(value: number): string {
  return String(Math.round(value)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

const expiringSoonCount = computed(() => expiringLeases.value.length)
const expiringSubtitleText = computed(() =>
  t('leases.dashboard.expiringSubtitle', { days: expiringDaysAhead, defaultValue: 'Next {{days}} days' }),
)

// ── Needs Attention tabbed list (Overdue | Expiring soon) ──
// Mirrors the unified pattern Serge asked for on the dashboard: one card,
// switch tabs to look at overdue payments vs leases expiring soon, with
// client-side pagination so the agent can scroll through more than just the
// top 6 without bouncing to /rent-payments.
type AttentionTab = 'overdue' | 'expiring'
const attentionTab = ref<AttentionTab>('overdue')
const attentionPage = ref(1)
const attentionPageSize = 6

watch(attentionTab, () => { attentionPage.value = 1 })

const attentionTotal = computed(() =>
  attentionTab.value === 'overdue' ? overduePayments.value.length : expiringLeases.value.length,
)
const attentionTotalPages = computed(() =>
  Math.max(1, Math.ceil(attentionTotal.value / attentionPageSize)),
)
const paginatedOverdue = computed(() => {
  const start = (attentionPage.value - 1) * attentionPageSize
  return overduePayments.value.slice(start, start + attentionPageSize)
})
const paginatedExpiring = computed(() => {
  const start = (attentionPage.value - 1) * attentionPageSize
  return expiringLeases.value.slice(start, start + attentionPageSize)
})

/** Days until a lease's end_date — negative when it has already expired. */
function daysUntil(dateStr?: string): number {
  if (!dateStr) return 0
  const d = new Date(dateStr).getTime()
  return Math.ceil((d - Date.now()) / (24 * 60 * 60 * 1000))
}

function formatExpiresIn(endDate?: string): string {
  const d = daysUntil(endDate)
  if (d <= 0) return t('leases.dashboard.attention.expiringToday', 'Expires today')
  if (d === 1) return t('leases.dashboard.attention.expiresInOne', 'Expires tomorrow')
  return t('leases.dashboard.attention.expiresInN', { count: d, defaultValue: 'Expires in {{count}} days' })
}

function formatLeaseRentAmount(lease: Lease): string {
  const r = lease.monthly_rent
  if (!r) return '—'
  const amount = typeof r.amount === 'number' ? r.amount : 0
  const currency = r.currency || 'XOF'
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (currency === 'XOF' || currency === 'XAF') ? `${f} FCFA` : `${f} ${currency}`
}

const formatDate = (dateStr?: string) => {
  if (!dateStr) return '—'
  return new Date(dateStr).toLocaleDateString(undefined, {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  })
}

const goToLeaseList = (query?: { status?: string }) => {
  if (query?.status) {
    router.push({ name: 'lease-management', query: { status: query.status } })
  } else {
    router.push({ name: 'lease-management' })
  }
}

const goToCreateLease = () => {
  router.push({ name: 'lease-create' })
}

onMounted(() => {
  // Fire independently — each has its own loading state so sections render as data arrives.
  // Overdue (no backend pagination) must not block the rest of the dashboard.
  fetchStatsAndExpiring()
  fetchOverdue()
  fetchPaymentSummary()
})

// Chart data – matches backend lease statuses: draft, pending, active, expired, terminated, renewed, cancelled
const LEASE_STATUS_COLORS = ['#8b5cf6', '#f59e0b', '#0f172a', '#dc2626', '#64748b', '#06b6d4', '#94a3b8'] as const

const statusBreakdownLabels = computed(() => [
  t('leases.status.draft', 'Draft'),
  t('leases.status.pending', 'Pending'),
  t('leases.status.active', 'Active'),
  t('leases.status.expired', 'Expired'),
  t('leases.status.terminated', 'Terminated'),
  t('leases.status.renewed', 'Renewed'),
  t('leases.status.cancelled', 'Cancelled'),
])

const statusBreakdownValues = computed(() => [
  draftLeases.value,
  pendingLeases.value,
  activeLeases.value,
  expiredLeases.value,
  terminatedLeases.value,
  renewedLeases.value,
  cancelledLeases.value,
])

const activePercent = computed(() =>
  totalLeases.value > 0 ? Math.round((activeLeases.value / totalLeases.value) * 100) : 0,
)

// Derived payment summary values (reusing financial-summary contract)
const paymentSummaryTotalDue = computed(() => {
  // total_due = total_outstanding + total_collected (what was owed in total)
  // Backend only returns total_outstanding (net of collected) and total_collected.
  const outstandingRaw =
    paymentSummary.value?.total_outstanding ??
    (paymentSummary.value as Record<string, unknown>)?.totalOutstanding
  const collectedRaw =
    paymentSummary.value?.total_collected ??
    (paymentSummary.value as Record<string, unknown>)?.totalCollected
  let outstanding = 0
  let collected = 0
  if (outstandingRaw && typeof outstandingRaw === 'object' && 'amount' in outstandingRaw && typeof (outstandingRaw as { amount: number }).amount === 'number') {
    outstanding = (outstandingRaw as { amount: number }).amount
  }
  if (collectedRaw && typeof collectedRaw === 'object' && 'amount' in collectedRaw && typeof (collectedRaw as { amount: number }).amount === 'number') {
    collected = (collectedRaw as { amount: number }).amount
  }
  // If we got structured amounts, total due = outstanding + collected
  if (outstanding > 0 || collected > 0) return outstanding + collected
  // Fallback to explicit total_due if present
  const v =
    paymentSummary.value?.total_due ??
    (paymentSummary.value as Record<string, unknown>)?.totalDue
  return typeof v === 'number' ? v : 0
})

const paymentSummaryTotalPaid = computed(() => {
  const raw =
    paymentSummary.value?.total_collected ??
    (paymentSummary.value as Record<string, unknown>)?.totalCollected
  if (raw && typeof raw === 'object' && 'amount' in raw && typeof (raw as { amount: number }).amount === 'number') {
    return (raw as { amount: number }).amount
  }
  const v =
    paymentSummary.value?.total_paid ??
    (paymentSummary.value as Record<string, unknown>)?.totalPaid
  return typeof v === 'number' ? v : 0
})

const paymentSummaryCurrency = computed(() => {
  const raw =
    paymentSummary.value?.total_outstanding ??
    (paymentSummary.value as Record<string, unknown>)?.totalOutstanding
  if (raw && typeof raw === 'object' && 'currency' in raw && (raw as { currency: string }).currency) {
    return (raw as { currency: string }).currency
  }
  return 'XOF'
})

const formatPaymentSummaryAmount = (amount: number, currency = 'XOF') => {
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (currency === 'XOF' || currency === 'XAF') ? `${f} FCFA` : `${f} ${currency}`
}

const collectionRate = computed(() => {
  const due = paymentSummaryTotalDue.value
  const paid = paymentSummaryTotalPaid.value
  if (due <= 0) return paid > 0 ? 100 : 0
  return Math.min(100, Math.round((paid / due) * 100))
})

const outstandingBalance = computed(() =>
  Math.max(0, paymentSummaryTotalDue.value - paymentSummaryTotalPaid.value),
)

</script>

<template>
  <div class="bg-zinc-50 text-zinc-900">
    <LockOverlay permission="leases:read" />
    <div class="max-w-7xl mx-auto space-y-6">
      <PageHeader
        :title="t('leases.dashboard.title', 'Lease Dashboard')"
        :description="t('leases.dashboard.subtitle', 'Monitor performance and lease lifecycles.')"
        :breadcrumbs="[{ label: t('leases.title', 'Leases'), path: '/lease-management' }, { label: t('leases.dashboard.title', 'Dashboard') }]"
      >
        <template #actions>
          <button
            type="button"
            :disabled="isExportingLeases"
            class="inline-flex items-center gap-2 rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-transparent hover:bg-slate-50 dark:hover:bg-slate-800 text-foreground px-3.5 py-2 text-xs sm:text-sm font-semibold shadow-sm transition-colors disabled:opacity-60 disabled:cursor-wait"
            @click="handleDownloadLeases"
          >
            <Loader2 v-if="isExportingLeases" class="w-4 h-4 animate-spin" />
            <Download v-else class="w-4 h-4" />
            {{ isExportingLeases
                ? t('leases.dashboard.exporting', 'Preparing CSV…')
                : t('leases.dashboard.exportCsv', 'Download lease list (CSV)') }}
          </button>
        </template>
      </PageHeader>

      <!-- ━━━ KPI Cards (matches HomePage Premium Hero KPIs) ━━━ -->
      <div class="grid grid-cols-2 sm:grid-cols-2 xl:grid-cols-4 gap-3 sm:gap-6">
        <!-- Total Leases -->
        <div class="relative bg-white rounded-2xl sm:rounded-3xl border border-primary-200/60 shadow-sm p-4 sm:p-6 min-w-0">
          <div class="absolute top-3 right-3 sm:top-4 sm:right-4 w-6 h-6 sm:w-7 sm:h-7 bg-primary-50 text-primary border border-primary-200 rounded-lg flex items-center justify-center">
            <FileSignature class="w-3.5 h-3.5" />
          </div>
          <p class="text-xs sm:text-sm text-zinc-400 font-medium pr-8 truncate">{{ t('leases.dashboard.allLeases', 'Total Leases') }}</p>
          <Skeleton v-if="statsLoading" class="h-10 w-20 mt-2" />
          <h3 v-else class="text-2xl sm:text-3xl font-semibold tracking-tight text-zinc-900 mt-1 sm:mt-2 tabular-nums">{{ formatWithCommas(totalLeases) }}</h3>
          <p v-if="!statsLoading" class="text-xs text-zinc-400 mt-2">
            <span class="font-medium text-zinc-600">{{ formatWithCommas(activeLeases) }}</span> {{ t('leases.status.active', 'active') }}
            · <span class="font-medium text-zinc-600">{{ formatWithCommas(pendingLeases) }}</span> {{ t('leases.status.pending', 'pending') }}
          </p>
        </div>

        <!-- Rent Collected (30d) -->
        <div class="relative bg-white rounded-2xl sm:rounded-3xl border border-primary-200/60 shadow-sm p-4 sm:p-6 min-w-0">
          <div class="absolute top-3 right-3 sm:top-4 sm:right-4 w-6 h-6 sm:w-7 sm:h-7 bg-emerald-50 text-emerald-600 border border-emerald-200 rounded-lg flex items-center justify-center">
            <HandCoins class="w-3.5 h-3.5" />
          </div>
          <p class="text-xs sm:text-sm text-zinc-400 font-medium pr-8 truncate">{{ t('leases.dashboard.rentSummaryPaid', 'Collected (30d)') }}</p>
          <Skeleton v-if="paymentSummaryLoading" class="h-9 w-28 mt-2" />
          <h3
            v-else
            class="text-xl sm:text-2xl font-semibold tracking-tight text-zinc-900 mt-1 sm:mt-2 tabular-nums truncate"
            :title="formatPaymentSummaryAmount(paymentSummaryTotalPaid, paymentSummaryCurrency)"
          >{{ formatPaymentSummaryAmount(paymentSummaryTotalPaid, paymentSummaryCurrency) }}</h3>
          <div v-if="!paymentSummaryLoading" class="mt-2 sm:mt-3 h-1.5 bg-zinc-100 rounded-full overflow-hidden">
            <div class="h-full bg-emerald-500 rounded-full transition-all duration-700 ease-out" :style="{ width: `${collectionRate}%` }" />
          </div>
          <p v-if="!paymentSummaryLoading" class="text-[10px] sm:text-xs text-zinc-400 mt-1.5 sm:mt-2">{{ collectionRate }}% {{ t('leases.dashboard.collectionRateLabel', 'collected') }}</p>
        </div>

        <!-- Outstanding (amber-highlighted when > 0) -->
        <div
          class="relative rounded-2xl sm:rounded-3xl border shadow-sm p-4 sm:p-6 min-w-0"
          :class="outstandingBalance > 0 ? 'bg-amber-50/30 border-amber-100' : 'bg-white border-primary-200/60'"
        >
          <div
            class="absolute top-3 right-3 sm:top-4 sm:right-4 w-6 h-6 sm:w-7 sm:h-7 rounded-lg border flex items-center justify-center"
            :class="outstandingBalance > 0 ? 'bg-amber-50 text-amber-500 border-amber-200' : 'bg-zinc-50 text-zinc-400 border-zinc-200'"
          >
            <CircleAlert class="w-3.5 h-3.5" />
          </div>
          <p class="text-xs sm:text-sm text-zinc-400 font-medium pr-8 truncate">{{ t('leases.dashboard.outstanding', 'Outstanding') }}</p>
          <Skeleton v-if="paymentSummaryLoading" class="h-9 w-32 mt-2" />
          <h3
            v-else
            class="text-xl sm:text-2xl font-semibold tracking-tight mt-1 sm:mt-2 tabular-nums truncate"
            :class="outstandingBalance > 0 ? 'text-amber-600' : 'text-zinc-900'"
            :title="formatPaymentSummaryAmount(outstandingBalance, paymentSummaryCurrency)"
          >{{ formatPaymentSummaryAmount(outstandingBalance, paymentSummaryCurrency) }}</h3>
          <p v-if="!overdueLoading" class="text-xs mt-2">
            <span v-if="overdueTotal > 0" class="font-medium text-amber-500">
              {{ overdueTotal }} {{ t('leases.dashboard.arrears.overdue', 'overdue') }}
            </span>
            <span v-else class="text-zinc-400">{{ t('leases.dashboard.arrears.none', 'No overdue') }}</span>
          </p>
        </div>

        <!-- Expiring Soon -->
        <div class="relative bg-white rounded-2xl sm:rounded-3xl border border-primary-200/60 shadow-sm p-4 sm:p-6 min-w-0">
          <div
            class="absolute top-3 right-3 sm:top-4 sm:right-4 w-6 h-6 sm:w-7 sm:h-7 rounded-lg border flex items-center justify-center"
            :class="expiringSoonCount > 0 ? 'bg-amber-50 text-amber-500 border-amber-200' : 'bg-primary-50 text-primary border-primary-200'"
          >
            <CalendarClock class="w-3.5 h-3.5" />
          </div>
          <p class="text-xs sm:text-sm text-zinc-400 font-medium pr-8 truncate">{{ t('leases.dashboard.expiringSoon', 'Expiring Soon') }}</p>
          <Skeleton v-if="statsLoading" class="h-10 w-16 mt-2" />
          <h3
            v-else
            class="text-2xl sm:text-3xl font-semibold tracking-tight mt-1 sm:mt-2 tabular-nums"
            :class="expiringSoonCount > 0 ? 'text-amber-600' : 'text-zinc-900'"
          >{{ formatWithCommas(expiringSoonCount) }}</h3>
          <p v-if="!statsLoading" class="text-xs text-zinc-400 mt-2">{{ expiringSubtitleText }}</p>
        </div>
      </div>

      <!-- Action Bar -->
      <div class="flex flex-wrap items-center justify-between gap-4">
        <p class="text-sm text-muted-foreground">{{ t('leases.dashboard.heroHint', 'Use this snapshot to spot risks early and prioritize lease actions.') }}</p>
        <div class="flex gap-3">
          <button
            type="button"
            class="inline-flex items-center gap-2 rounded-lg border border-input bg-background px-4 py-2 text-xs font-medium text-foreground shadow-sm transition hover:bg-muted"
            @click="goToLeaseList()"
          >
            {{ t('leases.dashboard.viewAllLeases', 'View all leases') }}
            <ArrowUpRight class="w-3.5 h-3.5" />
          </button>
          <button
            type="button"
            class="inline-flex items-center gap-2 rounded-lg bg-primary-700 px-4 py-2 text-xs font-medium text-white shadow-sm transition hover:bg-primary-700/90"
            @click="goToCreateLease"
          >
            <Plus class="w-3.5 h-3.5" />
            {{ t('leases.create.complete', 'Create Lease') }}
          </button>
        </div>
      </div>

      <!-- ━━━ Lifecycle + Performance ━━━ -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-4">
        <!-- Lifecycle (chart + legend) -->
        <div class="lg:col-span-8 bg-card rounded-xl border border-border p-5 overflow-hidden">
          <div class="flex justify-between items-center mb-5">
            <div>
              <h3 class="text-sm font-semibold text-foreground">{{ t('leases.dashboard.lifecycle', 'Lease Lifecycle') }}</h3>
              <p class="text-xs text-muted-foreground mt-0.5">{{ t('leases.dashboard.breakdownByStatus', 'Status breakdown across all leases') }}</p>
            </div>
            <div class="flex items-center gap-2">
              <span v-if="!statsLoading" class="text-xl font-semibold text-foreground tabular-nums">{{ formatWithCommas(totalLeases) }}</span>
              <span class="text-xs font-medium text-muted-foreground">{{ t('leases.dashboard.totalLabel', 'total') }}</span>
            </div>
          </div>
          <div>
            <!-- Status legend + collection bar + quick stats. Doughnut removed
                 (low signal with small N — legend already carries the numbers). -->
            <div class="space-y-4">
              <!-- Status legend -->
              <div v-if="!statsLoading" class="grid grid-cols-2 gap-x-4 gap-y-1">
                <button
                  v-for="(label, i) in statusBreakdownLabels" :key="label"
                  type="button"
                  class="flex items-center gap-2 text-left py-1.5 px-2 rounded-lg hover:bg-muted transition-colors"
                  @click="goToLeaseList({ status: ['draft', 'pending', 'active', 'expired', 'terminated', 'renewed', 'cancelled'][i] })"
                >
                  <span class="w-2 h-2 rounded-full shrink-0" :style="{ backgroundColor: LEASE_STATUS_COLORS[i] }" />
                  <span class="text-xs font-medium text-muted-foreground">{{ label }}</span>
                  <span class="text-xs font-medium text-foreground ml-auto tabular-nums">{{ statusBreakdownValues[i] }}</span>
                </button>
              </div>

              <!-- Rent collection progress -->
              <div v-if="!paymentSummaryLoading" class="rounded-lg bg-muted/50 border border-border p-3">
                <div class="flex items-center justify-between mb-1.5">
                  <span class="text-xs font-medium text-muted-foreground">{{ t('leases.dashboard.rentCollection', 'Rent collection (30d)') }}</span>
                  <span class="text-xs font-medium text-primary-700 tabular-nums">{{ collectionRate }}%</span>
                </div>
                <div class="w-full h-1.5 bg-muted rounded-full overflow-hidden">
                  <div class="bg-primary-700 h-full rounded-full transition-all duration-500" :style="{ width: `${collectionRate}%` }" />
                </div>
                <div class="flex items-center justify-between mt-1.5 text-[11px] text-muted-foreground">
                  <span>{{ formatPaymentSummaryAmount(paymentSummaryTotalPaid, paymentSummaryCurrency) }} {{ t('leases.dashboard.collected', 'collected') }}</span>
                  <span>{{ formatPaymentSummaryAmount(paymentSummaryTotalDue, paymentSummaryCurrency) }} {{ t('leases.dashboard.rentSummaryDue', 'due') }}</span>
                </div>
              </div>

              <!-- Quick stats row -->
              <div class="grid grid-cols-3 gap-2">
                <div class="flex items-center gap-2 p-2 rounded-lg bg-muted/50 border border-border">
                  <div class="w-6 h-6 rounded-md bg-primary-700/10 flex items-center justify-center shrink-0">
                    <CheckCircle2 class="w-3 h-3 text-primary-700" />
                  </div>
                  <div class="min-w-0">
                    <p class="text-xs font-medium text-foreground tabular-nums">{{ statsLoading ? '—' : formatWithCommas(activeLeases) }}</p>
                    <p class="text-[10px] text-muted-foreground">{{ t('leases.status.active', 'Active') }}</p>
                  </div>
                </div>
                <div class="flex items-center gap-2 p-2 rounded-lg bg-muted/50 border border-border">
                  <div class="w-6 h-6 rounded-md bg-amber-500/10 flex items-center justify-center shrink-0">
                    <AlertTriangle class="w-3 h-3 text-amber-600" />
                  </div>
                  <div class="min-w-0">
                    <p class="text-xs font-medium text-foreground tabular-nums">{{ statsLoading ? '—' : formatWithCommas(expiringSoonCount) }}</p>
                    <p class="text-[10px] text-muted-foreground">{{ t('leases.dashboard.expiringSoon', 'Expiring') }}</p>
                  </div>
                </div>
                <div class="flex items-center gap-2 p-2 rounded-lg bg-muted/50 border border-border">
                  <div class="w-6 h-6 rounded-md flex items-center justify-center shrink-0" :class="overdueTotal > 0 ? 'bg-rose-500/10' : 'bg-muted'">
                    <Receipt class="w-3 h-3" :class="overdueTotal > 0 ? 'text-rose-600' : 'text-muted-foreground'" />
                  </div>
                  <div class="min-w-0">
                    <p class="text-xs font-medium tabular-nums" :class="overdueTotal > 0 ? 'text-rose-600' : 'text-foreground'">{{ overdueLoading ? '—' : formatWithCommas(overdueTotal) }}</p>
                    <p class="text-[10px] text-muted-foreground">{{ t('leases.dashboard.arrears.overdue', 'Overdue') }}</p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Performance -->
        <div class="lg:col-span-4 bg-card rounded-xl border border-border p-5 flex flex-col">
          <span class="text-[11px] font-semibold text-muted-foreground uppercase tracking-wide mb-3">{{ t('leases.dashboard.performance', 'Performance') }}</span>
          <div class="mb-4">
            <h2 v-if="!statsLoading" class="text-2xl font-semibold text-foreground tabular-nums">{{ activePercent }}%</h2>
            <div v-else class="h-8 w-14 bg-muted rounded animate-pulse" />
            <p class="text-xs text-muted-foreground mt-0.5">{{ t('leases.dashboard.activeRate', 'Active rate') }}</p>
          </div>
          <div class="space-y-2.5 border-t border-border pt-4 flex-1">
            <div class="flex justify-between items-center">
              <div class="flex items-center gap-2.5"><div class="w-2 h-2 rounded-full bg-primary-700"></div><span class="text-xs font-medium text-muted-foreground">{{ t('leases.status.active', 'Active') }}</span></div>
              <span class="text-xs font-medium text-foreground tabular-nums">{{ statsLoading ? '—' : formatWithCommas(activeLeases) }}</span>
            </div>
            <div class="flex justify-between items-center">
              <div class="flex items-center gap-2.5"><div class="w-2 h-2 rounded-full bg-amber-400"></div><span class="text-xs font-medium text-muted-foreground">{{ t('leases.status.pending', 'Pending') }}</span></div>
              <span class="text-xs font-medium text-foreground tabular-nums">{{ statsLoading ? '—' : formatWithCommas(pendingLeases) }}</span>
            </div>
            <div class="flex justify-between items-center">
              <div class="flex items-center gap-2.5"><div class="w-2 h-2 rounded-full bg-indigo-400"></div><span class="text-xs font-medium text-muted-foreground">{{ t('leases.status.draft', 'Draft') }}</span></div>
              <span class="text-xs font-medium text-foreground tabular-nums">{{ statsLoading ? '—' : formatWithCommas(draftLeases) }}</span>
            </div>
            <div class="flex justify-between items-center">
              <div class="flex items-center gap-2.5"><div class="w-2 h-2 rounded-full bg-orange-400"></div><span class="text-xs font-medium text-muted-foreground">{{ t('leases.dashboard.expiringSoon', 'Expiring') }}</span></div>
              <span class="text-xs font-medium tabular-nums" :class="expiringSoonCount > 0 ? 'text-amber-600' : 'text-foreground'">{{ statsLoading ? '—' : formatWithCommas(expiringSoonCount) }}</span>
            </div>
          </div>
          <button
            class="mt-4 w-full py-2.5 rounded-lg bg-primary-700 text-white text-xs font-medium transition hover:bg-primary-700/90"
            @click="goToLeaseList()"
          >
            {{ t('leases.dashboard.viewAllLeases', 'View All Leases') }}
          </button>
        </div>
      </div>

      <!-- ━━━ Needs Attention (tabbed: Overdue | Expiring soon) ━━━ -->
      <div class="bg-card rounded-xl border border-border shadow-sm overflow-hidden">
        <!-- Header -->
        <div class="flex flex-wrap justify-between items-center gap-3 px-5 py-4 border-b border-border">
          <div>
            <h3 class="text-sm font-semibold text-foreground">{{ t('leases.dashboard.attention.title', 'Needs Attention') }}</h3>
            <p class="text-xs text-muted-foreground mt-0.5">{{ t('leases.dashboard.attention.subtitle', 'Overdue payments and leases expiring soon') }}</p>
          </div>
          <button
            type="button"
            class="inline-flex items-center gap-1.5 rounded-lg border border-border bg-card px-3 py-1.5 text-xs font-medium text-foreground transition hover:bg-muted"
            @click="router.push({ name: attentionTab === 'overdue' ? 'rent-payments' : 'lease-management' })"
          >
            {{ t('leases.dashboard.attention.viewAll', 'View all') }}
            <ChevronRight class="w-3 h-3" />
          </button>
        </div>

        <!-- Tabs -->
        <div class="flex items-center gap-1 px-5 pt-3 border-b border-border">
          <button
            type="button"
            class="relative inline-flex items-center gap-2 px-3 py-2 text-xs font-semibold transition-colors"
            :class="attentionTab === 'overdue'
              ? 'text-foreground'
              : 'text-muted-foreground hover:text-foreground'"
            @click="attentionTab = 'overdue'"
          >
            <span
              class="w-1.5 h-1.5 rounded-full"
              :class="overdueTotal > 0 ? 'bg-rose-500' : 'bg-muted-foreground/40'"
            />
            {{ t('leases.dashboard.arrears.overdue', 'Overdue') }}
            <span
              class="inline-flex items-center justify-center rounded-full px-1.5 py-0.5 text-[10px] font-semibold tabular-nums"
              :class="attentionTab === 'overdue'
                ? (overdueTotal > 0 ? 'bg-rose-100 text-rose-700 dark:bg-rose-900/30 dark:text-rose-300' : 'bg-muted text-muted-foreground')
                : 'bg-muted text-muted-foreground'"
            >
              {{ overdueLoading ? '—' : overdueTotal }}
            </span>
            <span
              v-if="attentionTab === 'overdue'"
              class="absolute -bottom-px left-0 right-0 h-0.5 bg-primary rounded-full"
              aria-hidden="true"
            />
          </button>
          <button
            type="button"
            class="relative inline-flex items-center gap-2 px-3 py-2 text-xs font-semibold transition-colors"
            :class="attentionTab === 'expiring'
              ? 'text-foreground'
              : 'text-muted-foreground hover:text-foreground'"
            @click="attentionTab = 'expiring'"
          >
            <span
              class="w-1.5 h-1.5 rounded-full"
              :class="expiringSoonCount > 0 ? 'bg-amber-500' : 'bg-muted-foreground/40'"
            />
            {{ t('leases.dashboard.expiringSoon', 'Expiring soon') }}
            <span
              class="inline-flex items-center justify-center rounded-full px-1.5 py-0.5 text-[10px] font-semibold tabular-nums"
              :class="attentionTab === 'expiring'
                ? (expiringSoonCount > 0 ? 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300' : 'bg-muted text-muted-foreground')
                : 'bg-muted text-muted-foreground'"
            >
              {{ statsLoading ? '—' : expiringSoonCount }}
            </span>
            <span
              v-if="attentionTab === 'expiring'"
              class="absolute -bottom-px left-0 right-0 h-0.5 bg-primary rounded-full"
              aria-hidden="true"
            />
          </button>
        </div>

        <!-- Body -->
        <div class="px-5 py-4">
          <!-- Loading -->
          <div v-if="(attentionTab === 'overdue' && overdueLoading) || (attentionTab === 'expiring' && statsLoading)" class="space-y-2">
            <div v-for="i in 4" :key="i" class="h-14 rounded-lg bg-muted animate-pulse" />
          </div>

          <!-- Overdue list -->
          <ul
            v-else-if="attentionTab === 'overdue' && paginatedOverdue.length > 0"
            class="divide-y divide-border rounded-lg border border-border overflow-hidden"
          >
            <li v-for="payment in paginatedOverdue" :key="payment.id">
              <button
                type="button"
                class="w-full flex items-center justify-between px-4 py-3 text-left hover:bg-muted/60 transition-colors"
                @click="router.push({ name: 'lease-detail', params: { id: payment.lease_id } })"
              >
                <div class="flex items-center gap-3 min-w-0">
                  <span
                    class="w-2 h-2 rounded-full shrink-0"
                    :class="getOverdueDays(payment.due_date) > 7 ? 'bg-rose-500' : 'bg-amber-500'"
                    :aria-label="getOverdueDays(payment.due_date) > 7 ? 'critical' : 'warning'"
                  />
                  <div class="min-w-0">
                    <p class="text-sm font-semibold text-foreground truncate">
                      {{ t('leases.dashboard.attention.leaseLabel', 'Lease') }}
                      <span class="font-mono text-xs text-muted-foreground">#{{ (payment.lease_id || '').slice(0, 8) }}</span>
                    </p>
                    <p class="text-[11px] text-muted-foreground mt-0.5 tabular-nums">{{ formatOverdueDays(payment.due_date) }} {{ t('leases.dashboard.attention.overdueSuffix', 'overdue') }}</p>
                  </div>
                </div>
                <div class="flex items-center gap-3 shrink-0 ml-3">
                  <span class="text-sm font-semibold text-rose-600 dark:text-rose-400 tabular-nums">{{ formatPaymentAmount(payment) }}</span>
                  <ChevronRight class="w-4 h-4 text-muted-foreground" />
                </div>
              </button>
            </li>
          </ul>

          <!-- Expiring list -->
          <ul
            v-else-if="attentionTab === 'expiring' && paginatedExpiring.length > 0"
            class="divide-y divide-border rounded-lg border border-border overflow-hidden"
          >
            <li v-for="lease in paginatedExpiring" :key="lease.id">
              <button
                type="button"
                class="w-full flex items-center justify-between px-4 py-3 text-left hover:bg-muted/60 transition-colors"
                @click="router.push({ name: 'lease-detail', params: { id: lease.id } })"
              >
                <div class="flex items-center gap-3 min-w-0">
                  <span class="w-2 h-2 rounded-full shrink-0 bg-amber-500" aria-hidden="true" />
                  <div class="min-w-0">
                    <p class="text-sm font-semibold text-foreground truncate">
                      {{ lease.property_name || lease.property?.title || t('leases.dashboard.attention.leaseLabel', 'Lease') }}
                      <span class="font-mono text-xs text-muted-foreground">#{{ (lease.id || '').slice(0, 8) }}</span>
                    </p>
                    <p class="text-[11px] text-muted-foreground mt-0.5 tabular-nums">{{ formatExpiresIn(lease.end_date) }} · {{ formatDate(lease.end_date) }}</p>
                  </div>
                </div>
                <div class="flex items-center gap-3 shrink-0 ml-3">
                  <span class="text-sm font-semibold text-foreground tabular-nums">{{ formatLeaseRentAmount(lease) }}</span>
                  <ChevronRight class="w-4 h-4 text-muted-foreground" />
                </div>
              </button>
            </li>
          </ul>

          <!-- Empty state -->
          <div v-else class="flex flex-col items-center justify-center py-10 rounded-lg border border-dashed border-border bg-muted/20 gap-2">
            <CheckCircle2 class="w-6 h-6 text-primary" />
            <span class="text-sm font-medium text-foreground">
              {{ attentionTab === 'overdue'
                ? t('leases.dashboard.attention.noOverdue', 'No overdue payments — all clear')
                : t('leases.dashboard.attention.noExpiring', 'No leases expiring soon') }}
            </span>
          </div>

          <!-- Pagination -->
          <div v-if="attentionTotalPages > 1" class="flex items-center justify-between mt-4 px-1">
            <p class="text-[11px] text-muted-foreground tabular-nums">
              {{ t('common.pagination.showing', 'Showing') }}
              <span class="font-semibold text-foreground">{{ (attentionPage - 1) * attentionPageSize + 1 }}</span>
              –
              <span class="font-semibold text-foreground">{{ Math.min(attentionPage * attentionPageSize, attentionTotal) }}</span>
              {{ t('common.pagination.of', 'of') }}
              <span class="font-semibold text-foreground">{{ attentionTotal }}</span>
            </p>
            <div class="flex items-center gap-1">
              <button
                type="button"
                class="inline-flex items-center justify-center w-8 h-8 rounded-md border border-border bg-card text-muted-foreground hover:text-foreground hover:bg-muted disabled:opacity-40 disabled:cursor-not-allowed transition-colors"
                :disabled="attentionPage <= 1"
                @click="attentionPage = Math.max(1, attentionPage - 1)"
              >
                <ChevronLeft class="w-4 h-4" />
              </button>
              <span class="px-2.5 text-xs font-semibold text-foreground tabular-nums">
                {{ attentionPage }} / {{ attentionTotalPages }}
              </span>
              <button
                type="button"
                class="inline-flex items-center justify-center w-8 h-8 rounded-md border border-border bg-card text-muted-foreground hover:text-foreground hover:bg-muted disabled:opacity-40 disabled:cursor-not-allowed transition-colors"
                :disabled="attentionPage >= attentionTotalPages"
                @click="attentionPage = Math.min(attentionTotalPages, attentionPage + 1)"
              >
                <ChevronRight class="w-4 h-4" />
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Expiring Leases section removed — merged into Needs Attention tab above. -->
    </div>
  </div>
</template>
