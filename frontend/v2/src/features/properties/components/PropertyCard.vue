<script setup lang="ts">
import { computed, ref, useId } from 'vue'
import {
  Bath,
  BedDouble,
  Building2,
  Check,
  ChevronDown,
  Eye,
  MapPin,
  Pencil,
  Ruler,
  Star,
} from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import CopyChip from '@/components/CopyChip.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/features/auth/store'
import { initials } from '@/features/owners/display'
import { formatMoney, formatNumber, formatRelativeTime } from '@/lib/format'
import {
  propertyAddress,
  statusVariant,
  typeVariant,
  unitSummary,
  type UnitSummary,
} from '../display'
import { placeholderActivity } from '../placeholders'
import type { ApiProperty } from '../types'
import PropertyUnitsTable from './PropertyUnitsTable.vue'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'

/** One property on the list: identity, characteristics, activity and actions. */
const props = defineProps<{
  property: ApiProperty
  /** Undefined while unknown; see ownerLoading. */
  ownerName?: string
  ownerLoading?: boolean
}>()

const { t, te, locale } = useI18n()
const auth = useAuthStore()
const canEdit = computed(() => auth.can('properties:update'))

/** A label for a known enum value, or the raw value for one the app does not know yet. */
const label = (group: 'types' | 'statuses', value: string) =>
  te(`properties.${group}.${value}`) ? t(`properties.${group}.${value}`) : value

const address = computed(() => propertyAddress(props.property))
const units = computed(() => props.property.units ?? null)
const open = ref(false)
const unitsId = useId()
const summary = computed(() => (units.value ? unitSummary(units.value) : null))

/** "5 units · 4 occupied · 1 under renovation": the total, then every non-zero group. */
const summaryText = computed(() => {
  const count = summary.value?.total ?? props.property.total_units
  if (count == null) return null
  const parts = [t('properties.card.unitCount', count)]
  const groups: (keyof UnitSummary)[] = [
    'occupied',
    'available',
    'reserved',
    'renovation',
    'maintenance',
  ]
  for (const group of groups) {
    const n = summary.value?.[group] ?? 0
    if (n > 0) parts.push(t(`properties.card.${group}`, { count: n }))
  }
  return parts.join(' · ')
})

const facts = computed(() => {
  const c = props.property.characteristics
  return [
    c?.total_area > 0 && {
      id: 'area',
      icon: Ruler,
      text: t('properties.card.area', { value: formatNumber(c.total_area, locale.value) }),
    },
    c?.bedrooms > 0 && {
      id: 'bedrooms',
      icon: BedDouble,
      text: t('properties.card.bedrooms', c.bedrooms),
    },
    c?.bathrooms > 0 && {
      id: 'bathrooms',
      icon: Bath,
      text: t('properties.card.bathrooms', c.bathrooms),
    },
  ].filter((fact) => !!fact)
})

// PLACEHOLDER: rent collected and open repairs (placeholders.ts).
const activity = computed(() => placeholderActivity(props.property.id))
const inspected = computed(() =>
  props.property.last_inspection_at
    ? formatRelativeTime(props.property.last_inspection_at, locale.value)
    : t('properties.card.neverInspected'),
)
</script>

