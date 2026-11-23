<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 overflow-y-auto"
    aria-labelledby="record-payment-title"
    role="dialog"
    aria-modal="true"
  >
    <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0">
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        aria-hidden="true"
        @click="closeModal"
      ></div>

      <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>

      <div class="inline-block w-full max-w-lg transform overflow-hidden rounded-lg bg-white px-4 pb-4 pt-5 text-left align-bottom shadow-xl transition-all sm:my-8 sm:p-6 sm:align-middle">
        <!-- Header -->
        <div class="mb-4">
          <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-green-100">
            <svg class="h-6 w-6 text-green-600" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" d="M12 6v12m-3-2.818l.879.659c1.171.879 3.07.879 4.242 0 1.172-.879 1.172-2.303 0-3.182C13.536 12.219 12.768 12 12 12c-.725 0-1.45-.22-2.003-.659-1.106-.879-1.106-2.303 0-3.182s2.9-.879 4.006 0l.415.33M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
          </div>
          <div class="mt-3 text-center sm:mt-5">
            <h3 id="record-payment-title" class="text-lg font-semibold leading-6 text-gray-900">
              {{ t('leases.detail.recordPaymentTitle') }}
            </h3>
          </div>
        </div>

        <!-- Payment Context (read-only, only when editing an existing payment) -->
        <div v-if="payment" class="mb-4 rounded-md bg-gray-50 p-3 space-y-1">
          <div class="flex justify-between text-sm">
            <span class="text-gray-500">{{ t('leases.dueDate') }}</span>
            <span class="font-medium text-gray-900">{{ formatDate(payment.due_date) }}</span>
          </div>
          <div class="flex justify-between text-sm">
            <span class="text-gray-500">{{ t('leases.detail.amountDue') }}</span>
            <span class="font-medium text-gray-900">{{ formatCurrency(payment.amount_due?.amount || 0, payment.amount_due?.currency) }}</span>
          </div>
          <div v-if="payment.late_fee_applied && payment.late_fee_amount?.amount" class="flex justify-between text-sm">
            <span class="text-gray-500">{{ t('leases.detail.lateFee') }}</span>
            <span class="font-medium text-red-600">{{ formatCurrency(payment.late_fee_amount.amount, payment.late_fee_amount.currency) }}</span>
          </div>
          <div class="flex justify-between text-sm border-t border-gray-200 pt-1">
            <span class="text-gray-500 font-medium">{{ t('leases.detail.remainingBalance') }}</span>
            <span class="font-semibold text-gray-900">{{ formatCurrency(remainingBalance, currency) }}</span>
          </div>
        </div>

        <!-- Error message -->
        <div v-if="errorMessage" class="mb-4 rounded-md bg-red-50 p-3">
          <p class="text-sm text-red-700">{{ errorMessage }}</p>
        </div>

        <!-- Payment methods catalog error -->
        <div v-if="paymentMethodsStore.error" class="mb-4 rounded-md bg-red-50 p-3">
          <p class="text-sm text-red-700">{{ paymentMethodsStore.error }}</p>
        </div>

        <form @submit.prevent="handleSubmit" class="space-y-4">
          <!-- Amount -->
          <div>
            <label for="record-amount" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.detail.amountToRecord') }} *
            </label>
            <div class="mt-1 relative rounded-md shadow-sm">
              <input
                id="record-amount"
                v-model.number="form.amount"
                type="number"
                min="1"
                required
                class="block w-full rounded-md border-0 py-1.5 pl-3 pr-16 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
              />
              <div class="absolute inset-y-0 right-0 flex items-center pr-3">
                <span class="text-gray-500 sm:text-sm">{{ currency }}</span>
              </div>
            </div>
          </div>

          <!-- Phase 5.3 — Overpayment policy radio (replaces Bug #463 checkbox).
               Shows only when Amount > Remaining Balance on the selected
               target. apply-to-next is disabled when no next scheduled
               period exists; the modal silently falls back to hold-as-credit. -->
          <div
            v-if="isOverpayment"
            class="rounded-md border border-amber-200 bg-amber-50 p-3 space-y-3"
            data-testid="rpm-overpay-panel"
          >
            <div class="flex items-start gap-2">
              <svg class="h-5 w-5 text-amber-600 flex-shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v3.75m-9.303 3.376c-.866 1.5.217 3.374 1.948 3.374h14.71c1.73 0 2.813-1.874 1.948-3.374L13.949 3.378c-.866-1.5-3.032-1.5-3.898 0L2.697 16.126zM12 15.75h.007v.008H12v-.008z" />
              </svg>
              <div class="flex-1 text-sm text-amber-800">
                <p class="font-medium">{{ t('leases.detail.overpaymentTitle') }}</p>
                <p class="mt-0.5">
                  {{ t('leases.detail.overpayWarning', { amount: formatCurrency(creditAmount, currency) }) }}
                </p>
              </div>
            </div>
            <fieldset class="pl-7 space-y-2">
              <legend class="sr-only">{{ t('leases.detail.overpaymentTitle') }}</legend>
              <label
                class="flex items-start gap-2 text-sm cursor-pointer"
                :class="hasNextPeriod ? 'text-amber-900' : 'text-gray-400 cursor-not-allowed'"
                :title="hasNextPeriod ? '' : t('leases.detail.applyToNextDisabledHint')"
              >
                <input
                  v-model="form.overpaymentPolicy"
                  type="radio"
                  value="apply-to-next"
                  :disabled="!hasNextPeriod"
                  data-testid="rpm-policy-apply-to-next"
                  class="mt-0.5 h-4 w-4 border-amber-300 text-amber-600 focus:ring-amber-500 disabled:opacity-50"
                />
                <span>
                  {{ t('leases.detail.applyToNext') }}
                  <span v-if="!hasNextPeriod" class="block text-xs text-gray-500 italic">
                    {{ t('leases.detail.applyToNextDisabledHint') }}
                  </span>
                </span>
              </label>
              <label class="flex items-start gap-2 text-sm text-amber-900 cursor-pointer">
                <input
                  v-model="form.overpaymentPolicy"
                  type="radio"
                  value="hold-as-credit"
                  data-testid="rpm-policy-hold-as-credit"
                  class="mt-0.5 h-4 w-4 border-amber-300 text-amber-600 focus:ring-amber-500"
                />
                <span>{{ t('leases.detail.holdAsCredit') }}</span>
              </label>
            </fieldset>
          </div>

          <!-- Due Date (only in ad-hoc mode, when no existing payment) -->
          <div v-if="!payment">
            <label for="record-due-date" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.dueDate') }} *
            </label>
            <input
              id="record-due-date"
              v-model="form.dueDate"
              type="date"
              required
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
            />
          </div>

          <!-- Payment Method -->
          <div>
            <label for="record-method" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.detail.paymentMethod') }} *
            </label>
            <select
              id="record-method"
              v-model="form.paymentMethod"
              required
              :disabled="paymentMethodsStore.loading"
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-indigo-600 sm:text-sm sm:leading-6 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <option value="" disabled>
                {{ paymentMethodsStore.loading ? t('common.loading') : t('leases.detail.paymentMethod') }}
              </option>
              <option v-for="method in paymentMethods" :key="method.value" :value="method.value">
                {{ method.label }}
              </option>
            </select>
          </div>

          <!-- Transaction Reference (optional — auto-generated if left blank) -->
          <div>
            <label for="record-reference" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.detail.transactionReference') }}
            </label>
            <input
              id="record-reference"
              v-model="form.transactionId"
              type="text"
              :placeholder="t('leases.detail.transactionReferencePlaceholder')"
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
            />
          </div>

          <!-- Cheque payment fields (shown only when payment method is 'check') -->
          <div v-if="form.paymentMethod === 'check'">
            <ChequePaymentFields
              :model-value="form.chequeFields"
              @update:model-value="handleChequeUpdate"
            />
          </div>

          <!-- Notes -->
          <div>
            <label for="record-notes" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.detail.notes') }}
            </label>
            <textarea
              id="record-notes"
              v-model="form.notes"
              rows="2"
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 sm:text-sm sm:leading-6"
            ></textarea>
          </div>

          <!-- Generate receipt toggle — defaults ON. Operator can flip off
               per-receipt; backend's tenant-level AutoReceiptOnPayment is
               the secondary gate. Send false only when off; omit when on
               so backend defaults apply. -->
          <div class="flex items-center justify-between rounded-md border border-gray-200 bg-gray-50 px-3 py-2">
            <label
              for="generate-receipt-toggle"
              class="flex-1 text-sm font-medium text-gray-700 cursor-pointer select-none"
              :title="t('leases.detail.generateReceiptTooltip')"
            >
              {{ t('leases.detail.generateReceiptLabel') }}
            </label>
            <button
              id="generate-receipt-toggle"
              type="button"
              role="switch"
              :aria-checked="form.generateReceipt"
              :title="t('leases.detail.generateReceiptTooltip')"
              class="relative inline-flex h-5 w-9 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-indigo-600 focus:ring-offset-2"
              :class="form.generateReceipt ? 'bg-indigo-600' : 'bg-gray-300'"
              @click="form.generateReceipt = !form.generateReceipt"
            >
              <span
                class="pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out"
                :class="form.generateReceipt ? 'translate-x-4' : 'translate-x-0'"
              />
            </button>
          </div>

          <!-- Actions -->
          <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
            <button
              type="submit"
              :disabled="!isValid || isSubmitting"
              class="btn-primary w-full justify-center disabled:opacity-50 disabled:cursor-not-allowed sm:col-start-2"
            >
              {{ isSubmitting ? t('leases.detail.recordingPayment') : t('leases.detail.recordPayment') }}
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
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import type { RentPayment } from '@/types/payments'
import {
  paymentApi,
  type OverpaymentPolicy,
  type ProcessPaymentSplitResponse,
} from '@/features/renters/services/paymentApi'
import ChequePaymentFields from '@/features/payments/components/ChequePaymentFields.vue'
import type { ChequeFields } from '@/features/payments/components/ChequePaymentFields.vue'
import { useUserContext } from '@/composables/useUserContext'
import { usePaymentMethodsStore } from '@/stores/paymentMethods'

const { t, locale } = useI18n()
const { userFullName } = useUserContext()
const paymentMethodsStore = usePaymentMethodsStore()

onMounted(async () => {
  await paymentMethodsStore.load()
})

const props = withDefaults(defineProps<{
  isOpen: boolean
  payment: RentPayment | null
  leaseId: string
  /**
   * Phase 5.3 — when true, the modal shows the apply-to-next policy option
   * enabled in the overpayment radio. The parent (LeaseDetailView) computes
   * this by checking whether a next scheduled period exists in the lease's
   * payments list. False/absent → only hold-as-credit is selectable.
   */
  hasNextPeriod?: boolean
  /**
   * Invoice-first mode: the renter-profile id (client_id). When the target row is
   * invoice-backed (`payment.invoice_id`), submit settles the renter's open
   * invoices via /payments/invoice-settlement instead of processing a
   * rent_payments row (which doesn't exist in invoice mode).
   */
  clientId?: string
}>(), {
  hasNextPeriod: false,
})

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'recorded', split?: ProcessPaymentSplitResponse): void
}>()

