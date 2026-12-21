<template>
  <fieldset class="space-y-3 rounded-lg border border-gray-200 bg-white p-4" data-testid="payment-fields">
    <legend class="px-1 text-sm font-semibold text-gray-800">{{ t('expenses.payment.title') }}</legend>

    <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
      <!-- Purpose: only when the bearer has a choice -->
      <div v-if="purposeOptions.length > 0">
        <label for="expense-purpose" class="mb-1 block text-xs font-medium text-gray-700">
          {{ t('expenses.payment.purpose') }}
        </label>
        <select
          id="expense-purpose"
          v-model="model.purpose"
          class="block w-full rounded-md border border-gray-300 py-2 pl-2 pr-8 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
          data-testid="expense-purpose"
        >
          <option v-for="p in purposeOptions" :key="p" :value="p">{{ t(`expenses.purpose.${p}`) }}</option>
        </select>
      </div>

      <!-- Funded by: owner-share lines only -->
      <div v-if="ownerShare">
        <label for="expense-funded-by" class="mb-1 block text-xs font-medium text-gray-700">
          {{ t('expenses.payment.fundedBy') }}
        </label>
        <select
          id="expense-funded-by"
          v-model="model.funded_by"
          class="block w-full rounded-md border border-gray-300 py-2 pl-2 pr-8 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
          data-testid="expense-funded-by"
        >
          <option v-for="f in FUNDED_BY_OPTIONS" :key="f" :value="f">{{ t(`expenses.fundedBy.${f}`) }}</option>
        </select>
      </div>

      <!-- Channel -->
      <div>
        <label for="expense-channel" class="mb-1 block text-xs font-medium text-gray-700">
          {{ t('expenses.payment.channel') }}
        </label>
        <select
          id="expense-channel"
          v-model="model.channel"
          class="block w-full rounded-md border border-gray-300 py-2 pl-2 pr-8 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
          data-testid="expense-channel"
        >
          <option value="">{{ t('expenses.payment.channelNone') }}</option>
          <option v-for="m in channelOptions" :key="m.value" :value="m.value">{{ m.label }}</option>
        </select>
      </div>

      <div>
        <label for="expense-channel-detail" class="mb-1 block text-xs font-medium text-gray-700">
          {{ t('expenses.payment.channelDetail') }}
        </label>
        <input
          id="expense-channel-detail"
          v-model="model.channel_detail"
          type="text"
          maxlength="200"
          :placeholder="t('expenses.payment.channelDetailPlaceholder')"
          class="block w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
          data-testid="expense-channel-detail"
        />
      </div>

      <div>
        <label for="expense-payment-reference" class="mb-1 block text-xs font-medium text-gray-700">
          {{ t('expenses.payment.paymentReference') }}
        </label>
        <input
          id="expense-payment-reference"
          v-model="model.payment_reference"
          type="text"
          maxlength="200"
          class="block w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
          data-testid="expense-payment-reference"
        />
      </div>

      <!-- Recipient -->
      <div>
        <label for="expense-recipient-type" class="mb-1 block text-xs font-medium text-gray-700">
          {{ t('expenses.payment.recipientType') }}
        </label>
        <select
          id="expense-recipient-type"
          v-model="model.recipient_type"
          class="block w-full rounded-md border border-gray-300 py-2 pl-2 pr-8 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
          data-testid="expense-recipient-type"
        >
          <option value="">{{ t('expenses.payment.recipientNone') }}</option>
          <option v-for="r in RECIPIENT_TYPES" :key="r" :value="r">{{ t(`expenses.recipientType.${r}`) }}</option>
        </select>
      </div>

      <div v-if="model.recipient_type">
        <label for="expense-recipient-name" class="mb-1 block text-xs font-medium text-gray-700">
          {{ t('expenses.payment.recipientName') }}
        </label>
        <input
          id="expense-recipient-name"
          v-model="model.recipient_name"
          type="text"
          maxlength="200"
          class="block w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-500"
          data-testid="expense-recipient-name"
        />
      </div>
    </div>
  </fieldset>
</template>

<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePaymentMethodsStore } from '@/stores/paymentMethods'
import type { ExpenseBearerType } from '../types/expense'
import {
  FUNDED_BY_OPTIONS,
  RECIPIENT_TYPES,
  isOwnerShareBearer,
  purposesForBearer,
  type StatementLineForm,
} from '../utils/statementLine'

const props = defineProps<{
  bearerType: ExpenseBearerType | null
  /** Picked vendor (id + name); prefills the recipient as a vendor. */
  vendorId?: string | null
  vendorName?: string
}>()

// The parent owns the object; fields are mutated in place (same pattern as form state elsewhere).
const model = defineModel<StatementLineForm>({ required: true })

const { t, locale } = useI18n()
const paymentMethodsStore = usePaymentMethodsStore()

const ownerShare = computed(() => isOwnerShareBearer(props.bearerType))
const purposeOptions = computed(() => purposesForBearer(props.bearerType))
const channelOptions = computed(() => paymentMethodsStore.options(locale.value.startsWith('fr') ? 'fr' : 'en'))

onMounted(() => {
  paymentMethodsStore.load().catch(() => { /* surfaced via store.error; channel is optional */ })
})

// Reset bearer-specific fields when the bearer changes so a stale value is never sent.
watch(
  () => props.bearerType,
  (bearer) => {
    model.value.purpose = purposesForBearer(bearer)[0] ?? ''
    model.value.funded_by = isOwnerShareBearer(bearer) ? 'owner_funds' : ''
  },
  { immediate: true }
)

// Prefill the recipient as the picked vendor, unless the user chose something else.
watch(
  () => [props.vendorId, props.vendorName] as const,
  ([id, name], old) => {
    if (id && name) {
      if (!model.value.recipient_type || model.value.recipient_type === 'vendor') {
        model.value.recipient_type = 'vendor'
        model.value.recipient_name = name
      }
    } else if (old?.[0] && model.value.recipient_type === 'vendor') {
      model.value.recipient_type = ''
      model.value.recipient_name = ''
    }
  },
  { immediate: true }
)
</script>
