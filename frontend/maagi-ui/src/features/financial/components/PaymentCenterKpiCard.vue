<template>
  <component
    :is="readOnly ? 'div' : 'button'"
    :type="readOnly ? undefined : 'button'"
    class="group relative overflow-hidden rounded-xl border p-4 text-left shadow-sm"
    :class="[style.tint, active ? style.activeRing : '', readOnly ? '' : 'transition duration-150 hover:-translate-y-0.5 hover:shadow-md focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500']"
    :aria-pressed="readOnly ? undefined : active"
  >
    <div class="flex items-center gap-2.5">
      <span class="flex h-8 w-8 flex-none items-center justify-center rounded-lg transition group-hover:scale-105" :class="style.iconBg">
        <component :is="icon" class="h-[18px] w-[18px]" aria-hidden="true" />
      </span>
      <p class="text-xs font-medium uppercase leading-tight tracking-wide text-gray-500">{{ label }}</p>
    </div>
    <p class="mt-2.5 truncate text-xl font-semibold tabular-nums 2xl:text-2xl" :class="style.value" :title="value">{{ value }}</p>
    <p class="mt-2 text-xs text-gray-500">{{ sub }}</p>
  </component>
</template>

<script setup lang="ts">
import { computed, type Component } from 'vue'

/**
 * The Payment Center's figure card (Funds, Payables): a tinted card with its icon beside the label,
 * the figure, and a line below. Clicking it filters the list under it; `active` marks the filter.
 */
export type KpiTone = 'green' | 'blue' | 'amber' | 'red' | 'indigo' | 'violet'

const props = withDefaults(defineProps<{
  label: string
  value: string
  sub?: string
  icon: Component
  tone: KpiTone
  active?: boolean
  /** Colour the figure in the tone (green, amber, red read as a state); others stay neutral. */
  toneValue?: boolean
  /** A figure to read, not a filter: rendered without button behaviour. */
  readOnly?: boolean
}>(), { sub: '', active: false, toneValue: false, readOnly: false })

const TONES: Record<KpiTone, { tint: string; iconBg: string; value: string; activeRing: string }> = {
  green: { tint: 'border-green-200 bg-green-50', iconBg: 'bg-white text-green-600 ring-1 ring-green-200', value: 'text-green-700', activeRing: 'border-green-500 ring-2 ring-green-500/30' },
  blue: { tint: 'border-blue-200 bg-blue-50', iconBg: 'bg-white text-blue-600 ring-1 ring-blue-200', value: 'text-blue-700', activeRing: 'border-blue-500 ring-2 ring-blue-500/30' },
  amber: { tint: 'border-amber-200 bg-amber-50', iconBg: 'bg-white text-amber-600 ring-1 ring-amber-200', value: 'text-amber-700', activeRing: 'border-amber-500 ring-2 ring-amber-500/30' },
  red: { tint: 'border-red-200 bg-red-50', iconBg: 'bg-white text-red-600 ring-1 ring-red-200', value: 'text-red-600', activeRing: 'border-red-500 ring-2 ring-red-500/30' },
  indigo: { tint: 'border-indigo-200 bg-indigo-50', iconBg: 'bg-white text-indigo-600 ring-1 ring-indigo-200', value: 'text-indigo-700', activeRing: 'border-indigo-500 ring-2 ring-indigo-500/30' },
  violet: { tint: 'border-violet-200 bg-violet-50', iconBg: 'bg-white text-violet-600 ring-1 ring-violet-200', value: 'text-violet-700', activeRing: 'border-violet-500 ring-2 ring-violet-500/30' },
}

const style = computed(() => {
  const tone = TONES[props.tone]
  return { ...tone, value: props.toneValue ? tone.value : 'text-gray-900' }
})
</script>
