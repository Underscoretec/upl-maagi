<script setup lang="ts">
/**
 * ExpensesListPage — full-featured expense list with filters, pagination and actions.
 *
 * Styling follows the project convention (see AccountsListView, SystemOverviewPage):
 * plain HTML controls + design tokens (primary-700, border-input, bg-background,
 * text-foreground, ring-ring, border-border, bg-muted, text-muted-foreground).
 *
 * NOTE: we intentionally do NOT use reka-ui <Select> here — it rejects empty-string
 * item values and leaves `pointer-events: none` on <body> when it errors, which
 * locks all in-app navigation (sidebar/header) while the expenses page is open.
 */
import { ref, computed, onMounted, onBeforeUnmount, watch, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import {
  Plus,
  Search,
  Loader2,
  Receipt,
  AlertCircle,
  RefreshCw,
  Keyboard,
} from 'lucide-vue-next'

import PageHeader from '@/components/ui/PageHeader.vue'
import { Badge } from '@/components/ui/badge'
import { Pagination } from '@/components/ui/pagination'

import { useExpensesStore } from '@/stores/expensesStore'
import { useExpensePermissions } from '@/composables/useExpensePermissions'
import { useExpenseTotals } from '@/composables/useExpenseTotals'
import { formatMoney, formatAmount } from '@/utils/currency'
import type { ExpenseStatus, ExpenseBearerType } from '@/types/expense'

const router = useRouter()
const { t } = useTranslation()
const store = useExpensesStore()
const { canCreate } = useExpensePermissions()
const { grandTotal, pendingTotal, countByStatus } = useExpenseTotals(
  computed(() => store.expenses),
)

// ---------- Filters ----------
const searchQuery = ref('')
const statusFilter = ref<string>('')
const bearerFilter = ref<string>('')
let debounceTimer: ReturnType<typeof setTimeout> | null = null

const statuses: ExpenseStatus[] = [
  'draft',
  'pending_approval',
  'approved',
  'rejected',
  'paid',
  'voided',
]

const bearerTypes: ExpenseBearerType[] = ['owner', 'renter', 'agency', 'passthrough']

// ---------- Lifecycle ----------
onMounted(() => {
  // Swallow errors locally — the store already surfaces them via `store.error`.
  // Letting them escape here would become an unhandled rejection.
  store.fetchList({}, 1).catch(() => {})
  store.fetchStatistics().catch(() => {})
  startPolling()
  document.addEventListener('visibilitychange', onVisibilityChange)
  window.addEventListener('keydown', onKeydown)
})

onBeforeUnmount(() => {
  stopPolling()
  document.removeEventListener('visibilitychange', onVisibilityChange)
  window.removeEventListener('keydown', onKeydown)
})

// ---------- Silent polling ----------
// Pending approvals are shared across reviewers; refresh quietly every 20s
// while the tab is visible so the queue doesn't go stale.
const POLL_MS = 20_000
let pollTimer: number | null = null
function startPolling() {
  stopPolling()
  pollTimer = window.setInterval(() => {
    if (document.visibilityState === 'visible') {
      store.fetchList(undefined, store.currentPage).catch(() => {})
    }
  }, POLL_MS)
}
function stopPolling() {
  if (pollTimer !== null) {
    window.clearInterval(pollTimer)
    pollTimer = null
  }
}
function onVisibilityChange() {
  if (document.visibilityState === 'visible') {
    store.fetchList(undefined, store.currentPage).catch(() => {})
  }
}

function applyFilters() {
  store
    .fetchList(
      {
        search: searchQuery.value || undefined,
        status: (statusFilter.value as ExpenseStatus) || undefined,
        bearer_type: (bearerFilter.value as ExpenseBearerType) || undefined,
      },
      1,
    )
    .catch(() => {})
}

function onSearchInput() {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(applyFilters, 300)
}

watch([statusFilter, bearerFilter], applyFilters)

function goToPage(page: number) {
  store.fetchList(undefined, page).catch(() => {})
}

// ---------- Helpers ----------
function statusVariant(
  status: ExpenseStatus,
): 'default' | 'secondary' | 'destructive' | 'success' | 'outline' {
  switch (status) {
    case 'approved':
    case 'paid':
      return 'success'
    case 'pending_approval':
      return 'secondary'
    case 'rejected':
    case 'voided':
      return 'destructive'
    default:
      return 'outline'
  }
}

function bearerLabel(type: ExpenseBearerType): string {
  return t(`expenses.bearerTypes.${type}`, type)
}

function categoryLabel(cat: string): string {
  return t(`expenses.categories.${cat}`, cat.replace(/_/g, ' '))
}

function statusLabel(s: string): string {
  return t(`expenses.statuses.${s}`, s.replace(/_/g, ' '))
}

function goToDetail(id: string) {
  router.push({ name: 'expense-detail', params: { id } })
}

function goToCreate() {
  router.push({ name: 'expense-create' })
}

function clearFilters() {
  searchQuery.value = ''
  statusFilter.value = ''
  bearerFilter.value = ''
  store.fetchList({}, 1).catch(() => {})
}

const hasActiveFilters = computed(
  () => !!searchQuery.value || !!statusFilter.value || !!bearerFilter.value,
)

// ---------- Keyboard shortcuts (j/k/enter/n/?) ----------
// Purely a power-user nicety; all actions remain reachable via mouse.
const selectedIndex = ref(-1)
const showShortcuts = ref(false)

watch(
  () => store.expenses.length,
  (n) => {
    selectedIndex.value = n > 0 ? 0 : -1
  },
)

function isTypingInField(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  const tag = target.tagName
  return (
    tag === 'INPUT' ||
    tag === 'TEXTAREA' ||
    tag === 'SELECT' ||
    target.isContentEditable
  )
}

function scrollSelectedIntoView() {
  nextTick(() => {
    const row = document.querySelector<HTMLTableRowElement>(
      `[data-row-index="${selectedIndex.value}"]`,
    )
    row?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
  })
}

function onKeydown(e: KeyboardEvent) {
  if (isTypingInField(e.target)) return
  if (e.metaKey || e.ctrlKey || e.altKey) return

  if (e.key === '?') {
    showShortcuts.value = !showShortcuts.value
    e.preventDefault()
    return
  }

  if (store.expenses.length === 0) return

  if (e.key === 'j' || e.key === 'ArrowDown') {
    selectedIndex.value = Math.min(store.expenses.length - 1, selectedIndex.value + 1)
    scrollSelectedIntoView()
    e.preventDefault()
  } else if (e.key === 'k' || e.key === 'ArrowUp') {
    selectedIndex.value = Math.max(0, selectedIndex.value - 1)
    scrollSelectedIntoView()
    e.preventDefault()
  } else if (e.key === 'Enter') {
    const exp = store.expenses[selectedIndex.value]
    if (exp) goToDetail(exp.id)
    e.preventDefault()
  } else if (e.key === 'n' && canCreate.value) {
    goToCreate()
    e.preventDefault()
  }
}

// ---------- Token-based button classes (mirrors SystemOverviewPage / AccountsListView) ----------
const btnPrimary =
  'inline-flex items-center justify-center gap-2 rounded-lg bg-primary-700 px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-primary-700/90 active:scale-95 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'

const btnSecondary =
  'inline-flex items-center justify-center gap-2 rounded-lg border border-input bg-background px-4 py-2 text-sm font-medium text-foreground shadow-sm transition hover:bg-muted active:scale-95 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60'

const btnGhost =
  'inline-flex items-center gap-1 rounded-md px-2 py-1 text-sm font-medium text-muted-foreground transition hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring'

const inputClass =
  'w-full rounded-md border border-input bg-background py-2 pl-9 pr-3 text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring'

const selectClass =
  'rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground focus:outline-none focus:ring-2 focus:ring-ring'
</script>

<template>
  <div class="max-w-7xl mx-auto space-y-6">
    <!-- Header -->
    <PageHeader
      :title="t('expenses.title', 'Expenses')"
      :description="t('expenses.subtitle', 'Track, approve and manage all property and agency expenses.')"
    >
      <template #actions>
        <button
          type="button"
          :title="t('common.refresh', 'Refresh')"
          class="inline-flex items-center justify-center rounded-lg border border-border bg-background p-2 text-muted-foreground transition hover:bg-muted/50 focus:outline-none focus:ring-2 focus:ring-ring disabled:cursor-not-allowed disabled:opacity-60"
          :disabled="store.isLoading"
          @click="store.fetchList(undefined, store.currentPage).catch(() => {})"
        >
          <RefreshCw class="h-4 w-4" :class="{ 'animate-spin': store.isLoading }" />
          <span class="sr-only">{{ t('common.refresh', 'Refresh') }}</span>
        </button>
        <button
          type="button"
          :title="t('common.shortcuts', 'Keyboard shortcuts (press ?)')"
          class="inline-flex items-center justify-center rounded-lg border border-border bg-background p-2 text-muted-foreground transition hover:bg-muted/50 focus:outline-none focus:ring-2 focus:ring-ring"
          @click="showShortcuts = !showShortcuts"
        >
          <Keyboard class="h-4 w-4" />
          <span class="sr-only">{{ t('common.shortcuts', 'Keyboard shortcuts') }}</span>
        </button>
        <button
          v-if="canCreate"
          type="button"
          :class="btnPrimary"
          @click="goToCreate"
        >
          <Plus class="w-4 h-4" />
          {{ t('expenses.actions.create', 'Record expense') }}
        </button>
      </template>
    </PageHeader>

    <!-- Summary cards -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="rounded-xl border border-border bg-card p-4 shadow-sm">
        <p class="text-sm text-muted-foreground">{{ t('expenses.stats.total', 'Total expenses') }}</p>
        <p class="mt-1 text-2xl font-semibold text-foreground">{{ formatAmount(grandTotal, 'XOF') }}</p>
      </div>
      <div class="rounded-xl border border-border bg-card p-4 shadow-sm">
        <p class="text-sm text-muted-foreground">{{ t('expenses.stats.pending', 'Pending approval') }}</p>
        <p class="mt-1 text-2xl font-semibold text-foreground">{{ formatAmount(pendingTotal, 'XOF') }}</p>
        <p class="mt-0.5 text-xs text-muted-foreground">
          {{ countByStatus.pending_approval ?? 0 }} {{ t('common.items', 'items') }}
        </p>
      </div>
      <div class="rounded-xl border border-border bg-card p-4 shadow-sm">
        <p class="text-sm text-muted-foreground">{{ t('expenses.stats.approved', 'Approved') }}</p>
        <p class="mt-1 text-2xl font-semibold text-foreground">{{ countByStatus.approved ?? 0 }}</p>
      </div>
      <div class="rounded-xl border border-border bg-card p-4 shadow-sm">
        <p class="text-sm text-muted-foreground">{{ t('expenses.stats.paid', 'Paid') }}</p>
        <p class="mt-1 text-2xl font-semibold text-foreground">{{ countByStatus.paid ?? 0 }}</p>
      </div>
    </div>

    <!-- Filters -->
    <div class="rounded-xl border border-border bg-card p-4 shadow-sm">
      <div class="flex flex-col gap-3 sm:flex-row">
        <div class="relative flex-1">
          <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-muted-foreground" />
          <input
            v-model="searchQuery"
            type="search"
            :placeholder="t('expenses.filters.search', 'Search expenses...')"
            :class="inputClass"
            @input="onSearchInput"
          />
        </div>

        <label class="sr-only" for="expenses-status-filter">
          {{ t('expenses.filters.allStatuses', 'All statuses') }}
        </label>
        <select
          id="expenses-status-filter"
          v-model="statusFilter"
          :class="[selectClass, 'sm:w-[180px]']"
        >
          <option value="">{{ t('expenses.filters.allStatuses', 'All statuses') }}</option>
          <option v-for="s in statuses" :key="s" :value="s">
            {{ statusLabel(s) }}
          </option>
        </select>

        <label class="sr-only" for="expenses-bearer-filter">
          {{ t('expenses.filters.allBearers', 'All bearers') }}
        </label>
        <select
          id="expenses-bearer-filter"
          v-model="bearerFilter"
          :class="[selectClass, 'sm:w-[180px]']"
        >
          <option value="">{{ t('expenses.filters.allBearers', 'All bearers') }}</option>
          <option v-for="b in bearerTypes" :key="b" :value="b">
            {{ bearerLabel(b) }}
          </option>
        </select>

        <button
          v-if="hasActiveFilters"
          type="button"
          :class="btnGhost"
          @click="clearFilters"
        >
          {{ t('common.clearFilters', 'Clear') }}
        </button>
      </div>
    </div>

    <!-- Loading -->
    <div v-if="store.isLoading" class="flex items-center justify-center py-16">
      <Loader2 class="w-8 h-8 animate-spin text-primary-700" />
    </div>

    <!-- Error -->
    <div
      v-else-if="store.error"
      class="rounded-xl border border-border bg-card p-6 shadow-sm"
    >
      <div class="flex items-center gap-3 text-destructive">
        <AlertCircle class="w-5 h-5 shrink-0" />
        <p>{{ store.error }}</p>
      </div>
      <button
        type="button"
        :class="[btnSecondary, 'mt-4']"
        @click="store.fetchList().catch(() => {})"
      >
        {{ t('common.retry', 'Retry') }}
      </button>
    </div>

    <!-- Empty state -->
    <div
      v-else-if="store.expenses.length === 0"
      class="rounded-xl border border-border bg-card p-12 text-center shadow-sm"
    >
      <Receipt class="w-12 h-12 text-muted-foreground mx-auto mb-3" />
      <h3 class="text-lg font-medium text-foreground">
        {{ t('expenses.empty.title', 'No expenses found') }}
      </h3>
      <p class="mt-1 text-sm text-muted-foreground">
        {{
          hasActiveFilters
            ? t('expenses.empty.filtered', 'No expenses match your filters. Try adjusting them.')
            : t('expenses.empty.none', 'Get started by recording your first expense.')
        }}
      </p>
      <button
        v-if="canCreate && !hasActiveFilters"
        type="button"
        :class="[btnPrimary, 'mx-auto mt-4']"
        @click="goToCreate"
      >
        <Plus class="w-4 h-4" />
        {{ t('expenses.actions.create', 'Record expense') }}
      </button>
    </div>

    <!-- Table -->
    <div
      v-else
      class="rounded-xl border border-border bg-card shadow-sm overflow-hidden"
    >
      <table class="w-full text-sm">
        <thead class="bg-muted/40 border-b border-border">
          <tr>
            <th class="text-left py-3 px-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {{ t('expenses.table.description', 'Description') }}
            </th>
            <th class="text-left py-3 px-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {{ t('expenses.table.category', 'Category') }}
            </th>
            <th class="text-left py-3 px-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {{ t('expenses.table.bearer', 'Bearer') }}
            </th>
            <th class="text-right py-3 px-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {{ t('expenses.table.amount', 'Amount') }}
            </th>
            <th class="text-left py-3 px-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {{ t('expenses.table.status', 'Status') }}
            </th>
            <th class="text-left py-3 px-6 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {{ t('expenses.table.date', 'Date') }}
            </th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <tr
            v-for="(expense, idx) in store.expenses"
            :key="expense.id"
            :data-row-index="idx"
            class="cursor-pointer transition-colors hover:bg-muted/40"
            :class="{ 'bg-primary-700/5 ring-2 ring-inset ring-primary-700/30': idx === selectedIndex }"
            @click="goToDetail(expense.id)"
          >
            <td class="py-3 px-6 font-medium text-foreground max-w-[260px] truncate">
              {{ expense.description }}
            </td>
            <td class="py-3 px-6 text-foreground">{{ categoryLabel(expense.category) }}</td>
            <td class="py-3 px-6">
              <Badge variant="outline" class="text-xs">
                {{ bearerLabel(expense.bearer_type) }}
              </Badge>
            </td>
            <td class="py-3 px-6 text-right font-mono tabular-nums text-foreground">
              {{ formatMoney(expense.amount) }}
            </td>
            <td class="py-3 px-6">
              <Badge :variant="statusVariant(expense.status)">
                {{ statusLabel(expense.status) }}
              </Badge>
            </td>
            <td class="py-3 px-6 text-muted-foreground">
              {{ expense.incurred_date ? new Date(expense.incurred_date).toLocaleDateString('fr-FR') : '—' }}
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Pagination -->
      <div v-if="store.totalPages > 1" class="border-t border-border px-4 py-3">
        <Pagination
          :current-page="store.currentPage"
          :page-size="store.pageSize"
          :total-items="store.totalExpenses"
          @update:current-page="goToPage"
        />
      </div>
    </div>

    <!-- Keyboard shortcut legend -->
    <div
      v-if="showShortcuts"
      class="fixed bottom-6 right-6 z-40 w-80 rounded-lg border border-border bg-popover p-4 text-sm text-popover-foreground shadow-lg"
    >
      <div class="mb-2 flex items-center justify-between">
        <span class="font-semibold">{{ t('common.shortcuts', 'Keyboard shortcuts') }}</span>
        <button
          type="button"
          class="text-xs text-muted-foreground hover:text-foreground"
          @click="showShortcuts = false"
        >
          {{ t('common.close', 'Close') }}
        </button>
      </div>
      <ul class="space-y-1.5 text-xs">
        <li class="flex items-center justify-between">
          <span class="text-muted-foreground">{{ t('shortcuts.moveDown', 'Move down') }}</span>
          <span class="rounded bg-muted px-1.5 py-0.5 font-mono">j / ↓</span>
        </li>
        <li class="flex items-center justify-between">
          <span class="text-muted-foreground">{{ t('shortcuts.moveUp', 'Move up') }}</span>
          <span class="rounded bg-muted px-1.5 py-0.5 font-mono">k / ↑</span>
        </li>
        <li class="flex items-center justify-between">
          <span class="text-muted-foreground">{{ t('shortcuts.open', 'Open selected') }}</span>
          <span class="rounded bg-muted px-1.5 py-0.5 font-mono">{{ t('common.buttons.enter', 'Enter') }}</span>
        </li>
        <li class="flex items-center justify-between">
          <span class="text-muted-foreground">{{ t('shortcuts.new', 'New item') }}</span>
          <span class="rounded bg-muted px-1.5 py-0.5 font-mono">n</span>
        </li>
        <li class="flex items-center justify-between">
          <span class="text-muted-foreground">{{ t('shortcuts.toggle', 'Toggle this help') }}</span>
          <span class="rounded bg-muted px-1.5 py-0.5 font-mono">?</span>
        </li>
      </ul>
    </div>
  </div>
</template>
