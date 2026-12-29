<script setup lang="ts">
/**
 * DsProgressBar: a segmented bar. Each segment has a value, a tone and a label; widths are shares of `total`
 * (default: the sum of the values). The bar is an image with `label` as its accessible name; put the legend
 * (usually clickable filters) next to it. Tones: success, warning, neutral, danger, info.
 */
import { computed } from 'vue'

export interface DsProgressSegment {
  value: number
  tone: 'success' | 'warning' | 'neutral' | 'danger' | 'info'
  label: string
}

const props = defineProps<{ segments: DsProgressSegment[]; total?: number; label: string }>()

const TONES: Record<DsProgressSegment['tone'], string> = {
  success: 'bg-success-600',
  warning: 'bg-warning-500',
  neutral: 'bg-line-strong',
  danger: 'bg-danger-500',
  info: 'bg-primary-500',
}
const sum = computed(() => props.total ?? props.segments.reduce((s, x) => s + Math.max(0, x.value), 0))
const shown = computed(() =>
  props.segments
    .filter((s) => s.value > 0 && sum.value > 0)
    .map((s) => ({ ...s, width: `${(Math.max(0, s.value) / sum.value) * 100}%`, cls: TONES[s.tone] })),
)
</script>

<template>
  <div class="flex h-2 w-full overflow-hidden rounded-full bg-secondary-100" role="img" :aria-label="label">
    <span v-for="(s, i) in shown" :key="i" class="block h-full" :class="s.cls" :style="{ width: s.width }" :title="s.label" />
  </div>
</template>
