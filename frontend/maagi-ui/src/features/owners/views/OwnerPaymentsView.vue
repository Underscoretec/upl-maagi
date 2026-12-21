<template>
  <div class="owner-payments-view p-6">
    <!-- Header Section -->
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-2xl font-bold text-gray-900">{{ $t('owner.portal.paymentsTitle') }}</h1>
          <p class="mt-1 text-sm text-gray-500">
            {{ $t('owner.portal.overview') }}
          </p>
        </div>
        <router-link :to="{ name: 'owner-portal-home' }" class="btn-outline">
          {{ $t('owner.portal.backToDashboard') }}
        </router-link>
      </div>
    </div>

    <!-- Summary Cards -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
      <!-- Total Paid -->
      <div class="card p-6 bg-green-50 border border-green-200">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <CheckCircleIcon class="h-10 w-10 text-green-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-500">{{ $t('owner.portal.stats.totalPaid') }}</p>
            <p class="text-2xl font-semibold text-gray-900">{{ formatMoney(totalPaidAmount) }}</p>
          </div>
        </div>
      </div>

      <!-- Pending Payments -->
      <div class="card p-6 bg-yellow-50 border border-yellow-200">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <ClockIcon class="h-10 w-10 text-yellow-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-500">{{ $t('owner.portal.paymentStatuses.pending') }}</p>
            <p class="text-2xl font-semibold text-gray-900">{{ pendingCount }}</p>
          </div>
        </div>
      </div>

      <!-- Overdue Payments -->
      <div class="card p-6 bg-red-50 border border-red-200">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <ExclamationTriangleIcon class="h-10 w-10 text-red-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-500">{{ $t('owner.portal.paymentStatuses.overdue') }}</p>
            <p class="text-2xl font-semibold text-gray-900">{{ formatMoney(totalOverdueAmount) }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Filters & Search -->
    <div class="card mb-6">
      <div class="p-4">
        <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
          <!-- Status Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.portal.filters.status') }}
            </label>
            <select
              v-model="filters.status"
              @change="applyFilters"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              <option value="">{{ $t('owner.portal.filters.allStatuses') }}</option>
              <option value="paid">{{ $t('owner.portal.paymentStatuses.paid') }}</option>
              <option value="pending">{{ $t('owner.portal.paymentStatuses.pending') }}</option>
              <option value="overdue">{{ $t('owner.portal.paymentStatuses.overdue') }}</option>
              <option value="partial">{{ $t('owner.portal.paymentStatuses.partial') }}</option>
            </select>
          </div>

          <!-- Property Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.portal.filters.property') }}
            </label>
            <select
              v-model="filters.property_id"
              @change="applyFilters"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              <option value="">{{ $t('owner.portal.filters.allProperties') }}</option>
              <!-- Properties would be loaded from API -->
            </select>
          </div>

          <!-- Month Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.portal.filters.month') }}
            </label>
            <input
              v-model="filters.month_year"
              type="month"
              @change="applyFilters"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>

          <!-- Clear Filters -->
          <div class="flex items-end">
            <button
              @click="clearFilters"
              class="w-full btn-outline"
            >
              {{ $t('owner.portal.filters.clearFilters') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Payments Table -->
    <div class="card">
      <div class="overflow-x-auto">
        <!-- Loading State -->
        <div v-if="paymentsLoading" class="text-center py-12">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto"></div>
          <p class="text-gray-500 mt-4">{{ $t('owner.portal.loading') }}</p>
        </div>

        <!-- Error State -->
        <div v-else-if="paymentsError" class="text-center py-12">
          <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" />
          <h3 class="text-lg font-medium text-gray-900 mb-2">{{ $t('owner.portal.error') }}</h3>
          <p class="text-sm text-gray-500 mb-4">{{ paymentsError }}</p>
          <button @click="retryFetch" class="btn-primary">
            {{ $t('owner.portal.retry') }}
          </button>
        </div>

        <!-- Payment Records Table -->
        <table v-else-if="payments.length > 0" class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('owner.portal.table.property') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('owner.portal.table.renter') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('owner.portal.table.period') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('owner.portal.table.amount') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('owner.portal.table.status') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('owner.portal.table.leasePeriod') }}
              </th>
              <th scope="col" class="relative px-6 py-3">
                <span class="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr
              v-for="payment in payments"
              :key="payment.id"
              class="hover:bg-gray-50 transition-colors"
            >
              <!-- Property Address -->
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <BuildingOfficeIcon class="h-5 w-5 text-gray-400 mr-2" />
                  <div>
                    <div class="text-sm font-medium text-gray-900">{{ payment.property_address }}</div>
                  </div>
                </div>
              </td>

              <!-- Renter Display Name (Privacy-compliant) -->
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm text-gray-900">{{ titledName(payment.renter_display_name, payment.renter_salutation, t) }}</div>
              </td>

              <!-- Payment Period -->
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm text-gray-900">{{ formatMonthYear(payment.month_year) }}</div>
              </td>

              <!-- Amount -->
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm font-semibold text-gray-900">
                  {{ formatMoney(payment.monthly_rent_amount) }}
                </div>
              </td>

              <!-- Status Badge -->
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="getPaymentStatusBadge(payment.payment_status)"
                >
                  {{ $t(`owner.portal.paymentStatuses.${payment.payment_status}`) }}
                </span>
              </td>

              <!-- Lease Period -->
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm text-gray-500">
                  {{ formatDate(payment.lease_start_date) }} - {{ formatDate(payment.lease_end_date) }}
                </div>
              </td>

              <!-- Actions -->
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                <button
                  @click="viewPaymentDetails(payment)"
                  class="text-blue-600 hover:text-blue-900"
                >
                  {{ $t('owner.portal.table.viewDetails') }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>

        <!-- Empty State -->
        <div v-else class="text-center py-12">
          <CurrencyDollarIcon class="h-16 w-16 text-gray-400 mx-auto mb-4" />
          <h3 class="text-lg font-medium text-gray-900 mb-2">{{ $t('owner.portal.noPayments') }}</h3>
          <p class="text-sm text-gray-500">{{ $t('owner.portal.noPaymentsDesc') }}</p>
        </div>
      </div>

      <!-- Pagination -->
      <div v-if="payments.length > 0" class="px-6 py-4 border-t border-gray-200">
        <div class="flex items-center justify-between">
          <div class="text-sm text-gray-500">
            {{ $t('owner.portal.pagination.showing', { from: (currentPage - 1) * pageSize + 1, to: Math.min(currentPage * pageSize, totalRecords), total: totalRecords }) }}
          </div>
          <div class="flex space-x-2">
            <button
              @click="previousPage"
              :disabled="currentPage === 1"
              class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ $t('owner.portal.pagination.previous') }}
            </button>
            <button
              @click="nextPage"
              :disabled="currentPage >= totalPages"
              class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ $t('owner.portal.pagination.next') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import {
  CurrencyDollarIcon,
  BuildingOfficeIcon,
  CheckCircleIcon,
  ClockIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { useOwnerPortal } from '@/composables/useOwnerPortal'
import type { TenantPaymentStatus, PaymentStatusFilters, PaymentStatus } from '@/types/ownerPortal'
import { formatCalendarDate } from '@/utils/date'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

// Use the Owner Portal composable
const {
  payments,
  overduePayments,
  paymentsLoading,
  paymentsError,
  totalPaidAmount,
  totalOverdueAmount,
  fetchPayments,
  fetchOverduePayments,
  formatMoney
} = useOwnerPortal()

// Filters State
const filters = ref<PaymentStatusFilters>({
  status: (route.query.status as PaymentStatus) || undefined,
  property_id: (route.query.property_id as string) || undefined,
  month_year: (route.query.month_year as string) || undefined
})

// Pagination State
const currentPage = ref(1)
const pageSize = ref(20)
const totalRecords = ref(0)

// Computed Properties
const totalPages = computed(() => Math.ceil(totalRecords.value / pageSize.value))

const pendingCount = computed(() => {
  return payments.value.filter(p => p.payment_status === 'pending').length
})

// Payment Status Badge Styling
const getPaymentStatusBadge = (status: string) => {
  const badgeMap: Record<string, string> = {
    paid: 'bg-green-100 text-green-800',
    pending: 'bg-yellow-100 text-yellow-800',
    overdue: 'bg-red-100 text-red-800',
    partial: 'bg-orange-100 text-orange-800'
  }
  return badgeMap[status] || 'bg-gray-100 text-gray-800'
}

// Date Formatting
const formatDate = (dateString: string) => {
  return formatCalendarDate(dateString, { format: { month: 'short', day: 'numeric', year: 'numeric' } })
}

const formatMonthYear = (monthYear: string) => {
  // Format YYYY-MM to "Month Year" (locale-aware)
  const [year, month] = monthYear.split('-')
  const date = new Date(Date.UTC(parseInt(year), parseInt(month) - 1, 1))
  return formatCalendarDate(date, { format: { month: 'long', year: 'numeric' } })
}

// Filter Methods
const applyFilters = async () => {
  currentPage.value = 1
  await loadPayments()

  // Update URL with current filters
  router.push({
    query: {
      ...route.query,
      status: filters.value.status || undefined,
      property_id: filters.value.property_id || undefined,
      month_year: filters.value.month_year || undefined
    }
  })
}

const clearFilters = async () => {
  filters.value = {
    status: undefined,
    property_id: undefined,
    month_year: undefined
  }
  currentPage.value = 1
  await loadPayments()

  // Clear URL query params
  router.push({ query: {} })
}

// Pagination Methods
const nextPage = async () => {
  if (currentPage.value < totalPages.value) {
    currentPage.value++
    await loadPayments()
  }
}

const previousPage = async () => {
  if (currentPage.value > 1) {
    currentPage.value--
    await loadPayments()
  }
}

// Data Loading
const loadPayments = async () => {
  const filterParams: PaymentStatusFilters = {
    ...filters.value,
    page: currentPage.value,
    limit: pageSize.value
  }

  // Remove empty filter values
  Object.keys(filterParams).forEach(key => {
    if (filterParams[key as keyof PaymentStatusFilters] === '') {
      delete filterParams[key as keyof PaymentStatusFilters]
    }
  })

  const response = await fetchPayments(filterParams)

  // Update total records from API response metadata
  totalRecords.value = response.pagination?.total || payments.value.length
}

const retryFetch = async () => {
  await loadPayments()
}

// View Payment Details
const viewPaymentDetails = (payment: TenantPaymentStatus) => {
  // Navigate to payment detail view or show modal
  console.log('View payment details:', payment)
  // Could implement:
  // router.push({ name: 'owner-payment-detail', params: { id: payment.id } })
  // Or show a modal with detailed payment information
}

// Lifecycle Hooks
onMounted(async () => {
  // Load payments and overdue summary on mount
  await Promise.all([
    loadPayments(),
    fetchOverduePayments()
  ])
})

// Watch for route query changes (e.g., navigation from dashboard with filters)
watch(
  () => route.query,
  (newQuery) => {
    if (newQuery.status !== filters.value.status) {
      filters.value.status = (newQuery.status as PaymentStatus) || undefined
      loadPayments()
    }
  },
  { immediate: false }
)
</script>

<style scoped>
/* Custom styles if needed */
</style>
