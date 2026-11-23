<!--
  OccupancyDonut — portfolio ring for the Dashboard portfolio card.

  A segmented ring over a gray track: each managed-unit bucket (occupied,
  reserved, maintenance, vacant, other) is drawn as its own arc, proportional
  to Total and colored to match its legend row — so the ring and the legend
  tell the same story and the slices sum to Total. The center shows the
  authoritative occupancy label (occupied / total).
-->
<template>
  <div class="flex items-center gap-6">
    <div class="relative shrink-0" :style="{ width: `${size}px`, height: `${size}px` }">
      <svg :width="size" :height="size" :viewBox="`0 0 ${size} ${size}`" class="-rotate-90" aria-hidden="true">
        <circle :cx="size / 2" :cy="size / 2" :r="radius" fill="none" stroke="#e5e7eb" :stroke-width="stroke" />
        <circle
          v-for="seg in ringSegments"
          :key="seg.key"
          :cx="size / 2" :cy="size / 2" :r="radius" fill="none"
          :stroke="seg.color" :stroke-width="stroke"
          :stroke-dasharray="seg.dash"
          :stroke-dashoffset="seg.offset"
          stroke-linecap="butt"
        />
      </svg>
      <div class="absolute inset-0 flex flex-col items-center justify-center">
        <span class="text-xl font-bold text-gray-900 tabular-nums tracking-tight leading-none">{{ occupancyLabel }}</span>
        <span class="mt-0.5 text-[10px] uppercase tracking-wide text-gray-400">{{ t('home.overview.portfolio.occupancy') }}</span>
      </div>
    </div>

    <ul class="space-y-2 text-sm flex-1 min-w-0">
      <li v-for="row in legendRows" :key="row.key">
        <component
          :is="row.status ? 'router-link' : 'div'"
          :to="row.status ? { name: 'units-list', query: { status: row.status } } : undefined"
          class="group flex items-center justify-between gap-3 -mx-1 px-1 py-0.5 rounded"
          :class="row.status ? 'hover:bg-gray-50 cursor-pointer' : ''"
          :data-testid="`occupancy-legend-${row.key}`"
        >
          <span class="flex items-center gap-2 text-gray-600">
            <span class="w-2.5 h-2.5 rounded-full shrink-0" :style="{ backgroundColor: row.color }" aria-hidden="true" />
            {{ row.label }}
          </span>
          <span class="font-semibold text-gray-900 tabular-nums">{{ row.value }}</span>
        </component>
      </li>
      <li class="flex items-center justify-between gap-3 border-t border-gray-100 pt-2.5 mt-1">
        <span class="flex items-center gap-2 text-gray-500 font-medium">
          <BuildingOffice2Icon class="w-4 h-4 text-gray-400 shrink-0" aria-hidden="true" />
          {{ t('home.overview.portfolio.totalUnits') }}
        </span>
        <span class="font-semibold text-gray-900 tabular-nums">{{ totalCount }}</span>
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { BuildingOffice2Icon } from '@heroicons/vue/24/outline'

const props = withDefaults(
  defineProps<{
    /** Every managed unit — the occupancy denominator. */
    total: number
    /** Occupied units (the occupancy numerator). */
    rented: number
    /** Available / vacant units. */
    vacant: number
    /** Units under maintenance/renovation. */
    maintenance?: number
    /** Units with a draft/pending lease (reserved) — committed, not yet active. */
    reserved?: number
    /** Authoritative occupancy label for the center (e.g. "78.4%"). */
    centerLabel?: string
    size?: number
    stroke?: number
  }>(),
  { maintenance: 0, reserved: 0, size: 112, stroke: 14 }
)

const { t } = useI18n()

const size = computed(() => props.size)
const stroke = computed(() => props.stroke)
const radius = computed(() => (props.size - props.stroke) / 2)
const circumference = computed(() => 2 * Math.PI * radius.value)

const occupied = computed(() => Math.max(0, props.rented))
const vacantCount = computed(() => Math.max(0, props.vacant))
const maintenanceCount = computed(() => Math.max(0, props.maintenance ?? 0))
const reservedCount = computed(() => Math.max(0, props.reserved ?? 0))
const totalCount = computed(() =>
  Math.max(props.total || 0, occupied.value + vacantCount.value + maintenanceCount.value + reservedCount.value)
)
// Units in any remaining status (owner-occupied, inactive, …) so the parts sum to Total.
const otherCount = computed(() =>
  Math.max(0, totalCount.value - occupied.value - vacantCount.value - maintenanceCount.value - reservedCount.value)
)

// Legend rows. A `status` makes the row a drill-down link to the units list
// (GET /units?status=); "Other" aggregates several statuses, so it isn't linked.
const legendRows = computed(() =>
  [
    { key: 'occupied', label: t('home.overview.portfolio.occupiedUnits'), value: occupied.value, color: '#22c55e', status: 'rented', always: true },
    { key: 'vacant', label: t('home.overview.portfolio.vacantUnits'), value: vacantCount.value, color: '#d1d5db', status: 'available', always: true },
    { key: 'reserved', label: t('home.overview.portfolio.reservedUnits'), value: reservedCount.value, color: '#818cf8', status: 'reserved', always: false },
    { key: 'maintenance', label: t('home.overview.portfolio.maintenance'), value: maintenanceCount.value, color: '#fbbf24', status: 'maintenance', always: false },
    { key: 'other', label: t('home.overview.portfolio.other'), value: otherCount.value, color: '#e5e7eb', status: null as string | null, always: false }
  ].filter((r) => r.always || r.value > 0)
)

// Proportional ring segments, drawn clockwise from the top in legend order, so
// the ring mirrors the legend and every bucket (not just occupancy) is visible.
const ringSegments = computed(() => {
  const circ = circumference.value
  const denom = totalCount.value || 1
  const parts = [
    { key: 'occupied', value: occupied.value, color: '#22c55e' },
    { key: 'reserved', value: reservedCount.value, color: '#818cf8' },
    { key: 'maintenance', value: maintenanceCount.value, color: '#fbbf24' },
    { key: 'vacant', value: vacantCount.value, color: '#d1d5db' },
    { key: 'other', value: otherCount.value, color: '#e5e7eb' }
  ].filter((p) => p.value > 0)
  let acc = 0
  return parts.map((p) => {
    const len = (p.value / denom) * circ
    const seg = { key: p.key, color: p.color, dash: `${len} ${circ - len}`, offset: -acc }
    acc += len
    return seg
  })
})
const occupancyLabel = computed(() => {
  if (props.centerLabel) return props.centerLabel
  if (totalCount.value === 0) return '—'
  return `${Math.round((occupied.value / totalCount.value) * 100)}%`
})
</script>
