<script setup lang="ts">
import { computed } from 'vue'
import { CircleCheck, FileText, ScanSearch, Users } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { Skeleton } from '@/components/ui/skeleton'
import { formatNumber } from '@/lib/format'
import { COUNT_CAP, getProspectStats, prospectKeys } from '../api'

/**
 * Prospects at a glance, as in the old app: how many in all, how many have
 * applied and wait for a decision (applied or in vetting), approved, in vetting. Counts for
 * the whole agency, not the page shown. Hidden if they can't be loaded: the
 * list below still works.
 */
const { t, locale } = useI18n()

const stats = useQuery({
  queryKey: prospectKeys.stats(),
  queryFn: ({ signal }) => getProspectStats(signal),
})

const count = (n: number) =>
  n >= COUNT_CAP ? `${formatNumber(COUNT_CAP, locale.value)}+` : formatNumber(n, locale.value)

const cards = computed(() => {
  const s = stats.data.value
  if (!s) return []
  return [
    {
      id: 'total',
      label: t('prospects.kpis.total'),
      value: formatNumber(s.total, locale.value),
      icon: Users,
    },
    {
      id: 'applicants',
      label: t('prospects.kpis.applicants'),
      // As in the old app: everyone who applied and is not decided yet.
      value: count(s.byStatus.applicant + s.byStatus.in_vetting),
      icon: FileText,
    },
    {
      id: 'approved',
      label: t('prospects.kpis.approved'),
      value: count(s.byStatus.approved),
      icon: CircleCheck,
    },
    {
      id: 'vetting',
      label: t('prospects.kpis.vetting'),
      value: count(s.byStatus.in_vetting),
      icon: ScanSearch,
    },
  ]
})
</script>

<template>
  <div v-if="stats.isPending.value" class="grid grid-cols-2 gap-3 lg:grid-cols-4" aria-busy="true">
    <Skeleton v-for="n in 4" :key="n" class="h-[88px] rounded-xl" />
  </div>
  <section
    v-else-if="cards.length"
    class="grid grid-cols-2 gap-3 lg:grid-cols-4"
    :aria-label="t('prospects.kpis.label')"
    data-testid="prospect-kpis"
  >
    <StatCard
      v-for="card in cards"
      :key="card.id"
      :label="card.label"
      :value="card.value"
      :icon="card.icon"
      :data-testid="`prospect-kpi-${card.id}`"
    />
  </section>
</template>
