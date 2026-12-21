<script setup lang="ts">
import { computed } from 'vue'
import { ArrowLeft, CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { isApiError } from '@/lib/api'
import { getProperty, listPropertyUnits, propertyKeys } from '../api'
import PropertyForm from '../create/components/PropertyForm.vue'

/** Portfolio → Properties → Edit property: GET /properties/{id}, then the wizard (PropertyForm). */
const props = defineProps<{ id: string }>()

const { t } = useI18n()

const {
  data: property,
  isPending,
  isError,
  error,
  refetch,
  isFetching,
} = useQuery({
  queryKey: computed(() => propertyKeys.detail(props.id)),
  queryFn: ({ signal }) => getProperty(props.id, signal),
  // Edit what the server has now.
  staleTime: 0,
})

// A multi-unit property's units, for the units step (GET /properties/{id}/units).
const unitsQuery = useQuery({
  queryKey: computed(() => propertyKeys.units(props.id)),
  queryFn: ({ signal }) => listPropertyUnits(props.id, signal),
  enabled: computed(() => !!property.value?.is_multi_unit),
  staleTime: 0,
})
const unitsReady = computed(() => !property.value?.is_multi_unit || unitsQuery.isSuccess.value)

/** 404 for an unknown property, 400 for an id that is not one. */
const errorKey = computed(() => {
  if (unitsQuery.isError.value) return 'properties.edit.loadError'
  if (!isError.value) return null
  const err = error.value
  if (isApiError(err) && (err.status === 404 || err.status === 400)) {
    return 'properties.edit.errors.notFound'
  }
  if (isApiError(err) && err.status === 403) return 'properties.create.errors.forbidden'
  return 'properties.edit.loadError'
})
const canRetry = computed(() => errorKey.value === 'properties.edit.loadError')
</script>

<template>
  <div v-if="errorKey" class="grid gap-4 py-2">
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="{ name: 'agency.properties' }">
        <ArrowLeft />
        {{ t('agency.nav.pages.properties') }}
      </RouterLink>
    </Button>
    <Alert variant="destructive" role="alert" data-testid="property-load-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(errorKey) }}</span>
        <Button
          v-if="canRetry"
          variant="outline"
          size="sm"
          :disabled="isFetching || unitsQuery.isFetching.value"
          @click="isError ? refetch() : unitsQuery.refetch()"
        >
          {{ t('properties.edit.retry') }}
        </Button>
      </AlertDescription>
    </Alert>
  </div>

  <div
    v-else-if="isPending || !unitsReady"
    class="grid gap-5 py-2"
    data-testid="property-edit-loading"
  >
    <div class="grid grid-cols-4 gap-2">
      <Skeleton v-for="n in 4" :key="n" class="h-6" />
    </div>
    <div class="grid gap-5 lg:grid-cols-2">
      <Skeleton class="h-[32rem] rounded-xl" />
      <Skeleton class="h-80 rounded-xl" />
    </div>
  </div>

  <PropertyForm
    v-else-if="property"
    :key="property.id"
    :property="property"
    :units="unitsQuery.data.value"
  />
</template>
