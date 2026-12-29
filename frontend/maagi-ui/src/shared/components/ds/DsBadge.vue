<script setup lang="ts">
/**
 * DsBadge (alias DsPill): soft status pill. Status tones: neutral, info, success, warning, danger.
 * Categorical tints (for categories, never for status): blue, violet, teal, amber, rose, emerald, orange, slate.
 * Colour is never the only signal: always render a text label.
 */
import { computed } from 'vue'
import type { DsBadgeTone } from './types'

const props = withDefaults(
  defineProps<{ tone?: DsBadgeTone; size?: 'sm' | 'md'; dot?: boolean }>(),
  { tone: 'neutral', size: 'md', dot: false },
)

// Full class names are listed so Tailwind's scanner keeps them.
const TONES: Record<DsBadgeTone, string> = {
  neutral: 'bg-secondary-100 text-secondary-700',
  info: 'bg-info-50 text-info-700',
  success: 'bg-success-50 text-success-700',
  warning: 'bg-warning-50 text-warning-700',
  danger: 'bg-danger-50 text-danger-700',
  blue: 'bg-tint-blue-bg text-tint-blue-fg',
  violet: 'bg-tint-violet-bg text-tint-violet-fg',
  teal: 'bg-tint-teal-bg text-tint-teal-fg',
  amber: 'bg-tint-amber-bg text-tint-amber-fg',
  rose: 'bg-tint-rose-bg text-tint-rose-fg',
  emerald: 'bg-tint-emerald-bg text-tint-emerald-fg',
  orange: 'bg-tint-orange-bg text-tint-orange-fg',
  slate: 'bg-tint-slate-bg text-tint-slate-fg',
}
const classes = computed(() => [
  'inline-flex items-center gap-1.5 whitespace-nowrap rounded-full font-medium',
  props.size === 'md' ? 'px-2.5 py-0.5 text-caption' : 'px-2 py-px text-[11px] leading-4',
  TONES[props.tone],
])
</script>

<template>
  <span :class="classes" :data-tone="tone">
    <span v-if="dot" class="h-1.5 w-1.5 flex-none rounded-full bg-current" aria-hidden="true" />
    <slot />
  </span>
</template>
