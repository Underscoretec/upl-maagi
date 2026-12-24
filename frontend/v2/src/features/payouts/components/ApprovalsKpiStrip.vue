<script setup lang="ts">
import { computed, type Component } from 'vue'
import { ArrowUpRight, FilePen, HandCoins, TriangleAlert, UserRound } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { formatMoney, formatNumber } from '@/lib/format'
import type { ExceptionList } from '../types'

/**
 * The four figures of Approvals and exceptions (old app: its KPI cards), in
 * the Funds strip's style: approvals waiting, exceptions, what is assigned to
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

const KPIS: { id: ApprovalsKpiId; icon: Component; tone: string }[] = [
  { id: 'approval', icon: FilePen, tone: 'text-warning' },
  { id: 'exception', icon: TriangleAlert, tone: 'text-destructive' },
  { id: 'mine', icon: UserRound, tone: 'text-info' },
  { id: 'monitoring', icon: HandCoins, tone: 'text-violet' },
]

const count = (group: 'approval' | 'exception' | 'monitoring') =>
  props.list?.group_counts[group] ?? 0

const figures = computed(() => {
  const monitoring = count('monitoring')
  const owed = props.list?.owed_total ?? 0
  return {
    approval: { raw: count('approval'), value: formatNumber(count('approval'), locale.value) },
    exception: { raw: count('exception'), value: formatNumber(count('exception'), locale.value) },
    mine: { raw: props.mine, value: formatNumber(props.mine, locale.value) },
    monitoring: {
      raw: owed,
      value: formatMoney(
        { amount: owed, currency: props.list?.currency || props.currency },
        locale.value,
      ),
      sub: t('payouts.approvals.kpi.monitoringSub', { count: monitoring }, monitoring),
    },
  }
})
const sub = (id: ApprovalsKpiId) =>
  id === 'monitoring' ? figures.value.monitoring.sub : t(`payouts.approvals.kpi.${id}Sub`)
</script>

<template>
  <Card
    class="grid grid-cols-1 gap-0 divide-y py-0 sm:grid-cols-2 sm:divide-y-0 xl:grid-cols-4 xl:divide-x"
    :aria-label="t('payouts.approvals.kpi.label')"
    role="group"
    data-testid="approvals-kpis"
  >
    <div
      v-for="kpi in KPIS"
      :key="kpi.id"
      class="flex flex-col gap-2 px-4 py-4"
      :class="active === kpi.id && 'bg-muted/50'"
      :data-testid="`approvals-kpi-${kpi.id}`"
    >
      <div class="flex items-start justify-between gap-2">
        <p class="pt-1 text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
          {{ t(`payouts.approvals.kpi.${kpi.id}`) }}
        </p>
        <span
          class="flex size-7 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground"
          aria-hidden="true"
        >
          <component :is="kpi.icon" class="size-3.5" />
        </span>
      </div>
      <Skeleton v-if="loading" class="h-8 w-28" />
      <p
        v-else
        class="text-3xl leading-none tracking-tight tabular-nums"
        :class="figures[kpi.id].raw === 0 ? 'text-muted-foreground' : kpi.tone"
        :data-testid="`approvals-kpi-${kpi.id}-value`"
      >
        {{ figures[kpi.id].value }}
      </p>
      <Button
        variant="link"
        size="xs"
        class="h-auto justify-start p-0 text-left text-xs font-normal whitespace-normal text-muted-foreground hover:text-foreground"
        :aria-pressed="active === kpi.id"
        :aria-label="t('payouts.kpi.filterBy', { label: t(`payouts.approvals.kpi.${kpi.id}`) })"
        :data-testid="`approvals-kpi-${kpi.id}-filter`"
        @click="emit('toggle', kpi.id)"
      >
        {{ sub(kpi.id) }}
        <ArrowUpRight class="size-3 shrink-0" aria-hidden="true" />
      </Button>
    </div>
  </Card>
</template>
