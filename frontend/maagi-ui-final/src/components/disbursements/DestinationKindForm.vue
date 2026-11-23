<script setup lang="ts">
/**
 * DestinationKindForm — kind-specific field renderer for a payment destination.
 *
 * Used inside RecordDisbursementModal (step 4) and OwnerPaymentDestinations.
 * All fields are local to the form value; the caller persists via
 * paymentDestinationApi.create / update.
 *
 * Field names mirror the backend domain types in
 * `internal/modules/financial/domain/payment_destination.go`.
 */
import { useTranslation } from 'i18next-vue'
import type { DestinationKind } from '@/services/paymentDestinationApi'
import {
  DESTINATION_KINDS,
  MOBILE_MONEY_PROVIDERS,
  defaultDetailsForKind,
} from './destinationKind'
import type {
  DestinationFormValue,
  BankTransferDetails,
  MobileMoneyDetails,
  CashPickupDetails,
  CheckToPayeeDetails,
  WireSwiftDetails,
  OtherDestinationDetails,
} from './destinationKind'

const { t } = useTranslation()

const props = withDefaults(
  defineProps<{
    modelValue: DestinationFormValue
    disabled?: boolean
    /** Default payee name — used to pre-populate account_name / payable_to. */
    defaultPayeeName?: string
  }>(),
  { disabled: false, defaultPayeeName: '' },
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: DestinationFormValue): void
}>()

function onKindChange(kind: DestinationKind): void {
  emit('update:modelValue', {
    ...props.modelValue,
    destinationKind: kind,
    details: defaultDetailsForKind(kind, props.defaultPayeeName),
  })
}

function patchDetails(patch: Record<string, unknown>): void {
  emit('update:modelValue', {
    ...props.modelValue,
    details: { ...props.modelValue.details, ...patch },
  })
}

const inputCls =
  'block w-full h-10 px-3 rounded-md border border-input bg-background text-sm focus:outline-none focus:ring-2 focus:ring-ring focus:border-input disabled:opacity-50 disabled:cursor-not-allowed'
const labelCls = 'block text-xs font-medium text-foreground mb-1'
</script>

