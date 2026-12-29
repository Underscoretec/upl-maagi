<template>
  <DsPill :tone="categoryTone(code)" :data-testid="`type-pill-${code || 'individual'}`">
    <span class="whitespace-normal break-words">{{ label }}</span>
  </DsPill>
</template>

<script setup lang="ts">
/** The owner's category as a design-system pill (one categorical tint per category, short pack label). */
import { DsPill } from '@/shared/components/ds'
import { categoryTone } from '../../utils/ownerDirectory'

defineProps<{ code?: string | null; label: string }>()
</script>
