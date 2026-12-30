<script setup lang="ts">
import { computed, ref } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { X } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import SearchPicker from '@/components/SearchPicker.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { listRenters } from '@/features/renters/api'
import { renterDisplayName } from '@/features/renters/display'
import type { ApiRenterListItem } from '@/features/renters/types'
import { initialsOf } from '@/lib/initials'

/** Find the renter by name, email or code; the chosen one shows as a card. */
defineOptions({ inheritAttrs: false })

const renter = defineModel<ApiRenterListItem | null>({ required: true })

const { t } = useI18n()
const term = ref('')
const open = ref(false)
const search = refDebounced(term, 300)

const results = useQuery({
  queryKey: computed(() => ['maintenance', 'renter-options', search.value.trim()]),
  queryFn: ({ signal }) =>
    listRenters({ page: 1, pageSize: 25, search: search.value.trim() }, signal),
  enabled: open,
  placeholderData: keepPreviousData,
})
const items = computed(() => results.data.value?.items ?? [])
const options = computed(() =>
  items.value.map((item) => ({
    id: item.id,
    label: renterDisplayName(item),
    hint: [item.renter_code, item.email].filter(Boolean).join(' · '),
  })),
)
const choose = (id: string) => (renter.value = items.value.find((item) => item.id === id) ?? null)
</script>

<template>
  <div
    v-if="renter"
    class="flex items-center gap-3 rounded-lg border p-3 short:p-1.5"
    data-testid="create-renter"
  >
    <span
      class="grid size-10 shrink-0 place-content-center rounded-lg border text-sm font-medium short:size-8"
      aria-hidden="true"
    >
      {{ initialsOf(renterDisplayName(renter)) }}
    </span>
    <div class="grid min-w-0 flex-1 gap-0.5">
      <span class="flex flex-wrap items-center gap-2 font-medium wrap-anywhere">
        {{ renterDisplayName(renter) }}
        <Badge v-if="renter.renter_code" variant="muted">{{ renter.renter_code }}</Badge>
      </span>
      <span class="flex flex-wrap gap-x-3 text-xs text-muted-foreground wrap-anywhere">
        <span v-if="renter.email">{{ renter.email }}</span>
        <span v-if="renter.phone">{{ renter.phone }}</span>
      </span>
    </div>
    <Button
      type="button"
      variant="ghost"
      size="icon-sm"
      :aria-label="t('maintenance.requests.create.clearRenter')"
      data-testid="create-renter-clear"
      @click="renter = null"
    >
      <X />
    </Button>
  </div>
  <SearchPicker
    v-else
    v-bind="$attrs"
    v-model:term="term"
    v-model:open="open"
    selected=""
    :label="t('maintenance.requests.create.renter')"
    :placeholder="t('maintenance.requests.create.renterPlaceholder')"
    :options="options"
    :loading="results.isPending.value && results.isFetching.value"
    :failed="results.isError.value"
    data-testid="create-renter-search"
    @choose="choose"
    @retry="results.refetch()"
  />
</template>
