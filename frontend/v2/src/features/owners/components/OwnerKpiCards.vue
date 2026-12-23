<script setup lang="ts">
import { computed, type Component } from 'vue'
import { Building2, CircleCheck, ClipboardList, UserRound } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { formatNumber, formatPercentChange } from '@/lib/format'
import { getOwnerStats, ownerKeys } from '../api'
import { ownerKpis, type OwnerKpi } from '../stats'

/**
 * The agency's owners by status and type (GET /owners/stats), whatever the
 * list's filters. "—" while loading or when the counts could not be loaded;
 * the change vs last month shows only when the server could work it out.
 */
const { t, locale } = useI18n()

const { data, isError } = useQuery({
  queryKey: ownerKeys.stats(),
  queryFn: ({ signal }) => getOwnerStats(signal),
})

const ICONS: Record<OwnerKpi['id'], Component> = {
  total: ClipboardList,
  active: CircleCheck,
  individual: UserRound,
  corporate: Building2,
}

const kpis = computed(() => (data.value && !isError.value ? ownerKpis(data.value) : null))
const IDS: OwnerKpi['id'][] = ['total', 'active', 'individual', 'corporate']

/**
 * The list filter behind each card. "Corporate" has none: it counts four owner
 * types and GET /owners filters on one type only.
 */
const FILTERS: Partial<Record<OwnerKpi['id'], Record<string, string>>> = {
  total: {},
  active: { status: 'active' },
  individual: { type: 'individual' },
}

const direction = (change: number) => (change > 0 ? 'up' : change < 0 ? 'down' : 'flat')
</script>

<template>
  <section
    class="grid grid-cols-2 gap-3 lg:grid-cols-4"
    :aria-label="t('owners.kpi.label')"
    data-testid="owner-kpis"
  >
    <StatCard
      v-for="id in IDS"
      :key="id"
      :label="t(`owners.kpi.${id}`)"
      :value="kpis ? formatNumber(kpis[id].value, locale) : '—'"
      :icon="ICONS[id]"
      :change="
        kpis && kpis[id].change !== null
          ? {
              text: formatPercentChange(kpis[id].change, locale),
              direction: direction(kpis[id].change),
            }
          : undefined
      "
      :change-label="t('owners.kpi.vsLastMonth')"
      :data-testid="`owner-kpi-${id}`"
      :link-text="t('owners.kpi.viewDetails')"
      :to="FILTERS[id] && { name: 'agency.owners', query: FILTERS[id] }"
      :link-label="t('owners.kpi.viewDetailsOf', { label: t(`owners.kpi.${id}`) })"
    />
  </section>
</template>
