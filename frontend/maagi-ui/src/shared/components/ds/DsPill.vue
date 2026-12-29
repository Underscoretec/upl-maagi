<script setup lang="ts">
/** DsPill is DsBadge under its design-reference name. */
import DsBadge from './DsBadge.vue'
import type { DsBadgeTone } from './types'
withDefaults(defineProps<{ tone?: DsBadgeTone; size?: 'sm' | 'md'; dot?: boolean }>(), {
  tone: 'neutral',
  size: 'md',
  dot: false,
})
</script>

<template>
  <DsBadge :tone="tone" :size="size" :dot="dot"><slot /></DsBadge>
</template>
