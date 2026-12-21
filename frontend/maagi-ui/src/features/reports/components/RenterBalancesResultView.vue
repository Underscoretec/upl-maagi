<template>
  <div class="space-y-6" data-testid="renter-balances-result">
    <!-- Insights summary -->
    <div class="bg-gradient-to-br from-primary-50 to-white rounded-lg border border-primary-100 p-6" data-testid="insights-block">
      <h2 class="text-base font-semibold text-gray-900 mb-4">
        {{ t('reports.renter_balances.insights') }}
      </h2>
      <dl class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 text-sm">
        <div>
          <dt class="text-gray-600">{{ t('reports.renter_balances.insight_collection_rate') }}</dt>
          <dd class="text-xl font-bold text-gray-900">{{ insights.collectionRate }}</dd>
          <dd class="text-xs text-gray-500 mt-1">{{ t('reports.renter_balances.insight_collection_rate_hint') }}</dd>
        </div>
        <div>
          <dt class="text-gray-600">{{ t('reports.renter_balances.insight_with_balance') }}</dt>
          <dd class="text-xl font-bold" :class="insights.rentersWithBalance > 0 ? 'text-red-600' : 'text-gray-900'">
            {{ insights.rentersWithBalance }} / {{ result.totals.renter_count }}
          </dd>
          <dd class="text-xs text-gray-500 mt-1">{{ t('reports.renter_balances.insight_with_balance_hint') }}</dd>
        </div>
        <div>
          <dt class="text-gray-600">{{ t('reports.renter_balances.insight_top_debtor') }}</dt>
          <dd class="text-base font-semibold text-gray-900 truncate" :title="insights.topDebtorName">
            {{ insights.topDebtorName || '—' }}
          </dd>
          <dd class="text-xs text-red-600 mt-1">
            {{ insights.topDebtorAmount > 0 ? formatAmount(insights.topDebtorAmount) : '—' }}
          </dd>
        </div>
        <div>
          <dt class="text-gray-600">{{ t('reports.renter_balances.insight_avg_outstanding') }}</dt>
          <dd class="text-xl font-bold text-gray-900">{{ formatAmount(insights.avgOutstanding) }}</dd>
          <dd class="text-xs text-gray-500 mt-1">{{ t('reports.renter_balances.insight_avg_outstanding_hint') }}</dd>
        </div>
      </dl>
    </div>

    <!-- Totals summary card -->
    <div class="bg-white rounded-lg border p-6">
      <div class="flex items-start justify-between gap-4 flex-wrap mb-4">
        <h2 class="text-base font-semibold text-gray-900">
          {{ t('reports.renter_balances.agency_totals') }} — {{ result.currency }}
          <span class="text-sm font-normal text-gray-500">
            ({{ result.period.start_date }} – {{ result.period.end_date }})
          </span>
        </h2>
        <button
          type="button"
          class="inline-flex items-center gap-2 px-3 py-1.5 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50"
          :disabled="result.renters.length === 0"
          data-testid="export-csv-btn"
          @click="exportCsv"
        >
          <ArrowDownTrayIcon class="h-4 w-4" aria-hidden="true" />
          {{ t('reports.action.export_csv') }}
        </button>
      </div>
      <dl class="grid grid-cols-2 sm:grid-cols-4 gap-4 text-sm" data-testid="totals-block">
        <div>
          <dt class="text-gray-600">{{ t('reports.renter_balances.renters') }}</dt>
          <dd class="text-xl font-bold text-gray-900">{{ result.totals.renter_count }}</dd>
        </div>
        <div>
          <dt class="text-gray-600">{{ t('reports.renter_balances.total_due') }}</dt>
          <dd class="text-xl font-bold text-gray-900">{{ formatAmount(result.totals.total_due) }}</dd>
        </div>
        <div>
          <dt class="text-gray-600">{{ t('reports.renter_balances.total_paid') }}</dt>
          <dd class="text-xl font-bold text-green-700">{{ formatAmount(result.totals.total_paid) }}</dd>
        </div>
        <div>
          <dt class="text-gray-600">{{ t('reports.renter_balances.outstanding') }}</dt>
          <dd class="text-xl font-bold" :class="result.totals.total_outstanding > 0 ? 'text-red-600' : 'text-gray-900'">
            {{ formatAmount(result.totals.total_outstanding) }}
          </dd>
        </div>
      </dl>
    </div>

    <!-- Filter + search bar -->
    <div class="bg-white rounded-lg border px-4 py-3 flex items-center gap-3 flex-wrap">
      <div class="relative flex-1 min-w-64">
        <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" aria-hidden="true" />
        <input
          v-model="searchQuery"
          type="text"
          class="w-full pl-9 pr-3 py-2 text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
          :placeholder="t('reports.renter_balances.search_placeholder')"
          data-testid="search-input"
        />
      </div>
      <label class="inline-flex items-center gap-2 text-sm text-gray-700">
        <input
          v-model="filterOutstandingOnly"
          type="checkbox"
          class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
          data-testid="filter-outstanding"
        />
        {{ t('reports.renter_balances.filter_outstanding_only') }}
      </label>
      <span class="text-xs text-gray-500" data-testid="filter-count">
        {{ t('reports.renter_balances.matching_count', { count: filteredRows.length, total: result.renters.length }) }}
      </span>
    </div>

    <!-- Per-renter table -->
    <div class="bg-white rounded-lg border">
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200 text-sm">
          <thead class="bg-gray-50">
            <tr>
              <th
                v-for="col in columns"
                :key="col.key"
                scope="col"
                :class="[
                  'px-4 py-3 text-xs font-medium text-gray-600 uppercase tracking-wider whitespace-nowrap select-none',
                  col.align === 'right' ? 'text-right' : col.align === 'center' ? 'text-center' : 'text-left',
                  col.sortable ? 'cursor-pointer hover:bg-gray-100' : '',
                ]"
                @click="col.sortable && col.key !== 'links' && handleSort(col.key as SortKey)"
              >
                <span class="inline-flex items-center gap-1">
                  {{ t(col.labelKey) }}
                  <span v-if="col.sortable && sortKey === col.key" aria-hidden="true">
                    <ChevronUpIcon v-if="sortDir === 'asc'" class="h-3 w-3" />
                    <ChevronDownIcon v-else class="h-3 w-3" />
                  </span>
                </span>
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-200">
            <template v-for="renter in pageRows" :key="renter.renter_id">
              <!-- Main row -->
              <tr class="hover:bg-gray-50 cursor-pointer" @click="toggleRenter(renter.renter_id)">
                <td class="px-4 py-3 font-medium text-gray-900">
                  <div class="flex items-center gap-2 max-w-xs">
                    <span class="text-xs text-gray-400 flex-shrink-0">{{ expandedRenters.has(renter.renter_id) ? '▾' : '▸' }}</span>
                    <span class="truncate" :title="titledName(renter.renter_name, renter.renter_salutation, t)">{{ titledName(renter.renter_name, renter.renter_salutation, t) }}</span>
                    <span class="ml-1 text-xs text-gray-400 flex-shrink-0">{{ renter.renter_code }}</span>
                  </div>
                </td>
                <td class="px-4 py-3 text-gray-600">{{ renter.lease_count }}</td>
                <td class="px-4 py-3 text-right text-gray-900 whitespace-nowrap">{{ formatAmount(renter.total_due) }}</td>
                <td class="px-4 py-3 text-right text-green-700 whitespace-nowrap">{{ formatAmount(renter.total_paid) }}</td>
                <td class="px-4 py-3 text-right whitespace-nowrap" :class="renter.total_outstanding > 0 ? 'text-red-600 font-medium' : 'text-gray-600'">
                  {{ formatAmount(renter.total_outstanding) }}
                </td>
                <td class="px-4 py-3 text-center">
                  <div class="flex justify-center items-center gap-1">
                    <router-link
                      :to="{ name: 'renters-detail', params: { id: renter.renter_id } }"
                      class="inline-flex items-center justify-center h-8 w-8 rounded-md text-primary-600 hover:bg-primary-50 hover:text-primary-800 focus:outline-none focus:ring-2 focus:ring-primary-500"
                      :title="t('reports.renter_balances.link_profile')"
                      :aria-label="t('reports.renter_balances.link_profile')"
                      @click.stop
                    >
                      <UserIcon class="h-4 w-4" aria-hidden="true" />
                    </router-link>
                    <router-link
                      :to="{ name: 'leases', query: { renter_id: renter.renter_id } }"
                      class="inline-flex items-center justify-center h-8 w-8 rounded-md text-primary-600 hover:bg-primary-50 hover:text-primary-800 focus:outline-none focus:ring-2 focus:ring-primary-500"
                      :title="t('reports.renter_balances.link_leases')"
                      :aria-label="t('reports.renter_balances.link_leases')"
                      @click.stop
                    >
                      <DocumentTextIcon class="h-4 w-4" aria-hidden="true" />
                    </router-link>
                    <router-link
                      :to="{ name: 'renters-detail', params: { id: renter.renter_id }, hash: '#payments' }"
                      class="inline-flex items-center justify-center h-8 w-8 rounded-md text-primary-600 hover:bg-primary-50 hover:text-primary-800 focus:outline-none focus:ring-2 focus:ring-primary-500"
                      :title="t('reports.renter_balances.link_payments')"
                      :aria-label="t('reports.renter_balances.link_payments')"
                      @click.stop
                    >
                      <BanknotesIcon class="h-4 w-4" aria-hidden="true" />
                    </router-link>
                  </div>
                </td>
              </tr>
              <!-- Expanded breakdown: one block per lease with its own year table.
                   Single-lease renters still see exactly one block (no extra clicks);
                   multi-lease renters get clearly separated, individually-totalled blocks. -->
              <tr v-if="expandedRenters.has(renter.renter_id)" class="bg-gray-100">
                <td colspan="6" class="px-8 py-4 space-y-4">
                  <div
                    v-for="lease in renter.leases"
                    :key="lease.lease_id"
                    class="bg-white border border-gray-200 rounded-md p-4"
                  >
                    <!-- Lease header with totals -->
                    <div class="flex items-start justify-between flex-wrap gap-3 mb-3">
                      <div class="flex items-center gap-2">
                        <DocumentTextIcon class="h-4 w-4 text-gray-500" aria-hidden="true" />
                        <span class="text-sm font-semibold text-gray-900">
                          {{ t('reports.renter_balances.expanded_lease_label') }}
                        </span>
                        <router-link
                          :to="{ name: 'leases-detail', params: { id: lease.lease_id } }"
                          class="text-sm font-mono text-primary-700 hover:underline"
                          @click.stop
                        >
                          {{ lease.lease_number || lease.lease_id }}
                        </router-link>
                      </div>
                      <dl class="flex items-center gap-6 text-xs">
                        <div class="text-right">
                          <dt class="text-gray-500">{{ t('reports.renter_balances.col_due') }}</dt>
                          <dd class="font-semibold text-gray-900">{{ formatAmount(lease.total_due) }}</dd>
                        </div>
                        <div class="text-right">
                          <dt class="text-gray-500">{{ t('reports.renter_balances.col_paid') }}</dt>
                          <dd class="font-semibold text-green-700">{{ formatAmount(lease.total_paid) }}</dd>
                        </div>
                        <div class="text-right">
                          <dt class="text-gray-500">{{ t('reports.renter_balances.col_outstanding') }}</dt>
                          <dd class="font-semibold" :class="lease.total_outstanding > 0 ? 'text-red-600' : 'text-gray-900'">
                            {{ formatAmount(lease.total_outstanding) }}
                          </dd>
                        </div>
                      </dl>
                    </div>

                    <!-- Per-year table for this lease -->
                    <table class="w-full text-sm">
                      <thead>
                        <tr class="text-gray-700 border-b border-gray-300">
                          <th class="text-left py-2 pr-4 font-semibold">{{ t('reports.renter_balances.col_year') }}</th>
                          <th class="text-right py-2 pr-4 font-semibold">{{ t('reports.renter_balances.col_due') }}</th>
                          <th class="text-right py-2 pr-4 font-semibold">{{ t('reports.renter_balances.col_paid') }}</th>
                          <th class="text-right py-2 font-semibold">{{ t('reports.renter_balances.col_outstanding') }}</th>
                        </tr>
                      </thead>
                      <tbody class="divide-y divide-gray-200">
                        <tr v-for="row in lease.by_year" :key="row.year">
                          <td class="py-2 pr-4 font-semibold text-gray-900">{{ row.year }}</td>
                          <td class="py-2 pr-4 text-right text-gray-900">{{ formatAmount(row.due) }}</td>
                          <td class="py-2 pr-4 text-right font-semibold text-green-700">{{ formatAmount(row.paid) }}</td>
                          <td class="py-2 text-right font-semibold" :class="row.outstanding > 0 ? 'text-red-600' : 'text-gray-900'">
                            {{ formatAmount(row.outstanding) }}
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>

                  <!-- Multi-lease renter: show the renter-wide year totals as a footer table -->
                  <div v-if="renter.leases.length > 1" class="bg-primary-50 border border-primary-100 rounded-md p-4">
                    <div class="text-sm font-semibold text-gray-900 mb-3">
                      {{ t('reports.renter_balances.expanded_renter_total') }}
                    </div>
                    <table class="w-full text-sm">
                      <thead>
                        <tr class="text-gray-700 border-b border-primary-200">
                          <th class="text-left py-2 pr-4 font-semibold">{{ t('reports.renter_balances.col_year') }}</th>
                          <th class="text-right py-2 pr-4 font-semibold">{{ t('reports.renter_balances.col_due') }}</th>
                          <th class="text-right py-2 pr-4 font-semibold">{{ t('reports.renter_balances.col_paid') }}</th>
                          <th class="text-right py-2 font-semibold">{{ t('reports.renter_balances.col_outstanding') }}</th>
                        </tr>
                      </thead>
                      <tbody class="divide-y divide-primary-100">
                        <tr v-for="row in renter.by_year" :key="row.year">
                          <td class="py-2 pr-4 font-semibold text-gray-900">{{ row.year }}</td>
                          <td class="py-2 pr-4 text-right text-gray-900">{{ formatAmount(row.due) }}</td>
                          <td class="py-2 pr-4 text-right font-semibold text-green-700">{{ formatAmount(row.paid) }}</td>
                          <td class="py-2 text-right font-semibold" :class="row.outstanding > 0 ? 'text-red-600' : 'text-gray-900'">
                            {{ formatAmount(row.outstanding) }}
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                </td>
              </tr>
            </template>
            <tr v-if="filteredRows.length === 0">
              <td colspan="6" class="px-4 py-8 text-center text-sm text-gray-500">
                {{ t('reports.renter_balances.no_match') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div
        v-if="totalPages > 1"
        class="px-6 py-4 border-t border-gray-200 flex items-center justify-between bg-gray-50 rounded-b-lg flex-wrap gap-3"
      >
        <div class="flex items-center space-x-2">
          <span class="text-sm font-medium text-gray-700">
            {{ t('common.page') }} {{ currentPage }} {{ t('common.of') }} {{ totalPages }}
          </span>
          <span class="text-sm text-gray-500">
            ({{ paginationStart }}–{{ paginationEnd }} / {{ filteredRows.length }})
          </span>
        </div>
        <div class="flex items-center space-x-2">
          <button
            type="button"
            class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            :disabled="currentPage === 1"
            @click="goToPage(1)"
          >
            {{ t('common.first') }}
          </button>
          <button
            type="button"
            class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            :disabled="currentPage === 1"
            :aria-label="t('common.previous')"
            @click="goToPage(currentPage - 1)"
          >
            <ChevronLeftIcon class="h-4 w-4" />
          </button>
          <div class="flex items-center space-x-1">
            <button
              v-for="page in visiblePages"
              :key="page"
              type="button"
              :class="[
                'px-3 py-1.5 text-sm font-medium rounded-md transition-colors',
                page === currentPage
                  ? 'bg-primary-600 text-white shadow-sm'
                  : 'border border-gray-300 bg-white text-gray-700 shadow-sm hover:bg-gray-100'
              ]"
              @click="goToPage(page)"
            >
              {{ page }}
            </button>
          </div>
          <button
            type="button"
            class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            :disabled="currentPage >= totalPages"
            :aria-label="t('common.next')"
            @click="goToPage(currentPage + 1)"
          >
            <ChevronRightIcon class="h-4 w-4" />
          </button>
          <button
            type="button"
            class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            :disabled="currentPage >= totalPages"
            @click="goToPage(totalPages)"
          >
            {{ t('common.last') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { useRouter } from 'vue-router'
import {
  UserIcon,
  DocumentTextIcon,
  BanknotesIcon,
  ArrowDownTrayIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  MagnifyingGlassIcon,
} from '@heroicons/vue/24/outline'
import { formatMoney } from '@/utils/currency'
import { useReportsStore } from '@/stores/reports'
import { useToast } from '@/composables/useToast'
import { submitCsvFromActiveJob } from '../composables/useExportCsv'
import type { RenterBalancesResult, RenterRollupEntry } from '@/types/reports'

const { t } = useI18n()
const router = useRouter()
const store = useReportsStore()
const toast = useToast()
const props = defineProps<{ result: RenterBalancesResult }>()

// ---------------------------------------------------------------------------
// Insights
// ---------------------------------------------------------------------------

const insights = computed(() => {
  // Defensive against transient null/undefined while the parent swaps
  // `activeResult` out from under us (e.g. during the CSV-export flow when
  // a sibling fetchResult call briefly replaces the renter payload).
  const renters = props.result?.renters ?? []
  const totals = props.result?.totals ?? { total_due: 0, total_paid: 0, total_outstanding: 0, renter_count: 0 }

  let topDebtor: RenterRollupEntry | null = null
  let withBalance = 0
  for (const r of renters) {
    if (r.total_outstanding > 0) {
      withBalance++
      if (!topDebtor || r.total_outstanding > topDebtor.total_outstanding) {
        topDebtor = r
      }
    }
  }

  const collectionRate =
    totals.total_due > 0
      ? `${((totals.total_paid / totals.total_due) * 100).toFixed(1)}%`
      : '—'

  const avgOutstanding =
    withBalance > 0 ? Math.round(totals.total_outstanding / withBalance) : 0

  return {
    collectionRate,
    rentersWithBalance: withBalance,
    topDebtorName: topDebtor ? titledName(topDebtor.renter_name, topDebtor.renter_salutation, t) : '',
    topDebtorAmount: topDebtor?.total_outstanding ?? 0,
    avgOutstanding,
  }
})

// ---------------------------------------------------------------------------
// Search + filter + sort + pagination
// ---------------------------------------------------------------------------

const searchQuery = ref('')
const filterOutstandingOnly = ref(false)
type SortKey = 'name' | 'leases' | 'due' | 'paid' | 'outstanding'
const sortKey = ref<SortKey>('outstanding')
const sortDir = ref<'asc' | 'desc'>('desc')
const currentPage = ref(1)
const PAGE_SIZE = 25

const columns: Array<{ key: SortKey | 'links'; labelKey: string; align?: 'left' | 'right' | 'center'; sortable?: boolean }> = [
  { key: 'name', labelKey: 'reports.renter_balances.col_renter', align: 'left', sortable: true },
  { key: 'leases', labelKey: 'reports.renter_balances.col_leases', align: 'left', sortable: true },
  { key: 'due', labelKey: 'reports.renter_balances.col_due', align: 'right', sortable: true },
  { key: 'paid', labelKey: 'reports.renter_balances.col_paid', align: 'right', sortable: true },
  { key: 'outstanding', labelKey: 'reports.renter_balances.col_outstanding', align: 'right', sortable: true },
  { key: 'links', labelKey: 'reports.renter_balances.col_links', align: 'center', sortable: false },
]

function handleSort(key: SortKey) {
  if (sortKey.value === key) {
    sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortKey.value = key
    sortDir.value = key === 'name' || key === 'leases' ? 'asc' : 'desc'
  }
}

const filteredRows = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  const arr = props.result.renters.filter((r) => {
    if (filterOutstandingOnly.value && r.total_outstanding <= 0) return false
    if (!q) return true
    if (matchesSearch(r.renter_name, q)) return true
    if (matchesSearch(r.renter_code, q)) return true
    return r.leases?.some((l) => matchesSearch(l.lease_number, q))
  })

  // Stable sort with selected column
  const dir = sortDir.value === 'asc' ? 1 : -1
  return arr.slice().sort((a, b) => {
    let cmp = 0
    switch (sortKey.value) {
      case 'name':
        cmp = (a.renter_name || '').localeCompare(b.renter_name || '')
        break
      case 'leases':
        cmp = a.lease_count - b.lease_count
        break
      case 'due':
        cmp = a.total_due - b.total_due
        break
      case 'paid':
        cmp = a.total_paid - b.total_paid
        break
      case 'outstanding':
        cmp = a.total_outstanding - b.total_outstanding
        break
    }
    return cmp * dir
  })
})

// Reset to page 1 when filters or sort change.
watch([searchQuery, filterOutstandingOnly, sortKey, sortDir], () => {
  currentPage.value = 1
})

const totalPages = computed(() =>
  Math.max(1, Math.ceil(filteredRows.value.length / PAGE_SIZE))
)

const paginationStart = computed(() =>
  filteredRows.value.length === 0 ? 0 : (currentPage.value - 1) * PAGE_SIZE + 1
)

const paginationEnd = computed(() =>
  Math.min(currentPage.value * PAGE_SIZE, filteredRows.value.length)
)

const pageRows = computed(() => {
  const start = (currentPage.value - 1) * PAGE_SIZE
  return filteredRows.value.slice(start, start + PAGE_SIZE)
})

const visiblePages = computed(() => {
  const pages: number[] = []
  const total = totalPages.value
  const current = currentPage.value
  let start = Math.max(1, current - 2)
  const end = Math.min(total, start + 4)
  if (end - start < 4) start = Math.max(1, end - 4)
  for (let i = start; i <= end; i++) pages.push(i)
  return pages
})

function goToPage(page: number): void {
  if (page < 1 || page > totalPages.value || page === currentPage.value) return
  currentPage.value = page
}

// ---------------------------------------------------------------------------
// Expand / collapse
// ---------------------------------------------------------------------------

const expandedRenters = ref<Set<string>>(new Set())

function toggleRenter(id: string) {
  if (expandedRenters.value.has(id)) {
    expandedRenters.value.delete(id)
  } else {
    expandedRenters.value.add(id)
  }
}

function formatAmount(amount: number): string {
  return formatMoney(amount, props.result.currency)
}

// ---------------------------------------------------------------------------
// CSV export — delegates to the backend so the on-screen JSON view and the
// downloaded CSV use the SAME spec (per docs/proposals/agency/reporting/
// csv-export-consistency.md). Submits a new format=csv job using the same
// params as the active JSON job, then navigates to the new job's detail page
// where the inline-completion fast path makes the Download button ready in
// <100 ms.
// ---------------------------------------------------------------------------

async function exportCsv(): Promise<void> {
  await submitCsvFromActiveJob(store, router, toast, t)
}
</script>
