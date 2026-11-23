<script setup lang="ts">
/**
 * Segmented control chips for filter panels.
 * Use brand colors: blue for active/success, slate for inactive, red for suspended.
 */
import { computed } from 'vue'

export interface ChipOption {
  value: string
  label: string
  /** Dot color: blue | slate | red | neutral. Default from value if not set. */
  dot?: 'blue' | 'slate' | 'red' | 'neutral'
}

const props = withDefaults(
  defineProps<{
    modelValue: string
    options: ChipOption[]
    label?: string
    /** 'all' means "All" is the first option and clears this filter when selected */
    allValue?: string
    size?: 'sm' | 'md'
  }>(),
  { allValue: 'all', size: 'md' }
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const dotClass = (opt: ChipOption) => {
  if (opt.dot) {
    const map: Record<string, string> = {
      blue: 'bg-primary-500',
      slate: 'bg-slate-400',
      red: 'bg-red-500',
      neutral: 'bg-[#94A3B8]',
    }
    return map[opt.dot] ?? 'bg-[#94A3B8]'
  }
  // Infer from value for common status/type
  const v = opt.value.toLowerCase()
  if (v === 'active' || v === 'available' || v === 'individual') return 'bg-primary-500'
  if (v === 'inactive' || v === 'company') return 'bg-slate-400'
  if (v === 'suspended' || v === 'sold' || v === 'maintenance') return 'bg-red-500'
  return 'bg-[#94A3B8]'
}

const select = (value: string) => {
  emit('update:modelValue', value)
}
</script>

<template>
  <div class="space-y-2">
    <label v-if="label" class="block text-sm font-medium text-foreground">
      {{ label }}
    </label>
    <div class="flex flex-wrap gap-2" role="group" :aria-label="label">
      <button
        v-for="opt in options"
        :key="opt.value"
        type="button"
        :aria-pressed="modelValue === opt.value"
        :class="[
          'inline-flex items-center gap-1.5 rounded-lg border px-3 font-medium transition-colors',
          size === 'sm' ? 'py-1.5 text-xs' : 'py-2 text-sm',
          modelValue === opt.value
            ? 'border-primary bg-[#F0F5F4] text-[#1D4ED8]'
            : 'border-[#E2E8F0] bg-white text-[#64748B] hover:border-[#94A3B8] hover:bg-[#F8FAFC]',
        ]"
        @click="select(opt.value)"
      >
        <span
          v-if="opt.value !== allValue"
          :class="[dotClass(opt), 'h-1.5 w-1.5 shrink-0 rounded-full']"
          aria-hidden="true"
        />
        {{ opt.label }}
      </button>
    </div>
  </div>
</template>
