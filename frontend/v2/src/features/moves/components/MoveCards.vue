<script setup lang="ts">
import { computed } from 'vue'
import { CircleCheck, Clock, LogIn, LogOut, Wrench } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { formatNumber } from '@/lib/format'
import type { MoveDirection, MoveStatus, MoveSummary } from '../types'

/**
 * The five figures. "View details" filters the table. Overdue has none: the
 * list has no filter for it.
 */
const props = defineProps<{
  summary?: MoveSummary
  loading?: boolean
  direction?: MoveDirection
  status?: MoveStatus
}>()
const emit = defineEmits<{
  show: [filters: { direction: MoveDirection | null; status: MoveStatus }]
}>()

const { t, locale } = useI18n()

const CARDS = [
  { id: 'moveIns', icon: LogIn, show: { direction: 'move_in', status: 'scheduled' } },
  { id: 'moveOuts', icon: LogOut, show: { direction: 'move_out', status: 'scheduled' } },
  { id: 'inProgress', icon: Wrench, show: { direction: null, status: 'in_progress' } },
  { id: 'overdue', icon: Clock, show: undefined },
  { id: 'completed', icon: CircleCheck, show: { direction: null, status: 'completed' } },
] as const

const cards = computed(() =>
  CARDS.map((card) => ({
    ...card,
    value: props.summary ? formatNumber(props.summary[card.id], locale.value) : '—',
    pressed: card.show
      ? card.show.status === props.status && (card.show.direction ?? undefined) === props.direction
      : undefined,
  })),
)
</script>

<template>
  <section
    class="grid grid-cols-1 gap-3 @xs:grid-cols-2 @2xl:grid-cols-3 @4xl:grid-cols-5"
    :aria-label="t('moves.cards.label')"
    :aria-busy="loading"
    data-testid="move-cards"
  >
    <StatCard
      v-for="card in cards"
      :key="card.id"
      :label="t(`moves.cards.${card.id}`)"
      :value="card.value"
      :icon="card.icon"
      :loading="loading"
      :tone="card.id === 'overdue' && summary?.overdue ? 'text-destructive' : undefined"
      :value-testid="`move-count-${card.id}`"
      :action-text="card.show ? t('moves.cards.viewDetails') : undefined"
      :action-testid="`move-show-${card.id}`"
      :link-label="t('moves.cards.viewDetailsOf', { label: t(`moves.cards.${card.id}`) })"
      :pressed="card.pressed"
      @action="card.show && emit('show', card.show)"
    />
  </section>
</template>
