<template>
  <div>
    <label :for="id" class="label">{{ label }}</label>
    <input
      :id="id"
      :value="modelValue"
      type="text"
      class="input"
      :class="{ 'border-red-500': invalid }"
      :placeholder="placeholder"
      :disabled="disabled"
      :aria-invalid="invalid"
      :aria-describedby="invalid ? `${id}-error` : hint ? `${id}-hint` : undefined"
      :data-testid="testid"
      autocomplete="off"
      @input="onInput"
      @blur="onBlur"
    />
    <p v-if="invalid" :id="`${id}-error`" class="text-xs text-red-600 mt-1" role="alert">
      {{ $t('errors.api.invalid_tax_number') }}
    </p>
    <p v-else-if="hint" :id="`${id}-hint`" class="text-xs text-gray-500 mt-1">{{ hint }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { normalizeTaxNumber, useTaxNumberField } from '@/composables/useTaxNumberField'

const props = withDefaults(
  defineProps<{
    modelValue: string
    id?: string
    testid?: string
    placeholder?: string
    disabled?: boolean
  }>(),
  { id: 'taxNumber', testid: undefined, placeholder: '', disabled: false },
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'validity', valid: boolean): void
}>()

const { label, hint, isValid } = useTaxNumberField()

const invalid = computed(() => !isValid(props.modelValue))

function onInput(e: Event) {
  const v = (e.target as HTMLInputElement).value
  emit('update:modelValue', v)
  emit('validity', isValid(v))
}

function onBlur() {
  const normalized = normalizeTaxNumber(props.modelValue)
  if (normalized !== props.modelValue) emit('update:modelValue', normalized)
}
</script>
