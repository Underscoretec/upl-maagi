<script setup lang="ts">
import type { Component } from 'vue'
import {
  ArrowUpRight,
  CircleCheck,
  CircleDashed,
  ClipboardList,
  DoorOpen,
  Wrench,
} from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { formatNumber, formatPercentChange } from '@/lib/format'
import { PLACEHOLDER_KPIS, type PropertyKpi } from '../placeholders'

// PLACEHOLDER: the numbers come from placeholders.ts until a property statistics endpoint exists.
const { t, locale } = useI18n()

const ICONS: Record<PropertyKpi['id'], Component> = {
  total: ClipboardList,
  fullyRented: CircleCheck,
  partiallyRented: CircleDashed,
  available: DoorOpen,
  maintenance: Wrench,
}

const direction = (change: number) => (change > 0 ? 'up' : change < 0 ? 'down' : 'flat')
</script>

<template>
  <section
    class="grid grid-cols-2 gap-3 md:grid-cols-3 lg:grid-cols-5"
    :aria-label="t('properties.kpi.label')"
  >
    <StatCard
      v-for="kpi in PLACEHOLDER_KPIS"
      :key="kpi.id"
      class="last:col-span-2 md:last:col-span-1"
      :label="t(`properties.kpi.${kpi.id}`)"
      :value="formatNumber(kpi.value, locale)"
      :icon="ICONS[kpi.id]"
      :change="{ text: formatPercentChange(kpi.change, locale), direction: direction(kpi.change) }"
      :change-label="t('properties.kpi.vsLastMonth')"
    >
      <template #action>
        <!-- No details page yet. -->
        <span
          class="inline-flex items-center gap-0.5 text-muted-foreground/70"
          :title="t('common.comingSoon')"
        >
          {{ t('properties.kpi.viewDetails') }}
          <ArrowUpRight class="size-3" aria-hidden="true" />
        </span>
      </template>
    </StatCard>
  </section>
</template>
