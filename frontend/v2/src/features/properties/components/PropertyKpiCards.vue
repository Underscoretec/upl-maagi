<script setup lang="ts">
import { computed, type Component } from 'vue'
import {
  ArrowUpRight,
  CircleCheck,
  CircleDashed,
  ClipboardList,
  DoorOpen,
  Wrench,
} from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { formatNumber } from '@/lib/format'
import { getPropertyStats, propertyKeys } from '../api'
import type { FilterStatus } from '../types'

/**
 * The agency's properties by status (GET /properties/stats), whatever the
 * list's filters. "View details" filters the list to that status. The API
 * keeps no history, so the cards show no change vs last month.
 */
const { t, locale } = useI18n()

const { data, isError } = useQuery({
  queryKey: propertyKeys.stats(),
  queryFn: ({ signal }) => getPropertyStats(signal),
})

interface Kpi {
  id: 'total' | 'fullyRented' | 'partiallyRented' | 'available' | 'maintenance'
  icon: Component
  /** The list filter behind "view details"; none for the total. */
  status?: FilterStatus
}

const KPIS: Kpi[] = [
  { id: 'total', icon: ClipboardList },
  { id: 'fullyRented', icon: CircleCheck, status: 'fully_rented' },
  { id: 'partiallyRented', icon: CircleDashed, status: 'partially_rented' },
  { id: 'available', icon: DoorOpen, status: 'available' },
  { id: 'maintenance', icon: Wrench, status: 'maintenance' },
]

/** "—" while loading or when the counts could not be loaded. */
const value = computed(() => (kpi: Kpi) => {
  const stats = data.value
  if (!stats || isError.value) return '—'
  const n = kpi.status ? (stats.by_status[kpi.status] ?? 0) : stats.total
  return formatNumber(n, locale.value)
})
</script>

<template>
  <section
    class="grid grid-cols-2 gap-3 md:grid-cols-3 lg:grid-cols-5"
    :aria-label="t('properties.kpi.label')"
    data-testid="property-kpis"
  >
    <StatCard
      v-for="kpi in KPIS"
      :key="kpi.id"
      class="last:col-span-2 md:last:col-span-1"
      :label="t(`properties.kpi.${kpi.id}`)"
      :value="value(kpi)"
      :icon="kpi.icon"
      :data-testid="`property-kpi-${kpi.id}`"
    >
      <template #action>
        <RouterLink
          :to="{ name: 'agency.properties', query: kpi.status ? { status: kpi.status } : {} }"
          class="ml-auto inline-flex items-center gap-0.5 rounded-sm text-muted-foreground hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
          :aria-label="t('properties.kpi.viewDetailsOf', { label: t(`properties.kpi.${kpi.id}`) })"
        >
          {{ t('properties.kpi.viewDetails') }}
          <ArrowUpRight class="size-3" aria-hidden="true" />
        </RouterLink>
      </template>
    </StatCard>
  </section>
</template>
