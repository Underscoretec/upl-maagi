<template>
  <div class="p-6">
    <!-- Header -->
    <div class="mb-8 flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{{ t('propertyTax.notices') }}</h1>
        <p class="mt-1 text-sm text-gray-500">
          {{ t('propertyTax.subtitle') }}
        </p>
      </div>
      <div class="flex space-x-3">
        <button
          @click="showFilters = !showFilters"
          class="btn-outline"
        >
          <FunnelIcon class="h-4 w-4 mr-2" />
          {{ t('common.filter') }}
        </button>
        <button
          @click="showImportWizard = true"
          class="btn-outline"
        >
          <ArrowUpTrayIcon class="h-4 w-4 mr-2" />
          {{ t('common.import') }}
        </button>
        <router-link
          :to="{ name: 'property-tax-notices-create' }"
          class="btn-primary"
        >
          <PlusIcon class="h-4 w-4 mr-2" />
          {{ t('propertyTax.create') }}
        </router-link>
      </div>
    </div>

    <!-- Filters Panel -->
    <div v-if="showFilters" class="mb-6 bg-white shadow rounded-lg p-6">
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <div>
          <label class="label">
            {{ t('propertyTax.filters.taxYear') }}
          </label>
          <select 
            v-model="filters.taxYear"
            class="input"
          >
            <option value="">{{ t('common.all') }}</option>
            <option v-for="year in availableYears" :key="year" :value="year">
              {{ year }}
            </option>
          </select>
        </div>

        <div>
          <label class="label">
            {{ t('propertyTax.filters.status') }}
          </label>
          <select 
            v-model="filters.status"
            class="input"
          >
            <option value="">{{ t('common.all') }}</option>
            <option value="pending">{{ t('propertyTax.notice.status.pending') }}</option>
            <option value="paid">{{ t('propertyTax.notice.status.paid') }}</option>
            <option value="overdue">{{ t('propertyTax.notice.status.overdue') }}</option>
            <option value="disputed">{{ t('propertyTax.notice.status.disputed') }}</option>
          </select>
        </div>

        <div>
          <label class="label">
            {{ t('propertyTax.filters.managementType') }}
          </label>
          <select 
            v-model="filters.managementType"
            class="input"
          >
            <option value="">{{ t('common.all') }}</option>
            <option value="maagi_managed">{{ t('propertyTax.managementType.maagi_managed') }}</option>
            <option value="self_managed">{{ t('propertyTax.managementType.self_managed') }}</option>
          </select>
        </div>

        <div>
          <label class="label">
            {{ t('common.search') }}
          </label>
          <div class="relative">
            <input
              v-model="filters.search"
              type="text"
              :placeholder="t('property.searchPlaceholder')"
              class="input pl-10"
            >
            <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
              <MagnifyingGlassIcon class="h-5 w-5 text-gray-400" />
            </div>
          </div>
        </div>
      </div>

      <div class="mt-4 flex justify-end space-x-3">
        <button
          @click="clearFilters"
          class="btn-outline"
        >
          {{ t('propertyTax.filters.clearFilters') }}
        </button>
        <button
          @click="applyFilters"
          class="btn-primary"
        >
          {{ t('propertyTax.filters.applyFilters') }}
        </button>
      </div>
    </div>

    <!-- Tax Notices Table -->
    <div class="bg-white shadow rounded-lg overflow-hidden">
      <div class="px-6 py-4 border-b border-gray-200">
        <h3 class="text-lg font-medium text-gray-900">
          {{ t('propertyTax.notices') }}
          <span class="text-sm font-normal text-gray-500">
            ({{ filteredNotices.length }} {{ t('common.results') }})
          </span>
        </h3>
      </div>

      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.notice.noticeNumber') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.notice.property') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.notice.taxYear') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.notice.taxCenter') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.notice.totalAmount') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.notice.status.label') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.notice.dueDate') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.managementType.title') }}
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('common.actionsTitle') }}
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-for="notice in paginatedNotices" :key="notice.id" class="hover:bg-gray-50">
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm font-medium text-gray-900">
                  {{ notice.noticeNumber }}
                </div>
                <div class="text-sm text-gray-500">
                  {{ formatDate(notice.noticeDate) }}
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm text-gray-900">{{ notice.propertyName }}</div>
                <div class="text-sm text-gray-500">{{ notice.propertyAddress }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ notice.taxYear }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ notice.taxCenterName }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ formatCurrency(notice.totalAmount) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span 
                  :class="getStatusClass(notice.status)"
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                >
                  {{ t(`propertyTax.notice.status.${notice.status}`) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ formatDate(notice.dueDate) }}
                <div v-if="isOverdue(notice.dueDate)" class="text-xs text-red-600">
                  {{ t('propertyTax.messages.paymentOverdue') }}
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span 
                  :class="notice.managementType === 'maagi_managed' ? 'bg-blue-100 text-blue-800' : 'bg-gray-100 text-gray-800'"
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                >
                  {{ t(`propertyTax.managementType.${notice.managementType}`) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                <div class="flex items-center justify-end space-x-1">
                  <router-link
                    :to="{ name: 'property-tax-notices-detail', params: { id: notice.id } }"
                    class="p-1.5 text-indigo-600 hover:text-indigo-900 hover:bg-indigo-50 rounded-md transition-colors"
                    :title="t('common.view')"
                  >
                    <EyeIcon class="h-5 w-5" />
                  </router-link>
                  <button
                    v-if="notice.status !== 'paid'"
                    @click="recordPayment(notice)"
                    class="p-1.5 text-green-600 hover:text-green-900 hover:bg-green-50 rounded-md transition-colors"
                    :title="t('propertyTax.actions.recordPayment')"
                  >
                    <CurrencyDollarIcon class="h-5 w-5" />
                  </button>
                  <router-link
                    :to="{ name: 'property-tax-notices-edit', params: { id: notice.id } }"
                    class="p-1.5 text-gray-600 hover:text-gray-900 hover:bg-gray-50 rounded-md transition-colors"
                    :title="t('common.edit')"
                  >
                    <PencilIcon class="h-5 w-5" />
                  </router-link>
                  <button
                    @click="createLegalProceeding(notice)"
                    class="p-1.5 text-amber-600 hover:text-amber-900 hover:bg-amber-50 rounded-md transition-colors"
                    :title="t('propertyTax.actions.createLegalProceeding')"
                  >
                    <ScaleIcon class="h-5 w-5" />
                  </button>
                  <button
                    @click="deleteNotice(notice)"
                    class="p-1.5 text-red-600 hover:text-red-900 hover:bg-red-50 rounded-md transition-colors"
                    :title="t('common.delete')"
                  >
                    <TrashIcon class="h-5 w-5" />
                  </button>
                </div>
              </td>
            </tr>
            <tr v-if="filteredNotices.length === 0">
              <td colspan="9" class="px-6 py-4 text-center text-sm text-gray-500">
                {{ t('propertyTax.messages.noNotices') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div v-if="filteredNotices.length > 0" class="bg-white px-4 py-3 border-t border-gray-200 sm:px-6">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm text-gray-700">
              {{ t('common.showing') }}
              <span class="font-medium">{{ (currentPage - 1) * pageSize + 1 }}</span>
              {{ t('common.to') }}
              <span class="font-medium">{{ Math.min(currentPage * pageSize, filteredNotices.length) }}</span>
              {{ t('common.of') }}
              <span class="font-medium">{{ filteredNotices.length }}</span>
              {{ t('common.results') }}
            </p>
          </div>
          <div class="flex items-center space-x-2">
            <button
              @click="previousPage"
              :disabled="currentPage === 1"
              class="relative inline-flex items-center px-2 py-2 rounded-l-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ t('common.previous') }}
            </button>
            <button
              @click="nextPage"
              :disabled="currentPage >= totalPages"
              class="relative inline-flex items-center px-2 py-2 rounded-r-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ t('common.next') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Import Wizard Modal -->
    <BulkImportWizard
      :is-open="showImportWizard"
      :allowed-types="['tax_records']"
      @update:is-open="showImportWizard = $event"
      @import-completed="handleImportComplete"
    />
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import {
  PlusIcon,
  FunnelIcon,
  MagnifyingGlassIcon,
  EllipsisVerticalIcon,
  ArrowUpTrayIcon,
  EyeIcon,
  CurrencyDollarIcon,
  PencilIcon,
  ScaleIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import BulkImportWizard from '@/features/import/components/BulkImportWizard.vue'
import { useTaxStore, type PropertyTaxAccount } from '@/stores/tax'

const { t, locale } = useI18n()
const taxStore = useTaxStore()

// Reactive data
const showFilters = ref(false)
const showImportWizard = ref(false)
const activeDropdown = ref<string | null>(null)
const currentPage = ref(1)
const pageSize = ref(10)

const filters = ref({
  taxYear: '',
  status: '',
  managementType: '',
  search: ''
})

// Available years for filtering
const availableYears = ref([2024, 2023, 2022, 2021, 2020])

// Map PropertyTaxAccount to display format
interface DisplayNotice {
  id: string
  noticeNumber: string
  propertyName: string
  propertyAddress: string
  taxYear: number
  taxCenterName: string
  totalAmount: number
  status: string
  dueDate: string
  noticeDate: string
  managementType: string
  ownerCode?: string
}

// Convert store data to display format
const notices = computed<DisplayNotice[]>(() => {
  return taxStore.propertyTaxAccounts.map((account: PropertyTaxAccount) => ({
    id: account.id,
    noticeNumber: account.account_number_last4 ? `****${account.account_number_last4}` : account.owner_code || 'N/A',
    propertyName: account.owner_code || 'Unknown Owner',
    propertyAddress: account.jurisdiction_name || account.jurisdiction_code,
    taxYear: new Date(account.created_at).getFullYear(),
    taxCenterName: account.tax_center || '-',
    totalAmount: 0, // PropertyTaxAccount doesn't have amount - will need TaxDeclaration for this
    status: account.status,
    dueDate: account.registration_date || account.created_at,
    noticeDate: account.created_at,
    managementType: 'maagi_managed', // Default
    ownerCode: account.owner_code
  }))
})

// Computed properties
const filteredNotices = computed(() => {
  let filtered = notices.value

  if (filters.value.taxYear) {
    filtered = filtered.filter(notice => notice.taxYear.toString() === filters.value.taxYear)
  }

  if (filters.value.status) {
    filtered = filtered.filter(notice => notice.status === filters.value.status)
  }

  if (filters.value.managementType) {
    filtered = filtered.filter(notice => notice.managementType === filters.value.managementType)
  }

  if (filters.value.search) {
    const searchTerm = filters.value.search.toLowerCase()
    filtered = filtered.filter(notice => 
      matchesSearch(notice.noticeNumber, searchTerm) ||
      matchesSearch(notice.propertyName, searchTerm) ||
      matchesSearch(notice.propertyAddress, searchTerm) ||
      matchesSearch(notice.taxCenterName, searchTerm)
    )
  }

  return filtered
})

const paginatedNotices = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return filteredNotices.value.slice(start, end)
})

const totalPages = computed(() => {
  return Math.ceil(filteredNotices.value.length / pageSize.value)
})

// Methods
function formatCurrency(amount: number): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: getDefaultCurrency()
  }).format(amount)
}

