<template>
  <div>
    <fieldset>
      <legend class="block text-sm font-medium text-gray-700 mb-2">
        {{ t('expenses.bearer.label') }}
        <span class="text-red-500 ml-0.5" aria-hidden="true">*</span>
      </legend>
      <div class="flex flex-wrap gap-2" role="group" :aria-label="t('expenses.bearer.label')">
        <button
          v-for="b in bearers"
          :key="b.value"
          type="button"
          :aria-pressed="modelValue === b.value"
          :class="[
            'px-3 py-1.5 rounded-full text-sm font-medium border transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500',
            modelValue === b.value
              ? 'bg-primary-600 text-white border-primary-600'
              : 'bg-white text-gray-700 border-gray-300 hover:border-primary-400 hover:text-primary-700',
          ]"
          @click="select(b.value)"
        >
          {{ t(`expenses.bearer.${b.value}`) }}
        </button>
      </div>
    </fieldset>

    <!-- Dynamic slot for dependent autocomplete (owner, renter, lease, etc.) -->
    <div v-if="modelValue" class="mt-4">
      <slot :bearer="modelValue" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { ExpenseBearerType } from '../types/expense'

defineProps<{
  modelValue: ExpenseBearerType | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: ExpenseBearerType): void
}>()

const { t } = useI18n()

const bearers: { value: ExpenseBearerType }[] = [
  { value: 'owner' },
  { value: 'renter' },
  { value: 'agency' },
  { value: 'passthrough' },
]

function select(v: ExpenseBearerType) {
  emit('update:modelValue', v)
}
</script>
