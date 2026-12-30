<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, UsersRound } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import ListPagination from '@/components/ListPagination.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useAuthStore } from '@/features/auth/store'
import { isApiError } from '@/lib/api'
import type { BulkOwnerStatus } from '../api'
import { shownColumns } from '../columns'
import OwnerAssignContactDialog from '../components/OwnerAssignContactDialog.vue'
import OwnerAddToGroupDialog from '../components/groups/OwnerAddToGroupDialog.vue'
import OwnerGroupsPanel from '../components/groups/OwnerGroupsPanel.vue'
import OwnerBulkStatusDialog from '../components/OwnerBulkStatusDialog.vue'
import OwnerImportDialog from '../components/OwnerImportDialog.vue'
import OwnerKpiCards from '../components/OwnerKpiCards.vue'
import OwnersTable from '../components/OwnersTable.vue'
import OwnersToolbar from '../components/OwnersToolbar.vue'
import {
  bulkStatusErrorKey,
  importErrorKey,
  useBulkOwnerStatus,
  useOwnerExport,
  useOwnerImport,
} from '../composables/useOwnerBulk'
import { useOwnerSelectionActions } from '../composables/useOwnerSelectionActions'
import { useOwnerColumns } from '../composables/useOwnerColumns'
import { hasOwnerFilters, useOwnerList } from '../composables/useOwnerList'
import type { ApiOwner } from '../types'
import { takeOwnerNotice } from '../created'
import { ownerDisplayName } from '../display'
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'
import { useToast } from '@/composables/useToast'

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

// Back from "New owner" or "Edit owner": confirm it once.
const notice = ref(takeOwnerNotice())
const noticeText = computed(() => {
  if (!notice.value) return ''
  const { action, owner } = notice.value
  const name = ownerDisplayName(owner)
  if (action === 'updated') return t('owners.created.updated', { name })
  return owner.owner_code
    ? t('owners.created.withCode', { name, code: owner.owner_code })
    : t('owners.created.plain', { name })
})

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

// --- Bulk options: export to CSV, change the status of the ticked owners ------------
const auth = useAuthStore()
/** PATCH /owners/bulk-status needs owners:approve. */
const canChangeStatus = computed(() => auth.can('owners:approve'))

interface BulkNotice {
  kind: 'success' | 'warning' | 'error'
  /** An i18n key under owners.bulk. */
  key: string
  params?: Record<string, unknown>
  /** Picks the singular or plural wording. */
  count?: number
}
const bulkNotice = ref<BulkNotice | null>(null)

const ownerExport = useOwnerExport(() => filters.value)
/** Nothing to export when the filtered list is empty. */
const canExport = computed(() => (data.value?.total ?? 0) > 0)
function exportOwners() {
  bulkNotice.value = null
  ownerExport.run()
}
watch(ownerExport.done, (done) => {
  if (done) bulkNotice.value = { kind: 'success', key: 'owners.bulk.exported' }
})
watch(ownerExport.errorKey, (key) => {
  if (key) bulkNotice.value = { kind: 'error', key }
})

const bulk = useBulkOwnerStatus()
/** What the open confirmation will change: the new status and the owners that are not in it yet. */
const bulkTarget = ref<{ status: BulkOwnerStatus; ids: string[] } | null>(null)
const bulkErrorKey = ref<string | null>(null)

function askBulkStatus(status: BulkOwnerStatus) {
  bulkNotice.value = null
  bulkErrorKey.value = null
  bulk.reset()
  const ticked = (data.value?.items ?? []).filter((owner) => selected.value.includes(owner.id))
  if (ticked.length === 0) return
  const ids = ticked.filter((owner) => owner.status !== status).map((owner) => owner.id)
  if (ids.length === 0) {
    bulkNotice.value = {
      kind: 'warning',
      key: `owners.bulk.already.${status}`,
      params: { n: ticked.length },
      count: ticked.length,
    }
    return
  }
  bulkTarget.value = { status, ids }
}

async function confirmBulkStatus(reason: string) {
  const target = bulkTarget.value
  if (!target || bulk.isPending.value) return
  bulkErrorKey.value = null
  try {
    const result = await bulk.mutateAsync({ ids: target.ids, status: target.status, reason })
    if (result.processed === 0) {
      // Nothing changed: stay in the dialog, with the owners still ticked.
      bulkErrorKey.value = 'owners.bulk.errors.allFailed'
      return
    }
    bulkTarget.value = null
    // The owners that failed stay ticked, to try them again.
    selected.value = result.failedIds
    bulkNotice.value =
      result.failed === 0
        ? {
            kind: 'success',
            key: `owners.bulk.done.${target.status}`,
            params: { n: result.processed },
            count: result.processed,
          }
        : {
            kind: 'warning',
            key: 'owners.bulk.partial',
            params: { done: result.processed, failed: result.failed },
            count: result.failed,
          }
  } catch (error) {
    bulkErrorKey.value = bulkStatusErrorKey(error)
  }
}

// --- Import owners from a CSV file (needs tenant:bulk_import) ----------------------
const canImport = computed(() => auth.can('tenant:bulk_import'))
const importOpen = ref(false)
const ownerImport = useOwnerImport()
const importError = ref<string | null>(null)

function openImport() {
  if (!canImport.value) return
  ownerImport.reset()
  importError.value = null
  importOpen.value = true
}
async function runImport(file: File) {
  if (ownerImport.isPending.value) return
  importError.value = null
  try {
    await ownerImport.mutateAsync(file)
  } catch (error) {
    importError.value = importErrorKey(error)
  }
}
function importAnother() {
  ownerImport.reset()
  importError.value = null
}

/** Activate or deactivate one owner from its row menu, through the same confirmation. */
function askOwnerStatus(owner: ApiOwner, status: BulkOwnerStatus) {
  bulkNotice.value = null
  bulkErrorKey.value = null
  bulk.reset()
  selected.value = [owner.id]
  bulkTarget.value = { status, ids: [owner.id] }
}

const ticked = computed(() => (data.value?.items ?? []).filter((o) => selected.value.includes(o.id)))
const groupOpen = ref(false)
function onAddedToGroup() {
  groupOpen.value = false
  selected.value = []
}
const { exportSelected, assignOpen, assigning, assignContact } = useOwnerSelectionActions(ticked, selected)

function cancelBulkStatus() {
  if (bulk.isPending.value) return
  bulkTarget.value = null
  bulkErrorKey.value = null
}

const toast = useToast()
toast.follow(
  notice,
  ({ invitation, owner }) => {
    const testId = 'owner-notice'
    if (invitation === 'sent') {
      return { message: `${noticeText.value} ${t('owners.created.invitationSent')}`, testId }
    }
    if (invitation === 'failed') {
      return {
        kind: 'warning',
        message: `${noticeText.value} ${t('owners.created.invitationFailed')}`,
        testId,
        action: {
          label: t('owners.created.inviteAgain'),
          onClick: () =>
            void router.push({ name: 'agency.owners.detail', params: { id: owner.id } }),
        },
      }
    }
    return { message: noticeText.value, testId }
  },
  () => (notice.value = null),
)
toast.follow(
  bulkNotice,
  ({ kind, key, params, count }) => ({
    kind,
    message: t(key, params ?? {}, count ?? 1),
    testId: 'owner-bulk-notice',
  }),
  () => (bulkNotice.value = null),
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
