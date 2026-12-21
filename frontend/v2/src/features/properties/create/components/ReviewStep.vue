<script setup lang="ts">
import { computed } from 'vue'
import { SquarePen } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Skeleton } from '@/components/ui/skeleton'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import OwnerSummaryCard from '@/features/owners/components/OwnerSummaryCard.vue'
import type { ApiOwner } from '@/features/owners/types'
import { formatMoney, formatNumber } from '@/lib/format'
import type { PickedPhoto } from '../photos'
import { usePropertyFormValues, type Step } from '../schema'
import { toMinorUnits, type UnitRow } from '../units'

/** Step 4: everything entered, each part with a way back to its step, then confirm. */
/** `editing`: a saved property, whose owner cannot change here (no Edit on it). */
const props = defineProps<{
  owner: ApiOwner | null
  photos: PickedPhoto[]
  /** The units to create or keep; null for a single-unit property. */
  units?: UnitRow[] | null
  currency?: string
  editing?: boolean
}>()
const emit = defineEmits<{ edit: [step: Step] }>()

const { t, locale } = useI18n()
const values = usePropertyFormValues()

const dash = (value: string) => value.trim() || '—'

/** "Apartment × 16, Retail × 4" and the total rent, for the units card. */
const unitTypes = computed(() => {
  const counts = new Map<string, number>()
  for (const unit of props.units ?? [])
    counts.set(unit.unit_type, (counts.get(unit.unit_type) ?? 0) + 1)
  return [...counts].map(([type, count]) => ({ type, count }))
})
const unitRent = computed(() => {
  const currency = props.currency ?? 'XOF'
  const total = (props.units ?? []).reduce(
    (sum, unit) => sum + (toMinorUnits(unit.rent, currency) || 0),
    0,
  )
  return total ? formatMoney({ amount: total, currency }, locale.value) : null
})
const area = computed(() => {
  const value = Number(values.value.total_area.replace(',', '.'))
  return Number.isFinite(value) && value > 0
    ? t('properties.create.review.area', { value: formatNumber(value, locale.value) })
    : '—'
})
const address = computed(() =>
  [values.value.street, values.value.commune, values.value.city]
    .map((part) => part.trim())
    .filter(Boolean)
    .join(', '),
)
</script>

