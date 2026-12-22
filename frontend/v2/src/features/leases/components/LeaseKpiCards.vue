<script setup lang="ts">
import { computed, type Component } from 'vue'
import { ArrowUpRight, Banknote, CircleCheck, FilePen, FileText, Hourglass } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import type { LocationQueryRaw } from 'vue-router'

import StatCard from '@/components/StatCard.vue'
import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { formatMoney, formatNumber } from '@/lib/format'
import { EXPIRING_WITHIN_DAYS, getLeaseStats, leaseKeys } from '../api'

/**
 * The agency's leases at a glance (GET /leases/stats), whatever the list's
 * filters. "View details" filters the list. No history, so no change vs last
 * month. Pending and cancelled counts are not in the API yet (request #12).
 */
const { t, locale } = useI18n()
const { currency: agencyCurrency, loaded: agencyLoaded } = useAgencyCurrency()
/** The agency's own currency, once loaded (never the fallback: amounts are saved in it). */
const currency = computed(() => (agencyLoaded.value ? agencyCurrency.value : null))

const { data, isError } = useQuery({
  queryKey: leaseKeys.stats(),
  queryFn: ({ signal }) => getLeaseStats(signal),
})

interface Kpi {
  id: 'total' | 'active' | 'expiring' | 'draft' | 'monthlyRent'
  icon: Component
  /** The list filter behind "view details". */
  filter: LocationQueryRaw
}

const KPIS: Kpi[] = [
  { id: 'total', icon: FileText, filter: {} },
  { id: 'active', icon: CircleCheck, filter: { status: 'active' } },
  { id: 'expiring', icon: Hourglass, filter: { expiring: '1' } },
  { id: 'draft', icon: FilePen, filter: { status: 'draft' } },
  { id: 'monthlyRent', icon: Banknote, filter: { status: 'active' } },
]

/** "—" while loading, when the counts could not be loaded, or without the currency. */
const value = computed(() => (kpi: Kpi) => {
  const stats = data.value
  if (!stats || isError.value) return '—'
  switch (kpi.id) {
    case 'total':
      return formatNumber(stats.total, locale.value)
    case 'active':
      return formatNumber(stats.active, locale.value)
    case 'expiring':
      return formatNumber(stats.expiring_soon, locale.value)
    case 'draft':
      return formatNumber(stats.draft, locale.value)
    case 'monthlyRent':
      return currency.value
        ? formatMoney({ amount: stats.total_monthly_rent, currency: currency.value }, locale.value)
        : '—'
  }
})

const label = (kpi: Kpi) => t(`leases.kpi.${kpi.id}`, { days: EXPIRING_WITHIN_DAYS })
</script>

<template>
  <section
    class="grid grid-cols-2 gap-3 md:grid-cols-3 lg:grid-cols-5"
    :aria-label="t('leases.kpi.label')"
    data-testid="lease-kpis"
  >
    <StatCard
      v-for="kpi in KPIS"
      :key="kpi.id"
      class="last:col-span-2 md:last:col-span-1"
      :label="label(kpi)"
      :value="value(kpi)"
      :icon="kpi.icon"
      :data-testid="`lease-kpi-${kpi.id}`"
    >
      <template #action>
        <RouterLink
          :to="{ name: 'agency.leases', query: kpi.filter }"
          class="ml-auto inline-flex items-center gap-0.5 rounded-sm text-muted-foreground hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
          :aria-label="t('leases.kpi.viewDetailsOf', { label: label(kpi) })"
        >
          {{ t('leases.kpi.viewDetails') }}
          <ArrowUpRight class="size-3" aria-hidden="true" />
        </RouterLink>
      </template>
    </StatCard>
  </section>
</template>
