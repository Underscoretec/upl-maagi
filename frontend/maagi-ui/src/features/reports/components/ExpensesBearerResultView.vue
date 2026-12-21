<template>
  <div class="space-y-6" data-testid="expenses-bearer-result">
    <!-- Insights -->
    <div class="bg-gradient-to-br from-primary-50 to-white rounded-lg border border-primary-100 p-6" data-testid="insights-block">
      <h2 class="text-base font-semibold text-gray-900 mb-4">
        {{ t('reports.expenses_by_bearer.insights') }}
      </h2>
      <dl class="grid grid-cols-1 sm:grid-cols-3 gap-4 text-sm">
        <div>
          <dt class="text-gray-600">{{ t('reports.expenses_by_bearer.insight_top_bearer') }}</dt>
          <dd class="text-base font-semibold text-gray-900 truncate" :title="insights.topBearerName">
            {{ insights.topBearerName || '—' }}
          </dd>
          <dd class="text-xs text-primary-700 mt-1">
            {{ insights.topBearerAmount > 0 ? formatAmount(insights.topBearerAmount) : '—' }}
          </dd>
        </div>
        <div>
          <dt class="text-gray-600">{{ t('reports.expenses_by_bearer.insight_top_category') }}</dt>
          <dd class="text-base font-semibold text-gray-900 truncate" :title="insights.topCategoryLabel">
            {{ insights.topCategoryLabel || '—' }}
          </dd>
          <dd class="text-xs text-primary-700 mt-1">
            {{ insights.topCategoryAmount > 0 ? formatAmount(insights.topCategoryAmount) : '—' }}
          </dd>
        </div>
        <div>
          <dt class="text-gray-600">{{ t('reports.expenses_by_bearer.insight_distinct_categories') }}</dt>
          <dd class="text-xl font-bold text-gray-900">{{ insights.distinctCategories }}</dd>
          <dd class="text-xs text-gray-500 mt-1">{{ t('reports.expenses_by_bearer.insight_distinct_categories_hint') }}</dd>
        </div>
      </dl>
    </div>

    <!-- Totals -->
    <div class="bg-white rounded-lg border p-6">
      <div class="flex items-start justify-between gap-4 flex-wrap mb-4">
        <h2 class="text-base font-semibold text-gray-900">
          {{ t('reports.expenses_by_bearer.agency_totals') }} — {{ result.currency }}
          <span class="text-sm font-normal text-gray-500">
            ({{ result.period.start_date }} – {{ result.period.end_date }})
          </span>
        </h2>
        <button
          type="button"
          class="inline-flex items-center gap-2 px-3 py-1.5 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50"
          :disabled="result.bearers.length === 0"
          data-testid="export-csv-btn"
          @click="exportCsv"
        >
          <ArrowDownTrayIcon class="h-4 w-4" aria-hidden="true" />
          {{ t('reports.action.export_csv') }}
        </button>
      </div>
      <dl class="grid grid-cols-2 sm:grid-cols-4 gap-4 text-sm" data-testid="totals-block">
        <div>
          <dt class="text-gray-600">{{ t('reports.expenses_by_bearer.total_expenses') }}</dt>
          <dd class="text-xl font-bold text-gray-900">{{ formatAmount(result.totals.total_expenses) }}</dd>
        </div>
        <div v-for="(bt, key) in result.totals.by_bearer_type" :key="key">
          <dt class="text-gray-600">{{ resolveBearerTypeLabel(String(key)) }}</dt>
          <dd class="text-xl font-bold text-primary-700">{{ formatAmount(bt.amount) }}</dd>
          <dd class="text-xs text-gray-500">
            {{ t('reports.expenses_by_bearer.entries_count', { count: bt.count }) }}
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
          :placeholder="t('reports.expenses_by_bearer.search_placeholder')"
          data-testid="search-input"
        />
      </div>
      <select
        v-model="bearerTypeFilter"
        class="text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
        data-testid="filter-bearer-type"
      >
        <option value="">{{ t('reports.expenses_by_bearer.filter_all_types') }}</option>
        <option v-for="bt in availableBearerTypes" :key="bt" :value="bt">
          {{ resolveBearerTypeLabel(bt) }}
        </option>
      </select>
      <span class="text-xs text-gray-500" data-testid="filter-count">
        {{ t('reports.expenses_by_bearer.matching_count', { count: filteredRows.length, total: result.bearers.length }) }}
      </span>
    </div>

    <!-- Per-bearer table -->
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
            <template v-for="bearer in pageRows" :key="`${bearer.bearer_type}-${bearer.bearer_id}`">
              <tr
                class="hover:bg-gray-50 cursor-pointer"
                @click="toggleBearer(`${bearer.bearer_type}-${bearer.bearer_id}`)"
              >
                <td class="px-4 py-3 font-medium text-gray-900">
                  <div class="flex items-center gap-2 max-w-xs">
                    <span class="text-xs text-gray-400 flex-shrink-0">
                      {{ expandedBearers.has(`${bearer.bearer_type}-${bearer.bearer_id}`) ? '▾' : '▸' }}
                    </span>
                    <span class="truncate" :title="bearer.bearer_name">{{ bearer.bearer_name || '—' }}</span>
                  </div>
                </td>
                <td class="px-4 py-3">
                  <span
                    class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-medium"
                    :class="bearerTypeBadgeClass(bearer.bearer_type)"
                  >
                    {{ resolveBearerTypeLabel(bearer.bearer_type) }}
                  </span>
                </td>
                <td class="px-4 py-3 text-right font-medium text-primary-700 whitespace-nowrap">
                  {{ formatAmount(bearer.total) }}
                </td>
                <td class="px-4 py-3 text-center">
                  <div class="flex justify-center items-center gap-1">
                    <router-link
                      v-if="bearerProfileRoute(bearer)"
                      :to="bearerProfileRoute(bearer)!"
                      class="inline-flex items-center justify-center h-8 w-8 rounded-md text-primary-600 hover:bg-primary-50 hover:text-primary-800 focus:outline-none focus:ring-2 focus:ring-primary-500"
                      :title="t('reports.expenses_by_bearer.link_profile')"
                      :aria-label="t('reports.expenses_by_bearer.link_profile')"
                      @click.stop
                    >
                      <UserIcon class="h-4 w-4" aria-hidden="true" />
                    </router-link>
                    <span
                      v-else
                      class="inline-flex items-center justify-center h-8 w-8 rounded-md text-gray-300"
                      :title="t('reports.expenses_by_bearer.link_unavailable')"
                    >
                      <UserIcon class="h-4 w-4" aria-hidden="true" />
                    </span>
                  </div>
                </td>
              </tr>
              <!-- Expanded breakdown — by year then by category -->
              <tr
                v-if="expandedBearers.has(`${bearer.bearer_type}-${bearer.bearer_id}`)"
                class="bg-gray-100"
              >
                <td colspan="4" class="px-8 py-4">
                  <table class="w-full text-sm">
                    <thead>
                      <tr class="text-gray-700 border-b border-gray-300">
                        <th class="text-left py-2 pr-4 font-semibold">{{ t('reports.expenses_by_bearer.col_year') }}</th>
                        <th class="text-left py-2 pr-4 font-semibold">{{ t('reports.expenses_by_bearer.col_category') }}</th>
                        <th class="text-right py-2 font-semibold">{{ t('reports.expenses_by_bearer.col_amount') }}</th>
                      </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-200">
                      <tr v-for="(row, idx) in bearer.by_year_and_category" :key="idx">
                        <td class="py-2 pr-4 font-semibold text-gray-900">{{ row.year }}</td>
                        <td class="py-2 pr-4 text-gray-900">{{ resolveCategoryLabel(row.category) }}</td>
                        <td class="py-2 text-right font-semibold text-primary-700">{{ formatAmount(row.amount) }}</td>
                      </tr>
                    </tbody>
                  </table>
                </td>
              </tr>
            </template>
            <tr v-if="filteredRows.length === 0">
              <td colspan="4" class="px-4 py-8 text-center text-sm text-gray-500">
                {{ t('reports.expenses_by_bearer.no_match') }}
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
          <button type="button" class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors" :disabled="currentPage === 1" @click="goToPage(1)">{{ t('common.first') }}</button>
          <button type="button" class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors" :disabled="currentPage === 1" :aria-label="t('common.previous')" @click="goToPage(currentPage - 1)">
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
            >{{ page }}</button>
          </div>
          <button type="button" class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors" :disabled="currentPage >= totalPages" :aria-label="t('common.next')" @click="goToPage(currentPage + 1)">
            <ChevronRightIcon class="h-4 w-4" />
          </button>
          <button type="button" class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors" :disabled="currentPage >= totalPages" @click="goToPage(totalPages)">{{ t('common.last') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter, type RouteLocationRaw } from 'vue-router'
