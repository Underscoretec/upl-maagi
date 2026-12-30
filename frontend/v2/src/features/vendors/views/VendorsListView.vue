<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, Plus, Store } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ClearFiltersButton from '@/components/ClearFiltersButton.vue'
import FilterPill from '@/components/FilterPill.vue'
import ListPagination from '@/components/ListPagination.vue'
import ListSearch from '@/components/ListSearch.vue'
import ToolbarButton from '@/components/ToolbarButton.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { isApiError } from '@/lib/api'
import { VENDOR_PAGE_SIZES } from '../api'
import VendorFormDialog from '../components/VendorFormDialog.vue'
import VendorPayablesAging from '../components/VendorPayablesAging.vue'
import VendorTable from '../components/VendorTable.vue'
import { useVendorList } from '../composables/useVendorList'
import { vendorListErrorKey } from '../errors'
import { VENDOR_KINDS, VENDOR_STATUSES } from '../types'

/**
 * Operations → Vendors: the suppliers the agency pays (GET /vendors). Search,
 * filters and page are kept in the URL.
 */
const { t } = useI18n()
const { filters, narrowed, list, setFilter, setPage, setPageSize, clearFilters } = useVendorList()

const adding = ref(false)
const rows = computed(() => list.data.value?.items ?? [])
const forbidden = computed(() => isApiError(list.error.value) && list.error.value.status === 403)

const kinds = computed(() =>
  VENDOR_KINDS.map((value) => ({ value, label: t(`vendors.kinds.${value}`) })),
)
const statuses = computed(() =>
  VENDOR_STATUSES.map((value) => ({ value, label: t(`vendors.statuses.${value}`) })),
)
</script>

<template>
  <div class="grid grid-cols-1 gap-5 py-2" data-testid="vendors-view">
    <h1 class="sr-only">{{ t('vendors.list.title') }}</h1>

    <VendorPayablesAging />

    <div class="flex flex-wrap items-center gap-2">
      <ListSearch
        :model-value="filters.search ?? ''"
        :label="t('vendors.list.search')"
        :placeholder="t('vendors.list.searchPlaceholder')"
        :busy="!!filters.search && list.isFetching.value"
        @update:model-value="setFilter('q', $event)"
      />
      <FilterPill
        :model-value="filters.kind ?? null"
        :label="t('vendors.list.kind')"
        :placeholder="t('vendors.list.allKinds')"
        :options="kinds"
        data-testid="vendors-filter-kind"
        @update:model-value="setFilter('kind', $event ?? null)"
      />
      <FilterPill
        :model-value="filters.status ?? null"
        :label="t('vendors.list.status')"
        :placeholder="t('vendors.list.allStatuses')"
        :options="statuses"
        data-testid="vendors-filter-status"
        @update:model-value="setFilter('status', $event ?? null)"
      />
      <ClearFiltersButton v-if="narrowed" data-testid="vendors-clear" @click="clearFilters" />
      <ToolbarButton
        variant="default"
        class="ml-auto"
        data-testid="vendors-add"
        @click="adding = true"
      >
        <Plus aria-hidden="true" />{{ t('vendors.list.add') }}
      </ToolbarButton>
    </div>

    <div class="overflow-hidden rounded-xl border bg-card">
      <Alert
        v-if="list.isError.value"
        variant="destructive"
        role="alert"
        class="m-3 w-auto"
        data-testid="vendors-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t(vendorListErrorKey(list.error.value)) }}
          <Button v-if="!forbidden" variant="outline" size="sm" @click="list.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <div
        v-else-if="list.isPending.value"
        class="grid gap-2 p-3"
        role="status"
        :aria-label="t('vendors.list.loading')"
        data-testid="vendors-loading"
      >
        <Skeleton v-for="n in 6" :key="n" class="h-12 rounded-lg" />
      </div>
      <Empty v-else-if="rows.length === 0" class="py-14" data-testid="vendors-empty">
        <EmptyHeader>
          <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
            <Store class="size-6" aria-hidden="true" />
          </EmptyMedia>
          <EmptyTitle class="text-base">
            {{ t(narrowed ? 'vendors.list.empty.filtered' : 'vendors.list.empty.title') }}
          </EmptyTitle>
          <EmptyDescription v-if="!narrowed">{{ t('vendors.list.empty.hint') }}</EmptyDescription>
        </EmptyHeader>
      </Empty>
      <div
        v-else
        :class="list.isPlaceholderData.value && 'opacity-60'"
        :aria-busy="list.isPlaceholderData.value"
      >
        <VendorTable :rows="rows" />
        <div class="border-t px-4 py-3">
          <ListPagination
            :page="Math.min(filters.page, list.data.value?.totalPages ?? 1)"
            :page-size="list.data.value?.pageSize ?? filters.pageSize"
            :page-sizes="VENDOR_PAGE_SIZES"
            :total="list.data.value?.total ?? 0"
            :total-pages="list.data.value?.totalPages ?? 1"
            @update:page="setPage"
            @update:page-size="setPageSize"
          />
        </div>
      </div>
    </div>

    <VendorFormDialog v-if="adding" @close="adding = false" />
  </div>
</template>
