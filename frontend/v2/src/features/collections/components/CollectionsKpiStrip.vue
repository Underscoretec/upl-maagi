<script setup lang="ts">
import type { Component } from 'vue'
import { BadgeCheck, Banknote, CircleDollarSign, Hourglass, Link2Off } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { formatMoney, formatNumber } from '@/lib/format'
import type { CollectionKpiId, CollectionsKpis } from '../types'

/**
 * The header figures (old app: the five cards). "Received" and "Reconciled"
 * follow the dates picked, else the month so far; the other three are what is
 * waiting now, whatever the dates. Reconciled is the same figure as Received
 * until bank matching exists (the backend says so in collections.sql).
 */
const props = defineProps<{
  kpis: CollectionsKpis | undefined
  currency: string
  loading?: boolean
  /** Dates are picked: the period figures are for them. */
  period?: boolean
}>()

const { t, locale } = useI18n()

const CARDS: { id: CollectionKpiId; icon: Component; tone: string; dated?: boolean }[] = [
  { id: 'received_this_month', icon: Banknote, tone: 'text-foreground', dated: true },
  { id: 'in_transit', icon: Hourglass, tone: 'text-info' },
  { id: 'to_be_matched', icon: Link2Off, tone: 'text-warning' },
  { id: 'reconciled', icon: BadgeCheck, tone: 'text-foreground', dated: true },
  { id: 'ready_to_pay', icon: CircleDollarSign, tone: 'text-success' },
]

const label = (card: (typeof CARDS)[number]) =>
  t(`collections.kpi.${card.id}${card.dated && props.period ? 'Period' : ''}`)
const money = (id: CollectionKpiId) => {
  const kpi = props.kpis?.[id]
  return formatMoney(
    { amount: kpi?.amount ?? 0, currency: kpi?.currency || props.currency },
    locale.value,
  )
}
const count = (id: CollectionKpiId) => props.kpis?.[id]?.count ?? 0
</script>

<template>
  <div
    class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5"
    :aria-label="t('collections.kpi.label')"
    role="group"
    data-testid="collections-kpis"
  >
    <StatCard
      v-for="card in CARDS"
      :key="card.id"
      :label="label(card)"
      :value="money(card.id)"
      :icon="card.icon"
      :tone="count(card.id) === 0 ? 'text-muted-foreground' : card.tone"
      :loading="loading"
      :hint="
        t('collections.kpi.count', { count: formatNumber(count(card.id), locale) }, count(card.id))
      "
      :label-testid="`collections-kpi-${card.id}-label`"
      :value-testid="`collections-kpi-${card.id}-value`"
      :hint-testid="`collections-kpi-${card.id}-count`"
      :data-testid="`collections-kpi-${card.id}`"
    />
  </div>
</template>
