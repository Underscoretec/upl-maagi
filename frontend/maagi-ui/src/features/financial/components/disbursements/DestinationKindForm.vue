<template>
  <div class="space-y-4">
    <!-- Kind picker -->
    <div>
      <label class="block text-sm font-medium text-gray-700 mb-1">
        {{ t('disbursement.destinations.kindLabel') }}
      </label>
      <select
        :value="modelValue.destinationKind"
        @change="onKindChange(($event.target as HTMLSelectElement).value as DestinationKind)"
        class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
        :disabled="disabled"
      >
        <option v-for="kind in DESTINATION_KINDS" :key="kind" :value="kind">
          {{ t(`disbursement.destinationKind.${kind}`) }}
        </option>
      </select>
    </div>

    <!-- Display label -->
    <div>
      <label class="block text-sm font-medium text-gray-700 mb-1">
        {{ t('disbursement.destinations.fields.displayLabel') }}
      </label>
      <input
        type="text"
        :value="modelValue.displayLabel"
        @input="emit('update:modelValue', { ...modelValue, displayLabel: ($event.target as HTMLInputElement).value })"
        :placeholder="t('disbursement.destinations.fields.displayLabelPlaceholder')"
        class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
        :disabled="disabled"
      />
    </div>

    <!-- bank_account / bank_transfer (BE canonical) — same fields. -->
    <template v-if="modelValue.destinationKind === 'bank_account' || modelValue.destinationKind === 'bank_transfer'">
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('disbursement.destinations.fields.bank_name') }}
          </label>
          <input
            type="text"
            :value="(modelValue.details as BankAccountDetails).bank_name"
            @input="patchDetails({ bank_name: ($event.target as HTMLInputElement).value })"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            :disabled="disabled"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('disbursement.destinations.fields.account_holder') }}
          </label>
          <input
            type="text"
            :value="(modelValue.details as BankAccountDetails).account_holder"
            @input="patchDetails({ account_holder: ($event.target as HTMLInputElement).value })"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            :disabled="disabled"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('disbursement.destinations.fields.account_number') }}
          </label>
          <input
            type="text"
            :value="(modelValue.details as BankAccountDetails).account_number"
            @input="patchDetails({ account_number: ($event.target as HTMLInputElement).value })"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            :disabled="disabled"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('disbursement.destinations.fields.swift') }}
          </label>
          <input
            type="text"
            :value="(modelValue.details as BankAccountDetails).swift"
            @input="patchDetails({ swift: ($event.target as HTMLInputElement).value })"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            :disabled="disabled"
          />
        </div>
        <div class="sm:col-span-2">
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('disbursement.destinations.fields.iban') }}
          </label>
          <input
            type="text"
            :value="(modelValue.details as BankAccountDetails).iban"
            @input="patchDetails({ iban: ($event.target as HTMLInputElement).value })"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            :disabled="disabled"
          />
        </div>
      </div>
    </template>

    <!-- mobile_money fields -->
    <template v-if="modelValue.destinationKind === 'mobile_money'">
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('disbursement.destinations.fields.provider') }}
          </label>
          <select
            :value="(modelValue.details as MobileMoneyDetails).provider"
            @change="patchDetails({ provider: ($event.target as HTMLSelectElement).value })"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            :disabled="disabled"
          >
            <option v-for="p in MOBILE_MONEY_PROVIDERS" :key="p" :value="p">
              {{ t(`disbursement.destinations.providers.${p}`) }}
            </option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('disbursement.destinations.fields.phone_number') }}
          </label>
          <input
            type="tel"
            :value="(modelValue.details as MobileMoneyDetails).phone_number"
            @input="patchDetails({ phone_number: ($event.target as HTMLInputElement).value })"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            :disabled="disabled"
          />
        </div>
        <div class="sm:col-span-2">
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('disbursement.destinations.fields.registered_name') }}
          </label>
          <input
            type="text"
            :value="(modelValue.details as MobileMoneyDetails).registered_name"
            @input="patchDetails({ registered_name: ($event.target as HTMLInputElement).value })"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            :disabled="disabled"
          />
        </div>
      </div>
    </template>

    <!-- cash_pickup fields -->
    <template v-if="modelValue.destinationKind === 'cash_pickup'">
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('disbursement.destinations.fields.location') }}
          </label>
          <input
            type="text"
            :value="(modelValue.details as CashPickupDetails).location"
            @input="patchDetails({ location: ($event.target as HTMLInputElement).value })"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            :disabled="disabled"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('disbursement.destinations.fields.contact_name') }}
          </label>
          <input
            type="text"
            :value="(modelValue.details as CashPickupDetails).contact_name"
            @input="patchDetails({ contact_name: ($event.target as HTMLInputElement).value })"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            :disabled="disabled"
          />
        </div>
      </div>
    </template>

    <!-- check_to_payee fields -->
    <template v-if="modelValue.destinationKind === 'check_to_payee'">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          {{ t('disbursement.destinations.fields.payee_name_on_check') }}
        </label>
        <input
          type="text"
          :value="(modelValue.details as CheckToPayeeDetails).payee_name_on_check"
          @input="patchDetails({ payee_name_on_check: ($event.target as HTMLInputElement).value })"
          class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
          :disabled="disabled"
        />
      </div>
    </template>

    <!-- wire_swift fields -->
    <template v-if="modelValue.destinationKind === 'wire_swift'">
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('disbursement.destinations.fields.intermediary_bank') }}
          </label>
          <input
            type="text"
            :value="(modelValue.details as WireSwiftDetails).intermediary_bank"
            @input="patchDetails({ intermediary_bank: ($event.target as HTMLInputElement).value })"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            :disabled="disabled"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            {{ t('disbursement.destinations.fields.charges_party') }}
          </label>
          <select
            :value="(modelValue.details as WireSwiftDetails).charges_party"
            @change="patchDetails({ charges_party: ($event.target as HTMLSelectElement).value })"
            class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            :disabled="disabled"
          >
            <option value="OUR">{{ t('disbursement.destinations.chargesParty.OUR') }}</option>
            <option value="BEN">{{ t('disbursement.destinations.chargesParty.BEN') }}</option>
            <option value="SHA">{{ t('disbursement.destinations.chargesParty.SHA') }}</option>
          </select>
        </div>
      </div>
    </template>

    <!-- other fields -->
    <template v-if="modelValue.destinationKind === 'other'">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          {{ t('disbursement.destinations.fields.free_form') }}
        </label>
        <textarea
          :value="(modelValue.details as OtherDetails).free_form"
          @input="patchDetails({ free_form: ($event.target as HTMLTextAreaElement).value })"
          rows="3"
          class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
          :disabled="disabled"
        />
      </div>
    </template>

    <!-- isPrimary checkbox -->
    <div class="flex items-center">
      <input
        type="checkbox"
        :checked="modelValue.isPrimary"
        @change="emit('update:modelValue', { ...modelValue, isPrimary: ($event.target as HTMLInputElement).checked })"
        class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
        :disabled="disabled"
        id="destination-is-primary"
      />
      <label for="destination-is-primary" class="ml-2 text-sm text-gray-700">
        {{ t('disbursement.destinations.fields.isPrimary') }}
      </label>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { DestinationKind } from '@/services/paymentDestinationApi'
import {
  DESTINATION_KINDS,
  MOBILE_MONEY_PROVIDERS,
  defaultDetailsForKind,
} from './destinationKind'
import type {
  DestinationFormValue,
  BankAccountDetails,
  MobileMoneyDetails,
  CashPickupDetails,
  CheckToPayeeDetails,
  WireSwiftDetails,
  OtherDetails,
} from './destinationKind'

const { t } = useI18n()

const props = withDefaults(defineProps<{
  modelValue: DestinationFormValue
  disabled?: boolean
  /** Default payee name — used to pre-populate payee_name_on_check */
  defaultPayeeName?: string
}>(), {
  disabled: false,
  defaultPayeeName: '',
})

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
</script>
