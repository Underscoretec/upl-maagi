<template>
  <div>
    <label class="block text-xs font-medium text-gray-700">{{ label }}</label>
    <select
      :value="modelValue"
      @change="emit('update:modelValue', ($event.target as HTMLSelectElement).value)"
      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
    >
      <slot />
    </select>
    <p v-if="placeholder" class="mt-1 text-xs text-gray-400 italic">
      {{ t('leasePaymentTerms.inheritedLabel', { value: placeholder }) }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
defineProps<{ label: string; modelValue: string; placeholder?: string }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: string): void }>()
const { t } = useI18n()
</script>
