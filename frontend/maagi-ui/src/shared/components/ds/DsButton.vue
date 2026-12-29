<script setup lang="ts">
/**
 * DsButton: the one button. Variants primary / secondary / ghost / danger, sizes md (44 px) and sm (36 px).
 * Slots: default (label), icon (leading icon), trailing. `loading` disables the button and sets aria-busy.
 */
import { computed } from 'vue'
import type { DsButtonVariant, DsSize } from './types'

const props = withDefaults(
  defineProps<{
    variant?: DsButtonVariant
    size?: DsSize
    type?: 'button' | 'submit' | 'reset'
    loading?: boolean
    disabled?: boolean
    block?: boolean
  }>(),
  { variant: 'primary', size: 'md', type: 'button', loading: false, disabled: false, block: false },
)

const emit = defineEmits<{ (e: 'click', ev: MouseEvent): void }>()

const VARIANTS: Record<DsButtonVariant, string> = {
  primary: 'bg-primary-600 text-white border-transparent hover:bg-primary-700 focus-visible:ring-primary-500/50',
  secondary: 'bg-white text-secondary-700 border-line hover:bg-secondary-50 focus-visible:ring-primary-500/40',
  ghost: 'bg-transparent text-secondary-700 border-transparent hover:bg-secondary-100 focus-visible:ring-primary-500/40',
  danger: 'bg-danger-600 text-white border-transparent hover:bg-danger-700 focus-visible:ring-danger-500/50',
}
const SIZES: Record<DsSize, string> = {
  md: 'h-control px-4 text-sm gap-2',
  sm: 'h-control-sm px-3 text-small gap-1.5',
}

const classes = computed(() => [
  'inline-flex items-center justify-center whitespace-nowrap rounded-lg border font-medium transition-colors',
  'focus:outline-none focus-visible:ring-2 disabled:cursor-not-allowed disabled:opacity-50',
  VARIANTS[props.variant],
  SIZES[props.size],
  props.block ? 'w-full' : '',
])

function onClick(ev: MouseEvent) {
  if (props.disabled || props.loading) {
    ev.preventDefault()
    return
  }
  emit('click', ev)
}
</script>

<template>
  <button
    :type="type"
    :class="classes"
    :disabled="disabled || loading"
    :aria-busy="loading || undefined"
    @click="onClick"
  >
    <svg
      v-if="loading"
      class="h-4 w-4 animate-spin"
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
      data-testid="ds-button-spinner"
    >
      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
    </svg>
    <span v-else-if="$slots.icon" class="inline-flex h-4 w-4 flex-none items-center justify-center" aria-hidden="true">
      <slot name="icon" />
    </span>
    <slot />
    <span v-if="$slots.trailing" class="inline-flex h-4 w-4 flex-none items-center justify-center" aria-hidden="true">
      <slot name="trailing" />
    </span>
  </button>
</template>
