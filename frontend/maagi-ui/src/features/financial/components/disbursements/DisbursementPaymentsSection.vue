<template>
  <section data-testid="disbursement-payments">
    <div class="mb-3 flex items-center justify-between gap-3">
      <h3 class="text-sm font-medium text-gray-900">
        {{ t('paymentCenter.detail.payments.title') }}
      </h3>
      <button
        v-if="canAddPayment && !formOpen"
        type="button"
        class="rounded-md border border-blue-600 px-3 py-1 text-sm font-medium text-blue-700 hover:bg-blue-50 focus:outline-none focus:ring-2 focus:ring-blue-500"
        data-testid="payment-add-button"
        @click="openForm"
      >
        {{ t('paymentCenter.detail.payments.add') }}
      </button>
    </div>

    <p v-if="loading" class="text-sm text-gray-500" data-testid="payments-loading">
      {{ t('paymentCenter.detail.payments.loading') }}
    </p>
    <p v-else-if="loadError" class="text-sm text-red-700" role="alert" data-testid="payments-load-error">
      {{ t(loadError) }}
    </p>
    <template v-else>
      <!-- Totals -->
      <dl class="mb-3 grid grid-cols-2 gap-3" data-testid="payments-totals">
        <div class="rounded-md border border-gray-200 bg-gray-50 p-3">
          <dt class="text-xs uppercase tracking-wide text-gray-500">{{ t('paymentCenter.detail.payments.paid') }}</dt>
          <dd class="mt-1 text-base font-semibold text-gray-900" data-testid="payments-paid">{{ formatMoney(paid) }}</dd>
        </div>
        <div class="rounded-md border border-gray-200 bg-gray-50 p-3">
          <dt class="text-xs uppercase tracking-wide text-gray-500">{{ t('paymentCenter.detail.payments.remaining') }}</dt>
          <dd class="mt-1 text-base font-semibold text-gray-900" data-testid="payments-remaining">{{ formatMoney(remaining) }}</dd>
        </div>
      </dl>

      <!-- List -->
      <ul v-if="payments.length > 0" class="divide-y divide-gray-200 rounded-md border border-gray-200" data-testid="payments-list">
        <li
          v-for="p in payments"
          :key="p.id"
          class="space-y-0.5 p-3 text-sm"
          :data-testid="`payment-row-${p.id}`"
        >
          <div class="flex items-baseline justify-between gap-3">
            <span class="font-medium text-gray-900">{{ formatMoney(p.amount) }}</span>
            <time class="shrink-0 text-xs text-gray-500">{{ formatCalendarDate(p.paidAt, { locale }) }}</time>
          </div>
          <p class="text-gray-700">
            {{ channelLabel(p.channel) }}<span v-if="p.channelDetail"> · {{ p.channelDetail }}</span>
          </p>
          <p v-if="recipientText(p)" class="text-xs text-gray-500">
            {{ t('paymentCenter.detail.payments.recipient') }}: {{ recipientText(p) }}
          </p>
          <p v-if="p.reference" class="text-xs text-gray-500">
            {{ t('paymentCenter.detail.payments.reference') }}: {{ p.reference }}
          </p>
        </li>
      </ul>
      <p v-else class="text-sm italic text-gray-400" data-testid="payments-empty">
        {{ t('paymentCenter.detail.payments.empty') }}
      </p>
    </template>

    <!-- Add payment form -->
    <form
      v-if="formOpen && canAddPayment"
      class="mt-4 space-y-3 rounded-md border border-gray-200 bg-white p-4"
      data-testid="payment-form"
      @submit.prevent="submit"
    >
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <div>
          <label for="payment-amount" class="mb-1 block text-xs font-medium text-gray-700">
            {{ t('paymentCenter.detail.payments.amount') }} ({{ remaining.currency }})
          </label>
          <input
            id="payment-amount"
            v-model.number="form.amount"
            type="number"
            min="0"
            step="any"
            class="block w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            data-testid="payment-amount"
          />
        </div>
        <div>
          <label for="payment-channel" class="mb-1 block text-xs font-medium text-gray-700">
            {{ t('paymentCenter.detail.payments.channel') }}
          </label>
          <select
            id="payment-channel"
            v-model="form.channel"
            required
            class="block w-full rounded-md border border-gray-300 py-2 pl-2 pr-8 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            data-testid="payment-channel"
          >
            <option value="">{{ t('paymentCenter.detail.payments.channelPlaceholder') }}</option>
            <option v-for="m in channelOptions" :key="m.value" :value="m.value">{{ m.label }}</option>
          </select>
        </div>
        <div>
          <label for="payment-channel-detail" class="mb-1 block text-xs font-medium text-gray-700">
            {{ t('paymentCenter.detail.payments.channelDetail') }}
          </label>
          <input
            id="payment-channel-detail"
            v-model="form.channelDetail"
            type="text"
            maxlength="200"
            :placeholder="t('paymentCenter.detail.payments.channelDetailPlaceholder')"
            class="block w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            data-testid="payment-channel-detail"
          />
        </div>
        <div>
          <label for="payment-paid-at" class="mb-1 block text-xs font-medium text-gray-700">
            {{ t('paymentCenter.detail.payments.paidAt') }}
          </label>
          <input
            id="payment-paid-at"
            v-model="form.paidAt"
            type="date"
            class="block w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            data-testid="payment-paid-at"
          />
        </div>
        <div>
          <label for="payment-recipient-type" class="mb-1 block text-xs font-medium text-gray-700">
            {{ t('paymentCenter.detail.payments.recipientType') }}
          </label>
          <select
            id="payment-recipient-type"
            v-model="form.recipientType"
            class="block w-full rounded-md border border-gray-300 py-2 pl-2 pr-8 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            data-testid="payment-recipient-type"
          >
            <option v-for="r in RECIPIENT_TYPES" :key="r" :value="r">
              {{ t(`paymentCenter.detail.payments.recipientTypes.${r}`) }}
            </option>
          </select>
        </div>
        <div>
          <label for="payment-recipient-name" class="mb-1 block text-xs font-medium text-gray-700">
            {{ t('paymentCenter.detail.payments.recipientName') }}
          </label>
          <input
            id="payment-recipient-name"
            v-model="form.recipientName"
            type="text"
            maxlength="200"
            class="block w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            data-testid="payment-recipient-name"
          />
        </div>
        <div class="sm:col-span-2">
          <label for="payment-reference" class="mb-1 block text-xs font-medium text-gray-700">
            {{ t('paymentCenter.detail.payments.reference') }}
          </label>
          <input
            id="payment-reference"
            v-model="form.reference"
            type="text"
            maxlength="200"
            class="block w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            data-testid="payment-reference"
          />
        </div>
      </div>

      <p v-if="formError" class="text-sm text-red-700" role="alert" data-testid="payment-form-error">
        {{ formError }}
      </p>

      <div class="flex justify-end gap-3">
        <button
          type="button"
          class="rounded-md border border-gray-300 px-4 py-2 text-sm text-gray-700 hover:bg-gray-50"
          data-testid="payment-cancel"
          @click="formOpen = false"
        >
          {{ t('paymentCenter.detail.payments.cancel') }}
        </button>
        <button
          type="submit"
          class="rounded-md bg-blue-600 px-4 py-2 text-sm text-white hover:bg-blue-700 focus:ring-2 focus:ring-blue-500 disabled:opacity-50"
          :disabled="saving"
          data-testid="payment-submit"
        >
          {{ saving ? t('paymentCenter.detail.payments.saving') : t('paymentCenter.detail.payments.save') }}
        </button>
      </div>
    </form>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { disbursementApi } from '@/services/disbursementApi'
