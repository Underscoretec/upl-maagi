<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { brandKeys, getBrand, type ApiBrandSettings } from '@/features/branding/api'
import BrandForm from './BrandForm.vue'
import { brandErrorKey } from './errors'

/** Settings → Brand: loads what the server has now, then hands it to the form. */
const { t } = useI18n()

const query = useQuery({
  queryKey: brandKeys.current(),
  queryFn: async ({ signal }) => (await getBrand(signal)) ?? null,
  staleTime: 0,
  refetchOnMount: 'always',
  refetchOnWindowFocus: false,
})

// The form starts from a fresh answer only (never an old cache, so a save cannot
// bring back stale values), and is not refilled under the person's hands after.
const initial = shallowRef<ApiBrandSettings>()
watch(
  () => query.isFetchedAfterMount.value && query.isSuccess.value && !query.isFetching.value,
  (fresh) => {
    if (fresh && !initial.value) initial.value = query.data.value ?? {}
  },
  { immediate: true },
)
/** After a reset: drop the form and build it again from what the server has now. */
function reload() {
  initial.value = undefined
  void query.refetch()
}
const failed = computed(() => !initial.value && query.isError.value && !query.isFetching.value)
</script>

<template>
  <BrandForm v-if="initial" :brand="initial" @reset="reload" />

  <Alert v-else-if="failed" variant="destructive" role="alert" data-testid="brand-load-error">
    <CircleAlert aria-hidden="true" />
    <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
      {{ t(brandErrorKey(query.error.value, 'load')) }}
      <Button variant="outline" size="sm" @click="query.refetch()">
        {{ t('common.retry') }}
      </Button>
    </AlertDescription>
  </Alert>

  <div
    v-else
    class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_20rem] xl:grid-cols-[minmax(0,1fr)_24rem]"
    role="status"
    :aria-label="t('common.loading')"
    data-testid="brand-loading"
  >
    <div class="grid gap-4">
      <Skeleton class="h-96 rounded-xl" />
      <Skeleton class="h-48 rounded-xl" />
    </div>
    <Skeleton class="h-72 rounded-xl" />
  </div>
</template>
