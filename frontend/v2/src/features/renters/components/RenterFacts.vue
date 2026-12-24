<script setup lang="ts">
import { computed } from 'vue'

import CopyButton from '@/components/CopyButton.vue'

export interface RenterFact {
  label: string
  value?: string | number | null
  /** A `tel:` or `mailto:` address: the value is a link, with a copy button. */
  href?: string
}

/** Label and value pairs; a pair without a value is left out. */
const props = defineProps<{ facts: RenterFact[]; empty?: string }>()
const shown = computed(() =>
  props.facts.filter(
    (fact) => fact.value !== undefined && fact.value !== null && fact.value !== '',
  ),
)
</script>

<template>
  <dl v-if="shown.length" class="grid gap-3 sm:grid-cols-2">
    <div v-for="fact in shown" :key="fact.label" class="grid min-w-0 gap-0.5">
      <dt class="text-xs text-muted-foreground">{{ fact.label }}</dt>
      <dd v-if="fact.href" class="flex min-w-0 items-center gap-1 text-sm">
        <a
          :href="fact.href"
          class="min-w-0 rounded-sm break-all hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
          >{{ fact.value }}</a
        >
        <CopyButton :value="String(fact.value)" />
      </dd>
      <dd v-else class="text-sm break-words">{{ fact.value }}</dd>
    </div>
  </dl>
  <p v-else class="text-sm text-muted-foreground">{{ empty }}</p>
</template>
