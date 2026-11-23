<template>
  <div
    class="relative flex h-9 cursor-pointer items-center gap-2 rounded-md border border-slate-300 bg-white px-2.5 shadow-sm focus-within:border-blue-500 focus-within:ring-1 focus-within:ring-blue-500"
    @click="open"
  >
    <FormIcon name="calendar" size="h-4 w-4" class="text-slate-500" />
    <span class="text-[13px] font-medium text-slate-900" :class="!modelValue && 'text-slate-400'">
      {{ modelValue ? formatted : placeholder }}
    </span>
    <input
      :id="id"
      ref="inputEl"
      :value="modelValue"
      type="date"
      :min="min"
      :aria-label="ariaLabel"
      :data-testid="testid"
      class="absolute inset-0 h-full w-full cursor-pointer opacity-0"
      @input="emit('update:modelValue', ($event.target as HTMLInputElement).value)"
    />
  </div>
</template>

<script setup lang="ts">
/** Native date picker shown as a formatted date ("Jan 1, 2027") with a calendar icon. */
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import FormIcon from './FormIcon.vue'

const props = withDefaults(
  defineProps<{
    modelValue: string
    id?: string
    min?: string
    ariaLabel?: string
    testid?: string
    placeholder?: string
  }>(),
  { id: undefined, min: undefined, ariaLabel: undefined, testid: undefined, placeholder: '' },
)
const emit = defineEmits<{ (e: 'update:modelValue', value: string): void }>()
const { locale } = useI18n()
const inputEl = ref<HTMLInputElement | null>(null)

const formatted = computed(() =>
  props.modelValue ? formatCalendarDate(`${props.modelValue}T00:00:00Z`, { locale: String(locale.value) }) : '',
)

function open() {
  try {
    inputEl.value?.showPicker?.()
  } catch {
    inputEl.value?.focus()
  }
}
</script>
