<template>
  <div
    class="fixed inset-0 z-50 overflow-y-auto"
    aria-labelledby="renter-refund-modal-title"
    role="dialog"
    aria-modal="true"
    @keydown.esc="closeModal"
  >
    <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0">
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        aria-hidden="true"
        @click="closeModal"
      ></div>

      <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>

      <div
        ref="modalPanel"
        class="inline-block w-full max-w-lg transform overflow-hidden rounded-lg bg-white px-4 pb-4 pt-5 text-left align-bottom shadow-xl transition-all sm:my-8 sm:p-6 sm:align-middle"
        tabindex="-1"
      >
        <!-- Header -->
        <div class="mb-5">
          <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-purple-100">
            <svg class="h-6 w-6 text-purple-600" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M9 15 3 9m0 0 6-6M3 9h12a6 6 0 0 1 0 12h-3" />
            </svg>
          </div>
          <div class="mt-3 text-center sm:mt-5">
            <h3 id="renter-refund-modal-title" class="text-lg font-semibold leading-6 text-gray-900">
              {{ t('paymentCenter.renterRefund.title') }}
            </h3>
            <p class="mt-1 text-sm text-gray-500">
              {{ t('paymentCenter.renterRefund.subtitle') }}
            </p>
          </div>
        </div>

        <!-- Form -->
        <form @submit.prevent="handleSubmit" class="space-y-4" novalidate>
          <!-- Renter selector -->
          <div>
            <label for="refund-renter" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('paymentCenter.renterRefund.fields.renter') }}
              <span class="text-red-500 ml-0.5" aria-hidden="true">*</span>
            </label>
            <div v-if="loadingRenters" class="mt-2 text-sm text-gray-500">
              {{ t('common.loading') }}
            </div>
            <select
              v-else
              id="refund-renter"
              v-model="form.renterId"
              required
              :aria-invalid="!!validationErrors.renterId"
              :aria-describedby="validationErrors.renterId ? 'refund-renter-error' : undefined"
              class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset focus:ring-2 focus:ring-inset sm:text-sm sm:leading-6"
              :class="validationErrors.renterId ? 'ring-red-300 focus:ring-red-500' : 'ring-gray-300 focus:ring-blue-600'"
              @change="onRenterChange"
            >
              <option value="">{{ t('paymentCenter.renterRefund.fields.renterPlaceholder') }}</option>
              <option v-for="renter in renters" :key="renter.id" :value="renter.id">
                {{ renter.displayName }}
              </option>
            </select>
            <p v-if="validationErrors.renterId" id="refund-renter-error" class="mt-1 text-sm text-red-600" role="alert">
              {{ validationErrors.renterId }}
            </p>
          </div>

          <!-- Amount + Currency -->
          <div class="grid grid-cols-2 gap-3">
            <div class="col-span-1">
              <label for="refund-amount" class="block text-sm font-medium leading-6 text-gray-900">
                {{ t('paymentCenter.renterRefund.fields.amount') }}
                <span class="text-red-500 ml-0.5" aria-hidden="true">*</span>
              </label>
              <input
                id="refund-amount"
                v-model.number="form.amount"
                type="number"
                min="1"
                step="1"
                required
                :placeholder="t('paymentCenter.renterRefund.fields.amountPlaceholder')"
                :aria-invalid="!!validationErrors.amount"
                :aria-describedby="validationErrors.amount ? 'refund-amount-error' : undefined"
                class="mt-2 block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset placeholder:text-gray-400 focus:ring-2 focus:ring-inset sm:text-sm sm:leading-6"
                :class="validationErrors.amount ? 'ring-red-300 focus:ring-red-500' : 'ring-gray-300 focus:ring-blue-600'"
              />
              <p v-if="validationErrors.amount" id="refund-amount-error" class="mt-1 text-sm text-red-600" role="alert">
                {{ validationErrors.amount }}
              </p>
            </div>
            <div class="col-span-1">
              <label for="refund-currency" class="block text-sm font-medium leading-6 text-gray-900">
                {{ t('paymentCenter.renterRefund.fields.currency') }}
              </label>
              <select
                id="refund-currency"
                v-model="form.currency"
                class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
              >
                <option value="XOF">XOF</option>
                <option value="EUR">EUR</option>
                <option value="USD">USD</option>
              </select>
            </div>
          </div>

          <!-- Reason -->
          <div>
            <label for="refund-reason" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('paymentCenter.renterRefund.fields.reason') }}
              <span class="text-red-500 ml-0.5" aria-hidden="true">*</span>
            </label>
            <select
              id="refund-reason"
              v-model="form.reason"
              required
              :aria-invalid="!!validationErrors.reason"
              :aria-describedby="validationErrors.reason ? 'refund-reason-error' : undefined"
              class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset focus:ring-2 focus:ring-inset sm:text-sm sm:leading-6"
              :class="validationErrors.reason ? 'ring-red-300 focus:ring-red-500' : 'ring-gray-300 focus:ring-blue-600'"
            >
              <option value="">{{ t('paymentCenter.renterRefund.fields.reasonPlaceholder') }}</option>
              <option value="security_deposit">{{ t('paymentCenter.renterRefund.reasons.security_deposit') }}</option>
              <option value="overpayment">{{ t('paymentCenter.renterRefund.reasons.overpayment') }}</option>
              <option value="other">{{ t('paymentCenter.renterRefund.reasons.other') }}</option>
            </select>
            <p v-if="validationErrors.reason" id="refund-reason-error" class="mt-1 text-sm text-red-600" role="alert">
              {{ validationErrors.reason }}
            </p>
          </div>

          <!-- Reference number -->
          <div>
            <label for="refund-reference" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('paymentCenter.renterRefund.fields.reference') }}
            </label>
            <input
              id="refund-reference"
              v-model="form.referenceNumber"
              type="text"
              :placeholder="t('paymentCenter.renterRefund.fields.referencePlaceholder')"
              class="mt-2 block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
            />
          </div>

          <!-- Notes -->
          <div>
            <label for="refund-notes" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('paymentCenter.renterRefund.fields.notes') }}
            </label>
            <textarea
              id="refund-notes"
              v-model="form.notes"
              rows="3"
              :placeholder="t('paymentCenter.renterRefund.fields.notesPlaceholder')"
              class="mt-2 block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
            ></textarea>
          </div>

          <!-- API error -->
          <div v-if="apiError" class="rounded-md bg-red-50 p-4" role="alert">
            <div class="flex">
              <svg class="h-5 w-5 text-red-400 flex-shrink-0" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.28 7.22a.75.75 0 00-1.06 1.06L8.94 10l-1.72 1.72a.75.75 0 101.06 1.06L10 11.06l1.72 1.72a.75.75 0 101.06-1.06L11.06 10l1.72-1.72a.75.75 0 00-1.06-1.06L10 8.94 8.28 7.22z" clip-rule="evenodd" />
              </svg>
              <p class="ml-3 text-sm text-red-700">{{ apiError }}</p>
            </div>
          </div>

          <!-- Actions -->
          <div class="mt-5 flex justify-end space-x-3">
            <button
              type="button"
              @click="closeModal"
              :disabled="loading"
              class="rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600 disabled:opacity-50"
            >
              {{ t('paymentCenter.renterRefund.cancel') }}
            </button>
            <button
              type="submit"
              :disabled="loading"
              class="inline-flex items-center rounded-md bg-purple-600 px-3 py-2 text-sm font-semibold text-white hover:bg-purple-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-purple-600 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <svg v-if="loading" class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24" aria-hidden="true">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
              </svg>
              {{ t('paymentCenter.renterRefund.submit') }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { createApiClient } from '@/services/apiClient'
import { renterService } from '@/services/renterService'

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'recorded'): void
}>()

