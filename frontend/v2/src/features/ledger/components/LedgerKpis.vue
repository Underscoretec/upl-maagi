<script setup lang="ts">
import StatCard from '@/components/StatCard.vue'

export interface LedgerKpi {
  id: string
  label: string
  value: string
  hint?: string
  /** A Tailwind text colour for the value. */
  tone?: string
}

/** A row of figures (old app: the cards above each tab). */
defineProps<{ cards: LedgerKpi[]; loading?: boolean; label: string; testid: string }>()
</script>

<template>
  <div
    class="grid grid-cols-1 gap-3 sm:grid-cols-2"
    :class="cards.length >= 4 ? 'xl:grid-cols-4' : 'xl:grid-cols-3'"
    role="group"
    :aria-label="label"
    :data-testid="testid"
  >
    <StatCard
      v-for="card in cards"
      :key="card.id"
      :label="card.label"
      :value="card.value"
      :tone="card.tone"
      :hint="card.hint"
      :loading="loading"
      :value-testid="`${testid}-${card.id}-value`"
      :data-testid="`${testid}-${card.id}`"
    />
  </div>
</template>
