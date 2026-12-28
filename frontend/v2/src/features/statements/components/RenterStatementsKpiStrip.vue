<script setup lang="ts">
import { CircleCheck, HandCoins, Wallet, type LucideIcon } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { formatMoney, formatNumber } from '@/lib/format'
import type { RenterBucket, StatementMoney } from '../types'

/**
 * The renters' balances today (old app: the Renters tab's count cards): who owes and who is up to date (each filters the
 * table) and how much is owed in all.
 */
defineProps<{
  counts: Record<RenterBucket, number>
  owed: StatementMoney
  loading?: boolean
  active: RenterBucket | null
}>()
const emit = defineEmits<{ toggle: [bucket: RenterBucket] }>()

const { t, locale } = useI18n()

const CARDS: { id: RenterBucket; icon: LucideIcon; tone: string }[] = [
  { id: 'owes', icon: HandCoins, tone: 'text-warning' },
  { id: 'upToDate', icon: CircleCheck, tone: 'text-success' },
]
</script>

<template>
  <div
    class="grid grid-cols-1 gap-3 sm:grid-cols-3"
    :aria-label="t('statements.renters.kpi.label')"
    role="group"
    data-testid="renter-statements-kpis"
  >
    <StatCard
      v-for="card in CARDS"
      :key="card.id"
      :label="t(`statements.renters.kpi.${card.id}`)"
      :value="formatNumber(counts[card.id], locale)"
      :icon="card.icon"
      :tone="counts[card.id] === 0 ? 'text-muted-foreground' : card.tone"
      :loading="loading"
      :pressed="active === card.id"
      :action-text="t(`statements.renters.kpi.${card.id}Sub`)"
      :action-testid="`renter-statements-kpi-${card.id}-filter`"
      :link-label="t('statements.kpi.filterBy', { label: t(`statements.renters.kpi.${card.id}`) })"
      :value-testid="`renter-statements-kpi-${card.id}-value`"
      :data-testid="`renter-statements-kpi-${card.id}`"
      @action="emit('toggle', card.id)"
    />
    <StatCard
      :label="t('statements.renters.kpi.owed')"
      :value="formatMoney(owed, locale)"
      :icon="Wallet"
      :tone="owed.amount > 0 ? undefined : 'text-muted-foreground'"
      :loading="loading"
      :hint="t('statements.renters.kpi.owedSub')"
      value-testid="renter-statements-kpi-owed-value"
      data-testid="renter-statements-kpi-owed"
    />
  </div>
</template>
