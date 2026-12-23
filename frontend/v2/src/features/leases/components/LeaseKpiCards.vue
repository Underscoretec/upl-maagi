<script setup lang="ts">
import { computed, type Component } from 'vue'
import { Banknote, CircleCheck, CircleX, DoorOpen, FilePen, FileText, Hourglass } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import type { RouteLocationRaw } from 'vue-router'

import StatCard from '@/components/StatCard.vue'
import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { formatMoney, formatNumber } from '@/lib/format'
import { EXPIRING_WITHIN_DAYS, getLeaseStats, getOccupancyRate, leaseKeys } from '../api'

/**
 * The agency's leases at a glance (GET /leases/stats), whatever the list's
 * filters. "View details" filters the list. No history, so no change vs last
 * month. Pending and cancelled counts are not in the API yet (request #12).
 * Occupancy is by unit and comes from the KPI dashboard, not the lease counts.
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
  id: 'total' | 'active' | 'expiring' | 'draft' | 'terminated' | 'monthlyRent' | 'occupancy'
  icon: Component
  /** Where "view details" goes. */
  to: RouteLocationRaw
}

const leases = (query: Record<string, string> = {}) => ({ name: 'agency.leases', query })
const KPIS: Kpi[] = [
  { id: 'total', icon: FileText, to: leases() },
  { id: 'active', icon: CircleCheck, to: leases({ status: 'active' }) },
  { id: 'expiring', icon: Hourglass, to: leases({ expiring: '1' }) },
  { id: 'draft', icon: FilePen, to: leases({ status: 'draft' }) },
  { id: 'terminated', icon: CircleX, to: leases({ status: 'terminated' }) },
  { id: 'monthlyRent', icon: Banknote, to: leases({ status: 'active' }) },
  { id: 'occupancy', icon: DoorOpen, to: { name: 'agency.properties' } },
]

const occupancy = useQuery({
  queryKey: leaseKeys.occupancy(),
  queryFn: ({ signal }) => getOccupancyRate(signal),
})

/** "—" while loading, when the counts could not be loaded, or without the currency. */
const value = computed(() => (kpi: Kpi) => {
  if (kpi.id === 'occupancy') {
    const rate = occupancy.data.value
    return typeof rate === 'number'
      ? `${formatNumber(Math.round(rate * 10) / 10, locale.value)}%`
      : '—'
  }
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
    case 'terminated':
      return formatNumber(stats.terminated, locale.value)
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
    class="grid grid-cols-2 gap-3 lg:grid-cols-4"
    :aria-label="t('leases.kpi.label')"
    data-testid="lease-kpis"
  >
    <StatCard
      v-for="kpi in KPIS"
      :key="kpi.id"
      :label="label(kpi)"
      :value="value(kpi)"
      :icon="kpi.icon"
      :data-testid="`lease-kpi-${kpi.id}`"
      :link-text="t('leases.kpi.viewDetails')"
      :to="kpi.to"
      :link-label="t('leases.kpi.viewDetailsOf', { label: label(kpi) })"
    />
  </section>
</template>
