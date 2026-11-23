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
        data-testid="reverse-payment-backdrop"
        @click.self="close"
      >
        <div
          class="bg-white rounded-lg shadow-xl w-full max-w-md p-6"
          role="dialog"
          aria-modal="true"
          @keydown.esc="close"
        >
          <h3 class="text-lg font-semibold text-gray-900 mb-2">
            {{ t('lease.payment.dialog.reverse.title') }}
          </h3>

          <p v-if="payment" class="text-sm text-gray-600 mb-4">
            {{ t('lease.payment.dialog.reverse.summary', {
              amount: formatCurrency(displayAmount),
            }) }}
          </p>

          <p class="text-xs text-amber-700 bg-amber-50 rounded-md p-2 mb-4">
            {{ t('lease.payment.dialog.reverse.warning') }}
          </p>

          <div v-if="errorMessage" class="mb-4 rounded-md bg-red-50 p-3 text-sm text-red-700">
            {{ errorMessage }}
          </div>

          <form @submit.prevent="submit" class="space-y-4">
            <div>
              <label for="reverse-reason" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('lease.payment.dialog.reverse.reason_label') }} <span class="text-red-500">*</span>
              </label>
              <input
                id="reverse-reason"
                v-model="reason"
                type="text"
                required
                :placeholder="t('lease.payment.dialog.reverse.reason_placeholder')"
                class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-red-500"
                data-testid="reverse-reason-input"
              />
            </div>

            <div>
              <label for="reverse-notes" class="block text-sm font-medium text-gray-700 mb-1">
                {{ t('lease.payment.dialog.clear.notes_label') }}
              </label>
              <textarea
                id="reverse-notes"
                v-model="notes"
                rows="2"
                class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-red-500"
                data-testid="reverse-notes-input"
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
                class="px-3 py-2 text-sm font-medium rounded-md bg-red-600 text-white hover:bg-red-700 focus:outline-none focus:ring-2 focus:ring-red-500 disabled:opacity-50"
                :disabled="submitting || !reason.trim()"
                data-testid="reverse-submit"
              >
                {{ submitting ? t('lease.payment.dialog.reverse.submitting') : t('lease.payment.action.reverse') }}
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
import { paymentApi } from '@/features/renters/services/paymentApi'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import type { RentPayment } from '@/types/payments'

const props = defineProps<{
  modelValue: boolean
  payment: RentPayment | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'reversed', p: RentPayment): void
}>()

const { t, locale } = useI18n()

const reason = ref('')
const notes = ref('')
const submitting = ref(false)
const errorMessage = ref('')

watch(() => props.modelValue, (open) => {
  if (open) {
    reason.value = ''
    notes.value = ''
    errorMessage.value = ''
    submitting.value = false
  }
})

const displayAmount = computed(() => {
  if (!props.payment) return 0
  // Prefer cleared amount; fall back to pending intent.
  return props.payment.amount_paid?.amount || props.payment.pending_amount || 0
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
  if (!props.payment || !reason.value.trim()) return
  submitting.value = true
  errorMessage.value = ''
  try {
    // Invoice-mode rows (source='invoice') reverse the staged financial payment
    // (carried on payment_id) via the invoice-settlement endpoint — currently a
    // clean cancel of a still-pending cheque. Schedule-mode reverses its
    // rent_payments row by id.
    if (props.payment.source === 'invoice' && props.payment.payment_id) {
      await paymentApi.reverseInvoiceSettlement(props.payment.payment_id, reason.value.trim())
    } else {
      await paymentApi.reversePayment(props.payment.id, reason.value.trim(), notes.value.trim() || undefined)
    }
    emit('reversed', props.payment)
    emit('update:modelValue', false)
  } catch (err: any) {
    errorMessage.value = apiErrorMessage(err, t, 'lease.payment.dialog.reverse.failed')
  } finally {
    submitting.value = false
  }
}
</script>