const isSubmitting = ref(false)
const errorMessage = ref('')

const form = ref<{
  amount: number
  dueDate: string
  paymentMethod: string
  transactionId: string
  notes: string
  chequeFields: ChequeFields
  overpaymentPolicy: OverpaymentPolicy
  generateReceipt: boolean
}>({
  amount: 0,
  dueDate: '',
  paymentMethod: '',
  transactionId: '',
  notes: '',
  chequeFields: { cheque_bank: '', cheque_number: '', cheque_scan_id: undefined },
  overpaymentPolicy: 'apply-to-next',
  generateReceipt: true,
})

const currency = computed(() => props.payment?.amount_due?.currency || getDefaultCurrency())

const remainingBalance = computed(() => {
  if (!props.payment) return 0
  const due = props.payment.amount_due?.amount || 0
  const paid = props.payment.amount_paid?.amount || 0
  const lateFee = props.payment.late_fee_applied ? (props.payment.late_fee_amount?.amount || 0) : 0
  return due - paid + lateFee
})

// Bug #463 — overpayment detection. Surfaces a confirmation panel and gates
// submission on an explicit operator acknowledgment. Only meaningful when
// processing an existing payment row (the "ad-hoc" mode has no due amount
// to compare against).
const isOverpayment = computed(() => {
  if (!props.payment) return false
  return form.value.amount > remainingBalance.value
})

