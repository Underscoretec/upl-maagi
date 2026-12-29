<script setup lang="ts">
import { computed } from 'vue'
import { CircleCheck, Clock, Inbox, TriangleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { formatNumber } from '@/lib/format'
import type { MaintenanceKpis } from '../types'

/** The four KPIs. No `kpis` and not loading: they could not be read ("—"). */
const props = defineProps<{ kpis?: MaintenanceKpis; loading?: boolean }>()

const { t, locale } = useI18n()

const count = (value: number | undefined) =>
  value === undefined ? '—' : formatNumber(value, locale.value)
const percent = (value: number | undefined) =>
  value === undefined
    ? '—'
    : new Intl.NumberFormat(locale.value, { style: 'percent', maximumFractionDigits: 1 }).format(
        value / 100,
      )

const requests = (query: Record<string, string>) => ({ name: 'agency.maintenanceRequests', query })
const alarm = (value: number | undefined) => (value ? 'text-destructive' : undefined)

/** "View all" opens the list on those rows; it has no filter for overdue. */
const cards = computed(() => [
  {
    id: 'pending',
    icon: Inbox,
    value: count(props.kpis?.pending),
    to: requests({ status: 'submitted,reviewing,assessing' }),
  },
  {
    id: 'emergency',
    icon: TriangleAlert,
    value: count(props.kpis?.emergency),
    tone: alarm(props.kpis?.emergency),
    to: requests({ priority: 'emergency' }),
  },
  {
    id: 'overdue',
    icon: Clock,
    value: count(props.kpis?.overdue),
    tone: alarm(props.kpis?.overdue),
    to: undefined,
  },
  {
    id: 'completionRate',
    icon: CircleCheck,
    value: percent(props.kpis?.completionRate),
    to: requests({ status: 'completed' }),
  },
])
</script>

<template>
  <section
    class="grid grid-cols-1 gap-3 @xs:grid-cols-2 @3xl:grid-cols-4"
    :aria-label="t('maintenance.stats.label')"
    :aria-busy="loading"
    data-testid="maintenance-stats"
  >
    <StatCard
      v-for="card in cards"
      :key="card.id"
      :label="t(`maintenance.stats.${card.id}`)"
      :value="card.value"
      :icon="card.icon"
      :tone="card.tone"
      :link-text="t('maintenance.stats.viewAll')"
      :to="card.to"
      :link-label="t('maintenance.stats.viewAllOf', { label: t(`maintenance.stats.${card.id}`) })"
      :loading="loading"
      :value-testid="`maintenance-${card.id}`"
    />
  </section>
</template>
