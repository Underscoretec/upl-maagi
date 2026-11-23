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
          <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-blue-100">
            <svg class="h-6 w-6 text-blue-600" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" d="M12 6v12m-3-2.818.879.659c1.171.879 3.07.879 4.242 0 1.172-.879 1.172-2.303 0-3.182C13.536 12.219 12.768 12 12 12c-.725 0-1.467-.197-2.122-.659-1.172-.879-1.172-2.303 0-3.182s3.07-.879 4.242 0L12 6Z" />
            </svg>
          </div>
          <div class="mt-3 text-center sm:mt-5">
            <h3 id="modal-title" class="text-lg font-semibold leading-6 text-gray-900">
              {{ $t('financial.batch.title') }}
            </h3>
            <div class="mt-2">
              <p class="text-sm text-gray-500">
                {{ $t('financial.batch.subtitle', { schedule: scheduleTypeLabel }) }}
              </p>
            </div>
          </div>
        </div>

        <form @submit.prevent="createBatch" class="space-y-6">
          <div>
            <label for="schedule-type" class="block text-sm font-medium leading-6 text-gray-900">
              {{ $t('financial.batch.paymentSchedule') }}
            </label>
            <select
              id="schedule-type"
              v-model="form.scheduleType"
              required
              class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-blue-600 sm:text-sm sm:leading-6"
            >
              <option value="PAYMENT_11">{{ $t('financial.batch.scheduleOption11') }}</option>
              <option value="PAYMENT_20">{{ $t('financial.batch.scheduleOption20') }}</option>
            </select>
          </div>

          <div>
            <label for="cutoff-date" class="block text-sm font-medium leading-6 text-gray-900">
              {{ $t('financial.batch.cutoffDate') }}
            </label>
            <input
              id="cutoff-date"
              v-model="form.cutoffDate"
              type="date"
              required
              class="mt-2 block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
            />
            <p class="mt-1 text-xs text-gray-500">
              {{ $t('financial.batch.cutoffHint') }}
            </p>
          </div>

          <div>
            <label class="block text-sm font-medium leading-6 text-gray-900 mb-2">
              {{ $t('financial.batch.ownerSelection') }}
            </label>
            <div class="space-y-3">
              <label class="flex items-center">
                <input
                  v-model="form.selectionMode"
                  type="radio"
                  value="all"
                  class="h-4 w-4 border-gray-300 text-blue-600 focus:ring-blue-600"
                />
                <span class="ml-2 text-sm text-gray-700">{{ $t('financial.batch.includeAll') }}</span>
              </label>

              <label class="flex items-center">
                <input
                  v-model="form.selectionMode"
                  type="radio"
                  value="include"
                  class="h-4 w-4 border-gray-300 text-blue-600 focus:ring-blue-600"
                />
                <span class="ml-2 text-sm text-gray-700">{{ $t('financial.batch.includeSpecific') }}</span>
              </label>

              <label class="flex items-center">
                <input
                  v-model="form.selectionMode"
                  type="radio"
                  value="exclude"
                  class="h-4 w-4 border-gray-300 text-blue-600 focus:ring-blue-600"
                />
                <span class="ml-2 text-sm text-gray-700">{{ $t('financial.batch.excludeSpecific') }}</span>
              </label>
            </div>
          </div>

          <div v-if="form.selectionMode !== 'all'" class="space-y-2">
            <label class="block text-sm font-medium leading-6 text-gray-900">
              {{ form.selectionMode === 'include' ? $t('financial.batch.selectToInclude') : $t('financial.batch.selectToExclude') }}
            </label>
            <div v-if="loadingOwners" class="border border-gray-300 rounded-md px-3 py-4 text-sm text-gray-500 text-center">
              {{ $t('common.loading') || 'Loading...' }}
            </div>
            <div v-else class="max-h-40 overflow-y-auto border border-gray-300 rounded-md">
              <div
                v-for="owner in availableOwners"
                :key="owner.id"
                class="flex items-center px-3 py-2 hover:bg-gray-50"
              >
                <input
                  :id="`owner-${owner.id}`"
                  v-model="selectedOwnerIds"
                  type="checkbox"
                  :value="owner.id"
                  class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-600"
                />
                <label
                  :for="`owner-${owner.id}`"
                  class="ml-2 text-sm text-gray-700 cursor-pointer flex-1"
                >
                  {{ owner.displayName }}
                  <span v-if="owner.ownerCode" class="text-gray-400 text-xs ml-1">({{ owner.ownerCode }})</span>
                  <span
                    class="ml-2 inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium"
                    :class="{
                      'bg-green-100 text-green-700': owner.status === 'active',
                      'bg-gray-100 text-gray-600': owner.status === 'inactive',
                      'bg-red-100 text-red-700': owner.status === 'suspended'
                    }"
                  >
                    {{ $t(`financial.status.${owner.status}`) || owner.status }}
                  </span>
                </label>
              </div>
            </div>
          </div>

          <div class="flex items-center">
            <input
              id="dry-run"
              v-model="form.dryRun"
              type="checkbox"
              class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-600"
            />
            <label for="dry-run" class="ml-2 text-sm text-gray-700">
              {{ $t('financial.batch.previewOnly') }}
            </label>
          </div>

          <!-- P7: auto-deliver toggle -->
          <div class="flex items-start">
            <div class="flex items-center h-5">
              <input
                id="auto-deliver"
                v-model="form.autoDeliverStatements"
                type="checkbox"
                data-testid="auto-deliver-toggle"
                class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-600"
              />
            </div>
            <div class="ml-2">
              <label for="auto-deliver" class="text-sm font-medium text-gray-700">
                {{ $t('paymentCenter.batch.autoDeliverToggle') }}
              </label>
              <p class="text-xs text-gray-500 mt-0.5">
                {{ $t('paymentCenter.batch.autoDeliverHint') }}
              </p>
            </div>
          </div>

          <div v-if="previewData" class="rounded-md bg-blue-50 p-4">
            <h4 class="text-sm font-medium text-blue-900 mb-2">{{ $t('financial.batch.previewTitle') }}</h4>
            <div class="grid grid-cols-2 gap-4 text-sm">
              <div>
                <span class="text-blue-700">{{ $t('financial.batch.totalOwners') }}</span>
                <span class="font-medium text-blue-900 ml-1">{{ previewData.summary.totalOwners }}</span>
              </div>
              <div>
                <span class="text-blue-700">{{ $t('financial.batch.totalProperties') }}</span>
                <span class="font-medium text-blue-900 ml-1">{{ previewData.summary.totalProperties }}</span>
              </div>
              <div>
                <span class="text-blue-700">{{ $t('financial.batch.rentCollected') }}</span>
                <span class="font-medium text-blue-900 ml-1">{{ formatMoney(previewData.summary.totalRentCollected) }}</span>
              </div>
              <div>
                <span class="text-blue-700">{{ $t('financial.batch.netPayouts') }}</span>
                <span class="font-medium text-blue-900 ml-1">{{ formatMoney(previewData.summary.netPayouts) }}</span>
              </div>
            </div>
            
            <div v-if="previewData.warnings && previewData.warnings.length > 0" class="mt-3">
              <h5 class="text-sm font-medium text-amber-800 mb-1">{{ $t('financial.batch.warnings') }}</h5>
              <ul class="text-sm text-amber-700 space-y-1">
                <li v-for="warning in previewData.warnings" :key="warning" class="flex items-start">
                  <svg class="h-4 w-4 text-amber-500 mt-0.5 mr-1 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M8.485 2.495c.673-1.167 2.357-1.167 3.03 0l6.28 10.875c.673 1.167-.17 2.625-1.516 2.625H3.72c-1.347 0-2.189-1.458-1.515-2.625L8.485 2.495zM10 5a.75.75 0 01.75.75v3.5a.75.75 0 01-1.5 0v-3.5A.75.75 0 0110 5zm0 9a1 1 0 100-2 1 1 0 000 2z" clip-rule="evenodd" />
                  </svg>
                  {{ warning }}
                </li>
              </ul>
            </div>
          </div>

          <div v-if="error" class="rounded-md bg-red-50 p-4">
            <div class="flex">
              <svg class="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
                <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.28 7.22a.75.75 0 00-1.06 1.06L8.94 10l-1.72 1.72a.75.75 0 101.06 1.06L10 11.06l1.72 1.72a.75.75 0 101.06-1.06L11.06 10l1.72-1.72a.75.75 0 00-1.06-1.06L10 8.94 8.28 7.22z" clip-rule="evenodd" />
              </svg>
              <div class="ml-3">
                <h3 class="text-sm font-medium text-red-800">{{ $t('financial.batch.errorTitle') }}</h3>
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
              {{ $t('financial.batch.cancel') }}
            </button>
            
            <button
              v-if="form.dryRun && !previewData"
              type="button"
              @click="generatePreview"
              :disabled="loading"
              class="rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <svg v-if="loading" class="animate-spin -ml-1 mr-2 h-4 w-4 text-white inline" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="m15.84 3.13a.5.5 0 0 1 .69-.13l2.83 2.46a.5.5 0 0 1-.13.82l-6.19 3.31a1 1 0 0 1-1.06-.1L9 7.34a.5.5 0 0 1 .1-.8l6.74-3.4z"></path>
              </svg>
              {{ $t('financial.batch.generatePreview') }}
            </button>
            
            <button
              type="submit"
              :disabled="loading || (form.dryRun && !previewData)"
              class="rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <svg v-if="loading" class="animate-spin -ml-1 mr-2 h-4 w-4 text-white inline" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="m15.84 3.13a.5.5 0 0 1 .69-.13l2.83 2.46a.5.5 0 0 1-.13.82l-6.19 3.31a1 1 0 0 1-1.06-.1L9 7.34a.5.5 0 0 1 .1-.8l6.74-3.4z"></path>
              </svg>
              {{ form.dryRun ? $t('financial.batch.generateFinalPreview') : $t('financial.batch.createBatch') }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useOwnerFinancialStore } from '@/stores/ownerFinancial'
