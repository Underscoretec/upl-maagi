<script setup lang="ts">
import { computed } from 'vue'
import { ArrowLeft, CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { isApiError } from '@/lib/api'
import { getOwner, getOwnerSuccession, listOwnerRepresentatives, ownerKeys } from '../api'
import OwnerEditForm from '../components/OwnerEditForm.vue'
import type { OwnerEditContext } from '../create/edit'
import { ownerKind } from '../create/wizard'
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

// What the form shows from elsewhere: the representative's capacity (an
// organisation) and the deceased (an estate). A failed load shows them empty.
const kind = computed(() => (owner.value ? ownerKind(owner.value.owner_type) : null))
const representatives = useQuery({
  queryKey: computed(() => ownerKeys.representatives(props.id)),
  queryFn: ({ signal }) => listOwnerRepresentatives(props.id, signal),
  enabled: computed(() => kind.value === 'organization'),
  retry: false,
})
const succession = useQuery({
  queryKey: computed(() => ownerKeys.succession(props.id)),
  queryFn: ({ signal }) => getOwnerSuccession(props.id, signal),
  enabled: computed(() => kind.value === 'estate'),
  retry: false,
})
const context = computed<OwnerEditContext | null>(() => {
  if (!kind.value) return null
  if (kind.value === 'organization' && representatives.isLoading.value) return null
  if (kind.value === 'estate' && succession.isLoading.value) return null
  const primary = (representatives.data.value ?? []).find(
    (rep) => rep.role === 'legal_representative' && rep.is_primary && !rep.effective_to,
  )
  return {
    capacity: kind.value === 'organization' ? (primary?.capacity ?? '') : '',
    succession: kind.value === 'estate' ? (succession.data.value?.case ?? null) : null,
  }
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
  <div class="mx-auto grid w-full max-w-6xl gap-5 py-2">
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

    <div v-else-if="isPending || !context" class="grid gap-5" data-testid="owner-edit-loading">
      <div class="grid gap-2">
        <Skeleton class="h-8 w-56" />
        <Skeleton class="h-4 w-72" />
      </div>
      <Skeleton v-for="n in 4" :key="n" class="h-40 rounded-xl" />
    </div>

    <OwnerEditForm v-else-if="owner" :key="owner.id" :owner="owner" :context="context" />
  </div>
</template>