const { t } = useI18n()
const apiClient = createApiClient()

const modalPanel = ref<HTMLElement | null>(null)
const loading = ref(false)
const loadingRenters = ref(false)
const apiError = ref<string | null>(null)

interface RenterOption {
  id: string
  displayName: string
  fullName: string
}

interface FormState {
  renterId: string
  renterName: string
  amount: number | null
  currency: string
  reason: string
  referenceNumber: string
  notes: string
}

const renters = ref<RenterOption[]>([])

const form = ref<FormState>({
  renterId: '',
  renterName: '',
  amount: null,
  currency: 'XOF',
  reason: '',
  referenceNumber: '',
  notes: ''
})

const validationErrors = ref<Partial<Record<keyof FormState, string>>>({})

onMounted(async () => {
  await nextTick()
  modalPanel.value?.focus()
  await fetchRenters()
})

async function fetchRenters(): Promise<void> {
  loadingRenters.value = true
  try {
    const result = await renterService.getRenters(1, 100)
    renters.value = result.renters.map((r: any) => {
      const fullName = r.company_name
        || (r.first_name && r.last_name ? `${r.first_name} ${r.last_name}` : null)
        || r.email
        || r.id
      return {
        id: r.id,
        displayName: r.renter_code ? `${fullName} (${r.renter_code})` : fullName,
        fullName
      }
    })
  } catch {
    renters.value = []
  } finally {
    loadingRenters.value = false
  }
}

function onRenterChange(): void {
  const selected = renters.value.find(r => r.id === form.value.renterId)
  form.value.renterName = selected?.fullName ?? ''
}

function validate(): boolean {
  validationErrors.value = {}
  let valid = true

  if (!form.value.renterId) {
    validationErrors.value.renterId = t('paymentCenter.renterRefund.errors.renter_required')
    valid = false
  }
  if (!form.value.amount || form.value.amount <= 0) {
    validationErrors.value.amount = t('paymentCenter.renterRefund.errors.invalid_amount')
    valid = false
  }
  if (!form.value.reason) {
    validationErrors.value.reason = t('paymentCenter.renterRefund.errors.reason_required')
    valid = false
  }
  return valid
}

function mapApiError(code: string): string {
  const key = `paymentCenter.renterRefund.errors.${code}`
  const translated = t(key)
  return translated === key ? t('paymentCenter.renterRefund.errors.recording_failed') : translated
}

async function handleSubmit(): Promise<void> {
  if (!validate()) return

  loading.value = true
  apiError.value = null

  try {
    const payload = {
      renter_id: form.value.renterId,
      renter_name: form.value.renterName,
      amount: {
        amount: form.value.amount,
        currency: form.value.currency
      },
      reason: form.value.reason,
      reference_number: form.value.referenceNumber || undefined,
      notes: form.value.notes || undefined
    }
    await apiClient.post('/payments/renter-refund', payload)
    emit('recorded')
    closeModal()
  } catch (err: any) {
    const code = err?.response?.data?.error?.code || err?.response?.data?.code || 'recording_failed'
    apiError.value = mapApiError(code)
  } finally {
    loading.value = false
  }
}

function closeModal(): void {
  if (loading.value) return
  emit('close')
}
</script>
