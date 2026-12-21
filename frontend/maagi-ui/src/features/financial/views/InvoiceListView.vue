<template>
  <div class="p-6">
    <!-- Page Header -->
    <div class="mb-6">
      <h1 class="text-2xl font-bold text-gray-900">{{ isInvoiceFirst ? t('invoices.list.title') : t('invoices.list.titleNotice') }}</h1>
      <p class="mt-1 text-sm text-gray-500">{{ isInvoiceFirst ? t('invoices.list.subtitle') : t('invoices.list.subtitleNotice') }}</p>
    </div>

    <!-- Filters -->
    <div class="bg-white rounded-lg border p-4 mb-6">
      <div class="grid grid-cols-1 gap-4 md:grid-cols-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('invoices.filter.status') }}</label>
          <select
            v-model="filters.status"
            class="w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
            @change="onFilterChange"
          >
            <option value="">{{ t('invoices.filter.allStatuses') }}</option>
            <option v-for="s in statuses" :key="s" :value="s">{{ t(`invoices.status.${s}`) }}</option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('invoices.filter.dateFrom') }}</label>
          <input
            v-model="filters.fromDate"
            type="date"
            class="w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
            @change="onFilterChange"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('invoices.filter.dateTo') }}</label>
          <input
            v-model="filters.toDate"
            type="date"
            class="w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
            @change="onFilterChange"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('invoices.filter.search') }}</label>
          <input
            v-model="searchInput"
            type="text"
            :placeholder="t('invoices.filter.searchPlaceholder')"
            class="w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
            @keyup.enter="onSearch"
            @blur="onSearch"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('invoices.filter.clientId') }}</label>
          <input
            v-model="clientIdInput"
            type="text"
            :placeholder="t('invoices.filter.clientIdPlaceholder')"
            class="w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
            @keyup.enter="onClientIdSearch"
            @blur="onClientIdSearch"
          />
        </div>
      </div>
      <div class="mt-3 text-right">
        <button
          type="button"
          class="text-sm text-primary-600 hover:text-primary-800 underline"
          @click="handleClearFilters"
        >
          {{ t('invoices.filter.clear') }}
        </button>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="text-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">{{ t('common.loading') }}</p>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="text-center py-12 bg-white rounded-lg border">
      <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" />
      <p class="text-gray-600 mb-4">{{ error }}</p>
      <button class="btn-outline" @click="loadInvoices">{{ t('common.retry') }}</button>
    </div>

    <!-- Content -->
    <div v-else>
      <div class="bg-white rounded-lg border overflow-hidden overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200" :aria-label="t('invoices.list.ariaLabel')">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('invoices.table.number') }}
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('invoices.table.client') }}
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('invoices.table.issueDate') }}
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('invoices.table.dueDate') }}
              </th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('invoices.table.total') }}
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('invoices.table.status') }}
              </th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('common.actionsTitle') }}
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-if="invoices.length === 0">
              <td colspan="7">
                <div class="text-center py-16">
                  <DocumentTextIcon class="h-16 w-16 text-gray-300 mx-auto mb-4" aria-hidden="true" />
                  <h3 class="text-lg font-medium text-gray-900 mb-2">{{ t('invoices.list.empty') }}</h3>
                  <p class="text-gray-500">{{ t('invoices.list.emptyHint') }}</p>
                </div>
              </td>
            </tr>

            <tr
              v-for="invoice in invoices"
              :key="invoice.id"
              class="hover:bg-gray-50 cursor-pointer transition-colors"
              @click="navigateToDetail(invoice.id)"
            >
              <td class="px-4 py-3 text-sm font-medium text-gray-900 whitespace-nowrap">
                {{ invoice.invoice_number }}
              </td>
              <td class="px-4 py-3 text-sm text-gray-700">
                <div class="truncate max-w-xs">{{ titledName(invoice.client_name, invoice.client_salutation, t) }}</div>
                <div v-if="invoice.client_email" class="text-xs text-gray-500 truncate max-w-xs">{{ invoice.client_email }}</div>
              </td>
              <td class="px-4 py-3 text-sm text-gray-600 whitespace-nowrap">{{ formatDate(invoice.issue_date) }}</td>
              <td class="px-4 py-3 text-sm text-gray-600 whitespace-nowrap">{{ formatDate(invoice.due_date) }}</td>
              <td class="px-4 py-3 text-sm font-medium text-gray-900 text-right whitespace-nowrap">
                {{ formatInvoiceAmount(invoice.total_amount, invoice.currency) }}
              </td>
              <td class="px-4 py-3 whitespace-nowrap">
                <InvoiceStatusBadge :status="invoice.status" />
              </td>
              <td class="px-4 py-3 text-right" @click.stop>
                <button
                  type="button"
                  class="p-1.5 text-gray-400 hover:text-primary-600 rounded-md hover:bg-gray-100 transition-colors"
                  :title="t('invoices.actions.view')"
                  :aria-label="t('invoices.actions.view')"
                  @click="navigateToDetail(invoice.id)"
                >
                  <EyeIcon class="h-4 w-4" aria-hidden="true" />
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div
        v-if="invoices.length > 0 && totalPages > 1"
        class="mt-6 px-6 py-4 border-t border-gray-200 flex flex-col gap-3 sm:flex-row items-center justify-between bg-gray-50 rounded-b-lg"
      >
        <span class="text-sm font-medium text-gray-700">
          {{ t('common.pageOf', { current: currentPage, total: totalPages }) }}
        </span>

        <div class="flex items-center space-x-2">
          <button
            :disabled="currentPage === 1"
            class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            @click="goToPage(1)"
          >
            {{ t('common.first') }}
          </button>
          <button
            :disabled="currentPage === 1"
            class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            @click="goToPage(currentPage - 1)"
          >
            <ChevronLeftIcon class="h-4 w-4" aria-hidden="true" />
          </button>
          <button
            :disabled="currentPage >= totalPages"
            class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            @click="goToPage(currentPage + 1)"
          >
            <ChevronRightIcon class="h-4 w-4" aria-hidden="true" />
          </button>
          <button
            :disabled="currentPage >= totalPages"
            class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            @click="goToPage(totalPages)"
          >
            {{ t('common.last') }}
          </button>
        </div>

        <div class="flex items-center gap-2">
          <label class="text-sm text-gray-600">{{ t('invoices.filter.pageSize') }}</label>
          <select
            v-model.number="pageSize"
            class="rounded-md border-gray-300 py-1 pl-2 pr-8 text-sm focus:border-primary-500 focus:ring-primary-500"
            @change="onPageSizeChange"
          >
            <option v-for="n in [10, 20, 50]" :key="n" :value="n">{{ n }}</option>
          </select>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, onBeforeUnmount, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { useRouter, useRoute } from 'vue-router'
