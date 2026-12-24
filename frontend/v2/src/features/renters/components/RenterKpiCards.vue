<script setup lang="ts">
import { computed, type Component } from 'vue'
import { Banknote, CircleAlert, CircleCheck, UsersRound } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import type { RouteLocationRaw } from 'vue-router'

import StatCard from '@/components/StatCard.vue'
import { formatMoney, formatNumber } from '@/lib/format'
import type { ApiRenterSummary } from '../types'

/** The agency's renters at a glance: the list's `summary`, whatever the filters. */
const props = defineProps<{ summary?: ApiRenterSummary }>()

const { t, locale } = useI18n()

interface Kpi {
  id: string
  label: string
  value: string
  icon: Component
  hint?: string
  to?: RouteLocationRaw
}

const cards = computed<Kpi[]>(() => {
  const s = props.summary
  const count = (n?: number) => (n === undefined ? '—' : formatNumber(n, locale.value))
  return [
    {
      id: 'total',
      label: t('renters.kpi.total'),
      value: count(s?.total_renters),
      icon: UsersRound,
      hint: s
        ? t('renters.kpi.inactive', {
            count: count(Math.max(0, s.total_renters - s.active_renters)),
          })
        : undefined,
    },
    {
      id: 'active',
      label: t('renters.kpi.active'),
      value: count(s?.active_renters),
      icon: CircleCheck,
      to: { name: 'agency.renters', query: { status: 'active' } },
    },
    {
      id: 'outstanding',
      label: t('renters.kpi.outstanding'),
      value: count(s?.with_outstanding),
      icon: CircleAlert,
      hint: s?.total_outstanding
        ? t('renters.kpi.due', { amount: formatMoney(s.total_outstanding, locale.value) })
        : undefined,
    },
    {
      id: 'monthlyRent',
      label: t('renters.kpi.monthlyRent'),
      value: s?.total_monthly_rent_active
        ? formatMoney(s.total_monthly_rent_active, locale.value)
        : '—',
      icon: Banknote,
    },
  ]
})
</script>

<template>
  <section
    class="grid grid-cols-2 gap-3 lg:grid-cols-4"
    :aria-label="t('renters.kpi.label')"
    data-testid="renter-kpis"
  >
    <StatCard
      v-for="kpi in cards"
      :key="kpi.id"
      :label="kpi.label"
      :value="kpi.value"
      :icon="kpi.icon"
      :hint="kpi.hint"
      :to="kpi.to"
      :link-text="kpi.to ? t('renters.kpi.view') : undefined"
      :link-label="kpi.to ? t('renters.kpi.viewActive') : undefined"
      :data-testid="`renter-kpi-${kpi.id}`"
    />
  </section>
</template>
