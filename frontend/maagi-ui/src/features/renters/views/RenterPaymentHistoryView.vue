<template>
  <div class="renter-payment-history p-6 space-y-6">
    <!-- Page Header -->
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{{ $t('renter.payment.history.title') }}</h1>
        <p class="text-sm text-gray-600 mt-1">{{ $t('renter.payment.history.subtitle') }}</p>
      </div>
      <div class="flex space-x-3">
        <button
          @click="exportPayments"
          :disabled="loading"
          class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
        >
          <ArrowDownTrayIcon class="h-4 w-4 mr-2" />
          {{ $t('renter.payment.export') }}
        </button>
        <button
          @click="refreshData"
          :disabled="loading"
          class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
        >
          <ArrowPathIcon 
            class="h-4 w-4 mr-2" 
            :class="{ 'animate-spin': loading }"
          />
          {{ $t('common.refresh') }}
        </button>
      </div>
    </div>

    <!-- Filters -->
    <div class="bg-white rounded-lg shadow border p-4">
      <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
        <!-- Date Range -->
        <div>
          <label for="date-from" class="block text-xs font-medium text-gray-700 mb-1">
            {{ $t('renter.payment.history.dateFrom') }}
          </label>
          <input
            id="date-from"
            v-model="filters.date_from"
            type="date"
            class="block w-full rounded-md border-gray-300 text-sm focus:border-blue-500 focus:ring-blue-500"
          />
        </div>
        
        <div>
          <label for="date-to" class="block text-xs font-medium text-gray-700 mb-1">
            {{ $t('renter.payment.history.dateTo') }}
          </label>
          <input
            id="date-to"
            v-model="filters.date_to"
            type="date"
            class="block w-full rounded-md border-gray-300 text-sm focus:border-blue-500 focus:ring-blue-500"
          />
        </div>

        <!-- Status Filter -->
        <div>
          <label for="status" class="block text-xs font-medium text-gray-700 mb-1">
            {{ $t('renter.payment.status.title') }}
          </label>
          <select
            id="status"
            v-model="filters.status"
            class="block w-full rounded-md border-gray-300 text-sm focus:border-blue-500 focus:ring-blue-500"
          >
            <option value="">{{ $t('common.all') }}</option>
            <option value="completed">{{ $t('renter.payment.status.completed') }}</option>
            <option value="pending">{{ $t('renter.payment.status.pending') }}</option>
            <option value="processing">{{ $t('renter.payment.status.processing') }}</option>
            <option value="failed">{{ $t('renter.payment.status.failed') }}</option>
            <option value="refunded">{{ $t('renter.payment.status.refunded') }}</option>
          </select>
        </div>

        <!-- Payment Method Filter -->
        <div>
          <label for="payment-method" class="block text-xs font-medium text-gray-700 mb-1">
            {{ $t('renter.payment.paymentMethod') }}
          </label>
          <select
            id="payment-method"
            v-model="filters.payment_method"
            class="block w-full rounded-md border-gray-300 text-sm focus:border-blue-500 focus:ring-blue-500"
          >
            <option value="">{{ $t('common.all') }}</option>
            <option value="card">{{ $t('renter.payment.methods.card') }}</option>
            <option value="bank_transfer">{{ $t('renter.payment.methods.bankTransfer') }}</option>
            <option value="orange_money">{{ $t('renter.payment.methods.orangeMoney') }}</option>
            <option value="wave">{{ $t('renter.payment.methods.wave') }}</option>
            <option value="mtn_momo">{{ $t('renter.payment.methods.mtnMomo') }}</option>
          </select>
        </div>
      </div>
      
      <!-- Filter Actions -->
      <div class="flex justify-between mt-4">
        <button
          @click="clearFilters"
          class="text-sm text-gray-600 hover:text-gray-800"
        >
          {{ $t('common.clearFilters') }}
        </button>
        <button
          @click="applyFilters"
          :disabled="loading"
          class="px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
        >
          {{ $t('common.apply') }}
        </button>
      </div>
    </div>

    <!-- Summary Stats -->
    <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
      <div class="bg-white rounded-lg shadow border p-4 text-center">
        <div class="text-2xl font-bold text-gray-900">{{ filteredStats.total_payments }}</div>
        <div class="text-sm text-gray-600">{{ $t('renter.payment.totalPayments') }}</div>
      </div>
      
      <div class="bg-white rounded-lg shadow border p-4 text-center">
        <div class="text-2xl font-bold text-green-900">{{ formattedTotalAmount }}</div>
        <div class="text-sm text-gray-600">{{ $t('renter.payment.totalAmount') }}</div>
      </div>
      
      <div class="bg-white rounded-lg shadow border p-4 text-center">
        <div class="text-2xl font-bold text-blue-900">{{ formattedAverageAmount }}</div>
        <div class="text-sm text-gray-600">{{ $t('renter.payment.averagePayment') }}</div>
      </div>
      
      <div class="bg-white rounded-lg shadow border p-4 text-center">
        <div class="text-2xl font-bold text-purple-900">{{ filteredStats.on_time_percentage }}%</div>
        <div class="text-sm text-gray-600">{{ $t('renter.payment.onTimeRate') }}</div>
      </div>
    </div>

    <!-- Error Alert -->
    <div 
      v-if="error"
      class="rounded-md bg-red-50 p-4 border border-red-200"
    >
      <div class="flex">
        <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
        <div class="ml-3">
          <h3 class="text-sm font-medium text-red-800">{{ $t('common.error') }}</h3>
          <p class="mt-1 text-sm text-red-700">{{ error.message }}</p>
          <div class="mt-3">
            <button
              @click="clearError"
              class="text-sm bg-red-100 text-red-800 rounded px-2 py-1 hover:bg-red-200"
            >
              {{ $t('common.dismiss') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div 
      v-if="loading && !hasLoadedData"
      class="animate-pulse space-y-4"
    >
      <div class="bg-gray-200 rounded-lg h-32"></div>
      <div class="space-y-3">
        <div v-for="i in 5" :key="i" class="bg-gray-200 rounded-lg h-20"></div>
      </div>
    </div>

    <!-- Payments List -->
    <div v-else class="bg-white rounded-lg shadow border">
      <div class="px-6 py-4 border-b border-gray-200">
        <div class="flex items-center justify-between">
          <h3 class="text-lg font-medium text-gray-900">
            {{ $t('renter.payment.history.payments') }}
          </h3>
          <div class="text-sm text-gray-500">
            {{ $t('renter.payment.history.showing', { 
              start: paginationInfo.start,
              end: paginationInfo.end,
              total: paginationInfo.total
            }) }}
          </div>
        </div>
      </div>
      
      <div v-if="payments.length > 0" class="divide-y divide-gray-200">
        <PaymentHistoryItem
          v-for="payment in payments"
          :key="payment.id"
          :payment="payment"
          @view-receipt="viewReceipt"
          @view-details="viewPaymentDetails"
          @download-receipt="downloadReceipt"
        />
      </div>
      
      <div v-else class="text-center py-12">
        <BanknotesIcon class="h-12 w-12 text-gray-300 mx-auto mb-4" />
        <p class="text-gray-500">{{ $t('renter.payment.history.noPayments') }}</p>
        <p class="text-sm text-gray-400 mt-1">{{ $t('renter.payment.history.tryDifferentFilters') }}</p>
      </div>

      <!-- Pagination -->
      <div 
        v-if="pagination.total_pages > 1"
        class="px-6 py-4 border-t border-gray-200"
      >
        <nav class="flex items-center justify-between">
          <div class="flex-1 flex justify-between sm:hidden">
            <button
              @click="previousPage"
              :disabled="pagination.page <= 1"
              class="relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50"
            >
              {{ $t('common.previous') }}
            </button>
            <button
              @click="nextPage"
              :disabled="pagination.page >= pagination.total_pages"
              class="ml-3 relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50"
            >
              {{ $t('common.next') }}
            </button>
          </div>
          
          <div class="hidden sm:flex-1 sm:flex sm:items-center sm:justify-between">
            <div>
              <p class="text-sm text-gray-700">
                {{ $t('common.pagination.showing') }}
                <span class="font-medium">{{ paginationInfo.start }}</span>
                {{ $t('common.to') }}
                <span class="font-medium">{{ paginationInfo.end }}</span>
                {{ $t('common.of') }}
                <span class="font-medium">{{ paginationInfo.total }}</span>
                {{ $t('common.results') }}
              </p>
            </div>
            <div>
              <nav class="relative z-0 inline-flex rounded-md shadow-sm -space-x-px">
                <button
                  @click="previousPage"
                  :disabled="pagination.page <= 1"
                  class="relative inline-flex items-center px-2 py-2 rounded-l-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50"
                >
                  <ChevronLeftIcon class="h-5 w-5" />
                </button>
                
                <template v-for="pageNum in visiblePages" :key="pageNum">
                  <button
                    v-if="pageNum !== '...'"
                    @click="goToPage(pageNum as number)"
                    :class="[
                      'relative inline-flex items-center px-4 py-2 border text-sm font-medium',
                      pageNum === pagination.page
                        ? 'z-10 bg-blue-50 border-blue-500 text-blue-600'
                        : 'bg-white border-gray-300 text-gray-500 hover:bg-gray-50'
                    ]"
                  >
                    {{ pageNum }}
                  </button>
                  <span
                    v-else
                    class="relative inline-flex items-center px-4 py-2 border border-gray-300 bg-white text-sm font-medium text-gray-700"
                  >
                    ...
                  </span>
                </template>
                
                <button
                  @click="nextPage"
                  :disabled="pagination.page >= pagination.total_pages"
                  class="relative inline-flex items-center px-2 py-2 rounded-r-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50"
                >
                  <ChevronRightIcon class="h-5 w-5" />
                </button>
              </nav>
            </div>
          </div>
        </nav>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  ArrowDownTrayIcon,
  ArrowPathIcon,
  ExclamationTriangleIcon,
  BanknotesIcon,
  ChevronLeftIcon,
  ChevronRightIcon
} from '@heroicons/vue/24/outline'
import { useI18n } from 'vue-i18n'
import { usePayments } from '../composables/usePayments'
import PaymentHistoryItem from '../components/payment/PaymentHistoryItem.vue'
import type { PaymentHistoryFilters } from '@/types/payments'
import { getDefaultCurrency } from '@/utils/currency'

