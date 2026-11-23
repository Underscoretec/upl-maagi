<template>
  <div
    role="group"
    :aria-label="ariaLabel"
    class="inline-flex h-9 max-w-full items-stretch gap-0.5 rounded-md bg-slate-100 p-0.5"
  >
    <button
      v-for="opt in options"
      :key="String(opt.value)"
      type="button"
      :aria-pressed="opt.value === modelValue"
      :disabled="disabled || opt.disabled"
      :title="opt.title"
      class="whitespace-nowrap rounded px-2.5 text-[12px] font-semibold transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500 disabled:cursor-not-allowed disabled:opacity-50"
      :class="
        opt.value === modelValue
          ? 'bg-blue-100 text-blue-700'
          : 'text-slate-600 hover:text-slate-900'
      "
      @click="select(opt.value)"
    >
      {{ opt.label }}
    </button>
  </div>
</template>

<script setup lang="ts" generic="T extends string | number">
export interface SegmentOption<V> {
  value: V
  label: string
  disabled?: boolean
  title?: string
}

const props = defineProps<{
  modelValue: T
  options: SegmentOption<T>[]
  ariaLabel?: string
  disabled?: boolean
}>()

const emit = defineEmits<{ (e: 'update:modelValue', value: T): void }>()

function select(value: T) {
  if (props.disabled || value === props.modelValue) return
  emit('update:modelValue', value)
}
</script>
