<script setup lang="ts">
import { computed } from 'vue'
import { CircleCheck } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { formatDate, formatMoney, formatNumber, formatPercent, type Money } from '@/lib/format'
import type { ApiProperty } from '../../types'
import type { OccupancyView } from '../occupancy'
import { Card } from '@/components/ui/card'

/**
 * The property's four figures, as compact cards (the mockup).
 * - Occupancy: from GET /properties/{id}/units/stats (rented units out of the
 *   units that can be let); the page resolves it (detail/occupancy.ts).
 * - Maintenance: the property's maintenance and repair expenses (the page
 *   loads them); "—" for a user who cannot see expenses.
 * - Last inspection: the property's date, or "Never".
 * Rent collected is not here: there is no per-property figure in the API yet.
 * No card shows a change vs last month: the API keeps no history.
 */
const props = defineProps<{
  property: ApiProperty
  /** What the Occupancy card shows (detail/usePropertyOccupancy.ts). */
  occupancy: OccupancyView
  /** undefined while loading, null when not available to this user. */
  maintenance?: Money | null
}>()

const { t, locale } = useI18n()

/** "3 of 4 units let", only when the API's own counts are behind the figure. */
const occupancyHint = computed(() => {
  const { basis, rented, lettable } = props.occupancy
  if (basis !== 'api' || lettable === undefined) return ''
  return lettable === 0
    ? t('properties.detail.kpi.occupancyNone')
    : t('properties.detail.kpi.occupancyHint', {
        rented: formatNumber(rented ?? 0, locale.value),
        lettable: formatNumber(lettable, locale.value),
      })
})

const cards = computed(() => [
  {
    id: 'occupancy',
    value:
      props.occupancy.percent === null ? '—' : formatPercent(props.occupancy.percent, locale.value),
    hint: occupancyHint.value,
  },
  {
    id: 'maintenance',
    value: props.maintenance ? formatMoney(props.maintenance, locale.value) : '—',
    hint: '',
  },
  {
    id: 'lastInspection',
    value: props.property.last_inspection_at
      ? formatDate(props.property.last_inspection_at, locale.value)
      : t('properties.detail.kpi.never'),
    hint: '',
  },
])
</script>

<template>
  <section
    class="grid grid-cols-2 gap-3 md:grid-cols-3"
    :aria-label="t('properties.detail.kpi.label')"
    data-testid="property-kpis"
  >
    <Card
      v-for="card in cards"
      :key="card.id"
      class="flex min-w-0 flex-col gap-2 px-3 py-3.5"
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
      <p
        v-if="card.hint"
        class="truncate text-xs text-muted-foreground"
        :title="card.hint"
        :data-testid="`kpi-${card.id}-hint`"
      >
        {{ card.hint }}
      </p>
    </Card>
  </section>
</template>