const creditAmount = computed(() => {
  return Math.max(0, form.value.amount - remainingBalance.value)
})

const currentLocale = computed(() => (locale.value === 'fr' ? 'fr' : 'en'))
const paymentMethods = computed(() => paymentMethodsStore.options(currentLocale.value))

function handleChequeUpdate(val: ChequeFields) {
  form.value.chequeFields = val
}

const isValid = computed(() => {
  if (!form.value.amount || form.value.amount <= 0) return false
  // Phase 5.3 — overpayment requires the operator to pick a policy.
  // The radio defaults to apply-to-next, so this is always satisfied as
  // long as the panel is shown — but if apply-to-next is disabled and the
  // operator has not switched to hold-as-credit, the radio is unset.
  if (isOverpayment.value) {
    if (!form.value.overpaymentPolicy) return false
    if (form.value.overpaymentPolicy === 'apply-to-next' && !props.hasNextPeriod) return false
  }
  // Ad-hoc mode requires a due date
  if (!props.payment && !form.value.dueDate) return false
  if (!form.value.paymentMethod) return false
  // Cheque payments require bank and number
  if (form.value.paymentMethod === 'check') {
    if (!form.value.chequeFields.cheque_bank || !form.value.chequeFields.cheque_number) return false
  }
  return true
})

