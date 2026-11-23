<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter, RouterLink } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { Receipt, AlertTriangle, CheckCircle2, Clock, ArrowUpRight, ChevronLeft, ChevronRight, Info } from 'lucide-vue-next'
import DateTimeDisplay from '@/components/ui/DateTimeDisplay.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import { rentalPaymentApi, type RentPayment } from '@/services/rentalPaymentApi'
import { useToast } from '@/composables/useToast'
import { useRolePermissions } from '@/composables/useRolePermissions'
import LockOverlay from '@/components/ui/LockOverlay.vue'

const router = useRouter()
const route = useRoute()
const { record403Permission } = useRolePermissions()
const { t } = useTranslation()
const toast = useToast()

type TabKind = 'due_in_range' | 'overdue' | 'pending'
const activeTab = ref<TabKind>('due_in_range')
const allPayments = ref<RentPayment[]>([])
const payments = ref<RentPayment[]>([])
const financialSummary = ref<Record<string, unknown>>({})
/** Dates the loaded `financialSummary` was fetched for (avoids mixing KPIs with a stale range). */
const financialSummaryRange = ref<{ start: string; end: string } | null>(null)
const isLoading = ref(true)
const isLoadingSummary = ref(false)
const isProcessingOverdue = ref(false)
const overdueTotal = ref(0)
/** True after first GET /rental/payments/overdue (KPI uses this total, not a loose "past due" row count). */
const overdueKpiReady = ref(false)
const pendingTotal = ref(0)

// Pagination
const page = ref(1)
const pageSize = ref(10)
const totalCount = ref(0)
const totalPages = computed(() => (totalCount.value > 0 ? Math.ceil(totalCount.value / pageSize.value) : 0))
const pageFrom = computed(() => (totalCount.value === 0 ? 0 : (page.value - 1) * pageSize.value + 1))
const pageTo = computed(() => Math.min(page.value * pageSize.value, totalCount.value))

/** Server-side pagination: set payments + totalCount from API response */
function setPageData(result: { payments: typeof payments.value; total: number }) {
  payments.value = result.payments
  totalCount.value = result.total
  // Also keep allPayments in sync for any code that reads it
  allPayments.value = result.payments
}

const _start = new Date()
_start.setMonth(_start.getMonth() - 1)
const startDate = ref(_start.toISOString().slice(0, 10))
const endDate = ref(new Date().toISOString().slice(0, 10))

const breadcrumbItems = computed(() => [
  { label: t('leases.title', 'Lease Management'), path: '/lease-management' },
  { label: t('rentPayments.title', 'Rent Payments'), path: '/lease-management/rent-payments' },
])

const loadDueInRange = async () => {
  if (!startDate.value || !endDate.value) return
  isLoading.value = true
  try {
    const res = await rentalPaymentApi.listPayments({
      page: page.value,
      page_size: pageSize.value,
    })
    setPageData({ payments: res.payments || [], total: res.total || 0 })
  } catch (e: unknown) {
    const err = e as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('leases:read')
    else {
      console.error('Failed to load rent payments:', e)
      toast.error(t('rentPayments.loadError', 'Failed to load rent payments'))
    }
    payments.value = []
    totalCount.value = 0
  } finally {
    isLoading.value = false
  }
}

const loadFinancialSummary = async () => {
  if (!startDate.value || !endDate.value) return
  const start = startDate.value
  const end = endDate.value
  isLoadingSummary.value = true
  try {
    financialSummary.value = await rentalPaymentApi.getFinancialSummary(start, end)
    financialSummaryRange.value = { start, end }
  } catch (e) {
    console.error('Failed to load financial summary:', e)
    financialSummary.value = {}
    financialSummaryRange.value = null
  } finally {
    isLoadingSummary.value = false
  }
}

const loadOverdue = async () => {
  isLoading.value = true
  try {
    const res = await rentalPaymentApi.getOverduePayments({ page: page.value, page_size: pageSize.value })
    setPageData({ payments: res.payments || [], total: res.total || 0 })
    overdueTotal.value = res.total || res.payments?.length || 0
  } catch (e: unknown) {
    const err = e as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('leases:read')
    else {
      console.error('Failed to load overdue payments:', e)
      toast.error(t('rentPayments.loadError', 'Failed to load rent payments'))
    }
    payments.value = []
    overdueTotal.value = 0
    totalCount.value = 0
  } finally {
    isLoading.value = false
  }
}

const loadPending = async () => {
  isLoading.value = true
  try {
    const res = await rentalPaymentApi.getPendingPayments({ page: page.value, page_size: pageSize.value })
    setPageData({ payments: res.payments || [], total: res.total || 0 })
    pendingTotal.value = res.total || res.payments?.length || 0
  } catch (e: unknown) {
    const err = e as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('leases:read')
    else {
      console.error('Failed to load pending payments:', e)
      toast.error(t('rentPayments.loadError', 'Failed to load rent payments'))
    }
    payments.value = []
    pendingTotal.value = 0
    totalCount.value = 0
  } finally {
    isLoading.value = false
  }
}

const loadAll = () => {
  const tabLoader =
    activeTab.value === 'overdue' ? loadOverdue()
    : activeTab.value === 'pending' ? loadPending()
    : loadDueInRange()
  void Promise.all([tabLoader, loadFinancialSummary()])
}

