<script setup lang="ts">
/**
 * PaymentCenterPage — agency outbound payments hub.
 *
 * Phase A (read-only): KPI strip + filters + list + pagination.
 * Phase B will add the 5-step RecordDisbursementModal + lifecycle transitions.
 * Phase C will add destination management embedded on the OwnerDetail page.
 *
 * Backend source: `/disbursements` + `/disbursements/kpis` + `/disbursements/:id`.
 * Backed by `useDisbursementsStore`.
 */
import { ref, computed, onMounted, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRouter } from 'vue-router'
import {
  PlusCircle,
  Search,
  CalendarClock,
  PenLine,
  Banknote,
  ShieldCheck,
  CheckCircle2,
  FileText,
  // Per-row payee-type icons
  Building2,
  Hammer,
  UserRound,
  Landmark,
  MoreHorizontal,
  SlidersHorizontal,
  ChevronDown,
} from 'lucide-vue-next'
import { useDisbursementsStore } from '@/stores/disbursements'
import type {
  Disbursement,
  DisbursementPayeeType,
  DisbursementStatus,
} from '@/services/disbursementApi'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import Button from '@/components/ui/Button.vue'
import FilterChipGroup, { type ChipOption } from '@/components/ui/FilterChipGroup.vue'
import RecordDisbursementModal from '@/components/disbursements/RecordDisbursementModal.vue'
import DisbursementTransitionMenu from '@/components/disbursements/DisbursementTransitionMenu.vue'
import DisbursementDetailDrawer from '@/components/disbursements/DisbursementDetailDrawer.vue'
import { formatMoneyFromMinor } from '@/utils/accountMoney'
import { formatDateOnly } from '@/utils/formatDateTime'

const { t } = useTranslation()
const router = useRouter()
const store = useDisbursementsStore()

const breadcrumbs = [
  { label: t('common.home', 'Home'), href: '/' },
  { label: t('paymentCenter.title', 'Payment Center') },
]

// ─── Filter chip options ────────────────────────────────────────────────────

// Chip options use `'all'` as the sentinel value for "no filter applied" so
// they match FilterChipGroup's default sentinel (and skip the dot indicator
// on the All chip). The mapping happens in selectType / selectStatus below.
const payeeTypeChips: ChipOption[] = [
  { value: 'all', label: t('paymentCenter.filters.all', 'All') },
  { value: 'owner', label: t('disbursement.payeeType.owner', 'Owner'), dot: 'blue' },
  { value: 'vendor', label: t('disbursement.payeeType.vendor', 'Vendor'), dot: 'neutral' },
  { value: 'renter', label: t('disbursement.payeeType.renter', 'Renter'), dot: 'neutral' },
  { value: 'tax_authority', label: t('disbursement.payeeType.tax_authority', 'Tax Authority'), dot: 'slate' },
  { value: 'other', label: t('disbursement.payeeType.other', 'Other'), dot: 'neutral' },
]

const statusChips: ChipOption[] = [
  { value: 'all', label: t('paymentCenter.filters.all', 'All') },
  { value: 'draft', label: t('disbursement.status.draft', 'Draft'), dot: 'slate' },
  { value: 'pending_signature', label: t('disbursement.status.pending_signature', 'Awaiting Signature'), dot: 'neutral' },
  { value: 'deposited', label: t('disbursement.status.deposited', 'Deposited'), dot: 'blue' },
  { value: 'confirmed', label: t('disbursement.status.confirmed', 'Confirmed'), dot: 'blue' },
  { value: 'validated', label: t('disbursement.status.validated', 'Validated'), dot: 'blue' },
  { value: 'cancelled', label: t('disbursement.status.cancelled', 'Cancelled'), dot: 'slate' },
  { value: 'failed', label: t('disbursement.status.failed', 'Failed'), dot: 'red' },
]

// ─── Payee-type icon helper (used in the PAYEE column thumbnail) ────────────
const PAYEE_TYPE_ICONS: Record<DisbursementPayeeType, typeof Building2> = {
  owner: Building2,
  vendor: Hammer,
  renter: UserRound,
  tax_authority: Landmark,
  other: MoreHorizontal,
}
function payeeTypeIcon(t: DisbursementPayeeType): typeof Building2 {
  return PAYEE_TYPE_ICONS[t] ?? MoreHorizontal
}

