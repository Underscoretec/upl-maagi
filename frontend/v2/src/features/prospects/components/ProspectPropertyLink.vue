<script setup lang="ts">
import { computed } from 'vue'
import { Building2 } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { getProperty, propertyKeys } from '@/features/properties/api'
import { propertyAddress, statusVariant, typeVariant } from '@/features/properties/display'

/** One property the prospect wants: name, code, place, type, status and size. */
const props = defineProps<{ id: string }>()

const { t, te } = useI18n()
/** A properties.* label, else the raw value. */
const label = (group: string, value: string) =>
  te(`properties.${group}.${value}`) ? t(`properties.${group}.${value}`) : value

const {
  data: property,
  isPending,
  isError,
} = useQuery({
  queryKey: computed(() => propertyKeys.detail(props.id)),
  queryFn: ({ signal }) => getProperty(props.id, signal),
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
          class="truncate text-sm font-medium underline-offset-4 hover:underline"
        >
          {{ property.title || t('prospects.form.untitledProperty') }}
        </RouterLink>
        <Badge v-if="property.property_code" variant="muted" class="font-mono">
          {{ property.property_code }}
        </Badge>
      </div>
      <span class="truncate text-xs text-muted-foreground">{{ propertyAddress(property) }}</span>
      <div class="flex flex-wrap gap-2">
        <Badge v-if="property.property_type" :variant="typeVariant(property.property_type)">
          {{ label('types', property.property_type) }}
        </Badge>
        <Badge v-if="property.property_status" :variant="statusVariant(property.property_status)">
          {{ label('statuses', property.property_status) }}
        </Badge>
      </div>
      <dl class="mt-1 grid grid-cols-3 gap-3 border-l-2 pl-3 text-sm">
        <div>
          <dt class="text-xs text-muted-foreground">{{ t('prospects.detail.property.unit') }}</dt>
          <dd class="font-medium break-all">
            {{ property.property_code || property.id.slice(0, 8) }}
          </dd>
        </div>
        <div v-if="property.characteristics?.bedrooms">
          <dt class="text-xs text-muted-foreground">{{ t('prospects.detail.property.rooms') }}</dt>
          <dd class="font-medium">
            {{
              t('prospects.detail.property.roomsValue', {
                bedrooms: property.characteristics.bedrooms,
                bathrooms: property.characteristics.bathrooms || 0,
              })
            }}
          </dd>
        </div>
        <div v-if="property.characteristics?.total_area">
          <dt class="text-xs text-muted-foreground">
            {{ t('prospects.detail.property.surface') }}
          </dt>
          <dd class="font-medium tabular-nums">{{ property.characteristics.total_area }} m²</dd>
        </div>
      </dl>
    </div>
  </div>
</template>
