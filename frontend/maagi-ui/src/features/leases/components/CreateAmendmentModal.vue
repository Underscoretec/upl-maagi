<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 overflow-y-auto"
    aria-labelledby="create-amendment-title"
    role="dialog"
    aria-modal="true"
  >
    <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0">
      <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" aria-hidden="true" @click="closeModal"></div>
      <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>

      <div class="inline-block w-full max-w-lg transform overflow-hidden rounded-lg bg-white px-4 pb-4 pt-5 text-left align-bottom shadow-xl transition-all sm:my-8 sm:p-6 sm:align-middle">
        <!-- Header -->
        <div class="mb-4">
          <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-blue-100">
            <DocumentTextIcon class="h-6 w-6 text-blue-600" />
          </div>
          <div class="mt-3 text-center">
            <h3 id="create-amendment-title" class="text-lg font-semibold leading-6 text-gray-900">
              {{ t('leases.amendments.createAmendment') }}
            </h3>
          </div>
        </div>

        <!-- Error -->
        <div v-if="errorMessage" class="mb-4 rounded-md bg-red-50 p-3">
          <p class="text-sm text-red-700">{{ errorMessage }}</p>
        </div>

        <form @submit.prevent="handleSubmit" class="space-y-4">
          <!-- Amendment Type -->
          <div>
            <label for="amd-type" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.amendments.type') }} *
            </label>
            <select
              id="amd-type"
              v-model="form.amendmentType"
              required
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-indigo-600 sm:text-sm sm:leading-6"
            >
              <option value="" disabled>{{ t('leases.amendments.selectType') }}</option>
              <option value="rent_change">{{ t('leases.amendments.types.rent_change') }}</option>
              <option value="term_extension">{{ t('leases.amendments.types.term_extension') }}</option>
              <option value="term_modification">{{ t('leases.amendments.types.term_modification') }}</option>
              <option value="party_change">{{ t('leases.amendments.types.party_change') }}</option>
              <option value="other">{{ t('leases.amendments.types.other') }}</option>
            </select>
          </div>

          <!-- Effective Date -->
          <div>
            <label for="amd-date" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.amendments.effectiveDate') }} *
            </label>
            <input
              id="amd-date"
              v-model="form.effectiveDate"
              type="date"
              required
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
            />
          </div>

          <!-- Description -->
          <div>
            <label for="amd-description" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.amendments.description') }} *
            </label>
            <textarea
              id="amd-description"
              v-model="form.description"
              rows="2"
              required
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
              :placeholder="t('leases.amendments.descriptionPlaceholder')"
            ></textarea>
          </div>

          <!-- New Rent (conditional on type = rent_change) -->
          <div v-if="form.amendmentType === 'rent_change'">
            <label for="amd-rent" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.amendments.newRent') }}
            </label>
            <div class="mt-1 relative rounded-md shadow-sm">
              <input
                id="amd-rent"
                v-model.number="form.newRentAmount"
                type="number"
                min="0"
                class="block w-full rounded-md border-0 py-1.5 pl-3 pr-16 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
              />
              <div class="absolute inset-y-0 right-0 flex items-center pr-3">
                <span class="text-gray-500 sm:text-sm">{{ getDefaultCurrency() }}</span>
              </div>
            </div>
          </div>

          <!-- New End Date (conditional on type = term_extension) -->
          <div v-if="form.amendmentType === 'term_extension'">
            <label for="amd-end-date" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.amendments.newEndDate') }}
            </label>
            <input
              id="amd-end-date"
              v-model="form.newEndDate"
              type="date"
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
            />
          </div>

          <!-- Actions -->
          <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
            <button
              type="submit"
              :disabled="!isValid || isSubmitting"
              class="btn-primary w-full justify-center disabled:opacity-50 disabled:cursor-not-allowed sm:col-start-2"
            >
              {{ isSubmitting ? t('leases.amendments.creating') : t('leases.amendments.createAmendment') }}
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
import { DocumentTextIcon } from '@heroicons/vue/24/outline'
import { getDefaultCurrency } from '@/utils/currency'
import { leaseApi } from '@/services/leaseApi'
import type { AmendmentType } from '@/types/amendment'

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
  amendmentType: '' as AmendmentType | '',
  effectiveDate: '',
  description: '',
  newRentAmount: 0,
  newEndDate: ''
})

const isValid = computed(() => {
  if (!form.value.amendmentType || !form.value.effectiveDate || !form.value.description.trim()) return false
  if (form.value.amendmentType === 'rent_change' && (!form.value.newRentAmount || form.value.newRentAmount <= 0)) return false
  if (form.value.amendmentType === 'term_extension' && !form.value.newEndDate) return false
  return true
})

watch(() => props.isOpen, (open) => {
  if (open) {
    form.value = { amendmentType: '', effectiveDate: '', description: '', newRentAmount: 0, newEndDate: '' }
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
    await leaseApi.createAmendment(props.leaseId, {
      amendmentType: form.value.amendmentType as AmendmentType,
      effectiveDate: form.value.effectiveDate,
      description: form.value.description,
      newRent: form.value.amendmentType === 'rent_change' && form.value.newRentAmount > 0
        ? { amount: form.value.newRentAmount, currency: getDefaultCurrency() }
        : undefined,
      newEndDate: form.value.amendmentType === 'term_extension' && form.value.newEndDate
        ? form.value.newEndDate
        : undefined
    })
    emit('created')
  } catch (err: any) {
    errorMessage.value = err?.response?.data?.message || err?.message || t('leases.amendments.createFailed')
  } finally {
    isSubmitting.value = false
  }
}
</script>