import {
  UserIcon,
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
import type { ExpensesByBearerResult, BearerRollupEntry } from '@/types/reports'

const { t, te } = useI18n()
const router = useRouter()
const store = useReportsStore()
const toast = useToast()
const props = defineProps<{ result: ExpensesByBearerResult }>()

// ---------------------------------------------------------------------------
// Insights
// ---------------------------------------------------------------------------

const insights = computed(() => {
  // Defensive against transient null/undefined while the parent swaps
  // `activeResult` (e.g. during the CSV-export flow).
  const bearers = props.result?.bearers ?? []

  let topBearer: BearerRollupEntry | null = null
  for (const b of bearers) {
    if (!topBearer || b.total > topBearer.total) topBearer = b
  }

  const categoryTotals = new Map<string, number>()
  for (const b of bearers) {
    for (const yc of b.by_year_and_category ?? []) {
      categoryTotals.set(yc.category, (categoryTotals.get(yc.category) ?? 0) + yc.amount)
    }
  }
  let topCategory: string | null = null
  let topCategoryAmount = 0
  for (const [cat, amt] of categoryTotals) {
    if (amt > topCategoryAmount) {
      topCategoryAmount = amt
      topCategory = cat
    }
  }

  return {
    topBearerName: topBearer?.bearer_name ?? '',
    topBearerAmount: topBearer?.total ?? 0,
    topCategoryLabel: topCategory ? resolveCategoryLabel(topCategory) : '',
    topCategoryAmount,
    distinctCategories: categoryTotals.size,
  }
})

// ---------------------------------------------------------------------------
// Search + filter + sort + pagination
// ---------------------------------------------------------------------------

const searchQuery = ref('')
const bearerTypeFilter = ref('')
type SortKey = 'name' | 'type' | 'total'
const sortKey = ref<SortKey>('total')
const sortDir = ref<'asc' | 'desc'>('desc')
const currentPage = ref(1)
const PAGE_SIZE = 25

const columns: Array<{ key: SortKey | 'links'; labelKey: string; align?: 'left' | 'right' | 'center'; sortable?: boolean }> = [
  { key: 'name', labelKey: 'reports.expenses_by_bearer.col_bearer', align: 'left', sortable: true },
  { key: 'type', labelKey: 'reports.expenses_by_bearer.col_type', align: 'left', sortable: true },
  { key: 'total', labelKey: 'reports.expenses_by_bearer.col_total', align: 'right', sortable: true },
  { key: 'links', labelKey: 'reports.expenses_by_bearer.col_links', align: 'center', sortable: false },
]

function handleSort(key: SortKey) {
  if (sortKey.value === key) {
    sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortKey.value = key
    sortDir.value = key === 'total' ? 'desc' : 'asc'
  }
}

const availableBearerTypes = computed(() => {
  const set = new Set<string>()
  for (const b of props.result.bearers) set.add(b.bearer_type)
  return Array.from(set).sort()
})

const filteredRows = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  const arr = props.result.bearers.filter((b) => {
    if (bearerTypeFilter.value && b.bearer_type !== bearerTypeFilter.value) return false
    if (!q) return true
    if (matchesSearch(b.bearer_name, q)) return true
    return matchesSearch(b.bearer_type, q)
  })
  const dir = sortDir.value === 'asc' ? 1 : -1
  return arr.slice().sort((a, b) => {
    let cmp = 0
    switch (sortKey.value) {
      case 'name':
        cmp = (a.bearer_name || '').localeCompare(b.bearer_name || '')
        break
      case 'type':
        cmp = (a.bearer_type || '').localeCompare(b.bearer_type || '')
        break
      case 'total':
        cmp = a.total - b.total
        break
    }
    return cmp * dir
  })
})

