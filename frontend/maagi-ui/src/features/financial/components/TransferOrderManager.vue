<template>
  <div class="bg-white shadow rounded-lg">
    <div class="px-4 py-5 sm:p-6">
      <div class="flex items-center justify-between mb-6">
        <div>
          <h3 class="text-lg font-medium leading-6 text-gray-900">Transfer Order Management</h3>
          <p class="mt-1 text-sm text-gray-500">Manage bank transfer orders for owner payments</p>
        </div>
        <div class="flex space-x-2">
          <button
            @click="showCreateModal = true"
            class="inline-flex items-center rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
          >
            <svg class="-ml-0.5 mr-1.5 h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
              <path d="M10.75 4.75a.75.75 0 00-1.5 0v4.5h-4.5a.75.75 0 000 1.5h4.5v4.5a.75.75 0 001.5 0v-4.5h4.5a.75.75 0 000-1.5h-4.5v-4.5z" />
            </svg>
            Create Transfer Order
          </button>
        </div>
      </div>

      <!-- Filters -->
      <div class="mb-6">
        <div class="flex flex-wrap gap-4">
          <div>
            <label for="status-filter" class="block text-sm font-medium text-gray-700 mb-1">Status</label>
            <select
              id="status-filter"
              v-model="filters.status"
              class="block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-blue-600 sm:text-sm sm:leading-6"
            >
              <option value="">All statuses</option>
              <option value="DRAFT">Draft</option>
              <option value="PENDING_APPROVAL">Pending Approval</option>
              <option value="APPROVED">Approved</option>
              <option value="SUBMITTED">Submitted</option>
              <option value="PROCESSING">Processing</option>
              <option value="COMPLETED">Completed</option>
              <option value="PARTIALLY_FAILED">Partially Failed</option>
              <option value="FAILED">Failed</option>
              <option value="CANCELLED">Cancelled</option>
            </select>
          </div>
          
          <div>
            <label for="date-from" class="block text-sm font-medium text-gray-700 mb-1">From Date</label>
            <input
              id="date-from"
              v-model="filters.dateFrom"
              type="date"
              class="block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-blue-600 sm:text-sm sm:leading-6"
            />
          </div>
          
          <div>
            <label for="date-to" class="block text-sm font-medium text-gray-700 mb-1">To Date</label>
            <input
              id="date-to"
              v-model="filters.dateTo"
              type="date"
              class="block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-blue-600 sm:text-sm sm:leading-6"
            />
          </div>

          <div class="flex items-end">
            <button
              @click="loadTransferOrders"
              :disabled="loading"
              class="inline-flex items-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600 disabled:opacity-50"
            >
              <svg v-if="loading" class="animate-spin -ml-1 mr-2 h-4 w-4 text-gray-500" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="m15.84 3.13a.5.5 0 0 1 .69-.13l2.83 2.46a.5.5 0 0 1-.13.82l-6.19 3.31a1 1 0 0 1-1.06-.1L9 7.34a.5.5 0 0 1 .1-.8l6.74-3.4z"></path>
              </svg>
              Refresh
            </button>
          </div>
        </div>
      </div>

      <!-- Summary Cards -->
      <div v-if="summary" class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4 mb-6">
        <div class="bg-white overflow-hidden shadow rounded-lg border border-gray-200">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <div class="w-8 h-8 bg-blue-100 rounded-md flex items-center justify-center">
                  <svg class="w-5 h-5 text-blue-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                  </svg>
                </div>
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 truncate">Total Orders</dt>
                  <dd class="text-lg font-medium text-gray-900">{{ summary.totalOrders }}</dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <div class="bg-white overflow-hidden shadow rounded-lg border border-gray-200">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <div class="w-8 h-8 bg-green-100 rounded-md flex items-center justify-center">
                  <svg class="w-5 h-5 text-green-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1" />
                  </svg>
                </div>
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 truncate">Total Amount</dt>
                  <dd class="text-lg font-medium text-gray-900">{{ formatMoney(summary.totalAmount) }}</dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <div class="bg-white overflow-hidden shadow rounded-lg border border-gray-200">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <div class="w-8 h-8 bg-yellow-100 rounded-md flex items-center justify-center">
                  <svg class="w-5 h-5 text-yellow-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                </div>
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 truncate">Pending Approval</dt>
                  <dd class="text-lg font-medium text-gray-900">{{ summary.pendingApproval }}</dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <div class="bg-white overflow-hidden shadow rounded-lg border border-gray-200">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <div class="w-8 h-8 bg-purple-100 rounded-md flex items-center justify-center">
                  <svg class="w-5 h-5 text-purple-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />
                  </svg>
                </div>
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 truncate">Processing</dt>
                  <dd class="text-lg font-medium text-gray-900">{{ summary.processing }}</dd>
                </dl>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div v-if="error" class="mb-4 rounded-md bg-red-50 p-4">
        <div class="flex">
          <svg class="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
            <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.28 7.22a.75.75 0 00-1.06 1.06L8.94 10l-1.72 1.72a.75.75 0 101.06 1.06L10 11.06l1.72 1.72a.75.75 0 101.06-1.06L11.06 10l1.72-1.72a.75.75 0 00-1.06-1.06L10 8.94 8.28 7.22z" clip-rule="evenodd" />
          </svg>
          <div class="ml-3">
            <h3 class="text-sm font-medium text-red-800">Error</h3>
            <p class="mt-1 text-sm text-red-700">{{ error }}</p>
          </div>
        </div>
      </div>

      <div v-if="loading && transferOrders.length === 0" class="flex justify-center py-12">
        <div class="text-center">
          <svg class="animate-spin h-8 w-8 text-blue-600 mx-auto mb-2" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="m15.84 3.13a.5.5 0 0 1 .69-.13l2.83 2.46a.5.5 0 0 1-.13.82l-6.19 3.31a1 1 0 0 1-1.06-.1L9 7.34a.5.5 0 0 1 .1-.8l6.74-3.4z"></path>
          </svg>
          <p class="text-sm text-gray-500">Loading transfer orders...</p>
        </div>
      </div>

      <div v-else-if="transferOrders.length === 0" class="text-center py-12">
        <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9 12h3.75M9 15h3.75M9 18h3.75m3-18v18a2.25 2.25 0 01-2.25 2.25H4.5A2.25 2.25 0 012.25 18V3.75A2.25 2.25 0 014.5 1.5h9.75a.75.75 0 01.53.22L16.06 3.5z" />
        </svg>
        <h3 class="mt-2 text-sm font-semibold text-gray-900">No transfer orders found</h3>
        <p class="mt-1 text-sm text-gray-500">Get started by creating your first transfer order.</p>
        <div class="mt-6">
          <button
            @click="showCreateModal = true"
            class="inline-flex items-center rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
          >
            <svg class="-ml-0.5 mr-1.5 h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
              <path d="M10.75 4.75a.75.75 0 00-1.5 0v4.5h-4.5a.75.75 0 000 1.5h4.5v4.5a.75.75 0 001.5 0v-4.5h4.5a.75.75 0 000-1.5h-4.5v-4.5z" />
            </svg>
            Create Transfer Order
          </button>
        </div>
      </div>

      <div v-else class="overflow-hidden shadow ring-1 ring-black ring-opacity-5 md:rounded-lg">
        <table class="min-w-full divide-y divide-gray-300">
          <thead class="bg-gray-50">
            <tr>
              <th scope="col" class="py-3.5 pl-4 pr-3 text-left text-xs font-medium uppercase tracking-wide text-gray-500 sm:pl-6">
                Order Details
              </th>
              <th scope="col" class="px-3 py-3.5 text-left text-xs font-medium uppercase tracking-wide text-gray-500">
                Batch Info
              </th>
              <th scope="col" class="px-3 py-3.5 text-left text-xs font-medium uppercase tracking-wide text-gray-500">
                Payment Summary
              </th>
              <th scope="col" class="px-3 py-3.5 text-left text-xs font-medium uppercase tracking-wide text-gray-500">
                Status
              </th>
              <th scope="col" class="px-3 py-3.5 text-left text-xs font-medium uppercase tracking-wide text-gray-500">
                Actions
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-200 bg-white">
            <tr v-for="order in transferOrders" :key="order.id" class="hover:bg-gray-50">
              <td class="whitespace-nowrap py-4 pl-4 pr-3 text-sm sm:pl-6">
                <div class="font-medium text-gray-900">{{ order.orderNumber }}</div>
                <div class="text-gray-500">Created {{ formatDateTimestamp(order.createdAt) }}</div>
                <div v-if="order.scheduledDate" class="text-gray-500 text-xs">
                  Scheduled: {{ formatDate(order.scheduledDate) }}
                </div>
              </td>
              
              <td class="px-3 py-4 text-sm text-gray-900">
                <div class="font-medium">{{ order.batchId }}</div>
                <div class="text-gray-500">{{ order.paymentCount }} payments</div>
                <div v-if="order.bankReference" class="text-gray-500 text-xs font-mono">
                  Ref: {{ order.bankReference }}
                </div>
              </td>
              
              <td class="px-3 py-4 text-sm">
                <div class="font-medium text-gray-900">{{ formatMoney(order.totalAmount) }}</div>
                <div v-if="order.processingFee" class="text-gray-500 text-xs">
                  Fee: {{ formatMoney(order.processingFee) }}
                </div>
                <div v-if="order.failedPayments.length > 0" class="text-red-600 text-xs">
                  {{ order.failedPayments.length }} failed
                </div>
              </td>
              
              <td class="whitespace-nowrap px-3 py-4 text-sm">
                <span :class="getStatusBadgeClass(order.status)">
                  {{ getStatusLabel(order.status) }}
                </span>
                <div v-if="order.executionDate" class="text-gray-500 text-xs">
                  {{ formatDate(order.executionDate) }}
                </div>
              </td>
              
              <td class="whitespace-nowrap px-3 py-4 text-sm font-medium">
                <div class="flex items-center space-x-2">
                  <button
                    @click="viewOrderDetails(order)"
                    class="text-blue-600 hover:text-blue-900"
                    title="View Details"
                  >
                    <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                    </svg>
                  </button>
                  
                  <button
                    v-if="canApprove(order.status)"
                    @click="approveOrder(order)"
                    :disabled="processing.includes(order.id)"
                    class="text-green-600 hover:text-green-900 disabled:opacity-50"
                    title="Approve Order"
                  >
                    <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
                    </svg>
                  </button>
                  
                  <button
                    v-if="canSubmit(order.status)"
                    @click="submitOrder(order)"
                    :disabled="processing.includes(order.id)"
                    class="text-purple-600 hover:text-purple-900 disabled:opacity-50"
                    title="Submit to Bank"
                  >
                    <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 19l9 2-9-18-9 18 9-2zm0 0v-8" />
                    </svg>
                  </button>
                  
                  <button
                    v-if="order.transferOrderPdf"
                    @click="downloadOrderPdf(order)"
                    class="text-gray-600 hover:text-gray-900"
                    title="Download PDF"
                  >
                    <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                    </svg>
                  </button>
                  
                  <button
                    v-if="canCancel(order.status)"
                    @click="cancelOrder(order)"
                    :disabled="processing.includes(order.id)"
                    class="text-red-600 hover:text-red-900 disabled:opacity-50"
                    title="Cancel Order"
                  >
                    <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                    </svg>
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="transferOrders.length > 0" class="mt-6 flex items-center justify-between">
        <div class="text-sm text-gray-700">
          Showing {{ transferOrders.length }} transfer orders
        </div>
        
        <div class="flex items-center space-x-2">
          <button
            class="relative inline-flex items-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
          >
            Previous
          </button>
          <button
            class="relative ml-3 inline-flex items-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
          >
            Next
          </button>
        </div>
      </div>
    </div>

    <!-- Create Transfer Order Modal -->
    <CreateTransferOrderModal
      :isOpen="showCreateModal"
      @close="showCreateModal = false"
      @created="onOrderCreated"
    />

    <!-- Order Details Modal -->
    <TransferOrderDetailsModal
      :isOpen="showDetailsModal"
      :transferOrder="selectedOrder"
      @close="showDetailsModal = false"
    />
  </div>
