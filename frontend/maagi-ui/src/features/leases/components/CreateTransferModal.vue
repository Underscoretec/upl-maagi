<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 overflow-y-auto"
    aria-labelledby="create-transfer-title"
    role="dialog"
    aria-modal="true"
  >
    <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0">
      <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" aria-hidden="true" @click="closeModal"></div>
      <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>

      <div class="inline-block w-full max-w-lg transform overflow-hidden rounded-lg bg-white px-4 pb-4 pt-5 text-left align-bottom shadow-xl transition-all sm:my-8 sm:p-6 sm:align-middle">
        <!-- Header -->
        <div class="mb-4">
          <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-purple-100">
            <ArrowsRightLeftIcon class="h-6 w-6 text-purple-600" />
          </div>
          <div class="mt-3 text-center">
            <h3 id="create-transfer-title" class="text-lg font-semibold leading-6 text-gray-900">
              {{ t('leases.transfers.createTransfer') }}
            </h3>
          </div>
        </div>

        <!-- Error -->
        <div v-if="errorMessage" class="mb-4 rounded-md bg-red-50 p-3">
          <p class="text-sm text-red-700">{{ errorMessage }}</p>
        </div>

        <form @submit.prevent="handleSubmit" class="space-y-4">
          <!-- To Renter ID -->
          <div>
            <label for="xfr-renter" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.transfers.toRenter') }} *
            </label>
            <input
              id="xfr-renter"
              v-model="form.toRenterId"
              type="text"
              required
              :placeholder="t('leases.transfers.toRenterPlaceholder')"
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
            />
          </div>

          <!-- Transfer Type -->
          <div>
            <label for="xfr-type" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.transfers.type') }} *
            </label>
            <select
              id="xfr-type"
              v-model="form.transferType"
              required
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-indigo-600 sm:text-sm sm:leading-6"
            >
              <option value="" disabled>{{ t('leases.transfers.selectType') }}</option>
              <option value="full_transfer">{{ t('leases.transfers.types.full_transfer') }}</option>
              <option value="sublease">{{ t('leases.transfers.types.sublease') }}</option>
              <option value="assignment">{{ t('leases.transfers.types.assignment') }}</option>
            </select>
          </div>

          <!-- Effective Date -->
          <div>
            <label for="xfr-date" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.transfers.effectiveDate') }} *
            </label>
            <input
              id="xfr-date"
              v-model="form.effectiveDate"
              type="date"
              required
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
            />
          </div>

          <!-- Description -->
          <div>
            <label for="xfr-description" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.transfers.description') }} *
            </label>
            <textarea
              id="xfr-description"
              v-model="form.description"
              rows="2"
              required
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
              :placeholder="t('leases.transfers.descriptionPlaceholder')"
            ></textarea>
          </div>

          <!-- Deposit Action -->
          <div>
            <label for="xfr-deposit" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.transfers.depositAction') }}
            </label>
            <select
              id="xfr-deposit"
              v-model="form.depositAction"
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-indigo-600 sm:text-sm sm:leading-6"
            >
              <option value="">{{ t('leases.transfers.selectDepositAction') }}</option>
              <option value="transfer">{{ t('leases.transfers.depositActions.transfer') }}</option>
              <option value="refund_and_collect">{{ t('leases.transfers.depositActions.refund_and_collect') }}</option>
              <option value="retain">{{ t('leases.transfers.depositActions.retain') }}</option>
            </select>
          </div>

          <!-- New Monthly Rent (optional) -->
          <div>
            <label for="xfr-rent" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.transfers.newMonthlyRent') }}
            </label>
            <div class="mt-1 relative rounded-md shadow-sm">
              <input
                id="xfr-rent"
                v-model.number="form.newMonthlyRentAmount"
                type="number"
                min="0"
                class="block w-full rounded-md border-0 py-1.5 pl-3 pr-16 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
              />
              <div class="absolute inset-y-0 right-0 flex items-center pr-3">
                <span class="text-gray-500 sm:text-sm">{{ getDefaultCurrency() }}</span>
              </div>
            </div>
          </div>

          <!-- Transfer Fee (optional) -->
          <div>
            <label for="xfr-fee" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.transfers.transferFee') }}
            </label>
            <div class="mt-1 relative rounded-md shadow-sm">
              <input
                id="xfr-fee"
                v-model.number="form.transferFeeAmount"
                type="number"
                min="0"
                class="block w-full rounded-md border-0 py-1.5 pl-3 pr-16 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
              />
              <div class="absolute inset-y-0 right-0 flex items-center pr-3">
                <span class="text-gray-500 sm:text-sm">{{ getDefaultCurrency() }}</span>
              </div>
            </div>
          </div>

          <!-- Actions -->
          <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
            <button
              type="submit"
              :disabled="!isValid || isSubmitting"
              class="btn-primary w-full justify-center disabled:opacity-50 disabled:cursor-not-allowed sm:col-start-2"
            >
              {{ isSubmitting ? t('leases.transfers.creating') : t('leases.transfers.createTransfer') }}
            </button>
            <button
              type="button"
              class="btn-outline w-full justify-center sm:col-start-1 mt-3 sm:mt-0"
              @click="closeModal"
            >
              {{ t('common.cancel') }}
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
import { ArrowsRightLeftIcon } from '@heroicons/vue/24/outline'
import { getDefaultCurrency } from '@/utils/currency'
import { leaseApi } from '@/services/leaseApi'
import type { TransferType, DepositAction } from '@/types/transfer'

const { t } = useI18n()

const props = defineProps<{
  isOpen: boolean
  leaseId: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'created'): void
}>()

const isSubmitting = ref(false)
const errorMessage = ref('')

const form = ref({
  toRenterId: '',
  transferType: '' as TransferType | '',
  effectiveDate: '',
  description: '',
  depositAction: '' as DepositAction | '',
  newMonthlyRentAmount: 0,
  transferFeeAmount: 0
})

const isValid = computed(() => {
  return !!(form.value.toRenterId.trim() && form.value.transferType && form.value.effectiveDate && form.value.description.trim())
})

watch(() => props.isOpen, (open) => {
  if (open) {
    form.value = { toRenterId: '', transferType: '', effectiveDate: '', description: '', depositAction: '', newMonthlyRentAmount: 0, transferFeeAmount: 0 }
    errorMessage.value = ''
    isSubmitting.value = false
  }
})

function closeModal() {
  if (!isSubmitting.value) emit('close')
}

async function handleSubmit() {
  if (!isValid.value || isSubmitting.value) return
  isSubmitting.value = true
  errorMessage.value = ''

  try {
    await leaseApi.createTransfer(props.leaseId, {
      toRenterId: form.value.toRenterId,
      transferType: form.value.transferType as TransferType,
      effectiveDate: form.value.effectiveDate,
      description: form.value.description,
      depositAction: form.value.depositAction ? form.value.depositAction as DepositAction : undefined,
      newMonthlyRent: form.value.newMonthlyRentAmount > 0 ? { amount: form.value.newMonthlyRentAmount, currency: getDefaultCurrency() } : undefined,
      transferFee: form.value.transferFeeAmount > 0 ? { amount: form.value.transferFeeAmount, currency: getDefaultCurrency() } : undefined
    })
    emit('created')
  } catch (err: any) {
    errorMessage.value = err?.response?.data?.message || err?.message || t('leases.transfers.createFailed')
  } finally {
    isSubmitting.value = false
  }
}
</script>