watch([searchQuery, bearerTypeFilter, sortKey, sortDir], () => { currentPage.value = 1 })

const totalPages = computed(() => Math.max(1, Math.ceil(filteredRows.value.length / PAGE_SIZE)))
const paginationStart = computed(() => filteredRows.value.length === 0 ? 0 : (currentPage.value - 1) * PAGE_SIZE + 1)
const paginationEnd = computed(() => Math.min(currentPage.value * PAGE_SIZE, filteredRows.value.length))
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
// Expand / format / route helpers
// ---------------------------------------------------------------------------

const expandedBearers = ref<Set<string>>(new Set())
function toggleBearer(key: string) {
  if (expandedBearers.value.has(key)) {
    expandedBearers.value.delete(key)
  } else {
    expandedBearers.value.add(key)
  }
}

function formatAmount(amount: number): string {
  return formatMoney(amount, props.result.currency)
}

function resolveBearerTypeLabel(type: string): string {
  const key = `reports.submit.bearer_type.${type}`
  return te(key) ? t(key) : type
}

function resolveCategoryLabel(category: string): string {
  if (!category) return '—'
  const key = `reports.submit.category.${category}`
  return te(key) ? t(key) : category
}

function bearerTypeBadgeClass(type: string): string {
  const map: Record<string, string> = {
    owner: 'bg-blue-100 text-blue-700',
    renter: 'bg-purple-100 text-purple-700',
    agency: 'bg-amber-100 text-amber-700',
    passthrough: 'bg-slate-100 text-slate-700',
  }
  return map[type] ?? 'bg-gray-100 text-gray-700'
}

// Bearer profile routes are only meaningful for owner / renter — agency &
// passthrough bearers don't have a per-entity detail page in the agency UI.
function bearerProfileRoute(bearer: BearerRollupEntry): RouteLocationRaw | null {
  if (!bearer.bearer_id) return null
  if (bearer.bearer_type === 'owner') {
    return { name: 'owners-detail', params: { id: bearer.bearer_id } }
  }
  if (bearer.bearer_type === 'renter') {
    return { name: 'renters-detail', params: { id: bearer.bearer_id } }
  }
  return null
}

// ---------------------------------------------------------------------------
// CSV export — delegates to the backend (see useExportCsv.ts) so the on-screen
// JSON view and the downloaded CSV come from the same spec.
// ---------------------------------------------------------------------------

async function exportCsv(): Promise<void> {
  await submitCsvFromActiveJob(store, router, toast, t)
}
</script>