import { useOwnerStore } from '@/stores/owner'
import { formatMoney } from '@/utils/currency'
import type {
  PaymentScheduleType,
  CreatePaymentBatchRequest,
  PaymentBatchResponse
} from '@/types/ownerFinancial'

interface Props {
  isOpen: boolean
}

interface Emits {
  (e: 'close'): void
  (e: 'created', batch: PaymentBatchResponse): void
}

defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useI18n()
const financialStore = useOwnerFinancialStore()
const ownerStore = useOwnerStore()

const loading = ref(false)
const error = ref<string | null>(null)
const previewData = ref<PaymentBatchResponse | null>(null)

const form = ref<CreatePaymentBatchRequest & { selectionMode: 'all' | 'include' | 'exclude'; autoDeliverStatements: boolean }>({
  scheduleType: 'PAYMENT_11' as PaymentScheduleType,
  cutoffDate: new Date().toISOString().split('T')[0],
  selectionMode: 'all',
  dryRun: true,
  autoDeliverStatements: false,
})

const selectedOwnerIds = ref<string[]>([])
const loadingOwners = ref(false)

const availableOwners = computed(() =>
  ownerStore.owners.map(o => ({
    id: o.id,
    displayName: o.companyName || `${o.firstName} ${o.lastName}`,
    ownerCode: o.ownerCode || '',
    status: o.status
  }))
)

