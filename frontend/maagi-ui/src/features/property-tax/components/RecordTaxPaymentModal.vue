<template>
  <TransitionRoot appear :show="isOpen" as="template">
    <Dialog as="div" class="relative z-50" @close="handleClose">
      <TransitionChild
        as="template"
        enter="duration-300 ease-out"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="duration-200 ease-in"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black/30" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="duration-300 ease-out"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="duration-200 ease-in"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-lg transform overflow-hidden rounded-lg bg-white shadow-xl transition-all">
              <!-- Header -->
              <div class="border-b border-gray-200 px-6 py-4">
                <div class="flex items-center justify-between">
                  <DialogTitle class="text-lg font-medium text-gray-900">
                    {{ t('propertyTax.payment.recordPayment') }}
                  </DialogTitle>
                  <button @click="handleClose" class="text-gray-400 hover:text-gray-500">
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>
              </div>

              <!-- Content -->
              <div class="px-6 py-4">
                <!-- Property Info -->
                <div class="mb-6 p-3 bg-gray-50 rounded-lg">
                  <div class="text-sm font-medium text-gray-900">{{ declaration?.propertyName }}</div>
                  <div class="text-xs text-gray-500">{{ titledName(declaration?.ownerName, declaration?.ownerSalutation, t) }}</div>
                </div>

                <!-- Warning: Missing Tax Account -->
                <div v-if="!hasTaxAccountId" class="mb-6 p-4 bg-amber-50 border border-amber-200 rounded-lg">
                  <div class="flex">
                    <svg class="h-5 w-5 text-amber-400 mr-2 flex-shrink-0" viewBox="0 0 20 20" fill="currentColor">
                      <path fill-rule="evenodd" d="M8.485 2.495c.673-1.167 2.357-1.167 3.03 0l6.28 10.875c.673 1.167-.17 2.625-1.516 2.625H3.72c-1.347 0-2.189-1.458-1.515-2.625L8.485 2.495zM10 5a.75.75 0 01.75.75v3.5a.75.75 0 01-1.5 0v-3.5A.75.75 0 0110 5zm0 9a1 1 0 100-2 1 1 0 000 2z" clip-rule="evenodd" />
                    </svg>
                    <div>
                      <h3 class="text-sm font-medium text-amber-800">Tax Account Required</h3>
                      <p class="mt-1 text-sm text-amber-700">
                        This tax declaration is not linked to a Tax Account.
                        Please create a Tax Account for this property first before recording payments.
                      </p>
                    </div>
                  </div>
                </div>

                <form @submit.prevent="handleSubmit" class="space-y-4">
                  <!-- Payment Month -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      {{ t('propertyTax.payment.paymentMonth') || 'Payment Month' }}
                    </label>
                    <select v-model="form.paymentMonth" class="input w-full" required>
                      <option v-for="month in 12" :key="month" :value="month">
                        {{ getMonthName(month) }} {{ declaration?.taxYear }}
                      </option>
                    </select>
                    <p class="mt-1 text-xs text-gray-500">
                      Quarter: Q{{ getQuarterForMonth(form.paymentMonth) }}
                      (Due: {{ getQuarterDueDate(form.paymentMonth) }})
                    </p>
                  </div>

                  <!-- Amount Due Info -->
                  <div class="p-3 bg-blue-50 rounded-lg">
                    <div class="flex justify-between items-center">
                      <span class="text-sm text-gray-600">{{ t('propertyTax.installment.amount') }}</span>
                      <span class="text-sm font-medium text-gray-900">{{ formatMoney(quarterlyAmount) }}</span>
                    </div>
                    <div class="flex justify-between items-center mt-1">
                      <span class="text-sm text-gray-600">{{ t('propertyTax.installment.paidAmount') }}</span>
                      <span class="text-sm font-medium text-green-600">{{ formatMoney(quarterPaidAmount) }}</span>
                    </div>
                    <div class="flex justify-between items-center mt-1 pt-1 border-t border-blue-200">
                      <span class="text-sm text-gray-600">{{ t('propertyTax.installment.remainingAmount') }}</span>
                      <span class="text-sm font-medium" :class="quarterRemainingAmount > 0 ? 'text-red-600' : 'text-green-600'">
                        {{ formatMoney(quarterRemainingAmount) }}
                      </span>
                    </div>
                  </div>

                  <!-- Payment Amount -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      {{ t('propertyTax.payment.amount') }}
                    </label>
                    <div class="relative">
                      <input
                        v-model.number="form.amount"
                        type="number"
                        min="0"
                        step="100"
                        class="input w-full pr-16"
                        :placeholder="quarterRemainingAmount.toString()"
                        required
                      >
                      <span class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500 text-sm">{{ currencySymbol() }}</span>
                    </div>
                    <div class="mt-1 flex gap-2">
                      <button
                        type="button"
                        @click="form.amount = quarterRemainingAmount"
                        class="text-xs text-blue-600 hover:underline"
                      >
                        Full remaining
                      </button>
                      <button
                        type="button"
                        @click="form.amount = quarterlyAmount"
                        class="text-xs text-blue-600 hover:underline"
                      >
                        Full quarter
                      </button>
                    </div>
                  </div>

                  <!-- Payment Date -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      {{ t('propertyTax.payment.paymentDate') }}
                    </label>
                    <input
                      v-model="form.paymentDate"
                      type="date"
                      class="input w-full"
                      required
                    >
                  </div>

                  <!-- Payment Method -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      {{ t('propertyTax.payment.paymentMethod') }}
                    </label>
                    <div class="grid grid-cols-2 gap-2">
                      <label
                        v-for="method in paymentMethods"
                        :key="method.value"
                        class="relative flex cursor-pointer rounded-lg border p-3 focus:outline-none"
                        :class="form.paymentMethod === method.value ? 'border-blue-500 bg-blue-50' : 'border-gray-200 hover:bg-gray-50'"
                      >
                        <input
                          type="radio"
                          v-model="form.paymentMethod"
                          :value="method.value"
                          class="sr-only"
                        >
                        <span class="flex flex-col">
                          <span class="block text-sm font-medium" :class="form.paymentMethod === method.value ? 'text-blue-900' : 'text-gray-900'">
                            {{ t(`propertyTax.payment.methods.${method.value}`) }}
                          </span>
                        </span>
                        <CheckCircleIcon
                          v-if="form.paymentMethod === method.value"
                          class="h-5 w-5 text-blue-600 absolute top-2 right-2"
                        />
                      </label>
                    </div>
                  </div>

                  <!-- Transaction Reference -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      {{ t('propertyTax.payment.transactionReference') }}
                    </label>
                    <input
                      v-model="form.reference"
                      type="text"
                      class="input w-full"
                      placeholder="e.g., VIR-0915-2025"
                    >
                  </div>

                  <!-- Notes -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">
                      {{ t('propertyTax.payment.notes') }}
                    </label>
                    <textarea
                      v-model="form.notes"
                      rows="2"
                      class="input w-full"
                      placeholder="Optional notes about this payment..."
                    ></textarea>
                  </div>
                </form>
              </div>

              <!-- Footer -->
              <div class="border-t border-gray-200 px-6 py-4 bg-gray-50 flex justify-end space-x-3">
                <button @click="handleClose" class="btn-outline">
                  {{ t('common.cancel') }}
                </button>
                <button
                  @click="handleSubmit"
                  :disabled="submitting || !isFormValid"
                  class="btn-primary"
                >
                  <span v-if="submitting" class="flex items-center">
                    <svg class="animate-spin h-4 w-4 mr-2" viewBox="0 0 24 24">
                      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" fill="none" />
                      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
                    </svg>
                    {{ t('common.saving') }}
                  </span>
                  <span v-else>
                    {{ t('propertyTax.payment.recordPayment') }}
                  </span>
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { formatCalendarDate } from '@/utils/date'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild
} from '@headlessui/vue'
import { XMarkIcon, CheckCircleIcon } from '@heroicons/vue/24/outline'
import propertyTaxApi, { type TaxDeclaration } from '@/services/propertyTaxApi'
import { formatMoney, currencySymbol } from '@/utils/currency'

