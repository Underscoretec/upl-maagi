<script setup lang="ts">
import { computed } from 'vue'
import { ArrowLeft, CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { isApiError } from '@/lib/api'
import { getProperty, propertyKeys } from '../api'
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

/** 404 for an unknown property, 400 for an id that is not one. */
const errorKey = computed(() => {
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
          :disabled="isFetching"
          @click="refetch()"
        >
          {{ t('properties.edit.retry') }}
        </Button>
      </AlertDescription>
    </Alert>
  </div>

  <div v-else-if="isPending" class="grid gap-5 py-2" data-testid="property-edit-loading">
    <div class="grid grid-cols-4 gap-2">
      <Skeleton v-for="n in 4" :key="n" class="h-6" />
    </div>
    <div class="grid gap-5 lg:grid-cols-2">
      <Skeleton class="h-[32rem] rounded-xl" />
      <Skeleton class="h-80 rounded-xl" />
    </div>
  </div>

  <PropertyForm v-else-if="property" :key="property.id" :property="property" />
</template>