const router = useRouter()
const { t } = useI18n()

// Initialize payments composable
const {
  state,
  fetchPaymentHistory,
  getPaymentReceipt,
  downloadReceipt: downloadReceiptApi,
  clearError
} = usePayments()

// Local reactive state
const filters = ref<PaymentHistoryFilters>({
  date_from: '',
  date_to: '',
  status: '',
  payment_method: '',
  page: 1,
  limit: 20
})

// Computed properties from payments state
const payments = computed(() => state.payments)
const pagination = computed(() => state.payments_pagination || {
  page: 1,
  limit: 20,
  total: 0,
  total_pages: 0
})
const loading = computed(() => state.loading)
const error = computed(() => state.error)
const hasLoadedData = computed(() => state.has_loaded_initial_data)

// Computed stats from current filtered payments
const filteredStats = computed(() => {
  const currentPayments = payments.value
  
  if (currentPayments.length === 0) {
    return {
      total_payments: 0,
      total_amount: 0,
      average_amount: 0,
      on_time_percentage: 100
    }
  }
  
  const completedPayments = currentPayments.filter(p => p.status === 'completed')
  const totalAmount = completedPayments.reduce((sum, p) => sum + p.amount.amount, 0)
  
  return {
    total_payments: currentPayments.length,
    total_amount: totalAmount,
    average_amount: completedPayments.length > 0 ? totalAmount / completedPayments.length : 0,
    on_time_percentage: 95 // Mock calculation - would be calculated based on due dates
  }
})

