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
      
      <div class="inline-block w-full max-w-lg transform overflow-hidden rounded-lg bg-white px-4 pb-4 pt-5 text-left align-bottom shadow-xl transition-all sm:my-8 sm:p-6 sm:align-middle">
        <div class="mb-4">
          <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-blue-100">
            <svg class="h-6 w-6 text-blue-600" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" d="M19.5 14.25v-2.625a3.375 3.375 0 00-3.375-3.375h-1.5A1.125 1.125 0 0113.5 7.125v-1.5a3.375 3.375 0 00-3.375-3.375H8.25m0 12.75h7.5m-7.5 3H12M10.5 2.25H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 00-9-9z" />
            </svg>
          </div>
          <div class="mt-3 text-center sm:mt-5">
            <h3 id="modal-title" class="text-lg font-semibold leading-6 text-gray-900">
              Generate Monthly Statement
            </h3>
            <div class="mt-2">
              <p class="text-sm text-gray-500">
                Create a detailed financial statement for an owner
              </p>
            </div>
          </div>
        </div>

        <form @submit.prevent="generateStatement" class="space-y-4">
          <div>
            <label for="owner-select" class="block text-sm font-medium leading-6 text-gray-900">
              Owner *
            </label>
            <select
              id="owner-select"
              v-model="form.ownerId"
              required
              class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-blue-600 sm:text-sm sm:leading-6"
            >
              <option value="">Select an owner</option>
              <option v-for="owner in availableOwners" :key="owner.id" :value="owner.id">
                {{ titledPartyName(owner, t) }} ({{ owner.propertiesCount }} properties)
              </option>
            </select>
          </div>

          <div class="grid grid-cols-2 gap-4">
            <div>
              <label for="month-select" class="block text-sm font-medium leading-6 text-gray-900">
                Month *
              </label>
              <select
                id="month-select"
                v-model="form.month"
                required
                class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-blue-600 sm:text-sm sm:leading-6"
              >
                <option value="">Select month</option>
                <option v-for="month in months" :key="month.value" :value="month.value">
                  {{ month.label }}
                </option>
              </select>
            </div>

            <div>
              <label for="year-select" class="block text-sm font-medium leading-6 text-gray-900">
                Year *
              </label>
              <select
                id="year-select"
                v-model="form.year"
                required
                class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-blue-600 sm:text-sm sm:leading-6"
              >
                <option value="">Select year</option>
                <option v-for="year in years" :key="year" :value="year">{{ year }}</option>
              </select>
            </div>
          </div>

          <div v-if="form.ownerId">
            <label class="block text-sm font-medium leading-6 text-gray-900 mb-2">
              Include Properties
            </label>
            <div class="max-h-32 overflow-y-auto border border-gray-300 rounded-md">
              <div
                v-for="property in ownerProperties"
                :key="property.id"
                class="flex items-center px-3 py-2 hover:bg-gray-50"
              >
                <input
                  :id="`property-${property.id}`"
                  v-model="form.includeProperties"
                  type="checkbox"
                  :value="property.id"
                  class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-600"
                />
                <label
                  :for="`property-${property.id}`"
                  class="ml-2 text-sm text-gray-700 cursor-pointer flex-1"
                >
                  {{ property.address }}
                  <span class="text-gray-500">- {{ formatMoney(property.monthlyRent) }}/month</span>
                </label>
              </div>
            </div>
            <p class="mt-1 text-xs text-gray-500">
              Leave unchecked to include all properties
            </p>
          </div>

          <div>
            <label for="format-select" class="block text-sm font-medium leading-6 text-gray-900">
              Format
            </label>
            <select
              id="format-select"
              v-model="form.format"
              class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-blue-600 sm:text-sm sm:leading-6"
            >
              <option value="PDF">PDF</option>
              <option value="HTML">HTML</option>
              <option value="JSON">JSON</option>
            </select>
          </div>

          <!-- P9: include_empty checkbox — default checked (true) -->
          <div class="flex items-center" :title="$t('statement.actions.includeEmptyTooltip')">
            <input
              id="include-empty"
              v-model="form.includeEmpty"
              type="checkbox"
              class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-600"
            />
            <label for="include-empty" class="ml-2 text-sm text-gray-700 cursor-pointer">
              {{ $t('statement.actions.includeEmpty') }}
            </label>
          </div>

          <div class="flex items-center">
            <input
              id="auto-send"
              v-model="form.autoSend"
              type="checkbox"
              class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-600"
            />
            <label for="auto-send" class="ml-2 text-sm text-gray-700">
              Automatically send to owner via email
            </label>
          </div>

          <div v-if="previewData" class="rounded-md bg-blue-50 p-4">
            <h4 class="text-sm font-medium text-blue-900 mb-2">Statement Preview</h4>
            <div class="grid grid-cols-2 gap-2 text-sm">
              <div>
                <span class="text-blue-700">Total Rent:</span>
                <span class="font-medium text-blue-900 ml-1">{{ formatMoney(previewData.statement.totalRentCollected) }}</span>
              </div>
              <div>
                <span class="text-blue-700">Commission:</span>
                <span class="font-medium text-blue-900 ml-1">{{ formatMoney(previewData.statement.totalCommission) }}</span>
              </div>
              <div>
                <span class="text-blue-700">Expenses:</span>
                <span class="font-medium text-blue-900 ml-1">{{ formatMoney(previewData.statement.totalExpenses) }}</span>
              </div>
              <div>
                <span class="text-blue-700">Net Amount:</span>
                <span class="font-medium text-blue-900 ml-1">{{ formatMoney(previewData.statement.netAmount) }}</span>
              </div>
            </div>
            
            <div class="mt-2 text-sm text-blue-700">
              <span>Properties: {{ previewData.metadata.propertiesIncluded }}</span>
              <span class="ml-4">Transactions: {{ previewData.metadata.transactionsIncluded }}</span>
            </div>
          </div>

          <div v-if="error" class="rounded-md bg-red-50 p-4">
            <div class="flex">
              <svg class="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
                <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.28 7.22a.75.75 0 00-1.06 1.06L8.94 10l-1.72 1.72a.75.75 0 101.06 1.06L10 11.06l1.72 1.72a.75.75 0 101.06-1.06L11.06 10l1.72-1.72a.75.75 0 00-1.06-1.06L10 8.94 8.28 7.22z" clip-rule="evenodd" />
              </svg>
              <div class="ml-3">
                <h3 class="text-sm font-medium text-red-800">Error generating statement</h3>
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
              type="button"
              @click="generatePreview"
              :disabled="loading || !isFormValid"
              class="rounded-md bg-blue-100 px-3 py-2 text-sm font-semibold text-blue-700 hover:bg-blue-200 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <svg v-if="loading" class="animate-spin -ml-1 mr-2 h-4 w-4 text-blue-700 inline" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="m15.84 3.13a.5.5 0 0 1 .69-.13l2.83 2.46a.5.5 0 0 1-.13.82l-6.19 3.31a1 1 0 0 1-1.06-.1L9 7.34a.5.5 0 0 1 .1-.8l6.74-3.4z"></path>
              </svg>
              Preview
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
              Generate Statement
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
import { titledPartyName } from '@/utils/partyName'
import { useOwnerFinancialStore } from '@/stores/ownerFinancial'
import { formatMoney, getDefaultCurrency } from '@/utils/currency'
import type { 
  GenerateStatementRequest, 
  StatementGenerationResponse 
} from '@/types/ownerFinancial'

