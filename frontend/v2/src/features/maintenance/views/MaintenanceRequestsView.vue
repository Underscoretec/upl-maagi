<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, Clock, Group, Plus, TriangleAlert, UserX, Wrench } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ClearFiltersButton from '@/components/ClearFiltersButton.vue'
import FilterPill from '@/components/FilterPill.vue'
import ListPagination from '@/components/ListPagination.vue'
import ListSearch from '@/components/ListSearch.vue'
import MultiFilterPill from '@/components/MultiFilterPill.vue'
import SortPill from '@/components/SortPill.vue'
import ToolbarButton from '@/components/ToolbarButton.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { isApiError } from '@/lib/api'
import ApproveRequestDialog from '../components/ApproveRequestDialog.vue'
import RequestCards from '../components/RequestCards.vue'
import RequestTable from '../components/RequestTable.vue'
import RequestTabs from '../components/RequestTabs.vue'
import { useRequestList } from '../composables/useRequestList'
import { CATEGORIES, categoryLabel } from '../display'
import { REQUEST_PAGE_SIZES } from '../requests/api'
import { requestListErrorKey } from '../requests/errors'
import {
  REQUEST_GROUPS,
  REQUEST_PRIORITIES,
  REQUEST_SORTS,
  REQUEST_STATUSES,
  REQUEST_TABS,
  type RequestRow,
  type RequestTabId,
} from '../requests/types'

/**
 * Operations → Maintenance requests (GET /maintenance/requests). Tab, search,
 * filters and page are kept in the URL.
 */
const { t } = useI18n()
const {
  filters,
  groupBy,
  narrowed,
  tab,
  list,
  counts,
  setFilter,
  setSort,
  setAscending,
  setGroup,
  setPage,
  setPageSize,
  clearFilters,
} = useRequestList()

const rows = computed(() => list.data.value?.rows ?? [])
const forbidden = computed(() => isApiError(list.error.value) && list.error.value.status === 403)
const figures = computed(() => (counts.isError.value ? undefined : counts.data.value))

const statuses = computed(() =>
  REQUEST_STATUSES.map((value) => ({ value, label: t(`maintenance.requests.statuses.${value}`) })),
)
/** Sets of statuses with a name: a tab, or the dashboard's "Process approvals". */
const statusSummary = computed(() => {
  if (tab.value === 'inReview') return t('maintenance.requests.tabs.inReview')
  if (filters.value.status === 'submitted,reviewing,assessing') {
    return t('maintenance.requests.tabs.awaiting')
  }
  return undefined
})
const priorities = computed(() =>
  REQUEST_PRIORITIES.map((value) => ({
    value,
    label: t(`maintenance.requests.priorities.${value}`),
  })),
)
const categories = computed(() =>
  CATEGORIES.map((value) => ({ value, label: categoryLabel(value, t) })),
)

const groups = computed(() =>
  REQUEST_GROUPS.map((value) => ({ value, label: t(`maintenance.requests.groups.${value}`) })),
)
const sorts = computed(() =>
  (['reported', ...REQUEST_SORTS] as const).map((value) => ({
    value,
    label: t(`maintenance.requests.sort.${value}`),
  })),
)

/** The old list's "… only" checkboxes. */
const ONLY = [
  { id: 'emergency', icon: TriangleAlert },
  { id: 'overdue', icon: Clock },
  { id: 'unassigned', icon: UserX },
] as const

/** The row being approved, as it was when the button was pressed. */
const approving = ref<RequestRow | null>(null)

const show = (id: RequestTabId) =>
  setFilter('status', REQUEST_TABS.find((item) => item.id === id)?.status ?? null)
</script>