</template>

<script setup lang="ts">
import { confirmDialog } from '@/composables/useConfirmDialog'
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useOwnerFinancialStore } from '@/stores/ownerFinancial'
import { formatMoney, getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate, formatDateTime as _formatDateTime } from '@/utils/date'
import CreateTransferOrderModal from './CreateTransferOrderModal.vue'
import TransferOrderDetailsModal from './TransferOrderDetailsModal.vue'
import type { TransferOrder, TransferOrderStatus } from '@/types/ownerFinancial'

const { locale, t } = useI18n()
const financialStore = useOwnerFinancialStore()

const loading = ref(false)
const error = ref<string | null>(null)
const processing = ref<string[]>([])
const showCreateModal = ref(false)
const showDetailsModal = ref(false)
const selectedOrder = ref<TransferOrder | null>(null)

const filters = ref({
  status: '' as TransferOrderStatus | '',
  dateFrom: '',
  dateTo: ''
})

const transferOrders = computed(() => financialStore.transferOrders)

const summary = computed(() => {
  if (transferOrders.value.length === 0) return null
  
  return {
    totalOrders: transferOrders.value.length,
    totalAmount: transferOrders.value.reduce((sum, order) => ({
      amount: sum.amount + order.totalAmount.amount,
      currency: order.totalAmount.currency
    }), { amount: 0, currency: getDefaultCurrency() }),
    pendingApproval: transferOrders.value.filter(o => o.status === 'PENDING_APPROVAL').length,
    processing: transferOrders.value.filter(o => ['PROCESSING', 'SUBMITTED'].includes(o.status)).length
  }
})

