<template>
  <div class="space-y-4">
    <component
      :is="block.groupKey ? 'fieldset' : 'div'"
      v-for="block in blocks"
      :key="block.id"
      :class="block.groupKey ? 'rounded-lg border border-gray-200 px-4 pb-4 pt-2' : ''"
    >
      <legend v-if="block.groupKey" class="px-1 text-sm font-semibold text-gray-800">{{ t(block.groupKey) }}</legend>
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div
          v-for="field in block.fields"
          :key="field.key"
          :class="field.input === 'checkbox' || field.hintKey ? 'sm:col-span-2' : ''"
          :data-testid="`country-field-${field.key}`"
        >
          <label v-if="field.input === 'checkbox'" class="inline-flex items-center gap-2 text-sm text-gray-700">
            <input
              :id="inputId(field.key)"
              type="checkbox"
              class="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
              :checked="modelValue[field.key] === true"
              :disabled="disabled"
              @change="set(field.key, ($event.target as HTMLInputElement).checked)"
            />
            {{ label(field) }}
          </label>
          <template v-else>
            <label :for="inputId(field.key)" class="mb-1 block text-sm font-medium text-gray-700">
              {{ label(field) }}<span v-if="field.required" class="text-red-500"> *</span>
            </label>
            <select
              v-if="field.input === 'select'"
              :id="inputId(field.key)"
              class="w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-blue-500 focus:ring-blue-500"
              :class="errors[field.key] ? 'border-red-400' : ''"
              :value="text(field.key)"
              :disabled="disabled"
              :aria-invalid="!!errors[field.key]"
              @change="set(field.key, ($event.target as HTMLSelectElement).value)"
            >
              <option value="">{{ t('country_forms.choose') }}</option>
              <option v-for="o in field.options ?? []" :key="o.value" :value="o.value">
                {{ o.labelKey ? t(o.labelKey) : o.value }}
              </option>
            </select>
            <input
              v-else
              :id="inputId(field.key)"
              :type="inputType(field)"
              :inputmode="field.input === 'number' ? 'decimal' : undefined"
              class="w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-blue-500 focus:ring-blue-500"
              :class="errors[field.key] ? 'border-red-400' : ''"
              :value="text(field.key)"
              :disabled="disabled"
              :aria-invalid="!!errors[field.key]"
              :aria-describedby="field.hintKey ? `${inputId(field.key)}-hint` : undefined"
              @input="set(field.key, ($event.target as HTMLInputElement).value)"
            />
            <p v-if="errors[field.key]" class="mt-1 text-xs text-red-600">{{ t(`country_forms.errors.${errors[field.key]}`) }}</p>
            <p v-else-if="field.hintKey" :id="`${inputId(field.key)}-hint`" class="mt-1 text-xs text-gray-500">{{ t(field.hintKey) }}</p>
          </template>
        </div>
      </div>
    </component>
  </div>
</template>

<script setup lang="ts">
/**
 * Renders a country form (country-pack ui_schema): fields grouped by
 * group_key, hidden while their applies_when doesn't match, labels and hints
 * through i18n. The parent owns the values and the error codes
 * (utils/countryForm.ts validates; the server has the final say).
 */
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { UISchema, UISchemaField } from '@/services/customizationsApi'
import { visibleFields, type CountryFormErrors, type CountryFormValues } from '@/utils/countryForm'

const props = withDefaults(defineProps<{
  schema: UISchema | null
  modelValue: CountryFormValues
  errors?: CountryFormErrors
  idPrefix?: string
  disabled?: boolean
}>(), {
  errors: () => ({}),
  idPrefix: 'country-form',
  disabled: false,
})

const emit = defineEmits<{ 'update:modelValue': [value: CountryFormValues] }>()
const { t, te } = useI18n()

/** Consecutive visible fields sharing a group_key render as one fieldset. */
const blocks = computed(() => {
  const out: Array<{ id: string; groupKey?: string; fields: UISchemaField[] }> = []
  for (const field of visibleFields(props.schema, props.modelValue)) {
    const last = out[out.length - 1]
    if (last && last.groupKey === field.groupKey) {
      last.fields.push(field)
    } else {
      out.push({ id: `${field.groupKey ?? 'plain'}-${field.key}`, groupKey: field.groupKey, fields: [field] })
    }
  }
  return out
})

function inputId(key: string) {
  return `${props.idPrefix}-${key}`
}

function label(field: UISchemaField) {
  if (field.labelKey && te(field.labelKey)) return t(field.labelKey)
  return field.key.replace(/_/g, ' ').replace(/^./, (c) => c.toUpperCase())
}

function inputType(field: UISchemaField) {
  switch (field.input) {
    case 'date':
      return 'date'
    case 'email':
      return 'email'
    case 'phone':
      return 'tel'
    default:
      return 'text'
  }
}

function text(key: string) {
  const v = props.modelValue[key]
  return v === undefined || v === null ? '' : String(v)
}

function set(key: string, value: unknown) {
  emit('update:modelValue', { ...props.modelValue, [key]: value })
}
</script>
