<script setup lang="ts">
import { Card } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'

export interface LedgerKpi {
  id: string
  label: string
  value: string
  hint?: string
  /** A Tailwind text colour for the value. */
  tone?: string
}

/** A strip of figures (old app: the cards above each tab). */
defineProps<{ cards: LedgerKpi[]; loading?: boolean; label: string; testid: string }>()
</script>

<template>
  <Card
    class="grid grid-cols-1 gap-0 divide-y py-0 sm:grid-cols-2 sm:divide-y-0 xl:divide-x"
    :class="cards.length >= 4 ? 'xl:grid-cols-4' : 'xl:grid-cols-3'"
    role="group"
    :aria-label="label"
    :data-testid="testid"
  >
    <div
      v-for="card in cards"
      :key="card.id"
      class="flex flex-col gap-2 px-4 py-4"
      :data-testid="`${testid}-${card.id}`"
    >
      <p class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
        {{ card.label }}
      </p>
      <Skeleton v-if="loading" class="h-7 w-28" />
      <p
        v-else
        class="text-2xl leading-none tracking-tight tabular-nums"
        :class="card.tone ?? 'text-foreground'"
        :data-testid="`${testid}-${card.id}-value`"
      >
        {{ card.value }}
      </p>
      <p v-if="card.hint" class="text-xs text-muted-foreground">{{ card.hint }}</p>
    </div>
  </Card>
</template>
