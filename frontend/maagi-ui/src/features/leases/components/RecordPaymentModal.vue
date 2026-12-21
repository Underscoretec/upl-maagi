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

          <!-- The excess of an overpayment becomes the renter's credit. -->
          <div
            v-if="isOverpayment"
            class="rounded-md border border-amber-200 bg-amber-50 p-3"
            data-testid="rpm-overpay-panel"
          >
            <div class="flex items-start gap-2">
              <svg class="h-5 w-5 text-amber-600 flex-shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" d="M12 9v3.75m-9.303 3.376c-.866 1.5.217 3.374 1.948 3.374h14.71c1.73 0 2.813-1.874 1.948-3.374L13.949 3.378c-.866-1.5-3.032-1.5-3.898 0L2.697 16.126zM12 15.75h.007v.008H12v-.008z" />
              </svg>
              <div class="flex-1 text-sm text-amber-800">
                <p class="font-medium">{{ t('leases.detail.overpaymentTitle') }}</p>
                <p class="mt-0.5">
                  {{ t('leases.detail.overpayCredit', { amount: formatCurrency(creditAmount, currency) }) }}
                </p>
              </div>
            </div>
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

          <!-- The agency account the transfer / Mobile Money payment arrived in
               (Agency Configuration → Payments → Collection accounts). -->
          <div v-if="receivingAccounts.length" data-testid="record-collection-account">
            <label for="record-collection-account" class="block text-sm font-medium leading-6 text-gray-900">
              {{ t('leases.detail.receivedIn') }}
            </label>
            <select
              id="record-collection-account"
              v-model="form.collectionAccountId"
              class="mt-1 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-indigo-600 sm:text-sm sm:leading-6"
            >
              <option value="">{{ t('leases.detail.receivedInUnknown') }}</option>
              <option v-for="a in receivingAccounts" :key="a.id" :value="a.id">{{ accountLabel(a) }}</option>
            </select>
            <p class="mt-1 text-xs text-gray-500">{{ t('leases.detail.receivedInHint') }}</p>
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
import { paymentApi } from '@/features/renters/services/paymentApi'
import ChequePaymentFields from '@/features/payments/components/ChequePaymentFields.vue'
import type { ChequeFields } from '@/features/payments/components/ChequePaymentFields.vue'
import { usePaymentMethodsStore } from '@/stores/paymentMethods'
import { useCollectionAccounts } from '@/composables/useCollectionAccounts'
import type { PaymentDestination } from '@/services/paymentDestinationApi'

const { t, locale } = useI18n()
const paymentMethodsStore = usePaymentMethodsStore()

const collectionAccounts = useCollectionAccounts()

onMounted(async () => {
  await Promise.all([paymentMethodsStore.load(), collectionAccounts.load()])
})

const props = withDefaults(defineProps<{
  isOpen: boolean
  payment: RentPayment | null
  leaseId: string
  /**
   * The renter-profile id (client_id). Every payment is recorded through
   * /payments/invoice-settlement against this renter's invoices: the selected
   * invoice when there is one, else their open invoices oldest first, the rest
   * becoming their credit.
   */
  clientId?: string
}>(), {})

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'recorded'): void
}>()

const isSubmitting = ref(false)
const errorMessage = ref('')

const form = ref<{
  amount: number
  paymentMethod: string
  transactionId: string
  notes: string
  chequeFields: ChequeFields
  generateReceipt: boolean
  collectionAccountId: string
}>({
  amount: 0,
  paymentMethod: '',
  transactionId: '',
  notes: '',
  chequeFields: { cheque_bank: '', cheque_number: '', cheque_scan_id: undefined },
  generateReceipt: true,
  collectionAccountId: '',
})

// Accounts the chosen method can have paid into; the default one preselected.
const receivingAccounts = computed(() => collectionAccounts.forMethod(form.value.paymentMethod))
watch([() => form.value.paymentMethod, () => collectionAccounts.accounts.value], () => {
  form.value.collectionAccountId = collectionAccounts.defaultFor(form.value.paymentMethod)?.id ?? ''
})

function accountLabel(a: PaymentDestination): string {
  const d = a.details as Record<string, string | undefined>
  const number = a.destinationKind === 'mobile_money'
    ? d.phone
    : [d.bank_name, d.account_number ? `…${String(d.account_number).slice(-4)}` : ''].filter(Boolean).join(' ')
  return [a.displayLabel, number].filter(Boolean).join(' — ')
}

const currency = computed(() => props.payment?.amount_due?.currency || getDefaultCurrency())

const remainingBalance = computed(() => {
  if (!props.payment) return 0
  const due = props.payment.amount_due?.amount || 0
  const paid = props.payment.amount_paid?.amount || 0
  const lateFee = props.payment.late_fee_applied ? (props.payment.late_fee_amount?.amount || 0) : 0
  return due - paid + lateFee
})

// Overpayment: the excess becomes the renter's credit (shown, not asked).
// Only meaningful against a selected obligation.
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
      paymentMethod: '',
      transactionId: '',
      notes: '',
      chequeFields: { cheque_bank: '', cheque_number: '', cheque_scan_id: undefined },
      // Receipt generation defaults ON; operator flips off per-receipt.
      generateReceipt: true,
      collectionAccountId: '',
    }
    errorMessage.value = ''
    isSubmitting.value = false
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

  if (!props.clientId) {
    errorMessage.value = t('leases.detail.paymentNeedsRenter')
    isSubmitting.value = false
    return
  }

  try {
    // Every payment settles the renter's invoices: the selected one, or (an
    // advance, a payment toward the balance) their open invoices oldest first,
    // the rest becoming their credit.
    const txnRef = form.value.transactionId.trim() || undefined
    const cheque = form.value.paymentMethod === 'check'
      ? {
          cheque_bank: form.value.chequeFields.cheque_bank || undefined,
          cheque_number: form.value.chequeFields.cheque_number || undefined,
          cheque_scan_id: form.value.chequeFields.cheque_scan_id || undefined,
        }
      : {}
    await paymentApi.recordInvoiceSettlement({
      client_id: props.clientId,
      // Link to the specific invoice so an async (cheque/bank) payment stages
      // against it for clearance, and a sync payment settles exactly it.
      invoice_id: props.payment?.invoice_id || undefined,
      lease_id: props.leaseId || undefined,
      amount: { amount: form.value.amount, currency: currency.value },
      method: form.value.paymentMethod,
      receipt_ref: txnRef,
      description: form.value.notes || undefined,
      generate_receipt: form.value.generateReceipt,
      collection_account_id: receivingAccounts.value.some((a) => a.id === form.value.collectionAccountId)
        ? form.value.collectionAccountId
        : undefined,
      ...cheque,
    })
    emit('recorded')
    emit('close')
  } catch (err: any) {
    errorMessage.value = apiErrorMessage(err, t, 'leases.detail.paymentRecordFailed')
  } finally {
    isSubmitting.value = false
  }
}
</script>
