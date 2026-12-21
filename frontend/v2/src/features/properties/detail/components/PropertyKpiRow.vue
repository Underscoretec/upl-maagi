<script setup lang="ts">
import { computed } from 'vue'
import { CircleCheck } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { formatDate, formatMoney, formatPercent, type Money } from '@/lib/format'
import { unitSummary } from '../../display'
import { placeholderActivity } from '../../placeholders'
import type { ApiProperty, ApiUnit } from '../../types'

/**
 * The property's four figures, as compact cards (the mockup).
 * - Occupancy: occupied units over all units; a single unit is occupied when rented.
 * - Maintenance: the property's maintenance and repair expenses (the page
 *   loads them); "—" for a user who cannot see expenses.
 * - Last inspection: the property's date, or "Never".
 * PLACEHOLDER: rent collected has no per-property endpoint; it shows the same
 * invented figure as the list row (placeholders.ts). No card shows a change
 * vs last month: the API keeps no history.
 */
const props = defineProps<{
  property: ApiProperty
  /** A multi-unit property's units; undefined while they load. */
  units?: ApiUnit[]
  /** undefined while loading, null when not available to this user. */
  maintenance?: Money | null
}>()

const { t, locale } = useI18n()

const occupancy = computed(() => {
  if (props.property.is_multi_unit) {
    if (!props.units) return null
    const summary = unitSummary(props.units)
    return summary.total ? (summary.occupied / summary.total) * 100 : 0
  }
  return ['fully_rented', 'rented'].includes(props.property.property_status) ? 100 : 0
})

const cards = computed(() => [
  {
    id: 'rentCollected',
    value: formatMoney(placeholderActivity(props.property.id).rentCollected, locale.value),
  },
  {
    id: 'occupancy',
    value: occupancy.value === null ? '—' : formatPercent(occupancy.value, locale.value),
  },
  {
    id: 'maintenance',
    value: props.maintenance ? formatMoney(props.maintenance, locale.value) : '—',
  },
  {
    id: 'lastInspection',
    value: props.property.last_inspection_at
      ? formatDate(props.property.last_inspection_at, locale.value)
      : t('properties.detail.kpi.never'),
  },
])
</script>

<template>
  <section
    class="grid grid-cols-2 gap-3 md:grid-cols-4"
    :aria-label="t('properties.detail.kpi.label')"
    data-testid="property-kpis"
  >
    <div
      v-for="card in cards"
      :key="card.id"
      class="flex min-w-0 flex-col gap-2 rounded-xl border bg-background px-3 py-3.5 dark:border-input dark:bg-input/30"
      :data-testid="`kpi-${card.id}`"
    >
      <div class="flex items-start justify-between gap-1.5">
        <p
          class="min-w-0 truncate pt-0.5 text-[0.625rem] leading-tight font-medium text-muted-foreground uppercase"
          :title="t(`properties.detail.kpi.${card.id}`)"
        >
          {{ t(`properties.detail.kpi.${card.id}`) }}
        </p>
        <span
          class="flex size-6 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground"
          aria-hidden="true"
        >
          <CircleCheck class="size-3.5" />
        </span>
      </div>
      <p class="truncate text-xl leading-none tabular-nums" :title="card.value">{{ card.value }}</p>
    </div>
  </section>
</template>
