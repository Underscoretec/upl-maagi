<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Building2, MapPin } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import CopyChip from '@/components/CopyChip.vue'
import { Badge } from '@/components/ui/badge'
import { propertyAddress, safeExternalUrl, statusVariant, typeVariant } from '../../display'
import type { ApiProperty } from '../../types'
import { Separator } from '@/components/ui/separator'

/**
 * The page's identity line (the mockup's header): cover photo, title, code,
 * type and status; the address, bedrooms and map link below; whether the
 * property is active on the right.
 */
const props = defineProps<{
  property: ApiProperty
  /** The cover photo's URL; '' while it loads or when there is none. */
  coverUrl: string
}>()

const { t, te } = useI18n()

/** A cover that cannot be loaded leaves the building icon, not a broken image. */
const coverFailed = ref(false)
watch(
  () => props.coverUrl,
  () => (coverFailed.value = false),
)

const label = (group: 'types' | 'statuses', value: string) =>
  te(`properties.${group}.${value}`) ? t(`properties.${group}.${value}`) : value

const address = computed(() => propertyAddress(props.property))
const landmark = computed(() => props.property.landmark?.trim() ?? '')
const tourUrl = computed(() => safeExternalUrl(props.property.virtual_tour_url))
const bedrooms = computed(() => props.property.characteristics?.bedrooms ?? 0)

/** Out of the portfolio (sold, ended, removed) or not published yet (draft): not active. */
const INACTIVE = ['inactive', 'terminated', 'sold', 'draft']
const active = computed(() => !INACTIVE.includes(props.property.property_status))

/** Coordinates are numbers from the API, so the link cannot carry anything else. */
const mapUrl = computed(() => {
  const gps = props.property.gps
  if (!gps || !Number.isFinite(gps.latitude) || !Number.isFinite(gps.longitude)) return null
  return `https://www.google.com/maps/search/?api=1&query=${gps.latitude},${gps.longitude}`
})
</script>

<template>
  <header class="flex items-start justify-between gap-4" data-testid="property-detail-header">
    <div class="flex min-w-0 items-center gap-3">
      <span
        class="flex size-11 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-primary/10 text-primary"
      >
        <img
          v-if="coverUrl && !coverFailed"
          :src="coverUrl"
          alt=""
          width="44"
          height="44"
          class="size-full object-cover"
          @error="coverFailed = true"
        />
        <Building2 v-else class="size-5" aria-hidden="true" />
      </span>

      <div class="grid min-w-0 gap-1">
        <div class="flex flex-wrap items-center gap-2">
          <h1 class="truncate text-base font-semibold" :title="property.title">
            {{ property.title }}
          </h1>
          <CopyChip v-if="property.property_code" :value="property.property_code" />
          <Badge :variant="typeVariant(property.property_type)">
            {{ label('types', property.property_type) }}
          </Badge>
          <Badge :variant="statusVariant(property.property_status)" data-testid="property-status">
            {{ label('statuses', property.property_status) }}
          </Badge>
        </div>

        <p class="flex flex-wrap items-center gap-x-2.5 gap-y-1 text-xs text-muted-foreground">
          <span v-if="address" class="inline-flex min-w-0 items-center gap-1.5">
            <MapPin class="size-3.5 shrink-0" aria-hidden="true" />
            <span>{{ address }}</span>
          </span>
          <span v-if="landmark" data-testid="property-landmark">
            {{ t('properties.detail.header.landmark', { landmark }) }}
          </span>
          <template v-if="bedrooms > 0">
            <Separator v-if="address" orientation="vertical" class="h-3.5" />
            <span>{{ t('properties.detail.header.bedrooms', { count: bedrooms }) }}</span>
          </template>
          <a
            v-if="mapUrl"
            :href="mapUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="rounded-sm font-semibold text-primary underline-offset-4 hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
            :aria-label="t('properties.detail.header.mapLabel', { name: property.title })"
            data-testid="property-map-link"
          >
            {{ t('properties.detail.header.seeOnMap') }}
          </a>
          <a
            v-if="tourUrl"
            :href="tourUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="rounded-sm font-semibold text-primary underline-offset-4 hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
            :aria-label="t('properties.detail.header.tourLabel', { name: property.title })"
            data-testid="property-tour-link"
          >
            {{ t('properties.detail.header.virtualTour') }}
          </a>
        </p>
      </div>
    </div>

    <Badge
      v-if="active"
      variant="success"
      class="shrink-0 rounded-md px-2.5 py-1 text-[0.6875rem] font-semibold tracking-wide uppercase"
      data-testid="property-active"
    >
      {{ t('properties.detail.header.active') }}
    </Badge>
  </header>
</template>
