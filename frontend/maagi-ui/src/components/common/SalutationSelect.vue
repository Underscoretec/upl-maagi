<template>
  <select
    :value="modelValue ?? ''"
    @change="onChange"
  >
    <option value="">{{ t('salutation.none') }}</option>
    <option v-for="code in codes" :key="code" :value="code">
      {{ t(`salutation.options.${code}`) }}
    </option>
  </select>
</template>

<script setup lang="ts">
/**
 * Title (civilité) select for a person's name: Mr, Mrs, Miss, Dr, Me, Prof.
 * Renders only the select (the form supplies the "Title" label and styling
 * classes, which fall through to it). v-model is the code, '' when none.
 *
 * Only titles the current language can print are offered (those with a
 * salutation.short.* form): Me (Maître) has no English form, so it is offered
 * in French only, and kept in English when the record already has it.
 */
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { SALUTATION_CODES } from '@/utils/salutation'

const props = defineProps<{ modelValue?: string | null }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: string): void }>()

const { t, te } = useI18n()

const codes = computed(() =>
  SALUTATION_CODES.filter((code) => te(`salutation.short.${code}`) || code === props.modelValue),
)

function onChange(event: Event) {
  emit('update:modelValue', (event.target as HTMLSelectElement).value)
}
</script>
