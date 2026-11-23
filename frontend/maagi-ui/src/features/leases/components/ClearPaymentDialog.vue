<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-150"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition-opacity duration-100"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="modelValue"
        class="fixed inset-0 z-[60] bg-black/50 flex items-center justify-center p-4"
        data-testid="clear-payment-backdrop"
        @click.self="close"
      >
        <div
          class="bg-white rounded-lg shadow-xl w-full max-w-md p-6"
          role="dialog"
          aria-modal="true"
          @keydown.esc="close"
        >
          <h3 class="text-lg font-semibold text-gray-900 mb-4">
            {{ t('lease.payment.dialog.clear.title') }}
          </h3>

          <p v-if="payment" class="text-sm text-gray-600 mb-4">
            {{ t(
              eventId
                ? 'lease.payment.dialog.clear.summary_selective'
                : 'lease.payment.dialog.clear.summary',
              {
                amount: formatCurrency(payment.pending_amount ?? 0),
                method: methodLabel,
              },
            ) }}
          </p>

          <div v-if="errorMessage" class="mb-4 rounded-md bg-red-50 p-3 text-sm text-red-700">
            {{ errorMessage }}
          </div>

          <form @submit.prevent="submit" class="space-y-4">
            <div>
              <label for="clear-reference" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('lease.payment.dialog.clear.reference_label') }}
              </label>
              <input
                id="clear-reference"
                v-model="reference"
                type="text"
                :placeholder="t('lease.payment.dialog.clear.reference_placeholder')"
                class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
                data-testid="clear-reference-input"
              />
              <p class="text-xs text-gray-500 mt-1">
                {{ t('lease.payment.dialog.clear.reference_hint') }}
              </p>
            </div>

            <div>
              <label for="clear-notes" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('lease.payment.dialog.clear.notes_label') }}
              </label>
              <textarea
                id="clear-notes"
                v-model="notes"
                rows="2"
                class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
                data-testid="clear-notes-input"
              />
            </div>

            <div class="flex justify-end gap-2 pt-2">
              <button
                type="button"
                class="px-3 py-2 text-sm font-medium rounded-md text-gray-700 border border-gray-300 hover:bg-gray-50"
                @click="close"
                :disabled="submitting"
              >
                {{ t('common.cancel') }}
              </button>
              <button
                type="submit"
                class="px-3 py-2 text-sm font-medium rounded-md bg-indigo-600 text-white hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-indigo-500 disabled:opacity-50"
                :disabled="submitting"
                data-testid="clear-submit"
              >
                {{ submitting ? t('lease.payment.dialog.clear.submitting') : t('lease.payment.action.mark_cleared') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatPaymentMethod as _formatPaymentMethod } from '@/utils/paymentMethod'
import { paymentApi } from '@/features/renters/services/paymentApi'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import type { RentPayment } from '@/types/payments'

const props = defineProps<{
  modelValue: boolean
  payment: RentPayment | null
  // Optional: when set, the dialog targets a single pending_recorded event
  // (per-cheque selective clearance). When nil, the row's full pending amount
  // is cleared in one operation.
  eventId?: string | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'cleared', p: RentPayment): void
}>()

const { t, locale } = useI18n()

const reference = ref('')
const notes = ref('')
const submitting = ref(false)
const errorMessage = ref('')

// Reset form whenever the dialog re-opens.
watch(() => props.modelValue, (open) => {
  if (open) {
    reference.value = ''
    notes.value = ''
    errorMessage.value = ''
    submitting.value = false
  }
})

const methodLabel = computed(() => {
  const m = props.payment?.pending_payment_method || props.payment?.payment_method || ''
  return _formatPaymentMethod(m || undefined, t)
})

function formatCurrency(amountMinor: number): string {
  const currency = props.payment?.amount_due?.currency || 'XOF'
  return new Intl.NumberFormat(locale.value === 'fr' ? 'fr-FR' : 'en-US', {
    style: 'currency',
    currency,
    maximumFractionDigits: 0,
  }).format(amountMinor)
}

function close() {
  if (submitting.value) return
  emit('update:modelValue', false)
}

async function submit() {
  if (!props.payment) return
  submitting.value = true
  errorMessage.value = ''
  try {
    // Invoice-mode rows are mapped from financial.invoices (source='invoice') and
    // their staged cheque is a financial.payments row carried on payment_id — clear
    // it via the invoice-settlement endpoint. Schedule-mode rows clear the
    // rent_payments row by its own id.
    if (props.payment.source === 'invoice' && props.payment.payment_id) {
      await paymentApi.clearInvoiceSettlement(props.payment.payment_id)
    } else {
      await paymentApi.clearPayment(
        props.payment.id,
        reference.value.trim(),
        notes.value.trim() || undefined,
        props.eventId || undefined,
      )
    }
    emit('cleared', props.payment)
    emit('update:modelValue', false)
  } catch (err: any) {
    errorMessage.value = apiErrorMessage(err, t, 'lease.payment.dialog.clear.failed')
  } finally {
    submitting.value = false
  }
}
</script>