import type {
  Disbursement,
  DisbursementPayment,
  DisbursementPaymentRecipientType,
  PaymentMoney,
} from '@/services/disbursementApi'
import { usePaymentMethodsStore } from '@/stores/paymentMethods'
import { useToast } from '@/composables/useToast'
import { formatCalendarDate } from '@/utils/date'
import { paymentErrorKey } from './disbursementPaymentErrors'

const props = defineProps<{ disbursement: Disbursement }>()
const emit = defineEmits<{
  /** A payment was recorded; the parent should refresh the disbursement. */
  changed: []
  /** Number of payments after each load (drives the mark-deposited hint). */
  loaded: [count: number]
}>()

const RECIPIENT_TYPES: DisbursementPaymentRecipientType[] = ['owner', 'third_party', 'vendor', 'renter', 'other']

const { t, locale } = useI18n()
const toast = useToast()
const paymentMethodsStore = usePaymentMethodsStore()

const payments = ref<DisbursementPayment[]>([])
const emptyMoney = (): PaymentMoney => ({ amount: 0, currency: props.disbursement.amount.currency })
const paid = ref<PaymentMoney>(emptyMoney())
const remaining = ref<PaymentMoney>(emptyMoney())
const loading = ref(false)
const loadError = ref<string | null>(null)

