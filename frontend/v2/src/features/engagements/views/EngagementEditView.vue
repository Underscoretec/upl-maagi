<script setup lang="ts">
import { computed } from 'vue'
import { ArrowLeft, CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { isApiError } from '@/lib/api'
import { engagementKeys, getEngagement } from '../api'
import EngagementForm from '../components/EngagementForm.vue'

/** Portfolio → Engagements → Edit engagement: GET /engagements/{id}, then the form. */
const props = defineProps<{ id: string }>()

const { t } = useI18n()

const {
  data: engagement,
  isPending,
  isError,
  error,
  refetch,
  isFetching,
} = useQuery({
  queryKey: computed(() => engagementKeys.detail(props.id)),
  queryFn: ({ signal }) => getEngagement(props.id, signal),
  // Edit what the server has now.
  staleTime: 0,
})

/** 404 for an unknown engagement, 400 for an id that is not one. */
const errorKey = computed(() => {
  if (!isError.value) return null
  const err = error.value
  if (isApiError(err) && (err.status === 404 || err.status === 400)) {
    return 'engagements.errors.codes.ENGAGEMENT_NOT_FOUND'
  }
  if (isApiError(err) && err.status === 403) return 'engagements.errors.forbidden'
  return 'engagements.errors.loadOne'
})
const canRetry = computed(() => errorKey.value === 'engagements.errors.loadOne')
</script>

<template>
  <div v-if="errorKey" class="grid gap-4 py-2">
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="{ name: 'agency.engagements' }">
        <ArrowLeft />
        {{ t('agency.nav.pages.engagements') }}
      </RouterLink>
    </Button>
    <Alert variant="destructive" role="alert" data-testid="engagement-load-error">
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
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>
  </div>

  <div v-else-if="isPending" class="grid gap-5 py-2" data-testid="engagement-edit-loading">
    <Skeleton class="h-8 w-64" />
    <div class="grid gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]">
      <div class="grid gap-5">
        <Skeleton v-for="n in 3" :key="n" class="h-48 rounded-xl" />
      </div>
      <Skeleton class="h-64 rounded-xl" />
    </div>
  </div>

  <EngagementForm v-else-if="engagement" :key="engagement.id" :engagement="engagement" />
</template>
