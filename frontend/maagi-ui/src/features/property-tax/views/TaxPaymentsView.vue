<template>
  <div class="p-6">
    <!-- Header -->
    <div class="mb-8 flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{{ t('propertyTax.payments') }}</h1>
        <p class="mt-1 text-sm text-gray-500">
          {{ t('propertyTax.subtitle') }}
        </p>
      </div>
      <div class="flex items-center space-x-3">
        <!-- Year Selector -->
        <select
          v-model="selectedYear"
          @change="onYearChange"
          class="rounded-md border-gray-300 shadow-sm focus:border-indigo-500 focus:ring-indigo-500 sm:text-sm"
        >
          <option v-for="year in availableYears" :key="year" :value="year">
            {{ year }}
          </option>
        </select>
        <button
          @click="showFilters = !showFilters"
          class="btn-outline"
        >
          <FunnelIcon class="h-4 w-4 mr-2" />
          {{ t('common.filter') }}
        </button>
        <button
          v-if="canManageTax"
          @click="showRecordPaymentModal = true"
          class="btn-primary"
        >
          <PlusIcon class="h-4 w-4 mr-2" />
          {{ t('propertyTax.payment.recordPayment') }}
        </button>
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
            {{ t('propertyTax.payment.paymentMethod') }}
          </label>
          <select
            v-model="filters.paymentMethod"
            class="input"
          >
            <option value="">{{ t('common.all') }}</option>
            <option value="bank_transfer">{{ t('propertyTax.payment.methods.bank_transfer') }}</option>
            <option value="check">{{ t('propertyTax.payment.methods.check') }}</option>
            <option value="cash">{{ t('propertyTax.payment.methods.cash') }}</option>
            <option value="online">{{ t('propertyTax.payment.methods.online') }}</option>
            <option value="other">{{ t('propertyTax.payment.methods.other') }}</option>
          </select>
        </div>

        <div>
          <label class="label">
            {{ t('propertyTax.filters.dateRange') || 'Date Range' }}
          </label>
          <div class="grid grid-cols-2 gap-2">
            <input
              v-model="filters.startDate"
              type="date"
              class="input"
            >
            <input
              v-model="filters.endDate"
              type="date"
              class="input"
            >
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

    <!-- Summary Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <div class="bg-white overflow-hidden shadow rounded-lg">
        <div class="p-5">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <CurrencyDollarIcon class="h-8 w-8 text-green-600" />
            </div>
            <div class="ml-5 w-0 flex-1">
              <dl>
                <dt class="text-sm font-medium text-gray-500 truncate">
                  {{ t('propertyTax.summary.totalPaid') }} ({{ selectedYear }})
                </dt>
                <dd class="text-lg font-medium text-gray-900">
                  {{ formatCurrency(summary.totalPaid) }}
                </dd>
              </dl>
            </div>
          </div>
        </div>
      </div>

      <div class="bg-white overflow-hidden shadow rounded-lg">
        <div class="p-5">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <DocumentTextIcon class="h-8 w-8 text-blue-600" />
            </div>
            <div class="ml-5 w-0 flex-1">
              <dl>
                <dt class="text-sm font-medium text-gray-500 truncate">
                  {{ t('propertyTax.dashboard.total') || 'Total Payments' }}
                </dt>
                <dd class="text-lg font-medium text-gray-900">
                  {{ summary.totalPayments }}
                </dd>
              </dl>
            </div>
          </div>
        </div>
      </div>

      <div class="bg-white overflow-hidden shadow rounded-lg">
        <div class="p-5">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <CalendarIcon class="h-8 w-8 text-purple-600" />
            </div>
            <div class="ml-5 w-0 flex-1">
              <dl>
                <dt class="text-sm font-medium text-gray-500 truncate">
                  {{ t('propertyTax.dashboard.thisMonth') || 'This Month' }}
                </dt>
                <dd class="text-lg font-medium text-gray-900">
                  {{ formatCurrency(summary.thisMonth) }}
                </dd>
              </dl>
            </div>
          </div>
        </div>
      </div>

      <div class="bg-white overflow-hidden shadow rounded-lg">
        <div class="p-5">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <ArrowTrendingUpIcon class="h-8 w-8 text-indigo-600" />
            </div>
            <div class="ml-5 w-0 flex-1">
              <dl>
                <dt class="text-sm font-medium text-gray-500 truncate">
                  {{ t('propertyTax.dashboard.average') || 'Average Payment' }}
                </dt>
                <dd class="text-lg font-medium text-gray-900">
                  {{ formatCurrency(summary.averagePayment) }}
                </dd>
              </dl>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="bg-white shadow rounded-lg p-12 text-center">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-indigo-600 mx-auto"></div>
      <p class="mt-4 text-gray-500">{{ t('common.loading') }}</p>
    </div>

    <!-- Payments Table -->
    <div v-else class="bg-white shadow rounded-lg overflow-hidden">
      <div class="px-6 py-4 border-b border-gray-200">
        <h3 class="text-lg font-medium text-gray-900">
          {{ t('propertyTax.payments') }}
          <span class="text-sm font-normal text-gray-500">
            ({{ payments.length }} {{ t('common.results') }})
          </span>
        </h3>
      </div>

      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.payment.paymentDate') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.filters.taxYear') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.payment.amount') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.payment.paymentMethod') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.payment.transactionReference') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.payment.paymentMonth') }}
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('common.status') }}
              </th>
              <th class="px-6 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('common.actionsTitle') }}
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-for="payment in paginatedPayments" :key="payment.id" class="hover:bg-gray-50">
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ formatDate(payment.paymentDate) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ payment.taxYear }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                {{ formatCurrency(payment.amount) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ t(`propertyTax.payment.methods.${payment.paymentMethod}`) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ payment.paymentReference || payment.receiptNumber || '—' }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                <span v-if="payment.paymentMonth" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                  {{ getMonthName(payment.paymentMonth) }}
                </span>
                <span v-else class="text-gray-400">—</span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="getStatusClass(payment.paymentStatus)"
                >
                  {{ t(`propertyTax.status.${payment.paymentStatus}`) || payment.paymentStatus }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-center">
                <button
                  @click.stop="viewPaymentDetails(payment)"
                  class="inline-flex items-center px-2 py-1 border border-gray-300 shadow-sm text-sm font-medium rounded text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
                  :title="t('propertyTax.actions.viewDetails')"
                >
                  <EyeIcon class="h-4 w-4" />
                </button>
              </td>
            </tr>
            <tr v-if="payments.length === 0">
              <td colspan="8" class="px-6 py-12 text-center">
                <DocumentTextIcon class="mx-auto h-12 w-12 text-gray-400" />
                <p class="mt-2 text-sm text-gray-500">{{ t('propertyTax.messages.noPayments') || 'No payments found' }}</p>
                <p class="mt-1 text-xs text-gray-400">{{ t('propertyTax.messages.importHint') || 'Import tax records to see payment data' }}</p>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div v-if="payments.length > 0" class="bg-white px-4 py-3 border-t border-gray-200 sm:px-6">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm text-gray-700">
              {{ t('common.showing') }}
              <span class="font-medium">{{ (currentPage - 1) * pageSize + 1 }}</span>
              {{ t('common.to') }}
              <span class="font-medium">{{ Math.min(currentPage * pageSize, payments.length) }}</span>
              {{ t('common.of') }}
              <span class="font-medium">{{ payments.length }}</span>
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

    <!-- Record Payment Modal -->
    <div v-if="showRecordPaymentModal" class="fixed inset-0 bg-gray-600 bg-opacity-50 overflow-y-auto h-full w-full z-50">
      <div class="relative top-20 mx-auto p-5 border w-96 shadow-lg rounded-md bg-white">
        <div class="mt-3">
          <h3 class="text-lg font-medium text-gray-900 mb-4">{{ t('propertyTax.payment.recordPayment') }}</h3>
          <form @submit.prevent="recordPayment" class="space-y-4">
            <!-- Tax Account Selection -->
            <div>
              <label class="label">
                {{ t('propertyTax.notice.title') || 'Tax Account' }} *
              </label>
              <select
                v-model="paymentForm.taxAccountId"
                required
                class="input"
              >
                <option value="">{{ t('common.select') || 'Select' }}</option>
                <option v-for="account in taxAccounts" :key="account.id" :value="account.id">
                  {{ account.owner_code || account.ownerCode }} - {{ account.tax_center || account.jurisdiction_name }}
                </option>
              </select>
            </div>

            <!-- Amount -->
            <div>
              <label class="label">
                {{ t('propertyTax.payment.amount') }} *
              </label>
              <div class="relative">
                <input
                  v-model.number="paymentForm.amount"
                  type="number"
                  step="1"
                  min="0"
                  required
                  class="input"
                  placeholder="0"
                >
                <span class="absolute right-3 top-2 text-gray-500 text-sm">{{ currencySymbol() }}</span>
              </div>
            </div>

            <!-- Payment Date -->
            <div>
              <label class="label">
                {{ t('propertyTax.payment.paymentDate') }} *
              </label>
              <input
                v-model="paymentForm.paymentDate"
                type="date"
                required
                class="input"
              >
            </div>

            <!-- Payment Month -->
            <div>
              <label class="label">
                {{ t('propertyTax.payment.paymentMonth') }} *
              </label>
              <select
                v-model.number="paymentForm.paymentMonth"
                required
                class="input"
              >
                <option v-for="month in 12" :key="month" :value="month">
                  {{ getMonthName(month) }}
                </option>
              </select>
            </div>

            <!-- Payment Method -->
            <div>
              <label class="label">
                {{ t('propertyTax.payment.paymentMethod') }} *
              </label>
              <select
                v-model="paymentForm.paymentMethod"
                required
                class="input"
              >
                <option value="">{{ t('common.select') || 'Select Method' }}</option>
                <option value="bank_transfer">{{ t('propertyTax.payment.methods.bank_transfer') }}</option>
                <option value="check">{{ t('propertyTax.payment.methods.check') }}</option>
                <option value="cash">{{ t('propertyTax.payment.methods.cash') }}</option>
                <option value="online">{{ t('propertyTax.payment.methods.online') }}</option>
                <option value="other">{{ t('propertyTax.payment.methods.other') }}</option>
              </select>
            </div>

            <!-- Transaction Reference -->
            <div>
              <label class="label">
                {{ t('propertyTax.payment.transactionReference') }}
              </label>
              <input
                v-model="paymentForm.reference"
                type="text"
                class="input"
              >
            </div>

            <div class="flex justify-end space-x-3 pt-4">
              <button
                type="button"
                @click="showRecordPaymentModal = false"
                class="btn-outline"
              >
                {{ t('common.cancel') }}
              </button>
              <button
                type="submit"
                :disabled="isRecordingPayment"
                class="btn-primary disabled:opacity-50"
              >
                <span v-if="isRecordingPayment">{{ t('common.saving') }}</span>
                <span v-else>{{ t('propertyTax.payment.recordPayment') }}</span>
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>

    <!-- Payment Detail Modal -->
    <div
      v-if="showPaymentDetailModal && selectedPayment"
      class="fixed inset-0 z-50 overflow-y-auto"
      aria-labelledby="payment-detail-modal"
      role="dialog"
      aria-modal="true"
    >
      <div class="flex min-h-screen items-end justify-center px-4 pt-4 pb-20 text-center sm:block sm:p-0">
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" @click="closePaymentDetailModal"></div>

        <div class="inline-block align-bottom bg-white rounded-lg px-4 pt-5 pb-4 text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full sm:p-6">
          <div class="flex justify-between items-start mb-4">
            <h3 class="text-lg font-medium text-gray-900">
              {{ t('propertyTax.actions.viewDetails') || 'Payment Details' }}
            </h3>
            <button
              @click="closePaymentDetailModal"
              class="text-gray-400 hover:text-gray-500"
            >
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>

          <div class="space-y-4">
            <!-- Payment Date -->
            <div class="flex justify-between py-2 border-b border-gray-100">
              <span class="text-sm text-gray-500">{{ t('propertyTax.payment.paymentDate') }}</span>
              <span class="text-sm font-medium text-gray-900">{{ formatDate(selectedPayment.paymentDate) }}</span>
            </div>

            <!-- Tax Year -->
            <div class="flex justify-between py-2 border-b border-gray-100">
              <span class="text-sm text-gray-500">{{ t('propertyTax.filters.taxYear') }}</span>
              <span class="text-sm font-medium text-gray-900">{{ selectedPayment.taxYear }}</span>
            </div>

            <!-- Amount -->
            <div class="flex justify-between py-2 border-b border-gray-100">
              <span class="text-sm text-gray-500">{{ t('propertyTax.payment.amount') }}</span>
              <span class="text-sm font-medium text-gray-900">{{ formatCurrency(selectedPayment.amount) }}</span>
            </div>

            <!-- Payment Method -->
            <div class="flex justify-between py-2 border-b border-gray-100">
              <span class="text-sm text-gray-500">{{ t('propertyTax.payment.paymentMethod') }}</span>
              <span class="text-sm font-medium text-gray-900">
                {{ t(`propertyTax.payment.methods.${selectedPayment.paymentMethod}`) }}
              </span>
            </div>

            <!-- Payment Month -->
            <div v-if="selectedPayment.paymentMonth" class="flex justify-between py-2 border-b border-gray-100">
              <span class="text-sm text-gray-500">{{ t('propertyTax.payment.paymentMonth') }}</span>
              <span class="text-sm font-medium text-gray-900">{{ getMonthName(selectedPayment.paymentMonth) }}</span>
            </div>

            <!-- Reference -->
            <div class="flex justify-between py-2 border-b border-gray-100">
              <span class="text-sm text-gray-500">{{ t('propertyTax.payment.transactionReference') }}</span>
              <span class="text-sm font-medium text-gray-900">
                {{ selectedPayment.paymentReference || selectedPayment.receiptNumber || '—' }}
              </span>
            </div>

            <!-- Status -->
            <div class="flex justify-between py-2 border-b border-gray-100">
              <span class="text-sm text-gray-500">{{ t('common.status') }}</span>
              <span
                class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                :class="getStatusClass(selectedPayment.paymentStatus)"
              >
                {{ t(`propertyTax.status.${selectedPayment.paymentStatus}`) || selectedPayment.paymentStatus }}
              </span>
            </div>

            <!-- Payment Number -->
            <div v-if="selectedPayment.paymentNumber" class="flex justify-between py-2 border-b border-gray-100">
              <span class="text-sm text-gray-500">{{ t('propertyTax.notice.noticeNumber') || 'Payment Number' }}</span>
              <span class="text-sm font-medium text-gray-900">{{ selectedPayment.paymentNumber }}</span>
            </div>

            <!-- Notes -->
            <div v-if="selectedPayment.notes" class="py-2">
              <span class="text-sm text-gray-500 block mb-1">{{ t('propertyTax.payment.notes') }}</span>
              <p class="text-sm text-gray-900 bg-gray-50 rounded p-2">{{ selectedPayment.notes }}</p>
            </div>
          </div>

          <div class="mt-6 flex justify-end">
            <button
              @click="closePaymentDetailModal"
              class="btn-outline"
            >
              {{ t('common.close') || 'Close' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { currencySymbol } from '@/utils/currency'
import { useToast } from '@/composables/useToast'
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import { formatCalendarDate } from '@/utils/date'
import {
  PlusIcon,
  FunnelIcon,
  CurrencyDollarIcon,
  DocumentTextIcon,
  CalendarIcon,
  ArrowTrendingUpIcon,
  EyeIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import propertyTaxApi from '@/services/propertyTaxApi'
import { usePropertyTaxAccount } from '@/composables/usePropertyTaxAccount'

const notify = useToast()

const { t, locale } = useI18n()
const { canManageTax } = useTaxPermissions()

// Reactive data
const showFilters = ref(false)
const showRecordPaymentModal = ref(false)
const showPaymentDetailModal = ref(false)
const selectedPayment = ref<any>(null)
const currentPage = ref(1)
const pageSize = ref(20)
const isRecordingPayment = ref(false)
const loading = ref(true)

const filters = ref({
  taxYear: '',
  paymentMethod: '',
  startDate: '',
  endDate: ''
})

const paymentForm = ref({
  taxAccountId: '',
  amount: 0,
  paymentDate: new Date().toISOString().split('T')[0],
  paymentMonth: new Date().getMonth() + 1,
  paymentMethod: '',
  reference: ''
})

// Data from API
const currentYear = new Date().getFullYear()
const selectedYear = ref(currentYear)
const payments = ref<any[]>([])
const taxAccounts = ref<any[]>([])

const summary = ref({
  totalPaid: 0,
  totalPayments: 0,
  thisMonth: 0,
  averagePayment: 0
})

// Generate available years (current year and 5 years back)
const availableYears = computed(() => {
  const years = []
  for (let i = 0; i <= 5; i++) {
    years.push(currentYear - i)
  }
  return years
})

// Computed properties
const paginatedPayments = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return payments.value.slice(start, end)
})

const totalPages = computed(() => {
  return Math.ceil(payments.value.length / pageSize.value)
})

// Fetch tax accounts for the payment form
const { getAccounts } = usePropertyTaxAccount()

async function fetchTaxAccounts() {
  try {
    const response = await getAccounts({ limit: 100 })
    taxAccounts.value = response.accounts || []
  } catch (error) {
    console.error('Failed to fetch tax accounts:', error)
    taxAccounts.value = []
  }
}

// Fetch payments from API
async function fetchPayments() {
  loading.value = true
  try {
    const apiFilters: any = {
      // Always filter by selected year
      taxYear: selectedYear.value
    }
    // Override with filters panel if set
    if (filters.value.taxYear) {
      apiFilters.taxYear = parseInt(filters.value.taxYear)
    }
    if (filters.value.paymentMethod) {
      apiFilters.paymentMethod = filters.value.paymentMethod
    }
    if (filters.value.startDate) {
      apiFilters.startDate = filters.value.startDate
    }
    if (filters.value.endDate) {
      apiFilters.endDate = filters.value.endDate
    }

    const response = await propertyTaxApi.listTaxPayments(apiFilters)

    payments.value = response.payments || []
    summary.value = {
      totalPaid: response.totalPaid || 0,
      totalPayments: response.total || 0,
      thisMonth: response.thisMonth || 0,
      averagePayment: response.average || 0
    }
  } catch (error) {
    console.error('Failed to fetch payments:', error)
    payments.value = []
  } finally {
    loading.value = false
  }
}

function onYearChange() {
  // Reset filters when year changes
  filters.value.taxYear = ''
  currentPage.value = 1
  fetchPayments()
}

// Methods
function formatCurrency(amount: number): string {
  return new Intl.NumberFormat('fr-CI', {
    style: 'decimal',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount) + ' XOF'
}

function formatDate(dateString: string): string {
  if (!dateString) return '—'
  return formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
}

function getMonthName(month: number): string {
  const months = [
    'January', 'February', 'March', 'April', 'May', 'June',
    'July', 'August', 'September', 'October', 'November', 'December'
  ]
  return months[month - 1] || ''
}

function getStatusClass(status: string): string {
  switch (status) {
    case 'completed':
    case 'paid':
      return 'bg-green-100 text-green-800'
    case 'pending':
      return 'bg-yellow-100 text-yellow-800'
    case 'failed':
    case 'cancelled':
      return 'bg-red-100 text-red-800'
    default:
      return 'bg-gray-100 text-gray-800'
  }
}

function viewPaymentDetails(payment: any): void {
  selectedPayment.value = payment
  showPaymentDetailModal.value = true
}

function closePaymentDetailModal(): void {
  showPaymentDetailModal.value = false
  selectedPayment.value = null
}

function clearFilters(): void {
  filters.value = {
    taxYear: '',
    paymentMethod: '',
    startDate: '',
    endDate: ''
  }
  currentPage.value = 1
  fetchPayments()
}

function applyFilters(): void {
  currentPage.value = 1
  fetchPayments()
}

async function recordPayment(): Promise<void> {
  if (!paymentForm.value.taxAccountId || !paymentForm.value.amount) {
    return
  }

  isRecordingPayment.value = true

  try {
    await propertyTaxApi.recordTaxPayment({
      taxAccountId: paymentForm.value.taxAccountId,
      taxYear: currentYear,
      amount: paymentForm.value.amount,
      paymentDate: paymentForm.value.paymentDate,
      paymentMonth: paymentForm.value.paymentMonth,
      paymentMethod: paymentForm.value.paymentMethod,
      reference: paymentForm.value.reference
    })

    // Reset form and close modal
    paymentForm.value = {
      taxAccountId: '',
      amount: 0,
      paymentDate: new Date().toISOString().split('T')[0],
      paymentMonth: new Date().getMonth() + 1,
      paymentMethod: '',
      reference: ''
    }
    showRecordPaymentModal.value = false

    // Refresh payments list
    await fetchPayments()
  } catch (error) {
    console.error('Error recording payment:', error)
    notify.error(t('common.notice.actionFailed'))
  } finally {
    isRecordingPayment.value = false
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

// Watch for filter changes
watch(filters, () => {
  // Auto-apply when year changes for convenience
}, { deep: true })

onMounted(async () => {
  await Promise.all([
    fetchPayments(),
    fetchTaxAccounts()
  ])
})
</script>
