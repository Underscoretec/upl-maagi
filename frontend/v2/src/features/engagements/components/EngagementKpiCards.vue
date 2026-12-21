<script setup lang="ts">
import { computed, type Component } from 'vue'
import {
  ArrowUpRight,
  CalendarClock,
  CircleCheck,
  ClipboardList,
  FilePen,
  Hourglass,
} from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import type { LocationQueryRaw } from 'vue-router'

import StatCard from '@/components/StatCard.vue'
import { formatNumber } from '@/lib/format'
import { engagementKeys, getEngagementStatistics } from '../api'

/**
 * The agency's engagements by what needs attention (GET /engagements/statistics),
 * whatever the list's filters. "View details" filters the list. No history:
 * no change vs last month.
 */
const { t, locale } = useI18n()

const { data, isError } = useQuery({
  queryKey: engagementKeys.statistics(),
  queryFn: ({ signal }) => getEngagementStatistics(signal),
})

interface Kpi {
  id: 'total' | 'active' | 'scheduled' | 'expiring' | 'draft'
  icon: Component
  /** The list filter behind "view details". */
  filter: LocationQueryRaw
}

const KPIS: Kpi[] = [
  { id: 'total', icon: ClipboardList, filter: {} },
  { id: 'active', icon: CircleCheck, filter: { status: 'active' } },
  { id: 'scheduled', icon: CalendarClock, filter: { status: 'scheduled' } },
  { id: 'expiring', icon: Hourglass, filter: { expiring: '1' } },
  { id: 'draft', icon: FilePen, filter: { status: 'draft' } },
]

/** "—" while loading or when the counts could not be loaded. */
const value = computed(() => (kpi: Kpi) => {
  const stats = data.value
  if (!stats || isError.value) return '—'
  const n =
    kpi.id === 'total'
      ? stats.total
      : kpi.id === 'expiring'
        ? stats.expiring_soon
        : (stats.by_status[kpi.id] ?? 0)
  return formatNumber(n, locale.value)
})
</script>

<template>
  <section
    class="grid grid-cols-2 gap-3 md:grid-cols-3 lg:grid-cols-5"
    :aria-label="t('engagements.kpi.label')"
    data-testid="engagement-kpis"
  >
    <StatCard
      v-for="kpi in KPIS"
      :key="kpi.id"
      class="last:col-span-2 md:last:col-span-1"
      :label="t(`engagements.kpi.${kpi.id}`)"
      :value="value(kpi)"
      :icon="kpi.icon"
      :data-testid="`engagement-kpi-${kpi.id}`"
    >
      <template #action>
        <RouterLink
          :to="{ name: 'agency.engagements', query: kpi.filter }"
          class="ml-auto inline-flex items-center gap-0.5 rounded-sm text-muted-foreground hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
          :aria-label="
            t('engagements.kpi.viewDetailsOf', { label: t(`engagements.kpi.${kpi.id}`) })
          "
        >
          {{ t('engagements.kpi.viewDetails') }}
          <ArrowUpRight class="size-3" aria-hidden="true" />
        </RouterLink>
      </template>
    </StatCard>
  </section>
</template>