<template>
  <div class="grid items-start gap-5 lg:grid-cols-2">
    <div class="grid gap-5">
      <OwnerSummaryCard v-if="owner" :owner="owner">
        <template v-if="!editing" #actions>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="rounded-full"
            :aria-label="t('properties.create.review.editOwner')"
            @click="emit('edit', 'owner')"
          >
            <SquarePen />
            {{ t('properties.create.review.edit') }}
          </Button>
        </template>
      </OwnerSummaryCard>

      <section
        class="grid gap-4 rounded-xl border bg-background p-4 sm:p-6 dark:bg-input/10"
        data-testid="review-basics"
      >
        <header class="flex items-center justify-between gap-3">
          <h2 class="text-base font-medium">{{ t('properties.create.review.basics') }}</h2>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="rounded-full"
            :aria-label="t('properties.create.review.editBasics')"
            @click="emit('edit', 'description')"
          >
            <SquarePen />
            {{ t('properties.create.review.edit') }}
          </Button>
        </header>
        <dl class="grid gap-3 text-sm">
          <div class="grid gap-0.5">
            <dt class="text-xs text-muted-foreground">{{ t('properties.create.fields.type') }}</dt>
            <dd>
              {{ values.property_type ? t(`properties.types.${values.property_type}`) : '—' }}
            </dd>
          </div>
          <div class="grid gap-0.5">
            <dt class="text-xs text-muted-foreground">{{ t('properties.create.fields.title') }}</dt>
            <dd class="font-medium">{{ dash(values.title) }}</dd>
          </div>
          <div class="grid gap-0.5">
            <dt class="text-xs text-muted-foreground">
              {{ t('properties.create.fields.unitConfiguration') }}
            </dt>
            <dd>{{ t(`properties.create.unitConfiguration.${values.unit_configuration}`) }}</dd>
          </div>
          <div v-if="values.description.trim()" class="grid gap-0.5">
            <dt class="text-xs text-muted-foreground">
              {{ t('properties.create.fields.description') }}
            </dt>
            <dd class="whitespace-pre-line">{{ values.description }}</dd>
          </div>
          <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
            <div class="grid gap-0.5">
              <dt class="text-xs text-muted-foreground">
                {{ t('properties.create.fields.area') }}
              </dt>
              <dd>{{ area }}</dd>
            </div>
            <div class="grid gap-0.5">
              <dt class="text-xs text-muted-foreground">
                {{ t('properties.create.fields.bedrooms') }}
              </dt>
              <dd>{{ dash(values.bedrooms) }}</dd>
            </div>
            <div class="grid gap-0.5">
              <dt class="text-xs text-muted-foreground">
                {{ t('properties.create.fields.bathrooms') }}
              </dt>
              <dd>{{ dash(values.bathrooms) }}</dd>
            </div>
            <div class="grid gap-0.5">
              <dt class="text-xs text-muted-foreground">
                {{ t('properties.create.fields.yearBuilt') }}
              </dt>
              <dd>{{ dash(values.year_built) }}</dd>
            </div>
          </div>
          <div class="grid gap-0.5">
            <dt class="text-xs text-muted-foreground">
              {{ t('properties.create.address.title') }}
            </dt>
            <dd>{{ address || '—' }}</dd>
          </div>
        </dl>
      </section>

      <section
        v-if="units"
        class="grid gap-3 rounded-xl border bg-background p-4 sm:p-6 dark:bg-input/10"
        data-testid="review-units"
      >
        <header class="flex items-center justify-between gap-3">
          <h2 class="text-base font-medium">{{ t('properties.units.list.title') }}</h2>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="rounded-full"
            :aria-label="t('properties.units.review.edit')"
            @click="emit('edit', 'units')"
          >
            <SquarePen />
            {{ t('properties.create.review.edit') }}
          </Button>
        </header>
        <p class="text-sm">
          {{ t('properties.units.list.count', units.length) }}
          <template v-if="unitRent">
            · {{ t('properties.units.list.totalRent', { amount: unitRent }) }}
          </template>
        </p>
        <div v-if="unitTypes.length" class="flex flex-wrap gap-1.5">
          <Badge v-for="item in unitTypes" :key="item.type" variant="muted">
            {{ t(`properties.unitTypes.${item.type}`) }} × {{ formatNumber(item.count, locale) }}
          </Badge>
        </div>
        <p v-else class="text-sm text-muted-foreground">{{ t('properties.units.review.none') }}</p>
      </section>
    </div>

    <div class="grid gap-5">
      <section
        class="grid gap-4 rounded-xl border bg-background p-4 sm:p-6 dark:bg-input/10"
        data-testid="review-photos"
      >
        <header class="flex items-start justify-between gap-3">
          <div class="grid gap-1">
            <h2 class="text-base font-medium">{{ t('properties.create.photos.title') }}</h2>
            <p class="text-sm text-muted-foreground">
              {{ t('properties.create.review.photoCount', photos.length) }}
            </p>
          </div>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="rounded-full"
            :aria-label="t('properties.create.review.editFeatures')"
            @click="emit('edit', 'features')"
          >
            <SquarePen />
            {{ t('properties.create.review.edit') }}
          </Button>
        </header>
        <div class="grid gap-0.5 text-sm">
          <span class="text-xs text-muted-foreground">
            {{ t('properties.create.fields.virtualTour') }}
          </span>
          <span class="break-all">{{ dash(values.virtual_tour_url) }}</span>
        </div>
        <ul v-if="photos.length" class="grid grid-cols-3 gap-3 sm:grid-cols-5">
          <li
            v-for="(photo, index) in photos"
            :key="photo.id"
            class="aspect-[4/3] overflow-hidden rounded-lg border bg-muted"
          >
            <img
              v-if="photo.url"
              :src="photo.url"
              :alt="t('properties.create.photos.alt', { n: index + 1 })"
              class="size-full object-cover"
            />
            <Skeleton v-else class="size-full rounded-none" />
          </li>
        </ul>
        <div v-if="values.features.length" class="grid gap-2">
          <span class="text-xs text-muted-foreground">
            {{ t('properties.create.features.title') }}
          </span>
          <div class="flex flex-wrap gap-1.5">
            <Badge v-for="key in values.features" :key="key" variant="muted">
              {{ t(`properties.create.features.items.${key}`) }}
            </Badge>
          </div>
        </div>
      </section>

      <div class="grid gap-1 rounded-lg border border-warning/30 bg-warning/10 p-3 text-sm">
        <p class="font-medium">{{ t('properties.create.review.readyTitle') }}</p>
        <p class="text-muted-foreground">{{ t('properties.create.review.ready') }}</p>
      </div>

      <FormField v-slot="{ value, handleChange }" name="confirmed" type="checkbox">
        <FormItem class="flex items-start gap-3">
          <FormControl>
            <Checkbox
              :model-value="value"
              data-testid="confirm-accurate"
              @update:model-value="handleChange"
            />
          </FormControl>
          <div class="grid gap-1">
            <FormLabel class="font-normal">{{ t('properties.create.review.confirm') }}</FormLabel>
            <FormDescription>{{ t('properties.create.review.confirmHint') }}</FormDescription>
            <FormMessage />
          </div>
        </FormItem>
      </FormField>
    </div>
  </div>
</template>