// Reset form when modal opens
watch(() => props.isOpen, (open) => {
  if (open) {
    form.value = {
      amount: props.payment ? remainingBalance.value : 0,
      dueDate: new Date().toISOString().split('T')[0],
      paymentMethod: '',
      transactionId: '',
      notes: '',
      chequeFields: { cheque_bank: '', cheque_number: '', cheque_scan_id: undefined },
      // Default to apply-to-next when a next period exists, hold-as-credit
      // otherwise. The operator can override either way.
      overpaymentPolicy: props.hasNextPeriod ? 'apply-to-next' : 'hold-as-credit',
      // Receipt generation defaults ON; operator flips off per-receipt.
      generateReceipt: true,
    }
    errorMessage.value = ''
    isSubmitting.value = false
  }
})

// When the operator types up into overpayment territory but apply-to-next
// isn't available, pre-select hold-as-credit so the submit button can enable.
watch([() => form.value.amount, () => isOverpayment.value], () => {
  if (isOverpayment.value && !props.hasNextPeriod && form.value.overpaymentPolicy === 'apply-to-next') {
    form.value.overpaymentPolicy = 'hold-as-credit'
  }
})

function formatDate(dateString: string | null | undefined): string {
  return formatCalendarDate(dateString, { locale: locale.value })
}

function formatCurrency(amount: number, cur: string = getDefaultCurrency()): string {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: cur,
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

function closeModal() {
  if (!isSubmitting.value) {
    emit('close')
  }
}

async function handleSubmit() {
  if (!isValid.value || isSubmitting.value) return

  isSubmitting.value = true
  errorMessage.value = ''

  try {
    // Invoice-first: an invoice-backed obligation (no rent_payments row) settles
    // via the agency invoice-settlement endpoint, keyed by the renter (client_id).
    if (props.payment?.invoice_id && props.clientId) {
      const txnRef = form.value.transactionId.trim() || undefined
      await paymentApi.recordInvoiceSettlement({
        client_id: props.clientId,
        // Link to the specific invoice so an async (cheque/bank) payment stages
        // against it for clearance, and a sync payment settles exactly it.
        invoice_id: props.payment.invoice_id,
        amount: { amount: form.value.amount, currency: currency.value },
        method: form.value.paymentMethod,
        receipt_ref: txnRef,
        description: form.value.notes || undefined,
      })
      emit('recorded')
      emit('close')
      return
    }

    let paymentId: string

    if (props.payment && props.payment.id) {
      // Existing payment: process directly
      paymentId = props.payment.id
    } else {
      // Ad-hoc: create a payment entry first, then process it
      const created = await paymentApi.createRentPayment({
        lease_id: props.leaseId,
        amount_due: { amount: form.value.amount, currency: currency.value },
        due_date: `${form.value.dueDate}T00:00:00Z`
      })
      paymentId = created.id
    }

    // Auto-generate reference if user left it blank (backend requires it)
    const transactionId = form.value.transactionId.trim()
      || `${form.value.paymentMethod.toUpperCase()}-${Date.now()}`

    const chequePayload = form.value.paymentMethod === 'check'
      ? {
          cheque_bank: form.value.chequeFields.cheque_bank || undefined,
          cheque_number: form.value.chequeFields.cheque_number || undefined,
          cheque_scan_id: form.value.chequeFields.cheque_scan_id || undefined
        }
      : {}

    if (isOverpayment.value && props.payment) {
      // Phase 5.3 — split-payment endpoint returns the bound + overflow rows
      // and the policy actually applied (apply-to-next may fall back to
      // hold-as-credit server-side when no next row can be bootstrapped).
      const split = await paymentApi.processRentPaymentWithPolicy(paymentId, {
        amount_paid: { amount: form.value.amount, currency: currency.value },
        payment_method: form.value.paymentMethod,
        transaction_id: transactionId,
        notes: form.value.notes || undefined,
        overpayment_policy: form.value.overpaymentPolicy,
        // Omit when true so the backend default applies; send false only
        // when the operator explicitly disabled the toggle.
        ...(!form.value.generateReceipt ? { auto_generate_receipt: false } : {}),
        ...chequePayload,
      } as any)
      emit('recorded', split)
    } else {
      await paymentApi.processRentPayment(paymentId, {
        amount_paid: { amount: form.value.amount, currency: currency.value },
        payment_method: form.value.paymentMethod,
        transaction_id: transactionId,
        notes: form.value.notes || undefined,
        agent_name: userFullName.value,
        // Omit when true so the backend default applies; send false only
        // when the operator explicitly disabled the toggle.
        ...(!form.value.generateReceipt ? { auto_generate_receipt: false } : {}),
        ...chequePayload,
      } as any)
      emit('recorded')
    }
  } catch (err: any) {
    errorMessage.value = apiErrorMessage(err, t, 'leases.detail.paymentRecordFailed')
  } finally {
    isSubmitting.value = false
  }
}
</script>
