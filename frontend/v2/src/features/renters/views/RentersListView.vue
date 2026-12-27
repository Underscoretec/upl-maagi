<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, UsersRound } from '@lucide/vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import ListPagination from '@/components/ListPagination.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'
import { useToast } from '@/composables/useToast'
import ImportDialog from '@/features/imports/components/ImportDialog.vue'
import LeasingTabs from '@/features/leases/components/LeasingTabs.vue'
import { downloadBlob } from '@/lib/download'
import { exportRentersCsv, renterKeys } from '../api'
import RenterDeleteDialog from '../components/RenterDeleteDialog.vue'
import RenterKpiCards from '../components/RenterKpiCards.vue'
import RentersPageSize from '../components/RentersPageSize.vue'
import RentersTable from '../components/RentersTable.vue'
import RentersToolbar from '../components/RentersToolbar.vue'
import { useRenterList } from '../composables/useRenterList'
import { isRetryable, renterErrorKey } from '../errors'
import type { ApiRenterListItem } from '../types'

/** Leasing → Renters: figures, filters and the paginated list of the agency's renters. */
const { t } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()

const { filters, query, setSearch, setStatus, setType, setPageSize, setPage, clear } =
  useRenterList()
const { data, error, isPending, isFetching, isError, refetch } = query

const hasFilters = computed(
  () => !!(filters.value.search || filters.value.status || filters.value.type),
)

// A page past the end (the last row was deleted, or an old link): go to the last one.
watch(data, (page) => {
  if (page && page.items.length === 0 && page.total > 0 && filters.value.page > 1) {
    setPage(page.totalPages)
  }
})

const toDelete = ref<ApiRenterListItem | null>(null)

const importOpen = ref(false)
const onImported = () => void queryClient.invalidateQueries({ queryKey: renterKeys.all })

const exporting = useMutation({ mutationFn: () => exportRentersCsv() })
async function exportRenters() {
  if (exporting.isPending.value) return
  try {
    const blob = await exporting.mutateAsync()
    downloadBlob(blob, `renters-${new Date().toISOString().slice(0, 10)}.csv`)
    toast.success(t('renters.export.done'))
  } catch (failure) {
    toast.error(t(renterErrorKey(failure)))
  }
}
</script>

<template>
  <!-- grid-cols-1 is minmax(0, 1fr): the wide table scrolls in its box instead of widening the page. -->
  <div class="grid grid-cols-1 gap-5 py-2">
    <header class="grid gap-1">
      <h1 class="text-2xl font-semibold tracking-tight">{{ t('renters.title') }}</h1>
      <p class="text-sm text-muted-foreground">{{ t('renters.subtitle') }}</p>
    </header>

    <RenterKpiCards :summary="data?.summary" />

    <LeasingTabs :count="data?.summary?.total_renters" />

    <RentersToolbar
      :filters="filters"
      :searching="isFetching && !isPending"
      :exporting="exporting.isPending.value"
      :can-export="(data?.summary?.total_renters ?? data?.total ?? 0) > 0"
      @search="setSearch"
      @status="setStatus"
      @type="setType"
      @clear="clear"
      @import="importOpen = true"
      @export="exportRenters"
    />

    <Alert v-if="isError" variant="destructive" role="alert" data-testid="renters-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>
          {{ t(renterErrorKey(error)) }}
          <template v-if="data">{{ t('renters.refreshFailed') }}</template>
        </span>
        <Button
          v-if="isRetryable(error)"
          variant="outline"
          size="sm"
          :disabled="isFetching"
          data-testid="renters-retry"
          @click="refetch()"
        >
          {{ t('common.retry') }}
        </Button>
        <Button v-else-if="hasFilters" variant="outline" size="sm" @click="clear">
          {{ t('common.filter.clearAll') }}
        </Button>
      </AlertDescription>
    </Alert>

    <Empty v-if="data && data.total === 0" class="border py-14" data-testid="renters-empty">
      <EmptyHeader>
        <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
          <UsersRound class="size-6" aria-hidden="true" />
        </EmptyMedia>
        <EmptyTitle class="text-base">{{
          t(hasFilters ? 'renters.empty.filteredTitle' : 'renters.empty.title')
        }}</EmptyTitle>
        <EmptyDescription>{{
          t(hasFilters ? 'renters.empty.filteredDescription' : 'renters.empty.description')
        }}</EmptyDescription>
      </EmptyHeader>
      <EmptyContent v-if="hasFilters">
        <Button variant="outline" @click="clear">{{ t('common.filter.clearAll') }}</Button>
      </EmptyContent>
    </Empty>

    <template v-else-if="isPending || data">
      <div
        :aria-busy="isFetching"
        class="transition-opacity"
        :class="isFetching && !isPending && 'opacity-60'"
      >
        <RentersTable
          :renters="data?.items ?? []"
          :loading="isPending"
          @delete="toDelete = $event"
        />
      </div>
      <ListPagination
        v-if="data"
        :page="data.page"
        :page-size="data.pageSize"
        :total="data.total"
        :total-pages="data.totalPages"
        @update:page="setPage"
      >
        <RentersPageSize :model-value="filters.pageSize" @update:model-value="setPageSize" />
      </ListPagination>
    </template>

    <RenterDeleteDialog v-model:renter="toDelete" />
    <ImportDialog
      v-model:open="importOpen"
      type="renters"
      columns-key="imports.columns.renters"
      @done="onImported"
    />
  </div>
</template>