const formOpen = ref(false)
const saving = ref(false)
const formError = ref<string | null>(null)
const form = reactive({
  amount: 0 as number | null,
  channel: '',
  channelDetail: '',
  recipientType: 'owner' as DisbursementPaymentRecipientType,
  recipientName: '',
  paidAt: '',
  reference: '',
})

const canAddPayment = computed(
  () => props.disbursement.status === 'pending_signature' && remaining.value.amount > 0,
)

const channelOptions = computed(() =>
  paymentMethodsStore.options(locale.value.startsWith('fr') ? 'fr' : 'en'),
)

function channelLabel(code: string): string {
  return channelOptions.value.find((o) => o.value === code)?.label ?? code
}

function recipientText(p: DisbursementPayment): string {
  const parts: string[] = []
  if (p.recipientType) parts.push(t(`paymentCenter.detail.payments.recipientTypes.${p.recipientType}`))
  if (p.recipientName) parts.push(p.recipientName)
  return parts.join(' · ')
}

function formatMoney(m: PaymentMoney): string {
  const currency = m.currency || 'XOF'
  try {
    return new Intl.NumberFormat(locale.value, {
      style: 'currency',
      currency,
      minimumFractionDigits: 0,
    }).format(m.amount)
  } catch {
    return `${m.amount.toLocaleString()} ${currency}`
  }
}

/** The payee type decides the default recipient type. */
function defaultRecipientType(): DisbursementPaymentRecipientType {
  switch (props.disbursement.payeeType) {
    case 'owner': return 'owner'
    case 'vendor': return 'vendor'
    case 'renter': return 'renter'
    default: return 'other'
  }
}

function todayLocal(): string {
  const d = new Date()
  const mm = String(d.getMonth() + 1).padStart(2, '0')
  const dd = String(d.getDate()).padStart(2, '0')
  return `${d.getFullYear()}-${mm}-${dd}`
}

function openForm(): void {
  form.amount = remaining.value.amount
  form.channel = ''
  form.channelDetail = ''
  form.recipientType = defaultRecipientType()
  form.recipientName = ''
  form.paidAt = todayLocal()
  form.reference = ''
  formError.value = null
  formOpen.value = true
}

async function load(): Promise<void> {
  loading.value = true
  loadError.value = null
  try {
    const summary = await disbursementApi.listPayments(props.disbursement.id)
    payments.value = summary.payments ?? []
    paid.value = summary.paid
    remaining.value = summary.remaining
    emit('loaded', payments.value.length)
  } catch {
    loadError.value = 'paymentCenter.detail.payments.loadFailed'
  } finally {
    loading.value = false
  }
}

async function submit(): Promise<void> {
  formError.value = null
  const amount = Number(form.amount)
  if (!Number.isFinite(amount) || amount <= 0) {
    formError.value = t('paymentCenter.detail.payments.validation.amountRequired')
    return
  }
  if (!form.channel) {
    formError.value = t('paymentCenter.detail.payments.validation.channelRequired')
    return
  }
  saving.value = true
  try {
    await disbursementApi.addPayment(props.disbursement.id, {
      amount: { amount, currency: remaining.value.currency || props.disbursement.amount.currency },
      channel: form.channel,
      channelDetail: form.channelDetail.trim() || undefined,
      recipientType: form.recipientType,
      recipientName: form.recipientName.trim() || undefined,
      paidAt: form.paidAt || undefined,
      reference: form.reference.trim() || undefined,
    })
    formOpen.value = false
    toast.success(t('paymentCenter.detail.payments.added'))
    await load()
    emit('changed')
  } catch (err) {
    formError.value = t(paymentErrorKey(err))
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  paymentMethodsStore.load().catch(() => { /* channel falls back to the raw code */ })
  void load()
})

// Reload when the disbursement changes (other id, or status moved after a transition).
watch(
  () => [props.disbursement.id, props.disbursement.status] as const,
  () => {
    formOpen.value = false
    void load()
  },
)
</script>