// ─── Search debounce ────────────────────────────────────────────────────────

const searchDraft = ref('')
let searchTimer: ReturnType<typeof setTimeout> | null = null

watch(searchDraft, (val) => {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => {
    store.setFilter({ q: val.trim() || undefined })
    store.fetchList()
  }, 300)
})

// ─── KPI cards ──────────────────────────────────────────────────────────────

interface KpiCard {
  key: string
  label: string
  icon: typeof CalendarClock
  count: number
  total: number
  currency: string
  accent: string
}

// Wraps the i18next call so the `{{count}}` interpolation token lives in a
// JS string literal (not inside a Vue mustache, which would re-parse the
// inner `{{...}}` as another interpolation and fail with an unterminated
// string).
function kpiCountLabel(count: number): string {
  return t('paymentCenter.kpi.count', '{{count}} item(s)', { count })
}

const kpiCards = computed<KpiCard[]>(() => {
  const k = store.kpis
  if (!k) return []
  return [
    {
      key: 'due7d',
      label: t('paymentCenter.kpi.dueWithin7d', 'Due within 7 days'),
      icon: CalendarClock,
      count: k.due_within_7d_count,
      total: k.due_within_7d_total,
      currency: k.currency,
      accent: 'text-rose-600',
    },
    {
      key: 'pendingSig',
      label: t('paymentCenter.kpi.pendingSignature', 'Awaiting Signature'),
      icon: PenLine,
      count: k.pending_signature_count,
      total: k.pending_signature_total,
      currency: k.currency,
      accent: 'text-amber-600',
    },
    {
      key: 'pendingDep',
      label: t('paymentCenter.kpi.pendingDeposit', 'To Deposit'),
      icon: Banknote,
      count: k.pending_deposit_count,
      total: k.pending_deposit_total,
      currency: k.currency,
      accent: 'text-blue-600',
    },
    {
      key: 'pendingConf',
      label: t('paymentCenter.kpi.pendingConfirmation', 'To Confirm'),
      icon: ShieldCheck,
      count: k.pending_confirmation_count,
      total: k.pending_confirmation_total,
      currency: k.currency,
      accent: 'text-violet-600',
    },
    {
      key: 'pendingVal',
      label: t('paymentCenter.kpi.pendingValidation', 'To Validate'),
      icon: CheckCircle2,
      count: k.pending_validation_count,
      total: k.pending_validation_total,
      currency: k.currency,
      accent: 'text-emerald-600',
    },
  ]
})

// ─── Row helpers ────────────────────────────────────────────────────────────

function payeeName(d: Disbursement): string {
  const snap = d.payee_snapshot || {}
  return (
    (snap.name as string) ||
    (snap.display_name as string) ||
    (snap.full_name as string) ||
    t('paymentCenter.noPayeeName', '—')
  )
}

function destinationLabel(d: Disbursement): string {
  const snap = d.destination_snapshot
  if (!snap) return t('paymentCenter.noDestination', 'No destination')
  return (
    (snap.label as string) ||
    (snap.display_label as string) ||
    t(`disbursement.destinationKind.${(snap.kind as string) || (snap.destination_kind as string) || 'other'}`, 'Destination')
  )
}

function statusBadgeClass(status: DisbursementStatus): string {
  const map: Record<DisbursementStatus, string> = {
    draft: 'bg-zinc-50 text-zinc-600 border-zinc-200',
    pending_signature: 'bg-amber-50 text-amber-700 border-amber-200',
    deposited: 'bg-blue-50 text-blue-700 border-blue-200',
    confirmed: 'bg-violet-50 text-violet-700 border-violet-200',
    validated: 'bg-emerald-50 text-emerald-700 border-emerald-200',
    cancelled: 'bg-zinc-100 text-zinc-500 border-zinc-200',
    failed: 'bg-rose-50 text-rose-700 border-rose-200',
  }
  return map[status]
}

// ─── Pagination ─────────────────────────────────────────────────────────────

const currentPage = computed(() => store.pagination?.page ?? 1)
const totalPages = computed(() => store.pagination?.total_pages ?? 0)
const totalItems = computed(() => store.pagination?.total ?? 0)
const pageSize = computed(() => store.pagination?.page_size ?? 25)

