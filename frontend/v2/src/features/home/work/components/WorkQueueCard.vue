<script setup lang="ts">
import { computed, nextTick, ref, useTemplateRef, type Ref } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { ClipboardCheck } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ClearFiltersButton from '@/components/ClearFiltersButton.vue'
import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import FilterPill from '@/components/FilterPill.vue'
import ListPagination from '@/components/ListPagination.vue'
import ListSearch from '@/components/ListSearch.vue'
import { Badge } from '@/components/ui/badge'
import { Card } from '@/components/ui/card'
import { Empty, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useAuthStore } from '@/features/auth/store'
import { formatNumber } from '@/lib/format'
import DashboardError from '../../components/DashboardError.vue'
import { useCanOpen } from '../../composables/useCanOpen'
import { getWorkQueue, workKeys } from '../api'
import { filterItems, recordLink, titleKey, WORK_GROUPS, WORK_PAGE_SIZE, groupOf } from '../display'
import type { WorkAction, WorkRow } from '../rows'
import { PRIORITIES, SCOPES, type WorkItem } from '../types'
import { useTaskActions } from '../useTaskActions'
import { useWorkFilters } from '../useWorkFilters'
import ReassignTaskDialog from './ReassignTaskDialog.vue'
import TaskTimeDialog from './TaskTimeDialog.vue'
import WorkList from './WorkList.vue'

const { t, locale } = useI18n()
const auth = useAuthStore()
const canOpen = useCanOpen()
const { scope, filters, page, set, setPage, clear } = useWorkFilters()
const { busy, run } = useTaskActions()

const queue = useQuery({
  queryKey: computed(() => workKeys.queue(scope.value)),
  queryFn: ({ signal }) => getWorkQueue(scope.value, signal),
  placeholderData: keepPreviousData,
})

const canWrite = computed(() => auth.can('tasks:write'))
const items = computed(() => queue.data.value?.items ?? [])
const titleOf = (item: WorkItem) => {
  const key = titleKey(item)
  return key ? t(key) : item.title
}

const filtered = computed(() => filterItems(items.value, filters.value, titleOf))
const totalPages = computed(() => Math.max(1, Math.ceil(filtered.value.length / WORK_PAGE_SIZE)))
// Filters or an action can empty the page asked for: show the last one with rows.
const current = computed(() => Math.min(page.value, totalPages.value))
const rows = computed<WorkRow[]>(() =>
  filtered.value
    .slice((current.value - 1) * WORK_PAGE_SIZE, current.value * WORK_PAGE_SIZE)
    .map((item) => {
      const link = recordLink(item)
      return { item, title: titleOf(item), link: link && canOpen(link) ? link : undefined }
    }),
)
const narrowed = computed(() => Object.values(filters.value).some(Boolean))
// While another tab loads, the last tab's rows stay; with none to keep, nothing
// is known yet, so it must not read as empty.
const loading = computed(
  () => queue.isPending.value || (queue.isPlaceholderData.value && !rows.value.length),
)

const countOf = computed(() => {
  const counts = queue.data.value?.counts
  return counts && { mine: counts.mine, all: counts.agency, unassigned: counts.unassigned }
})
// Only the types present, plus the one in the URL so its name shows.
const types = computed(() => {
  const present = new Set(items.value.map((item) => groupOf(item.work_type)))
  return WORK_GROUPS.filter((g) => present.has(g) || g === filters.value.type).map((value) => ({
    value,
    label: t(`myWork.groups.${value}`),
  }))
})
const priorities = computed(() =>
  [...PRIORITIES].reverse().map((value) => ({ value, label: t(`myWork.priorities.${value}`) })),
)

const reassigning = ref<WorkRow | null>(null)
const timing = ref<WorkRow | null>(null)
const cancelling = ref<WorkRow | null>(null)

function act(action: WorkAction, row: WorkRow) {
  const { id } = row.item
  if (action === 'reassign') reassigning.value = row
  else if (action === 'time') timing.value = row
  else if (action === 'cancel') cancelling.value = row
  else if (action === 'snooze') {
    const until = new Date(Date.now() + 24 * 60 * 60 * 1000).toISOString()
    void run(id, { action, snoozed_until: until })
  } else if (action === 'complete') void run(id, { action }).then(() => refocus(id))
  else void run(id, { action })
}

const card = useTemplateRef('card')

/**
 * A closed dialog, or a row that has left the list, leaves the keyboard nowhere:
 * put it back on the row's menu, else on the current tab.
 */
async function refocus(id: string) {
  await nextTick()
  // After the dialog has let go of the focus, which it does on a timer.
  setTimeout(() => {
    const root: HTMLElement | undefined = card.value?.$el
    if (!root) return
    // A row is drawn twice (table and card): take the one on screen.
    const menu = [...root.querySelectorAll<HTMLElement>('[data-row]')].find(
      (el) => el.dataset.row === id && (el.checkVisibility?.() ?? true),
    )
    ;(menu ?? root.querySelector<HTMLElement>('[role="tab"][aria-selected="true"]'))?.focus()
  })
}