watch(filters, () => {
  loadTransferOrders()
}, { deep: true })

onMounted(() => {
  loadTransferOrders()
})

const loadTransferOrders = async () => {
  try {
    loading.value = true
    error.value = null
    await financialStore.fetchTransferOrders(filters.value)
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to load transfer orders'
  } finally {
    loading.value = false
  }
}

const formatDate = (dateString: string | null | undefined) => {
  return formatCalendarDate(dateString, { locale: locale.value })
}

const formatDateTimestamp = (dateString: string | null | undefined) => _formatDateTime(dateString, locale.value)

const getStatusLabel = (status: TransferOrderStatus) => {
  const labels: Record<TransferOrderStatus, string> = {
    DRAFT: 'Draft',
    PENDING_APPROVAL: 'Pending Approval',
    APPROVED: 'Approved',
    SUBMITTED: 'Submitted',
    PROCESSING: 'Processing',
    COMPLETED: 'Completed',
    PARTIALLY_FAILED: 'Partially Failed',
    FAILED: 'Failed',
    CANCELLED: 'Cancelled'
  }
  return labels[status]
}

const getStatusBadgeClass = (status: TransferOrderStatus) => {
  const baseClasses = 'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium'
  
  const statusClasses: Record<TransferOrderStatus, string> = {
    DRAFT: 'bg-gray-100 text-gray-800',
    PENDING_APPROVAL: 'bg-yellow-100 text-yellow-800',
    APPROVED: 'bg-blue-100 text-blue-800',
    SUBMITTED: 'bg-purple-100 text-purple-800',
    PROCESSING: 'bg-indigo-100 text-indigo-800',
    COMPLETED: 'bg-green-100 text-green-800',
    PARTIALLY_FAILED: 'bg-orange-100 text-orange-800',
    FAILED: 'bg-red-100 text-red-800',
    CANCELLED: 'bg-gray-100 text-gray-800'
  }
  
  return `${baseClasses} ${statusClasses[status]}`
}

