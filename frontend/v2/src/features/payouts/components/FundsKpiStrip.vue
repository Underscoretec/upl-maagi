<script setup lang="ts">
import { computed, type Component } from 'vue'
import { CircleCheck, CircleX, ClipboardPen, UserRoundCog } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { formatMoney, formatPercentChange } from '@/lib/format'
import { FUNDS_KPI_TREND_PLACEHOLDER } from '../placeholders'
import type { OwnerFundsTotals } from '../types'

/**
 * The four figures of the Funds tab, on the app's KPI cards: only money the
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

const KPIS: { id: FundsKpiId; icon: Component }[] = [
  { id: 'available', icon: ClipboardPen },
  { id: 'inProgress', icon: CircleCheck },
  { id: 'notCleared', icon: CircleX },
  { id: 'owed', icon: UserRoundCog },
]

const money = (amount: number) =>
  props.totals ? formatMoney({ amount, currency: props.totals.currency }, locale.value) : '—'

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
    direction: value > 0 ? ('up' as const) : value < 0 ? ('down' as const) : ('flat' as const),
  }
}
</script>

<template>
  <div
    class="grid grid-cols-2 gap-3 lg:grid-cols-4"
    :aria-label="t('payouts.kpi.label')"
    role="group"
    data-testid="funds-kpis"
  >
    <StatCard
      v-for="kpi in KPIS"
      :key="kpi.id"
      :label="t(`payouts.kpi.${kpi.id}`)"
      :value="figures[kpi.id].value"
      :icon="kpi.icon"
      :loading="loading"
      :change="trend(kpi.id)"
      :change-label="t('payouts.kpi.vsLastMonth')"
      :action-text="figures[kpi.id].sub"
      :pressed="active === kpi.id"
      :link-label="t('payouts.kpi.filterBy', { label: t(`payouts.kpi.${kpi.id}`) })"
      :value-testid="`funds-kpi-${kpi.id}-value`"
      :action-testid="`funds-kpi-${kpi.id}-filter`"
      :data-testid="`funds-kpi-${kpi.id}`"
      @action="emit('toggle', kpi.id)"
    />
  </div>
</template>
