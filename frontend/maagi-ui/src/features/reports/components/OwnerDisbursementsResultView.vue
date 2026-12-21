<template>
  <div class="space-y-6" data-testid="owner-disbursements-result">
    <!-- Insights -->
    <div class="bg-gradient-to-br from-primary-50 to-white rounded-lg border border-primary-100 p-6" data-testid="insights-block">
      <h2 class="text-base font-semibold text-gray-900 mb-4">
        {{ t('reports.owner_disbursements.insights') }}
      </h2>
      <dl class="grid grid-cols-1 sm:grid-cols-3 gap-4 text-sm">
        <div>
          <dt class="text-gray-600">{{ t('reports.owner_disbursements.insight_avg_per_owner') }}</dt>
          <dd class="text-xl font-bold text-gray-900">{{ formatAmount(insights.avgPerOwner) }}</dd>
          <dd class="text-xs text-gray-500 mt-1">{{ t('reports.owner_disbursements.insight_avg_per_owner_hint') }}</dd>
        </div>
        <div>
          <dt class="text-gray-600">{{ t('reports.owner_disbursements.insight_top_owner') }}</dt>
          <dd class="text-base font-semibold text-gray-900 truncate" :title="insights.topOwnerName">
            {{ insights.topOwnerName || '—' }}
          </dd>
          <dd class="text-xs text-primary-700 mt-1">
            {{ insights.topOwnerAmount > 0 ? formatAmount(insights.topOwnerAmount) : '—' }}
          </dd>
        </div>
        <div>
          <dt class="text-gray-600">{{ t('reports.owner_disbursements.insight_total_properties') }}</dt>
          <dd class="text-xl font-bold text-gray-900">{{ insights.totalProperties }}</dd>
          <dd class="text-xs text-gray-500 mt-1">{{ t('reports.owner_disbursements.insight_total_properties_hint') }}</dd>
        </div>
      </dl>
    </div>

    <!-- Totals -->
    <div class="bg-white rounded-lg border p-6">
      <div class="flex items-start justify-between gap-4 flex-wrap mb-4">
        <h2 class="text-base font-semibold text-gray-900">
          {{ t('reports.owner_disbursements.agency_totals') }} — {{ result.currency }}
          <span class="text-sm font-normal text-gray-500">
            ({{ result.period.start_date }} – {{ result.period.end_date }})
          </span>
        </h2>
        <button
          type="button"
          class="inline-flex items-center gap-2 px-3 py-1.5 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50"
          :disabled="result.owners.length === 0"
          data-testid="export-csv-btn"
          @click="exportCsv"
        >
          <ArrowDownTrayIcon class="h-4 w-4" aria-hidden="true" />
          {{ t('reports.action.export_csv') }}
        </button>
      </div>
      <dl class="grid grid-cols-2 gap-4 text-sm" data-testid="totals-block">
        <div>
          <dt class="text-gray-600">{{ t('reports.owner_disbursements.owners') }}</dt>
          <dd class="text-xl font-bold text-gray-900">{{ result.totals.owner_count }}</dd>
        </div>
        <div>
          <dt class="text-gray-600">{{ t('reports.owner_disbursements.total_disbursed') }}</dt>
          <dd class="text-xl font-bold text-primary-700">{{ formatAmount(result.totals.total_disbursed) }}</dd>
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
          :placeholder="t('reports.owner_disbursements.search_placeholder')"
          data-testid="search-input"
        />
      </div>
      <span class="text-xs text-gray-500" data-testid="filter-count">
        {{ t('reports.owner_disbursements.matching_count', { count: filteredRows.length, total: result.owners.length }) }}
      </span>
    </div>

    <!-- Per-owner table -->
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
            <template v-for="owner in pageRows" :key="owner.owner_id">
              <tr class="hover:bg-gray-50 cursor-pointer" @click="toggleOwner(owner.owner_id)">
                <td class="px-4 py-3 font-medium text-gray-900">
                  <div class="flex items-center gap-2 max-w-xs">
                    <span class="text-xs text-gray-400 flex-shrink-0">{{ expandedOwners.has(owner.owner_id) ? '▾' : '▸' }}</span>
                    <span class="truncate" :title="titledName(owner.owner_name, owner.owner_salutation, t)">{{ titledName(owner.owner_name, owner.owner_salutation, t) }}</span>
                    <span class="ml-1 text-xs text-gray-400 flex-shrink-0">{{ owner.owner_code }}</span>
                  </div>
                </td>
                <td class="px-4 py-3 text-gray-600">{{ owner.property_count }}</td>
                <td class="px-4 py-3 text-right font-medium text-primary-700 whitespace-nowrap">{{ formatAmount(owner.total_disbursed) }}</td>
                <td class="px-4 py-3 text-center">
                  <div class="flex justify-center items-center gap-1">
                    <router-link
                      :to="{ name: 'owners-detail', params: { id: owner.owner_id } }"
                      class="inline-flex items-center justify-center h-8 w-8 rounded-md text-primary-600 hover:bg-primary-50 hover:text-primary-800 focus:outline-none focus:ring-2 focus:ring-primary-500"
                      :title="t('reports.owner_disbursements.link_profile')"
                      :aria-label="t('reports.owner_disbursements.link_profile')"
                      @click.stop
                    >
                      <UserIcon class="h-4 w-4" aria-hidden="true" />
                    </router-link>
                    <router-link
                      :to="{ name: 'owners-detail', params: { id: owner.owner_id }, hash: '#ledger' }"
                      class="inline-flex items-center justify-center h-8 w-8 rounded-md text-primary-600 hover:bg-primary-50 hover:text-primary-800 focus:outline-none focus:ring-2 focus:ring-primary-500"
                      :title="t('reports.owner_disbursements.link_ledger')"
                      :aria-label="t('reports.owner_disbursements.link_ledger')"
                      @click.stop
                    >
                      <BookOpenIcon class="h-4 w-4" aria-hidden="true" />
                    </router-link>
                    <router-link
                      :to="{ name: 'owners-detail', params: { id: owner.owner_id }, hash: '#advances' }"
                      class="inline-flex items-center justify-center h-8 w-8 rounded-md text-primary-600 hover:bg-primary-50 hover:text-primary-800 focus:outline-none focus:ring-2 focus:ring-primary-500"
                      :title="t('reports.owner_disbursements.link_advances')"
                      :aria-label="t('reports.owner_disbursements.link_advances')"
                      @click.stop
                    >
                      <BanknotesIcon class="h-4 w-4" aria-hidden="true" />
                    </router-link>
                  </div>
                </td>
              </tr>
              <!-- Expanded year breakdown -->
              <tr v-if="expandedOwners.has(owner.owner_id)" class="bg-gray-100">
                <td colspan="4" class="px-8 py-4">
                  <table class="w-full text-sm">
                    <thead>
                      <tr class="text-gray-700 border-b border-gray-300">
                        <th class="text-left py-2 pr-4 font-semibold">{{ t('reports.owner_disbursements.col_year') }}</th>
                        <th class="text-right py-2 pr-4 font-semibold">{{ t('reports.owner_disbursements.col_disbursed') }}</th>
                        <th class="text-right py-2 pr-4 font-semibold">{{ t('reports.owner_disbursements.col_advances') }}</th>
                        <th class="text-right py-2 font-semibold">{{ t('reports.owner_disbursements.col_ledger_debits') }}</th>
                      </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-200">
                      <tr v-for="row in owner.by_year" :key="row.year">
                        <td class="py-2 pr-4 font-semibold text-gray-900">{{ row.year }}</td>
                        <td class="py-2 pr-4 text-right font-semibold text-primary-700">{{ formatAmount(row.disbursed) }}</td>
                        <td class="py-2 pr-4 text-right text-gray-900">{{ row.advance_count }}</td>
                        <td class="py-2 text-right text-gray-900">{{ row.ledger_debit_count }}</td>
                      </tr>
                    </tbody>
                  </table>
                </td>
              </tr>
            </template>
            <tr v-if="filteredRows.length === 0">
              <td colspan="4" class="px-4 py-8 text-center text-sm text-gray-500">
                {{ t('reports.owner_disbursements.no_match') }}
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
import { titledName } from '@/utils/partyName'
import { useRouter } from 'vue-router'
import {
  UserIcon,
  BookOpenIcon,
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
import type { OwnerDisbursementsResult, OwnerRollupEntry } from '@/types/reports'

const { t } = useI18n()
const router = useRouter()
const store = useReportsStore()
const toast = useToast()
const props = defineProps<{ result: OwnerDisbursementsResult }>()

// ---------------------------------------------------------------------------
// Insights
// ---------------------------------------------------------------------------

const insights = computed(() => {
  // Defensive against transient null/undefined while the parent swaps
  // `activeResult` (e.g. during the CSV-export flow).
  const owners = props.result?.owners ?? []
  const totals = props.result?.totals ?? { total_disbursed: 0, owner_count: 0 }

  let topOwner: OwnerRollupEntry | null = null
  let totalProperties = 0
  for (const o of owners) {
    totalProperties += o.property_count || 0
    if (!topOwner || o.total_disbursed > topOwner.total_disbursed) {
      topOwner = o
    }
  }

  const avgPerOwner = totals.owner_count > 0 ? Math.round(totals.total_disbursed / totals.owner_count) : 0

  return {
    avgPerOwner,
    topOwnerName: topOwner ? titledName(topOwner.owner_name, topOwner.owner_salutation, t) : '',
    topOwnerAmount: topOwner?.total_disbursed ?? 0,
    totalProperties,
  }
})

// ---------------------------------------------------------------------------
// Search + sort + pagination
// ---------------------------------------------------------------------------

const searchQuery = ref('')
type SortKey = 'name' | 'properties' | 'disbursed'
const sortKey = ref<SortKey>('disbursed')
const sortDir = ref<'asc' | 'desc'>('desc')
const currentPage = ref(1)
const PAGE_SIZE = 25

const columns: Array<{ key: SortKey | 'links'; labelKey: string; align?: 'left' | 'right' | 'center'; sortable?: boolean }> = [
  { key: 'name', labelKey: 'reports.owner_disbursements.col_owner', align: 'left', sortable: true },
  { key: 'properties', labelKey: 'reports.owner_disbursements.col_properties', align: 'left', sortable: true },
  { key: 'disbursed', labelKey: 'reports.owner_disbursements.col_total_disbursed', align: 'right', sortable: true },
  { key: 'links', labelKey: 'reports.owner_disbursements.col_links', align: 'center', sortable: false },
]

function handleSort(key: SortKey) {
  if (sortKey.value === key) {
    sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortKey.value = key
    sortDir.value = key === 'name' ? 'asc' : 'desc'
  }
}

const filteredRows = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  const arr = props.result.owners.filter((o) => {
    if (!q) return true
    if (matchesSearch(o.owner_name, q)) return true
    return !!matchesSearch(o.owner_code, q)
  })
  const dir = sortDir.value === 'asc' ? 1 : -1
  return arr.slice().sort((a, b) => {
    let cmp = 0
    switch (sortKey.value) {
      case 'name':
        cmp = (a.owner_name || '').localeCompare(b.owner_name || '')
        break
      case 'properties':
        cmp = (a.property_count || 0) - (b.property_count || 0)
        break
      case 'disbursed':
        cmp = a.total_disbursed - b.total_disbursed
        break
    }
    return cmp * dir
  })
})

watch([searchQuery, sortKey, sortDir], () => { currentPage.value = 1 })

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
// Expand / format
// ---------------------------------------------------------------------------

const expandedOwners = ref<Set<string>>(new Set())
function toggleOwner(id: string) {
  if (expandedOwners.value.has(id)) {
    expandedOwners.value.delete(id)
  } else {
    expandedOwners.value.add(id)
  }
}

function formatAmount(amount: number): string {
  return formatMoney(amount, props.result.currency)
}

// ---------------------------------------------------------------------------
// CSV export — delegates to the backend (see useExportCsv.ts) so the on-screen
// JSON view and the downloaded CSV come from the same spec.
// ---------------------------------------------------------------------------

async function exportCsv(): Promise<void> {
  await submitCsvFromActiveJob(store, router, toast, t)
}
</script>
