<template>
  <div>
    <SegmentedControl
      :model-value="selected"
      :options="options"
      :aria-label="ariaLabel"
      :disabled="disabled"
      @update:model-value="onSelect"
    />
    <div v-if="selected === 'custom'" class="mt-2 flex items-center gap-2">
      <input
        :value="modelValue"
        type="number"
        :min="0"
        :max="max"
        step="1"
        class="w-20 rounded-lg border border-gray-300 px-2 py-1.5 text-sm shadow-sm focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
        :aria-label="customLabel"
        :disabled="disabled"
        :data-testid="testid"
        @input="onCustom"
      />
      <span class="text-[11px] text-gray-500">{{ customHint }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
/** Months picker: 1 / 2 / 3 presets plus a Custom number (0..max, 0 = waived). */
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import SegmentedControl, { type SegmentOption } from './SegmentedControl.vue'

const props = withDefaults(
  defineProps<{
    modelValue: number
    max?: number
    ariaLabel?: string
    customLabel?: string
    customHint?: string
    testid?: string
    disabled?: boolean
  }>(),
  { max: 12, ariaLabel: undefined, customLabel: undefined, customHint: '', testid: undefined, disabled: false },
)
const emit = defineEmits<{ (e: 'update:modelValue', value: number): void }>()
const { t } = useI18n()

const PRESETS = [1, 2, 3]
/** The user chose Custom explicitly (a preset value can then be typed without leaving the input). */
const forcedCustom = ref(false)

const selected = computed<number | 'custom'>(() =>
  forcedCustom.value || !PRESETS.includes(props.modelValue) ? 'custom' : props.modelValue,
)
const options = computed<SegmentOption<number | 'custom'>[]>(() => [
  ...PRESETS.map((n) => ({ value: n, label: t('leases.createForm.months', { n }) })),
  { value: 'custom', label: t('leases.createForm.custom') },
])

function onSelect(value: number | 'custom') {
  if (value === 'custom') {
    forcedCustom.value = true
    return
  }
  forcedCustom.value = false
  emit('update:modelValue', value)
}

function onCustom(event: Event) {
  const raw = (event.target as HTMLInputElement).value
  const n = raw === '' ? 0 : Math.round(Number(raw))
  emit('update:modelValue', Math.min(props.max, Math.max(0, Number.isFinite(n) ? n : 0)))
}
</script>
