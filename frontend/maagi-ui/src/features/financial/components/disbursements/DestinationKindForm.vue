<template>
  <div class="space-y-4">
    <!-- Kind picker -->
    <div>
      <label :for="`${uid}-kind`" class="block text-sm font-medium text-gray-700 mb-1">
        {{ t('disbursement.destinations.kindLabel') }}
      </label>
      <select
        :id="`${uid}-kind`"
        :value="modelValue.destinationKind"
        class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
        :disabled="disabled"
        data-testid="destination-kind"
        @change="onKindChange(($event.target as HTMLSelectElement).value as DestinationKind)"
      >
        <option v-for="kind in DESTINATION_KINDS" :key="kind" :value="kind">
          {{ t(`disbursement.destinationKind.${kind}`) }}
        </option>
      </select>
    </div>

    <!-- Display label -->
    <div>
      <label :for="`${uid}-label`" class="block text-sm font-medium text-gray-700 mb-1">
        {{ t('disbursement.destinations.fields.displayLabel') }} <span class="text-red-500">*</span>
      </label>
      <input
        :id="`${uid}-label`"
        type="text"
        :value="modelValue.displayLabel"
        :placeholder="t('disbursement.destinations.fields.displayLabelPlaceholder')"
        class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
        :disabled="disabled"
        data-testid="destination-field-display_label"
        @input="emit('update:modelValue', { ...modelValue, displayLabel: ($event.target as HTMLInputElement).value })"
      />
    </div>

    <!-- The kind's own details, as the backend reads them. -->
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
      <div
        v-for="field in fields"
        :key="`${modelValue.destinationKind}-${field.key}`"
        :class="{ 'sm:col-span-2': field.input === 'textarea' }"
      >
        <label :for="`${uid}-${field.key}`" class="block text-sm font-medium text-gray-700 mb-1">
          {{ t(`disbursement.destinations.fields.${field.key}`) }}
          <span v-if="field.required" class="text-red-500">*</span>
        </label>
        <select
          v-if="field.input === 'provider'"
          :id="`${uid}-${field.key}`"
          :value="detail(field.key)"
          class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
          :disabled="disabled"
          :data-testid="`destination-field-${field.key}`"
          @change="patchDetails({ [field.key]: ($event.target as HTMLSelectElement).value })"
        >
          <option v-for="p in MOBILE_MONEY_PROVIDERS" :key="p" :value="p">
            {{ t(`disbursement.destinations.providers.${p}`) }}
          </option>
        </select>
        <PhoneInput
          v-else-if="field.input === 'phone'"
          :id="`${uid}-${field.key}`"
          :model-value="detail(field.key)"
          :required="field.required"
          :disabled="disabled"
          :data-testid="`destination-field-${field.key}`"
          @update:model-value="patchDetails({ [field.key]: $event })"
          @update:valid="phoneValid[field.key] = $event"
        />
        <textarea
          v-else-if="field.input === 'textarea'"
          :id="`${uid}-${field.key}`"
          :value="detail(field.key)"
          rows="3"
          class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
          :disabled="disabled"
          :data-testid="`destination-field-${field.key}`"
          @input="patchDetails({ [field.key]: ($event.target as HTMLTextAreaElement).value })"
        />
        <input
          v-else
          :id="`${uid}-${field.key}`"
          type="text"
          :value="detail(field.key)"
          class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
          :disabled="disabled"
          :data-testid="`destination-field-${field.key}`"
          @input="patchDetails({ [field.key]: ($event.target as HTMLInputElement).value })"
        />
      </div>
    </div>

    <!-- isPrimary checkbox -->
    <div class="flex items-center">
      <input
        :id="`${uid}-primary`"
        type="checkbox"
        :checked="modelValue.isPrimary"
        class="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
        :disabled="disabled"
        @change="emit('update:modelValue', { ...modelValue, isPrimary: ($event.target as HTMLInputElement).checked })"
      />
      <label :for="`${uid}-primary`" class="ml-2 text-sm text-gray-700">
        {{ t('disbursement.destinations.fields.isPrimary') }}
      </label>
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * DestinationKindForm — the fields of one payment destination. Which details
 * are asked for, and which are required, comes from DESTINATION_FIELDS so the
 * form sends exactly what the backend reads.
 *
 * Emits `update:valid`: true once the label, every required detail and any
 * phone number are filled in correctly, so the parent can enable its save.
 */
import { computed, reactive, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import PhoneInput from '@/shared/components/PhoneInput.vue'
import type { DestinationKind } from '@/services/paymentDestinationApi'
import {
  DESTINATION_FIELDS,
  DESTINATION_KINDS,
  MOBILE_MONEY_PROVIDERS,
  defaultDetailsForKind,
  missingDestinationFields,
  type DestinationFormValue,
} from './destinationKind'

const { t } = useI18n()
const uid = `destination-${useId()}`

const props = withDefaults(defineProps<{
  modelValue: DestinationFormValue
  disabled?: boolean
  /** The payee's name, prefilled where the kind asks for the account holder. */
  defaultPayeeName?: string
}>(), {
  disabled: false,
  defaultPayeeName: '',
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: DestinationFormValue): void
  (e: 'update:valid', value: boolean): void
}>()

const fields = computed(() => DESTINATION_FIELDS[props.modelValue.destinationKind] ?? [])
const phoneValid = reactive<Record<string, boolean>>({})

const valid = computed(
  () =>
    missingDestinationFields(props.modelValue).length === 0 &&
    fields.value.every((f) => f.input !== 'phone' || phoneValid[f.key] !== false),
)
watch(valid, (v) => emit('update:valid', v), { immediate: true })

function detail(key: string): string {
  const v = props.modelValue.details[key]
  return typeof v === 'string' ? v : ''
}

function onKindChange(kind: DestinationKind): void {
  for (const key of Object.keys(phoneValid)) delete phoneValid[key]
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
