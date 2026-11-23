<template>
  <div class="space-y-6">
    <!-- One-Time Fees Section -->
    <div class="card">
      <div class="px-4 py-3 border-b border-gray-200 flex items-center justify-between">
        <h3 class="text-lg font-medium text-gray-900">
          {{ $t('leases.fees.oneTime.title') }}
        </h3>
        <button
          type="button"
          class="btn btn-sm btn-secondary"
          @click="addOneTimeFee"
        >
          <PlusIcon class="h-4 w-4 mr-1" />
          {{ $t('leases.fees.addFee') }}
        </button>
      </div>
      <div class="p-4">
        <p v-if="!modelValue.oneTimeFees.length" class="text-sm text-gray-500 text-center py-4">
          {{ $t('leases.fees.oneTime.empty') }}
        </p>
        <div v-else class="space-y-4">
          <div
            v-for="(fee, index) in modelValue.oneTimeFees"
            :key="`onetime-${index}`"
            class="border border-gray-200 rounded-lg p-4"
          >
            <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
              <!-- Fee Name -->
              <div>
                <label class="label">{{ $t('leases.fees.name') }} *</label>
                <input
                  v-model="fee.name"
                  type="text"
                  class="input"
                  :placeholder="$t('leases.fees.namePlaceholder')"
                  required
                />
              </div>

              <!-- Amount -->
              <div>
                <label class="label">{{ $t('leases.fees.amount') }} *</label>
                <div class="flex items-center gap-2">
                  <input
                    v-model.number="fee.amount"
                    type="number"
                    min="0"
                    step="100"
                    class="input flex-1"
                    :placeholder="$t('leases.fees.amountPlaceholder')"
                    required
                  />
                  <span class="text-sm text-gray-500 whitespace-nowrap">{{ currencySymbol }}</span>
                </div>
              </div>

              <!-- Refundable -->
              <div class="flex items-center pt-6">
                <input
                  :id="`refundable-${index}`"
                  v-model="fee.refundable"
                  type="checkbox"
                  class="h-4 w-4 text-blue-600 border-gray-300 rounded focus:ring-blue-500"
                />
                <label :for="`refundable-${index}`" class="ml-2 text-sm text-gray-700">
                  {{ $t('leases.fees.refundable') }}
                </label>
              </div>

              <!-- Mandatory -->
              <div class="flex items-center pt-6">
                <input
                  :id="`mandatory-onetime-${index}`"
                  v-model="fee.mandatory"
                  type="checkbox"
                  class="h-4 w-4 text-blue-600 border-gray-300 rounded focus:ring-blue-500"
                />
                <label :for="`mandatory-onetime-${index}`" class="ml-2 text-sm text-gray-700">
                  {{ $t('leases.fees.mandatory') }}
                </label>
              </div>
            </div>

            <!-- Description and Actions -->
            <div class="mt-4 flex items-start gap-4">
              <div class="flex-1">
                <label class="label">{{ $t('leases.fees.description') }}</label>
                <input
                  v-model="fee.description"
                  type="text"
                  class="input"
                  :placeholder="$t('leases.fees.descriptionPlaceholder')"
                />
              </div>
              <button
                type="button"
                class="mt-6 p-2 text-red-600 hover:bg-red-50 rounded-md"
                @click="removeOneTimeFee(index)"
                :title="$t('common.delete')"
              >
                <TrashIcon class="h-5 w-5" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Recurring Fees Section -->
    <div class="card">
      <div class="px-4 py-3 border-b border-gray-200 flex items-center justify-between">
        <h3 class="text-lg font-medium text-gray-900">
          {{ $t('leases.fees.recurring.title') }}
        </h3>
        <button
          type="button"
          class="btn btn-sm btn-secondary"
          @click="addRecurringFee"
        >
          <PlusIcon class="h-4 w-4 mr-1" />
          {{ $t('leases.fees.addFee') }}
        </button>
      </div>
      <div class="p-4">
        <p v-if="!modelValue.recurringFees.length" class="text-sm text-gray-500 text-center py-4">
          {{ $t('leases.fees.recurring.empty') }}
        </p>
        <div v-else class="space-y-4">
          <div
            v-for="(fee, index) in modelValue.recurringFees"
            :key="`recurring-${index}`"
            class="border border-gray-200 rounded-lg p-4"
          >
            <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
              <!-- Fee Name -->
              <div>
                <label class="label">{{ $t('leases.fees.name') }} *</label>
                <input
                  v-model="fee.name"
                  type="text"
                  class="input"
                  :placeholder="$t('leases.fees.namePlaceholder')"
                  required
                />
              </div>

              <!-- Amount -->
              <div>
                <label class="label">{{ $t('leases.fees.amount') }} *</label>
                <div class="flex items-center gap-2">
                  <input
                    v-model.number="fee.amount"
                    type="number"
                    min="0"
                    step="100"
                    class="input flex-1"
                    :placeholder="$t('leases.fees.amountPlaceholder')"
                    required
                  />
                  <span class="text-sm text-gray-500 whitespace-nowrap">{{ currencySymbol }}</span>
                </div>
              </div>

              <!-- Frequency -->
              <div>
                <label class="label">{{ $t('leases.fees.frequency') }} *</label>
                <select v-model="fee.frequency" class="input" required>
                  <option value="monthly">{{ $t('common.frequency.monthly') }}</option>
                  <option value="quarterly">{{ $t('common.frequency.quarterly') }}</option>
                  <option value="annually">{{ $t('common.frequency.yearly') }}</option>
                </select>
              </div>

              <!-- Mandatory -->
              <div class="flex items-center pt-6">
                <input
                  :id="`mandatory-recurring-${index}`"
                  v-model="fee.mandatory"
                  type="checkbox"
                  class="h-4 w-4 text-blue-600 border-gray-300 rounded focus:ring-blue-500"
                />
                <label :for="`mandatory-recurring-${index}`" class="ml-2 text-sm text-gray-700">
                  {{ $t('leases.fees.mandatory') }}
                </label>
              </div>
            </div>

            <!-- Description and Actions -->
            <div class="mt-4 flex items-start gap-4">
              <div class="flex-1">
                <label class="label">{{ $t('leases.fees.description') }}</label>
                <input
                  v-model="fee.description"
                  type="text"
                  class="input"
                  :placeholder="$t('leases.fees.descriptionPlaceholder')"
                />
              </div>
              <button
                type="button"
                class="mt-6 p-2 text-red-600 hover:bg-red-50 rounded-md"
                @click="removeRecurringFee(index)"
                :title="$t('common.delete')"
              >
                <TrashIcon class="h-5 w-5" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { PlusIcon, TrashIcon } from '@heroicons/vue/24/outline'