const canApprove = (status: TransferOrderStatus) => {
  return status === 'PENDING_APPROVAL'
}

const canSubmit = (status: TransferOrderStatus) => {
  return status === 'APPROVED'
}

const canCancel = (status: TransferOrderStatus) => {
  return ['DRAFT', 'PENDING_APPROVAL', 'APPROVED'].includes(status)
}

const viewOrderDetails = (order: TransferOrder) => {
  selectedOrder.value = order
  showDetailsModal.value = true
}

const approveOrder = async (order: TransferOrder) => {
  try {
    processing.value.push(order.id)
    await financialStore.approveTransferOrder(order.id)
    await loadTransferOrders()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to approve order'
  } finally {
    processing.value = processing.value.filter(id => id !== order.id)
  }
}

const submitOrder = async (order: TransferOrder) => {
  try {
    processing.value.push(order.id)
    await financialStore.submitTransferOrder(order.id)
    await loadTransferOrders()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to submit order'
  } finally {
    processing.value = processing.value.filter(id => id !== order.id)
  }
}

const cancelOrder = async (order: TransferOrder) => {
  if (await confirmDialog({ message: t('common.confirmDialog.cancelTransferOrder', { number: order.orderNumber }), tone: 'danger', confirmLabel: t('common.confirmDialog.cancelTransferOrderConfirm') })) {
    try {
      processing.value.push(order.id)
      await financialStore.cancelTransferOrder(order.id)
      await loadTransferOrders()
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to cancel order'
    } finally {
      processing.value = processing.value.filter(id => id !== order.id)
    }
  }
}

const downloadOrderPdf = (order: TransferOrder) => {
  if (order.transferOrderPdf) {
    window.open(order.transferOrderPdf, '_blank')
  }
}

const onOrderCreated = () => {
  loadTransferOrders()
}
</script>