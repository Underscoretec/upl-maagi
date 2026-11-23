<script setup lang="ts">
/**
 * LedgerAdjustmentsPage — list of ledger corrections with the four-eyes flow.
 *
 * Styling convention: raw HTML controls + design tokens (same as the expenses
 * module — see ExpensesListPage for the reference). We deliberately avoid
 * reka-ui <Select> here (pointer-events lock bug) and `@/components/ui/button`
 * (transparency + grep-ability for inline states).
 *
 * Authorization: gated on **workflow status only**. The backend is the sole
 * authority on authz — 403s are surfaced as toasts by apiClient.
 */
import { ref, computed, onMounted, onBeforeUnmount, watch, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { Plus, Loader2, AlertCircle, Scale, Keyboard, RefreshCw } from 'lucide-vue-next'

import PageHeader from '@/components/ui/PageHeader.vue'
import { Badge } from '@/components/ui/badge'
import { Pagination } from '@/components/ui/pagination'

import { ledgerAdjustmentApi } from '@/services/ledgerAdjustmentApi'
import { accountApi } from '@/services/accountApi'
import { vendorApi } from '@/services/vendorApi'
import { formatMoney } from '@/utils/currency'
import { formatDateTime } from '@/utils/formatDateTime'
import { useApiError } from '@/composables/useApiError'
import type {
  LedgerAdjustment,
  AdjustmentStatus,
  AdjustmentReason,
  AccountType,
} from '@/types/ledgerAdjustment'

const router = useRouter()
const { t } = useTranslation()

const loading = ref(false)
const { message: error, capture: captureListError, clear: clearListError } = useApiError()
const items = ref<LedgerAdjustment[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)

const statusFilter = ref<string>('')
const reasonFilter = ref<string>('')
const accountTypeFilter = ref<string>('')

const statuses: AdjustmentStatus[] = [
  'draft',
  'pending_approval',
  'approved',
  'rejected',
  'posted',
  'reversed',
]
const reasons: AdjustmentReason[] = [
  'data_entry_error',
  'legal_settlement',
  'migration_correction',
  'bank_reconciliation',
  'other',
]
const accountTypes: AccountType[] = ['renter', 'owner', 'agency', 'vendor']

const totalPages = computed(() =>
  Math.max(1, Math.ceil(total.value / pageSize.value)),
)
const totalRecordsLabel = computed(() =>
  t('common.totalRecords', '{{total}} records', { total: total.value }),
)

// ---------- Account-label hydration ----------
// The list endpoint returns target_account_type + target_account_id only.
// Surfacing raw UUIDs is user-hostile, so we hydrate human names just-in-time,
// cache them for the session, and render "pending..." while the lookup is in flight.
const accountLabels = ref<Record<string, string>>({})

function accountKey(type: AccountType, id: string): string {
  return `${type}:${id}`
}

async function hydrateLabels(rows: LedgerAdjustment[]) {
  // Dedupe by type+id to avoid hammering the API if the same account appears repeatedly.
  const pending = new Map<string, { type: AccountType; id: string }>()
  for (const r of rows) {
    const key = accountKey(r.target_account_type, r.target_account_id)
    if (accountLabels.value[key]) continue
    if (r.target_account_type === 'agency') continue
    pending.set(key, { type: r.target_account_type, id: r.target_account_id })
  }
  if (pending.size === 0) return

  await Promise.all(
    Array.from(pending.values()).map(async ({ type, id }) => {
      try {
        let label = ''
        if (type === 'owner') {
          const a = await accountApi.getOwnerAccount(id)
          label = a.owner_name || `Owner ${id.slice(0, 8)}`
        } else if (type === 'renter') {
          const a = await accountApi.getRenterAccount(id)
          label = a.renter_name || `Renter ${id.slice(0, 8)}`
        } else if (type === 'vendor') {
          const v = await vendorApi.getVendor(id)
          label = v.display_name || `Vendor ${id.slice(0, 8)}`
        }
        if (label) accountLabels.value[accountKey(type, id)] = label
      } catch {
        // A single label failure should not break the list — fall back to short UUID.
        accountLabels.value[accountKey(type, id)] = `${type} ${id.slice(0, 8)}`
      }
    }),
  )
}

function labelFor(adj: LedgerAdjustment): string {
  if (adj.target_account_type === 'agency') {
    return t('ledgerAdjustments.accountTypes.agency', 'Agency')
  }
  const key = accountKey(adj.target_account_type, adj.target_account_id)
  return accountLabels.value[key] || adj.target_account_id.slice(0, 8) + '…'
}

async function fetchList(targetPage = page.value, { silent = false }: { silent?: boolean } = {}) {
  if (!silent) loading.value = true
  clearListError()
  try {
    const res = await ledgerAdjustmentApi.list({
      status: (statusFilter.value as AdjustmentStatus) || undefined,
      reason: (reasonFilter.value as AdjustmentReason) || undefined,
      target_account_type: (accountTypeFilter.value as AccountType) || undefined,
      page: targetPage,
      page_size: pageSize.value,
    })
    items.value = res.items
    total.value = res.total
    page.value = res.page
    // Fire-and-forget; do not block the render on label lookups.
    hydrateLabels(res.items).catch(() => {})
    // Reset selection so the highlighted row never drifts off the visible page.
    selectedIndex.value = res.items.length > 0 ? 0 : -1
  } catch (err) {
    captureListError(err)
  } finally {
    if (!silent) loading.value = false
  }
}

// ---------- Polling ----------
// Pending-approval queues are shared across reviewers; stale data causes
// double-taps on approve. We refresh silently every 20s while the tab is
// visible, and immediately when it becomes visible again.
const POLL_MS = 20_000
let pollTimer: number | null = null

function startPolling() {
  stopPolling()
  pollTimer = window.setInterval(() => {
    if (document.visibilityState === 'visible') {
      fetchList(page.value, { silent: true }).catch(() => {})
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
    fetchList(page.value, { silent: true }).catch(() => {})
  }
}

onMounted(() => {
  fetchList(1).catch(() => {})
  startPolling()
  document.addEventListener('visibilitychange', onVisibilityChange)
  window.addEventListener('keydown', onKeydown)
})

onBeforeUnmount(() => {
  stopPolling()
  document.removeEventListener('visibilitychange', onVisibilityChange)
  window.removeEventListener('keydown', onKeydown)
})

watch([statusFilter, reasonFilter, accountTypeFilter], () => fetchList(1))

function onPage(p: number) {
  fetchList(p)
}

// ---------- Keyboard shortcuts (j/k/enter/?) ----------
// Purely a power-user nicety; every action is also reachable via mouse.
const selectedIndex = ref(-1)
const showShortcuts = ref(false)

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

  if (items.value.length === 0) return

  if (e.key === 'j' || e.key === 'ArrowDown') {
    selectedIndex.value = Math.min(items.value.length - 1, selectedIndex.value + 1)
    scrollSelectedIntoView()
    e.preventDefault()
  } else if (e.key === 'k' || e.key === 'ArrowUp') {
    selectedIndex.value = Math.max(0, selectedIndex.value - 1)
    scrollSelectedIntoView()
    e.preventDefault()
  } else if (e.key === 'Enter') {
    const adj = items.value[selectedIndex.value]
    if (adj) {
      router.push({ name: 'ledger-adjustment-detail', params: { id: adj.id } })
    }
    e.preventDefault()
  } else if (e.key === 'n') {
    router.push({ name: 'ledger-adjustment-create' })
    e.preventDefault()
  }
}

function statusVariant(
  s: AdjustmentStatus,
): 'default' | 'secondary' | 'destructive' | 'outline' {
  switch (s) {
    case 'posted':
      return 'default'
    case 'approved':
      return 'secondary'
    case 'rejected':
      return 'destructive'
    case 'reversed':
      return 'outline'
    default:
      return 'secondary'
  }
}

function formatWhen(iso: string): string {
  const { date, time } = formatDateTime(iso)
  return `${date} · ${time}`
}

function statusLabel(s: AdjustmentStatus): string {
  return t(`ledgerAdjustments.status.${s}`, s.replace(/_/g, ' '))
}

function reasonLabel(r: AdjustmentReason): string {
  return t(`ledgerAdjustments.reasons.${r}`, r.replace(/_/g, ' '))
}
</script>

<template>
  <div class="space-y-6 p-6">
    <PageHeader
      :title="t('ledgerAdjustments.title', 'Ledger adjustments')"
      :subtitle="
        t(
          'ledgerAdjustments.subtitle',
          'Approvable, reversible corrections to the read-only ledger. Requires four-eyes approval for posting.',
        )
      "
      :breadcrumbs="[
        { label: t('common.home', 'Home'), path: '/' },
        {
          label: t('ledgerAdjustments.title', 'Ledger adjustments'),
          path: '/ledger-adjustments',
        },
      ]"
    >
      <template #actions>
        <button
          type="button"
          :title="t('common.refresh', 'Refresh')"
          class="inline-flex items-center justify-center rounded-lg border border-border bg-background p-2 text-muted-foreground transition hover:bg-muted/50 focus:outline-none focus:ring-2 focus:ring-ring disabled:cursor-not-allowed disabled:opacity-60"
          :disabled="loading"
          @click="fetchList(page).catch(() => {})"
        >
          <RefreshCw class="h-4 w-4" :class="{ 'animate-spin': loading }" />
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
          type="button"
          class="inline-flex items-center gap-2 rounded-lg bg-primary-700 px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-primary-700/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60"
          @click="router.push({ name: 'ledger-adjustment-create' })"
        >
          <Plus class="h-4 w-4" />
          {{ t('ledgerAdjustments.newAdjustment', 'New adjustment') }}
        </button>
      </template>
    </PageHeader>

    <!-- Filters -->
    <section
      class="flex flex-wrap items-end gap-3 rounded-lg border border-border bg-card p-4"
    >
      <div class="flex-1 min-w-[180px]">
        <label class="mb-1 block text-xs font-medium text-muted-foreground">
          {{ t('ledgerAdjustments.filters.status', 'Status') }}
        </label>
        <select
          v-model="statusFilter"
          class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground focus:border-primary-700 focus:outline-none focus:ring-2 focus:ring-ring"
        >
          <option value="">
            {{ t('common.all', 'All') }}
          </option>
          <option v-for="s in statuses" :key="s" :value="s">
            {{ statusLabel(s) }}
          </option>
        </select>
      </div>

      <div class="flex-1 min-w-[180px]">
        <label class="mb-1 block text-xs font-medium text-muted-foreground">
          {{ t('ledgerAdjustments.filters.reason', 'Reason') }}
        </label>
        <select
          v-model="reasonFilter"
          class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground focus:border-primary-700 focus:outline-none focus:ring-2 focus:ring-ring"
        >
          <option value="">
            {{ t('common.all', 'All') }}
          </option>
          <option v-for="r in reasons" :key="r" :value="r">
            {{ reasonLabel(r) }}
          </option>
        </select>
      </div>

      <div class="flex-1 min-w-[180px]">
        <label class="mb-1 block text-xs font-medium text-muted-foreground">
          {{ t('ledgerAdjustments.filters.accountType', 'Account type') }}
        </label>
        <select
          v-model="accountTypeFilter"
          class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground focus:border-primary-700 focus:outline-none focus:ring-2 focus:ring-ring"
        >
          <option value="">
            {{ t('common.all', 'All') }}
          </option>
          <option v-for="a in accountTypes" :key="a" :value="a">
            {{ t(`ledgerAdjustments.accountTypes.${a}`, a) }}
          </option>
        </select>
      </div>
    </section>

    <!-- Loading / error -->
    <div
      v-if="loading"
      class="flex items-center justify-center rounded-lg border border-border bg-card py-12 text-sm text-muted-foreground"
    >
      <Loader2 class="mr-2 h-4 w-4 animate-spin" />
      {{ t('common.loading', 'Loading...') }}
    </div>
    <div
      v-else-if="error"
      class="flex items-start gap-2 rounded-lg border border-destructive/30 bg-destructive/5 p-4 text-sm text-destructive"
    >
      <AlertCircle class="mt-0.5 h-4 w-4 shrink-0" />
      <span>{{ error }}</span>
    </div>

    <!-- Empty -->
    <div
      v-else-if="items.length === 0"
      class="flex flex-col items-center justify-center gap-3 rounded-lg border border-dashed border-border bg-card py-16 text-center"
    >
      <Scale class="h-10 w-10 text-muted-foreground" />
      <p class="text-sm font-medium text-foreground">
        {{ t('ledgerAdjustments.empty.title', 'No adjustments yet') }}
      </p>
      <p class="max-w-sm text-xs text-muted-foreground">
        {{
          t(
            'ledgerAdjustments.empty.subtitle',
            'Ledger adjustments are the only way to correct posted ledger entries. Each one is approved twice before it hits the ledger.',
          )
        }}
      </p>
    </div>

    <!-- Table -->
    <div
      v-else
      class="overflow-hidden rounded-lg border border-border bg-card"
    >
      <table class="w-full text-sm">
        <thead class="border-b border-border bg-muted/40 text-xs font-medium uppercase tracking-wide text-muted-foreground">
          <tr>
            <th class="px-4 py-3 text-left">
              {{ t('ledgerAdjustments.table.description', 'Description') }}
            </th>
            <th class="px-4 py-3 text-left">
              {{ t('ledgerAdjustments.table.target', 'Target') }}
            </th>
            <th class="px-4 py-3 text-left">
              {{ t('ledgerAdjustments.table.reason', 'Reason') }}
            </th>
            <th class="px-4 py-3 text-right">
              {{ t('ledgerAdjustments.table.amount', 'Amount') }}
            </th>
            <th class="px-4 py-3 text-left">
              {{ t('ledgerAdjustments.table.status', 'Status') }}
            </th>
            <th class="px-4 py-3 text-left">
              {{ t('ledgerAdjustments.table.created', 'Created') }}
            </th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <tr
            v-for="(adj, idx) in items"
            :key="adj.id"
            :data-row-index="idx"
            class="cursor-pointer transition hover:bg-muted/40"
            :class="{ 'bg-primary-700/5 ring-2 ring-inset ring-primary-700/30': idx === selectedIndex }"
            @click="
              router.push({
                name: 'ledger-adjustment-detail',
                params: { id: adj.id },
              })
            "
          >
            <td class="px-4 py-3">
              <div class="max-w-md truncate font-medium text-foreground">
                {{ adj.description }}
              </div>
              <div class="text-xs text-muted-foreground">
                {{ t(`ledgerAdjustments.entryTypes.${adj.entry_type}`, adj.entry_type) }}
                · {{ adj.supporting_doc_count }}
                {{ t('ledgerAdjustments.table.docs', 'docs') }}
              </div>
            </td>
            <td class="px-4 py-3 text-muted-foreground">
              <div class="flex flex-col">
                <span class="truncate font-medium text-foreground">{{ labelFor(adj) }}</span>
                <span class="text-[10px] uppercase tracking-wide text-muted-foreground">
                  {{ t(`ledgerAdjustments.accountTypes.${adj.target_account_type}`, adj.target_account_type) }}
                </span>
              </div>
            </td>
            <td class="px-4 py-3 text-muted-foreground">
              {{ reasonLabel(adj.reason) }}
            </td>
            <td class="px-4 py-3 text-right font-medium tabular-nums text-foreground">
              {{ formatMoney(adj.amount) }}
            </td>
            <td class="px-4 py-3">
              <Badge :variant="statusVariant(adj.status)">
                {{ statusLabel(adj.status) }}
              </Badge>
            </td>
            <td class="px-4 py-3 text-xs text-muted-foreground">
              {{ formatWhen(adj.created_at) }}
            </td>
          </tr>
        </tbody>
      </table>

      <div
        v-if="totalPages > 1"
        class="flex items-center justify-between border-t border-border bg-muted/20 px-4 py-3 text-xs text-muted-foreground"
      >
        <span>{{ totalRecordsLabel }}</span>
        <Pagination
          :current-page="page"
          :page-size="pageSize"
          :total-items="total"
          :show-items-per-page="false"
          @update:current-page="onPage"
        />
      </div>
    </div>

    <!-- Keyboard shortcut legend -->
    <div
      v-if="showShortcuts"
      class="fixed bottom-6 right-6 z-40 w-80 rounded-lg border border-border bg-popover p-4 text-sm text-popover-foreground shadow-lg"
    >
      <div class="mb-2 flex items-center justify-between">
        <span class="font-semibold">
          {{ t('common.shortcuts', 'Keyboard shortcuts') }}
        </span>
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