const formattedTotalAmount = computed(() => {
  const formatter = new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  })

  return formatter.format(filteredStats.value.total_amount).replace(/^[A-Z]{3}\s?/, '')
})

const formattedAverageAmount = computed(() => {
  const formatter = new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  })
  
  return formatter.format(filteredStats.value.average_amount).replace(/^[A-Z]{3}\s?/, '')
})

const paginationInfo = computed(() => {
  const start = (pagination.value.page - 1) * pagination.value.limit + 1
  const end = Math.min(start + pagination.value.limit - 1, pagination.value.total)
  
  return {
    start,
    end,
    total: pagination.value.total
  }
})

const visiblePages = computed(() => {
  const current = pagination.value.page
  const total = pagination.value.total_pages
  const pages: (number | string)[] = []
  
  if (total <= 7) {
    // Show all pages if 7 or fewer
    for (let i = 1; i <= total; i++) {
      pages.push(i)
    }
  } else {
    // Always show first page
    pages.push(1)
    
    if (current > 3) {
      pages.push('...')
    }
    
    // Show pages around current
    const start = Math.max(2, current - 1)
    const end = Math.min(total - 1, current + 1)
    
    for (let i = start; i <= end; i++) {
      if (i !== 1 && i !== total) {
        pages.push(i)
      }
    }
    
    if (current < total - 2) {
      pages.push('...')
    }
    
    // Always show last page
    if (total > 1) {
      pages.push(total)
    }
  }
  
  return pages
})