import {
  ExclamationTriangleIcon,
  DocumentTextIcon,
  EyeIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
} from '@heroicons/vue/24/outline'
import { financialApi, type InvoiceDTO } from '@/services/financialApi'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import InvoiceStatusBadge from '../components/InvoiceStatusBadge.vue'
import { useBillingDocumentCulture } from '@/composables/useBillingDocumentCulture'

const { t, locale } = useI18n()
// The invoice register presents as "Rent Notices" or "Invoices" per the tenant's
// renter document culture (notice-first vs invoice-first).
const { isInvoiceFirst } = useBillingDocumentCulture()
const router = useRouter()
const route = useRoute()

const statuses = ['draft', 'sent', 'viewed', 'partial', 'paid', 'overdue', 'cancelled', 'refunded', 'disputed']

const invoices = ref<InvoiceDTO[]>([])
const isLoading = ref(false)
const error = ref('')

const currentPage = ref(1)
const pageSize = ref(20)
const totalPages = ref(0)

const filters = reactive({
  status: '',
  fromDate: '',
  toDate: '',
})
const clientIdInput = ref('')
const clientIdFilter = ref('')
const searchInput = ref('')
const searchFilter = ref('')

function formatDate(iso: string | null | undefined): string {
  return formatCalendarDate(iso, { locale: locale.value })
}

