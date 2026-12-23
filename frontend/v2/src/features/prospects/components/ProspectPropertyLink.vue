<script setup lang="ts">
import { computed } from 'vue'
import { Building2 } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { getProperty, propertyKeys } from '@/features/properties/api'
import { propertyAddress, statusVariant, typeVariant } from '@/features/properties/display'

/**
 * One property the prospect wants (as the old app shows it): name and code,
 * place, type and status, rooms and area, linking to its page.
 */
const props = defineProps<{ id: string }>()

const { t, te, locale } = useI18n()
const label = (group: string, value: string) => {
  const key = `properties.${group}.${value}`
  return te(key) ? t(key) : value
}

const {
  data: property,
  isPending,
  isError,
} = useQuery({
  queryKey: computed(() => propertyKeys.detail(props.id)),
  queryFn: ({ signal }) => getProperty(props.id, signal),
})

const rooms = computed(() => {
  const c = property.value?.characteristics
  if (!c?.bedrooms) return null
  return t('prospects.detail.property.rooms', { bedrooms: c.bedrooms, bathrooms: c.bathrooms ?? 0 })
})
const area = computed(() => {
  const m2 = property.value?.characteristics?.total_area
  return m2 ? `${new Intl.NumberFormat(locale.value).format(m2)} m²` : null
})
</script>

<template>
  <div class="flex min-w-0 items-start gap-3" data-testid="prospect-property">
    <span
      class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground"
      aria-hidden="true"
    >
      <Building2 class="size-4" />
    </span>
    <div v-if="isPending" class="grid flex-1 gap-1.5 pt-0.5">
      <Skeleton class="h-4 w-40" />
      <Skeleton class="h-3 w-56" />
    </div>
    <p v-else-if="isError || !property" class="pt-2 text-sm text-muted-foreground">
      {{ t('prospects.detail.propertyUnavailable') }}
    </p>
    <div v-else class="grid min-w-0 flex-1 gap-1.5">
      <div class="flex min-w-0 flex-wrap items-center gap-2">
        <RouterLink
          :to="{ name: 'agency.properties.view', params: { id: property.id } }"
          class="truncate text-sm font-medium text-primary underline-offset-4 hover:underline"
        >
          {{ property.title || t('prospects.form.untitledProperty') }}
        </RouterLink>
        <Badge v-if="property.property_code" variant="muted" class="font-mono">
          # {{ property.property_code }}
        </Badge>
      </div>
      <span class="truncate text-xs text-muted-foreground">{{ propertyAddress(property) }}</span>
      <div class="flex flex-wrap gap-1.5">
        <Badge :variant="typeVariant(property.property_type)" data-testid="prospect-property-type">
          {{ label('types', property.property_type) }}
        </Badge>
        <Badge
          v-if="property.property_status"
          :variant="statusVariant(property.property_status)"
          data-testid="prospect-property-status"
        >
          {{ label('statuses', property.property_status) }}
        </Badge>
      </div>
      <dl v-if="rooms || area" class="mt-1 grid grid-cols-2 gap-3 border-l-2 pl-3 text-sm sm:grid-cols-3">
        <div v-if="rooms" class="grid gap-0.5">
          <dt class="text-xs text-muted-foreground">{{ t('prospects.detail.property.roomsLabel') }}</dt>
          <dd class="font-medium" data-testid="prospect-property-rooms">{{ rooms }}</dd>
        </div>
        <div v-if="area" class="grid gap-0.5">
          <dt class="text-xs text-muted-foreground">{{ t('prospects.detail.property.area') }}</dt>
          <dd class="font-medium tabular-nums" data-testid="prospect-property-area">{{ area }}</dd>
        </div>
      </dl>
    </div>
  </div>
</template>