<template>
  <div class="space-y-4">
    <!-- Kind picker -->
    <div>
      <label :class="labelCls">{{ t('disbursement.destinations.kindLabel', 'Destination type') }}</label>
      <select
        :value="modelValue.destinationKind"
        :class="inputCls"
        :disabled="disabled"
        @change="onKindChange(($event.target as HTMLSelectElement).value as DestinationKind)"
      >
        <option v-for="kind in DESTINATION_KINDS" :key="kind" :value="kind">
          {{ t(`disbursement.destinationKind.${kind}`, kind) }}
        </option>
      </select>
    </div>

    <!-- Display label -->
    <div>
      <label :class="labelCls">{{ t('disbursement.destinations.fields.displayLabel', 'Label') }}</label>
      <input
        type="text"
        :value="modelValue.displayLabel"
        :placeholder="t('disbursement.destinations.fields.displayLabelPlaceholder', 'e.g. Main account')"
        :class="inputCls"
        :disabled="disabled"
        @input="emit('update:modelValue', { ...modelValue, displayLabel: ($event.target as HTMLInputElement).value })"
      />
    </div>

    <!-- bank_transfer -->
    <template v-if="modelValue.destinationKind === 'bank_transfer'">
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label :class="labelCls">{{ t('disbursement.destinations.fields.bank_name', 'Bank name') }}</label>
          <input
            type="text"
            :value="(modelValue.details as BankTransferDetails).bank_name"
            :class="inputCls"
            :disabled="disabled"
            @input="patchDetails({ bank_name: ($event.target as HTMLInputElement).value })"
          />
        </div>
        <div>
          <label :class="labelCls">{{ t('disbursement.destinations.fields.account_name', 'Account name') }}</label>
          <input
            type="text"
            :value="(modelValue.details as BankTransferDetails).account_name"
            :class="inputCls"
            :disabled="disabled"
            @input="patchDetails({ account_name: ($event.target as HTMLInputElement).value })"
          />
        </div>
        <div>
          <label :class="labelCls">{{ t('disbursement.destinations.fields.account_number', 'Account number') }}</label>
          <input
            type="text"
            :value="(modelValue.details as BankTransferDetails).account_number"
            :class="inputCls"
            :disabled="disabled"
            @input="patchDetails({ account_number: ($event.target as HTMLInputElement).value })"
          />
        </div>
        <div>
          <label :class="labelCls">{{ t('disbursement.destinations.fields.swift_code', 'SWIFT / BIC code') }}</label>
          <input
            type="text"
            :value="(modelValue.details as BankTransferDetails).swift_code"
            :class="inputCls"
            :disabled="disabled"
            @input="patchDetails({ swift_code: ($event.target as HTMLInputElement).value })"
          />
        </div>
        <div class="sm:col-span-2">
          <label :class="labelCls">{{ t('disbursement.destinations.fields.iban', 'IBAN') }}</label>
          <input
            type="text"
            :value="(modelValue.details as BankTransferDetails).iban"
            :class="inputCls"
            :disabled="disabled"
            @input="patchDetails({ iban: ($event.target as HTMLInputElement).value })"
          />
        </div>
      </div>
    </template>

    <!-- mobile_money -->
    <template v-if="modelValue.destinationKind === 'mobile_money'">
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label :class="labelCls">{{ t('disbursement.destinations.fields.provider', 'Provider') }}</label>
          <select
            :value="(modelValue.details as MobileMoneyDetails).provider"
            :class="inputCls"
            :disabled="disabled"
            @change="patchDetails({ provider: ($event.target as HTMLSelectElement).value })"
          >
            <option v-for="p in MOBILE_MONEY_PROVIDERS" :key="p" :value="p">
              {{ t(`disbursement.destinations.providers.${p}`, p) }}
            </option>
          </select>
        </div>
        <div>
          <label :class="labelCls">{{ t('disbursement.destinations.fields.phone', 'Phone number') }}</label>
          <input
            type="tel"
            :value="(modelValue.details as MobileMoneyDetails).phone"
            :class="inputCls"
            :disabled="disabled"
            @input="patchDetails({ phone: ($event.target as HTMLInputElement).value })"
          />
        </div>
        <div class="sm:col-span-2">
          <label :class="labelCls">{{ t('disbursement.destinations.fields.account_name', 'Account name') }}</label>
          <input
            type="text"
            :value="(modelValue.details as MobileMoneyDetails).account_name"
            :class="inputCls"
            :disabled="disabled"
            @input="patchDetails({ account_name: ($event.target as HTMLInputElement).value })"
          />
        </div>
      </div>
    </template>

    <!-- cash_pickup -->
    <template v-if="modelValue.destinationKind === 'cash_pickup'">
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label :class="labelCls">{{ t('disbursement.destinations.fields.pickup_location', 'Pickup location') }}</label>
          <input
            type="text"
            :value="(modelValue.details as CashPickupDetails).pickup_location"
            :class="inputCls"
            :disabled="disabled"
            @input="patchDetails({ pickup_location: ($event.target as HTMLInputElement).value })"
          />
        </div>
        <div>
          <label :class="labelCls">{{ t('disbursement.destinations.fields.contact_name', 'Contact name') }}</label>
          <input
            type="text"
            :value="(modelValue.details as CashPickupDetails).contact_name"
            :class="inputCls"
            :disabled="disabled"
            @input="patchDetails({ contact_name: ($event.target as HTMLInputElement).value })"
          />
        </div>
        <div class="sm:col-span-2">
          <label :class="labelCls">{{ t('disbursement.destinations.fields.contact_phone', 'Contact phone (optional)') }}</label>
          <input
            type="tel"
            :value="(modelValue.details as CashPickupDetails).contact_phone"
            :class="inputCls"
            :disabled="disabled"
            @input="patchDetails({ contact_phone: ($event.target as HTMLInputElement).value })"
          />
        </div>
      </div>
    </template>

    <!-- check_to_payee -->
    <template v-if="modelValue.destinationKind === 'check_to_payee'">
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label :class="labelCls">{{ t('disbursement.destinations.fields.payable_to', 'Payable to') }}</label>
          <input
            type="text"
            :value="(modelValue.details as CheckToPayeeDetails).payable_to"
            :class="inputCls"
            :disabled="disabled"
            @input="patchDetails({ payable_to: ($event.target as HTMLInputElement).value })"
          />
        </div>
        <div>
          <label :class="labelCls">{{ t('disbursement.destinations.fields.mailing_address', 'Mailing address') }}</label>
          <input
            type="text"
            :value="(modelValue.details as CheckToPayeeDetails).mailing_address"
            :class="inputCls"
            :disabled="disabled"
            @input="patchDetails({ mailing_address: ($event.target as HTMLInputElement).value })"
          />
        </div>
      </div>
    </template>

    <!-- wire_swift -->
    <template v-if="modelValue.destinationKind === 'wire_swift'">
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label :class="labelCls">{{ t('disbursement.destinations.fields.swift_code', 'SWIFT / BIC code') }}</label>
          <input
            type="text"
            :value="(modelValue.details as WireSwiftDetails).swift_code"
            :class="inputCls"
            :disabled="disabled"
            @input="patchDetails({ swift_code: ($event.target as HTMLInputElement).value })"
          />
        </div>
        <div>
          <label :class="labelCls">{{ t('disbursement.destinations.fields.bank_name', 'Bank name') }}</label>
          <input
            type="text"
            :value="(modelValue.details as WireSwiftDetails).bank_name"
            :class="inputCls"
            :disabled="disabled"
            @input="patchDetails({ bank_name: ($event.target as HTMLInputElement).value })"
          />
        </div>
        <div>
          <label :class="labelCls">{{ t('disbursement.destinations.fields.account_number', 'Account number') }}</label>
          <input
            type="text"
            :value="(modelValue.details as WireSwiftDetails).account_number"
            :class="inputCls"
            :disabled="disabled"
            @input="patchDetails({ account_number: ($event.target as HTMLInputElement).value })"
          />
        </div>
        <div>
          <label :class="labelCls">{{ t('disbursement.destinations.fields.account_name', 'Account name') }}</label>
          <input
            type="text"
            :value="(modelValue.details as WireSwiftDetails).account_name"
            :class="inputCls"
            :disabled="disabled"
            @input="patchDetails({ account_name: ($event.target as HTMLInputElement).value })"
          />
        </div>
        <div class="sm:col-span-2">
          <label :class="labelCls">{{ t('disbursement.destinations.fields.intermediary_bank', 'Intermediary bank (optional)') }}</label>
          <input
            type="text"
            :value="(modelValue.details as WireSwiftDetails).intermediary_bank"
            :class="inputCls"
            :disabled="disabled"
            @input="patchDetails({ intermediary_bank: ($event.target as HTMLInputElement).value })"
          />
        </div>
      </div>
    </template>

    <!-- other -->
    <template v-if="modelValue.destinationKind === 'other'">
      <div>
        <label :class="labelCls">{{ t('disbursement.destinations.fields.description', 'Description') }}</label>
        <textarea
          :value="(modelValue.details as OtherDestinationDetails).description"
          rows="3"
          class="block w-full px-3 py-2 rounded-md border border-input bg-background text-sm focus:outline-none focus:ring-2 focus:ring-ring focus:border-input disabled:opacity-50 disabled:cursor-not-allowed"
          :disabled="disabled"
          @input="patchDetails({ description: ($event.target as HTMLTextAreaElement).value })"
        />
      </div>
    </template>

    <!-- isPrimary -->
    <div class="flex items-center gap-2">
      <input
        id="destination-is-primary"
        type="checkbox"
        :checked="modelValue.isPrimary"
        class="h-4 w-4 rounded border-input text-primary focus:ring-ring"
        :disabled="disabled"
        @change="emit('update:modelValue', { ...modelValue, isPrimary: ($event.target as HTMLInputElement).checked })"
      />
      <label for="destination-is-primary" class="text-sm text-foreground">
        {{ t('disbursement.destinations.fields.isPrimary', 'Set as primary destination') }}
      </label>
    </div>
  </div>
</template>
