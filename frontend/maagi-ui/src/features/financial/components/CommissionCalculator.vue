<template>
  <div class="bg-white shadow rounded-lg">
    <div class="px-4 py-5 sm:p-6">
      <div class="flex items-center justify-between mb-6">
        <div>
          <h3 class="text-lg font-medium leading-6 text-gray-900">Commission Calculator</h3>
          <p class="mt-1 text-sm text-gray-500">Calculate management commissions for properties</p>
        </div>
        <button
          @click="resetCalculator"
          class="inline-flex items-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
        >
          <svg class="-ml-0.5 mr-1.5 h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
            <path fill-rule="evenodd" d="M15.312 11.424a5.5 5.5 0 01-9.201 2.466l-.312-.311h2.433a.75.75 0 000-1.5H3.989a.75.75 0 00-.75.75v4.242a.75.75 0 001.5 0v-2.43l.31.31a7 7 0 0011.712-3.138.75.75 0 00-1.449-.39zm1.23-3.723a.75.75 0 00.219-.53V2.929a.75.75 0 00-1.5 0V5.36l-.31-.31A7 7 0 003.239 8.188a.75.75 0 101.448.389A5.5 5.5 0 0113.89 6.11l.311.31h-2.432a.75.75 0 000 1.5h4.243a.75.75 0 00.53-.219z" clip-rule="evenodd" />
          </svg>
          Reset
        </button>
      </div>

      <form @submit.prevent="calculateCommission" class="space-y-6">
        <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
          <!-- Basic Information -->
          <div class="space-y-4">
            <h4 class="text-base font-medium text-gray-900">Basic Information</h4>
            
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
                  {{ owner.firstName }} {{ owner.lastName }}
                </option>
              </select>
            </div>

            <div>
              <label for="property-select" class="block text-sm font-medium leading-6 text-gray-900">
                Property *
              </label>
              <select
                id="property-select"
                v-model="form.propertyId"
                required
                :disabled="!form.ownerId"
                class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-blue-600 sm:text-sm sm:leading-6 disabled:bg-gray-50 disabled:text-gray-500"
              >
                <option value="">Select a property</option>
                <option v-for="property in ownerProperties" :key="property.id" :value="property.id">
                  {{ property.address }}
                </option>
              </select>
            </div>

            <div>
              <label for="rent-amount" class="block text-sm font-medium leading-6 text-gray-900">
                Monthly Rent Amount *
              </label>
              <div class="relative mt-2 rounded-md shadow-sm">
                <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
                  <span class="text-gray-500 sm:text-sm">€</span>
                </div>
                <input
                  id="rent-amount"
                  v-model.number="form.rentAmount"
                  type="number"
                  min="0"
                  step="0.01"
                  required
                  class="block w-full rounded-md border-0 py-1.5 pl-7 pr-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                  placeholder="0.00"
                />
              </div>
            </div>
          </div>

          <!-- Commission Configuration -->
          <div class="space-y-4">
            <h4 class="text-base font-medium text-gray-900">Commission Configuration</h4>
            
            <div>
              <label class="block text-sm font-medium leading-6 text-gray-900 mb-2">
                Commission Type *
              </label>
              <div class="space-y-2">
                <label class="flex items-center">
                  <input
                    v-model="form.commissionConfig.type"
                    type="radio"
                    value="PERCENTAGE"
                    class="h-4 w-4 border-gray-300 text-blue-600 focus:ring-blue-600"
                  />
                  <span class="ml-2 text-sm text-gray-700">Percentage of rent</span>
                </label>
                
                <label class="flex items-center">
                  <input
                    v-model="form.commissionConfig.type"
                    type="radio"
                    value="FIXED"
                    class="h-4 w-4 border-gray-300 text-blue-600 focus:ring-blue-600"
                  />
                  <span class="ml-2 text-sm text-gray-700">Fixed amount</span>
                </label>
              </div>
            </div>

            <div>
              <label for="commission-rate" class="block text-sm font-medium leading-6 text-gray-900">
                {{ form.commissionConfig.type === 'PERCENTAGE' ? 'Percentage Rate' : 'Fixed Amount' }} *
              </label>
              <div class="relative mt-2 rounded-md shadow-sm">
                <input
                  id="commission-rate"
                  v-model.number="form.commissionConfig.rate"
                  type="number"
                  min="0"
                  :step="form.commissionConfig.type === 'PERCENTAGE' ? '0.1' : '0.01'"
                  :max="form.commissionConfig.type === 'PERCENTAGE' ? '100' : undefined"
                  required
                  class="block w-full rounded-md border-0 py-1.5 pr-12 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                  :placeholder="form.commissionConfig.type === 'PERCENTAGE' ? '10.0' : '150.00'"
                />
                <div class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3">
                  <span class="text-gray-500 sm:text-sm">
                    {{ form.commissionConfig.type === 'PERCENTAGE' ? '%' : '€' }}
                  </span>
                </div>
              </div>
            </div>

            <div class="grid grid-cols-2 gap-4">
              <div>
                <label for="min-amount" class="block text-sm font-medium leading-6 text-gray-900">
                  Minimum Amount
                </label>
                <div class="relative mt-2 rounded-md shadow-sm">
                  <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
                    <span class="text-gray-500 sm:text-sm">€</span>
                  </div>
                  <input
                    id="min-amount"
                    v-model.number="minimumAmount"
                    type="number"
                    min="0"
                    step="0.01"
                    class="block w-full rounded-md border-0 py-1.5 pl-7 pr-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                    placeholder="0.00"
                  />
                </div>
              </div>

              <div>
                <label for="max-amount" class="block text-sm font-medium leading-6 text-gray-900">
                  Maximum Amount
                </label>
                <div class="relative mt-2 rounded-md shadow-sm">
                  <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
                    <span class="text-gray-500 sm:text-sm">€</span>
                  </div>
                  <input
                    id="max-amount"
                    v-model.number="maximumAmount"
                    type="number"
                    min="0"
                    step="0.01"
                    class="block w-full rounded-md border-0 py-1.5 pl-7 pr-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                    placeholder="0.00"
                  />
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Advanced Options -->
        <div class="border-t border-gray-200 pt-6">
          <div class="flex items-center justify-between mb-4">
            <h4 class="text-base font-medium text-gray-900">Advanced Options</h4>
            <button
              type="button"
              @click="showAdvanced = !showAdvanced"
              class="text-sm text-blue-600 hover:text-blue-800"
            >
              {{ showAdvanced ? 'Hide' : 'Show' }} Advanced
            </button>
          </div>
          
          <div v-show="showAdvanced" class="space-y-4">
            <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
              <div>
                <label for="first-month-discount" class="block text-sm font-medium leading-6 text-gray-900">
                  First Month Discount (%)
                </label>
                <input
                  id="first-month-discount"
                  v-model.number="form.commissionConfig.firstMonthDiscount"
                  type="number"
                  min="0"
                  max="100"
                  step="0.1"
                  class="mt-2 block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                  placeholder="0.0"
                />
              </div>

              <div>
                <label for="loyalty-discount" class="block text-sm font-medium leading-6 text-gray-900">
                  Loyalty Discount (%)
                </label>
                <input
                  id="loyalty-discount"
                  v-model.number="form.commissionConfig.loyaltyDiscount"
                  type="number"
                  min="0"
                  max="100"
                  step="0.1"
                  class="mt-2 block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                  placeholder="0.0"
                />
              </div>
            </div>

            <!-- Volume Discount -->
            <div class="border border-gray-200 rounded-md p-4">
              <h5 class="text-sm font-medium text-gray-900 mb-3">Volume Discount</h5>
              <div class="grid grid-cols-1 gap-4 lg:grid-cols-3">
                <div>
                  <label for="volume-min" class="block text-sm font-medium leading-6 text-gray-900">
                    Minimum Monthly Volume
                  </label>
                  <div class="relative mt-2 rounded-md shadow-sm">
                    <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
                      <span class="text-gray-500 sm:text-sm">€</span>
                    </div>
                    <input
                      id="volume-min"
                      v-model.number="volumeMinimum"
                      type="number"
                      min="0"
                      step="0.01"
                      class="block w-full rounded-md border-0 py-1.5 pl-7 pr-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                      placeholder="5000.00"
                    />
                  </div>
                </div>

                <div>
                  <label for="volume-discount" class="block text-sm font-medium leading-6 text-gray-900">
                    Discount Rate (%)
                  </label>
                  <input
                    id="volume-discount"
                    v-model.number="volumeDiscountRate"
                    type="number"
                    min="0"
                    max="100"
                    step="0.1"
                    class="mt-2 block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                    placeholder="5.0"
                  />
                </div>

                <div>
                  <label for="volume-from" class="block text-sm font-medium leading-6 text-gray-900">
                    Applicable From
                  </label>
                  <input
                    id="volume-from"
                    v-model="volumeFromDate"
                    type="date"
                    class="mt-2 block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
                  />
                </div>
              </div>
            </div>
          </div>
        </div>

        <div class="flex justify-end space-x-3">
          <button
            type="submit"
            :disabled="loading || !isFormValid"
            class="inline-flex items-center rounded-md bg-blue-600 px-4 py-2 text-sm font-semibold text-white hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <svg v-if="loading" class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="m15.84 3.13a.5.5 0 0 1 .69-.13l2.83 2.46a.5.5 0 0 1-.13.82l-6.19 3.31a1 1 0 0 1-1.06-.1L9 7.34a.5.5 0 0 1 .1-.8l6.74-3.4z"></path>
            </svg>
            Calculate Commission
          </button>
        </div>
      </form>

      <!-- Results -->
      <div v-if="calculationResult" class="mt-8 border-t border-gray-200 pt-6">
        <h4 class="text-base font-medium text-gray-900 mb-4">Calculation Results</h4>
        
        <div class="bg-blue-50 rounded-lg p-6">
          <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
            <!-- Summary -->
            <div>
              <h5 class="text-sm font-medium text-blue-900 mb-3">Commission Summary</h5>
              <div class="space-y-2">
                <div class="flex justify-between">
                  <span class="text-sm text-blue-700">Base Amount:</span>
                  <span class="font-medium text-blue-900">{{ formatMoney(calculationResult.calculation.baseAmount) }}</span>
                </div>
                <div class="flex justify-between">
                  <span class="text-sm text-blue-700">Base Rate:</span>
                  <span class="font-medium text-blue-900">
                    {{ calculationResult.calculation.baseRate }}{{ form.commissionConfig.type === 'PERCENTAGE' ? '%' : '€' }}
                  </span>
                </div>
                <div class="flex justify-between">
                  <span class="text-sm text-blue-700">Calculated Amount:</span>
                  <span class="font-medium text-blue-900">{{ formatMoney(calculationResult.calculation.calculatedAmount) }}</span>
                </div>
                
                <div v-if="calculationResult.calculation.discounts.length > 0" class="border-t border-blue-200 pt-2 mt-2">
                  <div v-for="discount in calculationResult.calculation.discounts" :key="discount.type" class="flex justify-between text-sm">
                    <span class="text-blue-700">{{ discount.description }}:</span>
                    <span class="text-blue-900">-{{ formatMoney(discount.discountAmount) }}</span>
                  </div>
                </div>

                <div class="border-t border-blue-300 pt-2 mt-2">
                  <div class="flex justify-between font-semibold">
                    <span class="text-blue-900">Final Commission:</span>
                    <span class="text-lg text-blue-900">{{ formatMoney(calculationResult.commission.amount!) }}</span>
                  </div>
                </div>
              </div>
            </div>

            <!-- Applied Rules -->
            <div>
              <h5 class="text-sm font-medium text-blue-900 mb-3">Applied Rules</h5>
              <div class="space-y-2">
                <div v-for="rule in calculationResult.appliedRules" :key="rule" class="flex items-center text-sm text-blue-700">
                  <svg class="h-4 w-4 text-blue-500 mr-2" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M16.704 4.153a.75.75 0 01.143 1.052l-8 10.5a.75.75 0 01-1.127.075l-4.5-4.5a.75.75 0 011.06-1.06l3.894 3.893 7.48-9.817a.75.75 0 011.05-.143z" clip-rule="evenodd" />
                  </svg>
                  {{ rule }}
                </div>
                
                <div v-if="calculationResult.calculation.minimumApplied" class="flex items-center text-sm text-amber-700">
                  <svg class="h-4 w-4 text-amber-500 mr-2" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M8.485 2.495c.673-1.167 2.357-1.167 3.03 0l6.28 10.875c.673 1.167-.17 2.625-1.516 2.625H3.72c-1.347 0-2.189-1.458-1.515-2.625L8.485 2.495zM10 5a.75.75 0 01.75.75v3.5a.75.75 0 01-1.5 0v-3.5A.75.75 0 0110 5zm0 9a1 1 0 100-2 1 1 0 000 2z" clip-rule="evenodd" />
                  </svg>
                  Minimum commission amount applied
                </div>
                
                <div v-if="calculationResult.calculation.maximumApplied" class="flex items-center text-sm text-amber-700">
                  <svg class="h-4 w-4 text-amber-500 mr-2" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M8.485 2.495c.673-1.167 2.357-1.167 3.03 0l6.28 10.875c.673 1.167-.17 2.625-1.516 2.625H3.72c-1.347 0-2.189-1.458-1.515-2.625L8.485 2.495zM10 5a.75.75 0 01.75.75v3.5a.75.75 0 01-1.5 0v-3.5A.75.75 0 0110 5zm0 9a1 1 0 100-2 1 1 0 000 2z" clip-rule="evenodd" />
                  </svg>
                  Maximum commission amount applied
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div v-if="error" class="mt-4 rounded-md bg-red-50 p-4">
        <div class="flex">
          <svg class="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
            <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.28 7.22a.75.75 0 00-1.06 1.06L8.94 10l-1.72 1.72a.75.75 0 101.06 1.06L10 11.06l1.72 1.72a.75.75 0 101.06-1.06L11.06 10l1.72-1.72a.75.75 0 00-1.06-1.06L10 8.94 8.28 7.22z" clip-rule="evenodd" />
          </svg>
          <div class="ml-3">
            <h3 class="text-sm font-medium text-red-800">Calculation Error</h3>
            <p class="mt-1 text-sm text-red-700">{{ error }}</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useOwnerFinancialStore } from '@/stores/ownerFinancial'
