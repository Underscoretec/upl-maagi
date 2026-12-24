<script setup lang="ts">
import { ArrowLeft, CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { getRenterDetail, getRenterIdentity, isRenterId, renterKeys } from '../api'
import RenterEditForm from '../components/RenterEditForm.vue'
import { renterDisplayName } from '../display'
import { isRetryable, renterErrorKey } from '../errors'
import { computed } from 'vue'

/** Portfolio → Renters → edit one renter (`renters/:id/edit`). */
const props = defineProps<{ id: string }>()

const { t, locale } = useI18n()
// Edit what the server has now, and do not refill the form under the user's hands.
const fresh = { staleTime: 0, refetchOnWindowFocus: false, retry: false } as const
const detail = useQuery({
  queryKey: computed(() => renterKeys.detail(props.id)),
  queryFn: ({ signal }) => getRenterDetail(props.id, signal),
  ...fresh,
})
const identity = useQuery({
  queryKey: computed(() => renterKeys.identity(props.id)),
  queryFn: ({ signal }) => getRenterIdentity(props.id, signal),
  enabled: computed(() => isRenterId(props.id)),
  ...fresh,
})
// A failed identity read does not block the rest of the form.
const ready = computed(() => !!detail.data.value && !identity.isPending.value)
</script>

<template>
  <div class="mx-auto grid w-full max-w-3xl gap-5 py-2">
    <Button as-child variant="ghost" size="sm" class="justify-self-start rounded-full">
      <RouterLink :to="{ name: 'agency.renters.detail', params: { locale, id } }">
        <ArrowLeft aria-hidden="true" />{{ t('renters.edit.back') }}
      </RouterLink>
    </Button>

    <Alert
      v-if="detail.isError.value && !detail.data.value"
      variant="destructive"
      role="alert"
      data-testid="renter-error"
    >
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(renterErrorKey(detail.error.value)) }}
        <Button
          v-if="isRetryable(detail.error.value)"
          variant="outline"
          size="sm"
          @click="detail.refetch()"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <div v-else-if="!ready" class="grid gap-4">
      <Skeleton v-for="n in 3" :key="n" class="h-40 rounded-xl" />
    </div>

    <template v-else-if="detail.data.value">
      <h1 class="text-xl font-semibold">
        {{ t('renters.edit.heading', { name: renterDisplayName(detail.data.value) }) }}
      </h1>
      <RenterEditForm :key="id" :renter="detail.data.value" :identity="identity.data.value" />
    </template>
  </div>
</template>
