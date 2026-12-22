<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Building2, CircleAlert, CircleCheck, TriangleAlert, X } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ListPagination from '@/components/ListPagination.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { isApiError } from '@/lib/api'
import { formatNumber } from '@/lib/format'
import { PROPERTY_EXPORT_LIMIT, propertyKeys } from '../api'
import PropertiesActions from '../components/PropertiesActions.vue'
import PropertiesToolbar from '../components/PropertiesToolbar.vue'
import PropertyCard from '../components/PropertyCard.vue'
import PropertyKpiCards from '../components/PropertyKpiCards.vue'
import { usePropertyExport } from '../composables/usePropertyExport'
import { useOwnerNames } from '../composables/useOwnerNames'
import { usePropertyList } from '../composables/usePropertyList'
import { takePropertyNotice } from '../created'
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'

/** Portfolio → Properties: KPIs, filters and the paginated list of the agency's properties. */
const { t, locale } = useI18n()
const router = useRouter()
const {
  filters,
  query,
  setStatus,
  setOwner,
  setType,
  setValueRange,
  setBedrooms,
  setAreaRange,
  setCity,
  setSort,
  setSearch,
  setPage,
} = usePropertyList()
const { data, isPending, isFetching, isError, error, refetch } = query

const queryClient = useQueryClient()
/** Refresh: the page of properties and the counts above it. */
function refresh() {
  void refetch()
  void queryClient.invalidateQueries({ queryKey: propertyKeys.stats() })
}

// --- Export all (GET /properties/export) ------------------------------------------
interface ExportNotice {
  kind: 'success' | 'warning' | 'error'
  /** An i18n key. */
  key: string
  params?: Record<string, unknown>
  /** Picks the singular or plural wording. */
  count?: number
}
const exportNotice = ref<ExportNotice | null>(null)
const propertyExport = usePropertyExport()
/** What the last export was asked to include, for the wording of its notice. */
let exportedAll = false
function exportProperties(includeAll: boolean) {
  exportNotice.value = null
  exportedAll = includeAll
  propertyExport.run(includeAll)
}
watch(propertyExport.result, (result) => {
  if (!result) return
  if (result.rows === 0) {
    exportNotice.value = {
      kind: 'warning',
      key: exportedAll ? 'properties.export.none' : 'properties.export.noneHint',
    }
  } else if (result.truncated) {
    exportNotice.value = {
      kind: 'warning',
      key: 'properties.export.truncated',
      params: { n: formatNumber(PROPERTY_EXPORT_LIMIT, locale.value) },
    }
  } else {
    exportNotice.value = {
      kind: 'success',
      key: 'properties.export.done',
      params: { n: formatNumber(result.rows, locale.value) },
      count: result.rows,
    }
  }
})
watch(propertyExport.errorKey, (key) => {
  if (key) exportNotice.value = { kind: 'error', key }
})

// Back from "New property": confirm it once (and say if some photos did not upload).
const notice = ref(takePropertyNotice())

const owners = useOwnerNames(() => (data.value?.items ?? []).map((p) => p.owner_id))

/** Anything but the page and the order narrows the list. */
const NOT_FILTERS = new Set(['page', 'sort'])
const hasFilters = computed(() =>
  Object.entries(filters.value).some(
    ([key, value]) => !NOT_FILTERS.has(key) && value !== undefined,
  ),
)
const errorKey = computed(() =>
  isApiError(error.value) && error.value.status === 403
    ? 'properties.errors.forbidden'
    : 'properties.errors.load',
)

function clearFilters() {
  void router.replace({ query: {} })
}
</script>

