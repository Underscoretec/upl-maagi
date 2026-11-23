<template>
  <div>
    <div class="flex items-center justify-between gap-2">
      <label :for="fieldId" class="block text-sm font-medium text-gray-700"><slot name="label">{{ label }}</slot></label>
      <div class="flex items-center gap-2">
        <span
          v-if="model.trim() !== ''"
          class="inline-flex items-center gap-1 text-xs font-medium"
          :class="isValid ? 'text-emerald-600' : 'text-red-600'"
          data-testid="json-validity"
        >
          <span class="h-1.5 w-1.5 rounded-full" :class="isValid ? 'bg-emerald-500' : 'bg-red-500'"></span>
          {{ isValid ? t('admin.config.jsonValid') : t('admin.config.jsonInvalid') }}
        </span>
        <button
          type="button"
          data-testid="json-format"
          class="rounded border border-gray-300 bg-white px-2 py-0.5 text-xs font-medium text-gray-600 hover:bg-gray-50 disabled:opacity-40"
          :disabled="!isValid"
          @click="format"
        >{{ t('admin.config.formatJson') }}</button>
      </div>
    </div>
    <div class="relative mt-1">
      <textarea
        :id="fieldId"
        :value="model"
        :rows="rows"
        spellcheck="false"
        data-testid="json-textarea"
        class="block w-full rounded-md border font-mono text-xs leading-relaxed shadow-sm focus:ring-primary-500"
        :class="model.trim() !== '' && !isValid
          ? 'border-red-300 focus:border-red-400 bg-red-50/30'
          : 'border-gray-300 focus:border-primary-500'"
        @input="onInput"
      ></textarea>
    </div>
    <p v-if="hint" class="mt-1 text-xs text-gray-400">{{ hint }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(defineProps<{
  modelValue: string
  label?: string
  hint?: string
  rows?: number
  fieldId?: string
}>(), {
  label: '',
  hint: '',
  rows: 14,
  fieldId: 'json-field',
})

const emit = defineEmits<{
  (e: 'update:modelValue', v: string): void
  (e: 'validity', valid: boolean): void
}>()

const { t } = useI18n()

const model = computed(() => props.modelValue)

const isValid = computed(() => {
  const v = props.modelValue.trim()
  if (v === '') return false
  try {
    JSON.parse(v)
    return true
  } catch {
    return false
  }
})

watch(isValid, v => emit('validity', v), { immediate: true })

function onInput(e: Event) {
  emit('update:modelValue', (e.target as HTMLTextAreaElement).value)
}

function format() {
  try {
    emit('update:modelValue', JSON.stringify(JSON.parse(props.modelValue), null, 2))
  } catch {
    /* button is disabled when invalid; no-op defensively */
  }
}
</script>
