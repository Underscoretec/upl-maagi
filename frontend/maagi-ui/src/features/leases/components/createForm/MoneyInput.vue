<template>
  <div :class="inputWrap">
    <input
      :id="id"
      :value="display"
      type="text"
      inputmode="decimal"
      :placeholder="placeholder"
      :disabled="disabled"
      :class="[bareInput, alignRight ? 'text-right' : '']"
      :aria-label="ariaLabel"
      :data-testid="testid"
      @focus="focused = true"
      @blur="focused = false"
      @input="onInput"
    />
    <span v-if="suffix" class="whitespace-nowrap text-[12px] font-medium text-slate-500">
      {{ suffix }}
    </span>
  </div>
</template>

<script setup lang="ts">
/** Numeric input shown grouped the way the UI language writes numbers (120,000 / 120 000) when not
 *  being edited; emits a plain number. */
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { bareInput, inputWrap } from './formStyles'

const props = withDefaults(
  defineProps<{
    modelValue: number | null
    id?: string
    min?: number
    max?: number
    step?: number
    suffix?: string
    placeholder?: string
    ariaLabel?: string
    testid?: string
    disabled?: boolean
    alignRight?: boolean
  }>(),
  {
    id: undefined,
    min: 0,
    max: undefined,
    step: 1,
    suffix: '',
    placeholder: '',
    ariaLabel: undefined,
    testid: undefined,
    disabled: false,
    alignRight: false,
  },
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: number): void
  (e: 'edit'): void
}>()

const { locale } = useI18n()
const focused = ref(false)
const isFr = computed(() => String(locale.value).startsWith('fr'))

const display = computed(() => {
  const v = props.modelValue
  if (v === null || v === undefined || (v === 0 && props.placeholder)) return ''
  if (focused.value) return String(v)
  return new Intl.NumberFormat(isFr.value ? 'fr-FR' : 'en-US', { maximumFractionDigits: 2 }).format(v)
})

function parse(raw: string): number {
  const cleaned = isFr.value
    ? raw.replace(/[\s  ]/g, '').replace(',', '.')
    : raw.replace(/[,\s]/g, '')
  const n = Number(cleaned)
  if (!Number.isFinite(n)) return 0
  const lo = props.min ?? -Infinity
  const hi = props.max ?? Infinity
  return Math.min(hi, Math.max(lo, n))
}

function onInput(event: Event) {
  const raw = (event.target as HTMLInputElement).value
  emit('update:modelValue', raw.trim() === '' ? 0 : parse(raw))
  emit('edit')
}
</script>
