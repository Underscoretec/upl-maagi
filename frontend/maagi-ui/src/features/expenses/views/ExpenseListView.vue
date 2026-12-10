<template>
  <div class="p-6">
    <!-- Page Header -->
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-2xl font-bold text-gray-900">{{ t('expenses.list.title') }}</h1>
          <p class="mt-1 text-sm text-gray-500">{{ t('expenses.list.subtitle') }}</p>
        </div>
        <router-link
          v-if="canCreate"
          :to="{ name: 'expenses-new' }"
          class="btn-primary flex items-center gap-2"
          data-testid="create-expense-btn"
        >
          <PlusIcon class="h-5 w-5" aria-hidden="true" />
          {{ t('expenses.actions.create') }}
        </router-link>
      </div>
    </div>

    <!-- Statistics Summary -->
    <div v-if="store.statistics" class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-gray-900">{{ store.totalExpenses }}</p>
        <p class="text-sm text-gray-500">{{ t('expenses.stats.total') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-amber-600">{{ store.statistics.pending_approval_count }}</p>
        <p class="text-sm text-gray-500">{{ t('expenses.stats.pendingApproval') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-blue-600">{{ formatMoney(store.statistics.pending_approval_amount) }}</p>
        <p class="text-sm text-gray-500">{{ t('expenses.stats.pendingAmount') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-gray-600">{{ store.totalByStatus['draft'] ?? 0 }}</p>
        <p class="text-sm text-gray-500">{{ t('expenses.stats.drafts') }}</p>
      </div>
    </div>

    <!-- Filters -->
    <div class="bg-white rounded-lg border p-4 mb-6">
      <ExpenseFilterBar />
      <div class="mt-2 text-right">
        <button
          type="button"
          class="text-sm text-primary-600 hover:text-primary-800 underline"
          @click="handleClearFilters"
        >
          {{ t('expenses.filter.clear') }}
        </button>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="store.isLoading" class="text-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">{{ t('common.loading') }}</p>
    </div>

    <!-- Error State -->
    <div v-else-if="store.error" class="text-center py-12 bg-white rounded-lg border">
      <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" />
      <p class="text-gray-600 mb-4">{{ translateError(store.errorCode, store.error) }}</p>
      <button @click="reload" class="btn-outline">
        {{ t('common.retry') }}
      </button>
    </div>

    <!-- Content -->
    <div v-else>
      <!-- Bulk Actions Toolbar -->
      <div
        v-if="selectedIds.length > 0"
        class="mb-4 p-4 bg-primary-50 border border-primary-200 rounded-lg flex items-center justify-between"
      >
        <div class="flex items-center gap-3">
          <span class="text-sm font-medium text-primary-700">
            {{ t('expenses.bulk.selected', { count: selectedIds.length }) }}
          </span>
          <button
            type="button"
            class="text-sm text-primary-600 hover:text-primary-800 underline"
            @click="clearSelection"
          >
            {{ t('common.clearSelection') }}
          </button>
        </div>
        <div class="flex items-center gap-2">
          <button
            type="button"
            class="px-3 py-1.5 text-sm rounded-md bg-red-600 text-white hover:bg-red-700 disabled:opacity-50"
            :disabled="store.isSaving"
            @click="bulkDeleteDrafts"
          >
            <span v-if="store.isSaving" class="animate-spin inline-block h-4 w-4 border-2 border-white border-t-transparent rounded-full mr-1"></span>
            {{ t('expenses.bulk.deleteDrafts') }}
          </button>
        </div>
      </div>

      <!-- Table View -->
      <div class="bg-white rounded-lg border overflow-hidden">
        <table class="min-w-full divide-y divide-gray-200" :aria-label="t('expenses.list.ariaLabel')">
          <thead class="bg-gray-50">
            <tr>
              <!-- Select-all checkbox -->
              <th class="w-10 px-4 py-3">
                <input
                  type="checkbox"
                  :checked="allDraftsSelected"
                  :indeterminate="someSelected"
                  class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                  :aria-label="t('common.selectAll')"
                  @change="toggleSelectAll"
                />
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('expenses.detail.description') }}
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('expenses.detail.category') }}
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('expenses.detail.bearer') }}
              </th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('expenses.detail.amount') }}
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('expenses.detail.incurredDate') }}
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('common.status') }}
              </th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('common.actionsTitle') }}
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <!-- Empty state inside table -->
            <tr v-if="store.expenses.length === 0">
              <td colspan="8">
                <div class="text-center py-16">
                  <ReceiptPercentIcon class="h-16 w-16 text-gray-300 mx-auto mb-4" aria-hidden="true" />
                  <h3 class="text-lg font-medium text-gray-900 mb-2">{{ t('expenses.list.empty') }}</h3>
                  <p class="text-gray-500 mb-6">{{ t('expenses.list.emptyHint') }}</p>
                  <router-link
                    v-if="canCreate"
                    :to="{ name: 'expenses-new' }"
                    class="btn-primary inline-flex items-center gap-2"
                  >
                    <PlusIcon class="h-5 w-5" aria-hidden="true" />
                    {{ t('expenses.list.createFirst') }}
                  </router-link>
                </div>
              </td>
            </tr>

            <!-- Expense rows -->
            <tr
              v-for="expense in store.expenses"
              :key="expense.id"
              class="hover:bg-gray-50 cursor-pointer transition-colors"
              @click="navigateToDetail(expense.id)"
            >
              <!-- Checkbox (drafts only) -->
              <td class="px-4 py-3" @click.stop>
                <input
                  v-if="expense.status === 'draft'"
                  type="checkbox"
                  :checked="selectedIds.includes(expense.id)"
                  class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                  :aria-label="t('expenses.bulk.selectOne', { description: expense.description })"
                  @change="toggleSelect(expense.id)"
                />
                <div v-else class="w-4" />
              </td>

              <!-- Description -->
              <td class="px-4 py-3">
                <div class="text-sm font-medium text-gray-900 truncate max-w-xs">
                  {{ expense.description }}
                </div>
                <div v-if="expense.vendor_name" class="text-xs text-gray-500 mt-0.5">
                  {{ expense.vendor_name }}
                </div>
                <div
                  v-if="expense.purpose || expense.funded_by || expense.channel"
                  class="mt-0.5 flex flex-wrap items-center gap-x-1.5 gap-y-0.5 text-xs text-gray-500"
                  data-testid="expense-payment-summary"
                >
                  <span v-if="expense.purpose">{{ t(`expenses.purpose.${expense.purpose}`) }}</span>
                  <span
                    v-if="expense.funded_by === 'agency_advance' || expense.funded_by === 'agency_loan'"
                    class="inline-flex items-center rounded bg-amber-50 px-1.5 py-0.5 font-medium text-amber-800"
                    data-testid="funded-by-badge"
                  >
                    {{ t(expense.funded_by === 'agency_loan' ? 'expenses.payment.loanBadge' : 'expenses.payment.advanceBadge') }}
                  </span>
                  <span v-else-if="expense.funded_by">&middot; {{ t(`expenses.fundedBy.${expense.funded_by}`) }}</span>
                  <span v-if="expense.channel">&middot; {{ channelLabel(expense.channel) }}</span>
                </div>
              </td>

              <!-- Category -->
              <td class="px-4 py-3 text-sm text-gray-600">
                <span class="block max-w-[10rem] truncate" :title="t(`expenses.category.${expense.category}`)">
                  {{ t(`expenses.category.${expense.category}`) }}
                </span>
              </td>

              <!-- Bearer -->
              <td class="px-4 py-3 text-sm text-gray-600 whitespace-nowrap">
                {{ t(`expenses.bearer.${expense.bearer_type}`) }}
              </td>

              <!-- Amount -->
              <td class="px-4 py-3 text-sm font-medium text-gray-900 text-right whitespace-nowrap">
                {{ formatMoney(expense.amount.amount_major ?? expense.amount.amount, expense.amount.currency) }}
              </td>

              <!-- Date -->
              <td class="px-4 py-3 text-sm text-gray-600 whitespace-nowrap">
                {{ formatDate(expense.incurred_date) }}
              </td>

              <!-- Status -->
              <td class="px-4 py-3 whitespace-nowrap">
                <ExpenseStatusBadge :status="expense.status" />
              </td>

              <!-- Actions -->
              <td class="px-4 py-3 text-right" @click.stop>
                <div class="flex items-center justify-end gap-2">
                  <button
                    type="button"
                    class="p-1.5 text-gray-400 hover:text-primary-600 rounded-md hover:bg-gray-100 transition-colors"
                    :title="t('common.view')"
                    :aria-label="t('common.view')"
                    @click="navigateToDetail(expense.id)"
                  >
                    <EyeIcon class="h-4 w-4" aria-hidden="true" />
                  </button>
                  <button
                    v-if="expense.status === 'draft'"
                    type="button"
                    class="p-1.5 text-gray-400 hover:text-red-600 rounded-md hover:bg-red-50 transition-colors"
                    :title="t('expenses.actions.delete')"
                    :aria-label="t('expenses.actions.delete')"
                    @click="deleteSingle(expense.id)"
                  >
                    <TrashIcon class="h-4 w-4" aria-hidden="true" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div
        v-if="store.expenses.length > 0 && store.totalPages > 1"
        class="mt-6 px-6 py-4 border-t border-gray-200 flex items-center justify-between bg-gray-50 rounded-b-lg"
      >
        <div class="flex items-center space-x-2">
          <span class="text-sm font-medium text-gray-700">
            {{ t('common.pageOf', { current: store.currentPage, total: store.totalPages }) }}
          </span>
        </div>

        <div class="flex items-center space-x-2">
          <button
            @click="goToPage(1)"
            :disabled="store.currentPage === 1"
            class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
          >
            {{ t('common.first') }}
          </button>
          <button
            @click="goToPage(store.currentPage - 1)"
            :disabled="store.currentPage === 1"
            class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
          >
            <ChevronLeftIcon class="h-4 w-4" aria-hidden="true" />
          </button>

          <!-- Page Numbers -->
          <div class="flex items-center space-x-1">
            <button
              v-for="page in visiblePages"
              :key="page"
              @click="goToPage(page)"
              :class="[
                'px-3 py-1.5 text-sm font-medium rounded-md transition-colors',
                page === store.currentPage
                  ? 'bg-primary-600 text-white shadow-sm'
                  : 'border border-gray-300 bg-white text-gray-700 shadow-sm hover:bg-gray-100'
              ]"
            >
              {{ page }}
            </button>
          </div>

          <button
            @click="goToPage(store.currentPage + 1)"
            :disabled="store.currentPage >= store.totalPages"
            class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
          >
            <ChevronRightIcon class="h-4 w-4" aria-hidden="true" />
          </button>
          <button
            @click="goToPage(store.totalPages)"
            :disabled="store.currentPage >= store.totalPages"
            class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
          >
            {{ t('common.last') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  PlusIcon,
  ExclamationTriangleIcon,
  ReceiptPercentIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  EyeIcon,
  TrashIcon,
} from '@heroicons/vue/24/outline'
import { useExpensesStore } from '../stores/expensesStore'
import { useExpenseFilters } from '../composables/useExpenseFilters'
import { useExpensePermissions } from '../composables/useExpensePermissions'
import ExpenseFilterBar from '../components/ExpenseFilterBar.vue'
import ExpenseStatusBadge from '../components/ExpenseStatusBadge.vue'
import { usePaymentMethodsStore } from '@/stores/paymentMethods'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'

const props = defineProps<{
  /** Pre-applied filter — used when embedded in owner / property tabs */
  preFilter?: Record<string, string>
}>()

const { t, te, locale } = useI18n()
const router = useRouter()
const store = useExpensesStore()
const paymentMethodsStore = usePaymentMethodsStore()
const channelOptions = computed(() => paymentMethodsStore.options(locale.value.startsWith('fr') ? 'fr' : 'en'))
function channelLabel(code: string): string {
  return channelOptions.value.find((m) => m.value === code)?.label ?? code
}
const { filters, clearFilters } = useExpenseFilters()
const { canCreate } = useExpensePermissions()

// ---------------------------------------------------------------------------
// Error translation
// ---------------------------------------------------------------------------

function translateError(code: string | null, fallback: string | null): string {
  if (code) {
    const key = `expenses.errors.${code}`
    if (te(key)) return t(key)
  }
  return fallback ?? t('expenses.errors.generic')
}

// ---------------------------------------------------------------------------
// Bulk selection — ref<string[]> so Vue tracks it properly
// ---------------------------------------------------------------------------

const selectedIds = ref<string[]>([])

/** Draft expense IDs visible on the current page. */
const visibleDraftIds = computed(() =>
  store.expenses
    .filter((e) => e.status === 'draft')
    .map((e) => e.id)
)

const allDraftsSelected = computed(
  () =>
    visibleDraftIds.value.length > 0 &&
    visibleDraftIds.value.every((id) => selectedIds.value.includes(id))
)

const someSelected = computed(
  () =>
    !allDraftsSelected.value &&
    visibleDraftIds.value.some((id) => selectedIds.value.includes(id))
)

function toggleSelect(id: string) {
  const idx = selectedIds.value.indexOf(id)
  if (idx === -1) {
    selectedIds.value = [...selectedIds.value, id]
  } else {
    selectedIds.value = selectedIds.value.filter((v) => v !== id)
  }
}

function toggleSelectAll() {
  if (allDraftsSelected.value) {
    // Deselect all visible drafts
    selectedIds.value = selectedIds.value.filter(
      (id) => !visibleDraftIds.value.includes(id)
    )
  } else {
    // Select all visible drafts (merge with any from other pages)
    const merged = new Set([...selectedIds.value, ...visibleDraftIds.value])
    selectedIds.value = [...merged]
  }
}

function clearSelection() {
  selectedIds.value = []
}

async function bulkDeleteDrafts() {
  const ids = [...selectedIds.value]
  for (const id of ids) {
    try {
      await store.remove(id)
    } catch {
      // individual failure — continue with rest
    }
  }
  clearSelection()
  await reload()
}

async function deleteSingle(id: string) {
  try {
    await store.remove(id)
    // Remove from selection if present
    selectedIds.value = selectedIds.value.filter((v) => v !== id)
  } catch {
    // error is captured in store
  }
}

// ---------------------------------------------------------------------------
// Navigation
// ---------------------------------------------------------------------------

function navigateToDetail(id: string) {
  router.push({ name: 'expenses-detail', params: { id } })
}

// ---------------------------------------------------------------------------
// Data loading
// ---------------------------------------------------------------------------

async function reload() {
  clearSelection()
  const mergedFilter = { ...filters.value, ...(props.preFilter ?? {}) }
  await store.fetchList(mergedFilter)
  // Fetch statistics for stat cards (non-blocking)
  store.fetchStatistics().catch(() => undefined)
}

onMounted(() => {
  paymentMethodsStore.load().catch(() => { /* optional; falls back to the raw code */ })
  reload()
})

watch(filters, reload, { deep: true })

// ---------------------------------------------------------------------------
// Pagination
// ---------------------------------------------------------------------------

const visiblePages = computed(() => {
  const pages: number[] = []
  const total = store.totalPages
  const current = store.currentPage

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

async function goToPage(page: number) {
  if (page >= 1 && page <= store.totalPages) {
    store.setPage(page)
    await store.fetchList(undefined, page)
  }
}

// ---------------------------------------------------------------------------
// Filters
// ---------------------------------------------------------------------------

function handleClearFilters() {
  clearFilters()
}

// ---------------------------------------------------------------------------
// Date formatting
// ---------------------------------------------------------------------------

function formatDate(iso: string | null | undefined): string {
  return formatCalendarDate(iso, { locale: locale.value })
}
</script>
