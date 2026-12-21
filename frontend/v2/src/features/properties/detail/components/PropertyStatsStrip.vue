<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { ChevronRight } from '@lucide/vue'
import { useScroll } from '@vueuse/core'
import { useI18n } from 'vue-i18n'

import { formatNumber } from '@/lib/format'
import type { ApiProperty } from '../../types'

/**
 * The characteristics as a row of equal tiles (the mockup's Bed, Bath, Area,
 * Built, Pool…), scrolled sideways with the arrow when they do not fit.
 * Areas are in m², as the API stores them. Optional ones show only when set.
 */
const props = defineProps<{ property: ApiProperty }>()

const { t, te, locale } = useI18n()

const strip = useTemplateRef<HTMLElement>('strip')
const { arrivedState, x } = useScroll(strip)

const stats = computed(() => {
  const c = props.property.characteristics
  const count = (value: number | null | undefined) =>
    value ? formatNumber(value, locale.value) : null
  const area = (value: number | null | undefined) =>
    value
      ? t('properties.detail.stats.squareMetres', { value: formatNumber(value, locale.value) })
      : null
  const enumLabel = (group: string, value: string | undefined) => {
    if (!value) return null
    const key = `properties.detail.${group}.${value}`
    return te(key) ? t(key) : value
  }
  const all: { id: string; value: string | null }[] = [
    { id: 'bedrooms', value: formatNumber(c?.bedrooms ?? 0, locale.value) },
    { id: 'bathrooms', value: formatNumber(c?.bathrooms ?? 0, locale.value) },
    { id: 'area', value: area(c?.total_area) ?? '—' },
    { id: 'landArea', value: area(c?.land_area) },
    { id: 'livingArea', value: area(c?.living_area) },
    // A year is not a quantity: no thousands separator.
    { id: 'yearBuilt', value: c?.year_built ? String(c.year_built) : null },
    { id: 'floors', value: count(c?.floors) },
    { id: 'parking', value: count(c?.parking_spaces) },
    {
      id: 'pool',
      value: c?.features?.has_pool
        ? t('properties.detail.stats.yes')
        : t('properties.detail.stats.no'),
    },
    { id: 'units', value: props.property.is_multi_unit ? count(props.property.total_units) : null },
    { id: 'furnishing', value: enumLabel('furnishing', c?.furnishing) },
    { id: 'condition', value: enumLabel('condition', c?.condition) },
  ]
  return all.filter((stat): stat is { id: string; value: string } => !!stat.value)
})

function scrollRight() {
  x.value += 240
}
</script>

<template>
  <section class="relative" :aria-label="t('properties.detail.stats.label')">
    <ul
      ref="strip"
      class="grid auto-cols-[minmax(5.5rem,1fr)] grid-flow-col gap-2 overflow-x-auto scroll-smooth p-px pr-12 motion-reduce:scroll-auto [scrollbar-width:none]"
      data-testid="property-stats"
    >
      <li
        v-for="stat in stats"
        :key="stat.id"
        class="grid justify-items-center gap-1.5 rounded-lg border bg-background px-2 py-3 text-center shadow-xs dark:border-input dark:bg-input/30"
      >
        <span class="text-xs whitespace-nowrap text-muted-foreground">{{
          t(`properties.detail.stats.${stat.id}`)
        }}</span>
        <span class="text-base font-medium whitespace-nowrap tabular-nums">{{ stat.value }}</span>
      </li>
    </ul>
    <button
      v-if="!arrivedState.right"
      type="button"
      class="absolute top-1/2 right-0 flex size-9 -translate-y-1/2 items-center justify-center rounded-full border bg-primary/10 text-primary shadow-sm backdrop-blur hover:bg-primary/15 focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
      :aria-label="t('properties.detail.stats.more')"
      @click="scrollRight"
    >
      <ChevronRight class="size-4" aria-hidden="true" />
    </button>
  </section>
</template>