const props = defineProps<{
  isOpen: boolean
  declaration: TaxDeclaration | null
}>()

const emit = defineEmits<{
  close: []
  success: []
}>()

const { t } = useI18n()

// Form state
const submitting = ref(false)
const form = ref({
  paymentMonth: new Date().getMonth() + 1,
  amount: 0,
  paymentDate: new Date().toISOString().split('T')[0],
  paymentMethod: 'bank_transfer',
  reference: '',
  notes: ''
})

// Payment methods
const paymentMethods = [
  { value: 'bank_transfer' },
  { value: 'check' },
  { value: 'cash' },
  { value: 'online' }
]

// Computed
const quarterlyAmount = computed(() => {
  if (!props.declaration?.annualTax) return 0
  const annual = typeof props.declaration.annualTax === 'object'
    ? props.declaration.annualTax.amount
    : props.declaration.annualTax * 100
  return Math.round(annual / 4)
})

const currentQuarter = computed(() => getQuarterForMonth(form.value.paymentMonth))

const quarterPaidAmount = computed(() => {
  if (!props.declaration?.installments) return 0
  const installment = props.declaration.installments[currentQuarter.value - 1]
  return installment?.paid_amount?.amount || 0
})

const quarterRemainingAmount = computed(() => {
  return Math.max(0, quarterlyAmount.value - quarterPaidAmount.value)
})