function closeDialog(dialog: Ref<WorkRow | null>) {
  const id = dialog.value?.item.id
  dialog.value = null
  if (id) void refocus(id)
}
const closeReassign = () => closeDialog(reassigning)
const closeTime = () => closeDialog(timing)
const closeCancel = () => closeDialog(cancelling)

async function confirmCancel() {
  const id = cancelling.value?.item.id
  if (!id) return
  await run(id, { action: 'cancel' })
  closeDialog(cancelling)
}
</script>

<template>
  <Card ref="card" class="min-w-0 gap-0 py-0" data-testid="work-queue">
    <h2 class="sr-only">{{ t('myWork.scopes.label') }}</h2>
    <div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-2 p-4">
      <Tabs
        :model-value="scope"
        @update:model-value="set({ scope: $event === 'mine' ? null : String($event) })"
      >
        <TabsList
          variant="pill"
          class="h-auto! max-w-full flex-wrap justify-start rounded-3xl!"
          :aria-label="t('myWork.scopes.label')"
        >
          <TabsTrigger
            v-for="id in SCOPES"
            :key="id"
            :value="id"
            class="basis-full justify-between rounded-full px-4 py-1.5 text-[0.8125rem] data-active:bg-background @md:flex-none @md:basis-auto @md:justify-center"
            :data-testid="`work-scope-${id}`"
          >
            {{ t(`myWork.scopes.${id}`) }}
            <Badge v-if="countOf" variant="muted" class="ml-1.5 tabular-nums">
              {{ formatNumber(countOf[id], locale) }}
            </Badge>
          </TabsTrigger>
        </TabsList>
      </Tabs>
      <p class="text-xs text-muted-foreground">{{ t(`myWork.hints.${scope}`) }}</p>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-2 border-t px-4 py-3">
      <div class="flex flex-wrap items-center gap-2">
        <FilterPill
          :model-value="filters.type || null"
          :label="t('myWork.filters.type')"
          :options="types"
          data-testid="work-filter-type"
          @update:model-value="set({ type: $event ?? null })"
        />
        <FilterPill
          :model-value="filters.priority || null"
          :label="t('myWork.filters.priority')"
          :options="priorities"
          data-testid="work-filter-priority"
          @update:model-value="set({ priority: $event ?? null })"
        />
        <ClearFiltersButton v-if="narrowed" data-testid="work-clear" @click="clear" />
      </div>
      <ListSearch
        :model-value="filters.search"
        :label="t('myWork.filters.search')"
        :placeholder="t('myWork.filters.search')"
        @update:model-value="set({ q: $event })"
      />
    </div>

    <div class="border-t">
      <DashboardError
        area="myWork"
        v-if="queue.isError.value"
        class="m-3 w-auto"
        :error="queue.error.value"
        :stale="!!queue.data.value"
        :busy="queue.isFetching.value"
        @retry="queue.refetch()"
      />
      <div
        v-if="loading"
        class="grid gap-2 p-4"
        data-testid="work-loading"
        role="status"
        aria-busy="true"
        :aria-label="t('myWork.loading')"
      >
        <Skeleton v-for="n in 5" :key="n" class="h-11 rounded-lg" />
      </div>
      <Empty v-else-if="queue.data.value && !rows.length" class="py-12" data-testid="work-empty">
        <EmptyHeader>
          <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
            <ClipboardCheck class="size-6" aria-hidden="true" />
          </EmptyMedia>
          <EmptyTitle class="text-base">
            {{ t(`myWork.empty.${narrowed ? 'filtered' : scope}`) }}
          </EmptyTitle>
        </EmptyHeader>
      </Empty>
      <div
        v-else-if="queue.data.value"
        :class="queue.isPlaceholderData.value && 'opacity-60'"
        :aria-busy="queue.isPlaceholderData.value"
      >
        <WorkList :rows="rows" :can-write="canWrite" :busy="busy" @action="act" />
      </div>

      <p
        v-if="queue.data.value && queue.data.value.total > items.length"
        class="border-t px-4 py-2 text-xs text-muted-foreground"
        data-testid="work-truncated"
      >
        {{
          t('myWork.truncated', {
            shown: formatNumber(items.length, locale),
            total: formatNumber(queue.data.value.total, locale),
          })
        }}
      </p>
      <div v-if="filtered.length" class="border-t px-4 py-3">
        <ListPagination
          :page="current"
          :page-size="WORK_PAGE_SIZE"
          :total="filtered.length"
          :total-pages="totalPages"
          @update:page="setPage"
        />
      </div>
    </div>

    <ReassignTaskDialog v-if="reassigning" :row="reassigning" @close="closeReassign" />
    <TaskTimeDialog v-if="timing" :row="timing" @close="closeTime" />
    <ConfirmActionDialog
      v-if="cancelling"
      open
      :title="t('myWork.cancel.title')"
      :description="t('myWork.cancel.description', { title: cancelling.title })"
      :confirm-label="t('myWork.cancel.confirm')"
      :cancel-label="t('myWork.cancel.keep')"
      :pending="busy.has(cancelling.item.id)"
      destructive
      @confirm="confirmCancel"
      @cancel="closeCancel"
    />
  </Card>
</template>