function setTab(tab: TabKind) {
  activeTab.value = tab
  page.value = 1
  if (tab === 'overdue') loadOverdue()
  else if (tab === 'pending') loadPending()
  else loadDueInRange()
}

const handleProcessOverdue = async () => {
  const lateFeePercent = 5
  const basisPoints = lateFeePercent * 100
  isProcessingOverdue.value = true
  try {
    const res = await rentalPaymentApi.processOverduePayments(basisPoints)
    toast.success(
      t('rentPayments.processOverdueSuccess', 'Processed {{count}} overdue payment(s).', {
        count: res.processed_count ?? 0,
      }),
    )
    loadAll()
    loadOverdueCount()
    loadPendingCount()
  } catch (e) {
    console.error('Failed to process overdue:', e)
    toast.error(t('rentPayments.processOverdueError', 'Failed to process overdue payments'))
  } finally {
    isProcessingOverdue.value = false
  }
}

const formatCurrency = (amount: number, currency = 'XOF') => {
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' '); return (currency === 'XOF' || currency === 'XAF') ? f + ' FCFA' : f + ' ' + currency
}

/** Format number without currency symbol — for KPI cards */
const formatAmount = (amount: number) =>
  String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')

/** Export current tab data as CSV */
function exportLedger() {
  if (allPayments.value.length === 0) {
    toast.warning(t('rentPayments.noDataToExport', 'No data to export'))
    return
  }

  const headers = [
    t('rentPayments.table.lease', 'Lease'),
    t('rentPayments.table.dueDate', 'Due Date'),
    t('rentPayments.table.amountDue', 'Amount Due'),
    t('rentPayments.table.amountPaid', 'Amount Paid'),
    t('rentPayments.table.status', 'Status'),
  ]

  const currency = allPayments.value.find((p) => p.amount_due?.currency)?.amount_due?.currency || 'XOF'

  const rows = allPayments.value.map((p) => [
    p.lease_id?.slice(0, 8) ?? '—',
    p.due_date?.slice(0, 10) ?? '—',
    `${currency} ${p.amount_due?.amount ?? 0}`,
    `${currency} ${p.amount_paid?.amount ?? 0}`,
    p.status ?? '—',
  ])

  const csvContent = [
    headers.join(','),
    ...rows.map((row) =>
      row.map((cell) => {
        const str = String(cell)
        return str.includes(',') || str.includes('"') ? `"${str.replace(/"/g, '""')}"` : str
      }).join(',')
    ),
  ].join('\n')

  const blob = new Blob(['\uFEFF' + csvContent], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `ledger-${activeTab.value}-${startDate.value}-${endDate.value}.csv`
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(url)

  toast.success(t('rentPayments.exportSuccess', 'Ledger exported successfully'))
}

const getStatusBadgeClass = (status: string) => {
  const map: Record<string, string> = {
    pending: 'bg-amber-50 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300 ring-1 ring-amber-200 dark:ring-amber-800/40',
    partial: 'bg-primary-50 text-primary-700 dark:bg-primary-700/30 dark:text-primary-300 ring-1 ring-primary-200 dark:ring-primary-700/40',
    paid: 'bg-primary-50 text-primary-700 dark:bg-primary-700/30 dark:text-primary-300 ring-1 ring-primary-200 dark:ring-primary-700/40',
    overdue: 'bg-rose-50 text-rose-700 dark:bg-rose-900/30 dark:text-rose-300 ring-1 ring-rose-200 dark:ring-rose-800/40',
    cancelled: 'bg-zinc-50 text-zinc-500 dark:bg-zinc-800 dark:text-zinc-400 ring-1 ring-zinc-200 dark:ring-zinc-700',
    refunded: 'bg-violet-50 text-violet-700 dark:bg-violet-900/30 dark:text-violet-300 ring-1 ring-violet-200 dark:ring-violet-800/40',
    failed: 'bg-red-50 text-red-700 dark:bg-red-900/30 dark:text-red-300 ring-1 ring-red-200 dark:ring-red-800/40',
  }
  return map[status] ?? 'bg-muted text-muted-foreground ring-1 ring-border'
}

// Extract a numeric amount from a value that may be a Money object or a plain number
const extractAmount = (val: unknown): number => {
  if (val && typeof val === 'object' && 'amount' in val) {
    const amt = (val as { amount: number }).amount
    return typeof amt === 'number' ? amt : 0
  }
  return typeof val === 'number' ? val : 0
}

/** Billable for a row: base due + late fees (matches backend outstanding formula). */
const billableAmountForPayment = (p: RentPayment) =>
  (p.amount_due?.amount ?? 0) + (p.late_fee_amount?.amount ?? 0)

// Total billed = plain sum of amount_due for every row in the loaded list (all statuses), ignoring currency.
const paymentsBasedTotalBilled = computed(() =>
  allPayments.value.reduce((sum, p) => sum + (p.amount_due?.amount ?? 0), 0),
)
const paymentsBasedTotalPaid = computed(() =>
  allPayments.value.reduce((sum, p) => {
    if (p.status !== 'paid' && p.status !== 'partial') return sum
    return sum + (p.amount_paid?.amount ?? 0)
  }, 0),
)
const paymentsBasedRefunds = computed(() =>
  allPayments.value.reduce((sum, p) => {
    if (p.status !== 'refunded') return sum
    return sum + (p.amount_paid?.amount ?? 0)
  }, 0),
)
/** Collectible remaining: per open row (due + late_fee − paid), not (Σ billed − Σ paid). */
const paymentsBasedOutstanding = computed(() =>
  allPayments.value.reduce((sum, p) => {
    if (p.status !== 'pending' && p.status !== 'partial' && p.status !== 'overdue') return sum
    const billable = billableAmountForPayment(p)
    const paid = p.amount_paid?.amount ?? 0
    return sum + Math.max(0, billable - paid)
  }, 0),
)
const paymentsBasedBackendOverdueCount = computed(() => {
  const now = new Date()
  return allPayments.value.filter((p) => {
    if (p.status === 'paid' || p.status === 'cancelled' || p.status === 'refunded' || p.status === 'failed') return false
    if (p.status === 'overdue') return true
    if (p.status !== 'pending') return false
    const due = p.due_date ? new Date(p.due_date) : null
    return !!(due && due < now)
  }).length
})
const paymentsBasedCurrency = computed(() =>
  allPayments.value.find((p) => p.amount_due?.currency)?.amount_due?.currency || 'XOF',
)

const summaryTotalDue = computed(() => {
  if (allPayments.value.length > 0) return paymentsBasedTotalBilled.value
  const fs = financialSummary.value
  return extractAmount(fs?.total_due ?? fs?.totalDue) || 0
})
const summaryTotalPaid = computed(() => {
  if (allPayments.value.length > 0) return paymentsBasedTotalPaid.value
  const fs = financialSummary.value
  return extractAmount(fs?.total_collected ?? fs?.totalCollected)
    || extractAmount(fs?.total_paid ?? fs?.totalPaid) || 0
})
const summaryCurrency = computed(() => {
  const o = financialSummary.value?.total_outstanding ?? (financialSummary.value as Record<string, unknown>)?.totalOutstanding
  if (o && typeof o === 'object' && 'currency' in o && (o as { currency: string }).currency) {
    return (o as { currency: string }).currency
  }
  return paymentsBasedCurrency.value
})
const summaryOverdueCount = computed(() => {
  if (overdueKpiReady.value) return overdueTotal.value
  if (allPayments.value.length > 0) return paymentsBasedBackendOverdueCount.value
  const v = financialSummary.value?.overdue_count ?? (financialSummary.value as Record<string, unknown>)?.overdueCount
  return typeof v === 'number' ? v : 0
})
const summaryOutstanding = computed(() => {
  const fs = financialSummary.value as Record<string, unknown> | undefined
  const raw = fs?.total_outstanding ?? fs?.totalOutstanding
  const apiOutstanding =
    raw !== undefined && raw !== null ? Math.max(0, extractAmount(raw)) : null

  const rangeOk =
    financialSummaryRange.value?.start === startDate.value
    && financialSummaryRange.value?.end === endDate.value

  if (activeTab.value === 'due_in_range' && rangeOk && apiOutstanding !== null) {
    return apiOutstanding
  }

  if (allPayments.value.length > 0) return paymentsBasedOutstanding.value
  if (apiOutstanding !== null) return apiOutstanding
  return Math.max(0, summaryTotalDue.value - summaryTotalPaid.value)
})
const summaryRefunds = computed(() => {
  if (allPayments.value.length > 0) return paymentsBasedRefunds.value
  const fs = financialSummary.value as Record<string, unknown>
  return extractAmount(fs.total_refunded ?? fs.totalRefunded) || 0
})
const summaryNetCollected = computed(() => Math.max(0, summaryTotalPaid.value - summaryRefunds.value))
const summaryCollectionRate = computed(() => {
  if (summaryTotalDue.value <= 0) return summaryTotalPaid.value > 0 ? 100 : 0
  return Math.min(100, Math.round((summaryTotalPaid.value / summaryTotalDue.value) * 100))
})

const loadOverdueCount = async () => {
  try {
    const res = await rentalPaymentApi.getOverduePayments({ page: 1, page_size: 1 })
    overdueTotal.value = res.total ?? res.payments?.length ?? 0
  } catch {
    overdueTotal.value = 0
  } finally {
    overdueKpiReady.value = true
  }
}
const loadPendingCount = async () => {
  try {
    const res = await rentalPaymentApi.getPendingPayments({ page: 1, page_size: 1 })
    pendingTotal.value = res.total ?? 0
  } catch {
    pendingTotal.value = 0
  }
}

watch([startDate, endDate], () => {
  if (startDate.value && endDate.value) {
    page.value = 1
    loadAll()
  }
}, { immediate: false })

watch([page, pageSize], () => {
  // Re-fetch from server with new page/pageSize
  if (activeTab.value === 'overdue') loadOverdue()
  else if (activeTab.value === 'pending') loadPending()
  else loadDueInRange()
}, { immediate: false })

onMounted(() => {
  const initialTab = String(route.query.tab || '')
  if (initialTab === 'overdue' || initialTab === 'pending' || initialTab === 'due_in_range') {
    activeTab.value = initialTab as TabKind
  }
  if (activeTab.value === 'overdue') loadOverdue()
  else if (activeTab.value === 'pending') loadPending()
  else loadDueInRange()
  loadFinancialSummary()
  loadOverdueCount()
  loadPendingCount()
})

const noPaymentsHintText = computed(() =>
  t('rentPayments.noPaymentsHint', { overdue: overdueTotal.value, pending: pendingTotal.value })
)

const durationRangeLabel = computed(() => {
  if (!startDate.value || !endDate.value) return ''
  return `${startDate.value} → ${endDate.value}`
})

/** Days overdue for a payment (0 if not overdue) */
function daysOverdue(p: RentPayment): number {
  if (p.status === 'paid' || p.status === 'cancelled' || p.status === 'refunded' || p.status === 'failed') return 0
  if (!p.due_date) return 0
  const due = new Date(p.due_date)
  const now = new Date()
  const diff = Math.floor((now.getTime() - due.getTime()) / (1000 * 60 * 60 * 24))
  return Math.max(0, diff)
}

/** Payment progress: amount_paid / amount_due as percentage */
function paymentProgress(p: RentPayment): number {
  const due = p.amount_due?.amount ?? 0
  const paid = p.amount_paid?.amount ?? 0
  if (due <= 0) return paid > 0 ? 100 : 0
  return Math.min(100, Math.round((paid / due) * 100))
}
</script>

<template>
  <div class="bg-background text-foreground">
    <LockOverlay permission="leases:read" />
    <div class="max-w-[1920px] mx-auto space-y-8">
      <!-- Breadcrumb -->
      <Breadcrumb v-if="breadcrumbItems.length" :items="breadcrumbItems" />

      <!-- Page Header -->
      <div class="space-y-4">
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <h1 class="text-2xl font-bold tracking-tight text-foreground">{{ t('rentPayments.title', 'Financial Ledger') }}</h1>
            <p class="text-sm text-muted-foreground mt-1">{{ t('rentPayments.description', 'Real-time revenue tracking & collection status') }}</p>
          </div>
        </div>

        <!-- Date range (separate row, compact) -->
        <div class="flex items-center gap-3">
          <span class="text-[10px] font-semibold text-muted-foreground uppercase tracking-widest shrink-0">{{ t('rentPayments.dateRange', 'Period') }}</span>
          <DatePicker
            v-model="startDate"
            :max="endDate"
            :placeholder="t('rentPayments.startDate', 'Start')"
            size="sm"
            class="w-[140px]"
          />
          <span class="text-muted-foreground/50 text-sm">–</span>
          <DatePicker
            v-model="endDate"
            :min="startDate"
            :placeholder="t('rentPayments.endDate', 'End')"
            size="sm"
            class="w-[140px]"
          />
        </div>
      </div>

      <!-- Info Banner -->
      <div
        class="rounded-xl border border-primary-200/70 bg-primary-50/60 dark:border-primary-900/50 dark:bg-primary-700/30 px-4 py-3 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between"
      >
        <p class="text-sm text-muted-foreground leading-relaxed">
          {{
            t(
              'rentPayments.financialLedgerHint',
              'Recording rent here is separate from the renter ledger. Open Accounts to create a financial account for a lease so rent posts to a formal ledger.',
            )
          }}
        </p>
        <RouterLink
          :to="{ name: 'accounts' }"
          class="text-sm font-semibold text-primary hover:underline whitespace-nowrap shrink-0"
        >
          {{ t('rentPayments.openAccounts', 'Open Accounts') }}
        </RouterLink>
      </div>

      <!-- KPI Cards -->
      <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <!-- Net Collected -->
        <div class="bg-card rounded-xl border border-border px-4 py-3.5">
          <div class="flex items-center justify-between mb-2">
            <span class="text-[11px] font-semibold uppercase tracking-wide text-muted-foreground leading-none">
              {{ t('rentPayments.summaryNetCollected', 'Net Collected') }}
            </span>
            <div class="w-6 h-6 rounded-md bg-primary-700/10 flex items-center justify-center">
              <Receipt class="w-3 h-3 text-primary-700" />
            </div>
          </div>
          <p v-if="isLoadingSummary" class="h-6 w-24 bg-muted rounded animate-pulse" />
          <p v-else class="text-xl font-semibold text-foreground tabular-nums leading-tight">{{ formatAmount(summaryNetCollected) }}</p>
          <p v-if="!isLoadingSummary" class="text-[11px] text-muted-foreground mt-1 leading-tight">
            <span v-if="summaryCollectionRate > 0" class="text-primary font-medium">{{ summaryCollectionRate }}%</span>
            <span v-if="summaryCollectionRate > 0"> · </span>
            {{ t('rentPayments.summaryRefunds', 'Refunds') }}: {{ formatAmount(summaryRefunds) }}
          </p>
        </div>

        <!-- Total Billed -->
        <div class="bg-card rounded-xl border border-border px-4 py-3.5">
          <div class="flex items-center justify-between mb-2">
            <span class="text-[11px] font-semibold uppercase tracking-wide text-muted-foreground leading-none">
              {{ t('rentPayments.summaryTotalDue', 'Total Billed') }}
            </span>
            <div class="w-6 h-6 rounded-md bg-muted flex items-center justify-center">
              <Clock class="w-3 h-3 text-muted-foreground" />
            </div>
          </div>
          <p v-if="isLoadingSummary" class="h-6 w-24 bg-muted rounded animate-pulse" />
          <p v-else class="text-xl font-semibold text-foreground tabular-nums leading-tight">{{ formatAmount(summaryTotalDue) }}</p>
          <p v-if="!isLoadingSummary" class="text-[11px] text-muted-foreground mt-1 leading-tight">{{ startDate }} — {{ endDate }}</p>
        </div>

        <!-- Outstanding -->
        <div class="bg-card rounded-xl border border-border px-4 py-3.5">
          <div class="flex items-center justify-between mb-2">
            <span class="text-[11px] font-semibold uppercase tracking-wide text-amber-500 leading-none">
              {{ t('rentPayments.riskExposure', 'Outstanding') }}
            </span>
            <div class="w-6 h-6 rounded-md bg-amber-100 flex items-center justify-center">
              <AlertTriangle class="w-3 h-3 text-amber-600" />
            </div>
          </div>
          <p v-if="isLoadingSummary" class="h-6 w-24 bg-muted rounded animate-pulse" />
          <p v-else class="text-xl font-semibold text-amber-600 tabular-nums leading-tight">{{ formatAmount(summaryOutstanding) }}</p>
          <p v-if="!isLoadingSummary && Number(summaryOutstanding) > 0" class="text-[11px] text-amber-500 mt-1 leading-tight">{{ t('features.dashboard.kpi.financialOverview.arrearsToCollect', 'Requires attention') }}</p>
        </div>

        <!-- Overdue -->
        <div class="bg-card rounded-xl border border-border px-4 py-3.5">
          <div class="flex items-center justify-between mb-2">
            <span class="text-[11px] font-semibold uppercase tracking-wide leading-none" :class="summaryOverdueCount > 0 ? 'text-rose-500' : 'text-muted-foreground'">
              {{ t('rentPayments.summaryOverdue', 'Overdue') }}
            </span>
            <div class="w-6 h-6 rounded-md bg-rose-100 flex items-center justify-center">
              <AlertTriangle class="w-3 h-3 text-rose-600" />
            </div>
          </div>
          <p v-if="isLoadingSummary" class="h-6 w-12 bg-muted rounded animate-pulse" />
          <p v-else class="text-xl font-semibold tabular-nums leading-tight" :class="summaryOverdueCount > 0 ? 'text-rose-600' : 'text-foreground'">{{ summaryOverdueCount }}</p>
          <button
            v-if="!isLoadingSummary && summaryOverdueCount > 0"
            type="button"
            class="text-[11px] text-rose-600 font-medium mt-1 hover:text-rose-700 transition-colors leading-tight"
            :disabled="isProcessingOverdue"
            @click="handleProcessOverdue"
          >
            {{ isProcessingOverdue ? t('common.loading', 'Processing...') : t('rentPayments.applyLateFeesToOverdue', 'Apply late fees to overdue') }}
          </button>
        </div>
      </div>

      <!-- Payments Table -->
      <div class="bg-card rounded-xl border border-border overflow-hidden">
        <!-- Tab bar inside table -->
        <div class="px-4 sm:px-6 lg:px-10 py-4 sm:py-6 border-b border-border flex flex-col sm:flex-row justify-between items-start sm:items-center gap-3 sm:gap-4">
          <div class="flex bg-muted/60 p-1 rounded-xl border border-border overflow-x-auto max-w-full">
            <button
              type="button"
              :class="activeTab === 'due_in_range' ? 'bg-card text-primary shadow-sm' : 'text-muted-foreground hover:text-foreground'"
              class="px-3 sm:px-6 py-2 text-[10px] sm:text-[11px] font-semibold uppercase tracking-widest rounded-xl transition-all whitespace-nowrap"
              @click="setTab('due_in_range')"
            >{{ t('rentPayments.tabDueInRange', 'Due in Range') }}</button>
            <button
              type="button"
              :class="activeTab === 'overdue' ? 'bg-card text-primary shadow-sm' : 'text-muted-foreground hover:text-foreground'"
              class="px-3 sm:px-6 py-2 text-[10px] sm:text-[11px] font-semibold uppercase tracking-widest rounded-xl transition-all flex items-center gap-1.5 whitespace-nowrap"
              @click="setTab('overdue')"
            >
              {{ t('rentPayments.tabOverdue', 'Overdue') }}
              <span v-if="overdueTotal > 0" class="rounded-full bg-rose-500 text-white px-1.5 py-0.5 text-[10px] font-semibold leading-none">{{ overdueTotal }}</span>
            </button>
            <button
              type="button"
              :class="activeTab === 'pending' ? 'bg-card text-primary shadow-sm' : 'text-muted-foreground hover:text-foreground'"
              class="px-6 py-2 text-[11px] font-semibold uppercase tracking-widest rounded-xl transition-all flex items-center gap-1.5"
              @click="setTab('pending')"
            >
              {{ t('rentPayments.tabPending', 'Pending') }}
              <span v-if="pendingTotal > 0" class="rounded-full bg-amber-500 text-white px-1.5 py-0.5 text-[10px] font-semibold leading-none">{{ pendingTotal }}</span>
            </button>
          </div>
          <button
            class="px-4 sm:px-6 py-2.5 sm:py-3 bg-primary text-white text-[10px] sm:text-[11px] font-semibold uppercase tracking-widest rounded-xl hover:bg-primary-700 transition-colors shrink-0"
            @click="exportLedger"
          >
            {{ t('rentPayments.exportLedger', 'Export Ledger') }}
          </button>
        </div>
        <!-- Mobile card view -->
        <div class="sm:hidden">
          <!-- Loading -->
          <div v-if="isLoading" class="px-4 py-16 text-center">
            <div class="inline-block animate-spin rounded-full h-8 w-8 border-2 border-primary border-t-transparent" />
          </div>
          <!-- Empty -->
          <div v-else-if="payments.length === 0" class="px-4 py-16 text-center">
            <div class="max-w-sm mx-auto">
              <div class="w-12 h-12 rounded-xl bg-muted flex items-center justify-center mx-auto mb-4">
                <Receipt class="w-6 h-6 text-muted-foreground" />
              </div>
              <p v-if="activeTab === 'due_in_range' && (overdueTotal > 0 || pendingTotal > 0)" class="text-sm text-muted-foreground mb-3">
                {{ t('rentPayments.noPayments', 'No rent payments in this date range.') }}
              </p>
              <p v-if="activeTab === 'due_in_range' && (overdueTotal > 0 || pendingTotal > 0)" class="text-xs text-muted-foreground mb-4">
                {{ noPaymentsHintText }}
              </p>
              <div v-if="activeTab === 'due_in_range' && (overdueTotal > 0 || pendingTotal > 0)" class="flex flex-wrap justify-center gap-2">
                <button
                  v-if="overdueTotal > 0"
                  type="button"
                  class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg bg-rose-50 dark:bg-rose-900/20 text-rose-700 dark:text-rose-400 text-xs font-bold transition-colors hover:bg-rose-100 dark:hover:bg-rose-900/30"
                  @click="setTab('overdue')"
                >
                  {{ t('rentPayments.viewAllOverdue', 'View all overdue') }}
                </button>
                <button
                  v-if="pendingTotal > 0"
                  type="button"
                  class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg bg-amber-50 dark:bg-amber-900/20 text-amber-700 dark:text-amber-400 text-xs font-bold transition-colors hover:bg-amber-100 dark:hover:bg-amber-900/30"
                  @click="setTab('pending')"
                >
                  {{ t('rentPayments.viewAllPending', 'View all pending') }}
                </button>
              </div>
              <p v-else class="text-sm text-muted-foreground">
                {{ activeTab === 'overdue' ? t('rentPayments.noOverdue', 'No overdue payments.') : activeTab === 'pending' ? t('rentPayments.noPending', 'No pending payments.') : t('rentPayments.noPayments', 'No rent payments in this date range.') }}
              </p>
            </div>
          </div>
          <!-- Mobile cards -->
          <div v-else class="divide-y divide-border">
            <div
              v-for="p in payments"
              :key="p.id"
              class="px-4 py-4 active:bg-muted/50 transition-colors"
              @click="router.push(`/lease-management/${p.lease_id}`)"
            >
              <div class="flex items-start justify-between gap-3 mb-3">
                <div class="min-w-0">
                  <span class="font-mono text-xs font-medium text-muted-foreground bg-muted px-2 py-0.5 rounded">
                    #{{ p.lease_id?.slice(-8) ?? '—' }}
                  </span>
                  <div class="mt-1.5">
                    <DateTimeDisplay :value="p.due_date" date-only class="text-xs text-muted-foreground" />
                    <span v-if="daysOverdue(p) > 0" class="text-[10px] font-bold text-rose-500 ml-2">
                      {{ daysOverdue(p) }}d {{ t('rentPayments.overdueSuffix', 'overdue') }}
                    </span>
                  </div>
                </div>
                <span
                  :class="getStatusBadgeClass(p.status)"
                  class="inline-flex px-2 py-0.5 rounded-lg text-[10px] font-bold uppercase tracking-wider shrink-0"
                >
                  {{ t(`rentPayments.statuses.${p.status}`, p.status) }}
                </span>
              </div>
              <div class="flex items-end justify-between gap-3">
                <div class="min-w-0">
                  <p class="text-[10px] font-bold text-muted-foreground uppercase tracking-widest mb-0.5">{{ t('rentPayments.amountDue', 'Due') }} <span class="text-muted-foreground/50 font-normal normal-case">({{ paymentsBasedCurrency }})</span></p>
                  <p class="font-semibold text-foreground tabular-nums text-sm">
                    {{ formatAmount(p.amount_due?.amount ?? 0) }}
                  </p>
                  <p v-if="p.late_fee_amount && p.late_fee_amount.amount > 0" class="text-[10px] text-rose-500 tabular-nums">
                    +{{ formatAmount(p.late_fee_amount.amount) }} {{ t('rentPayments.lateFee', 'late fee') }}
                  </p>
                </div>
                <div class="text-right shrink-0">
                  <p class="text-[10px] font-bold text-muted-foreground uppercase tracking-widest mb-0.5">{{ t('rentPayments.amountPaid', 'Paid') }}</p>
                  <p class="tabular-nums text-sm" :class="(p.amount_paid?.amount ?? 0) > 0 ? 'font-semibold text-primary dark:text-primary-400' : 'text-muted-foreground'">
                    {{ formatAmount(p.amount_paid?.amount ?? 0) }}
                  </p>
                </div>
              </div>
              <!-- Progress bar on mobile -->
              <div class="flex items-center gap-2 mt-3">
                <div class="flex-1 h-1.5 rounded-full bg-muted overflow-hidden">
                  <div
                    class="h-full rounded-full transition-all"
                    :class="[
                      p.status === 'paid' ? 'bg-primary-500' :
                      p.status === 'overdue' ? 'bg-rose-500' :
                      p.status === 'partial' ? 'bg-primary-500' :
                      'bg-zinc-300 dark:bg-zinc-600'
                    ]"
                    :style="{ width: `${paymentProgress(p)}%` }"
                  />
                </div>
                <span class="text-[10px] font-bold tabular-nums text-muted-foreground w-8 text-right shrink-0">{{ paymentProgress(p) }}%</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Desktop table view -->
        <div class="hidden sm:block overflow-x-auto">
          <table class="w-full text-left">
            <thead class="bg-muted/40">
              <tr>
                <th class="px-10 py-5 text-[10px] font-semibold text-muted-foreground uppercase tracking-[0.2em]">{{ t('rentPayments.leaseId', 'Lease ID') }}</th>
                <th class="px-6 py-5 text-[10px] font-semibold text-muted-foreground uppercase tracking-[0.2em]">{{ t('rentPayments.dueDate', 'Due Date') }}</th>
                <th class="px-6 py-5 text-[10px] font-semibold text-muted-foreground uppercase tracking-[0.2em]">{{ t('rentPayments.amountDue', 'Amount Due') }} <span class="text-muted-foreground/50 font-normal normal-case">({{ paymentsBasedCurrency }})</span></th>
                <th class="hidden md:table-cell px-6 py-5 text-[10px] font-semibold text-muted-foreground uppercase tracking-[0.2em]">{{ t('rentPayments.amountPaid', 'Paid') }} <span class="text-muted-foreground/50 font-normal normal-case">({{ paymentsBasedCurrency }})</span></th>
                <th class="px-6 py-5 text-[10px] font-semibold text-muted-foreground uppercase tracking-[0.2em]">{{ t('rentPayments.status', 'Status') }}</th>
                <th class="px-6 py-5 text-[10px] font-semibold text-muted-foreground uppercase tracking-[0.2em] text-right">{{ t('rentPayments.actions', 'Actions') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border">
              <!-- Loading -->
              <template v-if="isLoading">
                <tr>
                  <td colspan="7" class="px-6 py-16 text-center">
                    <div class="inline-block animate-spin rounded-full h-8 w-8 border-2 border-primary border-t-transparent" />
                  </td>
                </tr>
              </template>
              <!-- Empty -->
              <template v-else-if="payments.length === 0">
                <tr>
                  <td colspan="7" class="px-6 py-16 text-center">
                    <div class="max-w-sm mx-auto">
                      <div class="w-12 h-12 rounded-xl bg-muted flex items-center justify-center mx-auto mb-4">
                        <Receipt class="w-6 h-6 text-muted-foreground" />
                      </div>
                      <p v-if="activeTab === 'due_in_range' && (overdueTotal > 0 || pendingTotal > 0)" class="text-sm text-muted-foreground mb-3">
                        {{ t('rentPayments.noPayments', 'No rent payments in this date range.') }}
                      </p>
                      <p v-if="activeTab === 'due_in_range' && (overdueTotal > 0 || pendingTotal > 0)" class="text-xs text-muted-foreground mb-4">
                        {{ noPaymentsHintText }}
                      </p>
                      <div v-if="activeTab === 'due_in_range' && (overdueTotal > 0 || pendingTotal > 0)" class="flex flex-wrap justify-center gap-2">
                        <button
                          v-if="overdueTotal > 0"
                          type="button"
                          class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg bg-rose-50 dark:bg-rose-900/20 text-rose-700 dark:text-rose-400 text-xs font-bold transition-colors hover:bg-rose-100 dark:hover:bg-rose-900/30"
                          @click="setTab('overdue')"
                        >
                          {{ t('rentPayments.viewAllOverdue', 'View all overdue') }}
                        </button>
                        <button
                          v-if="pendingTotal > 0"
                          type="button"
                          class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg bg-amber-50 dark:bg-amber-900/20 text-amber-700 dark:text-amber-400 text-xs font-bold transition-colors hover:bg-amber-100 dark:hover:bg-amber-900/30"
                          @click="setTab('pending')"
                        >
                          {{ t('rentPayments.viewAllPending', 'View all pending') }}
                        </button>
                      </div>
                      <p v-else class="text-sm text-muted-foreground">
                        {{ activeTab === 'overdue' ? t('rentPayments.noOverdue', 'No overdue payments.') : activeTab === 'pending' ? t('rentPayments.noPending', 'No pending payments.') : t('rentPayments.noPayments', 'No rent payments in this date range.') }}
                      </p>
                    </div>
                  </td>
                </tr>
              </template>
              <!-- Rows -->
              <tr
                v-for="p in payments"
                :key="p.id"
                class="group hover:bg-muted/40 transition-colors cursor-pointer"
                @click="router.push(`/lease-management/${p.lease_id}`)"
              >
                <!-- Lease -->
                <td class="px-4 lg:px-6 py-4">
                  <span class="font-mono text-xs font-medium text-muted-foreground bg-muted px-2 py-1 rounded">
                    #{{ p.lease_id?.slice(-8) ?? '—' }}
                  </span>
                </td>
                <!-- Due Date -->
                <td class="px-4 lg:px-6 py-4">
                  <DateTimeDisplay :value="p.due_date" date-only />
                  <p v-if="daysOverdue(p) > 0" class="text-[10px] font-bold text-rose-500 mt-0.5">
                    {{ daysOverdue(p) }}d {{ t('rentPayments.overdueSuffix', 'overdue') }}
                  </p>
                </td>
                <!-- Amount Due -->
                <td class="px-4 lg:px-6 py-4">
                  <span class="font-semibold text-foreground tabular-nums text-sm">
                    {{ formatAmount(p.amount_due?.amount ?? 0) }}
                  </span>
                </td>
                <!-- Amount Paid -->
                <td class="hidden md:table-cell px-4 lg:px-6 py-4">
                  <span class="tabular-nums text-sm" :class="(p.amount_paid?.amount ?? 0) > 0 ? 'font-semibold text-primary dark:text-primary-400' : 'text-muted-foreground'">
                    {{ formatAmount(p.amount_paid?.amount ?? 0) }}
                  </span>
                  <p v-if="p.late_fee_amount && p.late_fee_amount.amount > 0" class="text-[10px] text-rose-500 mt-0.5 tabular-nums">
                    +{{ formatAmount(p.late_fee_amount.amount) }} {{ t('rentPayments.lateFee', 'late fee') }}
                  </p>
                </td>
                <!-- Progress -->
                <td class="hidden lg:table-cell px-6 py-4">
                  <div class="flex items-center gap-2 min-w-[100px]">
                    <div class="flex-1 h-1.5 rounded-full bg-muted overflow-hidden">
                      <div
                        class="h-full rounded-full transition-all"
                        :class="[
                          p.status === 'paid' ? 'bg-primary-500' :
                          p.status === 'overdue' ? 'bg-rose-500' :
                          p.status === 'partial' ? 'bg-primary-500' :
                          'bg-zinc-300 dark:bg-zinc-600'
                        ]"
                        :style="{ width: `${paymentProgress(p)}%` }"
                      />
                    </div>
                    <span class="text-[10px] font-bold tabular-nums text-muted-foreground w-8 text-right">{{ paymentProgress(p) }}%</span>
                  </div>
                </td>
                <!-- Status -->
                <td class="px-4 lg:px-6 py-4">
                  <span
                    :class="getStatusBadgeClass(p.status)"
                    class="inline-flex px-2.5 py-1 rounded-lg text-[10px] font-bold uppercase tracking-wider"
                  >
                    {{ t(`rentPayments.statuses.${p.status}`, p.status) }}
                  </span>
                </td>
                <!-- Actions -->
                <td class="px-4 lg:px-6 py-4">
                  <button
                    type="button"
                    class="inline-flex items-center gap-1 text-xs font-medium text-primary hover:underline"
                    @click.stop="router.push(`/lease-management/${p.lease_id}`)"
                  >
                    {{ t('rentPayments.viewLease', 'View lease') }}
                    <ArrowUpRight class="w-3 h-3" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Pagination -->
        <div class="flex items-center justify-between gap-3 px-4 sm:px-6 py-3 sm:py-4 border-t border-border">
          <p class="text-xs text-muted-foreground min-w-0 truncate">
            <template v-if="totalCount > 0">
              <span class="hidden sm:inline">
                {{ t('common.pagination.showing', 'Showing') }}
                <span class="font-semibold text-foreground">{{ pageFrom }}–{{ pageTo }}</span>
                {{ t('common.pagination.of', 'of') }}
                <span class="font-semibold text-foreground">{{ totalCount }}</span>
              </span>
              <span class="sm:hidden font-semibold text-foreground">{{ pageFrom }}–{{ pageTo }} / {{ totalCount }}</span>
            </template>
            <template v-else>{{ t('common.pagination.noResults', 'No results') }}</template>
          </p>

          <div class="flex items-center gap-1.5 sm:gap-2 shrink-0">
            <select
              v-model.number="pageSize"
              class="hidden sm:block rounded-lg border border-border bg-background px-2.5 py-1.5 text-xs font-medium text-muted-foreground"
            >
              <option :value="10">10</option>
              <option :value="20">20</option>
              <option :value="50">50</option>
            </select>
            <button
              type="button"
              class="inline-flex items-center justify-center w-8 h-8 rounded-lg border border-border hover:bg-muted/60 disabled:opacity-40 transition-colors"
              :disabled="page <= 1 || isLoading"
              @click="page = Math.max(1, page - 1)"
            >
              <ChevronLeft class="w-4 h-4 text-muted-foreground" />
            </button>
            <span class="text-xs font-medium text-muted-foreground tabular-nums px-1">
              {{ page }} <span v-if="totalPages" class="text-muted-foreground/60">/ {{ totalPages }}</span>
            </span>
            <button
              type="button"
              class="inline-flex items-center justify-center w-8 h-8 rounded-lg border border-border hover:bg-muted/60 disabled:opacity-40 transition-colors"
              :disabled="totalPages === 0 || page >= totalPages || isLoading"
              @click="page = Math.min(totalPages || page + 1, page + 1)"
            >
              <ChevronRight class="w-4 h-4 text-muted-foreground" />
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>