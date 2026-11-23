<template>
  <div
    class="fixed inset-0 z-50 overflow-y-auto"
    aria-labelledby="vendor-payment-modal-title"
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
          <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-blue-100">
            <svg class="h-6 w-6 text-blue-600" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" d="M11.42 15.17 17.25 21A2.652 2.652 0 0 0 21 17.25l-5.877-5.877M11.42 15.17l2.496-3.03c.317-.384.74-.626 1.208-.766M11.42 15.17l-4.655 5.653a2.548 2.548 0 1 1-3.586-3.586l5.653-4.655m5.585-5.586.074-.072a2.652 2.652 0 0 1 3.752 0 2.65 2.65 0 0 1 0 3.748l-.073.074-5.754-3.75Z" />
            </svg>
          </div>
          <div class="mt-3 text-center sm:mt-5">
            <h3 id="vendor-payment-modal-title" class="text-lg font-semibold leading-6 text-gray-900">
              {{ t('paymentCenter.vendorPayment.title') }}
            </h3>
            <p class="mt-1 text-sm text-gray-500">
              {{ t('paymentCenter.vendorPayment.subtitle') }}
            </p>
          </div>
        </div>

        <!-- Form -->
        <form @submit.prevent="handleSubmit" class="space-y-4" novalidate>
          <!-- Vendor selector -->
          <div>
            <label for="vendor-select" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('paymentCenter.vendorPayment.fields.vendor') }}
              <span class="text-red-500 ml-0.5" aria-hidden="true">*</span>
            </label>
            <div v-if="loadingVendors" class="mt-2 text-sm text-gray-500">
              {{ t('common.loading') }}
            </div>
            <select
              v-else
              id="vendor-select"
              v-model="form.vendorId"
              required
              :aria-invalid="!!validationErrors.vendorId"
              :aria-describedby="validationErrors.vendorId ? 'vendor-select-error' : undefined"
              class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset focus:ring-2 focus:ring-inset sm:text-sm sm:leading-6"
              :class="validationErrors.vendorId ? 'ring-red-300 focus:ring-red-500' : 'ring-gray-300 focus:ring-blue-600'"
              @change="onVendorChange"
            >
              <option value="">{{ t('paymentCenter.vendorPayment.fields.vendorPlaceholder') }}</option>
              <option v-for="vendor in vendors" :key="vendor.id" :value="vendor.id">
                {{ vendor.name }}
              </option>
            </select>
            <p v-if="validationErrors.vendorId" id="vendor-select-error" class="mt-1 text-sm text-red-600" role="alert">
              {{ validationErrors.vendorId }}
            </p>
          </div>

          <!-- Amount + Currency -->
          <div class="grid grid-cols-2 gap-3">
            <div class="col-span-1">
              <label for="vendor-amount" class="block text-sm font-medium leading-6 text-gray-900">
                {{ t('paymentCenter.vendorPayment.fields.amount') }}
                <span class="text-red-500 ml-0.5" aria-hidden="true">*</span>
              </label>
              <input
                id="vendor-amount"
                v-model.number="form.amount"
                type="number"
                min="1"
                step="1"
                required
                :placeholder="t('paymentCenter.vendorPayment.fields.amountPlaceholder')"
                :aria-invalid="!!validationErrors.amount"
                :aria-describedby="validationErrors.amount ? 'vendor-amount-error' : undefined"
                class="mt-2 block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset placeholder:text-gray-400 focus:ring-2 focus:ring-inset sm:text-sm sm:leading-6"
                :class="validationErrors.amount ? 'ring-red-300 focus:ring-red-500' : 'ring-gray-300 focus:ring-blue-600'"
              />
              <p v-if="validationErrors.amount" id="vendor-amount-error" class="mt-1 text-sm text-red-600" role="alert">
                {{ validationErrors.amount }}
              </p>
            </div>
            <div class="col-span-1">
              <label for="vendor-currency" class="block text-sm font-medium leading-6 text-gray-900">
                {{ t('paymentCenter.vendorPayment.fields.currency') }}
              </label>
              <select
                id="vendor-currency"
                v-model="form.currency"
                class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
              >
                <option value="XOF">XOF</option>
                <option value="EUR">EUR</option>
                <option value="USD">USD</option>
              </select>
            </div>
          </div>

          <!-- Payment method (Surface 3 — mobile money is a selectable, non-default
               option, shown only when the tenant has >= 1 enabled mobile-money
               gateway). This is informational for the paper trail only: the
               backend's RecordVendorPaymentRequest has no payment_method field
               today, so the choice is folded into `notes` rather than a
               dedicated field. See handleSubmit() for the TODO on wiring a real
               structured field once the backend supports it. -->
          <div>
            <label for="vendor-method" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('paymentCenter.vendorPayment.fields.paymentMethod') }}
            </label>
            <select
              id="vendor-method"
              v-model="form.paymentMethod"
              class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
            >
              <option value="">{{ t('paymentCenter.vendorPayment.fields.paymentMethodPlaceholder') }}</option>
              <option v-for="(opt, idx) in methodOptions" :key="opt.value || idx" :value="opt.value">
                {{ opt.label }}
              </option>
            </select>
          </div>

          <!-- Mobile money phone (only when a mobile-money method is selected) -->
          <div v-if="isMobileMoneyMethodCode(form.paymentMethod)">
            <label for="vendor-momo-phone" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('paymentCenter.vendorPayment.fields.mobileMoneyPhone') }}
              <span class="text-red-500 ml-0.5" aria-hidden="true">*</span>
            </label>
            <input
              id="vendor-momo-phone"
              v-model="form.mobileMoneyPhone"
              type="tel"
              inputmode="tel"
              autocomplete="tel"
              :placeholder="t('paymentCenter.vendorPayment.fields.mobileMoneyPhonePlaceholder')"
              :aria-invalid="!!validationErrors.mobileMoneyPhone"
              :aria-describedby="validationErrors.mobileMoneyPhone ? 'vendor-momo-phone-error' : undefined"
              class="mt-2 block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset placeholder:text-gray-400 focus:ring-2 focus:ring-inset sm:text-sm sm:leading-6"
              :class="validationErrors.mobileMoneyPhone ? 'ring-red-300 focus:ring-red-500' : 'ring-gray-300 focus:ring-blue-600'"
            />
            <p v-if="validationErrors.mobileMoneyPhone" id="vendor-momo-phone-error" class="mt-1 text-sm text-red-600" role="alert">
              {{ validationErrors.mobileMoneyPhone }}
            </p>
            <p v-else class="mt-1 text-xs text-gray-500">
              {{ t('paymentCenter.vendorPayment.fields.mobileMoneyPhoneHelp') }}
            </p>
          </div>

          <!-- Reference number -->
          <div>
            <label for="vendor-reference" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('paymentCenter.vendorPayment.fields.reference') }}
            </label>
            <input
              id="vendor-reference"
              v-model="form.referenceNumber"
              type="text"
              :placeholder="t('paymentCenter.vendorPayment.fields.referencePlaceholder')"
              class="mt-2 block w-full rounded-md border-0 py-1.5 px-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-blue-600 sm:text-sm sm:leading-6"
            />
          </div>

          <!-- Notes -->
          <div>
            <label for="vendor-notes" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('paymentCenter.vendorPayment.fields.notes') }}
            </label>
            <textarea
              id="vendor-notes"
              v-model="form.notes"
              rows="3"
              :placeholder="t('paymentCenter.vendorPayment.fields.notesPlaceholder')"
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
              {{ t('paymentCenter.vendorPayment.cancel') }}
            </button>
            <button
              type="submit"
              :disabled="loading"
              data-testid="vendor-payment-submit-btn"
              class="inline-flex items-center rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <svg v-if="loading" class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24" aria-hidden="true">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
              </svg>
              {{ t('paymentCenter.vendorPayment.submit') }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { createApiClient, handleApiResponse } from '@/services/apiClient'
import { usePaymentMethodsStore } from '@/stores/paymentMethods'
import { useMobileMoneyGateways } from '@/features/renters/composables/useMobileMoneyGateways'
import { isMobileMoneyMethodCode } from '@/utils/mobileMoneyMethod'

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'recorded'): void
}>()

