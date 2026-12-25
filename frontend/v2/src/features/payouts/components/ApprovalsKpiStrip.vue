<script setup lang="ts">
import { computed, type Component } from 'vue'
import { FilePen, HandCoins, TriangleAlert, UserRound } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { formatMoney, formatNumber } from '@/lib/format'
import type { ExceptionList } from '../types'

/**
 * The four figures of Approvals and exceptions (old app: its KPI cards), in
 * the Funds cards' style: approvals waiting, exceptions, what is assigned to
 * me, and what owners owe the agency (the Monitoring section). Each one opens
 * its part of the queue; a second click clears it.
 */
export type ApprovalsKpiId = 'approval' | 'exception' | 'mine' | 'monitoring'

const props = defineProps<{
  list: ExceptionList | null
  /** Items assigned to the signed-in user (approvals and exceptions). */
  mine: number
  loading?: boolean
  active: ApprovalsKpiId | null
  currency: string
}>()
const emit = defineEmits<{ toggle: [id: ApprovalsKpiId] }>()

const { t, locale } = useI18n()

const KPIS: { id: ApprovalsKpiId; icon: Component }[] = [
  { id: 'approval', icon: FilePen },
  { id: 'exception', icon: TriangleAlert },
  { id: 'mine', icon: UserRound },
  { id: 'monitoring', icon: HandCoins },
]

const count = (group: 'approval' | 'exception' | 'monitoring') =>
  props.list?.group_counts[group] ?? 0

const figures = computed(() => {
  const owed = props.list?.owed_total ?? 0
  return {
    approval: formatNumber(count('approval'), locale.value),
    exception: formatNumber(count('exception'), locale.value),
    mine: formatNumber(props.mine, locale.value),
    monitoring: formatMoney(
      { amount: owed, currency: props.list?.currency || props.currency },
      locale.value,
    ),
  }
})
const sub = (id: ApprovalsKpiId) =>
  id === 'monitoring'
    ? t('payouts.approvals.kpi.monitoringSub', { count: count('monitoring') }, count('monitoring'))
    : t(`payouts.approvals.kpi.${id}Sub`)
</script>

<template>
  <div
    class="grid grid-cols-2 gap-3 lg:grid-cols-4"
    :aria-label="t('payouts.approvals.kpi.label')"
    role="group"
    data-testid="approvals-kpis"
  >
    <StatCard
      v-for="kpi in KPIS"
      :key="kpi.id"
      :label="t(`payouts.approvals.kpi.${kpi.id}`)"
      :value="figures[kpi.id]"
      :icon="kpi.icon"
      :loading="loading"
      :action-text="sub(kpi.id)"
      :pressed="active === kpi.id"
      :link-label="t('payouts.kpi.filterBy', { label: t(`payouts.approvals.kpi.${kpi.id}`) })"
      :value-testid="`approvals-kpi-${kpi.id}-value`"
      :action-testid="`approvals-kpi-${kpi.id}-filter`"
      :data-testid="`approvals-kpi-${kpi.id}`"
      @action="emit('toggle', kpi.id)"
    />
  </div>
</template>
