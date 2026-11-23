<template>
  <div
    v-if="isOpen"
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
      
      <div class="inline-block w-full max-w-2xl transform overflow-hidden rounded-lg bg-white px-4 pb-4 pt-5 text-left align-bottom shadow-xl transition-all sm:my-8 sm:p-6 sm:align-middle">
        <div class="mb-4">
          <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-purple-100">
            <svg class="h-6 w-6 text-purple-600" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" d="M19.5 14.25v-2.625a3.375 3.375 0 00-3.375-3.375h-1.5A1.125 1.125 0 0113.5 7.125v-1.5a3.375 3.375 0 00-3.375-3.375H8.25m.75 12l3 3m0 0l3-3m-3 3v-6m-1.06-9.75L7.5 3a2.25 2.25 0 00-1.8.9L2.7 6.9a2.25 2.25 0 001.8 3.6h1.093c.488 0 .924-.24 1.188-.618l1.5-2.142a.75.75 0 011.233 0l.985 1.407a.75.75 0 00.613.324H12" />
            </svg>
          </div>
          <div class="mt-3 text-center sm:mt-5">
            <h3 id="modal-title" class="text-lg font-semibold leading-6 text-gray-900">
              Create Transfer Order
            </h3>
            <div class="mt-2">
              <p class="text-sm text-gray-500">
                Create a new bank transfer order from payment batch
              </p>
            </div>
          </div>
        </div>

        <form @submit.prevent="createTransferOrder" class="space-y-6">
          <div>
            <label for="batch-select" class="block text-sm font-medium leading-6 text-gray-900">
              Payment Batch *
            </label>
            <select
              id="batch-select"
              v-model="form.batchId"
              required
              class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-blue-600 sm:text-sm sm:leading-6"
            >
              <option value="">Select a payment batch</option>
              <option v-for="batch in availableBatches" :key="batch.id" :value="batch.id">
                {{ batch.scheduleType === 'PAYMENT_11' ? '11th Payment' : '20th Payment' }} - 
                {{ formatDate(batch.batchDate) }} 
                ({{ batch.totalOwners }} owners, {{ formatMoney(batch.totalAmount) }})
              </option>
            </select>
            <p class="mt-1 text-xs text-gray-500">
              Only batches with status 'READY' are available for transfer orders
            </p>
          </div>

          <div v-if="selectedBatch">
            <div class="rounded-md bg-blue-50 p-4">
              <h4 class="text-sm font-medium text-blue-900 mb-2">Batch Summary</h4>
              <div class="grid grid-cols-2 gap-4 text-sm">
                <div>
                  <span class="text-blue-700">Total Owners:</span>
                  <span class="font-medium text-blue-900 ml-1">{{ selectedBatch.totalOwners }}</span>
                </div>
                <div>
                  <span class="text-blue-700">Total Amount:</span>
                  <span class="font-medium text-blue-900 ml-1">{{ formatMoney(selectedBatch.totalAmount) }}</span>
                </div>
                <div>
                  <span class="text-blue-700">Successful Payments:</span>
                  <span class="font-medium text-blue-900 ml-1">{{ selectedBatch.successfulPayments }}</span>
                </div>
                <div>
                  <span class="text-blue-700">Failed Payments:</span>
                  <span class="font-medium text-blue-900 ml-1">{{ selectedBatch.failedPayments }}</span>
                </div>
              </div>
            </div>
          </div>

          <div>
            <label for="scheduled-date" class="block text-sm font-medium leading-6 text-gray-900">
              Scheduled Execution Date *
            </label>
            <input
              id="scheduled-date"
              v-model="form.scheduledDate"
              type="date"
              required
              :min="minDate"
              class="mt-2 block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
            />
            <p class="mt-1 text-xs text-gray-500">
              Date when the bank should execute the transfer
            </p>
          </div>

          <div class="grid grid-cols-2 gap-4">
            <div>
              <label for="prepared-by" class="block text-sm font-medium leading-6 text-gray-900">
                Prepared By *
              </label>
              <input
                id="prepared-by"
                v-model="form.preparedBy"
                type="text"
                required
                class="mt-2 block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                placeholder="Enter your name"
              />
            </div>

            <div>
              <label for="processing-fee" class="block text-sm font-medium leading-6 text-gray-900">
                Processing Fee
              </label>
              <div class="relative mt-2 rounded-md shadow-sm">
                <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
                  <span class="text-gray-500 sm:text-sm">€</span>
                </div>
                <input
                  id="processing-fee"
                  v-model.number="processingFeeAmount"
                  type="number"
                  min="0"
                  step="0.01"
                  class="block w-full rounded-md border-0 py-1.5 pl-7 pr-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                  placeholder="0.00"
                />
              </div>
            </div>
          </div>

          <div>
            <label for="notes" class="block text-sm font-medium leading-6 text-gray-900">
              Notes
            </label>
            <textarea
              id="notes"
              v-model="form.notes"
              rows="3"
              class="mt-2 block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
              placeholder="Optional notes for this transfer order..."
            />
          </div>

          <div class="flex items-center">
            <input
              id="auto-approve"
              v-model="form.autoApprove"
              type="checkbox"
              class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-600"
            />
            <label for="auto-approve" class="ml-2 text-sm text-gray-700">
              Automatically approve for submission (requires approval permissions)
            </label>
          </div>

          <div v-if="error" class="rounded-md bg-red-50 p-4">
            <div class="flex">
              <svg class="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
                <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.28 7.22a.75.75 0 00-1.06 1.06L8.94 10l-1.72 1.72a.75.75 0 101.06 1.06L10 11.06l1.72 1.72a.75.75 0 101.06-1.06L11.06 10l1.72-1.72a.75.75 0 00-1.06-1.06L10 8.94 8.28 7.22z" clip-rule="evenodd" />
              </svg>
              <div class="ml-3">
                <h3 class="text-sm font-medium text-red-800">Error creating transfer order</h3>
                <p class="mt-1 text-sm text-red-700">{{ error }}</p>
              </div>
            </div>
          </div>

          <div class="mt-6 flex justify-end space-x-3">
            <button
              type="button"
              @click="closeModal"
              :disabled="loading"
              class="rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600 disabled:opacity-50"
            >
              Cancel
            </button>
            
            <button
              type="submit"
              :disabled="loading || !isFormValid"
              class="rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <svg v-if="loading" class="animate-spin -ml-1 mr-2 h-4 w-4 text-white inline" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="m15.84 3.13a.5.5 0 0 1 .69-.13l2.83 2.46a.5.5 0 0 1-.13.82l-6.19 3.31a1 1 0 0 1-1.06-.1L9 7.34a.5.5 0 0 1 .1-.8l6.74-3.4z"></path>
              </svg>
              Create Transfer Order
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useOwnerFinancialStore } from '@/stores/ownerFinancial'
import { formatMoney, getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import type { PaymentBatch, TransferOrder } from '@/types/ownerFinancial'

interface Props {
  isOpen: boolean
}

interface Emits {
  (e: 'close'): void
  (e: 'created', order: TransferOrder): void
}

interface CreateTransferOrderForm {
  batchId: string
  scheduledDate: string
  preparedBy: string
  notes?: string
  autoApprove: boolean
}

defineProps<Props>()
const emit = defineEmits<Emits>()

const { locale } = useI18n()
const financialStore = useOwnerFinancialStore()

const loading = ref(false)
const error = ref<string | null>(null)
const processingFeeAmount = ref<number | null>(null)

const form = ref<CreateTransferOrderForm>({
  batchId: '',
  scheduledDate: new Date(Date.now() + 24 * 60 * 60 * 1000).toISOString().split('T')[0], // Tomorrow
  preparedBy: '',
  autoApprove: false
})

const availableBatches = ref<PaymentBatch[]>([
  {
    id: '1',
    scheduleType: 'PAYMENT_11',
    batchDate: '2025-01-11',
    cutoffDate: '2025-01-10',
    ownerPayments: [],
    totalOwners: 5,
    totalAmount: { amount: 12500, currency: getDefaultCurrency() },
    status: 'READY',
    transferOrders: [],
    successfulPayments: 5,
    failedPayments: 0,
    createdAt: '2025-01-10T10:00:00Z',
    updatedAt: '2025-01-10T15:30:00Z'
  },
  {
    id: '2',
    scheduleType: 'PAYMENT_20',
    batchDate: '2025-01-20',
    cutoffDate: '2025-01-19',
    ownerPayments: [],
    totalOwners: 8,
    totalAmount: { amount: 18750, currency: getDefaultCurrency() },
    status: 'READY',
    transferOrders: [],
    successfulPayments: 7,
    failedPayments: 1,
    createdAt: '2025-01-19T09:00:00Z',
    updatedAt: '2025-01-19T14:45:00Z'
  }
])

const selectedBatch = computed(() => {
  return availableBatches.value.find(batch => batch.id === form.value.batchId)
})

const minDate = computed(() => {
  return new Date().toISOString().split('T')[0]
})

const isFormValid = computed(() => {
  return form.value.batchId && form.value.scheduledDate && form.value.preparedBy
})

watch(() => form.value.batchId, () => {
  error.value = null
})

const formatDate = (dateString: string | null | undefined) => {
  return formatCalendarDate(dateString, { locale: locale.value })
}

const createTransferOrder = async () => {
  try {
    loading.value = true
    error.value = null
    
    const createData = {
      batchId: form.value.batchId,
      scheduledDate: form.value.scheduledDate,
      preparedBy: form.value.preparedBy,
      notes: form.value.notes,
      processingFee: processingFeeAmount.value ? {
        amount: processingFeeAmount.value,
        currency: getDefaultCurrency()
      } : undefined,
      autoApprove: form.value.autoApprove
    }
    
    const order = await financialStore.createTransferOrder(createData)
    emit('created', order)
    closeModal()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to create transfer order'
  } finally {
    loading.value = false
  }
}

const closeModal = () => {
  if (!loading.value) {
    form.value = {
      batchId: '',
      scheduledDate: new Date(Date.now() + 24 * 60 * 60 * 1000).toISOString().split('T')[0],
      preparedBy: '',
      autoApprove: false
    }
    processingFeeAmount.value = null
    error.value = null
    emit('close')
  }
}
</script>