<template>
  <!-- grid-cols-1 is minmax(0, 1fr): wide content stays in its box instead of widening the page. -->
  <div class="grid grid-cols-1 gap-5 py-2">
    <h1 class="sr-only">{{ t('agency.nav.pages.properties') }}</h1>

    <Alert v-if="notice" role="status" data-testid="property-notice">
      <TriangleAlert v-if="notice.failedPhotos" class="text-warning" />
      <CircleCheck v-else class="text-success" />
      <AlertDescription class="flex items-center justify-between gap-3">
        <span>
          {{ t(`properties.notice.${notice.action}`, { title: notice.property.title }) }}
          <template v-if="notice.failedPhotos">
            {{ t('properties.notice.failedPhotos', notice.failedPhotos) }}
          </template>
        </span>
        <Button
          variant="ghost"
          size="icon-sm"
          :aria-label="t('properties.notice.dismiss')"
          @click="notice = null"
        >
          <X />
        </Button>
      </AlertDescription>
    </Alert>

    <PropertiesActions
      :refreshing="isFetching && !isPending"
      :exporting="propertyExport.exporting.value"
      @refresh="refresh"
      @export="exportProperties"
    />

    <PropertyKpiCards />

    <Alert
      v-if="exportNotice"
      role="status"
      :variant="exportNotice.kind === 'error' ? 'destructive' : 'default'"
      data-testid="property-export-notice"
    >
      <CircleAlert v-if="exportNotice.kind === 'error'" />
      <TriangleAlert v-else-if="exportNotice.kind === 'warning'" class="text-warning" />
      <CircleCheck v-else class="text-success" />
      <AlertDescription class="flex items-center justify-between gap-3">
        <span>{{ t(exportNotice.key, exportNotice.params ?? {}, exportNotice.count ?? 1) }}</span>
        <Button
          variant="ghost"
          size="icon-sm"
          :aria-label="t('properties.notice.dismiss')"
          @click="exportNotice = null"
        >
          <X />
        </Button>
      </AlertDescription>
    </Alert>

    <PropertiesToolbar
      :status="filters.status ?? null"
      :owner="filters.ownerId ?? null"
      :owners="owners.options.value"
      :filters="filters"
      :refreshing="isFetching && !isPending"
      :has-filters="hasFilters"
      @update:status="setStatus"
      @update:owner="setOwner"
      @update:type="setType"
      @update:value-range="setValueRange"
      @update:bedrooms="setBedrooms"
      @update:area-range="setAreaRange"
      @update:city="setCity"
      @update:search="setSearch"
      @update:sort="setSort"
      @clear="clearFilters"
    />

    <Alert
      v-if="isError && !data"
      variant="destructive"
      role="alert"
      data-testid="properties-error"
    >
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(errorKey) }}
        <Button variant="outline" size="sm" data-testid="properties-retry" @click="refetch()">
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <Empty v-else-if="data && data.total === 0" data-testid="properties-empty" class="border py-14">
      <EmptyHeader>
        <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
          <Building2 class="size-6" aria-hidden="true" />
        </EmptyMedia>
        <EmptyTitle class="text-base">{{
          t(hasFilters ? 'properties.empty.filteredTitle' : 'properties.empty.title')
        }}</EmptyTitle>
        <EmptyDescription>{{
          t(hasFilters ? 'properties.empty.filteredDescription' : 'properties.empty.description')
        }}</EmptyDescription>
      </EmptyHeader>
      <EmptyContent>
        <Button v-if="hasFilters" variant="outline" @click="clearFilters">
          {{ t('properties.empty.clearFilters') }}
        </Button>
      </EmptyContent>
    </Empty>

    <template v-else>
      <section
        :aria-label="t('properties.list.label')"
        :aria-busy="isFetching"
        class="divide-y border-y transition-opacity"
        :class="isFetching && !isPending && 'opacity-60'"
      >
        <template v-if="isPending">
          <div
            v-for="n in 4"
            :key="n"
            class="grid gap-4 py-5 lg:grid-cols-[minmax(0,1fr)_10rem_17rem_auto]"
            data-testid="property-skeleton"
          >
            <div class="flex gap-3">
              <Skeleton class="size-10" />
              <div class="grid flex-1 gap-2">
                <Skeleton class="h-5 w-64 max-w-full" />
                <Skeleton class="h-4 w-80 max-w-full" />
                <Skeleton class="h-4 w-56 max-w-full" />
              </div>
            </div>
            <div class="grid content-start gap-2">
              <Skeleton class="h-4 w-28" /><Skeleton class="h-4 w-24" />
            </div>
            <div class="grid content-start gap-2">
              <Skeleton class="h-4 w-44" /><Skeleton class="h-4 w-36" /><Skeleton
                class="h-4 w-40"
              />
            </div>
            <Skeleton class="h-8 w-28" />
          </div>
        </template>
        <PropertyCard
          v-for="property in data?.items ?? []"
          v-else
          :key="property.id"
          :property="property"
          :owner-name="owners.nameOf(property.owner_id)"
          :owner-loading="owners.loading.value"
        />
      </section>
      <ListPagination
        v-if="data"
        :page="data.page"
        :page-size="data.pageSize"
        :total="data.total"
        :total-pages="data.totalPages"
        @update:page="setPage"
      />
    </template>
  </div>
</template>
