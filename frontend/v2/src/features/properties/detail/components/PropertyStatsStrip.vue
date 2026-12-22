<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { ChevronLeft, ChevronRight } from '@lucide/vue'
import { useScroll } from '@vueuse/core'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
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
    {
      id: 'ownershipModel',
      value: props.property.is_multi_unit
        ? enumLabel('ownershipModels', props.property.ownership_model ?? undefined)
        : null,
    },
    { id: 'furnishing', value: enumLabel('furnishing', c?.furnishing) },
    { id: 'condition', value: enumLabel('condition', c?.condition) },
  ]
  return all.filter((stat): stat is { id: string; value: string } => !!stat.value)
})

/** About two tiles per click. */
const STEP = 240
const scrollBy = (direction: 1 | -1) => {
  x.value = Math.max(0, x.value + direction * STEP)
}
</script>

<template>
  <section class="relative" :aria-label="t('properties.detail.stats.label')">
    <ul
      ref="strip"
      class="flex gap-2 overflow-x-auto scroll-smooth p-px motion-reduce:scroll-auto [scrollbar-width:none]"
      data-testid="property-stats"
    >
      <li
        v-for="stat in stats"
        :key="stat.id"
        class="grid min-w-22 flex-[1_0_auto] justify-items-center gap-1.5 rounded-lg border bg-background px-3 py-3 text-center shadow-xs dark:border-input dark:bg-input/30"
      >
        <span class="text-xs whitespace-nowrap text-muted-foreground">{{
          t(`properties.detail.stats.${stat.id}`)
        }}</span>
        <span class="text-base font-medium whitespace-nowrap tabular-nums">{{ stat.value }}</span>
      </li>
    </ul>
    <!-- Arrows over a fade of the page background, each only when there is more that way. -->
    <div
      v-if="!arrivedState.left"
      class="pointer-events-none absolute inset-y-0 left-0 flex w-16 items-center bg-linear-to-r from-background via-background/80 to-transparent"
    >
      <Button
        variant="outline"
        size="icon-lg"
        class="pointer-events-auto rounded-full text-primary shadow-sm hover:bg-primary/10 hover:text-primary"
        :aria-label="t('properties.detail.stats.previous')"
        data-testid="stats-previous"
        @click="scrollBy(-1)"
      >
        <ChevronLeft aria-hidden="true" />
      </Button>
    </div>
    <div
      v-if="!arrivedState.right"
      class="pointer-events-none absolute inset-y-0 right-0 flex w-16 items-center justify-end bg-linear-to-l from-background via-background/80 to-transparent"
    >
      <Button
        variant="outline"
        size="icon-lg"
        class="pointer-events-auto rounded-full text-primary shadow-sm hover:bg-primary/10 hover:text-primary"
        :aria-label="t('properties.detail.stats.more')"
        data-testid="stats-next"
        @click="scrollBy(1)"
      >
        <ChevronRight aria-hidden="true" />
      </Button>
    </div>
  </section>
</template>
