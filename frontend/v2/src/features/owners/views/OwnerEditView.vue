<script setup lang="ts">
import { computed } from 'vue'
import { ArrowLeft, CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { isApiError } from '@/lib/api'
import { getOwner, ownerKeys } from '../api'
import OwnerEditForm from '../components/OwnerEditForm.vue'
import { ownerErrorTarget } from '../payload'

/** Portfolio → Owners → Edit owner: GET /owners/{id}, then the form (OwnerEditForm). */
const props = defineProps<{ id: string }>()

const { t } = useI18n()

const {
  data: owner,
  isPending,
  isError,
  error,
  refetch,
  isFetching,
} = useQuery({
  queryKey: computed(() => ownerKeys.detail(props.id)),
  queryFn: ({ signal }) => getOwner(props.id, signal),
  // Edit what the server has now, not what the list showed a while ago.
  staleTime: 0,
})

/** GET /owners/{id}: 404 for an unknown owner, 400 for an id that is not one. */
const loadErrorKey = computed(() => {
  if (!isError.value) return null
  const err = error.value
  if (!isApiError(err)) return 'owners.edit.loadError'
  if (err.status === 404 || err.status === 400) return 'owners.form.errors.notFound'
  const { key } = ownerErrorTarget(err.status, err.code, err.details)
  return key === 'owners.form.errors.forbidden' || key === 'owners.form.errors.network'
    ? key
    : 'owners.edit.loadError'
})
const canRetry = computed(() => loadErrorKey.value !== 'owners.form.errors.notFound')
</script>

<template>
  <div class="mx-auto grid w-full max-w-3xl gap-5 py-2">
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="{ name: 'agency.owners' }">
        <ArrowLeft />
        {{ t('agency.nav.pages.owners') }}
      </RouterLink>
    </Button>

    <Alert v-if="loadErrorKey" variant="destructive" role="alert" data-testid="owner-load-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(loadErrorKey) }}</span>
        <Button
          v-if="canRetry"
          variant="outline"
          size="sm"
          :disabled="isFetching"
          @click="refetch()"
        >
          {{ t('owners.edit.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <div v-else-if="isPending" class="grid gap-5" data-testid="owner-edit-loading">
      <div class="grid gap-2">
        <Skeleton class="h-8 w-56" />
        <Skeleton class="h-4 w-72" />
      </div>
      <Skeleton v-for="n in 4" :key="n" class="h-40 rounded-xl" />
    </div>

    <OwnerEditForm v-else-if="owner" :key="owner.id" :owner="owner" />
  </div>
</template>