function formatDate(dateString: string | null | undefined): string {
  return formatCalendarDate(dateString, { locale: locale.value })
}

function isOverdue(dueDate: string): boolean {
  return new Date(dueDate) < new Date()
}

function getStatusClass(status: string): string {
  const classes: Record<string, string> = {
    // PropertyTaxAccount statuses
    active: 'bg-green-100 text-green-800',
    suspended: 'bg-red-100 text-red-800',
    closed: 'bg-gray-100 text-gray-800',
    pending_verification: 'bg-yellow-100 text-yellow-800',
    // Legacy notice statuses
    pending: 'bg-yellow-100 text-yellow-800',
    paid: 'bg-green-100 text-green-800',
    overdue: 'bg-red-100 text-red-800',
    disputed: 'bg-purple-100 text-purple-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

function clearFilters(): void {
  filters.value = {
    taxYear: '',
    status: '',
    managementType: '',
    search: ''
  }
  currentPage.value = 1
}

function applyFilters(): void {
  currentPage.value = 1
}

function toggleDropdown(noticeId: string): void {
  activeDropdown.value = activeDropdown.value === noticeId ? null : noticeId
}

function recordPayment(notice: any): void {
  // Navigate to payment recording form
  console.log('Record payment for notice:', notice.id)
}

function createLegalProceeding(notice: any): void {
  // Navigate to legal proceeding creation form
  console.log('Create legal proceeding for notice:', notice.id)
}

async function deleteNotice(notice: any): Promise<void> {
  // Show confirmation dialog and delete
  if (confirm(t('propertyTax.notice.deleteConfirm'))) {
    try {
      await taxStore.deletePropertyTaxAccount(notice.id)
    } catch (err) {
      console.error('Failed to delete property tax account:', err)
    }
  }
}

function previousPage(): void {
  if (currentPage.value > 1) {
    currentPage.value--
  }
}

function nextPage(): void {
  if (currentPage.value < totalPages.value) {
    currentPage.value++
  }
}

async function handleImportComplete(): Promise<void> {
  showImportWizard.value = false
  // Refresh the notices list after import
  await fetchTaxAccounts()
}

// Fetch property tax accounts from API
async function fetchTaxAccounts(): Promise<void> {
  console.log('[TaxNoticesView] Fetching property tax accounts...')
  try {
    const result = await taxStore.fetchPropertyTaxAccounts(100, 0)
    console.log('[TaxNoticesView] Fetched accounts:', result)
  } catch (err) {
    console.error('[TaxNoticesView] Failed to fetch property tax accounts:', err)
  }
}

// Close dropdown when clicking outside
function handleClickOutside(event: Event): void {
  const target = event.target as HTMLElement
  if (!target.closest('.relative')) {
    activeDropdown.value = null
  }
}

onMounted(async () => {
  document.addEventListener('click', handleClickOutside)
  // Fetch property tax accounts on mount
  await fetchTaxAccounts()
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>