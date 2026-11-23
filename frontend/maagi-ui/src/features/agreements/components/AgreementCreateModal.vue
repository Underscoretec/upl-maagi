<template>
  <div class="fixed inset-0 z-50 overflow-y-auto">
    <div class="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
      <!-- Background overlay -->
      <div class="fixed inset-0 transition-opacity" aria-hidden="true">
        <div class="absolute inset-0 bg-gray-500 opacity-75" @click="$emit('close')"></div>
      </div>

      <!-- Modal panel -->
      <div class="inline-block align-bottom bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-4xl sm:w-full">
        <form @submit.prevent="createAgreement">
          <div class="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
            <!-- Header -->
            <div class="flex items-center justify-between mb-6">
              <h3 class="text-lg leading-6 font-medium text-gray-900">{{ $t('agreement.create') }}</h3>
              <button
                type="button"
                @click="$emit('close')"
                class="text-gray-400 hover:text-gray-500 focus:outline-none focus:text-gray-500 transition ease-in-out duration-150"
              >
                <svg class="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                </svg>
              </button>
            </div>

            <!-- Error Display -->
            <div v-if="error" class="mb-4 bg-red-50 border border-red-200 rounded-md p-4">
              <div class="flex">
                <svg class="h-5 w-5 text-red-400" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
                  <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
                </svg>
                <div class="ml-3">
                  <p class="text-sm text-red-800">{{ error }}</p>
                </div>
              </div>
            </div>

            <!-- Form -->
            <div class="space-y-6">
              <!-- Basic Information -->
              <div class="grid grid-cols-1 gap-6 sm:grid-cols-2">
                <div>
                  <label for="agreementNumber" class="block text-sm font-medium text-gray-700">
                    {{ $t('agreement.agreementNumber') }} <span class="text-red-500">*</span>
                  </label>
                  <input
                    id="agreementNumber"
                    v-model="formData.agreementNumber"
                    type="text"
                    required
                    class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                    :placeholder="$t('agreement.agreementNumberPlaceholder')"
                  >
                </div>
                
                <div>
                  <label for="agreementType" class="block text-sm font-medium text-gray-700">
                    {{ $t('agreement.type.title') }} <span class="text-red-500">*</span>
                  </label>
                  <select
                    id="agreementType"
                    v-model="formData.agreementType"
                    required
                    class="mt-1 block w-full pl-3 pr-10 py-2 text-base border-gray-300 focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm rounded-md"
                  >
                    <option value="">{{ $t('common.select') }}</option>
                    <option value="standard">{{ $t('agreement.type.standard') }}</option>
                    <option value="exclusive">{{ $t('agreement.type.exclusive') }}</option>
                    <option value="non_exclusive">{{ $t('agreement.type.nonExclusive') }}</option>
                    <option value="custom">{{ $t('agreement.type.custom') }}</option>
                  </select>
                </div>
              </div>

              <!-- Owner Selection (Simplified - you would implement a proper owner picker) -->
              <div>
                <label for="ownerId" class="block text-sm font-medium text-gray-700">
                  {{ $t('agreement.owner') }} <span class="text-red-500">*</span>
                </label>
                <input
                  id="ownerId"
                  v-model="formData.ownerId"
                  type="text"
                  required
                  class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                  :placeholder="$t('agreement.ownerIdPlaceholder')"
                >
              </div>

              <!-- Dates -->
              <div class="grid grid-cols-1 gap-6 sm:grid-cols-2">
                <div>
                  <label for="startDate" class="block text-sm font-medium text-gray-700">
                    {{ $t('agreement.startDate') }} <span class="text-red-500">*</span>
                  </label>
                  <input
                    id="startDate"
                    v-model="formData.startDate"
                    type="date"
                    required
                    class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                  >
                </div>
                
                <div>
                  <label for="endDate" class="block text-sm font-medium text-gray-700">
                    {{ $t('agreement.endDate') }}
                  </label>
                  <input
                    id="endDate"
                    v-model="formData.endDate"
                    type="date"
                    class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                  >
                </div>
              </div>

              <!-- Financial Terms -->
              <div class="space-y-4">
                <h4 class="text-md font-medium text-gray-900">{{ $t('agreement.financialTerms') }}</h4>
                
                <div class="grid grid-cols-1 gap-6 sm:grid-cols-3">
                  <div>
                    <label for="managementFeeType" class="block text-sm font-medium text-gray-700">
                      {{ $t('agreement.managementFeeType') }} <span class="text-red-500">*</span>
                    </label>
                    <select
                      id="managementFeeType"
                      v-model="formData.managementFeeType"
                      required
                      class="mt-1 block w-full pl-3 pr-10 py-2 text-base border-gray-300 focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm rounded-md"
                    >
                      <option value="">{{ $t('common.select') }}</option>
                      <option value="percentage">{{ $t('agreement.feeType.percentage') }}</option>
                      <option value="fixed">{{ $t('agreement.feeType.fixed') }}</option>
                      <option value="hybrid">{{ $t('agreement.feeType.hybrid') }}</option>
                    </select>
                  </div>
                  
                  <div v-if="formData.managementFeeType === 'percentage' || formData.managementFeeType === 'hybrid'">
                    <label for="managementFeePercentage" class="block text-sm font-medium text-gray-700">
                      {{ $t('agreement.managementFeePercentage') }}
                    </label>
                    <input
                      id="managementFeePercentage"
                      v-model.number="formData.managementFeePercentage"
                      type="number"
                      step="0.01"
                      min="0"
                      max="100"
                      class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                      placeholder="8.5"
                    >
                  </div>
                  
                  <div v-if="formData.managementFeeType === 'fixed' || formData.managementFeeType === 'hybrid'">
                    <label for="managementFeeFixedAmount" class="block text-sm font-medium text-gray-700">
                      {{ $t('agreement.managementFeeFixed') }}
                    </label>
                    <input
                      id="managementFeeFixedAmount"
                      v-model.number="formData.managementFeeFixedAmount"
                      type="number"
                      step="0.01"
                      min="0"
                      class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                      placeholder="50000"
                    >
                  </div>
                </div>
              </div>

              <!-- Additional Terms -->
              <div>
                <label for="notes" class="block text-sm font-medium text-gray-700">
                  {{ $t('common.notes') }}
                </label>
                <textarea
                  id="notes"
                  v-model="formData.notes"
                  rows="3"
                  class="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                  :placeholder="$t('agreement.notesPlaceholder')"
                ></textarea>
              </div>
            </div>
          </div>

          <!-- Footer -->
          <div class="bg-gray-50 px-4 py-3 sm:px-6 sm:flex sm:flex-row-reverse">
            <button
              type="submit"
              :disabled="loading"
              class="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-blue-600 text-base font-medium text-white hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 sm:ml-3 sm:w-auto sm:text-sm disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <svg v-if="loading" class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              {{ loading ? $t('common.creating') : $t('common.create') }}
            </button>
            <button
              type="button"
              @click="$emit('close')"
              class="mt-3 w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 sm:mt-0 sm:ml-3 sm:w-auto sm:text-sm"
            >
              {{ $t('common.cancel') }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'
import { useAgreementStore } from '@/stores/agreement'
import type { CreateAgreementRequest } from '@/stores/agreement'

const { t } = useI18n()
const agreementStore = useAgreementStore()

// Define emits
defineEmits<{
  close: []
  created: [agreement: any]
}>()

// State
const formData = ref<CreateAgreementRequest>({
  ownerId: '',
  agencyId: 'agency-id', // This would come from auth context
  agreementNumber: '',
  agreementType: 'standard' as any,
  propertyScope: 'specific' as any,
  startDate: '',
  managementFeeType: 'percentage' as any,
  managementFeeCurrency: getDefaultCurrency()
})

// Computed
const loading = computed(() => agreementStore.loading)
const error = computed(() => agreementStore.error)

// Methods
const createAgreement = async () => {
  try {
    const agreement = await agreementStore.createAgreement(formData.value)
    emit('created', agreement)
  } catch (err) {
    // Error is handled by the store
    console.error('Failed to create agreement:', err)
  }
}
</script>