import { getDefaultCurrency } from '@/utils/currency'
import type { RentalFees, RentalFee } from '@/types/lease'

interface Props {
  modelValue: RentalFees
  currency?: string
}

const props = withDefaults(defineProps<Props>(), {
  currency: getDefaultCurrency()
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: RentalFees): void
}>()

const currencySymbol = computed(() => {
  const symbols: Record<string, string> = {
    XOF: 'FCFA',
    USD: '$',
    EUR: '€',
    GBP: '£'
  }
  return symbols[props.currency] || props.currency
})

const createOneTimeFee = (): RentalFee => ({
  name: '',
  description: '',
  amount: 0,
  currency: props.currency,
  feeType: 'one_time',
  refundable: false,
  mandatory: true,
  taxExempt: false
})

const createRecurringFee = (): RentalFee => ({
  name: '',
  description: '',
  amount: 0,
  currency: props.currency,
  feeType: 'recurring',
  frequency: 'monthly',
  refundable: false,
  mandatory: true,
  taxExempt: false
})

const addOneTimeFee = () => {
  const updated = {
    ...props.modelValue,
    oneTimeFees: [...props.modelValue.oneTimeFees, createOneTimeFee()]
  }
  emit('update:modelValue', updated)
}

const removeOneTimeFee = (index: number) => {
  const updated = {
    ...props.modelValue,
    oneTimeFees: props.modelValue.oneTimeFees.filter((_, i) => i !== index)
  }
  emit('update:modelValue', updated)
}

const addRecurringFee = () => {
  const updated = {
    ...props.modelValue,
    recurringFees: [...props.modelValue.recurringFees, createRecurringFee()]
  }
  emit('update:modelValue', updated)
}

const removeRecurringFee = (index: number) => {
  const updated = {
    ...props.modelValue,
    recurringFees: props.modelValue.recurringFees.filter((_, i) => i !== index)
  }
  emit('update:modelValue', updated)
}
</script>

<style scoped>
.card {
  @apply bg-white rounded-lg shadow-sm border border-gray-200;
}

.label {
  @apply block text-sm font-medium text-gray-700 mb-1;
}

.input {
  @apply block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm;
}

.btn {
  @apply inline-flex items-center justify-center font-medium rounded-md focus:outline-none focus:ring-2 focus:ring-offset-2;
}

.btn-sm {
  @apply px-3 py-1.5 text-sm;
}

.btn-secondary {
  @apply border border-gray-300 text-gray-700 bg-white hover:bg-gray-50 focus:ring-blue-500;
}
</style>