function formatInvoiceAmount(amountMinor: number, currency: string): string {
  return formatMoney(fromMinorUnits(amountMinor, currency), currency)
}

// Restore filter/search/page state from the URL so navigating into an invoice
// detail and back (or a refresh) keeps the list where it was.
function initFromQuery() {
  const q = route.query
  filters.status = (q.status as string) || ''
  filters.fromDate = (q.from as string) || ''
  filters.toDate = (q.to as string) || ''
  clientIdInput.value = (q.clientId as string) || ''
  clientIdFilter.value = clientIdInput.value
  searchInput.value = (q.q as string) || ''
  searchFilter.value = searchInput.value
  const p = parseInt((q.page as string) || '1', 10)
  currentPage.value = Number.isFinite(p) && p > 0 ? p : 1
}

// Mirror the active filters into the URL query (replace, so it doesn't stack
// history entries). Back from a detail view then re-reads these.
function syncQuery() {
  const query: Record<string, string> = {}
  if (filters.status) query.status = filters.status
  if (filters.fromDate) query.from = filters.fromDate
  if (filters.toDate) query.to = filters.toDate
  if (clientIdFilter.value) query.clientId = clientIdFilter.value
  if (searchFilter.value) query.q = searchFilter.value
  if (currentPage.value > 1) query.page = String(currentPage.value)
  router.replace({ query }).catch(() => {})
}

async function loadInvoices() {
  syncQuery()
  isLoading.value = true
  error.value = ''
  try {
    const page = await financialApi.getInvoices({
      status: filters.status || undefined,
      fromDate: filters.fromDate || undefined,
      toDate: filters.toDate || undefined,
      clientId: clientIdFilter.value || undefined,
      q: searchFilter.value || undefined,
      page: currentPage.value,
      pageSize: pageSize.value,
    })
    invoices.value = page.items
    totalPages.value = page.totalPages
    currentPage.value = page.page
  } catch (err: any) {
    console.error('Failed to load invoices', err)
    error.value = err?.message || t('invoices.errors.loadFailed')
    invoices.value = []
    totalPages.value = 0
  } finally {
    isLoading.value = false
  }
}

function onFilterChange() {
  currentPage.value = 1
  loadInvoices()
}

function onClientIdSearch() {
  const value = clientIdInput.value.trim()
  if (value === clientIdFilter.value) return
  clientIdFilter.value = value
  currentPage.value = 1
  loadInvoices()
}

function onSearch() {
  const value = searchInput.value.trim()
  if (value === searchFilter.value) return
  searchFilter.value = value
  currentPage.value = 1
  loadInvoices()
}

function handleClearFilters() {
  filters.status = ''
  filters.fromDate = ''
  filters.toDate = ''
  clientIdInput.value = ''
  clientIdFilter.value = ''
  searchInput.value = ''
  searchFilter.value = ''
  currentPage.value = 1
  loadInvoices()
}

function goToPage(page: number) {
  if (page >= 1 && page <= totalPages.value && page !== currentPage.value) {
    currentPage.value = page
    loadInvoices()
  }
}

function onPageSizeChange() {
  currentPage.value = 1
  loadInvoices()
}

function navigateToDetail(id: string) {
  router.push({ name: 'financial-invoice-detail', params: { id } })
}

// Auto-search: debounce typing so the list filters as you type (no Enter needed).
let searchTimer: ReturnType<typeof setTimeout> | null = null
watch(searchInput, () => {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => onSearch(), 350)
})
onBeforeUnmount(() => {
  if (searchTimer) clearTimeout(searchTimer)
})

onMounted(() => {
  initFromQuery()
  loadInvoices()
})
</script>
