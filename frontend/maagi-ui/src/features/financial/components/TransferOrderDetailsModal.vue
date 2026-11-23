<template>
  <div
    v-if="isOpen && transferOrder"
    class="fixed inset-0 z-50 overflow-y-auto"
    aria-labelledby="modal-title"
    role="dialog"
    aria-modal="true"
  >
    <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0">
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        aria-hidden="true"
        @click="closeModal"
      ></div>
      
      <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>
      
      <div class="inline-block w-full max-w-6xl transform overflow-hidden rounded-lg bg-white px-4 pb-4 pt-5 text-left align-bottom shadow-xl transition-all sm:my-8 sm:p-6 sm:align-middle">
        <div class="flex items-center justify-between mb-6">
          <div>
            <h3 id="modal-title" class="text-lg font-semibold leading-6 text-gray-900">
              Transfer Order: {{ transferOrder.orderNumber }}
            </h3>
            <div class="mt-1 flex items-center space-x-4 text-sm text-gray-500">
              <span>Created {{ formatTimestampLocal(transferOrder.createdAt) }}</span>
              <span>•</span>
              <span>{{ transferOrder.paymentCount }} payments</span>
              <span>•</span>
              <span :class="getStatusBadgeClass(transferOrder.status)">
                {{ getStatusLabel(transferOrder.status) }}
              </span>
            </div>
          </div>
          
          <div class="flex items-center space-x-2">
            <button
              v-if="transferOrder.transferOrderPdf"
              @click="downloadPdf"
              class="inline-flex items-center rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
            >
              <svg class="-ml-0.5 mr-1.5 h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
              </svg>
              Download PDF
            </button>
            
            <button
              @click="closeModal"
              class="rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50"
            >
              Close
            </button>
          </div>
        </div>

        <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <!-- Transfer Order Summary -->
          <div class="lg:col-span-1">
            <div class="bg-gray-50 rounded-lg p-4 space-y-4">
              <div>
                <h4 class="font-medium text-gray-900 mb-3">Order Summary</h4>
                <div class="space-y-2 text-sm">
                  <div class="flex justify-between">
                    <span class="text-gray-600">Order Number:</span>
                    <span class="font-medium">{{ transferOrder.orderNumber }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-gray-600">Batch ID:</span>
                    <span class="font-mono text-xs">{{ transferOrder.batchId }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-gray-600">Total Amount:</span>
                    <span class="font-semibold text-lg">{{ formatMoney(transferOrder.totalAmount) }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-gray-600">Payment Count:</span>
                    <span class="font-medium">{{ transferOrder.paymentCount }}</span>
                  </div>
                  <div v-if="transferOrder.processingFee" class="flex justify-between">
                    <span class="text-gray-600">Processing Fee:</span>
                    <span class="text-red-600">{{ formatMoney(transferOrder.processingFee) }}</span>
                  </div>
                </div>
              </div>

              <div class="border-t border-gray-200 pt-4">
                <h5 class="font-medium text-gray-900 mb-2">Dates</h5>
                <div class="space-y-2 text-sm">
                  <div class="flex justify-between">
                    <span class="text-gray-600">Scheduled:</span>
                    <span>{{ formatDate(transferOrder.scheduledDate) }}</span>
                  </div>
                  <div v-if="transferOrder.executionDate" class="flex justify-between">
                    <span class="text-gray-600">Executed:</span>
                    <span>{{ formatDate(transferOrder.executionDate) }}</span>
                  </div>
                  <div v-if="transferOrder.approvedAt" class="flex justify-between">
                    <span class="text-gray-600">Approved:</span>
                    <span>{{ formatTimestampLocal(transferOrder.approvedAt) }}</span>
                  </div>
                </div>
              </div>

              <div class="border-t border-gray-200 pt-4">
                <h5 class="font-medium text-gray-900 mb-2">Personnel</h5>
                <div class="space-y-2 text-sm">
                  <div class="flex justify-between">
                    <span class="text-gray-600">Prepared by:</span>
                    <span>{{ transferOrder.preparedBy }}</span>
                  </div>
                  <div v-if="transferOrder.approvedBy" class="flex justify-between">
                    <span class="text-gray-600">Approved by:</span>
                    <span>{{ transferOrder.approvedBy }}</span>
                  </div>
                </div>
              </div>

              <div v-if="transferOrder.bankReference" class="border-t border-gray-200 pt-4">
                <h5 class="font-medium text-gray-900 mb-2">Bank Information</h5>
                <div class="text-sm">
                  <div class="flex justify-between">
                    <span class="text-gray-600">Reference:</span>
                    <span class="font-mono text-xs">{{ transferOrder.bankReference }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Payment Details -->
          <div class="lg:col-span-2 space-y-6">
            <div>
              <h4 class="font-medium text-gray-900 mb-4">Payment Details</h4>
              <div class="bg-white ring-1 ring-gray-300 rounded-lg overflow-hidden">
                <table class="min-w-full">
                  <thead class="bg-gray-50">
                    <tr>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Owner</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Bank Account</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Amount</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Status</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Reference</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-gray-200">
                    <tr v-for="payment in transferOrder.payments" :key="payment.id" class="hover:bg-gray-50">
                      <td class="px-4 py-3">
                        <div class="text-sm font-medium text-gray-900">{{ getOwnerName(payment.ownerId) }}</div>
                        <div class="text-xs text-gray-500">{{ payment.ownerId }}</div>
                      </td>
                      <td class="px-4 py-3">
                        <div class="text-sm text-gray-900">{{ payment.bankAccount.bankName }}</div>
                        <div class="text-xs text-gray-500 font-mono">{{ maskAccountNumber(payment.bankAccount.accountNumber) }}</div>
                      </td>
                      <td class="px-4 py-3 text-sm text-gray-900">
                        {{ formatMoney(payment.netAmount) }}
                      </td>
                      <td class="px-4 py-3">
                        <span :class="getPaymentStatusBadgeClass(payment.status, transferOrder.failedPayments.includes(payment.id))">
                          {{ getPaymentStatusLabel(payment.status, transferOrder.failedPayments.includes(payment.id)) }}
                        </span>
                      </td>
                      <td class="px-4 py-3 text-xs text-gray-500 font-mono">
                        {{ payment.transferReference || '-' }}
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- Failed Payments (if any) -->
            <div v-if="transferOrder.failedPayments.length > 0">
              <h4 class="font-medium text-gray-900 mb-4 flex items-center">
                <svg class="h-5 w-5 text-red-500 mr-2" viewBox="0 0 20 20" fill="currentColor">
                  <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.28 7.22a.75.75 0 00-1.06 1.06L8.94 10l-1.72 1.72a.75.75 0 101.06 1.06L10 11.06l1.72 1.72a.75.75 0 101.06-1.06L11.06 10l1.72-1.72a.75.75 0 00-1.06-1.06L10 8.94 8.28 7.22z" clip-rule="evenodd" />
                </svg>
                Failed Payments ({{ transferOrder.failedPayments.length }})
              </h4>
              
              <div class="rounded-md bg-red-50 p-4">
                <div class="text-sm text-red-800">
                  <p class="mb-2">The following payments failed during processing:</p>
                  <ul class="list-disc list-inside space-y-1">
                    <li v-for="failedId in transferOrder.failedPayments" :key="failedId">
                      Payment ID: <span class="font-mono">{{ failedId }}</span>
                    </li>
                  </ul>
                  <div v-if="transferOrder.errorMessage" class="mt-3 p-3 bg-red-100 rounded border-l-4 border-red-400">
                    <p class="font-medium">Error Details:</p>
                    <p class="mt-1">{{ transferOrder.errorMessage }}</p>
                  </div>
                </div>
              </div>
            </div>

            <!-- Status Timeline -->
            <div>
              <h4 class="font-medium text-gray-900 mb-4">Status Timeline</h4>
              <div class="bg-gray-50 rounded-lg p-4">
                <div class="space-y-3">
                  <div class="flex items-center space-x-3">
                    <div class="flex-shrink-0">
                      <div class="h-2 w-2 bg-blue-600 rounded-full"></div>
                    </div>
                    <div class="text-sm">
                      <span class="font-medium text-gray-900">Created</span>
                      <span class="text-gray-500 ml-2">{{ formatTimestampLocal(transferOrder.createdAt) }}</span>
                      <span class="text-gray-400 ml-1">by {{ transferOrder.preparedBy }}</span>
                    </div>
                  </div>

                  <div v-if="transferOrder.approvedAt" class="flex items-center space-x-3">
                    <div class="flex-shrink-0">
                      <div class="h-2 w-2 bg-green-600 rounded-full"></div>
                    </div>
                    <div class="text-sm">
                      <span class="font-medium text-gray-900">Approved</span>
                      <span class="text-gray-500 ml-2">{{ formatTimestampLocal(transferOrder.approvedAt) }}</span>
                      <span v-if="transferOrder.approvedBy" class="text-gray-400 ml-1">by {{ transferOrder.approvedBy }}</span>
                    </div>
                  </div>
                  
                  <div v-if="transferOrder.executionDate" class="flex items-center space-x-3">
                    <div class="flex-shrink-0">
                      <div :class="transferOrder.status === 'COMPLETED' ? 'bg-emerald-600' : transferOrder.status === 'FAILED' ? 'bg-red-600' : 'bg-yellow-600'" class="h-2 w-2 rounded-full"></div>
                    </div>
                    <div class="text-sm">
                      <span class="font-medium text-gray-900">{{ transferOrder.status === 'COMPLETED' ? 'Completed' : transferOrder.status === 'FAILED' ? 'Failed' : 'Processed' }}</span>
                      <span class="text-gray-500 ml-2">{{ formatDate(transferOrder.executionDate) }}</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- Documents -->
            <div v-if="transferOrder.transferOrderPdf || transferOrder.bankReceiptPdf">
              <h4 class="font-medium text-gray-900 mb-4">Documents</h4>
              <div class="bg-gray-50 rounded-lg p-4">
                <div class="space-y-2">
                  <div v-if="transferOrder.transferOrderPdf" class="flex items-center justify-between">
                    <div class="flex items-center">
                      <svg class="h-5 w-5 text-red-500 mr-2" viewBox="0 0 20 20" fill="currentColor">
                        <path fill-rule="evenodd" d="M4 4a2 2 0 012-2h4.586A2 2 0 0112 2.586L15.414 6A2 2 0 0116 7.414V16a2 2 0 01-2 2H6a2 2 0 01-2-2V4z" clip-rule="evenodd" />
                      </svg>
                      <span class="text-sm font-medium text-gray-900">Transfer Order PDF</span>
                    </div>
                    <button
                      @click="window.open(transferOrder.transferOrderPdf, '_blank')"
                      class="text-blue-600 hover:text-blue-800 text-sm"
                    >
                      Download
                    </button>
                  </div>
                  
                  <div v-if="transferOrder.bankReceiptPdf" class="flex items-center justify-between">
                    <div class="flex items-center">
                      <svg class="h-5 w-5 text-green-500 mr-2" viewBox="0 0 20 20" fill="currentColor">
                        <path fill-rule="evenodd" d="M4 4a2 2 0 012-2h4.586A2 2 0 0112 2.586L15.414 6A2 2 0 0116 7.414V16a2 2 0 01-2 2H6a2 2 0 01-2-2V4z" clip-rule="evenodd" />
                      </svg>
                      <span class="text-sm font-medium text-gray-900">Bank Receipt PDF</span>
                    </div>
                    <button
                      @click="window.open(transferOrder.bankReceiptPdf, '_blank')"
                      class="text-blue-600 hover:text-blue-800 text-sm"
                    >
                      Download
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate, formatTimestamp } from '@/utils/date'
import type { TransferOrder, TransferOrderStatus, OwnerPaymentStatus } from '@/types/ownerFinancial'

interface Props {
  isOpen: boolean
  transferOrder: TransferOrder | null
}

interface Emits {
  (e: 'close'): void
}

defineProps<Props>()
const emit = defineEmits<Emits>()

const { locale } = useI18n()

// Calendar dates (scheduled/execution dates stored as date-only)
const formatDate = (dateString: string | null | undefined) => {
  return formatCalendarDate(dateString, { locale: locale.value })
}

// Real instants (created_at, approved_at — shown in viewer's local time)
const formatTimestampLocal = (dateString: string | null | undefined) => {
  return formatTimestamp(dateString, { locale: locale.value })
}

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

const getOwnerName = (ownerId: string) => {
  // Mock data - in real implementation, this would be fetched from store
  const owners: Record<string, string> = {
    '1': 'Jean Dupont',
    '2': 'Marie Martin',
    '3': 'Pierre Bernard',
    '4': 'Sophie Dubois',
    '5': 'Antoine Thomas'
  }
  return owners[ownerId] || `Owner ${ownerId}`
}

const maskAccountNumber = (accountNumber: string) => {
  if (accountNumber.length <= 4) return accountNumber
  return '*'.repeat(accountNumber.length - 4) + accountNumber.slice(-4)
}

const getPaymentStatusLabel = (status: OwnerPaymentStatus, isFailed: boolean) => {
  if (isFailed) return 'Failed'
  
  const labels: Record<OwnerPaymentStatus, string> = {
    PENDING: 'Pending',
    SCHEDULED: 'Scheduled',
    IN_PROGRESS: 'In Progress',
    COMPLETED: 'Completed',
    FAILED: 'Failed',
    DISPUTED: 'Disputed',
    CANCELLED: 'Cancelled'
  }
  return labels[status]
}

const getPaymentStatusBadgeClass = (status: OwnerPaymentStatus, isFailed: boolean) => {
  const baseClasses = 'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium'
  
  if (isFailed) {
    return `${baseClasses} bg-red-100 text-red-800`
  }
  
  const statusClasses: Record<OwnerPaymentStatus, string> = {
    PENDING: 'bg-yellow-100 text-yellow-800',
    SCHEDULED: 'bg-blue-100 text-blue-800',
    IN_PROGRESS: 'bg-purple-100 text-purple-800',
    COMPLETED: 'bg-green-100 text-green-800',
    FAILED: 'bg-red-100 text-red-800',
    DISPUTED: 'bg-orange-100 text-orange-800',
    CANCELLED: 'bg-gray-100 text-gray-800'
  }
  
  return `${baseClasses} ${statusClasses[status]}`
}

const downloadPdf = () => {
  // Implementation would open PDF in new tab or download
  console.log('Downloading transfer order PDF...')
}

const closeModal = () => {
  emit('close')
}
</script>