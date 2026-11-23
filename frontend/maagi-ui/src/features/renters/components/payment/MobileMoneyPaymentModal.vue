<template>
  <TransitionRoot
    as="template"
    :show="visible"
    enter="duration-300 ease-out"
    enter-from="opacity-0"
    enter-to="opacity-100"
    leave="duration-200 ease-in"
    leave-from="opacity-100"
    leave-to="opacity-0"
  >
    <Dialog as="div" class="relative z-50" @close="handleCancel">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black bg-opacity-25 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4 text-center">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-md transform rounded-2xl bg-white p-6 text-left align-middle shadow-xl transition-all">
              <!-- Header -->
              <div class="flex items-start justify-between mb-6">
                <div>
                  <DialogTitle as="h3" class="text-lg font-medium text-gray-900">
                    {{ t('payments.mobileMoney.modalTitle') }}
                  </DialogTitle>
                  <p v-if="invoiceNumber" class="mt-1 text-sm text-gray-500">
                    {{ t('payments.mobileMoney.forInvoice', { number: invoiceNumber }) }}
                  </p>
                </div>
                <button
                  type="button"
                  :aria-label="t('common.close')"
                  @click="handleCancel"
                  class="rounded-md text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500"
                >
                  <XMarkIcon class="h-6 w-6" aria-hidden="true" />
                </button>
              </div>

              <form @submit.prevent="handleSubmit" novalidate>
                <!-- Invoice mode: read-only amount (server derives the charge). -->
                <div v-if="!isAccountMode" class="mb-6 rounded-lg bg-gray-50 border border-gray-200 p-4 text-center">
                  <p class="text-xs uppercase tracking-wide text-gray-500">
                    {{ t('payments.mobileMoney.amountDue') }}
                  </p>
                  <p class="mt-1 text-2xl font-bold text-gray-900">{{ formattedAmount }}</p>
                </div>

                <!-- Account mode: editable amount, prefilled to the statement balance. -->
                <div v-else class="mb-6">
                  <label for="momo-amount" class="block text-sm font-medium text-gray-700 mb-1">
                    {{ t('payments.mobileMoney.amountToPay') }}
                  </label>
                  <div class="relative">
                    <input
                      id="momo-amount"
                      v-model.number="amountInput"
                      type="number"
                      min="1"
                      step="1"
                      inputmode="numeric"
                      class="w-full rounded-lg border border-gray-300 px-3 py-2 text-lg font-semibold text-gray-900 focus:border-blue-500 focus:ring-blue-500"
                    />
                    <span class="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-sm text-gray-500">{{ currency }}</span>
                  </div>
                  <p v-if="props.amount <= 0" class="mt-1 text-xs text-emerald-700" data-testid="momo-pay-ahead-hint">
                    {{ t('payments.mobileMoney.payAheadHint') }}
                  </p>
                  <p v-else class="mt-1 text-xs text-gray-500">
                    {{ t('payments.mobileMoney.balanceHint', { balance: balanceFormatted }) }}
                  </p>
                  <p v-if="isPartial" class="mt-1 text-xs text-amber-600">
                    {{ t('payments.mobileMoney.partialHint') }}
                  </p>
                  <p v-else-if="isOverpay && props.amount > 0" class="mt-1 text-xs text-blue-600">
                    {{ t('payments.mobileMoney.overpayHint') }}
                  </p>
                </div>

                <!-- Provider selection -->
                <fieldset class="mb-5">
                  <legend class="block text-sm font-medium text-gray-700 mb-2">
                    {{ t('payments.mobileMoney.chooseProvider') }}
                  </legend>
                  <div class="space-y-2" role="radiogroup" :aria-label="t('payments.mobileMoney.chooseProvider')">
                    <label
                      v-for="provider in providers"
                      :key="provider"
                      class="flex items-center gap-3 rounded-lg border p-3 cursor-pointer transition-colors"
                      :class="selectedProvider === provider
                        ? 'border-blue-500 ring-1 ring-blue-500 bg-blue-50'
                        : 'border-gray-300 hover:bg-gray-50'"
                    >
                      <input
                        type="radio"
                        name="mobile-money-provider"
                        :value="provider"
                        v-model="selectedProvider"
                        class="h-4 w-4 text-blue-600 focus:ring-blue-500"
                      />
                      <PaymentMethodIcon :method="iconMethod(provider)" variant="colored" />
                      <span class="text-sm font-medium text-gray-900">{{ providerLabel(provider) }}</span>
                    </label>
                  </div>
                </fieldset>

                <!-- PI-SPI alias (request to pay goes to the payer's own app) -->
                <div v-if="isPISPI" class="mb-2">
                  <label for="momo-alias" class="block text-sm font-medium text-gray-700 mb-2">
                    {{ t('payments.mobileMoney.aliasLabel') }}
                  </label>
                  <input
                    id="momo-alias"
                    v-model="alias"
                    type="text"
                    autocomplete="off"
                    spellcheck="false"
                    required
                    data-testid="momo-alias"
                    :aria-invalid="!!fieldErrors.alias"
                    :aria-describedby="fieldErrors.alias ? 'momo-alias-error' : undefined"
                    class="block w-full rounded-lg border-gray-300 px-3 py-2 font-mono text-sm shadow-sm focus:border-blue-500 focus:ring-blue-500"
                    :class="{ 'border-red-300': fieldErrors.alias }"
                    :placeholder="t('payments.mobileMoney.aliasPlaceholder')"
                  />
                  <p v-if="fieldErrors.alias" id="momo-alias-error" class="mt-1 text-xs text-red-600">
                    {{ fieldErrors.alias }}
                  </p>
                  <p v-else class="mt-1 text-xs text-gray-500">{{ t('payments.mobileMoney.aliasHelp') }}</p>
                </div>

                <!-- Phone number -->
                <div v-else class="mb-2">
                  <label for="momo-phone" class="block text-sm font-medium text-gray-700 mb-2">
                    {{ t('payments.mobileMoney.phoneLabel') }}
                  </label>
                  <input
                    id="momo-phone"
                    v-model="phone"
                    @input="onPhoneInput"
                    type="tel"
                    inputmode="tel"
                    autocomplete="tel"
                    required
                    :aria-invalid="!!fieldErrors.phone"
                    :aria-describedby="fieldErrors.phone ? 'momo-phone-error' : undefined"
                    class="block w-full rounded-lg border-gray-300 px-3 py-2 shadow-sm focus:border-blue-500 focus:ring-blue-500"
                    :class="{ 'border-red-300': fieldErrors.phone }"
                    :placeholder="t('payments.mobileMoney.phonePlaceholder')"
                  />
                  <p v-if="fieldErrors.phone" id="momo-phone-error" class="mt-1 text-xs text-red-600">
                    {{ fieldErrors.phone }}
                  </p>
                  <p v-else class="mt-1 text-xs text-gray-500">{{ t('payments.mobileMoney.phoneHelp') }}</p>
                </div>

                <!-- Submit error -->
                <div v-if="submitError" class="mt-4 rounded-md bg-red-50 p-3 border border-red-200" role="alert">
                  <div class="flex">
                    <ExclamationTriangleIcon class="h-5 w-5 text-red-400 flex-shrink-0" aria-hidden="true" />
                    <p class="ml-3 text-sm text-red-700">{{ submitError }}</p>
                  </div>
                </div>

                <!-- Actions -->
                <div class="flex space-x-3 pt-6 mt-2 border-t">
                  <button
                    type="button"
                    @click="handleCancel"
                    :disabled="submitting"
                    class="flex-1 px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
                  >
                    {{ t('actions.cancel.default') }}
                  </button>
                  <button
                    type="submit"
                    :disabled="!canSubmit || submitting"
                    class="flex-1 px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-lg hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <span v-if="submitting" class="flex items-center justify-center">
                      <span class="animate-spin h-4 w-4 border-2 border-white border-t-transparent rounded-full mr-2" aria-hidden="true"></span>
                      {{ t('common.processing') }}
                    </span>
                    <span v-else>{{ t('actions.payMobileMoney.RENTER_PORTAL') }}</span>
                  </button>
                </div>
              </form>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import { XMarkIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import PaymentMethodIcon from './PaymentMethodIcon.vue'
import paymentApi from '../../services/paymentApi'
import { useAuthStore } from '@/stores/auth'
import { renterService } from '@/services/renterService'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import type { PaymentResponse } from '@/types/payments'

interface Props {
  visible: boolean
  /**
   * 'invoice' (default): pay one invoice; amount is read-only (server derives it).
   * 'account': pay toward the lease balance; amount is EDITABLE (prefilled to the
   * statement balance), and partial/overpay are allowed — the server validates it.
   */
  mode?: 'invoice' | 'account'
  invoiceId?: string
  invoiceNumber?: string
  /** Account mode: the lease to pay toward. */
  leaseId?: string
  /** Invoice total (invoice mode) or statement balance (account mode), MINOR units. */
  amount: number
  currency: string
  providers: string[]
}

const props = withDefaults(defineProps<Props>(), {
  mode: 'invoice',
  invoiceId: undefined,
  invoiceNumber: undefined,
  leaseId: undefined
})

const emit = defineEmits<{
  (e: 'close'): void
  /** Emitted when the payment was created and there's no redirect — caller should navigate to the status page. */
  (e: 'initiated', payment: PaymentResponse): void
}>()

const { t } = useI18n()
const authStore = useAuthStore()

const selectedProvider = ref<string>(props.providers[0] ?? '')
const phone = ref('')
const phoneTouchedByUser = ref(false)
const submitting = ref(false)
const submitError = ref<string | null>(null)
const fieldErrors = ref<{ phone?: string; alias?: string }>({})

// PI-SPI addresses the payer by alias rather than phone number. The last alias
// is remembered in this browser for the next payment.
const PISPI_ALIAS_KEY = 'maagi_pispi_alias'
const isPISPI = computed(() => selectedProvider.value === 'pispi')
const alias = ref('')
function loadRememberedAlias(): void {
  try {
    alias.value = localStorage.getItem(PISPI_ALIAS_KEY) ?? ''
  } catch {
    // localStorage unavailable — the renter types it.
  }
}
function rememberAlias(value: string): void {
  try {
    localStorage.setItem(PISPI_ALIAS_KEY, value)
  } catch {
    // non-fatal
  }
}

const isAccountMode = computed(() => props.mode === 'account')

// Account mode: the amount is editable (prefilled to the balance). Kept in the
// same units as props.amount (minor units; XOF has no decimal part).
const amountInput = ref<number>(props.amount)
watch(() => props.amount, (v) => { amountInput.value = v })

const balanceFormatted = computed(() => formatMoney(fromMinorUnits(props.amount, props.currency), props.currency))
const formattedAmount = computed(() => formatMoney(fromMinorUnits(props.amount, props.currency), props.currency))

const isPartial = computed(() => isAccountMode.value && amountInput.value > 0 && amountInput.value < props.amount)
const isOverpay = computed(() => isAccountMode.value && amountInput.value > props.amount)

const canSubmit = computed(() => {
  if (!selectedProvider.value) return false
  if ((isPISPI.value ? alias.value : phone.value).trim().length === 0) return false
  if (isAccountMode.value) return amountInput.value >= 1
  return true
})

function providerLabel(provider: string): string {
  return t(`payments.mobileMoney.providers.${provider}`, provider)
}

function onPhoneInput(): void {
  // Once the renter has typed into the field, stop overwriting it with
  // prefill data (e.g. a slower renterService.getMyProfile() response
  // landing after the renter already started editing).
  phoneTouchedByUser.value = true
}

/**
 * Prefill the phone field with the renter's phone on file, but never lock it
 * — the renter can always override it (e.g. paying from a different line).
 * Source priority: the authenticated user record (in memory, no network
 * round-trip) first for an instant fill, then the renter profile — the
 * authoritative phone-on-file used for mobile-money confirmation — once it
 * loads, unless the renter has already started editing the field.
 */
async function prefillPhone(): Promise<void> {
  const authPhone = authStore.user?.phone?.trim()
  if (authPhone && !phoneTouchedByUser.value) {
    phone.value = authPhone
  }

  try {
    const profile = await renterService.getMyProfile()
    if (profile?.phone && !phoneTouchedByUser.value) {
      phone.value = profile.phone
    }
  } catch {
    // Profile fetch failed — keep whatever we already have (auth user phone,
    // or blank) and let the renter type it in manually.
  }
}

onMounted(() => {
  prefillPhone()
  loadRememberedAlias()
})

function iconMethod(provider: string): 'wave' | 'orange_money' | 'mtn_momo' | 'mock_momo' {
  // PI-SPI has no brand icon of its own; the generic mobile-money icon stands in.
  if (provider === 'wave' || provider === 'orange_money' || provider === 'mtn_momo' || provider === 'mock_momo') {
    return provider
  }
  return 'mock_momo'
}

// A SHID alias (UUID) or a phone-number alias; account numbers are refused
// (mirrors the server's check, which is authoritative).
const PISPI_ALIAS_RE = /^([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|\+?[0-9][0-9\s.-]{7,18})$/

function validate(): boolean {
  if (isPISPI.value) {
    const a = alias.value.trim()
    const errors: { alias?: string } = {}
    if (!a) errors.alias = t('payments.mobileMoney.errors.aliasRequired')
    else if (!PISPI_ALIAS_RE.test(a)) errors.alias = t('payments.mobileMoney.errors.aliasInvalid')
    fieldErrors.value = errors
    return Object.keys(errors).length === 0
  }
  const errors: { phone?: string } = {}
  const trimmed = phone.value.trim()
  if (!trimmed) {
    errors.phone = t('payments.mobileMoney.errors.phoneRequired')
  } else if (!/^\+?[0-9][0-9\s-]{6,17}$/.test(trimmed)) {
    errors.phone = t('payments.mobileMoney.errors.phoneInvalid')
  }
  fieldErrors.value = errors
  return Object.keys(errors).length === 0
}

async function handleSubmit(): Promise<void> {
  if (!selectedProvider.value) return
  if (!validate()) return

  submitting.value = true
  submitError.value = null

  try {
    const payment = await paymentApi.initiateMyPayment(
      isAccountMode.value
        ? {
            provider: selectedProvider.value,
            ...payerIdentifier(),
            leaseId: props.leaseId,
            amount: Math.round(amountInput.value),
          }
        : {
            provider: selectedProvider.value,
            ...payerIdentifier(),
            invoiceId: props.invoiceId,
          },
    )
    if (isPISPI.value) rememberAlias(alias.value.trim())

    if (payment?.redirect_url) {
      // Redirect-model providers (mock provider today; Wave/Orange Money in
      // Phase 2 with real keys) hand the renter off to a hosted checkout
      // page. We stash the payment id so the app can resume once the
      // provider redirects the browser back to us at
      // `renter-payment-return` (/renter/payments/return), which forwards to
      // the status page to poll to a terminal state. This is a full page
      // navigation, not an in-app route — do not replace this with
      // router.push.
      try {
        localStorage.setItem('maagi_pending_momo_payment_id', payment.id)
      } catch {
        // localStorage may be unavailable (private browsing) — non-fatal.
      }
      window.location.href = payment.redirect_url
      return
    }

    // Push-model providers (e.g. mock_momo today) complete without a
    // redirect — the renter confirms on their phone, so go straight to the
    // in-app status page to poll to completion.
    emit('initiated', payment)
  } catch (err: unknown) {
    // The API client throws MAAGIApiError (code, message); a raw axios error
    // carries them under response.data. A backend code is localized here;
    // otherwise fall back to its message.
    const e = err as { code?: string; response?: { data?: { message?: string; code?: string } } }
    const data = e?.response?.data
    const errCode = e?.code ?? data?.code
    const codeKey = errCode ? `payments.mobileMoney.errors.${errCode}` : ''
    const localized = codeKey ? t(codeKey) : ''
    const genericMessage = err instanceof Error ? err.message : undefined
    submitError.value =
      (localized && localized !== codeKey ? localized : '') ||
      data?.message || genericMessage || t('payments.mobileMoney.errors.initiateFailed')
  } finally {
    submitting.value = false
  }
}

/** The payer identifier for the selected rail: alias for PI-SPI, phone otherwise. */
function payerIdentifier(): { phone?: string; payerAlias?: string } {
  return isPISPI.value ? { payerAlias: alias.value.trim() } : { phone: phone.value.trim() }
}

function handleCancel(): void {
  if (!submitting.value) {
    emit('close')
  }
}

watch(
  () => props.visible,
  (isVisible) => {
    if (!isVisible) {
      setTimeout(() => {
        phone.value = ''
        phoneTouchedByUser.value = false
        submitError.value = null
        fieldErrors.value = {}
        selectedProvider.value = props.providers[0] ?? ''
      }, 300)
    }
  }
)
</script>