import { formatMoney, getDefaultCurrency } from '@/utils/currency'
import type { 
  CommissionCalculationRequest,
  CommissionCalculationResponse,
  CommissionConfig,
  CommissionType
} from '@/types/ownerFinancial'

const financialStore = useOwnerFinancialStore()

const loading = ref(false)
const error = ref<string | null>(null)
const showAdvanced = ref(false)
const calculationResult = ref<CommissionCalculationResponse | null>(null)

const form = ref<CommissionCalculationRequest>({
  ownerId: '',
  propertyId: '',
  rentAmount: { amount: 0, currency: getDefaultCurrency() },
  commissionConfig: {
    type: 'PERCENTAGE' as CommissionType,
    rate: 10
  }
})

// Advanced fields
const minimumAmount = ref<number | null>(null)
const maximumAmount = ref<number | null>(null)
const volumeMinimum = ref<number | null>(null)
const volumeDiscountRate = ref<number | null>(null)
const volumeFromDate = ref('')

const availableOwners = ref([
  { id: '1', firstName: 'Jean', lastName: 'Dupont' },
  { id: '2', firstName: 'Marie', lastName: 'Martin' },
  { id: '3', firstName: 'Pierre', lastName: 'Bernard' },
  { id: '4', firstName: 'Sophie', lastName: 'Dubois' },
  { id: '5', firstName: 'Antoine', lastName: 'Thomas' }
])

