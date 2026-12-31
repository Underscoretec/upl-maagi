<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Progress } from '@/components/ui/progress'
import { formatNumber } from '@/lib/format'
import { clampRate } from '../display'
import type { FinancialCycle } from '../types'
import DashboardCard from './DashboardCard.vue'
import DashboardRow from './DashboardRow.vue'

const props = defineProps<{ cycle?: FinancialCycle; loading?: boolean }>()

const { t, locale } = useI18n()
const to = { name: 'agency.ledger' }

const rate = computed(() => clampRate(props.cycle?.rent_collection_rate ?? 0))
const rateText = computed(() =>
  new Intl.NumberFormat(locale.value, { style: 'percent', maximumFractionDigits: 1 }).format(
    rate.value / 100,
  ),
)
const rows = computed(() => [
  { id: 'overdue', count: props.cycle?.overdue_accounts ?? 0, tone: 'bg-primary' },
  {
    id: 'reconcile',
    count: props.cycle?.transactions_to_reconcile ?? 0,
    tone: 'bg-muted-foreground/30',
  },
])
</script>

<template>
  <DashboardCard
    :title="t('dashboard.payments.title')"
    :to="to"
    :loading="loading"
    data-testid="payments-card"
  >
    <div class="flex items-baseline justify-between gap-2">
      <span class="text-sm font-medium">{{ t('dashboard.payments.collection') }}</span>
      <span class="text-lg tabular-nums" data-testid="collection-rate">{{ rateText }}</span>
    </div>
    <Progress
      :model-value="rate"
      class="mt-2 h-3 rounded-sm"
      :aria-label="t('dashboard.payments.collection')"
    />
    <ul class="mt-3">
      <li v-for="row in rows" :key="row.id">
        <DashboardRow :to="to" :data-testid="`payments-${row.id}`">
          <span class="size-2 shrink-0 rounded-full" :class="row.tone" aria-hidden="true" />
          <span class="min-w-0 flex-1 break-words">{{ t(`dashboard.payments.${row.id}`) }}</span>
          <span class="font-medium tabular-nums">{{ formatNumber(row.count, locale) }}</span>
        </DashboardRow>
      </li>
    </ul>
  </DashboardCard>
</template>
