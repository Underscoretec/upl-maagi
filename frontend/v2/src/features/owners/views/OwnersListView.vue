<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, UsersRound } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import ListPagination from '@/components/ListPagination.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { isApiError } from '@/lib/api'
import { shownColumns } from '../columns'
import OwnerAssignContactDialog from '../components/OwnerAssignContactDialog.vue'
import OwnerAddToGroupDialog from '../components/groups/OwnerAddToGroupDialog.vue'
import OwnerGroupsPanel from '../components/groups/OwnerGroupsPanel.vue'
import OwnerBulkStatusDialog from '../components/OwnerBulkStatusDialog.vue'
import OwnerImportDialog from '../components/OwnerImportDialog.vue'
import OwnerKpiCards from '../components/OwnerKpiCards.vue'
import OwnersTable from '../components/OwnersTable.vue'
import OwnersToolbar from '../components/OwnersToolbar.vue'
import { useOwnerCreatedNotice } from '../composables/useOwnerCreatedNotice'
import { useOwnerListFlows } from '../composables/useOwnerListFlows'
import { useOwnerSelectionActions } from '../composables/useOwnerSelectionActions'
import { useOwnerColumns } from '../composables/useOwnerColumns'
import { hasOwnerFilters, useOwnerList } from '../composables/useOwnerList'
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'

/** Portfolio → Owners: KPIs, filters and the paginated list of the agency's owners. */
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const { filters, query, setStatus, setOwnerType, setSearch, setPage, setFilter } = useOwnerList()
const columnPrefs = useOwnerColumns()
const columns = computed(() => shownColumns(columnPrefs.prefs.value))
const { data, isPending, isFetching, isError, error, refetch } = query

// The tab is in the URL too, so "Owner groups" can be linked to.
const tab = computed({
  get: () => (route.query.tab === 'groups' ? 'groups' : 'owners'),
  set: (value: string) =>
    void router.replace({
      query: { ...route.query, tab: value === 'groups' ? 'groups' : undefined },
    }),
})

useOwnerCreatedNotice()

const selected = ref<string[]>([])
watch(filters, () => (selected.value = []))

const hasFilters = computed(() => hasOwnerFilters(filters.value))
const errorKey = computed(() =>
  isApiError(error.value) && error.value.status === 403
    ? 'owners.errors.forbidden'
    : 'owners.errors.load',
)

function clearFilters() {
  void router.replace({ query: { tab: route.query.tab } })
}

const flows = useOwnerListFlows(data, selected, filters)
const {
  canChangeStatus,
  ownerExport,
  canExport,
  exportOwners,
  bulk,
  bulkTarget,
  bulkErrorKey,
  askBulkStatus,
  confirmBulkStatus,
  askOwnerStatus,
  cancelBulkStatus,
  canImport,
  importOpen,
  ownerImport,
  importError,
  openImport,
  runImport,
  importAnother,
} = flows

const ticked = computed(() =>
  (data.value?.items ?? []).filter((o) => selected.value.includes(o.id)),
)
const groupOpen = ref(false)
function onAddedToGroup() {
  groupOpen.value = false
  selected.value = []
}
const { exportSelected, assignOpen, assigning, assignContact } = useOwnerSelectionActions(
  ticked,
  selected,
)
</script>

<template>
  <!-- grid-cols-1 is minmax(0, 1fr): the wide table scrolls in its box instead of widening the page. -->
  <div class="grid grid-cols-1 gap-5 py-2">
    <h1 class="sr-only">{{ t('agency.nav.pages.owners') }}</h1>

    <Tabs v-model="tab" class="min-w-0">
      <TabsList>
        <TabsTrigger value="owners">{{ t('owners.tabs.owners') }}</TabsTrigger>
        <TabsTrigger value="groups">{{ t('owners.tabs.groups') }}</TabsTrigger>
      </TabsList>

      <TabsContent value="owners" class="mt-4 grid min-w-0 grid-cols-1 gap-5">
        <OwnerKpiCards />

        <OwnersToolbar
          :selected-count="selected.length"
          :exporting="ownerExport.exporting.value"
          :can-export="canExport"
          :can-change-status="canChangeStatus"
          :can-import="canImport"
          :search="filters.search ?? ''"
          :searching="isFetching && !isPending"
          :status="filters.status ?? null"
          :owner-type="filters.ownerType ?? null"
          :has-filters="hasFilters"
          :filters="filters"
          :columns="columnPrefs.prefs.value"
          @export="exportOwners"
          @export-selected="exportSelected"
          @assign-contact="assignOpen = true"
          @add-to-group="groupOpen = true"
          @set-filter="setFilter"
          @save-columns="columnPrefs.save"
          @reset-columns="columnPrefs.reset"
          @bulk-status="askBulkStatus"
          @import="openImport"
          @update:search="setSearch"
          @update:status="setStatus"
          @update:owner-type="setOwnerType"
          @clear="clearFilters"
        />

        <Alert
          v-if="isError && !data"
          variant="destructive"
          role="alert"
          data-testid="owners-error"
        >
          <CircleAlert />
          <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
            {{ t(errorKey) }}
            <Button variant="outline" size="sm" data-testid="owners-retry" @click="refetch()">
              {{ t('common.retry') }}
            </Button>
          </AlertDescription>
        </Alert>

        <Empty v-else-if="data && data.total === 0" data-testid="owners-empty" class="border py-14">
          <EmptyHeader>
            <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
              <UsersRound class="size-6" aria-hidden="true" />
            </EmptyMedia>
            <EmptyTitle class="text-base">{{
              t(hasFilters ? 'owners.empty.filteredTitle' : 'owners.empty.title')
            }}</EmptyTitle>
            <EmptyDescription>{{
              t(hasFilters ? 'owners.empty.filteredDescription' : 'owners.empty.description')
            }}</EmptyDescription>
          </EmptyHeader>
          <EmptyContent>
            <Button v-if="hasFilters" variant="outline" @click="clearFilters">
              {{ t('owners.empty.clearFilters') }}
            </Button>
          </EmptyContent>
        </Empty>

        <template v-else>
          <div
            :aria-busy="isFetching"
            class="transition-opacity"
            :class="isFetching && !isPending && 'opacity-60'"
          >
            <OwnersTable
              v-model:selected="selected"
              :owners="data?.items ?? []"
              :columns="columns"
              :loading="isPending"
              :can-change-status="canChangeStatus"
              @status="askOwnerStatus"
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
      </TabsContent>

      <TabsContent value="groups" class="mt-4">
        <OwnerGroupsPanel />
      </TabsContent>
    </Tabs>

    <OwnerImportDialog
      v-model:open="importOpen"
      :pending="ownerImport.isPending.value"
      :error-key="importError"
      :result="ownerImport.data.value ?? null"
      @submit="runImport"
      @again="importAnother"
    />

    <OwnerAssignContactDialog
      v-if="assignOpen"
      :count="ticked.length"
      :pending="assigning"
      @close="assignOpen = false"
      @submit="assignContact"
    />

    <OwnerAddToGroupDialog
      v-if="groupOpen"
      :owner-ids="ticked.map((owner) => owner.id)"
      @close="groupOpen = false"
      @done="onAddedToGroup"
    />

    <OwnerBulkStatusDialog
      :open="!!bulkTarget"
      :status="bulkTarget?.status ?? 'active'"
      :count="bulkTarget?.ids.length ?? 0"
      :pending="bulk.isPending.value"
      :error-key="bulkErrorKey"
      @confirm="confirmBulkStatus"
      @cancel="cancelBulkStatus"
    />
  </div>
</template>
