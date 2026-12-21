<!--
  CollectionsView — the F2a Collections workspace (mockup p32): a read-only
  view of incoming payments (financial.payments) with header KPIs and a
  derived clearance_state per row, in one round trip
  (GET /api/v1/collections). Mirrors StatementsWorkspaceView's conventions —
  search kept outside the loading chain, Leases-style pagination,
  PermissionGuard, money/date utils.

  No writes, no clearance gate yet — this surfaces the derived state only.
  `matched` is shown as "Compensated", the terminal label until F2b.
-->
<template>
  <PermissionGuard requires-permission="collections:view" show-fallback>
    <div class="min-h-screen bg-gray-50">
      <div class="container mx-auto px-4 py-8">
        <!-- Header -->
        <div class="mb-8">
          <h1 class="text-3xl font-bold text-gray-900">{{ t('collections.title') }}</h1>
          <p class="mt-2 text-gray-600">{{ t('collections.subtitle') }}</p>
        </div>

        <!-- KPI header cards -->
        <div class="mb-8 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-5">
          <div class="card p-4">
            <p class="text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('collections.kpis.receivedThisMonth') }}</p>
            <p class="mt-1 text-xl font-semibold text-gray-900">{{ money(kpis.received_this_month) }}</p>
            <p class="mt-1 text-xs text-gray-500">{{ t('collections.kpis.count', { count: kpis.received_this_month.count }) }}</p>
          </div>
          <div class="card p-4">
            <p class="text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('collections.kpis.inTransit') }}</p>
            <p class="mt-1 text-xl font-semibold text-gray-900">{{ money(kpis.in_transit) }}</p>
            <p class="mt-1 text-xs text-gray-500">{{ t('collections.kpis.count', { count: kpis.in_transit.count }) }}</p>
          </div>
          <div class="card p-4">
            <p class="text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('collections.kpis.toBeMatched') }}</p>
            <p class="mt-1 text-xl font-semibold text-gray-900">{{ money(kpis.to_be_matched) }}</p>
            <p class="mt-1 text-xs text-gray-500">{{ t('collections.kpis.count', { count: kpis.to_be_matched.count }) }}</p>
          </div>
          <div class="card p-4">
            <p class="text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('collections.kpis.reconciled') }}</p>
            <p class="mt-1 text-xl font-semibold text-gray-900">{{ money(kpis.reconciled) }}</p>
            <p class="mt-1 text-xs text-gray-500">{{ t('collections.kpis.count', { count: kpis.reconciled.count }) }}</p>
          </div>
          <div class="card p-4">
            <p class="text-xs font-medium uppercase tracking-wide text-gray-500">{{ t('collections.kpis.readyToPay') }}</p>
            <p class="mt-1 text-xl font-semibold text-gray-900">{{ money(kpis.ready_to_pay) }}</p>
            <p class="mt-1 text-xs text-gray-500">{{ t('collections.kpis.count', { count: kpis.ready_to_pay.count }) }}</p>
          </div>
        </div>

        <div class="grid grid-cols-1 gap-6 lg:grid-cols-4">
          <div class="lg:col-span-3">
            <!-- Tabs -->
            <div class="mb-6 border-b border-gray-200">
              <nav class="-mb-px flex flex-wrap gap-6" aria-label="Tabs">
                <button
                  v-for="tabDef in tabs"
                  :key="tabDef.value"
                  type="button"
                  role="tab"
                  :aria-selected="activeTab === tabDef.value"
                  class="whitespace-nowrap border-b-2 px-1 py-3 text-sm font-medium"
                  :class="
                    activeTab === tabDef.value
                      ? 'border-primary-600 text-primary-600'
                      : 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-700'
                  "
                  @click="setTab(tabDef.value)"
                >
                  {{ tabDef.label }}
                </button>
              </nav>
            </div>

            <!-- Search + filters — always rendered (outside the loading/empty
                 chain) so the search input never unmounts and loses focus
                 while results refetch. -->
            <div class="mb-4 flex flex-wrap items-center gap-3">
              <div class="relative max-w-xs flex-1">
                <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" />
                <input
                  v-model="searchInput"
                  type="search"
                  class="w-full rounded-md border border-gray-300 py-2 pl-9 pr-8 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
                  :placeholder="t('collections.search.placeholder')"
                />
                <button
                  v-if="searchInput"
                  type="button"
                  class="absolute right-2 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600"
                  :title="t('collections.search.clear')"
                  :aria-label="t('collections.search.clear')"
                  @click="searchInput = ''"
                >
                  <XMarkIcon class="h-4 w-4" />
                </button>
              </div>

              <select
                v-model="channelFilter"
                class="rounded-md border border-gray-300 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
                :aria-label="t('collections.filters.channel')"
                @change="onFilterChange"
              >
                <option value="">{{ t('collections.filters.allChannels') }}</option>
                <option v-for="opt in channelOptions" :key="opt" :value="opt">{{ channelLabel(opt) }}</option>
              </select>

              <input
                v-model="dateFrom"
                type="date"
                class="rounded-md border border-gray-300 py-2 px-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
                :aria-label="t('collections.filters.from')"
                @change="onFilterChange"
              />
              <span class="text-sm text-gray-400">{{ t('collections.filters.to') }}</span>
              <input
                v-model="dateTo"
                type="date"
                class="rounded-md border border-gray-300 py-2 px-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
                :aria-label="t('collections.filters.to')"
                @change="onFilterChange"
              />
            </div>

            <!-- Import history: stubbed on the backend (no import-source
                 signal yet) — render the tab but show an explicit
                 empty/coming state instead of a table. -->
            <div v-if="activeTab === 'import_history'" class="card p-6">
              <div class="py-12 text-center">
                <ClockIcon class="mx-auto h-12 w-12 text-gray-400" />
                <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('collections.importHistory.title') }}</h3>
                <p class="mt-2 text-gray-500">{{ t('collections.importHistory.hint') }}</p>
              </div>
            </div>

            <!-- Loading -->
            <div v-else-if="loading" class="flex items-center justify-center py-12">
              <div class="h-12 w-12 animate-spin rounded-full border-b-2 border-primary-600"></div>
            </div>

            <!-- Error -->
            <div v-else-if="error" class="card p-6">
              <div class="py-12 text-center">
                <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-red-400" />
                <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('common.error') }}</h3>
                <p class="mt-2 text-gray-500">{{ error }}</p>
                <div class="mt-6">
                  <button class="btn-primary" @click="load">{{ t('common.retry') }}</button>
                </div>
              </div>
            </div>

            <!-- Empty (no filters applied) -->
            <div v-else-if="items.length === 0 && !hasActiveFilters" class="card p-6">
              <div class="py-12 text-center">
                <BanknotesIcon class="mx-auto h-12 w-12 text-gray-400" />
                <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('collections.empty') }}</h3>
                <p class="mt-2 text-gray-500">{{ t('collections.emptyHint') }}</p>
              </div>
            </div>

            <!-- Search/filters matched no rows -->
            <div v-else-if="items.length === 0 && hasActiveFilters" class="card p-6">
              <div class="py-12 text-center">
                <BanknotesIcon class="mx-auto h-12 w-12 text-gray-400" />
                <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('collections.noMatches') }}</h3>
              </div>
            </div>

            <!-- Table -->
            <div v-else class="card overflow-hidden">
              <div class="overflow-x-auto">
                <table class="min-w-full divide-y divide-gray-200">
                  <thead class="bg-gray-50">
                    <tr>
                      <th scope="col" class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('collections.table.date') }}</th>
                      <th scope="col" class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('collections.table.renter') }}</th>
                      <th scope="col" class="px-4 py-3 text-right text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('collections.table.amount') }}</th>
                      <th scope="col" class="px-4 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">{{ t('collections.table.status') }}</th>
                      <th scope="col" class="w-10 px-2 py-3"><span class="sr-only">{{ t('common.viewDetails') }}</span></th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-gray-200 bg-white">
                    <template v-for="item in items" :key="item.id">
                      <!-- The whole row opens its details (channel, reference, allocation, next step). -->
                      <tr
                        class="cursor-pointer hover:bg-gray-50"
                        :class="{ 'bg-gray-50': expandedId === item.id }"
                        :data-testid="`collection-row-${item.id}`"
                        @click="toggleExpanded(item.id)"
                      >
                        <td class="whitespace-nowrap px-4 py-3 align-top text-sm text-gray-900">{{ formatCalendarDate(item.date) }}</td>
                        <td class="px-4 py-3 align-top text-sm">
                          <div class="font-medium text-gray-900">{{ titledName(item.payer_name, item.payer_salutation, t) || '—' }}</div>
                          <div v-if="item.property_unit" class="text-gray-500">{{ item.property_unit }}</div>
                        </td>
                        <td class="whitespace-nowrap px-4 py-3 text-right align-top text-sm">
                          <div class="font-semibold text-gray-900">{{ formatMoney(fromMinorUnits(item.amount, item.currency), item.currency) }}</div>
                          <div v-if="item.unallocated_amount > 0" class="text-xs text-amber-600">
                            {{ t('collections.table.unallocatedOf', { amount: formatMoney(fromMinorUnits(item.unallocated_amount, item.currency), item.currency) }) }}
                          </div>
                        </td>
                        <td class="whitespace-nowrap px-4 py-3 align-top">
                          <span class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium" :class="clearanceBadgeClass(item.clearance_state)">
                            {{ clearanceLabel(item.clearance_state) }}
                          </span>
                        </td>
                        <td class="px-2 py-3 text-right align-top">
                          <button
                            type="button"
                            class="rounded text-gray-400 hover:text-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-500"
                            :title="t('common.viewDetails')"
                            :aria-label="t('common.viewDetails')"
                            :aria-expanded="expandedId === item.id"
                            @click.stop="toggleExpanded(item.id)"
                          >
                            <ChevronDownIcon class="h-5 w-5 transition-transform" :class="{ 'rotate-180': expandedId === item.id }" />
                          </button>
                        </td>
                      </tr>
                      <tr v-if="expandedId === item.id" class="bg-gray-50" :data-testid="`collection-details-${item.id}`">
                        <td colspan="5" class="px-4 pb-4 pt-1 text-sm">
                          <dl class="grid grid-cols-2 gap-x-6 gap-y-2 sm:grid-cols-4">
                            <div>
                              <dt class="text-xs uppercase tracking-wider text-gray-500">{{ t('collections.table.channel') }}</dt>
                              <dd class="text-gray-900">{{ channelLabel(item.channel) }}</dd>
                            </div>
                            <div>
                              <dt class="text-xs uppercase tracking-wider text-gray-500">{{ t('collections.table.reference') }}</dt>
                              <dd class="break-all text-gray-900">{{ item.reference || '—' }}</dd>
                            </div>
                            <div>
                              <dt class="text-xs uppercase tracking-wider text-gray-500">{{ t('collections.table.allocation') }}</dt>
                              <dd class="text-gray-900">{{ formatMoney(fromMinorUnits(item.allocated_amount, item.currency), item.currency) }}</dd>
                            </div>
                            <div class="col-span-2 sm:col-span-4">
                              <dt class="text-xs uppercase tracking-wider text-gray-500">{{ t('collections.nextStep.label') }}</dt>
                              <dd class="text-gray-700">{{ nextStepHint(item.clearance_state) }}</dd>
                            </div>
                          </dl>
                        </td>
                      </tr>
                    </template>
                  </tbody>
                </table>
              </div>

              <!-- Pagination — mirrors LeaseListView's page-number + prev/next UX. -->
              <div
                v-if="pagination.totalPages > 1"
                class="flex items-center justify-between border-t border-gray-200 bg-white px-4 py-3 sm:px-6"
              >
                <p class="text-sm text-gray-700">
                  {{ t('common.showing') }}
                  <span class="font-medium">{{ paginationStart }}</span>
                  {{ t('common.to') }}
                  <span class="font-medium">{{ paginationEnd }}</span>
                  {{ t('common.of') }}
                  <span class="font-medium">{{ totalCount }}</span>
                  {{ t('common.results') }}
                </p>
                <div class="flex items-center gap-2">
                  <button
                    class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
                    :disabled="pagination.page === 1"
                    @click="goToPage(1)"
                  >
                    {{ t('common.first') }}
                  </button>
                  <button
                    class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
                    :disabled="pagination.page === 1"
                    @click="goToPage(pagination.page - 1)"
                  >
                    {{ t('common.previous') }}
                  </button>
                  <div class="flex items-center gap-1">
                    <button
                      v-for="p in visiblePages"
                      :key="p"
                      class="rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
                      :class="
                        p === pagination.page
                          ? 'bg-primary-600 text-white'
                          : 'border border-gray-300 bg-white text-gray-700 hover:bg-gray-50'
                      "
                      @click="goToPage(p)"
                    >
                      {{ p }}
                    </button>
                  </div>
                  <button
                    class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
                    :disabled="pagination.page >= pagination.totalPages"
                    @click="goToPage(pagination.page + 1)"
                  >
                    {{ t('common.next') }}
                  </button>
                  <button
                    class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
                    :disabled="pagination.page >= pagination.totalPages"
                    @click="goToPage(pagination.totalPages)"
                  >
                    {{ t('common.last') }}
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- Collection workflow legend (mockup's side panel) — static. -->
          <aside class="lg:col-span-1">
            <div class="card p-4">
              <h2 class="text-sm font-semibold text-gray-900">{{ t('collections.workflow.title') }}</h2>
              <ol class="mt-3 space-y-3">
                <li v-for="(step, idx) in workflowSteps" :key="step.key" class="flex gap-3">
                  <span class="flex h-6 w-6 flex-none items-center justify-center rounded-full bg-primary-100 text-xs font-semibold text-primary-700">
                    {{ idx + 1 }}
                  </span>
                  <div>
                    <p class="text-sm font-medium text-gray-900">{{ step.label }}</p>
                    <p class="text-xs text-gray-500">{{ step.hint }}</p>
                  </div>
                </li>
              </ol>
            </div>
          </aside>
        </div>
      </div>
    </div>

    <template #fallback>
      <div class="flex min-h-screen items-center justify-center bg-gray-50 px-4">
        <p class="text-gray-600">{{ t('errors.accessDenied', 'Access denied') }}</p>
      </div>
    </template>
  </PermissionGuard>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import {
  ExclamationTriangleIcon,
  BanknotesIcon,
  ClockIcon,
  ChevronDownIcon,
  MagnifyingGlassIcon,
  XMarkIcon,
} from '@heroicons/vue/24/outline'
import PermissionGuard from '@/components/adaptive/PermissionGuard.vue'
import { collectionsService } from '@/services/collectionsService'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { debounce } from '@/utils/debounce'
import type { CollectionsItem, CollectionsKPIs, CollectionsTab, ClearanceState } from '@/types/collections'
import { EMPTY_COLLECTIONS_KPI } from '@/types/collections'

const { t } = useI18n()
const route = useRoute()

const activeTab = ref<CollectionsTab>('all')
const items = ref<CollectionsItem[]>([])
const kpis = ref<CollectionsKPIs>({
  received_this_month: EMPTY_COLLECTIONS_KPI,
  in_transit: EMPTY_COLLECTIONS_KPI,
  to_be_matched: EMPTY_COLLECTIONS_KPI,
  reconciled: EMPTY_COLLECTIONS_KPI,
  ready_to_pay: EMPTY_COLLECTIONS_KPI,
})
const totalCount = ref(0)
const loading = ref(false)
const error = ref('')
const expandedId = ref<string | null>(null)

// Pagination — offset/limit at the service call, page-based in the UI
// (mirrors LeaseListView's / StatementsWorkspaceView's pagination model).
const pageSize = 20
const page = ref(1)
const pagination = computed(() => ({
  page: page.value,
  pageSize,
  total: totalCount.value,
  totalPages: Math.max(1, Math.ceil(totalCount.value / pageSize)),
}))

const paginationStart = computed(() => (totalCount.value === 0 ? 0 : (page.value - 1) * pageSize + 1))
const paginationEnd = computed(() => Math.min(page.value * pageSize, totalCount.value))

const visiblePages = computed(() => {
  const pages: number[] = []
  const total = pagination.value.totalPages
  const current = pagination.value.page
  let start = Math.max(1, current - 2)
  const end = Math.min(total, start + 4)
  if (end - start < 4) {
    start = Math.max(1, end - 4)
  }
  for (let i = start; i <= end; i++) {
    pages.push(i)
  }
  return pages
})

function goToPage(target: number) {
  if (target >= 1 && target <= pagination.value.totalPages && target !== page.value) {
    page.value = target
    load()
  }
}

// Server-side search (GET /api/v1/collections?search=) — matches payer name
// or reference over the full filtered result set, so `total` reflects it.
const searchInput = ref('')
const searchQuery = ref('')
const setDebouncedQuery = debounce((value: string) => {
  searchQuery.value = value
}, 250)
watch(searchInput, (value) => setDebouncedQuery(value))
watch(searchQuery, () => {
  page.value = 1
  load()
})

const channelFilter = ref('')
const dateFrom = ref('')
const dateTo = ref('')

function onFilterChange() {
  page.value = 1
  load()
}

const hasActiveFilters = computed(
  () => !!searchQuery.value || !!channelFilter.value || !!dateFrom.value || !!dateTo.value || activeTab.value !== 'all'
)

const tabs = computed<{ value: CollectionsTab; label: string }[]>(() => [
  { value: 'all', label: t('collections.tabs.all') },
  { value: 'follow_up', label: t('collections.tabs.followUp') },
  { value: 'reconciliation', label: t('collections.tabs.reconciliation') },
  { value: 'partial', label: t('collections.tabs.partial') },
  { value: 'exceptions', label: t('collections.tabs.exceptions') },
  { value: 'import_history', label: t('collections.tabs.importHistory') },
])

const channelOptions = ['bank_transfer', 'bank_deposit', 'orange_money', 'wave', 'moov_money', 'mtn_momo', 'pispi', 'crypto', 'cash', 'check', 'card', 'other']

function channelLabel(channel: string): string {
  if (!channel) return '—'
  return t(`collections.channel.${channel}`, channel)
}

const CLEARANCE_BADGE_CLASSES: Record<string, string> = {
  flagged: 'bg-red-100 text-red-800',
  in_transit: 'bg-blue-100 text-blue-800',
  received: 'bg-gray-100 text-gray-800',
  allocated: 'bg-purple-100 text-purple-800',
  matched: 'bg-green-100 text-green-800',
}

function clearanceBadgeClass(state: string): string {
  return CLEARANCE_BADGE_CLASSES[state] || 'bg-gray-100 text-gray-800'
}

function clearanceLabel(state: string): string {
  return t(`collections.clearanceState.${state}`, state)
}

function nextStepHint(state: string): string {
  return t(`collections.nextStep.${state}`, t('collections.nextStep.default'))
}

function toggleExpanded(id: string) {
  expandedId.value = expandedId.value === id ? null : id
}

const workflowSteps = computed(() => [
  { key: 'flagged' as ClearanceState, label: t('collections.workflow.steps.flagged'), hint: t('collections.workflow.hints.flagged') },
  { key: 'received' as ClearanceState, label: t('collections.workflow.steps.received'), hint: t('collections.workflow.hints.received') },
  { key: 'reconciled', label: t('collections.workflow.steps.reconciled'), hint: t('collections.workflow.hints.reconciled') },
  { key: 'allocated' as ClearanceState, label: t('collections.workflow.steps.allocated'), hint: t('collections.workflow.hints.allocated') },
  { key: 'matched' as ClearanceState, label: t('collections.workflow.steps.matched'), hint: t('collections.workflow.hints.matched') },
  { key: 'compensated', label: t('collections.workflow.steps.compensated'), hint: t('collections.workflow.hints.compensated') },
])

function money(kpi: { amount: number; currency: string }): string {
  return formatMoney(fromMinorUnits(kpi.amount, kpi.currency), kpi.currency)
}

function setTab(tab: CollectionsTab) {
  activeTab.value = tab
  page.value = 1
  expandedId.value = null
  load()
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const result = await collectionsService.list({
      tab: activeTab.value,
      search: searchQuery.value.trim() || undefined,
      channel: channelFilter.value || undefined,
      date_from: dateFrom.value || undefined,
      date_to: dateTo.value || undefined,
      page: page.value,
      page_size: pageSize,
    })
    items.value = result.items
    totalCount.value = result.total
    kpis.value = result.kpis
  } catch (err: unknown) {
    const axiosErr = err as { response?: { data?: { message?: string } }; message?: string }
    error.value = axiosErr?.response?.data?.message || axiosErr?.message || t('collections.loadFailed')
    items.value = []
    totalCount.value = 0
  } finally {
    loading.value = false
  }
}

const VALID_TABS: CollectionsTab[] = ['all', 'reconciliation', 'partial', 'exceptions', 'follow_up', 'import_history']

onMounted(() => {
  // Deep-linked tab (e.g. from the Control Center cockpit's exception rows
  // and "Open Receivables" actions — ?tab=exceptions, ?tab=reconciliation, etc.).
  const initialTab = typeof route.query.tab === 'string' ? route.query.tab : null
  if (initialTab && (VALID_TABS as string[]).includes(initialTab)) {
    activeTab.value = initialTab as CollectionsTab
  }
  load()
})
</script>
