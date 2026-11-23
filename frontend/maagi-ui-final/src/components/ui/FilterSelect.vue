<script setup lang="ts">
/**
 * Customized dropdown for filter panels. Styled to match the filter sheet (no inline chips).
 */
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { ChevronDown } from 'lucide-vue-next'

export interface FilterSelectOption {
  value: string
  label: string
}

const props = withDefaults(
  defineProps<{
    modelValue: string
    options: FilterSelectOption[]
    label?: string
    placeholder?: string
    allValue?: string
    disabled?: boolean
  }>(),
  { placeholder: 'Select...', allValue: 'all', disabled: false }
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const isOpen = ref(false)
const triggerRef = ref<HTMLElement | null>(null)
const dropdownRef = ref<HTMLElement | null>(null)

const displayLabel = computed(() => {
  const opt = props.options.find((o) => o.value === props.modelValue)
  return opt?.label ?? props.placeholder
})

const handleSelect = (value: string) => {
  emit('update:modelValue', value)
  isOpen.value = false
}

const handleClickOutside = (e: MouseEvent) => {
  if (
    triggerRef.value?.contains(e.target as Node) ||
    dropdownRef.value?.contains(e.target as Node)
  ) {
    return
  }
  isOpen.value = false
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})
onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<template>
  <div class="space-y-2">
    <label v-if="label" class="block text-sm font-medium text-[#0F172A]">
      {{ label }}
    </label>
    <div class="relative">
      <button
        ref="triggerRef"
        type="button"
        :disabled="disabled"
        class="flex w-full items-center justify-between gap-2 rounded-lg border border-[#E2E8F0] bg-white px-3 py-2.5 text-left text-sm text-[#0F172A] placeholder:text-[#94A3B8] transition-colors hover:border-[#94A3B8] focus:border-primary focus:outline-none focus:ring-1 focus:ring-primary/20 disabled:cursor-not-allowed disabled:opacity-60"
        @click="isOpen = !isOpen"
      >
        <span class="truncate">{{ displayLabel }}</span>
        <ChevronDown
          :class="['h-4 w-4 shrink-0 text-[#64748B] transition-transform', isOpen && 'rotate-180']"
        />
      </button>
      <div
        v-if="isOpen"
        ref="dropdownRef"
        class="absolute top-full left-0 right-0 z-20 mt-1 max-h-56 overflow-auto rounded-lg border border-[#E2E8F0] bg-white shadow-lg"
      >
        <button
          v-for="opt in options"
          :key="opt.value"
          type="button"
          :class="[
            'flex w-full items-center gap-2 px-3 py-2.5 text-left text-sm transition-colors',
            modelValue === opt.value
              ? 'bg-[#F0F5F4] text-[#1D4ED8] font-medium'
              : 'text-[#0F172A] hover:bg-[#F8FAFC]',
          ]"
          @click="handleSelect(opt.value)"
        >
          {{ opt.label }}
        </button>
      </div>
    </div>
  </div>
</template>