// Same Vue-mustache-can't-nest-`{{}}` reason as kpiCountLabel above.
const paginationLabel = computed(() =>
  t('common.pagination.showing', 'Showing {{from}}–{{to}} of {{total}}', {
    from: (currentPage.value - 1) * pageSize.value + 1,
    to: Math.min(currentPage.value * pageSize.value, totalItems.value),
    total: totalItems.value,
  }),
)

function paginate(p: number) {
  if (p < 1 || (totalPages.value && p > totalPages.value)) return
  store.setFilter({ page: p })
  store.fetchList()
}

// ─── Filter change handlers ─────────────────────────────────────────────────

// FilterChipGroup emits `'all'` for the sentinel; map back to undefined for
// the store filter (anything else flows through as-is).
function selectType(val: string) {
  store.setFilter({ payee_type: val === 'all' ? undefined : (val as DisbursementPayeeType) })
  store.fetchList()
}
function selectStatus(val: string) {
  store.setFilter({ status: val === 'all' ? undefined : (val as DisbursementStatus) })
  store.fetchList()
}

// Computed mirrors that FilterChipGroup can v-model. Maps undefined back to
// `'all'` so the All chip shows as selected when no filter is set.
const typeChipValue = computed(() => (store.filters.payee_type as string | undefined) ?? 'all')
const statusChipValue = computed(() => (store.filters.status as string | undefined) ?? 'all')
function resetFilters() {
  searchDraft.value = ''
  store.resetFilters()
  store.fetchList()
}

// ─── Relative-time helper for the AGE column ────────────────────────────────
// Mirrors the PoC's `< 1j` shorthand. Locale-aware enough — uses the
// French/English short units everyone in CI reads at a glance.
function ageLabel(iso: string | null | undefined): string {
  if (!iso) return '—'
  const then = new Date(iso).getTime()
  if (Number.isNaN(then)) return '—'
  const seconds = Math.max(0, Math.floor((Date.now() - then) / 1000))
  if (seconds < 60) return t('paymentCenter.age.now', 'now')
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return t('paymentCenter.age.min', '{{n}} min', { n: minutes })
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return t('paymentCenter.age.h', '{{n}} h', { n: hours })
  const days = Math.floor(hours / 24)
  if (days < 30) return t('paymentCenter.age.d', '{{n}} d', { n: days })
  const months = Math.floor(days / 30)
  if (months < 12) return t('paymentCenter.age.mo', '{{n}} mo', { n: months })
  const years = Math.floor(days / 365)
  return t('paymentCenter.age.y', '{{n}} y', { n: years })
}

function goToGenerateStatement() {
  // Statement generation lives under the documents-generate router, not a
  // dedicated "financial-statements" route — that name doesn't exist.
  router.push({ name: 'generate-statement' })
}

const hasActiveFilters = computed(
  () =>
    !!(
      store.filters.payee_type ||
      store.filters.status ||
      store.filters.method ||
      store.filters.q ||
      store.filters.date_from ||
      store.filters.date_to
    ),
)

// Count of the chip-style filters (excluded from the search input row) so
// the accordion header can surface "2 filters applied" without expanding.
const activeChipFilterCount = computed(() => {
  let n = 0
  if (store.filters.payee_type) n++
  if (store.filters.status) n++
  if (store.filters.method) n++
  if (store.filters.date_from || store.filters.date_to) n++
  return n
})

// Collapsible state — start open when there are active chip filters so the
// agent sees what's already filtering, otherwise collapsed to reduce noise.
const isFilterDrawerOpen = ref(activeChipFilterCount.value > 0)
function toggleFilterDrawer() {
  isFilterDrawerOpen.value = !isFilterDrawerOpen.value
}

// ─── Lifecycle ──────────────────────────────────────────────────────────────

onMounted(() => {
  store.fetchKPIs()
  store.fetchList()
  // Re-open drawer on hard refresh if URL has ?disbursement=… .
  const deepId = router.currentRoute.value.query.disbursement
  if (typeof deepId === 'string' && deepId.length > 0) {
    drawerDisbursementId.value = deepId
    drawerOpen.value = true
  }
})

// ─── Modal + drawer state ───────────────────────────────────────────────────

const showModal = ref(false)
const drawerOpen = ref(false)
const drawerDisbursementId = ref<string | null>(null)