const { t, locale } = useI18n()
const apiClient = createApiClient()
const paymentMethodsStore = usePaymentMethodsStore()
// Surface 3 — mobile money is a selectable, non-default payout method here,
// gated on the tenant having >= 1 enabled mobile-money gateway (same gate as
// the renter "Pay with mobile money" action and the owner disbursement
// method picker — see useMobileMoneyGateways).
const mobileMoneyGateways = useMobileMoneyGateways()

const modalPanel = ref<HTMLElement | null>(null)
const loading = ref(false)
const loadingVendors = ref(false)
const apiError = ref<string | null>(null)

interface VendorOption {
  id: string
  name: string
}

interface FormState {
  vendorId: string
  vendorName: string
  amount: number | null
  currency: string
  paymentMethod: string
  mobileMoneyPhone: string
  referenceNumber: string
  notes: string
}

const vendors = ref<VendorOption[]>([])

const form = ref<FormState>({
  vendorId: '',
  vendorName: '',
  amount: null,
  currency: 'XOF',
  paymentMethod: '',
  mobileMoneyPhone: '',
  referenceNumber: '',
  notes: ''
})

const validationErrors = ref<Partial<Record<keyof FormState, string>>>({})

// Catalog options, with provider-specific mobile-money codes (orange_money,
// wave, mtn_momo, moov_money) hidden unless the tenant has an enabled
// gateway — same rule as RecordDisbursementModal's method picker.
const methodOptions = computed(() => {
  // Defensive `locale &&` guard: some unit tests stub useI18n() with a
  // minimal { t } shape that has no `locale` ref.
  const currentLocale = locale && locale.value === 'fr' ? 'fr' : 'en'
  const all = paymentMethodsStore.options(currentLocale)
  if (mobileMoneyGateways.isEnabled.value) return all
  return all.filter((opt) => !isMobileMoneyMethodCode(opt.value))
})

