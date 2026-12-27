<script setup lang="ts">
import type { Component } from 'vue'
import { BadgeCheck, Banknote, CircleDollarSign, Hourglass, Link2Off } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Card } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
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
  <Card
    class="grid grid-cols-1 gap-0 divide-y py-0 sm:grid-cols-2 sm:divide-y-0 xl:grid-cols-5 xl:divide-x"
    :aria-label="t('collections.kpi.label')"
    role="group"
    data-testid="collections-kpis"
  >
    <div
      v-for="card in CARDS"
      :key="card.id"
      class="flex flex-col gap-2 px-4 py-4"
      :data-testid="`collections-kpi-${card.id}`"
    >
      <div class="flex items-start justify-between gap-2">
        <p
          class="pt-1 text-[11px] font-medium tracking-wide text-muted-foreground uppercase"
          :data-testid="`collections-kpi-${card.id}-label`"
        >
          {{ label(card) }}
        </p>
        <span
          class="flex size-7 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground"
          aria-hidden="true"
        >
          <component :is="card.icon" class="size-3.5" />
        </span>
      </div>
      <Skeleton v-if="loading" class="h-7 w-28" />
      <p
        v-else
        class="text-2xl leading-none tracking-tight tabular-nums"
        :class="count(card.id) === 0 ? 'text-muted-foreground' : card.tone"
        :data-testid="`collections-kpi-${card.id}-value`"
      >
        {{ money(card.id) }}
      </p>
      <p class="text-xs text-muted-foreground" :data-testid="`collections-kpi-${card.id}-count`">
        {{
          t(
            'collections.kpi.count',
            { count: formatNumber(count(card.id), locale) },
            count(card.id),
          )
        }}
      </p>
    </div>
  </Card>
</template>
