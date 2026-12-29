<script setup lang="ts">
/** DsIconButton: icon-only button. `label` is REQUIRED (it becomes aria-label and the tooltip). */
import { computed } from 'vue'
import type { DsSize } from './types'

const props = withDefaults(
  defineProps<{
    label: string
    size?: DsSize
    variant?: 'ghost' | 'secondary'
    disabled?: boolean
    type?: 'button' | 'submit'
  }>(),
  { size: 'md', variant: 'ghost', disabled: false, type: 'button' },
)
defineEmits<{ (e: 'click', ev: MouseEvent): void }>()

const classes = computed(() => [
  'inline-flex flex-none items-center justify-center rounded-lg border transition-colors',
  'focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500/40 disabled:cursor-not-allowed disabled:opacity-50',
  props.variant === 'ghost'
    ? 'border-transparent bg-transparent text-secondary-500 hover:bg-secondary-100 hover:text-secondary-800'
    : 'border-line bg-white text-secondary-600 hover:bg-secondary-50',
  props.size === 'md' ? 'h-control w-control' : 'h-control-sm w-control-sm',
])
</script>

<template>
  <button :type="type" :class="classes" :aria-label="label" :title="label" :disabled="disabled" @click="$emit('click', $event)">
    <span class="inline-flex h-5 w-5 items-center justify-center" aria-hidden="true"><slot /></span>
  </button>
</template>
