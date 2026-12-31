<script setup lang="ts">
import { computed } from 'vue'
import { Building2, DoorOpen, FileText, Percent, Users } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import type { RouteLocationRaw } from 'vue-router'

import StatCard from '@/components/StatCard.vue'
import { formatNumber, formatPercentChange } from '@/lib/format'
import { useCanOpen } from '../composables/useCanOpen'
import { changeOf, clampRate } from '../display'
import type { Overview } from '../types'

const props = defineProps<{ overview?: Overview; loading?: boolean }>()

const { t, locale } = useI18n()
const canOpen = useCanOpen()

const oneDecimal = (value: number, options: Intl.NumberFormatOptions = {}) =>
  new Intl.NumberFormat(locale.value, { maximumFractionDigits: 1, ...options }).format(value)

const cards = computed(() => {
  const data = props.overview
  const card = (
    id: 'owners' | 'properties' | 'units' | 'leases' | 'occupancy',
    icon: typeof Users,
    trend: string,
    current: number,
    to: RouteLocationRaw,
  ) => {
    const points = id === 'occupancy'
    const change = data ? changeOf(data.trends[trend], current, points) : undefined
    return {
      id,
      icon,
      label: t(`dashboard.kpi.${id}`),
      value: !data
        ? '—'
        : points
          ? oneDecimal(clampRate(current) / 100, { style: 'percent' })
          : formatNumber(current, locale.value),
      change: change && {
        direction: change.direction,
        text: points
          ? t('dashboard.kpi.points', {
              value: oneDecimal(change.value, { signDisplay: 'exceptZero' }),
            })
          : formatPercentChange(change.value, locale.value),
      },
      to: canOpen(to) ? to : undefined,
    }
  }
  return [
    card('owners', Users, 'active_owners', data?.kpis.active_owners ?? 0, {
      name: 'agency.owners',
      query: { status: 'active' },
    }),
    card('properties', Building2, 'managed_properties', data?.kpis.managed_properties ?? 0, {
      name: 'agency.properties',
    }),
    card('units', DoorOpen, 'total_units', data?.portfolio.total ?? 0, {
      name: 'agency.properties',
    }),
    card('leases', FileText, 'active_leases', data?.kpis.active_leases ?? 0, {
      name: 'agency.leases',
      query: { status: 'active' },
    }),
    card('occupancy', Percent, 'occupancy_rate', data?.kpis.occupancy_rate ?? 0, {
      name: 'agency.properties',
    }),
  ]
})
</script>

<template>
  <div class="grid grid-cols-2 gap-3 @3xl:grid-cols-3 @5xl:grid-cols-5">
    <StatCard
      v-for="card in cards"
      :key="card.id"
      class="last:col-span-2 @3xl:last:col-span-1"
      :label="card.label"
      :value="card.value"
      :icon="card.icon"
      :change="card.change"
      :change-label="t('dashboard.kpi.vsLastMonth')"
      :link-text="card.to ? t('dashboard.viewDetails') : undefined"
      :link-label="t('dashboard.viewDetailsOf', { name: card.label })"
      :to="card.to"
      :loading="loading"
      :value-testid="`kpi-${card.id}`"
    />
  </div>
</template>
