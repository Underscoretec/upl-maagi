<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { useVModel } from '@vueuse/core'
import { cn } from '@/lib/utils'

interface Props {
  defaultValue?: string | number
  modelValue?: string | number
  class?: HTMLAttributes['class']
  placeholder?: string
  type?: string
  id?: string
  name?: string
  required?: boolean
  disabled?: boolean
  readonly?: boolean
  min?: string | number
  max?: string | number
  step?: string | number
  pattern?: string
  autocomplete?: string
}

const props = withDefaults(defineProps<Props>(), {
  type: 'text',
  class: '',
})

const emits = defineEmits<{
  (e: 'update:modelValue', payload: string | number): void
  (e: 'blur', event: FocusEvent): void
  (e: 'focus', event: FocusEvent): void
}>()

const modelValue = useVModel(props, 'modelValue', emits, {
  passive: true,
  defaultValue: props.defaultValue,
})
</script>

<template>
  <input
    :id="id"
    :name="name"
    :type="type"
    :required="required"
    :disabled="disabled"
    :readonly="readonly"
    :min="min"
    :max="max"
    :step="step"
    :pattern="pattern"
    :autocomplete="autocomplete"
    :placeholder="placeholder"
    v-model="modelValue"
    data-slot="input"
    :class="
      cn(
        'flex w-full h-11 rounded-2xl border border-zinc-300 bg-white px-4 py-3 text-sm font-sans',
        'placeholder:text-zinc-500',
        'transition-all duration-200',
        'file:border-0 file:bg-transparent file:text-sm file:font-medium',
        'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 focus-visible:border-primary-500',
        'hover:border-zinc-400',
        'disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50 disabled:bg-zinc-50',
        'aria-invalid:border-red-500 aria-invalid:focus-visible:ring-red-500/20',
        'text-zinc-900',
        props.class,
      )
    "
    @blur="(e) => emits('blur', e)"
    @focus="(e) => emits('focus', e)"
  />
</template>
