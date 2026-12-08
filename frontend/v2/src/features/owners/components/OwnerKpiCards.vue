<script setup lang="ts">
import type { Component } from 'vue'
import { ArrowUpRight, Building2, CircleCheck, ClipboardList, UserRound } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { formatNumber, formatPercentChange } from '@/lib/format'
import { PLACEHOLDER_KPIS, type OwnerKpi } from '../placeholders'

// PLACEHOLDER: the numbers come from placeholders.ts until an owner statistics endpoint exists.
const { t, locale } = useI18n()

const ICONS: Record<OwnerKpi['id'], Component> = {
  total: ClipboardList,
  active: CircleCheck,
  individual: UserRound,
  corporate: Building2,
}

const direction = (change: number) => (change > 0 ? 'up' : change < 0 ? 'down' : 'flat')
</script>

<template>
  <section class="grid grid-cols-2 gap-3 lg:grid-cols-4" :aria-label="t('owners.kpi.label')">
    <StatCard
      v-for="kpi in PLACEHOLDER_KPIS"
      :key="kpi.id"
      :label="t(`owners.kpi.${kpi.id}`)"
      :value="formatNumber(kpi.value, locale)"
      :icon="ICONS[kpi.id]"
      :change="{ text: formatPercentChange(kpi.change, locale), direction: direction(kpi.change) }"
      :change-label="t('owners.kpi.vsLastMonth')"
    >
      <template #action>
        <!-- No details page yet. -->
        <span
          class="inline-flex items-center gap-0.5 text-muted-foreground/70"
          :title="t('common.comingSoon')"
        >
          {{ t('owners.kpi.viewDetails') }}
          <ArrowUpRight class="size-3" aria-hidden="true" />
        </span>
      </template>
    </StatCard>
  </section>
</template>