function openModal() {
  showModal.value = true
}

function openDisbursement(id: string) {
  drawerDisbursementId.value = id
  drawerOpen.value = true
  // Deep-link the open drawer in the URL so refresh keeps the drawer up.
  router.replace({ query: { ...router.currentRoute.value.query, disbursement: id } })
}

function closeDrawer(open: boolean) {
  drawerOpen.value = open
  if (!open) {
    drawerDisbursementId.value = null
    const q = { ...router.currentRoute.value.query }
    delete q.disbursement
    router.replace({ query: q })
  }
}

function onCreated() {
  // store.create already refreshes list + kpis; nothing more to do here.
  showModal.value = false
}

function onRowTransitioned() {
  // store.transition already refreshes the row + kpis; refetch the list to
  // catch knock-on changes (e.g. row dropping out of a filtered view).
  store.fetchList()
}
</script>

<template>
  <div class="min-h-screen bg-muted/30">
    <div class="max-w-screen-2xl mx-auto px-4 sm:px-6 lg:px-8 py-6 space-y-6">
      <Breadcrumb :items="breadcrumbs" />

      <!-- Page hero -->
      <header
        class="rounded-xl border border-border bg-card px-5 py-6 sm:px-6 sm:py-7 flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between"
      >
        <div class="space-y-2 min-w-0">
          <p class="text-xs font-medium text-muted-foreground">
            {{ t('paymentCenter.heroCategory', 'Finance') }}
          </p>
          <h1 class="text-2xl sm:text-3xl font-semibold tracking-tight">
            {{ t('paymentCenter.title', 'Payment Center') }}
          </h1>
          <p class="text-sm text-muted-foreground max-w-2xl leading-relaxed">
            {{
              t(
                'paymentCenter.subtitle',
                'Owner payout batches, expenses, and refunds.',
              )
            }}
          </p>
        </div>
        <div class="flex flex-wrap items-center gap-2 shrink-0">
          <Button size="sm" variant="outline" @click="goToGenerateStatement">
            <FileText class="w-4 h-4" />
            {{ t('paymentCenter.actions.generateStatement', 'Generate statement') }}
          </Button>
          <Button size="sm" @click="openModal">
            <PlusCircle class="w-4 h-4" />
            {{ t('paymentCenter.newDisbursement', 'New disbursement') }}
          </Button>
        </div>
      </header>

      <!-- KPI strip -->
      <div
        v-if="kpiCards.length > 0"
        class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-5 gap-3"
      >
        <div
          v-for="card in kpiCards"
          :key="card.key"
          class="rounded-xl border border-border bg-card p-4 flex flex-col gap-2"
        >
          <div class="flex items-center justify-between gap-2">
            <p class="text-xs font-medium text-muted-foreground uppercase tracking-wide">
              {{ card.label }}
            </p>
            <component :is="card.icon" class="w-4 h-4" :class="card.accent" />
          </div>
          <p class="text-2xl font-semibold tabular-nums text-foreground">
            {{ formatMoneyFromMinor(card.total, card.currency || 'XOF') }}
          </p>
          <p class="text-xs text-muted-foreground tabular-nums">
            {{ kpiCountLabel(card.count) }}
          </p>
        </div>
      </div>

      <!-- Filters: search row + collapsible chip-filter accordion. The chips
           take two rows when open and were always visible — collapsing them
           by default reduces visual noise; the toggle shows the active-chip
           count so the operator can see what's filtering without expanding. -->
      <div class="rounded-xl border border-border bg-card p-4 space-y-3">
        <!-- Search row + accordion toggle -->
        <div class="flex flex-wrap items-center gap-2">
          <div class="relative flex-1 min-w-[16rem] max-w-xl">
            <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-muted-foreground" />
            <input
              v-model="searchDraft"
              type="search"
              :placeholder="t('paymentCenter.filters.searchPlaceholder', 'Search payee, notes, reference…')"
              class="w-full h-10 pl-9 pr-3 rounded-md border border-input bg-background text-sm focus:outline-none focus:ring-2 focus:ring-ring focus:border-input"
            />
          </div>
          <button
            type="button"
            class="inline-flex items-center gap-2 h-10 px-3 rounded-md border border-input bg-background text-sm font-medium text-foreground hover:bg-muted transition-colors"
            :aria-expanded="isFilterDrawerOpen"
            aria-controls="payment-filter-drawer"
            @click="toggleFilterDrawer"
          >
            <SlidersHorizontal class="w-4 h-4" />
            <span>{{ t('paymentCenter.filters.toggle', 'Filters') }}</span>
            <span
              v-if="activeChipFilterCount > 0"
              class="inline-flex items-center justify-center min-w-5 h-5 px-1.5 rounded-full bg-primary/10 text-primary text-[10px] font-semibold"
            >
              {{ activeChipFilterCount }}
            </span>
            <ChevronDown
              class="w-4 h-4 transition-transform"
              :class="isFilterDrawerOpen ? 'rotate-180' : ''"
            />
          </button>
          <button
            v-if="hasActiveFilters"
            type="button"
            class="text-xs font-medium text-primary hover:underline transition-colors ml-auto"
            @click="resetFilters"
          >
            {{ t('paymentCenter.filters.reset', 'Reset filters') }}
          </button>
        </div>

        <!-- Collapsible chip filters -->
        <Transition
          enter-active-class="transition ease-out duration-150"
          enter-from-class="opacity-0 -translate-y-1"
          enter-to-class="opacity-100 translate-y-0"
          leave-active-class="transition ease-in duration-100"
          leave-from-class="opacity-100 translate-y-0"
          leave-to-class="opacity-0 -translate-y-1"
        >
          <div
            v-if="isFilterDrawerOpen"
            id="payment-filter-drawer"
            class="space-y-3 pt-1 border-t border-border/60"
          >
            <FilterChipGroup
              :model-value="typeChipValue"
              :options="payeeTypeChips"
              :label="t('paymentCenter.filters.typeLabel', 'Type')"
              size="sm"
              @update:model-value="selectType"
            />
            <FilterChipGroup
              :model-value="statusChipValue"
              :options="statusChips"
              :label="t('paymentCenter.filters.statusLabel', 'Status')"
              size="sm"
              @update:model-value="selectStatus"
            />
          </div>
        </Transition>
      </div>

      <!-- Table -->
      <div class="rounded-xl border border-border bg-card overflow-hidden">
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-muted/30">
              <tr>
                <!-- Type icon ⇒ in PAYEE cell, no separate Type column header -->
                <th class="px-3 py-3 w-10 text-left">
                  <span class="sr-only">{{ t('paymentCenter.table.type', 'Type') }}</span>
                </th>
                <th class="px-6 py-3 text-left text-[11px] font-bold text-muted-foreground uppercase tracking-[0.05em]">
                  {{ t('paymentCenter.table.payee', 'Payee') }}
                </th>
                <th class="px-6 py-3 text-right text-[11px] font-bold text-muted-foreground uppercase tracking-[0.05em]">
                  {{ t('paymentCenter.table.amount', 'Amount') }}
                </th>
                <th class="px-6 py-3 text-left text-[11px] font-bold text-muted-foreground uppercase tracking-[0.05em]">
                  {{ t('paymentCenter.table.destination', 'Destination') }}
                </th>
                <th class="px-6 py-3 text-left text-[11px] font-bold text-muted-foreground uppercase tracking-[0.05em]">
                  {{ t('paymentCenter.table.method', 'Method') }}
                </th>
                <th class="px-6 py-3 text-left text-[11px] font-bold text-muted-foreground uppercase tracking-[0.05em]">
                  {{ t('paymentCenter.table.status', 'Status') }}
                </th>
                <th class="px-6 py-3 text-left text-[11px] font-bold text-muted-foreground uppercase tracking-[0.05em]">
                  {{ t('paymentCenter.table.age', 'Age') }}
                </th>
                <th class="px-6 py-3 text-right text-[11px] font-bold text-muted-foreground uppercase tracking-[0.05em] w-10">
                  <span class="sr-only">{{ t('paymentCenter.table.actions', 'Actions') }}</span>
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border">
              <!-- Skeleton rows while loading -->
              <template v-if="store.loading && store.items.length === 0">
                <tr v-for="i in 5" :key="`sk-${i}`">
                  <td v-for="col in 8" :key="`sk-${i}-${col}`" class="px-6 py-3">
                    <div class="h-4 bg-muted/60 rounded animate-pulse" />
                  </td>
                </tr>
              </template>

              <!-- Empty state -->
              <tr v-else-if="store.items.length === 0">
                <td colspan="8" class="px-6 py-16 text-center">
                  <p class="text-sm font-semibold text-foreground">
                    {{ t('paymentCenter.empty.title', 'No disbursements yet') }}
                  </p>
                  <p class="text-xs text-muted-foreground mt-1">
                    {{
                      hasActiveFilters
                        ? t('common.emptyStateFiltered', 'Try clearing filters.')
                        : t('paymentCenter.empty.description', 'Disbursements you create will appear here.')
                    }}
                  </p>
                </td>
              </tr>

              <!-- Rows -->
              <tr
                v-for="d in store.items"
                v-else
                :key="d.id"
                class="hover:bg-muted/30 transition-colors cursor-pointer"
                @click="openDisbursement(d.id)"
              >
                <!-- Type icon thumbnail -->
                <td class="pl-3 pr-0 py-3">
                  <div
                    class="w-8 h-8 rounded-full bg-primary-50 text-primary-700 flex items-center justify-center"
                    :title="t(`disbursement.payeeType.${d.payee_type}`, d.payee_type)"
                  >
                    <component :is="payeeTypeIcon(d.payee_type)" class="w-4 h-4" />
                  </div>
                </td>
                <!-- Payee name + code -->
                <td class="px-6 py-3 max-w-[260px]">
                  <p class="text-sm font-medium text-foreground truncate">{{ payeeName(d) }}</p>
                  <p
                    v-if="(d.payee_snapshot?.code as string | undefined)"
                    class="text-[11px] font-mono text-muted-foreground tracking-tight"
                  >
                    {{ d.payee_snapshot.code }}
                  </p>
                </td>
                <td class="px-6 py-3 text-sm font-mono tabular-nums text-right text-foreground">
                  {{ formatMoneyFromMinor(d.amount.amount, d.amount.currency) }}
                </td>
                <td class="px-6 py-3 text-sm text-muted-foreground truncate max-w-[180px]">
                  {{ destinationLabel(d) }}
                </td>
                <td class="px-6 py-3 text-sm text-muted-foreground">
                  {{ t(`disbursement.method.${d.method}`, d.method) }}
                </td>
                <td class="px-6 py-3">
                  <span
                    :class="statusBadgeClass(d.status)"
                    class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium border"
                  >
                    {{ t(`disbursement.status.${d.status}`, d.status) }}
                  </span>
                </td>
                <td
                  class="px-6 py-3 text-xs text-muted-foreground tabular-nums"
                  :title="formatDateOnly(d.updated_at)"
                >
                  {{ ageLabel(d.updated_at) }}
                </td>
                <td class="px-6 py-3 text-right" @click.stop>
                  <DisbursementTransitionMenu :disbursement="d" @transitioned="onRowTransitioned" />
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Pagination -->
        <div
          v-if="totalPages > 1"
          class="flex items-center justify-between border-t border-border px-6 py-3 bg-muted/20"
        >
          <div class="text-xs text-muted-foreground tabular-nums">
            {{ paginationLabel }}
          </div>
          <div class="flex items-center gap-1">
            <Button size="sm" variant="outline" :disabled="!store.pagination?.has_previous" @click="paginate(currentPage - 1)">
              {{ t('common.previous', 'Previous') }}
            </Button>
            <span class="px-3 text-xs font-medium text-muted-foreground tabular-nums">
              {{ currentPage }} / {{ totalPages }}
            </span>
            <Button size="sm" variant="outline" :disabled="!store.pagination?.has_next" @click="paginate(currentPage + 1)">
              {{ t('common.next', 'Next') }}
            </Button>
          </div>
        </div>
      </div>

      <!-- Error banner -->
      <div
        v-if="store.error"
        class="rounded-md border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700"
      >
        {{ t(`disbursement.errors.${store.error}`, store.error) }}
      </div>
    </div>

    <!-- New disbursement modal -->
    <RecordDisbursementModal v-model="showModal" @created="onCreated" />

    <!-- Detail drawer -->
    <DisbursementDetailDrawer
      :model-value="drawerOpen"
      :disbursement-id="drawerDisbursementId"
      @update:model-value="closeDrawer"
      @transitioned="onRowTransitioned"
    />
  </div>
</template>
