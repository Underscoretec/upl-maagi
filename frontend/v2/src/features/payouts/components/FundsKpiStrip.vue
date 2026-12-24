<script setup lang="ts">
import { computed, type Component } from 'vue'
import { ArrowUpRight, CircleCheck, CircleX, ClipboardPen, UserRoundCog } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { formatMoney, formatPercentChange } from '@/lib/format'
import { FUNDS_KPI_TREND_PLACEHOLDER } from '../placeholders'
import type { OwnerFundsTotals } from '../types'

/**
 * The four figures of the Funds tab, in one strip (the mockup): only money the
 * agency can act on. Each one filters the table below; a second click clears it.
 * The change vs last month is a placeholder (placeholders.ts): the API has no
 * previous period yet.
 */
export type FundsKpiId = 'available' | 'inProgress' | 'notCleared' | 'owed'

const props = defineProps<{
  totals: OwnerFundsTotals | null
  loading?: boolean
  /** The KPI whose filter applies now. */
  active: FundsKpiId | null
}>()
const emit = defineEmits<{ toggle: [id: FundsKpiId] }>()

const { t, locale } = useI18n()

interface Kpi {
  id: FundsKpiId
  icon: Component
  /** The colour of the amount (the mockup: green, plain, amber, red). */
  tone: string
}
const KPIS: Kpi[] = [
  { id: 'available', icon: ClipboardPen, tone: 'text-success' },
  { id: 'inProgress', icon: CircleCheck, tone: 'text-foreground' },
  { id: 'notCleared', icon: CircleX, tone: 'text-warning' },
  { id: 'owed', icon: UserRoundCog, tone: 'text-destructive' },
]

const money = (amount: number) =>
  props.totals ? formatMoney({ amount, currency: props.totals.currency }, locale.value) : '—'

/** The raw amount behind each card: a zero is shown muted, not in the card's colour. */
const amounts = computed<Record<FundsKpiId, number>>(() => ({
  available: props.totals?.available ?? 0,
  inProgress: props.totals?.in_progress ?? 0,
  notCleared: props.totals?.not_cleared ?? 0,
  owed: props.totals?.owed_by_owners ?? 0,
}))

const figures = computed(() => {
  const s = props.totals
  return {
    available: {
      value: money(s?.available ?? 0),
      sub: t('payouts.kpi.acrossOwners', { count: s?.owners_ready ?? 0 }, s?.owners_ready ?? 0),
    },
    inProgress: {
      value: money(s?.in_progress ?? 0),
      sub: t('payouts.kpi.owners', { count: s?.owners_in_flight ?? 0 }, s?.owners_in_flight ?? 0),
    },
    notCleared: { value: money(s?.not_cleared ?? 0), sub: t('payouts.kpi.notClearedSub') },
    owed: {
      value: money(s?.owed_by_owners ?? 0),
      sub: t('payouts.kpi.owners', { count: s?.owners_owing ?? 0 }, s?.owners_owing ?? 0),
    },
  } satisfies Record<FundsKpiId, { value: string; sub: string }>
})

const trend = (id: FundsKpiId) => {
  const value = FUNDS_KPI_TREND_PLACEHOLDER[id]
  return {
    text: formatPercentChange(value, locale.value),
    tone: value > 0 ? 'text-success' : value < 0 ? 'text-destructive' : 'text-muted-foreground',
  }
}
</script>

<template>
  <Card
    class="grid grid-cols-1 gap-0 divide-y py-0 sm:grid-cols-2 sm:divide-y-0 xl:grid-cols-4 xl:divide-x"
    :aria-label="t('payouts.kpi.label')"
    role="group"
    data-testid="funds-kpis"
  >
    <div
      v-for="kpi in KPIS"
      :key="kpi.id"
      class="flex flex-col gap-2 px-4 py-4"
      :class="active === kpi.id && 'bg-muted/50'"
      :data-testid="`funds-kpi-${kpi.id}`"
    >
      <div class="flex items-start justify-between gap-2">
        <p class="pt-1 text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
          {{ t(`payouts.kpi.${kpi.id}`) }}
        </p>
        <span
          class="flex size-7 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground"
          aria-hidden="true"
        >
          <component :is="kpi.icon" class="size-3.5" />
        </span>
      </div>
      <Skeleton v-if="loading" class="h-8 w-40" />
      <p
        v-else
        class="text-3xl leading-none tracking-tight tabular-nums"
        :class="amounts[kpi.id] === 0 ? 'text-muted-foreground' : kpi.tone"
        :data-testid="`funds-kpi-${kpi.id}-value`"
      >
        {{ figures[kpi.id].value }}
      </p>
      <div class="flex flex-wrap items-center justify-between gap-x-2 gap-y-1 text-xs">
        <p class="text-muted-foreground">
          <span class="font-medium tabular-nums" :class="trend(kpi.id).tone">{{
            trend(kpi.id).text
          }}</span>
          {{ t('payouts.kpi.vsLastMonth') }}
        </p>
        <Button
          variant="link"
          size="xs"
          class="h-auto p-0 text-xs font-normal text-muted-foreground hover:text-foreground"
          :aria-pressed="active === kpi.id"
          :aria-label="t('payouts.kpi.filterBy', { label: t(`payouts.kpi.${kpi.id}`) })"
          :data-testid="`funds-kpi-${kpi.id}-filter`"
          @click="emit('toggle', kpi.id)"
        >
          {{ figures[kpi.id].sub }}
          <ArrowUpRight class="size-3" aria-hidden="true" />
        </Button>
      </div>
    </div>
  </Card>
</template>
