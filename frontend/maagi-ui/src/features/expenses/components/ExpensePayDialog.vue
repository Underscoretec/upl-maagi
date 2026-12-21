<template>
  <Teleport to="body">
    <div
      v-if="modelValue"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
      role="dialog"
      :aria-label="t('expenses.dialogs.paidTitle')"
      aria-modal="true"
      data-testid="expense-pay-dialog"
      @click.self="close"
      @keydown.esc="close"
    >
      <form class="w-full max-w-sm rounded-lg bg-white p-6 shadow-xl" @submit.prevent="submit">
        <h3 class="text-base font-semibold text-gray-900">{{ t('expenses.dialogs.paidTitle') }}</h3>
        <p v-if="summary" class="mt-1 text-sm text-gray-600">{{ summary }}</p>

        <label for="paid-at" class="mt-4 mb-1 block text-sm text-gray-700">
          {{ t('expenses.dialogs.paidAt') }}
          <span class="text-red-500">*</span>
        </label>
        <input
          id="paid-at"
          v-model="paidAt"
          type="date"
          class="block w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
          data-testid="paid-at"
        />
        <div class="mt-3 space-y-3">
          <div>
            <label for="paid-channel" class="mb-1 block text-sm text-gray-700">{{ t('expenses.payment.channel') }}</label>
            <select
              id="paid-channel"
              v-model="channel"
              class="block w-full rounded-md border border-gray-300 py-2 pl-2 pr-8 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
              data-testid="paid-channel"
            >
              <option value="">{{ t('expenses.payment.channelNone') }}</option>
              <option v-for="m in channelOptions" :key="m.value" :value="m.value">{{ m.label }}</option>
            </select>
          </div>
          <div>
            <label for="paid-channel-detail" class="mb-1 block text-sm text-gray-700">{{ t('expenses.payment.channelDetail') }}</label>
            <input
              id="paid-channel-detail"
              v-model="channelDetail"
              type="text"
              maxlength="200"
              :placeholder="t('expenses.payment.channelDetailPlaceholder')"
              class="block w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
            />
          </div>
          <div>
            <label for="paid-reference" class="mb-1 block text-sm text-gray-700">{{ t('expenses.payment.paymentReference') }}</label>
            <input
              id="paid-reference"
              v-model="reference"
              type="text"
              maxlength="200"
              class="block w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
              data-testid="paid-reference"
            />
          </div>
        </div>
        <p v-if="error" class="mt-3 text-sm text-red-600" role="alert" data-testid="expense-pay-error">{{ error }}</p>
        <div class="mt-4 flex justify-end gap-2">
          <button type="button" class="btn-secondary text-sm" @click="close">{{ t('common.cancel') }}</button>
          <button type="submit" class="btn-primary text-sm" :disabled="!paidAt || busy" data-testid="expense-pay-submit">
            {{ t('expenses.actions.markPaid') }}
          </button>
        </div>
      </form>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePaymentMethodsStore } from '@/stores/paymentMethods'
import { statementLineErrorMessage } from '../utils/statementLine'

export interface ExpensePayDetails {
  channel?: string
  channel_detail?: string
  payment_reference?: string
}

/**
 * Record that an approved expense (a supplier bill) was paid: the day, the payment method and the
 * reference. Used on the expense page and in the Payment Center; the caller decides how to submit
 * (the expense posts its payment to the ledger as before).
 */
const props = defineProps<{
  modelValue: boolean
  /** What is being paid, already localized (e.g. "Plomberie Konan · 85 000 F CFA"). */
  summary?: string
  submit: (paidAt: string, details: ExpensePayDetails) => Promise<void>
}>()
const emit = defineEmits<{
  (e: 'update:modelValue', open: boolean): void
  (e: 'paid'): void
}>()

const { t, locale } = useI18n()
const paymentMethods = usePaymentMethodsStore()
const channelOptions = computed(() => paymentMethods.options(locale.value.startsWith('fr') ? 'fr' : 'en'))

const today = () => new Date().toISOString().split('T')[0]
const paidAt = ref(today())
const channel = ref('')
const channelDetail = ref('')
const reference = ref('')
const error = ref('')
const busy = ref(false)

watch(() => props.modelValue, open => {
  if (!open) return
  paidAt.value = today()
  channel.value = ''
  channelDetail.value = ''
  reference.value = ''
  error.value = ''
})

function close(): void {
  emit('update:modelValue', false)
}

async function submit(): Promise<void> {
  if (!paidAt.value || busy.value) return
  error.value = ''
  const details: ExpensePayDetails = {}
  if (channel.value) details.channel = channel.value
  if (channelDetail.value.trim()) details.channel_detail = channelDetail.value.trim()
  if (reference.value.trim()) details.payment_reference = reference.value.trim()
  busy.value = true
  try {
    await props.submit(`${paidAt.value}T00:00:00Z`, details)
  } catch (err: unknown) {
    error.value = statementLineErrorMessage(err, t) ?? t('expenses.errors.generic')
    return
  } finally {
    busy.value = false
  }
  emit('paid')
  close()
}

onMounted(() => {
  paymentMethods.load().catch(() => { /* optional: the list stays empty */ })
})
</script>