// Helper to check if a string is a valid non-empty UUID (not all zeros)
const isValidUUID = (id: string | undefined | null): boolean => {
  if (!id) return false
  // Check for empty UUID (all zeros)
  if (id === '00000000-0000-0000-0000-000000000000') return false
  // Basic UUID format check
  return /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(id)
}

// Check if the declaration has a valid tax account ID
const hasTaxAccountId = computed(() => {
  return isValidUUID(props.declaration?.taxAccountId)
})

const isFormValid = computed(() => {
  return hasTaxAccountId.value && form.value.amount > 0 && form.value.paymentDate && form.value.paymentMethod
})

// Methods
// formatMoney imported from @/utils/currency — accepts number or Money object

function getMonthName(month: number): string {
  return formatCalendarDate(new Date(Date.UTC(2025, month - 1, 1)), { format: { month: 'long' } })
}

function getQuarterForMonth(month: number): number {
  return Math.ceil(month / 3)
}

function getQuarterDueDate(month: number): string {
  const quarter = getQuarterForMonth(month)
  const dueMonths: Record<number, string> = {
    1: 'Mar 15',
    2: 'Jun 15',
    3: 'Sep 15',
    4: 'Dec 15'
  }
  return dueMonths[quarter]
}

function handleClose() {
  if (!submitting.value) {
    emit('close')
  }
}

async function handleSubmit() {
  if (!props.declaration || !isFormValid.value || !hasTaxAccountId.value) return

  // Ensure we have a valid taxAccountId - never use declaration.id as fallback
  const taxAccountId = props.declaration.taxAccountId
  if (!taxAccountId) {
    console.error('Cannot record payment: Tax Account ID is missing')
    return
  }

  submitting.value = true
  try {
    await propertyTaxApi.recordTaxPayment({
      taxAccountId,
      taxYear: props.declaration.taxYear,
      amount: form.value.amount, // Amount is already in minor units for XOF (no cents)
      paymentDate: form.value.paymentDate,
      paymentMonth: form.value.paymentMonth,
      paymentMethod: form.value.paymentMethod,
      reference: form.value.reference || undefined
    })

    emit('success')
    handleClose()
  } catch (error) {
    console.error('Failed to record payment:', error)
    // TODO: Show error notification
  } finally {
    submitting.value = false
  }
}

// Reset form when modal opens
watch(() => props.isOpen, (isOpen) => {
  if (isOpen) {
    form.value = {
      paymentMonth: new Date().getMonth() + 1,
      amount: 0,
      paymentDate: new Date().toISOString().split('T')[0],
      paymentMethod: 'bank_transfer',
      reference: '',
      notes: ''
    }
  }
})
</script>
