<template>
  <div>
    <label class="block text-xs font-medium text-gray-700">{{ label }}</label>
    <input
      :value="modelValue ?? ''"
      type="number"
      :min="min"
      :max="max"
      :placeholder="placeholder"
      @input="onInput"
      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
    />
    <p v-if="placeholder" class="mt-1 text-xs text-gray-400 italic">
      {{ t('leasePaymentTerms.inheritedLabel', { value: placeholder }) }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
defineProps<{
  label: string
  modelValue: number | null
  placeholder?: string
  min?: number
  max?: number
}>()
const emit = defineEmits<{ (e: 'update:modelValue', value: number | null): void }>()
const { t } = useI18n()

function onInput(ev: Event) {
  const v = (ev.target as HTMLInputElement).value
  emit('update:modelValue', v === '' ? null : Number(v))
}
</script>