// Methods
const applyFilters = async (): Promise<void> => {
  filters.value.page = 1 // Reset to first page when filtering
  await fetchPaymentHistory(filters.value)
}

const clearFilters = (): void => {
  filters.value = {
    date_from: '',
    date_to: '',
    status: '',
    payment_method: '',
    page: 1,
    limit: 20
  }
  fetchPaymentHistory(filters.value)
}

const refreshData = async (): Promise<void> => {
  await fetchPaymentHistory(filters.value)
}

const exportPayments = async (): Promise<void> => {
  try {
    // Mock export - would call actual API
    const data = payments.value.map(payment => ({
      date: payment.completed_at || payment.initiated_at,
      amount: payment.amount.amount,
      currency: payment.amount.currency,
      status: payment.status,
      method: payment.payment_method,
      reference: payment.payment_reference,
      description: payment.description
    }))
    
    const csv = [
      'Date,Amount,Currency,Status,Method,Reference,Description',
      ...data.map(row => Object.values(row).join(','))
    ].join('\n')
    
    const blob = new Blob([csv], { type: 'text/csv' })
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `payment-history-${new Date().toISOString().split('T')[0]}.csv`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)
  } catch (error) {
    console.error('Failed to export payments:', error)
  }
}

const viewReceipt = async (paymentId: string): Promise<void> => {
  try {
    const receipt = await getPaymentReceipt(paymentId)
    // Show receipt in modal or new tab
    console.log('Show receipt:', receipt)
  } catch (error) {
    console.error('Failed to view receipt:', error)
  }
}

const viewPaymentDetails = (paymentId: string): void => {
  router.push({ name: 'renter-payment-details', params: { id: paymentId } })
}

const downloadReceipt = async (paymentId: string): Promise<void> => {
  try {
    await downloadReceiptApi(paymentId)
  } catch (error) {
    console.error('Failed to download receipt:', error)
  }
}

// Pagination methods
const goToPage = async (page: number): Promise<void> => {
  if (page !== filters.value.page && page >= 1 && page <= pagination.value.total_pages) {
    filters.value.page = page
    await fetchPaymentHistory(filters.value)
  }
}

const previousPage = async (): Promise<void> => {
  if (filters.value.page > 1) {
    await goToPage(filters.value.page - 1)
  }
}

const nextPage = async (): Promise<void> => {
  if (filters.value.page < pagination.value.total_pages) {
    await goToPage(filters.value.page + 1)
  }
}

// Watchers for auto-filtering
watch(() => filters.value.date_from, () => {
  if (filters.value.date_from) {
    applyFilters()
  }
}, { debounce: 500 })

watch(() => filters.value.date_to, () => {
  if (filters.value.date_to) {
    applyFilters()
  }
}, { debounce: 500 })

// Lifecycle
onMounted(async () => {
  await fetchPaymentHistory(filters.value)
})
</script>

<style scoped>
.renter-payment-history {
  min-height: 100vh;
}

/* Loading animation */
@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.animate-spin {
  animation: spin 1s linear infinite;
}

/* Responsive adjustments */
@media (max-width: 768px) {
  .renter-payment-history {
    padding: 1rem;
  }
  
  .grid.grid-cols-1.md\\:grid-cols-4 {
    grid-template-columns: 1fr;
  }
  
  .flex.space-x-3 {
    flex-direction: column;
    space-x: 0;
    space-y: 0.5rem;
  }
}

/* Hover effects */
.hover\\:bg-gray-50:hover {
  background-color: rgb(249 250 251);
}

.hover\\:bg-blue-700:hover {
  background-color: rgb(29 78 216);
}

/* Focus styles */
button:focus {
  outline: 2px solid rgb(59 130 246);
  outline-offset: 2px;
}
</style>