onMounted(async () => {
  await nextTick()
  modalPanel.value?.focus()
  paymentMethodsStore.load().catch(() => { /* surfaced via store.error on the select's own state */ })
  mobileMoneyGateways.load().catch(() => { /* fails closed — mobile money stays hidden */ })
  await fetchVendors()
})

async function fetchVendors(): Promise<void> {
  loadingVendors.value = true
  try {
    const response = await apiClient.get<any>('/vendors?page=1&limit=100')
    const data = response.data?.data ?? response.data
    const items: any[] = data?.items ?? data?.vendors ?? data?.data ?? []
    vendors.value = items.map((v: any) => ({
      id: v.id,
      name: v.name || v.company_name || v.contact_name || v.id
    }))
  } catch {
    // Non-fatal — user can still type manually if list fails
    vendors.value = []
  } finally {
    loadingVendors.value = false
  }
}

function onVendorChange(): void {
  const selected = vendors.value.find(v => v.id === form.value.vendorId)
  form.value.vendorName = selected?.name ?? ''
}

function validate(): boolean {
  validationErrors.value = {}
  let valid = true

  if (!form.value.vendorId) {
    validationErrors.value.vendorId = t('paymentCenter.vendorPayment.errors.vendor_required')
    valid = false
  }
  if (!form.value.amount || form.value.amount <= 0) {
    validationErrors.value.amount = t('paymentCenter.vendorPayment.errors.invalid_amount')
    valid = false
  }
  if (isMobileMoneyMethodCode(form.value.paymentMethod)) {
    const phone = form.value.mobileMoneyPhone.trim()
    if (!phone) {
      validationErrors.value.mobileMoneyPhone = t('paymentCenter.vendorPayment.errors.mobile_money_phone_required')
      valid = false
    } else if (!/^\+?[0-9][0-9\s-]{6,17}$/.test(phone)) {
      validationErrors.value.mobileMoneyPhone = t('paymentCenter.vendorPayment.errors.mobile_money_phone_invalid')
      valid = false
    }
  }
  return valid
}

function mapApiError(code: string): string {
  const key = `paymentCenter.vendorPayment.errors.${code}`
  const translated = t(key)
  return translated === key ? t('paymentCenter.vendorPayment.errors.recording_failed') : translated
}

async function handleSubmit(): Promise<void> {
  if (!validate()) return

  loading.value = true
  apiError.value = null

  try {
    // TODO(mobile-money disbursement): POST /payments/vendor's
    // RecordVendorPaymentRequest has no payment_method/provider/phone field
    // today — this is a "record that a vendor was paid" endpoint, not an
    // outbound-transfer initiator. Until the backend grows structured fields
    // for this, fold the operator's method choice into `notes` so it's still
    // captured in the paper trail. This does NOT trigger any mobile-money
    // send — there is no such capability yet (see task scope guard).
    const methodNote = form.value.paymentMethod
      ? isMobileMoneyMethodCode(form.value.paymentMethod)
        ? t('paymentCenter.vendorPayment.methodNoteMobileMoney', {
            method: methodOptions.value.find((o) => o.value === form.value.paymentMethod)?.label ?? form.value.paymentMethod,
            phone: form.value.mobileMoneyPhone.trim(),
          })
        : t('paymentCenter.vendorPayment.methodNote', {
            method: methodOptions.value.find((o) => o.value === form.value.paymentMethod)?.label ?? form.value.paymentMethod,
          })
      : ''
    const combinedNotes = [form.value.notes.trim(), methodNote].filter(Boolean).join(' ')

    const payload = {
      vendor_id: form.value.vendorId,
      vendor_name: form.value.vendorName,
      amount: {
        amount: form.value.amount,
        currency: form.value.currency
      },
      reference_number: form.value.referenceNumber || undefined,
      notes: combinedNotes || undefined
    }
    await apiClient.post('/payments/vendor', payload)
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