<template>
  <div class="@container grid grid-cols-1 gap-5 py-2" data-testid="requests-view">
    <h1 class="sr-only">{{ t('maintenance.requests.title') }}</h1>

    <div class="flex flex-wrap items-center gap-2">
      <MultiFilterPill
        :model-value="filters.status?.split(',') ?? []"
        :label="t('maintenance.requests.filters.status')"
        :options="statuses"
        :summary="statusSummary"
        data-testid="requests-filter-status"
        @update:model-value="setFilter('status', $event.join(',') || null)"
      />
      <FilterPill
        :model-value="filters.category ?? null"
        :label="t('maintenance.requests.filters.category')"
        :options="categories"
        data-testid="requests-filter-category"
        @update:model-value="setFilter('category', $event ?? null)"
      />
      <FilterPill
        :model-value="filters.priority ?? null"
        :label="t('maintenance.requests.filters.priority')"
        :options="priorities"
        data-testid="requests-filter-priority"
        @update:model-value="setFilter('priority', $event ?? null)"
      />
      <ToolbarButton
        v-for="only in ONLY"
        :key="only.id"
        :active="!!filters[only.id]"
        :aria-pressed="!!filters[only.id]"
        :data-testid="`requests-filter-${only.id}`"
        @click="setFilter(only.id, filters[only.id] ? null : 'true')"
      >
        <component :is="only.icon" class="text-muted-foreground" aria-hidden="true" />
        {{ t(`maintenance.requests.filters.${only.id}`) }}
      </ToolbarButton>
      <ClearFiltersButton v-if="narrowed" data-testid="requests-clear" @click="clearFilters" />
      <!-- On a phone it has its own row, above the filters. -->
      <div class="order-first flex w-full justify-end sm:order-none sm:ml-auto sm:w-auto">
        <ToolbarButton variant="default" as-child>
          <RouterLink
            :to="{ name: 'agency.maintenanceRequests.new' }"
            data-testid="requests-create"
          >
            <Plus aria-hidden="true" />{{ t('maintenance.create') }}
          </RouterLink>
        </ToolbarButton>
      </div>
    </div>

    <RequestCards :counts="figures" :loading="counts.isPending.value" :active="tab" @show="show" />

    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="flex flex-wrap items-center gap-2">
        <ListSearch
          :model-value="filters.search ?? ''"
          :label="t('maintenance.requests.filters.search')"
          :placeholder="t('maintenance.requests.filters.search')"
          :busy="!!filters.search && list.isFetching.value"
          @update:model-value="setFilter('q', $event)"
        />
        <SortPill
          :model-value="groupBy === 'none' ? null : groupBy"
          :label="t('maintenance.requests.groups.label')"
          :options="groups"
          default-value="none"
          :icon="Group"
          data-testid="requests-group"
          @update:model-value="setGroup($event ?? null)"
        />
        <SortPill
          :model-value="filters.sortBy ?? null"
          :label="t('maintenance.requests.sort.label')"
          :options="sorts"
          default-value="reported"
          :ascending="!!filters.ascending"
          :directions="{
            ascending: t('maintenance.requests.sort.ascending'),
            descending: t('maintenance.requests.sort.descending'),
          }"
          data-testid="requests-sort"
          @update:model-value="setSort($event ?? null)"
          @update:ascending="setAscending"
        />
      </div>
      <RequestTabs :counts="figures" :active="tab" @show="show" />
    </div>

    <div class="overflow-hidden rounded-xl border bg-card">
      <Alert
        v-if="list.isError.value"
        variant="destructive"
        role="alert"
        class="m-3 w-auto"
        data-testid="requests-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t(requestListErrorKey(list.error.value)) }}
          <Button
            v-if="!forbidden"
            variant="outline"
            size="sm"
            :disabled="list.isFetching.value"
            data-testid="requests-retry"
            @click="(list.refetch(), counts.refetch())"
          >
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <div
        v-else-if="list.isPending.value"
        class="grid gap-2 p-3"
        role="status"
        :aria-label="t('maintenance.requests.loading')"
      >
        <Skeleton v-for="n in 6" :key="n" class="h-12 rounded-lg" />
      </div>
      <Empty v-else-if="rows.length === 0" class="py-14" data-testid="requests-empty">
        <EmptyHeader>
          <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
            <Wrench class="size-6" aria-hidden="true" />
          </EmptyMedia>
          <EmptyTitle class="text-base">
            {{ t(`maintenance.requests.empty.${narrowed ? 'filtered' : 'title'}`) }}
          </EmptyTitle>
          <EmptyDescription v-if="!narrowed">
            {{ t('maintenance.requests.empty.hint') }}
          </EmptyDescription>
        </EmptyHeader>
      </Empty>
      <div
        v-else
        :class="list.isPlaceholderData.value && 'opacity-60'"
        :aria-busy="list.isPlaceholderData.value"
      >
        <RequestTable :rows="rows" :group-by="groupBy" @approve="approving = $event" />
        <div class="border-t px-4 py-3">
          <ListPagination
            :page="Math.min(filters.page, list.data.value?.totalPages ?? 1)"
            :page-size="list.data.value?.pageSize ?? filters.pageSize"
            :page-sizes="REQUEST_PAGE_SIZES"
            :total="list.data.value?.total ?? 0"
            :total-pages="list.data.value?.totalPages ?? 1"
            @update:page="setPage"
            @update:page-size="setPageSize"
          />
        </div>
      </div>
    </div>

    <ApproveRequestDialog v-if="approving" :request="approving" @close="approving = null" />
  </div>
</template>
