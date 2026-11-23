<template>
  <div class="fixed inset-0 z-50 overflow-y-auto" aria-labelledby="modal-title" role="dialog" aria-modal="true">
    <div class="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
      <!-- Background overlay -->
      <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" aria-hidden="true" @click="$emit('cancel')"></div>

      <!-- Center modal -->
      <span class="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

      <div class="relative inline-block align-bottom bg-white rounded-lg px-4 pt-5 pb-4 text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full sm:p-6">
        <div>
          <div class="mx-auto flex items-center justify-center h-12 w-12 rounded-full bg-primary-100">
            <CurrencyDollarIcon class="h-6 w-6 text-primary-600" />
          </div>
          <div class="mt-3 text-center sm:mt-5">
            <h3 class="text-lg leading-6 font-medium text-gray-900" id="modal-title">
              {{ $t('property.bulk.updateRentTitle') }}
            </h3>
            <div class="mt-2">
              <p class="text-sm text-gray-500">
                {{ $t('property.bulk.updateRentDescription', { count: selectedCount }) }}
              </p>
            </div>
          </div>

          <!-- Rent Update Form -->
          <div class="mt-6 space-y-4">
            <!-- Update Type -->
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('property.bulk.updateType') }}
              </label>
              <div class="grid grid-cols-2 gap-3">
                <button
                  @click="updateType = 'percentage'"
                  :class="[
                    'px-4 py-2 text-sm font-medium rounded-md border transition-colors',
                    updateType === 'percentage'
                      ? 'bg-primary-50 border-primary-500 text-primary-700'
                      : 'bg-white border-gray-300 text-gray-700 hover:bg-gray-50'
                  ]"
                >
                  {{ $t('property.bulk.percentage') }}
                </button>
                <button
                  @click="updateType = 'fixed'"
                  :class="[
                    'px-4 py-2 text-sm font-medium rounded-md border transition-colors',
                    updateType === 'fixed'
                      ? 'bg-primary-50 border-primary-500 text-primary-700'
                      : 'bg-white border-gray-300 text-gray-700 hover:bg-gray-50'
                  ]"
                >
                  {{ $t('property.bulk.fixedAmount') }}
                </button>
              </div>
            </div>

            <!-- Percentage Input -->
            <div v-if="updateType === 'percentage'">
              <label for="percentage" class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('property.bulk.percentageChange') }}
              </label>
              <div class="relative">
                <input
                  id="percentage"
                  v-model.number="percentage"
                  type="number"
                  step="0.1"
                  min="-100"
                  max="100"
                  class="input pr-12"
                  :placeholder="$t('property.bulk.enterPercentage')"
                />
                <div class="absolute inset-y-0 right-0 pr-3 flex items-center pointer-events-none">
                  <span class="text-gray-500 sm:text-sm">%</span>
                </div>
              </div>
              <p class="mt-1 text-sm text-gray-500">
                {{ $t('property.bulk.positiveIncrease') }}
              </p>
            </div>

            <!-- Fixed Amount Input -->
            <div v-if="updateType === 'fixed'">
              <label for="amount" class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('property.bulk.rentAmount') }}
              </label>
              <div class="relative">
                <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                  <span class="text-gray-500 sm:text-sm">XOF</span>
                </div>
                <input
                  id="amount"
                  v-model.number="fixedAmount"
                  type="number"
                  step="1000"
                  min="0"
                  class="input pl-16"
                  :placeholder="$t('property.bulk.enterAmount')"
                />
              </div>
            </div>

            <!-- Preview -->
            <div v-if="showPreview" class="bg-blue-50 border border-blue-200 rounded-md p-4">
              <div class="flex">
                <InformationCircleIcon class="h-5 w-5 text-blue-400 mr-2" />
                <div class="text-sm text-blue-700">
                  <p class="font-medium">{{ $t('property.bulk.preview') }}:</p>
                  <p v-if="updateType === 'percentage'" class="mt-1">
                    {{ percentage > 0 ? '+' : '' }}{{ percentage }}% {{ $t('property.bulk.change') }}
                  </p>
                  <p v-else class="mt-1">
                    {{ $t('property.bulk.setTo') }} {{ formatCurrency(fixedAmount) }}
                  </p>
                </div>
              </div>
            </div>

            <!-- Warning -->
            <div class="bg-yellow-50 border border-yellow-200 rounded-md p-4">
              <div class="flex">
                <ExclamationTriangleIcon class="h-5 w-5 text-yellow-400 mr-2" />
                <div class="text-sm text-yellow-700">
                  {{ $t('property.bulk.rentWarning') }}
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Actions -->
        <div class="mt-6 sm:mt-8 sm:flex sm:flex-row-reverse gap-3">
          <button
            type="button"
            @click="handleConfirm"
            :disabled="!canConfirm || loading"
            class="btn-primary w-full sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <span v-if="loading" class="flex items-center justify-center">
              <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              {{ $t('common.processing') }}
            </span>
            <span v-else>{{ $t('property.bulk.updateRent') }}</span>
          </button>
          <button
            type="button"
            @click="$emit('cancel')"
            :disabled="loading"
            class="btn-outline w-full sm:w-auto mt-3 sm:mt-0"
          >
            {{ $t('common.cancel') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'
import {
  CurrencyDollarIcon,
  InformationCircleIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'

const { t } = useI18n()

// Props
interface Props {
  selectedCount: number
  loading?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  loading: false
})

// Emits
const emit = defineEmits<{
  confirm: [value: { type: 'percentage' | 'fixed', value: number }]
  cancel: []
}>()

// Component state
const updateType = ref<'percentage' | 'fixed'>('percentage')
const percentage = ref<number>(0)
const fixedAmount = ref<number>(0)

// Computed
const showPreview = computed(() => {
  if (updateType.value === 'percentage') {
    return percentage.value !== 0
  }
  return fixedAmount.value > 0
})

const canConfirm = computed(() => {
  if (updateType.value === 'percentage') {
    return percentage.value !== 0 && percentage.value >= -100 && percentage.value <= 100
  }
  return fixedAmount.value > 0
})

// Methods
function handleConfirm() {
  if (canConfirm.value) {
    const value = updateType.value === 'percentage' ? percentage.value : fixedAmount.value
    emit('confirm', { type: updateType.value, value })
  }
}

function formatCurrency(amount: number): string {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0
  }).format(amount)
}
</script>
