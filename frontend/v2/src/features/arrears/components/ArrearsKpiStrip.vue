<script setup lang="ts">
import type { Component } from 'vue'
import { CalendarClock, CircleDollarSign, Scale, Users } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { formatMoney, formatNumber } from '@/lib/format'
import type { ArrearsSummary } from '../types'

/**
 * The month's four figures (old app: the header cards): what is owed, by how
 * many renters, the average per renter and the average days late. They cover
 * the whole month, whatever the search.
 */
const props = defineProps<{
  summary: ArrearsSummary | undefined
  currency: string
  loading?: boolean
}>()

const { t, locale } = useI18n()

type CardId = 'outstanding' | 'renters' | 'average' | 'days'
const CARDS: { id: CardId; icon: Component }[] = [
  { id: 'outstanding', icon: CircleDollarSign },
  { id: 'renters', icon: Users },
  { id: 'average', icon: Scale },
  { id: 'days', icon: CalendarClock },
]

const money = (amount: number) =>
  formatMoney({ amount, currency: props.summary?.currency || props.currency }, locale.value)
function value(id: CardId) {
  const s = props.summary
  switch (id) {
    case 'outstanding':
      return money(s?.total_outstanding ?? 0)
    case 'renters':
      return formatNumber(s?.tenants_concerned ?? 0, locale.value)
    case 'average':
      return money(s?.avg_outstanding ?? 0)
    case 'days':
      return t('arrears.daysLate', s?.avg_days_overdue ?? 0)
  }
}
const nothing = () => !props.summary?.tenants_concerned
const tone = (id: CardId) => {
  if (nothing()) return 'text-muted-foreground'
  return id === 'outstanding' ? 'text-destructive' : 'text-foreground'
}
</script>

<template>
  <div
    class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4"
    :aria-label="t('arrears.kpi.label')"
    role="group"
    data-testid="arrears-kpis"
  >
    <StatCard
      v-for="card in CARDS"
      :key="card.id"
      :label="t(`arrears.kpi.${card.id}`)"
      :value="value(card.id)"
      :icon="card.icon"
      :tone="tone(card.id)"
      :loading="loading"
      :value-testid="`arrears-kpi-${card.id}-value`"
      :data-testid="`arrears-kpi-${card.id}`"
    />
  </div>
</template>