const ownerProperties = computed(() => {
  if (!form.value.ownerId) return []
  
  return [
    { 
      id: '1', 
      address: '123 Rue de la Paix, Paris 75001',
      monthlyRent: 1500
    },
    { 
      id: '2', 
      address: '456 Avenue des Champs, Paris 75008',
      monthlyRent: 2200
    }
  ]
})

const isFormValid = computed(() => {
  return form.value.ownerId && 
         form.value.propertyId && 
         form.value.rentAmount.amount > 0 && 
         form.value.commissionConfig.rate > 0
})

watch(() => form.value.ownerId, () => {
  form.value.propertyId = ''
  calculationResult.value = null
})

watch(() => form.value.propertyId, () => {
  const property = ownerProperties.value.find(p => p.id === form.value.propertyId)
  if (property) {
    form.value.rentAmount.amount = property.monthlyRent
  }
  calculationResult.value = null
})

watch(() => [form.value.rentAmount, form.value.commissionConfig], () => {
  calculationResult.value = null
}, { deep: true })

const buildCommissionConfig = (): CommissionConfig => {
  const config: CommissionConfig = {
    type: form.value.commissionConfig!.type,
    rate: form.value.commissionConfig!.rate
  }
  
  if (minimumAmount.value && minimumAmount.value > 0) {
    config.minimumAmount = { amount: minimumAmount.value, currency: getDefaultCurrency() }
  }
  
  if (maximumAmount.value && maximumAmount.value > 0) {
    config.maximumAmount = { amount: maximumAmount.value, currency: getDefaultCurrency() }
  }
  
  if (form.value.commissionConfig!.firstMonthDiscount && form.value.commissionConfig!.firstMonthDiscount > 0) {
    config.firstMonthDiscount = form.value.commissionConfig!.firstMonthDiscount
  }
  
  if (form.value.commissionConfig!.loyaltyDiscount && form.value.commissionConfig!.loyaltyDiscount > 0) {
    config.loyaltyDiscount = form.value.commissionConfig!.loyaltyDiscount
  }
  
  if (volumeMinimum.value && volumeDiscountRate.value && volumeFromDate.value) {
    config.volumeDiscount = {
      minimumMonthlyVolume: { amount: volumeMinimum.value, currency: getDefaultCurrency() },
      discountRate: volumeDiscountRate.value,
      applicableFrom: volumeFromDate.value
    }
  }
  
  return config
}

const calculateCommission = async () => {
  try {
    loading.value = true
    error.value = null
    
    const request: CommissionCalculationRequest = {
      ownerId: form.value.ownerId,
      propertyId: form.value.propertyId,
      rentAmount: form.value.rentAmount,
      commissionConfig: buildCommissionConfig()
    }
    
    const result = await financialStore.calculateCommission(request)
    calculationResult.value = result
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to calculate commission'
  } finally {
    loading.value = false
  }
}

const resetCalculator = () => {
  form.value = {
    ownerId: '',
    propertyId: '',
    rentAmount: { amount: 0, currency: getDefaultCurrency() },
    commissionConfig: {
      type: 'PERCENTAGE' as CommissionType,
      rate: 10
    }
  }
  
  minimumAmount.value = null
  maximumAmount.value = null
  volumeMinimum.value = null
  volumeDiscountRate.value = null
  volumeFromDate.value = ''
  
  calculationResult.value = null
  error.value = null
  showAdvanced.value = false
}
</script>