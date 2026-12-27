<script setup lang="ts">
import type { Component } from 'vue'
import { CalendarClock, CircleDollarSign, Scale, Users } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Card } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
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
</script>

<template>
  <Card
    class="grid grid-cols-1 gap-0 divide-y py-0 sm:grid-cols-2 sm:divide-y-0 xl:grid-cols-4 xl:divide-x"
    :aria-label="t('arrears.kpi.label')"
    role="group"
    data-testid="arrears-kpis"
  >
    <div
      v-for="card in CARDS"
      :key="card.id"
      class="flex flex-col gap-2 px-4 py-4"
      :data-testid="`arrears-kpi-${card.id}`"
    >
      <div class="flex items-start justify-between gap-2">
        <p class="pt-1 text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
          {{ t(`arrears.kpi.${card.id}`) }}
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
        :class="
          nothing()
            ? 'text-muted-foreground'
            : card.id === 'outstanding'
              ? 'text-destructive'
              : 'text-foreground'
        "
        :data-testid="`arrears-kpi-${card.id}-value`"
      >
        {{ value(card.id) }}
      </p>
    </div>
  </Card>
</template>
