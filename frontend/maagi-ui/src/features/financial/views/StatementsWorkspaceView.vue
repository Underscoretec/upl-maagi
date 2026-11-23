<!--
  StatementsWorkspaceView — the unified Statements workspace (step 3 of
  docs/proposals/agency/renter-statements-and-document-culture.md §6):
  a single list over owner payout statements + renter account statements
  (GET /api/v1/statements), with a party-type filter and deep links into the
  existing per-party detail views.
-->
<template>
  <PermissionGuard requires-permission="agency_financials:view" show-fallback>
    <div class="min-h-screen bg-gray-50">
      <div class="container mx-auto px-4 py-8">
        <!-- Header -->
        <div class="mb-8">
          <h1 class="text-3xl font-bold text-gray-900">{{ t('statements.workspace.title') }}</h1>
          <p class="mt-2 text-gray-600">{{ t('statements.workspace.subtitle') }}</p>
        </div>

        <!-- Party-type filter -->
        <div class="mb-6 border-b border-gray-200">
          <nav class="-mb-px flex gap-6" aria-label="Tabs">
            <button
              v-for="tab in partyTabs"
              :key="tab.value"
              type="button"
              role="tab"
              :aria-selected="activeTab === tab.value"
              class="whitespace-nowrap border-b-2 px-1 py-3 text-sm font-medium"
              :class="
                activeTab === tab.value
                  ? 'border-primary-600 text-primary-600'
                  : 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-700'
              "
              @click="setTab(tab.value)"
            >
              {{ tab.label }}
            </button>
          </nav>
        </div>

        <!-- Search — always rendered (outside the loading/empty chain) so it never
             unmounts and loses focus while results refetch. -->
        <div class="mb-4 flex flex-wrap items-center gap-3">
          <div class="relative max-w-xs flex-1">
            <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" />
            <input
              v-model="searchInput"
              type="search"
              class="w-full rounded-md border border-gray-300 py-2 pl-9 pr-8 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
              :placeholder="t('statements.workspace.search.placeholder')"
            />
            <button
              v-if="searchInput"
              type="button"
              class="absolute right-2 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600"
              :title="t('statements.workspace.search.clear')"
              :aria-label="t('statements.workspace.search.clear')"
              @click="searchInput = ''"
            >
              <XMarkIcon class="h-4 w-4" />
            </button>
          </div>
        </div>

        <!-- Loading -->
        <div v-if="loading" class="flex items-center justify-center py-12">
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

        <!-- Empty -->
        <div v-else-if="statements.length === 0 && !searchQuery" class="card p-6">
          <div class="py-12 text-center">
            <DocumentChartBarIcon class="mx-auto h-12 w-12 text-gray-400" />
            <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('statements.workspace.empty') }}</h3>
            <p class="mt-2 text-gray-500">{{ t('statements.workspace.emptyHint') }}</p>
          </div>
        </div>

        <!-- Search matched no rows in the full (server-side) result set -->
        <div v-else-if="statements.length === 0 && searchQuery" class="card p-6">
          <div class="py-12 text-center">
            <DocumentChartBarIcon class="mx-auto h-12 w-12 text-gray-400" />
            <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('statements.workspace.noMatches') }}</h3>
          </div>
        </div>

        <!-- Table -->
        <div v-else-if="statements.length > 0" class="card overflow-hidden">
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200">
              <thead class="bg-gray-50">
                <tr>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                    {{ t('statements.workspace.table.party') }}
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                    {{ t('statements.workspace.table.number') }}
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">
                    {{ t('statements.workspace.table.period') }}
                  </th>
                  <th scope="col" class="px-6 py-3 text-right text-xs font-medium uppercase tracking-wider text-gray-500">
                    {{ t('statements.workspace.table.amountDue') }}
                  </th>
                  <th scope="col" class="px-6 py-3 text-right text-xs font-medium uppercase tracking-wider text-gray-500">
                    {{ t('common.actionsTitle') }}
                  </th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-200 bg-white">
                <tr v-for="statement in statements" :key="`${statement.party_type}-${statement.id}`" class="hover:bg-gray-50">
                  <td class="whitespace-nowrap px-6 py-4">
                    <div class="text-sm font-medium text-gray-900">{{ statement.party_name || '-' }}</div>
                    <!-- The renter/owner code, never the generic party-type label (owners may not have one yet). -->
                    <div v-if="statement.party_code" class="text-xs text-gray-500">{{ statement.party_code }}</div>
                  </td>
                  <td class="whitespace-nowrap px-6 py-4 text-sm text-gray-900">
                    {{ statement.statement_number || '—' }}
                  </td>
                  <td class="whitespace-nowrap px-6 py-4 text-sm text-gray-900">{{ formatPeriod(statement) }}</td>
                  <td class="whitespace-nowrap px-6 py-4 text-right text-sm font-semibold text-gray-900">
                    {{ formatMoney(fromMinorUnits(statement.amount_due, statement.currency), statement.currency) }}
                  </td>
                  <td class="whitespace-nowrap px-6 py-4 text-right text-sm font-medium">
                    <router-link :to="detailRoute(statement)" class="text-primary-600 hover:text-primary-900" :title="t('common.viewDetails')">
                      <EyeIcon class="inline h-5 w-5" />
                    </router-link>
                  </td>
                </tr>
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
import { ExclamationTriangleIcon, DocumentChartBarIcon, EyeIcon, MagnifyingGlassIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import PermissionGuard from '@/components/adaptive/PermissionGuard.vue'
import { statementsService } from '@/services/statementsService'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { debounce } from '@/utils/debounce'
import type { Statement, StatementPartyType } from '@/types/statements'

const { t } = useI18n()
const route = useRoute()

type TabValue = 'all' | StatementPartyType

const activeTab = ref<TabValue>('all')
const statements = ref<Statement[]>([])
const totalCount = ref(0)
const loading = ref(false)
const error = ref('')

// Pagination — offset/limit at the service call, page-based in the UI
// (mirrors LeaseListView's pagination model/UX).
const pageSize = 25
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

// Server-side search (GET /api/v1/statements?search=) — the full result set
// is filtered server-side, so `total_count` reflects the filtered total.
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

const partyTabs = computed(() => [
  { value: 'all' as TabValue, label: t('statements.workspace.tabs.all') },
  { value: 'owner' as TabValue, label: t('statements.workspace.tabs.owners') },
  { value: 'renter' as TabValue, label: t('statements.workspace.tabs.renters') },
])

function formatPeriod(statement: Statement): string {
  if (statement.period_start && statement.period_end) {
    return `${formatCalendarDate(statement.period_start)} - ${formatCalendarDate(statement.period_end)}`
  }
  if (statement.period_start) {
    return formatCalendarDate(statement.period_start)
  }
  return '-'
}

function detailRoute(statement: Statement) {
  if (statement.party_type === 'owner') {
    return { name: 'owner-statement-detail', params: { ownerId: statement.party_id, statementId: statement.id } }
  }
  // Renter rows: `id` is the lease ID (see RenterStatementSource.buildStatement
  // on the backend) — forwarded as ?lease_id= so the ledger scopes to the
  // same lease the workspace row summarized.
  return { name: 'renter-account-statement-detail', params: { id: statement.party_id }, query: { lease_id: statement.id } }
}

function setTab(tab: TabValue) {
  activeTab.value = tab
  page.value = 1
  load()
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const result = await statementsService.list({
      party_type: activeTab.value === 'all' ? undefined : activeTab.value,
      search: searchQuery.value.trim() || undefined,
      limit: pageSize,
      offset: (page.value - 1) * pageSize,
    })
    statements.value = result.statements
    totalCount.value = result.total_count
  } catch (err: unknown) {
    const axiosErr = err as { response?: { data?: { message?: string } }; message?: string }
    error.value = axiosErr?.response?.data?.message || axiosErr?.message || t('statements.workspace.loadFailed')
    statements.value = []
    totalCount.value = 0
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  // Deep-linked party tab (e.g. from the Control Center cockpit's Tenant
  // Statements panel — ?tab=owner, ?tab=renter).
  const initialTab = typeof route.query.tab === 'string' ? route.query.tab : null
  if (initialTab === 'owner' || initialTab === 'renter') {
    activeTab.value = initialTab
  }
  load()
})
</script>