onMounted(async () => {
  if (ownerStore.owners.length === 0) {
    loadingOwners.value = true
    try {
      await ownerStore.fetchOwners()
    } finally {
      loadingOwners.value = false
    }
  }
})

const scheduleTypeLabel = computed(() => {
  return form.value.scheduleType === 'PAYMENT_11' ? t('financial.batch.scheduleLabel11') : t('financial.batch.scheduleLabel20')
})

watch(() => form.value.selectionMode, () => {
  selectedOwnerIds.value = []
  previewData.value = null
})

watch(() => [form.value.scheduleType, form.value.cutoffDate], () => {
  previewData.value = null
})

const generatePreview = async () => {
  try {
    loading.value = true
    error.value = null
    
    const request: CreatePaymentBatchRequest = {
      scheduleType: form.value.scheduleType,
      cutoffDate: form.value.cutoffDate,
      dryRun: true
    }
    
    if (form.value.selectionMode === 'include') {
      request.includeOwnerIds = selectedOwnerIds.value
    } else if (form.value.selectionMode === 'exclude') {
      request.excludeOwnerIds = selectedOwnerIds.value
    }
    
    const response = await financialStore.createPaymentBatch(request)
    previewData.value = response
  } catch (err) {
    error.value = err instanceof Error ? err.message : t('financial.batch.errorPreview')
  } finally {
    loading.value = false
  }
}

const createBatch = async () => {
  if (form.value.dryRun && !previewData.value) {
    await generatePreview()
    return
  }
  
  try {
    loading.value = true
    error.value = null
    
    const request: CreatePaymentBatchRequest = {
      scheduleType: form.value.scheduleType,
      cutoffDate: form.value.cutoffDate,
      dryRun: false,
      auto_deliver_statements: form.value.autoDeliverStatements,
    }

    if (form.value.selectionMode === 'include') {
      request.includeOwnerIds = selectedOwnerIds.value
    } else if (form.value.selectionMode === 'exclude') {
      request.excludeOwnerIds = selectedOwnerIds.value
    }

    const response = await financialStore.createPaymentBatch(request)
    emit('created', response)
    closeModal()
  } catch (err) {
    error.value = err instanceof Error ? err.message : t('financial.batch.errorCreate')
  } finally {
    loading.value = false
  }
}

const closeModal = () => {
  if (!loading.value) {
    form.value = {
      scheduleType: 'PAYMENT_11' as PaymentScheduleType,
      cutoffDate: new Date().toISOString().split('T')[0],
      selectionMode: 'all',
      dryRun: true,
      autoDeliverStatements: false,
    }
    selectedOwnerIds.value = []
    previewData.value = null
    error.value = null
    emit('close')
  }
}
</script>