<template>
  <article
    class="grid gap-x-6 gap-y-4 py-5 lg:grid-cols-[minmax(0,1fr)_10rem_17rem_auto] lg:items-start"
    data-testid="property-card"
  >
    <div class="flex min-w-0 gap-3">
      <span
        class="flex size-10 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary"
        aria-hidden="true"
      >
        <Building2 class="size-5" />
      </span>

      <div class="grid min-w-0 gap-1.5">
        <div class="flex flex-wrap items-center gap-2">
          <h2 class="truncate text-base font-medium" :title="property.title">
            <RouterLink
              :to="{ name: 'agency.properties.view', params: { id: property.id } }"
              class="rounded-sm hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
              >{{ property.title }}</RouterLink
            >
          </h2>
          <CopyChip v-if="property.property_code" :value="property.property_code" />
          <Badge :variant="typeVariant(property.property_type)">
            {{ label('types', property.property_type) }}
          </Badge>
          <Badge :variant="statusVariant(property.property_status)" data-testid="property-status">
            {{ label('statuses', property.property_status) }}
          </Badge>
        </div>

        <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-muted-foreground">
          <span v-if="address" class="inline-flex min-w-0 items-center gap-1.5">
            <MapPin class="size-4 shrink-0" aria-hidden="true" />
            <span class="truncate">{{ address }}</span>
          </span>
          <span class="inline-flex items-center gap-1.5" data-testid="property-owner">
            <template v-if="ownerName">
              <Avatar class="size-5 after:border-0" aria-hidden="true"
                ><AvatarFallback class="text-[0.625rem] font-semibold text-foreground">{{
                  initials(ownerName)
                }}</AvatarFallback></Avatar
              >
              {{ t('properties.card.owner', { name: ownerName }) }}
            </template>
            <Skeleton v-else-if="ownerLoading" class="h-4 w-32" />
            <template v-else>{{ t('properties.card.ownerUnknown') }}</template>
          </span>
        </div>

        <!-- Units: expandable when the response carried them (not with a search). -->
        <Button
          v-if="units && units.length > 0"
          variant="ghost"
          class="mt-1 -ml-1.5 h-auto items-start justify-self-start px-1.5 py-0.5 text-left text-[0.9375rem] font-normal whitespace-normal"
          :aria-expanded="open"
          :aria-controls="unitsId"
          data-testid="property-units-toggle"
          @click="open = !open"
        >
          <ChevronDown
            class="mt-1 size-4 shrink-0 transition-transform"
            :class="open && 'rotate-180'"
            aria-hidden="true"
          />
          <span>
            <span class="font-medium">{{ t('properties.card.units') }}</span>
            <span class="text-muted-foreground"> – {{ summaryText }}</span>
          </span>
        </Button>
        <p v-else-if="summaryText" class="mt-1 text-[0.9375rem]">
          <span class="font-medium">{{ t('properties.card.units') }}</span>
          <span class="text-muted-foreground"> – {{ summaryText }}</span>
        </p>
      </div>
    </div>

    <ul class="grid content-start gap-2 text-sm" :aria-label="t('properties.card.facts')">
      <li v-for="fact in facts" :key="fact.id" class="flex items-center gap-2">
        <component :is="fact.icon" class="size-4 text-muted-foreground" aria-hidden="true" />
        {{ fact.text }}
      </li>
      <li v-if="facts.length === 0" class="text-muted-foreground">—</li>
    </ul>

    <dl class="grid content-start gap-2 text-sm" :aria-label="t('properties.card.activity')">
      <div class="flex flex-wrap items-center gap-x-2">
        <dt class="inline-flex items-center gap-2 text-muted-foreground">
          <Check class="size-4 text-success" aria-hidden="true" />
          {{ t('properties.card.rentCollected') }}
        </dt>
        <dd class="font-medium tabular-nums">{{ formatMoney(activity.rentCollected, locale) }}</dd>
      </div>
      <div class="flex flex-wrap items-center gap-x-2">
        <dt class="inline-flex items-center gap-2 text-muted-foreground">
          <Check class="size-4 text-success" aria-hidden="true" />
          {{ t('properties.card.openRepairs') }}
        </dt>
        <dd class="font-medium tabular-nums" :class="activity.openRepairs > 0 && 'text-warning'">
          {{ formatNumber(activity.openRepairs, locale) }}
        </dd>
      </div>
      <div class="flex flex-wrap items-center gap-x-2">
        <dt class="inline-flex items-center gap-2 text-muted-foreground">
          <Check class="size-4 text-success" aria-hidden="true" />
          {{ t('properties.card.lastInspection') }}
        </dt>
        <dd class="font-medium" data-testid="property-inspection">{{ inspected }}</dd>
      </div>
    </dl>

    <div
      class="flex items-start gap-1.5 lg:h-full lg:border-l lg:pl-4"
      role="group"
      :aria-label="t('properties.card.actions', { name: property.title })"
    >
      <Button
        v-if="canEdit"
        variant="outline"
        size="icon-sm"
        as-child
        :aria-label="t('properties.card.edit', { name: property.title })"
      >
        <RouterLink
          :to="{ name: 'agency.properties.edit', params: { id: property.id } }"
          data-testid="edit-property"
        >
          <Pencil />
        </RouterLink>
      </Button>
      <Button
        variant="outline"
        size="icon-sm"
        as-child
        :aria-label="t('properties.card.view', { name: property.title })"
      >
        <RouterLink
          :to="{ name: 'agency.properties.view', params: { id: property.id } }"
          data-testid="view-property"
        >
          <Eye />
        </RouterLink>
      </Button>
      <!-- PLACEHOLDER: favourites are not built yet. -->
      <Button
        variant="outline"
        size="icon-sm"
        disabled
        :aria-label="t('properties.card.favourite', { name: property.title })"
      >
        <Star />
      </Button>
    </div>

    <div v-if="open && units" :id="unitsId" class="lg:col-span-4" data-testid="property-units">
      <PropertyUnitsTable :property-id="property.id" :units="units" />
    </div>
  </article>
</template>