const { t } = useI18n()

interface Props {
  isOpen: boolean
}

interface Emits {
  (e: 'close'): void
  (e: 'generated', response: StatementGenerationResponse): void
}

defineProps<Props>()
const emit = defineEmits<Emits>()

const financialStore = useOwnerFinancialStore()

const loading = ref(false)
const error = ref<string | null>(null)
const previewData = ref<StatementGenerationResponse | null>(null)

const form = ref<GenerateStatementRequest & { autoSend: boolean; includeEmpty: boolean }>({
  ownerId: '',
  month: new Date().getMonth() + 1,
  year: new Date().getFullYear(),
  includeProperties: [],
  format: 'PDF',
  autoSend: false,
  includeEmpty: true, // P9: default true — keep active-lease properties with no recovered rent
})

const availableOwners = ref([
  { id: '1', firstName: 'Jean', lastName: 'Dupont', propertiesCount: 2 },
  { id: '2', firstName: 'Marie', lastName: 'Martin', propertiesCount: 1 },
  { id: '3', firstName: 'Pierre', lastName: 'Bernard', propertiesCount: 3 },
  { id: '4', firstName: 'Sophie', lastName: 'Dubois', propertiesCount: 1 },
  { id: '5', firstName: 'Antoine', lastName: 'Thomas', propertiesCount: 2 }
])

const ownerProperties = computed(() => {
  if (!form.value.ownerId) return []
  
  return [
    { 
      id: '1', 
      address: '123 Rue de la Paix, Paris 75001', 
      monthlyRent: { amount: 1500, currency: getDefaultCurrency() }
    },
    { 
      id: '2', 
      address: '456 Avenue des Champs, Paris 75008', 
      monthlyRent: { amount: 2200, currency: getDefaultCurrency() }
    }
  ]
})

const months = [
  { value: 1, label: 'January' },
  { value: 2, label: 'February' },
  { value: 3, label: 'March' },
  { value: 4, label: 'April' },
  { value: 5, label: 'May' },
  { value: 6, label: 'June' },
  { value: 7, label: 'July' },
  { value: 8, label: 'August' },
  { value: 9, label: 'September' },
  { value: 10, label: 'October' },
  { value: 11, label: 'November' },
  { value: 12, label: 'December' }
]

const years = computed(() => {
  const currentYear = new Date().getFullYear()
  return Array.from({ length: 3 }, (_, i) => currentYear - i)
})

const isFormValid = computed(() => {
  return form.value.ownerId && form.value.month && form.value.year
})

watch(() => form.value.ownerId, () => {
  form.value.includeProperties = []
  previewData.value = null
})

watch(() => [form.value.month, form.value.year], () => {
  previewData.value = null
})

const generatePreview = async () => {
  try {
    loading.value = true
    error.value = null

    const response = await financialStore.generateStatement({
      ...form.value,
      includeProperties: form.value.includeProperties?.length ? form.value.includeProperties : undefined,
      include_empty: form.value.includeEmpty,
    })
    
    previewData.value = response
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to generate preview'
  } finally {
    loading.value = false
  }
}

const generateStatement = async () => {
  try {
    loading.value = true
    error.value = null
    
    const response = await financialStore.generateStatement({
      ...form.value,
      includeProperties: form.value.includeProperties?.length ? form.value.includeProperties : undefined,
      include_empty: form.value.includeEmpty,
    })

    if (form.value.autoSend) {
      await financialStore.sendStatement(response.statement.id)
    }
    
    emit('generated', response)
    closeModal()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to generate statement'
  } finally {
    loading.value = false
  }
}

const closeModal = () => {
  if (!loading.value) {
    form.value = {
      ownerId: '',
      month: new Date().getMonth() + 1,
      year: new Date().getFullYear(),
      includeProperties: [],
      format: 'PDF',
      autoSend: false,
      includeEmpty: true,
    }
    previewData.value = null
    error.value = null
    emit('close')
  }
}
</script>