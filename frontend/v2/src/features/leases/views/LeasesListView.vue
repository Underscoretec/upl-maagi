<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, FileText, Plus } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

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
import { useAuthStore } from '@/features/auth/store'
import { isApiError } from '@/lib/api'
import LeaseBulkBar from '../components/LeaseBulkBar.vue'
import LeaseExportDialog from '../components/LeaseExportDialog.vue'
import LeaseKpiCards from '../components/LeaseKpiCards.vue'
import LeasingTabs from '../components/LeasingTabs.vue'
import LeasesTable from '../components/LeasesTable.vue'
import LeasesToolbar from '../components/LeasesToolbar.vue'
import { useLeaseList } from '../composables/useLeaseList'

/** Leasing → Leases: counts, filters and the paginated, sortable list of the agency's leases. */
const { t } = useI18n()
const router = useRouter()
const { filters, query, setStatus, setExpiring, setSearch, sortBy, setPage } = useLeaseList()
const { data, isPending, isFetching, isError, error, refetch } = query
const auth = useAuthStore()
const canCreate = computed(() => auth.can('leases:create'))
const canWrite = computed(() => auth.can('leases:write'))

const exporting = ref(false)

const selected = ref<string[]>([])
/** Only rows on screen count: a selection never acts on leases out of sight. */
const chosen = computed(() =>
  (data.value?.items ?? []).filter((lease) => selected.value.includes(lease.id)),
)
watch(filters, () => (selected.value = []), { deep: true })

const hasFilters = computed(() => {
  const f = filters.value
  return !!(f.status || f.expiring || f.search)
})
const errorKey = computed(() =>
  isApiError(error.value) && error.value.status === 403
    ? 'leases.errors.forbidden'
    : 'leases.errors.load',
)

function clearFilters() {
  // The sort is not a filter: keep it.
  const sort = router.currentRoute.value.query.sort
  void router.replace({ query: sort ? { sort } : {} })
}
</script>

<template>
  <!-- grid-cols-1 is minmax(0, 1fr): the wide table scrolls in its box instead of widening the page. -->
  <div class="grid grid-cols-1 gap-5 py-2">
    <h1 class="sr-only">{{ t('agency.nav.pages.leases') }}</h1>

    <LeaseKpiCards />

    <LeasingTabs :count="hasFilters ? undefined : data?.total" />

    <LeasesToolbar
      :status="filters.status ?? null"
      :expiring="!!filters.expiring"
      :search="filters.search ?? ''"
      :can-create="canCreate"
      :has-filters="hasFilters"
      @update:status="setStatus"
      @update:expiring="setExpiring"
      @update:search="setSearch"
      @clear="clearFilters"
      @export="exporting = true"
    />

    <Alert v-if="isError && !data" variant="destructive" role="alert" data-testid="leases-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(errorKey) }}
        <Button variant="outline" size="sm" data-testid="leases-retry" @click="refetch()">
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <Empty v-else-if="data && data.total === 0" data-testid="leases-empty" class="border py-14">
      <EmptyHeader>
        <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
          <FileText class="size-6" aria-hidden="true" />
        </EmptyMedia>
        <EmptyTitle class="text-base">{{
          t(hasFilters ? 'leases.empty.filteredTitle' : 'leases.empty.title')
        }}</EmptyTitle>
        <EmptyDescription>{{
          t(hasFilters ? 'leases.empty.filteredDescription' : 'leases.empty.description')
        }}</EmptyDescription>
      </EmptyHeader>
      <EmptyContent v-if="hasFilters">
        <Button variant="outline" data-testid="leases-clear-filters" @click="clearFilters">
          {{ t('leases.empty.clearFilters') }}
        </Button>
      </EmptyContent>
      <EmptyContent v-else-if="canCreate">
        <Button class="rounded-full" as-child>
          <RouterLink :to="{ name: 'agency.leases.new' }" data-testid="leases-empty-new">
            <Plus />
            {{ t('leases.actions.new') }}
          </RouterLink>
        </Button>
      </EmptyContent>
    </Empty>

    <template v-else>
      <div
        :aria-busy="isFetching"
        class="transition-opacity"
        :class="isFetching && !isPending && 'opacity-60'"
      >
        <LeaseBulkBar v-if="chosen.length" :leases="chosen" @clear="selected = []" />
        <LeasesTable
          v-model:selected="selected"
          :selectable="canWrite"
          :leases="data?.items ?? []"
          :sort="filters.sort"
          :loading="isPending"
          @sort="sortBy"
        />
      </div>
      <ListPagination
        v-if="data"
        :page="data.page"
        :page-size="data.pageSize"
        :total="data.total"
        :total-pages="data.totalPages"
        @update:page="setPage"
      />
    </template>
    <LeaseExportDialog
      v-if="exporting"
      :status="filters.status ?? null"
      @close="exporting = false"
    />
  </div>
</template>
